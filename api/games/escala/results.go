package escala

import (
	"fmt"

	"github.com/nelsul/games-night/api/games"
)

// Achievement ids. The hub stores them for every player who earns one: never rename or
// reuse them.
const (
	achPerfect   = "sincronia-perfeita"
	achSevenOK   = "mente-coletiva"
	achComeback  = "virada-de-jogo"
	achNoneOK    = "cada-um-na-sua"
	achSwaps     = "muda-esse-tema"
	achLoneCard  = "pedra-no-sapato"
	achExtremity = "nos-extremos"
)

// minThemeSwaps is how many theme changes one match needs for "Muda esse tema!".
const minThemeSwaps = 3

// achievements are Escala's own, in the order they are shown. The first five go to the
// whole table, since everyone plays on the same team; the last two to single players.
var achievements = []games.Achievement{
	{ID: achPerfect, Name: "Sincronia perfeita", Description: "Acertar todas as rodadas de uma partida."},
	{ID: achSevenOK, Name: "Mente coletiva", Description: "Acertar as 7 rodadas de uma partida de 7 rodadas."},
	{ID: achComeback, Name: "Virada de jogo", Description: "Errar a primeira rodada e acertar todas as outras."},
	{ID: achNoneOK, Name: "Cada um na sua", Description: "Terminar uma partida sem acertar nenhuma rodada."},
	{ID: achSwaps, Name: "Muda esse tema!", Description: "Trocar de tema 3 vezes ou mais na mesma partida."},
	{ID: achLoneCard, Name: "Pedra no sapato", Description: "Ser a única carta fora do lugar numa rodada."},
	{ID: achExtremity, Name: "Nos extremos", Description: "Tirar o número 1 ou o 100 numa rodada."},
}

// Outcome is how a finished match ended; nil before the end. Escala is cooperative: the
// whole table shares one score (the rounds it sorted right), nobody is placed, and the
// match doesn't count for a ranking. The table wins together when it sorted most rounds
// right, which is two stars or more on the end screen.
//
// Everything here was public by the end: the last round was revealed before the match
// could end, and History only holds revealed lines.
func (s *State) Outcome() *games.Outcome {
	if s.Phase != PhaseOver {
		return nil
	}
	score := s.Score()
	won := score*2 >= s.Rounds
	o := &games.Outcome{Summary: s.summary(), Earned: s.earned()}
	for _, p := range s.Players {
		n := int64(score)
		o.Results = append(o.Results, games.Result{UserID: p, Won: won, Score: &n})
	}
	return o
}

// summary is the match in one line for the history, like the end screen's title.
func (s *State) summary() string {
	switch score := s.Score(); score {
	case s.Rounds:
		return fmt.Sprintf("Sincronia perfeita: o time acertou as %d rodadas", s.Rounds)
	case 0:
		return fmt.Sprintf("O time não acertou nenhuma das %d rodadas", s.Rounds)
	default:
		return fmt.Sprintf("O time acertou %d de %d rodadas", score, s.Rounds)
	}
}

// earned is, by player, the ids of the achievements they earned in a finished match.
// Bots get theirs too; the hub ignores them.
func (s *State) earned() map[string][]string {
	got := map[string]map[string]bool{}
	give := func(p, id string) {
		if !s.has(p) {
			return
		}
		if got[p] == nil {
			got[p] = map[string]bool{}
		}
		got[p][id] = true
	}

	score := s.Score()
	var team []string
	if score == s.Rounds {
		team = append(team, achPerfect)
		if s.Rounds == 7 {
			team = append(team, achSevenOK)
		}
	}
	if s.comeback() {
		team = append(team, achComeback)
	}
	if score == 0 {
		team = append(team, achNoneOK)
	}
	if s.themeSwaps() >= minThemeSwaps {
		team = append(team, achSwaps)
	}
	for _, p := range s.Players {
		for _, id := range team {
			give(p, id)
		}
	}

	for _, r := range s.revealed() {
		if wrong := r.misplaced(); len(wrong) == 1 {
			for p := range wrong {
				give(p, achLoneCard)
			}
		}
		for i, n := range r.Numbers {
			if (n == 1 || n == 100) && i < len(r.Line) {
				give(r.Line[i], achExtremity)
			}
		}
	}

	out := map[string][]string{}
	for p, ids := range got {
		for _, a := range achievements { // in the order they are shown
			if ids[a.ID] {
				out[p] = append(out[p], a.ID)
			}
		}
	}
	return out
}

// comeback: the first round went wrong and every other one right.
func (s *State) comeback() bool {
	if len(s.Results) < 2 || s.Results[0].OK {
		return false
	}
	for _, r := range s.Results[1:] {
		if !r.OK {
			return false
		}
	}
	return true
}

// themeSwaps is how many times the table voted a theme away in this match. Each round
// draws one theme and each passed vote draws another, all kept in Used (a match draws at
// most 7 + 7×3 themes, far fewer than there are, so Used never starts over mid-match).
// Once the match is over every round has been dealt, so the rest are the swaps.
func (s *State) themeSwaps() int {
	return max(len(s.Used)-s.Rounds, 0)
}

// revealed is every round's revealed line. A match that started before History was kept
// still has its last line, which stays on the table after the end.
func (s *State) revealed() []Reveal {
	if len(s.History) > 0 {
		return s.History
	}
	if s.Phase == PhaseOver && len(s.Line) == len(s.Players) {
		return []Reveal{s.reveal()}
	}
	return nil
}

// misplaced is Misplaced for a past line: the cards the reveal marked as out of place.
func (r Reveal) misplaced() map[string]bool {
	if len(r.Numbers) != len(r.Line) {
		return nil
	}
	nums := make(map[string]int, len(r.Line))
	for i, p := range r.Line {
		nums[p] = r.Numbers[i]
	}
	return (&State{Line: r.Line, Numbers: nums}).Misplaced()
}
