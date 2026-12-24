package neve

import (
	"math/rand/v2"
	"slices"
)

// The ice is the journey's clock. It starts beyond the tower and comes south, some tenths of a
// row a day; the day it reaches the first village, the journey is lost.

// front is the first frozen row: everything from it north is under the ice.
func (s *State) front() int { return (s.Ice + 9) / 10 }

// frozen says the ice has come to a hex.
func (s *State) frozen(h Hex) bool { return h.Y >= s.front() }

// daysLeft is how many days the ice still takes to the first village.
func (s *State) daysLeft() int { return s.Hold + (max(s.Ice, 0)+s.level().Pace-1)/s.level().Pace }

// iceTurn is the turn of the ice: everyone sleeps, it comes down, and what roams, roams.
func (s *State) iceTurn(rng *rand.Rand) {
	s.advance(rng)
	if s.Phase == PhaseOver {
		return
	}
	s.roam(rng)
}

// due puts something in line for when the company wakes up.
func (s *State) due(id int) {
	if !slices.Contains(s.Due, id) {
		s.Due = append(s.Due, id)
	}
}

// haven is where a lost company wakes up: the last safe place it was in, or the nearest one the
// ice didn't take.
func (s *State) haven() Hex {
	if p := s.Map.at(s.Haven); p == nil || !p.Frozen {
		return s.Haven
	}
	best := s.Map.village(0)
	for i := range s.Map.Places {
		p := &s.Map.Places[i]
		if p.Visited && !p.Frozen && (p.Kind == KindTown || p.Kind == KindFire) && dist(p.At, s.Haven) < dist(best.At, s.Haven) {
			best = p
		}
	}
	return best.At
}

// advance brings the ice down one day, and freezes what it reaches.
func (s *State) advance(rng *rand.Rand) {
	if s.Hold > 0 {
		s.Hold--
		s.emit(Event{Type: EvIce, Amount: 0, Y: s.front()})
		return
	}
	before, season := s.front(), s.season()
	s.Ice -= s.level().Pace
	if s.Ice <= 0 {
		s.Ice = 0
		s.finish("")
		return
	}
	s.emit(Event{Type: EvIce, Amount: before - s.front(), Y: s.front()})
	if now := s.season(); now != season {
		s.emit(Event{Type: EvSeason, Text: now})
	}
	for i := range s.Map.Places {
		p := &s.Map.Places[i]
		if p.Kind != KindTown || p.Frozen || p.Held || !s.frozen(p.At) {
			continue
		}
		// Whoever is close enough stands in its streets; with nobody there, it freezes.
		if slices.ContainsFunc(s.Heroes, func(h *Hero) bool { return h.HP > 0 && dist(h.At, p.At) <= 2 }) {
			s.due(p.ID)
			continue
		}
		s.freeze(p, rng)
	}
	// A patrol of frozen warriors comes with it into each region below the Serra.
	for s.Bands < regions-1 && s.front() < (regions-1-s.Bands)*regRows {
		s.band(regions-2-s.Bands, rng)
		s.Bands++
	}
}

// freeze is the ice taking a village: whoever it holds stands in its streets.
func (s *State) freeze(p *Place, rng *rand.Rand) {
	p.Frozen, p.HP = true, nil
	if len(p.Foes) == 0 { // those who came for it stay, when nobody stopped them
		p.Foes = s.garrison(p, rng)
	}
	for _, h := range s.Heroes {
		if h.At == p.At {
			h.Busy = nil
		}
	}
	if !s.Map.Seen[p.At.index()] {
		// They only see the lights go out, far to the north.
		s.emit(Event{Type: EvFrozen})
		s.note("Uma vila ao norte apagou as luzes. O gelo chegou lá primeiro.")
		return
	}
	s.emit(Event{Type: EvFrozen, Place: p.ID, X: p.At.X, Y: p.At.Y, Text: townDefs[p.Def].Name})
	s.note("O gelo tomou %s.", townDefs[p.Def].Name)
}

// garrison is who comes with the ice into a village.
func (s *State) garrison(p *Place, rng *rand.Rand) []string {
	band := slices.Clone(frozenBands[rng.IntN(len(frozenBands))])
	if p.At.region() > 0 {
		band = append(band, "congelado_arco")
	}
	return band
}

// hold is a village that stood, or was lit again: it stays so, and the ice loses a day; two, when
// it was never lost.
func (s *State) hold(p *Place) {
	held := s.Hold
	s.Hold++
	if !p.Frozen {
		s.Hold++ // it never even went dark
	}
	p.Frozen, p.Held, p.HP, p.Foes = false, true, nil, nil
	s.Stats.Villages++
	s.Haven = p.At
	s.emit(Event{Type: EvHeld, Amount: s.Hold - held, Place: p.ID, X: p.At.X, Y: p.At.Y, Text: townDefs[p.Def].Name})
	s.note("%s continua acesa, e o gelo perdeu tempo.", townDefs[p.Def].Name)
}

// band puts a patrol of frozen warriors on the road, right at the edge of the ice.
func (s *State) band(region int, rng *rand.Rand) {
	var list []Hex
	for i := range s.Map.Tiles {
		x := hexAt(i)
		if x.region() != region || terrainCost(s.Map.tile(x)) < 0 || s.Map.at(x) != nil || s.Map.narrow(x) {
			continue
		}
		if x.Y < s.front()-1 || slices.ContainsFunc(s.Heroes, func(h *Hero) bool { return dist(h.At, x) < 3 }) {
			continue
		}
		list = append(list, x)
	}
	if len(list) == 0 {
		return
	}
	s.Map.add(Place{Kind: KindBand, At: list[rng.IntN(len(list))], Foes: slices.Clone(frozenBands[rng.IntN(len(frozenBands))])})
}

// roam moves everything that walks at night.
func (s *State) roam(rng *rand.Rand) {
	for i := range s.Map.Places {
		p := &s.Map.Places[i]
		if p.Gone {
			continue
		}
		switch {
		case p.Kind == KindOmen:
			s.prowl(p, 2, far)
		case p.Kind == KindBand:
			s.prowl(p, 2, 5)
		case p.Kind == KindGroup && p.Roams:
			s.prowl(p, 1, 3)
		}
	}
	// The great ones lick their wounds: hitting and running is no way to bring one down.
	for i := range s.Map.Places {
		p := &s.Map.Places[i]
		if p.Gone || len(p.HP) == 0 || !foes[p.Foes[0]].Elite {
			continue
		}
		whole := true
		for j, hp := range p.HP {
			if hp > 0 {
				_, full, _ := s.strength(p.Foes[j], p.home())
				p.HP[j] = min(hp+full/2, full)
				whole = whole && p.HP[j] == full
			}
		}
		if whole && !slices.Contains(p.HP, 0) {
			p.HP = nil
		}
	}
	for i := range s.Omens {
		if o := &s.Omens[i]; !o.Awake && o.Day <= s.Day {
			s.wakeOmen(o, rng)
		}
	}
	// Whoever got next to a hero out in the open falls on them.
	for i := range s.Map.Places {
		p := &s.Map.Places[i]
		if p.Gone || p.Kind != KindOmen && p.Kind != KindBand && !(p.Kind == KindGroup && p.Roams) {
			continue
		}
		for _, h := range s.Heroes {
			if safe, _ := s.shelter(h); !safe && dist(p.At, h.At) <= 1 && h.At != p.At {
				s.due(p.ID)
				break
			}
		}
	}
}

// prowlWays is where creatures can go: any open ground, but not past other creatures, nor into
// villages and campfires.
func (s *State) prowlWays(from Hex) (total, prev [Cols * Rows]int) {
	return walk(from, func(x Hex) (int, bool) {
		if terrainCost(s.Map.tile(x)) < 0 {
			return -1, false
		}
		return 1, s.Map.at(x) == nil
	})
}

// prowl moves something toward the nearest hero it can sense, stopping next to them.
func (s *State) prowl(p *Place, steps, senses int) {
	total, prev := s.prowlWays(p.At)
	var prey *Hero
	for _, h := range s.Heroes {
		if d := total[h.At.index()]; d < far && d <= senses && (prey == nil || d < total[prey.At.index()]) {
			prey = h
		}
	}
	if prey == nil {
		return
	}
	from := p.At
	way := route(prey.At, prev)
	for i, x := range way {
		if i >= steps || i == len(way)-1 || s.Map.at(x) != nil {
			break
		}
		p.At = x
	}
	if p.At == from {
		return
	}
	seen := s.Map.Seen[from.index()] || s.Map.Seen[p.At.index()]
	if p.Kind == KindOmen {
		s.Map.Seen[p.At.index()] = true
	}
	if seen {
		s.emit(Event{Type: EvProwl, Place: p.ID, X: p.At.X, Y: p.At.Y})
	}
}

// next starts whatever the night brought to somebody's side, one thing at a time.
func (s *State) next(rng *rand.Rand) {
	for s.Phase == PhaseRoad && len(s.Due) > 0 {
		p := s.Map.place(s.Due[0])
		s.Due = s.Due[1:]
		if p == nil || p.Gone {
			continue
		}
		if p.Kind == KindTown {
			s.siege(p, rng)
			continue
		}
		for _, h := range s.Heroes {
			if safe, _ := s.shelter(h); !safe && h.HP > 0 && dist(p.At, h.At) <= 1 {
				// Somebody lying in wait next to it gets the first blow.
				if i := slices.IndexFunc(s.Heroes, func(o *Hero) bool { return o.Ambush && dist(o.At, p.At) <= 1 }); i >= 0 {
					o := s.Heroes[i]
					s.note("%s esperava por eles.", o.name())
					s.startFight(o, &Fight{Place: p.ID, From: o.At, First: "herois", Boost: true}, p.Foes, p.HP, rng)
					return
				}
				s.meet(h, p, h.At, true)
				return
			}
		}
	}
}

// siege is the ice at a village's door, with heroes in the way.
func (s *State) siege(p *Place, rng *rand.Rand) {
	if p.Held || p.Frozen {
		return
	}
	var who *Hero
	for _, h := range s.Heroes {
		if h.HP > 0 && dist(h.At, p.At) <= 2 && (who == nil || dist(h.At, p.At) < dist(who.At, p.At)) {
			who = h
		}
	}
	if who == nil {
		s.freeze(p, rng)
		return
	}
	// Nobody sleeps through it.
	for _, h := range s.Heroes {
		if dist(h.At, p.At) <= 2 {
			h.Rested = ""
			h.At = p.At
		}
	}
	p.Foes, p.HP = s.garrison(p, rng), nil
	s.tell("cerco")
	s.startFight(who, &Fight{Town: p.ID, From: p.At}, p.Foes, nil, rng)
}
