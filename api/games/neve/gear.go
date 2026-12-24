package neve

import "slices"

// Thing is one object: in the bag, on a hero, or in the hands of a creature. Two swords of the
// same kind are two things, each with its own wear.
type Thing struct {
	UID  int    `json:"uid"`
	Item string `json:"item"`
	Dur  int    `json:"dur"`
	Max  int    `json:"max,omitempty"`  // 0 for what doesn't wear
	Half bool   `json:"half,omitempty"` // in a Pedreiro's hands: half a use already spent
}

func (t *Thing) def() *Item   { return items[t.Item] }
func (t *Thing) broken() bool { return t.Max > 0 && t.Dur <= 0 }

// thing makes one, new.
func (s *State) thing(id string) *Thing {
	s.NextUID++
	n := items[id].Dur
	return &Thing{UID: s.NextUID, Item: id, Dur: n, Max: n}
}

// used makes one that already went through something: what is found on the road and on who
// carried it. pct is how much of it is left.
func (s *State) used(id string, pct int) *Thing {
	t := s.thing(id)
	if t.Max > 0 {
		t.Dur = max(t.Max*pct/100, 1)
	}
	return t
}

// piles says a thing goes on top of others of its kind in the bag, in one place for all of them.
func piles(id string) bool { return item(id).Kind == ItemUse || item(id).Kind == ItemStuff }

// places is how many of the bag's sixteen are taken.
func (s *State) places() int {
	n := 0
	for i, t := range s.Bag {
		if !piles(t.Item) || s.ofKind(t.Item) == i {
			n++
		}
	}
	return n
}

// full says there is no place in the bag for a thing.
func (s *State) full(t *Thing) bool {
	return s.places() >= BagSize && !(piles(t.Item) && s.ofKind(t.Item) >= 0)
}

// inBag finds a thing in the bag; -1 when it isn't there.
func (s *State) inBag(uid int) int {
	return slices.IndexFunc(s.Bag, func(t *Thing) bool { return t.UID == uid })
}

// ofKind finds something in the bag by what it is; -1 when there is none.
func (s *State) ofKind(id string) int {
	return slices.IndexFunc(s.Bag, func(t *Thing) bool { return t.Item == id })
}

// take takes something out of the bag; nil when there is none.
func (s *State) take(i int) *Thing {
	if i < 0 {
		return nil
	}
	t := s.Bag[i]
	s.Bag = slices.Delete(s.Bag, i, i+1)
	return t
}

func (s *State) takeItem(id string) bool { return s.take(s.ofKind(id)) != nil }

// give puts something new in the bag. A gift always fits, even past its sixteen places.
func (s *State) give(id string) { s.put(s.thing(id)) }

func (s *State) put(t *Thing) {
	s.Bag = append(s.Bag, t)
	s.emit(Event{Type: EvItem, Item: t.Item, Amount: 1})
}

// slot is where a hero carries a thing.
func (h *Hero) slot(uid int) **Thing {
	for _, p := range []**Thing{&h.Weapon, &h.Shield, &h.Outfit, &h.Trinkets[0], &h.Trinkets[1]} {
		if *p != nil && (*p).UID == uid {
			return p
		}
	}
	return nil
}

// find looks for a thing everywhere the company keeps them.
func (s *State) find(uid int) *Thing {
	if i := s.inBag(uid); i >= 0 {
		return s.Bag[i]
	}
	for _, h := range s.Heroes {
		if p := h.slot(uid); p != nil {
			return *p
		}
	}
	return nil
}

// wear takes n from what a hero uses. Between Pedreiros' hands everything lasts twice as long:
// only every other time counts.
func (s *State) wear(h *Hero, t *Thing, n int) {
	if t == nil || t.Max == 0 || t.Dur <= 0 {
		return
	}
	if h.is(Pedreiros) {
		if t.Half {
			n++
		}
		n, t.Half = n/2, n%2 == 1
	}
	if n == 0 {
		return
	}
	t.Dur = max(t.Dur-n, 0)
	if t.Dur == 0 {
		s.Stats.Broken++
		s.emit(Event{Type: EvBreak, Hero: h.ID, Item: t.Item})
		if s.Fight != nil && t == h.Weapon {
			delete(s.Fight.Empty, h.ID) // there is nothing left to load
		}
		clampHero(h)
	}
}

// wearFoe does the same to what a creature carries.
func (s *State) wearFoe(e *Foe, t *Thing, n int) {
	if t == nil || t.Dur <= 0 {
		return
	}
	t.Dur = max(t.Dur-n, 0)
	if t.Dur == 0 {
		s.emit(Event{Type: EvBreak, Foe: e.ID, Item: t.Item})
	}
}

// mendPrice is what a smith asks to make a thing whole.
func (s *State) mendPrice(p *Place, t *Thing) int {
	if t.Max == 0 || t.Dur >= t.Max {
		return 0
	}
	worth := t.def().Price
	switch {
	case t.def().Rarity == RarityLegend:
		worth = 120
	case t.def().Rarity == RarityRelic:
		worth = 90
	case worth == 0:
		worth = 12
	}
	// A whole thing's repair is a third of what it costs new.
	return s.price(p, max((worth*(t.Max-t.Dur)+3*t.Max-1)/(3*t.Max), 1))
}

// kit is what a Kit de Reparo gives back.
func kit(t *Thing) int { return min((t.Max+1)/2, t.Max-t.Dur) }

// mendable lists everything of the company's that isn't whole: on the heroes first, then in
// the bag.
func (s *State) mendable() []*Thing {
	var out []*Thing
	add := func(t *Thing) {
		if t != nil && t.Max > 0 && t.Dur < t.Max {
			out = append(out, t)
		}
	}
	for _, h := range s.Heroes {
		add(h.Weapon)
		add(h.Shield)
		add(h.Outfit)
	}
	for _, t := range s.Bag {
		add(t)
	}
	return out
}

// stuff is what a material is worth to a smith, for the kind of thing being worked on.
func stuff(id, kind string) int {
	switch {
	case id == "ferro_velho":
		return 12
	case id == "couro_de_fera" && kind != ItemWeapon:
		return 15
	case id == "garra_de_fera" && kind == ItemWeapon:
		return 15
	case id == "presa_de_fera" && kind == ItemWeapon:
		return 20
	}
	return 0
}
