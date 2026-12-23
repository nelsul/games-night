package truco2

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2027, 1, 9, 21, 0, 0, 0, time.UTC)

func rng(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, 7)) }

func start(t *testing.T, n int, seed uint64) *State {
	t.Helper()
	ids := []string{"ana", "bia", "caio", "duda", "edu", "fabi", "gil"}[:n]
	s, err := Setup(ids, rng(seed), t0)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func ptr(n int) *int { return &n }

// card is the number of a card by its rank ("4" to "3") and suit (0 ouros to 3 paus).
func card(rank string, suit int) int { return slices.Index(rankNames[:], rank)*4 + suit }

func TestSetup(t *testing.T) {
	if _, err := Setup([]string{"ana"}, rng(1), t0); err == nil {
		t.Error("a match for one started")
	}
	if _, err := Setup(make([]string, 8), rng(1), t0); err == nil {
		t.Error("a match for eight started")
	}
	s := start(t, 4, 1)
	seen := map[int]bool{s.Vira: true}
	for _, p := range s.Players {
		if len(p.Cards) != StartCards || p.Lives != StartCards {
			t.Fatalf("%s starts with %d cards", p.ID, len(p.Cards))
		}
		for _, c := range p.Cards {
			if seen[c] || c < 0 || c >= DeckSize {
				t.Fatalf("card %d dealt twice or out of the deck", c)
			}
			seen[c] = true
		}
	}
	if s.Phase != PhaseBet || s.Turns != 5 || s.Current() != "ana" || s.Round != 1 {
		t.Fatalf("a new match: %+v", s)
	}
}

func TestCardOrder(t *testing.T) {
	// The vira is a 7: queens are the manilhas.
	vira := card("7", 0)
	if Manilha(vira) != Rank(card("Q", 0)) || Manilha(card("3", 2)) != Rank(card("4", 0)) {
		t.Fatal("the manilha is the rank after the vira, and a four after a three")
	}
	order := []int{card("4", 0), card("4", 3), card("5", 0), card("K", 1), card("A", 0), card("2", 2), card("3", 3), card("Q", 0), card("Q", 1), card("Q", 2), card("Q", 3)}
	for i := 1; i < len(order); i++ {
		if strength(order[i-1], vira) >= strength(order[i], vira) {
			t.Errorf("%s should lose to %s", CardName(order[i-1]), CardName(order[i]))
		}
	}
}

func TestBetOptions(t *testing.T) {
	s := start(t, 3, 2)
	if got := s.BetOptions("ana"); !slices.Equal(got, []int{0, 1, 2, 3, 4, 5}) {
		t.Fatalf("the first to bet: %v", got)
	}
	s.seat("ana").Bet, s.seat("bia").Bet = ptr(2), ptr(1)
	// Caio is last: 2 would make the bets add up to the 5 turns.
	if got := s.BetOptions("caio"); !slices.Equal(got, []int{0, 1, 3, 4, 5}) {
		t.Fatalf("the last to bet: %v", got)
	}
	// Once the others already bet more than there are turns, nothing is closed to the last.
	s.seat("ana").Bet, s.seat("bia").Bet = ptr(4), ptr(3)
	if got := s.BetOptions("caio"); len(got) != 6 {
		t.Fatalf("the last to bet over the top: %v", got)
	}
	// Someone with fewer cards than the round has turns can't bet more than their cards.
	s.seat("bia").Cards = s.seat("bia").Cards[:2]
	if got := s.BetOptions("bia"); !slices.Equal(got, []int{0, 1, 2}) {
		t.Fatalf("with two cards: %v", got)
	}
}

func TestRefusedActionsChangeNothing(t *testing.T) {
	s := start(t, 3, 3)
	before := s.Seq
	cases := map[string]struct {
		who string
		a   Action
	}{
		"not at the table": {"zeca", Action{Type: "bet", Bet: 1}},
		"out of turn":      {"bia", Action{Type: "bet", Bet: 1}},
		"too high":         {"ana", Action{Type: "bet", Bet: 6}},
		"a card first":     {"ana", Action{Type: "play", Card: s.seat("ana").Cards[0]}},
		"time not up":      {"bia", Action{Type: "timeout"}},
		"unknown":          {"ana", Action{Type: "truco"}},
	}
	for name, c := range cases {
		err := Apply(s, c.who, c.a, t0.Add(time.Second), rng(9))
		if _, ok := err.(*RuleError); !ok {
			t.Errorf("%s: want a rule error, got %v", name, err)
		}
		if s.Seq != before || s.Current() != "ana" {
			t.Errorf("%s changed the match", name)
		}
	}
}

// A round by hand: three players, two cards each, the vira a 7 (queens are manilhas).
func TestARound(t *testing.T) {
	s := start(t, 3, 4)
	s.Vira = card("7", 0)
	hands := map[string][]int{
		"ana":  {card("Q", 3), card("4", 0)},
		"bia":  {card("3", 1), card("5", 2)},
		"caio": {card("A", 0), card("K", 0)},
	}
	for i := range s.Players {
		p := &s.Players[i]
		p.Lives, p.Cards = 2, hands[p.ID]
	}
	s.Turns, s.TurnsLeft = 2, 2
	now := t0
	act := func(who string, a Action) {
		t.Helper()
		now = now.Add(time.Second)
		if err := Apply(s, who, a, now, rng(5)); err != nil {
			t.Fatalf("%s %+v: %v", who, a, err)
		}
	}
	act("ana", Action{Type: "bet", Bet: 1})
	act("bia", Action{Type: "bet", Bet: 1})
	if err := Apply(s, "caio", Action{Type: "bet", Bet: 0}, now, rng(5)); err == nil {
		t.Fatal("the last bet made the bets add up to the turns")
	}
	act("caio", Action{Type: "bet", Bet: 1})
	if s.Phase != PhasePlay || s.Current() != "ana" {
		t.Fatalf("after the bets: phase %s, waiting on %s", s.Phase, s.Current())
	}
	if err := Apply(s, "ana", Action{Type: "play", Card: card("K", 0)}, now, rng(5)); err == nil {
		t.Fatal("ana played a card she doesn't hold")
	}
	// Turn 1: the 3 of espadas takes it from a four and a king.
	act("ana", Action{Type: "play", Card: card("4", 0)})
	act("bia", Action{Type: "play", Card: card("3", 1)})
	act("caio", Action{Type: "play", Card: card("K", 0)})
	if s.seat("bia").Wins != 1 || s.Turn != 2 || !slices.Equal(s.PlayOrder, []string{"bia", "caio", "ana"}) {
		t.Fatalf("after turn 1: wins %d, turn %d, order %v", s.seat("bia").Wins, s.Turn, s.PlayOrder)
	}
	if last := s.Events[len(s.Events)-1]; last.Type != "turn" || last.Player != "bia" || len(last.Plays) != 3 {
		t.Fatalf("turn event: %+v", last)
	}
	// Turn 2: the manilha of paus beats the ace.
	act("bia", Action{Type: "play", Card: card("5", 2)})
	act("caio", Action{Type: "play", Card: card("A", 0)})
	act("ana", Action{Type: "play", Card: card("Q", 3)})

	// Ana and Bia took the one turn they bet; Caio took none and loses a card.
	if s.seat("ana").Lives != 2 || s.seat("bia").Lives != 2 || s.seat("caio").Lives != 1 {
		t.Fatalf("lives after the round: %d %d %d", s.seat("ana").Lives, s.seat("bia").Lives, s.seat("caio").Lives)
	}
	if !s.seat("ana").Zap || s.seat("ana").Hits != 1 || s.seat("caio").Hits != 0 {
		t.Errorf("stats: %+v", s.seat("ana"))
	}
	// The next round: the opening moved one seat on, and hands follow the lives.
	if s.Round != 2 || s.Phase != PhaseBet || !slices.Equal(s.PlayOrder, []string{"bia", "caio", "ana"}) || s.Current() != "bia" {
		t.Fatalf("round 2: %d %s %v", s.Round, s.Phase, s.PlayOrder)
	}
	if len(s.seat("caio").Cards) != 1 || len(s.seat("ana").Cards) != 2 || s.Turns != 2 {
		t.Fatalf("round 2 hands: %d %d, turns %d", len(s.seat("caio").Cards), len(s.seat("ana").Cards), s.Turns)
	}
	var types []string
	for _, e := range s.Events {
		types = append(types, e.Type)
	}
	if !slices.Equal(types, []string{"play", "turn", "round", "deal"}) {
		t.Errorf("events of the round's last card: %v", types)
	}
}

func TestTimeoutPlaysForWhoeverIsLate(t *testing.T) {
	s := start(t, 2, 6)
	late := s.Deadline
	// Anyone at the table may call it, and it acts for the one the table waits on.
	if err := Apply(s, "bia", Action{Type: "timeout"}, late, rng(3)); err != nil {
		t.Fatal(err)
	}
	e := s.Events[0]
	if s.seat("ana").Bet == nil || e.Type != "bet" || e.Player != "ana" || !e.Auto {
		t.Fatalf("after ana's time ran out: %+v", s.Events)
	}
	if !s.Deadline.Equal(late.Add(TurnTime)) || s.Current() != "bia" {
		t.Fatalf("the next deadline: %v, waiting on %s", s.Deadline, s.Current())
	}
	if err := Apply(s, "ana", Action{Type: "timeout"}, late.Add(time.Second), rng(3)); err == nil {
		t.Fatal("bia's time was called before it ran out")
	}
}

// The clock starts once the screens are done with the last action: whoever opens a round has
// their whole time after the turn's end, the round's result and the new cards.
func TestDeadlineWaitsForTheScreens(t *testing.T) {
	s := start(t, 5, 11)
	if got := s.Deadline.Sub(t0); got != TurnTime+showDeal {
		t.Fatalf("the first bet has %v", got)
	}
	r := rng(12)
	now := t0
	kinds := map[string]bool{}
	for s.Phase != PhaseOver && s.Round < 3 {
		now = now.Add(time.Second)
		if err := Apply(s, s.Current(), *BotAction(s, s.Current()), now, r); err != nil {
			t.Fatal(err)
		}
		want := TurnTime
		for _, e := range s.Events {
			kinds[e.Type] = true
			switch e.Type {
			case "turn":
				want += showTurn
			case "round":
				want += showRound + showRoundMore // five players: one over four
			case "deal":
				want += showDeal
			}
		}
		if got := s.Deadline.Sub(now); got != want {
			t.Fatalf("after %+v the next player has %v, want %v", s.Events, got, want)
		}
	}
	if !kinds["turn"] || !kinds["round"] || !kinds["deal"] {
		t.Fatalf("events seen: %v", kinds)
	}
}

// A bot bets what its cards should take: all with the best hand, nothing with the worst, and
// only the round's share of a hand that is longer than the round.
func TestBotBet(t *testing.T) {
	s := start(t, 4, 13)
	s.Vira = card("7", 0)
	p := s.seat("ana")
	bet := func(cards ...int) int {
		p.Cards = cards
		return BotAction(s, "ana").Bet
	}
	if got := bet(card("Q", 0), card("Q", 1), card("Q", 2), card("Q", 3), card("3", 3)); got != 5 {
		t.Errorf("with the five best cards the bot bets %d", got)
	}
	if got := bet(card("4", 0), card("4", 1), card("4", 2), card("5", 0), card("5", 1)); got != 0 {
		t.Errorf("with the worst cards the bot bets %d", got)
	}
	s.Turns, s.TurnsLeft = 2, 2
	if got := bet(card("Q", 2), card("Q", 3), card("4", 0), card("4", 1)); got != 1 {
		t.Errorf("with two sure cards of four, in a round of two turns, the bot bets %d", got)
	}
}

// Whole matches played by the bots always end, with one winner or a tie of the last ones.
func TestBotsFinishMatches(t *testing.T) {
	for n := MinPlayers; n <= MaxPlayers; n++ {
		for seed := uint64(1); seed <= 40; seed++ {
			s := start(t, n, seed)
			r := rng(seed * 31)
			now := t0
			for step := 0; s.Phase != PhaseOver; step++ {
				if step > 5000 {
					t.Fatalf("%d players, seed %d: no end", n, seed)
				}
				who := s.Current()
				a := BotAction(s, who)
				if a == nil {
					t.Fatalf("%d players, seed %d: the bot %s has nothing to do in %s", n, seed, who, s.Phase)
				}
				now = now.Add(time.Second)
				if err := Apply(s, who, *a, now, r); err != nil {
					t.Fatalf("%d players, seed %d: %s %+v: %v", n, seed, who, *a, err)
				}
				for _, p := range s.Players {
					if p.Lives < 0 || p.Lives > StartCards || len(p.Cards) > p.Lives {
						t.Fatalf("seat out of bounds: %+v", p)
					}
				}
			}
			if len(s.Winners) == 0 {
				t.Fatalf("%d players, seed %d: nobody won", n, seed)
			}
			o := s.Outcome()
			if o == nil || !o.Ranked || len(o.Results) != n || o.Summary == "" {
				t.Fatalf("outcome: %+v", o)
			}
			firsts := 0
			for _, res := range o.Results {
				if res.Won != (res.Place == 1) || res.Place < 1 || res.Place > n {
					t.Fatalf("result %+v", res)
				}
				if res.Won {
					firsts++
				}
			}
			if firsts != len(s.Winners) {
				t.Fatalf("winners %v, first places %d", s.Winners, firsts)
			}
		}
	}
}

func TestViewHidesOtherHands(t *testing.T) {
	s := start(t, 3, 8)
	v := ViewFor(s, "bia", t0)
	if !slices.Equal(v.Hand, s.seat("bia").Cards) || len(v.Options) != 0 {
		t.Fatalf("bia's view: hand %v, options %v", v.Hand, v.Options)
	}
	for _, p := range v.Players {
		if p.Cards != StartCards {
			t.Errorf("%s shows %d cards", p.ID, p.Cards)
		}
	}
	if got := ViewFor(s, "ana", t0).Options; len(got) != 6 {
		t.Errorf("ana is to bet and sees options %v", got)
	}
	if got := ViewFor(s, "someone", t0).Hand; len(got) != 0 {
		t.Errorf("a stranger sees a hand: %v", got)
	}
}

func TestGlanceWaitsOnTheCurrentPlayer(t *testing.T) {
	s := start(t, 3, 9)
	g := s.Glance()
	if len(g.Waiting) != 1 || g.Waiting["ana"] == "" || !g.EndsAt.Equal(s.Deadline) || len(g.Shared) != 2 {
		t.Fatalf("glance: %+v", g)
	}
	s.Phase, s.Winners = PhaseOver, []string{"ana"}
	if g := s.Glance(); len(g.Waiting) != 0 || g.Progress != 1 {
		t.Fatalf("glance when over: %+v", g)
	}
}

func TestAchievementsAreUnique(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range achievements {
		if seen[a.ID] || a.Name == "" || a.Description == "" {
			t.Errorf("achievement %+v", a)
		}
		seen[a.ID] = true
	}
	p := &Seat{Lives: StartCards, Hits: 5, Zap: true}
	if got := p.earned(true); !slices.Equal(got, []string{achHits, achFull, achZap}) {
		t.Errorf("earned: %v", got)
	}
	if got := (&Seat{Lives: 1, Sweep: true}).earned(true); !slices.Equal(got, []string{achLast, achSweep}) {
		t.Errorf("earned: %v", got)
	}
}
