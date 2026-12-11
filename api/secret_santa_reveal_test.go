package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
)

func TestSantaCircle(t *testing.T) {
	for _, c := range []struct {
		start   string
		giftees map[string]string
		want    []string
	}{
		{"a", map[string]string{"a": "b", "b": "c", "c": "a"}, []string{"a", "b", "c"}},
		{"b", map[string]string{"a": "b", "b": "c", "c": "a"}, []string{"b", "c", "a"}},
		{"a", map[string]string{"a": "c", "b": "a", "c": "d", "d": "b"}, []string{"a", "c", "d", "b"}},
		// Not one circle through everyone: nothing to reveal.
		{"a", map[string]string{"a": "b", "b": "a", "c": "d", "d": "c"}, nil},
		{"a", map[string]string{"a": "b", "b": "", "c": "a"}, nil},
		{"a", map[string]string{"a": "b", "b": "c", "c": "b"}, nil},
		{"x", map[string]string{"a": "b", "b": "c", "c": "a"}, nil},
		{"a", map[string]string{"a": "x"}, nil},
	} {
		got, ok := santaCircle(c.start, c.giftees)
		if ok != (c.want != nil) || !slices.Equal(got, c.want) {
			t.Errorf("from %s through %v: %v %v, want %v", c.start, c.giftees, got, ok, c.want)
		}
	}
}

// revealWant is the reveal everyone should see at step, from the true circle, after it went as
// far as furthest: every pair up to there stays shown.
func revealWant(chain []string, step, furthest int) (current [2]string, revealed [][2]string) {
	n := len(chain)
	for k := range furthest / 2 {
		revealed = append(revealed, [2]string{chain[k], chain[(k+1)%n]})
	}
	if step > 0 && step < 2*n {
		k := (step - 1) / 2
		current[0] = chain[k]
		if step%2 == 0 {
			current[1] = chain[(k+1)%n]
		}
	}
	return current, revealed
}

func TestSantaRevealView(t *testing.T) {
	chain := []string{"o", "b", "c", "d"}
	people := map[string]PublicUser{}
	for _, id := range chain {
		people[id] = PublicUser{ID: id, Name: strings.ToUpper(id)}
	}
	n := len(chain)
	for step := 0; step <= 2*n; step++ {
		for furthest := step; furthest <= 2*n; furthest++ {
			r := santaRevealView(chain, step, furthest, people)
			canBack := step > 0 && step == furthest && step < 2*n
			if r.Step != step || r.Total != n || r.Done != (step == 2*n) || r.CanBack != canBack {
				t.Fatalf("step %d of %d: %+v", step, furthest, r)
			}
			cur, revealed := revealWant(chain, step, furthest)
			var got [][2]string
			for _, p := range r.Revealed {
				got = append(got, [2]string{p.Giver.ID, p.Giftee.ID})
			}
			if !slices.Equal(got, revealed) {
				t.Fatalf("step %d of %d: revealed %v, want %v", step, furthest, got, revealed)
			}
			switch {
			case cur[0] == "":
				if r.Current != nil {
					t.Fatalf("step %d of %d: current %+v, want none", step, furthest, r.Current)
				}
			case r.Current == nil || r.Current.Giver.ID != cur[0] || r.Current.Giver.Name != strings.ToUpper(cur[0]):
				t.Fatalf("step %d of %d: current %+v, want %s", step, furthest, r.Current, cur[0])
			case cur[1] == "" && r.Current.Giftee != nil, cur[1] != "" && (r.Current.Giftee == nil || r.Current.Giftee.ID != cur[1]):
				t.Fatalf("step %d of %d: current giftee %+v, want %q", step, furthest, r.Current.Giftee, cur[1])
			}
		}
	}
	// A furthest step behind the one on screen can't hide the pair on screen.
	if r := santaRevealView(chain, 4, 1, people); len(r.Revealed) != 2 || !r.CanBack {
		t.Errorf("furthest behind the step: %+v", r)
	}
	b, _ := json.Marshal(santaRevealView(chain, 0, 0, people))
	if string(b) != `{"step":0,"total":4,"done":false,"can_back":false,"current":null,"revealed":[]}` {
		t.Errorf("not started: %s", b)
	}
	b, _ = json.Marshal(santaRevealView(chain, 1, 1, people))
	if string(b) != `{"step":1,"total":4,"done":false,"can_back":true,"current":{"giver":{"id":"o","name":"O","handle":"","avatar_url":""},"giftee":null},"revealed":[]}` {
		t.Errorf("first turn: %s", b)
	}
}

// listenSanta opens a fake socket on a group's channel for someone; the function says how
// many group pokes came since it was last called.
func (st *santaTest) listenSanta(id, handle string) func() int {
	c := &client{userID: st.ids[handle], send: make(chan []byte, 64), kicked: make(chan struct{})}
	st.app.hub.add(santaChannel(id), c)
	return func() int {
		n := 0
		for {
			select {
			case b := <-c.send:
				if string(b) != `{"type":"santa"}` {
					st.t.Fatalf("group socket got %s", b)
				}
				n++
			default:
				return n
			}
		}
	}
}

// revealStep reads how far a group's reveal is: the step on screen and the furthest it reached.
func (st *santaTest) revealStep(id string) (step, furthest int) {
	st.t.Helper()
	if err := st.app.db.QueryRow(context.Background(), `SELECT reveal_step, reveal_max FROM secret_santas WHERE id = $1`, id).Scan(&step, &furthest); err != nil {
		st.t.Fatal(err)
	}
	return step, furthest
}

// revealMove is the body that moves a reveal from the step the page shows to another.
func revealMove(from, to int) string { return fmt.Sprintf(`{"from":%d,"to":%d}`, from, to) }

// revealCircle is the draw's circle from the organizer, as handles.
func revealCircle(pairs map[string]string, organizer string) []string {
	chain := []string{organizer}
	for len(chain) < len(pairs) {
		chain = append(chain, pairs[chain[len(chain)-1]])
	}
	return chain
}

// checkReveal reads everyone's view at step, after the reveal went as far as furthest: the same
// reveal for all, with exactly the pairs shown so far; the rest of the view as before, with only
// their own giftee. Someone only invited (outsider, if any) sees nothing of it.
func (st *santaTest) checkReveal(id string, members []string, pairs map[string]string, step, furthest int, outsider string) {
	t := st.t
	t.Helper()
	path := "/api/secret-santas/" + id
	chain := revealCircle(pairs, members[0])
	n := len(members)
	cur, revealed := revealWant(chain, step, furthest)
	for _, h := range members {
		body := st.do("GET", path, h, "", 200)
		var raw map[string]any
		_ = json.Unmarshal([]byte(body), &raw)
		if got := sortedKeys(raw); !slices.Equal(got, santaViewKeys) {
			t.Fatalf("step %d: %s's view has keys %v", step, h, got)
		}
		for _, m := range raw["members"].([]any) {
			if got := sortedKeys(m.(map[string]any)); !slices.Equal(got, []string{"avatar_url", "handle", "id", "is_organizer", "name", "wishlist"}) {
				t.Fatalf("step %d: %s sees a member with keys %v", step, h, got)
			}
		}
		rv, _ := raw["reveal"].(map[string]any)
		if got := sortedKeys(rv); !slices.Equal(got, []string{"can_back", "current", "done", "revealed", "step", "total"}) {
			t.Fatalf("step %d: %s's reveal has keys %v", step, h, got)
		}
		v := decodeAs[SecretSanta](t, body)
		if v.Giftee == nil || st.handleOf(v.Giftee.ID) != pairs[h] {
			t.Fatalf("step %d: %s's giftee %+v, want %s", step, h, v.Giftee, pairs[h])
		}
		r := v.Reveal
		canBack := step > 0 && step == furthest && step < 2*n
		if r.Step != step || r.Total != n || r.Done != (step == 2*n) || r.CanBack != canBack {
			t.Fatalf("step %d of %d: %s sees %+v", step, furthest, h, r)
		}
		var got [][2]string
		for _, p := range r.Revealed {
			got = append(got, [2]string{st.handleOf(p.Giver.ID), st.handleOf(p.Giftee.ID)})
			if p.Giver.Name == "" || p.Giftee.Name == "" {
				t.Fatalf("step %d: a pair without names: %+v", step, p)
			}
		}
		if !slices.Equal(got, revealed) {
			t.Fatalf("step %d of %d: %s sees the pairs %v, want %v", step, furthest, h, got, revealed)
		}
		switch {
		case cur[0] == "":
			if r.Current != nil {
				t.Fatalf("step %d: %s sees a current pair %+v", step, h, r.Current)
			}
		case r.Current == nil || st.handleOf(r.Current.Giver.ID) != cur[0]:
			t.Fatalf("step %d: %s sees the turn of %+v, want %s", step, h, r.Current, cur[0])
		case step%2 == 1 && r.Current.Giftee != nil:
			t.Fatalf("step %d: %s sees the giftee of a turn: %+v", step, h, r.Current.Giftee)
		case step%2 == 0 && (r.Current.Giftee == nil || st.handleOf(r.Current.Giftee.ID) != cur[1]):
			t.Fatalf("step %d: %s sees %+v as the shown giftee, want %s", step, h, r.Current.Giftee, cur[1])
		}
		// Whose turn it is was already known: the organizer first, then the last one shown.
		if r.Current != nil {
			known := r.Current.Giver.ID == st.ids[members[0]]
			for _, p := range r.Revealed {
				known = known || p.Giftee.ID == r.Current.Giver.ID
			}
			if !known {
				t.Fatalf("step %d: the turn of %s gives the circle away", step, st.handleOf(r.Current.Giver.ID))
			}
		}
	}
	if outsider != "" {
		if p := st.do("GET", path, outsider, "", 200); !strings.Contains(p, `"reveal":null`) || !strings.Contains(p, `"giftee":null`) {
			t.Fatalf("step %d: the invited preview %s", step, p)
		}
	}
}

func TestSantaReveal(t *testing.T) {
	st := newSantaTest(t, false)
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	members := []string{"ana", "bia", "caio", "duda", "edu"}
	st.add(g.ID, "ana", "bia", "caio", "duda", "edu")
	st.befriend("ana", "fabi")
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["fabi"]+`"}`, 200) // Fabi only previews
	moved := "A revelação já mudou. Veja a tela de novo."

	// Not drawn, even on the exchange day: no reveal.
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` WHERE id = $1`, g.ID)
	if v := st.get(g.ID, "ana"); v.Reveal != nil {
		t.Fatalf("a reveal before the draw: %+v", v.Reveal)
	}
	st.fails("POST", path+"/reveal", "ana", revealMove(0, 1), 409, "A revelação começa no dia da troca.")
	// Drawn, before the exchange day: no reveal either.
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` + 20 WHERE id = $1`, g.ID)
	st.do("POST", path+"/draw", "ana", "", 200)
	if v := st.get(g.ID, "bia"); v.Reveal != nil {
		t.Fatalf("a reveal before the exchange day: %+v", v.Reveal)
	}
	st.fails("POST", path+"/reveal", "ana", revealMove(0, 1), 409, "A revelação começa no dia da troca.")

	// The exchange day.
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` WHERE id = $1`, g.ID)
	pairs := st.pairs(g.ID, members...)
	n := len(members)
	check := func(step, furthest int) {
		t.Helper()
		st.checkReveal(g.ID, members, pairs, step, furthest, "fabi")
	}
	check(0, 0)

	// Only the organizer moves it; someone not in the group doesn't even see it.
	st.fails("POST", path+"/reveal", "bia", revealMove(0, 1), 403, "Só quem organiza pode fazer isso.")
	st.fails("POST", path+"/reveal", "fabi", revealMove(0, 1), 404, "Não encontramos esse amigo oculto.")
	for _, bad := range []string{`{}`, `{"to":1}`, `{"from":0}`, `{"from":0,"to":"1"}`, `{"from":"0","to":1}`} {
		st.fails("POST", path+"/reveal", "ana", bad, 400, "Requisição inválida.")
	}
	for _, bad := range []int{0, 2, -1, 2*n + 1, 100} {
		st.fails("POST", path+"/reveal", "ana", revealMove(0, bad), 409, moved)
	}
	// A page that shows another step than the real one is behind: refused, whatever it asks.
	for _, from := range []int{1, -1, 2 * n} {
		st.fails("POST", path+"/reveal", "ana", revealMove(from, 1), 409, moved)
	}

	poked := st.listenSanta(g.ID, "bia")
	inbox := st.listen("bia")
	for step := 1; step <= 2*n; step++ {
		r := decodeAs[SecretSanta](t, st.do("POST", path+"/reveal", "ana", revealMove(step-1, step), 200)).Reveal
		if r == nil || r.Step != step {
			t.Fatalf("moved to %d: %+v", step, r)
		}
		if got := poked(); got != 1 {
			t.Fatalf("step %d: %d pokes to the open pages", step, got)
		}
		if inbox() {
			t.Fatalf("step %d: the inbox was poked", step)
		}
		// A double tap: the same move again is refused, never skipping a step.
		st.fails("POST", path+"/reveal", "ana", revealMove(step-1, step), 409, moved)
		if got, furthest := st.revealStep(g.ID); got != step || furthest != step {
			t.Fatalf("after a double tap at %d: step %d of %d", step, got, furthest)
		}
		check(step, step)
		if step == 3 || step == 4 {
			// Back after a mis-tap: only the card on screen moves, every pair shown stays.
			st.do("POST", path+"/reveal", "ana", revealMove(step, step-1), 200)
			check(step-1, step)
			// Only once: a second step back is refused, and so is a stale "Próximo" asking for
			// the step before the one on screen.
			st.fails("POST", path+"/reveal", "ana", revealMove(step-1, step-2), 409, moved)
			st.fails("POST", path+"/reveal", "ana", revealMove(step, step-1), 409, moved)
			// On again.
			st.do("POST", path+"/reveal", "ana", revealMove(step-1, step), 200)
			check(step, step)
			poked()
		}
	}

	// The end: every pair, in the circle's order from the organizer, through everyone once.
	done := st.get(g.ID, "caio").Reveal
	if !done.Done || done.CanBack || done.Current != nil || len(done.Revealed) != n {
		t.Fatalf("done: %+v", done)
	}
	seen := map[string]bool{}
	for k, p := range done.Revealed {
		giver, giftee := st.handleOf(p.Giver.ID), st.handleOf(p.Giftee.ID)
		if (k == 0 && giver != "ana") || pairs[giver] != giftee || seen[giver] || done.Revealed[(k+1)%n].Giver.ID != p.Giftee.ID {
			t.Fatalf("the circle %+v", done.Revealed)
		}
		seen[giver] = true
	}
	// It is done for good: nothing moves it any more, not even one step back.
	for _, to := range []int{2*n - 1, 2 * n, 2*n + 1, 0} {
		st.fails("POST", path+"/reveal", "ana", revealMove(2*n, to), 409, moved)
	}
	check(2*n, 2*n)

	// Revelar todos: from anywhere straight to the end, the start included.
	for _, from := range []int{3, 0} {
		st.exec(`UPDATE secret_santas SET reveal_step = $2, reveal_max = $2 WHERE id = $1`, g.ID, from)
		st.do("POST", path+"/reveal", "ana", revealMove(from, 2*n), 200)
		check(2*n, 2*n)
	}
	// And it stays after the exchange day.
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` - 3 WHERE id = $1`, g.ID)
	check(2*n, 2*n)
	// The date can't move past today any more: that would hide every pair again.
	st.fails("PATCH", path, "ana", `{"exchange_on":"`+st.day(1)+`"}`, 409, "A revelação já começou: a troca não pode ir para depois de hoje.")
	st.do("PATCH", path, "ana", `{"note":"Foi ótimo"}`, 200)
	st.do("PATCH", path, "ana", `{"exchange_on":"`+st.day(0)+`"}`, 200)
	check(2*n, 2*n)

	// Undoing the draw, and drawing, start it over.
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` + 5 WHERE id = $1`, g.ID)
	if v := st.get(g.ID, "duda"); v.Reveal != nil {
		t.Fatalf("a reveal before the new exchange day: %+v", v.Reveal)
	}
	st.do("DELETE", path+"/draw", "ana", "", 200)
	if step, furthest := st.revealStep(g.ID); step != 0 || furthest != 0 {
		t.Fatalf("step %d of %d after undoing the draw", step, furthest)
	}
	st.exec(`UPDATE secret_santas SET reveal_step = 7, reveal_max = 9 WHERE id = $1`, g.ID)
	st.do("POST", path+"/draw", "ana", "", 200)
	if step, furthest := st.revealStep(g.ID); step != 0 || furthest != 0 {
		t.Fatalf("step %d of %d after drawing", step, furthest)
	}
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` WHERE id = $1`, g.ID)
	pairs = st.pairs(g.ID, members...)
	check(0, 0)

	// Nothing about the pairs was logged.
	for _, h := range members {
		if strings.Contains(st.logs.String(), st.ids[h]) {
			t.Fatalf("the log names a member: %s", st.logs.String())
		}
	}
}

// The organizer can't see the pairs alone and then wipe the trace: moving the date to today
// days before the exchange, revealing, going back and moving the date back.
func TestSantaRevealNoPeeking(t *testing.T) {
	st := newSantaTest(t, false)
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	members := []string{"ana", "bia", "caio", "duda"}
	st.add(g.ID, "ana", "bia", "caio", "duda")
	st.do("POST", path+"/draw", "ana", "", 200)
	pairs := st.pairs(g.ID, members...)
	n := len(members)
	moved := "A revelação já mudou. Veja a tela de novo."

	// Before the reveal starts, the date still moves freely.
	st.do("PATCH", path, "ana", `{"exchange_on":"`+st.day(0)+`"}`, 200)
	st.do("PATCH", path, "ana", `{"exchange_on":"`+st.day(20)+`"}`, 200)
	st.do("PATCH", path, "ana", `{"exchange_on":"`+st.day(0)+`"}`, 200)
	st.checkReveal(g.ID, members, pairs, 0, 0, "")

	// Up to the last turn: every pair but the last is shown, and the last follows from them.
	k := 2*n - 1
	for step := 1; step <= k; step++ {
		st.do("POST", path+"/reveal", "ana", revealMove(step-1, step), 200)
	}
	// One step back is fine; more are refused. Every member still gets every pair up to k.
	st.do("POST", path+"/reveal", "ana", revealMove(k, k-1), 200)
	for _, to := range []int{k - 2, 0} {
		st.fails("POST", path+"/reveal", "ana", revealMove(k-1, to), 409, moved)
	}
	st.checkReveal(g.ID, members, pairs, k-1, k, "")
	// The date can't go back to the real exchange day either.
	for _, days := range []int{1, 20} {
		st.fails("PATCH", path, "ana", `{"exchange_on":"`+st.day(days)+`"}`, 409, "A revelação já começou: a troca não pode ir para depois de hoje.")
	}
	st.checkReveal(g.ID, members, pairs, k-1, k, "")
	if step, furthest := st.revealStep(g.ID); step != k-1 || furthest != k {
		t.Fatalf("step %d of %d", step, furthest)
	}
	// Nor can the draw be undone, on the exchange day.
	st.fails("DELETE", path+"/draw", "ana", "", 409, "No dia da troca não dá mais para desfazer o sorteio.")

	// Even just starting it (no pair shown) and going back to the start keeps the date.
	h := st.create("bia", "Amigos", 20)
	hpath := "/api/secret-santas/" + h.ID
	st.add(h.ID, "bia", "caio", "duda")
	st.do("POST", hpath+"/draw", "bia", "", 200)
	st.do("PATCH", hpath, "bia", `{"exchange_on":"`+st.day(0)+`"}`, 200)
	st.do("POST", hpath+"/reveal", "bia", revealMove(0, 1), 200)
	st.do("POST", hpath+"/reveal", "bia", revealMove(1, 0), 200)
	st.fails("POST", hpath+"/reveal", "bia", revealMove(0, -1), 409, moved)
	st.fails("PATCH", hpath, "bia", `{"exchange_on":"`+st.day(5)+`"}`, 409, "A revelação já começou: a troca não pode ir para depois de hoje.")
}

// The group's socket: members only, a poke on connecting and on each change, and closed for
// whoever leaves the group.
func TestSantaSocket(t *testing.T) {
	st := newSantaTest(t, false)
	g := st.create("ana", "Família", 0)
	path := "/api/secret-santas/" + g.ID
	st.add(g.ID, "ana", "bia", "caio", "duda")
	st.befriend("ana", "edu")
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["edu"]+`"}`, 200)
	srv := httptest.NewServer(st.h)
	defer srv.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	dial := func(handle string) (*websocket.Conn, *http.Response, error) {
		h := http.Header{}
		h.Set("Cookie", sessionCookie+"=tok-"+handle)
		return websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+path+"/ws", &websocket.DialOptions{HTTPHeader: h})
	}
	read := func(c *websocket.Conn) string {
		t.Helper()
		_, b, err := c.Read(ctx)
		if err != nil {
			t.Fatalf("read: %v", err)
		}
		return string(b)
	}

	for _, h := range []string{"edu", "fabi"} { // invited, and not in it at all
		if c, resp, err := dial(h); err == nil || resp == nil || resp.StatusCode != 404 {
			if c != nil {
				c.CloseNow()
			}
			t.Fatalf("%s opened the group's socket: %v", h, err)
		}
	}

	bia, _, err := dial("bia")
	if err != nil {
		t.Fatal(err)
	}
	defer bia.CloseNow()
	if got := read(bia); got != `{"type":"santa"}` {
		t.Fatalf("on connecting: %s", got)
	}
	duda, _, err := dial("duda")
	if err != nil {
		t.Fatal(err)
	}
	defer duda.CloseNow()
	if got := read(duda); got != `{"type":"santa"}` {
		t.Fatalf("on connecting: %s", got)
	}
	// A change to the group pokes every open page.
	st.do("PATCH", path, "ana", `{"note":"Na casa da vó"}`, 200)
	for _, c := range []*websocket.Conn{bia, duda} {
		if got := read(c); got != `{"type":"santa"}` {
			t.Fatalf("after a change: %s", got)
		}
	}
	// Someone taken out is closed for good (4000: don't reconnect).
	st.do("DELETE", path+"/members/"+st.ids["duda"], "ana", "", 204)
	for {
		_, _, err := duda.Read(ctx)
		if err == nil {
			continue // a poke sent before the close
		}
		var ce websocket.CloseError
		if !errors.As(err, &ce) || ce.Code != closeLeft {
			t.Fatalf("taken out: %v", err)
		}
		break
	}
	if got := read(bia); got != `{"type":"santa"}` {
		t.Fatalf("after someone was taken out: %s", got)
	}

	// The reveal moves everyone's page.
	st.add(g.ID, "ana", "duda")
	read(bia) // her joining
	st.do("POST", path+"/draw", "ana", "", 200)
	read(bia) // the draw
	st.do("POST", path+"/reveal", "ana", revealMove(0, 1), 200)
	if got := read(bia); got != `{"type":"santa"}` {
		t.Fatalf("after a reveal step: %s", got)
	}
	bia.Close(websocket.StatusNormalClosure, "")
}
