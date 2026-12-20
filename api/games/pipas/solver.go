package pipas

import "slices"

// The solver finds how to lay tiles out in valid sets. Bots play with it, and the tips
// use it to tell whether there is something to play.
//
// It goes through the numbers from 1 to MaxN keeping, for each color, how many runs are
// open and how long they are: 1, 2, or 3 and more (a run may only stop at 3). At each
// number it decides which runs go on, which start, and how many tiles go to flocks. What
// was decided before only matters through those lengths and the winds already used, so
// each situation is worked out once.

// aim is what the solver tries to get the most of.
type aim struct {
	perTile   int // for each kite of the hand used
	perNumber int // times the number on it
	perWind   int // for each wind of the hand used (negative: rather keep it)
	faceUp    bool
}

var (
	// As many kites as possible out of the hand, the high ones first; a wind is worth
	// spending only if it takes two kites with it.
	aimTiles = aim{perTile: 100, perNumber: 1, perWind: -120}
	// Everything out, winds too: when the hand is almost empty.
	aimEmpty = aim{perTile: 100, perNumber: 1, perWind: 90}
	// The most points, for the takeoff. A wind counts as the kite it stands in for.
	aimPoints = aim{perNumber: 1, faceUp: true}
)

// runs is how many runs of a color are open, by length.
type runs struct{ one, two, long uint8 }

// node is one situation: about to place the tiles numbered n.
type node struct {
	n     uint8
	winds uint8 // used so far
	open  [4]runs
}

// step is what one color does at one number.
type step struct {
	on    uint8 // long runs that go on (shorter ones always must)
	start uint8 // runs that begin
	flock uint8 // tiles for flocks
	kites uint8 // real kites among them all; the rest are winds
}

type verdict struct {
	ok    bool
	score int
	steps [4]step
}

type solver struct {
	must, may [4][MaxN + 1][]Tile // by color and number
	mustWinds []Tile
	mayWinds  []Tile
	kites     [MaxN + 3]int     // how many colors have a kite with each number
	near      [4][MaxN + 1]bool // whether a run of the color could start at the number
	aim       aim
	memo      map[node]verdict
	budget    int // combinations left to look at; a tangled sky stops being worth it
}

// layout is a solution: the sets, and which optional tiles they used.
type layout struct {
	sets  [][]Tile
	used  []Tile
	score int
}

// solveBudget is plenty for a hand and a few sets, and keeps each try to a few
// milliseconds.
const solveBudget = 40000

// solve lays out every tile of must and whichever of may serve the aim best. It reports
// false when must can't be laid out (or it took too long to tell).
func solve(must, may []Tile, a aim) (layout, bool) {
	sv := solver{aim: a, memo: map[node]verdict{}, budget: solveBudget}
	put := func(tiles []Tile, kites *[4][MaxN + 1][]Tile, winds *[]Tile) {
		for _, t := range tiles {
			if t.Suit == Wind {
				*winds = append(*winds, t)
			} else {
				c := slices.Index(Suits, t.Suit)
				kites[c][t.N] = append(kites[c][t.N], t)
			}
		}
	}
	put(must, &sv.must, &sv.mustWinds)
	put(may, &sv.may, &sv.mayWinds)
	for n := MaxN; n >= 1; n-- {
		for c := range Suits {
			if len(sv.must[c][n])+len(sv.may[c][n]) > 0 {
				sv.kites[n]++
				for m := max(1, n-MinSet+1); m <= n; m++ {
					sv.near[c][m] = true
				}
			}
		}
	}
	v := sv.best(node{n: 1})
	if !v.ok || sv.budget <= 0 {
		return layout{}, false
	}
	return sv.lay()
}

func (sv *solver) winds() int { return len(sv.mustWinds) + len(sv.mayWinds) }

// best is the highest score from a situation to the end.
func (sv *solver) best(nd node) verdict {
	if nd.n > MaxN {
		for _, r := range nd.open {
			if r.one+r.two > 0 {
				return verdict{} // a run of fewer than three
			}
		}
		if int(nd.winds) < len(sv.mustWinds) {
			return verdict{}
		}
		spent := int(nd.winds) - len(sv.mustWinds)
		return verdict{ok: true, score: spent * sv.aim.perWind}
	}
	if v, ok := sv.memo[nd]; ok {
		return v
	}
	if sv.budget <= 0 {
		return verdict{}
	}
	var top verdict
	sv.color(nd, 0, node{n: nd.n + 1, winds: nd.winds}, [4]step{}, 0, &top)
	sv.memo[nd] = top
	return top
}

// color tries everything color c can do at number nd.n, then the next colors, and keeps
// the best in top. next is the situation being built for the following number.
func (sv *solver) color(nd node, c int, next node, steps [4]step, score int, top *verdict) {
	if c == len(Suits) {
		if sv.budget--; sv.budget <= 0 || !flocks(steps) {
			return
		}
		if v := sv.best(next); v.ok && (!top.ok || score+v.score > top.score) {
			*top = verdict{ok: true, score: score + v.score, steps: steps}
		}
		return
	}
	n := int(nd.n)
	must, have := len(sv.must[c][n]), len(sv.must[c][n])+len(sv.may[c][n])
	winds := sv.winds() - int(next.winds)
	open := nd.open[c]
	forced := int(open.one + open.two)
	most := have + winds
	if forced > most {
		return
	}
	for on := 0; on <= int(open.long) && forced+on <= most; on++ {
		for start := 0; forced+on+start <= most; start++ {
			if start > 0 && (n > MaxN-MinSet+1 || !sv.near[c][n]) {
				break // no room left for a run of three, or only winds to make it of
			}
			for flock := 0; forced+on+start+flock <= most; flock++ {
				if flock > 0 && sv.kites[n] == 0 {
					break // winds alone
				}
				total := forced + on + start + flock
				// Real kites first; a wind in place of one that is there only helps when
				// the winds of the sky have nowhere else to go.
				for kites := min(total, have); kites >= must && total-kites <= winds; kites-- {
					st := step{uint8(on), uint8(start), uint8(flock), uint8(kites)}
					nx, sc := next, score
					nx.winds += uint8(total - kites)
					nx.open[c] = runs{one: uint8(start), two: open.one, long: open.two + uint8(on)}
					if sv.aim.faceUp {
						sc += total * n * sv.aim.perNumber
					} else {
						sc += (kites - must) * (sv.aim.perTile + n*sv.aim.perNumber)
					}
					ss := steps
					ss[c] = st
					sv.color(nd, c+1, nx, ss, sc, top)
				}
			}
		}
	}
}

// flocks reports whether the tiles set aside at one number split into flocks of three or
// four different colors.
func flocks(steps [4]step) bool {
	sum, most := 0, 0
	for _, s := range steps {
		sum += int(s.flock)
		most = max(most, int(s.flock))
	}
	return sum == 0 || flockCount(sum, most) > 0
}

// flockCount is how many flocks sum tiles make when no color has more than most of them,
// or 0 when they don't.
func flockCount(sum, most int) int {
	if k := max(most, (sum+3)/4); k*MinSet <= sum {
		return k
	}
	return 0
}

// lay follows the best steps and hands out the tiles.
func (sv *solver) lay() (layout, bool) {
	out := layout{score: sv.memo[node{n: 1}].score}
	winds := append(slices.Clone(sv.mustWinds), sv.mayWinds...)
	var open [4]struct{ one, two, long [][]Tile }
	nd := node{n: 1}
	used := map[int]bool{}
	for n := 1; n <= MaxN; n++ {
		v := sv.memo[nd]
		next := node{n: nd.n + 1, winds: nd.winds}
		var flockTiles [4][]Tile
		for c, st := range v.steps {
			r := nd.open[c]
			total := int(r.one + r.two + st.on + st.start + st.flock)
			tiles := slices.Clone(sv.must[c][n])
			tiles = append(tiles, sv.may[c][n]...)[:st.kites]
			for len(tiles) < total {
				tiles, winds = append(tiles, winds[0]), winds[1:]
				next.winds++
			}
			for _, t := range tiles {
				used[t.ID] = true
			}
			take := func() Tile {
				t := tiles[0]
				tiles = tiles[1:]
				return t
			}
			o := &open[c]
			var one, two, long [][]Tile
			for i, run := range o.long {
				if i < int(st.on) {
					long = append(long, append(run, take()))
				} else {
					out.sets = append(out.sets, run)
				}
			}
			for _, run := range o.two {
				long = append(long, append(run, take()))
			}
			for _, run := range o.one {
				two = append(two, append(run, take()))
			}
			for range st.start {
				one = append(one, []Tile{take()})
			}
			o.one, o.two, o.long = one, two, long
			flockTiles[c] = tiles
			next.open[c] = runs{one: st.start, two: r.one, long: r.two + st.on}
		}
		out.sets = append(out.sets, dealFlocks(flockTiles)...)
		nd = next
	}
	for _, o := range open {
		out.sets = append(out.sets, o.long...)
	}
	// Winds alone lift nothing, and the solver doesn't know: the rules have the last word.
	for _, set := range out.sets {
		if _, ok := Arrange(set); !ok {
			return layout{}, false
		}
	}
	for c := range sv.may {
		for n := range sv.may[c] {
			for _, t := range sv.may[c][n] {
				if used[t.ID] {
					out.used = append(out.used, t)
				}
			}
		}
	}
	for _, t := range sv.mayWinds {
		if used[t.ID] {
			out.used = append(out.used, t)
		}
	}
	return out, true
}

// dealFlocks splits one number's tiles into flocks, each color at most once in each:
// every tile goes to the smallest flock so far, starting with the color that has most.
func dealFlocks(byColor [4][]Tile) [][]Tile {
	sum, most := 0, 0
	for _, ts := range byColor {
		sum += len(ts)
		most = max(most, len(ts))
	}
	if sum == 0 {
		return nil
	}
	out := make([][]Tile, flockCount(sum, most))
	colors := byColor[:]
	slices.SortStableFunc(colors, func(a, b []Tile) int { return len(b) - len(a) })
	for _, ts := range colors {
		order := make([]int, len(out))
		for i := range order {
			order[i] = i
		}
		slices.SortStableFunc(order, func(a, b int) int { return len(out[a]) - len(out[b]) })
		for i, t := range ts {
			out[order[i]] = append(out[order[i]], t)
		}
	}
	return out
}
