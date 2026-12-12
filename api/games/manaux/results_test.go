package manaux

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/nelsul/games-night/api/games"
)

// goBankrupt makes id, on their turn, owe more than they could ever raise and give up.
func goBankrupt(t *testing.T, s *State, id string) {
	t.Helper()
	s.Turn = s.index(id)
	s.player(id).Cash = 0
	s.Phase = PhaseDebt
	s.Debt = &Debt{To: ToPot, Amount: 100 * K, Reason: "IPTU"}
	must(t, s, id, Action{Type: "bankrupt"})
}

// placesOf is each player's place, in seat order.
func placesOf(o *games.Outcome) []int {
	var out []int
	for _, r := range o.Results {
		out = append(out, r.Place)
	}
	return out
}

// runOut plays the end of s's last round: the rounds run out and the richest wins.
func runOut(t *testing.T, s *State) {
	t.Helper()
	n := len(s.Players)
	s.Round, s.Turn, s.Phase = s.MaxRounds, (s.First+n-1)%n, PhaseDone
	must(t, s, s.cur().ID, Action{Type: "end"})
	if s.Phase != PhaseOver || s.endReason() != "rounds" {
		t.Fatalf("phase %s, ended by %q", s.Phase, s.endReason())
	}
}

// finished is a 3-player match whose rounds ran out, p0 leading with R$ 3 mi unless setup
// changes it.
func finished(t *testing.T, setup func(s *State)) (*State, *games.Outcome) {
	t.Helper()
	s := started(t, 3)
	s.Players[0].Cash = 3000 * K
	if setup != nil {
		setup(s)
	}
	runOut(t, s)
	return s, MatchOutcome(s)
}

func earnedBy(o *games.Outcome, id, ach string) bool { return slices.Contains(o.Earned[id], ach) }

func TestNoOutcomeBeforeTheEnd(t *testing.T) {
	s, err := Setup(players(3), 20, rng(1), t0)
	if err != nil {
		t.Fatal(err)
	}
	if MatchOutcome(s) != nil {
		t.Fatal("an outcome while picking characters")
	}
	s = started(t, 3)
	must(t, s, "p0", Action{Type: "roll"})
	if MatchOutcome(s) != nil {
		t.Fatal("an outcome mid-match")
	}
}

// The rounds run out: the survivors by worth, then whoever went bankrupt.
func TestOutcomeWhenTheRoundsRunOut(t *testing.T) {
	s := started(t, 4)
	goBankrupt(t, s, "p3")
	s.Players[0].Cash, s.Players[1].Cash, s.Players[2].Cash = 900*K, 700*K, 2000*K
	s.Round, s.Turn, s.Phase = s.MaxRounds, 2, PhaseDone
	must(t, s, "p2", Action{Type: "end"})
	if s.Phase != PhaseOver || s.Winner != "p2" {
		t.Fatalf("phase %s winner %s", s.Phase, s.Winner)
	}
	o := MatchOutcome(s)
	if o == nil || !o.Ranked {
		t.Fatalf("outcome %+v", o)
	}
	if got := placesOf(o); !slices.Equal(got, []int{2, 3, 1, 4}) {
		t.Fatalf("places %v", got)
	}
	for i, r := range o.Results {
		if r.UserID != s.Players[i].ID || r.Won != (r.UserID == "p2") || r.Team != "" {
			t.Errorf("result %d: %+v", i, r)
		}
		if r.Score == nil || *r.Score != int64(s.Worth(r.UserID)) {
			t.Errorf("%s scored %v, worth %d", r.UserID, r.Score, s.Worth(r.UserID))
		}
	}
	if *o.Results[3].Score != 0 {
		t.Errorf("the bankrupt scored %d", *o.Results[3].Score)
	}
	if want := "Fim das 20 rodadas: vitória com R$ 2 mi de patrimônio"; o.Summary != want {
		t.Fatalf("summary %q, want %q", o.Summary, want)
	}
}

// Everyone else went bankrupt: the last one standing wins, and whoever went out later
// places higher.
func TestOutcomeWhenOnePlayerIsLeft(t *testing.T) {
	s := started(t, 4)
	goBankrupt(t, s, "p1")
	goBankrupt(t, s, "p3")
	goBankrupt(t, s, "p0")
	if s.Phase != PhaseOver || s.Winner != "p2" {
		t.Fatalf("phase %s winner %s", s.Phase, s.Winner)
	}
	o := MatchOutcome(s)
	if got := placesOf(o); !slices.Equal(got, []int{2, 4, 1, 3}) {
		t.Fatalf("places %v", got)
	}
	if want := "Último de pé: os outros 3 jogadores faliram até a rodada 2"; o.Summary != want {
		t.Fatalf("summary %q, want %q", o.Summary, want)
	}
	if !earnedBy(o, "p2", AchLastStanding) || !earnedBy(o, "p2", AchMagnate) {
		t.Fatalf("earned %v", o.Earned)
	}
	for _, id := range []string{"p0", "p1", "p3"} {
		if earnedBy(o, id, AchLastStanding) {
			t.Fatalf("%s went bankrupt and broke the bank", id)
		}
	}

	two := started(t, 2)
	goBankrupt(t, two, "p0")
	if o := MatchOutcome(two); o.Summary != "Último de pé: o outro jogador faliu na rodada 1" || !slices.Equal(placesOf(o), []int{2, 1}) {
		t.Fatalf("%q %v", o.Summary, placesOf(o))
	}
}

// Bankruptcies from before their order was kept came before the recorded ones and share
// a place.
func TestOldBankruptciesShareTheLastPlace(t *testing.T) {
	s := started(t, 4)
	s.Players[0].Out, s.Players[1].Out = true, true
	goBankrupt(t, s, "p3")
	if got := placesOf(MatchOutcome(s)); !slices.Equal(got, []int{3, 3, 1, 2}) {
		t.Fatalf("places %v", got)
	}
}

// wonBy is who won, in seat order.
func wonBy(o *games.Outcome) []string {
	var out []string
	for _, r := range o.Results {
		if r.Won {
			out = append(out, r.UserID)
		}
	}
	return out
}

// Ties go to more cash, as the winner is picked. An exact tie goes by seat, as on the end
// screen: its one winner places first and wins alone (the achievements for winning too),
// and whoever tied with them comes right after.
func TestTiesFollowTheEndScreen(t *testing.T) {
	s, o := finished(t, func(s *State) {
		s.Players[0].Cash, s.Players[1].Cash, s.Players[2].Cash = 500*K, 1000*K, 1000*K
		// Both tied players started a round under half the leader: only the winner's is a
		// comeback.
		s.Players[1].Underdog, s.Players[2].Underdog = true, true
	})
	if s.Winner != "p1" {
		t.Fatalf("winner %s", s.Winner)
	}
	if got := placesOf(o); !o.Ranked || !slices.Equal(got, []int{3, 1, 2}) || !slices.Equal(wonBy(o), []string{"p1"}) {
		t.Fatalf("places %v, results %+v", got, o.Results)
	}
	if !earnedBy(o, "p1", AchComeback) || earnedBy(o, "p2", AchComeback) {
		t.Fatalf("earned %v", o.Earned)
	}
	if want := "Fim das 20 rodadas: vitória com R$ 1 mi de patrimônio"; o.Summary != want {
		t.Fatalf("summary %q, want %q", o.Summary, want)
	}

	// Nobody got richer than they started: everyone tied, and the seats decide.
	s = started(t, 4)
	runOut(t, s)
	if o := MatchOutcome(s); s.Winner != "p0" || !slices.Equal(placesOf(o), []int{1, 2, 3, 4}) || !slices.Equal(wonBy(o), []string{"p0"}) {
		t.Fatalf("winner %s, places %v, results %+v", s.Winner, placesOf(o), o.Results)
	}

	// Same worth, but p1 holds it in cash.
	s, o = finished(t, func(s *State) {
		owns(s, "p0", 1) // Jorge Teixeira, R$ 60 mil
		s.Players[0].Cash, s.Players[1].Cash, s.Players[2].Cash = 940*K, 1000*K, 500*K
	})
	if got := placesOf(o); !slices.Equal(got, []int{2, 1, 3}) || s.Winner != "p1" || !slices.Equal(wonBy(o), []string{"p1"}) {
		t.Fatalf("places %v, winner %s", got, s.Winner)
	}
}

// The host's "Terminar agora" ends the match without a winner for the ranking: nobody
// places or wins, so ending it right after the start (everyone tied) hands out nothing.
func TestHostFinishIsNotRanked(t *testing.T) {
	s := started(t, 3)
	if err := Finish(s); err != nil {
		t.Fatal(err)
	}
	o := MatchOutcome(s)
	if o == nil || o.Ranked || len(o.Results) != 3 {
		t.Fatalf("outcome %+v", o)
	}
	for i, r := range o.Results {
		if r.UserID != s.Players[i].ID || r.Place != 0 || r.Won {
			t.Errorf("result %d: %+v", i, r)
		}
		if r.Score == nil || *r.Score != StartCash {
			t.Errorf("%s scored %v", r.UserID, r.Score)
		}
	}
	if len(o.Earned) > 0 {
		t.Errorf("earned %v", o.Earned)
	}
	if want := "O host encerrou na rodada 1 de 20, fora do ranking: líder com R$ 1,5 mi de patrimônio"; o.Summary != want {
		t.Fatalf("summary %q, want %q", o.Summary, want)
	}
}

// When the host ends the match, the achievements for winning aren't earned, even by a
// leader who would have earned them had the rounds run out; the others still are.
func TestHostFinishEarnsNoWinAchievements(t *testing.T) {
	setup := func(s *State) {
		s.Players[0].Cash = 4000 * K // more than twice anyone else
		s.Players[0].Underdog = true // and once under half the leader
		s.Players[2].Cofre = SavingsCofre
	}
	_, o := finished(t, setup)
	if !slices.Equal(o.Earned["p0"], []string{AchMagnate, AchComeback}) {
		t.Fatalf("the rounds ran out: p0 earned %v", o.Earned["p0"])
	}

	s := started(t, 3)
	setup(s)
	if err := Finish(s); err != nil {
		t.Fatal(err)
	}
	o = MatchOutcome(s)
	if o.Ranked || len(wonBy(o)) > 0 {
		t.Fatalf("ranked %v, won by %v", o.Ranked, wonBy(o))
	}
	if len(o.Earned["p0"]) > 0 || !slices.Equal(o.Earned["p2"], []string{AchSavings}) {
		t.Fatalf("earned %v", o.Earned)
	}
	if want := "O host encerrou na rodada 1 de 20, fora do ranking: líder com R$ 4 mi de patrimônio"; o.Summary != want {
		t.Fatalf("summary %q, want %q", o.Summary, want)
	}
}

func TestRoughReais(t *testing.T) {
	for n, want := range map[int]string{
		500:         "R$ 500",
		870_400:     "R$ 870 mil",
		999_499:     "R$ 999 mil",
		999_500:     "R$ 1 mi",
		3_000_000:   "R$ 3 mi",
		3_200_000:   "R$ 3,2 mi",
		3_214_567:   "R$ 3,21 mi",
		3_050_000:   "R$ 3,05 mi",
		12_345_678:  "R$ 12,35 mi",
		120_000_000: "R$ 120 mi",
	} {
		if got := roughReais(n); got != want {
			t.Errorf("roughReais(%d) = %q, want %q", n, got, want)
		}
	}
}

var kebab = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func TestAchievementsAreWellFormed(t *testing.T) {
	list := New().Achievements()
	if len(list) < 6 || len(list) > 8 {
		t.Fatalf("%d achievements", len(list))
	}
	seen := map[string]bool{}
	for _, a := range list {
		if !kebab.MatchString(a.ID) || seen[a.ID] {
			t.Errorf("bad or repeated id %q", a.ID)
		}
		seen[a.ID] = true
		if a.Name == "" || a.Description == "" {
			t.Errorf("%s: name %q, description %q", a.ID, a.Name, a.Description)
		}
	}
	list[0].ID = "changed"
	if New().Achievements()[0].ID == "changed" {
		t.Fatal("Achievements hands out the game's own list")
	}
}

// The rules list the achievements as the game has them.
func TestRulesListTheAchievements(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "games", "manaux", "rules.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range achievements {
		if line := "- **" + a.Name + ":** " + a.Description; !strings.Contains(string(doc), line) {
			t.Errorf("docs/games/manaux/rules.md misses %q", line)
		}
	}
}

func TestMagnateWinsWithTwiceTheRunnerUp(t *testing.T) {
	_, o := finished(t, func(s *State) { s.Players[1].Cash = 1500 * K })
	if !earnedBy(o, "p0", AchMagnate) {
		t.Fatalf("3 mi against 1,5 mi: %v", o.Earned)
	}
	_, o = finished(t, func(s *State) { s.Players[1].Cash = 1501 * K })
	if earnedBy(o, "p0", AchMagnate) {
		t.Fatal("less than twice the runner-up")
	}
}

func TestEndStateAchievements(t *testing.T) {
	_, o := finished(t, func(s *State) {
		s.Players[0].Cash = 4000 * K // first, but not twice p1
		// p1: a prédio on both Luxo spaces and all four transports, still in traffic.
		owns(s, "p1", 37, 39, 5, 15, 25, 35)
		s.Level[37], s.Level[39] = MaxLevel, MaxLevel
		s.Players[1].InJail = true
		// p2: the cofrinho.
		s.Players[2].Cofre = SavingsCofre
	})
	want := map[string][]string{
		"p0": nil,
		"p1": {AchSkyline, AchPort, AchJail},
		"p2": {AchSavings},
	}
	for id, w := range want {
		if !slices.Equal(o.Earned[id], w) {
			t.Errorf("%s earned %v, want %v", id, o.Earned[id], w)
		}
	}

	_, o = finished(t, func(s *State) {
		owns(s, "p1", 37, 39, 5, 15, 25)
		s.Level[37], s.Level[39] = MaxLevel, MaxLevel-1
		s.Players[2].Cofre = SavingsCofre - 1
	})
	if len(o.Earned["p1"]) > 0 || len(o.Earned["p2"]) > 0 {
		t.Fatalf("earned %v", o.Earned)
	}
}

// jackpotSeed is a seed whose first three dice are three 6s.
func jackpotSeed(t *testing.T) uint64 {
	t.Helper()
	for seed := uint64(1); seed < 100000; seed++ {
		r := rng(seed)
		if r.IntN(6) == 5 && r.IntN(6) == 5 && r.IntN(6) == 5 {
			return seed
		}
	}
	t.Fatal("no seed rolls three 6s")
	return 0
}

// Three 6s in the Tigrinho count even for someone who went bankrupt afterwards.
func TestTigrinhoJackpotIsKept(t *testing.T) {
	s := started(t, 3)
	if err := Apply(s, "p0", Action{Type: "bet", Amount: MinBet}, rng(jackpotSeed(t))); err != nil {
		t.Fatal(err)
	}
	if s.Players[0].Jackpots != 1 {
		t.Fatalf("jackpots %d after %+v", s.Players[0].Jackpots, s.Events[len(s.Events)-1])
	}
	goBankrupt(t, s, "p0")
	s.Players[1].Cash = 2000 * K
	if err := Finish(s); err != nil {
		t.Fatal(err)
	}
	o := MatchOutcome(s)
	if !slices.Equal(o.Earned["p0"], []string{AchJackpot}) {
		t.Fatalf("earned %v", o.Earned)
	}
}

// Starting a round worth less than half the leader, then winning, is a comeback.
func TestComebackFromUnderHalfTheLeader(t *testing.T) {
	s := started(t, 3)
	s.Players[0].Cash, s.Players[1].Cash, s.Players[2].Cash = 3000*K, 1499*K, 1500*K
	endRound(t, s, 1)
	if !s.Players[1].Underdog || s.Players[2].Underdog || s.Players[0].Underdog {
		t.Fatalf("underdogs: %v %v %v", s.Players[0].Underdog, s.Players[1].Underdog, s.Players[2].Underdog)
	}
	s.Players[1].Cash, s.Players[2].Cash = 4000*K, 500*K
	runOut(t, s)
	o := MatchOutcome(s)
	if !earnedBy(o, "p1", AchComeback) || earnedBy(o, "p2", AchComeback) {
		t.Fatalf("earned %v", o.Earned)
	}
}

// Bot matches of every size: every result in seat order, one place each for the
// survivors, the engine's winner first and the only one who won, and only known
// achievements.
func TestOutcomeOfBotMatches(t *testing.T) {
	known := map[string]bool{}
	for _, a := range New().Achievements() {
		known[a.ID] = true
	}
	for n := MinPlayers; n <= MaxPlayers; n++ {
		for seed := uint64(1); seed <= 6; seed++ {
			ids := players(n)
			s, err := Setup(ids, 12, rng(seed), t0)
			if err != nil {
				t.Fatal(err)
			}
			r := rng(seed * 17)
			for step := 0; s.Phase != PhaseOver; step++ {
				if step > 60000 {
					t.Fatalf("%d players, seed %d: never ended", n, seed)
				}
				for _, id := range ids {
					if a := BotAction(s, id, r); a != nil {
						if err := Apply(s, id, *a, r); err != nil {
							t.Fatal(err)
						}
						break
					}
				}
			}
			o := MatchOutcome(s)
			if o == nil || !o.Ranked || len(o.Results) != n || o.Summary == "" {
				t.Fatalf("%d players, seed %d: %+v", n, seed, o)
			}
			taken := map[int]bool{}
			for i, res := range o.Results {
				if res.UserID != ids[i] || res.Place < 1 || res.Place > n || res.Won != (res.Place == 1) {
					t.Fatalf("%d players, seed %d: result %+v", n, seed, res)
				}
				if res.Won != (res.UserID == s.Winner) {
					t.Fatalf("%d players, seed %d: %+v, but the winner is %s", n, seed, res, s.Winner)
				}
				if !s.player(res.UserID).Out {
					if taken[res.Place] {
						t.Fatalf("%d players, seed %d: two survivors in place %d", n, seed, res.Place)
					}
					taken[res.Place] = true
				}
			}
			for id, list := range o.Earned {
				for _, a := range list {
					if !known[a] {
						t.Fatalf("%s earned unknown %q", id, a)
					}
				}
			}
		}
	}
}

// testDB is a throwaway database with the manaux schema and stand-ins for the hub's
// rooms and users. It needs a Postgres where the user may create databases
// (TEST_DATABASE_URL, set in CI).
func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("manaux_test_%d", rand.Uint32())
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+name); err != nil {
		admin.Close()
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = name
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
		_, _ = admin.Exec(context.Background(), `DROP DATABASE `+name+` WITH (FORCE)`)
		admin.Close()
	})
	if _, err := db.Exec(ctx, `
		CREATE TABLE public.rooms (id uuid PRIMARY KEY DEFAULT gen_random_uuid());
		CREATE TABLE public.users (id uuid PRIMARY KEY DEFAULT gen_random_uuid());
		CREATE SCHEMA manaux;`); err != nil {
		t.Fatal(err)
	}
	migrations := New().Migrations()
	files, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	for _, f := range files {
		sql, err := fs.ReadFile(migrations, f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}
	return db
}

func TestOutcomeFromTheDatabase(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	g := New()
	var room, other string
	if err := db.QueryRow(ctx, `INSERT INTO public.rooms DEFAULT VALUES RETURNING id::text`).Scan(&room); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow(ctx, `INSERT INTO public.rooms DEFAULT VALUES RETURNING id::text`).Scan(&other); err != nil {
		t.Fatal(err)
	}
	people := make([]string, 3)
	for i := range people {
		if err := db.QueryRow(ctx, `INSERT INTO public.users DEFAULT VALUES RETURNING id::text`).Scan(&people[i]); err != nil {
			t.Fatal(err)
		}
	}
	// outcome reads it the way the hub does: inside a transaction.
	outcome := func() *games.Outcome {
		t.Helper()
		tx, err := db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		o, err := g.Outcome(ctx, tx, room)
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	act := func(ctx context.Context, user, action string) {
		t.Helper()
		tx, err := db.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer tx.Rollback(ctx)
		if err := g.Act(ctx, tx, room, user, json.RawMessage(action), t0); err != nil {
			t.Fatalf("%s: %v", action, err)
		}
		if err := tx.Commit(ctx); err != nil {
			t.Fatal(err)
		}
	}

	if o := outcome(); o != nil {
		t.Fatalf("an outcome with no match: %+v", o)
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Start(ctx, tx, room, people, nil, t0); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	for i, p := range people {
		act(ctx, p, `{"type":"pick","char":"`+Characters[i]+`"}`)
	}
	if o := outcome(); o != nil {
		t.Fatalf("an outcome mid-match: %+v", o)
	}

	// The second player gets rich, and the host ends the match: it doesn't count for the
	// ranking.
	if _, err := db.Exec(ctx, `UPDATE manaux.matches SET state = jsonb_set(state, '{players,1,cash}', '2000000') WHERE room_id = $1`, room); err != nil {
		t.Fatal(err)
	}
	act(games.WithHost(ctx, people[0]), people[0], `{"type":"finish"}`)
	if over, err := g.Over(ctx, db, room); err != nil || !over {
		t.Fatalf("over %v, %v", over, err)
	}
	o := outcome()
	if o == nil || o.Ranked || len(o.Results) != 3 {
		t.Fatalf("outcome %+v", o)
	}
	for i, r := range o.Results {
		if r.UserID != people[i] {
			t.Fatalf("result %d is %s, want %s", i, r.UserID, people[i])
		}
	}
	if got := placesOf(o); !slices.Equal(got, []int{0, 0, 0}) || len(wonBy(o)) > 0 {
		t.Fatalf("places %v, results %+v", got, o.Results)
	}
	if want := "O host encerrou na rodada 1 de 20, fora do ranking: líder com R$ 2 mi de patrimônio"; o.Summary != want {
		t.Fatalf("summary %q, want %q", o.Summary, want)
	}

	// Once the match is closed (Stop, or the next Start), there is no outcome to read.
	tx, err = db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Stop(ctx, tx, room); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if o := outcome(); o != nil {
		t.Fatalf("an outcome after the match closed: %+v", o)
	}
	if o, err := g.Outcome(ctx, db, other); err != nil || o != nil {
		t.Fatalf("another room: %+v, %v", o, err)
	}
}
