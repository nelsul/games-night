package velaster

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// The campaign is data: houses, classes, the cast, the places, the items and the chapters,
// with each chapter's goal, clues, secrets, the flags that mark progress (some of which end
// the chapter, each in its own way), its scripted openings, and the endings.
//
// Most of it is for the game master's eyes only. The web client ships just the public part
// (Publico: names, houses, voices, pictures, items), in lib/games/velaster/elenco.json, which
// a test keeps equal to what Publico returns. Chapters, secrets and endings never leave the
// server except as the beats the players reach.
//
//go:embed campanha.json
var campanhaJSON []byte

type Casa struct {
	Nome string `json:"nome"`
	Cor  string `json:"cor"`
	Lema string `json:"lema"`
	Desc string `json:"desc"`
}

type Atributo struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
	Desc string `json:"desc"`
}

type Classe struct {
	ID    string         `json:"id"`
	Nome  string         `json:"nome"`
	Desc  string         `json:"desc"`
	Attrs map[string]int `json:"attrs"`
	Vigor int            `json:"vigor"`
	Itens []string       `json:"itens"`
}

type Voz struct {
	Tom      float64 `json:"tom"`
	Tipo     string  `json:"tipo"`
	Idade    string  `json:"idade,omitempty"`
	Especial string  `json:"especial,omitempty"`
}

type NPC struct {
	Nome          string   `json:"nome"`
	Casa          string   `json:"casa"`
	Papel         string   `json:"papel"`         // game master only
	Personalidade string   `json:"personalidade"` // game master only
	Voz           Voz      `json:"voz"`
	Estados       []string `json:"estados"` // faces drawn besides the neutral one
}

// RetratoJogador is a ready-made look a player can pick: the house uniform, the voice and
// the faces drawn for it. No picture is ever generated while playing.
type RetratoJogador struct {
	ID      string   `json:"id"`
	Casa    string   `json:"casa"`
	Voz     Voz      `json:"voz"`
	Estados []string `json:"estados,omitempty"`
}

// Flag marks something that happened. A chapter ends when any of its Fim flags is set.
type Flag struct {
	ID   string `json:"id"`
	Desc string `json:"desc"`
	Fim  bool   `json:"fim,omitempty"`
}

// Variante is a set of beats that plays when a flag from earlier chapters is set.
type Variante struct {
	Se      string   `json:"se"`
	Batidas []Batida `json:"batidas"`
}

// Epilogo is one ending: the first whose flags are all set plays.
type Epilogo struct {
	Titulo    string   `json:"titulo"`
	Se        []string `json:"se"`
	SemExtras bool     `json:"sem_extras,omitempty"` // dark endings skip the grace notes
	Batidas   []Batida `json:"batidas"`
}

// Extra is a line added to a (good) ending when a flag is set.
type Extra struct {
	Se     string `json:"se"`
	Batida Batida `json:"batida"`
}

type Item struct {
	Nome  string `json:"nome"`
	Vigor int    `json:"vigor,omitempty"` // using it heals this much
}

type Capitulo struct {
	Titulo    string     `json:"titulo"`
	Resumo    string     `json:"resumo"`
	Objetivo  string     `json:"objetivo"`
	Cenarios  []string   `json:"cenarios"`
	NPCs      []string   `json:"npcs"`
	Pistas    []string   `json:"pistas"`
	Segredos  []string   `json:"segredos"`
	Flags     []Flag     `json:"flags"`
	Abertura  []Batida   `json:"abertura"`
	Aberturas []Variante `json:"aberturas,omitempty"` // replace the opening (first match)
	Preludios []Variante `json:"preludios,omitempty"` // play before the opening (every match)
}

func (k Capitulo) flag(id string) (Flag, bool) {
	i := slices.IndexFunc(k.Flags, func(f Flag) bool { return f.ID == id })
	if i < 0 {
		return Flag{}, false
	}
	return k.Flags[i], true
}

type Campanha struct {
	Titulo          string           `json:"titulo"`
	Premissa        string           `json:"premissa"`
	Casas           map[string]Casa  `json:"casas"`
	Atributos       []Atributo       `json:"atributos"`
	Classes         []Classe         `json:"classes"`
	RetratosJogador []RetratoJogador `json:"retratos_jogador"`
	NPCs            map[string]NPC   `json:"npcs"`
	Estados         []string         `json:"estados"`
	Climas          []string         `json:"climas"`
	Efeitos         []string         `json:"efeitos"`
	Noite           []string         `json:"noite"` // places that also have a night picture (<id>_noite)
	Itens           map[string]Item  `json:"itens"`
	Segredos        []string         `json:"segredos"`
	Capitulos       []Capitulo       `json:"capitulos"`
	Epilogos        []Epilogo        `json:"epilogos"`
	Extras          []Extra          `json:"extras"`
}

func (c *Campanha) retratoJogador(id string) (RetratoJogador, bool) {
	i := slices.IndexFunc(c.RetratosJogador, func(r RetratoJogador) bool { return r.ID == id })
	if i < 0 {
		return RetratoJogador{}, false
	}
	return c.RetratosJogador[i], true
}

// Publico is the part of the campaign the phones may know: no chapters, secrets or endings,
// and only each cast member's name, house, voice and faces.
func (c *Campanha) Publico() map[string]any {
	type npc struct {
		Nome    string   `json:"nome"`
		Casa    string   `json:"casa"`
		Voz     Voz      `json:"voz"`
		Estados []string `json:"estados"`
	}
	npcs := map[string]npc{}
	for id, n := range c.NPCs {
		npcs[id] = npc{n.Nome, n.Casa, n.Voz, n.Estados}
	}
	return map[string]any{
		"titulo": c.Titulo, "premissa": c.Premissa, "casas": c.Casas, "atributos": c.Atributos, "classes": c.Classes,
		"retratos_jogador": c.RetratosJogador, "npcs": npcs, "estados": c.Estados, "climas": c.Climas,
		"efeitos": c.Efeitos, "noite": c.Noite, "itens": c.Itens, "capitulos": len(c.Capitulos),
	}
}

// C is the campaign every match plays.
var C = mustCampanha()

func mustCampanha() *Campanha {
	var c Campanha
	if err := json.Unmarshal(campanhaJSON, &c); err != nil {
		panic("velaster: campanha.json: " + err.Error())
	}
	return &c
}

func (c *Campanha) classe(id string) (Classe, bool) {
	i := slices.IndexFunc(c.Classes, func(k Classe) bool { return k.ID == id })
	if i < 0 {
		return Classe{}, false
	}
	return c.Classes[i], true
}

func (c *Campanha) atributo(id string) bool {
	return slices.ContainsFunc(c.Atributos, func(a Atributo) bool { return a.ID == id })
}

func (c *Campanha) atributoNome(id string) string {
	for _, a := range c.Atributos {
		if a.ID == id {
			return a.Nome
		}
	}
	return id
}

// cenarios lists every place any chapter can show, so the client and the model agree on
// the ids (a night version is the same id with "_noite").
func (c *Campanha) cenarios() []string {
	var out []string
	for _, k := range c.Capitulos {
		for _, s := range k.Cenarios {
			if !slices.Contains(out, s) {
				out = append(out, s)
			}
		}
	}
	return out
}
