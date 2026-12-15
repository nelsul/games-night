package castles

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
	name := fmt.Sprintf("gn_test_castles_%d", rand.Uint32())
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
		CREATE SCHEMA castles`); err != nil {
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

// Outcome and Glance read the room's open match: nothing before the end, then the
// places, the summary and the achievements; a closed match is no longer the room's.
func TestOutcomeAndGlanceThroughTheDatabase(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	g := New()
	var room string
	if err := db.QueryRow(ctx, `INSERT INTO rooms DEFAULT VALUES RETURNING id`).Scan(&room); err != nil {
		t.Fatal(err)
	}

	if o, err := g.Outcome(ctx, db, room); o != nil || err != nil {
		t.Fatalf("no match: %+v %v", o, err)
	}
	if gl, err := g.Glance(ctx, db, room); gl != nil || err != nil {
		t.Fatalf("no match: %+v %v", gl, err)
	}

	s := setup(t, 3, DefaultOptions())
	state, _ := json.Marshal(s)
	if _, err := db.Exec(ctx, `INSERT INTO castles.matches (room_id, state) VALUES ($1, $2)`, room, state); err != nil {
		t.Fatal(err)
	}
	if o, err := g.Outcome(ctx, db, room); o != nil || err != nil {
		t.Fatalf("still playing: %+v %v", o, err)
	}
	gl, err := g.Glance(ctx, db, room)
	if err != nil || gl == nil || gl.Waiting["p0"] != waitTurn {
		t.Fatalf("glance %+v %v", gl, err)
	}

	state, _ = json.Marshal(played(t))
	if _, err := db.Exec(ctx, `UPDATE castles.matches SET state = $2 WHERE room_id = $1`, room, state); err != nil {
		t.Fatal(err)
	}
	o, err := g.Outcome(ctx, db, room)
	if err != nil || o == nil || len(o.Results) != 3 || o.Results[0].Place != 1 || o.Results[1].Place != 3 || o.Results[2].Place != 2 {
		t.Fatalf("outcome %+v %v", o, err)
	}
	if o.Summary != "5 cartas caíram e 1 blefe foi desmascarado" || !slices.Contains(o.Earned["p0"], "cerco-certeiro") {
		t.Fatalf("summary %q earned %v", o.Summary, o.Earned)
	}

	tx, err := db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if err := g.Stop(ctx, tx, room); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if o, err := g.Outcome(ctx, db, room); o != nil || err != nil {
		t.Fatalf("closed match: %+v %v", o, err)
	}
}
