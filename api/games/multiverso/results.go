package multiverso

import (
	"slices"

	"github.com/nelsul/games-night/api/games"
)

// How a finished match ended, for the hub's history, ranking and achievements. Only public
// facts go out: who won, the places, the pairs, life points and what is on the table. Hands,
// decks and face-down reactions never do.

// outcomeOf is how a finished match ended; nil while it is still being played.
func outcomeOf(s *State) *games.Outcome {
	if s.Phase != PhaseOver {
		return nil
	}
	winners := s.Winners
	if len(winners) == 0 && s.Winner != "" {
		winners = []string{s.Winner}
	}
	o := &games.Outcome{Ranked: true, Summary: summaryOf(s, winners)}
	for i, p := range s.Players {
		won := slices.Contains(winners, p.ID)
		r := games.Result{UserID: p.ID, Place: placeOf(s, i, winners), Won: won}
		if s.Teams {
			r.Team = teamName(i)
		}
		o.Results = append(o.Results, r)
		var earned []string
		for _, a := range achievements {
			if a.earned(s, i, won) {
				earned = append(earned, a.ID)
			}
		}
		if len(earned) > 0 {
			if o.Earned == nil {
				o.Earned = map[string][]string{}
			}
			o.Earned[p.ID] = earned
		}
	}
	return o
}

// placeOf is the final place of player i: 1 for the winners, and then by how long people
// lasted, those knocked out by the same action sharing a place. A pair places together.
// When nobody is left standing (a draw), the last ones knocked out share first place.
func placeOf(s *State, i int, winners []string) int {
	me := s.Players[i]
	if slices.Contains(winners, me.ID) {
		return 1
	}
	if s.Teams {
		if len(winners) == 0 {
			return 1
		}
		return 2
	}
	place := 1
	for j, p := range s.Players {
		if j != i && (p.Alive || p.Out > me.Out) {
			place++
		}
	}
	return place
}

// teamName is the pair of player i, as people read it: players 0 and 2 against 1 and 3.
func teamName(i int) string { return "Dupla " + itoa(i%2+1) }

// modeName is the kind of match, as the table showed it.
func modeName(s *State) string {
	switch {
	case s.Teams:
		return "2 contra 2"
	case len(s.Players) == 2:
		return "Duelo"
	case s.Arena:
		return "Arena do Caos"
	}
	return "Todos contra todos"
}

// summaryOf is the one public line the history shows about the match.
func summaryOf(s *State, winners []string) string {
	mode := modeName(s) + ": "
	round := itoa(s.Round)
	w := -1
	if len(winners) > 0 {
		w = s.index(winners[0])
	}
	switch {
	case w < 0:
		return mode + "empate na rodada " + round + ", ninguém ficou de pé"
	case s.Teams:
		return mode + "a " + teamName(w) + " venceu na rodada " + round
	}
	return mode + "vitória na rodada " + round + ", com " + itoa(s.Players[w].Hp) + " PV sobrando"
}

// achievement is one of the game's achievements and the rule that earns it, checked on the
// state of a finished match for player i (who won it, or not).
type achievement struct {
	games.Achievement
	earned func(s *State, i int, won bool) bool
}

// achievements never change their ids: the hub keeps them for whoever earned them.
var achievements = []achievement{
	{games.Achievement{ID: "saude-de-ferro", Name: "Saúde de ferro", Description: "Vença com a vida cheia, como no começo da partida (ou mais)."},
		func(s *State, i int, won bool) bool {
			p := s.Players[i]
			return won && p.Alive && p.Hp >= s.StartHp
		}},
	{games.Achievement{ID: "por-um-fio-de-bigode", Name: "Por um fio de bigode", Description: "Vença com exatamente 1 PV."},
		func(s *State, i int, won bool) bool {
			p := s.Players[i]
			return won && p.Alive && p.Hp == 1
		}},
	{games.Achievement{ID: "vitoria-de-carona", Name: "Vitória de carona", Description: "Seja eliminado e vença mesmo assim, com a sua dupla."},
		func(s *State, i int, won bool) bool { return won && s.Teams && !s.Players[i].Alive }},
	{games.Achievement{ID: "como-cao-e-gato", Name: "Como cão e gato", Description: "Vença em dupla com alguém da outra coleção."},
		func(s *State, i int, won bool) bool {
			if !won || !s.Teams || len(s.Players) != 4 {
				return false
			}
			mine, theirs := s.Players[i].Collection, s.Players[(i+2)%4].Collection
			return mine != "" && theirs != "" && mine != theirs
		}},
	{games.Achievement{ID: "a-lenda-vive", Name: "A lenda vive", Description: "Vença com um lendário seu em campo."},
		func(s *State, i int, won bool) bool {
			// a creature on loan belongs to somebody else
			return won && slices.ContainsFunc(s.Players[i].Field, func(c *Creature) bool {
				d := Cards[c.Card]
				return d != nil && d.Legendary && c.Loan == 0
			})
		}},
	{games.Achievement{ID: "deck-autoral", Name: "Deck autoral", Description: "Vença com um deck que você fez no draft."},
		func(s *State, i int, won bool) bool {
			// Only the quick game has a draft, and the table saw who drafted. A deck built card by
			// card doesn't count: nobody else is told whether a deck was built or ready-made.
			return won && s.Quick && len(s.Players[i].Picked) > 0
		}},
	{games.Achievement{ID: "seis-lendario", Name: "Seis lendário", Description: "Tire um 6 quando o seu lendário entrar em campo."},
		func(s *State, i int, won bool) bool { return s.Players[i].LegendSixes > 0 }},
	{games.Achievement{ID: "cacador-de-cabecas", Name: "Caçador de cabeças", Description: "Elimine 2 adversários na mesma partida."},
		func(s *State, i int, won bool) bool { return s.Players[i].Kills >= 2 }},
}
