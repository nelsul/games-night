package main

import "testing"

// Bots only sit at tables whose game can play them (games.BotPlayer): in any other game they
// would never move, and the match would wait on them forever.
func TestBotsOnlyWhereTheGamePlaysThem(t *testing.T) {
	st := newSantaTest(t, false)

	bots := map[string]bool{}
	for _, g := range decodeAs[[]Game](t, st.do("GET", "/api/games", "ana", "", 200)) {
		bots[g.ID] = g.Bots
	}
	if !bots["capybaras"] || bots["fofoca"] {
		t.Fatalf("which games take bots: %v", bots)
	}

	// A game without bots: the host can't add them...
	room := decodeAs[RoomView](t, st.do("POST", "/api/rooms", "ana", `{"game":"fofoca"}`, 201))
	path := "/api/rooms/" + room.Code
	if room.Game.Bots || room.Game.ID != "fofoca" {
		t.Fatalf("room's game: %+v", room.Game)
	}
	st.fails("POST", path+"/bots", "ana", `{"count":1}`, 400, "Esse jogo não tem bots.")
	if got := st.count(`SELECT count(*) FROM room_players p JOIN users u ON u.id = p.user_id JOIN rooms r ON r.id = p.room_id
		WHERE r.code = $1 AND u.is_bot`, room.Code); got != 0 {
		t.Fatalf("%d bots joined", got)
	}

	// ...and one left in the room from before can't start a match.
	for _, h := range []string{"bia", "caio", "duda"} {
		st.do("POST", path+"/join", h, "", 200)
	}
	st.exec(`INSERT INTO room_players (room_id, user_id)
		SELECT r.id, (SELECT id FROM users WHERE is_bot ORDER BY created_at LIMIT 1) FROM rooms r WHERE r.code = $1`, room.Code)
	st.fails("POST", path+"/start", "ana", "", 400, "Esse jogo não tem bots: tire os bots da sala para começar.")
	if status, _ := st.roomStatus(room.Code); status != "lobby" {
		t.Fatalf("the match started with a bot: %s", status)
	}

	// A game that plays bots takes them.
	other := decodeAs[RoomView](t, st.do("POST", "/api/rooms", "edu", `{"game":"capybaras"}`, 201))
	if !other.Game.Bots {
		t.Fatalf("capybaras room: %+v", other.Game)
	}
	st.do("POST", "/api/rooms/"+other.Code+"/bots", "edu", `{"count":1}`, 200)
}
