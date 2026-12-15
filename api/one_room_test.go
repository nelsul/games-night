package main

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
)

// conflict checks a call is refused with the one-room 409: {"error", "current"}, naming the
// room the person is in, and "others" only for someone in several rooms from before the rule.
func (st *santaTest) conflict(method, path, handle, body, code, status string, canLeave bool) roomConflict {
	st.t.Helper()
	got, out := st.call(method, path, handle, body)
	var keys map[string]json.RawMessage
	_ = json.Unmarshal([]byte(out), &keys)
	others := 0
	if keys["others"] != nil {
		others = 1
	}
	if got != 409 || len(keys) != 2+others || keys["error"] == nil || keys["current"] == nil {
		st.t.Fatalf("%s %s as %s: %d %s, want a 409 conflict", method, path, handle, got, out)
	}
	c := decodeAs[roomConflict](st.t, out)
	if c.Current.Code != code || c.Current.Status != status || c.Current.CanLeave != canLeave || c.Current.Game.ID == "" ||
		(others == 1) != (len(c.Others) > 0) || !strings.Contains(c.Error, code+" ("+c.Current.Game.Name+")") {
		st.t.Fatalf("%s %s as %s: %s, want room %s %s can_leave=%v", method, path, handle, out, code, status, canLeave)
	}
	return c
}

// players lists the handles in a room, in join order.
func (st *santaTest) players(code string) []string {
	st.t.Helper()
	rows, err := st.app.db.Query(context.Background(), `
		SELECT u.handle FROM room_players p JOIN users u ON u.id = p.user_id JOIN rooms r ON r.id = p.room_id
		WHERE r.code = $1 AND r.status <> 'closed' AND NOT u.is_bot ORDER BY p.joined_at, u.id`, code)
	if err != nil {
		st.t.Fatal(err)
	}
	out, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		st.t.Fatal(err)
	}
	return out
}

func (st *santaTest) roomStatus(code string) (status, host string) {
	st.t.Helper()
	err := st.app.db.QueryRow(context.Background(), `
		SELECT r.status, u.handle FROM rooms r JOIN users u ON u.id = r.host_id WHERE r.code = $1
		ORDER BY r.created_at DESC LIMIT 1`, code).Scan(&status, &host)
	if err != nil {
		st.t.Fatal(err)
	}
	return status, host
}

func TestOneRoomAtATime(t *testing.T) {
	pt := newPushTest(t)
	a := pt.room("ana")
	b := pt.room("bia")

	// Creating or joining another room is refused, naming the room you're in.
	c := pt.conflict("POST", "/api/rooms", "ana", `{"game":"capybaras"}`, a.Code, "lobby", true)
	if c.Error != "Você já está na sala "+a.Code+" (Backdoor). Saia dela para entrar em outra." || c.Current.Game.Name != "Backdoor" || c.Others != nil {
		t.Fatalf("conflict %+v", c)
	}
	pt.conflict("POST", "/api/rooms/"+b.Code+"/join", "ana", "", a.Code, "lobby", true)
	pt.conflict("POST", "/api/rooms/"+b.Code+"/join", "ana", `{"switch":false}`, a.Code, "lobby", true)
	pt.conflict("POST", "/api/rooms/"+a.Code+"/join", "bia", `{}`, b.Code, "lobby", true)
	pt.fails("POST", "/api/rooms/"+b.Code+"/join", "ana", `{"switch":"yes"}`, 400, "Requisição inválida.")
	// Going back into your own room is always fine.
	pt.do("POST", "/api/rooms/"+a.Code+"/join", "ana", "", 200)
	pt.do("POST", "/api/rooms/"+a.Code+"/join", "ana", `{"switch":true}`, 200)
	// A full room or a match being played says so first: nothing to switch for.
	pt.exec(`UPDATE rooms SET status = 'playing' WHERE code = $1`, b.Code)
	pt.fails("POST", "/api/rooms/"+b.Code+"/join", "ana", `{"switch":true}`, 409, "A partida já começou nessa sala.")
	pt.exec(`UPDATE rooms SET status = 'lobby' WHERE code = $1`, b.Code)
	if got := pt.players(a.Code); len(got) != 1 || got[0] != "ana" {
		t.Fatalf("room A %v", got)
	}

	// Switching leaves the old room as leaving would: the next person becomes host, the
	// leaver's sockets there close, and the others get the room.
	pt.do("POST", "/api/rooms/"+a.Code+"/join", "caio", "", 200)
	anaA := &client{userID: pt.ids["ana"], send: make(chan []byte, 16), kicked: make(chan struct{})}
	caioA := &client{userID: pt.ids["caio"], send: make(chan []byte, 16), kicked: make(chan struct{})}
	pt.app.hub.add(pt.roomID(a.Code), anaA)
	pt.app.hub.add(pt.roomID(a.Code), caioA)
	v := decodeAs[RoomView](t, pt.do("POST", "/api/rooms/"+b.Code+"/join", "ana", `{"switch":true}`, 200))
	if v.Code != b.Code || len(v.Players) != 2 {
		t.Fatalf("room B after ana switched %+v", v)
	}
	select {
	case <-anaA.kicked:
		if anaA.code != closeLeft {
			t.Fatalf("ana's socket closed with %d", anaA.code)
		}
	default:
		t.Fatal("ana's socket on room A is still open")
	}
	select {
	case <-caioA.kicked:
		t.Fatal("caio's socket was closed")
	default:
	}
	if status, host := pt.roomStatus(a.Code); status != "lobby" || host != "caio" {
		t.Fatalf("room A: %s, host %s", status, host)
	}
	if got := pt.players(a.Code); len(got) != 1 || got[0] != "caio" {
		t.Fatalf("room A %v", got)
	}
	if rooms := decodeAs[[]RoomSummary](t, pt.do("GET", "/api/rooms", "ana", "", 200)); len(rooms) != 1 || rooms[0].Code != b.Code ||
		rooms[0].Players != 2 || rooms[0].People != 2 {
		t.Fatalf("ana's rooms %+v", rooms)
	}

	// The last person to switch away closes the room (a bot doesn't keep it open). Their list
	// tells the bot from the people, so leaving from it can say the room closes.
	pt.do("POST", "/api/rooms/"+a.Code+"/bots", "caio", `{"count":1}`, 200)
	if rooms := decodeAs[[]RoomSummary](t, pt.do("GET", "/api/rooms", "caio", "", 200)); len(rooms) != 1 || rooms[0].Players != 2 || rooms[0].People != 1 {
		t.Fatalf("caio's rooms %+v", rooms)
	}
	n := decodeAs[RoomView](t, pt.do("POST", "/api/rooms", "caio", `{"game":"capybaras","switch":true}`, 201))
	if status, _ := pt.roomStatus(a.Code); status != "closed" {
		t.Fatalf("room A should be closed, is %s", status)
	}
	if len(n.Players) != 1 || n.Players[0].Handle != "caio" || n.HostID != pt.ids["caio"] {
		t.Fatalf("caio's new room %+v", n)
	}

	// Bots are in any number of rooms.
	pt.do("POST", "/api/rooms/"+b.Code+"/bots", "bia", `{"count":1}`, 200)
	pt.do("POST", "/api/rooms/"+n.Code+"/bots", "caio", `{"count":1}`, 200)
	if got := pt.count(`
		SELECT max(c) FROM (SELECT count(*) AS c FROM room_players p JOIN users u ON u.id = p.user_id JOIN rooms r ON r.id = p.room_id
		WHERE u.is_bot AND r.status <> 'closed' GROUP BY u.id) x`); got != 2 {
		t.Fatalf("a bot is in %d open rooms, want 2", got)
	}

	// Leaving and then joining needs no switch.
	pt.do("POST", "/api/rooms/"+n.Code+"/leave", "caio", "", 200)
	pt.do("POST", "/api/rooms/"+b.Code+"/join", "caio", "", 200)
	if got := pt.players(b.Code); strings.Join(got, ",") != "bia,ana,caio" {
		t.Fatalf("room B %v", got)
	}
}

func TestSwitchFromAMatch(t *testing.T) {
	pt := newPushTest(t)
	code, room := pt.playing("capybaras", "ana", "bia")
	lobby := pt.room("caio")

	// A match being played can't be left, directly or by switching.
	c := pt.conflict("POST", "/api/rooms", "bia", `{"game":"backdoor"}`, code, "playing", false)
	if c.Error != "A partida na sala "+code+" (Crazy Capybaras) está rolando. Volte para ela ou peça para o host encerrar antes de entrar em outra sala." {
		t.Fatalf("conflict %q", c.Error)
	}
	pt.conflict("POST", "/api/rooms", "bia", `{"game":"backdoor","switch":true}`, code, "playing", false)
	pt.conflict("POST", "/api/rooms/"+lobby.Code+"/join", "bia", `{"switch":true}`, code, "playing", false)
	pt.fails("POST", "/api/rooms/"+code+"/leave", "bia", "", 409,
		"A partida está rolando. Peça para o host encerrar antes de sair. Se ninguém jogar por 1 hora, você pode sair.")
	if c.Current.IsHost {
		t.Fatal("bia is told she hosts the match")
	}
	// The host is told the match is theirs to end.
	c = pt.conflict("POST", "/api/rooms", "ana", `{"game":"backdoor"}`, code, "playing", false)
	if !c.Current.IsHost || c.Error != "A partida na sala "+code+" (Crazy Capybaras) está rolando, e você é o host. Encerre a partida antes de entrar em outra sala." {
		t.Fatalf("the host's conflict %+v", c)
	}
	pt.fails("POST", "/api/rooms/"+code+"/leave", "ana", "", 409, "A partida está rolando, e você é o host. Encerre a partida antes de sair.")
	if got := pt.players(code); strings.Join(got, ",") != "ana,bia" {
		t.Fatalf("players %v", got)
	}

	// Checking on a match isn't a move: only players' and bots' moves keep it fresh.
	pt.exec(`UPDATE rooms SET updated_at = now() - interval '2 hours' WHERE id = $1`, room)
	e, _ := findEngine("capybaras")
	if over, err := pt.app.settleRoom(context.Background(), room, "capybaras"); err != nil || over {
		t.Fatalf("settle: %v %v", over, err)
	}
	pt.conflict("POST", "/api/rooms", "bia", `{"game":"backdoor"}`, code, "playing", true)
	if err := pgx.BeginFunc(context.Background(), pt.app.db, func(tx pgx.Tx) error {
		_, err := markIfOver(context.Background(), tx, e, room, true)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	pt.conflict("POST", "/api/rooms", "bia", `{"game":"backdoor","switch":true}`, code, "playing", false)

	// An hour without a move: the table went home. Switching away stops the match as the
	// host's stop would, the room goes back to the lobby, and then bia leaves it.
	pt.exec(`UPDATE rooms SET updated_at = now() - interval '61 minutes' WHERE id = $1`, room)
	ana := &client{userID: pt.ids["ana"], send: make(chan []byte, 16), kicked: make(chan struct{})}
	pt.app.hub.add(room, ana)
	v := decodeAs[RoomView](t, pt.do("POST", "/api/rooms/"+lobby.Code+"/join", "bia", `{"switch":true}`, 200))
	if v.Code != lobby.Code || len(v.Players) != 2 {
		t.Fatalf("caio's room %+v", v)
	}
	r := decodeAs[RoomView](t, pt.do("GET", "/api/rooms/"+code, "ana", "", 200))
	if r.Status != "lobby" || r.Match != nil || len(r.Players) != 1 || r.HostID != pt.ids["ana"] {
		t.Fatalf("the stale room %+v", r)
	}
	select {
	case <-ana.kicked:
		t.Fatal("ana's socket was closed")
	default:
	}
	if !strings.Contains(pt.logs.String(), "stale match stopped") {
		t.Fatal("the stop isn't logged")
	}

	// Leaving a stale match directly stops it too; the others carry on in the lobby.
	pt.do("POST", "/api/rooms/"+code+"/join", "duda", `{}`, 200)
	pt.do("POST", "/api/rooms/"+code+"/start", "ana", "", 200)
	pt.fails("POST", "/api/rooms/"+code+"/leave", "duda", "", 409,
		"A partida está rolando. Peça para o host encerrar antes de sair. Se ninguém jogar por 1 hora, você pode sair.")
	pt.exec(`UPDATE rooms SET updated_at = now() - interval '2 hours' WHERE id = $1`, room)
	pt.do("POST", "/api/rooms/"+code+"/leave", "duda", "", 200)
	r = decodeAs[RoomView](t, pt.do("GET", "/api/rooms/"+code, "ana", "", 200))
	if r.Status != "lobby" || r.Match != nil || len(r.Players) != 1 {
		t.Fatalf("the room after duda left %+v", r)
	}
	// Someone not in the room can't stop it by "leaving".
	pt.do("POST", "/api/rooms/"+code+"/join", "duda", ``, 200)
	pt.do("POST", "/api/rooms/"+code+"/start", "ana", "", 200)
	pt.exec(`UPDATE rooms SET updated_at = now() - interval '2 hours' WHERE id = $1`, room)
	pt.do("POST", "/api/rooms/"+code+"/leave", "fabi", "", 200)
	if status, _ := pt.roomStatus(code); status != "playing" {
		t.Fatalf("an outsider's leave stopped the match: %s", status)
	}

	// A match that is over can be left, and switched away from, at once.
	pt.exec(`UPDATE rooms SET status = 'finished', updated_at = now() WHERE id = $1`, room)
	pt.conflict("POST", "/api/rooms", "duda", `{"game":"backdoor"}`, code, "finished", true)
	pt.do("POST", "/api/rooms", "duda", `{"game":"backdoor","switch":true}`, 201)
	if got := pt.players(code); strings.Join(got, ",") != "ana" {
		t.Fatalf("players %v", got)
	}
}

func TestInviteLinkOneRoom(t *testing.T) {
	st := newSantaTest(t, false)
	a := st.room("ana")
	b := st.room("bia")
	token := st.link("/api/rooms/"+b.Code, "bia")

	// The preview tells a signed-in visitor about the room they'd leave.
	p := st.preview(token, "ana")
	if p.Current == nil || p.Current.Code != a.Code || p.Current.Status != "lobby" || !p.Current.CanLeave || p.Current.Game.ID != "backdoor" {
		t.Fatalf("ana's preview %+v", p)
	}
	for _, h := range []string{"", "bia", "caio"} {
		if p := st.preview(token, h); p.Current != nil {
			t.Fatalf("%q's preview names a room: %+v", h, p.Current)
		}
	}

	// Accepting is refused like any join, until it asks to switch.
	st.conflict("POST", "/api/links/"+token+"/accept", "ana", "", a.Code, "lobby", true)
	st.conflict("POST", "/api/links/"+token+"/accept", "ana", `{}`, a.Code, "lobby", true)
	out := st.do("POST", "/api/links/"+token+"/accept", "ana", `{"switch":true}`, 200)
	if !strings.Contains(out, `"path":"/sala/`+b.Code+`"`) {
		t.Fatalf("accept: %s", out)
	}
	if status, _ := st.roomStatus(a.Code); status != "closed" {
		t.Fatalf("ana's old room should be closed, is %s", status)
	}
	if p := st.preview(token, "ana"); !p.Member || p.Current != nil {
		t.Fatalf("ana's preview once in %+v", p)
	}
	st.do("POST", "/api/links/"+token+"/accept", "ana", "", 200) // already in: fine

	// Someone whose match is being played elsewhere hears so.
	c := st.room("caio")
	st.exec(`UPDATE rooms SET status = 'playing' WHERE code = $1`, c.Code)
	if p := st.preview(token, "caio"); p.Current == nil || p.Current.Code != c.Code || p.Current.CanLeave {
		t.Fatalf("caio's preview %+v", p)
	}
	st.conflict("POST", "/api/links/"+token+"/accept", "caio", `{"switch":true}`, c.Code, "playing", false)

	// Secret Santa groups have no such limit.
	g := st.create("ana", "Firma", 10)
	santa := st.link("/api/secret-santas/"+g.ID, "ana")
	if p := st.preview(santa, "bia"); p.Current != nil {
		t.Fatalf("a group preview names a room: %+v", p.Current)
	}
	st.do("POST", "/api/links/"+santa+"/accept", "bia", "", 200)
	st.create("bia", "Família", 20)
}

// codes lists the rooms' codes, sorted.
func codes(rooms []CurrentRoom) []string {
	out := []string{}
	for _, r := range rooms {
		out = append(out, r.Code)
	}
	slices.Sort(out)
	return out
}

// People who were in several rooms before the rule keep them, can open and leave each, and
// switching takes them out of all of them, or none. Being told no names every one of them.
func TestRoomsFromBeforeTheRule(t *testing.T) {
	st := newSantaTest(t, false)
	a := st.room("ana")
	b := st.room("bia")
	m := st.room("caio")
	st.exec(`INSERT INTO room_players (room_id, user_id) SELECT id, $2 FROM rooms WHERE code = $1 AND status = 'lobby'`, b.Code, st.ids["ana"])
	st.exec(`INSERT INTO room_players (room_id, user_id) SELECT id, $2 FROM rooms WHERE code = $1 AND status = 'lobby'`, m.Code, st.ids["ana"])
	st.exec(`UPDATE rooms SET status = 'playing' WHERE code = $1`, m.Code)

	rooms := decodeAs[[]RoomSummary](t, st.do("GET", "/api/rooms", "ana", "", 200))
	if len(rooms) != 3 || rooms[0].Code != m.Code {
		t.Fatalf("ana's rooms %+v", rooms)
	}
	for _, r := range []RoomView{a, b} {
		st.do("POST", "/api/rooms/"+r.Code+"/join", "ana", "", 200)
	}

	// The match comes first: switching is refused, and leaves nothing behind. The 409 (and an
	// invite link's preview) names the other rooms too.
	d := st.room("duda")
	want := []string{a.Code, b.Code}
	slices.Sort(want)
	for _, body := range []string{"", `{"switch":true}`} {
		c := st.conflict("POST", "/api/rooms/"+d.Code+"/join", "ana", body, m.Code, "playing", false)
		if !slices.Equal(codes(c.Others), want) || !c.Others[0].CanLeave || c.Others[0].Status != "lobby" {
			t.Fatalf("others %+v, want %v", c.Others, want)
		}
	}
	if got := len(decodeAs[[]RoomSummary](t, st.do("GET", "/api/rooms", "ana", "", 200))); got != 3 {
		t.Fatalf("ana is in %d rooms after a refused switch, want 3", got)
	}
	if p := st.preview(st.link("/api/rooms/"+d.Code, "duda"), "ana"); p.Current == nil || p.Current.Code != m.Code || !slices.Equal(codes(p.Others), want) {
		t.Fatalf("ana's preview %+v %+v", p.Current, p.Others)
	}

	// A refused switch names the room that can't be left first, whatever order they come in.
	st.exec(`UPDATE rooms SET updated_at = now() + interval '1 minute' WHERE code = $1`, a.Code)
	st.exec(`UPDATE rooms SET status = 'lobby' WHERE code = $1`, m.Code)
	st.exec(`UPDATE rooms SET status = 'playing' WHERE code = $1`, b.Code)
	c := st.conflict("POST", "/api/rooms/"+d.Code+"/join", "ana", `{"switch":true}`, b.Code, "playing", false)
	if !slices.Equal(codes(c.Others), codes([]CurrentRoom{{Code: a.Code}, {Code: m.Code}})) {
		t.Fatalf("others %+v", c.Others)
	}
	st.exec(`UPDATE rooms SET status = 'lobby' WHERE code = $1`, b.Code)
	st.exec(`UPDATE rooms SET status = 'playing' WHERE code = $1`, m.Code)

	// Leaving each one works.
	st.exec(`UPDATE rooms SET status = 'finished' WHERE code = $1`, m.Code)
	st.do("POST", "/api/rooms/"+b.Code+"/leave", "ana", "", 200)
	if got := st.players(b.Code); strings.Join(got, ",") != "bia" {
		t.Fatalf("room B %v", got)
	}
	c = st.conflict("POST", "/api/rooms/"+d.Code+"/join", "ana", "", a.Code, "lobby", true)
	if len(c.Others) != 1 || c.Others[0].Code != m.Code || c.Others[0].Status != "finished" ||
		c.Error != "Você já está nas salas "+a.Code+" (Backdoor) e "+m.Code+" (Backdoor). Saia delas para entrar em outra." {
		t.Fatalf("conflict %+v", c)
	}

	// Switching leaves all that are left.
	st.do("POST", "/api/rooms/"+d.Code+"/join", "ana", `{"switch":true}`, 200)
	if rooms := decodeAs[[]RoomSummary](t, st.do("GET", "/api/rooms", "ana", "", 200)); len(rooms) != 1 || rooms[0].Code != d.Code {
		t.Fatalf("ana's rooms %+v", rooms)
	}
	if status, _ := st.roomStatus(a.Code); status != "closed" {
		t.Fatalf("room A: %s", status)
	}
	if got := st.players(m.Code); strings.Join(got, ",") != "caio" {
		t.Fatalf("room M %v", got)
	}
}

// Two taps at once (two tabs, two rooms) still leave the person in one room.
func TestOneRoomRace(t *testing.T) {
	st := newSantaTest(t, false)
	rooms := []string{st.room("bia").Code, st.room("caio").Code, st.room("duda").Code}
	got := make([]int, len(rooms))
	var wg sync.WaitGroup
	for i, code := range rooms {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i], _ = st.call("POST", "/api/rooms/"+code+"/join", "ana", "")
		}()
	}
	wg.Wait()
	slices.Sort(got)
	if !slices.Equal(got, []int{200, 409, 409}) {
		t.Fatalf("answers %v, want one 200", got)
	}
	if n := len(decodeAs[[]RoomSummary](t, st.do("GET", "/api/rooms", "ana", "", 200))); n != 1 {
		t.Fatalf("ana is in %d rooms", n)
	}
}

// Two people switching into each other's rooms at once (Ana from A to B, Bia from B to A): the
// rooms are locked in one order, so neither waits on the other (Postgres would end that as a
// deadlock, a 500), and each ends up in exactly one room.
func TestCrossSwitch(t *testing.T) {
	st := newSantaTest(t, false)
	a, b := st.room("ana"), st.room("bia")
	// Caio and Duda keep the rooms open, so both switches go through.
	st.do("POST", "/api/rooms/"+a.Code+"/join", "caio", "", 200)
	st.do("POST", "/api/rooms/"+b.Code+"/join", "duda", "", 200)
	in := map[string]string{"ana": a.Code, "bia": b.Code}
	cross := func() map[string]int {
		to := map[string]string{"ana": in["bia"], "bia": in["ana"]}
		got := map[string]int{}
		var mu sync.Mutex
		var wg sync.WaitGroup
		for _, who := range []string{"ana", "bia"} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				status, out := st.call("POST", "/api/rooms/"+to[who]+"/join", who, `{"switch":true}`)
				if status == 500 {
					t.Errorf("%s switching to %s: %d %s", who, to[who], status, out)
				}
				mu.Lock()
				got[who] = status
				mu.Unlock()
			}()
		}
		wg.Wait()
		for _, who := range []string{"ana", "bia"} {
			rooms := decodeAs[[]RoomSummary](t, st.do("GET", "/api/rooms", who, "", 200))
			if len(rooms) != 1 {
				t.Fatalf("%s is in %d rooms: %+v", who, len(rooms), rooms)
			}
			in[who] = rooms[0].Code
		}
		return got
	}
	for round := range 10 {
		before := map[string]string{"ana": in["ana"], "bia": in["bia"]}
		if got := cross(); got["ana"] != 200 || got["bia"] != 200 || in["ana"] != before["bia"] || in["bia"] != before["ana"] {
			t.Fatalf("round %d: answers %v, ana in %s, bia in %s", round, got, in["ana"], in["bia"])
		}
	}

	// Alone in their rooms, whoever goes first closes their room on the way out: the other one's
	// switch finds it gone, and they end up together.
	st.do("POST", "/api/rooms/"+in["ana"]+"/leave", "caio", "", 200)
	st.do("POST", "/api/rooms/"+in["bia"]+"/leave", "duda", "", 200)
	got := cross()
	answers := []int{got["ana"], got["bia"]}
	slices.Sort(answers)
	if !slices.Equal(answers, []int{200, 404}) || in["ana"] != in["bia"] {
		t.Fatalf("answers %v, ana in %s, bia in %s", got, in["ana"], in["bia"])
	}
}

// The lock a join takes on the person doesn't hold up rows that only point at them, such as an
// invite to them (its foreign key checks their users row).
func TestPersonLockLetsInvitesThrough(t *testing.T) {
	st := newSantaTest(t, false)
	a := st.room("ana")
	ctx := context.Background()
	tx, err := st.app.db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := lockPerson(ctx, tx, st.ids["bia"]); err != nil {
		t.Fatal(err)
	}
	err = pgx.BeginFunc(ctx, st.app.db, func(other pgx.Tx) error {
		if _, err := other.Exec(ctx, `SET LOCAL lock_timeout = '1s'`); err != nil {
			return err
		}
		_, err := other.Exec(ctx, `INSERT INTO room_invites (room_id, from_id, to_id) SELECT id, $2, $3 FROM rooms WHERE code = $1 AND status = 'lobby'`,
			a.Code, st.ids["ana"], st.ids["bia"])
		return err
	})
	if err != nil {
		t.Fatalf("inviting someone whose join is under way: %v", err)
	}
}
