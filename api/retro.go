package main

import (
	"context"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/nelsul/games-night/api/games"
)

// Retrospectives (retrospectivas): friends hand out awards to each other, like a year-end
// ceremony. Someone opens a retrospective (they are its host) and brings friends in. While it
// is open, every member adds awards ("quem mais dorme", "mais falante"…); whoever added an
// award can delete it, and the host can delete any. When the host closes it, nobody joins or
// adds awards any more and the voting starts: in each award, every member votes for one member
// (themselves included). Then the host starts the reveal and shows the winners one award at a
// time, in the order they choose, live on everyone's phone. It is a hub feature of its own,
// like Secret Santa: not a game and not a room.
//
// The votes are the secret. A vote is only ever read for its own voter. What an award got is
// counted, per nominee, only once the host reveals it: until then no count, winner or hint of
// them leaves the server, not even for the host. Who voted for whom is never sent or logged.

const (
	retroMaxMembers = 50
	retroMinMembers = 2 // to close it and vote
	retroMaxAwards  = 40
	retroMaxName    = 60
	retroMaxTitle   = 60
)

const (
	retroNotFound      = "Não encontramos essa retrospectiva."
	retroOnlyHostMsg   = "Só o host pode fazer isso."
	retroFullMsg       = "Essa retrospectiva já tem 50 pessoas."
	retroClosedMsg     = "A sala já fechou para a votação."
	retroJoinClosedMsg = "A sala já fechou para a votação. Peça para o host reabrir para você entrar."
	retroLinkGoneMsg   = "Esse convite não vale mais: quem te chamou saiu da retrospectiva."
	retroRemovedMsg    = "O host tirou você dessa retrospectiva. Para voltar, peça um convite."
	retroAwardGoneMsg  = "Esse prêmio não existe mais."
	retroNotVotingMsg  = "A votação não está aberta."
	retroRevealingMsg  = "A revelação já começou."
	retroMovedMsg      = "A revelação já mudou. Veja a tela de novo."
)

// The phases of a retrospective. "done" is never stored: it is the reveal once every award
// was shown and the stage is empty.
const (
	retroOpen   = "open"
	retroVoting = "voting"
	retroReveal = "reveal"
	retroDone   = "done"
)

type RetroSummary struct {
	ID       string     `json:"id"`
	Name     string     `json:"name"`
	Host     PublicUser `json:"host"`
	IsHost   bool       `json:"is_host"`
	Status   string     `json:"status"` // open, voting, reveal or done
	Members  int        `json:"members"`
	Awards   int        `json:"awards"`
	MyVotes  int        `json:"my_votes"` // awards I voted in
	Revealed int        `json:"revealed"` // awards shown so far
}

// RetroMember has no votes on purpose, only whether the member voted in every award.
type RetroMember struct {
	PublicUser
	IsHost bool `json:"is_host"`
	Voted  bool `json:"voted"`
}

// RetroAward is an award as one member sees it. Winners, Results and Votes stay empty until
// the host reveals it; MyVote is the only vote ever sent, to its own voter.
type RetroAward struct {
	ID         string        `json:"id"`
	Title      string        `json:"title"`
	CreatedBy  *PublicUser   `json:"created_by"` // nil once that person's account is gone
	CanDelete  bool          `json:"can_delete"`
	MyVote     string        `json:"my_vote"` // the member I voted for, or ""
	Revealed   bool          `json:"revealed"`
	RevealedAt *time.Time    `json:"revealed_at"`
	Winners    []PublicUser  `json:"winners"` // the most voted; several on a tie, none without votes
	Results    []RetroResult `json:"results"` // everyone who got a vote, most voted first
	Votes      int           `json:"votes"`
}

type RetroResult struct {
	User  PublicUser `json:"user"`
	Votes int        `json:"votes"`
}

type Retro struct {
	ID         string        `json:"id"`
	Name       string        `json:"name"`
	Host       PublicUser    `json:"host"`
	IsHost     bool          `json:"is_host"`
	State      string        `json:"state"` // member, or invited (a preview before joining)
	InviteID   string        `json:"invite_id,omitempty"`
	Status     string        `json:"status"`  // open, voting, reveal or done
	Members    []RetroMember `json:"members"` // by name
	Awards     []RetroAward  `json:"awards"`  // in the order they were added; none for someone only invited
	AwardCount int           `json:"award_count"`
	// StageAwardID is the award on stage during the reveal, or "": in suspense while that
	// award isn't revealed, then showing its winner.
	StageAwardID string    `json:"stage_award_id"`
	MaxMembers   int       `json:"max_members"`
	MinMembers   int       `json:"min_members"`
	MaxAwards    int       `json:"max_awards"`
	CreatedAt    time.Time `json:"created_at"`
}

type RetroInvite struct {
	ID        string     `json:"id"`
	RetroID   string     `json:"retro_id"`
	Name      string     `json:"name"`
	From      PublicUser `json:"from"`
	Members   int        `json:"members"`
	CreatedAt time.Time  `json:"created_at"`
}

// retroRow is a retrospective as the current person stands in it.
type retroRow struct {
	ID           string
	Name         string
	HostID       string
	Status       string // as stored: open, voting or reveal
	StageAwardID *string
	CreatedAt    time.Time
	Member       bool
	InviteID     *string // the person's pending invite, if any
}

// loadRetro reads a retrospective and where me stands in it. With lock, its row stays locked
// until q (a transaction) ends.
func (a *App) loadRetro(ctx context.Context, q games.Querier, id, me string, lock bool) (retroRow, error) {
	sql := `SELECT r.id, r.name, r.host_id, r.status, r.stage_award_id::text, r.created_at, m.user_id IS NOT NULL,
			(SELECT i.id::text FROM retro_invites i WHERE i.retro_id = r.id AND i.to_id = $2 AND i.status = 'pending' LIMIT 1)
		FROM retros r
		LEFT JOIN retro_members m ON m.retro_id = r.id AND m.user_id = $2
		WHERE r.id = $1`
	if lock {
		sql += ` FOR UPDATE OF r`
	}
	var rr retroRow
	err := q.QueryRow(ctx, sql, id, me).Scan(&rr.ID, &rr.Name, &rr.HostID, &rr.Status, &rr.StageAwardID, &rr.CreatedAt, &rr.Member, &rr.InviteID)
	return rr, err
}

// retroPathID reads {id}, writing the retrospective's 404 when it can't be one.
func retroPathID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := chi.URLParam(r, "id")
	if !uuidRe.MatchString(id) {
		writeError(w, 404, retroNotFound)
		return "", false
	}
	return id, true
}

// memberRetro loads the retrospective in {id} when the current person is in it. Anyone else
// gets the same 404 as for one that doesn't exist.
func (a *App) memberRetro(w http.ResponseWriter, r *http.Request) (retroRow, bool) {
	id, ok := retroPathID(w, r)
	if !ok {
		return retroRow{}, false
	}
	rr, err := a.loadRetro(r.Context(), a.db, id, currentUser(r.Context()), false)
	if isNoRows(err) || (err == nil && !rr.Member) {
		writeError(w, 404, retroNotFound)
		return rr, false
	} else if err != nil {
		a.serverError(w, r, err)
		return rr, false
	}
	return rr, true
}

// hostRetro is memberRetro for what only the host may do.
func (a *App) hostRetro(w http.ResponseWriter, r *http.Request) (retroRow, bool) {
	rr, ok := a.memberRetro(w, r)
	if ok && rr.HostID != currentUser(r.Context()) {
		writeError(w, 403, retroOnlyHostMsg)
		return rr, false
	}
	return rr, ok
}

// retroTx runs change on the retrospective, locked, as the current person stands in it now
// (a member still, or it answers the 404). change answers a refusal (status and message)
// before writing anything, or 0 to go through. ok says it went through.
func (a *App) retroTx(w http.ResponseWriter, r *http.Request, id string, change func(tx pgx.Tx, locked retroRow) (int, string, error)) bool {
	ctx := r.Context()
	status, msg := 0, ""
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		locked, err := a.loadRetro(ctx, tx, id, currentUser(ctx), true)
		if isNoRows(err) || (err == nil && !locked.Member) {
			status, msg = 404, retroNotFound
			return nil
		} else if err != nil {
			return err
		}
		status, msg, err = change(tx, locked)
		return err
	})
	switch {
	case err != nil:
		a.serverError(w, r, err)
	case status != 0:
		writeError(w, status, msg)
	default:
		return true
	}
	return false
}

// retroStatus is the phase people see: the stored one, or done once the reveal showed every
// award and left the stage.
func retroStatus(stored string, staged bool, unrevealed int) string {
	if stored == retroReveal && !staged && unrevealed == 0 {
		return retroDone
	}
	return stored
}

// retroView is the retrospective as me sees it. Members get the awards, their own votes and,
// for the awards revealed so far, the results; someone only invited gets who is in and how
// many awards there are.
func (a *App) retroView(ctx context.Context, rr retroRow, me string) (Retro, error) {
	v := Retro{
		ID: rr.ID, Name: rr.Name, IsHost: rr.HostID == me, State: "member", StageAwardID: deref(rr.StageAwardID),
		MaxMembers: retroMaxMembers, MinMembers: retroMinMembers, MaxAwards: retroMaxAwards, CreatedAt: rr.CreatedAt,
		Members: []RetroMember{}, Awards: []RetroAward{},
	}
	if !rr.Member {
		v.State, v.InviteID, v.StageAwardID = "invited", deref(rr.InviteID), ""
	}

	// How many awards each member voted in: a count of their own votes, never whom they chose.
	rows, err := a.db.Query(ctx, `
		SELECT u.id, u.name, u.handle, u.avatar_url,
			(SELECT count(*) FROM retro_votes x WHERE x.retro_id = m.retro_id AND x.voter_id = m.user_id)
		FROM retro_members m JOIN users u ON u.id = m.user_id
		WHERE m.retro_id = $1
		ORDER BY lower(u.name), u.handle, u.id`, rr.ID)
	if err != nil {
		return v, err
	}
	voted := map[string]int{}
	people := map[string]PublicUser{}
	order := map[string]int{}
	var id, name string
	var handle, avatar *string
	var n int
	if _, err := pgx.ForEachRow(rows, []any{&id, &name, &handle, &avatar, &n}, func() error {
		m := RetroMember{PublicUser: a.publicUser(ctx, id, name, handle, avatar), IsHost: id == rr.HostID}
		voted[id], people[id], order[id] = n, m.PublicUser, len(v.Members)
		if m.IsHost {
			v.Host = m.PublicUser
		}
		v.Members = append(v.Members, m)
		return nil
	}); err != nil {
		return v, err
	}
	if v.Host.ID == "" {
		if err := a.db.QueryRow(ctx, `SELECT name, handle, avatar_url FROM users WHERE id = $1`, rr.HostID).Scan(&name, &handle, &avatar); err != nil {
			return v, err
		}
		v.Host = a.publicUser(ctx, rr.HostID, name, handle, avatar)
	}

	var unrevealed int
	if err := a.db.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE revealed_at IS NULL) FROM retro_awards WHERE retro_id = $1`, rr.ID).
		Scan(&v.AwardCount, &unrevealed); err != nil {
		return v, err
	}
	v.Status = retroStatus(rr.Status, rr.StageAwardID != nil, unrevealed)
	if !rr.Member {
		return v, nil
	}
	for i := range v.Members {
		v.Members[i].Voted = v.AwardCount > 0 && voted[v.Members[i].ID] >= v.AwardCount
	}

	// The awards, each with my own vote (mv is my row only).
	rows, err = a.db.Query(ctx, `
		SELECT w.id, w.title, w.revealed_at, coalesce(mv.nominee_id::text, ''), u.id, u.name, u.handle, u.avatar_url
		FROM retro_awards w
		LEFT JOIN users u ON u.id = w.created_by
		LEFT JOIN retro_votes mv ON mv.award_id = w.id AND mv.voter_id = $2
		WHERE w.retro_id = $1
		ORDER BY w.created_at, w.id`, rr.ID, me)
	if err != nil {
		return v, err
	}
	at := map[string]int{}
	var aw RetroAward
	var by, byName *string
	if _, err := pgx.ForEachRow(rows, []any{&aw.ID, &aw.Title, &aw.RevealedAt, &aw.MyVote, &by, &byName, &handle, &avatar}, func() error {
		w := RetroAward{ID: aw.ID, Title: aw.Title, RevealedAt: aw.RevealedAt, MyVote: aw.MyVote, Revealed: aw.RevealedAt != nil,
			Winners: []PublicUser{}, Results: []RetroResult{}}
		if by != nil {
			u := a.publicUser(ctx, *by, deref(byName), handle, avatar)
			w.CreatedBy = &u
		}
		w.CanDelete = rr.Status == retroOpen && (v.IsHost || (by != nil && *by == me))
		at[w.ID] = len(v.Awards)
		v.Awards = append(v.Awards, w)
		return nil
	}); err != nil {
		return v, err
	}

	// What the revealed awards got. The votes of an award not revealed yet are not even read.
	rows, err = a.db.Query(ctx, `
		SELECT x.award_id, x.nominee_id, count(*)
		FROM retro_votes x JOIN retro_awards w ON w.id = x.award_id
		WHERE w.retro_id = $1 AND w.revealed_at IS NOT NULL
		GROUP BY x.award_id, x.nominee_id`, rr.ID)
	if err != nil {
		return v, err
	}
	var awardID, nominee string
	if _, err := pgx.ForEachRow(rows, []any{&awardID, &nominee, &n}, func() error {
		i, ok := at[awardID]
		if u, in := people[nominee]; ok && in {
			v.Awards[i].Results = append(v.Awards[i].Results, RetroResult{User: u, Votes: n})
			v.Awards[i].Votes += n
		}
		return nil
	}); err != nil {
		return v, err
	}
	for i := range v.Awards {
		res := v.Awards[i].Results
		sort.SliceStable(res, func(x, y int) bool {
			if res[x].Votes != res[y].Votes {
				return res[x].Votes > res[y].Votes
			}
			return order[res[x].User.ID] < order[res[y].User.ID]
		})
		for _, r := range res {
			if r.Votes == res[0].Votes {
				v.Awards[i].Winners = append(v.Awards[i].Winners, r.User)
			}
		}
	}
	return v, nil
}

// writeRetro answers with the retrospective as the current person sees it now.
func (a *App) writeRetro(w http.ResponseWriter, r *http.Request, status int, id string) {
	ctx := r.Context()
	me := currentUser(ctx)
	rr, err := a.loadRetro(ctx, a.db, id, me, false)
	if isNoRows(err) {
		writeError(w, 404, retroNotFound)
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	v, err := a.retroView(ctx, rr, me)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, status, v)
}

// retroPeople is everyone in a retrospective and everyone invited to it.
func retroPeople(ctx context.Context, q interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}, id string) ([]string, error) {
	rows, err := q.Query(ctx, `
		SELECT user_id::text FROM retro_members WHERE retro_id = $1
		UNION SELECT to_id::text FROM retro_invites WHERE retro_id = $1 AND status = 'pending'`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// retroChannel is the hub key of a retrospective's own socket: its open pages, members only.
func retroChannel(id string) string { return "retro:" + id }

// retroPoke tells an open page to refetch the retrospective.
var retroPoke = map[string]string{"type": "retro"}

// pokeRetro makes every open page of a retrospective refetch it.
func (a *App) pokeRetro(id string) { a.hub.Send(retroChannel(id), retroPoke) }

// handleRetroSocket keeps a member's page live: it refetches the retrospective on each poke,
// so the reveal moves on everyone's phone at once.
func (a *App) handleRetroSocket(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRetro(w, r)
	if !ok {
		return
	}
	key, me := retroChannel(rr.ID), currentUser(r.Context())
	// A page that (re)connects refetches, catching up on what it missed meanwhile.
	a.serveSocket(w, r, key, func() { a.hub.SendTo(key, me, retroPoke) })
}

// notifyRetro refreshes the retrospective's open pages, and the inbox and home of everyone in
// it and everyone invited to it.
func (a *App) notifyRetro(ctx context.Context, id string) {
	a.pokeRetro(id)
	people, err := retroPeople(ctx, a.db, id)
	if err != nil {
		a.log.Error("retro people", "err", err)
		return
	}
	for _, uid := range people {
		a.notifyUser(uid)
	}
}

// retroText cleans a name or an award's title (one line) and says what is wrong with it.
func retroText(s string, limit int, empty, long string) (string, string) {
	s = strings.Join(strings.Fields(s), " ")
	switch n := utf8.RuneCountInString(s); {
	case n == 0:
		return "", empty
	case n > limit:
		return "", long
	}
	return s, ""
}

func retroName(s string) (string, string) {
	return retroText(s, retroMaxName, "Dê um nome à retrospectiva.", "O nome pode ter até 60 letras.")
}

func retroTitle(s string) (string, string) {
	return retroText(s, retroMaxTitle, "Escreva o nome do prêmio.", "O prêmio pode ter até 60 letras.")
}

// handleListRetros lists mine: the ones still going first, newest first.
func (a *App) handleListRetros(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	me := currentUser(ctx)
	rows, err := a.db.Query(ctx, `
		SELECT r.id, r.name, r.status, r.stage_award_id IS NOT NULL, r.host_id = $1, h.id, h.name, h.handle, h.avatar_url,
			(SELECT count(*) FROM retro_members x WHERE x.retro_id = r.id),
			(SELECT count(*) FROM retro_awards w WHERE w.retro_id = r.id),
			(SELECT count(*) FROM retro_awards w WHERE w.retro_id = r.id AND w.revealed_at IS NOT NULL),
			(SELECT count(*) FROM retro_votes x WHERE x.retro_id = r.id AND x.voter_id = $1)
		FROM retros r
		JOIN retro_members m ON m.retro_id = r.id AND m.user_id = $1
		JOIN users h ON h.id = r.host_id
		ORDER BY r.created_at DESC, r.id`, me)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	defer rows.Close()
	out := []RetroSummary{}
	for rows.Next() {
		var s RetroSummary
		var staged bool
		var hid, hname string
		var handle, avatar *string
		if err := rows.Scan(&s.ID, &s.Name, &s.Status, &staged, &s.IsHost, &hid, &hname, &handle, &avatar, &s.Members, &s.Awards, &s.Revealed, &s.MyVotes); err != nil {
			a.serverError(w, r, err)
			return
		}
		s.Host = a.publicUser(ctx, hid, hname, handle, avatar)
		s.Status = retroStatus(s.Status, staged, s.Awards-s.Revealed)
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		a.serverError(w, r, err)
		return
	}
	sort.SliceStable(out, func(x, y int) bool { return out[x].Status != retroDone && out[y].Status == retroDone })
	writeJSON(w, 200, out)
}

func (a *App) handleCreateRetro(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	name, msg := retroName(in.Name)
	if msg != "" {
		writeError(w, 400, msg)
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	var id string
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `INSERT INTO retros (name, host_id) VALUES ($1, $2) RETURNING id`, name, me).Scan(&id); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO retro_members (retro_id, user_id) VALUES ($1, $2)`, id, me)
		return err
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.writeRetro(w, r, 201, id)
}

// handleGetRetro shows a retrospective to its members, and a preview to someone invited to it.
func (a *App) handleGetRetro(w http.ResponseWriter, r *http.Request) {
	id, ok := retroPathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	rr, err := a.loadRetro(ctx, a.db, id, me, false)
	if isNoRows(err) || (err == nil && !rr.Member && rr.InviteID == nil) {
		writeError(w, 404, retroNotFound)
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	v, err := a.retroView(ctx, rr, me)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	writeJSON(w, 200, v)
}

// handleUpdateRetro: the host renames it.
func (a *App) handleUpdateRetro(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.hostRetro(w, r)
	if !ok {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	name, msg := retroName(in.Name)
	if msg != "" {
		writeError(w, 400, msg)
		return
	}
	ctx := r.Context()
	if _, err := a.db.Exec(ctx, `UPDATE retros SET name = $2, updated_at = now() WHERE id = $1`, rr.ID, name); err != nil {
		a.serverError(w, r, err)
		return
	}
	a.notifyRetro(ctx, rr.ID)
	a.writeRetro(w, r, 200, rr.ID)
}

// handleDeleteRetro: the host deletes it, with its awards and votes, at any time.
func (a *App) handleDeleteRetro(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.hostRetro(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	var people []string
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		var err error
		if people, err = retroPeople(ctx, tx, rr.ID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `DELETE FROM retros WHERE id = $1`, rr.ID)
		return err
	})
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.pokeRetro(rr.ID)
	for _, uid := range people {
		a.notifyUser(uid)
	}
	w.WriteHeader(204)
}

// handleJoinRetro: someone invited joins, while it is open. Joining twice is fine.
func (a *App) handleJoinRetro(w http.ResponseWriter, r *http.Request) {
	id, ok := retroPathID(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	status, msg, err := a.joinRetro(ctx, id, currentUser(ctx), "")
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	if status != 0 {
		writeError(w, status, msg)
		return
	}
	a.writeRetro(w, r, 200, id)
}

// joinRetro adds me to the retrospective, answering the refusal (status and message) when it
// can't. Joining takes an invite, unless the person comes through a member's invite link:
// inviter is then that member, who must still be in it, and a link never brings back someone
// the host took out (a new invite does).
func (a *App) joinRetro(ctx context.Context, id, me, inviter string) (int, string, error) {
	joined := false
	status, msg := 0, ""
	err := pgx.BeginFunc(ctx, a.db, func(tx pgx.Tx) error {
		rr, err := a.loadRetro(ctx, tx, id, me, true)
		switch {
		case isNoRows(err) || (err == nil && !rr.Member && rr.InviteID == nil && inviter == ""):
			status, msg = 404, retroNotFound
			return nil
		case err != nil:
			return err
		case rr.Member:
			return nil
		case rr.Status != retroOpen:
			status, msg = 409, retroJoinClosedMsg
			return nil
		}
		if inviter != "" && rr.InviteID == nil {
			var still, removed bool
			if err := tx.QueryRow(ctx, `SELECT
					EXISTS (SELECT 1 FROM retro_members WHERE retro_id = $1 AND user_id = $2),
					EXISTS (SELECT 1 FROM retro_removals WHERE retro_id = $1 AND user_id = $3)`, id, inviter, me).Scan(&still, &removed); err != nil {
				return err
			}
			switch {
			case !still:
				status, msg = 410, retroLinkGoneMsg
				return nil
			case removed:
				status, msg = 403, retroRemovedMsg
				return nil
			}
		}
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM retro_members WHERE retro_id = $1`, id).Scan(&n); err != nil {
			return err
		}
		if n >= retroMaxMembers {
			status, msg = 409, retroFullMsg
			return nil
		}
		if _, err := tx.Exec(ctx, `INSERT INTO retro_members (retro_id, user_id) VALUES ($1, $2)`, id, me); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE retro_invites SET status = 'accepted' WHERE retro_id = $1 AND to_id = $2 AND status = 'pending'`, id, me); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM retro_removals WHERE retro_id = $1 AND user_id = $2`, id, me); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE retros SET updated_at = now() WHERE id = $1`, id); err != nil {
			return err
		}
		joined = true
		return nil
	})
	if err != nil {
		return 0, "", err
	}
	if joined {
		a.notifyRetro(ctx, id)
	}
	return status, msg, nil
}

func (a *App) handleDeclineRetroInvite(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r, "id")
	if !ok {
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	var retroID string
	err := a.db.QueryRow(ctx, `UPDATE retro_invites SET status = 'declined' WHERE id = $1 AND to_id = $2 AND status = 'pending' RETURNING retro_id::text`,
		id, me).Scan(&retroID)
	if err != nil && !isNoRows(err) {
		a.serverError(w, r, err)
		return
	}
	a.notifyUser(me)
	if retroID != "" {
		a.notifyRetro(ctx, retroID)
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// handleLeaveRetro: a member leaves while it is open; the awards they added stay. The host
// can't: they delete it.
func (a *App) handleLeaveRetro(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRetro(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	if rr.HostID == me {
		writeError(w, 403, "O host não pode sair. Apague a retrospectiva se ela não vai acontecer.")
		return
	}
	if !a.retroTx(w, r, rr.ID, func(tx pgx.Tx, locked retroRow) (int, string, error) {
		if locked.Status != retroOpen {
			return 409, "Depois que a sala fecha não dá para sair.", nil
		}
		_, err := tx.Exec(ctx, `DELETE FROM retro_members WHERE retro_id = $1 AND user_id = $2`, rr.ID, me)
		return 0, "", err
	}) {
		return
	}
	a.hub.Kick(retroChannel(rr.ID), me)
	a.notifyRetro(ctx, rr.ID)
	a.notifyUser(me)
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// handleRemoveRetroMember: the host takes someone out, while it is open.
func (a *App) handleRemoveRetroMember(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.hostRetro(w, r)
	if !ok {
		return
	}
	who, ok := pathID(w, r, "userId")
	if !ok {
		return
	}
	if who == rr.HostID {
		writeError(w, 400, "O host não pode sair. Apague a retrospectiva se ela não vai acontecer.")
		return
	}
	ctx := r.Context()
	if !a.retroTx(w, r, rr.ID, func(tx pgx.Tx, locked retroRow) (int, string, error) {
		if locked.Status != retroOpen {
			return 409, "Depois que a sala fecha não dá para tirar ninguém.", nil
		}
		tag, err := tx.Exec(ctx, `DELETE FROM retro_members WHERE retro_id = $1 AND user_id = $2`, rr.ID, who)
		if err != nil || tag.RowsAffected() == 0 {
			return 0, "", err // already gone (they left on their own meanwhile): nothing to remember
		}
		// Remembered so an invite link can't bring them back (joinRetro).
		_, err = tx.Exec(ctx, `INSERT INTO retro_removals (retro_id, user_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, rr.ID, who)
		return 0, "", err
	}) {
		return
	}
	a.hub.Kick(retroChannel(rr.ID), who)
	a.notifyRetro(ctx, rr.ID)
	a.notifyUser(who)
	w.WriteHeader(204)
}

// handleRetroFriends lists my friends with whether they are in the retrospective or invited to it.
func (a *App) handleRetroFriends(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRetro(w, r)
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
				WHEN EXISTS (SELECT 1 FROM retro_members m WHERE m.retro_id = $2 AND m.user_id = u.id) THEN 'member'
				WHEN EXISTS (SELECT 1 FROM retro_invites i WHERE i.retro_id = $2 AND i.to_id = u.id AND i.status = 'pending') THEN 'invited'
				ELSE 'none'
			END
		FROM users u
		WHERE u.id = ANY($1::uuid[]) AND NOT u.is_bot
		ORDER BY lower(u.name), u.handle`, friends, rr.ID)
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

// handleInviteToRetro: any member invites one of their friends, while it is open.
func (a *App) handleInviteToRetro(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRetro(w, r)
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
	if rr.Status != retroOpen {
		writeError(w, 409, retroClosedMsg)
		return
	}
	var member bool
	var n int
	if err := a.db.QueryRow(ctx, `SELECT COALESCE(bool_or(user_id = $2), false), count(*) FROM retro_members WHERE retro_id = $1`,
		rr.ID, in.UserID).Scan(&member, &n); err != nil {
		a.serverError(w, r, err)
		return
	}
	if member {
		writeJSON(w, 200, map[string]string{"state": "member"})
		return
	}
	if n >= retroMaxMembers {
		writeError(w, 409, retroFullMsg)
		return
	}
	tag, err := a.db.Exec(ctx, `INSERT INTO retro_invites (retro_id, from_id, to_id) VALUES ($1, $2, $3) ON CONFLICT DO NOTHING`,
		rr.ID, me, in.UserID)
	if err != nil {
		a.serverError(w, r, err)
		return
	}
	a.notifyUser(in.UserID)
	if tag.RowsAffected() > 0 { // a second tap on "convidar" doesn't push again
		a.pushRetroInvite(ctx, rr, me, in.UserID)
	}
	writeJSON(w, 200, map[string]string{"state": "invited"})
}

// retroInbox is my pending invites to retrospectives still open, newest first.
func (a *App) retroInbox(ctx context.Context, me string) ([]RetroInvite, error) {
	rows, err := a.db.Query(ctx, `
		SELECT i.id, r.id, r.name, i.created_at, u.id, u.name, u.handle, u.avatar_url,
			(SELECT count(*) FROM retro_members m WHERE m.retro_id = r.id)
		FROM retro_invites i
		JOIN retros r ON r.id = i.retro_id AND r.status = 'open'
		JOIN users u ON u.id = i.from_id
		WHERE i.to_id = $1 AND i.status = 'pending'
		  AND NOT EXISTS (SELECT 1 FROM retro_members m WHERE m.retro_id = r.id AND m.user_id = $1)
		ORDER BY i.created_at DESC LIMIT 10`, me)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RetroInvite{}
	for rows.Next() {
		var in RetroInvite
		var uid, name string
		var handle, avatar *string
		if err := rows.Scan(&in.ID, &in.RetroID, &in.Name, &in.CreatedAt, &uid, &name, &handle, &avatar, &in.Members); err != nil {
			return nil, err
		}
		in.From = a.publicUser(ctx, uid, name, handle, avatar)
		out = append(out, in)
	}
	return out, rows.Err()
}

// handleAddRetroAward: any member adds an award, while the retrospective is open.
func (a *App) handleAddRetroAward(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRetro(w, r)
	if !ok {
		return
	}
	var in struct {
		Title string `json:"title"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	title, msg := retroTitle(in.Title)
	if msg != "" {
		writeError(w, 400, msg)
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	if !a.retroTx(w, r, rr.ID, func(tx pgx.Tx, locked retroRow) (int, string, error) {
		if locked.Status != retroOpen {
			return 409, "A sala já fechou: não dá mais para criar prêmios.", nil
		}
		// The retrospective's row is locked, so no other award arrives between this and the insert.
		var n int
		var same bool
		if err := tx.QueryRow(ctx, `SELECT count(*), COALESCE(bool_or(lower(title) = lower($2)), false) FROM retro_awards WHERE retro_id = $1`,
			rr.ID, title).Scan(&n, &same); err != nil {
			return 0, "", err
		}
		switch {
		case same:
			return 409, "Esse prêmio já existe.", nil
		case n >= retroMaxAwards:
			return 409, "Essa retrospectiva já tem 40 prêmios.", nil
		}
		_, err := tx.Exec(ctx, `INSERT INTO retro_awards (retro_id, title, created_by) VALUES ($1, $2, $3)`, rr.ID, title, me)
		return 0, "", err
	}) {
		return
	}
	a.notifyRetro(ctx, rr.ID)
	a.writeRetro(w, r, 201, rr.ID)
}

// handleDeleteRetroAward: whoever added an award deletes it, and the host deletes any, while
// the retrospective is open.
func (a *App) handleDeleteRetroAward(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRetro(w, r)
	if !ok {
		return
	}
	awardID, ok := pathID(w, r, "awardId")
	if !ok {
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	if !a.retroTx(w, r, rr.ID, func(tx pgx.Tx, locked retroRow) (int, string, error) {
		var by *string
		err := tx.QueryRow(ctx, `SELECT created_by::text FROM retro_awards WHERE id = $1 AND retro_id = $2`, awardID, rr.ID).Scan(&by)
		switch {
		case isNoRows(err):
			return 0, "", nil // already deleted: the page just refreshes
		case err != nil:
			return 0, "", err
		case locked.HostID != me && (by == nil || *by != me):
			return 403, "Só quem criou o prêmio ou o host pode apagar.", nil
		case locked.Status != retroOpen:
			return 409, "A sala já fechou: não dá mais para apagar prêmios.", nil
		}
		_, err = tx.Exec(ctx, `DELETE FROM retro_awards WHERE id = $1`, awardID)
		return 0, "", err
	}) {
		return
	}
	a.notifyRetro(ctx, rr.ID)
	a.writeRetro(w, r, 200, rr.ID)
}

// handleCloseRetro: the host closes the retrospective and the voting starts. From then on
// nobody joins or leaves and the awards are settled.
func (a *App) handleCloseRetro(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.hostRetro(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	closed := false
	if !a.retroTx(w, r, rr.ID, func(tx pgx.Tx, locked retroRow) (int, string, error) {
		switch locked.Status {
		case retroVoting:
			return 0, "", nil // a second tap
		case retroReveal:
			return 409, retroRevealingMsg, nil
		}
		var members, awards int
		if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM retro_members WHERE retro_id = $1), (SELECT count(*) FROM retro_awards WHERE retro_id = $1)`,
			rr.ID).Scan(&members, &awards); err != nil {
			return 0, "", err
		}
		switch {
		case members < retroMinMembers:
			return 409, "Chame pelo menos mais uma pessoa antes de fechar.", nil
		case awards == 0:
			return 409, "Crie pelo menos um prêmio antes de fechar.", nil
		}
		closed = true
		_, err := tx.Exec(ctx, `UPDATE retros SET status = 'voting', updated_at = now() WHERE id = $1`, rr.ID)
		return 0, "", err
	}) {
		return
	}
	a.notifyRetro(ctx, rr.ID)
	if closed {
		a.pushRetroPhase(ctx, rr, retroVoting)
	}
	a.writeRetro(w, r, 200, rr.ID)
}

// handleReopenRetro: the host opens it again (someone was left out, an award is missing),
// until the reveal starts. The votes given so far stay.
func (a *App) handleReopenRetro(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.hostRetro(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	if !a.retroTx(w, r, rr.ID, func(tx pgx.Tx, locked retroRow) (int, string, error) {
		switch locked.Status {
		case retroOpen:
			return 0, "", nil
		case retroReveal:
			return 409, retroRevealingMsg, nil
		}
		_, err := tx.Exec(ctx, `UPDATE retros SET status = 'open', updated_at = now() WHERE id = $1`, rr.ID)
		return 0, "", err
	}) {
		return
	}
	a.notifyRetro(ctx, rr.ID)
	a.writeRetro(w, r, 200, rr.ID)
}

// handleRetroVote: a member votes in an award, for any member, while the voting is on. Voting
// again changes the vote; "user_id": null takes it back.
func (a *App) handleRetroVote(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.memberRetro(w, r)
	if !ok {
		return
	}
	awardID, ok := pathID(w, r, "awardId")
	if !ok {
		return
	}
	var in struct {
		UserID *string `json:"user_id"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	if in.UserID != nil && !uuidRe.MatchString(*in.UserID) {
		writeError(w, 400, "Escolha alguém da sala.")
		return
	}
	ctx := r.Context()
	me := currentUser(ctx)
	// Whether I had voted in every award, before and after: the others only learn that.
	var before, after bool
	if !a.retroTx(w, r, rr.ID, func(tx pgx.Tx, locked retroRow) (int, string, error) {
		if locked.Status != retroVoting {
			return 409, retroNotVotingMsg, nil
		}
		var exists, nominee bool
		var awards, mine int
		if err := tx.QueryRow(ctx, `SELECT
				EXISTS (SELECT 1 FROM retro_awards WHERE id = $2 AND retro_id = $1),
				EXISTS (SELECT 1 FROM retro_members WHERE retro_id = $1 AND user_id = $4::uuid),
				(SELECT count(*) FROM retro_awards WHERE retro_id = $1),
				(SELECT count(*) FROM retro_votes WHERE retro_id = $1 AND voter_id = $3)`,
			rr.ID, awardID, me, in.UserID).Scan(&exists, &nominee, &awards, &mine); err != nil {
			return 0, "", err
		}
		switch {
		case !exists:
			return 404, retroAwardGoneMsg, nil
		case in.UserID != nil && !nominee:
			return 400, "Escolha alguém da sala.", nil
		}
		before = mine >= awards
		if in.UserID == nil {
			tag, err := tx.Exec(ctx, `DELETE FROM retro_votes WHERE award_id = $1 AND voter_id = $2`, awardID, me)
			if err != nil {
				return 0, "", err
			}
			mine -= int(tag.RowsAffected())
		} else {
			// xmax is 0 on a row just inserted: a first vote in this award, not a change of mind.
			var fresh bool
			if err := tx.QueryRow(ctx, `
				INSERT INTO retro_votes (retro_id, award_id, voter_id, nominee_id) VALUES ($1, $2, $3, $4)
				ON CONFLICT (award_id, voter_id) DO UPDATE SET nominee_id = EXCLUDED.nominee_id, voted_at = now()
				RETURNING xmax = 0`, rr.ID, awardID, me, *in.UserID).Scan(&fresh); err != nil {
				return 0, "", err
			}
			if fresh {
				mine++
			}
		}
		after = mine >= awards
		return 0, "", nil
	}) {
		return
	}
	if before != after {
		// Only the open pages: who finished voting shows there, and nowhere else.
		a.pokeRetro(rr.ID)
	}
	a.writeRetro(w, r, 200, rr.ID)
}

// handleRetroReveal: the host runs the reveal. "start" ends the voting; then, one award at a
// time, "stage" puts an award on stage in suspense, "show" reveals its winner and "close"
// clears the stage (after a winner, or to pick another award instead). award_id names the
// award the host's page is acting on: anything that doesn't match where the reveal is means
// the page is behind (a double tap, another phone) and is refused, never revealing by mistake.
func (a *App) handleRetroReveal(w http.ResponseWriter, r *http.Request) {
	rr, ok := a.hostRetro(w, r)
	if !ok {
		return
	}
	var in struct {
		Action  string `json:"action"`
		AwardID string `json:"award_id"`
	}
	if !decodeJSON(w, r, &in) {
		return
	}
	switch in.Action {
	case "start":
	case "stage", "show":
		if !uuidRe.MatchString(in.AwardID) {
			writeError(w, 400, "Requisição inválida.")
			return
		}
	case "close":
		if in.AwardID != "" && !uuidRe.MatchString(in.AwardID) {
			writeError(w, 400, "Requisição inválida.")
			return
		}
	default:
		writeError(w, 400, "Requisição inválida.")
		return
	}
	ctx := r.Context()
	started := false
	if !a.retroTx(w, r, rr.ID, func(tx pgx.Tx, locked retroRow) (int, string, error) {
		staged := deref(locked.StageAwardID)
		if in.Action == "start" {
			switch locked.Status {
			case retroReveal:
				return 0, "", nil // a second tap
			case retroOpen:
				return 409, "Feche a sala e deixe a galera votar antes de revelar.", nil
			}
			started = true
			_, err := tx.Exec(ctx, `UPDATE retros SET status = 'reveal', stage_award_id = NULL, updated_at = now() WHERE id = $1`, rr.ID)
			return 0, "", err
		}
		if locked.Status != retroReveal {
			return 409, "A revelação ainda não começou.", nil
		}
		// revealed says whether an award of this retrospective was shown already.
		revealed := func(id string) (bool, bool, error) {
			var shown bool
			err := tx.QueryRow(ctx, `SELECT revealed_at IS NOT NULL FROM retro_awards WHERE id = $1 AND retro_id = $2`, id, rr.ID).Scan(&shown)
			if isNoRows(err) {
				return false, false, nil
			}
			return shown, err == nil, err
		}
		switch in.Action {
		case "stage":
			shown, exists, err := revealed(in.AwardID)
			switch {
			case err != nil:
				return 0, "", err
			case !exists:
				return 404, retroAwardGoneMsg, nil
			case staged == in.AwardID && !shown:
				return 0, "", nil // a second tap
			case shown:
				return 409, retroMovedMsg, nil
			}
			if staged != "" {
				// Another award is on stage: it leaves only once it was shown, or the host takes it off.
				if onStage, _, err := revealed(staged); err != nil {
					return 0, "", err
				} else if !onStage {
					return 409, retroMovedMsg, nil
				}
			}
			_, err = tx.Exec(ctx, `UPDATE retros SET stage_award_id = $2 WHERE id = $1`, rr.ID, in.AwardID)
			return 0, "", err
		case "show":
			if staged != in.AwardID {
				return 409, retroMovedMsg, nil
			}
			_, err := tx.Exec(ctx, `UPDATE retro_awards SET revealed_at = now() WHERE id = $1 AND revealed_at IS NULL`, in.AwardID)
			return 0, "", err
		default: // close
			if in.AwardID != "" && staged != in.AwardID {
				return 409, retroMovedMsg, nil
			}
			_, err := tx.Exec(ctx, `UPDATE retros SET stage_award_id = NULL, updated_at = now() WHERE id = $1`, rr.ID)
			return 0, "", err
		}
	}) {
		return
	}
	if in.Action == "start" || in.Action == "close" {
		// The home and the list say where it stands (revealing, over).
		a.notifyRetro(ctx, rr.ID)
	} else {
		a.pokeRetro(rr.ID)
	}
	if started {
		a.pushRetroPhase(ctx, rr, retroReveal)
	}
	a.writeRetro(w, r, 200, rr.ID)
}
