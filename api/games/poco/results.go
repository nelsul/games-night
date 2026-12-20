package poco

import (
	"fmt"

	"github.com/nelsul/games-night/api/games"
)

// Achievement ids. The hub stores them for every player who earns one: never rename or
// reuse them.
const (
	achBottom    = "fundo-do-poco"
	achHard      = "poco-sem-fundo"
	achFullTable = "mesa-cheia"
	achBigHit    = "pancada"
	achSteady    = "mao-firme"
	achClose     = "por-um-fio"
	achUntouched = "nem-um-arranhao"
	achColdFoot  = "pe-frio"
	achFullSet   = "armadura-completa"
	achKnight    = "honra-de-cavaleiro"
	achArcher    = "olho-de-aguia"
	achMage      = "mestre-das-centelhas"
)

const (
	bigHit   = 30 // damage in one hit for "Pancada"
	manyBust = 10 // busts in one run for "Pé-frio"
)

// achievements are Fundo do Poço's own, in the order they are shown.
var achievements = []games.Achievement{
	{ID: achBottom, Name: "Fundo do poço", Description: "Chegar ao fundo do poço e vencer o Dragão."},
	{ID: achHard, Name: "Poço sem fundo", Description: "Vencer uma descida no modo difícil."},
	{ID: achFullTable, Name: "Mesa cheia", Description: "Parar com 5 dados ou mais na mesa."},
	{ID: achBigHit, Name: "Pancada", Description: "Tirar 30 de vida ou mais de um inimigo num golpe só."},
	{ID: achSteady, Name: "Mão firme", Description: "Vencer um guardião sem estourar nenhuma vez no combate."},
	{ID: achClose, Name: "Por um fio", Description: "Vencer um combate com 3 de vida ou menos."},
	{ID: achUntouched, Name: "Nem um arranhão", Description: "Vencer um combate sem perder vida."},
	{ID: achColdFoot, Name: "Pé-frio", Description: "Estourar 10 vezes na mesma descida."},
	{ID: achFullSet, Name: "Armadura completa", Description: "Terminar uma descida com elmo, peitoral, luvas e botas."},
	{ID: achKnight, Name: "Honra de cavaleiro", Description: "Vencer o Dragão com o Cavaleiro."},
	{ID: achArcher, Name: "Olho de águia", Description: "Vencer o Dragão com a Arqueira."},
	{ID: achMage, Name: "Mestre das centelhas", Description: "Vencer o Dragão com o Mago."},
}

// Outcome is how a finished run ended; nil before the end. A run has one player and
// nobody to beat, so it isn't ranked: the history keeps whether they reached the bottom
// and their score.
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

// summary is the run in one line for the history.
func (s *State) summary() string {
	mode := ""
	if s.Hard {
		mode = " no modo difícil"
	}
	who := "O herói"
	if h := heroes[s.Hero]; h != nil {
		who = h.The
	}
	if s.Won {
		return fmt.Sprintf("%s chegou ao fundo do poço%s com %d de vida", who, mode, s.HP)
	}
	foe := "um inimigo"
	if s.Enemy != nil {
		foe = foes[s.Enemy.Def].Name
	}
	return fmt.Sprintf("%s caiu no andar %d de %d%s, diante de %s", who, s.Floor, Floors, mode, foe)
}

// earned is the ids of the achievements the run earned.
func (s *State) earned() []string {
	out := []string{}
	add := func(ok bool, id string) {
		if ok {
			out = append(out, id)
		}
	}
	add(s.Won, achBottom)
	add(s.Won && s.Hard, achHard)
	add(s.Stats.MaxDice >= 5, achFullTable)
	add(s.Stats.BestHit >= bigHit, achBigHit)
	add(s.Stats.SteadyHand, achSteady)
	add(s.Stats.CloseCall, achClose)
	add(s.Stats.Untouched, achUntouched)
	add(s.Stats.Busts >= manyBust, achColdFoot)
	add(len(s.Worn) == len(slots), achFullSet)
	add(s.Won && s.Hero == "cavaleiro", achKnight)
	add(s.Won && s.Hero == "arqueira", achArcher)
	add(s.Won && s.Hero == "mago", achMage)
	return out
}

// Glance is the run for a lock screen. Nobody is waited on with a push: the only
// player is the one who put the phone down.
func (s *State) Glance() *games.Glance {
	g := &games.Glance{
		Title:    fmt.Sprintf("Andar %d de %d", max(s.Floor, 1), Floors),
		Progress: float64(s.Stats.Cleared) / Floors,
	}
	if s.Hero != "" {
		g.Shared = []games.Row{{Label: "Vida", Value: fmt.Sprintf("%d de %d", s.HP, s.MaxHP)}}
	}
	switch s.Phase {
	case PhaseHero:
		g.Status = "Escolhendo o herói"
	case PhaseReward:
		g.Status = "Escolhendo o prêmio"
	case PhaseFight:
		def := foes[s.Enemy.Def]
		g.Status = "Diante de " + def.Name
		g.Shared = append(g.Shared, games.Row{Label: def.Name, Value: fmt.Sprintf("%d de %d", s.Enemy.HP, s.Enemy.MaxHP)})
	case PhaseOver:
		g.Status = "Caiu no poço"
		if s.Won {
			g.Status, g.Progress = "Chegou ao fundo", 1
		}
		g.Shared = append(g.Shared, games.Row{Label: "Pontos", Value: fmt.Sprint(s.Score)})
	}
	return g
}
