package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"math"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/nelsul/games-night/api/games"
)

// Secret Santa (amigo oculto): a group of friends draws names to swap gifts on an exchange
// date. Members invite their own friends, everyone writes a wish list, the organizer runs
// the draw and each member sees only whom they drew (their giftee). It is a hub feature of
// its own, not a game and not a room.
//
// The pairs are the secret: a member's giftee_id is only ever read for that member, never
// listed, counted, ordered by or logged, not even for the organizer. The one exception is the
// reveal, on the exchange day: the organizer shows the pairs one by one, following the draw's
// circle from the organizer, and only the pairs shown so far ever leave the server. A pair
// shown once is shown to every member from then on: the organizer can't peek alone.
//
// The photos and videos of the exchange go to an album at Albums (albums.go), made by the
// draw, owned by the organizer and shared with the members only.

const (
	santaMaxMembers = 50
	santaMinMembers = 3
	santaMaxName    = 60
	santaMaxText    = 500 // note and wish list
	santaMaxBudget  = 100000
	santaMaxAhead   = 366 // days from today the exchange may be
	santaFeedPage   = 60
	santaHealEvery  = 10 * time.Minute
	santaMaxPreview = 512 << 10
	// santaAlbumsWait bounds the work with Albums that goes on after the phone hangs up.
	santaAlbumsWait = 2 * time.Minute
)

// santaToday is today's date where the friends live. Every date rule uses it, never the
// phone's clock.
const santaToday = `(now() AT TIME ZONE 'America/Sao_Paulo')::date`

const (
	santaNotFound    = "Não encontramos esse amigo oculto."
	santaDrawnMsg    = "O sorteio já foi feito."
	santaFullMsg     = "Esse amigo oculto já tem 50 pessoas."
	santaLinkGoneMsg = "Esse convite não vale mais: quem te chamou saiu do amigo oculto."
	santaRemovedMsg  = "Quem organiza tirou você desse amigo oculto. Para voltar, peça um convite."
	santaOnlyOrgMsg  = "Só quem organiza pode fazer isso."
	santaRevealSoon  = "A revelação começa no dia da troca."
	santaRevealMoved = "A revelação já mudou. Veja a tela de novo."
	santaRevealDate  = "A revelação já começou: a troca não pode ir para depois de hoje."
)

type SecretSantaSummary struct {
	ID           string     `json:"id"`
	Name         string     `json:"name"`
	ExchangeOn   string     `json:"exchange_on"`
	Budget       *int       `json:"budget"`
	Organizer    PublicUser `json:"organizer"`
	IsOrganizer  bool       `json:"is_organizer"`
	Members      int        `json:"members"`
	Drawn        bool       `json:"drawn"`
	DaysLeft     int        `json:"days_left"`
	ExchangeOpen bool       `json:"exchange_open"`
}

// SecretSantaMember has no giftee on purpose: members are listed to everyone.
type SecretSantaMember struct {
	PublicUser
	IsOrganizer bool   `json:"is_organizer"`
	Wishlist    string `json:"wishlist"`
}

type SecretSanta struct {
	ID           string              `json:"id"`
	Name         string              `json:"name"`
	ExchangeOn   string              `json:"exchange_on"`
	Budget       *int                `json:"budget"`
	Note         string              `json:"note"`
	Organizer    PublicUser          `json:"organizer"`
	IsOrganizer  bool                `json:"is_organizer"`
	State        string              `json:"state"` // member, or invited (a preview before joining)
	InviteID     string              `json:"invite_id,omitempty"`
	Drawn        bool                `json:"drawn"`
	DrawnAt      *time.Time          `json:"drawn_at"`
	Today        string              `json:"today"`
	DaysLeft     int                 `json:"days_left"`
	ExchangeOpen bool                `json:"exchange_open"`
	Members      []SecretSantaMember `json:"members"` // by name, never in draw order
	MyWishlist   string              `json:"my_wishlist"`
	Giftee       *SecretSantaMember  `json:"giftee"` // whom I drew: only mine, only after the draw
	Reveal       *SantaReveal        `json:"reveal"` // members only, drawn and on the exchange day
	Photos       string              `json:"photos"` // off, soon or open
	MaxMembers   int                 `json:"max_members"`
}

// SantaReveal is the reveal (revelação) as far as the organizer took it: only the pairs
// shown so far. With chain c (c[0] the organizer, c[k+1] whom c[k] drew) and n members, step
// 2k+1 is c[k]'s turn to give hints, step 2k+2 shows that c[k] drew c[k+1], and step 2n is the
// end, with every pair shown. Going back a step (after a mis-tap) only moves the card on
// screen: Revealed keeps every pair the reveal ever reached.
type SantaReveal struct {
	Step     int                 `json:"step"`  // 0 … 2*total
	Total    int                 `json:"total"` // members
	Done     bool                `json:"done"`
	CanBack  bool                `json:"can_back"` // the organizer may go one step back
	Current  *SantaRevealCurrent `json:"current"`  // nil at step 0 and when done
	Revealed []SantaPair         `json:"revealed"` // shown so far, in the circle's order
}

// SantaRevealCurrent is the step on screen: whose turn it is, and on a shown step whom they drew.
type SantaRevealCurrent struct {
	Giver  PublicUser  `json:"giver"`
	Giftee *PublicUser `json:"giftee"`
}

type SantaPair struct {
	Giver  PublicUser `json:"giver"`
	Giftee PublicUser `json:"giftee"`
}

type SecretSantaInvite struct {
	ID            string     `json:"id"`
	SecretSantaID string     `json:"secret_santa_id"`
	Name          string     `json:"name"`
	ExchangeOn    string     `json:"exchange_on"`
	From          PublicUser `json:"from"`
	Members       int        `json:"members"`
	CreatedAt     time.Time  `json:"created_at"`
}

// SantaMedia is a photo or video of the group's album: Albums' fields, without its user ids.
type SantaMedia struct {
	ID          string        `json:"id"`
	Kind        string        `json:"kind"`
	Status      string        `json:"status"`
	Processing  string        `json:"processing"`
	CreatedAt   string        `json:"created_at"`
	Width       *int          `json:"width"`
	Height      *int          `json:"height"`
	DurationS   *float64      `json:"duration_s"`
	Placeholder string        `json:"placeholder"`
	ThumbURL    string        `json:"thumb_url"`
	PreviewURL  string        `json:"preview_url"`
	DisplayURL  string        `json:"display_url"`
	PosterURL   string        `json:"poster_url"`
	VideoURL    string        `json:"video_url"`
	URL         string        `json:"url"`
	Uploader    SantaUploader `json:"uploader"`
	CanDelete   bool          `json:"can_delete"`
}

type SantaUploader struct {
	Name      string `json:"name"`
	Handle    string `json:"handle"`
	AvatarURL string `json:"avatar_url"`
}

func santaMediaOut(md albumsMedia, canDelete bool) SantaMedia {
	return SantaMedia{
		ID: md.ID, Kind: md.Kind, Status: md.Status, Processing: md.Processing, CreatedAt: md.CreatedAt,
		Width: md.Width, Height: md.Height, DurationS: md.DurationS, Placeholder: md.Placeholder,
		ThumbURL: md.ThumbURL, PreviewURL: md.PreviewURL, DisplayURL: md.DisplayURL, PosterURL: md.PosterURL,
		VideoURL: md.VideoURL, URL: md.URL,
		Uploader:  SantaUploader{Name: md.Uploader.Name, Handle: md.Uploader.Handle, AvatarURL: md.Uploader.AvatarURL},
		CanDelete: canDelete,
	}
}

// santaRow is a group as the current person stands in it.
type santaRow struct {
	ID          string
	Name        string
	ExchangeOn  string // YYYY-MM-DD
	Budget      *int
	Note        string
	OrganizerID string
	DrawnAt     *time.Time
	AlbumID     *string
	RevealStep  int
	RevealMax   int // the furthest step the reveal reached: it never goes down
	Today       string
	DaysLeft    int // exchange_on - today
	Member      bool
	AlbumJoined bool    // the person is already in the album at Albums
	InviteID    *string // the person's pending invite, if any
}

func (s santaRow) open() bool { return s.DaysLeft <= 0 }

// loadSanta reads a group and where me stands in it. With lock, the group row stays locked
// until q (a transaction) ends.
func (a *App) loadSanta(ctx context.Context, q games.Querier, id, me string, lock bool) (santaRow, error) {
	sql := `SELECT s.id, s.name, to_char(s.exchange_on, 'YYYY-MM-DD'), s.budget, s.note, s.organizer_id, s.drawn_at, s.album_id::text, s.reveal_step, s.reveal_max,
			to_char(t.today, 'YYYY-MM-DD'), s.exchange_on - t.today, m.user_id IS NOT NULL, coalesce(m.album_joined, false),
			(SELECT i.id::text FROM secret_santa_invites i WHERE i.secret_santa_id = s.id AND i.to_id = $2 AND i.status = 'pending' LIMIT 1)
		FROM secret_santas s
		CROSS JOIN (SELECT ` + santaToday + ` AS today) t
		LEFT JOIN secret_santa_members m ON m.secret_santa_id = s.id AND m.user_id = $2
		WHERE s.id = $1`
	if lock {
		sql += ` FOR UPDATE OF s`
	}
	var s santaRow
	err := q.QueryRow(ctx, sql, id, me).Scan(&s.ID, &s.Name, &s.ExchangeOn, &s.Budget, &s.Note, &s.OrganizerID, &s.DrawnAt, &s.AlbumID, &s.RevealStep, &s.RevealMax,
		&s.Today, &s.DaysLeft, &s.Member, &s.AlbumJoined, &s.InviteID)
	return s, err
}

// santaPathID reads {id}, writing the group's 404 when it can't be one.
func santaPathID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := chi.URLParam(r, "id")
	if !uuidRe.MatchString(id) {
		writeError(w, 404, santaNotFound)
		return "", false
	}
	return id, true
}

// memberSanta loads the group in {id} when the current person is in it. Anyone else gets the
// same 404 as for a group that doesn't exist.
func (a *App) memberSanta(w http.ResponseWriter, r *http.Request) (santaRow, bool) {
	id, ok := santaPathID(w, r)
	if !ok {
		return santaRow{}, false
	}
	s, err := a.loadSanta(r.Context(), a.db, id, currentUser(r.Context()), false)
	if isNoRows(err) || (err == nil && !s.Member) {
		writeError(w, 404, santaNotFound)
		return s, false
	} else if err != nil {
		a.serverError(w, r, err)
		return s, false
	}
	return s, true
}

// organizerSanta is memberSanta for what only the organizer may do.
func (a *App) organizerSanta(w http.ResponseWriter, r *http.Request) (santaRow, bool) {
	s, ok := a.memberSanta(w, r)
	if ok && s.OrganizerID != currentUser(r.Context()) {
		writeError(w, 403, santaOnlyOrgMsg)
		return s, false
	}
	return s, ok
}

// photos says what the group's photo section is: off (no Albums, or no album), soon (before
// the draw or the exchange day) or open.
func (a *App) santaPhotos(s santaRow) string {
	switch {
	case a.albums == nil:
		return "off"
	case s.DrawnAt == nil:
		return "soon"
	case !s.Member || s.AlbumID == nil:
		// Someone only invited can't join after the draw, so there is nothing for them to see.
		return "off"
	case !s.open():
		return "soon"
	default:
		return "open"
	}
}

// santaView is the group as me sees it. Members get the wish lists, their own giftee and, on
// the exchange day, the reveal; someone only invited gets none of these.
func (a *App) santaView(ctx context.Context, s santaRow, me string) (SecretSanta, error) {
	v := SecretSanta{
		ID: s.ID, Name: s.Name, ExchangeOn: s.ExchangeOn, Budget: s.Budget, Note: s.Note,
		IsOrganizer: s.OrganizerID == me, State: "member", Drawn: s.DrawnAt != nil, DrawnAt: s.DrawnAt,
		Today: s.Today, DaysLeft: s.DaysLeft, ExchangeOpen: s.open(), Photos: a.santaPhotos(s), MaxMembers: santaMaxMembers,
		Members: []SecretSantaMember{},
	}
	if !s.Member {
		v.State, v.InviteID = "invited", deref(s.InviteID)
	}
	rows, err := a.db.Query(ctx, `
		SELECT u.id, u.name, u.handle, u.avatar_url, m.wishlist
		FROM secret_santa_members m JOIN users u ON u.id = m.user_id
		WHERE m.secret_santa_id = $1
		ORDER BY lower(u.name), u.handle, u.id`, s.ID)
	if err != nil {
		return v, err
	}
	defer rows.Close()
	for rows.Next() {
		var m SecretSantaMember
		var id, name string
		var handle, avatar *string
		if err := rows.Scan(&id, &name, &handle, &avatar, &m.Wishlist); err != nil {
			return v, err
		}
		m.PublicUser = a.publicUser(ctx, id, name, handle, avatar)
		m.IsOrganizer = id == s.OrganizerID
		if !s.Member {
			m.Wishlist = ""
		}
		if id == me {
			v.MyWishlist = m.Wishlist
		}
		if m.IsOrganizer {
			v.Organizer = m.PublicUser
		}
		v.Members = append(v.Members, m)
	}
	if err := rows.Err(); err != nil {
		return v, err
	}
	if v.Organizer.ID == "" {
		var name string
		var handle, avatar *string
		if err := a.db.QueryRow(ctx, `SELECT name, handle, avatar_url FROM users WHERE id = $1`, s.OrganizerID).Scan(&name, &handle, &avatar); err != nil {
			return v, err
		}
		v.Organizer = a.publicUser(ctx, s.OrganizerID, name, handle, avatar)
	}
	if s.Member && s.DrawnAt != nil {
		// My own giftee, read from my own row (the reveal reads the others, below).
		var giftee *string
		if err := a.db.QueryRow(ctx, `SELECT giftee_id::text FROM secret_santa_members WHERE secret_santa_id = $1 AND user_id = $2`, s.ID, me).Scan(&giftee); err != nil {
			return v, err
		}
		for _, m := range v.Members {
			if giftee != nil && m.ID == *giftee {
				g := m
				v.Giftee = &g
			}
		}
	}
	if s.Member && s.DrawnAt != nil && s.open() {
		chain, step, furthest, ok, err := a.santaChain(ctx, s)
		if err != nil {
			return v, err
		}
		if ok {
			people := make(map[string]PublicUser, len(v.Members))
			for _, m := range v.Members {
				people[m.ID] = m.PublicUser
			}
			v.Reveal = santaRevealView(chain, step, furthest, people)
		}
	}
	return v, nil
}

// santaChain reads, for the reveal, the draw's circle from the organizer (chain[0] is the
// organizer and chain[k+1] whom chain[k] drew), the step on screen and the furthest step the
// reveal reached, all in one snapshot, so a step never meets the pairs of another draw. ok is
// false when there is nothing to reveal: the group isn't drawn and on its exchange day any
// more, or the pairs aren't one circle. The pairs are read here only to show those the
// organizer revealed already: never log or send the chain itself.
func (a *App) santaChain(ctx context.Context, s santaRow) (chain []string, step, furthest int, ok bool, err error) {
	rows, err := a.db.Query(ctx, `
		SELECT m.user_id::text, coalesce(m.giftee_id::text, ''), s.reveal_step, s.reveal_max
		FROM secret_santa_members m JOIN secret_santas s ON s.id = m.secret_santa_id
		WHERE s.id = $1 AND s.drawn_at IS NOT NULL AND s.exchange_on <= `+santaToday, s.ID)
	if err != nil {
		return nil, 0, 0, false, err
	}
	giftees := map[string]string{}
	var giver, giftee string
	if _, err := pgx.ForEachRow(rows, []any{&giver, &giftee, &step, &furthest}, func() error {
		giftees[giver] = giftee
		return nil
	}); err != nil {
		return nil, 0, 0, false, err
	}
	if len(giftees) == 0 {
		return nil, 0, 0, false, nil
	}
	if chain, ok = santaCircle(s.OrganizerID, giftees); !ok {
		// Only if someone's user was deleted after the draw. Never log the pairs.
		a.log.Warn("secret santa reveal: the pairs are not one circle", "secret_santa", s.ID)
	}
	return chain, step, furthest, ok, nil
}

// santaCircle follows giftees (giver → giftee) from start. ok says the pairs are one circle
// through every giver, back to start, as the draw makes them.
func santaCircle(start string, giftees map[string]string) (chain []string, ok bool) {
	chain = make([]string, 0, len(giftees))
	seen := make(map[string]bool, len(giftees))
	at := start
	for !seen[at] {
		next, in := giftees[at]
		if !in {
			return nil, false
		}
		seen[at] = true
		chain = append(chain, at)
		at = next
	}
	if at != start || len(chain) != len(giftees) {
		return nil, false
	}
	return chain, true
}

// santaRevealView is the reveal at step, with only the pairs shown so far: those up to
// furthest, the furthest step it reached (see SantaReveal).
func santaRevealView(chain []string, step, furthest int, people map[string]PublicUser) *SantaReveal {
	n := len(chain)
	step = max(0, min(step, 2*n))
	furthest = max(step, min(furthest, 2*n))
	r := &SantaReveal{Step: step, Total: n, Done: step == 2*n, CanBack: santaCanBack(step, furthest, n), Revealed: []SantaPair{}}
	for k := range furthest / 2 {
		r.Revealed = append(r.Revealed, SantaPair{Giver: people[chain[k]], Giftee: people[chain[(k+1)%n]]})
	}
	if step > 0 && !r.Done {
		k := (step - 1) / 2
		r.Current = &SantaRevealCurrent{Giver: people[chain[k]]}
		if step%2 == 0 {
			g := people[chain[(k+1)%n]]
			r.Current.Giftee = &g
		}
	}
	return r
}

// writeSanta answers with the group as the current person sees it now.
func (a *App) writeSanta(w http.ResponseWriter, r *http.Request, status int, id string) {
	ctx := r.Context()
	me := currentUser(ctx)
	s, err := a.loadSanta(ctx, a.db, id, me, false)
	if isNoRows(err) {
		writeError(w, 404, santaNotFound)
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	v, err := a.santaView(ctx, s, me)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, status, v)
}

// santaPeople is everyone in a group and everyone invited to it.
func santaPeople(ctx context.Context, q interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}, id string) ([]string, error) {
	rows, err := q.Query(ctx, `
		SELECT user_id::text FROM secret_santa_members WHERE secret_santa_id = $1
		UNION SELECT to_id::text FROM secret_santa_invites WHERE secret_santa_id = $1 AND status = 'pending'`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// santaChannel is the hub key of a group's own socket: its open pages, members only.
func santaChannel(id string) string { return "santa:" + id }

// santaPoke tells an open group page to refetch the group.
var santaPoke = map[string]string{"type": "santa"}

// pokeSanta makes every open page of a group refetch it.
func (a *App) pokeSanta(id string) { a.hub.Send(santaChannel(id), santaPoke) }

// handleSantaSocket keeps a member's group page live: it refetches the group on each poke,
// so the reveal moves on everyone's phone at once.
func (a *App) handleSantaSocket(w http.ResponseWriter, r *http.Request) {
	s, ok := a.memberSanta(w, r)
	if !ok {
		return
	}
	key, me := santaChannel(s.ID), currentUser(r.Context())
	// A page that (re)connects refetches, catching up on what it missed meanwhile.
	a.serveSocket(w, r, key, func() { a.hub.SendTo(key, me, santaPoke) })
}

// notifySanta refreshes the group's open pages, and the inbox and home of everyone in the
// group and everyone invited to it.
func (a *App) notifySanta(ctx context.Context, id string) {
	a.pokeSanta(id)
	people, err := santaPeople(ctx, a.db, id)
	if err != nil {
		a.log.Error("secret santa people", "err", err)
		return
	}
	for _, uid := range people {
		a.notifyUser(uid)
	}
}

// santaName checks a group's name.
func santaName(s string) (string, string) {
	s = strings.TrimSpace(s)
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return "", "Dê um nome ao amigo oculto."
	case n > santaMaxName:
		return "", "O nome pode ter até 60 letras."
	}
	return s, ""
}

// santaDate checks an exchange date: from today to a year from now.
func (a *App) santaDate(ctx context.Context, s string) (string, string, error) {
	const bad = "Escolha uma data de hoje até daqui a um ano."
	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		return "", bad, nil
	}
	var todayS string
	if err := a.db.QueryRow(ctx, `SELECT to_char(`+santaToday+`, 'YYYY-MM-DD')`).Scan(&todayS); err != nil {
		return "", "", err
	}
	today, err := time.Parse(time.DateOnly, todayS)
	if err != nil {
		return "", "", err
	}
	if d.Before(today) || d.After(today.AddDate(0, 0, santaMaxAhead)) {
		return "", bad, nil
	}
	return d.Format(time.DateOnly), "", nil
}

// santaBudget reads the suggested value: null, or whole reais from 1 to 100000.
func santaBudget(raw json.RawMessage) (*int, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return nil, true
	}
	var f float64
	if err := json.Unmarshal(raw, &f); err != nil || f != math.Trunc(f) || f < 1 || f > santaMaxBudget {
		return nil, false
	}
	n := int(f)
	return &n, true
}

// santaText cleans a note or wish list (line breaks kept) and checks its length.
func santaText(s string) (string, bool) {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n"))
	return s, utf8.RuneCountInString(s) <= santaMaxText
}

func (a *App) handleListSantas(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	me := currentUser(ctx)
	rows, err := a.db.Query(ctx, `
		SELECT s.id, s.name, to_char(s.exchange_on, 'YYYY-MM-DD'), s.budget, s.organizer_id = $1, s.drawn_at IS NOT NULL, s.exchange_on - t.today,
			o.id, o.name, o.handle, o.avatar_url,
			(SELECT count(*) FROM secret_santa_members x WHERE x.secret_santa_id = s.id)
		FROM secret_santas s
		JOIN secret_santa_members m ON m.secret_santa_id = s.id AND m.user_id = $1
		JOIN users o ON o.id = s.organizer_id
		CROSS JOIN (SELECT `+santaToday+` AS today) t
		ORDER BY s.exchange_on < t.today, CASE WHEN s.exchange_on >= t.today THEN s.exchange_on END, s.exchange_on DESC, s.created_at`, me)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	defer rows.Close()
	out := []SecretSantaSummary{}
	for rows.Next() {
		var s SecretSantaSummary
		var oid, oname string
		var handle, avatar *string
		if err := rows.Scan(&s.ID, &s.Name, &s.ExchangeOn, &s.Budget, &s.IsOrganizer, &s.Drawn, &s.DaysLeft, &oid, &oname, &handle, &avatar, &s.Members); err != nil {
			a.serverError(w, r, err)
			return
		}
		s.Organizer = a.publicUser(ctx, oid, oname, handle, avatar)
		s.ExchangeOpen = s.DaysLeft <= 0
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, out)
}

func (a *App) handleCreateSanta(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name       string          `json:"name"`
		ExchangeOn string          `json:"exchange_on"`
		Budget     json.RawMessage `json:"budget"`
		Note       string          `json:"note"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	ctx := r.Context()
	name, msg := santaName(in.Name)
	if msg != "" {
		writeError(w, 400, msg)
		return
	}
	day, msg, err := a.santaDate(ctx, in.ExchangeOn)
	if err != nil {
		a.serverError(w, r, err)
		return
	} else if msg != "" {
		writeError(w, 400, msg)
		return
	}
	budget, ok := santaBudget(in.Budget)
	if !ok {
		writeError(w, 400, "Valor sugerido inválido.")
		return
	}
	note, ok := santaText(in.Note)
	if !ok {
		writeError(w, 400, "O recado pode ter até 500 letras.")
		return
	}
	me := currentUser(ctx)
	var id string
	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO secret_santas (name, exchange_on, budget, note, organizer_id) VALUES ($1, $2, $3, $4, $5) RETURNING id`,
			name, day, budget, note, me).Scan(&id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO secret_santa_members (secret_santa_id, user_id) VALUES ($1, $2)`, id, me)
		return err
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.writeSanta(w, r, 201, id)
}

// handleGetSanta shows a group to its members, and a preview to someone invited to it.
func (a *App) handleGetSanta(w http.ResponseWriter, r *http.Request) {
	id, ok := santaPathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	s, err := a.loadSanta(ctx, a.db, id, me, false)
	if isNoRows(err) || (err == nil && !s.Member && s.InviteID == nil) {
		writeError(w, 404, santaNotFound)
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	v, err := a.santaView(ctx, s, me)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, v)
}

// handleUpdateSanta changes only the fields sent; "budget": null clears the suggested value.
func (a *App) handleUpdateSanta(w http.ResponseWriter, r *http.Request) {
	s, ok := a.organizerSanta(w, r)
	if !ok {
		return
	}
	var in map[string]json.RawMessage
	if !decodeJSON(w, r, &in) {
		return
	}
	ctx := r.Context()
	name, day, budget, note := s.Name, s.ExchangeOn, s.Budget, s.Note
	str := func(raw json.RawMessage) (string, bool) {
		var v string
		if string(raw) == "null" || json.Unmarshal(raw, &v) != nil {
			return "", false
		}
		return v, true
	}
	for k, raw := range in {
		var msg string
		switch k {
		case "name":
			v, ok := str(raw)
			if !ok {
				msg = "Dê um nome ao amigo oculto."
			} else {
				name, msg = santaName(v)
			}
		case "exchange_on":
			v, ok := str(raw)
			if !ok {
				msg = "Escolha uma data de hoje até daqui a um ano."
			} else {
				var err error
				if day, msg, err = a.santaDate(ctx, v); err != nil {
					a.serverError(w, r, err)
					return
				}
			}
		case "budget":
			if budget, ok = santaBudget(raw); !ok {
				msg = "Valor sugerido inválido."
			}
		case "note":
			v, isText := str(raw)
			if !isText && string(raw) != "null" {
				msg = "Requisição inválida."
			} else if note, ok = santaText(v); !ok {
				msg = "O recado pode ter até 500 letras."
			}
		default:
			msg = "Requisição inválida."
		}
		if msg != "" {
			writeError(w, 400, msg)
			return
		}
	}
	status, msg := 0, ""
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		locked, err := a.loadSanta(ctx, tx, s.ID, currentUser(ctx), true)
		if err != nil {
			return err
		}
		if locked.RevealMax > 0 && day > locked.Today {
			// The reveal would be hidden again, and with it the pairs everyone saw: the
			// organizer could show them to themself and wipe the trace.
			status, msg = 409, santaRevealDate
			return nil
		}
		_, err = tx.Exec(ctx, `UPDATE secret_santas SET name = $2, exchange_on = $3, budget = $4, note = $5, updated_at = now() WHERE id = $1`,
			s.ID, name, day, budget, note)
		return err
	})
	if isNoRows(err) {
		writeError(w, 404, santaNotFound)
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	if a.albums != nil && s.AlbumID != nil && (name != s.Name || day != s.ExchangeOn) {
		// The album at Albums follows, best effort: the group is what counts. One deleted at
		// Albums is made again, with the new name and day, by the next draw or the organizer's
		// page.
		actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), albumsTimeout)
		defer cancel()
		if err := a.albums.UpdateAlbum(actx, sessionToken(ctx), *s.AlbumID, name, day); err != nil {
			a.log.Warn("albums update", "secret_santa", s.ID, "err", err)
		}
	}
	a.notifySanta(ctx, s.ID)
	a.writeSanta(w, r, 200, s.ID)
}

// handleDeleteSanta: the organizer calls it off. The album stays at Albums, where the
// organizer owns it.
func (a *App) handleDeleteSanta(w http.ResponseWriter, r *http.Request) {
	s, ok := a.organizerSanta(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var people []string
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var err error
		if people, err = santaPeople(ctx, tx, s.ID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM secret_santas WHERE id = $1`, s.ID)
		return err
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.pokeSanta(s.ID)
	for _, uid := range people {
		a.notifyUser(uid)
	}
	w.WriteHeader(204)
}

// handleJoinSanta: someone invited joins, before the draw. Joining twice is fine.
func (a *App) handleJoinSanta(w http.ResponseWriter, r *http.Request) {
	id, ok := santaPathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	status, msg, err := a.joinSanta(ctx, id, currentUser(ctx), "")
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	a.writeSanta(w, r, 200, id)
}

// joinSanta adds me to the group, answering the refusal (status and message) when it can't.
// Joining takes an invite, unless the person comes through a member's invite link: inviter
// is then that member, who must still be in the group, and a link never brings back someone
// the organizer took out (a new invite does).
func (a *App) joinSanta(ctx context.Context, id, me, inviter string) (int, string, error) {
	joined := false
	status, msg := 0, ""
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		s, err := a.loadSanta(ctx, tx, id, me, true)
		switch {
		case isNoRows(err) || (err == nil && !s.Member && s.InviteID == nil && inviter == ""):
			status, msg = 404, santaNotFound
			return nil
		case err != nil:
			return err
		case s.Member:
			return nil
		case s.DrawnAt != nil:
			status, msg = 409, "O sorteio já foi feito. Peça para quem organizou desfazer o sorteio para você entrar."
			return nil
		}
		if inviter != "" && s.InviteID == nil {
			var still, removed bool
			if err := tx.QueryRow(ctx, `SELECT
					EXISTS (SELECT 1 FROM secret_santa_members WHERE secret_santa_id = $1 AND user_id = $2),
					EXISTS (SELECT 1 FROM secret_santa_removals WHERE secret_santa_id = $1 AND user_id = $3)`, id, inviter, me).Scan(&still, &removed); err != nil {
				return err
			}
			switch {
			case !still:
				status, msg = 410, santaLinkGoneMsg
				return nil
			case removed:
				status, msg = 403, santaRemovedMsg
				return nil
			}
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM secret_santa_members WHERE secret_santa_id = $1`, id).Scan(&n); err != nil {
			return err
		}
		if n >= santaMaxMembers {
			status, msg = 409, santaFullMsg
			return nil
		}
		if _, err := tx.Exec(ctx, `INSERT INTO secret_santa_members (secret_santa_id, user_id) VALUES ($1, $2)`, id, me); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE secret_santa_invites SET status = 'accepted' WHERE secret_santa_id = $1 AND to_id = $2 AND status = 'pending'`, id, me); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM secret_santa_removals WHERE secret_santa_id = $1 AND user_id = $2`, id, me); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE secret_santas SET updated_at = now() WHERE id = $1`, id); err != nil {
			return err
		}
		joined = true
		return nil
	})
	if err != nil {
		return 0, "", err
	}
	if joined {
		a.notifySanta(ctx, id)
	}
	return status, msg, nil
}

func (a *App) handleDeclineSantaInvite(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	var santaID string
	err := a.db.QueryRow(ctx, `UPDATE secret_santa_invites SET status = 'declined' WHERE id = $1 AND to_id = $2 AND status = 'pending' RETURNING secret_santa_id::text`,
		id, me).Scan(&santaID)
	if err != nil && !isNoRows(err) {
		a.serverError(w, r, err)
		return
	}
	a.notifyUser(me)
	if santaID != "" {
		a.notifySanta(ctx, santaID)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// santaChange runs change on a group locked for the current person, refusing anything once
// the names are drawn (nobody joins, leaves or is removed after the draw).
func (a *App) santaChange(w http.ResponseWriter, r *http.Request, s santaRow, drawnMsg string, change func(tx pgx.Tx) error) bool {
	ctx := r.Context()
	drawn := false
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		locked, err := a.loadSanta(ctx, tx, s.ID, currentUser(ctx), true)
		if err != nil {
			return err
		}
		if locked.DrawnAt != nil {
			drawn = true
			return nil
		}
		return change(tx)
	})
	switch {
	case isNoRows(err):
		writeError(w, 404, santaNotFound)
	case err != nil:
		a.serverError(w, r, err)
	case drawn:
		writeError(w, 409, drawnMsg)
	default:
		return true
	}
	return false
}

// handleLeaveSanta: a member leaves before the draw. The organizer can't: they delete it.
func (a *App) handleLeaveSanta(w http.ResponseWriter, r *http.Request) {
	s, ok := a.memberSanta(w, r)
	if !ok {
		return
	}
	me := currentUser(r.Context())
	if s.OrganizerID == me {
		writeError(w, 403, "Quem organiza não pode sair. Apague o amigo oculto se ele não vai acontecer.")
		return
	}
	if !a.santaChange(w, r, s, "Depois do sorteio não dá para sair.", func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `DELETE FROM secret_santa_members WHERE secret_santa_id = $1 AND user_id = $2`, s.ID, me)
		return err
	}) {
		return
	}
	if a.albums != nil && s.AlbumID != nil {
		a.santaLeaveAlbum(r.Context(), s)
	}
	a.hub.Kick(santaChannel(s.ID), me)
	a.notifySanta(r.Context(), s.ID)
	a.notifyUser(me)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// santaLeaveAlbum takes someone who left the group out of its album at Albums (made by a draw
// that was undone), as themselves, so they don't see the exchange's photos. Best effort: the
// next draw takes them out too.
func (a *App) santaLeaveAlbum(ctx context.Context, s santaRow) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), santaAlbumsWait)
	defer cancel()
	me, err := a.albumsMe(ctx)
	if err == nil {
		err = a.albums.Leave(ctx, sessionToken(ctx), *s.AlbumID, me)
	}
	if err != nil {
		a.log.Warn("albums leave", "secret_santa", s.ID, "err", err)
	}
}

// handleRemoveSantaMember: the organizer takes someone out, before the draw.
func (a *App) handleRemoveSantaMember(w http.ResponseWriter, r *http.Request) {
	s, ok := a.organizerSanta(w, r)
	if !ok {
		return
	}
	who, ok := pathID(w, r, "userId")
	if !ok {
		return
	}
	if who == s.OrganizerID {
		writeError(w, 400, "Quem organiza não pode sair. Apague o amigo oculto se ele não vai acontecer.")
		return
	}
	if !a.santaChange(w, r, s, "Depois do sorteio não dá para tirar ninguém.", func(tx pgx.Tx) error {
		tag, err := tx.Exec(r.Context(), `DELETE FROM secret_santa_members WHERE secret_santa_id = $1 AND user_id = $2`, s.ID, who)
		if err != nil || tag.RowsAffected() == 0 {
			return err // already gone (they left on their own meanwhile): nothing to remember
		}
		// Remembered so an invite link can't bring them back (joinSanta).
		_, err = tx.Exec(r.Context(), `INSERT INTO secret_santa_removals (secret_santa_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, s.ID, who)
		return err
	}) {
		return
	}
	if a.albums != nil && s.AlbumID != nil {
		// The album of a draw that was undone: they lose access to it now, as the organizer
		// (its owner) takes them out. Best effort: the next draw does it too.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), santaAlbumsWait)
		defer cancel()
		members, err := a.santaAlbumMembers(ctx, s.ID)
		if err == nil {
			err = a.santaSyncAlbum(ctx, s, members)
		}
		if err != nil && !albumMissing(err) {
			a.log.Warn("albums remove", "secret_santa", s.ID, "err", err)
		}
	}
	a.hub.Kick(santaChannel(s.ID), who)
	a.notifySanta(r.Context(), s.ID)
	a.notifyUser(who)
	w.WriteHeader(204)
}

func (a *App) handleSantaWishlist(w http.ResponseWriter, r *http.Request) {
	s, ok := a.memberSanta(w, r)
	if !ok {
		return
	}
	var in struct {
		Wishlist string `json:"wishlist"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	list, ok := santaText(in.Wishlist)
	if !ok {
		writeError(w, 400, "A lista pode ter até 500 letras.")
		return
	}
	ctx := r.Context()
	if _, err := a.db.Exec(ctx, `UPDATE secret_santa_members SET wishlist = $3 WHERE secret_santa_id = $1 AND user_id = $2`, s.ID, currentUser(ctx), list); err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]string{"wishlist": list})
}

// handleSantaFriends lists my friends with whether they are in the group or invited to it.
func (a *App) handleSantaFriends(w http.ResponseWriter, r *http.Request) {
	s, ok := a.memberSanta(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	friends, err := a.friendUsers(ctx)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	rows, err := a.db.Query(ctx, `
		SELECT u.id, u.name, u.handle, u.avatar_url,
			CASE
				WHEN EXISTS (SELECT 1 FROM secret_santa_members m WHERE m.secret_santa_id = $2 AND m.user_id = u.id) THEN 'member'
				WHEN EXISTS (SELECT 1 FROM secret_santa_invites i WHERE i.secret_santa_id = $2 AND i.to_id = u.id AND i.status = 'pending') THEN 'invited'
				ELSE 'none'
			END
		FROM users u
		WHERE u.id = ANY($1::uuid[]) AND NOT u.is_bot
		ORDER BY lower(u.name), u.handle`, friends, s.ID)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	defer rows.Close()
	type friend struct {
		PublicUser
		State string `json:"state"` // member, invited or none
	}
	out := []friend{}
	for rows.Next() {
		var f friend
		var id, name string
		var handle, avatar *string
		if err := rows.Scan(&id, &name, &handle, &avatar, &f.State); err != nil {
			a.serverError(w, r, err)
			return
		}
		f.PublicUser = a.publicUser(ctx, id, name, handle, avatar)
		out = append(out, f)
	}
	if err := rows.Err(); err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, out)
}

// handleInviteToSanta: any member invites one of their friends, before the draw.
func (a *App) handleInviteToSanta(w http.ResponseWriter, r *http.Request) {
	s, ok := a.memberSanta(w, r)
	if !ok {
		return
	}
	var in struct {
		UserID string `json:"user_id"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	if !uuidRe.MatchString(in.UserID) || in.UserID == me {
		writeError(w, 400, "Escolha um amigo para convidar.")
		return
	}
	friends, err := a.areFriends(ctx, me, in.UserID)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if !friends {
		writeError(w, 403, "Só dá para convidar amigos.")
		return
	}
	if s.DrawnAt != nil {
		writeError(w, 409, santaDrawnMsg)
		return
	}
	var member bool
	var n int
	if err := a.db.QueryRow(ctx, `SELECT COALESCE(bool_or(user_id = $2), false), count(*) FROM secret_santa_members WHERE secret_santa_id = $1`,
		s.ID, in.UserID).Scan(&member, &n); err != nil {
		a.serverError(w, r, err)
		return
	}
	if member {
		writeJSON(w, 200, map[string]string{"state": "member"})
		return
	}
	if n >= santaMaxMembers {
		writeError(w, 409, santaFullMsg)
		return
	}
	tag, err := a.db.Exec(ctx, `INSERT INTO secret_santa_invites (secret_santa_id, from_id, to_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		s.ID, me, in.UserID)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.notifyUser(in.UserID)
	if tag.RowsAffected() > 0 { // a second tap on "convidar" doesn't push again
		a.pushSantaInvite(ctx, s, me, in.UserID)
	}
	writeJSON(w, 200, map[string]string{"state": "invited"})
}

// santaInbox is my pending invites to groups not drawn yet, newest first.
func (a *App) santaInbox(ctx context.Context, me string) ([]SecretSantaInvite, error) {
	rows, err := a.db.Query(ctx, `
		SELECT i.id, s.id, s.name, to_char(s.exchange_on, 'YYYY-MM-DD'), i.created_at, u.id, u.name, u.handle, u.avatar_url,
			(SELECT count(*) FROM secret_santa_members m WHERE m.secret_santa_id = s.id)
		FROM secret_santa_invites i
		JOIN secret_santas s ON s.id = i.secret_santa_id AND s.drawn_at IS NULL
		JOIN users u ON u.id = i.from_id
		WHERE i.to_id = $1 AND i.status = 'pending'
		  AND NOT EXISTS (SELECT 1 FROM secret_santa_members m WHERE m.secret_santa_id = s.id AND m.user_id = $1)
		ORDER BY i.created_at DESC LIMIT 10`, me)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SecretSantaInvite{}
	for rows.Next() {
		var in SecretSantaInvite
		var uid, name string
		var handle, avatar *string
		if err := rows.Scan(&in.ID, &in.SecretSantaID, &in.Name, &in.ExchangeOn, &in.CreatedAt, &uid, &name, &handle, &avatar, &in.Members); err != nil {
			return nil, err
		}
		in.From = a.publicUser(ctx, uid, name, handle, avatar)
		out = append(out, in)
	}
	return out, rows.Err()
}

// santaCycle draws the names: the members in a random order, each giving to the next and the
// last to the first. One single cycle, so nobody draws themselves and, with 3 or more, no two
// people draw each other. givers[i] gives to giftees[i]. The result is the secret: never log it.
func santaCycle(members []string) (givers, giftees []string, err error) {
	order := slices.Clone(members)
	for i := len(order) - 1; i > 0; i-- {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
		if err != nil {
			return nil, nil, err
		}
		j := int(n.Int64())
		order[i], order[j] = order[j], order[i]
	}
	giftees = make([]string, len(order))
	for i := range order {
		giftees[i] = order[(i+1)%len(order)]
	}
	return order, giftees, nil
}

// santaDraws keeps two draws of the same group, or two remakes of an album deleted at Albums,
// from running at once (a double tap would otherwise make two albums at Albums). The server
// is a single process.
type santaDraws struct {
	mu   sync.Mutex
	busy map[string]bool
}

func (d *santaDraws) start(id string) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.busy[id] {
		return false
	}
	if d.busy == nil {
		d.busy = map[string]bool{}
	}
	d.busy[id] = true
	return true
}

func (d *santaDraws) done(id string) {
	d.mu.Lock()
	delete(d.busy, id)
	d.mu.Unlock()
}

// handleDrawSanta: the organizer draws the names. With Albums on, the group's album is made
// first (once, even if a draw fails and is tried again) and every member is invited to it;
// if Albums fails, nothing is drawn.
func (a *App) handleDrawSanta(w http.ResponseWriter, r *http.Request) {
	s, ok := a.organizerSanta(w, r)
	if !ok {
		return
	}
	if s.DrawnAt != nil {
		writeError(w, 409, santaDrawnMsg)
		return
	}
	if !a.santaDraws.start(s.ID) {
		writeError(w, 409, "O sorteio já está sendo feito. Espere um instante.")
		return
	}
	defer a.santaDraws.done(s.ID)
	ctx := r.Context()
	var n int
	if err := a.db.QueryRow(ctx, `SELECT count(*) FROM secret_santa_members WHERE secret_santa_id = $1`, s.ID).Scan(&n); err != nil {
		a.serverError(w, r, err)
		return
	}
	if n < santaMinMembers {
		writeError(w, 400, "Chame pelo menos 3 pessoas para sortear.")
		return
	}

	var ready []string // with Albums: the members the album was made ready for
	if a.albums != nil {
		// This goes on if the phone hangs up meanwhile: an album made at Albums whose id were
		// lost would be made again by the next try.
		actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), santaAlbumsWait)
		defer cancel()
		members, err := a.santaAlbumMembers(actx, s.ID)
		if err != nil {
			a.serverError(w, r, err)
			return
		}
		if s.AlbumID != nil {
			err = a.santaSyncAlbum(actx, s, members)
		}
		if s.AlbumID == nil || albumMissing(err) {
			// The first draw, or the organizer deleted the album at Albums: a new one.
			err = a.santaFreshAlbum(actx, &s, members)
		}
		if err == nil {
			err = a.santaInvite(actx, s, members, false)
		}
		if err != nil {
			a.albumsFailed(w, r, err)
			return
		}
		for _, m := range members {
			ready = append(ready, m.UserID)
		}
		slices.Sort(ready)
	}

	status, msg := 0, ""
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var drawn bool
		if err := tx.QueryRow(ctx, `SELECT drawn_at IS NOT NULL FROM secret_santas WHERE id = $1 FOR UPDATE`, s.ID).Scan(&drawn); err != nil {
			return err
		}
		if drawn {
			status, msg = 409, santaDrawnMsg
			return nil
		}
		rows, err := tx.Query(ctx, `SELECT user_id::text FROM secret_santa_members WHERE secret_santa_id = $1`, s.ID)
		if err != nil {
			return err
		}
		members, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		if len(members) < santaMinMembers {
			status, msg = 400, "Chame pelo menos 3 pessoas para sortear."
			return nil
		}
		if a.albums != nil && !slices.Equal(slices.Sorted(slices.Values(members)), ready) {
			// Someone joined, left or was taken out while the album was made ready: they'd be
			// in the draw without an invite to it, or keep one without being in the draw.
			status, msg = 409, "Alguém entrou ou saiu agora. Tente sortear de novo."
			return nil
		}
		givers, giftees, err := santaCycle(members)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE secret_santa_members SET giftee_id = NULL WHERE secret_santa_id = $1`, s.ID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `
			UPDATE secret_santa_members m SET giftee_id = c.giftee
			FROM unnest($2::uuid[], $3::uuid[]) AS c(giver, giftee)
			WHERE m.secret_santa_id = $1 AND m.user_id = c.giver`, s.ID, givers, giftees); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE secret_santas SET drawn_at = now(), reveal_step = 0, reveal_max = 0, updated_at = now() WHERE id = $1`, s.ID)
		return err
	})
	if err != nil {
		// pgx errors never carry the arguments, so the pairs can't end up in the log.
		a.serverError(w, r, err)
		return
	}
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	a.notifySanta(ctx, s.ID)
	a.pushSantaDrawn(ctx, s, currentUser(ctx))
	a.writeSanta(w, r, 200, s.ID)
}

// santaAlbumMember is a member as the group's album at Albums sees them.
type santaAlbumMember struct {
	UserID    string
	AccountID *string
	Handle    string // lower case, "" without one: Albums knows people by it too
	Joined    bool   // album_joined: in the album at Albums
}

func (a *App) santaAlbumMembers(ctx context.Context, id string) ([]santaAlbumMember, error) {
	rows, err := a.db.Query(ctx, `
		SELECT m.user_id::text, u.account_id::text, lower(coalesce(u.handle::text, '')), m.album_joined
		FROM secret_santa_members m JOIN users u ON u.id = m.user_id
		WHERE m.secret_santa_id = $1
		ORDER BY m.joined_at, u.id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (santaAlbumMember, error) {
		var m santaAlbumMember
		err := row.Scan(&m.UserID, &m.AccountID, &m.Handle, &m.Joined)
		return m, err
	})
}

// santaSetJoined records whether a member is in the group's album at Albums.
func (a *App) santaSetJoined(ctx context.Context, id, userID string, joined bool) error {
	_, err := a.db.Exec(ctx, `UPDATE secret_santa_members SET album_joined = $3 WHERE secret_santa_id = $1 AND user_id = $2`, id, userID, joined)
	return err
}

// santaFreshAlbum makes the group's album at Albums, as the organizer, and stores it at once
// (in place of one deleted at Albums, if any), so a draw that fails later and is tried again
// reuses it. Only the organizer, its owner, is in a new album.
func (a *App) santaFreshAlbum(ctx context.Context, s *santaRow, members []santaAlbumMember) error {
	albumID, err := a.albums.CreateAlbum(ctx, sessionToken(ctx), s.Name, s.ExchangeOn)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `UPDATE secret_santas SET album_id = $2 WHERE id = $1`, s.ID, albumID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE secret_santa_members SET album_joined = (user_id = $2) WHERE secret_santa_id = $1`, s.ID, s.OrganizerID)
		return err
	})
	if err != nil {
		return err
	}
	s.AlbumID = &albumID
	for i := range members {
		members[i].Joined = members[i].UserID == s.OrganizerID
	}
	return nil
}

// santaSyncAlbum makes the album's people match the group's members, as the organizer (the
// album's owner). Members only change before the draw, but the album can be older than that
// (made by a draw that was undone, or that failed later on), so whoever it has, or has
// invited, who left the group or was taken out loses access to it. Both apps know people by
// their @. A member who left the album in the Albums app is marked out of it, to be invited
// again, and one who joined it there is marked in. An album deleted at Albums answers 404.
func (a *App) santaSyncAlbum(ctx context.Context, s santaRow, members []santaAlbumMember) error {
	token := sessionToken(ctx)
	people, err := a.albums.People(ctx, token, *s.AlbumID)
	if err != nil {
		return err
	}
	group := map[string]bool{}
	for _, m := range members {
		if m.Handle != "" {
			group[m.Handle] = true
		}
	}
	in := map[string]bool{}
	for _, p := range people {
		h := strings.ToLower(p.Handle)
		switch {
		case p.Role == "owner":
		case !group[h]:
			if err := a.albums.Remove(ctx, token, *s.AlbumID, p); err != nil {
				return err
			}
		case !p.Invited:
			in[h] = true
		}
	}
	for i, m := range members {
		joined := m.UserID == s.OrganizerID || (m.Handle != "" && in[m.Handle])
		if joined != m.Joined {
			if err := a.santaSetJoined(ctx, s.ID, m.UserID, joined); err != nil {
				return err
			}
			members[i].Joined = joined
		}
	}
	return nil
}

// santaInvite invites, as the organizer, the members not in the album yet; someone Albums says
// is in already is marked so. With keepGoing, failures are logged and the others still
// invited; without, the first one stops it.
func (a *App) santaInvite(ctx context.Context, s santaRow, members []santaAlbumMember, keepGoing bool) error {
	for i, m := range members {
		if m.Joined || m.AccountID == nil {
			continue
		}
		in, err := a.albums.Invite(ctx, sessionToken(ctx), *s.AlbumID, *m.AccountID)
		if err == nil && in {
			if err = a.santaSetJoined(ctx, s.ID, m.UserID, true); err == nil {
				members[i].Joined = true
			}
		}
		if err != nil {
			if !keepGoing {
				return err
			}
			a.log.Warn("albums invite", "secret_santa", s.ID, "err", err)
		}
	}
	return nil
}

// handleUndoSantaDraw: the organizer clears the pairs and opens the group again, until the
// exchange day.
func (a *App) handleUndoSantaDraw(w http.ResponseWriter, r *http.Request) {
	s, ok := a.organizerSanta(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	status, msg := 0, ""
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		locked, err := a.loadSanta(ctx, tx, s.ID, currentUser(ctx), true)
		if err != nil {
			return err
		}
		switch {
		case locked.DrawnAt == nil:
			status, msg = 409, "O sorteio ainda não foi feito."
			return nil
		case locked.open():
			status, msg = 409, "No dia da troca não dá mais para desfazer o sorteio."
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE secret_santa_members SET giftee_id = NULL WHERE secret_santa_id = $1`, s.ID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `UPDATE secret_santas SET drawn_at = NULL, reveal_step = 0, reveal_max = 0, updated_at = now() WHERE id = $1`, s.ID)
		return err
	})
	if isNoRows(err) {
		writeError(w, 404, santaNotFound)
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	a.notifySanta(ctx, s.ID)
	a.writeSanta(w, r, 200, s.ID)
}

// santaCanBack says the reveal at step may go one step back, after a mis-tap: only from the
// furthest step it reached (so once, and never hiding a pair anyone saw), and never from the end.
func santaCanBack(step, furthest, n int) bool {
	return step > 0 && step == furthest && step < 2*n
}

// handleSantaReveal: the organizer moves the reveal on the exchange day. "from" is the step the
// page shows and "to" the next step (start, reveal, next), the one before (back, see
// santaCanBack) or the end (reveal everything). Anything else means the page is behind, a
// double tap or another phone say: it is refused, never skipping a step or going the wrong way.
func (a *App) handleSantaReveal(w http.ResponseWriter, r *http.Request) {
	s, ok := a.organizerSanta(w, r)
	if !ok {
		return
	}
	var in struct {
		From *int `json:"from"`
		To   *int `json:"to"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if in.From == nil || in.To == nil {
		writeError(w, 400, "Requisição inválida.")
		return
	}
	from, to := *in.From, *in.To
	ctx := r.Context()
	status, msg := 0, ""
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		locked, err := a.loadSanta(ctx, tx, s.ID, currentUser(ctx), true)
		if err != nil {
			return err
		}
		if locked.DrawnAt == nil || !locked.open() {
			status, msg = 409, santaRevealSoon
			return nil
		}
		// Nobody joins or leaves after the draw, so the count is the circle's length.
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM secret_santa_members WHERE secret_santa_id = $1`, s.ID).Scan(&n); err != nil {
			return err
		}
		step, end := locked.RevealStep, 2*n
		forward := to > step && (to == step+1 || to == end)
		back := to == step-1 && santaCanBack(step, locked.RevealMax, n)
		if from != step || to < 0 || to > end || (!forward && !back) {
			status, msg = 409, santaRevealMoved
			return nil
		}
		_, err = tx.Exec(ctx, `UPDATE secret_santas SET reveal_step = $2, reveal_max = greatest(reveal_max, $2) WHERE id = $1`, s.ID, to)
		return err
	})
	if isNoRows(err) {
		writeError(w, 404, santaNotFound)
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	// Only the open pages: nothing in anyone's inbox or home changes.
	a.pokeSanta(s.ID)
	a.writeSanta(w, r, 200, s.ID)
}

// santaAlbum checks the group's photos are open and puts the current member in its album at
// Albums the first time (they were invited by the draw).
func (a *App) santaAlbum(w http.ResponseWriter, r *http.Request) (santaRow, bool) {
	s, ok := a.memberSanta(w, r)
	if !ok {
		return s, false
	}
	switch a.santaPhotos(s) {
	case "off":
		writeError(w, 409, "Este amigo oculto não tem fotos.")
		return s, false
	case "soon":
		writeError(w, 409, "As fotos abrem no dia da troca.")
		return s, false
	}
	if !s.AlbumJoined {
		ctx := r.Context()
		if err := a.albums.Join(ctx, sessionToken(ctx), *s.AlbumID); err != nil {
			a.albumsFailed(w, r, err)
			return s, false
		}
		if _, err := a.db.Exec(ctx, `UPDATE secret_santa_members SET album_joined = true WHERE secret_santa_id = $1 AND user_id = $2`, s.ID, currentUser(ctx)); err != nil {
			a.serverError(w, r, err)
			return s, false
		}
		s.AlbumJoined = true
	}
	return s, true
}

// santaHeals remembers when each group's album invites were last sent again.
type santaHeals struct {
	mu   sync.Mutex
	last map[string]time.Time
}

func (h *santaHeals) due(id string, now time.Time) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if t, ok := h.last[id]; ok && now.Sub(t) < santaHealEvery {
		return false
	}
	if h.last == nil || len(h.last) > 10000 {
		h.last = map[string]time.Time{}
	}
	h.last[id] = now
	return true
}

// healSantaAlbum invites again, as the organizer, the members not in the album yet (someone
// who declined the invite in the Albums app, say), at most every 10 minutes per group. The
// invites go out after the answer, since there may be many; Albums ignores repeats and
// failures are only logged.
func (a *App) healSantaAlbum(ctx context.Context, s santaRow) {
	members, err := a.santaAlbumMembers(ctx, s.ID)
	out := func(m santaAlbumMember) bool { return !m.Joined && m.AccountID != nil }
	if err != nil || !slices.ContainsFunc(members, out) || !a.santaHeals.due(s.ID, time.Now()) {
		return
	}
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), santaAlbumsWait)
	a.background.Go(func() {
		defer cancel()
		_ = a.santaInvite(ctx, s, members, true)
	})
}

// santaAlbumCall runs a call on the group's album (the feed, or starting an upload) for the
// current member, and tries once more when Albums answers 404: the album doesn't know them any
// more. For the organizer, its owner, that means it was deleted at Albums, so a new one is made
// and the members are invited to it. Anyone else left it in the Albums app (or it is gone):
// they're marked out of it and join again if they're invited; if not, the organizer's page
// invites them again.
func (a *App) santaAlbumCall(ctx context.Context, s *santaRow, call func(albumID string) error) error {
	err := call(*s.AlbumID)
	if !albumMissing(err) {
		return err
	}
	me := currentUser(ctx)
	if me != s.OrganizerID {
		if err := a.santaSetJoined(ctx, s.ID, me, false); err != nil {
			return err
		}
		if err := a.albums.Join(ctx, sessionToken(ctx), *s.AlbumID); err != nil {
			return err
		}
		if err := a.santaSetJoined(ctx, s.ID, me, true); err != nil {
			return err
		}
		return call(*s.AlbumID)
	}
	if !a.santaDraws.start(s.ID) {
		return err // another request of theirs is making the new album
	}
	defer a.santaDraws.done(s.ID)
	actx, cancel := context.WithTimeout(context.WithoutCancel(ctx), santaAlbumsWait)
	defer cancel()
	members, err := a.santaAlbumMembers(actx, s.ID)
	if err == nil {
		err = a.santaFreshAlbum(actx, s, members)
	}
	if err != nil {
		return err
	}
	_ = a.santaInvite(actx, *s, members, true)
	return call(*s.AlbumID)
}

func (a *App) handleSantaMedia(w http.ResponseWriter, r *http.Request) {
	s, ok := a.santaAlbum(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	before := r.URL.Query().Get("before")
	organizer := s.OrganizerID == me
	if organizer && before == "" {
		a.healSantaAlbum(ctx, s)
	}
	var page albumsPage
	err := a.santaAlbumCall(ctx, &s, func(albumID string) (err error) {
		page, err = a.albums.ListMedia(ctx, sessionToken(ctx), albumID, before, santaFeedPage)
		return err
	})
	if err != nil {
		a.albumsFailed(w, r, err)
		return
	}
	mine := ""
	if !organizer && len(page.Items) > 0 {
		if mine, err = a.albumsMe(ctx); err != nil {
			a.albumsFailed(w, r, err)
			return
		}
	}
	items := make([]SantaMedia, 0, len(page.Items))
	for _, md := range page.Items {
		// The organizer owns the album, so they may delete anything in it.
		items = append(items, santaMediaOut(md, organizer || md.Uploader.ID == mine))
	}
	writeJSON(w, 200, map[string]any{"items": items, "next": page.Next})
}

func (a *App) handleStartSantaUpload(w http.ResponseWriter, r *http.Request) {
	s, ok := a.santaAlbum(w, r)
	if !ok {
		return
	}
	var in struct {
		Filename    string `json:"filename"`
		ContentType string `json:"content_type"`
		Size        int64  `json:"size"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	ctx := r.Context()
	var up albumsUpload
	err := a.santaAlbumCall(ctx, &s, func(albumID string) (err error) {
		up, err = a.albums.StartUpload(ctx, sessionToken(ctx), albumID, in.Filename, in.ContentType, in.Size)
		return err
	})
	if err != nil {
		a.albumsFailed(w, r, err)
		return
	}
	writeJSON(w, 201, map[string]any{
		"media":      map[string]string{"id": up.Media.ID, "kind": up.Media.Kind, "status": up.Media.Status},
		"part_size":  up.PartSize,
		"part_count": up.PartCount,
	})
}

// santaMediaID reads {mediaId} after santaAlbum let the person in.
func santaMediaID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := chi.URLParam(r, "mediaId")
	if !uuidRe.MatchString(id) {
		writeError(w, 404, "Foto ou vídeo não encontrado.")
		return "", false
	}
	return id, true
}

func (a *App) handleSantaPartURLs(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.santaAlbum(w, r); !ok {
		return
	}
	mediaID, ok := santaMediaID(w, r)
	if !ok {
		return
	}
	var in struct {
		Parts []int `json:"parts"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if len(in.Parts) == 0 || len(in.Parts) > 100 {
		writeError(w, 400, "Peça de 1 a 100 partes por vez.")
		return
	}
	for _, n := range in.Parts {
		if n < 1 {
			writeError(w, 400, "Parte inválida.")
			return
		}
	}
	ctx := r.Context()
	parts, err := a.albums.PartURLs(ctx, sessionToken(ctx), mediaID, in.Parts)
	if err != nil {
		a.albumsFailed(w, r, err)
		return
	}
	writeJSON(w, 200, map[string]any{"parts": parts})
}

// handleSantaPreview passes the low-res picture the phone made on to Albums, which shows it
// while the original uploads.
func (a *App) handleSantaPreview(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.santaAlbum(w, r); !ok {
		return
	}
	mediaID, ok := santaMediaID(w, r)
	if !ok {
		return
	}
	ctype := strings.ToLower(strings.TrimSpace(strings.Split(r.Header.Get("Content-Type"), ";")[0]))
	if ctype != "image/jpeg" && ctype != "image/webp" {
		writeError(w, 400, "A prévia deve ser JPEG ou WEBP.")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, santaMaxPreview))
	if err != nil || len(data) == 0 {
		writeError(w, 400, "A prévia pode ter até 512 KB.")
		return
	}
	ctx := r.Context()
	if err := a.albums.Preview(ctx, sessionToken(ctx), mediaID, ctype, data); err != nil {
		a.albumsFailed(w, r, err)
		return
	}
	w.WriteHeader(204)
}

func (a *App) handleCompleteSantaUpload(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.santaAlbum(w, r); !ok {
		return
	}
	mediaID, ok := santaMediaID(w, r)
	if !ok {
		return
	}
	var in struct {
		ETags []string `json:"etags"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if in.ETags == nil {
		in.ETags = []string{}
	}
	ctx := r.Context()
	md, err := a.albums.Complete(ctx, sessionToken(ctx), mediaID, in.ETags)
	if err != nil {
		a.albumsFailed(w, r, err)
		return
	}
	// Only the uploader completes an upload, so it's theirs to delete.
	writeJSON(w, 200, santaMediaOut(md, true))
}

// handleDeleteSantaMedia: Albums decides who may (the uploader, or the organizer who owns the album).
func (a *App) handleDeleteSantaMedia(w http.ResponseWriter, r *http.Request) {
	if _, ok := a.santaAlbum(w, r); !ok {
		return
	}
	mediaID, ok := santaMediaID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	if err := a.albums.DeleteMedia(ctx, sessionToken(ctx), mediaID); err != nil {
		a.albumsFailed(w, r, err)
		return
	}
	w.WriteHeader(204)
}
