// Package games is the seam between the hub and each game. The hub (package main)
// only knows this interface; every game lives in its own package and its own
// Postgres schema, and never reads the hub's tables beyond foreign keys.
package games

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"regexp"
	"time"

	"github.com/jackc/pgx/v5"
)

// Info is what the hub shows about a game.
type Info struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	MinPlayers int    `json:"min_players"`
	MaxPlayers int    `json:"max_players"`
	Available  bool   `json:"available"`
}

// Querier is satisfied by both a pool and a transaction.
type Querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type Engine interface {
	Info() Info
	// Migrations holds the game's *.sql files. They run, in name order, as the game's
	// own database role (Role) inside its own schema, named after the game's id, and
	// are tracked in <id>.schema_migrations. The role can't touch the hub's tables
	// (beyond pointing at rooms(id) and users(id)) or any other game's schema.
	Migrations() fs.FS
	// CheckOptions validates lobby options sent by the host and returns them normalized.
	CheckOptions(raw json.RawMessage) (json.RawMessage, error)
	// Start deals a new match for players (in seat order).
	Start(ctx context.Context, tx pgx.Tx, roomID string, players []string, options json.RawMessage, now time.Time) error
	// Act applies one player's action to the room's current match.
	Act(ctx context.Context, tx pgx.Tx, roomID, userID string, action json.RawMessage, now time.Time) error
	// View is what userID may see of the room's current match; nil when there is none.
	View(ctx context.Context, q Querier, roomID, userID string) (any, error)
	// Over reports whether the room's current match has ended.
	Over(ctx context.Context, q Querier, roomID string) (bool, error)
	// Stop closes the room's current match (ended early, or the table plays again).
	Stop(ctx context.Context, tx pgx.Tx, roomID string) error
}

type hostKey struct{}

// WithHost marks ctx with the room's host. The hub sets it before calling Act, so a game
// can keep some actions (like fixing the score) to the host.
func WithHost(ctx context.Context, userID string) context.Context {
	return context.WithValue(ctx, hostKey{}, userID)
}

// IsHost reports whether userID hosts the room the action came from.
func IsHost(ctx context.Context, userID string) bool {
	host, _ := ctx.Value(hostKey{}).(string)
	return host != "" && host == userID
}

// BotPlayer is implemented by games whose matches bots can play. BotStep applies at
// most one action by one of the given bots and reports whether a bot acted; the hub
// calls it again (with a pause, so people can follow) until no bot has anything to do.
type BotPlayer interface {
	BotStep(ctx context.Context, tx pgx.Tx, roomID string, bots []string, now time.Time) (bool, error)
}

// BotPacer is a BotPlayer whose moves take a while to show, like dice that tumble and
// a pawn that walks across the board. BotStepPaced is BotStep that also says how long
// the screens need to show what the bot just did; the hub waits that long (at most
// MaxBotPause) on top of its usual pause, so the next bot move doesn't start while
// people are still watching this one.
type BotPacer interface {
	BotPlayer
	BotStepPaced(ctx context.Context, tx pgx.Tx, roomID string, bots []string, now time.Time) (acted bool, pause time.Duration, err error)
}

// Glancer is optional. A game that implements it tells the hub, after every change, who
// must act now and what a lock screen may show about the match. The hub uses it for the
// apps' "sua vez" pushes, their Live Activity (iOS) or live notification (Android), and
// widgets. A lock screen can be seen by anyone at the table, so everything in a Glance must
// be public to the whole table: never a role, a hand, a secret word or a vote.
type Glancer interface {
	// Glance sums up the room's current match; nil when there is none.
	Glance(ctx context.Context, q Querier, roomID string) (*Glance, error)
}

// Glance is a lock-screen summary of a match, in short pt-BR text.
type Glance struct {
	Title  string // e.g. "Rodada 7 de 20"
	Status string // e.g. "Vez de Ana"
	// Waiting maps each player the table is waiting on to the push text they get when
	// they aren't looking, e.g. "Sua vez no Banco Manaux!". Everyone else isn't waited on.
	Waiting map[string]string
	// Shared rows show to everyone; Rows[userID] add public facts about that player (their
	// cash in Banco Manaux, say). A person sees at most 4 rows, shared ones first.
	Shared []Row
	Rows   map[string][]Row
	// Progress of the match from 0 to 1, and when the current timer ends (zero: no timer).
	Progress float64
	EndsAt   time.Time
}

// Row is one label and value on a lock screen, like "Seu saldo" and "R$ 1,2 mi".
type Row struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// Resulter is optional. A game that implements it tells the hub how a match ended: each
// player's result (for match history and, in competitive games, the ranking), a public
// summary, and the game's own achievements each player earned. The hub calls it once per
// match, as the game, in the transaction where it first sees Over report true; the match is
// still the room's open one then (Stop and the next Start haven't closed it yet). Everything
// in an Outcome is public to the whole table: roles may be named only because a finished
// match reveals them anyway.
type Resulter interface {
	// Outcome is the room's open match's ending; nil when there is no finished match.
	Outcome(ctx context.Context, q Querier, roomID string) (*Outcome, error)
}

// Outcome is how a finished match ended.
type Outcome struct {
	// Ranked: the match had winners and losers, so it counts for the game's ranking.
	// Cooperative games report Ranked false and Place 0 for everyone.
	Ranked bool
	// Results has one entry per player, bots included, in seat order.
	Results []Result
	// Summary is one short pt-BR line for the history, like "Os hackers venceram com 3
	// rollbacks" or "O time acertou 4 de 5".
	Summary string
	// Earned is, by user id, the ids of the game's own achievements (Achiever) each player
	// earned in this match. Unknown ids and bots are ignored; earning one again is fine. A
	// match with bots at the table earns no achievements at all, so the hub ignores it then.
	Earned map[string][]string
}

// Result is one player's outcome.
type Result struct {
	UserID string
	// Place is 1 for the winners (who share it), then 2, 3...; 0 when the game doesn't place
	// players (cooperative).
	Place int
	// Won: first place, or on the winning team.
	Won bool
	// Team is the side the player was on, when the game has sides ("Devs", "Time Azul").
	Team string
	// Score is the game's own score for the player, when it has one (money, points).
	Score *int64
}

// Achiever is optional: a game with achievements of its own. Players earn them through
// Outcome.Earned; the hub keeps who has which and shows them, next to the ones every game
// gets from the hub (first match, first win, veteran).
type Achiever interface {
	Achievements() []Achievement
}

// Achievement is one of a game's achievements. Its ID is stored for every player who earns
// it: never rename or reuse one.
type Achievement struct {
	ID          string // kebab-case, unique in the game
	Name        string // pt-BR, short
	Description string // pt-BR: how to earn it
}

// MaxBotPause caps the pause a BotPacer may ask for, so one bad number can't freeze a room.
const MaxBotPause = 15 * time.Second

// Worker is implemented by games whose matches wait on slow work that must not hold the
// database, like asking a language model what happens next. After every start, action
// and reconnect, the hub asks the game for its next job (in a read-only transaction, as
// the game), runs it with no transaction open, then hands the result back (in a new
// transaction, as the game) and sends everyone the new view. It asks again until the game
// has no job. A room runs one job at a time.
type Worker interface {
	// NextJob returns the work the room's match is waiting for, or nil when there is none.
	NextJob(ctx context.Context, q Querier, roomID string) (*Job, error)
	// FinishJob applies a job's result, or the error its Run returned. The match may have
	// moved on while the job ran: the game checks the job's Key against what it still waits
	// for and ignores a stale result. To stop the hub asking again for work that keeps
	// failing, record the failure so the next NextJob returns nil.
	FinishJob(ctx context.Context, tx pgx.Tx, roomID string, job *Job, result []byte, runErr error, now time.Time) error
}

// Job is one piece of slow work. Run gets no database access and is cancelled after
// MaxJobTime.
type Job struct {
	// Key names the work, so FinishJob can tell whether the match still waits for it.
	Key string
	Run func(ctx context.Context) ([]byte, error)
}

// MaxJobTime caps a job's Run, so a hung call can't hold a room forever.
const MaxJobTime = 2 * time.Minute

// idRe is what a game id may look like; it is also its schema name.
var idRe = regexp.MustCompile(`^[a-z][a-z0-9_]{1,30}$`)

var registry []Engine

// Register adds a game to the hub. Each game calls it from its package's init(), and
// is pulled into the build by a one-line file in api/games/all/<id>.go.
func Register(e Engine) {
	id := e.Info().ID
	if !idRe.MatchString(id) || id == "public" || id == "pg_catalog" {
		panic(fmt.Sprintf("games: invalid game id %q", id))
	}
	for _, other := range registry {
		if other.Info().ID == id {
			panic(fmt.Sprintf("games: %q registered twice", id))
		}
	}
	registry = append(registry, e)
}

// All is every registered game, in registration order.
func All() []Engine { return registry }

// Role is the database role a game's migrations and queries run as.
func Role(id string) string { return "game_" + id }

// UserError is an error whose message is meant for players (in Portuguese).
type UserError interface {
	error
	UserMessage() string
}
