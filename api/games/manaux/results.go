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

// MatchOutcome is how a finished match ended, nil while it is going. Places follow the
// ranking (worth, then cash; exact ties share a place), then the bankrupt, whoever went
// out last first. Scores are worth in reais (0 for the bankrupt).
func MatchOutcome(s *State) *games.Outcome {
	if s.Phase != PhaseOver {
		return nil
	}
	o := &games.Outcome{Ranked: true, Earned: map[string][]string{}}
	places := s.places()
	for _, p := range s.Players {
		score := int64(s.Worth(p.ID))
		won := places[p.ID] == 1
		o.Results = append(o.Results, games.Result{UserID: p.ID, Place: places[p.ID], Won: won, Score: &score})
		if earned := s.earned(p.ID, won); len(earned) > 0 {
			o.Earned[p.ID] = earned
		}
	}
	o.Summary = s.summary(places)
	return o
}

// places is each player's place: 1 plus how many players finished strictly ahead.
func (s *State) places() map[string]int {
	places := map[string]int{}
	for i := range s.Players {
		place := 1
		for j := range s.Players {
			if s.ahead(&s.Players[j], &s.Players[i]) {
				place++
			}
		}
		places[s.Players[i].ID] = place
	}
	return places
}

// ahead reports whether a finished strictly ahead of b. Survivors go by worth, then cash
// (the winner is picked the same way, so they always place first); the bankrupt come
// after them, whoever went out later first. Bankruptcies from before OutSeq was kept
// (0) all came before the recorded ones, and share a place.
func (s *State) ahead(a, b *Player) bool {
	switch {
	case a.Out != b.Out:
		return !a.Out
	case a.Out:
		return a.OutSeq > b.OutSeq
	}
	if wa, wb := s.Worth(a.ID), s.Worth(b.ID); wa != wb {
		return wa > wb
	}
	return a.Cash > b.Cash
}

// earned is which achievements player id earned in this finished match, in the order
// of the list.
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
func (s *State) summary(places map[string]int) string {
	winners, out, best := 0, 0, 0
	for _, p := range s.Players {
		if places[p.ID] == 1 {
			winners++
			best = s.Worth(p.ID)
		}
		if p.Out {
			out++
		}
	}
	top := "vitória"
	if winners > 1 {
		top = "empate no 1º lugar"
	}
	top += " com " + roughReais(best) + " de patrimônio"
	switch s.endReason() {
	case "last":
		if out == 1 {
			return fmt.Sprintf("Último de pé: o outro jogador faliu na rodada %d", s.Round)
		}
		return fmt.Sprintf("Último de pé: os outros %d jogadores faliram até a rodada %d", out, s.Round)
	case "host":
		return fmt.Sprintf("O host encerrou na rodada %d de %d: %s", s.Round, s.MaxRounds, top)
	}
	return fmt.Sprintf("Fim das %d rodadas: %s", s.MaxRounds, top)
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
