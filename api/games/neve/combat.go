package neve

import (
	"math/rand/v2"
	"slices"
	"strings"
)

// Foe is a creature in a fight.
type Foe struct {
	ID     int      `json:"id"`
	Def    string   `json:"def"`
	Level  int      `json:"level"`
	HP     int      `json:"hp"`
	Max    int      `json:"max"`
	Bonus  int      `json:"bonus"` // added to every hit: the difficulty, an omen's region
	Step   int      `json:"step"`
	Turns  int      `json:"turns"` // turns it has had
	Status []Status `json:"status,omitempty"`
	Move   int      `json:"move"`             // this round's move
	Target string   `json:"target,omitempty"` // and who it is for
	Ready  int      `json:"ready,omitempty"`  // what it has been preparing
	Hurt   int      `json:"hurt,omitempty"`   // damage taken since its last turn
	Met    bool     `json:"met,omitempty"`    // someone has attacked it already
	Aloft  bool     `json:"aloft,omitempty"`  // out of reach of close weapons
	Mark   bool     `json:"mark,omitempty"`   // Flecha-guia: the next ally's attack has +20%
	Gold   int      `json:"gold,omitempty"`   // stolen
	Loot   string   `json:"loot,omitempty"`   // stolen
	Belly  *Thing   `json:"belly,omitempty"`  // a hero's weapon, swallowed
	Whose  string   `json:"whose,omitempty"`  // and that hero
	Called bool     `json:"called,omitempty"` // summoned: worth nothing
	Dazed  bool     `json:"dazed,omitempty"`  // it was stunned once in this fight
	Fled   bool     `json:"fled,omitempty"`
	Set    bool     `json:"set,omitempty"`  // it already chose what to do next round
	Back   bool     `json:"back,omitempty"` // it stands in the back row
	// What it carries: it wears like the company's, and whatever didn't break is left behind.
	Weapon *Thing `json:"weapon,omitempty"`
	Shield *Thing `json:"shield,omitempty"`
	Outfit *Thing `json:"outfit,omitempty"`
	Look   string `json:"look,omitempty"` // whose body a frozen warrior has
}

func (f *Foe) def() *FoeDef { return foes[f.Def] }
func (f *Foe) up() bool     { return f.HP > 0 && !f.Fled }

// stuns says the creature can be stunned: never the great ones, and the others only once.
func (f *Foe) stuns() bool { return !f.def().Elite && !f.Dazed }

// Turn is someone's place in the round.
type Turn struct {
	Hero string `json:"hero,omitempty"`
	Foe  int    `json:"foe,omitempty"`
}

// Fight is a battle being fought.
type Fight struct {
	Place  int             `json:"place,omitempty"` // the group, gate or tower; 0 for an event's
	Site   int             `json:"site,omitempty"`  // the site it is a room of
	Event  int             `json:"event,omitempty"`
	Town   int             `json:"town,omitempty"`  // the village it is fought for
	Story  string          `json:"story,omitempty"` // the scene it belongs to
	Empty  map[string]bool `json:"empty"`           // heroes with a crossbow to load
	Region int             `json:"region"`
	Home   int             `json:"home,omitempty"` // the region an omen's creature woke in
	Heroes []string        `json:"heroes"`         // still in it, standing or not
	Left   []string        `json:"left,omitempty"`
	Puller string          `json:"puller"`
	From   Hex             `json:"from"`
	Foes   []*Foe          `json:"foes"`
	Round  int             `json:"round"`
	Order  []Turn          `json:"order"`
	At     int             `json:"at"`
	First  string          `json:"first,omitempty"` // who goes first on round 1: herois, inimigos
	Boost  bool            `json:"boost,omitempty"` // the ambush's +20%
	Used   map[string]bool `json:"used"`
	Guard  map[string]bool `json:"guard"`
	Cover  Cover           `json:"cover"`
	Whet   map[string]int  `json:"whet"`            // extra physical damage, by hero
	Runes  map[string]int  `json:"runes"`           // extra magic damage
	Dealt  map[string]int  `json:"dealt"`           // damage this round, by hero
	Hush   bool            `json:"hush,omitempty"`  // nobody heals this round
	Ready  map[string]bool `json:"ready"`           // Sem Pressa: whose next ability is a Perfeito
	Awake  bool            `json:"awake,omitempty"` // the bear was woken up
	Again  string          `json:"again,omitempty"` // the hourglass: this hero acts twice
	Next   int             `json:"next"`            // the next creature's id
	Aimed  map[string]bool `json:"aimed,omitempty"` // heroes a creature went for since their last turn
	Early  map[string]bool `json:"early,omitempty"` // heroes who go first next round
}

// Cover is a Tanque taking everybody else's blows.
type Cover struct {
	By string `json:"by,omitempty"`
}

func (s *State) foe(id int) *Foe {
	for _, f := range s.Fight.Foes {
		if f.ID == id {
			return f
		}
	}
	return nil
}

// standing lists the fight's heroes on their feet, in the company's order.
func (s *State) standing() []*Hero {
	var out []*Hero
	for _, h := range s.Heroes {
		if h.HP > 0 && slices.Contains(s.Fight.Heroes, h.ID) {
			out = append(out, h)
		}
	}
	return out
}

func (s *State) foesUp() []*Foe {
	var out []*Foe
	for _, f := range s.Fight.Foes {
		if f.up() {
			out = append(out, f)
		}
	}
	return out
}

// strength is how tough a creature comes. An omen's is as strong as the region it woke in,
// home, wherever it catches the company.
func (s *State) strength(id string, home int) (level, hp, bonus int) {
	def, l := foes[id], s.level()
	level, hp, bonus = def.Level, def.Life, l.Damage
	switch def.Region {
	case regionOmen:
		level = 4 + 2*home
		hp += 12 * (level - def.Level)
		bonus += 3 * (level - def.Level) / 2
	case regionIce:
		level = def.Level + 2*home
		hp += 13 * home
		bonus += 9 * home / 2
	}
	hp = (hp*l.Life + 50) / 100
	if id == guardians[2] && s.Flags[flagFerry] > 0 {
		hp -= 20
	}
	return level, hp, bonus
}

// extra is who joins a group of two where the ice has come; "" for everyone else. Up in the last
// region it was always there.
func (s *State) extra(p *Place) string {
	if p == nil || p.Kind != KindGroup || p.For != "" || p.HP != nil || len(p.Foes) != 2 || !s.frozen(p.At) || p.At.region() == regions-1 {
		return ""
	}
	return extras[p.At.region()]
}

// addFoe puts a creature in the fight, with what it carries. life, when above 0, is what it has left.
func (s *State) addFoe(id string, life int, rng *rand.Rand) *Foe {
	level, hp, bonus := s.strength(id, s.Fight.Home)
	s.Fight.Next++
	def := foes[id]
	f := &Foe{ID: s.Fight.Next, Def: id, Level: level, HP: hp, Max: hp, Bonus: bonus, Back: def.Back}
	has := [3]string{def.Weapon, def.Shield, def.Outfit}
	if def.Region == regionIce {
		has = frozenGear[id][s.Fight.Home]
		f.Look = s.stranger(id, rng)
	}
	for i, at := range []**Thing{&f.Weapon, &f.Shield, &f.Outfit} {
		if has[i] != "" {
			*at = s.used(has[i], 35+rng.IntN(35))
		}
	}
	if life > 0 {
		f.HP = min(life, hp)
	}
	s.Fight.Foes = append(s.Fight.Foes, f)
	return f
}

// frozenAs is whose body each of the frozen may have: their names say a man or a woman.
var frozenAs = map[string][]string{
	"congelado_espada": {"cavaleiro", "besteiro", "cacador", "monge"},
	"congelado_arco":   {"cacador", "besteiro", "mago", "monge"},
	"congelado_lanca":  {"cavaleira", "barda", "feiticeira", "curandeira"},
	"congelado_mago":   {"feiticeira", "barda", "curandeira", "cavaleira"},
	"congelado_malho":  {"tanque", "cavaleira", "curandeira", "barda"},
}

// stranger is somebody who went up before the company: nobody who is in it, which leaves one at
// least out of four.
func (s *State) stranger(def string, rng *rand.Rand) string {
	list := slices.DeleteFunc(slices.Clone(frozenAs[def]), func(id string) bool { return s.hero(id) != nil })
	return list[rng.IntN(len(list))]
}

// defense is a creature's own armor and resistance, with what it wears and its statuses.
func (e *Foe) defense() (arm, res int) {
	arm, res = e.def().Armor, e.def().Resist
	for _, t := range []*Thing{e.Outfit, e.Shield} {
		if t != nil && !t.broken() {
			arm += t.def().Armor
			res += t.def().Resist
		}
	}
	d := guarded(e.Status)
	return arm + d, res + d
}

// startFight begins a battle with every hero within two hexes of the one who started it, but
// for whoever is asleep at an inn.
func (s *State) startFight(h *Hero, f *Fight, list []string, life []int, rng *rand.Rand) {
	f.Puller, f.Region = h.ID, h.At.region()
	f.Used, f.Guard, f.Whet, f.Runes = map[string]bool{}, map[string]bool{}, map[string]int{}, map[string]int{}
	f.Ready, f.Empty = map[string]bool{}, map[string]bool{}
	f.Home = f.Region
	if p := s.Map.place(f.Place); p != nil && p.Kind == KindOmen {
		f.Home = p.Home
	}
	s.Fight, s.Meeting, s.Phase = f, nil, PhaseFight
	s.Stats.Fights++
	for _, o := range s.Heroes {
		if o.Busy != nil {
			o.Busy.Text = "" // the room before this fight is old news
		}
		o.Later, o.Roll = o.Roll, nil
		if !o.joins(h.At) {
			continue
		}
		f.Heroes = append(f.Heroes, o.ID)
		o.Status = drop(o.Status, StBleed, StStunned, StSlow, StExposed, StWeak, StRattled, StInspired, StProtected, StMuted)
		for _, p := range o.Pending {
			s.afflict(o, p, 0)
		}
		o.Pending = nil
		if o.wears("ramo_de_azevinho") {
			s.afflict(o, StProtected, 0)
		}
	}
	for i, id := range list {
		hp := 0
		if i < len(life) {
			hp = life[i]
			if hp <= 0 {
				continue
			}
		}
		s.addFoe(id, hp, rng)
	}
	if id := s.extra(s.Map.place(f.Place)); id != "" {
		s.addFoe(id, 0, rng)
	}
	s.emit(Event{Type: EvFight, Hero: h.ID})
	s.nextRound(rng)
}

// nextRound shows what every creature will do and puts everyone in order.
func (s *State) nextRound(rng *rand.Rand) {
	f := s.Fight
	f.Round++
	f.Hush = false
	for _, e := range s.foesUp() {
		// Whoever has already acted chose right then, so the company could see it coming.
		if !e.Set {
			s.plan(e, rng)
		}
		e.Set = false
	}
	f.Dealt = map[string]int{}
	f.At = 0
	f.Order = nil
	type entry struct {
		Turn
		speed int
	}
	var list []entry
	for _, h := range s.standing() {
		sp := h.attr(s, Pre)
		if f.Round == 1 && f.First == "herois" {
			sp += 1000
		}
		if f.Early[h.ID] {
			sp += 500
		}
		list = append(list, entry{Turn{Hero: h.ID}, sp})
	}
	f.Early = nil
	for _, e := range s.foesUp() {
		sp := e.def().Speed
		if hasStatus(e.Status, StSlow) {
			sp -= 20
		}
		if f.Round == 1 && f.First == "inimigos" {
			sp += 1000
		}
		list = append(list, entry{Turn{Foe: e.ID}, sp})
	}
	// Ties go to the hero: they were added first, and the sort keeps the order.
	slices.SortStableFunc(list, func(a, b entry) int { return b.speed - a.speed })
	for _, e := range list {
		f.Order = append(f.Order, e.Turn)
	}
	s.emit(Event{Type: EvRound, Amount: f.Round})
	s.run(rng)
}

// plan picks a creature's move and target for the round.
func (s *State) plan(e *Foe, rng *rand.Rand) {
	def := e.def()
	e.Move = def.Pattern[e.Step%len(def.Pattern)]
	low := e.HP*2 <= e.Max
	switch def.ID {
	case guardians[0]:
		// It calls no more than two scarecrows at once.
		n := 0
		for _, o := range s.foesUp() {
			if o.Def == "espantalho_torto" {
				n++
			}
		}
		if def.Moves[e.Move].Special == "erguer" && n >= 2 {
			e.Move = 0
		}
	case guardians[2]:
		if e.Move == 3 && e.Ready > 0 {
			e.Move = 0 // the drowned knight comes only once
		}
		if low && e.Turns%2 == 1 {
			e.Move = 1
		}
	case "invernia":
		if e.Turns == 0 && s.Flags[flagWind] > 0 {
			e.Move = -1 // the wind's note holds its first move back
		}
	case "alvorada":
		if e.Turns == 0 && s.clues() >= cluesNeeded {
			e.Move = 2 // they know who she was, and for a moment so does she
		}
	}
	if def.Trait == TraitSleepy && s.Fight.Round == 1 && !s.Fight.Awake {
		e.Move = -1
	}
	e.Target = ""
	if e.Move >= 0 {
		m := &def.Moves[e.Move]
		if !m.All && (m.Power > 0 || m.Need > 0) {
			e.Target = s.prey(m, rng)
		}
	}
}

// behind says a hero is out of reach from close: in the back row, with somebody in front.
func (s *State) behind(h *Hero) bool {
	return h.Back && slices.ContainsFunc(s.standing(), func(o *Hero) bool { return !o.Back })
}

// shielded says the same of a creature.
func (s *State) shielded(e *Foe) bool {
	return e.Back && slices.ContainsFunc(s.foesUp(), func(o *Foe) bool { return !o.Back })
}

// prey draws a standing hero a move can reach; whoever hurt them most last round is twice as
// likely.
func (s *State) prey(m *Move, rng *rand.Rand) string {
	up := s.standing()
	if !m.far() {
		up = slices.DeleteFunc(up, s.behind)
	}
	if len(up) == 0 {
		return ""
	}
	top, most := "", 0
	for _, h := range up {
		if d := s.Fight.Dealt[h.ID]; d > most {
			top, most = h.ID, d
		}
	}
	var hat []string
	for _, h := range up {
		hat = append(hat, h.ID)
		if h.ID == top {
			hat = append(hat, h.ID)
		}
	}
	return hat[rng.IntN(len(hat))]
}

// acting is the hero the fight waits for; nil when it isn't a hero's turn.
func (s *State) acting() *Hero {
	f := s.Fight
	if f == nil || f.At >= len(f.Order) {
		return nil
	}
	return s.hero(f.Order[f.At].Hero)
}

// run plays turns until a hero has to choose, or the fight ends.
func (s *State) run(rng *rand.Rand) {
	for s.Phase == PhaseFight {
		if s.settled(rng) {
			return
		}
		f := s.Fight
		if f.At >= len(f.Order) {
			s.nextRound(rng)
			return
		}
		t := f.Order[f.At]
		if t.Hero != "" {
			h := s.hero(t.Hero)
			if h.HP <= 0 || !slices.Contains(f.Heroes, h.ID) {
				f.At++
				continue
			}
			delete(f.Guard, h.ID)
			if f.Cover.By == h.ID {
				f.Cover = Cover{}
			}
			if !s.wake(h) {
				s.endTurn(h)
				continue
			}
			return
		}
		e := s.foe(t.Foe)
		if e.up() {
			s.foeTurn(e, rng)
		}
		if s.Phase == PhaseFight {
			f.At++
		}
	}
}

// wake is the start of a hero's turn: what hurts them, and a stun. False when the turn is lost.
func (s *State) wake(h *Hero) bool {
	for _, st := range slices.Clone(h.Status) {
		if st.ID == StBleed || st.ID == StPoison {
			s.hurt(h, st.N, Event{Type: EvBurn, Status: st.ID})
			if h.HP <= 0 {
				return false
			}
		}
	}
	if hasStatus(h.Status, StStunned) {
		h.Status = drop(h.Status, StStunned)
		s.emit(Event{Type: EvStunned, Hero: h.ID})
		return false
	}
	return true
}

func (s *State) endTurn(h *Hero) {
	h.Status = age(h.Status)
	delete(s.Fight.Aimed, h.ID)
	s.Fight.At++
}

// aimed remembers that a creature went for a hero, hit or miss.
func (s *State) aimed(h *Hero) {
	if s.Fight.Aimed == nil {
		s.Fight.Aimed = map[string]bool{}
	}
	s.Fight.Aimed[h.ID] = true
}

// hurt takes life from a hero, whoever or whatever did it.
func (s *State) hurt(h *Hero, n int, e Event) {
	if e.FromFoe > 0 {
		s.aimed(h)
	}
	if n <= 0 || h.HP <= 0 {
		return
	}
	h.HP -= n
	if h.HP <= 0 && h.is(ClassTank) && s.Fight != nil && !s.Fight.Used["teimoso:"+h.ID] {
		s.Fight.Used["teimoso:"+h.ID] = true
		h.HP = 1
		e.Text = "Teimosia"
	}
	h.HP = max(h.HP, 0)
	e.Hero, e.Amount, e.HP = h.ID, n, h.HP
	s.emit(e)
	if e.Type == EvHit && e.FromFoe > 0 {
		s.wear(h, h.Outfit, 1)
		if h.shield() != nil {
			s.wear(h, h.Shield, 1)
		}
	}
	if h.HP == 0 {
		h.Status = nil
		s.Stats.Falls++
		s.emit(Event{Type: EvDown, Hero: h.ID})
	}
}

// afflict puts a status on a hero, unless what they wear keeps it away.
func (s *State) afflict(h *Hero, id string, n int) {
	if h.HP <= 0 || id == StSlow && h.wears("manto_forrado") || (id == StWeak || id == StRattled) && h.wears("amuleto_de_sorveira") {
		return
	}
	own := s.Fight != nil && s.acting() == h
	h.Status = put(h.Status, id, n, own)
	s.emit(Event{Type: EvStatus, Hero: h.ID, Status: id, Amount: n})
}

// afflictFoe does the same to a creature. The great ones are never stunned, only rattled; and
// so is one that was already stunned in this fight.
func (s *State) afflictFoe(e *Foe, id string, n int) {
	if !e.up() {
		return
	}
	if id == StStunned {
		if e.stuns() {
			e.Dazed = true
		} else {
			id = StRattled
		}
	}
	f := s.Fight
	own := f.At < len(f.Order) && f.Order[f.At].Foe == e.ID
	e.Status = put(e.Status, id, n, own)
	s.emit(Event{Type: EvStatus, Foe: e.ID, Status: id, Amount: n})
}

func (s *State) cleanseHero(h *Hero, n int) {
	var gone int
	if h.Status, gone = cleanse(h.Status, n); gone > 0 {
		s.emit(Event{Type: EvCleanse, Hero: h.ID})
	}
}

// ---- What the heroes do ----

func (s *State) applyFight(h *Hero, a Action, rng *rand.Rand) error {
	f := s.Fight
	if s.acting() != h {
		return ruleErr("Não é a vez de %s.", h.name())
	}
	if h.Roll != nil {
		if a.Type != "reignite" {
			return ruleErr("Primeiro decida o que fazer com os slots que falharam.")
		}
		r := h.Roll
		if err := s.reignite(h, r, a.Slots); err != nil {
			return err
		}
		h.Roll = nil
		s.resolve(h, r, rng)
		return nil
	}
	switch a.Type {
	case "ability":
		n := map[string]int{"basica": 0, "especial": 1}[a.Ability]
		if a.Ability != "basica" && a.Ability != "especial" {
			return ruleErr("Essa habilidade não existe.")
		}
		return s.strike(h, n, a, false, rng)
	case "class":
		return s.class(h, a, rng)
	case "item":
		if err := s.useItem(h, a, rng); err != nil {
			return err
		}
		if s.Fight == f { // smoke ends one, and the night may have brought another
			s.after(h, rng)
		}
		return nil
	case "defend":
		f.Guard[h.ID] = true
		s.emit(Event{Type: EvGuard, Hero: h.ID})
		if sh := h.shield(); sh != nil {
			// A shield covers whoever stands beside it.
			for _, o := range s.standing() {
				if o != h && o.Back == h.Back {
					s.afflict(o, StProtected, 0)
				}
			}
			if baseID(sh.ID) == "escudo_da_alvorada" {
				s.addSpark(h)
			}
		}
		if f.Aimed[h.ID] {
			// The spark is for standing up to something, not for waiting.
			delete(f.Aimed, h.ID)
			s.addSpark(h)
		}
		s.after(h, rng)
		return nil
	case "row":
		was := h.Back
		if err := h.stand(a.Row); err != nil {
			return err
		}
		if h.Back != was {
			s.emit(Event{Type: EvRow, Hero: h.ID, Text: a.Row})
		}
		return nil
	case "equip":
		return s.rearm(h, a, rng)
	case "load":
		if !f.Empty[h.ID] {
			return ruleErr("A besta já está carregada.")
		}
		delete(f.Empty, h.ID)
		s.emit(Event{Type: EvLoad, Hero: h.ID})
		s.after(h, rng)
		return nil
	case "flee":
		r := &Roll{Kind: RollFlee, Hero: h.ID, Label: "Fugir", Attr: Pre, Chance: h.chance(s, Pre), Need: 1}
		r.Slots = throw(2, r.Chance, rng)
		return s.play(h, r, rng)
	case "hourglass":
		if !h.wears("ampulheta_rachada") || f.Used["ampulheta:"+h.ID] {
			return ruleErr("A ampulheta já correu neste combate.")
		}
		f.Used["ampulheta:"+h.ID] = true
		f.Again = h.ID
		s.emit(Event{Type: EvUse, Hero: h.ID, Item: "ampulheta_rachada"})
		return nil
	}
	return ruleErr("Ação inválida.")
}

// rearm is reaching into the bag for another weapon or shield: it takes the turn.
func (s *State) rearm(h *Hero, a Action, rng *rand.Rand) error {
	i := s.inBag(a.UID)
	if i < 0 {
		return ruleErr("Isso não está no alforje.")
	}
	switch s.Bag[i].def().Kind {
	case ItemWeapon:
		delete(s.Fight.Empty, h.ID) // a crossbow comes out of the bag loaded
	case ItemShield:
	case ItemOutfit, ItemTrinket:
		return ruleErr("Traje não se troca no meio da luta.")
	default:
		return ruleErr("%s não é de empunhar.", s.Bag[i].def().Name)
	}
	t := s.take(i)
	if err := s.puts(h, t, 0); err != nil {
		return err
	}
	s.emit(Event{Type: EvArm, Hero: h.ID, Item: t.Item})
	s.after(h, rng)
	return nil
}

// play shows a roll and settles it, or leaves it waiting for Brasa.
func (s *State) play(h *Hero, r *Roll, rng *rand.Rand) error {
	if s.begin(h, r) {
		h.Roll = r
		return nil
	}
	s.resolve(h, r, rng)
	return nil
}

// odds is the chance of each slot of one of h's abilities against a creature (nil when it
// is for the company or for all).
func (s *State) odds(h *Hero, ab *Ability, e *Foe, passage bool) int {
	c := h.attr(s, h.arm().Uses)
	for _, t := range s.tweaks(h, ab, e, passage) {
		c += t.n
	}
	return clampChance(c)
}

// tweak is something that moves a chance away from the attribute, and what it is called.
type tweak struct {
	name string
	n    int
}

func (s *State) tweaks(h *Hero, ab *Ability, e *Foe, passage bool) []tweak {
	f := s.Fight
	var out []tweak
	add := func(when bool, name string, n int) {
		if when && n != 0 {
			out = append(out, tweak{name, n})
		}
	}
	if e != nil {
		add(e.def().Trait == TraitShy && !e.Met, "Arisco", -15)
		add(e.def().Trait == TraitWisp && ab.Slots >= 4, "Tremeluz", -10)
		add(e.Mark, "Marcado", 20)
	}
	add(passage, h.class().Skill.Name, 15)
	add(!h.natural(h.arm()), "Fora do ofício", -10)
	add(!ab.helps() && f.Boost, "Emboscada", 20)
	add(s.Flags[flagCord] > 0 && !f.Used["cordao:"+h.ID], "Cordão", 10)
	for _, st := range h.Status {
		add(true, statusNames[st.ID], shaken([]Status{st}))
	}
	add(true, ab.Name, ab.Mod)
	return out
}

// why says what moves the chance of an ability, for whoever is choosing it.
func (s *State) why(h *Hero, ab *Ability, e *Foe, passage bool) string {
	var out []string
	for _, t := range s.tweaks(h, ab, e, passage) {
		sign := "+"
		if t.n < 0 {
			sign, t.n = "−", -t.n
		}
		out = append(out, t.name+" "+sign+itoa(t.n)+"%")
	}
	return strings.Join(out, ", ")
}

// reachable says the hero's weapon gets to the creature now: from afar always, and from close
// only from front row to front row. A spear reaches one row farther.
func (s *State) reachable(h *Hero, e *Foe) bool {
	w := h.arm()
	switch {
	case !e.up():
		return false
	case w.Far:
		return true
	case e.Aloft:
		return false
	}
	rows := 0
	if s.behind(h) {
		rows++
	}
	if s.shielded(e) {
		rows++
	}
	return rows == 0 || rows == 1 && w.Type == TypeSpear
}

// tooFar says why a hero can't reach a creature.
func (s *State) tooFar(h *Hero, e *Foe) error {
	switch {
	case e.Aloft:
		return ruleErr("%s está voando: só armas de longe alcançam.", e.def().Name)
	case s.behind(h):
		return ruleErr("%s está na fileira de trás: com essa arma, só da frente.", h.name())
	}
	return ruleErr("%s está atrás dos outros: só lança, tiro e magia alcançam.", e.def().Name)
}

// strike uses one of the weapon's abilities. passage is a Cavaleiro's blow, past all armor.
func (s *State) strike(h *Hero, n int, a Action, passage bool, rng *rand.Rand) error {
	f, w := s.Fight, h.arm()
	ab := &w.Abilities[n]
	if ab.Bolt && f.Empty[h.ID] {
		return ruleErr("A besta está descarregada: recarregue primeiro.")
	}
	r := &Roll{Kind: RollAbility, Hero: h.ID, Label: ab.Name, Attr: w.Uses, Ability: []string{"basica", "especial"}[n], Pierce: passage}
	var target *Foe
	switch {
	case ab.helps() && !ab.All:
		ally := s.hero(a.Ally)
		if ally == nil || ally.HP <= 0 || !slices.Contains(f.Heroes, ally.ID) {
			return ruleErr("Escolha um aliado de pé.")
		}
		r.Ally = ally.ID
	case ab.helps():
	case ab.All:
		if !slices.ContainsFunc(f.Foes, func(e *Foe) bool { return s.reachable(h, e) }) {
			return ruleErr("Nenhum inimigo está ao alcance.")
		}
	default:
		target = s.foe(a.Target)
		if target == nil || !target.up() {
			return ruleErr("Escolha um inimigo.")
		}
		if !s.reachable(h, target) {
			return s.tooFar(h, target)
		}
		r.Target = target.ID
	}
	r.Chance = s.odds(h, ab, target, passage)
	if f.Ready[h.ID] {
		// Sem Pressa: this one was prepared, and never fails.
		delete(f.Ready, h.ID)
		r.Sure = true
		r.Slots = make([]Slot, ab.Slots)
		for i := range r.Slots {
			r.Slots[i].OK = true
		}
	} else {
		r.Slots = throw(ab.Slots, r.Chance, rng)
	}
	if a.Type == "class" {
		r.Label = h.class().Skill.Name
	}
	if a.Type == "class" && h.is(ClassHunter) {
		for i := range r.Slots {
			if !r.Slots[i].OK {
				r.Slots[i].OK = rng.IntN(100) < r.Chance
			}
		}
		r.Chance = twice(r.Chance)
	}
	if !ab.helps() {
		f.Boost = false
	}
	f.Used["cordao:"+h.ID] = true
	if ab.Bolt {
		f.Empty[h.ID] = true
	}
	if target != nil {
		target.Mark, target.Met = false, true
	}
	return s.play(h, r, rng)
}

func (s *State) class(h *Hero, a Action, rng *rand.Rand) error {
	f, sk := s.Fight, h.class().Skill
	if f.Used["classe:"+h.ID] {
		return ruleErr("%s já foi usada neste combate.", sk.Name)
	}
	if hasStatus(h.Status, StMuted) {
		return ruleErr("%s está calado e não consegue usar %s.", h.name(), sk.Name)
	}
	announce := func() {
		f.Used["classe:"+h.ID] = true
		s.emit(Event{Type: EvClass, Hero: h.ID, Text: sk.Name})
	}
	switch h.def().Class {
	case ClassTank:
		if len(s.standing()) < 2 {
			return ruleErr("Não há ninguém para proteger.")
		}
		announce()
		f.Cover = Cover{By: h.ID}
		s.emit(Event{Type: EvCover, FromHero: h.ID})
		s.addSpark(h)
		s.addSpark(h)
	case ClassKnight, ClassHunter:
		if h.arm().Abilities[0].All {
			// The basic attack hits everyone: there is no one to choose.
			a.Target = 0
		}
		if err := s.strikeable(h, a); err != nil {
			return err
		}
		announce()
		return s.strike(h, 0, a, h.is(ClassKnight), rng)
	case ClassMage:
		announce()
		f.Ready[h.ID] = true
		return nil // and the turn goes on
	case ClassHealer:
		announce()
		for _, o := range s.standing() {
			s.heal(o, h.warm(4+h.Level), h.ID)
			s.cleanseHero(o, 1)
		}
	case ClassBard:
		announce()
		for _, o := range s.standing() {
			s.afflict(o, StInspired, 0)
			s.addSpark(o)
		}
		return nil // and the turn goes on
	}
	s.after(h, rng)
	return nil
}

// warm is what a cure of n is worth from a hero's hands.
func (h *Hero) warm(n int) int {
	if h.is(ClassHealer) {
		return (n*115 + 50) / 100
	}
	return n
}

func (s *State) strikeable(h *Hero, a Action) error {
	ab := &h.arm().Abilities[0]
	switch {
	case ab.Bolt && s.Fight.Empty[h.ID]:
		return ruleErr("A besta está descarregada: recarregue primeiro.")
	case ab.All:
		return nil
	}
	if e := s.foe(a.Target); e == nil || !e.up() {
		return ruleErr("Escolha um inimigo.")
	} else if !s.reachable(h, e) {
		return s.tooFar(h, e)
	}
	return nil
}

// after ends a hero's turn, or starts it over when the hourglass says so.
func (s *State) after(h *Hero, rng *rand.Rand) {
	if s.settled(rng) {
		return
	}
	if s.Fight.Again == h.ID {
		s.Fight.Again = ""
		return
	}
	s.endTurn(h)
	s.run(rng)
}

// blow is the damage of an ability with so many successes, against a creature, before the
// roll: the screens show it, and resolve deals it.
func (s *State) blow(h *Hero, ab *Ability, e *Foe, hits int, burned, passage bool) int {
	if hits == 0 || ab.Power == 0 {
		return 0
	}
	f := s.Fight
	n := share(ab.Power, hits, ab.Slots)
	if passage {
		n = quarterMore(n)
	}
	if hits == ab.Slots {
		n = quarterMore(n)
		if h.wears("luvas_de_ferreiro") {
			n += 2
		}
	}
	if ab.Magic {
		n += f.Runes[h.ID]
	} else {
		n += f.Whet[h.ID]
	}
	if hasStatus(h.Status, StWeak) {
		n = n * 3 / 4
	}
	def := e.def()
	switch {
	case def.Trait == TraitStraw && ab.Magic:
		n += 2
	case def.Trait == TraitGhost && !ab.Magic:
		n -= 3
	case def.Trait == TraitMelts && ab.Magic:
		n += 3
	case def.Trait == TraitBrittl && burned:
		n += 3
	}
	shell, resist := e.defense()
	if ab.Magic {
		shell = resist
	}
	if passage || ab.Pierce >= pierceAll {
		shell = min(shell, 0)
	} else if shell > 0 {
		shell = max(shell-ab.Pierce, 0)
	}
	return max(n-shell, 1)
}

// mend is what a healing ability gives with so many successes: never less than a third.
func mend(ab *Ability, hits int) int {
	n := share(ab.Heal, hits, ab.Slots)
	if hits == ab.Slots {
		n = quarterMore(n)
	}
	return max(n, (ab.Heal+2)/3)
}

// tired says a common fight has gone on for too long: the weapons' cures are worth half, so
// nobody rests in front of a creature that can't hurt them.
func (s *State) tired() bool {
	f := s.Fight
	return f != nil && f.Round >= 8 && !slices.ContainsFunc(f.Foes, func(e *Foe) bool { return e.def().Elite })
}

// mend is what a healing ability gives now, from h's hands.
func (s *State) mend(h *Hero, ab *Ability, hits int) int {
	n := h.warm(mend(ab, hits))
	if s.tired() {
		n = (n + 1) / 2
	}
	return n
}

// twice is the chance of a slot that gets a second try.
func twice(chance int) int {
	miss := 100 - chance
	return 100 - (miss*miss+50)/100
}

// clover says whether a hero's Trevo Prensado would turn a roll with no successes into one.
func (s *State) clover(h *Hero) bool {
	return s.Fight != nil && h.wears("trevo_prensado") && !s.Fight.Used["trevo:"+h.ID]
}

// resolve is a final roll taking effect.
func (s *State) resolve(h *Hero, r *Roll, rng *rand.Rand) {
	f := s.Fight
	if r.hits() == 0 && s.clover(h) {
		f.Used["trevo:"+h.ID] = true
		r.Slots[0].OK = true
		s.emit(Event{Type: EvUse, Hero: h.ID, Item: "trevo_prensado", Slots: slices.Clone(r.Slots)})
	}
	lastEmber := r.Burned > 0 && h.Brasa == 0
	s.settleRoll(h, r)
	hits, perfect := r.hits(), r.perfect()
	if r.Kind == RollFlee {
		if hits >= r.Need {
			s.leave(h)
			f.At++
			s.run(rng)
			return
		}
		s.emit(Event{Type: EvMiss, Hero: h.ID, Text: "Não deu para fugir"})
		s.after(h, rng)
		return
	}
	ab := h.rolled(r)
	if perfect {
		for _, o := range s.standing() {
			if o != h && (h.is(ClassBard) || o.is(ClassBard)) {
				s.addSpark(o)
			}
		}
	}
	var hit []*Foe
	ally := s.hero(r.Ally)
	if ab.helps() {
		list := []*Hero{ally}
		if ab.All {
			list = s.standing()
		}
		for _, o := range list {
			if o != nil {
				s.heal(o, s.mend(h, ab, hits), h.ID)
			}
		}
	} else {
		w := h.arm()
		if ab.All {
			for _, e := range s.foesUp() {
				if s.reachable(h, e) {
					hit = append(hit, e)
				}
			}
		} else if e := s.foe(r.Target); e != nil && e.up() {
			hit = append(hit, e)
		}
		if hits == 0 {
			s.emit(Event{Type: EvMiss, Hero: h.ID})
		}
		for _, e := range hit {
			if n := s.blow(h, ab, e, hits, r.Burned > 0, r.Pierce); n > 0 {
				s.wound(e, n, h, !w.Far, lastEmber)
				// What the creature wears takes the blow too, and an axe tears it.
				n := 1
				if w.Type == TypeAxe {
					n = 2
					s.wearFoe(e, e.Weapon, 2)
				}
				s.wearFoe(e, e.Outfit, n)
				s.wearFoe(e, e.Shield, n)
			}
		}
		if w != fists {
			s.wear(h, h.Weapon, 1)
		}
	}
	if ab.Sure != nil {
		s.bestow(h, ab.Sure, hit, ally)
	}
	if hits > 0 && ab.Hit != nil {
		s.bestow(h, ab.Hit, hit, ally)
	}
	if perfect && ab.Perfect != nil {
		s.bestow(h, ab.Perfect, hit, ally)
	}
	s.after(h, rng)
}

// bestow gives an ability's effect to whoever it is for.
func (s *State) bestow(h *Hero, e *Effect, hit []*Foe, ally *Hero) {
	var to []*Hero
	switch e.To {
	case "alvo", "inimigos":
		if ally == nil {
			for _, f := range hit {
				if e.Mark {
					f.Mark = f.up()
				} else {
					s.afflictFoe(f, e.Status, e.N)
				}
			}
			return
		}
		to = []*Hero{ally}
	case "si":
		to = []*Hero{h}
	case "aliado":
		if next := s.nextAlly(h); next != nil {
			to = []*Hero{next}
		}
	case "aliados":
		to = s.standing()
	}
	for _, o := range to {
		if e.Status != "" {
			s.afflict(o, e.Status, e.N)
		}
		if e.Brasa > 0 {
			s.addBrasa(o, e.Brasa)
		}
		if e.First {
			if s.Fight.Early == nil {
				s.Fight.Early = map[string]bool{}
			}
			s.Fight.Early[o.ID] = true
		}
		if e.Cleanse > 0 {
			s.cleanseHero(o, e.Cleanse)
		}
		if e.Lift && (hasStatus(o.Status, StSlow) || hasStatus(o.Status, StRattled)) {
			o.Status = drop(o.Status, StSlow, StRattled)
			s.emit(Event{Type: EvCleanse, Hero: o.ID})
		}
	}
}

// nextAlly is the next standing hero to act after h.
func (s *State) nextAlly(h *Hero) *Hero {
	f := s.Fight
	for i := 1; i <= len(f.Order); i++ {
		t := f.Order[(f.At+i)%len(f.Order)]
		if o := s.hero(t.Hero); o != nil && o != h && o.HP > 0 && slices.Contains(f.Heroes, o.ID) {
			return o
		}
	}
	return nil
}

// wound takes life from a creature. h is who did it; close says they were near.
func (s *State) wound(e *Foe, n int, h *Hero, close, lastEmber bool) {
	e.HP -= n
	e.Hurt += n
	s.Fight.Dealt[h.ID] += n
	if e.HP > 0 {
		s.emit(Event{Type: EvHit, Foe: e.ID, FromHero: h.ID, Amount: n, HP: e.HP})
		return
	}
	e.HP = 0
	s.emit(Event{Type: EvHit, Foe: e.ID, FromHero: h.ID, Amount: n})
	s.fell(e)
	if close && e.def().Trait == TraitCloud {
		s.afflict(h, StPoison, 1)
	}
	if lastEmber && e.def().Guardian > 0 && !slices.Contains(s.Stats.LastEmber, h.Owner) {
		s.Stats.LastEmber = append(s.Stats.LastEmber, h.Owner)
	}
}

// fell is a creature going down: what it stole comes back.
func (s *State) fell(e *Foe) {
	s.emit(Event{Type: EvDown, Foe: e.ID})
	e.Status = nil
	if e.Gold > 0 {
		s.Purse += e.Gold
		s.emit(Event{Type: EvGold, Amount: e.Gold})
		e.Gold = 0
	}
	if e.Loot != "" {
		s.give(e.Loot)
		e.Loot = ""
	}
	s.spit(e)
}

// swallow takes a hero's weapon out of their hands and into a creature: they fight with their
// fists, or with another one out of the bag, until it is given back.
func (s *State) swallow(e *Foe, h *Hero) {
	if e.Belly != nil || h.Weapon == nil || h.Weapon.broken() || h.Weapon.Item == fists.ID {
		return
	}
	e.Belly, e.Whose = h.Weapon, h.ID
	h.Weapon = s.thing(fists.ID)
	delete(s.Fight.Empty, h.ID)
	clampHero(h)
	s.emit(Event{Type: EvItem, Hero: h.ID, Foe: e.ID, Item: e.Belly.Item, Amount: -1})
}

// spit gives back what a creature swallowed: to the hands it came from, or to the bag when
// they have taken something else.
func (s *State) spit(e *Foe) {
	if e.Belly == nil {
		return
	}
	t, h := e.Belly, s.hero(e.Whose)
	e.Belly, e.Whose = nil, ""
	if h.Weapon != nil && h.Weapon.Item != fists.ID {
		s.put(t)
		return
	}
	h.Weapon = t
	clampHero(h)
	s.emit(Event{Type: EvArm, Hero: h.ID, Item: t.Item})
}

// leave takes a hero out of the fight. Whoever started it goes back where they came from.
func (s *State) leave(h *Hero) {
	f := s.Fight
	f.Heroes = slices.DeleteFunc(f.Heroes, func(id string) bool { return id == h.ID })
	f.Left = append(f.Left, h.ID)
	if h.ID == f.Puller && f.Place > 0 {
		h.At = f.From
	}
	h.Steps = 0
	s.emit(Event{Type: EvFled, Hero: h.ID})
}

// ---- What the creatures do ----

func (s *State) aim(e *Foe) int {
	c := e.def().Aim + shaken(e.Status)
	if s.Fight.Story == "" && s.frozen(s.hero(s.Fight.Puller).At) {
		c += 5
	}
	return clampChance(c)
}

// power is a move's damage before the roll.
func (s *State) power(e *Foe, m *Move) int {
	n := m.Power
	if n == 0 {
		return 0
	}
	n += e.Bonus
	if m.Arm && e.Weapon != nil && e.Weapon.broken() {
		n /= 2 // with its bare hands
	}
	switch e.def().Trait {
	case TraitPack:
		for _, o := range s.foesUp() {
			if o != e && o.def().Trait == TraitPack {
				n++
			}
		}
	case TraitPounce:
		if s.before(e) {
			n += 2
		}
	case TraitRage:
		if m.Name == "Galhada" && e.HP*2 <= e.Max {
			n += 4
		}
	}
	if m.Name == "Investida" || m.Special == "rolar" {
		n += e.Ready
	}
	return n
}

// before says the creature acts ahead of its target this round.
func (s *State) before(e *Foe) bool {
	for _, t := range s.Fight.Order {
		if t.Foe == e.ID {
			return true
		}
		if t.Hero != "" && t.Hero == e.Target {
			return false
		}
	}
	return false
}

// bite is the damage a hero takes from a creature's hit: their armor, then the guard.
func (s *State) bite(e *Foe, h *Hero, m *Move, hits int) int {
	if hits == 0 {
		return 0
	}
	n := s.power(e, m)
	if m.Slots > 0 {
		n = share(n, hits, m.Slots)
		if hits == m.Slots {
			n = quarterMore(n)
		}
	}
	if hasStatus(e.Status, StWeak) {
		n = n * 3 / 4
	}
	arm, res := h.armor()
	if s.Fight.Cover.By == h.ID {
		arm += 2
		if h.wears("broquel_da_alda") {
			arm++
		}
	}
	shell := arm
	if m.Magic {
		shell = res
	}
	if m.Pierce >= pierceAll {
		shell = min(shell, 0)
	}
	n = max(n-shell, 1)
	if s.Fight.Guard[h.ID] {
		n /= 2
	}
	return n
}

// victim is who a creature's blow lands on: a Tanque, when they stand in for its target. Nobody,
// when the target is gone or stepped out of reach.
func (s *State) victim(e *Foe) *Hero {
	id := e.Target
	if e.Move >= 0 && !e.def().Moves[e.Move].far() {
		if h := s.hero(id); h != nil && s.behind(h) {
			return nil
		}
	}
	c := s.Fight.Cover
	if c.By != "" {
		if by := s.hero(c.By); by != nil && by.HP > 0 && slices.Contains(s.Fight.Heroes, by.ID) {
			id = by.ID
		}
	}
	if h := s.hero(id); h != nil && h.HP > 0 && slices.Contains(s.Fight.Heroes, h.ID) {
		return h
	}
	return nil
}

func (s *State) foeTurn(e *Foe, rng *rand.Rand) {
	def := e.def()
	hurt := e.Hurt
	e.Hurt, e.Aloft = 0, false
	defer func() {
		e.Turns++
		e.Step++
		e.Status = age(e.Status)
		if e.up() && s.Fight != nil {
			s.plan(e, rng)
			e.Set = true
		}
	}()
	for _, st := range slices.Clone(e.Status) {
		if (st.ID == StBleed || st.ID == StPoison) && e.HP > 0 {
			hurt += min(st.N, e.HP)
			e.HP = max(e.HP-st.N, 0)
			s.emit(Event{Type: EvBurn, Foe: e.ID, Amount: st.N, HP: e.HP, Status: st.ID})
			if e.HP == 0 {
				s.fell(e)
				return
			}
		}
	}
	if hasStatus(e.Status, StStunned) {
		e.Hurt = hurt // it still counts for whatever it was preparing
		e.Status = drop(e.Status, StStunned)
		s.emit(Event{Type: EvStunned, Foe: e.ID})
		return
	}
	if e.Move < 0 {
		s.emit(Event{Type: EvStunned, Foe: e.ID, Text: "Ainda não acordou"})
		return
	}
	if def.Trait == TraitCoward && e.HP <= 5 {
		s.emit(Event{Type: EvAct, Foe: e.ID, Text: "Fugir"})
		if slot := throw(2, clampChance(def.Speed), rng); slot[0].OK || slot[1].OK {
			e.Fled = true
			s.emit(Event{Type: EvFled, Foe: e.ID})
		} else {
			s.emit(Event{Type: EvMiss, Foe: e.ID})
		}
		return
	}
	m := &def.Moves[e.Move]
	var hit []*Hero
	if m.All {
		hit = s.standing()
	} else if m.Power > 0 || m.Need > 0 {
		h := s.victim(e)
		if h == nil {
			// Its target is gone: it turns to someone else.
			e.Target = s.prey(m, rng)
			h = s.victim(e)
		}
		if h == nil {
			return
		}
		hit = []*Hero{h}
	}
	ev := Event{Type: EvAct, Foe: e.ID, Text: m.Name}
	if len(hit) == 1 && !m.All {
		ev.Hero = hit[0].ID
	}
	hits, perfect := 0, false
	if m.Slots > 0 {
		r := Roll{Slots: throw(m.Slots, s.aim(e), rng)}
		if m.Name == "Bote" && e.Ready > 0 {
			if hurt == 0 {
				for i := range r.Slots {
					r.Slots[i].OK = true
				}
			}
			e.Ready = 0
		}
		hits, perfect = r.hits(), r.perfect()
		ev.Slots, ev.Perfect = r.Slots, perfect
	}
	s.emit(ev)
	if m.Arm {
		s.wearFoe(e, e.Weapon, 1)
	}
	for _, h := range hit {
		s.aimed(h)
	}
	if m.Slots > 0 && (hits == 0 || hits < m.Need) {
		s.emit(Event{Type: EvMiss, Foe: e.ID})
	}
	if m.Power > 0 && hits > 0 {
		dealt := 0
		for _, h := range hit {
			n := s.bite(e, h, m, hits)
			before := h.HP
			s.hurt(h, n, Event{Type: EvHit, FromFoe: e.ID})
			dealt += before - h.HP
			if h.shield() != nil && s.Fight.Guard[h.ID] && m.Arm {
				s.wearFoe(e, e.Weapon, 1) // it hit something hard
			}
			if perfect && m.Perfect != nil {
				s.afflict(h, m.Perfect.Status, m.Perfect.N)
			}
		}
		if m.Special == "sugar" && dealt > 1 {
			s.foeHeal(e, dealt/2)
		}
	}
	if m.Effect != nil && hits >= m.Need {
		for _, h := range hit {
			s.afflict(h, m.Effect.Status, m.Effect.N)
		}
	}
	s.special(e, m, hit, hits, hurt, rng)
	e.Aloft = m.Aloft
	if m.Name == "Investida" {
		e.Ready = 0
	}
}

func (s *State) foeHeal(e *Foe, n int) {
	n = min(n, e.Max-e.HP)
	if n > 0 {
		e.HP += n
		s.emit(Event{Type: EvHeal, Foe: e.ID, Amount: n, HP: e.HP})
	}
}

// special is the moves with rules of their own.
func (s *State) special(e *Foe, m *Move, hit []*Hero, hits, hurt int, rng *rand.Rand) {
	call := func(id string, life int) {
		n := s.addFoe(id, 0, rng)
		n.Called = true
		if life > 0 {
			n.HP = life
		}
		n.Move, n.Target = 0, s.standingID()
		s.emit(Event{Type: EvSummon, Foe: n.ID, FromFoe: e.ID, HP: n.HP})
	}
	switch m.Special {
	case "furto":
		if n := min(5, s.Purse); n > 0 {
			s.Purse -= n
			e.Gold += n
			s.emit(Event{Type: EvGold, Foe: e.ID, Amount: -n})
		}
	case "preparo":
		e.Ready = 3
	case "rondar":
		e.Ready = 1
	case "rolar":
		e.Ready += 3
	case "erguer":
		call("espantalho_torto", 0)
	case "uivo":
		for _, o := range s.foesUp() {
			if o.def().Trait == TraitPack {
				s.afflictFoe(o, StInspired, 0)
			}
		}
	case "bramido", "proteger":
		s.afflictFoe(e, StProtected, 0)
	case "muralha":
		for _, o := range s.foesUp() {
			s.afflictFoe(o, StProtected, 0)
		}
	case "bater":
		// It gives of its own life: what it hasn't given yet is what bringing it down takes away.
		for _, o := range s.foesUp() {
			if o.Def == "invernia_tormenta" {
				n := min(beat, o.Max-o.HP)
				if n <= 0 {
					break
				}
				cost := min((n*2+2)/3, e.HP)
				e.HP -= cost
				s.emit(Event{Type: EvBurn, Foe: e.ID, Amount: cost, HP: e.HP})
				s.foeHeal(o, n)
				if e.HP == 0 {
					s.fell(e)
				}
			}
		}
	case "lembrar":
		s.afflictFoe(e, StExposed, 0)
	case "voz", "dedos":
		if hits >= 2 && len(hit) > 0 && hit[0].HP > 0 {
			if h := hit[0]; !s.takeBrasa(h) && m.Special == "voz" {
				h.Sparks = max(h.Sparks-2, 0)
			}
		}
	case "cobrar":
		if s.Purse >= 15 {
			s.Purse -= 15
			s.emit(Event{Type: EvGold, Foe: e.ID, Amount: -15})
			return
		}
		toll := Move{Power: 12}
		for _, h := range s.standing() {
			s.hurt(h, s.bite(e, h, &toll, 1), Event{Type: EvHit, FromFoe: e.ID})
		}
	case "afogado":
		e.Ready = 1
		call("cavaleiro_afogado", (foes["cavaleiro_afogado"].Life*s.level().Life/100)/2)
	case "ladainha":
		worst := e
		for _, o := range s.foesUp() {
			if o != e && o.Max-o.HP > 0 && (worst == e || o.HP*worst.Max < worst.HP*o.Max) {
				worst = o
			}
		}
		s.foeHeal(worst, 15)
	case "devorar":
		if hits >= 2 && e.Loot == "" {
			if i := slices.IndexFunc(s.Bag, func(t *Thing) bool { return t.def().Kind == ItemUse }); i >= 0 {
				e.Loot = s.take(i).Item
				s.emit(Event{Type: EvItem, Foe: e.ID, Item: e.Loot, Amount: -1})
			}
		}
	case "engolir":
		if hits >= m.Need && len(hit) > 0 {
			s.swallow(e, hit[0])
		}
	case "cuspir":
		s.spit(e)
	case "apagar":
		for _, h := range s.standing() {
			s.aimed(h)
			if !s.takeBrasa(h) {
				s.hurt(h, 6, Event{Type: EvHit, FromFoe: e.ID})
			}
		}
	case "nevasca":
		e.Ready = 1
	case "nevasca_cai":
		e.Ready = 0
		if hurt >= stormBreaks {
			s.emit(Event{Type: EvMiss, Foe: e.ID, Text: "A Nevasca se desfez"})
			return
		}
		storm := Move{Power: stormPower, Magic: true}
		for _, h := range s.standing() {
			s.hurt(h, s.bite(e, h, &storm, 1), Event{Type: EvHit, FromFoe: e.ID})
		}
	case "silencio":
		s.Fight.Hush = true
	}
}

// beat is what the Coração gives the Tormenta of its own life in a round.
const beat = 14

// stormPower is the Nevasca's damage to everyone.
const stormPower = 19

// stormBreaks is the damage that undoes it while it gathers.
const stormBreaks = 40

func (s *State) standingID() string {
	if up := s.standing(); len(up) > 0 {
		return up[0].ID
	}
	return ""
}

// ---- How a fight ends ----

// settled ends the fight when one side is gone, and says whether it is over.
func (s *State) settled(rng *rand.Rand) bool {
	if s.Phase != PhaseFight {
		return true
	}
	f := s.Fight
	if h := s.acting(); h != nil && h.Roll != nil {
		return false
	}
	if face := f.face(); face != nil && !face.up() {
		if next := bosses[face.Def]; next != "" {
			s.turnFace(next, rng)
		} else {
			s.victory(rng)
		}
		return true // a new round is already going, or it is all over
	}
	if len(s.foesUp()) == 0 {
		s.victory(rng)
		return true
	}
	if len(s.standing()) > 0 {
		return false
	}
	switch {
	case len(f.Left) == 0:
		s.defeat(rng)
	case f.spent():
		s.victory(rng)
	default:
		s.retreat(rng)
	}
	return true
}

// face is the Invernia as she is now, in the fight for the tower; nil in any other.
func (f *Fight) face() *Foe {
	var out *Foe
	for _, e := range f.Foes {
		if great(e.Def) {
			out = e
		}
	}
	return out
}

// spent says the group itself is beaten, whatever it called still being around: who leaves
// then leaves as a winner. The Invernia is only beaten when nothing is left behind her face.
func (f *Fight) spent() bool {
	if e := f.face(); e != nil {
		return !e.up() && bosses[e.Def] == ""
	}
	return !slices.ContainsFunc(f.Foes, func(e *Foe) bool { return !e.Called && e.up() })
}

// turnFace is one of the Invernia's faces falling, and the next one showing. After the first,
// every landmark the company stopped at gives something back.
func (s *State) turnFace(next string, rng *rand.Rand) {
	f := s.Fight
	for _, e := range s.foesUp() {
		e.Fled = true // the heart stops with her
	}
	marks := 0
	if next == "invernia_tormenta" {
		marks = len(s.Marks)
	}
	for _, h := range s.Heroes {
		if !slices.Contains(f.Heroes, h.ID) {
			continue
		}
		if h.HP <= 0 {
			h.HP = max(h.maxHP()*3/10, 1)
			s.emit(Event{Type: EvUp, Hero: h.ID, HP: h.HP})
		}
		s.heal(h, 4*marks, "")
		s.addBrasa(h, marks/2)
	}
	s.emit(Event{Type: EvPhase2, Amount: marks, Text: next})
	s.addFoe(next, 0, rng)
	if next == "invernia_tormenta" {
		s.addFoe("coracao_da_invernia", 0, rng)
	}
	if next == "alvorada" {
		s.tell("alvorada")
	}
	s.nextRound(rng)
}

// maxDaysLost is the most a fight can cost the calendar.
const maxDaysLost = 3

// raise gets the fallen back on their feet: a candle each, or two days, up to three a fight.
func (s *State) raise(who []string) (days int) {
	var slow []string
	for _, h := range s.Heroes {
		if h.HP > 0 || !slices.Contains(who, h.ID) {
			continue
		}
		h.HP = max(h.maxHP()*3/10, 1)
		h.Steps = 0 // falling costs no less than running
		if s.Candles > 0 {
			s.Candles--
			s.Stats.CandlesLit++
			s.emit(Event{Type: EvCandle, Hero: h.ID, Amount: s.Candles, HP: h.HP})
			if s.Loot != nil {
				s.Loot.Notes = append(s.Loot.Notes, "Uma Vela acesa: "+h.name()+" se levantou.")
			}
		} else {
			slow = append(slow, h.name())
			s.emit(Event{Type: EvUp, Hero: h.ID, HP: h.HP})
		}
	}
	days = min(2*len(slow), maxDaysLost)
	if s.Loot != nil && days > 0 {
		s.Loot.Notes = append(s.Loot.Notes, "Sem Velas: a recuperação de "+joinNames(slow)+" custou "+itoa(days)+" dias.")
	}
	return days
}

// bounty is what a creature is worth once beaten. One that ran leaves no gold.
func bounty(def *FoeDef, level, region int, fled bool) (xp, gold int) {
	n := level
	if def.Elite {
		n *= 2
	}
	switch {
	case fled:
	case def.Guardian > 0:
		gold = def.Guardian
	case region >= 2:
		gold = 5 * n / 2
	default:
		gold = 4 * n
	}
	return 5 * n, gold
}

// closeFight puts the heroes' affairs in order once it is over.
func (s *State) closeFight() {
	for _, e := range s.Fight.Foes {
		s.spit(e) // whoever ran doesn't leave their weapon behind
	}
	for _, h := range s.Heroes {
		h.Roll, h.Later = h.Later, nil
		var keep []Status
		for _, st := range h.Status {
			if st.ID == StPoison {
				keep = append(keep, st)
			}
		}
		h.Status = keep
	}
	s.Fight = nil
}

func (s *State) victory(rng *rand.Rand) {
	f := s.Fight
	s.emit(Event{Type: EvWin})
	if f.face() != nil {
		s.closeFight()
		s.Phase = PhaseVote
		s.Votes = map[string]string{}
		s.note("A Invernia caiu de joelhos.")
		return
	}
	loot := &Loot{Title: "Vitória", Items: []LootItem{}, Notes: []string{}}
	xp, gold := 0, 0
	var names []string
	for _, e := range f.Foes {
		def := e.def()
		if e.Called {
			continue
		}
		x, g := bounty(def, e.Level, f.Region, e.Fled)
		xp, gold = xp+x, gold+g
		names = append(names, def.Name)
	}
	p := s.Map.place(f.Place)
	if p != nil {
		// Whoever fell before the company stepped back counts too.
		for i, hp := range p.HP {
			if hp <= 0 {
				level, _, _ := s.strength(p.Foes[i], p.home())
				x, g := bounty(foes[p.Foes[i]], level, f.Region, false)
				xp, gold = xp+x, gold+g
				names = append(names, foes[p.Foes[i]].Name)
			}
		}
	}
	left := func(t *Thing, from string) { loot.Items = append(loot.Items, LootItem{Thing: t, From: from}) }
	drop := func(id string) { left(s.thing(id), "") }
	first := foes[f.Foes[0].Def]
	// What they carried and didn't break, and what beasts leave.
	for _, e := range f.Foes {
		if e.Called || e.Fled {
			continue
		}
		for _, t := range []*Thing{e.Weapon, e.Shield, e.Outfit} {
			if t != nil && !t.broken() {
				left(t, e.def().Name)
			}
		}
		if e.def().Leaves != "" && rng.IntN(100) < 40 {
			left(s.thing(e.def().Leaves), e.def().Name)
		}
	}
	armed := slices.ContainsFunc(f.Foes, func(e *Foe) bool { return e.Weapon != nil })
	switch {
	case f.Story != "":
	case first.ID == "nuno":
		loot.Title = "A última porta está aberta"
		s.note("Nuno baixou o arco.")
		s.tell("nuno")
	case first.ID == toad:
		loot.Title = "O que tinha na barriga do sapo"
		drop(hammer)
		drop(drawItem(rng, RarityCommon, ItemUse))
		gold += 60
		s.Stats.Toad = true
		s.note("O Grande Sapo Lendário caiu, e a marreta saiu de dentro dele.")
		s.tell("marreta")
	case f.Town > 0:
		loot.Title = "As lareiras estão acesas"
		s.hold(s.Map.place(f.Town))
		if town := s.Map.place(f.Town); town.Def == townIDs[3] && s.Flags[flagVigia] == 0 {
			s.Flags[flagVigia] = 1
			drop("besta_da_vigia")
			loot.Notes = append(loot.Notes, "Oto abriu a porta do Refúgio e entregou a besta da vigia.")
		}
		drop(drawItem(rng, RarityCommon, ItemUse))
		gold += 20 + 10*f.Region
	case first.Guardian > 0:
		rarity := RarityRare
		if first.ID == guardians[0] {
			rarity = RarityGood
		}
		a := drawItem(rng, rarity, gear...)
		b := a
		for b == a {
			b = drawItem(rng, rarity, gear...)
		}
		drop(a)
		drop(b)
		loot.One = true
		loot.Title = "A passagem está aberta"
		s.note("%s caiu.", first.Name)
		s.tell(map[string]string{guardians[0]: "lenda", guardians[1]: "promessa", guardians[2]: "sino"}[first.ID])
	case p != nil && p.Kind == KindOmen:
		gold += 40
		drop(drawItem(rng, RarityRare, gear...))
		for i := range s.Omens {
			if o := &s.Omens[i]; o.Place == p.ID {
				o.Down = true
				s.emit(Event{Type: EvOmenDown, Text: omenDef(o.Def).Name})
				loot.Notes = append(loot.Notes, omenDef(o.Def).Name+" passou.")
			}
		}
		s.Stats.Omens++
		s.note("%s caiu, e o vento mudou.", first.Name)
	default:
		if rng.IntN(100) < 35 {
			drop(drawItem(rng, RarityCommon, ItemUse))
		}
		if !armed && rng.IntN(100) < 20 {
			drop(drawGear(f.Region, rng))
		}
		s.note("Luta vencida: %s.", strings.Join(names, ", "))
	}
	for _, h := range s.Heroes {
		if slices.Contains(f.Heroes, h.ID) && h.wears("bolsa_de_fundo_duplo") {
			gold = gold * 5 / 4
		}
	}
	loot.Gold, loot.XP = gold, xp
	if !slices.ContainsFunc(s.Heroes, func(h *Hero) bool { return h.Level < MaxLevel }) {
		loot.XP = 0 // nobody has anything left to learn
	}
	s.Purse += gold
	s.Loot = loot
	s.emit(Event{Type: EvGold, Amount: gold})
	who := f.Heroes
	switch {
	case p != nil && p.Kind == KindTower:
		// She is behind it: the company steps back from the door, and goes in when it is ready.
		p.Foes, p.HP, p.Room = []string{"invernia"}, nil, 1
		for _, h := range s.Heroes {
			if h.At == p.At {
				h.At = f.From
			}
		}
	case p != nil:
		p.Gone = true
		p.HP = nil
	}
	if e := s.Map.place(f.Event); e != nil {
		e.Gone = true
	}
	if site := s.Map.place(f.Site); site != nil {
		site.Room++
	}
	story, town := f.Story, s.Map.place(f.Town)
	s.closeFight()
	if story == "ataque" {
		s.clapper()
	}
	if town != nil {
		town.Visited = true
		s.deliver(town, rng) // what it was waiting for, it can take now
	}
	days := s.raise(who)
	for _, h := range s.Heroes {
		s.gainXP(h, xp)
	}
	if p != nil && p.For != "" {
		s.questDone(p.For, rng)
	}
	s.Phase = PhaseLoot
	s.loseDays(days, rng)
}

// retreat is everyone still standing having run: the creatures stay as they were left,
// besides the ones that ran away themselves.
func (s *State) retreat(rng *rand.Rand) {
	f := s.Fight
	if p := s.Map.place(f.Place); p != nil {
		var who []string
		var life []int
		for _, e := range f.Foes {
			if !e.Called && !e.Fled {
				who, life = append(who, e.Def), append(life, e.HP)
			}
		}
		// The ones beaten in an earlier try stay in the count.
		for i, hp := range p.HP {
			if hp <= 0 {
				who, life = append(who, p.Foes[i]), append(life, 0)
			}
		}
		p.Foes, p.HP = who, life
		if f.face() != nil {
			p.Foes, p.HP = []string{"invernia"}, nil // she is whole again
		}
	}
	if town := s.Map.place(f.Town); town != nil && !town.Frozen {
		s.freeze(town, rng)
	}
	if f.Place > 0 {
		s.hero(f.Puller).At = f.From // even if they had to be carried
	}
	// What was stolen is gone with the thieves.
	who, story := f.Heroes, f.Story
	s.closeFight()
	s.Phase = PhaseRoad
	s.note("A comitiva recuou.")
	if story == "ataque" {
		s.clapper()
	}
	s.loseDays(s.raise(who), rng)
	if s.Phase == PhaseRoad {
		s.next(rng)
	}
}

// defeat is the whole company down: they wake up at the last safe place.
func (s *State) defeat(rng *rand.Rand) {
	f := s.Fight
	who := f.Heroes
	if p := s.Map.place(f.Place); p != nil {
		p.HP = nil // they are whole again
	}
	if town := s.Map.place(f.Town); town != nil && !town.Frozen {
		s.freeze(town, rng)
	}
	story := f.Story
	s.emit(Event{Type: EvLost})
	s.closeFight()
	s.Phase = PhaseRoad
	if story == "ataque" {
		s.clapper()
		s.note("Os guerreiros de gelo foram embora como vieram.")
		return
	}
	days := s.raise(who)
	haven := s.haven()
	for _, h := range s.Heroes {
		if slices.Contains(who, h.ID) {
			h.At = haven
			h.Busy, h.Roll = nil, nil
			h.Steps, h.Acted = 0, true
		}
	}
	lost := ""
	if days > 0 {
		lost = " Sem Velas, isso custou " + itoa(days) + " dias."
	}
	s.note("A luta foi perdida. Alguém trouxe a comitiva de volta.%s", lost)
	s.loseDays(days, rng)
	if s.Phase == PhaseRoad {
		s.next(rng)
	}
}
