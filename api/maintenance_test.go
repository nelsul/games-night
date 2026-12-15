package main

import (
	"strings"
	"testing"
)

// Only admins see and change which games are in maintenance.
func TestMaintenanceIsForAdminsOnly(t *testing.T) {
	st := newSantaTest(t, false)
	st.exec(`UPDATE users SET is_admin = true WHERE handle = 'ana'`)

	for _, req := range [][2]string{{"GET", "/api/admin/games"}, {"PUT", "/api/admin/games/capybaras/maintenance"}, {"DELETE", "/api/admin/games/capybaras/maintenance"}} {
		st.fails(req[0], req[1], "bia", `{}`, 403, "Só admins podem fazer isso.")
		st.fails(req[0], req[1], "", `{}`, 401, "")
	}
	if n := st.count(`SELECT count(*) FROM game_maintenance`); n != 0 {
		t.Fatalf("%d games in maintenance after refused calls", n)
	}

	list := decodeAs[[]AdminGame](t, st.do("GET", "/api/admin/games", "ana", "", 200))
	if len(list) == 0 {
		t.Fatal("no games listed")
	}
	for _, g := range list {
		if g.Maintenance != nil || g.Name == "" {
			t.Fatalf("game %+v", g)
		}
	}

	st.fails("PUT", "/api/admin/games/nope/maintenance", "ana", `{}`, 404, "Jogo não encontrado.")
	st.fails("DELETE", "/api/admin/games/nope/maintenance", "ana", ``, 404, "Jogo não encontrado.")
	st.fails("PUT", "/api/admin/games/capybaras/maintenance", "ana", `{"note":"`+strings.Repeat("a", 201)+`"}`, 400, "Use no máximo 200 caracteres.")

	// On, with a note; the note changes without moving since; off again.
	list = decodeAs[[]AdminGame](t, st.do("PUT", "/api/admin/games/capybaras/maintenance", "ana", `{"note":" Corrigindo o placar. "}`, 200))
	got := adminGame(list, "capybaras")
	if got.Maintenance == nil || got.Maintenance.Note != "Corrigindo o placar." || got.SetBy != "ana" {
		t.Fatalf("capybaras after PUT: %+v", got)
	}
	since := got.Maintenance.Since
	got = adminGame(decodeAs[[]AdminGame](t, st.do("PUT", "/api/admin/games/capybaras/maintenance", "ana", `{"note":"Volta amanhã."}`, 200)), "capybaras")
	if got.Maintenance == nil || got.Maintenance.Note != "Volta amanhã." || !got.Maintenance.Since.Equal(since) {
		t.Fatalf("capybaras after a new note: %+v", got)
	}
	got = adminGame(decodeAs[[]AdminGame](t, st.do("DELETE", "/api/admin/games/capybaras/maintenance", "ana", "", 200)), "capybaras")
	if got.Maintenance != nil {
		t.Fatalf("capybaras still in maintenance: %+v", got)
	}
	st.do("DELETE", "/api/admin/games/capybaras/maintenance", "ana", "", 200) // already back: fine
}

func adminGame(list []AdminGame, id string) AdminGame {
	for _, g := range list {
		if g.ID == id {
			return g
		}
	}
	return AdminGame{}
}

// While a game is in maintenance nobody can create a room for it or start a match of it;
// it stays listed, and matches already being played go on to the end.
func TestMaintenanceBlocksNewRoomsAndMatches(t *testing.T) {
	st := newSantaTest(t, false)
	st.exec(`UPDATE users SET is_admin = true WHERE handle = 'ana'`)

	// A lobby waiting on capybaras, full with bots; and a match of it already running.
	lobby := decodeAs[RoomView](t, st.do("POST", "/api/rooms", "bia", `{"game":"capybaras"}`, 201))
	st.do("POST", "/api/rooms/"+lobby.Code+"/bots", "bia", `{"count":3}`, 200)
	running := decodeAs[RoomView](t, st.do("POST", "/api/rooms", "caio", `{"game":"capybaras"}`, 201))
	st.do("POST", "/api/rooms/"+running.Code+"/bots", "caio", `{"count":3}`, 200)
	st.do("POST", "/api/rooms/"+running.Code+"/start", "caio", "", 200)

	st.do("PUT", "/api/admin/games/capybaras/maintenance", "ana", `{"note":"Corrigindo um bug."}`, 200)

	// Still listed, marked in maintenance; other games aren't.
	for _, g := range decodeAs[[]Game](t, st.do("GET", "/api/games", "", "", 200)) {
		if (g.ID == "capybaras") != (g.Maintenance != nil) {
			t.Fatalf("catalog: %s maintenance %+v", g.ID, g.Maintenance)
		}
		if g.ID == "capybaras" && g.Maintenance.Note != "Corrigindo um bug." {
			t.Fatalf("catalog note %q", g.Maintenance.Note)
		}
	}

	// No new room, not even switching out of another one; other games are fine.
	st.fails("POST", "/api/rooms", "duda", `{"game":"capybaras"}`, 409, maintenanceMsg)
	st.fails("POST", "/api/rooms", "bia", `{"game":"capybaras","switch":true}`, 409, maintenanceMsg)
	if got := st.players(lobby.Code); strings.Join(got, ",") != "bia" {
		t.Fatalf("a refused switch moved bia out: %v", got)
	}
	other := decodeAs[RoomView](t, st.do("POST", "/api/rooms", "duda", `{"game":"fofoca"}`, 201))
	if other.Game.Maintenance != nil {
		t.Fatalf("fofoca in maintenance: %+v", other.Game)
	}

	// The lobby sees it and can't start.
	v := decodeAs[RoomView](t, st.do("GET", "/api/rooms/"+lobby.Code, "bia", "", 200))
	if v.Game.Maintenance == nil || v.Game.Maintenance.Note != "Corrigindo um bug." {
		t.Fatalf("lobby's game: %+v", v.Game)
	}
	st.fails("POST", "/api/rooms/"+lobby.Code+"/start", "bia", "", 409, maintenanceMsg)
	if status, _ := st.roomStatus(lobby.Code); status != "lobby" {
		t.Fatalf("lobby is %s", status)
	}

	// The running match goes on to its end; once back in the lobby
	// ("play again") it can't start the next one.
	if status, _ := st.roomStatus(running.Code); status != "playing" {
		t.Fatalf("running match is %s", status)
	}
	if n := st.count(`SELECT count(*) FROM matches m JOIN rooms r ON r.id = m.room_id WHERE r.code = $1 AND m.status = 'playing'`, running.Code); n != 1 {
		t.Fatalf("%d open matches in the running room", n)
	}
	st.do("POST", "/api/rooms/"+running.Code+"/stop", "caio", "", 200)
	st.fails("POST", "/api/rooms/"+running.Code+"/start", "caio", "", 409, maintenanceMsg)

	// Back on the table: everything works again.
	st.do("DELETE", "/api/admin/games/capybaras/maintenance", "ana", "", 200)
	v = decodeAs[RoomView](t, st.do("GET", "/api/rooms/"+lobby.Code, "bia", "", 200))
	if v.Game.Maintenance != nil {
		t.Fatalf("lobby's game after: %+v", v.Game)
	}
	st.do("POST", "/api/rooms/"+lobby.Code+"/start", "bia", "", 200)
	st.do("POST", "/api/rooms/"+running.Code+"/start", "caio", "", 200)
	st.do("POST", "/api/rooms", "edu", `{"game":"capybaras"}`, 201)
}
