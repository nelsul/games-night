package folia

import (
	"fmt"

	"github.com/nelsul/games-night/api/games"
)

// Achievement ids. The hub stores them for every player who earns one: never rename or
// reuse them.
const (
	achFirst  = "bloco-na-rua"
	achHalf   = "largo-do-mercado"
	achAll    = "apoteose"
	achTwelve = "doze-mil"
	achTop    = "quinze-mil"
	achBare   = "no-gogo"
)

// topScore is above what most runs of ten streets end with (14,700 to 16,000): taking them all
// isn't enough, they have to be taken fast and with the line whole.
const topScore = 15700

// achievements are Folia's own, in the order they are shown.
var achievements = []games.Achievement{
	{ID: achFirst, Name: "Bloco na rua", Description: "Tomar a primeira rua."},
	{ID: achHalf, Name: "Largo do Mercado", Description: "Tomar cinco ruas numa folia só."},
	{ID: achAll, Name: "Apoteose", Description: "Tomar as dez ruas, da Rua do Sol à Praça da Apoteose."},
	{ID: achTwelve, Name: "Doze mil na avenida", Description: "Terminar uma folia com 12.000 pontos ou mais."},
	{ID: achTop, Name: "Nota dez", Description: "Terminar uma folia com 15.700 pontos ou mais."},
	{ID: achBare, Name: "No gogó", Description: "Tomar cinco ruas sem nunca reforçar o canhão (nem Fôlego, nem Cano duplo)."},
}

// Outcome is how a finished run ended; nil before the end. A run has one player and nobody
// to beat, and its streets are played on the phone, so it is never ranked: the history
// keeps how far it went and its score.
func (s *State) Outcome() *games.Outcome {
	if s.Phase != PhaseOver {
		return nil
	}
	score := int64(s.Score)
	return &games.Outcome{
		Results: []games.Result{{UserID: s.Player, Won: s.Won, Score: &score}},
		Summary: s.summary(),
		Earned:  map[string][]string{s.Player: s.earned()},
	}
}

// points writes a score the way pt-BR does: 12.340.
func points(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

// summary is the run in one line for the history.
func (s *State) summary() string {
	switch {
	case s.Won:
		return fmt.Sprintf("Tomou as dez ruas, com %s pontos", points(s.Score))
	case s.Cleared == 0:
		return fmt.Sprintf("A folia parou na primeira rua, com %s pontos", points(s.Score))
	case s.Cleared == 1:
		return fmt.Sprintf("Tomou 1 rua de %d, com %s pontos", Streets, points(s.Score))
	}
	return fmt.Sprintf("Tomou %d ruas de %d, com %s pontos", s.Cleared, Streets, points(s.Score))
}

// earned is the ids of the achievements the run earned.
func (s *State) earned() []string {
	out := []string{}
	add := func(ok bool, id string) {
		if ok {
			out = append(out, id)
		}
	}
	add(s.Cleared >= 1, achFirst)
	add(s.Cleared >= 5, achHalf)
	add(s.Won, achAll)
	add(s.Score >= 12000, achTwelve)
	add(s.Score >= topScore, achTop)
	add(s.Cleared >= 5 && s.Upgrades["rate"] == 0 && s.Upgrades["barrels"] == 0, achBare)
	return out
}

// Glance is the run for a lock screen. Nobody is waited on with a push: the only player
// is the one who put the phone down.
func (s *State) Glance() *games.Glance {
	g := &games.Glance{
		Title:    fmt.Sprintf("Rua %d de %d", min(s.Cleared+1, Streets), Streets),
		Status:   "Na folia",
		Progress: float64(s.Cleared) / Streets,
		Shared:   []games.Row{{Label: "Pontos", Value: points(s.Score)}},
	}
	if s.Phase == PhaseOver {
		g.Status = "A folia acabou"
		if s.Won {
			g.Status, g.Progress = "Tomou as dez ruas", 1
		}
	}
	return g
}
