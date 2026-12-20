package pipas

import (
	"context"
	"fmt"

	"github.com/nelsul/games-night/api/games"
)

var (
	_ games.Resulter = (*Game)(nil)
	_ games.Achiever = (*Game)(nil)
)

// achievement is one of the game's achievements and who earns it at the end of a match.
type achievement struct {
	games.Achievement
	earned func(s *State, p string) bool
}

// What the achievements ask for.
const (
	highTakeoff = 50
	kiteRain    = 8
	untangled   = 6
	comeback    = 20
	fullSky     = 6
)

// achievements: never rename or reuse an id, players keep them.
var achievements = []achievement{
	{games.Achievement{ID: "decolagem-alta", Name: "Decolagem Alta", Description: fmt.Sprintf("Decole com %d pontos ou mais de uma vez.", highTakeoff)},
		func(s *State, p string) bool { return s.Stats[p].Takeoff >= highTakeoff }},
	{games.Achievement{ID: "ganhou-o-ceu", Name: "Ganhou o Céu", Description: fmt.Sprintf("Complete uma rabiola de %d pipas ou mais e veja ela voar.", FlightLen)},
		func(s *State, p string) bool { return s.Stats[p].Flights >= 1 }},
	{games.Achievement{ID: "chuva-de-pipas", Name: "Chuva de Pipas", Description: fmt.Sprintf("Solte %d pipas ou mais em uma só jogada.", kiteRain)},
		func(s *State, p string) bool { return s.Stats[p].Best >= kiteRain }},
	{games.Achievement{ID: "no-desfeito", Name: "Nó Desfeito", Description: fmt.Sprintf("Mude %d pipas do céu de linha em uma só jogada, sem embolar nada.", untangled)},
		func(s *State, p string) bool { return s.Stats[p].Moved >= untangled }},
	{games.Achievement{ID: "sem-vento", Name: "Sem Cata-vento", Description: "Vença sem soltar nenhum cata-vento."},
		func(s *State, p string) bool { return s.Winner == p && s.Stats[p].Winds == 0 }},
	{games.Achievement{ID: "de-virada", Name: "De Virada", Description: fmt.Sprintf("Vença depois de ter %d pipas ou mais na mão.", comeback)},
		func(s *State, p string) bool { return s.Winner == p && s.Stats[p].Most >= comeback }},
	{games.Achievement{ID: "ceu-lotado", Name: "Céu Lotado", Description: fmt.Sprintf("Vença uma mesa de %d ou mais pessoas.", fullSky)},
		func(s *State, p string) bool { return s.Winner == p && len(s.Players) >= fullSky }},
}

// Achievements lists the game's own achievements; players earn them through Outcome.
func (*Game) Achievements() []games.Achievement {
	out := make([]games.Achievement, len(achievements))
	for i, a := range achievements {
		out[i] = a.Achievement
	}
	return out
}

// Outcome is how the room's open match ended. Nil before the end.
func (*Game) Outcome(ctx context.Context, q games.Querier, roomID string) (*games.Outcome, error) {
	m, err := read(ctx, q, roomID)
	if m == nil || err != nil {
		return nil, err
	}
	return outcome(&m.state), nil
}

// outcome sums up a finished match; nil if it isn't over.
func outcome(s *State) *games.Outcome {
	if s.Phase != PhaseOver {
		return nil
	}
	o := &games.Outcome{Ranked: true, Summary: summary(s), Earned: map[string][]string{}}
	by := map[string]Standing{}
	for _, st := range s.Standings() {
		by[st.Player] = st
	}
	for _, p := range s.Players {
		score := int64(by[p].Score)
		o.Results = append(o.Results, games.Result{UserID: p, Place: by[p].Place, Won: by[p].Place == 1, Score: &score})
		for _, a := range achievements {
			if a.earned(s, p) {
				o.Earned[p] = append(o.Earned[p], a.ID)
			}
		}
	}
	return o
}

// summary is one public line, like "41 pipas no céu e 2 rabiolas voaram embora".
func summary(s *State) string {
	up, flights := len(s.Gone), 0
	for _, set := range s.Sky {
		up += len(set.Tiles)
	}
	for _, p := range s.Players {
		flights += s.Stats[p].Flights
	}
	kites := "1 pipa no céu"
	if up != 1 {
		kites = fmt.Sprintf("%d pipas no céu", up)
	}
	if last := s.Events[len(s.Events)-1]; last.Type == "calm" {
		kites = "O vento parou com " + kites
	}
	switch flights {
	case 0:
		return kites
	case 1:
		return kites + " e 1 rabiola voou embora"
	}
	return fmt.Sprintf("%s e %d rabiolas voaram embora", kites, flights)
}
