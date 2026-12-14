package velaster

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The campaign is data: houses, classes, the cast, the places, the items, and a map of
// chapters rather than a line. Each chapter has a goal, clues, secrets, the flags that mark
// what happened (some end the chapter, each in its own way) and the routes out of it: how
// a chapter ends picks the next one, and where more than one route is open the party votes.
// Threats tick on clocks and fire when full; factions remember the party; the cast has
// fates. The ending is put together from all of that (see State.epilogo).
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
	Nome          string    `json:"nome"`
	Casa          string    `json:"casa"`
	Papel         string    `json:"papel"`         // game master only
	Personalidade string    `json:"personalidade"` // game master only
	Voz           Voz       `json:"voz"`
	Estados       []string  `json:"estados"`            // faces drawn besides the neutral one
	Destinos      []Destino `json:"destinos,omitempty"` // game master only
	// Apresentacao is how the story introduces them the first time they step on stage: the
	// look as drawn, the name and what anyone could know, never a secret. It fits any scene,
	// and reaches the phones only as that beat.
	Apresentacao string `json:"apresentacao"`
}

// titulos are the words before a name that a story may leave out ("Odo" for "Mestre Odo").
var titulos = []string{"professor", "professora", "mestre", "diretora", "conde", "rainha", "capita", "irma", "o"}

// nomeadoEm says the text names this cast member: the whole name, or the name without its
// title, as whole words, so "Odo" is found in "Mestre Odo ergue a lanterna" but not in "todo".
// A name that starts with its article is also the article and the first word, the way the
// story calls him: "o Arauto", but not "do Arauto" or "um arauto".
func (n NPC) nomeadoEm(texto string) bool {
	texto = normalizar(texto)
	nome := strings.Fields(normalizar(n.Nome))
	if len(nome) == 0 {
		return false
	}
	if palavraEm(texto, strings.Join(nome, " ")) {
		return true
	}
	if len(nome) > 2 && nome[0] == "o" && palavraEm(texto, "o "+nome[1]) {
		return true
	}
	return len(nome) > 1 && slices.Contains(titulos, nome[0]) && palavraEm(texto, strings.Join(nome[1:], " "))
}

// mostradoEm says the text introduces this cast member as their Apresentacao does: it names
// them and has at least two words of the look (the part before the name), so the
// introduction would only say it again. The name's own words and words that show nobody
// ("quem", "para"…) don't count.
func (n NPC) mostradoEm(texto string) bool {
	if !n.nomeadoEm(texto) {
		return false
	}
	texto = palavras(texto)
	nome := strings.Fields(palavras(n.Nome))
	olhar, _, _ := strings.Cut(n.Apresentacao, ":")
	comuns := 0
	for _, w := range slices.Compact(slices.Sorted(slices.Values(strings.Fields(palavras(olhar))))) {
		if len(w) >= 4 && !slices.Contains(nome, w) && !slices.Contains(vazias, w) && palavraEm(texto, w) {
			comuns++
		}
	}
	return comuns >= 2
}

// vazias are words of an introduction's look that describe nobody.
var vazias = []string{"algo", "ainda", "atras", "como", "dela", "mais", "nada", "numa", "para", "pela", "quase", "quem", "sobre", "todas", "todos", "tras"}

// palavraEm finds p in texto with no letter or digit right before or after it.
func palavraEm(texto, p string) bool {
	letra := func(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }
	for i := 0; i <= len(texto); {
		j := strings.Index(texto[i:], p)
		if j < 0 {
			return false
		}
		j += i
		antes, _ := utf8.DecodeLastRuneInString(texto[:j])
		depois, _ := utf8.DecodeRuneInString(texto[j+len(p):])
		if !letra(antes) && !letra(depois) {
			return true
		}
		i = j + 1
	}
	return false
}

// Destino is what can become of a cast member ("aliada", "presa", "morta"…). The story sets
// it; the ending tells it. A dead character never speaks again.
type Destino struct {
	ID      string  `json:"id"`
	Desc    string  `json:"desc"`
	Desde   int     `json:"desde,omitempty"` // not before this chapter number (1 = the first)
	Morte   bool    `json:"morte,omitempty"`
	Epilogo *Batida `json:"epilogo,omitempty"`
}

// Motivacao is what drives a player's character; the game master builds scenes on it.
type Motivacao struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
	Desc string `json:"desc"`
	Fim  string `json:"fim"` // the stand-in's last page for it (%s is the character's name)
}

// Faccao is a group that remembers what the party did (reputation −3 … 3).
type Faccao struct {
	ID   string `json:"id"`
	Nome string `json:"nome"`
}

// Relogio is a threat that ticks toward a consequence. When it fills, its flag is set, its
// beats play and, if it names a chapter, the story jumps there.
type Relogio struct {
	ID      string `json:"id"`
	Nome    string `json:"nome"`
	Tamanho int    `json:"tamanho"`
	Desc    string `json:"desc"`             // game master only
	Oculto  bool   `json:"oculto,omitempty"` // players don't see it
	// PorCapitulo is the most the game master may advance it in one chapter (0: no limit).
	// A language model tends to push a threat every round; the story's own consequences
	// (a flag's effects) still move it freely.
	PorCapitulo int     `json:"por_capitulo,omitempty"`
	AoEncher    Disparo `json:"ao_encher"`
}

type Disparo struct {
	Flag     string     `json:"flag"`
	Capitulo string     `json:"capitulo,omitempty"`
	Batidas  []BatidaSe `json:"batidas"`
}

// BatidaSe is a beat that plays only when its conditions Se hold: a threat fires whatever
// else happened, but someone the story took away doesn't speak in it.
type BatidaSe struct {
	Batida
	Se []string `json:"se,omitempty"`
}

// Rumo is a way out of a chapter: to chapter Para, when the conditions Se hold. Titulo and
// Desc are what the party reads when it has to choose.
type Rumo struct {
	Para   string   `json:"para"`
	Se     []string `json:"se,omitempty"`
	Titulo string   `json:"titulo,omitempty"`
	Desc   string   `json:"desc,omitempty"`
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
// Se are the conditions for it to be possible at all; Efeitos are its consequences
// ("destino:lys=aliada", "relogio:guerra+2", "reputacao:povo-1"). The scripted stand-in
// uses Palavras (words in the players' actions) and Sorte (how the dice went) to pick.
type Flag struct {
	ID       string   `json:"id"`
	Desc     string   `json:"desc"`
	Fim      bool     `json:"fim,omitempty"`
	Se       []string `json:"se,omitempty"`
	Efeitos  []string `json:"efeitos,omitempty"`
	Palavras []string `json:"palavras,omitempty"`
	Sorte    string   `json:"sorte,omitempty"` // "boa", "ruim" or ""
	// Fecho is how a Fim flag's chapter closes on screen, before the next one opens: the
	// aftermath, told so it reads right whether or not the game master already showed it.
	Fecho []Batida `json:"fecho,omitempty"`
}

// Variante is a set of beats that plays when its conditions hold.
type Variante struct {
	Se      []string `json:"se"`
	Batidas []Batida `json:"batidas"`
}

// Epilogo is how the Crown's story ends: the first whose conditions hold plays.
type Epilogo struct {
	Titulo    string   `json:"titulo"`
	Se        []string `json:"se"`
	SemExtras bool     `json:"sem_extras,omitempty"` // dark endings skip the grace notes and fates
	Batidas   []Batida `json:"batidas"`
}

// Mundo is how the three kingdoms end up: the first whose conditions hold adds its
// subtitle to the ending's title and its beats after the Crown's.
type Mundo struct {
	Sub     string   `json:"sub"`
	Se      []string `json:"se"`
	Batidas []Batida `json:"batidas"`
}

// Extra is a line added to a (not dark) ending when its conditions hold.
type Extra struct {
	Se     []string `json:"se"`
	Batida Batida   `json:"batida"`
}

type Item struct {
	Nome  string `json:"nome"`
	Vigor int    `json:"vigor,omitempty"` // using it heals this much
}

type Capitulo struct {
	ID        string     `json:"id"`
	Ato       int        `json:"ato"` // chapters of the same act are alternatives
	Final     bool       `json:"final,omitempty"`
	Relogio   string     `json:"relogio,omitempty"` // the threat this chapter pushes (for the stand-in)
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
	Rumos     []Rumo     `json:"rumos,omitempty"`
	Pergunta  string     `json:"pergunta,omitempty"` // asked when the party has to choose a route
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
	Noite           []string         `json:"noite"`    // places that also have a night picture (<id>_noite)
	SoNoite         []string         `json:"so_noite"` // places drawn only at night: no day picture to show
	Itens           map[string]Item  `json:"itens"`
	Motivacoes      []Motivacao      `json:"motivacoes"`
	Lacos           []string         `json:"lacos"` // cast a character may have known before
	Faccoes         []Faccao         `json:"faccoes"`
	Relogios        []Relogio        `json:"relogios"`
	Segredos        []string         `json:"segredos"`
	Capitulos       []Capitulo       `json:"capitulos"` // the first is where every campaign starts
	Epilogos        []Epilogo        `json:"epilogos"`
	Mundos          []Mundo          `json:"mundos"`
	Extras          []Extra          `json:"extras"`
}

func (c *Campanha) capitulo(id string) int {
	return slices.IndexFunc(c.Capitulos, func(k Capitulo) bool { return k.ID == id })
}

func (c *Campanha) relogio(id string) (Relogio, bool) {
	i := slices.IndexFunc(c.Relogios, func(r Relogio) bool { return r.ID == id })
	if i < 0 {
		return Relogio{}, false
	}
	return c.Relogios[i], true
}

func (c *Campanha) faccao(id string) (Faccao, bool) {
	i := slices.IndexFunc(c.Faccoes, func(f Faccao) bool { return f.ID == id })
	if i < 0 {
		return Faccao{}, false
	}
	return c.Faccoes[i], true
}

func (c *Campanha) motivacao(id string) (Motivacao, bool) {
	i := slices.IndexFunc(c.Motivacoes, func(m Motivacao) bool { return m.ID == id })
	if i < 0 {
		return Motivacao{}, false
	}
	return c.Motivacoes[i], true
}

func (n NPC) destino(id string) (Destino, bool) {
	i := slices.IndexFunc(n.Destinos, func(d Destino) bool { return d.ID == id })
	if i < 0 {
		return Destino{}, false
	}
	return n.Destinos[i], true
}

func (c *Campanha) retratoJogador(id string) (RetratoJogador, bool) {
	i := slices.IndexFunc(c.RetratosJogador, func(r RetratoJogador) bool { return r.ID == id })
	if i < 0 {
		return RetratoJogador{}, false
	}
	return c.RetratosJogador[i], true
}

// Publico is the part of the campaign the phones may know: no chapters, secrets, fates or
// endings; only each cast member's name, house, voice and faces, and the threats the
// players can see (by name).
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
	type relogio struct {
		ID      string `json:"id"`
		Nome    string `json:"nome"`
		Tamanho int    `json:"tamanho"`
	}
	type motivacao struct {
		ID   string `json:"id"`
		Nome string `json:"nome"`
		Desc string `json:"desc"`
	}
	var motivacoes []motivacao
	for _, m := range c.Motivacoes {
		motivacoes = append(motivacoes, motivacao{m.ID, m.Nome, m.Desc})
	}
	var relogios []relogio
	for _, r := range c.Relogios {
		if !r.Oculto {
			relogios = append(relogios, relogio{r.ID, r.Nome, r.Tamanho})
		}
	}
	return map[string]any{
		"titulo": c.Titulo, "premissa": c.Premissa, "casas": c.Casas, "atributos": c.Atributos, "classes": c.Classes,
		"retratos_jogador": c.RetratosJogador, "npcs": npcs, "estados": c.Estados, "climas": c.Climas,
		"efeitos": c.Efeitos, "noite": c.Noite, "itens": c.Itens,
		"motivacoes": motivacoes, "lacos": c.Lacos, "faccoes": c.Faccoes, "relogios": relogios,
		"teste": map[string]any{"sucesso": MinSucesso, "parcial": MinParcial, "faixas": Faixas},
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

// lugar is the place a picture shows: "biblioteca_noite" is the library, at night. A place
// whose own id ends in "_noite" (the night sky) is itself.
func (c *Campanha) lugar(id string) string {
	if base, ok := strings.CutSuffix(id, "_noite"); ok && slices.Contains(c.Noite, base) {
		return base
	}
	return id
}

// figura is the picture of a place at an hour ("dia" or "noite"): the night version when
// the place has one, else the only picture there is.
func (c *Campanha) figura(lugar, hora string) string {
	if hora == "noite" && slices.Contains(c.Noite, lugar) {
		return lugar + "_noite"
	}
	return lugar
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
