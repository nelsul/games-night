package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"sort"
	"strings"
	"sync"
	"testing"
)

// fakeAlbums stands in for the Albums app. Like the real one, it knows people by the
// session token they call with ("tok-<handle>", resolved through the fake account service).
type fakeAlbums struct {
	mu       sync.Mutex
	accounts *fakeAccounts
	albums   map[string]*fakeAlbum
	media    map[string]*fakeMedia
	created  int
	meCalls  int
	joins    []string // account ids, one per Join call
	invites  []string // account ids, one per Invite call
	down     bool     // every call fails as if Albums were unreachable
	// inviteErr, when set, is what Invite returns.
	inviteErr error
	// beforeInvite, when set, runs at the start of every Invite (to change the group meanwhile).
	beforeInvite func()
}

type fakeAlbum struct {
	id, title, day, owner string // owner: an account id
	members, invited      map[string]bool
}

type fakeMedia struct {
	md       albumsMedia
	uploader string // account id
}

func newFakeAlbums(accounts *fakeAccounts) *fakeAlbums {
	return &fakeAlbums{accounts: accounts, albums: map[string]*fakeAlbum{}, media: map[string]*fakeMedia{}}
}

var errFakeDown = fmt.Errorf("%w: fake", errAlbumsDown)

// who is the account behind a token, or "".
func (f *fakeAlbums) who(token string) string {
	for h, p := range f.accounts.people {
		if token == "tok-"+h {
			return p.ID
		}
	}
	return ""
}

// albumsUserID is someone's id at Albums: not the same as their account id, like the real one.
func albumsUserID(accountID string) string { return "a1b0" + accountID[4:] }

// person is how the owner of an album sees one of its accounts.
func (f *fakeAlbums) person(acc, role string) albumsPerson {
	p := albumsPerson{ID: albumsUserID(acc), Role: role, Invited: role == ""}
	for h, a := range f.accounts.people {
		if a.ID == acc {
			p.Handle = h
		}
	}
	return p
}

// owned is an album the caller owns, or Albums' refusal.
func (f *fakeAlbums) owned(token, albumID string) (*fakeAlbum, error) {
	al, acc, err := f.member(token, albumID)
	if err != nil {
		return nil, err
	}
	if al.owner != acc {
		return nil, &albumsError{Status: 403, Message: "Só quem criou o álbum pode fazer isso."}
	}
	return al, nil
}

func (f *fakeAlbums) member(token, albumID string) (*fakeAlbum, string, error) {
	acc := f.who(token)
	al := f.albums[albumID]
	if acc == "" || al == nil || !al.members[acc] {
		return nil, "", &albumsError{Status: 404, Message: "Álbum não encontrado."}
	}
	return al, acc, nil
}

func (f *fakeAlbums) CreateAlbum(_ context.Context, token, title, day string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return "", errFakeDown
	}
	f.created++
	id := fmt.Sprintf("a0000000-0000-4000-8000-%012d", f.created)
	acc := f.who(token)
	f.albums[id] = &fakeAlbum{id: id, title: title, day: day, owner: acc, members: map[string]bool{acc: true}, invited: map[string]bool{}}
	return id, nil
}

func (f *fakeAlbums) UpdateAlbum(_ context.Context, token, albumID, title, day string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return errFakeDown
	}
	al, err := f.owned(token, albumID)
	if err != nil {
		return err
	}
	al.title, al.day = title, day
	return nil
}

func (f *fakeAlbums) People(_ context.Context, token, albumID string) ([]albumsPerson, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return nil, errFakeDown
	}
	al, err := f.owned(token, albumID)
	if err != nil {
		return nil, err
	}
	out := []albumsPerson{}
	for acc := range al.members {
		role := "member"
		if acc == al.owner {
			role = "owner"
		}
		out = append(out, f.person(acc, role))
	}
	for acc := range al.invited {
		out = append(out, f.person(acc, ""))
	}
	return out, nil
}

// account is whose id at Albums this is.
func (f *fakeAlbums) account(albumsID string) string {
	for _, p := range f.accounts.people {
		if albumsUserID(p.ID) == albumsID {
			return p.ID
		}
	}
	return ""
}

func (f *fakeAlbums) Remove(_ context.Context, token, albumID string, p albumsPerson) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return errFakeDown
	}
	al, err := f.owned(token, albumID)
	if err != nil {
		return err
	}
	acc := f.account(p.ID)
	if p.Invited {
		delete(al.invited, acc)
	} else if acc != al.owner {
		delete(al.members, acc)
	}
	return nil
}

func (f *fakeAlbums) Invite(_ context.Context, token, albumID, accountID string) (bool, error) {
	if f.beforeInvite != nil {
		f.beforeInvite()
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return false, errFakeDown
	}
	if f.inviteErr != nil {
		return false, f.inviteErr
	}
	al, err := f.owned(token, albumID)
	if err != nil {
		return false, err
	}
	f.invites = append(f.invites, accountID)
	if al.members[accountID] {
		return true, nil
	}
	al.invited[accountID] = true
	return false, nil
}

func (f *fakeAlbums) Leave(_ context.Context, token, albumID, albumsID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return errFakeDown
	}
	acc := f.who(token)
	if albumsUserID(acc) != albumsID {
		return &albumsError{Status: 403, Message: "Só quem criou o álbum pode tirar pessoas."}
	}
	if al := f.albums[albumID]; al != nil && acc != al.owner {
		delete(al.invited, acc)
		delete(al.members, acc)
	}
	return nil
}

func (f *fakeAlbums) Join(_ context.Context, token, albumID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return errFakeDown
	}
	acc := f.who(token)
	f.joins = append(f.joins, acc)
	al := f.albums[albumID]
	switch {
	case al == nil:
		return errNotInAlbum
	case al.invited[acc]:
		delete(al.invited, acc)
		al.members[acc] = true
	case !al.members[acc]:
		return errNotInAlbum
	}
	return nil
}

func (f *fakeAlbums) Me(_ context.Context, token string) (string, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return "", errFakeDown
	}
	f.meCalls++
	return albumsUserID(f.who(token)), nil
}

func (f *fakeAlbums) ListMedia(_ context.Context, token, albumID, _ string, _ int) (albumsPage, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return albumsPage{}, errFakeDown
	}
	if _, _, err := f.member(token, albumID); err != nil {
		return albumsPage{}, err
	}
	page := albumsPage{Items: []albumsMedia{}}
	for _, m := range f.media {
		if m.md.AlbumID == albumID && (m.md.Status == "ready" || m.md.PreviewURL != "") {
			page.Items = append(page.Items, m.md)
		}
	}
	sort.Slice(page.Items, func(i, j int) bool { return page.Items[i].ID > page.Items[j].ID })
	return page, nil
}

func (f *fakeAlbums) StartUpload(_ context.Context, token, albumID, filename, contentType string, size int64) (albumsUpload, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.down {
		return albumsUpload{}, errFakeDown
	}
	_, acc, err := f.member(token, albumID)
	if err != nil {
		return albumsUpload{}, err
	}
	if !strings.HasPrefix(contentType, "image/") && !strings.HasPrefix(contentType, "video/") {
		return albumsUpload{}, &albumsError{Status: 400, Message: "Formato não suportado."}
	}
	md := albumsMedia{ID: fmt.Sprintf("b0000000-0000-4000-8000-%012d", len(f.media)+1), AlbumID: albumID, Kind: "photo", Status: "uploading", Processing: "pending", CreatedAt: "2026-12-24T20:00:00Z"}
	if strings.HasPrefix(contentType, "video/") {
		md.Kind = "video"
	}
	md.Uploader.ID = albumsUserID(acc)
	for h, p := range f.accounts.people {
		if p.ID == acc {
			md.Uploader.Name, md.Uploader.Handle = p.Name, h
		}
	}
	f.media[md.ID] = &fakeMedia{md: md, uploader: acc}
	return albumsUpload{Media: md, PartSize: 16 << 20, PartCount: int((size + 16<<20 - 1) / (16 << 20))}, nil
}

// upload finds media the caller may see, and checks they sent it when mine is set.
func (f *fakeAlbums) upload(token, mediaID string, mine bool) (*fakeMedia, error) {
	m := f.media[mediaID]
	if m == nil {
		return nil, &albumsError{Status: 404, Message: "Foto ou vídeo não encontrado."}
	}
	if _, _, err := f.member(token, m.md.AlbumID); err != nil {
		return nil, &albumsError{Status: 404, Message: "Foto ou vídeo não encontrado."}
	}
	if mine && m.uploader != f.who(token) {
		return nil, &albumsError{Status: 403, Message: "Só quem está enviando pode fazer isso."}
	}
	return m, nil
}

func (f *fakeAlbums) PartURLs(_ context.Context, token, mediaID string, parts []int) ([]albumsPart, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if _, err := f.upload(token, mediaID, true); err != nil {
		return nil, err
	}
	out := []albumsPart{}
	for _, n := range parts {
		out = append(out, albumsPart{Number: n, URL: fmt.Sprintf("https://bucket.example.test/%s/%d", mediaID, n)})
	}
	return out, nil
}

func (f *fakeAlbums) Preview(_ context.Context, token, mediaID, contentType string, body []byte) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, err := f.upload(token, mediaID, true)
	if err != nil {
		return err
	}
	if contentType != "image/jpeg" && contentType != "image/webp" || len(body) == 0 {
		return &albumsError{Status: 400, Message: "A prévia deve ser JPEG ou WEBP."}
	}
	m.md.PreviewURL = "https://bucket.example.test/preview/" + mediaID
	return nil
}

func (f *fakeAlbums) Complete(_ context.Context, token, mediaID string, etags []string) (albumsMedia, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, err := f.upload(token, mediaID, true)
	if err != nil {
		return albumsMedia{}, err
	}
	if len(etags) == 0 {
		return albumsMedia{}, &albumsError{Status: 400, Message: "Faltam partes do arquivo."}
	}
	m.md.Status, m.md.URL = "ready", "https://bucket.example.test/original/"+mediaID
	return m.md, nil
}

func (f *fakeAlbums) DeleteMedia(_ context.Context, token, mediaID string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	m, err := f.upload(token, mediaID, false)
	if err != nil {
		return err
	}
	if acc := f.who(token); m.uploader != acc && f.albums[m.md.AlbumID].owner != acc {
		return &albumsError{Status: 403, Message: "Só quem enviou ou quem criou o álbum pode apagar."}
	}
	delete(f.media, mediaID)
	return nil
}

// santaTest is a real API on a throwaway database, with fake Accounts and Albums.
type santaTest struct {
	t        *testing.T
	app      *App
	accounts *fakeAccounts
	albums   *fakeAlbums
	logs     *bytes.Buffer
	h        http.Handler
	ids      map[string]string // handle → local user id
}

var santaPeopleHandles = []string{"ana", "bia", "caio", "duda", "edu", "fabi"}

func newSantaTest(t *testing.T, withAlbums bool) *santaTest {
	t.Helper()
	db := testDB(t)
	migrateAll(t, db)
	st := &santaTest{t: t, accounts: newFakeAccounts(santaPeopleHandles...), logs: &bytes.Buffer{}, ids: map[string]string{}}
	st.app = &App{db: db, accounts: st.accounts, hub: NewHub(), bots: newBotRunner(), work: newWorkRunner(), contributors: &contributorsCache{},
		log: slog.New(slog.NewTextHandler(st.logs, &slog.HandlerOptions{Level: slog.LevelDebug}))}
	if withAlbums {
		st.albums = newFakeAlbums(st.accounts)
		st.app.albums = st.albums
	}
	st.h = st.app.routes()
	for _, h := range santaPeopleHandles {
		st.do("GET", "/api/me", h, "", 200)
		var id string
		if err := db.QueryRow(context.Background(), `SELECT id FROM users WHERE handle = $1`, h).Scan(&id); err != nil {
			t.Fatal(err)
		}
		st.ids[h] = id
	}
	return st
}

func (st *santaTest) raw(method, path, handle, contentType string, body []byte) (int, string) {
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if handle != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: "tok-" + handle})
	}
	rec := httptest.NewRecorder()
	st.h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.String()
}

func (st *santaTest) call(method, path, handle, body string) (int, string) {
	return st.raw(method, path, handle, "application/json", []byte(body))
}

// do calls the API and fails the test unless the answer has the status wanted.
func (st *santaTest) do(method, path, handle, body string, want int) string {
	st.t.Helper()
	code, out := st.call(method, path, handle, body)
	if code != want {
		st.t.Fatalf("%s %s as %s: %d %s, want %d", method, path, handle, code, out, want)
	}
	return out
}

// fails checks a call is refused with a status and message.
func (st *santaTest) fails(method, path, handle, body string, want int, msg string) {
	st.t.Helper()
	code, out := st.call(method, path, handle, body)
	var e struct{ Error string }
	_ = json.Unmarshal([]byte(out), &e)
	if code != want || (msg != "" && e.Error != msg) {
		st.t.Fatalf("%s %s as %s: %d %s, want %d %q", method, path, handle, code, out, want, msg)
	}
}

func decodeAs[T any](t *testing.T, body string) T {
	t.Helper()
	var v T
	if err := json.Unmarshal([]byte(body), &v); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return v
}

// day is today in São Paulo plus some days, as YYYY-MM-DD.
func (st *santaTest) day(offset int) string {
	st.t.Helper()
	var d string
	if err := st.app.db.QueryRow(context.Background(), `SELECT to_char(`+santaToday+` + $1::int, 'YYYY-MM-DD')`, offset).Scan(&d); err != nil {
		st.t.Fatal(err)
	}
	return d
}

func (st *santaTest) exec(sql string, args ...any) {
	st.t.Helper()
	if _, err := st.app.db.Exec(context.Background(), sql, args...); err != nil {
		st.t.Fatal(err)
	}
}

func (st *santaTest) befriend(x, y string) {
	if ok, _ := st.accounts.AreFriends(context.Background(), st.accounts.people[x].ID, st.accounts.people[y].ID); !ok {
		st.accounts.befriend(x, y)
	}
}

// create makes a group organized by handle, with the exchange some days from today.
func (st *santaTest) create(handle, name string, days int) SecretSanta {
	st.t.Helper()
	body := fmt.Sprintf(`{"name":%q,"exchange_on":%q}`, name, st.day(days))
	return decodeAs[SecretSanta](st.t, st.do("POST", "/api/secret-santas", handle, body, 201))
}

func (st *santaTest) get(id, handle string) SecretSanta {
	st.t.Helper()
	return decodeAs[SecretSanta](st.t, st.do("GET", "/api/secret-santas/"+id, handle, "", 200))
}

// add brings people into a group: inviter (a member) befriends, invites, and they join.
func (st *santaTest) add(id, inviter string, handles ...string) {
	st.t.Helper()
	for _, h := range handles {
		st.befriend(inviter, h)
		st.do("POST", "/api/secret-santas/"+id+"/invites", inviter, `{"user_id":"`+st.ids[h]+`"}`, 200)
		st.do("POST", "/api/secret-santas/"+id+"/join", h, "", 200)
	}
}

// handleOf is the handle of a local user id.
func (st *santaTest) handleOf(id string) string {
	for h, uid := range st.ids {
		if uid == id {
			return h
		}
	}
	return "?" + id
}

func TestSantaCreateAndValidate(t *testing.T) {
	st := newSantaTest(t, true)
	body := fmt.Sprintf(`{"name":"  Família  ","exchange_on":%q,"budget":100,"note":"  Na casa da vó, 20h \r\n "}`, st.day(30))
	out := st.do("POST", "/api/secret-santas", "ana", body, 201)
	g := decodeAs[SecretSanta](t, out)
	if g.Name != "Família" || g.ExchangeOn != st.day(30) || g.Budget == nil || *g.Budget != 100 || g.Note != "Na casa da vó, 20h" {
		t.Fatalf("created %+v", g)
	}
	if !g.IsOrganizer || g.Organizer.ID != st.ids["ana"] || g.State != "member" || g.InviteID != "" || len(g.Members) != 1 || !g.Members[0].IsOrganizer {
		t.Fatalf("organizer and members: %+v", g)
	}
	if g.Drawn || g.DrawnAt != nil || g.Giftee != nil || g.Today != st.day(0) || g.DaysLeft != 30 || g.ExchangeOpen || g.Photos != "soon" || g.MaxMembers != 50 {
		t.Fatalf("state: %+v", g)
	}
	if !strings.Contains(out, `"giftee":null`) || !strings.Contains(out, `"drawn_at":null`) {
		t.Errorf("nulls missing in %s", out)
	}

	bad := map[string]string{
		`{"name":"   ","exchange_on":"` + st.day(1) + `"}`:                                         "Dê um nome ao amigo oculto.",
		`{"name":"` + strings.Repeat("é", 61) + `","exchange_on":"` + st.day(1) + `"}`:             "O nome pode ter até 60 letras.",
		`{"name":"A","exchange_on":"` + st.day(-1) + `"}`:                                          "Escolha uma data de hoje até daqui a um ano.",
		`{"name":"A","exchange_on":"` + st.day(367) + `"}`:                                         "Escolha uma data de hoje até daqui a um ano.",
		`{"name":"A","exchange_on":"24/12/2026"}`:                                                  "Escolha uma data de hoje até daqui a um ano.",
		`{"name":"A","exchange_on":""}`:                                                            "Escolha uma data de hoje até daqui a um ano.",
		`{"name":"A","exchange_on":"` + st.day(1) + `","budget":0}`:                                "Valor sugerido inválido.",
		`{"name":"A","exchange_on":"` + st.day(1) + `","budget":100001}`:                           "Valor sugerido inválido.",
		`{"name":"A","exchange_on":"` + st.day(1) + `","budget":10.5}`:                             "Valor sugerido inválido.",
		`{"name":"A","exchange_on":"` + st.day(1) + `","budget":"100"}`:                            "Valor sugerido inválido.",
		`{"name":"A","exchange_on":"` + st.day(1) + `","note":"` + strings.Repeat("é", 501) + `"}`: "O recado pode ter até 500 letras.",
		`{"name":"A","exchange_on":"` + st.day(1) + `","organizer_id":"x"}`:                        "Requisição inválida.",
	}
	for body, msg := range bad {
		st.fails("POST", "/api/secret-santas", "ana", body, 400, msg)
	}
	for _, body := range []string{
		`{"name":"Hoje","exchange_on":"` + st.day(0) + `","budget":1}`,
		`{"name":"` + strings.Repeat("é", 60) + `","exchange_on":"` + st.day(366) + `","budget":100000,"note":"` + strings.Repeat("é", 500) + `"}`,
		`{"name":"Sem valor","exchange_on":"` + st.day(10) + `","budget":null}`,
	} {
		st.do("POST", "/api/secret-santas", "bia", body, 201)
	}
	if code, _ := st.call("POST", "/api/secret-santas", "", `{"name":"A","exchange_on":"`+st.day(1)+`"}`); code != 401 {
		t.Errorf("signed out: %d", code)
	}
}

func TestSantaListOrder(t *testing.T) {
	st := newSantaTest(t, true)
	soon := st.create("ana", "Logo", 5)
	later := st.create("ana", "Depois", 40)
	recent := st.create("ana", "Passou ontem", 3)
	old := st.create("ana", "Faz tempo", 4)
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` - 1 WHERE id = $1`, recent.ID)
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` - 10 WHERE id = $1`, old.ID)
	other := st.create("bia", "Da Bia", 1) // ana isn't in it
	list := decodeAs[[]SecretSantaSummary](t, st.do("GET", "/api/secret-santas", "ana", "", 200))
	var got []string
	for _, s := range list {
		got = append(got, s.ID)
		if s.ID == other.ID {
			t.Errorf("lists a group ana isn't in")
		}
	}
	if want := []string{soon.ID, later.ID, recent.ID, old.ID}; !slices.Equal(got, want) {
		t.Fatalf("order %v, want %v", got, want)
	}
	if s := list[2]; s.DaysLeft != -1 || !s.ExchangeOpen || s.Members != 1 || !s.IsOrganizer || s.Organizer.Handle != "ana" || s.Drawn {
		t.Errorf("past group: %+v", s)
	}
	if s := list[0]; s.DaysLeft != 5 || s.ExchangeOpen {
		t.Errorf("upcoming group: %+v", s)
	}
	if l := st.do("GET", "/api/secret-santas", "caio", "", 200); strings.TrimSpace(l) != "[]" {
		t.Errorf("caio's list: %s", l)
	}
}

func TestSantaUpdateAndDelete(t *testing.T) {
	st := newSantaTest(t, true)
	g := st.create("ana", "Família", 20)
	st.do("PATCH", "/api/secret-santas/"+g.ID, "ana", `{"budget":50,"note":"Na praia"}`, 200)
	st.add(g.ID, "ana", "bia")
	path := "/api/secret-santas/" + g.ID
	st.fails("PATCH", path, "bia", `{"name":"Meu"}`, 403, "Só quem organiza pode fazer isso.")
	st.fails("PATCH", path, "caio", `{"name":"Meu"}`, 404, "Não encontramos esse amigo oculto.")
	st.fails("PATCH", path, "ana", `{"exchange_on":"`+st.day(-1)+`"}`, 400, "Escolha uma data de hoje até daqui a um ano.")
	st.fails("PATCH", path, "ana", `{"name":null}`, 400, "Dê um nome ao amigo oculto.")
	st.fails("PATCH", path, "ana", `{"budget":-3}`, 400, "Valor sugerido inválido.")
	st.fails("PATCH", path, "ana", `{"drawn_at":"2026-01-01"}`, 400, "Requisição inválida.")

	u := decodeAs[SecretSanta](t, st.do("PATCH", path, "ana", `{"name":" Firma ","budget":null}`, 200))
	if u.Name != "Firma" || u.Budget != nil || u.Note != "Na praia" || u.ExchangeOn != st.day(20) {
		t.Fatalf("after patch: %+v", u)
	}
	u = decodeAs[SecretSanta](t, st.do("PATCH", path, "ana", `{"exchange_on":"`+st.day(3)+`","note":null}`, 200))
	if u.ExchangeOn != st.day(3) || u.DaysLeft != 3 || u.Note != "" || u.Name != "Firma" {
		t.Fatalf("after second patch: %+v", u)
	}

	st.fails("DELETE", path, "bia", "", 403, "Só quem organiza pode fazer isso.")
	st.befriend("ana", "caio")
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["caio"]+`"}`, 200)
	st.do("DELETE", path, "ana", "", 204)
	st.fails("GET", path, "ana", "", 404, "Não encontramos esse amigo oculto.")
	st.fails("GET", path, "bia", "", 404, "Não encontramos esse amigo oculto.")
	if in := decodeAs[struct {
		SecretSantaInvites []SecretSantaInvite `json:"secret_santa_invites"`
	}](t, st.do("GET", "/api/inbox", "caio", "", 200)); len(in.SecretSantaInvites) != 0 {
		t.Errorf("caio still invited to a deleted group: %+v", in)
	}
}

type inboxOut struct {
	Invites            []InviteOut         `json:"invites"`
	SecretSantaInvites []SecretSantaInvite `json:"secret_santa_invites"`
}

func TestSantaInvitesJoinDecline(t *testing.T) {
	st := newSantaTest(t, true)
	st.befriend("ana", "bia")
	st.befriend("ana", "caio")
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	st.do("PUT", path+"/wishlist", "ana", `{"wishlist":" Livros \r\n e meias "}`, 200)

	if in := decodeAs[inboxOut](t, st.do("GET", "/api/inbox", "bia", "", 200)); in.SecretSantaInvites == nil || len(in.SecretSantaInvites) != 0 || in.Invites == nil {
		t.Fatalf("empty inbox: %+v", in)
	}
	st.fails("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["duda"]+`"}`, 403, "Só dá para convidar amigos.")
	st.fails("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["ana"]+`"}`, 400, "Escolha um amigo para convidar.")
	st.fails("POST", path+"/invites", "ana", `{"user_id":"nope"}`, 400, "Escolha um amigo para convidar.")
	for range 2 {
		if out := st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["bia"]+`"}`, 200); !strings.Contains(out, `"state":"invited"`) {
			t.Fatalf("invite bia: %s", out)
		}
	}
	in := decodeAs[inboxOut](t, st.do("GET", "/api/inbox", "bia", "", 200))
	if len(in.SecretSantaInvites) != 1 {
		t.Fatalf("bia's inbox: %+v", in)
	}
	inv := in.SecretSantaInvites[0]
	if inv.SecretSantaID != g.ID || inv.Name != "Família" || inv.ExchangeOn != st.day(20) || inv.From.Handle != "ana" || inv.Members != 1 || inv.ID == "" {
		t.Fatalf("invite: %+v", inv)
	}

	// Bia sees a preview: who's in, no wish lists, no giftee.
	p := st.get(g.ID, "bia")
	if p.State != "invited" || p.InviteID != inv.ID || len(p.Members) != 1 || p.Members[0].Wishlist != "" || p.MyWishlist != "" || p.Giftee != nil || p.IsOrganizer {
		t.Fatalf("preview: %+v", p)
	}
	// Caio, not invited, sees nothing of it.
	for _, req := range [][2]string{{"GET", ""}, {"GET", "/friends"}, {"PUT", "/wishlist"}, {"POST", "/leave"}, {"POST", "/join"}, {"POST", "/invites"}, {"POST", "/draw"}, {"GET", "/media"}} {
		body := ""
		switch req[1] {
		case "/wishlist":
			body = `{"wishlist":"x"}`
		case "/invites":
			body = `{"user_id":"` + st.ids["ana"] + `"}`
		}
		st.fails(req[0], path+req[1], "caio", body, 404, "Não encontramos esse amigo oculto.")
	}
	// Someone invited can't act as a member yet.
	st.fails("PUT", path+"/wishlist", "bia", `{"wishlist":"x"}`, 404, "Não encontramos esse amigo oculto.")
	st.fails("GET", path+"/friends", "bia", "", 404, "")

	j := decodeAs[SecretSanta](t, st.do("POST", path+"/join", "bia", "", 200))
	if j.State != "member" || len(j.Members) != 2 || j.InviteID != "" {
		t.Fatalf("after joining: %+v", j)
	}
	for _, m := range j.Members {
		if m.ID == st.ids["ana"] && m.Wishlist != "Livros \n e meias" {
			t.Errorf("ana's wish list as bia sees it: %q", m.Wishlist)
		}
	}
	st.do("POST", path+"/join", "bia", "", 200) // twice is fine
	if in := decodeAs[inboxOut](t, st.do("GET", "/api/inbox", "bia", "", 200)); len(in.SecretSantaInvites) != 0 {
		t.Errorf("invite still in the inbox after joining: %+v", in)
	}
	if out := st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["bia"]+`"}`, 200); !strings.Contains(out, `"state":"member"`) {
		t.Errorf("inviting a member: %s", out)
	}

	// Any member invites their own friends.
	st.befriend("bia", "edu")
	st.do("POST", path+"/invites", "bia", `{"user_id":"`+st.ids["edu"]+`"}`, 200)
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["caio"]+`"}`, 200)
	friends := decodeAs[[]struct {
		PublicUser
		State string `json:"state"`
	}](t, st.do("GET", path+"/friends", "ana", "", 200))
	var states []string
	for _, f := range friends {
		states = append(states, f.Handle+":"+f.State)
	}
	if want := []string{"bia:member", "caio:invited"}; !slices.Equal(states, want) {
		t.Errorf("ana's friends: %v, want %v", states, want)
	}

	// Edu declines; Caio can't decline Edu's invite for him.
	edu := decodeAs[inboxOut](t, st.do("GET", "/api/inbox", "edu", "", 200)).SecretSantaInvites
	if len(edu) != 1 || edu[0].From.Handle != "bia" {
		t.Fatalf("edu's inbox: %+v", edu)
	}
	st.do("POST", "/api/secret-santa-invites/"+edu[0].ID+"/decline", "caio", "", 200)
	if got := decodeAs[inboxOut](t, st.do("GET", "/api/inbox", "edu", "", 200)).SecretSantaInvites; len(got) != 1 {
		t.Fatalf("someone else declined edu's invite")
	}
	st.do("POST", "/api/secret-santa-invites/"+edu[0].ID+"/decline", "edu", "", 200)
	if got := decodeAs[inboxOut](t, st.do("GET", "/api/inbox", "edu", "", 200)).SecretSantaInvites; len(got) != 0 {
		t.Fatalf("declined invite still listed: %+v", got)
	}
	st.fails("GET", path, "edu", "", 404, "Não encontramos esse amigo oculto.")
	st.fails("POST", path+"/join", "edu", "", 404, "Não encontramos esse amigo oculto.")
}

func TestSantaMemberLimit(t *testing.T) {
	st := newSantaTest(t, true)
	g := st.create("ana", "Firma", 20)
	st.befriend("ana", "bia")
	st.befriend("ana", "caio")
	st.do("POST", "/api/secret-santas/"+g.ID+"/invites", "ana", `{"user_id":"`+st.ids["bia"]+`"}`, 200)
	// 49 more people join some other way: the group is full.
	st.exec(`WITH u AS (
			INSERT INTO users (email, name) SELECT 'filler' || n || '@example.test', 'Filler ' || n FROM generate_series(1, 49) n RETURNING id)
		INSERT INTO secret_santa_members (secret_santa_id, user_id) SELECT $1, id FROM u`, g.ID)
	if n := len(st.get(g.ID, "ana").Members); n != 50 {
		t.Fatalf("%d members", n)
	}
	st.fails("POST", "/api/secret-santas/"+g.ID+"/invites", "ana", `{"user_id":"`+st.ids["caio"]+`"}`, 409, "Esse amigo oculto já tem 50 pessoas.")
	st.fails("POST", "/api/secret-santas/"+g.ID+"/join", "bia", "", 409, "Esse amigo oculto já tem 50 pessoas.")
}

func TestSantaLeaveAndRemove(t *testing.T) {
	st := newSantaTest(t, true)
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	st.add(g.ID, "ana", "bia", "caio", "duda")

	st.fails("POST", path+"/leave", "ana", "", 403, "Quem organiza não pode sair. Apague o amigo oculto se ele não vai acontecer.")
	st.do("POST", path+"/leave", "bia", "", 200)
	st.fails("GET", path, "bia", "", 404, "Não encontramos esse amigo oculto.")
	st.fails("DELETE", path+"/members/"+st.ids["ana"], "duda", "", 403, "Só quem organiza pode fazer isso.")
	st.fails("DELETE", path+"/members/"+st.ids["ana"], "ana", "", 400, "")
	st.do("DELETE", path+"/members/"+st.ids["caio"], "ana", "", 204)
	st.fails("GET", path, "caio", "", 404, "")
	if n := len(st.get(g.ID, "ana").Members); n != 2 {
		t.Fatalf("%d members, want ana and duda", n)
	}

	st.add(g.ID, "ana", "bia", "caio")
	st.do("POST", path+"/draw", "ana", "", 200)
	st.fails("POST", path+"/leave", "duda", "", 409, "Depois do sorteio não dá para sair.")
	st.fails("DELETE", path+"/members/"+st.ids["duda"], "ana", "", 409, "Depois do sorteio não dá para tirar ninguém.")
	if n := len(st.get(g.ID, "duda").Members); n != 4 {
		t.Fatalf("%d members after the refused changes", n)
	}
}

// pairs reads every member's own view and returns who each one drew.
func (st *santaTest) pairs(id string, handles ...string) map[string]string {
	st.t.Helper()
	out := map[string]string{}
	for _, h := range handles {
		v := st.get(id, h)
		if v.Giftee == nil {
			st.t.Fatalf("%s has no giftee after the draw", h)
		}
		out[h] = st.handleOf(v.Giftee.ID)
	}
	return out
}

func TestSantaDrawAndUndo(t *testing.T) {
	st := newSantaTest(t, false)
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	st.add(g.ID, "ana", "bia")
	st.fails("POST", path+"/draw", "ana", "", 400, "Chame pelo menos 3 pessoas para sortear.")
	st.add(g.ID, "ana", "caio", "duda", "edu")
	st.fails("POST", path+"/draw", "bia", "", 403, "Só quem organiza pode fazer isso.")
	st.befriend("ana", "fabi")
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["fabi"]+`"}`, 200)

	d := decodeAs[SecretSanta](t, st.do("POST", path+"/draw", "ana", "", 200))
	if !d.Drawn || d.DrawnAt == nil || d.Giftee == nil || d.Giftee.ID == st.ids["ana"] {
		t.Fatalf("after the draw: %+v", d)
	}
	members := []string{"ana", "bia", "caio", "duda", "edu"}
	pairs := st.pairs(g.ID, members...)
	checkSingleCycle(t, members, pairs)

	st.fails("POST", path+"/draw", "ana", "", 409, "O sorteio já foi feito.")
	st.fails("POST", path+"/invites", "bia", `{"user_id":"`+st.ids["ana"]+`"}`, 409, "O sorteio já foi feito.")
	st.fails("POST", path+"/join", "fabi", "", 409, "O sorteio já foi feito. Peça para quem organizou desfazer o sorteio para você entrar.")
	if got := decodeAs[inboxOut](t, st.do("GET", "/api/inbox", "fabi", "", 200)).SecretSantaInvites; len(got) != 0 {
		t.Errorf("invite to a drawn group in the inbox: %+v", got)
	}
	// Fabi's invite still shows the preview, with nothing secret.
	if p := st.get(g.ID, "fabi"); p.State != "invited" || !p.Drawn || p.Giftee != nil || p.Photos != "off" {
		t.Errorf("invited preview after the draw: %+v", p)
	}

	st.fails("DELETE", path+"/draw", "bia", "", 403, "Só quem organiza pode fazer isso.")
	u := decodeAs[SecretSanta](t, st.do("DELETE", path+"/draw", "ana", "", 200))
	if u.Drawn || u.DrawnAt != nil || u.Giftee != nil {
		t.Fatalf("after undoing: %+v", u)
	}
	var left int
	if err := st.app.db.QueryRow(context.Background(), `SELECT count(*) FROM secret_santa_members WHERE giftee_id IS NOT NULL`).Scan(&left); err != nil || left != 0 {
		t.Fatalf("%d pairs left after undoing (%v)", left, err)
	}
	st.fails("DELETE", path+"/draw", "ana", "", 409, "O sorteio ainda não foi feito.")
	// Open again: Fabi joins and the next draw includes her.
	st.do("POST", path+"/join", "fabi", "", 200)
	st.do("POST", path+"/draw", "ana", "", 200)
	members = append(members, "fabi")
	checkSingleCycle(t, members, st.pairs(g.ID, members...))

	// On the exchange day (and after) the draw stays.
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` WHERE id = $1`, g.ID)
	st.fails("DELETE", path+"/draw", "ana", "", 409, "No dia da troca não dá mais para desfazer o sorteio.")
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` - 2 WHERE id = $1`, g.ID)
	st.fails("DELETE", path+"/draw", "ana", "", 409, "No dia da troca não dá mais para desfazer o sorteio.")
	if v := st.get(g.ID, "bia"); v.Giftee == nil || !v.ExchangeOpen || v.DaysLeft != -2 || v.Photos != "off" {
		t.Errorf("after the exchange: %+v", v)
	}
}

// checkSingleCycle checks pairs (giver → giftee) is one cycle through every member.
func checkSingleCycle(t *testing.T, members []string, pairs map[string]string) {
	t.Helper()
	if len(pairs) != len(members) {
		t.Fatalf("%d pairs for %d members", len(pairs), len(members))
	}
	seen := map[string]bool{}
	at := members[0]
	for range members {
		next, ok := pairs[at]
		if !ok || next == at || seen[next] || !slices.Contains(members, next) {
			t.Fatalf("not a single cycle: %v", pairs)
		}
		seen[next] = true
		at = next
	}
	if at != members[0] || len(seen) != len(members) {
		t.Fatalf("not a single cycle: %v", pairs)
	}
}

// The pairs are the secret: each member's view has their own giftee and nobody else's.
func TestSantaPrivacy(t *testing.T) {
	st := newSantaTest(t, true)
	// Names sort differently from handles and from join order.
	st.accounts.people["ana"].Name = "Zuleica"
	st.accounts.people["caio"].Name = "alberto"
	for _, h := range []string{"ana", "caio"} {
		st.accounts.people[h].UpdatedAt = st.accounts.people[h].UpdatedAt.Add(1)
		st.do("POST", "/api/me/sync", h, "", 200)
	}
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	members := []string{"ana", "bia", "caio", "duda"}
	st.add(g.ID, "ana", "bia", "caio", "duda")
	for _, h := range members {
		st.do("PUT", path+"/wishlist", h, `{"wishlist":"lista de `+h+`"}`, 200)
	}
	st.befriend("ana", "edu")
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["edu"]+`"}`, 200)
	st.do("POST", path+"/draw", "ana", "", 200)

	ctx := context.Background()
	viewKeys := santaViewKeys
	memberKeys := []string{"avatar_url", "handle", "id", "is_organizer", "name", "wishlist"}
	var firstOrder []string
	for _, h := range members {
		body := st.do("GET", path, h, "", 200)
		if strings.Contains(body, "giftee_id") {
			t.Fatalf("%s's view names a giftee_id: %s", h, body)
		}
		var v map[string]any
		_ = json.Unmarshal([]byte(body), &v)
		if got := sortedKeys(v); !slices.Equal(got, viewKeys) {
			t.Fatalf("%s's view has keys %v", h, got)
		}
		if v["reveal"] != nil {
			t.Fatalf("%s sees a reveal before the exchange day: %v", h, v["reveal"])
		}
		var mine string
		if err := st.app.db.QueryRow(ctx, `SELECT giftee_id::text FROM secret_santa_members WHERE secret_santa_id = $1 AND user_id = $2`, g.ID, st.ids[h]).Scan(&mine); err != nil {
			t.Fatal(err)
		}
		giftee, _ := v["giftee"].(map[string]any)
		if giftee == nil || giftee["id"] != mine || giftee["wishlist"] != "lista de "+st.handleOf(mine) {
			t.Fatalf("%s's giftee %v, want %s", h, v["giftee"], mine)
		}
		if got := sortedKeys(giftee); !slices.Equal(got, memberKeys) {
			t.Fatalf("giftee keys %v", got)
		}
		var order []string
		for _, m := range v["members"].([]any) {
			mm := m.(map[string]any)
			if got := sortedKeys(mm); !slices.Equal(got, memberKeys) {
				t.Fatalf("%s sees a member with keys %v", h, got)
			}
			order = append(order, mm["name"].(string))
		}
		if !slices.IsSortedFunc(order, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) }) {
			t.Errorf("members not by name: %v", order)
		}
		if firstOrder == nil {
			firstOrder = order
		} else if !slices.Equal(order, firstOrder) {
			t.Errorf("%s sees the members in another order: %v vs %v", h, order, firstOrder)
		}
	}
	if want := []string{"alberto", "bia", "duda", "Zuleica"}; !slices.Equal(firstOrder, want) {
		t.Errorf("order %v, want %v", firstOrder, want)
	}

	// The organizer's own view is like anyone's: one giftee, their own.
	org := st.get(g.ID, "ana")
	var orgGiftee string
	_ = st.app.db.QueryRow(ctx, `SELECT giftee_id::text FROM secret_santa_members WHERE secret_santa_id = $1 AND user_id = $2`, g.ID, st.ids["ana"]).Scan(&orgGiftee)
	if org.Giftee == nil || org.Giftee.ID != orgGiftee {
		t.Fatalf("organizer's giftee: %+v", org.Giftee)
	}

	// Lists, the inbox and the other answers carry no pairs.
	for _, req := range []struct{ method, path, who, body string }{
		{"GET", "/api/secret-santas", "bia", ""},
		{"GET", "/api/inbox", "edu", ""},
		{"GET", path + "/friends", "ana", ""},
		{"PUT", path + "/wishlist", "bia", `{"wishlist":"nova"}`},
		{"GET", path, "edu", ""},
	} {
		body := st.do(req.method, req.path, req.who, req.body, 200)
		if strings.Contains(body, "giftee_id") || (req.path != path && strings.Contains(body, "giftee")) {
			t.Errorf("%s %s answers %s", req.method, req.path, body)
		}
	}
	if p := st.get(g.ID, "edu"); p.Giftee != nil || p.MyWishlist != "" || slices.ContainsFunc(p.Members, func(m SecretSantaMember) bool { return m.Wishlist != "" }) {
		t.Errorf("an invited person sees secrets or wish lists: %+v", p)
	}
	st.fails("GET", path, "fabi", "", 404, "Não encontramos esse amigo oculto.")
	if code, _ := st.call("GET", "/api/secret-santas/not-a-uuid", "ana", ""); code != 404 {
		t.Errorf("bad id: %d", code)
	}

	// Nothing about the draw was logged.
	for _, h := range members {
		if strings.Contains(st.logs.String(), st.ids[h]) {
			t.Fatalf("the log names a member: %s", st.logs.String())
		}
	}
}

// santaViewKeys is every field of a SecretSanta, as the browser gets it.
var santaViewKeys = []string{"budget", "days_left", "drawn", "drawn_at", "exchange_on", "exchange_open", "giftee", "id", "is_organizer", "max_members", "members", "my_wishlist", "name", "note", "organizer", "photos", "reveal", "state", "today"}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func (st *santaTest) albumJoined(id, handle string) bool {
	st.t.Helper()
	var joined bool
	if err := st.app.db.QueryRow(context.Background(), `SELECT album_joined FROM secret_santa_members WHERE secret_santa_id = $1 AND user_id = $2`, id, st.ids[handle]).Scan(&joined); err != nil {
		st.t.Fatal(err)
	}
	return joined
}

type santaFeed struct {
	Items []SantaMedia `json:"items"`
	Next  *string      `json:"next"`
}

func TestSantaAlbumOnDraw(t *testing.T) {
	st := newSantaTest(t, true)
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	st.add(g.ID, "ana", "bia", "caio", "duda")
	if v := st.get(g.ID, "bia"); v.Photos != "soon" {
		t.Fatalf("photos before the draw: %s", v.Photos)
	}
	st.fails("GET", path+"/media", "bia", "", 409, "As fotos abrem no dia da troca.")

	// Albums is down while inviting: no draw, but the album is kept for the next try.
	st.albums.inviteErr = errFakeDown
	st.fails("POST", path+"/draw", "ana", "", 503, "O Albums não respondeu agora. Tente de novo em instantes.")
	if v := st.get(g.ID, "ana"); v.Drawn {
		t.Fatal("drawn although Albums failed")
	}
	// Albums refuses: its message goes on as it is.
	st.albums.inviteErr = &albumsError{Status: 404, Message: "Essa pessoa não foi encontrada."}
	st.fails("POST", path+"/draw", "ana", "", 404, "Essa pessoa não foi encontrada.")
	st.albums.inviteErr = nil
	st.do("POST", path+"/draw", "ana", "", 200)
	if st.albums.created != 1 {
		t.Fatalf("%d albums made, want 1", st.albums.created)
	}
	var albumID string
	if err := st.app.db.QueryRow(context.Background(), `SELECT album_id::text FROM secret_santas WHERE id = $1`, g.ID).Scan(&albumID); err != nil {
		t.Fatal(err)
	}
	al := st.albums.albums[albumID]
	if al == nil || al.title != "Família" || al.day != st.day(20) || al.owner != st.accounts.people["ana"].ID {
		t.Fatalf("album %+v", al)
	}
	for _, h := range []string{"bia", "caio", "duda"} {
		if !al.invited[st.accounts.people[h].ID] {
			t.Errorf("%s not invited to the album", h)
		}
		if st.albumJoined(g.ID, h) {
			t.Errorf("%s marked in the album before joining it", h)
		}
	}
	if slices.Contains(st.albums.invites, st.accounts.people["ana"].ID) || !st.albumJoined(g.ID, "ana") {
		t.Errorf("the organizer owns the album: no invite, already in")
	}

	// Undo and draw again: still one album.
	st.do("DELETE", path+"/draw", "ana", "", 200)
	st.do("POST", path+"/draw", "ana", "", 200)
	if st.albums.created != 1 {
		t.Fatalf("%d albums after drawing again", st.albums.created)
	}
	if v := st.get(g.ID, "bia"); v.Photos != "soon" {
		t.Fatalf("photos before the exchange day: %s", v.Photos)
	}
	st.fails("GET", path+"/media", "bia", "", 409, "As fotos abrem no dia da troca.")
	st.fails("POST", path+"/media", "bia", `{"filename":"a.jpg","content_type":"image/jpeg","size":10}`, 409, "As fotos abrem no dia da troca.")
}

func TestSantaPhotosOnExchangeDay(t *testing.T) {
	st := newSantaTest(t, true)
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	st.add(g.ID, "ana", "bia", "caio", "duda")
	st.do("POST", path+"/draw", "ana", "", 200)
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` WHERE id = $1`, g.ID)
	for _, h := range []string{"ana", "bia"} {
		if v := st.get(g.ID, h); v.Photos != "open" || !v.ExchangeOpen || v.DaysLeft != 0 {
			t.Fatalf("%s on the day: %+v", h, v)
		}
	}

	// Bia's first media call puts her in the album.
	f := decodeAs[santaFeed](t, st.do("GET", path+"/media", "bia", "", 200))
	if f.Items == nil || len(f.Items) != 0 || f.Next != nil {
		t.Fatalf("empty feed: %+v", f)
	}
	if !st.albumJoined(g.ID, "bia") || len(st.albums.joins) != 1 {
		t.Fatalf("bia not joined: %v", st.albums.joins)
	}
	st.do("GET", path+"/media", "bia", "", 200)
	if len(st.albums.joins) != 1 {
		t.Errorf("joined again: %v", st.albums.joins)
	}

	// Bia uploads a photo.
	start := decodeAs[struct {
		Media     map[string]string `json:"media"`
		PartSize  int64             `json:"part_size"`
		PartCount int               `json:"part_count"`
	}](t, st.do("POST", path+"/media", "bia", `{"filename":"IMG_1.HEIC","content_type":"image/heic","size":1000}`, 201))
	mid := start.Media["id"]
	if mid == "" || start.Media["kind"] != "photo" || start.Media["status"] != "uploading" || len(start.Media) != 3 || start.PartCount != 1 || start.PartSize != 16<<20 {
		t.Fatalf("start: %+v", start)
	}
	st.fails("POST", path+"/media", "bia", `{"filename":"a.txt","content_type":"text/plain","size":10}`, 400, "Formato não suportado.")
	mpath := path + "/media/" + mid
	parts := st.do("POST", mpath+"/parts", "bia", `{"parts":[1]}`, 200)
	if !strings.Contains(parts, `"parts":[{"number":1,"url":"https://bucket.example.test/`) {
		t.Fatalf("parts: %s", parts)
	}
	st.fails("POST", mpath+"/parts", "bia", `{"parts":[]}`, 400, "Peça de 1 a 100 partes por vez.")
	st.fails("POST", mpath+"/parts", "bia", `{"parts":[0]}`, 400, "Parte inválida.")
	st.fails("POST", mpath+"/parts", "caio", `{"parts":[1]}`, 403, "Só quem está enviando pode fazer isso.")
	if code, out := st.raw("PUT", mpath+"/preview", "bia", "image/jpeg", []byte("jpeg bytes")); code != 204 {
		t.Fatalf("preview: %d %s", code, out)
	}
	if code, _ := st.raw("PUT", mpath+"/preview", "bia", "text/plain", []byte("x")); code != 400 {
		t.Errorf("text preview: %d", code)
	}
	if code, _ := st.raw("PUT", mpath+"/preview", "bia", "image/webp", bytes.Repeat([]byte("x"), santaMaxPreview+1)); code != 400 {
		t.Errorf("preview over 512 KB: %d", code)
	}
	done := st.do("POST", mpath+"/complete", "bia", `{"etags":["e1"]}`, 200)
	md := decodeAs[SantaMedia](t, done)
	if md.ID != mid || md.Status != "ready" || !md.CanDelete || md.Uploader.Handle != "bia" || md.URL == "" {
		t.Fatalf("complete: %+v", md)
	}

	// Nobody gets Albums' user ids; only the uploader and the organizer may delete.
	for _, c := range []struct {
		who       string
		canDelete bool
	}{{"caio", false}, {"ana", true}, {"bia", true}} {
		body := st.do("GET", path+"/media", c.who, "", 200)
		var raw struct {
			Items []map[string]any `json:"items"`
		}
		_ = json.Unmarshal([]byte(body), &raw)
		if len(raw.Items) != 1 {
			t.Fatalf("%s's feed: %s", c.who, body)
		}
		if got := sortedKeys(raw.Items[0]["uploader"].(map[string]any)); !slices.Equal(got, []string{"avatar_url", "handle", "name"}) {
			t.Errorf("uploader keys %v", got)
		}
		if strings.Contains(body, albumsUserID(st.accounts.people["bia"].ID)) {
			t.Errorf("%s sees an Albums user id: %s", c.who, body)
		}
		if f := decodeAs[santaFeed](t, body); f.Items[0].CanDelete != c.canDelete || f.Items[0].PreviewURL == "" {
			t.Errorf("%s: %+v", c.who, f.Items[0])
		}
	}
	// Albums' own id is asked once per person.
	meCalls := st.albums.meCalls
	st.do("GET", path+"/media", "caio", "", 200)
	if st.albums.meCalls != meCalls {
		t.Errorf("asked Albums for caio's id again")
	}
	st.fails("DELETE", mpath, "caio", "", 403, "Só quem enviou ou quem criou o álbum pode apagar.")
	st.do("DELETE", mpath, "ana", "", 204)
	if f := decodeAs[santaFeed](t, st.do("GET", path+"/media", "bia", "", 200)); len(f.Items) != 0 {
		t.Errorf("deleted media still listed")
	}

	// Duda declined the invite in the Albums app: she can't get in until the organizer's page
	// invites her again.
	var albumID string
	_ = st.app.db.QueryRow(context.Background(), `SELECT album_id::text FROM secret_santas WHERE id = $1`, g.ID).Scan(&albumID)
	duda := st.accounts.people["duda"].ID
	delete(st.albums.albums[albumID].invited, duda)
	st.app.santaHeals.last = nil // as if the last invites went out more than 10 minutes ago
	st.fails("GET", path+"/media", "duda", "", 409, "Você ainda não está no álbum. Peça para quem organizou abrir esta página.")
	st.do("GET", path+"/media?before=x", "ana", "", 200) // not the first page: no invites
	if st.albums.albums[albumID].invited[duda] {
		t.Fatal("invited again from a later page")
	}
	st.do("GET", path+"/media", "ana", "", 200)
	st.app.background.Wait() // the invites go out after the answer
	if !st.albums.albums[albumID].invited[duda] {
		t.Fatal("the organizer's page didn't invite duda again")
	}
	st.do("GET", path+"/media", "duda", "", 200)
	if !st.albumJoined(g.ID, "duda") {
		t.Error("duda not marked in the album")
	}
	// At most once every 10 minutes per group.
	st.exec(`UPDATE secret_santa_members SET album_joined = false WHERE secret_santa_id = $1 AND user_id = $2`, g.ID, st.ids["duda"])
	invites := len(st.albums.invites)
	st.do("GET", path+"/media", "ana", "", 200)
	st.app.background.Wait()
	if len(st.albums.invites) != invites {
		t.Error("invited again within 10 minutes")
	}

	// Albums down.
	st.albums.down = true
	st.fails("GET", path+"/media", "bia", "", 503, "O Albums não respondeu agora. Tente de novo em instantes.")
	st.albums.down = false

	// Someone outside the group can't reach the album through it.
	for _, req := range [][3]string{{"GET", path + "/media", ""}, {"POST", mpath + "/parts", `{"parts":[1]}`}, {"DELETE", mpath, ""}} {
		st.fails(req[0], req[1], "fabi", req[2], 404, "Não encontramos esse amigo oculto.")
	}
}

// albumOf is the group's album at Albums, as the hub has it.
func (st *santaTest) albumOf(id string) string {
	st.t.Helper()
	var albumID *string
	if err := st.app.db.QueryRow(context.Background(), `SELECT album_id::text FROM secret_santas WHERE id = $1`, id).Scan(&albumID); err != nil {
		st.t.Fatal(err)
	}
	if albumID == nil {
		return ""
	}
	return *albumID
}

// inAlbum says whether someone is in an album of the fake Albums, or invited to it.
func (st *santaTest) inAlbum(albumID, handle string) (member, invited bool) {
	al := st.albums.albums[albumID]
	acc := st.accounts.people[handle].ID
	return al.members[acc], al.invited[acc]
}

// acceptInApp is someone accepting the album's invite in the Albums app, which the hub
// doesn't hear about.
func (st *santaTest) acceptInApp(albumID string, handles ...string) {
	al := st.albums.albums[albumID]
	for _, h := range handles {
		acc := st.accounts.people[h].ID
		delete(al.invited, acc)
		al.members[acc] = true
	}
}

// Members change only before the draw, but the album can be older than that: whoever leaves
// the group, or is taken out, after an undone draw loses access to its photos.
func TestSantaAlbumFollowsTheGroup(t *testing.T) {
	st := newSantaTest(t, true)
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	st.add(g.ID, "ana", "bia", "caio", "duda", "edu")
	st.do("POST", path+"/draw", "ana", "", 200)
	albumID := st.albumOf(g.ID)
	st.acceptInApp(albumID, "bia", "caio") // Duda and Edu haven't answered
	st.do("DELETE", path+"/draw", "ana", "", 200)

	// Taken out by the organizer, who owns the album; leaving, as themselves.
	st.do("DELETE", path+"/members/"+st.ids["duda"], "ana", "", 204)
	st.do("POST", path+"/leave", "caio", "", 200)
	st.do("POST", path+"/leave", "edu", "", 200)
	for _, h := range []string{"caio", "duda", "edu"} {
		if m, i := st.inAlbum(albumID, h); m || i {
			t.Errorf("%s keeps the album after leaving the group (member %v, invited %v)", h, m, i)
		}
	}
	// Albums didn't answer when Bia was taken out: the next draw takes her out.
	st.albums.down = true
	st.do("DELETE", path+"/members/"+st.ids["bia"], "ana", "", 204)
	st.albums.down = false
	if m, _ := st.inAlbum(albumID, "bia"); !m {
		t.Fatal("bia out of the album although Albums was down")
	}

	// Caio comes back and Fabi joins: they're invited to the same album, and only them.
	st.add(g.ID, "ana", "caio", "fabi")
	st.do("POST", path+"/draw", "ana", "", 200)
	if st.albums.created != 1 || st.albumOf(g.ID) != albumID {
		t.Fatalf("%d albums, want the same one", st.albums.created)
	}
	want := map[string][2]bool{"ana": {true, false}, "caio": {false, true}, "fabi": {false, true}}
	for _, h := range santaPeopleHandles {
		m, i := st.inAlbum(albumID, h)
		if w := want[h]; m != w[0] || i != w[1] {
			t.Errorf("%s: member %v, invited %v; want %v", h, m, i, w)
		}
	}
	if st.albumJoined(g.ID, "caio") {
		t.Error("caio marked in the album he left")
	}
}

// The organizer may delete the album at Albums, and a member may leave it there: the hub
// makes a new one, or invites them again, instead of failing for good.
func TestSantaAlbumGone(t *testing.T) {
	st := newSantaTest(t, true)
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	st.add(g.ID, "ana", "bia", "caio", "duda")
	st.do("POST", path+"/draw", "ana", "", 200)
	first := st.albumOf(g.ID)

	// Deleted before the exchange: the next draw makes a new album and invites everyone.
	delete(st.albums.albums, first)
	st.do("DELETE", path+"/draw", "ana", "", 200)
	st.do("POST", path+"/draw", "ana", "", 200)
	second := st.albumOf(g.ID)
	if st.albums.created != 2 || second == first {
		t.Fatalf("%d albums, album %s", st.albums.created, second)
	}
	for _, h := range []string{"bia", "caio", "duda"} {
		if _, i := st.inAlbum(second, h); !i {
			t.Errorf("%s not invited to the new album", h)
		}
	}

	// On the exchange day.
	st.exec(`UPDATE secret_santas SET exchange_on = `+santaToday+` WHERE id = $1`, g.ID)
	st.do("GET", path+"/media", "bia", "", 200)
	st.acceptInApp(second, "caio")

	// The organizer deletes it again: members are told to ask her, and her page makes a new one.
	delete(st.albums.albums, second)
	st.fails("GET", path+"/media", "bia", "", 409, "Você ainda não está no álbum. Peça para quem organizou abrir esta página.")
	if st.albumJoined(g.ID, "bia") {
		t.Error("bia still marked in the deleted album")
	}
	f := decodeAs[santaFeed](t, st.do("GET", path+"/media", "ana", "", 200))
	third := st.albumOf(g.ID)
	if len(f.Items) != 0 || st.albums.created != 3 || third == second {
		t.Fatalf("%d albums, album %s, feed %+v", st.albums.created, third, f)
	}
	for _, h := range []string{"bia", "caio", "duda"} {
		if _, i := st.inAlbum(third, h); !i || st.albumJoined(g.ID, h) {
			t.Errorf("%s: invited %v, marked in %v", h, i, st.albumJoined(g.ID, h))
		}
	}
	st.do("GET", path+"/media", "bia", "", 200)
	st.do("POST", path+"/media", "bia", `{"filename":"a.jpg","content_type":"image/jpeg","size":10}`, 201)

	// Bia leaves the album in the Albums app: she's marked out of it, and the organizer's page
	// invites her again.
	delete(st.albums.albums[third].members, st.accounts.people["bia"].ID)
	st.fails("GET", path+"/media", "bia", "", 409, "Você ainda não está no álbum. Peça para quem organizou abrir esta página.")
	if st.albumJoined(g.ID, "bia") {
		t.Fatal("bia still marked in the album she left")
	}
	// Caio accepts in the Albums app: Albums says he's in, so he's marked so.
	st.acceptInApp(third, "caio")
	st.app.santaHeals.last = nil
	st.do("GET", path+"/media", "ana", "", 200)
	st.app.background.Wait()
	if _, i := st.inAlbum(third, "bia"); !i {
		t.Fatal("bia not invited again")
	}
	if !st.albumJoined(g.ID, "caio") {
		t.Error("caio, in the album, not marked so")
	}
	st.do("GET", path+"/media", "bia", "", 200)
	if !st.albumJoined(g.ID, "bia") {
		t.Error("bia not marked in the album again")
	}
}

// Someone joining or leaving while the draw makes the album ready would be in the draw
// without an invite to the album, or keep one: the draw stops and is tried again.
func TestSantaDrawWhileTheGroupChanges(t *testing.T) {
	st := newSantaTest(t, true)
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	st.add(g.ID, "ana", "bia", "caio")
	st.befriend("ana", "edu")
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["edu"]+`"}`, 200)
	st.albums.beforeInvite = func() {
		st.albums.beforeInvite = nil
		st.do("POST", path+"/join", "edu", "", 200)
	}
	st.fails("POST", path+"/draw", "ana", "", 409, "Alguém entrou ou saiu agora. Tente sortear de novo.")
	if v := st.get(g.ID, "ana"); v.Drawn {
		t.Fatal("drawn while edu joined")
	}
	st.do("POST", path+"/draw", "ana", "", 200)
	if _, i := st.inAlbum(st.albumOf(g.ID), "edu"); !i || st.get(g.ID, "edu").Giftee == nil {
		t.Fatal("edu not in the draw and the album")
	}
}

// Renaming the group or moving the exchange changes its album at Albums too, best effort.
func TestSantaUpdateAlbum(t *testing.T) {
	st := newSantaTest(t, true)
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	st.add(g.ID, "ana", "bia", "caio")
	st.do("POST", path+"/draw", "ana", "", 200)
	al := st.albums.albums[st.albumOf(g.ID)]
	st.do("PATCH", path, "ana", `{"name":"Família Silva","exchange_on":"`+st.day(22)+`"}`, 200)
	if al.title != "Família Silva" || al.day != st.day(22) {
		t.Fatalf("album %q %s", al.title, al.day)
	}
	st.albums.down = true
	if v := decodeAs[SecretSanta](t, st.do("PATCH", path, "ana", `{"name":"Natal"}`, 200)); v.Name != "Natal" {
		t.Fatalf("not renamed with Albums down: %+v", v)
	}
	st.albums.down = false
	if al.title != "Família Silva" {
		t.Errorf("album %q", al.title)
	}
}

// listen opens a fake socket on someone's own channel; the function says whether an inbox
// poke came since it was last called.
func (st *santaTest) listen(handle string) func() bool {
	c := &client{userID: st.ids[handle], send: make(chan []byte, 64), kicked: make(chan struct{})}
	st.app.hub.add(userChannel(st.ids[handle]), c)
	return func() bool {
		got := false
		for {
			select {
			case b := <-c.send:
				got = got || string(b) == `{"type":"inbox"}`
			default:
				return got
			}
		}
	}
}

// Open group pages refresh when someone joins, leaves, is taken out or declines, or the
// organizer changes the group.
func TestSantaNotifiesTheGroup(t *testing.T) {
	st := newSantaTest(t, false)
	g := st.create("ana", "Família", 20)
	path := "/api/secret-santas/" + g.ID
	poked := map[string]func() bool{}
	for _, h := range santaPeopleHandles {
		poked[h] = st.listen(h)
	}
	check := func(what string, want ...string) {
		t.Helper()
		for _, h := range santaPeopleHandles {
			if got := poked[h](); got != slices.Contains(want, h) {
				t.Errorf("%s: %s poked %v", what, h, got)
			}
		}
	}
	st.add(g.ID, "ana", "bia", "caio", "duda")
	st.befriend("ana", "edu")
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["edu"]+`"}`, 200)
	check("invites and joins", "ana", "bia", "caio", "duda", "edu")
	st.befriend("bia", "fabi")
	st.do("POST", path+"/invites", "bia", `{"user_id":"`+st.ids["fabi"]+`"}`, 200)
	check("invite", "fabi")
	st.do("POST", path+"/join", "fabi", "", 200)
	check("join", "ana", "bia", "caio", "duda", "edu", "fabi")
	st.do("PATCH", path, "ana", `{"note":"Na casa da vó"}`, 200)
	check("update", "ana", "bia", "caio", "duda", "edu", "fabi")
	st.do("POST", path+"/leave", "fabi", "", 200)
	check("leave", "ana", "bia", "caio", "duda", "edu", "fabi")
	st.do("DELETE", path+"/members/"+st.ids["duda"], "ana", "", 204)
	check("remove", "ana", "bia", "caio", "duda", "edu")
	inv := decodeAs[inboxOut](t, st.do("GET", "/api/inbox", "edu", "", 200)).SecretSantaInvites
	st.do("POST", "/api/secret-santa-invites/"+inv[0].ID+"/decline", "edu", "", 200)
	check("decline", "ana", "bia", "caio", "edu")
}

func TestSantaWithoutAlbums(t *testing.T) {
	st := newSantaTest(t, false)
	g := st.create("ana", "Família", 0)
	path := "/api/secret-santas/" + g.ID
	if g.Photos != "off" {
		t.Fatalf("photos without Albums: %s", g.Photos)
	}
	st.add(g.ID, "ana", "bia", "caio")
	if v := decodeAs[SecretSanta](t, st.do("POST", path+"/draw", "ana", "", 200)); !v.Drawn || v.Photos != "off" || !v.ExchangeOpen {
		t.Fatalf("draw without Albums: %+v", v)
	}
	st.fails("GET", path+"/media", "bia", "", 409, "Este amigo oculto não tem fotos.")
}

func TestSantaCycle(t *testing.T) {
	for n := 3; n <= 50; n++ {
		members := make([]string, n)
		for i := range members {
			members[i] = fmt.Sprintf("m%02d", i)
		}
		seen := map[string]bool{}
		for range 200 {
			givers, giftees, err := santaCycle(members)
			if err != nil {
				t.Fatal(err)
			}
			if len(givers) != n || len(giftees) != n {
				t.Fatalf("n=%d: %d givers, %d giftees", n, len(givers), len(giftees))
			}
			pairs := map[string]string{}
			for i, g := range givers {
				if _, dup := pairs[g]; dup {
					t.Fatalf("n=%d: %s gives twice", n, g)
				}
				pairs[g] = giftees[i]
			}
			checkSingleCycle(t, members, pairs)
			if n == 4 {
				seen[fmt.Sprint(pairs)] = true
			}
		}
		// 4 people make 6 different cycles: a fair shuffle finds them all in 200 draws.
		if n == 4 && len(seen) != 6 {
			t.Errorf("n=4: only %d of 6 cycles in 200 draws", len(seen))
		}
	}
}

// The HTTP client speaks Albums' API as the person: bearer token, no Origin, Albums' status
// codes mapped as the handlers expect.
func TestAlbumsClient(t *testing.T) {
	type call struct{ method, path, auth, origin, ctype, body string }
	var mu sync.Mutex // the server answers on its own goroutines
	var calls []call
	answers := map[string]func(w http.ResponseWriter){}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var b bytes.Buffer
		_, _ = b.ReadFrom(r.Body)
		mu.Lock()
		calls = append(calls, call{r.Method, r.URL.RequestURI(), r.Header.Get("Authorization"), r.Header.Get("Origin"), r.Header.Get("Content-Type"), b.String()})
		f, ok := answers[r.Method+" "+r.URL.Path]
		mu.Unlock()
		if ok {
			f(w)
			return
		}
		writeError(w, 404, "Não encontrado.")
	}))
	defer srv.Close()
	c := newAlbumsClient(srv.URL + "/")
	ctx := context.Background()
	const tok = "tok-secret"
	const album = "a0000000-0000-4000-8000-000000000001"
	last := func() call {
		mu.Lock()
		defer mu.Unlock()
		return calls[len(calls)-1]
	}
	answer := func(route string, f func(w http.ResponseWriter)) {
		mu.Lock()
		defer mu.Unlock()
		if f == nil {
			delete(answers, route)
		} else {
			answers[route] = f
		}
	}

	answer("POST /api/albums", func(w http.ResponseWriter) { writeJSON(w, 201, map[string]any{"id": album, "role": "owner"}) })
	id, err := c.CreateAlbum(ctx, tok, "Família", "2026-12-24")
	if err != nil || id != album {
		t.Fatalf("create: %q %v", id, err)
	}
	var sent map[string]any
	_ = json.Unmarshal([]byte(last().body), &sent)
	if sent["kind"] != "christmas" || sent["title"] != "Família" || sent["starts_on"] != "2026-12-24" || sent["ends_on"] != "2026-12-24" || len(sent) != 4 {
		t.Errorf("create body: %s", last().body)
	}
	if l := last(); l.auth != "Bearer "+tok || l.origin != "" || l.ctype != "application/json" {
		t.Errorf("headers: %+v", l)
	}

	answer("PATCH /api/albums/"+album, func(w http.ResponseWriter) { writeJSON(w, 200, map[string]any{"id": album}) })
	if err := c.UpdateAlbum(ctx, tok, album, "Família Silva", "2026-12-26"); err != nil {
		t.Errorf("update: %v", err)
	}
	if last().body != `{"ends_on":"2026-12-26","starts_on":"2026-12-26","title":"Família Silva"}` {
		t.Errorf("update body: %s", last().body)
	}

	// Inviting: already in (409) is fine, and said; Albums' refusals keep status and message.
	answer("POST /api/albums/"+album+"/invites", func(w http.ResponseWriter) { writeJSON(w, 200, map[string]string{"state": "invited"}) })
	if in, err := c.Invite(ctx, tok, album, "acc-1"); err != nil || in {
		t.Errorf("invite: %v %v", in, err)
	}
	answer("POST /api/albums/"+album+"/invites", func(w http.ResponseWriter) { writeError(w, 409, "Essa pessoa já está no álbum.") })
	if in, err := c.Invite(ctx, tok, album, "acc-1"); err != nil || !in {
		t.Errorf("invite someone already in: %v %v", in, err)
	}
	if last().body != `{"account_id":"acc-1"}` {
		t.Errorf("invite body: %s", last().body)
	}
	answer("POST /api/albums/"+album+"/invites", func(w http.ResponseWriter) { writeError(w, 404, "Essa pessoa não foi encontrada.") })
	var ae *albumsError
	if _, err := c.Invite(ctx, tok, album, "acc-1"); !errors.As(err, &ae) || ae.Status != 404 || ae.Message != "Essa pessoa não foi encontrada." {
		t.Errorf("invite unknown: %v", err)
	}
	for _, status := range []int{500, 502, 401} {
		answer("POST /api/albums/"+album+"/invites", func(w http.ResponseWriter) { writeError(w, status, "x") })
		if _, err := c.Invite(ctx, tok, album, "acc-1"); !errors.Is(err, errAlbumsDown) {
			t.Errorf("status %d: %v, want unavailable", status, err)
		}
	}

	// Who is in the album and who is invited, as its owner sees them.
	answer("GET /api/albums/"+album+"/members", func(w http.ResponseWriter) {
		_, _ = w.Write([]byte(`[{"id":"u1","name":"Ana","handle":"ana","avatar_url":"","role":"owner","joined_at":"2026-12-01T10:00:00Z"},{"id":"u2","name":"Bia","handle":"bia","avatar_url":"","role":"member","joined_at":"2026-12-01T11:00:00Z"}]`))
	})
	answer("GET /api/albums/"+album+"/invites", func(w http.ResponseWriter) {
		_, _ = w.Write([]byte(`{"invited":[{"id":"u3","name":"Caio","handle":"caio","avatar_url":"","since":"2026-12-01T10:00:00Z","invited_by":{"id":"u1"}}],"requests":[{"id":"u4","handle":"duda"}]}`))
	})
	people, err := c.People(ctx, tok, album)
	if want := []albumsPerson{{ID: "u1", Handle: "ana", Role: "owner"}, {ID: "u2", Handle: "bia", Role: "member"}, {ID: "u3", Handle: "caio", Invited: true}}; err != nil || !slices.Equal(people, want) {
		t.Errorf("people: %+v %v", people, err)
	}
	answer("GET /api/albums/"+album+"/members", nil)
	if _, err := c.People(ctx, tok, album); !albumMissing(err) {
		t.Errorf("people of an album gone: %v", err)
	}
	// Taking someone out, or their invite back; someone not there any more is fine.
	answer("DELETE /api/albums/"+album+"/members/u2", func(w http.ResponseWriter) { w.WriteHeader(204) })
	if err := c.Remove(ctx, tok, album, people[1]); err != nil || last().path != "/api/albums/"+album+"/members/u2" {
		t.Errorf("remove a member: %v %+v", err, last())
	}
	answer("DELETE /api/albums/"+album+"/invites/u3", func(w http.ResponseWriter) { w.WriteHeader(204) })
	if err := c.Remove(ctx, tok, album, people[2]); err != nil || last().path != "/api/albums/"+album+"/invites/u3" {
		t.Errorf("take an invite back: %v %+v", err, last())
	}
	answer("DELETE /api/albums/"+album+"/invites/u3", nil)
	if err := c.Remove(ctx, tok, album, people[2]); err != nil {
		t.Errorf("take back an invite already gone: %v", err)
	}
	// Leaving: an invite declined, or out of the album, or neither.
	answer("POST /api/albums/"+album+"/invite/decline", func(w http.ResponseWriter) { w.WriteHeader(204) })
	count := func() int {
		mu.Lock()
		defer mu.Unlock()
		return len(calls)
	}
	n := count()
	if err := c.Leave(ctx, tok, album, "u2"); err != nil || count() != n+1 {
		t.Errorf("leave when invited: %v %+v", err, last())
	}
	answer("POST /api/albums/"+album+"/invite/decline", nil)
	if err := c.Leave(ctx, tok, album, "u2"); err != nil || last().method != "DELETE" || last().path != "/api/albums/"+album+"/members/u2" {
		t.Errorf("leave when in: %v %+v", err, last())
	}
	answer("DELETE /api/albums/"+album+"/members/u2", nil)
	if err := c.Leave(ctx, tok, album, "u2"); err != nil {
		t.Errorf("leave when neither: %v", err)
	}

	// Joining: an invite to accept, already in, or neither.
	answer("POST /api/albums/"+album+"/invite/accept", func(w http.ResponseWriter) { writeJSON(w, 200, map[string]string{"id": album}) })
	if err := c.Join(ctx, tok, album); err != nil {
		t.Errorf("join: %v", err)
	}
	answer("POST /api/albums/"+album+"/invite/accept", nil)
	answer("GET /api/albums/"+album, func(w http.ResponseWriter) { writeJSON(w, 200, map[string]string{"id": album}) })
	if err := c.Join(ctx, tok, album); err != nil {
		t.Errorf("join when already in: %v", err)
	}
	answer("GET /api/albums/"+album, nil)
	if err := c.Join(ctx, tok, album); !errors.Is(err, errNotInAlbum) {
		t.Errorf("join without an invite: %v", err)
	}

	answer("GET /api/me", func(w http.ResponseWriter) { writeJSON(w, 200, map[string]string{"id": "u1", "name": "Ana"}) })
	if me, err := c.Me(ctx, tok); err != nil || me != "u1" {
		t.Errorf("me: %q %v", me, err)
	}

	answer("GET /api/albums/"+album+"/media", func(w http.ResponseWriter) {
		_, _ = w.Write([]byte(`{"items":[{"id":"m1","kind":"video","status":"ready","width":720,"height":null,"duration_s":3.5,"uploader":{"id":"u2","name":"Bia","handle":"bia","avatar_url":""},"like_count":2}],"next":"123_m1"}`))
	})
	page, err := c.ListMedia(ctx, tok, album, "999_x", 60)
	if err != nil || len(page.Items) != 1 || page.Next == nil || *page.Next != "123_m1" {
		t.Fatalf("feed: %+v %v", page, err)
	}
	if it := page.Items[0]; it.Kind != "video" || *it.Width != 720 || it.Height != nil || *it.DurationS != 3.5 || it.Uploader.ID != "u2" {
		t.Errorf("item: %+v", it)
	}
	if got := last().path; got != "/api/albums/"+album+"/media?before=999_x&limit=60" {
		t.Errorf("feed query: %s", got)
	}

	answer("POST /api/albums/"+album+"/media", func(w http.ResponseWriter) {
		writeJSON(w, 201, map[string]any{"media": map[string]string{"id": "m2", "kind": "photo", "status": "uploading"}, "part_size": 16 << 20, "part_count": 2})
	})
	up, err := c.StartUpload(ctx, tok, album, "a.jpg", "image/jpeg", 20<<20)
	if err != nil || up.Media.ID != "m2" || up.PartCount != 2 || up.PartSize != 16<<20 {
		t.Fatalf("start: %+v %v", up, err)
	}
	if last().body != `{"content_type":"image/jpeg","filename":"a.jpg","size":20971520}` {
		t.Errorf("start body: %s", last().body)
	}
	answer("POST /api/media/m2/parts", func(w http.ResponseWriter) {
		writeJSON(w, 200, map[string]any{"parts": []map[string]any{{"number": 1, "url": "https://r2/1"}, {"number": 2, "url": "https://r2/2"}}})
	})
	if ps, err := c.PartURLs(ctx, tok, "m2", []int{1, 2}); err != nil || len(ps) != 2 || ps[1].URL != "https://r2/2" || last().body != `{"parts":[1,2]}` {
		t.Errorf("parts: %+v %v %s", ps, err, last().body)
	}
	answer("PUT /api/media/m2/preview", func(w http.ResponseWriter) { w.WriteHeader(204) })
	if err := c.Preview(ctx, tok, "m2", "image/webp", []byte("RIFF")); err != nil || last().ctype != "image/webp" || last().body != "RIFF" {
		t.Errorf("preview: %v %+v", err, last())
	}
	answer("POST /api/media/m2/complete", func(w http.ResponseWriter) { writeJSON(w, 200, map[string]string{"id": "m2", "status": "ready"}) })
	if md, err := c.Complete(ctx, tok, "m2", []string{"e1", "e2"}); err != nil || md.Status != "ready" || last().body != `{"etags":["e1","e2"]}` {
		t.Errorf("complete: %+v %v", md, err)
	}
	answer("DELETE /api/media/m2", func(w http.ResponseWriter) { w.WriteHeader(204) })
	if err := c.DeleteMedia(ctx, tok, "m2"); err != nil {
		t.Errorf("delete: %v", err)
	}
	for _, cl := range calls {
		if cl.auth != "Bearer "+tok || cl.origin != "" {
			t.Errorf("%s %s sent auth %q origin %q", cl.method, cl.path, cl.auth, cl.origin)
		}
	}

	// Unreachable: unavailable, and the error never carries the token.
	srv.Close()
	_, err = c.Invite(ctx, tok, album, "acc-1")
	if !errors.Is(err, errAlbumsDown) || strings.Contains(err.Error(), tok) {
		t.Errorf("unreachable: %v", err)
	}
}
