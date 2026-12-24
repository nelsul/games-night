package neve

import (
	"slices"
	"strings"
	"testing"
)

// What things do besides being worn: they wear, break, get mended, and fall from whoever
// carried them. And the two rows, which say what a weapon reaches.

func TestThingsWearAndBreak(t *testing.T) {
	s := onRoad(t, Petrucio, Teodora, Junco)
	brawl(t, s, "urso_sonolento", "urso_sonolento")
	h := until(t, s, Teodora) // Petrúcio is a Pedreiro: his things last twice as long
	was := h.Weapon.Dur
	must(t, s, Action{Type: "ability", Ability: "basica", Target: s.Fight.Foes[0].ID}, unlucky())
	if h.Weapon.Dur != was-1 {
		t.Errorf("a blow that misses wears too: %d, then %d", was, h.Weapon.Dur)
	}
	h = until(t, s, Teodora)
	h.Weapon.Dur = 1
	must(t, s, Action{Type: "ability", Ability: "basica", Target: s.Fight.Foes[0].ID}, unlucky())
	if !h.Weapon.broken() || h.arm() != fists || !has(s, EvBreak, func(e Event) bool { return e.Hero == Teodora }) || s.Stats.Broken != 1 {
		t.Fatalf("the spear is %+v, and she fights with %s", h.Weapon, h.arm().Name)
	}
	until(t, s, Teodora)
	v := ViewOf(s, "ana")
	if a := v.Fight.Acts.Abilities; a[0].Name != "Soco" || v.Heroes[1].Foreign {
		t.Errorf("with a broken spear the screen offers %+v", a)
	}
	// Nobody's fists wear out.
	must(t, s, Action{Type: "ability", Ability: "basica", Target: s.Fight.Foes[0].ID}, unlucky())
	if h.Weapon.Dur != 0 || s.Stats.Broken != 1 {
		t.Errorf("the fists broke the spear again: %+v", h.Weapon)
	}
}

func TestWhatIsWornTakesTheBlows(t *testing.T) {
	s := onRoad(t, Teodora, Junco, Nimbo)
	brawl(t, s, "javali_ruivo")
	h, e := s.hero(Teodora), s.Fight.Foes[0]
	arms(s, h, "espada_de_feira")
	h.Shield = s.thing("broquel_de_tabua")
	arm, _ := h.armor()
	coat, shield := h.Outfit.Dur, h.Shield.Dur
	e.Move, e.Target = 1, Teodora
	h.HP, h.Life = 500, 500
	s.foeTurn(e, lucky())
	if h.Outfit.Dur != coat-1 || h.Shield.Dur != shield-1 {
		t.Errorf("one blow took %d from the coat and %d from the shield", coat-h.Outfit.Dur, shield-h.Shield.Dur)
	}
	h.Status = nil
	h.Outfit.Dur = 1
	e.Move, e.Target = 1, Teodora
	s.foeTurn(e, lucky())
	h.Status = nil
	if after, _ := h.armor(); after != arm-1 || !h.Outfit.broken() {
		t.Errorf("a torn coat still protects: %d, then %d", arm, after)
	}
	// A miss touches nothing.
	shield = h.Shield.Dur
	e.Move, e.Target = 1, Teodora
	s.foeTurn(e, unlucky())
	if h.Shield.Dur != shield {
		t.Error("a miss wore the shield")
	}
	// A shield behind a weapon for two hands does nothing, and doesn't wear.
	arms(s, h, "lanca_de_colheita")
	if n, _ := h.armor(); n != arm-2 || h.shield() != nil {
		t.Errorf("with a spear in both hands, %d of armor", n)
	}
	e.Move, e.Target = 1, Teodora
	s.foeTurn(e, lucky())
	if h.Shield.Dur != shield {
		t.Error("the shield on her back took the blow")
	}
	if v := ViewOf(s, "ana").Heroes[0]; v.NoShield == "" || v.Shield == nil {
		t.Error("the screen doesn't say why the shield is no use")
	}
	arms(s, h, "espada_de_feira")
	h.Shield.Dur = 0
	if h.shield() != nil {
		t.Error("a broken shield still works")
	}
}

func TestPedreirosTakeCareOfThings(t *testing.T) {
	s := onRoad(t, Berila, Teodora, Junco)
	b, o := s.hero(Berila), s.hero(Teodora)
	for range 6 {
		s.wear(b, b.Weapon, 1)
		s.wear(o, o.Weapon, 1)
	}
	if b.Weapon.Dur != b.Weapon.Max-3 || o.Weapon.Dur != o.Weapon.Max-6 {
		t.Errorf("after six blows, %d of %d and %d of %d", b.Weapon.Dur, b.Weapon.Max, o.Weapon.Dur, o.Weapon.Max)
	}
	// Two things that wear by turns both do, each at half the pace.
	b.Weapon.Dur, b.Outfit.Dur = b.Weapon.Max, b.Outfit.Max
	for range 6 {
		s.wear(b, b.Weapon, 1)
		s.wear(b, b.Outfit, 1)
	}
	if b.Weapon.Dur != b.Weapon.Max-3 || b.Outfit.Dur != b.Outfit.Max-3 {
		t.Errorf("by turns, %d of %d and %d of %d", b.Weapon.Dur, b.Weapon.Max, b.Outfit.Dur, b.Outfit.Max)
	}
}

func TestSmiths(t *testing.T) {
	s := onRoad(t)
	p := s.Map.village(0)
	h := s.hero(Berila)
	pack(s, "cota_de_malha")
	mail := s.Bag[0]
	mail.Dur, h.Weapon.Dur = 0, h.Weapon.Max/2
	s.Purse = 100
	v := s.townViews()[0]
	if len(v.Mend) != 2 || v.Mend[mail.UID] <= v.Mend[h.Weapon.UID] || v.Mend[mail.UID] > mail.def().Price/2 {
		t.Fatalf("a torn mail costs %d to mend, a worn hammer %d", v.Mend[mail.UID], v.Mend[h.Weapon.UID])
	}
	must(t, s, Action{Type: "town", Hero: Berila, Do: "mend", UID: mail.UID})
	if mail.Dur != mail.Max || s.Purse != 100-v.Mend[mail.UID] {
		t.Errorf("%+v, %d left", mail, s.Purse)
	}
	refuse(t, s, Action{Type: "town", Hero: Berila, Do: "mend", UID: mail.UID}, "não precisa")
	must(t, s, Action{Type: "town", Hero: Berila, Do: "mend", All: true})
	if h.Weapon.Dur != h.Weapon.Max || s.Purse != 100-v.Mend[mail.UID]-v.Mend[h.Weapon.UID] {
		t.Errorf("%+v, %d left", h.Weapon, s.Purse)
	}
	refuse(t, s, Action{Type: "town", Hero: Berila, Do: "mend", All: true}, "inteiro")
	h.Weapon.Dur, s.Purse = 1, 0
	refuse(t, s, Action{Type: "town", Hero: Berila, Do: "mend", UID: h.Weapon.UID}, "custa")
	// Even what costs nothing new costs something to mend, a relic too.
	for _, id := range []string{"broquel_da_alda", "ticao_de_baltazar", "roupa_de_estrada"} {
		x := s.thing(id)
		if x.Dur--; s.mendPrice(p, x) < 1 {
			t.Errorf("mending %s is free", id)
		}
		if x.Dur = 0; s.mendPrice(p, x) > 30 {
			t.Errorf("mending %s costs %d", id, s.mendPrice(p, x))
		}
	}
}

func TestForge(t *testing.T) {
	s := onRoad(t)
	p := s.Map.village(1)
	h := s.hero(Berila)
	h.At = p.At
	s.Purse = 100
	pack(s, "garra_de_fera", "presa_de_fera", "couro_de_fera")
	towns := s.townViews()
	v := towns[len(towns)-1]
	if f := v.Forge[h.Weapon.UID]; f != (ForgeView{10, "presa_de_fera"}) {
		t.Errorf("a weapon: %+v", f)
	}
	if f := v.Forge[h.Outfit.UID]; f != (ForgeView{15, "couro_de_fera"}) {
		t.Errorf("a coat: %+v", f)
	}
	h.Weapon.Dur = 3
	must(t, s, Action{Type: "town", Hero: Berila, Do: "forge"})
	if h.Weapon.Item != "malho_de_ferrador+" || s.Purse != 90 || carries(s, "presa_de_fera") || !carries(s, "garra_de_fera") {
		t.Fatalf("%+v, %d left, the bag has %d", h.Weapon, s.Purse, len(s.Bag))
	}
	if h.Weapon.Max != h.Weapon.def().Dur || h.Weapon.Dur != 3+lasts(RarityCommon)/4 {
		t.Errorf("a better hammer lasts longer: %+v", h.Weapon)
	}
	refuse(t, s, Action{Type: "town", Hero: Berila, Do: "forge"}, "já passou")
	arm, _ := h.armor()
	must(t, s, Action{Type: "town", Hero: Berila, Do: "forge", UID: h.Outfit.UID})
	if after, _ := h.armor(); after != arm+1 {
		t.Errorf("a better coat protects %d, before %d", after, arm)
	}
	// The vein of bronze pays for one, and keeps what the beasts left.
	s.Flags[flagBronze] = 1
	purse := s.Purse
	must(t, s, Action{Type: "town", Hero: Berila, Do: "forge", UID: h.Shield.UID})
	if s.Purse != purse || !carries(s, "garra_de_fera") || s.Flags[flagBronze] != 0 {
		t.Error("the bronze didn't pay")
	}
}

func TestKit(t *testing.T) {
	s := onRoad(t)
	h := s.hero(Berila)
	pack(s, "kit_de_reparo", "kit_de_reparo", "cota_de_malha", "pena_de_corvo")
	use := func(uid int) Action { return Action{Type: "use", Hero: Berila, Item: "kit_de_reparo", UID: uid} }
	refuse(t, s, use(h.Weapon.UID), "inteiro")
	refuse(t, s, use(s.Bag[3].UID), "Escolha uma arma")
	h.Weapon.Dur = 0
	must(t, s, use(h.Weapon.UID))
	if h.Weapon.Dur != (h.Weapon.Max+1)/2 || !h.Acted {
		t.Errorf("%+v, acted %v", h.Weapon, h.Acted)
	}
	s.Bag[1].Dur = 1
	refuse(t, s, use(s.Bag[1].UID), "ação do turno")
	turnOf(s, Junco)
	refuse(t, s, use(s.Bag[1].UID), "ação do turno")
	must(t, s, Action{Type: "use", Hero: Junco, Item: "kit_de_reparo", UID: s.Bag[1].UID})
	refuse(t, s, Action{Type: "use", Hero: Nimbo, Item: "kit_de_reparo", UID: h.Weapon.UID}, "")
	brawl(t, s, "javali_ruivo")
	pack(s, "kit_de_reparo")
	refuse(t, s, Action{Type: "item", Hero: s.acting().ID, Item: "kit_de_reparo", UID: h.Weapon.UID}, "fora de combate")
}

func TestWhatTheEnemyWearsIsWhatFalls(t *testing.T) {
	s := onRoad(t)
	pack(s)
	brawl(t, s, "salteador", "congelado_espada")
	thief, ice := s.Fight.Foes[0], s.Fight.Foes[1]
	if thief.Weapon == nil || thief.Weapon.Dur >= thief.Weapon.Max || thief.Weapon.Dur < 1 {
		t.Fatalf("the thief carries %+v", thief.Weapon)
	}
	if ice.Look == "" || s.hero(ice.Look) != nil || ice.Shield == nil {
		t.Fatalf("the frozen one is %q with %+v", ice.Look, ice.Shield)
	}
	// What it wears protects it, and is on the screen.
	arm, _ := ice.defense()
	if want := ice.Outfit.def().Armor + ice.Shield.def().Armor; arm != want {
		t.Errorf("it has %d of armor, and wears %d", arm, want)
	}
	if v := s.fightView().Foes[1]; v.Armor != arm || v.Weapon.UID != ice.Weapon.UID || v.Look != ice.Look {
		t.Errorf("the screen shows %+v", v)
	}
	ice.Outfit.Dur = 0
	if less, _ := ice.defense(); less >= arm {
		t.Error("a broken armor still protects it")
	}
	ice.Weapon.Dur = 0
	m := &ice.def().Moves[0]
	if n := s.power(ice, m); n >= m.Power+ice.Bonus {
		t.Errorf("with a broken sword it still hits for %d", n)
	}
	sword := thief.Weapon.UID
	for _, e := range s.Fight.Foes {
		s.wound(e, 99, s.hero(Berila), false, false)
	}
	s.settled(seeded(1))
	var got []string
	for _, it := range s.Loot.Items {
		if it.From != "" {
			got = append(got, it.Item)
		}
		if it.Item == ice.Weapon.Item && it.From == ice.def().Name || it.Item == ice.Outfit.Item && it.From == ice.def().Name {
			t.Errorf("what broke was left behind: %+v", it)
		}
	}
	if !slices.Equal(got, []string{"machadinha_de_lenha", "gibao_acolchoado", "broquel_de_tabua"}) {
		t.Errorf("they left %v", got)
	}
	i := slices.IndexFunc(s.Loot.Items, func(it LootItem) bool { return it.UID == sword })
	worn := s.Loot.Items[i].Dur
	must(t, s, Action{Type: "take", Hero: Berila, Index: i})
	if h := s.hero(Berila); h.Weapon.UID != sword || h.Weapon.Dur != worn {
		t.Errorf("it isn't the same axe: %+v", h.Weapon)
	}
}

func TestAnAxeTearsWhatTheyWear(t *testing.T) {
	hit := func(id string) (outfit, weapon int) {
		s := onRoad(t)
		h := s.hero(Berila)
		arms(s, h, id)
		brawl(t, s, "salteador")
		e := s.Fight.Foes[0]
		e.HP, e.Max = 500, 500
		s.Fight.Order, s.Fight.At = []Turn{{Hero: Berila}, {Hero: Junco}, {Foe: e.ID}}, 0
		e.Outfit.Dur, e.Weapon.Dur = 10, 10
		must(t, s, Action{Type: "ability", Ability: "especial", Target: e.ID}, lucky())
		return 10 - e.Outfit.Dur, 10 - e.Weapon.Dur
	}
	sword, _ := hit("espada_de_feira")
	axe, blade := hit("machadinha_de_lenha")
	if sword != 1 || axe != 2 || blade < 1 {
		t.Errorf("a sword takes %d from a coat, an axe %d and %d from the weapon", sword, axe, blade)
	}
}

func TestBeastsLeaveWhatASmithTakes(t *testing.T) {
	left := map[string]bool{}
	for seed := range uint64(60) {
		s := onRoad(t)
		brawl(t, s, "raposa_gatuna", "javali_ruivo", "corvo_do_restolho")
		for _, e := range s.Fight.Foes {
			e.HP = 0
		}
		s.settled(seeded(seed))
		for _, it := range s.Loot.Items {
			if it.def().Kind == ItemStuff {
				left[it.Item] = true
			}
		}
	}
	if len(left) != 3 {
		t.Errorf("sixty fights left %v", left)
	}
	for id, def := range foes {
		if def.Leaves != "" && (item(def.Leaves) == nil || def.Weapon != "") {
			t.Errorf("%s leaves %s and carries %s", id, def.Leaves, def.Weapon)
		}
		for _, x := range []string{def.Weapon, def.Shield, def.Outfit} {
			if x != "" && item(x) == nil {
				t.Errorf("%s carries %s", id, x)
			}
		}
	}
	for id, by := range frozenGear {
		for r, set := range by {
			for i, x := range set {
				if x == "" && i != 1 || x != "" && item(x) == nil {
					t.Errorf("%s in region %d carries %q", id, r, x)
				}
			}
			if set[1] != "" && item(set[0]).Hands > 1 {
				t.Errorf("%s in region %d has a shield and no hand for it", id, r)
			}
		}
	}
}

// With everything broken, the bag is the way out.
func TestRearming(t *testing.T) {
	s := onRoad(t)
	brawl(t, s, "urso_sonolento")
	h := until(t, s, Junco)
	h.Weapon.Dur = 0
	pack(s, "besta_de_mateiro", "cota_de_malha", "pena_de_corvo", "pao_de_viagem", "broquel_de_tabua")
	old := h.Weapon.UID
	s.Fight.Empty[Junco] = true
	equip := func(i int) Action { return Action{Type: "equip", Hero: Junco, UID: s.Bag[i].UID} }
	refuse(t, s, equip(1), "no meio da luta")
	refuse(t, s, equip(2), "no meio da luta")
	refuse(t, s, equip(3), "empunhar")
	refuse(t, s, Action{Type: "equip", Hero: Junco, UID: 9999}, "alforje")
	at := s.Fight.Round*10 + s.Fight.At
	must(t, s, equip(0))
	if h.Weapon.Item != "besta_de_mateiro" || s.inBag(old) < 0 || s.Fight.Empty[Junco] {
		t.Fatalf("%+v, loaded %v", h.Weapon, !s.Fight.Empty[Junco])
	}
	if s.Fight.Round*10+s.Fight.At == at {
		t.Error("it took no turn")
	}
	until(t, s, Junco)
	if a := s.acts(h); a.Load || a.Abilities[0].Off != "" {
		t.Error("it came out of the bag unloaded")
	}
}

func TestCrossbowsAreLoaded(t *testing.T) {
	s := onRoad(t, Jatoba, Berila, Nimbo)
	brawl(t, s, "urso_sonolento")
	h, e := until(t, s, Jatoba), s.Fight.Foes[0]
	refuse(t, s, Action{Type: "load"}, "já está carregada")
	must(t, s, Action{Type: "ability", Ability: "basica", Target: e.ID}, unlucky())
	if !s.Fight.Empty[Jatoba] {
		t.Fatal("it shoots without a bolt")
	}
	until(t, s, Jatoba)
	v := s.fightView()
	if !v.Acts.Load || v.Acts.Abilities[0].Off == "" || v.Acts.Abilities[1].Off != "" || v.Acts.Class.Why == "" || !slices.Contains(v.Empty, Jatoba) {
		t.Errorf("the screen: %+v", v.Acts)
	}
	refuse(t, s, Action{Type: "ability", Ability: "basica", Target: e.ID}, "descarregada")
	refuse(t, s, Action{Type: "class", Target: e.ID}, "descarregada")
	// The stock of it hits, loaded or not.
	must(t, s, Action{Type: "ability", Ability: "especial", Target: e.ID}, unlucky())
	until(t, s, Jatoba)
	must(t, s, Action{Type: "load"})
	until(t, s, Jatoba)
	if s.Fight.Empty[Jatoba] || s.acts(h).Abilities[0].Off != "" {
		t.Error("it was loaded, and it isn't")
	}
}

func TestNaturalWeapons(t *testing.T) {
	s := onRoad(t, Nimbo, Berila, Junco)
	brawl(t, s, "urso_sonolento")
	h := s.hero(Nimbo)
	h.Status = nil
	chance := func(id string) (int, string) {
		arms(s, h, id)
		ab := &h.arm().Abilities[1]
		return s.odds(h, ab, nil, false) - h.attr(s, h.arm().Uses) - ab.Mod, s.why(h, ab, nil, false)
	}
	s.Fight.Boost = false
	if n, why := chance("cajado_nodoso"); n != 0 || strings.Contains(why, "ofício") {
		t.Errorf("a mage with a staff: %d, %q", n, why)
	}
	if n, why := chance("arco_de_teixo"); n != -10 || !strings.Contains(why, "Fora do ofício −10%") {
		t.Errorf("a mage with a bow: %d, %q", n, why)
	}
	if !ViewOf(s, "ana").Heroes[0].Foreign {
		t.Error("the screen doesn't say it")
	}
}

func TestRows(t *testing.T) {
	s := onRoad(t, Petrucio, Teodora, Junco)
	brawl(t, s, "urso_sonolento", "carvoeiro_renegado")
	p, d, j := s.hero(Petrucio), s.hero(Teodora), s.hero(Junco)
	bear, coal := s.Fight.Foes[0], s.Fight.Foes[1]
	if !coal.Back || p.Back || d.Back || !j.Back {
		t.Fatalf("coal %v, Petrúcio %v, Teodora %v, Junco %v", coal.Back, p.Back, d.Back, j.Back)
	}
	for _, c := range []struct {
		who  *Hero
		foe  *Foe
		can  bool
		what string
	}{
		{p, bear, true, "a sword from the front reaches the front"}, {p, coal, false, "but not the back"},
		{d, coal, true, "a spear reaches one row farther"}, {j, coal, true, "a bow reaches anybody"},
	} {
		if s.reachable(c.who, c.foe) != c.can {
			t.Error(c.what)
		}
	}
	until(t, s, Petrucio)
	refuse(t, s, Action{Type: "ability", Ability: "basica", Target: coal.ID}, "atrás dos outros")
	if v := s.fightView(); v.Acts.Abilities[0].Aims[1].Far != "fileira de trás" || v.Rows[Junco] != "tras" || v.Foes[1].Row != "tras" {
		t.Errorf("the screen: %+v, %v", v.Acts.Abilities[0].Aims[1], v.Rows)
	}
	// Stepping back is free, and so is thinking twice; behind, the sword has no reach.
	must(t, s, Action{Type: "row", Row: "tras"})
	if s.acting() != p || !p.Back {
		t.Fatal("it cost him the turn")
	}
	must(t, s, Action{Type: "row", Row: "frente"})
	must(t, s, Action{Type: "row", Row: "tras"})
	refuse(t, s, Action{Type: "ability", Ability: "basica", Target: bear.ID}, "fileira de trás")
	// From behind, a spear still reaches the front, and not the back.
	d.Back, p.Back = true, false
	if !s.reachable(d, bear) || s.reachable(d, coal) {
		t.Error("a spear from the back reaches the front row only")
	}
	// With nobody in front, the back row is the front, for both sides.
	p.Back, d.Back = true, true
	if s.behind(p) || !s.reachable(p, bear) {
		t.Error("with everybody behind, nobody is")
	}
	bear.HP = 0
	if s.shielded(coal) || !s.reachable(p, coal) {
		t.Error("with the bear down there is nobody in front of the coal man")
	}
	refuse(t, s, Action{Type: "row", Hero: Petrucio, Row: "lado"}, "")
}

// Whoever steps back is out of reach of what hits from close: the screen says it turns to
// somebody else, and it does.
func TestSteppingOutOfReach(t *testing.T) {
	s := onRoad(t, Petrucio, Teodora, Junco)
	brawl(t, s, "javali_ruivo")
	e := s.Fight.Foes[0]
	for _, h := range s.Heroes {
		h.HP, h.Life = 500, 500
	}
	for range 40 {
		s.plan(e, seeded(uint64(len(s.Events))))
		if m := e.def().Moves[max(e.Move, 0)]; e.Target == Junco && !m.far() {
			t.Fatal("it means to go through the front row")
		}
		s.emit(Event{Type: EvRound})
	}
	e.Move, e.Target = 1, Petrucio
	s.Fight.Order, s.Fight.At = []Turn{{Hero: Petrucio}, {Foe: e.ID}, {Hero: Teodora}, {Hero: Junco}}, 0
	if in := s.intent(e); in.Target != Petrucio || in.Far {
		t.Fatalf("%+v", in)
	}
	must(t, s, Action{Type: "row", Hero: Petrucio, Row: "tras"})
	in := s.intent(e)
	if in.Target != "" || in.Text != "muda de alvo" || in.Max == 0 {
		t.Errorf("with him behind: %+v", in)
	}
	s.Events = nil
	must(t, s, Action{Type: "defend", Hero: Petrucio}, lucky())
	if !has(s, EvAct, func(ev Event) bool { return ev.Foe == e.ID && ev.Hero == Teodora }) {
		t.Errorf("it went for %+v", s.Events)
	}
	// An arrow doesn't care.
	arrow := &Move{Power: 5, Slots: 2, Far: true}
	found := false
	for i := range uint64(40) {
		found = found || s.prey(arrow, seeded(i)) == Junco
	}
	if !found {
		t.Error("nothing ever aims at the back row")
	}
}

func TestShieldsCoverTheRow(t *testing.T) {
	s := onRoad(t, Berila, Petrucio, Nimbo)
	brawl(t, s, "urso_sonolento")
	h := until(t, s, Berila)
	if c := s.acts(h).Cover; !slices.Equal(c, []string{Petrucio}) {
		t.Errorf("the screen says it covers %v", c)
	}
	must(t, s, Action{Type: "defend"}, unlucky())
	if !hasStatus(s.hero(Petrucio).Status, StProtected) || hasStatus(s.hero(Nimbo).Status, StProtected) {
		t.Error("a shield covers whoever stands beside it, and only them")
	}
	s.hero(Petrucio).Status = nil
	h = until(t, s, Berila)
	s.hero(Petrucio).Status = nil
	h.Shield.Dur = 0
	must(t, s, Action{Type: "defend"}, unlucky())
	if hasStatus(s.hero(Petrucio).Status, StProtected) {
		t.Error("a broken one covers nobody")
	}
	// Blocking something hard wears the hand that struck.
	s = onRoad(t, Berila, Junco, Nimbo)
	brawl(t, s, "salteador")
	h, e := s.hero(Berila), s.Fight.Foes[0]
	s.Fight.Guard[Berila] = true
	h.HP, h.Life = 500, 500
	e.Weapon.Dur, e.Move, e.Target = 10, 0, Berila
	s.foeTurn(e, lucky())
	if e.Weapon.Dur != 8 {
		t.Errorf("the axe has %d of 10 left", e.Weapon.Dur)
	}
}

func TestAKnightInFront(t *testing.T) {
	s := onRoad(t, Petrucio, Junco, Nimbo)
	h := s.hero(Petrucio)
	front, _ := h.armor()
	must(t, s, Action{Type: "row", Hero: Petrucio, Row: "tras"})
	if back, _ := h.armor(); front != back+1 {
		t.Errorf("%d in front, %d behind", front, back)
	}
}

// Bread goes on top of bread: what is used and what beasts leave take one place for each kind.
func TestTheBagPilesUp(t *testing.T) {
	s := onRoad(t)
	s.Bag = nil
	for range 5 {
		s.give("pao_de_viagem")
		s.give("garra_de_fera")
	}
	if n := s.places(); n != 2 {
		t.Fatalf("ten things of two kinds take %d places", n)
	}
	for s.places() < BagSize {
		s.give("espada_de_feira")
	}
	if s.full(s.thing("pao_de_viagem")) || !s.full(s.thing("cha_de_casca")) || !s.full(s.thing("espada_de_feira")) {
		t.Error("only what already has a pile still fits in a full bag")
	}
}

// Whoever asks for something says where: the place shows on the map, and nothing around it.
func TestErrandsSayWhere(t *testing.T) {
	s := onRoad(t)
	p := s.Map.village(0)
	p.Quest = "carta_para_a_carvoaria"
	s.acceptQuest(p, seeded(1))
	to := s.Map.village(1)
	if !s.Map.Seen[to.At.index()] {
		t.Fatal("the village isn't on the map")
	}
	v := ViewOf(s, s.Players[0])
	i := slices.IndexFunc(v.Map.Places, func(q PlaceView) bool { return q.ID == to.ID })
	if i < 0 || !v.Map.Places[i].Quest || v.Quests[0].Place != to.ID {
		t.Errorf("no mark on it: %+v", v.Quests)
	}
}

// A creature that has already acted shows what comes next, so nobody is caught by the fast ones.
func TestTheFastOnesShowTheirHand(t *testing.T) {
	s := onRoad(t, Petrucio, Berila, Nimbo)
	s.startFight(s.Heroes[0], &Fight{Event: -1, From: s.Heroes[0].At}, []string{"lobo_de_cobre"}, nil, seeded(3))
	e := s.Fight.Foes[0]
	if e.def().Speed <= s.hero(Petrucio).attr(s, Pre) || !e.Set {
		t.Fatalf("the wolf hasn't acted: %+v", e)
	}
	in := s.fightView().Foes[0].Intent
	if in == nil || !in.Next || in.Target == "" || in.Max == 0 {
		t.Fatalf("nothing to see coming: %+v", in)
	}
	move, target, round := e.Move, e.Target, s.Fight.Round
	for s.Phase == PhaseFight && s.Fight.Round == round {
		h := s.acting()
		if h.Roll != nil {
			must(t, s, Action{Type: "reignite", Hero: h.ID})
			continue
		}
		must(t, s, Action{Type: "defend", Hero: h.ID})
	}
	if !has(s, EvAct, func(v Event) bool {
		return v.Foe == e.ID && v.Text == e.def().Moves[move].Name && (v.Hero == target || v.Hero == "")
	}) {
		t.Errorf("it did something else than %s on %s", e.def().Moves[move].Name, target)
	}
}

// What nobody wants of a fight's spoils goes for gold at once; relics and what is used stay.
func TestScrap(t *testing.T) {
	s := onRoad(t)
	s.Purse = 0
	s.Phase, s.Loot = PhaseLoot, &Loot{Items: []LootItem{{Thing: s.thing("espada_de_feira")}, {Thing: s.thing("arco_de_nuno")}, {Thing: s.thing("cha_de_casca")}, {Thing: s.thing("cota_de_malha")}}}
	must(t, s, Action{Type: "scrap", Slots: []int{0, 1, 2}})
	l := s.Loot.Items
	if s.Purse == 0 || l[0].By != "ouro" || l[1].By != "" || l[2].By != "" || l[3].By != "" {
		t.Fatalf("%d of gold, %+v", s.Purse, l)
	}
	refuse(t, s, Action{Type: "scrap", Slots: []int{0, 1, 2}}, "nada para desmanchar")
}

// A guardian left half beaten is half whole again by the morning.
func TestGuardiansLickTheirWounds(t *testing.T) {
	s := onRoad(t)
	p := &s.Map.Places[slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Kind == KindGate })]
	_, full, _ := s.strength(p.Foes[0], p.home())
	p.HP = []int{10}
	s.roam(seeded(1))
	if len(p.HP) == 0 || p.HP[0] != 10+full/2 {
		t.Fatalf("%v of %d", p.HP, full)
	}
	s.roam(seeded(1))
	if p.HP != nil {
		t.Errorf("not whole after two nights: %v", p.HP)
	}
}

// The frozen look like their names: a Lanceira is a woman, and nobody has the face of somebody
// in the company.
func TestTheFrozenLookLikeTheirNames(t *testing.T) {
	for id, list := range frozenAs {
		if foes[id] == nil || len(list) <= PartySize {
			t.Errorf("%s has %d bodies", id, len(list))
		}
		for _, h := range list {
			if heroDefs[h] == nil {
				t.Errorf("%s has the body of %q", id, h)
			}
		}
	}
	s := onRoad(t, Teodora, Sabia, Jurema)
	for range 20 {
		if who := s.stranger("congelado_lanca", seeded(1)); who != Benedita {
			t.Fatalf("a Lanceira is %s", who)
		}
	}
}
