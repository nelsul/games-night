package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

// The Cotinha tab. Cotinha (cotinha.nelsul.com, github.com/nelsul/cotinha) splits bills
// between friends and shares Games Night's login, so the hub asks Cotinha's own API as the
// person making the request, with their account session as the cookie Cotinha reads, and keeps
// only what the tab shows: the totals, payments waiting for the person's OK, the people with
// open money and the open cotinhas. Everything else happens in Cotinha itself.
//
// The session is the person's login everywhere on nelsul.com: it is never logged, stored or
// sent anywhere but to Cotinha.

const (
	cotinhaTimeout   = 5 * time.Second
	maxCotinhaAnswer = 1 << 20
	// How much of each list the tab shows; the full Cotinha has the rest.
	showPeople    = 6
	showOpen      = 4
	showToConfirm = 3
)

var errCotinhaDown = errors.New("cotinha unavailable")

// Cotinha is what the hub asks Cotinha. Tests use a fake.
type Cotinha interface {
	Summary(ctx context.Context, token string) (cotinhaSummary, error)
}

// cotinhaSummary is Cotinha's own answers, with only the fields the tab uses.
type cotinhaSummary struct {
	Balances struct {
		ToReceive int64            `json:"to_receive_cents"`
		ToPay     int64            `json:"to_pay_cents"`
		People    []cotinhaBalance `json:"people"`
	}
	ToConfirm []cotinhaPayment
	Open      []cotinhaOpen
}

type cotinhaUser struct {
	ID        string `json:"id"` // Cotinha's user id, for its own links (/pagar/<id>)
	Name      string `json:"name"`
	Handle    string `json:"handle"`
	AvatarURL string `json:"avatar_url"`
}

type cotinhaBalance struct {
	User       cotinhaUser `json:"user"`
	TheyOwe    int64       `json:"they_owe_cents"`
	IOwe       int64       `json:"i_owe_cents"`
	PendingIn  int64       `json:"pending_in_cents"`
	PendingOut int64       `json:"pending_out_cents"`
}

type cotinhaPayment struct {
	ID     string      `json:"id"`
	Payer  cotinhaUser `json:"payer"`
	Amount int64       `json:"amount_cents"`
}

type cotinhaOpen struct {
	ID          string      `json:"id"`
	Title       string      `json:"title"`
	Total       int64       `json:"total_cents"`
	Creditor    cotinhaUser `json:"creditor"`
	Role        string      `json:"role"` // creditor or debtor
	Outstanding int64       `json:"outstanding_cents"`
	People      int         `json:"people"`
	PhotoURL    string      `json:"photo_url"`
}

type cotinhaClient struct {
	base string
	http *http.Client
}

func newCotinhaClient(base string) *cotinhaClient {
	return &cotinhaClient{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: cotinhaTimeout}}
}

// Summary asks Cotinha's home screen questions at once.
func (c *cotinhaClient) Summary(ctx context.Context, token string) (cotinhaSummary, error) {
	var s cotinhaSummary
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i, q := range []struct {
		path string
		out  any
	}{{"/api/balances", &s.Balances}, {"/api/payments/to-confirm", &s.ToConfirm}, {"/api/cotinhas?status=open", &s.Open}} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = c.get(ctx, q.path, token, q.out)
		}()
	}
	wg.Wait()
	return s, errors.Join(errs...)
}

func (c *cotinhaClient) get(ctx context.Context, path, token string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.base+path, nil)
	if err != nil {
		return err
	}
	req.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
	req.Header.Set("Accept", "application/json")
	res, err := c.http.Do(req)
	if err != nil {
		// The error names the path, never the cookie.
		return fmt.Errorf("%w: %s: %v", errCotinhaDown, path, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
		return fmt.Errorf("%w: %s: status %d", errCotinhaDown, path, res.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxCotinhaAnswer)).Decode(out); err != nil {
		return fmt.Errorf("%w: %s: bad answer: %v", errCotinhaDown, path, err)
	}
	return nil
}

// CotinhaView is GET /api/cotinha: the tab, in the site's camelCase. Amounts are in cents.
type CotinhaView struct {
	URL       string             `json:"url"` // the full Cotinha, for its links
	ToReceive int64              `json:"toReceiveCents"`
	ToPay     int64              `json:"toPayCents"`
	ToConfirm []CotinhaToConfirm `json:"toConfirm"`
	// More waiting beyond the ones listed.
	MoreToConfirm int                `json:"moreToConfirm"`
	People        []CotinhaPerson    `json:"people"`
	MorePeople    int                `json:"morePeople"`
	Open          []CotinhaOpenEntry `json:"open"`
	MoreOpen      int                `json:"moreOpen"`
}

type CotinhaPerson struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Handle    string `json:"handle"`
	AvatarURL string `json:"avatarUrl"`
	Net       int64  `json:"netCents"` // > 0 they owe me, < 0 I owe them
	// "Pagou R$ 10,00, falta confirmar", "Você pagou R$ 10,00, aguardando", "Dá pra compensar" or "".
	Note string `json:"note"`
}

type CotinhaToConfirm struct {
	ID     string `json:"id"`
	Payer  string `json:"payer"`
	Amount int64  `json:"amountCents"`
}

type CotinhaOpenEntry struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Mine        bool   `json:"mine"` // I paid it and others owe me
	Creditor    string `json:"creditor"`
	Total       int64  `json:"totalCents"`
	Outstanding int64  `json:"outstandingCents"`
	People      int    `json:"people"`
	PhotoURL    string `json:"photoUrl"`
}

// cotinhaView keeps what the tab shows of Cotinha's answers, in its order: payments to confirm
// first, people by how much is open (Cotinha's order), the newest open cotinhas.
func cotinhaView(s cotinhaSummary, url string) CotinhaView {
	v := CotinhaView{URL: url, ToReceive: s.Balances.ToReceive, ToPay: s.Balances.ToPay,
		ToConfirm: []CotinhaToConfirm{}, People: []CotinhaPerson{}, Open: []CotinhaOpenEntry{}}
	for i, p := range s.ToConfirm {
		if i == showToConfirm {
			v.MoreToConfirm = len(s.ToConfirm) - i
			break
		}
		v.ToConfirm = append(v.ToConfirm, CotinhaToConfirm{ID: p.ID, Payer: firstName(p.Payer.Name), Amount: p.Amount})
	}
	for i, b := range s.Balances.People {
		if i == showPeople {
			v.MorePeople = len(s.Balances.People) - i
			break
		}
		note := ""
		switch {
		case b.PendingIn > 0:
			note = "Pagou " + brl(b.PendingIn) + ", falta confirmar"
		case b.PendingOut > 0:
			note = "Você pagou " + brl(b.PendingOut) + ", aguardando"
		case b.TheyOwe > 0 && b.IOwe > 0:
			note = "Dá pra compensar"
		}
		v.People = append(v.People, CotinhaPerson{ID: b.User.ID, Name: b.User.Name, Handle: b.User.Handle,
			AvatarURL: b.User.AvatarURL, Net: b.TheyOwe - b.IOwe, Note: note})
	}
	for i, c := range s.Open {
		if i == showOpen {
			v.MoreOpen = len(s.Open) - i
			break
		}
		v.Open = append(v.Open, CotinhaOpenEntry{ID: c.ID, Title: c.Title, Mine: c.Role == "creditor",
			Creditor: firstName(c.Creditor.Name), Total: c.Total, Outstanding: c.Outstanding, People: c.People, PhotoURL: c.PhotoURL})
	}
	return v
}

func firstName(name string) string {
	if f := strings.Fields(name); len(f) > 0 {
		return f[0]
	}
	return name
}

// brl writes cents as Cotinha does: "R$ 1.234,56".
func brl(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	whole := fmt.Sprint(cents / 100)
	for i := len(whole) - 3; i > 0; i -= 3 {
		whole = whole[:i] + "." + whole[i:]
	}
	return fmt.Sprintf("%sR$ %s,%02d", sign, whole, cents%100)
}

// Cotinha's pushes. Cotinha keeps its own notifications (a cotinha with you, a payment to
// confirm, yours confirmed or refused, a debt offset) and sends each to the hub, which pushes it
// to the person's phones like its own; a tap opens the Cotinha tab, which opens that page of
// the full Cotinha. Cotinha writes the text (pt-BR); friend requests are left out, since the
// account service already tells the hub about those.

// cotinhaOpenRe is a page of the full Cotinha a push may open: a path, no host or scheme.
var cotinhaOpenRe = regexp.MustCompile(`^/(?:[A-Za-z0-9_-][A-Za-z0-9/_-]{0,119})?$`)

// handleCotinhaPush is POST /internal/cotinha/push {to, title, body, open, collapse}: push a
// Cotinha notification to the account to (an account id), if it uses Games Night.
func (a *App) handleCotinhaPush(w http.ResponseWriter, r *http.Request) {
	var in struct {
		To       string `json:"to"`
		Title    string `json:"title"`
		Body     string `json:"body"`
		Open     string `json:"open"`     // the full Cotinha's page, like /pagamento/<id>; "" for its start page
		Collapse string `json:"collapse"` // a later push with the same one replaces this one
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<16)).Decode(&in); err != nil {
		writeError(w, 400, "bad push")
		return
	}
	in.Title, in.Body = strings.TrimSpace(in.Title), strings.TrimSpace(in.Body)
	if !uuidRe.MatchString(in.To) || in.Body == "" || (in.Open != "" && !cotinhaOpenRe.MatchString(in.Open)) || len(in.Collapse) > 64 {
		writeError(w, 400, "bad push")
		return
	}
	if in.Title == "" {
		in.Title = "Cotinha"
	}
	var user string
	err := a.db.QueryRow(r.Context(), `SELECT id::text FROM users WHERE account_id::text = $1`, in.To).Scan(&user)
	if isNoRows(err) {
		writeJSON(w, 200, map[string]bool{"ok": true}) // never opened Games Night: no phone here
		return
	} else if err != nil {
		a.serverError(w, r, err)
		return
	}
	path := "/cotinha"
	if in.Open != "" {
		path += "?abrir=" + url.QueryEscape(in.Open)
	}
	collapse := ""
	if in.Collapse != "" {
		collapse = "cotinha-" + in.Collapse
	}
	a.queuePush(r.Context(), []string{user}, queuedPush{Title: in.Title, Body: in.Body, Path: path,
		Thread: "cotinha", Collapse: collapse, Channel: channelCotinha, TTL: ttlInvite})
	writeJSON(w, 200, map[string]bool{"ok": true})
}

// handleCotinha is GET /api/cotinha: the Cotinha tab. 404 when the hub isn't set up to
// reach Cotinha; 502 when Cotinha doesn't answer.
func (a *App) handleCotinha(w http.ResponseWriter, r *http.Request) {
	if a.cotinha == nil {
		writeError(w, 404, "O Cotinha não está disponível aqui.")
		return
	}
	s, err := a.cotinha.Summary(r.Context(), sessionToken(r.Context()))
	if err != nil {
		a.log.Warn("cotinha", "err", err)
		writeError(w, 502, "O Cotinha não respondeu. Tente de novo daqui a pouco.")
		return
	}
	writeJSON(w, 200, cotinhaView(s, a.cfg.CotinhaPublicURL))
}
