package velaster

import "slices"

// View is what one phone sees. Nothing here is secret except the other players' actions
// before the round is called (only "already acted" shows), so nobody copies anyone.
type View struct {
	Fase      string        `json:"fase"`
	Rodada    int           `json:"rodada"`
	Capitulo  int           `json:"capitulo"`        // the chapter's number, from 0 (routes differ, so not an index)
	Titulo    string        `json:"titulo"`          // the current chapter's title
	Objetivo  string        `json:"objetivo"`        // and its goal (later chapters stay secret)
	Final     string        `json:"final,omitempty"` // the ending reached, once the campaign is over
	Eu        string        `json:"eu"`              // my alias (j1…), "" for a spectator
	Jogadores []JogadorView `json:"jogadores"`
	Flags     []string      `json:"flags"`
	Palco     Palco         `json:"palco"`
	Batidas   []Batida      `json:"batidas"`
	Resumos   []string      `json:"resumos"`
	Gancho    string        `json:"gancho"`
	Sugestoes []string      `json:"sugestoes"`
	Minha     *Intencao     `json:"minha,omitempty"` // my action this round
	Mestre    MestreView    `json:"mestre"`
	Rumo      *RumoView     `json:"rumo,omitempty"` // the vote on where to go, in fase rumo
	Mundo     MundoView     `json:"mundo"`
}

// RumoView is a crossroads: the roads and who voted for which (votes are open, as at a table).
type RumoView struct {
	Pergunta string            `json:"pergunta"`
	Opcoes   []OpcaoView       `json:"opcoes"`
	Votos    map[string]string `json:"votos"` // alias → option id
}

type OpcaoView struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo"`
	Desc   string `json:"desc"`
}

// MundoView is what the party can see of the world: the threats it knows of, and what each
// faction thinks of it. Hidden threats and the cast's fates stay on the server.
type MundoView struct {
	Relogios  []RelogioView  `json:"relogios"`
	Reputacao map[string]int `json:"reputacao"`
}

type RelogioView struct {
	ID       string `json:"id"`
	Valor    int    `json:"valor"`
	Tamanho  int    `json:"tamanho"`
	Disparou bool   `json:"disparou,omitempty"`
}

type JogadorView struct {
	Alias      string         `json:"alias"`
	UserID     string         `json:"user_id"`
	Ficha      *Ficha         `json:"ficha,omitempty"`
	Agiu       bool           `json:"agiu"`                 // has an action in this round
	Afinidades map[string]int `json:"afinidades,omitempty"` // cast id → what they think of this player
}

type MestreView struct {
	Pensando bool   `json:"pensando"`       // the round waits on the game master
	Reserva  bool   `json:"reserva"`        // the last round was told by the stand-in
	Nome     string `json:"nome"`           // which model, or "" for the stand-in
	Erro     bool   `json:"erro,omitempty"` // the last try failed; it will retry or fall back
}

func ViewFor(s *State, userID string) View {
	v := View{
		Fase: s.Fase, Rodada: s.Rodada, Capitulo: max(0, s.Numero-1), Eu: s.alias(userID), Flags: s.Flags, Final: s.Final,
		Titulo: C.Capitulos[s.Capitulo].Titulo, Objetivo: C.Capitulos[s.Capitulo].Objetivo,
		Palco: s.Palco, Batidas: s.Batidas, Resumos: s.Resumos, Gancho: s.Gancho, Sugestoes: s.Sugestoes,
		Mestre: MestreView{Pensando: s.Fase == FaseMestre, Reserva: s.Reserva, Erro: s.Trabalho != nil && s.Trabalho.Erro != ""},
	}
	if n := narradorAtual(); n != nil {
		v.Mestre.Nome = n.Nome()
	}
	for _, u := range s.Jogadores {
		j := JogadorView{Alias: s.alias(u), UserID: u, Ficha: s.Fichas[u], Agiu: s.Intencoes[u] != nil}
		for npc, por := range s.Afinidade {
			if x := por[j.Alias]; x != 0 {
				if j.Afinidades == nil {
					j.Afinidades = map[string]int{}
				}
				j.Afinidades[npc] = x
			}
		}
		v.Jogadores = append(v.Jogadores, j)
	}
	if in := s.Intencoes[userID]; in != nil {
		c := *in
		v.Minha = &c
	}
	if e := s.Encruzilhada; e != nil && s.Fase == FaseRumo {
		r := &RumoView{Pergunta: e.Pergunta, Votos: map[string]string{}}
		for _, o := range e.Opcoes {
			r.Opcoes = append(r.Opcoes, OpcaoView{o.Para, o.Titulo, o.Desc})
		}
		for u, para := range e.Votos {
			r.Votos[s.alias(u)] = para
		}
		v.Rumo = r
	}
	v.Mundo.Reputacao = map[string]int{}
	for _, f := range C.Faccoes {
		v.Mundo.Reputacao[f.ID] = s.Reputacao[f.ID]
	}
	for _, r := range C.Relogios {
		if !r.Oculto {
			v.Mundo.Relogios = append(v.Mundo.Relogios, RelogioView{r.ID, s.Relogios[r.ID], r.Tamanho, slices.Contains(s.Disparados, r.ID)})
		}
	}
	return v
}
