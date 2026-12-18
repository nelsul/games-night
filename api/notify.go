package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// Notifications for the phone apps. Requests only queue what to tell people (push_queue:
// invites, the Secret Santa draw, friend requests, a match starting, which on an iPhone also
// puts the match's Live Activity on the lock screen), one quick insert. One
// loop (pushLoop) sends that, watches each room that changed for whom its match waits on
// (push_turns, "sua vez") and keeps every Live Activity in step with its match, so a slow
// push service never holds a request up. Without APNs and FCM settings none of it runs.
//
// Away rule: "sua vez" goes to someone the match has waited on for 20 s who has had no open
// socket on the room for 20 s, once per turn. A turn starts when someone appears in the
// game's Waiting, or when their text there changes (picking a character, then rolling, is
// two turns). A match starting goes to the players without an open socket on the room.
// Each Live Activity (one per phone) gets at most one update every 5 s; the last change
// always goes out, and the match's end comes as an "end" with over: true.

const (
	awayAfter     = 20 * time.Second
	activityEvery = 5 * time.Second
	pushTick      = time.Second
	// One push may take this long, whatever the service does: the loop sends one at a time.
	pushTimeout = 5 * time.Second
	// How long each kind of push is worth delivering to a phone that is off.
	ttlInvite = 3 * 24 * time.Hour
	ttlRoom   = 2 * time.Hour
	ttlMatch  = 10 * time.Minute
	ttlTurn   = 30 * time.Minute
	// How long an ended match stays on the lock screen.
	activityDismiss = 15 * time.Minute
)

// pushes is the loop's state. App.push is nil when pushes are off.
type pushes struct {
	pusher Pusher
	now    func() time.Time // tests use a fake clock
	wake   chan struct{}

	mu    sync.Mutex
	dirty map[string]bool          // rooms changed since the loop last looked
	acts  map[string]*liveActivity // by push token
}

// liveActivity is what one Live Activity shows and what it should show next.
type liveActivity struct {
	room, user string
	sandbox    bool
	event      string // what goes out next: "update", or "end", which is final
	next       MatchState
	nextJSON   []byte
	pending    bool      // next isn't on the phone yet
	sent       []byte    // the state last pushed (JSON); nil before the first push
	sentAt     time.Time // when it was pushed
}

func newPushes(p Pusher, now func() time.Time) *pushes {
	return &pushes{pusher: p, now: now, wake: make(chan struct{}, 1), dirty: map[string]bool{}, acts: map[string]*liveActivity{}}
}

// newPushesFromConfig sets up APNs and FCM from the settings, logging once what is off. It
// returns nil when both are off. A setting that is there but broken turns its side off too:
// the site stays up.
func newPushesFromConfig(cfg Config, log *slog.Logger) *pushes {
	apns, err := newAPNs(cfg.APNsKey, cfg.APNsKeyID, cfg.APNsTeamID)
	switch {
	case err != nil:
		log.Error("APNs settings are broken: no iOS pushes", "err", err)
	case apns == nil:
		log.Info("APNS_KEY, APNS_KEY_ID or APNS_TEAM_ID not set: no iOS pushes")
	}
	fcm, err := newFCM(cfg.FCMServiceAccount)
	switch {
	case err != nil:
		log.Error("FCM settings are broken: no Android pushes", "err", err)
	case fcm == nil:
		log.Info("FCM_SERVICE_ACCOUNT not set: no Android pushes")
	}
	if apns == nil && fcm == nil {
		return nil
	}
	return newPushes(pushRouter{apns: apns, fcm: fcm}, time.Now)
}

func (p *pushes) poke() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// roomChanged tells the loop to look at a room again (broadcastRoom calls it after every
// change). It never blocks.
func (a *App) roomChanged(roomID string) {
	p := a.push
	if p == nil {
		return
	}
	p.mu.Lock()
	p.dirty[roomID] = true
	p.mu.Unlock()
	p.poke()
}

// startPushes runs at startup. Rooms that changed while the server was down (finished by
// settleAllRooms, say) get their Live Activities brought up to date or ended; pending
// pushes and turns are already in the database.
func (a *App) startPushes(ctx context.Context) {
	if a.push == nil {
		return
	}
	if _, err := a.db.Exec(ctx, `DELETE FROM push_turns t USING rooms r WHERE r.id = t.room_id AND r.status <> 'playing'`); err != nil {
		a.log.Error("push: old turns", "err", err)
	}
	if _, err := a.db.Exec(ctx, `DELETE FROM live_starts k USING rooms r WHERE r.id = k.room_id AND r.status <> 'playing'`); err != nil {
		a.log.Error("push: old start keys", "err", err)
	}
	rows, err := a.db.Query(ctx, `SELECT DISTINCT room_id::text FROM live_activities`)
	if err == nil {
		var ids []string
		ids, err = pgx.CollectRows(rows, pgx.RowTo[string])
		for _, id := range ids {
			a.roomChanged(id)
		}
	}
	if err != nil {
		a.log.Error("push: live activities", "err", err)
	}
	go a.pushLoop(ctx)
}

// pushLoop sends what is due every second, and right away when something changed.
func (a *App) pushLoop(ctx context.Context) {
	t := time.NewTicker(pushTick)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
		case <-a.push.wake:
		}
		a.pushStep(ctx)
	}
}

// pushStep does everything due now. Only the loop calls it (tests too, with a fake clock).
func (a *App) pushStep(ctx context.Context) {
	now := a.push.now()
	a.push.mu.Lock()
	rooms := make([]string, 0, len(a.push.dirty))
	for id := range a.push.dirty {
		rooms = append(rooms, id)
	}
	clear(a.push.dirty)
	a.push.mu.Unlock()
	for _, id := range rooms {
		if err := a.watchRoom(ctx, id, now); err != nil {
			a.log.Error("push: watch room", "room", id, "err", err)
		}
	}
	a.sendTurns(ctx, now)
	a.sendQueued(ctx, now)
	a.sendActivities(ctx, now)
}

// watchRoom looks at a room after a change: whom its match waits on now, and what each Live
// Activity on it should show.
func (a *App) watchRoom(ctx context.Context, roomID string, now time.Time) error {
	var gameID, status string
	err := a.db.QueryRow(ctx, `SELECT game, status FROM rooms WHERE id = $1`, roomID).Scan(&gameID, &status)
	if isNoRows(err) {
		return nil
	} else if err != nil {
		return err
	}
	info, g, err := a.roomGlance(ctx, roomID, gameID, status)
	if err != nil {
		return err
	}

	// Turns: newly waited-on people, or people waited on for something else (a new text),
	// start their 20 s; people no longer waited on are done.
	// (Empty, not nil: pgx sends a nil slice as NULL, and ANY(NULL) would keep every row.)
	users, texts := []string{}, []string{}
	if status == "playing" && g != nil {
		for uid, text := range g.Waiting {
			if uuidRe.MatchString(uid) && text != "" {
				users, texts = append(users, uid), append(texts, clip(text, 180))
			}
		}
	}
	if _, err := a.db.Exec(ctx, `DELETE FROM push_turns WHERE room_id = $1 AND NOT (user_id = ANY($2::uuid[]))`, roomID, users); err != nil {
		return err
	}
	if status != "playing" {
		// The keys of the activities started for this match have done their job.
		if _, err := a.db.Exec(ctx, `DELETE FROM live_starts WHERE room_id = $1`, roomID); err != nil {
			return err
		}
	}
	if len(users) > 0 {
		// Only humans in the room: bots and strangers have no phone to tell.
		if _, err := a.db.Exec(ctx, `
			INSERT INTO push_turns (room_id, user_id, text, since)
			SELECT $1, w.user_id, w.text, $4
			FROM unnest($2::uuid[], $3::text[]) AS w(user_id, text)
			JOIN users u ON u.id = w.user_id AND NOT u.is_bot
			JOIN room_players p ON p.room_id = $1 AND p.user_id = w.user_id
			ON CONFLICT (room_id, user_id) DO UPDATE SET text = EXCLUDED.text, since = EXCLUDED.since, pushed_at = NULL
			WHERE push_turns.text <> EXCLUDED.text`,
			roomID, users, texts, now); err != nil {
			return err
		}
	}

	// Live Activities: an update while the match runs, the end once it is over or stopped.
	rows, err := a.db.Query(ctx, `SELECT user_id::text, token, sandbox FROM live_activities WHERE room_id = $1`, roomID)
	if err != nil {
		return err
	}
	type act struct {
		user, token string
		sandbox     bool
	}
	acts, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (act, error) {
		var x act
		return x, row.Scan(&x.user, &x.token, &x.sandbox)
	})
	if err != nil {
		return err
	}
	for _, x := range acts {
		if status == "playing" {
			a.push.queueActivity(x.token, roomID, x.user, x.sandbox, "update", matchState(info.Name, g, false, x.user))
			continue
		}
		final := matchState(info.Name, g, true, x.user)
		if status != "finished" {
			final = a.push.stoppedState(x.token, info.Name)
		}
		a.push.queueActivity(x.token, roomID, x.user, x.sandbox, "end", final)
	}
	return nil
}

// queueActivity sets what a Live Activity should show next. A state the phone already shows
// needs no push; an end is final.
func (p *pushes) queueActivity(token, room, user string, sandbox bool, event string, s MatchState) {
	b, err := json.Marshal(s)
	if err != nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	act := p.acts[token]
	if act == nil || act.room != room || act.user != user { // a token that moved starts over
		act = &liveActivity{room: room, user: user}
		p.acts[token] = act
	}
	act.sandbox = sandbox
	if act.event == "end" {
		return
	}
	if event == "update" && bytes.Equal(b, act.sent) {
		act.pending = false // back to what the phone shows: nothing to send
		return
	}
	act.event, act.next, act.nextJSON, act.pending = event, s, b, true
}

// stoppedState is the final state of a match the host stopped early (or whose room closed):
// "Partida encerrada", with the rows the Live Activity showed last.
func (p *pushes) stoppedState(token, game string) MatchState {
	p.mu.Lock()
	defer p.mu.Unlock()
	s := MatchState{Game: game, Title: "Partida encerrada", Rows: []games.Row{}, Over: true}
	if act := p.acts[token]; act != nil && act.nextJSON != nil {
		s.Rows = act.next.Rows
	}
	return s
}

// forgetActivity drops what the loop knows about a Live Activity (the app ended it).
func (p *pushes) forgetActivity(token string) {
	p.mu.Lock()
	delete(p.acts, token)
	p.mu.Unlock()
}

// sendActivities pushes each Live Activity's latest state, at most once every 5 s.
func (a *App) sendActivities(ctx context.Context, now time.Time) {
	p := a.push
	type due struct {
		token string
		act   liveActivity
		ptr   *liveActivity
	}
	var list []due
	p.mu.Lock()
	for token, act := range p.acts {
		if act.pending && (act.sentAt.IsZero() || now.Sub(act.sentAt) >= activityEvery) {
			list = append(list, due{token, *act, act})
			act.pending, act.sent, act.sentAt = false, act.nextJSON, now
		}
	}
	p.mu.Unlock()
	for _, d := range list {
		push := ActivityPush{Event: d.act.event, State: d.act.next, At: now, Urgent: d.act.event == "end" || d.act.next.YourTurn}
		if d.act.event == "end" {
			push.Dismiss = now.Add(activityDismiss)
		}
		pctx, cancel := context.WithTimeout(ctx, pushTimeout)
		err := p.pusher.PushActivity(pctx, d.token, d.act.sandbox, push)
		cancel()
		gone := errors.Is(err, errGoneDevice)
		if err != nil && !gone {
			a.log.Warn("push: live activity", "err", err)
		}
		if d.act.event == "end" || gone {
			// Only this room's row: the token may have moved to another room meanwhile.
			if _, err := a.db.Exec(ctx, `DELETE FROM live_activities WHERE room_id = $1 AND user_id = $2 AND token = $3`, d.act.room, d.act.user, d.token); err != nil {
				a.log.Error("push: drop live activity", "err", err)
			}
			p.mu.Lock()
			if p.acts[d.token] == d.ptr {
				delete(p.acts, d.token)
			}
			p.mu.Unlock()
		}
	}
}

// sendTurns pushes "sua vez" to people a match has waited on for 20 s who have had no open
// socket on the room for 20 s. A turn is claimed before it is sent: once per turn.
func (a *App) sendTurns(ctx context.Context, now time.Time) {
	rows, err := a.db.Query(ctx, `
		SELECT t.room_id::text, t.user_id::text, t.text, r.code, r.game
		FROM push_turns t JOIN rooms r ON r.id = t.room_id AND r.status = 'playing'
		WHERE t.pushed_at IS NULL AND t.since <= $1`, now.Add(-awayAfter))
	if err != nil {
		a.log.Error("push: turns", "err", err)
		return
	}
	type turn struct{ room, user, text, code, game string }
	turns, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (turn, error) {
		var t turn
		return t, row.Scan(&t.room, &t.user, &t.text, &t.code, &t.game)
	})
	if err != nil {
		a.log.Error("push: turns", "err", err)
		return
	}
	for _, t := range turns {
		if a.hub.Away(t.room, t.user) < awayAfter {
			continue // looking at the room, or just was: try again later
		}
		tag, err := a.db.Exec(ctx, `UPDATE push_turns SET pushed_at = $3 WHERE room_id = $1 AND user_id = $2 AND pushed_at IS NULL`, t.room, t.user, now)
		if err != nil {
			a.log.Error("push: claim turn", "err", err)
			continue
		}
		if tag.RowsAffected() == 0 {
			continue
		}
		game, _ := a.engine(t.game)
		name := t.game
		if game != nil {
			name = game.Info().Name
		}
		a.sendAlert(ctx, t.user, PushMessage{Title: name, Body: t.text, Path: "/sala/" + t.code,
			Thread: roomThread(t.code), Collapse: roomThread(t.code), Channel: channelMatch, Expires: now.Add(ttlTurn)})
	}
}

// sendQueued sends the queued pushes that are due. Taking a row deletes it: a push that
// fails isn't tried again.
func (a *App) sendQueued(ctx context.Context, now time.Time) {
	rows, err := a.db.Query(ctx, `
		DELETE FROM push_queue WHERE id IN (
			SELECT id FROM push_queue WHERE send_after <= $1 ORDER BY id LIMIT 200 FOR UPDATE SKIP LOCKED)
		RETURNING id, user_id::text, coalesce(room_id::text, ''), title, body, path, thread, collapse, channel, expires_at, live`, now)
	if err != nil {
		a.log.Error("push: queue", "err", err)
		return
	}
	type queued struct {
		id         int64
		user, room string
		m          PushMessage
		live       bool
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (queued, error) {
		var q queued
		return q, row.Scan(&q.id, &q.user, &q.room, &q.m.Title, &q.m.Body, &q.m.Path, &q.m.Thread, &q.m.Collapse, &q.m.Channel, &q.m.Expires, &q.live)
	})
	if err != nil {
		a.log.Error("push: queue", "err", err)
		return
	}
	// RETURNING has no order: send in the order they were queued.
	slices.SortFunc(list, func(x, y queued) int { return cmp.Compare(x.id, y.id) })
	for _, q := range list {
		if !q.m.Expires.After(now) {
			continue
		}
		if q.room != "" && a.hub.Online(q.room)[q.user] {
			continue // they are looking at the room
		}
		if q.live && q.room != "" {
			a.sendMatchStart(ctx, q.user, q.room, q.m)
			continue
		}
		a.sendAlert(ctx, q.user, q.m)
	}
}

// devices is someone's phones, the newest 10.
func (a *App) devices(ctx context.Context, userID string) []Device {
	rows, err := a.db.Query(ctx, `SELECT token, platform, app, sandbox, coalesce(live_start, '') FROM devices WHERE user_id = $1 ORDER BY updated_at DESC LIMIT $2`, userID, maxDevices)
	if err != nil {
		a.log.Error("push: devices", "err", err)
		return nil
	}
	devices, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (Device, error) {
		var d Device
		return d, row.Scan(&d.Token, &d.Platform, &d.App, &d.Sandbox, &d.LiveStart)
	})
	if err != nil {
		a.log.Error("push: devices", "err", err)
		return nil
	}
	return devices
}

// sendAlert shows a notification on each of someone's phones, forgetting phones that are gone.
func (a *App) sendAlert(ctx context.Context, userID string, m PushMessage) {
	for _, d := range a.devices(ctx, userID) {
		a.alertDevice(ctx, d, m)
	}
}

func (a *App) alertDevice(ctx context.Context, d Device, m PushMessage) {
	pctx, cancel := context.WithTimeout(ctx, pushTimeout)
	err := a.push.pusher.Push(pctx, d, m)
	cancel()
	if errors.Is(err, errGoneDevice) {
		_, _ = a.db.Exec(ctx, `DELETE FROM devices WHERE token = $1`, d.Token)
	} else if err != nil {
		a.log.Warn("push: send", "platform", d.Platform, "err", err)
	}
}

// sendMatchStart tells someone their match began. An iPhone with a start token gets the
// match's Live Activity on the lock screen, which comes with the notification; other phones,
// and an iPhone whose start fails, get the notification alone.
func (a *App) sendMatchStart(ctx context.Context, userID, roomID string, m PushMessage) {
	started := map[string]bool{} // by start token: one phone, one activity, even if two of its rows have it
	for _, d := range a.devices(ctx, userID) {
		if d.Platform == "ios" && d.LiveStart != "" {
			if started[d.LiveStart] {
				continue
			}
			if a.startActivity(ctx, d, userID, roomID, m) {
				started[d.LiveStart] = true
				continue
			}
		}
		a.alertDevice(ctx, d, m)
	}
}

// startActivity starts the room's match on one iPhone's lock screen; false if it didn't (the
// match is over, the start token is gone, APNs failed). The activity gets a key of its own
// to report its push token with (handleActivityKey).
func (a *App) startActivity(ctx context.Context, d Device, userID, roomID string, m PushMessage) bool {
	var code, gameID, status string
	err := a.db.QueryRow(ctx, `SELECT code, game, status FROM rooms WHERE id = $1`, roomID).Scan(&code, &gameID, &status)
	if err != nil || status != "playing" {
		return false
	}
	info, g, err := a.roomGlance(ctx, roomID, gameID, status)
	if err != nil {
		a.log.Error("push: start glance", "room", roomID, "err", err)
		return false
	}
	key := newActivityKey()
	if _, err := a.db.Exec(ctx, `INSERT INTO live_starts (key, room_id, user_id, sandbox) VALUES ($1, $2, $3, $4)`, key, roomID, userID, d.Sandbox); err != nil {
		a.log.Error("push: start key", "err", err)
		return false
	}
	now := a.push.now()
	pctx, cancel := context.WithTimeout(ctx, pushTimeout)
	err = a.push.pusher.StartActivity(pctx, d.LiveStart, d.Sandbox, ActivityStart{
		Attributes: ActivityAttributes{Room: code, GameID: gameID, Key: key},
		State:      matchState(info.Name, g, false, userID),
		At:         now, Title: m.Title, Body: m.Body, Expires: m.Expires,
	})
	cancel()
	if err == nil {
		return true
	}
	_, _ = a.db.Exec(ctx, `DELETE FROM live_starts WHERE key = $1`, key)
	if errors.Is(err, errGoneDevice) {
		// Only the start token is gone (Live Activities turned off, say): the phone still gets alerts.
		_, _ = a.db.Exec(ctx, `UPDATE devices SET live_start = NULL WHERE token = $1 AND live_start = $2`, d.Token, d.LiveStart)
	} else {
		a.log.Warn("push: start live activity", "err", err)
	}
	return false
}

// newActivityKey is a fresh random key for a Live Activity the server starts.
func newActivityKey() string {
	b := make([]byte, 24)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

// queuedPush is a push to queue for later (push_queue).
type queuedPush struct {
	Title, Body, Path, Thread, Collapse, Channel string
	TTL                                          time.Duration
	Room                                         string // match pushes: skipped for whoever has it open
	Live                                         bool   // a match starting: its Live Activity where a phone can take it
}

// queuePush queues a push for each of users who has a phone to get it, and wakes the loop.
// It never fails the request it runs in: errors are only logged.
func (a *App) queuePush(ctx context.Context, users []string, m queuedPush) {
	p := a.push
	if p == nil || len(users) == 0 {
		return
	}
	ctx = context.WithoutCancel(ctx)
	now := p.now()
	var room *string
	if m.Room != "" {
		room = &m.Room
	}
	if _, err := a.db.Exec(ctx, `
		INSERT INTO push_queue (user_id, room_id, title, body, path, thread, collapse, channel, send_after, expires_at, live)
		SELECT t.u, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11 FROM unnest($1::uuid[]) AS t(u)
		WHERE EXISTS (SELECT 1 FROM devices d WHERE d.user_id = t.u)`,
		users, room, clip(m.Title, 120), clip(m.Body, 400), m.Path, m.Thread, m.Collapse, m.Channel, now, now.Add(m.TTL), m.Live); err != nil {
		a.log.Error("queue push", "err", err)
		return
	}
	p.poke()
}

// ── What each event says (pt-BR) ──

func roomThread(code string) string { return "sala-" + code }

func santaThread(id string) string { return "amigo-oculto-" + id }

// shortDate turns 2026-12-24 into 24/12.
func shortDate(day string) string {
	if t, err := time.Parse(time.DateOnly, day); err == nil {
		return t.Format("02/01")
	}
	return day
}

// userLabel is how a push names someone: their name, else their @.
func (a *App) userLabel(ctx context.Context, userID string) string {
	var name, handle string
	if err := a.db.QueryRow(ctx, `SELECT name, coalesce(handle::text, '') FROM users WHERE id = $1`, userID).Scan(&name, &handle); err != nil {
		return "Alguém"
	}
	switch {
	case strings.TrimSpace(name) != "":
		return strings.TrimSpace(name)
	case handle != "":
		return "@" + handle
	}
	return "Alguém"
}

// pushRoomInvite: "Ana te chamou para jogar Banco Manaux na sala ABCD."
func (a *App) pushRoomInvite(ctx context.Context, rr roomRow, from, to string) {
	if a.push == nil {
		return
	}
	game, _ := findGame(rr.GameID)
	a.queuePush(ctx, []string{to}, queuedPush{
		Title: "Convite para jogar",
		Body:  fmt.Sprintf("%s te chamou para jogar %s na sala %s.", a.userLabel(ctx, from), game.Name, rr.Code),
		Path:  "/sala/" + rr.Code, Thread: roomThread(rr.Code), Channel: channelInvites, TTL: ttlRoom,
	})
}

// pushSantaInvite: "Ana te convidou para o amigo oculto Natal da Família (troca em 24/12)."
func (a *App) pushSantaInvite(ctx context.Context, s santaRow, from, to string) {
	if a.push == nil {
		return
	}
	a.queuePush(ctx, []string{to}, queuedPush{
		Title: "Amigo oculto",
		Body:  fmt.Sprintf("%s te convidou para o amigo oculto %s (troca em %s).", a.userLabel(ctx, from), s.Name, shortDate(s.ExchangeOn)),
		Path:  "/amigo-oculto/" + s.ID, Thread: santaThread(s.ID), Channel: channelInvites, TTL: ttlInvite,
	})
}

// santaDrawnText is the whole draw push: it never says whom anyone drew, since a lock screen
// is seen by others.
const santaDrawnText = "O sorteio saiu! Toque para ver quem você tirou."

// pushSantaDrawn tells every member but the organizer (who just drew) that the draw is out.
func (a *App) pushSantaDrawn(ctx context.Context, s santaRow, organizer string) {
	if a.push == nil {
		return
	}
	rows, err := a.db.Query(ctx, `SELECT user_id::text FROM secret_santa_members WHERE secret_santa_id = $1 AND user_id <> $2`, s.ID, organizer)
	if err != nil {
		a.log.Error("push: santa members", "err", err)
		return
	}
	members, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		a.log.Error("push: santa members", "err", err)
		return
	}
	a.queuePush(ctx, members, queuedPush{Title: s.Name, Body: santaDrawnText, Path: "/amigo-oculto/" + s.ID,
		Thread: santaThread(s.ID), Collapse: santaThread(s.ID) + "-sorteio", Channel: channelInvites, TTL: ttlInvite})
}

func retroThread(id string) string { return "retrospectiva-" + id }

// pushRetroInvite: "Ana te convidou para a retrospectiva Firma 2026."
func (a *App) pushRetroInvite(ctx context.Context, rr retroRow, from, to string) {
	if a.push == nil {
		return
	}
	a.queuePush(ctx, []string{to}, queuedPush{
		Title: "Retrospectiva",
		Body:  fmt.Sprintf("%s te convidou para a retrospectiva %s.", a.userLabel(ctx, from), rr.Name),
		Path:  "/retrospectivas/" + rr.ID, Thread: retroThread(rr.ID), Channel: channelInvites, TTL: ttlInvite,
	})
}

// What the push of each phase says. Neither says anything about the votes.
const (
	retroVotingText = "A votação abriu! Toque para votar em cada prêmio."
	retroRevealText = "A revelação começou! Venha ver quem levou cada prêmio."
)

// pushRetroPhase tells every member but the host (who just did it) that the voting opened or
// that the reveal started.
func (a *App) pushRetroPhase(ctx context.Context, rr retroRow, phase string) {
	if a.push == nil {
		return
	}
	rows, err := a.db.Query(ctx, `SELECT user_id::text FROM retro_members WHERE retro_id = $1 AND user_id <> $2`, rr.ID, rr.HostID)
	if err != nil {
		a.log.Error("push: retro members", "err", err)
		return
	}
	members, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		a.log.Error("push: retro members", "err", err)
		return
	}
	body := retroVotingText
	if phase == retroReveal {
		body = retroRevealText
	}
	a.queuePush(ctx, members, queuedPush{Title: rr.Name, Body: body, Path: "/retrospectivas/" + rr.ID,
		Thread: retroThread(rr.ID), Collapse: retroThread(rr.ID) + "-" + phase, Channel: channelInvites, TTL: ttlInvite})
}

// pushFriendRequest: "Duda te mandou um pedido de amizade." from and to are account ids; the
// account service tells Games Night (handleAccountEvent).
func (a *App) pushFriendRequest(ctx context.Context, fromAccount, toAccount string) {
	if a.push == nil {
		return
	}
	var to string
	if err := a.db.QueryRow(ctx, `SELECT id::text FROM users WHERE account_id::text = $1`, toAccount).Scan(&to); err != nil {
		return // never opened Games Night: no phone here to tell
	}
	body := "Você recebeu um pedido de amizade."
	var from string
	if a.db.QueryRow(ctx, `SELECT id::text FROM users WHERE account_id::text = $1`, fromAccount).Scan(&from) == nil {
		body = a.userLabel(ctx, from) + " te mandou um pedido de amizade."
	}
	a.queuePush(ctx, []string{to}, queuedPush{Title: "Pedido de amizade", Body: body, Path: "/amigos",
		Thread: "amigos", Channel: channelInvites, TTL: ttlInvite})
}

// pushMatchStarted tells the players who aren't in the room right now that the host started;
// on an iPhone that can take it, the match's Live Activity starts too.
func (a *App) pushMatchStarted(ctx context.Context, rr roomRow) {
	if a.push == nil {
		return
	}
	rows, err := a.db.Query(ctx, `
		SELECT p.user_id::text FROM room_players p JOIN users u ON u.id = p.user_id AND NOT u.is_bot
		WHERE p.room_id = $1 AND p.user_id <> $2`, rr.ID, currentUser(ctx))
	if err != nil {
		a.log.Error("push: players", "err", err)
		return
	}
	players, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		a.log.Error("push: players", "err", err)
		return
	}
	game, _ := findGame(rr.GameID)
	a.queuePush(ctx, players, queuedPush{
		Title: game.Name,
		Body:  fmt.Sprintf("A partida de %s começou na sala %s! Abra para jogar.", game.Name, rr.Code),
		Path:  "/sala/" + rr.Code, Thread: roomThread(rr.Code), Collapse: roomThread(rr.Code),
		Channel: channelMatch, TTL: ttlMatch, Room: rr.ID, Live: true,
	})
}
