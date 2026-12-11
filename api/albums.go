package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// The photos and videos of a Secret Santa exchange live in an album of the Albums app
// (albums.nelsul.com, github.com/nelsul/albums). Games Night calls Albums' public API as the
// person making the request, with their own account session as a bearer token, exactly like
// the Albums phone apps do: no secret is shared between the two. The requests carry no
// Origin header, so Albums' origin check lets them through.
//
// The token is the person's login everywhere on nelsul.com: it is never logged, stored or
// sent anywhere but to Albums.

// Albums is what Games Night asks the Albums app. Tests use a fake.
type Albums interface {
	// CreateAlbum makes a Christmas album (kind christmas) of one day; the person behind
	// token owns it.
	CreateAlbum(ctx context.Context, token, title, day string) (albumID string, err error)
	// UpdateAlbum gives the album a new title and day (the owner only).
	UpdateAlbum(ctx context.Context, token, albumID, title, day string) error
	// People is everyone in the album, the owner included, and everyone invited to it (the
	// owner only).
	People(ctx context.Context, token, albumID string) ([]albumsPerson, error)
	// Remove takes someone out of the album, or takes their invite back (the owner only).
	// Someone who isn't there any more is fine.
	Remove(ctx context.Context, token, albumID string, p albumsPerson) error
	// Invite asks an account into the album (the owner only). Someone already in is fine:
	// in says so.
	Invite(ctx context.Context, token, albumID, accountID string) (in bool, err error)
	// Leave declines the person's invite to the album, or takes them out of it (albumsUserID
	// is their own id at Albums). Someone neither in nor invited is fine.
	Leave(ctx context.Context, token, albumID, albumsUserID string) error
	// Join accepts the person's invite. Someone already in is fine; someone neither in nor
	// invited gets errNotInAlbum.
	Join(ctx context.Context, token, albumID string) error
	// Me is the person's id at Albums (media uploaders are named by it).
	Me(ctx context.Context, token string) (albumsUserID string, err error)
	ListMedia(ctx context.Context, token, albumID, before string, limit int) (albumsPage, error)
	StartUpload(ctx context.Context, token, albumID, filename, contentType string, size int64) (albumsUpload, error)
	PartURLs(ctx context.Context, token, mediaID string, parts []int) ([]albumsPart, error)
	Preview(ctx context.Context, token, mediaID, contentType string, body []byte) error
	Complete(ctx context.Context, token, mediaID string, etags []string) (albumsMedia, error)
	DeleteMedia(ctx context.Context, token, mediaID string) error
}

// albumsPerson is someone in an album, or invited to it, as its owner sees them.
type albumsPerson struct {
	ID      string `json:"id"` // the Albums user id: never sent to the browser
	Handle  string `json:"handle"`
	Role    string `json:"role"` // owner or member; "" for someone invited
	Invited bool   `json:"-"`
}

// albumsMedia is a photo or video as Albums sends it, with only the fields the hub uses.
type albumsMedia struct {
	ID          string   `json:"id"`
	AlbumID     string   `json:"album_id"`
	Kind        string   `json:"kind"`
	Status      string   `json:"status"`
	Processing  string   `json:"processing"`
	CreatedAt   string   `json:"created_at"`
	Width       *int     `json:"width"`
	Height      *int     `json:"height"`
	DurationS   *float64 `json:"duration_s"`
	Placeholder string   `json:"placeholder"`
	ThumbURL    string   `json:"thumb_url"`
	PreviewURL  string   `json:"preview_url"`
	DisplayURL  string   `json:"display_url"`
	PosterURL   string   `json:"poster_url"`
	VideoURL    string   `json:"video_url"`
	URL         string   `json:"url"`
	Uploader    struct {
		ID        string `json:"id"` // the Albums user id: never sent to the browser
		Name      string `json:"name"`
		Handle    string `json:"handle"`
		AvatarURL string `json:"avatar_url"`
	} `json:"uploader"`
}

// albumsPage is a page of an album's feed. Next goes in "before" for the next page.
type albumsPage struct {
	Items []albumsMedia `json:"items"`
	Next  *string       `json:"next"`
}

// albumsUpload is an upload just started: the parts go straight to the bucket.
type albumsUpload struct {
	Media     albumsMedia `json:"media"`
	PartSize  int64       `json:"part_size"`
	PartCount int         `json:"part_count"`
}

// albumsPart is where one part of an upload goes (a signed URL, valid for an hour).
type albumsPart struct {
	Number int    `json:"number"`
	URL    string `json:"url"`
}

// albumsError is Albums refusing a request (a 4xx). Its message is in Portuguese, ready to
// show, so handlers pass it on with the same status.
type albumsError struct {
	Status  int
	Message string
}

func (e *albumsError) Error() string { return fmt.Sprintf("albums: %d %s", e.Status, e.Message) }

var (
	// errAlbumsDown is Albums not answering: network errors, timeouts, 5xx.
	errAlbumsDown = errors.New("albums unavailable")
	// errNotInAlbum: the person is neither in the album nor invited to it.
	errNotInAlbum = errors.New("not in the album")
)

const (
	albumsTimeout = 20 * time.Second
	// maxAlbumsAnswer caps what is read from Albums (a feed page of 60 items is ~100 KB).
	maxAlbumsAnswer = 8 << 20
)

// albumsClient calls the public API of Albums.
type albumsClient struct {
	base string
	http *http.Client
}

func newAlbumsClient(base string) *albumsClient {
	return &albumsClient{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: albumsTimeout}}
}

// do sends a request as the person behind token. A JSON body is encoded from in, unless
// raw is set (then contentType says what it is). out may be nil.
func (c *albumsClient) do(ctx context.Context, method, path, token string, in any, raw []byte, contentType string, out any) error {
	var body io.Reader
	switch {
	case raw != nil:
		body = bytes.NewReader(raw)
	case in != nil:
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body, contentType = bytes.NewReader(b), "application/json"
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	res, err := c.http.Do(req)
	if err != nil {
		// The error names the URL, never the header with the token.
		return fmt.Errorf("%w: %s %s: %v", errAlbumsDown, method, path, err)
	}
	defer res.Body.Close()
	switch s := res.StatusCode; {
	case s >= 200 && s < 300:
		if out == nil {
			_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<16))
			return nil
		}
		if err := json.NewDecoder(io.LimitReader(res.Body, maxAlbumsAnswer)).Decode(out); err != nil {
			return fmt.Errorf("%w: %s %s: bad answer: %v", errAlbumsDown, method, path, err)
		}
		return nil
	case s >= 400 && s < 500 && s != http.StatusUnauthorized:
		// 401 would mean Albums doesn't trust a session the account service just vouched
		// for: that's Albums failing, not the person needing to log in again.
		var e struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(io.LimitReader(res.Body, 1<<16)).Decode(&e)
		if e.Error == "" {
			e.Error = "O Albums não aceitou o pedido."
		}
		return &albumsError{Status: s, Message: e.Error}
	default:
		return fmt.Errorf("%w: %s %s: status %d", errAlbumsDown, method, path, s)
	}
}

func albumStatus(err error) int {
	var ae *albumsError
	if errors.As(err, &ae) {
		return ae.Status
	}
	return 0
}

// albumMissing is Albums answering 404 for an album: it doesn't exist, or the person isn't in
// it. For its owner, who can't leave, that means it was deleted.
func albumMissing(err error) bool { return albumStatus(err) == http.StatusNotFound }

// albumsKind is the kind of album the exchange gets at Albums: a Christmas one, with its own look.
const albumsKind = "christmas"

func (c *albumsClient) CreateAlbum(ctx context.Context, token, title, day string) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	in := map[string]any{"kind": albumsKind, "title": title, "starts_on": day, "ends_on": day}
	if err := c.do(ctx, http.MethodPost, "/api/albums", token, in, nil, "", &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("%w: POST /api/albums: no id", errAlbumsDown)
	}
	return out.ID, nil
}

func (c *albumsClient) UpdateAlbum(ctx context.Context, token, albumID, title, day string) error {
	in := map[string]any{"title": title, "starts_on": day, "ends_on": day}
	return c.do(ctx, http.MethodPatch, "/api/albums/"+url.PathEscape(albumID), token, in, nil, "", nil)
}

func (c *albumsClient) People(ctx context.Context, token, albumID string) ([]albumsPerson, error) {
	path := "/api/albums/" + url.PathEscape(albumID)
	var members []albumsPerson
	if err := c.do(ctx, http.MethodGet, path+"/members", token, nil, nil, "", &members); err != nil {
		return nil, err
	}
	var waiting struct {
		Invited []albumsPerson `json:"invited"`
	}
	if err := c.do(ctx, http.MethodGet, path+"/invites", token, nil, nil, "", &waiting); err != nil {
		return nil, err
	}
	for _, p := range waiting.Invited {
		p.Role, p.Invited = "", true
		members = append(members, p)
	}
	return members, nil
}

func (c *albumsClient) Remove(ctx context.Context, token, albumID string, p albumsPerson) error {
	what := "/members/"
	if p.Invited {
		what = "/invites/"
	}
	err := c.do(ctx, http.MethodDelete, "/api/albums/"+url.PathEscape(albumID)+what+url.PathEscape(p.ID), token, nil, nil, "", nil)
	if albumMissing(err) {
		return nil // not there any more
	}
	return err
}

func (c *albumsClient) Invite(ctx context.Context, token, albumID, accountID string) (bool, error) {
	err := c.do(ctx, http.MethodPost, "/api/albums/"+url.PathEscape(albumID)+"/invites", token, map[string]string{"account_id": accountID}, nil, "", nil)
	if albumStatus(err) == http.StatusConflict {
		return true, nil // already in the album
	}
	return false, err
}

func (c *albumsClient) Leave(ctx context.Context, token, albumID, albumsUserID string) error {
	path := "/api/albums/" + url.PathEscape(albumID)
	// Invited and in the album never go together at Albums.
	err := c.do(ctx, http.MethodPost, path+"/invite/decline", token, nil, nil, "", nil)
	if !albumMissing(err) {
		return err
	}
	err = c.do(ctx, http.MethodDelete, path+"/members/"+url.PathEscape(albumsUserID), token, nil, nil, "", nil)
	if albumMissing(err) {
		return nil // neither in nor invited
	}
	return err
}

func (c *albumsClient) Join(ctx context.Context, token, albumID string) error {
	path := "/api/albums/" + url.PathEscape(albumID)
	err := c.do(ctx, http.MethodPost, path+"/invite/accept", token, nil, nil, "", nil)
	if albumStatus(err) != http.StatusNotFound {
		return err
	}
	// No invite: maybe already in (accepted in the Albums app, or the owner).
	err = c.do(ctx, http.MethodGet, path, token, nil, nil, "", nil)
	if albumStatus(err) == http.StatusNotFound {
		return errNotInAlbum
	}
	return err
}

func (c *albumsClient) Me(ctx context.Context, token string) (string, error) {
	var out struct {
		ID string `json:"id"`
	}
	if err := c.do(ctx, http.MethodGet, "/api/me", token, nil, nil, "", &out); err != nil {
		return "", err
	}
	if out.ID == "" {
		return "", fmt.Errorf("%w: GET /api/me: no id", errAlbumsDown)
	}
	return out.ID, nil
}

func (c *albumsClient) ListMedia(ctx context.Context, token, albumID, before string, limit int) (albumsPage, error) {
	q := url.Values{"limit": {strconv.Itoa(limit)}}
	if before != "" {
		q.Set("before", before)
	}
	var out albumsPage
	err := c.do(ctx, http.MethodGet, "/api/albums/"+url.PathEscape(albumID)+"/media?"+q.Encode(), token, nil, nil, "", &out)
	if out.Items == nil {
		out.Items = []albumsMedia{}
	}
	return out, err
}

func (c *albumsClient) StartUpload(ctx context.Context, token, albumID, filename, contentType string, size int64) (albumsUpload, error) {
	var out albumsUpload
	in := map[string]any{"filename": filename, "content_type": contentType, "size": size}
	err := c.do(ctx, http.MethodPost, "/api/albums/"+url.PathEscape(albumID)+"/media", token, in, nil, "", &out)
	return out, err
}

func (c *albumsClient) PartURLs(ctx context.Context, token, mediaID string, parts []int) ([]albumsPart, error) {
	var out struct {
		Parts []albumsPart `json:"parts"`
	}
	err := c.do(ctx, http.MethodPost, "/api/media/"+url.PathEscape(mediaID)+"/parts", token, map[string][]int{"parts": parts}, nil, "", &out)
	if out.Parts == nil {
		out.Parts = []albumsPart{}
	}
	return out.Parts, err
}

func (c *albumsClient) Preview(ctx context.Context, token, mediaID, contentType string, body []byte) error {
	if body == nil {
		body = []byte{}
	}
	return c.do(ctx, http.MethodPut, "/api/media/"+url.PathEscape(mediaID)+"/preview", token, nil, body, contentType, nil)
}

func (c *albumsClient) Complete(ctx context.Context, token, mediaID string, etags []string) (albumsMedia, error) {
	var out albumsMedia
	err := c.do(ctx, http.MethodPost, "/api/media/"+url.PathEscape(mediaID)+"/complete", token, map[string][]string{"etags": etags}, nil, "", &out)
	return out, err
}

func (c *albumsClient) DeleteMedia(ctx context.Context, token, mediaID string) error {
	return c.do(ctx, http.MethodDelete, "/api/media/"+url.PathEscape(mediaID), token, nil, nil, "", nil)
}

// albumsUsers remembers each account's id at Albums, which never changes.
type albumsUsers struct {
	mu  sync.Mutex
	ids map[string]string // account id → Albums user id
}

// albumsMe is the current person's id at Albums, asked once per account.
func (a *App) albumsMe(ctx context.Context) (string, error) {
	acc := currentAccount(ctx)
	a.albumsIDs.mu.Lock()
	id, ok := a.albumsIDs.ids[acc]
	a.albumsIDs.mu.Unlock()
	if ok {
		return id, nil
	}
	id, err := a.albums.Me(ctx, sessionToken(ctx))
	if err != nil {
		return "", err
	}
	a.albumsIDs.mu.Lock()
	if a.albumsIDs.ids == nil || len(a.albumsIDs.ids) > 10000 {
		a.albumsIDs.ids = map[string]string{}
	}
	a.albumsIDs.ids[acc] = id
	a.albumsIDs.mu.Unlock()
	return id, nil
}

// albumsFailed answers a failed call to Albums: its own refusals (4xx) go on as they are,
// Albums not answering is a 503, and anything else (the database) a server error.
func (a *App) albumsFailed(w http.ResponseWriter, r *http.Request, err error) {
	var ae *albumsError
	switch {
	case errors.Is(err, errNotInAlbum):
		writeError(w, 409, "Você ainda não está no álbum. Peça para quem organizou abrir esta página.")
	case errors.As(err, &ae):
		writeError(w, ae.Status, ae.Message)
	case errors.Is(err, errAlbumsDown):
		a.log.Error("albums", "path", r.URL.Path, "err", err)
		writeError(w, 503, "O Albums não respondeu agora. Tente de novo em instantes.")
	default:
		a.serverError(w, r, err)
	}
}
