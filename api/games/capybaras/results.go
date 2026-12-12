package capybaras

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

// tally is what one player did in a match, counted from capybaras.actions (State.Events
// only keeps the last few lines of the story). Both are public: the table sees every
// dive and every Nem Vem.
type tally struct {
	Dives int `json:"dives"` // Jaguars escaped with a Mergulho: each dive ends in a hide
	Nopes int `json:"nopes"` // Nem Vem played
}

// ending is a finished match and what each player did in it.
type ending struct {
	s   *State
	did map[string]tally
}

func (e ending) won(p string) bool { return e.s.Winner == p }

// achievement is one of the game's achievements and who earns it at the end of a match.
// Every rule only uses what the whole table saw: never a hand or the deck.
type achievement struct {
	games.Achievement
	earned func(e ending, p string) bool
}

// achievements: never rename or reuse an id, players keep them.
var achievements = []achievement{
	{games.Achievement{ID: "lagoa-lotada", Name: "Lagoa Lotada", Description: "Seja a última capivara de pé numa mesa de 6 ou mais."},
		func(e ending, p string) bool { return e.won(p) && len(e.s.Players) >= 6 }},
	{games.Achievement{ID: "nem-precisei-mergulhar", Name: "Nem Precisei Mergulhar", Description: "Vença uma mesa de 3 ou mais sem usar nenhum Mergulho."},
		func(e ending, p string) bool { return e.won(p) && len(e.s.Players) >= 3 && e.did[p].Dives == 0 }},
	{games.Achievement{ID: "sete-folegos", Name: "Sete Fôlegos", Description: "Escape da onça com um Mergulho 3 vezes na mesma partida."},
		func(e ending, p string) bool { return e.did[p].Dives >= 3 }},
	{games.Achievement{ID: "nem-vem-que-nao-tem", Name: "Nem Vem Que Não Tem", Description: "Jogue 3 Nem Vem na mesma partida."},
		func(e ending, p string) bool { return e.did[p].Nopes >= 3 }},
	{games.Achievement{ID: "mao-leve", Name: "Mão Leve", Description: "Roube 3 cartas na mesma partida com pares ou trincas de capivaras."},
		func(e ending, p string) bool { return e.s.Steals[p] >= 3 }},
	{games.Achievement{ID: "emboscada", Name: "Emboscada", Description: "No mano a mano final, esconda a onça e veja a outra capivara ser devorada por ela."},
		func(e ending, p string) bool { return e.won(p) && e.s.Trap == p }},
	{games.Achievement{ID: "petisco-da-onca", Name: "Petisco da Onça", Description: "Seja a primeira capivara devorada numa mesa de 3 ou mais."},
		func(e ending, p string) bool { return len(e.s.Players) >= 3 && len(e.s.Out) > 0 && e.s.Out[0] == p }},
}

// Achievements lists the game's own achievements; players earn them through Outcome.
func (*Game) Achievements() []games.Achievement {
	out := make([]games.Achievement, len(achievements))
	for i, a := range achievements {
		out[i] = a.Achievement
	}
	return out
}

// Outcome is how the room's open match ended: the last capybara standing first, then
// everyone else in the reverse order the Jaguar ate them. Nil before the end.
func (*Game) Outcome(ctx context.Context, q games.Querier, roomID string) (*games.Outcome, error) {
	var state, did []byte
	err := q.QueryRow(ctx, `
		SELECT m.state, coalesce((
			SELECT jsonb_object_agg(t.user_id, jsonb_build_object('dives', t.dives, 'nopes', t.nopes))
			FROM (
				SELECT a.user_id::text AS user_id,
				       count(*) FILTER (WHERE a.action->>'type' = 'hide') AS dives,
				       count(*) FILTER (WHERE a.action->>'type' = 'nope') AS nopes
				FROM capybaras.actions a
				WHERE a.match_id = m.id
				GROUP BY a.user_id
			) t
		), '{}')
		FROM capybaras.matches m
		WHERE m.room_id = $1 AND m.closed_at IS NULL AND m.state->>'phase' = 'over'`, roomID).Scan(&state, &did)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	e := ending{s: &State{}}
	if err := json.Unmarshal(state, e.s); err != nil {
		return nil, err
	}
	if err := json.Unmarshal(did, &e.did); err != nil {
		return nil, err
	}
	return e.outcome(), nil
}

// outcome sums up a finished match; nil if it isn't over.
func (e ending) outcome() *games.Outcome {
	s := e.s
	if s.Phase != PhaseOver || s.Winner == "" {
		return nil
	}
	o := &games.Outcome{Ranked: true, Summary: e.summary(), Earned: map[string][]string{}}
	for _, p := range s.Players {
		// Out is the order the Jaguar ate people in: the first one eaten is last.
		place := 1
		if i := slices.Index(s.Out, p); i >= 0 {
			place = len(s.Out) + 1 - i
		}
		o.Results = append(o.Results, games.Result{UserID: p, Place: place, Won: place == 1})
		for _, a := range achievements {
			if a.earned(e, p) {
				o.Earned[p] = append(o.Earned[p], a.ID)
			}
		}
	}
	return o
}

// summary is one public line, like "A onça devorou 3 capivaras e 2 mergulhos salvaram a pele".
func (e ending) summary() string {
	dives := 0
	for _, t := range e.did {
		dives += t.Dives
	}
	eaten := "1 capivara"
	if n := len(e.s.Out); n != 1 {
		eaten = fmt.Sprintf("%d capivaras", n)
	}
	switch dives {
	case 0:
		return "A onça devorou " + eaten + " e ninguém mergulhou"
	case 1:
		return "A onça devorou " + eaten + " e 1 mergulho salvou a pele"
	}
	return fmt.Sprintf("A onça devorou %s e %d mergulhos salvaram a pele", eaten, dives)
}
