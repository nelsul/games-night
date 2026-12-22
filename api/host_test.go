package main

import (
	"context"
	"testing"
	"time"
)

// passed settles the host now, without starting the real clock, and checks who hosts.
func (pt *pushTest) passed(roomID, code string, changed bool, host string, wait time.Duration) {
	pt.t.Helper()
	got, left, err := pt.app.passHost(context.Background(), roomID)
	if err != nil {
		pt.t.Fatal(err)
	}
	if _, now := pt.roomStatus(code); got != changed || now != host || left != wait {
		pt.t.Fatalf("passHost: changed %v, host %s, wait %v; want %v, %s, %v", got, now, left, changed, host, wait)
	}
}

func TestHostPassesAndComesBack(t *testing.T) {
	pt := newPushTest(t)
	code, room := pt.playing("capybaras", "ana", "bia", "caio")
	ana := pt.connect(room, "ana")
	bia := pt.connect(room, "bia")
	defer pt.connect(room, "caio")()
	pt.exec(`UPDATE rooms SET updated_at = now() - interval '10 minutes' WHERE id = $1`, room)
	pt.passed(room, code, false, "ana", 0)

	// Gone, but not for long: a phone that locks keeps the room.
	ana()
	pt.passed(room, code, false, "ana", hostAway)
	pt.clock.add(hostAway - time.Second)
	pt.passed(room, code, false, "ana", time.Second)
	pt.fails("POST", "/api/rooms/"+code+"/stop", "bia", "", 403, "Só o host pode fazer isso.")

	// Long enough: the next to have joined hosts, and the match is no less stale for it.
	pt.clock.add(time.Second)
	pt.passed(room, code, true, "bia", 0)
	if n := pt.count(`SELECT count(*) FROM rooms WHERE id = $1 AND updated_at < now() - interval '9 minutes'`, room); n != 1 {
		t.Fatal("passing the host role counted as a move")
	}
	pt.passed(room, code, false, "bia", 0)

	// They go too: it passes on, and still goes back to whose room it is.
	bia()
	pt.clock.add(hostAway)
	pt.passed(room, code, true, "caio", 0)
	defer pt.connect(room, "bia")()
	pt.passed(room, code, false, "caio", 0)
	defer pt.connect(room, "ana")()
	pt.passed(room, code, true, "ana", 0)
	if n := pt.count(`SELECT count(*) FROM rooms WHERE id = $1 AND host_from IS NULL`, room); n != 1 {
		t.Fatal("the room is still waiting for its host")
	}
	pt.do("POST", "/api/rooms/"+code+"/stop", "ana", "", 200)
}

func TestHostStandsInEndsTheMatch(t *testing.T) {
	pt := newPushTest(t)
	code, room := pt.playing("capybaras", "ana", "bia", "caio")
	ana := pt.connect(room, "ana")
	defer pt.connect(room, "bia")()
	ana()
	pt.clock.add(hostAway)
	pt.passed(room, code, true, "bia", 0)
	pt.fails("POST", "/api/rooms/"+code+"/stop", "ana", "", 403, "Só o host pode fazer isso.")
	pt.do("POST", "/api/rooms/"+code+"/stop", "bia", "", 200)

	// Standing in and leaving: back to whose room it is, though caio is there and ana isn't.
	pt.do("POST", "/api/rooms/"+code+"/leave", "bia", "", 200)
	if _, host := pt.roomStatus(code); host != "ana" {
		t.Fatalf("%s hosts, want ana", host)
	}
}

func TestHostWhoLeavesDoesNotComeBack(t *testing.T) {
	pt := newPushTest(t)
	v := pt.room("ana")
	room := pt.roomID(v.Code)
	pt.do("POST", "/api/rooms/"+v.Code+"/join", "bia", "", 200)
	ana := pt.connect(room, "ana")
	defer pt.connect(room, "bia")()
	ana()
	pt.clock.add(hostAway)
	pt.passed(room, v.Code, true, "bia", 0)
	pt.do("POST", "/api/rooms/"+v.Code+"/leave", "ana", "", 200)
	pt.do("POST", "/api/rooms/"+v.Code+"/join", "ana", "", 200)
	defer pt.connect(room, "ana")()
	pt.passed(room, v.Code, false, "bia", 0)
}

func TestHostNobodyToPassTo(t *testing.T) {
	pt := newPushTest(t)
	v := pt.room("ana")
	room := pt.roomID(v.Code)
	pt.do("POST", "/api/rooms/"+v.Code+"/bots", "ana", `{"count":1}`, 200)
	pt.do("POST", "/api/rooms/"+v.Code+"/join", "bia", "", 200)
	pt.connect(room, "ana")()
	pt.clock.add(2 * hostAway)
	// Everyone is gone, and a bot never hosts.
	pt.passed(room, v.Code, false, "ana", 0)
	// The first one back hosts.
	defer pt.connect(room, "bia")()
	pt.passed(room, v.Code, true, "bia", 0)

	pt.exec(`UPDATE rooms SET status = 'closed' WHERE id = $1`, room)
	if changed, wait, err := pt.app.passHost(context.Background(), room); changed || wait != 0 || err != nil {
		t.Fatalf("closed room: %v %v %v", changed, wait, err)
	}
}

// The clock runs by itself: nobody has to connect for the role to pass.
func TestHostClock(t *testing.T) {
	var c hostClocks
	ran := make(chan string, 4)
	c.again("a", time.Hour, func() { ran <- "old" })
	c.again("a", time.Millisecond, func() { ran <- "a" })
	c.again("b", time.Millisecond, func() { ran <- "b" })
	c.again("b", 0, nil)
	select {
	case got := <-ran:
		if got != "a" {
			t.Fatalf("%q ran", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the clock never ran")
	}
	select {
	case got := <-ran:
		t.Fatalf("%q ran too", got)
	case <-time.After(30 * time.Millisecond):
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.timers) != 0 {
		t.Fatalf("%d clocks left", len(c.timers))
	}
}
