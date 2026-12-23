package multiverso

import (
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

func kinds(events []Event, seq int) []string {
	var out []string
	for _, e := range events {
		if e.Seq > seq {
			out = append(out, e.Kind)
		}
	}
	return out
}

func TestTheDeckShownIsTheDeckPlayed(t *testing.T) {
	v := ViewFor(quickGame(t, 2), "a", t0)
	for _, c := range v.Collections {
		if q := QuickDecks[c.ID]; q != nil && !slices.Equal(c.Preset, q) {
			t.Errorf("%s shows %v, plays %v", c.ID, c.Preset, q)
		}
	}
	s, err := Setup(ids(2), Options{Full: true}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if v := ViewFor(s, "a", t0); len(v.Collections[0].Preset) != DeckSize {
		t.Errorf("the full game shows %d cards", len(v.Collections[0].Preset))
	}
}

func TestKongsEntranceSixIsALegendarySix(t *testing.T) {
	s := newGame(t, 2)
	s.Players[0].Hand = []string{"kong"}
	seq := s.Seq
	act(t, s, "a", Action{Type: "play", Hand: 0}, env(6))
	if s.Players[0].LegendSixes != 1 {
		t.Fatalf("%d legendary sixes", s.Players[0].LegendSixes)
	}
	if got := kinds(s.Events, seq); !slices.Equal(got, []string{"play", "roll", "special", "damage"}) {
		t.Fatalf("events %v", got)
	}
	// the hack at the start of a turn is not an entrance
	g := &game{s: s, env: env(6)}
	g.beginTurn(0, false)
	if s.Players[0].LegendSixes != 1 {
		t.Fatal("a six at the start of the turn counted")
	}
}

func TestTheMatchEndsWhenTwoFallInARow(t *testing.T) {
	s := newGame(t, 3)
	for _, i := range []int{1, 2} {
		s.Players[i].Hp = 1
		s.Players[i].Deck = nil
	}
	act(t, s, "a", Action{Type: "end"}, env())
	if s.Phase != PhaseOver || s.Winner != "a" {
		t.Fatalf("phase %s, winner %q, turn %d", s.Phase, s.Winner, s.Turn)
	}
	// c began a turn b never saw: c lasted longer
	if b, c := placeOf(s, 1, s.Winners), placeOf(s, 2, s.Winners); b != 3 || c != 2 {
		t.Fatalf("places b %d, c %d", b, c)
	}
}

func TestTheTurnGoesPastEverybodyWhoFalls(t *testing.T) {
	s := newGame(t, 4)
	for _, i := range []int{1, 2} {
		s.Players[i].Hp = 1
		s.Players[i].Deck = nil
	}
	act(t, s, "a", Action{Type: "end"}, env())
	if s.Phase != PhasePlay || s.Turn != 3 {
		t.Fatalf("phase %s, turn %d", s.Phase, s.Turn)
	}
}

func TestAnEmptyDeckHurtsOnceInTheLog(t *testing.T) {
	s := newGame(t, 2)
	s.Players[1].Deck = nil
	hp, seq := s.Players[1].Hp, s.Seq
	act(t, s, "a", Action{Type: "end"}, env())
	n := 0
	for _, e := range s.Events {
		if e.Seq > seq && e.Kind == "damage" {
			n += e.Value
		}
	}
	if lost := hp - s.Players[1].Hp; lost != 1 || n != lost {
		t.Fatalf("lost %d, the log says %d", lost, n)
	}
}

func TestAShieldIsNamed(t *testing.T) {
	s := newGame(t, 2)
	put(s, 0, "soldado")
	put(s, 1, "gatinho")
	put(s, 1, "basse")
	put(s, 0, "chimpanze")
	for _, target := range []int{-1, 0} {
		err := Apply(s, "a", Action{Type: "attack", From: 0, Player: 1, Target: target}, env())
		if err == nil || !strings.Contains(err.Error(), "com Escudo: "+Cards["basse"].Name) {
			t.Errorf("target %d: %v", target, err)
		}
	}
	v := ViewFor(s, "a", t0)
	if f := v.Players[1].Field; f[0].Shield || !f[1].Shield {
		t.Errorf("shields %+v", f)
	}
	if f := v.Players[0].Field; f[0].Pierces || !f[1].Pierces {
		t.Errorf("pierces %+v", f)
	}
	s.Players[1].Field[1].Silenced = true
	if ViewFor(s, "a", t0).Players[1].Field[1].Shield {
		t.Error("a silenced creature has no shield")
	}
}

func TestAimKinds(t *testing.T) {
	for id, want := range map[string]string{"clonagem": "common", "raio_laser": "any", "tocaia": "player", "lemure": "player", "sagui": ""} {
		if got := aimKind(Cards[id]); got != want {
			t.Errorf("%s: %q, want %q", id, got, want)
		}
	}
}

func TestPlaysSayWhatTheyAimAt(t *testing.T) {
	s := newGame(t, 2)
	c := put(s, 1, "soldado")
	s.Players[0].Hand = []string{"raio_laser", "tocaia"}
	last := func() Event {
		i := slices.IndexFunc(s.Events, func(e Event) bool { return e.Card == "raio_laser" || e.Card == "tocaia" })
		return s.Events[i]
	}
	act(t, s, "a", Action{Type: "play", Hand: 0, At: &Aim{Player: 1, Creature: 0}}, env())
	if e := last(); e.Uid2 != c.UID {
		t.Errorf("the laser went for %d", e.Uid2)
	}
	s.Events = nil
	put(s, 1, "soldado")
	act(t, s, "a", Action{Type: "play", Hand: 0, At: &Aim{Player: 1, Creature: -1}}, env())
	if e := last(); e.Value != 2 {
		t.Errorf("the ambush went for player %d", e.Value-1)
	}
}

func TestShowTime(t *testing.T) {
	s := newGame(t, 2)
	s.Players[0].Hand = []string{"miauldrin"}
	seq := s.Seq
	act(t, s, "a", Action{Type: "play", Hand: 0}, env(3))
	if got, want := ShowTime(s.Events, seq), (showCreature+showRoll+showSettle)*time.Millisecond; got != want {
		t.Errorf("a creature and a die take %v, want %v", got, want)
	}
	if ShowTime(s.Events, s.Seq) != 0 {
		t.Error("nothing new takes no time")
	}
	// somebody is about to fall: the die gets the whole table's attention
	s.Players[1].Hp = 5
	s.Players[0].Hand = []string{"miauldrin"}
	seq = s.Seq
	act(t, s, "a", Action{Type: "play", Hand: 0}, env(3))
	if got, want := ShowTime(s.Events, seq), (showCreature+showTense+showSettle)*time.Millisecond; got != want {
		t.Errorf("a tense die takes %v, want %v", got, want)
	}
}

func TestTheClockStartsAfterTheShow(t *testing.T) {
	s := newGame(t, 2)
	put(s, 0, "gatastronauta") // rolls at the end of the turn
	seq := s.Seq
	act(t, s, "a", Action{Type: "end"}, env(2))
	show := ShowTime(s.Events, seq)
	if show < showRoll*time.Millisecond || !s.EndsAt.Equal(t0.Add(TurnSecond*time.Second+show)) {
		t.Fatalf("ends %v after the start, the show takes %v", s.EndsAt.Sub(t0), show)
	}
	// a play in the middle of the turn doesn't move the clock
	ends := s.EndsAt
	s.Players[1].Hand = []string{"soldado"}
	act(t, s, "b", Action{Type: "play", Hand: 0}, env())
	if !s.EndsAt.Equal(ends) {
		t.Fatal("a play moved the clock")
	}
}

// Equal targets: a bot must not always go for whoever sat down first.
func TestBotsPickAmongEqualsAtRandom(t *testing.T) {
	faces, fights := map[int]int{}, map[int]int{}
	for seed := uint64(1); seed <= 60; seed++ {
		e := env()
		e.Rng = rand.New(rand.NewPCG(seed, 5))
		s := newGame(t, 4)
		s.Turn = 3
		put(s, 3, "soldado")
		faces[BotAction(s, "d", e).Player]++
		for p := range 3 {
			put(s, p, "escudeiro").Hp = 1
		}
		fights[BotAction(s, "d", e).Player]++
	}
	for p := range 3 {
		if faces[p] < 10 || fights[p] < 10 {
			t.Errorf("player %d: hit directly %d times of 60, fought %d", p, faces[p], fights[p])
		}
	}
}

func TestPlayingDeadShowsTheBlow(t *testing.T) {
	s := newGame(t, 2)
	put(s, 0, "capitao")
	c := put(s, 1, "salsicha")
	s.Players[1].Support = []*Trap{{UID: 90, Card: "fingir"}}
	seq := s.Seq
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env())
	lost := 0
	for _, e := range s.Events {
		if e.Seq > seq && e.Kind == "damage" && e.Uid == c.UID {
			lost += e.Value
		}
	}
	if c.Hp != 1 || lost != 1 {
		t.Fatalf("hp %d, the log says it lost %d", c.Hp, lost)
	}
}

func TestATurnThatRunsOutSaysSo(t *testing.T) {
	s := newGame(t, 2)
	seq := s.Seq
	e := env()
	e.Now = s.EndsAt.Add(time.Second)
	act(t, s, "b", Action{Type: "time_up"}, e)
	if got := kinds(s.Events, seq); len(got) < 2 || got[0] != "timeup" || got[1] != "turn" {
		t.Fatalf("events %v", got)
	}
}

func TestTheViewTellsPlacesAndSpentAbilities(t *testing.T) {
	s := newGame(t, 3)
	put(s, 0, "poodle").Used = true
	v := ViewFor(s, "b", t0)
	if !v.Players[0].Field[0].Used || v.Players[0].Place != 0 {
		t.Errorf("during the match: %+v", v.Players[0])
	}
	(&game{s: s, env: env()}).hurt(1, 99, 0)
	g := &game{s: s, env: env()}
	g.hurt(2, 99, 0)
	g.settle()
	v = ViewFor(s, "b", t0)
	if a, b, c := v.Players[0].Place, v.Players[1].Place, v.Players[2].Place; a != 1 || b != 3 || c != 2 {
		t.Errorf("places %d %d %d", a, b, c)
	}
}

// Bots don't gang up on whoever got hurt first: they go for who was hit the least, and for a
// weak player only when they can knock them out.
func TestBotsSpreadTheirAttacks(t *testing.T) {
	s := newGame(t, 4)
	s.Players[0].Hp = 12
	put(s, 1, "soldado")
	put(s, 1, "gatinho")
	s.Turn = 1
	hit := map[int]int{}
	for range 2 {
		a := BotAction(s, "b", env())
		if a.Type != "attack" || a.Target != -1 {
			t.Fatalf("%+v", a)
		}
		hit[a.Player]++
		act(t, s, "b", *a, env())
	}
	if hit[0] != 0 || hit[2] != 1 || hit[3] != 1 {
		t.Fatalf("hits %v", hit)
	}
	// the next bot leaves alone who was just hit, and between the others hits the healthier
	put(s, 2, "soldado")
	s.Players[0].Hp, s.Players[1].Hp = 20, 18
	s.Players[1].Field = nil // nobody to fight
	s.Turn = 2
	if a := BotAction(s, "c", env()); a.Player != 0 {
		t.Fatalf("c went for %d", a.Player)
	}
	// within reach, the weak one falls
	s.Players[3].Hp = 2
	if a := BotAction(s, "c", env()); a.Player != 3 {
		t.Fatalf("c went for %d and not for the kill", a.Player)
	}
	// a new turn forgets the hits
	(&game{s: s, env: env()}).beginTurn(3, false)
	if s.Players[3].Hits != 0 {
		t.Fatal("the hits were not forgotten")
	}
}
