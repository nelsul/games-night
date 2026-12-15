package main

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/nelsul/games-night/api/games"
)

// Games in maintenance. An admin can take a game off the table for a while (a bug in its
// rules, say): it stays in the catalog and its page stays open, but nobody can create a room
// for it or start a match of it (handleCreateRoom, handleStartMatch) until an admin puts it
// back. Matches already being played are left to finish, and their rooms can still go back
// to the lobby; they just can't start the next one.

const (
	maintenanceMsg     = "Este jogo está em manutenção. Tente de novo mais tarde."
	maintenanceNoteMax = 200
)

var errMaintenance = errors.New("game in maintenance")

// Maintenance says a game is in maintenance, since when and why (a short pt-BR note,
// possibly empty, that players see).
type Maintenance struct {
	Note  string    `json:"note"`
	Since time.Time `json:"since"`
}

// gameMaintenance is the game's maintenance, or nil while it can be played.
func gameMaintenance(ctx context.Context, q games.Querier, game string) (*Maintenance, error) {
	var m Maintenance
	err := q.QueryRow(ctx, `SELECT note, since FROM game_maintenance WHERE game = $1`, game).Scan(&m.Note, &m.Since)
	if isNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// maintenanceByGame is every game in maintenance, by id.
func (a *App) maintenanceByGame(ctx context.Context) (map[string]*Maintenance, error) {
	rows, err := a.db.Query(ctx, `SELECT game, note, since FROM game_maintenance`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]*Maintenance{}
	for rows.Next() {
		var id string
		var m Maintenance
		if err := rows.Scan(&id, &m.Note, &m.Since); err != nil {
			return nil, err
		}
		out[id] = &m
	}
	return out, rows.Err()
}

// AdminGame is a game as the admins' page lists it.
type AdminGame struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Maintenance *Maintenance `json:"maintenance"` // null while it can be played
	SetBy       string       `json:"set_by,omitempty"`
	Playing     int          `json:"playing"` // matches being played right now
}

func (a *App) adminGames(ctx context.Context) ([]AdminGame, error) {
	type row struct {
		m     Maintenance
		setBy string
	}
	inMaint := map[string]row{}
	rows, err := a.db.Query(ctx, `
		SELECT m.game, m.note, m.since, coalesce(u.name, '')
		FROM game_maintenance m LEFT JOIN users u ON u.id = m.set_by`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		var r row
		if err := rows.Scan(&id, &r.m.Note, &r.m.Since, &r.setBy); err != nil {
			rows.Close()
			return nil, err
		}
		inMaint[id] = r
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	playing := map[string]int{}
	rows, err = a.db.Query(ctx, `SELECT game, count(*) FROM rooms WHERE status = 'playing' GROUP BY game`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		var n int
		if err := rows.Scan(&id, &n); err != nil {
			rows.Close()
			return nil, err
		}
		playing[id] = n
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := []AdminGame{}
	for _, e := range games.All() {
		info := e.Info()
		g := AdminGame{ID: info.ID, Name: info.Name, Playing: playing[info.ID]}
		if r, ok := inMaint[info.ID]; ok {
			m := r.m
			g.Maintenance, g.SetBy = &m, r.setBy
		}
		out = append(out, g)
	}
	return out, nil
}

func (a *App) handleAdminGames(w http.ResponseWriter, r *http.Request) {
	out, err := a.adminGames(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, out)
}

// handleStartMaintenance puts a game in maintenance, or changes its note when it already is
// (keeping since).
func (a *App) handleStartMaintenance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, ok := findEngine(id); !ok {
		writeError(w, 404, "Jogo não encontrado.")
		return
	}
	var in struct {
		Note string `json:"note"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	note := strings.TrimSpace(in.Note)
	if utf8.RuneCountInString(note) > maintenanceNoteMax {
		writeError(w, 400, "Use no máximo 200 caracteres.")
		return
	}
	ctx := r.Context()
	_, err := a.db.Exec(ctx, `
		INSERT INTO game_maintenance (game, note, set_by) VALUES ($1, $2, $3)
		ON CONFLICT (game) DO UPDATE SET note = excluded.note, set_by = excluded.set_by`, id, note, currentUser(ctx))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.log.Info("game in maintenance", "game", id, "by", currentUser(ctx))
	a.maintenanceChanged(id)
	a.handleAdminGames(w, r)
}

// handleEndMaintenance puts a game back on the table.
func (a *App) handleEndMaintenance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if _, ok := findEngine(id); !ok {
		writeError(w, 404, "Jogo não encontrado.")
		return
	}
	ctx := r.Context()
	if _, err := a.db.Exec(ctx, `DELETE FROM game_maintenance WHERE game = $1`, id); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.log.Info("game out of maintenance", "game", id, "by", currentUser(ctx))
	a.maintenanceChanged(id)
	a.handleAdminGames(w, r)
}

// maintenanceChanged refreshes the lobbies waiting on the game, so their hosts see at once
// whether they can start.
func (a *App) maintenanceChanged(game string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	rows, err := a.db.Query(ctx, `SELECT id::text FROM rooms WHERE game = $1 AND status = 'lobby'`, game)
	if err != nil {
		a.log.Error("maintenance: lobbies", "game", game, "err", err)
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
