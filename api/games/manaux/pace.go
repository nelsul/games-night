package manaux

import "time"

// Pace is how long the screens take to show a move, in milliseconds. The web plays the
// news one thing at a time with these numbers (static.json has a copy), and the bots
// wait for them (BotStepPaced), so a bot never plays while people are still watching
// the last move.
type Pace struct {
	Roll     int `json:"roll"`     // the dice tumble and rest, so everyone reads them before the pawn walks
	Step     int `json:"step"`     // a pawn's hop from one space to the next
	Walk     int `json:"walk"`     // the longest move walked space by space; longer ones jump
	Land     int `json:"land"`     // after the last hop, before the news of the landing
	Announce int `json:"announce"` // a card, the river turning, the IPCA, a trade or a bankruptcy, shown full screen
}

var Pacing = Pace{Roll: 1300, Step: 330, Walk: 12, Land: 450, Announce: 4500}

// showTime is how long the screens take to show these events (what one action logged).
func showTime(events []Event) time.Duration {
	ms := 0
	for _, e := range events {
		switch e.Type {
		case "roll":
			ms += Pacing.Roll
		case "move":
			if steps := max(e.Amount, -e.Amount); steps > 0 && steps <= Pacing.Walk {
				ms += steps * Pacing.Step
			}
			ms += Pacing.Land
		case "card", "river", "trade", "bankrupt", "inflation":
			ms += Pacing.Announce
		}
	}
	return time.Duration(ms) * time.Millisecond
}

// since is what was logged after seq.
func (s *State) since(seq int) []Event {
	for i, e := range s.Events {
		if e.Seq > seq {
			return s.Events[i:]
		}
	}
	return nil
}
