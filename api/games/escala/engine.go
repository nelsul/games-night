// Package escala is a cooperative guessing game. Every round each person gets a secret
// number from 1 to 100 and a theme (a scale, like "size of animals"). Everyone gives a
// clue that says how big their number is on that scale, without saying the number, and
// the table sorts itself from smallest to largest using only the clues.
package escala

import (
	"math/rand/v2"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MinPlayers    = 3
	MaxPlayers    = 16
	MaxClueRune   = 30
	DefaultRounds = 3
	// MaxSwapProposals is how many times per round the table may ask to change the theme.
	MaxSwapProposals = 3
)

// Phases of a round.
const (
	PhaseClues  = "clues"  // everyone writes a clue
	PhaseOrder  = "order"  // the table sorts the cards
	PhaseReveal = "reveal" // numbers are shown
	PhaseOver   = "over"
)

// RuleError is a broken rule; its message is shown to players (Portuguese).
type RuleError struct{ Msg string }

func (e *RuleError) Error() string { return e.Msg }

func ruleErr(msg string) error { return &RuleError{Msg: msg} }

// Options are the host's lobby settings.
type Options struct {
	Rounds int `json:"rounds"` // 3, 5 or 7
}

func (o Options) rounds() int {
	if o.Rounds == 0 {
		return DefaultRounds
	}
	return o.Rounds
}

// CheckLobby validates options while people are still joining.
func (o Options) CheckLobby() error {
	switch o.Rounds {
	case 0, 3, 5, 7:
		return nil
	}
	return ruleErr("Escolha 3, 5 ou 7 rodadas.")
}

// Result is how a finished round went.
type Result struct {
	Theme Theme `json:"theme"`
	OK    bool  `json:"ok"`
}

// Reveal is one round's line as the table saw it once the numbers were turned over, so
// it is public from then on. The state keeps every round's for achievements; phones
// never get it (they only see the current line).
type Reveal struct {
	Line    []string `json:"line"`
	Numbers []int    `json:"numbers"` // Numbers[i] is Line[i]'s number
}

// SwapVote is an open vote to change the round's theme. The proposer's vote is a yes.
type SwapVote struct {
	Proposer string          `json:"proposer"`
	Votes    map[string]bool `json:"votes"`
}

// State is a whole match, secrets included. It never leaves the server as is.
type State struct {
	Players []string          `json:"players"`
	Rounds  int               `json:"rounds"`
	Round   int               `json:"round"` // 0-based
	Phase   string            `json:"phase"`
	Theme   Theme             `json:"theme"`
	Numbers map[string]int    `json:"numbers"`
	Clues   map[string]string `json:"clues"`
	Line    []string          `json:"line"` // placed cards, left (smallest) to right
	Used    []int             `json:"used"` // theme indexes already played
	Results []Result          `json:"results"`
	Swap    *SwapVote         `json:"swap,omitempty"` // an open vote to change the theme
	Swaps   int               `json:"swaps"`          // proposals made this round
	SwapSeq int               `json:"swap_seq"`       // counts closed votes, so phones can announce them
	SwapOK  bool              `json:"swap_ok"`        // how the last closed vote ended
	// SwapBy is who closed the last vote before it was decided; empty when the votes did.
	SwapBy string `json:"swap_by,omitempty"`
	// StepAt is when the table got to this step (clues or order) of this round and theme.
	StepAt time.Time `json:"step_at,omitzero"`
	// Away is who the table went on without (standin.go), until they play again.
	Away []string `json:"away,omitempty"`
	// History is every round's revealed line, oldest first.
	History []Reveal `json:"history,omitempty"`
}

// Action is what a player sends.
type Action struct {
	// clue | place | reveal | next | swap_propose | swap_vote, and the two that depend on who
	// hosts (Game.Act): swap_cancel | stand_in
	Type string `json:"type"`
	Yes  bool   `json:"yes,omitempty"`
	Text string `json:"text,omitempty"`
	// Where a card goes: after someone's card ("" is the start of the line), so it lands where
	// the person meant even if the line moved meanwhile. Bots give the Index instead.
	After *string `json:"after,omitempty"`
	Index int     `json:"index,omitempty"`
	// Players is who stand_in plays for.
	Players []string `json:"players,omitempty"`
}

// Setup deals the first round.
func Setup(players []string, o Options, rng *rand.Rand, now time.Time) (*State, error) {
	if len(players) < MinPlayers || len(players) > MaxPlayers {
		return nil, ruleErr("Escala é para 3 a 16 pessoas.")
	}
	if err := o.CheckLobby(); err != nil {
		return nil, err
	}
	s := &State{Players: slices.Clone(players), Rounds: o.rounds(), StepAt: now}
	s.deal(rng)
	return s, nil
}

// pickTheme draws a theme that has not been played in this match yet.
func (s *State) pickTheme(rng *rand.Rand) {
	var free []int
	for i := range themes {
		if !slices.Contains(s.Used, i) {
			free = append(free, i)
		}
	}
	if len(free) == 0 {
		s.Used = nil
		for i := range themes {
			free = append(free, i)
		}
	}
	t := free[rng.IntN(len(free))]
	s.Used = append(s.Used, t)
	s.Theme = themes[t]
}

// deal starts a round: a new theme and a new secret number for everyone.
func (s *State) deal(rng *rand.Rand) {
	s.pickTheme(rng)
	nums := rng.Perm(100) // unique numbers, so there is always one right order
	s.Numbers = map[string]int{}
	for i, p := range s.Players {
		s.Numbers[p] = nums[i] + 1
	}
	s.Clues = map[string]string{}
	s.Line = nil
	s.Swap, s.Swaps = nil, 0
	s.Phase = PhaseClues
}

func (s *State) has(user string) bool { return slices.Contains(s.Players, user) }

// Apply runs one player's action.
func Apply(s *State, user string, a Action, rng *rand.Rand) error {
	if !s.has(user) {
		return ruleErr("Você não está nessa partida.")
	}
	s.Away = slices.DeleteFunc(s.Away, func(p string) bool { return p == user }) // they are back
	switch a.Type {
	case "clue":
		// A clue can be changed until the numbers are revealed.
		if s.Phase != PhaseClues && s.Phase != PhaseOrder {
			return ruleErr("Não é hora de dar dicas.")
		}
		text := strings.TrimSpace(a.Text)
		if text == "" {
			return ruleErr("Escreva uma dica.")
		}
		if utf8.RuneCountInString(text) > MaxClueRune {
			return ruleErr("A dica pode ter até 30 letras.")
		}
		if isNumber(text) {
			return ruleErr("A dica não pode ser um número. Dê um exemplo do tema.")
		}
		s.Clues[user] = text
		if s.Phase == PhaseClues && len(s.Clues) == len(s.Players) {
			s.Phase = PhaseOrder
		}
	case "place":
		if s.Phase != PhaseOrder {
			return ruleErr("Não é hora de ordenar.")
		}
		// Take the card out first, so moving it never counts its own old spot.
		line := slices.DeleteFunc(slices.Clone(s.Line), func(p string) bool { return p == user })
		at := a.Index
		if a.After != nil {
			at = 0
			if *a.After != "" {
				if at = slices.Index(line, *a.After) + 1; at == 0 {
					return ruleErr("Posição inválida.")
				}
			}
		}
		if at < 0 || at > len(line) {
			return ruleErr("Posição inválida.")
		}
		s.Line = slices.Insert(line, at, user)
	case "reveal":
		if s.Phase != PhaseOrder {
			return ruleErr("Ainda não dá para revelar.")
		}
		if s.Swap != nil {
			return ruleErr("Tem uma votação para trocar o tema aberta. Votem antes de revelar.")
		}
		if len(s.Line) != len(s.Players) {
			return ruleErr("Todo mundo precisa colocar sua carta antes.")
		}
		s.Results = append(s.Results, Result{Theme: s.Theme, OK: s.sorted()})
		s.History = append(s.History, s.reveal())
		s.Phase = PhaseReveal
	case "swap_propose":
		if s.Phase != PhaseClues && s.Phase != PhaseOrder {
			return ruleErr("Agora não dá para trocar o tema.")
		}
		if s.Swap != nil {
			return ruleErr("Já tem uma votação aberta.")
		}
		if s.Swaps >= MaxSwapProposals {
			return ruleErr("O grupo já pediu troca de tema vezes demais nesta rodada.")
		}
		s.Swaps++
		s.Swap = &SwapVote{Proposer: user, Votes: map[string]bool{user: true}}
		s.settleSwap(rng)
	case "swap_vote":
		if s.Swap == nil {
			return ruleErr("Não tem votação aberta.")
		}
		s.Swap.Votes[user] = a.Yes
		s.settleSwap(rng)
	case "next":
		if s.Phase != PhaseReveal {
			return ruleErr("A rodada ainda não terminou.")
		}
		s.Round++
		if s.Round >= s.Rounds {
			s.Phase = PhaseOver
			return nil
		}
		s.deal(rng)
	default:
		return ruleErr("Ação inválida.")
	}
	return nil
}

// settleSwap closes the open vote once its result cannot change: a majority of yes
// swaps the theme (and the table writes new clues); no yes majority possible, or a tie,
// keeps it. Numbers stay as they are.
func (s *State) settleSwap(rng *rand.Rand) {
	yes, no := 0, 0
	for _, v := range s.Swap.Votes {
		if v {
			yes++
		} else {
			no++
		}
	}
	n := len(s.Players)
	switch {
	case yes*2 > n:
		s.pickTheme(rng)
		s.Clues = map[string]string{}
		s.Line = nil
		s.Phase = PhaseClues
		s.closeSwap(true, "")
	case no*2 >= n:
		s.closeSwap(false, "")
	}
}

func (s *State) closeSwap(ok bool, by string) {
	s.Swap = nil
	s.SwapSeq++
	s.SwapOK, s.SwapBy = ok, by
}

// CancelSwap closes the open vote and keeps the theme: whoever asked for the change gave up,
// or the host ended it because someone never votes.
func CancelSwap(s *State, user string, isHost bool) error {
	if s.Swap == nil {
		return ruleErr("Não tem votação aberta.")
	}
	if s.Swap.Proposer != user && !isHost {
		return ruleErr("Só quem pediu a troca ou o host pode encerrar a votação.")
	}
	s.closeSwap(false, user)
	return nil
}

// Score is how many rounds the table sorted right. It is a team result: nobody loses.
func (s *State) Score() int {
	n := 0
	for _, r := range s.Results {
		if r.OK {
			n++
		}
	}
	return n
}

// reveal is the current line with its numbers, as the reveal shows it.
func (s *State) reveal() Reveal {
	r := Reveal{Line: slices.Clone(s.Line), Numbers: make([]int, len(s.Line))}
	for i, p := range s.Line {
		r.Numbers[i] = s.Numbers[p]
	}
	return r
}

// sorted reports whether the line runs from the smallest number to the largest.
func (s *State) sorted() bool {
	for i := 1; i < len(s.Line); i++ {
		if s.Numbers[s.Line[i-1]] > s.Numbers[s.Line[i]] {
			return false
		}
	}
	return true
}

// Misplaced marks the fewest cards that would have to move for the line to be in
// order: every card outside the longest run that is already increasing. In 77, 20, 69
// that is the 77, not the 20 and the 69.
func (s *State) Misplaced() map[string]bool {
	n := len(s.Line)
	length := make([]int, n) // longest increasing run ending at i
	prev := make([]int, n)
	best := -1
	for i, p := range s.Line {
		length[i], prev[i] = 1, -1
		for j := 0; j < i; j++ {
			if s.Numbers[s.Line[j]] < s.Numbers[p] && length[j]+1 > length[i] {
				length[i], prev[i] = length[j]+1, j
			}
		}
		if best < 0 || length[i] > length[best] {
			best = i
		}
	}
	keep := map[int]bool{}
	for i := best; i >= 0; i = prev[i] {
		keep[i] = true
	}
	out := map[string]bool{}
	for i, p := range s.Line {
		if !keep[i] {
			out[p] = true
		}
	}
	return out
}
