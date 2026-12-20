package poco

import (
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"sort"
	"strconv"
	"testing"
	"time"
)

// A player that plays whole runs, so the numbers in content.go can be checked by
// playing thousands of them: see TestBalance, and TestSimReport for the full report.

// stopWorth is how good it is to stop now, in "life points": damage dealt, damage
// avoided and life healed, with a bonus for finishing the creature off.
func stopWorth(s *State, bust bool) float64 {
	damage, shield, heal := 0, 0, 0
	if !bust {
		damage, shield, heal = s.Tally()
	} else if s.has(gearMail) {
		_, shield, _ = s.Tally()
	}
	dealt := s.Dealt(damage)
	atk := s.attack(s.Next())
	if dealt >= s.Enemy.HP {
		return float64(s.Enemy.HP) + float64(atk)*1.3 + 6 + float64(min(heal, s.MaxHP-s.HP))
	}
	worth := float64(dealt) + float64(min(heal, s.MaxHP-s.HP))
	blocked := min(s.Block+shield, atk)
	// Life matters more the less of it is left.
	care := 1.1
	if s.HP-(atk-blocked) <= 0 {
		care = 6
	} else if s.HP < 15 {
		care = 1.6
	}
	worth += care * float64(blocked)
	if bust && s.has(gearHorns) {
		worth += 4
	}
	return worth
}

// best is the worth of the hand played well, looking depth rolls ahead.
func best(s *State, depth int) (float64, int) {
	worth, choice := stopWorth(s, false), 0
	if depth == 0 {
		return worth, 0
	}
	seen := map[string]bool{}
	for _, id := range slices.Clone(s.Hand) {
		def := s.def(id)
		if def.Kind == KindJunk || seen[def.ID] {
			continue
		}
		seen[def.ID] = true
		if w := rollWorth(s, id, def, depth); w > worth+1e-9 {
			worth, choice = w, id
		}
	}
	return worth, choice
}

func rollWorth(s *State, id int, def *DieDef, depth int) float64 {
	hand := s.Hand
	s.Hand = slices.DeleteFunc(slices.Clone(hand), func(d int) bool { return d == id })
	defer func() { s.Hand = hand }()
	land := func(f int) float64 {
		s.Table = append(s.Table, Placed{Die: id, Value: f})
		w, _ := best(s, depth-1)
		s.Table = s.Table[:len(s.Table)-1]
		return w
	}
	miss := func() float64 {
		if s.has(gearHood) && !s.Forgiven {
			s.Forgiven = true
			w, _ := best(s, depth-1)
			s.Forgiven = false
			return w
		}
		return stopWorth(s, true)
	}
	plain := 0.0
	for _, f := range def.Faces {
		if s.repeats(f) {
			plain += miss()
		} else {
			plain += land(f)
		}
	}
	plain /= 6
	if !s.has(gearLuck) || s.Rerolled {
		return plain
	}
	// With the clover, a repeat rolls once more.
	s.Rerolled = true
	again := 0.0
	for _, f := range def.Faces {
		if s.repeats(f) {
			again += miss()
		} else {
			again += land(f)
		}
	}
	again /= 6
	s.Rerolled = false
	total := 0.0
	for _, f := range def.Faces {
		if s.repeats(f) {
			total += again
		} else {
			total += land(f)
		}
	}
	return total / 6
}

var dieWorth = map[string]float64{
	"lanca": 9, "mangual": 7, "besta": 5.5, "maca": 6.5, "martelo": 5, "broquel": 5,
	"escudo-torre": 7, "paves": 4, "rodela": 5.5, "esquiva": 5.5, "ervas": 4.5,
}

// gearWorth ranks the armor, so the simulated player knows what to keep on.
var gearWorth = map[string]float64{
	gearLuck: 12, gearCrown: 10, gearScales: 10, gearLeagues: 9.5, gearGold: 9.5, gearPlate: 9,
	gearHelm: 9, gearRun: 8.5, gearTwins: 8.5, gearThief: 8.5, gearCloak: 8.5, gearHood: 8,
	gearHorns: 7.5, gearSpikes: 7.5, gearEdge: 7.5, gearMail: 7, gearClimb: 7,
}

// policy is how a simulated player decides. skill 0 rolls a fixed number of dice and
// takes the first reward; skill 1 looks one roll ahead; skill 2 looks two ahead. hero is
// who they pick, from 0.
type policy struct{ skill, hero int }

func (p policy) act(s *State, rng *rand.Rand) Action {
	switch s.Phase {
	case PhaseHero:
		return Action{Type: "pick", Choice: p.hero}
	case PhaseReward:
		if p.skill == 0 {
			if s.Offer[0].Type == OptToss {
				return Action{Type: "skip"}
			}
			return Action{Type: "pick", Choice: 0}
		}
		pick, top, toss, stash := 0, -1.0, 0, false
		for i, o := range s.Offer {
			w, keep := 0.0, false
			switch o.Type {
			case OptGear:
				// Worth what it adds over the piece already in its slot.
				w = gearWorth[o.Def]
				if old := s.Worn[gear[o.Def].Slot]; old != "" {
					if w -= gearWorth[old]; w < 0 {
						w, keep = 0, true
					}
					w += 1
				}
			case OptDie:
				w = dieWorth[o.Def]
			case OptHeal:
				w = float64(min(o.Amount, s.MaxHP-s.HP)) * 0.8
			case OptToss:
				// Thin the plain dice once the bag has better ones.
				if len(s.Bag) >= 9 {
					for _, d := range s.Bag {
						if d.Def == dieSword || d.Def == dieShield {
							w, toss = 5, d.ID
						}
					}
				}
			}
			if w > top {
				pick, top, stash = i, w, keep
			}
		}
		return Action{Type: "pick", Choice: pick, Die: toss, Stash: stash}
	}
	if p.skill == 0 {
		// Two dice, attack first, then stop.
		if len(s.Table) < 2 {
			for _, want := range []Kind{KindAttack, KindBoth, KindShield, KindHeal} {
				for _, id := range s.Hand {
					if s.def(id).Kind == want {
						return Action{Type: "roll", Die: id}
					}
				}
			}
		}
		return Action{Type: "stop"}
	}
	if _, id := best(s, p.skill); id != 0 {
		return Action{Type: "roll", Die: id}
	}
	return Action{Type: "stop"}
}

type runResult struct {
	won     bool
	floor   int
	hp      int
	turns   int
	busts   int
	score   int
	charms  []string
	bag     []string
	hpAfter [Floors + 1]int // life after each floor's fight (0: not reached)
	actions int
}

func playRun(t testing.TB, seed uint64, hard bool, p policy) runResult {
	// Neighboring seeds are spread out first, or the first rolls of run 1, 2, 3... look alike.
	rng := rand.New(rand.NewPCG(seed*0x9e3779b97f4a7c15, (seed+1)*0xbf58476d1ce4e5b9))
	s, err := Setup([]string{"p"}, Options{Hard: hard}, rng, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	r := runResult{}
	for s.Phase != PhaseOver {
		floor := s.Floor
		if err := Apply(s, "p", p.act(s, rng), rng); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		// Every die of the bag is in exactly one pile.
		if s.Phase == PhaseFight {
			piles := slices.Concat(s.Draw, s.Hand, s.Spent, s.Discard)
			for _, p := range s.Table {
				piles = append(piles, p.Die)
			}
			slices.Sort(piles)
			if len(piles) != len(s.Bag) || len(slices.Compact(piles)) != len(s.Bag) {
				t.Fatalf("seed %d: %d dice in the bag, piles %v", seed, len(s.Bag), piles)
			}
		}
		if s.Stats.Cleared == floor && floor > 0 && r.hpAfter[floor] == 0 {
			r.hpAfter[floor] = s.HP
		}
		if r.actions++; r.actions > 5000 {
			t.Fatalf("seed %d: a run that never ends", seed)
		}
	}
	r.won, r.floor, r.hp, r.turns, r.busts, r.score = s.Won, s.Floor, s.HP, s.Stats.Turns, s.Stats.Busts, s.Score
	for _, id := range s.Worn {
		r.charms = append(r.charms, id)
	}
	for _, d := range s.Bag {
		r.bag = append(r.bag, d.Def)
	}
	return r
}

func winRate(t testing.TB, runs int, hard bool, p policy) float64 {
	won := 0
	for i := range runs {
		if playRun(t, uint64(i+1), hard, p).won {
			won++
		}
	}
	return float64(won) / float64(runs)
}

// allHeroes is the win rate of a player who takes each hero in turn.
func allHeroes(t testing.TB, runs int, hard bool, skill int) float64 {
	sum := 0.0
	for h := range heroList {
		sum += winRate(t, runs/len(heroList), hard, policy{skill, h})
	}
	return sum / float64(len(heroList))
}

// TestBalance keeps the game winnable and losable: someone who plays well reaches the
// bottom in about half of their runs, less often on hard, and someone who doesn't think
// rarely does.
func TestBalance(t *testing.T) {
	runs := 180
	if testing.Short() {
		runs = 60
	}
	check := func(name string, got, lo, hi float64) {
		t.Logf("%s: %.0f%% of %d runs", name, got*100, runs)
		if got < lo || got > hi {
			t.Errorf("%s wins %.0f%% of runs; want %.0f%% to %.0f%%", name, got*100, lo*100, hi*100)
		}
	}
	check("careful play", allHeroes(t, runs, false, 2), 0.40, 0.70)
	check("careful play, hard", allHeroes(t, runs, true, 2), 0.08, 0.40)
	check("careless play", allHeroes(t, runs, false, 0), 0, 0.15)
	// No hero is the obvious pick, or the one to avoid.
	for h, hero := range heroList {
		check(hero.Name, winRate(t, runs, false, policy{2, h}), 0.35, 0.75)
	}
}

// TestSimReport prints how runs go, for tuning content.go:
//
//	POCO_SIM=3000 go test ./games/poco -run TestSimReport -v
func TestSimReport(t *testing.T) {
	runs, _ := strconv.Atoi(os.Getenv("POCO_SIM"))
	if runs == 0 {
		t.Skip("set POCO_SIM to the number of runs")
	}
	for _, mode := range []struct {
		name string
		hard bool
		p    policy
	}{
		{"careless knight", false, policy{0, 0}}, {"one ahead knight", false, policy{1, 0}},
		{"knight", false, policy{2, 0}}, {"archer", false, policy{2, 1}}, {"mage", false, policy{2, 2}},
		{"knight, hard", true, policy{2, 0}}, {"archer, hard", true, policy{2, 1}}, {"mage, hard", true, policy{2, 2}},
	} {
		n := runs
		if mode.p.skill < 2 || mode.hard {
			n = runs / 4
		}
		var won, turns, busts, actions int
		died := [Floors + 1]int{}
		hpSum, hpN := [Floors + 1]int{}, [Floors + 1]int{}
		charmRuns, charmWins := map[string]int{}, map[string]int{}
		dieRuns, dieWins := map[string]int{}, map[string]int{}
		for i := range n {
			r := playRun(t, uint64(i+1), mode.hard, mode.p)
			turns += r.turns
			busts += r.busts
			actions += r.actions
			if r.won {
				won++
			} else {
				died[r.floor]++
			}
			for f := 1; f <= Floors; f++ {
				if r.hpAfter[f] > 0 {
					hpSum[f] += r.hpAfter[f]
					hpN[f]++
				}
			}
			for _, c := range r.charms {
				charmRuns[c]++
				if r.won {
					charmWins[c]++
				}
			}
			seen := map[string]bool{}
			for _, d := range r.bag {
				if !seen[d] {
					seen[d] = true
					dieRuns[d]++
					if r.won {
						dieWins[d]++
					}
				}
			}
		}
		fmt.Printf("\n== %s: %d runs, %.1f%% won, %.0f turns, %.1f busts, %.0f actions per run\n",
			mode.name, n, 100*float64(won)/float64(n), float64(turns)/float64(n), float64(busts)/float64(n), float64(actions)/float64(n))
		fmt.Print("died on floor:")
		for f := 1; f <= Floors; f++ {
			fmt.Printf(" %d:%.0f%%", f, 100*float64(died[f])/float64(n))
		}
		fmt.Print("\nlife after floor:")
		for f := 1; f <= Floors; f++ {
			if hpN[f] > 0 {
				fmt.Printf(" %d:%.0f", f, float64(hpSum[f])/float64(hpN[f]))
			}
		}
		fmt.Println()
		if mode.p.skill < 2 || mode.hard {
			continue
		}
		table := func(title string, runs, wins map[string]int) {
			var ids []string
			for id := range runs {
				ids = append(ids, id)
			}
			sort.Slice(ids, func(i, j int) bool {
				return float64(wins[ids[i]])/float64(runs[ids[i]]) > float64(wins[ids[j]])/float64(runs[ids[j]])
			})
			fmt.Println(title)
			for _, id := range ids {
				fmt.Printf("  %-18s %4d runs  %.0f%% won\n", id, runs[id], 100*float64(wins[id])/float64(runs[id]))
			}
		}
		table("armor worn at the end:", charmRuns, charmWins)
		table("dice:", dieRuns, dieWins)
	}
}
