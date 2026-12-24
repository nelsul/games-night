package neve

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// The road in turns, the ice, and the story it all tells.

// ---- Turns ----

func TestOneTurnAtATime(t *testing.T) {
	s := onRoad(t, Berila, Junco, Nimbo)
	s.morning()
	// The fastest goes first.
	for i := 1; i < PartySize; i++ {
		if s.hero(s.Queue[i]).attr(s, Pre) > s.hero(s.Queue[i-1]).attr(s, Pre) {
			t.Fatalf("out of order: %v", s.Queue)
		}
	}
	if s.Turn != Junco || s.Queue[0] != Junco {
		t.Fatalf("%s goes first of %v", s.Turn, s.Queue)
	}
	v := ViewOf(s, "ana")
	if v.Turn != Junco || !slices.Equal(v.Queue, s.Queue) || len(v.Reach[Junco]) == 0 || len(v.Reach[Berila]) != 0 {
		t.Errorf("the screen: turn of %s, %v, Berila may go to %d places", v.Turn, v.Queue, len(v.Reach[Berila]))
	}
	x := v.Reach[Junco][0]
	refuse(t, s, Action{Type: "move", Hero: Berila, X: x.X, Y: x.Y}, "turno de Junco")
	refuse(t, s, Action{Type: "end_day", Hero: Berila}, "turno de Junco")
	refuse(t, s, Action{Type: "ambush", Hero: Berila}, "turno de Junco")
	// Whoever waits still dresses, points at the map and changes rows.
	pack(s, "capa_de_la")
	must(t, s, Action{Type: "equip", Hero: Berila, UID: s.Bag[0].UID})
	must(t, s, Action{Type: "row", Hero: Berila, Row: "tras"})
	must(t, s, Action{Type: "goal", Hero: Berila, X: x.X, Y: x.Y})
	if g := ViewOf(s, "ana").Heroes[0].Goal; g == nil || *g != (Hex{x.X, x.Y}) {
		t.Errorf("her flag is at %v", g)
	}
	must(t, s, Action{Type: "goal", Hero: Berila, X: x.X, Y: x.Y})
	if s.hero(Berila).Goal != nil {
		t.Error("pointing at the same place takes the flag away")
	}
	// Waiting lets the next one go first, with nothing lost.
	must(t, s, Action{Type: "wait", Hero: Junco})
	if s.Turn == Junco || s.hero(Junco).Done || s.Queue[2] != Junco || s.Day != 1 {
		t.Fatalf("after waiting: %s, %v", s.Turn, s.Queue)
	}
	must(t, s, Action{Type: "end_day", Hero: s.Turn})
	must(t, s, Action{Type: "end_day", Hero: s.Turn})
	refuse(t, s, Action{Type: "wait", Hero: Junco}, "quem falta")
	must(t, s, Action{Type: "end_day", Hero: Junco})
	if s.Day != 2 || s.Turn == "" {
		t.Errorf("day %d, turn of %q", s.Day, s.Turn)
	}
}

func TestOneActionATurn(t *testing.T) {
	s := onRoad(t)
	h := s.hero(Berila)
	p := visit(s, h, KindEvent, "pedras_empilhadas")
	h.Acted = true
	c := s.busyView(h, "ana").Choices[0]
	if !strings.Contains(c.Why, "já usou a ação") {
		t.Errorf("the screen says %q", c.Why)
	}
	refuse(t, s, Action{Type: "choose", Hero: Berila, Option: "por"}, "já usou a ação")
	// Leaving it costs nothing, and it is still there for the next one.
	must(t, s, Action{Type: "leave", Hero: Berila})
	if p.Gone || h.Busy != nil {
		t.Error("it is gone")
	}
	o := turnOf(s, Junco)
	o.At = h.At
	must(t, s, Action{Type: "enter", Hero: Junco})
	must(t, s, Action{Type: "choose", Hero: Junco, Option: "por"})
	if !o.Acted {
		t.Error("deciding is the turn's action")
	}
	refuse(t, s, Action{Type: "ambush", Hero: Junco}, "já usou a ação")
	// Inside a site, the first room's action is enough for the others.
	h = turnOf(s, Berila)
	h.At = Hex{h.At.X, 2}
	s.Map.Tiles[h.At.index()] = Road
	site := visit(s, h, KindSite, "torre_torta")
	site.Room, h.Acted = 2, true
	if c := s.busyView(h, "ana").Choices[0]; c.Why != "" {
		t.Errorf("the last room says %q", c.Why)
	}
	must(t, s, Action{Type: "choose", Hero: Berila, Option: "abrir"})
	if !carries(s, "cajado_de_hilda") {
		t.Error("nothing in the chest")
	}
}

func TestWalkingTogether(t *testing.T) {
	s := onRoad(t)
	s.Players = []string{"ana", "bia"}
	s.hero(Nimbo).Owner = "bia"
	h := s.hero(Berila)
	var to Step
	for _, x := range s.reachOf(h) {
		if p := s.Map.at(Hex{x.X, x.Y}); p == nil && x.Cost == 1 {
			to = x
		}
	}
	from := h.At
	must(t, s, Action{Type: "move", Hero: Berila, X: to.X, Y: to.Y, With: true})
	j := s.hero(Junco)
	if j.At != h.At || j.Steps != s.steps(j)-1 || s.hero(Nimbo).At != from {
		t.Errorf("Junco at %v with %d steps, Nimbo at %v", j.At, j.Steps, s.hero(Nimbo).At)
	}
	// Whoever already ended their turn stays.
	j.Done = true
	at := j.At
	must(t, s, Action{Type: "move", Hero: Berila, X: from.X, Y: from.Y, With: true})
	if j.At != at || h.At != from {
		t.Errorf("Junco walked in his sleep, to %v", j.At)
	}
}

func TestLyingInWait(t *testing.T) {
	for _, wait := range []bool{true, false} {
		s := onRoad(t)
		s.Map.Places, s.Omens, s.Bands = nil, nil, regions
		for _, h := range s.Heroes {
			h.At, h.Brasa = Hex{3, 5}, 0
			for _, x := range append(h.At.around(), h.At) {
				s.Map.Tiles[x.index()] = Road
			}
		}
		id := s.Map.add(Place{Kind: KindGroup, Roams: true, At: Hex{3, 5}.around()[0], Foes: []string{"urso_sonolento"}}).ID
		do := "end_day"
		if wait {
			do = "ambush"
		}
		must(t, s, Action{Type: do, Hero: Berila})
		must(t, s, Action{Type: "end_day", Hero: s.Turn, All: true})
		if wait {
			if s.Phase != PhaseFight || s.Fight.Place != id || s.Fight.First != "herois" || !s.Fight.Boost && s.Fight.At == 0 {
				t.Fatalf("nobody was waiting for it: %s, %+v", s.Phase, s.Fight)
			}
			continue
		}
		if s.Phase != PhaseMeet || !s.Meeting.Stuck {
			t.Fatalf("it should fall on them: %s", s.Phase)
		}
		refuse(t, s, Action{Type: "engage", Hero: s.Meeting.Hero, How: "retreat"}, "recuar")
	}
}

// ---- Ground worth searching ----

func TestTraces(t *testing.T) {
	for hits, want := range []string{"Nada", "ouro", "bolsa", "Embrulhado"} {
		s := onRoad(t)
		pack(s)
		h := s.hero(Berila)
		h.Brasa = 0
		s.Map.Tiles[h.At.index()] = Slope
		p := visit(s, h, KindTrace, "")
		v := s.busyView(h, "ana")
		if len(v.Choices) != 1 || v.Choices[0].Attr != attrNames[For] || len(v.Lines) != 1 {
			t.Fatalf("%+v", v)
		}
		gold := s.Purse
		if hits == 3 {
			must(t, s, Action{Type: "choose", Hero: Berila, Option: "vasculhar"}, lucky())
		} else {
			h.Acted = true
			s.search(h, p, hits, seeded(4))
		}
		if !p.Gone || !h.Acted || !h.Busy.Over || !strings.HasPrefix(h.Busy.Text, want) && !strings.Contains(h.Busy.Text, want) {
			t.Errorf("%d successes: %+v", hits, h.Busy)
		}
		if (s.Purse > gold) != (hits > 0) || len(s.Bag) != max(hits-1, 0)-max(hits-2, 0) {
			t.Errorf("%d successes gave %d gold and %d things", hits, s.Purse-gold, len(s.Bag))
		}
		if hits == 3 && s.Bag[0].Max > 0 && s.Bag[0].Dur >= s.Bag[0].Max {
			t.Errorf("somebody left it behind, and it is new: %+v", s.Bag[0])
		}
	}
	for _, tile := range []string{Road, Field, Forest, Swamp, Slope, Drift} {
		if traceText[tile] == "" {
			t.Errorf("a trace on %s says nothing", tile)
		}
	}
}

// ---- The ice ----

// nights turns so many days with nobody doing anything.
func nights(s *State, n int, rng *rand.Rand) {
	for range n {
		s.dawn(rng)
	}
}

func TestTheIceTakesVillages(t *testing.T) {
	s := onRoad(t)
	s.Omens = nil
	last := s.Map.village(3)
	at, id := last.At, last.ID
	for s.front() > at.Y {
		if s.Map.place(id).Frozen {
			t.Fatal("it froze before the ice was there")
		}
		nights(s, 1, seeded(2))
	}
	p := s.Map.place(id)
	if !p.Frozen || len(p.Foes) != 3 || !s.frozen(at) || s.frozen(Hex{at.X, 5}) {
		t.Fatalf("%+v, the ice at row %d", p, s.front())
	}
	// Nobody has been there yet: they hear that a village went dark, and nothing about where.
	if !has(s, EvFrozen, func(e Event) bool { return e.Place == 0 && e.Text == "" && e.X == 0 && e.Y == 0 }) {
		t.Error("nobody hears about it, or they hear too much")
	}
	// Nobody there can do anything for anyone, and nobody finds shelter.
	h := turnOf(s, Berila)
	h.At = at
	s.Map.Seen[at.index()] = true
	v := s.townViews()
	if tv := v[len(v)-1]; !tv.Frozen || len(tv.Foes) != 3 || len(tv.Offers) != 0 || tv.Inn != 0 {
		t.Errorf("the screen: %+v", tv)
	}
	if ok, _ := s.shelter(h); ok {
		t.Error("a frozen village shelters nobody")
	}
	refuse(t, s, Action{Type: "town", Hero: Berila, Do: "inn"}, "congelada")
	i := slices.IndexFunc(s.mapView().Places, func(p PlaceView) bool { return p.ID == id })
	if pv := s.mapView().Places[i]; !pv.Ice || len(pv.Foes) != 3 {
		t.Errorf("the map: %+v", pv)
	}
	// Beating whoever stands in it lights it again, and the ice loses a day.
	turnOf(s, Junco)
	refuse(t, s, Action{Type: "town", Hero: Berila, Do: "free"}, "Espere o turno")
	turnOf(s, Berila)
	for _, o := range s.Heroes {
		o.At = at
	}
	pack(s, "fardo_de_lenha", "fardo_de_lenha")
	s.Quests = []Quest{{Def: "lenha_para_o_refugio"}}
	if s.arrive(h, seeded(1)); s.Quests[0].Done {
		t.Error("nobody there could take the wood")
	}
	must(t, s, Action{Type: "town", Hero: Berila, Do: "free"})
	if s.Phase != PhaseFight || s.fightView().Scene != "vila" || len(s.Fight.Foes) != 3 {
		t.Fatalf("%s: %+v", s.Phase, s.Fight)
	}
	for _, e := range s.Fight.Foes {
		e.HP = 0
	}
	left := s.daysLeft()
	s.settled(seeded(1))
	p = s.Map.place(id)
	if p.Frozen || !p.Held || s.daysLeft() != left+1 || s.Stats.Villages != 1 || s.Haven != at {
		t.Fatalf("%+v, %d days left, before %d", p, s.daysLeft(), left)
	}
	if !slices.ContainsFunc(s.Loot.Items, func(it LootItem) bool { return it.Item == "besta_da_vigia" }) {
		t.Error("Oto kept the crossbow of the watch")
	}
	if !s.Quests[0].Done || carries(s, "fardo_de_lenha") {
		t.Error("the wood is still in the bag")
	}
	must(t, s, Action{Type: "move_on"})
	ice := s.Ice
	nights(s, 1, seeded(3))
	if s.Ice != ice || s.Map.place(id).Frozen {
		t.Error("the ice didn't lose its day")
	}
	nights(s, 2, seeded(3))
	if s.Ice >= ice || s.Map.place(id).Frozen {
		t.Error("a village that stood stays lit while the ice goes on")
	}
	v = s.townViews()
	if tv := v[len(v)-1]; !tv.Held || tv.Inn != s.price(s.Map.place(id), innPrice) || tv.Inn >= innPrice {
		t.Errorf("what it charges now: %d", tv.Inn)
	}
}

// siege takes the ice to a village's door with the company asleep in it.
func siege(t *testing.T, region int) (*State, int) {
	t.Helper()
	s := onRoad(t)
	s.Omens = nil
	p := s.Map.village(region)
	s.Ice = p.At.Y*10 + 5
	s.Bands = regions
	s.Purse = 100
	for _, h := range s.Heroes {
		h.At, h.Brasa = p.At, 0
	}
	id := p.ID
	must(t, s, Action{Type: "town", Hero: Berila, Do: "inn", All: true})
	return s, id
}

func TestDefendingAVillage(t *testing.T) {
	s, id := siege(t, 1)
	if s.Phase != PhaseFight || s.Fight.Town != id || len(s.Fight.Heroes) != PartySize || !slices.Contains(s.Stories, "cerco") {
		t.Fatalf("%s: %+v", s.Phase, s.Fight)
	}
	if s.Map.place(id).Frozen {
		t.Fatal("it froze with them in its streets")
	}
	for _, e := range s.Fight.Foes {
		e.HP = 0
	}
	held := s.Hold
	s.settled(seeded(1))
	if p := s.Map.place(id); !p.Held || p.Frozen || s.Stats.Villages != 1 {
		t.Errorf("%+v", p)
	}
	if s.Hold != held+2 {
		t.Errorf("a village that never went dark held the ice for %d days", s.Hold-held)
	}
	must(t, s, Action{Type: "move_on"})
	if s.Phase != PhaseRoad || s.Turn == "" {
		t.Errorf("%s, turn of %q", s.Phase, s.Turn)
	}
}

// Firewood goes up the mountain again: once from each village, for gold, and never from the first.
func TestFirewood(t *testing.T) {
	s := onRoad(t, Berila, Sabia, Benedita)
	s.Purse = 1000
	h := s.hero(Berila)
	refuse(t, s, Action{Type: "town", Hero: Berila, Do: "wood"}, "não sai mais lenha")
	h.At = s.Map.village(1).At
	i := slices.IndexFunc(s.townViews(), func(v TownView) bool { return v.Place == s.Map.village(1).ID })
	if i < 0 || s.townViews()[i].Wood != woodPrice {
		t.Fatalf("%+v", s.townViews())
	}
	held := s.Hold
	must(t, s, Action{Type: "town", Hero: Berila, Do: "wood"})
	if s.Hold != held+1 || s.Purse != 1000-woodPrice {
		t.Errorf("held for %d more days, %d of gold left", s.Hold-held, s.Purse)
	}
	refuse(t, s, Action{Type: "town", Hero: Berila, Do: "wood"}, "não sai mais lenha")
}

func TestLosingAVillage(t *testing.T) {
	for _, run := range []bool{true, false} {
		s, id := siege(t, 1)
		town := s.Map.place(id).At
		if run {
			for _, h := range s.standing() {
				s.leave(h)
			}
		} else {
			for _, h := range s.Heroes {
				h.HP = 0
			}
		}
		s.settled(seeded(1))
		p := s.Map.place(id)
		if !p.Frozen || p.Held || s.Phase != PhaseRoad {
			t.Fatalf("ran %v: %s, %+v", run, s.Phase, p)
		}
		if h := s.Heroes[0]; !run && h.At == town {
			t.Error("they woke up in the ice")
		}
		if h := s.Heroes[0]; h.HP < 1 {
			t.Error("somebody was left on the ground")
		}
	}
}

func TestPatrolsComeWithTheIce(t *testing.T) {
	s := onRoad(t)
	s.Omens = nil
	count := func() (n int) {
		for i := range s.Map.Places {
			if s.Map.Places[i].Kind == KindBand {
				n++
			}
		}
		return n
	}
	for want := range regions - 1 {
		top := (regions-1-want)*regRows - 1
		for s.front() > top {
			if n := count(); n != want {
				t.Fatalf("%d patrols with the ice at row %d", n, s.front())
			}
			nights(s, 1, seeded(uint64(s.Day)))
			if s.Phase == PhaseOver {
				t.Fatal("over")
			}
		}
	}
	if n := count(); n != regions-1 {
		t.Errorf("%d patrols", n)
	}
	for i := range s.Map.Places {
		if p := &s.Map.Places[i]; p.Kind == KindBand && (len(p.Foes) != 2 || !p.blocks()) {
			t.Errorf("%+v", p)
		}
	}
}

func TestWhatWalksStopsAtTheDoor(t *testing.T) {
	s := onRoad(t)
	s.Map.Places, s.Omens, s.Bands = nil, nil, regions
	for i := range s.Map.Tiles {
		s.Map.Tiles[i] = Field
	}
	for _, h := range s.Heroes {
		h.At = Hex{3, 4}
	}
	id := s.Map.add(Place{Kind: KindBand, At: Hex{3, 8}, Foes: []string{"congelado_espada", "congelado_arco"}}).ID
	s.Map.Seen[Hex{3, 8}.index()] = true
	s.roam(seeded(1))
	p := s.Map.place(id)
	if dist(p.At, Hex{3, 4}) != 2 || len(s.Due) != 0 || !has(s, EvProwl, func(e Event) bool { return e.Place == id }) {
		t.Fatalf("at %v, due %v", p.At, s.Due)
	}
	s.roam(seeded(1))
	if dist(s.Map.place(id).At, Hex{3, 4}) != 1 || !slices.Equal(s.Due, []int{id}) {
		t.Fatalf("at %v, due %v", s.Map.place(id).At, s.Due)
	}
	// By a fire nobody is caught, and one place is never due twice.
	s.roam(seeded(1))
	if len(s.Due) != 1 {
		t.Errorf("due %v", s.Due)
	}
	s.light(Hex{3, 4})
	s.next(seeded(1))
	if s.Phase != PhaseRoad || len(s.Due) != 0 {
		t.Errorf("%s, due %v", s.Phase, s.Due)
	}
}

// The night may bring more than one thing: each waits for the one before.
func TestOneThingAtATimeInTheNight(t *testing.T) {
	s := onRoad(t)
	s.Map.Places, s.Omens, s.Bands = nil, nil, regions
	for i := range s.Map.Tiles {
		s.Map.Tiles[i] = Field
	}
	for _, h := range s.Heroes {
		h.At, h.Brasa = Hex{3, 4}, 0
	}
	a := s.Map.add(Place{Kind: KindBand, At: Hex{2, 4}, Foes: []string{"congelado_arco"}}).ID
	b := s.Map.add(Place{Kind: KindBand, At: Hex{4, 4}, Foes: []string{"congelado_arco"}}).ID
	must(t, s, Action{Type: "end_day", Hero: Berila, All: true})
	for _, id := range []int{a, b} {
		if s.Phase != PhaseMeet || s.Meeting.Place != id {
			t.Fatalf("%s with %+v, want %d", s.Phase, s.Meeting, id)
		}
		must(t, s, Action{Type: "engage", Hero: s.Meeting.Hero, How: "fight"}, seeded(2))
		s.Fight.Foes[0].HP = 0
		s.settled(seeded(1))
		must(t, s, Action{Type: "move_on"})
	}
	if s.Phase != PhaseRoad || s.Day != 2 || s.Turn == "" {
		t.Errorf("%s on day %d, turn of %q", s.Phase, s.Day, s.Turn)
	}
}

// Whoever is laid up for days isn't fallen upon again and again.
func TestLostDaysAreQuiet(t *testing.T) {
	s := onRoad(t)
	s.Map.Places, s.Omens, s.Bands = nil, nil, regions
	for i := range s.Map.Tiles {
		s.Map.Tiles[i] = Field
	}
	s.Candles = 0
	for _, h := range s.Heroes {
		h.At, h.Brasa = Hex{3, 4}, 0
	}
	id := s.Map.add(Place{Kind: KindBand, At: Hex{2, 4}, Foes: []string{"congelado_arco"}}).ID
	s.startFight(s.Heroes[0], &Fight{Place: id, From: Hex{3, 4}}, []string{"congelado_arco"}, nil, seeded(1))
	s.hero(Nimbo).HP = 0
	for _, h := range s.standing() {
		s.leave(h)
	}
	s.settled(seeded(1))
	if s.Phase != PhaseRoad || s.Day != 3 || len(s.Due) != 0 {
		t.Errorf("%s on day %d, due %v", s.Phase, s.Day, s.Due)
	}
}

// ---- The story ----

func TestTheFirstNight(t *testing.T) {
	for _, end := range []string{"won", "lost", "fled"} {
		s := departed(t)
		if s.Phase != PhaseFight || s.Fight.Story != "ataque" || !slices.Equal(s.Stories, []string{"ataque"}) || s.fightView().Scene != "vila" || len(s.Fight.Foes) != 2 {
			t.Fatalf("%s, %v", s.Phase, s.Stories)
		}
		candles := s.Candles
		s.hero(Junco).HP = 0
		switch end {
		case "won":
			for _, e := range s.Fight.Foes {
				e.HP = 0
			}
		case "lost":
			for _, h := range s.Heroes {
				h.HP = 0
			}
		case "fled":
			for _, h := range s.standing() {
				s.leave(h)
			}
		}
		s.settled(seeded(1))
		if end == "won" {
			if s.Phase != PhaseLoot || len(s.Loot.Items) == 0 {
				t.Fatalf("the first spoils: %s, %+v", s.Phase, s.Loot)
			}
			must(t, s, Action{Type: "move_on"})
		}
		if s.Phase != PhaseRoad || s.Day != 1 || s.Candles != candles || !slices.Contains(s.Stories, "badalo") || !carries(s, "broquel_da_alda") {
			t.Fatalf("%s: %s on day %d, %d candles, %v", end, s.Phase, s.Day, s.Candles, s.Stories)
		}
		for _, h := range s.Heroes {
			if h.HP != h.maxHP() || h.Steps != s.steps(h) || h.Acted || h.Done || h.At != s.Haven {
				t.Errorf("%s: %s starts the road with %d of %d life, %d steps", end, h.ID, h.HP, h.maxHP(), h.Steps)
			}
		}
	}
}

func TestScenesAreToldOnce(t *testing.T) {
	seen := map[string]bool{}
	for _, c := range scenes {
		if seen[c.ID] || c.Title == "" || c.Picture == "" || len(c.Lines) == 0 {
			t.Errorf("%s is missing something, or is there twice", c.ID)
		}
		seen[c.ID] = true
	}
	s := onRoad(t)
	n := len(s.Stories)
	s.tell("lenda")
	s.tell("lenda")
	s.tell("")
	if len(s.Stories) != n+1 {
		t.Errorf("%v", s.Stories)
	}
	for _, id := range s.Stories {
		if !seen[id] {
			t.Errorf("no scene %s", id)
		}
	}
	// Each guardian that falls tells a part of it, paid or beaten.
	for i, want := range []string{"lenda", "promessa", "sino"} {
		s := onRoad(t)
		s.Fight = nil
		brawl(t, s, guardians[i])
		s.Fight.Foes[0].HP = 0
		s.settled(seeded(1))
		if !slices.Contains(s.Stories, want) || !seen[want] {
			t.Errorf("%s tells %v", guardians[i], s.Stories)
		}
	}
}

// atTower puts the company in front of the last door.
func atTower(t *testing.T) (*State, int) {
	t.Helper()
	s := onRoad(t)
	p := &s.Map.Places[slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Kind == KindTower })]
	var by Hex
	for _, x := range p.At.around() {
		if terrainCost(s.Map.tile(x)) > 0 {
			by = x
		}
	}
	for i := range s.Map.Seen {
		s.Map.Seen[i] = true
	}
	for i := range s.Map.Places {
		if q := &s.Map.Places[i]; q.At == by {
			q.At = Hex{0, 0}
		}
	}
	for _, h := range s.Heroes {
		h.At, h.Brasa = by, 0
	}
	return s, p.ID
}

func TestNunoAndTheLastDoor(t *testing.T) {
	s, id := atTower(t)
	from := s.Heroes[0].At
	at := s.Map.place(id).At
	knock := func() { must(t, s, Action{Type: "move", Hero: Berila, X: at.X, Y: at.Y}) }
	knock()
	if s.Phase != PhaseMeet || s.meetView().Name != "A Última Porta" || !slices.Contains(s.Stories, "gaveta") {
		t.Fatalf("%s: %+v, %v", s.Phase, s.Meeting, s.Stories)
	}
	must(t, s, Action{Type: "engage", Hero: Berila, How: "fight"}, seeded(1))
	if e := s.Fight.Foes[0]; e.Def != "nuno" || e.Weapon.Item != "arco_de_nuno" || s.fightView().Scene != "porta" {
		t.Fatalf("%+v in %s", e, s.fightView().Scene)
	}
	s.Fight.Foes[0].HP = 0
	s.settled(seeded(1))
	if s.Phase != PhaseLoot || !slices.Contains(s.Stories, "nuno") || !slices.ContainsFunc(s.Loot.Items, func(it LootItem) bool { return it.Item == "arco_de_nuno" }) {
		t.Fatalf("%s, %+v", s.Phase, s.Loot)
	}
	must(t, s, Action{Type: "move_on"})
	// The door is open, and the company outside of it: it may rest, and go in when it is ready.
	h := s.hero(Berila)
	if p := s.Map.place(id); p.Gone || p.Room != 1 || h.At != from {
		t.Fatalf("%+v, Berila at %v", p, h.At)
	}
	must(t, s, Action{Type: "end_day", Hero: s.Turn, All: true})
	if s.Phase != PhaseRoad {
		t.Fatalf("they couldn't sleep: %s", s.Phase)
	}
	turnOf(s, Berila)
	knock()
	if v := s.meetView(); v.Name != "Torre do Sino" || len(v.Foes) != 1 || v.Foes[0].Def != "invernia" {
		t.Fatalf("%+v", v)
	}
	must(t, s, Action{Type: "engage", Hero: Berila, How: "retreat"})
	turnOf(s, Berila).Steps = 4
	knock()
	must(t, s, Action{Type: "engage", Hero: Berila, How: "fight"}, seeded(1))
	if s.fightView().Scene != "torre" {
		t.Errorf("in %s", s.fightView().Scene)
	}
	// Running from any of her faces starts it all over.
	s.Fight.Foes[0].HP = 0
	s.settled(seeded(1))
	if s.Fight.face().Def != "invernia_tormenta" {
		t.Fatalf("%+v", s.Fight.face())
	}
	for _, h := range s.standing() {
		s.leave(h)
	}
	s.settled(seeded(1))
	if p := s.Map.place(id); s.Phase != PhaseRoad || p.Gone || p.Room != 1 || p.HP != nil || !slices.Equal(p.Foes, []string{"invernia"}) {
		t.Fatalf("%s: %+v", s.Phase, p)
	}
}

// Three who only reach what is in front of them still bring the storm down: what the heart gives,
// it gives of its own.
func TestTheHeartRunsOut(t *testing.T) {
	s := onRoad(t, Berila, Petrucio, Teodora)
	arms(s, s.hero(Teodora), "espada_de_feira")
	brawl(t, s, "invernia")
	s.Fight.Foes[0].HP = 0
	s.settled(seeded(1))
	storm, heart := s.foesUp()[0], s.foesUp()[1]
	for range 400 {
		if s.Fight.face().Def != "invernia_tormenta" {
			break
		}
		for _, h := range s.Heroes {
			h.HP, h.Life, h.Status, h.Brasa = 900, 900, nil, 0
			h.Weapon.Dur = h.Weapon.Max
		}
		must(t, s, Action{Type: "ability", Ability: "basica", Target: storm.ID}, seeded(uint64(s.Seq)))
	}
	if s.Fight.face().Def != "alvorada" || s.Fight.Round > 30 || !heart.Fled && heart.HP > 0 {
		t.Errorf("round %d, and she has %d with a heart of %d", s.Fight.Round, storm.HP, heart.HP)
	}
}

func TestSheRemembers(t *testing.T) {
	s := onRoad(t)
	brawl(t, s, "alvorada")
	e := s.Fight.Foes[0]
	e.Step, e.Turns = 0, 0
	s.plan(e, seeded(1))
	if e.Move != 0 {
		t.Errorf("move %d", e.Move)
	}
	s.Marks, s.Flags[flagCairn] = []string{"a", "b", "c", "d"}, 1
	if s.clues() != cluesNeeded {
		t.Fatalf("%d clues", s.clues())
	}
	s.plan(e, seeded(1))
	if e.def().Moves[e.Move].Special != "lembrar" {
		t.Error("they know her name, and she doesn't stop for a moment")
	}
	s.foeTurn(e, seeded(1))
	if !hasStatus(e.Status, StExposed) {
		t.Errorf("%+v", e.Status)
	}
}

// atVote is a company that has just beaten her.
func atVote(t *testing.T, players ...string) *State {
	t.Helper()
	s := onRoad(t)
	s.Players = players
	for i, h := range s.Heroes {
		h.Owner = players[i%len(players)]
	}
	brawl(t, s, "alvorada")
	s.Fight.Foes[0].HP = 0
	s.settled(seeded(1))
	if s.Phase != PhaseVote || s.Fight != nil {
		t.Fatalf("phase %s", s.Phase)
	}
	return s
}

func TestTheVote(t *testing.T) {
	vote := func(s *State, user, option string) error {
		return Apply(s, user, user == "ana", Action{Type: "vote", Option: option}, seeded(1))
	}
	s := atVote(t, "ana", "bia", "caio")
	if v := ViewOf(s, "bia").Vote; len(v.Options) != 3 || v.Options[2].Why == "" || v.Options[0].Why != "" {
		t.Fatalf("%+v", v)
	}
	if err := vote(s, "ana", EndName); err == nil || !strings.Contains(err.Error(), "0 de 5 pistas") {
		t.Errorf("%v", err)
	}
	if vote(s, "ana", "fugir") == nil || vote(s, "dora", EndKill) == nil {
		t.Error("a vote for nothing, or from nobody")
	}
	for user, o := range map[string]string{"ana": EndKill, "bia": EndRing} {
		if err := vote(s, user, o); err != nil {
			t.Fatal(err)
		}
	}
	// Until they are counted, each one only sees their own.
	if v := ViewOf(s, "bia").Vote; len(v.Votes) != 1 || v.Votes["bia"] != EndRing || !slices.Equal(v.Voted, []string{"ana", "bia"}) || v.Counted {
		t.Errorf("Bia sees %+v", v)
	}
	if v := ViewOf(s, "caio").Vote; len(v.Votes) != 0 {
		t.Errorf("Caio sees %+v", v)
	}
	for _, e := range s.Events {
		if e.Type == EvVote && (e.Text != "" || e.Hero != "") {
			t.Errorf("the vote is told: %+v", e)
		}
	}
	if err := Apply(s, "ana", true, Action{Type: "decide", Option: EndKill}, seeded(1)); err == nil || !strings.Contains(err.Error(), "falta gente") {
		t.Errorf("Ana decided for Caio: %v", err)
	}
	// Whoever changes their mind may, until it is settled.
	if err := vote(s, "ana", EndRing); err != nil || s.Phase != PhaseVote || len(s.Votes) != 2 {
		t.Fatalf("%v, %v", err, s.Votes)
	}
	if err := vote(s, "caio", EndRing); err != nil || s.Phase != PhaseBell {
		t.Fatalf("%v, %s", err, s.Phase)
	}
	must(t, s, Action{Type: "vote", Option: EndRing}) // a late tap
	ringer := s.ringer().ID
	for _, o := range s.Heroes {
		if o.ID != ringer {
			refuse(t, s, Action{Type: "ring", Hero: o.ID}, "Quem toca")
		}
	}
	must(t, s, Action{Type: "ring", Hero: ringer})
	must(t, s, Action{Type: "ring", Hero: ringer})
	if s.Phase != PhaseOver || !s.Won || s.Ending != EndRing || !slices.Contains(s.Stories, "fim-sino") {
		t.Fatalf("%s, won %v, %q", s.Phase, s.Won, s.Ending)
	}

	// A tie is for whoever leads the room, among the ones that tied.
	s = atVote(t, "ana", "bia")
	s.Marks = make([]string, 5)
	if err := vote(s, "ana", EndKill); err != nil {
		t.Fatal(err)
	}
	if err := vote(s, "bia", EndName); err != nil || s.Phase != PhaseVote {
		t.Fatalf("%v, %s", err, s.Phase)
	}
	if tie := ViewOf(s, "bia").Vote.Tie; !slices.Equal(tie, []string{EndKill, EndName}) || ViewOf(s, "bia").Vote.Votes["ana"] != EndKill {
		t.Errorf("tied: %v", tie)
	}
	if err := vote(s, "bia", EndKill); err == nil || !strings.Contains(err.Error(), "já foram contados") {
		t.Errorf("Bia changed her vote after the count: %v", err)
	}
	if Apply(s, "bia", false, Action{Type: "decide", Option: EndName}, seeded(1)) == nil {
		t.Error("Bia settled it")
	}
	refuse(t, s, Action{Type: "decide", Option: EndRing}, "mais votadas")
	must(t, s, Action{Type: "decide", Option: EndName})
	if s.Phase != PhaseOver || s.Ending != EndName {
		t.Fatalf("%s, %q", s.Phase, s.Ending)
	}

	// Somebody who left doesn't hold the others forever.
	s = atVote(t, "ana", "bia")
	must(t, s, Action{Type: "vote", Option: EndKill})
	refuse(t, s, Action{Type: "decide", Option: EndKill}, "falta gente")
	s.idle = true
	must(t, s, Action{Type: "decide"}) // the only vote there is
	if s.Phase != PhaseOver || s.Ending != EndKill {
		t.Fatalf("%s, %q", s.Phase, s.Ending)
	}
	if got := ViewOf(s, "bia").Ending.Votes; got["ana"] != EndKill {
		t.Errorf("who wanted what: %v", got)
	}

	// Nor when those who stayed don't agree.
	s = atVote(t, "ana", "bia", "caio")
	for user, o := range map[string]string{"ana": EndKill, "bia": EndRing} {
		if err := vote(s, user, o); err != nil {
			t.Fatal(err)
		}
	}
	s.idle = true
	must(t, s, Action{Type: "decide"})
	if v := ViewOf(s, "ana").Vote; s.Phase != PhaseVote || !v.Counted || len(v.Tie) != 2 || len(v.Votes) != 2 {
		t.Fatalf("%s, %+v", s.Phase, v)
	}
	must(t, s, Action{Type: "decide", Option: EndKill})
	if s.Phase != PhaseOver {
		t.Fatalf("%s", s.Phase)
	}

	// Alone, one vote is all there is.
	s = atVote(t, "ana")
	must(t, s, Action{Type: "vote", Option: EndKill})
	if s.Phase != PhaseOver || s.Ending != EndKill {
		t.Fatalf("%s, %q", s.Phase, s.Ending)
	}
}

func TestEveryEnding(t *testing.T) {
	lasts := map[string]bool{}
	for how, scene := range map[string]string{EndKill: "fim-matar", EndRing: "fim-sino", EndName: "fim-nome", "": ""} {
		s := atVote(t, "ana")
		s.Marks = make([]string, 5)
		if how == "" {
			s.finish("")
		} else {
			must(t, s, Action{Type: "vote", Option: how})
			if how == EndRing {
				must(t, s, Action{Type: "ring", Hero: s.ringer().ID})
			}
			if !slices.Contains(s.Stories, scene) {
				t.Errorf("%s isn't told: %v", scene, s.Stories)
			}
		}
		o := s.Outcome()
		if o == nil || o.Results[0].Won != (how != "") || o.Summary == "" || slices.Contains(o.Earned["ana"], achName) != (how == EndName) {
			t.Errorf("%q: %+v", how, o)
		}
		e := ViewOf(s, "ana").Ending
		if e.How != how || e.Won != (how != "") || len(e.Lines) != PartySize || e.Last == "" || lasts[e.Last] {
			t.Errorf("%q: %+v", how, e)
		}
		lasts[e.Last] = true
		for _, l := range e.Lines {
			if l.Text == "" || lasts[l.Text] {
				t.Errorf("%q: %s ends like somebody else", how, l.Name)
			}
			lasts[l.Text] = true
		}
	}
}

// ---- What is kept ----

// A journey from before these rules shows as over, says why, and gives nobody a result.
func TestOldJourneysAreOver(t *testing.T) {
	old := `{"difficulty":"jornada","phase":"estrada","day":7,"players":["ana","bia"],"heroes":[{"id":"bento","owner":"ana","weapon":"espada_de_feira","trinkets":["broquel_da_alda",""]}],"bag":["pao_de_viagem"],"stats":{}}`
	var s State
	if err := decode([]byte(old), &s); err != nil {
		t.Fatal(err)
	}
	v := ViewOf(&s, "ana")
	if v.Phase != PhaseOver || v.Ending == nil || !v.Ending.Old || v.Ending.Summary == "" || len(v.Heroes) != 0 {
		t.Errorf("%+v", v)
	}
	if _, err := json.Marshal(v); err != nil {
		t.Error(err)
	}
	if s.Outcome() != nil {
		t.Error("nobody won or lost it")
	}
	if g := GlanceAt(&s); g.Status == "" || len(g.Waiting) != 0 {
		t.Errorf("%+v", g)
	}
	if err := Apply(&s, "ana", true, Action{Type: "end_day", Hero: "bento"}, seeded(1)); err == nil {
		t.Error("it goes on")
	}
	// What these rules start, they read back.
	raw, _ := json.Marshal(onRoad(t))
	if err := decode(raw, &s); err != nil || s.Phase != PhaseRoad || len(s.Heroes) != PartySize {
		t.Errorf("%v, %s", err, s.Phase)
	}
}

// Everything a journey is goes through the database at every action.
func TestAJourneySurvivesTheDatabase(t *testing.T) {
	at := map[string]bool{}
	for seed := range uint64(6) {
		s := onRoad(t, Jatoba, Berila, Sabia)
		rng := seeded(seed)
		for range 500 {
			raw, err := json.Marshal(s)
			if err != nil {
				t.Fatal(err)
			}
			var back State
			if err := decode(raw, &back); err != nil {
				t.Fatal(err)
			}
			again, _ := json.Marshal(&back)
			if string(raw) != string(again) {
				t.Fatalf("in %s it comes back different:\n%s\n%s", s.Phase, raw, again)
			}
			a, _ := json.Marshal(ViewOf(s, "ana"))
			b, _ := json.Marshal(ViewOf(&back, "ana"))
			if string(a) != string(b) {
				t.Fatalf("in %s the screen comes back different", s.Phase)
			}
			at[s.Phase] = true
			s = &back
			list := offers(ViewOf(s, "ana"))
			if s.Phase == PhaseOver {
				break
			}
			must(t, s, list[rng.IntN(len(list))], rng)
		}
	}
	for _, p := range []string{PhaseRoad, PhaseFight, PhaseLoot, PhaseMeet} {
		if !at[p] {
			t.Errorf("no journey went through %s", p)
		}
	}
}
