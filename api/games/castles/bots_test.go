package castles

import (
	"encoding/json"
	"math/rand/v2"
	"testing"
	"time"
)

// TestBotsPlayWholeMatches lets bots play every table size many times: no match may get
// stuck, no bot may try a move the rules refuse, and every seat must win sometimes.
func TestBotsPlayWholeMatches(t *testing.T) {
	for n := MinPlayers; n <= MaxPlayers; n++ {
		wins := map[string]int{}
		for seed := uint64(0); seed < 60; seed++ {
			opts := DefaultOptions()
			opts.SiegeGuess = seed%3 != 0
			opts.ForcedSiege = seed%5 != 0
			s, err := Setup(players(n), opts, rand.New(rand.NewPCG(seed, uint64(n))), t0)
			if err != nil {
				t.Fatal(err)
			}
			rng := rand.New(rand.NewPCG(seed, 99))
			now := t0
			steps := 0
			for s.Phase != PhaseOver {
				steps++
				if steps > 3000 {
					t.Fatalf("%d players, seed %d: the match never ends (phase %s)", n, seed, s.Phase)
				}
				now = now.Add(time.Second)
				acted, err := botStep(s, players(n), now, rng, func(string, Action) error { return nil })
				if err != nil {
					t.Fatalf("%d players, seed %d: %v", n, seed, err)
				}
				if !acted {
					raw, _ := json.Marshal(s)
					t.Fatalf("%d players, seed %d: nobody can act: %s", n, seed, raw)
				}
				checkCards(t, s)
			}
			wins[s.Winner]++
		}
		if len(wins) < n {
			t.Fatalf("%d players: only %v ever won", n, wins)
		}
	}
}

// checkCards: every card of the game is in exactly one place.
func checkCards(t *testing.T, s *State) {
	t.Helper()
	ids := map[int]bool{}
	add := func(c Card) {
		if ids[c.ID] {
			t.Fatalf("card %d is in two places", c.ID)
		}
		ids[c.ID] = true
	}
	for _, p := range s.Players {
		for _, c := range s.Hands[p] {
			add(c)
		}
	}
	for _, c := range s.Deck {
		add(c)
	}
	for _, c := range s.Drawn {
		add(c)
	}
	if len(ids) != 5*Copies(len(s.Players)) {
		t.Fatalf("%d cards in the game", len(ids))
	}
}

func TestBotResolvesAfterTheDeadline(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	must(t, s, "p0", Action{Type: Tax}, t0)
	late := t0.Add(time.Minute)
	if a := BotAction(s, "p0", late, rng()); a == nil || a.Type != "resolve" {
		t.Fatalf("%+v", a)
	}
}

func TestBotDoubtsASureBluff(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	// Every Baron is in sight of p1: two fallen, one in p1's own hand.
	deal(s, "p1", Baron, Knight)
	deal(s, "p2", Baron, Herald)
	s.Hands["p2"][0].Lost = true
	deal(s, "p0", Guardian, Herald)
	s.Hands["p0"] = append(s.Hands["p0"], Card{ID: 9999, Role: Baron, Lost: true})
	must(t, s, "p0", Action{Type: Tax}, t0)
	if a := BotAction(s, "p1", t0, rng()); a == nil || a.Type != "challenge" {
		t.Fatalf("%+v", a)
	}
}

func TestBotGuessSkipsCharactersAllInSight(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	for seed := uint64(0); seed < 50; seed++ {
		deal(s, "p0", Guardian, Guardian)
		deal(s, "p2", Guardian, Knight)
		s.Hands["p2"][0].Lost = true
		r := botGuess(s, "p0", "p1", rand.New(rand.NewPCG(seed, 1)))
		if r == Guardian {
			t.Fatal("all 3 Guardians are in sight: p1 can't have one")
		}
	}
}

// guesses is how often botGuess names r for p1's cards, out of n tries.
func guesses(s *State, r Role, n int) int {
	k := 0
	for seed := range uint64(n) {
		if botGuess(s, "p0", "p1", rand.New(rand.NewPCG(seed, 1))) == r {
			k++
		}
	}
	return k
}

func TestBotGuessForgetsAProvedCard(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p0", Guardian, Herald)
	s.Events = []Event{{Seq: 1, Type: "declare", Player: "p1", Kind: Tax, Role: Baron}}
	claimed := guesses(s, Baron, 1000)
	s.Events = append(s.Events, Event{Seq: 2, Type: "proved", Player: "p1", Role: Baron})
	if proved := guesses(s, Baron, 1000); proved > claimed*3/4 {
		t.Fatalf("the shown Baron went back into the deck: guessed %d times, %d before", proved, claimed)
	}
}

func TestBotGuessExclusionsLastWhileTheCardsDo(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p0", Guardian, Herald)
	s.Events = []Event{{Seq: 1, Type: "siege", Player: "p2", Target: "p1", Role: Knight}}
	if n := guesses(s, Knight, 200); n != 0 {
		t.Fatalf("p1 was shown not to have the Knight, guessed %d times", n)
	}
	s.Events = append(s.Events, Event{Seq: 2, Type: "exchange", Player: "p1"})
	if guesses(s, Knight, 200) == 0 {
		t.Fatal("p1 changed cards: it may have the Knight now")
	}
	s.Events = []Event{{Seq: 1, Type: "challenge", Player: "p2", Target: "p1", Role: Baron, OK: true}}
	if n := guesses(s, Baron, 200); n != 0 {
		t.Fatalf("p1 was caught without the Baron, guessed %d times", n)
	}
}

// A full table may doubt a claim more than a small one, but not once per lord.
func TestAFullTableDoubtsNoMoreEagerly(t *testing.T) {
	rate := func(n int) float64 {
		doubted := 0
		const tries = 4000
		for seed := range uint64(tries) {
			s, err := Setup(players(n), DefaultOptions(), rand.New(rand.NewPCG(seed, 3)), t0)
			if err != nil {
				t.Fatal(err)
			}
			p := s.Current()
			if err := Apply(s, p, Action{Type: Tax}, t0, rng()); err != nil {
				t.Fatal(err)
			}
			r := rand.New(rand.NewPCG(seed, 4))
			for _, x := range s.Waiting() {
				if botDoubts(s, x, r) {
					doubted++
					break
				}
			}
		}
		return float64(doubted) / tries
	}
	if small, full := rate(3), rate(7); full > 2*small {
		t.Fatalf("7 lords doubt %.0f%% of the claims, 3 lords %.0f%%", 100*full, 100*small)
	}
}
