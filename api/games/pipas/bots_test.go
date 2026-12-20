package pipas

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

// sharp sees everything a bot can find.
var sharp = look{depth: 2, steps: 100}

// Bots play every table size many times, with every mix of options: no match may get
// stuck, no bot may try a move the rules refuse, no tile may get lost, and every seat
// must win sometimes.
func TestBotsPlayWholeMatches(t *testing.T) {
	for n := MinPlayers; n <= MaxPlayers; n++ {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			t.Parallel()
			wins, flights := map[string]int{}, 0
			for seed := uint64(0); seed < 48; seed++ {
				opts := Options{
					Takeoff:     takeoffChoices[seed%3],
					StartTiles:  startChoices[seed%2],
					TurnSeconds: clockChoices[seed%4],
					Varal:       seed%5 != 0,
					Flight:      seed%7 != 0,
				}
				s, err := Setup(players(n), opts, rand.New(rand.NewPCG(seed, uint64(n))), t0)
				if err != nil {
					t.Fatal(err)
				}
				r := rand.New(rand.NewPCG(seed, 99))
				for steps := 0; s.Phase != PhaseOver; steps++ {
					if steps > 1500 {
						t.Fatalf("seed %d: the match never ends", seed)
					}
					bot := s.Current()
					a := BotAction(s, bot, t0, r)
					if a == nil {
						t.Fatalf("seed %d: %s has nothing to do", seed, bot)
					}
					if err := Apply(s, bot, *a, t0); err != nil {
						t.Fatalf("seed %d: %s %+v: %v", seed, bot, a, err)
					}
					checkTiles(t, s)
				}
				wins[s.Winner]++
				for _, st := range s.Stats {
					flights += st.Flights
				}
			}
			if len(wins) < n {
				t.Errorf("only %v ever won", wins)
			}
			if flights < 24 {
				t.Errorf("%d runs flew away in 48 matches: the best moment of the game is too rare", flights)
			}
		})
	}
}

func TestBotPlaysWhatItCan(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 1))
	for _, c := range []struct {
		name  string
		sky   []string
		hand  string
		left  string
		rides int
	}{
		{"a set from the hand", nil, "c1 c2 c3 b9", "b9", 0},
		{"a kite at the end of a run", []string{"c1 c2 c3"}, "c4 b9", "b9", 0},
		{"a kite that completes a flock", []string{"c7 b7 g7"}, "v7 b1", "b1", 0},
		{"a split run", []string{"c1 c2 c3 c4 c5"}, "c3 b9", "b9", 0},
		{"a wind only with two kites", []string{"c1 c2 c3"}, "* b9 b10 b1 g1 v5 v11 g8", "b1 g1 v5 v11 g8", 0},
		{"no wind for a single kite", nil, "* b9 b10", "", 0}, // three in hand: everything goes
		{"a flight with a ride", []string{"c1 c2 c3 c4 c5"}, "c6 b9 b1", "b1", 1},
		{"two runs that meet", []string{"c1 c2 c3", "c4 c5 c6"}, "c7 b9 b1", "b1", 1},
	} {
		s := scene(t, c.sky, c.hand, "g1")
		a := findPlay(s, "p0", sharp)
		if a == nil {
			t.Errorf("%s: no play", c.name)
			continue
		}
		must(t, s, "p0", *a, t0)
		if got := hand(s, "p0"); got != c.left || len(a.Rides) != c.rides {
			t.Errorf("%s: kept %q with %d rides, want %q with %d", c.name, got, len(a.Rides), c.left, c.rides)
		}
	}

	// Nothing to play: the varal's kite that goes with the hand, else the basket.
	s := scene(t, nil, "c5 c6 v1", "g1")
	s.Varal = kites(900, "b12 c7 g9")
	if a := BotAction(s, "p0", t0, r); a.Type != "draw" || a.Tile != 901 {
		t.Fatalf("%+v", a)
	}
	s.Varal = kites(900, "b12 g8 g9")
	if a := BotAction(s, "p0", t0, r); a.Type != "draw" || a.Tile != 0 {
		t.Fatalf("%+v", a)
	}
	s.Basket = nil
	if a := BotAction(s, "p0", t0, r); a.Type != "draw" || a.Tile == 0 {
		t.Fatalf("%+v", a)
	}
	s.Varal = nil
	if a := BotAction(s, "p0", t0, r); a.Type != "pass" {
		t.Fatalf("%+v", a)
	}
	if a := BotAction(s, "p1", t0, r); a != nil {
		t.Fatalf("not p1's turn: %+v", a)
	}
}

// Before taking off a bot doesn't touch the sky, not even to tie two runs together.
func TestBotTakesOff(t *testing.T) {
	s := scene(t, []string{"c1 c2 c3"}, "c4 c5 c6 b1", "g1")
	s.Flying["p0"] = false
	s.Options.Takeoff = 0
	a := findPlay(s, "p0", sharp)
	if a == nil {
		t.Fatal("no takeoff")
	}
	must(t, s, "p0", *a, t0)
	if got := sky(s); !slices.Equal(got, []string{"c1 c2 c3", "c4 c5 c6"}) {
		t.Fatalf("%v", got)
	}
}

// A bot never looks at what it can't see: another basket and other hands, same move.
func TestBotsPlayFair(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	a := findPlay(s, "p0", sharp)
	pick := pickTile(s, "p0")
	slices.Reverse(s.Basket)
	s.Hands["p1"], s.Hands["p2"] = s.Hands["p2"], s.Hands["p1"]
	b := findPlay(s, "p0", sharp)
	if (a == nil) != (b == nil) || a != nil && fmt.Sprint(*a) != fmt.Sprint(*b) || pick != pickTile(s, "p0") {
		t.Fatalf("%+v %+v", a, b)
	}
}

func TestShowTime(t *testing.T) {
	s := scene(t, []string{"c1 c2 c3 c4 c5"}, "c6 b9 b1", "g1")
	must(t, s, "p0", Action{Type: "draw"}, t0)
	if d := showTime(s); d != 0 {
		t.Fatalf("a draw takes %v", d)
	}
	s.Turn = 0
	must(t, s, "p0", *findPlay(s, "p0", sharp), t0)
	// Less than the hub allows, enough to watch the run leave.
	if d := showTime(s); d < 3*time.Second || d > 6*time.Second {
		t.Fatalf("a flight takes %v", d)
	}
}
