package neve

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/nelsul/games-night/api/games"
)

// Antes da Neve's own achievements. Their ids are stored for everyone who earns them:
// never rename or reuse one.
const (
	achBell     = "sino-tocado"
	achEarly    = "antes-da-neve"
	achHard     = "invernada"
	achMarks    = "quem-veio-antes"
	achCandles  = "velas-inteiras"
	achOmens    = "mau-agouro"
	achSure     = "mao-certa"
	achEmber    = "ultima-brasa"
	achCamp     = "roda-de-fogueira"
	achToll     = "troco-certo"
	achHeirs    = "heranca"
	achNoHurry  = "sem-pressa"
	totalMarks  = 8
	campsWanted = 3
)

var achievements = []games.Achievement{
	{ID: achBell, Name: "O Sino tocou", Description: "Tocar o Sino da Alvorada."},
	{ID: achEarly, Name: "Antes da neve", Description: "Tocar o Sino antes da primeira neve, na Jornada ou na Invernada."},
	{ID: achHard, Name: "Inverno de verdade", Description: "Tocar o Sino na Invernada."},
	{ID: achMarks, Name: "Quem veio antes", Description: "Visitar os 8 marcos da Comitiva numa jornada."},
	{ID: achCandles, Name: "Velas inteiras", Description: "Tocar o Sino sem gastar nenhuma Vela."},
	{ID: achOmens, Name: "Mau agouro, bom fim", Description: "Vencer os três Presságios de uma jornada."},
	{ID: achSure, Name: "Mão certa", Description: "Fazer um Perfeito de 4 slots sem gastar Brasa."},
	{ID: achEmber, Name: "Última brasa", Description: "Derrubar um guardião num ataque em que o herói gastou a última Brasa."},
	{ID: achCamp, Name: "Roda de fogueira", Description: "Dormir na estrada com os três heróis juntos 3 vezes numa jornada."},
	{ID: achToll, Name: "Troco certo", Description: "Pagar a travessia ao Barqueiro."},
	{ID: achHeirs, Name: "Herança", Description: "Terminar uma jornada com 3 relíquias da Comitiva em uso."},
	{ID: achNoHurry, Name: "Sem pressa", Description: "Parar para olhar a Chuva de Folhas e ainda tocar o Sino."},
}

// score is for the history: there is no ranking.
func (s *State) score() int {
	n := 60*len(s.Marks) + 100*s.Stats.Omens + 50*s.Candles
	if s.Won {
		n += 1000 + 40*(s.level().Close-s.Day)
	} else {
		n += 10 * s.Stats.Farthest
	}
	switch s.Difficulty {
	case Hard:
		n = n * 3 / 2
	case Easy:
		n = n * 3 / 4
	}
	return n
}

func (s *State) summary() string {
	if !s.Won {
		return "A neve fechou o passo com a comitiva " + regionIn[Hex{Y: s.Stats.Farthest}.region()] + "."
	}
	marks := fmt.Sprintf("com %d marcos visitados", len(s.Marks))
	switch len(s.Marks) {
	case 0:
		marks = "sem parar em nenhum marco"
	case 1:
		marks = "com 1 marco visitado"
	}
	return fmt.Sprintf("A comitiva tocou o Sino no dia %d, %s.", s.Day, marks)
}

// Outcome is how the journey ended; nil before that. Everyone shares it: the company wins
// or loses together, and nobody is ranked.
func (s *State) Outcome() *games.Outcome {
	if s.Phase != PhaseOver {
		return nil
	}
	relics := 0
	for _, h := range s.Heroes {
		for _, id := range []string{baseID(h.Weapon), h.Outfit, h.Trinkets[0], h.Trinkets[1]} {
			if isRelic(id) {
				relics++
			}
		}
	}
	var shared []string
	earn := func(ok bool, id string) {
		if ok {
			shared = append(shared, id)
		}
	}
	earn(s.Won, achBell)
	earn(s.Won && s.Day <= s.level().Snow && s.Difficulty != Easy, achEarly)
	earn(s.Won && s.Difficulty == Hard, achHard)
	earn(len(s.Marks) >= totalMarks, achMarks)
	earn(s.Won && s.Stats.CandlesLit == 0, achCandles)
	earn(s.Stats.Omens >= 3, achOmens)
	earn(s.Stats.Camps >= campsWanted, achCamp)
	earn(s.Stats.Paid, achToll)
	earn(relics >= 3, achHeirs)
	earn(s.Won && s.Stats.Leaves, achNoHurry)
	o := &games.Outcome{Summary: s.summary(), Earned: map[string][]string{}}
	for _, p := range s.Players {
		score := int64(s.Score)
		o.Results = append(o.Results, games.Result{UserID: p, Won: s.Won, Score: &score})
		mine := slices.Clone(shared)
		if slices.Contains(s.Stats.SureHand, p) {
			mine = append(mine, achSure)
		}
		if slices.Contains(s.Stats.LastEmber, p) {
			mine = append(mine, achEmber)
		}
		o.Earned[p] = mine
	}
	return o
}

// Outcome is how the room's open journey ended; nil when there is none or it isn't over.
func (*Game) Outcome(ctx context.Context, q games.Querier, roomID string) (*games.Outcome, error) {
	m, err := load(ctx, q, roomID, false)
	if errors.Is(err, errNoMatch) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return m.state.Outcome(), nil
}

// Achievements are the game's own.
func (*Game) Achievements() []games.Achievement { return slices.Clone(achievements) }
