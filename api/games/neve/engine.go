// Package neve is Antes da Neve, a cooperative journey for one to three people. A company
// of three goes up a valley, across a hex map and turn by turn, to meet the sorceress whose
// ice is coming down it. Anything risky is a row of slots; each slot succeeds with the
// chance the attribute says, and Brasa (embers) mends the ones that failed after the roll
// is seen. Nobody dies: a fall costs a candle or two days, and only the ice can beat the
// company.
//
// The rules are pure: Setup makes a State and Apply runs one action on it. game.go keeps
// the State in the database and view.go says what each player may see of it.
package neve

import (
	"fmt"
	"math/rand/v2"
	"slices"
)

const (
	MinPlayers = 1
	MaxPlayers = 3
	PartySize  = 3
	BagSize    = 16
	MaxCandles = 5
	MaxLevel   = 8
	maxEvents  = 120
)

// version is the rules a match is played by. One started by older rules can't go on (game.go).
const version = 2

// Phases of a journey.
const (
	PhasePick  = "preparo"  // choosing the company
	PhaseRoad  = "estrada"  // walking the map
	PhaseMeet  = "encontro" // someone reached a group: fight, ambush or retreat
	PhaseFight = "combate"
	PhaseLoot  = "espolio" // sharing what a fight left
	PhaseVote  = "escolha" // the Invernia fell: what now?
	PhaseBell  = "sino"    // they chose the bell: ring it
	PhaseOver  = "fim"
)

// Difficulties.
const (
	Easy   = "passeio"
	Normal = "jornada"
	Hard   = "invernada"
)

// RuleError is a broken rule; its message is shown to players (Portuguese).
type RuleError struct{ Msg string }

func (e *RuleError) Error() string       { return e.Msg }
func (e *RuleError) UserMessage() string { return e.Msg }

func ruleErr(format string, a ...any) error { return &RuleError{Msg: fmt.Sprintf(format, a...)} }

// Options are the host's lobby settings.
type Options struct {
	Difficulty string `json:"difficulty"`
}

// Level is what a difficulty changes.
type Level struct {
	Pace    int    // how far the ice comes in a day, in tenths of a row
	Candles int    // at the start
	Life    int    // creatures' life, in percent
	Damage  int    // added to every hit of theirs
	Omens   [3]int // the days the omens wake
}

var levels = map[string]Level{
	Easy:   {Pace: 10, Candles: 4, Life: 85, Omens: [3]int{8, 14, 20}},
	Normal: {Pace: 13, Candles: 3, Life: 92, Omens: [3]int{6, 11, 16}},
	Hard:   {Pace: 15, Candles: 2, Life: 102, Damage: 1, Omens: [3]int{5, 9, 13}},
}

// Seasons, by how far the ice has come.
const (
	SeasonGold   = "dourado"
	SeasonLeaves = "folhas"
	SeasonFrost  = "geada"
	SeasonSnow   = "neve"
)

// Event is something that happened, in order, so the screens can show it one step at a time.
type Event struct {
	Seq      int    `json:"seq"`
	Type     string `json:"type"`
	Hero     string `json:"hero,omitempty"`      // the hero it happened to
	Foe      int    `json:"foe,omitempty"`       // the creature it happened to
	FromHero string `json:"from_hero,omitempty"` // who did it
	FromFoe  int    `json:"from_foe,omitempty"`
	Ally     string `json:"ally,omitempty"` // who a roll is for
	Amount   int    `json:"amount,omitempty"`
	HP       int    `json:"hp"` // life left after a hit or a heal
	Status   string `json:"status,omitempty"`
	Item     string `json:"item,omitempty"`
	Text     string `json:"text,omitempty"`
	Slots    []Slot `json:"slots,omitempty"`
	Perfect  bool   `json:"perfect,omitempty"`
	X        int    `json:"x,omitempty"`
	Y        int    `json:"y,omitempty"`
	Place    int    `json:"place,omitempty"` // who or what on the map it is about
}

// Note is a line of the journey's diary.
type Note struct {
	Day  int    `json:"day"`
	Text string `json:"text"`
}

// Hero is one of the company.
type Hero struct {
	ID       string    `json:"id"`
	Owner    string    `json:"owner"`
	Level    int       `json:"level"`
	XP       int       `json:"xp"`
	HP       int       `json:"hp"`
	Life     int       `json:"life"` // most life, before what they wear
	Brasa    int       `json:"brasa"`
	Hearth   int       `json:"hearth"` // most Brasa, before what they wear
	Sparks   int       `json:"sparks"`
	Attr     [6]int    `json:"attr"`
	Weapon   *Thing    `json:"weapon"`
	Shield   *Thing    `json:"shield,omitempty"`
	Outfit   *Thing    `json:"outfit,omitempty"`
	Trinkets [2]*Thing `json:"trinkets"`
	Back     bool      `json:"back,omitempty"` // stands in the back row
	At       Hex       `json:"at"`
	Steps    int       `json:"steps"`
	Acted    bool      `json:"acted,omitempty"`  // the turn's action is spent
	Done     bool      `json:"done"`             // their turn today is over
	Camped   bool      `json:"camped,omitempty"` // and it ended with the action unspent: a good camp
	Ambush   bool      `json:"ambush,omitempty"` // or lying in wait for whatever comes
	Rested   string    `json:"rested"`           // a day that ended for good: "", inn (a bed), vigil
	Status   []Status  `json:"status,omitempty"`
	Busy     *Busy     `json:"busy,omitempty"`  // what they are looking at: a village, an event…
	Roll     *Roll     `json:"roll,omitempty"`  // a roll of theirs on the road, waiting for Brasa
	Later    *Roll     `json:"later,omitempty"` // that roll, put aside while a fight goes on
	Goat     int       `json:"goat,omitempty"`  // days the goat still follows them
	Goal     *Hex      `json:"goal,omitempty"`  // where whoever plays them says they are going
	Pending  []string  `json:"pending,omitempty"`
}

// Busy is what a hero is looking at on the map.
type Busy struct {
	Kind  string `json:"kind"`  // vila, evento, marco, sitio, bau
	Place int    `json:"place"` // id of the place
	Text  string `json:"text,omitempty"`
	Over  bool   `json:"over,omitempty"` // it is settled: only leaving is left
}

// Omen is one of winter's three omens.
type Omen struct {
	Def   string `json:"def"`
	Day   int    `json:"day"`
	Awake bool   `json:"awake"`
	Down  bool   `json:"down"`
	Place int    `json:"place"`
}

// Quest is an errand from a village's board.
type Quest struct {
	Def   string `json:"def"`
	Place int    `json:"place,omitempty"` // the group to beat, if any
	Done  bool   `json:"done"`
}

// LootItem is one thing on the ground after a fight.
type LootItem struct {
	*Thing
	By   string `json:"by,omitempty"`   // who got it: a hero, "alforje", or "ouro" for what was scrapped
	From string `json:"from,omitempty"` // who was carrying it
}

// Loot is what a fight or a chest left.
type Loot struct {
	Title string     `json:"title"`
	Gold  int        `json:"gold"`
	XP    int        `json:"xp"`
	Items []LootItem `json:"items"`
	One   bool       `json:"one"`   // only one of the items may be taken
	Notes []string   `json:"notes"` // what else happened: levels, candles, quests
}

// Meeting is a hero face to face with a group.
type Meeting struct {
	Hero  string `json:"hero"`
	Place int    `json:"place"`
	From  Hex    `json:"from"`  // where a retreat goes back to
	Stuck bool   `json:"stuck"` // an omen caught them: there is no retreat
}

// Stats are counted along the journey, for the ending and the achievements.
type Stats struct {
	Fights     int  `json:"fights"`
	Perfects   int  `json:"perfects"`
	Broken     int  `json:"broken"` // things that broke in the company's hands
	CandlesLit int  `json:"candles_lit"`
	Falls      int  `json:"falls"`
	Camps      int  `json:"camps"` // nights with the three together
	Omens      int  `json:"omens"`
	Villages   int  `json:"villages"`       // defended or freed
	Paid       bool `json:"paid"`           // paid the ferryman
	Leaves     bool `json:"leaves"`         // stopped to watch the leaves
	Toad       bool `json:"toad,omitempty"` // beat the Grande Sapo
	Farthest   int  `json:"farthest"`       // the northernmost row reached
	DaysLost   int  `json:"days_lost"`      // to falls
	SureHand   []string
	LastEmber  []string
}

// State is a whole journey.
type State struct {
	V          int               `json:"v"` // the version of the rules it was started with
	Difficulty string            `json:"difficulty"`
	Phase      string            `json:"phase"`
	Day        int               `json:"day"`
	Players    []string          `json:"players"`
	Heroes     []*Hero           `json:"heroes"`
	Purse      int               `json:"purse"`
	Candles    int               `json:"candles"`
	Bag        []*Thing          `json:"bag"`
	NextUID    int               `json:"next_uid"`
	Turn       string            `json:"turn,omitempty"`  // on the road: whose turn it is
	Queue      []string          `json:"queue,omitempty"` // and today's order
	Ice        int               `json:"ice"`             // the southern edge of the ice, in tenths of a row
	Hold       int               `json:"hold,omitempty"`  // days it still waits, for a village that stood
	Bands      int               `json:"bands,omitempty"` // regions its patrols have already come to
	Due        []int             `json:"due,omitempty"`   // places that got to somebody in the night
	Stories    []string          `json:"stories,omitempty"`
	Map        Map               `json:"map"`
	Omens      []Omen            `json:"omens"`
	Quests     []Quest           `json:"quests"`
	Marks      []string          `json:"marks"` // landmarks visited
	Flags      map[string]int    `json:"flags"` // lasting effects of events and blessings
	Haven      Hex               `json:"haven"` // where a lost fight wakes up
	Meeting    *Meeting          `json:"meeting,omitempty"`
	Fight      *Fight            `json:"fight,omitempty"`
	Loot       *Loot             `json:"loot,omitempty"`
	Events     []Event           `json:"events"`
	Diary      []Note            `json:"diary"`
	Seq        int               `json:"seq"`
	Stats      Stats             `json:"stats"`
	Votes      map[string]string `json:"votes,omitempty"`   // user to what they want done
	Counted    bool              `json:"counted,omitempty"` // the host went on without whoever is away
	Ending     string            `json:"ending,omitempty"`
	Won        bool              `json:"won"`
	Score      int               `json:"score"`
	// Who is playing for someone who stepped away: hero to user, until the owner acts.
	Stood map[string]string `json:"stood,omitempty"`
	// When something last happened, in Unix milliseconds; 0 in matches from before it was kept.
	Changed int64 `json:"changed,omitempty"`
	idle    bool  // nothing has happened for a while: anybody may play for anybody
}

// Action is something a player does.
type Action struct {
	Type    string `json:"type"`
	Hero    string `json:"hero,omitempty"`
	X       int    `json:"x,omitempty"`
	Y       int    `json:"y,omitempty"`
	With    bool   `json:"with,omitempty"` // move: the player's other heroes go too
	All     bool   `json:"all,omitempty"`  // end_day: all of the player's heroes
	Do      string `json:"do,omitempty"`
	Item    string `json:"item,omitempty"`
	UID     int    `json:"uid,omitempty"`   // the very thing, when it is one of several
	Index   int    `json:"index,omitempty"` // which trinket slot, or which loot
	Option  string `json:"option,omitempty"`
	Ability string `json:"ability,omitempty"`
	Target  int    `json:"target,omitempty"` // a creature
	Ally    string `json:"ally,omitempty"`   // a hero
	Slots   []int  `json:"slots,omitempty"`
	How     string `json:"how,omitempty"`
	For     string `json:"for,omitempty"`  // pick: whoever the host is choosing for
	Row     string `json:"row,omitempty"`  // frente or tras
	Day     int    `json:"day,omitempty"`  // the day it was meant for: a late one is refused
	Rev     int    `json:"rev,omitempty"`  // in a fight: the View.Rev it answers
	Room    *int   `json:"room,omitempty"` // choose, in a site: the room it was meant for
}

// CheckDifficulty normalizes the lobby's options.
func (o Options) check() (Options, error) {
	if o.Difficulty == "" {
		o.Difficulty = Normal
	}
	if _, ok := levels[o.Difficulty]; !ok {
		return o, ruleErr("Dificuldade inválida.")
	}
	return o, nil
}

// Setup starts a journey: the players still have to choose who goes.
func Setup(players []string, o Options) (*State, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, ruleErr("Antes da Neve é para 1 a %d pessoas.", MaxPlayers)
	}
	o, err := o.check()
	if err != nil {
		return nil, err
	}
	l := levels[o.Difficulty]
	return &State{
		V:          version,
		Difficulty: o.Difficulty,
		Phase:      PhasePick,
		Day:        1,
		Players:    slices.Clone(players),
		Purse:      30,
		Candles:    l.Candles,
		Ice:        Rows * 10,
		Flags:      map[string]int{},
	}, nil
}

func (s *State) level() Level {
	if l, ok := levels[s.Difficulty]; ok {
		return l
	}
	return levels[Normal]
}

// season is how the valley looks, by how much of it the ice has.
func (s *State) season() string {
	switch row := s.front(); {
	case row <= 8:
		return SeasonSnow
	case row <= 17:
		return SeasonFrost
	case row <= 25:
		return SeasonLeaves
	}
	return SeasonGold
}

func (s *State) hero(id string) *Hero {
	for _, h := range s.Heroes {
		if h.ID == id {
			return h
		}
	}
	return nil
}

func (s *State) emit(e Event) {
	s.Seq++
	e.Seq = s.Seq
	s.Events = append(s.Events, e)
	if n := len(s.Events); n > maxEvents {
		s.Events = slices.Clone(s.Events[n-maxEvents:])
	}
}

// note writes a line in the diary.
func (s *State) note(format string, a ...any) {
	s.Diary = append(s.Diary, Note{Day: s.Day, Text: fmt.Sprintf(format, a...)})
}

// omen reports whether the omen's effect is on the company now.
func (s *State) omen(def string) bool {
	return slices.ContainsFunc(s.Omens, func(o Omen) bool { return o.Def == def && o.Awake && !o.Down })
}

// picker is whose turn it is to choose a hero: the players take turns, in seat order.
func (s *State) picker() string {
	if len(s.Heroes) >= PartySize {
		return ""
	}
	// Someone may have put a hero back, so the turn goes to whoever has the fewest.
	best, least := "", PartySize+1
	for _, p := range s.Players {
		n := 0
		for _, h := range s.Heroes {
			if h.Owner == p {
				n++
			}
		}
		if n < least {
			best, least = p, n
		}
	}
	return best
}

// Apply runs one action of user's. rng decides every roll and draw. A refused action
// leaves the journey as it was: game.go drops the State when Apply returns an error.
func Apply(s *State, user string, host bool, a Action, rng *rand.Rand) error {
	if !slices.Contains(s.Players, user) {
		return ruleErr("Você não está nessa jornada.")
	}
	// Two people pressing the same button: the second finds it done, and that is fine.
	switch {
	case a.Type == "depart" && s.Phase != PhasePick, a.Type == "move_on" && s.Phase != PhaseLoot,
		(a.Type == "ring" || a.Type == "vote" || a.Type == "decide") && s.Phase == PhaseOver && s.Won,
		(a.Type == "vote" || a.Type == "decide") && s.Phase == PhaseBell:
		return nil
	}
	if s.Phase == PhaseOver {
		return ruleErr("A jornada já acabou.")
	}
	if a.Day != 0 && a.Day != s.Day {
		return ruleErr("Esse dia já passou.")
	}
	switch s.Phase {
	case PhasePick:
		return s.applyPick(user, host, a, rng)
	case PhaseLoot:
		return s.applyLoot(user, host, a, rng)
	case PhaseVote:
		return s.applyVote(user, host, a)
	}
	// Everything else is done by a hero: by whoever plays them, or by someone in their place
	// (when that person's phone is off).
	h := s.hero(a.Hero)
	if h == nil {
		return ruleErr("Esse herói não está na comitiva.")
	}
	if !s.may(h, user, host) {
		return notYours(h)
	}
	switch s.Phase {
	case PhaseRoad:
		return s.applyRoad(h, a, rng)
	case PhaseMeet:
		return s.applyMeet(h, a, rng)
	case PhaseFight:
		return s.applyFight(h, a, rng)
	case PhaseBell:
		if a.Type != "ring" {
			return ruleErr("Só falta tocar o Sino.")
		}
		if h != s.ringer() {
			return ruleErr("Quem toca o Sino é %s.", s.ringer().name())
		}
		s.emit(Event{Type: EvRing, Hero: h.ID})
		s.note("%s tocou o Sino da Alvorada.", h.name())
		s.tell("fim-sino")
		s.finish(EndRing)
		return nil
	}
	return ruleErr("Ação inválida.")
}

// may says user can act for a hero: it is theirs, they are the host, nothing has happened for
// a while, or they already took over and the owner hasn't come back.
func (s *State) may(h *Hero, user string, host bool) bool {
	return h.Owner == user || host || s.idle || s.Stood[h.ID] == user
}

func notYours(h *Hero) error {
	return ruleErr("Quem joga com %s é outra pessoa, e ainda pode jogar. Espere um pouco: se nada acontecer, qualquer um joga no lugar.", h.name())
}

// stand remembers who acted for the heroes of an action that was just taken.
func (s *State) stand(user string, a Action) {
	h := s.hero(a.Hero)
	if h == nil {
		return
	}
	for _, o := range s.Heroes {
		if o != h && !((a.All || a.With) && o.Owner == h.Owner) {
			continue
		}
		if o.Owner == user {
			delete(s.Stood, o.ID)
			continue
		}
		if s.Stood == nil {
			s.Stood = map[string]string{}
		}
		s.Stood[o.ID] = user
	}
}

func (s *State) applyPick(user string, host bool, a Action, rng *rand.Rand) error {
	switch a.Type {
	case "pick":
		def := heroDefs[a.Hero]
		if def == nil {
			return ruleErr("Esse herói não existe.")
		}
		if s.hero(a.Hero) != nil {
			return ruleErr("%s já está na comitiva.", def.Name)
		}
		if len(s.Heroes) >= PartySize {
			return ruleErr("A comitiva já tem três heróis.")
		}
		// The host may choose for whoever's turn it is, by name: their phone may be off.
		who := user
		if a.For != "" && a.For != user {
			if !host {
				return ruleErr("Só o anfitrião escolhe por outra pessoa.")
			}
			who = a.For
		}
		if s.picker() != who {
			return ruleErr("Agora é a vez de outra pessoa escolher.")
		}
		s.Heroes = append(s.Heroes, s.newHero(def, who))
		s.emit(Event{Type: EvPick, Hero: a.Hero})
		return nil
	case "unpick":
		i := slices.IndexFunc(s.Heroes, func(h *Hero) bool { return h.ID == a.Hero })
		if i < 0 || (s.Heroes[i].Owner != user && !host) {
			return ruleErr("Você não escolheu esse herói.")
		}
		s.Heroes = slices.Delete(s.Heroes, i, i+1)
		return nil
	case "depart":
		if !host {
			return ruleErr("Quem abre a estrada é o anfitrião.")
		}
		if len(s.Heroes) < PartySize {
			return ruleErr("Faltam heróis: a comitiva tem sempre três.")
		}
		s.depart(rng)
		return nil
	}
	return ruleErr("Ação inválida.")
}

// depart packs the bags, draws the map and starts the journey, on the night the ice first came.
func (s *State) depart(rng *rand.Rand) {
	for _, h := range s.Heroes {
		for _, id := range heroDefs[h.ID].Pack {
			s.Bag = append(s.Bag, s.thing(id))
		}
	}
	s.Bag = append(s.Bag, s.thing("geleia_da_vo"))
	s.Map = generate(rng)
	start := s.Map.village(0).At
	s.Haven = start
	s.Map.village(0).Visited = true
	names := omenIDs()
	rng.Shuffle(len(names), func(i, j int) { names[i], names[j] = names[j], names[i] })
	for i, d := range s.level().Omens {
		s.Omens = append(s.Omens, Omen{Def: names[i], Day: d})
	}
	for i := range s.Map.Places {
		if p := &s.Map.Places[i]; p.Kind == KindTown {
			s.stock(p, rng)
		}
	}
	for _, h := range s.Heroes {
		h.At = start
		h.HP = h.maxHP()
		s.reveal(h)
	}
	s.morning()
	s.emit(Event{Type: EvDay, Amount: 1})
	s.tell("ataque")
	s.startFight(s.Heroes[0], &Fight{Story: "ataque", From: start}, []string{"congelado_espada", "congelado_lanca"}, nil, rng)
}

// morning starts a day: everyone has their steps and their action back, and the fastest goes first.
func (s *State) morning() {
	s.Queue = nil
	for _, h := range s.Heroes {
		h.Done, h.Camped, h.Ambush, h.Acted, h.Rested = false, false, false, false, ""
		h.Steps = s.steps(h)
		s.Queue = append(s.Queue, h.ID)
	}
	slices.SortStableFunc(s.Queue, func(a, b string) int { return s.hero(b).attr(s, Pre) - s.hero(a).attr(s, Pre) })
	s.Turn = s.Queue[0]
}

// pass gives the turn to the next one who still has it; false when the day is over.
func (s *State) pass() bool {
	for _, id := range s.Queue {
		if !s.hero(id).Done {
			s.Turn = id
			return true
		}
	}
	s.Turn = ""
	return false
}

// finish ends the journey. how is what the company chose; "" when the ice got there first.
func (s *State) finish(how string) {
	s.Phase = PhaseOver
	s.Ending, s.Won = how, how != ""
	s.Meeting, s.Fight, s.Loot, s.Turn = nil, nil, nil, ""
	for _, h := range s.Heroes {
		h.Busy, h.Roll = nil, nil
	}
	if !s.Won {
		s.note("O gelo chegou a Trigal-de-Baixo.")
	}
	s.Score = s.score()
	s.emit(Event{Type: EvOver, Text: how})
}

// ringer is the hero who rings the bell: the most devout still standing at the tower.
func (s *State) ringer() *Hero {
	here := s.Heroes
	if i := slices.IndexFunc(s.Map.Places, func(p Place) bool { return p.Kind == KindTower }); i >= 0 {
		at := slices.DeleteFunc(s.near(s.Map.Places[i].At), func(h *Hero) bool { return h.HP < 1 })
		if len(at) > 0 {
			here = at
		}
	}
	var best *Hero
	for _, h := range here {
		if h.HP > 0 && (best == nil || h.attr(s, Dev) > best.attr(s, Dev)) {
			best = h
		}
	}
	return best
}
