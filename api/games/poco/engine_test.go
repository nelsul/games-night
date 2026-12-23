package poco

import (
	"encoding/json"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func testRng() *rand.Rand { return rand.New(rand.NewPCG(7, 11)) }

// testHP is the life of the hero in these tests.
const testHP = 40

// wearing dresses the hero in the given armor, straight onto the body.
func wearing(s *State, ids ...string) {
	s.Worn = map[Slot]string{}
	for _, id := range ids {
		s.Worn[gear[id].Slot] = id
	}
}

// fight is a run in the middle of a fight against foe, with a hand of the given dice,
// an empty table and nothing left to draw.
func fight(t *testing.T, foe string, hand ...string) *State {
	t.Helper()
	s := &State{Player: "p", Hero: "cavaleiro", Phase: PhaseFight, Floor: 1, HP: testHP, MaxHP: testHP, Turn: 1, Worn: map[Slot]string{}}
	def := foes[foe]
	if def == nil {
		t.Fatalf("no creature %q", foe)
	}
	s.Enemy = &Enemy{Def: foe, HP: def.HP, MaxHP: def.HP}
	s.Met = []string{foe}
	for _, d := range hand {
		s.Hand = append(s.Hand, s.addDie(d))
	}
	return s
}

func act(t *testing.T, s *State, a Action) {
	t.Helper()
	if err := Apply(s, "p", a, testRng()); err != nil {
		t.Fatalf("%+v: %v", a, err)
	}
}

func refused(t *testing.T, s *State, user string, a Action, want string) {
	t.Helper()
	before, _ := json.Marshal(s)
	err := Apply(s, user, a, testRng())
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("%+v: got %v, want an error with %q", a, err, want)
	}
	// A refused action is never saved, but it shouldn't half-change the run either.
	if after, _ := json.Marshal(s); string(before) != string(after) {
		t.Fatalf("%+v was refused but changed the run", a)
	}
}

func events(s *State) []string {
	var out []string
	for _, e := range s.Events {
		out = append(out, e.Type)
	}
	return out
}

func TestSetupAndHeroes(t *testing.T) {
	if _, err := Setup([]string{"a", "b"}, Options{}, testRng(), time.Time{}); err == nil {
		t.Fatal("two players were accepted")
	}
	for i, h := range heroList {
		s, err := Setup([]string{"p"}, Options{}, testRng(), time.Time{})
		if err != nil {
			t.Fatal(err)
		}
		if s.Phase != PhaseHero || len(s.Bag) != 0 || s.Hero != "" {
			t.Fatalf("unexpected start: %+v", s)
		}
		if v := ViewOf(s); len(v.Heroes) != len(heroList) || len(v.Heroes[i].Dice) != len(h.Dice) || v.Heroes[i].Gear.ID != h.Gear {
			t.Fatalf("the view doesn't offer the heroes: %+v", v.Heroes)
		}
		refused(t, s, "p", Action{Type: "roll", Die: 1}, "combate")
		refused(t, s, "p", Action{Type: "skip"}, "pular")
		refused(t, s, "p", Action{Type: "pick", Choice: len(heroList)}, "heróis")
		refused(t, s, "x", Action{Type: "pick"}, "Só quem")
		act(t, s, Action{Type: "pick", Choice: i})
		if s.Phase != PhaseFight || s.Floor != 1 || s.Hero != h.ID || s.HP != h.HP || s.MaxHP != h.HP {
			t.Fatalf("%s: phase %s floor %d hero %q life %d", h.Name, s.Phase, s.Floor, s.Hero, s.HP)
		}
		if len(s.Bag) != len(h.Dice) || len(s.Hand) != HandSize || len(s.Draw) != len(h.Dice)-HandSize || !s.has(h.Gear) {
			t.Fatalf("%s: bag %v hand %v draw %v worn %v", h.Name, s.Bag, s.Hand, s.Draw, s.Worn)
		}
		if v := ViewOf(s); v.HeroName != h.Name || len(v.Worn) != len(slots) || len(v.Heroes) != 0 {
			t.Fatalf("%s: view hero %q worn %+v", h.Name, v.HeroName, v.Worn)
		}
	}
}

func TestRollAndBust(t *testing.T) {
	s := fight(t, "goblin", "maca", "maca", "tampa")
	a, b := s.Hand[0], s.Hand[1]
	act(t, s, Action{Type: "roll", Die: a})
	if len(s.Table) != 1 || s.Table[0].Value != 5 || slices.Contains(s.Hand, a) {
		t.Fatalf("table %v hand %v", s.Table, s.Hand)
	}
	refused(t, s, "p", Action{Type: "roll", Die: a}, "não está na sua mão")
	if got := s.Risk(dice["maca"]); got != 6 {
		t.Fatalf("a second Tijolo has risk %d; want 6", got)
	}
	// The second 5 busts: nothing is dealt and the creature still hits.
	act(t, s, Action{Type: "roll", Die: b})
	if got := events(s); !slices.Equal(got, []string{EvRoll, EvBust, EvEnemyHit}) {
		t.Fatalf("events %v", got)
	}
	if s.Enemy.HP != foes["goblin"].HP || s.HP != testHP-3 || s.Stats.Busts != 1 || s.Turn != 2 {
		t.Fatalf("after the bust: foe %d, life %d, busts %d, turn %d", s.Enemy.HP, s.HP, s.Stats.Busts, s.Turn)
	}
	if len(s.Hand) != 3 || len(s.Table) != 0 {
		t.Fatalf("the next turn should draw the three dice again: hand %v table %v", s.Hand, s.Table)
	}
}

func TestBlankFacesNeverRepeat(t *testing.T) {
	s := fight(t, "goblin")
	s.Table = []Placed{{Die: s.addDie("besta"), Value: 0}, {Die: s.addDie("esquiva"), Value: 0}}
	if s.repeats(0) {
		t.Fatal("a blank face repeats")
	}
	if got := s.Risk(dice["besta"]); got != 0 {
		t.Fatalf("risk %d; want 0", got)
	}
}

func TestStop(t *testing.T) {
	s := fight(t, "goblin", "maca", "rodela", "entulho")
	refused(t, s, "p", Action{Type: "roll", Die: s.Hand[2]}, "Entulho")
	act(t, s, Action{Type: "roll", Die: s.Hand[0]})
	act(t, s, Action{Type: "roll", Die: s.Hand[0]})
	if d, sh, _ := s.Tally(); d != 5 || sh != 4 {
		t.Fatalf("tally %d/%d; want 5/4", d, sh)
	}
	act(t, s, Action{Type: "stop"})
	// 5 damage; the creature's 3 is fully blocked by the shield of 4.
	if s.Enemy.HP != foes["goblin"].HP-5 || s.HP != testHP || s.Stats.BestHit != 5 {
		t.Fatalf("foe %d life %d", s.Enemy.HP, s.HP)
	}
	if s.Block != 0 {
		t.Fatalf("shield %d left for the next turn", s.Block)
	}
}

// A hit counts for the best one only by the life it took: what goes past the creature's
// last point doesn't earn "Pancada".
func TestBestHitIsLifeTaken(t *testing.T) {
	big := func(hp int) *State {
		s := fight(t, "dragao")
		for range 3 {
			s.Table = append(s.Table, Placed{Die: s.addDie("besta"), Value: 11})
		}
		s.Enemy.HP = hp
		act(t, s, Action{Type: "stop"})
		return s
	}
	if s := big(20); s.Stats.BestHit != 20 || slices.Contains(s.earned(), achBigHit) {
		t.Fatalf("33 of damage on 20 of life: best hit %d, earned %v", s.Stats.BestHit, s.earned())
	}
	if s := big(40); s.Stats.BestHit != 33 || !slices.Contains(s.earned(), achBigHit) {
		t.Fatalf("33 of damage on 40 of life: best hit %d, earned %v", s.Stats.BestHit, s.earned())
	}
}

// The view says what stopping now would cost, and it is what stopping then does.
func TestFallout(t *testing.T) {
	for _, c := range []struct {
		name         string
		foe, hp      int // life of the creature and of the hero
		block        int
		vals         []int // negative: a shield die
		lost         int
		kills, falls bool
	}{
		{"nothing on the table", 24, 40, 0, nil, 10, false, false},
		{"shield on the table and shield from before", 24, 40, 2, []int{3, -4}, 4, false, false},
		{"all of it blocked", 24, 40, 6, []int{-6}, 0, false, false},
		{"the hit beats the creature first", 3, 4, 0, []int{3}, 0, true, false},
		{"the creature beats the hero", 24, 4, 2, []int{3, -4}, 4, false, true},
		{"one point of life left", 24, 5, 2, []int{3, -4}, 4, false, false},
	} {
		s := fight(t, "lobo")
		s.Enemy.HP, s.Enemy.Step, s.HP, s.Block = c.foe, 1, c.hp, c.block
		for _, v := range c.vals {
			kind := dieSword
			if v < 0 {
				kind, v = dieShield, -v
			}
			s.Table = append(s.Table, Placed{Die: s.addDie(kind), Value: v})
		}
		got := ViewOf(s).Tally
		if got.Lost != c.lost || got.Kills != c.kills || got.Falls != c.falls {
			t.Errorf("%s: %+v", c.name, got)
		}
		act(t, s, Action{Type: "stop"})
		if s.HP != c.hp-c.lost || (s.Phase == PhaseReward) != c.kills || (s.Phase == PhaseOver) != c.falls {
			t.Errorf("%s: after stopping, life %d in phase %s", c.name, s.HP, s.Phase)
		}
	}
}

func TestShell(t *testing.T) {
	s := fight(t, "armadura", "maca")
	act(t, s, Action{Type: "roll", Die: s.Hand[0]})
	if v := ViewOf(s); v.Tally.Damage != 3 || v.Enemy.Shell != 2 {
		t.Fatalf("view shows damage %d shell %d", v.Tally.Damage, v.Enemy.Shell)
	}
	act(t, s, Action{Type: "stop"})
	if s.Enemy.HP != foes["armadura"].HP-3 {
		t.Fatalf("foe at %d", s.Enemy.HP)
	}
}

func TestStones(t *testing.T) {
	s := fight(t, "goblin", "maca")
	s.Stones = []int{5}
	act(t, s, Action{Type: "roll", Die: s.Hand[0]})
	if !slices.Contains(events(s), EvBust) {
		t.Fatalf("rolling a blocked value didn't bust: %v", events(s))
	}
	if len(s.Stones) != 0 {
		t.Fatalf("stones %v stayed for another turn", s.Stones)
	}

	// The slug's first move blocks one value for the next turn only.
	s = fight(t, "aranha")
	act(t, s, Action{Type: "stop"})
	if len(s.Stones) != 1 || s.Stones[0] < 1 || s.Stones[0] > 6 {
		t.Fatalf("stones %v", s.Stones)
	}
}

func TestCharms(t *testing.T) {
	table := func(s *State, vals ...int) {
		s.Table = nil
		for _, v := range vals {
			kind := dieSword
			if v < 0 {
				kind, v = dieShield, -v
			}
			s.Table = append(s.Table, Placed{Die: s.addDie(kind), Value: v})
		}
	}
	for _, c := range []struct {
		charm  string
		vals   []int // negative: a shield die
		damage int
		shield int
		tags   int
		bonus  int // 0 for the crown, which doubles
	}{
		{"", []int{2, 6, -3}, 8, 3, 0, 0},
		{gearEdge, []int{2, 6, -3}, 10, 3, 1, 2},
		{gearThief, []int{2, 6, -1}, 11, 4, 1, 6},
		{gearRun, []int{2, 6, -3}, 10, 3, 1, 2},
		{gearRun, []int{-3, 6}, 6, 5, 1, 2},
		{gearTwins, []int{2, 6}, 12, 0, 1, 4},
		{gearTwins, []int{2, 6, 1}, 9, 0, 0, 0},
		{gearGold, []int{6, -6}, 12, 12, 1, 12},
		{gearClimb, []int{2, -3, 4}, 14, 3, 1, 8},
		{gearClimb, []int{2, -3, 5}, 7, 3, 0, 0},
		{gearCrown, []int{1, 2, 3, 4}, 20, 0, 1, 0},
		{gearCrown, []int{1, 2, 3}, 6, 0, 0, 0},
	} {
		s := fight(t, "goblin")
		if c.charm != "" {
			wearing(s, c.charm)
		}
		table(s, c.vals...)
		if d, sh, _ := s.Tally(); d != c.damage || sh != c.shield {
			t.Errorf("%s with %v: %d damage and %d shield; want %d and %d", c.charm, c.vals, d, sh, c.damage, c.shield)
		}
		// The tag on the table explains the difference the armor makes.
		b := ViewOf(s).Tally.Bonuses
		if len(b) != c.tags || (c.tags == 1 && (b[0].Gear != c.charm || b[0].Short == "" || b[0].Amount != c.bonus)) {
			t.Errorf("%s with %v: bonuses %+v", c.charm, c.vals, b)
		}
	}

	t.Run("capuz da sorte", func(t *testing.T) {
		s := fight(t, "goblin", "maca", "maca", "maca")
		wearing(s, gearHood)
		act(t, s, Action{Type: "roll", Die: s.Hand[0]})
		act(t, s, Action{Type: "roll", Die: s.Hand[0]})
		if !slices.Contains(events(s), EvForgiven) || len(s.Table) != 1 || s.Turn != 1 || !s.Forgiven {
			t.Fatalf("the first repeat wasn't forgiven: %v", events(s))
		}
		if v := ViewOf(s); v.HoodReady {
			t.Fatal("the view still offers the hood")
		}
		act(t, s, Action{Type: "roll", Die: s.Hand[0]})
		if !slices.Contains(events(s), EvBust) {
			t.Fatal("the second repeat of the fight was forgiven too")
		}
	})
	t.Run("luvas da sorte", func(t *testing.T) {
		s := fight(t, "goblin", "maca", "maca")
		wearing(s, gearLuck)
		act(t, s, Action{Type: "roll", Die: s.Hand[0]})
		act(t, s, Action{Type: "roll", Die: s.Hand[0]})
		// It rolls again, and a Tijolo can only repeat again.
		if got := events(s); !slices.Equal(got[:3], []string{EvRoll, EvReroll, EvBust}) {
			t.Fatalf("events %v", got)
		}
	})
	t.Run("cota de malha e elmo de chifres", func(t *testing.T) {
		s := fight(t, "goblin", "rodela", "maca", "maca")
		wearing(s, gearMail, gearHorns)
		for range 3 {
			act(t, s, Action{Type: "roll", Die: s.Hand[0]})
		}
		// The shield of 4 on the table still blocked the creature's 3.
		if s.HP != testHP || !s.Revenge {
			t.Fatalf("life %d revenge %v", s.HP, s.Revenge)
		}
		brick := slices.IndexFunc(s.Hand, func(id int) bool { return s.def(id).ID == "maca" })
		act(t, s, Action{Type: "roll", Die: s.Hand[brick]})
		if d, _, _ := s.Tally(); d != 5+12 {
			t.Fatalf("revenge turn deals %d", d)
		}
		act(t, s, Action{Type: "stop"})
		if s.Revenge {
			t.Fatal("revenge lasted more than a turn")
		}
	})
	t.Run("armadura de espinhos", func(t *testing.T) {
		s := fight(t, "goblin")
		wearing(s, gearSpikes)
		s.Enemy.HP = 2
		act(t, s, Action{Type: "stop"})
		if s.Phase != PhaseReward || s.HP != testHP-3 {
			t.Fatalf("phase %s life %d", s.Phase, s.HP)
		}
	})
	t.Run("couraça e elmo de ferro", func(t *testing.T) {
		s := fight(t, "aranha", "rodela")
		wearing(s, gearPlate, gearHelm)
		act(t, s, Action{Type: "roll", Die: s.Hand[0]})
		act(t, s, Action{Type: "stop"})
		if s.Block != 4+2 {
			t.Fatalf("shield %d; want what was left plus 2", s.Block)
		}
	})
	t.Run("escamas de dragão", func(t *testing.T) {
		s := fight(t, "goblin")
		s.Phase, s.HP = PhaseReward, 20
		wearing(s, gearMail)
		s.Offer = []Option{{Type: OptGear, Def: gearScales}}
		act(t, s, Action{Type: "pick", Choice: 0})
		if s.MaxHP != testHP+12 || s.HP != 32 || !s.has(gearScales) || !slices.Equal(s.Pack, []string{gearMail}) {
			t.Fatalf("life %d of %d, worn %v, pack %v", s.HP, s.MaxHP, s.Worn, s.Pack)
		}
		// Taking them off takes the extra life away, and putting them on again doesn't heal.
		s.Phase, s.HP = PhaseReward, 50
		act(t, s, Action{Type: "wear", Item: gearMail})
		if s.MaxHP != testHP || s.HP != testHP || !slices.Equal(s.Pack, []string{gearScales}) {
			t.Fatalf("without the scales: life %d of %d, pack %v", s.HP, s.MaxHP, s.Pack)
		}
		s.HP = 10
		act(t, s, Action{Type: "wear", Item: gearScales})
		if s.MaxHP != testHP+12 || s.HP != 10 {
			t.Fatalf("with the scales again: life %d of %d", s.HP, s.MaxHP)
		}
	})
}

func TestBeatAndRewards(t *testing.T) {
	s := fight(t, "ratazana", "maca")
	s.Enemy.HP = 5
	s.HP = 30
	junk := s.addDie(dieJunk)
	s.Discard = []int{junk}
	for range 6 {
		s.addDie(dieSword)
	}
	act(t, s, Action{Type: "roll", Die: s.Hand[0]})
	act(t, s, Action{Type: "stop"})
	if s.Phase != PhaseReward || s.Stats.Cleared != 1 || !s.Stats.Untouched {
		t.Fatalf("phase %s stats %+v", s.Phase, s.Stats)
	}
	if s.def(junk) != nil {
		t.Fatal("the junk came along to the next floor")
	}
	if len(s.Offer) != 3 || s.Offer[0].Type != OptDie || s.Offer[1].Type != OptDie || s.Offer[0].Def == s.Offer[1].Def {
		t.Fatalf("offer %+v", s.Offer)
	}
	refused(t, s, "p", Action{Type: "pick", Choice: 3}, "Escolha um dos prêmios")
	bag := len(s.Bag)
	act(t, s, Action{Type: "pick", Choice: 0})
	if len(s.Bag) != bag+1 || s.Floor != 2 || s.Phase != PhaseFight || s.Enemy.HP != s.Enemy.MaxHP {
		t.Fatalf("after the pick: bag %d floor %d phase %s", len(s.Bag), s.Floor, s.Phase)
	}
	if s.Enemy.Def == "ratazana" {
		t.Fatal("met the same creature twice")
	}

	// Throwing a die away needs a die, and a bag above the minimum.
	s.Phase, s.Offer = PhaseReward, []Option{{Type: OptToss}}
	refused(t, s, "p", Action{Type: "pick", Choice: 0, Die: 999}, "Escolha um dado")
	gone := s.Bag[0].ID
	act(t, s, Action{Type: "pick", Choice: 0, Die: gone})
	if s.def(gone) != nil || len(s.Bag) != bag {
		t.Fatal("the die wasn't thrown away")
	}
	s.Phase, s.Offer, s.Bag = PhaseReward, []Option{{Type: OptToss}}, s.Bag[:MinBag]
	refused(t, s, "p", Action{Type: "pick", Choice: 0, Die: s.Bag[0].ID}, "mínimo")
	act(t, s, Action{Type: "skip"})
	if s.Floor != 4 {
		t.Fatalf("floor %d after skipping", s.Floor)
	}
}

func TestGuardianReward(t *testing.T) {
	s := fight(t, "ogro", "maca")
	s.Floor, s.Enemy.HP, s.HP = 3, 1, 20
	act(t, s, Action{Type: "roll", Die: s.Hand[0]})
	act(t, s, Action{Type: "stop"})
	if s.HP != 30 || !s.Stats.SteadyHand {
		t.Fatalf("life %d steady %v", s.HP, s.Stats.SteadyHand)
	}
	rare := 0
	for _, o := range s.Offer {
		if o.Type != OptGear {
			t.Fatalf("a guardian offered %+v", o)
		}
		if gear[o.Def].Rare {
			rare++
		}
	}
	if len(s.Offer) != 3 || rare != 2 {
		t.Fatalf("offer %+v", s.Offer)
	}
}

func TestEndings(t *testing.T) {
	s := fight(t, "dragao", "maca")
	s.Floor, s.Enemy.HP, s.HP, s.Stats.Cleared = Floors, 4, 11, Floors-1
	act(t, s, Action{Type: "roll", Die: s.Hand[0]})
	act(t, s, Action{Type: "stop"})
	if s.Phase != PhaseOver || !s.Won || s.Score != 900+200+55 {
		t.Fatalf("phase %s won %v score %d", s.Phase, s.Won, s.Score)
	}
	refused(t, s, "p", Action{Type: "stop"}, "já acabou")
	o := s.Outcome()
	if o == nil || o.Ranked || len(o.Results) != 1 || !o.Results[0].Won || *o.Results[0].Score != 1155 || o.Results[0].Place != 0 {
		t.Fatalf("outcome %+v", o)
	}
	if !slices.Contains(o.Earned["p"], achBottom) || !slices.Contains(o.Earned["p"], achKnight) || slices.Contains(o.Earned["p"], achHard) || slices.Contains(o.Earned["p"], achArcher) {
		t.Fatalf("earned %v", o.Earned)
	}
	if o.Summary != "O Cavaleiro chegou ao fundo do poço com 11 de vida" {
		t.Fatalf("summary %q", o.Summary)
	}

	s = fight(t, "lobo")
	s.Floor, s.HP, s.Hard, s.Stats.Cleared, s.Enemy.Step = 5, 4, true, 4, 1
	if s.Outcome() != nil {
		t.Fatal("an outcome before the end")
	}
	act(t, s, Action{Type: "stop"})
	if s.Phase != PhaseOver || s.Won || s.HP != 0 || s.Score != 600 {
		t.Fatalf("phase %s won %v life %d score %d", s.Phase, s.Won, s.HP, s.Score)
	}
	if o := s.Outcome(); o.Results[0].Won || o.Summary != "O Cavaleiro caiu no andar 5 de 9 no modo difícil, diante de Lobo" {
		t.Fatalf("outcome %+v", o)
	}
}

func TestHard(t *testing.T) {
	s := fight(t, "goblin")
	s.Hard = true
	if got := s.attack(s.Next()); got != 4 {
		t.Fatalf("hard attack %d; want 4", got)
	}
	s.Floor = 0
	s.descend(testRng())
	if def := foes[s.Enemy.Def]; s.Enemy.MaxHP != (def.HP*11+9)/10 {
		t.Fatalf("%s has %d life on hard; base %d", def.Name, s.Enemy.MaxHP, def.HP)
	}
}

// The view never says in which order the dice will come.
func TestViewKeepsTheDrawOrder(t *testing.T) {
	s, _ := Setup([]string{"p"}, Options{}, testRng(), time.Time{})
	act(t, s, Action{Type: "pick", Choice: 0})
	v := ViewOf(s)
	if v.Left != 2 || len(v.Hand) != HandSize || len(v.Bag) != 7 || v.Enemy == nil || v.Enemy.Intent == (IntentView{}) {
		t.Fatalf("view %+v", v)
	}
	for i, d := range v.Bag {
		want := dieSword
		if i >= 4 {
			want = dieShield
		}
		if d.Def != want {
			t.Fatalf("the bag isn't in catalogue order: %v", v.Bag)
		}
	}
	raw, _ := json.Marshal(v)
	if strings.Contains(string(raw), `"draw"`) || strings.Contains(string(raw), `"discard"`) {
		t.Fatalf("the view carries the piles: %s", raw)
	}
}

func TestArmor(t *testing.T) {
	s := fight(t, "goblin")
	s.Phase = PhaseReward
	wearing(s, gearHelm)
	s.Offer = []Option{{Type: OptGear, Def: gearHood}, {Type: OptGear, Def: gearRun}}
	v := ViewOf(s)
	if !v.CanWear || v.Offer[0].Replaces == nil || v.Offer[0].Replaces.ID != gearHelm || v.Offer[1].Replaces != nil || v.Offer[0].Gear.SlotName != "Elmo" {
		t.Fatalf("offer %+v", v.Offer)
	}
	refused(t, s, "p", Action{Type: "wear", Item: gearHood}, "mochila")

	// Stashed: the helm stays on and the hood waits in the pack for the next fight's end.
	act(t, s, Action{Type: "pick", Choice: 0, Stash: true})
	if !s.has(gearHelm) || s.has(gearHood) || !s.owns(gearHood) || s.Phase != PhaseFight {
		t.Fatalf("worn %v pack %v phase %s", s.Worn, s.Pack, s.Phase)
	}
	refused(t, s, "p", Action{Type: "wear", Item: gearHood}, "entre um combate e outro")
	if v := ViewOf(s); v.CanWear || len(v.Pack) != 1 || v.Worn[0].Gear == nil || v.Worn[0].Gear.ID != gearHelm || v.Worn[1].Gear != nil {
		t.Fatalf("view worn %+v pack %+v", v.Worn, v.Pack)
	}
	s.Phase, s.Offer = PhaseReward, []Option{{Type: OptGear, Def: gearRun}}
	seq := s.Seq
	act(t, s, Action{Type: "wear", Item: gearHood})
	if !s.has(gearHood) || !slices.Equal(s.Pack, []string{gearHelm}) || s.Phase != PhaseReward || s.Seq != seq+1 {
		t.Fatalf("after wearing: worn %v pack %v phase %s", s.Worn, s.Pack, s.Phase)
	}
	// Worn at once: an empty slot just takes it.
	act(t, s, Action{Type: "pick", Choice: 0})
	if !s.has(gearRun) || !s.has(gearHood) || len(s.Pack) != 1 {
		t.Fatalf("worn %v pack %v", s.Worn, s.Pack)
	}
	// Nothing the hero already has is offered again.
	for range 50 {
		for _, id := range pickGear(s, testRng(), 3, true) {
			if s.owns(id) {
				t.Fatalf("%s offered again", id)
			}
		}
	}
	wearing(s, gearHelm, gearMail, gearEdge, gearRun)
	s.Phase = PhaseOver
	if !slices.Contains(s.earned(), achFullSet) {
		t.Fatal("four pieces on and no achievement")
	}
}

func TestGlance(t *testing.T) {
	s := fight(t, "goblin")
	g := s.Glance()
	if g.Title != "Andar 1 de 9" || g.Status != "Diante de Goblin" || len(g.Waiting) != 0 || len(g.Shared) != 2 {
		t.Fatalf("glance %+v", g)
	}
}

var kebab = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func TestContent(t *testing.T) {
	for _, d := range diceList {
		if d.Name == "" || d.Text == "" || !kebab.MatchString(d.ID) {
			t.Errorf("die %+v is missing something", d)
		}
	}
	looks := map[Slot]int{}
	for _, g := range gearList {
		if g.Name == "" || g.Text == "" || slotNames[g.Slot] == "" || !kebab.MatchString(g.ID) {
			t.Errorf("armor %+v is missing something", g)
		}
		looks[g.Slot]++
	}
	// A guardian offers three pieces, two of them rare, so every slot has a choice.
	if len(looks) != len(slots) {
		t.Errorf("armor for %d slots; want %d", len(looks), len(slots))
	}
	for _, h := range heroList {
		if h.Name == "" || h.The == "" || h.Text == "" || h.HP <= 0 || gear[h.Gear] == nil || len(h.Dice) < HandSize {
			t.Errorf("hero %+v is missing something", h)
		}
		for _, d := range h.Dice {
			if dice[d] == nil {
				t.Errorf("%s brings %q, which doesn't exist", h.Name, d)
			}
		}
	}
	for l := range creatures {
		// A layer has two floors of creatures and never repeats one.
		if len(creatures[l]) < layerFloors-1 {
			t.Errorf("layer %d has too few creatures", l)
		}
		for _, e := range append(slices.Clone(creatures[l]), guardians[l]) {
			if e.Name == "" || e.Text == "" || e.HP <= 0 || len(e.Pattern) == 0 || foes[e.ID] == nil {
				t.Errorf("creature %+v is missing something", e)
			}
		}
	}
	if len(foes) != 15 || len(dice) != len(diceList) || len(gear) != len(gearList) || len(heroes) != len(heroList) {
		t.Error("an id is used twice")
	}
	seen := map[string]bool{}
	for _, a := range achievements {
		if seen[a.ID] || !kebab.MatchString(a.ID) || a.Name == "" || a.Description == "" {
			t.Errorf("achievement %+v", a)
		}
		seen[a.ID] = true
	}
	for id, w := range dieWorth {
		if dice[id] == nil {
			t.Errorf("the simulated player values %q (%v), which doesn't exist", id, w)
		}
	}
	for id, w := range gearWorth {
		if gear[id] == nil {
			t.Errorf("the simulated player values %q (%v), which doesn't exist", id, w)
		}
	}
}
