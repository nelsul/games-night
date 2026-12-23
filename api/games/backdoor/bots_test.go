package backdoor

import (
	"math/rand/v2"
	"testing"
	"time"
)

// Whole tables of bots must always finish a match without breaking a rule.
func TestBotsPlayWholeMatches(t *testing.T) {
	wins := map[string]int{}
	reasons := map[string]int{}
	for n := MinPlayers; n <= MaxPlayers; n++ {
		for seed := uint64(0); seed < 60; seed++ {
			opts := Options{ProductOwner: seed%2 == 0}
			if n >= SpecialHackersMin {
				opts.ZeroDay, opts.Freelancer = seed%3 == 0, seed%5 == 0
			}
			s := setup(t, n, opts, seed+uint64(n)*1000)
			rng := rand.New(rand.NewPCG(seed, uint64(n)))
			for steps := 0; s.Phase != PhaseOver; steps++ {
				if steps > 2000 {
					t.Fatalf("%d players, seed %d: stuck in %s", n, seed, s.Phase)
				}
				acted := false
				for _, bot := range s.Players {
					if a := BotAction(s, bot, rng); a != nil {
						if err := Apply(s, bot, *a, t0); err != nil {
							t.Fatalf("%d players, seed %d: bot %s (%s) %s: %v", n, seed, bot, s.Roles[bot], a.Type, err)
						}
						acted = true
						break
					}
				}
				if !acted {
					t.Fatalf("%d players, seed %d: nobody can act in %s", n, seed, s.Phase)
				}
			}
			wins[s.Winner]++
			reasons[s.Reason]++
		}
	}
	t.Logf("wins %v, reasons %v", wins, reasons)
	if wins["devs"] == 0 || wins["hackers"] == 0 {
		t.Fatalf("one side never wins: %v", wins)
	}
}

func TestBotAnalystNeverPicksAKnownHacker(t *testing.T) {
	for seed := uint64(0); seed < 200; seed++ {
		s := setup(t, 8, Options{}, seed)
		analyst := byRole(s, Analyst)[0]
		allReady(t, s)
		s.Leader = slices_index(s.Players, analyst)
		squad := botSquad(s, analyst, rand.New(rand.NewPCG(seed, 2)))
		for _, p := range squad {
			if s.Roles[p].IsHacker() && s.Roles[p] != ZeroDay {
				t.Fatalf("seed %d: the Analyst picked hacker %s", seed, p)
			}
		}
	}
}

func TestBotDevsNeverBackdoor(t *testing.T) {
	s := setup(t, 6, Options{}, 3)
	allReady(t, s)
	d := devsOnly(s)
	must(t, s, s.leaderID(), Action{Type: "select", Squad: d[:2]})
	must(t, s, s.leaderID(), Action{Type: "propose"})
	for _, p := range s.Players {
		must(t, s, p, Action{Type: "vote", Approve: yes()})
	}
	rng := rand.New(rand.NewPCG(1, 1))
	for i := 0; i < 50; i++ {
		a := BotAction(s, d[0], rng)
		if a == nil || a.Type != "push" || *a.Backdoor {
			t.Fatalf("dev bot push: %+v", a)
		}
	}
}

func slices_index(list []string, v string) int {
	for i, x := range list {
		if x == v {
			return i
		}
	}
	return -1
}

func TestBotScrumMasterTakesItsTimeOpeningCommits(t *testing.T) {
	s := &State{Phase: PhaseReveal, PhaseStartedAt: t0, Commits: []bool{false, true}}
	// The first commit waits for the announcement that opens the reveal.
	if got := botPause(s, Action{Type: "open"}, t0.Add(time.Second)); got != 5*time.Second {
		t.Fatalf("first open after 1s waits %v", got)
	}
	s.Opened = 1
	if got := botPause(s, Action{Type: "open"}, t0.Add(time.Second)); got != 1200*time.Millisecond {
		t.Fatalf("next open after 1s waits %v", got)
	}
	if got := botPause(s, Action{Type: "continue"}, t0.Add(5*time.Second)); got != 0 {
		t.Fatalf("continue after 5s waits %v", got)
	}
	if got := botPause(&State{Phase: PhaseReview, PhaseStartedAt: t0}, Action{Type: "vote"}, t0); got != 0 {
		t.Fatalf("votes wait %v", got)
	}
}

// The 4th sprint of a 7-player table needs 2 backdoors: a hacker that knows it is alone in the
// squad pushes clean, two together both push theirs, and a Freelancer (who can't tell) may try.
func TestBotHackerAloneDoesNotWasteABackdoor(t *testing.T) {
	s := setup(t, 7, Options{Freelancer: true}, 11)
	s.Phase, s.Sprint = PhasePush, 3
	d := devsOnly(s)
	mate, other, free := byRole(s, SocialEngineer)[0], byRole(s, Hacker)[0], byRole(s, Freelancer)[0]
	pushes := func(bot string, squad ...string) int {
		s.Selection = squad
		n := 0
		for seed := uint64(0); seed < 200; seed++ {
			if botBackdoor(s, bot, rand.New(rand.NewPCG(seed, 3))) {
				n++
			}
		}
		return n
	}
	if n := pushes(mate, mate, d[0], d[1], d[2]); n != 0 {
		t.Fatalf("alone in the squad, it pushed %d useless backdoors", n)
	}
	if n := pushes(mate, mate, other, d[0], d[1]); n < 150 {
		t.Fatalf("with a teammate it pushed only %d of 200 backdoors", n)
	}
	if n := pushes(free, free, d[0], d[1], d[2]); n == 0 {
		t.Fatal("the Freelancer never tries")
	}
	s.Sprint = 2 // here one is enough
	if n := pushes(mate, mate, d[0], d[1], d[2]); n < 150 {
		t.Fatalf("where one is enough it pushed only %d of 200", n)
	}
}

// The Product Owner's badge must matter to a bot: a squad the Analyst asked to change looks
// worse to it than to any other dev, and half as much when the Deepfake may be the one voting.
func TestBotProductOwnerReadsTheAnalystsVotes(t *testing.T) {
	doubt := func(o Options) float64 {
		s := setup(t, 9, o, 5)
		po, analyst, dev := byRole(s, ProductOwner)[0], byRole(s, Analyst)[0], byRole(s, Dev)[0]
		suspect := byRole(s, SocialEngineer)[0]
		votes := map[string]bool{}
		for _, p := range s.Players {
			votes[p] = p != analyst
		}
		s.Proposals = []Proposal{{Leader: dev, Squad: []string{suspect, dev}, Votes: votes}}
		if got := suspicionBy(s, dev)[suspect]; got != 0 {
			t.Fatalf("a plain dev reads the Analyst's vote: %v", got)
		}
		if suspicionBy(s, po)[analyst] >= 0 {
			t.Fatal("the Product Owner doesn't trust the Analyst")
		}
		return suspicionBy(s, po)[suspect]
	}
	sure, unsure := doubt(Options{ProductOwner: true}), doubt(Options{ProductOwner: true, Deepfake: true})
	if sure <= 0 || unsure >= sure {
		t.Fatalf("doubt with one name %v, with two %v", sure, unsure)
	}
}
