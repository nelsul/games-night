package manaux

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

// How a finished match ended (games.Resulter) and Banco Manaux's own achievements
// (games.Achiever). Everything used here is public at the end of a match: worth,
// spaces, constructions, the cofrinho, who is stuck in traffic, and the news of
// bankruptcies, Tigrinho prizes and the ranking. Hands and decks never come in.

var (
	_ games.Resulter = (*Game)(nil)
	_ games.Achiever = (*Game)(nil)
)

// Achievement ids are stored for every player who earns one: never rename or reuse them.
const (
	AchLastStanding = "quebrou-a-banca"
	AchMagnate      = "magnata-do-amazonas"
	AchSkyline      = "skyline-da-ponta-negra"
	AchPort         = "dono-do-porto"
	AchSavings      = "poupanca-de-vo"
	AchJackpot      = "o-tigrinho-pagou"
	AchComeback     = "virada-no-igarape"
	AchJail         = "preso-na-djalma"
)

const (
	SavingsCofre = 500 * K // the cofrinho at the end for the Poupança de Vó
	groupLuxo    = 7       // Ponta Negra and Adrianópolis
)

var achievements = []games.Achievement{
	{ID: AchLastStanding, Name: "Quebrou a Banca", Description: "Vença levando todos os outros jogadores à falência."},
	{ID: AchMagnate, Name: "Magnata do Amazonas", Description: "Vença com pelo menos o dobro do patrimônio do segundo colocado."},
	{ID: AchSkyline, Name: "Skyline da Ponta Negra", Description: "Termine a partida com prédio na Ponta Negra e em Adrianópolis."},
	{ID: AchPort, Name: "Dono do Porto", Description: "Termine a partida com os quatro transportes: Balsa, Recreio, Catraia e Aeroporto."},
	{ID: AchSavings, Name: "Poupança de Vó", Description: "Termine a partida com pelo menos " + Reais(SavingsCofre) + " no Cofrinho CDB."},
	{ID: AchJackpot, Name: "O Tigrinho Pagou", Description: "Tire três 6 no Tigrinho."},
	{ID: AchComeback, Name: "Virada no Igarapé", Description: "Vença depois de ter começado uma rodada com menos da metade do patrimônio do líder."},
	{ID: AchJail, Name: "Preso na Djalma Batista", Description: "Termine a partida ainda preso no trânsito da Djalma Batista."},
}

// Achievements are Banco Manaux's own achievements; the hub adds its own (first match,
// first win, veteran).
func (*Game) Achievements() []games.Achievement { return slices.Clone(achievements) }

// Outcome is how the room's open match ended; nil when there is none or it is still going.
func (*Game) Outcome(ctx context.Context, q games.Querier, roomID string) (*games.Outcome, error) {
	var state []byte
	err := q.QueryRow(ctx, `SELECT state FROM manaux.matches WHERE room_id = $1 AND closed_at IS NULL`, roomID).Scan(&state)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	} else if err != nil {
		return nil, err
	}
	var s State
	if err := json.Unmarshal(state, &s); err != nil {
		return nil, err
	}
	s.upgrade()
	return MatchOutcome(&s), nil
}

// MatchOutcome is how a finished match ended, nil while it is going. It agrees with the
// end screen: the winner it names places first and is the only one who wins, the other
// survivors follow in Ranking order (worth, then cash, then seat), then the bankrupt,
// whoever went out last first. A match the host ended early ("Terminar agora") isn't
// ranked: nobody places or wins, so a host can't hand out wins, or the achievements for
// winning, by ending the match right after it starts. Scores are worth in reais (0 for
// the bankrupt).
func MatchOutcome(s *State) *games.Outcome {
	if s.Phase != PhaseOver {
		return nil
	}
	reason := s.endReason()
	o := &games.Outcome{Ranked: reason != "host", Earned: map[string][]string{}}
	places := s.places()
	for _, p := range s.Players {
		score := int64(s.Worth(p.ID))
		place, won := 0, false
		if o.Ranked {
			place, won = places[p.ID], p.ID == s.Winner
		}
		o.Results = append(o.Results, games.Result{UserID: p.ID, Place: place, Won: won, Score: &score})
		if earned := s.earned(p.ID, won); len(earned) > 0 {
			o.Earned[p.ID] = earned
		}
	}
	o.Summary = s.summary(reason)
	return o
}

// places is each player's place. The winner the end screen names is 1 (finish picked
// them as Ranking()[0]), then the other survivors in Ranking order, one place each: seat
// order breaks exact ties, as it did for the winner. The bankrupt come after them,
// whoever went out later first; bankruptcies from before OutSeq was kept (0) all came
// before the recorded ones, and share a place.
func (s *State) places() map[string]int {
	order := s.Ranking()
	if i := slices.Index(order, s.Winner); i > 0 {
		order = slices.Insert(slices.Delete(order, i, i+1), 0, s.Winner)
	}
	places := map[string]int{}
	for i, id := range order {
		places[id] = i + 1
	}
	for _, p := range s.Players {
		if !p.Out {
			continue
		}
		place := len(order) + 1
		for _, q := range s.Players {
			if q.Out && q.OutSeq > p.OutSeq {
				place++
			}
		}
		places[p.ID] = place
	}
	return places
}

// earned is which achievements player id earned in this finished match, in the order
// of the list. won is whether they won it, as the Outcome says: only the winner, and
// nobody when the host ended it, so the achievements for winning follow the same rule.
func (s *State) earned(id string, won bool) []string {
	p := s.player(id)
	alive := !p.Out
	var out []string
	for _, a := range []struct {
		id string
		ok bool
	}{
		{AchLastStanding, won && alive && len(s.active()) == 1 && len(s.Players) > 1},
		{AchMagnate, won && s.Worth(id) > 0 && s.Worth(id) >= 2*s.richestBut(id)},
		{AchSkyline, alive && s.skyline(id)},
		{AchPort, alive && s.countKind(id, KindBoat) == spacesOf(KindBoat)},
		{AchSavings, alive && p.Cofre >= SavingsCofre},
		{AchJackpot, p.Jackpots > 0},
		{AchComeback, won && p.Underdog},
		{AchJail, alive && p.InJail},
	} {
		if a.ok {
			out = append(out, a.id)
		}
	}
	return out
}

// richestBut is the worth of the richest player other than id (the bankrupt are worth 0).
func (s *State) richestBut(id string) int {
	best := 0
	for _, p := range s.Players {
		if p.ID != id {
			best = max(best, s.Worth(p.ID))
		}
	}
	return best
}

// markUnderdogs notes, as a round starts, who is worth less than half the leader: one of
// them winning is a Virada no Igarapé.
func (s *State) markUnderdogs() {
	r := s.Ranking()
	if len(r) < 2 {
		return
	}
	lead := s.Worth(r[0])
	for _, id := range r[1:] {
		if 2*s.Worth(id) < lead {
			s.player(id).Underdog = true
		}
	}
}

// skyline reports whether id has a prédio on every space of the Luxo group.
func (s *State) skyline(id string) bool {
	for _, i := range s.groupSpaces(groupLuxo) {
		if s.Owner[i] != id || s.Level[i] < MaxLevel {
			return false
		}
	}
	return true
}

// spacesOf is how many spaces of a kind the board has.
func spacesOf(kind string) int {
	n := 0
	for _, sp := range Board {
		if sp.Kind == kind {
			n++
		}
	}
	return n
}

// endReason is why the match ended: "last" (one player left), "rounds" or "host".
func (s *State) endReason() string {
	for _, e := range slices.Backward(s.Events) {
		if e.Type == "over" {
			return e.Text
		}
	}
	switch {
	case len(s.active()) == 1:
		return "last"
	case s.Round >= s.MaxRounds:
		return "rounds"
	}
	return "host"
}

// summary is one public line for the match history. The game doesn't know people's
// names, so it tells the story without them.
func (s *State) summary(reason string) string {
	out := 0
	for _, p := range s.Players {
		if p.Out {
			out++
		}
	}
	lead := roughReais(s.Worth(s.Winner)) + " de patrimônio"
	switch reason {
	case "last":
		if out == 1 {
			return fmt.Sprintf("Último de pé: o outro jogador faliu na rodada %d", s.Round)
		}
		return fmt.Sprintf("Último de pé: os outros %d jogadores faliram até a rodada %d", out, s.Round)
	case "host":
		return fmt.Sprintf("O host encerrou na rodada %d de %d, fora do ranking: líder com %s", s.Round, s.MaxRounds, lead)
	}
	return fmt.Sprintf("Fim das %d rodadas: vitória com %s", s.MaxRounds, lead)
}

// roughReais writes an amount in few characters, like the web's money(): R$ 3,21 mi,
// R$ 870 mil.
func roughReais(n int) string {
	if n < K {
		return "R$ " + itoa(n)
	}
	if n < 1000*K-K/2 {
		return "R$ " + itoa((n+K/2)/K) + " mil"
	}
	c := (n + 5*K) / (10 * K) // hundredths of a million
	mi := itoa(c / 100)
	switch f := c % 100; {
	case f%10 == 0 && f != 0:
		mi += "," + itoa(f/10)
	case f != 0:
		mi += fmt.Sprintf(",%02d", f)
	}
	return "R$ " + mi + " mi"
}
