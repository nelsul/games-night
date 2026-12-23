package folia

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2027, 2, 6, 20, 0, 0, 0, time.UTC)

func run(t *testing.T) *State {
	t.Helper()
	s, err := Setup([]string{"ana"}, rand.New(rand.NewPCG(1, 2)), t0)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// after is a moment n streets' worth of time into the run.
func after(n int) time.Time { return t0.Add(time.Duration(n) * 20 * time.Second) }

func TestSetupIsForOne(t *testing.T) {
	if _, err := Setup([]string{"ana", "bruno"}, rand.New(rand.NewPCG(1, 2)), t0); err == nil {
		t.Fatal("a run for two started")
	}
	s := run(t)
	if s.Phase != PhaseRun || s.Cleared != 0 || s.Score != 0 {
		t.Fatalf("a new run is %+v", s)
	}
}

func TestProgress(t *testing.T) {
	s := run(t)
	if err := Apply(s, "ana", Action{Type: "progress", Cleared: 1, Score: 900, Upgrades: map[string]int{"rate": 1}}, after(1)); err != nil {
		t.Fatal(err)
	}
	if s.Cleared != 1 || s.Score != 900 || s.Upgrades["rate"] != 1 || s.Phase != PhaseRun {
		t.Fatalf("after a street: %+v", s)
	}
	// The same report again (the phone retried) changes nothing and isn't an error.
	if err := Apply(s, "ana", Action{Type: "progress", Cleared: 1, Score: 900, Upgrades: map[string]int{"rate": 1}}, after(1)); err != nil {
		t.Fatal(err)
	}
	// A report that got lost is covered by the next one's totals.
	if err := Apply(s, "ana", Action{Type: "progress", Cleared: 3, Score: 3100, Upgrades: map[string]int{"rate": 2, "heart": 1}}, after(3)); err != nil {
		t.Fatal(err)
	}
	if s.Cleared != 3 || ViewOf(s, nil).Stage != 4 {
		t.Fatalf("after three streets: %+v", s)
	}
}

func TestRefusesWhatNoRunCouldBe(t *testing.T) {
	cases := map[string]struct {
		who string
		a   Action
		at  time.Time
	}{
		"someone else":               {"bruno", Action{Type: "progress", Cleared: 1, Score: 900}, after(1)},
		"an unknown action":          {"ana", Action{Type: "win"}, after(1)},
		"too many points":            {"ana", Action{Type: "progress", Cleared: 1, Score: MaxScore(1) + 1}, after(1)},
		"negative points":            {"ana", Action{Type: "progress", Cleared: 1, Score: -5}, after(1)},
		"an eleventh street":         {"ana", Action{Type: "progress", Cleared: Streets + 1, Score: 100}, after(20)},
		"streets too fast":           {"ana", Action{Type: "progress", Cleared: 4, Score: 3000}, t0.Add(10 * time.Second)},
		"an unknown upgrade":         {"ana", Action{Type: "progress", Cleared: 1, Score: 900, Upgrades: map[string]int{"laser": 1}}, after(1)},
		"an upgrade too high":        {"ana", Action{Type: "progress", Cleared: 5, Score: 900, Upgrades: map[string]int{"barrels": 3}}, after(5)},
		"more upgrades than streets": {"ana", Action{Type: "progress", Cleared: 1, Score: 900, Upgrades: map[string]int{"rate": 1, "heart": 1}}, after(1)},
	}
	for name, c := range cases {
		s := run(t)
		if err := Apply(s, c.who, c.a, c.at); err == nil {
			t.Errorf("%s was accepted", name)
		} else if _, ok := err.(*RuleError); !ok {
			t.Errorf("%s: want a rule error, got %T", name, err)
		}
		if s.Cleared != 0 || s.Score != 0 || s.Phase != PhaseRun {
			t.Errorf("%s changed the run: %+v", name, s)
		}
	}
}

func TestNeverGoesBack(t *testing.T) {
	s := run(t)
	if err := Apply(s, "ana", Action{Type: "progress", Cleared: 2, Score: 2000, Upgrades: map[string]int{"rate": 2}}, after(2)); err != nil {
		t.Fatal(err)
	}
	for name, a := range map[string]Action{
		"fewer streets":   {Type: "progress", Cleared: 1, Score: 2000, Upgrades: map[string]int{"rate": 2}},
		"fewer points":    {Type: "progress", Cleared: 3, Score: 1500, Upgrades: map[string]int{"rate": 2}},
		"a lost upgrade":  {Type: "progress", Cleared: 3, Score: 2500, Upgrades: map[string]int{"rate": 1, "heart": 1}},
		"same, new score": {Type: "progress", Cleared: 2, Score: 2100, Upgrades: map[string]int{"rate": 2}},
	} {
		if err := Apply(s, "ana", a, after(3)); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

func TestEndLost(t *testing.T) {
	s := run(t)
	if err := Apply(s, "ana", Action{Type: "progress", Cleared: 5, Score: 6000, Upgrades: map[string]int{"heart": 3, "glitter": 2}}, after(5)); err != nil {
		t.Fatal(err)
	}
	if s.Outcome() != nil {
		t.Fatal("an outcome before the end")
	}
	if err := Apply(s, "ana", Action{Type: "end", Cleared: 5, Score: 6120, Upgrades: map[string]int{"heart": 3, "glitter": 2}}, after(6)); err != nil {
		t.Fatal(err)
	}
	if s.Phase != PhaseOver || s.Won {
		t.Fatalf("after the end: %+v", s)
	}
	o := s.Outcome()
	if o == nil || o.Ranked || len(o.Results) != 1 || o.Results[0].Won || *o.Results[0].Score != 6120 {
		t.Fatalf("outcome: %+v", o)
	}
	if o.Summary != "Tomou 5 ruas de 10, com 6.120 pontos" {
		t.Errorf("summary: %q", o.Summary)
	}
	got := map[string]bool{}
	for _, id := range o.Earned["ana"] {
		got[id] = true
	}
	for _, id := range []string{achFirst, achHalf, achBare} {
		if !got[id] {
			t.Errorf("missing achievement %s in %v", id, o.Earned["ana"])
		}
	}
	if got[achAll] || got[achTwelve] {
		t.Errorf("earned too much: %v", o.Earned["ana"])
	}
	if err := Apply(s, "ana", Action{Type: "end", Cleared: 5, Score: 6300}, after(7)); err == nil {
		t.Error("a finished run took another report")
	}
}

// The app reports the tenth street as it is taken, which ends the run, and "end" when it
// closes; and any "end" may be sent again when its answer got lost on the way.
func TestTheSameEndAgainIsNoMistake(t *testing.T) {
	up := map[string]int{"rate": 4, "barrels": 2, "drums": 3}
	won := run(t)
	if err := Apply(won, "ana", Action{Type: "progress", Cleared: Streets, Score: 15400, Upgrades: up}, after(Streets)); err != nil {
		t.Fatal(err)
	}
	lost := run(t)
	if err := Apply(lost, "ana", Action{Type: "end", Cleared: 2, Score: 2100, Upgrades: map[string]int{"rate": 2}}, after(3)); err != nil {
		t.Fatal(err)
	}
	for name, s := range map[string]*State{"won": won, "lost": lost} {
		before := *s
		if err := Apply(s, "ana", Action{Type: "end", Cleared: s.Cleared, Score: s.Score, Upgrades: s.Upgrades}, after(Streets+1)); err != nil {
			t.Errorf("%s: the same end was refused: %v", name, err)
		}
		if s.Won != before.Won || s.Score != before.Score || s.Phase != PhaseOver {
			t.Errorf("%s: the same end changed the run: %+v", name, s)
		}
		for what, a := range map[string]Action{
			"more points":  {Type: "end", Cleared: s.Cleared, Score: s.Score + 1, Upgrades: s.Upgrades},
			"more streets": {Type: "progress", Cleared: s.Cleared + 1, Score: s.Score, Upgrades: s.Upgrades},
		} {
			if err := Apply(s, "ana", a, after(Streets+2)); err == nil {
				t.Errorf("%s: %s after the end were accepted", name, what)
			}
		}
		if err := Apply(s, "bruno", Action{Type: "end", Cleared: s.Cleared, Score: s.Score}, after(Streets+2)); err == nil {
			t.Errorf("%s: someone else's report was accepted", name)
		}
	}
}

// The app reports a street as soon as it is taken, and again once its upgrade is picked.
func TestTheUpgradeMayComeAfterItsStreet(t *testing.T) {
	s := run(t)
	if err := Apply(s, "ana", Action{Type: "progress", Cleared: 1, Score: 900}, after(1)); err != nil {
		t.Fatal(err)
	}
	if err := Apply(s, "ana", Action{Type: "progress", Cleared: 1, Score: 900, Upgrades: map[string]int{"heart": 1}}, after(1)); err != nil {
		t.Fatal(err)
	}
	if s.Upgrades["heart"] != 1 || s.Cleared != 1 || s.Score != 900 {
		t.Fatalf("after the pick: %+v", s)
	}
}

func TestTakingTheLastStreetWins(t *testing.T) {
	s := run(t)
	up := map[string]int{"rate": 4, "barrels": 2, "drums": 3}
	if err := Apply(s, "ana", Action{Type: "progress", Cleared: Streets, Score: 15400, Upgrades: up}, after(Streets)); err != nil {
		t.Fatal(err)
	}
	if s.Phase != PhaseOver || !s.Won {
		t.Fatalf("after the last street: %+v", s)
	}
	o := s.Outcome()
	if o.Summary != "Tomou as dez ruas, com 15.400 pontos" || !o.Results[0].Won {
		t.Errorf("outcome: %+v", o)
	}
	if g := s.Glance(); g.Progress != 1 || g.Status != "Tomou as dez ruas" {
		t.Errorf("glance: %+v", g)
	}
}

// Taking the ten streets always gives more than 14,000 points: "Nota dez" asks for more than that.
func TestTopScoreIsMoreThanWinning(t *testing.T) {
	for score, want := range map[int]bool{15400: false, topScore - 1: false, topScore: true} {
		s := &State{Player: "ana", Cleared: Streets, Score: score, Phase: PhaseOver, Won: true}
		if got := slices.Contains(s.earned(), achTop); got != want {
			t.Errorf("%d points: Nota dez = %v", score, got)
		}
		if !slices.Contains(s.earned(), achAll) {
			t.Errorf("%d points: no Apoteose", score)
		}
	}
}

func TestAchievementsAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range achievements {
		if seen[a.ID] || a.Name == "" || a.Description == "" {
			t.Errorf("achievement %+v", a)
		}
		seen[a.ID] = true
	}
}

func TestMaxScore(t *testing.T) {
	if MaxScore(0) != 200 || MaxScore(1) != 200+1250 || MaxScore(Streets) != 200+11500+5500 {
		t.Errorf("MaxScore: %d %d %d", MaxScore(0), MaxScore(1), MaxScore(Streets))
	}
}
