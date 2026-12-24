package neve

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"
)

// What a table of players found unfair, wasteful or untrue, one by one.

// group puts creatures on the map next to the company, and a hero face to face with them.
func group(t *testing.T, s *State, foes ...string) *Place {
	t.Helper()
	h := s.hero(Berila)
	at := h.At
	p := s.Map.add(Place{Kind: KindGroup, At: beside(s, at), Foes: foes})
	s.Map.Tiles[p.At.index()] = Road
	for _, o := range s.Heroes {
		o.Brasa = 0
	}
	s.meet(h, p, at, false)
	return p
}

func TestWhoSleepsAtTheInnStaysThere(t *testing.T) {
	s := onRoad(t)
	town := s.hero(Junco).At
	s.hero(Berila).At = town.around()[0]
	must(t, s, Action{Type: "town", Hero: Junco, Do: "inn"})
	group(t, s, "cavaleiro_afogado")
	s.Haven = Hex{0, 9}
	if with := ViewOf(s, "ana").Meeting.With; slices.Contains(with, Junco) || !slices.Contains(with, Berila) {
		t.Errorf("the meeting counts %v", with)
	}
	must(t, s, Action{Type: "engage", Hero: Berila, How: "fight"}, unlucky())
	if slices.Contains(s.Fight.Heroes, Junco) {
		t.Fatal("Junco was pulled out of bed")
	}
	for _, id := range s.Fight.Heroes {
		s.hero(id).HP = 0
	}
	s.settled(seeded(1))
	if s.hero(Junco).At != town || s.hero(Berila).At != s.Haven {
		t.Errorf("after losing, Junco is at %v and Berila at %v", s.hero(Junco).At, s.hero(Berila).At)
	}
}

func TestNothingIsWasted(t *testing.T) {
	s := onRoad(t)
	h := s.hero(Berila)
	h.Brasa = h.maxBrasa()
	pack(s, pool(RarityCommon, ItemUse)...)
	for i := range s.Map.Seen {
		s.Map.Seen[i] = true
	}
	use := func(id string) Action { return Action{Type: "use", Hero: Berila, Item: id, Ally: Berila} }
	for id, why := range map[string]string{
		"pao_de_viagem": "vida cheia", "mel_de_urze": "vida cheia", "caldo_quente": "vida cheia", "unguento_de_arnica": "vida cheia",
		"sal_bento": "estado ruim", "cha_de_casca": "Brasas cheias", "pergaminho_do_atalho": "já está numa vila", "pergaminho_do_vento_sul": "névoa",
	} {
		refuse(t, s, use(id), why)
	}
	h.At = s.Map.Places[slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Kind == KindFire })].At
	refuse(t, s, use("lenha_seca"), "Fogueira")
	// The same things, once they are of some use.
	h.Status = put(nil, StPoison, 2, false)
	must(t, s, use("unguento_de_arnica"))
	h.HP--
	must(t, s, use("pao_de_viagem"))
	must(t, s, use("pergaminho_do_atalho"))

	brawl(t, s, "salteador", "salteador")
	until(t, s, Berila)
	h.HP = 5
	pack(s, "mel_de_urze", "giz_de_runas")
	s.Fight.Hush = true
	item := func(id string) Action { return Action{Type: "item", Hero: Berila, Item: id, Ally: Berila} }
	refuse(t, s, item("mel_de_urze"), "próxima rodada")
	refuse(t, s, item("giz_de_runas"), "não faz magia")
}

func TestCatalogSaysWhatOnlyHeals(t *testing.T) {
	raw, err := catalogJSON()
	if err != nil {
		t.Fatal(err)
	}
	var c struct {
		Items map[string]struct{ Heals bool }
	}
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	for id, it := range c.Items {
		if want := id == "pao_de_viagem" || id == "mel_de_urze"; it.Heals != want {
			t.Errorf("%s heals: %v", id, it.Heals)
		}
	}
}

func TestSteppingBackKeepsWhatWasWon(t *testing.T) {
	s := onRoad(t)
	id := group(t, s, "salteador", "raposa_gatuna", "raposa_gatuna").ID
	// One creature falls in each of two tries, and the last in a third.
	for range 2 {
		must(t, s, Action{Type: "engage", Hero: Berila, How: "fight"}, unlucky())
		up := s.foesUp()
		s.wound(up[len(up)-1], 99, s.hero(Berila), false, false)
		for _, h := range s.Heroes {
			h.HP = h.maxHP()
		}
		for s.Phase == PhaseFight {
			must(t, s, Action{Type: "flee"}, lucky())
		}
		p := s.Map.place(id)
		if p.Gone || len(p.Foes) != 3 {
			t.Fatalf("the group is %+v", p)
		}
		s.meet(s.hero(Berila), p, s.hero(Berila).At, false)
	}
	must(t, s, Action{Type: "engage", Hero: Berila, How: "fight"}, unlucky())
	if n := len(s.foesUp()); n != 1 {
		t.Fatalf("%d creatures are back", n)
	}
	s.wound(s.foesUp()[0], 99, s.hero(Berila), false, false)
	s.settled(seeded(1))
	if s.Loot == nil || s.Loot.XP != 5*(2+1+1) || s.Loot.Gold != 4*(2+1+1) {
		t.Fatalf("the spoils are %+v, want all three creatures' 20 and 16", s.Loot)
	}
}

func TestAnActionThatChangesNothingIsNotWritten(t *testing.T) {
	now := time.UnixMilli(1_000_000)
	m := &match{rev: 7, state: *onRoad(t)}
	for _, a := range []Action{{Type: "move_on"}, {Type: "depart"}, {Type: "leave", Hero: Berila}} {
		next, err := m.step("ana", true, a, now, seeded(1))
		if err != nil || next != nil || m.state.Changed != 0 {
			t.Errorf("%s: err %v, wrote %v", a.Type, err, next != nil)
		}
	}
	next, err := m.step("ana", true, Action{Type: "end_day", Hero: Berila}, now, seeded(1))
	if err != nil || next == nil {
		t.Fatalf("a real action wasn't written: %v", err)
	}
	var back State
	if err := json.Unmarshal(next, &back); err != nil || back.Changed != now.UnixMilli() || !back.hero(Berila).Done {
		t.Errorf("saved %d, %v", back.Changed, err)
	}
}

func TestShortcutsLeadSomewhere(t *testing.T) {
	found := map[string]int{}
	for seed := range uint64(1500) {
		m := generate(seeded(seed))
		for i := range m.Places {
			p := &m.Places[i]
			if n := shortcuts[p.Def]; n > 0 {
				found[p.Def]++
				if to := m.north(p.At, n); to.Y < p.At.Y+2 {
					t.Fatalf("seed %d: %s at %v only gets to %v", seed, p.Def, p.At, to)
				}
			}
		}
	}
	if len(found) != len(shortcuts) {
		t.Errorf("only found %v", found)
	}
	// A map from before that promise: the text says what really happened.
	s := onRoad(t)
	h := s.hero(Berila)
	gate := s.Map.Places[slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Def == gateIDs[1] })]
	at := gate.At.around()[slices.IndexFunc(gate.At.around(), func(x Hex) bool { return x.Y == gate.At.Y-1 && terrainCost(s.Map.tile(x)) > 0 })]
	h.At, h.Steps = at, 1
	p := s.Map.add(Place{Kind: KindEvent, At: at, Def: "ponte_de_corda"})
	h.Busy = &Busy{Kind: KindEvent, Place: p.ID}
	h.Brasa = 0
	must(t, s, Action{Type: "choose", Hero: Berila, Option: "atravessar"}, lucky())
	if h.At != at || h.Steps != 3 || !strings.Contains(h.Busy.Text, "2 passos a mais") {
		t.Errorf("Berila at %v with %d steps: %q", h.At, h.Steps, h.Busy.Text)
	}
}

func TestSomeoneStandsInForWhoeverIsAway(t *testing.T) {
	s := onRoad(t)
	s.Players = []string{"ana", "bia", "caio"}
	s.hero(Junco).Owner, s.hero(Nimbo).Owner = "bia", "caio"
	s.Queue, s.Turn = []string{Berila, Nimbo, Junco}, Berila
	m := &match{state: *s}
	at := time.UnixMilli(1_000_000)
	try := func(user string, after time.Duration, a Action) error {
		at = at.Add(after)
		_, err := m.step(user, false, a, at, seeded(1))
		return err
	}
	end := func(id string) Action { return Action{Type: "end_day", Hero: id} }
	row := func(row string) Action { return Action{Type: "row", Hero: Nimbo, Row: row} }
	if err := try("ana", 0, end(Berila)); err != nil {
		t.Fatal(err)
	}
	err := try("bia", 39*time.Second, row("frente"))
	if err == nil || !strings.Contains(err.Error(), "Espere um pouco") {
		t.Fatalf("too early: %v", err)
	}
	if err := try("bia", time.Second, row("frente")); err != nil {
		t.Fatalf("after 40 seconds: %v", err)
	}
	if v := ViewOf(&m.state, "ana"); len(v.Stood) != 1 || v.Stood[Nimbo] != "bia" || v.Changed != at.UnixMilli() {
		t.Errorf("stood %v, changed %d", v.Stood, v.Changed)
	}
	// Bia goes on with no wait; nobody else may.
	if err := try("bia", time.Second, row("tras")); err != nil {
		t.Errorf("Bia has to wait again: %v", err)
	}
	if try("ana", time.Second, end(Nimbo)) == nil {
		t.Error("Ana cut in")
	}
	if err := try("caio", 0, Action{Type: "march", Hero: Nimbo}); err == nil {
		t.Error("a refused action went through")
	} else if m.state.Stood[Nimbo] != "bia" {
		t.Error("a refused action brought Caio back")
	}
	if err := try("caio", 0, row("frente")); err != nil {
		t.Fatal(err)
	}
	if v := ViewOf(&m.state, "ana"); v.Stood == nil || len(v.Stood) != 0 {
		t.Errorf("Caio is back, and stood is %v", v.Stood)
	}
	if try("bia", time.Second, end(Nimbo)) == nil {
		t.Error("Bia still plays for Caio")
	}
	// A match saved before the clock was kept isn't up for grabs.
	m.state.Changed = 0
	if try("bia", time.Hour, end(Nimbo)) == nil {
		t.Error("an old match lets anybody in")
	}
}

func TestFlyersLandInTurns(t *testing.T) {
	for id, moves := range map[string][2]string{"garca_cinzenta": {"Bicada Longa", "Voo Rasante"}, "gargula_de_gelo": {"Casca de Gelo", "Mergulho"}} {
		s := onRoad(t)
		brawl(t, s, id)
		e := s.Fight.Foes[0]
		for i, m := range moves {
			e.Move, e.Target = slices.IndexFunc(e.def().Moves, func(x Move) bool { return x.Name == m }), Berila
			for _, h := range s.Heroes {
				h.HP = h.maxHP()
			}
			s.foeTurn(e, seeded(1))
			if e.Aloft != (i == 1) {
				t.Errorf("%s after %s: aloft %v", id, m, e.Aloft)
			}
			if !strings.Contains(e.def().TraitTxt, m) {
				t.Errorf("%s's text doesn't mention %s", id, m)
			}
		}
		if !s.fightView().Foes[0].Flies {
			t.Errorf("the fight doesn't say %s flies", id)
		}
	}
	s := onRoad(t)
	group(t, s, "sapo_boi", "garca_cinzenta")
	if c := s.meetView().Foes; c[0].Flies || !c[1].Flies {
		t.Errorf("the meeting shows %+v", c)
	}
}

func TestLevelsStopWhereTheyStopHelping(t *testing.T) {
	s := onRoad(t)
	h := s.hero(Berila)
	h.Attr[Vig], h.Attr[For] = maxChance-1, maxChance+2
	s.Loot = &Loot{}
	s.gainXP(h, 20)
	if h.Attr[Vig] != maxChance || h.Attr[For] != maxChance+2 {
		t.Errorf("Vigor %d, Força %d", h.Attr[Vig], h.Attr[For])
	}
	if n := s.Loot.Notes[0]; !strings.HasSuffix(n, ": +5 de vida, +1 Vigor.") {
		t.Errorf("it says %q", n)
	}
	s.gainXP(h, 699-h.XP)
	if h.Level != 7 {
		t.Errorf("level %d with 699 of experience", h.Level)
	}
	s.gainXP(h, 1)
	if h.Level != 8 {
		t.Errorf("level %d with 700", h.Level)
	}
	for _, o := range s.Heroes {
		o.Level = MaxLevel
	}
	s.Loot = nil
	brawl(t, s, "salteador")
	s.wound(s.Fight.Foes[0], 99, h, false, false)
	s.settled(seeded(1))
	if s.Loot.XP != 0 {
		t.Errorf("%d of experience announced to a company with nothing to learn", s.Loot.XP)
	}
}

func TestDefendingPaysOnlyUnderAttack(t *testing.T) {
	s := onRoad(t)
	brawl(t, s, "urso_sonolento", "cavaleiro_afogado")
	h := until(t, s, Berila)
	sparks := h.Sparks
	if s.acts(h).Spark {
		t.Error("the screen promises a Faísca")
	}
	must(t, s, Action{Type: "defend"}, unlucky())
	if h.Sparks != sparks {
		t.Error("a Faísca for waiting")
	}
	until(t, s, Berila)
	s.aimed(h)
	sparks = h.Sparks
	if !s.acts(h).Spark {
		t.Error("the screen promises nothing")
	}
	s.Fight.Again = Berila // the hourglass: one attack isn't worth two sparks
	must(t, s, Action{Type: "defend"}, unlucky())
	must(t, s, Action{Type: "defend", Hero: Berila}, unlucky())
	if h.Sparks != sparks+1 {
		t.Errorf("%d Faíscas, want 1", h.Sparks-sparks)
	}
	// A creature's turn is what counts, hit or miss.
	s = onRoad(t)
	brawl(t, s, "salteador")
	e := s.Fight.Foes[0]
	e.Move, e.Target = 0, Berila
	s.foeTurn(e, unlucky())
	if !s.Fight.Aimed[Berila] || s.Fight.Aimed[Junco] {
		t.Errorf("went for %v", s.Fight.Aimed)
	}
}

func TestLongFightsTireTheCures(t *testing.T) {
	heal := func(foe string, round int) int {
		s := onRoad(t, Benedita, Berila, Petrucio)
		brawl(t, s, foe)
		h := until(t, s, Benedita)
		s.Fight.Round = round
		b := s.hero(Berila)
		b.HP = 1
		shown := s.acts(h).Abilities[1].Heal[Berila][2]
		s.Events = nil
		must(t, s, Action{Type: "ability", Ability: "especial", Ally: Berila}, lucky())
		if !has(s, EvHeal, func(e Event) bool { return e.Hero == Berila && e.Amount == shown }) {
			t.Errorf("round %d: %d wasn't what was given", round, shown)
		}
		return shown
	}
	if a, b := heal("salteador", 7), heal("salteador", 8); a != 10 || b != 5 {
		t.Errorf("%d in round 7, %d in round 8", a, b)
	}
	if n := heal("ceifador_de_palha", 8); n != 10 {
		t.Errorf("%d against a guardian", n)
	}
}

func TestPrices(t *testing.T) {
	fight := func(region int, foe string) int {
		s := onRoad(t)
		for _, h := range s.Heroes {
			h.At = Hex{4, region*regRows + 2}
		}
		brawl(t, s, foe)
		s.wound(s.Fight.Foes[0], 999, s.hero(Berila), false, false)
		s.settled(seeded(1))
		return s.Loot.Gold
	}
	for _, c := range []struct {
		region int
		foe    string
		want   int
	}{{1, "urso_sonolento", 16}, {2, "sapo_boi", 12}, {3, "gelido", 17}} {
		if n := fight(c.region, c.foe); n != c.want {
			t.Errorf("%s in region %d: %d of gold, want %d", c.foe, c.region+1, n, c.want)
		}
	}
	s := onRoad(t)
	s.Purse, s.Candles = 1000, 0
	h := s.hero(Berila)
	for i, id := range []string{townIDs[0], townIDs[2], townIDs[3]} {
		h.At = s.Map.Places[slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Def == id })].At
		want, had := []int{45, 70, 100}[i], s.Purse
		towns := s.townViews()
		if n := towns[len(towns)-1].Candle; n != want {
			t.Errorf("candle %d shows %d", i+1, n)
		}
		must(t, s, Action{Type: "town", Hero: Berila, Do: "candle"})
		if had-s.Purse != want {
			t.Errorf("candle %d cost %d, want %d", i+1, had-s.Purse, want)
		}
	}
}

func TestNoHurryTakesNoTurn(t *testing.T) {
	s := onRoad(t)
	brawl(t, s, "cavaleiro_afogado", "cavaleiro_afogado")
	h := until(t, s, Nimbo)
	round := s.Fight.Round
	must(t, s, Action{Type: "class"}, unlucky())
	if s.acting() != h || s.Fight.Round != round || s.Fight.Guard[Nimbo] {
		t.Fatal("Nimbo lost the turn, or defends for free")
	}
	s.Events = nil
	must(t, s, Action{Type: "ability", Ability: "basica", Target: s.foesUp()[0].ID}, unlucky())
	if !has(s, EvRoll, func(e Event) bool { return e.Hero == Nimbo && e.Perfect }) {
		t.Error("it wasn't a Perfeito")
	}
}

func TestStunnedOnlyOnce(t *testing.T) {
	s := onRoad(t, Junco, Berila, Petrucio)
	arms(s, s.hero(Junco), "funda_de_pastor")
	brawl(t, s, "urso_sonolento", "ceifador_de_palha")
	bear, boss := s.Fight.Foes[0], s.Fight.Foes[1]
	h := until(t, s, Junco)
	ab := func() AbilityView { return s.acts(h).Abilities[1] }
	if a := ab(); !strings.HasSuffix(a.Text, "Atordoado") || a.Aims[0].Text != "" || !strings.Contains(a.Aims[1].Text, "Atrapalhado (chefes não atordoam)") {
		t.Errorf("the big stone says %+v", a)
	}
	s.afflictFoe(bear, StStunned, 0)
	if !hasStatus(bear.Status, StStunned) {
		t.Fatal("the bear wasn't stunned")
	}
	bear.Status = nil
	s.afflictFoe(bear, StStunned, 0)
	if hasStatus(bear.Status, StStunned) || !hasStatus(bear.Status, StRattled) {
		t.Errorf("the second time: %+v", bear.Status)
	}
	if v := s.fightView().Foes; !v[0].NoStun || !v[1].NoStun {
		t.Error("the screen thinks they can be stunned")
	}
	if a := ab(); !strings.Contains(a.Aims[0].Text, "já ficou Atordoado") {
		t.Errorf("against the bear it says %q", a.Aims[0].Text)
	}
	s.Bag = append(s.Bag, s.thing("pergaminho_do_sono"))
	refuse(t, s, Action{Type: "item", Hero: Junco, Item: "pergaminho_do_sono", Target: bear.ID}, "já ficou Atordoado")

	bear.HP = 0
	if a := ab(); !strings.Contains(a.Text, "chefes não atordoam") {
		t.Errorf("with only the guardian up it says %q", a.Text)
	}
	r := &Roll{Kind: RollAbility, Ability: "especial", Target: boss.ID, Slots: make([]Slot, 3)}
	if by := s.rollView(h, r).ByHits; !strings.Contains(by[3], "chefes não atordoam") {
		t.Errorf("the roll says %q", by[3])
	}
}

func TestSmallMovesAreAChoice(t *testing.T) {
	// Estocada goes past three points of armor.
	s := onRoad(t)
	arms(s, s.hero(Berila), "espada_de_feira")
	brawl(t, s, "cavaleiro_afogado", "ceifador_de_palha")
	h := until(t, s, Berila)
	thrust := h.arm().Abilities[1]
	plain := thrust
	plain.Pierce = 0
	if a, b := s.blow(h, &thrust, s.Fight.Foes[0], 2, false, false), s.blow(h, &plain, s.Fight.Foes[0], 2, false, false); a != b+3 {
		t.Errorf("%d against armor, %d without", a, b)
	}
	// Tiro rápido puts Junco ahead of everyone in the next round, and only in that one.
	h = until(t, s, Junco)
	h.Attr[Pre] = 5
	round := s.Fight.Round
	must(t, s, Action{Type: "ability", Ability: "especial", Target: s.Fight.Foes[0].ID}, unlucky())
	until(t, s, Junco)
	if s.Fight.Round != round+1 || s.Fight.Order[0].Hero != Junco {
		t.Errorf("round %d goes %+v", s.Fight.Round, s.Fight.Order)
	}
	must(t, s, Action{Type: "defend"}, unlucky())
	until(t, s, Junco)
	if s.Fight.Order[0].Hero == Junco {
		t.Error("she is still first")
	}
	// Interpor pays Berila for it.
	until(t, s, Berila)
	b := s.hero(Berila)
	b.Sparks = 0
	must(t, s, Action{Type: "class", Ally: Junco}, unlucky())
	if b.Sparks < 2 {
		t.Errorf("Berila got %d Faíscas", b.Sparks)
	}
}

func TestALostFightCostsThreeDaysAtMost(t *testing.T) {
	s := onRoad(t)
	s.Candles = 0
	brawl(t, s, "cavaleiro_afogado")
	for _, h := range s.Heroes {
		h.HP = 0
	}
	s.settled(seeded(1))
	if s.Day != 4 || s.Stats.DaysLost != 3 {
		t.Errorf("day %d, %d lost", s.Day, s.Stats.DaysLost)
	}
}

func TestTheNightPromisesWhatItGives(t *testing.T) {
	s := onRoad(t)
	h := s.hero(Berila)
	h.At, h.Brasa, h.Acted = Hex{4, 3}, h.maxBrasa(), true
	s.hero(Junco).At, s.hero(Nimbo).At = h.At, h.At
	if n := s.night(h); n != "vida cheia e Brasas cheias" {
		t.Errorf("for someone whole: %q", n)
	}
	h.HP, h.Brasa = h.maxHP()-2, 0
	if n := s.night(h); n != "+2 de vida, +1 Brasa" {
		t.Errorf("two short of full: %q", n)
	}
	s.light(h.At)
	h.HP = h.maxHP()
	if n := s.night(h); n != "junto ao fogo: vida cheia e todas as Brasas" {
		t.Errorf("by the fire: %q", n)
	}
}

func TestALostJourneyHasAnEndingToo(t *testing.T) {
	s := onRoad(t)
	s.finish("")
	e := s.ending()
	if len(e.Lines) != PartySize || strings.Contains(e.Last, "ano que vem") {
		t.Fatalf("%+v", e)
	}
	for i, l := range e.Lines {
		if l.Name != s.Heroes[i].ID || l.Text == "" || l.Text != s.Heroes[i].def().Endings.Lost {
			t.Errorf("%+v", l)
		}
	}
}

func TestWhoElseCouldTry(t *testing.T) {
	s := onRoad(t)
	s.Players = []string{"ana", "bia"}
	s.hero(Nimbo).Owner = "bia"
	h := s.hero(Berila)
	p := s.Map.add(Place{Kind: KindEvent, At: h.At, Def: "carroca_atolada"})
	h.Busy = &Busy{Kind: KindEvent, Place: p.ID}
	c := s.busyView(h, "ana").Choices[0]
	if len(c.Tries) != 2 || c.Tries[0] != (Try{Berila, c.Chance, c.Odds}) || c.Tries[1].Hero != Junco || c.Tries[1].Chance != s.hero(Junco).chance(s, For) {
		t.Errorf("Ana may try with %+v", c.Tries)
	}
	if l := s.busyView(h, "bia").Choices[0].Tries; len(l) != 1 || l[0].Hero != Nimbo {
		t.Errorf("Bia may try with %+v", l)
	}
	s.hero(Junco).At = Hex{h.At.X, h.At.Y + 1}
	if l := s.busyView(h, "ana").Choices[0].Tries; len(l) != 1 {
		t.Errorf("from the next hex: %+v", l)
	}
}

func TestARollSaysWhoItIsFor(t *testing.T) {
	s := onRoad(t, Benedita, Berila, Petrucio)
	brawl(t, s, "cavaleiro_afogado")
	h := until(t, s, Benedita)
	h.Brasa = 1
	foe := s.Fight.Foes[0].ID
	s.Events = nil
	must(t, s, Action{Type: "ability", Ability: "basica", Target: foe}, unlucky())
	if v := ViewOf(s, "ana").Heroes[0].Roll; v == nil || v.Target != foe || v.Ally != "" {
		t.Errorf("the roll shows %+v", v)
	}
	if !has(s, EvRoll, func(e Event) bool { return e.Hero == Benedita && e.Foe == foe }) {
		t.Error("the event doesn't say")
	}
	must(t, s, Action{Type: "reignite", Hero: Benedita}, unlucky())
	until(t, s, Benedita)
	h.Brasa = 1
	must(t, s, Action{Type: "ability", Ability: "especial", Ally: Berila}, unlucky())
	if v := ViewOf(s, "ana").Heroes[0].Roll; v == nil || v.Ally != Berila || v.Target != 0 {
		t.Errorf("the cure shows %+v", v)
	}
	if !has(s, EvRoll, func(e Event) bool { return e.Hero == Benedita && e.Ally == Berila }) {
		t.Error("the cure's event doesn't say")
	}
}

// A roll only stops to ask when a Brasa would change something.
func TestOnlyAsksWhenItMatters(t *testing.T) {
	slots := func(n, hits int) []Slot {
		out := make([]Slot, n)
		for i := range hits {
			out[i].OK = true
		}
		return out
	}
	s := onRoad(t, Berila, Petrucio, Junco)
	h := s.hero(Berila)
	h.Brasa = 2
	for _, r := range []Roll{{Kind: RollAmbush, Need: 2, Slots: slots(3, 2)}, {Kind: RollFlee, Need: 1, Slots: slots(2, 1)}} {
		if s.begin(h, &r) {
			t.Errorf("%s had already worked, and it asks", r.Kind)
		}
		r.Slots = slots(len(r.Slots), 0)
		if !s.begin(h, &r) {
			t.Errorf("%s failed, and nobody is asked", r.Kind)
		}
	}
	if r := (Roll{Kind: RollMarch, Slots: slots(2, 1)}); !s.begin(h, &r) {
		t.Error("each success of a march is a step")
	}
	// The fountain gives more for a Perfeito, and says so.
	well := s.Map.add(Place{Kind: KindEvent, At: h.At, Def: "poco_dos_desejos"})
	r := &Roll{Kind: RollChoice, Need: 1, Option: "moeda", Place: well.ID, Slots: slots(2, 1)}
	if !s.begin(h, r) || s.rollView(h, r).ByHits[2] != "Perfeito: 1 Brasa para cada herói" {
		t.Errorf("the fountain: %q", s.rollView(h, r).ByHits)
	}

	brawl(t, s, "javali_ruivo")
	h = until(t, s, Berila)
	h.Brasa = 2
	arms(s, h, "besta_de_manivela") // Virote: damage, and nothing else for a Perfeito
	e := s.Fight.Foes[0]
	blow := &Roll{Kind: RollAbility, Ability: "basica", Target: e.ID, Slots: slots(h.arm().Abilities[0].Slots, 1)}
	if e.HP = 40; !s.begin(h, blow) {
		t.Error("more damage is worth a Brasa")
	}
	if e.HP = 1; s.begin(h, blow) {
		t.Error("the creature falls either way, and it asks")
	}
}

// When it stops with the work done, it is for something else, and it says what.
func TestSaysWhatABrasaIsStillWorth(t *testing.T) {
	two := []Slot{{OK: true}, {OK: true}, {}}
	s := onRoad(t, Sabia, Berila, Petrucio)
	brawl(t, s, "raposa_gatuna", "raposa_gatuna")
	h, e := until(t, s, Berila), s.Fight.Foes[0]
	h.Brasa, e.HP = 2, 1
	r := &Roll{Kind: RollAbility, Ability: "basica", Target: e.ID, Slots: slices.Clone(two)}
	if got := s.rollView(h, r).Enough; !s.begin(h, r) || got != "Já derruba. Perfeito: 1 Faísca para Sabiá." {
		t.Errorf("with Sabia around: %q", got)
	}
	// But nothing is worth more than the end of the fight.
	s.Fight.Foes[1].HP = 0
	if got := s.rollView(h, r).Enough; s.begin(h, r) || got != "Já acaba com a luta." {
		t.Errorf("the last one falls: %q", got)
	}
	s.Fight.Foes[1].HP = 5
	e.HP = 60
	if got := s.rollView(h, r).Enough; got != "" {
		t.Errorf("it isn't enough yet: %q", got)
	}

	// Without her, what a Perfeito does to a creature that falls anyway is no reason to ask.
	s = onRoad(t, Berila, Petrucio, Junco)
	brawl(t, s, "raposa_gatuna")
	h, e = until(t, s, Berila), s.Fight.Foes[0]
	h.Brasa, e.HP = 2, 1
	r.Target = e.ID
	if h.arm().Abilities[0].Perfect == nil || s.begin(h, r) {
		t.Error("the fox falls, bleeding or not, and it asks")
	}

	// The last ember on a guardian's last blow is an achievement: only when it can be the last.
	s = onRoad(t, Berila, Petrucio, Junco)
	brawl(t, s, guardians[0])
	h, e = until(t, s, Berila), s.Fight.Foes[0]
	h.Brasa, e.HP = 1, 1
	r.Target = e.ID
	if !s.begin(h, r) || !strings.Contains(s.rollView(h, r).Enough, "conquista") {
		t.Error("the achievement is lost without a word")
	}
	if h.Brasa = 3; s.begin(h, r) {
		t.Error("one of three embers isn't the last")
	}
}

// Three creatures side by side leave little room for what each one means to do.
func TestIntentsAreBrief(t *testing.T) {
	for id, def := range foes {
		room := 20
		if def.Elite || def.Guardian > 0 {
			room = 44
		}
		s := onRoad(t)
		brawl(t, s, id)
		e := s.Fight.Foes[0]
		for i := range def.Moves {
			e.Move, e.Target = i, ""
			if m := &def.Moves[i]; !m.All && (m.Power > 0 || m.Need > 0) {
				continue // it says who it is for
			}
			if in := s.intent(e); len([]rune(in.Text)) > room {
				t.Errorf("%s, %s: %q", id, in.Name, in.Text)
			}
		}
	}
}

// Whatever an event gives for enough successes, it gives for all of them, unless it says so:
// that is what lets a roll settle without asking.
func TestEnoughIsEnough(t *testing.T) {
	for id, def := range eventDefs {
		for i := range def.Choices {
			c := &def.Choices[i]
			if c.Need == 0 || c.Need == c.Slots {
				continue
			}
			var after []string
			for _, hits := range []int{c.Need, c.Slots} {
				s := onRoad(t)
				h := s.hero(Berila)
				h.HP, h.Brasa = 5, 0
				for _, o := range s.Heroes {
					o.Brasa = 0
				}
				p := visit(s, h, KindEvent, id)
				s.eventResult(h, p, c, hits, hits == c.Slots, seeded(3))
				b, _ := json.Marshal(s)
				after = append(after, string(b))
			}
			if (after[0] == after[1]) != (c.Best == "") {
				t.Errorf("%s/%s: a Perfeito changes the result: %v; it says %q", id, c.ID, after[0] != after[1], c.Best)
			}
		}
	}
}

func TestAChanceSaysWhatMovedIt(t *testing.T) {
	s := onRoad(t, Junco, Berila, Petrucio)
	brawl(t, s, "corvo_do_restolho")
	h := until(t, s, Junco)
	e := s.Fight.Foes[0]
	e.Met, e.Mark, s.Fight.Boost, h.Status = false, false, false, nil
	a := s.acts(h).Abilities[0].Aims[0]
	if !strings.Contains(a.Why, "Arisco −15%") {
		t.Errorf("%d%% because of %q", a.Chance, a.Why)
	}
	if e.Met = true; strings.Contains(s.acts(h).Abilities[0].Aims[0].Why, "Arisco") {
		t.Error("it is only shy once")
	}
}

func TestNumbersThatMakeAChoice(t *testing.T) {
	for _, id := range []string{"malho_de_ferrador", "machado_dentado", "montante_do_passo", "machado_de_guerra", "cajado_de_ambar"} {
		if m := item(id).Abilities[0].Mod; m > -10 {
			t.Errorf("%s hits hardest with %d%% on each slot: there is nothing to weigh", id, m)
		}
	}
	for id, life := range map[string]int{guardians[0]: 130, guardians[1]: 235} {
		if n := foes[id].Life; n != life {
			t.Errorf("%s has %d of life, want %d", id, n, life)
		}
	}
	if n := foes[guardians[0]].Moves[0].Power; n != 13 {
		t.Errorf("Colher does %d", n)
	}
}
