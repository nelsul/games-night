package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nelsul/games-night/api/games"
)

// fakeClock is a clock the test moves by hand.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) add(d time.Duration) {
	c.mu.Lock()
	c.t = c.t.Add(d)
	c.mu.Unlock()
}

// fakePusher records every push; tokens in gone answer as phones that went away.
type fakePusher struct {
	mu     sync.Mutex
	alerts []sentAlert
	acts   []sentActivity
	starts []sentStart
	gone   map[string]bool
	// noDeadline counts pushes sent without a deadline of at most pushTimeout.
	noDeadline int
}

func (f *fakePusher) checkDeadline(ctx context.Context) {
	if d, ok := ctx.Deadline(); !ok || time.Until(d) > pushTimeout {
		f.noDeadline++
	}
}

type sentAlert struct {
	device Device
	m      PushMessage
}

type sentActivity struct {
	token   string
	sandbox bool
	p       ActivityPush
}

func (f *fakePusher) Push(ctx context.Context, d Device, m PushMessage) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.checkDeadline(ctx)
	f.alerts = append(f.alerts, sentAlert{d, m})
	if f.gone[d.Token] {
		return errGoneDevice
	}
	return nil
}

type sentStart struct {
	token   string
	sandbox bool
	s       ActivityStart
}

func (f *fakePusher) StartActivity(ctx context.Context, token string, sandbox bool, s ActivityStart) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.checkDeadline(ctx)
	f.starts = append(f.starts, sentStart{token, sandbox, s})
	if f.gone[token] {
		return errGoneDevice
	}
	return nil
}

func (f *fakePusher) started() []sentStart {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sentStart(nil), f.starts...)
}

func (f *fakePusher) PushActivity(ctx context.Context, token string, sandbox bool, p ActivityPush) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.checkDeadline(ctx)
	f.acts = append(f.acts, sentActivity{token, sandbox, p})
	if f.gone[token] {
		return errGoneDevice
	}
	return nil
}

// alertsTo is every notification sent to one phone.
func (f *fakePusher) alertsTo(token string) []PushMessage {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []PushMessage
	for _, a := range f.alerts {
		if a.device.Token == token {
			out = append(out, a.m)
		}
	}
	return out
}

func (f *fakePusher) activities() []sentActivity {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]sentActivity(nil), f.acts...)
}

// pushTest is the real API with pushes on: a fake Pusher, a fake clock (the loop and the hub
// both use it) and games whose glance the test sets.
type pushTest struct {
	*santaTest
	pusher *fakePusher
	clock  *fakeClock

	mu       sync.Mutex
	glancers bool                     // games get the test's Glancer; otherwise none has one
	glances  map[string]*games.Glance // by room id
}

// testGlancer is a real game whose glance the test decides.
type testGlancer struct {
	games.Engine
	pt *pushTest
}

func (g testGlancer) Glance(_ context.Context, _ games.Querier, roomID string) (*games.Glance, error) {
	g.pt.mu.Lock()
	defer g.pt.mu.Unlock()
	return g.pt.glances[roomID], nil
}

// plainGame is a real game without a Glancer, even if the real one has one.
type plainGame struct{ games.Engine }

func newPushTest(t *testing.T) *pushTest {
	t.Helper()
	pt := &pushTest{santaTest: newSantaTest(t, false), pusher: &fakePusher{gone: map[string]bool{}},
		clock: &fakeClock{t: time.Now()}, glances: map[string]*games.Glance{}}
	pt.app.hub.now = pt.clock.now
	pt.app.hub.started = pt.clock.now()
	pt.app.push = newPushes(pt.pusher, pt.clock.now)
	// Every push has its own short deadline: one slow phone can't hold the loop up.
	t.Cleanup(func() {
		pt.pusher.mu.Lock()
		defer pt.pusher.mu.Unlock()
		if pt.pusher.noDeadline > 0 {
			t.Errorf("%d pushes without a deadline of at most %v", pt.pusher.noDeadline, pushTimeout)
		}
	})
	pt.app.engines = func(id string) (games.Engine, bool) {
		e, ok := findEngine(id)
		if !ok {
			return nil, false
		}
		pt.mu.Lock()
		defer pt.mu.Unlock()
		if pt.glancers {
			return testGlancer{e, pt}, true
		}
		return plainGame{e}, true
	}
	return pt
}

func (pt *pushTest) useGlancers() {
	pt.mu.Lock()
	pt.glancers = true
	pt.mu.Unlock()
}

// glance sets a room's glance and tells the loop the room changed.
func (pt *pushTest) glance(roomID string, g *games.Glance) {
	pt.mu.Lock()
	pt.glances[roomID] = g
	pt.mu.Unlock()
	pt.app.roomChanged(roomID)
}

func (pt *pushTest) step() { pt.app.pushStep(context.Background()) }

// device registers a phone for someone.
func (pt *pushTest) device(handle, token, platform string) {
	pt.t.Helper()
	pt.do("POST", "/api/me/devices", handle, `{"token":"`+token+`","platform":"`+platform+`","app":"com.nelsul.gamesnight","sandbox":false}`, 200)
}

// playing makes a room of game where host and the others play a match that just started.
func (pt *pushTest) playing(game, host string, others ...string) (code, roomID string) {
	pt.t.Helper()
	v := decodeAs[RoomView](pt.t, pt.do("POST", "/api/rooms", host, `{"game":"`+game+`"}`, 201))
	for _, h := range others {
		pt.do("POST", "/api/rooms/"+v.Code+"/join", h, "", 200)
	}
	pt.do("POST", "/api/rooms/"+v.Code+"/start", host, "", 200)
	return v.Code, pt.roomID(v.Code)
}

func (pt *pushTest) roomID(code string) string {
	pt.t.Helper()
	var id string
	if err := pt.app.db.QueryRow(context.Background(), `SELECT id FROM rooms WHERE code = $1 AND status <> 'closed'`, code).Scan(&id); err != nil {
		pt.t.Fatal(err)
	}
	return id
}

// connect opens a socket on the room for someone (as the hub sees it); the returned func closes it.
func (pt *pushTest) connect(roomID, handle string) func() {
	c := &client{userID: pt.ids[handle], send: make(chan []byte, 16), kicked: make(chan struct{})}
	pt.app.hub.add(roomID, c)
	return func() { pt.app.hub.remove(roomID, c) }
}

func (pt *pushTest) count(sql string, args ...any) int {
	pt.t.Helper()
	var n int
	if err := pt.app.db.QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		pt.t.Fatal(err)
	}
	return n
}

// Phone tokens for the tests: APNs tokens are hex, FCM ones have a ":".
var (
	tokAna  = strings.Repeat("a1", 32)
	tokBia  = "bia-fcm:APA91b" + strings.Repeat("x", 40)
	tokCaio = strings.Repeat("c3", 32)
	tokDuda = strings.Repeat("d4", 32)
)

func TestTurnPushAwayRule(t *testing.T) {
	pt := newPushTest(t)
	pt.useGlancers()
	pt.device("ana", tokAna, "ios")
	pt.device("bia", tokBia, "android")
	code, room := pt.playing("capybaras", "ana", "bia")
	pt.step()
	if got := pt.pusher.alertsTo(tokBia); len(got) != 1 || !strings.Contains(got[0].Body, "começou") {
		t.Fatalf("bia, away from the room, should hear the match started: %+v", got)
	}
	turns := func(token string) int {
		n := 0
		for _, m := range pt.pusher.alertsTo(token) {
			if strings.HasPrefix(m.Body, "Sua vez") {
				n++
			}
		}
		return n
	}

	// Bia's turn: she has had no socket on the room since the server started.
	waitBia := &games.Glance{Title: "Rodada 1", Status: "Vez de bia", Waiting: map[string]string{pt.ids["bia"]: "Sua vez nas Capivaras!"}}
	pt.glance(room, waitBia)
	pt.step()
	pt.clock.add(19 * time.Second)
	pt.step()
	if n := turns(tokBia); n != 0 {
		t.Fatalf("pushed after 19 s: %d", n)
	}
	pt.clock.add(2 * time.Second)
	pt.step()
	got := pt.pusher.alertsTo(tokBia)
	if turns(tokBia) != 1 {
		t.Fatalf("after 21 s: %+v", got)
	}
	m := got[len(got)-1]
	if m.Title != "Crazy Capybaras" || m.Body != "Sua vez nas Capivaras!" || m.Path != "/sala/"+code || m.Channel != "jogo" ||
		m.Thread != "sala-"+code || m.Collapse != "sala-"+code || !m.Expires.After(pt.clock.now()) {
		t.Fatalf("turn push %+v", m)
	}

	// Once per turn: more changes, a long wait, even a restart of the loop.
	pt.glance(room, waitBia)
	pt.clock.add(time.Minute)
	pt.step()
	pt.app.push.mu.Lock()
	clear(pt.app.push.acts)
	pt.app.push.mu.Unlock()
	pt.app.roomChanged(room)
	pt.clock.add(time.Minute)
	pt.step()
	if n := turns(tokBia); n != 1 {
		t.Fatalf("%d turn pushes for one turn", n)
	}

	// Bots and people outside the room are never waited on here.
	pt.exec(`INSERT INTO room_players (room_id, user_id) SELECT $1, id FROM users WHERE is_bot LIMIT 1`, room)
	var bot string
	if err := pt.app.db.QueryRow(context.Background(), `SELECT p.user_id FROM room_players p JOIN users u ON u.id = p.user_id WHERE p.room_id = $1 AND u.is_bot`, room).Scan(&bot); err != nil {
		t.Fatal(err)
	}

	// Ana's turn, and she is looking at the room.
	closeAna := pt.connect(room, "ana")
	pt.glance(room, &games.Glance{Waiting: map[string]string{pt.ids["ana"]: "Sua vez!", bot: "Vez do bot", pt.ids["fabi"]: "Sua vez?"}})
	pt.step()
	if n := pt.count(`SELECT count(*) FROM push_turns WHERE room_id = $1`, room); n != 1 {
		t.Fatalf("%d waiting rows, want only ana's", n)
	}
	pt.clock.add(25 * time.Second)
	pt.step()
	if n := turns(tokAna); n != 0 {
		t.Fatal("ana is looking at the room: no push")
	}
	closeAna()
	pt.clock.add(10 * time.Second)
	pt.step()
	if n := turns(tokAna); n != 0 {
		t.Fatal("ana left 10 s ago: not yet")
	}
	pt.clock.add(11 * time.Second)
	pt.step()
	if n := turns(tokAna); n != 1 {
		t.Fatalf("ana away for 21 s: %d pushes", n)
	}

	// Back to bia: a new turn, a new push.
	pt.glance(room, waitBia)
	pt.step()
	pt.clock.add(21 * time.Second)
	pt.step()
	if n := turns(tokBia); n != 2 {
		t.Fatalf("bia's second turn: %d pushes", n)
	}
	// Still bia, but waited on for something else (she picked, now she rolls): a new turn.
	pt.glance(room, &games.Glance{Waiting: map[string]string{pt.ids["bia"]: "Sua vez de jogar os dados!"}})
	pt.step()
	pt.clock.add(19 * time.Second)
	pt.step()
	if n := turns(tokBia); n != 2 {
		t.Fatal("a new text waits its 20 s too")
	}
	pt.clock.add(2 * time.Second)
	pt.step()
	if got := pt.pusher.alertsTo(tokBia); turns(tokBia) != 3 || got[len(got)-1].Body != "Sua vez de jogar os dados!" {
		t.Fatalf("bia's new text: %+v", got)
	}

	// A match that ends waits on nobody.
	pt.glance(room, waitBia)
	pt.exec(`UPDATE rooms SET status = 'finished' WHERE id = $1`, room)
	pt.app.roomChanged(room)
	pt.step()
	if n := pt.count(`SELECT count(*) FROM push_turns WHERE room_id = $1`, room); n != 0 {
		t.Fatalf("%d waiting rows after the end", n)
	}
}

func TestLiveActivityThrottle(t *testing.T) {
	pt := newPushTest(t)
	pt.useGlancers()
	code, room := pt.playing("capybaras", "ana", "bia")
	path := "/api/rooms/" + code + "/activity"
	act := strings.Repeat("f0", 40)

	// Only players, only while a match runs, only real tokens.
	pt.fails("POST", path, "caio", `{"token":"`+act+`","sandbox":true}`, 403, "Entre na sala primeiro.")
	pt.fails("POST", path, "bia", `{"token":"no","sandbox":true}`, 400, "Token inválido.")
	pt.do("POST", path, "bia", `{"token":"`+act+`","sandbox":true}`, 200)

	rows := []games.Row{{Label: "Seu saldo", Value: "R$ 10"}}
	round := func(n string) *games.Glance {
		return &games.Glance{Title: "Rodada " + n, Status: "Vez de ana", Rows: map[string][]games.Row{pt.ids["bia"]: rows}}
	}
	sent := func() []sentActivity { return pt.pusher.activities() }

	pt.glance(room, round("1"))
	pt.step()
	if s := sent(); len(s) != 1 || s[0].token != act || !s[0].sandbox || s[0].p.Event != "update" || s[0].p.State.Title != "Rodada 1" ||
		s[0].p.State.Game != "Crazy Capybaras" || len(s[0].p.State.Rows) != 1 || s[0].p.Urgent {
		t.Fatalf("first update %+v", s)
	}
	// Two more changes within 5 s: held back, then only the last one goes out.
	pt.clock.add(time.Second)
	pt.glance(room, round("2"))
	pt.step()
	pt.clock.add(time.Second)
	pt.glance(room, round("3"))
	pt.step()
	if n := len(sent()); n != 1 {
		t.Fatalf("%d updates within 5 s", n)
	}
	pt.clock.add(3 * time.Second)
	pt.step()
	if s := sent(); len(s) != 2 || s[1].p.State.Title != "Rodada 3" || !s[1].p.At.After(s[0].p.At) {
		t.Fatalf("after 5 s: %+v", s)
	}
	// Nothing new, nothing sent.
	pt.clock.add(10 * time.Second)
	pt.glance(room, round("3"))
	pt.step()
	if n := len(sent()); n != 2 {
		t.Fatalf("%d updates without a change", n)
	}
	// Her turn goes out at priority 10.
	g := round("4")
	g.Waiting = map[string]string{pt.ids["bia"]: "Sua vez!"}
	pt.glance(room, g)
	pt.step()
	if s := sent(); len(s) != 3 || !s[2].p.State.YourTurn || !s[2].p.Urgent {
		t.Fatalf("your turn: %+v", s)
	}

	// The match ends: an end with the final state, over, and the token is dropped.
	pt.clock.add(time.Second)
	pt.exec(`UPDATE rooms SET status = 'finished' WHERE id = $1`, room)
	pt.glance(room, &games.Glance{Title: "Rodada 20", Status: "bia venceu!"})
	pt.step()
	if n := len(sent()); n != 3 {
		t.Fatal("the end waits for its 5 s too")
	}
	pt.clock.add(4 * time.Second)
	pt.step()
	s := sent()
	if len(s) != 4 {
		t.Fatalf("%d pushes, want the end", len(s))
	}
	end := s[3].p
	if end.Event != "end" || !end.State.Over || end.State.YourTurn || end.State.Status != "bia venceu!" || !end.Urgent || !end.Dismiss.After(end.At) {
		t.Fatalf("end %+v", end)
	}
	if n := pt.count(`SELECT count(*) FROM live_activities WHERE room_id = $1`, room); n != 0 {
		t.Fatal("the token should be gone after the end")
	}
	pt.app.roomChanged(room)
	pt.clock.add(10 * time.Second)
	pt.step()
	if n := len(sent()); n != 4 {
		t.Fatal("nothing after the end")
	}
}

func TestLiveActivityStopGoneAndRemoved(t *testing.T) {
	pt := newPushTest(t)
	pt.useGlancers()
	code, room := pt.playing("capybaras", "ana", "bia", "caio")
	path := "/api/rooms/" + code + "/activity"
	actAna, actBia, actCaio := strings.Repeat("a0", 40), strings.Repeat("b0", 40), strings.Repeat("c0", 40)
	pt.do("POST", path, "ana", `{"token":"`+actAna+`","sandbox":false}`, 200)
	pt.do("POST", path, "bia", `{"token":"`+actBia+`","sandbox":false}`, 200)
	pt.do("POST", path, "caio", `{"token":"`+actCaio+`","sandbox":false}`, 200)
	pt.pusher.gone[actBia] = true // bia's activity is already over on her phone
	pt.glance(room, &games.Glance{Title: "Rodada 2", Status: "Vez de caio", Shared: []games.Row{{Label: "Pote", Value: "R$ 5"}}})
	pt.step()
	if n := pt.count(`SELECT count(*) FROM live_activities WHERE user_id = $1`, pt.ids["bia"]); n != 0 {
		t.Fatal("a gone token is dropped")
	}
	// Caio ends his in the app: no more pushes for it.
	pt.do("DELETE", path, "caio", "", 200)
	before := len(pt.pusher.activities())

	// The host stops the match early: ana's activity ends, keeping the rows it showed last.
	pt.clock.add(6 * time.Second)
	pt.do("POST", "/api/rooms/"+code+"/stop", "ana", "", 200)
	pt.glance(room, nil)
	pt.step()
	s := pt.pusher.activities()[before:]
	if len(s) != 1 || s[0].token != actAna || s[0].p.Event != "end" || !s[0].p.State.Over || s[0].p.State.Title != "Partida encerrada" ||
		len(s[0].p.State.Rows) != 1 || s[0].p.State.Rows[0].Value != "R$ 5" {
		t.Fatalf("after stop: %+v", s)
	}
	// A room in the lobby takes no activity.
	pt.fails("POST", path, "ana", `{"token":"`+actAna+`","sandbox":false}`, 409, "Não há partida rolando nessa sala.")
}

func TestLiveActivityPerPhone(t *testing.T) {
	pt := newPushTest(t)
	pt.useGlancers()
	code, room := pt.playing("capybaras", "ana", "bia")
	path := "/api/rooms/" + code + "/activity"
	phone1, phone2, anas := strings.Repeat("1a", 40), strings.Repeat("2b", 40), strings.Repeat("3c", 40)
	add := func(handle, roomPath, token string) {
		t.Helper()
		pt.do("POST", roomPath, handle, `{"token":"`+token+`","sandbox":false}`, 200)
	}
	owner := func(token string) (room, user string) {
		t.Helper()
		err := pt.app.db.QueryRow(context.Background(), `SELECT room_id::text, user_id::text FROM live_activities WHERE token = $1`, token).Scan(&room, &user)
		if err != nil && !isNoRows(err) {
			t.Fatal(err)
		}
		return room, user
	}
	sentTo := func(token string) []ActivityPush {
		var out []ActivityPush
		for _, s := range pt.pusher.activities() {
			if s.token == token {
				out = append(out, s.p)
			}
		}
		return out
	}

	// Bia follows the match on two phones, ana on one: each phone's activity gets its pushes.
	add("bia", path, phone1)
	add("bia", path, phone2)
	add("ana", path, anas)
	if n := pt.count(`SELECT count(*) FROM live_activities WHERE room_id = $1 AND user_id = $2`, room, pt.ids["bia"]); n != 2 {
		t.Fatalf("bia has %d activities, want 2", n)
	}
	pt.glance(room, &games.Glance{Title: "Rodada 1", Waiting: map[string]string{pt.ids["bia"]: "Sua vez!"}})
	pt.step()
	for _, tok := range []string{phone1, phone2} {
		if s := sentTo(tok); len(s) != 1 || !s[0].State.YourTurn {
			t.Fatalf("bia's phone %s…: %+v", tok[:4], s)
		}
	}
	if s := sentTo(anas); len(s) != 1 || s[0].State.YourTurn {
		t.Fatalf("ana's phone: %+v", s)
	}

	// Phone 1 ends its activity: phone 2's stays. Ana can't drop bia's, and a token must be one.
	pt.fails("DELETE", path+"?token=", "bia", "", 400, "Token inválido.")
	pt.do("DELETE", path+"?token="+phone2, "ana", "", 200)
	pt.do("DELETE", path+"?token="+phone1, "bia", "", 200)
	if r, _ := owner(phone1); r != "" {
		t.Fatal("phone 1's activity is still there")
	}
	if r, u := owner(phone2); r != room || u != pt.ids["bia"] {
		t.Fatalf("phone 2's activity: %s %s", r, u)
	}
	pt.clock.add(6 * time.Second)
	pt.glance(room, &games.Glance{Title: "Rodada 2"})
	pt.step()
	if len(sentTo(phone1)) != 1 || len(sentTo(phone2)) != 2 {
		t.Fatalf("after phone 1 left: %d and %d pushes", len(sentTo(phone1)), len(sentTo(phone2)))
	}

	// Phone 2 changes hands: its activity is ana's now, and shows what she sees.
	add("ana", path, phone2)
	if r, u := owner(phone2); r != room || u != pt.ids["ana"] {
		t.Fatalf("phone 2 after ana: %s %s", r, u)
	}
	pt.clock.add(6 * time.Second)
	pt.glance(room, &games.Glance{Title: "Rodada 3", Waiting: map[string]string{pt.ids["ana"]: "Sua vez!"}})
	pt.step()
	if s := sentTo(phone2); len(s) != 3 || !s[2].State.YourTurn {
		t.Fatalf("phone 2 as ana's: %+v", s)
	}

	// Then it changes hands again, to edu, and follows another match: this one's end leaves it alone.
	code2, room2 := pt.playing("capybaras", "duda", "edu")
	path2 := "/api/rooms/" + code2 + "/activity"
	add("edu", path2, phone2)
	if r, _ := owner(phone2); r != room2 {
		t.Fatalf("phone 2 should follow room %s, has %s", room2, r)
	}
	pt.clock.add(6 * time.Second)
	pt.exec(`UPDATE rooms SET status = 'finished' WHERE id = $1`, room)
	pt.glance(room, &games.Glance{Title: "Rodada 20", Status: "ana venceu!"})
	pt.step()
	if s := sentTo(anas); s[len(s)-1].Event != "end" {
		t.Fatalf("ana's phone should get the end: %+v", s)
	}
	for _, p := range sentTo(phone2) {
		if p.Event == "end" {
			t.Fatalf("phone 2 got room 1's end: %+v", p)
		}
	}
	pt.clock.add(6 * time.Second)
	pt.glance(room2, &games.Glance{Title: "Rodada 1"})
	pt.step()
	if s := sentTo(phone2); s[len(s)-1].Event != "update" || s[len(s)-1].State.Title != "Rodada 1" {
		t.Fatalf("phone 2 in room 2: %+v", s)
	}
	if r, _ := owner(phone2); r != room2 {
		t.Fatal("room 1's end dropped phone 2's activity")
	}

	// At most 10 per person and room, the newest; without a token, all of mine there go.
	tok := func(i int) string { return fmt.Sprintf("%02d", i) + strings.Repeat("9d", 39) }
	for i := range maxDevices + 1 {
		add("duda", path2, tok(i))
	}
	if n := pt.count(`SELECT count(*) FROM live_activities WHERE user_id = $1`, pt.ids["duda"]); n != maxDevices {
		t.Fatalf("duda has %d activities, want %d", n, maxDevices)
	}
	if r, _ := owner(tok(0)); r != "" {
		t.Fatal("duda's oldest activity should be gone")
	}
	pt.do("DELETE", path2, "duda", "", 200)
	if n := pt.count(`SELECT count(*) FROM live_activities WHERE user_id = $1`, pt.ids["duda"]); n != 0 {
		t.Fatalf("duda still has %d activities", n)
	}
	if r, _ := owner(phone2); r != room2 {
		t.Fatal("duda's delete took edu's activity")
	}
}

func TestEventPushes(t *testing.T) {
	pt := newPushTest(t)
	pt.device("bia", tokBia, "android")
	pt.device("caio", tokCaio, "ios")
	pt.device("duda", tokDuda, "ios")
	pt.device("ana", tokAna, "ios")
	only := func(token string, want int) []PushMessage {
		t.Helper()
		got := pt.pusher.alertsTo(token)
		if len(got) != want {
			t.Fatalf("%d pushes to %s…, want %d: %+v", len(got), token[:6], want, got)
		}
		return got
	}

	// A room invite, once however often ana taps.
	room := pt.room("ana")
	pt.befriend("ana", "bia")
	pt.do("POST", "/api/rooms/"+room.Code+"/invites", "ana", `{"user_id":"`+pt.ids["bia"]+`"}`, 200)
	pt.do("POST", "/api/rooms/"+room.Code+"/invites", "ana", `{"user_id":"`+pt.ids["bia"]+`"}`, 200)
	pt.step()
	m := only(tokBia, 1)[0]
	if m.Title != "Convite para jogar" || m.Body != "ana te chamou para jogar Backdoor na sala "+room.Code+"." ||
		m.Path != "/sala/"+room.Code || m.Channel != "convites" || m.Thread != "sala-"+room.Code {
		t.Fatalf("room invite %+v", m)
	}

	// A Secret Santa invite.
	s := pt.create("ana", "Natal da Família", 10)
	pt.befriend("ana", "caio")
	pt.do("POST", "/api/secret-santas/"+s.ID+"/invites", "ana", `{"user_id":"`+pt.ids["caio"]+`"}`, 200)
	pt.step()
	m = only(tokCaio, 1)[0]
	want := "ana te convidou para o amigo oculto Natal da Família (troca em " + shortDate(s.ExchangeOn) + ")."
	if m.Title != "Amigo oculto" || m.Body != want || m.Path != "/amigo-oculto/"+s.ID || m.Channel != "convites" {
		t.Fatalf("santa invite %+v, want %q", m, want)
	}

	// The draw: every member but the organizer, and never whom anyone drew.
	pt.do("POST", "/api/secret-santas/"+s.ID+"/join", "caio", "", 200)
	pt.add(s.ID, "ana", "bia", "duda")
	pt.do("POST", "/api/secret-santas/"+s.ID+"/draw", "ana", "", 200)
	pt.step()
	only(tokAna, 0)
	for _, tok := range []string{tokBia, tokCaio, tokDuda} {
		got := pt.pusher.alertsTo(tok)
		m := got[len(got)-1]
		if m.Title != "Natal da Família" || m.Body != "O sorteio saiu! Toque para ver quem você tirou." || m.Path != "/amigo-oculto/"+s.ID {
			t.Fatalf("draw push %+v", m)
		}
	}
	for _, a := range pt.pusher.alerts {
		b, _ := json.Marshal(a.m)
		for _, h := range []string{"bia", "caio", "duda"} {
			if strings.Contains(a.m.Title+a.m.Body, h) && strings.Contains(a.m.Body, "sorteio") {
				t.Fatalf("a draw push names %s: %s", h, b)
			}
		}
	}

	// A friend request, told by the account service.
	pt.app.cfg.AccountsToken = "internal-test-token"
	internal := pt.app.internalRoutes()
	event := func(from, to string) {
		t.Helper()
		body := `{"type":"friend_request","from":"` + from + `","to":"` + to + `","at":"2026-12-11T22:00:00Z"}`
		req := httptest.NewRequest("POST", "/internal/accounts/events", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer internal-test-token")
		rec := httptest.NewRecorder()
		internal.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("event: %d %s", rec.Code, rec.Body)
		}
	}
	event(pt.accounts.people["duda"].ID, pt.accounts.people["ana"].ID)
	event(pt.accounts.people["duda"].ID, "00000000-0000-4000-8000-0000000000ff") // never opened Games Night
	pt.step()
	m = only(tokAna, 1)[0]
	if m.Title != "Pedido de amizade" || m.Body != "duda te mandou um pedido de amizade." || m.Path != "/amigos" {
		t.Fatalf("friend request %+v", m)
	}

	// A match starting: only players without a socket on the room, never the host. Ana moves
	// from her lobby to the new room.
	v := decodeAs[RoomView](t, pt.do("POST", "/api/rooms", "ana", `{"game":"capybaras","switch":true}`, 201))
	for _, h := range []string{"bia", "caio", "fabi"} {
		pt.do("POST", "/api/rooms/"+v.Code+"/join", h, "", 200)
	}
	defer pt.connect(pt.roomID(v.Code), "bia")()
	pt.do("POST", "/api/rooms/"+v.Code+"/start", "ana", "", 200)
	pt.step()
	only(tokAna, 1)
	if got := pt.pusher.alertsTo(tokBia); strings.Contains(got[len(got)-1].Body, "começou") {
		t.Fatal("bia has the room open: no push")
	}
	got := pt.pusher.alertsTo(tokCaio)
	m = got[len(got)-1]
	if m.Title != "Crazy Capybaras" || m.Body != "A partida de Crazy Capybaras começou na sala "+v.Code+"! Abra para jogar." ||
		m.Channel != "jogo" || m.Collapse != "sala-"+v.Code {
		t.Fatalf("match started %+v", m)
	}
	// Fabi has no phone: nothing was even queued for her.
	if n := pt.count(`SELECT count(*) FROM push_queue`); n != 0 {
		t.Fatalf("%d rows left in the queue", n)
	}

	// A phone that went away is forgotten on the next push.
	pt.pusher.gone[tokDuda] = true
	pt.befriend("edu", "duda")
	r2 := pt.room("edu")
	pt.do("POST", "/api/rooms/"+r2.Code+"/invites", "edu", `{"user_id":"`+pt.ids["duda"]+`"}`, 200)
	pt.step()
	if n := pt.count(`SELECT count(*) FROM devices WHERE token = $1`, tokDuda); n != 0 {
		t.Fatal("duda's gone phone is still there")
	}

	// A push queued long ago that expired meanwhile is dropped.
	before := len(pt.pusher.alertsTo(tokAna))
	pt.app.queuePush(context.Background(), []string{pt.ids["ana"]}, queuedPush{Title: "Velho", Body: "x", Path: "/", Channel: "convites", TTL: time.Minute})
	pt.clock.add(2 * time.Minute)
	pt.step()
	if len(pt.pusher.alertsTo(tokAna)) != before {
		t.Fatal("an expired push went out")
	}
}

func TestLiveActivityStartByPush(t *testing.T) {
	pt := newPushTest(t)
	pt.useGlancers()
	start := strings.Repeat("5e", 40) // caio's iPhone's start token
	pt.do("POST", "/api/me/devices", "caio", `{"token":"`+tokCaio+`","platform":"ios","app":"com.nelsul.gamesnight","sandbox":true,"liveStart":"`+start+`"}`, 200)
	pt.device("duda", tokDuda, "ios") // an iPhone without a start token
	pt.device("bia", tokBia, "android")

	// The match starts: caio's iPhone gets the Live Activity, with the notification in it,
	// instead of a plain notification; the others get the notification.
	v := decodeAs[RoomView](t, pt.do("POST", "/api/rooms", "ana", `{"game":"capybaras"}`, 201))
	for _, h := range []string{"bia", "caio", "duda"} {
		pt.do("POST", "/api/rooms/"+v.Code+"/join", h, "", 200)
	}
	room := pt.roomID(v.Code)
	pt.mu.Lock()
	pt.glances[room] = &games.Glance{Title: "Rodada 1", Status: "Escolhendo", Waiting: map[string]string{pt.ids["caio"]: "Sua vez!"},
		Rows: map[string][]games.Row{pt.ids["caio"]: {{Label: "Seus pontos", Value: "3"}}}}
	pt.mu.Unlock()
	pt.do("POST", "/api/rooms/"+v.Code+"/start", "ana", "", 200)
	pt.step()
	if got := pt.pusher.alertsTo(tokCaio); len(got) != 0 {
		t.Fatalf("caio got a plain notification too: %+v", got)
	}
	starts := pt.pusher.started()
	if len(starts) != 1 || starts[0].token != start || !starts[0].sandbox {
		t.Fatalf("starts %+v", starts)
	}
	s := starts[0].s
	if s.Attributes.Room != v.Code || s.Attributes.GameID != "capybaras" || len(s.Attributes.Key) < 30 ||
		s.Title != "Crazy Capybaras" || !strings.Contains(s.Body, "começou") ||
		s.State.Title != "Rodada 1" || !s.State.YourTurn || len(s.State.Rows) != 1 || s.State.Over {
		t.Fatalf("start %+v", s)
	}
	for _, tok := range []string{tokDuda, tokBia} {
		if got := pt.pusher.alertsTo(tok); len(got) != 1 || !strings.Contains(got[0].Body, "começou") {
			t.Fatalf("%s…: %+v", tok[:4], got)
		}
	}

	// The activity reports its own token with its key, with no session (the app may be in
	// the background): the server keeps it up to date from then on.
	act := strings.Repeat("6f", 40)
	pt.fails("POST", "/api/live-activities", "", `{"key":"not-the-key","token":"`+act+`"}`, 404, "Essa partida já acabou.")
	pt.fails("POST", "/api/live-activities", "", `{"key":"`+s.Attributes.Key+`","token":"no spaces"}`, 400, "Token inválido.")
	pt.do("POST", "/api/live-activities", "", `{"key":"`+s.Attributes.Key+`","token":"`+act+`"}`, 200)
	var owner string
	var sandbox bool
	if err := pt.app.db.QueryRow(context.Background(), `SELECT user_id::text, sandbox FROM live_activities WHERE token = $1 AND room_id = $2`, act, room).Scan(&owner, &sandbox); err != nil || owner != pt.ids["caio"] || !sandbox {
		t.Fatalf("activity owner %q sandbox %v: %v", owner, sandbox, err)
	}
	pt.glance(room, &games.Glance{Title: "Rodada 2", Waiting: map[string]string{pt.ids["duda"]: "Sua vez!"}})
	pt.step()
	got := pt.pusher.activities()
	if len(got) == 0 || got[len(got)-1].token != act || got[len(got)-1].p.State.Title != "Rodada 2" || got[len(got)-1].p.State.YourTurn {
		t.Fatalf("updates %+v", got)
	}

	// Once the match is over the key is done.
	pt.do("POST", "/api/rooms/"+v.Code+"/stop", "ana", "", 200)
	pt.step()
	if n := pt.count(`SELECT count(*) FROM live_starts WHERE room_id = $1`, room); n != 0 {
		t.Fatalf("%d keys left for a stopped match", n)
	}
	pt.fails("POST", "/api/live-activities", "", `{"key":"`+s.Attributes.Key+`","token":"`+act+`"}`, 404, "Essa partida já acabou.")

	// Registering the phone again without a start token keeps the one it gave; Android can't give one.
	pt.device("caio", tokCaio, "ios")
	if n := pt.count(`SELECT count(*) FROM devices WHERE token = $1 AND live_start = $2`, tokCaio, start); n != 1 {
		t.Fatal("the start token was lost")
	}
	pt.fails("POST", "/api/me/devices", "bia", `{"token":"`+tokBia+`","platform":"android","liveStart":"`+start+`"}`, 400, "Aparelho inválido.")

	// The phone's push token changed: its start token moves to the new row, so the phone gets one
	// activity per match, not one per row.
	newTok := strings.Repeat("c4", 32)
	pt.do("POST", "/api/me/devices", "caio", `{"token":"`+newTok+`","platform":"ios","sandbox":true,"liveStart":"`+start+`"}`, 200)
	if n := pt.count(`SELECT count(*) FROM devices WHERE live_start = $1`, start); n != 1 {
		t.Fatalf("the start token is on %d rows", n)
	}
	// Live Activities turned off: "" drops it.
	pt.do("POST", "/api/me/devices", "caio", `{"token":"`+newTok+`","platform":"ios","sandbox":true,"liveStart":""}`, 200)
	if n := pt.count(`SELECT count(*) FROM devices WHERE live_start IS NOT NULL`); n != 0 {
		t.Fatal("an empty liveStart should drop the start token")
	}
	pt.do("POST", "/api/me/devices", "caio", `{"token":"`+newTok+`","platform":"ios","sandbox":true,"liveStart":"`+start+`"}`, 200)
	pt.do("POST", "/api/me/devices", "caio", `{"token":"`+tokCaio+`","platform":"ios","sandbox":true}`, 200)
	// Even if two rows had it, a match start reaches the phone once.
	if _, err := pt.app.db.Exec(context.Background(), `UPDATE devices SET live_start = $1 WHERE token = $2`, start, tokCaio); err != nil {
		t.Fatal(err)
	}
	before := len(pt.pusher.started())
	v3 := decodeAs[RoomView](t, pt.do("POST", "/api/rooms", "ana", `{"game":"capybaras","switch":true}`, 201))
	pt.do("POST", "/api/rooms/"+v3.Code+"/join", "caio", `{"switch":true}`, 200)
	pt.do("POST", "/api/rooms/"+v3.Code+"/start", "ana", "", 200)
	pt.step()
	if got := pt.pusher.started()[before:]; len(got) != 1 || got[0].s.Attributes.Room != v3.Code || got[0].s.Expires.IsZero() {
		t.Fatalf("starts %+v", got)
	}
	if got := pt.pusher.alertsTo(tokCaio); len(got) != 0 {
		t.Fatalf("caio's phone got a notification as well: %+v", got)
	}
	pt.do("POST", "/api/rooms/"+v3.Code+"/stop", "ana", "", 200)
	pt.step()
	for _, tok := range []string{tokCaio, newTok} {
		pt.do("DELETE", "/api/me/devices/"+tok, "caio", "", 200)
	}
	pt.device("caio", tokCaio, "ios")
	pt.do("POST", "/api/me/devices", "caio", `{"token":"`+tokCaio+`","platform":"ios","sandbox":true,"liveStart":"`+start+`"}`, 200)

	// A start token that's gone (Live Activities turned off): the phone gets the notification
	// instead, and no more starts.
	pt.pusher.gone[start] = true
	v2 := decodeAs[RoomView](t, pt.do("POST", "/api/rooms", "ana", `{"game":"capybaras","switch":true}`, 201))
	pt.do("POST", "/api/rooms/"+v2.Code+"/join", "caio", `{"switch":true}`, 200)
	pt.do("POST", "/api/rooms/"+v2.Code+"/start", "ana", "", 200)
	pt.step()
	if got := pt.pusher.alertsTo(tokCaio); len(got) != 1 || !strings.Contains(got[0].Body, v2.Code) {
		t.Fatalf("fallback notification %+v", got)
	}
	if n := pt.count(`SELECT count(*) FROM devices WHERE token = $1 AND live_start IS NULL`, tokCaio); n != 1 {
		t.Fatal("the gone start token is still kept")
	}
	if n := pt.count(`SELECT count(*) FROM live_starts`); n != 0 {
		t.Fatalf("%d keys for starts that failed", n)
	}
}
