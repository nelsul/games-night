package backdoor

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"reflect"
	"regexp"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// review has the Scrum Master propose squad and everyone vote as approve says.
func review(t *testing.T, s *State, squad []string, approve func(p string) bool) {
	t.Helper()
	must(t, s, s.leaderID(), Action{Type: "select", Squad: squad})
	must(t, s, s.leaderID(), Action{Type: "propose"})
	for _, p := range s.Players {
		v := approve(p)
		must(t, s, p, Action{Type: "vote", Approve: &v})
	}
}

// pushAll has the approved squad push (members in dirty push a backdoor) and closes the sprint.
func pushAll(t *testing.T, s *State, dirty map[string]bool) {
	t.Helper()
	for _, p := range s.Selection {
		b := dirty[p]
		must(t, s, p, Action{Type: "push", Backdoor: &b})
	}
	openAll(t, s)
}

func earned(o *games.Outcome, p string) []string { return o.Earned[p] }

// checkResults checks the results follow the seat order and the winning team.
func checkResults(t *testing.T, s *State, o *games.Outcome) {
	t.Helper()
	if !o.Ranked || len(o.Results) != len(s.Players) {
		t.Fatalf("ranked %v, %d results for %d players", o.Ranked, len(o.Results), len(s.Players))
	}
	for i, r := range o.Results {
		p := s.Players[i]
		hacker := s.Roles[p].IsHacker()
		wantWon := hacker == (s.Winner == "hackers")
		wantTeam := map[bool]string{true: "Hackers", false: "Devs"}[hacker]
		wantPlace := map[bool]int{true: 1, false: 2}[wantWon]
		if r.UserID != p || r.Won != wantWon || r.Team != wantTeam || r.Place != wantPlace || r.Score != nil {
			t.Fatalf("result %d (%s, %s): %+v", i, p, s.Roles[p], r)
		}
	}
}

func TestOutcomeOnlyWhenTheMatchIsOver(t *testing.T) {
	s := setup(t, 5, Options{}, 1)
	if o := OutcomeOf(s); o != nil {
		t.Fatalf("outcome while dealing: %+v", o)
	}
	allReady(t, s)
	d := devsOnly(s)
	runSprint(t, s, d[:2], nil)
	runSprint(t, s, d[:3], nil)
	runSprint(t, s, d[:2], nil)
	if s.Phase != PhaseGuess {
		t.Fatalf("phase %s", s.Phase)
	}
	if o := OutcomeOf(s); o != nil {
		t.Fatalf("outcome before the guess: %+v", o)
	}
}

func TestOutcomeHackersWinWithRollbacks(t *testing.T) {
	s := setup(t, 5, Options{}, 2)
	allReady(t, s)
	h, d := hackers(s), devsOnly(s)
	runSprint(t, s, []string{h[0], d[0]}, map[string]bool{h[0]: true})
	runSprint(t, s, []string{h[0], d[0], d[1]}, map[string]bool{h[0]: true})
	runSprint(t, s, []string{h[1], d[0]}, map[string]bool{h[1]: true})
	o := OutcomeOf(s)
	if o == nil {
		t.Fatal("no outcome after 3 rollbacks")
	}
	checkResults(t, s, o)
	if o.Summary != "Os hackers venceram com 3 rollbacks" {
		t.Fatalf("summary %q", o.Summary)
	}
	// Everyone approved squads with hackers and both hackers pushed backdoors: nothing earned.
	if len(o.Earned) != 0 {
		t.Fatalf("earned %v", o.Earned)
	}
}

func TestOutcomeDevsWinAfterTwoRollbacks(t *testing.T) {
	s := setup(t, 5, Options{}, 3)
	allReady(t, s)
	h, d := hackers(s), devsOnly(s)
	analyst, se := byRole(s, Analyst)[0], byRole(s, SocialEngineer)[0]
	runSprint(t, s, d[:2], nil)
	runSprint(t, s, []string{h[0], d[0], d[1]}, map[string]bool{h[0]: true})
	runSprint(t, s, []string{h[0], d[0]}, map[string]bool{h[0]: true})
	runSprint(t, s, d[:3], nil)
	runSprint(t, s, d[:3], nil)
	decoy := byRole(s, Dev)[0]
	must(t, s, se, Action{Type: "guess", Target: decoy})

	o := OutcomeOf(s)
	checkResults(t, s, o)
	if o.Summary != "Os devs venceram com 3 deploys e a Engenharia Social errou o palpite" {
		t.Fatalf("summary %q", o.Summary)
	}
	for _, p := range s.Players {
		var want []string
		switch {
		case p == analyst:
			want = []string{"analista-invisivel", "deploy-de-sexta"}
		case p == decoy:
			want = []string{"isca-perfeita", "deploy-de-sexta"}
		case !s.Roles[p].IsHacker():
			want = []string{"deploy-de-sexta"}
		}
		if got := earned(o, p); !slices.Equal(got, want) {
			t.Errorf("%s (%s) earned %v, want %v", p, s.Roles[p], got, want)
		}
	}
}

func TestOutcomeSocialEngineerFindsTheAnalyst(t *testing.T) {
	s := setup(t, 5, Options{}, 4)
	allReady(t, s)
	d := devsOnly(s)
	analyst, se := byRole(s, Analyst)[0], byRole(s, SocialEngineer)[0]
	devs := byRole(s, Dev)
	good, bad := devs[0], devs[1]
	hackerIn := []string{hackers(s)[0], d[0]}
	// Every squad without a hacker is approved, the one with a hacker is turned down. Only
	// bad approves the hacker's squad, which is still turned down.
	review(t, s, hackerIn, func(p string) bool { return p == bad })
	review(t, s, d[:2], func(string) bool { return true })
	pushAll(t, s, nil)
	review(t, s, d[:3], func(string) bool { return true })
	pushAll(t, s, nil)
	review(t, s, d[:2], func(string) bool { return true })
	pushAll(t, s, nil)
	must(t, s, se, Action{Type: "guess", Target: analyst})

	o := OutcomeOf(s)
	checkResults(t, s, o)
	if o.Summary != "Os hackers venceram: a Engenharia Social achou o Analista" {
		t.Fatalf("summary %q", o.Summary)
	}
	if got := earned(o, se); !slices.Equal(got, []string{"phishing-certeiro"}) {
		t.Errorf("Social Engineer earned %v", got)
	}
	if got := earned(o, good); !slices.Equal(got, []string{"code-review-implacavel"}) {
		t.Errorf("perfect Dev earned %v", got)
	}
	// The Analyst voted perfectly too, but knows the hackers; bad made one mistake.
	for _, p := range []string{analyst, bad} {
		if got := earned(o, p); len(got) != 0 {
			t.Errorf("%s (%s) earned %v", p, s.Roles[p], got)
		}
	}
	// With only two reviews, perfect votes don't count yet.
	s.Proposals = s.Proposals[:2]
	if perfectReviewer(s, good) {
		t.Error("code review with 2 reviews")
	}
}

func TestOutcomeFiveFailedMeetings(t *testing.T) {
	s := setup(t, 5, Options{}, 5)
	allReady(t, s)
	for m := 0; m < MaxFailedMeetings; m++ {
		review(t, s, s.Players[:2], func(string) bool { return false })
	}
	o := OutcomeOf(s)
	checkResults(t, s, o)
	if o.Summary != "Os hackers venceram: 5 reuniões seguidas sem decisão" {
		t.Fatalf("summary %q", o.Summary)
	}
	for _, p := range s.Players {
		got := earned(o, p)
		if s.Roles[p].IsHacker() != slices.Contains(got, "podia-ser-um-email") {
			t.Errorf("%s (%s) earned %v", p, s.Roles[p], got)
		}
	}
}

func TestOutcomeFreelancerAndPeacefulHacker(t *testing.T) {
	s := setup(t, 7, Options{Freelancer: true}, 6)
	allReady(t, s)
	d := devsOnly(s)
	peaceful, dirty, freelancer := byRole(s, SocialEngineer)[0], byRole(s, Hacker)[0], byRole(s, Freelancer)[0]
	runSprint(t, s, []string{peaceful, d[0]}, nil)                                                           // deploy
	runSprint(t, s, []string{dirty, d[0], d[1]}, map[string]bool{dirty: true})                               // rollback
	runSprint(t, s, []string{dirty, d[0], d[1]}, map[string]bool{dirty: true})                               // rollback
	runSprint(t, s, []string{dirty, freelancer, d[0], d[1]}, map[string]bool{dirty: true, freelancer: true}) // 2 backdoors: rollback
	o := OutcomeOf(s)
	if o == nil || s.Reason != "rollbacks" {
		t.Fatalf("reason %s", s.Reason)
	}
	checkResults(t, s, o)
	want := map[string][]string{peaceful: {"hacker-paz-e-amor"}, freelancer: {"freela-bem-pago"}}
	if !reflect.DeepEqual(o.Earned, want) {
		t.Fatalf("earned %v, want %v", o.Earned, want)
	}
	// A hacker who never was in a squad didn't show anything.
	s.Results = s.Results[1:]
	if peacefulHacker(s, peaceful) {
		t.Error("peaceful hacker without a squad")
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
		if !kebab.MatchString(a.ID) || seen[a.ID] || a.Name == "" || a.Description == "" {
			t.Errorf("achievement %+v", a)
		}
		seen[a.ID] = true
	}
}

// Whole bot matches: results always fit the table, every earned achievement is one of the
// game's, and the outcome only uses what the end of the match shows everyone.
func TestOutcomeOfBotMatches(t *testing.T) {
	known := map[string]bool{}
	for _, a := range New().Achievements() {
		known[a.ID] = true
	}
	seen := map[string]int{}
	for n := MinPlayers; n <= MaxPlayers; n++ {
		for seed := uint64(0); seed < 30; seed++ {
			opts := Options{ProductOwner: seed%2 == 0, Deepfake: seed%4 == 0}
			if n >= SpecialHackersMin {
				opts.ZeroDay, opts.Freelancer = seed%3 == 0, seed%5 == 0
			}
			if opts.CheckStart(n) != nil {
				opts.Deepfake = false
			}
			s := setup(t, n, opts, seed+uint64(n)*1000)
			rng := rand.New(rand.NewPCG(seed, uint64(n)))
			for s.Phase != PhaseOver {
				for _, bot := range s.Players {
					if a := BotAction(s, bot, rng); a != nil {
						must(t, s, bot, *a)
						break
					}
				}
			}
			o := OutcomeOf(s)
			checkResults(t, s, o)
			for p, ids := range o.Earned {
				if _, ok := s.Roles[p]; !ok || len(ids) == 0 {
					t.Fatalf("earned by %q: %v", p, ids)
				}
				for _, id := range ids {
					if !known[id] {
						t.Fatalf("unknown achievement %q", id)
					}
					seen[id]++
				}
			}

			v := ViewFor(s, "") // someone outside the match: public information only
			public := &State{Phase: v.Phase, Roles: v.Roles, Proposals: v.Proposals, Results: v.Results,
				Guess: v.Guess, Winner: v.Winner, Reason: v.Reason}
			for _, p := range v.Players {
				public.Players = append(public.Players, p.ID)
			}
			if got := OutcomeOf(public); !reflect.DeepEqual(got, o) {
				t.Fatalf("%d players, seed %d: the outcome uses hidden information:\n%+v\n%+v", n, seed, got, o)
			}
		}
	}
	t.Logf("earned %v", seen)
}

// testDB is a throwaway database with the hub tables Backdoor points at and its migrations.
func testDB(t *testing.T) *pgx.Conn {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("gn_test_backdoor_%d", rand.Uint32())
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+name); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Database = name
	db, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close(context.Background())
		_, _ = admin.Exec(context.Background(), `DROP DATABASE `+name+` WITH (FORCE)`)
		admin.Close(context.Background())
	})
	if _, err := db.Exec(ctx, `CREATE TABLE rooms (id uuid PRIMARY KEY DEFAULT gen_random_uuid());
		CREATE TABLE users (id uuid PRIMARY KEY DEFAULT gen_random_uuid());
		CREATE SCHEMA backdoor`); err != nil {
		t.Fatal(err)
	}
	files, err := fs.Glob(New().Migrations(), "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		sql, err := fs.ReadFile(New().Migrations(), f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}
	return db
}

func TestGameOutcomeReadsTheOpenMatch(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	g := New()
	var room string
	if err := db.QueryRow(ctx, `INSERT INTO rooms DEFAULT VALUES RETURNING id`).Scan(&room); err != nil {
		t.Fatal(err)
	}
	outcome := func() *games.Outcome {
		t.Helper()
		o, err := g.Outcome(ctx, db, room)
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	if o := outcome(); o != nil {
		t.Fatalf("outcome without a match: %+v", o)
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Start(ctx, tx, room, players(6), nil, t0); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if o := outcome(); o != nil {
		t.Fatalf("outcome of a match being played: %+v", o)
	}

	// Play the stored match to the end with bots, and store it back.
	var raw []byte
	if err := db.QueryRow(ctx, `SELECT state FROM backdoor.matches WHERE room_id = $1`, room).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var s State
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	rng := rand.New(rand.NewPCG(7, 7))
	for s.Phase != PhaseOver {
		for _, bot := range s.Players {
			if a := BotAction(&s, bot, rng); a != nil {
				must(t, &s, bot, *a)
				break
			}
		}
	}
	raw, _ = json.Marshal(&s)
	if _, err := db.Exec(ctx, `UPDATE backdoor.matches SET state = $2 WHERE room_id = $1`, room, raw); err != nil {
		t.Fatal(err)
	}
	o := outcome()
	if o == nil {
		t.Fatal("no outcome for a finished match")
	}
	checkResults(t, &s, o)
	if !reflect.DeepEqual(o, OutcomeOf(&s)) {
		t.Fatalf("stored outcome %+v", o)
	}

	// Once the table moves on, the closed match is no longer the room's.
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
		t.Fatalf("outcome of a closed match: %+v", o)
	}
}
