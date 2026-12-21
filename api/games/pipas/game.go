package pipas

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

// Game plugs Céu de Pipas into the hub and keeps matches in the pipas schema.
type Game struct{}

func New() *Game { return &Game{} }

func (*Game) Info() games.Info {
	return games.Info{ID: "pipas", Name: "Céu de Pipas", MinPlayers: MinPlayers, MaxPlayers: MaxPlayers, Available: true}
}

func (*Game) Migrations() fs.FS {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic(err)
	}
	return sub
}

// parseOptions reads the host's options over the defaults, so a field left out keeps
// its default.
func parseOptions(raw json.RawMessage) (Options, error) {
	o := DefaultOptions()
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
	if err := o.Check(); err != nil {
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
	// A previous match left open (finished or not) is closed first.
	if _, err := tx.Exec(ctx, `UPDATE pipas.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO pipas.matches (room_id, state) VALUES ($1, $2)`, roomID, state)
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
	if err := Apply(&m.state, userID, a, now); err != nil {
		return err
	}
	return m.save(ctx, tx, userID, a)
}

var _ games.BotPacer = (*Game)(nil)

func (g *Game) BotStep(ctx context.Context, tx pgx.Tx, roomID string, bots []string, now time.Time) (bool, error) {
	acted, _, err := g.BotStepPaced(ctx, tx, roomID, bots, now)
	return acted, err
}

// BotStepPaced lets the bot whose turn it is play, and gives the screens time to show it.
func (*Game) BotStepPaced(ctx context.Context, tx pgx.Tx, roomID string, bots []string, now time.Time) (bool, time.Duration, error) {
	m, err := load(ctx, tx, roomID)
	if errors.Is(err, errNoMatch) {
		return false, 0, nil
	} else if err != nil {
		return false, 0, err
	}
	s := &m.state
	if s.Phase != PhaseTurn || !slices.Contains(bots, s.Current()) {
		return false, 0, nil
	}
	bot := s.Current()
	a := BotAction(s, bot, now, newRng())
	if a == nil {
		return false, 0, nil
	}
	if err := Apply(s, bot, *a, now); err != nil {
		return false, 0, fmt.Errorf("bot %s %s: %w", bot, a.Type, err)
	}
	return true, showTime(s), m.save(ctx, tx, bot, *a)
}

// showTime is how long the screens take to show the last thing that happened: kites go
// up one after the other, and a run that flies away is worth watching.
func showTime(s *State) time.Duration {
	var d time.Duration
	for _, e := range s.Events[max(0, len(s.Events)-2):] {
		if e.Type != "play" {
			continue
		}
		d = 600*time.Millisecond + time.Duration(len(e.Placed))*110*time.Millisecond
		d += time.Duration(len(e.Flights)) * 2600 * time.Millisecond
	}
	return d
}

var errNoMatch = ruleErr("Não há partida nessa sala.")

// match is the room's current match, locked for the rest of the transaction.
type match struct {
	id      string
	version int
	state   State
}

func load(ctx context.Context, tx pgx.Tx, roomID string) (*match, error) {
	var m match
	var state []byte
	err := tx.QueryRow(ctx, `SELECT id, version, state FROM pipas.matches WHERE room_id = $1 AND closed_at IS NULL FOR UPDATE`, roomID).
		Scan(&m.id, &m.version, &state)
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

// save stores the new state and logs the action that produced it.
func (m *match) save(ctx context.Context, tx pgx.Tx, userID string, a Action) error {
	next, err := json.Marshal(&m.state)
	if err != nil {
		return err
	}
	var winner *string
	if m.state.Winner != "" {
		winner = &m.state.Winner
	}
	if _, err := tx.Exec(ctx, `UPDATE pipas.matches SET state = $2, version = version + 1, winner = $3, updated_at = now() WHERE id = $1`, m.id, next, winner); err != nil {
		return err
	}
	m.version++
	action, err := json.Marshal(a)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO pipas.actions (match_id, seq, user_id, action) VALUES ($1, $2, $3, $4)`, m.id, m.version, userID, action)
	return err
}

// read is the room's current match, for looking only; nil when there is none.
func read(ctx context.Context, q games.Querier, roomID string) (*match, error) {
	var m match
	var state []byte
	err := q.QueryRow(ctx, `SELECT id, version, state FROM pipas.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).
		Scan(&m.id, &m.version, &state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(state, &m.state); err != nil {
		return nil, fmt.Errorf("decode match %s: %w", m.id, err)
	}
	return &m, nil
}

func (*Game) View(ctx context.Context, q games.Querier, roomID, userID string) (any, error) {
	m, err := read(ctx, q, roomID)
	if m == nil || err != nil {
		return nil, err
	}
	v := ViewFor(&m.state, userID, time.Now())
	v.ID = m.id
	return v, nil
}

func (*Game) Over(ctx context.Context, q games.Querier, roomID string) (bool, error) {
	var over bool
	err := q.QueryRow(ctx, `SELECT state->>'phase' = 'over' FROM pipas.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&over)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return over, err
}

func (*Game) Stop(ctx context.Context, tx pgx.Tx, roomID string) error {
	_, err := tx.Exec(ctx, `UPDATE pipas.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID)
	return err
}
