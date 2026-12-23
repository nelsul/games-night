package escala

import (
	"math/rand/v2"
	"slices"
	"time"
)

// Someone who lost the connection must not stop everyone else: a round needs everybody's
// clue and card. There is no clock on them, but once a step has gone on for StandInAfter the
// host may go on without who is missing, and the game plays the simplest clue or card for
// them. They can still change both when they come back.

// StandInAfter is how long a step must have been going on before the host can do that.
const StandInAfter = 60 * time.Second

// missing is who the table still waits on in this step.
func (s *State) missing() []string {
	var who []string
	for _, p := range s.Players {
		if (s.Phase == PhaseClues && s.Clues[p] == "") || (s.Phase == PhaseOrder && !slices.Contains(s.Line, p)) {
			who = append(who, p)
		}
	}
	return who
}

// since fills StepAt for a match saved before it existed: the step began no later than the
// last move.
func (s *State) since(updated time.Time) {
	if s.StepAt.IsZero() {
		s.StepAt = updated
	}
}

// standInWait is how much longer the step must go on before the host may go on without
// someone who isn't away yet.
func (s *State) standInWait(now time.Time) time.Duration {
	return max(0, StandInAfter-now.Sub(s.StepAt))
}

// StandIn plays the clue or the card the given people still owe, at the host's request.
// Someone the table already went on without needs no new wait until they play again.
func StandIn(s *State, host string, who []string, now time.Time, rng *rand.Rand) error {
	missing := s.missing()
	var play []string
	for _, p := range who {
		if p == host || !slices.Contains(missing, p) || slices.Contains(play, p) {
			continue // they may have just played
		}
		if !slices.Contains(s.Away, p) && s.standInWait(now) > 0 {
			return ruleErr("Só dá para seguir sem alguém depois de um minuto de espera.")
		}
		play = append(play, p)
	}
	if len(play) == 0 {
		return ruleErr("A mesa não está mais esperando essa pessoa.")
	}
	for _, p := range play {
		if err := Apply(s, p, *simpleMove(s, p), rng); err != nil {
			return err
		}
		s.Away = append(s.Away, p)
	}
	return nil
}
