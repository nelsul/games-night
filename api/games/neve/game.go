package neve

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func init() { games.Register(New()) }

// Game plugs Antes da Neve into the hub. It has no bots: someone alone leads all three
// heroes.
type Game struct{}

func New() *Game { return &Game{} }

func (*Game) Info() games.Info {
	return games.Info{ID: "neve", Name: "Antes da Neve", MinPlayers: MinPlayers, MaxPlayers: MaxPlayers, Available: true}
}

func (*Game) Migrations() fs.FS {
	sub, err := fs.Sub(migrationsFS, "migrations")
	if err != nil {
		panic(err)
	}
	return sub
}

func (*Game) CheckOptions(raw json.RawMessage) (json.RawMessage, error) {
	o, err := parseOptions(raw)
	if err != nil {
		return nil, err
	}
	return json.Marshal(o)
}

func parseOptions(raw json.RawMessage) (Options, error) {
	var o Options
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &o); err != nil {
			return o, ruleErr("Opções inválidas.")
		}
	}
	return o.check()
}

func newRng() *rand.Rand { return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64())) }

func (*Game) Start(ctx context.Context, tx pgx.Tx, roomID string, players []string, options json.RawMessage, now time.Time) error {
	o, err := parseOptions(options)
	if err != nil {
		return err
	}
	s, err := Setup(players, o)
	if err != nil {
		return err
	}
	s.Changed = now.UnixMilli()
	state, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE neve.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO neve.matches (room_id, state) VALUES ($1, $2)`, roomID, state)
	return err
}

// Act applies one action. The row is locked, so two people moving at once are taken one
// after the other, each against the state the first one left. One that changes nothing isn't
// written: a new version would refuse the turn somebody else is about to send.
func (*Game) Act(ctx context.Context, tx pgx.Tx, roomID, userID string, raw json.RawMessage, now time.Time) error {
	var a Action
	if err := json.Unmarshal(raw, &a); err != nil {
		return ruleErr("Ação inválida.")
	}
	m, err := load(ctx, tx, roomID, true)
	if err != nil {
		return err
	}
	next, err := m.step(userID, games.IsHost(ctx, userID), a, now, newRng())
	if err != nil || next == nil {
		return err
	}
	_, err = tx.Exec(ctx, `UPDATE neve.matches SET state = $2, version = version + 1, updated_at = now() WHERE id = $1`, m.id, next)
	return err
}

// standIn is how long nothing happens before anybody may play for someone who stepped away.
const standIn = 40 * time.Second

// step takes an action and returns the state to save; nil when it changed nothing.
func (m *match) step(user string, host bool, a Action, now time.Time, rng *rand.Rand) ([]byte, error) {
	s := &m.state
	if m.late(a) {
		return nil, ruleErr("Esse turno já passou.")
	}
	was, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	picking := s.Phase == PhasePick
	s.idle = s.Changed > 0 && now.UnixMilli()-s.Changed >= standIn.Milliseconds()
	err = Apply(s, user, host, a, rng)
	s.idle = false
	if err != nil {
		return nil, err
	}
	next, err := json.Marshal(s)
	if err != nil || bytes.Equal(was, next) {
		return nil, err
	}
	if !picking {
		s.stand(user, a)
	}
	s.Changed = now.UnixMilli()
	return json.Marshal(s)
}

var errNoMatch = ruleErr("Não há jornada nessa sala.")

type match struct {
	id    string
	rev   int
	state State
}

// late says an action was meant for a turn of the fight that is over: the host and a hero's
// player may both press a button, and a hero alone gets the next turn at once.
func (m *match) late(a Action) bool {
	return m.state.Phase == PhaseFight && a.Rev != 0 && a.Rev != m.rev
}

func load(ctx context.Context, q games.Querier, roomID string, forUpdate bool) (*match, error) {
	sql := `SELECT id, version, state FROM neve.matches WHERE room_id = $1 AND closed_at IS NULL`
	if forUpdate {
		sql += ` FOR UPDATE`
	}
	var m match
	var state []byte
	err := q.QueryRow(ctx, sql, roomID).Scan(&m.id, &m.rev, &state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errNoMatch
	} else if err != nil {
		return nil, err
	}
	if err := decode(state, &m.state); err != nil {
		return nil, fmt.Errorf("decode match %s: %w", m.id, err)
	}
	if m.state.Flags == nil {
		m.state.Flags = map[string]int{}
	}
	return &m, nil
}

// decode reads a saved journey. One that older rules started can't go on: all that is left of it
// is who was playing, and that it is over.
func decode(raw []byte, s *State) error {
	var old struct {
		V          int      `json:"v"`
		Difficulty string   `json:"difficulty"`
		Players    []string `json:"players"`
	}
	if err := json.Unmarshal(raw, &old); err != nil {
		return err
	}
	if old.V < version {
		*s = State{V: old.V, Difficulty: old.Difficulty, Phase: PhaseOver, Day: 1, Players: old.Players, Ice: Rows * 10}
		return nil
	}
	return json.Unmarshal(raw, s)
}

func (*Game) View(ctx context.Context, q games.Querier, roomID, userID string) (any, error) {
	m, err := load(ctx, q, roomID, false)
	if errors.Is(err, errNoMatch) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	v := ViewOf(&m.state, userID)
	v.Match, v.Rev = m.id, m.rev
	return v, nil
}

func (*Game) Over(ctx context.Context, q games.Querier, roomID string) (bool, error) {
	m, err := load(ctx, q, roomID, false)
	if errors.Is(err, errNoMatch) {
		return false, nil
	} else if err != nil {
		return false, err
	}
	return m.state.Phase == PhaseOver, nil
}

func (*Game) Stop(ctx context.Context, tx pgx.Tx, roomID string) error {
	_, err := tx.Exec(ctx, `UPDATE neve.matches SET closed_at = now() WHERE room_id = $1 AND closed_at IS NULL`, roomID)
	return err
}

// Glance is the journey as a lock screen shows it (games.Glancer).
func (*Game) Glance(ctx context.Context, q games.Querier, roomID string) (*games.Glance, error) {
	m, err := load(ctx, q, roomID, false)
	if errors.Is(err, errNoMatch) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	return GlanceAt(&m.state), nil
}

// GlanceAt sums up a journey. It is all public: the whole company sees the same map.
func GlanceAt(s *State) *games.Glance {
	g := &games.Glance{Waiting: map[string]string{}}
	switch s.Phase {
	case PhasePick:
		g.Title = "Preparo"
		if p := s.picker(); p != "" {
			g.Status = "Escolhendo quem vai"
			g.Waiting[p] = "Sua vez de escolher um herói em Antes da Neve"
		} else {
			g.Status = "Prontos para sair"
		}
		return g
	case PhaseOver:
		g.Title, g.Progress = "Fim da jornada", 1
		g.Status = s.summary()
		return g
	}
	g.Title = fmt.Sprintf("Dia %d · %s", s.Day, regionNames[Hex{Y: s.Stats.Farthest}.region()])
	g.Progress = float64(s.Stats.Farthest) / Rows
	g.Shared = []games.Row{{Label: "Gelo em", Value: days(s.daysLeft())}, {Label: "Velas", Value: itoa(s.Candles)}, {Label: "Ouro", Value: itoa(s.Purse)}}
	turn := func(h *Hero, what string) {
		g.Status = "Vez de " + h.name()
		g.Waiting[h.Owner] = what
	}
	switch s.Phase {
	case PhaseFight:
		if h := s.acting(); h != nil {
			turn(h, "Sua vez em Antes da Neve: "+h.name()+" está em combate")
		}
	case PhaseMeet:
		h := s.hero(s.Meeting.Hero)
		turn(h, h.name()+" encontrou inimigos em Antes da Neve")
	case PhaseVote:
		g.Status = "Decidindo o que fazer com a Invernia"
		for _, p := range s.Players {
			if s.Votes[p] == "" {
				g.Waiting[p] = "O que fazer com a Invernia? Vote em Antes da Neve"
			}
		}
	case PhaseBell:
		turn(s.ringer(), "Toque o Sino em Antes da Neve")
	case PhaseLoot:
		g.Status = "Dividindo o espólio"
	case PhaseRoad:
		if h := s.hero(s.Turn); h != nil {
			turn(h, "Sua vez em Antes da Neve: turno de "+h.name())
		}
	}
	return g
}

func days(n int) string {
	if n == 1 {
		return "1 dia"
	}
	return itoa(n) + " dias"
}
