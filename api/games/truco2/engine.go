// Package truco2 is Truco 2, the card game of the Truco-2 group (github.com/Truco-2), with
// the rules of its original server (truco2-api, match.service.ts), written again for the hub.
//
// Two to seven people start with five cards each. A round turns up one card (the vira):
// the rank after it is the manilha, which beats everything. Everyone then bets how many of
// the round's turns they will win (their "blefe"), a turn being one card from each player,
// the strongest taking it. Whoever misses their bet gets one card fewer from then on, and
// is out at none. The last one with cards wins.
package truco2

import (
	"math/rand/v2"
	"slices"
	"time"
)

const (
	MinPlayers = 2
	MaxPlayers = 7
	// StartCards is everyone's hand in the first round.
	StartCards = 5
	DeckSize   = 40
	// TurnTime is how long someone has to bet or play before the table may do it for them,
	// at random. It starts when the screens are done showing the last action (ShowTime).
	TurnTime = 30 * time.Second
)

// Phases of a match.
const (
	PhaseBet  = "bet"
	PhasePlay = "play"
	PhaseOver = "over"
)

// A card is a number from 0 to 39, and a higher number beats a lower one: card/4 is its
// rank, from the weakest (4, 5, 6, 7, Q, J, K, A, 2, 3), and card%4 its suit (ouros,
// espadas, copas, paus), which breaks ties between cards of a rank.
const (
	ranks = 10
	// Paus is the strongest suit: the manilha of paus is the best card of a round.
	Paus = 3
)

// Rank is the card's rank, 0 (a four) to 9 (a three).
func Rank(card int) int { return card / 4 }

// Suit is the card's suit, 0 (ouros) to 3 (paus).
func Suit(card int) int { return card % 4 }

// Manilha is the rank that beats every other while vira is on the table: the next one,
// and a four after a three.
func Manilha(vira int) int { return (Rank(vira) + 1) % ranks }

// strength orders the cards of a round: the manilhas above all the others.
func strength(card, vira int) int {
	if Rank(card) == Manilha(vira) {
		return card + 100
	}
	return card
}

// RuleError is a broken rule; its message is shown to players (Portuguese).
type RuleError struct{ Msg string }

func (e *RuleError) Error() string { return e.Msg }

func ruleErr(msg string) error { return &RuleError{Msg: msg} }

// Seat is one player at the table.
type Seat struct {
	ID string `json:"id"`
	// Lives is how many cards they get next round; at 0 they are out.
	Lives int   `json:"lives"`
	Cards []int `json:"cards"`
	// Bet is how many turns of this round they said they would win; nil until they bet.
	Bet  *int `json:"bet"`
	Wins int  `json:"wins"`
	// Play is the card they put down this turn.
	Play *int `json:"play"`
	// OutRound is the round they lost their last card in; 0 while they play.
	OutRound int `json:"out_round,omitempty"`

	// For the achievements: rounds they hit their bet in, whether they took a turn with the
	// manilha of paus, and whether they bet and took every turn of a round of 3 or more.
	Hits  int  `json:"hits,omitempty"`
	Zap   bool `json:"zap,omitempty"`
	Sweep bool `json:"sweep,omitempty"`
}

// Played is a card someone put down in a turn.
type Played struct {
	Player string `json:"player"`
	Card   int    `json:"card"`
}

// Result is how a round went for one player.
type Result struct {
	Player string `json:"player"`
	Bet    int    `json:"bet"`
	Wins   int    `json:"wins"`
	// Lost: they missed their bet and lost a card.
	Lost  bool `json:"lost"`
	Lives int  `json:"lives"`
}

// Event is one thing the last action did, for the screens to show in order. Everything in
// an event is public to the table.
type Event struct {
	// deal, bet, play, turn, round or over.
	Type   string `json:"type"`
	Player string `json:"player,omitempty"`
	// Bet of a "bet"; Card of a "play".
	Bet  *int `json:"bet,omitempty"`
	Card *int `json:"card,omitempty"`
	// Auto: the time ran out and the table bet or played for them.
	Auto bool `json:"auto,omitempty"`
	// A "turn": what was on the table and who took it.
	Plays []Played `json:"plays,omitempty"`
	// A "round": how it went for everyone who played it.
	Results []Result `json:"results,omitempty"`
	// A "deal": the round that starts.
	Round int `json:"round,omitempty"`
	// "over": who won.
	Winners []string `json:"winners,omitempty"`
}

// State is a match.
type State struct {
	// Players in seat order.
	Players []Seat `json:"players"`
	Phase   string `json:"phase"`
	Round   int    `json:"round"`
	// Turn of the round, from 1; Turns is how many the round has and TurnsLeft how many are
	// still to be taken.
	Turn      int `json:"turn"`
	Turns     int `json:"turns"`
	TurnsLeft int `json:"turns_left"`
	Vira      int `json:"vira"`
	// PlayOrder is who bets and plays in this turn, in order; RoundOrder is who opens the
	// rounds, and moves one seat on each round.
	PlayOrder  []string  `json:"play_order"`
	RoundOrder []string  `json:"round_order"`
	Deadline   time.Time `json:"deadline"`
	// Seq counts the actions applied, and Events are what the last one did.
	Seq    int     `json:"seq"`
	Events []Event `json:"events"`
	// Winners, once the match is over: the last one with cards, or everyone who lost their
	// last card in the same final round.
	Winners []string  `json:"winners"`
	Began   time.Time `json:"began"`
}

// Action is what a player sends.
type Action struct {
	// bet, play or timeout (the time of whoever the table waits on ran out).
	Type string `json:"type"`
	Bet  int    `json:"bet,omitempty"`
	Card int    `json:"card,omitempty"`
}

// Setup starts a match: five cards each, the first player opens.
func Setup(players []string, rng *rand.Rand, now time.Time) (*State, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, ruleErr("O Truco 2 é para 2 a 7 pessoas.")
	}
	s := &State{Began: now, RoundOrder: slices.Clone(players), Winners: []string{}}
	for _, id := range players {
		s.Players = append(s.Players, Seat{ID: id, Lives: StartCards})
	}
	s.deal(rng)
	s.Deadline = s.deadline(now)
	return s, nil
}

func (s *State) seat(id string) *Seat {
	for i := range s.Players {
		if s.Players[i].ID == id {
			return &s.Players[i]
		}
	}
	return nil
}

// deal starts the next round: a new vira, everyone still in gets as many cards as they
// have lives, and the round has as many turns as its second biggest hand.
func (s *State) deal(rng *rand.Rand) {
	s.Round++
	s.Turn = 1
	deck := rng.Perm(DeckSize)
	s.Vira, deck = deck[0], deck[1:]
	sizes := make([]int, 0, len(s.Players))
	for i := range s.Players {
		p := &s.Players[i]
		p.Bet, p.Play, p.Wins = nil, nil, 0
		p.Cards, deck = slices.Clone(deck[:p.Lives]), deck[p.Lives:]
		slices.Sort(p.Cards)
		sizes = append(sizes, len(p.Cards))
	}
	slices.Sort(sizes)
	s.Turns = sizes[len(sizes)-2]
	s.TurnsLeft = s.Turns
	s.PlayOrder = slices.Clone(s.RoundOrder)
	s.Phase = PhaseBet
	s.Events = append(s.Events, Event{Type: "deal", Round: s.Round})
}

// deadline is when whoever the table waits on next runs out of time: they get the whole
// TurnTime once the screens are done showing the action just applied.
func (s *State) deadline(now time.Time) time.Time {
	return now.Add(ShowTime(s.Events) + TurnTime)
}

// Current is who the table waits on: the next to bet, or the next to play a card. Empty
// when the match is over.
func (s *State) Current() string {
	for _, id := range s.PlayOrder {
		p := s.seat(id)
		switch s.Phase {
		case PhaseBet:
			if p.Bet == nil {
				return id
			}
		case PhasePlay:
			if p.Play == nil && len(p.Cards) > 0 {
				return id
			}
		}
	}
	return ""
}

// BetOptions is what id may bet now: from nothing to every turn they have cards for. The
// last to bet can't make the bets add up to the round's turns: someone has to miss.
func (s *State) BetOptions(id string) []int {
	p := s.seat(id)
	if p == nil {
		return nil
	}
	top := min(s.Turns, len(p.Cards))
	sum := 0
	for i := range s.Players {
		if b := s.Players[i].Bet; b != nil {
			sum += *b
		}
	}
	last := len(s.PlayOrder) > 0 && s.PlayOrder[len(s.PlayOrder)-1] == id
	options := make([]int, 0, top+1)
	for n := 0; n <= top; n++ {
		if last && sum <= s.Turns && n == s.Turns-sum {
			continue
		}
		options = append(options, n)
	}
	return options
}

// Apply runs one action. A refused action leaves the match as it was.
func Apply(s *State, userID string, a Action, now time.Time, rng *rand.Rand) error {
	if s.seat(userID) == nil {
		return ruleErr("Você não está nessa partida.")
	}
	if s.Phase == PhaseOver {
		return ruleErr("A partida já acabou.")
	}
	seq, events := s.Seq, s.Events
	s.Seq++
	s.Events = nil
	if err := s.apply(userID, a, now, rng); err != nil {
		s.Seq, s.Events = seq, events
		return err
	}
	return nil
}

func (s *State) apply(userID string, a Action, now time.Time, rng *rand.Rand) error {
	current := s.Current()
	auto := false
	if a.Type == "timeout" {
		// Anyone at the table may call time on whoever it waits on: the table then bets or
		// plays for them, at random, as the original did.
		if now.Before(s.Deadline) {
			return ruleErr("Ainda dá tempo.")
		}
		auto = true
		userID = current
		p := s.seat(current)
		if s.Phase == PhaseBet {
			options := s.BetOptions(current)
			a = Action{Type: "bet", Bet: options[rng.IntN(len(options))]}
		} else {
			a = Action{Type: "play", Card: p.Cards[rng.IntN(len(p.Cards))]}
		}
	}
	if userID != current {
		return ruleErr("Não é a sua vez.")
	}
	p := s.seat(userID)
	switch {
	case a.Type == "bet" && s.Phase == PhaseBet:
		if !slices.Contains(s.BetOptions(userID), a.Bet) {
			return ruleErr("Esse blefe não vale agora.")
		}
		bet := a.Bet
		p.Bet = &bet
		s.Events = append(s.Events, Event{Type: "bet", Player: userID, Bet: &bet, Auto: auto})
		if s.Current() == "" {
			s.Phase = PhasePlay
		}
	case a.Type == "play" && s.Phase == PhasePlay:
		i := slices.Index(p.Cards, a.Card)
		if i < 0 {
			return ruleErr("Essa carta não está na sua mão.")
		}
		card := a.Card
		p.Cards = slices.Delete(p.Cards, i, i+1)
		p.Play = &card
		s.Events = append(s.Events, Event{Type: "play", Player: userID, Card: &card, Auto: auto})
		if s.Current() == "" {
			s.endTurn(rng)
		}
	case a.Type == "bet":
		return ruleErr("Os blefes já foram feitos.")
	case a.Type == "play":
		return ruleErr("Primeiro os blefes.")
	default:
		return ruleErr("Ação inválida.")
	}
	if s.Phase != PhaseOver {
		s.Deadline = s.deadline(now)
	}
	return nil
}

// endTurn gives the turn to its strongest card and starts the next one, with the winner
// first, or ends the round.
func (s *State) endTurn(rng *rand.Rand) {
	var plays []Played
	best := -1
	var winner *Seat
	for _, id := range s.PlayOrder {
		p := s.seat(id)
		if p.Play == nil {
			continue
		}
		plays = append(plays, Played{Player: id, Card: *p.Play})
		if v := strength(*p.Play, s.Vira); v > best {
			best, winner = v, p
		}
	}
	winner.Wins++
	if Rank(*winner.Play) == Manilha(s.Vira) && Suit(*winner.Play) == Paus {
		winner.Zap = true
	}
	s.Events = append(s.Events, Event{Type: "turn", Player: winner.ID, Plays: plays})
	s.TurnsLeft--
	for i := range s.Players {
		s.Players[i].Play = nil
	}
	if s.TurnsLeft > 0 {
		s.Turn++
		// Seat order, starting from whoever took the turn.
		var order []string
		for i := range s.Players {
			if s.Players[i].Lives > 0 {
				order = append(order, s.Players[i].ID)
			}
		}
		at := slices.Index(order, winner.ID)
		s.PlayOrder = append(slices.Clone(order[at:]), order[:at]...)
		return
	}
	s.endRound(rng)
}

// endRound takes a card from everyone who missed their bet, puts out whoever has none
// left, and deals the next round or ends the match.
func (s *State) endRound(rng *rand.Rand) {
	var results []Result
	for i := range s.Players {
		p := &s.Players[i]
		if p.Lives <= 0 {
			continue
		}
		bet := 0
		if p.Bet != nil {
			bet = *p.Bet
		}
		lost := bet != p.Wins
		if lost {
			p.Lives--
			if p.Lives == 0 {
				p.OutRound = s.Round
			}
		} else {
			p.Hits++
			if s.Turns >= 3 && p.Wins == s.Turns {
				p.Sweep = true
			}
		}
		results = append(results, Result{Player: p.ID, Bet: bet, Wins: p.Wins, Lost: lost, Lives: p.Lives})
	}
	s.Events = append(s.Events, Event{Type: "round", Results: results, Round: s.Round})

	// The opening moves one seat on, and whoever is out leaves the order.
	s.RoundOrder = append(s.RoundOrder[1:], s.RoundOrder[0])
	s.RoundOrder = slices.DeleteFunc(s.RoundOrder, func(id string) bool { return s.seat(id).Lives <= 0 })
	s.PlayOrder = slices.Clone(s.RoundOrder)
	if len(s.RoundOrder) >= 2 {
		s.deal(rng)
		return
	}
	s.Phase = PhaseOver
	s.Winners = slices.Clone(s.RoundOrder)
	if len(s.Winners) == 0 {
		// Everyone left lost their last card together: they share the win.
		for i := range s.Players {
			if s.Players[i].OutRound == s.Round {
				s.Winners = append(s.Winners, s.Players[i].ID)
			}
		}
	}
	for i := range s.Players {
		s.Players[i].Cards = nil
	}
	s.Events = append(s.Events, Event{Type: "over", Winners: slices.Clone(s.Winners)})
}
