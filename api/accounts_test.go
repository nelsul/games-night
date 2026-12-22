package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// fakeAccounts stands in for the account service: tokens are "tok-<handle>".
type fakeAccounts struct {
	people  map[string]*Account // by handle
	friends map[[2]string]bool  // account id pairs
	down    bool
}

func newFakeAccounts(handles ...string) *fakeAccounts {
	f := &fakeAccounts{people: map[string]*Account{}, friends: map[[2]string]bool{}}
	for i, h := range handles {
		f.people[h] = &Account{ID: "00000000-0000-4000-8000-00000000000" + string(rune('1'+i)), Email: h + "@example.test", Name: h, Handle: h, UpdatedAt: time.Unix(1, 0)}
	}
	return f
}

func (f *fakeAccounts) befriend(x, y string) {
	a, b := f.people[x].ID, f.people[y].ID
	f.friends[[2]string{a, b}], f.friends[[2]string{b, a}] = true, true
}

func (f *fakeAccounts) Session(_ context.Context, token string) (*Account, error) {
	if f.down {
		return nil, errors.New("account service down")
	}
	for h, p := range f.people {
		if token == "tok-"+h {
			c := *p
			return &c, nil
		}
	}
	return nil, nil
}

func (f *fakeAccounts) Forget(string) {}

func (f *fakeAccounts) Friends(_ context.Context, id string) ([]Account, error) {
	var out []Account
	for _, p := range f.people {
		if f.friends[[2]string{id, p.ID}] {
			out = append(out, *p)
		}
	}
	return out, nil
}

func (f *fakeAccounts) AreFriends(_ context.Context, x, y string) (bool, error) {
	return f.friends[[2]string{x, y}], nil
}

func accountsApp(t *testing.T, f *fakeAccounts) (*App, func(method, path, token string) (int, string)) {
	t.Helper()
	db := testDB(t)
	migrateAll(t, db)
	a := &App{db: db, accounts: f, hub: NewHub(), bots: newBotRunner(), work: newWorkRunner(), contributors: &contributorsCache{}, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	h := a.routes()
	return a, func(method, path, token string) (int, string) {
		req := httptest.NewRequest(method, path, nil)
		if token != "" {
			req.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code, rec.Body.String()
	}
}

func TestAccountsLinkByEmailAndKeepProfileInSync(t *testing.T) {
	f := newFakeAccounts("ana", "bia")
	a, call := accountsApp(t, f)
	ctx := context.Background()
	// Ana was here before the account service, with another name and the @ "bia".
	var old string
	if err := a.db.QueryRow(ctx, `INSERT INTO users (email, name, handle) VALUES ('ana@example.test', 'Ana Antiga', 'bia') RETURNING id`).Scan(&old); err != nil {
		t.Fatal(err)
	}
	if code, body := call("GET", "/api/me", "tok-ana"); code != 200 {
		t.Fatalf("me: %d %s", code, body)
	}
	var id, name, handle, account string
	if err := a.db.QueryRow(ctx, `SELECT id, name, handle, account_id FROM users WHERE email = 'ana@example.test'`).Scan(&id, &name, &handle, &account); err != nil {
		t.Fatal(err)
	}
	if id != old || name != "ana" || handle != "ana" || account != f.people["ana"].ID {
		t.Fatalf("got %s %q @%s %s: the old row should be linked and copy the account", id, name, handle, account)
	}

	// Bia is new here; her @ is free locally now.
	if code, _ := call("GET", "/api/me", "tok-bia"); code != 200 {
		t.Fatalf("bia: %d", code)
	}
	// Ana renames at the account service and takes the @ "bia": it moves to her here too.
	f.people["ana"].Name, f.people["ana"].Handle, f.people["ana"].AvatarURL, f.people["ana"].UpdatedAt = "Ana Nova", "bia", "http://accounts/avatars/x", time.Unix(2, 0)
	if code, _ := call("GET", "/api/me", "tok-ana"); code != 200 {
		t.Fatal("ana again")
	}
	var avatar string
	if err := a.db.QueryRow(ctx, `SELECT name, handle, avatar_url FROM users WHERE id = $1`, old).Scan(&name, &handle, &avatar); err != nil {
		t.Fatal(err)
	}
	if name != "Ana Nova" || handle != "bia" || avatar == "" {
		t.Fatalf("after the change: %q @%s %q", name, handle, avatar)
	}
	var biaHandle *string
	if err := a.db.QueryRow(ctx, `SELECT handle FROM users WHERE email = 'bia@example.test'`).Scan(&biaHandle); err != nil {
		t.Fatal(err)
	}
	if biaHandle != nil {
		t.Fatalf("Bia still holds @%s locally", *biaHandle)
	}
	var n int
	if err := a.db.QueryRow(ctx, `SELECT count(*) FROM users WHERE NOT is_bot`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("%d people, want 2 (%v)", n, err)
	}
}

func TestAccountsNewAccountKeepsLocalProfile(t *testing.T) {
	f := newFakeAccounts("ana")
	f.people["ana"].Name, f.people["ana"].Handle = "", "" // just created, nothing picked yet
	a, call := accountsApp(t, f)
	ctx := context.Background()
	if _, err := a.db.Exec(ctx, `INSERT INTO users (email, name, handle) VALUES ('ana@example.test', 'Ana', 'ana')`); err != nil {
		t.Fatal(err)
	}
	if code, _ := call("GET", "/api/me", "tok-ana"); code != 200 {
		t.Fatal("me")
	}
	var name, handle string
	if err := a.db.QueryRow(ctx, `SELECT name, handle FROM users WHERE email = 'ana@example.test'`).Scan(&name, &handle); err != nil {
		t.Fatal(err)
	}
	if name != "Ana" || handle != "ana" {
		t.Fatalf("got %q @%s: an empty account must not blank the local profile", name, handle)
	}
}

func TestAccountsSessionErrors(t *testing.T) {
	f := newFakeAccounts("ana")
	_, call := accountsApp(t, f)
	if code, _ := call("GET", "/api/me", ""); code != 401 {
		t.Errorf("no cookie: %d", code)
	}
	if code, _ := call("GET", "/api/me", "tok-nobody"); code != 401 {
		t.Errorf("unknown session: %d", code)
	}
	f.down = true
	if code, _ := call("GET", "/api/me", "tok-ana"); code != 503 {
		t.Errorf("account service down: %d, want 503", code)
	}
}

func TestAccountsFriendsDecideInvites(t *testing.T) {
	f := newFakeAccounts("ana", "bia", "caio")
	f.befriend("ana", "bia")
	a, call := accountsApp(t, f)
	ctx := context.Background()
	for _, tok := range []string{"tok-ana", "tok-caio"} {
		if code, _ := call("GET", "/api/me", tok); code != 200 {
			t.Fatal(tok)
		}
	}
	var ana, caio string
	_ = a.db.QueryRow(ctx, `SELECT id FROM users WHERE handle = 'ana'`).Scan(&ana)
	_ = a.db.QueryRow(ctx, `SELECT id FROM users WHERE handle = 'caio'`).Scan(&caio)
	// Bia never opened Games Night: listing Ana's friends creates her row so she can be invited.
	actx := context.WithValue(context.WithValue(ctx, userKey, ana), accountKey, f.people["ana"].ID)
	ids, err := a.friendUsers(actx)
	if err != nil || len(ids) != 1 {
		t.Fatalf("friends %v %v, want Bia", ids, err)
	}
	if ok, err := a.areFriends(ctx, ana, ids[0]); err != nil || !ok {
		t.Fatalf("Ana and Bia: %v %v", ok, err)
	}
	if ok, err := a.areFriends(ctx, ana, caio); err != nil || ok {
		t.Fatalf("Ana and Caio: %v %v", ok, err)
	}
}

// A person's first requests come together. While one of them links the account, another one
// waits for it and then uses the same local user, instead of failing on the email it just took.
func TestAccountsFirstRequestsAtOnce(t *testing.T) {
	for name, had := range map[string]bool{"new person": false, "here before the account service": true} {
		t.Run(name, func(t *testing.T) {
			f := newFakeAccounts("ana")
			a, call := accountsApp(t, f)
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			link := `INSERT INTO users (email, account_id) VALUES ($1, $2) RETURNING id`
			if had {
				if _, err := a.db.Exec(ctx, `INSERT INTO users (email, name) VALUES ('ana@example.test', 'Ana')`); err != nil {
					t.Fatal(err)
				}
				link = `UPDATE users SET account_id = $2 WHERE email = $1 RETURNING id`
			}
			// The first request, stopped just before its commit.
			tx, err := a.db.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			var id string
			if err := tx.QueryRow(ctx, link, "ana@example.test", f.people["ana"].ID).Scan(&id); err != nil {
				t.Fatal(err)
			}
			type answer struct {
				code int
				body string
			}
			second := make(chan answer, 1)
			go func() {
				code, body := call("GET", "/api/me", "tok-ana")
				second <- answer{code, body}
			}()
			waitForLock(t, ctx, a)
			if err := tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			if got := <-second; got.code != 200 || !strings.Contains(got.body, id) {
				t.Fatalf("the second request: %d %s, want 200 for %s", got.code, got.body, id)
			}
			var n int
			if err := a.db.QueryRow(ctx, `SELECT count(*) FROM users WHERE NOT is_bot`).Scan(&n); err != nil || n != 1 {
				t.Fatalf("%d people, want 1 (%v)", n, err)
			}
		})
	}
}

// waitForLock returns once some query on the test's database waits for another transaction.
func waitForLock(t *testing.T, ctx context.Context, a *App) {
	t.Helper()
	for {
		var waiting bool
		if err := a.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock')`).Scan(&waiting); err != nil {
			t.Fatal(err)
		}
		if waiting {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
}
