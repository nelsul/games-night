package fofoca

import (
	"fmt"

	"github.com/nelsul/games-night/api/games"
)

// TeamNames are the groups as people see them (groups in web/src/lib/games/fofoca/types.ts).
var TeamNames = [2]string{"Turma do 301", "Turma do 302"}

// Achievement ids. Each one is stored for every player who earns it: never rename or reuse.
const (
	achFonteConfiavel = "fonte-confiavel"
	achFofocaCerteira = "fofoca-certeira"
	achChaveDeOuro    = "chave-de-ouro"
	achOlhoDeLince    = "olho-de-lince"
	achLavada         = "lavada-no-predio"
	achIntrometido    = "vizinho-intrometido"
	achGolContra      = "gol-contra"
	achChamouSindico  = "chamou-o-sindico"
)

// The numbers in the achievements' rules.
const (
	certeiraNumber   = 3 // a clue of at least 3, every one of them found
	linceWindows     = 4 // own neighbors found by one vizinho, with no wrong window
	lavadaLeft       = 5 // the losing group's neighbors still hidden at the end
	intrometidoOpens = 3 // the other group's windows opened by one vizinho
)

// achievements is Fofoca's own achievements, in the order they are shown.
var achievements = []games.Achievement{
	{ID: achFonteConfiavel, Name: "Fonte confiável", Description: "Seja a Fonte de uma turma que vence achando todos os seus vizinhos."},
	{ID: achFofocaCerteira, Name: "Fofoca certeira", Description: "Como Fonte, solte uma fofoca de 3 ou mais e veja sua turma achar todos esses vizinhos."},
	{ID: achChaveDeOuro, Name: "Chave de ouro", Description: "Abra a janela do último vizinho da sua turma e garanta a vitória."},
	{ID: achOlhoDeLince, Name: "Olho de lince", Description: "Abra 4 ou mais janelas numa partida, todas de vizinhos da sua turma."},
	{ID: achLavada, Name: "Lavada no prédio", Description: "Vença achando todos os seus vizinhos com 5 ou mais da outra turma ainda escondidos."},
	{ID: achIntrometido, Name: "Vizinho intrometido", Description: "Abra 3 janelas de vizinhos da outra turma na mesma partida."},
	{ID: achGolContra, Name: "Gol contra", Description: "Abra a janela do último vizinho da outra turma e entregue a vitória a ela."},
	{ID: achChamouSindico, Name: "Chamou o síndico", Description: "Abra a janela do síndico e faça sua turma perder na hora."},
}

// OutcomeOf is how a finished match ended: the winning group shares first place, the
// other is second. Nil while the match is still going. It only uses what everyone sees
// once it's over (ViewFor then shows the whole building).
func OutcomeOf(s *State) *games.Outcome {
	if s.Phase != PhaseOver || s.Winner < 0 || s.Winner > 1 {
		return nil
	}
	o := &games.Outcome{Ranked: true, Summary: summary(s), Earned: earned(s)}
	for _, p := range s.Players {
		r := games.Result{UserID: p, Place: 2}
		if t := s.TeamOf(p); t >= 0 {
			r.Team = TeamNames[t]
			if t == s.Winner {
				r.Place, r.Won = 1, true
			}
		}
		o.Results = append(o.Results, r)
	}
	return o
}

// closer is the vizinho who opened the window that ended the match, and their group.
// finish logs "win" right after that "open", and Events keeps the newest entries, so it
// is always there.
func closer(s *State) (player string, team int) {
	for i := len(s.Events) - 1; i >= 0; i-- {
		if e := s.Events[i]; e.Type == "open" {
			return e.Player, e.Team
		}
	}
	return "", s.Turn
}

func summary(s *State) string {
	win, lose := TeamNames[s.Winner], TeamNames[1-s.Winner]
	_, team := closer(s)
	switch left := s.Left(1 - s.Winner); {
	case s.Reason == "sindico":
		return fmt.Sprintf("A %s abriu a janela do síndico e a %s venceu", lose, win)
	case team != s.Winner:
		return fmt.Sprintf("A %s abriu a janela do último vizinho da %s e entregou a vitória", lose, win)
	case left == 1:
		return fmt.Sprintf("A %s achou todos os seus vizinhos; faltava 1 para a %s", win, lose)
	default:
		return fmt.Sprintf("A %s achou todos os seus vizinhos; faltavam %d para a %s", win, left, lose)
	}
}

// earned is, by player, the achievements earned in a finished match, in catalog order.
func earned(s *State) map[string][]string {
	got := map[string]map[string]bool{}
	give := func(p, id string) {
		if got[p] == nil {
			got[p] = map[string]bool{}
		}
		got[p][id] = true
	}
	w := s.Winner
	last, lastTeam := closer(s)

	switch {
	case s.Reason == "all" && lastTeam == w:
		give(last, achChaveDeOuro)
	case s.Reason == "all":
		give(last, achGolContra)
	}
	if s.Reason == "all" {
		give(s.Teams[w].Fonte, achFonteConfiavel)
		if s.Left(1-w) >= lavadaLeft {
			for _, p := range s.Teams[w].Players {
				give(p, achLavada)
			}
		}
	}
	for _, c := range s.Clues {
		if c.Number >= certeiraNumber && c.Hits >= c.Number {
			give(s.Teams[c.Team].Fonte, achFofocaCerteira)
		}
	}
	for _, p := range s.Players {
		t := s.TeamOf(p)
		if t < 0 {
			continue
		}
		own, other, wrong := 0, 0, 0
		for _, win := range s.Windows {
			if !win.Open || win.OpenBy != p {
				continue
			}
			switch win.Owner {
			case TeamOwner(t):
				own++
			case TeamOwner(1 - t):
				other++
				wrong++
			case OwnerSindico:
				give(p, achChamouSindico)
				wrong++
			default:
				wrong++
			}
		}
		if own >= linceWindows && wrong == 0 {
			give(p, achOlhoDeLince)
		}
		if other >= intrometidoOpens {
			give(p, achIntrometido)
		}
	}

	out := map[string][]string{}
	for _, p := range s.Players {
		for _, a := range achievements {
			if got[p][a.ID] {
				out[p] = append(out[p], a.ID)
			}
		}
	}
	return out
}
