package main

import (
	"bytes"
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Push senders for the phone apps: APNs for iOS (alerts and Live Activity updates) and FCM
// HTTP v1 for Android. Each is off without its settings (secrets, never in the repo):
//
//	APNS_KEY (the team's .p8 key, PEM text), APNS_KEY_ID, APNS_TEAM_ID
//	FCM_SERVICE_ACCOUNT (the Firebase service account JSON, as is or base64)
//
// What to push and when lives in notify.go.

// appID is the apps' bundle id (iOS) and package name (Android).
const appID = "com.nelsul.gamesnight"

// Pusher sends to one phone.
type Pusher interface {
	// Push shows a notification on a phone (iOS or Android).
	Push(ctx context.Context, d Device, m PushMessage) error
	// PushActivity updates or ends a Live Activity (iOS) through its own push token.
	PushActivity(ctx context.Context, token string, sandbox bool, p ActivityPush) error
	// StartActivity starts a match's Live Activity on an iPhone through the phone's start
	// token (ActivityKit's push-to-start); its alert is the notification.
	StartActivity(ctx context.Context, token string, sandbox bool, s ActivityStart) error
}

// Device is a phone that gets someone's pushes (the devices table).
type Device struct {
	Token, Platform, App string
	Sandbox              bool
	LiveStart            string // iOS: the token that starts a Live Activity by push, or ""
}

// PushMessage is one notification, in pt-BR.
type PushMessage struct {
	Title, Body string
	Path        string    // the page a tap opens, like /sala/WJT2
	Thread      string    // groups a room's or a group's notifications
	Collapse    string    // a later push with the same one replaces this one
	Channel     string    // the Android notification channel
	Expires     time.Time // zero: the push service's default
}

// ActivityPush is one Live Activity update, or its end.
type ActivityPush struct {
	Event   string // "update" or "end"
	State   MatchState
	At      time.Time // ActivityKit drops updates older than the one it shows
	Dismiss time.Time // end only: when the lock screen lets the final state go
	Urgent  bool      // priority 10 (your turn, the end); 5 otherwise, which Apple doesn't budget
}

// ActivityStart starts a match's Live Activity on a phone.
type ActivityStart struct {
	Attributes  ActivityAttributes
	State       MatchState
	At          time.Time
	Title, Body string    // the notification that comes with it
	Expires     time.Time // dropped by APNs after this, like the notification it replaces; zero: APNs's default
}

// ActivityAttributes is a Live Activity's fixed part, key for key the app's MatchAttributes
// (iOS decodes "attributes" into it).
type ActivityAttributes struct {
	Room   string `json:"room"`
	GameID string `json:"gameId"`
	// Key lets an activity the server started report its push token (POST
	// /api/live-activities): iOS may wake the app for that in the background, with no session.
	Key string `json:"key"`
}

// activityStale is when a Live Activity showing s turns stale if no news comes: an hour on,
// or the timer's end if that's later (as the app has it, MatchAttributes.swift). A backstop for
// an end that never arrives: the activity then stops claiming "SUA VEZ".
func activityStale(s MatchState, now time.Time) time.Time {
	stale := now.Add(time.Hour)
	if s.EndsAt != nil && time.Unix(*s.EndsAt, 0).After(stale) {
		stale = time.Unix(*s.EndsAt, 0)
	}
	return stale
}

// Android notification channels, created by the app (CONTRACT.md).
const (
	channelMatch   = "jogo"
	channelInvites = "convites"
	channelCotinha = "cotinha"
)

// errGoneDevice: the phone no longer takes pushes for this token (app removed, token
// changed, Live Activity over), or never did (not a real token, or another app's). The
// token is deleted.
var errGoneDevice = errors.New("device gone")

// pushRouter sends each phone through its platform's service; a nil one is off.
type pushRouter struct {
	apns *apnsSender
	fcm  *fcmSender
}

func (p pushRouter) Push(ctx context.Context, d Device, m PushMessage) error {
	switch {
	case d.Platform == "ios" && p.apns != nil:
		return p.apns.Push(ctx, d, m)
	case d.Platform == "android" && p.fcm != nil:
		return p.fcm.Push(ctx, d, m)
	}
	return nil
}

func (p pushRouter) PushActivity(ctx context.Context, token string, sandbox bool, a ActivityPush) error {
	if p.apns == nil {
		return nil
	}
	return p.apns.PushActivity(ctx, token, sandbox, a)
}

func (p pushRouter) StartActivity(ctx context.Context, token string, sandbox bool, s ActivityStart) error {
	if p.apns == nil {
		return nil
	}
	return p.apns.StartActivity(ctx, token, sandbox, s)
}

// ── APNs ──

type apnsSender struct {
	key           *ecdsa.PrivateKey
	keyID, teamID string
	host, sandbox string // https://api.push.apple.com and its development twin; tests point them elsewhere
	http          *http.Client

	mu        sync.Mutex
	jwt       string
	jwtMadeAt time.Time
}

// newAPNs reads the APNs settings: nil when any is missing (iOS pushes off). The key's line
// breaks may come as "\n" (a .env file has one line per setting).
func newAPNs(keyPEM, keyID, teamID string) (*apnsSender, error) {
	if keyPEM == "" || keyID == "" || teamID == "" {
		return nil, nil
	}
	block, _ := pem.Decode([]byte(strings.ReplaceAll(keyPEM, `\n`, "\n")))
	if block == nil {
		return nil, errors.New("APNS_KEY isn't a PEM key")
	}
	k, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, fmt.Errorf("APNS_KEY: %w", err)
	}
	ec, ok := k.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("APNS_KEY isn't an EC key")
	}
	return &apnsSender{key: ec, keyID: keyID, teamID: teamID,
		host: "https://api.push.apple.com", sandbox: "https://api.sandbox.push.apple.com",
		http: &http.Client{Timeout: 10 * time.Second}}, nil
}

// token is the provider JWT, kept for 50 minutes: Apple wants a new one at most every 20
// minutes and at least every hour.
func (p *apnsSender) token() (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.jwt != "" && time.Since(p.jwtMadeAt) < 50*time.Minute {
		return p.jwt, nil
	}
	head, _ := json.Marshal(map[string]string{"alg": "ES256", "kid": p.keyID})
	claims, _ := json.Marshal(map[string]any{"iss": p.teamID, "iat": time.Now().Unix()})
	enc := base64.RawURLEncoding
	signing := enc.EncodeToString(head) + "." + enc.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signing))
	r, s, err := ecdsa.Sign(rand.Reader, p.key, sum[:])
	if err != nil {
		return "", err
	}
	sig := append(pad32(r), pad32(s)...)
	p.jwt, p.jwtMadeAt = signing+"."+enc.EncodeToString(sig), time.Now()
	return p.jwt, nil
}

// forgetToken makes the next push sign a new JWT (Apple refused this one).
func (p *apnsSender) forgetToken() {
	p.mu.Lock()
	p.jwt = ""
	p.mu.Unlock()
}

func pad32(n *big.Int) []byte {
	out := make([]byte, 32)
	n.FillBytes(out)
	return out
}

func (p *apnsSender) Push(ctx context.Context, d Device, m PushMessage) error {
	aps := map[string]any{"alert": map[string]string{"title": m.Title, "body": m.Body}, "sound": "default"}
	if m.Thread != "" {
		aps["thread-id"] = m.Thread
	}
	payload, err := json.Marshal(map[string]any{"aps": aps, "path": m.Path})
	if err != nil {
		return err
	}
	topic := d.App
	if topic == "" {
		topic = appID
	}
	h := http.Header{}
	h.Set("apns-topic", topic)
	h.Set("apns-push-type", "alert")
	h.Set("apns-priority", "10")
	if m.Collapse != "" {
		h.Set("apns-collapse-id", m.Collapse)
	}
	if !m.Expires.IsZero() {
		h.Set("apns-expiration", strconv.FormatInt(m.Expires.Unix(), 10))
	}
	return p.send(ctx, d.Token, d.Sandbox, h, payload)
}

func (p *apnsSender) PushActivity(ctx context.Context, token string, sandbox bool, a ActivityPush) error {
	aps := map[string]any{"timestamp": a.At.Unix(), "event": a.Event, "content-state": a.State}
	if a.Event == "end" && !a.Dismiss.IsZero() {
		aps["dismissal-date"] = a.Dismiss.Unix()
	}
	if a.Event == "update" {
		aps["stale-date"] = activityStale(a.State, a.At).Unix()
	}
	return p.sendActivity(ctx, token, sandbox, aps, a.Urgent, time.Time{})
}

// StartActivity sends ActivityKit's push-to-start: the phone starts the activity, shows the
// alert, and wakes the app with the activity's own push token for the updates
// ("input-push-token", iOS 18+), which the app reports with the attributes' key.
func (p *apnsSender) StartActivity(ctx context.Context, token string, sandbox bool, s ActivityStart) error {
	aps := map[string]any{
		"timestamp":        s.At.Unix(),
		"event":            "start",
		"attributes-type":  "MatchAttributes",
		"attributes":       s.Attributes,
		"content-state":    s.State,
		"stale-date":       activityStale(s.State, s.At).Unix(),
		"input-push-token": 1,
		"alert":            map[string]string{"title": s.Title, "body": s.Body, "sound": "default"},
	}
	return p.sendActivity(ctx, token, sandbox, aps, true, s.Expires)
}

func (p *apnsSender) sendActivity(ctx context.Context, token string, sandbox bool, aps map[string]any, urgent bool, expires time.Time) error {
	payload, err := json.Marshal(map[string]any{"aps": aps})
	if err != nil {
		return err
	}
	h := http.Header{}
	h.Set("apns-topic", appID+".push-type.liveactivity")
	h.Set("apns-push-type", "liveactivity")
	h.Set("apns-priority", "5")
	if urgent {
		h.Set("apns-priority", "10")
	}
	if !expires.IsZero() {
		h.Set("apns-expiration", strconv.FormatInt(expires.Unix(), 10))
	}
	return p.send(ctx, token, sandbox, h, payload)
}

func (p *apnsSender) send(ctx context.Context, token string, sandbox bool, h http.Header, payload []byte) error {
	jwt, err := p.token()
	if err != nil {
		return err
	}
	host := p.host
	if sandbox {
		host = p.sandbox
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, host+"/3/device/"+url.PathEscape(token), bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header = h
	req.Header.Set("authorization", "bearer "+jwt)
	req.Header.Set("content-type", "application/json")
	res, err := p.http.Do(req)
	if err != nil {
		return fmt.Errorf("apns: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode == http.StatusOK {
		return nil
	}
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1024))
	reason := string(body)
	switch {
	case res.StatusCode == http.StatusGone, strings.Contains(reason, "BadDeviceToken"), strings.Contains(reason, "Unregistered"):
		return errGoneDevice
	case res.StatusCode == http.StatusForbidden && strings.Contains(reason, "ProviderToken"):
		p.forgetToken()
	}
	return fmt.Errorf("apns %d: %s", res.StatusCode, reason)
}

// ── FCM ──

type fcmSender struct {
	key         *rsa.PrivateKey
	keyID       string
	clientEmail string
	tokenURI    string // the service account's OAuth endpoint (oauth2.googleapis.com/token)
	sendURL     string // https://fcm.googleapis.com/v1/projects/<project>/messages:send
	http        *http.Client

	mu          sync.Mutex
	access      string
	accessUntil time.Time
}

// fcmScope is the only permission the access token asks for.
const fcmScope = "https://www.googleapis.com/auth/firebase.messaging"

// newFCM reads the service account JSON (as is, or base64 so it fits on one .env line): nil
// when it is empty (Android pushes off).
func newFCM(serviceAccount string) (*fcmSender, error) {
	serviceAccount = strings.TrimSpace(serviceAccount)
	if serviceAccount == "" {
		return nil, nil
	}
	raw := []byte(serviceAccount)
	if !strings.HasPrefix(serviceAccount, "{") {
		b, err := base64.StdEncoding.DecodeString(serviceAccount)
		if err != nil {
			return nil, errors.New("FCM_SERVICE_ACCOUNT is neither JSON nor base64")
		}
		raw = b
	}
	var sa struct {
		ProjectID    string `json:"project_id"`
		PrivateKeyID string `json:"private_key_id"`
		PrivateKey   string `json:"private_key"`
		ClientEmail  string `json:"client_email"`
		TokenURI     string `json:"token_uri"`
	}
	if err := json.Unmarshal(raw, &sa); err != nil {
		return nil, fmt.Errorf("FCM_SERVICE_ACCOUNT: %w", err)
	}
	if sa.ProjectID == "" || sa.ClientEmail == "" || sa.PrivateKey == "" {
		return nil, errors.New("FCM_SERVICE_ACCOUNT lacks project_id, client_email or private_key")
	}
	if sa.TokenURI == "" {
		sa.TokenURI = "https://oauth2.googleapis.com/token"
	}
	block, _ := pem.Decode([]byte(sa.PrivateKey))
	if block == nil {
		return nil, errors.New("FCM_SERVICE_ACCOUNT: private_key isn't PEM")
	}
	var key *rsa.PrivateKey
	if k, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
		rk, ok := k.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("FCM_SERVICE_ACCOUNT: private_key isn't RSA")
		}
		key = rk
	} else if key, err = x509.ParsePKCS1PrivateKey(block.Bytes); err != nil {
		return nil, fmt.Errorf("FCM_SERVICE_ACCOUNT: private_key: %w", err)
	}
	return &fcmSender{key: key, keyID: sa.PrivateKeyID, clientEmail: sa.ClientEmail, tokenURI: sa.TokenURI,
		sendURL: "https://fcm.googleapis.com/v1/projects/" + url.PathEscape(sa.ProjectID) + "/messages:send",
		http:    &http.Client{Timeout: 10 * time.Second}}, nil
}

// accessToken trades a signed JWT for an OAuth access token at Google, kept until 5 minutes
// before it expires.
func (p *fcmSender) accessToken(ctx context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.access != "" && time.Now().Before(p.accessUntil) {
		return p.access, nil
	}
	now := time.Now()
	head, _ := json.Marshal(map[string]string{"alg": "RS256", "typ": "JWT", "kid": p.keyID})
	claims, _ := json.Marshal(map[string]any{"iss": p.clientEmail, "scope": fcmScope, "aud": p.tokenURI,
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix()})
	enc := base64.RawURLEncoding
	signing := enc.EncodeToString(head) + "." + enc.EncodeToString(claims)
	sum := sha256.Sum256([]byte(signing))
	sig, err := rsa.SignPKCS1v15(rand.Reader, p.key, crypto.SHA256, sum[:])
	if err != nil {
		return "", err
	}
	form := url.Values{"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"}, "assertion": {signing + "." + enc.EncodeToString(sig)}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.tokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := p.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("fcm token: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(res.Body, 512))
		return "", fmt.Errorf("fcm token %d: %s", res.StatusCode, body)
	}
	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil || out.AccessToken == "" {
		return "", fmt.Errorf("fcm token: bad answer (%v)", err)
	}
	p.access = out.AccessToken
	p.accessUntil = now.Add(max(time.Duration(out.ExpiresIn)*time.Second-5*time.Minute, time.Minute))
	return p.access, nil
}

func (p *fcmSender) forgetToken() {
	p.mu.Lock()
	p.access = ""
	p.mu.Unlock()
}

func (p *fcmSender) Push(ctx context.Context, d Device, m PushMessage) error {
	note := map[string]string{"channel_id": m.Channel}
	if m.Collapse != "" {
		note["tag"] = m.Collapse
	}
	android := map[string]any{"priority": "HIGH", "notification": note}
	if !m.Expires.IsZero() {
		android["ttl"] = strconv.FormatInt(max(int64(time.Until(m.Expires).Seconds()), 0), 10) + "s"
	}
	payload, err := json.Marshal(map[string]any{"message": map[string]any{
		"token":        d.Token,
		"notification": map[string]string{"title": m.Title, "body": m.Body},
		"data":         map[string]string{"path": m.Path, "thread": m.Thread},
		"android":      android,
	}})
	if err != nil {
		return err
	}
	for attempt := 0; ; attempt++ {
		status, reason, err := p.send(ctx, payload)
		if err != nil {
			return err
		}
		switch {
		case status == http.StatusOK:
			return nil
		case fcmTokenGone(status, reason):
			return errGoneDevice
		case status == http.StatusUnauthorized && attempt == 0:
			p.forgetToken() // the access token expired early: get a new one and try once more
			continue
		}
		return fmt.Errorf("fcm %d: %s", status, reason)
	}
}

// fcmTokenGone tells from an FCM error that this token will never take a push: the app was
// removed (404, UNREGISTERED), the token is another Firebase project's (SENDER_ID_MISMATCH),
// or it isn't a token at all (INVALID_ARGUMENT about message.token). An INVALID_ARGUMENT about
// the rest of the message is ours to fix: the token stays.
func fcmTokenGone(status int, body string) bool {
	if status == http.StatusNotFound || strings.Contains(body, "UNREGISTERED") || strings.Contains(body, "SENDER_ID_MISMATCH") {
		return true
	}
	if status != http.StatusBadRequest {
		return false
	}
	var e struct {
		Error struct {
			Status  string `json:"status"`
			Message string `json:"message"`
			Details []struct {
				FieldViolations []struct {
					Field string `json:"field"`
				} `json:"fieldViolations"`
			} `json:"details"`
		} `json:"error"`
	}
	if json.Unmarshal([]byte(body), &e) != nil || e.Error.Status != "INVALID_ARGUMENT" {
		return false
	}
	for _, d := range e.Error.Details {
		for _, f := range d.FieldViolations {
			if f.Field == "message.token" {
				return true
			}
		}
	}
	return strings.Contains(strings.ToLower(e.Error.Message), "registration token")
}

func (p *fcmSender) send(ctx context.Context, payload []byte) (int, string, error) {
	access, err := p.accessToken(ctx)
	if err != nil {
		return 0, "", err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, p.sendURL, bytes.NewReader(payload))
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Authorization", "Bearer "+access)
	req.Header.Set("Content-Type", "application/json")
	res, err := p.http.Do(req)
	if err != nil {
		return 0, "", fmt.Errorf("fcm: %w", err)
	}
	defer res.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(res.Body, 2048))
	return res.StatusCode, string(body), nil
}
