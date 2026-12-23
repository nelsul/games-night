package escala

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

// Escala tells the hub how a match ended and has achievements of its own.
var (
	_ games.Resulter = (*Game)(nil)
	_ games.Achiever = (*Game)(nil)
)

// Game plugs Escala into the hub and keeps matches in the escala schema.
type Game struct{}

func New() *Game { return &Game{} }

func (*Game) Info() games.Info {
	return games.Info{ID: "escala", Name: "Escala", MinPlayers: MinPlayers, MaxPlayers: MaxPlayers, Available: true}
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
	if err := o.CheckLobby(); err != nil {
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
	if _, err := tx.Exec(ctx, `UPDATE escala.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO escala.matches (room_id, state) VALUES ($1, $2)`, roomID, state)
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
	if err := act(&m.state, userID, a, games.IsHost(ctx, userID), now, newRng()); err != nil {
		return err
	}
	return m.save(ctx, tx, userID, a)
}

// act applies one player's action, the ones that depend on who hosts included.
func act(s *State, user string, a Action, isHost bool, now time.Time, rng *rand.Rand) error {
	return s.step(now, func() error {
		switch a.Type {
		case "swap_cancel":
			return CancelSwap(s, user, isHost)
		case "stand_in":
			if !isHost {
				return ruleErr("Só o host pode seguir sem alguém.")
			}
			return StandIn(s, user, a.Players, now, rng)
		}
		return Apply(s, user, a, rng)
	})
}

// step makes a move and notes when it took the table to another step (StepAt).
func (s *State) step(now time.Time, move func() error) error {
	phase, themes := s.Phase, len(s.Used)
	if err := move(); err != nil {
		return err
	}
	if s.Phase != phase || len(s.Used) != themes {
		s.StepAt = now
	}
	return nil
}

// BotStep lets one bot that has something to do act, in random order.
func (*Game) BotStep(ctx context.Context, tx pgx.Tx, roomID string, bots []string, now time.Time) (bool, error) {
	m, err := load(ctx, tx, roomID)
	if errors.Is(err, errNoMatch) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	rng := newRng()
	order := slices.Clone(bots)
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	for _, bot := range order {
		a := BotAction(&m.state, bot, rng)
		if a == nil {
			continue
		}
		if err := m.state.step(now, func() error { return Apply(&m.state, bot, *a, rng) }); err != nil {
			return false, fmt.Errorf("bot %s %s: %w", bot, a.Type, err)
		}
		return true, m.save(ctx, tx, bot, *a)
	}
	return false, nil
}

var errNoMatch = ruleErr("Não há partida nessa sala.")

type match struct {
	id      string
	version int
	state   State
}

func load(ctx context.Context, tx pgx.Tx, roomID string) (*match, error) {
	var m match
	var state []byte
	var updated time.Time
	err := tx.QueryRow(ctx, `SELECT id, version, state, updated_at FROM escala.matches WHERE room_id = $1 AND closed_at IS NULL FOR UPDATE`, roomID).
		Scan(&m.id, &m.version, &state, &updated)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errNoMatch
	} else if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(state, &m.state); err != nil {
		return nil, fmt.Errorf("decode match %s: %w", m.id, err)
	}
	m.state.since(updated)
	return &m, nil
}

func (m *match) save(ctx context.Context, tx pgx.Tx, userID string, a Action) error {
	next, err := json.Marshal(&m.state)
	if err != nil {
		return err
	}
	var score *int
	if m.state.Phase == PhaseOver {
		n := m.state.Score()
		score = &n
	}
	if _, err := tx.Exec(ctx, `UPDATE escala.matches SET state = $2, version = version + 1, score = $3, updated_at = now() WHERE id = $1`, m.id, next, score); err != nil {
		return err
	}
	action, _ := json.Marshal(a)
	_, err = tx.Exec(ctx, `INSERT INTO escala.actions (match_id, seq, user_id, action) VALUES ($1, $2, $3, $4)`, m.id, m.version+1, userID, action)
	return err
}

// current reads the room's open match without locking it; nil when there is none.
func current(ctx context.Context, q games.Querier, roomID string) (*State, error) {
	var state []byte
	var updated time.Time
	err := q.QueryRow(ctx, `SELECT state, updated_at FROM escala.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&state, &updated)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(state, &s); err != nil {
		return nil, err
	}
	s.since(updated)
	return &s, nil
}

func (*Game) View(ctx context.Context, q games.Querier, roomID, userID string) (any, error) {
	s, err := current(ctx, q, roomID)
	if s == nil || err != nil {
		return nil, err
	}
	v := ViewFor(s, userID)
	v.StandInMS = s.standInWait(time.Now()).Milliseconds()
	return v, nil
}

// Outcome is how the room's open match ended; nil when there is none or it isn't over.
func (*Game) Outcome(ctx context.Context, q games.Querier, roomID string) (*games.Outcome, error) {
	s, err := current(ctx, q, roomID)
	if s == nil || err != nil {
		return nil, err
	}
	return s.Outcome(), nil
}

// Achievements are Escala's own; see achievements in results.go.
func (*Game) Achievements() []games.Achievement { return slices.Clone(achievements) }

func (*Game) Over(ctx context.Context, q games.Querier, roomID string) (bool, error) {
	var over bool
	err := q.QueryRow(ctx, `SELECT state->>'phase' = 'over' FROM escala.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&over)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return over, err
}

func (*Game) Stop(ctx context.Context, tx pgx.Tx, roomID string) error {
	_, err := tx.Exec(ctx, `UPDATE escala.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID)
	return err
}
