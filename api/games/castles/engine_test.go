package castles

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 5, 21, 0, 0, 0, time.UTC)

func players(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("p%d", i)
	}
	return out
}

func rng() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }

// setup deals a match with p0 to play first.
func setup(t *testing.T, n int, opts Options) *State {
	t.Helper()
	s, err := Setup(players(n), opts, rand.New(rand.NewPCG(7, 7)), t0)
	if err != nil {
		t.Fatal(err)
	}
	s.Turn = 0
	return s
}

// deal replaces p's castles with fresh cards of the given characters.
func deal(s *State, p string, roles ...Role) {
	s.Hands[p] = nil
	for _, r := range roles {
		s.Hands[p] = append(s.Hands[p], s.newCard(r))
	}
}

func must(t *testing.T, s *State, p string, a Action, now time.Time) {
	t.Helper()
	if err := Apply(s, p, a, now, rng()); err != nil {
		t.Fatalf("%s %+v: %v", p, a, err)
	}
}

func mustFail(t *testing.T, s *State, p string, a Action, now time.Time) {
	t.Helper()
	before, _ := json.Marshal(s)
	if err := Apply(s, p, a, now, rng()); err == nil {
		t.Fatalf("%s %+v: expected an error", p, a)
	}
	after, _ := json.Marshal(s)
	if string(before) != string(after) {
		t.Fatalf("%s %+v: a refused action changed the state", p, a)
	}
}

// passAll has everyone still waiting pass.
func passAll(t *testing.T, s *State) {
	t.Helper()
	for _, p := range s.Waiting() {
		must(t, s, p, Action{Type: "pass"}, t0)
	}
}

func cardOf(s *State, p string, r Role) int {
	return s.Hands[p][s.holds(p, r)].ID
}

func TestSetupDealsTheDeck(t *testing.T) {
	for n := MinPlayers; n <= MaxPlayers; n++ {
		s, err := Setup(players(n), DefaultOptions(), rand.New(rand.NewPCG(uint64(n), 1)), t0)
		if err != nil {
			t.Fatal(err)
		}
		total := len(s.Deck)
		count := map[Role]int{}
		for _, c := range s.Deck {
			count[c.Role]++
		}
		for _, p := range s.Players {
			if len(s.Hands[p]) != Castles || s.Coins[p] != 2 {
				t.Fatalf("%d players: %s got %v and %d coins", n, p, s.Hands[p], s.Coins[p])
			}
			total += len(s.Hands[p])
			for _, c := range s.Hands[p] {
				count[c.Role]++
			}
		}
		if total != 5*Copies(n) {
			t.Fatalf("%d players: %d cards in play", n, total)
		}
		for _, r := range Roles {
			if count[r] != Copies(n) {
				t.Fatalf("%d players: %d %s", n, count[r], r)
			}
		}
		if len(s.Deck) < 2 {
			t.Fatalf("%d players: the Herald needs 2 cards to draw", n)
		}
	}
	if Copies(5) != 3 || Copies(6) != 4 {
		t.Fatal("4 copies from 6 lords")
	}
}

func TestOptions(t *testing.T) {
	if err := DefaultOptions().CheckLobby(); err != nil {
		t.Fatal(err)
	}
	for _, o := range []Options{{StartCoins: 0, ReactSeconds: 20}, {StartCoins: 4}, {StartCoins: 2, ReactSeconds: 15}} {
		if o.CheckLobby() == nil {
			t.Fatalf("%+v should be refused", o)
		}
	}
	if _, err := Setup(players(2), DefaultOptions(), rng(), t0); err == nil {
		t.Fatal("2 lords is too few")
	}
	if _, err := Setup(players(8), DefaultOptions(), rng(), t0); err == nil {
		t.Fatal("8 lords is too many")
	}
	o := DefaultOptions()
	o.StartCoins = 3
	s := setup(t, 3, o)
	if s.Coins["p1"] != 3 {
		t.Fatal("start coins")
	}
}

func TestParseOptionsKeepsDefaults(t *testing.T) {
	o, err := parseOptions(json.RawMessage(`{"start_coins":1}`))
	if err != nil || o.StartCoins != 1 || !o.SiegeGuess || !o.ForcedSiege || !o.Tips || o.ReactSeconds != 20 {
		t.Fatalf("%+v %v", o, err)
	}
	o, _ = parseOptions(json.RawMessage(`{"siege_guess":false,"react_seconds":0}`))
	if o.SiegeGuess || o.ReactSeconds != 0 {
		t.Fatalf("%+v", o)
	}
	if _, err := New().CheckOptions(json.RawMessage(`{"react_seconds":7}`)); err == nil {
		t.Fatal("7 seconds is not a choice")
	}
}

func TestIncomeAndTurnOrder(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	mustFail(t, s, "p1", Action{Type: Income}, t0)
	must(t, s, "p0", Action{Type: Income}, t0)
	if s.Coins["p0"] != 3 || s.Current() != "p1" || s.Phase != PhaseTurn {
		t.Fatalf("coins %d, turn %s, phase %s", s.Coins["p0"], s.Current(), s.Phase)
	}
	mustFail(t, s, "p1", Action{Type: Income, Target: "p2"}, t0)
	mustFail(t, s, "p1", Action{Type: "dance"}, t0)
}

func TestTaxUnchallenged(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	must(t, s, "p0", Action{Type: Tax}, t0)
	if s.Phase != PhaseChallenge || !slices.Equal(s.Waiting(), []string{"p1", "p2"}) {
		t.Fatalf("phase %s waiting %v", s.Phase, s.Waiting())
	}
	mustFail(t, s, "p0", Action{Type: "pass"}, t0)
	passAll(t, s)
	if s.Coins["p0"] != 5 || s.Current() != "p1" {
		t.Fatalf("coins %d turn %s", s.Coins["p0"], s.Current())
	}
}

func TestChallengeCatchesABluff(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p0", Knight, Herald)
	must(t, s, "p0", Action{Type: Tax}, t0)
	must(t, s, "p1", Action{Type: "challenge"}, t0)
	if s.Phase != PhaseLose || s.Losses[0].Player != "p0" {
		t.Fatalf("phase %s losses %v", s.Phase, s.Losses)
	}
	mustFail(t, s, "p1", Action{Type: "lose", Card: s.Hands["p1"][0].ID}, t0)
	must(t, s, "p0", Action{Type: "lose", Card: cardOf(s, "p0", Herald)}, t0)
	if s.Coins["p0"] != 2 || s.Hidden("p0") != 1 || s.Current() != "p1" {
		t.Fatalf("coins %d standing %d turn %s", s.Coins["p0"], s.Hidden("p0"), s.Current())
	}
}

func TestChallengeLostSwapsTheProvenCard(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p0", Baron, Herald)
	deal(s, "p1", Guardian)
	must(t, s, "p0", Action{Type: Tax}, t0)
	must(t, s, "p1", Action{Type: "challenge"}, t0)
	// p1 had one castle: it falls at once and p1 is out; the tax goes through.
	if s.Alive("p1") || s.Coins["p0"] != 5 || s.Current() != "p2" {
		t.Fatalf("alive %v coins %d turn %s", s.Alive("p1"), s.Coins["p0"], s.Current())
	}
	// The Baron went back into the deck and p0 drew a card (maybe the same one).
	if len(s.Hands["p0"]) != 2 || s.Hidden("p0") != 2 {
		t.Fatal("the proven card is replaced")
	}
	ids := map[int]bool{}
	for _, p := range s.Players {
		for _, c := range s.Hands[p] {
			ids[c.ID] = true
		}
	}
	for _, c := range s.Deck {
		if ids[c.ID] {
			t.Fatal("a card is both in a hand and in the deck")
		}
		ids[c.ID] = true
	}
}

func TestAidBlockedByABaron(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	must(t, s, "p0", Action{Type: Aid}, t0)
	if s.Phase != PhaseBlock || len(s.Waiting()) != 2 {
		t.Fatalf("phase %s waiting %v", s.Phase, s.Waiting())
	}
	mustFail(t, s, "p1", Action{Type: "block", Claim: Guardian}, t0)
	must(t, s, "p1", Action{Type: "block", Claim: Baron}, t0)
	if s.Phase != PhaseBlockChallenge || !slices.Equal(s.Waiting(), []string{"p0", "p2"}) {
		t.Fatalf("phase %s waiting %v", s.Phase, s.Waiting())
	}
	passAll(t, s)
	if s.Coins["p0"] != 2 || s.Current() != "p1" {
		t.Fatalf("a standing block stops the aid: coins %d", s.Coins["p0"])
	}
}

func TestAidNobodyBlocks(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	must(t, s, "p0", Action{Type: Aid}, t0)
	passAll(t, s)
	if s.Coins["p0"] != 4 {
		t.Fatal("aid gives 2")
	}
}

func TestBlockCaughtBluffingLetsTheActionThrough(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p1", Mercenary, Herald)
	s.Coins["p1"] = 5
	must(t, s, "p0", Action{Type: Steal, Target: "p1"}, t0)
	passAll(t, s) // nobody doubts the Knight
	if s.Phase != PhaseBlock || !slices.Equal(s.Waiting(), []string{"p1"}) {
		t.Fatalf("only the target blocks a Saque: %v", s.Waiting())
	}
	must(t, s, "p1", Action{Type: "block", Claim: Knight}, t0)
	must(t, s, "p2", Action{Type: "challenge"}, t0)
	must(t, s, "p1", Action{Type: "lose", Card: cardOf(s, "p1", Mercenary)}, t0)
	if s.Coins["p1"] != 3 || s.Coins["p0"] != 4 || s.Current() != "p1" {
		t.Fatalf("coins p0 %d p1 %d turn %s", s.Coins["p0"], s.Coins["p1"], s.Current())
	}
}

func TestBlockProvenStopsTheAction(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p1", Herald, Baron)
	deal(s, "p0", Mercenary, Baron)
	must(t, s, "p0", Action{Type: Steal, Target: "p1"}, t0)
	passAll(t, s)
	must(t, s, "p1", Action{Type: "block", Claim: Herald}, t0)
	must(t, s, "p0", Action{Type: "challenge"}, t0)
	if s.Phase != PhaseLose || s.Losses[0].Player != "p0" {
		t.Fatalf("the doubter loses: %v", s.Losses)
	}
	must(t, s, "p0", Action{Type: "lose", Card: cardOf(s, "p0", Baron)}, t0)
	if s.Coins["p0"] != 2 || s.Coins["p1"] != 2 || s.Current() != "p1" {
		t.Fatalf("coins p0 %d p1 %d", s.Coins["p0"], s.Coins["p1"])
	}
}

func TestStealTakesWhatThereIs(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	s.Coins["p1"] = 1
	must(t, s, "p0", Action{Type: Steal, Target: "p1"}, t0)
	passAll(t, s)
	passAll(t, s)
	if s.Coins["p0"] != 3 || s.Coins["p1"] != 0 {
		t.Fatal("steal takes at most what the target has")
	}
	mustFail(t, s, "p1", Action{Type: Steal, Target: "p1"}, t0)
}

func TestAmbushCanTakeBothCastles(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p0", Mercenary, Baron)
	deal(s, "p1", Knight, Herald)
	s.Coins["p0"] = 3
	must(t, s, "p0", Action{Type: Ambush, Target: "p1"}, t0)
	if s.Coins["p0"] != 0 {
		t.Fatal("the Ambush is paid up front")
	}
	must(t, s, "p1", Action{Type: "challenge"}, t0)
	// p1 doubted a real Mercenary: one castle for the doubt, then one for the Ambush.
	must(t, s, "p1", Action{Type: "lose", Card: cardOf(s, "p1", Knight)}, t0)
	if s.Phase != PhaseBlock {
		t.Fatalf("p1 may still block with a Guardian: %s", s.Phase)
	}
	must(t, s, "p1", Action{Type: "pass"}, t0)
	if s.Alive("p1") || s.Current() != "p2" {
		t.Fatalf("alive %v turn %s", s.Alive("p1"), s.Current())
	}
}

func TestAmbushBlockedKeepsTheCoinsSpent(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	s.Coins["p0"] = 4
	must(t, s, "p0", Action{Type: Ambush, Target: "p2"}, t0)
	passAll(t, s)
	must(t, s, "p2", Action{Type: "block", Claim: Guardian}, t0)
	passAll(t, s)
	if s.Coins["p0"] != 1 || s.Hidden("p2") != 2 {
		t.Fatal("blocked Ambush: coins stay spent, castle stands")
	}
	s2 := setup(t, 3, DefaultOptions())
	s2.Coins["p0"] = 2
	mustFail(t, s2, "p0", Action{Type: Ambush, Target: "p1"}, t0)
}

func TestExchange(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p0", Herald, Guardian)
	must(t, s, "p0", Action{Type: Exchange}, t0)
	passAll(t, s)
	if s.Phase != PhaseExchange || len(s.Drawn) != 2 {
		t.Fatalf("phase %s drawn %v", s.Phase, s.Drawn)
	}
	deck := len(s.Deck)
	mustFail(t, s, "p0", Action{Type: "keep", Cards: []int{s.Drawn[0].ID}}, t0)
	mustFail(t, s, "p0", Action{Type: "keep", Cards: []int{s.Drawn[0].ID, s.Drawn[0].ID}}, t0)
	mustFail(t, s, "p0", Action{Type: "keep", Cards: []int{s.Drawn[0].ID, 99999}}, t0)
	mustFail(t, s, "p1", Action{Type: "keep", Cards: []int{s.Drawn[0].ID, s.Drawn[1].ID}}, t0)
	keep := []int{s.Drawn[0].ID, s.Drawn[1].ID}
	must(t, s, "p0", Action{Type: "keep", Cards: keep}, t0)
	if len(s.Deck) != deck+2 || s.Hidden("p0") != 2 || s.Hands["p0"][0].ID != keep[0] {
		t.Fatalf("deck %d hand %v", len(s.Deck), s.Hands["p0"])
	}
}

func TestSiegeWithTheRightGuess(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p1", Knight, Guardian)
	s.Coins["p0"] = 8
	mustFail(t, s, "p0", Action{Type: Siege, Target: "p1"}, t0) // needs a guess
	must(t, s, "p0", Action{Type: Siege, Target: "p1", Guess: Guardian}, t0)
	if s.Coins["p0"] != 1 || s.Hidden("p1") != 1 || !s.has("p1", Knight) || s.Current() != "p1" {
		t.Fatalf("coins %d hand %v", s.Coins["p0"], s.Hands["p1"])
	}
	last := s.Events[len(s.Events)-2]
	if last.Type != "siege" || !last.OK || last.Role != Guardian {
		t.Fatalf("%+v", last)
	}
}

func TestSiegeWithTheWrongGuessWastesTheCoins(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p1", Knight, Guardian)
	s.Coins["p0"] = 7
	must(t, s, "p0", Action{Type: Siege, Target: "p1", Guess: Baron}, t0)
	if s.Coins["p0"] != 0 || s.Hidden("p1") != 2 || s.Current() != "p1" {
		t.Fatal("a wrong guess: coins gone, castles stand")
	}
	e := s.Events[len(s.Events)-1]
	if e.Type != "siege" || e.OK || e.Role != Baron {
		t.Fatalf("everyone sees the missed guess: %+v", e)
	}
	mustFail(t, s, "p1", Action{Type: Siege, Target: "p0", Guess: Baron}, t0) // 2 coins
}

func TestClassicSiege(t *testing.T) {
	o := DefaultOptions()
	o.SiegeGuess = false
	s := setup(t, 3, o)
	deal(s, "p1", Knight, Guardian)
	s.Coins["p0"] = 7
	must(t, s, "p0", Action{Type: Siege, Target: "p1"}, t0)
	if s.Phase != PhaseLose || s.Losses[0].Player != "p1" {
		t.Fatalf("the target picks: %s", s.Phase)
	}
	must(t, s, "p1", Action{Type: "lose", Card: cardOf(s, "p1", Knight)}, t0)
	if s.Hidden("p1") != 1 || s.Current() != "p1" {
		t.Fatal("classic siege")
	}
}

func TestForcedSiege(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	s.Coins["p0"] = 10
	mustFail(t, s, "p0", Action{Type: Income}, t0)
	v := ViewFor(s, "p0", t0)
	if !slices.Equal(v.Me.Can, []string{Siege}) {
		t.Fatalf("can %v", v.Me.Can)
	}
	o := DefaultOptions()
	o.ForcedSiege = false
	s = setup(t, 3, o)
	s.Coins["p0"] = 12
	must(t, s, "p0", Action{Type: Income}, t0)
}

func TestReactionDeadline(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	must(t, s, "p0", Action{Type: Tax}, t0)
	mustFail(t, s, "p2", Action{Type: "resolve"}, t0.Add(19*time.Second))
	late := t0.Add(20 * time.Second)
	mustFail(t, s, "p1", Action{Type: "challenge"}, late)
	must(t, s, "p2", Action{Type: "resolve"}, late)
	if s.Coins["p0"] != 5 || s.Phase != PhaseTurn {
		t.Fatal("the window closes when time is up")
	}
	o := DefaultOptions()
	o.ReactSeconds = 0
	s = setup(t, 3, o)
	must(t, s, "p0", Action{Type: Tax}, t0)
	mustFail(t, s, "p1", Action{Type: "resolve"}, t0.Add(time.Hour))
	must(t, s, "p1", Action{Type: "challenge"}, t0.Add(time.Hour))
}

func TestEliminationAndWin(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p1", Knight)
	deal(s, "p2", Baron)
	s.Coins["p0"] = 14
	must(t, s, "p0", Action{Type: Siege, Target: "p1", Guess: Knight}, t0)
	if s.Alive("p1") || s.Coins["p1"] != 0 || s.Current() != "p2" {
		t.Fatal("p1 is out and skipped")
	}
	must(t, s, "p2", Action{Type: Income}, t0)
	if s.Current() != "p0" {
		t.Fatal("turn skips the fallen")
	}
	must(t, s, "p0", Action{Type: Siege, Target: "p2", Guess: Baron}, t0)
	if s.Phase != PhaseOver || s.Winner != "p0" {
		t.Fatalf("phase %s winner %s", s.Phase, s.Winner)
	}
	mustFail(t, s, "p0", Action{Type: Income}, t0)
	mustFail(t, s, "p1", Action{Type: Income}, t0)
	mustFail(t, s, "x", Action{Type: Income}, t0)
}

func TestViewKeepsSecrets(t *testing.T) {
	s := setup(t, 4, DefaultOptions())
	deal(s, "p0", Herald, Guardian)
	must(t, s, "p0", Action{Type: Exchange}, t0)
	passAll(t, s)
	for _, p := range append(players(4), "watcher") {
		v := ViewFor(s, p, t0)
		raw, _ := json.Marshal(v)
		for _, other := range s.Players {
			if other == p {
				continue
			}
			for _, c := range s.Hands[other] {
				if strings.Contains(string(raw), fmt.Sprintf(`"id":%d,`, c.ID)) {
					t.Fatalf("%s sees %s's card %d", p, other, c.ID)
				}
			}
		}
		for _, c := range s.Deck {
			if strings.Contains(string(raw), fmt.Sprintf(`"id":%d,`, c.ID)) {
				t.Fatalf("%s sees a deck card", p)
			}
		}
		if p != "p0" {
			for _, c := range s.Drawn {
				if strings.Contains(string(raw), fmt.Sprintf(`"id":%d,`, c.ID)) {
					t.Fatalf("%s sees the Herald's draw", p)
				}
			}
		}
	}
	v := ViewFor(s, "p0", t0)
	if len(v.Me.Drawn) != 2 || v.Me.Keep != 2 || !slices.Equal(v.Me.Can, []string{"keep"}) {
		t.Fatalf("%+v", v.Me)
	}
	if v.Hands != nil {
		t.Fatal("hands open only at the end")
	}
}

func TestViewShowsFallenCastlesAndCan(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	deal(s, "p1", Knight, Guardian)
	s.Coins["p0"] = 7
	must(t, s, "p0", Action{Type: Siege, Target: "p1", Guess: Knight}, t0)
	v := ViewFor(s, "p2", t0)
	if !slices.Equal(v.Players[1].Fallen, []Role{Knight}) || v.Players[1].Standing != 1 {
		t.Fatalf("%+v", v.Players[1])
	}
	must(t, s, "p1", Action{Type: Steal, Target: "p2"}, t0)
	v = ViewFor(s, "p2", t0)
	if !slices.Equal(v.Me.Can, []string{"challenge", "pass"}) || v.Pending.Deadline == nil {
		t.Fatalf("can %v", v.Me.Can)
	}
	passAll(t, s)
	v = ViewFor(s, "p2", t0)
	if !slices.Equal(v.Me.Can, []string{"block:knight", "block:herald", "pass"}) {
		t.Fatalf("can %v", v.Me.Can)
	}
	if c := ViewFor(s, "p0", t0).Me.Can; len(c) != 0 {
		t.Fatalf("only the target blocks: %v", c)
	}
}
