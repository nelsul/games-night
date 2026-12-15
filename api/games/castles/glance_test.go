package castles

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
	"time"
)

func TestGlanceWaitsOnWhoeverActs(t *testing.T) {
	s := setup(t, 3, DefaultOptions())
	g := GlanceAt(s)
	if g.Title != "3 de 3 lordes de pé" || g.Status != "Escolhendo a ação" {
		t.Fatalf("title %q status %q", g.Title, g.Status)
	}
	if len(g.Waiting) != 1 || g.Waiting["p0"] != waitTurn || !g.EndsAt.IsZero() || g.Progress != 0 {
		t.Fatalf("waiting %v ends %v progress %v", g.Waiting, g.EndsAt, g.Progress)
	}
	if rows := g.Rows["p1"]; len(rows) != 2 || rows[0].Value != "2 de pé" || rows[1].Value != "2 moedas" {
		t.Fatalf("rows %v", rows)
	}

	// A claim opens a window: everyone else may doubt, until the deadline.
	deal(s, "p0", Baron, Knight)
	must(t, s, "p0", Action{Type: Tax}, t0)
	g = GlanceAt(s)
	if g.Status != "Tributo: alguém duvida?" || g.Waiting["p1"] != waitDoubt || g.Waiting["p2"] != waitDoubt || g.Waiting["p0"] != "" {
		t.Fatalf("status %q waiting %v", g.Status, g.Waiting)
	}
	if !g.EndsAt.Equal(t0.Add(20 * time.Second)) {
		t.Fatalf("ends %v", g.EndsAt)
	}

	// Doubted and proved: the doubter picks the card to lose.
	must(t, s, "p1", Action{Type: "challenge"}, t0)
	g = GlanceAt(s)
	if g.Status != "Uma carta vai cair" || len(g.Waiting) != 1 || g.Waiting["p1"] != waitLose {
		t.Fatalf("status %q waiting %v", g.Status, g.Waiting)
	}
}

func TestGlanceAtTheEnd(t *testing.T) {
	g := GlanceAt(played(t))
	if g.Status != "Fim de jogo" || g.Progress != 1 || len(g.Waiting) != 0 {
		t.Fatalf("status %q progress %v waiting %v", g.Status, g.Progress, g.Waiting)
	}
	if g.Rows["p1"][0].Value != "Fora da partida" || g.Rows["p0"][0].Value != "1 de pé" {
		t.Fatalf("rows %v", g.Rows)
	}
}

// The actions' names are the same as on the web.
func TestKindNamesMatchTheWeb(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "..", "web", "src", "lib", "games", "castles", "types.ts"))
	if err != nil {
		t.Skip("web source not here:", err)
	}
	web := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^\s*(\w+): \{ name: '([^']+)'`).FindAllStringSubmatch(string(src), -1) {
		web[m[1]] = m[2]
	}
	for _, k := range Kinds {
		if kindNames[k] == "" || kindNames[k] != web[k] {
			t.Errorf("%s: %q here, %q on the web", k, kindNames[k], web[k])
		}
	}
}
