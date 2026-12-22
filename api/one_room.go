package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// One room at a time: a person is in at most one open room (lobby, playing or finished).
// Bots are exempt: they are shared users that sit in many rooms at once.
//
// Creating a room, or joining another one (by code, invite or invite link), while in a room
// is refused with a 409 that names the room they are in (roomConflict), unless the request
// asks to switch ({"switch": true}). Switching leaves the old room exactly as
// POST /rooms/{code}/leave does, in the same transaction as the join or create. One person's
// joins and creates run one at a time (their users row is locked first), so two tabs can't
// put them in two rooms. Then every room involved (the one they go into and the ones they are
// in) is locked at once, in one order, so two people switching into each other's rooms wait
// for each other instead of deadlocking. Going back into your own room is always fine.
//
// A match being played can't be left: the host ends it first. The escape is a stale match,
// one nobody has made a move in for an hour (rooms.updated_at, which every player's and bot's
// move bumps). Leaving it, directly or by switching, first stops it as the host's stop would
// (the game closes it and the room goes back to the lobby), so nobody stays stuck in a match
// whose table went home.
//
// People who joined several rooms before this rule stay in them until they leave each one:
// nothing is migrated, only new memberships are checked. Their 409 names every one of them,
// since switching leaves them all.

// staleMatch is how long a match goes without a move before anyone in it may leave (SQL).
const staleMatch = `interval '1 hour'`

// errRefused rolls back a transaction that turned out to be a refusal after it changed
// something (leaving one room, then finding the next can't be left).
var errRefused = errors.New("refused")

// CurrentRoom is the room someone is already in, sent when they try to get into another.
type CurrentRoom struct {
	Code   string `json:"code"`
	Game   Game   `json:"game"`
	Status string `json:"status"`
	// CanLeave says switching takes them out of it: false while its match is being played
	// (unless nobody has moved in it for an hour).
	CanLeave bool `json:"can_leave"`
	// IsHost says they host it: a match they can't leave is theirs to end.
	IsHost bool `json:"is_host"`
}

// roomConflict is the 409 for someone who is already in another room.
type roomConflict struct {
	Error   string      `json:"error"`
	Current CurrentRoom `json:"current"`
	// Others are the rest of the rooms they are in, only for people who joined several before
	// the one-room rule: switching leaves every one of them.
	Others []CurrentRoom `json:"others,omitempty"`
}

// newConflict names the rooms someone is in (one at least), the one that matters most first:
// a match being played, or else the newest.
func newConflict(held []heldRoom) *roomConflict {
	c := &roomConflict{Current: held[0].CurrentRoom}
	for _, h := range held[1:] {
		c.Others = append(c.Others, h.CurrentRoom)
	}
	name := func(r CurrentRoom) string {
		if r.Game.Name == "" {
			return r.Code
		}
		return r.Code + " (" + r.Game.Name + ")"
	}
	switch {
	case !c.Current.CanLeave && c.Current.IsHost:
		c.Error = "A partida na sala " + name(c.Current) + " está rolando, e você é o host. Encerre a partida antes de entrar em outra sala."
	case !c.Current.CanLeave:
		c.Error = "A partida na sala " + name(c.Current) + " está rolando. Volte para ela ou peça para o host encerrar antes de entrar em outra sala."
	case len(held) == 1:
		c.Error = "Você já está na sala " + name(c.Current) + ". Saia dela para entrar em outra."
	default:
		names := make([]string, len(held))
		for i, h := range held {
			names[i] = name(h.CurrentRoom)
		}
		c.Error = "Você já está nas salas " + strings.Join(names[:len(names)-1], ", ") + " e " + names[len(names)-1] +
			". Saia delas para entrar em outra."
	}
	return c
}

type heldRoom struct {
	id string
	CurrentRoom
}

type rowsQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// roomsOf lists the open rooms uid is in, other than the room except (an id, or ""): the one
// with a match being played first, then the newest. There is one at most, except for people
// who joined several before the one-room rule.
func roomsOf(ctx context.Context, q rowsQuerier, uid, except string) ([]heldRoom, error) {
	rows, err := q.Query(ctx, `
		SELECT r.id::text, r.code, r.game, r.status, r.status <> 'playing' OR r.updated_at < now() - `+staleMatch+`, r.host_id = $1
		FROM rooms r JOIN room_players p ON p.room_id = r.id AND p.user_id = $1
		WHERE r.status IN ('lobby', 'playing', 'finished') AND r.id::text <> $2::text
		ORDER BY r.status = 'playing' DESC, r.updated_at DESC, r.id`, uid, except)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []heldRoom
	for rows.Next() {
		var h heldRoom
		var gameID string
		if err := rows.Scan(&h.id, &h.Code, &gameID, &h.Status, &h.CanLeave, &h.IsHost); err != nil {
			return nil, err
		}
		h.Game, _ = findGame(gameID)
		if h.Game.ID == "" {
			h.Game = Game{ID: gameID, Name: gameID}
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// lockPerson locks uid's users row for the rest of tx, so one person's joins and creates run
// one at a time, and says whether uid is a bot. Lock it before any room (lockRooms), always in
// that order. FOR NO KEY UPDATE keeps rows that only point at the person (an invite to them,
// say) from waiting on it.
func lockPerson(ctx context.Context, tx pgx.Tx, uid string) (bool, error) {
	var bot bool
	err := tx.QueryRow(ctx, `SELECT is_bot FROM users WHERE id = $1 FOR NO KEY UPDATE`, uid).Scan(&bot)
	return bot, err
}

// lockRooms locks every room a join or create may touch, all at once and in one order (by id):
// target, the room uid goes into (an id, or "" for one about to be created), and every open
// room uid is in, which switching leaves (none for a bot: bots are in any number of rooms).
// Locking one room at a time, the new one and then the old, let two people switching into each
// other's rooms each hold the room the other one needed. uid must be locked first (lockPerson),
// so no room joins the list meanwhile. A room can change while waiting for its lock: read it
// again afterwards.
func lockRooms(ctx context.Context, tx pgx.Tx, uid, target string, bot bool) error {
	_, err := tx.Exec(ctx, `
		SELECT id FROM rooms
		WHERE id = NULLIF($2, '')::uuid
			OR (NOT $3 AND status IN ('lobby', 'playing', 'finished') AND id IN (SELECT room_id FROM room_players WHERE user_id = $1))
		ORDER BY id FOR UPDATE`, uid, target, bot)
	return err
}

// inTx runs fn in a transaction, and again (three tries in all) if Postgres ends it to break a
// deadlock. Rooms are locked in one order (lockRooms), so that is only a safety net. fn must
// start from scratch each time.
func (a *App) inTx(ctx context.Context, fn func(tx pgx.Tx) error) error {
	for try := 1; ; try++ {
		err := pgx.BeginFunc(ctx, a.db, fn)
		var pgErr *pgconn.PgError
		if try < 3 && errors.As(err, &pgErr) && pgErr.Code == "40P01" {
			a.log.Warn("deadlock, trying again", "try", try)
			continue
		}
		return err
	}
}

// clearWay gets uid, already locked with lockPerson and lockRooms, ready to go into another room
// (except, or "" for a room about to be created). Someone in no other room is ready. Someone in
// one gets a conflict, unless switching: then they leave it, or every one of them for someone
// from before the rule. A room they can't leave (a match being played) is a conflict too, and
// the caller must roll tx back, since rooms before it may have been left already. left is for
// afterLeave once tx commits.
func (a *App) clearWay(ctx context.Context, tx pgx.Tx, uid, except string, switching bool) (*roomConflict, []leftRoom, error) {
	held, err := roomsOf(ctx, tx, uid, except)
	if err != nil || len(held) == 0 {
		return nil, nil, err
	}
	if !switching {
		return newConflict(held), nil, nil
	}
	var left []leftRoom
	for i, h := range held {
		l, err := a.leaveRoom(ctx, tx, h.id, uid)
		if err != nil {
			return nil, nil, err
		}
		if l.refused {
			// Nothing is left after all (tx rolls back): that room first, then the rest.
			h.CanLeave = false
			rest := append([]heldRoom{h}, held[:i]...)
			return newConflict(append(rest, held[i+1:]...)), nil, nil
		}
		left = append(left, l)
	}
	return nil, left, nil
}

// leftRoom is how leaving a room went.
type leftRoom struct {
	id      string
	member  bool // the person was in it: leaving a room you're not in changes nothing
	refused bool // its match is being played: the person stays
	stopped bool // its match was stale and got stopped on the way out
	closed  bool // nobody but bots was left, so the room closed
}

// leaveRoom takes uid out of a room inside tx, for POST /rooms/{code}/leave and for switching
// rooms. When the host leaves, the role goes back to whoever they were standing in for
// (host.go), or else to the next person to have joined; a room with nobody
// but bots left closes, so its code can be reused. A match being played can't be left
// (refused), unless it is stale: then it is stopped first, as the host's stop would. Once tx
// commits, afterLeave tells the room.
func (a *App) leaveRoom(ctx context.Context, tx pgx.Tx, roomID, uid string) (leftRoom, error) {
	l := leftRoom{id: roomID}
	var status, gameID, hostID string
	var stale bool
	if err := tx.QueryRow(ctx, `SELECT status, game, host_id::text, updated_at < now() - `+staleMatch+` FROM rooms WHERE id = $1 FOR UPDATE`, roomID).
		Scan(&status, &gameID, &hostID, &stale); err != nil {
		return l, err
	}
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM room_players WHERE room_id = $1 AND user_id = $2)`, roomID, uid).Scan(&l.member); err != nil || !l.member {
		return l, err
	}
	if status == "playing" {
		e, known := findEngine(gameID)
		over := false
		if known {
			// The match may have ended without the room noticing (matches that ended before
			// rooms had a "finished" status): ask the game first.
			var err error
			if over, err = markIfOver(ctx, tx, e, roomID, false); err != nil {
				return l, err
			}
		}
		if !over {
			if !stale {
				l.refused = true
				return l, nil
			}
			// Nobody has moved for an hour: the table went home. Stop the match as the host's
			// stop would, so nobody stays stuck in it.
			if known {
				if err := asGame(ctx, tx, e, func() error { return e.Stop(ctx, tx, roomID) }); err != nil {
					return l, err
				}
			}
			// In the history as stopped, never in a ranking.
			if err := recordMatchStopped(ctx, tx, roomID); err != nil {
				return l, err
			}
			if _, err := tx.Exec(ctx, `UPDATE rooms SET status = 'lobby', updated_at = now() WHERE id = $1`, roomID); err != nil {
				return l, err
			}
			l.stopped = true
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM room_players WHERE room_id = $1 AND user_id = $2`, roomID, uid); err != nil {
		return l, err
	}
	var next *string
	// The next host is the one this host was standing in for, or the next to have joined; bots never host, and a room with only
	// bots left is closed.
	if err := tx.QueryRow(ctx, `SELECT p.user_id::text FROM room_players p JOIN users u ON u.id = p.user_id JOIN rooms r ON r.id = p.room_id
		WHERE p.room_id = $1 AND NOT u.is_bot ORDER BY p.user_id = r.host_from DESC NULLS LAST, p.joined_at, p.user_id LIMIT 1`, roomID).Scan(&next); err != nil && !isNoRows(err) {
		return l, err
	}
	var err error
	switch {
	case next == nil:
		l.closed = true
		_, err = tx.Exec(ctx, `UPDATE rooms SET status = 'closed', updated_at = now() WHERE id = $1`, roomID)
	case hostID == uid:
		_, err = tx.Exec(ctx, `UPDATE rooms SET host_id = $2, host_from = NULL, updated_at = now() WHERE id = $1`, roomID, *next)
	default:
		// The room no longer goes back to someone who left it.
		_, err = tx.Exec(ctx, `UPDATE rooms SET host_from = NULLIF(host_from, $2), updated_at = now() WHERE id = $1`, roomID, uid)
	}
	return l, err
}

// afterLeave runs once a leave is committed: the person's sockets on the room close, and
// whoever is still there gets the room (back in the lobby, if its stale match was stopped).
func (a *App) afterLeave(l leftRoom, uid string) {
	if !l.member || l.refused {
		return
	}
	if l.stopped {
		a.log.Info("stale match stopped", "room", l.id)
	}
	a.hub.Kick(l.id, uid)
	if l.closed {
		a.roomChanged(l.id) // closed: its Live Activities end
	} else {
		go a.roomPresence(l.id) // whoever hosts now may be gone
	}
}

// readSwitch reads an optional {"switch": true} body: the person agreed to leave their room for
// this one. No body (or {}) is false; anything else malformed is a 400.
func readSwitch(w http.ResponseWriter, r *http.Request) (bool, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1<<10))
	if err != nil {
		writeError(w, 400, "Requisição inválida.")
		return false, false
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return false, true
	}
	var in struct {
		Switch bool `json:"switch"`
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&in); err != nil {
		writeError(w, 400, "Requisição inválida.")
		return false, false
	}
	return in.Switch, true
}
