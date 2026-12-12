package fofoca

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"slices"
	"testing"
)

// openOwn has group t's vizinho open n of the group's own windows.
func openOwn(t *testing.T, s *State, g, n int) {
	t.Helper()
	for range n {
		must(t, s, vizinho(s, g), Action{Type: "open", Window: windowOf(s, TeamOwner(g))})
	}
}

// wantEarned checks every player's achievements; players missing from want earn none.
func wantEarned(t *testing.T, s *State, want map[string][]string) {
	t.Helper()
	got := OutcomeOf(s).Earned
	for _, p := range s.Players {
		g, w := slices.Clone(got[p]), slices.Clone(want[p])
		slices.Sort(g)
		slices.Sort(w)
		if !slices.Equal(g, w) {
			t.Errorf("%s (group %d, fonte %v) earned %v, want %v", p, s.TeamOf(p), s.IsFonte(p), got[p], want[p])
		}
	}
	for p := range got {
		if s.TeamOf(p) < 0 {
			t.Errorf("%s isn't playing but earned %v", p, got[p])
		}
	}
}

func TestOutcomeOfAWin(t *testing.T) {
	s := setup(t, 5, 11)
	g := s.Turn
	if OutcomeOf(s) != nil {
		t.Fatal("an outcome before the match even started")
	}
	clue(t, s, MaxNumber)
	openOwn(t, s, g, FirstTeamWindows-1)
	if OutcomeOf(s) != nil {
		t.Fatal("an outcome one window before the end")
	}
	openOwn(t, s, g, 1)
	if s.Phase != PhaseOver || s.Winner != g {
		t.Fatalf("phase %s winner %d", s.Phase, s.Winner)
	}

	o := OutcomeOf(s)
	if !o.Ranked {
		t.Error("Fofoca has winners and losers: ranked")
	}
	if len(o.Results) != len(s.Players) {
		t.Fatalf("%d results for %d players", len(o.Results), len(s.Players))
	}
	for i, r := range o.Results {
		p := s.Players[i]
		if r.UserID != p {
			t.Fatalf("result %d is %s, want %s (seat order)", i, r.UserID, p)
		}
		team := s.TeamOf(p)
		wantPlace := 2
		if team == g {
			wantPlace = 1
		}
		if r.Place != wantPlace || r.Won != (team == g) || r.Team != TeamNames[team] || r.Score != nil {
			t.Errorf("%s (group %d): %+v", p, team, r)
		}
	}
	want := fmt.Sprintf("A %s achou todos os seus vizinhos; faltavam 8 para a %s", TeamNames[g], TeamNames[1-g])
	if o.Summary != want {
		t.Errorf("summary %q, want %q", o.Summary, want)
	}
}

func TestTeamNamesMatchTheScreens(t *testing.T) {
	if TeamNames != [2]string{"Turma do 301", "Turma do 302"} {
		t.Fatalf("team names %v", TeamNames)
	}
}

// A group that finds all 9 on its first clue earns nearly everything.
func TestAPerfectFirstTurn(t *testing.T) {
	s := setup(t, 4, 12)
	g := s.Turn
	clue(t, s, MaxNumber)
	openOwn(t, s, g, FirstTeamWindows)
	if s.Clues[0].Hits != FirstTeamWindows {
		t.Fatalf("clue %+v", s.Clues[0])
	}
	wantEarned(t, s, map[string][]string{
		fonte(s, g):   {achFonteConfiavel, achFofocaCerteira, achLavada},
		vizinho(s, g): {achChaveDeOuro, achOlhoDeLince, achLavada},
	})
	// Earned lists follow the catalog's order.
	if got := OutcomeOf(s).Earned[fonte(s, g)]; !slices.Equal(got, []string{achFonteConfiavel, achFofocaCerteira, achLavada}) {
		t.Errorf("order %v", got)
	}
}

func TestSindicoEnding(t *testing.T) {
	s := setup(t, 6, 13)
	g := s.Turn
	clue(t, s, 2)
	opener := vizinho(s, g)
	must(t, s, opener, Action{Type: "open", Window: windowOf(s, OwnerSindico)})

	o := OutcomeOf(s)
	want := fmt.Sprintf("A %s abriu a janela do síndico e a %s venceu", TeamNames[g], TeamNames[1-g])
	if o.Summary != want {
		t.Errorf("summary %q, want %q", o.Summary, want)
	}
	for _, r := range o.Results {
		if r.Won != (s.TeamOf(r.UserID) == 1-g) {
			t.Errorf("%+v", r)
		}
	}
	// Winning by the síndico isn't finding your neighbors: no Fonte confiável, no lavada.
	wantEarned(t, s, map[string][]string{opener: {achChamouSindico}})
}

// The other group opens the winners' last window.
func TestGolContra(t *testing.T) {
	s := setup(t, 4, 14)
	g := s.Turn
	clue(t, s, MaxNumber)
	openOwn(t, s, g, FirstTeamWindows-1)
	must(t, s, vizinho(s, g), Action{Type: "pass"})
	clue(t, s, 1)
	must(t, s, vizinho(s, 1-g), Action{Type: "open", Window: windowOf(s, TeamOwner(g))})
	if s.Phase != PhaseOver || s.Winner != g || s.Reason != "all" {
		t.Fatalf("phase %s winner %d reason %s", s.Phase, s.Winner, s.Reason)
	}

	want := fmt.Sprintf("A %s abriu a janela do último vizinho da %s e entregou a vitória", TeamNames[1-g], TeamNames[g])
	if got := OutcomeOf(s).Summary; got != want {
		t.Errorf("summary %q, want %q", got, want)
	}
	// 8 of 9 found by a clue of 9 isn't a Fofoca certeira, and nobody earns the Chave de ouro.
	wantEarned(t, s, map[string][]string{
		fonte(s, g):     {achFonteConfiavel, achLavada},
		vizinho(s, g):   {achOlhoDeLince, achLavada},
		vizinho(s, 1-g): {achGolContra},
	})
}

// Lavada no prédio needs 5 or more of the losers' neighbors still hidden.
func TestLavadaThreshold(t *testing.T) {
	for _, found := range []int{3, 4} {
		s := setup(t, 4, 15)
		g := s.Turn
		clue(t, s, MaxNumber)
		openOwn(t, s, g, FirstTeamWindows-1)
		must(t, s, vizinho(s, g), Action{Type: "pass"})
		clue(t, s, MaxNumber)
		openOwn(t, s, 1-g, found)
		must(t, s, vizinho(s, 1-g), Action{Type: "pass"})
		clue(t, s, 1)
		openOwn(t, s, g, 1)

		left := FirstTeamWindows - 1 - found
		want := fmt.Sprintf("A %s achou todos os seus vizinhos; faltavam %d para a %s", TeamNames[g], left, TeamNames[1-g])
		if got := OutcomeOf(s).Summary; got != want {
			t.Errorf("summary %q, want %q", got, want)
		}
		earned := map[string][]string{
			fonte(s, g):     {achFonteConfiavel},
			vizinho(s, g):   {achChaveDeOuro, achOlhoDeLince},
			vizinho(s, 1-g): nil,
		}
		if left >= 5 {
			earned[fonte(s, g)] = append(earned[fonte(s, g)], achLavada)
			earned[vizinho(s, g)] = append(earned[vizinho(s, g)], achLavada)
		}
		if found >= 4 {
			earned[vizinho(s, 1-g)] = []string{achOlhoDeLince}
		}
		wantEarned(t, s, earned)
	}
}

func TestSummaryWithOneNeighborLeft(t *testing.T) {
	s := setup(t, 4, 16)
	g := s.Turn
	clue(t, s, MaxNumber)
	openOwn(t, s, g, FirstTeamWindows-1)
	must(t, s, vizinho(s, g), Action{Type: "pass"})
	clue(t, s, MaxNumber)
	openOwn(t, s, 1-g, FirstTeamWindows-2)
	must(t, s, vizinho(s, 1-g), Action{Type: "pass"})
	clue(t, s, 1)
	openOwn(t, s, g, 1)
	want := fmt.Sprintf("A %s achou todos os seus vizinhos; faltava 1 para a %s", TeamNames[g], TeamNames[1-g])
	if got := OutcomeOf(s).Summary; got != want {
		t.Errorf("summary %q, want %q", got, want)
	}
}

// Fofoca certeira counts the group's own neighbors found for one clue of 3 or more; Olho
// de lince needs 4 own windows and no wrong one; Vizinho intrometido, 3 of the other's.
func TestCluesAndWindowsOfOneMatch(t *testing.T) {
	s := setup(t, 4, 17)
	g, h := s.Turn, 1-s.Turn
	nobody := func(p string) { must(t, s, p, Action{Type: "open", Window: windowOf(s, OwnerNobody)}) }
	theirs := func(p string, of int) { must(t, s, p, Action{Type: "open", Window: windowOf(s, TeamOwner(of))}) }

	clue(t, s, 3) // g: 3 of 3, then passes: certeira
	openOwn(t, s, g, 3)
	must(t, s, vizinho(s, g), Action{Type: "pass"})
	clue(t, s, 3) // h: 2 of 3, then one of g's: not certeira
	openOwn(t, s, h, 2)
	theirs(vizinho(s, h), g)
	clue(t, s, 2) // g: 1 own, then nobody home: g's vizinho now has a wrong window
	openOwn(t, s, g, 1)
	nobody(vizinho(s, g))
	clue(t, s, 1) // h: another of g's
	theirs(vizinho(s, h), g)
	clue(t, s, 1) // g: 1 own (5 in all, one wrong)
	openOwn(t, s, g, 1)
	must(t, s, vizinho(s, g), Action{Type: "pass"})
	clue(t, s, 1) // h: a third of g's
	theirs(vizinho(s, h), g)
	clue(t, s, 1) // g opens the síndico
	must(t, s, vizinho(s, g), Action{Type: "open", Window: windowOf(s, OwnerSindico)})

	if s.Phase != PhaseOver || s.Winner != h {
		t.Fatalf("phase %s winner %d", s.Phase, s.Winner)
	}
	if hits := []int{s.Clues[0].Hits, s.Clues[1].Hits, s.Clues[2].Hits}; !slices.Equal(hits, []int{3, 2, 1}) {
		t.Fatalf("hits %v", hits)
	}
	wantEarned(t, s, map[string][]string{
		fonte(s, g):   {achFofocaCerteira},
		vizinho(s, g): {achChamouSindico},
		vizinho(s, h): {achIntrometido},
	})
}

func TestOlhoDeLinceThreshold(t *testing.T) {
	for _, n := range []int{3, 4} {
		s := setup(t, 4, 18)
		g := s.Turn
		clue(t, s, n-1) // n-1 own, then one more (number + 1): the turn ends with no miss
		openOwn(t, s, g, n)
		clue(t, s, 1)
		must(t, s, vizinho(s, 1-g), Action{Type: "open", Window: windowOf(s, OwnerSindico)})
		want := map[string][]string{vizinho(s, 1-g): {achChamouSindico}}
		if n >= 4 {
			want[vizinho(s, g)] = []string{achOlhoDeLince}
			want[fonte(s, g)] = []string{achFofocaCerteira}
		}
		wantEarned(t, s, want)
	}
}

func TestIntrometidoThreshold(t *testing.T) {
	for _, n := range []int{2, 3} {
		s := setup(t, 4, 19)
		g, h := s.Turn, 1-s.Turn
		for range n {
			clue(t, s, 1) // g: nobody home
			must(t, s, vizinho(s, g), Action{Type: "open", Window: windowOf(s, OwnerNobody)})
			clue(t, s, 1) // h: one of g's
			must(t, s, vizinho(s, h), Action{Type: "open", Window: windowOf(s, TeamOwner(g))})
		}
		clue(t, s, 1)
		must(t, s, vizinho(s, g), Action{Type: "open", Window: windowOf(s, OwnerSindico)})
		want := map[string][]string{vizinho(s, g): {achChamouSindico}}
		if n >= 3 {
			want[vizinho(s, h)] = []string{achIntrometido}
		}
		wantEarned(t, s, want)
	}
}

var kebab = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func TestAchievementsCatalog(t *testing.T) {
	list := New().Achievements()
	if len(list) < 6 || len(list) > 8 {
		t.Errorf("%d achievements", len(list))
	}
	seen := map[string]bool{}
	for _, a := range list {
		if !kebab.MatchString(a.ID) || seen[a.ID] {
			t.Errorf("id %q: kebab-case and unique", a.ID)
		}
		seen[a.ID] = true
		if a.Name == "" || a.Description == "" {
			t.Errorf("%s: needs a name and a description", a.ID)
		}
	}
	// The caller gets its own copy.
	list[0].ID = "changed"
	if New().Achievements()[0].ID == "changed" {
		t.Error("Achievements shares its slice")
	}
}

// playRandom plays a whole match with random (legal) moves.
func playRandom(t *testing.T, s *State, rng *rand.Rand) {
	t.Helper()
	for s.Phase != PhaseOver {
		if OutcomeOf(s) != nil {
			t.Fatal("an outcome before the end")
		}
		if s.Phase == PhaseClue {
			clue(t, s, rng.IntN(MaxNumber)+1)
			continue
		}
		var vizinhos []string
		for _, p := range s.Teams[s.Turn].Players {
			if p != s.Teams[s.Turn].Fonte {
				vizinhos = append(vizinhos, p)
			}
		}
		p := vizinhos[rng.IntN(len(vizinhos))]
		if s.Clue.Opened > 0 && rng.IntN(4) == 0 {
			must(t, s, p, Action{Type: "pass"})
			continue
		}
		var closed []int
		for i, w := range s.Windows {
			if !w.Open {
				closed = append(closed, i)
			}
		}
		must(t, s, p, Action{Type: "open", Window: closed[rng.IntN(len(closed))]})
	}
}

func TestOutcomeOfRandomMatches(t *testing.T) {
	known := map[string]bool{}
	for _, a := range New().Achievements() {
		known[a.ID] = true
	}
	for seed := range uint64(400) {
		s := setup(t, MinPlayers+int(seed)%(MaxPlayers-MinPlayers+1), seed)
		playRandom(t, s, rand.New(rand.NewPCG(seed, 7)))
		o := OutcomeOf(s)
		if o == nil || !o.Ranked || o.Summary == "" || len(o.Results) != len(s.Players) {
			t.Fatalf("seed %d: %+v", seed, o)
		}
		winners := 0
		for i, r := range o.Results {
			team := s.TeamOf(s.Players[i])
			if r.UserID != s.Players[i] || r.Team != TeamNames[team] || r.Won != (team == s.Winner) || r.Won != (r.Place == 1) || (!r.Won && r.Place != 2) {
				t.Fatalf("seed %d: %+v", seed, r)
			}
			if r.Won {
				winners++
			}
		}
		if winners != len(s.Teams[s.Winner].Players) {
			t.Fatalf("seed %d: %d winners", seed, winners)
		}
		// Every match ends with exactly one of these three, for the vizinho who opened
		// the last window.
		enders := 0
		for p, ids := range o.Earned {
			if s.TeamOf(p) < 0 || len(ids) == 0 {
				t.Fatalf("seed %d: %s earned %v", seed, p, ids)
			}
			for i, id := range ids {
				if !known[id] || slices.Contains(ids[:i], id) {
					t.Fatalf("seed %d: %s earned %v", seed, p, ids)
				}
				if id == achChaveDeOuro || id == achGolContra || id == achChamouSindico {
					enders++
					if s.IsFonte(p) {
						t.Fatalf("seed %d: Fonte %s opened a window", seed, p)
					}
				}
			}
			if slices.Contains(ids, achFonteConfiavel) != (s.Reason == "all" && p == s.Teams[s.Winner].Fonte) {
				t.Fatalf("seed %d: %s earned %v (reason %s)", seed, p, ids, s.Reason)
			}
		}
		if enders != 1 {
			t.Fatalf("seed %d: %d ending achievements", seed, enders)
		}
	}
}
