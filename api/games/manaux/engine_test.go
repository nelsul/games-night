package manaux

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 1, 21, 0, 0, 0, time.UTC)

func rng(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, seed)) }

func players(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("p%d", i)
	}
	return out
}

// started is a match with characters picked, p0 to play.
func started(t *testing.T, n int) *State {
	t.Helper()
	s, err := Setup(players(n), 20, rng(1), t0)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range s.Players {
		must(t, s, p.ID, Action{Type: "pick", Char: Characters[i]})
	}
	s.Turn, s.First = 0, 0
	s.beginTurn()
	return s
}

func must(t *testing.T, s *State, p string, a Action) {
	t.Helper()
	if err := Apply(s, p, a, rng(7)); err != nil {
		t.Fatalf("%s %+v: %v", p, a, err)
	}
}

func mustFail(t *testing.T, s *State, p string, a Action) {
	t.Helper()
	before, _ := json.Marshal(s)
	if err := Apply(s, p, a, rng(7)); err == nil {
		t.Fatalf("%s %+v: expected an error", p, a)
	}
	after, _ := json.Marshal(s)
	if string(before) != string(after) {
		t.Fatalf("%s %+v: a refused action changed the state", p, a)
	}
}

// landOn puts the current player on space i as if they rolled there (dice 2+3).
func landOn(s *State, i int) {
	s.Dice = [2]int{2, 3}
	s.cur().At = i
	s.Phase = PhaseRoll
	s.land(5)
}

func TestBoardIsTheClassicShape(t *testing.T) {
	if len(Board) != 40 {
		t.Fatalf("%d spaces", len(Board))
	}
	kinds := map[string]int{}
	groups := map[int]int{}
	for _, sp := range Board {
		kinds[sp.Kind]++
		if sp.Kind == KindProp {
			groups[sp.Group]++
			if len(sp.Rent) != MaxLevel+1 || sp.Price == 0 {
				t.Errorf("%s: price %d, rents %v", sp.Name, sp.Price, sp.Rent)
			}
		}
	}
	if kinds[KindProp] != 22 || kinds[KindBoat] != 4 || kinds[KindInst] != 2 || kinds[KindCard] != 6 {
		t.Fatalf("kinds: %v", kinds)
	}
	for g := range Groups {
		if groups[g] < 2 || groups[g] > 3 {
			t.Errorf("group %d has %d neighborhoods", g, groups[g])
		}
	}
	if Board[SpaceJail].Kind != KindJail || Board[SpaceGo].Kind != KindGoJail || Board[SpacePot].Kind != KindPot {
		t.Fatal("corners")
	}
	for _, c := range Cards {
		if c.Title == "" || c.Text == "" {
			t.Errorf("%s has no text", c.ID)
		}
	}
}

func TestEveryonePicksADifferentCharacterFirst(t *testing.T) {
	s, _ := Setup(players(3), 20, rng(2), t0)
	mustFail(t, s, "p0", Action{Type: "roll"})
	must(t, s, "p0", Action{Type: "pick", Char: "boto"})
	mustFail(t, s, "p1", Action{Type: "pick", Char: "boto"})
	mustFail(t, s, "p1", Action{Type: "pick", Char: "dragao"})
	must(t, s, "p1", Action{Type: "pick", Char: "sauim"})
	if s.Phase != PhasePick {
		t.Fatal("started before everyone picked")
	}
	must(t, s, "p2", Action{Type: "pick", Char: "onca"})
	if s.Phase != PhaseRoll {
		t.Fatalf("phase %s", s.Phase)
	}
	if _, err := Setup(players(7), 20, rng(1), t0); err == nil {
		t.Fatal("7 players accepted")
	}
}

func TestBuyOrAuction(t *testing.T) {
	s := started(t, 3)
	landOn(s, 1) // Jorge Teixeira, R$ 60
	if s.Phase != PhaseBuy || s.Pending != 1 {
		t.Fatalf("phase %s pending %d", s.Phase, s.Pending)
	}
	mustFail(t, s, "p1", Action{Type: "buy"})
	must(t, s, "p0", Action{Type: "buy"})
	if s.Owner[1] != "p0" || s.Players[0].Cash != StartCash-60*K || s.Phase != PhaseDone {
		t.Fatalf("owner %q cash %d phase %s", s.Owner[1], s.Players[0].Cash, s.Phase)
	}

	landOn(s, 3) // Zumbi: decline, everyone bids
	must(t, s, "p0", Action{Type: "decline"})
	if s.Phase != PhaseAuction {
		t.Fatal("no auction")
	}
	mustFail(t, s, "p1", Action{Type: "bid", Amount: 5 * K})
	must(t, s, "p1", Action{Type: "bid", Amount: 10 * K})
	mustFail(t, s, "p1", Action{Type: "pass"})                // winning bidder can't pass
	mustFail(t, s, "p2", Action{Type: "bid", Amount: 15 * K}) // must raise by R$ 10
	must(t, s, "p2", Action{Type: "bid", Amount: 30 * K})
	must(t, s, "p0", Action{Type: "pass"})
	must(t, s, "p1", Action{Type: "pass"})
	if s.Owner[3] != "p2" || s.Players[2].Cash != StartCash-30*K || s.Phase != PhaseDone || s.Auction != nil {
		t.Fatalf("owner %q cash %d phase %s", s.Owner[3], s.Players[2].Cash, s.Phase)
	}
}

// Landing on a space for sale, the player may also just leave it: no purchase, no
// auction, and the next one to land there gets the same choice.
func TestLeaveTheSpaceWithTheBank(t *testing.T) {
	s := started(t, 3)
	landOn(s, 1)
	mustFail(t, s, "p1", Action{Type: "skip"})
	must(t, s, "p0", Action{Type: "skip"})
	if s.Owner[1] != "" || s.Auction != nil || s.Phase != PhaseDone || s.Players[0].Cash != StartCash {
		t.Fatalf("owner %q auction %v phase %s cash %d", s.Owner[1], s.Auction, s.Phase, s.Players[0].Cash)
	}
	if last := s.Events[len(s.Events)-1]; last.Type != "skip" || last.Space != 1 || last.Player != "p0" {
		t.Fatalf("last event %+v", last)
	}
	mustFail(t, s, "p0", Action{Type: "skip"}) // nothing pending any more
	mustFail(t, s, "p0", Action{Type: "buy"})
}

func TestAuctionNobodyWants(t *testing.T) {
	s := started(t, 2)
	landOn(s, 39)
	must(t, s, "p0", Action{Type: "decline"})
	must(t, s, "p0", Action{Type: "pass"})
	must(t, s, "p1", Action{Type: "pass"})
	if s.Owner[39] != "" || s.Phase != PhaseDone {
		t.Fatal("an unsold space should stay with the bank")
	}
}

func TestRentDoublesOnFullGroupAndGrowsWithBuildings(t *testing.T) {
	s := started(t, 3)
	s.Owner[1], s.Owner[3] = "p1", "p1"
	s.Players[1].Cash = 1000 * K
	s.Players[2].Cash = 1000 * K // p0 is in the middle of the ranking: no half rent
	if r := s.Rent(3, "p0", 7); r != 8*K {
		t.Fatalf("full group, no building: %d, want 8", r)
	}
	s.Level[3] = 2
	if r := s.Rent(3, "p0", 7); r != 60*K {
		t.Fatalf("casa: %d, want 60", r)
	}
	s.Mortgaged[1] = true
	if r := s.Rent(1, "p0", 7); r != 0 {
		t.Fatal("mortgaged spaces don't charge rent")
	}
}

func TestRiverChangesRent(t *testing.T) {
	s := started(t, 3)
	s.Owner[11] = "p1" // Educandos, riverside, rent 10
	s.Owner[5] = "p1"  // Balsa, rent 25
	s.Players[2].Cash = 900 * K
	if !s.Cheia() {
		t.Fatal("round 1 is cheia")
	}
	if a, b := s.Rent(11, "p0", 0), s.Rent(5, "p0", 0); a != 5*K || b != 50*K {
		t.Fatalf("cheia: riverside %d (want 5), boat %d (want 50)", a, b)
	}
	s.Round = 4
	if s.Cheia() {
		t.Fatal("round 4 is vazante")
	}
	if a, b := s.Rent(11, "p0", 0), s.Rent(5, "p0", 0); a != 20*K || b != 12500 {
		t.Fatalf("vazante: riverside %d (want 20), boat %d (want 12)", a, b)
	}
	s.RiverFlip = true
	if !s.Cheia() {
		t.Fatal("the rain card flips the river")
	}
}

func TestLastPaysHalfToTheLeader(t *testing.T) {
	s := started(t, 3)
	s.Owner[39] = "p1"
	s.Players[1].Cash = 3000 * K // leader
	s.Players[0].Cash = 100 * K  // last
	if r := s.Rent(39, "p0", 0); r != 25*K {
		t.Fatalf("last to leader: %d, want 25", r)
	}
	if r := s.Rent(39, "p2", 0); r != 50*K {
		t.Fatalf("middle to leader: %d, want 50", r)
	}
}

func TestBehindGetsMoreAtTheStartAndChoosesCards(t *testing.T) {
	s := started(t, 2)
	s.Players[1].Cash = 3000 * K
	s.cur().At = 38
	s.Phase = PhaseRoll
	s.move(4, 4) // passes the start onto Conversa de Feira (2)
	if s.Players[0].Cash != StartCash+PassStartUp && s.Phase != PhaseCard {
		t.Fatalf("cash %d", s.Players[0].Cash)
	}
	if s.Phase != PhaseCard || len(s.Choice) != 2 {
		t.Fatalf("behind should choose a card: phase %s", s.Phase)
	}
	if v := ViewFor(s, "p1"); v.Choice != nil {
		t.Fatal("the other player sees the cards")
	}
	mustFail(t, s, "p0", Action{Type: "choose", Index: 2})
	must(t, s, "p0", Action{Type: "choose", Index: 0})
	if s.Phase == PhaseCard || len(s.Choice) != 0 {
		t.Fatal("still choosing")
	}
	if n := len(s.Decks[DeckFeira]) + len(s.Players[0].Hand); n != 10 && s.Phase != PhaseDebt {
		t.Fatalf("feira deck lost a card: %d", n)
	}

	// The leader just draws.
	s2 := started(t, 2)
	s2.Players[0].Cash = 3000 * K
	s2.cur().At = 38
	s2.Phase = PhaseRoll
	s2.move(4, 4)
	if s2.Players[0].Cash < 3000+PassStart-200 || s2.Phase == PhaseCard {
		t.Fatalf("leader: phase %s", s2.Phase)
	}
}

func TestJail(t *testing.T) {
	s := started(t, 2)
	landOn(s, SpaceGo)
	if !s.cur().InJail || s.cur().At != SpaceJail || s.Phase != PhaseDone {
		t.Fatal("bus should send to the Djalma")
	}
	must(t, s, "p0", Action{Type: "end"})
	must(t, s, "p1", Action{Type: "end"}.withPhase(s))
	// p0 in jail: can pay R$ 50 to the pot.
	if s.Players[s.Turn].ID != "p0" || s.Phase != PhaseRoll {
		t.Fatalf("turn %d phase %s", s.Turn, s.Phase)
	}
	must(t, s, "p0", Action{Type: "pay_jail"})
	if s.cur().InJail || s.Pot != JailFine {
		t.Fatalf("jail %v pot %d", s.cur().InJail, s.Pot)
	}
	// Habeas corpus gets you out for free.
	s.cur().InJail = true
	s.cur().Hand = []string{"habeas"}
	s.Decks[DeckFeira] = slices.DeleteFunc(s.Decks[DeckFeira], func(c string) bool { return c == "habeas" })
	must(t, s, "p0", Action{Type: "play", Card: "habeas"})
	if s.cur().InJail || len(s.cur().Hand) != 0 || !slices.Contains(s.Decks[DeckFeira], "habeas") {
		t.Fatal("habeas")
	}
}

// withPhase lets a test end the other player's turn whatever they rolled.
func (a Action) withPhase(s *State) Action {
	s.Phase = PhaseDone
	return a
}

func TestThreeTriesThenPayAndMove(t *testing.T) {
	s := started(t, 2)
	p := s.cur()
	p.InJail, p.At, p.JailTries = true, SpaceJail, 2
	for seed := uint64(1); ; seed++ {
		r := rng(seed)
		a, b := r.IntN(6)+1, r.IntN(6)+1
		if a != b {
			if err := Apply(s, "p0", Action{Type: "roll"}, rng(seed)); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if p.InJail || p.At == SpaceJail {
		t.Fatalf("after the third try the player pays and moves: jail %v at %d", p.InJail, p.At)
	}
	if s.Pot < JailFine {
		t.Fatalf("pot %d", s.Pot)
	}
}

func TestBuildEvenlyAndOnlyOnFullGroups(t *testing.T) {
	s := started(t, 2)
	s.Owner[1] = "p0"
	mustFail(t, s, "p0", Action{Type: "build", Space: 1})
	s.Owner[3] = "p0"
	must(t, s, "p0", Action{Type: "build", Space: 1})
	mustFail(t, s, "p0", Action{Type: "build", Space: 1}) // the other one first
	must(t, s, "p0", Action{Type: "build", Space: 3})
	must(t, s, "p0", Action{Type: "build", Space: 1})
	if s.Level[1] != 2 || s.Level[3] != 1 || s.Players[0].Cash != StartCash-150*K {
		t.Fatalf("levels %d %d cash %d", s.Level[1], s.Level[3], s.Players[0].Cash)
	}
	mustFail(t, s, "p0", Action{Type: "mortgage", Space: 3}) // buildings in the group
	mustFail(t, s, "p0", Action{Type: "sell", Space: 3})     // sell the taller one first
	must(t, s, "p0", Action{Type: "sell", Space: 1})
	if s.Players[0].Cash != StartCash-150*K+25*K {
		t.Fatalf("sell refunds half: %d", s.Players[0].Cash)
	}
	mustFail(t, s, "p1", Action{Type: "build", Space: 1})
}

func TestZonaFrancaHalvesBuildingAndHelpsBeginners(t *testing.T) {
	s := started(t, 2)
	landOn(s, 38)
	if !s.Discount || s.Players[0].Cash != StartCash+ZFIncentive {
		t.Fatalf("discount %v cash %d", s.Discount, s.Players[0].Cash)
	}
	s.Owner[1], s.Owner[3] = "p0", "p0"
	must(t, s, "p0", Action{Type: "build", Space: 1})
	if s.Players[0].Cash != StartCash+ZFIncentive-25*K {
		t.Fatalf("half price: %d", s.Players[0].Cash)
	}
	must(t, s, "p0", Action{Type: "end"})
	if s.Discount {
		t.Fatal("discount lasts one turn")
	}
}

func TestMortgage(t *testing.T) {
	s := started(t, 2)
	s.Owner[39] = "p0"
	must(t, s, "p0", Action{Type: "mortgage", Space: 39})
	if !s.Mortgaged[39] || s.Players[0].Cash != StartCash+200*K {
		t.Fatal("mortgage pays half")
	}
	must(t, s, "p0", Action{Type: "unmortgage", Space: 39})
	if s.Mortgaged[39] || s.Players[0].Cash != StartCash+200*K-220*K {
		t.Fatalf("unmortgage costs half plus 10%%: %d", s.Players[0].Cash)
	}
}

func TestIPTUIsTenPercentOfEverything(t *testing.T) {
	s := started(t, 2)
	s.Owner[39] = "p0" // worth 1500 + 400
	landOn(s, 4)
	if s.Players[0].Cash != StartCash-190*K || s.Pot != 190*K {
		t.Fatalf("cash %d pot %d", s.Players[0].Cash, s.Pot)
	}
	// Banho no Igarapé takes the pot.
	landOn(s, SpacePot)
	if s.Pot != 0 || s.Players[0].Cash != StartCash {
		t.Fatalf("pot %d cash %d", s.Pot, s.Players[0].Cash)
	}
}

func TestDebtThenPayOrBankrupt(t *testing.T) {
	s := started(t, 3)
	s.Owner[39], s.Level[39] = "p1", 4
	s.Owner[37] = "p1"
	s.Owner[1] = "p0"
	s.Players[0].Cash = 100 * K
	landOn(s, 39)
	if s.Phase != PhaseDebt || s.Debt.Amount != 1000*K { // 2000, halved: last pays the leader
		t.Fatalf("phase %s debt %+v", s.Phase, s.Debt)
	}
	mustFail(t, s, "p0", Action{Type: "pay"})
	mustFail(t, s, "p0", Action{Type: "end"})
	must(t, s, "p0", Action{Type: "mortgage", Space: 1})
	must(t, s, "p0", Action{Type: "bankrupt"})
	if !s.Players[0].Out || s.Owner[1] != "p1" || s.Players[1].Cash != StartCash+130*K {
		t.Fatalf("out %v owner %q cash %d", s.Players[0].Out, s.Owner[1], s.Players[1].Cash)
	}
	if s.Players[s.Turn].ID != "p1" || s.Phase != PhaseRoll {
		t.Fatalf("turn %d phase %s", s.Turn, s.Phase)
	}
	mustFail(t, s, "p0", Action{Type: "roll"})
}

func TestTrades(t *testing.T) {
	s := started(t, 3)
	s.Owner[1], s.Owner[3] = "p0", "p1"
	mustFail(t, s, "p0", Action{Type: "offer", To: "p1", GiveSpaces: []int{3}})
	mustFail(t, s, "p0", Action{Type: "offer", To: "p1", GiveMoney: 99999 * K})
	must(t, s, "p2", Action{Type: "offer", To: "p1", GiveMoney: 50 * K, GetSpaces: []int{3}})
	mustFail(t, s, "p0", Action{Type: "offer", To: "p1", GiveMoney: 10 * K}) // one at a time
	mustFail(t, s, "p0", Action{Type: "accept"})
	must(t, s, "p1", Action{Type: "reject"})
	must(t, s, "p0", Action{Type: "offer", To: "p1", GiveMoney: 80 * K, GetSpaces: []int{3}})
	must(t, s, "p1", Action{Type: "accept"})
	if s.Owner[3] != "p0" || s.Players[0].Cash != StartCash-80*K || s.Players[1].Cash != StartCash+80*K {
		t.Fatal("trade not applied")
	}
	s.Level[3], s.Level[1] = 1, 0
	mustFail(t, s, "p0", Action{Type: "offer", To: "p2", GiveSpaces: []int{1}}) // group has buildings
}

func TestKeptCards(t *testing.T) {
	s := started(t, 3)
	p := s.cur()
	p.Hand = []string{"embargo", "promo", "catraia"}
	for _, d := range []string{DeckPorto, DeckEdital} {
		s.Decks[d] = slices.DeleteFunc(s.Decks[d], func(c string) bool { return slices.Contains(p.Hand, c) })
	}
	s.Owner[37], s.Owner[39] = "p1", "p1"
	mustFail(t, s, "p0", Action{Type: "play", Card: "embargo", Group: 0}) // nobody else owns there
	must(t, s, "p0", Action{Type: "play", Card: "embargo", Group: 7})
	if r := s.Rent(39, "p2", 0); r != 0 {
		t.Fatalf("embargoed rent %d", r)
	}
	must(t, s, "p0", Action{Type: "play", Card: "promo"})
	if !s.Discount {
		t.Fatal("promo")
	}
	must(t, s, "p0", Action{Type: "play", Card: "catraia"})
	if p.At != 5 || s.Phase != PhaseBuy {
		t.Fatalf("catraia goes to the next transport: at %d phase %s", p.At, s.Phase)
	}
	must(t, s, "p0", Action{Type: "buy"})
	must(t, s, "p0", Action{Type: "end"})
	// The embargo lasts until p0's next turn.
	for s.Players[s.Turn].ID != "p0" {
		s.Phase = PhaseDone
		must(t, s, s.Players[s.Turn].ID, Action{Type: "end"})
	}
	if s.Embargo != nil {
		t.Fatal("embargo should end when its player's turn comes back")
	}
}

func TestLeiDeInformatica(t *testing.T) {
	s := started(t, 2)
	s.Owner[12], s.Owner[28] = "p1", "p1"
	s.Players[0].Cash = 5000 * K // not behind: draws one card
	before := s.Players[1].Cash
	landOn(s, 17)
	got := s.Players[1].Cash - before
	if got < 2*EditalBonus {
		t.Fatalf("institute owner got %d", got)
	}
}

func TestRoundsEndTheMatch(t *testing.T) {
	s := started(t, 2)
	s.MaxRounds = 1
	s.Players[1].Cash = 9000 * K
	s.Phase = PhaseDone
	must(t, s, "p0", Action{Type: "end"})
	s.Phase = PhaseDone
	must(t, s, "p1", Action{Type: "end"})
	if s.Phase != PhaseOver || s.Winner != "p1" {
		t.Fatalf("phase %s winner %s", s.Phase, s.Winner)
	}
	mustFail(t, s, "p0", Action{Type: "roll"})
}

func TestDoublesRollAgainAndThreeSendToJail(t *testing.T) {
	s := started(t, 2)
	s.Doubles = 2
	for seed := uint64(1); ; seed++ {
		r := rng(seed)
		if a, b := r.IntN(6)+1, r.IntN(6)+1; a == b {
			if err := Apply(s, "p0", Action{Type: "roll"}, rng(seed)); err != nil {
				t.Fatal(err)
			}
			break
		}
	}
	if !s.cur().InJail {
		t.Fatal("third double goes to the Djalma")
	}
}

// Bots play whole matches without breaking a rule, and every match ends.
func TestBotsPlayWholeMatches(t *testing.T) {
	for seed := uint64(1); seed <= 30; seed++ {
		n := 2 + int(seed%5)
		s, err := Setup(players(n), RoundChoices[seed%3], rng(seed), t0)
		if err != nil {
			t.Fatal(err)
		}
		r := rng(seed * 31)
		ids := players(n)
		for step := 0; s.Phase != PhaseOver; step++ {
			if step > 40000 {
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
			total := s.Pot
			for _, p := range s.Players {
				if p.Cash < 0 {
					t.Fatalf("seed %d: %s has negative cash", seed, p.ID)
				}
				total += p.Cash
			}
			_ = total
		}
		if s.Winner == "" {
			t.Fatalf("seed %d: no winner", seed)
		}
		v := ViewFor(s, ids[0])
		if _, err := json.Marshal(v); err != nil {
			t.Fatal(err)
		}
	}
}

func TestTiesAreNeitherBehindNorLeading(t *testing.T) {
	s := started(t, 4)
	for _, p := range s.Players {
		if s.Behind(p.ID) {
			t.Fatalf("%s is behind at the start", p.ID)
		}
	}
	if s.leader() != "" || s.last() != "" {
		t.Fatal("no leader or last while everyone ties")
	}
	s.Players[0].Cash, s.Players[1].Cash = 100*K, 200*K
	if !s.Behind("p0") || !s.Behind("p1") || s.Behind("p2") || s.last() != "p0" {
		t.Fatalf("with 4 players the two poorest are behind")
	}
	s.Owner[39] = "p2" // p2 leads alone
	if s.Rent(39, "p0", 0) != 25*K || s.Rent(39, "p1", 0) != 50*K {
		t.Fatal("only the last pays half to the leader")
	}
}

func TestReaisReadLikePeopleSayThem(t *testing.T) {
	for n, want := range map[int]string{60 * K: "R$ 60 mil", 1500 * K: "R$ 1,5 mi", 2000 * K: "R$ 2 mi", 12500: "R$ 12.500", 0: "R$ 0"} {
		if got := Reais(n); got != want {
			t.Errorf("Reais(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestTigrinhoPayouts(t *testing.T) {
	for _, c := range []struct {
		d    [3]int
		net  int
		kind string
	}{
		{[3]int{6, 6, 6}, 1000 * K, BetJackpot},
		{[3]int{2, 2, 2}, 500 * K, BetTriple},
		{[3]int{3, 5, 3}, 70 * K, BetPair},
		{[3]int{1, 4, 6}, -100 * K, BetLose},
	} {
		net, kind := TigrinhoPayout(c.d, 100*K)
		if net != c.net || kind != c.kind {
			t.Errorf("%v: %d %s, want %d %s", c.d, net, kind, c.net, c.kind)
		}
	}
	// On average the house wins (about 10% of every bet).
	total := 0
	for a := 1; a <= 6; a++ {
		for b := 1; b <= 6; b++ {
			for c := 1; c <= 6; c++ {
				n, _ := TigrinhoPayout([3]int{a, b, c}, 1000*K)
				total += n
			}
		}
	}
	if avg := total / 216; avg >= 0 || avg < -150*K {
		t.Fatalf("average result of a R$ 1 mi bet: %d", avg)
	}
}

func TestTigrinhoOncePerTurnBeforeRolling(t *testing.T) {
	s := started(t, 2)
	mustFail(t, s, "p1", Action{Type: "bet", Amount: 50 * K})
	mustFail(t, s, "p0", Action{Type: "bet", Amount: 5 * K})
	mustFail(t, s, "p0", Action{Type: "bet", Amount: StartCash + K})
	must(t, s, "p0", Action{Type: "bet", Amount: 50 * K})
	e := s.Events[len(s.Events)-1]
	if e.Type != "tigrinho" || len(e.Dice) != 3 || e.Stake != 50*K {
		t.Fatalf("event %+v", e)
	}
	if s.Players[0].Cash != StartCash+e.Amount {
		t.Fatalf("cash %d after %+v", s.Players[0].Cash, e)
	}
	if s.Pot != 0 {
		t.Fatalf("a lost bet goes to the bank, not the pot: %d", s.Pot)
	}
	mustFail(t, s, "p0", Action{Type: "bet", Amount: 10 * K})
	must(t, s, "p0", Action{Type: "roll"})
	s.Phase, s.Auction, s.Choice, s.Debt = PhaseDone, nil, nil, nil // whatever the roll did, end the turn
	mustFail(t, s, "p0", Action{Type: "bet", Amount: 10 * K})       // after rolling
	must(t, s, "p0", Action{Type: "end"})
	s.Phase = PhaseDone
	must(t, s, "p1", Action{Type: "end"})
	must(t, s, "p0", Action{Type: "bet", Amount: 10 * K}) // a new turn, a new bet
}

func TestCofrinhoGrowsAndLocksForTwoTurns(t *testing.T) {
	s := started(t, 2)
	mustFail(t, s, "p0", Action{Type: "deposit", Amount: 5 * K})
	mustFail(t, s, "p0", Action{Type: "withdraw"})
	must(t, s, "p0", Action{Type: "deposit", Amount: 400 * K})
	p := &s.Players[0]
	if p.Cash != StartCash-400*K || p.Cofre != 400*K || p.CofreLock != 2 || s.Worth("p0") != StartCash {
		t.Fatalf("cash %d cofre %d lock %d", p.Cash, p.Cofre, p.CofreLock)
	}
	mustFail(t, s, "p0", Action{Type: "withdraw"})
	next := func() {
		for k := 0; k < 2; k++ {
			s.Phase = PhaseDone
			must(t, s, s.Players[s.Turn].ID, Action{Type: "end"})
		}
	}
	next() // p0's next turn: +2%, one turn of lock left
	if p.Cofre != 408*K || p.CofreLock != 1 {
		t.Fatalf("after one turn: cofre %d lock %d", p.Cofre, p.CofreLock)
	}
	mustFail(t, s, "p0", Action{Type: "withdraw"})
	next()
	if p.Cofre != 416160 || p.CofreLock != 0 {
		t.Fatalf("after two turns: cofre %d lock %d", p.Cofre, p.CofreLock)
	}
	must(t, s, "p0", Action{Type: "withdraw", Amount: 16160})
	if p.Cofre != 400*K || p.Cash != StartCash-400*K+16160 {
		t.Fatalf("partial withdraw: cofre %d cash %d", p.Cofre, p.Cash)
	}
	must(t, s, "p0", Action{Type: "withdraw"})
	if p.Cofre != 0 || p.Cash != StartCash+16160 {
		t.Fatalf("withdraw all: cofre %d cash %d", p.Cofre, p.Cash)
	}
	mustFail(t, s, "p1", Action{Type: "deposit", Amount: 10 * K}) // not their turn
}

func TestLockedCofrinhoOpensForADebtWithAFee(t *testing.T) {
	setup := func(level int) *State {
		s := started(t, 3)
		s.Owner[39], s.Level[39] = "p1", level
		s.Players[1].Cash = 3000 * K
		must(t, s, "p0", Action{Type: "deposit", Amount: 1400 * K})
		landOn(s, 39)
		if s.Phase != PhaseDebt {
			t.Fatalf("phase %s", s.Phase)
		}
		return s
	}

	// Opening it early: the bank keeps 10%, the rest pays the rent.
	s := setup(2)
	mustFail(t, s, "p0", Action{Type: "bankrupt"}) // the cofrinho can still pay
	p := &s.Players[0]
	must(t, s, "p0", Action{Type: "withdraw"})
	if p.Cofre != 0 || p.Cash != 100*K+1260*K {
		t.Fatalf("early withdraw: cofre %d cash %d", p.Cofre, p.Cash)
	}
	must(t, s, "p0", Action{Type: "pay"})

	// Owing more than everything: the creditor gets the cash and the whole cofrinho.
	s = setup(4)
	before := s.Players[1].Cash
	must(t, s, "p0", Action{Type: "bankrupt"})
	if got := s.Players[1].Cash - before; got != 1500*K {
		t.Fatalf("creditor got %d, want the cash and the cofrinho", got)
	}

	// Outside a debt a locked cofrinho stays shut.
	s = started(t, 2)
	must(t, s, "p0", Action{Type: "deposit", Amount: 100 * K})
	mustFail(t, s, "p0", Action{Type: "withdraw"})
}

// The web keeps a copy of the static rules (board, cards...) instead of getting them
// with every view; this keeps the copy in sync. UPDATE=1 rewrites it.
func TestWebStaticCopy(t *testing.T) {
	path := filepath.Join("..", "..", "..", "web", "src", "lib", "games", "manaux", "static.json")
	if st := StaticData(); len(st.Board) != 40 || len(st.Cards) == 0 || st.Extras.CofreRate == 0 {
		t.Fatal("StaticData is incomplete")
	}
	want, err := json.MarshalIndent(StaticData(), "", "\t")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	if os.Getenv("UPDATE") != "" {
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatalf("%s is out of date: run UPDATE=1 go test ./games/manaux -run TestWebStaticCopy", path)
	}
}

func TestAuctionBidderKeepsTheBidsMoney(t *testing.T) {
	s := started(t, 3)
	landOn(s, 39)
	must(t, s, "p0", Action{Type: "decline"})
	must(t, s, "p1", Action{Type: "bid", Amount: 400 * K})
	// p1 can't give away the money of the bid while winning.
	mustFail(t, s, "p1", Action{Type: "offer", To: "p2", GiveMoney: 1200 * K})
	must(t, s, "p1", Action{Type: "offer", To: "p2", GiveMoney: 1100 * K})
	// A bid made against an old high bid is refused.
	old := 0
	mustFail(t, s, "p2", Action{Type: "bid", Amount: 410 * K, Over: &old})
	seen := 400 * K
	must(t, s, "p2", Action{Type: "bid", Amount: 410 * K, Over: &seen})
}

func TestDebtorOnlyTradesToRaiseMoney(t *testing.T) {
	s := started(t, 3)
	s.Owner[39], s.Level[39] = "p1", 4
	s.Owner[37] = "p1"
	s.Owner[1], s.Owner[3] = "p0", "p0"
	s.Players[0].Cash = 100 * K
	landOn(s, 39)
	if s.Phase != PhaseDebt {
		t.Fatalf("phase %s", s.Phase)
	}
	mustFail(t, s, "p0", Action{Type: "offer", To: "p2", GiveSpaces: []int{1, 3}})                // for nothing
	mustFail(t, s, "p0", Action{Type: "offer", To: "p2", GiveMoney: 50 * K, GetMoney: 200 * K})   // gives money
	mustFail(t, s, "p0", Action{Type: "offer", To: "p2", GiveSpaces: []int{1}, GetMoney: 20 * K}) // under half the price
	must(t, s, "p0", Action{Type: "offer", To: "p2", GiveSpaces: []int{1}, GetMoney: 30 * K})     // half the price is fine
}

func TestEmbargoEndsWhenItsPlayerGoesBankrupt(t *testing.T) {
	s := started(t, 3)
	s.Owner[37], s.Owner[39] = "p1", "p1"
	s.Embargo = &Embargo{Group: 7, By: "p0"}
	s.Players[0].Cash = 0
	s.Owner[38] = ""
	landOn(s, 4) // IPTU, can't pay
	must(t, s, "p0", Action{Type: "bankrupt"})
	if s.Embargo != nil {
		t.Fatal("the embargo should end with its player")
	}
}

func TestDiscountedBuildingsCountWhatTheyCost(t *testing.T) {
	s := started(t, 2)
	s.Owner[1], s.Owner[3] = "p0", "p0"
	s.Discount = true
	before := s.Worth("p0")
	must(t, s, "p0", Action{Type: "build", Space: 1})
	if got := s.Worth("p0"); got != before {
		t.Fatalf("building at half price: worth %d, want %d (cash out, construction in)", got, before)
	}
	cash := s.Players[0].Cash
	must(t, s, "p0", Action{Type: "sell", Space: 1})
	if got := s.Players[0].Cash - cash; got != 25*K/2 {
		t.Fatalf("selling refunds half of what was paid: %d", got)
	}
}

func TestBotsRejectATradeThatNoLongerWorks(t *testing.T) {
	s := started(t, 2)
	s.Owner[5] = "p1"
	must(t, s, "p0", Action{Type: "offer", To: "p1", GiveMoney: 900 * K, GetSpaces: []int{5}})
	must(t, s, "p0", Action{Type: "deposit", Amount: 1000 * K})
	a := BotAction(s, "p1", rng(3))
	if a == nil || a.Type != "reject" {
		t.Fatalf("bot should reject an offer the other side can't pay: %+v", a)
	}
}

// A match saved before Invested existed has no Invested at all: owning a boat or an
// institute must not crash the view.
func TestOldMatchWithoutInvested(t *testing.T) {
	s := started(t, 2)
	s.Invested = nil
	for i, sp := range Board {
		if sp.Kind == KindBoat || sp.Kind == KindInst {
			s.Owner[i] = "p0"
		}
	}
	s.Owner[1], s.Level[1] = "p0", 2
	want := s.Players[0].Cash + 2*Groups[Board[1].Group].Build + Board[1].Price
	for i, sp := range Board {
		if (sp.Kind == KindBoat || sp.Kind == KindInst) && s.Owner[i] == "p0" {
			want += sp.Price
		}
	}
	if got := s.Worth("p0"); got != want {
		t.Fatalf("worth %d, want %d", got, want)
	}
	ViewFor(s, "p0")
}

func TestTigrinhoBetIsAtMostATenthOfWorth(t *testing.T) {
	s := started(t, 2)
	mx := s.MaxBet(&s.Players[0])
	if mx != StartCash/10/(10*K)*(10*K) {
		t.Fatalf("max bet %d", mx)
	}
	mustFail(t, s, "p0", Action{Type: "bet", Amount: mx + 10*K})
	must(t, s, "p0", Action{Type: "bet", Amount: mx})
	if v := ViewFor(s, "p0"); v.Mine.MaxBet == 0 {
		t.Fatal("the view must tell the max bet")
	}
}

func TestOneEmbargoAtATime(t *testing.T) {
	s := started(t, 3)
	s.Owner[1], s.Owner[6] = "p1", "p2"
	s.Players[0].Hand = []string{"embargo", "embargo"}
	must(t, s, "p0", Action{Type: "play", Card: "embargo", Group: Board[1].Group})
	mustFail(t, s, "p0", Action{Type: "play", Card: "embargo", Group: Board[6].Group})
}

func TestNoBankruptcyWhileTheDebtCanBePaid(t *testing.T) {
	s := started(t, 2)
	s.Owner[39], s.Level[39] = "p1", 4
	s.Owner[37] = "p0" // worth half its price mortgaged
	s.Players[0].Cash = 0
	landOn(s, 39)
	if s.Phase != PhaseDebt {
		t.Fatalf("phase %s", s.Phase)
	}
	if got, want := s.Raisable(&s.Players[0]), Board[37].Price/2; got != want {
		t.Fatalf("raisable %d, want %d", got, want)
	}
	mustFail(t, s, "p0", Action{Type: "end"})
	must(t, s, "p0", Action{Type: "bankrupt"}) // half of Ponta Negra can't pay R$ 2 mi
}

func TestSocialRentIsNamedInTheLog(t *testing.T) {
	s := started(t, 3)
	s.Owner[39] = "p1"
	s.Players[1].Cash += 500 * K // leader
	s.Players[0].Cash -= 300 * K // last
	s.Players[2].Cash += 0
	landOn(s, 39)
	e := s.Events[len(s.Events)-1]
	if e.Type != "pay" || !strings.Contains(e.Text, "aluguel social") || e.Amount != s.Rent(39, "", 0)/2 {
		t.Fatalf("last event %+v", e)
	}
}

func TestRaiseMoneyWhileDecidingToBuy(t *testing.T) {
	s := started(t, 2)
	s.Owner[3] = "p0"
	landOn(s, 1)
	if s.Phase != PhaseBuy {
		t.Fatalf("phase %s", s.Phase)
	}
	must(t, s, "p0", Action{Type: "mortgage", Space: 3})
}
