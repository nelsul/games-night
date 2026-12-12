package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

// fakeCotinhaAPI answers like Cotinha's API for whoever's session cookie it gets.
type fakeCotinhaAPI struct {
	mu       sync.Mutex
	sessions []string // the cookie each request carried
	down     bool
}

func (f *fakeCotinhaAPI) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookie)
	f.mu.Lock()
	if err == nil {
		f.sessions = append(f.sessions, c.Value)
	}
	down := f.down
	f.mu.Unlock()
	if err != nil || down {
		http.Error(w, `{"error":"no"}`, 500)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	switch r.URL.RequestURI() {
	case "/api/balances":
		people := []string{}
		for i := range 8 {
			people = append(people, fmt.Sprintf(`{"user":{"id":"u%d","name":"Pessoa %d Silva","handle":"p%d","avatar_url":""},
				"they_owe_cents":%d,"i_owe_cents":%d,"pending_in_cents":%d,"pending_out_cents":0}`, i, i, i, 1000*(i%2), 500*((i+1)%2), 300*(i/7)))
		}
		fmt.Fprintf(w, `{"to_receive_cents":4000,"to_pay_cents":2000,"people":[%s]}`, strings.Join(people, ","))
	case "/api/payments/to-confirm":
		fmt.Fprint(w, `[{"id":"p1","payer":{"id":"u1","name":"Bruno Lima"},"amount_cents":1250,"cotinhas":[]},
			{"id":"p2","payer":{"id":"u2","name":"Carla"},"amount_cents":500},{"id":"p3","payer":{"name":"Davi"}},{"id":"p4","payer":{"name":"Elisa"}}]`)
	case "/api/cotinhas?status=open":
		fmt.Fprint(w, `[{"id":"c1","title":"Pizza","total_cents":12000,"creditor":{"id":"me","name":"Ana Souza"},"role":"creditor","outstanding_cents":9000,"people":4,"photo_url":""},
			{"id":"c2","title":"Uber","total_cents":3000,"creditor":{"id":"u1","name":"Bruno Lima"},"role":"debtor","outstanding_cents":1500,"people":2,"photo_url":"https://example.test/p.jpg"}]`)
	default:
		http.NotFound(w, r)
	}
}

func TestCotinhaTab(t *testing.T) {
	st := newSantaTest(t, false)

	// Not set up: the tab says so.
	st.fails("GET", "/api/cotinha", "ana", "", 404, "O Cotinha não está disponível aqui.")

	fake := &fakeCotinhaAPI{}
	srv := httptest.NewServer(fake)
	defer srv.Close()
	st.app.cotinha = newCotinhaClient(srv.URL)
	st.app.cfg.CotinhaPublicURL = "https://cotinha.example.test"

	v := decodeAs[CotinhaView](t, st.do("GET", "/api/cotinha", "ana", "", 200))
	// Cotinha was asked as ana, with her own session, three times at once.
	fake.mu.Lock()
	if len(fake.sessions) != 3 || fake.sessions[0] != "tok-ana" || fake.sessions[1] != "tok-ana" || fake.sessions[2] != "tok-ana" {
		t.Fatalf("sessions %v", fake.sessions)
	}
	fake.mu.Unlock()
	if v.URL != "https://cotinha.example.test" || v.ToReceive != 4000 || v.ToPay != 2000 {
		t.Fatalf("view %+v", v)
	}
	// At most 3 payments to confirm, 6 people and 4 open cotinhas; the rest is counted.
	if len(v.ToConfirm) != 3 || v.MoreToConfirm != 1 || v.ToConfirm[0] != (CotinhaToConfirm{ID: "p1", Payer: "Bruno", Amount: 1250}) {
		t.Fatalf("to confirm %+v (+%d)", v.ToConfirm, v.MoreToConfirm)
	}
	if len(v.People) != 6 || v.MorePeople != 2 {
		t.Fatalf("people %d (+%d)", len(v.People), v.MorePeople)
	}
	if p := v.People[0]; p.ID != "u0" || p.Name != "Pessoa 0 Silva" || p.Net != -500 || p.Note != "" {
		t.Fatalf("person 0 %+v", p)
	}
	if p := v.People[1]; p.Net != 1000 {
		t.Fatalf("person 1 %+v", p)
	}
	if len(v.Open) != 2 || v.MoreOpen != 0 {
		t.Fatalf("open %+v", v.Open)
	}
	if c := v.Open[0]; !c.Mine || c.Title != "Pizza" || c.Outstanding != 9000 || c.People != 4 || c.Creditor != "Ana" {
		t.Fatalf("open 0 %+v", c)
	}
	if c := v.Open[1]; c.Mine || c.Creditor != "Bruno" || c.PhotoURL != "https://example.test/p.jpg" {
		t.Fatalf("open 1 %+v", c)
	}

	// Cotinha down: a message, not a broken tab.
	fake.mu.Lock()
	fake.down = true
	fake.mu.Unlock()
	st.fails("GET", "/api/cotinha", "ana", "", 502, "O Cotinha não respondeu. Tente de novo daqui a pouco.")
	// No session, no Cotinha.
	if code, _ := st.call("GET", "/api/cotinha", "", ""); code != 401 {
		t.Fatalf("no session: %d", code)
	}
}

func TestCotinhaNotes(t *testing.T) {
	s := cotinhaSummary{}
	s.Balances.People = []cotinhaBalance{
		{User: cotinhaUser{ID: "a"}, TheyOwe: 1000, PendingIn: 123456},
		{User: cotinhaUser{ID: "b"}, IOwe: 500, PendingOut: 500},
		{User: cotinhaUser{ID: "c"}, TheyOwe: 300, IOwe: 200},
	}
	v := cotinhaView(s, "")
	want := []string{"Pagou R$ 1.234,56, falta confirmar", "Você pagou R$ 5,00, aguardando", "Dá pra compensar"}
	for i, w := range want {
		if v.People[i].Note != w {
			t.Errorf("note %d: %q, want %q", i, v.People[i].Note, w)
		}
	}
	if brl(5) != "R$ 0,05" || brl(123456789) != "R$ 1.234.567,89" || brl(-1250) != "-R$ 12,50" {
		t.Errorf("brl %s %s %s", brl(5), brl(123456789), brl(-1250))
	}
	if v.ToConfirm == nil || v.Open == nil {
		t.Error("empty lists must be [] in JSON, not null")
	}
}

func TestCotinhaPush(t *testing.T) {
	pt := newPushTest(t)
	pt.device("ana", tokAna, "ios")
	pt.app.cfg.AccountsToken = "internal-test-token"
	internal := pt.app.internalRoutes()
	push := func(token, body string) int {
		t.Helper()
		req := httptest.NewRequest("POST", "/internal/cotinha/push", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		internal.ServeHTTP(rec, req)
		return rec.Code
	}
	ana := pt.accounts.people["ana"].ID

	// Only with the shared internal token.
	if code := push("wrong", `{"to":"`+ana+`","body":"x"}`); code != 401 {
		t.Fatalf("wrong token: %d", code)
	}
	// A page of the full Cotinha only: a path, never another site.
	for _, bad := range []string{`{"to":"` + ana + `","body":"x","open":"https://evil.example.test"}`, `{"to":"` + ana + `","body":"x","open":"//evil"}`,
		`{"to":"not-an-id","body":"x"}`, `{"to":"` + ana + `","body":""}`} {
		if code := push("internal-test-token", bad); code != 400 {
			t.Fatalf("%s: %d", bad, code)
		}
	}
	if code := push("internal-test-token", `{"to":"`+ana+`","title":"Cotinha","body":"Davi diz que te pagou R$ 30,00. Confira.","open":"/pagamento/b5f7","collapse":"payment-b5f7"}`); code != 200 {
		t.Fatalf("push: %d", code)
	}
	// Someone who never opened Games Night: fine, nothing to do.
	if code := push("internal-test-token", `{"to":"00000000-0000-4000-8000-0000000000ff","body":"x"}`); code != 200 {
		t.Fatalf("stranger: %d", code)
	}
	pt.step()
	got := pt.pusher.alertsTo(tokAna)
	if len(got) != 1 {
		t.Fatalf("pushes %+v", got)
	}
	m := got[0]
	if m.Title != "Cotinha" || m.Body != "Davi diz que te pagou R$ 30,00. Confira." || m.Path != "/cotinha?abrir=%2Fpagamento%2Fb5f7" ||
		m.Channel != "cotinha" || m.Thread != "cotinha" || m.Collapse != "cotinha-payment-b5f7" {
		t.Fatalf("push %+v", m)
	}
}
