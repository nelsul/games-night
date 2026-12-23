package manaux

import (
	"slices"
	"testing"
)

// owns hands spaces to a player, as if bought.
func owns(s *State, id string, spaces ...int) {
	for _, i := range spaces {
		s.Owner[i] = id
	}
}

// Missing one space of Norte that p1 has, the bot offers money for it on its turn, and
// a bot on the other side takes a fair price.
func TestBotsBuyTheSpaceThatCompletesTheirGroup(t *testing.T) {
	s := started(t, 3)
	s.Round = 3
	owns(s, "p0", 6, 8) // Cidade Nova, Santa Etelvina
	owns(s, "p1", 9)    // Monte das Oliveiras
	a := BotAction(s, "p0", rng(1))
	if a == nil || a.Type != "offer" || a.To != "p1" || !slices.Equal(a.GetSpaces, []int{9}) || a.GiveMoney <= Board[9].Price {
		t.Fatalf("offer %+v", a)
	}
	must(t, s, "p0", *a)
	if b := BotAction(s, "p1", rng(1)); b == nil || b.Type != "accept" {
		t.Fatalf("p1 answered %+v to %+v", b, s.Trade)
	}
	must(t, s, "p1", Action{Type: "accept"})
	if !s.OwnsGroup("p0", 1) {
		t.Fatal("p0 still misses Norte")
	}
	// The same offer isn't made again right away.
	s.Owner[9] = "p1"
	if a := BotAction(s, "p0", rng(1)); a != nil && a.Type == "offer" && a.To == "p1" && slices.Contains(a.GetSpaces, 9) {
		t.Fatalf("asked again: %+v", a)
	}
}

// Each missing what the other has: a swap completes both groups.
func TestBotsSwapToCompleteBothGroups(t *testing.T) {
	s := started(t, 3)
	s.Round = 3
	owns(s, "p0", 6, 8, 1) // most of Norte, half of Leste
	owns(s, "p1", 9, 3)    // the rest of Norte, the other half of Leste
	a := BotAction(s, "p0", rng(1))
	if a == nil || a.Type != "offer" || !slices.Equal(a.GetSpaces, []int{9}) || !slices.Equal(a.GiveSpaces, []int{1}) {
		t.Fatalf("offer %+v", a)
	}
	must(t, s, "p0", *a)
	must(t, s, "p1", *BotAction(s, "p1", rng(1)))
	if !s.OwnsGroup("p0", 1) || !s.OwnsGroup("p1", 0) {
		t.Fatalf("owners %v", s.Owner[:10])
	}
}

// Nobody hands the leader a group for its price: it has to pay a lot more.
func TestBotsMakeTheLeaderPay(t *testing.T) {
	s := started(t, 3)
	owns(s, "p0", 6, 8)
	owns(s, "p1", 9)
	s.Players[0].Cash += 2000 * K // p0 leads by far
	cheap := &Trade{From: "p0", To: "p1", GiveMoney: 150 * K, GiveSpaces: []int{}, GetSpaces: []int{9}}
	if botAccepts(s, &s.Players[1], cheap) {
		t.Fatal("sold the leader a group for little more than the price")
	}
	rich := &Trade{From: "p0", To: "p1", GiveMoney: 600 * K, GiveSpaces: []int{}, GetSpaces: []int{9}}
	if !botAccepts(s, &s.Players[1], rich) {
		t.Fatal("refused a price that covers the group")
	}
}

// An offer nobody answered for a whole round is taken back on the bot's turn.
func TestBotsTakeBackUnansweredOffers(t *testing.T) {
	s := started(t, 3)
	s.Round = 3
	owns(s, "p0", 6, 8)
	owns(s, "p1", 9)
	must(t, s, "p0", Action{Type: "offer", To: "p2", GiveMoney: 10 * K})
	if a := BotAction(s, "p0", rng(1)); a != nil && a.Type == "cancel" {
		t.Fatal("cancelled in the same round")
	}
	s.Round = 4
	if a := BotAction(s, "p0", rng(1)); a == nil || a.Type != "cancel" {
		t.Fatalf("next round: %+v", a)
	}
}

// A bot stretches its cash for the space that completes its group, and otherwise leaves
// what it can't comfortably pay for with the bank.
func TestBotsStretchForTheirGroup(t *testing.T) {
	s := started(t, 3)
	owns(s, "p0", 6, 8)
	s.Players[0].Cash = Board[9].Price + 20*K
	landOn(s, 9)
	if a := BotAction(s, "p0", rng(1)); a == nil || a.Type != "buy" {
		t.Fatalf("for its group: %+v", a)
	}
	s = started(t, 3)
	s.Players[0].Cash = Board[39].Price + 20*K
	landOn(s, 39)
	if a := BotAction(s, "p0", rng(1)); a == nil || a.Type != "skip" {
		t.Fatalf("too dear: %+v", a)
	}
}

// With few rounds left a dear group never pays back what closing it costs: bots leave it,
// and still trade for the cheap ones.
func TestBotsDontRuinThemselvesForDearGroupsLate(t *testing.T) {
	offerFor := func(round int, mine []int, theirs int) *Action {
		s := started(t, 3)
		s.Round = round
		owns(s, "p0", mine...)
		owns(s, "p1", theirs)
		if a := botOffer(s, &s.Players[0]); a != nil && slices.Contains(a.GetSpaces, theirs) {
			return a
		}
		return nil
	}
	luxo, norte := []int{37}, []int{6, 8}
	if offerFor(3, luxo, 39) == nil {
		t.Fatal("early, with cash, Luxo is worth an offer")
	}
	if a := offerFor(12, luxo, 39); a != nil {
		t.Fatalf("8 rounds to go: %+v", a)
	}
	if offerFor(12, norte, 9) == nil {
		t.Fatal("cheap groups are still worth it late")
	}
}

// Constructions on a group are one step: the bot goes on until it moves to something else.
func TestBotsBuildAGroupInOneStep(t *testing.T) {
	s := started(t, 3)
	owns(s, "p0", 1, 3)
	a := BotAction(s, "p0", rng(1))
	n := 0
	for ; a != nil; n++ {
		must(t, s, "p0", *a)
		a = sameGroupBuild(s, "p0", *a, rng(1))
	}
	if n < 2 || s.Level[1] == 0 || s.Level[3] == 0 {
		t.Fatalf("%d constructions, levels %d and %d", n, s.Level[1], s.Level[3])
	}
}
