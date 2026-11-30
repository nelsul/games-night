package multiverso

import (
	"math/rand/v2"
	"slices"
	"testing"
	"time"
)

var t0 = time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)

// env makes an environment whose die returns the given numbers in order.
func env(die ...int) Env {
	i := 0
	e := Env{Rng: rand.New(rand.NewPCG(3, 4)), Now: t0}
	if len(die) > 0 {
		e.Die = func() int {
			v := die[i%len(die)]
			i++
			return v
		}
	}
	return e
}

func ids(n int) []string { return []string{"a", "b", "c", "d"}[:n] }

// match starts a match of n people. a plays Reino de Ferro and everybody else the Máfia
// Felina, and the hands, fields and energy are cleared so each test sets what it needs.
func newGame(t *testing.T, n int) *State {
	t.Helper()
	s, err := Setup(ids(n), Options{Full: true}, t0)
	if err != nil {
		t.Fatal(err)
	}
	for i, id := range ids(n) {
		col := "mafia"
		if i == 0 {
			col = "reino"
		}
		if err := Apply(s, id, Action{Type: "deck", Collection: col}, env()); err != nil {
			t.Fatal(err)
		}
	}
	if s.Phase != PhasePlay {
		t.Fatalf("phase %s", s.Phase)
	}
	// Make a the one to play, clear the tables, and give plenty of energy.
	s.Turn = 0
	for i := range s.Players {
		p := &s.Players[i]
		p.Hand, p.Field, p.Support = nil, nil, nil
		p.Energy, p.MaxEnergy = 10, 10
		p.ExtraEnergy = 0
	}
	s.EndsAt = t0.Add(TurnSecond * time.Second)
	return s
}

func put(s *State, p int, card string) *Creature {
	g := &game{s: s, env: env()}
	c := g.summon(p, card, false)
	c.Sick = false
	return c
}

func act(t *testing.T, s *State, user string, a Action, e Env) {
	t.Helper()
	if err := Apply(s, user, a, e); err != nil {
		t.Fatalf("%s %s: %v", user, a.Type, err)
	}
}

func TestCardsAreWellFormed(t *testing.T) {
	for id, c := range Cards {
		if c.ID != id || c.Name == "" || c.Text == "" {
			t.Errorf("%s: id %q name %q text %q", id, c.ID, c.Name, c.Text)
		}
		switch c.Kind {
		case KindCreature:
			if c.Hp <= 0 {
				t.Errorf("%s: a creature needs life", id)
			}
		case KindAction:
			if c.OnPlay == nil {
				t.Errorf("%s: an action needs an effect", id)
			}
		case KindReaction:
			switch c.Trigger {
			case "attack":
				if c.OnAttacked == nil {
					t.Errorf("%s: an attack reaction needs an effect", id)
				}
			case "destroyed", "damage", "lethal", "roll":
			default:
				t.Errorf("%s: unknown trigger %q", id, c.Trigger)
			}
		default:
			t.Errorf("%s: unknown kind %q", id, c.Kind)
		}
		if c.Cost < 0 || c.Cost > EnergyCap {
			t.Errorf("%s: cost %d", id, c.Cost)
		}
		if Decks[c.Collection] == nil {
			t.Errorf("%s: no deck for the collection %q", id, c.Collection)
		}
	}
}

func TestDecksAreLegal(t *testing.T) {
	for _, col := range Collections {
		deck := Decks[col.ID]
		if len(deck) < 20 || len(deck) > DeckSize {
			t.Errorf("%s has %d cards, want 20 to %d", col.ID, len(deck), DeckSize)
		}
		copies := map[string]int{}
		for _, id := range deck {
			c := Cards[id]
			if c == nil {
				t.Fatalf("%s: unknown card %q", col.ID, id)
			}
			if c.Collection != col.ID {
				t.Errorf("%s: %s belongs to %s", col.ID, id, c.Collection)
			}
			copies[id]++
		}
		for id, n := range copies {
			if n > MaxCopies {
				t.Errorf("%s: %d copies of %s", col.ID, n, id)
			}
		}
		kinds := map[string]int{}
		for _, id := range deck {
			kinds[Cards[id].Kind]++
		}
		if kinds[KindCreature] < 12 {
			t.Errorf("%s has only %d creatures", col.ID, kinds[KindCreature])
		}
	}
}

func TestModesFollowThePlayerCount(t *testing.T) {
	duel := newGame(t, 2)
	if duel.Arena || duel.Slots != DuelSlots || duel.Support != DuelSupport || duel.Players[0].Hp != DuelHp {
		t.Fatalf("duel: %+v", duel)
	}
	for _, n := range []int{3, 4} {
		arena := newGame(t, n)
		if !arena.Arena || arena.Slots != ArenaSlots || arena.Support != ArenaSupport || arena.Players[0].Hp != ArenaHp {
			t.Fatalf("%d players: arena %v slots %d hp %d", n, arena.Arena, arena.Slots, arena.Players[0].Hp)
		}
	}
	for _, n := range []int{1, 5} {
		if _, err := Setup(make([]string, n), Options{}, t0); err == nil {
			t.Errorf("%d players should be refused", n)
		}
	}
}

func TestTheMatchStartsWithHandsAndEnergy(t *testing.T) {
	s, _ := Setup(ids(2), Options{Full: true}, t0)
	act(t, s, "a", Action{Type: "deck", Collection: "reino"}, env())
	if s.Phase != PhasePick {
		t.Fatalf("phase %s, still waiting for b", s.Phase)
	}
	if err := Apply(s, "b", Action{Type: "deck", Collection: "nada"}, env()); err == nil {
		t.Fatal("an unknown collection should be refused")
	}
	act(t, s, "b", Action{Type: "deck", Collection: "mafia"}, env())
	first := s.Turn
	for i, p := range s.Players {
		if len(p.Hand) != StartHand || len(p.Hand)+len(p.Deck) != len(Decks[p.Collection]) {
			t.Fatalf("player %d: %d in hand, %d in the deck", i, len(p.Hand), len(p.Deck))
		}
	}
	if p := s.Players[first]; p.MaxEnergy != 2 || p.Energy != 2 {
		t.Fatalf("turn one is 2 energy: %d/%d", p.Energy, p.MaxEnergy)
	}
	if p := s.Players[1-first]; p.ExtraEnergy != 1 {
		t.Fatalf("the one who plays second gets a bonus energy, got %d", p.ExtraEnergy)
	}
}

func TestEnergyGrowsAndRefills(t *testing.T) {
	s := newGame(t, 2)
	s.Players[0].MaxEnergy, s.Players[1].MaxEnergy = 0, 9
	g := &game{s: s, env: env()}
	g.beginTurn(0, false)
	if p := s.Players[0]; p.MaxEnergy != 1 || p.Energy != 1 {
		t.Fatalf("%+v", p)
	}
	g.beginTurn(1, false)
	if p := s.Players[1]; p.MaxEnergy != 10 || p.Energy != 10 {
		t.Fatalf("energy is capped at 10: %d/%d", p.Energy, p.MaxEnergy)
	}
	g.beginTurn(1, false)
	if s.Players[1].MaxEnergy != EnergyCap {
		t.Fatal("still capped")
	}
}

func TestOnlyTheCurrentPlayerActs(t *testing.T) {
	s := newGame(t, 2)
	s.Players[1].Hand = []string{"gatinho"}
	if err := Apply(s, "b", Action{Type: "play", Hand: 0}, env()); err == nil {
		t.Fatal("not b's turn")
	}
	if err := Apply(s, "z", Action{Type: "end"}, env()); err == nil {
		t.Fatal("strangers can not play")
	}
	act(t, s, "a", Action{Type: "end"}, env())
	if s.Turn != 1 {
		t.Fatalf("turn %d", s.Turn)
	}
}

func TestTurnsGoClockwiseAndSkipThePlayersWhoAreOut(t *testing.T) {
	s := newGame(t, 4)
	s.Players[1].Alive = false
	act(t, s, "a", Action{Type: "end"}, env())
	if s.Turn != 2 {
		t.Fatalf("after a comes c, since b is out: %d", s.Turn)
	}
	act(t, s, "c", Action{Type: "end"}, env())
	act(t, s, "d", Action{Type: "end"}, env())
	if s.Turn != 0 {
		t.Fatalf("back to a: %d", s.Turn)
	}
}

func TestPlayingCreaturesAndTheirLimits(t *testing.T) {
	s := newGame(t, 2)
	s.Players[0].Hand = []string{"soldado", "dragao_brasa", "soldado"}
	s.Players[0].Energy = 2
	act(t, s, "a", Action{Type: "play", Hand: 0}, env())
	if len(s.Players[0].Field) != 1 || !s.Players[0].Field[0].Sick || s.Players[0].Energy != 0 {
		t.Fatalf("%+v energy %d", s.Players[0].Field, s.Players[0].Energy)
	}
	if err := Apply(s, "a", Action{Type: "play", Hand: 0}, env()); err == nil {
		t.Fatal("no energy for the dragon")
	}
	if err := Apply(s, "a", Action{Type: "play", Hand: 9}, env()); err == nil {
		t.Fatal("no such card")
	}
	s.Players[0].Energy = 10
	for len(s.Players[0].Field) < s.Slots {
		put(s, 0, "gatinho")
	}
	s.Players[0].Hand = []string{"soldado"}
	if err := Apply(s, "a", Action{Type: "play", Hand: 0}, env()); err == nil {
		t.Fatal("the field is full")
	}
}

func TestSummoningSickness(t *testing.T) {
	s := newGame(t, 2)
	s.Players[0].Hand = []string{"soldado", "cavaleiro_errante"}
	act(t, s, "a", Action{Type: "play", Hand: 0}, env())
	if err := Apply(s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env()); err == nil {
		t.Fatal("a creature that just came in can not attack")
	}
	act(t, s, "a", Action{Type: "play", Hand: 0}, env())
	act(t, s, "a", Action{Type: "attack", From: 1, Player: 1, Target: -1}, env())
	if s.Players[1].Hp != DuelHp-3 {
		t.Fatalf("an agile creature attacks at once: hp %d", s.Players[1].Hp)
	}
	if err := Apply(s, "a", Action{Type: "attack", From: 1, Player: 1, Target: -1}, env()); err == nil {
		t.Fatal("one attack per turn")
	}
}

func TestCombatBetweenCreatures(t *testing.T) {
	s := newGame(t, 2)
	put(s, 0, "capitao") // 3/5
	put(s, 1, "soldado") // 2/2
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env())
	if len(s.Players[1].Field) != 0 {
		t.Fatal("the soldier is destroyed")
	}
	if c := s.Players[0].Field[0]; c.Hp != 3 {
		t.Fatalf("and the captain took the answer: %d", c.Hp)
	}
	if len(s.Players[1].Discard) != 1 {
		t.Fatal("it goes to the discard pile")
	}
}

func TestProtectorsHaveToBeAttackedFirst(t *testing.T) {
	s := newGame(t, 2)
	put(s, 0, "lanceiro")
	put(s, 1, "soldado")
	put(s, 1, "capitao") // protector
	if err := Apply(s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env()); err == nil {
		t.Fatal("the player is protected")
	}
	if err := Apply(s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env()); err == nil {
		t.Fatal("the soldier is protected")
	}
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 1}, env())
}

func TestImpactSendsTheExcessToTheOwner(t *testing.T) {
	s := newGame(t, 2)
	put(s, 0, "dragao_brasa") // 6/6 impact
	put(s, 1, "escudeiro")    // 1/2
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env())
	if s.Players[1].Hp != DuelHp-4 {
		t.Fatalf("6 against 2 life leaves 4: hp %d", s.Players[1].Hp)
	}
	// Without impact nothing goes through.
	s = newGame(t, 2)
	put(s, 0, "capitao")
	put(s, 1, "escudeiro")
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env())
	if s.Players[1].Hp != DuelHp {
		t.Fatalf("hp %d", s.Players[1].Hp)
	}
}

func TestTheBetOnTheDie(t *testing.T) {
	for _, c := range []struct{ die, want int }{{5, DuelHp - 5}, {4, DuelHp - 5}, {3, DuelHp - 2}, {1, DuelHp - 2}} {
		s := newGame(t, 2)
		put(s, 0, "lanceiro") // 3 ATQ
		act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1, Bet: true}, env(c.die))
		if s.Players[1].Hp != c.want {
			t.Errorf("die %d: hp %d, want %d", c.die, s.Players[1].Hp, c.want)
		}
	}
	s := newGame(t, 2)
	put(s, 0, "lanceiro")
	put(s, 0, "lanceiro")
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1, Bet: true}, env(6))
	if err := Apply(s, "a", Action{Type: "attack", From: 1, Player: 1, Target: -1, Bet: true}, env(6)); err == nil {
		t.Fatal("one bet per turn")
	}
}

func TestReactionsFireByThemselves(t *testing.T) {
	// Emboscada: the attacker takes 3.
	s := newGame(t, 2)
	put(s, 0, "capitao") // 3/5
	s.Players[1].Support = []*Trap{{UID: 90, Card: "emboscada"}}
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env())
	if c := s.Players[0].Field[0]; c.Hp != 2 {
		t.Fatalf("the ambush hurt the captain: %d", c.Hp)
	}
	if s.Players[1].Hp != DuelHp-3 || len(s.Players[1].Support) != 0 {
		t.Fatalf("the attack still lands, and the reaction is spent: hp %d, support %d", s.Players[1].Hp, len(s.Players[1].Support))
	}

	// Bola de Pelo: 3 or more cancels, 2 does not.
	for _, c := range []struct{ die, hp int }{{3, DuelHp}, {2, DuelHp - 3}} {
		s = newGame(t, 2)
		put(s, 0, "capitao")
		s.Players[1].Support = []*Trap{{UID: 91, Card: "bola"}}
		act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env(c.die))
		if s.Players[1].Hp != c.hp {
			t.Errorf("die %d: hp %d, want %d", c.die, s.Players[1].Hp, c.hp)
		}
	}
}

func TestTheBoxBringsTheCreatureBack(t *testing.T) {
	s := newGame(t, 2)
	put(s, 0, "capitao")
	put(s, 1, "gatinho")
	s.Players[1].Support = []*Trap{{UID: 92, Card: "caixa"}}
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env())
	if len(s.Players[1].Field) != 0 || !slices.Contains(s.Players[1].Hand, "gatinho") {
		t.Fatalf("field %v hand %v", s.Players[1].Field, s.Players[1].Hand)
	}
}

func TestDiceCards(t *testing.T) {
	// Paladino: 5 or 6 gives +2 PV.
	for _, c := range []struct{ die, hp int }{{5, 6}, {4, 4}} {
		s := newGame(t, 2)
		s.Players[0].Hand = []string{"paladino"}
		act(t, s, "a", Action{Type: "play", Hand: 0}, env(c.die))
		if got := s.Players[0].Field[0].Hp; got != c.hp {
			t.Errorf("die %d: hp %d, want %d", c.die, got, c.hp)
		}
	}
	// The Vira-Lata grows on any 1, whoever rolls it.
	s := newGame(t, 2)
	vl := put(s, 1, "vira_lata")
	s.Players[0].Hand = []string{"mago_corte"}
	act(t, s, "a", Action{Type: "play", Hand: 0}, env(1))
	if vl.Atk != 4 || vl.Hp != 4 {
		t.Fatalf("a 1 from anyone: %d/%d", vl.Atk, vl.Hp)
	}
	// The Gato de Beco goes back to the hand after a 6.
	s = newGame(t, 2)
	gato := put(s, 0, "beco")
	s.Players[0].Hand = []string{"arauto"}
	act(t, s, "a", Action{Type: "play", Hand: 0}, env(6, 1))
	act(t, s, "a", Action{Type: "end"}, env())
	if slices.Contains(s.Players[0].Field, gato) || !slices.Contains(s.Players[0].Hand, "beco") {
		t.Fatalf("field %v hand %v", s.Players[0].Field, s.Players[0].Hand)
	}
}

func TestActionsGoToTheDiscard(t *testing.T) {
	s := newGame(t, 2)
	put(s, 1, "capitao")
	put(s, 1, "soldado")
	s.Players[0].Hand = []string{"chuva"}
	act(t, s, "a", Action{Type: "play", Hand: 0}, env(2))
	if len(s.Players[1].Field) != 1 || s.Players[1].Field[0].Hp != 3 {
		t.Fatalf("2 damage to all: %+v", s.Players[1].Field)
	}
	if s.Players[0].Discard[len(s.Players[0].Discard)-1] != "chuva" {
		t.Fatal("the action is discarded")
	}
	// A 6 makes it 3.
	s = newGame(t, 2)
	put(s, 1, "capitao")
	s.Players[0].Hand = []string{"chuva"}
	act(t, s, "a", Action{Type: "play", Hand: 0}, env(6))
	if s.Players[1].Field[0].Hp != 2 {
		t.Fatalf("%d", s.Players[1].Field[0].Hp)
	}
}

func TestReactionsNeedRoomAndStayHidden(t *testing.T) {
	s := newGame(t, 2)
	s.Players[0].Hand = []string{"emboscada", "bola", "caixa"}
	act(t, s, "a", Action{Type: "play", Hand: 0}, env())
	act(t, s, "a", Action{Type: "play", Hand: 0}, env())
	if err := Apply(s, "a", Action{Type: "play", Hand: 0}, env()); err == nil {
		t.Fatal("a duel has two spaces for reactions")
	}
	if len(s.Players[0].Support) != 2 {
		t.Fatalf("%d", len(s.Players[0].Support))
	}
	own := ViewFor(s, "a", t0)
	if len(own.MyTraps) != 2 {
		t.Fatalf("a sees their own reactions: %v", own.MyTraps)
	}
	other := ViewFor(s, "b", t0)
	if len(other.MyTraps) != 0 || other.Players[0].Traps != 2 {
		t.Fatalf("b only knows there are 2: %+v", other.Players[0])
	}
	if _, ok := other.Cards["emboscada"]; ok {
		t.Fatal("b must not learn what the reaction is")
	}
}

func TestHandsAreNotSent(t *testing.T) {
	s := newGame(t, 3)
	s.Players[0].Hand = []string{"dragao_brasa"}
	s.Players[1].Hand = []string{"maine_coon", "gatinho"}
	v := ViewFor(s, "b", t0)
	if len(v.Hand) != 2 || v.Players[0].Hand != 1 {
		t.Fatalf("b sees their own hand and only the count of a's: %v %d", v.Hand, v.Players[0].Hand)
	}
	if _, ok := v.Cards["dragao_brasa"]; ok {
		t.Fatal("a card in somebody else's hand leaked")
	}
}

func TestTheCrownInAnArena(t *testing.T) {
	s := newGame(t, 3)
	s.Players[1].Hp = 30
	g := &game{s: s, env: env()}
	g.updateCrown()
	if s.Crown != 1 {
		t.Fatalf("the crown goes to the one with the most life: %d", s.Crown)
	}
	s.Players[0].Hp = 30
	g.updateCrown()
	if s.Crown != -1 {
		t.Fatalf("a tie for the lead has no crown: %d", s.Crown)
	}
	// Hitting the crown earns energy and a card.
	s.Players[0].Hp = 25
	g.updateCrown()
	put(s, 0, "lanceiro")
	s.Players[0].Deck = []string{"gatinho", "gatinho"}
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env())
	if s.Players[0].ExtraEnergy != 1 || len(s.Players[0].Hand) != 1 {
		t.Fatalf("energy %d hand %d", s.Players[0].ExtraEnergy, len(s.Players[0].Hand))
	}
	// A duel has no crown.
	d := newGame(t, 2)
	dg := &game{s: d, env: env()}
	dg.updateCrown()
	if d.Crown != -1 {
		t.Fatal("no crown in a duel")
	}
}

func TestKnockingSomebodyOutInAnArena(t *testing.T) {
	s := newGame(t, 3)
	s.Players[1].Hp = 2
	s.Players[0].Hp = 10
	put(s, 0, "lanceiro")
	s.Players[1].Hand = []string{"gatinho"}
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env(1))
	if s.Players[1].Alive || len(s.Players[1].Hand) != 0 {
		t.Fatal("b is out")
	}
	if s.Players[0].Hp != 10+ArenaHeal {
		t.Fatalf("the eliminator recovers 5: %d", s.Players[0].Hp)
	}
	if s.Phase != PhasePlay {
		t.Fatalf("two are still in: phase %s", s.Phase)
	}
	// With a 1 the bonus is a card.
	if len(s.Players[0].Hand) != 0 {
		t.Log("the die decided a draw")
	}
	// The turn skips b from now on.
	act(t, s, "a", Action{Type: "end"}, env())
	if s.Turn != 2 {
		t.Fatalf("turn %d, want c", s.Turn)
	}
}

func TestTheLastOneStandingWins(t *testing.T) {
	s := newGame(t, 2)
	s.Players[1].Hp = 1
	put(s, 0, "soldado")
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env())
	if s.Phase != PhaseOver || s.Winner != "a" {
		t.Fatalf("phase %s winner %q", s.Phase, s.Winner)
	}
	if err := Apply(s, "a", Action{Type: "end"}, env()); err == nil {
		t.Fatal("nothing happens after the end")
	}
}

func TestTheTimerEndsTheTurn(t *testing.T) {
	s := newGame(t, 2)
	if err := Apply(s, "b", Action{Type: "time_up"}, env()); err == nil {
		t.Fatal("there is still time")
	}
	late := env()
	late.Now = t0.Add((TurnSecond + 1) * time.Second)
	act(t, s, "b", Action{Type: "time_up"}, late)
	if s.Turn != 1 {
		t.Fatalf("turn %d", s.Turn)
	}
	if !s.EndsAt.After(late.Now) {
		t.Fatal("the next turn has a new deadline")
	}
}

func TestAnEmptyDeckHurts(t *testing.T) {
	s := newGame(t, 2)
	s.Players[1].Deck = nil
	act(t, s, "a", Action{Type: "end"}, env())
	if s.Players[1].Hp != DuelHp-1 {
		t.Fatalf("hp %d", s.Players[1].Hp)
	}
}

func TestNovelo(t *testing.T) {
	s := newGame(t, 3)
	c := put(s, 0, "soldado")
	s.Players[0].Hand = []string{"novelo"}
	act(t, s, "a", Action{Type: "play", Hand: 0}, env(1)) // left of a is b
	if len(s.Players[0].Field) != 0 || len(s.Players[1].Field) != 1 || s.Players[1].Field[0] != c || !c.Sick {
		t.Fatalf("a %d b %d sick %v", len(s.Players[0].Field), len(s.Players[1].Field), c.Sick)
	}
}

// Whole matches between bots, every size, have to end without a broken rule.
func TestBotsPlayWholeMatches(t *testing.T) {
	for _, mode := range []struct {
		n     int
		teams bool
		full  bool
	}{{2, false, true}, {3, false, true}, {4, false, true}, {4, true, true}, {2, false, false}, {3, false, false}, {4, false, false}, {4, true, false}} {
		n := mode.n
		for seed := uint64(1); seed <= 6; seed++ {
			e := Env{Rng: rand.New(rand.NewPCG(seed, uint64(n))), Now: t0}
			s, err := Setup(ids(n), Options{Teams: mode.teams, Full: mode.full}, t0)
			if err != nil {
				t.Fatal(err)
			}
			steps := 0
			for s.Phase != PhaseOver {
				if steps++; steps > 6000 {
					t.Fatalf("%d players, seed %d: no end after %d steps (%s)", n, seed, steps, s.summary())
				}
				acted := false
				for _, id := range ids(n) {
					a := BotAction(s, id, e)
					if a == nil {
						continue
					}
					if err := Apply(s, id, *a, e); err != nil {
						t.Fatalf("%d players, seed %d, step %d: %s %+v: %v", n, seed, steps, id, *a, err)
					}
					acted = true
					break
				}
				if !acted {
					t.Fatalf("bots stuck in phase %s", s.Phase)
				}
			}
			if s.Winner == "" {
				t.Fatalf("%d players, seed %d: nobody won", n, seed)
			}
		}
	}
}
