package manaux

import (
	"testing"
	"time"
)

// A roll that walks 7 spaces to a card: the dice, seven hops, the landing and the card.
func TestShowTimeAddsUpTheMove(t *testing.T) {
	p := Pacing
	got := showTime([]Event{
		{Type: "roll", Dice: []int{3, 4}},
		{Type: "move", Amount: 7},
		{Type: "land"},
		{Type: "card", Card: "atraso"},
		{Type: "move", Amount: -3},
		{Type: "pay"},
	})
	want := time.Duration(p.Roll+7*p.Step+p.Land+p.Announce+3*p.Step+p.Land) * time.Millisecond
	if got != want {
		t.Fatalf("showTime = %v, want %v", got, want)
	}
	// A move too long to walk jumps: only the landing.
	if got := showTime([]Event{{Type: "move", Amount: 20}}); got != time.Duration(p.Land)*time.Millisecond {
		t.Fatalf("a jump takes %v", got)
	}
	if got := showTime([]Event{{Type: "buy"}, {Type: "turn"}}); got != 0 {
		t.Fatalf("buying and passing the turn take %v", got)
	}
}

// The pause is measured from what this one action logged, not from older news.
func TestSinceIsWhatTheActionLogged(t *testing.T) {
	s := started(t, 2)
	before := s.Seq
	must(t, s, s.cur().ID, Action{Type: "roll"})
	news := s.since(before)
	if len(news) == 0 || news[0].Type != "roll" {
		t.Fatalf("since: %+v", news)
	}
	if showTime(news) < time.Duration(Pacing.Roll)*time.Millisecond {
		t.Fatal("a roll shows for less than the dice")
	}
	if got := s.since(s.Seq); len(got) != 0 {
		t.Fatalf("nothing new, got %+v", got)
	}
}

func TestHostFinishesTheMatchAnyTime(t *testing.T) {
	s := started(t, 3)
	s.Players[2].Cash += 900 * K
	must(t, s, s.cur().ID, Action{Type: "roll"})
	if err := Finish(s); err != nil {
		t.Fatal(err)
	}
	if s.Phase != PhaseOver || s.Winner != "p2" {
		t.Fatalf("phase %s winner %s", s.Phase, s.Winner)
	}
	if last := s.Events[len(s.Events)-1]; last.Type != "over" || last.Text != "host" {
		t.Fatalf("last event %+v", last)
	}
	if Finish(s) == nil {
		t.Fatal("finished twice")
	}

	// Before anyone played there is nothing to rank: the match is cancelled instead.
	fresh, err := Setup(players(2), 20, rng(1), t0)
	if err != nil {
		t.Fatal(err)
	}
	if Finish(fresh) == nil {
		t.Fatal("finished while picking characters")
	}
}
