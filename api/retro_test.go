package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// The retrospective tests reuse the Secret Santa harness (santaTest): the same six test
// people, the fake account service and a throwaway database.

type retroInboxOut struct {
	RetroInvites []RetroInvite `json:"retro_invites"`
}

func (st *santaTest) retro(handle, name string) Retro {
	st.t.Helper()
	return decodeAs[Retro](st.t, st.do("POST", "/api/retrospectives", handle, fmt.Sprintf(`{"name":%q}`, name), 201))
}

func (st *santaTest) getRetro(id, handle string) Retro {
	st.t.Helper()
	return decodeAs[Retro](st.t, st.do("GET", "/api/retrospectives/"+id, handle, "", 200))
}

// addToRetro brings people into a retrospective: inviter befriends, invites, and they join.
func (st *santaTest) addToRetro(id, inviter string, handles ...string) {
	st.t.Helper()
	for _, h := range handles {
		st.befriend(inviter, h)
		st.do("POST", "/api/retrospectives/"+id+"/invites", inviter, `{"user_id":"`+st.ids[h]+`"}`, 200)
		st.do("POST", "/api/retrospectives/"+id+"/join", h, "", 200)
	}
}

// award adds an award and answers its id.
func (st *santaTest) award(id, handle, title string) string {
	st.t.Helper()
	v := decodeAs[Retro](st.t, st.do("POST", "/api/retrospectives/"+id+"/awards", handle, fmt.Sprintf(`{"title":%q}`, title), 201))
	for _, a := range v.Awards {
		if a.Title == strings.Join(strings.Fields(title), " ") {
			return a.ID
		}
	}
	st.t.Fatalf("award %q not in %+v", title, v.Awards)
	return ""
}

func (st *santaTest) vote(id, award, voter, nominee string) Retro {
	st.t.Helper()
	return decodeAs[Retro](st.t, st.do("PUT", "/api/retrospectives/"+id+"/awards/"+award+"/vote", voter, `{"user_id":"`+st.ids[nominee]+`"}`, 200))
}

func (st *santaTest) reveal(id, action, award string, want int) string {
	st.t.Helper()
	return st.do("POST", "/api/retrospectives/"+id+"/reveal", "ana", fmt.Sprintf(`{"action":%q,"award_id":%q}`, action, award), want)
}

func retroAward(t *testing.T, v Retro, id string) RetroAward {
	t.Helper()
	for _, a := range v.Awards {
		if a.ID == id {
			return a
		}
	}
	t.Fatalf("award %s not in %+v", id, v.Awards)
	return RetroAward{}
}

func handles(users []PublicUser) []string {
	out := []string{}
	for _, u := range users {
		out = append(out, u.Handle)
	}
	return out
}

func TestRetroCreateAndAwards(t *testing.T) {
	st := newSantaTest(t, false)
	st.fails("POST", "/api/retrospectives", "ana", `{"name":"   "}`, 400, "Dê um nome à retrospectiva.")
	st.fails("POST", "/api/retrospectives", "ana", `{"name":"`+strings.Repeat("x", 61)+`"}`, 400, "O nome pode ter até 60 letras.")
	st.fails("POST", "/api/retrospectives", "", `{"name":"x"}`, 401, "")

	v := st.retro("ana", "  Firma   2026 ")
	if v.Name != "Firma 2026" || !v.IsHost || v.Host.Handle != "ana" || v.State != "member" || v.Status != "open" || len(v.Members) != 1 ||
		!v.Members[0].IsHost || v.Awards == nil || len(v.Awards) != 0 || v.StageAwardID != "" || v.MinMembers != 2 {
		t.Fatalf("new retrospective: %+v", v)
	}
	path := "/api/retrospectives/" + v.ID
	st.addToRetro(v.ID, "ana", "bia", "caio")

	// Everyone adds awards.
	sleep := st.award(v.ID, "ana", "Quem mais dorme")
	work := st.award(v.ID, "bia", " Quem  mais trabalha ")
	talk := st.award(v.ID, "caio", "Mais falante")
	st.fails("POST", path+"/awards", "bia", `{"title":""}`, 400, "Escreva o nome do prêmio.")
	st.fails("POST", path+"/awards", "bia", `{"title":"`+strings.Repeat("x", 61)+`"}`, 400, "O prêmio pode ter até 60 letras.")
	st.fails("POST", path+"/awards", "bia", `{"title":"quem mais DORME"}`, 409, "Esse prêmio já existe.")
	st.fails("POST", path+"/awards", "duda", `{"title":"Penetra"}`, 404, retroNotFound)

	got := st.getRetro(v.ID, "bia")
	if len(got.Awards) != 3 || got.AwardCount != 3 || got.Awards[1].Title != "Quem mais trabalha" || got.Awards[1].CreatedBy == nil || got.Awards[1].CreatedBy.Handle != "bia" {
		t.Fatalf("awards as bia sees them: %+v", got.Awards)
	}
	// Bia deletes only her own; Ana, the host, any.
	for id, want := range map[string]bool{sleep: false, work: true, talk: false} {
		if a := retroAward(t, got, id); a.CanDelete != want {
			t.Errorf("bia can delete %q: %v, want %v", a.Title, a.CanDelete, want)
		}
	}
	for _, a := range st.getRetro(v.ID, "ana").Awards {
		if !a.CanDelete {
			t.Errorf("the host can't delete %q", a.Title)
		}
	}
	st.fails("DELETE", path+"/awards/"+talk, "bia", "", 403, "Só quem criou o prêmio ou o host pode apagar.")
	st.fails("DELETE", path+"/awards/"+talk, "duda", "", 404, retroNotFound)
	st.do("DELETE", path+"/awards/"+work, "bia", "", 200)
	if after := decodeAs[Retro](t, st.do("DELETE", path+"/awards/"+talk, "ana", "", 200)); len(after.Awards) != 1 || after.Awards[0].ID != sleep {
		t.Fatalf("after deleting: %+v", after.Awards)
	}
	st.do("DELETE", path+"/awards/"+talk, "ana", "", 200) // already gone: fine

	// The list, a rename and the limit of awards.
	list := decodeAs[[]RetroSummary](t, st.do("GET", "/api/retrospectives", "bia", "", 200))
	if len(list) != 1 || list[0].ID != v.ID || list[0].IsHost || list[0].Members != 3 || list[0].Awards != 1 || list[0].Status != "open" {
		t.Fatalf("bia's list: %+v", list)
	}
	if l := decodeAs[[]RetroSummary](t, st.do("GET", "/api/retrospectives", "duda", "", 200)); l == nil || len(l) != 0 {
		t.Fatalf("duda's list: %+v", l)
	}
	st.fails("PATCH", path, "bia", `{"name":"Outra"}`, 403, retroOnlyHostMsg)
	if r := decodeAs[Retro](t, st.do("PATCH", path, "ana", `{"name":"Firma 2027"}`, 200)); r.Name != "Firma 2027" {
		t.Errorf("renamed: %q", r.Name)
	}
	for i := 1; i < retroMaxAwards; i++ {
		st.award(v.ID, "caio", fmt.Sprintf("Prêmio %d", i))
	}
	st.fails("POST", path+"/awards", "caio", `{"title":"Um a mais"}`, 409, "Essa retrospectiva já tem 40 prêmios.")

	// Only the host deletes it; it goes with everything.
	st.fails("DELETE", path, "bia", "", 403, retroOnlyHostMsg)
	st.do("DELETE", path, "ana", "", 204)
	st.fails("GET", path, "ana", "", 404, retroNotFound)
}

func TestRetroInvitesJoinLeave(t *testing.T) {
	st := newSantaTest(t, false)
	st.befriend("ana", "bia")
	st.befriend("ana", "caio")
	v := st.retro("ana", "Família")
	path := "/api/retrospectives/" + v.ID
	st.award(v.ID, "ana", "Mais popular")

	st.fails("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["duda"]+`"}`, 403, "Só dá para convidar amigos.")
	st.fails("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["ana"]+`"}`, 400, "Escolha um amigo para convidar.")
	for range 2 {
		if out := st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["bia"]+`"}`, 200); !strings.Contains(out, `"state":"invited"`) {
			t.Fatalf("invite bia: %s", out)
		}
	}
	in := decodeAs[retroInboxOut](t, st.do("GET", "/api/inbox", "bia", "", 200)).RetroInvites
	if len(in) != 1 || in[0].RetroID != v.ID || in[0].Name != "Família" || in[0].From.Handle != "ana" || in[0].Members != 1 {
		t.Fatalf("bia's inbox: %+v", in)
	}
	if empty := decodeAs[retroInboxOut](t, st.do("GET", "/api/inbox", "caio", "", 200)).RetroInvites; empty == nil || len(empty) != 0 {
		t.Fatalf("caio's inbox: %+v", empty)
	}

	// Bia sees a preview: who is in and how many awards, not the awards.
	p := st.getRetro(v.ID, "bia")
	if p.State != "invited" || p.InviteID != in[0].ID || len(p.Members) != 1 || len(p.Awards) != 0 || p.AwardCount != 1 || p.IsHost {
		t.Fatalf("preview: %+v", p)
	}
	// Caio, not invited, sees nothing of it; Bia can't act as a member yet.
	for _, req := range [][2]string{{"GET", ""}, {"GET", "/friends"}, {"POST", "/join"}, {"POST", "/leave"}, {"POST", "/awards"}, {"POST", "/link"}, {"POST", "/close"}} {
		st.fails(req[0], path+req[1], "caio", `{"title":"x"}`, 404, retroNotFound)
	}
	st.fails("POST", path+"/awards", "bia", `{"title":"x"}`, 404, retroNotFound)

	j := decodeAs[Retro](t, st.do("POST", path+"/join", "bia", "", 200))
	if j.State != "member" || len(j.Members) != 2 || len(j.Awards) != 1 || j.InviteID != "" {
		t.Fatalf("after joining: %+v", j)
	}
	st.do("POST", path+"/join", "bia", "", 200) // twice is fine
	if left := decodeAs[retroInboxOut](t, st.do("GET", "/api/inbox", "bia", "", 200)).RetroInvites; len(left) != 0 {
		t.Errorf("invite still in the inbox after joining: %+v", left)
	}
	friends := decodeAs[[]struct {
		PublicUser
		State string `json:"state"`
	}](t, st.do("GET", path+"/friends", "ana", "", 200))
	var states []string
	for _, f := range friends {
		states = append(states, f.Handle+":"+f.State)
	}
	if want := []string{"bia:member", "caio:none"}; !slices.Equal(states, want) {
		t.Errorf("ana's friends: %v, want %v", states, want)
	}

	// Caio declines his invite.
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["caio"]+`"}`, 200)
	inv := decodeAs[retroInboxOut](t, st.do("GET", "/api/inbox", "caio", "", 200)).RetroInvites
	st.do("POST", "/api/retrospective-invites/"+inv[0].ID+"/decline", "bia", "", 200) // not hers: nothing happens
	st.do("POST", "/api/retrospective-invites/"+inv[0].ID+"/decline", "caio", "", 200)
	st.fails("POST", path+"/join", "caio", "", 404, retroNotFound)

	// Leaving and being taken out, while it is open. Bia's award stays.
	st.award(v.ID, "bia", "Mais atrasada")
	st.fails("POST", path+"/leave", "ana", "", 403, "O host não pode sair. Apague a retrospectiva se ela não vai acontecer.")
	st.do("POST", path+"/leave", "bia", "", 200)
	st.fails("GET", path, "bia", "", 404, retroNotFound)
	if after := st.getRetro(v.ID, "ana"); len(after.Members) != 1 || len(after.Awards) != 2 {
		t.Fatalf("after bia left: %+v", after)
	}
	st.addToRetro(v.ID, "ana", "bia", "caio")
	st.fails("DELETE", path+"/members/"+st.ids["caio"], "bia", "", 403, retroOnlyHostMsg)
	st.fails("DELETE", path+"/members/"+st.ids["ana"], "ana", "", 400, "")
	st.do("DELETE", path+"/members/"+st.ids["caio"], "ana", "", 204)
	st.fails("GET", path, "caio", "", 404, retroNotFound)

	// Closed: nobody joins, leaves or is taken out.
	st.befriend("ana", "edu")
	st.do("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["edu"]+`"}`, 200)
	st.do("POST", path+"/close", "ana", "", 200)
	st.fails("POST", path+"/join", "edu", "", 409, retroJoinClosedMsg)
	st.fails("POST", path+"/leave", "bia", "", 409, "Depois que a sala fecha não dá para sair.")
	st.fails("DELETE", path+"/members/"+st.ids["bia"], "ana", "", 409, "Depois que a sala fecha não dá para tirar ninguém.")
	st.fails("POST", path+"/invites", "ana", `{"user_id":"`+st.ids["caio"]+`"}`, 409, retroClosedMsg)
	st.fails("POST", path+"/link", "ana", "", 409, retroClosedMsg)
	if closed := decodeAs[retroInboxOut](t, st.do("GET", "/api/inbox", "edu", "", 200)).RetroInvites; len(closed) != 0 {
		t.Errorf("an invite to a closed retrospective is still in the inbox: %+v", closed)
	}
	// Reopened, Edu gets in.
	st.do("DELETE", path+"/close", "ana", "", 200)
	st.do("POST", path+"/join", "edu", "", 200)
}

func TestRetroVoting(t *testing.T) {
	st := newSantaTest(t, false)
	v := st.retro("ana", "Turma")
	path := "/api/retrospectives/" + v.ID

	// Closing takes someone else and an award.
	st.fails("POST", path+"/close", "ana", "", 409, "Chame pelo menos mais uma pessoa antes de fechar.")
	st.addToRetro(v.ID, "ana", "bia", "caio")
	st.fails("POST", path+"/close", "ana", "", 409, "Crie pelo menos um prêmio antes de fechar.")
	sleep := st.award(v.ID, "ana", "Quem mais dorme")
	talk := st.award(v.ID, "bia", "Mais falante")
	vote := path + "/awards/" + sleep + "/vote"
	st.fails("PUT", vote, "bia", `{"user_id":"`+st.ids["ana"]+`"}`, 409, retroNotVotingMsg)
	st.fails("POST", path+"/close", "bia", "", 403, retroOnlyHostMsg)
	st.fails("POST", path+"/reveal", "ana", `{"action":"start"}`, 409, "Feche a sala e deixe a galera votar antes de revelar.")

	if c := decodeAs[Retro](t, st.do("POST", path+"/close", "ana", "", 200)); c.Status != "voting" || c.Awards[0].CanDelete {
		t.Fatalf("closed: %+v", c)
	}
	st.do("POST", path+"/close", "ana", "", 200) // a second tap
	st.fails("POST", path+"/awards", "bia", `{"title":"Atrasado"}`, 409, "A sala já fechou: não dá mais para criar prêmios.")
	st.fails("DELETE", path+"/awards/"+talk, "bia", "", 409, "A sala já fechou: não dá mais para apagar prêmios.")
	st.fails("DELETE", path+"/awards/"+talk, "ana", "", 409, "A sala já fechou: não dá mais para apagar prêmios.")

	// Votes: for any member, oneself included, and only for members.
	st.fails("PUT", vote, "bia", `{"user_id":"`+st.ids["duda"]+`"}`, 400, "Escolha alguém da sala.")
	st.fails("PUT", vote, "bia", `{"user_id":"nope"}`, 400, "Escolha alguém da sala.")
	st.fails("PUT", vote, "duda", `{"user_id":"`+st.ids["ana"]+`"}`, 404, retroNotFound)
	st.fails("PUT", path+"/awards/"+st.ids["ana"]+"/vote", "bia", `{"user_id":"`+st.ids["ana"]+`"}`, 404, retroAwardGoneMsg)
	if r := st.vote(v.ID, sleep, "bia", "caio"); retroAward(t, r, sleep).MyVote != st.ids["caio"] || retroAward(t, r, talk).MyVote != "" {
		t.Fatalf("bia's votes: %+v", r.Awards)
	}
	if r := st.vote(v.ID, sleep, "bia", "bia"); retroAward(t, r, sleep).MyVote != st.ids["bia"] {
		t.Fatalf("bia changed her vote to herself: %+v", r.Awards)
	}
	st.vote(v.ID, talk, "bia", "ana")
	st.vote(v.ID, sleep, "caio", "ana")

	// Each member sees only their own votes; of the others, only who voted in everything.
	for h, want := range map[string][2]string{"ana": {"", ""}, "bia": {st.ids["bia"], st.ids["ana"]}, "caio": {st.ids["ana"], ""}} {
		r := st.getRetro(v.ID, h)
		if got := [2]string{retroAward(t, r, sleep).MyVote, retroAward(t, r, talk).MyVote}; got != want {
			t.Errorf("%s's votes: %v, want %v", h, got, want)
		}
		for _, m := range r.Members {
			if m.Voted != (m.Handle == "bia") {
				t.Errorf("as %s, %s voted in everything: %v", h, m.Handle, m.Voted)
			}
		}
		for _, a := range r.Awards {
			if a.Revealed || a.Votes != 0 || len(a.Results) != 0 || len(a.Winners) != 0 {
				t.Errorf("as %s, %q leaks its votes before the reveal: %+v", h, a.Title, a)
			}
		}
	}
	// Nothing else about the votes leaves the server: no other member's id next to an award.
	raw := st.do("GET", path, "ana", "", 200)
	for _, key := range []string{`"my_vote":"` + st.ids["ana"], `"my_vote":"` + st.ids["bia"], `"voter`, `"nominee`} {
		if strings.Contains(raw, key) {
			t.Errorf("ana's view has %s: %s", key, raw)
		}
	}
	list := decodeAs[[]RetroSummary](t, st.do("GET", "/api/retrospectives", "caio", "", 200))
	if len(list) != 1 || list[0].Status != "voting" || list[0].MyVotes != 1 || list[0].Revealed != 0 {
		t.Fatalf("caio's list: %+v", list)
	}

	// Taking a vote back.
	if r := decodeAs[Retro](t, st.do("PUT", path+"/awards/"+talk+"/vote", "bia", `{"user_id":null}`, 200)); retroAward(t, r, talk).MyVote != "" {
		t.Fatalf("bia took her vote back: %+v", r.Awards)
	}
	for _, m := range st.getRetro(v.ID, "ana").Members {
		if m.Voted {
			t.Errorf("%s voted in everything after bia took a vote back", m.Handle)
		}
	}

	// Reopened: the votes stay, no voting; a member who leaves takes their votes along.
	if o := decodeAs[Retro](t, st.do("DELETE", path+"/close", "ana", "", 200)); o.Status != "open" || !o.Awards[0].CanDelete {
		t.Fatalf("reopened: %+v", o)
	}
	st.fails("PUT", vote, "bia", `{"user_id":"`+st.ids["ana"]+`"}`, 409, retroNotVotingMsg)
	if r := st.getRetro(v.ID, "bia"); retroAward(t, r, sleep).MyVote != st.ids["bia"] {
		t.Errorf("bia's vote after reopening: %+v", r.Awards)
	}
	st.do("POST", path+"/leave", "caio", "", 200)
	var votes int
	if err := st.app.db.QueryRow(t.Context(), `SELECT count(*) FROM retro_votes WHERE retro_id = $1`, v.ID).Scan(&votes); err != nil || votes != 1 {
		t.Fatalf("votes after caio left: %d %v, want only bia's", votes, err)
	}
}

func TestRetroReveal(t *testing.T) {
	st := newSantaTest(t, false)
	v := st.retro("ana", "Turma")
	path := "/api/retrospectives/" + v.ID
	st.addToRetro(v.ID, "ana", "bia", "caio", "duda")
	sleep := st.award(v.ID, "ana", "Quem mais dorme")
	talk := st.award(v.ID, "bia", "Mais falante")
	none := st.award(v.ID, "caio", "Mais sumido")
	st.do("POST", path+"/close", "ana", "", 200)

	// Quem mais dorme: Caio 3, Ana 1. Mais falante: Bia 2, Duda 2 (a tie). Mais sumido: no votes.
	for voter, nominee := range map[string]string{"ana": "caio", "bia": "caio", "caio": "ana", "duda": "caio"} {
		st.vote(v.ID, sleep, voter, nominee)
	}
	for voter, nominee := range map[string]string{"ana": "duda", "bia": "duda", "caio": "bia", "duda": "bia"} {
		st.vote(v.ID, talk, voter, nominee)
	}

	st.fails("POST", path+"/reveal", "bia", `{"action":"start"}`, 403, retroOnlyHostMsg)
	st.fails("POST", path+"/reveal", "ana", `{"action":"peek"}`, 400, "Requisição inválida.")
	st.fails("POST", path+"/reveal", "ana", `{"action":"stage","award_id":"x"}`, 400, "Requisição inválida.")
	st.fails("POST", path+"/reveal", "ana", `{"action":"stage","award_id":"`+talk+`"}`, 409, "A revelação ainda não começou.")
	if r := decodeAs[Retro](t, st.reveal(v.ID, "start", "", 200)); r.Status != "reveal" || r.StageAwardID != "" {
		t.Fatalf("started: %+v", r)
	}
	st.reveal(v.ID, "start", "", 200) // a second tap
	// The voting is over, and it can't be opened again.
	st.fails("PUT", path+"/awards/"+none+"/vote", "bia", `{"user_id":"`+st.ids["ana"]+`"}`, 409, retroNotVotingMsg)
	st.fails("DELETE", path+"/close", "ana", "", 409, retroRevealingMsg)
	st.fails("POST", path+"/close", "ana", "", 409, retroRevealingMsg)

	// On stage, in suspense: everyone sees which award, nobody its votes.
	st.fails("POST", path+"/reveal", "ana", `{"action":"show","award_id":"`+talk+`"}`, 409, retroMovedMsg)
	st.reveal(v.ID, "stage", talk, 200)
	st.reveal(v.ID, "stage", talk, 200) // a second tap
	st.fails("POST", path+"/reveal", "ana", `{"action":"stage","award_id":"`+sleep+`"}`, 409, retroMovedMsg)
	st.fails("POST", path+"/reveal", "ana", `{"action":"show","award_id":"`+sleep+`"}`, 409, retroMovedMsg)
	for _, h := range []string{"ana", "bia"} {
		r := st.getRetro(v.ID, h)
		if r.StageAwardID != talk || r.Status != "reveal" {
			t.Fatalf("as %s, on stage: %+v", h, r)
		}
		for _, a := range r.Awards {
			if a.Revealed || a.Votes != 0 || len(a.Results) != 0 || len(a.Winners) != 0 {
				t.Errorf("as %s, %q leaks its votes in suspense: %+v", h, a.Title, a)
			}
		}
	}
	// The host changes their mind: off the stage, nothing revealed.
	st.fails("POST", path+"/reveal", "ana", `{"action":"close","award_id":"`+sleep+`"}`, 409, retroMovedMsg)
	if r := decodeAs[Retro](t, st.reveal(v.ID, "close", talk, 200)); r.StageAwardID != "" || retroAward(t, r, talk).Revealed {
		t.Fatalf("taken off the stage: %+v", r)
	}

	// The tie: both win, in name order; the other awards still say nothing.
	st.reveal(v.ID, "stage", talk, 200)
	st.reveal(v.ID, "show", talk, 200)
	st.reveal(v.ID, "show", talk, 200) // a second tap
	r := st.getRetro(v.ID, "caio")
	a := retroAward(t, r, talk)
	if !a.Revealed || a.RevealedAt == nil || a.Votes != 4 || !slices.Equal(handles(a.Winners), []string{"bia", "duda"}) ||
		len(a.Results) != 2 || a.Results[0].Votes != 2 || a.Results[1].Votes != 2 || r.StageAwardID != talk || r.Status != "reveal" {
		t.Fatalf("the tie: %+v", a)
	}
	for _, id := range []string{sleep, none} {
		if o := retroAward(t, r, id); o.Revealed || o.Votes != 0 || len(o.Results) != 0 || len(o.Winners) != 0 {
			t.Errorf("%q leaks its votes while another is shown: %+v", o.Title, o)
		}
	}
	st.fails("POST", path+"/reveal", "ana", `{"action":"stage","award_id":"`+talk+`"}`, 409, retroMovedMsg)

	// Straight to the next award from a shown one: a clear winner.
	st.reveal(v.ID, "stage", sleep, 200)
	st.reveal(v.ID, "show", sleep, 200)
	a = retroAward(t, st.getRetro(v.ID, "bia"), sleep)
	if !slices.Equal(handles(a.Winners), []string{"caio"}) || a.Votes != 4 || len(a.Results) != 2 || a.Results[0].User.Handle != "caio" ||
		a.Results[0].Votes != 3 || a.Results[1].User.Handle != "ana" || a.Results[1].Votes != 1 {
		t.Fatalf("the winner: %+v", a)
	}
	if list := decodeAs[[]RetroSummary](t, st.do("GET", "/api/retrospectives", "bia", "", 200)); list[0].Status != "reveal" || list[0].Revealed != 2 {
		t.Fatalf("bia's list mid-reveal: %+v", list)
	}

	// The last one got no votes: nobody wins. Then the stage empties and it is over.
	st.reveal(v.ID, "close", sleep, 200)
	st.reveal(v.ID, "stage", none, 200)
	st.reveal(v.ID, "show", none, 200)
	r = st.getRetro(v.ID, "duda")
	if a := retroAward(t, r, none); !a.Revealed || a.Votes != 0 || len(a.Winners) != 0 || len(a.Results) != 0 || r.Status != "reveal" {
		t.Fatalf("no votes: %+v (%s)", a, r.Status)
	}
	if r := decodeAs[Retro](t, st.reveal(v.ID, "close", "", 200)); r.Status != "done" || r.StageAwardID != "" {
		t.Fatalf("over: %+v", r)
	}
	if list := decodeAs[[]RetroSummary](t, st.do("GET", "/api/retrospectives", "duda", "", 200)); list[0].Status != "done" || list[0].Revealed != 3 {
		t.Fatalf("duda's list at the end: %+v", list)
	}
	// Who voted for whom never shows, not even at the end.
	if raw := st.do("GET", path, "ana", "", 200); strings.Contains(raw, `"voter`) || strings.Contains(raw, `"nominee`) {
		t.Errorf("the view names voters: %s", raw)
	}
}

func TestRetroInviteLink(t *testing.T) {
	st := newSantaTest(t, false)
	v := st.retro("ana", "Firma")
	path := "/api/retrospectives/" + v.ID
	st.addToRetro(v.ID, "ana", "bia")
	st.award(v.ID, "ana", "Mais popular")
	st.fails("POST", path+"/link", "caio", "", 404, retroNotFound)
	token := st.link(path, "bia")
	if again := st.link(path, "bia"); again != token {
		t.Errorf("a second link for the same member: %s, then %s", token, again)
	}

	// Anyone sees who invited them to what, logged in or not.
	for _, h := range []string{"", "caio"} {
		p := st.preview(token, h)
		if p.Kind != "retro" || p.Inviter.Handle != "bia" || p.Retro == nil || p.Retro.Name != "Firma" || p.Retro.Host != "ana" ||
			p.Retro.Members != 2 || p.Retro.Awards != 1 || p.Closed != "" || p.Member || p.Room != nil || p.Santa != nil {
			t.Fatalf("preview as %q: %+v", h, p)
		}
	}
	if out := st.do("POST", "/api/links/"+token+"/accept", "caio", "", 200); !strings.Contains(out, `"path":"/retrospectivas/`+v.ID+`"`) {
		t.Fatalf("accept: %s", out)
	}
	if p := st.preview(token, "caio"); !p.Member {
		t.Errorf("caio isn't a member after accepting: %+v", p)
	}
	st.do("POST", "/api/links/"+token+"/accept", "caio", "", 200) // already in: fine

	// The host took Caio out: the link doesn't bring him back, an invite does.
	st.do("DELETE", path+"/members/"+st.ids["caio"], "ana", "", 204)
	if p := st.preview(token, "caio"); p.Closed != retroRemovedMsg || p.Member {
		t.Errorf("preview after being taken out: %+v", p)
	}
	st.fails("POST", "/api/links/"+token+"/accept", "caio", "", 403, retroRemovedMsg)
	st.addToRetro(v.ID, "ana", "caio")

	// Bia left: her link is worth nothing.
	st.do("POST", path+"/leave", "bia", "", 200)
	if p := st.preview(token, "duda"); p.Closed != retroLinkGoneMsg {
		t.Errorf("preview of a link whose owner left: %+v", p)
	}
	st.fails("POST", "/api/links/"+token+"/accept", "duda", "", 410, retroLinkGoneMsg)

	// Closed for the voting: no link brings anyone in.
	ana := st.link(path, "ana")
	st.do("POST", path+"/close", "ana", "", 200)
	if p := st.preview(ana, "duda"); p.Closed != retroJoinClosedMsg {
		t.Errorf("preview once closed: %+v", p)
	}
	st.fails("POST", "/api/links/"+ana+"/accept", "duda", "", 409, retroJoinClosedMsg)
	if p := st.preview(ana, "caio"); !p.Member || p.Closed != "" {
		t.Errorf("a member's preview once closed: %+v", p)
	}
}

// listenRetro hears the pokes of a retrospective's own socket, as a member's open page does.
func (st *santaTest) listenRetro(id, handle string) func() bool {
	c := &client{userID: st.ids[handle], send: make(chan []byte, 64), kicked: make(chan struct{})}
	st.app.hub.add(retroChannel(id), c)
	return func() bool {
		got := false
		for {
			select {
			case b := <-c.send:
				got = got || string(b) == `{"type":"retro"}`
			default:
				return got
			}
		}
	}
}

// Open pages follow every change; a vote only tells the others when it makes its voter done
// (or not done any more).
func TestRetroPokesOpenPages(t *testing.T) {
	st := newSantaTest(t, false)
	v := st.retro("ana", "Turma")
	path := "/api/retrospectives/" + v.ID
	st.addToRetro(v.ID, "ana", "bia")
	poked := st.listenRetro(v.ID, "bia")
	inbox := st.listen("bia")
	check := func(what string, want, home bool) {
		t.Helper()
		if got := poked(); got != want {
			t.Errorf("%s: page poked %v, want %v", what, got, want)
		}
		if got := inbox(); got != home {
			t.Errorf("%s: home poked %v, want %v", what, got, home)
		}
	}
	check("nothing yet", false, false)
	one := st.award(v.ID, "ana", "Um")
	check("an award", true, true)
	two := st.award(v.ID, "ana", "Dois")
	poked()
	inbox()
	st.do("DELETE", path+"/awards/"+two, "ana", "", 200)
	check("an award deleted", true, true)
	two = st.award(v.ID, "ana", "Dois")
	st.do("POST", path+"/close", "ana", "", 200)
	check("closed", true, true)
	st.vote(v.ID, one, "ana", "bia")
	check("a vote, one award to go", false, false)
	st.vote(v.ID, two, "ana", "bia")
	check("the last vote", true, false)
	st.vote(v.ID, two, "ana", "ana")
	check("a change of mind", false, false)
	st.do("PUT", path+"/awards/"+two+"/vote", "ana", `{"user_id":null}`, 200)
	check("a vote taken back", true, false)
	st.reveal(v.ID, "start", "", 200)
	check("the reveal starts", true, true)
	st.reveal(v.ID, "stage", one, 200)
	check("on stage", true, false)
	st.reveal(v.ID, "show", one, 200)
	check("shown", true, false)
	st.reveal(v.ID, "close", one, 200)
	check("off the stage", true, true)
	st.do("DELETE", path, "ana", "", 204)
	check("deleted", true, true)
}
