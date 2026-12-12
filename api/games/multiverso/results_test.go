package multiverso

import (
	"math/rand/v2"
	"reflect"
	"regexp"
	"slices"
	"testing"

	"github.com/nelsul/games-night/api/games"
)

// earnedBy is what one player earned in an outcome.
func earnedBy(o *games.Outcome, id string) []string { return o.Earned[id] }

func checkResults(t *testing.T, o *games.Outcome, want []games.Result) {
	t.Helper()
	if o == nil {
		t.Fatal("no outcome for a finished match")
	}
	if !o.Ranked {
		t.Fatal("Multiverso Clash is competitive: every match is ranked")
	}
	if !reflect.DeepEqual(o.Results, want) {
		t.Fatalf("results\n got %+v\nwant %+v", o.Results, want)
	}
}

func TestADuelHasAWinnerAndALoser(t *testing.T) {
	s := newGame(t, 2)
	s.Players[1].Hp = 1
	put(s, 0, "soldado")
	if o := outcomeOf(s); o != nil {
		t.Fatalf("an outcome before the end: %+v", o)
	}
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env())
	o := outcomeOf(s)
	checkResults(t, o, []games.Result{{UserID: "a", Place: 1, Won: true}, {UserID: "b", Place: 2}})
	if want := "Duelo: vitória na rodada 1, com 20 PV sobrando"; o.Summary != want {
		t.Fatalf("summary %q, want %q", o.Summary, want)
	}
	if got := earnedBy(o, "a"); !slices.Equal(got, []string{"saude-de-ferro"}) {
		t.Fatalf("a earned %v", got)
	}
	if got, ok := o.Earned["b"]; ok {
		t.Fatalf("the loser earned %v", got)
	}
}

// In an arena the places follow who lasted longest, and people knocked out by the same
// action share a place.
func TestArenaPlacesFollowWhoLastedLongest(t *testing.T) {
	s := newGame(t, 4)
	s.Players[3].Hp = 1
	put(s, 0, "soldado")
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 3, Target: -1}, env(6))
	if s.Players[3].Out != 1 || outcomeOf(s) != nil {
		t.Fatalf("d is out first (%d) and the match goes on", s.Players[3].Out)
	}
	// the emperor's six knocks b and c out at once
	s.Players[1].Hp, s.Players[2].Hp = 3, 3
	s.Players[0].Hand = []string{"meowpatine"}
	act(t, s, "a", Action{Type: "play", Hand: 0}, env(6))
	if s.Players[1].Out != 2 || s.Players[2].Out != 2 {
		t.Fatalf("b and c went out together: %d %d", s.Players[1].Out, s.Players[2].Out)
	}
	o := outcomeOf(s)
	checkResults(t, o, []games.Result{
		{UserID: "a", Place: 1, Won: true},
		{UserID: "b", Place: 2},
		{UserID: "c", Place: 2},
		{UserID: "d", Place: 4},
	})
	// 25 to start, and 5 back for each of the three knocked out
	if want := "Arena do Caos: vitória na rodada 1, com 40 PV sobrando"; o.Summary != want {
		t.Fatalf("summary %q, want %q", o.Summary, want)
	}
	if got, want := earnedBy(o, "a"), []string{"saude-de-ferro", "a-lenda-vive", "seis-lendario", "cacador-de-cabecas"}; !slices.Equal(got, want) {
		t.Fatalf("a earned %v, want %v", got, want)
	}
	if len(o.Earned) != 1 {
		t.Fatalf("only a earned something: %v", o.Earned)
	}
}

// teamGame starts a 2 against 2 where the first pair (players 0 and 2) mixes the
// collections and the second plays only cats.
func teamGame(t *testing.T) *State {
	t.Helper()
	s, err := Setup(ids(4), Options{Teams: true, Full: true}, t0)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range s.Players {
		col := "gatos"
		if i == 2 {
			col = "caes"
		}
		act(t, s, p.ID, Action{Type: "deck", Collection: col}, env())
	}
	return s
}

func TestPairsWinTogether(t *testing.T) {
	s := teamGame(t)
	(&game{s: s, env: env()}).hurt(0, 99, 1)
	if outcomeOf(s) != nil {
		t.Fatal("one knocked out is not the end")
	}
	s.Players[1].Hp, s.Players[3].Hp = 1, 1
	g := &game{s: s, env: env()}
	g.hurt(1, 5, 2)
	g.hurt(3, 5, 2)
	g.settle()
	id := func(i int) string { return s.Players[i].ID }
	o := outcomeOf(s)
	checkResults(t, o, []games.Result{
		{UserID: id(0), Place: 1, Won: true, Team: "Dupla 1"},
		{UserID: id(1), Place: 2, Team: "Dupla 2"},
		{UserID: id(2), Place: 1, Won: true, Team: "Dupla 1"},
		{UserID: id(3), Place: 2, Team: "Dupla 2"},
	})
	if want := "2 contra 2: a Dupla 1 venceu na rodada 1"; o.Summary != want {
		t.Fatalf("summary %q, want %q", o.Summary, want)
	}
	for i, want := range [][]string{
		{"vitoria-de-carona", "como-cao-e-gato"},
		nil,
		{"saude-de-ferro", "como-cao-e-gato", "cacador-de-cabecas"},
		nil,
	} {
		if got := earnedBy(o, id(i)); !slices.Equal(got, want) {
			t.Fatalf("player %d earned %v, want %v", i, got, want)
		}
	}
}

func TestADrawSharesFirstPlace(t *testing.T) {
	s := newGame(t, 3)
	g := &game{s: s, env: env()}
	g.hurt(2, 99, -1)
	g.settle()
	g = &game{s: s, env: env()}
	g.hurt(0, 99, -1)
	g.hurt(1, 99, -1)
	g.settle()
	o := outcomeOf(s)
	checkResults(t, o, []games.Result{{UserID: "a", Place: 1}, {UserID: "b", Place: 1}, {UserID: "c", Place: 3}})
	if want := "Arena do Caos: empate na rodada 1, ninguém ficou de pé"; o.Summary != want {
		t.Fatalf("summary %q, want %q", o.Summary, want)
	}
	if len(o.Earned) != 0 {
		t.Fatalf("nobody wins anything in a draw: %v", o.Earned)
	}

	s = teamGame(t)
	g = &game{s: s, env: env()}
	for i := range s.Players {
		g.hurt(i, 99, -1)
	}
	g.settle()
	o = outcomeOf(s)
	for _, r := range o.Results {
		if r.Place != 1 || r.Won {
			t.Fatalf("both pairs tie: %+v", o.Results)
		}
	}
	if want := "2 contra 2: empate na rodada 1, ninguém ficou de pé"; o.Summary != want {
		t.Fatalf("summary %q, want %q", o.Summary, want)
	}
}

// over ends a two-player match with a as the winner, and returns what a earned.
func over(t *testing.T, s *State) []string {
	t.Helper()
	(&game{s: s, env: env()}).eliminate(1, 0)
	(&game{s: s, env: env()}).settle()
	if s.Phase != PhaseOver || s.Winner != "a" {
		t.Fatalf("phase %s winner %q", s.Phase, s.Winner)
	}
	return earnedBy(outcomeOf(s), "a")
}

func TestAchievementRules(t *testing.T) {
	t.Run("by a whisker", func(t *testing.T) {
		s := newGame(t, 2)
		s.Players[0].Hp = 1
		if got := over(t, s); !slices.Equal(got, []string{"por-um-fio-de-bigode"}) {
			t.Fatalf("earned %v", got)
		}
		s = newGame(t, 2)
		s.Players[0].Hp = 2
		if got := over(t, s); len(got) != 0 {
			t.Fatalf("2 PV is not a whisker, nor full life: %v", got)
		}
	})

	t.Run("a legend of your own", func(t *testing.T) {
		s := newGame(t, 2)
		s.Players[0].Hp = 5
		put(s, 0, "billy").Loan = 2 // taken from b: not a's
		put(s, 0, "comandante")
		if got := over(t, s); len(got) != 0 {
			t.Fatalf("a borrowed legend counts: %v", got)
		}
		s = newGame(t, 2)
		s.Players[0].Hp = 5
		put(s, 0, "billy")
		if got := over(t, s); !slices.Equal(got, []string{"a-lenda-vive"}) {
			t.Fatalf("earned %v", got)
		}
	})

	t.Run("a deck of your own", func(t *testing.T) {
		s := newGame(t, 2)
		s.Players[0].Hp = 5
		s.Players[0].Custom = slices.Clone(Decks["caes"])
		if got := over(t, s); len(got) != 0 {
			t.Fatalf("whether a deck was built is not public: %v", got)
		}
		s = newGame(t, 2)
		s.Players[0].Hp = 5
		s.Quick = true
		s.Players[0].Custom = slices.Clone(Decks["caes"])
		if got := over(t, s); len(got) != 0 {
			t.Fatalf("the quick game ignores a built deck: %v", got)
		}
		s = newGame(t, 2)
		s.Players[0].Hp = 5
		s.Quick = true
		s.Players[0].Picked = []string{"billy"}
		if got := over(t, s); !slices.Equal(got, []string{"deck-autoral"}) {
			t.Fatalf("a drafted deck in the quick game: %v", got)
		}
	})

	t.Run("a legendary six, even for the loser", func(t *testing.T) {
		s := newGame(t, 2)
		s.Players[1].Hand = []string{"billy"}
		s.Players[1].Energy = 10
		g := &game{s: s, env: env(6, 6, 2)}
		g.play(1, 0)
		if s.Players[1].LegendSixes != 1 {
			t.Fatalf("two sixes on one entrance count once: %d", s.Players[1].LegendSixes)
		}
		over(t, s)
		if got := earnedBy(outcomeOf(s), "b"); !slices.Equal(got, []string{"seis-lendario"}) {
			t.Fatalf("b earned %v", got)
		}
		s = newGame(t, 2)
		s.Players[0].Hand = []string{"meowpatine"}
		(&game{s: s, env: env(5)}).play(0, 0)
		if s.Players[0].LegendSixes != 0 {
			t.Fatal("a five is not a six")
		}
	})

	t.Run("knock-outs are kills only when an opponent did it", func(t *testing.T) {
		s := newGame(t, 3)
		(&game{s: s, env: env()}).hurt(1, 99, 0)
		(&game{s: s, env: env()}).hurt(2, 99, -1) // an empty deck
		if s.Players[0].Kills != 1 {
			t.Fatalf("kills %d", s.Players[0].Kills)
		}
		(&game{s: s, env: env()}).settle()
		if got := earnedBy(outcomeOf(s), "a"); slices.Contains(got, "cacador-de-cabecas") {
			t.Fatalf("one kill is not enough: %v", got)
		}
	})
}

var kebab = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func TestAchievementsAreWellFormed(t *testing.T) {
	all := New().Achievements()
	if len(all) < 6 || len(all) > 8 {
		t.Fatalf("%d achievements", len(all))
	}
	seen := map[string]bool{}
	for _, a := range all {
		if !kebab.MatchString(a.ID) || seen[a.ID] {
			t.Fatalf("bad or repeated id %q", a.ID)
		}
		seen[a.ID] = true
		if a.Name == "" || a.Description == "" {
			t.Fatalf("%s needs a name and a description", a.ID)
		}
	}
}

// Whole bot matches of every kind: the results always match the end of the match, and only
// known achievements are ever earned.
func TestOutcomesOfWholeMatches(t *testing.T) {
	known := map[string]bool{}
	for _, a := range New().Achievements() {
		known[a.ID] = true
	}
	for _, mode := range []struct {
		n     int
		teams bool
		full  bool
	}{{2, false, true}, {3, false, true}, {4, false, true}, {4, true, true}, {2, false, false}, {4, false, false}, {4, true, false}} {
		for seed := uint64(1); seed <= 8; seed++ {
			e := Env{Rng: rand.New(rand.NewPCG(seed, uint64(mode.n))), Now: t0}
			s, err := Setup(ids(mode.n), Options{Teams: mode.teams, Full: mode.full}, t0)
			if err != nil {
				t.Fatal(err)
			}
			for steps := 0; s.Phase != PhaseOver; steps++ {
				if outcomeOf(s) != nil {
					t.Fatal("an outcome before the end")
				}
				if steps > 6000 {
					t.Fatal("no end")
				}
				for _, id := range ids(mode.n) {
					if a := BotAction(s, id, e); a != nil {
						if err := Apply(s, id, *a, e); err != nil {
							t.Fatal(err)
						}
						break
					}
				}
			}
			o := outcomeOf(s)
			if len(o.Results) != mode.n {
				t.Fatalf("%d results for %d players", len(o.Results), mode.n)
			}
			for i, r := range o.Results {
				if r.UserID != s.Players[i].ID {
					t.Fatal("results go in seat order")
				}
				// on a draw nobody won, and the last ones knocked out share first place
				if r.Won != slices.Contains(s.Winners, r.UserID) || (len(s.Winners) > 0 && r.Won != (r.Place == 1)) {
					t.Fatalf("%+v with winners %v", r, s.Winners)
				}
				if r.Place < 1 || r.Place > mode.n || (r.Team != "") != mode.teams {
					t.Fatalf("%+v", r)
				}
			}
			for id, earned := range o.Earned {
				for _, a := range earned {
					if !known[a] {
						t.Fatalf("%s earned the unknown %q", id, a)
					}
				}
			}
		}
	}
}
