package truco2

import (
	"math/rand/v2"
	"slices"
)

// Bot strategy, with only what a person in the bot's seat could know: its own hand, the
// vira and what is on the table. It bets about as many turns as it has strong cards, then
// plays to take exactly that many.

// BotAction is what bot wants to do now, or nil when the table isn't waiting on it.
func BotAction(s *State, bot string, rng *rand.Rand) *Action {
	if s.Phase == PhaseOver || s.Current() != bot {
		return nil
	}
	p := s.seat(bot)
	if s.Phase == PhaseBet {
		return &Action{Type: "bet", Bet: botBet(s, p, rng)}
	}
	return &Action{Type: "play", Card: botCard(s, p)}
}

// botBet counts the cards that should take a turn: a manilha nearly always does, an ace,
// two or three often, more so at a small table.
func botBet(s *State, p *Seat, rng *rand.Rand) int {
	want := 0.0
	for _, c := range p.Cards {
		switch {
		case Rank(c) == Manilha(s.Vira):
			want += 0.9
		case Rank(c) >= 7:
			want += 1.6 / float64(len(s.PlayOrder))
		}
	}
	bet := int(want + rng.Float64()*0.8)
	options := s.BetOptions(p.ID)
	// The nearest bet that is allowed.
	best := options[0]
	for _, o := range options {
		if abs(o-bet) < abs(best-bet) {
			best = o
		}
	}
	return best
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// botCard: when it still needs turns, the weakest card that takes this one (its strongest
// when it opens); when it has what it bet, the strongest card that loses.
func botCard(s *State, p *Seat) int {
	hand := slices.Clone(p.Cards)
	slices.SortFunc(hand, func(a, b int) int { return strength(a, s.Vira) - strength(b, s.Vira) })
	best := -1
	for i := range s.Players {
		if c := s.Players[i].Play; c != nil {
			best = max(best, strength(*c, s.Vira))
		}
	}
	needs := p.Bet != nil && p.Wins < *p.Bet
	if needs {
		if best < 0 {
			return hand[len(hand)-1]
		}
		for _, c := range hand {
			if strength(c, s.Vira) > best {
				return c
			}
		}
		return hand[0]
	}
	if best < 0 {
		return hand[0]
	}
	lose := -1
	for _, c := range hand {
		if strength(c, s.Vira) < best {
			lose = c
		}
	}
	if lose >= 0 {
		return lose
	}
	// Every card takes the turn: let it be the strongest, which would take one later anyway.
	return hand[len(hand)-1]
}
