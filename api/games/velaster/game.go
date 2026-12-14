package velaster

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func init() { games.Register(New()) }

// Game plugs Vel Aster into the hub. The game master's turns run as background jobs
// (games.Worker), so a slow model never holds the database.
type Game struct{}

func New() *Game { return &Game{} }

func (*Game) Info() games.Info {
	return games.Info{ID: "velaster", Name: "Vel Aster", MinPlayers: MinPlayers, MaxPlayers: MaxPlayers, Available: true}
}

func (*Game) Migrations() fs.FS {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic(err)
	}
	return sub
}

// The campaign has no lobby options yet.
func (*Game) CheckOptions(json.RawMessage) (json.RawMessage, error) {
	return json.RawMessage(`{}`), nil
}

func newRng() *rand.Rand { return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) }

func (*Game) Start(ctx context.Context, tx pgx.Tx, roomID string, players []string, _ json.RawMessage, now time.Time) error {
	s, err := Setup(players)
	if err != nil {
		return err
	}
	state, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE velaster.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO velaster.matches (room_id, state) VALUES ($1, $2)`, roomID, state)
	return err
}

func (*Game) Act(ctx context.Context, tx pgx.Tx, roomID, userID string, raw json.RawMessage, now time.Time) error {
	var a Action
	if err := json.Unmarshal(raw, &a); err != nil {
		return ruleErr("Ação inválida.")
	}
	m, err := load(ctx, tx, roomID, true)
	if err != nil {
		return err
	}
	if err := Apply(&m.state, userID, a, games.IsHost(ctx, userID), newRng()); err != nil {
		return err
	}
	return m.save(ctx, tx)
}

// NextJob hands the hub the game master's turn while the match waits for one.
func (*Game) NextJob(ctx context.Context, q games.Querier, roomID string) (*games.Job, error) {
	m, err := load(ctx, q, roomID, false)
	if errors.Is(err, errNoMatch) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	key, run := m.state.job()
	if run == nil {
		return nil, nil
	}
	return &games.Job{Key: key, Run: run}, nil
}

// FinishJob plays the game master's answer into the match (or retries / uses the stand-in).
func (*Game) FinishJob(ctx context.Context, tx pgx.Tx, roomID string, job *games.Job, result []byte, runErr error, now time.Time) error {
	m, err := load(ctx, tx, roomID, true)
	if errors.Is(err, errNoMatch) {
		return nil
	} else if err != nil {
		return err
	}
	if why := m.state.terminar(job.Key, result, runErr, newRng()); why != "" {
		slog.Warn("velaster: game master failed", "room", roomID, "err", why, "stand_in", m.state.Fase != FaseMestre)
	}
	return m.save(ctx, tx)
}

var errNoMatch = ruleErr("Não há campanha nessa sala.")

type match struct {
	id    string
	state State
}

type rowQuerier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func load(ctx context.Context, q rowQuerier, roomID string, forUpdate bool) (*match, error) {
	sql := `SELECT id, state FROM velaster.matches WHERE room_id = $1 AND closed_at IS NULL`
	if forUpdate {
		sql += ` FOR UPDATE`
	}
	var m match
	var state []byte
	err := q.QueryRow(ctx, sql, roomID).Scan(&m.id, &state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errNoMatch
	} else if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(state, &m.state); err != nil {
		return nil, fmt.Errorf("decode match %s: %w", m.id, err)
	}
	m.state.antesDaHora()
	if m.state.Fichas == nil {
		m.state.Fichas = map[string]*Ficha{}
	}
	if m.state.Intencoes == nil {
		m.state.Intencoes = map[string]*Intencao{}
	}
	if m.state.Afinidade == nil {
		m.state.Afinidade = map[string]map[string]int{}
	}
	return &m, nil
}

func (m *match) save(ctx context.Context, tx pgx.Tx) error {
	next, err := json.Marshal(&m.state)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE velaster.matches SET state = $2, version = version + 1, updated_at = now() WHERE id = $1`, m.id, next)
	return err
}

func (*Game) View(ctx context.Context, q games.Querier, roomID, userID string) (any, error) {
	m, err := load(ctx, q, roomID, false)
	if errors.Is(err, errNoMatch) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return ViewFor(&m.state, userID), nil
}

func (*Game) Over(ctx context.Context, q games.Querier, roomID string) (bool, error) {
	var over bool
	err := q.QueryRow(ctx, `SELECT state->>'fase' = 'fim' FROM velaster.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&over)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return over, err
}

func (*Game) Stop(ctx context.Context, tx pgx.Tx, roomID string) error {
	_, err := tx.Exec(ctx, `UPDATE velaster.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID)
	return err
}
