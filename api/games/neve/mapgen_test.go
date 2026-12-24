package neve

import (
	"math/rand/v2"
	"slices"
	"testing"
)

func seeded(n uint64) *rand.Rand { return rand.New(rand.NewPCG(n, 77)) }

func TestHexes(t *testing.T) {
	for i := range Cols * Rows {
		h := hexAt(i)
		if h.index() != i {
			t.Fatalf("hex %d comes back as %d", i, h.index())
		}
		for _, n := range h.around() {
			if !n.ok() || dist(h, n) != 1 || !slices.Contains(n.around(), h) {
				t.Fatalf("%v and %v aren't neighbors both ways", h, n)
			}
		}
	}
	total, prev := walk(Hex{0, 0}, func(Hex) (int, bool) { return 1, true })
	for i, n := range total {
		if h := hexAt(i); n != dist(Hex{0, 0}, h) || len(route(h, prev)) != n {
			t.Fatalf("walking to %v takes %d, dist says %d", h, n, dist(Hex{0, 0}, h))
		}
	}
}

// Two thousand maps: everything can be reached, the road is as long as planned, and every
// region has what it should.
func TestMaps(t *testing.T) {
	for seed := range uint64(2000) {
		m := generate(seeded(seed))
		start := m.village(0).At
		steps := m.length(start)
		count := map[string]int{}
		byRegion := [regions]map[string]int{{}, {}, {}, {}}
		taken := map[Hex]bool{}
		for i := range m.Places {
			p := &m.Places[i]
			if taken[p.At] {
				t.Fatalf("seed %d: two places on %v", seed, p.At)
			}
			taken[p.At] = true
			if steps[p.At.index()] >= far {
				t.Fatalf("seed %d: no way to %s %s", seed, p.Kind, p.Def)
			}
			count[p.Kind]++
			byRegion[p.At.region()][p.Kind]++
		}
		tower := steps[m.Places[slices.IndexFunc(m.Places, func(p Place) bool { return p.Kind == KindTower })].At.index()]
		if tower < 36 || tower > 44 {
			t.Fatalf("seed %d: the road is %d steps long", seed, tower)
		}
		for r, c := range byRegion {
			if c[KindTown] != 1 || c[KindMark] != 2 || c[KindSite] != 1 || c[KindFire] != 1 || c[KindEvent] != 3+r/3 || c[KindTrace] > traces || c[KindGroup] != []int{2, 2, 2, 1}[r] || c[KindChest] < 1 || c[KindChest] > 2 {
				t.Fatalf("seed %d, region %d has %v", seed, r, c)
			}
		}
		if count[KindGate] != 3 || count[KindTower] != 1 {
			t.Fatalf("seed %d: %v", seed, count)
		}
		// In every region at least one group stands where nobody can go around it.
		for r := range regions {
			held := false
			for i := range m.Places {
				g := &m.Places[i]
				if g.Kind != KindGroup || g.At.region() != r {
					continue
				}
				total, _ := walk(start, func(h Hex) (int, bool) { return terrainCost(m.tile(h)), h != g.At })
				for j := range m.Places {
					if q := &m.Places[j]; (q.Kind == KindGate || q.Kind == KindTower) && q.At.region() == r && total[q.At.index()] >= far {
						held = true
					}
				}
			}
			if !held {
				t.Fatalf("seed %d: nothing holds the road in region %d", seed, r)
			}
		}
	}
}

// Most of the work of leaving is drawing the map: it can't keep anybody waiting.
func BenchmarkGenerate(b *testing.B) {
	for i := range b.N {
		generate(seeded(uint64(i)))
	}
}
