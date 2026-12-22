package main

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// Anyone with the code may see the room, which they need to join it, but only people in the room
// get its match, over HTTP and over the socket.
func TestMatchOnlyForMembers(t *testing.T) {
	pt := newPushTest(t)
	code, room := pt.playing("capybaras", "ana", "bia")
	if v := decodeAs[RoomView](t, pt.do("GET", "/api/rooms/"+code, "bia", "", 200)); v.Match == nil {
		t.Fatal("bia plays and doesn't get the match")
	}
	v := decodeAs[RoomView](t, pt.do("GET", "/api/rooms/"+code, "caio", "", 200))
	if v.Match != nil {
		t.Fatalf("caio isn't in the room and got its match: %v", v.Match)
	}
	if v.Code != code || v.Status != "playing" || len(v.Players) != 2 {
		t.Fatalf("the room for caio: %+v", v)
	}

	// A socket still open for someone no longer in the room.
	got := map[string]*client{}
	for _, h := range []string{"bia", "caio"} {
		got[h] = &client{userID: pt.ids[h], send: make(chan []byte, 16), kicked: make(chan struct{})}
		pt.app.hub.add(room, got[h])
	}
	pt.app.broadcastRoom(room)
	for h, member := range map[string]bool{"bia": true, "caio": false} {
		var msg struct {
			Room RoomView `json:"room"`
		}
		if err := json.Unmarshal(<-got[h].send, &msg); err != nil {
			t.Fatal(err)
		}
		if (msg.Room.Match != nil) != member {
			t.Fatalf("%s's message has a match: %v, want %v", h, msg.Room.Match != nil, member)
		}
	}
}

// Two people tap at once and the first move ends the match: the second gets the room as it
// ended, not an error. In the lobby there is no match to move in, and that is still said.
func TestActionAfterTheEnd(t *testing.T) {
	pt := newPushTest(t)
	code, room := pt.playing("capybaras", "ana", "bia")
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	// The move that ends the match is still being saved when bia's arrives.
	tx, err := pt.app.db.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	e, _ := findEngine("capybaras")
	if err := asGame(ctx, tx, e, func() error { return e.Stop(ctx, tx, room) }); err != nil {
		t.Fatal(err)
	}
	if _, err := tx.Exec(ctx, `UPDATE rooms SET status = 'finished' WHERE id = $1`, room); err != nil {
		t.Fatal(err)
	}
	type answer struct {
		code int
		body string
	}
	late := make(chan answer, 1)
	go func() {
		c, b := pt.call("POST", "/api/rooms/"+code+"/action", "bia", `{"type":"draw"}`)
		late <- answer{c, b}
	}()
	waitForLock(t, ctx, pt.app)
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if got := <-late; got.code != 200 || decodeAs[RoomView](t, got.body).Status != "finished" {
		t.Fatalf("a move during the end: %d %s", got.code, got.body)
	}
	// And one that arrives once the match is over.
	if v := decodeAs[RoomView](t, pt.do("POST", "/api/rooms/"+code+"/action", "bia", `{"type":"draw"}`, 200)); v.Status != "finished" {
		t.Fatalf("a move after the end: %+v", v)
	}
	pt.fails("POST", "/api/rooms/"+code+"/action", "caio", `{"type":"draw"}`, 403, "Entre na sala primeiro.")

	if err := pgx.BeginFunc(ctx, pt.app.db, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, `UPDATE rooms SET status = 'lobby' WHERE id = $1`, room)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	pt.fails("POST", "/api/rooms/"+code+"/action", "bia", `{"type":"draw"}`, 409, "Não há partida rolando nessa sala.")
}
