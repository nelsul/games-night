package neve

import (
	"encoding/json"
	"errors"
	"math"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/nelsul/games-night/api/games"
)

// ---- Helpers ----

// loaded is a source of chance kept near one end: rolls of a hundred come out from 0 to 4,
// or from 95 to 99.
type loaded struct{ from, n uint64 }

func (l *loaded) Uint64() uint64 {
	l.n++
	return (l.from+l.n%5)*(math.MaxUint64/100) + 1<<40
}

func lucky() *rand.Rand   { return rand.New(&loaded{from: 0}) }
func unlucky() *rand.Rand { return rand.New(&loaded{from: 95}) }

func onRoad(t *testing.T, heroes ...string) *State {
	t.Helper()
	s, err := Setup([]string{"ana"}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if len(heroes) == 0 {
		heroes = []string{Bento, Coruja, Anselmo}
	}
	for _, h := range heroes {
		must(t, s, Action{Type: "pick", Hero: h})
	}
	must(t, s, Action{Type: "depart"})
	return s
}

func act(s *State, a Action, rng *rand.Rand) error {
	if a.Hero == "" && s.Fight != nil && s.acting() != nil {
		a.Hero = s.acting().ID
	}
	return Apply(s, "ana", true, a, rng)
}

func must(t *testing.T, s *State, a Action, rng ...*rand.Rand) {
	t.Helper()
	r := seeded(1)
	if len(rng) > 0 {
		r = rng[0]
	}
	if err := act(s, a, r); err != nil {
		t.Fatalf("%+v: %v", a, err)
	}
}

func refuse(t *testing.T, s *State, a Action, part string) {
	t.Helper()
	raw, _ := json.Marshal(s)
	var c State
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	err := act(&c, a, seeded(1))
	var ue games.UserError
	if !errors.As(err, &ue) || !strings.Contains(ue.UserMessage(), part) {
		t.Fatalf("%+v: want a refusal with %q, got %v", a, part, err)
	}
}

// brawl puts the company in a fight with nobody having rolled anything yet; the heroes
// have no Brasa, so every roll settles by itself.
func brawl(t *testing.T, s *State, list ...string) {
	t.Helper()
	for _, h := range s.Heroes {
		h.Brasa = 0
	}
	s.startFight(s.Heroes[0], &Fight{Event: -1, From: s.Heroes[0].At, First: "herois"}, list, nil, seeded(3))
}

// until ends turns until it is a hero's.
func until(t *testing.T, s *State, id string) *Hero {
	t.Helper()
	for range 20 {
		if s.Fight == nil {
			t.Fatalf("the fight ended before %s's turn", id)
		}
		if h := s.acting(); h.ID == id {
			return h
		}
		must(t, s, Action{Type: "defend"}, unlucky())
	}
	t.Fatalf("%s never gets a turn", id)
	return nil
}

func has(s *State, kind string, test func(Event) bool) bool {
	return slices.ContainsFunc(s.Events, func(e Event) bool { return e.Type == kind && (test == nil || test(e)) })
}

// ---- Rolls ----

func TestDamageBySlots(t *testing.T) {
	for _, c := range []struct{ amount, hits, slots, want int }{{7, 0, 3, 0}, {7, 1, 3, 2}, {7, 2, 3, 5}, {7, 3, 3, 7}, {9, 1, 4, 2}, {9, 2, 4, 5}, {5, 1, 2, 3}} {
		if got := share(c.amount, c.hits, c.slots); got != c.want {
			t.Errorf("%d with %d of %d: %d, want %d", c.amount, c.hits, c.slots, got, c.want)
		}
	}
	if quarterMore(7) != 9 || quarterMore(8) != 10 {
		t.Error("a Perfect is a quarter more, rounded up")
	}
	heal := &Ability{Heal: 10, Slots: 3}
	if mend(heal, 0) != 4 || mend(heal, 1) != 4 || mend(heal, 3) != 13 {
		t.Error("a cure never gives less than a third")
	}
	if clampChance(200) != 95 || clampChance(-3) != 5 {
		t.Error("chances stay from 5 to 95")
	}
}

// The table of the plan: a Perfect with and without one Brasa to spend.
func TestPerfectOdds(t *testing.T) {
	for _, c := range []struct{ chance, slots, without, with int }{
		{60, 2, 36, 84}, {60, 3, 22, 65}, {60, 4, 13, 48}, {70, 2, 49, 91}, {70, 3, 34, 78}, {70, 4, 24, 65}, {80, 2, 64, 96}, {80, 3, 51, 90}, {80, 4, 41, 82},
	} {
		if a, b := percent(atLeast(c.slots, c.slots, c.chance)), percent(atLeast(c.slots-1, c.slots, c.chance)); a != c.without || b != c.with {
			t.Errorf("%d%% on %d slots: %d / %d, want %d / %d", c.chance, c.slots, a, b, c.without, c.with)
		}
	}
}

func TestRekindle(t *testing.T) {
	s := onRoad(t)
	h := s.hero(Bento)
	r := &Roll{Slots: []Slot{{OK: true}, {}, {}}}
	h.Brasa = 1
	for _, bad := range [][]int{{0}, {1, 1}, {5}, {1, 2}} {
		if s.reignite(h, r, bad) == nil {
			t.Errorf("rekindling %v went through", bad)
		}
	}
	if err := s.reignite(h, r, []int{2}); err != nil || !r.Slots[2].Lit || r.hits() != 2 || h.Brasa != 0 || r.Burned != 1 {
		t.Fatalf("%v %+v", err, r)
	}
}

func TestSparks(t *testing.T) {
	s := onRoad(t)
	h := s.hero(Bento)
	h.Brasa = 0
	for range 4 {
		s.addSpark(h)
	}
	if h.Brasa != 1 || h.Sparks != 0 {
		t.Fatalf("four sparks gave %d Brasa, %d left", h.Brasa, h.Sparks)
	}
	h.Brasa = h.maxBrasa()
	for range 6 {
		s.addSpark(h)
	}
	if h.Sparks != 3 {
		t.Fatalf("with no room sparks stop at 3, not %d", h.Sparks)
	}
}

// ---- Heroes and items ----

func TestHeroes(t *testing.T) {
	for _, d := range heroList {
		sum := 0
		for _, a := range d.Attr {
			sum += a
		}
		if sum != 360 {
			t.Errorf("%s has %d points, not 360", d.Name, sum)
		}
		if item(d.Weapon) == nil || item(d.Outfit) == nil || d.Trinket != "" && item(d.Trinket) == nil {
			t.Errorf("%s starts with something that doesn't exist", d.Name)
		}
		for _, id := range d.Pack {
			if item(id) == nil {
				t.Errorf("%s packs %s", d.Name, id)
			}
		}
		if d.Life != startLife(d.Attr[Vig]) || d.Ending == "" || d.Line == "" || d.About == "" {
			t.Errorf("%s is missing something", d.Name)
		}
	}
}

func TestLevels(t *testing.T) {
	s := onRoad(t, Bento, Anselmo, Dalia)
	b, a := s.hero(Bento), s.hero(Anselmo)
	life, force := b.Life, b.Attr[For]
	s.gainXP(b, 20)
	s.gainXP(a, 16)
	if b.Level != 2 || b.Life != life+5 || b.Attr[For] != force+2 {
		t.Errorf("Bento at level 2: %+v", b)
	}
	if a.Level != 2 || a.XP != 20 {
		t.Error("Anselmo learns a quarter faster")
	}
	s.gainXP(b, 10000)
	if b.Level != MaxLevel {
		t.Errorf("level %d", b.Level)
	}
}

func TestItems(t *testing.T) {
	for id, it := range items {
		if it.ID != id || it.Name == "" {
			t.Errorf("%s has no name", id)
		}
		switch it.Kind {
		case ItemWeapon:
			for _, ab := range it.Abilities {
				if ab.Name == "" || ab.Slots < 1 || ab.Slots > 4 || ab.Power == 0 && ab.Heal == 0 && ab.Sure == nil && ab.Hit == nil && ab.Perfect == nil {
					t.Errorf("%s: %+v does nothing", id, ab)
				}
			}
		case ItemUse:
			if it.Text == "" || it.Price == 0 {
				t.Errorf("%s has no text or price", id)
			}
		}
		if it.Plus {
			if base := item(baseID(id)); it.Abilities[0].Power+it.Abilities[0].Heal != base.Abilities[0].Power+base.Abilities[0].Heal+2 {
				t.Errorf("%s isn't two points better", id)
			}
		}
	}
	price := func(rarity, kind string) (lo, hi int) {
		lo = far
		for _, id := range pool(rarity, kind) {
			lo, hi = min(lo, item(id).Price), max(hi, item(id).Price)
		}
		return
	}
	for _, kind := range []string{ItemWeapon, ItemOutfit, ItemTrinket} {
		_, c := price(RarityCommon, kind)
		gl, gh := price(RarityGood, kind)
		rl, _ := price(RarityRare, kind)
		if c > gl || gh > rl {
			t.Errorf("%s prices don't follow rarity: common up to %d, good %d to %d, rare from %d", kind, c, gl, gh, rl)
		}
	}
	for _, id := range pool(RarityRelic, ItemWeapon, ItemOutfit, ItemTrinket) {
		if item(id).Price != 0 {
			t.Errorf("%s is a relic with a price", id)
		}
	}
}

func TestConsumables(t *testing.T) {
	for _, id := range pool(RarityCommon, ItemUse) {
		for _, fight := range []bool{false, true} {
			s := onRoad(t)
			h := s.hero(Bento)
			s.Bag = []string{id}
			s.Candles = 1
			for _, o := range s.Heroes {
				o.HP, o.Brasa = 5, 0
			}
			if !fight {
				h.Status = put(h.Status, StPoison, 1, false)
				h.At = h.At.around()[0]
			}
			if id == "giz_de_runas" {
				h.Weapon = "ticao_de_baltazar" // chalk is for magic
			}
			if fight {
				brawl(t, s, "javali_ruivo", "javali_ruivo")
				h = until(t, s, Bento)
				h.Status = put(h.Status, StExposed, 0, false)
			}
			a := Action{Type: "use", Hero: Bento, Item: id, Ally: Bento}
			if fight {
				a.Type, a.Target = "item", s.Fight.Foes[0].ID
			}
			if fight && needsRoad(id) || !fight && needsFight(id) {
				refuse(t, s, a, "combate")
				continue
			}
			before, _ := json.Marshal(s)
			must(t, s, a)
			after, _ := json.Marshal(s)
			if len(before) == len(after) && string(before) == string(after) {
				t.Errorf("%s did nothing", id)
			}
			if slices.Contains(s.Bag, id) {
				t.Errorf("%s is still in the bag", id)
			}
			switch id {
			case "pao_de_viagem":
				if want := map[bool]int{true: 13, false: 17}[fight]; !has(s, EvHeal, func(e Event) bool { return e.HP == want }) {
					t.Errorf("bread, in a fight %v, didn't reach %d", fight, want)
				}
			case "bomba_de_fumaca":
				if s.Phase != PhaseRoad || s.Fight != nil {
					t.Errorf("the smoke left them fighting")
				}
			case "vela_benta":
				if s.Candles != 2 {
					t.Error("no candle")
				}
			case "geleia_da_vo":
				if h.Life != h.def().Life+2 {
					t.Error("no jam")
				}
			}
		}
	}
}

func TestGear(t *testing.T) {
	s := onRoad(t)
	s.Bag = []string{"espada_longa_da_guarda", "capa_de_la", "pingente_de_ambar"}
	must(t, s, Action{Type: "equip", Hero: Bento, Item: "espada_longa_da_guarda"})
	must(t, s, Action{Type: "equip", Hero: Bento, Item: "capa_de_la"})
	must(t, s, Action{Type: "equip", Hero: Bento, Item: "pingente_de_ambar", Index: 1})
	h := s.hero(Bento)
	if h.Weapon != "espada_longa_da_guarda" || h.Outfit != "capa_de_la" || h.Trinkets[1] != "pingente_de_ambar" {
		t.Fatalf("%+v", h)
	}
	if !slices.Contains(s.Bag, "espada_de_feira") || !slices.Contains(s.Bag, "gibao_acolchoado") {
		t.Fatal("what came off isn't in the bag")
	}
	must(t, s, Action{Type: "unequip", Hero: Bento, Do: ItemTrinket, Index: 1})
	if h.Trinkets[1] != "" || !slices.Contains(s.Bag, "pingente_de_ambar") {
		t.Fatal("the trinket is still on")
	}
	refuse(t, s, Action{Type: "unequip", Hero: Bento, Do: ItemWeapon}, "desarmado")
	refuse(t, s, Action{Type: "equip", Hero: Bento, Item: "ticao_de_baltazar"}, "alforje")
	s.Bag = append(s.Bag, "arco_de_nuno")
	refuse(t, s, Action{Type: "drop", Hero: Bento, Item: "arco_de_nuno"}, "larga")
}

// ---- Fights ----

func TestWhoJoins(t *testing.T) {
	s := onRoad(t)
	s.Heroes[2].At = Hex{s.Heroes[0].At.X, 4}
	brawl(t, s, "javali_ruivo")
	if len(s.Fight.Heroes) != 2 || slices.Contains(s.Fight.Heroes, s.Heroes[2].ID) {
		t.Fatalf("in the fight: %v", s.Fight.Heroes)
	}
	refuse(t, s, Action{Type: "defend", Hero: s.Heroes[2].ID}, "vez")
}

func TestAmbush(t *testing.T) {
	for _, good := range []bool{true, false} {
		s := onRoad(t)
		h := s.hero(Coruja)
		for _, o := range s.Heroes {
			o.Brasa = 0
		}
		g := s.Map.add(Place{Kind: KindGroup, At: h.At.around()[0], Foes: []string{"javali_ruivo"}})
		s.Map.Tiles[g.At.index()] = Road
		from := h.At
		must(t, s, Action{Type: "move", Hero: Coruja, X: g.At.X, Y: g.At.Y})
		if s.Phase != PhaseMeet || s.Meeting.From != from {
			t.Fatalf("no meeting: %+v", s.Meeting)
		}
		refuse(t, s, Action{Type: "engage", Hero: Bento, How: "fight"}, "Coruja")
		rng := unlucky()
		if good {
			rng = lucky()
		}
		must(t, s, Action{Type: "engage", Hero: Coruja, How: "ambush"}, rng)
		if s.Phase != PhaseFight || (s.Fight.First == "herois") != good || good && s.Fight.Order[0].Hero == "" || !good && s.Fight.Order[0].Foe == 0 {
			t.Fatalf("ambush worked %v: %+v", good, s.Fight.Order)
		}
	}
}

func TestRetreatFromMeeting(t *testing.T) {
	s := onRoad(t)
	h := s.hero(Bento)
	from := h.At
	g := s.Map.add(Place{Kind: KindGroup, At: from.around()[0], Foes: []string{"javali_ruivo"}})
	s.Map.Tiles[g.At.index()] = Road
	must(t, s, Action{Type: "move", Hero: Bento, X: g.At.X, Y: g.At.Y})
	must(t, s, Action{Type: "engage", Hero: Bento, How: "retreat"})
	if s.Phase != PhaseRoad || h.At != from || h.Steps != 0 {
		t.Fatalf("retreat: %+v", h)
	}
}

func TestTurnOrder(t *testing.T) {
	s := onRoad(t)
	for _, h := range s.Heroes {
		h.Brasa = 0
	}
	s.startFight(s.Heroes[0], &Fight{}, []string{"corvo_do_restolho", "espantalho_torto"}, nil, seeded(1))
	speed := func(x Turn) int {
		if x.Hero != "" {
			return s.hero(x.Hero).attr(s, Pre)
		}
		return s.foe(x.Foe).def().Speed
	}
	for i := 1; i < len(s.Fight.Order); i++ {
		if speed(s.Fight.Order[i]) > speed(s.Fight.Order[i-1]) {
			t.Fatalf("out of order: %+v", s.Fight.Order)
		}
	}
}

func TestStatuses(t *testing.T) {
	list := put(nil, StBleed, 2, false)
	list = put(list, StBleed, 1, false)
	if len(list) != 1 || list[0].N != 2 {
		t.Fatalf("the larger number stays: %+v", list)
	}
	for id, turns := range statusTurns {
		l := put(nil, id, 1, false)
		for i := range turns {
			if len(l) == 0 {
				t.Fatalf("%s is gone after %d turns", id, i)
			}
			l = age(l)
		}
		if len(l) != 0 {
			t.Errorf("%s lasts more than %d turns", id, turns)
		}
		if statusNames[id] == "" || statusTexts[id] == "" {
			t.Errorf("%s has no words", id)
		}
	}
	s := onRoad(t)
	brawl(t, s, "javali_ruivo")
	h := until(t, s, Bento)
	base := s.odds(h, &item(h.Weapon).Abilities[0], nil, false)
	for id, d := range map[string]int{StInspired: 10, StRattled: -10, StSlow: -10} {
		h.Status = put(nil, id, 0, false)
		s.Fight.Boost = false
		if got := s.odds(h, &item(h.Weapon).Abilities[0], nil, false); got-clampChance(base-20+d) > 1 && got-(base+d) != 0 {
			t.Errorf("%s changes the chance from %d to %d", id, base, got)
		}
	}
	e := s.Fight.Foes[0]
	ab := &item(h.Weapon).Abilities[0]
	h.Status = nil
	plain := s.blow(h, ab, e, 3, false, false)
	h.Status = put(nil, StWeak, 0, false)
	if s.blow(h, ab, e, 3, false, false) >= plain {
		t.Error("Fraco doesn't weaken")
	}
	h.Status = nil
	e.Status = put(nil, StExposed, 0, false)
	if s.blow(h, ab, e, 3, false, false) != plain+2 {
		t.Error("Exposto is 2 less armor")
	}
	e.Status = put(nil, StProtected, 0, false)
	if s.blow(h, ab, e, 3, false, false) != plain-2 {
		t.Error("Protegido is 2 more armor")
	}
	e.Status = nil
	h.Status = put(nil, StPoison, 3, false)
	hp := h.HP
	if s.wake(h); h.HP != hp-3 {
		t.Error("the poison didn't bite")
	}
	h.Status = put(nil, StStunned, 0, false)
	if s.wake(h) || hasStatus(h.Status, StStunned) {
		t.Error("a stunned hero acted")
	}
	h.Status = put(nil, StMuted, 0, false)
	refuse(t, s, Action{Type: "class", Hero: Bento, Ally: Coruja}, "calado")
}

func TestInterpose(t *testing.T) {
	s := onRoad(t)
	brawl(t, s, "javali_ruivo")
	until(t, s, Bento)
	e := s.Fight.Foes[0]
	e.Target = Coruja
	must(t, s, Action{Type: "class", Hero: Bento, Ally: Coruja}, unlucky())
	if !has(s, EvCover, nil) {
		t.Fatal("nobody covers anyone")
	}
	s.Fight.Cover = Cover{By: Bento, For: Coruja}
	e.Target = Coruja
	if s.victim(e).ID != Bento {
		t.Fatal("the blow doesn't land on Bento")
	}
}

func TestStubborn(t *testing.T) {
	s := onRoad(t)
	brawl(t, s, "javali_ruivo")
	h := s.hero(Bento)
	s.hurt(h, 500, Event{Type: EvHit})
	if h.HP != 1 {
		t.Fatalf("Bento has %d", h.HP)
	}
	s.hurt(h, 500, Event{Type: EvHit})
	if h.HP != 0 {
		t.Fatal("only once a fight")
	}
}

func TestClasses(t *testing.T) {
	// Isolda's blow ignores armor; Coruja's failures roll again; Anselmo's next spell is
	// Perfect; Dália cures without rolling; Quim still acts after using something.
	s := onRoad(t, Isolda, Coruja, Anselmo)
	brawl(t, s, "cavaleiro_afogado", "cavaleiro_afogado")
	h := until(t, s, Isolda)
	e := s.Fight.Foes[0]
	ab := &item(h.Weapon).Abilities[0]
	want := e.HP - s.blow(h, ab, e, 3, false, true)
	if s.blow(h, ab, e, 3, false, true) <= s.blow(h, ab, e, 3, false, false) {
		t.Fatal("armor still counts")
	}
	must(t, s, Action{Type: "class", Target: e.ID}, lucky())
	if e.HP != want {
		t.Errorf("Isolda left it with %d, want %d", e.HP, want)
	}
	h = until(t, s, Anselmo)
	must(t, s, Action{Type: "class"}, unlucky())
	if !s.Fight.Ready {
		t.Fatal("Anselmo prepared nothing")
	}
	h = until(t, s, Anselmo)
	h.HP = h.maxHP()
	s.Events = nil
	must(t, s, Action{Type: "ability", Ability: "basica", Target: s.foesUp()[0].ID}, unlucky())
	if !has(s, EvRoll, func(e Event) bool { return e.Hero == Anselmo && e.Perfect }) {
		t.Error("the prepared spell wasn't Perfect")
	}
	refuse(t, s, Action{Type: "class", Hero: until(t, s, Anselmo).ID}, "já foi usada")

	s = onRoad(t, Dalia, Quim, Bento)
	brawl(t, s, "cavaleiro_afogado")
	for _, o := range s.Heroes {
		o.HP = 10
	}
	until(t, s, Dalia)
	hp := s.hero(Bento).HP
	s.Events = nil
	must(t, s, Action{Type: "class"}, unlucky())
	if !has(s, EvHeal, func(e Event) bool { return e.Hero == Bento && e.HP == hp+5 }) {
		t.Error("Dália's bell didn't cure 5")
	}
	h = until(t, s, Quim)
	s.Bag = []string{"pao_de_viagem"}
	must(t, s, Action{Type: "class", Item: "pao_de_viagem", Ally: Quim})
	if s.acting() != h {
		t.Error("Quim lost the turn")
	}
}

func TestFlee(t *testing.T) {
	s := onRoad(t)
	h := s.hero(Bento)
	from := h.At
	g := s.Map.add(Place{Kind: KindGroup, At: from.around()[0], Foes: []string{"cavaleiro_afogado"}})
	s.Map.Tiles[g.At.index()] = Road
	id, at := g.ID, g.At
	must(t, s, Action{Type: "move", Hero: Bento, X: at.X, Y: at.Y})
	for _, o := range s.Heroes {
		o.Brasa = 0
	}
	must(t, s, Action{Type: "engage", Hero: Bento, How: "fight"}, seeded(2))
	s.Fight.Foes[0].HP = 20
	for s.Phase == PhaseFight {
		must(t, s, Action{Type: "flee"}, lucky())
	}
	if s.Phase != PhaseRoad || h.At != from {
		t.Fatalf("phase %s, Bento at %v", s.Phase, h.At)
	}
	if p := s.Map.place(id); p.Gone || len(p.HP) != 1 || p.HP[0] != 20 {
		t.Fatalf("the creature should stay as it was: %+v", p)
	}
}

func TestFallenHeroes(t *testing.T) {
	for _, candles := range []int{1, 0} {
		s := onRoad(t)
		s.Candles = candles
		brawl(t, s, "raposa_gatuna")
		b := s.hero(Bento)
		b.HP = 0
		s.Fight.Foes[0].HP = 1
		until(t, s, Coruja)
		must(t, s, Action{Type: "ability", Ability: "basica", Target: s.Fight.Foes[0].ID}, lucky())
		if s.Phase != PhaseLoot || b.HP < 1 || s.Candles != 0 {
			t.Fatalf("phase %s, Bento %d, %d candles", s.Phase, b.HP, s.Candles)
		}
		if want := map[int]int{1: 1, 0: 3}[candles]; s.Day != want {
			t.Errorf("with %d candles it is day %d, want %d", candles, s.Day, want)
		}
	}
}

func TestDefeat(t *testing.T) {
	s := onRoad(t)
	haven := s.Haven
	g := s.Map.add(Place{Kind: KindGroup, At: haven.around()[0], Foes: []string{"cavaleiro_afogado"}})
	s.Map.Tiles[g.At.index()] = Road
	id := g.ID
	must(t, s, Action{Type: "move", Hero: Bento, X: g.At.X, Y: g.At.Y})
	must(t, s, Action{Type: "engage", Hero: Bento, How: "fight"}, unlucky())
	s.Fight.Foes[0].HP = 5
	s.Fight.Used["teimoso"] = true
	for _, h := range s.Heroes {
		h.HP = 0
	}
	s.settled(seeded(1))
	if s.Phase != PhaseRoad || s.Candles != 0 {
		t.Fatalf("phase %s, %d candles", s.Phase, s.Candles)
	}
	for _, h := range s.Heroes {
		if h.At != haven || h.HP < 1 {
			t.Fatalf("%s at %v with %d", h.ID, h.At, h.HP)
		}
	}
	if s.Map.place(id).HP != nil {
		t.Fatal("the creatures should be whole again")
	}
}

func TestTraits(t *testing.T) {
	s := onRoad(t, Bento, Anselmo, Coruja)
	brawl(t, s, "espantalho_torto", "eco_da_bruma", "garca_cinzenta", "gelido")
	b, a, c := s.hero(Bento), s.hero(Anselmo), s.hero(Coruja)
	straw, ghost, bird, stone := s.Fight.Foes[0], s.Fight.Foes[1], s.Fight.Foes[2], s.Fight.Foes[3]
	spell, cut := &Ability{Power: 10, Slots: 2, Magic: true}, &Ability{Power: 10, Slots: 2}
	if n := s.blow(a, spell, straw, 1, false, false); n != 7 {
		t.Errorf("dry straw: %d", n)
	}
	if n := s.blow(b, cut, ghost, 1, false, false); n != 2 {
		t.Errorf("no body: %d", n)
	}
	if s.blow(b, cut, stone, 1, true, false)-s.blow(b, cut, stone, 1, false, false) != 3 {
		t.Error("brittle to the heat")
	}
	bird.Aloft = true
	if reachable(item(b.Weapon), bird) || !reachable(item(c.Weapon), bird) {
		t.Error("only ranged weapons reach what flies")
	}
}

func TestFoesAreWhole(t *testing.T) {
	for id, f := range foes {
		if f.Name == "" || len(f.Moves) == 0 || len(f.Pattern) == 0 || f.Life == 0 {
			t.Errorf("%s is missing something", id)
		}
		for _, i := range f.Pattern {
			if i < 0 || i >= len(f.Moves) {
				t.Errorf("%s has no move %d", id, i)
			}
		}
		for i := range f.Moves {
			if m := &f.Moves[i]; m.Name == "" || moveText(m, 0) == "" {
				t.Errorf("%s: a move with no words", id)
			}
		}
	}
	for r, list := range groups {
		if len(list) != 6 {
			t.Errorf("region %d has %d groups", r, len(list))
		}
		for _, g := range list {
			for _, id := range g {
				if foes[id] == nil {
					t.Errorf("no %s", id)
				}
			}
		}
	}
}

// What a creature shows is what it does: the same move, on the same hero, for no more than
// the damage announced.
func TestIntents(t *testing.T) {
	for id, def := range foes {
		s := onRoad(t)
		brawl(t, s, id)
		e := s.Fight.Foes[0]
		for i := range def.Pattern {
			for _, h := range s.Heroes {
				h.HP, h.Life = 500, 500
			}
			s.Fight.Guard = map[string]bool{}
			e.Step, e.HP = i, e.Max
			s.plan(e, seeded(uint64(i)))
			in := s.intent(e)
			s.Events = nil
			s.foeTurn(e, lucky())
			if e.Move < 0 {
				continue
			}
			i := slices.IndexFunc(s.Events, func(ev Event) bool { return ev.Type == EvAct && ev.Foe == e.ID })
			if i < 0 || s.Events[i].Text != in.Name || in.Target != "" && s.Events[i].Hero != in.Target {
				t.Fatalf("%s announced %+v and did %+v", id, in, s.Events)
			}
			if has(s, EvHit, func(ev Event) bool { return ev.FromFoe == e.ID && in.Kind != "estado" && ev.Amount > in.Max }) {
				t.Errorf("%s hits harder than the %d it announced: %+v", id, in.Max, s.Events)
			}
		}
	}
}

func TestInvernia(t *testing.T) {
	s := onRoad(t)
	s.Marks = []string{"a", "b", "c", "d"}
	brawl(t, s, "invernia")
	s.hero(Bento).HP = 0
	s.Fight.Foes[0].HP = 1
	h := until(t, s, Coruja)
	h.HP = 1
	must(t, s, Action{Type: "ability", Ability: "basica", Target: s.Fight.Foes[0].ID}, lucky())
	if s.Phase != PhaseFight || len(s.foesUp()) != 1 || s.foesUp()[0].Def != "coracao_da_invernia" {
		t.Fatal("the heart didn't show")
	}
	if s.hero(Bento).HP == 0 || !has(s, EvPhase2, nil) {
		t.Error("the bell should lift the fallen")
	}
	s.foesUp()[0].HP = 1
	until(t, s, Coruja)
	must(t, s, Action{Type: "ability", Ability: "basica", Target: s.foesUp()[0].ID}, lucky())
	if s.Phase != PhaseBell {
		t.Fatalf("phase %s", s.Phase)
	}
	ringer := s.ringer().ID
	for _, o := range s.Heroes {
		if o.ID != ringer {
			refuse(t, s, Action{Type: "ring", Hero: o.ID}, "Quem toca")
		}
	}
	must(t, s, Action{Type: "ring", Hero: ringer})
	if s.Phase != PhaseOver || !s.Won {
		t.Fatal("the bell rang and nothing ended")
	}
}

// ---- The road ----

func TestWalking(t *testing.T) {
	s := onRoad(t, Isolda, Coruja, Bento)
	if s.steps(s.hero(Isolda)) != 5 || s.steps(s.hero(Bento)) != 4 {
		t.Error("Isolda walks 5, everyone else 4")
	}
	for tile, want := range map[string]int{Road: 1, Field: 1} {
		if terrainCost(tile) != want {
			t.Errorf("%s costs %d", tile, terrainCost(tile))
		}
	}
	h := s.hero(Bento)
	x := Hex{3, 2}
	s.Map.Tiles[x.index()] = Drift
	before := s.ground(x)
	s.Day = s.level().Snow + 1
	if before != 2 || s.ground(x) != 3 {
		t.Errorf("a drift costs %d, and %d after the snow", before, s.ground(x))
	}
	s.Map.Tiles[x.index()] = Swamp
	s.Flags[flagMist] = 1
	if s.ground(x) != 1 {
		t.Error("whoever reads the mist crosses marsh in 1")
	}
	refuse(t, s, Action{Type: "move", Hero: Bento, X: 3, Y: 30}, "viu")
	refuse(t, s, Action{Type: "march", Hero: Bento}, "acabam")
	h.Steps, h.Brasa = 0, 0
	must(t, s, Action{Type: "march", Hero: Bento}, lucky())
	if h.Steps != 2 {
		t.Errorf("a good march gives 2 steps, not %d", h.Steps)
	}
	refuse(t, s, Action{Type: "march", Hero: Bento}, "já fez")
}

func TestNights(t *testing.T) {
	s := onRoad(t)
	away := Hex{s.Heroes[0].At.X, 5}
	s.Map.Places = nil
	for _, h := range s.Heroes {
		h.At, h.HP, h.Brasa = away, 5, 0
	}
	must(t, s, Action{Type: "end_day", Hero: Bento})
	must(t, s, Action{Type: "end_day", Hero: Coruja})
	if s.Day != 1 {
		t.Fatal("the day turned without everyone")
	}
	must(t, s, Action{Type: "wake", Hero: Coruja})
	must(t, s, Action{Type: "end_day", Hero: Anselmo, All: true})
	if s.Day != 2 || s.Stats.Camps != 1 {
		t.Fatalf("day %d, %d camps", s.Day, s.Stats.Camps)
	}
	for _, h := range s.Heroes {
		if h.HP != 5+h.maxHP()*15/100 || h.Brasa != 1 || h.Done || h.Steps != s.steps(h) {
			t.Errorf("%s woke with %d life, %d Brasa, %d steps", h.ID, h.HP, h.Brasa, h.Steps)
		}
	}
	// By a fire, everything comes back; on a cold night, out in the open, a Brasa goes.
	s.Bag = append(s.Bag, "lenha_seca")
	must(t, s, Action{Type: "use", Hero: Bento, Item: "lenha_seca"})
	must(t, s, Action{Type: "end_day", Hero: Bento, All: true})
	if h := s.hero(Bento); h.Brasa != h.maxBrasa() {
		t.Error("the fire gives every Brasa back")
	}
	s.Day = s.level().Snow + 1
	h := s.hero(Bento)
	h.Brasa = 2
	s.hero(Coruja).At, s.hero(Anselmo).At = Hex{0, 9}, Hex{6, 9}
	s.hero(Coruja).Brasa = 0
	hp := s.hero(Coruja).HP
	must(t, s, Action{Type: "end_day", Hero: Bento, All: true})
	if h.Brasa != 1 {
		t.Errorf("the cold left Bento with %d Brasa", h.Brasa)
	}
	if c := s.hero(Coruja); c.HP != min(hp+c.maxHP()*10/100, c.maxHP())-4 {
		t.Errorf("without Brasa the cold takes 4 life: %d to %d", hp, c.HP)
	}
}

func TestSeasonsAndClose(t *testing.T) {
	s := onRoad(t)
	seen := []string{}
	for d := 1; d <= s.level().Close; d++ {
		if x := s.season(d); len(seen) == 0 || seen[len(seen)-1] != x {
			seen = append(seen, x)
		}
	}
	if !slices.Equal(seen, []string{SeasonGold, SeasonLeaves, SeasonFrost, SeasonSnow}) {
		t.Errorf("seasons: %v", seen)
	}
	s.Day = s.level().Snow
	if s.snowing() {
		t.Error("it snows from the night of that day on")
	}
	s.Omens = nil
	s.Day = s.level().Close
	must(t, s, Action{Type: "end_day", Hero: Bento, All: true})
	if s.Phase != PhaseOver || s.Won {
		t.Fatal("the pass didn't close")
	}
	if o := s.Outcome(); o == nil || !strings.HasPrefix(o.Summary, "A neve fechou o passo") {
		t.Errorf("%+v", s.Outcome())
	}
}

func TestOmens(t *testing.T) {
	s := onRoad(t)
	s.Day = s.Omens[0].Day - 1
	must(t, s, Action{Type: "end_day", Hero: Bento, All: true})
	o := s.Omens[0]
	p := s.Map.place(o.Place)
	if !o.Awake || p == nil || dist(p.At, s.Heroes[0].At) < 2 {
		t.Fatalf("%+v %+v", o, p)
	}
	d := dist(p.At, s.Heroes[0].At)
	for _, h := range s.Heroes {
		h.At = s.Map.village(0).At
	}
	must(t, s, Action{Type: "end_day", Hero: Bento, All: true})
	if s.Phase == PhaseRoad && dist(s.Map.place(o.Place).At, s.Heroes[0].At) > d {
		t.Error("the omen walked away")
	}
}

// ---- Villages ----

func TestVillage(t *testing.T) {
	s := onRoad(t, Bento, Quim, Dalia)
	p := s.Map.village(0)
	b, q := s.hero(Bento), s.hero(Quim)
	if s.price(p, 45) != 36 {
		t.Errorf("Quim's price for a candle: %d", s.price(p, 45))
	}
	q.At = Hex{q.At.X, 3}
	if s.price(p, 45) != 45 {
		t.Error("without Quim it is the full price")
	}
	s.Omens = []Omen{{Def: "fome_de_inverno", Awake: true}}
	if s.price(p, 12) != 18 {
		t.Error("the hunger makes everything half again as expensive")
	}
	s.Omens = nil
	s.Purse = 0
	refuse(t, s, Action{Type: "town", Hero: Bento, Do: "candle"}, "custa 45")
	refuse(t, s, Action{Type: "town", Hero: Quim, Do: "soup"}, "vila")
	refuse(t, s, Action{Type: "town", Hero: Bento, Do: "forge"}, "forja")
	s.Purse = 100
	c := s.Candles
	must(t, s, Action{Type: "town", Hero: Bento, Do: "candle"})
	if s.Candles != c+1 || s.Purse != 55 {
		t.Fatalf("%d candles, %d gold", s.Candles, s.Purse)
	}
	refuse(t, s, Action{Type: "town", Hero: Bento, Do: "candle"}, "não há mais")
	s.Bag = []string{"cota_de_malha"}
	must(t, s, Action{Type: "town", Hero: Bento, Do: "sell", Item: "cota_de_malha"})
	if s.Purse != 55+item("cota_de_malha").Price/4 {
		t.Errorf("sold for %d", s.Purse-55)
	}
	b.HP, b.Brasa = 3, 0
	must(t, s, Action{Type: "town", Hero: Bento, Do: "inn"})
	if b.HP != b.maxHP() || b.Brasa != b.maxBrasa() || !b.Done {
		t.Errorf("after the inn: %+v", b)
	}
	s.Bag = []string{"ticao_de_baltazar"}
	refuse(t, s, Action{Type: "town", Hero: Bento, Do: "sell", Item: "ticao_de_baltazar"}, "compra")
	extra := 0
	for _, o := range p.Offers {
		if o.Extra {
			extra++
			refuse(t, s, Action{Type: "town", Hero: Bento, Do: "buy", Item: o.Item}, "venda")
		}
	}
	if extra != 1 {
		t.Errorf("%d offers only for Quim", extra)
	}
	f := s.Map.village(1)
	b.At, b.Done = f.At, false
	s.Purse = 100
	must(t, s, Action{Type: "town", Hero: Bento, Do: "forge"})
	if b.Weapon != "espada_de_feira+" || s.Purse != 70 {
		t.Errorf("%s, %d", b.Weapon, s.Purse)
	}
	refuse(t, s, Action{Type: "town", Hero: Bento, Do: "forge"}, "já passou")
}

func TestQuests(t *testing.T) {
	for id, def := range questDefs {
		s := onRoad(t)
		s.Bag = nil
		p := s.Map.village(def.Region)
		p.Quest = id
		s.Heroes[0].At = p.At
		town := p.At
		must(t, s, Action{Type: "town", Hero: Bento, Do: "quest"})
		if s.Map.at(town).Quest != "" || len(s.Quests) != 1 {
			t.Fatalf("%s wasn't taken", id)
		}
		if len(def.Foes) > 0 {
			if g := s.Map.place(s.Quests[0].Place); g == nil || g.At.region() != def.Region || g.For != id {
				t.Errorf("%s put nobody on the map", id)
			}
		}
		gold := s.Purse
		s.questDone(id, seeded(1))
		if !s.Quests[0].Done || s.Purse != gold+def.Gold {
			t.Errorf("%s paid %d", id, s.Purse-gold)
		}
		s.questDone(id, seeded(1))
		if s.Purse != gold+def.Gold {
			t.Errorf("%s paid twice", id)
		}
	}
	// The errands that are a delivery settle on arrival.
	s := onRoad(t)
	s.Quests = []Quest{{Def: "carta_para_a_carvoaria"}, {Def: "lenha_para_o_refugio"}}
	s.Bag = []string{"fardo_de_lenha", "fardo_de_lenha"}
	s.Heroes[0].At = s.Map.village(1).At
	s.arrive(s.Heroes[0], seeded(1))
	s.Heroes[0].At = s.Map.village(3).At
	s.arrive(s.Heroes[0], seeded(1))
	if !s.Quests[0].Done || !s.Quests[1].Done || len(s.Bag) != 0 {
		t.Errorf("%+v, bag %v", s.Quests, s.Bag)
	}
}

// ---- Events, landmarks and sites ----

// visit puts a hero in front of a place.
func visit(s *State, h *Hero, kind, def string) *Place {
	for p := s.Map.at(h.At); p != nil; p = s.Map.at(h.At) {
		p.At = Hex{0, Rows - 1} // out of the way
	}
	p := s.Map.add(Place{Kind: kind, At: h.At, Def: def})
	s.enter(h, p, seeded(1))
	return p
}

func TestEveryChoice(t *testing.T) {
	for id, def := range eventDefs {
		for i := range def.Choices {
			c := &def.Choices[i]
			for _, good := range []bool{true, false} {
				if !good && c.Slots == 0 {
					continue
				}
				who, other := Bento, Anselmo
				if c.Only != "" {
					who = c.Only
				}
				if who == Anselmo {
					other = Coruja
				}
				third := Dalia
				if who == Dalia {
					third = Bento
				}
				s := onRoad(t, who, other, third)
				s.Purse = 100
				s.Bag = []string{"pao_de_viagem"}
				h := s.hero(who)
				for _, o := range s.Heroes {
					o.At, o.Brasa, o.HP = Hex{3, 13}, 0, 12
				}
				s.Map.Tiles[h.At.index()] = Road
				p := visit(s, h, KindEvent, id)
				pid := p.ID
				shown := s.busyView(h, h.Owner).Choices
				if !slices.ContainsFunc(shown, func(v ChoiceView) bool { return (v.ID == c.ID || v.Option == c.ID) && v.Why == "" }) {
					t.Fatalf("%s: %s isn't offered", id, c.ID)
				}
				if c.Only != "" {
					o := s.hero(other)
					o.Busy = h.Busy
					if slices.ContainsFunc(s.busyView(o, solo).Choices, func(v ChoiceView) bool { return v.ID == c.ID }) {
						t.Errorf("%s: %s is offered to %s", id, c.ID, other)
					}
					refuse(t, s, Action{Type: "choose", Hero: other, Option: c.ID}, "não existe")
					o.Busy = nil
				}
				rng := unlucky()
				if good {
					rng = lucky()
				}
				must(t, s, Action{Type: "choose", Hero: who, Option: c.ID}, rng)
				switch {
				case s.Phase == PhaseFight || s.Phase == PhaseLoot:
				case h.Busy == nil && s.Day > 1:
				case h.Busy == nil || !h.Busy.Over || h.Busy.Text == "":
					t.Errorf("%s: %s, good %v, ends without a word: %+v", id, c.ID, good, h.Busy)
				}
				if !s.Map.place(pid).Gone && c.ID != "ouvir" {
					t.Errorf("%s: %s left it on the map", id, c.ID)
				}
				for _, o := range s.Heroes {
					if o.HP < 1 && s.Fight == nil {
						t.Errorf("%s: %s killed %s on the road", id, c.ID, o.ID)
					}
				}
			}
		}
	}
	for r, list := range regionEvents {
		for _, id := range list {
			if eventDefs[id] == nil {
				t.Errorf("region %d: no event %s", r, id)
			}
		}
	}
}

func TestLastFire(t *testing.T) {
	s := onRoad(t)
	h := s.hero(Bento)
	s.hero(Coruja).At = Hex{h.At.X, 6}
	p := visit(s, h, KindEvent, "ultima_fogueira")
	must(t, s, Action{Type: "choose", Hero: Bento, Option: "acender"})
	if p.Gone || len(s.Map.Fires) != 1 {
		t.Fatal("without the three it is only a fire for the night")
	}
	s.hero(Coruja).At = h.At
	s.enter(h, p, seeded(1))
	for _, o := range s.Heroes {
		o.HP, o.Brasa = 1, 0
	}
	must(t, s, Action{Type: "choose", Hero: Bento, Option: "acender"})
	for _, o := range s.Heroes {
		if o.HP != o.maxHP() || o.Brasa != o.maxBrasa() {
			t.Errorf("%s left the fire with %d and %d", o.ID, o.HP, o.Brasa)
		}
	}
}

func TestLandmarks(t *testing.T) {
	if len(markDefs) != totalMarks {
		t.Fatalf("%d landmarks", len(markDefs))
	}
	for id, def := range markDefs {
		for _, side := range []string{"a", "b"} {
			s := onRoad(t)
			h := s.hero(Bento)
			for _, o := range s.Heroes {
				o.HP = 5
			}
			visit(s, h, KindMark, id)
			before := ViewOf(s, "ana")
			must(t, s, Action{Type: "choose", Hero: Bento, Option: side, Ally: Bento})
			after := ViewOf(s, "ana")
			a, _ := json.Marshal([]any{before.Heroes, before.Candles, before.Bag, before.Effects})
			b, _ := json.Marshal([]any{after.Heroes, after.Candles, after.Bag, after.Effects})
			for _, o := range s.Heroes {
				o.Busy = nil
			}
			if string(a) == string(b) || !slices.Equal(s.Marks, []string{id}) {
				t.Errorf("%s %s gave nothing", def.Name, side)
			}
			if err := act(s, Action{Type: "choose", Hero: Bento, Option: side}, seeded(1)); err == nil {
				t.Errorf("%s was blessed twice", def.Name)
			}
		}
	}
}

func TestSites(t *testing.T) {
	for id, def := range siteDefs {
		for _, good := range []bool{true, false} {
			s := onRoad(t)
			s.Bag = nil
			h := s.hero(Bento)
			p := visit(s, h, KindSite, id)
			pid := p.ID
			for i, room := range def.Rooms {
				if got := s.Map.place(pid); got.Room != i || got.Gone {
					t.Fatalf("%s: in room %d, want %d", id, got.Room, i)
				}
				for _, o := range s.Heroes {
					o.Brasa = 0
				}
				a := Action{Type: "choose", Hero: Bento, Option: "x"}
				if room.Slots > 0 {
					a.Ally = Coruja
				}
				rng := unlucky()
				if good {
					rng = lucky()
				}
				must(t, s, a, rng)
				if len(room.Foes) > 0 {
					for _, e := range s.Fight.Foes {
						e.HP = 0
					}
					s.settled(seeded(1))
					must(t, s, Action{Type: "move_on"})
				}
			}
			p = s.Map.place(pid)
			last := def.Rooms[len(def.Rooms)-1]
			if !p.Gone || len(s.Bag) == 0 || last.Relic != "" && !slices.Contains(s.Bag, last.Relic) || last.Flag != "" && s.Flags[last.Flag] == 0 {
				t.Errorf("%s ended with %v, %v", id, s.Bag, s.Flags)
			}
		}
	}
}

func TestOneAtATime(t *testing.T) {
	s := onRoad(t)
	p := visit(s, s.hero(Bento), KindSite, "torre_torta")
	s.enter(s.hero(Coruja), p, seeded(1))
	must(t, s, Action{Type: "choose", Hero: Bento, Option: "teste", Ally: Bento}, unlucky())
	if s.hero(Bento).Roll == nil {
		t.Fatal("with Brasa, a failed roll waits")
	}
	refuse(t, s, Action{Type: "choose", Hero: Coruja, Option: "teste", Ally: Coruja}, "já está tentando")
}

func TestRelics(t *testing.T) {
	s := onRoad(t)
	b := s.hero(Bento)
	b.At = s.Map.village(1).At
	refuse(t, s, Action{Type: "town", Hero: Bento, Do: "relic"}, "Ainda não")
	s.Flags[flagOre] = 1
	must(t, s, Action{Type: "town", Hero: Bento, Do: "relic"})
	refuse(t, s, Action{Type: "town", Hero: Bento, Do: "relic"}, "Ainda não")
	b.At = s.Map.village(3).At
	s.Marks = []string{"a", "b", "c", "d"}
	must(t, s, Action{Type: "town", Hero: Bento, Do: "relic"})
	if !slices.Contains(s.Bag, "ticao_de_baltazar") || !slices.Contains(s.Bag, "sineta_de_tobias") {
		t.Fatalf("%v", s.Bag)
	}
}

func TestLoot(t *testing.T) {
	s := onRoad(t)
	s.Bag = nil
	s.Phase = PhaseLoot
	s.Loot = &Loot{One: true, Items: []LootItem{{Item: "cota_de_malha"}, {Item: "montante_do_passo"}}}
	refuse(t, s, Action{Type: "move_on"}, "Escolha")
	must(t, s, Action{Type: "take", Hero: Bento, Index: 1})
	refuse(t, s, Action{Type: "take", Index: 0}, "Só dá")
	must(t, s, Action{Type: "move_on"})
	if s.hero(Bento).Weapon != "montante_do_passo" || !slices.Equal(s.Bag, []string{"espada_de_feira"}) || s.Phase != PhaseRoad {
		t.Fatalf("%s, %v, %s", s.hero(Bento).Weapon, s.Bag, s.Phase)
	}
}

func TestToll(t *testing.T) {
	s := onRoad(t)
	i := slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Def == gateIDs[2] })
	gate := &s.Map.Places[i]
	s.meet(s.hero(Bento), gate, s.hero(Bento).At, false)
	s.Purse = 119
	refuse(t, s, Action{Type: "engage", Hero: Bento, How: "pay"}, "120")
	s.Purse = 120
	must(t, s, Action{Type: "engage", Hero: Bento, How: "pay"})
	if !gate.Gone || s.Purse != 0 || !s.Stats.Paid || s.Phase != PhaseRoad {
		t.Fatalf("%+v", gate)
	}
}

// ---- Companies of more than one ----

func TestWhoPlaysWhom(t *testing.T) {
	s, _ := Setup([]string{"ana", "bia"}, Options{Difficulty: Hard})
	rng := seeded(1)
	pick := func(user, hero string) error {
		return Apply(s, user, user == "ana", Action{Type: "pick", Hero: hero}, rng)
	}
	if pick("bia", Bento) == nil {
		t.Error("Bia picked out of turn")
	}
	if err := errors.Join(pick("ana", Bento), pick("bia", Coruja)); err != nil {
		t.Fatal(err)
	}
	if pick(s.picker(), Coruja) == nil {
		t.Error("two Corujas")
	}
	if err := pick(s.picker(), Dalia); err != nil {
		t.Fatal(err)
	}
	if Apply(s, "bia", false, Action{Type: "depart"}, rng) == nil {
		t.Error("only the host opens the road")
	}
	if err := Apply(s, "ana", true, Action{Type: "depart"}, rng); err != nil {
		t.Fatal(err)
	}
	if Apply(s, "bia", false, Action{Type: "end_day", Hero: Bento}, rng) == nil {
		t.Error("Bia played Ana's hero")
	}
	if err := Apply(s, "ana", true, Action{Type: "end_day", Hero: Coruja}, rng); err != nil {
		t.Errorf("the host plays for whoever is away: %v", err)
	}
	if Apply(s, "caio", false, Action{Type: "end_day", Hero: Coruja}, rng) == nil {
		t.Error("a stranger played")
	}
}

func TestOptions(t *testing.T) {
	g := New()
	for raw, want := range map[string]string{``: Normal, `{}`: Normal, `{"difficulty":"passeio"}`: Easy} {
		got, err := g.CheckOptions(json.RawMessage(raw))
		if err != nil || !strings.Contains(string(got), want) {
			t.Errorf("%q: %s, %v", raw, got, err)
		}
	}
	for _, raw := range []string{`{"difficulty":"x"}`, `[`} {
		if _, err := g.CheckOptions(json.RawMessage(raw)); err == nil {
			t.Errorf("%s went through", raw)
		}
	}
}

// ---- What the phones see ----

func TestViewLeaksNothing(t *testing.T) {
	s := onRoad(t)
	raw, _ := json.Marshal(ViewOf(s, "ana"))
	v := ViewOf(s, "ana")
	if len(v.Map.Tiles) >= Cols*Rows/2 {
		t.Error("most of the map is showing")
	}
	for _, x := range v.Map.Tiles {
		if !s.Map.Seen[Hex{x.X, x.Y}.index()] {
			t.Errorf("%v isn't seen yet", x)
		}
	}
	for _, o := range s.Omens {
		if strings.Contains(string(raw), omenDef(o.Def).Name) {
			t.Errorf("the omen of day %d is named on day 1", o.Day)
		}
	}
	for i := range s.Map.Places {
		p := &s.Map.Places[i]
		s.Map.Seen[p.At.index()] = true
	}
	raw, _ = json.Marshal(ViewOf(s, "ana").Map)
	for i := range s.Map.Places {
		p := &s.Map.Places[i]
		if p.Kind == KindEvent && p.Def != "ultima_fogueira" && strings.Contains(string(raw), p.Def) {
			t.Errorf("the map gives away %s", p.Def)
		}
		if p.Kind == KindChest && strings.Contains(string(raw), `"`+p.Item+`"`) {
			t.Errorf("the map gives away what is in a chest")
		}
	}
	if strings.Contains(string(raw), "offers") || strings.Contains(string(raw), "Baú de") {
		t.Error("the map says too much")
	}
}

func TestSameViewForAll(t *testing.T) {
	s := onRoad(t)
	s.Players = []string{"ana", "bia"}
	s.Heroes[1].Owner = "bia"
	a, b := ViewOf(s, "ana"), ViewOf(s, "bia")
	if slices.Equal(a.Mine, b.Mine) {
		t.Error("both play the same heroes")
	}
	a.Mine, b.Mine = nil, nil
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	if string(x) != string(y) {
		t.Error("the company doesn't see the same journey")
	}
}

func TestGlance(t *testing.T) {
	s := onRoad(t)
	s.Players = []string{"ana", "bia"}
	s.Heroes[1].Owner = "bia"
	if g := GlanceAt(s); len(g.Waiting) != 0 {
		t.Errorf("nobody has camped yet: %v", g.Waiting)
	}
	must(t, s, Action{Type: "end_day", Hero: Bento})
	must(t, s, Action{Type: "end_day", Hero: Anselmo})
	if g := GlanceAt(s); len(g.Waiting) != 1 || g.Waiting["bia"] == "" {
		t.Errorf("%v", g.Waiting)
	}
	brawl(t, s, "javali_ruivo")
	if g := GlanceAt(s); g.Waiting[s.acting().Owner] == "" || len(g.Waiting) != 1 {
		t.Errorf("%v", g.Waiting)
	}
}

// ---- The ending ----

func TestAchievements(t *testing.T) {
	end := func(edit func(*State)) []string {
		s := onRoad(t)
		s.Day = s.level().Snow + 2
		s.Stats.CandlesLit = 1
		edit(s)
		s.finish(s.Won)
		return s.Outcome().Earned["ana"]
	}
	won := func(edit func(*State)) func(*State) { return func(s *State) { s.Won = true; edit(s) } }
	for id, edit := range map[string]func(*State){
		achEarly:   won(func(s *State) { s.Day = 5 }),
		achHard:    won(func(s *State) { s.Difficulty = Hard; s.Day = 22 }),
		achMarks:   func(s *State) { s.Marks = make([]string, 8) },
		achCandles: won(func(s *State) { s.Stats.CandlesLit = 0 }),
		achOmens:   func(s *State) { s.Stats.Omens = 3 },
		achSure:    func(s *State) { s.Stats.SureHand = []string{"ana"} },
		achEmber:   func(s *State) { s.Stats.LastEmber = []string{"ana"} },
		achCamp:    func(s *State) { s.Stats.Camps = 3 },
		achToll:    func(s *State) { s.Stats.Paid = true },
		achHeirs: func(s *State) {
			s.Heroes[0].Weapon, s.Heroes[1].Weapon, s.Heroes[2].Outfit = "ticao_de_baltazar+", "arco_de_nuno", "capa_da_comitiva"
		},
		achNoHurry: won(func(s *State) { s.Stats.Leaves = true }),
	} {
		got := slices.DeleteFunc(end(edit), func(x string) bool { return x == achBell })
		if !slices.Equal(got, []string{id}) {
			t.Errorf("%s: earned %v", id, got)
		}
	}
	if got := end(func(*State) {}); len(got) != 0 {
		t.Errorf("a lost journey earned %v", got)
	}
	if got := end(won(func(*State) {})); !slices.Equal(got, []string{achBell}) {
		t.Errorf("a plain win earned %v", got)
	}
	if got := end(won(func(s *State) { s.Difficulty = Easy; s.Day = 5 })); slices.Contains(got, achEarly) {
		t.Error("the stroll doesn't count as before the snow")
	}
	if len(achievements) != 12 {
		t.Errorf("%d achievements", len(achievements))
	}
}

func TestScore(t *testing.T) {
	s := onRoad(t)
	s.Won, s.Day, s.Candles = true, s.level().Close-4, 2
	s.Marks = make([]string, 5)
	s.Stats.Omens = 1
	want := 1000 + 4*40 + 5*60 + 100 + 2*50
	if got := s.score(); got != want {
		t.Errorf("%d, want %d", got, want)
	}
	if got := s.summary(); !strings.Contains(got, "com 5 marcos visitados") {
		t.Error(got)
	}
	s.Won, s.Stats.Farthest = false, 20
	if got := s.score(); got != 5*60+100+100+200 {
		t.Errorf("a loss is worth %d", got)
	}
}

// ---- What the testers broke ----

// Whoever stayed in the valley doesn't ring a bell thirty rows away.
func TestTheBellIsRungByWhoeverIsThere(t *testing.T) {
	s := onRoad(t)
	tower := s.Map.Places[slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Kind == KindTower })].At
	most := s.ringer()
	for _, h := range s.Heroes {
		if h != most {
			h.At = tower
			if got := s.ringer(); got != h {
				t.Errorf("%s rings it, want %s", got.ID, h.ID)
			}
			h.At = s.Haven
		}
	}
	if s.ringer() != most {
		t.Error("with nobody there, the most devout should")
	}
}

func TestTheSecondTapOfATurn(t *testing.T) {
	m := &match{rev: 7}
	m.state.Phase = PhaseFight
	if m.late(Action{Rev: 7}) || m.late(Action{}) || !m.late(Action{Rev: 6}) {
		t.Error("a tap counts for the turn it was made in, and only for it")
	}
	m.state.Phase = PhaseRoad
	if m.late(Action{Rev: 6}) {
		t.Error("on the road everybody acts at once")
	}
}

func TestTradingAsksWhichThing(t *testing.T) {
	s := onRoad(t)
	h := s.Heroes[0]
	p := visit(s, h, KindEvent, "cabana_do_carvoeiro")
	s.Bag = []string{"rojao_de_feira", "pao_de_viagem", "pao_de_viagem"}
	var offered []string
	for _, c := range s.busyView(h, h.Owner).Choices {
		if c.Option == "trocar" {
			offered = append(offered, c.Item)
		}
	}
	if !slices.Equal(offered, []string{"rojao_de_feira", "pao_de_viagem"}) {
		t.Fatalf("offered %v in %d", offered, p.ID)
	}
	must(t, s, Action{Type: "choose", Hero: h.ID, Option: "trocar", Item: "pao_de_viagem"})
	if !slices.Contains(s.Bag, "rojao_de_feira") || slices.Index(s.Bag, "pao_de_viagem") < 0 || slices.Contains(s.Bag[slices.Index(s.Bag, "pao_de_viagem")+1:], "pao_de_viagem") {
		t.Errorf("the bag is now %v", s.Bag)
	}
}

func TestTheNightCountsThePoison(t *testing.T) {
	s := onRoad(t)
	h := s.Heroes[0]
	h.HP = 10
	h.Status = []Status{{ID: StPoison, N: 2, Turns: 3}}
	if got := s.night(h); !strings.Contains(got, "menos 2 do veneno") {
		t.Errorf("the night says %q", got)
	}
}

// "At most" stays true for the whole round: a guard that drops before the blow doesn't count.
func TestTheMostACreatureCanDoCountsWhatWillBeGone(t *testing.T) {
	s := onRoad(t)
	h := s.Heroes[0]
	s.startFight(h, &Fight{Event: -1, From: s.Haven, First: "herois"}, []string{"lobo_de_cobre"}, nil, seeded(3))
	f := s.Fight
	e := f.Foes[0]
	e.Target, e.Move = h.ID, slices.IndexFunc(e.def().Moves, func(m Move) bool { return m.Power > 0 && !m.All })
	f.Order, f.At = []Turn{{Hero: s.Heroes[1].ID}, {Hero: h.ID}, {Foe: e.ID}}, 0
	open := s.intent(e).Max
	f.Guard[h.ID], h.Status = true, []Status{{ID: StProtected, Turns: 1}}
	if n := s.intent(e).Max; n != open || !f.Guard[h.ID] || len(h.Status) != 1 {
		t.Errorf("announced %d with a guard about to drop, want %d", n, open)
	}
	f.Order = []Turn{{Hero: s.Heroes[1].ID}, {Foe: e.ID}, {Hero: h.ID}}
	if n := s.intent(e).Max; n >= open {
		t.Errorf("announced %d with the guard still up, want less than %d", n, open)
	}
}

func TestACloverInThePreview(t *testing.T) {
	s := onRoad(t)
	h := s.Heroes[0]
	s.startFight(h, &Fight{Event: -1, From: s.Haven, First: "herois"}, []string{"lobo_de_cobre"}, nil, seeded(3))
	h.Trinkets = [2]string{"trevo_prensado"}
	r := &Roll{Kind: RollFlee, Hero: h.ID, Need: 1, Slots: make([]Slot, 1)}
	if got := s.rollView(h, r).ByHits[0]; got != "dá certo (Trevo Prensado)" {
		t.Errorf("with a clover: %q", got)
	}
	s.Fight.Used["trevo:"+h.ID] = true
	if got := s.rollView(h, r).ByHits[0]; got != "não dá certo" {
		t.Errorf("with the clover spent: %q", got)
	}
}

func TestALateChoiceStaysInItsRoom(t *testing.T) {
	s := onRoad(t)
	i := slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Kind == KindSite })
	p, h, late := &s.Map.Places[i], s.Heroes[0], 0
	h.At, h.Busy, p.Room = p.At, &Busy{Kind: KindSite, Place: p.ID}, 1
	if err := act(s, Action{Type: "choose", Hero: h.ID, Option: "teste", Room: &late}, seeded(1)); err == nil || s.Fight != nil {
		t.Errorf("a tap on the first room counted in the second: %v", err)
	}
}

// The company beats the gate's guardian and runs from what it called: the gate is open.
func TestLeavingWithTheGuardianDown(t *testing.T) {
	s := onRoad(t)
	i := slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Kind == KindGate })
	gate := &s.Map.Places[i]
	for _, h := range s.Heroes {
		h.At, h.Brasa = s.Haven, 0
	}
	s.startFight(s.Heroes[0], &Fight{Place: gate.ID, Event: -1, From: s.Haven, First: "herois"}, gate.Foes, nil, seeded(3))
	s.addFoe("lobo_de_cobre", 0).Called = true
	s.Fight.Foes[0].HP = 0
	for n := range 200 {
		if s.Fight == nil {
			break
		}
		for _, h := range s.Heroes {
			h.HP = h.maxHP()
		}
		must(t, s, Action{Type: "flee"}, seeded(uint64(n)))
	}
	if s.Phase != PhaseLoot || !s.Map.place(gate.ID).Gone {
		t.Fatalf("phase %s, gone %v: want the gate beaten", s.Phase, s.Map.place(gate.ID).Gone)
	}
}

// With the Manto down and its heart still to come, running starts the last fight over.
func TestLeavingBetweenTheTwoHalves(t *testing.T) {
	s := onRoad(t)
	i := slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Kind == KindTower })
	id := s.Map.Places[i].ID
	s.startFight(s.Heroes[0], &Fight{Place: id, Event: -1, From: s.Haven, First: "herois"}, []string{"invernia"}, nil, seeded(3))
	s.addFoe("lobo_de_cobre", 0).Called = true
	s.Fight.Foes[0].HP = 0
	for _, h := range s.standing() {
		s.leave(h)
	}
	if !s.settled(seeded(1)) || s.Phase != PhaseRoad {
		t.Fatalf("phase %s: want the road", s.Phase)
	}
	if p := s.Map.place(id); p.Gone || p.HP != nil || !slices.Equal(p.Foes, []string{"invernia"}) {
		t.Errorf("the tower was left as %+v", p)
	}
}

func TestThievesThatRanStayAway(t *testing.T) {
	s := onRoad(t)
	p := s.Map.add(Place{Kind: KindGroup, At: Hex{1, 1}, Foes: []string{"lobo_de_cobre", "lobo_de_cobre"}})
	id := p.ID
	s.startFight(s.Heroes[0], &Fight{Place: id, Event: -1, From: s.Haven, First: "herois"}, p.Foes, nil, seeded(3))
	s.Fight.Foes[0].Fled = true
	for _, h := range s.standing() {
		s.leave(h)
	}
	s.settled(seeded(1))
	if p := s.Map.place(id); len(p.Foes) != 1 || len(p.HP) != 1 {
		t.Errorf("left %v with %v life: want the one that stayed", p.Foes, p.HP)
	}
}

func TestOneFireAHex(t *testing.T) {
	s := onRoad(t)
	s.Bag = []string{"lenha_seca", "lenha_seca"}
	must(t, s, Action{Type: "use", Hero: Bento, Item: "lenha_seca"})
	refuse(t, s, Action{Type: "use", Hero: Bento, Item: "lenha_seca"}, "Já tem um fogo")
	seen := map[int]bool{}
	for _, p := range ViewOf(s, "ana").Map.Places {
		if seen[p.ID] {
			t.Errorf("two places with the id %d", p.ID)
		}
		seen[p.ID] = true
	}
}

func TestVigilLastsTheNight(t *testing.T) {
	s := onRoad(t)
	p := s.Map.add(Place{Kind: KindEvent, At: s.Heroes[0].At, Def: "ninho_da_gargula"})
	var c *Choice
	for _, def := range eventDefs {
		if x := def.choice("vigiar"); x != nil {
			c, p.Def = x, def.ID
		}
	}
	s.eventResult(s.Heroes[0], p, c, 0, false, seeded(1))
	refuse(t, s, Action{Type: "wake", Hero: s.Heroes[0].ID}, "vigília")
	must(t, s, Action{Type: "end_day", Hero: Coruja, All: true})
	if s.Day != 2 || s.Heroes[0].Done || s.Heroes[0].Rested != "" {
		t.Errorf("day %d, %+v: want everyone up on day 2", s.Day, s.Heroes[0])
	}
}

func TestLateAndRepeatedActions(t *testing.T) {
	s := onRoad(t)
	must(t, s, Action{Type: "depart"}) // already on the road: nothing to do
	must(t, s, Action{Type: "move_on"})
	must(t, s, Action{Type: "end_day", Hero: Bento, All: true, Day: 1})
	refuse(t, s, Action{Type: "end_day", Hero: Bento, All: true, Day: 1}, "já passou")
	if s.Day != 2 {
		t.Errorf("day %d, want 2", s.Day)
	}
	refuse(t, s, Action{Type: "wake", Hero: Bento}, "já está de pé")
}

func TestHostChoosesForSomeoneAway(t *testing.T) {
	s, err := Setup([]string{"ana", "bia"}, Options{})
	if err != nil {
		t.Fatal(err)
	}
	must(t, s, Action{Type: "pick", Hero: Bento})
	refuse(t, s, Action{Type: "pick", Hero: Coruja}, "vez de outra pessoa")
	if Apply(s, "bia", false, Action{Type: "pick", Hero: Coruja, For: "ana"}, seeded(1)) == nil {
		t.Error("bia chose for ana")
	}
	must(t, s, Action{Type: "pick", Hero: Coruja, For: "bia"})
	if h := s.hero(Coruja); h == nil || h.Owner != "bia" {
		t.Errorf("Coruja is %+v, want bia's", h)
	}
}

func TestLootGoesOnYourOwnHeroes(t *testing.T) {
	s := onRoad(t)
	s.Players = []string{"ana", "bia"}
	s.hero(Coruja).Owner = "bia"
	s.Phase, s.Loot = PhaseLoot, &Loot{Items: []LootItem{{Item: "capa_de_la"}, {Item: "capa_de_la"}}}
	take := Action{Type: "take", Hero: Coruja, Index: 0}
	s.Heroes[0].Owner = "bia"
	if Apply(s, "bia", false, Action{Type: "take", Hero: Anselmo}, seeded(1)) == nil {
		t.Error("bia dressed ana's hero")
	}
	for len(s.Bag) < BagSize {
		s.Bag = append(s.Bag, "pao_de_viagem")
	}
	if s.hero(Coruja).Outfit != "" {
		refuse(t, s, take, "alforje está cheio")
	}
	s.Bag = s.Bag[:3]
	must(t, s, take)
	s.Bag = append(s.Bag, "fardo_de_lenha")
	refuse(t, s, Action{Type: "drop", Item: "fardo_de_lenha"}, "não se larga")
}

// What the screens say an ability does is what it does.
func TestSkillPreviews(t *testing.T) {
	s := onRoad(t, Isolda, Coruja, Anselmo)
	brawl(t, s, "ceifador_de_palha")
	h := until(t, s, Isolda)
	a := s.acts(h)
	plain, skill := a.Abilities[0].Aims[0], a.Class.Aims[0]
	if skill.Chance != min(plain.Chance+15, maxChance) {
		t.Errorf("Isolda's blow shows %d%%, the basic one %d%%", skill.Chance, plain.Chance)
	}
	if n := len(skill.Damage) - 1; skill.Damage[n] <= plain.Damage[n] {
		t.Errorf("past the armor %v, against it %v", skill.Damage, plain.Damage)
	}
	h = until(t, s, Coruja)
	a = s.acts(h)
	if plain, skill = a.Abilities[0].Aims[0], a.Class.Aims[0]; skill.Chance <= plain.Chance {
		t.Errorf("Coruja's shot shows %d%%, the basic one %d%%", skill.Chance, plain.Chance)
	}
	until(t, s, Anselmo)
	must(t, s, Action{Type: "class"})
	if s.Fight != nil {
		if a = s.acts(until(t, s, Anselmo)); !a.Ready {
			t.Error("Anselmo's sure hit isn't shown")
		}
	}
}

func TestHealingPreviews(t *testing.T) {
	s := onRoad(t)
	h := s.Heroes[0]
	h.HP = 1
	h.Outfit = "habito_de_romeiro"
	s.Flags[flagBaker] = 1
	want := s.mended(h, 10)
	if got := s.heal(h, 10, ""); got != want || want != 15 {
		t.Errorf("healed %d, shown %d, want 15", got, want)
	}
}

func TestNightPreview(t *testing.T) {
	s := onRoad(t)
	for _, h := range s.Heroes {
		h.At, h.HP, h.Brasa = Hex{4, 3}, 5, 0
	}
	if n := s.night(s.Heroes[0]); !strings.HasSuffix(n, "de vida e 1 Brasa") {
		t.Errorf("together: %q", n)
	}
	s.light(Hex{4, 3})
	if n := s.night(s.Heroes[0]); !strings.Contains(n, "todas as Brasas") {
		t.Errorf("by the fire: %q", n)
	}
}

func TestTheMeetingCountsWhoJoins(t *testing.T) {
	s := onRoad(t)
	s.Day = s.level().Snow + 1
	h := s.Heroes[0]
	p := s.Map.add(Place{Kind: KindGroup, At: h.At, Foes: []string{"lobo_de_cobre", "lobo_de_cobre"}})
	shown := len(s.foeCards(p))
	s.startFight(h, &Fight{Place: p.ID, From: h.At, First: "herois"}, p.Foes, nil, seeded(3))
	if len(s.Fight.Foes) != 3 || shown != 3 {
		t.Errorf("%d shown, %d fighting, want 3 and 3", shown, len(s.Fight.Foes))
	}
	s = onRoad(t)
	s.Day = s.level().Snow + 1
	s.startFight(s.Heroes[0], &Fight{Event: 1}, []string{"fogo_fatuo", "fogo_fatuo"}, nil, seeded(3))
	if len(s.Fight.Foes) != 2 {
		t.Errorf("an event that promised 2 brought %d", len(s.Fight.Foes))
	}
}

func TestOmensKeepTheirStrength(t *testing.T) {
	s := onRoad(t)
	o := &s.Omens[0]
	foe := omenDef(o.Def).Foe
	p := s.Map.add(Place{Kind: KindOmen, At: s.Heroes[0].At, Def: o.Def, Home: 2, Foes: []string{foe}})
	card := s.foeCards(p)[0]
	s.startFight(s.Heroes[0], &Fight{Place: p.ID, First: "herois"}, p.Foes, nil, seeded(3))
	if e := s.Fight.Foes[0]; e.Level != card.Level || e.Max != card.Max || e.Level != 8 {
		t.Errorf("shown at level %d with %d, fought at level %d with %d", card.Level, card.Max, e.Level, e.Max)
	}
}

func TestLostDaysWakeEveryone(t *testing.T) {
	s := onRoad(t)
	h := s.Heroes[0]
	h.Done, h.Rested, h.Marched, h.Steps, h.Roll = true, "inn", true, 0, &Roll{Kind: RollMarch}
	s.loseDays(2, seeded(1))
	if h.Done || h.Rested != "" || h.Marched || h.Roll != nil || h.Steps != s.steps(h) {
		t.Errorf("after two days %+v", h)
	}
}

func TestWhetstoneAddsTwo(t *testing.T) {
	s := onRoad(t)
	brawl(t, s, "espantalho_torto")
	h, e := s.hero(Bento), s.Fight.Foes[0]
	ab := &item(h.Weapon).Abilities[0]
	for k := 1; k <= ab.Slots; k++ {
		s.Fight.Whet[h.ID] = 0
		before := s.blow(h, ab, e, k, false, true)
		s.Fight.Whet[h.ID] = 2
		if after := s.blow(h, ab, e, k, false, true); after != before+2 {
			t.Errorf("%d successes: %d, then %d", k, before, after)
		}
	}
}

func TestNoBlessingWasted(t *testing.T) {
	s := onRoad(t)
	h := s.Heroes[0]
	s.Candles = MaxCandles
	for id, def := range markDefs {
		if !def.A.Vela {
			continue
		}
		p := s.Map.add(Place{Kind: KindMark, At: h.At, Def: id})
		h.Busy = &Busy{Kind: KindMark, Place: p.ID}
		if s.busyView(h, h.Owner).Choices[0].Why == "" {
			t.Errorf("%s offers a candle there is no room for", id)
		}
		refuse(t, s, Action{Type: "choose", Hero: h.ID, Option: "a"}, "mais de 5 Velas")
	}
}
