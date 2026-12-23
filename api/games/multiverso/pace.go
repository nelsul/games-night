package multiverso

import "time"

// How long phones stay on each event of an action before the next one, in ms. A play is told
// in order: the card, the die, the blow, what it did. Every event carries its time (Event.Show),
// so the phones, the pause between bot moves (BotStepPaced) and the clock of the next turn
// always agree. Events without a time happen together with whatever comes next.
const (
	showTurn     = 600  // the banner of a new turn
	showTimeUp   = 900  // the banner of a turn that ran out of time
	showCreature = 450  // a creature lands on the table
	showLegend   = 1000 // a legendary comes in, with its name
	showFaceDown = 300  // a reaction is played face down
	showCard     = 1000 // an action or a reaction, big enough to read
	showRoll     = 1200 // the die tumbles for 500 ms and stays
	showTense    = 2300 // the big die tumbles for 1500 ms and stays
	showSpecial  = 1500 // the full-screen art of a legendary six
	showAttack   = 240  // the attacker lunges and the blow gets there
	showDie      = 120  // creatures break apart one after the other
	showOut      = 900  // a player falls
	// showSettle is the time after the last event, for the numbers to float up.
	showSettle = 450
)

// showOf is how long phones stay on an event.
func showOf(e Event) int {
	switch e.Kind {
	case "turn":
		return showTurn
	case "timeup":
		return showTimeUp
	case "play":
		def := Cards[e.Card]
		switch {
		case def == nil:
			return showFaceDown
		case def.Kind != KindCreature:
			return showCard
		case def.Legendary:
			return showLegend
		}
		return showCreature
	case "trap":
		return showCard
	case "roll":
		if e.Tense {
			return showTense
		}
		return showRoll
	case "special":
		return showSpecial
	case "attack":
		return showAttack
	case "die":
		return showDie
	case "out":
		return showOut
	}
	return 0
}

// ShowTime is how long phones need for the events that came after seq.
func ShowTime(events []Event, seq int) time.Duration {
	n := 0
	for _, e := range events {
		if e.Seq > seq {
			n += e.Show
		}
	}
	if n > 0 {
		n += showSettle
	}
	return time.Duration(n) * time.Millisecond
}

// tense says whether somebody is about to fall, so the next die matters to everybody.
func (s *State) tense() bool {
	for _, p := range s.Players {
		if p.Alive && p.Hp <= max(6, s.StartHp*3/10) {
			return true
		}
	}
	return false
}
