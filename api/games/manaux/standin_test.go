package manaux

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/nelsul/games-night/api/games"
)

const still = StandInAfter

func types(events []Event) []string {
	var out []string
	for _, e := range events {
		out = append(out, e.Type)
	}
	return out
}

// Nobody has moved for a minute: the host plays p1's turn, in as many steps as there are
// things to watch, without waiting again until it ends.
func TestStandInPlaysTheTurnOfSomeoneAway(t *testing.T) {
	s := started(t, 3)
	s.Turn = 1
	s.beginTurn()
	if err := StandIn(s, "p0", still-time.Second, rng(3)); err == nil {
		t.Fatal("played before the minute was over")
	}
	if err := StandIn(s, "p1", still, rng(3)); err == nil {
		t.Fatal("the host played for themselves")
	}
	idle := still
	for step := 0; s.cur().ID == "p1"; step++ {
		if step > 20 {
			t.Fatalf("the turn never ended: phase %s", s.Phase)
		}
		before := s.Seq
		if err := StandIn(s, "p0", idle, rng(uint64(step))); err != nil {
			t.Fatal(err)
		}
		if news := s.since(before); news[0].Type != "cover" || news[0].Player != "p1" {
			t.Fatalf("the story doesn't say who played: %v", types(news))
		}
		idle = 0
	}
	// The next turn is someone else's: the minute counts again.
	if s.Cover != "" || s.cur().ID != "p2" {
		t.Fatalf("cover %q, turn %s", s.Cover, s.cur().ID)
	}
	if err := StandIn(s, "p0", 0, rng(1)); err == nil {
		t.Fatal("no wait for the next player")
	}
}

func TestStandInPicksCharacters(t *testing.T) {
	s, _ := Setup(players(4), 20, rng(1), t0)
	s.Bots = []string{"p3"}
	must(t, s, "p1", Action{Type: "pick", Char: "boto"})
	if v := coverFor(s, "p0", 20*time.Second); v == nil || v.Why != WaitPick || !slices.Equal(v.Who, []string{"p2"}) || v.WaitMS != 40_000 {
		t.Fatalf("cover %+v", v)
	}
	if err := StandIn(s, "p0", still, rng(1)); err != nil {
		t.Fatal(err)
	}
	if s.Players[2].Char == "" || s.Players[0].Char != "" || s.Players[3].Char != "" {
		t.Fatalf("players %+v", s.Players)
	}
	// Now the table only waits on the host (and a bot, which picks by itself).
	if v := coverFor(s, "p0", still); v != nil {
		t.Fatalf("cover %+v", v)
	}
	if err := StandIn(s, "p0", still, rng(1)); err == nil {
		t.Fatal("picked for the host")
	}
}

// An offer nobody answers is turned down, even one a bot would take, and the turn it was
// holding isn't played for them.
func TestStandInTurnsDownAnOldOffer(t *testing.T) {
	s := started(t, 3)
	owns(s, "p0", 6, 8)
	owns(s, "p1", 9)
	must(t, s, "p0", Action{Type: "offer", To: "p1", GiveMoney: 900 * K, GetSpaces: []int{9}})
	if err := StandIn(s, "p2", still, rng(1)); err != nil {
		t.Fatal(err)
	}
	if s.Trade != nil || s.Owner[9] != "p1" || s.Phase != PhaseRoll || s.cur().ID != "p0" {
		t.Fatalf("trade %+v owner %s phase %s", s.Trade, s.Owner[9], s.Phase)
	}
	// p0 was only waiting for the answer: they get a minute of their own.
	if err := StandIn(s, "p2", 0, rng(1)); err == nil {
		t.Fatal("played for p0 right away")
	}

	// The offer is to whoever plays now: one tap answers it and plays on.
	must(t, s, "p1", Action{Type: "offer", To: "p0", GiveMoney: 10 * K})
	if err := StandIn(s, "p2", still, rng(1)); err != nil {
		t.Fatal(err)
	}
	if s.Trade != nil || s.Dice == [2]int{} {
		t.Fatalf("trade %+v dice %v", s.Trade, s.Dice)
	}
}

// A debt: everything that must go to pay it goes in one step, and bankruptcy only comes
// when nothing covers it.
func TestStandInPaysADebt(t *testing.T) {
	debt := func(amount int) *State {
		s := started(t, 3)
		owns(s, "p0", 37, 39, 5)
		s.Players[0].Cash = 0
		s.Phase = PhaseDebt
		s.Debt = &Debt{To: "p1", Amount: amount, Reason: "Aluguel"}
		return s
	}
	s := debt(300 * K)
	if err := StandIn(s, "p1", still, rng(1)); err != nil {
		t.Fatal(err)
	}
	if s.Debt != nil || s.Players[0].Out || s.Players[1].Cash != StartCash+300*K {
		t.Fatalf("debt %+v out %v p1 %d", s.Debt, s.Players[0].Out, s.Players[1].Cash)
	}
	s = debt(5000 * K)
	if err := StandIn(s, "p1", still, rng(1)); err != nil {
		t.Fatal(err)
	}
	if !s.Players[0].Out || s.cur().ID != "p1" {
		t.Fatalf("out %v turn %s", s.Players[0].Out, s.cur().ID)
	}
}

// A stand-in never gambles, saves or proposes trades with someone else's money, and whole
// matches played that way still end.
func TestStandInLeavesBetsAndOffersAlone(t *testing.T) {
	for seed := uint64(1); seed <= 12; seed++ {
		n := 2 + int(seed%5)
		s, _ := Setup(players(n), 12, rng(seed), t0)
		r := rng(seed * 7)
		// "host" is nobody at the table, so everyone is away.
		for step := 0; s.Phase != PhaseOver; step++ {
			if step > 5000 {
				t.Fatalf("seed %d: never ended (round %d, phase %s)", seed, s.Round, s.Phase)
			}
			before := s.Seq
			if err := StandIn(s, "host", still, r); err != nil {
				t.Fatalf("seed %d: %v (phase %s)", seed, err, s.Phase)
			}
			for _, e := range s.since(before) {
				if e.Type == "tigrinho" || e.Type == "deposit" || e.Type == "offer" {
					t.Fatalf("seed %d: a stand-in did %s", seed, e.Type)
				}
			}
		}
		if err := StandIn(s, "host", still, r); err == nil {
			t.Fatal("played after the end")
		}
	}
}

// In a short match the later someone plays in the round, the more they start with; in the
// longer ones everyone starts the same.
func TestShortMatchesPayWhoPlaysLater(t *testing.T) {
	for _, rounds := range RoundChoices {
		for seed := uint64(1); seed <= 6; seed++ {
			s, err := Setup(players(6), rounds, rng(seed), t0)
			if err != nil {
				t.Fatal(err)
			}
			for k := range s.Players {
				want := StartCash
				if rounds == ShortRounds {
					want += k * 50 * K
				}
				if p := s.Players[(s.First+k)%6]; p.Cash != want {
					t.Fatalf("%d rounds: place %d starts with %d, want %d", rounds, k+1, p.Cash, want)
				}
			}
		}
	}
}

// The history keeps going back after the pawns' steps are dropped from the older part.
func TestOldEventsLoseOnlyTheSteps(t *testing.T) {
	s := started(t, 2)
	for range 100 {
		s.log(Event{Type: "roll"})
		s.log(Event{Type: "move"})
		s.log(Event{Type: "land"})
	}
	if len(s.Events) > keepStory {
		t.Fatalf("%d events kept", len(s.Events))
	}
	old := s.Events[:len(s.Events)-keepEvents]
	if len(old) < 50 || slices.ContainsFunc(old, func(e Event) bool { return e.Type != "roll" && e.Type != "turn" && e.Type != "begin" }) {
		t.Fatalf("old events: %v", types(old))
	}
	if !slices.Equal(types(s.Events[len(s.Events)-3:]), []string{"roll", "move", "land"}) {
		t.Fatal("the newest events must be whole")
	}
}

// Through the database: only the host may ask, only once the last move is a minute old,
// and the view tells how long is left.
func TestCoverThroughTheDatabase(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	g := New()
	var room string
	if err := db.QueryRow(ctx, `INSERT INTO public.rooms DEFAULT VALUES RETURNING id::text`).Scan(&room); err != nil {
		t.Fatal(err)
	}
	people := make([]string, 2)
	for i := range people {
		if err := db.QueryRow(ctx, `INSERT INTO public.users DEFAULT VALUES RETURNING id::text`).Scan(&people[i]); err != nil {
			t.Fatal(err)
		}
	}
	host, away := people[0], people[1]
	inTx := func(f func(tx pgx.Tx) error) error { return pgx.BeginFunc(ctx, db, f) }
	act := func(user, action string) error {
		return inTx(func(tx pgx.Tx) error {
			return g.Act(games.WithHost(ctx, host), tx, room, user, json.RawMessage(action), time.Now())
		})
	}
	if err := inTx(func(tx pgx.Tx) error { return g.Start(ctx, tx, room, people, nil, time.Now()) }); err != nil {
		t.Fatal(err)
	}
	if err := act(host, `{"type":"pick","char":"boto"}`); err != nil {
		t.Fatal(err)
	}
	cover := func() *CoverView {
		t.Helper()
		v, err := g.View(ctx, db, room, host)
		if err != nil {
			t.Fatal(err)
		}
		return v.(View).Cover
	}
	if c := cover(); c == nil || c.Why != WaitPick || c.WaitMS < 50_000 || c.WaitMS > 60_000 {
		t.Fatalf("cover %+v", c)
	}
	if err := act(host, `{"type":"cover"}`); err == nil {
		t.Fatal("covered right after a move")
	}
	if _, err := db.Exec(ctx, `UPDATE manaux.matches SET updated_at = now() - interval '61 seconds' WHERE room_id = $1`, room); err != nil {
		t.Fatal(err)
	}
	if c := cover(); c == nil || c.WaitMS != 0 {
		t.Fatalf("cover %+v", c)
	}
	if err := act(away, `{"type":"cover"}`); err == nil {
		t.Fatal("someone who isn't the host covered")
	}
	if err := act(host, `{"type":"cover","seq":-1}`); err == nil {
		t.Fatal("covered for another moment")
	}
	if err := act(host, fmt.Sprintf(`{"type":"cover","seq":%d}`, cover().Seq)); err != nil {
		t.Fatal(err)
	}
	s, err := current(ctx, db, room)
	if err != nil || s.Phase != PhaseRoll || s.player(away).Char == "" {
		t.Fatalf("%v, phase %s", err, s.Phase)
	}

	// A bot's constructions are several moves of the log in one step.
	owns(s, away, 1, 3)
	s.Turn, s.Phase = 1, PhaseRoll
	state, _ := json.Marshal(s)
	if _, err := db.Exec(ctx, `UPDATE manaux.matches SET state = $2 WHERE room_id = $1`, room, state); err != nil {
		t.Fatal(err)
	}
	if err := inTx(func(tx pgx.Tx) error {
		acted, _, err := g.BotStepPaced(ctx, tx, room, []string{away}, time.Now())
		if err == nil && !acted {
			t.Fatal("the bot did nothing")
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if s, _ = current(ctx, db, room); s.Level[1]+s.Level[3] < 2 {
		t.Fatalf("levels %d and %d", s.Level[1], s.Level[3])
	}
}

// A second tap on the host's button, or one that crosses a move, is about a moment that is
// gone: it must not play for the next person.
func TestStandInIsForOneMoment(t *testing.T) {
	s := started(t, 3)
	s.Turn = 1
	s.beginTurn()
	seen := coverFor(s, "p0", still).Seq
	if err := s.sameMoment(seen); err != nil {
		t.Fatal(err)
	}
	if err := StandIn(s, "p0", still, rng(3)); err != nil {
		t.Fatal(err)
	}
	if s.sameMoment(seen) == nil {
		t.Fatal("the same request counted twice")
	}
	if s.sameMoment(0) == nil {
		t.Fatal("a request for no moment counted")
	}
}
