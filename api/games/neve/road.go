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
	flagCairn  = "monte"          // the old cairn told what it knew
	flagVigia  = "vigia"          // Oto handed over the watch's crossbow
)

// steps is how far a hero walks in a day.
func (s *State) steps(h *Hero) int {
	n := 4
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
	if h.is(Brumeiros) {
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

// ground is the steps a hex takes h today; h may be nil, for whoever it is.
func (s *State) ground(x Hex, h *Hero) int {
	switch t := s.Map.tile(x); {
	case t == Swamp && s.Flags[flagMist] > 0, t == Forest && h != nil && h.is(Galhados):
		return 1
	case t == Drift && s.frozen(x):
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
		return s.ground(x, h), p == nil || !p.blocks()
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
	// What anybody can do at any time, whoever's turn it is.
	switch a.Type {
	case "equip", "unequip", "drop":
		return s.dress(h, a)
	case "use":
		if a.Item == "kit_de_reparo" {
			return s.useKit(h, a)
		}
		return s.useItem(h, a, rng)
	case "town":
		return s.town(h, a, rng)
	case "row":
		return h.stand(a.Row)
	case "goal":
		x := Hex{a.X, a.Y}
		if !x.ok() || !s.Map.Seen[x.index()] || h.Goal != nil && *h.Goal == x {
			h.Goal = nil
		} else {
			h.Goal = &x
		}
		return nil
	case "leave":
		h.Busy = nil
		return nil
	}
	if h.Done {
		return ruleErr("%s já encerrou o turno de hoje.", h.name())
	}
	if s.Turn != h.ID {
		return ruleErr("Agora é o turno de %s.", s.hero(s.Turn).name())
	}
	switch a.Type {
	case "wait":
		return s.wait(h)
	case "end_day":
		return s.rest(h, a.All, rng)
	case "move":
		return s.move(h, Hex{a.X, a.Y}, a.With, rng)
	case "enter":
		p := s.Map.at(h.At)
		if p == nil {
			return ruleErr("Não há nada aqui.")
		}
		s.enter(h, p, rng)
		return nil
	}
	// The rest is the turn's one action. Inside a site, the first room's was enough for them all.
	if h.Acted && !(a.Type == "choose" && s.within(h)) {
		return ruleErr("%s já usou a ação deste turno.", h.name())
	}
	switch a.Type {
	case "ambush":
		h.Acted, h.Ambush = true, true
		return s.rest(h, false, rng)
	case "march":
		if h.Steps > 0 {
			return ruleErr("A marcha forçada é para quando os passos acabam.")
		}
		h.Acted = true
		r := &Roll{Kind: RollMarch, Hero: h.ID, Label: "Marcha forçada", Attr: Vig, Chance: h.chance(s, Vig)}
		r.Slots = throw(2, r.Chance, rng)
		s.roadPlay(h, r, rng)
		return nil
	case "choose":
		return s.choose(h, a, rng)
	}
	return ruleErr("Ação inválida.")
}

// undecided is whoever still has a roll waiting on the road: a friend may be taking a test.
func (s *State) undecided() *Hero {
	for _, o := range s.Heroes {
		if o.Roll != nil {
			return o
		}
	}
	return nil
}

// stand puts a hero in a row.
func (h *Hero) stand(row string) error {
	if row != "frente" && row != "tras" {
		return ruleErr("Escolha a fileira da frente ou a de trás.")
	}
	h.Back = row == "tras"
	return nil
}

// within says a hero is past the first room of a site.
func (s *State) within(h *Hero) bool {
	if h.Busy == nil || h.Busy.Kind != KindSite {
		return false
	}
	p := s.Map.place(h.Busy.Place)
	return p != nil && p.Room > 0
}

// wait lets everyone else go first.
func (s *State) wait(h *Hero) error {
	i := slices.Index(s.Queue, h.ID)
	if !slices.ContainsFunc(s.Queue[i+1:], func(id string) bool { return !s.hero(id).Done }) {
		return ruleErr("%s é quem falta hoje.", h.name())
	}
	if o := s.undecided(); o != nil {
		return ruleErr("%s ainda tem uma rolagem para decidir.", o.name())
	}
	s.Queue = append(slices.Delete(s.Queue, i, i+1), h.ID)
	s.pass()
	return nil
}

// rest ends a hero's turn; all, the turns of everyone of the same person. Whoever still had
// their action spends what is left of the day on a good camp. After the last one comes the turn
// of the ice.
func (s *State) rest(h *Hero, all bool, rng *rand.Rand) error {
	list := []*Hero{h}
	if all {
		list = nil
		for _, o := range s.Heroes {
			if o.Owner == h.Owner && !o.Done {
				list = append(list, o)
			}
		}
	}
	if o := s.undecided(); o != nil {
		return ruleErr("%s ainda tem uma rolagem para decidir.", o.name())
	}
	for _, o := range list {
		o.Done, o.Busy, o.Camped = true, nil, !o.Acted
	}
	if !s.pass() {
		s.dusk(rng)
	}
	return nil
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
				if c := s.ground(x, o); c <= o.Steps {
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
		s.step(h, x, s.ground(x, h))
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
	if h.Goal != nil && *h.Goal == h.At {
		h.Goal = nil
	}
	p := s.Map.at(h.At)
	if p == nil || p.Frozen || p.Kind != KindTown && p.Kind != KindFire {
		return
	}
	s.Haven = p.At
	if p.Visited {
		s.deliver(p, rng)
		return
	}
	p.Visited = true
	if p.Def == townIDs[2] {
		s.rumor()
	}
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
	if p.Kind == KindTower {
		s.tell("gaveta")
	}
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
		if h.Acted {
			return ruleErr("Emboscar gasta a ação do turno, e a de %s já foi usada.", h.name())
		}
		h.Acted = true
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
		s.back(rng)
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
		s.emit(Event{Type: EvGold, Amount: -ferryToll})
		s.note("O Barqueiro contou as moedas e deu passagem.")
		s.tell("sino")
		s.back(rng)
		return nil
	}
	return ruleErr("Ação inválida.")
}

func (s *State) ambushChance(h *Hero) int {
	c := h.chance(s, Des)
	if h.is(ClassHunter) {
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
			return !p.Frozen, false
		}
	}
	return h.Rested == "inn", false
}

// warm says the night's cold doesn't reach a hero, even out in the open.
func (s *State) warm(h *Hero) bool {
	return h.wears("capa_de_la") || h.wears("cachecol_listrado") || s.Flags[flagBeam] > 0 || s.Flags[flagVigil] > 0
}

// back is the company on the road again, after whatever stopped it: the night may have brought
// more than one thing.
func (s *State) back(rng *rand.Rand) {
	s.Meeting, s.Fight, s.Loot, s.Phase = nil, nil, nil, PhaseRoad
	s.next(rng)
}

// dusk is the end of a day: everyone sleeps, and then it is the ice's turn.
func (s *State) dusk(rng *rand.Rand) {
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
		cold := s.frozen(h.At)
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
			s.heal(h, h.maxHP()*s.sleep(h)/100, "")
			s.addBrasa(h, s.embers(h))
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
		if h.Goat > 0 {
			h.Goat--
		}
		s.reveal(h)
	}
	s.next(rng)
	s.morning()
}

// sleep is how much of their life a night on the road gives back, in percent; embers, how many
// Brasas.
func (s *State) sleep(h *Hero) int {
	pct := 15
	if s.frozen(h.At) {
		pct = 10
	}
	if h.Camped {
		pct += 12
	}
	return pct
}

func (s *State) embers(h *Hero) int {
	n := 0
	if slices.ContainsFunc(s.Heroes, func(o *Hero) bool { return o.ID != h.ID && o.Rested != "inn" && dist(o.At, h.At) <= 1 }) {
		n++
	}
	if h.wears("pederneira") {
		n++
	}
	if h.Camped {
		n++
	}
	return n
}

// dawn moves the calendar one day on: the ice has its turn.
func (s *State) dawn(rng *rand.Rand) {
	s.Day++
	s.Map.Fires = nil
	delete(s.Flags, flagVigil)
	s.iceTurn(rng)
	if s.Phase != PhaseOver {
		s.emit(Event{Type: EvDay, Amount: s.Day})
	}
}

// loseDays is time that passes without the company moving.
func (s *State) loseDays(n int, rng *rand.Rand) {
	if n <= 0 {
		return
	}
	s.Stats.DaysLost += n
	s.emit(Event{Type: EvDaysLost, Amount: n})
	was := slices.Clone(s.Due)
	for range n {
		if s.Phase != PhaseOver {
			s.dawn(rng)
		}
	}
	// Whoever is laid up is out of sight: only the ice at a village's door doesn't wait.
	s.Due = slices.DeleteFunc(s.Due, func(id int) bool { return !slices.Contains(was, id) && s.Map.place(id).Kind != KindTown })
	// A new day for everyone, for whoever had already ended theirs too.
	for _, h := range s.Heroes {
		if h.Roll != nil && h.Roll.Kind == RollMarch {
			h.Roll = nil
		}
	}
	if s.Phase != PhaseOver {
		s.morning()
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

// light starts a fire for the night; false when there is already one there.
func (s *State) light(at Hex) bool {
	if slices.Contains(s.Map.Fires, at) {
		return false
	}
	s.Map.Fires = append(s.Map.Fires, at)
	return true
}

// ---- Things ----

func clampHero(h *Hero) {
	h.HP = min(h.HP, h.maxHP())
	h.Brasa = min(h.Brasa, h.maxBrasa())
}

// puts dresses a hero in something; what was there goes to the bag.
func (s *State) puts(h *Hero, t *Thing, slot int) error {
	var at **Thing
	switch it := t.def(); it.Kind {
	case ItemWeapon:
		at = &h.Weapon
	case ItemShield:
		at = &h.Shield
	case ItemOutfit:
		at = &h.Outfit
	case ItemTrinket:
		if slot < 0 || slot > 1 {
			return ruleErr("Escolha um dos dois lugares de acessório.")
		}
		at = &h.Trinkets[slot]
	default:
		return ruleErr("%s não é de vestir.", it.Name)
	}
	if *at != nil && (*at).Item != fists.ID {
		s.Bag = append(s.Bag, *at)
	}
	*at = t
	clampHero(h)
	return nil
}

// keeps says a thing can't be dropped: a relic, or an errand's load.
func keeps(id string) bool { return isRelic(id) || item(id).Kind == ItemCargo }

func (s *State) dress(h *Hero, a Action) error {
	if a.Type == "unequip" {
		at := h.slot(a.UID)
		if at == nil {
			return ruleErr("Não há nada aí.")
		}
		if at == &h.Weapon {
			return ruleErr("Ninguém sai desarmado.")
		}
		if s.full(*at) {
			return ruleErr("O alforje está cheio.")
		}
		s.Bag = append(s.Bag, *at)
		*at = nil
		clampHero(h)
		return nil
	}
	i := s.inBag(a.UID)
	if i < 0 {
		i = s.ofKind(a.Item)
	}
	if i < 0 {
		return ruleErr("Isso não está no alforje.")
	}
	if a.Type == "drop" {
		if keeps(s.Bag[i].Item) {
			return ruleErr("Isso não se larga na estrada.")
		}
		s.take(i)
		return nil
	}
	return s.puts(h, s.take(i), a.Index)
}

// useKit mends something with a Kit de Reparo. On the road it is the turn's action.
func (s *State) useKit(h *Hero, a Action) error {
	t := s.find(a.UID)
	if t == nil || t.Max == 0 {
		return ruleErr("Escolha uma arma, um escudo ou um traje.")
	}
	if t.Dur >= t.Max {
		return ruleErr("%s está inteiro.", t.def().Name)
	}
	if h.Done || s.Turn != h.ID || h.Acted {
		return ruleErr("O kit gasta a ação do turno, e a de %s não está livre.", h.name())
	}
	if !s.takeItem("kit_de_reparo") {
		return ruleErr("Não há Kit de Reparo no alforje.")
	}
	h.Acted = true
	t.Dur += kit(t)
	s.emit(Event{Type: EvMend, Hero: h.ID, Item: t.Item, Amount: t.Dur})
	return nil
}

// nearestTown is the closest village the company has been to; nil when there is none.
func (s *State) nearestTown(at Hex) *Place {
	var best *Place
	for i := range s.Map.Places {
		if p := &s.Map.Places[i]; p.Kind == KindTown && p.Visited && !p.Frozen && (best == nil || dist(p.At, at) < dist(best.At, at)) {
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
		return slices.ContainsFunc(who.arm().Abilities[:], func(ab Ability) bool { return ab.Power > 0 && ab.Magic == magic })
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

func (s *State) applyLoot(user string, host bool, a Action, rng *rand.Rand) error {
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
			if s.full(it.Thing) {
				return ruleErr("O alforje está cheio: largue algo primeiro.")
			}
			s.Bag = append(s.Bag, it.Thing)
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
		slot, held := 0, s.places()
		if a.Option == "1" {
			slot = 1
		}
		if err := s.puts(h, it.Thing, slot); err != nil {
			return err
		}
		if s.places() > max(held, BagSize) {
			return ruleErr("O alforje está cheio para o que %s tiraria: largue algo primeiro.", h.name())
		}
		it.By = h.ID
		return nil
	case "drop":
		i := s.inBag(a.UID)
		if i < 0 {
			i = s.ofKind(a.Item)
		}
		if i < 0 {
			return ruleErr("Isso não está no alforje.")
		}
		if keeps(s.Bag[i].Item) {
			return ruleErr("Isso não se larga na estrada.")
		}
		s.take(i)
		return nil
	case "scrap":
		// What nobody wants of the enemy's gear, for its worth as metal and cloth: only the very
		// things that were on whoever's screen as unwanted.
		n := 0
		for _, i := range a.Slots {
			if i < 0 || i >= len(l.Items) {
				continue
			}
			it := &l.Items[i]
			if it.By != "" || l.One || it.Max == 0 || keeps(it.Item) {
				continue
			}
			it.By = "ouro"
			n += max(s.worth(it.Thing)/2, 1)
		}
		if n == 0 {
			return ruleErr("Não há nada para desmanchar.")
		}
		s.Purse += n
		s.emit(Event{Type: EvGold, Amount: n})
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
				if it := &l.Items[i]; it.By == "" && !s.full(it.Thing) {
					s.Bag = append(s.Bag, it.Thing)
					it.By = "alforje"
				}
			}
		}
		s.back(rng)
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
