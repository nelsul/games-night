package castles

import (
	"regexp"
	"slices"
	"testing"
)

// played is a scripted match of three: p0 proves a real Baron, catches p1's bluff, and
// in the end sieges p2 out; p2 hits p0 with a Siege on the way.
func played(t *testing.T) *State {
	t.Helper()
	s := setup(t, 3, DefaultOptions())
	deal(s, "p0", Baron, Knight)
	deal(s, "p1", Guardian, Herald)
	deal(s, "p2", Mercenary, Herald)

	// p0's Tributo is doubted by p1, who was wrong and gives up the Guardian.
	must(t, s, "p0", Action{Type: Tax}, t0)
	must(t, s, "p1", Action{Type: "challenge"}, t0)
	must(t, s, "p1", Action{Type: "lose", Card: cardOf(s, "p1", Guardian)}, t0)
	// p1 bluffs a Baron; p0 catches it and p1 is out.
	must(t, s, "p1", Action{Type: Tax}, t0)
	must(t, s, "p0", Action{Type: "challenge"}, t0)
	if !slices.Equal(s.Out, []string{"p1"}) {
		t.Fatalf("out %v", s.Out)
	}
	// p2 names p0's Knight; p0 names p2's Mercenary, then the Herald.
	s.Coins["p2"] = 7
	must(t, s, "p2", Action{Type: Siege, Target: "p0", Guess: Knight}, t0)
	s.Coins["p0"] = 7
	must(t, s, "p0", Action{Type: Siege, Target: "p2", Guess: Mercenary}, t0)
	must(t, s, "p2", Action{Type: Income}, t0)
	s.Coins["p0"] = 7
	must(t, s, "p0", Action{Type: Siege, Target: "p2", Guess: Herald}, t0)
	if s.Phase != PhaseOver || s.Winner != "p0" {
		t.Fatalf("phase %s winner %q", s.Phase, s.Winner)
	}
	return s
}

func TestStatsCountWhatTheTableSaw(t *testing.T) {
	s := played(t)
	want := map[string]Tally{
		"p0": {Claims: 1, Caught: 1, Proved: 1, Sieges: 2},
		"p1": {Claims: 1},
		"p2": {Sieges: 1},
	}
	for p, w := range want {
		if s.Stats[p] != w {
			t.Errorf("%s: %+v, want %+v", p, s.Stats[p], w)
		}
	}
	if !slices.Equal(s.Out, []string{"p1", "p2"}) {
		t.Fatalf("out %v", s.Out)
	}
	// The order is public: the end screen ranks by it, as Outcome does.
	if v := ViewFor(s, "p1", t0); !slices.Equal(v.Out, s.Out) {
		t.Fatalf("view out %v", v.Out)
	}
}

func TestOutcomePlacesInReverseOrderOut(t *testing.T) {
	o := outcome(played(t))
	if o == nil || !o.Ranked {
		t.Fatalf("outcome %+v", o)
	}
	places := map[string]int{}
	for i, r := range o.Results {
		if r.UserID != players(3)[i] {
			t.Fatalf("results not in seat order: %+v", o.Results)
		}
		places[r.UserID] = r.Place
		if r.Won != (r.Place == 1) {
			t.Fatalf("%s won %v at place %d", r.UserID, r.Won, r.Place)
		}
	}
	if places["p0"] != 1 || places["p2"] != 2 || places["p1"] != 3 {
		t.Fatalf("places %v", places)
	}
	if o.Summary != "5 cartas caíram e 1 blefe foi desmascarado" {
		t.Fatalf("summary %q", o.Summary)
	}
	if !slices.Equal(o.Earned["p0"], []string{"cerco-certeiro"}) || !slices.Equal(o.Earned["p2"], []string{"cerco-certeiro"}) || len(o.Earned["p1"]) != 0 {
		t.Fatalf("earned %v", o.Earned)
	}
}

func TestOutcomeIsNilBeforeTheEnd(t *testing.T) {
	if o := outcome(setup(t, 3, DefaultOptions())); o != nil {
		t.Fatalf("outcome %+v", o)
	}
}

// A winner who never claimed a character and never lost a card, at a table of six.
func TestAchievementsOfAQuietWinner(t *testing.T) {
	s := setup(t, 6, DefaultOptions())
	for _, p := range s.Players[1:] {
		for i := range s.Hands[p] {
			s.Hands[p][i].Lost = true
		}
	}
	s.Phase, s.Winner = PhaseOver, "p0"
	s.Out = []string{"p1", "p2", "p3", "p4", "p5"}
	s.Stats["p3"] = Tally{Caught: 2, Proved: 2, Claims: 4}
	o := outcome(s)
	if !slices.Equal(o.Earned["p0"], []string{"muralhas-intactas", "maos-limpas", "corte-cheia"}) {
		t.Fatalf("p0 earned %v", o.Earned["p0"])
	}
	if !slices.Equal(o.Earned["p3"], []string{"olho-de-falcao", "palavra-de-honra"}) {
		t.Fatalf("p3 earned %v", o.Earned["p3"])
	}
	if o.Summary != "10 cartas caíram e 2 blefes foram desmascarados" {
		t.Fatalf("summary %q", o.Summary)
	}
}

// A match saved before Out was kept still places everyone, the losers last.
func TestOutcomeWithoutTheOrderOut(t *testing.T) {
	s := played(t)
	s.Out = nil
	for _, r := range outcome(s).Results {
		if (r.UserID == "p0") != (r.Place == 1) || (r.UserID != "p0" && r.Place != 3) {
			t.Fatalf("results %+v", outcome(s).Results)
		}
	}
}

func TestAchievementIDsAreKebabAndUnique(t *testing.T) {
	kebab := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	seen := map[string]bool{}
	for _, a := range New().Achievements() {
		if !kebab.MatchString(a.ID) || seen[a.ID] || a.Name == "" || a.Description == "" {
			t.Errorf("achievement %+v", a)
		}
		seen[a.ID] = true
	}
	for _, hub := range []string{"estreia", "primeira-vitoria", "veterano"} {
		if seen[hub] {
			t.Errorf("%s is the hub's", hub)
		}
	}
}
