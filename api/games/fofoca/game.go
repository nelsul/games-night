package fofoca

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// UserMessage makes rule errors reach players as they are.
func (e *RuleError) UserMessage() string { return e.Msg }

func init() { games.Register(New()) }

// Game plugs Fofoca into the hub and keeps matches in the fofoca schema.
type Game struct{}

func New() *Game { return &Game{} }

func (*Game) Info() games.Info {
	return games.Info{ID: "fofoca", Name: "Fofoca", MinPlayers: MinPlayers, MaxPlayers: MaxPlayers, Available: true}
}

func (*Game) Migrations() fs.FS {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic(err)
	}
	return sub
}

// CheckOptions: Fofoca has no lobby settings yet; groups and Fontes are drawn at start.
func (*Game) CheckOptions(raw json.RawMessage) (json.RawMessage, error) {
	return json.RawMessage(`{}`), nil
}

func newRng() *rand.Rand { return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) }

func (*Game) Start(ctx context.Context, tx pgx.Tx, roomID string, players []string, options json.RawMessage, now time.Time) error {
	s, err := Setup(players, newRng(), now)
	if err != nil {
		return err
	}
	state, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE fofoca.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO fofoca.matches (room_id, state) VALUES ($1, $2)`, roomID, state)
	return err
}

func (*Game) Act(ctx context.Context, tx pgx.Tx, roomID, userID string, raw json.RawMessage, now time.Time) error {
	var a Action
	if err := json.Unmarshal(raw, &a); err != nil {
		return ruleErr("Ação inválida.")
	}
	m, err := load(ctx, tx, roomID)
	if err != nil {
		return err
	}
	if a.Type == "skip_turn" {
		if !games.IsHost(ctx, userID) {
			return ruleErr("Só o host pode pular a vez.")
		}
		err = SkipTurn(&m.state, userID, now.Sub(m.updated))
	} else {
		err = Apply(&m.state, userID, a)
	}
	if err != nil {
		return err
	}
	return m.save(ctx, tx, userID, a)
}

var errNoMatch = ruleErr("Não há partida nessa sala.")

type match struct {
	id      string
	version int
	updated time.Time // the last move, by anyone
	state   State
}

func load(ctx context.Context, tx pgx.Tx, roomID string) (*match, error) {
	var m match
	var state []byte
	err := tx.QueryRow(ctx, `SELECT id, version, updated_at, state FROM fofoca.matches WHERE room_id = $1 AND closed_at IS NULL FOR UPDATE`, roomID).
		Scan(&m.id, &m.version, &m.updated, &state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errNoMatch
	} else if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(state, &m.state); err != nil {
		return nil, fmt.Errorf("decode match %s: %w", m.id, err)
	}
	return &m, nil
}

func (m *match) save(ctx context.Context, tx pgx.Tx, userID string, a Action) error {
	next, err := json.Marshal(&m.state)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE fofoca.matches SET state = $2, version = version + 1, updated_at = now() WHERE id = $1`, m.id, next); err != nil {
		return err
	}
	action, _ := json.Marshal(a)
	_, err = tx.Exec(ctx, `INSERT INTO fofoca.actions (match_id, seq, user_id, action) VALUES ($1, $2, $3, $4)`, m.id, m.version+1, userID, action)
	return err
}

// current is the room's open match and when its last move was; nil when there is none.
func current(ctx context.Context, q games.Querier, roomID string) (*State, time.Time, error) {
	var state []byte
	var updated time.Time
	err := q.QueryRow(ctx, `SELECT state, updated_at FROM fofoca.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&state, &updated)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, updated, nil
	} else if err != nil {
		return nil, updated, err
	}
	var s State
	if err := json.Unmarshal(state, &s); err != nil {
		return nil, updated, err
	}
	return &s, updated, nil
}

func (*Game) View(ctx context.Context, q games.Querier, roomID, userID string) (any, error) {
	s, updated, err := current(ctx, q, roomID)
	if s == nil || err != nil {
		return nil, err
	}
	return ViewFor(s, userID, time.Since(updated)), nil
}

func (*Game) Over(ctx context.Context, q games.Querier, roomID string) (bool, error) {
	var over bool
	err := q.QueryRow(ctx, `SELECT state->>'phase' = 'over' FROM fofoca.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&over)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return over, err
}

func (*Game) Stop(ctx context.Context, tx pgx.Tx, roomID string) error {
	_, err := tx.Exec(ctx, `UPDATE fofoca.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID)
	return err
}

var (
	_ games.Resulter = (*Game)(nil)
	_ games.Achiever = (*Game)(nil)
)

// Outcome is how the room's open match ended; nil while it's still going or when there is
// none. The hub calls it as soon as Over reports true, before the match is closed.
func (*Game) Outcome(ctx context.Context, q games.Querier, roomID string) (*games.Outcome, error) {
	s, _, err := current(ctx, q, roomID)
	if s == nil || err != nil {
		return nil, err
	}
	return OutcomeOf(s), nil
}

// Achievements is Fofoca's own achievements; results.go has their rules.
func (*Game) Achievements() []games.Achievement { return slices.Clone(achievements) }
