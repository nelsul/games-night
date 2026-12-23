package manaux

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

// Game plugs Banco Manaux into the hub and keeps matches in the manaux schema.
type Game struct{}

func New() *Game { return &Game{} }

func (*Game) Info() games.Info {
	return games.Info{ID: "manaux", Name: "Banco Manaux", MinPlayers: MinPlayers, MaxPlayers: MaxPlayers, Available: true}
}

func (*Game) Migrations() fs.FS {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic(err)
	}
	return sub
}

// Options are the host's lobby settings.
type Options struct {
	Rounds int `json:"rounds"`
}

func parseOptions(raw json.RawMessage) Options {
	var o Options
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &o)
	}
	if !slices.Contains(RoundChoices, o.Rounds) {
		o.Rounds = DefaultRounds
	}
	return o
}

func (*Game) CheckOptions(raw json.RawMessage) (json.RawMessage, error) {
	var o Options
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &o); err != nil {
			return nil, ruleErr("Opções inválidas.")
		}
	}
	if o.Rounds != 0 && !slices.Contains(RoundChoices, o.Rounds) {
		return nil, ruleErr("Escolha 12, 20 ou 30 rodadas.")
	}
	return json.Marshal(parseOptions(raw))
}

func newRng() *rand.Rand { return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) }

func (*Game) Start(ctx context.Context, tx pgx.Tx, roomID string, players []string, options json.RawMessage, now time.Time) error {
	s, err := Setup(players, parseOptions(options).Rounds, newRng(), now)
	if err != nil {
		return err
	}
	state, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE manaux.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO manaux.matches (room_id, state) VALUES ($1, $2)`, roomID, state)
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
	if a.Type == "finish" {
		if !games.IsHost(ctx, userID) {
			return ruleErr("Só o host pode terminar a partida.")
		}
		err = Finish(&m.state)
	} else if a.Type == "cover" {
		if !games.IsHost(ctx, userID) {
			return ruleErr("Só o host pode jogar por quem sumiu.")
		}
		if err := m.state.sameMoment(a.Seq); err != nil {
			return err
		}
		err = StandIn(&m.state, userID, now.Sub(m.updated), newRng())
	} else {
		err = Apply(&m.state, userID, a, newRng())
		if m.state.Cover == userID {
			m.state.Cover = "" // they are back
		}
	}
	if err != nil {
		return err
	}
	return m.save(ctx, tx, userID, a)
}

// BotStep lets one bot that has something to do act. Bots are tried in random order.
func (g *Game) BotStep(ctx context.Context, tx pgx.Tx, roomID string, bots []string, now time.Time) (bool, error) {
	acted, _, err := g.BotStepPaced(ctx, tx, roomID, bots, now)
	return acted, err
}

// BotStepPaced is BotStep that also says how long the screens take to show the move
// (dice, the pawn walking, a card), so the next bot waits for it.
func (*Game) BotStepPaced(ctx context.Context, tx pgx.Tx, roomID string, bots []string, now time.Time) (bool, time.Duration, error) {
	m, err := load(ctx, tx, roomID)
	if errors.Is(err, errNoMatch) {
		return false, 0, nil
	} else if err != nil {
		return false, 0, err
	}
	m.state.noteBots(bots)
	rng := newRng()
	order := slices.Clone(bots)
	rng.Shuffle(len(order), func(i, j int) { order[i], order[j] = order[j], order[i] })
	for _, bot := range order {
		a := BotAction(&m.state, bot, rng)
		if a == nil {
			continue
		}
		before := m.state.Seq
		// Constructions on one group go up together: one by one, they'd hold the table for
		// a couple of seconds each.
		for next := a; next != nil; {
			a = next
			if err := Apply(&m.state, bot, *a, rng); err != nil {
				return false, 0, fmt.Errorf("bot %s %s: %w", bot, a.Type, err)
			}
			if err := m.save(ctx, tx, bot, *a); err != nil {
				return false, 0, err
			}
			next = sameGroupBuild(&m.state, bot, *a, rng)
		}
		return true, showTime(m.state.since(before)), nil
	}
	return false, 0, nil
}

// sameGroupBuild is the bot's next construction when it is on the group it just built on.
func sameGroupBuild(s *State, bot string, last Action, rng *rand.Rand) *Action {
	if last.Type != "build" {
		return nil
	}
	if a := BotAction(s, bot, rng); a != nil && a.Type == "build" && Board[a.Space].Group == Board[last.Space].Group {
		return a
	}
	return nil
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
	err := tx.QueryRow(ctx, `SELECT id, version, updated_at, state FROM manaux.matches WHERE room_id = $1 AND closed_at IS NULL FOR UPDATE`, roomID).
		Scan(&m.id, &m.version, &m.updated, &state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errNoMatch
	} else if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(state, &m.state); err != nil {
		return nil, fmt.Errorf("decode match %s: %w", m.id, err)
	}
	m.state.upgrade()
	return &m, nil
}

func (m *match) save(ctx context.Context, tx pgx.Tx, userID string, a Action) error {
	next, err := json.Marshal(&m.state)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE manaux.matches SET state = $2, version = version + 1, updated_at = now() WHERE id = $1`, m.id, next); err != nil {
		return err
	}
	m.version++
	action, _ := json.Marshal(a)
	_, err = tx.Exec(ctx, `INSERT INTO manaux.actions (match_id, seq, user_id, action) VALUES ($1, $2, $3, $4)`, m.id, m.version, userID, action)
	return err
}

func (*Game) View(ctx context.Context, q games.Querier, roomID, userID string) (any, error) {
	s, updated, err := currentSince(ctx, q, roomID)
	if s == nil || err != nil {
		return nil, err
	}
	v := ViewFor(s, userID)
	if s.player(userID) != nil {
		v.Cover = coverFor(s, userID, time.Since(updated))
	}
	return v, nil
}

// current reads the room's match without locking it; nil when there is none.
func current(ctx context.Context, q games.Querier, roomID string) (*State, error) {
	s, _, err := currentSince(ctx, q, roomID)
	return s, err
}

// currentSince is current, and when the last move was.
func currentSince(ctx context.Context, q games.Querier, roomID string) (*State, time.Time, error) {
	var state []byte
	var updated time.Time
	err := q.QueryRow(ctx, `SELECT state, updated_at FROM manaux.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&state, &updated)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, updated, nil
	} else if err != nil {
		return nil, updated, err
	}
	var s State
	if err := json.Unmarshal(state, &s); err != nil {
		return nil, updated, err
	}
	s.upgrade()
	return &s, updated, nil
}

// noteBots remembers which players are bots; it is saved with the bot's next move.
func (s *State) noteBots(bots []string) {
	for _, id := range bots {
		if s.player(id) != nil && !slices.Contains(s.Bots, id) {
			s.Bots = append(s.Bots, id)
		}
	}
	slices.Sort(s.Bots)
}

func (*Game) Over(ctx context.Context, q games.Querier, roomID string) (bool, error) {
	var over bool
	err := q.QueryRow(ctx, `SELECT state->>'phase' = 'over' FROM manaux.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&over)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	return over, err
}

func (*Game) Stop(ctx context.Context, tx pgx.Tx, roomID string) error {
	_, err := tx.Exec(ctx, `UPDATE manaux.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID)
	return err
}
