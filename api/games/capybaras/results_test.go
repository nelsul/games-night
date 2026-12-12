package capybaras

import (
	"encoding/json"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

// over ends s by hand: out were eaten in this order, the one left wins.
func over(s *State, out ...string) *State {
	s.Out = out
	for _, p := range s.Players {
		if !slices.Contains(out, p) {
			s.Winner = p
		}
	}
	s.Phase = PhaseOver
	return s
}

func earned(e ending, p string) []string {
	return e.outcome().Earned[p]
}

func TestAchievementsAreWellFormed(t *testing.T) {
	kebab := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	seen := map[string]bool{}
	list := New().Achievements()
	if len(list) < 6 || len(list) > 8 {
		t.Fatalf("%d achievements", len(list))
	}
	for _, a := range list {
		if !kebab.MatchString(a.ID) || a.Name == "" || a.Description == "" {
			t.Errorf("malformed achievement %+v", a)
		}
		if seen[a.ID] {
			t.Errorf("achievement %q twice", a.ID)
		}
		seen[a.ID] = true
	}
}

func TestNoOutcomeBeforeTheEnd(t *testing.T) {
	s := setup(t, 3, 11)
	if o := (ending{s: s}).outcome(); o != nil {
		t.Fatalf("a match still going has an outcome: %+v", o)
	}
	s.Phase = PhaseOver // without a winner: not a real ending
	if o := (ending{s: s}).outcome(); o != nil {
		t.Fatalf("an ending without a winner: %+v", o)
	}
}

func TestOutcomePlacesInReverseEatingOrder(t *testing.T) {
	s := over(setup(t, 4, 12), "p2", "p0", "p3")
	o := ending{s: s, did: map[string]tally{"p1": {Dives: 2}, "p3": {Dives: 1, Nopes: 1}}}.outcome()
	if !o.Ranked {
		t.Fatal("Crazy Capybaras is competitive")
	}
	want := map[string]int{"p0": 3, "p1": 1, "p2": 4, "p3": 2}
	if len(o.Results) != 4 {
		t.Fatalf("results %+v", o.Results)
	}
	for i, r := range o.Results {
		if r.UserID != s.Players[i] {
			t.Fatalf("result %d is %s, want seat order", i, r.UserID)
		}
		if r.Place != want[r.UserID] || r.Won != (r.UserID == "p1") || r.Team != "" || r.Score != nil {
			t.Errorf("%s: %+v", r.UserID, r)
		}
	}
	if o.Summary != "A onça devorou 3 capivaras e 3 mergulhos salvaram a pele" {
		t.Errorf("summary %q", o.Summary)
	}
}

func TestSummaryCounts(t *testing.T) {
	for _, c := range []struct {
		did  map[string]tally
		want string
	}{
		{nil, "A onça devorou 1 capivara e ninguém mergulhou"},
		{map[string]tally{"p0": {Dives: 1}}, "A onça devorou 1 capivara e 1 mergulho salvou a pele"},
		{map[string]tally{"p0": {Dives: 1}, "p1": {Dives: 1}}, "A onça devorou 1 capivara e 2 mergulhos salvaram a pele"},
	} {
		s := over(setup(t, 2, 13), "p0")
		if got := (ending{s: s, did: c.did}).outcome().Summary; got != c.want {
			t.Errorf("summary %q, want %q", got, c.want)
		}
	}
}

func TestEachAchievementRule(t *testing.T) {
	cases := []struct {
		name string
		e    ending
		who  string
		want []string // exactly what who earns
	}{
		{"a big table's winner", ending{s: over(setup(t, 6, 1), "p1", "p2", "p3", "p4", "p5"), did: map[string]tally{"p0": {Dives: 1}}},
			"p0", []string{"lagoa-lotada"}},
		{"a table of 5 is not lotada", ending{s: over(setup(t, 5, 1), "p1", "p2", "p3", "p4"), did: map[string]tally{"p0": {Dives: 1}}},
			"p0", nil},
		{"won without diving", ending{s: over(setup(t, 3, 1), "p1", "p2"), did: map[string]tally{"p1": {Dives: 2}}},
			"p0", []string{"nem-precisei-mergulhar"}},
		{"won a duel without diving: too easy", ending{s: over(setup(t, 2, 1), "p1")},
			"p0", nil},
		{"three dives, even when eaten in the end", ending{s: over(setup(t, 2, 1), "p1"), did: map[string]tally{"p1": {Dives: 3}}},
			"p1", []string{"sete-folegos"}},
		{"two dives aren't enough", ending{s: over(setup(t, 2, 1), "p1"), did: map[string]tally{"p1": {Dives: 2}}},
			"p1", nil},
		{"three Nem Vem", ending{s: over(setup(t, 2, 1), "p1"), did: map[string]tally{"p1": {Nopes: 3}}},
			"p1", []string{"nem-vem-que-nao-tem"}},
		{"three steals", ending{s: func() *State { s := over(setup(t, 2, 1), "p1"); s.Steals = map[string]int{"p1": 3, "p0": 2}; return s }(), did: map[string]tally{"p0": {Dives: 1}}},
			"p1", []string{"mao-leve"}},
		{"two steals aren't enough", ending{s: func() *State { s := over(setup(t, 2, 1), "p1"); s.Steals = map[string]int{"p1": 3, "p0": 2}; return s }(), did: map[string]tally{"p0": {Dives: 1}}},
			"p0", nil},
		{"the final duel's trap", ending{s: func() *State { s := over(setup(t, 2, 1), "p1"); s.Trap = "p0"; return s }(), did: map[string]tally{"p0": {Dives: 1}}},
			"p0", []string{"emboscada"}},
		{"ate by your own trap", ending{s: func() *State { s := over(setup(t, 2, 1), "p1"); s.Trap = "p1"; return s }(), did: map[string]tally{"p1": {Dives: 1}}},
			"p1", nil},
		{"the first one eaten", ending{s: over(setup(t, 3, 1), "p2", "p1"), did: map[string]tally{"p0": {Dives: 1}}},
			"p2", []string{"petisco-da-onca"}},
		{"in a duel, the first eaten is just the loser", ending{s: over(setup(t, 2, 1), "p1")},
			"p1", nil},
		{"eaten second", ending{s: over(setup(t, 3, 1), "p2", "p1"), did: map[string]tally{"p0": {Dives: 1}}},
			"p1", nil},
	}
	for _, c := range cases {
		if got := earned(c.e, c.who); !slices.Equal(got, c.want) {
			t.Errorf("%s: %s earned %v, want %v", c.name, c.who, got, c.want)
		}
	}
}

func TestOnlyTakenCardsCountAsSteals(t *testing.T) {
	s := setup(t, 3, 8)
	cur := s.current()
	victim := s.Players[s.nextAlive(s.Turn)]
	now := t0
	pair := func() {
		x, y := give(s, cur, "spa"), give(s, cur, "spa")
		must(t, s, cur, Action{Type: "play", Cards: []int{x.ID, y.ID}, Target: victim}, now)
	}
	resolve := func() {
		now = now.Add(ReactWindow)
		must(t, s, cur, Action{Type: "resolve"}, now)
		now = now.Add(time.Second)
	}
	pair()
	resolve()
	if s.Steals[cur] != 1 {
		t.Fatalf("a pair that took a card: %v", s.Steals)
	}
	// A pair canceled with a Nem Vem takes nothing.
	pair()
	give(s, victim, Nope)
	must(t, s, victim, Action{Type: "nope"}, now)
	resolve()
	// A trio asking for a card the target doesn't hold takes nothing.
	s.Hands[victim] = slices.DeleteFunc(s.Hands[victim], func(c Card) bool { return c.Kind == Peek })
	a, b, c := give(s, cur, "surf"), give(s, cur, "surf"), give(s, cur, "surf")
	must(t, s, cur, Action{Type: "play", Cards: []int{a.ID, b.ID, c.ID}, Target: victim, Ask: Peek}, now)
	resolve()
	if s.Steals[cur] != 1 {
		t.Fatalf("a canceled pair or a missed trio counted: %v", s.Steals)
	}
	// A trio that got its card does.
	give(s, victim, Peek)
	a, b, c = give(s, cur, "surf"), give(s, cur, "surf"), give(s, cur, "surf")
	must(t, s, cur, Action{Type: "play", Cards: []int{a.ID, b.ID, c.ID}, Target: victim, Ask: Peek}, now)
	resolve()
	if s.Steals[cur] != 2 || s.Steals[victim] != 0 {
		t.Fatalf("steals %v", s.Steals)
	}
	// The counts are only for the results: no view carries them.
	s.Trap = cur
	for _, p := range s.Players {
		raw, _ := json.Marshal(ViewFor(s, p, now))
		if strings.Contains(string(raw), `"steals"`) || strings.Contains(string(raw), `"trap"`) {
			t.Fatalf("%s's view: %s", p, raw)
		}
	}
}

func TestTrapIsOnlySetInTheFinalDuel(t *testing.T) {
	s := setup(t, 3, 5)
	dive := func(p string) {
		t.Helper()
		if s.current() != p {
			t.Fatalf("turn of %s, not %s", s.current(), p)
		}
		give(s, p, Dive)
		jaguarOnTop(s)
		must(t, s, p, Action{Type: "draw"}, t0)
		must(t, s, p, Action{Type: "hide", Index: 0}, t0)
	}
	first := s.current()
	dive(first)
	if s.Trap != "" {
		t.Fatalf("a Jaguar hidden with three capybaras left is no trap yet: %q", s.Trap)
	}
	// The next one is eaten by the Jaguar on top.
	victim := s.current()
	s.Hands[victim] = slices.DeleteFunc(s.Hands[victim], func(c Card) bool { return c.Kind == Dive })
	must(t, s, victim, Action{Type: "draw"}, t0)
	if s.alive(victim) || s.aliveCount() != 2 {
		t.Fatal("setup: the victim should be out")
	}
	next := s.current()
	dive(next)
	if s.Trap != next {
		t.Fatalf("trap %q, want %s", s.Trap, next)
	}
	// The other one draws it without a Dive: the trap worked.
	last := s.current()
	s.Hands[last] = slices.DeleteFunc(s.Hands[last], func(c Card) bool { return c.Kind == Dive })
	must(t, s, last, Action{Type: "draw"}, t0)
	if s.Winner != next {
		t.Fatalf("winner %q, want %s", s.Winner, next)
	}
	if got := earned(ending{s: s, did: map[string]tally{first: {Dives: 1}, next: {Dives: 1}}}, next); !slices.Contains(got, "emboscada") {
		t.Fatalf("%s earned %v", next, got)
	}
}

// Whole bot matches: everyone gets one place, the winner alone is first, and every
// earned id is one of the game's achievements.
func TestOutcomeOfWholeMatches(t *testing.T) {
	known := map[string]bool{}
	for _, a := range New().Achievements() {
		known[a.ID] = true
	}
	for n := MinPlayers; n <= MaxPlayers; n++ {
		for seed := range uint64(20) {
			s := setup(t, n, seed*17+uint64(n))
			r := rand.New(rand.NewPCG(seed, 5))
			did := map[string]tally{}
			now := t0
			for step := 0; s.Phase != PhaseOver; step++ {
				if step > 5000 {
					t.Fatalf("n=%d seed=%d: no end", n, seed)
				}
				for _, bot := range s.Players {
					a := BotAction(s, bot, now, r)
					if a == nil {
						continue
					}
					if err := Apply(s, bot, *a, now, r); err != nil {
						t.Fatal(err)
					}
					// What the Outcome query counts in capybaras.actions.
					d := did[bot]
					switch a.Type {
					case "hide":
						d.Dives++
					case "nope":
						d.Nopes++
					}
					did[bot] = d
					break
				}
				now = now.Add(time.Second)
			}
			o := ending{s: s, did: did}.outcome()
			if o == nil {
				t.Fatalf("n=%d seed=%d: no outcome", n, seed)
			}
			places := []int{}
			for i, res := range o.Results {
				if res.UserID != s.Players[i] || res.Won != (res.UserID == s.Winner) || res.Won != (res.Place == 1) {
					t.Fatalf("n=%d seed=%d: %+v", n, seed, res)
				}
				places = append(places, res.Place)
			}
			slices.Sort(places)
			for i, p := range places {
				if p != i+1 {
					t.Fatalf("n=%d seed=%d: places %v", n, seed, places)
				}
			}
			for p, ids := range o.Earned {
				if !slices.Contains(s.Players, p) {
					t.Fatalf("%s isn't playing", p)
				}
				for _, id := range ids {
					if !known[id] {
						t.Fatalf("unknown achievement %q", id)
					}
				}
			}
		}
	}
}
