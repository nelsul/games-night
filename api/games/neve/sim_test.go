package neve

import (
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"math/rand/v2"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// The simulator plays whole journeys to keep the numbers honest: how often the company
// makes it, how long it takes, and whether any hero or item carries the rest.

type style int

const (
	careful  style = iota // Atento
	hurried               // Apressado
	careless              // Distraído
)

type run struct {
	t       testing.TB
	s       *State
	rng     *rand.Rand
	style   style
	acts    int
	shopped map[string]int // the day each village was last seen to
	seen    map[string]bool
	seconds float64
	rounds  []int // of common fights
	bosses  []int
	stops   int
	last    string // where the last fight was lost
	lost    map[string]int
}

const solo = "ana"

// do applies an action that has to be valid.
func (r *run) do(a Action) {
	r.t.Helper()
	fight, day := r.s.Fight, r.s.Day
	turn := r.s.Phase == PhaseFight && a.Type != "reignite"
	if err := Apply(r.s, solo, true, a, r.rng); err != nil {
		r.t.Fatalf("day %d, %s: %+v: %v", r.s.Day, r.s.Phase, a, err)
	}
	r.acts++
	if r.acts > 20000 {
		r.t.Fatalf("the journey never ends: day %d, phase %s", r.s.Day, r.s.Phase)
	}
	if turn {
		r.seconds += 10
	}
	if fight != nil && r.s.Fight == nil {
		foe := foes[fight.Foes[0].Def]
		n := len(fight.Foes)
		r.seconds += float64(3 * n * fight.Round)
		if foe.Guardian > 0 || foe.ID == "invernia" {
			r.bosses = append(r.bosses, fight.Round)
			r.seconds += 25
		} else {
			r.rounds = append(r.rounds, fight.Round)
			r.seconds += 15
		}
		if ev := r.s.Events; slices.ContainsFunc(ev[max(0, len(ev)-60):], func(e Event) bool { return e.Type == EvLost }) && len(r.s.foesNow()) == 0 {
			r.lost[foe.ID]++
		}
	}
	if r.s.Day != day {
		r.seconds += 36 * float64(r.s.Day-day)
	}
	for _, id := range r.s.Bag {
		r.seen[baseID(id)] = true
	}
	if r.s.Loot != nil {
		for _, it := range r.s.Loot.Items {
			r.seen[baseID(it.Item)] = true
		}
	}
}

// foesNow is who the company is fighting, if anyone.
func (s *State) foesNow() []*Foe {
	if s.Fight == nil {
		return nil
	}
	return s.Fight.Foes
}

func play(t testing.TB, seed uint64, st style, level string, heroes []string) *run {
	rng := rand.New(rand.NewPCG(seed, 2024))
	s, err := Setup([]string{solo}, Options{Difficulty: level})
	if err != nil {
		t.Fatal(err)
	}
	r := &run{t: t, s: s, rng: rng, style: st, shopped: map[string]int{}, seen: map[string]bool{}, lost: map[string]int{}, seconds: 120}
	if heroes == nil {
		for _, i := range rng.Perm(len(heroList))[:PartySize] {
			heroes = append(heroes, heroList[i].ID)
		}
	}
	for _, h := range heroes {
		r.do(Action{Type: "pick", Hero: h})
	}
	r.do(Action{Type: "depart"})
	for s.Phase != PhaseOver {
		if st == careless {
			r.anything()
			continue
		}
		switch s.Phase {
		case PhaseRoad:
			r.road()
		case PhaseMeet:
			r.meeting()
		case PhaseFight:
			r.fight()
		case PhaseLoot:
			r.loot()
		case PhaseBell:
			r.do(Action{Type: "ring", Hero: s.ringer().ID})
		}
	}
	r.seconds += 25 * float64(r.stops)
	return r
}

// ---- What things are worth to the simulated players ----

// expect is an ability's average damage against a creature.
func (s *State) expect(h *Hero, ab *Ability, e *Foe, chance int) float64 {
	total := 0.0
	for k := 1; k <= ab.Slots; k++ {
		p := atLeast(k, ab.Slots, chance) - atLeast(k+1, ab.Slots, chance)
		total += p * float64(min(s.blow(h, ab, e, k, false, false), e.HP))
	}
	return total
}

func gearWorth(h *Hero, id string) float64 {
	it := item(id)
	if it == nil {
		return 0
	}
	if it.Kind == ItemWeapon {
		best := 0.0
		for i := range it.Abilities {
			ab := &it.Abilities[i]
			c := float64(clampChance(h.Attr[it.Uses]+ab.Mod)) / 100
			v := float64(ab.Power) * c
			if ab.All {
				v *= 1.4
			}
			if ab.helps() {
				v = float64(ab.Heal) * c * 0.5
			}
			best = max(best, v+float64(min(ab.Pierce, 3))*0.4)
			if i == 1 && ab.helps() {
				best += 1.5
			}
		}
		return best * 3
	}
	v := float64(it.Armor)*5 + float64(it.Resist)*4 + float64(it.Life)*0.8 + float64(it.Hearth)*4
	for a, n := range it.Attr {
		w := 0.25
		if h.Weapon != "" && Attr(a) == item(h.Weapon).Uses {
			w = 0.9
		} else if Attr(a) == Pre {
			w = 0.4
		}
		v += float64(n) * w
	}
	if it.Text != "" && it.Kind == ItemTrinket {
		v += 3
	}
	return v
}

// dressUp puts on whatever in the bag is better than what someone wears.
func (r *run) dressUp() bool {
	s := r.s
	for _, id := range s.Bag {
		it := item(id)
		var who *Hero
		slot, gain := 0, 1.0
		for _, h := range s.Heroes {
			switch it.Kind {
			case ItemWeapon:
				if g := gearWorth(h, id) - gearWorth(h, h.Weapon); g > gain {
					who, gain = h, g
				}
			case ItemOutfit:
				if g := gearWorth(h, id) - gearWorth(h, h.Outfit); g > gain {
					who, gain = h, g
				}
			case ItemTrinket:
				for i := range h.Trinkets {
					if g := gearWorth(h, id) - gearWorth(h, h.Trinkets[i]); g > gain {
						who, slot, gain = h, i, g
					}
				}
			}
		}
		if who != nil {
			r.do(Action{Type: "equip", Hero: who.ID, Item: id, Index: slot})
			return true
		}
	}
	return false
}

// ---- The road ----

func (r *run) road() {
	s := r.s
	for _, h := range s.Heroes {
		if h.Roll != nil {
			r.mend(h)
			return
		}
		if h.Busy != nil {
			if h.Busy.Over || h.Done {
				r.do(Action{Type: "leave", Hero: h.ID})
			} else {
				r.decide(h)
			}
			return
		}
	}
	if r.dressUp() {
		return
	}
	if r.style == careful {
		for _, h := range s.Heroes {
			if p := s.Map.at(h.At); !h.Done && p != nil && p.Kind == KindTown && r.shop(h, p) {
				return
			}
		}
	}
	if r.eat() {
		return
	}
	goal := r.goal()
	if r.approach(goal) {
		return
	}
	// Nothing left to do today.
	var up *Hero
	for _, h := range s.Heroes {
		if !h.Done {
			up = h
		}
	}
	if up != nil {
		r.do(Action{Type: "end_day", Hero: up.ID, All: true})
	}
}

func (r *run) health() float64 {
	hp, full := 0, 0
	for _, h := range r.s.Heroes {
		hp += h.HP
		full += h.maxHP()
	}
	return float64(hp) / float64(full)
}

func (r *run) eat() bool {
	s := r.s
	for _, h := range s.Heroes {
		lack := h.maxHP() - h.HP
		if p := s.Map.at(h.At); p != nil && p.Kind == KindTown && r.style == careful {
			continue
		}
		for _, id := range []string{"pao_de_viagem", "unguento_de_arnica", "mel_de_urze"} {
			need := map[string]int{"pao_de_viagem": 12, "unguento_de_arnica": 6, "mel_de_urze": 24}[id]
			if id == "unguento_de_arnica" && !hasStatus(h.Status, StPoison) {
				continue
			}
			if lack >= need && h.HP*3 < h.maxHP()*2 && slices.Contains(s.Bag, id) {
				r.do(Action{Type: "use", Hero: h.ID, Item: id})
				return true
			}
		}
		if slices.Contains(s.Bag, "geleia_da_vo") {
			r.do(Action{Type: "use", Hero: h.ID, Item: "geleia_da_vo"})
			return true
		}
		if h.Brasa == 0 && slices.Contains(s.Bag, "cha_de_casca") {
			r.do(Action{Type: "use", Hero: h.ID, Item: "cha_de_casca"})
			return true
		}
	}
	return false
}

// toward is how far every hex is from a place, going around creatures.
func (r *run) toward(to Hex) [Cols * Rows]int {
	s := r.s
	total, _ := walk(to, func(x Hex) (int, bool) {
		p := s.Map.at(x)
		return s.ground(x), p == nil || !p.blocks()
	})
	return total
}

// goal is where the company is heading: the next gate, or something worth a detour.
func (r *run) goal() *Place {
	s := r.s
	var gate *Place
	for i := range s.Map.Places {
		p := &s.Map.Places[i]
		if (p.Kind == KindGate || p.Kind == KindTower) && !p.Gone && (gate == nil || p.At.Y < gate.At.Y) {
			gate = p
		}
	}
	lead := s.Heroes[0]
	// The way there may be held by a group: then the group is next.
	block := func(to *Place) *Place {
		_, prev := walk(lead.At, func(x Hex) (int, bool) {
			c := s.ground(x)
			if p := s.Map.at(x); p != nil && p.blocks() && x != to.At {
				if p.Kind != KindGroup && p.Kind != KindOmen {
					return -1, false
				}
				c += 8
			}
			return c, true
		})
		for _, x := range route(to.At, prev) {
			if p := s.Map.at(x); p != nil && p.blocks() {
				return p
			}
		}
		return to
	}
	if r.style == hurried {
		return block(gate)
	}
	from, to := r.toward(lead.At), r.toward(gate.At)
	direct := min(to[lead.At.index()], 60)
	left := s.level().Close - s.Day
	// Days the rest of the road needs, with room for fights and rest.
	need := (Rows-lead.At.Y)*13/10/4 + 2
	slack := left - need
	fit := r.health() > 0.7
	var best *Place
	value := 0.0
	for i := range s.Map.Places {
		p := &s.Map.Places[i]
		if p.Gone || !s.Map.Seen[p.At.index()] || p == gate || p.At.region() > gate.At.region() {
			continue
		}
		d := from[p.At.index()]
		if d >= far {
			continue
		}
		detour := max(d+min(to[p.At.index()], 60)-direct, 0)
		v := 0.0
		switch p.Kind {
		case KindMark:
			v = 7
		case KindSite:
			if fit {
				v = 6
			}
		case KindEvent:
			v = 3
		case KindChest:
			v = 5
		case KindTown:
			day, been := r.shopped[p.Def]
			if !been {
				v = 6
			} else if r.health() < 0.5 && day < s.Day && s.Purse >= 30 {
				v = 8
			}
		case KindFire:
			if r.health() < 0.6 && s.Heroes[0].At != p.At {
				v = 5
			}
		case KindGroup:
			if fit && s.Heroes[0].Level < 2+2*p.At.region() {
				v = 4 // behind for this region
			}
			if p.For != "" && fit {
				v = 6
			}
		case KindOmen:
			if r.health() > 0.85 {
				v = 6
			}
		}
		v -= float64(detour)
		if slack < 4 {
			v -= 4
		}
		if v > value {
			best, value = p, v-float64(d)*0.1
		}
	}
	if best == nil {
		best = block(gate)
	}
	return best
}

// approach takes the company one move closer to a place. False when it can't today.
func (r *run) approach(p *Place) bool {
	s := r.s
	foes := p.blocks()
	if foes && r.style == careful && r.health() < 0.75 && s.level().Close-s.Day > (Rows-p.At.Y)/3+3 && !s.omenNear() {
		return false // rest first
	}
	if foes && r.style == careful && isGate(p) && r.tired() && s.level().Close-s.Day > (Rows-p.At.Y)/3+3 {
		return false
	}
	total := r.toward(p.At)
	for _, h := range s.Heroes {
		if h.Done || h.Steps == 0 {
			continue
		}
		reach, _ := s.ways(h)
		best, d := h.At, total[h.At.index()]
		for i, n := range reach {
			x := hexAt(i)
			if n <= 0 || n > h.Steps || total[i] >= d {
				continue
			}
			if q := s.Map.at(x); q != nil && q.blocks() {
				continue
			}
			best, d = x, total[i]
		}
		if best != h.At {
			r.do(Action{Type: "move", Hero: h.ID, X: best.X, Y: best.Y})
			return true
		}
	}
	if !foes {
		return false
	}
	near := 0
	for _, h := range s.Heroes {
		if dist(h.At, p.At) <= 2 {
			near++
		}
	}
	if near < PartySize {
		return false
	}
	for _, id := range []string{Coruja, "", ""} {
		for _, h := range s.Heroes {
			if id != "" && h.ID != id || h.Done || h.At == p.At || !s.Map.Seen[p.At.index()] {
				continue
			}
			if reach, _ := s.ways(h); reach[p.At.index()] <= h.Steps {
				r.do(Action{Type: "move", Hero: h.ID, X: p.At.X, Y: p.At.Y})
				return true
			}
		}
	}
	return false
}

func isGate(p *Place) bool { return p.Kind == KindGate || p.Kind == KindTower }

func (r *run) tired() bool {
	n := 0
	for _, h := range r.s.Heroes {
		n += min(h.Brasa, 2)
	}
	return n < 5 || r.health() < 0.9
}

func (s *State) omenNear() bool {
	for _, o := range s.Omens {
		if p := s.Map.place(o.Place); o.Awake && !o.Down && p != nil && dist(p.At, s.Heroes[0].At) <= 3 {
			return true
		}
	}
	return false
}

// mend is the choice of what to rekindle on the road.
func (r *run) mend(h *Hero) {
	var miss []int
	for i, s := range h.Roll.Slots {
		if !s.OK {
			miss = append(miss, i)
		}
	}
	need := h.Roll.Need - h.Roll.hits()
	if h.Roll.Kind == RollMarch || need <= 0 || need > h.Brasa || need > 1 && h.Brasa < 3 {
		miss = nil
	} else {
		miss = miss[:need]
	}
	r.do(Action{Type: "reignite", Hero: h.ID, Slots: miss})
}

// decide answers a landmark, a site or an event.
func (r *run) decide(h *Hero) {
	s := r.s
	v := s.busyView(h, h.Owner)
	r.stops++
	best, value := -1, 0.0
	for i, c := range v.Choices {
		if c.Why != "" {
			continue
		}
		n := 1.0
		switch {
		case v.Kind == KindMark:
			n = 5
			switch c.Label {
			case "Sombra", "Tocar":
				if s.Candles < MaxCandles {
					n = 6
				}
			case "Pernas descansadas", "O que ficou no gancho", "Levar o arco", "Cinco riscos":
				n = 7
			}
			n += r.rng.Float64()
		case v.Kind == KindSite:
			if c.ID == "luta" && r.health() < 0.65 {
				continue
			}
			n = 1 + float64(c.Odds)
		default:
			if c.Slots > 0 {
				n = float64(c.Odds) / 50
			}
			if c.Only != "" {
				n = 3
			}
			if c.Gold > 0 {
				n *= 0.7
			}
			if v.Def == "urso_no_caminho" && c.ID == "acordar" || c.ID == "responder" {
				n = 0.2
			}
			if v.Def == "ultima_fogueira" && len(s.near(h.At)) < PartySize {
				continue
			}
		}
		if n > value {
			best, value = i, n
		}
	}
	if r.style == hurried || best < 0 {
		// Leave it, for good.
		s.Map.place(h.Busy.Place).Gone = s.Map.place(h.Busy.Place).Def != "ultima_fogueira"
		r.do(Action{Type: "leave", Hero: h.ID})
		if s.Map.at(h.At) != nil && s.Map.at(h.At).Def == "ultima_fogueira" {
			h.Steps = 0
		}
		return
	}
	r.do(choiceAction(h, v.Choices[best]))
}

func choiceAction(h *Hero, c ChoiceView) Action {
	a := Action{Type: "choose", Hero: h.ID, Option: c.ID, Ally: c.Ally}
	if c.Option != "" {
		a.Option = c.Option
	}
	return a
}

// shop is a hero's business in a village, one thing at a time; false when it is done.
func (r *run) shop(h *Hero, p *Place) bool {
	s := r.s
	if _, been := r.shopped[p.Def]; !been {
		r.stops++
	}
	r.shopped[p.Def] = s.Day
	v := s.townViews()
	i := slices.IndexFunc(v, func(t TownView) bool { return t.Place == p.ID })
	t := v[i]
	town := func(do, id string) bool {
		r.do(Action{Type: "town", Hero: h.ID, Do: do, Item: id})
		return true
	}
	if t.Relic != "" {
		return town("relic", "")
	}
	open := 0
	for _, q := range s.Quests {
		if !q.Done {
			open++
		}
	}
	if p.Quest != "" && open < 2 && p.Quest != "luz_para_os_perdidos" {
		return town("quest", "")
	}
	for _, id := range s.Bag { // nobody wanted it
		if it := item(id); t.Sell[id] > 0 && it.Kind != ItemUse {
			return town("sell", id)
		}
	}
	hurtBadly := h.HP*2 < h.maxHP() || h.Brasa == 0 && h.HP*4 < h.maxHP()*3
	if hurtBadly && s.Purse >= t.Inn {
		return town("inn", "")
	}
	if t.Bless > 0 && hasStatus(h.Status, StPoison) && s.Purse >= t.Bless {
		return town("bless", "")
	}
	reserve := 2 * t.Inn
	if t.Candle > 0 && s.Candles < MaxCandles && s.Purse >= t.Candle+reserve && s.Candles < 3 {
		return town("candle", "")
	}
	// The purchase that helps most for its price.
	best, value := "", 0.0
	for _, o := range t.Offers {
		it := item(o.Item)
		if o.Sold || o.Price > s.Purse-reserve || it.Kind == ItemUse {
			continue
		}
		for _, x := range s.Heroes {
			g := 0.0
			switch it.Kind {
			case ItemWeapon:
				g = gearWorth(x, o.Item) - gearWorth(x, x.Weapon)
			case ItemOutfit:
				g = gearWorth(x, o.Item) - gearWorth(x, x.Outfit)
			case ItemTrinket:
				g = gearWorth(x, o.Item) - min(gearWorth(x, x.Trinkets[0]), gearWorth(x, x.Trinkets[1]))
			}
			if g > 3 && g > value {
				best, value = o.Item, g
			}
		}
	}
	if best != "" && len(s.Bag) < BagSize {
		return town("buy", best)
	}
	if t.Forge > 0 && !item(h.Weapon).Plus && (t.Free || s.Purse >= t.Forge+reserve) {
		return town("forge", "")
	}
	bread := 0
	for _, id := range s.Bag {
		if id == "pao_de_viagem" {
			bread++
		}
	}
	if bread < 5 && len(s.Bag) < BagSize && s.Purse >= reserve+t.Offers[0].Price {
		return town("buy", "pao_de_viagem")
	}
	if !slices.Contains(s.Bag, "cha_de_casca") && len(s.Bag) < BagSize && s.Purse >= reserve+t.Offers[1].Price {
		return town("buy", "cha_de_casca")
	}
	if h.maxHP()-h.HP >= 10 && s.Purse >= t.Soup+reserve/2 {
		return town("soup", "")
	}
	return false
}

// ---- Fights ----

func (r *run) meeting() {
	s := r.s
	h := s.hero(s.Meeting.Hero)
	if h.Roll != nil {
		r.mend(h)
		return
	}
	v := s.meetView()
	how := "fight"
	if !v.Stuck && v.Ambush >= 60 && r.style == careful {
		how = "ambush"
	}
	r.do(Action{Type: "engage", Hero: h.ID, How: how})
}

func (r *run) loot() {
	s := r.s
	if s.Loot.One && !slices.ContainsFunc(s.Loot.Items, func(i LootItem) bool { return i.By != "" }) {
		best, value := 0, -1.0
		for i, it := range s.Loot.Items {
			for _, h := range s.Heroes {
				if g := gearWorth(h, it.Item); g > value {
					best, value = i, g
				}
			}
		}
		for len(s.Bag) >= BagSize {
			i := slices.IndexFunc(s.Bag, func(id string) bool { return !keeps(id) })
			r.do(Action{Type: "drop", Item: s.Bag[i]})
		}
		r.do(Action{Type: "take", Index: best})
	}
	r.do(Action{Type: "move_on"})
}

func (r *run) fight() {
	s := r.s
	f := s.Fight
	h := s.acting()
	if h.Roll != nil {
		r.kindle(h)
		return
	}
	w := item(h.Weapon)
	acts := s.acts(h)
	// What each hero has coming.
	threat := map[string]int{}
	most, mostFor := 0, ""
	for _, e := range s.foesUp() {
		if !s.pendingTurn(e) || hasStatus(e.Status, StStunned) {
			continue
		}
		in := s.intent(e)
		if in.Kind == "todos" {
			for _, o := range s.standing() {
				threat[o.ID] += in.Max * 2 / 3
			}
		} else if in.Target != "" {
			threat[in.Target] += in.Max * 2 / 3
			if in.Max > most {
				most, mostFor = in.Max, in.Target
			}
		}
	}
	if r.style == careful && acts.Class.Why == "" {
		switch h.ID {
		case Bento:
			if o := s.hero(mostFor); o != nil && o != h && (threat[mostFor] >= o.HP || most >= 10) && h.HP > threat[mostFor]/2 {
				r.do(Action{Type: "class", Hero: h.ID, Ally: mostFor})
				return
			}
		case Dalia:
			gone := 0
			for _, o := range s.standing() {
				gone += min(o.maxHP()-o.HP, 7+h.Level)
			}
			if gone >= 2*(7+h.Level) {
				r.do(Action{Type: "class", Hero: h.ID})
				return
			}
		case Anselmo:
			if !f.Ready && len(s.foesUp()) > 0 && s.foesUp()[0].Max > 25 {
				r.do(Action{Type: "class", Hero: h.ID})
				return
			}
		case Quim:
			if slices.Contains(s.Bag, "rojao_de_feira") && len(s.foesUp()) >= 2 {
				r.do(Action{Type: "class", Hero: h.ID, Item: "rojao_de_feira"})
				return
			}
			if slices.Contains(s.Bag, "pao_de_viagem") && h.maxHP()-h.HP >= 8 && !f.Hush {
				r.do(Action{Type: "class", Hero: h.ID, Item: "pao_de_viagem", Ally: h.ID})
				return
			}
		case Isolda, Coruja:
			if tgt, val := r.target(h, &w.Abilities[0], acts.Abilities[0]); tgt != nil && !w.Abilities[0].helps() && val > 0 && (tgt.def().Armor > 0 || h.ID == Coruja) {
				r.do(Action{Type: "class", Hero: h.ID, Target: tgt.ID})
				return
			}
		}
	}
	var best Action
	value := -1.0
	for i := range w.Abilities {
		ab := &w.Abilities[i]
		id := acts.Abilities[i].ID
		if ab.helps() {
			for _, o := range s.standing() {
				gain := float64(min(o.maxHP()-o.HP, mend(ab, max(ab.Slots-1, 1))))
				if o.HP <= threat[o.ID] {
					gain *= 1.8
				}
				if ab.All {
					gain = 0
					for _, x := range s.standing() {
						gain += float64(min(x.maxHP()-x.HP, mend(ab, max(ab.Slots-1, 1))))
					}
				}
				if r.style == careful && gain*0.9 > value {
					best, value = Action{Type: "ability", Hero: h.ID, Ability: id, Ally: o.ID}, gain*0.9
				}
			}
			continue
		}
		tgt, val := r.target(h, ab, acts.Abilities[i])
		if tgt != nil && val > value {
			best, value = Action{Type: "ability", Hero: h.ID, Ability: id, Target: tgt.ID}, val
		}
	}
	if r.style == careful {
		if h.HP <= threat[h.ID] && h.HP > threat[h.ID]/2 && value < 14 {
			r.do(Action{Type: "defend", Hero: h.ID})
			return
		}
		for _, o := range s.standing() {
			for _, id := range []string{"mel_de_urze", "caldo_quente", "pao_de_viagem"} {
				if o.HP*3 < o.maxHP() && slices.Contains(s.Bag, id) && value < 12 && s.wasted(h, o, id) == "" {
					r.do(Action{Type: "item", Hero: h.ID, Item: id, Ally: o.ID})
					return
				}
			}
		}
	}
	if value <= 0 {
		best = Action{Type: "defend", Hero: h.ID}
	}
	r.do(best)
}

// target is the creature an ability does most against (any, when it hits them all).
func (r *run) target(h *Hero, ab *Ability, v AbilityView) (*Foe, float64) {
	var best *Foe
	value, sum := -1.0, 0.0
	for _, a := range v.Aims {
		if a.Out {
			continue
		}
		e := r.s.foe(a.Foe)
		x := r.s.expect(h, ab, e, a.Chance)
		n := x
		if x >= float64(e.HP)*0.6 {
			n += 4
		}
		if r.style == careful {
			n += 3 * (1 - float64(e.HP)/float64(e.Max)) // finish what was started
		}
		sum += n
		if n > value {
			best, value = e, n
		}
	}
	if ab.All {
		value = sum
	}
	return best, value
}

// kindle spends Brasa where it matters: a kill, or a Perfect.
func (r *run) kindle(h *Hero) {
	s := r.s
	roll := h.Roll
	var miss []int
	for i, x := range roll.Slots {
		if !x.OK {
			miss = append(miss, i)
		}
	}
	use := 0
	if roll.Kind == RollAbility {
		ab := &item(h.Weapon).Abilities[0]
		if roll.Ability == "especial" {
			ab = &item(h.Weapon).Abilities[1]
		}
		hits := roll.hits()
		big := false
		for _, e := range s.foesUp() {
			big = big || e.def().Elite || e.def().Guardian > 0
		}
		if e := s.foe(roll.Target); e != nil {
			now := s.blow(h, ab, e, hits, false, roll.Pierce)
			for n := 1; n <= min(len(miss), h.Brasa) && now < e.HP; n++ {
				then := s.blow(h, ab, e, hits+n, true, roll.Pierce)
				if then >= e.HP || hits+n == ab.Slots && (n == 1 && (h.Brasa >= 2 || big) || n == 2 && h.Brasa >= 3) || hits == 0 && n == 1 {
					use = n
					break
				}
			}
		} else if ab.All && len(miss) == 1 && h.Brasa >= 1 {
			use = 1
		}
	} else if roll.Need > roll.hits() && h.Brasa > 0 {
		use = 1
	}
	r.do(Action{Type: "reignite", Hero: h.ID, Slots: miss[:use]})
}

// ---- Someone pressing whatever the screen offers ----

// offers lists what the screens let a player do, straight from the view: every one of them
// has to be accepted by the engine.
func offers(v *View) []Action {
	var out []Action
	put := func(a Action) { out = append(out, a) }
	byID := map[string]*HeroView{}
	for i := range v.Heroes {
		byID[v.Heroes[i].ID] = &v.Heroes[i]
	}
	rolls := func(h *HeroView) {
		put(Action{Type: "reignite", Hero: h.ID})
		var miss []int
		for i, s := range h.Roll.Slots {
			if !s.OK && len(miss) < h.Brasa {
				miss = append(miss, i)
			}
		}
		put(Action{Type: "reignite", Hero: h.ID, Slots: miss})
	}
	switch v.Phase {
	case PhaseRoad:
		for i := range v.Heroes {
			h := &v.Heroes[i]
			if h.Roll != nil {
				rolls(h)
				continue
			}
			for _, id := range v.Bag {
				if it := item(id); it.Kind == ItemWeapon || it.Kind == ItemOutfit || it.Kind == ItemTrinket {
					put(Action{Type: "equip", Hero: h.ID, Item: id})
				}
			}
			if h.Done {
				continue
			}
			for range 2 {
				put(Action{Type: "end_day", Hero: h.ID})
			}
			if h.Steps == 0 && !h.Marched {
				put(Action{Type: "march", Hero: h.ID})
			}
			for _, x := range v.Reach[h.ID] {
				put(Action{Type: "move", Hero: h.ID, X: x.X, Y: x.Y})
				put(Action{Type: "move", Hero: h.ID, X: x.X, Y: x.Y, With: true})
			}
			if h.Busy != nil {
				put(Action{Type: "leave", Hero: h.ID})
				for _, c := range h.Busy.Choices {
					if c.Why == "" {
						for range 6 {
							put(choiceAction(&Hero{ID: h.ID}, c))
						}
					}
				}
			}
		}
		for _, t := range v.Towns {
			for _, id := range t.Heroes {
				h := byID[id]
				if h.Roll != nil {
					continue
				}
				town := func(do, item string) { put(Action{Type: "town", Hero: id, Do: do, Item: item}) }
				if v.Purse >= t.Inn && h.Rested != "inn" {
					town("inn", "")
				}
				if t.Candle > 0 && v.Purse >= t.Candle && v.Candles < v.MaxCandles {
					town("candle", "")
				}
				if t.Bless > 0 && v.Purse >= t.Bless && len(h.Status) > 0 {
					town("bless", "")
				}
				if t.Forge > 0 && !item(h.Weapon).Plus && (t.Free || v.Purse >= t.Forge) {
					town("forge", "")
				}
				for _, o := range t.Offers {
					if !o.Sold && o.Price <= v.Purse && len(v.Bag) < v.BagSize {
						town("buy", o.Item)
					}
				}
				for id := range t.Sell {
					town("sell", id)
				}
				open := 0
				for _, q := range v.Quests {
					if !q.Done {
						open++
					}
				}
				if t.Quest != nil && open < 2 {
					town("quest", "")
				}
				if t.Relic != "" {
					town("relic", "")
				}
			}
		}
	case PhaseMeet:
		m := v.Meeting
		if h := byID[m.Hero]; h.Roll != nil {
			rolls(h)
			break
		}
		put(Action{Type: "engage", Hero: m.Hero, How: "fight"})
		if !m.Stuck {
			put(Action{Type: "engage", Hero: m.Hero, How: "ambush"})
			put(Action{Type: "engage", Hero: m.Hero, How: "retreat"})
		}
		if m.Toll > 0 && v.Purse >= m.Toll {
			put(Action{Type: "engage", Hero: m.Hero, How: "pay"})
		}
	case PhaseFight:
		h := byID[v.Fight.Acting]
		if h.Roll != nil {
			rolls(h)
			break
		}
		var allies []string
		for _, id := range v.Fight.Heroes {
			if byID[id].HP > 0 {
				allies = append(allies, id)
			}
		}
		put(Action{Type: "defend", Hero: h.ID})
		put(Action{Type: "flee", Hero: h.ID})
		if v.Fight.Acts.Hourglass {
			put(Action{Type: "hourglass", Hero: h.ID})
		}
		for _, ab := range v.Fight.Acts.Abilities {
			switch ab.Side {
			case "aliado", "aliados":
				for _, o := range allies {
					put(Action{Type: "ability", Hero: h.ID, Ability: ab.ID, Ally: o})
				}
			default:
				for _, a := range ab.Aims {
					if !a.Out {
						put(Action{Type: "ability", Hero: h.ID, Ability: ab.ID, Target: a.Foe})
					}
				}
			}
		}
		uses := func(kind string) {
			for _, id := range v.Bag {
				if it := item(id); it.Kind == ItemUse && !needsRoad(id) {
					a := Action{Type: kind, Hero: h.ID, Item: id, Ally: h.ID}
					if pointless(v, h, id) {
						continue
					}
					if id == "pergaminho_do_sono" {
						i := slices.IndexFunc(v.Fight.Foes, func(e FoeView) bool { return e.HP > 0 && !e.Fled && !e.NoStun })
						if i < 0 {
							continue
						}
						a.Target = v.Fight.Foes[i].ID
					}
					put(a)
				}
			}
		}
		uses("item")
		if c := v.Fight.Acts.Class; c.Why == "" {
			switch c.Side {
			case "":
				put(Action{Type: "class", Hero: h.ID})
			case "item":
				uses("class")
			case "aliado":
				for _, o := range allies {
					if o != h.ID {
						put(Action{Type: "class", Hero: h.ID, Ally: o})
					}
				}
			case "inimigo":
				if ab := v.Fight.Acts.Abilities[0]; ab.Side == "aliado" {
					put(Action{Type: "class", Hero: h.ID, Ally: h.ID, Target: v.Fight.Foes[0].ID})
				} else {
					for _, a := range ab.Aims {
						if !a.Out {
							put(Action{Type: "class", Hero: h.ID, Target: a.Foe})
						}
					}
				}
			}
		}
	case PhaseLoot:
		taken := false
		for i, it := range v.Loot.Items {
			if it.By != "" {
				taken = true
				continue
			}
			if len(v.Bag) < v.BagSize && !(v.Loot.One && slices.ContainsFunc(v.Loot.Items, func(i LootItem) bool { return i.By != "" })) {
				put(Action{Type: "take", Index: i})
			}
			_ = i
		}
		if !v.Loot.One || taken {
			put(Action{Type: "move_on"})
		}
		for _, id := range v.Bag {
			if !keeps(id) {
				put(Action{Type: "drop", Item: id})
			}
		}
	case PhaseBell:
		put(Action{Type: "ring", Hero: v.Ringer})
	}
	return out
}

// pointless says a hero has no use for a consumable in a fight, from what their screen shows.
func pointless(v *View, h *HeroView, id string) bool {
	full := h.HP >= h.Max || v.Fight.Hush
	has := func(ids ...string) bool {
		return slices.ContainsFunc(h.Status, func(st Status) bool { return slices.Contains(ids, st.ID) })
	}
	strikes := func(magic bool) bool {
		return slices.ContainsFunc(v.Fight.Acts.Abilities, func(a AbilityView) bool {
			return a.Heal == nil && a.Magic == magic && !(len(a.Aims) > 0 && a.Aims[0].Damage[a.Slots] == 0)
		})
	}
	switch id {
	case "pao_de_viagem", "mel_de_urze":
		return full
	case "caldo_quente":
		return full && !has(StSlow)
	case "unguento_de_arnica":
		return full && !has(StBleed, StPoison)
	case "sal_bento":
		return !slices.ContainsFunc(h.Status, func(st Status) bool { return bad(st.ID) })
	case "cha_de_casca":
		return h.Brasa >= h.MaxBrasa
	case "pedra_de_amolar":
		return !strikes(false)
	case "giz_de_runas":
		return !strikes(true)
	}
	return false
}

func (r *run) anything() {
	// Every action goes through JSON, as it does through the database.
	raw, err := json.Marshal(r.s)
	if err != nil {
		r.t.Fatal(err)
	}
	var back State
	if err := json.Unmarshal(raw, &back); err != nil {
		r.t.Fatal(err)
	}
	*r.s = back
	list := offers(ViewOf(r.s, solo))
	if len(list) == 0 {
		r.t.Fatalf("nothing to press: day %d, phase %s", r.s.Day, r.s.Phase)
	}
	r.do(list[r.rng.IntN(len(list))])
}

// ---- The report ----

type tally struct {
	n, won  int
	days    []int
	minutes []float64
	rounds  []int
	bosses  []int
	fights  []int
	marks   []int
	levels  []int
	reached [regions + 1]int
	hero    map[string][2]int // played, won
	wore    map[string][2]int // among winners: found, worn at the end
	fell    map[string]int
}

// seats keeps the simulator to half the machine, however many cases run at once.
var seats = make(chan struct{}, max(runtime.NumCPU()/2, 1))

func many(t testing.TB, n int, st style, level string) *tally {
	out := &tally{hero: map[string][2]int{}, wore: map[string][2]int{}, fell: map[string]int{}}
	runs := make([]*run, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			seats <- struct{}{}
			defer func() { <-seats }()
			runs[i] = play(t, uint64(i)+1, st, level, nil)
		}()
	}
	wg.Wait()
	for _, r := range runs {
		if r == nil {
			t.FailNow()
		}
		s := r.s
		out.n++
		out.rounds = append(out.rounds, r.rounds...)
		out.bosses = append(out.bosses, r.bosses...)
		out.fights = append(out.fights, s.Stats.Fights)
		out.marks = append(out.marks, len(s.Marks))
		out.minutes = append(out.minutes, r.seconds/60)
		out.levels = append(out.levels, s.Heroes[0].Level)
		for id, k := range r.lost {
			out.fell[id] += k
		}
		if s.Won {
			out.won++
			out.days = append(out.days, s.Day)
			out.reached[regions]++
		} else {
			out.reached[Hex{Y: s.Stats.Farthest}.region()]++
		}
		on := map[string]bool{}
		for _, h := range s.Heroes {
			c := out.hero[h.ID]
			c[0]++
			if s.Won {
				c[1]++
			}
			out.hero[h.ID] = c
			for _, id := range []string{baseID(h.Weapon), h.Outfit, h.Trinkets[0], h.Trinkets[1]} {
				on[id] = true
			}
		}
		if s.Won {
			for id := range r.seen {
				if it := item(id); it != nil && (it.Rarity == RarityGood || it.Rarity == RarityRare) && it.Kind != ItemUse {
					c := out.wore[id]
					c[0]++
					if on[id] {
						c[1]++
					}
					out.wore[id] = c
				}
			}
		}
	}
	return out
}

func median[T cmp.Ordered](list []T) T {
	var zero T
	if len(list) == 0 {
		return zero
	}
	list = slices.Sorted(slices.Values(list))
	return list[len(list)/2]
}

func (o *tally) rate() float64 { return 100 * float64(o.won) / float64(max(o.n, 1)) }

func (o *tally) String() string {
	return fmt.Sprintf("won %.0f%% | day %d | %.0f min | fights %d, rounds %d, bosses %d | marks %d | level %d | ended by region %v",
		o.rate(), median(o.days), median(o.minutes), median(o.fights), median(o.rounds), median(o.bosses), median(o.marks), median(o.levels), o.reached)
}

func TestSimReport(t *testing.T) {
	n, _ := strconv.Atoi(os.Getenv("NEVE_SIM"))
	if n == 0 {
		t.Skip("set NEVE_SIM to the number of journeys, like 3000")
	}
	for _, c := range []struct {
		name  string
		st    style
		level string
		n     int
	}{
		{"atento, jornada", careful, Normal, n}, {"atento, passeio", careful, Easy, n / 3}, {"atento, invernada", careful, Hard, n / 3},
		{"apressado, jornada", hurried, Normal, n / 3}, {"distraído, jornada", careless, Normal, n / 10},
	} {
		o := many(t, max(c.n, 1), c.st, c.level)
		fmt.Printf("%-20s %s\n", c.name, o)
		if c.st != careful || c.level != Normal {
			fmt.Println("   falls:", o.fell)
			continue
		}
		var lines []string
		for id, k := range o.hero {
			lines = append(lines, fmt.Sprintf("%s %.0f%%", id, 100*float64(k[1])/float64(k[0])))
		}
		slices.Sort(lines)
		fmt.Println("   heroes:", strings.Join(lines, ", "))
		lines = nil
		for id, k := range o.wore {
			lines = append(lines, fmt.Sprintf("%3.0f%% %s (%d)", 100*float64(k[1])/float64(k[0]), id, k[0]))
		}
		slices.Sort(lines)
		fmt.Println("   worn by winners who found it:", strings.Join(lines, ", "))
		fmt.Println("   falls:", o.fell)
		fmt.Println("   mean minutes:", math.Round(sum(o.minutes)/float64(len(o.minutes))))
	}
}

func sum(list []float64) float64 {
	n := 0.0
	for _, x := range list {
		n += x
	}
	return n
}

// TestBalance holds the numbers where they were tuned. The seeds are fixed, so it only
// changes when the game does. The careful player here never misreads a number, and people
// do: their own rate is lower than its.
func TestBalance(t *testing.T) {
	for _, c := range []struct {
		name     string
		st       style
		level    string
		n        int
		from, to float64
	}{
		// The one with the narrowest limits: with fewer journeys, chance alone moves it by more than that.
		{"atento, jornada", careful, Normal, 480, 60, 76},
		{"atento, passeio", careful, Easy, 80, 84, 97},
		{"atento, invernada", careful, Hard, 120, 24, 44},
		{"apressado, jornada", hurried, Normal, 80, 0, 15},
		{"distraído, jornada", careless, Normal, 24, 0, 3},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			o := many(t, c.n, c.st, c.level)
			t.Log(o)
			if r := o.rate(); r < c.from || r > c.to {
				t.Errorf("rings the bell %.0f%% of the time, want %.0f to %.0f", r, c.from, c.to)
			}
			if c.st != careful || c.level != Normal {
				return
			}
			if o.fell["invernia"] == 0 {
				t.Error("nobody ever loses the last fight")
			}
			if d := median(o.days); d < 18 || d > 24 {
				t.Errorf("the median win is on day %d, want 18 to 24", d)
			}
			if n := median(o.rounds); n < 3 || n > 4 {
				t.Errorf("a common fight takes %d rounds, want 3 or 4", n)
			}
			if n := median(o.bosses); n < 6 || n > 8 {
				t.Errorf("a guardian takes %d rounds, want 6 to 8", n)
			}
			// The pace: seconds per action, from the plan's budget of an hour.
			if m := median(o.minutes); m < 50 || m > 70 {
				t.Errorf("a journey takes %.0f minutes, want 50 to 70", m)
			}
			for id, k := range o.hero {
				if r := 100 * float64(k[1]) / float64(k[0]); math.Abs(r-o.rate()) > 13 {
					t.Errorf("%s wins %.0f%%, too far from the %.0f%% of everyone", id, r, o.rate())
				}
			}
		})
	}
}
