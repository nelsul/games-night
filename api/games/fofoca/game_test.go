package fofoca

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
	"github.com/nelsul/games-night/api/games"
)

// testDB is a throwaway database (TEST_DATABASE_URL, as in CI) with stand-ins for the
// hub's rooms and users and Fofoca's migrations applied.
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
	name := fmt.Sprintf("gn_test_fofoca_%d", rand.Uint32())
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
	if _, err := db.Exec(ctx, `
		CREATE TABLE public.rooms (id uuid PRIMARY KEY DEFAULT gen_random_uuid());
		CREATE TABLE public.users (id uuid PRIMARY KEY DEFAULT gen_random_uuid());
		CREATE SCHEMA fofoca;`); err != nil {
		t.Fatal(err)
	}
	migrations := New().Migrations()
	files, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	for _, f := range files {
		sql, err := fs.ReadFile(migrations, f)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("%s: %v", f, err)
		}
	}
	return db
}

func TestOnlyTheHostSkipsAStalledTurn(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	g := New()
	var room string
	if err := db.QueryRow(ctx, `INSERT INTO public.rooms DEFAULT VALUES RETURNING id::text`).Scan(&room); err != nil {
		t.Fatal(err)
	}
	var people []string
	for range 4 {
		var id string
		if err := db.QueryRow(ctx, `INSERT INTO public.users DEFAULT VALUES RETURNING id::text`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		people = append(people, id)
	}
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { return g.Start(ctx, tx, room, people, nil, t0) }); err != nil {
		t.Fatal(err)
	}
	host := people[0]
	skip := func(p string) error {
		ctx := games.WithHost(ctx, host)
		return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			return g.Act(ctx, tx, room, p, json.RawMessage(`{"type":"skip_turn"}`), time.Now())
		})
	}
	view := func() View {
		t.Helper()
		v, err := g.View(ctx, db, room, host)
		if err != nil {
			t.Fatal(err)
		}
		return v.(View)
	}
	turn := view().Turn
	if err := skip(host); err == nil || view().Turn != turn {
		t.Fatalf("too early: %v", err)
	}
	if _, err := db.Exec(ctx, `UPDATE fofoca.matches SET updated_at = now() - interval '2 minutes'`); err != nil {
		t.Fatal(err)
	}
	if idle := view().Idle; idle < 119 || idle > 180 {
		t.Fatalf("idle %d", idle)
	}
	if err := skip(people[1]); err == nil || view().Turn != turn {
		t.Fatalf("not the host: %v", err)
	}
	if err := skip(host); err != nil {
		t.Fatal(err)
	}
	if v := view(); v.Turn != 1-turn || v.Idle > 5 {
		t.Fatalf("turn %d idle %d", v.Turn, v.Idle)
	}
	// The wait starts over: a second tap doesn't skip the other group too.
	if err := skip(host); err == nil || view().Turn != 1-turn {
		t.Fatalf("twice: %v", err)
	}
}

func TestOutcomeFromTheDatabase(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	g := New()

	var room string
	if err := db.QueryRow(ctx, `INSERT INTO public.rooms DEFAULT VALUES RETURNING id::text`).Scan(&room); err != nil {
		t.Fatal(err)
	}
	var people []string
	for range 4 {
		var id string
		if err := db.QueryRow(ctx, `INSERT INTO public.users DEFAULT VALUES RETURNING id::text`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		people = append(people, id)
	}
	outcome := func(when string) *games.Outcome {
		t.Helper()
		o, err := g.Outcome(ctx, db, room)
		if err != nil {
			t.Fatalf("%s: %v", when, err)
		}
		return o
	}
	inTx := func(f func(tx pgx.Tx) error) {
		t.Helper()
		if err := pgx.BeginFunc(ctx, db, f); err != nil {
			t.Fatal(err)
		}
	}
	act := func(p string, a Action) {
		t.Helper()
		raw, _ := json.Marshal(a)
		inTx(func(tx pgx.Tx) error { return g.Act(ctx, tx, room, p, raw, t0) })
	}

	if o := outcome("no match"); o != nil {
		t.Fatalf("no match: %+v", o)
	}
	inTx(func(tx pgx.Tx) error { return g.Start(ctx, tx, room, people, nil, t0) })
	if o := outcome("just started"); o != nil {
		t.Fatalf("just started: %+v", o)
	}

	// The starting group's vizinho opens all its windows on one clue.
	var s State
	var raw []byte
	if err := db.QueryRow(ctx, `SELECT state FROM fofoca.matches WHERE room_id = $1`, room).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	team := s.Turn
	act(fonte(&s, team), Action{Type: "clue", Word: "zzqx", Number: MaxNumber})
	for i, w := range s.Windows {
		if w.Owner != TeamOwner(team) {
			continue
		}
		if o := outcome("playing"); o != nil {
			t.Fatalf("playing: %+v", o)
		}
		act(vizinho(&s, team), Action{Type: "open", Window: i})
	}
	if over, err := g.Over(ctx, db, room); err != nil || !over {
		t.Fatalf("over %v, %v", over, err)
	}

	o := outcome("over")
	if o == nil || !o.Ranked {
		t.Fatalf("over: %+v", o)
	}
	for i, r := range o.Results {
		won := s.TeamOf(people[i]) == team
		if r.UserID != people[i] || r.Won != won || r.Team != TeamNames[s.TeamOf(people[i])] {
			t.Errorf("result %d: %+v", i, r)
		}
	}
	want := fmt.Sprintf("A %s achou todos os seus vizinhos; faltavam 8 para a %s", TeamNames[team], TeamNames[1-team])
	if o.Summary != want {
		t.Errorf("summary %q, want %q", o.Summary, want)
	}
	if !slices.Contains(o.Earned[vizinho(&s, team)], achChaveDeOuro) || !slices.Contains(o.Earned[fonte(&s, team)], achFofocaCerteira) {
		t.Errorf("earned %v", o.Earned)
	}

	// Once the table plays again (or the host stops), the match is closed: no outcome.
	inTx(func(tx pgx.Tx) error { return g.Stop(ctx, tx, room) })
	if o := outcome("stopped"); o != nil {
		t.Fatalf("stopped: %+v", o)
	}
}
