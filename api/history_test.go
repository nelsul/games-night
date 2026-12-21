package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// resultGame stands in for a game that ends when the test says, with the results the test
// sets. It borrows a real game's id, so its database role exists.
type resultGame struct {
	fakeGame
	over bool
	out  *games.Outcome
}

func (g *resultGame) Info() games.Info {
	return games.Info{ID: g.id, Name: "Backdoor", MinPlayers: 1, MaxPlayers: 16, Available: true}
}
func (g *resultGame) Over(context.Context, games.Querier, string) (bool, error) { return g.over, nil }
func (g *resultGame) Outcome(context.Context, games.Querier, string) (*games.Outcome, error) {
	return g.out, nil
}
func (g *resultGame) Achievements() []games.Achievement {
	return []games.Achievement{{ID: "analista-invisivel", Name: "Analista Invisível", Description: "Vença como Analista."}}
}

func TestMatchHistoryRankingAchievements(t *testing.T) {
	st := newSantaTest(t, false)
	ctx := context.Background()
	ana, bia, caio := st.ids["ana"], st.ids["bia"], st.ids["caio"]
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
	inTx := func(fn func(tx pgx.Tx) error) {
		t.Helper()
		if err := pgx.BeginFunc(ctx, st.app.db, fn); err != nil {
			t.Fatal(err)
		}
	}
	start := func() {
		st.exec(`UPDATE rooms SET status = 'playing' WHERE id = $1`, roomID)
		inTx(func(tx pgx.Tx) error {
			return recordMatchStart(ctx, tx, roomID, "backdoor", []string{ana, bia, caio})
		})
	}
	end := func() {
		inTx(func(tx pgx.Tx) error { _, err := markIfOver(ctx, tx, g, roomID, true); return err })
	}

	// A match that isn't over yet records nothing.
	start()
	end()
	if n := st.count(`SELECT count(*) FROM matches WHERE status = 'playing'`); n != 1 {
		t.Fatalf("%d open matches", n)
	}

	// It ends: Ana's devs win; Bia and Caio lose. Ana earns the game's own achievement; an id
	// the game doesn't have is ignored, and so is someone who didn't play.
	g.over = true
	g.out = &games.Outcome{Ranked: true, Summary: "Os devs venceram: a Engenharia Social errou o palpite",
		Results: []games.Result{{UserID: ana, Place: 1, Won: true, Team: "Devs"}, {UserID: bia, Place: 2, Team: "Hackers"},
			{UserID: caio, Place: 2, Team: "Hackers"}},
		Earned: map[string][]string{ana: {"analista-invisivel", "made-up"}, bot: {"analista-invisivel"}}}
	end()
	end() // Over keeps saying true: recorded once
	if n := st.count(`SELECT count(*) FROM matches WHERE status = 'finished' AND ranked AND summary <> ''`); n != 1 {
		t.Fatalf("%d finished matches", n)
	}
	if n := st.count(`SELECT count(*) FROM rooms WHERE id = $1 AND status = 'finished'`, roomID); n != 1 {
		t.Fatal("the room isn't finished")
	}
	has := func(user string, keys ...string) {
		t.Helper()
		for _, k := range keys {
			if n := st.count(`SELECT count(*) FROM achievements WHERE user_id = $1 AND key = $2`, user, k); n != 1 {
				t.Errorf("%s lacks %s", user, k)
			}
		}
	}
	has(ana, "geral/primeira-partida", "geral/primeira-vitoria", "backdoor/estreia", "backdoor/primeira-vitoria", "backdoor/analista-invisivel")
	has(bia, "geral/primeira-partida", "backdoor/estreia")
	if n := st.count(`SELECT count(*) FROM achievements WHERE user_id = $1 AND key IN ('geral/primeira-vitoria', 'backdoor/primeira-vitoria')`, bia); n != 0 {
		t.Error("bia lost and still won something")
	}
	if n := st.count(`SELECT count(*) FROM achievements WHERE user_id = $1 OR key LIKE '%made-up'`, bot); n != 0 {
		t.Error("a bot or an unknown id got an achievement")
	}

	// Ana's history, with everyone and how each did. A match that ends between midnight and 5 in
	// the morning (São Paulo) also gives "Coruja": the test passes at any hour.
	unlocked := 5 + st.count(`SELECT count(*) FROM achievements WHERE user_id = $1 AND key = 'geral/coruja'`, ana)
	hist := decodeAs[[]MatchEntry](t, st.do("GET", "/api/me/matches", "ana", "", 200))
	if len(hist) != 1 || hist[0].Game != "backdoor" || hist[0].Status != "finished" || !hist[0].Ranked || hist[0].Me.Won == nil || !*hist[0].Me.Won ||
		hist[0].Me.Team != "Devs" || len(hist[0].Players) != 3 || hist[0].Unlocked != unlocked || hist[0].Room != room.Code {
		t.Fatalf("history %+v", hist)
	}

	// The host plays again and stops the next one early: stopped, never ranked.
	g.over, g.out = false, nil
	start()
	inTx(func(tx pgx.Tx) error { return recordMatchStopped(ctx, tx, roomID) })
	hist = decodeAs[[]MatchEntry](t, st.do("GET", "/api/me/matches", "bia", "", 200))
	if len(hist) != 2 || hist[0].Status != "stopped" {
		t.Fatalf("history after a stop %+v", hist)
	}

	// The ranking: wins, then win rate. Friends only: Ana and her friends.
	type ranking struct {
		Ranked bool
		Rows   []RankingRow
	}
	rk := decodeAs[ranking](t, st.do("GET", "/api/games/backdoor/ranking", "bia", "", 200))
	if !rk.Ranked || len(rk.Rows) != 3 || rk.Rows[0].ID != ana || rk.Rows[0].Wins != 1 || rk.Rows[0].Position != 1 || rk.Rows[1].Position != 2 {
		t.Fatalf("ranking %+v", rk)
	}
	st.befriend("ana", "bia")
	rk = decodeAs[ranking](t, st.do("GET", "/api/games/backdoor/ranking?scope=friends", "ana", "", 200))
	if len(rk.Rows) != 2 {
		t.Fatalf("friends ranking %+v", rk)
	}
	st.fails("GET", "/api/games/nope/ranking", "ana", "", 404, "Jogo não encontrado.")

	// Achievements: all of them with mine marked; the new ones until I've seen them.
	type achs struct {
		Total, Unlocked int
		Items           []AchievementItem
	}
	all := decodeAs[achs](t, st.do("GET", "/api/me/achievements", "ana", "", 200))
	if all.Unlocked < 5 || all.Total <= all.Unlocked || len(all.Items) != all.Total {
		t.Fatalf("achievements %d/%d", all.Unlocked, all.Total)
	}
	fresh := decodeAs[achs](t, st.do("GET", "/api/me/achievements?new=1", "ana", "", 200))
	if len(fresh.Items) == 0 {
		t.Fatal("no new achievements")
	}
	for _, it := range fresh.Items {
		if !it.New || it.UnlockedAt == nil {
			t.Fatalf("not new: %+v", it)
		}
	}
	// Seen: only the ones named (the toast's); the rest stay new.
	st.do("POST", "/api/me/achievements/seen", "ana", `{"keys":["`+fresh.Items[0].Key+`"]}`, 200)
	after := decodeAs[achs](t, st.do("GET", "/api/me/achievements?new=1", "ana", "", 200))
	if len(after.Items) != len(fresh.Items)-1 {
		t.Fatalf("%d still new, want %d", len(after.Items), len(fresh.Items)-1)
	}
	keys := []string{}
	for _, it := range after.Items {
		keys = append(keys, `"`+it.Key+`"`)
	}
	st.do("POST", "/api/me/achievements/seen", "ana", `{"keys":[`+strings.Join(keys, ",")+`]}`, 200)
	fresh = decodeAs[achs](t, st.do("GET", "/api/me/achievements?new=1", "ana", "", 200))
	if len(fresh.Items) != 0 {
		t.Fatalf("still new: %+v", fresh.Items)
	}
	one := decodeAs[achs](t, st.do("GET", "/api/me/achievements?game=capybaras", "ana", "", 200))
	for _, it := range one.Items {
		if it.Game != "capybaras" {
			t.Fatalf("another game's: %+v", it)
		}
	}
	b, _ := json.Marshal(one.Items)
	if string(b) == "null" {
		t.Fatal("items must be a list")
	}

	// A cooperative "win" (Escala's team success) is no win of the game's own: its first-win
	// achievement comes from ranked matches only.
	coop := &resultGame{fakeGame: fakeGame{id: "escala"}}
	st.exec(`UPDATE rooms SET status = 'playing' WHERE id = $1`, roomID)
	inTx(func(tx pgx.Tx) error { return recordMatchStart(ctx, tx, roomID, "escala", []string{ana, bia}) })
	coop.over = true
	coop.out = &games.Outcome{Ranked: false, Results: []games.Result{{UserID: ana, Won: true}, {UserID: bia, Won: true}}}
	inTx(func(tx pgx.Tx) error { _, err := markIfOver(ctx, tx, coop, roomID, true); return err })
	if n := st.count(`SELECT count(*) FROM achievements WHERE user_id = $1 AND key = 'escala/primeira-vitoria'`, bia); n != 0 {
		t.Fatal("a cooperative match gave a game win")
	}
	has(bia, "escala/estreia")

	// A room that was already playing before history existed: its end makes the match from
	// the room's players.
	room2 := st.room("caio")
	var room2ID string
	if err := st.app.db.QueryRow(ctx, `SELECT id::text FROM rooms WHERE code = $1`, room2.Code).Scan(&room2ID); err != nil {
		t.Fatal(err)
	}
	st.exec(`UPDATE rooms SET status = 'playing' WHERE id = $1`, room2ID)
	g.over = true
	g.out = &games.Outcome{Ranked: true, Results: []games.Result{{UserID: caio, Place: 1, Won: true}}}
	inTx(func(tx pgx.Tx) error { _, err := markIfOver(ctx, tx, g, room2ID, false); return err })
	if n := st.count(`SELECT count(*) FROM matches m JOIN match_players mp ON mp.match_id = m.id WHERE m.room_id = $1 AND m.status = 'finished' AND mp.user_id = $2 AND mp.won`, room2ID, caio); n != 1 {
		t.Fatal("the legacy room's match wasn't recorded")
	}
}

func (st *santaTest) count(sql string, args ...any) int {
	st.t.Helper()
	var n int
	if err := st.app.db.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		st.t.Fatal(err)
	}
	return n
}
