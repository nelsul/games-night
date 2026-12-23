package truco2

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

// Truco 2 tells the hub how a match ended and what a lock screen may show, has
// achievements of its own, and bots can sit at its table.
var (
	_ games.Resulter = (*Game)(nil)
	_ games.Achiever = (*Game)(nil)
	_ games.Glancer  = (*Game)(nil)
	_ games.BotPacer = (*Game)(nil)
)

// Game plugs Truco 2 into the hub and keeps matches in the truco2 schema.
type Game struct{}

func New() *Game { return &Game{} }

func (*Game) Info() games.Info {
	return games.Info{ID: "truco2", Name: "Truco 2", MinPlayers: MinPlayers, MaxPlayers: MaxPlayers, Available: true}
}

func (*Game) Migrations() fs.FS {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic(err)
	}
	return sub
}

// CheckOptions: the game has no lobby options.
func (*Game) CheckOptions(json.RawMessage) (json.RawMessage, error) {
	return json.RawMessage(`{}`), nil
}

func newRng() *rand.Rand { return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) }

func (*Game) Start(ctx context.Context, tx pgx.Tx, roomID string, players []string, _ json.RawMessage, now time.Time) error {
	s, err := Setup(players, newRng(), now)
	if err != nil {
		return err
	}
	state, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE truco2.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO truco2.matches (room_id, state) VALUES ($1, $2)`, roomID, state)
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
	if err := Apply(&m.state, userID, a, now, newRng()); err != nil {
		return err
	}
	return m.save(ctx, tx)
}

// BotStep lets the bot the table waits on act.
func (g *Game) BotStep(ctx context.Context, tx pgx.Tx, roomID string, bots []string, now time.Time) (bool, error) {
	acted, _, err := g.BotStepPaced(ctx, tx, roomID, bots, now)
	return acted, err
}

// BotStepPaced is BotStep that also says how long the screens take to show what the bot
// did: a card that closes a turn stays on the table for a moment, and a round's end shows
// who lost a card.
func (*Game) BotStepPaced(ctx context.Context, tx pgx.Tx, roomID string, bots []string, now time.Time) (bool, time.Duration, error) {
	m, err := load(ctx, tx, roomID)
	if errors.Is(err, errNoMatch) {
		return false, 0, nil
	} else if err != nil {
		return false, 0, err
	}
	rng := newRng()
	for _, bot := range bots {
		a := BotAction(&m.state, bot)
		if a == nil {
			continue
		}
		if err := Apply(&m.state, bot, *a, now, rng); err != nil {
			return false, 0, fmt.Errorf("bot %s %s: %w", bot, a.Type, err)
		}
		return true, ShowTime(m.state.Events), m.save(ctx, tx)
	}
	return false, 0, nil
}

// How long the screens take to show what an action did: the same times as `showTimes` in
// web/src/lib/games/truco2/types.ts. Change them together.
const (
	// showTurn: the winning card stands out, then the cards go to whoever took the turn.
	showTurn = 1800 * time.Millisecond
	// showRound: everyone's result, with time to read it; longer from the fifth player on.
	showRound     = 2600 * time.Millisecond
	showRoundMore = 250 * time.Millisecond
	// showDeal: the cards go round the table and the vira turns over.
	showDeal = 1000 * time.Millisecond
)

// ShowTime is how long the screens take to play events, beyond a plain move.
func ShowTime(events []Event) time.Duration {
	var d time.Duration
	for _, e := range events {
		switch e.Type {
		case "turn":
			d += showTurn
		case "round":
			d += showRound + time.Duration(max(0, len(e.Results)-4))*showRoundMore
		case "deal":
			d += showDeal
		}
	}
	return d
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
	err := tx.QueryRow(ctx, `SELECT id, version, state FROM truco2.matches WHERE room_id = $1 AND closed_at IS NULL FOR UPDATE`, roomID).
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

func (m *match) save(ctx context.Context, tx pgx.Tx) error {
	next, err := json.Marshal(&m.state)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE truco2.matches SET state = $2, version = version + 1, updated_at = now() WHERE id = $1`, m.id, next)
	return err
}

// current reads the room's open match without locking it; nil when there is none.
func current(ctx context.Context, q games.Querier, roomID string) (*State, error) {
	var state []byte
	err := q.QueryRow(ctx, `SELECT state FROM truco2.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&state)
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

// View is the match for userID: the table, and only their own hand.
func (*Game) View(ctx context.Context, q games.Querier, roomID, userID string) (any, error) {
	s, err := current(ctx, q, roomID)
	if s == nil || err != nil {
		return nil, err
	}
	return ViewFor(s, userID, time.Now()), nil
}

// Outcome is how the room's open match ended; nil when there is none or it isn't over.
func (*Game) Outcome(ctx context.Context, q games.Querier, roomID string) (*games.Outcome, error) {
	s, err := current(ctx, q, roomID)
	if s == nil || err != nil {
		return nil, err
	}
	return s.Outcome(), nil
}

// Glance is the room's open match for a lock screen; nil when there is none.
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
	err := q.QueryRow(ctx, `SELECT state->>'phase' = 'over' FROM truco2.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&over)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return over, err
}

func (*Game) Stop(ctx context.Context, tx pgx.Tx, roomID string) error {
	_, err := tx.Exec(ctx, `UPDATE truco2.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID)
	return err
}
