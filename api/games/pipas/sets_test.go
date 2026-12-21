package pipas

import (
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var suitOf = map[byte]Suit{'c': Coral, 'b': Blue, 'g': Gold, 'v': Violet}

// kites builds tiles by name, with ids from the first given: c5 is the coral 5, * a wind.
func kites(first int, names string) []Tile {
	var out []Tile
	for i, name := range strings.Fields(names) {
		t := Tile{ID: first + i, Suit: Wind}
		if name != "*" {
			t.Suit = suitOf[name[0]]
			t.N, _ = strconv.Atoi(name[1:])
		}
		out = append(out, t)
	}
	return out
}

func name(s Suit, n int) string {
	if s == Wind {
		return "*"
	}
	return string(s[0]) + strconv.Itoa(n)
}

func TestArrange(t *testing.T) {
	for _, c := range []struct {
		tiles string
		kind  string // "": not a set
		faces string
		// points is what it adds up to
		points int
	}{
		// Runs come in any order and read from low to high.
		{"c5 c3 c4", Run, "c3 c4 c5", 12},
		{"b12 b10 b11 b9", Run, "b9 b10 b11 b12", 42},
		{"g1 g2 g3 g4 g5 g6 g7 g8 g9 g10 g11 g12", Run, "g1 g2 g3 g4 g5 g6 g7 g8 g9 g10 g11 g12", 78},
		// Flocks read in the colors' order.
		{"v7 c7 g7", Flock, "c7 g7 v7", 21},
		{"v7 c7 g7 b7", Flock, "c7 b7 g7 v7", 28},
		// A wind fills the gap, else goes up, else down.
		{"c3 * c5", Run, "c3 c4 c5", 12},
		{"* c3 c4", Run, "c3 c4 c5", 12},
		{"c11 * c12", Run, "c10 c11 c12", 33},
		{"c10 * c12 *", Run, "c9 c10 c11 c12", 42},
		{"c7 * b7", Flock, "c7 b7 g7", 21},
		// One kite and two winds make either: the one worth more.
		{"g5 * *", Run, "g5 g6 g7", 18},
		{"g11 * *", Run, "g10 g11 g12", 33},
		{"g12 * *", Flock, "c12 b12 g12", 36},
		{"v4 * * *", Run, "v4 v5 v6 v7", 22},

		{"c3 c4", "", "", 0},         // too few
		{"", "", "", 0},              //
		{"c3 c4 c6", "", "", 0},      // a gap
		{"c3 c4 b5", "", "", 0},      // two colors
		{"c3 c3 c4", "", "", 0},      // the same kite twice
		{"c12 c1 c2", "", "", 0},     // 12 doesn't go round to 1
		{"c7 c7 b7", "", "", 0},      // a color twice
		{"c7 b7 g8", "", "", 0},      // two numbers
		{"c7 b7 g7 v7 *", "", "", 0}, // four colors are all there are
		{"* * *", "", "", 0},         // nothing to lift
		{"c3 * c7", "", "", 0},       // one wind, three gaps
		{"c3 c4 b4 *", "", "", 0},    // neither
		{"c1 c2 c3 c4 c5 c6 c7 c8 c9 c10 c11 c12 *", "", "", 0},
	} {
		l, ok := Arrange(kites(1, c.tiles))
		if ok != (c.kind != "") {
			t.Errorf("%q: ok is %v", c.tiles, ok)
			continue
		}
		if !ok {
			continue
		}
		var faces []string
		for i, f := range l.Faces {
			faces = append(faces, name(f.Suit, f.N))
			if tile := l.Tiles[i]; tile.Suit != Wind && (tile.Suit != f.Suit || tile.N != f.N) {
				t.Errorf("%q: %+v counts as %+v", c.tiles, tile, f)
			}
		}
		if got := strings.Join(faces, " "); l.Kind != c.kind || got != c.faces || l.Points() != c.points {
			t.Errorf("%q: %s %q %d, want %s %q %d", c.tiles, l.Kind, got, l.Points(), c.kind, c.faces, c.points)
		}
	}
}

// The order the tiles come in never matters, and none is lost on the way.
func TestArrangeIgnoresTheOrder(t *testing.T) {
	rng := rand.New(rand.NewPCG(3, 4))
	for _, names := range []string{"c3 * c5 c6", "v7 c7 * b7", "g11 * g12", "b2 * *", "c1 c2 c3 c4 c5 * c7"} {
		tiles := kites(1, names)
		want, ok := Arrange(tiles)
		if !ok {
			t.Fatal(names)
		}
		for range 30 {
			rng.Shuffle(len(tiles), func(i, j int) { tiles[i], tiles[j] = tiles[j], tiles[i] })
			got, ok := Arrange(tiles)
			if !ok || !slices.Equal(got.Faces, want.Faces) {
				t.Fatalf("%s: %v then %v", names, want.Faces, got.Faces)
			}
			ids := map[int]bool{}
			for _, tile := range got.Tiles {
				ids[tile.ID] = true
			}
			if len(ids) != len(tiles) {
				t.Fatalf("%s: %d tiles came out of %d", names, len(ids), len(tiles))
			}
		}
	}
}
