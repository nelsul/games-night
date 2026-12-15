package main

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// Match history (migration 014). A match row is written when the host starts it, with who sat
// down in seat order, and completed in the transaction where the hub first sees it over, with
// each player's result as the game tells it (games.Resulter) and the achievements it earned
// (achievements.go). A match the host stops early is kept as "stopped": in the history, never
// in a ranking.

// recordMatchStart writes the room's new match. A match left open on the room (a start that
// never saw its end, say) is closed as stopped first.
func recordMatchStart(ctx context.Context, tx pgx.Tx, roomID, gameID string, players []string) error {
	if _, err := tx.Exec(ctx, `UPDATE matches SET status = 'stopped', ended_at = now() WHERE room_id = $1 AND status = 'playing'`, roomID); err != nil {
		return err
	}
	var matchID string
	if err := tx.QueryRow(ctx, `
		INSERT INTO matches (room_id, room_code, game, host_id) SELECT id, code, $2, host_id FROM rooms WHERE id = $1
		RETURNING id`, roomID, gameID).Scan(&matchID); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO match_players (match_id, user_id, seat, is_bot)
		SELECT $1, p.user_id, p.seat - 1, u.is_bot
		FROM unnest($2::uuid[]) WITH ORDINALITY AS p(user_id, seat) JOIN users u ON u.id = p.user_id`, matchID, players)
	return err
}

// recordMatchStopped keeps the room's open match as stopped (ended early by the host).
func recordMatchStopped(ctx context.Context, tx pgx.Tx, roomID string) error {
	_, err := tx.Exec(ctx, `UPDATE matches SET status = 'stopped', ended_at = now() WHERE room_id = $1 AND status = 'playing'`, roomID)
	return err
}

// recordMatchEnd completes the room's open match: results from the game (when it is a
// games.Resulter), then achievements. A room that was already playing before history existed
// has no match row: it is made from the room's players. Runs once per match: markIfOver calls
// it only when the room really goes from playing to finished.
func recordMatchEnd(ctx context.Context, tx pgx.Tx, e games.Engine, roomID string) error {
	gameID := e.Info().ID
	var matchID string
	err := tx.QueryRow(ctx, `SELECT id FROM matches WHERE room_id = $1 AND status = 'playing'`, roomID).Scan(&matchID)
	if isNoRows(err) {
		rows, err := tx.Query(ctx, `SELECT user_id::text FROM room_players WHERE room_id = $1 ORDER BY joined_at, user_id`, roomID)
		if err != nil {
			return err
		}
		players, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if err := recordMatchStart(ctx, tx, roomID, gameID, players); err != nil {
			return err
		}
		err = tx.QueryRow(ctx, `SELECT id FROM matches WHERE room_id = $1 AND status = 'playing'`, roomID).Scan(&matchID)
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	var out *games.Outcome
	if res, ok := e.(games.Resulter); ok {
		if err := asGame(ctx, tx, e, func() error {
			var err error
			out, err = res.Outcome(ctx, tx, roomID)
			return err
		}); err != nil {
			return err
		}
	}
	ranked, summary := false, ""
	if out != nil {
		ranked, summary = out.Ranked, clip(out.Summary, 140)
		for _, r := range out.Results {
			if !uuidRe.MatchString(r.UserID) {
				continue
			}
			place := max(r.Place, 0)
			if _, err := tx.Exec(ctx, `UPDATE match_players SET place = $3, won = $4, team = $5, score = $6 WHERE match_id = $1 AND user_id = $2`,
				matchID, r.UserID, place, r.Won, clip(r.Team, 40), r.Score); err != nil {
				return err
			}
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE matches SET status = 'finished', ended_at = now(), ranked = $2, summary = $3 WHERE id = $1`,
		matchID, ranked, summary); err != nil {
		return err
	}
	var earned map[string][]string
	if out != nil {
		earned = out.Earned
	}
	return awardAchievements(ctx, tx, e, matchID, earned)
}

// MatchEntry is one match in someone's history (GET /api/me/matches).
type MatchEntry struct {
	ID       string        `json:"id"`
	Game     string        `json:"game"`
	Room     string        `json:"room"`
	Status   string        `json:"status"` // finished or stopped
	Ranked   bool          `json:"ranked"`
	Summary  string        `json:"summary"`
	EndedAt  time.Time     `json:"ended_at"`
	Me       MatchPlayer   `json:"me"`
	Players  []MatchPlayer `json:"players"`
	Unlocked int           `json:"unlocked"` // achievements I earned in it (retired ones not counted)
}

type MatchPlayer struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	IsBot     bool   `json:"is_bot"`
	Place     *int   `json:"place"`
	Won       *bool  `json:"won"`
	Team      string `json:"team"`
	Score     *int64 `json:"score"`
}

// handleMyMatches is GET /api/me/matches?limit=10: my latest matches that ended, newest first,
// with everyone who played and how each did.
func (a *App) handleMyMatches(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 30 {
		limit = 10
	}
	ctx := r.Context()
	me := currentUser(ctx)
	rows, err := a.db.Query(ctx, `
		SELECT m.id::text, m.game, m.room_code, m.status, m.ranked, m.summary, m.ended_at,
			(SELECT count(*) FROM achievements a WHERE a.user_id = $1 AND a.match_id = m.id AND a.key <> ALL($3))
		FROM matches m JOIN match_players mp ON mp.match_id = m.id AND mp.user_id = $1
		WHERE m.status <> 'playing'
		ORDER BY m.ended_at DESC LIMIT $2`, me, limit, retiredAchievements)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (MatchEntry, error) {
		var m MatchEntry
		return m, row.Scan(&m.ID, &m.Game, &m.Room, &m.Status, &m.Ranked, &m.Summary, &m.EndedAt, &m.Unlocked)
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	for i := range list {
		ps, err := a.matchPlayers(ctx, list[i].ID)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		list[i].Players = ps
		for _, p := range ps {
			if p.ID == me {
				list[i].Me = p
			}
		}
	}
	if list == nil {
		list = []MatchEntry{}
	}
	writeJSON(w, 200, list)
}

func (a *App) matchPlayers(ctx context.Context, matchID string) ([]MatchPlayer, error) {
	rows, err := a.db.Query(ctx, `
		SELECT u.id::text, u.name, u.avatar_url, mp.is_bot, mp.place, mp.won, mp.team, mp.score
		FROM match_players mp JOIN users u ON u.id = mp.user_id
		WHERE mp.match_id = $1 ORDER BY mp.seat`, matchID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (MatchPlayer, error) {
		var p MatchPlayer
		return p, row.Scan(&p.ID, &p.Name, &p.AvatarURL, &p.IsBot, &p.Place, &p.Won, &p.Team, &p.Score)
	})
}

// RankingRow is one person in a game's ranking.
type RankingRow struct {
	Position  int    `json:"position"`
	ID        string `json:"id"`
	Name      string `json:"name"`
	AvatarURL string `json:"avatar_url"`
	Matches   int    `json:"matches"`
	Wins      int    `json:"wins"`
}

// handleRanking is GET /api/games/{id}/ranking?scope=all|friends: the people with the most wins
// in the game's ranked matches (bots never count), then the best win rate, then the most
// matches; the top 20, and my own row when I'm further down. Friends: me and my friends only.
// ranked says whether the game has had a ranked match at all (cooperative games never do).
func (a *App) handleRanking(w http.ResponseWriter, r *http.Request) {
	gameID := chi.URLParam(r, "id")
	if _, ok := a.engine(gameID); !ok {
		writeError(w, 404, "Jogo não encontrado.")
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	var only []string // nil: everyone
	if r.URL.Query().Get("scope") == "friends" {
		friends, err := a.friendUsers(ctx)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		only = append(friends, me)
	}
	rows, err := a.db.Query(ctx, `
		WITH t AS (
			SELECT mp.user_id, count(*)::int AS matches, count(*) FILTER (WHERE mp.won)::int AS wins
			FROM match_players mp JOIN matches m ON m.id = mp.match_id
			WHERE m.game = $1 AND m.status = 'finished' AND m.ranked AND NOT mp.is_bot
				AND ($2::uuid[] IS NULL OR mp.user_id = ANY($2))
			GROUP BY mp.user_id),
		r AS (
			SELECT t.*, rank() OVER (ORDER BY wins DESC, wins::float / matches DESC, matches DESC)::int AS position FROM t)
		SELECT r.position, u.id::text, u.name, u.avatar_url, r.matches, r.wins
		FROM r JOIN users u ON u.id = r.user_id
		WHERE r.position <= 20 OR r.user_id = $3
		ORDER BY r.position, u.name`, gameID, only, me)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	list, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (RankingRow, error) {
		var x RankingRow
		return x, row.Scan(&x.Position, &x.ID, &x.Name, &x.AvatarURL, &x.Matches, &x.Wins)
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if list == nil {
		list = []RankingRow{}
	}
	var ranked bool
	if err := a.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM matches WHERE game = $1 AND ranked)`, gameID).Scan(&ranked); err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"game": gameID, "ranked": ranked, "rows": list})
}
