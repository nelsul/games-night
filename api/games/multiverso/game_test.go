package multiverso

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// testDB is a throwaway database with the game's schema, for the tests that need Postgres
// (TEST_DATABASE_URL, set in CI). The hub's rooms and users are stand-ins with only an id.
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
	name := fmt.Sprintf("gn_test_multiverso_%d", rand.Uint32())
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+name); err != nil {
		admin.Close()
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
	if _, err := db.Exec(ctx, `CREATE TABLE rooms (id uuid PRIMARY KEY); CREATE TABLE users (id uuid PRIMARY KEY); CREATE SCHEMA multiverso`); err != nil {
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

func TestOutcomeReadsTheOpenMatch(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	gm := New()
	const room = "00000000-0000-4000-8000-000000000001"
	if _, err := db.Exec(ctx, `INSERT INTO rooms (id) VALUES ($1)`, room); err != nil {
		t.Fatal(err)
	}
	if o, err := gm.Outcome(ctx, db, room); err != nil || o != nil {
		t.Fatalf("no match: %+v, %v", o, err)
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := gm.Start(ctx, tx, room, ids(2), nil, t0); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if o, err := gm.Outcome(ctx, db, room); err != nil || o != nil {
		t.Fatalf("a match still choosing decks: %+v, %v", o, err)
	}

	s := newGame(t, 2)
	s.Players[1].Hp = 1
	put(s, 0, "soldado")
	act(t, s, "a", Action{Type: "attack", From: 0, Player: 1, Target: -1}, env())
	state, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, `UPDATE multiverso.matches SET state = $2 WHERE room_id = $1 AND closed_at IS NULL`, room, state); err != nil {
		t.Fatal(err)
	}
	if over, err := gm.Over(ctx, db, room); err != nil || !over {
		t.Fatalf("over %v, %v", over, err)
	}
	o, err := gm.Outcome(ctx, db, room)
	if err != nil {
		t.Fatal(err)
	}
	if o == nil || len(o.Results) != 2 || !o.Results[0].Won || o.Results[1].Place != 2 || o.Summary == "" {
		t.Fatalf("outcome %+v", o)
	}

	tx, err = db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := gm.Stop(ctx, tx, room); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if o, err := gm.Outcome(ctx, db, room); err != nil || o != nil {
		t.Fatalf("a closed match is not the room's any more: %+v, %v", o, err)
	}
}
