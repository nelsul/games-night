package linguapresa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

var (
	_ games.Resulter = (*Game)(nil)
	_ games.Achiever = (*Game)(nil)
)

// teamNames name the teams by position, as the site does (teamNames in
// web/src/lib/games/linguapresa/types.ts).
var teamNames = []string{"Rosa", "Dourado", "Verde", "Ciano", "Roxo", "Coral", "Azul", "Lima"}

func teamName(i int) string { return teamNames[i%len(teamNames)] }

// Achievement ids. Each is stored for every player who earns it: never rename or reuse one.
const (
	achRapidFire  = "metralhadora-de-dicas"
	achCleanSheet = "ficha-limpa"
	achSnitch     = "dedo-duro"
	achTongueTied = "travou-a-lingua"
	achRout       = "lavada"
	achByAThread  = "por-um-fio"
	achComeback   = "virada"
	achInTheRed   = "no-vermelho"
)

// What the achievements ask for.
const (
	rapidFireHits   = 8 // hits in one turn, as the narrator
	cleanSheetHits  = 5 // hits over the match as the narrator, without a single buzz
	snitchBuzzes    = 3 // "Proibida!" taps that counted
	routMargin      = 5 // points ahead of the second best team
	comebackDeficit = 3 // points behind the leader at the end of a turn
)

var achievements = []games.Achievement{
	{ID: achRapidFire, Name: "Metralhadora de dicas",
		Description: fmt.Sprintf("Como narrador, faça seu time acertar %d palavras ou mais num só turno.", rapidFireHits)},
	{ID: achCleanSheet, Name: "Ficha limpa",
		Description: fmt.Sprintf(`Como narrador, faça %d acertos ou mais na partida sem levar nenhum "Proibida!".`, cleanSheetHits)},
	{ID: achSnitch, Name: "Dedo-duro",
		Description: fmt.Sprintf(`Aperte "Proibida!" %d vezes ou mais numa partida.`, snitchBuzzes)},
	{ID: achTongueTied, Name: "Travou a língua",
		Description: "Narre um turno inteiro sem nenhum acerto."},
	{ID: achRout, Name: "Lavada",
		Description: fmt.Sprintf("Vença com %d pontos ou mais de vantagem sobre o segundo colocado.", routMargin)},
	{ID: achByAThread, Name: "Por um fio",
		Description: "Vença com só 1 ponto de vantagem."},
	{ID: achComeback, Name: "Virada",
		Description: fmt.Sprintf("Vença depois de estar %d pontos ou mais atrás no fim de um turno.", comebackDeficit)},
	{ID: achInTheRed, Name: "No vermelho",
		Description: "Termine a partida com o placar do seu time abaixo de zero."},
}

// Achievements are Língua Presa's own achievements; the hub adds the ones every game has.
func (*Game) Achievements() []games.Achievement { return slices.Clone(achievements) }

// Outcome is how the room's open match ended, or nil when it isn't over (or there is none).
// It reads the end state and the match's action log in one row: the log tells who narrated
// each turn and how it went, which the state no longer keeps. Everything it reports was
// already public at the table; the card on the table is gone once a match is over.
func (*Game) Outcome(ctx context.Context, q games.Querier, roomID string) (*games.Outcome, error) {
	var state, actions []byte
	err := q.QueryRow(ctx, `
		SELECT m.state, COALESCE((
			SELECT jsonb_agg(jsonb_build_object('user', a.user_id, 'action', a.action) ORDER BY a.seq)
			FROM linguapresa.actions a WHERE a.match_id = m.id), '[]')
		FROM linguapresa.matches m
		WHERE m.room_id = $1 AND m.closed_at IS NULL AND m.state->>'phase' = 'over'`, roomID).Scan(&state, &actions)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(state, &s); err != nil {
		return nil, fmt.Errorf("decode match state: %w", err)
	}
	var log []logged
	if err := json.Unmarshal(actions, &log); err != nil {
		return nil, fmt.Errorf("decode match actions: %w", err)
	}
	return outcomeOf(&s, log), nil
}

// logged is one row of linguapresa.actions: who did what, in the order it happened.
type logged struct {
	User   string `json:"user"`
	Action Action `json:"action"`
}

// turnLog is one turn as the log tells it.
type turnLog struct {
	narrator     string
	hits, buzzes int
}

// history is what the log tells about a match beyond its end state.
type history struct {
	turns    []turnLog
	buzzesBy map[string]int // "Proibida!" taps that counted, by who tapped
	// behind is, by team, the most points it trailed the leading team by when a turn ended.
	behind []int
	// score is every team's score replayed from the log; it matches the state's.
	score []int
}

// replay goes through a match's log the way Apply and Adjust went through it.
func replay(s *State, log []logged) history {
	h := history{buzzesBy: map[string]int{}, behind: make([]int, len(s.Teams)), score: make([]int, len(s.Teams))}
	cur, team := -1, -1 // the turn being played, and its team
	for _, l := range log {
		switch l.Action.Type {
		case "start": // only the narrator starts a turn
			h.turns = append(h.turns, turnLog{narrator: l.User})
			cur, team = len(h.turns)-1, s.TeamOf(l.User)
		case "hit":
			if cur >= 0 && team >= 0 {
				h.turns[cur].hits++
				h.score[team]++
			}
		case "buzz":
			if cur >= 0 && team >= 0 {
				h.turns[cur].buzzes++
				h.buzzesBy[l.User]++
				h.score[team]--
			}
		case "score": // the host fixing a team's score
			if t := l.Action.Team; t >= 0 && t < len(h.score) {
				h.score[t] += l.Action.Delta
			}
		case "next", "skip_turn": // the table moves on, after any fix to the turn's score
			for i := range h.score {
				h.behind[i] = max(h.behind[i], bestOther(h.score, i)-h.score[i])
			}
		}
	}
	return h
}

// bestOther is the best score among the teams other than team.
func bestOther(score []int, team int) int {
	best, seen := 0, false
	for i, sc := range score {
		if i != team && (!seen || sc > best) {
			best, seen = sc, true
		}
	}
	return best
}

// outcomeOf sums up a finished match from its end state and its log; nil if it isn't over.
// Teams place by score and ties share a place. A match where every team ties has no winner.
func outcomeOf(s *State, log []logged) *games.Outcome {
	if s.Phase != PhaseOver || len(s.Teams) == 0 {
		return nil
	}
	winners := s.Winners()
	draw := len(winners) == len(s.Teams)
	score := make([]int, len(s.Teams))
	for i, t := range s.Teams {
		score[i] = t.Score
	}
	place := func(t int) int {
		p := 1
		for _, sc := range score {
			if sc > score[t] {
				p++
			}
		}
		return p
	}
	won := func(t int) bool { return !draw && place(t) == 1 }

	out := &games.Outcome{Ranked: true, Summary: summary(s, winners), Earned: map[string][]string{}}
	for _, p := range s.Players {
		r := games.Result{UserID: p}
		if t := s.TeamOf(p); t >= 0 {
			sc := int64(score[t])
			r.Place, r.Won, r.Team, r.Score = place(t), won(t), "Time "+teamName(t), &sc
		}
		out.Results = append(out.Results, r)
	}

	h := replay(s, log)
	type narration struct{ turns, hits, buzzed, best, blanks int }
	narrated := map[string]*narration{}
	for _, tl := range h.turns {
		n := narrated[tl.narrator]
		if n == nil {
			n = &narration{}
			narrated[tl.narrator] = n
		}
		n.turns++
		n.hits += tl.hits
		n.buzzed += tl.buzzes
		n.best = max(n.best, tl.hits)
		if tl.hits == 0 {
			n.blanks++
		}
	}
	for _, p := range s.Players {
		t := s.TeamOf(p)
		if t < 0 {
			continue
		}
		margin := score[t] - bestOther(score, t)
		n := narrated[p]
		if n == nil {
			n = &narration{}
		}
		var ids []string
		for _, a := range []struct {
			id string
			ok bool
		}{
			{achRapidFire, n.best >= rapidFireHits},
			{achCleanSheet, n.turns > 0 && n.hits >= cleanSheetHits && n.buzzed == 0},
			{achSnitch, h.buzzesBy[p] >= snitchBuzzes},
			{achTongueTied, n.blanks > 0},
			{achRout, margin >= routMargin},
			{achByAThread, margin == 1},
			{achComeback, won(t) && h.behind[t] >= comebackDeficit},
			{achInTheRed, score[t] < 0},
		} {
			if a.ok {
				ids = append(ids, a.id)
			}
		}
		if len(ids) > 0 {
			out.Earned[p] = ids
		}
	}
	return out
}

// summary is the match in one line, like "Time Rosa venceu por 12 a 9".
func summary(s *State, winners []int) string {
	best := s.Teams[winners[0]].Score
	if len(winners) > 1 {
		names := make([]string, len(winners))
		for i, w := range winners {
			names[i] = teamName(w)
		}
		return fmt.Sprintf("Empate entre os times %s, com %s", joinPT(names), points(best))
	}
	w := winners[0]
	if len(s.Teams) == 2 {
		return fmt.Sprintf("Time %s venceu por %d a %d", teamName(w), best, s.Teams[1-w].Score)
	}
	return fmt.Sprintf("Time %s venceu com %s", teamName(w), points(best))
}

// points is a score in words: "1 ponto", "7 pontos".
func points(n int) string {
	if n == 1 || n == -1 {
		return fmt.Sprintf("%d ponto", n)
	}
	return fmt.Sprintf("%d pontos", n)
}

// joinPT lists names the Portuguese way: "Rosa, Verde e Azul".
func joinPT(names []string) string {
	if len(names) < 2 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:len(names)-1], ", ") + " e " + names[len(names)-1]
}
