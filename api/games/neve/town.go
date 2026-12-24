package neve

import (
	"math/rand/v2"
	"slices"
)

// Folk is somebody who lives in a village, and what they say.
type Folk struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Line string `json:"line"`
	// What they say once the village stood, or was lit again.
	After string `json:"after,omitempty"`
}

// TownDef is one of the four villages.
type TownDef struct {
	ID     string
	Name   string
	Folks  []Folk // the first one is who receives the company
	Chapel bool
	Forge  int    // price of making something better; 0 when nobody there knows how
	Smith  string // who mends what is worn, in every village
	// Its market besides bread, tea and a repair kit: consumables, then gear by rarity.
	Uses int
	Gear []string
}

var townIDs = [regions]string{"trigal_de_baixo", "carvoaria", "porto_bruma", "refugio_do_passo"}

var townDefs = map[string]*TownDef{
	"trigal_de_baixo": {ID: "trigal_de_baixo", Name: "Trigal-de-Baixo", Chapel: true, Uses: 2, Gear: []string{RarityCommon}, Smith: "Bento",
		Folks: []Folk{
			{ID: "alda", Name: "Vó Alda", Line: "O sino fica no fim da estrada. É não parar de andar, e parar um pouco de vez em quando. Se virem um fogo aceso lá em cima, não apaguem. Depois eu explico."},
			{ID: "bento", Name: "Bento, o padeiro", Line: "Conserto panela, enxada e espada. O pão é melhor, mas o pão vocês comem."},
			{ID: "dalia", Name: "Dália, a sineira", Line: "Sino que não toca enferruja. Gente também. A vó sabe mais do que contou, viu?"},
		}},
	"carvoaria": {ID: "carvoaria", Name: "Carvoaria", Forge: 30, Uses: 2, Gear: []string{RarityCommon, RarityGood}, Smith: "Mestre Ferrão",
		Folks: []Folk{
			{ID: "ferrao", Name: "Mestre Ferrão", Line: "Um tal de Baltazar deixou uma espada aqui pra consertar. Faz sessenta anos. Falta o minério da Gruta das Raízes. Eu espero.",
				After: "A forja está acesa por causa de vocês. Nunca me deu tanto orgulho."},
			{ID: "coruja", Name: "Coruja, a batedora", Line: "Os de gelo andam em dupla. Um na frente, um atrás. Se der, derrubem o de trás primeiro.",
				After: "Eu vi primeiro. Vi vocês segurando a rua inteira."},
		}},
	"porto_bruma": {ID: "porto_bruma", Name: "Porto-Bruma", Chapel: true, Uses: 2, Gear: []string{RarityGood, RarityGood}, Smith: "Quim",
		Folks: []Folk{
			{ID: "garca", Name: "Irmã Garça", Line: "Acendo a lanterna do cais toda noite. Às vezes ninguém chega. Aí eu acendo no dia seguinte.",
				After: "A lanterna não apagou nem quando o cais congelou. Vocês viram?"},
			{ID: "quim", Name: "Quim, o mascate", Line: "Vendo, compro e conserto. Marreta eu não tenho: a do Marreta Preta quem tem é o Grande Sapo, na barriga. Marquei no mapa de vocês. Eu é que não vou lá.",
				After: "Para quem segurou esta vila eu faço preço de parente. Dos que eu gosto."},
		}},
	"refugio_do_passo": {ID: "refugio_do_passo", Name: "Refúgio do Passo", Chapel: true, Forge: 50, Uses: 2, Gear: []string{RarityGood, RarityRare}, Smith: "Oto",
		Folks: []Folk{
			{ID: "oto", Name: "Oto, o último guarda", Line: "Conto os dias na parede. Tem riscos aqui que não são meus. São de quem esperou vocês antes de mim.",
				After: "A porta aguentou. Os riscos da parede também."},
			{ID: "isolda", Name: "Isolda, a andarilha", Line: "Estrada boa é a que tem volta. Dos cinco que subiram esta aqui, voltaram quatro. A Alda nunca quis contar por quê.",
				After: "Andei por todo o vale e nunca tinha parado para segurar uma vila."},
			{ID: "anselmo", Name: "Anselmo, o aprendiz", Line: "Li tudo o que há sobre a Invernia. São onze livros, e nenhum pergunta o nome dela.",
				After: "Esta noite sonhei com uma fila de tochas. Anotei antes de esquecer."},
		}},
}

// rumor is Quim telling where the Grande Sapo sleeps.
func (s *State) rumor() {
	for i := range s.Map.Places {
		if p := &s.Map.Places[i]; p.Def == toad && !p.Gone {
			s.revealAround(p.At, 0)
		}
	}
}

// stock fills a village's market.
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
	kinds := gear
	if p.Def == townIDs[0] {
		kinds = gear[:3]
	}
	for _, r := range def.Gear {
		p.Offers = append(p.Offers, Offer{Item: draw(r, kinds...)})
	}
}

// always is what every market has.
var always = []string{"pao_de_viagem", "cha_de_casca", "kit_de_reparo"}

func (s *State) price(p *Place, n int) int {
	if s.omen("fome_de_inverno") {
		n = (n*3 + 1) / 2
	}
	if p.Held {
		n = (n*4 + 2) / 5 // they don't forget who stood in their streets
	}
	return n
}

// worth is what a village gives for a thing: less, the more it is worn.
func (s *State) worth(t *Thing) int {
	it := t.def()
	n := it.Price
	if b := item(baseID(t.Item)); b != nil {
		n = b.Price
	}
	if it.Kind == ItemStuff {
		return n / 3
	}
	if t.Max > 0 {
		n = n * (t.Max + 3*t.Dur) / (4 * t.Max)
	}
	return n / 4
}

const (
	innPrice   = 12
	soupPrice  = 5
	blessPrice = 10

	soupLife = 10

	woodPrice = 180 // a cartload of firewood for the top of the mountain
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
	if p.Frozen {
		return s.free(h, p, a, rng)
	}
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
		if !s.pass() {
			s.dusk(rng)
		}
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
	case "wood":
		if p.Wood || p.Def == townIDs[0] {
			return ruleErr("Daqui não sai mais lenha.")
		}
		if err := s.pay(s.price(p, woodPrice)); err != nil {
			return err
		}
		p.Wood = true
		s.Hold++
		s.emit(Event{Type: EvWood, Text: def.Name})
		s.note("%s mandou uma carroça de lenha para o alto. Fazia muito tempo que isso não acontecia.", def.Name)
		return nil
	case "buy":
		if s.full(&Thing{Item: a.Item}) {
			return ruleErr("O alforje está cheio.")
		}
		if !slices.Contains(always, a.Item) {
			i := slices.IndexFunc(p.Offers, func(o Offer) bool { return o.Item == a.Item && !o.Sold })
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
		i := s.inBag(a.UID)
		if i < 0 {
			i = s.ofKind(a.Item)
		}
		if i < 0 {
			return ruleErr("Isso não está no alforje.")
		}
		n := s.worth(s.Bag[i])
		if n == 0 || keeps(s.Bag[i].Item) {
			return ruleErr("Ninguém aqui compra isso.")
		}
		s.take(i)
		s.Purse += n
		s.emit(Event{Type: EvGold, Amount: n})
		return nil
	case "mend":
		list := s.mendable()
		if a.All && a.Option == "uso" {
			// Only what somebody is wearing: what waits in the bag may be on its way to the market.
			list = slices.DeleteFunc(list, func(t *Thing) bool { return s.inBag(t.UID) >= 0 })
		}
		if !a.All {
			t := s.find(a.UID)
			if t == nil || !slices.Contains(list, t) {
				return ruleErr("Isso não precisa de conserto.")
			}
			list = []*Thing{t}
		}
		cost := 0
		for _, t := range list {
			cost += s.mendPrice(p, t)
		}
		if cost == 0 {
			return ruleErr("Está tudo inteiro.")
		}
		if err := s.pay(cost); err != nil {
			return err
		}
		for _, t := range list {
			t.Dur = t.Max
		}
		s.emit(Event{Type: EvMend, Hero: h.ID, Item: list[0].Item, Amount: list[0].Dur})
		return nil
	case "forge":
		if def.Forge == 0 {
			return ruleErr("Aqui não há forja.")
		}
		t := h.Weapon
		if a.UID != 0 {
			t = s.find(a.UID)
		}
		if t == nil || t.Max == 0 {
			return ruleErr("Escolha uma arma, um escudo ou um traje.")
		}
		if t.def().Plus {
			return ruleErr("Isso já passou pela forja.")
		}
		cost, spent := s.forgePrice(p, t)
		if s.Flags[flagBronze] > 0 {
			delete(s.Flags, flagBronze)
			spent = ""
		} else if err := s.pay(cost); err != nil {
			return err
		}
		if spent != "" {
			s.takeItem(spent)
		}
		was := t.Max
		t.Item += "+"
		t.Max = t.def().Dur
		t.Dur = min(t.Dur+t.Max-was, t.Max)
		s.emit(Event{Type: EvItem, Hero: h.ID, Item: t.Item})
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

// forgePrice is what a smith asks to make a thing better: what the company brought from the
// beasts pays for part of it, the best of it first.
func (s *State) forgePrice(p *Place, t *Thing) (gold int, spent string) {
	gold = s.price(p, townDefs[p.Def].Forge)
	best := 0
	for _, o := range s.Bag {
		if n := stuff(o.Item, t.def().Kind); n > best {
			best, spent = n, o.Item
		}
	}
	return max(gold-best, 5), spent
}

// free is what can be done in a village the ice took: fight whoever stands in it.
func (s *State) free(h *Hero, p *Place, a Action, rng *rand.Rand) error {
	if a.Do != "free" {
		return ruleErr("%s está congelada: ninguém atende.", townDefs[p.Def].Name)
	}
	if h.Done || s.Turn != h.ID {
		return ruleErr("Espere o turno de %s.", h.name())
	}
	s.startFight(h, &Fight{Town: p.ID, From: h.At}, p.Foes, p.HP, rng)
	return nil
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
	"carta_para_a_carvoaria": {ID: "carta_para_a_carvoaria", Name: "Carta para a Carvoaria", Text: "Levar a carta até a Carvoaria, ao norte, no Bosque de Cobre.",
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
	// Whoever asks says where it is: that much of the map opens.
	switch def.ID {
	case "carta_para_a_carvoaria":
		q.Place = s.Map.village(1).ID
	case "lenha_para_o_refugio":
		q.Place = s.Map.village(3).ID
	case "luz_para_os_perdidos":
		if i := slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Kind == KindFire && p.At.region() == def.Region }); i >= 0 {
			q.Place = s.Map.Places[i].ID
		}
	}
	if p := s.Map.place(q.Place); p != nil {
		s.revealAround(p.At, 0)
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
		if i := s.ofKind("fardo_de_lenha"); i >= 0 {
			one := s.take(i)
			if s.takeItem("fardo_de_lenha") {
				s.questDone("lenha_para_o_refugio", rng)
			} else {
				s.Bag = append(s.Bag, one)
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
		got = append(got, drawItem(rng, def.Draw, gear...))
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
