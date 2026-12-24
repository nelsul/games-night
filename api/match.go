package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// The hub's side of a match: it checks who may do what in the room (host, member,
// room status) and hands everything about the rules to the room's game engine.

func readRaw(w http.ResponseWriter, r *http.Request) (json.RawMessage, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
	if err != nil || !json.Valid(body) {
		writeError(w, 400, "Requisição inválida.")
		return nil, false
	}
	return body, true
}

// gameError shows rule errors to players and logs anything else.
func (a *App) gameError(w http.ResponseWriter, r *http.Request, err error) {
	var ue games.UserError
	if errors.As(err, &ue) {
		writeError(w, 400, ue.UserMessage())
		return
	}
	a.serverError(w, r, err)
}

// hostRoom loads the room, checks the caller is its host and that it's in one of statuses.
func (a *App) hostRoom(w http.ResponseWriter, r *http.Request, statuses ...string) (roomRow, games.Engine, bool) {
	rr, ok := a.memberRoom(w, r)
	if !ok {
		return rr, nil, false
	}
	if rr.HostID != currentUser(r.Context()) {
		writeError(w, 403, "Só o host pode fazer isso.")
		return rr, nil, false
	}
	if !slices.Contains(statuses, rr.Status) {
		if statuses[0] == "lobby" {
			writeError(w, 409, "A partida já começou.")
		} else {
			writeError(w, 409, "Não há partida rolando nessa sala.")
		}
		return rr, nil, false
	}
	e, ok := findEngine(rr.GameID)
	if !ok {
		writeError(w, 409, "Esse jogo não está disponível.")
		return rr, nil, false
	}
	return rr, e, true
}

func (a *App) respondRoom(w http.ResponseWriter, r *http.Request, roomID string) {
	go a.broadcastRoom(roomID)
	v, err := a.roomViewFor(r.Context(), roomID, currentUser(r.Context()))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, v)
}

func (a *App) handleRoomOptions(w http.ResponseWriter, r *http.Request) {
	rr, e, ok := a.hostRoom(w, r, "lobby")
	if !ok {
		return
	}
	raw, ok := readRaw(w, r)
	if !ok {
		return
	}
	var opts json.RawMessage
	err := guard(rr.GameID, func() (err error) {
		opts, err = e.CheckOptions(raw)
		return err
	})
	if err != nil {
		a.gameError(w, r, err)
		return
	}
	if _, err := a.db.Exec(r.Context(), `UPDATE rooms SET options = $2, updated_at = now() WHERE id = $1`, rr.ID, opts); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.respondRoom(w, r, rr.ID)
}

func (a *App) handleStartMatch(w http.ResponseWriter, r *http.Request) {
	rr, e, ok := a.hostRoom(w, r, "lobby")
	if !ok {
		return
	}
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var status string
		var options json.RawMessage
		if err := tx.QueryRow(ctx, `SELECT status, options FROM rooms WHERE id = $1 FOR UPDATE`, rr.ID).Scan(&status, &options); err != nil {
			return err
		}
		if status != "lobby" {
			return &startError{"A partida já começou."}
		}
		// Not while the game is in maintenance (maintenance.go); matches already being
		// played finish as usual.
		if m, err := gameMaintenance(ctx, tx, rr.GameID); err != nil {
			return err
		} else if m != nil {
			return errMaintenance
		}
		rows, err := tx.Query(ctx, `SELECT user_id::text FROM room_players WHERE room_id = $1 ORDER BY joined_at, user_id`, rr.ID)
		if err != nil {
			return err
		}
		players, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		// Bots left from before a game stopped taking them would never move.
		if _, ok := e.(games.BotPlayer); !ok {
			var bots int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM room_players p JOIN users u ON u.id = p.user_id WHERE p.room_id = $1 AND u.is_bot`, rr.ID).Scan(&bots); err != nil {
				return err
			}
			if bots > 0 {
				return &startError{"Esse jogo não tem bots: tire os bots da sala para começar."}
			}
		}
		if err := asGame(ctx, tx, e, func() error { return e.Start(ctx, tx, rr.ID, players, options, time.Now()) }); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE rooms SET status = 'playing', updated_at = now() WHERE id = $1`, rr.ID); err != nil {
			return err
		}
		// The history keeps who sat down: membership is gone once people leave.
		return recordMatchStart(ctx, tx, rr.ID, e.Info().ID, players)
	})
	if errors.Is(err, errMaintenance) {
		writeError(w, 409, maintenanceMsg)
		return
	}
	if err != nil {
		a.gameError(w, r, err)
		return
	}
	a.wakeBots(rr.ID)
	a.pushMatchStarted(ctx, rr)
	a.wakeWorker(rr.ID)
	a.respondRoom(w, r, rr.ID)
}

type startError struct{ msg string }

func (e *startError) Error() string       { return e.msg }
func (e *startError) UserMessage() string { return e.msg }

func (a *App) handleMatchAction(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRoom(w, r)
	if !ok {
		return
	}
	if rr.Status == "finished" {
		a.lateAction(w, r, rr.ID)
		return
	}
	if rr.Status != "playing" {
		writeError(w, 409, "Não há partida rolando nessa sala.")
		return
	}
	e, ok := findEngine(rr.GameID)
	if !ok {
		writeError(w, 409, "Esse jogo não está disponível.")
		return
	}
	raw, ok := readRaw(w, r)
	if !ok {
		return
	}
	ctx := games.WithHost(r.Context(), rr.HostID)
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		if err := asGame(ctx, tx, e, func() error { return e.Act(ctx, tx, rr.ID, currentUser(ctx), raw, time.Now()) }); err != nil {
			return err
		}
		_, err := markIfOver(ctx, tx, e, rr.ID, true)
		return err
	})
	if err != nil {
		// Refused because someone else's move ended the match while this one was on its way.
		var ue games.UserError
		if errors.As(err, &ue) && a.roomFinished(ctx, rr.ID) {
			a.lateAction(w, r, rr.ID)
			return
		}
		a.gameError(w, r, err)
		return
	}
	a.wakeBots(rr.ID)
	a.wakeWorker(rr.ID)
	a.respondRoom(w, r, rr.ID)
}

// lateAction answers a move that arrived just after the match ended (two people tapped at once):
// it changes nothing and isn't the person's mistake, so they get the room as it ended, not an error.
func (a *App) lateAction(w http.ResponseWriter, r *http.Request, roomID string) {
	v, err := a.roomViewFor(r.Context(), roomID, currentUser(r.Context()))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, v)
}

func (a *App) roomFinished(ctx context.Context, roomID string) bool {
	var status string
	err := a.db.QueryRow(ctx, `SELECT status FROM rooms WHERE id = $1`, roomID).Scan(&status)
	return err == nil && status == "finished"
}

// handleStopMatch closes the current match and takes the room back to the lobby:
// "play again" after the end, or ending a match early.
func (a *App) handleStopMatch(w http.ResponseWriter, r *http.Request) {
	rr, e, ok := a.hostRoom(w, r, "playing", "finished")
	if !ok {
		return
	}
	ctx := r.Context()
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		if err := asGame(ctx, tx, e, func() error { return e.Stop(ctx, tx, rr.ID) }); err != nil {
			return err
		}
		// Ended early: in the history as stopped, never in a ranking. (A finished match is
		// already recorded.)
		if err := recordMatchStopped(ctx, tx, rr.ID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE rooms SET status = 'lobby', updated_at = now() WHERE id = $1`, rr.ID)
		return err
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.respondRoom(w, r, rr.ID)
}

// markIfOver moves the room to "finished" once its match has ended, so people may leave,
// and says whether it has. moved says a player or a bot just made a move: that is activity in
// the room (updated_at), which tells a match being played from an abandoned one (staleMatch).
// Only checking (moved false) changes updated_at only along with the status. The one time the
// room goes from playing to finished, it also records how the match ended (history, ranking,
// achievements).
func markIfOver(ctx context.Context, tx pgx.Tx, e games.Engine, roomID string, moved bool) (bool, error) {
	var over bool
	if err := asGame(ctx, tx, e, func() error {
		var err error
		over, err = e.Over(ctx, tx, roomID)
		return err
	}); err != nil {
		return false, err
	}
	if !over {
		if moved {
			_, err := tx.Exec(ctx, `UPDATE rooms SET updated_at = now() WHERE id = $1`, roomID)
			return false, err
		}
		return false, nil
	}
	// Over keeps answering true on every later call: only the change from playing records it.
	tag, err := tx.Exec(ctx, `UPDATE rooms SET status = 'finished', updated_at = now() WHERE id = $1 AND status = 'playing'`, roomID)
	if err != nil {
		return true, err
	}
	if tag.RowsAffected() == 1 {
		return true, recordMatchEnd(ctx, tx, e, roomID)
	}
	return true, nil
}

// settleRoom brings a playing room's status in line with its match (finished once the
// match is over) and reports whether it is finished.
func (a *App) settleRoom(ctx context.Context, roomID, gameID string) (bool, error) {
	e, ok := findEngine(gameID)
	if !ok {
		return false, nil
	}
	var over bool
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var err error
		over, err = markIfOver(ctx, tx, e, roomID, false)
		return err
	})
	return over, err
}

// settleAllRooms runs at startup and fixes every playing room whose match already ended.
func (a *App) settleAllRooms(ctx context.Context) {
	rows, err := a.db.Query(ctx, `SELECT id::text, game FROM rooms WHERE status = 'playing'`)
	if err != nil {
		a.log.Error("settle rooms", "err", err)
		return
	}
	type room struct{ id, game string }
	var list []room
	for rows.Next() {
		var r room
		if rows.Scan(&r.id, &r.game) == nil {
			list = append(list, r)
		}
	}
	rows.Close()
	for _, r := range list {
		if finished, err := a.settleRoom(ctx, r.id, r.game); err != nil {
			a.log.Error("settle room", "room", r.id, "err", err)
		} else if finished {
			a.log.Info("room marked finished", "room", r.id)
		}
	}
}
