package manaux

import (
	"math/rand/v2"
	"slices"
	"time"
)

// Someone who left the table (a dead phone, a nap) must not stop everyone else. There is
// no clock on a turn: when nobody has moved for StandInAfter, the host may ask the game to
// play for whoever the table waits on, the way a bot would, only more careful with someone
// else's money: a stand-in never bets, never saves in the cofrinho and never proposes
// trades, and it turns down an offer nobody answered.

// StandInAfter is how long the table must have been still.
const StandInAfter = 60 * time.Second

// What the table is waiting for.
const (
	WaitPick  = "pick"  // characters
	WaitTrade = "trade" // an answer to an offer
	WaitTurn  = "turn"  // the current player's move
)

// waitingOn is what the table waits for, and from whom, leaving host out: nobody plays
// for themselves. Empty when it only waits on the host, or on nobody.
func (s *State) waitingOn(host string) (string, []string) {
	switch s.Phase {
	case PhaseOver:
		return "", nil
	case PhasePick:
		var who []string
		for _, p := range s.Players {
			if p.Char == "" && p.ID != host && !slices.Contains(s.Bots, p.ID) {
				who = append(who, p.ID)
			}
		}
		if len(who) == 0 {
			return "", nil
		}
		return WaitPick, who
	}
	if t := s.Trade; t != nil && t.To != host && !slices.Contains(s.Bots, t.To) {
		return WaitTrade, []string{t.To}
	}
	if id := s.cur().ID; id != host && !slices.Contains(s.Bots, id) {
		return WaitTurn, []string{id}
	}
	return "", nil
}

// standInWait is how much longer the table must stay still, idle since the last move,
// before the host may play for whoever waitingOn names.
func (s *State) standInWait(why string, idle time.Duration) time.Duration {
	if why == WaitTurn && s.Cover == s.cur().ID {
		return 0
	}
	return max(0, StandInAfter-idle)
}

// sameMoment refuses a request made for another moment of the match: a second tap, or one
// that crossed the move of whoever was thought to be gone.
func (s *State) sameMoment(seq int) error {
	if seq != s.Seq {
		return ruleErr("A mesa já andou. Olhe de novo antes de jogar por alguém.")
	}
	return nil
}

// StandIn plays for whoever the table waits on, at the host's request. It picks the
// missing characters, turns down an offer, or plays the current player's turn up to the
// next thing worth watching (the dice, a card) or to its end.
func StandIn(s *State, host string, idle time.Duration, rng *rand.Rand) error {
	why, who := s.waitingOn(host)
	if why == "" {
		return ruleErr("A mesa não está esperando outra pessoa.")
	}
	if s.standInWait(why, idle) > 0 {
		return ruleErr("Só dá para jogar por outra pessoa depois de um minuto sem nenhuma jogada.")
	}
	switch why {
	case WaitPick:
		for _, id := range who {
			s.log(Event{Type: "cover", Player: id, Text: why, Space: SpaceStart})
			if err := Apply(s, id, *BotAction(s, id, rng), rng); err != nil {
				return err
			}
		}
		return nil
	case WaitTrade:
		to, cur := s.Trade.To, s.cur().ID
		s.log(Event{Type: "cover", Player: to, Text: why, Space: -1})
		if err := Apply(s, to, Action{Type: "reject"}, rng); err != nil {
			return err
		}
		if to != cur {
			// The table was waiting for an answer, not for the current player: they get a
			// wait of their own.
			return nil
		}
	default:
		s.log(Event{Type: "cover", Player: who[0], Text: why, Space: s.cur().At})
	}
	return s.standInTurn(rng)
}

func (s *State) standInTurn(rng *rand.Rand) error {
	id := s.cur().ID
	for range 200 {
		before := s.Seq
		a := botAction(s, id, rng, true)
		if a == nil {
			break
		}
		if err := Apply(s, id, *a, rng); err != nil {
			return err
		}
		if s.Phase == PhaseOver || s.cur().ID != id {
			return nil
		}
		if slices.ContainsFunc(s.since(before), func(e Event) bool {
			return e.Type == "roll" || e.Type == "move" || e.Type == "card"
		}) {
			break
		}
	}
	s.Cover = id
	return nil
}

// CoverView tells the host's screen when to offer StandIn: for whom, why, and how long
// the table must still stay as it is. WaitMS counts from when the view was made, so no
// phone's clock matters.
type CoverView struct {
	Why    string   `json:"why"`
	Who    []string `json:"who"`
	WaitMS int64    `json:"wait_ms"`
	// Seq is the moment this is about; the request takes it back.
	Seq int `json:"seq"`
}

// coverFor is what StandIn would do now for host (nil when nothing).
func coverFor(s *State, host string, idle time.Duration) *CoverView {
	why, who := s.waitingOn(host)
	if why == "" {
		return nil
	}
	return &CoverView{Why: why, Who: who, WaitMS: s.standInWait(why, idle).Milliseconds(), Seq: s.Seq}
}
