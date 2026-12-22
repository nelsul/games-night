package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Room codes avoid letters and digits that are easy to confuse (0/O, 1/I/L).
const (
	codeAlphabet = "ABCDEFGHJKMNPQRSTUVWXYZ23456789"
	codeLength   = 4
)

func newRoomCode() (string, error) {
	b := make([]byte, codeLength)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(codeAlphabet))))
		if err != nil {
			return "", err
		}
		b[i] = codeAlphabet[n.Int64()]
	}
	return string(b), nil
}

// normalizeCode upper-cases a typed code and checks it could be a room code.
func normalizeCode(s string) (string, bool) {
	s = strings.ToUpper(strings.TrimSpace(s))
	if len(s) != codeLength {
		return "", false
	}
	for _, c := range s {
		if !strings.ContainsRune(codeAlphabet, c) {
			return "", false
		}
	}
	return s, true
}

type RoomPlayer struct {
	PublicUser
	IsHost bool `json:"is_host"`
	Online bool `json:"online"`
	IsBot  bool `json:"is_bot"`
}

type RoomView struct {
	Code      string          `json:"code"`
	Game      Game            `json:"game"`
	Status    string          `json:"status"`
	HostID    string          `json:"host_id"`
	CreatedAt time.Time       `json:"created_at"`
	Options   json.RawMessage `json:"options"`
	Players   []RoomPlayer    `json:"players"`
	Match     any             `json:"match"` // the game's view for the person asking; null without a match, or for someone not in the room
}

type roomRow struct {
	ID     string
	Code   string
	GameID string
	Status string
	HostID string
}

// openRoom finds a room that is still in the lobby or being played.
func (a *App) openRoom(ctx context.Context, q pgx.Tx, code string) (roomRow, error) {
	sql := `SELECT id, code, game, status, host_id FROM rooms WHERE code = $1 AND status IN ('lobby', 'playing', 'finished')`
	var rr roomRow
	var err error
	if q != nil {
		err = q.QueryRow(ctx, sql, code).Scan(&rr.ID, &rr.Code, &rr.GameID, &rr.Status, &rr.HostID)
	} else {
		err = a.db.QueryRow(ctx, sql, code).Scan(&rr.ID, &rr.Code, &rr.GameID, &rr.Status, &rr.HostID)
	}
	return rr, err
}

// openRoomByID reads a room by id inside tx, as long as it is open; pgx.ErrNoRows otherwise.
func openRoomByID(ctx context.Context, tx pgx.Tx, id string) (roomRow, error) {
	var rr roomRow
	err := tx.QueryRow(ctx, `SELECT id, code, game, status, host_id FROM rooms WHERE id = $1 AND status IN ('lobby', 'playing', 'finished')`, id).
		Scan(&rr.ID, &rr.Code, &rr.GameID, &rr.Status, &rr.HostID)
	return rr, err
}

func (a *App) isMember(ctx context.Context, roomID, userID string) (bool, error) {
	var ok bool
	err := a.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM room_players WHERE room_id = $1 AND user_id = $2)`, roomID, userID).Scan(&ok)
	return ok, err
}

func (a *App) roomView(ctx context.Context, roomID string) (RoomView, error) {
	var v RoomView
	var gameID string
	err := a.db.QueryRow(ctx, `SELECT code, game, status, host_id, created_at, options FROM rooms WHERE id = $1`, roomID).
		Scan(&v.Code, &gameID, &v.Status, &v.HostID, &v.CreatedAt, &v.Options)
	if err != nil {
		return v, err
	}
	v.Game, _ = findGame(gameID)
	if v.Game.Maintenance, err = gameMaintenance(ctx, a.db, gameID); err != nil {
		return v, err
	}
	rows, err := a.db.Query(ctx, `
		SELECT u.id, u.name, u.handle, u.avatar_url, u.is_bot FROM room_players p JOIN users u ON u.id = p.user_id
		WHERE p.room_id = $1 ORDER BY p.joined_at, u.id`, roomID)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	online := a.hub.Online(roomID)
	v.Players = []RoomPlayer{}
	for rows.Next() {
		var p RoomPlayer
		var id, name string
		var handle, avatar *string
		if err := rows.Scan(&id, &name, &handle, &avatar, &p.IsBot); err != nil {
			return v, err
		}
		p.PublicUser = a.publicUser(ctx, id, name, handle, avatar)
		p.IsHost = p.ID == v.HostID
		p.Online = online[p.ID] || p.IsBot
		v.Players = append(v.Players, p)
	}
	return v, rows.Err()
}

// matchView is the game's view of the room's current match for one person, or nil.
func (a *App) matchView(ctx context.Context, roomID, gameID, userID string) any {
	e, ok := findEngine(gameID)
	if !ok {
		return nil
	}
	m, err := a.gameView(ctx, e, roomID, userID)
	if err != nil {
		a.log.Error("match view", "room", roomID, "err", err)
		return nil
	}
	return m
}

// matchFor is the match as userID sees it, or nil for someone who isn't in the room: anyone with
// the code may see the room itself (they need it to join), never what is on the table.
func (a *App) matchFor(ctx context.Context, roomID string, v RoomView, userID string) any {
	if !slices.ContainsFunc(v.Players, func(p RoomPlayer) bool { return p.ID == userID }) {
		return nil
	}
	return a.matchView(ctx, roomID, v.Game.ID, userID)
}

// roomViewFor is the room plus the match as userID sees it.
func (a *App) roomViewFor(ctx context.Context, roomID, userID string) (RoomView, error) {
	v, err := a.roomView(ctx, roomID)
	if err != nil {
		return v, err
	}
	v.Match = a.matchFor(ctx, roomID, v, userID)
	return v, nil
}

// broadcastRoom sends everyone connected to the room its current state, each with
// their own view of the match.
func (a *App) broadcastRoom(roomID string) {
	a.roomChanged(roomID) // the apps' turns and Live Activities follow every change
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	v, err := a.roomView(ctx, roomID)
	if err != nil {
		a.log.Error("room view", "room", roomID, "err", err)
		return
	}
	a.hub.SendEach(roomID, func(userID string) any {
		mine := v
		mine.Match = a.matchFor(ctx, roomID, v, userID)
		return map[string]any{"type": "room", "room": mine}
	})
}

// notifyUserRooms refreshes every open room the user is in (after a name or photo change).
func (a *App) notifyUserRooms(ctx context.Context, userID string) {
	rows, err := a.db.Query(ctx, `
		SELECT r.id FROM rooms r JOIN room_players p ON p.room_id = r.id
		WHERE p.user_id = $1 AND r.status IN ('lobby', 'playing', 'finished')`, userID)
	if err != nil {
		return
	}
	var ids []string
	for rows.Next() {
		var id string
		if rows.Scan(&id) == nil {
			ids = append(ids, id)
		}
	}
	rows.Close()
	for _, id := range ids {
		go a.broadcastRoom(id)
	}
}

// handleCreateRoom makes a room with the person as its host. Someone already in another room
// gets a 409 roomConflict, unless they ask to switch (see one_room.go).
func (a *App) handleCreateRoom(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Game   string `json:"game"`
		Switch bool   `json:"switch"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if _, ok := findGame(in.Game); !ok {
		writeError(w, 400, "Esse jogo não existe.")
		return
	}
	ctx := r.Context()
	uid := currentUser(ctx)
	// A game in maintenance stays listed, but nobody can open a table for it.
	if m, err := gameMaintenance(ctx, a.db, in.Game); err != nil {
		a.serverError(w, r, err)
		return
	} else if m != nil {
		writeError(w, 409, maintenanceMsg)
		return
	}
	var roomID string
	var left []leftRoom
	for attempt := 0; ; attempt++ {
		code, err := newRoomCode()
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		var conflict *roomConflict
		roomID, conflict, left, err = a.createRoom(ctx, code, in.Game, uid, in.Switch)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && attempt < 10 {
			continue // that code is taken by another open room: draw again
		}
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		if conflict != nil {
			writeJSON(w, 409, conflict)
			return
		}
		break
	}
	for _, l := range left {
		a.afterLeave(l, uid)
	}
	v, err := a.roomView(ctx, roomID)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 201, v)
}

// createRoom makes the room and puts its host in it, after taking the host out of the room
// they were in when switching. A conflict comes back instead of a room when the host is in
// another room; left is for afterLeave.
func (a *App) createRoom(ctx context.Context, code, game, hostID string, switching bool) (string, *roomConflict, []leftRoom, error) {
	var id string
	var conflict *roomConflict
	var left []leftRoom
	err := a.inTx(ctx, func(tx pgx.Tx) error {
		id, conflict, left = "", nil, nil
		bot, err := lockPerson(ctx, tx, hostID)
		if err != nil {
			return err
		}
		if !bot {
			if err := lockRooms(ctx, tx, hostID, "", false); err != nil {
				return err
			}
			conflict, left, err = a.clearWay(ctx, tx, hostID, "", switching)
			if err != nil {
				return err
			}
			if conflict != nil {
				return errRefused
			}
		}
		if err := tx.QueryRow(ctx, `INSERT INTO rooms (code, game, host_id) VALUES ($1, $2, $3) RETURNING id`, code, game, hostID).Scan(&id); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `INSERT INTO room_players (room_id, user_id) VALUES ($1, $2)`, id, hostID)
		return err
	})
	if errors.Is(err, errRefused) {
		return "", conflict, nil, nil
	}
	if err != nil {
		return "", nil, nil, err
	}
	return id, nil, left, nil
}

type RoomSummary struct {
	Code   string `json:"code"`
	Game   Game   `json:"game"`
	Status string `json:"status"`
	IsHost bool   `json:"is_host"`
	// Players counts everyone at the table, bots included; People only the people. The room
	// closes when the last person leaves, whatever bots are left.
	Players   int       `json:"players"`
	People    int       `json:"people"`
	UpdatedAt time.Time `json:"updated_at"`
}

// handleListRooms lists the open rooms the person is in, their current room first (the same
// one a conflict names). One at most, except for people who joined several before the
// one-room rule: they can still open and leave each, so every one of them is listed (a
// conflict names them all).
func (a *App) handleListRooms(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	uid := currentUser(ctx)
	rows, err := a.db.Query(ctx, `
		SELECT r.code, r.game, r.status, r.host_id = $1, r.updated_at,
			(SELECT count(*) FROM room_players x WHERE x.room_id = r.id),
			(SELECT count(*) FROM room_players x JOIN users u ON u.id = x.user_id WHERE x.room_id = r.id AND NOT u.is_bot)
		FROM rooms r JOIN room_players p ON p.room_id = r.id AND p.user_id = $1
		WHERE r.status IN ('lobby', 'playing', 'finished')
		ORDER BY r.status = 'playing' DESC, r.updated_at DESC`, uid)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	defer rows.Close()
	out := []RoomSummary{}
	for rows.Next() {
		var s RoomSummary
		var gameID string
		if err := rows.Scan(&s.Code, &gameID, &s.Status, &s.IsHost, &s.UpdatedAt, &s.Players, &s.People); err != nil {
			a.serverError(w, r, err)
			return
		}
		s.Game, _ = findGame(gameID)
		out = append(out, s)
	}
	writeJSON(w, 200, out)
}

// roomFromPath reads {code} and loads the open room, writing a 404 when there is none.
func (a *App) roomFromPath(w http.ResponseWriter, r *http.Request) (roomRow, bool) {
	code, ok := normalizeCode(chi.URLParam(r, "code"))
	if !ok {
		writeError(w, 404, "Não encontramos uma sala com esse código.")
		return roomRow{}, false
	}
	rr, err := a.openRoom(r.Context(), nil, code)
	if isNoRows(err) {
		writeError(w, 404, "Não encontramos uma sala com esse código.")
		return rr, false
	} else if err != nil {
		a.serverError(w, r, err)
		return rr, false
	}
	return rr, true
}

func (a *App) handleGetRoom(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.roomFromPath(w, r)
	if !ok {
		return
	}
	v, err := a.roomViewFor(r.Context(), rr.ID, currentUser(r.Context()))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, v)
}

// handleJoinRoom adds the user to the room. Joining a room you are already in is fine; someone
// in another room gets a 409 roomConflict, unless the body asks to switch ({"switch": true}).
func (a *App) handleJoinRoom(w http.ResponseWriter, r *http.Request) {
	code, ok := normalizeCode(chi.URLParam(r, "code"))
	if !ok {
		writeError(w, 404, "Não encontramos uma sala com esse código.")
		return
	}
	switching, ok := readSwitch(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	uid := currentUser(ctx)
	res, err := a.joinRoom(ctx, uid, switching, func(tx pgx.Tx) (roomRow, error) { return a.openRoom(ctx, tx, code) })
	if isNoRows(err) {
		writeError(w, 404, "Não encontramos uma sala com esse código.")
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	if res.refused(w) {
		return
	}
	v, err := a.roomViewFor(ctx, res.room.ID, uid)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, v)
}

// joinResult is how joining a room went: the room, and the refusal (status and message, or a
// conflict with the room the person is already in) when it can't take the person.
type joinResult struct {
	room     roomRow
	status   int
	msg      string
	conflict *roomConflict
}

// refused writes the refusal, if there is one.
func (res joinResult) refused(w http.ResponseWriter) bool {
	switch {
	case res.conflict != nil:
		writeJSON(w, 409, res.conflict)
	case res.status != 0:
		writeError(w, res.status, res.msg)
	default:
		return false
	}
	return true
}

// joinRoom adds uid to the room that find loads in the transaction (by code from the room page,
// by id from an invite link). Someone already in the room just gets it back; anyone else only
// gets in while the room is in the lobby and has a free seat, and only out of any other room:
// switching leaves it on the way (clearWay), otherwise it is a conflict. A room find doesn't
// see, or that closed meanwhile, is pgx.ErrNoRows.
func (a *App) joinRoom(ctx context.Context, uid string, switching bool, find func(tx pgx.Tx) (roomRow, error)) (joinResult, error) {
	var res joinResult
	var left []leftRoom
	joined := false
	err := a.inTx(ctx, func(tx pgx.Tx) error {
		res, left, joined = joinResult{}, nil, false
		bot, err := lockPerson(ctx, tx, uid)
		if err != nil {
			return err
		}
		rr, err := find(tx)
		if err != nil {
			return err
		}
		// This room and the ones uid is in, all at once (see lockRooms); then the room as it is
		// now, since it may have changed (or closed) while waiting.
		if err := lockRooms(ctx, tx, uid, rr.ID, bot); err != nil {
			return err
		}
		if rr, err = openRoomByID(ctx, tx, rr.ID); err != nil {
			return err
		}
		res.room = rr
		var member bool
		var count int
		if err := tx.QueryRow(ctx, `SELECT COALESCE(bool_or(user_id = $2), false), count(*) FROM room_players WHERE room_id = $1`, rr.ID, uid).Scan(&member, &count); err != nil {
			return err
		}
		if member {
			return nil
		}
		game, _ := findGame(rr.GameID)
		if rr.Status != "lobby" {
			res.status, res.msg = 409, "A partida já começou nessa sala."
			return nil
		}
		if count >= game.MaxPlayers {
			res.status, res.msg = 409, "A sala está cheia."
			return nil
		}
		if !bot {
			res.conflict, left, err = a.clearWay(ctx, tx, uid, rr.ID, switching)
			if err != nil {
				return err
			}
			if res.conflict != nil {
				return errRefused
			}
		}
		if _, err := tx.Exec(ctx, `INSERT INTO room_players (room_id, user_id) VALUES ($1, $2)`, rr.ID, uid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE rooms SET updated_at = now() WHERE id = $1`, rr.ID); err != nil {
			return err
		}
		// Joining answers any invite to this room.
		if _, err := tx.Exec(ctx, `UPDATE room_invites SET status = 'accepted' WHERE room_id = $1 AND to_id = $2 AND status = 'pending'`, rr.ID, uid); err != nil {
			return err
		}
		joined = true
		return nil
	})
	if errors.Is(err, errRefused) {
		return res, nil
	}
	if err != nil {
		return res, err
	}
	for _, l := range left {
		a.afterLeave(l, uid)
	}
	if joined {
		go a.broadcastRoom(res.room.ID)
	}
	return res, nil
}

// handleLeaveRoom removes the user (leaveRoom): the next person to have joined becomes host
// if the host leaves, and a room with nobody left is closed so its code can be reused. A match
// being played can't be left, unless nobody has moved in it for an hour: it is then stopped
// first (see one_room.go).
func (a *App) handleLeaveRoom(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.roomFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	uid := currentUser(ctx)
	var l leftRoom
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var err error
		l, err = a.leaveRoom(ctx, tx, rr.ID, uid)
		return err
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if l.refused {
		if rr.HostID == uid {
			writeError(w, 409, "A partida está rolando, e você é o host. Encerre a partida antes de sair.")
		} else {
			writeError(w, 409, "A partida está rolando. Peça para o host encerrar antes de sair. Se ninguém jogar por 1 hora, você pode sair.")
		}
		return
	}
	a.afterLeave(l, uid)
	writeJSON(w, 200, map[string]bool{"ok": true})
}
