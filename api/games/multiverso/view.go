package multiverso

import (
	"slices"
	"time"
)

// CardInfo is a card as phones need it to draw it.
type CardInfo struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Collection string   `json:"collection"`
	Kind       string   `json:"kind"`
	Cost       int      `json:"cost"`
	Atk        int      `json:"atk"`
	Hp         int      `json:"hp"`
	Keywords   []string `json:"keywords"`
	Text       string   `json:"text"`
	Flavor     string   `json:"flavor,omitempty"`
	CantAttack bool     `json:"cant_attack,omitempty"`
	Legendary  bool     `json:"legendary,omitempty"`
	// Aim is "any", "small" (3 PV or less) or "common" (not a legendary, cost under 6) when the
	// card is aimed at an enemy creature, and "player" when it is aimed at an opponent.
	Aim string `json:"aim,omitempty"`
	// AimOwn is "any" when the action is aimed at one of your own creatures.
	AimOwn string `json:"aim_own,omitempty"`
	// Seals are the short labels drawn under a card on the table: keywords and when the effect
	// happens ("shield", "on entering", "end of turn"...).
	Seals []string `json:"seals"`
	// Copies is how many copies of the card a deck may have.
	Copies  int    `json:"copies"`
	Trigger string `json:"trigger,omitempty"`
	// Number and Total are the place of the card in its collection ("001/017").
	Number int `json:"number"`
	Total  int `json:"total"`
}

func aimKind(d *CardDef) string {
	switch {
	case d.AimPlayer:
		return "player"
	case d.Aim == nil:
		return ""
	case d.Aim(&Creature{Card: "meowpatine", Hp: 99}):
		return "any"
	case d.Aim(&Creature{Card: "recruta_novelo", Hp: 99}):
		return "common"
	}
	return "small"
}

// sealsOf lists the labels of a card: what it is, its keywords and when its effect happens.
func sealsOf(d *CardDef, quick bool) []string {
	out := []string{}
	add := func(id string) {
		if !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	if d.Legendary {
		add("lendaria")
	}
	for _, k := range d.Keywords {
		switch {
		case k == KwProtector:
			add("escudo")
		case k == KwAgile && !quick:
			add("rapido")
		case k == KwImpact && !quick:
			add("impacto")
		case k == KwDraw:
			add("dado")
		}
	}
	if d.PlusOne || d.SwapsRolls || d.BoostsRolls || d.AttackRoll || d.Rerolls {
		add("dado")
	}
	switch d.Kind {
	case KindAction:
		add("acao")
	case KindReaction:
		add("reacao")
	default:
		if d.OnPlay != nil {
			add("entrada")
		}
		if d.OnEnd != nil {
			add("fim")
		}
		if d.OnTurnStart != nil {
			add("inicio")
		}
		if d.OnDeath != nil {
			add("suspiro")
		}
		if d.AuraAtk > 0 || d.Wary || d.GrowsOnSurvive || d.NoCounter || d.Bounty || d.PlusOne || d.SwapsRolls || d.Thorns > 0 || d.IgnoresShield || d.DrawsOnFace || d.Rerolls || d.OnAnyRoll != nil {
			add("passiva")
		}
	}
	return out
}

func ownKind(d *CardDef) string {
	if d.AimMine != nil {
		return "any"
	}
	return ""
}

func info(id string) CardInfo { return infoQ(id, false) }

// infoQ is info for the quick game, which has its own text on some cards.
func infoQ(id string, quick bool) CardInfo {
	d := Cards[id]
	kw := d.Keywords
	if kw == nil {
		kw = []string{}
	}
	n, total := 0, 0
	for _, id := range order {
		if Cards[id].Collection == d.Collection {
			total++
			if id == d.ID {
				n = total
			}
		}
	}
	return CardInfo{Number: n, Total: total, ID: d.ID, Name: d.Name, Collection: d.Collection, Kind: d.Kind, Cost: d.Cost, Atk: d.Atk, Hp: d.Hp,
		Keywords: kw, Text: textOf(d, quick), Flavor: d.Flavor, CantAttack: d.CantAttack, Legendary: d.Legendary, Aim: aimKind(d), AimOwn: ownKind(d), Seals: sealsOf(d, quick), Copies: copiesOf(d), Trigger: d.Trigger}
}

// CreatureView is a creature on the table; everybody sees every creature.
type CreatureView struct {
	UID       int    `json:"uid"`
	Card      string `json:"card"`
	Atk       int    `json:"atk"` // with what it has until the end of the turn
	Hp        int    `json:"hp"`
	Sick      bool   `json:"sick"`
	Attacked  bool   `json:"attacked"`
	CanAttack bool   `json:"can_attack"`
	Held      bool   `json:"held,omitempty"`    // lassoed: can not attack next turn
	Hidden    bool   `json:"hidden,omitempty"`  // plays dead
	Wanted    bool   `json:"wanted,omitempty"`  // has a price on its head
	Ability   bool   `json:"ability,omitempty"` // has an ability the owner can turn off
	Off       bool   `json:"off,omitempty"`
	Used      bool   `json:"used,omitempty"`     // its once-a-turn ability already worked this turn
	Silenced  bool   `json:"silenced,omitempty"` // lost its shield and its effects
	Shield    bool   `json:"shield,omitempty"`   // has to be attacked first
	Pierces   bool   `json:"pierces,omitempty"`  // attacks whatever it wants, shields or not
	Burn      int    `json:"burn,omitempty"`
}

// PlayerView is a player as one viewer sees them. Hands and face-down reactions are
// only ever seen by their owner; everybody else gets how many there are.
type PlayerView struct {
	Index      int            `json:"index"`
	ID         string         `json:"id"`
	Collection string         `json:"collection"`
	Hp         int            `json:"hp"`
	Energy     int            `json:"energy"`
	MaxEnergy  int            `json:"max_energy"`
	Hand       int            `json:"hand"`
	Deck       int            `json:"deck"`
	Discard    int            `json:"discard"`
	Alive      bool           `json:"alive"`
	Crown      bool           `json:"crown"`
	Field      []CreatureView `json:"field"`
	Traps      int            `json:"traps"`
	BetUsed    bool           `json:"bet_used"`
	Mat        string         `json:"mat"`
	Plays      int            `json:"plays"`
	Picks      int            `json:"picks"`
	Drafting   bool           `json:"drafting,omitempty"`
	Team       int            `json:"team"`
	// Graveyard is the discard pile, which everybody can see.
	Graveyard []string `json:"graveyard"`
	// Place is the final place, once the match is over.
	Place int `json:"place,omitempty"`
}

// MatchView is what one player may see of a match.
type MatchView struct {
	Phase       string              `json:"phase"`
	Turn        int                 `json:"turn"`
	Round       int                 `json:"round"`
	Me          int                 `json:"me"`
	Arena       bool                `json:"arena"`
	Teams       bool                `json:"teams,omitempty"`
	Quick       bool                `json:"quick,omitempty"`
	Offer       []string            `json:"offer,omitempty"`
	Picked      []string            `json:"picked,omitempty"`
	DraftPicks  int                 `json:"draft_picks,omitempty"`
	TurnSeconds int                 `json:"turn_seconds"`
	Winners     []string            `json:"winners,omitempty"`
	Mats        []Mat               `json:"mats,omitempty"`
	Slots       int                 `json:"slots"`
	Support     int                 `json:"support"`
	StartHp     int                 `json:"start_hp"`
	RemainingMS int64               `json:"remaining_ms"`
	Players     []PlayerView        `json:"players"`
	Hand        []string            `json:"hand"`
	MyTraps     []string            `json:"my_traps"`
	Cards       map[string]CardInfo `json:"cards"`
	Events      []Event             `json:"events"`
	Winner      string              `json:"winner,omitempty"`
	Collections []Collection        `json:"collections,omitempty"`
}

// matOf is the playmat of a player, the first one when they have not chosen.
func matOf(p Player) string {
	if p.Mat == "" {
		return Mats[0].ID
	}
	return p.Mat
}

func textOf(d *CardDef, quick bool) string {
	if quick && d.QuickText != "" {
		return d.QuickText
	}
	return d.Text
}

// canAttack says whether a creature could attack right now.
func canAttack(s *State, owner int, c *Creature) bool {
	return s.Phase == PhasePlay && s.Turn == owner && !c.Sick && !c.Attacked && !c.Lassoed && !Cards[c.Card].CantAttack
}

// ViewFor builds what user may see.
func ViewFor(s *State, user string, now time.Time) *MatchView {
	me := s.index(user)
	inf := func(id string) CardInfo { return infoQ(id, s.Quick) }
	v := &MatchView{
		Phase: s.Phase, Turn: s.Turn, Round: s.Round, Me: me, Arena: s.Arena, Teams: s.Teams, Quick: s.Quick, TurnSeconds: s.turnSeconds(), Winners: s.Winners, Mats: Mats, Slots: s.Slots,
		Support: s.Support, StartHp: s.StartHp, Winner: s.Winner,
		Hand: []string{}, MyTraps: []string{}, Cards: map[string]CardInfo{}, Events: []Event{}, Players: []PlayerView{},
	}
	if s.Phase == PhasePlay {
		v.RemainingMS = max(s.EndsAt.Sub(now).Milliseconds(), 0)
	}
	if s.Phase == PhasePick {
		for _, c := range Collections {
			c.Preset = Decks[c.ID]
			if q := QuickDecks[c.ID]; s.Quick && q != nil {
				c.Preset = q
			}
			v.Collections = append(v.Collections, c)
		}
		// the deck builder needs every card of every collection
		for _, id := range order {
			if slices.ContainsFunc(Collections, func(c Collection) bool { return c.ID == Cards[id].Collection }) {
				v.Cards[id] = inf(id)
			}
		}
	}
	for i, p := range s.Players {
		pv := PlayerView{
			Index: i, ID: p.ID, Collection: p.Collection, Hp: p.Hp, Energy: p.Energy, MaxEnergy: p.MaxEnergy,
			Hand: len(p.Hand), Deck: len(p.Deck), Discard: len(p.Discard), Alive: p.Alive, Crown: s.Crown == i, Mat: matOf(p), Plays: p.Plays, Picks: len(p.Picked), Drafting: p.Drafting, Team: i % 2, Graveyard: append([]string{}, p.Discard...),
			Field: []CreatureView{}, Traps: len(p.Support), BetUsed: p.BetUsed,
		}
		for _, c := range p.Field {
			pv.Field = append(pv.Field, CreatureView{UID: c.UID, Card: c.Card, Atk: c.power(), Hp: c.Hp, Sick: c.Sick, Attacked: c.Attacked, CanAttack: canAttack(s, i, c),
				Held: c.Lassoed, Hidden: c.Hidden, Wanted: c.Wanted > 0, Ability: eff(c).BoostsRolls || eff(c).SwapsRolls || eff(c).PlusOne || eff(c).Rerolls, Off: c.Off, Used: c.Used, Silenced: c.Silenced, Shield: c.shields(), Pierces: eff(c).IgnoresShield, Burn: c.Burn})
			v.Cards[c.Card] = inf(c.Card)
		}
		if s.Phase == PhaseOver {
			pv.Place = placeOf(s, i, s.Winners)
		}
		for _, id := range p.Discard {
			v.Cards[id] = inf(id)
		}
		v.Players = append(v.Players, pv)
	}
	if me >= 0 && s.Phase == PhasePick {
		v.Offer = append(v.Offer, s.Players[me].Offer...)
		v.Picked = append(v.Picked, s.Players[me].Picked...)
		v.DraftPicks = DraftPicks
		for _, id := range append(slices.Clone(v.Offer), v.Picked...) {
			v.Cards[id] = inf(id)
		}
	}
	if me >= 0 {
		v.Hand = append(v.Hand, s.Players[me].Hand...)
		for _, id := range v.Hand {
			v.Cards[id] = inf(id)
		}
		for _, t := range s.Players[me].Support {
			v.MyTraps = append(v.MyTraps, t.Card)
			v.Cards[t.Card] = inf(t.Card)
		}
	}
	v.Events = append(v.Events, s.Events...)
	// phones draw the cards that were played or went off, even an opponent's
	for _, e := range v.Events {
		if e.Card != "" {
			v.Cards[e.Card] = inf(e.Card)
		}
	}
	return v
}
