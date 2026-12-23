// Package multiverso is a fast collectible card game for two to four people. Every
// collection is a closed universe (a medieval kingdom, a mob of cats, ...) but all of them
// share the same rules, so any deck can play against any other. A match is a few minutes:
// creatures, one-shot actions, face-down reactions, and a six-sided die as a source of risk.
//
// The server decides everything. A player only ever receives their own hand and their own
// face-down reactions; the dice are rolled here, and reactions fire by themselves.
package multiverso

import (
	"math/rand/v2"
	"slices"
	"strings"
	"time"
)

const (
	MinPlayers = 2
	MaxPlayers = 4
	// DeckSize is the number of cards in every deck, and MaxCopies how many of one card.
	DeckSize   = 30
	MaxCopies  = 2
	StartHand  = 5
	EnergyCap  = 10
	HandMax    = 10
	TurnSecond = 40
	// Impact on the duel: the points of life and the room on the table.
	DuelHp       = 20
	DuelSlots    = 4
	DuelSupport  = 2
	ArenaHp      = 25
	ArenaSlots   = 3
	ArenaSupport = 1
	// ArenaHeal is what a player gets back for knocking somebody out of an arena.
	ArenaHeal = 5
)

// The quick game.
const (
	QuickHp         = 20
	QuickSlots      = 3
	QuickSupport    = 1
	QuickHand       = 4
	QuickPlays      = 2
	QuickTurnSecond = 40
	// The quick draft: this many times, a player picks one card of three; the rest of the
	// 15-card deck is the base of the collection.
	DraftPicks = 8
	DraftOffer = 3
)

// Phases of a match.
const (
	PhasePick = "pick" // everybody chooses a deck
	PhasePlay = "play"
	PhaseOver = "over"
)

// Kinds of cards.
const (
	KindCreature = "creature"
	KindAction   = "action"
	KindReaction = "reaction"
)

// Keywords.
const (
	KwProtector = "protetor" // must be attacked before anything else
	KwAgile     = "agil"     // can attack the turn it comes in
	KwDraw      = "sorteio"  // rolls a die when it comes in or its effect happens
	KwImpact    = "impacto"  // the extra damage goes to the owner of the creature it destroys
)

// RuleError is a broken rule; its message is shown to players (Portuguese).
type RuleError struct{ Msg string }

func (e *RuleError) Error() string { return e.Msg }

func ruleErr(msg string) error { return &RuleError{Msg: msg} }

// Options are the host's lobby settings; there are none yet (the mode follows how many
// people are playing).
type Options struct {
	// Teams plays four people as two pairs, seated so the turns alternate between them.
	Teams bool `json:"teams,omitempty"`
	// Full plays the complete game (energy, protectors, the bet, the crown, built decks).
	// Without it the match is the quick game: 12 life, two cards a turn, creatures that attack
	// at once and a ready-made deck of 15 cards.
	Full bool `json:"full,omitempty"`
}

// CheckLobby validates options while people are still joining.
func (Options) CheckLobby() error { return nil }

// Creature is a creature on the table.
type Creature struct {
	UID      int    `json:"uid"`
	Card     string `json:"card"`
	Atk      int    `json:"atk"`
	Hp       int    `json:"hp"`
	Bonus    int    `json:"bonus"`              // ATQ until the end of its owner's turn
	Sick     bool   `json:"sick"`               // came in this turn and can not attack yet
	Attacked bool   `json:"attacked"`           // already attacked this turn
	TempHp   int    `json:"temp_hp"`            // life that goes away at the end of its owner's turn
	Used     bool   `json:"used"`               // its once-a-turn ability was used
	Off      bool   `json:"off"`                // its owner turned its dice ability off
	Lassoed  bool   `json:"lassoed"`            // can not attack in its owner's next turn
	Hidden   bool   `json:"hidden"`             // plays dead: can not be attacked until its owner's next turn
	Wanted   int    `json:"wanted"`             // somebody put a price on it: the player who did, plus one
	Aura     int    `json:"aura"`               // ATQ from another creature on its side (the commander)
	Loan     int    `json:"loan"`               // taken from another player until the end of the turn: who owns it, plus one
	Soup     bool   `json:"soup"`               // ate the spicy beans: rolls at the end of the turn
	Silenced bool   `json:"silenced,omitempty"` // lost its shield and every effect
	Burn     int    `json:"burn,omitempty"`     // damage it takes at the end of its owner's turn (overheat)
}

// Trap is a face-down reaction.
type Trap struct {
	UID  int    `json:"uid"`
	Card string `json:"card"`
}

// Player is everything one person has in the match.
type Player struct {
	ID         string      `json:"id"`
	Collection string      `json:"collection"`
	Hp         int         `json:"hp"`
	Energy     int         `json:"energy"`
	MaxEnergy  int         `json:"max_energy"`
	Deck       []string    `json:"deck"`
	Hand       []string    `json:"hand"`
	Discard    []string    `json:"discard"`
	Field      []*Creature `json:"field"`
	Support    []*Trap     `json:"support"`
	Alive      bool        `json:"alive"`
	// ExtraEnergy is energy for the next turn, earned by hitting the player with the crown.
	ExtraEnergy int  `json:"extra_energy"`
	BetUsed     bool `json:"bet_used"`
	SixThisTurn bool `json:"six_this_turn"`
	// Plays is how many cards can still be played this turn in the quick game.
	Plays int `json:"plays"`
	// Owed is how many extra cards the player draws at the start of their next turn.
	Owed int `json:"owed,omitempty"`
	// Drafting is true while the player is picking cards; Offer is what they can pick from
	// right now and Picked what they have taken.
	Drafting bool     `json:"drafting,omitempty"`
	Offer    []string `json:"offer,omitempty"`
	Picked   []string `json:"picked,omitempty"`
	Mat      string   `json:"mat,omitempty"` // the playmat this person chose for their side
	// Custom is the deck this person built; empty means the ready-made one.
	Custom []string `json:"custom,omitempty"`
	// Out is when the player was knocked out, for the final places: everybody knocked out by
	// the same action shares a number, and later actions get bigger ones. 0 while still in.
	Out int `json:"out,omitempty"`
	// Kills is how many opponents this player knocked out, and LegendSixes how many sixes they
	// rolled for the entrance of a legendary of theirs. Both are only for the achievements.
	Kills int `json:"kills,omitempty"`
	// Hits is how many attacks went straight at this player since their last turn began, by
	// anybody: the bots spread theirs around instead of all going for the same person.
	Hits        int `json:"hits,omitempty"`
	LegendSixes int `json:"legend_sixes,omitempty"`
}

// Event is something that happened, so phones can show it (and the dice that were rolled).
type Event struct {
	Seq    int    `json:"seq"`
	Kind   string `json:"kind"` // roll | special | damage | heal | draw | play | attack | trap | die | crown | out | turn | timeup | text
	Player int    `json:"player"`
	// Value is the die, the points, or (for "attack", and for a "play" aimed at a player) the
	// player it goes for, plus one.
	Value int    `json:"value,omitempty"`
	Text  string `json:"text"`
	// Uid and Uid2 are the creatures the event is about (the one that attacked or came in, and
	// the one it goes for), and Card the card that was played, so phones can animate them.
	Uid  int    `json:"uid,omitempty"`
	Uid2 int    `json:"uid2,omitempty"`
	Card string `json:"card,omitempty"`
	// Tense marks a die rolled when somebody is about to fall: phones make it bigger and slower.
	Tense bool `json:"tense,omitempty"`
	// Show is how long phones stay on this event before the next one, in ms (see pace.go).
	Show int `json:"show,omitempty"`
}

// State is a whole match, hidden cards included. It never leaves the server as is.
type State struct {
	Players []Player `json:"players"`
	Phase   string   `json:"phase"`
	Turn    int      `json:"turn"` // index of the player whose turn it is
	Round   int      `json:"round"`
	// Opener is who played first: a round begins with their turn, or with the next player still
	// in the match when they are out.
	Opener  int       `json:"opener"`
	Crown   int       `json:"crown"` // the player with the crown in an arena, or -1
	Slots   int       `json:"slots"`
	Support int       `json:"support"`
	StartHp int       `json:"start_hp"`
	NextUID int       `json:"next_uid"`
	EndsAt  time.Time `json:"ends_at"`
	Events  []Event   `json:"events"`
	Seq     int       `json:"seq"`
	Winner  string    `json:"winner"`
	Arena   bool      `json:"arena"`
	// Teams is a game of two pairs: players 0 and 2 against players 1 and 3.
	Teams   bool     `json:"teams,omitempty"`
	Quick   bool     `json:"quick,omitempty"`
	Winners []string `json:"winners,omitempty"`
	// Outs counts the actions that knocked somebody out (see Player.Out).
	Outs int `json:"outs,omitempty"`
}

// turnSeconds is how long a turn lasts.
func (s *State) turnSeconds() int {
	if s.Quick {
		return QuickTurnSecond
	}
	return TurnSecond
}

// allied says whether two different players are on the same team.
func (s *State) allied(a, b int) bool { return s.Teams && a != b && a%2 == b%2 }

// Action is what a player sends.
// Aim points at one creature of an opponent: who owns it and where it stands.
type Aim struct {
	Player   int `json:"player"`
	Creature int `json:"creature"`
}

type Action struct {
	Type       string   `json:"type"` // deck | play | attack | end | time_up
	Collection string   `json:"collection,omitempty"`
	Hand       int      `json:"hand,omitempty"`   // the card in the hand to play
	From       int      `json:"from,omitempty"`   // the creature that attacks
	Player     int      `json:"player,omitempty"` // who is attacked
	Target     int      `json:"target,omitempty"` // which creature of theirs, or -1 for the player
	Bet        bool     `json:"bet,omitempty"`    // bet on the die before the attack
	At         *Aim     `json:"at,omitempty"`     // the target of an action that needs one
	Mat        string   `json:"mat,omitempty"`    // the playmat to use (type "mat")
	Own        *int     `json:"own,omitempty"`    // the creature of the player an action is aimed at
	Draft      bool     `json:"draft,omitempty"`  // draft the deck (type "deck", quick game)
	Card       string   `json:"card,omitempty"`   // the card taken from the offer (type "pick")
	Cards      []string `json:"cards,omitempty"`  // a deck the player built (type "deck")
}

// Env is what an action needs from outside the state: randomness and the clock.
type Env struct {
	Rng *rand.Rand
	Now time.Time
	// Die, when set, replaces the six-sided die (the tests use it to know what is rolled).
	Die func() int
}

// game is a state being changed, with its environment.
type game struct {
	s   *State
	env Env
	// aim is the creature the person chose for the action being played, if any.
	aim *foe
	// own is the creature of the player the action being played is aimed at, if any.
	own *Creature
	// by is who is causing damage right now, plus one; zero when nobody is.
	by int
	// cause is the name of the card whose effect is being resolved, for the log.
	cause string
	// aimPlayer is the opponent the action being played is aimed at, plus one.
	aimPlayer int
	// out is the Player.Out of whoever this action knocks out; zero until it knocks somebody out.
	out int
}

// causedBy says which card is resolving; the returned function puts the old one back.
func (g *game) causedBy(name string) func() {
	old := g.cause
	g.cause = name
	return func() { g.cause = old }
}

// because is the end of a log line: "por causa de X" when a card did it.
func (g *game) because() string {
	if g.cause == "" {
		return ""
	}
	return " por causa de " + g.cause
}

// Setup gets a new match ready: everybody still has to choose a deck.
func Setup(players []string, o Options, _ time.Time) (*State, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, ruleErr("CardVerse é para 2 a 4 pessoas.")
	}
	if o.Teams && len(players) != 4 {
		return nil, ruleErr("Duplas precisam de exatamente 4 pessoas.")
	}
	if o.Teams {
		players = slices.Clone(players)
		rand.Shuffle(len(players), func(a, b int) { players[a], players[b] = players[b], players[a] })
	}
	s := &State{Phase: PhasePick, Crown: -1, StartHp: 0, Teams: o.Teams, Quick: !o.Full}
	for _, p := range players {
		s.Players = append(s.Players, Player{ID: p, Alive: true})
	}
	return s, nil
}

func (s *State) index(user string) int {
	return slices.IndexFunc(s.Players, func(p Player) bool { return p.ID == user })
}

// Apply runs one player's action.
func Apply(s *State, user string, a Action, env Env) error {
	seq := s.Seq
	if err := apply(s, user, a, env); err != nil {
		return err
	}
	// The clock of a new turn starts when phones are done showing how the last one ended.
	if slices.ContainsFunc(s.Events, func(e Event) bool { return e.Seq > seq && e.Kind == "turn" }) {
		s.EndsAt = s.EndsAt.Add(ShowTime(s.Events, seq))
	}
	return nil
}

func apply(s *State, user string, a Action, env Env) error {
	me := s.index(user)
	if me < 0 {
		return ruleErr("Você não está nesta partida.")
	}
	g := &game{s: s, env: env}
	switch a.Type {
	case "deck":
		return g.chooseDeck(me, a.Collection, a.Cards, a.Draft)
	case "pick":
		return g.pickCard(me, a.Card)
	case "ability":
		pl := &s.Players[me]
		if a.From < 0 || a.From >= len(pl.Field) {
			return ruleErr("Escolha uma criatura sua.")
		}
		c := pl.Field[a.From]
		if def := Cards[c.Card]; !def.BoostsRolls && !def.SwapsRolls && !def.PlusOne && !def.Rerolls {
			return ruleErr("Essa criatura não tem uma habilidade para ligar ou desligar.")
		}
		c.Off = !c.Off
		return nil
	case "mat":
		if !slices.ContainsFunc(Mats, func(m Mat) bool { return m.ID == a.Mat }) {
			return ruleErr("Escolha um dos tapetes.")
		}
		s.Players[me].Mat = a.Mat
		return nil
	case "play", "attack", "end":
		if s.Phase != PhasePlay {
			return ruleErr("A partida não está rolando.")
		}
		if me != s.Turn {
			return ruleErr("Não é a sua vez.")
		}
		var err error
		switch a.Type {
		case "play":
			err = g.playAt(me, a.Hand, a.At, a.Own)
		case "attack":
			err = g.attack(me, a.From, a.Player, a.Target, a.Bet)
		case "end":
			g.endTurn()
		}
		if err == nil {
			g.settle()
		}
		return err
	case "time_up":
		if s.Phase != PhasePlay {
			return ruleErr("A partida não está rolando.")
		}
		if env.Now.Before(s.EndsAt) {
			return ruleErr("Ainda tem tempo.")
		}
		g.log("timeup", s.Turn, 0, "O tempo de "+g.name(s.Turn)+" acabou.")
		g.endTurn()
		g.settle()
		return nil
	}
	return ruleErr("Ação desconhecida.")
}

// ---- Setting up ----

func (g *game) chooseDeck(me int, collection string, cards []string, draft bool) error {
	s := g.s
	if s.Phase != PhasePick {
		return ruleErr("Os decks já foram escolhidos.")
	}
	if Decks[collection] == nil {
		return ruleErr("Escolha uma das coleções.")
	}
	s.Players[me].Custom = nil
	if len(cards) > 0 {
		if err := validDeck(collection, cards); err != nil {
			return err
		}
		s.Players[me].Custom = slices.Clone(cards)
	}
	s.Players[me].Collection = collection
	pl := &s.Players[me]
	pl.Drafting, pl.Offer, pl.Picked = false, nil, nil
	if s.Quick && draft && len(QuickPool[collection]) > 0 {
		pl.Drafting = true
		g.nextOffer(me)
	}
	g.maybeStart()
	return nil
}

// maybeStart begins the match once everybody has a deck (and has finished drafting).
func (g *game) maybeStart() {
	for _, p := range g.s.Players {
		if p.Collection == "" || p.Drafting {
			return
		}
	}
	g.start()
}

// nextOffer gives a player the next three cards to pick from, or ends their draft when
// nothing is left to offer.
func (g *game) nextOffer(me int) {
	pl := &g.s.Players[me]
	var eligible []string
	for _, id := range QuickPool[pl.Collection] {
		n := 0
		for _, p := range pl.Picked {
			if p == id {
				n++
			}
		}
		if n < copiesOf(Cards[id]) {
			eligible = append(eligible, id)
		}
	}
	if len(pl.Picked) >= DraftPicks || len(eligible) == 0 {
		pl.Drafting, pl.Offer = false, nil
		return
	}
	g.env.Rng.Shuffle(len(eligible), func(a, b int) { eligible[a], eligible[b] = eligible[b], eligible[a] })
	pl.Offer = eligible[:min(DraftOffer, len(eligible))]
}

// pickCard takes one of the offered cards into the deck.
func (g *game) pickCard(me int, card string) error {
	s := g.s
	pl := &s.Players[me]
	if s.Phase != PhasePick || !pl.Drafting {
		return ruleErr("Você não está montando o deck agora.")
	}
	if !slices.Contains(pl.Offer, card) {
		return ruleErr("Escolha uma das cartas oferecidas.")
	}
	pl.Picked = append(pl.Picked, card)
	g.nextOffer(me)
	g.maybeStart()
	return nil
}

// start shuffles the decks, deals the hands and begins the first turn.
func (g *game) start() {
	s := g.s
	n := len(s.Players)
	s.Arena = n > 2 && !s.Teams && !s.Quick
	if s.Quick {
		s.StartHp, s.Slots, s.Support = QuickHp, QuickSlots, QuickSupport
	} else if s.Arena || s.Teams {
		s.StartHp, s.Slots, s.Support = ArenaHp, ArenaSlots, ArenaSupport
		if s.Teams {
			s.StartHp = DuelHp
		}
	} else {
		s.StartHp, s.Slots, s.Support = DuelHp, DuelSlots, DuelSupport
	}
	for i := range s.Players {
		p := &s.Players[i]
		p.Hp = s.StartHp
		p.Alive = true
		p.Deck = slices.Clone(Decks[p.Collection])
		if s.Quick {
			if len(p.Picked) > 0 {
				p.Deck = append(slices.Clone(QuickBase[p.Collection]), p.Picked...)
			} else if q := QuickDecks[p.Collection]; q != nil {
				p.Deck = slices.Clone(q)
			}
		} else if len(p.Custom) > 0 {
			p.Deck = slices.Clone(p.Custom)
		}
		g.env.Rng.Shuffle(len(p.Deck), func(a, b int) { p.Deck[a], p.Deck[b] = p.Deck[b], p.Deck[a] })
		// Everybody starts with 2 energy on the first turn, and whoever plays later gets 1 more
		// the first time, so the opening is never a turn of doing nothing.
		p.MaxEnergy = 1
		hand := min(StartHand, len(p.Deck))
		if s.Quick {
			hand = min(QuickHand, len(p.Deck))
		}
		p.Hand = append(p.Hand, p.Deck[:hand]...)
		p.Deck = p.Deck[hand:]
	}
	s.Phase = PhasePlay
	s.Turn = g.env.Rng.IntN(n)
	s.Opener = s.Turn
	s.Crown = -1
	for i := range s.Players {
		if i != s.Turn && !s.Quick {
			s.Players[i].ExtraEnergy = 1
		}
	}
	g.beginTurn(s.Turn, true)
}

// ---- Turns ----

func (g *game) log(kind string, player int, value int, text string) {
	g.logc(kind, player, value, text, 0, 0, "")
}

// logc is log for an event about creatures or a card.
func (g *game) logc(kind string, player, value int, text string, uid, uid2 int, card string) {
	s := g.s
	s.Seq++
	e := Event{Seq: s.Seq, Kind: kind, Player: player, Value: value, Text: text, Uid: uid, Uid2: uid2, Card: card, Tense: kind == "roll" && s.tense()}
	e.Show = showOf(e)
	s.Events = append(s.Events, e)
	if len(s.Events) > 40 {
		s.Events = s.Events[len(s.Events)-40:]
	}
}

func (g *game) name(p int) string { return "J" + string(rune('1'+p)) }

// nextAlive is the next player clockwise who is still in the match.
func (g *game) nextAlive(from int) int {
	n := len(g.s.Players)
	for i := 1; i <= n; i++ {
		j := (from + i) % n
		if g.s.Players[j].Alive {
			return j
		}
	}
	return from
}

func (g *game) prevAlive(from int) int {
	n := len(g.s.Players)
	for i := 1; i <= n; i++ {
		j := (from - i + 2*n) % n
		if g.s.Players[j].Alive {
			return j
		}
	}
	return from
}

func (g *game) roundLeader() int {
	n := len(g.s.Players)
	for k := 0; k < n; k++ {
		if i := (g.s.Opener + k) % n; g.s.Players[i].Alive {
			return i
		}
	}
	return g.s.Opener
}

// beginTurn gives energy, wakes the creatures and draws a card.
func (g *game) beginTurn(p int, first bool) {
	s := g.s
	pl := &s.Players[p]
	s.Turn = p
	s.EndsAt = g.env.Now.Add(time.Duration(s.turnSeconds()) * time.Second)
	pl.Plays = QuickPlays
	if first {
		pl.Plays = 1 // the player who moves first plays only one card on the first turn
	}
	if p == g.roundLeader() {
		s.Round++
		g.updateCrown()
	}
	g.log("turn", p, 0, "Vez de "+g.name(p)+".")
	pl.MaxEnergy = min(pl.MaxEnergy+1, EnergyCap)
	pl.Energy = pl.MaxEnergy + pl.ExtraEnergy
	pl.ExtraEnergy = 0
	pl.BetUsed = false
	pl.SixThisTurn = false
	pl.Hits = 0
	for _, c := range pl.Field {
		c.Sick = false
		c.Attacked = false
		c.Used = false
		c.Hidden = false
	}
	for _, c := range slices.Clone(pl.Field) {
		if def := eff(c); def.OnTurnStart != nil {
			restore := g.causedBy(def.Name)
			def.OnTurnStart(g, p, c)
			restore()
		}
	}
	for _, other := range s.Players {
		for _, c := range other.Field {
			if c.Wanted == p+1 {
				c.Wanted = 0
			}
		}
	}
	// the very first player has no draw, to make up for having the first move
	if !first {
		g.draw(p, 1+pl.Owed)
	}
	pl.Owed = 0
}

// updateCrown gives the crown, in an arena, to whoever has the most life (nobody on a tie).
func (g *game) updateCrown() {
	s := g.s
	s.Crown = -1
	if !s.Arena {
		return
	}
	best, who, tie := -1, -1, false
	for i, p := range s.Players {
		if !p.Alive {
			continue
		}
		switch {
		case p.Hp > best:
			best, who, tie = p.Hp, i, false
		case p.Hp == best:
			tie = true
		}
	}
	if !tie {
		s.Crown = who
		g.log("crown", who, 0, g.name(who)+" tem a coroa: quem o ferir ganha energia e uma carta.")
	}
}

// endTurn runs the end-of-turn effects and passes the turn clockwise.
func (g *game) endTurn() {
	s := g.s
	p := s.Turn
	pl := &s.Players[p]
	for _, c := range slices.Clone(pl.Field) {
		if !slices.Contains(pl.Field, c) {
			continue
		}
		if def := eff(c); def.OnEnd != nil {
			restore := g.causedBy(def.Name)
			def.OnEnd(g, p, c)
			restore()
		}
	}
	for _, c := range slices.Clone(pl.Field) {
		if c.Soup {
			c.Soup = false
			restore := g.causedBy(Cards[c.Card].Name)
			if g.roll(p) == 1 {
				g.log("text", p, 0, Cards[c.Card].Name+" passou mal com o feijão.")
				g.returnToHand(p, c)
			}
			restore()
		}
	}
	for _, c := range slices.Clone(pl.Field) {
		if c.Burn > 0 {
			n := c.Burn
			c.Burn = 0
			restore := g.causedBy("Sobrecarga de Neon")
			g.log("text", p, 0, Cards[c.Card].Name+" superaqueceu.")
			g.hit(p, c, n)
			restore()
		}
	}
	// creatures taken from somebody go back to them
	for _, c := range slices.Clone(pl.Field) {
		if c.Loan > 0 {
			g.giveBack(p, c)
		}
	}
	for _, c := range pl.Field {
		c.Lassoed = false
		c.Bonus = 0
		if c.TempHp > 0 {
			c.Hp = max(1, c.Hp-c.TempHp)
			c.TempHp = 0
		}
	}
	if s.Phase != PhasePlay {
		return
	}
	g.beginTurn(g.nextAlive(p), false)
}

// settle checks whether somebody won, and moves on while the player whose turn it is has just
// been knocked out: the next one can fall too, as their turn begins (an empty deck).
func (g *game) settle() {
	s := g.s
	for g.checkOver(); s.Phase == PhasePlay && !s.Players[s.Turn].Alive; g.checkOver() {
		g.out = 0 // whoever falls in the next turn lasted longer
		g.beginTurn(g.nextAlive(s.Turn), false)
	}
}

// checkOver ends the match when only one player, or one pair, is left (or nobody).
func (g *game) checkOver() {
	s := g.s
	if s.Phase != PhasePlay {
		return
	}
	alive := 0
	last := -1
	for i, p := range s.Players {
		if p.Alive {
			alive++
			last = i
		}
	}
	if s.Teams {
		teams := map[int]bool{}
		for i, p := range s.Players {
			if p.Alive {
				teams[i%2] = true
			}
		}
		if len(teams) <= 1 {
			s.Phase = PhaseOver
			// the whole winning pair wins, even a partner who was knocked out
			if last >= 0 {
				s.Winner = s.Players[last].ID
				for i, p := range s.Players {
					if i%2 == last%2 {
						s.Winners = append(s.Winners, p.ID)
					}
				}
			}
		}
	} else if alive <= 1 {
		s.Phase = PhaseOver
		if last >= 0 {
			s.Winner = s.Players[last].ID
			s.Winners = []string{s.Winner}
		}
	}
}

// ---- Dice, draws and damage ----

// roll rolls the die for a player. Everything that watches dice listens here.
func (g *game) roll(p int) int {
	v := 0
	if g.env.Die != nil {
		v = g.env.Die()
	} else {
		v = g.env.Rng.IntN(6) + 1
	}
	// a clandestine server lets its owner roll a low die again, once a turn
	if v <= 3 {
		for _, c := range g.s.Players[p].Field {
			if eff(c).Rerolls && !c.Used && !c.Off {
				c.Used = true
				old := v
				if g.env.Die != nil {
					v = g.env.Die()
				} else {
					v = g.env.Rng.IntN(6) + 1
				}
				g.log("text", p, 0, Cards[c.Card].Name+" rolou o dado de novo: "+itoa(old)+" virou "+itoa(v)+".")
				break
			}
		}
	}
	// A cheat in the saloon turns a die into a 1 or a 6, whoever rolled it.
swap:
	for owner := range g.s.Players {
		for _, c := range g.s.Players[owner].Field {
			if !eff(c).SwapsRolls || c.Used || c.Off {
				continue
			}
			switch {
			case owner == p && v <= 3:
				v = 6
			case owner != p && !g.s.allied(owner, p) && v >= 5:
				v = 1
			default:
				continue
			}
			c.Used = true
			g.log("text", owner, 0, Cards[c.Card].Name+" trocou o dado por "+itoa(v)+".")
			break swap
		}
	}
	// an engineer adds 1 to every die of its owner
	for _, c := range g.s.Players[p].Field {
		if eff(c).PlusOne && !c.Off && v < 6 {
			v++
			g.log("text", p, 0, Cards[c.Card].Name+" somou +1 no dado.")
		}
	}
	// a hacked die: a face-down reaction of an opponent turns the result into a 1
	if v > 1 {
		for _, e := range g.enemies(p) {
			pl := &g.s.Players[e]
			if i := slices.IndexFunc(pl.Support, func(t *Trap) bool { return Cards[t.Card].Trigger == "roll" }); i >= 0 {
				t := pl.Support[i]
				pl.Support = slices.Delete(pl.Support, i, i+1)
				pl.Discard = append(pl.Discard, t.Card)
				g.logc("trap", e, 0, Cards[t.Card].Name+" foi ativada: o dado de "+g.name(p)+" virou 1.", 0, 0, t.Card)
				v = 1
				break
			}
		}
	}
	g.log("roll", p, v, g.name(p)+" rolou "+string(rune('0'+v))+g.because()+".")
	if v == 6 {
		g.s.Players[p].SixThisTurn = true
	}
	for owner := range g.s.Players {
		for _, c := range slices.Clone(g.s.Players[owner].Field) {
			if def := eff(c); def.OnAnyRoll != nil && slices.Contains(g.s.Players[owner].Field, c) {
				restore := g.causedBy(def.Name)
				def.OnAnyRoll(g, owner, c, p, v)
				restore()
			}
		}
	}
	return v
}

// draw takes cards from the deck; a player with an empty deck is hurt instead.
func (g *game) draw(p, n int) {
	pl := &g.s.Players[p]
	for i := 0; i < n && pl.Alive; i++ {
		if len(pl.Deck) == 0 {
			// hurt logs the damage: this line only says why
			g.log("text", p, 0, g.name(p)+" ficou sem cartas no baralho.")
			g.hurt(p, 1, -1)
			continue
		}
		c := pl.Deck[0]
		pl.Deck = pl.Deck[1:]
		if len(pl.Hand) >= HandMax {
			pl.Discard = append(pl.Discard, c)
			continue
		}
		pl.Hand = append(pl.Hand, c)
		g.log("draw", p, 1, g.name(p)+" comprou uma carta"+g.because()+".")
	}
}

func (g *game) heal(p, n int) {
	g.s.Players[p].Hp += n
	g.log("heal", p, n, g.name(p)+" recuperou "+itoa(n)+" PV"+g.because()+".")
}

// hurt hurts a player. src is who caused it (-1 for nobody in particular).
func (g *game) hurt(p, n, src int) {
	s := g.s
	pl := &s.Players[p]
	if n <= 0 || !pl.Alive {
		return
	}
	if n = g.shield(p, n, false); n <= 0 {
		return
	}
	pl.Hp -= n
	g.log("damage", p, n, g.name(p)+" sofreu "+itoa(n)+" de dano"+g.because()+".")
	if src >= 0 && src != p && s.Arena && s.Crown == p {
		s.Players[src].ExtraEnergy++
		g.log("crown", src, 0, g.name(src)+" feriu a coroa: ganha 1 energia no próximo turno e uma carta.")
		g.draw(src, 1)
	}
	if pl.Hp <= 0 {
		g.eliminate(p, src)
	}
}

// eliminate knocks a player out of the match.
func (g *game) eliminate(p, src int) {
	s := g.s
	pl := &s.Players[p]
	if !pl.Alive {
		return
	}
	pl.Alive = false
	pl.Hp = 0
	if g.out == 0 {
		s.Outs++
		g.out = s.Outs
	}
	pl.Out = g.out
	if src >= 0 && src != p && !s.allied(src, p) {
		s.Players[src].Kills++
	}
	pl.Discard = append(pl.Discard, pl.Hand...)
	pl.Hand = nil
	for _, c := range pl.Field {
		pl.Discard = append(pl.Discard, c.Card)
	}
	pl.Field = nil
	pl.Support = nil
	g.log("out", p, 0, g.name(p)+" caiu.")
	if src < 0 || src == p || !s.Arena || !s.Players[src].Alive {
		return
	}
	s.Players[src].Hp += ArenaHeal
	g.log("heal", src, ArenaHeal, g.name(src)+" recuperou "+itoa(ArenaHeal)+" PV por eliminar um jogador.")
	switch v := g.roll(src); {
	case v <= 2:
		g.draw(src, 1)
	case v <= 4:
		for _, c := range s.Players[src].Field {
			c.Bonus += 2
		}
		g.log("text", src, 0, "As criaturas de "+g.name(src)+" ganham +2 ATQ neste turno.")
	default:
		s.Players[src].Energy += 2
		g.log("text", src, 0, g.name(src)+" ganhou 2 energias.")
	}
}

// ---- Creatures ----

func (g *game) find(uid int) (owner int, c *Creature) {
	for o := range g.s.Players {
		for _, c := range g.s.Players[o].Field {
			if c.UID == uid {
				return o, c
			}
		}
	}
	return -1, nil
}

func (c *Creature) has(kw string) bool { return slices.Contains(eff(c).Keywords, kw) }

// shields says whether a creature has to be attacked before anything else of its owner.
func (c *Creature) shields() bool { return c.has(KwProtector) && !c.Hidden }

func shieldErr(c *Creature) error {
	return ruleErr("Ataque primeiro a criatura com Escudo: " + Cards[c.Card].Name + ".")
}

func (c *Creature) power() int { return max(0, c.Atk+c.Bonus+c.Aura) }

// hit hurts a creature, and destroys it when its life runs out.
func (g *game) hit(owner int, c *Creature, n int) {
	if n <= 0 {
		return
	}
	if n = g.shield(owner, n, true); n <= 0 {
		return
	}
	if c.Hp-n <= 0 && g.fakeDeath(owner, c) {
		return
	}
	c.Hp -= n
	g.logc("damage", owner, n, Cards[c.Card].Name+" sofreu "+itoa(n)+" de dano"+g.because()+".", c.UID, 0, "")
	if c.Hp <= 0 {
		g.destroy(owner, c)
	}
}

// shield lets a "damage" reaction of the owner turn some of the damage away.
func (g *game) shield(owner, n int, forCreature bool) int {
	pl := &g.s.Players[owner]
	for i, t := range pl.Support {
		def := Cards[t.Card]
		if def.Trigger != "damage" || (def.CreatureOnly && !forCreature) {
			continue
		}
		pl.Support = slices.Delete(pl.Support, i, i+1)
		pl.Discard = append(pl.Discard, t.Card)
		g.logc("trap", owner, 0, def.Name+" foi ativada.", 0, 0, t.Card)
		v := def.Prevent
		if v == 0 {
			restore := g.causedBy(def.Name)
			v = g.roll(owner)
			restore()
		}
		g.log("text", owner, 0, def.Name+" previne "+itoa(min(v, n))+" de dano.")
		return max(0, n-v)
	}
	return n
}

// fakeDeath lets a "lethal" reaction of the owner save a creature that was about to die.
func (g *game) fakeDeath(owner int, c *Creature) bool {
	pl := &g.s.Players[owner]
	for i, t := range pl.Support {
		def := Cards[t.Card]
		if def.Trigger != "lethal" {
			continue
		}
		pl.Support = slices.Delete(pl.Support, i, i+1)
		pl.Discard = append(pl.Discard, t.Card)
		g.logc("trap", owner, 0, def.Name+" foi ativada.", 0, 0, t.Card)
		if lost := c.Hp - 1; lost > 0 {
			g.logc("damage", owner, lost, Cards[c.Card].Name+" sofreu "+itoa(lost)+" de dano"+g.because()+".", c.UID, 0, "")
		}
		c.Hp = 1
		g.log("text", owner, 0, Cards[c.Card].Name+" se finge de morto por causa de "+def.Name+" e sobrevive com 1 PV.")
		return true
	}
	return false
}

// destroy takes a creature off the table. A reaction can send it back to its hand.
func (g *game) destroy(owner int, c *Creature) {
	pl := &g.s.Players[owner]
	i := slices.Index(pl.Field, c)
	if i < 0 {
		return
	}
	pl.Field = slices.Delete(pl.Field, i, i+1)
	g.refreshAuras()
	g.logc("die", owner, 0, Cards[c.Card].Name+" foi destruído.", c.UID, 0, c.Card)
	if c.Wanted > 0 && g.by > 0 && g.s.Players[g.by-1].Alive {
		k := g.by - 1
		g.log("text", k, 0, g.name(k)+" cobrou a recompensa: 2 cartas.")
		g.draw(k, 2)
	}
	for ti, t := range pl.Support {
		if def := Cards[t.Card]; def.Trigger == "destroyed" {
			pl.Support = slices.Delete(pl.Support, ti, ti+1)
			pl.Discard = append(pl.Discard, t.Card)
			g.logc("trap", owner, 0, def.Name+" foi ativada: "+Cards[c.Card].Name+" volta para a mão.", 0, 0, t.Card)
			if len(pl.Hand) < HandMax {
				pl.Hand = append(pl.Hand, c.Card)
			} else {
				pl.Discard = append(pl.Discard, c.Card)
			}
			return
		}
	}
	pl.Discard = append(pl.Discard, c.Card)
	if def := eff(c); def.OnDeath != nil {
		restore := g.causedBy(def.Name)
		def.OnDeath(g, owner, c)
		restore()
	}
}

// summon puts a creature on a player's side of the table, if there is room.
func (g *game) summon(p int, card string, sick bool) *Creature {
	pl := &g.s.Players[p]
	if len(pl.Field) >= g.s.Slots {
		return nil
	}
	def := Cards[card]
	g.s.NextUID++
	c := &Creature{UID: g.s.NextUID, Card: card, Atk: def.Atk, Hp: def.Hp, Sick: sick && !g.s.Quick && !slices.Contains(def.Keywords, KwAgile)}
	pl.Field = append(pl.Field, c)
	g.refreshAuras()
	return c
}

// enemies are the other players still in the match.
func (g *game) enemies(p int) []int {
	var out []int
	for i, pl := range g.s.Players {
		if i != p && pl.Alive && !g.s.allied(p, i) {
			out = append(out, i)
		}
	}
	return out
}

type foe struct {
	player int
	c      *Creature // nil when the target is the player themself
}

// randomFoe picks an enemy at random: a creature of theirs, or a player when there are no
// creatures to hit.
func (g *game) randomFoe(p int, creaturesOnly bool) (foe, bool) {
	var all []foe
	for _, e := range g.enemies(p) {
		for _, c := range g.s.Players[e].Field {
			all = append(all, foe{e, c})
		}
	}
	if len(all) == 0 && !creaturesOnly {
		for _, e := range g.enemies(p) {
			all = append(all, foe{e, nil})
		}
	}
	if len(all) == 0 {
		return foe{}, false
	}
	return all[g.env.Rng.IntN(len(all))], true
}

// strike deals damage to a random enemy.
func (g *game) strike(p, n int, creaturesOnly bool) {
	if f, ok := g.randomFoe(p, creaturesOnly); ok {
		if f.c != nil {
			g.hit(f.player, f.c, n)
		} else {
			g.hurt(f.player, n, p)
		}
	}
}

// randomAlly picks one of the creatures of a player, other than except.
func (g *game) randomAlly(p int, except *Creature) *Creature {
	var all []*Creature
	for _, c := range g.s.Players[p].Field {
		if c != except {
			all = append(all, c)
		}
	}
	if len(all) == 0 {
		return nil
	}
	return all[g.env.Rng.IntN(len(all))]
}

// ---- Playing cards ----

// play plays a card without choosing a target.
func (g *game) play(me, hand int) error { return g.playAt(me, hand, nil, nil) }

func (g *game) playAt(me, hand int, at *Aim, own *int) error {
	s := g.s
	pl := &s.Players[me]
	if hand < 0 || hand >= len(pl.Hand) {
		return ruleErr("Escolha uma carta da sua mão.")
	}
	card := pl.Hand[hand]
	def := Cards[card]
	if g.s.Quick {
		if pl.Plays <= 0 {
			return ruleErr("Você já jogou " + itoa(QuickPlays) + " cartas neste turno.")
		}
	} else if def.Cost > pl.Energy {
		return ruleErr("Você não tem energia para essa carta.")
	}
	switch def.Kind {
	case KindCreature:
		if len(pl.Field) >= s.Slots {
			return ruleErr("O seu campo está cheio.")
		}
	case KindReaction:
		if len(pl.Support) >= s.Support {
			return ruleErr("Você não tem espaço para mais reações.")
		}
	}
	g.by = me + 1
	defer func() { g.by = 0; g.own = nil; g.aimPlayer = 0 }()
	if at != nil && def.AimPlayer {
		if at.Player < 0 || at.Player >= len(s.Players) || at.Player == me || !s.Players[at.Player].Alive || s.allied(me, at.Player) {
			return ruleErr("Escolha um adversário que ainda está no jogo.")
		}
		g.aimPlayer = at.Player + 1
	}
	defer g.causedBy(def.Name)()
	if own != nil && def.AimMine != nil {
		if *own < 0 || *own >= len(pl.Field) || !def.AimMine(pl.Field[*own]) {
			return ruleErr("Esse não é um bom alvo entre as suas criaturas.")
		}
		g.own = pl.Field[*own]
	}
	if at != nil && def.Aim != nil {
		if at.Player < 0 || at.Player >= len(s.Players) || at.Player == me || !s.Players[at.Player].Alive || s.allied(me, at.Player) {
			return ruleErr("Escolha um alvo inimigo.")
		}
		field := s.Players[at.Player].Field
		if at.Creature < 0 || at.Creature >= len(field) || !def.Aim(field[at.Creature]) {
			return ruleErr("Esse alvo não serve para essa carta.")
		}
		g.aim = &foe{at.Player, field[at.Creature]}
		defer func() { g.aim = nil }()
	}
	pl.Hand = slices.Delete(pl.Hand, hand, hand+1)
	if g.s.Quick {
		pl.Plays--
	} else {
		pl.Energy -= def.Cost
	}
	switch def.Kind {
	case KindCreature:
		c := g.summon(me, card, true)
		g.logc("play", me, 0, g.name(me)+" baixou "+def.Name+".", c.UID, 0, card)
		if def.OnPlay != nil {
			def.OnPlay(g, me, c)
		}
	case KindAction:
		aimed := 0
		if g.aim != nil {
			aimed = g.aim.c.UID
		}
		g.logc("play", me, g.aimPlayer, g.name(me)+" usou "+def.Name+".", 0, aimed, card)
		pl.Discard = append(pl.Discard, card)
		if def.OnPlay != nil {
			def.OnPlay(g, me, nil)
		}
	case KindReaction:
		s.NextUID++
		pl.Support = append(pl.Support, &Trap{UID: s.NextUID, Card: card})
		g.log("play", me, 0, g.name(me)+" virou uma carta para baixo.")
	}
	return nil
}

// ---- Combat ----

func (g *game) attack(me, from, target, creature int, bet bool) error {
	s := g.s
	pl := &s.Players[me]
	if from < 0 || from >= len(pl.Field) {
		return ruleErr("Escolha uma criatura sua para atacar.")
	}
	atk := pl.Field[from]
	if Cards[atk.Card].CantAttack {
		return ruleErr("Essa criatura não pode atacar.")
	}
	if atk.Sick {
		return ruleErr("Essa criatura acabou de chegar e ainda não pode atacar.")
	}
	if atk.Attacked {
		return ruleErr("Essa criatura já atacou neste turno.")
	}
	if target < 0 || target >= len(s.Players) || target == me || !s.Players[target].Alive {
		return ruleErr("Escolha um adversário que ainda está no jogo.")
	}
	if s.allied(me, target) {
		return ruleErr("Não dá para atacar a sua dupla.")
	}
	foePl := &s.Players[target]
	var defender *Creature
	if atk.Lassoed {
		return ruleErr("Essa criatura está amarrada e não pode atacar neste turno.")
	}
	// the creature with a shield that has to be attacked first, if any
	shield := slices.IndexFunc(foePl.Field, (*Creature).shields)
	protected := shield >= 0 && !eff(atk).IgnoresShield
	if creature >= 0 {
		if creature >= len(foePl.Field) {
			return ruleErr("Essa criatura não existe.")
		}
		defender = foePl.Field[creature]
		if defender.Hidden {
			return ruleErr("Essa criatura está fingindo de morta e não pode ser atacada agora.")
		}
		if protected && !defender.has(KwProtector) {
			return shieldErr(foePl.Field[shield])
		}
	} else if protected {
		return shieldErr(foePl.Field[shield])
	}

	mod := 0
	if bet && s.Quick {
		return ruleErr("A aposta só existe no modo completo.")
	}
	if bet {
		if pl.BetUsed {
			return ruleErr("Você já apostou no dado neste turno.")
		}
		pl.BetUsed = true
		if v := g.roll(me); v >= 4 {
			mod = 2
			g.log("text", me, 0, "Aposta ganha: +2 de ataque.")
		} else {
			mod = -1
			g.log("text", me, 0, "Aposta perdida: -1 de ataque.")
		}
	}
	atk.Attacked = true
	if defender != nil {
		g.logc("attack", me, target+1, Cards[atk.Card].Name+" ataca "+Cards[defender.Card].Name+".", atk.UID, defender.UID, "")
	} else {
		foePl.Hits++
		g.logc("attack", me, target+1, Cards[atk.Card].Name+" ataca "+g.name(target)+".", atk.UID, 0, "")
	}
	defer func() { g.by = 0 }()

	// Reactions fire by themselves, one at a time, until one stops the attack.
	for _, t := range slices.Clone(foePl.Support) {
		def := Cards[t.Card]
		if def.Trigger != "attack" {
			continue
		}
		i := slices.IndexFunc(foePl.Support, func(x *Trap) bool { return x.UID == t.UID })
		if i < 0 {
			continue
		}
		foePl.Support = slices.Delete(foePl.Support, i, i+1)
		foePl.Discard = append(foePl.Discard, t.Card)
		g.logc("trap", target, 0, def.Name+" foi ativada.", 0, 0, t.Card)
		restore := g.causedBy(def.Name)
		stopped := def.OnAttacked(g, target, atk, me)
		restore()
		if stopped || !slices.Contains(pl.Field, atk) {
			return nil
		}
	}

	power := max(0, atk.Atk+atk.Bonus+atk.Aura+mod)
	if eff(atk).AttackRoll {
		restore := g.causedBy(Cards[atk.Card].Name)
		if g.roll(me) == 6 {
			power *= 2
			g.log("text", me, 0, Cards[atk.Card].Name+" acertou em cheio: dano em dobro.")
		}
		restore()
	}
	if defender == nil {
		defer g.causedBy(Cards[atk.Card].Name)()
		g.hurt(target, power, me)
		if eff(atk).DrawsOnFace {
			g.draw(me, 1)
		}
		return nil
	}
	impact := atk.has(KwImpact) && !s.Quick
	if eff(defender).Wary {
		power = max(0, power-1)
		g.log("text", target, 0, Cards[defender.Card].Name+" encarou o atacante: -1 de ataque.")
	}
	if eff(atk).Bounty && ((!s.Quick && s.Crown == target) || (s.Quick && defender.Hp <= 3)) {
		power += 2
		impact = true
		g.log("text", me, 0, Cards[atk.Card].Name+" achou o alvo: +2 ATQ.")
	}
	back := defender.power()
	if def := eff(atk); def.NoCounter || (def.OnAttack != nil && def.OnAttack(g, me, atk)) {
		back = 0
	}
	hp := defender.Hp
	g.by = me + 1
	restore := g.causedBy(Cards[atk.Card].Name)
	g.hit(target, defender, power)
	if defender.Hp > 0 && eff(defender).GrowsOnSurvive {
		defender.Atk++
		g.log("text", target, 0, Cards[defender.Card].Name+" sobreviveu e ganhou +1 ATQ.")
	}
	if defender.Hp > 0 && eff(defender).Thorns > 0 {
		// The shock lands with the counterattack, as one blow: the attacker is hit (and
		// can be saved by a reaction) once, not twice in the same fight.
		g.log("text", target, 0, Cards[defender.Card].Name+" deu um choque em quem o atacou.")
		back += eff(defender).Thorns
	}
	if defender.Hp <= 0 && impact {
		if extra := power - hp; extra > 0 {
			g.log("text", me, 0, "Impacto: "+itoa(extra)+" de dano passa para "+g.name(target)+".")
			g.hurt(target, extra, me)
		}
	}
	restore()
	g.by = target + 1
	defer g.causedBy(Cards[defender.Card].Name)()
	g.hit(me, atk, back)
	return nil
}

func itoa(n int) string {
	if n < 0 {
		return "-" + itoa(-n)
	}
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}

// summary is a one-line reading of the state, for the tests and the logs.
func (s *State) summary() string {
	var b strings.Builder
	for i, p := range s.Players {
		b.WriteString(itoa(i) + ":" + itoa(p.Hp) + " ")
	}
	return b.String()
}
