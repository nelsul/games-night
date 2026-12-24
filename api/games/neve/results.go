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
	achName     = "nome-dela"
	achKill     = "inverno-solto"
	achSixty    = "mais-sessenta-anos"
	achVillages = "vilas-acesas"
	achWhole    = "bem-cuidado"
	achToad     = "digestao-dificil"
	totalMarks  = 8
	campsWanted = 3
)

var achievements = []games.Achievement{
	{ID: achBell, Name: "Até o alto", Description: "Chegar ao fim da jornada, qualquer que seja a escolha."},
	{ID: achEarly, Name: "Antes da neve", Description: "Chegar ao fim antes de o gelo entrar nos Campos de Trigal, na Jornada ou na Invernada."},
	{ID: achHard, Name: "Inverno de verdade", Description: "Chegar ao fim na Invernada."},
	{ID: achMarks, Name: "Quem veio antes", Description: "Visitar os 8 marcos dos Cinco numa jornada."},
	{ID: achCandles, Name: "Velas inteiras", Description: "Chegar ao fim sem gastar nenhuma Vela."},
	{ID: achOmens, Name: "Mau agouro, bom fim", Description: "Vencer os três Presságios de uma jornada."},
	{ID: achSure, Name: "Mão certa", Description: "Fazer um Perfeito de 4 slots sem gastar Brasa."},
	{ID: achEmber, Name: "Última brasa", Description: "Derrubar um guardião num ataque em que o herói gastou a última Brasa."},
	{ID: achCamp, Name: "Roda de fogueira", Description: "Dormir na estrada com os três heróis juntos 3 vezes numa jornada."},
	{ID: achToll, Name: "Troco certo", Description: "Pagar a travessia ao Barqueiro."},
	{ID: achHeirs, Name: "Herança", Description: "Terminar uma jornada com 3 relíquias em uso."},
	{ID: achNoHurry, Name: "Sem pressa", Description: "Parar para olhar a Chuva de Folhas e ainda chegar ao fim."},
	{ID: achKill, Name: "Inverno solto", Description: "Terminar a jornada matando a Invernia."},
	{ID: achSixty, Name: "Mais sessenta anos", Description: "Terminar a jornada tocando o Sino."},
	{ID: achName, Name: "O nome dela", Description: "Terminar a jornada dizendo o nome da Invernia."},
	{ID: achVillages, Name: "Lareiras acesas", Description: "Defender ou libertar 3 vilas numa jornada."},
	{ID: achWhole, Name: "Bem cuidado", Description: "Chegar ao fim sem que nada da comitiva quebre."},
	{ID: achToad, Name: "Digestão difícil", Description: "Tirar a Marreta do Marreta Preta de dentro do Grande Sapo."},
}

// villagesWanted is how many villages the achievement asks for.
const villagesWanted = 3

// score is for the history: there is no ranking.
func (s *State) score() int {
	n := 60*len(s.Marks) + 100*s.Stats.Omens + 80*s.Stats.Villages + 50*s.Candles
	if s.Won {
		n += 1000 + 40*s.daysLeft()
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

// north is whoever of the company is farthest up the valley.
func (s *State) north() *Hero {
	best := s.Heroes[0]
	for _, h := range s.Heroes {
		if h.At.Y > best.At.Y {
			best = h
		}
	}
	return best
}

func (s *State) summary() string {
	if s.V < version {
		return "Esta jornada começou antes de a estrada mudar e não pode continuar."
	}
	if !s.Won {
		return "O gelo chegou a Trigal-de-Baixo com a comitiva " + regionIn[s.north().At.region()] + "."
	}
	marks := fmt.Sprintf("com %d marcos visitados", len(s.Marks))
	switch len(s.Marks) {
	case 0:
		marks = "sem parar em nenhum marco"
	case 1:
		marks = "com 1 marco visitado"
	}
	did := map[string]string{EndKill: "matou a Invernia", EndRing: "tocou o Sino", EndName: "disse o nome da Invernia"}[s.Ending]
	return fmt.Sprintf("A comitiva %s no dia %d, %s.", did, s.Day, marks)
}

// Outcome is how the journey ended; nil before that. Everyone shares it: the company wins
// or loses together, and nobody is ranked.
func (s *State) Outcome() *games.Outcome {
	if s.Phase != PhaseOver || s.V < version {
		return nil
	}
	relics := 0
	for _, h := range s.Heroes {
		for _, t := range []*Thing{h.Weapon, h.Shield, h.Outfit, h.Trinkets[0], h.Trinkets[1]} {
			if t != nil && isRelic(t.Item) {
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
	earn(s.Won && s.front() >= regRows && s.Difficulty != Easy, achEarly)
	earn(s.Won && s.Difficulty == Hard, achHard)
	earn(len(s.Marks) >= totalMarks, achMarks)
	earn(s.Won && s.Stats.CandlesLit == 0, achCandles)
	earn(s.Stats.Omens >= 3, achOmens)
	earn(s.Stats.Camps >= campsWanted, achCamp)
	earn(s.Stats.Paid, achToll)
	earn(relics >= 3, achHeirs)
	earn(s.Won && s.Stats.Leaves, achNoHurry)
	earn(s.Ending == EndName, achName)
	earn(s.Ending == EndKill, achKill)
	earn(s.Ending == EndRing, achSixty)
	earn(s.Stats.Villages >= villagesWanted, achVillages)
	earn(s.Won && s.Stats.Broken == 0, achWhole)
	earn(s.Stats.Toad, achToad)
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
