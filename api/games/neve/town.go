package neve

import (
	"math/rand/v2"
	"slices"
)

// TownDef is one of the four villages.
type TownDef struct {
	ID     string
	Name   string
	Folk   string // who lives there
	Line   string
	Chapel bool
	Forge  int // price of its work; 0 when there is none
	// Its market besides bread and tea: consumables, then gear by rarity.
	Uses int
	Gear []string
}

var townIDs = [regions]string{"trigal_de_baixo", "carvoaria", "porto_bruma", "refugio_do_passo"}

var townDefs = map[string]*TownDef{
	"trigal_de_baixo": {ID: "trigal_de_baixo", Name: "Trigal-de-Baixo", Folk: "Vó Alda", Chapel: true, Uses: 2, Gear: []string{RarityCommon},
		Line: "O sino fica no fim da estrada. A estrada vocês já conhecem: é só não parar de andar. Mas parem um pouco, de vez em quando."},
	"carvoaria": {ID: "carvoaria", Name: "Carvoaria", Folk: "Mestre Ferrão", Forge: 30, Uses: 2, Gear: []string{RarityCommon, RarityGood},
		Line: "Um tal de Baltazar deixou uma espada aqui pra consertar. Faz sessenta anos. Falta o minério da Gruta das Raízes. Eu espero."},
	"porto_bruma": {ID: "porto_bruma", Name: "Porto-Bruma", Folk: "Irmã Garça", Chapel: true, Uses: 2, Gear: []string{RarityGood, RarityGood},
		Line: "Acendo a lanterna do cais toda noite. Às vezes ninguém chega. Aí eu acendo no dia seguinte."},
	"refugio_do_passo": {ID: "refugio_do_passo", Name: "Refúgio do Passo", Folk: "Oto, o último guarda", Chapel: true, Forge: 50, Uses: 2, Gear: []string{RarityGood, RarityRare},
		Line: "Conto os dias na parede. Tem riscos aqui que não são meus. São de quem esperou vocês antes de mim."},
}

// stock fills a village's market. The last offer is for when Quim is in town.
func (s *State) stock(p *Place, rng *rand.Rand) {
	def := townDefs[p.Def]
	seen := map[string]bool{"pao_de_viagem": true, "cha_de_casca": true}
	draw := func(rarity string, kinds ...string) string {
		for {
			if id := drawItem(rng, rarity, kinds...); !seen[id] {
				seen[id] = true
				return id
			}
		}
	}
	for i := range def.Uses {
		id := draw(RarityCommon, ItemUse)
		if p.Def == "porto_bruma" && i == 0 {
			// The port always has a scroll.
			scrolls := []string{"pergaminho_do_sono", "pergaminho_do_vento_sul", "pergaminho_do_atalho"}
			delete(seen, id)
			id = scrolls[rng.IntN(len(scrolls))]
			seen[id] = true
		}
		p.Offers = append(p.Offers, Offer{Item: id})
	}
	kinds := []string{ItemWeapon, ItemOutfit, ItemTrinket}
	if p.Def == townIDs[0] {
		kinds = kinds[:2]
	}
	for _, r := range def.Gear {
		p.Offers = append(p.Offers, Offer{Item: draw(r, kinds...)})
	}
	p.Offers = append(p.Offers, Offer{Item: draw(def.Gear[len(def.Gear)-1], ItemWeapon, ItemOutfit, ItemTrinket), Extra: true})
}

// quimIn says Quim is in the village, with everything that brings.
func (s *State) quimIn(p *Place) bool {
	h := s.hero(Quim)
	return h != nil && h.At == p.At
}

func (s *State) price(p *Place, n int) int {
	if s.omen("fome_de_inverno") {
		n = (n*3 + 1) / 2
	}
	if s.quimIn(p) {
		n = (n*4 + 2) / 5
	}
	return n
}

func (s *State) worth(p *Place, id string) int {
	n := item(baseID(id)).Price
	if s.quimIn(p) {
		return n / 2
	}
	return n / 4
}

const (
	innPrice   = 12
	soupPrice  = 5
	blessPrice = 10

	soupLife = 10
)

// candlePrices is what the chapels ask for the first candle, the second and the third.
var candlePrices = [3]int{45, 70, 100}

func (s *State) candlePrice() int {
	n := 0
	for i := range s.Map.Places {
		if s.Map.Places[i].Candle {
			n++
		}
	}
	return candlePrices[min(n, len(candlePrices)-1)]
}

func (s *State) pay(n int) error {
	if s.Purse < n {
		return ruleErr("A bolsa não tem ouro para isso: custa %d.", n)
	}
	s.Purse -= n
	if n > 0 {
		s.emit(Event{Type: EvGold, Amount: -n})
	}
	return nil
}

func (s *State) town(h *Hero, a Action, rng *rand.Rand) error {
	p := s.Map.at(h.At)
	if p == nil || p.Kind != KindTown {
		return ruleErr("%s não está numa vila.", h.name())
	}
	def := townDefs[p.Def]
	switch a.Do {
	case "inn":
		list := []*Hero{h}
		if a.All {
			list = nil
			for _, o := range s.Heroes {
				if o.Owner == h.Owner && o.At == p.At && o.Rested != "inn" && o.Roll == nil {
					list = append(list, o)
				}
			}
		}
		for _, o := range list {
			if o.Rested == "inn" {
				return ruleErr("%s já tem cama.", o.name())
			}
			if err := s.pay(s.price(p, innPrice)); err != nil {
				return err
			}
			o.Status = nil
			if s.omen("fome_de_inverno") {
				o.HP = min(o.HP+o.maxHP()/2, o.maxHP())
			} else {
				o.HP = o.maxHP()
			}
			s.emit(Event{Type: EvHeal, Hero: o.ID, HP: o.HP})
			s.addBrasa(o, o.maxBrasa())
			o.Rested, o.Done, o.Busy = "inn", true, nil
		}
		s.dusk(rng)
		return nil
	case "soup":
		if h.HP >= h.maxHP() {
			return ruleErr("%s está sem fome.", h.name())
		}
		if err := s.pay(s.price(p, soupPrice)); err != nil {
			return err
		}
		s.heal(h, soupLife, "")
		return nil
	case "bless":
		if !def.Chapel {
			return ruleErr("Aqui não há capela.")
		}
		if len(h.Status) == 0 {
			return ruleErr("%s não precisa de bênção.", h.name())
		}
		if err := s.pay(s.price(p, blessPrice)); err != nil {
			return err
		}
		s.cleanseHero(h, 99)
		return nil
	case "candle":
		if !def.Chapel || p.Candle {
			return ruleErr("Aqui não há mais Velas.")
		}
		if s.Candles >= MaxCandles {
			return ruleErr("A comitiva não leva mais de %d Velas.", MaxCandles)
		}
		if err := s.pay(s.price(p, s.candlePrice())); err != nil {
			return err
		}
		p.Candle = true
		s.Candles++
		s.emit(Event{Type: EvCandle, Amount: s.Candles})
		return nil
	case "buy":
		if len(s.Bag) >= BagSize {
			return ruleErr("O alforje está cheio.")
		}
		if a.Item != "pao_de_viagem" && a.Item != "cha_de_casca" {
			i := slices.IndexFunc(p.Offers, func(o Offer) bool {
				return o.Item == a.Item && !o.Sold && (!o.Extra || s.quimIn(p))
			})
			if i < 0 {
				return ruleErr("Isso não está à venda aqui.")
			}
			p.Offers[i].Sold = true
		}
		if err := s.pay(s.price(p, item(a.Item).Price)); err != nil {
			return err
		}
		s.give(a.Item)
		return nil
	case "sell":
		it := item(a.Item)
		if it == nil || s.worth(p, a.Item) == 0 {
			return ruleErr("Ninguém aqui compra isso.")
		}
		if !s.takeItem(a.Item) {
			return ruleErr("Isso não está no alforje.")
		}
		n := s.worth(p, a.Item)
		s.Purse += n
		s.emit(Event{Type: EvGold, Amount: n})
		return nil
	case "forge":
		if def.Forge == 0 {
			return ruleErr("Aqui não há forja.")
		}
		if item(h.Weapon).Plus {
			return ruleErr("Essa arma já passou pela forja.")
		}
		if s.Flags[flagBronze] > 0 {
			delete(s.Flags, flagBronze)
		} else if err := s.pay(s.price(p, def.Forge)); err != nil {
			return err
		}
		h.Weapon += "+"
		s.emit(Event{Type: EvItem, Hero: h.ID, Item: h.Weapon})
		return nil
	case "quest":
		if p.Quest == "" {
			return ruleErr("O quadro de avisos está vazio.")
		}
		open := 0
		for _, q := range s.Quests {
			if !q.Done {
				open++
			}
		}
		if open >= 2 {
			return ruleErr("A comitiva já leva duas missões.")
		}
		s.acceptQuest(p, rng)
		return nil
	case "relic":
		return s.relic(p)
	}
	return ruleErr("Ação inválida.")
}

// relicHere says which of the Comitiva's things someone in the village is ready to hand over.
func (s *State) relicHere(p *Place) string {
	switch {
	case p.Def == townIDs[1] && s.Flags[flagOre] > 0 && s.Flags[flagTicao] == 0:
		return "ticao_de_baltazar"
	case p.Def == townIDs[3] && len(s.Marks) >= 4 && s.Flags[flagTobias] == 0:
		return "sineta_de_tobias"
	}
	return ""
}

func (s *State) relic(p *Place) error {
	id := s.relicHere(p)
	switch id {
	case "":
		return ruleErr("Ainda não.")
	case "ticao_de_baltazar":
		s.Flags[flagTicao] = 1
		s.note("Mestre Ferrão terminou a espada de Baltazar e não quis receber.")
	default:
		s.Flags[flagTobias] = 1
		s.note("A capela do Refúgio entregou a sineta de Tobias.")
	}
	s.give(id)
	return nil
}

// QuestDef is an errand from a village's board.
type QuestDef struct {
	ID     string
	Name   string
	Text   string
	Reward string
	Foes   []string // a group to put on the map
	Region int
	Gold   int
	Items  []string
	Draw   string // a rarity to draw one more item from
	Candle bool
}

var townQuests = [regions][]string{
	{"corvos_no_restolho", "carta_para_a_carvoaria"},
	{"lobo_de_pelo_claro", "lenha_para_o_refugio"},
	{"rede_rasgada", "luz_para_os_perdidos"},
	{"sino_mudo"},
}

var questDefs = map[string]*QuestDef{
	"corvos_no_restolho": {ID: "corvos_no_restolho", Name: "Corvos no restolho", Text: "Vencer os corvos marcados no mapa.",
		Reward: "25 de ouro e uma Pena de Corvo", Foes: []string{"corvo_do_restolho", "corvo_do_restolho", "corvo_do_restolho"}, Gold: 25, Items: []string{"pena_de_corvo"}},
	"carta_para_a_carvoaria": {ID: "carta_para_a_carvoaria", Name: "Carta para a Carvoaria", Text: "Chegar à Carvoaria com a carta.",
		Reward: "30 de ouro", Gold: 30},
	"lobo_de_pelo_claro": {ID: "lobo_de_pelo_claro", Name: "O lobo de pelo claro", Text: "Vencer o lobo marcado no mapa e os dois que andam com ele.",
		Reward: "40 de ouro e um item bom", Foes: []string{"lobo_claro", "lobo_de_cobre", "lobo_de_cobre"}, Region: 1, Gold: 40, Draw: RarityGood},
	"lenha_para_o_refugio": {ID: "lenha_para_o_refugio", Name: "Lenha para o Refúgio", Text: "Levar 2 fardos de lenha, que ocupam 2 lugares no alforje, até o Refúgio do Passo.",
		Reward: "70 de ouro", Region: 1, Gold: 70},
	"rede_rasgada": {ID: "rede_rasgada", Name: "A rede rasgada", Text: "Vencer o Sapo-Boi marcado no mapa.",
		Reward: "50 de ouro e um Mel de Urze", Foes: []string{"sapo_boi"}, Region: 2, Gold: 50, Items: []string{"mel_de_urze"}},
	"luz_para_os_perdidos": {ID: "luz_para_os_perdidos", Name: "Luz para os perdidos", Text: "Encerrar um dia na Fogueira da Charneca.",
		Reward: "40 de ouro e uma Vela", Region: 2, Gold: 40, Candle: true},
	"sino_mudo": {ID: "sino_mudo", Name: "O sino mudo", Text: "Vencer os dois Monges Ocos marcados no mapa.",
		Reward: "60 de ouro e um item raro", Foes: []string{"monge_oco", "monge_oco"}, Region: 3, Gold: 60, Draw: RarityRare},
}

func (s *State) acceptQuest(p *Place, rng *rand.Rand) {
	def := questDefs[p.Quest]
	at := p.At
	p.Quest = "" // Map.add may move the places: p is not used after this
	q := Quest{Def: def.ID}
	if len(def.Foes) > 0 {
		reach, _ := s.prowlWays(at)
		var list []Hex
		taken := func(x Hex) bool {
			return s.Map.at(x) != nil || slices.ContainsFunc(s.Heroes, func(h *Hero) bool { return h.At == x })
		}
		for i := range s.Map.Tiles {
			x := hexAt(i)
			if x.region() == def.Region && reach[i] < far && !taken(x) && !s.Map.narrow(x) && dist(x, at) >= 2 && dist(x, at) <= 5 {
				list = append(list, x)
			}
		}
		if len(list) == 0 {
			for i := range s.Map.Tiles {
				if x := hexAt(i); x.region() == def.Region && terrainCost(s.Map.tile(x)) > 0 && !taken(x) && !s.Map.narrow(x) {
					list = append(list, x)
				}
			}
		}
		g := s.Map.add(Place{Kind: KindGroup, At: list[rng.IntN(len(list))], Foes: slices.Clone(def.Foes), For: def.ID})
		q.Place = g.ID
		s.revealAround(g.At, 1)
	}
	if def.ID == "lenha_para_o_refugio" {
		s.give("fardo_de_lenha")
		s.give("fardo_de_lenha")
	}
	s.Quests = append(s.Quests, q)
	s.emit(Event{Type: EvQuest, Text: def.Name})
	s.note("Missão aceita: %s.", def.Name)
}

// deliver settles what a village was waiting for.
func (s *State) deliver(p *Place, rng *rand.Rand) {
	switch p.Def {
	case townIDs[1]:
		s.questDone("carta_para_a_carvoaria", rng)
	case townIDs[3]:
		if !slices.ContainsFunc(s.Quests, func(q Quest) bool { return q.Def == "lenha_para_o_refugio" && !q.Done }) {
			return
		}
		if s.takeItem("fardo_de_lenha") {
			if s.takeItem("fardo_de_lenha") {
				s.questDone("lenha_para_o_refugio", rng)
			} else {
				s.Bag = append(s.Bag, "fardo_de_lenha")
			}
		}
	}
}

func (s *State) questDone(id string, rng *rand.Rand) {
	i := slices.IndexFunc(s.Quests, func(q Quest) bool { return q.Def == id && !q.Done })
	if i < 0 {
		return
	}
	def := questDefs[id]
	s.Quests[i].Done = true
	s.Purse += def.Gold
	s.emit(Event{Type: EvGold, Amount: def.Gold})
	got := slices.Clone(def.Items)
	if def.Draw != "" {
		got = append(got, drawItem(rng, def.Draw, ItemWeapon, ItemOutfit, ItemTrinket))
	}
	for _, id := range got {
		s.give(id)
	}
	if def.Candle {
		s.Candles = min(s.Candles+1, MaxCandles)
		s.emit(Event{Type: EvCandle, Amount: s.Candles})
	}
	s.emit(Event{Type: EvQuest, Text: def.Name, Perfect: true})
	s.note("Missão cumprida: %s.", def.Name)
	if s.Loot != nil {
		s.Loot.Notes = append(s.Loot.Notes, "Missão cumprida: "+def.Name+" ("+def.Reward+").")
	}
}
