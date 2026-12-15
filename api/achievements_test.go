package main

import (
	"context"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// A retired key is never listed again, under the hub's or any game's achievements.
func TestRetiredAchievementsStayRetired(t *testing.T) {
	if !slices.Contains(retiredAchievements, "geral/contra-as-maquinas") {
		t.Fatal("geral/contra-as-maquinas must stay reserved")
	}
	defs := slices.Clone(generalAchievements)
	for _, e := range games.All() {
		defs = append(defs, gameAchievements(e, true)...)
	}
	for _, d := range defs {
		if slices.Contains(retiredAchievements, d.Key) {
			t.Errorf("%s is retired and listed again", d.Key)
		}
	}
}

// Matches with bots don't count for achievements: they earn nothing, and later matches
// without bots don't count them either. The history and the ranking still keep them.
func TestNoAchievementsWithBots(t *testing.T) {
	st := newSantaTest(t, false)
	ctx := context.Background()
	ana, bia := st.ids["ana"], st.ids["bia"]
	var bot string
	if err := st.app.db.QueryRow(ctx, `SELECT id::text FROM users WHERE is_bot LIMIT 1`).Scan(&bot); err != nil {
		t.Fatal(err)
	}
	room := st.room("ana")
	var roomID string
	if err := st.app.db.QueryRow(ctx, `SELECT id::text FROM rooms WHERE code = $1`, room.Code).Scan(&roomID); err != nil {
		t.Fatal(err)
	}
	g := &resultGame{fakeGame: fakeGame{id: "backdoor"}}

	// play records a ranked Backdoor match, hosted by Ana, with Ana and Bia (and a bot when
	// withBot) that the winner wins; Ana always earns the game's own achievement.
	play := func(withBot bool, winner string) (matchID string) {
		t.Helper()
		players := []string{ana, bia}
		if withBot {
			players = append(players, bot)
		}
		results := []games.Result{}
		for _, p := range players {
			if p == winner {
				results = append(results, games.Result{UserID: p, Place: 1, Won: true})
			} else {
				results = append(results, games.Result{UserID: p, Place: 2})
			}
		}
		st.exec(`UPDATE rooms SET status = 'playing' WHERE id = $1`, roomID)
		g.over = true
		g.out = &games.Outcome{Ranked: true, Results: results, Earned: map[string][]string{ana: {"analista-invisivel"}}}
		if err := pgx.BeginFunc(ctx, st.app.db, func(tx pgx.Tx) error {
			if err := recordMatchStart(ctx, tx, roomID, "backdoor", players); err != nil {
				return err
			}
			if err := tx.QueryRow(ctx, `SELECT id::text FROM matches WHERE room_id = $1 AND status = 'playing'`, roomID).Scan(&matchID); err != nil {
				return err
			}
			_, err := markIfOver(ctx, tx, g, roomID, true)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if n := st.count(`SELECT count(*) FROM matches WHERE id = $1 AND status = 'finished' AND ranked`, matchID); n != 1 {
			t.Fatal("the match wasn't recorded as finished and ranked")
		}
		if n := st.count(`SELECT count(*) FROM achievements WHERE match_id = $1`, matchID); withBot && n != 0 {
			t.Fatalf("a match with a bot gave %d achievements", n)
		}
		return matchID
	}
	has := func(user, key string, want bool) {
		t.Helper()
		if got := st.count(`SELECT count(*) FROM achievements WHERE user_id = $1 AND key = $2`, user, key) == 1; got != want {
			t.Fatalf("has %s: %v, want %v", key, got, want)
		}
	}

	// A match with a bot: Ana wins it and the game says she earned its own achievement, but
	// nobody gets anything: no general, no game, no game's own, no "Contra as máquinas".
	botMatch := play(true, ana)
	if n := st.count(`SELECT count(*) FROM achievements`); n != 0 {
		t.Fatalf("%d achievements from a match with a bot", n)
	}
	// It is still in the history and the ranking.
	hist := decodeAs[[]MatchEntry](t, st.do("GET", "/api/me/matches", "ana", "", 200))
	if len(hist) != 1 || hist[0].ID != botMatch || len(hist[0].Players) != 3 || hist[0].Unlocked != 0 || hist[0].Me.Won == nil || !*hist[0].Me.Won {
		t.Fatalf("history %+v", hist)
	}
	type ranking struct{ Rows []RankingRow }
	rk := decodeAs[ranking](t, st.do("GET", "/api/games/backdoor/ranking", "ana", "", 200))
	if len(rk.Rows) != 2 || rk.Rows[0].ID != ana || rk.Rows[0].Wins != 1 {
		t.Fatalf("ranking %+v", rk)
	}
	for _, r := range rk.Rows {
		if r.ID == bot {
			t.Fatal("a bot in the ranking")
		}
	}

	// Her first match without bots: she loses it. Her win with the bot doesn't make it her
	// first win.
	play(false, bia)
	has(ana, "geral/primeira-partida", true)
	has(ana, "backdoor/estreia", true)
	has(ana, "backdoor/analista-invisivel", true)
	has(ana, "geral/primeira-vitoria", false)
	has(ana, "backdoor/primeira-vitoria", false)
	has(bia, "geral/primeira-vitoria", true)
	play(true, ana)
	has(ana, "geral/primeira-vitoria", false)

	// Three wins in a row, without bots: a win with a bot in between neither counts nor
	// breaks the streak.
	play(false, ana)
	has(ana, "geral/primeira-vitoria", true)
	has(ana, "backdoor/primeira-vitoria", true)
	play(false, ana)
	play(true, ana)
	has(ana, "geral/invicto", false)
	play(false, ana)
	has(ana, "geral/invicto", true)

	// Ten matches: only the ones without bots count (she has hosted them all, too).
	for range 5 { // bot-free matches 5 to 9, with more bot matches in between
		play(false, bia)
		play(true, ana)
	}
	if n := st.count(`SELECT count(*) FROM match_players mp JOIN matches m ON m.id = mp.match_id WHERE mp.user_id = $1 AND m.status = 'finished'`, ana); n != 9+8 {
		t.Fatalf("ana played %d matches", n)
	}
	has(ana, "geral/frequentador", false)
	has(ana, "backdoor/veterano", false)
	has(ana, "geral/anfitriao", false)
	play(false, bia) // the 10th without bots
	has(ana, "geral/frequentador", true)
	has(ana, "backdoor/veterano", true)
	has(ana, "geral/anfitriao", true)
	if n := st.count(`SELECT count(*) FROM achievements a JOIN match_players mp ON mp.match_id = a.match_id AND mp.is_bot`); n != 0 {
		t.Fatalf("%d achievements from matches with bots", n)
	}

	// "Contra as máquinas" is retired: never earned, never listed. Someone who had earned it
	// keeps the row, which nothing counts, lists or announces.
	has(ana, "geral/contra-as-maquinas", false)
	type achs struct {
		Total, Unlocked int
		Items           []AchievementItem
	}
	before := decodeAs[achs](t, st.do("GET", "/api/me/achievements", "ana", "", 200))
	st.exec(`INSERT INTO achievements (user_id, key, match_id) VALUES ($1, 'geral/contra-as-maquinas', $2)`, ana, botMatch)
	after := decodeAs[achs](t, st.do("GET", "/api/me/achievements", "ana", "", 200))
	if after.Total != before.Total || after.Unlocked != before.Unlocked || len(after.Items) != after.Total {
		t.Fatalf("achievements %d/%d, then %d/%d", before.Unlocked, before.Total, after.Unlocked, after.Total)
	}
	for _, it := range after.Items {
		if it.Key == "geral/contra-as-maquinas" {
			t.Fatal("a retired achievement is listed")
		}
	}
	fresh := decodeAs[achs](t, st.do("GET", "/api/me/achievements?new=1", "ana", "", 200))
	for _, it := range fresh.Items {
		if it.Key == "geral/contra-as-maquinas" {
			t.Fatal("a retired achievement is announced")
		}
	}
	hist = decodeAs[[]MatchEntry](t, st.do("GET", "/api/me/matches?limit=30", "ana", "", 200))
	for _, m := range hist {
		if m.ID == botMatch && m.Unlocked != 0 {
			t.Fatalf("the bot match shows %d achievements", m.Unlocked)
		}
	}
}
