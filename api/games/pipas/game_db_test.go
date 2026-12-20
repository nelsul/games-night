package pipas

import (
	"context"
	"encoding/json"
	"errors"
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
	name := fmt.Sprintf("gn_test_pipas_%d", rand.Uint32())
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
		CREATE SCHEMA pipas`); err != nil {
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

// A whole match the way the hub runs it: start, a player's action, bots to the end, the
// outcome, and the room free for another.
func TestAMatchThroughTheDatabase(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	g := New()
	var room string
	if err := db.QueryRow(ctx, `INSERT INTO rooms DEFAULT VALUES RETURNING id`).Scan(&room); err != nil {
		t.Fatal(err)
	}
	people := make([]string, 3)
	for i := range people {
		if err := db.QueryRow(ctx, `INSERT INTO users DEFAULT VALUES RETURNING id`).Scan(&people[i]); err != nil {
			t.Fatal(err)
		}
	}
	inTx := func(do func(pgx.Tx) error) error {
		return pgx.BeginFunc(ctx, db, do)
	}

	if v, err := g.View(ctx, db, room, people[0]); v != nil || err != nil {
		t.Fatalf("no match yet: %v %v", v, err)
	}
	if o, err := g.Outcome(ctx, db, room); o != nil || err != nil {
		t.Fatalf("no match yet: %v %v", o, err)
	}
	if gl, err := g.Glance(ctx, db, room); gl != nil || err != nil {
		t.Fatalf("no match yet: %v %v", gl, err)
	}
	if over, err := g.Over(ctx, db, room); over || err != nil {
		t.Fatalf("no match yet: %v %v", over, err)
	}

	options, err := g.CheckOptions(json.RawMessage(`{"takeoff":30,"flight":false}`))
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	if err := inTx(func(tx pgx.Tx) error { return g.Start(ctx, tx, room, people, options, now) }); err != nil {
		t.Fatal(err)
	}
	raw, err := g.View(ctx, db, room, people[0])
	if err != nil {
		t.Fatal(err)
	}
	v := raw.(View)
	// What the host left out keeps its default.
	if v.Options.Takeoff != 30 || v.Options.Flight || !v.Options.Varal || len(v.Me.Hand) != 13 || v.ID == "" {
		t.Fatalf("%+v", v)
	}

	// The player whose turn it is draws; the others can't.
	for _, p := range people {
		err := inTx(func(tx pgx.Tx) error { return g.Act(ctx, tx, room, p, json.RawMessage(`{"type":"draw"}`), now) })
		var rule *RuleError
		if p == v.Turn && err != nil || p != v.Turn && err != nil && !errors.As(err, &rule) {
			t.Fatalf("%s: %v", p, err)
		}
		if p == v.Turn {
			break
		}
	}
	for steps := 0; ; steps++ {
		var acted bool
		var pause time.Duration
		if err := inTx(func(tx pgx.Tx) (err error) {
			acted, pause, err = g.BotStepPaced(ctx, tx, room, people, now)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if pause > 10*time.Second || steps > 1500 {
			t.Fatalf("step %d paused %v", steps, pause)
		}
		if !acted {
			break
		}
	}
	if over, err := g.Over(ctx, db, room); !over || err != nil {
		t.Fatalf("the bots stopped before the end: %v", err)
	}
	o, err := g.Outcome(ctx, db, room)
	if err != nil || o == nil || len(o.Results) != 3 || o.Summary == "" {
		t.Fatalf("%+v %v", o, err)
	}
	var winner string
	var version, actions int
	if err := db.QueryRow(ctx, `SELECT m.winner, m.version, (SELECT count(*) FROM pipas.actions a WHERE a.match_id = m.id) FROM pipas.matches m`).
		Scan(&winner, &version, &actions); err != nil {
		t.Fatal(err)
	}
	if i := slices.Index(people, winner); i < 0 || !o.Results[i].Won || version != actions || version < 4 {
		t.Fatalf("winner %s, version %d, %d actions, %+v", winner, version, actions, o.Results)
	}

	// A rematch is another match, and the screens can tell.
	if err := inTx(func(tx pgx.Tx) error { return g.Start(ctx, tx, room, people, options, now) }); err != nil {
		t.Fatal(err)
	}
	if next, err := g.View(ctx, db, room, people[0]); err != nil || next.(View).ID == v.ID || next.(View).Phase != PhaseTurn {
		t.Fatalf("the rematch: %+v %v", next, err)
	}
	if err := inTx(func(tx pgx.Tx) error { return g.Stop(ctx, tx, room) }); err != nil {
		t.Fatal(err)
	}
	if v, err := g.View(ctx, db, room, people[0]); v != nil || err != nil {
		t.Fatalf("closed: %v %v", v, err)
	}
}

func TestCheckOptions(t *testing.T) {
	for _, bad := range []string{`{"takeoff":7}`, `{"start_tiles":40}`, `{"turn_seconds":5}`, `[]`, `"x"`} {
		if out, err := New().CheckOptions(json.RawMessage(bad)); err == nil {
			t.Errorf("%s became %s", bad, out)
		}
	}
	out, err := New().CheckOptions(nil)
	if err != nil {
		t.Fatal(err)
	}
	var o Options
	if err := json.Unmarshal(out, &o); err != nil || o != DefaultOptions() {
		t.Fatalf("%s %v", out, err)
	}
}
