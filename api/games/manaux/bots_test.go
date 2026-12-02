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

// In an auction, a space that completes the bot's group is worth more than its price.
func TestBotsBidMoreForTheirGroup(t *testing.T) {
	s := started(t, 3)
	owns(s, "p1", 6, 8)
	s.Auction = &Auction{Space: 9, Out: []string{}}
	s.Phase = PhaseAuction
	a := BotAction(s, "p1", rng(1))
	if a == nil || a.Type != "bid" || a.Amount <= Board[9].Price {
		t.Fatalf("bid %+v for a space worth %d", a, Board[9].Price)
	}
	other := BotAction(s, "p2", rng(1))
	if other == nil || (other.Type == "bid" && other.Amount >= a.Amount) {
		t.Fatalf("p2 %+v outbids the group owner %+v", other, a)
	}
}
