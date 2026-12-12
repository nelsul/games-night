package escala

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// playRound plays one whole round: everyone gives a clue, the table sorts itself right
// (or backwards, which is always wrong), reveals and moves on.
func playRound(t *testing.T, s *State, right bool) {
	t.Helper()
	clueAll(t, s)
	placeSorted(t, s, !right)
	for _, a := range []Action{{Type: "reveal"}, {Type: "next"}} {
		if err := Apply(s, "a", a, rng()); err != nil {
			t.Fatal(err)
		}
	}
}

// play runs a whole match with the given rounds right or wrong.
func play(t *testing.T, players int, rounds ...bool) *State {
	t.Helper()
	s := newMatch(t, players, len(rounds))
	for _, ok := range rounds {
		playRound(t, s, ok)
	}
	if s.Phase != PhaseOver {
		t.Fatalf("match should be over: %+v", s)
	}
	return s
}

// swapTheme has the table vote the theme away (a proposes, b and c say yes).
func swapTheme(t *testing.T, s *State, pass bool) {
	t.Helper()
	acts := []struct {
		p string
		a Action
	}{
		{"a", Action{Type: "swap_propose"}},
		{"b", Action{Type: "swap_vote", Yes: pass}},
		{"c", Action{Type: "swap_vote", Yes: pass}},
	}
	for _, x := range acts {
		if err := Apply(s, x.p, x.a, rng()); err != nil {
			t.Fatal(err)
		}
	}
	if s.Swap != nil || s.SwapOK != pass {
		t.Fatalf("the vote should have closed with %v: %+v", pass, s)
	}
}

func earnedBy(o *games.Outcome, p, id string) bool { return slices.Contains(o.Earned[p], id) }

// everyone reports whether all players earned id.
func everyone(o *games.Outcome, s *State, id string) bool {
	for _, p := range s.Players {
		if !earnedBy(o, p, id) {
			return false
		}
	}
	return true
}

// nobody reports whether no player earned id.
func nobody(o *games.Outcome, id string) bool {
	for _, ids := range o.Earned {
		if slices.Contains(ids, id) {
			return false
		}
	}
	return true
}

func TestNoOutcomeBeforeTheEnd(t *testing.T) {
	s := newMatch(t, 4, 3)
	if s.Outcome() != nil {
		t.Fatal("no outcome at the start")
	}
	playRound(t, s, true)
	playRound(t, s, true)
	clueAll(t, s)
	placeSorted(t, s, false)
	_ = Apply(s, "a", Action{Type: "reveal"}, rng())
	if s.Outcome() != nil {
		t.Fatal("no outcome while the last round is still on the table")
	}
	_ = Apply(s, "a", Action{Type: "next"}, rng())
	if s.Outcome() == nil {
		t.Fatal("the match is over")
	}
}

func TestOutcomeOfAFinishedMatch(t *testing.T) {
	s := play(t, 4, true, false, true)
	o := s.Outcome()
	if o.Ranked {
		t.Fatal("a cooperative game doesn't count for the ranking")
	}
	if len(o.Results) != 4 {
		t.Fatalf("one result per player: %+v", o.Results)
	}
	for i, r := range o.Results {
		if r.UserID != s.Players[i] {
			t.Fatalf("results in seat order: %+v", o.Results)
		}
		if r.Place != 0 || r.Team != "" || !r.Won || r.Score == nil || *r.Score != 2 {
			t.Fatalf("2 of 3 is a shared win with no places: %+v", r)
		}
	}
	if o.Summary != "O time acertou 2 de 3 rodadas" {
		t.Fatalf("summary %q", o.Summary)
	}
	for _, id := range []string{achPerfect, achSevenOK, achComeback, achNoneOK, achSwaps} {
		if !nobody(o, id) {
			t.Fatalf("%s should not be earned: %v", id, o.Earned)
		}
	}
}

func TestOutcomeWhenNothingWentRight(t *testing.T) {
	s := play(t, 4, false, false, false)
	o := s.Outcome()
	for _, r := range o.Results {
		if r.Won || r.Place != 0 || *r.Score != 0 {
			t.Fatalf("0 of 3 is a loss for everyone: %+v", r)
		}
	}
	if o.Summary != "O time não acertou nenhuma das 3 rodadas" {
		t.Fatalf("summary %q", o.Summary)
	}
	if !everyone(o, s, achNoneOK) || !nobody(o, achPerfect) {
		t.Fatalf("earned %v", o.Earned)
	}
}

// The table wins together with most rounds right: the end screen's two stars.
func TestTheTableWinsWithMostRoundsRight(t *testing.T) {
	for _, c := range []struct {
		rounds []bool
		won    bool
	}{
		{[]bool{true, false, false}, false},
		{[]bool{false, true, true}, true},
		{[]bool{true, true, false, false, false}, false},
		{[]bool{true, true, true, false, false}, true},
		{[]bool{true, true, true, false, false, false, false}, false},
		{[]bool{true, true, true, true, false, false, false}, true},
	} {
		o := play(t, 3, c.rounds...).Outcome()
		if o.Results[0].Won != c.won {
			t.Fatalf("%v: won %v, want %v", c.rounds, o.Results[0].Won, c.won)
		}
	}
}

func TestPerfectMatches(t *testing.T) {
	s := play(t, 5, true, true, true)
	o := s.Outcome()
	if o.Summary != "Sincronia perfeita: o time acertou as 3 rodadas" || !o.Results[0].Won {
		t.Fatalf("%+v", o)
	}
	if !everyone(o, s, achPerfect) || !nobody(o, achSevenOK) || !nobody(o, achNoneOK) {
		t.Fatalf("3 of 3: earned %v", o.Earned)
	}

	s = play(t, 3, true, true, true, true, true, true, true)
	o = s.Outcome()
	if !everyone(o, s, achPerfect) || !everyone(o, s, achSevenOK) {
		t.Fatalf("7 of 7: earned %v", o.Earned)
	}
	if s = play(t, 3, true, true, true, true, true, true, false); !nobody(s.Outcome(), achSevenOK) {
		t.Fatal("6 of 7 is not Mente coletiva")
	}
}

func TestComeback(t *testing.T) {
	s := play(t, 4, false, true, true)
	if o := s.Outcome(); !everyone(o, s, achComeback) {
		t.Fatalf("wrong, right, right: earned %v", o.Earned)
	}
	for _, rounds := range [][]bool{
		{true, false, true},
		{false, false, true},
		{false, true, true, true, false},
		{false, false, false},
	} {
		if o := play(t, 4, rounds...).Outcome(); !nobody(o, achComeback) {
			t.Fatalf("%v is no comeback: earned %v", rounds, o.Earned)
		}
	}
}

func TestThemeSwapsInAMatch(t *testing.T) {
	// Three passed votes, two in the first round and one in the second.
	s := newMatch(t, 4, 3)
	swapTheme(t, s, true)
	swapTheme(t, s, true)
	playRound(t, s, true)
	swapTheme(t, s, true)
	playRound(t, s, false)
	playRound(t, s, true)
	if s.themeSwaps() != 3 {
		t.Fatalf("theme swaps %d, want 3", s.themeSwaps())
	}
	if o := s.Outcome(); !everyone(o, s, achSwaps) {
		t.Fatalf("earned %v", o.Earned)
	}

	// A vote the table turned down changes nothing.
	s = newMatch(t, 4, 3)
	swapTheme(t, s, true)
	swapTheme(t, s, false)
	swapTheme(t, s, true)
	for range 3 {
		playRound(t, s, true)
	}
	if s.themeSwaps() != 2 {
		t.Fatalf("theme swaps %d, want 2", s.themeSwaps())
	}
	if o := s.Outcome(); !nobody(o, achSwaps) {
		t.Fatalf("earned %v", o.Earned)
	}
}

// over builds a finished match of a, b, c and d with the given revealed lines.
func over(rounds ...Reveal) *State {
	s := &State{Players: []string{"a", "b", "c", "d"}, Rounds: len(rounds), Round: len(rounds), Phase: PhaseOver, History: rounds}
	for i, r := range rounds {
		s.Used = append(s.Used, i)
		nums := map[string]int{}
		for j, p := range r.Line {
			nums[p] = r.Numbers[j]
		}
		s.Line, s.Numbers = r.Line, nums
		s.Results = append(s.Results, Result{OK: s.sorted()})
	}
	return s
}

func TestLoneCardOutOfPlace(t *testing.T) {
	o := over(
		Reveal{Line: []string{"a", "b", "c", "d"}, Numbers: []int{10, 50, 20, 30}}, // only b is out
		Reveal{Line: []string{"a", "b", "c", "d"}, Numbers: []int{40, 30, 20, 10}}, // three are out
		Reveal{Line: []string{"d", "c", "b", "a"}, Numbers: []int{5, 6, 7, 8}},     // right
	).Outcome()
	if !earnedBy(o, "b", achLoneCard) {
		t.Fatalf("b was the only card out of place: %v", o.Earned)
	}
	for _, p := range []string{"a", "c", "d"} {
		if earnedBy(o, p, achLoneCard) {
			t.Fatalf("%s was never alone out of place: %v", p, o.Earned)
		}
	}
}

// Played through, the card that jumped ahead of everyone is the one the reveal marks.
func TestLoneCardInAPlayedMatch(t *testing.T) {
	s := newMatch(t, 4, 3)
	playRound(t, s, true)
	clueAll(t, s)
	placeSorted(t, s, false)
	last := s.Line[len(s.Line)-1]
	if err := Apply(s, last, Action{Type: "place", Index: 0}, rng()); err != nil {
		t.Fatal(err)
	}
	_ = Apply(s, "a", Action{Type: "reveal"}, rng())
	_ = Apply(s, "a", Action{Type: "next"}, rng())
	playRound(t, s, true)
	o := s.Outcome()
	if !earnedBy(o, last, achLoneCard) {
		t.Fatalf("%s jumped the line alone: %v", last, o.Earned)
	}
	for _, p := range s.Players {
		if p != last && earnedBy(o, p, achLoneCard) {
			t.Fatalf("%s was in place: %v", p, o.Earned)
		}
	}
	if !nobody(o, achComeback) || !nobody(o, achPerfect) {
		t.Fatalf("earned %v", o.Earned)
	}
}

func TestExtremeNumbers(t *testing.T) {
	o := over(
		Reveal{Line: []string{"a", "b", "c"}, Numbers: []int{1, 2, 99}},
		Reveal{Line: []string{"d", "a", "b"}, Numbers: []int{3, 50, 100}},
	).Outcome()
	for p, want := range map[string]bool{"a": true, "b": true, "c": false, "d": false} {
		if earnedBy(o, p, achExtremity) != want {
			t.Fatalf("%s: earned %v", p, o.Earned)
		}
	}
}

func TestHistoryKeepsEveryRevealedLine(t *testing.T) {
	s := newMatch(t, 4, 3)
	swapTheme(t, s, true) // a new theme is no new line
	playRound(t, s, true)
	playRound(t, s, false)
	playRound(t, s, true)
	if len(s.History) != 3 {
		t.Fatalf("one line per round: %+v", s.History)
	}
	last := s.History[2]
	if !slices.Equal(last.Line, s.Line) {
		t.Fatalf("the last line is still on the table: %v vs %v", last.Line, s.Line)
	}
	for i, p := range last.Line {
		if last.Numbers[i] != s.Numbers[p] {
			t.Fatalf("numbers out of step with the line: %+v", last)
		}
	}
}

// A match that started before History was kept still has its last line at the end.
func TestMatchesWithoutHistoryUseTheLastLine(t *testing.T) {
	s := over(Reveal{Line: []string{"a", "b", "c", "d"}, Numbers: []int{1, 50, 20, 30}})
	s.History = nil
	o := s.Outcome()
	if !earnedBy(o, "b", achLoneCard) || !earnedBy(o, "a", achExtremity) {
		t.Fatalf("earned %v", o.Earned)
	}
}

func TestHistoryNeverReachesPhones(t *testing.T) {
	s := play(t, 3, true, false, true)
	raw, err := json.Marshal(ViewFor(s, "a"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "history") {
		t.Fatalf("the view should not carry the history: %s", raw)
	}
}

func TestAchievementsAreWellFormed(t *testing.T) {
	list := New().Achievements()
	if len(list) < 6 || len(list) > 8 {
		t.Fatalf("want 6 to 8 achievements, have %d", len(list))
	}
	kebab := regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	seen := map[string]bool{}
	for _, a := range list {
		if !kebab.MatchString(a.ID) || seen[a.ID] {
			t.Fatalf("bad or repeated id %q", a.ID)
		}
		seen[a.ID] = true
		if strings.TrimSpace(a.Name) == "" || strings.TrimSpace(a.Description) == "" {
			t.Fatalf("incomplete achievement %+v", a)
		}
	}
	list[0].ID = "changed"
	if New().Achievements()[0].ID == "changed" {
		t.Fatal("callers must not be able to change the list")
	}
}

// Random matches, swaps and lines included, only ever earn known achievements, and only
// for people at the table.
func TestEarnedIsAlwaysKnown(t *testing.T) {
	known := map[string]bool{}
	for _, a := range New().Achievements() {
		known[a.ID] = true
	}
	for seed := range uint64(300) {
		r := rand.New(rand.NewPCG(seed, 99))
		ps := make([]string, MinPlayers+r.IntN(MaxPlayers-MinPlayers+1))
		for i := range ps {
			ps[i] = string(rune('a' + i))
		}
		s, err := Setup(ps, Options{Rounds: []int{3, 5, 7}[r.IntN(3)]}, r, time.Now())
		if err != nil {
			t.Fatal(err)
		}
		do := func(p string, a Action) {
			if err := Apply(s, p, a, r); err != nil {
				t.Fatalf("seed %d: %s %+v: %v", seed, p, a, err)
			}
		}
		for s.Phase != PhaseOver {
			switch {
			case s.Swap != nil:
				for _, p := range s.Players {
					if s.Swap == nil {
						break // settled before everyone voted
					}
					if _, voted := s.Swap.Votes[p]; !voted {
						do(p, Action{Type: "swap_vote", Yes: r.IntN(3) > 0})
					}
				}
			case s.Phase == PhaseClues && s.Swaps < MaxSwapProposals && r.IntN(3) == 0:
				do(ps[r.IntN(len(ps))], Action{Type: "swap_propose"})
			case s.Phase == PhaseClues:
				for _, p := range s.Players {
					do(p, Action{Type: "clue", Text: "x"})
				}
			case s.Phase == PhaseOrder:
				for _, p := range s.Players {
					do(p, Action{Type: "place", Index: r.IntN(len(s.Line) + 1)})
				}
				do(ps[0], Action{Type: "reveal"})
			case s.Phase == PhaseReveal:
				do(ps[0], Action{Type: "next"})
			}
		}
		o := s.Outcome()
		if len(o.Results) != len(ps) || o.Ranked {
			t.Fatalf("seed %d: %+v", seed, o)
		}
		if len(s.History) != s.Rounds || s.themeSwaps() > s.Rounds*MaxSwapProposals {
			t.Fatalf("seed %d: history %d, swaps %d", seed, len(s.History), s.themeSwaps())
		}
		for p, ids := range o.Earned {
			if !s.has(p) || len(ids) == 0 {
				t.Fatalf("seed %d: earned for %q: %v", seed, p, ids)
			}
			for _, id := range ids {
				if !known[id] {
					t.Fatalf("seed %d: unknown achievement %q", seed, id)
				}
			}
		}
	}
}

// fakeRow and fakeDB stand in for the database: the game only reads one row.
type fakeRow struct {
	state []byte
	err   error
}

func (r fakeRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	*dest[0].(*[]byte) = r.state
	return nil
}

type fakeDB struct {
	row  fakeRow
	sql  string
	args []any
}

func (db *fakeDB) QueryRow(_ context.Context, sql string, args ...any) pgx.Row {
	db.sql, db.args = sql, args
	return db.row
}

func TestGameOutcomeReadsTheOpenMatch(t *testing.T) {
	ctx := context.Background()
	g := New()

	db := &fakeDB{row: fakeRow{err: pgx.ErrNoRows}}
	if o, err := g.Outcome(ctx, db, "room"); o != nil || err != nil {
		t.Fatalf("no match: %+v, %v", o, err)
	}
	if !strings.Contains(db.sql, "closed_at IS NULL") || db.args[0] != "room" {
		t.Fatalf("should read the room's open match: %s %v", db.sql, db.args)
	}

	playing, _ := json.Marshal(newMatch(t, 3, 3))
	if o, err := g.Outcome(ctx, &fakeDB{row: fakeRow{state: playing}}, "room"); o != nil || err != nil {
		t.Fatalf("still playing: %+v, %v", o, err)
	}

	done, _ := json.Marshal(play(t, 3, true, true, false))
	o, err := g.Outcome(ctx, &fakeDB{row: fakeRow{state: done}}, "room")
	if err != nil || o == nil || o.Summary != "O time acertou 2 de 3 rodadas" || len(o.Results) != 3 {
		t.Fatalf("finished: %+v, %v", o, err)
	}

	boom := errors.New("boom")
	if _, err := g.Outcome(ctx, &fakeDB{row: fakeRow{err: boom}}, "room"); !errors.Is(err, boom) {
		t.Fatalf("errors go up: %v", err)
	}
}
