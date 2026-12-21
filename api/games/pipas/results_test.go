package pipas

import (
	"reflect"
	"regexp"
	"slices"
	"testing"
)

// flown is a short match played to the end: p0 takes off with a run that flies, p1
// rearranges the sky, p0 wins.
func flown(t *testing.T) *State {
	t.Helper()
	s := scene(t, []string{"b1 b2 b3", "g7 v7 c7"}, "c4 c5 c6 c7 c8 c9 v12 b4", "b7 g1 g2", "* v5")
	s.Flying["p0"] = false
	a := play(t, s, "p0", "b1 b2 b3", "g7 v7 c7", "c4 c5 c6 c7 c8 c9")
	a.Sets[1] = find(t, s, "p0", "g7 v7 c7")[0]
	a.Rides = []int{s.Hands["p0"][6].ID}
	must(t, s, "p0", a, t0)
	must(t, s, "p1", play(t, s, "p1", "b1 b2 b3", "g7 v7 c7 b7"), t0)
	must(t, s, "p2", Action{Type: "draw", Tile: s.Varal[0].ID}, t0)
	must(t, s, "p0", play(t, s, "p0", "b1 b2 b3 b4", "g7 v7 c7 b7"), t0)
	return s
}

func TestOutcome(t *testing.T) {
	s := flown(t)
	if s.Phase != PhaseOver {
		t.Fatal("not over")
	}
	o := outcome(s)
	if !o.Ranked || o.Summary != "15 pipas no céu e 1 rabiola voou embora" {
		t.Fatalf("%+v", o)
	}
	pot := 0
	for i, want := range []struct {
		place int
		won   bool
	}{{1, true}, {2, false}, {3, false}} {
		r := o.Results[i]
		if r.UserID != s.Players[i] || r.Place != want.place || r.Won != want.won || r.Score == nil {
			t.Fatalf("%+v", r)
		}
		pot += int(*r.Score)
	}
	// What the others lose is what the winner gets.
	if pot != 0 || *o.Results[1].Score != -3 {
		t.Fatalf("scores %d %d %d", *o.Results[0].Score, *o.Results[1].Score, *o.Results[2].Score)
	}
	want := map[string][]string{"p0": {"ganhou-o-ceu", "sem-vento"}}
	if !reflect.DeepEqual(o.Earned, want) {
		t.Fatalf("%v", o.Earned)
	}
	s.Phase = PhaseTurn
	if outcome(s) != nil {
		t.Fatal("an outcome before the end")
	}
}

func TestSummary(t *testing.T) {
	s := scene(t, []string{"c1 c2 c3"}, "c4 c9", "g1")
	s.Basket, s.Varal = nil, nil
	must(t, s, "p0", Action{Type: "pass"}, t0)
	must(t, s, "p1", Action{Type: "pass"}, t0)
	if got := summary(s); got != "O vento parou com 3 pipas no céu" {
		t.Fatal(got)
	}
	s.Stats["p0"] = Tally{Flights: 2}
	if got := summary(s); got != "O vento parou com 3 pipas no céu e 2 rabiolas voaram embora" {
		t.Fatal(got)
	}
}

func TestAchievements(t *testing.T) {
	s := flown(t)
	earned := func(p string) []string { return outcome(s).Earned[p] }
	s.Stats["p1"] = Tally{Takeoff: highTakeoff, Flights: 1, Winds: 1, Best: kiteRain, Moved: untangled, Most: comeback}
	if got := earned("p1"); !reflect.DeepEqual(got, []string{"decolagem-alta", "ganhou-o-ceu", "chuva-de-pipas", "no-desfeito"}) {
		t.Fatalf("a loser's: %v", got)
	}
	s.Stats["p0"] = Tally{Takeoff: highTakeoff - 1, Winds: 1, Best: kiteRain - 1, Moved: untangled - 1, Most: comeback}
	if got := earned("p0"); !reflect.DeepEqual(got, []string{"de-virada"}) {
		t.Fatalf("the winner's: %v", got)
	}
	s.Players = append(s.Players, "p3", "p4", "p5")
	if got := earned("p0"); !slices.Contains(got, "ceu-lotado") {
		t.Fatalf("six players: %v", got)
	}

	ids := map[string]bool{"estreia": true, "primeira-vitoria": true, "veterano": true} // the hub's
	for _, a := range New().Achievements() {
		if ids[a.ID] || !regexp.MustCompile(`^[a-z]+(-[a-z]+)*$`).MatchString(a.ID) || a.Name == "" || a.Description == "" {
			t.Errorf("%+v", a)
		}
		ids[a.ID] = true
	}
}
