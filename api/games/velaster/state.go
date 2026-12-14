package velaster

import (
	"cmp"
	"fmt"
	"maps"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// How a match goes:
//
//	criacao → every player makes a character (with a drive and maybe someone they already
//	          knew); then the first chapter's scripted opening plays
//	cena    → each player writes what they do and picks the attribute it tests (or none)
//	mestre  → once everyone has acted (or the host calls the round), the server rolls the
//	          dice and the game master (a language model, through a background job) tells
//	          what happens, moving threats, reputations and fates; then back to cena
//	rumo    → a chapter ended where more than one road is open: the party votes
//	fim     → the ending, put together from everything that happened (or the host ended it)
//
// Between chapters every character grows. A threat whose clock fills fires at once, and
// may drag the story straight to a later chapter. The server is the referee: it rolls,
// keeps the sheets and validates everything the game master asks for before it reaches
// the screens.
const (
	FaseCriacao = "criacao"
	FaseCena    = "cena"
	FaseMestre  = "mestre"
	FaseRumo    = "rumo"
	FaseFim     = "fim"

	MinPlayers = 1
	MaxPlayers = 5

	MaxBatidas = 400 // the story kept in the match (older beats drop off; summaries stay)
	MaxResumos = 24
	MaxItens   = 8
	MaxPalco   = 3 // people on stage at once

	MaxRodadasCapitulo = 12 // then the chapter ends the way the stand-in would pick
	MaxRegistro        = 80
	MaxAtributo        = 3
	MaxVigor           = 16
	MaxReputacao       = 3
)

type State struct {
	Fase      string               `json:"fase"`
	Seq       int                  `json:"seq"` // number of the last beat
	Rodada    int                  `json:"rodada"`
	Capitulo  int                  `json:"capitulo"` // index into C.Capitulos
	Numero    int                  `json:"numero"`   // chapters started so far: the number shown
	RodadasNo int                  `json:"rodadas_no_capitulo"`
	Jogadores []string             `json:"jogadores"` // user ids in seat order; seat i is alias "j<i+1>"
	Fichas    map[string]*Ficha    `json:"fichas"`
	Intencoes map[string]*Intencao `json:"intencoes"`
	Flags     []string             `json:"flags"`
	// Afinidade is what each character of the cast thinks of each player (−5 … 5).
	Afinidade map[string]map[string]int `json:"afinidade"`
	// The world: threat clocks, the ones that already fired, what each faction thinks of
	// the party, and what became of the cast.
	Relogios   map[string]int    `json:"relogios"`
	Disparados []string          `json:"disparados"`
	Reputacao  map[string]int    `json:"reputacao"`
	Destinos   map[string]string `json:"destinos"`
	// Avancos is how far the game master advanced each limited clock this chapter.
	Avancos map[string]int `json:"avancos,omitempty"`
	// Registro is this chapter's actions, for growing the characters and for the stand-in.
	Registro     []Feito       `json:"registro"`
	Encruzilhada *Encruzilhada `json:"encruzilhada,omitempty"`
	Palco        Palco         `json:"palco"`
	Batidas      []Batida      `json:"batidas"`
	Resumos      []string      `json:"resumos"`
	Gancho       string        `json:"gancho"`
	Sugestoes    []string      `json:"sugestoes"`
	Trabalho     *Trabalho     `json:"trabalho,omitempty"`
	// Reserva says the last round was told by the scripted stand-in (no model, or it failed).
	Reserva bool `json:"reserva"`
	// Final is the title of the ending the campaign reached.
	Final string `json:"final,omitempty"`
	// Conhecidos is the cast the party has been introduced to, filled as they first step on
	// stage. Nil until the first introduction (and in matches saved before it existed): then
	// it is read from the story so far (see conhecidos).
	Conhecidos []string `json:"conhecidos"`
}

// Ficha is a player's character sheet.
type Ficha struct {
	Nome      string         `json:"nome"`
	Casa      string         `json:"casa"`
	Classe    string         `json:"classe"`
	Retrato   string         `json:"retrato"`
	Motivacao string         `json:"motivacao"`
	Laco      string         `json:"laco,omitempty"` // a cast member this character already knew
	Attrs     map[string]int `json:"attrs"`
	Vigor     int            `json:"vigor"`
	VigorMax  int            `json:"vigor_max"`
	Itens     []string       `json:"itens"`
}

// Feito is one action of the chapter, as rolled.
type Feito struct {
	Alias     string `json:"alias"`
	Texto     string `json:"texto"`
	Atributo  string `json:"atributo,omitempty"`
	Resultado string `json:"resultado,omitempty"`
}

// Encruzilhada is a vote on where the party goes next. Votos maps user id → chapter id.
type Encruzilhada struct {
	Pergunta string            `json:"pergunta"`
	Opcoes   []Rumo            `json:"opcoes"`
	Votos    map[string]string `json:"votos"`
	Host     string            `json:"host,omitempty"` // the host's vote breaks ties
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
	Hora     string   `json:"hora,omitempty"` // dia or noite: the hour turns with this beat
	Efeito   string   `json:"efeito,omitempty"`
	Entra    []string `json:"entra,omitempty"`
	Sai      []string `json:"sai,omitempty"`
	Rolagem  *Rolagem `json:"rolagem,omitempty"`
	Atributo string   `json:"atributo,omitempty"`
	// Antes is Quem's bar before this beat changed their vigor. A round's beats reach the
	// phones together with the sheets as they ended up, so the bars wait for this beat.
	Antes *Barra `json:"antes,omitempty"`
}

// Barra is a character's vigor bar at one point of the story.
type Barra struct {
	Vigor    int `json:"vigor"`
	VigorMax int `json:"vigor_max"`
}

func (f *Ficha) barra() *Barra { return &Barra{f.Vigor, f.VigorMax} }

// Palco is what the stage shows after the last beat, so a phone that reconnects starts
// from the right picture.
type Palco struct {
	Cenario   string     `json:"cenario"`
	Cena      string     `json:"cena,omitempty"`
	Clima     string     `json:"clima"`
	Hora      string     `json:"hora,omitempty"` // dia or noite (see State.hora)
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
	Type      string `json:"type"` // personagem, agir, passar, resolver, usar, votar, encerrar
	Nome      string `json:"nome,omitempty"`
	Casa      string `json:"casa,omitempty"`
	Classe    string `json:"classe,omitempty"`
	Retrato   string `json:"retrato,omitempty"`
	Motivacao string `json:"motivacao,omitempty"`
	Laco      string `json:"laco,omitempty"`
	Rumo      string `json:"rumo,omitempty"`
	Texto     string `json:"texto,omitempty"`
	Atributo  string `json:"atributo,omitempty"`
	Item      string `json:"item,omitempty"`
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
		Relogios:  map[string]int{},
		Reputacao: map[string]int{},
		Destinos:  map[string]string{},
		Palco:     Palco{Cenario: "portao_academia", Clima: "calma", Hora: "dia"},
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
		s.Encruzilhada = nil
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
	case FaseRumo:
		switch a.Type {
		case "votar":
			return s.votar(userID, a.Rumo, isHost)
		case "resolver":
			if !isHost {
				return ruleErr("Só o host pode decidir antes de todos votarem.")
			}
			if len(s.Encruzilhada.Votos) == 0 {
				return ruleErr("Ninguém votou ainda.")
			}
			s.decidir()
			return nil
		}
		return ruleErr("Escolham para onde o grupo vai.")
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
	if _, ok := C.motivacao(a.Motivacao); !ok {
		return ruleErr("Escolha o que move seu personagem.")
	}
	if a.Laco != "" && !slices.Contains(C.Lacos, a.Laco) {
		return ruleErr("Escolha alguém da lista, ou ninguém.")
	}
	attrs := map[string]int{}
	for id, v := range k.Attrs {
		attrs[id] = v
	}
	s.Fichas[userID] = &Ficha{Nome: nome, Casa: a.Casa, Classe: k.ID, Retrato: a.Retrato, Motivacao: a.Motivacao, Laco: a.Laco,
		Attrs: attrs, Vigor: k.Vigor, VigorMax: k.Vigor, Itens: slices.Clone(k.Itens)}
	if a.Laco != "" { // an old friend starts on your side
		if s.Afinidade[a.Laco] == nil {
			s.Afinidade[a.Laco] = map[string]int{}
		}
		s.Afinidade[a.Laco][s.alias(userID)] = 2
	}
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
		if in.Passou {
			continue
		}
		if in.Atributo == "" {
			s.registrar(Feito{Alias: s.alias(u), Texto: in.Texto})
			continue
		}
		f := s.Fichas[u]
		r := rolar(rng, f.Attrs[in.Atributo])
		in.Rolagem = &r
		s.registrar(Feito{Alias: s.alias(u), Texto: in.Texto, Atributo: in.Atributo, Resultado: r.Resultado})
		s.add(Batida{Tipo: "rolagem", Quem: s.alias(u), Atributo: in.Atributo, Rolagem: &r,
			Texto: textoRolagem(f.Nome, C.atributoNome(in.Atributo), r)})
	}
	s.Fase = FaseMestre
	s.Trabalho = &Trabalho{Chave: fmt.Sprintf("rodada-%d", s.Rodada)}
}

// The lowest totals of a roll's bands: below MinParcial is a failure.
const (
	MinSucesso = 10
	MinParcial = 7
)

// Faixa is a band of totals and what it means in the story. The roll's beat, the game
// master's prompt and the phones (through elenco.json) all read this one table, so what the
// screen promises is what the server rolled.
type Faixa struct {
	ID      string `json:"id"` // sucesso, parcial, falha
	Nome    string `json:"nome"`
	Faixa   string `json:"faixa"`   // the totals, in words
	Sentido string `json:"sentido"` // what it does to the story
}

// Faixas runs from the lowest band to the highest, the way the stage draws them.
var Faixas = []Faixa{
	{"falha", "Falha", fmt.Sprintf("%d ou menos", MinParcial-1), "não dá certo, e a situação piora"},
	{"parcial", "Sucesso com custo", fmt.Sprintf("%d a %d", MinParcial, MinSucesso-1), "dá certo, mas com um custo"},
	{"sucesso", "Sucesso", fmt.Sprintf("%d ou mais", MinSucesso), "dá certo como queria"},
}

func faixa(resultado string) Faixa {
	if i := slices.IndexFunc(Faixas, func(f Faixa) bool { return f.ID == resultado }); i >= 0 {
		return Faixas[i]
	}
	return Faixas[0]
}

func resultado(total int) string {
	switch {
	case total >= MinSucesso:
		return "sucesso"
	case total >= MinParcial:
		return "parcial"
	}
	return "falha"
}

func rolar(rng *rand.Rand, bonus int) Rolagem {
	r := Rolagem{Dados: [2]int{1 + rng.IntN(6), 1 + rng.IntN(6)}, Bonus: bonus}
	r.Total = r.Dados[0] + r.Dados[1] + bonus
	r.Resultado = resultado(r.Total)
	return r
}

// textoRolagem is a roll's beat: who tests what, the dice and the bonus apart, the total,
// and the band it fell in with what that means, so nobody needs the rules page to read it.
// It starts with "<name> testa <attribute>", the part the stage shows while the dice roll.
func textoRolagem(nome, atributo string, r Rolagem) string {
	sinal := "+"
	if r.Bonus < 0 {
		sinal = "−" // a real minus, as the phones print it
	}
	f := faixa(r.Resultado)
	return fmt.Sprintf("%s testa %s: 2d6 (%d + %d) %s %d = %d. %s (%s): %s.",
		nome, atributo, r.Dados[0], r.Dados[1], sinal, max(r.Bonus, -r.Bonus), r.Total, f.Nome, f.Faixa, f.Sentido)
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
	antes := f.barra()
	ganho := min(it.Vigor, f.VigorMax-f.Vigor)
	f.Vigor += ganho
	s.add(Batida{Tipo: "mudanca", Quem: s.alias(userID), Antes: antes, Texto: fmt.Sprintf("%s usa %s e recupera %d de vigor.", f.Nome, strings.ToLower(it.Nome), ganho)})
	return nil
}

// add appends a beat, numbers it and moves the stage along with it.
func (s *State) add(b Batida) {
	if s.apresentar(&b) {
		return
	}
	s.Seq++
	b.Seq = s.Seq
	b.Rodada = s.Rodada
	// The hour picks the picture: a place may have a day and a night one, and the beat the
	// phones replay carries the one that fits. When dawn or dusk comes in the same place, its
	// picture turns as soon as it shows (behind a cutscene, with the next line).
	antes := s.Palco.Cenario
	s.Palco.Hora = cmp.Or(b.Hora, s.hora())
	if b.Cenario == "" && b.Cena == "" && (s.Palco.Cena == "" || b.Tipo == "fala") {
		if f := C.figura(C.lugar(antes), s.Palco.Hora); f != antes {
			b.Cenario = f
		}
	}
	if b.Cenario != "" {
		b.Cenario = C.figura(C.lugar(b.Cenario), s.Palco.Hora)
		s.Palco.Cenario = b.Cenario
		s.Palco.Cena = ""
		// A new place clears the stage; the same place again, by day or by night, keeps its people.
		if b.Cena == "" && C.lugar(b.Cenario) != C.lugar(antes) {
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

// hora is the time of day on stage, "dia" or "noite". A match saved before the stage kept
// the hour reads it from the story first, since back then the master picked pictures by
// name, night ones in the morning too: the latest narration that turned the hour, or the
// hour the latest chapter's opening set (an opening that names none kept the hour before
// it). Only a story that never told it falls back to the picture.
func (s *State) hora() string {
	if s.Palco.Hora != "" {
		return s.Palco.Hora
	}
	for _, b := range slices.Backward(s.Batidas) {
		h := b.Hora
		switch b.Tipo {
		case "narracao":
			h = cmp.Or(h, horaDoTexto(b.Texto))
		case "capitulo":
			if i := slices.IndexFunc(C.Capitulos, func(k Capitulo) bool { return strings.HasSuffix(b.Texto, ": "+k.Titulo) }); i >= 0 {
				for _, a := range C.Capitulos[i].Abertura {
					h = cmp.Or(a.Hora, h)
				}
			}
		}
		if h != "" {
			return h
		}
	}
	if strings.HasSuffix(s.Palco.Cenario, "_noite") || slices.Contains(C.SoNoite, s.Palco.Cenario) {
		return "noite"
	}
	return "dia"
}

// noiteAntes are the places whose id named their only picture, a night one, before the stage
// kept the hour, and names a day one now: the night one became <id>_noite. The places still
// drawn only at night (so_noite: the ball, the night sky) keep the id of their one picture,
// so a saved match shows them as it did.
var noiteAntes = []string{"dormitorio", "corredor", "taverna", "acampamento", "cemiterio", "observatorio"}

// antesDaHora brings up to date a match saved before the stage kept the hour (every match
// since keeps it). Its beats and its stage name those places by id, which then meant their
// night picture and now means the day one: the phones would play a night scene over a sunny
// room until the master's next beat. They get the night picture's own name, so they show
// what they showed before; the hour itself is read from the story (see hora).
func (s *State) antesDaHora() {
	if s.Palco.Hora != "" {
		return
	}
	noite := func(c string) string {
		if slices.Contains(noiteAntes, c) {
			return c + "_noite"
		}
		return c
	}
	for i := range s.Batidas {
		s.Batidas[i].Cenario = noite(s.Batidas[i].Cenario)
	}
	s.Palco.Cenario = noite(s.Palco.Cenario)
}

func (s *State) registrar(f Feito) {
	s.Registro = append(s.Registro, f)
	if len(s.Registro) > MaxRegistro {
		s.Registro = slices.Clone(s.Registro[len(s.Registro)-MaxRegistro:])
	}
}

// conhecidos is the cast the party has met. Before the first introduction is recorded (a
// new match, or one saved before the list existed) it is everyone who already spoke or
// stepped on stage, so a match in play never meets the same person twice.
func (s *State) conhecidos() []string {
	if s.Conhecidos != nil {
		return s.Conhecidos
	}
	out := []string{}
	for _, b := range s.Batidas {
		qs := b.Entra
		if b.Tipo == "fala" {
			qs = append(slices.Clone(qs), b.Quem)
		}
		for _, q := range qs {
			if _, ok := C.NPCs[q]; ok && !slices.Contains(out, q) {
				out = append(out, q)
			}
		}
	}
	return out
}

func (s *State) conhece(id string) bool { return slices.Contains(s.conhecidos(), id) }

func (s *State) conhecer(id string) {
	if !s.conhece(id) {
		s.Conhecidos = append(s.conhecidos(), id)
	}
}

// apresentar makes sure nobody of the cast shows up unannounced. Every beat passes here
// first (the game master's, the stand-in's and the scripted ones), and whoever of the cast
// it brings on stage for the first time gets their introduction: before their first line,
// in the place where the line happens, or right after a narration that brings them in
// without saying who they are. A narration that names them as it brings them in is
// introduction enough, and so is one right before their first line that names them and
// shows their look. It returns true when it already played b itself.
func (s *State) apresentar(b *Batida) bool {
	var novos []string
	for _, q := range b.Entra {
		if _, ok := C.NPCs[q]; ok && q != b.Quem && !slices.Contains(novos, q) && !s.conhece(q) && !s.morto(q) {
			novos = append(novos, q)
		}
	}
	if _, ok := C.NPCs[b.Quem]; ok && b.Tipo == "fala" && !s.conhece(b.Quem) && !s.morto(b.Quem) {
		novos = append(novos, b.Quem) // the one who speaks comes last, right before the line
	}
	if len(novos) == 0 {
		return false
	}
	// The newcomer is drawn as the story brings them in: over a cutscene, which hides whoever
	// is on stage, a narration that brings them in brings back the place too (the same place
	// keeps its people). The master's own introductions come this way.
	if b.Tipo == "narracao" && b.Cenario == "" && b.Cena == "" && s.Palco.Cena != "" {
		b.Cenario = C.lugar(s.Palco.Cenario)
	}
	var intros []Batida
	for _, id := range novos {
		s.conhecer(id) // first, so the introduction itself (which brings them in) passes through
		if !nomeado(id, *b) && !(b.Tipo == "fala" && id == b.Quem && s.acabaDeMostrar(id)) {
			intros = append(intros, Batida{Tipo: "narracao", Texto: C.NPCs[id].Apresentacao, Entra: []string{id}})
		}
	}
	if len(intros) == 0 {
		return false
	}
	// So does an introduction played before a line.
	mostrar := func(x Batida) {
		if x.Cenario == "" && x.Cena == "" && s.Palco.Cena != "" {
			x.Cenario = C.lugar(s.Palco.Cenario)
		}
		s.add(x)
	}
	if b.Tipo == "narracao" {
		b.Entra = slices.DeleteFunc(slices.Clone(b.Entra), func(q string) bool {
			return slices.ContainsFunc(intros, func(x Batida) bool { return x.Entra[0] == q })
		})
		s.add(*b)
		for _, x := range intros {
			mostrar(x)
		}
		return true
	}
	// The newcomer is seen where the line happens: the place, the hour, the mood and who
	// leaves move to the first introduction.
	intros[0].Cenario, intros[0].Hora, intros[0].Clima, intros[0].Sai = b.Cenario, b.Hora, b.Clima, b.Sai
	b.Cenario, b.Hora, b.Clima, b.Sai = "", "", "", nil
	for _, x := range intros {
		mostrar(x)
	}
	return false
}

// nomeado says b, a narration that brings the cast member on stage, also says who they are.
// A name said earlier is no introduction: a memory, hearsay or "o selo do Arauto" shows
// nobody, and whoever an earlier narration did bring on stage is already known.
func nomeado(id string, b Batida) bool {
	return b.Tipo == "narracao" && C.NPCs[id].nomeadoEm(b.Texto)
}

// acabaDeMostrar says a narration just before, in this round and this scene, already
// introduced id, who is about to speak: it names them and shows the look the prompt gave for
// them, only without them in "entra". Models often tell the look in one narration and an
// action in the next, so it looks back over the narrations since the last change of scene
// (a beat with a place or a cutscene ends the search: a look told before it was another
// moment). That narration then brings them in, so their line doesn't come after a second,
// near-identical description. These beats are all from the answer being played, not yet sent.
func (s *State) acabaDeMostrar(id string) bool {
	for i := len(s.Batidas) - 1; i >= 0; i-- {
		x := &s.Batidas[i]
		if x.Tipo != "narracao" || x.Rodada != s.Rodada {
			return false
		}
		if C.NPCs[id].mostradoEm(x.Texto) {
			x.Entra = append(slices.Clone(x.Entra), id)
			// Told while a cutscene is up: the place comes back with them, so they are drawn as
			// they are described (as mostrar does for the canned introduction). Palco.Cenario is
			// already the picture for the hour, and the same place keeps who is there.
			if x.Cenario == "" && x.Cena == "" && s.Palco.Cena != "" {
				x.Cenario, s.Palco.Cena = s.Palco.Cenario, ""
			}
			if !s.presente(id) {
				s.Palco.Presentes = append(s.Palco.Presentes, Presente{Quem: id})
			}
			return true
		}
		if x.Cenario != "" || x.Cena != "" {
			return false
		}
	}
	return false
}

// comecarCapitulo plays a chapter's title and scripted opening, then opens the first round.
func (s *State) comecarCapitulo(n int) {
	s.Capitulo = n
	s.Numero++
	s.RodadasNo = 0
	s.Avancos = nil
	s.Registro = nil
	s.Encruzilhada = nil
	k := C.Capitulos[n]
	s.add(Batida{Tipo: "capitulo", Texto: fmt.Sprintf("Capítulo %d: %s", s.Numero, k.Titulo)})
	// What happened before shapes how the chapter opens.
	for _, v := range k.Preludios {
		if s.conds(v.Se) {
			for _, b := range v.Batidas {
				s.add(b)
			}
		}
	}
	abertura := k.Abertura
	for _, v := range k.Aberturas {
		if s.conds(v.Se) {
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

// conds says whether every condition holds. A condition is a flag ("selo_visto"), a missing
// flag ("!selo_visto"), a clock ("relogio:guerra>=4"), a reputation ("reputacao:brasa>=1")
// or a fate ("destino:lys=aliada"). Unknown forms are false.
func (s *State) conds(cs []string) bool {
	for _, c := range cs {
		if !s.cond(c) {
			return false
		}
	}
	return true
}

func (s *State) cond(c string) bool {
	if rest, ok := strings.CutPrefix(c, "!"); ok {
		return !s.cond(rest)
	}
	kind, expr, ok := strings.Cut(c, ":")
	if !ok {
		return s.temFlag(c)
	}
	switch kind {
	case "destino":
		npc, d, ok := strings.Cut(expr, "=")
		return ok && s.Destinos[npc] == d
	case "relogio", "reputacao":
		id, op, n, ok := comparacao(expr)
		if !ok {
			return false
		}
		v := s.Relogios[id]
		if kind == "reputacao" {
			v = s.Reputacao[id]
		}
		switch op {
		case ">=":
			return v >= n
		case "<=":
			return v <= n
		case ">":
			return v > n
		case "<":
			return v < n
		case "=":
			return v == n
		}
	}
	return false
}

// comparacao splits "guerra>=4" into its parts.
func comparacao(expr string) (id, op string, n int, ok bool) {
	for _, o := range []string{">=", "<=", "=", ">", "<"} {
		if i := strings.Index(expr, o); i > 0 {
			v, err := strconv.Atoi(expr[i+len(o):])
			if err != nil {
				return "", "", 0, false
			}
			return expr[:i], o, v, true
		}
	}
	return "", "", 0, false
}

// marcar sets a flag of the current chapter and plays out its consequences.
func (s *State) marcar(id string) {
	if s.temFlag(id) {
		return
	}
	s.Flags = append(s.Flags, id)
	if f, ok := C.Capitulos[s.Capitulo].flag(id); ok {
		for _, e := range f.Efeitos {
			s.efeito(e)
		}
	}
}

// efeito applies "destino:npc=id", "relogio:id+n" or "reputacao:id-n".
func (s *State) efeito(e string) {
	kind, expr, _ := strings.Cut(e, ":")
	switch kind {
	case "destino":
		if npc, d, ok := strings.Cut(expr, "="); ok {
			s.mudarDestino(npc, d)
		}
	case "relogio", "reputacao":
		i := strings.IndexAny(expr, "+-")
		if i <= 0 {
			return
		}
		n, err := strconv.Atoi(expr[i:])
		if err != nil {
			return
		}
		if kind == "relogio" {
			s.mexerRelogio(expr[:i], n)
		} else {
			s.mexerReputacao(expr[:i], n)
		}
	}
}

// mexerRelogio moves a threat clock and tells the players (unless the threat is hidden).
func (s *State) mexerRelogio(id string, n int) {
	r, ok := C.relogio(id)
	if !ok || n == 0 || slices.Contains(s.Disparados, id) {
		return
	}
	v := max(0, min(r.Tamanho, s.Relogios[id]+n))
	if v == s.Relogios[id] {
		return
	}
	sobe := v > s.Relogios[id]
	s.Relogios[id] = v
	if r.Oculto {
		return
	}
	verbo := "avança"
	if !sobe {
		verbo = "recua"
	}
	s.add(Batida{Tipo: "mudanca", Texto: fmt.Sprintf("%s %s: %d de %d.", r.Nome, verbo, v, r.Tamanho)})
}

func (s *State) mexerReputacao(id string, n int) {
	f, ok := C.faccao(id)
	if !ok || n == 0 {
		return
	}
	v := max(-MaxReputacao, min(MaxReputacao, s.Reputacao[id]+n))
	if v == s.Reputacao[id] {
		return
	}
	txt := "%s passa a confiar mais em vocês."
	if v < s.Reputacao[id] {
		txt = "%s passa a desconfiar de vocês."
	}
	s.Reputacao[id] = v
	s.add(Batida{Tipo: "mudanca", Texto: fmt.Sprintf(txt, f.Nome)})
}

// mudarDestino sets what became of a cast member, if that fate exists, its time has come
// and they are not already dead.
func (s *State) mudarDestino(npc, d string) bool {
	n, ok := C.NPCs[npc]
	if !ok {
		return false
	}
	x, ok := n.destino(d)
	if !ok || (x.Desde > 0 && s.Numero < x.Desde) || s.morto(npc) || s.Destinos[npc] == d {
		return false
	}
	s.Destinos[npc] = d
	return true
}

func (s *State) morto(npc string) bool {
	if d, ok := C.NPCs[npc].destino(s.Destinos[npc]); ok {
		return d.Morte
	}
	return false
}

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
// rescued (or, in the finale, it's a defeat). A chapter that ended tells how, then threats
// whose clocks filled fire. If the chapter ended, the party grows, and the next chapter
// starts, a vote opens or the ending is told; otherwise a new round opens.
func (s *State) fecharRodada() {
	s.RodadasNo++
	k := C.Capitulos[s.Capitulo]
	if s.todosCaidos() && s.fim() == "" {
		if k.Final {
			s.marcar("derrota")
		} else {
			s.add(Batida{Tipo: "narracao", Cenario: "enfermaria", Clima: "triste", Hora: "dia", Entra: []string{"celine"},
				Texto: "Tudo escurece. Quando vocês acordam, estão na enfermaria, enfaixados e doloridos. Alguém os encontrou e trouxe de volta, mas o tempo perdido custou caro."})
			s.add(Batida{Tipo: "fala", Quem: "celine", Estado: "neutro", Texto: "Heroísmo burro tem limite. Descansem. Lá fora, as coisas não esperaram por vocês."})
			for _, u := range s.Jogadores {
				if f := s.Fichas[u]; f != nil {
					antes := f.barra()
					f.Vigor = (f.VigorMax + 1) / 2
					if f.Vigor > antes.Vigor {
						s.add(Batida{Tipo: "mudanca", Quem: s.alias(u), Antes: antes, Texto: fmt.Sprintf("%s recupera %d de vigor.", f.Nome, f.Vigor-antes.Vigor)})
					}
				}
			}
			s.mexerRelogio(cmp.Or(k.Relogio, "despertar"), 1)
		}
	}
	// How the chapter ended plays before anything else, the threats it set off included, so
	// the story never runs backwards and the next chapter never opens on an end nobody saw.
	s.fechar(s.fim())
	salto := s.dispararRelogios()
	if salto < 0 && s.fim() == "" && s.RodadasNo >= MaxRodadasCapitulo {
		if f := s.escolherFim(); f != "" {
			s.add(Batida{Tipo: "narracao", Texto: "O tempo não espera por ninguém. Os acontecimentos se precipitam."})
			s.marcar(f)
			s.fechar(f)
		}
	}
	switch {
	case salto >= 0:
		s.crescer()
		s.comecarCapitulo(salto)
	case s.fim() == "":
		s.abrirRodada()
	case k.Final:
		s.Fase = FaseMestre
		s.Trabalho = &Trabalho{Chave: ChaveEpilogo}
		s.Intencoes = map[string]*Intencao{}
	default:
		s.crescer()
		s.proximoCapitulo()
	}
}

// fechar plays the closing beats of the flag that ended the chapter (none for "", and none in
// the finale, whose end is the ending).
func (s *State) fechar(fim string) {
	k := C.Capitulos[s.Capitulo]
	if f, ok := k.flag(fim); ok && !k.Final {
		for _, b := range f.Fecho {
			s.add(b)
		}
	}
}

// dispararRelogios fires every full clock once: its flag, its beats (those whose conditions
// hold). It returns the chapter a fired threat drags the story to, or −1.
func (s *State) dispararRelogios() int {
	salto := -1
	for _, r := range C.Relogios {
		if s.Relogios[r.ID] < r.Tamanho || slices.Contains(s.Disparados, r.ID) {
			continue
		}
		s.Disparados = append(s.Disparados, r.ID)
		if !s.temFlag(r.AoEncher.Flag) {
			s.Flags = append(s.Flags, r.AoEncher.Flag)
		}
		for _, b := range r.AoEncher.Batidas {
			if s.conds(b.Se) {
				s.add(b.Batida)
			}
		}
		if n := C.capitulo(r.AoEncher.Capitulo); n >= 0 && n != s.Capitulo && !C.Capitulos[s.Capitulo].Final && salto < 0 {
			salto = n
		}
	}
	return salto
}

// crescer is what a chapter teaches: more vigor, a point in the attribute each character
// tested most, and some rest.
func (s *State) crescer() {
	for _, u := range s.Jogadores {
		f := s.Fichas[u]
		if f == nil {
			continue
		}
		antes := f.barra()
		uso := map[string]int{}
		for _, x := range s.Registro {
			if x.Alias == s.alias(u) && x.Atributo != "" {
				uso[x.Atributo]++
			}
		}
		melhor := ""
		for _, a := range C.Atributos {
			if uso[a.ID] > uso[melhor] && f.Attrs[a.ID] < MaxAtributo {
				melhor = a.ID
			}
		}
		var ganhos []string
		if melhor != "" {
			f.Attrs[melhor]++
			ganhos = append(ganhos, fmt.Sprintf("%s %+d", C.atributoNome(melhor), f.Attrs[melhor]))
		}
		if f.VigorMax < MaxVigor {
			f.VigorMax++
			ganhos = append(ganhos, fmt.Sprintf("vigor máximo %d", f.VigorMax))
		}
		f.Vigor = min(f.VigorMax, f.Vigor+(f.VigorMax+1)/2)
		// The rest moves the bar too, so the beat says so: no vigor changes in silence.
		var txt string
		switch cura := f.Vigor - antes.Vigor; {
		case len(ganhos) > 0 && cura > 0:
			txt = fmt.Sprintf("%s cresce com o que viveu: %s. Descansa e recupera %d de vigor.", f.Nome, strings.Join(ganhos, ", "), cura)
		case len(ganhos) > 0:
			txt = fmt.Sprintf("%s cresce com o que viveu: %s.", f.Nome, strings.Join(ganhos, ", "))
		case cura > 0:
			txt = fmt.Sprintf("%s descansa e recupera %d de vigor.", f.Nome, cura)
		default:
			continue
		}
		s.add(Batida{Tipo: "mudanca", Quem: s.alias(u), Antes: antes, Texto: txt})
	}
}

// rumos are the roads open out of the chapter that just ended.
func (s *State) rumos() []Rumo {
	var out []Rumo
	for _, r := range C.Capitulos[s.Capitulo].Rumos {
		if s.conds(r.Se) && C.capitulo(r.Para) >= 0 && !slices.ContainsFunc(out, func(x Rumo) bool { return x.Para == r.Para }) {
			out = append(out, r)
		}
	}
	return out
}

// proximoCapitulo follows the only open road, or asks the party to vote.
func (s *State) proximoCapitulo() {
	rs := s.rumos()
	switch len(rs) {
	case 0: // a gap in the map: straight to the finale
		for i, k := range C.Capitulos {
			if k.Final {
				s.comecarCapitulo(i)
				return
			}
		}
	case 1:
		s.comecarCapitulo(C.capitulo(rs[0].Para))
	default:
		k := C.Capitulos[s.Capitulo]
		s.Encruzilhada = &Encruzilhada{Pergunta: cmp.Or(k.Pergunta, "Para onde vocês vão agora?"), Opcoes: rs, Votos: map[string]string{}}
		s.Fase = FaseRumo
		s.Intencoes = map[string]*Intencao{}
		s.add(Batida{Tipo: "narracao", Clima: "misterio", Texto: s.Encruzilhada.Pergunta})
	}
}

func (s *State) votar(userID, para string, isHost bool) error {
	e := s.Encruzilhada
	if !slices.ContainsFunc(e.Opcoes, func(r Rumo) bool { return r.Para == para }) {
		return ruleErr("Escolha um dos caminhos.")
	}
	e.Votos[userID] = para
	if isHost {
		e.Host = para
	}
	for _, u := range s.Jogadores {
		if e.Votos[u] == "" {
			return nil
		}
	}
	s.decidir()
	return nil
}

// decidir goes where most voted; on a tie, where the host voted, else the first option.
func (s *State) decidir() {
	e := s.Encruzilhada
	conta := map[string]int{}
	for _, v := range e.Votos {
		conta[v]++
	}
	topo := 0
	for _, n := range conta {
		topo = max(topo, n)
	}
	escolha := ""
	if conta[e.Host] == topo {
		escolha = e.Host
	}
	for _, r := range e.Opcoes {
		if escolha == "" && conta[r.Para] == topo {
			escolha = r.Para
		}
	}
	i := slices.IndexFunc(e.Opcoes, func(r Rumo) bool { return r.Para == escolha })
	r, n := utf8.DecodeRuneInString(e.Opcoes[i].Titulo)
	s.add(Batida{Tipo: "narracao", Texto: fmt.Sprintf("O grupo decide: %c%s.", unicode.ToLower(r), e.Opcoes[i].Titulo[n:])})
	s.comecarCapitulo(C.capitulo(escolha))
}

// desfecho is the ending the story earned: what became of the Crown, and of the kingdoms.
func (s *State) desfecho() (Epilogo, Mundo) {
	e := C.Epilogos[len(C.Epilogos)-1]
	for _, x := range C.Epilogos {
		if s.conds(x.Se) {
			e = x
			break
		}
	}
	m := C.Mundos[len(C.Mundos)-1]
	for _, x := range C.Mundos {
		if s.conds(x.Se) {
			m = x
			break
		}
	}
	return e, m
}

// epilogo tells the ending: the Crown, the kingdoms, the grace notes and the fates of the
// cast, then each character's own last page (pessoais: from the game master, or the
// stand-in), and ends the campaign.
func (s *State) epilogo(pessoais []Batida) {
	e, m := s.desfecho()
	s.Final = e.Titulo
	if m.Sub != "" && !e.SemExtras { // a dark ending has no kingdoms left to tell about
		s.Final += " · " + m.Sub
	}
	s.add(Batida{Tipo: "capitulo", Texto: "Final: " + s.Final})
	for _, b := range e.Batidas {
		s.add(b)
	}
	if !e.SemExtras {
		for _, b := range m.Batidas {
			s.add(b)
		}
		for _, x := range C.Extras {
			if s.conds(x.Se) {
				s.add(x.Batida)
			}
		}
		for _, id := range slices.Sorted(maps.Keys(s.Destinos)) {
			if d, ok := C.NPCs[id].destino(s.Destinos[id]); ok && d.Epilogo != nil {
				s.add(*d.Epilogo)
			}
		}
	}
	for _, b := range pessoais {
		s.add(b)
	}
	s.Fase = FaseFim
	s.Trabalho = nil
}
