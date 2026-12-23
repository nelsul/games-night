package escala

import (
	"math/rand/v2"
	"slices"
	"testing"
	"unicode/utf8"
)

func TestBotCluesAreValid(t *testing.T) {
	for _, c := range botClues {
		if utf8.RuneCountInString(c) > MaxClueRune || isNumber(c) {
			t.Fatalf("bad bot clue %q", c)
		}
	}
	if band(1) != 0 || band(100) != len(botClues)-1 {
		t.Fatal("bands should cover 1 to 100")
	}
}

// Bots only read each other's clues, so two in the same band may swap places, but a bot is
// never in front of one with a smaller clue, whatever people's cards are in between.
func TestBotsLineUpByTheirClues(t *testing.T) {
	r := rand.New(rand.NewPCG(5, 6))
	for range 500 {
		s := newMatch(t, 8, 3)
		s.deal(r)
		people := []string{"a", "b"}
		for _, p := range s.Players {
			clue := botClues[band(s.Numbers[p])]
			if slices.Contains(people, p) {
				clue = "um gato gordo"
			}
			if err := Apply(s, p, Action{Type: "clue", Text: clue}, r); err != nil {
				t.Fatal(err)
			}
		}
		for _, i := range r.Perm(8) {
			p := s.Players[i]
			a := Action{Type: "place", Index: r.IntN(len(s.Line) + 1)}
			if !slices.Contains(people, p) {
				a = *BotAction(s, p, r)
			}
			if err := Apply(s, p, a, r); err != nil {
				t.Fatal(err)
			}
		}
		last := 0
		for _, p := range s.Line {
			if slices.Contains(people, p) {
				continue
			}
			if b := band(s.Numbers[p]); b < last {
				t.Fatalf("bots out of order: %v %v", s.Line, s.Numbers)
			} else {
				last = b
			}
		}
	}
}

// With only people in the line, a bot still goes about where its number says.
func TestBotAmongPeople(t *testing.T) {
	s := newMatch(t, 5, 3)
	clueAll(t, s)
	s.Line = []string{"a", "b", "c", "d"}
	for n, want := range map[int]int{1: 0, 50: 2, 100: 4} {
		s.Numbers["e"] = n
		if got := BotAction(s, "e", rng()).Index; got != want {
			t.Fatalf("number %d at %d, want %d", n, got, want)
		}
	}
}
