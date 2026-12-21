package truco2

import (
	"fmt"
	"slices"

	"github.com/nelsul/games-night/api/games"
)

// Achievement ids. The hub stores them for every player who earns one: never rename or
// reuse them.
const (
	achHits  = "blefe-certeiro"
	achFull  = "mao-cheia"
	achLast  = "ultima-carta"
	achSweep = "limpa-a-mesa"
	achZap   = "zap"
)

// achievements are Truco 2's own, in the order they are shown.
var achievements = []games.Achievement{
	{ID: achHits, Name: "Blefe certeiro", Description: "Acertar o blefe em 5 rodadas da mesma partida."},
	{ID: achFull, Name: "Mão cheia", Description: "Vencer a partida ainda com as 5 cartas."},
	{ID: achLast, Name: "Última carta", Description: "Vencer a partida com 1 carta só."},
	{ID: achSweep, Name: "Limpa a mesa", Description: "Apostar e vencer todos os turnos de uma rodada de 3 turnos ou mais."},
	{ID: achZap, Name: "Zap", Description: "Vencer um turno com a manilha de paus."},
}

// Outcome is how a finished match ended; nil before the end. The winner is the last one
// with cards (or, when the last ones lose their last card together, all of them); everyone
// else is placed by how long they lasted.
func (s *State) Outcome() *games.Outcome {
	if s.Phase != PhaseOver {
		return nil
	}
	// The rounds people went out in, latest first: each one is a place after the winners'.
	var rounds []int
	for i := range s.Players {
		p := &s.Players[i]
		if !slices.Contains(s.Winners, p.ID) && !slices.Contains(rounds, p.OutRound) {
			rounds = append(rounds, p.OutRound)
		}
	}
	slices.Sort(rounds)
	slices.Reverse(rounds)

	o := &games.Outcome{Ranked: true, Summary: s.summary(), Earned: map[string][]string{}}
	for i := range s.Players {
		p := &s.Players[i]
		won := slices.Contains(s.Winners, p.ID)
		place := 1
		if !won {
			place = 2 + slices.Index(rounds, p.OutRound)
		}
		score := int64(p.Lives)
		o.Results = append(o.Results, games.Result{UserID: p.ID, Place: place, Won: won, Score: &score})
		o.Earned[p.ID] = p.earned(won)
	}
	return o
}

// summary is the match in one line for the history. It has no names: the history shows
// who won next to it.
func (s *State) summary() string {
	rounds := fmt.Sprintf("%d rodadas", s.Round)
	if s.Round == 1 {
		rounds = "1 rodada"
	}
	if len(s.Winners) != 1 {
		return fmt.Sprintf("Empate: os últimos perderam a última carta juntos, depois de %s", rounds)
	}
	left := s.seat(s.Winners[0]).Lives
	cards := fmt.Sprintf("%d cartas", left)
	if left == 1 {
		cards = "1 carta"
	}
	return fmt.Sprintf("Sobrou um só, com %s, depois de %s", cards, rounds)
}

// earned is the ids of the achievements the player earned in this match.
func (p *Seat) earned(won bool) []string {
	out := []string{}
	add := func(ok bool, id string) {
		if ok {
			out = append(out, id)
		}
	}
	add(p.Hits >= 5, achHits)
	add(won && p.Lives == StartCards, achFull)
	add(won && p.Lives == 1, achLast)
	add(p.Sweep, achSweep)
	add(p.Zap, achZap)
	return out
}

var rankNames = [ranks]string{"4", "5", "6", "7", "Q", "J", "K", "A", "2", "3"}
var suitNames = [4]string{"ouros", "espadas", "copas", "paus"}

// CardName is a card in words: "7 de copas".
func CardName(card int) string { return rankNames[Rank(card)] + " de " + suitNames[Suit(card)] }

// Glance is the match for a lock screen: the round, the vira and the manilha, who the
// table waits on, and each player's own bet and turns taken, which the whole table sees.
// Never a hand. A game doesn't know people's names (they live in the hub), so the status
// says what the table is doing, not who.
func (s *State) Glance() *games.Glance {
	g := &games.Glance{
		Title:  fmt.Sprintf("Rodada %d", s.Round),
		Shared: []games.Row{{Label: "Vira", Value: CardName(s.Vira)}, {Label: "Manilha", Value: rankNames[Manilha(s.Vira)]}},
		Rows:   map[string][]games.Row{},
	}
	if s.Phase == PhaseOver {
		g.Status, g.Progress, g.Shared = "Partida encerrada", 1, nil
		if len(s.Winners) > 1 {
			g.Status = "Partida encerrada em empate"
		}
		return g
	}
	current := s.Current()
	g.EndsAt = s.Deadline
	if s.Phase == PhaseBet {
		g.Status = "A mesa faz os blefes"
		g.Waiting = map[string]string{current: "Faça o seu blefe no Truco 2!"}
	} else {
		g.Status = fmt.Sprintf("Turno %d de %d", s.Turn, s.Turns)
		g.Waiting = map[string]string{current: "Sua vez no Truco 2!"}
	}
	// How far the match is: the cards people have lost, out of all they can lose.
	lost := 0
	for i := range s.Players {
		p := &s.Players[i]
		lost += StartCards - p.Lives
		if p.Lives > 0 && p.Bet != nil {
			g.Rows[p.ID] = []games.Row{{Label: "Seu blefe", Value: fmt.Sprintf("%d, com %d até agora", *p.Bet, p.Wins)}}
		}
	}
	g.Progress = float64(lost) / float64(StartCards*len(s.Players)-1)
	return g
}
