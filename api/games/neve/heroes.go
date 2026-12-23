package neve

import "slices"

// Skill is a hero's own ability, once a fight.
type Skill struct {
	Name string `json:"name"`
	Text string `json:"text"`
	// Side is who it is aimed at: "inimigo", "aliado", "item" or "" for nobody.
	Side string `json:"side"`
}

// HeroDef is one of the six neighbors.
type HeroDef struct {
	ID      string    `json:"id"`
	Name    string    `json:"name"`
	Craft   string    `json:"craft"` // "o Escudeiro"
	Age     int       `json:"age"`
	About   string    `json:"about"`
	Line    string    `json:"line"`
	Attr    [6]int    `json:"attr"`
	Life    int       `json:"life"`
	Brasa   int       `json:"brasa"`
	Hearth  int       `json:"hearth"`
	Keys    [2]Attr   `json:"keys"`
	Weapon  string    `json:"weapon"`
	Outfit  string    `json:"outfit"`
	Trinket string    `json:"trinket"`
	Pack    []string  `json:"pack"`
	Skill   Skill     `json:"skill"`
	Passive [2]string `json:"passive"` // name, text
	Ending  string    `json:"-"`
	Lost    string    `json:"-"` // and how it ends when the pass closes first
}

const (
	Bento   = "bento"
	Isolda  = "isolda"
	Coruja  = "coruja"
	Anselmo = "anselmo"
	Dalia   = "dalia"
	Quim    = "quim"
)

var heroList = []*HeroDef{
	{
		ID: Bento, Name: "Bento", Craft: "o Escudeiro", Age: 19,
		About: "Neto de criação da Vó Alda. Grande, calado, faz o melhor pão da vila. Leva o broquel que foi dela.",
		Line:  "A vó disse pra eu não deixar ninguém pra trás. Acho que vale pra mim também.",
		Attr:  [6]int{76, 52, 40, 58, 82, 52}, Brasa: 2, Hearth: 4, Keys: [2]Attr{For, Vig},
		Weapon: "espada_de_feira", Outfit: "gibao_acolchoado", Trinket: "broquel_da_alda", Pack: []string{"pao_de_viagem"},
		Skill:   Skill{"Interpor", "Até o próximo turno de Bento, os golpes contra um aliado acertam Bento no lugar, com +2 de Armadura. Ele ganha 2 Faíscas.", "aliado"},
		Passive: [2]string{"Teimoso", "A primeira vez em cada combate que Bento cairia, ele fica com 1 de vida."},
		Ending:  "Bento devolveu o broquel à Vó Alda. Ela mandou ele ficar com ele.",
		Lost:    "Bento desceu a serra com o badalo nas costas e não deixou ninguém para trás. A Vó Alda disse que tinha pedido só isso.",
	},
	{
		ID: Isolda, Name: "Isolda", Craft: "a Andarilha", Age: 52,
		About: "Já andou por toda estrada do vale menos esta, e nunca disse por quê.",
		Line:  "Estrada boa é a que tem volta.",
		Attr:  [6]int{76, 64, 42, 46, 62, 70}, Brasa: 2, Hearth: 4, Keys: [2]Attr{For, Pre},
		Weapon: "alfanje_gasto", Outfit: "roupa_de_estrada", Pack: []string{"pao_de_viagem"},
		Skill:   Skill{"Golpe de Passagem", "O ataque básico da arma, com +15% nos slots e sem ligar para a defesa do alvo.", "inimigo"},
		Passive: [2]string{"Pé na Estrada", "Anda 5 passos por dia em vez de 4."},
		Ending:  "Isolda desceu pela mesma estrada. Foi a primeira vez que voltou por onde tinha ido.",
		Lost:    "Isolda abriu a trilha de volta na neve, na frente de todos. Desta vez ela conta por que nunca tinha vindo.",
	},
	{
		ID: Coruja, Name: "Coruja", Craft: "a Batedora", Age: 16,
		About: "Criada pelos carvoeiros do Bosque. Ninguém sabe o nome dela, e ela diz que gosta de Coruja.",
		Line:  "Eu vi primeiro.",
		Attr:  [6]int{50, 78, 46, 50, 56, 80}, Brasa: 2, Hearth: 4, Keys: [2]Attr{Des, Pre},
		Weapon: "arco_de_teixo", Outfit: "gibao_acolchoado", Pack: []string{"pao_de_viagem", "pergaminho_do_vento_sul"},
		Skill:   Skill{"Tiro de Tocaia", "O ataque básico da arma; cada slot que falhar rola de novo uma vez.", "inimigo"},
		Passive: [2]string{"Olhos de Coruja", "Vê 1 hexágono mais longe. A emboscada dela tem +15%, e num evento os inimigos nunca agem primeiro."},
		Ending:  "Coruja contou a história na Carvoaria e aumentou só um pouco.",
		Lost:    "Coruja riscou o mapa numa parede da Carvoaria, até a última pedra que viu. Deixou espaço em cima.",
	},
	{
		ID: Anselmo, Name: "Anselmo", Craft: "o Aprendiz", Age: 67,
		About: "Moleiro aposentado. Aprendeu a ler aos sessenta e começou na magia aos sessenta e cinco.",
		Line:  "Passei a vida moendo trigo dos outros. Agora é a minha vez de aprender.",
		Attr:  [6]int{44, 50, 82, 64, 56, 64}, Brasa: 3, Hearth: 5, Keys: [2]Attr{Arc, Dev},
		Weapon: "cartilha_de_feiticos", Outfit: "gibao_acolchoado", Pack: []string{"pao_de_viagem", "giz_de_runas"},
		Skill:   Skill{"Sem Pressa", "A próxima habilidade de arma de Anselmo é um Perfeito, sem rolar. Não gasta o turno.", ""},
		Passive: [2]string{"Nunca é Tarde", "Ganha 25% mais experiência."},
		Ending:  "Anselmo anotou tudo na Cartilha. Ainda sobraram páginas.",
		Lost:    "Anselmo passou o inverno anotando o que deu errado. Diz que é a parte mais útil da Cartilha.",
	},
	{
		ID: Dalia, Name: "Dália", Craft: "a Sineira", Age: 34,
		About: "Toca o sino da capela de Trigal-de-Baixo. Ri alto. Acha que deve uma subida à Comitiva.",
		Line:  "Sino que não toca enferruja. Gente também.",
		Attr:  [6]int{46, 54, 62, 80, 60, 58}, Brasa: 2, Hearth: 4, Keys: [2]Attr{Dev, Arc},
		Weapon: "sineta_de_capela", Outfit: "roupa_de_estrada", Pack: []string{"pao_de_viagem", "sal_bento"},
		Skill:   Skill{"Toque de Alento", "Cura todos os aliados em 4 + o nível dela e tira 1 estado ruim de cada um. Não rola.", ""},
		Passive: [2]string{"Ressoar", "Em combate, quando um aliado faz um Perfeito com a arma, Dália ganha 1 Faísca. Quando ela faz, todos os aliados ganham 1."},
		Ending:  "Dália toca o sino da capela todo dia. Diz que o de cima tem o som mais limpo.",
		Lost:    "Dália toca o sino da capela um pouco mais forte agora. É para o de cima ouvir e não esquecer como se faz.",
	},
	{
		ID: Quim, Name: "Quim", Craft: "o Mascate", Age: 41,
		About: "Vende panela, linha e novidade de vila em vila. Conhece todo mundo e deve um favor a metade.",
		Line:  "Não tenho, mas sei quem tem.",
		Attr:  [6]int{66, 74, 46, 54, 60, 60}, Brasa: 2, Hearth: 4, Keys: [2]Attr{Des, For},
		Weapon: "funda_de_pastor", Outfit: "roupa_de_estrada", Pack: []string{"pao_de_viagem", "cha_de_casca", "rojao_de_feira"},
		Skill:   Skill{"Tenho Bem Aqui", "Usa um item do alforje e ainda age neste turno.", "item"},
		Passive: [2]string{"Freguês Antigo", "Nas vilas onde Quim está tudo custa 20% menos, o mercado tem 1 oferta a mais e os itens vendem pela metade do preço."},
		Ending:  "Quim agora vende \"badalo legítimo da Serra\". Ninguém sabe de onde ele tira.",
		Lost:    "Quim voltou de mochila vazia e com uma história que não vende. Conta de graça, para quem pagar o caldo.",
	},
}

var heroDefs = map[string]*HeroDef{}

func init() {
	for _, d := range heroList {
		d.Life = startLife(d.Attr[Vig])
		heroDefs[d.ID] = d
	}
}

// startLife is a hero's life at level 1.
func startLife(vigor int) int { return 10 + (vigor*2+4)/8 }

// xpFor is the experience that reaches each level.
var xpFor = [MaxLevel + 1]int{0, 0, 20, 60, 110, 180, 270, 380, 700}

func newHero(d *HeroDef, owner string) *Hero {
	return &Hero{
		ID: d.ID, Owner: owner, Level: 1, Life: d.Life, HP: d.Life, Brasa: d.Brasa, Hearth: d.Hearth,
		Attr: d.Attr, Weapon: d.Weapon, Outfit: d.Outfit, Trinkets: [2]string{d.Trinket, ""},
	}
}

func (h *Hero) def() *HeroDef { return heroDefs[h.ID] }
func (h *Hero) name() string  { return heroDefs[h.ID].Name }

func (h *Hero) wears(id string) bool {
	return h.Outfit == id || slices.Contains(h.Trinkets[:], id)
}

// worn is what the hero has on besides the weapon.
func (h *Hero) worn() []*Item {
	var out []*Item
	for _, id := range []string{h.Outfit, h.Trinkets[0], h.Trinkets[1]} {
		if it := item(id); it != nil {
			out = append(out, it)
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
	if a == Pre && hasStatus(h.Status, StSlow) {
		n -= 20
	}
	return max(n, minChance)
}

// shaken is what the statuses add to every slot.
func shaken(st []Status) int {
	n := 0
	if hasStatus(st, StInspired) {
		n += 10
	}
	if hasStatus(st, StRattled) {
		n -= 10
	}
	if hasStatus(st, StSlow) {
		n -= 10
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
	d := guarded(h.Status)
	return arm + d, res + d
}

// perLevel is what a level adds to each of a hero's two best attributes.
const perLevel = 2

// gainXP gives experience and whatever levels it brings.
func (s *State) gainXP(h *Hero, xp int) {
	if h.ID == Anselmo {
		xp = xp * 5 / 4
	}
	h.XP += xp
	for h.Level < MaxLevel && h.XP >= xpFor[h.Level+1] {
		h.Level++
		h.Life += 4
		if h.ID == Bento {
			h.Life++
		}
		// An attribute stops growing at the best chance there is.
		var gains []string
		for _, k := range h.def().Keys {
			if n := min(perLevel, maxChance-h.Attr[k]); n > 0 {
				h.Attr[k] += n
				gains = append(gains, "+"+itoa(n)+" em "+attrNames[k])
			}
		}
		h.HP = min(h.HP+h.maxHP()*3/10, h.maxHP())
		s.addBrasa(h, 1)
		s.emit(Event{Type: EvLevel, Hero: h.ID, Amount: h.Level, HP: h.HP})
		if s.Loot != nil {
			life := 4
			if h.ID == Bento {
				life++
			}
			gains = append([]string{"+" + itoa(life) + " de vida"}, gains...)
			s.Loot.Notes = append(s.Loot.Notes, h.name()+" chegou ao nível "+itoa(h.Level)+": "+joinNames(gains)+".")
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
