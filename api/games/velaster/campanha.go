package velaster

import (
	_ "embed"
	"encoding/json"
	"slices"
)

// The campaign is data: houses, classes, the cast, the places, the items and the chapters,
// with each chapter's goal, clues, the flags that mark progress and a scripted opening.
// The web client ships the same file (lib/games/velaster/campanha.json; a test keeps the
// two equal), so the screens know every name and picture without the server sending them.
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
	Nome          string `json:"nome"`
	Casa          string `json:"casa"`
	Papel         string `json:"papel"`
	Personalidade string `json:"personalidade"`
	Voz           Voz    `json:"voz"`
}

type Item struct {
	Nome  string `json:"nome"`
	Vigor int    `json:"vigor,omitempty"` // using it heals this much
}

type Capitulo struct {
	Titulo   string   `json:"titulo"`
	Resumo   string   `json:"resumo"`
	Objetivo string   `json:"objetivo"`
	Cenarios []string `json:"cenarios"`
	NPCs     []string `json:"npcs"`
	Pistas   []string `json:"pistas"`
	Flags    []string `json:"flags"`
	Fim      string   `json:"fim"` // the flag that closes the chapter
	Abertura []Batida `json:"abertura"`
}

type Campanha struct {
	Titulo          string          `json:"titulo"`
	Premissa        string          `json:"premissa"`
	Casas           map[string]Casa `json:"casas"`
	Atributos       []Atributo      `json:"atributos"`
	Classes         []Classe        `json:"classes"`
	RetratosJogador []string        `json:"retratos_jogador"`
	NPCs            map[string]NPC  `json:"npcs"`
	Estados         []string        `json:"estados"`
	Climas          []string        `json:"climas"`
	Efeitos         []string        `json:"efeitos"`
	Noite           []string        `json:"noite"` // places that also have a night picture (<id>_noite)
	Itens           map[string]Item `json:"itens"`
	Capitulos       []Capitulo      `json:"capitulos"`
	Epilogo         []Batida        `json:"epilogo"`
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
