package main

import (
	"testing"
)

func (st *santaTest) stats() AdminStats {
	st.t.Helper()
	return decodeAs[AdminStats](st.t, st.do("GET", "/api/admin/stats", "ana", "", 200))
}

func adminGameStats(t *testing.T, s AdminStats, id string) AdminGameStats {
	t.Helper()
	for _, g := range s.Games {
		if g.ID == id {
			return g
		}
	}
	t.Fatalf("game %s not in %+v", id, s.Games)
	return AdminGameStats{}
}

func TestAdminStats(t *testing.T) {
	st := newSantaTest(t, false)
	st.exec(`UPDATE users SET is_admin = true WHERE handle = 'ana'`)
	st.fails("GET", "/api/admin/stats", "bia", "", 403, "Só admins podem fazer isso.")
	st.fails("GET", "/api/admin/stats", "", "", 401, "")

	// Nothing yet: six people (the bots don't count), every game of the catalog at zero.
	s := st.stats()
	if s.Rooms != (AdminRoomStats{}) || s.Matches != (StatWindows{}) || s.SecretSantas != (StatWindows{}) || s.Retros != (StatWindows{}) {
		t.Fatalf("empty stats: %+v", s)
	}
	if want := (StatWindows{6, 6, 6, 6}); s.People.Total != 6 || s.People.New != want || s.People.Active != want || s.People.Online != 0 {
		t.Fatalf("people at the start: %+v", s.People)
	}
	if bots := st.count(`SELECT count(*) FROM users WHERE is_bot`); bots == 0 {
		t.Fatal("no bots to leave out")
	}
	if len(s.Games) == 0 || s.Games[0].Matches != (StatWindows{}) || adminGameStats(t, s, "backdoor").Name != "Backdoor" || s.At.IsZero() {
		t.Fatalf("games at the start: %+v", s.Games)
	}

	// Rooms: one now, one 3 days ago (playing), one 10 days ago (closed), one 40 days ago.
	for _, h := range []string{"ana", "bia", "caio", "duda"} {
		st.room(h)
	}
	age := func(table, owner, handle, interval string) {
		t.Helper()
		st.exec(`UPDATE `+table+` SET created_at = now() - $2::interval WHERE `+owner+` = $1`, st.ids[handle], interval)
	}
	age("rooms", "host_id", "bia", "3 days")
	age("rooms", "host_id", "caio", "10 days")
	age("rooms", "host_id", "duda", "40 days")
	st.exec(`UPDATE rooms SET status = 'playing' WHERE host_id = $1`, st.ids["bia"])
	st.exec(`UPDATE rooms SET status = 'closed' WHERE host_id = $1`, st.ids["caio"])

	// Matches: two of Backdoor (one still on), one of Banco Manaux, one of a game that is gone.
	st.exec(`INSERT INTO matches (room_code, game, status, started_at) VALUES
		('AAAA', 'backdoor', 'finished', now() - interval '1 hour'),
		('AAAB', 'backdoor', 'playing', now() - interval '2 days'),
		('AAAC', 'manaux', 'finished', now() - interval '20 days'),
		('AAAD', 'gone', 'stopped', now() - interval '60 days')`)

	// A Secret Santa group, and two retrospectives (one from 8 days ago).
	st.create("ana", "Família", 20)
	st.retro("ana", "Turma")
	st.retro("bia", "Firma")
	age("retros", "host_id", "bia", "8 days")

	// People: Bia used it 2 days ago, Caio 10, Duda 40, Edu never; Fabi arrived 45 days ago.
	for h, ago := range map[string]string{"bia": "2 days", "caio": "10 days", "duda": "40 days"} {
		st.exec(`UPDATE users SET last_seen_at = now() - $2::interval WHERE id = $1`, st.ids[h], ago)
	}
	st.exec(`UPDATE users SET last_seen_at = NULL WHERE id = $1`, st.ids["edu"])
	st.exec(`UPDATE users SET created_at = now() - interval '45 days' WHERE id = $1`, st.ids["fabi"])
	// Ana has the site open in two tabs, Bia in one.
	for _, h := range []string{"ana", "ana", "bia"} {
		st.app.hub.add(userChannel(st.ids[h]), &client{userID: st.ids[h], send: make(chan []byte, 1), kicked: make(chan struct{})})
	}

	s = st.stats()
	if want := (AdminRoomStats{Open: 3, Playing: 1, Created: StatWindows{1, 2, 3, 4}}); s.Rooms != want {
		t.Errorf("rooms: %+v, want %+v", s.Rooms, want)
	}
	if want := (StatWindows{1, 2, 3, 4}); s.Matches != want {
		t.Errorf("matches: %+v, want %+v", s.Matches, want)
	}
	if want := (StatWindows{1, 1, 1, 1}); s.SecretSantas != want {
		t.Errorf("secret santas: %+v, want %+v", s.SecretSantas, want)
	}
	if want := (StatWindows{1, 1, 2, 2}); s.Retros != want {
		t.Errorf("retrospectives: %+v, want %+v", s.Retros, want)
	}
	if want := (AdminPeopleStats{Online: 2, Total: 6, Active: StatWindows{2, 3, 4, 5}, New: StatWindows{5, 5, 5, 6}}); s.People != want {
		t.Errorf("people: %+v, want %+v", s.People, want)
	}
	// The most played in the last 30 days first; a game that left the catalog keeps its count.
	if s.Games[0].ID != "backdoor" || s.Games[1].ID != "manaux" {
		t.Errorf("games order: %s, %s", s.Games[0].ID, s.Games[1].ID)
	}
	if g := adminGameStats(t, s, "backdoor"); g.Matches != (StatWindows{1, 2, 2, 2}) || g.Playing != 1 {
		t.Errorf("backdoor: %+v", g)
	}
	if g := adminGameStats(t, s, "manaux"); g.Matches != (StatWindows{0, 0, 1, 1}) || g.Playing != 0 || g.Name != "Banco Manaux" {
		t.Errorf("manaux: %+v", g)
	}
	if g := adminGameStats(t, s, "gone"); g.Matches != (StatWindows{0, 0, 0, 1}) || g.Name != "gone" {
		t.Errorf("a game that is gone: %+v", g)
	}
	if g := adminGameStats(t, s, "escala"); g.Matches != (StatWindows{}) {
		t.Errorf("escala, never played: %+v", g)
	}
}

// Any request with a session notes that the person used the site, at most every few minutes.
func TestLastSeenFollowsRequests(t *testing.T) {
	st := newSantaTest(t, false)
	seen := func() bool {
		return st.count(`SELECT count(*) FROM users WHERE id = $1 AND last_seen_at > now() - interval '1 minute'`, st.ids["edu"]) == 1
	}
	if !seen() {
		t.Fatal("edu's first request didn't note it")
	}
	st.exec(`UPDATE users SET last_seen_at = NULL WHERE id = $1`, st.ids["edu"])
	st.do("GET", "/api/me", "edu", "", 200)
	if seen() {
		t.Error("a request right after another wrote last_seen_at again")
	}
	st.app.seen.mu.Lock()
	st.app.seen.at = nil // as if a few minutes had passed
	st.app.seen.mu.Unlock()
	st.do("GET", "/api/me", "edu", "", 200)
	if !seen() {
		t.Error("a request a while later didn't note it")
	}
	// Bots never make requests, so they are never seen.
	if n := st.count(`SELECT count(*) FROM users WHERE is_bot AND last_seen_at IS NOT NULL`); n != 0 {
		t.Errorf("%d bots seen", n)
	}
}
