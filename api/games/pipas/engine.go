// Package pipas is the rules engine of Céu de Pipas ("a sky full of kites"), a tile game
// of the rummy family. Everyone holds numbered paper kites in four colors and flies them
// from their rooftop: in runs of one color or flocks of one number, rearranging whatever
// is already in the sky. The first to fly every kite wins.
//
// Two rules are this game's own. Whoever doesn't play picks a kite off the varal, a
// clothesline with three of them face up, or takes their chances with the basket. And a
// run of six or more wins the sky: it flies away and takes one more kite of its
// player's along for the ride.
//
// The engine is pure: Setup deals a match, Apply validates and applies one action and
// ViewFor builds what one player may see. Every rule is tested in engine_test.go.
package pipas

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"time"
)

const (
	MinPlayers = 2
	MaxPlayers = 7
	VaralSize  = 3  // kites face up on the clothesline
	FlightLen  = 6  // a run this long flies away
	WindPoints = 20 // a wind still in hand at the end
	keepEvents = 40

	// Grace is how long after the clock a play still counts: it left the phone in time.
	// Nobody may close the turn before it.
	Grace = 1500 * time.Millisecond
	// Someone who let the clock run out this many turns in a row gets SleepSeconds a
	// turn until they play again, so an absent player doesn't hold up a table of seven.
	sleepAfter   = 2
	SleepSeconds = 15
)

// RuleError is an action the rules refuse, in Portuguese, for the player to read.
type RuleError struct{ Msg string }

func (e *RuleError) Error() string { return e.Msg }

func ruleErr(format string, args ...any) error {
	return &RuleError{Msg: fmt.Sprintf(format, args...)}
}

// Phases of a match.
const (
	PhaseTurn = "turn"
	PhaseOver = "over"
)

// Options are the house rules the host picks in the lobby.
type Options struct {
	Takeoff     int  `json:"takeoff"`      // points a player's first play must add up to
	StartTiles  int  `json:"start_tiles"`  // kites dealt to each player
	TurnSeconds int  `json:"turn_seconds"` // 0: no clock
	Varal       bool `json:"varal"`        // three kites face up to choose from
	Flight      bool `json:"flight"`       // long runs fly away
	Tips        bool `json:"tips"`         // help for beginners
}

var (
	takeoffChoices = []int{0, 20, 30}
	startChoices   = []int{10, 13}
	clockChoices   = []int{0, 45, 60, 90}
)

func DefaultOptions() Options {
	return Options{Takeoff: 20, StartTiles: 13, TurnSeconds: 60, Varal: true, Flight: true, Tips: true}
}

// Check refuses options no screen offers.
func (o Options) Check() error {
	if !slices.Contains(takeoffChoices, o.Takeoff) {
		return ruleErr("A decolagem pode ser livre ou pedir 20 ou 30 pontos.")
	}
	if !slices.Contains(startChoices, o.StartTiles) {
		return ruleErr("Cada um começa com 10 ou 13 pipas.")
	}
	if !slices.Contains(clockChoices, o.TurnSeconds) {
		return ruleErr("O tempo por jogada pode ser sem limite ou de 45, 60 ou 90 segundos.")
	}
	return nil
}

// Set is a group of kites on one string in the sky, in reading order. Its id stays the
// same while it changes, so screens can follow it.
type Set struct {
	ID    int    `json:"id"`
	Tiles []Tile `json:"tiles"`
}

// Where a kite can be picked up.
const (
	FromBasket = "basket"
	FromVaral  = "varal"
)

// Event is one thing that happened, for the screens to show. Everything in it is public.
type Event struct {
	Seq    int    `json:"seq"`
	Type   string `json:"type"` // play, draw, pass, win or calm (nobody can play any more)
	Player string `json:"player,omitempty"`

	// play
	Placed  []int    `json:"placed,omitempty"`  // the tiles that left the hand for the sky
	Points  int      `json:"points,omitempty"`  // what the takeoff added up to
	Takeoff bool     `json:"takeoff,omitempty"` // the player's first play
	Flights [][]Tile `json:"flights,omitempty"` // runs that flew away
	Rides   []Tile   `json:"rides,omitempty"`   // the tiles that went along with them

	// draw
	From string `json:"from,omitempty"`
	Tile *Tile  `json:"tile,omitempty"` // only off the varal, where everyone saw it
	Late bool   `json:"late,omitempty"` // the clock played for them
}

// Tally is what a player did in the match, for the achievements. All of it was seen by
// the whole table, except Most, which is how many tiles they held (also public).
type Tally struct {
	Takeoff int `json:"takeoff"` // points of the first play
	Flights int `json:"flights"` // runs sent flying
	Winds   int `json:"winds"`   // winds played
	Best    int `json:"best"`    // most tiles out of the hand in one turn
	Moved   int `json:"moved"`   // most tiles of the sky moved in one turn
	Most    int `json:"most"`    // most tiles held
}

// State is the whole match, secrets included. It is stored as JSON.
type State struct {
	Options  Options           `json:"options"`
	Phase    string            `json:"phase"`
	Players  []string          `json:"players"` // in seat order
	Turn     int               `json:"turn"`    // index into Players
	TurnNo   int               `json:"turn_no"`
	Deadline time.Time         `json:"deadline"` // zero: no clock
	Clock    int               `json:"clock"`    // seconds this turn was given
	Hands    map[string][]Tile `json:"hands"`
	Flying   map[string]bool   `json:"flying"` // who has taken off
	Sky      []Set             `json:"sky"`    // the table
	NextSet  int               `json:"next_set"`
	Varal    []Tile            `json:"varal"`  // face up, for whoever doesn't play
	Basket   []Tile            `json:"basket"` // face down, the next one first
	Full     int               `json:"full"`   // how many the basket held at the start
	Gone     []Tile            `json:"gone"`   // flown away
	Passes   int               `json:"passes"` // turns in a row with nothing to play or pick up
	Late     map[string]int    `json:"late"`   // turns in a row each player let the clock run out
	Day      float64           `json:"day"`    // how far the match has come, 0 to 1; never goes back
	Events   []Event           `json:"events"`
	Seq      int               `json:"seq"`
	Winner   string            `json:"winner"`
	Stats    map[string]Tally  `json:"stats"`
}

// Copies is how many of each kite the game has: a third set joins from 5 players up, so
// the basket lasts with everyone dealt in.
func Copies(players int) int {
	if players >= 5 {
		return 3
	}
	return 2
}

// Winds is how many wild tiles the game has.
func Winds(players int) int { return Copies(players) + 1 }

// deck is every tile of a match. Ids go up with the faces, which tells nobody anything:
// a tile's id only reaches phones that already see its face.
func deck(players int) []Tile {
	var out []Tile
	add := func(s Suit, n int) { out = append(out, Tile{ID: len(out) + 1, Suit: s, N: n}) }
	for range Copies(players) {
		for _, s := range Suits {
			for n := 1; n <= MaxN; n++ {
				add(s, n)
			}
		}
	}
	for range Winds(players) {
		add(Wind, 0)
	}
	return out
}

// Setup shuffles, deals everyone in, hangs the varal and picks who goes first.
func Setup(players []string, opts Options, rng *rand.Rand, now time.Time) (*State, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, ruleErr("O Céu de Pipas é para %d a %d jogadores.", MinPlayers, MaxPlayers)
	}
	if hasDup(players) {
		return nil, ruleErr("Cada pessoa só pode sentar uma vez.")
	}
	if err := opts.Check(); err != nil {
		return nil, err
	}
	s := &State{
		Options: opts,
		Phase:   PhaseTurn,
		Players: slices.Clone(players),
		Turn:    rng.IntN(len(players)),
		TurnNo:  1,
		Hands:   map[string][]Tile{},
		Flying:  map[string]bool{},
		Sky:     []Set{},
		Varal:   []Tile{},
		Gone:    []Tile{},
		Late:    map[string]int{},
		Events:  []Event{},
		Stats:   map[string]Tally{},
	}
	s.Basket = deck(len(players))
	rng.Shuffle(len(s.Basket), func(i, j int) { s.Basket[i], s.Basket[j] = s.Basket[j], s.Basket[i] })
	for _, p := range players {
		s.Hands[p] = slices.Clone(s.Basket[:opts.StartTiles])
		s.Basket = s.Basket[opts.StartTiles:]
		s.Stats[p] = Tally{Most: opts.StartTiles}
	}
	s.Basket = slices.Clone(s.Basket)
	s.hang()
	s.Full = len(s.Basket)
	s.wind(now)
	return s, nil
}

func hasDup[T comparable](xs []T) bool {
	seen := map[T]bool{}
	for _, x := range xs {
		if seen[x] {
			return true
		}
		seen[x] = true
	}
	return false
}

// hang fills the varal up from the basket.
func (s *State) hang() {
	for s.Options.Varal && len(s.Varal) < VaralSize && len(s.Basket) > 0 {
		s.Varal = append(s.Varal, s.Basket[0])
		s.Basket = s.Basket[1:]
	}
}

// wind sets the clock for the turn that begins now. Everyone's first turn gets twice
// the time, to read a whole new hand (and, the first time ever, the tutorial).
func (s *State) wind(now time.Time) {
	secs := s.Options.TurnSeconds
	if secs == 0 {
		s.Deadline, s.Clock = time.Time{}, 0
		return
	}
	if s.Late[s.Current()] >= sleepAfter {
		secs = SleepSeconds
	} else if s.TurnNo <= len(s.Players) {
		secs *= 2
	}
	s.Deadline, s.Clock = now.Add(time.Duration(secs)*time.Second), secs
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

// count changes p's tally.
func (s *State) count(p string, change func(*Tally)) {
	if s.Stats == nil {
		s.Stats = map[string]Tally{}
	}
	t := s.Stats[p]
	change(&t)
	s.Stats[p] = t
}

// Action is what a phone sends.
type Action struct {
	Type string `json:"type"` // play, draw, pass or resolve
	// play: the whole sky as it should look, as sets of tile ids, and the tiles that go
	// along with the runs that fly away.
	Sets  [][]int `json:"sets,omitempty"`
	Rides []int   `json:"rides,omitempty"`
	// draw: a tile of the varal, or 0 for the basket.
	Tile int `json:"tile,omitempty"`
}

// Apply checks an action against the rules and applies it. On error the state is
// unchanged.
func Apply(s *State, p string, a Action, now time.Time) error {
	if s.Phase == PhaseOver {
		return ruleErr("A partida já acabou.")
	}
	if !slices.Contains(s.Players, p) {
		return ruleErr("Você não está nesta partida.")
	}
	if a.Type == "resolve" {
		return s.resolve(now)
	}
	if s.Current() != p {
		return ruleErr("Não é a sua vez.")
	}
	var err error
	switch a.Type {
	case "play":
		err = s.play(p, a)
	case "draw":
		err = s.draw(p, a.Tile)
	case "pass":
		err = s.pass(p)
	default:
		err = ruleErr("Ação inválida.")
	}
	if err != nil {
		return err
	}
	delete(s.Late, p)
	s.next(now)
	return nil
}

// resolve closes a turn whose clock ran out: the basket picks for whoever was thinking.
// Any phone at the table may ask, since the player's own may be asleep.
func (s *State) resolve(now time.Time) error {
	if s.Deadline.IsZero() || now.Before(s.Deadline.Add(Grace)) {
		return ruleErr("Ainda há tempo nesta jogada.")
	}
	p := s.Current()
	switch {
	case len(s.Basket) > 0:
		s.take(p, 0, true)
	case len(s.Varal) > 0:
		s.take(p, s.Varal[0].ID, true)
	default:
		s.Passes++
		s.log(Event{Type: "pass", Player: p, Late: true})
	}
	if s.Late == nil {
		s.Late = map[string]int{}
	}
	s.Late[p]++
	s.next(now)
	return nil
}

// next ends the turn: the match, if someone's hand is empty or nobody can play any
// more, or else the next player's turn.
func (s *State) next(now time.Time) {
	s.passDay()
	p := s.Current()
	if len(s.Hands[p]) == 0 {
		s.finish("win", p)
		return
	}
	if s.Passes >= len(s.Players) {
		s.finish("calm", s.Standings()[0].Player)
		return
	}
	s.Turn = (s.Turn + 1) % len(s.Players)
	s.TurnNo++
	s.wind(now)
}

func (s *State) finish(how, winner string) {
	s.Phase = PhaseOver
	s.Deadline = time.Time{}
	s.Winner = winner
	s.Day = 1
	s.log(Event{Type: how, Player: winner})
}

// passDay moves the sun: the match is as far along as the emptier of the basket and the
// smallest hand.
func (s *State) passDay() {
	if s.Full > 0 {
		s.Day = max(s.Day, 1-float64(len(s.Basket))/float64(s.Full))
	}
	for _, p := range s.Players {
		s.Day = max(s.Day, 1-float64(len(s.Hands[p]))/float64(s.Options.StartTiles))
	}
	s.Day = min(1, max(0, s.Day))
}

// draw takes a tile into p's hand: one off the varal by its id, or the basket's next.
func (s *State) draw(p string, id int) error {
	if id == 0 && len(s.Basket) == 0 {
		return ruleErr("O cesto está vazio.")
	}
	if id != 0 && !slices.ContainsFunc(s.Varal, func(t Tile) bool { return t.ID == id }) {
		return ruleErr("Essa pipa não está mais no varal.")
	}
	s.take(p, id, false)
	return nil
}

func (s *State) take(p string, id int, late bool) {
	e := Event{Type: "draw", Player: p, From: FromBasket, Late: late}
	var t Tile
	if id == 0 {
		t, s.Basket = s.Basket[0], s.Basket[1:]
	} else {
		i := slices.IndexFunc(s.Varal, func(t Tile) bool { return t.ID == id })
		t = s.Varal[i]
		// The new one hangs on the same peg.
		if len(s.Basket) > 0 {
			s.Varal[i], s.Basket = s.Basket[0], s.Basket[1:]
		} else {
			s.Varal = slices.Delete(s.Varal, i, i+1)
		}
		e.From, e.Tile = FromVaral, &t
	}
	s.Hands[p] = append(s.Hands[p], t)
	s.count(p, func(c *Tally) { c.Most = max(c.Most, len(s.Hands[p])) })
	s.Passes = 0
	s.log(e)
}

// pass is only for when there is nothing left to pick up.
func (s *State) pass(p string) error {
	if len(s.Basket) > 0 || len(s.Varal) > 0 {
		return ruleErr("Se não for soltar, pegue uma pipa.")
	}
	s.Passes++
	s.log(Event{Type: "pass", Player: p})
	return nil
}

// CanPass reports whether the only thing left to do, other than playing, is to pass.
func (s *State) CanPass() bool { return len(s.Basket) == 0 && len(s.Varal) == 0 }

// laid is one set of a play, checked.
type laid struct {
	line Line
	mine int // how many of its tiles come from the hand
}

// play rearranges the sky with at least one tile from p's hand. The phone sends the
// whole sky as it should look; what matters is that every set is valid and that no tile
// already up there goes missing.
func (s *State) play(p string, a Action) error {
	mine := map[int]Tile{}
	for _, t := range s.Hands[p] {
		mine[t.ID] = t
	}
	home := map[int]int{} // tile in the sky → index of its set
	up := map[int]Tile{}
	for i, set := range s.Sky {
		for _, t := range set.Tiles {
			home[t.ID], up[t.ID] = i, t
		}
	}

	used := map[int]bool{}
	var sets []laid
	var placed []int
	winds := 0
	for _, ids := range a.Sets {
		var tiles []Tile
		l := laid{}
		for _, id := range ids {
			t, fromHand := mine[id]
			if !fromHand {
				var ok bool
				if t, ok = up[id]; !ok {
					return ruleErr("O céu mudou. Arrume de novo a sua jogada.")
				}
			}
			if used[id] {
				return ruleErr("Uma pipa não pode estar em duas linhas.")
			}
			used[id] = true
			tiles = append(tiles, t)
			if fromHand {
				l.mine++
				placed = append(placed, id)
				if t.Suit == Wind {
					winds++
				}
			}
		}
		line, ok := Arrange(tiles)
		if !ok {
			return ruleErr("Tem linha embolada no céu: toda linha precisa ser uma rabiola ou uma revoada de 3 ou mais.")
		}
		l.line = line
		sets = append(sets, l)
	}
	for id := range up {
		if !used[id] {
			return ruleErr("As pipas que já estão no céu não podem voltar para a mão.")
		}
	}
	if len(placed) == 0 {
		return ruleErr("Solte pelo menos uma pipa sua.")
	}

	e := Event{Type: "play", Player: p, Placed: placed}
	if !s.Flying[p] {
		points, err := s.checkTakeoff(sets, home)
		if err != nil {
			return err
		}
		e.Takeoff, e.Points = true, points
	}

	// The runs that win the sky, and who rides with them.
	var stay []laid
	for _, l := range sets {
		if s.Options.Flight && l.line.Kind == Run && len(l.line.Tiles) >= FlightLen {
			e.Flights = append(e.Flights, l.line.Tiles)
		} else {
			stay = append(stay, l)
		}
	}
	if len(a.Rides) > len(e.Flights) {
		return ruleErr("Cada rabiola que voa leva só uma pipa de carona.")
	}
	for _, id := range a.Rides {
		t, ok := mine[id]
		if !ok || used[id] {
			return ruleErr("A carona precisa ser uma pipa da sua mão.")
		}
		used[id] = true
		e.Rides = append(e.Rides, t)
	}

	// Everything checks out: change the state.
	moved := s.relay(stay, home)
	for _, run := range e.Flights {
		s.Gone = append(s.Gone, run...)
	}
	s.Gone = append(s.Gone, e.Rides...)
	s.Hands[p] = slices.DeleteFunc(s.Hands[p], func(t Tile) bool { return used[t.ID] })
	s.Flying[p] = true
	s.Passes = 0
	s.count(p, func(c *Tally) {
		if e.Takeoff {
			c.Takeoff = e.Points
		}
		c.Flights += len(e.Flights)
		c.Winds += winds
		c.Best = max(c.Best, len(placed)+len(e.Rides))
		c.Moved = max(c.Moved, moved)
	})
	s.log(e)
	return nil
}

// checkTakeoff is the rule for a player's first play: new sets made only of their own
// tiles, worth enough together, with the rest of the sky left as it is.
func (s *State) checkTakeoff(sets []laid, home map[int]int) (int, error) {
	points := 0
	for _, l := range sets {
		if l.mine == len(l.line.Tiles) {
			points += l.line.Points()
			continue
		}
		// Every tile of the old set, and nothing else: untouched.
		first := l.line.Tiles[0]
		i, ok := home[first.ID]
		same := ok && l.mine == 0 && len(l.line.Tiles) == len(s.Sky[i].Tiles)
		for _, t := range l.line.Tiles {
			same = same && home[t.ID] == i
		}
		if !same {
			return 0, ruleErr("Para decolar, use só pipas da sua mão. Depois disso você pode mexer no céu.")
		}
	}
	if points < s.Options.Takeoff {
		return 0, ruleErr("A decolagem precisa somar %d pontos. A sua soma %d.", s.Options.Takeoff, points)
	}
	return points, nil
}

// relay hangs the new sets in the sky. Screens follow a set by its id, so each old id
// goes to the new set with the most of its tiles, and the sets keep their places: what
// was split off a set sits right after it, and new ones go last. It returns how many
// tiles that were in the sky changed sets.
func (s *State) relay(sets []laid, home map[int]int) int {
	type next struct {
		tiles []Tile
		from  int // index of the old set most of it came from, or len(s.Sky)
		share int // how many of its tiles came from there
		id    int
	}
	out := make([]next, len(sets))
	heir := map[int]int{} // old set → the new set that takes its id
	for i, l := range sets {
		n := next{tiles: l.line.Tiles, from: len(s.Sky)}
		shares := map[int]int{}
		for _, t := range l.line.Tiles {
			if h, ok := home[t.ID]; ok {
				shares[h]++
			}
		}
		for h := range s.Sky {
			if shares[h] > n.share {
				n.from, n.share = h, shares[h]
			}
		}
		out[i] = n
		if n.share > 0 {
			if h, taken := heir[n.from]; !taken || out[h].share < n.share {
				heir[n.from] = i
			}
		}
	}
	for i := range out {
		if h, ok := heir[out[i].from]; ok && h == i {
			out[i].id = s.Sky[out[i].from].ID
		} else {
			s.NextSet++
			out[i].id = s.NextSet
		}
	}
	was := map[int]int{}
	for id, h := range home {
		was[id] = s.Sky[h].ID
	}
	// The heir comes before the pieces split off it.
	slices.SortStableFunc(out, func(a, b next) int {
		if a.from != b.from {
			return a.from - b.from
		}
		return b.share - a.share
	})
	moved := 0
	sky := make([]Set, 0, len(out))
	for _, n := range out {
		for _, t := range n.tiles {
			if id, ok := was[t.ID]; ok {
				if id != n.id {
					moved++
				}
				delete(was, t.ID)
			}
		}
		sky = append(sky, Set{ID: n.id, Tiles: n.tiles})
	}
	s.Sky = sky
	return moved + len(was) // what is left in was flew away
}

// Left is what a hand counts against its player at the end.
func Left(hand []Tile) int {
	sum := 0
	for _, t := range hand {
		if t.Suit == Wind {
			sum += WindPoints
		} else {
			sum += t.N
		}
	}
	return sum
}

// Standing is one player's result.
type Standing struct {
	Player string `json:"player"`
	Place  int    `json:"place"` // 1 is the winner; equal hands share a place
	Tiles  int    `json:"tiles"` // left in hand
	Points int    `json:"points"`
	Score  int    `json:"score"` // minus their points; the winner gets everyone else's
}

// Standings ranks the table: an empty hand first, then whoever has the fewest points
// left, then the fewest tiles.
func (s *State) Standings() []Standing {
	out := make([]Standing, len(s.Players))
	for i, p := range s.Players {
		out[i] = Standing{Player: p, Tiles: len(s.Hands[p]), Points: Left(s.Hands[p])}
	}
	worse := func(a, b Standing) int {
		if a.Points != b.Points {
			return a.Points - b.Points
		}
		return a.Tiles - b.Tiles
	}
	slices.SortStableFunc(out, worse)
	pot, winners := 0, 0
	for i := range out {
		out[i].Place = i + 1
		if i > 0 && worse(out[i-1], out[i]) == 0 {
			out[i].Place = out[i-1].Place
		}
		if out[i].Place == 1 {
			winners++
		} else {
			out[i].Score = -out[i].Points
			pot += out[i].Points
		}
	}
	for i := range winners {
		out[i].Score = pot / winners
	}
	return out
}
