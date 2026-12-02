// Package manaux is the rules engine of Banco Manaux, a property trading game set in
// Manaus. Players go around a 40-space board buying neighborhoods, boats and technology
// institutes, building on full groups and charging rent. The river changes the game
// every three rounds (cheia and vazante), and players who fall behind get ways back in:
// more money at the start space, a choice of cards, half rent to the leader, a tax that
// weighs on the rich and cards kept in hand to play at the right moment.
//
// The engine is pure: Setup deals a match, Apply validates and applies one action and
// ViewFor builds what one player may see. Every rule is tested in engine_test.go.
package manaux

import (
	"math/rand/v2"
	"slices"
	"sort"
	"time"
)

const (
	MinPlayers    = 2
	MaxPlayers    = 6
	DefaultRounds = 20
	keepEvents    = 60
)

// RoundChoices are the match lengths the host can pick.
var RoundChoices = []int{12, 20, 30}

// Phases.
const (
	PhasePick    = "pick"    // everyone picks a character
	PhaseRoll    = "roll"    // the current player rolls (or pays the fine, or plays a card)
	PhaseBuy     = "buy"     // the current player buys the space they landed on, sends it to auction or leaves it
	PhaseAuction = "auction" // everyone bids on the space
	PhaseCard    = "card"    // the current player picks one of two cards (bottom half of the ranking)
	PhaseDebt    = "debt"    // the current player owes more than they have
	PhaseDone    = "done"    // the current player is done moving; they manage and end the turn
	PhaseOver    = "over"
)

// Who receives a payment besides a player.
const (
	ToPot  = ""     // the Fundo do Igarapé: taxes, fines and card payments
	ToBank = "bank" // the bank: purchases, constructions and mortgages
)

// RuleError is a broken rule; its message is shown to players (Portuguese).
type RuleError struct{ Msg string }

func (e *RuleError) Error() string { return e.Msg }

func ruleErr(msg string) error { return &RuleError{Msg: msg} }

type Player struct {
	ID        string   `json:"id"`
	Char      string   `json:"char"`
	Cash      int      `json:"cash"`
	At        int      `json:"at"`
	InJail    bool     `json:"in_jail"`
	JailTries int      `json:"jail_tries"`
	Hand      []string `json:"hand"`
	Out       bool     `json:"out"`
	// Cofre is the money in the player's Cofrinho CDB; CofreLock is how many of their
	// turns it stays locked. Bet: they already played the Tigrinho this turn.
	Cofre     int  `json:"cofre"`
	CofreLock int  `json:"cofre_lock"`
	Bet       bool `json:"bet"`
}

// Auction sells a space nobody bought. Everyone bids; a pass is final.
type Auction struct {
	Space  int      `json:"space"`
	High   int      `json:"high"`
	Bidder string   `json:"bidder,omitempty"`
	Out    []string `json:"out"`
}

// Debt is what the current player owes and can't pay yet.
type Debt struct {
	To     string `json:"to"`
	Amount int    `json:"amount"`
	Reason string `json:"reason"`
	Then   string `json:"then,omitempty"` // "jailmove": move by the dice once paid
}

// Trade is an offer from one player to another: From gives GiveMoney and GiveSpaces
// and gets GetMoney and GetSpaces.
type Trade struct {
	From       string `json:"from"`
	To         string `json:"to"`
	GiveMoney  int    `json:"give_money"`
	GiveSpaces []int  `json:"give_spaces"`
	GetMoney   int    `json:"get_money"`
	GetSpaces  []int  `json:"get_spaces"`
	// Round is when it was proposed: a bot takes back an offer nobody answered for a
	// whole round.
	Round int `json:"round,omitempty"`
}

// Embargo: nobody pays rent on Group until By's next turn starts.
type Embargo struct {
	Group int    `json:"group"`
	By    string `json:"by"`
}

// Event is one line of the match's story.
type Event struct {
	Seq    int    `json:"seq"`
	Type   string `json:"type"`
	Player string `json:"player,omitempty"`
	Space  int    `json:"space"`
	Amount int    `json:"amount,omitempty"`
	To     string `json:"to,omitempty"`
	Card   string `json:"card,omitempty"`
	Dice   []int  `json:"dice,omitempty"`
	Text   string `json:"text,omitempty"`
	Stake  int    `json:"stake,omitempty"` // Tigrinho: the bet; withdraw: the fee; build: the cost; sell: the refund
	Trade  *Trade `json:"trade,omitempty"` // a trade that went through
}

type State struct {
	Players   []Player `json:"players"`
	Owner     []string `json:"owner"`
	Level     []int    `json:"level"`
	Mortgaged []bool   `json:"mortgaged"`
	// Invested is what was actually paid for the constructions on each space (they can
	// be built at half price), so worth and refunds follow it.
	Invested   []int               `json:"invested,omitempty"`
	Turn       int                 `json:"turn"`  // index in Players
	First      int                 `json:"first"` // who opens every round
	Phase      string              `json:"phase"`
	Round      int                 `json:"round"`
	MaxRounds  int                 `json:"max_rounds"`
	Dice       [2]int              `json:"dice"`
	Doubles    int                 `json:"doubles"`
	Again      bool                `json:"again"` // rolled doubles: rolls again after this landing
	Pending    int                 `json:"pending"`
	Auction    *Auction            `json:"auction,omitempty"`
	Choice     []string            `json:"choice,omitempty"`
	ChoiceDeck string              `json:"choice_deck,omitempty"`
	Debt       *Debt               `json:"debt,omitempty"`
	Trade      *Trade              `json:"trade,omitempty"`
	Decks      map[string][]string `json:"decks"`
	Pot        int                 `json:"pot"`
	RiverFlip  bool                `json:"river_flip"`
	// Inflation is the price index in percent (100 at the start; 0 in matches saved
	// before it existed, read as 100). See Infl and inflate.
	Inflation int `json:"inflation,omitempty"`
	// Asked is when (the round) each offer was last made, by who to whom for which
	// space (askKey), so a bot doesn't make the same offer again right away.
	Asked    map[string]int `json:"asked,omitempty"`
	Embargo  *Embargo       `json:"embargo,omitempty"`
	Discount bool           `json:"discount"`
	Winner   string         `json:"winner,omitempty"`
	Events   []Event        `json:"events"`
	Seq      int            `json:"seq"`
	Started  time.Time      `json:"started"`
}

// Action is what a player sends.
type Action struct {
	Type       string `json:"type"`
	Char       string `json:"char,omitempty"`
	Space      int    `json:"space,omitempty"`
	Amount     int    `json:"amount,omitempty"`
	Card       string `json:"card,omitempty"`
	Group      int    `json:"group,omitempty"`
	Index      int    `json:"index,omitempty"`
	To         string `json:"to,omitempty"`
	GiveMoney  int    `json:"give_money,omitempty"`
	GiveSpaces []int  `json:"give_spaces,omitempty"`
	GetMoney   int    `json:"get_money,omitempty"`
	GetSpaces  []int  `json:"get_spaces,omitempty"`
	// Over is the high bid the player saw when bidding; the bid is refused if someone
	// bid meanwhile.
	Over *int `json:"over,omitempty"`
}

// ---------- setup ----------

// Setup seats the players in the given order, draws who opens the rounds and shuffles
// the three decks. The match starts with everyone picking a character.
func Setup(players []string, rounds int, rng *rand.Rand, now time.Time) (*State, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, ruleErr("Banco Manaux é para 2 a 6 pessoas.")
	}
	if !slices.Contains(RoundChoices, rounds) {
		rounds = DefaultRounds
	}
	n := len(Board)
	s := &State{
		Owner: make([]string, n), Level: make([]int, n), Mortgaged: make([]bool, n), Invested: make([]int, n),
		Phase: PhasePick, Round: 1, MaxRounds: rounds, Pending: -1, Started: now,
		Decks: map[string][]string{}, Events: []Event{},
	}
	for _, p := range players {
		s.Players = append(s.Players, Player{ID: p, Cash: StartCash, Hand: []string{}})
	}
	s.First = rng.IntN(len(players))
	s.Turn = s.First
	for _, c := range Cards {
		s.Decks[c.Deck] = append(s.Decks[c.Deck], c.ID)
	}
	for _, d := range s.Decks {
		rng.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
	}
	return s, nil
}

// ---------- small helpers ----------

func (s *State) log(e Event) {
	s.Seq++
	e.Seq = s.Seq
	s.Events = append(s.Events, e)
	if len(s.Events) > keepEvents {
		s.Events = s.Events[len(s.Events)-keepEvents:]
	}
}

func (s *State) index(id string) int {
	for i := range s.Players {
		if s.Players[i].ID == id {
			return i
		}
	}
	return -1
}

func (s *State) player(id string) *Player {
	if i := s.index(id); i >= 0 {
		return &s.Players[i]
	}
	return nil
}

func (s *State) cur() *Player { return &s.Players[s.Turn] }

func (s *State) active() []string {
	var out []string
	for _, p := range s.Players {
		if !p.Out {
			out = append(out, p.ID)
		}
	}
	return out
}

func (s *State) isActive(id string) bool {
	p := s.player(id)
	return p != nil && !p.Out
}

// Cheia reports whether the river is high: rounds 1–3 cheia, 4–6 vazante, and so on.
// The "Chuva das três da tarde" card flips it.
func (s *State) Cheia() bool {
	return ((s.Round-1)/3)%2 == 0 != s.RiverFlip
}

// Worth is everything a player has: cash, the cofrinho, spaces at their price (half
// when mortgaged) and constructions at what they cost.
func (s *State) Worth(id string) int {
	p := s.player(id)
	if p == nil {
		return 0
	}
	w := p.Cash + p.Cofre
	for i, sp := range Board {
		if s.Owner[i] != id {
			continue
		}
		if s.Mortgaged[i] {
			w += sp.Price / 2
		} else {
			w += sp.Price
		}
		w += s.invested(i)
	}
	return w
}

// invested is what was paid for the constructions on space i.
func (s *State) invested(i int) int {
	if i < len(s.Invested) {
		return s.Invested[i]
	}
	// A match saved before Invested existed: everything was built at full price.
	if Board[i].Kind != KindProp {
		return 0
	}
	return s.Level[i] * Groups[Board[i].Group].Build
}

func (s *State) addInvested(i, v int) {
	if len(s.Invested) < len(Board) {
		inv := make([]int, len(Board))
		for j := range Board {
			if Board[j].Kind == KindProp {
				inv[j] = s.Level[j] * Groups[Board[j].Group].Build
			}
		}
		s.Invested = inv
	}
	s.Invested[i] += v
}

// Raisable is the most money p could have right now to pay a debt: cash, the cofrinho
// (less the fee when it is locked), every construction sold and every space mortgaged.
func (s *State) Raisable(p *Player) int {
	total := p.Cash + p.Cofre
	if p.CofreLock > 0 {
		total -= EarlyFee(p.Cofre)
	}
	for i := range Board {
		if s.Owner[i] != p.ID {
			continue
		}
		inv := s.invested(i)
		for l := s.Level[i]; l > 0; l-- {
			part := inv / l
			total += part / 2
			inv -= part
		}
		if !s.Mortgaged[i] {
			total += Board[i].Price / 2
		}
	}
	return total
}

// SellRefund is what selling one construction on space i gives back: half of what it cost.
func (s *State) SellRefund(i int) int {
	if s.Level[i] == 0 {
		return 0
	}
	return s.invested(i) / s.Level[i] / 2
}

// Ranking is the active players, richest first (ties: more cash, then seat order).
func (s *State) Ranking() []string {
	r := s.active()
	worth := map[string]int{}
	for _, id := range r {
		worth[id] = s.Worth(id)
	}
	sort.SliceStable(r, func(a, b int) bool {
		if worth[r[a]] != worth[r[b]] {
			return worth[r[a]] > worth[r[b]]
		}
		return s.player(r[a]).Cash > s.player(r[b]).Cash
	})
	return r
}

// Rank is 1 for the richest active player.
func (s *State) Rank(id string) int {
	return slices.Index(s.Ranking(), id) + 1
}

// Behind reports whether a player is in the bottom half of the ranking: at least half
// of all players (rounded up) are strictly richer. With 2 or 3 players that is
// only the last one, with 4 or 5 the last two, with 6 the last three. Ties don't count,
// so nobody is behind at the start.
func (s *State) Behind(id string) bool {
	act := s.active()
	if !slices.Contains(act, id) || len(act) < 2 {
		return false
	}
	mine := s.Worth(id)
	richer := 0
	for _, o := range act {
		if o != id && s.Worth(o) > mine {
			richer++
		}
	}
	return richer >= (len(act)+1)/2
}

// leader is the richest active player, when nobody ties with them.
func (s *State) leader() string {
	r := s.Ranking()
	if len(r) == 0 || (len(r) > 1 && s.Worth(r[0]) == s.Worth(r[1])) {
		return ""
	}
	return r[0]
}

// last is the poorest active player, when nobody ties with them.
func (s *State) last() string {
	r := s.Ranking()
	n := len(r)
	if n < 2 || s.Worth(r[n-1]) == s.Worth(r[n-2]) {
		return ""
	}
	return r[n-1]
}

// OwnsGroup reports whether id owns every neighborhood of group g.
func (s *State) OwnsGroup(id string, g int) bool {
	if id == "" {
		return false
	}
	for i, sp := range Board {
		if sp.Kind == KindProp && sp.Group == g && s.Owner[i] != id {
			return false
		}
	}
	return true
}

func (s *State) completeGroups(id string) int {
	n := 0
	for g := range Groups {
		if s.OwnsGroup(id, g) {
			n++
		}
	}
	return n
}

func (s *State) groupSpaces(g int) []int {
	var out []int
	for i, sp := range Board {
		if sp.Kind == KindProp && sp.Group == g {
			out = append(out, i)
		}
	}
	return out
}

func (s *State) groupBuilt(g int) bool {
	for _, i := range s.groupSpaces(g) {
		if s.Level[i] > 0 {
			return true
		}
	}
	return false
}

func (s *State) countKind(id, kind string) int {
	n := 0
	for i, sp := range Board {
		if sp.Kind == kind && s.Owner[i] == id {
			n++
		}
	}
	return n
}

// roundUpK rounds up to a thousand reais.
func roundUpK(n int) int { return (n + K - 1) / K * K }

// Infl is the price index in percent: 100 at the start, up InflationStep percent every
// InflationEvery rounds.
func (s *State) Infl() int {
	if s.Inflation == 0 {
		return 100
	}
	return s.Inflation
}

// inflate corrects a rent or a card's money by the index, to the nearest R$ 1 mil.
func (s *State) inflate(v int) int {
	return (v*s.Infl()/100 + K/2) / K * K
}

// UnmortgageCost is half the price plus 10%.
func UnmortgageCost(i int) int {
	m := Board[i].Price / 2
	return m + roundUpK(m/10)
}

// BuildCost is what one construction step costs now (half with a discount).
func (s *State) BuildCost(i int) int {
	c := Groups[Board[i].Group].Build
	if s.Discount {
		c /= 2
	}
	return c
}

// Tax is the IPTU: 10% of everything the player has, rounded up to R$ 1 mil.
func (s *State) Tax(id string) int {
	return max(10*K, roundUpK(s.Worth(id)*TaxPercent/100))
}

// Rent is what payer owes for landing on space i with that dice total. Embargo,
// mortgage, the river and the half rent from the last player to the leader all count.
func (s *State) Rent(i int, payer string, dice int) int {
	sp := Board[i]
	owner := s.Owner[i]
	if owner == "" || owner == payer || s.Mortgaged[i] {
		return 0
	}
	r := 0
	switch sp.Kind {
	case KindProp:
		if s.Embargo != nil && s.Embargo.Group == sp.Group {
			return 0
		}
		r = s.inflate(sp.Rent[s.Level[i]])
		if s.Level[i] == 0 && s.OwnsGroup(owner, sp.Group) {
			r *= 2
		}
		if sp.River {
			if s.Cheia() {
				r /= 2
			} else {
				r *= 2
			}
		}
	case KindBoat:
		r = s.inflate(BoatRent[s.countKind(owner, KindBoat)])
		if sp.River {
			if s.Cheia() {
				r *= 2
			} else {
				r /= 2
			}
		}
	case KindInst:
		mult := 4
		if s.countKind(owner, KindInst) == 2 {
			mult = 10
		}
		r = dice * s.inflate(mult*K)
	}
	if s.social(payer, owner) {
		r /= 2
	}
	return r
}

// social reports whether payer pays half rent to owner: the last player pays the
// leader only half (the "aluguel social").
func (s *State) social(payer, owner string) bool {
	return payer != "" && owner != "" && payer == s.last() && owner == s.leader()
}

// rentReason names a rent in the log, saying when it was halved.
func (s *State) rentReason(what, payer, owner string) string {
	if s.social(payer, owner) {
		return what + " (aluguel social: metade)"
	}
	return what
}

// ---------- money ----------

func (s *State) credit(to string, amount int) {
	switch to {
	case ToPot:
		s.Pot += amount
	case ToBank:
	default:
		if p := s.player(to); p != nil {
			p.Cash += amount
		}
	}
}

func (s *State) transfer(p *Player, to string, amount int, reason string) {
	p.Cash -= amount
	s.credit(to, amount)
	s.log(Event{Type: "pay", Player: p.ID, To: to, Amount: amount, Text: reason, Space: p.At})
}

// charge makes the current player pay. When they can't, the match waits in the debt
// phase until they raise the money or go bankrupt; it reports whether it was paid.
func (s *State) charge(amount int, to, reason, then string) bool {
	p := s.cur()
	if amount <= 0 {
		return true
	}
	if p.Cash >= amount {
		s.transfer(p, to, amount, reason)
		return true
	}
	s.Debt = &Debt{To: to, Amount: amount, Reason: reason, Then: then}
	s.Phase = PhaseDebt
	s.log(Event{Type: "debt", Player: p.ID, To: to, Amount: amount, Text: reason, Space: p.At})
	return false
}

// gain pays the current player from the bank.
func (s *State) gain(amount int, reason string) {
	p := s.cur()
	p.Cash += amount
	s.log(Event{Type: "gain", Player: p.ID, Amount: amount, Text: reason, Space: p.At})
}

// collectFromEach makes every other active player pay the current one (what they can).
func (s *State) collectFromEach(amount int, reason string) {
	me := s.cur()
	for i := range s.Players {
		o := &s.Players[i]
		if o.Out || o.ID == me.ID {
			continue
		}
		v := min(amount, o.Cash)
		o.Cash -= v
		me.Cash += v
		s.log(Event{Type: "pay", Player: o.ID, To: me.ID, Amount: v, Text: reason, Space: me.At})
	}
}

// ---------- turns ----------

func (s *State) beginTurn() {
	s.Doubles = 0
	s.Again = false
	s.Discount = false
	s.Pending = -1
	if s.Embargo != nil && s.Embargo.By == s.cur().ID {
		s.Embargo = nil
	}
	s.Phase = PhaseRoll
	s.cur().Bet = false
	s.log(Event{Type: "turn", Player: s.cur().ID, Space: s.cur().At})
	s.growCofre(s.cur())
}

// nextTurn passes to the next active player; going past the player who opens the
// rounds starts a new round, and the last round ending finishes the match.
func (s *State) nextTurn() {
	n := len(s.Players)
	crossed := false
	next := -1
	for k := 1; k <= n; k++ {
		j := (s.Turn + k) % n
		if j == s.First {
			crossed = true
		}
		if !s.Players[j].Out {
			next = j
			break
		}
	}
	if next < 0 || len(s.active()) <= 1 {
		s.finish("last")
		return
	}
	wasRiver := s.Cheia()
	if crossed {
		s.Round++
		if s.Round > s.MaxRounds {
			s.Round = s.MaxRounds
			s.finish("rounds")
			return
		}
		if s.Cheia() != wasRiver {
			s.log(Event{Type: "river", Text: riverName(s.Cheia())})
		}
		if (s.Round-1)%InflationEvery == 0 {
			s.Inflation = s.Infl() * (100 + InflationStep) / 100
			s.log(Event{Type: "inflation", Amount: s.Inflation})
		}
	}
	s.Turn = next
	s.beginTurn()
}

func riverName(cheia bool) string {
	if cheia {
		return "cheia"
	}
	return "vazante"
}

// Finish ends the match now, the host's call: whoever is worth the most wins, as when
// the rounds run out.
func Finish(s *State) error {
	switch s.Phase {
	case PhaseOver:
		return ruleErr("A partida já acabou.")
	case PhasePick:
		return ruleErr("Ninguém jogou ainda: para parar agora, cancele a partida.")
	}
	s.finish("host")
	return nil
}

func (s *State) finish(reason string) {
	s.Phase = PhaseOver
	s.Auction = nil
	s.Debt = nil
	s.Trade = nil
	s.Winner = s.Ranking()[0]
	s.log(Event{Type: "over", Player: s.Winner, Text: reason, Amount: s.Worth(s.Winner)})
}

// afterLanding ends the movement part of a turn: a double rolls again, anything else
// leaves the player to manage and end the turn.
func (s *State) afterLanding() {
	if s.Phase == PhaseOver {
		return
	}
	s.Pending = -1
	if s.Again && !s.cur().InJail {
		s.Again = false
		s.Phase = PhaseRoll
		return
	}
	s.Again = false
	s.Phase = PhaseDone
}

func (s *State) sendToJail() {
	p := s.cur()
	p.At = SpaceJail
	p.InJail = true
	p.JailTries = 0
	s.Again = false
	s.Doubles = 0
	s.log(Event{Type: "jail", Player: p.ID, Space: SpaceJail})
}

func (s *State) passStart(p *Player) {
	amount := PassStart
	if s.Behind(p.ID) {
		amount = PassStartUp
	}
	p.Cash += amount
	s.log(Event{Type: "start", Player: p.ID, Amount: amount, Space: SpaceStart})
}

// move walks the current player forward and resolves the space they land on.
func (s *State) move(steps, dice int) {
	p := s.cur()
	from := p.At
	p.At = (p.At + steps) % len(Board)
	s.log(Event{Type: "move", Player: p.ID, Space: p.At, Amount: steps})
	if steps > 0 && p.At < from {
		s.passStart(p)
	}
	s.land(dice)
}

func (s *State) moveTo(target, dice int) {
	s.move((target-s.cur().At+len(Board))%len(Board), dice)
}

// land resolves the space the current player is on.
func (s *State) land(dice int) {
	p := s.cur()
	i := p.At
	sp := Board[i]
	s.log(Event{Type: "land", Player: p.ID, Space: i})
	switch sp.Kind {
	case KindProp, KindBoat, KindInst:
		owner := s.Owner[i]
		if owner == "" {
			s.Pending = i
			s.Phase = PhaseBuy
			return
		}
		if owner != p.ID {
			if r := s.Rent(i, p.ID, dice); r > 0 && !s.charge(r, owner, s.rentReason("Aluguel", p.ID, owner), "") {
				return
			}
		}
	case KindCard:
		s.draw(sp.Deck, dice)
		return
	case KindTax:
		if !s.charge(s.Tax(p.ID), ToPot, "IPTU", "") {
			return
		}
	case KindPot:
		if s.Pot > 0 {
			p.Cash += s.Pot
			s.log(Event{Type: "pot", Player: p.ID, Amount: s.Pot, Space: i})
			s.Pot = 0
		}
	case KindGoJail:
		s.sendToJail()
	case KindFree:
		s.Discount = true
		s.log(Event{Type: "zf", Player: p.ID, Space: i})
		if s.completeGroups(p.ID) == 0 {
			s.gain(ZFIncentive, "Incentivo da Zona Franca")
		}
	}
	s.afterLanding()
}

// ---------- cards ----------

// draw takes a card for the current player; a player in the bottom half of the
// ranking sees two and keeps one.
func (s *State) draw(deck string, dice int) {
	d := s.Decks[deck]
	if len(d) == 0 {
		s.afterLanding()
		return
	}
	if s.Behind(s.cur().ID) && len(d) >= 2 {
		s.Choice = []string{d[0], d[1]}
		s.ChoiceDeck = deck
		s.Decks[deck] = slices.Clone(d[2:])
		s.Phase = PhaseCard
		s.log(Event{Type: "choice", Player: s.cur().ID, Text: deck, Space: s.cur().At})
		return
	}
	s.Decks[deck] = slices.Clone(d[1:])
	s.useCard(d[0], dice)
}

func (s *State) useCard(id string, dice int) {
	c, _ := cardByID(id)
	p := s.cur()
	s.log(Event{Type: "card", Player: p.ID, Card: id, Text: c.Deck, Space: p.At})
	if c.Deck == DeckEdital {
		// Lei de Informática: institute owners get R$ 50 per institute.
		for i, sp := range Board {
			if sp.Kind == KindInst && s.Owner[i] != "" && !s.Mortgaged[i] {
				if o := s.player(s.Owner[i]); o != nil && !o.Out {
					bonus := s.inflate(EditalBonus)
					o.Cash += bonus
					s.log(Event{Type: "lei", Player: o.ID, Amount: bonus, Space: i})
				}
			}
		}
	}
	if c.Keep {
		p.Hand = append(p.Hand, id)
		s.afterLanding()
		return
	}
	s.Decks[c.Deck] = append(s.Decks[c.Deck], id)
	s.cardEffect(id, dice)
}

func (s *State) payCard(amount int, reason string) {
	if s.charge(amount, ToPot, reason, "") {
		s.afterLanding()
	}
}

func (s *State) cardEffect(id string, dice int) {
	p := s.cur()
	c, _ := cardByID(id)
	switch id {
	case "atraso":
		p.At = (p.At + len(Board) - 3) % len(Board)
		s.log(Event{Type: "move", Player: p.ID, Space: p.At, Amount: -3})
		s.land(dice)
	case "carona":
		s.moveTo(SpaceStart, dice)
	case "onibus":
		s.sendToJail()
		s.afterLanding()
	case "parintins":
		s.payCard(s.inflate(100*K), c.Title)
	case "show":
		s.moveTo(37, dice)
	case "aeroporto":
		s.moveTo(35, dice)
	case "chuva":
		s.RiverFlip = !s.RiverFlip
		s.log(Event{Type: "river", Player: p.ID, Text: riverName(s.Cheia())})
		s.afterLanding()
	case "reforma":
		n := 0
		for i := range Board {
			if s.Owner[i] == p.ID {
				n += s.Level[i]
			}
		}
		s.payCard(s.inflate(30*K)*n, c.Title)
	case "cupuacu":
		s.gain(s.inflate(100*K), c.Title)
		s.afterLanding()
	case "tambaqui":
		s.gain(s.inflate(50*K), c.Title)
		s.afterLanding()
	case "aniversario":
		s.collectFromEach(s.inflate(20*K), c.Title)
		s.afterLanding()
	case "luz":
		s.payCard(s.inflate(80*K), c.Title)
	case "rifa":
		s.gain(s.inflate(150*K), c.Title)
		s.afterLanding()
	case "mutirao":
		poorest := ""
		for _, q := range s.Players {
			if !q.Out && (poorest == "" || q.Cash < s.player(poorest).Cash) {
				poorest = q.ID
			}
		}
		to := s.player(poorest)
		for i := range s.Players {
			o := &s.Players[i]
			if o.Out || o.ID == poorest {
				continue
			}
			v := min(s.inflate(20*K), o.Cash)
			o.Cash -= v
			to.Cash += v
			s.log(Event{Type: "pay", Player: o.ID, To: poorest, Amount: v, Text: c.Title, Space: p.At})
		}
		s.afterLanding()
	case "acai":
		s.payCard(s.inflate(30*K), c.Title)
	case "devolucao":
		s.gain(s.inflate(60*K), c.Title)
		s.afterLanding()
	case "vaquinha":
		s.collectFromEach(s.inflate(10*K), c.Title)
		s.afterLanding()
	case "projeto":
		s.gain(s.inflate(150*K), c.Title)
		s.afterLanding()
	case "bolsa":
		s.gain(s.inflate(100*K), c.Title)
		s.afterLanding()
	case "hackathon":
		if s.Behind(p.ID) {
			s.gain(s.inflate(200*K), c.Title)
		} else {
			s.gain(s.inflate(50*K), c.Title)
		}
		s.afterLanding()
	case "startup":
		s.payCard(s.inflate(100*K), c.Title)
	case "patente":
		s.collectFromEach(s.inflate(20*K), c.Title)
		s.afterLanding()
	case "visita":
		target := 12
		if p.At >= 12 && p.At < 28 {
			target = 28
		}
		steps := (target - p.At + len(Board)) % len(Board)
		from := p.At
		p.At = target
		s.log(Event{Type: "move", Player: p.ID, Space: target, Amount: steps})
		if p.At < from {
			s.passStart(p)
		}
		s.log(Event{Type: "land", Player: p.ID, Space: target})
		owner := s.Owner[target]
		switch {
		case owner == "":
			s.Pending = target
			s.Phase = PhaseBuy
		case owner != p.ID && !s.Mortgaged[target]:
			amount := dice * s.inflate(10*K)
			if s.social(p.ID, owner) {
				amount /= 2
			}
			if s.charge(amount, owner, s.rentReason("Visita técnica", p.ID, owner), "") {
				s.afterLanding()
			}
		default:
			s.afterLanding()
		}
	case "auditoria":
		s.payCard(s.inflate(50*K)*s.completeGroups(p.ID), c.Title)
	case "contrato":
		s.gain(s.inflate(75*K), c.Title)
		s.afterLanding()
	case "incubadora":
		if s.completeGroups(p.ID) == 0 {
			s.gain(s.inflate(150*K), c.Title)
		} else {
			s.gain(s.inflate(25*K), c.Title)
		}
		s.afterLanding()
	default:
		s.afterLanding()
	}
}

func (s *State) dropFromHand(p *Player, id string) bool {
	k := slices.Index(p.Hand, id)
	if k < 0 {
		return false
	}
	p.Hand = slices.Delete(p.Hand, k, k+1)
	c, _ := cardByID(id)
	s.Decks[c.Deck] = append(s.Decks[c.Deck], id)
	return true
}

// ---------- bankruptcy ----------

// bankrupt takes a player out: constructions go back to the bank at half price, then
// all their money and spaces go to whoever they owed (or back to the bank).
func (s *State) bankrupt(p *Player, to string) {
	p.Cash += p.Cofre
	p.Cofre, p.CofreLock = 0, 0
	for i, sp := range Board {
		if s.Owner[i] == p.ID && sp.Kind == KindProp && s.Level[i] > 0 {
			p.Cash += s.invested(i) / 2
			s.addInvested(i, -s.invested(i))
			s.Level[i] = 0
		}
	}
	if s.Embargo != nil && s.Embargo.By == p.ID {
		s.Embargo = nil
	}
	creditor := s.player(to)
	if creditor != nil && creditor.Out {
		creditor = nil
	}
	if creditor != nil {
		creditor.Cash += p.Cash
	} else {
		s.Pot += p.Cash
	}
	for i := range Board {
		if s.Owner[i] != p.ID {
			continue
		}
		if creditor != nil {
			s.Owner[i] = creditor.ID
		} else {
			s.Owner[i] = ""
			s.Mortgaged[i] = false
		}
	}
	for _, id := range slices.Clone(p.Hand) {
		s.dropFromHand(p, id)
	}
	p.Cash = 0
	p.Out = true
	p.InJail = false
	if s.Trade != nil && (s.Trade.From == p.ID || s.Trade.To == p.ID) {
		s.Trade = nil
	}
	s.log(Event{Type: "bankrupt", Player: p.ID, To: to, Space: p.At})
}

// ---------- trades ----------

func (s *State) checkTrade(t *Trade) error {
	from, to := s.player(t.From), s.player(t.To)
	if from == nil || to == nil || from.Out || to.Out || t.From == t.To {
		return ruleErr("Escolha outro jogador que ainda está na partida.")
	}
	if t.GiveMoney < 0 || t.GetMoney < 0 {
		return ruleErr("Valor inválido.")
	}
	if t.GiveMoney > from.Cash {
		return ruleErr("Quem propôs não tem esse dinheiro.")
	}
	if t.GetMoney > to.Cash {
		return ruleErr("Esse jogador não tem esse dinheiro.")
	}
	if t.GiveMoney == 0 && t.GetMoney == 0 && len(t.GiveSpaces) == 0 && len(t.GetSpaces) == 0 {
		return ruleErr("A proposta está vazia.")
	}
	// Whoever is winning an auction keeps the money for the bid.
	if au := s.Auction; au != nil && au.Bidder != "" {
		if (au.Bidder == t.From && from.Cash-t.GiveMoney+t.GetMoney < au.High) || (au.Bidder == t.To && to.Cash-t.GetMoney+t.GiveMoney < au.High) {
			return ruleErr("Quem está ganhando o leilão precisa guardar o dinheiro do lance.")
		}
	}
	// Someone in debt only trades to raise money: they give no money and get at least
	// half the price of each space they hand over.
	if s.Phase == PhaseDebt && s.Debt != nil {
		debtor := s.Players[s.Turn].ID
		var gives []int
		var gets, pays int
		switch debtor {
		case t.From:
			gives, gets, pays = t.GiveSpaces, t.GetMoney, t.GiveMoney
		case t.To:
			gives, gets, pays = t.GetSpaces, t.GiveMoney, t.GetMoney
		}
		if debtor == t.From || debtor == t.To {
			// Half the price of each space, or nothing for a mortgaged one (it is worth
			// that little to whoever takes it), but always some money.
			least := 0
			for _, i := range gives {
				if i >= 0 && i < len(Board) && !s.Mortgaged[i] {
					least += Board[i].Price / 2
				}
			}
			if pays > 0 || gets < least || (len(gives) > 0 && gets == 0) {
				return ruleErr("Quem está devendo só negocia para levantar dinheiro: não dá dinheiro e recebe pelo menos " + Reais(max(least, K)) + ".")
			}
		}
	}
	seen := map[int]bool{}
	check := func(spaces []int, owner, whose string) error {
		for _, i := range spaces {
			if i < 0 || i >= len(Board) || seen[i] {
				return ruleErr("Espaço inválido na proposta.")
			}
			seen[i] = true
			if s.Owner[i] != owner {
				return ruleErr(Board[i].Name + " não é " + whose + ".")
			}
			if Board[i].Kind == KindProp && s.groupBuilt(Board[i].Group) {
				return ruleErr("Venda as construções do grupo de " + Board[i].Name + " antes de negociar.")
			}
		}
		return nil
	}
	if err := check(t.GiveSpaces, t.From, "de quem está propondo"); err != nil {
		return err
	}
	return check(t.GetSpaces, t.To, "de quem recebe a proposta")
}

func (s *State) doTrade(t *Trade) {
	from, to := s.player(t.From), s.player(t.To)
	from.Cash += t.GetMoney - t.GiveMoney
	to.Cash += t.GiveMoney - t.GetMoney
	for _, i := range t.GiveSpaces {
		s.Owner[i] = t.To
	}
	for _, i := range t.GetSpaces {
		s.Owner[i] = t.From
	}
	done := *t
	s.log(Event{Type: "trade", Player: t.From, To: t.To, Space: -1, Trade: &done})
}

// ---------- apply ----------

// Apply validates and applies one action by player id.
func Apply(s *State, id string, a Action, rng *rand.Rand) error {
	if s.Phase == PhaseOver {
		return ruleErr("A partida acabou.")
	}
	me := s.player(id)
	if me == nil {
		return ruleErr("Você não está nesta partida.")
	}
	if me.Out {
		return ruleErr("Você faliu e está só assistindo.")
	}
	mine := s.Players[s.Turn].ID == id

	switch a.Type {
	case "pick":
		if s.Phase != PhasePick {
			return ruleErr("Os personagens já foram escolhidos.")
		}
		if !slices.Contains(Characters, a.Char) {
			return ruleErr("Personagem desconhecido.")
		}
		for _, p := range s.Players {
			if p.Char == a.Char && p.ID != id {
				return ruleErr("Alguém já escolheu esse personagem.")
			}
		}
		me.Char = a.Char
		for _, p := range s.Players {
			if p.Char == "" {
				return nil
			}
		}
		s.log(Event{Type: "begin", Player: s.cur().ID, Space: SpaceStart})
		s.beginTurn()
		return nil

	case "offer":
		if s.Phase == PhasePick {
			return ruleErr("Espere todo mundo escolher o personagem.")
		}
		if s.Trade != nil {
			return ruleErr("Já tem uma proposta de troca em andamento.")
		}
		t := &Trade{From: id, To: a.To, GiveMoney: a.GiveMoney, GiveSpaces: slices.Clone(a.GiveSpaces), GetMoney: a.GetMoney, GetSpaces: slices.Clone(a.GetSpaces), Round: s.Round}
		if t.GiveSpaces == nil {
			t.GiveSpaces = []int{}
		}
		if t.GetSpaces == nil {
			t.GetSpaces = []int{}
		}
		if err := s.checkTrade(t); err != nil {
			return err
		}
		s.Trade = t
		if len(t.GetSpaces) > 0 {
			if s.Asked == nil {
				s.Asked = map[string]int{}
			}
			s.Asked[askKey(id, a.To, t.GetSpaces[0])] = s.Round
		}
		s.log(Event{Type: "offer", Player: id, To: a.To, Space: -1})
		return nil
	case "accept", "reject", "cancel":
		t := s.Trade
		if t == nil {
			return ruleErr("Não há proposta de troca.")
		}
		if a.Type == "cancel" {
			if t.From != id {
				return ruleErr("Só quem propôs pode cancelar.")
			}
			s.Trade = nil
			return nil
		}
		if t.To != id {
			return ruleErr("A proposta não é para você.")
		}
		if a.Type == "reject" {
			s.Trade = nil
			s.log(Event{Type: "reject", Player: id, To: t.From, Space: -1})
			return nil
		}
		if err := s.checkTrade(t); err != nil {
			return err
		}
		s.doTrade(t)
		s.Trade = nil
		return nil

	case "bid", "pass":
		if s.Phase != PhaseAuction || s.Auction == nil {
			return ruleErr("Não há leilão agora.")
		}
		au := s.Auction
		if slices.Contains(au.Out, id) {
			return ruleErr("Você já saiu deste leilão.")
		}
		if a.Type == "pass" {
			if au.Bidder == id {
				return ruleErr("Você está ganhando o leilão.")
			}
			au.Out = append(au.Out, id)
			s.log(Event{Type: "auction_pass", Player: id, Space: au.Space})
		} else {
			if a.Over != nil && *a.Over != au.High {
				return ruleErr("Alguém cobriu antes: o lance agora é " + Reais(au.High) + ".")
			}
			least := max(MinBid, au.High+MinBid)
			if a.Amount < least {
				return ruleErr("O lance mínimo agora é " + Reais(least) + ".")
			}
			if a.Amount > me.Cash {
				return ruleErr("Você não tem esse dinheiro.")
			}
			au.High, au.Bidder = a.Amount, id
			s.log(Event{Type: "bid", Player: id, Amount: a.Amount, Space: au.Space})
		}
		s.settleAuction()
		return nil
	}

	// Everything else belongs to the player whose turn it is.
	if s.Phase == PhasePick {
		return ruleErr("Espere todo mundo escolher o personagem.")
	}
	if !mine {
		return ruleErr("Não é a sua vez.")
	}
	switch a.Type {
	case "roll":
		if s.Phase != PhaseRoll {
			return ruleErr("Agora não é hora de jogar os dados.")
		}
		d1, d2 := rng.IntN(6)+1, rng.IntN(6)+1
		s.Dice = [2]int{d1, d2}
		sum, dbl := d1+d2, d1 == d2
		s.log(Event{Type: "roll", Player: id, Dice: []int{d1, d2}, Space: me.At})
		if me.InJail {
			if dbl {
				me.InJail, me.JailTries = false, 0
				s.log(Event{Type: "free", Player: id, Space: SpaceJail})
				s.Again = false
				s.move(sum, sum)
				return nil
			}
			me.JailTries++
			if me.JailTries >= 3 {
				me.InJail, me.JailTries = false, 0
				if s.charge(JailFine, ToPot, "Saída da Djalma Batista", "jailmove") {
					s.move(sum, sum)
				}
				return nil
			}
			s.Phase = PhaseDone
			return nil
		}
		if dbl {
			s.Doubles++
			if s.Doubles == 3 {
				s.sendToJail()
				s.Phase = PhaseDone
				return nil
			}
			s.Again = true
		}
		s.move(sum, sum)
		return nil
	case "bet":
		return s.bet(me, a.Amount, rng)
	case "deposit":
		return s.deposit(me, a.Amount)
	case "withdraw":
		return s.withdraw(me, a.Amount)
	case "pay_jail":
		if s.Phase != PhaseRoll || !me.InJail {
			return ruleErr("Você não está na Djalma Batista.")
		}
		if me.Cash < JailFine {
			return ruleErr("Você não tem " + Reais(JailFine) + ".")
		}
		s.transfer(me, ToPot, JailFine, "Saída da Djalma Batista")
		me.InJail, me.JailTries = false, 0
		return nil
	case "buy":
		if s.Phase != PhaseBuy {
			return ruleErr("Não há nada para comprar agora.")
		}
		i := s.Pending
		if me.Cash < Board[i].Price {
			return ruleErr("Você não tem dinheiro para comprar. Mande para leilão.")
		}
		me.Cash -= Board[i].Price
		s.Owner[i] = id
		s.log(Event{Type: "buy", Player: id, Space: i, Amount: Board[i].Price})
		s.afterLanding()
		return nil
	case "skip":
		// Neither buy nor auction: the space stays with the bank for whoever lands next.
		if s.Phase != PhaseBuy {
			return ruleErr("Não há nada para deixar de comprar agora.")
		}
		s.log(Event{Type: "skip", Player: id, Space: s.Pending})
		s.afterLanding()
		return nil
	case "decline":
		if s.Phase != PhaseBuy {
			return ruleErr("Não há nada para leiloar agora.")
		}
		s.Auction = &Auction{Space: s.Pending, Out: []string{}}
		s.Phase = PhaseAuction
		s.log(Event{Type: "auction", Player: id, Space: s.Pending})
		return nil
	case "choose":
		if s.Phase != PhaseCard || len(s.Choice) != 2 || a.Index < 0 || a.Index > 1 {
			return ruleErr("Escolha uma das duas cartas.")
		}
		pick, other := s.Choice[a.Index], s.Choice[1-a.Index]
		s.Decks[s.ChoiceDeck] = append(s.Decks[s.ChoiceDeck], other)
		s.Choice, s.ChoiceDeck = nil, ""
		s.useCard(pick, s.Dice[0]+s.Dice[1])
		return nil
	case "pay":
		if s.Phase != PhaseDebt || s.Debt == nil {
			return ruleErr("Você não deve nada agora.")
		}
		d := s.Debt
		if me.Cash < d.Amount {
			return ruleErr("Ainda falta dinheiro: resgate o cofrinho, venda construções, hipoteque ou negocie.")
		}
		s.Debt = nil
		s.transfer(me, d.To, d.Amount, d.Reason)
		if d.Then == "jailmove" {
			s.move(s.Dice[0]+s.Dice[1], s.Dice[0]+s.Dice[1])
		} else {
			s.afterLanding()
		}
		return nil
	case "bankrupt":
		if s.Phase != PhaseDebt || s.Debt == nil {
			return ruleErr("Você só pode falir quando não consegue pagar uma dívida.")
		}
		if s.Raisable(me) >= s.Debt.Amount {
			return ruleErr("Ainda dá para pagar: resgate o cofrinho, venda construções ou hipoteque.")
		}
		to := s.Debt.To
		s.Debt = nil
		s.bankrupt(me, to)
		s.nextTurn()
		return nil
	case "end":
		if s.Phase == PhaseDebt {
			return ruleErr("Pague a dívida antes de encerrar a vez.")
		}
		if s.Phase != PhaseDone {
			return ruleErr("Você ainda não terminou a jogada.")
		}
		s.nextTurn()
		return nil
	case "build", "sell", "mortgage", "unmortgage":
		return s.manage(me, a)
	case "play":
		return s.play(me, a)
	}
	return ruleErr("Ação desconhecida.")
}

// settleAuction ends the auction once only the highest bidder is left (or nobody bid
// and everyone passed).
func (s *State) settleAuction() {
	au := s.Auction
	var left []string
	for _, id := range s.active() {
		if !slices.Contains(au.Out, id) {
			left = append(left, id)
		}
	}
	switch {
	case au.Bidder != "" && len(left) == 1 && left[0] == au.Bidder:
		w := s.player(au.Bidder)
		if w.Cash < au.High {
			// Can't happen while trades keep the bid's money, but never go negative.
			s.log(Event{Type: "unsold", Space: au.Space})
			break
		}
		w.Cash -= au.High
		s.Owner[au.Space] = w.ID
		s.log(Event{Type: "won", Player: w.ID, Space: au.Space, Amount: au.High})
	case au.Bidder == "" && len(left) == 0:
		s.log(Event{Type: "unsold", Space: au.Space})
	default:
		return
	}
	s.Auction = nil
	s.afterLanding()
}

func (s *State) manage(me *Player, a Action) error {
	i := a.Space
	if i < 0 || i >= len(Board) || s.Owner[i] != me.ID {
		return ruleErr("Esse espaço não é seu.")
	}
	sp := Board[i]
	switch a.Type {
	case "build", "unmortgage":
		if s.Phase != PhaseRoll && s.Phase != PhaseDone {
			return ruleErr("Construa ou tire da hipoteca no começo ou no fim da sua vez.")
		}
	default:
		if s.Phase != PhaseRoll && s.Phase != PhaseDone && s.Phase != PhaseDebt && s.Phase != PhaseBuy {
			return ruleErr("Venda e hipoteque na sua vez, fora de leilões e da escolha de cartas.")
		}
	}
	switch a.Type {
	case "build":
		if err := s.CanBuild(i); err != nil {
			return err
		}
		cost := s.BuildCost(i)
		if me.Cash < cost {
			return ruleErr("Você não tem " + Reais(cost) + ".")
		}
		me.Cash -= cost
		s.addInvested(i, cost)
		s.Level[i]++
		s.log(Event{Type: "build", Player: me.ID, Space: i, Amount: s.Level[i], Stake: cost})
	case "sell":
		if sp.Kind != KindProp || s.Level[i] == 0 {
			return ruleErr("Não há construção para vender.")
		}
		for _, j := range s.groupSpaces(sp.Group) {
			if s.Level[j] > s.Level[i] {
				return ruleErr("Venda primeiro onde tem mais construção: o grupo fica sempre equilibrado.")
			}
		}
		part := s.invested(i) / s.Level[i]
		me.Cash += part / 2
		s.addInvested(i, -part)
		s.Level[i]--
		s.log(Event{Type: "sell", Player: me.ID, Space: i, Amount: s.Level[i], Stake: part / 2})
	case "mortgage":
		if s.Mortgaged[i] {
			return ruleErr("Já está hipotecado.")
		}
		if sp.Kind == KindProp && s.groupBuilt(sp.Group) {
			return ruleErr("Venda as construções do grupo antes de hipotecar.")
		}
		s.Mortgaged[i] = true
		me.Cash += sp.Price / 2
		s.log(Event{Type: "mortgage", Player: me.ID, Space: i, Amount: sp.Price / 2})
	case "unmortgage":
		if !s.Mortgaged[i] {
			return ruleErr("Não está hipotecado.")
		}
		cost := UnmortgageCost(i)
		if me.Cash < cost {
			return ruleErr("Você não tem " + Reais(cost) + ".")
		}
		me.Cash -= cost
		s.Mortgaged[i] = false
		s.log(Event{Type: "unmortgage", Player: me.ID, Space: i, Amount: cost})
	}
	return nil
}

// CanBuild says why the owner can't build on space i now (nil when they can).
func (s *State) CanBuild(i int) error {
	sp := Board[i]
	if sp.Kind != KindProp {
		return ruleErr("Só dá para construir em bairros.")
	}
	owner := s.Owner[i]
	if owner == "" || !s.OwnsGroup(owner, sp.Group) {
		return ruleErr("Você precisa de todos os bairros do grupo " + Groups[sp.Group].Name + ".")
	}
	if s.Level[i] >= MaxLevel {
		return ruleErr("Já tem um prédio aqui.")
	}
	for _, j := range s.groupSpaces(sp.Group) {
		if s.Mortgaged[j] {
			return ruleErr("Tire os bairros do grupo da hipoteca antes de construir.")
		}
		if s.Level[j] < s.Level[i] {
			return ruleErr("Construa primeiro onde tem menos: o grupo fica sempre equilibrado.")
		}
	}
	return nil
}

func (s *State) play(me *Player, a Action) error {
	if !slices.Contains(me.Hand, a.Card) {
		return ruleErr("Você não tem essa carta.")
	}
	switch a.Card {
	case "habeas":
		if s.Phase != PhaseRoll || !me.InJail {
			return ruleErr("Use o habeas corpus quando estiver na Djalma Batista, antes de jogar os dados.")
		}
		s.dropFromHand(me, a.Card)
		me.InJail, me.JailTries = false, 0
		s.log(Event{Type: "play", Player: me.ID, Card: a.Card, Space: me.At})
	case "catraia":
		if s.Phase != PhaseRoll || me.InJail {
			return ruleErr("Use a catraia no começo da sua vez, no lugar dos dados.")
		}
		s.dropFromHand(me, a.Card)
		s.log(Event{Type: "play", Player: me.ID, Card: a.Card, Space: me.At})
		s.Again = false
		target := SpaceStart
		for _, b := range []int{5, 15, 25, 35} {
			if b > me.At {
				target = b
				break
			}
		}
		if target == SpaceStart {
			target = 5
		}
		s.moveTo(target, 0)
	case "promo":
		if s.Phase != PhaseRoll && s.Phase != PhaseDone {
			return ruleErr("Use a promoção na sua vez.")
		}
		s.dropFromHand(me, a.Card)
		s.Discount = true
		s.log(Event{Type: "play", Player: me.ID, Card: a.Card, Space: me.At})
	case "embargo":
		if s.Phase != PhaseRoll && s.Phase != PhaseDone {
			return ruleErr("Use o embargo na sua vez.")
		}
		if s.Embargo != nil {
			return ruleErr("Já tem um embargo valendo: espere ele acabar.")
		}
		if a.Group < 0 || a.Group >= len(Groups) {
			return ruleErr("Escolha um grupo de bairros.")
		}
		others := false
		for _, i := range s.groupSpaces(a.Group) {
			if s.Owner[i] != "" && s.Owner[i] != me.ID {
				others = true
			}
		}
		if !others {
			return ruleErr("Escolha um grupo em que outro jogador tem bairro.")
		}
		s.dropFromHand(me, a.Card)
		s.Embargo = &Embargo{Group: a.Group, By: me.ID}
		s.log(Event{Type: "play", Player: me.ID, Card: a.Card, Amount: a.Group, Space: me.At})
	default:
		return ruleErr("Essa carta não se joga assim.")
	}
	return nil
}

// Reais writes an amount the way players read it: R$ 60 mil, R$ 1,5 mi.
func Reais(n int) string {
	switch {
	case n >= 1000*K && n%(100*K) == 0:
		mi := itoa(n / (1000 * K))
		if d := n / (100 * K) % 10; d != 0 {
			mi += "," + itoa(d)
		}
		return "R$ " + mi + " mi"
	case n >= K && n%K == 0:
		return "R$ " + itoa(n/K) + " mil"
	}
	return "R$ " + itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b []byte
	for k := 0; n > 0; k++ {
		if k > 0 && k%3 == 0 {
			b = append([]byte{'.'}, b...)
		}
		b = append([]byte{byte('0' + n%10)}, b...)
		n /= 10
	}
	if neg {
		b = append([]byte{'-'}, b...)
	}
	return string(b)
}
