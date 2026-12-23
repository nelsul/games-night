package escala

import (
	"math"
	"math/rand/v2"
	"slices"
)

// botClues are ten sizes that fit any theme, smallest first. The table can tell their order
// at a glance, so the bots' clues are as good as a careful person's.
var botClues = []string{
	"praticamente nada",
	"bem pouquinho",
	"pouco",
	"menos que a média",
	"médio, puxando pra menos",
	"médio, puxando pra mais",
	"mais que a média",
	"bastante",
	"demais da conta",
	"o máximo possível",
}

// band is which of botClues describes number n.
func band(n int) int { return (n - 1) * len(botClues) / 100 }

// bandMiddle is the number in the middle of a band.
func bandMiddle(b int) float64 { return (float64(b) + 0.5) * 100 / float64(len(botClues)) }

// BotAction is what a bot does now, or nil if it has nothing to do. Bots write a clue
// matching their number and slot their card in by the other clues; they never reveal, so
// a person always decides when the table is done.
func BotAction(s *State, bot string, rng *rand.Rand) *Action {
	if s.Swap != nil {
		if _, voted := s.Swap.Votes[bot]; !voted {
			return &Action{Type: "swap_vote", Yes: rng.Float64() < 0.6}
		}
		return nil // wait for the table to settle the vote
	}
	return simpleMove(s, bot)
}

// simpleMove is the clue or the card p still owes the table, played the simplest way; nil
// when they owe nothing. It only uses what p knows: their own number and everyone's clues.
func simpleMove(s *State, p string) *Action {
	switch {
	case s.Phase == PhaseClues && s.Clues[p] == "":
		return &Action{Type: "clue", Text: botClues[band(s.Numbers[p])]}
	case s.Phase == PhaseOrder && !slices.Contains(s.Line, p):
		return &Action{Type: "place", Index: s.slotFor(p)}
	}
	return nil
}

// slotFor is where p's card goes among the others: after the last bot clue as small as p's
// number and before the first bigger one. The cards in between are people's, whose free
// clues can't be read here, so p goes among them in proportion to the number.
func (s *State) slotFor(p string) int {
	n := s.Numbers[p]
	line := slices.DeleteFunc(slices.Clone(s.Line), func(q string) bool { return q == p })
	from, to := 0, len(line)
	low, high := 0.0, 100.0
	for i, q := range line {
		b := slices.Index(botClues, s.Clues[q])
		if b < 0 {
			continue
		}
		if b > band(n) {
			to, high = i, bandMiddle(b)
			break
		}
		from, low = i+1, bandMiddle(b)
	}
	share := min(max((float64(n)-low)/(high-low), 0), 1)
	return from + int(math.Round(share*float64(to-from)))
}
