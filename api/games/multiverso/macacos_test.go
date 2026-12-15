package multiverso

import "testing"

func TestSaguiDrawsAndMicoGivesAPlay(t *testing.T) {
	s, g := cGame(t)
	s.Players[0].Hand = []string{"sagui"}
	deck := len(s.Players[0].Deck)
	g.play(0, 0)
	if len(s.Players[0].Hand) != 1 || len(s.Players[0].Deck) != deck-1 {
		t.Fatalf("hand %d deck %d", len(s.Players[0].Hand), len(s.Players[0].Deck))
	}

	s2, g2 := cGame(t)
	g2.env = env(5)
	s2.Players[0].Plays = 1
	s2.Players[0].Hand = []string{"mico_leao"}
	g2.play(0, 0)
	if s2.Players[0].Plays != 2 {
		t.Fatalf("plays %d", s2.Players[0].Plays)
	}
}

func TestGorilaShocksWhoAttacksIt(t *testing.T) {
	s, _ := cGame(t)
	gorila := put(s, 1, "gorila")
	put(s, 0, "capitao") // 3/3 in the old fixtures
	a := s.Players[0].Field[0]
	hp := a.Hp
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env())
	if gorila.Hp != 4-a.Atk {
		t.Fatalf("gorila hp %d", gorila.Hp)
	}
	if gorila.Hp > 0 && a.Hp != hp-1-1 {
		t.Fatalf("the attacker should take the counterattack and the shock: hp %d of %d", a.Hp, hp)
	}
}

func TestBabuinoDrawsWhenHittingAPlayer(t *testing.T) {
	s, _ := cGame(t)
	put(s, 0, "babuino")
	before := len(s.Players[0].Hand)
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env())
	if len(s.Players[0].Hand) != before+1 {
		t.Fatalf("hand %d", len(s.Players[0].Hand))
	}
}

func TestChimpanzeShootsOverShieldsAndSixesDouble(t *testing.T) {
	s, _ := cGame(t)
	put(s, 0, "chimpanze")
	put(s, 1, "gorila")
	hp := s.Players[1].Hp
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env(6))
	if s.Players[1].Hp != hp-6 {
		t.Fatalf("a 6 doubles the 3 damage, hp %d of %d", s.Players[1].Hp, hp)
	}
}

func TestMandrilDancesOnEvenDice(t *testing.T) {
	s, g := cGame(t)
	put(s, 0, "mandril")
	other := put(s, 0, "sagui")
	g.env = env(4)
	g.roll(0)
	if other.Bonus != 1 {
		t.Fatalf("bonus %d", other.Bonus)
	}
	g.env = env(3)
	g.roll(0)
	if other.Bonus != 1 {
		t.Fatalf("an odd die gives nothing, bonus %d", other.Bonus)
	}
}

func TestLemureStealsACard(t *testing.T) {
	s, g := cGame(t)
	s.Players[0].Hand = []string{"lemure"}
	s.Players[1].Hand = []string{"capitao", "capitao"}
	g.play(0, 0)
	if len(s.Players[1].Hand) != 1 || len(s.Players[0].Hand) != 1 || s.Players[1].Owed != 1 {
		t.Fatalf("foe hand %d mine %d owed %d", len(s.Players[1].Hand), len(s.Players[0].Hand), s.Players[1].Owed)
	}
}

func TestServidorRerollsALowDieOncePerTurn(t *testing.T) {
	s, g := cGame(t)
	put(s, 0, "servidor")
	g.env = env(2, 5, 1, 4)
	if v := g.roll(0); v != 5 {
		t.Fatalf("2 should have been rolled again into 5, got %d", v)
	}
	if v := g.roll(0); v != 1 {
		t.Fatalf("only once a turn, got %d", v)
	}
}

func TestKongHacksTheTable(t *testing.T) {
	s, g := cGame(t)
	enemy := put(s, 1, "capitao")
	hp, php := enemy.Hp, s.Players[1].Hp
	s.Players[0].Hand = []string{"kong"}
	g.env = env(6)
	g.play(0, 0)
	if enemy.Hp != hp-3 || s.Players[1].Hp != php-3 {
		t.Fatalf("a 6 is 3 damage to everybody: creature %d of %d, player %d of %d", enemy.Hp, hp, s.Players[1].Hp, php)
	}
}

func TestBananaAndTheTrunfo(t *testing.T) {
	s, g := cGame(t)
	small := put(s, 1, "orangotango")
	big := put(s, 1, "kong")
	s.Players[0].Hand = []string{"banana", "banana"}
	g.aim = &foe{1, small}
	g.play(0, 0)
	if small.Hp != 1 || !small.Lassoed {
		t.Fatalf("the small one is hurt and stunned: hp %d lassoed %v", small.Hp, small.Lassoed)
	}
	g.aim = &foe{1, big}
	g.play(0, 0)
	for _, c := range s.Players[1].Field {
		if c == big {
			t.Fatal("kong must be destroyed")
		}
	}
}

func TestSobrecargaOverheats(t *testing.T) {
	s, _ := cGame(t)
	c := put(s, 0, "gorila")
	s.Players[0].Hand = []string{"sobrecarga"}
	act(t, s, "a", Action{Type: "play", Hand: 0, Own: intp(0)}, env())
	if c.power() != 4 || c.Burn != 2 {
		t.Fatalf("power %d burn %d", c.power(), c.Burn)
	}
	act(t, s, "a", Action{Type: "end"}, env())
	if c.Hp != 2 {
		t.Fatalf("hp %d", c.Hp)
	}
}

func TestHackearTurnsADieIntoOne(t *testing.T) {
	s, g := cGame(t)
	s.Players[0].Support = []*Trap{{UID: 90, Card: "hackear"}}
	g.env = env(5)
	if v := g.roll(1); v != 1 {
		t.Fatalf("die %d", v)
	}
	if len(s.Players[0].Support) != 0 {
		t.Fatal("the reaction is spent")
	}
	if v := g.roll(1); v != 5 {
		t.Fatalf("only once, die %d", v)
	}
	// it does not touch the dice of its own owner
	s.Players[0].Support = []*Trap{{UID: 91, Card: "hackear"}}
	if v := g.roll(0); v != 5 || len(s.Players[0].Support) != 1 {
		t.Fatalf("own die %d", v)
	}
}

func TestChuvaDeChipsGivesCardsAndPlays(t *testing.T) {
	s, g := cGame(t)
	s.Players[0].Plays = 1
	s.Players[0].Hand = []string{"chuva_chips"}
	g.play(0, 0)
	if len(s.Players[0].Hand) != 2 || len(s.Players[1].Hand) != 2 || s.Players[0].Plays != 2 {
		t.Fatalf("hands %d %d plays %d", len(s.Players[0].Hand), len(s.Players[1].Hand), s.Players[0].Plays)
	}
}

func TestClonagemCopiesButNotTrunfos(t *testing.T) {
	s, g := cGame(t)
	target := put(s, 1, "orangotango")
	g.aim = &foe{1, target}
	s.Players[0].Hand = []string{"clonagem", "clonagem"}
	g.play(0, 0)
	if len(s.Players[0].Field) != 1 || s.Players[0].Field[0].Card != "orangotango" || s.Players[0].Field[0].Hp != 1 {
		t.Fatalf("field %+v", s.Players[0].Field)
	}
	if cloneable(put(s, 1, "kong")) {
		t.Fatal("a legendary can not be cloned")
	}
}

func TestApagaoSilencesEverything(t *testing.T) {
	s, g := cGame(t)
	gorila := put(s, 1, "gorila")
	torre := put(s, 1, "capitao")
	s.Players[0].Hand = []string{"apagao"}
	g.play(0, 0)
	if !gorila.Silenced || !torre.Silenced || gorila.has(KwProtector) {
		t.Fatalf("silenced %v %v shield %v", gorila.Silenced, torre.Silenced, gorila.has(KwProtector))
	}
	if gorila.Hp != 3 {
		t.Fatalf("hp %d", gorila.Hp)
	}
	// a silenced gorila no longer gives a shock
	put(s, 0, "capitao")
	a := s.Players[0].Field[len(s.Players[0].Field)-1]
	hp := a.Hp
	act(t, s, "a", Action{Type: "attack", From: len(s.Players[0].Field) - 1, Player: 1, Target: 0}, env())
	if a.Hp < hp-gorila.power() {
		t.Fatalf("no shock after the blackout: hp %d of %d", a.Hp, hp)
	}
}

func TestServidorCanBeSwitchedOff(t *testing.T) {
	s, g := cGame(t)
	put(s, 0, "servidor")
	act(t, s, "a", Action{Type: "ability", From: 0}, env())
	if !s.Players[0].Field[0].Off {
		t.Fatal("the server's switch should turn it off")
	}
	g.env = env(2, 5)
	if v := g.roll(0); v != 2 {
		t.Fatalf("a server that is off rolls nothing again, got %d", v)
	}
	act(t, s, "a", Action{Type: "ability", From: 0}, env())
	g.env = env(2, 5)
	if v := g.roll(0); v != 5 {
		t.Fatalf("switched back on, 2 should have become 5, got %d", v)
	}
}

func TestGorilaShockAndCounterattackAreOneBlow(t *testing.T) {
	s, _ := cGame(t)
	put(s, 1, "gorila")
	a := put(s, 0, "capitao")
	a.Hp = 1
	s.Players[0].Support = []*Trap{{UID: 93, Card: "fingir"}}
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env())
	if len(s.Players[0].Field) != 1 || a.Hp != 1 {
		t.Fatalf("Fingir de Morto saves the attacker from the whole blow: field %d hp %d", len(s.Players[0].Field), a.Hp)
	}
	if len(s.Players[0].Support) != 0 {
		t.Fatal("the reaction should have gone off")
	}
}

func TestOnlyKnownCardsCanBeCloned(t *testing.T) {
	if cloneable(&Creature{Card: "no_such_card"}) {
		t.Fatal("an unknown card is not cloneable")
	}
	if !cloneable(&Creature{Card: "sagui"}) || cloneable(&Creature{Card: "kong"}) {
		t.Fatal("a cheap creature is cloneable and a trunfo is not")
	}
}
