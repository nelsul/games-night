package manaux

import "testing"

// Ends the last turn of round r, so round r+1 begins.
func endRound(t *testing.T, s *State, r int) {
	t.Helper()
	n := len(s.Players)
	s.Round = r
	s.Turn = (s.First + n - 1) % n
	s.Phase = PhaseDone
	must(t, s, s.cur().ID, Action{Type: "end"})
	if s.Round != r+1 {
		t.Fatalf("round %d after ending round %d", s.Round, r)
	}
}

func TestInflationEveryFourRounds(t *testing.T) {
	s := started(t, 2)
	if s.Infl() != 100 {
		t.Fatalf("starts at %d%%", s.Infl())
	}
	for r := 1; r <= 3; r++ {
		endRound(t, s, r)
		if s.Infl() != 100 {
			t.Fatalf("round %d already at %d%%", s.Round, s.Infl())
		}
	}
	endRound(t, s, 4) // round 5: the first rise
	if s.Infl() != 125 {
		t.Fatalf("round 5 at %d%%, want 125", s.Infl())
	}
	found := false
	for _, e := range s.Events {
		if e.Type == "inflation" && e.Amount == 125 {
			found = true
		}
	}
	if !found {
		t.Fatal("no inflation news")
	}
	endRound(t, s, 8) // round 9: compounds
	if s.Infl() != 156 {
		t.Fatalf("round 9 at %d%%, want 156", s.Infl())
	}
	endRound(t, s, 9)
	if s.Infl() != 156 {
		t.Fatalf("round 10 rose again: %d%%", s.Infl())
	}
}

func TestInflationCorrectsRentsCardsAndInstitutes(t *testing.T) {
	s := started(t, 2)
	// Rents follow the index (at 200%, exactly double), a transport's too.
	s.Owner[1] = "p1"
	s.Owner[5] = "p1"
	base, boat := s.Rent(1, "p0", 7), s.Rent(5, "p0", 7)
	s.Inflation = 200
	if got := s.Rent(1, "p0", 7); got != 2*base {
		t.Fatalf("rent %d at 200%%, base %d", got, base)
	}
	if got := s.Rent(5, "p0", 7); got != 2*boat {
		t.Fatalf("boat %d at 200%%, base %d", got, boat)
	}
	s.Inflation = 125
	if got := s.inflate(6 * K); got != 8*K {
		t.Fatalf("R$ 6 mil at 125%% is %d, want R$ 8 mil (7,5 to the nearest mil)", got)
	}

	// An institute: each point of the dice is corrected, so the screen's per-point price
	// times the dice is what is charged.
	s.Owner[12] = "p1"
	if Board[12].Kind != KindInst {
		t.Fatalf("space 12 is %s", Board[12].Kind)
	}
	perPoint := ViewFor(s, "p0").Rent[12]
	want := 7 * perPoint * K
	if s.social("p0", "p1") {
		want /= 2 // the last player pays half to the first
	}
	if got := s.Rent(12, "p0", 7); got != want || perPoint != 5 {
		t.Fatalf("institute: %d for 7 points, %d per point on screen", got, perPoint)
	}

	// A card's money: "Cupuaçu do quintal" gives R$ 100 mil, R$ 200 mil at 200%.
	s.Inflation = 200
	cash := s.cur().Cash
	s.cardEffect("cupuacu", 7)
	if got := s.cur().Cash - cash; got != 200*K {
		t.Fatalf("cupuaçu gave %d at 200%%", got)
	}
}

// Matches saved before the index existed read it as 100.
func TestOldMatchesHaveNoInflation(t *testing.T) {
	s := started(t, 2)
	s.Inflation = 0
	if s.Infl() != 100 || s.inflate(60*K) != 60*K {
		t.Fatalf("an old match is at %d%%", s.Infl())
	}
}
