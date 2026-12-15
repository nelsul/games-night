package castles

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

var (
	_ games.Resulter = (*Game)(nil)
	_ games.Achiever = (*Game)(nil)
)

// achievement is one of the game's achievements and who earns it at the end of a match.
// Every rule only uses what the whole table saw (State.Stats, the order lords went out,
// and the hands every end screen opens): never a card still hidden during the match.
type achievement struct {
	games.Achievement
	earned func(s *State, p string) bool
}

// achievements: never rename or reuse an id, players keep them.
var achievements = []achievement{
	{games.Achievement{ID: "olho-de-falcao", Name: "Olho de Falcão", Description: "Desmascare 2 blefes na mesma partida."},
		func(s *State, p string) bool { return s.Stats[p].Caught >= 2 }},
	{games.Achievement{ID: "palavra-de-honra", Name: "Palavra de Honra", Description: "Mostre que dizia a verdade quando duvidarem de você, 2 vezes na mesma partida."},
		func(s *State, p string) bool { return s.Stats[p].Proved >= 2 }},
	{games.Achievement{ID: "cerco-certeiro", Name: "Cerco Certeiro", Description: "Acerte o personagem do alvo num Cerco."},
		func(s *State, p string) bool { return s.Stats[p].Sieges >= 1 }},
	{games.Achievement{ID: "muralhas-intactas", Name: "Muralhas Intactas", Description: "Vença sem perder nenhuma carta."},
		func(s *State, p string) bool { return s.Winner == p && s.Hidden(p) == len(s.Hands[p]) }},
	{games.Achievement{ID: "maos-limpas", Name: "Mãos Limpas", Description: "Vença sem afirmar ser nenhum personagem, nem para bloquear."},
		func(s *State, p string) bool { return s.Winner == p && s.Stats[p].Claims == 0 }},
	{games.Achievement{ID: "corte-cheia", Name: "Corte Cheia", Description: "Vença uma mesa de 6 ou mais lordes."},
		func(s *State, p string) bool { return s.Winner == p && len(s.Players) >= 6 }},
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
	var state []byte
	err := q.QueryRow(ctx, `SELECT state FROM castles.matches WHERE room_id = $1 AND closed_at IS NULL AND state->>'phase' = 'over'`, roomID).Scan(&state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(state, &s); err != nil {
		return nil, err
	}
	return outcome(&s), nil
}

// outcome sums up a finished match: the last lord standing first, then everyone else in
// the reverse order they lost their last card. Nil if it isn't over.
func outcome(s *State) *games.Outcome {
	if s.Phase != PhaseOver || s.Winner == "" {
		return nil
	}
	o := &games.Outcome{Ranked: true, Summary: summary(s), Earned: map[string][]string{}}
	for _, p := range s.Players {
		place := len(s.Players) // not on the list (a match from before it was kept): last
		if p == s.Winner {
			place = 1
		} else if i := slices.Index(s.Out, p); i >= 0 {
			place = len(s.Out) + 1 - i
		}
		o.Results = append(o.Results, games.Result{UserID: p, Place: place, Won: place == 1})
		for _, a := range achievements {
			if a.earned(s, p) {
				o.Earned[p] = append(o.Earned[p], a.ID)
			}
		}
	}
	return o
}

// summary is one public line, like "7 cartas caíram e 2 blefes foram desmascarados".
func summary(s *State) string {
	fallen, caught := 0, 0
	for _, p := range s.Players {
		fallen += len(s.Hands[p]) - s.Hidden(p)
		caught += s.Stats[p].Caught
	}
	cards := "1 carta caiu"
	if fallen != 1 {
		cards = fmt.Sprintf("%d cartas caíram", fallen)
	}
	switch caught {
	case 0:
		return cards + " e nenhum blefe foi desmascarado"
	case 1:
		return cards + " e 1 blefe foi desmascarado"
	}
	return fmt.Sprintf("%s e %d blefes foram desmascarados", cards, caught)
}
