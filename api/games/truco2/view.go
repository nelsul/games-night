package truco2

import "time"

// PlayerView is what the whole table sees of a player: never their cards, only how many.
type PlayerView struct {
	ID    string `json:"id"`
	Lives int    `json:"lives"`
	Cards int    `json:"cards"`
	Bet   *int   `json:"bet"`
	Wins  int    `json:"wins"`
	Play  *int   `json:"play"`
	Out   bool   `json:"out"`
	// OutRound is the round they lost their last card in; 0 while they play.
	OutRound int `json:"out_round"`
}

// MatchView is the match as one player sees it: the table, and their own hand.
type MatchView struct {
	Phase     string       `json:"phase"`
	Round     int          `json:"round"`
	Turn      int          `json:"turn"`
	Turns     int          `json:"turns"`
	TurnsLeft int          `json:"turns_left"`
	Vira      int          `json:"vira"`
	Manilha   int          `json:"manilha"`
	Players   []PlayerView `json:"players"`
	Order     []string     `json:"order"`
	// Current is who the table waits on, until Deadline; Now is the server's clock, so a
	// phone with the wrong time still counts down right.
	Current  string    `json:"current"`
	Deadline time.Time `json:"deadline"`
	Now      time.Time `json:"now"`
	// Hand is the viewer's cards; Options what they may bet, when it is their turn to.
	Hand    []int    `json:"hand"`
	Options []int    `json:"options"`
	Seq     int      `json:"seq"`
	Events  []Event  `json:"events"`
	Winners []string `json:"winners"`
}

// ViewFor is the match for userID. Someone who isn't at the table sees it with no hand.
func ViewFor(s *State, userID string, now time.Time) *MatchView {
	v := &MatchView{
		Phase: s.Phase, Round: s.Round, Turn: s.Turn, Turns: s.Turns, TurnsLeft: s.TurnsLeft,
		Vira: s.Vira, Manilha: Manilha(s.Vira), Order: s.PlayOrder, Current: s.Current(),
		Deadline: s.Deadline, Now: now, Hand: []int{}, Options: []int{}, Seq: s.Seq,
		Events: s.Events, Winners: s.Winners,
	}
	if v.Order == nil {
		v.Order = []string{}
	}
	if v.Events == nil {
		v.Events = []Event{}
	}
	if v.Winners == nil {
		v.Winners = []string{}
	}
	for i := range s.Players {
		p := &s.Players[i]
		v.Players = append(v.Players, PlayerView{ID: p.ID, Lives: p.Lives, Cards: len(p.Cards), Bet: p.Bet, Wins: p.Wins, Play: p.Play, Out: p.Lives <= 0, OutRound: p.OutRound})
		if p.ID == userID {
			v.Hand = append(v.Hand, p.Cards...)
		}
	}
	if s.Phase == PhaseBet && v.Current == userID {
		v.Options = s.BetOptions(userID)
	}
	return v
}
