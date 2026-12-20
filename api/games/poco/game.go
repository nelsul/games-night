package poco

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

// Fundo do Poço tells the hub how a run ended and what a lock screen may show, and has
// achievements of its own. It has no bots: its one seat is the person playing.
var (
	_ games.Resulter = (*Game)(nil)
	_ games.Achiever = (*Game)(nil)
	_ games.Glancer  = (*Game)(nil)
)

// Game plugs Fundo do Poço into the hub and keeps runs in the poco schema.
type Game struct{}

func New() *Game { return &Game{} }

func (*Game) Info() games.Info {
	return games.Info{ID: "poco", Name: "Fundo do Poço", MinPlayers: MinPlayers, MaxPlayers: MaxPlayers, Available: true}
}

func (*Game) Migrations() fs.FS {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic(err)
	}
	return sub
}

func parseOptions(raw json.RawMessage) (Options, error) {
	var o Options
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &o); err != nil {
			return o, ruleErr("Opções inválidas.")
		}
	}
	return o, nil
}

func (*Game) CheckOptions(raw json.RawMessage) (json.RawMessage, error) {
	o, err := parseOptions(raw)
	if err != nil {
		return nil, err
	}
	return json.Marshal(o)
}

func newRng() *rand.Rand { return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) }

func (*Game) Start(ctx context.Context, tx pgx.Tx, roomID string, players []string, options json.RawMessage, now time.Time) error {
	o, err := parseOptions(options)
	if err != nil {
		return err
	}
	s, err := Setup(players, o, newRng(), now)
	if err != nil {
		return err
	}
	state, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE poco.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO poco.matches (room_id, state) VALUES ($1, $2)`, roomID, state)
	return err
}

var errNoMatch = ruleErr("Não há partida nessa sala.")

func (*Game) Act(ctx context.Context, tx pgx.Tx, roomID, userID string, raw json.RawMessage, _ time.Time) error {
	var a Action
	if err := json.Unmarshal(raw, &a); err != nil {
		return ruleErr("Ação inválida.")
	}
	var id string
	var state []byte
	err := tx.QueryRow(ctx, `SELECT id, state FROM poco.matches WHERE room_id = $1 AND closed_at IS NULL FOR UPDATE`, roomID).Scan(&id, &state)
	if errors.Is(err, pgx.ErrNoRows) {
		return errNoMatch
	} else if err != nil {
		return err
	}
	var s State
	if err := json.Unmarshal(state, &s); err != nil {
		return fmt.Errorf("decode match %s: %w", id, err)
	}
	if err := Apply(&s, userID, a, newRng()); err != nil {
		return err
	}
	next, err := json.Marshal(&s)
	if err != nil {
		return err
	}
	var score *int
	if s.Phase == PhaseOver {
		score = &s.Score
	}
	_, err = tx.Exec(ctx, `UPDATE poco.matches SET state = $2, version = version + 1, score = $3, updated_at = now() WHERE id = $1`, id, next, score)
	return err
}

// current reads the room's open run without locking it; nil when there is none.
func current(ctx context.Context, q games.Querier, roomID string) (*State, error) {
	var state []byte
	err := q.QueryRow(ctx, `SELECT state FROM poco.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(state, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// View is the run. A room has one seat, so whoever asks is its player.
func (*Game) View(ctx context.Context, q games.Querier, roomID, _ string) (any, error) {
	s, err := current(ctx, q, roomID)
	if s == nil || err != nil {
		return nil, err
	}
	return ViewOf(s), nil
}

// Outcome is how the room's open run ended; nil when there is none or it isn't over.
func (*Game) Outcome(ctx context.Context, q games.Querier, roomID string) (*games.Outcome, error) {
	s, err := current(ctx, q, roomID)
	if s == nil || err != nil {
		return nil, err
	}
	return s.Outcome(), nil
}

// Glance is the room's open run for a lock screen; nil when there is none.
func (*Game) Glance(ctx context.Context, q games.Querier, roomID string) (*games.Glance, error) {
	s, err := current(ctx, q, roomID)
	if s == nil || err != nil {
		return nil, err
	}
	return s.Glance(), nil
}

// Achievements are the game's own; see achievements in results.go.
func (*Game) Achievements() []games.Achievement { return slices.Clone(achievements) }

func (*Game) Over(ctx context.Context, q games.Querier, roomID string) (bool, error) {
	var over bool
	err := q.QueryRow(ctx, `SELECT state->>'phase' = 'over' FROM poco.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&over)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return over, err
}

func (*Game) Stop(ctx context.Context, tx pgx.Tx, roomID string) error {
	_, err := tx.Exec(ctx, `UPDATE poco.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID)
	return err
}
