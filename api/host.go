package main

import (
	"context"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

// A room never waits for a host who is gone. Only the host can start or end a match, and a match
// being played can't be left, so without this a host whose phone died held everyone there for an
// hour (one_room.go).
//
// Once the host has had no connection to the room for hostAway, the role passes to the next
// person to have joined who is connected; never to a bot, and to nobody while nobody is there.
// The room remembers whose it is (rooms.host_from) and gives the role back the moment they
// connect again: a phone that locks for a while costs its owner nothing. If whoever hosts
// meanwhile goes too, it passes on again, and still goes back to the first one. Leaving the room
// for good is another matter: leaveRoom.
//
// Presence lives in memory (Hub), so this is looked at when somebody connects or disconnects,
// and once more when the time is up. After a restart everyone counts as just gone, and the first
// phone to reconnect starts the clock.

// hostAway is how long the host may be gone before somebody else hosts. Longer than a phone takes
// to come back from a lock, a call or a change of network.
const hostAway = time.Minute

// hostClocks are the rooms with a host who is gone but not for long enough yet.
type hostClocks struct {
	mu     sync.Mutex
	timers map[string]*time.Timer
}

// again runs f for a room after d, in place of whatever was waiting for it; never when d is 0.
func (c *hostClocks) again(roomID string, d time.Duration, f func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if t := c.timers[roomID]; t != nil {
		t.Stop()
		delete(c.timers, roomID)
	}
	if d <= 0 {
		return
	}
	if c.timers == nil {
		c.timers = map[string]*time.Timer{}
	}
	var t *time.Timer
	t = time.AfterFunc(d, func() {
		c.mu.Lock()
		if c.timers[roomID] == t {
			delete(c.timers, roomID)
		}
		c.mu.Unlock()
		f()
	})
	c.timers[roomID] = t
}

// roomPresence runs when somebody connects to a room or leaves its page: the host role is settled
// first, so the snapshot everyone gets already says who hosts.
func (a *App) roomPresence(roomID string) {
	a.settleHost(roomID)
	a.broadcastRoom(roomID)
}

// settleHost gives a room the host it should have now and looks again when that may change. It
// says whether the host is another one.
func (a *App) settleHost(roomID string) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	changed, wait, err := a.passHost(ctx, roomID)
	if err != nil {
		a.log.Error("room host", "room", roomID, "err", err)
		return false
	}
	a.hosts.again(roomID, wait, func() {
		if a.settleHost(roomID) {
			a.broadcastRoom(roomID)
		}
	})
	return changed
}

// passHost moves the host role if it has to. wait is how long until a host who is gone has been
// gone for hostAway; 0 when there is nothing to wait for.
func (a *App) passHost(ctx context.Context, roomID string) (changed bool, wait time.Duration, err error) {
	const read = `SELECT host_id::text, host_from::text FROM rooms WHERE id = $1 AND status IN ('lobby', 'playing', 'finished')`
	var host string
	var from *string
	// decide reads the presence: the host the room should have, "" to leave it as it is.
	decide := func(people []string) string {
		online := a.hub.Online(roomID)
		if from != nil && online[*from] {
			return *from
		}
		if online[host] {
			return ""
		}
		if wait = hostAway - a.hub.Away(roomID, host); wait > 0 {
			return ""
		}
		wait = 0
		for _, p := range people {
			if online[p] {
				return p
			}
		}
		return ""
	}
	people := func(q rowsQuerier) ([]string, error) {
		rows, err := q.Query(ctx, `SELECT p.user_id::text FROM room_players p JOIN users u ON u.id = p.user_id
			WHERE p.room_id = $1 AND NOT u.is_bot ORDER BY p.joined_at, p.user_id`, roomID)
		if err != nil {
			return nil, err
		}
		return pgx.CollectRows(rows, pgx.RowTo[string])
	}

	// Almost always there is nothing to do: it is decided without locking the room, which would
	// wait for the move being played.
	if err := a.db.QueryRow(ctx, read, roomID).Scan(&host, &from); isNoRows(err) {
		return false, 0, nil
	} else if err != nil {
		return false, 0, err
	}
	list, err := people(a.db)
	if err != nil {
		return false, 0, err
	}
	if decide(list) == "" {
		return false, wait, nil
	}

	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		changed = false
		if err := tx.QueryRow(ctx, read+` FOR UPDATE`, roomID).Scan(&host, &from); isNoRows(err) {
			wait = 0
			return nil
		} else if err != nil {
			return err
		}
		list, err := people(tx)
		if err != nil {
			return err
		}
		next := decide(list)
		if next == "" {
			return nil
		}
		// Whose room it is: whoever hosted before anybody stood in, and nobody once they are back.
		owner := &host
		if from != nil {
			owner = from
		}
		if next == *owner {
			owner = nil
		}
		// updated_at stays: only a move makes a match less stale.
		changed = true
		_, err = tx.Exec(ctx, `UPDATE rooms SET host_id = $2, host_from = $3 WHERE id = $1`, roomID, next, owner)
		return err
	})
	if err != nil {
		return false, 0, err
	}
	return changed, wait, nil
}
