package multiverso

import (
	"fmt"
	"math/rand/v2"
	"os"
	"sort"
	"testing"
)

// TestBalanceReport plays many bot matches of the quick game and prints who wins. It only
// runs with BALANCE=1 (go test -run Balance -v), because it is a measurement, not a rule.
func TestBalanceReport(t *testing.T) {
	if os.Getenv("BALANCE") == "" {
		t.Skip("set BALANCE=1 to run the balance report")
	}
	const matches = 3000
	type tally struct{ games, wins int }
	cards := map[string]*tally{}
	collections := map[string]*tally{}
	firstWins, finished, turns := 0, 0, 0

	for m := 0; m < matches; m++ {
		e := Env{Rng: rand.New(rand.NewPCG(uint64(m)+1, 77)), Now: t0}
		s, err := Setup(ids(2), Options{}, t0)
		if err != nil {
			t.Fatal(err)
		}
		// every pairing of collections is played, in both seats
		all := []string{"gatos", "caes", "macacos"}
		col := []string{all[m%3], all[(m+1+(m/3)%2)%3]}
		for i, id := range ids(2) {
			if err := Apply(s, id, Action{Type: "deck", Collection: col[i]}, e); err != nil {
				t.Fatal(err)
			}
		}
		for steps := 0; s.Phase == PhasePick && steps < 100; steps++ {
			for _, id := range ids(2) {
				if a := BotAction(s, id, e); a != nil {
					if err := Apply(s, id, *a, e); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
		if s.Phase != PhasePlay {
			t.Fatalf("match %d did not start", m)
		}
		decks := make([][]string, 2)
		for i, p := range s.Players {
			decks[i] = append(append([]string{}, p.Hand...), p.Deck...)
		}
		first := s.Turn
		for steps := 0; s.Phase != PhaseOver && steps < 4000; steps++ {
			for _, id := range ids(2) {
				if a := BotAction(s, id, e); a != nil {
					if err := Apply(s, id, *a, e); err != nil {
						t.Fatal(err)
					}
					break
				}
			}
		}
		if s.Phase != PhaseOver || s.Winner == "" {
			continue
		}
		finished++
		turns += s.Round
		winner := s.index(s.Winner)
		if winner == first {
			firstWins++
		}
		for i := range s.Players {
			c := s.Players[i].Collection
			if collections[c] == nil {
				collections[c] = &tally{}
			}
			collections[c].games++
			if i == winner {
				collections[c].wins++
			}
			seen := map[string]bool{}
			for _, id := range decks[i] {
				if seen[id] {
					continue
				}
				seen[id] = true
				if cards[id] == nil {
					cards[id] = &tally{}
				}
				cards[id].games++
				if i == winner {
					cards[id].wins++
				}
			}
		}
	}
	fmt.Printf("matches %d finished %d, average %.1f rounds, the player who moves first wins %.0f%%\n", matches, finished, float64(turns)/float64(finished), 100*float64(firstWins)/float64(finished))
	for c, v := range collections {
		fmt.Printf("collection %-6s %.0f%% (%d games)\n", c, 100*float64(v.wins)/float64(v.games), v.games)
	}
	type row struct {
		id   string
		rate float64
		n    int
	}
	var rows []row
	for id, v := range cards {
		rows = append(rows, row{id, float64(v.wins) / float64(v.games), v.games})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].rate > rows[j].rate })
	for _, r := range rows {
		fmt.Printf("  %-18s %.0f%% in %d decks\n", r.id, 100*r.rate, r.n)
	}
}
