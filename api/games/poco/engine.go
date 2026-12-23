// Package poco is Fundo do Poço, a medieval dice roguelike for one person. A hero goes
// down the nine floors of the well under a castle, one creature per floor. On your turn
// you roll dice from your hand one at a time and may stop whenever you like: the dice on
// the table then turn into damage and shield. Roll a value that is already on the table
// and the turn "estoura" (busts): you get nothing and the creature still acts. Between
// fights you pick new dice and armor to wear, so the hero and the bag become yours.
package poco

import (
	"math/rand/v2"
	"slices"
	"time"
)

const (
	MinPlayers = 1
	MaxPlayers = 1
	HandSize   = 5
	// MinBag is the fewest dice a bag may be thinned to.
	MinBag = 5
)

// Phases of a run.
const (
	PhaseHero   = "hero"   // before the first floor: pick who goes down
	PhaseFight  = "fight"  // against the floor's creature
	PhaseReward = "reward" // after a fight: pick a reward
	PhaseOver   = "over"
)

// RuleError is a broken rule; its message is shown to players (Portuguese).
type RuleError struct{ Msg string }

func (e *RuleError) Error() string { return e.Msg }

func ruleErr(msg string) error { return &RuleError{Msg: msg} }

// Options are the host's lobby settings.
type Options struct {
	// Hard gives every creature more life and a stronger hit.
	Hard bool `json:"hard"`
}

// Die is one die of the bag. ID is unique in the run.
type Die struct {
	ID  int    `json:"id"`
	Def string `json:"def"`
}

// Placed is a rolled die on the table.
type Placed struct {
	Die   int `json:"die"`
	Value int `json:"value"`
}

// Enemy is the creature of the current floor.
type Enemy struct {
	Def   string `json:"def"`
	HP    int    `json:"hp"`
	MaxHP int    `json:"max_hp"`
	Step  int    `json:"step"` // how many times it has acted
	Rage  int    `json:"rage"`
}

// Kinds of reward.
const (
	OptDie  = "die"  // a new die for the bag
	OptGear = "gear" // a piece of armor
	OptHeal = "heal" // some life back
	OptToss = "toss" // throw a die of the bag away
)

// Option is one of the rewards on offer.
type Option struct {
	Type   string `json:"type"`
	Def    string `json:"def,omitempty"`
	Amount int    `json:"amount,omitempty"`
}

// Event is something the last action did, in order, so the screen can show it.
type Event struct {
	Type   string `json:"type"`
	Die    int    `json:"die,omitempty"`
	Value  int    `json:"value,omitempty"`
	Amount int    `json:"amount,omitempty"`
	Values []int  `json:"values,omitempty"`
}

// Event types.
const (
	EvRoll      = "roll"       // Die landed on Value
	EvReroll    = "reroll"     // the clover rolled Die again; it landed on Value
	EvForgiven  = "forgiven"   // the rabbit's foot took the repeated Die off the table
	EvBust      = "bust"       // Die repeated Value: the turn is lost
	EvHit       = "hit"        // the player dealt Amount
	EvShield    = "shield"     // the player gained Amount of shield
	EvHeal      = "heal"       // the player healed Amount
	EvKill      = "kill"       // the creature fell
	EvEnemyHit  = "enemy_hit"  // the creature dealt Amount; Value was blocked
	EvThorns    = "thorns"     // the urchin dealt Amount back
	EvEnemyHeal = "enemy_heal" // the creature healed Amount
	EvRage      = "rage"       // the creature's attacks grew by Amount
	EvJunk      = "junk"       // Amount junk dice went in the bag
	EvStones    = "stones"     // Values are blocked next turn
	EvFloor     = "floor"      // the player reached floor Value
	EvWon       = "won"
	EvDead      = "dead"
)

// Stats are counted along the run, for the score, the end screen and achievements.
type Stats struct {
	Cleared int `json:"cleared"` // creatures beaten
	Turns   int `json:"turns"`
	Busts   int `json:"busts"`
	BestHit int `json:"best_hit"` // most life taken off a creature in one hit
	MaxDice int `json:"max_dice"` // most dice on the table at a stop
	Taken   int `json:"taken"`    // damage taken in the run
	// Earned along the way: see results.go.
	SteadyHand bool `json:"steady_hand,omitempty"`
	CloseCall  bool `json:"close_call,omitempty"`
	Untouched  bool `json:"untouched,omitempty"`
}

// State is a whole run.
type State struct {
	Player string `json:"player"`
	Hard   bool   `json:"hard"`
	Phase  string `json:"phase"`
	Floor  int    `json:"floor"` // 1 to Floors; 0 before the first
	HP     int    `json:"hp"`
	MaxHP  int    `json:"max_hp"`
	Block  int    `json:"block"`
	Bag    []Die  `json:"bag"`
	Hero   string `json:"hero"` // empty until the player picks one
	// Worn is the armor on the hero, one piece per slot; Pack is the armor found and
	// not worn.
	Worn  map[Slot]string `json:"worn"`
	Pack  []string        `json:"pack"`
	Enemy *Enemy          `json:"enemy,omitempty"`
	Met   []string        `json:"met"` // creatures already fought in this run
	Offer []Option        `json:"offer,omitempty"`
	Began time.Time       `json:"began"`

	// The fight. Every die of the bag is in exactly one of Draw, Hand, Table, Spent
	// and Discard.
	Turn    int      `json:"turn"`
	Draw    []int    `json:"draw"` // the order is secret: the next dice come from the end
	Hand    []int    `json:"hand"`
	Table   []Placed `json:"table"`
	Spent   []int    `json:"spent"` // rolled this turn and off the table
	Discard []int    `json:"discard"`
	Stones  []int    `json:"stones"` // values blocked this turn
	// Forgiven: the rabbit's foot was used in this fight. Rerolled: the clover was
	// used this turn. Revenge: the last turn bust, for the horned helm.
	Forgiven   bool `json:"forgiven,omitempty"`
	Rerolled   bool `json:"rerolled,omitempty"`
	Revenge    bool `json:"revenge,omitempty"`
	FightBusts int  `json:"fight_busts"`
	FightTaken int  `json:"fight_taken"`

	Won     bool    `json:"won"`
	Score   int     `json:"score"`
	Stats   Stats   `json:"stats"`
	NextDie int     `json:"next_die"`
	Seq     int     `json:"seq"`    // actions applied
	Events  []Event `json:"events"` // what the last one did
}

// Action is something the player does.
type Action struct {
	Type   string `json:"type"`             // roll, stop, pick, skip, wear
	Die    int    `json:"die,omitempty"`    // roll: the die; pick: the die to throw away
	Choice int    `json:"choice,omitempty"` // pick: which hero or reward, from 0
	Stash  bool   `json:"stash,omitempty"`  // pick: keep the armor in the pack instead of wearing it
	Item   string `json:"item,omitempty"`   // wear: the armor in the pack to put on
}

// Setup starts a run for the room's one player. It begins with the choice of a hero.
func Setup(players []string, o Options, _ *rand.Rand, now time.Time) (*State, error) {
	if len(players) != 1 {
		return nil, ruleErr("Fundo do Poço é para uma pessoa só.")
	}
	return &State{Player: players[0], Hard: o.Hard, Phase: PhaseHero, Worn: map[Slot]string{}, Began: now}, nil
}

func (s *State) addDie(def string) int {
	s.NextDie++
	s.Bag = append(s.Bag, Die{ID: s.NextDie, Def: def})
	return s.NextDie
}

// has reports whether the hero wears the piece of armor.
func (s *State) has(id string) bool {
	def := gear[id]
	return def != nil && s.Worn[def.Slot] == id
}

// owns reports whether the piece is on the hero or in the pack.
func (s *State) owns(id string) bool { return s.has(id) || slices.Contains(s.Pack, id) }

// wear puts a piece of armor on. What was in its slot goes to the pack.
func (s *State) wear(id string) {
	def := gear[id]
	if old := s.Worn[def.Slot]; old != "" {
		s.Pack = append(s.Pack, old)
		if old == gearScales {
			s.MaxHP -= scalesLife
			s.HP = min(s.HP, s.MaxHP)
		}
	}
	if s.Worn == nil {
		s.Worn = map[Slot]string{}
	}
	s.Worn[def.Slot] = id
	if id == gearScales {
		s.MaxHP += scalesLife
	}
}

func (s *State) event(e Event) { s.Events = append(s.Events, e) }

// def is the kind of the bag's die id; nil when the bag has no such die.
func (s *State) def(id int) *DieDef {
	for _, d := range s.Bag {
		if d.ID == id {
			return dice[d.Def]
		}
	}
	return nil
}

// Layer is which third of the well the floor is in, from 0.
func Layer(floor int) int { return min(max(floor-1, 0)/layerFloors, len(layerNames)-1) }

// Guardian reports whether the floor is the last of its layer.
func Guardian(floor int) bool { return floor > 0 && floor%layerFloors == 0 }

// On hard, creatures have a tenth more life (rounded up) and hit for one more.
const (
	hardLife   = 110
	hardAttack = 1
)

// attack is the damage an intent deals now, before the player's shield.
func (s *State) attack(in Intent) int {
	if in.Atk == 0 || s.Enemy == nil {
		return 0
	}
	atk := in.Atk + s.Enemy.Rage
	if s.Hard {
		atk += hardAttack
	}
	return atk
}

// Next is what the creature will do on its turn.
func (s *State) Next() Intent {
	def := foes[s.Enemy.Def]
	return def.Pattern[s.Enemy.Step%len(def.Pattern)]
}

// repeats reports whether rolling v would bust: it is already on the table, as a die
// or as a stone. Blank faces never repeat.
func (s *State) repeats(v int) bool {
	if v == 0 {
		return false
	}
	return slices.Contains(s.Stones, v) || slices.ContainsFunc(s.Table, func(p Placed) bool { return p.Value == v })
}

// Risk is how many of the die's six faces would bust right now.
func (s *State) Risk(def *DieDef) int {
	n := 0
	for _, f := range def.Faces {
		if s.repeats(f) {
			n++
		}
	}
	return n
}

// Tally is what the table is worth if the player stops now: damage before the
// creature's shell, shield and healing.
func (s *State) Tally() (damage, shield, heal int) {
	return s.tally(func(string, int) {})
}

// tally is Tally, telling bonus what each worn piece of armor adds: the crown, which
// doubles the damage, adds 0.
func (s *State) tally(bonus func(gear string, amount int)) (damage, shield, heal int) {
	add := func(id string, amount int) int {
		bonus(id, amount)
		return amount
	}
	for i, p := range s.Table {
		def := s.def(p.Die)
		if def == nil {
			continue
		}
		v := p.Value
		if v == 6 && s.has(gearGold) {
			v += add(gearGold, 6)
		}
		if (p.Value == 1 || p.Value == 2) && s.has(gearThief) {
			v += add(gearThief, 3)
		}
		hit := v
		if s.has(gearEdge) && (def.Kind == KindAttack || def.Kind == KindBoth) {
			hit += add(gearEdge, 1)
		}
		if i == 0 && s.has(gearRun) {
			more := add(gearRun, 2)
			v, hit = v+more, hit+more
		}
		switch def.Kind {
		case KindAttack:
			damage += hit
		case KindShield:
			shield += v
		case KindBoth:
			damage += hit
			shield += v
		case KindHeal:
			heal += v
		}
	}
	if len(s.Table) == 2 && s.has(gearTwins) {
		damage += add(gearTwins, 4)
	}
	if s.has(gearClimb) && s.stairs() {
		damage += add(gearClimb, 8)
	}
	if len(s.Table) >= 4 && s.has(gearCrown) {
		bonus(gearCrown, 0)
		damage *= 2
	}
	if s.Revenge && s.has(gearHorns) {
		damage += add(gearHorns, 12)
	}
	return damage, shield, heal
}

// stairs reports whether three values in a row (like 2, 3 and 4) are on the table.
func (s *State) stairs() bool {
	on := map[int]bool{}
	for _, p := range s.Table {
		if p.Value > 0 {
			on[p.Value] = true
		}
	}
	for v := range on {
		if on[v+1] && on[v+2] {
			return true
		}
	}
	return false
}

// Dealt is what a hit of damage takes off the creature, after its shell.
func (s *State) Dealt(damage int) int {
	if damage <= 0 || s.Enemy == nil {
		return 0
	}
	return max(damage-foes[s.Enemy.Def].Shell, 0)
}

// Bonus is what a worn piece of armor adds to the table right now.
type Bonus struct {
	Gear   string
	Amount int // 0 for the crown, which doubles the damage instead
}

// Bonuses is what the armor adds to Tally, one per piece, in the order it counts.
func (s *State) Bonuses() []Bonus {
	var out []Bonus
	s.tally(func(id string, amount int) {
		if i := slices.IndexFunc(out, func(b Bonus) bool { return b.Gear == id }); i >= 0 {
			out[i].Amount += amount
			return
		}
		out = append(out, Bonus{id, amount})
	})
	return out
}

// Fallout is what the creature's turn would cost if the player stopped now: the life lost,
// and whether the creature falls first or the hero falls.
func (s *State) Fallout() (lost int, kills, falls bool) {
	damage, shield, heal := s.Tally()
	if s.Dealt(damage) >= s.Enemy.HP {
		return 0, true, false
	}
	lost = max(s.attack(s.Next())-s.Block-shield, 0)
	return lost, false, lost >= min(s.HP+heal, s.MaxHP)
}

// Apply runs one action of user's. rng decides every roll, draw and offer.
func Apply(s *State, user string, a Action, rng *rand.Rand) error {
	if user != s.Player {
		return ruleErr("Só quem está descendo o poço pode jogar.")
	}
	if s.Phase == PhaseOver {
		return ruleErr("A descida já acabou.")
	}
	seq, events := s.Seq, s.Events
	s.Seq++
	s.Events = nil
	err := s.apply(a, rng)
	if err != nil {
		// A refused action leaves the run as it was.
		s.Seq, s.Events = seq, events
	}
	return err
}

func (s *State) apply(a Action, rng *rand.Rand) error {
	switch a.Type {
	case "roll":
		return s.roll(a.Die, rng)
	case "stop":
		return s.stop(rng)
	case "pick":
		return s.pick(a, rng)
	case "skip":
		if s.Phase != PhaseReward {
			return ruleErr("Não há prêmio para pular agora.")
		}
		s.descend(rng)
		return nil
	case "wear":
		// Armor is changed between fights, never in the middle of one.
		if s.Phase != PhaseReward {
			return ruleErr("Você só troca de armadura entre um combate e outro.")
		}
		i := slices.Index(s.Pack, a.Item)
		if i < 0 || gear[a.Item] == nil {
			return ruleErr("Essa peça não está na sua mochila.")
		}
		s.Pack = slices.Delete(s.Pack, i, i+1)
		s.wear(a.Item)
		return nil
	}
	return ruleErr("Ação inválida.")
}

func (s *State) roll(id int, rng *rand.Rand) error {
	if s.Phase != PhaseFight {
		return ruleErr("Não há combate agora.")
	}
	i := slices.Index(s.Hand, id)
	def := s.def(id)
	if i < 0 || def == nil {
		return ruleErr("Esse dado não está na sua mão.")
	}
	if def.Kind == KindJunk {
		return ruleErr("Entulho não rola.")
	}
	s.Hand = slices.Delete(s.Hand, i, i+1)
	v := def.Faces[rng.IntN(len(def.Faces))]
	s.event(Event{Type: EvRoll, Die: id, Value: v})
	if s.repeats(v) && s.has(gearLuck) && !s.Rerolled {
		s.Rerolled = true
		v = def.Faces[rng.IntN(len(def.Faces))]
		s.event(Event{Type: EvReroll, Die: id, Value: v})
	}
	if !s.repeats(v) {
		s.Table = append(s.Table, Placed{Die: id, Value: v})
		return nil
	}
	if s.has(gearHood) && !s.Forgiven {
		s.Forgiven = true
		s.Spent = append(s.Spent, id)
		s.event(Event{Type: EvForgiven, Die: id, Value: v})
		return nil
	}

	// Bust: the table is lost and the creature acts.
	s.event(Event{Type: EvBust, Die: id, Value: v})
	s.Stats.Turns++
	s.Stats.Busts++
	s.FightBusts++
	if s.has(gearMail) {
		if _, shield, _ := s.Tally(); shield > 0 {
			s.Block += shield
			s.event(Event{Type: EvShield, Amount: shield})
		}
	}
	s.Spent = append(s.Spent, id)
	s.Revenge = true
	s.endTurn(rng)
	return nil
}

func (s *State) stop(rng *rand.Rand) error {
	if s.Phase != PhaseFight {
		return ruleErr("Não há combate agora.")
	}
	damage, shield, heal := s.Tally()
	s.Revenge = false
	s.Stats.Turns++
	s.Stats.MaxDice = max(s.Stats.MaxDice, len(s.Table))
	if shield > 0 {
		s.Block += shield
		s.event(Event{Type: EvShield, Amount: shield})
	}
	s.heal(heal)
	if damage > 0 {
		dealt := s.Dealt(damage)
		// What goes past the creature's last point of life took nothing off it.
		s.Stats.BestHit = max(s.Stats.BestHit, min(dealt, s.Enemy.HP))
		s.Enemy.HP -= dealt
		s.event(Event{Type: EvHit, Amount: dealt})
	}
	if s.Enemy.HP <= 0 {
		s.beat(rng)
		return nil
	}
	s.endTurn(rng)
	return nil
}

func (s *State) heal(n int) {
	n = min(n, s.MaxHP-s.HP)
	if n > 0 {
		s.HP += n
		s.event(Event{Type: EvHeal, Amount: n})
	}
}

// endTurn is the creature's turn, then the player's next one.
func (s *State) endTurn(rng *rand.Rand) {
	s.Stones = nil
	e := s.Enemy
	in := s.Next()
	e.Step++
	if atk := s.attack(in); atk > 0 {
		blocked := min(atk, s.Block)
		taken := atk - blocked
		s.Block -= blocked
		s.HP -= taken
		s.Stats.Taken += taken
		s.FightTaken += taken
		s.event(Event{Type: EvEnemyHit, Amount: taken, Value: blocked})
		if s.HP <= 0 {
			s.HP = 0
			s.finish(false)
			return
		}
		if taken > 0 && s.has(gearSpikes) {
			e.HP -= 3
			s.event(Event{Type: EvThorns, Amount: 3})
			if e.HP <= 0 {
				s.beat(rng)
				return
			}
		}
	}
	if in.Heal > 0 {
		if n := min(in.Heal, e.MaxHP-e.HP); n > 0 {
			e.HP += n
			s.event(Event{Type: EvEnemyHeal, Amount: n})
		}
	}
	if in.Rage > 0 {
		e.Rage += in.Rage
		s.event(Event{Type: EvRage, Amount: in.Rage})
	}
	if in.Junk > 0 {
		for range in.Junk {
			s.Discard = append(s.Discard, s.addDie(dieJunk))
		}
		s.event(Event{Type: EvJunk, Amount: in.Junk})
	}
	if in.Stones > 0 {
		faces := rng.Perm(6)[:min(in.Stones, 6)]
		for _, f := range faces {
			s.Stones = append(s.Stones, f+1)
		}
		slices.Sort(s.Stones)
		s.event(Event{Type: EvStones, Values: slices.Clone(s.Stones)})
	}
	s.startTurn(rng)
}

// startTurn clears the table and draws a new hand.
func (s *State) startTurn(rng *rand.Rand) {
	s.Turn++
	if !s.has(gearPlate) {
		s.Block = 0
	}
	if s.has(gearHelm) {
		s.Block += 2
	}
	s.Rerolled = false
	s.Discard = append(s.Discard, s.Hand...)
	for _, p := range s.Table {
		s.Discard = append(s.Discard, p.Die)
	}
	s.Discard = append(s.Discard, s.Spent...)
	s.Hand, s.Table, s.Spent = nil, nil, nil
	size := HandSize
	if s.has(gearLeagues) {
		size++
	}
	for len(s.Hand) < size {
		if len(s.Draw) == 0 {
			if len(s.Discard) == 0 {
				break
			}
			s.Draw, s.Discard = s.Discard, nil
			rng.Shuffle(len(s.Draw), func(i, j int) { s.Draw[i], s.Draw[j] = s.Draw[j], s.Draw[i] })
		}
		last := len(s.Draw) - 1
		s.Hand = append(s.Hand, s.Draw[last])
		s.Draw = s.Draw[:last]
	}
}

// startFight meets the floor's creature with a freshly shuffled bag.
func (s *State) startFight(rng *rand.Rand) {
	layer := Layer(s.Floor)
	def := &guardians[layer]
	if !Guardian(s.Floor) {
		var fresh []*EnemyDef
		for i := range creatures[layer] {
			if c := &creatures[layer][i]; !slices.Contains(s.Met, c.ID) {
				fresh = append(fresh, c)
			}
		}
		def = fresh[rng.IntN(len(fresh))]
	}
	s.Met = append(s.Met, def.ID)
	hp := def.HP
	if s.Hard {
		hp = (hp*hardLife + 99) / 100
	}
	s.Enemy = &Enemy{Def: def.ID, HP: hp, MaxHP: hp}
	s.Phase = PhaseFight
	s.Turn, s.Block, s.FightBusts, s.FightTaken = 0, 0, 0, 0
	s.Forgiven, s.Revenge = false, false
	s.Stones, s.Hand, s.Table, s.Spent, s.Discard = nil, nil, nil, nil, nil
	s.Draw = s.Draw[:0]
	for _, d := range s.Bag {
		s.Draw = append(s.Draw, d.ID)
	}
	rng.Shuffle(len(s.Draw), func(i, j int) { s.Draw[i], s.Draw[j] = s.Draw[j], s.Draw[i] })
	s.startTurn(rng)
}

// beat is the creature falling: the run ends at the bottom, or a reward comes.
func (s *State) beat(rng *rand.Rand) {
	s.Enemy.HP = 0
	s.Stats.Cleared = s.Floor
	s.event(Event{Type: EvKill})
	if Guardian(s.Floor) && s.FightBusts == 0 {
		s.Stats.SteadyHand = true
	}
	if s.HP <= 3 {
		s.Stats.CloseCall = true
	}
	if s.FightTaken == 0 {
		s.Stats.Untouched = true
	}
	// The junk a creature threw stays on its floor.
	s.Bag = slices.DeleteFunc(s.Bag, func(d Die) bool { return d.Def == dieJunk })
	s.Block, s.Stones, s.Hand, s.Table, s.Spent, s.Draw, s.Discard = 0, nil, nil, nil, nil, nil, nil
	if s.Floor >= Floors {
		s.finish(true)
		return
	}
	if s.has(gearCloak) {
		s.heal(3)
	}
	s.Phase = PhaseReward
	s.Offer = nil
	if Guardian(s.Floor) {
		s.heal(10)
		for _, c := range pickGear(s, rng, 3, true) {
			s.Offer = append(s.Offer, Option{Type: OptGear, Def: c})
		}
		return
	}
	layer := Layer(s.Floor)
	for _, d := range pickDice(rng, layer, 2) {
		s.Offer = append(s.Offer, Option{Type: OptDie, Def: d})
	}
	switch n := rng.IntN(10); {
	case n < 4:
		s.Offer = append(s.Offer, Option{Type: OptHeal, Amount: 8 + 2*layer})
	case n < 7 && len(s.Bag) > MinBag:
		s.Offer = append(s.Offer, Option{Type: OptToss})
	default:
		if c := pickGear(s, rng, 1, false); len(c) > 0 {
			s.Offer = append(s.Offer, Option{Type: OptGear, Def: c[0]})
		} else {
			s.Offer = append(s.Offer, Option{Type: OptHeal, Amount: 8 + 2*layer})
		}
	}
}

func (s *State) pick(a Action, rng *rand.Rand) error {
	if s.Phase == PhaseHero {
		if a.Choice < 0 || a.Choice >= len(heroList) {
			return ruleErr("Escolha um dos heróis.")
		}
		hero := &heroList[a.Choice]
		s.Hero, s.HP, s.MaxHP = hero.ID, hero.HP, hero.HP
		for _, d := range hero.Dice {
			s.addDie(d)
		}
		s.wear(hero.Gear)
		s.descend(rng)
		return nil
	}
	if s.Phase != PhaseReward {
		return ruleErr("Não há nada para escolher agora.")
	}
	if a.Choice < 0 || a.Choice >= len(s.Offer) {
		return ruleErr("Escolha um dos prêmios.")
	}
	switch opt := s.Offer[a.Choice]; opt.Type {
	case OptGear:
		if a.Stash {
			s.Pack = append(s.Pack, opt.Def)
		} else {
			s.wear(opt.Def)
		}
		if opt.Def == gearScales {
			s.heal(scalesLife)
		}
	case OptDie:
		s.addDie(opt.Def)
	case OptHeal:
		s.heal(opt.Amount)
	case OptToss:
		i := slices.IndexFunc(s.Bag, func(d Die) bool { return d.ID == a.Die })
		if i < 0 {
			return ruleErr("Escolha um dado da sua bolsa para jogar fora.")
		}
		if len(s.Bag) <= MinBag {
			return ruleErr("Sua bolsa já está no mínimo.")
		}
		s.Bag = slices.Delete(s.Bag, i, i+1)
	}
	s.descend(rng)
	return nil
}

// descend goes down one floor and meets its creature.
func (s *State) descend(rng *rand.Rand) {
	s.Offer = nil
	s.Floor++
	s.event(Event{Type: EvFloor, Value: s.Floor})
	s.startFight(rng)
}

func (s *State) finish(won bool) {
	s.Phase, s.Won, s.Offer = PhaseOver, won, nil
	score := 100 * s.Stats.Cleared
	if won {
		score += 200 + 5*s.HP
		s.event(Event{Type: EvWon})
	} else {
		s.event(Event{Type: EvDead})
	}
	if s.Hard {
		score = score * 3 / 2
	}
	s.Score = score
}

// pickGear draws up to n pieces of armor the player doesn't have. With rare, up to two
// of them are rare ones, which only guardians give.
func pickGear(s *State, rng *rand.Rand, n int, rare bool) []string {
	var common, rares []string
	for _, g := range gearList {
		switch {
		case s.owns(g.ID):
		case g.Rare:
			rares = append(rares, g.ID)
		default:
			common = append(common, g.ID)
		}
	}
	shuffle := func(l []string) { rng.Shuffle(len(l), func(i, j int) { l[i], l[j] = l[j], l[i] }) }
	shuffle(common)
	shuffle(rares)
	var out []string
	if rare {
		out = append(out, rares[:min(2, n, len(rares))]...)
	}
	out = append(out, common[:min(n-len(out), len(common))]...)
	return out
}

// pickDice draws n different dice among the layer's rewards, by weight.
func pickDice(rng *rand.Rand, layer, n int) []string {
	var out []string
	for len(out) < n {
		total := 0
		for _, d := range diceList {
			if !slices.Contains(out, d.ID) {
				total += d.Weight[layer]
			}
		}
		if total == 0 {
			break
		}
		at := rng.IntN(total)
		for _, d := range diceList {
			if slices.Contains(out, d.ID) {
				continue
			}
			if at -= d.Weight[layer]; at < 0 {
				out = append(out, d.ID)
				break
			}
		}
	}
	return out
}
