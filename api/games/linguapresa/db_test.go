package linguapresa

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
	"github.com/nelsul/games-night/api/games"
)

// testDB is a fresh, throwaway database with the game's migrations applied, on the Postgres
// in TEST_DATABASE_URL (set in CI). The hub's rooms and users are stand-ins with just an id,
// which is all the game's tables point at. (api/isolation_test.go runs the real thing, under
// the game's own role.)
func testDB(t *testing.T) *pgx.Conn {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	name := fmt.Sprintf("gn_linguapresa_test_%d", rand.Uint32())
	if _, err := admin.Exec(ctx, `CREATE DATABASE `+name); err != nil {
		t.Fatal(err)
	}
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.Database = name
	db, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx := context.Background()
		db.Close(ctx)
		_, _ = admin.Exec(ctx, `DROP DATABASE `+name+` WITH (FORCE)`)
		admin.Close(ctx)
	})
	for _, sql := range []string{
		`CREATE TABLE public.users (id uuid PRIMARY KEY DEFAULT gen_random_uuid())`,
		`CREATE TABLE public.rooms (id uuid PRIMARY KEY DEFAULT gen_random_uuid())`,
		`CREATE SCHEMA linguapresa`,
	} {
		if _, err := db.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	migrations := New().Migrations()
	names, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(names)
	for _, n := range names {
		sql, err := fs.ReadFile(migrations, n)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(ctx, string(sql)); err != nil {
			t.Fatalf("%s: %v", n, err)
		}
	}
	return db
}

// A whole match through Start and Act, and its Outcome read back from the database.
func TestOutcomeFromTheDatabase(t *testing.T) {
	db := testDB(t)
	g := New()
	var players []string
	for range 4 {
		var id string
		if err := db.QueryRow(context.Background(), `INSERT INTO public.users DEFAULT VALUES RETURNING id`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		players = append(players, id)
	}
	var room string
	if err := db.QueryRow(context.Background(), `INSERT INTO public.rooms DEFAULT VALUES RETURNING id`).Scan(&room); err != nil {
		t.Fatal(err)
	}
	ctx := games.WithHost(context.Background(), players[0])
	outcome := func() *games.Outcome {
		t.Helper()
		o, err := g.Outcome(ctx, db, room)
		if err != nil {
			t.Fatal(err)
		}
		return o
	}
	inTx := func(fn func(tx pgx.Tx) error) {
		t.Helper()
		if err := pgx.BeginFunc(ctx, db, fn); err != nil {
			t.Fatal(err)
		}
	}
	at := t0
	act := func(user string, a Action) {
		t.Helper()
		raw, _ := json.Marshal(a)
		inTx(func(tx pgx.Tx) error { return g.Act(ctx, tx, room, user, raw, at) })
	}
	state := func() State {
		t.Helper()
		var raw []byte
		if err := db.QueryRow(ctx, `SELECT state FROM linguapresa.matches WHERE room_id = $1 AND closed_at IS NULL`, room).Scan(&raw); err != nil {
			t.Fatal(err)
		}
		var s State
		if err := json.Unmarshal(raw, &s); err != nil {
			t.Fatal(err)
		}
		return s
	}

	if o := outcome(); o != nil {
		t.Fatalf("outcome with no match: %+v", o)
	}
	inTx(func(tx pgx.Tx) error { return g.Start(ctx, tx, room, players, json.RawMessage(`{}`), t0) })
	if o := outcome(); o != nil {
		t.Fatalf("outcome of a match that just started: %+v", o)
	}
	teams := state().Teams
	a0, a1 := teams[0].Players[0], teams[0].Players[1]
	b0, b1 := teams[1].Players[0], teams[1].Players[1]
	turn := func(hits int, buzzers ...string) {
		t.Helper()
		s := state()
		n := s.Narrator()
		act(n, Action{Type: "start"})
		at = at.Add(ReadTime + time.Second)
		for range hits {
			act(n, Action{Type: "hit", Seq: state().CardSeq})
			at = at.Add(time.Second)
		}
		for _, b := range buzzers {
			act(b, Action{Type: "buzz", Seq: state().CardSeq})
			at = at.Add(BuzzCooldown)
		}
		act(n, Action{Type: "finish"})
	}
	next := func() {
		t.Helper()
		act(players[1], Action{Type: "next"})
		at = at.Add(time.Minute)
	}
	turn(3) // Rosa (a0): 3 x 0
	next()
	turn(0, a1)                                               // Dourado (b0): 3 x -1
	act(players[0], Action{Type: "score", Team: 0, Delta: 1}) // the host fixes Rosa's score: 4 x -1
	next()
	turn(2) // Rosa (a1): 6 x -1
	next()
	turn(1) // Dourado (b1): 6 x 0
	if o := outcome(); o != nil {
		t.Fatalf("outcome before the last turn is closed: %+v", o)
	}
	next()

	o := outcome()
	if o == nil {
		t.Fatal("no outcome for a finished match")
	}
	if !o.Ranked || o.Summary != "Time Rosa venceu por 6 a 0" {
		t.Errorf("ranked %v, summary %q", o.Ranked, o.Summary)
	}
	for i, r := range o.Results {
		if r.UserID != players[i] {
			t.Fatalf("result %d is %s, want %s: results go in seat order", i, r.UserID, players[i])
		}
		rosa := slices.Contains(teams[0].Players, r.UserID)
		want := games.Result{UserID: r.UserID, Place: 2, Team: "Time Dourado"}
		var score int64
		if rosa {
			want.Place, want.Won, want.Team, score = 1, true, "Time Rosa", 6
		}
		if r.Place != want.Place || r.Won != want.Won || r.Team != want.Team || r.Score == nil || *r.Score != score {
			t.Errorf("%s: %+v (score %v), want %+v and score %d", r.UserID, r, r.Score, want, score)
		}
	}
	wantEarned := map[string][]string{
		a0: {achRout},
		a1: {achRout},
		b0: {achTongueTied},
	}
	if len(o.Earned) != len(wantEarned) {
		t.Errorf("earned %v, want %v", o.Earned, wantEarned)
	}
	for u, ids := range wantEarned {
		if !slices.Equal(o.Earned[u], ids) {
			t.Errorf("%s earned %v, want %v (b1 %s earned %v)", u, o.Earned[u], ids, b1, o.Earned[b1])
		}
	}

	// The table plays again: the finished match is closed, and has no outcome any more.
	inTx(func(tx pgx.Tx) error { return g.Stop(ctx, tx, room) })
	if o := outcome(); o != nil {
		t.Fatalf("outcome after the match was closed: %+v", o)
	}
}

// newRoom is a room with people in it, and a match that started at t0.
func newRoom(t *testing.T, db *pgx.Conn, n int) (room string, players []string) {
	t.Helper()
	ctx := context.Background()
	for range n {
		var id string
		if err := db.QueryRow(ctx, `INSERT INTO public.users DEFAULT VALUES RETURNING id`).Scan(&id); err != nil {
			t.Fatal(err)
		}
		players = append(players, id)
	}
	if err := db.QueryRow(ctx, `INSERT INTO public.rooms DEFAULT VALUES RETURNING id`).Scan(&room); err != nil {
		t.Fatal(err)
	}
	if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		return New().Start(ctx, tx, room, players, json.RawMessage(`{}`), t0)
	}); err != nil {
		t.Fatal(err)
	}
	return room, players
}

func stateOf(t *testing.T, db *pgx.Conn, room string) State {
	t.Helper()
	var raw []byte
	if err := db.QueryRow(context.Background(), `SELECT state FROM linguapresa.matches WHERE room_id = $1 AND closed_at IS NULL`, room).Scan(&raw); err != nil {
		t.Fatal(err)
	}
	var s State
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestOnlyTheHostSkipsAStalledTurn(t *testing.T) {
	db := testDB(t)
	room, players := newRoom(t, db, 4)
	host := players[0]
	skip := func(user string, at time.Time) error {
		ctx := games.WithHost(context.Background(), host)
		return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			return New().Act(ctx, tx, room, user, json.RawMessage(`{"type":"skip_turn"}`), at)
		})
	}
	if err := skip(host, t0.Add(SkipAfter-time.Second)); err == nil {
		t.Fatal("too early")
	}
	if err := skip(players[1], t0.Add(SkipAfter)); err == nil {
		t.Fatal("not the host")
	}
	if s := stateOf(t, db, room); s.Turn != 0 {
		t.Fatalf("turn %d after refused skips", s.Turn)
	}
	if err := skip(host, t0.Add(SkipAfter)); err != nil {
		t.Fatal(err)
	}
	if s := stateOf(t, db, room); s.Turn != 1 || s.Phase != PhaseReady {
		t.Fatalf("turn %d phase %s", s.Turn, s.Phase)
	}
}

// The match's row is locked while a bot moves, so a bot never waits inside its step: it asks
// the hub to wait.
func TestBotsNeverWaitWithTheMatchLocked(t *testing.T) {
	db := testDB(t)
	room, bots := newRoom(t, db, 4)
	ctx := context.Background()
	step := func(at time.Time) (acted bool, pause time.Duration) {
		t.Helper()
		began := time.Now()
		if err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			var err error
			acted, pause, err = New().BotStepPaced(ctx, tx, room, bots, at)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if took := time.Since(began); took > time.Second {
			t.Fatalf("the step held the match for %v", took)
		}
		return acted, pause
	}
	// The announcement is still up: come back later.
	if acted, pause := step(t0.Add(time.Second)); !acted || pause != readyPause-hubPause-time.Second {
		t.Fatalf("acted %v pause %v before the start", acted, pause)
	}
	if s := stateOf(t, db, room); s.Phase != PhaseReady {
		t.Fatalf("phase %s: the bot started too early", s.Phase)
	}
	at := t0.Add(readyPause)
	if acted, pause := step(at); !acted || pause != showCard {
		t.Fatalf("acted %v pause %v at the start", acted, pause)
	}
	if s := stateOf(t, db, room); s.Phase != PhaseTurn {
		t.Fatalf("phase %s after the bot started", s.Phase)
	}
	for i := 0; stateOf(t, db, room).Phase == PhaseTurn; i++ {
		if acted, _ := step(at); !acted || i > MaxSkips {
			t.Fatalf("the bot's turn never ends (acted %v)", acted)
		}
	}
	if acted, _ := step(at); acted {
		t.Fatal("a person moves the table on, not a bot")
	}
}
