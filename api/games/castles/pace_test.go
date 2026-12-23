package castles

import (
	"testing"
	"time"
)

// A second tap on the same spot reaches the server after the first one closed the window:
// it must not answer the window that opened in its place.
func TestATapOnlyAnswersTheWindowItSaw(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p1", Knight, Baron)
	must(t, s, "p0", Action{Type: Steal, Target: "p1"}, t0)
	seen := ViewFor(s, "p1", t0).Step
	must(t, s, "p2", Action{Type: "pass", Step: seen}, t0)
	must(t, s, "p1", Action{Type: "pass", Step: seen}, t0)
	if s.Phase != PhaseBlock {
		t.Fatalf("phase %s", s.Phase)
	}
	mustFail(t, s, "p1", Action{Type: "block", Claim: Herald, Step: seen}, t0)
	mustFail(t, s, "p1", Action{Type: "pass", Step: seen}, t0)
	must(t, s, "p1", Action{Type: "block", Claim: Knight, Step: ViewFor(s, "p1", t0).Step}, t0)
	// A page from before steps existed says nothing about them.
	must(t, s, "p0", Action{Type: "pass"}, t0)
}

func TestADoubleTapOnADoubtLosesNoCard(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p0", Baron, Herald)
	deal(s, "p1", Knight, Guardian)
	must(t, s, "p0", Action{Type: Tax}, t0)
	seen := s.Step
	must(t, s, "p1", Action{Type: "challenge", Step: seen}, t0)
	if s.Phase != PhaseLose {
		t.Fatalf("phase %s", s.Phase)
	}
	mustFail(t, s, "p1", Action{Type: "lose", Card: cardOf(s, "p1", Knight), Step: seen}, t0)
}

func TestBotsKeepTheTablesPace(t *testing.T) {
	bots := []string{"p1", "p2"}
	s := setup(t, 3, DefaultOptions())
	if botWait(s, bots, t0) > 0 || showPause(s, t0) != 0 {
		t.Fatal("nothing to show yet")
	}
	// A person's income shows for a moment before the next bot plays.
	must(t, s, "p0", Action{Type: Income}, t0)
	if w := botWait(s, bots, t0); w != showSmall {
		t.Fatalf("waits %v", w)
	}
	if p := showPause(s, t0); p != showSmall-hubPause {
		t.Fatalf("pause %v", p)
	}
	now := t0.Add(showSmall)
	if botWait(s, bots, now) > 0 || showPause(s, now) != 0 {
		t.Fatal("the income was shown")
	}

	// The person has the window to themselves for a while, and not a moment more once
	// they answered.
	deal(s, "p1", Baron, Knight)
	must(t, s, "p1", Action{Type: Tax}, now)
	if w := botWait(s, bots, now); w != botThought || !botsMayAct(s, bots) {
		t.Fatalf("waits %v", w)
	}
	must(t, s, "p0", Action{Type: "pass"}, now)
	if w := botWait(s, bots, now); w > 0 {
		t.Fatalf("waits %v for nobody", w)
	}

	// A doubt takes longer to read.
	must(t, s, "p2", Action{Type: "challenge"}, now)
	if w := botWait(s, bots, now); w != showFight {
		t.Fatalf("waits %v after a doubt", w)
	}
}

// Every wait must end: a bot the hub stops asking never plays again.
func TestBotWaitsAreShort(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p0", Baron, Herald)
	deal(s, "p1", Knight)
	must(t, s, "p0", Action{Type: Tax}, t0)
	must(t, s, "p1", Action{Type: "challenge"}, t0)
	if w := showFight + showAlso + showOut + showSmall; botWait(s, []string{"p1", "p2"}, t0) != w || w > 8*time.Second {
		t.Fatalf("waits %v, want %v", botWait(s, []string{"p1", "p2"}, t0), w)
	}
}
