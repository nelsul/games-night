package pipas

import (
	"testing"
	"time"
)

func TestGlance(t *testing.T) {
	s := scene(t, []string{"c1 c2 c3"}, "c4 c9", "g1", "g2 g3 g4")
	s.Flying["p2"] = false
	s.Basket = s.Basket[:1]
	g := GlanceAt(s)
	if g.Title != "1 pipa no cesto" || g.Status != "Menor mão: 1 pipa" || len(g.Waiting) != 1 || g.Waiting["p0"] != waitTurn {
		t.Fatalf("%+v", g)
	}
	if !g.EndsAt.Equal(t0.Add(120 * time.Second)) {
		t.Fatalf("ends %v", g.EndsAt)
	}
	if r := g.Rows["p0"]; len(r) != 2 || r[0].Value != "2 pipas" || r[1].Value != "feita" {
		t.Fatalf("%+v", r)
	}
	if r := g.Rows["p2"]; r[0].Value != "3 pipas" || r[1].Value != "ainda não" {
		t.Fatalf("%+v", r)
	}
	s.Options.Takeoff = 0
	if r := GlanceAt(s).Rows["p2"]; len(r) != 1 {
		t.Fatalf("a free takeoff isn't worth a row: %+v", r)
	}
}

func TestGlanceAtTheEnd(t *testing.T) {
	g := GlanceAt(flown(t))
	if g.Title != "Fim de jogo" || g.Status != "Fim de jogo" || g.Progress != 1 || len(g.Waiting) != 0 || !g.EndsAt.IsZero() {
		t.Fatalf("%+v", g)
	}
	if r := g.Rows["p0"]; len(r) != 1 || r[0].Value != "0 pipas" {
		t.Fatalf("%+v", r)
	}
}
