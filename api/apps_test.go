package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/nelsul/games-night/api/games"
)

func TestDevicesRegisterMoveDelete(t *testing.T) {
	pt := newPushTest(t)
	owner := func(token string) (user string, sandbox bool, app string) {
		t.Helper()
		err := pt.app.db.QueryRow(context.Background(), `SELECT user_id, sandbox, app FROM devices WHERE token = $1`, token).Scan(&user, &sandbox, &app)
		if isNoRows(err) {
			return "", false, ""
		} else if err != nil {
			t.Fatal(err)
		}
		return user, sandbox, app
	}
	ios := strings.Repeat("ab", 32)
	body := func(token, platform string, sandbox bool) string {
		b, _ := json.Marshal(map[string]any{"token": token, "platform": platform, "app": "com.nelsul.gamesnight", "sandbox": sandbox})
		return string(b)
	}

	if code, _ := pt.call("POST", "/api/me/devices", "", body(ios, "ios", true)); code != 401 {
		t.Fatalf("no session: %d", code)
	}
	pt.fails("POST", "/api/me/devices", "ana", body("short", "ios", true), 400, "Aparelho inválido.")
	pt.fails("POST", "/api/me/devices", "ana", body(ios, "web", true), 400, "Aparelho inválido.")
	pt.fails("POST", "/api/me/devices", "ana", body(ios+"/x", "ios", true), 400, "Aparelho inválido.")

	if out := pt.do("POST", "/api/me/devices", "ana", body(ios, "ios", true), 200); strings.TrimSpace(out) != `{"ok":true}` {
		t.Fatalf("register: %s", out)
	}
	if u, sb, app := owner(ios); u != pt.ids["ana"] || !sb || app != "com.nelsul.gamesnight" {
		t.Fatalf("ana's phone: %s %v %s", u, sb, app)
	}
	// Bia signs in on the same phone: it is hers now.
	pt.do("POST", "/api/me/devices", "bia", body(ios, "ios", false), 200)
	if u, sb, _ := owner(ios); u != pt.ids["bia"] || sb {
		t.Fatalf("after bia: %s %v", u, sb)
	}
	// Ana logging out elsewhere can't take it away from bia.
	pt.do("DELETE", "/api/me/devices/"+ios, "ana", "", 200)
	if u, _, _ := owner(ios); u != pt.ids["bia"] {
		t.Fatal("ana removed bia's phone")
	}
	pt.do("DELETE", "/api/me/devices/"+ios, "bia", "", 200)
	if u, _, _ := owner(ios); u != "" {
		t.Fatal("bia's phone is still there after her logout")
	}

	// An Android token, sent without the app (it defaults to the bundle id) and removed with
	// its ":" percent-encoded, as encodeURIComponent does.
	fcm := "dGVzdA:APA91b" + strings.Repeat("Zz_-", 30)
	pt.do("POST", "/api/me/devices", "caio", `{"token":"`+fcm+`","platform":"android","sandbox":false}`, 200)
	if u, _, app := owner(fcm); u != pt.ids["caio"] || app != appID {
		t.Fatalf("caio's android: %s %s", u, app)
	}
	pt.do("DELETE", "/api/me/devices/"+strings.ReplaceAll(fcm, ":", "%3A"), "caio", "", 200)
	if u, _, _ := owner(fcm); u != "" {
		t.Fatal("caio's android is still there")
	}
}

func TestDevicesKeepNewestTen(t *testing.T) {
	pt := newPushTest(t)
	tok := func(prefix string, i int) string { return fmt.Sprintf("%s%02d", prefix, i) + strings.Repeat("e5", 30) }
	has := func(token string) bool {
		return pt.count(`SELECT count(*) FROM devices WHERE token = $1 AND user_id = $2`, token, pt.ids["ana"]) == 1
	}
	anas := func() int { return pt.count(`SELECT count(*) FROM devices WHERE user_id = $1`, pt.ids["ana"]) }

	pt.device("bia", tokBia, "android")
	for i := range maxDevices {
		pt.device("ana", tok("a", i), "ios")
		// Phone 0 is the oldest, each next one a minute newer.
		pt.exec(`UPDATE devices SET updated_at = now() - make_interval(mins => $2) WHERE token = $1`, tok("a", i), maxDevices-i)
	}
	if n := anas(); n != maxDevices {
		t.Fatalf("%d phones, want %d", n, maxDevices)
	}
	// Phone 0 opens the app again, so it is the newest; an 11th phone pushes out phone 1.
	pt.device("ana", tok("a", 0), "ios")
	pt.device("ana", tok("a", maxDevices), "ios")
	if n := anas(); n != maxDevices || has(tok("a", 1)) || !has(tok("a", 0)) || !has(tok("a", maxDevices)) {
		t.Fatalf("after an 11th phone: %d, phone 1 %v, phone 0 %v", n, has(tok("a", 1)), has(tok("a", 0)))
	}
	// Bia's phone moving to ana counts too; bia's own phones were never touched.
	pt.device("ana", tokBia, "android")
	if n := anas(); n != maxDevices || has(tok("a", 2)) || !has(tokBia) {
		t.Fatalf("after bia's phone moved: %d, phone 2 %v", n, has(tok("a", 2)))
	}

	// Rows past the cap (from a race, say) still only reach the newest 10 phones.
	for i := range maxDevices + 2 {
		pt.exec(`INSERT INTO devices (token, user_id, platform, app, updated_at) VALUES ($1, $2, 'ios', $3, now() - make_interval(mins => $4))`,
			tok("c", i), pt.ids["caio"], appID, i)
	}
	pt.app.queuePush(context.Background(), []string{pt.ids["caio"]}, queuedPush{Title: "Oi", Body: "x", Path: "/", Channel: channelInvites, TTL: time.Hour})
	pt.step()
	for i := range maxDevices + 2 {
		want := 1
		if i >= maxDevices {
			want = 0
		}
		if n := len(pt.pusher.alertsTo(tok("c", i))); n != want {
			t.Fatalf("caio's phone %d (%d min old): %d pushes, want %d", i, i, n, want)
		}
	}
}

func TestWidgetData(t *testing.T) {
	pt := newPushTest(t)
	pt.useGlancers()
	widget := func(handle string) (WidgetData, map[string]json.RawMessage, string) {
		t.Helper()
		out := pt.do("GET", "/api/me/widget", handle, "", 200)
		var keys map[string]json.RawMessage
		if err := json.Unmarshal([]byte(out), &keys); err != nil {
			t.Fatal(err)
		}
		return decodeAs[WidgetData](t, out), keys, out
	}

	// Nothing yet.
	w, keys, raw := widget("fabi")
	if w.Santa != nil || w.Match != nil || w.Inbox != 0 || len(keys) != 4 {
		t.Fatalf("empty widget %s", raw)
	}
	if !regexp.MustCompile(`"updatedAt":"\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ"`).MatchString(raw) {
		t.Fatalf("updatedAt should be RFC 3339 in whole seconds: %s", raw)
	}

	// Secret Santa: the soonest exchange from today on, among ana's groups only.
	far := pt.create("ana", "Amigo da firma", 30)
	near := pt.create("ana", "Natal da Família", 3)
	pt.add(near.ID, "ana", "bia", "caio")
	pt.do("POST", "/api/secret-santas/"+near.ID+"/draw", "ana", "", 200)
	past := pt.create("ana", "Já passou", 1)
	pt.exec(`UPDATE secret_santas SET exchange_on = exchange_on - 2 WHERE id = $1`, past.ID)
	pt.create("bia", "Da bia", 1) // not ana's
	_ = far
	w, keys, raw = widget("ana")
	if w.Santa == nil || w.Santa.ID != near.ID || w.Santa.Name != "Natal da Família" || w.Santa.ExchangeOn != pt.day(3) || !w.Santa.Drawn {
		t.Fatalf("santa %s", raw)
	}
	var santaKeys map[string]any
	_ = json.Unmarshal(keys["santa"], &santaKeys)
	if len(santaKeys) != 4 {
		t.Fatalf("santa should be id, name, exchangeOn and drawn only: %s", keys["santa"])
	}
	// Never whom anyone drew.
	for _, h := range []string{"bia", "caio", "giftee"} {
		if strings.Contains(raw, h) {
			t.Fatalf("the widget mentions %q: %s", h, raw)
		}
	}
	// An exchange today wins: "Hoje!".
	today := pt.create("ana", "Hoje tem", 0)
	if w, _, _ := widget("ana"); w.Santa == nil || w.Santa.ID != today.ID {
		t.Fatalf("today's exchange: %+v", w.Santa)
	}

	// Match: a lobby, then (after leaving it) a match being played.
	lobby := pt.room("duda")
	if w, _, raw := widget("duda"); w.Match == nil || w.Match.Room != lobby.Code || w.Match.Status != "lobby" ||
		w.Match.Line != "Sala de espera · 1 pessoa" || w.Match.GameID != "backdoor" || w.Match.Game != "Backdoor" || w.Match.YourTurn {
		t.Fatalf("lobby %s", raw)
	}
	pt.do("POST", "/api/rooms/"+lobby.Code+"/leave", "duda", "", 200)
	code, room := pt.playing("capybaras", "duda", "edu")
	pt.glance(room, &games.Glance{Title: "Rodada 3 de 10", Status: "Vez de duda", Waiting: map[string]string{pt.ids["duda"]: "Sua vez!"}})
	// Someone in a lobby too, from before the one-room rule: the match wins even though the
	// lobby is newer.
	pt.exec(`INSERT INTO rooms (code, game, host_id, updated_at) VALUES ('LGCY', 'backdoor', $1, now() + interval '1 minute')`, pt.ids["duda"])
	pt.exec(`INSERT INTO room_players (room_id, user_id) SELECT id, $1 FROM rooms WHERE code = 'LGCY'`, pt.ids["duda"])
	w, _, raw = widget("duda")
	if w.Match == nil || w.Match.Room != code || w.Match.Status != "playing" || w.Match.Game != "Crazy Capybaras" ||
		w.Match.GameID != "capybaras" || !w.Match.YourTurn || w.Match.Line != "Rodada 3 de 10 · Vez de duda" {
		t.Fatalf("playing %s", raw)
	}
	if w, _, _ := widget("edu"); w.Match == nil || w.Match.YourTurn {
		t.Fatalf("edu waits: %+v", w.Match)
	}
	// Rooms nobody touched for half a day are stale.
	pt.exec(`UPDATE rooms SET updated_at = now() - interval '13 hours' WHERE id = $1`, room)
	if w, _, _ := widget("edu"); w.Match != nil {
		t.Fatalf("stale room: %+v", w.Match)
	}

	// Inbox: a room invite and a Secret Santa invite; declined and answered ones don't count.
	pt.befriend("bia", "fabi")
	pt.befriend("caio", "fabi")
	r1 := pt.room("bia")
	pt.do("POST", "/api/rooms/"+r1.Code+"/invites", "bia", `{"user_id":"`+pt.ids["fabi"]+`"}`, 200)
	r2 := pt.room("caio")
	pt.do("POST", "/api/rooms/"+r2.Code+"/invites", "caio", `{"user_id":"`+pt.ids["fabi"]+`"}`, 200)
	s := pt.create("caio", "Amigo do bairro", 5)
	pt.do("POST", "/api/secret-santas/"+s.ID+"/invites", "caio", `{"user_id":"`+pt.ids["fabi"]+`"}`, 200)
	var declined string
	if err := pt.app.db.QueryRow(context.Background(), `SELECT id FROM room_invites WHERE room_id = $1`, pt.roomID(r2.Code)).Scan(&declined); err != nil {
		t.Fatal(err)
	}
	pt.do("POST", "/api/invites/"+declined+"/decline", "fabi", "", 200)
	if w, _, raw := widget("fabi"); w.Inbox != 2 {
		t.Fatalf("inbox %s", raw)
	}
}

func TestGlance(t *testing.T) {
	pt := newPushTest(t)
	code, room := pt.playing("capybaras", "ana", "bia")
	path := "/api/rooms/" + code + "/glance"

	pt.fails("GET", path, "caio", "", 403, "Entre na sala primeiro.")
	// A game without a Glancer: a plain card.
	if out := strings.TrimSpace(pt.do("GET", path, "ana", "", 200)); out != `{"game":"Crazy Capybaras","title":"Partida em andamento","status":"","yourTurn":false,"rows":[],"progress":null,"endsAt":null,"over":false}` {
		t.Fatalf("without a glancer: %s", out)
	}

	// With one: each person sees the shared rows, then their own, 4 at most.
	pt.useGlancers()
	shared := []games.Row{{Label: "Líder", Value: "Onça · R$ 2 mi"}, {Label: "Rio", Value: "Cheia"}, {Label: "Inflação", Value: "3%"}}
	pt.glance(room, &games.Glance{
		Title: "Rodada 7 de 20", Status: "Vez de bia",
		Waiting:  map[string]string{pt.ids["bia"]: "Sua vez!"},
		Shared:   shared,
		Rows:     map[string][]games.Row{pt.ids["bia"]: {{Label: "Seu saldo", Value: "R$ 1,2 mi"}, {Label: "Sua posição", Value: "2º de 2"}}, pt.ids["ana"]: {{Label: "Seu saldo", Value: "R$ 2 mi"}}},
		Progress: 0.35,
		EndsAt:   time.Unix(1797048000, 0),
	})
	bia := decodeAs[MatchState](t, pt.do("GET", path, "bia", "", 200))
	if !bia.YourTurn || bia.Title != "Rodada 7 de 20" || bia.Status != "Vez de bia" || len(bia.Rows) != 4 || bia.Rows[0] != shared[0] ||
		bia.Rows[3].Value != "R$ 1,2 mi" || bia.Progress == nil || *bia.Progress != 0.35 || bia.EndsAt == nil || *bia.EndsAt != 1797048000 || bia.Over {
		t.Fatalf("bia %+v", bia)
	}
	ana := decodeAs[MatchState](t, pt.do("GET", path, "ana", "", 200))
	if ana.YourTurn || len(ana.Rows) != 4 || ana.Rows[3].Value != "R$ 2 mi" {
		t.Fatalf("ana %+v", ana)
	}

	// A finished match: over, nobody's turn, no timer.
	pt.exec(`UPDATE rooms SET status = 'finished' WHERE id = $1`, room)
	if end := decodeAs[MatchState](t, pt.do("GET", path, "bia", "", 200)); !end.Over || end.YourTurn || end.EndsAt != nil {
		t.Fatalf("finished %+v", end)
	}
	// A lobby has no match.
	lobby := decodeAs[RoomView](t, pt.do("POST", "/api/rooms", "ana", `{"game":"backdoor","switch":true}`, 201))
	if code, out := pt.call("GET", "/api/rooms/"+lobby.Code+"/glance", "ana", ""); code != 204 || out != "" {
		t.Fatalf("lobby: %d %q", code, out)
	}
}

func TestMatchState(t *testing.T) {
	me, other := "11111111-1111-4111-8111-111111111111", "22222222-2222-4222-8222-222222222222"
	if s := matchState("Escala", nil, false, me); !reflect.DeepEqual(s, MatchState{Game: "Escala", Title: "Partida em andamento", Rows: []games.Row{}}) {
		t.Fatalf("no glance %+v", s)
	}
	if s := matchState("Escala", nil, true, me); s.Title != "Fim de jogo" || !s.Over {
		t.Fatalf("no glance, over %+v", s)
	}
	long := strings.Repeat("palavra ", 30)
	g := &games.Glance{
		Title: long, Waiting: map[string]string{other: "Sua vez!"},
		Shared:   []games.Row{{Label: "a", Value: "1"}, {Label: long, Value: long}},
		Rows:     map[string][]games.Row{me: {{Label: "b", Value: "2"}, {Label: "c", Value: "3"}, {Label: "d", Value: "4"}}, other: {{Label: "x", Value: "9"}}},
		Progress: 1.7,
	}
	s := matchState("Escala", g, false, me)
	if s.YourTurn || len(s.Rows) != 4 || s.Rows[0].Label != "a" || s.Rows[3].Label != "c" || s.Progress == nil || *s.Progress != 1 || s.EndsAt != nil {
		t.Fatalf("rows, progress %+v", s)
	}
	if n := len([]rune(s.Title)); n > maxStateText || !strings.HasSuffix(s.Title, "…") {
		t.Fatalf("title not clipped: %d %q", n, s.Title)
	}
	if n := len([]rune(s.Rows[1].Value)); n > maxRowText {
		t.Fatalf("row not clipped: %d", n)
	}
	if s := matchState("Escala", g, false, other); !s.YourTurn || len(s.Rows) != 3 {
		t.Fatalf("other %+v", s)
	}
	g.Progress = math.NaN()
	if s := matchState("Escala", g, false, me); s.Progress != nil {
		t.Fatal("NaN progress should be null")
	}
	g.Progress = 0
	if s := matchState("Escala", g, false, me); s.Progress != nil {
		t.Fatal("no progress should be null")
	}
	// The whole state stays far below a Live Activity's 4 KB, whatever the game sends.
	b, _ := json.Marshal(matchState("Escala", g, false, me))
	if len(b) > 1500 {
		t.Fatalf("%d bytes", len(b))
	}
}

func TestWellKnown(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<title>Games Night</title>"), 0o644); err != nil {
		t.Fatal(err)
	}
	get := func(a *App, path string) (int, string, string) {
		rec := httptest.NewRecorder()
		a.routes().ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
		body, _ := io.ReadAll(rec.Body)
		return rec.Code, rec.Header().Get("Content-Type"), string(body)
	}
	a := &App{cfg: Config{StaticDir: dir}, hub: NewHub(), log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	for _, p := range []string{"/.well-known/apple-app-site-association", "/.well-known/assetlinks.json"} {
		if code, _, body := get(a, p); code != 404 || strings.Contains(body, "Games Night") {
			t.Fatalf("%s unset: %d %s", p, code, body)
		}
	}
	if code, _, body := get(a, "/sala/WJT2"); code != 200 || !strings.Contains(body, "Games Night") {
		t.Fatalf("the web app still answers its pages: %d %s", code, body)
	}

	a.cfg.AppleTeamID = "ABCDE12345"
	a.cfg.AndroidCertSHA256 = certList(" aa:bb:cc ,DD:EE:FF,, ")
	code, ctype, body := get(a, "/.well-known/apple-app-site-association")
	want := `{"applinks":{"details":[{"appIDs":["ABCDE12345.com.nelsul.gamesnight"],"components":[{"/":"/convite/*"},{"/":"/sala/*"},{"/":"/amigo-oculto/*"},{"/":"/retrospectivas/*"}]}]}}`
	if code != 200 || ctype != "application/json" || strings.TrimSpace(body) != want {
		t.Fatalf("aasa: %d %s %s", code, ctype, body)
	}
	code, ctype, body = get(a, "/.well-known/assetlinks.json")
	want = `[{"relation":["delegate_permission/common.handle_all_urls"],"target":{"namespace":"android_app","package_name":"com.nelsul.gamesnight","sha256_cert_fingerprints":["AA:BB:CC","DD:EE:FF"]}}]`
	if code != http.StatusOK || ctype != "application/json" || strings.TrimSpace(body) != want {
		t.Fatalf("assetlinks: %d %s %s", code, ctype, body)
	}
}

func TestHubAway(t *testing.T) {
	clock := &fakeClock{t: time.Unix(1797000000, 0)}
	h := NewHub()
	h.now, h.started = clock.now, clock.now()
	clock.add(5 * time.Second)
	if d := h.Away("room", "ana"); d != 5*time.Second {
		t.Fatalf("never seen: %v, want since the start", d)
	}
	tab1 := &client{userID: "ana"}
	tab2 := &client{userID: "ana"}
	h.add("room", tab1)
	h.add("room", tab2)
	if d := h.Away("room", "ana"); d != 0 {
		t.Fatalf("online: %v", d)
	}
	clock.add(time.Minute)
	h.remove("room", tab1)
	if d := h.Away("room", "ana"); d != 0 {
		t.Fatal("still online in another tab")
	}
	h.remove("room", tab2)
	clock.add(7 * time.Second)
	if d := h.Away("room", "ana"); d != 7*time.Second {
		t.Fatalf("left 7 s ago: %v", d)
	}
	if d := h.Away("other", "ana"); d != 72*time.Second {
		t.Fatalf("another room: %v", d)
	}
}
