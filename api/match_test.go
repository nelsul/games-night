package main

import (
	"encoding/json"
	"testing"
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
