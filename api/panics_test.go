package main

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// brokenGame is a real game whose code panics everywhere the hub calls it in the background.
type brokenGame struct {
	games.Engine
	job      *games.Job // what NextJob hands out; nil panics
	finished *error     // what FinishJob was told
}

func (brokenGame) View(context.Context, games.Querier, string, string) (any, error) { panic("view") }

func (brokenGame) Glance(context.Context, games.Querier, string) (*games.Glance, error) {
	panic("glance")
}

func (brokenGame) BotStep(context.Context, pgx.Tx, string, []string, time.Time) (bool, error) {
	var hands map[string][]int
	hands["bot"] = nil // a real one: writing to a nil map
	return true, nil
}

func (g brokenGame) NextJob(context.Context, games.Querier, string) (*games.Job, error) {
	if g.job == nil {
		panic("next job")
	}
	return g.job, nil
}

func (g brokenGame) FinishJob(_ context.Context, _ pgx.Tx, _ string, _ *games.Job, _ []byte, runErr error, _ time.Time) error {
	if g.finished == nil {
		panic("finish job")
	}
	*g.finished = runErr
	return nil
}

// A game that panics while the hub sends views, plays bots, runs jobs or looks for turns loses
// that call and nothing else: the server stays up and the other rooms don't notice.
func TestGamePanicStaysInTheGame(t *testing.T) {
	pt := newPushTest(t)
	_, broken := pt.playing("capybaras", "ana", "bia")
	_, fine := pt.playing("manaux", "caio", "duda")
	real := pt.app.engines
	game := brokenGame{}
	pt.app.engines = func(id string) (games.Engine, bool) {
		e, ok := real(id)
		if ok && id == "capybaras" {
			game.Engine = e
			return game, true
		}
		return e, ok
	}
	pt.exec(`INSERT INTO room_players (room_id, user_id) SELECT $1, id FROM users WHERE is_bot ORDER BY created_at LIMIT 1`, broken)

	sent := func(room, who string) RoomView {
		t.Helper()
		c := &client{userID: pt.ids[who], send: make(chan []byte, 16), kicked: make(chan struct{})}
		pt.app.hub.add(room, c)
		defer pt.app.hub.remove(room, c)
		pt.app.broadcastRoom(room)
		var msg struct {
			Room RoomView `json:"room"`
		}
		if err := json.Unmarshal(<-c.send, &msg); err != nil {
			t.Fatal(err)
		}
		return msg.Room
	}
	if v := sent(broken, "ana"); v.Match != nil || v.Status != "playing" || len(v.Players) != 3 {
		t.Fatalf("the broken game's room: %+v", v)
	}
	if v := sent(fine, "caio"); v.Match == nil {
		t.Fatal("the other room lost its match")
	}
	if err := pt.app.watchRoom(context.Background(), broken, pt.clock.now()); err == nil || !strings.Contains(err.Error(), "game capybaras panicked: glance") {
		t.Fatalf("the glance: %v", err)
	}
	if acted, _, err := pt.app.botStep(broken); acted || err == nil || !strings.Contains(err.Error(), "nil map") || !strings.Contains(err.Error(), "BotStep") {
		t.Fatalf("the bot: %v, %v (the error should carry the stack)", acted, err)
	}
	if did, err := pt.app.workStep(broken); did || err == nil {
		t.Fatalf("the next job: %v, %v", did, err)
	}

	// The slow part of a job runs outside asGame. The game hears of it as a failed job.
	var told error
	game.job, game.finished = &games.Job{Key: "x", Run: func(context.Context) ([]byte, error) { panic("run") }}, &told
	if did, err := pt.app.workStep(broken); !did || err != nil || told == nil || told.Error() != "the job panicked" {
		t.Fatalf("the job: %v, %v, the game heard %v", did, err, told)
	}
	game.finished = nil
	if _, err := pt.app.workStep(broken); err == nil {
		t.Fatal("a panic applying a job went unnoticed")
	}
}

// What a game wrote before it panicked is rolled back, and the connection goes back to the
// pool as the hub, not as the game.
func TestGamePanicRollsBack(t *testing.T) {
	pt := newPushTest(t)
	_, room := pt.playing("capybaras", "ana", "bia")
	ctx := context.Background()
	e, _ := findEngine("capybaras")
	err := pgx.BeginFunc(ctx, pt.app.db, func(tx pgx.Tx) error {
		return asGame(ctx, tx, e, func() error {
			if err := e.Stop(ctx, tx, room); err != nil {
				return err
			}
			var s *games.Outcome
			_ = s.Results
			return nil
		})
	})
	if err == nil || !errors.As(err, new(*gamePanic)) || !strings.Contains(err.Error(), "nil pointer") {
		t.Fatalf("the panic came back as %v", err)
	}
	if v, err := pt.app.gameView(ctx, e, room, pt.ids["ana"]); err != nil || v == nil {
		t.Fatalf("the match was not rolled back: %v, %v", v, err)
	}
	for range 5 {
		var same bool
		if err := pt.app.db.QueryRow(ctx, `SELECT current_user = session_user`).Scan(&same); err != nil || !same {
			t.Fatalf("a connection still runs as the game: %v", err)
		}
	}
}
