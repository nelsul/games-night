package main

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// Some games wait on slow work done away from the database, like asking a language model
// what happens next (games.Worker). After a start, an action or a reconnect the hub asks
// the room's game for its next job, runs it with no transaction open, hands the result
// back and updates the screens. Like the bots, one loop per room.

// maxJobsPerWake stops a game that hands out job after job from keeping a loop busy
// forever; the next action or reconnect starts a new round.
const maxJobsPerWake = 12

type workRunner struct {
	mu      sync.Mutex
	running map[string]bool // room id → a loop is running jobs
	again   map[string]bool // room id → something changed while it ran
}

func newWorkRunner() *workRunner {
	return &workRunner{running: map[string]bool{}, again: map[string]bool{}}
}

// wakeWorker lets the room's game hand out work again. It returns at once; the jobs run in
// the background.
func (a *App) wakeWorker(roomID string) {
	a.work.mu.Lock()
	defer a.work.mu.Unlock()
	if a.work.running[roomID] {
		a.work.again[roomID] = true
		return
	}
	a.work.running[roomID] = true
	go a.runWork(roomID)
}

func (a *App) runWork(roomID string) {
	for n := 0; ; {
		did := false
		if n < maxJobsPerWake {
			var err error
			did, err = a.workStep(roomID)
			if err != nil {
				a.log.Error("game job", "room", roomID, "err", err)
			}
		}
		if did {
			n++
			a.broadcastRoom(roomID)
			continue
		}
		a.work.mu.Lock()
		if a.work.again[roomID] {
			a.work.again[roomID] = false
			a.work.mu.Unlock()
			n = 0
			continue
		}
		delete(a.work.running, roomID)
		a.work.mu.Unlock()
		return
	}
}

// workStep runs the room's next job, if its game has one, and says whether it did.
func (a *App) workStep(roomID string) (bool, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var gameID, status string
	if err := a.db.QueryRow(ctx, `SELECT game, status FROM rooms WHERE id = $1`, roomID).Scan(&gameID, &status); err != nil {
		return false, err
	}
	e, ok := a.engine(gameID)
	w, isWorker := e.(games.Worker)
	if !ok || !isWorker || status != "playing" {
		return false, nil
	}
	var job *games.Job
	err := pgx.BeginTxFunc(ctx, a.db, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		return asGame(ctx, tx, e, func() error {
			var err error
			job, err = w.NextJob(ctx, tx, roomID)
			return err
		})
	})
	if err != nil || job == nil || job.Run == nil {
		return false, err
	}

	// The slow part: no transaction, no database.
	runCtx, stopRun := context.WithTimeout(context.Background(), games.MaxJobTime)
	var result []byte
	runErr := guard(gameID, func() (err error) {
		result, err = job.Run(runCtx)
		return err
	})
	// The game hears that the job failed; the stack stays in the log.
	if p := (*gamePanic)(nil); errors.As(runErr, &p) {
		a.log.Error("game job", "room", roomID, "err", p)
		runErr = errors.New("the job panicked")
	}
	stopRun()

	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		if err := asGame(ctx, tx, e, func() error {
			return w.FinishJob(ctx, tx, roomID, job, result, runErr, time.Now())
		}); err != nil {
			return err
		}
		// A finished job moves the match on, like a player's action.
		_, err := markIfOver(ctx, tx, e, roomID, true)
		return err
	})
	return true, err
}

// wakeAllWorkers runs at startup: matches that were waiting on a job when the server
// restarted (every deploy restarts it) carry on without anyone having to reconnect.
func (a *App) wakeAllWorkers(ctx context.Context) {
	rows, err := a.db.Query(ctx, `SELECT id::text, game FROM rooms WHERE status = 'playing'`)
	if err != nil {
		a.log.Error("wake workers", "err", err)
		return
	}
	type room struct{ id, game string }
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (room, error) {
		var x room
		return x, r.Scan(&x.id, &x.game)
	})
	if err != nil {
		a.log.Error("wake workers", "err", err)
		return
	}
	for _, r := range list {
		if e, ok := findEngine(r.game); ok {
			if _, isWorker := e.(games.Worker); isWorker {
				a.wakeWorker(r.id)
			}
		}
	}
}
