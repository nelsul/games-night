package pipas

import "slices"

// Suit is a kite's color. Each color is also a shape of kite on the screens, so nothing
// depends on telling colors apart.
type Suit string

const (
	Coral  Suit = "coral"
	Blue   Suit = "blue"
	Gold   Suit = "gold"
	Violet Suit = "violet"
	Wind   Suit = "wind" // the wild one: it counts as whatever its set needs
)

// Suits is every color, in the order a flock lays them out.
var Suits = []Suit{Coral, Blue, Gold, Violet}

const (
	MaxN   = 12 // kites are numbered 1 to 12, so the longest run fits a phone's width
	MinSet = 3  // the fewest kites that hold each other up in the sky
)

// Tile is one kite. A wind has no number of its own (0).
type Tile struct {
	ID   int  `json:"id"`
	Suit Suit `json:"s"`
	N    int  `json:"n"`
}

// Face is what a tile counts as in a set: its own color and number or, for a wind, the
// kite it stands in for.
type Face struct {
	Suit Suit `json:"s"`
	N    int  `json:"n"`
}

// The two kinds of set.
const (
	Run   = "run"   // rabiola: one color, numbers in a row
	Flock = "flock" // revoada: one number, all of different colors
)

// Line is a valid set in reading order, with what each tile counts as.
type Line struct {
	Kind  string
	Tiles []Tile
	Faces []Face
}

// Points is what the set adds up to, winds included.
func (l Line) Points() int {
	sum := 0
	for _, f := range l.Faces {
		sum += f.N
	}
	return sum
}

// Arrange lays tiles out as a set, or reports false when they don't make one. The order
// they come in doesn't matter: the wind always blows where it is needed, so a wind is
// never tied to the kite it stood in for before. Where it could go at either end of a
// run it goes to the high one, which is also the one worth more.
func Arrange(tiles []Tile) (Line, bool) {
	if len(tiles) < MinSet {
		return Line{}, false
	}
	run, isRun := arrangeRun(tiles)
	flock, isFlock := arrangeFlock(tiles)
	// One kite and two winds make both: the one worth more counts.
	if isRun && (!isFlock || run.Points() >= flock.Points()) {
		return run, true
	}
	return flock, isFlock
}

// split takes the winds apart from the kites.
func split(tiles []Tile) (kites, winds []Tile) {
	for _, t := range tiles {
		if t.Suit == Wind {
			winds = append(winds, t)
		} else {
			kites = append(kites, t)
		}
	}
	return kites, winds
}

func arrangeRun(tiles []Tile) (Line, bool) {
	kites, winds := split(tiles)
	// Winds alone lift nothing, and a run can't be longer than the numbers there are.
	if len(kites) == 0 || len(tiles) > MaxN {
		return Line{}, false
	}
	slices.SortFunc(kites, func(a, b Tile) int { return a.N - b.N })
	suit, lo, hi := kites[0].Suit, kites[0].N, kites[len(kites)-1].N
	for i, k := range kites {
		if k.Suit != suit || i > 0 && k.N == kites[i-1].N {
			return Line{}, false
		}
	}
	spare := len(winds) - (hi - lo + 1 - len(kites))
	if spare < 0 {
		return Line{}, false
	}
	// The winds no gap needs make the run longer: up first, then down.
	up := min(spare, MaxN-hi)
	hi += up
	lo -= spare - up
	l := Line{Kind: Run}
	for n := lo; n <= hi; n++ {
		l.Faces = append(l.Faces, Face{suit, n})
		if len(kites) > 0 && kites[0].N == n {
			l.Tiles, kites = append(l.Tiles, kites[0]), kites[1:]
		} else {
			l.Tiles, winds = append(l.Tiles, winds[0]), winds[1:]
		}
	}
	return l, true
}

func arrangeFlock(tiles []Tile) (Line, bool) {
	kites, winds := split(tiles)
	if len(kites) == 0 || len(tiles) > len(Suits) {
		return Line{}, false
	}
	n := kites[0].N
	bySuit := map[Suit]Tile{}
	for _, k := range kites {
		if _, twice := bySuit[k.Suit]; twice || k.N != n {
			return Line{}, false
		}
		bySuit[k.Suit] = k
	}
	l := Line{Kind: Flock}
	for _, s := range Suits {
		if k, ok := bySuit[s]; ok {
			l.Tiles = append(l.Tiles, k)
		} else if len(winds) > 0 {
			l.Tiles, winds = append(l.Tiles, winds[0]), winds[1:]
		} else {
			continue
		}
		l.Faces = append(l.Faces, Face{s, n})
	}
	return l, true
}
