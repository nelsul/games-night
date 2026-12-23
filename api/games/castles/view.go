package castles

import (
	"slices"
	"time"
)

// PlayerView is what everyone sees of a lord: coins, how many cards still stand and
// the characters of the ones that fell. Standing cards stay face down.
type PlayerView struct {
	ID       string `json:"id"`
	Coins    int    `json:"coins"`
	Standing int    `json:"standing"`
	Fallen   []Role `json:"fallen"`
	Out      bool   `json:"out"`
}

// PendingView is the action being played out, as the whole table sees it.
type PendingView struct {
	Actor      string     `json:"actor"`
	Kind       string     `json:"kind"`
	Target     string     `json:"target,omitempty"`
	Claim      Role       `json:"claim,omitempty"`
	Blocker    string     `json:"blocker,omitempty"`
	BlockClaim Role       `json:"block_claim,omitempty"`
	Waiting    []string   `json:"waiting"` // who may still react in this window
	Deadline   *time.Time `json:"deadline,omitempty"`
}

// Me is what only this player sees.
type Me struct {
	Hand  []Card `json:"hand"`  // standing and fallen cards, characters included
	Drawn []Card `json:"drawn"` // the Herald's 2 cards, while choosing
	Keep  int    `json:"keep"`  // how many to keep in the Diplomacy
	Out   bool   `json:"out"`
	// Can lists what this player may do right now: turn kinds, "challenge", "pass",
	// "block:<role>", "lose" or "keep". Screens and tips read it.
	Can []string `json:"can"`
	// Owe is why this player must give up a card now (challenge, ambush, siege).
	Owe string `json:"owe,omitempty"`
}

// View is what one player may see. The deck's order, other people's standing cards
// and the Herald's draw never leave the server (until the end, when every hand opens).
type View struct {
	Phase      string            `json:"phase"`
	Step       int               `json:"step"` // this moment's number, sent back with an answer to it (Action.Step)
	Players    []PlayerView      `json:"players"`
	Turn       string            `json:"turn"`
	Pending    *PendingView      `json:"pending,omitempty"`
	Loser      string            `json:"loser,omitempty"` // who is picking a card to lose
	Deck       int               `json:"deck"`
	Copies     int               `json:"copies"` // cards of each character in the game
	Events     []Event           `json:"events"`
	Winner     string            `json:"winner,omitempty"`
	Options    Options           `json:"options"`
	ServerTime time.Time         `json:"server_time"`
	Me         Me                `json:"me"`
	Hands      map[string][]Card `json:"hands,omitempty"` // every hand, once the match is over
	Out        []string          `json:"out"`             // who lost their last card, in order
}

func ViewFor(s *State, p string, now time.Time) View {
	v := View{
		Phase:      s.Phase,
		Step:       s.Step,
		Turn:       s.Current(),
		Deck:       len(s.Deck),
		Copies:     Copies(len(s.Players)),
		Events:     append([]Event{}, s.Events...),
		Winner:     s.Winner,
		Out:        nonNil(slices.Clone(s.Out)),
		Options:    s.Options,
		ServerTime: now,
	}
	for _, id := range s.Players {
		pv := PlayerView{ID: id, Coins: s.Coins[id], Standing: s.Hidden(id), Fallen: []Role{}, Out: !s.Alive(id)}
		for _, c := range s.Hands[id] {
			if c.Lost {
				pv.Fallen = append(pv.Fallen, c.Role)
			}
		}
		v.Players = append(v.Players, pv)
	}
	if pd := s.Pending; pd != nil && s.Phase != PhaseOver {
		pv := &PendingView{Actor: pd.Actor, Kind: pd.Kind, Target: pd.Target, Claim: pd.Claim,
			Blocker: pd.Blocker, BlockClaim: pd.BlockClaim, Waiting: nonNil(s.Waiting())}
		if !pd.Deadline.IsZero() && pv.Waiting != nil && len(pv.Waiting) > 0 {
			d := pd.Deadline
			pv.Deadline = &d
		}
		v.Pending = pv
	}
	if s.Phase == PhaseLose && len(s.Losses) > 0 {
		v.Loser = s.Losses[0].Player
	}
	if s.Phase == PhaseOver {
		v.Hands = map[string][]Card{}
		for _, id := range s.Players {
			v.Hands[id] = slices.Clone(s.Hands[id])
		}
	}

	in := slices.Contains(s.Players, p)
	v.Me = Me{Hand: []Card{}, Drawn: []Card{}, Can: []string{}, Out: in && !s.Alive(p)}
	if !in {
		return v // someone watching gets public information only
	}
	v.Me.Hand = slices.Clone(s.Hands[p])
	if s.Phase == PhaseExchange && s.Pending != nil && s.Pending.Actor == p {
		v.Me.Drawn = slices.Clone(s.Drawn)
		v.Me.Keep = s.Hidden(p)
	}
	if v.Loser == p {
		v.Me.Owe = s.Losses[0].Reason
	}
	v.Me.Can = s.can(p, now)
	return v
}

func (s *State) can(p string, now time.Time) []string {
	out := []string{}
	switch s.Phase {
	case PhaseTurn:
		for _, k := range Kinds {
			if s.Allowed(p, k) == nil {
				out = append(out, k)
			}
		}
	case PhaseChallenge, PhaseBlockChallenge:
		if s.eligible(p) {
			if !s.late(now) {
				out = append(out, "challenge")
			}
			out = append(out, "pass")
		}
	case PhaseBlock:
		if s.eligible(p) {
			if !s.late(now) {
				for _, r := range blockersOf[s.Pending.Kind] {
					out = append(out, "block:"+string(r))
				}
			}
			out = append(out, "pass")
		}
	case PhaseLose:
		if len(s.Losses) > 0 && s.Losses[0].Player == p {
			out = append(out, "lose")
		}
	case PhaseExchange:
		if s.Pending != nil && s.Pending.Actor == p {
			out = append(out, "keep")
		}
	}
	return out
}

func nonNil[T any](xs []T) []T {
	if xs == nil {
		return []T{}
	}
	return xs
}
