package main

import (
	"context"
	"net/http"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// Achievements (conquistas). Three kinds, all earned when a match ends (recordMatchEnd):
//   - geral/<id>: the hub's, about playing Games Night at all (first match, ten matches, every
//     game, a night owl's match...);
//   - <game>/estreia, <game>/primeira-vitoria, <game>/veterano: the hub's, for every game (the
//     win one only for games that have had a ranked match, and only from ranked wins, so a
//     cooperative game's team success never earns a win the game doesn't list);
//   - <game>/<id>: the game's own (games.Achiever), earned through its Outcome.
// Bots never earn any. Keys are stored: never rename one.

// AchievementDef is one achievement as the site shows it.
type AchievementDef struct {
	Key         string `json:"key"`
	Game        string `json:"game"` // "" for the general ones
	Name        string `json:"name"`
	Description string `json:"description"`
}

// generalAchievements are the hub's own, about Games Night as a whole.
var generalAchievements = []AchievementDef{
	{Key: "geral/primeira-partida", Name: "Primeira rodada", Description: "Termine a sua primeira partida."},
	{Key: "geral/primeira-vitoria", Name: "Gostinho da vitória", Description: "Vença a sua primeira partida."},
	{Key: "geral/frequentador", Name: "Frequentador", Description: "Termine 10 partidas."},
	{Key: "geral/socio-do-clube", Name: "Sócio do clube", Description: "Termine 50 partidas."},
	{Key: "geral/ecletico", Name: "Eclético", Description: "Termine uma partida de cada jogo."},
	{Key: "geral/invicto", Name: "Invicto", Description: "Vença 3 partidas seguidas."},
	{Key: "geral/turma", Name: "A turma toda", Description: "Jogue com 10 pessoas diferentes."},
	{Key: "geral/mesa-cheia", Name: "Mesa cheia", Description: "Termine uma partida com 8 pessoas ou mais."},
	{Key: "geral/anfitriao", Name: "Anfitrião", Description: "Seja o host de 10 partidas que chegaram ao fim."},
	{Key: "geral/coruja", Name: "Coruja", Description: "Termine uma partida entre meia-noite e 5 da manhã."},
	{Key: "geral/contra-as-maquinas", Name: "Contra as máquinas", Description: "Vença uma partida que tinha bots na mesa."},
}

// gameAchievements are a game's: the hub's three for every game, then the game's own.
func gameAchievements(e games.Engine, ranked bool) []AchievementDef {
	info := e.Info()
	defs := []AchievementDef{
		{Key: info.ID + "/estreia", Game: info.ID, Name: "Estreia", Description: "Termine a sua primeira partida de " + info.Name + "."},
	}
	if ranked {
		defs = append(defs, AchievementDef{Key: info.ID + "/primeira-vitoria", Game: info.ID, Name: "Primeira vitória",
			Description: "Vença uma partida de " + info.Name + "."})
	}
	defs = append(defs, AchievementDef{Key: info.ID + "/veterano", Game: info.ID, Name: "Veterano",
		Description: "Termine 10 partidas de " + info.Name + "."})
	if ach, ok := e.(games.Achiever); ok {
		for _, x := range ach.Achievements() {
			if x.ID == "" || x.ID == "estreia" || x.ID == "primeira-vitoria" || x.ID == "veterano" {
				continue
			}
			defs = append(defs, AchievementDef{Key: info.ID + "/" + x.ID, Game: info.ID, Name: x.Name, Description: x.Description})
		}
	}
	return defs
}

// playable is every game people can play now.
func playable() []games.Engine {
	var list []games.Engine
	for _, e := range games.All() {
		if e.Info().Available {
			list = append(list, e)
		}
	}
	return list
}

var saoPaulo = func() *time.Location {
	if loc, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return loc
	}
	return time.FixedZone("BRT", -3*60*60)
}()

// awardAchievements gives each person in the finished match the achievements it earned them:
// the hub's (from their whole history, this match included) and the game's own (earned, by
// user id, from the game's Outcome).
func awardAchievements(ctx context.Context, tx pgx.Tx, e games.Engine, matchID string, earned map[string][]string) error {
	gameID := e.Info().ID
	own := map[string]bool{}
	if ach, ok := e.(games.Achiever); ok {
		for _, x := range ach.Achievements() {
			own[x.ID] = true
		}
	}
	var humans, bots int
	var endedAt time.Time
	var ranked bool
	if err := tx.QueryRow(ctx, `
		SELECT count(*) FILTER (WHERE NOT mp.is_bot), count(*) FILTER (WHERE mp.is_bot), m.ended_at, m.ranked
		FROM matches m JOIN match_players mp ON mp.match_id = m.id WHERE m.id = $1 GROUP BY m.id`, matchID).Scan(&humans, &bots, &endedAt, &ranked); err != nil {
		return err
	}
	rows, err := tx.Query(ctx, `SELECT user_id::text, coalesce(won, false) FROM match_players WHERE match_id = $1 AND NOT is_bot`, matchID)
	if err != nil {
		return err
	}
	type person struct {
		id  string
		won bool
	}
	people, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (person, error) {
		var p person
		return p, row.Scan(&p.id, &p.won)
	})
	if err != nil {
		return err
	}
	allGames := len(playable())
	hour := endedAt.In(saoPaulo).Hour()
	for _, p := range people {
		var played, wins, playedGame, winsGame, gamesPlayed, hosted, mates, streak int
		if err := tx.QueryRow(ctx, `
			SELECT count(*), count(*) FILTER (WHERE mp.won), count(*) FILTER (WHERE m.game = $2),
				count(*) FILTER (WHERE m.game = $2 AND mp.won AND m.ranked), count(DISTINCT m.game), count(*) FILTER (WHERE m.host_id = $1),
				(SELECT count(DISTINCT o.user_id) FROM match_players me JOIN matches mm ON mm.id = me.match_id AND mm.status = 'finished'
					JOIN match_players o ON o.match_id = me.match_id AND o.user_id <> me.user_id AND NOT o.is_bot WHERE me.user_id = $1),
				(SELECT count(*) FROM (SELECT x.won FROM match_players x JOIN matches xm ON xm.id = x.match_id
					WHERE x.user_id = $1 AND xm.status = 'finished' AND xm.ranked ORDER BY xm.ended_at DESC LIMIT 3) t WHERE t.won)
			FROM match_players mp JOIN matches m ON m.id = mp.match_id AND m.status = 'finished'
			WHERE mp.user_id = $1`, p.id, gameID).Scan(&played, &wins, &playedGame, &winsGame, &gamesPlayed, &hosted, &mates, &streak); err != nil {
			return err
		}
		keys := []string{}
		add := func(cond bool, key string) {
			if cond {
				keys = append(keys, key)
			}
		}
		add(played >= 1, "geral/primeira-partida")
		add(wins >= 1, "geral/primeira-vitoria")
		add(played >= 10, "geral/frequentador")
		add(played >= 50, "geral/socio-do-clube")
		add(allGames > 0 && gamesPlayed >= allGames, "geral/ecletico")
		add(streak >= 3, "geral/invicto")
		add(mates >= 10, "geral/turma")
		add(humans >= 8, "geral/mesa-cheia")
		add(hosted >= 10, "geral/anfitriao")
		add(hour < 5, "geral/coruja")
		add(ranked && p.won && bots > 0, "geral/contra-as-maquinas")
		add(playedGame >= 1, gameID+"/estreia")
		add(winsGame >= 1, gameID+"/primeira-vitoria")
		add(playedGame >= 10, gameID+"/veterano")
		for _, id := range earned[p.id] {
			if own[id] && !slices.Contains(keys, gameID+"/"+id) {
				keys = append(keys, gameID+"/"+id)
			}
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO achievements (user_id, key, match_id) SELECT $1, k, $3 FROM unnest($2::text[]) AS k
			ON CONFLICT (user_id, key) DO NOTHING`, p.id, keys, matchID); err != nil {
			return err
		}
	}
	return nil
}

// AchievementItem is an achievement with where I stand on it.
type AchievementItem struct {
	AchievementDef
	UnlockedAt *time.Time `json:"unlocked_at"`
	New        bool       `json:"new"` // unlocked, and I haven't been told yet
}

// handleMyAchievements is GET /api/me/achievements[?game=<id>][&new=1]: every achievement (the
// general ones, then each game's), unlocked or not; only one game's with game; only the ones
// I haven't been told about with new=1 (the site shows those as a toast, then calls seen).
func (a *App) handleMyAchievements(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	me := currentUser(ctx)
	only, onlyNew := r.URL.Query().Get("game"), r.URL.Query().Get("new") == "1"

	rows, err := a.db.Query(ctx, `SELECT DISTINCT game FROM matches WHERE ranked`)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	rankedList, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	var defs []AchievementDef
	if only == "" {
		defs = append(defs, generalAchievements...)
	}
	for _, e := range playable() {
		if only == "" || only == e.Info().ID {
			defs = append(defs, gameAchievements(e, slices.Contains(rankedList, e.Info().ID))...)
		}
	}

	type mine struct {
		at   time.Time
		seen bool
	}
	got := map[string]mine{}
	rows, err = a.db.Query(ctx, `SELECT key, unlocked_at, seen_at IS NOT NULL FROM achievements WHERE user_id = $1`, me)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	for rows.Next() {
		var k string
		var m mine
		if err := rows.Scan(&k, &m.at, &m.seen); err != nil {
			rows.Close()
			a.serverError(w, r, err)
			return
		}
		got[k] = m
	}
	rows.Close()

	items := []AchievementItem{}
	unlocked := 0
	for _, d := range defs {
		it := AchievementItem{AchievementDef: d}
		if m, ok := got[d.Key]; ok {
			at := m.at
			it.UnlockedAt, it.New = &at, !m.seen
			unlocked++
		}
		if onlyNew && !it.New {
			continue
		}
		items = append(items, it)
	}
	writeJSON(w, 200, map[string]any{"total": len(defs), "unlocked": unlocked, "items": items})
}

// handleSeenAchievements is POST /api/me/achievements/seen {keys}: I've been told about these
// achievements. Only the ones named: one unlocked while the toast was up still shows later.
func (a *App) handleSeenAchievements(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Keys []string `json:"keys"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if len(in.Keys) > 200 {
		writeError(w, 400, "Conquistas demais de uma vez.")
		return
	}
	if _, err := a.db.Exec(r.Context(), `UPDATE achievements SET seen_at = now() WHERE user_id = $1 AND seen_at IS NULL AND key = ANY($2)`,
		currentUser(r.Context()), append([]string{}, in.Keys...)); err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
