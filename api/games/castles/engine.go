// Package castles is the rules engine of Castles, a medieval bluffing game. Each lord
// holds two cards, each one a character kept face down. On your turn you
// take an action, and many actions claim a character: you may claim one you don't
// have. Anyone may doubt a claim; whoever is wrong loses a card. The last lord with a
// card standing wins.
//
// The Siege is this game's own twist: it only brings a card down when the attacker
// names a character the defender really has.
//
// The engine is pure: Setup deals a match, Apply validates and applies one action and
// ViewFor builds what one player may see. Every rule is tested in engine_test.go.
package castles

import (
	"math/rand/v2"
	"slices"
	"time"
)

const (
	MinPlayers = 3
	MaxPlayers = 7
	HandSize   = 2  // cards dealt to each lord
	SiegeCost  = 7  // coins for a Siege
	AmbushCost = 3  // coins for an Ambush
	ForcedAt   = 10 // with this many coins, a lord must lay siege (when the option is on)
	keepEvents = 40
)

// Role is the character on a card.
type Role string

const (
	Baron     Role = "baron"     // Tributo: +3. Blocks the Dízimo.
	Mercenary Role = "mercenary" // Emboscada: pay 3, a card falls. Blocked by the Guardian.
	Knight    Role = "knight"    // Saque: take 2 coins. Blocks the Saque.
	Herald    Role = "herald"    // Diplomacia: draw 2, give back 2. Blocks the Saque.
	Guardian  Role = "guardian"  // Blocks the Emboscada.
)

// Roles is every character, in the order screens list them.
var Roles = []Role{Baron, Mercenary, Knight, Herald, Guardian}

func validRole(r Role) bool { return slices.Contains(Roles, r) }

// Action kinds a lord takes on their turn.
const (
	Income   = "income"   // Colheita: +1, nobody can stop it
	Aid      = "aid"      // Dízimo do Povo: +2, a Baron blocks it
	Tax      = "tax"      // Tributo (Baron): +3
	Ambush   = "ambush"   // Emboscada (Mercenary): pay 3, the target loses a card
	Steal    = "steal"    // Saque (Knight): take up to 2 coins from the target
	Exchange = "exchange" // Diplomacia (Herald): draw 2 cards, give 2 back
	Siege    = "siege"    // Cerco: pay 7, the target loses a card (if the guess is right)
)

// Kinds is every turn action.
var Kinds = []string{Income, Aid, Tax, Ambush, Steal, Exchange, Siege}

// claimOf is the character an action claims, if any.
var claimOf = map[string]Role{Tax: Baron, Ambush: Mercenary, Steal: Knight, Exchange: Herald}

// blockersOf is who may block an action.
var blockersOf = map[string][]Role{Aid: {Baron}, Ambush: {Guardian}, Steal: {Knight, Herald}}

func targeted(kind string) bool { return kind == Ambush || kind == Steal || kind == Siege }

// Phases.
const (
	PhaseTurn           = "turn"            // the current lord picks an action
	PhaseChallenge      = "challenge"       // the table may doubt the action's character
	PhaseBlock          = "block"           // the target (or anyone, for the Dízimo) may block
	PhaseBlockChallenge = "block_challenge" // the table may doubt the block's character
	PhaseLose           = "lose"            // a lord picks which card falls
	PhaseExchange       = "exchange"        // the Herald picks which cards to keep
	PhaseOver           = "over"
)

// Options are what the host sets in the lobby.
type Options struct {
	SiegeGuess   bool `json:"siege_guess"`   // a Siege needs the right guess to work
	StartCoins   int  `json:"start_coins"`   // 1, 2 or 3
	ForcedSiege  bool `json:"forced_siege"`  // with 10 coins the Siege is the only action
	ReactSeconds int  `json:"react_seconds"` // 0 (no limit), 10, 20 or 30
	Tips         bool `json:"tips"`          // floating tips for beginners
}

// DefaultOptions is a fresh lobby's rules.
func DefaultOptions() Options {
	return Options{SiegeGuess: true, StartCoins: 2, ForcedSiege: true, ReactSeconds: 20, Tips: true}
}

// RuleError is a broken rule; its message is shown to players (Portuguese).
type RuleError struct{ Msg string }

func (e *RuleError) Error() string { return e.Msg }

func ruleErr(msg string) error { return &RuleError{Msg: msg} }

// CheckLobby validates options while people are still joining.
func (o Options) CheckLobby() error {
	if o.StartCoins < 1 || o.StartCoins > 3 {
		return ruleErr("Cada lorde começa com 1, 2 ou 3 moedas.")
	}
	switch o.ReactSeconds {
	case 0, 10, 20, 30:
		return nil
	}
	return ruleErr("Escolha 10, 20 ou 30 segundos para reagir, ou sem limite.")
}

// CheckStart validates options for the actual table size.
func (o Options) CheckStart(players int) error {
	if err := o.CheckLobby(); err != nil {
		return err
	}
	if players < MinPlayers || players > MaxPlayers {
		return ruleErr("Castles é para 3 a 7 pessoas.")
	}
	return nil
}

// Copies is how many cards of each character go in the deck: 3 up to 5 lords, 4 for
// 6 or 7, so the Herald always has 2 cards to draw.
func Copies(players int) int {
	if players >= 6 {
		return 4
	}
	return 3
}

type Card struct {
	ID   int  `json:"id"`
	Role Role `json:"role"`
	Lost bool `json:"lost"` // the card fell: it is face up for everyone
}

// Pending is the action being played out this turn.
type Pending struct {
	Actor      string          `json:"actor"`
	Kind       string          `json:"kind"`
	Target     string          `json:"target,omitempty"`
	Claim      Role            `json:"claim,omitempty"`
	Guess      Role            `json:"guess,omitempty"`
	Blocker    string          `json:"blocker,omitempty"`
	BlockClaim Role            `json:"block_claim,omitempty"`
	Passed     map[string]bool `json:"passed"`
	Deadline   time.Time       `json:"deadline"` // zero when there is no time limit
}

// Loss is a lord who owes a card.
type Loss struct {
	Player string `json:"player"`
	Reason string `json:"reason"` // challenge, ambush, siege
}

// Event is one line of the table's story. Nothing in it is secret.
type Event struct {
	Seq    int    `json:"seq"`
	Type   string `json:"type"` // declare, income, coins, challenge, proved, block, blocked, lose, out, siege, exchange, win
	Player string `json:"player,omitempty"`
	Target string `json:"target,omitempty"`
	Kind   string `json:"kind,omitempty"`
	Role   Role   `json:"role,omitempty"`
	N      int    `json:"n,omitempty"`
	OK     bool   `json:"ok,omitempty"`
}

// State is a whole match, stored as JSON. Hidden cards, the deck and the Herald's draw
// are secret: only ViewFor decides who sees what.
type State struct {
	Players        []string          `json:"players"` // seat order
	Hands          map[string][]Card `json:"hands"`
	Coins          map[string]int    `json:"coins"`
	Deck           []Card            `json:"deck"`
	Options        Options           `json:"options"`
	Phase          string            `json:"phase"`
	Turn           int               `json:"turn"` // index into Players
	Pending        *Pending          `json:"pending,omitempty"`
	Losses         []Loss            `json:"losses"`          // lords who still owe a card, in order
	Next           string            `json:"next,omitempty"`  // what happens once the losses are paid
	Drawn          []Card            `json:"drawn,omitempty"` // the Herald's 2 cards
	Events         []Event           `json:"events"`
	Seq            int               `json:"seq"`
	NextID         int               `json:"next_id"`
	Winner         string            `json:"winner,omitempty"`
	PhaseStartedAt time.Time         `json:"phase_started_at"`
	Step           int               `json:"step"`       // counts the moments someone may answer (see Action.Step)
	ShowUntil      time.Time         `json:"show_until"` // when the screens finish showing the last result (pace.go)
	Out            []string          `json:"out"`        // who lost their last card, in order
	Stats          map[string]Tally  `json:"stats"`      // what each lord did that the table saw
}

// Tally is what one lord did in a match, all of it public: the table saw every claim,
// every doubt and every Siege. Results and achievements are counted from it.
type Tally struct {
	Claims int `json:"claims"` // actions and blocks that claimed a character
	Caught int `json:"caught"` // doubts that caught a bluff
	Proved int `json:"proved"` // times this lord was doubted and showed the character
	Sieges int `json:"sieges"` // Sieges that named the right character
}

// count adds to p's tally.
func (s *State) count(p string, add func(*Tally)) {
	if s.Stats == nil {
		s.Stats = map[string]Tally{}
	}
	t := s.Stats[p]
	add(&t)
	s.Stats[p] = t
}

// Setup shuffles the deck, deals 2 cards and the starting coins to everyone, and
// picks who plays first.
func Setup(players []string, opts Options, rng *rand.Rand, now time.Time) (*State, error) {
	if err := opts.CheckStart(len(players)); err != nil {
		return nil, err
	}
	if hasDup(players) {
		return nil, ruleErr("Cada lorde só pode sentar uma vez.")
	}
	s := &State{
		Players: slices.Clone(players),
		Hands:   map[string][]Card{},
		Coins:   map[string]int{},
		Options: opts,
		Losses:  []Loss{},
		Events:  []Event{},
		Out:     []string{},
		Stats:   map[string]Tally{},
		Turn:    rng.IntN(len(players)),
	}
	for range Copies(len(players)) {
		for _, r := range Roles {
			s.Deck = append(s.Deck, s.newCard(r))
		}
	}
	shuffle(s.Deck, rng)
	for _, p := range players {
		s.Hands[p] = slices.Clone(s.Deck[:HandSize])
		s.Deck = s.Deck[HandSize:]
		s.Coins[p] = opts.StartCoins
	}
	s.Deck = slices.Clone(s.Deck)
	s.enter(PhaseTurn, now)
	return s, nil
}

func (s *State) newCard(r Role) Card {
	s.NextID++
	return Card{ID: s.NextID, Role: r}
}

func shuffle(cards []Card, rng *rand.Rand) {
	rng.Shuffle(len(cards), func(i, j int) { cards[i], cards[j] = cards[j], cards[i] })
}

func hasDup(xs []string) bool {
	seen := map[string]bool{}
	for _, x := range xs {
		if seen[x] {
			return true
		}
		seen[x] = true
	}
	return false
}

func (s *State) enter(phase string, now time.Time) {
	s.Phase = phase
	s.PhaseStartedAt = now
	s.Step++
}

func (s *State) log(e Event) {
	s.Seq++
	e.Seq = s.Seq
	s.Events = append(s.Events, e)
	if len(s.Events) > keepEvents {
		s.Events = slices.Clone(s.Events[len(s.Events)-keepEvents:])
	}
}

// Current is whose turn it is.
func (s *State) Current() string { return s.Players[s.Turn] }

// Hidden is how many cards p still has standing.
func (s *State) Hidden(p string) int {
	n := 0
	for _, c := range s.Hands[p] {
		if !c.Lost {
			n++
		}
	}
	return n
}

// Alive reports whether p still has a card.
func (s *State) Alive(p string) bool { return s.Hidden(p) > 0 }

func (s *State) alivePlayers() []string {
	var out []string
	for _, p := range s.Players {
		if s.Alive(p) {
			out = append(out, p)
		}
	}
	return out
}

// holds is the index in p's hand of a standing card of r, or -1.
func (s *State) holds(p string, r Role) int {
	return slices.IndexFunc(s.Hands[p], func(c Card) bool { return !c.Lost && c.Role == r })
}

// Action is one thing a player does. Only the fields its Type needs are set.
type Action struct {
	Type   string `json:"type"` // a turn kind, or pass, challenge, block, lose, keep, resolve
	Target string `json:"target,omitempty"`
	Guess  Role   `json:"guess,omitempty"` // the Siege's guess
	Claim  Role   `json:"claim,omitempty"` // the character a block claims
	Card   int    `json:"card,omitempty"`  // the card that falls (lose)
	Cards  []int  `json:"cards,omitempty"` // the cards the Herald keeps (keep)
	// Step is the moment the player was looking at (View.Step): a tap that arrives after
	// the table moved on answers nothing. Pages from before it existed leave it out.
	Step int `json:"step,omitempty"`
}

// Apply checks an action against the rules and applies it. On error the state is
// unchanged. rng is used when cards go back into the deck.
func Apply(s *State, p string, a Action, now time.Time, rng *rand.Rand) error {
	if !slices.Contains(s.Players, p) {
		return ruleErr("Você não está nessa partida.")
	}
	if s.Phase == PhaseOver {
		return ruleErr("A partida acabou.")
	}
	if a.Step != 0 && a.Step != s.Step {
		return ruleErr("A mesa já andou. Veja o que está acontecendo agora.")
	}
	seq := s.Seq
	if err := s.apply(p, a, now, rng); err != nil {
		return err
	}
	if show := showTime(s.since(seq)); show > 0 {
		s.ShowUntil = now.Add(show)
	}
	return nil
}

func (s *State) apply(p string, a Action, now time.Time, rng *rand.Rand) error {
	switch a.Type {
	case Income, Aid, Tax, Ambush, Steal, Exchange, Siege:
		return s.declare(p, a, now)
	case "pass":
		return s.pass(p, now)
	case "challenge":
		return s.challenge(p, now, rng)
	case "block":
		return s.block(p, a.Claim, now)
	case "lose":
		return s.lose(p, a.Card, now)
	case "keep":
		return s.keep(p, a.Cards, now, rng)
	case "resolve":
		return s.resolve(now)
	}
	return ruleErr("Ação desconhecida.")
}

// Allowed reports whether p may start an action of kind now (ignoring target and
// guess), with the reason when not.
func (s *State) Allowed(p, kind string) error {
	switch {
	case s.Phase != PhaseTurn:
		return ruleErr("Espere a jogada da mesa terminar.")
	case !s.Alive(p):
		return ruleErr("Você já perdeu suas cartas. Agora é só assistir.")
	case p != s.Current():
		return ruleErr("Não é a sua vez.")
	case !slices.Contains(Kinds, kind):
		return ruleErr("Ação desconhecida.")
	case kind != Siege && s.Options.ForcedSiege && s.Coins[p] >= ForcedAt:
		return ruleErr("Com 10 moedas ou mais, o Cerco é obrigatório.")
	case kind == Siege && s.Coins[p] < SiegeCost:
		return ruleErr("O Cerco custa 7 moedas.")
	case kind == Ambush && s.Coins[p] < AmbushCost:
		return ruleErr("A Emboscada custa 3 moedas.")
	}
	return nil
}

func (s *State) declare(p string, a Action, now time.Time) error {
	if err := s.Allowed(p, a.Type); err != nil {
		return err
	}
	if targeted(a.Type) {
		if a.Target == p || !s.Alive(a.Target) {
			return ruleErr("Escolha outro lorde que ainda tem cartas.")
		}
	} else if a.Target != "" {
		return ruleErr("Essa ação não tem alvo.")
	}
	if a.Type == Siege && s.Options.SiegeGuess && !validRole(a.Guess) {
		return ruleErr("Diga qual personagem você acha que o alvo tem.")
	}

	s.Pending = &Pending{Actor: p, Kind: a.Type, Target: a.Target, Claim: claimOf[a.Type], Passed: map[string]bool{}}
	switch a.Type {
	case Income:
		s.Coins[p]++
		s.log(Event{Type: "income", Player: p, N: 1})
		s.endTurn(now)
		return nil
	case Siege:
		return s.siege(p, a, now)
	case Ambush:
		s.Coins[p] -= AmbushCost // spent even if the Ambush is blocked or doubted
	}
	s.log(Event{Type: "declare", Player: p, Kind: a.Type, Target: a.Target, Role: s.Pending.Claim})
	if s.Pending.Claim != "" {
		s.count(p, func(t *Tally) { t.Claims++ })
		s.openWindow(PhaseChallenge, now)
	} else {
		s.openWindow(PhaseBlock, now)
	}
	return nil
}

// siege pays 7 and, with the guessing rule, brings down the card the attacker named,
// if the target has one; a wrong guess wastes the coins. Without the rule, the target
// picks which card falls.
func (s *State) siege(p string, a Action, now time.Time) error {
	s.Coins[p] -= SiegeCost
	if !s.Options.SiegeGuess {
		s.Pending.Guess = ""
		s.log(Event{Type: "siege", Player: p, Target: a.Target, OK: true})
		s.owe(a.Target, "siege")
		s.Next = "end"
		s.settle(now)
		return nil
	}
	s.Pending.Guess = a.Guess
	i := s.holds(a.Target, a.Guess)
	s.log(Event{Type: "siege", Player: p, Target: a.Target, Role: a.Guess, OK: i >= 0})
	if i >= 0 {
		s.count(p, func(t *Tally) { t.Sieges++ })
		s.reveal(a.Target, i, "siege")
	}
	if s.Phase != PhaseOver {
		s.endTurn(now)
	}
	return nil
}

// Waiting is who may still react in the current window.
func (s *State) Waiting() []string {
	pd := s.Pending
	if pd == nil {
		return nil
	}
	var who []string
	switch s.Phase {
	case PhaseChallenge:
		who = s.others(pd.Actor)
	case PhaseBlock:
		if pd.Kind == Aid {
			who = s.others(pd.Actor)
		} else if s.Alive(pd.Target) {
			who = []string{pd.Target}
		}
	case PhaseBlockChallenge:
		who = s.others(pd.Blocker)
	default:
		return nil
	}
	return slices.DeleteFunc(who, func(x string) bool { return pd.Passed[x] })
}

func (s *State) others(p string) []string {
	return slices.DeleteFunc(s.alivePlayers(), func(x string) bool { return x == p })
}

func (s *State) openWindow(phase string, now time.Time) {
	s.Pending.Passed = map[string]bool{}
	s.Pending.Deadline = time.Time{}
	if s.Options.ReactSeconds > 0 {
		s.Pending.Deadline = now.Add(time.Duration(s.Options.ReactSeconds) * time.Second)
	}
	s.enter(phase, now)
	if len(s.Waiting()) == 0 {
		s.closeWindow(now)
	}
}

// closeWindow moves on once nobody (else) wants to react.
func (s *State) closeWindow(now time.Time) {
	switch s.Phase {
	case PhaseChallenge:
		s.afterClaim(now)
	case PhaseBlock:
		s.resolveAction(now)
	case PhaseBlockChallenge:
		pd := s.Pending
		s.log(Event{Type: "blocked", Player: pd.Blocker, Target: pd.Actor, Kind: pd.Kind, Role: pd.BlockClaim})
		s.endTurn(now)
	}
}

// afterClaim runs once the action's character stood: the block window, or the action.
func (s *State) afterClaim(now time.Time) {
	pd := s.Pending
	if !s.Alive(pd.Actor) {
		s.endTurn(now)
		return
	}
	if _, ok := blockersOf[pd.Kind]; ok {
		s.openWindow(PhaseBlock, now)
		return
	}
	s.resolveAction(now)
}

func (s *State) resolveAction(now time.Time) {
	pd := s.Pending
	p := pd.Actor
	switch pd.Kind {
	case Aid:
		s.Coins[p] += 2
		s.log(Event{Type: "coins", Player: p, Kind: Aid, N: 2})
	case Tax:
		s.Coins[p] += 3
		s.log(Event{Type: "coins", Player: p, Kind: Tax, N: 3})
	case Steal:
		n := min(2, s.Coins[pd.Target])
		s.Coins[pd.Target] -= n
		s.Coins[p] += n
		s.log(Event{Type: "coins", Player: p, Target: pd.Target, Kind: Steal, N: n})
	case Ambush:
		if s.Alive(pd.Target) {
			s.owe(pd.Target, "ambush")
			s.Next = "end"
			s.settle(now)
			return
		}
	case Exchange:
		n := min(2, len(s.Deck))
		s.Drawn = slices.Clone(s.Deck[:n])
		s.Deck = slices.Clone(s.Deck[n:])
		s.enter(PhaseExchange, now)
		return
	}
	s.endTurn(now)
}

func (s *State) eligible(p string) bool { return slices.Contains(s.Waiting(), p) }

func (s *State) window() error {
	switch s.Phase {
	case PhaseChallenge, PhaseBlock, PhaseBlockChallenge:
		return nil
	}
	return ruleErr("Agora não há nada para responder.")
}

func (s *State) late(now time.Time) bool {
	d := s.Pending.Deadline
	return !d.IsZero() && !now.Before(d)
}

func (s *State) pass(p string, now time.Time) error {
	if err := s.window(); err != nil {
		return err
	}
	if !s.eligible(p) {
		return ruleErr("Você não precisa responder agora.")
	}
	s.Pending.Passed[p] = true
	if len(s.Waiting()) == 0 {
		s.closeWindow(now)
	}
	return nil
}

// resolve closes a window whose time ran out, as if everyone left had passed. Any
// player may ask for it (every phone does when its countdown ends).
func (s *State) resolve(now time.Time) error {
	if err := s.window(); err != nil {
		return err
	}
	if !s.late(now) {
		return ruleErr("Ainda dá tempo de responder.")
	}
	s.closeWindow(now)
	return nil
}

func (s *State) challenge(p string, now time.Time, rng *rand.Rand) error {
	if s.Phase != PhaseChallenge && s.Phase != PhaseBlockChallenge {
		return ruleErr("Agora não há o que duvidar.")
	}
	if !s.eligible(p) {
		return ruleErr("Você não pode duvidar agora.")
	}
	if s.late(now) {
		return ruleErr("Tarde demais: o tempo para duvidar acabou.")
	}
	pd := s.Pending
	claimant, role := pd.Actor, pd.Claim
	if s.Phase == PhaseBlockChallenge {
		claimant, role = pd.Blocker, pd.BlockClaim
	}
	i := s.holds(claimant, role)
	s.log(Event{Type: "challenge", Player: p, Target: claimant, Role: role, OK: i < 0})
	if i >= 0 {
		// The claim was true: the card goes back into the deck for a fresh one, so it
		// can't be tracked, and the doubter loses a card.
		s.Deck = append(s.Deck, s.Hands[claimant][i])
		shuffle(s.Deck, rng)
		s.Hands[claimant][i] = s.Deck[0]
		s.Deck = slices.Clone(s.Deck[1:])
		s.log(Event{Type: "proved", Player: claimant, Role: role})
		s.count(claimant, func(t *Tally) { t.Proved++ })
		s.owe(p, "challenge")
		if s.Phase == PhaseChallenge {
			s.Next = "claim"
		} else {
			s.Next = "blocked"
		}
	} else {
		s.count(p, func(t *Tally) { t.Caught++ })
		s.owe(claimant, "challenge")
		if s.Phase == PhaseChallenge {
			s.Next = "end" // caught bluffing: the action fails
		} else {
			s.Next = "resolve" // the block fails: the action happens
		}
	}
	s.settle(now)
	return nil
}

func (s *State) block(p string, claim Role, now time.Time) error {
	if s.Phase != PhaseBlock {
		return ruleErr("Agora não é hora de bloquear.")
	}
	if !s.eligible(p) {
		return ruleErr("Você não pode bloquear essa ação.")
	}
	if s.late(now) {
		return ruleErr("Tarde demais: o tempo para bloquear acabou.")
	}
	pd := s.Pending
	if !slices.Contains(blockersOf[pd.Kind], claim) {
		return ruleErr("Esse personagem não bloqueia essa ação.")
	}
	pd.Blocker, pd.BlockClaim = p, claim
	s.log(Event{Type: "block", Player: p, Target: pd.Actor, Kind: pd.Kind, Role: claim})
	s.count(p, func(t *Tally) { t.Claims++ })
	s.openWindow(PhaseBlockChallenge, now)
	return nil
}

// owe queues a card that p must give up.
func (s *State) owe(p, reason string) {
	s.Losses = append(s.Losses, Loss{Player: p, Reason: reason})
}

// settle collects the cards owed: a lord with one card left loses it at once; one
// with two picks. Once nobody owes anything, the turn goes on as s.Next says.
func (s *State) settle(now time.Time) {
	for len(s.Losses) > 0 && s.Phase != PhaseOver {
		l := s.Losses[0]
		switch s.Hidden(l.Player) {
		case 0:
			s.Losses = s.Losses[1:]
		case 1:
			s.Losses = s.Losses[1:]
			s.reveal(l.Player, s.holdsAny(l.Player), l.Reason)
		default:
			s.enter(PhaseLose, now)
			return
		}
	}
	s.Losses = []Loss{}
	if s.Phase == PhaseOver {
		return
	}
	next := s.Next
	s.Next = ""
	switch next {
	case "claim":
		s.afterClaim(now)
	case "resolve":
		s.resolveAction(now)
	case "blocked":
		s.Phase = PhaseBlockChallenge
		s.closeWindow(now)
	default:
		s.endTurn(now)
	}
}

func (s *State) holdsAny(p string) int {
	return slices.IndexFunc(s.Hands[p], func(c Card) bool { return !c.Lost })
}

// reveal brings down p's card at index i, for everyone to see.
func (s *State) reveal(p string, i int, reason string) {
	s.Hands[p][i].Lost = true
	s.log(Event{Type: "lose", Player: p, Role: s.Hands[p][i].Role, Kind: reason})
	if s.Alive(p) {
		return
	}
	s.Coins[p] = 0
	s.Out = append(s.Out, p)
	s.log(Event{Type: "out", Player: p})
	if alive := s.alivePlayers(); len(alive) == 1 {
		s.Winner = alive[0]
		s.Pending = nil
		s.Drawn = nil
		s.Losses = []Loss{}
		s.log(Event{Type: "win", Player: s.Winner})
		s.Phase = PhaseOver
	}
}

func (s *State) lose(p string, id int, now time.Time) error {
	if s.Phase != PhaseLose || len(s.Losses) == 0 || s.Losses[0].Player != p {
		return ruleErr("Você não precisa entregar uma carta agora.")
	}
	i := slices.IndexFunc(s.Hands[p], func(c Card) bool { return c.ID == id && !c.Lost })
	if i < 0 {
		return ruleErr("Escolha uma das suas cartas escondidas.")
	}
	reason := s.Losses[0].Reason
	s.Losses = s.Losses[1:]
	s.reveal(p, i, reason)
	s.settle(now)
	return nil
}

// keep ends the Herald's Diplomacy: of their standing cards plus the 2 drawn cards,
// they keep as many as they had standing; the rest go back into the deck.
func (s *State) keep(p string, ids []int, now time.Time, rng *rand.Rand) error {
	if s.Phase != PhaseExchange || s.Pending == nil || s.Pending.Actor != p {
		return ruleErr("Agora não é hora de trocar cartas.")
	}
	var pool []Card
	for _, c := range s.Hands[p] {
		if !c.Lost {
			pool = append(pool, c)
		}
	}
	n := len(pool)
	pool = append(pool, s.Drawn...)
	if len(ids) != n || hasDupInt(ids) {
		if n == 1 {
			return ruleErr("Escolha 1 carta para ficar.")
		}
		return ruleErr("Escolha 2 cartas diferentes para ficar.")
	}
	var kept, back []Card
	for _, c := range pool {
		if slices.Contains(ids, c.ID) {
			kept = append(kept, c)
		} else {
			back = append(back, c)
		}
	}
	if len(kept) != n {
		return ruleErr("Escolha entre as suas cartas e as que você comprou.")
	}
	hand := []Card{}
	for _, c := range s.Hands[p] {
		if c.Lost {
			hand = append(hand, c)
		}
	}
	s.Hands[p] = append(hand, kept...)
	s.Deck = append(s.Deck, back...)
	shuffle(s.Deck, rng)
	s.Drawn = nil
	s.log(Event{Type: "exchange", Player: p})
	s.endTurn(now)
	return nil
}

func hasDupInt(xs []int) bool {
	seen := map[int]bool{}
	for _, x := range xs {
		if seen[x] {
			return true
		}
		seen[x] = true
	}
	return false
}

// endTurn passes the turn to the next lord with a card standing.
func (s *State) endTurn(now time.Time) {
	if s.Phase == PhaseOver {
		return
	}
	s.Pending = nil
	s.Drawn = nil
	s.Next = ""
	for i := 1; i <= len(s.Players); i++ {
		j := (s.Turn + i) % len(s.Players)
		if s.Alive(s.Players[j]) {
			s.Turn = j
			break
		}
	}
	s.enter(PhaseTurn, now)
}
