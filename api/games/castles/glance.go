package castles

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

var _ games.Glancer = (*Game)(nil)

// Glance is the match as a lock screen shows it (games.Glancer). The game never learns
// people's names (they live in the hub), so the status says what the table is doing
// rather than who: the waited-on player gets their own push and "sua vez".
func (*Game) Glance(ctx context.Context, q games.Querier, roomID string) (*games.Glance, error) {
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
	return GlanceAt(&s), nil
}

// The push text for whoever the table waits on.
const (
	waitTurn  = "Sua vez no Castles!"
	waitDoubt = "Duvidar ou deixar passar? Responda no Castles."
	waitBlock = "Bloquear ou deixar passar? Responda no Castles."
	waitLose  = "Escolha qual carta perder no Castles."
	waitKeep  = "Escolha com quais cartas ficar no Castles."
)

// kindNames are the actions' names, as on the screens (types.ts, kindInfo).
var kindNames = map[string]string{
	Income: "Colheita", Aid: "Dízimo do Povo", Tax: "Tributo", Ambush: "Emboscada",
	Steal: "Saque", Exchange: "Diplomacia", Siege: "Cerco",
}

// GlanceAt sums up a match for lock screens. Everything in it is public: whose turn,
// coins and how many cards each lord has standing, never which characters. Bots are in
// Waiting too; the hub sends no pushes to them.
func GlanceAt(s *State) *games.Glance {
	alive := len(s.alivePlayers())
	g := &games.Glance{
		Title:   fmt.Sprintf("%d de %d lordes de pé", alive, len(s.Players)),
		Waiting: map[string]string{},
		Rows:    map[string][]games.Row{},
	}
	// Progress: the cards that fell out of all that must fall for one lord to remain.
	fallen, need := 0, HandSize*(len(s.Players)-1)
	for _, p := range s.Players {
		fallen += len(s.Hands[p]) - s.Hidden(p)
	}
	if need > 0 {
		g.Progress = min(1, float64(fallen)/float64(need))
	}

	pd := s.Pending
	what := ""
	if pd != nil {
		what = kindNames[pd.Kind] + ": "
	}
	wait := func(ids []string, text string) {
		for _, id := range ids {
			g.Waiting[id] = text
		}
	}
	switch s.Phase {
	case PhaseOver:
		g.Status = "Fim de jogo"
		g.Progress = 1
	case PhaseTurn:
		g.Status = "Escolhendo a ação"
		wait([]string{s.Current()}, waitTurn)
	case PhaseChallenge:
		g.Status = what + "alguém duvida?"
		wait(s.Waiting(), waitDoubt)
	case PhaseBlock:
		g.Status = what + "alguém bloqueia?"
		wait(s.Waiting(), waitBlock)
	case PhaseBlockChallenge:
		g.Status = "Bloqueio: alguém duvida?"
		wait(s.Waiting(), waitDoubt)
	case PhaseLose:
		g.Status = "Uma carta vai cair"
		if len(s.Losses) > 0 {
			wait([]string{s.Losses[0].Player}, waitLose)
		}
	case PhaseExchange:
		g.Status = "Diplomacia: trocando cartas"
		if pd != nil {
			wait([]string{pd.Actor}, waitKeep)
		}
	}
	if pd != nil && !pd.Deadline.IsZero() && len(s.Waiting()) > 0 {
		g.EndsAt = pd.Deadline
	}

	for _, p := range s.Players {
		if !s.Alive(p) {
			g.Rows[p] = []games.Row{{Label: "Suas cartas", Value: "Fora da partida"}}
			continue
		}
		cards := "1 de pé"
		if n := s.Hidden(p); n != 1 {
			cards = fmt.Sprintf("%d de pé", n)
		}
		coins := "1 moeda"
		if n := s.Coins[p]; n != 1 {
			coins = fmt.Sprintf("%d moedas", n)
		}
		g.Rows[p] = []games.Row{{Label: "Suas cartas", Value: cards}, {Label: "Suas moedas", Value: coins}}
	}
	return g
}
