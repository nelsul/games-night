package neve

import (
	"math/rand/v2"
	"slices"
)

// Choice is one way of answering an event. "Seguir" is always there too: it leaves the
// event on the map.
type Choice struct {
	ID     string
	Label  string
	Text   string // what it asks and gives, besides the test
	Only   string // the class or the people it is for
	Gold   int    // its price
	Item   string // a thing it spends: an item id, "cura" or "consumivel"
	Steps  int    // it takes that many steps; the hero must have them
	Attrs  []Attr // the test uses the best of these
	Slots  int
	Need   int
	Prizes []string // what each number of successes gets, when every one counts
	Best   string   // what a Perfeito gets instead, when it is more than Need does
	Run    func(c *Ctx) string
}

// Ctx is what a choice's result works with.
type Ctx struct {
	*State
	h       *Hero
	p       *Place
	hits    int
	ok      bool
	perfect bool
	rng     *rand.Rand
	keep    bool // the event stays on the map
}

// EventDef is something that happens on the road.
type EventDef struct {
	ID      string
	Name    string
	Text    string
	Choices []Choice
}

func (d *EventDef) choice(id string) *Choice {
	for i := range d.Choices {
		if d.Choices[i].ID == id {
			return &d.Choices[i]
		}
	}
	return nil
}

// fight starts a fight out of an event.
func (c *Ctx) fight(first string, awake bool, foes ...string) string {
	if c.h.is(ClassHunter) && first == "inimigos" {
		first = "" // they saw them coming
	}
	c.startFight(c.h, &Fight{Event: c.p.ID, From: c.h.At, First: first, Awake: awake}, foes, nil, c.rng)
	return ""
}

func (c *Ctx) gold(n int) {
	c.Purse += n
	c.emit(Event{Type: EvGold, Amount: n})
}

func (c *Ctx) loseSteps(n int) { c.h.Steps = max(c.h.Steps-n, 0) }

func (c *Ctx) sparks() { c.everyone(func(h *Hero) { c.addSpark(h) }) }

// shortcuts are the events that carry a hero north, and how many hexes each may.
var shortcuts = map[string]int{"ponte_de_corda": 3, "barco_sem_dono": 3, "fenda_no_gelo": 2}

// north is the northernmost free hex up to n away, inside the region.
func (m *Map) north(from Hex, n int) Hex {
	best := from
	reach := m.length(from)
	for i := range m.Tiles {
		x := hexAt(i)
		p := m.at(x)
		if x.region() != from.region() || reach[i] >= far || dist(x, from) > n || p != nil && p.blocks() {
			continue
		}
		if x.Y > best.Y || x.Y == best.Y && m.tile(x) == Road && m.tile(best) != Road {
			best = x
		}
	}
	return best
}

// north takes the event's shortcut and says how it went. New maps never deal one that leads
// nowhere (Map.check), but creatures move and older maps did: then it only saves some walking.
func (c *Ctx) north(text string) string {
	best := c.Map.north(c.h.At, shortcuts[c.p.Def])
	if best.Y <= c.h.At.Y {
		c.h.Steps += 2
		return "Do outro lado não dava para subir mais. Ainda assim, " + c.h.name() + " poupou caminho: 2 passos a mais hoje."
	}
	c.step(c.h, best, 0)
	c.arrive(c.h, c.rng)
	return text
}

func (c *Ctx) siteOnMap() {
	for i := range c.Map.Places {
		if p := &c.Map.Places[i]; p.Kind == KindSite && p.At.region() == c.h.At.region() {
			c.revealAround(p.At, 1)
		}
	}
}

var regionEvents = [regions][]string{
	{"carroca_atolada", "espantalho_que_acena", "feira_de_outono", "gato_na_arvore", "moinho_parado", "poco_dos_desejos"},
	{"cogumelos_em_roda", "urso_no_caminho", "cabana_do_carvoeiro", "ponte_de_corda", "lenhador_ferido", "chuva_de_folhas"},
	{"vozes_na_bruma", "barco_sem_dono", "lanterna_no_atoleiro", "estalagem_afundada", "pescador_de_enguias", "pedras_empilhadas", "perseguicao"},
	{"cabra_teimosa", "fenda_no_gelo", "monge_que_nao_dorme", "ninho_da_gargula", "vento_que_canta", "avalanche", "resgate", "exercito_de_gelo"},
}

var eventDefs = map[string]*EventDef{}

func init() {
	heals := func(id string) bool {
		return id == "pao_de_viagem" || id == "caldo_quente" || id == "mel_de_urze" || id == "unguento_de_arnica"
	}
	spendable = func(s *State, want string) []string {
		var out []string
		for _, t := range s.Bag {
			id := t.Item
			switch {
			case slices.Contains(out, id):
			case id == want,
				want == "cura" && heals(id),
				want == "consumivel" && items[id].Kind == ItemUse:
				out = append(out, id)
			}
		}
		return out
	}
	list := []*EventDef{
		// Campos de Trigal.
		{ID: "carroca_atolada", Name: "A Carroça Atolada", Text: "Um carroceiro preso na lama até o eixo. O burro desistiu faz tempo.", Choices: []Choice{
			{ID: "empurrar", Label: "Empurrar", Text: "15 de ouro e 1 Pão de Viagem. Se falhar, perde 1 passo.", Attrs: []Attr{For}, Slots: 2, Need: 1, Run: func(c *Ctx) string {
				if !c.ok {
					c.loseSteps(1)
					return "A roda afundou mais um pouco. O burro olhou como quem já sabia."
				}
				c.gold(15)
				c.give("pao_de_viagem")
				return "A carroça saiu com um estalo. O carroceiro deu 15 de ouro e um pão ainda quente."
			}},
		}},
		{ID: "espantalho_que_acena", Name: "O Espantalho que Acena", Text: "Não tem vento nenhum. No braço dele, um saco pendurado.", Choices: []Choice{
			{ID: "pegar", Label: "Pegar o saco", Text: "1 item comum. Se falhar, 2 Espantalhos Tortos agem primeiro.", Attrs: []Attr{Des}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					return c.fight("inimigos", false, "espantalho_torto", "espantalho_torto")
				}
				id := drawItem(c.rng, RarityCommon, gear...)
				c.give(id)
				return "O saco veio. Dentro, " + itemName(id) + ". O espantalho continuou acenando."
			}},
		}},
		{ID: "feira_de_outono", Name: "Feira de Outono", Text: "Barracas à beira da estrada, cheiro de açúcar queimado.", Choices: []Choice{
			{ID: "argolas", Label: "Jogo de argolas", Text: "1 acerto: Pão de Viagem. 2: Chá de Casca. 3: um acessório.", Gold: 5, Attrs: []Attr{Des}, Slots: 3, Prizes: []string{"nada", "1 Pão de Viagem", "1 Chá de Casca", "um acessório"}, Run: func(c *Ctx) string {
				switch c.hits {
				case 0:
					return "Nenhuma argola entrou. O dono da barraca pôs a culpa no vento."
				case 1:
					c.give("pao_de_viagem")
					return "Uma argola. O prêmio era um pão."
				case 2:
					c.give("cha_de_casca")
					return "Duas argolas e um pacote de chá de casca."
				}
				id := drawItem(c.rng, RarityCommon, ItemTrinket)
				c.give(id)
				return "Três argolas! O prêmio da prateleira de cima: " + itemName(id) + "."
			}},
			{ID: "maca", Label: "Maçã caramelada", Text: "Cura 10 e dá 1 Faísca.", Gold: 8, Run: func(c *Ctx) string {
				c.heal(c.h, 10, "")
				c.addSpark(c.h)
				return "Grudou nos dentes. Valeu cada moeda."
			}},
		}},
		{ID: "gato_na_arvore", Name: "O Gato na Árvore", Text: "Uma menina aponta para cima. O gato olha para o outro lado.", Choices: []Choice{
			{ID: "subir", Label: "Subir", Text: "O Guizo de Gato. Se falhar, perde 2 de vida.", Attrs: []Attr{Des, Pre}, Slots: 2, Need: 1, Run: func(c *Ctx) string {
				if !c.ok {
					c.scrape(c.h, 2)
					return "O galho quebrou. O gato desceu sozinho, passou por cima de " + c.h.name() + " e foi embora."
				}
				c.give("guizo_de_gato")
				return "O gato aceitou o colo. A menina tirou o guizo da coleira: \"Ele não gosta mesmo.\""
			}},
			{ID: "esperar", Label: "Esperar ele descer", Text: "O Guizo de Gato, sem teste.", Only: ClassHunter, Run: func(c *Ctx) string {
				c.give("guizo_de_gato")
				return c.h.name() + " sentou e olhou para o outro lado também. O gato desceu para ver o que era."
			}},
		}},
		{ID: "moinho_parado", Name: "O Moinho Parado", Text: "As pás travaram. O trigo espera em sacos na porta.", Choices: []Choice{
			{ID: "destravar", Label: "Destravar", Text: "20 de ouro.", Attrs: []Attr{For}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					return "As pás rangeram e não saíram do lugar."
				}
				c.gold(20)
				return "As pás voltaram a girar. O moleiro contou 20 de ouro na mão de " + c.h.name() + "."
			}},
			{ID: "consertar", Label: "Consertar", Text: "20 de ouro e 1 Giz de Runas, sem teste.", Only: Pedreiros, Run: func(c *Ctx) string {
				c.gold(20)
				c.give("giz_de_runas")
				return c.h.name() + " não disse nada. Tirou uma pedra do meio da engrenagem, olhou bem para ela e guardou no bolso."
			}},
		}},
		{ID: "poco_dos_desejos", Name: "O Poço dos Desejos", Text: "Moedas brilhando no fundo. Alguém já desejou muito aqui.", Choices: []Choice{
			{ID: "moeda", Label: "Jogar uma moeda", Text: "1 Brasa. Com Perfeito, 1 para cada herói.", Gold: 5, Attrs: []Attr{Dev}, Slots: 2, Need: 1, Best: "1 Brasa para cada herói", Run: func(c *Ctx) string {
				if !c.ok {
					return "Plim. Só plim."
				}
				if c.perfect {
					c.everyone(func(h *Hero) { c.addBrasa(h, 1) })
					return "A água ficou quieta e morna. Cada um de vocês ganhou 1 Brasa."
				}
				c.addBrasa(c.h, 1)
				return "A água ficou morna por um instante, e isso valeu 1 Brasa."
			}},
			{ID: "pescar", Label: "Pescar as moedas", Text: "12 de ouro. Se falhar, perde 1 passo.", Attrs: []Attr{Des}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					c.loseSteps(1)
					return "A manga molhou até o ombro. As moedas ficaram."
				}
				c.gold(12)
				return "12 de ouro e um pouco de culpa."
			}},
		}},

		// Bosque de Cobre.
		{ID: "cogumelos_em_roda", Name: "Cogumelos em Roda", Text: "Uma roda perfeita de cogumelos claros, no meio do nada.", Choices: []Choice{
			{ID: "comer", Label: "Comer um", Text: "Cura 12. Se falhar, Envenenado 2.", Attrs: []Attr{Vig}, Slots: 2, Need: 1, Run: func(c *Ctx) string {
				if !c.ok {
					c.afflict(c.h, StPoison, 2)
					return "Tinha gosto de moeda. Não era um bom sinal."
				}
				c.heal(c.h, 12, "")
				return "Tinha gosto de pão com manteiga. Ninguém entendeu, todos aprovaram."
			}},
			{ID: "colher", Label: "Colher com cuidado", Text: "1 Unguento de Arnica.", Run: func(c *Ctx) string {
				c.give("unguento_de_arnica")
				return "Bem amassados, viram remédio."
			}},
		}},
		{ID: "urso_no_caminho", Name: "O Urso no Caminho", Text: "Dormindo atravessado na estrada, roncando baixo.", Choices: []Choice{
			{ID: "contornar", Label: "Contornar", Text: "Gasta 2 passos.", Steps: 2, Run: func(c *Ctx) string {
				return "A volta foi longa e silenciosa. O urso nem soube."
			}},
			{ID: "ponta_dos_pes", Label: "Na ponta dos pés", Text: "Se falhar, o Urso Sonolento acorda de mau humor.", Attrs: []Attr{Pre}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					return c.fight("", true, "urso_sonolento")
				}
				return "Um pé, depois o outro. O urso virou para o lado."
			}},
			{ID: "acordar", Label: "Acordar", Text: "Combate com 1 Urso Sonolento.", Run: func(c *Ctx) string {
				return c.fight("", false, "urso_sonolento")
			}},
		}},
		{ID: "cabana_do_carvoeiro", Name: "A Cabana do Carvoeiro", Text: "Fumaça, um banco, um velho desconfiado.", Choices: []Choice{
			{ID: "trocar", Label: "Trocar", Text: "Dá 1 consumível; recebe 1 Lenha Seca e o lugar da Gruta no mapa.", Item: "consumivel", Run: func(c *Ctx) string {
				c.give("lenha_seca")
				c.siteOnMap()
				return "Ele examinou a troca duas vezes e riscou um mapa no chão com um graveto."
			}},
			{ID: "tio", Label: "\"Sou eu, tio\"", Text: "O mesmo, sem dar nada.", Only: Galhados, Run: func(c *Ctx) string {
				c.give("lenha_seca")
				c.siteOnMap()
				return "Ele olhou bem. \"Cresceu.\" Entrou e voltou com lenha, um mapa e um pedaço de queijo que " + c.h.name() + " comeu ali mesmo."
			}},
		}},
		{ID: "ponte_de_corda", Name: "A Ponte de Corda", Text: "Um atalho por cima de um barranco. Faltam umas tábuas.", Choices: []Choice{
			{ID: "atravessar", Label: "Atravessar", Text: "Avança até 3 hexágonos para o norte. Se falhar, perde 5 de vida.", Attrs: []Attr{Des}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					c.scrape(c.h, 5)
					return "Faltava mais uma tábua do que parecia."
				}
				return c.north("Do outro lado, a estrada já ia longe.")
			}},
		}},
		{ID: "lenhador_ferido", Name: "O Lenhador Ferido", Text: "Sentado num toco, a perna presa num pano. Diz que não é nada.", Choices: []Choice{
			{ID: "tratar", Label: "Tratar", Text: "Gasta 1 item de cura. 25 de ouro, e todos ganham 1 Faísca.", Item: "cura", Run: func(c *Ctx) string {
				c.gold(25)
				c.sparks()
				return "Não era nada mesmo, depois de tratado. Ele fez questão de pagar."
			}},
			{ID: "sineta", Label: "Cuidar da perna", Text: "O mesmo, sem gastar item.", Only: ClassHealer, Run: func(c *Ctx) string {
				c.gold(25)
				c.sparks()
				return c.h.name() + " apertou o pano do jeito certo. Ele mexeu a perna, desconfiado, e depois riu."
			}},
			{ID: "pao", Label: "Dividir o pão", Text: "Gasta 1 Pão de Viagem. 10 de ouro.", Item: "pao_de_viagem", Run: func(c *Ctx) string {
				c.gold(10)
				return "Comeram olhando as árvores. Ele deu 10 de ouro pelo pão e pela companhia."
			}},
		}},
		{ID: "chuva_de_folhas", Name: "Chuva de Folhas", Text: "O vento derruba as folhas de uma vez, e o bosque inteiro muda de cor.", Choices: []Choice{
			{ID: "olhar", Label: "Parar para olhar", Text: "Perde os passos que restam hoje. Todos ganham 1 Brasa.", Run: func(c *Ctx) string {
				c.h.Steps = 0
				c.Stats.Leaves = true
				c.everyone(func(h *Hero) { c.addBrasa(h, 1) })
				return "Ninguém falou nada por um bom tempo. A estrada continuou no lugar."
			}},
		}},

		// Charneca das Brumas.
		{ID: "vozes_na_bruma", Name: "Vozes na Bruma", Text: "Alguém chama pelo nome. É uma voz conhecida, e está perto.", Choices: []Choice{
			{ID: "calar", Label: "Não responder", Text: "A bruma abre 3 hexágonos em volta. Se falhar, começa o próximo combate Atrapalhado.", Attrs: []Attr{Dev}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					c.h.Pending = append(c.h.Pending, StRattled)
					return "A voz foi embora ofendida. Ficou difícil pensar em outra coisa."
				}
				c.revealAround(c.h.At, 3)
				return "A voz foi ficando longe, e a bruma abriu."
			}},
			{ID: "responder", Label: "Responder", Text: "Combate com 1 Eco da Bruma.", Run: func(c *Ctx) string {
				return c.fight("", false, "eco_da_bruma")
			}},
		}},
		{ID: "barco_sem_dono", Name: "O Barco sem Dono", Text: "Um bote amarrado num toco, com os remos dentro.", Choices: []Choice{
			{ID: "remar", Label: "Atravessar o charco", Text: "Avança até 3 hexágonos para o norte. Se falhar, avança, mas começa o próximo combate Lento.", Attrs: []Attr{Pre}, Slots: 2, Need: 1, Run: func(c *Ctx) string {
				if !c.ok {
					c.h.Pending = append(c.h.Pending, StSlow)
					return c.north("O bote chegou.") + " " + c.h.name() + " ficou com água até os joelhos."
				}
				return c.north("O charco ficou para trás sem um respingo.")
			}},
		}},
		{ID: "lanterna_no_atoleiro", Name: "A Lanterna no Atoleiro", Text: "Uma luz parada no meio do nada.", Choices: []Choice{
			{ID: "seguir_luz", Label: "Seguir a luz", Text: "30 de ouro e 1 item bom. Se falhar, 2 Fogos-Fátuos.", Attrs: []Attr{Arc}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					return c.fight("", false, "fogo_fatuo", "fogo_fatuo")
				}
				return lantern(c)
			}},
			{ID: "nao_e", Label: "\"Isso não é lanterna\"", Text: "O prêmio, sem teste.", Only: ClassMage, Run: func(c *Ctx) string {
				return c.h.name() + " apontou para o outro lado, sem pressa. " + lantern(c)
			}},
		}},
		{ID: "estalagem_afundada", Name: "A Estalagem Afundada", Text: "Só o telhado fora d'água. A placa ainda diz ABERTO.", Choices: []Choice{
			{ID: "mergulhar", Label: "Mergulhar", Text: "1 item bom ou raro. Se falhar, perde 6 de vida e começa o próximo combate Lento.", Attrs: []Attr{Vig}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					c.scrape(c.h, 6)
					c.h.Pending = append(c.h.Pending, StSlow)
					return "A água estava mais fria do que parecia, e parecia muito fria."
				}
				rarity := RarityGood
				if c.rng.IntN(3) == 0 {
					rarity = RarityRare
				}
				id := drawItem(c.rng, rarity, gear...)
				c.give(id)
				return "Atrás do balcão, embrulhado em couro: " + itemName(id) + "."
			}},
		}},
		{ID: "pescador_de_enguias", Name: "O Pescador de Enguias", Text: "Seu Remígio, de caniço na mão. Diz que hoje não está para peixe, mas está para conversa.", Choices: []Choice{
			{ID: "ouvir", Label: "Ouvir a história", Text: "Gasta 1 passo. O Barqueiro começa a luta com 20 a menos de vida.", Steps: 1, Run: func(c *Ctx) string {
				c.Flags[flagFerry] = 1
				c.keep = true
				return "\"O Barqueiro? Manca da perna esquerda. Fui eu, com este caniço. Faz tempo.\""
			}},
			{ID: "enguia", Label: "Comprar enguia defumada", Text: "1 Mel de Urze. Ele só tem mel para vender hoje.", Gold: 10, Run: func(c *Ctx) string {
				c.give("mel_de_urze")
				return "Não havia enguia. Havia mel, e era ótimo."
			}},
			{ID: "remigio", Label: "\"Seu Remígio!\"", Text: "As duas coisas, de graça.", Only: Brumeiros, Run: func(c *Ctx) string {
				c.Flags[flagFerry] = 1
				c.give("mel_de_urze")
				return "\"Gente da bruma! Senta, senta.\" Saiu com a história, com o mel e com um abraço molhado."
			}},
		}},
		{ID: "pedras_empilhadas", Name: "Pedras Empilhadas", Text: "Uma pilha pequena à beira do caminho. Cada pedra foi posta por alguém que passou.", Choices: []Choice{
			{ID: "por", Label: "Pôr uma pedra", Text: "Gasta 1 passo. Todos ganham 1 Faísca.", Steps: 1, Run: func(c *Ctx) string {
				c.sparks()
				return "A pilha ficou um pouco mais alta."
			}},
		}},

		// Serra do Sino.
		{ID: "cabra_teimosa", Name: "A Cabra Teimosa", Text: "Parada no meio da trilha, olhando. Só olhando.", Choices: []Choice{
			{ID: "empurrar", Label: "Empurrar", Text: "Se falhar, perde 3 de vida e 1 passo.", Attrs: []Attr{For}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					c.scrape(c.h, 3)
					c.loseSteps(1)
					return "A cabra empurrou de volta."
				}
				return "Ela andou meio metro, com muita dignidade."
			}},
			{ID: "pao", Label: "Dar comida", Text: "Gasta 1 Pão de Viagem. Ela vai junto: +1 passo por dia, por 3 dias.", Item: "pao_de_viagem", Run: func(c *Ctx) string {
				c.h.Goat = 3
				c.h.Steps++
				return "A cabra comeu o pão e decidiu que a trilha dela era a mesma."
			}},
			{ID: "chamar", Label: "Chamar", Text: "Ela vai junto, sem pão.", Only: Valeiros, Run: func(c *Ctx) string {
				c.h.Goat = 3
				c.h.Steps++
				return c.h.name() + " estalou a língua, como se chama bicho em Trigal. A cabra veio."
			}},
		}},
		{ID: "fenda_no_gelo", Name: "A Fenda no Gelo", Text: "Três passos de largura. O fundo não aparece.", Choices: []Choice{
			{ID: "pular", Label: "Pular", Text: "Avança até 2 hexágonos para o norte. Se falhar, perde 8 de vida.", Attrs: []Attr{Des}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					c.scrape(c.h, 8)
					return "Quase. A corda segurou, as costelas reclamaram."
				}
				return c.north("Do outro lado a neve estava lisa, sem pegada nenhuma.")
			}},
		}},
		{ID: "monge_que_nao_dorme", Name: "O Monge que não Dorme", Text: "Vela uma lamparina, sozinho. Tem lugar para mais um.", Choices: []Choice{
			{ID: "oferta", Label: "Deixar uma oferta", Text: "O herói perde todos os estados e ganha 2 Brasas.", Gold: 25, Run: func(c *Ctx) string {
				c.cleanseHero(c.h, 99)
				c.addBrasa(c.h, 2)
				return "Ele acendeu uma lamparina com a oferta. Fez calor."
			}},
			{ID: "vigiar", Label: "Vigiar com ele", Text: "Encerra o dia do herói. Todos ganham 1 Brasa, e o frio desta noite não pega ninguém.", Run: func(c *Ctx) string {
				c.Flags[flagVigil] = 1
				c.everyone(func(h *Hero) { c.addBrasa(h, 1) })
				c.h.Done, c.h.Rested = true, "vigil"
				return "A noite passou devagar e ninguém teve frio."
			}},
		}},
		{ID: "ninho_da_gargula", Name: "O Ninho da Gárgula", Text: "Algo brilha lá em cima, entre gravetos de gelo.", Choices: []Choice{
			{ID: "escalar", Label: "Escalar", Text: "1 item raro. Se falhar, 1 Gárgula de Gelo age primeiro.", Attrs: []Attr{Pre}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					return c.fight("inimigos", false, "gargula_de_gelo")
				}
				id := drawItem(c.rng, RarityRare, gear...)
				c.give(id)
				return "No ninho: " + itemName(id) + ". A dona não estava."
			}},
		}},
		{ID: "vento_que_canta", Name: "O Vento que Canta", Text: "O vento passa numa fresta da pedra e segura uma nota.", Choices: []Choice{
			{ID: "escutar", Label: "Escutar", Text: "Na luta final, a primeira ação da Invernia é cancelada.", Attrs: []Attr{Arc}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					return "A nota acabou antes que desse para guardar."
				}
				c.Flags[flagWind] = 1
				return "É a nota do Sino. O vento ainda se lembra dela."
			}},
			{ID: "ja_ouvi", Label: "\"Já ouvi isso em outra serra\"", Text: "O mesmo, sem teste.", Only: Penados, Run: func(c *Ctx) string {
				c.Flags[flagWind] = 1
				return c.h.name() + " assobiou a nota de volta. O vento parou para escutar."
			}},
		}},
		{ID: "perseguicao", Name: "Trenó na Bruma", Text: "Um trenó passa voando na estrada, com uma família em cima e dois lobos claros atrás.", Choices: []Choice{
			{ID: "atravessar", Label: "Ficar no caminho", Text: "Combate com 2 Lobos de Pelo Claro. Quem escapou paga 40 de ouro.", Run: func(c *Ctx) string {
				c.Purse += 40
				c.emit(Event{Type: EvGold, Amount: 40})
				return c.fight("", false, "lobo_claro", "lobo_claro")
			}},
			{ID: "derrubar", Label: "Derrubar uma árvore", Text: "25 de ouro, sem luta. Se falhar, os lobos viram para vocês e agem primeiro.", Attrs: []Attr{For, Arc}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					return c.fight("inimigos", false, "lobo_claro", "lobo_claro")
				}
				c.gold(25)
				return "A árvore caiu atravessada, bem na hora. Do outro lado, os lobos deram meia-volta. A família jogou uma bolsa do trenó sem parar de correr."
			}},
		}},
		{ID: "avalanche", Name: "A Montanha se Mexe", Text: "Um estalo comprido lá no alto. Depois, um barulho que não para de crescer.", Choices: []Choice{
			{ID: "correr", Label: "Correr para o lado", Text: "Se falhar, perde 7 de vida e os passos de hoje.", Attrs: []Attr{Pre}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					c.scrape(c.h, 7)
					c.h.Steps = 0
					return "A neve pegou " + c.h.name() + " pelos joelhos e só soltou lá embaixo."
				}
				return "A neve passou a um braço de distância e levou a estrada junto. Depois, silêncio."
			}},
			{ID: "pedra", Label: "Atrás da pedra", Text: "Uma arma ou um escudo que a neve trouxe. Se falhar, perde 5 de vida.", Attrs: []Attr{Vig}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					c.scrape(c.h, 5)
					return "A pedra segurou quase tudo. O quase doeu."
				}
				t := c.used(drawItem(c.rng, RarityGood, ItemWeapon, ItemShield), 60)
				c.put(t)
				return "Quando a neve parou, tinha uma coisa espetada nela, de alguém que subiu antes: " + t.def().Name + "."
			}},
		}},
		{ID: "resgate", Name: "Alguém no Gelo", Text: "Numa gruta, uma moça presa no gelo até o peito. Ela pisca.", Choices: []Choice{
			{ID: "quebrar", Label: "Quebrar com cuidado", Text: "Todos ganham 1 Brasa. Se falhar, perde 4 de vida e gasta 1 uso a mais da arma.", Attrs: []Attr{For, Des}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					c.scrape(c.h, 4)
					c.wear(c.h, c.h.Weapon, 1)
					return "O gelo quebrou para o lado errado. Ela saiu mesmo assim, tremendo e pedindo desculpa."
				}
				c.everyone(func(h *Hero) { c.addBrasa(h, 1) })
				return "Ela ficou um tempo abraçada na primeira pessoa que viu. \"Subi com minha mãe\", disse. \"Ela é a da lança. Se encontrarem, falem que eu saí.\""
			}},
			{ID: "aquecer", Label: "Aquecer devagar", Text: "Gasta 1 Lenha Seca. Todos ganham 1 Brasa, e ela dá um item bom.", Item: "lenha_seca", Run: func(c *Ctx) string {
				c.everyone(func(h *Hero) { c.addBrasa(h, 1) })
				id := drawItem(c.rng, RarityGood, gear...)
				c.give(id)
				return "O gelo virou água sem machucar ninguém. Ela tirou das costas o que não tinha conseguido usar: " + itemName(id) + "."
			}},
		}},
		{ID: "exercito_de_gelo", Name: "O Exército Parado", Text: "Um campo de guerreiros de gelo, em pé, todos virados para o vale. Nenhum se mexe. Ainda.", Choices: []Choice{
			{ID: "meio", Label: "Passar pelo meio", Text: "Avança até 2 hexágonos para o norte. Se falhar, dois acordam e agem primeiro.", Attrs: []Attr{Pre, Des}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					return c.fight("inimigos", false, "congelado_espada", "congelado_arco")
				}
				return c.north("Vocês passaram olhando para o chão. Um deles não levava arma, só uma cesta de pão.")
			}},
			{ID: "armas", Label: "Levar uma arma emprestada", Text: "Uma arma boa ou rara, usada. Se falhar, o dono acorda.", Attrs: []Attr{Des}, Slots: 3, Need: 2, Run: func(c *Ctx) string {
				if !c.ok {
					return c.fight("inimigos", false, "congelado_malho")
				}
				rarity := RarityGood
				if c.rng.IntN(3) == 0 {
					rarity = RarityRare
				}
				t := c.used(drawItem(c.rng, rarity, ItemWeapon), 50)
				c.put(t)
				return "Os dedos abriram um por um. " + t.def().Name + ". " + c.h.name() + " deixou um pão no lugar."
			}},
			{ID: "contar", Label: "Contar quantos são", Text: "Todos ganham 15 de experiência.", Run: func(c *Ctx) string {
				c.everyone(func(h *Hero) { c.gainXP(h, 15) })
				return "Duzentos e doze. Vocês contaram duas vezes. Alguém devia saber esse número."
			}},
		}},
		{ID: "fogueira_da_promessa", Name: "O Monte das Tochas", Text: "Um monte de pedras da altura de uma casa. Entre as pedras, tocos de tocha. Centenas. Os de baixo são tão velhos que viraram pedra também.", Choices: []Choice{
			{ID: "acender", Label: "Acender a de cima", Text: "A Lança da Promessa, uma relíquia, e uma pista sobre a Invernia.", Run: func(c *Ctx) string {
				c.Flags[flagCairn] = 1
				c.give("lanca_da_promessa")
				return "A tocha de cima ainda pegou. Era uma lança comprida, e no cabo havia nomes, um embaixo do outro, por gerações. O último nome não tem ninguém embaixo."
			}},
			{ID: "deixar", Label: "Pôr uma pedra e uma tocha", Text: "+1 Vela, todos com as Brasas cheias, e uma pista sobre a Invernia.", Run: func(c *Ctx) string {
				c.Flags[flagCairn] = 1
				c.addCandle()
				c.everyone(func(h *Hero) { c.addBrasa(h, h.maxBrasa()) })
				return "Agora são centenas e uma. Lá em cima, bem longe, o vento mudou de lado, como se alguém tivesse virado a cabeça."
			}},
		}},
		{ID: "ultima_fogueira", Name: "A Última Fogueira", Text: "Cinzas velhas num abrigo de pedra, e um feixe de lenha seca que alguém deixou para quem viesse.", Choices: []Choice{
			{ID: "acender", Label: "Acender", Text: "Com os três heróis a até 2 hexágonos, todos recuperam toda a vida e todas as Brasas. Sem os três, vale como Fogueira esta noite.", Run: func(c *Ctx) string {
				if len(c.near(c.p.At)) < PartySize {
					c.light(c.p.At)
					c.keep = true
					return "O fogo pegou. Ainda tem lenha para quando os outros chegarem."
				}
				c.everyone(func(h *Hero) {
					h.HP = h.maxHP()
					c.emit(Event{Type: EvHeal, Hero: h.ID, HP: h.HP})
					c.addBrasa(h, h.maxBrasa())
				})
				return "Sentaram os três em volta. Ninguém falou da Torre. Deixaram lenha cortada para os próximos."
			}},
		}},
	}
	for _, e := range list {
		eventDefs[e.ID] = e
	}
}

func lantern(c *Ctx) string {
	id := drawItem(c.rng, RarityGood, gear...)
	c.gold(30)
	c.give(id)
	return "A luz não levava a lugar nenhum, mas ao lado dela alguém tinha perdido 30 de ouro e " + itemName(id) + "."
}

// spendable lists the different things in the bag a choice can take.
var spendable func(s *State, want string) []string

// told says the choice was already used up, though its event stays on the map.
func (c *Choice) told(s *State) bool { return c.ID == "ouvir" && s.Flags[flagFerry] > 0 }

// test is the attribute a choice rolls for a hero, and its chance.
func (s *State) test(h *Hero, c *Choice) (Attr, int) {
	best, chance := c.Attrs[0], 0
	for _, a := range c.Attrs {
		if n := h.chance(s, a); n > chance {
			best, chance = a, n
		}
	}
	return best, chance
}

func (s *State) chooseEvent(h *Hero, p *Place, a Action, rng *rand.Rand) error {
	c := eventDefs[p.Def].choice(a.Option)
	if c == nil || c.Only != "" && !h.is(c.Only) {
		return ruleErr("Essa escolha não existe.")
	}
	if c.told(s) {
		return ruleErr("Essa história vocês já ouviram.")
	}
	if c.Steps > h.Steps {
		return ruleErr("%s não tem passos para isso hoje.", h.name())
	}
	if c.Item != "" {
		list := spendable(s, c.Item)
		if len(list) == 0 || a.Item != "" && !slices.Contains(list, a.Item) {
			return ruleErr("Não há nada no alforje para isso.")
		}
		if a.Item == "" {
			a.Item = list[0]
		}
	}
	if err := s.pay(c.Gold); err != nil {
		return err
	}
	if c.Item != "" {
		s.takeItem(a.Item)
	}
	h.Steps -= c.Steps
	h.Acted = true
	if c.Slots == 0 {
		s.eventResult(h, p, c, 0, false, rng)
		return nil
	}
	attr, chance := s.test(h, c)
	r := &Roll{Kind: RollChoice, Hero: h.ID, Label: c.Label, Attr: attr, Chance: chance, Need: c.Need, Option: c.ID, Place: p.ID}
	r.Slots = throw(c.Slots, chance, rng)
	s.roadPlay(h, r, rng)
	return nil
}

func (s *State) eventResult(h *Hero, p *Place, c *Choice, hits int, perfect bool, rng *rand.Rand) {
	id, name := p.ID, eventDefs[p.Def].Name
	ctx := &Ctx{State: s, h: h, p: p, hits: hits, ok: c.Slots == 0 || hits >= c.Need, perfect: perfect, rng: rng}
	text := c.Run(ctx)
	if text == "" { // a fight started: whoever was here is gone, however it ends
		s.Map.place(id).Gone = true
		h.Busy = nil
		s.note("%s: %s.", name, c.Label)
		return
	}
	s.Map.place(id).Gone = !ctx.keep
	h.Busy = &Busy{Kind: KindEvent, Place: id, Text: text, Over: true}
	s.note("%s: %s", name, text)
	// "Vigiar com ele" ends the hero's day, and may end everyone's.
	if h.Done && !s.pass() {
		s.dusk(rng)
	}
}
