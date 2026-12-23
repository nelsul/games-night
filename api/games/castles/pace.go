package castles

import (
	"slices"
	"time"
)

// How long the screens show what an action did, on the card of the moment: the same times
// as `holds` in web/src/lib/games/castles/moments.ts. Change them together.
const (
	showSmall  = 1500 * time.Millisecond // coins from the treasury, a block that stood, cards swapped
	showSteal  = 2000 * time.Millisecond
	showFight  = 2600 * time.Millisecond // a doubt or a Siege, with who was right
	showLoss   = 2000 * time.Millisecond // a card falling on its own
	showAlso   = 600 * time.Millisecond  // a card falling with the doubt or the Siege that took it
	showOut    = 400 * time.Millisecond  // someone's last card
	hubPause   = 900 * time.Millisecond  // the least the hub waits before any bot move
	botThought = 4 * time.Second         // how long people have a window to themselves
)

// showTime is how long the screens take to show these events (what one action logged).
func showTime(events []Event) time.Duration {
	var d time.Duration
	fight := false
	for _, e := range events {
		switch e.Type {
		case "income", "blocked", "exchange":
			d += showSmall
		case "coins":
			if e.Kind == Steal {
				d += showSteal
			} else {
				d += showSmall
			}
		case "challenge", "siege":
			d += showFight
			fight = true
		case "lose":
			if fight {
				d += showAlso
			} else {
				d += showLoss
			}
		case "out":
			d += showOut
		}
	}
	return d
}

// since is what was logged after seq.
func (s *State) since(seq int) []Event {
	i := slices.IndexFunc(s.Events, func(e Event) bool { return e.Seq > seq })
	if i < 0 {
		return nil
	}
	return s.Events[i:]
}

// botWait is how long the bots hold back: until the screens showed the last result, and,
// while people may still answer a window, until they had a moment to read it. The bots
// that would pass wait too, so nobody can tell who means to doubt.
func botWait(s *State, bots []string, now time.Time) time.Duration {
	until := s.ShowUntil
	person := func(p string) bool { return !slices.Contains(bots, p) }
	if slices.ContainsFunc(s.Waiting(), person) {
		if t := s.PhaseStartedAt.Add(botThought); t.After(until) {
			until = t
		}
	}
	return until.Sub(now)
}

// showPause is what the last result still needs on top of the hub's own pause.
func showPause(s *State, now time.Time) time.Duration {
	return max(0, s.ShowUntil.Add(-hubPause).Sub(now))
}
