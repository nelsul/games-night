package main

import (
	"context"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/nelsul/games-night/api/games"
)

// The admins' statistics page: how much the site is being used. Everything here is a count;
// nothing names anyone. Rooms, Secret Santa groups and retrospectives are counted by when they
// were created, matches by when they started (history starts with migration 014), and people
// by when they last used the site (users.last_seen_at, kept by touchSeen).

// StatWindows is one count over the last 24 hours, 7 days and 30 days, and since the start.
type StatWindows struct {
	Day   int `json:"day"`
	Week  int `json:"week"`
	Month int `json:"month"`
	Total int `json:"total"`
}

type AdminStats struct {
	At           time.Time        `json:"at"`
	Rooms        AdminRoomStats   `json:"rooms"`
	Matches      StatWindows      `json:"matches"` // started, whatever became of them
	SecretSantas StatWindows      `json:"secret_santas"`
	Retros       StatWindows      `json:"retros"`
	People       AdminPeopleStats `json:"people"`
	Games        []AdminGameStats `json:"games"` // most played in the last 30 days first
}

type AdminRoomStats struct {
	Open    int         `json:"open"`    // not closed: in the lobby, playing or just finished
	Playing int         `json:"playing"` // of those, with a match being played
	Created StatWindows `json:"created"`
}

// AdminPeopleStats never counts bots.
type AdminPeopleStats struct {
	Online int         `json:"online"` // with the site open right now
	Total  int         `json:"total"`
	Active StatWindows `json:"active"` // used the site in each window
	New    StatWindows `json:"new"`    // arrived in each window
}

type AdminGameStats struct {
	ID      string      `json:"id"`
	Name    string      `json:"name"`
	Matches StatWindows `json:"matches"`
	Playing int         `json:"playing"` // matches being played right now
}

// statWindows counts the rows of a query whose timestamp column is in each window.
func statWindows(col string) string {
	return `count(*) FILTER (WHERE ` + col + ` >= now() - interval '24 hours'),
		count(*) FILTER (WHERE ` + col + ` >= now() - interval '7 days'),
		count(*) FILTER (WHERE ` + col + ` >= now() - interval '30 days'),
		count(` + col + `)`
}

func (w *StatWindows) dest() []any { return []any{&w.Day, &w.Week, &w.Month, &w.Total} }

func (a *App) adminStats(ctx context.Context) (AdminStats, error) {
	out := AdminStats{At: time.Now().UTC(), Games: []AdminGameStats{}}

	dest := append([]any{&out.Rooms.Open, &out.Rooms.Playing}, out.Rooms.Created.dest()...)
	if err := a.db.QueryRow(ctx, `SELECT count(*) FILTER (WHERE status <> 'closed'), count(*) FILTER (WHERE status = 'playing'), `+
		statWindows("created_at")+` FROM rooms`).Scan(dest...); err != nil {
		return out, err
	}
	if err := a.db.QueryRow(ctx, `SELECT `+statWindows("created_at")+` FROM secret_santas`).Scan(out.SecretSantas.dest()...); err != nil {
		return out, err
	}
	if err := a.db.QueryRow(ctx, `SELECT `+statWindows("created_at")+` FROM retros`).Scan(out.Retros.dest()...); err != nil {
		return out, err
	}
	dest = append(append([]any{&out.People.Total}, out.People.New.dest()...), out.People.Active.dest()...)
	if err := a.db.QueryRow(ctx, `SELECT count(*), `+statWindows("created_at")+`, `+statWindows("last_seen_at")+` FROM users WHERE NOT is_bot`).Scan(dest...); err != nil {
		return out, err
	}
	out.People.Online = a.hub.People()

	// Every game of the catalog, played or not, and any game with matches that left it since.
	byGame := map[string]*AdminGameStats{}
	for _, e := range games.All() {
		info := e.Info()
		byGame[info.ID] = &AdminGameStats{ID: info.ID, Name: info.Name}
	}
	rows, err := a.db.Query(ctx, `SELECT game, count(*) FILTER (WHERE status = 'playing'), `+statWindows("started_at")+` FROM matches GROUP BY game`)
	if err != nil {
		return out, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var g AdminGameStats
		if err := rows.Scan(append([]any{&id, &g.Playing}, g.Matches.dest()...)...); err != nil {
			return out, err
		}
		if byGame[id] == nil {
			byGame[id] = &AdminGameStats{ID: id, Name: id}
		}
		byGame[id].Matches, byGame[id].Playing = g.Matches, g.Playing
		out.Matches.Day += g.Matches.Day
		out.Matches.Week += g.Matches.Week
		out.Matches.Month += g.Matches.Month
		out.Matches.Total += g.Matches.Total
	}
	if err := rows.Err(); err != nil {
		return out, err
	}
	for _, g := range byGame {
		out.Games = append(out.Games, *g)
	}
	sort.Slice(out.Games, func(i, j int) bool {
		x, y := out.Games[i], out.Games[j]
		switch {
		case x.Matches.Month != y.Matches.Month:
			return x.Matches.Month > y.Matches.Month
		case x.Matches.Total != y.Matches.Total:
			return x.Matches.Total > y.Matches.Total
		}
		return x.Name < y.Name
	})
	return out, nil
}

func (a *App) handleAdminStats(w http.ResponseWriter, r *http.Request) {
	out, err := a.adminStats(r.Context())
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, out)
}

// seenEvery is how often, at most, a person's last_seen_at is written.
const seenEvery = 5 * time.Minute

// lastSeen remembers when each person's last_seen_at was last written, so most requests
// don't write anything.
type lastSeen struct {
	mu sync.Mutex
	at map[string]time.Time
}

// touchSeen notes that a person is using the site (requireUser calls it on every request).
// A failure is only logged: the request goes on.
func (a *App) touchSeen(ctx context.Context, userID string) {
	now := time.Now()
	a.seen.mu.Lock()
	if t, ok := a.seen.at[userID]; ok && now.Sub(t) < seenEvery {
		a.seen.mu.Unlock()
		return
	}
	if a.seen.at == nil {
		a.seen.at = map[string]time.Time{}
	}
	a.seen.at[userID] = now
	a.seen.mu.Unlock()
	if _, err := a.db.Exec(ctx, `UPDATE users SET last_seen_at = now() WHERE id = $1`, userID); err != nil {
		a.log.Warn("last seen", "err", err)
	}
}
