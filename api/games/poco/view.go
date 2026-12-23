package poco

import (
	"cmp"
	"slices"
)

// DieView is a die with everything the screen shows about it.
type DieView struct {
	ID    int    `json:"id"`
	Def   string `json:"def"`
	Name  string `json:"name"`
	Text  string `json:"text"`
	Kind  Kind   `json:"kind"`
	Faces [6]int `json:"faces"`
	// Risk is how many of the six faces would bust right now (a die in the hand).
	Risk int `json:"risk"`
	// Value is the face it landed on (a die on the table).
	Value int `json:"value"`
}

// GearView is a piece of armor as shown.
type GearView struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Text     string `json:"text"`
	Slot     Slot   `json:"slot"`
	SlotName string `json:"slot_name"`
	Rare     bool   `json:"rare"`
}

// SlotView is one place on the hero's body and what is worn there, if anything.
type SlotView struct {
	Slot Slot      `json:"slot"`
	Name string    `json:"name"`
	Gear *GearView `json:"gear"`
}

// HeroView is a hero to pick: their life, the dice they bring and the armor they wear.
type HeroView struct {
	ID   string    `json:"id"`
	Name string    `json:"name"`
	Text string    `json:"text"`
	HP   int       `json:"hp"`
	Dice []DieView `json:"dice"`
	Gear GearView  `json:"gear"`
}

// IntentView is what the creature will do next. Atk already counts its rage.
type IntentView struct {
	Atk    int `json:"atk"`
	Stones int `json:"stones"`
	Junk   int `json:"junk"`
	Heal   int `json:"heal"`
	Rage   int `json:"rage"`
}

// EnemyView is the floor's creature.
type EnemyView struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Text     string     `json:"text"`
	HP       int        `json:"hp"`
	MaxHP    int        `json:"max_hp"`
	Shell    int        `json:"shell"`
	Rage     int        `json:"rage"`
	Guardian bool       `json:"guardian"`
	Intent   IntentView `json:"intent"`
}

// OptionView is a reward on offer.
type OptionView struct {
	Type string    `json:"type"`
	Die  *DieView  `json:"die,omitempty"`
	Gear *GearView `json:"gear,omitempty"`
	// Replaces is what the hero wears where Gear goes, if anything.
	Replaces *GearView `json:"replaces,omitempty"`
	Amount   int       `json:"amount,omitempty"`
}

// TallyView is what stopping now would do. Damage is what the creature would lose.
type TallyView struct {
	Damage int `json:"damage"`
	Shield int `json:"shield"`
	Heal   int `json:"heal"`
	// Lost is the life the creature's turn would then take. Kills: the hit beats the
	// creature, so it never gets that turn. Falls: that turn beats the hero.
	Lost  int  `json:"lost"`
	Kills bool `json:"kills"`
	Falls bool `json:"falls"`
	// Bonuses is what the armor adds to these numbers.
	Bonuses []BonusView `json:"bonuses"`
}

// BonusView is a piece of armor adding to the table. Amount is 0 when it doubles the
// damage instead (the crown).
type BonusView struct {
	Gear   string `json:"gear"`
	Name   string `json:"name"`
	Short  string `json:"short"`
	Amount int    `json:"amount"`
}

// MatchView is the run as its player sees it. The order of the dice still to be drawn
// stays on the server; everything else in a run is in plain sight.
type MatchView struct {
	Phase string `json:"phase"`
	Hard  bool   `json:"hard"`
	// Hero is who the player picked ("" before that), and Heroes the ones to pick from.
	Hero     string     `json:"hero"`
	HeroName string     `json:"hero_name"`
	Heroes   []HeroView `json:"heroes"`
	Floor    int        `json:"floor"`
	Floors   int        `json:"floors"`
	Layer    string     `json:"layer"`
	HP       int        `json:"hp"`
	MaxHP    int        `json:"max_hp"`
	Block    int        `json:"block"`
	Turn     int        `json:"turn"`

	Enemy *EnemyView `json:"enemy"`
	Hand  []DieView  `json:"hand"`
	Table []DieView  `json:"table"`
	// Stones are the values a creature blocked this turn.
	Stones []int     `json:"stones"`
	Tally  TallyView `json:"tally"`
	// Left and Used count the dice still to be drawn and the ones already played.
	Left int `json:"left"`
	Used int `json:"used"`

	Bag []DieView `json:"bag"`
	// Worn has every slot, head to feet; Pack is the armor found and not worn. Armor is
	// changed between fights (CanWear).
	Worn    []SlotView   `json:"worn"`
	Pack    []GearView   `json:"pack"`
	CanWear bool         `json:"can_wear"`
	Offer   []OptionView `json:"offer"`
	// CanToss: the bag is big enough to throw a die away.
	CanToss bool `json:"can_toss"`
	// What the armor still has to give: the hood in this fight and the lucky gloves this
	// turn.
	HoodReady bool `json:"hood_ready"`
	LuckReady bool `json:"luck_ready"`

	Won   bool  `json:"won"`
	Score int   `json:"score"`
	Stats Stats `json:"stats"`

	Seq    int     `json:"seq"`
	Events []Event `json:"events"`
}

func dieView(id int, def *DieDef) DieView {
	return DieView{ID: id, Def: def.ID, Name: def.Name, Text: def.Text, Kind: def.Kind, Faces: def.Faces}
}

func gearView(id string) GearView {
	g := gear[id]
	return GearView{ID: g.ID, Name: g.Name, Text: g.Text, Slot: g.Slot, SlotName: slotNames[g.Slot], Rare: g.Rare}
}

func heroViews() []HeroView {
	out := []HeroView{}
	for _, h := range heroList {
		hv := HeroView{ID: h.ID, Name: h.Name, Text: h.Text, HP: h.HP, Gear: gearView(h.Gear)}
		for _, d := range h.Dice {
			hv.Dice = append(hv.Dice, dieView(0, dice[d]))
		}
		out = append(out, hv)
	}
	return out
}

// ViewOf builds what the player sees.
func ViewOf(s *State) *MatchView {
	v := &MatchView{
		Phase: s.Phase, Hard: s.Hard, Floor: s.Floor, Floors: Floors, Layer: layerNames[Layer(s.Floor)],
		HP: s.HP, MaxHP: s.MaxHP, Block: s.Block, Turn: s.Turn,
		Hand: []DieView{}, Table: []DieView{}, Stones: []int{}, Bag: []DieView{},
		Worn: []SlotView{}, Pack: []GearView{}, Heroes: []HeroView{}, Offer: []OptionView{}, Events: []Event{},
		Left: len(s.Draw), Used: len(s.Discard) + len(s.Spent),
		CanToss: len(s.Bag) > MinBag, CanWear: s.Phase == PhaseReward, Hero: s.Hero,
		Tally: TallyView{Bonuses: []BonusView{}}, Won: s.Won, Score: s.Score, Stats: s.Stats, Seq: s.Seq,
	}
	if s.Events != nil {
		v.Events = s.Events
	}
	if s.Stones != nil {
		v.Stones = s.Stones
	}
	for _, d := range s.Bag {
		v.Bag = append(v.Bag, dieView(d.ID, dice[d.Def]))
	}
	// The bag reads in the catalogue's order, never in the order it will be drawn.
	order := map[string]int{}
	for i, d := range diceList {
		order[d.ID] = i
	}
	slices.SortStableFunc(v.Bag, func(a, b DieView) int { return cmp.Compare(order[a.Def], order[b.Def]) })
	if s.Phase == PhaseHero {
		v.Heroes = heroViews()
	}
	if h := heroes[s.Hero]; h != nil {
		v.HeroName = h.Name
	}
	for _, slot := range slots {
		sv := SlotView{Slot: slot, Name: slotNames[slot]}
		if id := s.Worn[slot]; id != "" {
			g := gearView(id)
			sv.Gear = &g
		}
		v.Worn = append(v.Worn, sv)
	}
	for _, id := range s.Pack {
		v.Pack = append(v.Pack, gearView(id))
	}
	for _, o := range s.Offer {
		ov := OptionView{Type: o.Type, Amount: o.Amount}
		switch o.Type {
		case OptDie:
			d := dieView(0, dice[o.Def])
			ov.Die = &d
		case OptGear:
			g := gearView(o.Def)
			ov.Gear = &g
			if old := s.Worn[g.Slot]; old != "" {
				r := gearView(old)
				ov.Replaces = &r
			}
		}
		v.Offer = append(v.Offer, ov)
	}
	if s.Enemy != nil {
		def := foes[s.Enemy.Def]
		ev := &EnemyView{
			ID: def.ID, Name: def.Name, Text: def.Text, HP: s.Enemy.HP, MaxHP: s.Enemy.MaxHP,
			Shell: def.Shell, Rage: s.Enemy.Rage, Guardian: Guardian(s.Floor),
		}
		if s.Phase == PhaseFight {
			in := s.Next()
			ev.Intent = IntentView{Atk: s.attack(in), Stones: in.Stones, Junk: in.Junk, Heal: in.Heal, Rage: in.Rage}
		}
		v.Enemy = ev
	}
	if s.Phase != PhaseFight {
		return v
	}
	for _, id := range s.Hand {
		def := s.def(id)
		d := dieView(id, def)
		d.Risk = s.Risk(def)
		v.Hand = append(v.Hand, d)
	}
	for _, p := range s.Table {
		d := dieView(p.Die, s.def(p.Die))
		d.Value = p.Value
		v.Table = append(v.Table, d)
	}
	damage, shield, heal := s.Tally()
	v.Tally.Damage, v.Tally.Shield, v.Tally.Heal = s.Dealt(damage), shield, min(heal, s.MaxHP-s.HP)
	v.Tally.Lost, v.Tally.Kills, v.Tally.Falls = s.Fallout()
	for _, b := range s.Bonuses() {
		g := gear[b.Gear]
		v.Tally.Bonuses = append(v.Tally.Bonuses, BonusView{Gear: g.ID, Name: g.Name, Short: g.Short, Amount: b.Amount})
	}
	v.HoodReady = s.has(gearHood) && !s.Forgiven
	v.LuckReady = s.has(gearLuck) && !s.Rerolled
	return v
}
