package fofoca

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"
)

var t0 = time.Date(2026, 12, 1, 21, 0, 0, 0, time.UTC)

func players(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("p%d", i)
	}
	return out
}

func setup(t *testing.T, n int, seed uint64) *State {
	t.Helper()
	s, err := Setup(players(n), rand.New(rand.NewPCG(seed, seed)), t0)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func must(t *testing.T, s *State, p string, a Action) {
	t.Helper()
	if err := Apply(s, p, a); err != nil {
		t.Fatalf("%s %+v: %v", p, a, err)
	}
}

func mustFail(t *testing.T, s *State, p string, a Action) {
	t.Helper()
	before, _ := json.Marshal(s)
	if err := Apply(s, p, a); err == nil {
		t.Fatalf("%s %+v: expected an error", p, a)
	}
	after, _ := json.Marshal(s)
	if string(before) != string(after) {
		t.Fatalf("%s %+v: a refused action changed the state", p, a)
	}
}

// fonte and vizinho of group t.
func fonte(s *State, t int) string { return s.Teams[t].Fonte }
func vizinho(s *State, t int) string {
	for _, p := range s.Teams[t].Players {
		if p != s.Teams[t].Fonte {
			return p
		}
	}
	return ""
}

// windowOf is a closed window owned by owner.
func windowOf(s *State, owner string) int {
	for i, w := range s.Windows {
		if w.Owner == owner && !w.Open {
			return i
		}
	}
	return -1
}

// clue gives a clue that can't clash with the board.
func clue(t *testing.T, s *State, n int) {
	t.Helper()
	must(t, s, fonte(s, s.Turn), Action{Type: "clue", Word: "zzqx", Number: n})
}

func TestWordsAreUsable(t *testing.T) {
	seen := map[string]bool{}
	for _, w := range Words {
		if seen[w] {
			t.Errorf("%q twice", w)
		}
		seen[w] = true
		if w != strings.ToLower(w) || strings.ContainsAny(w, " ") || utf8.RuneCountInString(w) > 12 {
			t.Errorf("%q: lower case, one word, at most 12 letters", w)
		}
	}
	if len(Words) < 200 {
		t.Errorf("only %d words", len(Words))
	}
}

func TestSetupSplitsGroupsAndHidesNeighbors(t *testing.T) {
	for n := MinPlayers; n <= MaxPlayers; n++ {
		s := setup(t, n, uint64(n))
		a, b := len(s.Teams[0].Players), len(s.Teams[1].Players)
		if a+b != n || a-b > 1 || b-a > 1 {
			t.Fatalf("%d people: groups of %d and %d", n, a, b)
		}
		for g := range 2 {
			if !slices.Contains(s.Teams[g].Players, s.Teams[g].Fonte) {
				t.Fatalf("group %d's Fonte isn't in it", g)
			}
		}
		count := map[string]int{}
		words := map[string]bool{}
		for _, w := range s.Windows {
			count[w.Owner]++
			words[w.Word] = true
		}
		if len(s.Windows) != Windows || len(words) != Windows {
			t.Fatalf("%d windows, %d different words", len(s.Windows), len(words))
		}
		if count[TeamOwner(s.Turn)] != 9 || count[TeamOwner(1-s.Turn)] != 8 || count[OwnerSindico] != 1 || count[OwnerNobody] != 7 {
			t.Fatalf("owners: %v (turn %d)", count, s.Turn)
		}
		if s.Phase != PhaseClue {
			t.Fatal("starts with a clue")
		}
	}
	if _, err := Setup(players(3), rand.New(rand.NewPCG(1, 1)), t0); err == nil {
		t.Fatal("3 people accepted")
	}
	if _, err := Setup(players(13), rand.New(rand.NewPCG(1, 1)), t0); err == nil {
		t.Fatal("13 people accepted")
	}
}

func TestOnlyTheFonteOfThePlayingGroupGivesTheClue(t *testing.T) {
	s := setup(t, 6, 1)
	mustFail(t, s, vizinho(s, s.Turn), Action{Type: "clue", Word: "praia", Number: 2})
	mustFail(t, s, fonte(s, 1-s.Turn), Action{Type: "clue", Word: "praia", Number: 2})
	mustFail(t, s, "stranger", Action{Type: "clue", Word: "praia", Number: 2})
	mustFail(t, s, vizinho(s, s.Turn), Action{Type: "open", Window: 0})
	for _, bad := range []Action{
		{Type: "clue", Word: "duas palavras", Number: 1},
		{Type: "clue", Word: "a", Number: 1},
		{Type: "clue", Word: "r2d2", Number: 1},
		{Type: "clue", Word: "--", Number: 1},
		{Type: "clue", Word: "a-", Number: 1},
		{Type: "clue", Word: "-zzqx", Number: 1},
		{Type: "clue", Word: "zzqx-", Number: 1},
		{Type: "clue", Word: "zz--qx", Number: 1},
		{Type: "clue", Word: "zzqx", Number: 0},
		{Type: "clue", Word: "zzqx", Number: 10},
	} {
		mustFail(t, s, fonte(s, s.Turn), bad)
	}
	must(t, s, fonte(s, s.Turn), Action{Type: "clue", Word: "  Fofoqueira ", Number: 2})
	if s.Phase != PhaseGuess || s.Clue.Word != "fofoqueira" || s.Clue.Left != 3 {
		t.Fatalf("clue: %+v", s.Clue)
	}
}

func TestClueCantGiveAClosedWindowAway(t *testing.T) {
	s := setup(t, 4, 2)
	s.Windows[0].Word = "guarda-chuva"
	s.Windows[1].Word = "pão"
	for _, w := range []string{"Guarda-Chuva", "guardachuva", "chuva", "PAO", "pão"} {
		mustFail(t, s, fonte(s, s.Turn), Action{Type: "clue", Word: w, Number: 1})
	}
	// Once the window is open, the word is free to use.
	s.Windows[1].Open = true
	must(t, s, fonte(s, s.Turn), Action{Type: "clue", Word: "pão", Number: 1})
}

func TestClueCantStartWithAShortClosedWord(t *testing.T) {
	s := setup(t, 4, 2)
	for i := range s.Windows {
		s.Windows[i].Word = fmt.Sprintf("xyzw%c", 'a'+i)
	}
	s.Windows[0].Word = "sol"
	s.Windows[1].Word = "avó"
	for _, w := range []string{"sol", "solar", "SOLAR", "avocado", "avô"} {
		mustFail(t, s, fonte(s, s.Turn), Action{Type: "clue", Word: w, Number: 1})
	}
	err := Apply(s, fonte(s, s.Turn), Action{Type: "clue", Word: "solar", Number: 1})
	if err == nil || !strings.Contains(err.Error(), "SOL,") {
		t.Fatalf("the refusal should name the window: %v", err)
	}
	// Elsewhere in the word it's a coincidence, and an open window's word is free.
	for _, w := range []string{"girassol", "solar"} {
		if w == "solar" {
			s.Windows[0].Open = true
		}
		if _, err := s.checkClue(w); err != nil {
			t.Fatalf("%s: %v", w, err)
		}
	}
}

func TestCompoundWordsAreClues(t *testing.T) {
	s := setup(t, 4, 2)
	for i := range s.Windows {
		s.Windows[i].Word = fmt.Sprintf("xyzw%c", 'a'+i)
	}
	for _, w := range []string{"beija-flor", "pão-de-ló", "Couve-Flor"} {
		if got, err := s.checkClue(w); err != nil || got != strings.ToLower(w) {
			t.Errorf("%s: %q, %v", w, got, err)
		}
	}
}

func TestSkipTurnOnceNobodyMoves(t *testing.T) {
	s := setup(t, 4, 9)
	g := s.Turn
	refused := func(idle time.Duration) {
		t.Helper()
		before, _ := json.Marshal(s)
		err := SkipTurn(s, "p0", idle)
		if after, _ := json.Marshal(s); err == nil || string(before) != string(after) {
			t.Fatalf("idle %v: %v", idle, err)
		}
	}
	refused(SkipAfter - time.Second)
	// The Fonte is gone.
	if err := SkipTurn(s, "p0", SkipAfter); err != nil {
		t.Fatal(err)
	}
	if s.Turn != 1-g || s.Phase != PhaseClue {
		t.Fatalf("turn %d phase %s", s.Turn, s.Phase)
	}
	if e := s.Events[len(s.Events)-1]; e.Type != "skip" || e.Team != g || e.Player != "p0" {
		t.Fatalf("event %+v", e)
	}
	// The vizinho is gone: no window needs to be open.
	clue(t, s, 2)
	if err := SkipTurn(s, "p0", 2*SkipAfter); err != nil {
		t.Fatal(err)
	}
	if s.Turn != g || s.Phase != PhaseClue || s.Clue != nil || len(s.Clues) != 1 {
		t.Fatalf("turn %d phase %s clue %+v", s.Turn, s.Phase, s.Clue)
	}
	s.finish(g, "all")
	refused(2 * SkipAfter)
}

func TestOpeningOwnWindowsKeepsTheTurnUntilTheNumberPlusOne(t *testing.T) {
	s := setup(t, 4, 3)
	g := s.Turn
	clue(t, s, 1)
	must(t, s, vizinho(s, g), Action{Type: "open", Window: windowOf(s, TeamOwner(g))})
	if s.Turn != g || s.Phase != PhaseGuess || s.Clue.Left != 1 {
		t.Fatalf("after one right: turn %d phase %s %+v", s.Turn, s.Phase, s.Clue)
	}
	mustFail(t, s, fonte(s, g), Action{Type: "open", Window: windowOf(s, TeamOwner(g))})
	must(t, s, vizinho(s, g), Action{Type: "open", Window: windowOf(s, TeamOwner(g))})
	if s.Turn != 1-g || s.Phase != PhaseClue || s.Clue != nil {
		t.Fatalf("number+1 used: turn %d phase %s", s.Turn, s.Phase)
	}
	if s.Left(g) != 7 || len(s.Clues) != 1 || s.Clues[0].Opened != 2 {
		t.Fatalf("left %d clues %+v", s.Left(g), s.Clues)
	}
}

func TestWrongWindowsEndTheTurn(t *testing.T) {
	s := setup(t, 4, 4)
	g := s.Turn
	clue(t, s, 3)
	must(t, s, vizinho(s, g), Action{Type: "open", Window: windowOf(s, OwnerNobody)})
	if s.Turn != 1-g {
		t.Fatal("nobody home should end the turn")
	}
	clue(t, s, 3)
	// The other group opens one of g's windows: it counts for g, and the turn ends.
	before := s.Left(g)
	must(t, s, vizinho(s, 1-g), Action{Type: "open", Window: windowOf(s, TeamOwner(g))})
	if s.Turn != g || s.Left(g) != before-1 {
		t.Fatalf("turn %d, left %d (was %d)", s.Turn, s.Left(g), before)
	}
}

func TestSindicoLosesOnTheSpot(t *testing.T) {
	s := setup(t, 5, 5)
	g := s.Turn
	clue(t, s, 2)
	must(t, s, vizinho(s, g), Action{Type: "open", Window: windowOf(s, OwnerSindico)})
	if s.Phase != PhaseOver || s.Winner != 1-g || s.Reason != "sindico" {
		t.Fatalf("phase %s winner %d reason %s", s.Phase, s.Winner, s.Reason)
	}
	mustFail(t, s, fonte(s, s.Turn), Action{Type: "clue", Word: "zzqx", Number: 1})
}

func TestFindingAllYourNeighborsWins(t *testing.T) {
	s := setup(t, 4, 6)
	g := s.Turn
	for s.Phase != PhaseOver {
		if s.Phase == PhaseClue {
			clue(t, s, MaxNumber)
			continue
		}
		// whoever is playing opens g's windows (the other group helps by mistake)
		must(t, s, vizinho(s, s.Turn), Action{Type: "open", Window: windowOf(s, TeamOwner(g))})
	}
	if s.Winner != g || s.Reason != "all" || s.Left(g) != 0 {
		t.Fatalf("winner %d reason %s left %d", s.Winner, s.Reason, s.Left(g))
	}
}

func TestPassNeedsOneWindow(t *testing.T) {
	s := setup(t, 4, 7)
	g := s.Turn
	clue(t, s, 2)
	mustFail(t, s, vizinho(s, g), Action{Type: "pass"})
	must(t, s, vizinho(s, g), Action{Type: "open", Window: windowOf(s, TeamOwner(g))})
	mustFail(t, s, fonte(s, g), Action{Type: "pass"})
	mustFail(t, s, vizinho(s, 1-g), Action{Type: "pass"})
	must(t, s, vizinho(s, g), Action{Type: "pass"})
	if s.Turn != 1-g || s.Phase != PhaseClue {
		t.Fatal("pass should hand the turn over")
	}
	mustFail(t, s, vizinho(s, s.Turn), Action{Type: "open", Window: 99})
}

func TestAMoveMadeBeforeTheLastOneIsRefused(t *testing.T) {
	s := setup(t, 6, 10)
	g := s.Turn
	p := vizinho(s, g)
	clue(t, s, 3)
	before := s.Seq
	must(t, s, p, Action{Type: "open", Window: windowOf(s, TeamOwner(g)), Seq: before})
	// The second tap of a double "Abrir", or a teammate who hadn't seen the window open.
	mustFail(t, s, p, Action{Type: "pass", Seq: before})
	mustFail(t, s, p, Action{Type: "open", Window: windowOf(s, TeamOwner(g)), Seq: before})
	if v := ViewFor(s, p, 0); v.Events[len(v.Events)-1].Seq != s.Seq {
		t.Fatalf("the last event a phone sees should be %d", s.Seq)
	}
	must(t, s, p, Action{Type: "open", Window: windowOf(s, TeamOwner(g)), Seq: s.Seq})
	// A page from before seq existed doesn't send it.
	must(t, s, p, Action{Type: "pass"})
}

func TestViewHidesTheKeyFromNeighbors(t *testing.T) {
	s := setup(t, 6, 8)
	g := s.Turn
	clue(t, s, 2)
	opened := windowOf(s, TeamOwner(g))
	must(t, s, vizinho(s, g), Action{Type: "open", Window: opened})
	for _, p := range s.Players {
		v := ViewFor(s, p, 0)
		known := 0
		for i, w := range v.Windows {
			if w.Owner != "" {
				known++
				if w.Owner != s.Windows[i].Owner {
					t.Fatalf("%s sees a wrong owner", p)
				}
			}
		}
		switch {
		case s.IsFonte(p) && known != Windows:
			t.Fatalf("Fonte %s sees %d owners", p, known)
		case !s.IsFonte(p) && known != 1:
			t.Fatalf("neighbor %s sees %d owners, want only the open window", p, known)
		}
		if v.MyTeam != s.TeamOf(p) || v.IsFonte != s.IsFonte(p) {
			t.Fatalf("%s: team %d fonte %v", p, v.MyTeam, v.IsFonte)
		}
	}
	if v := ViewFor(s, "stranger", 0); v.MyTeam != -1 || v.Windows[0].Owner != "" && !s.Windows[0].Open {
		t.Fatal("a stranger sees the key")
	}
	// Once it's over, everyone sees the whole building.
	s.finish(g, "all")
	for _, w := range ViewFor(s, vizinho(s, 1-g), 0).Windows {
		if w.Owner == "" {
			t.Fatal("key still hidden after the end")
		}
	}
}
