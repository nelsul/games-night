package pipas

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// brute finds the best layout by trying every set every tile could be in: slow, and
// obviously right.
func brute(must, may []Tile, a aim) (int, bool) {
	optional := map[int]bool{}
	for _, t := range may {
		optional[t.ID] = true
	}
	var best func(tiles []Tile) (int, bool)
	best = func(tiles []Tile) (int, bool) {
		if len(tiles) == 0 {
			return 0, true
		}
		first, rest := tiles[0], tiles[1:]
		top, found := 0, false
		if optional[first.ID] { // left in the hand
			top, found = best(rest)
		}
		for mask := 1; mask < 1<<len(rest); mask++ {
			set, others := []Tile{first}, []Tile{}
			for i, t := range rest {
				if mask>>i&1 == 1 {
					set = append(set, t)
				} else {
					others = append(others, t)
				}
			}
			l, ok := Arrange(set)
			if !ok {
				continue
			}
			score, ok := best(others)
			if !ok {
				continue
			}
			if a.faceUp {
				score += l.Points() * a.perNumber
			} else {
				for _, t := range set {
					if optional[t.ID] && t.Suit == Wind {
						score += a.perWind
					} else if optional[t.ID] {
						score += a.perTile + t.N*a.perNumber
					}
				}
			}
			if !found || score > top {
				top, found = score, true
			}
		}
		return top, found
	}
	return best(append(slices.Clone(must), may...))
}

func TestSolverFindsTheBest(t *testing.T) {
	for i, a := range []aim{aimTiles, aimEmpty, aimPoints} {
		t.Run(fmt.Sprint(i), func(t *testing.T) {
			t.Parallel()
			rng := rand.New(rand.NewPCG(11, uint64(i)))
			solved := 0
			for range 250 {
				// Few numbers and colors, so there are many ways to tangle them.
				var tiles []Tile
				for len(tiles) < 9 {
					tl := Tile{ID: len(tiles) + 1, Suit: Suits[rng.IntN(3)], N: 1 + rng.IntN(5)}
					if winds := count3(tiles); rng.IntN(7) == 0 && winds < 2 {
						tl.Suit, tl.N = Wind, 0
					}
					tiles = append(tiles, tl)
				}
				// Sometimes part of it is a set of the sky that has to be used.
				var must []Tile
				if _, ok := Arrange(tiles[:3]); ok {
					must, tiles = tiles[:3], tiles[3:]
				}
				want, ok := brute(must, tiles, a)
				got, found := solve(must, tiles, a)
				if found != ok || ok && got.score != want {
					t.Fatalf("must %v may %v: %d %v, want %d %v", must, tiles, got.score, found, want, ok)
				}
				checkLayout(t, got, must, tiles)
				if len(got.used) > 0 {
					solved++
				}
			}
			if solved < 60 {
				t.Fatalf("only %d hands had something to play: the test tests nothing", solved)
			}
		})
	}
}

func count3(tiles []Tile) int {
	n := 0
	for _, t := range tiles {
		if t.Suit == Wind {
			n++
		}
	}
	return n
}

// checkLayout: valid sets, with every tile of must, only tiles of may, none twice.
func checkLayout(t *testing.T, l layout, must, may []Tile) {
	t.Helper()
	seen := map[int]bool{}
	for _, set := range l.sets {
		if _, ok := Arrange(set); !ok {
			t.Fatalf("not a set: %v", set)
		}
		for _, tile := range set {
			if seen[tile.ID] || !slices.Contains(must, tile) && !slices.Contains(may, tile) {
				t.Fatalf("%v is twice in the sky or came out of nowhere", tile)
			}
			seen[tile.ID] = true
		}
	}
	for _, tile := range must {
		if !seen[tile.ID] {
			t.Fatalf("%v went missing", tile)
		}
	}
	if len(l.used)+len(must) != len(seen) {
		t.Fatalf("says it used %d tiles and %d are there", len(l.used)+len(must), len(seen))
	}
}

// Whole hands with every wind of the biggest game still come out valid and fast.
func TestSolverWithBigHands(t *testing.T) {
	rng := rand.New(rand.NewPCG(5, 5))
	for range 60 {
		tiles := deck(7)
		rng.Shuffle(len(tiles), func(i, j int) { tiles[i], tiles[j] = tiles[j], tiles[i] })
		hand := tiles[:20]
		if sol, ok := solve(nil, hand, aimTiles); ok {
			checkLayout(t, sol, nil, hand)
		}
	}
}
