package manaux

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/nelsul/games-night/api/games"
)

func row(rows []games.Row, label string) string {
	for _, r := range rows {
		if r.Label == label {
			return r.Value
		}
	}
	return ""
}

// The lock screen waits on whoever plays now, calls them by their character and shows
// everyone their own cash and place.
func TestGlanceWaitsOnWhoeverPlays(t *testing.T) {
	s := started(t, 4) // boto, sauim, tucano, onca
	g := GlanceAt(s)
	if g.Title != "Rodada 1 de 20" || g.Status != "Vez do Boto" {
		t.Fatalf("title %q status %q", g.Title, g.Status)
	}
	if len(g.Waiting) != 1 || g.Waiting["p0"] != "Sua vez no Banco Manaux!" {
		t.Fatalf("waiting %v", g.Waiting)
	}
	if g.Progress != 1.0/20 || !g.EndsAt.IsZero() {
		t.Fatalf("progress %v ends %v", g.Progress, g.EndsAt)
	}
	if row(g.Shared, "Rio") != "Cheia" || row(g.Shared, "Líder") != "" {
		t.Fatalf("shared %v (nobody leads while everyone ties)", g.Shared)
	}
	if got := row(g.Rows["p1"], "Seu saldo"); got != "R$ 1,5 mi" {
		t.Fatalf("cash %q", got)
	}
	if got := row(g.Rows["p1"], "Sua posição"); got == "" {
		t.Fatalf("no place in %v", g.Rows["p1"])
	}

	// The Onça takes "da"; the richest one leads; the vazante shows.
	s.Turn = 3
	s.Players[2].Cash += 250 * K
	s.RiverFlip = true
	g = GlanceAt(s)
	if g.Status != "Vez da Onça" || g.Waiting["p3"] == "" || g.Waiting["p0"] != "" {
		t.Fatalf("status %q waiting %v", g.Status, g.Waiting)
	}
	if got := row(g.Shared, "Líder"); got != "Tucano · R$ 1,75 mi" {
		t.Fatalf("leader %q", got)
	}
	if got := row(g.Rows["p2"], "Sua posição"); got != "1º de 4" {
		t.Fatalf("leader's place %q", got)
	}
	if row(g.Shared, "Rio") != "Vazante" {
		t.Fatalf("shared %v", g.Shared)
	}
}

// Bots get no pushes, so the table never waits on them, even on their turn.
func TestGlanceNeverWaitsOnBots(t *testing.T) {
	s := started(t, 3)
	s.noteBots([]string{"p0", "p2", "someone-else"})
	if !slices.Equal(s.Bots, []string{"p0", "p2"}) {
		t.Fatalf("bots %v", s.Bots)
	}
	s.noteBots([]string{"p2"})
	if len(s.Bots) != 2 {
		t.Fatalf("bots noted twice: %v", s.Bots)
	}
	g := GlanceAt(s)
	if len(g.Waiting) != 0 || g.Status != "Vez do Boto" {
		t.Fatalf("waiting %v status %q", g.Waiting, g.Status)
	}
	s.Turn = 1
	if g := GlanceAt(s); g.Waiting["p1"] == "" {
		t.Fatalf("a person's turn: waiting %v", g.Waiting)
	}
}

// While characters are picked, the table waits on everyone who hasn't picked yet.
func TestGlanceWhilePicking(t *testing.T) {
	s, err := Setup(players(3), 12, rng(1), t0)
	if err != nil {
		t.Fatal(err)
	}
	s.noteBots([]string{"p2"})
	must(t, s, "p0", Action{Type: "pick", Char: "arara"})
	g := GlanceAt(s)
	if g.Title != "Rodada 1 de 12" || g.Status != "Escolhendo personagens" {
		t.Fatalf("title %q status %q", g.Title, g.Status)
	}
	if len(g.Waiting) != 1 || g.Waiting["p1"] != "Escolha seu personagem no Banco Manaux!" {
		t.Fatalf("waiting %v", g.Waiting)
	}
	if row(g.Rows["p0"], "Sua posição") != "" || row(g.Rows["p0"], "Seu saldo") == "" {
		t.Fatalf("rows %v", g.Rows["p0"])
	}
}

// The end shows who won once (no row repeats it), each player's place and worth, and a
// player who went broke sees it.
func TestGlanceAtTheEnd(t *testing.T) {
	s := started(t, 3)
	s.Players[1].Out = true
	s.Players[2].Cash += 900 * K
	must(t, s, "p0", Action{Type: "roll"})
	if err := Finish(s); err != nil {
		t.Fatal(err)
	}
	g := GlanceAt(s)
	if g.Title != "Fim de jogo" || g.Status != "Tucano venceu!" || g.Progress != 1 || len(g.Waiting) != 0 {
		t.Fatalf("status %q progress %v waiting %v", g.Status, g.Progress, g.Waiting)
	}
	if len(g.Shared) != 0 {
		t.Fatalf("shared %v", g.Shared)
	}
	if rows := g.Rows["p2"]; len(rows) != 2 || rows[0] != (games.Row{Label: "Sua posição", Value: "1º de 2"}) || rows[1] != (games.Row{Label: "Seu patrimônio", Value: money(s.Worth("p2"))}) {
		t.Fatalf("winner's rows %v", rows)
	}
	if got := row(g.Rows["p1"], "Seu saldo"); got != "Faliu" {
		t.Fatalf("broke player's row %q", got)
	}
}

// A lock screen shows at most 4 rows to anyone, shared ones first, each short enough
// that the hub never cuts it (40 letters).
func TestGlanceFitsFourRows(t *testing.T) {
	for _, s := range []*State{started(t, 6), started(t, 2)} {
		// The longest name leads, with a long amount: "Boi-bumbá · R$ 13,85 mi".
		s.Players[len(s.Players)-1].Cash += 12_345 * K
		for _, phase := range []string{PhasePick, PhaseRoll, PhaseBuy, PhaseDebt, PhaseDone, PhaseOver} {
			s.Phase = phase
			s.Winner = s.Players[len(s.Players)-1].ID
			g := GlanceAt(s)
			for _, p := range s.Players {
				rows := append(slices.Clone(g.Shared), g.Rows[p.ID]...)
				if n := len(rows); n > 4 || n == 0 {
					t.Fatalf("%s: %s sees %d rows", phase, p.ID, n)
				}
				for _, r := range rows {
					if utf8.RuneCountInString(r.Label) > 40 || utf8.RuneCountInString(r.Value) > 40 {
						t.Fatalf("%s: row too long: %+v", phase, r)
					}
				}
			}
		}
	}
}

// Money reads as on the game's screens (types.ts, money; the cases were run there),
// with non-breaking spaces.
func TestMoneyLikeTheScreens(t *testing.T) {
	for n, want := range map[int]string{
		0: "R$ 0", 999: "R$ 999", 1000: "R$ 1 mil", 1049: "R$ 1 mil", 1050: "R$ 1,1 mil", 1500: "R$ 1,5 mil",
		60000: "R$ 60 mil", 999950: "R$ 1.000 mil", 1000000: "R$ 1 mi", 1234567: "R$ 1,23 mi",
		1235000: "R$ 1,24 mi", 1999999: "R$ 2 mi", 12345678: "R$ 12,35 mi", 1234000000: "R$ 1.234 mi", -80000: "−R$ 80 mil",
	} {
		got := money(n)
		if strings.ReplaceAll(got, "\u00a0", " ") != want || strings.Contains(got, " ") {
			t.Errorf("money(%d) = %q, want %q", n, got, want)
		}
	}
}

// Every character has a name, the same as on the web.
func TestCharacterNamesMatchTheWeb(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "src", "lib", "games", "manaux", "art", "chars.ts"))
	if err != nil {
		t.Fatal(err)
	}
	web := map[string]string{}
	for _, m := range regexp.MustCompile(`id: '(\w+)',\s*name: '([^']+)'`).FindAllStringSubmatch(string(src), -1) {
		web[m[1]] = m[2]
	}
	for _, id := range Characters {
		if c, ok := characters[id]; !ok || c.name != web[id] {
			t.Errorf("%s: %q here, %q on the web", id, c.name, web[id])
		}
	}
	if len(characters) != len(Characters) {
		t.Errorf("%d names for %d characters", len(characters), len(Characters))
	}
}
