// Package folia is Folia: a street carnival for one person, played in the Games Night app,
// which draws it natively (mobile/ios/App/App/Games/folia). A confetti cannon shoots
// revelers up a street, arches multiply them, and they take the rival bloco's sound truck
// at the far end; ten streets make a run.
//
// The streets are played on the phone, in real time, so the phone is where they are
// decided: this package can't replay them. It keeps the run (the seed every street is laid
// out from, the streets taken, the score, the upgrades picked) and refuses what no run
// could be: a score above the most the streets taken can give, more upgrades than streets,
// streets taken faster than anyone can. That is why Folia is never ranked.
package folia

import (
	"math/rand/v2"
	"time"
)

const (
	MinPlayers = 1
	MaxPlayers = 1
	// Streets in a run. The same number is in the app (Folia.stages).
	Streets = 10
	// minStreet is less than the quickest a street can be taken: the walk up it alone takes longer.
	minStreet = 8 * time.Second
)

// Phases of a run.
const (
	PhaseRun  = "run"
	PhaseOver = "over"
)

// upgradeMax is every upgrade and its highest level (Folia.UpgradeKind in the app).
var upgradeMax = map[string]int{"rate": 4, "barrels": 2, "umbrella": 3, "heart": 3, "drums": 3, "glitter": 3}

// RuleError is a broken rule; its message is shown to players (Portuguese).
type RuleError struct{ Msg string }

func (e *RuleError) Error() string { return e.Msg }

func ruleErr(msg string) error { return &RuleError{Msg: msg} }

// State is a run.
type State struct {
	Player string `json:"player"`
	// Seed lays out the run's streets and the upgrades offered after each one. It fits a
	// JavaScript number, which carries it to the app.
	Seed uint32 `json:"seed"`
	// Cleared is how many streets are taken: the next one to play is Cleared+1.
	Cleared  int            `json:"cleared"`
	Score    int            `json:"score"`
	Upgrades map[string]int `json:"upgrades"`
	Phase    string         `json:"phase"`
	// Won: all the streets were taken.
	Won   bool      `json:"won"`
	Began time.Time `json:"began"`
}

// Action is what the phone reports: a street taken ("progress") or the end of the run
// ("end"), each with the run's totals so far, so a report that got lost doesn't matter.
type Action struct {
	Type     string         `json:"type"`
	Cleared  int            `json:"cleared"`
	Score    int            `json:"score"`
	Upgrades map[string]int `json:"upgrades"`
}

// MaxScore is the most a run can be worth with cleared streets taken: each street gives
// 400, 100 times its number, up to 450 for speed and up to 300 for the life left, and the
// street where the run ends up to 200 for how far it got (Folia.Run in the app).
func MaxScore(cleared int) int {
	total := 200
	for n := 1; n <= cleared; n++ {
		total += 400 + 100*n + 750
	}
	return total
}

// Setup starts a run for the room's one player.
func Setup(players []string, rng *rand.Rand, now time.Time) (*State, error) {
	if len(players) != 1 {
		return nil, ruleErr("Folia é para uma pessoa só.")
	}
	return &State{Player: players[0], Seed: rng.Uint32(), Upgrades: map[string]int{}, Phase: PhaseRun, Began: now}, nil
}

// Apply checks a report against what a run can be and takes it.
func Apply(s *State, userID string, a Action, now time.Time) error {
	if userID != s.Player {
		return ruleErr("Só quem está na folia pode jogar.")
	}
	if a.Type != "progress" && a.Type != "end" {
		return ruleErr("Ação inválida.")
	}
	if s.Phase == PhaseOver {
		// The same end told again: taking the last street already ended the run before the app's
		// own "end", and a phone that never got the answer sends its report once more.
		if a.Cleared == s.Cleared && a.Score == s.Score {
			return nil
		}
		return ruleErr("A folia já acabou.")
	}
	if a.Cleared < s.Cleared || a.Cleared > Streets || (a.Type == "progress" && a.Cleared == s.Cleared && a.Score != s.Score) {
		return ruleErr("Essa rua não confere com a sua folia.")
	}
	if a.Score < s.Score || a.Score > MaxScore(a.Cleared) {
		return ruleErr("Esses pontos não conferem com as ruas tomadas.")
	}
	if now.Sub(s.Began) < time.Duration(a.Cleared)*minStreet {
		return ruleErr("Ninguém toma ruas tão depressa.")
	}
	// An upgrade after each street but the last, never taken back.
	picks := 0
	for kind, level := range a.Upgrades {
		top, ok := upgradeMax[kind]
		if !ok || level < 0 || level > top {
			return ruleErr("Esse reforço não existe.")
		}
		picks += level
	}
	for kind, level := range s.Upgrades {
		if a.Upgrades[kind] < level {
			return ruleErr("Os reforços não conferem com a sua folia.")
		}
	}
	if picks > min(a.Cleared, Streets-1) {
		return ruleErr("São reforços demais para as ruas tomadas.")
	}

	s.Cleared, s.Score = a.Cleared, a.Score
	s.Upgrades = map[string]int{}
	for kind, level := range a.Upgrades {
		if level > 0 {
			s.Upgrades[kind] = level
		}
	}
	if a.Type == "end" || s.Cleared == Streets {
		s.Phase = PhaseOver
		s.Won = s.Cleared == Streets
	}
	return nil
}
