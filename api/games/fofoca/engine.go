// Package fofoca is a team word game about a building full of gossip. 25 windows, each
// with a word, face the street. Behind each one lives a neighbor of one of the two
// groups, nobody, or the building manager (síndico). In each group one person, the
// source (Fonte), knows who lives where and gives a one-word clue with a number; the
// others open windows they think belong to their group. Open all of yours first and
// your group wins; open the síndico's and your group loses on the spot.
//
// The engine is pure: Setup deals a match, Apply validates and applies one action,
// ViewFor builds what one player may see and OutcomeOf (results.go) sums up a finished
// match. Every rule is tested in engine_test.go and results_test.go.
package fofoca

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const (
	MinPlayers = 4
	MaxPlayers = 12
	Windows    = 25
	// FirstTeamWindows is how many windows the group that starts has; the other has one
	// fewer, to make up for playing second.
	FirstTeamWindows = 9
	Sindicos         = 1
	MaxNumber        = 9
	keepEvents       = 60
	// SkipAfter is how long the table waits for a move before the host may skip the turn
	// (skipAfter in web/src/lib/games/fofoca/types.ts).
	SkipAfter = 60 * time.Second
)

// Who lives behind a window.
const (
	OwnerNobody  = "nobody"  // ninguém em casa: ends the turn
	OwnerSindico = "sindico" // the building manager: the group that opens it loses
)

// TeamOwner is what a window of team t holds ("team0" or "team1").
func TeamOwner(t int) string { return "team" + string(rune('0'+t)) }

// Phases.
const (
	PhaseClue  = "clue"  // the playing group's Fonte is writing a clue
	PhaseGuess = "guess" // the group opens windows
	PhaseOver  = "over"
)

// RuleError is a broken rule; its message is shown to players (Portuguese).
type RuleError struct{ Msg string }

func (e *RuleError) Error() string { return e.Msg }

func ruleErr(msg string) error { return &RuleError{Msg: msg} }

// Team is one group of neighbors. Players[0] is never special: Fonte says who gives clues.
type Team struct {
	Players []string `json:"players"`
	Fonte   string   `json:"fonte"`
}

type Window struct {
	Word   string `json:"word"`
	Owner  string `json:"owner"`
	Open   bool   `json:"open"`
	OpenBy string `json:"open_by,omitempty"`
}

// Clue is the one the playing group is working on.
type Clue struct {
	Team   int    `json:"team"`
	Word   string `json:"word"`
	Number int    `json:"number"`
	// Left is how many windows the group may still open (Number + 1 at first).
	Left int `json:"left"`
	// Opened counts the windows opened for this clue.
	Opened int `json:"opened"`
	// Hits counts the group's own neighbors found for this clue (public: open windows
	// show who lived there).
	Hits int `json:"hits"`
}

// Event is one line of the building's story.
type Event struct {
	Seq    int    `json:"seq"`
	Type   string `json:"type"` // start | clue | open | pass | skip | win
	Team   int    `json:"team"`
	Player string `json:"player,omitempty"`
	Word   string `json:"word,omitempty"`
	Number int    `json:"number,omitempty"`
	Owner  string `json:"owner,omitempty"` // open: who lived there
	Reason string `json:"reason,omitempty"`
}

type State struct {
	Players []string `json:"players"`
	Teams   [2]Team  `json:"teams"`
	Windows []Window `json:"windows"`
	Turn    int      `json:"turn"` // the group playing
	Phase   string   `json:"phase"`
	Clue    *Clue    `json:"clue,omitempty"`
	Clues   []Clue   `json:"clues"` // every clue given, oldest first
	Winner  int      `json:"winner"`
	// Reason says how it ended: "all" (a group found all its neighbors) or "sindico".
	Reason  string    `json:"reason,omitempty"`
	Events  []Event   `json:"events"`
	Seq     int       `json:"seq"`
	Started time.Time `json:"started"`
}

// Action is what a player sends.
type Action struct {
	Type   string `json:"type"` // clue | open | pass | skip_turn (the host's: SkipTurn)
	Word   string `json:"word,omitempty"`
	Number int    `json:"number,omitempty"`
	Window int    `json:"window,omitempty"`
	// Seq is the newest event the player had seen when they opened a window or passed, so a
	// move meant for the moment before doesn't count for this one. 0 when not said.
	Seq int `json:"seq,omitempty"`
}

func (s *State) log(e Event) {
	s.Seq++
	e.Seq = s.Seq
	s.Events = append(s.Events, e)
	if len(s.Events) > keepEvents {
		s.Events = s.Events[len(s.Events)-keepEvents:]
	}
}

// TeamOf is the group of p, or -1.
func (s *State) TeamOf(p string) int {
	for t := range s.Teams {
		if slices.Contains(s.Teams[t].Players, p) {
			return t
		}
	}
	return -1
}

// IsFonte reports whether p gives the clues of a group.
func (s *State) IsFonte(p string) bool {
	return p != "" && (s.Teams[0].Fonte == p || s.Teams[1].Fonte == p)
}

// Left is how many neighbors of group t are still behind closed windows.
func (s *State) Left(t int) int {
	n := 0
	for _, w := range s.Windows {
		if w.Owner == TeamOwner(t) && !w.Open {
			n++
		}
	}
	return n
}

// Setup splits people into two groups, picks each group's Fonte and hides the neighbors
// behind 25 words. The group that starts has 9 windows, the other 8.
func Setup(players []string, rng *rand.Rand, now time.Time) (*State, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, ruleErr("Fofoca é para 4 a 12 pessoas, em dois grupos.")
	}
	order := slices.Clone(players)
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	s := &State{Players: slices.Clone(players), Phase: PhaseClue, Winner: -1, Started: now, Clues: []Clue{}, Events: []Event{}}
	for i, p := range order {
		t := i % 2
		s.Teams[t].Players = append(s.Teams[t].Players, p)
	}
	for t := range s.Teams {
		s.Teams[t].Fonte = s.Teams[t].Players[rng.IntN(len(s.Teams[t].Players))]
	}
	s.Turn = rng.IntN(2)

	words := pickWords(rng, Windows)
	owners := make([]string, 0, Windows)
	for range FirstTeamWindows {
		owners = append(owners, TeamOwner(s.Turn))
	}
	for range FirstTeamWindows - 1 {
		owners = append(owners, TeamOwner(1-s.Turn))
	}
	for range Sindicos {
		owners = append(owners, OwnerSindico)
	}
	for len(owners) < Windows {
		owners = append(owners, OwnerNobody)
	}
	rng.Shuffle(len(owners), func(i, j int) { owners[i], owners[j] = owners[j], owners[i] })
	for i := range Windows {
		s.Windows = append(s.Windows, Window{Word: words[i], Owner: owners[i]})
	}
	s.log(Event{Type: "start", Team: s.Turn, Player: s.Teams[s.Turn].Fonte})
	return s, nil
}

// pickWords draws n different words from the list.
func pickWords(rng *rand.Rand, n int) []string {
	idx := rng.Perm(len(Words))[:n]
	out := make([]string, n)
	for i, k := range idx {
		out[i] = Words[k]
	}
	return out
}

// SkipTurn hands the turn over when nobody has moved for a while: the Fonte may be gone, or
// the group's only vizinho. idle is how long ago the last move was. Only the room's host may
// ask for it, which game.go checks (the engine doesn't know who the host is).
func SkipTurn(s *State, host string, idle time.Duration) error {
	if s.Phase == PhaseOver {
		return ruleErr("A partida acabou.")
	}
	if idle < SkipAfter {
		return ruleErr("Só dá para pular a vez depois de 60 segundos sem ninguém jogar.")
	}
	s.log(Event{Type: "skip", Team: s.Turn, Player: host})
	s.nextTurn()
	return nil
}

// Apply validates and applies one action by player p.
func Apply(s *State, p string, a Action) error {
	if s.Phase == PhaseOver {
		return ruleErr("A partida acabou.")
	}
	team := s.TeamOf(p)
	if team < 0 {
		return ruleErr("Você não está nesta partida.")
	}
	switch a.Type {
	case "clue":
		return s.giveClue(p, team, a.Word, a.Number)
	case "open":
		return s.open(p, team, a.Window, a.Seq)
	case "pass":
		return s.pass(p, team, a.Seq)
	}
	return ruleErr("Ação desconhecida.")
}

func (s *State) giveClue(p string, team int, word string, number int) error {
	if s.Phase != PhaseClue || team != s.Turn {
		return ruleErr("Não é a vez do seu grupo dar a fofoca.")
	}
	if s.Teams[team].Fonte != p {
		return ruleErr("Só a Fonte do grupo dá a fofoca.")
	}
	word, err := s.checkClue(word)
	if err != nil {
		return err
	}
	if number < 1 || number > MaxNumber {
		return ruleErr("Escolha um número de 1 a 9.")
	}
	c := Clue{Team: team, Word: word, Number: number, Left: number + 1}
	s.Clue = &c
	s.Clues = append(s.Clues, c)
	s.Phase = PhaseGuess
	s.log(Event{Type: "clue", Team: team, Player: p, Word: word, Number: number})
	return nil
}

// checkClue cleans a clue and refuses what isn't one word or gives a closed window away.
func (s *State) checkClue(raw string) (string, error) {
	word := strings.ToLower(strings.TrimSpace(raw))
	n := utf8.RuneCountInString(word)
	if n < 2 || n > 24 {
		return "", ruleErr("A fofoca é uma palavra só, de 2 a 24 letras.")
	}
	letters := 0
	for _, r := range word {
		if unicode.IsLetter(r) {
			letters++
		} else if r != '-' {
			return "", ruleErr("A fofoca é uma palavra só: sem espaços, números ou símbolos.")
		}
	}
	if letters < 2 {
		return "", ruleErr("A fofoca é uma palavra só, de 2 a 24 letras.")
	}
	if strings.HasPrefix(word, "-") || strings.HasSuffix(word, "-") || strings.Contains(word, "--") {
		return "", ruleErr("O hífen só vale no meio da palavra, como em guarda-chuva.")
	}
	plain := fold(word)
	for _, w := range s.Windows {
		if w.Open {
			continue
		}
		other := fold(w.Word)
		name := strings.ToUpper(w.Word)
		if plain == other || (len(plain) >= 4 && len(other) >= 4 && (strings.Contains(plain, other) || strings.Contains(other, plain))) {
			return "", ruleErr(fmt.Sprintf("%s está na fachada: com a janela fechada, não vale a palavra nem um pedaço dela.", name))
		}
		// A short word turns up inside many others (mar in amargo), so it only counts at the
		// start, where it gives the window away (solar for sol).
		if len(other) < 4 && strings.HasPrefix(plain, other) {
			return "", ruleErr(fmt.Sprintf("A fofoca começa com %s, que está na fachada: não vale com a janela fechada.", name))
		}
	}
	return word, nil
}

// plainLetters maps Portuguese accented letters to plain ones.
var plainLetters = strings.NewReplacer(
	"á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a",
	"é", "e", "ê", "e", "è", "e", "ë", "e",
	"í", "i", "î", "i", "ì", "i", "ï", "i",
	"ó", "o", "ô", "o", "õ", "o", "ò", "o", "ö", "o",
	"ú", "u", "û", "u", "ù", "u", "ü", "u",
	"ç", "c", "ñ", "n", "-", "",
)

// fold lowercases and drops accents and hyphens, so "Café" and "cafe" are the same word.
func fold(w string) string { return plainLetters.Replace(strings.ToLower(w)) }

// stale refuses a move made before seeing what happened last.
func (s *State) stale(seen int) error {
	if seen != 0 && seen != s.Seq {
		return ruleErr("Alguém jogou antes de você. Olhe a fachada e tente de novo.")
	}
	return nil
}

func (s *State) open(p string, team, i, seen int) error {
	if s.Phase != PhaseGuess || team != s.Turn {
		return ruleErr("Não é a vez do seu grupo abrir janelas.")
	}
	if s.Teams[team].Fonte == p {
		return ruleErr("A Fonte já sabe tudo: quem abre as janelas são os vizinhos.")
	}
	if i < 0 || i >= len(s.Windows) {
		return ruleErr("Essa janela não existe.")
	}
	w := &s.Windows[i]
	if w.Open {
		return ruleErr("Essa janela já está aberta.")
	}
	if err := s.stale(seen); err != nil {
		return err
	}
	w.Open = true
	w.OpenBy = p
	s.Clue.Opened++
	s.Clue.Left--
	if w.Owner == TeamOwner(team) {
		s.Clue.Hits++
	}
	s.Clues[len(s.Clues)-1] = *s.Clue
	s.log(Event{Type: "open", Team: team, Player: p, Word: w.Word, Owner: w.Owner})

	switch w.Owner {
	case OwnerSindico:
		s.finish(1-team, "sindico")
		return nil
	case TeamOwner(team), TeamOwner(1 - team):
		// Opening a window of either group may finish that group's list.
		for t := range 2 {
			if s.Left(t) == 0 {
				s.finish(t, "all")
				return nil
			}
		}
	}
	if w.Owner != TeamOwner(team) || s.Clue.Left == 0 {
		s.nextTurn()
	}
	return nil
}

func (s *State) pass(p string, team, seen int) error {
	if s.Phase != PhaseGuess || team != s.Turn {
		return ruleErr("Não é a vez do seu grupo.")
	}
	if s.Teams[team].Fonte == p {
		return ruleErr("Quem passa a vez são os vizinhos.")
	}
	if s.Clue.Opened == 0 {
		return ruleErr("Abra pelo menos uma janela antes de passar a vez.")
	}
	if err := s.stale(seen); err != nil {
		return err
	}
	s.log(Event{Type: "pass", Team: team, Player: p})
	s.nextTurn()
	return nil
}

func (s *State) nextTurn() {
	s.Turn = 1 - s.Turn
	s.Phase = PhaseClue
	s.Clue = nil
}

func (s *State) finish(winner int, reason string) {
	s.Phase = PhaseOver
	s.Winner = winner
	s.Reason = reason
	s.Clue = nil
	s.log(Event{Type: "win", Team: winner, Reason: reason})
}
