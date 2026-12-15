package manaux

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/nelsul/games-night/api/games"
)

// Glance is the match as a lock screen shows it (games.Glancer): the round, whose turn
// it is, the leader and the river for everyone, and each player's own cash and place. At
// the end, who won, and each player's own place and worth (what the ranking counts).
// All of it is public at the table. The game never learns people's names (they live
// in the hub), so a player is called by their character: "Vez da Onça".
func (*Game) Glance(ctx context.Context, q games.Querier, roomID string) (*games.Glance, error) {
	s, err := current(ctx, q, roomID)
	if s == nil || err != nil {
		return nil, err
	}
	return GlanceAt(s), nil
}

// The push text for whoever the table waits on.
const (
	waitTurn = "Sua vez no Banco Manaux!"
	waitPick = "Escolha seu personagem no Banco Manaux!"
)

// GlanceAt sums up a match for lock screens. Bots are never waited on: nobody gets
// their pushes.
func GlanceAt(s *State) *games.Glance {
	g := &games.Glance{
		Title:    fmt.Sprintf("Rodada %d de %d", s.Round, s.MaxRounds),
		Waiting:  map[string]string{},
		Rows:     map[string][]games.Row{},
		Progress: min(1, float64(s.Round)/float64(max(1, s.MaxRounds))),
	}
	human := func(id string) bool { return !slices.Contains(s.Bots, id) }
	switch s.Phase {
	case PhasePick:
		g.Status = "Escolhendo personagens"
		for _, p := range s.Players {
			if p.Char == "" && human(p.ID) {
				g.Waiting[p.ID] = waitPick
			}
		}
	case PhaseOver:
		g.Title = "Fim de jogo"
		g.Progress = 1
		if w := s.player(s.Winner); w != nil {
			g.Status = cap1(charName(s, w.ID, false)) + " venceu!"
		} else {
			g.Status = "Fim de jogo"
		}
	default:
		cur := s.cur()
		g.Status = "Vez " + charName(s, cur.ID, true)
		if human(cur.ID) {
			g.Waiting[cur.ID] = waitTurn
		}
		if id := s.leader(); id != "" {
			g.Shared = append(g.Shared, games.Row{Label: "Líder", Value: charName(s, id, false) + " · " + money(s.Worth(id))})
		}
	}
	if s.Phase != PhaseOver {
		g.Shared = append(g.Shared, games.Row{Label: "Rio", Value: cap1(riverName(s.Cheia()))})
	}
	alive := len(s.active())
	for _, p := range s.Players {
		if p.Out {
			g.Rows[p.ID] = []games.Row{{Label: "Seu saldo", Value: "Faliu"}}
			continue
		}
		place := games.Row{Label: "Sua posição", Value: fmt.Sprintf("%dº de %d", s.Rank(p.ID), alive)}
		var rows []games.Row
		switch {
		case s.Phase == PhaseOver && alive > 1:
			rows = []games.Row{place, {Label: "Seu patrimônio", Value: money(s.Worth(p.ID))}}
		case s.Phase == PhaseOver:
			rows = []games.Row{{Label: "Seu patrimônio", Value: money(s.Worth(p.ID))}}
		case s.Phase != PhasePick && alive > 1:
			rows = []games.Row{{Label: "Seu saldo", Value: money(p.Cash)}, place}
		default:
			rows = []games.Row{{Label: "Seu saldo", Value: money(p.Cash)}}
		}
		g.Rows[p.ID] = rows
	}
	return g
}

// character is how the game calls a player: their character's name, as on the web
// (art/chars.ts; a test keeps them in sync), and whether it takes "a" (a Onça) or "o".
type character struct {
	name string
	fem  bool
}

var characters = map[string]character{
	"boto": {"Boto", false}, "sauim": {"Sauim", false}, "tucano": {"Tucano", false}, "onca": {"Onça", true},
	"peixeboi": {"Peixe-boi", false}, "boi": {"Boi-bumbá", false}, "arara": {"Arara", true}, "jacare": {"Jacaré", false},
	"preguica": {"Preguiça", true}, "pirarucu": {"Pirarucu", false}, "ariranha": {"Ariranha", true}, "curupira": {"Curupira", false},
}

// charName is how a player is called: their character ("Onça"), or "de" plus it ("da
// Onça") when of is set. Before they pick one, their seat ("jogador 2").
func charName(s *State, id string, of bool) string {
	var c character
	ok := false
	if p := s.player(id); p != nil {
		c, ok = characters[p.Char]
	}
	switch {
	case !ok && of:
		return fmt.Sprintf("do jogador %d", s.index(id)+1)
	case !ok:
		return fmt.Sprintf("jogador %d", s.index(id)+1)
	case of && c.fem:
		return "da " + c.name
	case of:
		return "do " + c.name
	}
	return c.name
}

func cap1(s string) string {
	for i := range s {
		if i > 0 {
			return strings.ToUpper(s[:i]) + s[i:]
		}
	}
	return strings.ToUpper(s)
}

// money writes reais the way the game's screens do (types.ts, money): R$ 60 mil,
// R$ 1,5 mi, with non-breaking spaces so a value never splits across lines.
func money(n int) string {
	a := n
	if a < 0 {
		a = -a
	}
	var s string
	switch {
	case a >= 1_000_000:
		s = decimal((a+5_000)/10_000, 2) + " mi" // hundredths of a million
	case a >= 1000:
		s = decimal((a+50)/100, 1) + " mil" // tenths of a thousand
	default:
		s = group(a)
	}
	if n < 0 {
		return "−R$ " + s
	}
	return "R$ " + s
}

// decimal writes v / 10^places in pt-BR, without trailing zeros: 150 → "1,5".
func decimal(v, places int) string {
	unit := 1
	for range places {
		unit *= 10
	}
	frac := strings.TrimRight(fmt.Sprintf("%0*d", places, v%unit), "0")
	if frac == "" {
		return group(v / unit)
	}
	return group(v/unit) + "," + frac
}

// group writes a whole number with pt-BR thousands dots: 1234 → "1.234".
func group(v int) string {
	s := strconv.Itoa(v)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "." + s[i:]
	}
	return s
}

var _ games.Glancer = (*Game)(nil)
