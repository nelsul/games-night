package manaux

import (
	"os"
	"testing"
)

// TestBotSimulation plays many bot-only matches and reports how they went: trades,
// completed groups, constructions, bankruptcies, achievements. It is for tuning the bots
// (and the achievements), so it only runs with SIM=1:
//
//	SIM=1 go test ./games/manaux -run TestBotSimulation -v
func TestBotSimulation(t *testing.T) {
	if os.Getenv("SIM") == "" {
		t.Skip("set SIM=1 to run")
	}
	const matches = 60
	var offers, trades, rejects, groups, levels, bankrupt, rounds, endedEarly int
	earned := map[string]int{}
	for seed := uint64(1); seed <= matches; seed++ {
		ids := players(4)
		s, err := Setup(ids, 20, rng(seed), t0)
		if err != nil {
			t.Fatal(err)
		}
		r := rng(seed * 31)
		seen := s.Seq
		for step := 0; s.Phase != PhaseOver; step++ {
			if step > 60000 {
				t.Fatalf("seed %d: match never ended (round %d, phase %s)", seed, s.Round, s.Phase)
			}
			acted := false
			for _, id := range ids {
				a := BotAction(s, id, r)
				if a == nil {
					continue
				}
				if err := Apply(s, id, *a, r); err != nil {
					t.Fatalf("seed %d: bot %s %+v: %v (phase %s)", seed, id, *a, err, s.Phase)
				}
				acted = true
				break
			}
			if !acted {
				t.Fatalf("seed %d: nobody can act in phase %s", seed, s.Phase)
			}
			for _, e := range s.since(seen) {
				switch e.Type {
				case "offer":
					offers++
				case "trade":
					trades++
				case "reject":
					rejects++
				case "bankrupt":
					bankrupt++
				}
			}
			seen = s.Seq
		}
		for g := range Groups {
			for _, p := range s.Players {
				if !p.Out && s.OwnsGroup(p.ID, g) {
					groups++
				}
			}
		}
		for i := range Board {
			levels += s.Level[i]
		}
		rounds += s.Round
		for _, list := range MatchOutcome(s).Earned {
			for _, a := range list {
				earned[a]++
			}
		}
		if s.Round < s.MaxRounds {
			endedEarly++
		}
	}
	m := float64(matches)
	t.Logf("%d matches, 4 bots, 20 rounds", matches)
	t.Logf("per match: %.1f offers, %.1f trades, %.1f rejected", float64(offers)/m, float64(trades)/m, float64(rejects)/m)
	t.Logf("at the end: %.1f complete groups, %.1f construction levels on the board", float64(groups)/m, float64(levels)/m)
	t.Logf("%.1f bankruptcies per match; %.0f%% ended before the last round; %.1f rounds on average", float64(bankrupt)/m, 100*float64(endedEarly)/m, float64(rounds)/m)
	t.Logf("achievements earned in %d matches: %v", matches, earned)
}
