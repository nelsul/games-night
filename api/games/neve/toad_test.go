package neve

import (
	"slices"
	"testing"
)

// The Grande Sapo sleeps in the marsh of every map, off the road, and Quim says where.
func TestToadDen(t *testing.T) {
	for seed := range uint64(500) {
		m := generate(seeded(seed))
		n := 0
		for i := range m.Places {
			p := &m.Places[i]
			if p.Def != toad {
				continue
			}
			n++
			if p.Kind != KindGroup || p.At.region() != 2 || m.tile(p.At) == Road || m.narrow(p.At) || !slices.Equal(p.Foes, []string{toad}) {
				t.Fatalf("seed %d: %+v on %s", seed, *p, m.tile(p.At))
			}
		}
		if n != 1 {
			t.Fatalf("seed %d has %d toads", seed, n)
		}
	}
	s := onRoad(t)
	den := s.Map.Places[slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Def == toad })]
	if s.Map.Seen[den.At.index()] {
		t.Fatal("it is on the map from the start")
	}
	h := s.Heroes[0]
	h.At = s.Map.village(2).At
	s.arrive(h, seeded(1))
	if !s.Map.Seen[den.At.index()] {
		t.Fatal("Porto-Bruma says nothing about it")
	}
	if i := slices.IndexFunc(s.mapView().Places, func(p PlaceView) bool { return p.ID == den.ID }); i < 0 || s.mapView().Places[i].Name != foes[toad].Name {
		t.Fatal("it has no name on the map")
	}
}

// Nothing but the toad's belly has the hammer: no chest, no market, no guardian.
func TestHammerOnlyInTheToad(t *testing.T) {
	for _, rarity := range []string{RarityStart, RarityCommon, RarityGood, RarityRare, RarityRelic} {
		if slices.Contains(pool(rarity, gear...), hammer) {
			t.Errorf("it is drawn with what is %s", rarity)
		}
	}
	if got := pool(RarityLegend, gear...); !slices.Equal(got, []string{hammer}) {
		t.Errorf("legends: %v", got)
	}
	s := onRoad(t)
	den := s.Map.place(s.Map.Places[slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Def == toad })].ID)
	h := s.Heroes[0]
	h.At = den.At
	s.startFight(h, &Fight{Place: den.ID, From: den.At, First: "herois"}, den.Foes, nil, seeded(3))
	e := s.Fight.Foes[0]
	if e.Weapon != nil {
		t.Fatal("it holds the hammer, where it could break")
	}
	e.HP = 0
	s.fell(e)
	s.settled(seeded(1))
	if s.Phase != PhaseLoot || !slices.ContainsFunc(s.Loot.Items, func(it LootItem) bool { return it.Item == hammer }) || !slices.Contains(s.Stories, "marreta") || !s.Stats.Toad || !den.Gone {
		t.Fatalf("%s, %+v, %v", s.Phase, s.Loot, s.Stories)
	}
	if !isRelic(hammer) || !isRelic(hammer+"+") || !keeps(hammer) {
		t.Error("it could be sold or left behind")
	}
	s.Phase, s.Won = PhaseOver, false
	if !slices.Contains(s.Outcome().Earned["ana"], achToad) {
		t.Error("the achievement asks for more than the toad")
	}
}

// It swallows the weapon of whoever it goes for, who fights on with their fists or with
// something out of the bag, and always gets it back.
func TestToadSwallows(t *testing.T) {
	start := func() (*State, *Foe, *Hero, *Thing) {
		s := onRoad(t)
		brawl(t, s, toad)
		e, h := s.Fight.Foes[0], s.hero(Berila)
		if e.Move != -1 {
			t.Fatal("it is awake on the first round")
		}
		return s, e, h, h.Weapon
	}
	s, e, h, own := start()
	s.swallow(e, h)
	if h.arm() != fists || e.Belly != own || !has(s, EvItem, func(e Event) bool { return e.Item == own.Item && e.Amount == -1 && e.Hero == h.ID }) {
		t.Fatalf("%+v, %+v", h.Weapon, e.Belly)
	}
	if v := s.fightView().Foes[0]; v.Belly == nil || v.Belly.Item != own.Item {
		t.Error("nobody is told what it has inside")
	}
	other := s.hero(Junco)
	bow := other.Weapon
	if s.swallow(e, other); other.Weapon != bow {
		t.Error("it swallowed two")
	}
	s.special(e, &Move{Special: "cuspir"}, nil, 0, 0, seeded(1))
	if h.Weapon != own || e.Belly != nil {
		t.Fatal("it kept it")
	}

	// With another weapon in hand by then, the first one goes to the bag, and the fists nowhere.
	s, e, h, own = start()
	until(t, s, Berila)
	s.swallow(e, h)
	pack(s, "malho_de_ferrador")
	must(t, s, Action{Type: "equip", Hero: Berila, UID: s.Bag[0].UID}, unlucky())
	if h.Weapon.Item != "malho_de_ferrador" || len(s.Bag) != 0 {
		t.Fatalf("%+v, %+v", h.Weapon, s.Bag)
	}
	e.HP = 0
	s.fell(e)
	if h.Weapon.Item != "malho_de_ferrador" || !slices.Contains(s.Bag, own) {
		t.Fatalf("%+v, %+v", h.Weapon, s.Bag)
	}

	// Whoever runs or falls doesn't leave it there, and a broken one isn't worth swallowing.
	s, e, h, own = start()
	s.swallow(e, h)
	s.closeFight()
	if h.Weapon != own {
		t.Error("it is gone with the toad")
	}
	s, e, h, own = start()
	own.Dur = 0
	if s.swallow(e, h); e.Belly != nil {
		t.Error("it swallowed something broken")
	}
}
