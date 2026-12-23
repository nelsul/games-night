package multiverso

import (
	"strings"
	"testing"
)

func cGame(t *testing.T) (*State, *game) {
	t.Helper()
	s := newGame(t, 2)
	return s, &game{s: s, env: env(4)}
}

func intp(n int) *int { return &n }

func TestDiceCardsAreFew(t *testing.T) {
	dice := map[string]int{}
	for _, id := range order {
		d := Cards[id]
		if d.Collection != "gatos" && d.Collection != "caes" {
			continue
		}
		uses := d.BoostsRolls || d.SwapsRolls || d.PlusOne
		for _, k := range d.Keywords {
			if k == KwDraw {
				uses = true
			}
		}
		if uses {
			dice[d.Collection]++
		}
	}
	for col, n := range dice {
		if n > 8 {
			t.Errorf("%s has %d cards that use dice", col, n)
		}
	}
	if len(Decks["gatos"]) != DeckSize || len(Decks["caes"]) != DeckSize {
		t.Error("the ready-made decks should have 30 cards")
	}
}

func TestGatosCreatures(t *testing.T) {
	// Miauldrin rolls 4 or more: +2 ATQ this turn
	s, g := cGame(t)
	g.env = env(5)
	s.Players[0].Hand = []string{"miauldrin"}
	g.play(0, 0)
	if c := s.Players[0].Field[0]; c.power() != 4 {
		t.Fatalf("power %d", c.power())
	}

	// Piloto de Sardinha: an even die means no counter-attack
	s2, _ := cGame(t)
	a := put(s2, 0, "piloto_sardinha")
	put(s2, 1, "capitao")
	act(t, s2, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env(4))
	if a.Hp != 3 {
		t.Fatalf("an even die: hp %d", a.Hp)
	}

	// Engenheiro adds 1 to every die, for free
	s3, g3 := cGame(t)
	put(s3, 0, "engenheiro")
	g3.env = env(3)
	energy := s3.Players[0].Energy
	if v := g3.roll(0); v != 4 || s3.Players[0].Energy != energy {
		t.Fatalf("v %d energy %d", v, s3.Players[0].Energy)
	}
	if v := g3.roll(0); v != 4 {
		t.Fatalf("it works on every roll, got %d", v)
	}

	// Gatastronauta comes back to the hand on a six at the end of the turn
	s4, g4 := cGame(t)
	put(s4, 0, "gatastronauta")
	g4.env = env(6)
	g4.endTurn()
	if len(s4.Players[0].Field) != 0 || s4.Players[0].Hand[len(s4.Players[0].Hand)-1] != "gatastronauta" {
		t.Fatal("the six should send it back to the hand")
	}

	// Torre gives +1/+1 to another cat at the end of the turn
	s5, g5 := cGame(t)
	put(s5, 0, "torre")
	cat := put(s5, 0, "miauldrin")
	g5.endTurn()
	if cat.Atk != 3 || cat.Hp != 3 {
		t.Fatalf("the tower gave %d/%d", cat.Atk, cat.Hp)
	}

	// Biscoita heals every cat of its owner by 2, and nobody else
	s6, g6 := cGame(t)
	cat6 := put(s6, 0, "miauldrin")
	other := put(s6, 0, "escudeiro")
	s6.Players[0].Hand = []string{"biscoita"}
	g6.play(0, 0)
	if cat6.Hp != 4 || other.Hp != 2 {
		t.Fatalf("hp %d and %d", cat6.Hp, other.Hp)
	}
}

func TestCommanderAura(t *testing.T) {
	s, g := cGame(t)
	cat := put(s, 0, "miauldrin")
	dog := put(s, 0, "chihuahua")
	cmd := put(s, 0, "comandante")
	if cat.power() != 3 || dog.power() != 2 || cmd.power() != 4 {
		t.Fatalf("powers %d %d %d: only the other cats get +1", cat.power(), dog.power(), cmd.power())
	}
	g.destroy(0, cmd)
	if cat.power() != 2 {
		t.Fatalf("the aura should go with the commander: %d", cat.power())
	}
}

func TestMeowpatineHitsEveryOpponentAndAnnouncesASix(t *testing.T) {
	s := newGame(t, 3)
	g := &game{s: s, env: env(6)}
	s.Players[0].Hand = []string{"meowpatine"}
	g.play(0, 0)
	if s.Players[1].Hp != s.StartHp-6 || s.Players[2].Hp != s.StartHp-6 {
		t.Fatalf("hp %d %d", s.Players[1].Hp, s.Players[2].Hp)
	}
	found := false
	for _, e := range s.Events {
		if e.Kind == "special" && e.Card == "meowpatine" {
			found = true
		}
	}
	if !found {
		t.Fatal("a six should ask for the special animation")
	}
}

func TestGatosActions(t *testing.T) {
	// Raio Laser: 2 damage, and a creature that costs 6 or more is destroyed
	s, _ := cGame(t)
	put(s, 1, "capitao")
	s.Players[0].Hand = []string{"raio_laser", "raio_laser"}
	act(t, s, "a", Action{Type: "play", Hand: 0, At: &Aim{Player: 1, Creature: 0}}, env())
	if s.Players[1].Field[0].Hp != 3 {
		t.Fatalf("laser left %d", s.Players[1].Field[0].Hp)
	}
	put(s, 1, "meowpatine")
	act(t, s, "a", Action{Type: "play", Hand: 0, At: &Aim{Player: 1, Creature: 1}}, env())
	if len(s.Players[1].Field) != 1 {
		t.Fatal("the red dot should destroy the emperor")
	}

	// Campo de Força stops all the damage to a creature, but not to the player
	s2, g2 := cGame(t)
	c := put(s2, 1, "capitao")
	s2.Players[1].Support = []*Trap{{UID: 90, Card: "campo_forca"}}
	hp := s2.Players[1].Hp
	g2.hurt(1, 5, 0)
	if s2.Players[1].Hp != hp-5 || len(s2.Players[1].Support) != 1 {
		t.Fatal("the shield is for creatures only")
	}
	g2.hit(1, c, 4)
	if c.Hp != 5 || len(s2.Players[1].Support) != 0 {
		t.Fatalf("creature hp %d", c.Hp)
	}

	// Troca de Coleira swaps two creatures on a 3 or more
	s3, g3 := cGame(t)
	put(s3, 0, "escudeiro")
	put(s3, 1, "capitao")
	s3.Players[0].Hand = []string{"troca_coleira"}
	g3.env = env(4)
	if err := g3.playAt(0, 0, &Aim{Player: 1, Creature: 0}, intp(0)); err != nil {
		t.Fatal(err)
	}
	if s3.Players[0].Field[0].Card != "capitao" || s3.Players[1].Field[0].Card != "escudeiro" {
		t.Fatal("they should have swapped")
	}
	s4, g4 := cGame(t)
	put(s4, 0, "escudeiro")
	put(s4, 1, "capitao")
	s4.Players[0].Hand = []string{"troca_coleira"}
	g4.env = env(2)
	g4.playAt(0, 0, &Aim{Player: 1, Creature: 0}, intp(0))
	if s4.Players[0].Field[0].Card != "escudeiro" {
		t.Fatal("a low die should leave them where they are")
	}

	// Reativar Cápsula: the last creature of the graveyard goes to the hand
	s5, g5 := cGame(t)
	s5.Players[0].Discard = []string{"capitao", "raio_laser"}
	s5.Players[0].Hand = []string{"reativar"}
	g5.play(0, 0)
	if s5.Players[0].Hand[len(s5.Players[0].Hand)-1] != "capitao" {
		t.Fatalf("hand %v", s5.Players[0].Hand)
	}

	// Abdução takes any creature back to the hand
	s6, _ := cGame(t)
	put(s6, 1, "capitao")
	s6.Players[0].Hand = []string{"abducao"}
	act(t, s6, "a", Action{Type: "play", Hand: 0, At: &Aim{Player: 1, Creature: 0}}, env())
	if len(s6.Players[1].Field) != 0 || s6.Players[1].Hand[len(s6.Players[1].Hand)-1] != "capitao" {
		t.Fatal("the creature should be back in the hand")
	}

	// Buraco Negro destroys everything
	s7, g7 := cGame(t)
	put(s7, 0, "capitao")
	put(s7, 1, "capitao")
	s7.Players[0].Hand = []string{"buraco_negro"}
	g7.play(0, 0)
	if len(s7.Players[0].Field)+len(s7.Players[1].Field) != 0 || len(s7.Players[1].Discard) != 1 {
		t.Fatal("everybody should be gone")
	}
}

func TestCustomDecks(t *testing.T) {
	for _, col := range []string{"gatos", "caes"} {
		good := Decks[col]
		if err := validDeck(col, good); err != nil {
			t.Fatal(err)
		}
	}
	bad := append([]string{"billy", "billy"}, Decks["caes"][:28]...)
	if validDeck("caes", bad) == nil {
		t.Fatal("two legendaries accepted")
	}
	if validDeck("gatos", Decks["caes"]) == nil {
		t.Fatal("cards of another collection accepted")
	}
	if validDeck("caes", Decks["caes"][:20]) == nil {
		t.Fatal("a short deck was accepted")
	}
}

func TestChihuahuaAndSheriff(t *testing.T) {
	s, g := cGame(t)
	g.env = env(1)
	s.Players[0].Hand = []string{"chihuahua"}
	g.play(0, 0)
	if len(s.Players[0].Field) != 0 {
		t.Fatal("a 1 makes the 1-life chihuahua shake itself apart")
	}
	s2, g2 := cGame(t)
	g2.env = env(6)
	s2.Players[0].Hand = []string{"chihuahua"}
	g2.play(0, 0)
	if c := s2.Players[0].Field[0]; c.power() != 4 || c.Sick {
		t.Fatalf("power %d", c.power())
	}
	s3, _ := cGame(t)
	put(s3, 0, "capitao")
	sh := put(s3, 1, "basse")
	act(t, s3, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env())
	if sh.Hp != 4-2 {
		t.Fatalf("sheriff hp %d", sh.Hp)
	}
}

func TestDachshundBlowsUp(t *testing.T) {
	s, g := cGame(t)
	mine := put(s, 0, "capitao")
	foe := put(s, 1, "capitao")
	d := put(s, 1, "salsicha")
	g.hit(1, d, 9)
	if mine.Hp != 3 || foe.Hp != 3 {
		t.Fatalf("blast: %d and %d", mine.Hp, foe.Hp)
	}
}

func TestPoodleCheats(t *testing.T) {
	s, g := cGame(t)
	put(s, 0, "poodle")
	g.env = env(2)
	if v := g.roll(0); v != 6 {
		t.Fatalf("own low die became %d", v)
	}
	g.env = env(2)
	if v := g.roll(0); v != 2 {
		t.Fatal("only once a turn")
	}
	s.Players[0].Field[0].Used = false
	s.Players[0].Field[0].Off = true
	g.env = env(2)
	if v := g.roll(0); v != 2 {
		t.Fatal("turned off")
	}
}

func TestPitbullGrowsAndRottweilerPays(t *testing.T) {
	s, _ := cGame(t)
	put(s, 0, "escudeiro")
	pit := put(s, 1, "pitbull")
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: 0}, env())
	if pit.Hp != 2 || pit.Atk != 4 {
		t.Fatalf("pitbull %d/%d", pit.Atk, pit.Hp)
	}
	s2, g2 := cGame(t)
	put(s2, 0, "rottweiler")
	g2.beginTurn(0, false)
	if s2.Players[0].Energy != 11 {
		t.Fatalf("energy %d: one petisco extra", s2.Players[0].Energy)
	}
}

func TestBillyShootsTheOpponents(t *testing.T) {
	s := newGame(t, 3)
	g := &game{s: s, env: env(3)}
	s.Players[0].Hand = []string{"billy"}
	g.play(0, 0)
	lost := (s.StartHp - s.Players[1].Hp) + (s.StartHp - s.Players[2].Hp)
	if lost != 3 {
		t.Fatalf("3 shots, %d points of damage", lost)
	}
	// a six shoots again and asks for the animation
	s2 := newGame(t, 3)
	g2 := &game{s: s2, env: env(6, 2)}
	s2.Players[0].Hand = []string{"billy"}
	g2.play(0, 0)
	lost = (s2.StartHp - s2.Players[1].Hp) + (s2.StartHp - s2.Players[2].Hp)
	if lost != 8 {
		t.Fatalf("8 shots, %d points of damage", lost)
	}
	found := false
	for _, e := range s2.Events {
		if e.Kind == "special" && e.Card == "billy" {
			found = true
		}
	}
	if !found {
		t.Fatal("a six should ask for the special animation")
	}
}

func TestDogActions(t *testing.T) {
	// Sopa: +3 ATQ, and a 1 at the end of the turn sends it back to the hand
	s, g := cGame(t)
	c := put(s, 0, "capitao")
	s.Players[0].Hand = []string{"sopa"}
	if err := g.playAt(0, 0, nil, intp(0)); err != nil || c.power() != 6 {
		t.Fatalf("beans: %v power %d", err, c.power())
	}
	g.env = env(1)
	g.endTurn()
	if len(s.Players[0].Field) != 0 {
		t.Fatal("it should be back in the hand")
	}

	// Duelo: the higher die destroys the other creature, a tie does nothing
	s2, g2 := cGame(t)
	me := put(s2, 0, "capitao")
	foe := put(s2, 1, "capitao")
	s2.Players[0].Hand = []string{"duelo", "duelo", "duelo"}
	g2.env = env(5, 2)
	g2.playAt(0, 0, &Aim{Player: 1, Creature: 0}, intp(0))
	if len(s2.Players[1].Field) != 0 || len(s2.Players[0].Field) != 1 {
		t.Fatal("the higher die should win the duel")
	}
	foe = put(s2, 1, "capitao")
	g2.env = env(3, 3)
	g2.playAt(0, 0, &Aim{Player: 1, Creature: 0}, intp(0))
	if len(s2.Players[1].Field) != 1 || len(s2.Players[0].Field) != 1 {
		t.Fatal("a tie leaves everybody alive")
	}
	g2.env = env(1, 6)
	g2.playAt(0, 0, &Aim{Player: 1, Creature: 0}, intp(0))
	if len(s2.Players[0].Field) != 0 || me.Hp <= 0 {
		t.Fatalf("the lower die loses the creature: %v", s2.Players[0].Field)
	}
	_ = foe

	// Procurado: a bounty on a small creature pays two cards, and the legend runs away from the bath
	s3, g3 := cGame(t)
	target := put(s3, 1, "escudeiro")
	s3.Players[0].Hand = []string{"procurado", "procurado"}
	g3.play(0, 0)
	hand := len(s3.Players[0].Hand)
	g3.by = 1
	g3.hit(1, target, 5)
	if len(s3.Players[0].Hand) != hand+2 {
		t.Fatalf("bounty: hand %d", len(s3.Players[0].Hand))
	}
	put(s3, 1, "billy")
	g3.playAt(0, 0, &Aim{Player: 1, Creature: 0}, nil)
	if len(s3.Players[1].Field) != 0 {
		t.Fatal("Billy should be destroyed on the spot")
	}

	// Emboscada hurts every creature of one opponent
	s4, _ := cGame(t)
	a, b := put(s4, 1, "capitao"), put(s4, 1, "capitao")
	s4.Players[0].Hand = []string{"tocaia"}
	act(t, s4, "a", Action{Type: "play", Hand: 0, At: &Aim{Player: 1, Creature: -1}}, env())
	if a.Hp != 3 || b.Hp != 3 {
		t.Fatalf("hp %d %d", a.Hp, b.Hp)
	}

	// Do Fundo da Cova brings the last dog back with 1 life
	s5, g5 := cGame(t)
	s5.Players[0].Discard = []string{"chihuahua", "raio_laser"}
	s5.Players[0].Hand = []string{"do_fundo"}
	g5.play(0, 0)
	if len(s5.Players[0].Field) != 1 || s5.Players[0].Field[0].Hp != 1 {
		t.Fatalf("revived %v", s5.Players[0].Field)
	}

	// Estouro da Boiada: +2 ATQ for the dogs only
	s6, g6 := cGame(t)
	dog := put(s6, 0, "chihuahua")
	cat := put(s6, 0, "capitao")
	s6.Players[0].Hand = []string{"boiada"}
	g6.play(0, 0)
	if dog.power() != 4 || cat.power() != 3 {
		t.Fatalf("dog %d, other %d", dog.power(), cat.power())
	}
}

func TestPlayingDeadAndTheLasso(t *testing.T) {
	s, g := cGame(t)
	c := put(s, 1, "capitao")
	s.Players[1].Support = []*Trap{{UID: 7, Card: "fingir"}}
	g.hit(1, c, 99)
	if c.Hp != 1 || len(s.Players[1].Field) != 1 {
		t.Fatalf("should survive: hp %d", c.Hp)
	}
	s.Players[0].Hand = []string{"laco"}
	d := put(s, 1, "escudeiro")
	if err := g.playAt(0, 0, &Aim{Player: 1, Creature: 1}, nil); err != nil || !d.Lassoed {
		t.Fatalf("lasso: %v", err)
	}
}

func TestLogsNameTheCard(t *testing.T) {
	s, g := cGame(t)
	put(s, 0, "patrulheiro")
	s.Players[0].Hand = []string{"biscoita"}
	g.play(0, 0)
	found := false
	for _, e := range s.Events {
		if strings.Contains(e.Text, "Biscoita") && strings.Contains(e.Text, "ganharam +2") {
			found = true
		}
	}
	if !found {
		t.Fatal("the log should say which card healed")
	}
}

func TestAbilityToggle(t *testing.T) {
	s, _ := cGame(t)
	put(s, 0, "engenheiro")
	act(t, s, "a", Action{Type: "ability", From: 0}, env())
	if !s.Players[0].Field[0].Off {
		t.Fatal("not turned off")
	}
	put(s, 0, "escudeiro")
	if err := Apply(s, "a", Action{Type: "ability", From: 1}, env()); err == nil {
		t.Fatal("a plain creature has no ability to toggle")
	}
}

func TestAFaceDownReactionStaysHiddenButItsGraveyardIsPublic(t *testing.T) {
	s, g := cGame(t)
	s.Players[0].Hand = []string{"campo_forca"}
	if err := g.play(0, 0); err != nil {
		t.Fatal(err)
	}
	seen := ViewFor(s, "b", t0)
	if _, leaked := seen.Cards["campo_forca"]; leaked {
		t.Fatal("the opponent can see which reaction was set")
	}
	if seen.Players[0].Traps != 1 {
		t.Fatal("the opponent should see that there is one")
	}
	s.Players[0].Discard = []string{"raio_laser"}
	view := ViewFor(s, "b", t0)
	if len(view.Players[0].Graveyard) != 1 || view.Cards["raio_laser"].ID == "" {
		t.Fatal("the graveyard should be public and drawable")
	}
}

func TestPlaymatChoice(t *testing.T) {
	s, _ := cGame(t)
	act(t, s, "b", Action{Type: "mat", Mat: "retro"}, env())
	if s.Players[1].Mat != "retro" {
		t.Fatal("mat not saved")
	}
	if err := Apply(s, "b", Action{Type: "mat", Mat: "nope"}, env()); err == nil {
		t.Fatal("unknown mat accepted")
	}
}

func TestTeams(t *testing.T) {
	s, err := Setup(ids(4), Options{Teams: true, Full: true}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Setup(ids(3), Options{Teams: true, Full: true}, t0); err == nil {
		t.Fatal("teams need four")
	}
	for _, p := range s.Players {
		if err := Apply(s, p.ID, Action{Type: "deck", Collection: "gatos"}, env()); err != nil {
			t.Fatal(err)
		}
	}
	if s.Arena || !s.Teams || s.Crown != -1 {
		t.Fatal("teams are not an arena")
	}
	s.Turn = 0
	for i := range s.Players {
		s.Players[i].Energy, s.Players[i].Hand = 10, nil
	}
	if err := Apply(s, s.Players[0].ID, Action{Type: "attack", From: 0, Player: 2, Target: -1}, env()); err == nil {
		t.Fatal("attacked the partner")
	}
	g := &game{s: s, env: env()}
	if got := g.enemies(0); len(got) != 2 || got[0] != 1 || got[1] != 3 {
		t.Fatalf("enemies %v", got)
	}
	s.Players[1].Hp, s.Players[3].Hp = 1, 1
	g.hurt(1, 5, 0)
	if s.Phase != PhasePlay {
		t.Fatal("one knocked out is not the end")
	}
	g.hurt(3, 5, 0)
	g.settle()
	if s.Phase != PhaseOver || len(s.Winners) != 2 {
		t.Fatalf("phase %s winners %v", s.Phase, s.Winners)
	}
}
