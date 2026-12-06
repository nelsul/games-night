package velaster

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode/utf8"
)

// How a match goes:
//
//	criacao → every player makes a character; then the chapter's scripted opening plays
//	cena    → each player writes what they do and picks the attribute it tests (or none)
//	mestre  → once everyone has acted (or the host calls the round), the server rolls the
//	          dice and the game master (a language model, through a background job) tells
//	          what happens; then back to cena
//	fim     → the campaign ended, or the host ended it
//
// The server is the referee: it rolls, keeps the sheets and validates everything the
// game master asks for (people, places, items, damage, progress) before it reaches the
// screens.
const (
	FaseCriacao = "criacao"
	FaseCena    = "cena"
	FaseMestre  = "mestre"
	FaseFim     = "fim"

	MinPlayers = 1
	MaxPlayers = 5

	MaxBatidas = 400 // the story kept in the match (older beats drop off; summaries stay)
	MaxResumos = 24
	MaxItens   = 8
	MaxPalco   = 3 // people on stage at once
)

type State struct {
	Fase      string               `json:"fase"`
	Seq       int                  `json:"seq"` // number of the last beat
	Rodada    int                  `json:"rodada"`
	Capitulo  int                  `json:"capitulo"`
	RodadasNo int                  `json:"rodadas_no_capitulo"`
	Jogadores []string             `json:"jogadores"` // user ids in seat order; seat i is alias "j<i+1>"
	Fichas    map[string]*Ficha    `json:"fichas"`
	Intencoes map[string]*Intencao `json:"intencoes"`
	Flags     []string             `json:"flags"`
	// Afinidade is what each character of the cast thinks of each player (−5 … 5).
	Afinidade map[string]map[string]int `json:"afinidade"`
	Palco     Palco                     `json:"palco"`
	Batidas   []Batida                  `json:"batidas"`
	Resumos   []string                  `json:"resumos"`
	Gancho    string                    `json:"gancho"`
	Sugestoes []string                  `json:"sugestoes"`
	Trabalho  *Trabalho                 `json:"trabalho,omitempty"`
	// Reserva says the last round was told by the scripted stand-in (no model, or it failed).
	Reserva bool `json:"reserva"`
	// Final is the title of the ending the campaign reached.
	Final string `json:"final,omitempty"`
}

// Ficha is a player's character sheet.
type Ficha struct {
	Nome     string         `json:"nome"`
	Casa     string         `json:"casa"`
	Classe   string         `json:"classe"`
	Retrato  string         `json:"retrato"`
	Attrs    map[string]int `json:"attrs"`
	Vigor    int            `json:"vigor"`
	VigorMax int            `json:"vigor_max"`
	Itens    []string       `json:"itens"`
}

// Intencao is what a player does this round.
type Intencao struct {
	Texto    string   `json:"texto"`
	Atributo string   `json:"atributo,omitempty"` // "" = no roll
	Passou   bool     `json:"passou,omitempty"`   // sat the round out
	Rolagem  *Rolagem `json:"rolagem,omitempty"`  // made when the round is called
}

// Rolagem is 2d6 plus the attribute: 10 or more is a success, 7 to 9 a success with a
// cost, 6 or less a failure (and the story gets worse).
type Rolagem struct {
	Dados     [2]int `json:"dados"`
	Bonus     int    `json:"bonus"`
	Total     int    `json:"total"`
	Resultado string `json:"resultado"` // sucesso, parcial, falha
}

// Batida is one beat of the story as the screens play it.
type Batida struct {
	Seq      int      `json:"seq,omitempty"`
	Rodada   int      `json:"rodada,omitempty"`
	Tipo     string   `json:"tipo"`           // narracao, fala, rolagem, mudanca, capitulo
	Quem     string   `json:"quem,omitempty"` // a cast id, or a player's alias (j1…)
	Texto    string   `json:"texto"`
	Estado   string   `json:"estado,omitempty"`
	Cenario  string   `json:"cenario,omitempty"`
	Cena     string   `json:"cena,omitempty"` // a full-screen picture (scripted beats only)
	Clima    string   `json:"clima,omitempty"`
	Efeito   string   `json:"efeito,omitempty"`
	Entra    []string `json:"entra,omitempty"`
	Sai      []string `json:"sai,omitempty"`
	Rolagem  *Rolagem `json:"rolagem,omitempty"`
	Atributo string   `json:"atributo,omitempty"`
}

// Palco is what the stage shows after the last beat, so a phone that reconnects starts
// from the right picture.
type Palco struct {
	Cenario   string     `json:"cenario"`
	Cena      string     `json:"cena,omitempty"`
	Clima     string     `json:"clima"`
	Presentes []Presente `json:"presentes"`
}

type Presente struct {
	Quem   string `json:"quem"`
	Estado string `json:"estado,omitempty"`
}

// Trabalho is the game master's turn that the match waits on.
type Trabalho struct {
	Chave      string `json:"chave"`
	Tentativas int    `json:"tentativas"`
	Erro       string `json:"erro,omitempty"`
}

// Action is what a phone sends.
type Action struct {
	Type     string `json:"type"` // personagem, agir, passar, resolver, usar, encerrar
	Nome     string `json:"nome,omitempty"`
	Casa     string `json:"casa,omitempty"`
	Classe   string `json:"classe,omitempty"`
	Retrato  string `json:"retrato,omitempty"`
	Texto    string `json:"texto,omitempty"`
	Atributo string `json:"atributo,omitempty"`
	Item     string `json:"item,omitempty"`
}

type RuleError struct{ Msg string }

func (e *RuleError) Error() string       { return e.Msg }
func (e *RuleError) UserMessage() string { return e.Msg }
func ruleErr(format string, a ...any) error {
	return &RuleError{fmt.Sprintf(format, a...)}
}

// Setup starts a match: everyone makes a character first.
func Setup(players []string) (*State, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, ruleErr("A campanha é para 1 a %d jogadores.", MaxPlayers)
	}
	return &State{
		Fase:      FaseCriacao,
		Jogadores: slices.Clone(players),
		Fichas:    map[string]*Ficha{},
		Intencoes: map[string]*Intencao{},
		Afinidade: map[string]map[string]int{},
		Palco:     Palco{Cenario: "portao_academia", Clima: "calma"},
	}, nil
}

// alias is a player's name in the story the model reads: j1, j2… (never a user id).
func (s *State) alias(userID string) string {
	i := slices.Index(s.Jogadores, userID)
	if i < 0 {
		return ""
	}
	return fmt.Sprintf("j%d", i+1)
}

func (s *State) byAlias(a string) string {
	var i int
	if _, err := fmt.Sscanf(a, "j%d", &i); err != nil || i < 1 || i > len(s.Jogadores) || a != fmt.Sprintf("j%d", i) {
		return ""
	}
	return s.Jogadores[i-1]
}

func cleanText(t string, max int) string {
	t = strings.Join(strings.Fields(strings.ReplaceAll(t, "\u0000", "")), " ")
	if utf8.RuneCountInString(t) > max {
		r := []rune(t)
		t = strings.TrimSpace(string(r[:max-1])) + "…"
	}
	return t
}

// Apply validates one player's action and changes the state. rng rolls the dice.
func Apply(s *State, userID string, a Action, isHost bool, rng *rand.Rand) error {
	if !slices.Contains(s.Jogadores, userID) {
		return ruleErr("Você não está nessa campanha.")
	}
	if a.Type == "encerrar" {
		if !isHost {
			return ruleErr("Só o host pode encerrar a campanha.")
		}
		s.Fase = FaseFim
		s.Trabalho = nil
		s.add(Batida{Tipo: "capitulo", Texto: "A campanha foi encerrada pelo host."})
		return nil
	}
	switch s.Fase {
	case FaseCriacao:
		if a.Type != "personagem" {
			return ruleErr("Primeiro, crie seu personagem.")
		}
		return s.criar(userID, a)
	case FaseCena:
		switch a.Type {
		case "agir":
			return s.agir(userID, a, isHost, rng)
		case "passar":
			s.Intencoes[userID] = &Intencao{Passou: true, Texto: "fica observando"}
			s.talvezResolver(rng)
			return nil
		case "resolver":
			if !isHost {
				return ruleErr("Só o host pode chamar o mestre antes de todos agirem.")
			}
			if !slices.ContainsFunc(s.Jogadores, func(u string) bool { i := s.Intencoes[u]; return i != nil && !i.Passou }) {
				return ruleErr("Ninguém agiu ainda nesta rodada.")
			}
			s.resolver(rng)
			return nil
		case "usar":
			return s.usar(userID, a.Item)
		}
		return ruleErr("Ação inválida.")
	case FaseMestre:
		return ruleErr("Espere o mestre terminar de narrar.")
	}
	return ruleErr("A campanha terminou.")
}

func (s *State) criar(userID string, a Action) error {
	nome := cleanText(a.Nome, 20)
	if utf8.RuneCountInString(nome) < 2 {
		return ruleErr("Dê um nome ao seu personagem.")
	}
	if _, ok := C.Casas[a.Casa]; !ok {
		return ruleErr("Escolha uma casa.")
	}
	k, ok := C.classe(a.Classe)
	if !ok {
		return ruleErr("Escolha uma classe.")
	}
	if r, ok := C.retratoJogador(a.Retrato); !ok || r.Casa != a.Casa {
		return ruleErr("Escolha um visual da sua casa.")
	}
	attrs := map[string]int{}
	for id, v := range k.Attrs {
		attrs[id] = v
	}
	s.Fichas[userID] = &Ficha{Nome: nome, Casa: a.Casa, Classe: k.ID, Retrato: a.Retrato, Attrs: attrs, Vigor: k.Vigor, VigorMax: k.Vigor, Itens: slices.Clone(k.Itens)}
	for _, u := range s.Jogadores {
		if s.Fichas[u] == nil {
			return nil
		}
	}
	s.comecarCapitulo(0)
	return nil
}

func (s *State) agir(userID string, a Action, isHost bool, rng *rand.Rand) error {
	texto := cleanText(a.Texto, 280)
	if utf8.RuneCountInString(texto) < 3 {
		return ruleErr("Escreva o que seu personagem faz.")
	}
	if a.Atributo != "" && !C.atributo(a.Atributo) {
		return ruleErr("Atributo inválido.")
	}
	s.Intencoes[userID] = &Intencao{Texto: texto, Atributo: a.Atributo}
	s.talvezResolver(rng)
	return nil
}

// talvezResolver calls the round once every player has acted or sat out.
func (s *State) talvezResolver(rng *rand.Rand) {
	for _, u := range s.Jogadores {
		if s.Intencoes[u] == nil {
			return
		}
	}
	// Even if everyone sat out, the game master moves the scene on.
	s.resolver(rng)
}

// resolver rolls for every action and hands the round to the game master.
func (s *State) resolver(rng *rand.Rand) {
	for _, u := range s.Jogadores {
		in := s.Intencoes[u]
		if in == nil {
			s.Intencoes[u] = &Intencao{Passou: true, Texto: "fica observando"}
			continue
		}
		if in.Passou || in.Atributo == "" {
			continue
		}
		f := s.Fichas[u]
		r := rolar(rng, f.Attrs[in.Atributo])
		in.Rolagem = &r
		s.add(Batida{Tipo: "rolagem", Quem: s.alias(u), Atributo: in.Atributo, Rolagem: &r,
			Texto: fmt.Sprintf("%s testa %s: %d + %d %+d = %d, %s.", f.Nome, C.atributoNome(in.Atributo), r.Dados[0], r.Dados[1], r.Bonus, r.Total, resultadoNome(r.Resultado))})
	}
	s.Fase = FaseMestre
	s.Trabalho = &Trabalho{Chave: fmt.Sprintf("rodada-%d", s.Rodada)}
}

func rolar(rng *rand.Rand, bonus int) Rolagem {
	r := Rolagem{Dados: [2]int{1 + rng.IntN(6), 1 + rng.IntN(6)}, Bonus: bonus}
	r.Total = r.Dados[0] + r.Dados[1] + bonus
	switch {
	case r.Total >= 10:
		r.Resultado = "sucesso"
	case r.Total >= 7:
		r.Resultado = "parcial"
	default:
		r.Resultado = "falha"
	}
	return r
}

func resultadoNome(r string) string {
	switch r {
	case "sucesso":
		return "sucesso"
	case "parcial":
		return "sucesso com custo"
	}
	return "falha"
}

func (s *State) usar(userID, item string) error {
	f := s.Fichas[userID]
	i := slices.Index(f.Itens, item)
	if i < 0 {
		return ruleErr("Você não tem esse item.")
	}
	it := C.Itens[item]
	if it.Vigor <= 0 {
		return ruleErr("Esse item não se usa assim; descreva na sua ação.")
	}
	if f.Vigor >= f.VigorMax {
		return ruleErr("Seu vigor já está cheio.")
	}
	f.Itens = slices.Delete(f.Itens, i, i+1)
	ganho := min(it.Vigor, f.VigorMax-f.Vigor)
	f.Vigor += ganho
	s.add(Batida{Tipo: "mudanca", Quem: s.alias(userID), Texto: fmt.Sprintf("%s usa %s e recupera %d de vigor.", f.Nome, strings.ToLower(it.Nome), ganho)})
	return nil
}

// add appends a beat, numbers it and moves the stage along with it.
func (s *State) add(b Batida) {
	s.Seq++
	b.Seq = s.Seq
	b.Rodada = s.Rodada
	if b.Cenario != "" {
		s.Palco.Cenario = b.Cenario
		s.Palco.Cena = ""
		if b.Cena == "" {
			s.Palco.Presentes = nil
		}
	}
	if b.Cena != "" {
		s.Palco.Cena = b.Cena
	}
	if b.Clima != "" {
		s.Palco.Clima = b.Clima
	}
	for _, q := range b.Sai {
		s.Palco.Presentes = slices.DeleteFunc(s.Palco.Presentes, func(p Presente) bool { return p.Quem == q })
	}
	for _, q := range b.Entra {
		if !slices.ContainsFunc(s.Palco.Presentes, func(p Presente) bool { return p.Quem == q }) {
			s.Palco.Presentes = append(s.Palco.Presentes, Presente{Quem: q})
		}
	}
	if b.Tipo == "fala" && b.Quem != "" {
		i := slices.IndexFunc(s.Palco.Presentes, func(p Presente) bool { return p.Quem == b.Quem })
		if i < 0 {
			s.Palco.Presentes = append(s.Palco.Presentes, Presente{Quem: b.Quem})
			i = len(s.Palco.Presentes) - 1
		}
		s.Palco.Presentes[i].Estado = b.Estado
		s.Palco.Cena = ""
	}
	if len(s.Palco.Presentes) > MaxPalco {
		s.Palco.Presentes = s.Palco.Presentes[len(s.Palco.Presentes)-MaxPalco:]
	}
	s.Batidas = append(s.Batidas, b)
	if len(s.Batidas) > MaxBatidas {
		s.Batidas = slices.Clone(s.Batidas[len(s.Batidas)-MaxBatidas:])
	}
}

// comecarCapitulo plays a chapter's title and scripted opening, then opens the first round.
func (s *State) comecarCapitulo(n int) {
	s.Capitulo = n
	s.RodadasNo = 0
	k := C.Capitulos[n]
	s.add(Batida{Tipo: "capitulo", Texto: fmt.Sprintf("Capítulo %d: %s", n+1, k.Titulo)})
	// What happened before shapes how the chapter opens.
	for _, v := range k.Preludios {
		if s.temFlag(v.Se) {
			for _, b := range v.Batidas {
				s.add(b)
			}
		}
	}
	abertura := k.Abertura
	for _, v := range k.Aberturas {
		if s.temFlag(v.Se) {
			abertura = v.Batidas
			break
		}
	}
	for _, b := range abertura {
		s.add(b)
	}
	s.Gancho = k.Objetivo
	s.Sugestoes = nil
	s.abrirRodada()
}

func (s *State) abrirRodada() {
	s.Rodada++
	s.Intencoes = map[string]*Intencao{}
	s.Trabalho = nil
	s.Fase = FaseCena
}

func (s *State) temFlag(f string) bool { return slices.Contains(s.Flags, f) }

// fim is the flag that closed the current chapter, or "".
func (s *State) fim() string {
	for _, f := range C.Capitulos[s.Capitulo].Flags {
		if f.Fim && s.temFlag(f.ID) {
			return f.ID
		}
	}
	return ""
}

// todosCaidos says every character is out of vigor.
func (s *State) todosCaidos() bool {
	for _, u := range s.Jogadores {
		if f := s.Fichas[u]; f != nil && f.Vigor > 0 {
			return false
		}
	}
	return len(s.Fichas) > 0
}

// fecharRodada runs after the game master's beats. If the whole party fell, they are
// rescued (or, in the last chapter, it's a defeat). The chapter may end, and the next one
// starts or an ending plays; otherwise a new round opens.
func (s *State) fecharRodada() {
	s.RodadasNo++
	last := s.Capitulo == len(C.Capitulos)-1
	if s.todosCaidos() && s.fim() == "" {
		if last {
			s.Flags = append(s.Flags, "derrota")
		} else {
			s.add(Batida{Tipo: "narracao", Cenario: "enfermaria", Clima: "triste", Entra: []string{"celine"},
				Texto: "Tudo escurece. Quando vocês acordam, estão na enfermaria, enfaixados e doloridos. Alguém os encontrou e trouxe de volta, mas o tempo perdido custou caro."})
			s.add(Batida{Tipo: "fala", Quem: "celine", Estado: "neutro", Texto: "Heroísmo burro tem limite. Descansem. Lá fora, as coisas não esperaram por vocês."})
			for _, u := range s.Jogadores {
				if f := s.Fichas[u]; f != nil {
					f.Vigor = (f.VigorMax + 1) / 2
				}
			}
		}
	}
	if s.fim() == "" {
		s.abrirRodada()
		return
	}
	if !last {
		s.comecarCapitulo(s.Capitulo + 1)
		return
	}
	s.epilogo()
}

// epilogo plays the first ending whose flags are all set, plus the grace notes earned on
// the way, and ends the campaign.
func (s *State) epilogo() {
	e := C.Epilogos[len(C.Epilogos)-1]
	for _, x := range C.Epilogos {
		if !slices.ContainsFunc(x.Se, func(f string) bool { return !s.temFlag(f) }) {
			e = x
			break
		}
	}
	s.Final = e.Titulo
	s.add(Batida{Tipo: "capitulo", Texto: "Final: " + e.Titulo})
	for _, b := range e.Batidas {
		s.add(b)
	}
	if !e.SemExtras {
		for _, x := range C.Extras {
			if s.temFlag(x.Se) {
				s.add(x.Batida)
			}
		}
	}
	s.Fase = FaseFim
	s.Trabalho = nil
}
