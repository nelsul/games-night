package pipas

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 19, 20, 0, 0, 0, time.UTC)

func players(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("p%d", i)
	}
	return out
}

func setup(t *testing.T, n int, opts Options) *State {
	t.Helper()
	s, err := Setup(players(n), opts, rand.New(rand.NewPCG(7, 7)), t0)
	if err != nil {
		t.Fatal(err)
	}
	s.Turn = 0
	return s
}

// scene sets a match up by hand, with p0 to play: the sets of the sky, then each
// player's hand, by name (see kites). Everyone has taken off.
func scene(t *testing.T, sky []string, hands ...string) *State {
	t.Helper()
	s := setup(t, len(hands), DefaultOptions())
	id := 1000
	for _, names := range sky {
		s.NextSet++
		s.Sky = append(s.Sky, Set{ID: s.NextSet, Tiles: kites(id, names)})
		id += 20
	}
	for i, names := range hands {
		p := s.Players[i]
		s.Hands[p] = kites(id, names)
		s.Flying[p] = true
		id += 20
	}
	return s
}

// find turns names into ids of tiles of the sky and of p's hand, each used once.
func find(t *testing.T, s *State, p string, sets ...string) [][]int {
	t.Helper()
	var pool []Tile // the sky first: all of it has to be used
	for _, set := range s.Sky {
		pool = append(pool, set.Tiles...)
	}
	pool = append(pool, s.Hands[p]...)
	out := [][]int{}
	for _, names := range sets {
		ids := []int{}
		for _, n := range strings.Fields(names) {
			i := slices.IndexFunc(pool, func(tl Tile) bool { return name(tl.Suit, tl.N) == n })
			if i < 0 {
				t.Fatalf("no %s left for %q", n, names)
			}
			ids = append(ids, pool[i].ID)
			pool = slices.Delete(pool, i, i+1)
		}
		out = append(out, ids)
	}
	return out
}

func play(t *testing.T, s *State, p string, sets ...string) Action {
	t.Helper()
	return Action{Type: "play", Sets: find(t, s, p, sets...)}
}

func must(t *testing.T, s *State, p string, a Action, now time.Time) {
	t.Helper()
	if err := Apply(s, p, a, now); err != nil {
		t.Fatalf("%s %+v: %v", p, a, err)
	}
}

// refuse checks that the rules say no, with a word of the reason, and change nothing.
func refuse(t *testing.T, s *State, p string, a Action, now time.Time, reason string) {
	t.Helper()
	before, _ := json.Marshal(s)
	err := Apply(s, p, a, now)
	var rule *RuleError
	if !errors.As(err, &rule) || !strings.Contains(rule.Msg, reason) {
		t.Fatalf("%s %+v: got %v, want something about %q", p, a, err, reason)
	}
	if after, _ := json.Marshal(s); string(before) != string(after) {
		t.Fatalf("%s %+v was refused and still changed the match:\n%s\n%s", p, a, before, after)
	}
}

// sky is the table by name, in order.
func sky(s *State) []string {
	out := []string{}
	for _, set := range s.Sky {
		var names []string
		for _, tl := range set.Tiles {
			names = append(names, name(tl.Suit, tl.N))
		}
		out = append(out, strings.Join(names, " "))
	}
	return out
}

func hand(s *State, p string) string {
	var names []string
	for _, tl := range s.Hands[p] {
		names = append(names, name(tl.Suit, tl.N))
	}
	return strings.Join(names, " ")
}

func last(s *State) Event { return s.Events[len(s.Events)-1] }

// checkTiles: every tile of the game is in exactly one place.
func checkTiles(t *testing.T, s *State) {
	t.Helper()
	seen := map[int]bool{}
	add := func(tiles []Tile) {
		for _, tl := range tiles {
			if seen[tl.ID] {
				t.Fatalf("tile %+v is in two places", tl)
			}
			seen[tl.ID] = true
		}
	}
	for _, h := range s.Hands {
		add(h)
	}
	for _, set := range s.Sky {
		if _, ok := Arrange(set.Tiles); !ok {
			t.Fatalf("a tangled set in the sky: %v", set.Tiles)
		}
		add(set.Tiles)
	}
	add(s.Varal)
	add(s.Basket)
	add(s.Gone)
	if want := len(deck(len(s.Players))); len(seen) != want {
		t.Fatalf("%d tiles of %d", len(seen), want)
	}
}

func TestSetup(t *testing.T) {
	for n := MinPlayers; n <= MaxPlayers; n++ {
		s := setup(t, n, DefaultOptions())
		checkTiles(t, s)
		copies, winds := 2, 3
		if n >= 5 {
			copies, winds = 3, 4
		}
		if got := len(deck(n)); got != copies*48+winds {
			t.Fatalf("%d players: %d tiles", n, got)
		}
		for _, p := range s.Players {
			if len(s.Hands[p]) != 13 {
				t.Fatalf("%d players: %s got %d tiles", n, p, len(s.Hands[p]))
			}
		}
		if len(s.Varal) != VaralSize || len(s.Basket) != copies*48+winds-13*n-VaralSize || s.Full != len(s.Basket) {
			t.Fatalf("%d players: %d on the varal, %d in the basket", n, len(s.Varal), len(s.Basket))
		}
		if s.Day != 0 || s.Phase != PhaseTurn || len(s.Sky) != 0 {
			t.Fatalf("%d players: %+v", n, s)
		}
	}
	opts := DefaultOptions()
	opts.Varal, opts.StartTiles = false, 10
	if s := setup(t, 2, opts); len(s.Varal) != 0 || len(s.Hands["p0"]) != 10 {
		t.Fatalf("no varal and ten tiles: %d and %d", len(s.Varal), len(s.Hands["p0"]))
	}
}

func TestSetupRefuses(t *testing.T) {
	for _, ps := range [][]string{players(1), players(8), {"a", "b", "a"}} {
		if _, err := Setup(ps, DefaultOptions(), rand.New(rand.NewPCG(1, 1)), t0); err == nil {
			t.Errorf("%v sat down", ps)
		}
	}
	for _, change := range []func(*Options){
		func(o *Options) { o.Takeoff = 25 },
		func(o *Options) { o.Takeoff = -1 },
		func(o *Options) { o.StartTiles = 50 },
		func(o *Options) { o.TurnSeconds = 1 },
	} {
		o := DefaultOptions()
		change(&o)
		if o.Check() == nil {
			t.Errorf("%+v passed", o)
		}
		if _, err := Setup(players(3), o, rand.New(rand.NewPCG(1, 1)), t0); err == nil {
			t.Errorf("a match started with %+v", o)
		}
	}
}

func TestTakeoff(t *testing.T) {
	s := scene(t, []string{"b4 b5 b6"}, "c5 c6 c7 c1 c2 c3 b7 g3 v3 *", "c1")
	s.Flying["p0"] = false
	whole := "b4 b5 b6"

	refuse(t, s, "p0", play(t, s, "p0", whole, "c5 c6 c7"), t0, "somar 20 pontos. A sua soma 18")
	// Nobody leans on the sky to take off, whatever it adds up to.
	refuse(t, s, "p0", play(t, s, "p0", whole+" b7", "c5 c6 c7"), t0, "só pipas da sua mão")
	refuse(t, s, "p0", play(t, s, "p0", whole+" *", "c5 c6 c7"), t0, "só pipas da sua mão")

	// Two sets count together.
	must(t, s, "p0", play(t, s, "p0", whole, "c5 c6 c7", "c1 c2 c3"), t0)
	e := s.Events[0]
	if !e.Takeoff || e.Points != 24 || !s.Flying["p0"] || s.Stats["p0"].Takeoff != 24 || len(e.Placed) != 6 {
		t.Fatalf("%+v %+v", e, s.Stats["p0"])
	}
	// From then on the sky is everybody's, and any amount will do.
	s.Turn = 0
	must(t, s, "p0", play(t, s, "p0", whole+" b7", "c5 c6 c7", "c1 c2 c3"), t0)
	if e := last(s); e.Takeoff || e.Points != 0 {
		t.Fatalf("%+v", e)
	}
}

func TestTakeoffNeedsEveryPoint(t *testing.T) {
	s := scene(t, nil, "c1 c2 c3 c4 b2 b3 b4 g2 g3 g4 g5 g6 v1", "c1")
	s.Flying["p0"] = false
	refuse(t, s, "p0", play(t, s, "p0", "c1 c2 c3 c4", "b2 b3 b4"), t0, "A sua soma 19")
	must(t, s, "p0", play(t, s, "p0", "g2 g3 g4 g5 g6"), t0) // 20 on the nose
}

func TestTakeoffWithAWind(t *testing.T) {
	// The wind counts as the kite it stands in for: 5+6+7, and then 12 three times.
	s := scene(t, nil, "c5 c6 * g12 v12 c1", "c1")
	s.Flying["p0"] = false
	refuse(t, s, "p0", play(t, s, "p0", "c5 c6 *"), t0, "A sua soma 18")
	must(t, s, "p0", play(t, s, "p0", "g12 v12 *"), t0)
	if s.Events[0].Points != 36 || s.Stats["p0"].Winds != 1 {
		t.Fatalf("%+v %+v", s.Events[0], s.Stats["p0"])
	}
}

func TestTakeoffCanBeFree(t *testing.T) {
	s := scene(t, nil, "c1 c2 c3 c9", "c1")
	s.Flying["p0"] = false
	s.Options.Takeoff = 0
	must(t, s, "p0", play(t, s, "p0", "c1 c2 c3"), t0)
}

func TestPlayRearrangesTheSky(t *testing.T) {
	// The blue 7 leaves the flock for the run, and the run's far end makes a flock.
	s := scene(t, []string{"c7 b7 g7 v7", "b8 b9 b10 b11"}, "c11 g11 c1", "c1")
	must(t, s, "p0", play(t, s, "p0", "c7 g7 v7", "b7 b8 b9 b10", "c11 b11 g11"), t0)
	if got := sky(s); !reflect.DeepEqual(got, []string{"c7 g7 v7", "b7 b8 b9 b10", "c11 b11 g11"}) {
		t.Fatalf("%v", got)
	}
	// The sets screens were following keep their ids; only the new one gets a new id.
	if s.Sky[0].ID != 1 || s.Sky[1].ID != 2 || s.Sky[2].ID != 3 {
		t.Fatalf("%+v", s.Sky)
	}
	if hand(s, "p0") != "c1" || s.Current() != "p1" || s.Stats["p0"].Moved != 2 || s.Stats["p0"].Best != 2 {
		t.Fatalf("hand %q, turn %s, %+v", hand(s, "p0"), s.Current(), s.Stats["p0"])
	}
}

func TestSplitsKeepTheirPlace(t *testing.T) {
	s := scene(t, []string{"c1 c2 c3 c4 c5", "g2 g3 g4"}, "c3 c1", "c1")
	must(t, s, "p0", play(t, s, "p0", "g2 g3 g4", "c1 c2 c3", "c3 c4 c5"), t0)
	// Both halves come from the same set: the first keeps its id and the other follows it.
	if got := sky(s); !reflect.DeepEqual(got, []string{"c1 c2 c3", "c3 c4 c5", "g2 g3 g4"}) {
		t.Fatalf("%v", got)
	}
	if s.Sky[0].ID != 1 || s.Sky[1].ID != 3 || s.Sky[2].ID != 2 {
		t.Fatalf("%+v", s.Sky)
	}
}

func TestPlayRefuses(t *testing.T) {
	s := scene(t, []string{"c1 c2 c3", "b1 b2 b3 b4"}, "c4 c5 g1 v1 c9", "b5 b6")
	a, b := "c1 c2 c3", "b1 b2 b3 b4"
	refuse(t, s, "p0", play(t, s, "p0", a, b), t0, "pelo menos uma")
	refuse(t, s, "p0", play(t, s, "p0"), t0, "não podem voltar")
	refuse(t, s, "p0", play(t, s, "p0", a+" c4"), t0, "não podem voltar")
	refuse(t, s, "p0", play(t, s, "p0", a+" c4", "b1 b2 b3"), t0, "não podem voltar")
	refuse(t, s, "p0", play(t, s, "p0", a+" c5", b), t0, "embolada")
	refuse(t, s, "p0", play(t, s, "p0", a, b, "g1 v1"), t0, "embolada")
	refuse(t, s, "p0", play(t, s, "p0", a, b, ""), t0, "embolada")
	refuse(t, s, "p1", play(t, s, "p1", a, b+" b5"), t0, "Não é a sua vez")
	refuse(t, s, "nobody", Action{Type: "draw"}, t0, "não está nesta partida")
	refuse(t, s, "p0", Action{Type: "dance"}, t0, "inválida")

	// Somebody else's kite, a varal's, one that doesn't exist, the same one twice.
	theirs := play(t, s, "p0", a, b)
	theirs.Sets[1] = append(theirs.Sets[1], s.Hands["p1"][0].ID)
	refuse(t, s, "p0", theirs, t0, "O céu mudou")
	theirs.Sets[1][4] = s.Varal[0].ID
	refuse(t, s, "p0", theirs, t0, "O céu mudou")
	theirs.Sets[1][4] = 99999
	refuse(t, s, "p0", theirs, t0, "O céu mudou")
	twice := play(t, s, "p0", a+" c4", b)
	twice.Sets = append(twice.Sets, twice.Sets[0])
	refuse(t, s, "p0", twice, t0, "duas linhas")
}

func TestFlight(t *testing.T) {
	s := scene(t, []string{"c1 c2 c3 c4", "g2 g3 g4"}, "c5 c6 v1 v9", "c1")
	// Nobody rides when nothing flies.
	ride := play(t, s, "p0", "c1 c2 c3 c4 c5", "g2 g3 g4")
	ride.Rides = []int{s.Hands["p0"][3].ID}
	refuse(t, s, "p0", ride, t0, "só uma pipa de carona")

	fly := play(t, s, "p0", "c1 c2 c3 c4 c5 c6", "g2 g3 g4")
	fly.Rides = []int{s.Hands["p0"][2].ID, s.Hands["p0"][3].ID}
	refuse(t, s, "p0", fly, t0, "só uma pipa de carona")
	fly.Rides = []int{s.Hands["p0"][0].ID}
	refuse(t, s, "p0", fly, t0, "da sua mão") // it is in the run already
	fly.Rides = []int{s.Sky[1].Tiles[0].ID}
	refuse(t, s, "p0", fly, t0, "da sua mão")

	fly.Rides = []int{s.Hands["p0"][3].ID}
	must(t, s, "p0", fly, t0)
	e := last(s)
	if len(e.Flights) != 1 || len(e.Flights[0]) != 6 || len(e.Rides) != 1 || e.Rides[0].N != 9 || len(e.Placed) != 2 {
		t.Fatalf("%+v", e)
	}
	if got := sky(s); !reflect.DeepEqual(got, []string{"g2 g3 g4"}) || len(s.Gone) != 7 || hand(s, "p0") != "v1" {
		t.Fatalf("sky %v, %d gone, hand %q", got, len(s.Gone), hand(s, "p0"))
	}
	if st := s.Stats["p0"]; st.Flights != 1 || st.Best != 3 || st.Moved != 4 {
		t.Fatalf("%+v", st)
	}
}

func TestFlightIsOptional(t *testing.T) {
	// A ride may stay home, and with the option off nothing flies.
	s := scene(t, []string{"c1 c2 c3 c4 c5"}, "c6 v1", "c1")
	must(t, s, "p0", play(t, s, "p0", "c1 c2 c3 c4 c5 c6"), t0)
	if len(s.Sky) != 0 || hand(s, "p0") != "v1" {
		t.Fatalf("sky %v hand %q", sky(s), hand(s, "p0"))
	}
	s = scene(t, []string{"c1 c2 c3 c4 c5"}, "c6 v1", "c1")
	s.Options.Flight = false
	must(t, s, "p0", play(t, s, "p0", "c1 c2 c3 c4 c5 c6"), t0)
	if len(s.Sky) != 1 || len(last(s).Flights) != 0 {
		t.Fatalf("sky %v", sky(s))
	}
}

func TestTheRideCanBeTheLastKite(t *testing.T) {
	s := scene(t, []string{"c1 c2 c3 c4 c5"}, "c6 v1", "c1")
	a := play(t, s, "p0", "c1 c2 c3 c4 c5 c6")
	a.Rides = []int{s.Hands["p0"][1].ID}
	must(t, s, "p0", a, t0)
	if s.Phase != PhaseOver || s.Winner != "p0" || last(s).Type != "win" {
		t.Fatalf("%s %s %+v", s.Phase, s.Winner, last(s))
	}
}

func TestDraw(t *testing.T) {
	s := setup(t, 2, DefaultOptions())
	next, basket := s.Basket[0], len(s.Basket)
	must(t, s, "p0", Action{Type: "draw"}, t0)
	if h := s.Hands["p0"]; h[len(h)-1] != next || len(s.Basket) != basket-1 || s.Current() != "p1" {
		t.Fatalf("drew %v, %d left, %s plays", h[len(h)-1], len(s.Basket), s.Current())
	}
	if e := last(s); e.From != FromBasket || e.Tile != nil || e.Late {
		t.Fatalf("the basket's tile is a secret: %+v", e)
	}

	// The varal: the one picked, and the basket's next on its peg.
	refuse(t, s, "p1", Action{Type: "draw", Tile: next.ID}, t0, "não está mais no varal")
	pick, next := s.Varal[1], s.Basket[0]
	must(t, s, "p1", Action{Type: "draw", Tile: pick.ID}, t0)
	if e := last(s); e.From != FromVaral || e.Tile == nil || *e.Tile != pick || s.Varal[1] != next || len(s.Varal) != 3 {
		t.Fatalf("%+v, varal %v", e, s.Varal)
	}
	if s.Stats["p1"].Most != 14 {
		t.Fatalf("%+v", s.Stats["p1"])
	}
	refuse(t, s, "p0", Action{Type: "pass"}, t0, "pegue uma pipa")
	checkTiles(t, s)
}

func TestCalmSky(t *testing.T) {
	s := scene(t, nil, "c1 c5", "b9", "* g2")
	s.Basket = nil
	s.Varal = s.Varal[:1]
	refuse(t, s, "p0", Action{Type: "draw"}, t0, "vazio")
	must(t, s, "p0", Action{Type: "draw", Tile: s.Varal[0].ID}, t0)
	if len(s.Varal) != 0 || !s.CanPass() {
		t.Fatalf("varal %v", s.Varal)
	}
	s.Hands["p0"] = s.Hands["p0"][:2]
	must(t, s, "p1", Action{Type: "pass"}, t0)
	must(t, s, "p2", Action{Type: "pass"}, t0)
	if s.Phase != PhaseTurn {
		t.Fatal("p0 still has a say")
	}
	must(t, s, "p0", Action{Type: "pass"}, t0)
	// 1+5 against 9 and 20+2: the lightest hand wins.
	if s.Phase != PhaseOver || s.Winner != "p0" || last(s).Type != "calm" {
		t.Fatalf("%s %s", s.Phase, s.Winner)
	}
	want := []Standing{{"p0", 1, 2, 6, 31}, {"p1", 2, 1, 9, -9}, {"p2", 3, 2, 22, -22}}
	if got := s.Standings(); !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
	refuse(t, s, "p1", Action{Type: "pass"}, t0, "já acabou")
}

// Playing starts the count of passes over.
func TestPlayingBreaksTheCalm(t *testing.T) {
	s := scene(t, []string{"c1 c2 c3"}, "b9", "c4 b1", "g2")
	s.Basket, s.Varal = nil, nil
	must(t, s, "p0", Action{Type: "pass"}, t0)
	must(t, s, "p1", play(t, s, "p1", "c1 c2 c3 c4"), t0)
	must(t, s, "p2", Action{Type: "pass"}, t0)
	must(t, s, "p0", Action{Type: "pass"}, t0)
	if s.Phase != PhaseTurn {
		t.Fatal("over too soon")
	}
	must(t, s, "p1", Action{Type: "pass"}, t0)
	if s.Phase != PhaseOver || s.Winner != "p1" {
		t.Fatalf("%s %s", s.Phase, s.Winner)
	}
}

func TestStandingsShareAPlace(t *testing.T) {
	s := scene(t, nil, "c9", "c4 b5", "b9", "g5 v4")
	got := s.Standings()
	// Same points: fewer tiles first; same both: same place.
	want := []Standing{{"p0", 1, 1, 9, 9}, {"p2", 1, 1, 9, 9}, {"p1", 3, 2, 9, -9}, {"p3", 3, 2, 9, -9}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v", got)
	}
}

func TestClock(t *testing.T) {
	s := setup(t, 2, DefaultOptions())
	// The first round has twice the time.
	if !s.Deadline.Equal(t0.Add(120*time.Second)) || s.Clock != 120 {
		t.Fatalf("%v %d", s.Deadline, s.Clock)
	}
	end := s.Deadline
	refuse(t, s, "p1", Action{Type: "resolve"}, end, "Ainda há tempo")
	refuse(t, s, "p1", Action{Type: "resolve"}, end.Add(Grace-time.Millisecond), "Ainda há tempo")

	// Anyone may close the turn then: the basket picks.
	now := end.Add(Grace)
	must(t, s, "p1", Action{Type: "resolve"}, now)
	if e := last(s); e.Player != "p0" || e.Type != "draw" || !e.Late || e.Tile != nil || len(s.Hands["p0"]) != 14 || s.Current() != "p1" {
		t.Fatalf("%+v", e)
	}
	must(t, s, "p1", Action{Type: "draw"}, now)
	if s.Clock != 60 {
		t.Fatalf("a normal turn got %d s", s.Clock)
	}

	// Away twice in a row: a short clock, until they play by themselves.
	now = s.Deadline.Add(Grace)
	must(t, s, "p1", Action{Type: "resolve"}, now)
	must(t, s, "p1", Action{Type: "draw"}, now)
	if s.Clock != SleepSeconds {
		t.Fatalf("p0 is away and got %d s", s.Clock)
	}
	must(t, s, "p0", Action{Type: "draw"}, now)
	must(t, s, "p1", Action{Type: "draw"}, now)
	if s.Clock != 60 {
		t.Fatalf("p0 is back and got %d s", s.Clock)
	}
}

func TestClockWithNothingToPickUp(t *testing.T) {
	s := scene(t, nil, "c1", "c2")
	s.Basket = nil
	s.Varal = s.Varal[:1]
	now := s.Deadline.Add(Grace)
	hung := s.Varal[0]
	must(t, s, "p1", Action{Type: "resolve"}, now)
	if e := last(s); e.From != FromVaral || e.Tile == nil || *e.Tile != hung || !e.Late {
		t.Fatalf("%+v", e)
	}
	now = s.Deadline.Add(Grace)
	must(t, s, "p0", Action{Type: "resolve"}, now)
	if e := last(s); e.Type != "pass" || !e.Late || s.Passes != 1 {
		t.Fatalf("%+v", e)
	}
}

func TestNoClock(t *testing.T) {
	opts := DefaultOptions()
	opts.TurnSeconds = 0
	s := setup(t, 2, opts)
	if !s.Deadline.IsZero() {
		t.Fatal(s.Deadline)
	}
	refuse(t, s, "p1", Action{Type: "resolve"}, t0.Add(1000*time.Hour), "Ainda há tempo")
}

// The sun only ever moves forward: it follows the basket and the smallest hand.
func TestDay(t *testing.T) {
	s := setup(t, 2, DefaultOptions())
	was := s.Day
	for s.Phase != PhaseOver && len(s.Basket) > 0 {
		must(t, s, s.Current(), Action{Type: "draw"}, t0)
		if s.Day < was || s.Day > 1 {
			t.Fatalf("from %v to %v", was, s.Day)
		}
		was = s.Day
	}
	if was != 1 {
		t.Fatalf("the basket is empty and it is %v", was)
	}
}
