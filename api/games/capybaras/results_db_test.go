package capybaras

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// testDB is a throwaway database with the game's migrations and just enough of the hub
// (rooms and users) for its foreign keys. It needs TEST_DATABASE_URL, a Postgres where
// the user may create databases (set in CI).
func testDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("gn_test_capybaras_%d", rand.Uint32())
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+name); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = name
	db, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
		_, _ = admin.Exec(context.Background(), `DROP DATABASE `+name+` WITH (FORCE)`)
		admin.Close()
	})
	if _, err := db.Exec(ctx, `
		CREATE TABLE public.rooms (id uuid PRIMARY KEY DEFAULT gen_random_uuid());
		CREATE TABLE public.users (id uuid PRIMARY KEY DEFAULT gen_random_uuid());
		CREATE SCHEMA capybaras`); err != nil {
		t.Fatal(err)
	}
	files, err := fs.Glob(New().Migrations(), "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	for _, f := range files {
		sql, err := fs.ReadFile(New().Migrations(), f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}
	return db
}

// A scripted match of three through the database: a dives and hides the Jaguar on top,
// b is eaten by it after c cancels b's Soneca with three Nem Vem, then c dives in the final
// duel and hides the last Jaguar on top, and a draws it.
func TestOutcomeThroughTheDatabase(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	g := New()
	var room string
	if err := db.QueryRow(ctx, `INSERT INTO rooms DEFAULT VALUES RETURNING id`).Scan(&room); err != nil {
		t.Fatal(err)
	}
	var seats []string
	for range 3 {
		var id string
		if err := db.QueryRow(ctx, `INSERT INTO users DEFAULT VALUES RETURNING id`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		seats = append(seats, id)
	}
	a, b, c := seats[0], seats[1], seats[2]
	noOutcome := func(when string) {
		t.Helper()
		if o, err := g.Outcome(ctx, db, room); err != nil || o != nil {
			t.Fatalf("%s: outcome %+v, %v", when, o, err)
		}
	}
	noOutcome("no match")

	s := &State{
		Players: seats,
		Hands: map[string][]Card{
			a: {{1, Dive}, {2, "orange"}},
			b: {{3, Nap}, {4, "dj"}},
			c: {{5, Dive}, {6, Nope}, {7, Nope}, {8, Nope}},
		},
		Deck:      []Card{{10, Jaguar}, {11, Jaguar}, {12, Peek}, {13, Swirl}},
		Discard:   []Card{},
		Out:       []string{},
		TurnsLeft: 1,
		Phase:     PhasePlay,
		Peeks:     map[string][]Card{},
	}
	state, _ := json.Marshal(s)
	if _, err := db.Exec(ctx, `INSERT INTO capybaras.matches (room_id, state) VALUES ($1, $2)`, room, state); err != nil {
		t.Fatal(err)
	}
	now := t0
	act := func(p, action string) {
		t.Helper()
		err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			return g.Act(ctx, tx, room, p, json.RawMessage(action), now)
		})
		if err != nil {
			t.Fatalf("%s %s: %v", p, action, err)
		}
		now = now.Add(time.Second)
	}
	act(a, `{"type":"draw"}`)
	act(a, `{"type":"hide","index":0}`)
	act(b, `{"type":"play","cards":[3]}`)
	act(c, `{"type":"nope"}`)
	act(c, `{"type":"nope"}`)
	act(c, `{"type":"nope"}`)
	now = now.Add(ReactWindow)
	act(a, `{"type":"resolve"}`)
	act(b, `{"type":"draw"}`)
	noOutcome("two capybaras left")
	act(c, `{"type":"draw"}`)
	act(c, `{"type":"hide","index":0}`)
	act(a, `{"type":"draw"}`)

	o, err := g.Outcome(ctx, db, room)
	if err != nil || o == nil {
		t.Fatalf("outcome %+v, %v", o, err)
	}
	if !o.Ranked || len(o.Results) != 3 {
		t.Fatalf("outcome %+v", o)
	}
	for i, want := range []struct {
		id    string
		place int
	}{{a, 2}, {b, 3}, {c, 1}} {
		r := o.Results[i]
		if r.UserID != want.id || r.Place != want.place || r.Won != (want.place == 1) {
			t.Errorf("result %d: %+v, want %s in place %d", i, r, want.id, want.place)
		}
	}
	if o.Summary != "A onça devorou 2 capivaras e 2 mergulhos salvaram a pele" {
		t.Errorf("summary %q", o.Summary)
	}
	want := map[string][]string{b: {"petisco-da-onca"}, c: {"nem-vem-que-nao-tem", "emboscada"}}
	if len(o.Earned) != len(want) {
		t.Errorf("earned %v, want %v", o.Earned, want)
	}
	for p, ids := range want {
		if !slices.Equal(o.Earned[p], ids) {
			t.Errorf("%s earned %v, want %v", p, o.Earned[p], ids)
		}
	}

	// Once the match is closed (the table plays again, or the host stops it), there's
	// no open match to sum up.
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return g.Stop(ctx, tx, room) }); err != nil {
		t.Fatal(err)
	}
	noOutcome("match closed")
}
