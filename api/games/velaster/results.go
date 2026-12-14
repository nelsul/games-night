package velaster

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/nelsul/games-night/api/games"
)

// Vel Aster's own achievements. Their ids are stored for everyone who earns them: never
// rename or reuse one.
const (
	achAteOFim      = "ate-o-fim"
	achAlianca      = "alianca-das-casas"
	achPaz          = "reinos-em-paz"
	achNoite        = "noite-sem-fim"
	achDePe         = "ninguem-fica-para-tras"
	achLenda        = "lenda-de-vel-aster"
	achAmizade      = "amizade-verdadeira"
	tituloAlianca   = "A Aliança das Três Casas"
	tituloNoite     = "A Noite sem Fim"
	subReinosEmPaz  = "Reinos em paz"
	afinidadeMaxima = 5
)

var achievements = []games.Achievement{
	{ID: achAteOFim, Name: "Até o fim", Description: "Chegar a um dos finais da campanha."},
	{ID: achAlianca, Name: "Três cores, um estandarte", Description: "Chegar ao final A Aliança das Três Casas."},
	{ID: achPaz, Name: "Paz entre os reinos", Description: "Terminar a campanha com os reinos em paz."},
	{ID: achNoite, Name: "A noite venceu", Description: "Chegar ao final A Noite sem Fim."},
	{ID: achDePe, Name: "Ninguém fica para trás", Description: "Chegar a um final sem nenhum personagem caído."},
	{ID: achLenda, Name: "Lenda de Vel Aster", Description: "Terminar a campanha com um atributo no máximo."},
	{ID: achAmizade, Name: "Amizade verdadeira", Description: "Terminar a campanha com a afinidade máxima com alguém do elenco."},
}

// Outcome is how a finished campaign ended; nil before the end. Vel Aster is cooperative:
// nobody is placed and it doesn't count for a ranking. The party wins together when it
// reaches an ending that isn't a dark one (the Crown taken, the Arauto's age, the endless
// night). A campaign the host ended early has no ending and no winners.
//
// Everything here is public by the end: the ending, the sheets and the cast's affinities
// are all on the end screen and in the diary.
func (s *State) Outcome() *games.Outcome {
	if s.Fase != FaseFim {
		return nil
	}
	o := &games.Outcome{Earned: map[string][]string{}}
	if s.Final == "" {
		o.Summary = fmt.Sprintf("Campanha encerrada no capítulo %d", s.Numero)
		for _, u := range s.Jogadores {
			o.Results = append(o.Results, games.Result{UserID: u})
		}
		return o
	}
	e, m := s.desfecho()
	venceu := !e.SemExtras
	o.Summary = "Final: " + s.Final
	shared := []string{achAteOFim}
	if e.Titulo == tituloAlianca {
		shared = append(shared, achAlianca)
	}
	if venceu && m.Sub == subReinosEmPaz {
		shared = append(shared, achPaz)
	}
	if e.Titulo == tituloNoite {
		shared = append(shared, achNoite)
	}
	if venceu && s.todosDePe() {
		shared = append(shared, achDePe)
	}
	for _, u := range s.Jogadores {
		o.Results = append(o.Results, games.Result{UserID: u, Won: venceu})
		earned := slices.Clone(shared)
		if f := s.Fichas[u]; f != nil && slices.Contains(slices.Collect(maps.Values(f.Attrs)), MaxAtributo) {
			earned = append(earned, achLenda)
		}
		if s.amigoDeAlguem(s.alias(u)) {
			earned = append(earned, achAmizade)
		}
		o.Earned[u] = earned
	}
	return o
}

// todosDePe says every character still has vigor.
func (s *State) todosDePe() bool {
	for _, u := range s.Jogadores {
		if f := s.Fichas[u]; f == nil || f.Vigor <= 0 {
			return false
		}
	}
	return len(s.Jogadores) > 0
}

// amigoDeAlguem says someone of the cast thinks the world of this player.
func (s *State) amigoDeAlguem(alias string) bool {
	for _, porJogador := range s.Afinidade {
		if porJogador[alias] >= afinidadeMaxima {
			return true
		}
	}
	return false
}

// Outcome is how the room's open campaign ended; nil when there is none or it isn't over.
func (*Game) Outcome(ctx context.Context, q games.Querier, roomID string) (*games.Outcome, error) {
	m, err := load(ctx, q, roomID, false)
	if errors.Is(err, errNoMatch) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return m.state.Outcome(), nil
}

// Achievements are Vel Aster's own.
func (*Game) Achievements() []games.Achievement { return slices.Clone(achievements) }
