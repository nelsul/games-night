package linguapresa

import (
	"math/rand/v2"
	"time"
)

// readyPause is how long a bot narrator waits before starting a turn, so the table can
// read the "Vez do time" announcement before the clock runs.
const readyPause = 5 * time.Second

// BotAction is what a bot does now, or nil. A bot narrator starts its turn, skips a few
// cards and ends it: it never scores, because nobody is guessing. A bot's turn is
// really a pause for its team, and people can still tap "Proibida!" on its cards. Bots
// never press "Próximo", so a person always decides when the table moves on.
func BotAction(s *State, bot string, now time.Time, rng *rand.Rand) *Action {
	if s.Phase == PhaseOver || s.Narrator() != bot {
		return nil
	}
	switch s.Phase {
	case PhaseReady:
		return &Action{Type: "start"}
	case PhaseTurn:
		if !now.Before(s.EndsAt) {
			return &Action{Type: "time_up"}
		}
		if s.Skips < MaxSkips && rng.Float64() < 0.8 {
			return &Action{Type: "skip", Seq: s.CardSeq}
		}
		return &Action{Type: "finish"}
	}
	return nil
}

// hubPause is the least the hub itself waits before every bot move (playBots in api/bots.go).
const hubPause = 900 * time.Millisecond

// startWait is how much longer a bot narrator leaves the turn's announcement up before it
// starts, on top of the hub's own pause; 0 when it can start now.
func startWait(s *State, now time.Time) time.Duration {
	return max(0, readyPause-now.Sub(s.ReadyAt)-hubPause)
}

// showCard is how long a bot leaves each card on the table before it moves on, on top of the
// hub's own pause, so people can follow it.
const showCard = 1500 * time.Millisecond

// botPause is how long the table looks at what a bot just did before a bot moves again.
func botPause(a Action) time.Duration {
	switch a.Type {
	case "start", "skip":
		return showCard
	}
	return 0
}
