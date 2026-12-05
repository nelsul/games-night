package multiverso

import (
	"math/rand/v2"
	"testing"
)

func quickGame(t *testing.T, n int) *State {
	t.Helper()
	s, err := Setup(ids(n), Options{}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Quick {
		t.Fatal("the quick game is the default")
	}
	return s
}

func TestQuickGameRules(t *testing.T) {
	s := quickGame(t, 2)
	for _, id := range ids(2) {
		act(t, s, id, Action{Type: "deck", Collection: "gatos"}, env())
	}
	if s.Phase != PhasePlay || s.StartHp != QuickHp || s.Slots != QuickSlots || s.Arena {
		t.Fatalf("phase %s hp %d slots %d", s.Phase, s.StartHp, s.Slots)
	}
	for _, p := range s.Players {
		if len(p.Hand)+len(p.Deck) != 15 {
			t.Fatalf("the quick deck has %d cards", len(p.Hand)+len(p.Deck))
		}
	}
	me := s.Turn
	user := ids(2)[me]
	pl := &s.Players[me]
	if pl.Plays != 1 {
		t.Fatalf("the first player has one play on the first turn, got %d", pl.Plays)
	}
	pl.Plays = QuickPlays
	pl.Hand = []string{"capitao", "capitao", "capitao"}
	act(t, s, user, Action{Type: "play", Hand: 0}, env())
	act(t, s, user, Action{Type: "play", Hand: 0}, env())
	if err := Apply(s, user, Action{Type: "play", Hand: 0}, env()); err == nil {
		t.Fatal("only two cards a turn")
	}
	if c := pl.Field[0]; c.Sick {
		t.Fatal("quick creatures attack the turn they come in")
	}
	act(t, s, user, Action{Type: "attack", From: 0, Player: 1 - me, Target: -1}, env())
	if s.Players[1-me].Hp != QuickHp-3 {
		t.Fatalf("hp %d", s.Players[1-me].Hp)
	}
	if err := Apply(s, user, Action{Type: "attack", From: 1, Player: 1 - me, Target: -1, Bet: true}, env()); err == nil {
		t.Fatal("no bets in the quick game")
	}
}

func TestQuickDraft(t *testing.T) {
	s := quickGame(t, 2)
	act(t, s, "a", Action{Type: "deck", Collection: "caes", Draft: true}, env())
	act(t, s, "b", Action{Type: "deck", Collection: "gatos"}, env())
	if s.Phase != PhasePick || !s.Players[0].Drafting || len(s.Players[0].Offer) != DraftOffer {
		t.Fatalf("a should be drafting: %+v", s.Players[0])
	}
	if err := Apply(s, "a", Action{Type: "pick", Card: "escudeiro"}, env()); err == nil {
		t.Fatal("a card that was not offered was taken")
	}
	if v := ViewFor(s, "b", t0); len(v.Offer) != 0 {
		t.Fatal("b should not see the offer of a")
	}
	for i := 0; i < DraftPicks; i++ {
		if s.Phase != PhasePick {
			t.Fatal("the match started before the draft ended")
		}
		act(t, s, "a", Action{Type: "pick", Card: s.Players[0].Offer[0]}, env())
	}
	if s.Phase != PhasePlay {
		t.Fatalf("phase %s after the draft", s.Phase)
	}
	if got := len(s.Players[0].Hand) + len(s.Players[0].Deck); got != 15 {
		t.Fatalf("a drafted deck has %d cards", got)
	}
}

func TestTheFirstRoundIsRoundOneWhoeverOpens(t *testing.T) {
	opened := map[int]bool{}
	for seed := uint64(1); seed <= 60 && len(opened) < 4; seed++ {
		n := 2 + int(seed%3)
		e := env()
		e.Rng = rand.New(rand.NewPCG(seed, 9))
		s, err := Setup(ids(n), Options{}, t0)
		if err != nil {
			t.Fatal(err)
		}
		for _, id := range ids(n) {
			act(t, s, id, Action{Type: "deck", Collection: "gatos"}, e)
		}
		if s.Phase != PhasePlay {
			t.Fatalf("seed %d did not start", seed)
		}
		if s.Round != 1 {
			t.Fatalf("seed %d, %d players, %d opens: the first turn shows round %d", seed, n, s.Turn, s.Round)
		}
		opened[s.Turn] = true
		// the round only grows when the turn gets back to who opened
		g := &game{s: s, env: e}
		for i := 1; i < n; i++ {
			g.endTurn()
			if s.Round != 1 {
				t.Fatalf("round %d before everybody played", s.Round)
			}
		}
		g.endTurn()
		if s.Round != 2 {
			t.Fatalf("round %d after a whole lap", s.Round)
		}
	}
	if len(opened) < 2 {
		t.Fatal("the test never saw a match opened by somebody other than the first player")
	}
}

func TestShieldsCountInTheQuickGame(t *testing.T) {
	s := quickGame(t, 2)
	for _, id := range ids(2) {
		act(t, s, id, Action{Type: "deck", Collection: "gatos"}, env())
	}
	s.Turn = 0
	s.Players[0].Plays = 2
	g := &game{s: s, env: env()}
	att := g.summon(0, "capitao", false)
	att.Sick = false
	g.summon(1, "miauldrin", false)
	g.summon(1, "torre", false)
	if err := Apply(s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env()); err == nil {
		t.Fatal("the player can not be hit while a shield is on the table")
	}
	if err := Apply(s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env()); err == nil {
		t.Fatal("a creature without a shield can not be hit first")
	}
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 1}, env())
}
