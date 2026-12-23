package escala

import (
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 20, 0, 0, 0, time.UTC)

// do is act with a clock; "a" hosts.
func do(s *State, user string, a Action, after time.Duration) error {
	return act(s, user, a, user == "a", t0.Add(after), rng())
}

func TestHostGoesOnWithoutSomeone(t *testing.T) {
	s := newMatch(t, 4, 3)
	s.StepAt = t0
	for _, p := range []string{"a", "b"} {
		if err := do(s, p, Action{Type: "clue", Text: "x"}, 50*time.Second); err != nil {
			t.Fatal(err)
		}
	}
	skip := Action{Type: "stand_in", Players: []string{"d"}}
	if err := do(s, "a", skip, 59*time.Second); err == nil {
		t.Fatal("too early")
	}
	if err := do(s, "b", skip, 2*time.Minute); err == nil {
		t.Fatal("only the host decides")
	}
	if err := do(s, "a", Action{Type: "stand_in", Players: []string{"b"}}, 2*time.Minute); err == nil {
		t.Fatal("b already gave a clue: it stays theirs")
	}
	if err := do(s, "a", skip, 60*time.Second); err != nil {
		t.Fatal(err)
	}
	if s.Clues["d"] != botClues[band(s.Numbers["d"])] || s.Phase != PhaseClues || !slices.Equal(s.Away, []string{"d"}) {
		t.Fatalf("d should have a simple clue: %+v", s)
	}

	// The next step starts a new wait, but not for someone already away.
	_ = do(s, "c", Action{Type: "clue", Text: "x"}, 90*time.Second)
	if s.Phase != PhaseOrder {
		t.Fatalf("phase %s", s.Phase)
	}
	if err := do(s, "a", Action{Type: "stand_in", Players: []string{"c"}}, 100*time.Second); err == nil {
		t.Fatal("c has only had 10 seconds")
	}
	if err := do(s, "a", skip, 100*time.Second); err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(s.Line, "d") {
		t.Fatalf("d's card should be in the line: %v", s.Line)
	}

	// Back: they can change what was played for them, and count as here again.
	if err := do(s, "d", Action{Type: "clue", Text: "voltei"}, 110*time.Second); err != nil {
		t.Fatal(err)
	}
	if s.Clues["d"] != "voltei" || len(s.Away) != 0 {
		t.Fatalf("d is back: %+v", s)
	}
}

func TestStandInWithEveryoneGoneReachesTheReveal(t *testing.T) {
	s := newMatch(t, 5, 3)
	s.StepAt = t0
	gone := []string{"b", "c", "d", "e", "a"} // the host never plays for themselves
	_ = do(s, "a", Action{Type: "clue", Text: "x"}, 0)
	if err := do(s, "a", Action{Type: "stand_in", Players: gone}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := do(s, "a", Action{Type: "stand_in", Players: gone}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if slices.Contains(s.Line, "a") || len(s.Line) != 4 || !s.sorted() && len(s.Misplaced()) > 1 {
		t.Fatalf("line %v %v", s.Line, s.Numbers)
	}
	_ = do(s, "a", Action{Type: "place", After: new("")}, time.Minute)
	if err := do(s, "a", Action{Type: "reveal"}, time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := do(s, "a", Action{Type: "stand_in", Players: gone}, time.Hour); err == nil {
		t.Fatal("nobody is waited on after the reveal")
	}
}

func TestVoteCanBeClosedEarly(t *testing.T) {
	for _, tc := range []struct {
		who string
		ok  bool
	}{{"b", true}, {"a", true}, {"c", false}} {
		s := newMatch(t, 4, 3)
		clueAll(t, s)
		theme := s.Theme
		if err := do(s, tc.who, Action{Type: "swap_cancel"}, 0); err == nil {
			t.Fatal("no vote open")
		}
		_ = do(s, "b", Action{Type: "swap_propose"}, 0)
		_ = do(s, "c", Action{Type: "swap_vote", Yes: true}, 0)
		_ = do(s, "a", Action{Type: "swap_vote"}, 0) // d never votes
		err := do(s, tc.who, Action{Type: "swap_cancel"}, 0)
		if (err == nil) != tc.ok {
			t.Fatalf("%s: %v", tc.who, err)
		}
		if !tc.ok {
			continue
		}
		if s.Swap != nil || s.SwapOK || s.SwapSeq != 1 || s.SwapBy != tc.who || s.Theme != theme || s.Phase != PhaseOrder {
			t.Fatalf("the theme should stay: %+v", s)
		}
		// A vote that closes by itself says nobody ended it.
		_ = do(s, "b", Action{Type: "swap_propose"}, 0)
		_ = do(s, "c", Action{Type: "swap_vote"}, 0)
		_ = do(s, "a", Action{Type: "swap_vote"}, 0)
		if s.SwapSeq != 2 || s.SwapBy != "" {
			t.Fatalf("%+v", s)
		}
	}
}

func TestPlacingAfterSomeone(t *testing.T) {
	s := newMatch(t, 4, 3)
	clueAll(t, s)
	put := func(p, after string) error { return Apply(s, p, Action{Type: "place", After: &after}, rng()) }
	for _, m := range [][2]string{{"a", ""}, {"b", "a"}, {"c", ""}, {"a", "b"}} {
		if err := put(m[0], m[1]); err != nil {
			t.Fatal(err)
		}
	}
	if !slices.Equal(s.Line, []string{"c", "b", "a"}) {
		t.Fatalf("line %v", s.Line)
	}
	for _, after := range []string{"d", "a", "zed"} { // not in the line, oneself, nobody
		if err := put("a", after); err == nil {
			t.Fatalf("after %q should fail", after)
		}
	}
	if len(s.Line) != 3 {
		t.Fatalf("a failed move must not lose the card: %v", s.Line)
	}
}

// A match saved before StepAt existed counts from its last move, not from the year 1.
func TestOlderMatchWaitsToo(t *testing.T) {
	s := &State{}
	s.since(t0)
	if w := s.standInWait(t0.Add(20 * time.Second)); w != StandInAfter-20*time.Second {
		t.Fatalf("wait %v", w)
	}
	at := s.StepAt
	s.since(t0.Add(time.Hour))
	if s.StepAt != at {
		t.Fatal("a known step moved")
	}
}
