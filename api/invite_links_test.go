package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// newcomer is someone who just made an account: no name or @ yet (not onboarded).
func (st *santaTest) newcomer(handle string) {
	st.t.Helper()
	st.accounts.people[handle] = &Account{ID: "00000000-0000-4000-8000-000000000099", Email: handle + "@example.test", UpdatedAt: time.Unix(1, 0)}
	st.do("GET", "/api/me", handle, "", 200)
}

// link is a member's invite link token.
func (st *santaTest) link(path, handle string) string {
	st.t.Helper()
	l := decodeAs[InviteLink](st.t, st.do("POST", path+"/link", handle, "", 200))
	if !inviteTokenRe.MatchString(l.Token) {
		st.t.Fatalf("token %q", l.Token)
	}
	return l.Token
}

func (st *santaTest) preview(token, handle string) InvitePreview {
	st.t.Helper()
	return decodeAs[InvitePreview](st.t, st.do("GET", "/api/links/"+token, handle, "", 200))
}

func (st *santaTest) room(handle string) RoomView {
	st.t.Helper()
	return decodeAs[RoomView](st.t, st.do("POST", "/api/rooms", handle, `{"game":"backdoor"}`, 201))
}

func TestInviteLinkToARoom(t *testing.T) {
	st := newSantaTest(t, false)
	room := st.room("ana")
	path := "/api/rooms/" + room.Code

	// Only people in the room get a link, and always the same one.
	st.fails("POST", path+"/link", "bia", "", 403, "Entre na sala primeiro.")
	token := st.link(path, "ana")
	if again := st.link(path, "ana"); again != token {
		t.Fatalf("second link %q, want %q", again, token)
	}

	// Anyone sees who invited them to what, logged in or not, without joining.
	p := st.preview(token, "")
	if p.Kind != "room" || p.Inviter.Handle != "ana" || p.Room == nil || p.Room.Code != room.Code || p.Room.Game.ID != "backdoor" ||
		p.Room.Players != 1 || p.Member || p.Closed != "" || p.Santa != nil {
		t.Fatalf("preview %+v", p)
	}
	if p := st.preview(token, "ana"); !p.Member {
		t.Fatalf("ana's own preview %+v", p)
	}

	// Accepting joins and says where the room is; someone already in just gets it back.
	out := st.do("POST", "/api/links/"+token+"/accept", "bia", "", 200)
	if !strings.Contains(out, `"path":"/sala/`+room.Code+`"`) {
		t.Fatalf("accept: %s", out)
	}
	st.do("POST", "/api/links/"+token+"/accept", "bia", "", 200)
	if p := st.preview(token, "bia"); !p.Member || p.Room.Players != 2 {
		t.Fatalf("bia's preview %+v", p)
	}

	// Another member has a link of their own.
	if other := st.link(path, "bia"); other == token {
		t.Fatal("bia got ana's link")
	}

	// Nobody joins without a name and @, nor while logged out.
	st.newcomer("novo")
	st.fails("POST", "/api/links/"+token+"/accept", "novo", "", 403, "Escolha seu nome e seu @ antes de entrar.")
	st.fails("POST", "/api/links/"+token+"/accept", "", "", 401, "")

	// Once the match starts, the link says so; players still get back in.
	st.exec(`UPDATE rooms SET status = 'playing' WHERE code = $1`, room.Code)
	if p := st.preview(token, "caio"); p.Closed != "A partida já começou nessa sala. Quando acabar, você entra." || !p.Waiting {
		t.Fatalf("preview while playing %+v", p)
	}
	st.fails("POST", "/api/links/"+token+"/accept", "caio", "", 409, "A partida já começou nessa sala.")
	st.do("POST", "/api/links/"+token+"/accept", "bia", "", 200)
	st.exec(`UPDATE rooms SET status = 'finished' WHERE code = $1`, room.Code)
	if p := st.preview(token, "caio"); !strings.HasPrefix(p.Closed, "A partida acabou de terminar.") || !p.Waiting {
		t.Fatalf("preview after the match %+v", p)
	}
	st.exec(`UPDATE rooms SET status = 'lobby' WHERE code = $1`, room.Code)
	if p := st.preview(token, "caio"); p.Closed != "" || p.Waiting {
		t.Fatalf("preview back in the lobby %+v", p)
	}
	st.exec(`UPDATE rooms SET status = 'playing' WHERE code = $1`, room.Code)

	// A closed room's code goes to a new room: the old link doesn't follow it.
	st.exec(`UPDATE rooms SET status = 'closed' WHERE code = $1`, room.Code)
	st.exec(`INSERT INTO rooms (code, game, host_id) VALUES ($1, 'backdoor', $2)`, room.Code, st.ids["duda"])
	if p := st.preview(token, "bia"); p.Closed != "Essa sala já fechou." || p.Member || p.Waiting {
		t.Fatalf("preview of a closed room %+v", p)
	}
	st.fails("POST", "/api/links/"+token+"/accept", "caio", "", 410, "Essa sala já fechou.")
}

func TestInviteLinkToAFullRoom(t *testing.T) {
	st := newSantaTest(t, false)
	room := st.room("ana")
	token := st.link("/api/rooms/"+room.Code, "ana")
	g, _ := findGame("backdoor")
	// The house bots fill the other seats.
	st.exec(`INSERT INTO room_players (room_id, user_id)
		SELECT r.id, u.id FROM rooms r, (SELECT id FROM users WHERE is_bot ORDER BY name LIMIT $2) u WHERE r.code = $1`, room.Code, g.MaxPlayers-1)
	if p := st.preview(token, "fabi"); p.Closed != "A sala está cheia. Se alguém sair, você entra." || !p.Waiting || p.Room.Players != g.MaxPlayers {
		t.Fatalf("preview of a full room %+v", p)
	}
	st.fails("POST", "/api/links/"+token+"/accept", "fabi", "", 409, "A sala está cheia.")
}

func TestInviteLinkToASecretSanta(t *testing.T) {
	st := newSantaTest(t, false)
	g := st.create("ana", "Firma", 10)
	path := "/api/secret-santas/" + g.ID
	st.add(g.ID, "ana", "bia")

	// Members get a link; outsiders don't even learn the group exists.
	st.fails("POST", path+"/link", "caio", "", 404, santaNotFound)
	token := st.link(path, "bia")

	p := st.preview(token, "")
	if p.Kind != "santa" || p.Inviter.Handle != "bia" || p.Santa == nil || p.Santa.Name != "Firma" || p.Santa.Organizer != "ana" ||
		p.Santa.Members != 2 || p.Santa.ExchangeOn != st.day(10) || p.Closed != "" || p.Room != nil {
		t.Fatalf("preview %+v", p)
	}

	// The link is the invite: no friendship or invite needed.
	out := st.do("POST", "/api/links/"+token+"/accept", "caio", "", 200)
	if !strings.Contains(out, `"path":"/amigo-oculto/`+g.ID+`"`) {
		t.Fatalf("accept: %s", out)
	}
	if got := st.get(g.ID, "caio"); len(got.Members) != 3 {
		t.Fatalf("members %+v", got.Members)
	}
	st.do("POST", "/api/links/"+token+"/accept", "caio", "", 200)

	// A pending invite is answered by joining through a link.
	st.befriend("ana", "duda")
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["duda"]+`"}`, 200)
	st.do("POST", "/api/links/"+token+"/accept", "duda", "", 200)
	var pending int
	if err := st.app.db.QueryRow(t.Context(), `SELECT count(*) FROM secret_santa_invites WHERE to_id = $1 AND status = 'pending'`, st.ids["duda"]).Scan(&pending); err != nil || pending != 0 {
		t.Fatalf("duda's pending invites: %d %v", pending, err)
	}

	// Someone the organizer took out doesn't come back through a link, only with a new invite.
	st.do("DELETE", path+"/members/"+st.ids["caio"], "ana", "", 204)
	if p := st.preview(token, "caio"); p.Closed != santaRemovedMsg || p.Member {
		t.Fatalf("preview after caio was removed %+v", p)
	}
	st.fails("POST", "/api/links/"+token+"/accept", "caio", "", 403, santaRemovedMsg)
	if p := st.preview(token, "edu"); p.Closed != "" {
		t.Fatalf("someone else's preview after caio was removed %+v", p)
	}
	st.befriend("bia", "caio")
	st.do("POST", path+"/invites", "bia", `{"user_id":"`+st.ids["caio"]+`"}`, 200)
	if p := st.preview(token, "caio"); p.Closed != "" {
		t.Fatalf("preview with a new invite %+v", p)
	}
	st.do("POST", "/api/links/"+token+"/accept", "caio", "", 200)
	// Back in for good: after leaving on their own, a link works again, even if the organizer
	// tries to remove them meanwhile from a page that hadn't caught up.
	st.do("POST", path+"/leave", "caio", "", 200)
	st.do("DELETE", path+"/members/"+st.ids["caio"], "ana", "", 204)
	st.do("POST", "/api/links/"+token+"/accept", "caio", "", 200)

	// When whoever shared the link leaves, the link stops working.
	st.do("POST", path+"/leave", "bia", "", 200)
	if p := st.preview(token, "edu"); p.Closed != santaLinkGoneMsg {
		t.Fatalf("preview after bia left %+v", p)
	}
	st.fails("POST", "/api/links/"+token+"/accept", "edu", "", 410, santaLinkGoneMsg)

	// After the draw nobody new gets in, and there are no new links.
	ana := st.link(path, "ana")
	st.do("POST", path+"/draw", "ana", "", 200)
	st.fails("POST", path+"/link", "ana", "", 409, santaDrawnMsg)
	if p := st.preview(ana, "edu"); p.Closed != santaDrawnMsg {
		t.Fatalf("preview after the draw %+v", p)
	}
	if p := st.preview(ana, "caio"); p.Closed != "" || !p.Member {
		t.Fatalf("a member's preview after the draw %+v", p)
	}
	st.fails("POST", "/api/links/"+ana+"/accept", "edu", "", 409, "O sorteio já foi feito. Peça para quem organizou desfazer o sorteio para você entrar.")
	st.do("POST", "/api/links/"+ana+"/accept", "caio", "", 200)

	// Deleting the group takes its links along.
	st.do("DELETE", path, "ana", "", 204)
	st.fails("GET", "/api/links/"+ana, "", "", 404, inviteNotFound)
}

func TestInviteLinkTokens(t *testing.T) {
	st := newSantaTest(t, false)
	for _, token := range []string{"nope", "abcdefghijkl", "ABCDEFGHJKMN", "aaaaaaaaaaaa"} {
		st.fails("GET", "/api/links/"+token, "", "", 404, inviteNotFound)
		st.fails("POST", "/api/links/"+token+"/accept", "ana", "", 404, inviteNotFound)
	}
	seen := map[string]bool{}
	for range 200 {
		tok, err := newInviteToken()
		if err != nil || !inviteTokenRe.MatchString(tok) || seen[tok] {
			t.Fatalf("token %q %v", tok, err)
		}
		seen[tok] = true
	}

	// The preview works without a cookie, and with a stale one.
	room := st.room("ana")
	token := st.link("/api/rooms/"+room.Code, "ana")
	req := httptest.NewRequest("GET", "/api/links/"+token, nil)
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "tok-nobody"})
	rec := httptest.NewRecorder()
	st.h.ServeHTTP(rec, req)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"member":false`) {
		t.Fatalf("stale cookie: %d %s", rec.Code, rec.Body.String())
	}
}

// The room page joins by code; the link joins by room id. Both go through joinRoom.
func TestJoinRoomByCode(t *testing.T) {
	st := newSantaTest(t, false)
	room := st.room("ana")
	path := "/api/rooms/" + room.Code
	st.fails("POST", "/api/rooms/ZZZZ/join", "bia", "", 404, "Não encontramos uma sala com esse código.")
	st.fails("POST", "/api/rooms/nope/join", "bia", "", 404, "Não encontramos uma sala com esse código.")

	// Joining answers a pending invite to the room.
	st.befriend("ana", "bia")
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["bia"]+`"}`, 200)
	v := decodeAs[RoomView](t, st.do("POST", path+"/join", "bia", "", 200))
	if v.Code != room.Code || len(v.Players) != 2 {
		t.Fatalf("room after bia joined %+v", v)
	}
	var pending int
	if err := st.app.db.QueryRow(t.Context(), `SELECT count(*) FROM room_invites WHERE to_id = $1 AND status = 'pending'`, st.ids["bia"]).Scan(&pending); err != nil || pending != 0 {
		t.Fatalf("bia's pending room invites: %d %v", pending, err)
	}
	if v := decodeAs[RoomView](t, st.do("POST", path+"/join", "bia", "", 200)); len(v.Players) != 2 {
		t.Fatalf("joining twice %+v", v)
	}

	st.exec(`UPDATE rooms SET status = 'playing' WHERE code = $1`, room.Code)
	st.fails("POST", path+"/join", "caio", "", 409, "A partida já começou nessa sala.")
	st.do("POST", path+"/join", "bia", "", 200)
}
