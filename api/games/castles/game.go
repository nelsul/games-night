package castles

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

// Game plugs Castles into the hub and keeps matches in the castles schema.
type Game struct{}

func New() *Game { return &Game{} }

func (*Game) Info() games.Info {
	return games.Info{ID: "castles", Name: "Castles", MinPlayers: MinPlayers, MaxPlayers: MaxPlayers, Available: true}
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
	// A previous match left open (finished or not) is closed first.
	if _, err := tx.Exec(ctx, `UPDATE castles.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO castles.matches (room_id, state) VALUES ($1, $2)`, roomID, state)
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
	return m.save(ctx, tx, userID, a)
}

var _ games.BotPacer = (*Game)(nil)

func (g *Game) BotStep(ctx context.Context, tx pgx.Tx, roomID string, bots []string, now time.Time) (bool, error) {
	acted, _, err := g.BotStepPaced(ctx, tx, roomID, bots, now)
	return acted, err
}

// BotStepPaced lets one bot that has something to say act. Bots are tried in random order.
//
// The bots keep the table's pace (botWait). While they hold back it reports a step with
// nothing in it, which has the hub ask again: a bot that isn't asked again never plays.
//
// Most of the time a reaction window only waits for bots to pass. Passing one bot per
// step would hold the table for a couple of seconds per bot, so when no bot wants to
// do anything else, every bot that passes does it in this one step.
func (*Game) BotStepPaced(ctx context.Context, tx pgx.Tx, roomID string, bots []string, now time.Time) (bool, time.Duration, error) {
	m, err := load(ctx, tx, roomID)
	if errors.Is(err, errNoMatch) {
		return false, 0, nil
	} else if err != nil {
		return false, 0, err
	}
	if wait := botWait(&m.state, bots, now); wait > 0 && botsMayAct(&m.state, bots) {
		// In a window the hub asks again at its own pace, in case the people answer sooner.
		if len(m.state.Waiting()) > 0 {
			return true, showPause(&m.state, now), nil
		}
		return true, max(0, wait-hubPause), nil
	}
	rng := newRng()
	order := slices.Clone(bots)
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	acted, err := botStep(&m.state, order, now, rng, func(bot string, a Action) error {
		return m.save(ctx, tx, bot, a)
	})
	if err != nil {
		return false, 0, err
	}
	return acted, showPause(&m.state, now), nil
}

// botsMayAct reports whether the table is waiting on any bot.
func botsMayAct(s *State, bots []string) bool {
	return slices.ContainsFunc(bots, func(b string) bool {
		switch s.Phase {
		case PhaseTurn:
			return s.Current() == b
		case PhaseChallenge, PhaseBlock, PhaseBlockChallenge:
			return s.eligible(b)
		case PhaseLose:
			return len(s.Losses) > 0 && s.Losses[0].Player == b
		case PhaseExchange:
			return s.Pending != nil && s.Pending.Actor == b
		}
		return false
	})
}

// botStep is BotStep without the database: it applies one bot's action, or all the
// bots' passes, calling saved after each accepted action.
func botStep(s *State, bots []string, now time.Time, rng *rand.Rand, saved func(string, Action) error) (bool, error) {
	var passers []string
	for _, bot := range bots {
		a := BotAction(s, bot, now, rng)
		if a == nil {
			continue
		}
		if a.Type == "pass" {
			passers = append(passers, bot)
			continue
		}
		if err := Apply(s, bot, *a, now, rng); err != nil {
			return false, fmt.Errorf("bot %s %s: %w", bot, a.Type, err)
		}
		return true, saved(bot, *a)
	}
	acted := false
	for _, bot := range passers {
		a := Action{Type: "pass"}
		if Apply(s, bot, a, now, rng) != nil {
			break // the window closed under the earlier passes
		}
		acted = true
		if err := saved(bot, a); err != nil {
			return false, err
		}
	}
	return acted, nil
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
	err := tx.QueryRow(ctx, `SELECT id, version, state FROM castles.matches WHERE room_id = $1 AND closed_at IS NULL FOR UPDATE`, roomID).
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

// save stores the new state and logs the action that produced it. It may run more than
// once in a transaction (bots passing together), so it keeps its own version count.
func (m *match) save(ctx context.Context, tx pgx.Tx, userID string, a Action) error {
	next, err := json.Marshal(&m.state)
	if err != nil {
		return err
	}
	var winner *string
	if m.state.Winner != "" {
		winner = &m.state.Winner
	}
	if _, err := tx.Exec(ctx, `UPDATE castles.matches SET state = $2, version = version + 1, winner = $3, updated_at = now() WHERE id = $1`, m.id, next, winner); err != nil {
		return err
	}
	m.version++
	action, _ := json.Marshal(a)
	_, err = tx.Exec(ctx, `INSERT INTO castles.actions (match_id, seq, user_id, action) VALUES ($1, $2, $3, $4)`, m.id, m.version, userID, action)
	return err
}

func (*Game) View(ctx context.Context, q games.Querier, roomID, userID string) (any, error) {
	var state []byte
	err := q.QueryRow(ctx, `SELECT state FROM castles.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(state, &s); err != nil {
		return nil, err
	}
	return ViewFor(&s, userID, time.Now()), nil
}

func (*Game) Over(ctx context.Context, q games.Querier, roomID string) (bool, error) {
	var over bool
	err := q.QueryRow(ctx, `SELECT state->>'phase' = 'over' FROM castles.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&over)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return over, err
}

func (*Game) Stop(ctx context.Context, tx pgx.Tx, roomID string) error {
	_, err := tx.Exec(ctx, `UPDATE castles.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID)
	return err
}
