package neve

// The map is a grid of pointy-top hexes, 7 columns by 32 rows. Row 0 is the south; odd
// rows sit half a hex to the right.
const (
	Cols    = 7
	Rows    = 32
	perRow  = Cols
	regions = 4
	regRows = Rows / regions
)

// Hex is a place on the grid.
type Hex struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func (h Hex) ok() bool    { return h.X >= 0 && h.X < Cols && h.Y >= 0 && h.Y < Rows }
func (h Hex) index() int  { return h.Y*perRow + h.X }
func (h Hex) region() int { return min(max(h.Y, 0)/regRows, regions-1) }
func hexAt(i int) Hex     { return Hex{X: i % perRow, Y: i / perRow} }

// around lists the hex's neighbors that are on the grid.
func (h Hex) around() []Hex {
	s := h.Y & 1 // how far right this row sits
	all := [6]Hex{
		{h.X - 1, h.Y}, {h.X + 1, h.Y},
		{h.X - 1 + s, h.Y + 1}, {h.X + s, h.Y + 1},
		{h.X - 1 + s, h.Y - 1}, {h.X + s, h.Y - 1},
	}
	out := make([]Hex, 0, 6)
	for _, n := range all {
		if n.ok() {
			out = append(out, n)
		}
	}
	return out
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// dist is how many hexes apart two hexes are, whatever the terrain.
func dist(a, b Hex) int {
	aq, bq := a.X-(a.Y-a.Y&1)/2, b.X-(b.Y-b.Y&1)/2
	dq, dr := aq-bq, a.Y-b.Y
	return (abs(dq) + abs(dr) + abs(dq+dr)) / 2
}

const far = 1 << 20

// walk finds the cheapest way from a hex to every other. cost says what entering a hex
// costs, and whether one may walk on from it (a hex may be an end and not a way through);
// a negative cost can't be entered.
func walk(from Hex, cost func(Hex) (steps int, through bool)) (total [Cols * Rows]int, prev [Cols * Rows]int) {
	for i := range total {
		total[i], prev[i] = far, -1
	}
	total[from.index()] = 0
	var done [Cols * Rows]bool
	for {
		best := -1
		for i := range total {
			if !done[i] && total[i] < far && (best < 0 || total[i] < total[best]) {
				best = i
			}
		}
		if best < 0 {
			return total, prev
		}
		done[best] = true
		at := hexAt(best)
		if at != from {
			if _, through := cost(at); !through {
				continue
			}
		}
		for _, n := range at.around() {
			c, _ := cost(n)
			if c < 0 {
				continue
			}
			if i := n.index(); total[best]+c < total[i] {
				total[i], prev[i] = total[best]+c, best
			}
		}
	}
}

// route is the way to a hex walk found, without the first one; nil when there is none.
func route(to Hex, prev [Cols * Rows]int) []Hex {
	var out []Hex
	for i := to.index(); prev[i] >= 0; i = prev[i] {
		out = append([]Hex{hexAt(i)}, out...)
	}
	return out
}
