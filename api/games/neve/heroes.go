package neve

import (
	"slices"
	"strings"
)

// Skill is a class's own ability, once a fight.
type Skill struct {
	Name string `json:"name"`
	Text string `json:"text"`
	// Side is who it is aimed at: "inimigo", "aliado" or "" for nobody.
	Side string `json:"side"`
}

// ClassDef is what a hero is good at.
type ClassDef struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Text    string    `json:"text"`
	Skill   Skill     `json:"skill"`
	Passive [2]string `json:"passive"` // name, text
	Types   []string  `json:"types"`   // the weapons that come naturally
	Front   bool      `json:"front"`   // which row they stand in when nobody says otherwise
}

// PeopleDef is where a hero is from.
type PeopleDef struct {
	ID    string    `json:"id"`
	Name  string    `json:"name"`
	From  string    `json:"from"`
	Text  string    `json:"text"`
	Trait [2]string `json:"trait"` // name, text
}

// HeroDef is one of the ten who may go.
type HeroDef struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Craft   string   `json:"craft"` // "a Feiticeira"
	Class   string   `json:"class"`
	People  string   `json:"people"`
	Age     int      `json:"age"`
	About   string   `json:"about"`
	Line    string   `json:"line"`
	Attr    [6]int   `json:"attr"`
	Life    int      `json:"life"`
	Brasa   int      `json:"brasa"`
	Hearth  int      `json:"hearth"`
	Keys    [2]Attr  `json:"keys"`
	Weapon  string   `json:"weapon"`
	Shield  string   `json:"shield,omitempty"`
	Outfit  string   `json:"outfit"`
	Pack    []string `json:"pack"`
	Endings endings  `json:"-"`
}

// endings is how it goes on for a hero, by what the company chose; and when the ice got home first.
type endings struct{ Kill, Ring, Name, Lost string }

const (
	ClassKnight = "cavaleiro"
	ClassHunter = "cacador"
	ClassBard   = "bardo"
	ClassMage   = "mago"
	ClassHealer = "curandeiro"
	ClassTank   = "tanque"

	Valeiros  = "valeiros"
	Galhados  = "galhados"
	Brumeiros = "brumeiros"
	Pedreiros = "pedreiros"
	Penados   = "penados"
)

var classList = []*ClassDef{
	{ID: ClassKnight, Name: "Cavaleiro", Text: "Dano de perto.", Front: true,
		Skill:   Skill{"Investida", "O ataque básico da arma, com +15% nos slots, um quarto a mais de dano e sem ligar para a defesa do alvo.", "inimigo"},
		Passive: [2]string{"Linha de frente", "+1 de Armadura na fileira da frente."},
		Types:   []string{TypeSword, TypeSpear, TypeAxe}},
	{ID: ClassHunter, Name: "Caçador", Text: "Dano de longe.",
		Skill:   Skill{"Tocaia", "O ataque básico da arma; cada slot que falhar rola de novo uma vez.", "inimigo"},
		Passive: [2]string{"Olho vivo", "Emboscadas têm +15%, e num evento os inimigos nunca agem primeiro."},
		Types:   []string{TypeBow, TypeCross, TypeSling, TypeDaggers}},
	{ID: ClassBard, Name: "Bardo", Text: "Fortalece o grupo.",
		Skill:   Skill{"Refrão", "Todos os aliados ficam Inspirados e ganham 1 Faísca. Sempre dá certo, e não gasta o turno.", ""},
		Passive: [2]string{"Ressoar", "Quando um aliado faz um Perfeito com a arma, o bardo ganha 1 Faísca. Quando o bardo faz, todos os aliados ganham 1."},
		Types:   []string{TypeLute, TypeBell, TypeSword}},
	{ID: ClassMage, Name: "Mago", Text: "Dano em área.",
		Skill:   Skill{"Sem Pressa", "A próxima habilidade de arma é um Perfeito, na certa. Não gasta o turno.", ""},
		Passive: [2]string{"Fôlego", "+1 de Brasa máxima."},
		Types:   []string{TypeStaff, TypeWand, TypeBook}},
	{ID: ClassHealer, Name: "Curandeiro", Text: "Cura e limpa.",
		Skill:   Skill{"Consolo", "Cura todos os aliados em 4 + o nível e tira 1 estado ruim de cada um. Sempre dá certo.", ""},
		Passive: [2]string{"Mãos quentes", "As curas que faz valem 15% mais."},
		Types:   []string{TypeBell, TypePrayer}},
	{ID: ClassTank, Name: "Tanque", Text: "Protege.", Front: true,
		Skill:   Skill{"Interpor", "Até o próximo turno, todo golpe contra um aliado acerta o tanque no lugar, com +2 de Armadura. Ele ganha 2 Faíscas.", ""},
		Passive: [2]string{"Teimosia", "A primeira vez em cada combate que cairia, fica com 1 de vida."},
		Types:   []string{TypeHammer, TypeAxe}},
}

var peopleList = []*PeopleDef{
	{ID: Valeiros, Name: "Valeiros", From: "Campos de Trigal", Text: "Gente do trigo e do forno.", Trait: [2]string{"Fogo de casa", "Começa com 1 Brasa a mais, e leva 1 a mais."}},
	{ID: Galhados, Name: "Galhados", From: "Bosque de Cobre", Text: "Orelhas pontudas e nome de árvore.", Trait: [2]string{"Filhos da mata", "Mata custa 1 passo."}},
	{ID: Brumeiros, Name: "Brumeiros", From: "Charneca das Brumas", Text: "Pele cinza-azulada e olhos grandes, de quem vive na névoa.", Trait: [2]string{"Olhos de bruma", "Vê 1 hexágono mais longe."}},
	{ID: Pedreiros, Name: "Pedreiros", From: "Serra do Sino", Text: "Baixos, largos, com marcas de pedra na pele.", Trait: [2]string{"Bem cuidado", "Arma, escudo e traje duram o dobro com quem é Pedreiro."}},
	{ID: Penados, Name: "Penados", From: "de passagem", Text: "Penas no cabelo e nos braços. Não moram em lugar nenhum.", Trait: [2]string{"Pés leves", "+6 de Presteza."}},
}

var heroList = []*HeroDef{
	{
		ID: "feiticeira", Name: "Jurema", Craft: "a Feiticeira", Class: ClassMage, People: Galhados, Age: 24,
		About: "Aprendeu magia ouvindo árvore velha. Diz que as do alto pararam de falar no outono passado.",
		Line:  "Lá em cima está tudo quieto. Árvore só fica quieta quando tem medo.",
		Attr:  [6]int{42, 56, 82, 62, 54, 64}, Keys: [2]Attr{Arc, Dev}, Weapon: "cajado_nodoso", Outfit: "gibao_acolchoado", Pack: []string{"pao_de_viagem", "giz_de_runas"},
		Endings: endings{
			Kill: "Jurema plantou uma muda no degrau mais alto. Pegou. No primeiro inverno, as outras árvores contaram que ela estava sozinha.",
			Ring: "Jurema ouviu o Sino e, embaixo dele, uma árvore chorando. Não contou para ninguém.",
			Name: "Jurema sobe todo outono. As árvores do alto voltaram a falar, e falam sem parar.",
			Lost: "Jurema levou uma muda no colo, debaixo do manto, até onde o gelo não chegou.",
		},
	},
	{
		ID: "cavaleiro", Name: "Petrúcio", Craft: "o Cavaleiro", Class: ClassKnight, People: Pedreiros, Age: 46,
		About: "Guardou o passo da Serra por vinte anos. Na noite em que o gelo desceu, ele estava de folga.",
		Line:  "Eu devia estar lá. Agora vou estar.",
		Attr:  [6]int{78, 50, 40, 54, 82, 56}, Keys: [2]Attr{For, Vig}, Weapon: "espada_de_feira", Shield: "broquel_de_tabua", Outfit: "gibao_acolchoado", Pack: []string{"pao_de_viagem", "kit_de_reparo"},
		Endings: endings{
			Kill: "Petrúcio voltou ao posto. Todo inverno ele conta quantos dias faltam, e todo inverno faltam mais.",
			Ring: "Petrúcio riscou sessenta traços na parede do Refúgio, para quem vier depois não perder a conta.",
			Name: "Petrúcio cuida da estrada de cima. É o guarda que mais vê gente passar.",
			Lost: "Petrúcio fechou o último portão por fora, para os outros terem tempo.",
		},
	},
	{
		ID: "cacador", Name: "Junco", Craft: "o Caçador", Class: ClassHunter, People: Brumeiros, Age: 29,
		About: "Leva gente pela Charneca desde menino. O irmão mais velho subiu a serra no ano passado.",
		Line:  "Ele sabe andar na bruma. Só deve ter perdido a hora.",
		Attr:  [6]int{50, 80, 46, 52, 56, 76}, Keys: [2]Attr{Des, Pre}, Weapon: "arco_de_teixo", Outfit: "gibao_acolchoado", Pack: []string{"pao_de_viagem", "pergaminho_do_vento_sul"},
		Endings: endings{
			Kill: "Quando o gelo derreteu, o irmão de Junco acordou no meio da estrada e perguntou que horas eram.",
			Ring: "Junco trouxe o irmão nas costas, ainda gelado. Ele acordou na primavera, sem lembrar de um inverno inteiro.",
			Name: "Junco e o irmão guiam quem sobe com fogo. Brigam o caminho todo.",
			Lost: "Junco acendeu a lanterna do cais e ficou esperando duas pessoas em vez de uma.",
		},
	},
	{
		ID: "barda", Name: "Sabiá", Craft: "a Barda", Class: ClassBard, People: Penados, Age: 22,
		About: "Sabe todas as cantigas do vale, menos o fim de uma. Quer descobrir por que ninguém canta o último verso.",
		Line:  "Tem uma música que todo mundo para de cantar no mesmo lugar. Isso não te incomoda?",
		Attr:  [6]int{48, 64, 48, 82, 56, 62}, Keys: [2]Attr{Dev, Des}, Weapon: "alaude", Outfit: "gibao_acolchoado", Pack: []string{"pao_de_viagem", "cha_de_casca"},
		Endings: endings{
			Kill: "Sabiá achou o último verso e não canta. Diz que agora entende por que todo mundo parava.",
			Ring: "Sabiá canta a cantiga inteira, com o verso que faltava. Nas vilas pedem para ela pular essa parte.",
			Name: "O último verso era um nome. Agora até as crianças cantam.",
			Lost: "Sabiá deixou o último verso em branco. Alguém vai precisar dele.",
		},
	},
	{
		ID: "curandeira", Name: "Benedita", Craft: "a Curandeira", Class: ClassHealer, People: Valeiros, Age: 38,
		About: "Parteira e boticária de Trigal. Metade da vila nasceu na mão dela, e ela não admite que ninguém morra de frio.",
		Line:  "Eu trouxe essa gente ao mundo, um por um. Não é o frio que vai levar.",
		Attr:  [6]int{46, 52, 62, 82, 62, 56}, Keys: [2]Attr{Dev, Arc}, Weapon: "sineta_de_capela", Outfit: "roupa_de_estrada", Pack: []string{"pao_de_viagem", "unguento_de_arnica", "sal_bento"},
		Endings: endings{
			Kill: "Benedita examinou a Invernia antes de descer. Nunca disse o que viu, só que chegou tarde.",
			Ring: "Benedita costurou um manto grosso e deixou dobrado na porta da Torre. Está escrito: para quando acordar.",
			Name: "Benedita diz que foi o parto mais comprido da vida dela.",
			Lost: "Benedita levou a vila inteira para o sul contando cabeças. Não faltou nenhuma.",
		},
	},
	{
		ID: "tanque", Name: "Berila", Craft: "a Guardiã", Class: ClassTank, People: Pedreiros, Age: 33,
		About: "Carregava pedra na mina. Quando o teto cedeu, segurou o teto com as costas até todo mundo sair.",
		Line:  "Fica atrás de mim. Não é gentileza, é mais fácil assim.",
		Attr:  [6]int{76, 46, 40, 58, 88, 52}, Keys: [2]Attr{Vig, For}, Weapon: "malho_de_ferrador", Shield: "broquel_de_tabua", Outfit: "gibao_acolchoado", Pack: []string{"pao_de_viagem"},
		Endings: endings{
			Kill: "Berila escorou a Torre antes de sair. Faz isso com todo lugar que gostaria de não ver cair.",
			Ring: "Berila consertou a viga do Sino. Se é para enganar alguém, que seja sem goteira.",
			Name: "Berila fez uma escada na pedra, do Refúgio até o topo. Degrau baixo, para os velhos e as crianças.",
			Lost: "Berila segurou a ponte até o último passar. A ponte ainda está lá.",
		},
	},
	{
		ID: "mago", Name: "Nimbo", Craft: "o Mago", Class: ClassMage, People: Brumeiros, Age: 71,
		About: "Estuda o tempo há cinquenta anos. Este inverno não está em nenhum dos cadernos.",
		Line:  "Eu tenho uma teoria. Não gosto dela.",
		Attr:  [6]int{42, 50, 84, 66, 54, 64}, Keys: [2]Attr{Arc, Dev}, Weapon: "cartilha_de_feiticos", Outfit: "roupa_de_estrada", Pack: []string{"pao_de_viagem", "giz_de_runas", "pergaminho_do_sono"},
		Endings: endings{
			Kill: "Nimbo mede a neve todo dia. A linha do caderno sobe devagar, e ele já não dorme bem.",
			Ring: "Nimbo escreveu a verdade num caderno e escondeu atrás dos outros. Pelo menos agora está escrita.",
			Name: "Nimbo deu à teoria o nome dela. Foi a única que ele acertou, e queria ter acertado antes.",
			Lost: "Nimbo salvou um caderno só, o que ainda tinha páginas em branco.",
		},
	},
	{
		ID: "cavaleira", Name: "Teodora", Craft: "a Lanceira", Class: ClassKnight, People: Valeiros, Age: 27,
		About: "Colhe trigo de dia e treina de noite, com a lança que era o cabo da foice da mãe.",
		Line:  "Minha mãe diz que inverno se espera de pé.",
		Attr:  [6]int{66, 78, 42, 50, 60, 64}, Keys: [2]Attr{Des, For}, Weapon: "lanca_de_colheita", Outfit: "gibao_acolchoado", Pack: []string{"pao_de_viagem"},
		Endings: endings{
			Kill: "Teodora voltou para a colheita. Planta mais cedo agora, porque o frio vem mais cedo.",
			Ring: "Teodora conta aos sobrinhos que estava lá quando o Sino tocou. Quando perguntam o que ele faz, ela muda de assunto.",
			Name: "Teodora amarra uma tocha na lança e puxa a fila. A mãe subiu com ela no segundo ano.",
			Lost: "Teodora ceifou o que dava no escuro, com o gelo já na cerca. Ninguém passou fome.",
		},
	},
	{
		ID: "besteiro", Name: "Jatobá", Craft: "o Besteiro", Class: ClassHunter, People: Galhados, Age: 35,
		About: "Mateiro. Fala pouco, erra menos. Achou o primeiro guerreiro de gelo no quintal de casa.",
		Line:  "Ele ainda estava com a mão na maçaneta. Não gosto de pensar nisso.",
		Attr:  [6]int{56, 80, 46, 46, 62, 70}, Keys: [2]Attr{Des, Vig}, Weapon: "besta_de_mateiro", Outfit: "gibao_acolchoado", Pack: []string{"pao_de_viagem", "lenha_seca"},
		Endings: endings{
			Kill: "O gelo soltou o homem da maçaneta, e ele terminou de abrir a porta. Jatobá já tinha posto a mesa.",
			Ring: "Jatobá deixou a porta sem tranca. Quando o homem da maçaneta acordou, foi só empurrar.",
			Name: "Jatobá corta a lenha da subida. Empilha dobrado, e ninguém precisa pedir.",
			Lost: "Jatobá abriu a porta para o homem da maçaneta antes de ir embora. Pareceu certo.",
		},
	},
	{
		ID: "monge", Name: "Urutau", Craft: "o Monge", Class: ClassHealer, People: Penados, Age: 52,
		About: "Fez voto de não dormir enquanto houver alguém perdido na serra. Boceja muito.",
		Line:  "Se eu cochilar, me cutuquem. Com carinho.",
		Attr:  [6]int{60, 50, 50, 80, 70, 50}, Keys: [2]Attr{Dev, Vig}, Weapon: "bordao_de_peregrino", Outfit: "gibao_acolchoado", Pack: []string{"pao_de_viagem", "sal_bento"},
		Endings: endings{
			Kill: "Urutau tentou dormir e não conseguiu. Falta uma pessoa na conta dele.",
			Ring: "Urutau fica acordado no lugar dela. Sessenta anos passam rápido, ele diz, bocejando.",
			Name: "Urutau dormiu três dias seguidos. Não faltava mais ninguém.",
			Lost: "Urutau foi o último a sair da estrada. Olhou para trás em todas as curvas.",
		},
	},
}

var (
	heroDefs   = map[string]*HeroDef{}
	classDefs  = map[string]*ClassDef{}
	peopleDefs = map[string]*PeopleDef{}
)

func init() {
	for _, c := range classList {
		classDefs[c.ID] = c
	}
	for _, p := range peopleList {
		peopleDefs[p.ID] = p
	}
	for _, d := range heroList {
		d.Life, d.Brasa, d.Hearth = startLife(d.Attr[Vig]), 2, 4
		if d.Class == ClassMage {
			d.Hearth++
			d.Brasa++
		}
		if d.People == Valeiros {
			d.Hearth++
			d.Brasa++
		}
		heroDefs[d.ID] = d
	}
}

// startLife is a hero's life at level 1.
func startLife(vigor int) int { return 10 + (vigor*2+4)/8 }

// xpFor is the experience that reaches each level.
var xpFor = [MaxLevel + 1]int{0, 0, 20, 60, 110, 180, 270, 380, 700}

func (s *State) newHero(d *HeroDef, owner string) *Hero {
	h := &Hero{ID: d.ID, Owner: owner, Level: 1, Life: d.Life, HP: d.Life, Brasa: d.Brasa, Hearth: d.Hearth, Attr: d.Attr, Back: !classDefs[d.Class].Front}
	h.Weapon, h.Outfit = s.thing(d.Weapon), s.thing(d.Outfit)
	if d.Shield != "" {
		h.Shield = s.thing(d.Shield)
	}
	return h
}

func (h *Hero) def() *HeroDef    { return heroDefs[h.ID] }
func (h *Hero) name() string     { return heroDefs[h.ID].Name }
func (h *Hero) class() *ClassDef { return classDefs[h.def().Class] }

// is says a hero is of a class or a people.
func (h *Hero) is(id string) bool { return h.def().Class == id || h.def().People == id }

// natural says a weapon comes easily to a hero.
func (h *Hero) natural(w *Item) bool {
	return w.Type == TypeFists || slices.Contains(h.class().Types, w.Type)
}

// arm is what a hero fights with: their fists, once the weapon broke.
func (h *Hero) arm() *Item {
	if h.Weapon == nil || h.Weapon.broken() {
		return fists
	}
	return h.Weapon.def()
}

// shield is the shield a hero can use now: whole, and with a hand for it.
func (h *Hero) shield() *Item {
	if h.Shield == nil || h.Shield.broken() || h.arm().Hands > 1 {
		return nil
	}
	return h.Shield.def()
}

func (h *Hero) wears(id string) bool {
	return slices.ContainsFunc(h.worn(), func(it *Item) bool { return baseID(it.ID) == id })
}

// worn is what works on the hero besides the weapon: nothing broken, and no shield behind a
// weapon that takes both hands.
func (h *Hero) worn() []*Item {
	var out []*Item
	if h.Outfit != nil && !h.Outfit.broken() {
		out = append(out, h.Outfit.def())
	}
	if it := h.shield(); it != nil {
		out = append(out, it)
	}
	for _, t := range h.Trinkets {
		if t != nil {
			out = append(out, t.def())
		}
	}
	return out
}

func (h *Hero) maxHP() int {
	n := h.Life
	for _, it := range h.worn() {
		n += it.Life
	}
	return n
}

func (h *Hero) maxBrasa() int {
	n := h.Hearth
	for _, it := range h.worn() {
		n += it.Hearth
	}
	return n
}

// attr is an attribute with what the hero wears and the statuses that change it.
func (h *Hero) attr(s *State, a Attr) int {
	n := h.Attr[a]
	for _, it := range h.worn() {
		n += it.Attr[a]
		if it.ID == "relicario_vazio" {
			n += len(s.Marks)
		}
	}
	if a == Pre {
		if h.is(Penados) {
			n += 6
		}
		if hasStatus(h.Status, StSlow) {
			n -= 20
		}
	}
	return max(n, minChance)
}

// shaken is what the statuses add to every slot.
func shaken(st []Status) int {
	n := 0
	if hasStatus(st, StRattled) {
		n -= 10
	}
	if hasStatus(st, StSlow) {
		n -= 10
	}
	n = max(n, -15) // two of them are bad enough
	if hasStatus(st, StInspired) {
		n += 10
	}
	return n
}

// chance is the hero's chance on each slot of a test outside a fight's abilities.
func (h *Hero) chance(s *State, a Attr) int {
	c := h.attr(s, a) + shaken(h.Status)
	if a == Pre && hasStatus(h.Status, StSlow) {
		c += 20 // the slowness already counts in the slots
	}
	return clampChance(c)
}

func (h *Hero) armor() (arm, res int) {
	for _, it := range h.worn() {
		arm += it.Armor
		res += it.Resist
	}
	if h.is(ClassKnight) && !h.Back {
		arm++
	}
	d := guarded(h.Status)
	return arm + d, res + d
}

// perLevel is what a level adds to each of a hero's two best attributes: little, so that by the
// end a roll is still a roll.
const perLevel = 1

// gainXP gives experience and whatever levels it brings.
func (s *State) gainXP(h *Hero, xp int) {
	h.XP += xp
	for h.Level < MaxLevel && h.XP >= xpFor[h.Level+1] {
		h.Level++
		life := 4
		if h.is(ClassTank) {
			life++
		}
		h.Life += life
		// An attribute stops growing at the best chance there is.
		var gains []string
		for _, k := range h.def().Keys {
			if n := min(perLevel, maxChance-h.Attr[k]); n > 0 {
				h.Attr[k] += n
				gains = append(gains, "+"+itoa(n)+" "+attrNames[k])
			}
		}
		h.HP = min(h.HP+h.maxHP()*3/10, h.maxHP())
		s.addBrasa(h, 1)
		s.emit(Event{Type: EvLevel, Hero: h.ID, Amount: h.Level, HP: h.HP})
		if s.Loot != nil {
			gains = append([]string{"+" + itoa(life) + " de vida"}, gains...)
			s.Loot.Notes = append(s.Loot.Notes, h.name()+", nível "+itoa(h.Level)+": "+strings.Join(gains, ", ")+".")
		}
	}
}

// mended is what a healing of n is worth, with what the road and the hero's clothes add or
// take. h may be nil: whoever it turns out to be.
func (s *State) mended(h *Hero, n int) int {
	if n <= 0 || s.Fight != nil && s.Fight.Hush {
		return 0
	}
	pct := 100
	if s.Flags[flagBaker] > 0 {
		pct += 20
	}
	if h != nil && h.wears("habito_de_romeiro") {
		pct += 25
	}
	if s.omen("geada_negra") {
		pct -= 30
	}
	return max((n*pct+50)/100, 1)
}

// heal gives life back to someone standing.
func (s *State) heal(h *Hero, n int, from string) int {
	if h.HP <= 0 {
		return 0
	}
	n = min(s.mended(h, n), h.maxHP()-h.HP)
	if n <= 0 {
		return 0
	}
	h.HP += n
	s.emit(Event{Type: EvHeal, Hero: h.ID, FromHero: from, Amount: n, HP: h.HP})
	return n
}
