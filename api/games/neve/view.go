package neve

import (
	"cmp"
	"maps"
	"slices"
	"strings"
)

// The journey as the phones get it. Everyone in the company sees the same things, besides
// `mine` and which of their own heroes could take a test (`tries`). What never leaves the
// server: hexes nobody has seen, what is inside a chest or an event before someone opens it,
// and the names of omens still more than two days away.

type View struct {
	// The match and how many actions it has taken: a phone may get an older snapshot after a
	// newer one, and drops it.
	Match      string            `json:"match"`
	Rev        int               `json:"rev"`
	Phase      string            `json:"phase"`
	Difficulty string            `json:"difficulty"`
	Seq        int               `json:"seq"`
	Day        int               `json:"day"`
	Snow       int               `json:"snow"`
	Close      int               `json:"close"`
	Season     string            `json:"season"`
	Region     int               `json:"region"`
	Calendar   []Mark            `json:"calendar"`
	Picker     string            `json:"picker,omitempty"`
	Mine       []string          `json:"mine"`
	Heroes     []HeroView        `json:"heroes"`
	Purse      int               `json:"purse"`
	Candles    int               `json:"candles"`
	MaxCandles int               `json:"max_candles"`
	Bag        []string          `json:"bag"`
	BagSize    int               `json:"bag_size"`
	Omens      []Words           `json:"omens"`
	Effects    []Words           `json:"effects"`
	Quests     []QuestView       `json:"quests"`
	Marks      []string          `json:"marks"`
	Map        *MapView          `json:"map,omitempty"`
	Reach      map[string][]Step `json:"reach"`
	Towns      []TownView        `json:"towns"`
	Meeting    *MeetView         `json:"meeting,omitempty"`
	Fight      *FightView        `json:"fight,omitempty"`
	Loot       *Loot             `json:"loot,omitempty"`
	Ringer     string            `json:"ringer,omitempty"`
	Events     []Event           `json:"events"`
	Diary      []Note            `json:"diary"`
	Ending     *Ending           `json:"ending,omitempty"`
	// Who is playing for someone who stepped away: hero to user.
	Stood map[string]string `json:"stood"`
	// When something last happened, in Unix milliseconds: standIn after it, anybody may play
	// for anybody. 0 when nobody knows.
	Changed int64 `json:"changed,omitempty"`
}

// Mark is something written on the calendar.
type Mark struct {
	Day  int    `json:"day"`
	Kind string `json:"kind"` // pressagio, neve, fecha
	Name string `json:"name,omitempty"`
	Down bool   `json:"down,omitempty"`
}

// Words is a lasting effect in words.
type Words struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

type QuestView struct {
	Name   string `json:"name"`
	Text   string `json:"text"`
	Reward string `json:"reward"`
	Done   bool   `json:"done"`
}

type HeroView struct {
	ID       string    `json:"id"`
	Owner    string    `json:"owner"`
	Level    int       `json:"level"`
	XP       int       `json:"xp"`
	XPFrom   int       `json:"xp_from"`
	XPTo     int       `json:"xp_to"`
	HP       int       `json:"hp"`
	Max      int       `json:"max"`
	Brasa    int       `json:"brasa"`
	MaxBrasa int       `json:"max_brasa"`
	Sparks   int       `json:"sparks"`
	Attr     [6]int    `json:"attr"`
	Armor    int       `json:"armor"`
	Resist   int       `json:"resist"`
	Weapon   string    `json:"weapon"`
	Outfit   string    `json:"outfit"`
	Trinkets [2]string `json:"trinkets"`
	X        int       `json:"x"`
	Y        int       `json:"y"`
	Steps    int       `json:"steps"`
	MaxSteps int       `json:"max_steps"`
	Done     bool      `json:"done"`
	Marched  bool      `json:"marched"`
	Rested   string    `json:"rested,omitempty"`
	March    int       `json:"march"` // the forced march's chance
	Status   []Status  `json:"status"`
	Night    string    `json:"night,omitempty"` // what sleeping where they are would give
	Busy     *BusyView `json:"busy,omitempty"`
	Roll     *RollView `json:"roll,omitempty"`
}

// RollView is a roll waiting for its owner. ByHits says what each number of successes gets.
type RollView struct {
	Target int      `json:"target,omitempty"` // the creature it is aimed at
	Ally   string   `json:"ally,omitempty"`   // or the hero it is for
	Kind   string   `json:"kind"`
	Label  string   `json:"label"`
	Attr   Attr     `json:"attr"`
	Chance int      `json:"chance"`
	Need   int      `json:"need"`
	Slots  []Slot   `json:"slots"`
	ByHits []string `json:"by_hits"`
	// It already did all it is for, and what a Brasa is still worth.
	Enough string `json:"enough,omitempty"`
}

type BusyView struct {
	Kind    string       `json:"kind"`
	Def     string       `json:"def,omitempty"`
	Name    string       `json:"name"`
	Lines   []string     `json:"lines"`
	Result  string       `json:"result,omitempty"`
	Over    bool         `json:"over"`
	Choices []ChoiceView `json:"choices"`
	Rooms   int          `json:"rooms,omitempty"`
	Room    int          `json:"room,omitempty"`
}

type ChoiceView struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Text   string `json:"text"`
	Attr   string `json:"attr,omitempty"`
	Slots  int    `json:"slots,omitempty"`
	Need   int    `json:"need,omitempty"`
	Chance int    `json:"chance,omitempty"` // of each slot
	Odds   int    `json:"odds,omitempty"`   // of it working
	Gold   int    `json:"gold,omitempty"`
	Ally   string `json:"ally,omitempty"`   // who takes the test, or gets the gift
	Only   string `json:"only,omitempty"`   // it is there because of this hero
	Why    string `json:"why,omitempty"`    // why it can't be chosen now
	Option string `json:"option,omitempty"` // what to send, when it isn't the id
	Item   string `json:"item,omitempty"`   // what it takes from the bag
	// The same test by each hero of the viewer's who is there and could take it.
	Tries []Try `json:"tries,omitempty"`
}

// Try is a test in someone else's hands.
type Try struct {
	Hero   string `json:"hero"`
	Chance int    `json:"chance"`         // of each slot
	Pass   int    `json:"pass,omitempty"` // of it working, when it needs successes
}

type MapView struct {
	Cols   int         `json:"cols"`
	Rows   int         `json:"rows"`
	Tiles  []TileView  `json:"tiles"`
	Places []PlaceView `json:"places"`
}

type TileView struct {
	X    int    `json:"x"`
	Y    int    `json:"y"`
	T    string `json:"t"`
	Near bool   `json:"near,omitempty"` // a hero sees it now
	Cost int    `json:"cost,omitempty"`
}

type PlaceView struct {
	ID    int       `json:"id"`
	Kind  string    `json:"kind"`
	X     int       `json:"x"`
	Y     int       `json:"y"`
	Def   string    `json:"def,omitempty"`
	Name  string    `json:"name"`
	Text  string    `json:"text,omitempty"`
	Foes  []FoeCard `json:"foes,omitempty"`
	Done  bool      `json:"done,omitempty"`
	Quest bool      `json:"quest,omitempty"`
}

// FoeCard is a creature seen from afar.
type FoeCard struct {
	Def   string `json:"def"`
	Name  string `json:"name"`
	Level int    `json:"level"`
	HP    int    `json:"hp"`
	Max   int    `json:"max"`
	Flies bool   `json:"flies,omitempty"` // at times only ranged weapons reach it
}

type Step struct {
	X    int `json:"x"`
	Y    int `json:"y"`
	Cost int `json:"cost"`
	// The way there, as x,y pairs one after the other.
	Way []int `json:"way"`
}

type TownView struct {
	Place  int            `json:"place"`
	Def    string         `json:"def"`
	Name   string         `json:"name"`
	Folk   string         `json:"folk"`
	Line   string         `json:"line"`
	Heroes []string       `json:"heroes"` // who is there
	Inn    int            `json:"inn"`
	Half   bool           `json:"half,omitempty"` // the inn only gives half the life back
	Soup   int            `json:"soup"`
	Broth  int            `json:"broth"` // the life a soup is worth
	Bless  int            `json:"bless,omitempty"`
	Candle int            `json:"candle,omitempty"`
	Forge  int            `json:"forge,omitempty"`
	Free   bool           `json:"free,omitempty"` // the next work at the forge is on the house
	Offers []OfferView    `json:"offers"`
	Sell   map[string]int `json:"sell"`
	Quest  *QuestView     `json:"quest,omitempty"`
	Relic  string         `json:"relic,omitempty"`
	Quim   bool           `json:"quim,omitempty"`
}

type OfferView struct {
	Item  string `json:"item"`
	Price int    `json:"price"`
	Sold  bool   `json:"sold,omitempty"`
}

type MeetView struct {
	Hero   string    `json:"hero"`
	With   []string  `json:"with"` // who joins the fight
	Name   string    `json:"name"`
	Foes   []FoeCard `json:"foes"`
	Ambush int       `json:"ambush"` // the odds of an ambush working
	Chance int       `json:"chance"`
	Stuck  bool      `json:"stuck,omitempty"`
	Toll   int       `json:"toll,omitempty"`
	Region int       `json:"region"`
}

type FightView struct {
	Region int       `json:"region"`
	Tower  bool      `json:"tower,omitempty"`
	Round  int       `json:"round"`
	Order  []Turn    `json:"order"`
	At     int       `json:"at"`
	Acting string    `json:"acting,omitempty"`
	Heroes []string  `json:"heroes"`
	Left   []string  `json:"left,omitempty"` // who ran
	Guard  []string  `json:"guard"`
	Cover  Cover     `json:"cover"`
	Hush   bool      `json:"hush,omitempty"`
	Tired  bool      `json:"tired,omitempty"` // it has gone on too long: the weapons' cures are worth half
	Foes   []FoeView `json:"foes"`
	Acts   *Acts     `json:"acts,omitempty"` // what the acting hero can do
}

type FoeView struct {
	ID     int      `json:"id"`
	Def    string   `json:"def"`
	Name   string   `json:"name"`
	Level  int      `json:"level"`
	HP     int      `json:"hp"`
	Max    int      `json:"max"`
	Armor  int      `json:"armor"`
	Resist int      `json:"resist"`
	Speed  int      `json:"speed"`
	Aim    int      `json:"aim"`
	Trait  string   `json:"trait,omitempty"`
	Status []Status `json:"status"`
	Fled   bool     `json:"fled,omitempty"`
	Aloft  bool     `json:"aloft,omitempty"`   // out of reach of close weapons now
	Flies  bool     `json:"flies,omitempty"`   // at times it is
	NoStun bool     `json:"no_stun,omitempty"` // a stun only rattles it
	Intent *Intent  `json:"intent,omitempty"`
	Moves  []Words  `json:"moves"`
}

// Intent is what a creature is about to do.
type Intent struct {
	Name   string `json:"name"`
	Kind   string `json:"kind"` // golpe, todos, estado, espera
	Target string `json:"target,omitempty"`
	Max    int    `json:"max,omitempty"` // the most it can do to them
	Text   string `json:"text,omitempty"`
}

type Acts struct {
	Abilities []AbilityView `json:"abilities"`
	Class     ClassView     `json:"class"`
	Flee      int           `json:"flee"`
	Hourglass bool          `json:"hourglass,omitempty"`
	Ready     bool          `json:"ready,omitempty"` // the next ability is a sure Perfeito
	Spark     bool          `json:"spark,omitempty"` // defending now gives a Faísca
}

type AbilityView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Side  string `json:"side"` // inimigo, inimigos, aliado, aliados
	Magic bool   `json:"magic,omitempty"`
	Slots int    `json:"slots"`
	Text  string `json:"text,omitempty"`
	// Life given back, by successes, to each hero it could go to.
	Heal map[string][]int `json:"heal,omitempty"`
	Aims []AimView        `json:"aims,omitempty"`
	// The chance of each slot when it has no creature of its own to aim at.
	Chance int    `json:"chance,omitempty"`
	Why    string `json:"why,omitempty"`
}

// AimView is an ability against one creature.
type AimView struct {
	Foe    int   `json:"foe"`
	Chance int   `json:"chance"`
	Damage []int `json:"damage"`        // by successes, from 0
	Out    bool  `json:"out,omitempty"` // out of reach
	// What moves the chance away from the hero's attribute.
	Why string `json:"why,omitempty"`
	// What the ability does besides damage, when it isn't the same against this creature.
	Text string `json:"text,omitempty"`
}

type ClassView struct {
	Name string `json:"name"`
	Text string `json:"text"`
	Side string `json:"side"`
	Why  string `json:"why,omitempty"`
	// Against each creature, when it is a blow of its own (Isolda's and Coruja's).
	Aims []AimView `json:"aims,omitempty"`
}

type Ending struct {
	Won     bool    `json:"won"`
	Summary string  `json:"summary"`
	Score   int     `json:"score"`
	Day     int     `json:"day"`
	Marks   int     `json:"marks"`
	Omens   int     `json:"omens"`
	Candles int     `json:"candles"`
	Fights  int     `json:"fights"`
	Perfect int     `json:"perfects"`
	Lines   []Words `json:"lines"` // hero id, their ending
	Last    string  `json:"last"`
}

// ViewOf is the journey as user sees it.
func ViewOf(s *State, user string) *View {
	l := s.level()
	v := &View{
		Phase: s.Phase, Difficulty: s.Difficulty, Seq: s.Seq, Day: s.Day, Snow: l.Snow, Close: l.Close, Season: s.season(s.Day),
		Picker: s.pickerNow(), Purse: s.Purse, Candles: s.Candles, MaxCandles: MaxCandles, Bag: s.Bag, BagSize: BagSize,
		Marks: s.Marks, Events: s.Events, Diary: s.Diary, Loot: s.Loot, Reach: map[string][]Step{},
		Mine: []string{}, Heroes: []HeroView{}, Omens: []Words{}, Effects: []Words{}, Quests: []QuestView{}, Towns: []TownView{}, Calendar: []Mark{},
		Stood: s.Stood, Changed: s.Changed,
	}
	if v.Stood == nil {
		v.Stood = map[string]string{}
	}
	for _, p := range []*[]string{&v.Bag, &v.Marks} {
		if *p == nil {
			*p = []string{}
		}
	}
	if v.Events == nil {
		v.Events = []Event{}
	}
	if v.Diary == nil {
		v.Diary = []Note{}
	}
	for _, h := range s.Heroes {
		if h.Owner == user {
			v.Mine = append(v.Mine, h.ID)
		}
		v.Heroes = append(v.Heroes, s.heroView(h, user))
	}
	if s.Phase == PhasePick {
		return v
	}
	v.Region = Hex{Y: s.Stats.Farthest}.region()
	for _, o := range s.Omens {
		def := omenDef(o.Def)
		m := Mark{Day: o.Day, Kind: "pressagio", Down: o.Down}
		if o.Awake || o.Day-s.Day <= 2 {
			m.Name = def.Name
		}
		v.Calendar = append(v.Calendar, m)
		if o.Awake && !o.Down {
			v.Omens = append(v.Omens, Words{def.Name, def.Text})
		}
	}
	v.Calendar = append(v.Calendar, Mark{Day: l.Snow + 1, Kind: "neve", Name: "Primeira Neve"}, Mark{Day: l.Close, Kind: "fecha", Name: "O passo fecha"})
	for _, q := range s.Quests {
		d := questDefs[q.Def]
		v.Quests = append(v.Quests, QuestView{d.Name, d.Text, d.Reward, q.Done})
	}
	v.Effects = s.effects()
	v.Map = s.mapView()
	switch s.Phase {
	case PhaseRoad:
		for _, h := range s.Heroes {
			v.Reach[h.ID] = s.reachOf(h)
		}
		v.Towns = s.townViews()
	case PhaseMeet:
		v.Meeting = s.meetView()
	case PhaseFight:
		v.Fight = s.fightView()
	case PhaseBell:
		v.Ringer = s.ringer().ID
	case PhaseOver:
		v.Ending = s.ending()
	}
	return v
}

func (s *State) pickerNow() string {
	if s.Phase != PhasePick {
		return ""
	}
	return s.picker()
}

func (s *State) effects() []Words {
	out := []Words{}
	for _, e := range []struct{ flag, name, text string }{
		{flagBaker, "Mão de padeiro", "Toda cura vale 20% mais."},
		{flagCord, "Trocar o cordão", "A primeira habilidade de arma de cada herói em todo combate tem +10%."},
		{flagMist, "Ler a bruma", "Todos veem 1 hexágono mais longe, e charco custa 1 passo."},
		{flagBeam, "Lugar na viga", "Ninguém perde Brasa na noite gelada."},
		{flagVigil, "Vigília", "O frio desta noite não pega ninguém."},
		{flagFerry, "A história de Seu Remígio", "O Barqueiro começa a luta com 20 a menos de vida."},
		{flagWind, "A nota do vento", "A primeira ação da Invernia é cancelada."},
		{flagBronze, "Veio de Bronze", "A próxima melhoria na forja sai de graça."},
	} {
		if s.Flags[e.flag] > 0 {
			out = append(out, Words{e.name, e.text})
		}
	}
	if s.Flags[flagOre] > 0 && s.Flags[flagTicao] == 0 {
		out = append(out, Words{"Minério de Raiz", "Mestre Ferrão, na Carvoaria, espera por ele."})
	}
	return out
}

func (s *State) heroView(h *Hero, user string) HeroView {
	arm, res := h.armor()
	v := HeroView{
		ID: h.ID, Owner: h.Owner, Level: h.Level, XP: h.XP, XPFrom: xpFor[h.Level], XPTo: xpFor[min(h.Level+1, MaxLevel)],
		HP: h.HP, Max: h.maxHP(), Brasa: h.Brasa, MaxBrasa: h.maxBrasa(), Sparks: h.Sparks, Armor: arm, Resist: res,
		Weapon: h.Weapon, Outfit: h.Outfit, Trinkets: h.Trinkets, X: h.At.X, Y: h.At.Y, Steps: h.Steps, MaxSteps: s.steps(h),
		Done: h.Done, Marched: h.Marched, Rested: h.Rested, March: h.chance(s, Vig), Status: h.Status,
	}
	if v.Status == nil {
		v.Status = []Status{}
	}
	for a := range v.Attr {
		v.Attr[a] = h.attr(s, Attr(a))
	}
	if s.Phase == PhaseRoad {
		v.Night = s.night(h)
	}
	if h.Busy != nil {
		v.Busy = s.busyView(h, user)
	}
	if h.Roll != nil {
		v.Roll = s.rollView(h, h.Roll)
	}
	return v
}

// night says what a hero gets by ending the day where they are, with everyone where they
// are now. dusk does it.
func (s *State) night(h *Hero) string {
	if h.Rested == "inn" {
		return "cama na estalagem"
	}
	poison := ""
	for _, st := range h.Status {
		if st.ID == StPoison {
			poison = ", menos " + itoa(st.N) + " do veneno"
		}
	}
	// What it really gives: nobody goes past full.
	life := func(pct int) string {
		if h.HP >= h.maxHP() {
			return "vida cheia"
		}
		return itoa(min(s.mended(h, h.maxHP()*pct/100), h.maxHP()-h.HP)) + " de vida"
	}
	room := h.maxBrasa() - h.Brasa
	shelter, fire := s.shelter(h)
	if fire {
		if room <= 0 {
			return "junto ao fogo: " + life(30) + " e Brasas cheias" + poison
		}
		return "junto ao fogo: " + life(30) + " e todas as Brasas" + poison
	}
	pct, brasa := 15, 0
	if sea := s.season(s.Day); sea == SeasonFrost || sea == SeasonSnow {
		pct = 10
	}
	if slices.ContainsFunc(s.Heroes, func(o *Hero) bool { return o != h && o.Rested != "inn" && dist(o.At, h.At) <= 1 }) {
		brasa++
	}
	if h.wears("pederneira") {
		brasa++
	}
	out := life(pct)
	if brasa > 0 && room <= 0 {
		out += " e Brasas cheias"
	}
	switch min(brasa, room) {
	case 1:
		out += " e 1 Brasa"
	case 2:
		out += " e 2 Brasas"
	}
	out += poison
	if s.snowing() && !shelter && !s.warm(h) {
		out += ", mas o frio leva 1 Brasa (ou 4 de vida)"
	}
	return out
}

func (s *State) rollView(h *Hero, r *Roll) *RollView {
	v := &RollView{Kind: r.Kind, Label: r.Label, Attr: r.Attr, Chance: r.Chance, Need: r.Need, Slots: r.Slots, Target: r.Target, Ally: r.Ally}
	for k := 0; k <= len(r.Slots); k++ {
		if k == 0 && s.clover(h) {
			v.ByHits = append(v.ByHits, s.outcomeOf(h, r, 1)+" (Trevo Prensado)")
			continue
		}
		v.ByHits = append(v.ByHits, s.outcomeOf(h, r, k))
	}
	if done, but := s.enough(h, r); done != "" {
		v.Enough = strings.TrimSpace(done + " " + but)
	}
	return v
}

// outcomeOf says in words what a waiting roll is worth with k successes.
func (s *State) outcomeOf(h *Hero, r *Roll, k int) string {
	switch r.Kind {
	case RollMarch:
		switch k {
		case 0:
			return "perde 3 de vida"
		case 1:
			return "+1 passo"
		}
		return "+" + itoa(k) + " passos"
	case RollAbility:
		if s.Fight == nil {
			return ""
		}
		ab := h.rolled(r)
		if ab.helps() {
			return "cura " + itoa(s.mended(s.hero(r.Ally), s.mend(ab, k)))
		}
		text := ""
		if ab.Power > 0 {
			var list []string
			for _, e := range s.foesUp() {
				if ab.All && reachable(item(h.Weapon), e) || e.ID == r.Target {
					list = append(list, itoa(s.blow(h, ab, e, k, r.Burned > 0 || k > r.hits(), r.Pierce)))
				}
			}
			text = strings.Join(slices.Compact(list), " / ") + " de dano"
		}
		if k == len(r.Slots) && ab.Perfect != nil {
			if text != "" {
				text += " · "
			}
			text += stunText(effectText(ab.Perfect), s.foe(r.Target))
		}
		if text == "" {
			return "nada acontece"
		}
		return text
	}
	if r.Need == 0 {
		if k == 1 {
			return "1 sucesso"
		}
		return itoa(k) + " sucessos"
	}
	if k >= r.Need {
		if r.Kind == RollChoice && k == len(r.Slots) {
			if p := s.Map.place(r.Place); p != nil && p.Kind == KindEvent {
				if c := eventDefs[p.Def].choice(r.Option); c != nil && c.Best != "" {
					return "Perfeito: " + c.Best
				}
			}
		}
		return "dá certo"
	}
	return "não dá certo"
}

func (s *State) busyView(h *Hero, user string) *BusyView {
	b := h.Busy
	p := s.Map.place(b.Place)
	if p == nil {
		return nil
	}
	v := &BusyView{Kind: b.Kind, Def: p.Def, Over: b.Over || p.Gone, Result: b.Text, Choices: []ChoiceView{}, Lines: []string{}}
	if p.Gone && !b.Over {
		v.Result = "Outro herói já passou por aqui."
	}
	choice := func(c ChoiceView, a Attr, chance int) ChoiceView {
		c.Attr, c.Chance = attrNames[a], chance
		if c.Need > 0 {
			c.Odds = percent(atLeast(c.Need, c.Slots, chance))
		}
		return c
	}
	// tries is a test by each of the viewer's heroes who could take it from here.
	tries := func(within, slots, need int, chance func(*Hero) int) []Try {
		var out []Try
		for _, o := range s.Heroes {
			if o.Owner != user || o.Done || o.Roll != nil || dist(o.At, p.At) > within {
				continue
			}
			t := Try{Hero: o.ID, Chance: chance(o)}
			if need > 0 {
				t.Pass = percent(atLeast(need, slots, t.Chance))
			}
			out = append(out, t)
		}
		return out
	}
	switch b.Kind {
	case KindChest:
		v.Name = "Baú"
	case KindMark:
		def := markDefs[p.Def]
		v.Name, v.Lines = def.Name, def.Memory
		if v.Over {
			break
		}
		for i, bl := range []Blessing{def.A, def.B} {
			id := []string{"a", "b"}[i]
			if !bl.One {
				c := ChoiceView{ID: id, Label: bl.Name, Text: bl.Text}
				if bl.Vela && s.Candles >= MaxCandles {
					c.Why = "Vocês já levam " + itoa(MaxCandles) + " Velas."
				}
				v.Choices = append(v.Choices, c)
				continue
			}
			for _, o := range s.Heroes {
				v.Choices = append(v.Choices, ChoiceView{ID: id + ":" + o.ID, Option: id, Ally: o.ID, Label: bl.Name + ": " + o.name(), Text: o.name() + " ganha +1 de Brasa máxima."})
			}
		}
	case KindSite:
		def := siteDefs[p.Def]
		v.Name, v.Lines, v.Rooms, v.Room = def.Name, []string{def.Text}, len(def.Rooms), min(p.Room, len(def.Rooms)-1)
		if v.Over {
			if b.Text != "" {
				v.Lines = []string{} // what was in the chest is all there is to say
			}
			break
		}
		room := def.Rooms[v.Room]
		v.Lines = []string{room.Name, room.Text}
		if v.Room == 0 {
			v.Lines = []string{def.Text, room.Name, room.Text}
		}
		switch {
		case len(room.Foes) > 0:
			var names []string
			for _, id := range room.Foes {
				names = append(names, foes[id].Name)
			}
			v.Choices = append(v.Choices, ChoiceView{ID: "luta", Label: "Lutar", Text: "Contra " + joinNames(names) + "."})
		case room.Slots > 0:
			for _, o := range s.near(p.At) {
				c := ChoiceView{ID: "teste:" + o.ID, Option: "teste", Ally: o.ID, Label: o.name() + " tenta", Slots: room.Slots, Need: room.Need}
				if room.Hurt > 0 {
					c.Text = "Se falhar, todos perdem " + itoa(room.Hurt) + " de vida."
				} else {
					c.Text = "Se falhar, todos entram Atrapalhados na próxima sala."
				}
				if o.Done || o.Roll != nil {
					c.Why = o.name() + " não pode agora."
				}
				c.Tries = tries(2, room.Slots, room.Need, func(o *Hero) int { return o.chance(s, room.Attr) })
				v.Choices = append(v.Choices, choice(c, room.Attr, o.chance(s, room.Attr)))
			}
		default:
			v.Choices = append(v.Choices, ChoiceView{ID: "abrir", Label: "Abrir o baú"})
		}
	case KindEvent:
		def := eventDefs[p.Def]
		v.Name, v.Lines = def.Name, []string{def.Text}
		if v.Over {
			break
		}
		for i := range def.Choices {
			c := &def.Choices[i]
			if c.Only != "" && c.Only != h.ID {
				continue
			}
			cv := ChoiceView{ID: c.ID, Label: c.Label, Text: c.Text, Slots: c.Slots, Need: c.Need, Gold: c.Gold, Only: c.Only}
			switch {
			case c.told(s):
				cv.Why = "Vocês já ouviram."
			case c.Gold > s.Purse:
				cv.Why = "Falta ouro na bolsa."
			case c.Item != "" && len(spendable(s, c.Item)) == 0:
				cv.Why = "Não há nada no alforje para isso."
			case c.Steps > h.Steps:
				cv.Why = "Faltam passos hoje."
			}
			if c.Slots > 0 {
				a, chance := s.test(h, c)
				cv = choice(cv, a, chance)
				if c.Only == "" {
					cv.Tries = tries(0, c.Slots, c.Need, func(o *Hero) int { _, n := s.test(o, c); return n })
				}
			}
			if c.Item == "consumivel" || c.Item == "cura" {
				// One for each thing that could go: nobody gives away what they wanted to keep.
				if list := spendable(s, c.Item); len(list) > 0 {
					for _, id := range list {
						one := cv
						one.ID, one.Option, one.Item, one.Label = c.ID+":"+id, c.ID, id, c.Label+": "+itemName(id)
						v.Choices = append(v.Choices, one)
					}
					continue
				}
			}
			v.Choices = append(v.Choices, cv)
		}
	}
	if o := s.testing(p); o != nil {
		for i := range v.Choices {
			v.Choices[i].Why = o.name() + " já está tentando."
		}
	}
	return v
}

func (s *State) foeCards(p *Place) []FoeCard {
	out := []FoeCard{}
	list := p.Foes
	if id := s.extra(p); id != "" {
		list = append(slices.Clone(list), id)
	}
	for i, id := range list {
		level, hp, _ := s.strength(id, p.Home)
		c := FoeCard{Def: id, Name: foes[id].Name, Level: level, HP: hp, Max: hp, Flies: foes[id].Trait == TraitFlies}
		if i < len(p.HP) {
			c.HP = p.HP[i]
			if c.HP <= 0 {
				continue
			}
		}
		out = append(out, c)
	}
	return out
}

func (s *State) mapView() *MapView {
	v := &MapView{Cols: Cols, Rows: Rows, Tiles: []TileView{}, Places: []PlaceView{}}
	for i, seen := range s.Map.Seen {
		if !seen {
			continue
		}
		x := hexAt(i)
		near := slices.ContainsFunc(s.Heroes, func(h *Hero) bool { return dist(h.At, x) <= s.sight(h) })
		v.Tiles = append(v.Tiles, TileView{X: x.X, Y: x.Y, T: s.Map.Tiles[i], Near: near, Cost: max(s.ground(x), 0)})
	}
	for i := range s.Map.Places {
		p := &s.Map.Places[i]
		if !s.Map.Seen[p.At.index()] {
			continue
		}
		pv := PlaceView{ID: p.ID, Kind: p.Kind, X: p.At.X, Y: p.At.Y, Done: p.Gone}
		switch p.Kind {
		case KindTown:
			pv.Def, pv.Name, pv.Text = p.Def, townDefs[p.Def].Name, "Vila"
		case KindFire:
			pv.Name, pv.Text = "Fogueira", "Encerrar o dia aqui devolve todas as Brasas e 30% da vida."
		case KindMark:
			pv.Def, pv.Name, pv.Text = p.Def, markDefs[p.Def].Name, "Marco da Comitiva"
		case KindSite:
			pv.Def, pv.Name, pv.Text = p.Def, siteDefs[p.Def].Name, "Sítio: salas em sequência, com um baú no fim."
		case KindEvent:
			if p.Gone {
				continue
			}
			pv.Name, pv.Text = "Algo na estrada", "Alguém ou alguma coisa espera ali."
			if p.Def == "ultima_fogueira" {
				pv.Name, pv.Text = eventDefs[p.Def].Name, "Um abrigo de pedra perto da Torre."
			}
		case KindChest:
			if p.Gone {
				continue
			}
			pv.Name, pv.Text = "Baú", "Ouro e uma peça de equipamento."
		case KindGate, KindTower:
			pv.Def, pv.Name = p.Def, placeNames[p.Def]
			if !p.Gone {
				pv.Foes = s.foeCards(p)
			}
		case KindGroup:
			if p.Gone {
				continue
			}
			pv.Name, pv.Foes, pv.Quest = "Inimigos", s.foeCards(p), p.For != ""
		case KindOmen:
			if p.Gone {
				continue
			}
			pv.Def, pv.Name, pv.Foes = p.Def, foes[p.Foes[0]].Name, s.foeCards(p)
			pv.Text = "Presságio: " + omenDef(p.Def).Name
		}
		v.Places = append(v.Places, pv)
	}
	for _, f := range s.Map.Fires {
		v.Places = append(v.Places, PlaceView{ID: -1 - f.index(), Kind: "lenha", X: f.X, Y: f.Y, Name: "Fogo aceso", Text: "Só por esta noite."})
	}
	return v
}

// reachOf is where a hero can still get to today.
func (s *State) reachOf(h *Hero) []Step {
	out := []Step{}
	if h.Done || h.Steps <= 0 || h.Roll != nil {
		return out
	}
	total, prev := s.ways(h)
	for i, n := range total {
		if n <= 0 || n > h.Steps {
			continue
		}
		x := hexAt(i)
		st := Step{X: x.X, Y: x.Y, Cost: n}
		for _, w := range route(x, prev) {
			st.Way = append(st.Way, w.X, w.Y)
		}
		out = append(out, st)
	}
	return out
}

func (s *State) townViews() []TownView {
	out := []TownView{}
	for i := range s.Map.Places {
		p := &s.Map.Places[i]
		if p.Kind != KindTown {
			continue
		}
		def := townDefs[p.Def]
		v := TownView{Place: p.ID, Def: p.Def, Name: def.Name, Folk: def.Folk, Line: def.Line, Heroes: []string{}, Offers: []OfferView{}, Sell: map[string]int{}}
		for _, h := range s.Heroes {
			if h.At == p.At {
				v.Heroes = append(v.Heroes, h.ID)
			}
		}
		if len(v.Heroes) == 0 {
			continue
		}
		v.Inn, v.Soup, v.Quim = s.price(p, innPrice), s.price(p, soupPrice), s.quimIn(p)
		v.Half, v.Broth = s.omen("fome_de_inverno"), s.mended(nil, soupLife)
		if def.Chapel {
			v.Bless = s.price(p, blessPrice)
			if !p.Candle {
				v.Candle = s.price(p, s.candlePrice())
			}
		}
		if def.Forge > 0 {
			v.Forge, v.Free = s.price(p, def.Forge), s.Flags[flagBronze] > 0
		}
		for _, id := range []string{"pao_de_viagem", "cha_de_casca"} {
			v.Offers = append(v.Offers, OfferView{Item: id, Price: s.price(p, item(id).Price)})
		}
		for _, o := range p.Offers {
			if !o.Extra || v.Quim {
				v.Offers = append(v.Offers, OfferView{Item: o.Item, Price: s.price(p, item(o.Item).Price), Sold: o.Sold})
			}
		}
		for _, id := range s.Bag {
			if n := s.worth(p, id); n > 0 {
				v.Sell[id] = n
			}
		}
		if p.Quest != "" {
			q := questDefs[p.Quest]
			v.Quest = &QuestView{Name: q.Name, Text: q.Text, Reward: q.Reward}
		}
		v.Relic = s.relicHere(p)
		out = append(out, v)
	}
	return out
}

func (s *State) meetView() *MeetView {
	m := s.Meeting
	p, h := s.Map.place(m.Place), s.hero(m.Hero)
	v := &MeetView{Hero: m.Hero, Foes: s.foeCards(p), Stuck: m.Stuck, Chance: s.ambushChance(h), Region: p.At.region(), With: []string{}}
	v.Ambush = percent(atLeast(2, 3, v.Chance))
	for _, o := range s.Heroes {
		if o.joins(h.At) {
			v.With = append(v.With, o.ID)
		}
	}
	switch p.Kind {
	case KindGate, KindTower:
		v.Name = placeNames[p.Def]
	case KindOmen:
		v.Name = omenDef(p.Def).Name
	default:
		v.Name = "Inimigos na estrada"
	}
	if p.Def == gateIDs[2] {
		v.Toll = ferryToll
	}
	return v
}

// by is the fight as it will stand when a creature's turn comes: whoever plays before it has
// dropped their guard, stopped covering, and lost what lasted until the end of their turn.
func (s *State) by(e *Foe) *State {
	f := *s.Fight
	i := slices.IndexFunc(f.Order, func(t Turn) bool { return t.Hero == "" && t.Foe == e.ID })
	if i <= f.At {
		return s
	}
	then := *s
	then.Fight, then.Heroes, f.Guard = &f, slices.Clone(s.Heroes), maps.Clone(f.Guard)
	for j := max(f.At, 0); j < i; j++ {
		for n, h := range then.Heroes {
			if h.ID != f.Order[j].Hero || h.HP <= 0 {
				continue
			}
			o := *h
			o.Status = age(o.Status)
			then.Heroes[n] = &o
			if j > f.At {
				delete(f.Guard, h.ID)
				if f.Cover.By == h.ID {
					f.Cover = Cover{}
				}
			}
		}
	}
	return &then
}

func (s *State) intent(e *Foe) *Intent {
	s = s.by(e)
	if e.Move < 0 {
		return &Intent{Name: "Parado", Kind: "espera", Text: "não faz nada"}
	}
	if e.def().Trait == TraitCoward && e.HP <= 5 {
		return &Intent{Name: "Fugir", Kind: "espera", Text: "tenta escapar"}
	}
	m := &e.def().Moves[e.Move]
	in := &Intent{Name: m.Name, Kind: "estado", Text: cmp.Or(m.Brief, m.Text)}
	blowTo := func(h *Hero) int {
		if m.Special == "nevasca_cai" {
			return s.bite(e, h, &Move{Power: stormPower, Magic: true}, 1)
		}
		return s.bite(e, h, m, m.Slots)
	}
	switch {
	case m.Special == "nevasca_cai" && e.Hurt >= 30:
		in.Text = "desfeita: ela levou dano demais"
	case m.All && m.Power > 0 || m.Special == "nevasca_cai":
		in.Kind = "todos"
		for _, h := range s.standing() {
			in.Max = max(in.Max, blowTo(h))
		}
	case m.Power > 0:
		in.Kind = "golpe"
	}
	if h := s.victim(e); h != nil && !m.All {
		in.Target = h.ID
		if m.Power > 0 {
			in.Max = blowTo(h)
		}
	}
	if in.Kind == "golpe" && in.Target == "" {
		in.Text = "muda de alvo"
	}
	if m.Effect != nil {
		t := statusNames[m.Effect.Status]
		if m.All {
			t = "todos: " + t
		}
		if in.Text != "" {
			t += ", " + in.Text
		}
		in.Text = t
	}
	return in
}

// moveText puts a move in words; bonus is what this creature adds to every hit.
func moveText(m *Move, bonus int) string {
	var out []string
	if m.Power > 0 {
		t := itoa(m.Power+bonus) + " de dano"
		if m.Magic {
			t += " mágico"
		}
		if m.All {
			t += " em todos"
		}
		out = append(out, t)
	}
	if m.Pierce >= pierceAll {
		out = append(out, "ignora Armadura")
	}
	if m.Slots > 0 {
		out = append(out, itoa(m.Slots)+" slots")
	}
	if m.Effect != nil {
		t := statusNames[m.Effect.Status]
		if m.Need > 0 {
			t += " com " + itoa(m.Need) + " ou mais"
		}
		out = append(out, t)
	}
	if m.Text != "" {
		out = append(out, m.Text)
	}
	if m.Perfect != nil {
		out = append(out, "Perfeito: "+effectText(m.Perfect))
	}
	return strings.Join(out, " · ")
}

func (s *State) fightView() *FightView {
	f := s.Fight
	v := &FightView{Region: f.Region, Round: f.Round, Order: f.Order, At: f.At, Heroes: f.Heroes, Left: f.Left, Guard: []string{}, Cover: f.Cover, Hush: f.Hush, Tired: s.tired(), Foes: []FoeView{}}
	for _, h := range s.Heroes {
		if f.Guard[h.ID] {
			v.Guard = append(v.Guard, h.ID)
		}
	}
	for _, e := range f.Foes {
		def := e.def()
		v.Tower = v.Tower || e.Def == "invernia"
		if e.Def == "invernia" && !e.up() {
			continue // only the Coração is left on stage
		}
		d := guarded(e.Status)
		fv := FoeView{ID: e.ID, Def: e.Def, Name: def.Name, Level: e.Level, HP: e.HP, Max: e.Max, Armor: def.Armor + d, Resist: def.Resist + d,
			Speed: def.Speed, Aim: s.aim(e), Trait: def.TraitTxt, Status: e.Status, Fled: e.Fled, Aloft: e.Aloft, Flies: def.Trait == TraitFlies, NoStun: !e.stuns(), Moves: []Words{}}
		if fv.Status == nil {
			fv.Status = []Status{}
		}
		if e.up() && s.pendingTurn(e) {
			fv.Intent = s.intent(e)
		}
		for i := range def.Moves {
			fv.Moves = append(fv.Moves, Words{def.Moves[i].Name, moveText(&def.Moves[i], e.Bonus)})
		}
		v.Foes = append(v.Foes, fv)
	}
	if h := s.acting(); h != nil {
		v.Acting = h.ID
		if h.Roll == nil {
			v.Acts = s.acts(h)
		}
	}
	return v
}

// pendingTurn says the creature still acts this round.
func (s *State) pendingTurn(e *Foe) bool {
	f := s.Fight
	for i := f.At; i < len(f.Order); i++ {
		if f.Order[i].Foe == e.ID {
			return true
		}
	}
	return false
}

// stunText is what an ability does, as it goes against a creature that can't be stunned.
func stunText(text string, e *Foe) string {
	if e == nil || e.stuns() {
		return text
	}
	why := "já ficou Atordoado nesta luta"
	if e.def().Elite {
		why = "chefes não atordoam"
	}
	return strings.Replace(text, statusNames[StStunned], statusNames[StRattled]+" ("+why+")", 1)
}

// aims is an ability against each creature still up.
func (s *State) aims(h *Hero, ab *Ability, passage bool) []AimView {
	out := []AimView{}
	for _, e := range s.foesUp() {
		one := e
		if ab.All {
			one = nil
		}
		a := AimView{Foe: e.ID, Chance: s.odds(h, ab, one, passage), Why: s.why(h, ab, one, passage), Out: !reachable(item(h.Weapon), e)}
		for k := 0; k <= ab.Slots; k++ {
			a.Damage = append(a.Damage, s.blow(h, ab, e, k, false, passage))
		}
		if t := ab.text(); stunText(t, e) != t {
			a.Text = stunText(t, e)
		}
		out = append(out, a)
	}
	return out
}

func (s *State) acts(h *Hero) *Acts {
	f, w := s.Fight, item(h.Weapon)
	out := &Acts{Flee: percent(atLeast(1, 2, h.chance(s, Pre))), Hourglass: h.wears("ampulheta_rachada") && !f.Used["ampulheta:"+h.ID],
		Ready: h.ID == Anselmo && f.Ready, Spark: f.Aimed[h.ID]}
	for i := range w.Abilities {
		ab := &w.Abilities[i]
		v := AbilityView{ID: []string{"basica", "especial"}[i], Name: ab.Name, Magic: ab.Magic, Slots: ab.Slots, Text: ab.text(), Chance: s.odds(h, ab, nil, false), Why: s.why(h, ab, nil, false)}
		if ab.helps() {
			v.Side = "aliado"
			if ab.All {
				v.Side = "aliados"
			}
			v.Heal = map[string][]int{}
			for _, o := range s.standing() {
				for k := 0; k <= ab.Slots; k++ {
					v.Heal[o.ID] = append(v.Heal[o.ID], s.mended(o, s.mend(ab, k)))
				}
			}
		} else {
			v.Side = "inimigo"
			if ab.All {
				v.Side = "inimigos"
			}
			v.Aims = s.aims(h, ab, false)
			if up := s.foesUp(); !slices.ContainsFunc(up, (*Foe).stuns) && len(up) > 0 {
				v.Text = stunText(v.Text, up[0])
			}
		}
		out.Abilities = append(out.Abilities, v)
	}
	sk := h.def().Skill
	out.Class = ClassView{Name: sk.Name, Text: sk.Text, Side: sk.Side}
	if ab := &w.Abilities[0]; (h.ID == Isolda || h.ID == Coruja) && !ab.helps() {
		out.Class.Aims = s.aims(h, ab, h.ID == Isolda)
		if h.ID == Coruja { // a slot that fails is rolled once more
			for i := range out.Class.Aims {
				a := &out.Class.Aims[i]
				a.Chance = twice(a.Chance)
			}
		}
	}
	switch {
	case f.Used["classe:"+h.ID]:
		out.Class.Why = "Já usada neste combate."
	case hasStatus(h.Status, StMuted):
		out.Class.Why = "Calado."
	}
	return out
}

func (s *State) ending() *Ending {
	e := &Ending{Won: s.Won, Summary: s.summary(), Score: s.Score, Day: s.Day, Marks: len(s.Marks), Omens: s.Stats.Omens, Candles: s.Candles,
		Fights: s.Stats.Fights, Perfect: s.Stats.Perfects, Lines: []Words{}, Last: "O Sino não tocou, e o inverno vai ser comprido. O badalo voltou para a gaveta da Vó Alda, que já não tranca a gaveta."}
	for _, h := range s.Heroes {
		line := h.def().Lost
		if s.Won {
			line = h.def().Ending
		}
		e.Lines = append(e.Lines, Words{h.ID, line})
	}
	if s.Won {
		e.Last = "Daqui a sessenta anos, alguém sobe de novo. O banco do mirante vai estar lá."
	}
	return e
}
