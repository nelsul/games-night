package backdoor

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

var (
	_ games.Resulter = (*Game)(nil)
	_ games.Achiever = (*Game)(nil)
)

// Outcome is how the room's open match ended; nil while it is still being played, or when
// the room has none.
func (*Game) Outcome(ctx context.Context, q games.Querier, roomID string) (*games.Outcome, error) {
	var state []byte
	err := q.QueryRow(ctx, `SELECT state FROM backdoor.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(state, &s); err != nil {
		return nil, err
	}
	return OutcomeOf(&s), nil
}

// OutcomeOf sums up a finished match: one team wins and everyone on it shares first place.
// It only uses what the end of a match shows the whole table (roles, the guess, every
// proposal with its votes, and each sprint's squad and backdoor count), never who pushed
// what. Nil until the match is over.
func OutcomeOf(s *State) *games.Outcome {
	if s.Phase != PhaseOver {
		return nil
	}
	o := &games.Outcome{Ranked: true, Summary: summary(s), Earned: map[string][]string{}}
	for _, p := range s.Players {
		team := teamOf(s.Roles[p])
		r := games.Result{UserID: p, Place: 2, Won: team == s.Winner, Team: teamNames[team]}
		if r.Won {
			r.Place = 1
		}
		o.Results = append(o.Results, r)
		for _, a := range achievements {
			if a.earned(s, p) {
				o.Earned[p] = append(o.Earned[p], a.ID)
			}
		}
	}
	return o
}

func teamOf(r Role) string {
	if r.IsHacker() {
		return "hackers"
	}
	return "devs"
}

var teamNames = map[string]string{"devs": "Devs", "hackers": "Hackers"}

func summary(s *State) string {
	switch s.Reason {
	case "rollbacks":
		return fmt.Sprintf("Os hackers venceram com %d rollbacks", s.rollbacks())
	case "meetings":
		return fmt.Sprintf("Os hackers venceram: %d reuniões seguidas sem decisão", MaxFailedMeetings)
	case "guess":
		return "Os hackers venceram: a Engenharia Social achou o Analista"
	case "guess_missed":
		return fmt.Sprintf("Os devs venceram com %d deploys e a Engenharia Social errou o palpite", s.deploys())
	}
	if s.Winner == "devs" {
		return "Os devs venceram"
	}
	return "Os hackers venceram"
}

func (*Game) Achievements() []games.Achievement {
	out := make([]games.Achievement, len(achievements))
	for i, a := range achievements {
		out[i] = a.Achievement
	}
	return out
}

// achievement is one of Backdoor's achievements and its rule, checked on a finished match.
// Rules may only look at what the end of the match shows everyone (see OutcomeOf).
type achievement struct {
	games.Achievement
	earned func(s *State, p string) bool
}

// The ids are stored for every player who earns one: never rename or reuse them.
var achievements = []achievement{
	{
		games.Achievement{ID: "analista-invisivel", Name: "Analista Invisível",
			Description: "Seja o Analista de Segurança e vença sem a Engenharia Social te achar."},
		func(s *State, p string) bool { return s.Roles[p] == Analyst && s.Winner == "devs" },
	},
	{
		games.Achievement{ID: "isca-perfeita", Name: "Isca Perfeita",
			Description: "Sendo dev, leve o palpite da Engenharia Social no lugar do Analista."},
		func(s *State, p string) bool {
			return s.Guess == p && !s.Roles[p].IsHacker() && s.Roles[p] != Analyst
		},
	},
	{
		games.Achievement{ID: "deploy-de-sexta", Name: "Deploy de Sexta",
			Description: "Vença pelos devs depois de levar dois rollbacks."},
		func(s *State, p string) bool {
			return !s.Roles[p].IsHacker() && s.Winner == "devs" && s.rollbacks() == ToWin-1
		},
	},
	{
		games.Achievement{ID: "code-review-implacavel", Name: "Code Review Implacável",
			Description: "Sendo Dev ou Product Owner, acerte todos os votos (3 ou mais): aprove squads limpos e barre os que têm hacker."},
		perfectReviewer,
	},
	{
		games.Achievement{ID: "phishing-certeiro", Name: "Phishing Certeiro",
			Description: "Como Engenharia Social, ache o Analista no palpite final."},
		func(s *State, p string) bool { return s.Roles[p] == SocialEngineer && s.Reason == "guess" },
	},
	{
		games.Achievement{ID: "podia-ser-um-email", Name: "Podia Ser um E-mail",
			Description: "Vença pelos hackers com 5 reuniões seguidas sem decisão."},
		func(s *State, p string) bool { return s.Roles[p].IsHacker() && s.Reason == "meetings" },
	},
	{
		games.Achievement{ID: "hacker-paz-e-amor", Name: "Hacker Paz e Amor",
			Description: "Vença pelos hackers entrando em squads, mas sem nenhuma backdoor nas sprints em que você estava."},
		peacefulHacker,
	},
	{
		games.Achievement{ID: "freela-bem-pago", Name: "Freela Bem Pago",
			Description: "Vença como Freelancer, sem nem saber quem eram os outros hackers."},
		func(s *State, p string) bool { return s.Roles[p] == Freelancer && s.Winner == "hackers" },
	},
}

// perfectReviewer: a Dev or Product Owner (who don't know the hackers, unlike the Analyst)
// approved every squad without a hacker and turned down every squad with one, in a match
// with at least 3 votes. Votes are public once a review closes.
func perfectReviewer(s *State, p string) bool {
	if r := s.Roles[p]; (r != Dev && r != ProductOwner) || len(s.Proposals) < 3 {
		return false
	}
	for _, pr := range s.Proposals {
		vote, ok := pr.Votes[p]
		clean := !slices.ContainsFunc(pr.Squad, func(x string) bool { return s.Roles[x].IsHacker() })
		if !ok || vote != clean {
			return false
		}
	}
	return true
}

// peacefulHacker: a hacker on the winning side who was in at least one sprint's squad, and
// no sprint they were in had a backdoor. That says they pushed clean, from public facts
// only: each sprint's squad and its backdoor count.
func peacefulHacker(s *State, p string) bool {
	if !s.Roles[p].IsHacker() || s.Winner != "hackers" {
		return false
	}
	in := false
	for _, r := range s.Results {
		if slices.Contains(r.Squad, p) {
			if r.Backdoors > 0 {
				return false
			}
			in = true
		}
	}
	return in
}
