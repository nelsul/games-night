package main

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// What the phone apps (mobile/, CONTRACT.md) ask the hub for, beyond the site's own API: where
// to push (devices, Live Activity tokens), the lock-screen summary of a match (MatchState),
// the widgets' snapshot (WidgetData), and the files that let the apps open the site's links.

// MatchState is a match as one person's lock screen shows it (a Live Activity on iOS, a live
// notification on Android). Everything in it is public to the whole table; it stays far under
// the 4 KB a Live Activity may hold.
type MatchState struct {
	Game     string      `json:"game"`
	Title    string      `json:"title"`
	Status   string      `json:"status"`
	YourTurn bool        `json:"yourTurn"`
	Rows     []games.Row `json:"rows"`
	Progress *float64    `json:"progress"` // 0..1, null when the game doesn't say
	EndsAt   *int64      `json:"endsAt"`   // unix seconds of the current timer's end, or null
	Over     bool        `json:"over"`
}

// Lock-screen limits: a person sees at most 4 rows, and every text is short.
const (
	maxRows      = 4
	maxStateText = 80
	maxRowText   = 40
)

// matchState turns a game's glance (nil for games without a games.Glancer) into what me sees.
func matchState(game string, g *games.Glance, over bool, me string) MatchState {
	s := MatchState{Game: game, Title: "Partida em andamento", Rows: []games.Row{}, Over: over}
	if over {
		s.Title = "Fim de jogo"
	}
	if g == nil {
		return s
	}
	if g.Title != "" && !over { // a finished match always reads "Fim de jogo"
		s.Title = clip(g.Title, maxStateText)
	}
	s.Status = clip(g.Status, maxStateText)
	s.YourTurn = !over && g.Waiting[me] != ""
	for _, r := range append(append([]games.Row{}, g.Shared...), g.Rows[me]...) {
		if len(s.Rows) == maxRows {
			break
		}
		s.Rows = append(s.Rows, games.Row{Label: clip(r.Label, maxRowText), Value: clip(r.Value, maxRowText)})
	}
	if p := g.Progress; p > 0 && !math.IsNaN(p) {
		p = min(p, 1)
		s.Progress = &p
	}
	if !g.EndsAt.IsZero() && !over {
		t := g.EndsAt.Unix()
		s.EndsAt = &t
	}
	return s
}

// clip cuts s to n letters, with an ellipsis when it had more.
func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	r := []rune(s)
	return strings.TrimSpace(string(r[:n-1])) + "…"
}

// engine finds a room's game for what runs in the background (views, glances, bots, jobs);
// tests swap in games of their own.
func (a *App) engine(id string) (games.Engine, bool) {
	if a.engines != nil {
		return a.engines(id)
	}
	return findEngine(id)
}

// roomGlance is the room's game and its match's glance: nil without a match running or
// finished, or when the game has no games.Glancer. The game reads its own tables as itself.
func (a *App) roomGlance(ctx context.Context, roomID, gameID, status string) (games.Info, *games.Glance, error) {
	e, ok := a.engine(gameID)
	if !ok {
		return games.Info{ID: gameID, Name: gameID}, nil, nil
	}
	gl, ok := e.(games.Glancer)
	if !ok || (status != "playing" && status != "finished") {
		return e.Info(), nil, nil
	}
	var g *games.Glance
	err := pgx.BeginTxFunc(ctx, a.db, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		return asGame(ctx, tx, e, func() error {
			var err error
			g, err = gl.Glance(ctx, tx, roomID)
			return err
		})
	})
	return e.Info(), g, err
}

// handleGlance is GET /api/rooms/{code}/glance: the match as my lock screen shows it, or 204
// when the room has no match (in the lobby). A finished match comes with over: true.
func (a *App) handleGlance(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRoom(w, r)
	if !ok {
		return
	}
	if rr.Status != "playing" && rr.Status != "finished" {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	info, g, err := a.roomGlance(r.Context(), rr.ID, rr.GameID, rr.Status)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, matchState(info.Name, g, rr.Status == "finished", currentUser(r.Context())))
}

// pushTokenRe is what an APNs token (hex), a Live Activity token (hex) or an FCM token may
// look like.
var (
	pushTokenRe = regexp.MustCompile(`^[A-Za-z0-9_.:\-]{8,400}$`)
	bundleIDRe  = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.\-]{2,119}$`)
)

// maxDevices is how many phones (and Live Activities per room) one person keeps: the newest
// win. Old phones that never logged out drop off, and made-up tokens can't pile up for the
// push loop to send to.
const maxDevices = 10

// handleAddDevice is POST /api/me/devices {token, platform, app, sandbox, liveStart?}: this
// phone gets my pushes. A token belongs to one person: signing in as someone else on the
// phone moves it. An iPhone may add its Live Activity start token (liveStart), so a match that
// begins shows up on its lock screen; "" drops it (Live Activities turned off), and without
// the field the phone keeps the one it gave before. A start token belongs to one phone: a row
// that had it before (an old push token of the same phone) loses it.
func (a *App) handleAddDevice(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Token     string  `json:"token"`
		Platform  string  `json:"platform"`
		App       string  `json:"app"`
		Sandbox   bool    `json:"sandbox"`
		LiveStart *string `json:"liveStart"` // nil: keep; "": drop
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Token = strings.TrimSpace(in.Token)
	if in.App == "" {
		in.App = appID
	}
	if in.LiveStart != nil {
		*in.LiveStart = strings.TrimSpace(*in.LiveStart)
	}
	if !pushTokenRe.MatchString(in.Token) || (in.Platform != "ios" && in.Platform != "android") || !bundleIDRe.MatchString(in.App) ||
		(in.LiveStart != nil && *in.LiveStart != "" && (in.Platform != "ios" || !pushTokenRe.MatchString(*in.LiveStart))) {
		writeError(w, 400, "Aparelho inválido.")
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		// $6: NULL keeps the start token, '' drops it.
		if _, err := tx.Exec(ctx, `
			INSERT INTO devices (token, user_id, platform, app, sandbox, live_start) VALUES ($1, $2, $3, $4, $5, nullif($6, ''))
			ON CONFLICT (token) DO UPDATE SET user_id = $2, platform = $3, app = $4, sandbox = $5,
				live_start = CASE WHEN $6::text IS NULL THEN devices.live_start ELSE nullif($6, '') END, updated_at = now()`,
			in.Token, me, in.Platform, in.App, in.Sandbox, in.LiveStart); err != nil {
			return err
		}
		if in.LiveStart != nil && *in.LiveStart != "" {
			if _, err := tx.Exec(ctx, `UPDATE devices SET live_start = NULL WHERE live_start = $1 AND token <> $2`, *in.LiveStart, in.Token); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `
			DELETE FROM devices WHERE user_id = $1 AND token NOT IN (
				SELECT token FROM devices WHERE user_id = $1 ORDER BY token = $2 DESC, updated_at DESC, token LIMIT $3)`,
			me, in.Token, maxDevices)
		return err
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// pathToken reads a push token from the path; clients may percent-encode it (FCM's ":").
func pathToken(r *http.Request) string {
	t, err := url.PathUnescape(chi.URLParam(r, "token"))
	if err != nil {
		return ""
	}
	return t
}

// handleRemoveDevice is DELETE /api/me/devices/{token}: on logout, this phone stops getting my
// pushes. Someone else's token stays theirs.
func (a *App) handleRemoveDevice(w http.ResponseWriter, r *http.Request) {
	if _, err := a.db.Exec(r.Context(), `DELETE FROM devices WHERE token = $1 AND user_id = $2`, pathToken(r), currentUser(r.Context())); err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// handleAddActivity is POST /api/rooms/{code}/activity {token, sandbox}: the push token of a
// Live Activity of mine for this room's match, so the server can keep it up to date. Each
// phone has its own; a token sent again for another room or person moves there.
func (a *App) handleAddActivity(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRoom(w, r)
	if !ok {
		return
	}
	var in struct {
		Token   string `json:"token"`
		Sandbox bool   `json:"sandbox"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Token = strings.TrimSpace(in.Token)
	if !pushTokenRe.MatchString(in.Token) {
		writeError(w, 400, "Token inválido.")
		return
	}
	if rr.Status != "playing" {
		writeError(w, 409, "Não há partida rolando nessa sala.")
		return
	}
	if err := a.addActivity(r.Context(), rr.ID, currentUser(r.Context()), in.Token, in.Sandbox); err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// handleActivityKey is POST /api/live-activities {key, token}, with no session: the push token
// of a Live Activity the server started (sendMatchStart), with the key that came in its
// attributes. iOS wakes the app in the background to report it, so there may be no web view
// and no cookie. A key is good while its match runs.
func (a *App) handleActivityKey(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Key   string `json:"key"`
		Token string `json:"token"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	in.Token = strings.TrimSpace(in.Token)
	if !pushTokenRe.MatchString(in.Token) || in.Key == "" || len(in.Key) > 64 {
		writeError(w, 400, "Token inválido.")
		return
	}
	ctx := r.Context()
	var roomID, userID string
	var sandbox bool
	err := a.db.QueryRow(ctx, `
		SELECT k.room_id::text, k.user_id::text, k.sandbox FROM live_starts k JOIN rooms r ON r.id = k.room_id
		JOIN room_players p ON p.room_id = k.room_id AND p.user_id = k.user_id
		WHERE k.key = $1 AND r.status = 'playing' AND k.created_at > now() - interval '12 hours'`, in.Key).Scan(&roomID, &userID, &sandbox)
	if isNoRows(err) {
		writeError(w, 404, "Essa partida já acabou.")
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	if err := a.addActivity(ctx, roomID, userID, in.Token, sandbox); err != nil {
		a.serverError(w, r, err)
		return
	}
	// Whatever changed since the start goes out now.
	a.roomChanged(roomID)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// addActivity keeps a Live Activity's push token for someone's view of a room's match. A token
// sent again for another room or person moves there; each person keeps their newest 10 per room.
func (a *App) addActivity(ctx context.Context, roomID, userID, token string, sandbox bool) error {
	var moved bool
	var dropped []string
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var oldRoom, oldUser string
		err := tx.QueryRow(ctx, `SELECT room_id::text, user_id::text FROM live_activities WHERE token = $1 FOR UPDATE`, token).Scan(&oldRoom, &oldUser)
		if err != nil && !isNoRows(err) {
			return err
		}
		moved = err == nil && (oldRoom != roomID || oldUser != userID)
		if _, err := tx.Exec(ctx, `
			INSERT INTO live_activities (room_id, user_id, token, sandbox) VALUES ($1, $2, $3, $4)
			ON CONFLICT (token) DO UPDATE SET room_id = $1, user_id = $2, sandbox = $4, updated_at = now()`, roomID, userID, token, sandbox); err != nil {
			return err
		}
		rows, err := tx.Query(ctx, `
			DELETE FROM live_activities WHERE room_id = $1 AND user_id = $2 AND token NOT IN (
				SELECT token FROM live_activities WHERE room_id = $1 AND user_id = $2
				ORDER BY token = $3 DESC, updated_at DESC, token LIMIT $4)
			RETURNING token`, roomID, userID, token, maxDevices)
		if err != nil {
			return err
		}
		dropped, err = pgx.CollectRows(rows, pgx.RowTo[string])
		return err
	})
	if err != nil {
		return err
	}
	if a.push != nil {
		// What the loop knew of this token was for another room or person; an end due there
		// must not end the activity it now belongs to.
		if moved {
			a.push.forgetActivity(token)
		}
		for _, t := range dropped {
			a.push.forgetActivity(t)
		}
	}
	return nil
}

// handleRemoveActivity is DELETE /api/rooms/{code}/activity[?token=]: the app ended my Live
// Activity for this room, the one with that token, or all of mine there without one (another
// phone's stays when the token is known). It works on rooms already closed too.
func (a *App) handleRemoveActivity(w http.ResponseWriter, r *http.Request) {
	code, ok := normalizeCode(chi.URLParam(r, "code"))
	if !ok {
		writeError(w, 404, "Não encontramos uma sala com esse código.")
		return
	}
	var token *string // nil: every one of mine in the room
	if q := r.URL.Query(); q.Has("token") {
		t := strings.TrimSpace(q.Get("token"))
		if !pushTokenRe.MatchString(t) {
			writeError(w, 400, "Token inválido.")
			return
		}
		token = &t
	}
	ctx := r.Context()
	rows, err := a.db.Query(ctx, `DELETE FROM live_activities la USING rooms r
		WHERE r.id = la.room_id AND r.code = $1 AND la.user_id = $2 AND ($3::text IS NULL OR la.token = $3)
		RETURNING la.token`, code, currentUser(ctx), token)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	tokens, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if a.push != nil {
		for _, t := range tokens {
			a.push.forgetActivity(t)
		}
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// WidgetData is the widgets' snapshot (CONTRACT.md). The app saves it for its widgets, which
// count the days to the exchange themselves. Never who drew whom.
type WidgetData struct {
	UpdatedAt time.Time    `json:"updatedAt"`
	Santa     *WidgetSanta `json:"santa"`
	Match     *WidgetMatch `json:"match"`
	Inbox     int          `json:"inbox"`
}

type WidgetSanta struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	ExchangeOn string `json:"exchangeOn"`
	Drawn      bool   `json:"drawn"`
}

type WidgetMatch struct {
	Room     string `json:"room"`
	Game     string `json:"game"`
	GameID   string `json:"gameId"`
	Status   string `json:"status"` // lobby or playing
	YourTurn bool   `json:"yourTurn"`
	Line     string `json:"line"`
}

// handleWidget is GET /api/me/widget: my soonest Secret Santa exchange (today or later), my
// current room (a match being played first, else a lobby), and how many invites wait for me.
func (a *App) handleWidget(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	me := currentUser(ctx)
	out := WidgetData{UpdatedAt: time.Now().UTC().Truncate(time.Second)}

	var s WidgetSanta
	err := a.db.QueryRow(ctx, `
		SELECT s.id::text, s.name, to_char(s.exchange_on, 'YYYY-MM-DD'), s.drawn_at IS NOT NULL
		FROM secret_santas s JOIN secret_santa_members m ON m.secret_santa_id = s.id AND m.user_id = $1
		WHERE s.exchange_on >= `+santaToday+`
		ORDER BY s.exchange_on, s.created_at LIMIT 1`, me).Scan(&s.ID, &s.Name, &s.ExchangeOn, &s.Drawn)
	if err != nil && !isNoRows(err) {
		a.serverError(w, r, err)
		return
	} else if err == nil {
		out.Santa = &s
	}

	// Rooms nobody touched for 12 hours (a lobby left open) stay off the widgets.
	var roomID, code, gameID, status string
	var players int
	err = a.db.QueryRow(ctx, `
		SELECT r.id::text, r.code, r.game, r.status, (SELECT count(*) FROM room_players x WHERE x.room_id = r.id)
		FROM rooms r JOIN room_players p ON p.room_id = r.id AND p.user_id = $1
		WHERE r.status IN ('lobby', 'playing') AND r.updated_at > now() - interval '12 hours'
		ORDER BY r.status = 'playing' DESC, r.updated_at DESC LIMIT 1`, me).Scan(&roomID, &code, &gameID, &status, &players)
	if err != nil && !isNoRows(err) {
		a.serverError(w, r, err)
		return
	} else if err == nil {
		info, g, err := a.roomGlance(ctx, roomID, gameID, status)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		m := &WidgetMatch{Room: code, Game: info.Name, GameID: gameID, Status: status}
		if status == "lobby" {
			m.Line = "Sala de espera · " + people(players)
		} else {
			st := matchState(info.Name, g, false, me)
			m.YourTurn = st.YourTurn
			m.Line = joinLine(st.Title, st.Status)
		}
		out.Match = m
	}

	// The same invites the inbox lists (handleInbox, santaInbox, retroInbox). Friend requests live at the
	// account service, which the browser asks itself: the app adds those.
	err = a.db.QueryRow(ctx, `
		SELECT
			(SELECT count(*) FROM room_invites i JOIN rooms r ON r.id = i.room_id AND r.status = 'lobby'
			 WHERE i.to_id = $1 AND i.status = 'pending'
			   AND NOT EXISTS (SELECT 1 FROM room_players p WHERE p.room_id = r.id AND p.user_id = $1))
			+
			(SELECT count(*) FROM secret_santa_invites i JOIN secret_santas s ON s.id = i.secret_santa_id AND s.drawn_at IS NULL
			 WHERE i.to_id = $1 AND i.status = 'pending'
			   AND NOT EXISTS (SELECT 1 FROM secret_santa_members m WHERE m.secret_santa_id = s.id AND m.user_id = $1))
			+
			(SELECT count(*) FROM retro_invites i JOIN retros t ON t.id = i.retro_id AND t.status = 'open'
			 WHERE i.to_id = $1 AND i.status = 'pending'
			   AND NOT EXISTS (SELECT 1 FROM retro_members m WHERE m.retro_id = t.id AND m.user_id = $1))`, me).Scan(&out.Inbox)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, out)
}

func people(n int) string {
	if n == 1 {
		return "1 pessoa"
	}
	return fmt.Sprintf("%d pessoas", n)
}

// joinLine is "Rodada 7 de 20 · Vez de Ana", leaving out empty parts.
func joinLine(parts ...string) string {
	var out []string
	for _, p := range parts {
		if p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " · ")
}

// The site's links open in the apps (universal links on iOS, app links on Android) only when
// these two files vouch for them. Both are 404 until their settings exist.
var appLinkPaths = []string{"/convite/*", "/sala/*", "/amigo-oculto/*", "/retrospectivas/*"}

// handleAppleAppSite is GET /.well-known/apple-app-site-association (APPLE_TEAM_ID).
func (a *App) handleAppleAppSite(w http.ResponseWriter, r *http.Request) {
	if a.cfg.AppleTeamID == "" {
		writeError(w, 404, "Não encontrado.")
		return
	}
	components := make([]map[string]string, 0, len(appLinkPaths))
	for _, p := range appLinkPaths {
		components = append(components, map[string]string{"/": p})
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	writeJSON(w, 200, map[string]any{"applinks": map[string]any{"details": []any{
		map[string]any{"appIDs": []string{a.cfg.AppleTeamID + "." + appID}, "components": components},
	}}})
}

// handleAssetLinks is GET /.well-known/assetlinks.json (ANDROID_CERT_SHA256: the signing
// certificates' SHA-256 fingerprints).
func (a *App) handleAssetLinks(w http.ResponseWriter, r *http.Request) {
	if len(a.cfg.AndroidCertSHA256) == 0 {
		writeError(w, 404, "Não encontrado.")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=3600")
	writeJSON(w, 200, []any{map[string]any{
		"relation": []string{"delegate_permission/common.handle_all_urls"},
		"target": map[string]any{
			"namespace":                "android_app",
			"package_name":             appID,
			"sha256_cert_fingerprints": a.cfg.AndroidCertSHA256,
		},
	}})
}

// certList reads a comma list of fingerprints, upper case, without blanks.
func certList(s string) []string {
	var out []string
	for _, f := range strings.Split(s, ",") {
		if f = strings.ToUpper(strings.TrimSpace(f)); f != "" {
			out = append(out, f)
		}
	}
	return out
}
