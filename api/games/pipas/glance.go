package pipas

import (
	"context"
	"fmt"

	"github.com/nelsul/games-night/api/games"
)

var _ games.Glancer = (*Game)(nil)

// Glance is the match as a lock screen shows it (games.Glancer).
func (*Game) Glance(ctx context.Context, q games.Querier, roomID string) (*games.Glance, error) {
	m, err := read(ctx, q, roomID)
	if m == nil || err != nil {
		return nil, err
	}
	return GlanceAt(&m.state), nil
}

// The push text for whoever the table waits on.
const waitTurn = "Sua vez no Céu de Pipas!"

// GlanceAt sums up a match for lock screens. Everything in it is public: how many kites
// each player holds and who has taken off, never which kites. The game never learns
// people's names (they live in the hub), so it says how the table is doing, not who.
func GlanceAt(s *State) *games.Glance {
	least := len(s.Hands[s.Players[0]])
	for _, p := range s.Players {
		least = min(least, len(s.Hands[p]))
	}
	g := &games.Glance{
		Title:    count(len(s.Basket), "pipa", "pipas") + " no cesto",
		Status:   "Menor mão: " + count(least, "pipa", "pipas"),
		Waiting:  map[string]string{},
		Rows:     map[string][]games.Row{},
		Progress: s.Day,
	}
	if s.Phase == PhaseOver {
		g.Title, g.Status, g.Progress = "Fim de jogo", "Fim de jogo", 1
	} else {
		g.Waiting[s.Current()] = waitTurn
		g.EndsAt = s.Deadline
	}
	for _, p := range s.Players {
		rows := []games.Row{{Label: "Na sua mão", Value: count(len(s.Hands[p]), "pipa", "pipas")}}
		if s.Phase != PhaseOver && s.Options.Takeoff > 0 {
			took := "ainda não"
			if s.Flying[p] {
				took = "feita"
			}
			rows = append(rows, games.Row{Label: "Sua decolagem", Value: took})
		}
		g.Rows[p] = rows
	}
	return g
}

func count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, many)
}
