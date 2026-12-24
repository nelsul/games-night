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
	turns   int            // taken in fights
	rowed   int            // the turn somebody last changed rows in, counted from 1
	kinds   map[string]int // of fights
	since   [regions]int   // the day each region was first seen
	freed   int            // villages lit again, besides the ones that stood
	broke   map[string]int
	earned  int // gold, from everywhere
	smiths  int // and what smiths took for mending
}

const solo = "ana"

var zz bool

// do applies an action that has to be valid.
func (r *run) do(a Action) {
	r.t.Helper()
	fight, day, purse := r.s.Fight, r.s.Day, r.s.Purse
	last := r.s.Seq
	turn := r.s.Phase == PhaseFight && a.Type != "reignite" && a.Type != "row"
	if err := Apply(r.s, solo, true, a, r.rng); err != nil {
		r.t.Fatalf("day %d, %s: %+v: %v", r.s.Day, r.s.Phase, a, err)
	}
	r.acts++
	if zz && r.s.Phase != PhaseFight && a.Type != "equip" && a.Type != "take" {
		at := Hex{}
		if h := r.s.hero(a.Hero); h != nil {
			at = h.At
			fmt.Printf("d%d %s %s %s%s%s (%d,%d) steps %d hp %.0f%% front %d\n", r.s.Day, a.Type, a.Hero, a.Do, a.Option, a.How, at.X, at.Y, h.Steps, r.health()*100, r.s.front())
		} else {
			fmt.Printf("d%d %s\n", r.s.Day, a.Type)
		}
	}
	if r.acts > 20000 {
		r.t.Fatalf("the journey never ends: day %d, phase %s", r.s.Day, r.s.Phase)
	}
	if turn {
		r.seconds += 10
		r.turns++
	}
	if a.Type == "town" && a.Do == "mend" {
		r.smiths += purse - r.s.Purse
	}
	for _, e := range r.s.Events {
		switch {
		case e.Seq <= last:
		case e.Type == EvGold && e.Amount > 0:
			r.earned += e.Amount
		case e.Type == EvBreak && e.Hero != "":
			r.broke[item(baseID(e.Item)).Kind]++
		}
	}
	if fight != nil && r.s.Fight == nil {
		foe := foes[fight.Foes[0].Def]
		r.kinds[r.s.kindOf(fight)]++
		n := len(fight.Foes)
		r.seconds += float64(3 * n * fight.Round)
		if foe.Guardian > 0 || great(foe.ID) {
			r.bosses = append(r.bosses, fight.Round)
			r.seconds += 25
		} else {
			r.rounds = append(r.rounds, fight.Round)
			r.seconds += 15
		}
		if slices.ContainsFunc(r.s.Events, func(e Event) bool { return e.Seq > last && e.Type == EvLost }) {
			r.lost[foe.ID]++
		}
	}
	if n := (Hex{Y: r.s.Stats.Farthest}).region(); r.s.Phase != PhasePick && r.since[n] == 0 {
		r.since[n] = r.s.Day
	}
	if r.s.Day != day {
		r.seconds += 36 * float64(r.s.Day-day)
	}
	for _, t := range r.s.Bag {
		r.seen[baseID(t.Item)] = true
	}
	if r.s.Loot != nil {
		for _, it := range r.s.Loot.Items {
			r.seen[baseID(it.Item)] = true
		}
	}
}

// kindOf is what a fight was about.
func (s *State) kindOf(f *Fight) string {
	switch {
	case f.Story != "":
		return "first night"
	case f.Town > 0:
		return "village"
	case f.Site > 0:
		return "site"
	case f.Event > 0:
		return "event"
	}
	if p := s.Map.place(f.Place); p != nil {
		if p.Roams {
			return "roaming"
		}
		return p.Kind
	}
	return "?"
}

func play(t testing.TB, seed uint64, st style, level string, heroes []string) *run {
	rng := rand.New(rand.NewPCG(seed, 2024))
	s, err := Setup([]string{solo}, Options{Difficulty: level})
	if err != nil {
		t.Fatal(err)
	}
	r := &run{t: t, s: s, rng: rng, style: st, shopped: map[string]int{}, seen: map[string]bool{}, lost: map[string]int{}, broke: map[string]int{}, kinds: map[string]int{}, seconds: 120}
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
		case PhaseVote:
			how := EndRing
			if s.barred(EndName) == "" {
				how = EndName
			} else if seed%2 == 0 {
				how = EndKill
			}
			r.do(Action{Type: "vote", Option: how})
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

// gearWorth is what a thing is worth to a hero, as good as new.
func gearWorth(h *Hero, id string) float64 {
	it := item(id)
	if it == nil {
		return 0
	}
	if it.Kind == ItemWeapon {
		best := 0.0
		for i := range it.Abilities {
			ab := &it.Abilities[i]
			chance := h.Attr[it.Uses] + ab.Mod
			if !h.natural(it) {
				chance -= 10
			}
			c := float64(clampChance(chance)) / 100
			v := float64(ab.Power) * c
			perfect := math.Pow(c, float64(ab.Slots))
			v += float64(ab.Power) / 4 * perfect
			if p := ab.Perfect; p != nil && !ab.helps() {
				v += perfect * map[string]float64{StBleed: 2 * float64(p.N), StPoison: 2 * float64(p.N), StStunned: 5, StExposed: 2.5, StSlow: 1.5, StRattled: 1.5, StInspired: 1.5, StWeak: 1.5}[p.Status]
			}
			if ab.Bolt {
				v *= 0.55 // every other turn goes to loading it
			}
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
		if it.Hands > 1 && h.Shield != nil {
			best -= gearWorth(h, h.Shield.Item) / 3 // it goes on their back
		}
		if it.Far {
			best += 0.7
		}
		return best * 3
	}
	v := float64(it.Armor)*5 + float64(it.Resist)*4 + float64(it.Life)*0.8 + float64(it.Hearth)*4
	if it.Kind == ItemShield && h.arm().Hands > 1 {
		return 0
	}
	for a, n := range it.Attr {
		w := 0.25
		if Attr(a) == h.arm().Uses {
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

// thingWorth is what this very thing is worth now: one about to break is worth little.
func thingWorth(h *Hero, t *Thing) float64 {
	if t == nil {
		return 0
	}
	w := gearWorth(h, t.Item)
	switch {
	case t.Max == 0:
	case t.broken():
		return min(w*0.1, 2)
	case t.Dur < 5:
		w *= 0.6
	}
	return w
}

// now is what a hero has where a thing would go.
func (h *Hero) now(kind string, slot int) *Thing {
	switch kind {
	case ItemWeapon:
		return h.Weapon
	case ItemShield:
		return h.Shield
	case ItemOutfit:
		return h.Outfit
	}
	return h.Trinkets[slot]
}

// dressUp puts on whatever in the bag is better than what someone wears.
func (r *run) dressUp() bool {
	s := r.s
	for _, t := range s.Bag {
		kind := t.def().Kind
		if !slices.Contains(gear, kind) {
			continue
		}
		var who *Hero
		slot, gain := 0, 1.0
		for _, h := range s.Heroes {
			for i := range h.Trinkets {
				if kind != ItemTrinket && i > 0 {
					break
				}
				if g := thingWorth(h, t) - thingWorth(h, h.now(kind, i)); g > gain {
					who, slot, gain = h, i, g
				}
			}
		}
		if who != nil {
			r.do(Action{Type: "equip", Hero: who.ID, UID: t.UID, Index: slot})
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
	}
	h := s.hero(s.Turn)
	if h.Busy != nil {
		if h.Busy.Over || h.Acted && !s.within(h) {
			open := !h.Busy.Over
			r.do(Action{Type: "leave", Hero: h.ID})
			if open && r.style == careful {
				r.hands(h) // somebody else here still has their action
			}
		} else {
			r.decide(h)
		}
		return
	}
	if r.dressUp() || r.rows() {
		return
	}
	town := s.Map.at(h.At)
	if town != nil && town.Kind != KindTown {
		town = nil
	}
	if r.style == careful && town != nil {
		if town.Frozen {
			if r.health() > 0.75 && len(s.near(h.At)) == PartySize {
				r.freed++
				r.do(Action{Type: "town", Hero: h.ID, Do: "free"})
				return
			}
		} else {
			for _, o := range s.Heroes {
				if o.At == h.At && r.shop(o, town) {
					return
				}
			}
		}
	}
	if r.eat() {
		return
	}
	if r.style == careful && !h.Acted && r.patch(h) {
		return
	}
	if zz {
		g := r.goal()
		fmt.Printf("   d%d %s at %v steps %d -> %s %s %v hp %.0f%%\n", s.Day, h.ID, h.At, h.Steps, g.Kind, g.Def, g.At, r.health()*100)
	}
	if r.approach(r.goal()) {
		return
	}
	if p := s.Map.at(h.At); p != nil && !p.Gone && !h.Acted && r.style == careful && r.worthOpening(p) {
		r.do(Action{Type: "enter", Hero: h.ID})
		if h.Busy != nil {
			return
		}
	}
	if p := s.Map.at(h.At); p != nil && !p.Gone && h.Acted && r.style == careful && r.worthOpening(p) && r.hands(h) {
		return
	}
	r.do(Action{Type: "end_day", Hero: h.ID, All: true})
}

// hands lets a hero who still has their action go before one who doesn't, when there is
// something to do where they both are. Nobody loses the steps they have left.
func (r *run) hands(h *Hero) bool {
	s := r.s
	i := slices.Index(s.Queue, h.ID)
	for n, id := range s.Queue[i+1:] {
		if o := s.hero(id); !o.Done && !o.Acted && o.At == h.At {
			for range n + 1 {
				if s.Turn != id {
					r.do(Action{Type: "wait", Hero: s.Turn})
				}
			}
			r.do(Action{Type: "enter", Hero: id})
			return true
		}
	}
	return false
}

// worthOpening says there is something to do where a hero already stands.
func (r *run) worthOpening(p *Place) bool {
	switch p.Kind {
	case KindMark, KindEvent, KindSite, KindChest, KindTrace:
		return true
	}
	return false
}

// rows puts whoever fights from close in front, and brings back whoever is badly hurt while
// somebody else can stand there.
func (r *run) rows() bool {
	for _, h := range r.s.Heroes {
		if back := h.arm().Far || h.arm().Type == TypeSpear && h.is(ClassHunter); back != h.Back {
			r.do(Action{Type: "row", Hero: h.ID, Row: row(back)})
			return true
		}
	}
	return false
}

// patch uses a repair kit on what is about to break.
func (r *run) patch(h *Hero) bool {
	s := r.s
	if s.ofKind("kit_de_reparo") < 0 {
		return false
	}
	for _, o := range s.Heroes {
		for _, t := range []*Thing{o.Weapon, o.Outfit, o.Shield} {
			if t != nil && t.Max > 0 && t.Dur*4 <= t.Max {
				r.do(Action{Type: "use", Hero: h.ID, Item: "kit_de_reparo", UID: t.UID})
				return true
			}
		}
	}
	return false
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
		if p := s.Map.at(h.At); p != nil && p.Kind == KindTown && !p.Frozen && r.style == careful {
			continue
		}
		for _, id := range []string{"pao_de_viagem", "unguento_de_arnica", "mel_de_urze"} {
			need := map[string]int{"pao_de_viagem": 12, "unguento_de_arnica": 6, "mel_de_urze": 24}[id]
			if id == "unguento_de_arnica" && !hasStatus(h.Status, StPoison) {
				continue
			}
			if lack >= need && h.HP*3 < h.maxHP()*2 && s.ofKind(id) >= 0 {
				r.do(Action{Type: "use", Hero: h.ID, Item: id})
				return true
			}
		}
		if s.ofKind("geleia_da_vo") >= 0 {
			r.do(Action{Type: "use", Hero: h.ID, Item: "geleia_da_vo"})
			return true
		}
		if h.Brasa == 0 && s.ofKind("cha_de_casca") >= 0 {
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
		return s.ground(x, nil), p == nil || !p.blocks()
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
			c := s.ground(x, lead)
			if p := s.Map.at(x); p != nil && p.blocks() && x != to.At {
				if p.Kind != KindGroup && p.Kind != KindOmen && p.Kind != KindBand {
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
	left := s.daysLeft()
	// Days the rest of the road needs, with room for fights and rest.
	need := (Rows-lead.At.Y)*13/10/4 + 2 + (regions - gate.At.region())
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
			if p.Def == "fogueira_da_promessa" {
				v = 7
			}
		case KindTrace:
			v = 1.5
		case KindChest:
			v = 5
		case KindTown:
			day, been := r.shopped[p.Def]
			if p.Frozen {
				if fit && s.Heroes[0].Level >= 2*p.At.region() {
					v = 6
				}
			} else if !been {
				v = 6
			} else if r.health() < 0.5 && day < s.Day && s.Purse >= 30 {
				v = 8
			}
		case KindFire:
			if r.health() < 0.6 && s.Heroes[0].At != p.At {
				v = 5
			}
		case KindGroup, KindBand:
			if fit && s.Heroes[0].Level < 2+2*p.At.region() {
				v = 4 // behind for this region
			}
			if p.For != "" && fit {
				v = 6
			}
			if p.Def == toad {
				// Nobody has to: only a company that is whole, for the hammer.
				v = 0
				if r.health() > 0.85 && s.Heroes[0].Level >= 6 {
					v = 9
				}
			}
		case KindOmen:
			if r.health() > 0.85 {
				v = 6
			}
		}
		v -= float64(detour)
		// What is left behind stays behind, and with little time everything does.
		if p.At.region() < lead.At.region() && p.Kind != KindOmen {
			v -= 3
		}
		if slack < 5 {
			v -= float64(5 - slack)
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
	if foes && r.style == careful && r.health() < 0.75 && s.daysLeft() > (Rows-p.At.Y)/3+3 && !s.omenNear() {
		return false // rest first
	}
	if foes && r.style == careful && isGate(p) && r.tired() && s.daysLeft() > (Rows-p.At.Y)/3+3 {
		return false
	}
	total := r.toward(p.At)
	for _, h := range s.Heroes {
		if h.Done || h.Steps == 0 || h.ID != s.Turn {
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
			r.do(Action{Type: "move", Hero: h.ID, X: best.X, Y: best.Y, With: true})
			return true
		}
	}
	if !foes {
		return false
	}
	// Everybody has to be close enough to join before anybody knocks.
	for _, h := range s.Heroes {
		if dist(h.At, p.At) > 2 {
			return false
		}
	}
	h := s.hero(s.Turn)
	if reach, _ := s.ways(h); h.At != p.At && s.Map.Seen[p.At.index()] && reach[p.At.index()] <= h.Steps {
		r.do(Action{Type: "move", Hero: h.ID, X: p.At.X, Y: p.At.Y})
		return true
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
			case "Pernas descansadas", "O que ficou no gancho", "Levar o machado", "Cinco riscos":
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
			if v.Def == "urso_no_caminho" && c.ID == "acordar" || c.ID == "responder" || c.ID == "atravessar" && v.Def == "perseguicao" {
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
		if p := s.Map.at(h.At); p != nil && p.Def == "ultima_fogueira" {
			r.do(Action{Type: "end_day", Hero: h.ID, All: true})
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
	// Nobody wanted it. What the beasts left stays while there may be a forge ahead.
	for _, x := range s.Bag {
		if k := x.def().Kind; t.Sell[x.UID] > 0 && k != ItemUse && (k != ItemStuff || len(s.Bag) > 12) {
			r.do(Action{Type: "town", Hero: h.ID, Do: "sell", UID: x.UID})
			return true
		}
	}
	// What is worn goes to the smith before it breaks.
	for _, o := range s.Heroes {
		for _, x := range []*Thing{o.Weapon, o.Outfit, o.Shield} {
			if x != nil && x.Max > 0 && x.Dur*5 < x.Max*3 && s.Purse >= t.Mend[x.UID]+t.Inn/2 {
				r.do(Action{Type: "town", Hero: h.ID, Do: "mend", UID: x.UID})
				return true
			}
		}
	}
	hurtBadly := h.HP*2 < h.maxHP() || h.Brasa == 0 && h.HP*4 < h.maxHP()*3
	if hurtBadly && s.Purse >= t.Inn && h.Rested != "inn" && (h.ID == s.Turn || h.Steps == 0) {
		return town("inn", "")
	}
	if t.Bless > 0 && hasStatus(h.Status, StPoison) && s.Purse >= t.Bless {
		return town("bless", "")
	}
	reserve := 2 * t.Inn
	if t.Candle > 0 && s.Candles < MaxCandles && s.Purse >= t.Candle+reserve && s.Candles < 3 {
		return town("candle", "")
	}
	if t.Wood > 0 && s.Purse >= t.Wood+reserve+40 {
		return town("wood", "")
	}
	// The purchase that helps most for its price.
	best, value := "", 0.0
	for _, o := range t.Offers {
		it := item(o.Item)
		if o.Sold || o.Price > s.Purse-reserve || !slices.Contains(gear, it.Kind) {
			continue
		}
		for _, x := range s.Heroes {
			was := thingWorth(x, x.now(it.Kind, 0))
			if it.Kind == ItemTrinket {
				was = min(was, thingWorth(x, x.Trinkets[1]))
			}
			if g := gearWorth(x, o.Item) - was; g > 3 && g > value {
				best, value = o.Item, g
			}
		}
	}
	if best != "" && len(s.Bag) < BagSize {
		return town("buy", best)
	}
	for _, x := range []*Thing{h.Weapon, h.Outfit, h.Shield} {
		if x == nil {
			continue
		}
		if better, ok := t.Forge[x.UID]; ok && (t.Free || s.Purse >= better.Gold+reserve) {
			r.do(Action{Type: "town", Hero: h.ID, Do: "forge", UID: x.UID})
			return true
		}
	}
	count := func(id string) (n int) {
		for _, x := range s.Bag {
			if x.Item == id {
				n++
			}
		}
		return n
	}
	for i, id := range always {
		if count(id) < []int{5, 1, 1}[i] && len(s.Bag) < BagSize && s.Purse >= reserve+t.Offers[i].Price {
			return town("buy", id)
		}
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
	if !v.Stuck && v.Late == "" && v.Ambush >= 60 && r.style == careful {
		how = "ambush"
	}
	r.do(Action{Type: "engage", Hero: h.ID, How: how})
}

func (r *run) loot() {
	s := r.s
	drop := func() {
		i := slices.IndexFunc(s.Bag, func(t *Thing) bool { return !keeps(t.Item) })
		r.do(Action{Type: "drop", UID: s.Bag[i].UID})
	}
	if s.Loot.One && !slices.ContainsFunc(s.Loot.Items, func(i LootItem) bool { return i.By != "" }) {
		best, value := 0, -1.0
		for i, it := range s.Loot.Items {
			for _, h := range s.Heroes {
				if g := thingWorth(h, it.Thing) - thingWorth(h, h.now(it.def().Kind, 0)); g > value {
					best, value = i, g
				}
			}
		}
		for len(s.Bag) >= BagSize {
			drop()
		}
		r.do(Action{Type: "take", Index: best})
	} else if r.style == careful {
		// The spoils that would help somebody go on first; the rest, as it fits.
		for i, it := range s.Loot.Items {
			if it.By != "" || !slices.Contains(gear, it.def().Kind) || it.def().Kind == ItemTrinket {
				continue
			}
			for _, h := range s.Heroes {
				if len(s.Bag) < BagSize && thingWorth(h, it.Thing) > thingWorth(h, h.now(it.def().Kind, 0))+1 {
					r.do(Action{Type: "take", Index: i, Hero: h.ID})
					return
				}
			}
		}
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
	w := h.arm()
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
	// The row: whoever is about to fall steps back while somebody holds the front, and whoever
	// reaches nobody from the back steps up. Once a turn: changing rows is free, and somebody
	// badly hurt who reaches nobody from the back would go back and forth forever.
	if r.style == careful && acts.Row && r.rowed != r.turns+1 {
		r.rowed = r.turns + 1
		others := slices.ContainsFunc(s.standing(), func(o *Hero) bool { return o != h && !o.Back })
		reaches := slices.ContainsFunc(s.foesUp(), func(e *Foe) bool { return s.reachable(h, e) })
		switch {
		case !h.Back && others && h.HP <= threat[h.ID] && h.HP*2 < h.maxHP() && (w.Far || w.Type == TypeSpear || h.HP*4 < h.maxHP()):
			r.do(Action{Type: "row", Hero: h.ID, Row: "tras"})
			return
		case h.Back && !reaches && h.HP*4 >= h.maxHP():
			r.do(Action{Type: "row", Hero: h.ID, Row: "frente"})
			return
		}
	}
	if h.Weapon.broken() {
		best, value := 0, 3.0
		for _, t := range s.Bag {
			if g := thingWorth(h, t); t.def().Kind == ItemWeapon && g > value {
				best, value = t.UID, g
			}
		}
		if best > 0 {
			r.do(Action{Type: "equip", Hero: h.ID, UID: best})
			return
		}
	}
	if acts.Load && r.style != careless {
		r.do(Action{Type: "load", Hero: h.ID})
		return
	}
	if r.style == careful && acts.Class.Why == "" {
		switch h.def().Class {
		case ClassTank:
			if o := s.hero(mostFor); o != nil && o != h && (threat[mostFor] >= o.HP || most >= 10) && h.HP > threat[mostFor]/2 {
				r.do(Action{Type: "class", Hero: h.ID, Ally: mostFor})
				return
			}
		case ClassHealer:
			gone := 0
			for _, o := range s.standing() {
				gone += min(o.maxHP()-o.HP, h.warm(4+h.Level))
			}
			if gone >= 2*h.warm(4+h.Level) && !f.Hush {
				r.do(Action{Type: "class", Hero: h.ID})
				return
			}
		case ClassMage:
			if !f.Ready[h.ID] && len(s.foesUp()) > 0 && s.foesUp()[0].Max > 25 {
				r.do(Action{Type: "class", Hero: h.ID})
				return
			}
		case ClassBard:
			if len(s.standing()) > 1 && s.foesUp()[0].Max > 25 {
				r.do(Action{Type: "class", Hero: h.ID})
				return
			}
		case ClassKnight, ClassHunter:
			if tgt, val := r.target(h, &w.Abilities[0], acts.Abilities[0]); tgt != nil && !w.Abilities[0].helps() && val > 0 {
				if arm, _ := tgt.defense(); arm > 0 || h.is(ClassHunter) {
					r.do(Action{Type: "class", Hero: h.ID, Target: tgt.ID})
					return
				}
			}
		}
	}
	var best Action
	value := -1.0
	for i := range w.Abilities {
		ab := &w.Abilities[i]
		id := acts.Abilities[i].ID
		if acts.Abilities[i].Off != "" {
			continue
		}
		if ab.helps() {
			for _, o := range s.standing() {
				gain := float64(min(o.maxHP()-o.HP, s.mend(h, ab, max(ab.Slots-1, 1))))
				if o.HP <= threat[o.ID] {
					gain *= 1.8
				}
				if ab.All {
					gain = 0
					for _, x := range s.standing() {
						gain += float64(min(x.maxHP()-x.HP, s.mend(h, ab, max(ab.Slots-1, 1))))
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
				if o.HP*3 < o.maxHP() && s.ofKind(id) >= 0 && value < 12 && s.wasted(h, o, id) == "" {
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
		ab := h.rolled(roll)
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
	things := func(h *HeroView) []*Thing {
		return slices.DeleteFunc([]*Thing{h.Weapon, h.Shield, h.Outfit}, func(t *Thing) bool { return t == nil })
	}
	switch v.Phase {
	case PhaseRoad:
		rolling := slices.ContainsFunc(v.Heroes, func(h HeroView) bool { return h.Roll != nil })
		for i := range v.Heroes {
			h := &v.Heroes[i]
			if h.Roll != nil {
				rolls(h)
				continue
			}
			for _, t := range v.Bag {
				if slices.Contains(gear, t.def().Kind) {
					put(Action{Type: "equip", Hero: h.ID, UID: t.UID})
				}
			}
			for _, t := range []*Thing{h.Shield, h.Outfit, h.Trinkets[0], h.Trinkets[1]} {
				if t != nil && len(v.Bag) < v.BagSize {
					put(Action{Type: "unequip", Hero: h.ID, UID: t.UID})
				}
			}
			put(Action{Type: "row", Hero: h.ID, Row: "frente"})
			put(Action{Type: "row", Hero: h.ID, Row: "tras"})
			put(Action{Type: "goal", Hero: h.ID, X: v.Map.Tiles[0].X, Y: v.Map.Tiles[0].Y})
			if v.Turn != h.ID {
				continue
			}
			if !rolling {
				for range 3 {
					put(Action{Type: "end_day", Hero: h.ID})
				}
				if slices.ContainsFunc(v.Heroes, func(o HeroView) bool { return o.ID != h.ID && !o.Done }) {
					put(Action{Type: "wait", Hero: h.ID})
				}
				if !h.Acted {
					put(Action{Type: "ambush", Hero: h.ID})
				}
			}
			if h.Steps <= 0 && !h.Acted {
				put(Action{Type: "march", Hero: h.ID})
			}
			if i := slices.IndexFunc(v.Bag, func(t *Thing) bool { return t.Item == "kit_de_reparo" }); i >= 0 && !h.Acted {
				for _, t := range things(h) {
					if t.Max > 0 && t.Dur < t.Max {
						put(Action{Type: "use", Hero: h.ID, Item: "kit_de_reparo", UID: t.UID})
					}
				}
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
				if t.Frozen {
					if v.Turn == id {
						town("free", "")
					}
					continue
				}
				if v.Purse >= t.Inn && h.Rested != "inn" && !rolling {
					town("inn", "")
				}
				if h.HP < h.Max && v.Purse >= t.Soup {
					town("soup", "")
				}
				if t.Candle > 0 && v.Purse >= t.Candle && v.Candles < v.MaxCandles {
					town("candle", "")
				}
				if t.Wood > 0 && v.Purse >= t.Wood {
					town("wood", "")
				}
				if t.Bless > 0 && v.Purse >= t.Bless && len(h.Status) > 0 {
					town("bless", "")
				}
				for uid, x := range t.Forge {
					if t.Free || v.Purse >= x.Gold {
						put(Action{Type: "town", Hero: id, Do: "forge", UID: uid})
					}
				}
				all := 0
				for uid, n := range t.Mend {
					all += n
					if v.Purse >= n {
						put(Action{Type: "town", Hero: id, Do: "mend", UID: uid})
					}
				}
				if all > 0 && v.Purse >= all {
					put(Action{Type: "town", Hero: id, Do: "mend", All: true})
				}
				for _, o := range t.Offers {
					if !o.Sold && o.Price <= v.Purse && len(v.Bag) < v.BagSize {
						town("buy", o.Item)
					}
				}
				for uid := range t.Sell {
					put(Action{Type: "town", Hero: id, Do: "sell", UID: uid})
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
			if m.Late == "" {
				put(Action{Type: "engage", Hero: m.Hero, How: "ambush"})
			}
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
		if v.Fight.Acts.Row {
			put(Action{Type: "row", Hero: h.ID, Row: map[string]string{"frente": "tras", "tras": "frente"}[v.Fight.Rows[h.ID]]})
		}
		for _, t := range v.Bag {
			if k := t.def().Kind; k == ItemWeapon || k == ItemShield {
				put(Action{Type: "equip", Hero: h.ID, UID: t.UID})
			}
		}
		if v.Fight.Acts.Load {
			put(Action{Type: "load", Hero: h.ID})
		}
		for _, ab := range v.Fight.Acts.Abilities {
			if ab.Off != "" {
				continue
			}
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
			for _, t := range v.Bag {
				if id := t.Item; t.def().Kind == ItemUse && !needsRoad(id) {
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
					for _, a := range c.Aims {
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
				if slices.Contains(gear, it.def().Kind) {
					put(Action{Type: "take", Index: i, Hero: v.Mine[0]})
				}
			}
		}
		if !v.Loot.One || taken {
			put(Action{Type: "move_on"})
		}
		for _, t := range v.Bag {
			if !keeps(t.Item) {
				put(Action{Type: "drop", UID: t.UID})
			}
		}
	case PhaseVote:
		for _, o := range v.Vote.Options {
			if o.Why == "" {
				put(Action{Type: "vote", Option: o.ID})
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
	arms    map[string][2]int // by type of weapon in somebody's hands at the end: journeys, won
	class   map[string][2]int
	fell    map[string]int
	broke   []float64
	gold    []float64 // earned
	smiths  []float64
	kept    []float64 // villages lit at the end
	freed   []float64
	since   [regions][]int
	kinds   map[string]float64
	purse   []float64 // left at the end
	clues   int       // journeys that learned who she was
}

// seats keeps the simulator to half the machine, however many cases run at once.
var seats = make(chan struct{}, max(runtime.NumCPU()/2, 1))

func many(t testing.TB, n int, st style, level string) *tally {
	out := &tally{hero: map[string][2]int{}, wore: map[string][2]int{}, arms: map[string][2]int{}, class: map[string][2]int{}, fell: map[string]int{}, kinds: map[string]float64{}}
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
		for k, x := range r.kinds {
			out.kinds[k] += float64(x) / float64(n)
		}
		for i, d := range r.since {
			if d > 0 {
				out.since[i] = append(out.since[i], d)
			}
		}
		out.broke = append(out.broke, float64(s.Stats.Broken))
		out.gold = append(out.gold, float64(r.earned))
		out.smiths = append(out.smiths, float64(r.smiths))
		out.purse = append(out.purse, float64(s.Purse))
		out.kept = append(out.kept, float64(s.Stats.Villages))
		out.freed = append(out.freed, float64(r.freed))
		if s.clues() >= cluesNeeded {
			out.clues++
		}
		count := func(m map[string][2]int, id string) {
			c := m[id]
			c[0]++
			if s.Won {
				c[1]++
			}
			m[id] = c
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
			count(out.hero, h.ID)
			count(out.class, h.def().Class)
			count(out.arms, h.Weapon.def().Type)
			for _, t := range []*Thing{h.Weapon, h.Shield, h.Outfit, h.Trinkets[0], h.Trinkets[1]} {
				if t != nil {
					on[baseID(t.Item)] = true
				}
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

// more is the rest of what a report says.
func (o *tally) more() string {
	mean := func(l []float64) float64 { return sum(l) / float64(max(len(l), 1)) }
	return fmt.Sprintf("regions from day %d, %d, %d | broke %.1f | gold %.0f, %.0f of it to smiths for mending, %.0f left | villages kept %.1f (freed %.1f) | who she was: %.0f%%",
		median(o.since[1]), median(o.since[2]), median(o.since[3]), mean(o.broke), mean(o.gold), mean(o.smiths), mean(o.purse), mean(o.kept), mean(o.freed), 100*float64(o.clues)/float64(max(o.n, 1)))
}

func rates(m map[string][2]int) string {
	var lines []string
	for id, k := range m {
		lines = append(lines, fmt.Sprintf("%s %.0f%% (%d)", id, 100*float64(k[1])/float64(k[0]), k[0]))
	}
	slices.Sort(lines)
	return strings.Join(lines, ", ")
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
		fmt.Printf("%-20s %s\n   %s\n", c.name, o, o.more())
		if c.st != careful || c.level != Normal {
			fmt.Println("   falls:", o.fell)
			continue
		}
		var lines []string
		fmt.Println("   heroes:", rates(o.hero))
		fmt.Println("   classes:", rates(o.class))
		fmt.Println("   weapons in hand at the end:", rates(o.arms))
		for id, k := range o.wore {
			lines = append(lines, fmt.Sprintf("%3.0f%% %s (%d)", 100*float64(k[1])/float64(k[0]), id, k[0]))
		}
		slices.Sort(lines)
		fmt.Println("   worn by winners who found it:", strings.Join(lines, ", "))
		fmt.Println("   falls:", o.fell)
		lines = nil
		for id, x := range o.kinds {
			lines = append(lines, fmt.Sprintf("%s %.1f", id, x))
		}
		slices.Sort(lines)
		fmt.Println("   fights:", strings.Join(lines, ", "))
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

// TestBalance holds the numbers where they were tuned. The seeds are fixed, so on one machine
// it only changes when the game does; between arm64 and amd64 a few journeys end differently,
// because Go rounds a multiply and add once on one and twice on the other. So no limit sits
// right on what it measures. The careful player here never misreads a number, and people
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
		{"atento, jornada", careful, Normal, 480, 58, 74},
		{"atento, passeio", careful, Easy, 80, 84, 98},
		{"atento, invernada", careful, Hard, 120, 18, 42},
		{"apressado, jornada", hurried, Normal, 80, 0, 8},
		{"distraído, jornada", careless, Normal, 24, 0, 3},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			o := many(t, c.n, c.st, c.level)
			t.Log(o)
			if r := o.rate(); r < c.from || r > c.to {
				t.Errorf("gets to the end %.0f%% of the time, want %.0f to %.0f", r, c.from, c.to)
			}
			if c.st != careful || c.level != Normal {
				return
			}
			if o.fell["invernia"] == 0 {
				t.Error("nobody ever loses the last fight")
			}
			if d := median(o.days); d < 20 || d > 27 {
				t.Errorf("the median win is on day %d, want 20 to 27", d)
			}
			if n := median(o.rounds); n < 3 || n > 4 {
				t.Errorf("a common fight takes %d rounds, want 3 or 4", n)
			}
			if n := median(o.bosses); n < 5 || n > 8 {
				t.Errorf("a guardian takes %d rounds, want 5 to 8", n)
			}
			// The pace: seconds per action, from the plan's budget of an hour and a bit.
			if m := median(o.minutes); m < 60 || m > 80 {
				t.Errorf("a journey takes %.0f minutes, want 60 to 80", m)
			}
			// Things wear, and a smith's bill is felt but never eats the purse.
			if n := sum(o.broke) / float64(o.n); n < 0.3 || n > 4 {
				t.Errorf("%.1f things break in a journey, want 0.3 to 4", n)
			}
			if k := sum(o.smiths) / sum(o.gold); k < 0.04 || k > 0.25 {
				t.Errorf("%.0f%% of the gold goes to smiths, want 4 to 25", 100*k)
			}
			// The third ending is earned, and it can be.
			if k := 100 * float64(o.clues) / float64(o.n); k < 30 || k > 75 {
				t.Errorf("%.0f%% of the journeys learn who she was, want 30 to 75", k)
			}
			if n := sum(o.kept) / float64(o.n); n < 0.8 || n > 2.5 {
				t.Errorf("%.1f villages stand, want 0.8 to 2.5", n)
			}
			for id, k := range o.hero {
				if r := 100 * float64(k[1]) / float64(k[0]); math.Abs(r-o.rate()) > 13 {
					t.Errorf("%s wins %.0f%%, too far from the %.0f%% of everyone", id, r, o.rate())
				}
			}
		})
	}
}

// TestEverythingOfferedWorks presses whatever the screens offer all over the journey: strong
// enough not to fall, a company starts in each region and goes to the end from there.
func TestEverythingOfferedWorks(t *testing.T) {
	t.Parallel()
	reached := map[string]bool{}
	for region := range regions {
		for seed := range uint64(5) {
			rng := rand.New(rand.NewPCG(seed, uint64(region)))
			s, err := Setup([]string{solo}, Options{Difficulty: Easy})
			if err != nil {
				t.Fatal(err)
			}
			r := &run{t: t, s: s, rng: rng, style: careless, shopped: map[string]int{}, seen: map[string]bool{}, lost: map[string]int{}, broke: map[string]int{}, kinds: map[string]int{}}
			for _, i := range rng.Perm(len(heroList))[:PartySize] {
				r.do(Action{Type: "pick", Hero: heroList[i].ID})
			}
			r.do(Action{Type: "depart"})
			for _, h := range s.Heroes {
				h.Life, h.HP, h.Attr = 900, 900, [6]int{95, 95, 95, 95, 95, 95}
				h.At = s.Map.village(region).At
				s.reveal(h)
			}
			s.Purse = 900
			for i := range s.Map.Places {
				if p := &s.Map.Places[i]; p.Kind == KindGate && p.At.region() < region {
					p.Gone = true
				}
			}
			// The last region is walked to the end: the door, her three faces and the vote.
			if region == regions-1 {
				at := s.Map.Places[slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Kind == KindTower })].At
				for range 1500 {
					if r.s.Phase == PhaseRoad {
						h := r.s.hero(r.s.Turn)
						if h.Roll == nil && r.s.undecided() == nil {
							for _, x := range at.around() {
								if terrainCost(r.s.Map.tile(x)) > 0 {
									h.At, h.Steps = x, 9
								}
							}
							r.s.Map.Seen[at.index()] = true
							r.do(Action{Type: "move", Hero: h.ID, X: at.X, Y: at.Y})
						}
					}
					if r.s.Phase == PhaseOver {
						break
					}
					if r.s.Fight != nil {
						for _, e := range r.s.Fight.Foes {
							e.HP = min(e.HP, 20)
						}
					}
					reached[r.s.Phase] = true
					r.anything()
				}
			}
			for n := 0; n < 500 && r.s.Phase != PhaseOver; n++ {
				reached[r.s.Phase] = true
				r.anything()
			}
			reached[r.s.Phase] = true
		}
	}
	for _, p := range []string{PhaseRoad, PhaseMeet, PhaseFight, PhaseLoot, PhaseVote, PhaseOver} {
		if !reached[p] {
			t.Errorf("nobody got to %s", p)
		}
	}
}
