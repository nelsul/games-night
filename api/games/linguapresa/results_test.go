package linguapresa

import (
	"math/rand/v2"
	"regexp"
	"slices"
	"testing"
	"time"
)

// table plays a match and keeps its log the way Act and BotStep write it.
type table struct {
	t   *testing.T
	s   *State
	log []logged
	at  time.Time
}

func newTable(t *testing.T, n int, o Options) *table {
	return &table{t: t, s: newMatch(t, n, o), at: t0}
}

func (tb *table) act(user string, a Action) {
	tb.t.Helper()
	do(tb.t, tb.s, user, a, tb.at)
	tb.log = append(tb.log, logged{User: user, Action: a})
}

// play runs the current turn: the narrator's team gets hits words, then each buzzer taps
// "Proibida!" once, and the narrator ends the turn.
func (tb *table) play(hits int, buzzers ...string) {
	tb.t.Helper()
	n := tb.s.Narrator()
	tb.act(n, Action{Type: "start"})
	tb.at = tb.at.Add(ReadTime + time.Second)
	for range hits {
		tb.act(n, Action{Type: "hit", Seq: tb.s.CardSeq})
		tb.at = tb.at.Add(time.Second)
	}
	for _, b := range buzzers {
		tb.act(b, Action{Type: "buzz", Seq: tb.s.CardSeq})
		tb.at = tb.at.Add(BuzzCooldown)
	}
	tb.act(n, Action{Type: "finish"})
}

// next moves the table on to the next turn (or the end).
func (tb *table) next() {
	tb.t.Helper()
	tb.act(tb.s.Players[0], Action{Type: "next"})
	tb.at = tb.at.Add(time.Minute)
}

func (tb *table) turn(hits int, buzzers ...string) {
	tb.t.Helper()
	tb.play(hits, buzzers...)
	tb.next()
}

// fix is the host moving a team's score by one point.
func (tb *table) fix(team, delta int) {
	tb.t.Helper()
	if err := Adjust(tb.s, team, delta); err != nil {
		tb.t.Fatal(err)
	}
	tb.log = append(tb.log, logged{User: tb.s.Players[0], Action: Action{Type: "score", Team: team, Delta: delta}})
}

// rival is someone on a team other than the one playing.
func (tb *table) rival(k int) string {
	ps := tb.s.Teams[(tb.s.ActiveTeam()+1)%len(tb.s.Teams)].Players
	return ps[k%len(ps)]
}

func (tb *table) outcome() map[string][]string {
	tb.t.Helper()
	if tb.s.Phase != PhaseOver {
		tb.t.Fatalf("the match is not over: turn %d of %d", tb.s.Turn, tb.s.Turns)
	}
	return outcomeOf(tb.s, tb.log).Earned
}

func has(earned map[string][]string, user, id string) bool { return slices.Contains(earned[user], id) }

// earners are the players who got the achievement id.
func earners(earned map[string][]string, id string) []string {
	var out []string
	for u, ids := range earned {
		if slices.Contains(ids, id) {
			out = append(out, u)
		}
	}
	slices.Sort(out)
	return out
}

func sorted(ps []string) []string {
	ps = slices.Clone(ps)
	slices.Sort(ps)
	return ps
}

func TestOutcomeOfAMatch(t *testing.T) {
	tb := newTable(t, 4, Options{})
	s := tb.s
	a1, b0 := s.Teams[0].Players[1], s.Teams[1].Players[0]
	if outcomeOf(s, nil) != nil {
		t.Fatal("no outcome before the match is over")
	}
	tb.turn(3)     // Rosa (a0): 3
	tb.turn(1, a1) // Dourado (b0): 1 hit, 1 buzz
	tb.turn(2, b0) // Rosa (a1): 2 hits, 1 buzz
	tb.turn(0)     // Dourado (b1): nothing
	o := outcomeOf(s, tb.log)
	if o == nil {
		t.Fatal("no outcome for a finished match")
	}
	if !o.Ranked {
		t.Error("Língua Presa is competitive: it counts for the ranking")
	}
	if o.Summary != "Time Rosa venceu por 4 a 0" {
		t.Errorf("summary = %q", o.Summary)
	}
	if len(o.Results) != len(s.Players) {
		t.Fatalf("%d results for %d players", len(o.Results), len(s.Players))
	}
	for i, r := range o.Results {
		if r.UserID != s.Players[i] {
			t.Fatalf("result %d is %s, want %s: results go in seat order", i, r.UserID, s.Players[i])
		}
		team := s.TeamOf(r.UserID)
		want := map[int]struct {
			place int
			won   bool
			name  string
			score int64
		}{0: {1, true, "Time Rosa", 4}, 1: {2, false, "Time Dourado", 0}}[team]
		if r.Place != want.place || r.Won != want.won || r.Team != want.name || r.Score == nil || *r.Score != want.score {
			t.Errorf("%s: place %d won %v team %q score %v, want %+v", r.UserID, r.Place, r.Won, r.Team, r.Score, want)
		}
	}
	// a0 and a1 win by 4, b1 narrated a turn without a hit; nobody else earns anything.
	if len(o.Earned) != 1 || !slices.Equal(o.Earned[s.Teams[1].Players[1]], []string{achTongueTied}) {
		t.Errorf("earned = %v", o.Earned)
	}
}

func TestPlacesAndTies(t *testing.T) {
	cases := []struct {
		scores  []int
		places  []int
		won     []bool
		summary string
	}{
		{[]int{5, 2, 2}, []int{1, 2, 2}, []bool{true, false, false}, "Time Rosa venceu com 5 pontos"},
		{[]int{2, 7, 3}, []int{3, 1, 2}, []bool{false, true, false}, "Time Dourado venceu com 7 pontos"},
		{[]int{4, 4, 1}, []int{1, 1, 3}, []bool{true, true, false}, "Empate entre os times Rosa e Dourado, com 4 pontos"},
		{[]int{1, 1, 1}, []int{1, 1, 1}, []bool{false, false, false}, "Empate entre os times Rosa, Dourado e Verde, com 1 ponto"},
		{[]int{-1, -2, -3}, []int{1, 2, 3}, []bool{true, false, false}, "Time Rosa venceu com -1 ponto"},
	}
	for _, c := range cases {
		s := newMatch(t, 6, Options{Mode: "pairs"})
		for i := range s.Teams {
			s.Teams[i].Score = c.scores[i]
		}
		s.Phase = PhaseOver
		o := outcomeOf(s, nil)
		if o.Summary != c.summary {
			t.Errorf("%v: summary %q, want %q", c.scores, o.Summary, c.summary)
		}
		for _, r := range o.Results {
			team := s.TeamOf(r.UserID)
			if r.Place != c.places[team] || r.Won != c.won[team] || *r.Score != int64(c.scores[team]) {
				t.Errorf("%v: team %d place %d won %v score %d", c.scores, team, r.Place, r.Won, *r.Score)
			}
		}
	}
	// Two teams level: a draw, nobody wins.
	s := newMatch(t, 4, Options{})
	s.Teams[0].Score, s.Teams[1].Score = 3, 3
	s.Phase = PhaseOver
	o := outcomeOf(s, nil)
	if o.Summary != "Empate entre os times Rosa e Dourado, com 3 pontos" {
		t.Errorf("summary %q", o.Summary)
	}
	for _, r := range o.Results {
		if r.Place != 1 || r.Won {
			t.Errorf("%s in a draw: place %d won %v", r.UserID, r.Place, r.Won)
		}
	}
}

func TestRapidFire(t *testing.T) {
	tb := newTable(t, 4, Options{})
	s := tb.s
	tb.turn(rapidFireHits)     // Rosa (a0)
	tb.turn(rapidFireHits - 1) // Dourado (b0)
	tb.turn(0)
	tb.turn(0)
	got := earners(tb.outcome(), achRapidFire)
	if !slices.Equal(got, []string{s.Teams[0].Players[0]}) {
		t.Fatalf("earners %v, want only the narrator with %d hits", got, rapidFireHits)
	}
}

func TestCleanSheet(t *testing.T) {
	tb := newTable(t, 4, Options{Laps: 2})
	s := tb.s
	a0, a1 := s.Teams[0].Players[0], s.Teams[0].Players[1]
	b0, b1 := s.Teams[1].Players[0], s.Teams[1].Players[1]
	tb.turn(3)     // a0
	tb.turn(6, a0) // b0: buzzed once, so no clean sheet; buzzing (a0) is fine
	tb.turn(4)     // a1: 4 hits in all, one short
	tb.turn(5)     // b1: 5 at once
	tb.turn(2)     // a0: 5 over two turns
	tb.turn(0)     // b0
	tb.turn(0)     // a1
	tb.turn(0)     // b1
	got := earners(tb.outcome(), achCleanSheet)
	if want := sorted([]string{a0, b1}); !slices.Equal(got, want) {
		t.Fatalf("earners %v, want %v (not a1 %s nor b0 %s)", got, want, a1, b0)
	}
}

func TestSnitch(t *testing.T) {
	tb := newTable(t, 6, Options{})
	s := tb.s
	// Team Rosa plays first; the people tapping are on Dourado.
	snitch, other := s.Teams[1].Players[0], s.Teams[1].Players[1]
	tb.turn(1, snitch, other, snitch)
	tb.turn(2)
	tb.turn(0, snitch)
	for s.Phase != PhaseOver {
		tb.turn(1)
	}
	o := tb.outcome()
	if got := earners(o, achSnitch); !slices.Equal(got, []string{snitch}) {
		t.Fatalf("earners %v, want %s with 3 taps (not %s with 1)", got, snitch, other)
	}
}

func TestTongueTied(t *testing.T) {
	tb := newTable(t, 4, Options{})
	s := tb.s
	tb.turn(1)
	// Skips and buzzes are not hits.
	n := s.Narrator()
	tb.act(n, Action{Type: "start"})
	tb.act(n, Action{Type: "skip", Seq: s.CardSeq})
	tb.at = tb.at.Add(ReadTime + time.Second)
	tb.act(tb.rival(0), Action{Type: "buzz", Seq: s.CardSeq})
	tb.at = tb.at.Add(time.Minute)
	tb.act(tb.rival(1), Action{Type: "time_up"})
	tb.next()
	tb.turn(2)
	tb.turn(1)
	if got := earners(tb.outcome(), achTongueTied); !slices.Equal(got, []string{n}) {
		t.Fatalf("earners %v, want %s", got, n)
	}
}

func TestMargins(t *testing.T) {
	cases := []struct {
		rosa, dourado int // hits on each team's two turns
		rout, thread  bool
	}{
		{5, 0, true, false},
		{4, 0, false, false},
		{3, 2, false, true},
		{2, 2, false, false},
		{0, 1, false, true},
	}
	for _, c := range cases {
		tb := newTable(t, 4, Options{})
		tb.turn(c.rosa)
		tb.turn(c.dourado)
		tb.turn(0)
		tb.turn(0)
		o := tb.outcome()
		for team, tm := range tb.s.Teams {
			winner := (team == 0 && c.rosa > c.dourado) || (team == 1 && c.dourado > c.rosa)
			for _, p := range tm.Players {
				if got := has(o, p, achRout); got != (winner && c.rout) {
					t.Errorf("%d x %d: %s lavada = %v", c.rosa, c.dourado, p, got)
				}
				if got := has(o, p, achByAThread); got != (winner && c.thread) {
					t.Errorf("%d x %d: %s por um fio = %v", c.rosa, c.dourado, p, got)
				}
			}
		}
	}
}

func TestComeback(t *testing.T) {
	t.Run("three behind, then wins", func(t *testing.T) {
		tb := newTable(t, 4, Options{})
		tb.turn(3) // Rosa 3 x 0
		tb.turn(2) // 3 x 2
		tb.turn(0)
		tb.turn(2) // 3 x 4
		o := tb.outcome()
		if got, want := earners(o, achComeback), sorted(tb.s.Teams[1].Players); !slices.Equal(got, want) {
			t.Fatalf("earners %v, want Dourado %v", got, want)
		}
	})
	t.Run("only two behind", func(t *testing.T) {
		tb := newTable(t, 4, Options{})
		tb.turn(2)
		tb.turn(1)
		tb.turn(0)
		tb.turn(2)
		if got := earners(tb.outcome(), achComeback); got != nil {
			t.Fatalf("earners %v, want nobody", got)
		}
	})
	t.Run("three behind only in the middle of a turn", func(t *testing.T) {
		tb := newTable(t, 4, Options{})
		tb.turn(3, tb.s.Teams[1].Players[0]) // 3 hits, then a buzz: 2 x 0 when the turn ends
		tb.turn(1)
		tb.turn(0)
		tb.turn(2) // 2 x 3
		if got := earners(tb.outcome(), achComeback); got != nil {
			t.Fatalf("earners %v, want nobody", got)
		}
	})
	t.Run("the host's fix counts", func(t *testing.T) {
		tb := newTable(t, 4, Options{})
		tb.play(2)
		tb.fix(0, 1) // the summary showed a hit that was not marked: 3 x 0
		tb.next()
		tb.turn(2)
		tb.turn(0)
		tb.turn(2) // 3 x 4
		if got, want := earners(tb.outcome(), achComeback), sorted(tb.s.Teams[1].Players); !slices.Equal(got, want) {
			t.Fatalf("earners %v, want Dourado %v", got, want)
		}
	})
	t.Run("three behind, and loses", func(t *testing.T) {
		tb := newTable(t, 4, Options{})
		tb.turn(3)
		tb.turn(1)
		tb.turn(1)
		tb.turn(2)
		if got := earners(tb.outcome(), achComeback); got != nil {
			t.Fatalf("earners %v, want nobody", got)
		}
	})
}

func TestInTheRed(t *testing.T) {
	tb := newTable(t, 4, Options{})
	s := tb.s
	tb.turn(1)
	tb.turn(0, tb.rival(0)) // Dourado -1
	tb.turn(0)
	tb.turn(0)
	if got, want := earners(tb.outcome(), achInTheRed), sorted(s.Teams[1].Players); !slices.Equal(got, want) {
		t.Fatalf("earners %v, want Dourado %v", got, want)
	}
}

var kebab = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func TestAchievementList(t *testing.T) {
	list := New().Achievements()
	if len(list) < 6 || len(list) > 8 {
		t.Errorf("%d achievements, want 6 to 8", len(list))
	}
	seen := map[string]bool{}
	for _, a := range list {
		if !kebab.MatchString(a.ID) {
			t.Errorf("id %q is not kebab-case", a.ID)
		}
		if seen[a.ID] {
			t.Errorf("id %q twice", a.ID)
		}
		seen[a.ID] = true
		if a.Name == "" || a.Description == "" {
			t.Errorf("%q needs a name and a description", a.ID)
		}
	}
}

// Random matches of every size and mode: the log replays to the state's score, every
// achievement earned is a known one, and places agree with wins.
func TestRandomMatches(t *testing.T) {
	known := map[string]bool{}
	for _, a := range New().Achievements() {
		known[a.ID] = true
	}
	seen := map[string]bool{}
	for seed := range uint64(300) {
		r := rand.New(rand.NewPCG(seed, 7))
		n := MinPlayers + r.IntN(MaxPlayers-MinPlayers+1)
		o := Options{Laps: 1 + r.IntN(2)}
		switch {
		case n%3 == 0 && n >= 6 && r.IntN(3) == 0:
			o.Mode = "trios"
		case n%2 == 0 && r.IntN(2) == 0:
			o.Mode = "pairs"
		}
		tb := newTable(t, n, o)
		for tb.s.Phase != PhaseOver {
			var buzzers []string
			for k := range r.IntN(4) {
				buzzers = append(buzzers, tb.rival(k))
			}
			tb.play(r.IntN(10), buzzers...)
			if r.IntN(5) == 0 {
				d := 1
				if r.IntN(2) == 0 {
					d = -1
				}
				tb.fix(r.IntN(len(tb.s.Teams)), d)
			}
			tb.next()
		}
		out := outcomeOf(tb.s, tb.log)
		h := replay(tb.s, tb.log)
		for i, tm := range tb.s.Teams {
			if h.score[i] != tm.Score {
				t.Fatalf("seed %d: team %d replays to %d, the state says %d", seed, i, h.score[i], tm.Score)
			}
		}
		for u, ids := range out.Earned {
			if !slices.Contains(tb.s.Players, u) {
				t.Fatalf("seed %d: %s earned %v but did not play", seed, u, ids)
			}
			for _, id := range ids {
				if !known[id] {
					t.Fatalf("seed %d: unknown achievement %q", seed, id)
				}
				seen[id] = true
			}
		}
		for _, res := range out.Results {
			if res.Won && res.Place != 1 {
				t.Fatalf("seed %d: %s won in place %d", seed, res.UserID, res.Place)
			}
			if res.Place < 1 || res.Team == "" || res.Score == nil {
				t.Fatalf("seed %d: incomplete result %+v", seed, res)
			}
		}
	}
	for id := range known {
		if !seen[id] {
			t.Errorf("no random match earned %q: is it reachable?", id)
		}
	}
}
