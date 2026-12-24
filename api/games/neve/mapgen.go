package neve

import (
	"math/rand/v2"
	"slices"
)

// Terrains.
const (
	Road   = "estrada"
	Field  = "campo"
	Forest = "floresta"
	Swamp  = "charco"
	Slope  = "encosta"
	Drift  = "neve_funda"
	Water  = "agua"
	Cliff  = "penhasco"
)

// Kinds of place.
const (
	KindTown     = "vila"
	KindFire     = "fogueira"
	KindMark     = "marco"
	KindSite     = "sitio"
	KindEvent    = "evento"
	KindChest    = "bau"
	KindGroup    = "grupo"
	KindGate     = "passagem"
	KindTower    = "torre"
	KindOmen     = "pressagio"
	KindBand     = "patrulha" // frozen warriors, walking with the ice
	KindTrace    = "vestigio" // ground worth searching
	placeSpacing = 2
)

// Offer is one thing a market sells.
type Offer struct {
	Item string `json:"item"`
	Sold bool   `json:"sold,omitempty"`
}

// Place is something on the map.
type Place struct {
	ID      int      `json:"id"`
	Kind    string   `json:"kind"`
	At      Hex      `json:"at"`
	Def     string   `json:"def,omitempty"`  // which village, landmark, site, event or guardian
	Foes    []string `json:"foes,omitempty"` // who stands there
	HP      []int    `json:"hp,omitempty"`   // their life, after a fight the company left
	Gone    bool     `json:"gone,omitempty"` // beaten, visited or emptied
	Room    int      `json:"room,omitempty"` // a site's rooms already done
	Visited bool     `json:"visited,omitempty"`
	Offers  []Offer  `json:"offers,omitempty"`
	Quest   string   `json:"quest,omitempty"` // a village's errand
	Candle  bool     `json:"candle,omitempty"`
	Wood    bool     `json:"wood,omitempty"` // it already sent firewood up the mountain
	Item    string   `json:"item,omitempty"` // in a chest
	Gold    int      `json:"gold,omitempty"`
	For     string   `json:"for,omitempty"`    // the errand a group belongs to
	Home    int      `json:"home,omitempty"`   // the region an omen's creature woke in
	Roams   bool     `json:"roams,omitempty"`  // a group that comes closer when it senses somebody
	Frozen  bool     `json:"frozen,omitempty"` // a village the ice took
	Held    bool     `json:"held,omitempty"`   // one that stood, or was lit again
}

// home is the region that says how strong whoever stands there is.
func (p *Place) home() int {
	if p.Kind == KindOmen {
		return p.Home
	}
	return p.At.region()
}

// Map is the whole board. Only what was revealed leaves the server.
type Map struct {
	Tiles  []string `json:"tiles"`
	Seen   []bool   `json:"seen"`
	Places []Place  `json:"places"`
	Fires  []Hex    `json:"fires,omitempty"` // tonight's camps lit with dry wood
}

func (m *Map) tile(h Hex) string { return m.Tiles[h.index()] }

// at is what still stands on a hex.
func (m *Map) at(h Hex) *Place {
	for i := range m.Places {
		if p := &m.Places[i]; p.At == h && !(p.Gone && p.blocks()) {
			return p
		}
	}
	return nil
}

func (m *Map) place(id int) *Place {
	for i := range m.Places {
		if m.Places[i].ID == id {
			return &m.Places[i]
		}
	}
	return nil
}

func (m *Map) village(region int) *Place {
	for i := range m.Places {
		if p := &m.Places[i]; p.Kind == KindTown && p.At.region() == region {
			return p
		}
	}
	return nil
}

func (m *Map) add(p Place) *Place {
	p.ID = len(m.Places) + 1
	m.Places = append(m.Places, p)
	return &m.Places[len(m.Places)-1]
}

// blocks says creatures hold the place: nobody walks past them.
func (p *Place) blocks() bool {
	switch p.Kind {
	case KindGroup, KindGate, KindTower, KindOmen, KindBand:
		return true
	}
	return false
}

// terrainCost is the steps a terrain takes in good weather; negative when it can't be crossed.
func terrainCost(t string) int {
	switch t {
	case Road, Field:
		return 1
	case Forest, Swamp, Slope, Drift:
		return 2
	}
	return -1
}

// rough is each region's costly ground, and wall what closes it.
var (
	rough = [regions]string{Slope, Forest, Swamp, Slope}
	wall  = [regions]string{Water, Cliff, Water, Cliff}
	// How much of the open ground is costly, in percent.
	roughness = [regions]int{30, 62, 62, 75}
)

// generate draws a map that keeps every promise of check. Nearly every other try does.
func generate(rng *rand.Rand) Map {
	for {
		if m, ok := draw(rng); ok {
			return m
		}
	}
}

// draw makes one map. Each region is eight rows: its last one is a wall with a single gate,
// and a shorter wall halfway up makes the road turn, with a group of creatures in its gap.
func draw(rng *rand.Rand) (Map, bool) {
	m := Map{Tiles: make([]string, Cols*Rows), Seen: make([]bool, Cols*Rows)}
	set := func(h Hex, t string) { m.Tiles[h.index()] = t }

	entry := Hex{rng.IntN(Cols), 0}
	start := entry
	var gaps, gates [regions]Hex
	var roads [regions][]Hex

	for r := range regions {
		base := r * regRows
		top := base + regRows - 1
		for y := base; y <= top; y++ {
			for x := range Cols {
				t := Field
				if rng.IntN(100) < roughness[r] {
					t = rough[r]
					if r == 3 && y >= base+3 {
						t = Drift
					}
				}
				set(Hex{x, y}, t)
			}
		}
		// The road leans one way to the gap and back to the gate, so it is never straight.
		lean := 1
		if entry.X > Cols/2 || entry.X == Cols/2 && rng.IntN(2) == 0 {
			lean = -1
		}
		gap := Hex{entry.X + lean*(2+rng.IntN(2)), base + 3 + rng.IntN(2)}
		gate := Hex{gap.X - lean*(2+rng.IntN(2)), top}
		if gate.X < 0 || gate.X >= Cols {
			return m, false
		}
		for x := range Cols {
			if x != gate.X {
				set(Hex{x, top}, wall[r])
			}
			if x != gap.X {
				set(Hex{x, gap.Y}, wall[r])
			}
		}
		// A few closed hexes, so the open ground isn't all the same.
		for range 2 {
			h := Hex{rng.IntN(Cols), base + rng.IntN(regRows-1)}
			if h != entry && h != gap && dist(h, gap) > 1 && dist(h, gate) > 1 && dist(h, entry) > 1 {
				set(h, wall[r])
			}
		}
		set(entry, Road)
		set(gap, Road)
		set(gate, Road)
		// The road wanders: every hex gets a random price while it is laid.
		price := map[Hex]int{}
		lay := func(from, to Hex) []Hex {
			_, prev := walk(from, func(h Hex) (int, bool) {
				if h.Y < base || h.Y > top || terrainCost(m.tile(h)) < 0 {
					return -1, false
				}
				if price[h] == 0 {
					price[h] = 2 + rng.IntN(4)
				}
				return price[h], true
			})
			return route(to, prev)
		}
		road := append([]Hex{entry}, lay(entry, gap)...)
		road = append(road, lay(gap, gate)...)
		if road[len(road)-1] != gate {
			return m, false
		}
		for _, h := range road {
			set(h, Road)
		}
		gaps[r], gates[r], roads[r] = gap, gate, road
		if r < regions-1 {
			// The next region starts right past the gate.
			next := gate.around()
			next = slices.DeleteFunc(next, func(h Hex) bool { return h.Y != gate.Y+1 })
			entry = next[rng.IntN(len(next))]
		}
	}

	free := func(h Hex, space int) bool {
		if terrainCost(m.tile(h)) < 0 {
			return false
		}
		return !slices.ContainsFunc(m.Places, func(p Place) bool { return dist(p.At, h) < space })
	}
	// spot finds a free hex of the region the test accepts; ok turns false when there is none.
	ok := true
	spot := func(r, space int, test func(Hex) bool) Hex {
		var list []Hex
		for i := r * regRows * Cols; i < (r+1)*regRows*Cols; i++ {
			if h := hexAt(i); free(h, space) && test(h) {
				list = append(list, h)
			}
		}
		if len(list) == 0 {
			ok = false
			return Hex{}
		}
		return list[rng.IntN(len(list))]
	}
	toRoad := func(r int, h Hex) int {
		best := far
		for _, q := range roads[r] {
			best = min(best, dist(q, h))
		}
		return best
	}

	for r := range regions {
		road := roads[r]
		if r < regions-1 {
			m.add(Place{Kind: KindGate, At: gates[r], Def: gateIDs[r], Foes: []string{guardians[r]}})
		} else {
			m.add(Place{Kind: KindTower, At: gates[r], Def: "torre_do_sino", Foes: []string{"nuno"}})
		}
		order := rng.Perm(len(groups[r]))
		m.add(Place{Kind: KindGroup, At: gaps[r], Foes: slices.Clone(groups[r][order[0]])})
		town := start
		switch {
		case r == regions-1:
			town = road[len(road)-4]
		case r > 0:
			town = road[1+rng.IntN(2)]
		}
		if !free(town, 1) {
			return m, false
		}
		tq := townQuests[r]
		m.add(Place{Kind: KindTown, At: town, Def: townIDs[r], Quest: tq[rng.IntN(len(tq))]})
		if r == regions-1 {
			tower := gates[r]
			m.add(Place{Kind: KindEvent, At: spot(r, 1, func(h Hex) bool { d := dist(h, tower); return d >= 2 && d <= 4 && h.Y > gaps[r].Y }), Def: "ultima_fogueira"})
			// The cairn everyone who climbed left a torch in: by the road, as it should be.
			m.add(Place{Kind: KindEvent, At: spot(r, 1, func(h Hex) bool { return toRoad(r, h) <= 1 && h.Y < tower.Y-1 }), Def: "fogueira_da_promessa"})
		}

		marks := slices.Clone(regionMarks[r])
		rng.Shuffle(len(marks), func(i, j int) { marks[i], marks[j] = marks[j], marks[i] })
		// One landmark by the road, the other as far from it as there is room for.
		m.add(Place{Kind: KindMark, At: spot(r, placeSpacing, func(h Hex) bool { d := toRoad(r, h); return d >= 1 && d <= 2 }), Def: marks[0]})
		away := 0
		for i := r * regRows * Cols; i < (r+1)*regRows*Cols; i++ {
			if h := hexAt(i); free(h, placeSpacing) {
				away = max(away, toRoad(r, h))
			}
		}
		m.add(Place{Kind: KindMark, At: spot(r, placeSpacing, func(h Hex) bool { return toRoad(r, h) >= min(away, 4) }), Def: marks[1]})
		m.add(Place{Kind: KindSite, At: spot(r, placeSpacing, func(h Hex) bool { return toRoad(r, h) >= 1 }), Def: siteIDs[r]})
		m.add(Place{Kind: KindFire, At: spot(r, placeSpacing, func(h Hex) bool { return toRoad(r, h) <= 1 && h.Y > gaps[r].Y-2 })})
		events := slices.Clone(regionEvents[r])
		rng.Shuffle(len(events), func(i, j int) { events[i], events[j] = events[j], events[i] })
		n := 3
		if r == regions-1 {
			n = 2 // A Última Fogueira and the cairn are there too
		}
		for _, e := range events[:n] {
			m.add(Place{Kind: KindEvent, At: spot(r, 1, func(h Hex) bool { return toRoad(r, h) <= 3 }), Def: e})
		}
		chests := 1 + rng.IntN(2)
		for range chests {
			m.add(Place{Kind: KindChest, At: spot(r, 1, func(h Hex) bool { return toRoad(r, h) >= 1 }), Gold: 15 + rng.IntN(26), Item: drawGear(r, rng)})
		}
		// Down in the valley one more group walks by the road. Higher up, what walks came with the
		// ice (band).
		if r < 2 {
			m.add(Place{Kind: KindGroup, Roams: true, At: spot(r, 1, func(h Hex) bool { return toRoad(r, h) <= 1 && dist(h, town) >= 2 && dist(h, gaps[r]) >= 2 }), Foes: slices.Clone(groups[r][order[1]])})
		}
		// Ground worth searching, where there is room left for it.
		for range traces {
			var list []Hex
			for i := r * regRows * Cols; i < (r+1)*regRows*Cols; i++ {
				if h := hexAt(i); free(h, 1) && !m.narrow(h) {
					list = append(list, h)
				}
			}
			if len(list) > 0 {
				m.add(Place{Kind: KindTrace, At: list[rng.IntN(len(list))]})
			}
		}
		if !ok {
			return m, false
		}
	}
	// The Grande Sapo sleeps in the marsh, away from the road: nobody finds it by accident.
	away := 0
	for i := 2 * regRows * Cols; i < 3*regRows*Cols; i++ {
		if h := hexAt(i); free(h, 1) && !m.narrow(h) {
			away = max(away, toRoad(2, h))
		}
	}
	m.add(Place{Kind: KindGroup, Def: toad, At: spot(2, 1, func(h Hex) bool { return !m.narrow(h) && toRoad(2, h) >= min(away, 3) }), Foes: []string{toad}})
	if !ok || away < 2 {
		return m, false
	}
	return m, m.check(start)
}

// traces is how many places worth searching each region has.
const traces = 4

// Bounds of the shortest way from the first village to the tower, in steps.
const (
	minRoad = 36
	maxRoad = 44
)

// length is the shortest way between two hexes in good weather, whoever stands on it.
func (m *Map) length(from Hex) [Cols * Rows]int {
	total, _ := walk(from, func(h Hex) (int, bool) { return terrainCost(m.tile(h)), true })
	return total
}

// check keeps the promises: everything can be reached without beating more than each
// region's own gap and gate, and the way north is as long as it should be.
func (m *Map) check(start Hex) bool {
	total := m.length(start)
	for _, p := range m.Places {
		if total[p.At.index()] >= far {
			return false
		}
		// A shortcut has to be worth taking.
		if n := shortcuts[p.Def]; n > 0 && m.north(p.At, n).Y < p.At.Y+2 {
			return false
		}
		if p.Kind == KindTower {
			if n := total[p.At.index()]; n < minRoad || n > maxRoad {
				return false
			}
		}
	}
	// Creatures hold their hex. With only the gaps and gates open, every other place must
	// still be reachable, so no group shuts away something it wasn't put to guard.
	reach, _ := walk(start, func(h Hex) (int, bool) {
		c := terrainCost(m.tile(h))
		p := m.at(h)
		return c, p == nil || p.Kind != KindGroup || slices.Contains([]string{Road}, m.tile(h)) && m.narrow(h)
	})
	for _, p := range m.Places {
		if reach[p.At.index()] >= far {
			return false
		}
	}
	return true
}

// narrow says a hex is the only opening of its row.
func (m *Map) narrow(h Hex) bool {
	n := 0
	for x := range Cols {
		if terrainCost(m.tile(Hex{x, h.Y})) >= 0 {
			n++
		}
	}
	return n == 1
}

// gearRarity is what chests and fights leave in each region: the usual one, and the better
// one that sometimes comes instead.
func drawGear(region int, rng *rand.Rand) string {
	rarity := RarityCommon
	switch roll := rng.IntN(100); {
	case region == 1 && roll < 50, region == 2 && roll < 75, region == 3 && roll < 55:
		rarity = RarityGood
	case region >= 2:
		rarity = RarityRare
	}
	return drawItem(rng, rarity, gear...)
}

func drawItem(rng *rand.Rand, rarity string, kinds ...string) string {
	list := pool(rarity, kinds...)
	return list[rng.IntN(len(list))]
}
