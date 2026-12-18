package main

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"net/http"
	"regexp"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Invite links are what people share outside the site (WhatsApp, e-mail…) to bring friends
// into a room, a Secret Santa group or a retrospective, including friends who don't have an
// account yet. Each member has one link per room, group or retrospective. Opening it shows, without logging in, who invited
// you to what (GET /api/links/{token}); once logged in, accepting it joins
// (POST /api/links/{token}/accept). The site keeps the link through the sign-up, so a new
// person lands in the room right after choosing their name.

const (
	inviteTokenAlphabet = "abcdefghjkmnpqrstuvwxyz23456789" // no i, l, o, 0 or 1
	inviteTokenLength   = 12

	inviteNotFound   = "Esse convite não existe. Peça um link novo para quem te chamou."
	inviteRoomClosed = "Essa sala já fechou."
)

var inviteTokenRe = regexp.MustCompile(`^[a-hjkmnp-z2-9]{12}$`)

func newInviteToken() (string, error) {
	b := make([]byte, inviteTokenLength)
	for i := range b {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(inviteTokenAlphabet))))
		if err != nil {
			return "", err
		}
		b[i] = inviteTokenAlphabet[n.Int64()]
	}
	return string(b), nil
}

// InviteLink is a member's link; the site builds the address (/convite/{token}).
type InviteLink struct {
	Token string `json:"token"`
}

// InvitePreview is what an invite link shows before anyone logs in.
type InvitePreview struct {
	Kind    string     `json:"kind"` // room, santa or retro
	Inviter PublicUser `json:"inviter"`
	// Member says the person opening the link is already in (false when logged out).
	Member bool `json:"member"`
	// Closed says why the link can't bring this person in, or is empty.
	Closed string `json:"closed"`
	// Waiting says Closed is only for now (a match being played, a full room): the page
	// checks again and brings the person in once it opens.
	Waiting bool         `json:"waiting"`
	Room    *InviteRoom  `json:"room,omitempty"`
	Santa   *InviteSanta `json:"santa,omitempty"`
	Retro   *InviteRetro `json:"retro,omitempty"`
	// Current is the other room a signed-in viewer is in, for a room link they're not in yet:
	// accepting takes them out of it (one room at a time), so the page asks first. Others are
	// the rest, for people in several rooms from before the rule: accepting leaves them all.
	Current *CurrentRoom  `json:"current,omitempty"`
	Others  []CurrentRoom `json:"others,omitempty"`
}

type InviteRoom struct {
	Code    string `json:"code"`
	Game    Game   `json:"game"`
	Status  string `json:"status"`
	Players int    `json:"players"`
}

type InviteSanta struct {
	Name       string `json:"name"`
	ExchangeOn string `json:"exchange_on"`
	Budget     *int   `json:"budget"`
	Organizer  string `json:"organizer"` // the organizer's name
	Members    int    `json:"members"`
}

type InviteRetro struct {
	Name    string `json:"name"`
	Host    string `json:"host"` // the host's name
	Members int    `json:"members"`
	Awards  int    `json:"awards"`
}

// inviteLink is inviter's link to a room, group or retrospective (column room_id,
// secret_santa_id or retro_id), made the first time they ask for it.
func (a *App) inviteLink(ctx context.Context, column, id, inviter string) (string, error) {
	for attempt := 0; ; attempt++ {
		token, err := newInviteToken()
		if err != nil {
			return "", err
		}
		var out string
		err = a.db.QueryRow(ctx, `
			INSERT INTO invite_links (token, inviter_id, `+column+`) VALUES ($1, $2, $3)
			ON CONFLICT (`+column+`, inviter_id) WHERE `+column+` IS NOT NULL DO UPDATE SET token = invite_links.token
			RETURNING token`, token, inviter, id).Scan(&out)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && attempt < 5 {
			continue // another link has that token: draw again
		}
		return out, err
	}
}

func (a *App) handleRoomLink(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRoom(w, r)
	if !ok {
		return
	}
	token, err := a.inviteLink(r.Context(), "room_id", rr.ID, currentUser(r.Context()))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, InviteLink{Token: token})
}

func (a *App) handleSantaLink(w http.ResponseWriter, r *http.Request) {
	s, ok := a.memberSanta(w, r)
	if !ok {
		return
	}
	if s.DrawnAt != nil {
		writeError(w, 409, santaDrawnMsg)
		return
	}
	token, err := a.inviteLink(r.Context(), "secret_santa_id", s.ID, currentUser(r.Context()))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, InviteLink{Token: token})
}

func (a *App) handleRetroLink(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRetro(w, r)
	if !ok {
		return
	}
	if rr.Status != retroOpen {
		writeError(w, 409, retroClosedMsg)
		return
	}
	token, err := a.inviteLink(r.Context(), "retro_id", rr.ID, currentUser(r.Context()))
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, InviteLink{Token: token})
}

type inviteRow struct {
	roomID, santaID, retroID *string
	inviter                  PublicUser
}

// inviteFromPath loads the link in {token}, writing a 404 when there is none.
func (a *App) inviteFromPath(w http.ResponseWriter, r *http.Request) (inviteRow, bool) {
	var l inviteRow
	token := chi.URLParam(r, "token")
	if !inviteTokenRe.MatchString(token) {
		writeError(w, 404, inviteNotFound)
		return l, false
	}
	ctx := r.Context()
	var id, name string
	var handle, avatar *string
	err := a.db.QueryRow(ctx, `
		SELECT l.room_id::text, l.secret_santa_id::text, l.retro_id::text, u.id, u.name, u.handle, u.avatar_url
		FROM invite_links l JOIN users u ON u.id = l.inviter_id WHERE l.token = $1`, token).
		Scan(&l.roomID, &l.santaID, &l.retroID, &id, &name, &handle, &avatar)
	if isNoRows(err) {
		writeError(w, 404, inviteNotFound)
		return l, false
	} else if err != nil {
		a.serverError(w, r, err)
		return l, false
	}
	l.inviter = a.publicUser(ctx, id, name, handle, avatar)
	return l, true
}

// viewer is the person behind the request's session cookie, or "" for someone logged out
// (or when the account service can't say: the preview then shows what everyone sees).
func (a *App) viewer(r *http.Request) string {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return ""
	}
	acc, err := a.accounts.Session(r.Context(), c.Value)
	if err != nil || acc == nil {
		return ""
	}
	id, err := a.linkUser(r.Context(), *acc)
	if err != nil {
		return ""
	}
	return id
}

// noUser stands for a logged-out viewer in queries that compare user ids.
const noUser = "00000000-0000-0000-0000-000000000000"

// handleInvitePreview is public: the invite page shows it to people without an account.
func (a *App) handleInvitePreview(w http.ResponseWriter, r *http.Request) {
	l, ok := a.inviteFromPath(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	me := a.viewer(r)
	if me == "" {
		me = noUser
	}
	out := InvitePreview{Inviter: l.inviter}
	if l.roomID != nil {
		out.Kind = "room"
		var game string
		room := InviteRoom{}
		err := a.db.QueryRow(ctx, `
			SELECT r.code, r.game, r.status, (SELECT count(*) FROM room_players p WHERE p.room_id = r.id),
				EXISTS (SELECT 1 FROM room_players p WHERE p.room_id = r.id AND p.user_id = $2)
			FROM rooms r WHERE r.id = $1`, *l.roomID, me).Scan(&room.Code, &game, &room.Status, &room.Players, &out.Member)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		room.Game, _ = findGame(game)
		out.Room = &room
		switch {
		case room.Status == "closed":
			out.Closed, out.Member = inviteRoomClosed, false
		case out.Member:
		case room.Status == "playing":
			out.Closed, out.Waiting = "A partida já começou nessa sala. Quando acabar, você entra.", true
		case room.Status != "lobby":
			out.Closed, out.Waiting = "A partida acabou de terminar. Quando o host voltar para a sala, você entra.", true
		case room.Players >= room.Game.MaxPlayers:
			out.Closed, out.Waiting = "A sala está cheia. Se alguém sair, você entra.", true
		}
		if me != noUser && !out.Member && room.Status != "closed" {
			held, err := roomsOf(ctx, a.db, me, *l.roomID)
			if err != nil {
				a.serverError(w, r, err)
				return
			}
			if len(held) > 0 {
				c := newConflict(held)
				out.Current, out.Others = &c.Current, c.Others
			}
		}
		writeJSON(w, 200, out)
		return
	}
	if l.retroID != nil {
		out.Kind = "retro"
		rr, err := a.loadRetro(ctx, a.db, *l.retroID, me, false)
		if err != nil {
			a.serverError(w, r, err) // the link goes with its retrospective (ON DELETE CASCADE)
			return
		}
		retro := InviteRetro{Name: rr.Name}
		var inviterIn, removed bool
		err = a.db.QueryRow(ctx, `
			SELECT (SELECT name FROM users WHERE id = $2), count(*), COALESCE(bool_or(user_id = $3), false),
				EXISTS (SELECT 1 FROM retro_removals WHERE retro_id = $1 AND user_id = $4),
				(SELECT count(*) FROM retro_awards WHERE retro_id = $1)
			FROM retro_members WHERE retro_id = $1`, rr.ID, rr.HostID, l.inviter.ID, me).
			Scan(&retro.Host, &retro.Members, &inviterIn, &removed, &retro.Awards)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		out.Retro, out.Member = &retro, rr.Member
		switch {
		case rr.Member:
		case rr.Status != retroOpen:
			out.Closed = retroJoinClosedMsg
		case !inviterIn && rr.InviteID == nil:
			out.Closed = retroLinkGoneMsg
		case removed && rr.InviteID == nil:
			out.Closed = retroRemovedMsg
		case retro.Members >= retroMaxMembers:
			out.Closed = retroFullMsg
		}
		writeJSON(w, 200, out)
		return
	}
	out.Kind = "santa"
	s, err := a.loadSanta(ctx, a.db, *l.santaID, me, false)
	if err != nil {
		a.serverError(w, r, err) // the link goes with its group (ON DELETE CASCADE)
		return
	}
	santa := InviteSanta{Name: s.Name, ExchangeOn: s.ExchangeOn, Budget: s.Budget}
	var inviterIn, removed bool
	err = a.db.QueryRow(ctx, `
		SELECT (SELECT name FROM users WHERE id = $2), count(*), COALESCE(bool_or(user_id = $3), false),
			EXISTS (SELECT 1 FROM secret_santa_removals WHERE secret_santa_id = $1 AND user_id = $4)
		FROM secret_santa_members WHERE secret_santa_id = $1`, s.ID, s.OrganizerID, l.inviter.ID, me).
		Scan(&santa.Organizer, &santa.Members, &inviterIn, &removed)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	out.Santa, out.Member = &santa, s.Member
	switch {
	case s.Member:
	case s.DrawnAt != nil:
		out.Closed = santaDrawnMsg
	case !inviterIn && s.InviteID == nil:
		out.Closed = santaLinkGoneMsg
	case removed && s.InviteID == nil:
		out.Closed = santaRemovedMsg
	case santa.Members >= santaMaxMembers:
		out.Closed = santaFullMsg
	}
	writeJSON(w, 200, out)
}

// handleAcceptInvite joins the room, group or retrospective of a link and says where it is. Someone in another
// room gets a 409 roomConflict, unless the body asks to switch ({"switch": true}).
func (a *App) handleAcceptInvite(w http.ResponseWriter, r *http.Request) {
	l, ok := a.inviteFromPath(w, r)
	if !ok {
		return
	}
	switching, ok := readSwitch(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	var onboarded bool
	if err := a.db.QueryRow(ctx, `SELECT name <> '' AND COALESCE(handle, '') <> '' FROM users WHERE id = $1`, me).Scan(&onboarded); err != nil {
		a.serverError(w, r, err)
		return
	}
	if !onboarded {
		writeError(w, 403, "Escolha seu nome e seu @ antes de entrar.")
		return
	}
	if l.roomID != nil {
		res, err := a.joinRoom(ctx, me, switching, func(tx pgx.Tx) (roomRow, error) { return openRoomByID(ctx, tx, *l.roomID) })
		if isNoRows(err) {
			writeError(w, 410, inviteRoomClosed)
			return
		} else if err != nil {
			a.serverError(w, r, err)
			return
		}
		if res.refused(w) {
			return
		}
		writeJSON(w, 200, map[string]string{"path": "/sala/" + res.room.Code})
		return
	}
	if l.retroID != nil {
		status, msg, err := a.joinRetro(ctx, *l.retroID, me, l.inviter.ID)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		if status != 0 {
			writeError(w, status, msg)
			return
		}
		writeJSON(w, 200, map[string]string{"path": "/retrospectivas/" + *l.retroID})
		return
	}
	status, msg, err := a.joinSanta(ctx, *l.santaID, me, l.inviter.ID)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	writeJSON(w, 200, map[string]string{"path": "/amigo-oculto/" + *l.santaID})
}
