package pipas

import (
	"math/rand/v2"
	"slices"
	"time"
)

// Bots play fair: they look at the sky, the varal and their own hand, never at the
// basket or at other people's kites.

// BotAction is what a bot does now, or nil when it has nothing to do.
func BotAction(s *State, bot string, now time.Time, rng *rand.Rand) *Action {
	if s.Phase != PhaseTurn || s.Current() != bot {
		return nil
	}
	if a := findPlay(s, bot, sight(rng)); a != nil {
		return a
	}
	if s.CanPass() {
		return &Action{Type: "pass"}
	}
	return &Action{Type: "draw", Tile: pickTile(s, bot)}
}

// look is how hard a bot thinks in a turn.
type look struct {
	depth int // how many sets of the sky it takes apart at a time, 2 at most
	steps int // how many moves it finds before it is happy with its play
}

// sight is how well a bot sees the sky this time. One that always saw everything would
// be no fun to play with: a table of seven was over in three rounds. Like people, they
// mostly find one move in a turn, and only now and then those that take two sets apart.
func sight(rng *rand.Rand) look {
	switch r := rng.IntN(100); {
	case r < 60:
		return look{depth: 1, steps: 1}
	case r < 85:
		return look{depth: 1, steps: 2}
	}
	return look{depth: 2, steps: 3}
}

// table is a play being put together: the sky as it would look and what is still in hand.
type table struct {
	sets [][]Tile
	hand []Tile
}

// findPlay looks for a good play; nil when there is none.
func findPlay(s *State, p string, l look) *Action {
	t := table{hand: slices.Clone(s.Hands[p])}
	for _, set := range s.Sky {
		t.sets = append(t.sets, slices.Clone(set.Tiles))
	}
	if !s.Flying[p] {
		sol, ok := solve(nil, t.hand, aimPoints)
		if !ok || len(sol.used) == 0 || sol.score < s.Options.Takeoff {
			return nil
		}
		t.sets = append(t.sets, sol.sets...)
		t.hand = without(t.hand, sol.used)
		return t.action(s)
	}
	had := len(t.hand)
	// One improvement at a time, the simplest first.
	for n := 0; n < l.steps && len(t.hand) > 0 && t.improve(l.depth); n++ {
	}
	if len(t.hand) == had {
		return nil
	}
	return t.action(s)
}

// improve plays more of the hand with as few sets taken apart as it can, and reports
// whether it found a way.
func (t *table) improve(depth int) bool {
	a := aimTiles
	if len(t.hand) <= 5 {
		a = aimEmpty
	}
	try := func(sets ...int) bool {
		var must []Tile
		for _, i := range sets {
			must = append(must, t.sets[i]...)
		}
		sol, ok := solve(must, t.hand, a)
		if !ok || len(sol.used) == 0 || sol.score <= 0 {
			return false
		}
		var keep [][]Tile
		for i, set := range t.sets {
			if !slices.Contains(sets, i) {
				keep = append(keep, set)
			}
		}
		t.sets = append(keep, sol.sets...)
		t.hand = without(t.hand, sol.used)
		return true
	}
	if try() {
		return true
	}
	// Only sets with something to do with the hand are worth taking apart.
	var near []int
	for i, set := range t.sets {
		if related(set, t.hand) {
			near = append(near, i)
		}
	}
	for _, i := range near {
		if try(i) {
			return true
		}
	}
	if depth < 2 {
		return false
	}
	for x, i := range near {
		for _, j := range near[x+1:] {
			if related(t.sets[i], t.sets[j]) && try(i, j) {
				return true
			}
		}
	}
	return false
}

// related reports whether some tile of each could share a set: the same number, or the
// same color at most two apart. A wind goes with anything.
func related(a, b []Tile) bool {
	for _, x := range a {
		for _, y := range b {
			if x.Suit == Wind || y.Suit == Wind || x.N == y.N {
				return true
			}
			if x.Suit == y.Suit && x.N-y.N <= 2 && y.N-x.N <= 2 {
				return true
			}
		}
	}
	return false
}

func without(hand, used []Tile) []Tile {
	return slices.DeleteFunc(slices.Clone(hand), func(t Tile) bool {
		return slices.ContainsFunc(used, func(u Tile) bool { return u.ID == t.ID })
	})
}

// action turns the table into a play. Runs that meet end to end are tied together when
// that makes them long enough to fly, since each flight takes one more kite along.
func (t *table) action(s *State) *Action {
	flights := 0
	if s.Options.Flight {
		// On the takeoff only the bot's own sets may change.
		first := 0
		if !s.Flying[s.Current()] {
			first = len(s.Sky)
		}
		t.tie(first)
		for _, set := range t.sets {
			if l, ok := Arrange(set); ok && l.Kind == Run && len(set) >= FlightLen {
				flights++
			}
		}
	}
	a := &Action{Type: "play"}
	for _, set := range t.sets {
		ids := make([]int, len(set))
		for i, tile := range set {
			ids[i] = tile.ID
		}
		a.Sets = append(a.Sets, ids)
	}
	// The kites that fit the hand worst ride along, the high ones first.
	for range min(flights, len(t.hand)) {
		worst := slices.MinFunc(t.hand, func(x, y Tile) int {
			if kx, ky := kin(x, t.hand), kin(y, t.hand); kx != ky {
				return kx - ky
			}
			return y.N - x.N
		})
		a.Rides = append(a.Rides, worst.ID)
		t.hand = without(t.hand, []Tile{worst})
	}
	return a
}

// tie joins runs of a color, from the set at first on, when together they fly.
func (t *table) tie(first int) {
	for i := first; i < len(t.sets); i++ {
		for j := first; j < len(t.sets); j++ {
			if i == j || len(t.sets[i])+len(t.sets[j]) < FlightLen {
				continue
			}
			both := append(slices.Clone(t.sets[i]), t.sets[j]...)
			if l, ok := Arrange(both); ok && l.Kind == Run {
				t.sets[i] = both
				t.sets = slices.Delete(t.sets, j, j+1)
				t.tie(first)
				return
			}
		}
	}
}

// kin is how many tiles of the hand could end up in a set with t.
func kin(t Tile, hand []Tile) int {
	if t.Suit == Wind {
		return 100
	}
	n := 0
	for _, h := range hand {
		switch {
		case h.ID == t.ID || h.Suit == t.Suit && h.N == t.N:
		case h.Suit == Wind, h.N == t.N:
			n++
		case h.Suit == t.Suit && h.N-t.N <= 2 && t.N-h.N <= 2:
			n++
		}
	}
	return n
}

// pickTile chooses between the varal's tiles and the basket (0): a wind always, then
// whatever could be played next, then a tile that goes with two or more in hand.
func pickTile(s *State, p string) int {
	best, worth := 0, 0
	for _, t := range s.Varal {
		w := kin(t, s.Hands[p]) * 10
		if t.Suit != Wind {
			if sol, ok := solve(nil, append(slices.Clone(s.Hands[p]), t), aimTiles); ok &&
				slices.ContainsFunc(sol.used, func(u Tile) bool { return u.ID == t.ID }) {
				w += 50
			}
			if w < 20 {
				continue // the basket may do better
			}
		}
		if w > worth {
			best, worth = t.ID, w
		}
	}
	if best == 0 && len(s.Basket) == 0 && len(s.Varal) > 0 {
		return s.Varal[0].ID
	}
	return best
}

// hasPlay reports whether p could play something without taking two sets apart. The
// tips tell beginners, so nobody stares at a hand with nothing to do.
func hasPlay(s *State, p string) bool { return findPlay(s, p, look{depth: 1, steps: 1}) != nil }
