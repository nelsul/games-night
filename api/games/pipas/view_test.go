package pipas

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// sees is every tile id in what a player receives, wherever it is.
func sees(t *testing.T, v View) map[int]bool {
	t.Helper()
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		t.Fatal(err)
	}
	out := map[int]bool{}
	var walk func(x any)
	walk = func(x any) {
		switch x := x.(type) {
		case []any:
			for _, y := range x {
				walk(y)
			}
		case map[string]any:
			if id, ok := x["id"].(float64); ok && x["s"] != nil {
				out[int(id)] = true
			}
			for k, y := range x {
				if ids, ok := y.([]any); ok && k == "placed" {
					for _, id := range ids {
						out[int(id.(float64))] = true
					}
				}
				walk(y)
			}
		}
	}
	walk(tree)
	return out
}

// Through a whole match, nobody ever receives a tile they shouldn't: not the basket's,
// not another hand's, not one drawn blind.
func TestViewKeepsTheSecrets(t *testing.T) {
	opts := DefaultOptions()
	s := setup(t, 4, opts)
	r := newRng()
	for s.Phase != PhaseOver {
		for _, p := range append(slices.Clone(s.Players), "someone else") {
			got := sees(t, ViewFor(s, p, t0))
			for _, tl := range s.Basket {
				if got[tl.ID] {
					t.Fatalf("%s sees %v in the basket", p, tl)
				}
			}
			for _, q := range s.Players {
				for _, tl := range s.Hands[q] {
					// What came off the varal was seen by everyone, and the log says so.
					if got[tl.ID] && q != p && !fromVaral(s, tl) {
						t.Fatalf("%s sees %v in %s's hand", p, tl, q)
					}
					if q == p && !got[tl.ID] {
						t.Fatalf("%s doesn't see their own %v", p, tl)
					}
				}
			}
		}
		must(t, s, s.Current(), *BotAction(s, s.Current(), t0, r), t0)
	}
	// It is over: the hands open for everyone.
	v := ViewFor(s, "p1", t0)
	for _, pv := range v.Players {
		if pv.Tiles != len(pv.Hand) {
			t.Fatalf("%+v", pv)
		}
	}
	if len(v.Standings) != 4 || v.Winner == "" || v.Deadline != nil || v.Day != 1 {
		t.Fatalf("%+v", v)
	}
}

func fromVaral(s *State, tl Tile) bool {
	return slices.ContainsFunc(s.Events, func(e Event) bool { return e.Tile != nil && e.Tile.ID == tl.ID })
}

func TestViewSaysWhatCanBeDone(t *testing.T) {
	s := scene(t, []string{"c1 c2 c3"}, "c4 b9", "g1")
	v := ViewFor(s, "p0", t0)
	if !reflect.DeepEqual(v.Me.Can, []string{"play", "draw"}) || v.Me.HasPlay == nil || !*v.Me.HasPlay {
		t.Fatalf("%+v", v.Me)
	}
	if v := ViewFor(s, "p1", t0); len(v.Me.Can) != 0 || v.Me.HasPlay != nil || v.Deadline == nil || v.Clock != 120 {
		t.Fatalf("%+v", v.Me)
	}
	s.Hands["p0"] = kites(900, "b9 g4")
	if v := ViewFor(s, "p0", t0); *v.Me.HasPlay {
		t.Fatal("nothing to play with a blue 9 and a gold 4")
	}
	s.Options.Tips = false
	if v := ViewFor(s, "p0", t0); v.Me.HasPlay != nil {
		t.Fatal("no tips, no hints")
	}
	s.Basket, s.Varal = nil, nil
	if v := ViewFor(s, "p0", t0); !reflect.DeepEqual(v.Me.Can, []string{"play", "pass"}) {
		t.Fatalf("%+v", v.Me)
	}
}

// Sets go out in reading order, with the wind's face.
func TestViewReadsTheSets(t *testing.T) {
	s := scene(t, nil, "c3 * c5 c9", "g1")
	must(t, s, "p0", play(t, s, "p0", "* c5 c3"), t0)
	v := ViewFor(s, "p1", t0)
	var got []string
	for i, f := range v.Sky[0].Faces {
		got = append(got, fmt.Sprintf("%s=%s", name(v.Sky[0].Tiles[i].Suit, v.Sky[0].Tiles[i].N), name(f.Suit, f.N)))
	}
	if v.Sky[0].Kind != Run || strings.Join(got, " ") != "c3=c3 *=c4 c5=c5" {
		t.Fatalf("%+v", v.Sky[0])
	}
}

// Screens loop over the lists: they go out as [] and never as null.
func TestViewHasNoNulls(t *testing.T) {
	opts := DefaultOptions()
	opts.Varal = false
	s := setup(t, 2, opts)
	for _, p := range []string{"p0", "p1", "x"} {
		raw, _ := json.Marshal(ViewFor(s, p, t0))
		if strings.Contains(string(raw), "null") {
			t.Fatalf("%s", raw)
		}
	}
}
