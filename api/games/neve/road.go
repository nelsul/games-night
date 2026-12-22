package neve

import (
	"math/rand/v2"
	"slices"
	"strings"
)

// Lasting effects of blessings and events (State.Flags).
const (
	flagBaker  = "mao_de_padeiro" // every cure is worth 20% more
	flagCord   = "cordao"         // each hero's first action in a fight has +10%
	flagMist   = "ler_a_bruma"    // see one hex farther, and marsh costs 1
	flagBeam   = "lugar_na_viga"  // cold nights take no Brasa
	flagFerry  = "historia"       // the ferryman starts with 20 less life
	flagWind   = "vento"          // the Invernia's first move is held back
	flagOre    = "minerio"        // the ore Mestre Ferrão wants
	flagBronze = "veio_de_bronze" // the next work at a forge is free
	flagVigil  = "vigilia"        // tonight's cold takes nothing
	flagTicao  = "ticao"          // Baltazar's sword was handed over
	flagTobias = "tobias"         // and Tobias' bell
)

// steps is how far a hero walks in a day.
func (s *State) steps(h *Hero) int {
	n := 4
	if h.ID == Isolda {
		n++
	}
	if h.wears("botas_ferradas") {
		n++
	}
	if h.Goat > 0 {
		n++
	}
	if s.omen("vento_cortante") {
		n--
	}
	return n
}

// sight is how far a hero sees.
func (s *State) sight(h *Hero) int {
	if s.omen("noite_comprida") {
		return 1
	}
	n := 2
	if h.ID == Coruja {
		n++
	}
	if h.wears("luneta_de_latao") {
		n++
	}
	if s.Flags[flagMist] > 0 {
		n++
	}
	return n
}

func (s *State) reveal(h *Hero) { s.revealAround(h.At, s.sight(h)) }

func (s *State) revealAround(at Hex, r int) {
	for i := range s.Map.Seen {
		if !s.Map.Seen[i] && dist(at, hexAt(i)) <= r {
			s.Map.Seen[i] = true
		}
	}
}

// ground is the steps a hex takes today.
func (s *State) ground(h Hex) int {
	switch t := s.Map.tile(h); {
	case t == Swamp && s.Flags[flagMist] > 0:
		return 1
	case t == Drift && s.snowing():
		return 3
	default:
		return terrainCost(t)
	}
}

// ways is where a hero could go: over what was revealed, and never past creatures.
func (s *State) ways(h *Hero) (total, prev [Cols * Rows]int) {
	return walk(h.At, func(x Hex) (int, bool) {
		if !s.Map.Seen[x.index()] {
			return -1, false
		}
		p := s.Map.at(x)
		return s.ground(x), p == nil || !p.blocks()
	})
}

func (s *State) applyRoad(h *Hero, a Action, rng *rand.Rand) error {
	if h.Roll != nil {
		if a.Type != "reignite" {
			return ruleErr("Primeiro decida o que fazer com os slots que falharam.")
		}
		r := h.Roll
		if err := s.reignite(h, r, a.Slots); err != nil {
			return err
		}
		h.Roll = nil
		s.roadResolve(h, r, rng)
		return nil
	}
	switch a.Type {
	case "equip", "unequip", "drop":
		return s.dress(h, a)
	case "use":
		return s.useItem(h, a, rng)
	case "town":
		return s.town(h, a, rng)
	case "wake":
		switch {
		case !h.Done:
			return ruleErr("%s já está de pé.", h.name())
		case h.Rested == "inn":
			return ruleErr("%s já está dormindo na estalagem.", h.name())
		case h.Rested != "":
			return ruleErr("%s vai passar a noite em vigília.", h.name())
		}
		h.Done = false
		return nil
	case "end_day":
		list := []*Hero{h}
		if a.All {
			list = nil
			for _, o := range s.Heroes {
				if o.Owner == h.Owner && !o.Done {
					list = append(list, o)
				}
			}
		}
		for _, o := range list {
			if o.Roll != nil {
				return ruleErr("%s ainda tem uma rolagem para decidir.", o.name())
			}
			o.Done, o.Busy = true, nil
		}
		s.dusk(rng)
		return nil
	case "leave":
		h.Busy = nil
		return nil
	}
	if h.Done {
		return ruleErr("%s já encerrou o dia.", h.name())
	}
	switch a.Type {
	case "move":
		return s.move(h, Hex{a.X, a.Y}, a.With, rng)
	case "march":
		if h.Marched {
			return ruleErr("%s já fez a marcha forçada hoje.", h.name())
		}
		if h.Steps > 0 {
			return ruleErr("A marcha forçada é para quando os passos acabam.")
		}
		h.Marched = true
		r := &Roll{Kind: RollMarch, Hero: h.ID, Label: "Marcha forçada", Attr: Vig, Chance: h.chance(s, Vig)}
		r.Slots = throw(2, r.Chance, rng)
		s.roadPlay(h, r, rng)
		return nil
	case "enter":
		p := s.Map.at(h.At)
		if p == nil {
			return ruleErr("Não há nada aqui.")
		}
		s.enter(h, p, rng)
		return nil
	case "choose":
		return s.choose(h, a, rng)
	}
	return ruleErr("Ação inválida.")
}

func (s *State) roadPlay(h *Hero, r *Roll, rng *rand.Rand) {
	if s.begin(h, r) {
		h.Roll = r
		return
	}
	s.roadResolve(h, r, rng)
}

func (s *State) roadResolve(h *Hero, r *Roll, rng *rand.Rand) {
	s.settleRoll(h, r)
	switch r.Kind {
	case RollMarch:
		if n := r.hits(); n > 0 {
			h.Steps += n
		} else {
			s.scrape(h, 3)
		}
	case RollChoice:
		s.choiceResolve(h, r, rng)
	}
}

// scrape is life lost on the road: it never brings anyone down.
func (s *State) scrape(h *Hero, n int) {
	n = min(n, h.HP-1)
	if n > 0 {
		h.HP -= n
		s.emit(Event{Type: EvBurn, Hero: h.ID, Amount: n, HP: h.HP})
	}
}

// move walks a hero to a hex. with brings the player's other heroes along, as far as each
// of them can still go; before creatures, they stop a hex short.
func (s *State) move(h *Hero, to Hex, with bool, rng *rand.Rand) error {
	if !to.ok() || !s.Map.Seen[to.index()] {
		return ruleErr("Ninguém viu esse lugar ainda.")
	}
	if to == h.At {
		return ruleErr("%s já está aí.", h.name())
	}
	total, prev := s.ways(h)
	n := total[to.index()]
	if n >= far {
		return ruleErr("Não há caminho até lá.")
	}
	if n > h.Steps {
		if n-h.Steps == 1 {
			return ruleErr("Falta 1 passo para chegar lá.")
		}
		return ruleErr("Faltam %d passos para chegar lá.", n-h.Steps)
	}
	way := route(to, prev)
	last := h.At
	if len(way) > 1 {
		last = way[len(way)-2]
	}
	p := s.Map.at(to)
	foes := p != nil && p.blocks()
	if with {
		meet := to
		if foes {
			meet = last
		}
		for _, o := range s.Heroes {
			if o == h || o.Owner != h.Owner || o.Done || o.Roll != nil || o.At == meet {
				continue
			}
			ot, op := s.ways(o)
			if ot[meet.index()] >= far {
				continue
			}
			for _, x := range route(meet, op) {
				if c := s.ground(x); c <= o.Steps {
					s.step(o, x, c)
				} else {
					break
				}
			}
			if o.At == meet {
				s.arrive(o, rng)
			}
		}
	}
	h.Busy = nil
	for _, x := range way {
		s.step(h, x, s.ground(x))
	}
	if foes {
		s.meet(h, p, last, false)
		return nil
	}
	s.arrive(h, rng)
	if p != nil {
		s.enter(h, p, rng)
	}
	return nil
}

func (s *State) step(h *Hero, to Hex, cost int) {
	h.At = to
	h.Steps -= cost
	h.Busy = nil
	s.reveal(h)
	s.Stats.Farthest = max(s.Stats.Farthest, to.Y)
	s.emit(Event{Type: EvMove, Hero: h.ID, X: to.X, Y: to.Y})
}

// arrive is a hero reaching a village or a campfire: the company knows it from now on.
func (s *State) arrive(h *Hero, rng *rand.Rand) {
	p := s.Map.at(h.At)
	if p == nil || p.Kind != KindTown && p.Kind != KindFire {
		return
	}
	s.Haven = p.At
	if p.Visited {
		s.deliver(p, rng)
		return
	}
	p.Visited = true
	if p.Kind == KindTown {
		to := map[string]string{"carvoaria": "à", "refugio_do_passo": "ao"}[p.Def]
		if to == "" {
			to = "a"
		}
		s.note("A comitiva chegou %s %s.", to, townDefs[p.Def].Name)
	}
	s.deliver(p, rng)
}

// meet stops everything: a hero is face to face with a group.
func (s *State) meet(h *Hero, p *Place, from Hex, stuck bool) {
	s.Meeting = &Meeting{Hero: h.ID, Place: p.ID, From: from, Stuck: stuck}
	s.Phase = PhaseMeet
}

const ferryToll = 120

func (s *State) applyMeet(h *Hero, a Action, rng *rand.Rand) error {
	m := s.Meeting
	if h.ID != m.Hero {
		return ruleErr("Quem decide é %s, que chegou primeiro.", s.hero(m.Hero).name())
	}
	p := s.Map.place(m.Place)
	start := func(first string) {
		s.startFight(h, &Fight{Place: p.ID, From: m.From, First: first, Boost: first == "herois"}, p.Foes, p.HP, rng)
	}
	if h.Roll != nil {
		if a.Type != "reignite" {
			return ruleErr("Primeiro decida o que fazer com os slots que falharam.")
		}
		r := h.Roll
		if err := s.reignite(h, r, a.Slots); err != nil {
			return err
		}
		h.Roll = nil
		s.ambushed(h, r, start)
		return nil
	}
	if a.Type != "engage" {
		return ruleErr("Decida primeiro: lutar, emboscar ou recuar.")
	}
	switch a.How {
	case "fight":
		start("")
		return nil
	case "ambush":
		if m.Stuck {
			return ruleErr("Não dá para emboscar quem já encontrou vocês.")
		}
		r := &Roll{Kind: RollAmbush, Hero: h.ID, Label: "Emboscar", Attr: Des, Chance: s.ambushChance(h), Need: 2}
		r.Slots = throw(3, r.Chance, rng)
		if s.begin(h, r) {
			h.Roll = r
			return nil
		}
		s.ambushed(h, r, start)
		return nil
	case "retreat":
		if m.Stuck {
			return ruleErr("Não dá para recuar.")
		}
		h.At, h.Steps = m.From, 0
		s.Meeting, s.Phase = nil, PhaseRoad
		return nil
	case "pay":
		if p.Def != gateIDs[2] {
			return ruleErr("Aqui não se paga passagem.")
		}
		if s.Purse < ferryToll {
			return ruleErr("A travessia custa %d de ouro.", ferryToll)
		}
		s.Purse -= ferryToll
		s.Stats.Paid = true
		p.Gone = true
		s.Meeting, s.Phase = nil, PhaseRoad
		s.emit(Event{Type: EvGold, Amount: -ferryToll})
		s.note("O Barqueiro contou as moedas e deu passagem.")
		return nil
	}
	return ruleErr("Ação inválida.")
}

func (s *State) ambushChance(h *Hero) int {
	c := h.chance(s, Des)
	if h.ID == Coruja {
		c += 15
	}
	if h.wears("guizo_de_gato") {
		c += 15
	}
	return clampChance(c)
}

func (s *State) ambushed(h *Hero, r *Roll, start func(string)) {
	s.settleRoll(h, r)
	if r.hits() >= r.Need {
		start("herois")
	} else {
		start("inimigos")
	}
}

// ---- The day ----

// shelter says a hero sleeps out of the cold; fire, that there is one to sleep by.
func (s *State) shelter(h *Hero) (shelter, fire bool) {
	for _, f := range s.Map.Fires {
		if dist(f, h.At) <= 1 {
			return true, true
		}
	}
	if p := s.Map.at(h.At); p != nil {
		switch p.Kind {
		case KindFire:
			return true, true
		case KindTown:
			return true, false
		}
	}
	return h.Rested == "inn", false
}

// warm says the night's cold doesn't reach a hero, even out in the open.
func (s *State) warm(h *Hero) bool {
	return h.wears("capa_de_la") || h.wears("cachecol_listrado") || s.Flags[flagBeam] > 0 || s.Flags[flagVigil] > 0
}

// dusk turns the day once everyone has camped.
func (s *State) dusk(rng *rand.Rand) {
	for _, h := range s.Heroes {
		if !h.Done {
			return
		}
	}
	cold := s.snowing()
	pct := 15
	if sea := s.season(s.Day); sea == SeasonFrost || sea == SeasonSnow {
		pct = 10
	}
	together := true
	for i, h := range s.Heroes {
		for _, o := range s.Heroes[i+1:] {
			together = together && dist(h.At, o.At) <= 1
		}
		p := s.Map.at(h.At)
		together = together && h.Rested != "inn" && (p == nil || p.Kind != KindTown)
	}
	if together {
		s.Stats.Camps++
	}
	for _, h := range s.Heroes {
		shelter, fire := s.shelter(h)
		switch {
		case h.Rested == "inn":
		case fire:
			s.addBrasa(h, h.maxBrasa())
			s.heal(h, h.maxHP()*30/100, "")
			if p := s.Map.at(h.At); p != nil && p.Kind == KindFire && p.At.region() == 2 {
				s.questDone("luz_para_os_perdidos", rng)
			}
		default:
			s.heal(h, h.maxHP()*pct/100, "")
			for _, o := range s.Heroes {
				if o != h && o.Rested != "inn" && dist(o.At, h.At) <= 1 {
					s.addBrasa(h, 1)
					break
				}
			}
			if h.wears("pederneira") {
				s.addBrasa(h, 1)
			}
		}
		for _, st := range h.Status {
			if st.ID == StPoison {
				s.scrape(h, st.N)
			}
		}
		if cold && !shelter && !s.warm(h) {
			if s.takeBrasa(h) {
				s.emit(Event{Type: EvCold, Hero: h.ID})
			} else {
				s.emit(Event{Type: EvCold, Hero: h.ID, Amount: 4})
				s.scrape(h, 4)
			}
		}
	}
	s.dawn(rng)
	if s.Phase == PhaseOver {
		return
	}
	for _, h := range s.Heroes {
		h.Done, h.Marched, h.Rested = false, false, ""
		if h.Goat > 0 {
			h.Goat--
		}
		h.Steps = s.steps(h)
		s.reveal(h)
	}
	s.caught()
}

// dawn moves the calendar one day on.
func (s *State) dawn(rng *rand.Rand) {
	before := s.season(s.Day)
	s.Day++
	s.Map.Fires = nil
	delete(s.Flags, flagVigil)
	if s.Day > s.level().Close {
		s.Day = s.level().Close
		s.finish(false)
		return
	}
	s.emit(Event{Type: EvDay, Amount: s.Day})
	if now := s.season(s.Day); now != before {
		if now == SeasonSnow {
			s.emit(Event{Type: EvSnow})
			s.note("Caiu a primeira neve.")
		} else {
			s.emit(Event{Type: EvSeason, Text: now})
		}
	}
	for i := range s.Omens {
		if o := &s.Omens[i]; o.Awake && !o.Down {
			s.prowl(o)
		}
	}
	for i := range s.Omens {
		if o := &s.Omens[i]; !o.Awake && o.Day <= s.Day {
			s.wakeOmen(o, rng)
		}
	}
}

// loseDays is time that passes without the company moving.
func (s *State) loseDays(n int, rng *rand.Rand) {
	if n <= 0 {
		return
	}
	s.Stats.DaysLost += n
	s.emit(Event{Type: EvDaysLost, Amount: n})
	for range n {
		if s.Phase != PhaseOver {
			s.dawn(rng)
		}
	}
	// A new day for everyone, for whoever had already camped too.
	for _, h := range s.Heroes {
		if h.Roll != nil && h.Roll.Kind == RollMarch {
			h.Roll = nil
		}
		h.Done, h.Marched, h.Rested, h.Steps = false, false, "", s.steps(h)
	}
}

// wakeOmen lets a creature of winter loose in the region of whoever is farthest north.
func (s *State) wakeOmen(o *Omen, rng *rand.Rand) {
	o.Awake = true
	def := omenDef(o.Def)
	s.emit(Event{Type: EvOmen, Text: def.Name})
	s.note("Presságio: %s.", def.Name)
	north := s.Heroes[0]
	for _, h := range s.Heroes {
		if h.At.Y > north.At.Y {
			north = h
		}
	}
	reach, _ := s.prowlWays(north.At)
	for _, space := range []int{4, 3, 2} {
		var list []Hex
		for i := range s.Map.Tiles {
			x := hexAt(i)
			if x.region() != north.At.region() || reach[i] >= far || s.Map.at(x) != nil {
				continue
			}
			if !slices.ContainsFunc(s.Heroes, func(h *Hero) bool { return dist(h.At, x) < space }) {
				list = append(list, x)
			}
		}
		if len(list) > 0 {
			o.Place = s.Map.add(Place{Kind: KindOmen, Home: north.At.region(), At: list[rng.IntN(len(list))], Def: o.Def, Foes: []string{def.Foe}}).ID
			s.Map.Seen[s.Map.place(o.Place).At.index()] = true
			return
		}
	}
	o.Down = true // no room for it anywhere: it passes by
}

// prowlWays is where winter's creatures can go: any open ground, but not past other
// creatures, nor into villages and campfires.
func (s *State) prowlWays(from Hex) (total, prev [Cols * Rows]int) {
	return walk(from, func(x Hex) (int, bool) {
		if terrainCost(s.Map.tile(x)) < 0 {
			return -1, false
		}
		return 1, s.Map.at(x) == nil
	})
}

// prowl moves an omen's creature two hexes toward the nearest hero, stopping next to them.
func (s *State) prowl(o *Omen) {
	p := s.Map.place(o.Place)
	if p == nil || p.Gone {
		return
	}
	total, prev := s.prowlWays(p.At)
	var prey *Hero
	for _, h := range s.Heroes {
		if d := total[h.At.index()]; d < far && (prey == nil || d < total[prey.At.index()]) {
			prey = h
		}
	}
	if prey == nil {
		return
	}
	way := route(prey.At, prev)
	for i, x := range way {
		if i >= 2 || i == len(way)-1 || s.Map.at(x) != nil {
			break
		}
		p.At = x
	}
	s.Map.Seen[p.At.index()] = true
}

// light starts a fire for the night; false when there is already one there.
func (s *State) light(at Hex) bool {
	if slices.Contains(s.Map.Fires, at) {
		return false
	}
	s.Map.Fires = append(s.Map.Fires, at)
	return true
}

// caught is an omen's creature falling on a hero it woke up next to, out on the road.
func (s *State) caught() {
	if s.Phase != PhaseRoad {
		return
	}
	for _, o := range s.Omens {
		p := s.Map.place(o.Place)
		if !o.Awake || o.Down || p == nil || p.Gone {
			continue
		}
		for _, h := range s.Heroes {
			if safe, _ := s.shelter(h); !safe && dist(p.At, h.At) <= 1 && h.At != p.At {
				s.meet(h, p, h.At, true)
				return
			}
		}
	}
}

// ---- Things ----

// give puts something in the bag. A gift always fits, even past its sixteen places.
func (s *State) give(id string) {
	s.Bag = append(s.Bag, id)
	s.emit(Event{Type: EvItem, Item: id, Amount: 1})
}

func (s *State) takeItem(id string) bool {
	i := slices.Index(s.Bag, id)
	if i < 0 {
		return false
	}
	s.Bag = slices.Delete(s.Bag, i, i+1)
	return true
}

func clampHero(h *Hero) {
	h.HP = min(h.HP, h.maxHP())
	h.Brasa = min(h.Brasa, h.maxBrasa())
}

// wear puts something on a hero; what was there goes to the bag.
func (s *State) wear(h *Hero, id string, slot int) error {
	it := item(id)
	var old string
	switch it.Kind {
	case ItemWeapon:
		old, h.Weapon = h.Weapon, id
	case ItemOutfit:
		old, h.Outfit = h.Outfit, id
	case ItemTrinket:
		if slot < 0 || slot > 1 {
			return ruleErr("Escolha um dos dois lugares de acessório.")
		}
		old, h.Trinkets[slot] = h.Trinkets[slot], id
	default:
		return ruleErr("%s não é de vestir.", it.Name)
	}
	if old != "" {
		s.Bag = append(s.Bag, old)
	}
	clampHero(h)
	return nil
}

// keeps says a thing can't be dropped: a relic, or an errand's load.
func keeps(id string) bool { return isRelic(id) || item(id).Kind == ItemCargo }

func (s *State) dress(h *Hero, a Action) error {
	if a.Type == "unequip" {
		var from *string
		switch a.Do {
		case ItemOutfit:
			from = &h.Outfit
		case ItemTrinket:
			if a.Index < 0 || a.Index > 1 {
				return ruleErr("Escolha um dos dois lugares de acessório.")
			}
			from = &h.Trinkets[a.Index]
		default:
			return ruleErr("Ninguém sai desarmado.")
		}
		if *from == "" {
			return ruleErr("Não há nada aí.")
		}
		if len(s.Bag) >= BagSize {
			return ruleErr("O alforje está cheio.")
		}
		s.Bag = append(s.Bag, *from)
		*from = ""
		clampHero(h)
		return nil
	}
	if !s.takeItem(a.Item) {
		return ruleErr("Isso não está no alforje.")
	}
	if a.Type == "drop" {
		if keeps(a.Item) {
			return ruleErr("Isso não se larga na estrada.")
		}
		return nil
	}
	return s.wear(h, a.Item, a.Index)
}

// nearestTown is the closest village the company has been to; nil when there is none.
func (s *State) nearestTown(at Hex) *Place {
	var best *Place
	for i := range s.Map.Places {
		if p := &s.Map.Places[i]; p.Kind == KindTown && p.Visited && (best == nil || dist(p.At, at) < dist(best.At, at)) {
			best = p
		}
	}
	return best
}

// wasted says why h using a consumable on who would change nothing; "" when it does something.
func (s *State) wasted(h, who *Hero, id string) string {
	heal := func() string {
		switch {
		case who.HP >= who.maxHP():
			return who.name() + " já está com a vida cheia."
		case s.mended(who, 1) == 0:
			return "Ninguém consegue curar até a próxima rodada."
		}
		return ""
	}
	has := func(ids ...string) bool {
		return slices.ContainsFunc(ids, func(id string) bool { return hasStatus(who.Status, id) })
	}
	strikes := func(magic bool) bool {
		return slices.ContainsFunc(item(who.Weapon).Abilities[:], func(ab Ability) bool { return ab.Power > 0 && ab.Magic == magic })
	}
	switch id {
	case "pao_de_viagem", "mel_de_urze":
		return heal()
	case "caldo_quente":
		if !has(StSlow) {
			return heal()
		}
	case "unguento_de_arnica":
		if !has(StBleed, StPoison) {
			return heal()
		}
	case "sal_bento":
		if !slices.ContainsFunc(who.Status, func(st Status) bool { return bad(st.ID) }) {
			return who.name() + " não tem nenhum estado ruim."
		}
	case "cha_de_casca":
		if who.Brasa >= who.maxBrasa() {
			return who.name() + " já está com as Brasas cheias."
		}
	case "pedra_de_amolar":
		if !strikes(false) {
			return "A arma de " + who.name() + " só faz magia: a pedra não ajuda."
		}
	case "giz_de_runas":
		if !strikes(true) {
			return "A arma de " + who.name() + " não faz magia: o giz não ajuda."
		}
	case "lenha_seca":
		if p := s.Map.at(h.At); p != nil && p.Kind == KindFire {
			return "Aqui já tem uma Fogueira."
		}
	case "pergaminho_do_vento_sul":
		for i, seen := range s.Map.Seen {
			if !seen && dist(h.At, hexAt(i)) <= southWind {
				return ""
			}
		}
		return "Não há névoa por perto para abrir."
	case "pergaminho_do_atalho":
		if p := s.nearestTown(h.At); p != nil && p.At == h.At {
			return h.name() + " já está numa vila."
		}
	}
	return ""
}

// southWind is how far the scroll of the same name opens the mist.
const southWind = 4

// useItem uses a consumable, on the road or in a fight. The caller ends the turn.
func (s *State) useItem(h *Hero, a Action, rng *rand.Rand) error {
	it := item(a.Item)
	if it == nil || it.Kind != ItemUse {
		return ruleErr("Isso não é de usar.")
	}
	fight := s.Fight != nil
	if !fight && needsFight(it.ID) {
		return ruleErr("%s só serve em combate.", it.Name)
	}
	if fight && needsRoad(it.ID) {
		return ruleErr("%s só serve fora de combate.", it.Name)
	}
	who := h
	if a.Ally != "" {
		if who = s.hero(a.Ally); who == nil || who.HP <= 0 || fight && !slices.Contains(s.Fight.Heroes, who.ID) {
			return ruleErr("Escolha um aliado de pé.")
		}
	}
	if !s.takeItem(it.ID) {
		return ruleErr("Não há %s no alforje.", it.Name)
	}
	if why := s.wasted(h, who, it.ID); why != "" {
		return ruleErr("%s", why)
	}
	s.emit(Event{Type: EvUse, Hero: who.ID, FromHero: h.ID, Item: it.ID})
	switch it.ID {
	case "pao_de_viagem":
		if fight {
			s.heal(who, 8, h.ID)
		} else {
			s.heal(who, 12, h.ID)
		}
	case "caldo_quente":
		s.heal(who, 15, h.ID)
		who.Status = drop(who.Status, StSlow)
	case "mel_de_urze":
		s.heal(who, 25, h.ID)
	case "cha_de_casca":
		s.addBrasa(who, 1)
	case "unguento_de_arnica":
		who.Status = drop(who.Status, StBleed, StPoison)
		s.heal(who, 5, h.ID)
	case "sal_bento":
		s.cleanseHero(who, 99)
	case "pedra_de_amolar":
		s.Fight.Whet[who.ID] += 2
	case "giz_de_runas":
		s.Fight.Runes[who.ID] += 2
	case "rojao_de_feira":
		for _, e := range s.foesUp() {
			s.wound(e, 10, h, false, false)
		}
	case "pergaminho_do_sono":
		e := s.foe(a.Target)
		if e == nil || !e.up() {
			return ruleErr("Escolha um inimigo.")
		}
		if e.def().Elite {
			return ruleErr("%s não dorme com isso.", e.def().Name)
		}
		if !e.stuns() {
			return ruleErr("%s já ficou Atordoado nesta luta.", e.def().Name)
		}
		s.afflictFoe(e, StStunned, 0)
	case "bomba_de_fumaca":
		for _, o := range s.standing() {
			s.leave(o)
		}
		s.settled(rng)
	case "lenha_seca":
		if !s.light(h.At) {
			return ruleErr("Já tem um fogo aceso aí esta noite.")
		}
	case "pergaminho_do_vento_sul":
		s.revealAround(h.At, southWind)
	case "pergaminho_do_atalho":
		best := s.nearestTown(h.At)
		if best == nil {
			return ruleErr("Nenhuma vila conhecida ainda.")
		}
		h.At, h.Busy = best.At, nil
		s.emit(Event{Type: EvMove, Hero: h.ID, X: h.At.X, Y: h.At.Y})
		s.arrive(h, rng)
	case "vela_benta":
		if s.Candles >= MaxCandles {
			return ruleErr("A comitiva não leva mais de %d Velas.", MaxCandles)
		}
		s.Candles++
	case "geleia_da_vo":
		who.Life += 2
		who.HP += 2
	}
	return nil
}

func (s *State) applyLoot(user string, host bool, a Action) error {
	l := s.Loot
	switch a.Type {
	case "take":
		if a.Index < 0 || a.Index >= len(l.Items) || l.Items[a.Index].By != "" {
			return ruleErr("Isso já foi guardado.")
		}
		if l.One && slices.ContainsFunc(l.Items, func(i LootItem) bool { return i.By != "" }) {
			return ruleErr("Só dá para levar um.")
		}
		it := &l.Items[a.Index]
		if a.Hero == "" {
			if len(s.Bag) >= BagSize {
				return ruleErr("O alforje está cheio: largue algo primeiro.")
			}
			s.Bag = append(s.Bag, it.Item)
			it.By = "alforje"
			return nil
		}
		h := s.hero(a.Hero)
		if h == nil {
			return ruleErr("Esse herói não está na comitiva.")
		}
		if !s.may(h, user, host) {
			return notYours(h)
		}
		slot, held := 0, len(s.Bag)
		if a.Option == "1" {
			slot = 1
		}
		if err := s.wear(h, it.Item, slot); err != nil {
			return err
		}
		if len(s.Bag) > max(held, BagSize) {
			return ruleErr("O alforje está cheio para o que %s tiraria: largue algo primeiro.", h.name())
		}
		it.By = h.ID
		return nil
	case "drop":
		if !s.takeItem(a.Item) {
			return ruleErr("Isso não está no alforje.")
		}
		if keeps(a.Item) {
			return ruleErr("Isso não se larga na estrada.")
		}
		return nil
	case "move_on":
		left := 0
		taken := false
		for _, it := range l.Items {
			if it.By == "" {
				left++
			} else {
				taken = true
			}
		}
		if l.One && !taken && left > 0 {
			return ruleErr("Escolha um dos dois para levar.")
		}
		if !l.One {
			for i := range l.Items {
				if it := &l.Items[i]; it.By == "" && len(s.Bag) < BagSize {
					s.Bag = append(s.Bag, it.Item)
					it.By = "alforje"
				}
			}
		}
		s.Loot = nil
		s.Phase = PhaseRoad
		return nil
	}
	return ruleErr("Primeiro dividam o que ficou da luta.")
}

func joinNames(list []string) string {
	if len(list) < 2 {
		return strings.Join(list, "")
	}
	return strings.Join(list[:len(list)-1], ", ") + " e " + list[len(list)-1]
}
