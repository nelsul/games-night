package velaster

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func rng() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }

// withNarrador swaps the game master for one test.
func withNarrador(t *testing.T, n Narrador) {
	old := narradorAtual
	narradorAtual = func() Narrador { return n }
	t.Cleanup(func() { narradorAtual = old })
}

func ficha(nome, casa, classe, retrato string) Action {
	return Action{Type: "personagem", Nome: nome, Casa: casa, Classe: classe, Retrato: retrato}
}

func started(t *testing.T) *State {
	t.Helper()
	s, err := Setup([]string{"id-ana", "id-bia"})
	if err != nil {
		t.Fatal(err)
	}
	if err := Apply(s, "id-ana", ficha("Kael", "brasa", "espadachim", "aluno_brasa"), true, rng()); err != nil {
		t.Fatal(err)
	}
	if s.Fase != FaseCriacao {
		t.Fatalf("started before everyone made a character: %s", s.Fase)
	}
	if err := Apply(s, "id-bia", ficha("Lis", "mare", "mago", "aluna_mare"), false, rng()); err != nil {
		t.Fatal(err)
	}
	return s
}

func TestCharactersThenTheOpening(t *testing.T) {
	s := started(t)
	if s.Fase != FaseCena || s.Rodada != 1 {
		t.Fatalf("after the sheets: fase %s, rodada %d", s.Fase, s.Rodada)
	}
	if got := len(s.Batidas); got != 1+len(C.Capitulos[0].Abertura) {
		t.Fatalf("opening beats: %d", got)
	}
	if s.Palco.Cenario != "dormitorio" || s.Palco.Clima != "misterio" {
		t.Fatalf("stage after the opening: %+v", s.Palco)
	}
	f := s.Fichas["id-ana"]
	if f.Vigor != 12 || f.Attrs["forca"] != 2 || !slices.Contains(f.Itens, "espada") {
		t.Fatalf("sheet from the class: %+v", f)
	}
}

func TestBadSheetsAreRefused(t *testing.T) {
	s, _ := Setup([]string{"id-ana"})
	for _, a := range []Action{
		ficha("K", "brasa", "mago", "aluno_brasa"),
		ficha("Kael", "lua", "mago", "aluno_brasa"),
		ficha("Kael", "brasa", "bardo", "aluno_brasa"),
		ficha("Kael", "brasa", "mago", "maren"),
		{Type: "agir", Texto: "ataco"},
	} {
		if err := Apply(s, "id-ana", a, true, rng()); err == nil {
			t.Errorf("accepted %+v", a)
		}
	}
	if err := Apply(s, "eva", ficha("Eva", "brasa", "mago", "aluno_brasa"), false, rng()); err == nil {
		t.Error("someone outside the match made a character")
	}
}

func TestTheRoundGoesToTheMasterWhenEveryoneActs(t *testing.T) {
	s := started(t)
	if err := Apply(s, "id-ana", Action{Type: "agir", Texto: "Abro a porta com o ombro", Atributo: "forca"}, true, rng()); err != nil {
		t.Fatal(err)
	}
	if s.Fase != FaseCena {
		t.Fatal("called the round before Bia acted")
	}
	if err := Apply(s, "id-bia", Action{Type: "agir", Texto: "Leio as runas", Atributo: "nada"}, false, rng()); err == nil {
		t.Fatal("accepted a made-up attribute")
	}
	if err := Apply(s, "id-bia", Action{Type: "passar"}, false, rng()); err != nil {
		t.Fatal(err)
	}
	if s.Fase != FaseMestre || s.Trabalho == nil {
		t.Fatalf("fase %s, trabalho %v", s.Fase, s.Trabalho)
	}
	r := s.Intencoes["id-ana"].Rolagem
	if r == nil || r.Total != r.Dados[0]+r.Dados[1]+2 {
		t.Fatalf("roll: %+v", r)
	}
	if err := Apply(s, "id-ana", Action{Type: "agir", Texto: "outra coisa"}, true, rng()); err == nil {
		t.Fatal("acted while the master narrates")
	}
}

func TestOnlyTheHostCallsTheRoundEarly(t *testing.T) {
	s := started(t)
	if err := Apply(s, "id-bia", Action{Type: "resolver"}, false, rng()); err == nil {
		t.Fatal("a guest called the round")
	}
	if err := Apply(s, "id-ana", Action{Type: "resolver"}, true, rng()); err == nil {
		t.Fatal("called a round nobody acted in")
	}
	_ = Apply(s, "id-bia", Action{Type: "agir", Texto: "Corro até a biblioteca", Atributo: "agilidade"}, false, rng())
	if err := Apply(s, "id-ana", Action{Type: "resolver"}, true, rng()); err != nil {
		t.Fatal(err)
	}
	if s.Fase != FaseMestre || !s.Intencoes["id-ana"].Passou {
		t.Fatalf("fase %s; ana %+v", s.Fase, s.Intencoes["id-ana"])
	}
}

func TestUsingAPotionHeals(t *testing.T) {
	s := started(t)
	f := s.Fichas["id-ana"]
	if err := Apply(s, "id-ana", Action{Type: "usar", Item: "pocao_vida"}, true, rng()); err == nil {
		t.Fatal("healed at full vigor")
	}
	f.Vigor = 5
	if err := Apply(s, "id-ana", Action{Type: "usar", Item: "pocao_vida"}, true, rng()); err != nil {
		t.Fatal(err)
	}
	if f.Vigor != 9 || slices.Contains(f.Itens, "pocao_vida") {
		t.Fatalf("after the potion: %+v", f)
	}
	if err := Apply(s, "id-ana", Action{Type: "usar", Item: "espada"}, true, rng()); err == nil {
		t.Fatal("used a sword like a potion")
	}
}

// The whole campaign plays to the end with the scripted stand-in.
func TestTheStandInPlaysTheWholeCampaign(t *testing.T) {
	withNarrador(t, nil)
	s := started(t)
	r := rng()
	for round := 0; s.Fase != FaseFim; round++ {
		if round > 60 {
			t.Fatalf("stuck in chapter %d with flags %v", s.Capitulo, s.Flags)
		}
		for _, u := range s.Jogadores {
			if s.Fase == FaseCena {
				_ = Apply(s, u, Action{Type: "agir", Texto: "Procuro pistas pela sala", Atributo: "intelecto"}, u == "id-ana", r)
			}
		}
		key, run := s.job()
		if run == nil {
			t.Fatalf("no job in fase %s", s.Fase)
		}
		out, err := run(context.Background())
		s.terminar(key, out, err, r)
		if !s.Reserva && s.Fase != FaseFim {
			t.Fatal("the stand-in told the round but Reserva is off")
		}
	}
	if s.Capitulo != len(C.Capitulos)-1 {
		t.Fatalf("ended in chapter %d", s.Capitulo)
	}
	if s.Final == "" || !slices.ContainsFunc(s.Batidas, func(b Batida) bool { return b.Texto == "Final: "+s.Final }) {
		t.Fatalf("no ending played: %q", s.Final)
	}
}

// finish jumps a match to the last chapter with these flags and closes the round.
func finish(t *testing.T, flags ...string) *State {
	t.Helper()
	s := started(t)
	s.Capitulo = len(C.Capitulos) - 1
	s.Flags = flags
	s.fecharRodada()
	if s.Fase != FaseFim {
		t.Fatalf("flags %v did not end the campaign", flags)
	}
	return s
}

func TestEachChoiceHasItsEnding(t *testing.T) {
	for flags, want := range map[string]string{
		"coroa_destruida juramento_das_casas": "A Aliança das Três Casas",
		"coroa_destruida":                     "A Luz de Elara",
		"coroa_selada":                        "O Selo Renovado",
		"coroa_tomada":                        "O Novo Soberano",
		"derrota":                             "A Noite sem Fim",
	} {
		if got := finish(t, strings.Fields(flags)...).Final; got != want {
			t.Errorf("%s → %q, want %q", flags, got, want)
		}
	}
	good := finish(t, "coroa_selada", "diretora_salva", "lys_aliada")
	dark := finish(t, "coroa_tomada", "diretora_salva")
	says := func(s *State, who string) bool { // after the ending's title
		i := slices.IndexFunc(s.Batidas, func(b Batida) bool { return strings.HasPrefix(b.Texto, "Final: ") })
		return i >= 0 && slices.ContainsFunc(s.Batidas[i:], func(b Batida) bool { return b.Quem == who && b.Tipo == "fala" })
	}
	if !says(good, "lys") || !says(good, "seraphine") {
		t.Error("a hopeful ending is missing the lines earned on the way")
	}
	if says(dark, "seraphine") {
		t.Error("a dark ending got a grace note")
	}
}

func TestWhatHappenedChangesTheNextOpening(t *testing.T) {
	s := started(t)
	s.Capitulo = 1
	s.Flags = []string{"fragmento_perdido"}
	s.fecharRodada()
	if s.Capitulo != 2 || !slices.ContainsFunc(s.Batidas, func(b Batida) bool { return strings.Contains(b.Texto, "levaram o fragmento") }) {
		t.Fatal("chapter 3 did not open with the lost fragment")
	}
	s = started(t)
	s.Capitulo = 3
	s.Flags = []string{"elara_capturada"}
	s.fecharRodada()
	if slices.ContainsFunc(s.Batidas, func(b Batida) bool { return b.Quem == "elara" && b.Seq > 10 }) {
		t.Fatal("Elara speaks at the camp although the Arauto took her")
	}
}

func TestOnlyOneWayOutOfAChapter(t *testing.T) {
	s := started(t)
	s.Capitulo = len(C.Capitulos) - 1
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "Escolhas."}}, Flags: []string{"coroa_tomada", "coroa_destruida", "flag_inventada"}})
	if !slices.Equal(s.Flags, []string{"coroa_tomada"}) {
		t.Fatalf("flags: %v", s.Flags)
	}
}

func TestAFallenPartyIsRescuedButLosesTheLastFight(t *testing.T) {
	s := started(t)
	for _, f := range s.Fichas {
		f.Vigor = 0
	}
	s.fecharRodada()
	if s.Fase != FaseCena || s.Fichas["id-ana"].Vigor != 6 || s.Palco.Cenario != "enfermaria" {
		t.Fatalf("not rescued: fase %s, vigor %d, %s", s.Fase, s.Fichas["id-ana"].Vigor, s.Palco.Cenario)
	}
	s.Capitulo = len(C.Capitulos) - 1
	for _, f := range s.Fichas {
		f.Vigor = 0
	}
	s.fecharRodada()
	if s.Final != "A Noite sem Fim" {
		t.Fatalf("falling in the last chapter ended as %q", s.Final)
	}
}

func TestPlayersPickALookFromTheirHouse(t *testing.T) {
	s, _ := Setup([]string{"id-ana"})
	if err := Apply(s, "id-ana", ficha("Lis", "mare", "mago", "aluno_brasa"), true, rng()); err == nil {
		t.Fatal("picked another house's uniform")
	}
	for _, c := range []string{"brasa", "mare", "espinho"} {
		n := 0
		for _, r := range C.RetratosJogador {
			if r.Casa == c {
				n++
			}
		}
		if n < 4 {
			t.Errorf("%s has only %d looks", c, n)
		}
	}
}

type fakeNarrador struct {
	answers []string
	errs    []error
	calls   int
	sistema string
	usuario string
}

func (f *fakeNarrador) Nome() string { return "teste" }
func (f *fakeNarrador) Narrar(_ context.Context, sistema, usuario string) ([]byte, error) {
	i := f.calls
	f.calls++
	f.sistema, f.usuario = sistema, usuario
	if i < len(f.errs) && f.errs[i] != nil {
		return nil, f.errs[i]
	}
	return []byte(f.answers[min(i, len(f.answers)-1)]), nil
}

func roundWith(t *testing.T, n *fakeNarrador) *State {
	t.Helper()
	withNarrador(t, n)
	s := started(t)
	_ = Apply(s, "id-ana", Action{Type: "agir", Texto: "Empurro a estante selada", Atributo: "forca"}, true, rng())
	_ = Apply(s, "id-bia", Action{Type: "agir", Texto: "Pergunto ao Odo sobre as runas"}, false, rng())
	return s
}

func runJob(s *State) {
	key, run := s.job()
	out, err := run(context.Background())
	s.terminar(key, out, err, rng())
}

func TestTheMastersAnswerIsCheckedBeforeItCounts(t *testing.T) {
	answer := "```json\n" + `{"batidas":[
		{"tipo":"fala","quem":"odo","estado":"surpreso","texto":"Ninguém deveria saber dessa estante!","entra":["odo","rei_inventado"]},
		{"tipo":"fala","quem":"vilao_novo","texto":"Eu não existo."},
		{"tipo":"narracao","texto":"A estante range.","cenario":"lugar_inventado","cena":"cg_queda","efeito":"tremer","clima":"misterio"},
		{"tipo":"narracao","texto":"   "}],
	 "mudancas":[{"tipo":"vigor","alvo":"j1","valor":-9},{"tipo":"vigor","alvo":"j9","valor":-2},
	             {"tipo":"item","alvo":"j2","valor":1,"item":"fragmento_coroa"},{"tipo":"item","alvo":"j2","valor":1,"item":"espada_lendaria"},
	             {"tipo":"afinidade","alvo":"j2","npc":"odo","valor":5}],
	 "flags":["ouviu_o_som","coroa_destruida"],
	 "resumo":"Kael forçou a estante; Odo se assustou.","gancho":"O que vocês fazem agora?","sugestoes":["Acalmar o Odo","Olhar as runas","Chamar a Maren","Fugir"]}` + "\n```"
	n := &fakeNarrador{answers: []string{answer}}
	s := roundWith(t, n)
	before := len(s.Batidas)
	runJob(s)
	if s.Fase != FaseCena || s.Rodada != 2 {
		t.Fatalf("fase %s rodada %d", s.Fase, s.Rodada)
	}
	novas := s.Batidas[before:]
	if novas[0].Quem != "odo" || novas[0].Estado != "surpreso" || slices.Contains(novas[0].Entra, "rei_inventado") {
		t.Errorf("first beat: %+v", novas[0])
	}
	if novas[1].Tipo != "narracao" || novas[1].Quem != "" {
		t.Errorf("unknown speaker kept: %+v", novas[1])
	}
	if novas[2].Cenario != "" || novas[2].Cena != "" || novas[2].Efeito != "tremer" {
		t.Errorf("made-up place or a cutscene kept: %+v", novas[2])
	}
	if f := s.Fichas["id-ana"]; f.Vigor != 8 {
		t.Errorf("damage not capped at 4: vigor %d", f.Vigor)
	}
	if f := s.Fichas["id-bia"]; !slices.Contains(f.Itens, "fragmento_coroa") || slices.Contains(f.Itens, "espada_lendaria") {
		t.Errorf("items: %v", f.Itens)
	}
	if s.Afinidade["odo"]["j2"] != 1 {
		t.Errorf("affinity not capped at 1 per round: %v", s.Afinidade)
	}
	if !s.temFlag("ouviu_o_som") || s.temFlag("coroa_destruida") {
		t.Errorf("flags: %v", s.Flags)
	}
	if len(s.Sugestoes) != 3 || s.Gancho != "O que vocês fazem agora?" || s.Reserva {
		t.Errorf("hook %q, ideas %v, reserva %v", s.Gancho, s.Sugestoes, s.Reserva)
	}
	// The prompt names players by alias and carries this round's dice.
	if strings.Contains(n.usuario, "id-ana") || !strings.Contains(n.usuario, "j1 (Kael)") || !strings.Contains(n.usuario, "testou Força") {
		t.Errorf("prompt: %s", n.usuario)
	}
}

func TestTheMasterGetsTwoTriesThenTheStandInTells(t *testing.T) {
	n := &fakeNarrador{errs: []error{errors.New("timeout"), errors.New("timeout")}, answers: []string{"{}"}}
	s := roundWith(t, n)
	runJob(s)
	if s.Fase != FaseMestre || s.Trabalho.Tentativas != 1 {
		t.Fatalf("after one failure: fase %s, %+v", s.Fase, s.Trabalho)
	}
	runJob(s)
	if s.Fase != FaseCena || !s.Reserva || n.calls != 2 {
		t.Fatalf("after two failures: fase %s, reserva %v, calls %d", s.Fase, s.Reserva, n.calls)
	}
}

func TestAStaleAnswerIsIgnored(t *testing.T) {
	n := &fakeNarrador{answers: []string{`{"batidas":[{"tipo":"narracao","texto":"ok"}],"resumo":"r","gancho":"g"}`}}
	s := roundWith(t, n)
	key, run := s.job()
	out, err := run(context.Background())
	_ = Apply(s, "id-ana", Action{Type: "encerrar"}, true, rng())
	s.terminar(key, out, err, rng())
	if s.Fase != FaseFim || s.Batidas[len(s.Batidas)-1].Texto == "ok" {
		t.Fatal("an answer for a finished round got played")
	}
}

func TestViewHidesOthersActions(t *testing.T) {
	s := started(t)
	_ = Apply(s, "id-ana", Action{Type: "agir", Texto: "Escondo o fragmento", Atributo: "agilidade"}, true, rng())
	v := ViewFor(s, "id-bia")
	b, _ := json.Marshal(v)
	if strings.Contains(string(b), "Escondo") {
		t.Fatal("Bia sees Ana's action before the round")
	}
	if !v.Jogadores[0].Agiu || v.Eu != "j2" {
		t.Fatalf("view: %+v", v)
	}
	if ViewFor(s, "id-ana").Minha == nil {
		t.Fatal("Ana doesn't see her own action")
	}
}

// ---- the campaign data and its pictures ----

func repo(t *testing.T, parts ...string) string {
	return filepath.Join(append([]string{"..", "..", ".."}, parts...)...)
}

// The phones get only the public part of the campaign. UPDATE_WEB=1 rewrites the file.
func TestTheWebShipsOnlyThePublicCampaign(t *testing.T) {
	path := repo(t, "web", "src", "lib", "games", "velaster", "elenco.json")
	want, err := json.MarshalIndent(C.Publico(), "", "\t")
	if err != nil {
		t.Fatal(err)
	}
	want = append(want, '\n')
	if os.Getenv("UPDATE_WEB") == "1" {
		if err := os.WriteFile(path, want, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("web/src/lib/games/velaster/elenco.json is out of date: run UPDATE_WEB=1 go test ./games/velaster")
	}
	for _, secret := range []string{"Odo, o bibliotecário", "selo vivo", "Juramento", `"resumo"`, `"segredos"`, `"personalidade"`, `"papel"`, `"epilogos"`} {
		if bytes.Contains(got, []byte(secret)) {
			t.Errorf("the public campaign leaks %q", secret)
		}
	}
}

func TestEveryNameHasItsPicture(t *testing.T) {
	art := func(dir, id string) {
		t.Helper()
		if _, err := os.Stat(repo(t, "web", "static", "games", "velaster", dir, id+".png")); err != nil {
			t.Errorf("missing picture %s/%s.png", dir, id)
		}
	}
	for id := range C.NPCs {
		art("retratos", id)
	}
	for _, r := range C.RetratosJogador {
		art("retratos", r.ID)
		for _, e := range r.Estados {
			art("retratos", r.ID+"_"+e)
		}
	}
	for id, n := range C.NPCs {
		for _, e := range n.Estados {
			art("retratos", id+"_"+e)
		}
	}
	for _, id := range C.cenarios() {
		art("cenarios", id)
	}
	for _, id := range C.Noite {
		art("cenarios_noite", id+"_noite")
	}
	for id := range C.Itens {
		art("itens", id)
	}
	check := func(b Batida, where string) {
		if b.Cena != "" {
			art("cenas", b.Cena)
		}
		if b.Cenario != "" && !(&State{}).cenarioValido(b.Cenario) {
			t.Errorf("%s: place %q is not in any chapter", where, b.Cenario)
		}
		for _, q := range append(slices.Clone(b.Entra), b.Quem) {
			if _, ok := C.NPCs[q]; q != "" && !ok {
				t.Errorf("%s: unknown cast %q", where, q)
			}
		}
	}
	for i, k := range C.Capitulos {
		if !slices.ContainsFunc(k.Flags, func(f Flag) bool { return f.Fim }) {
			t.Errorf("chapter %d has no way out", i+1)
		}
		for _, v := range append(slices.Clone(k.Aberturas), k.Preludios...) {
			for _, b := range v.Batidas {
				check(b, k.Titulo)
			}
		}
		for _, n := range k.NPCs {
			if _, ok := C.NPCs[n]; !ok {
				t.Errorf("chapter %d: unknown cast %q", i+1, n)
			}
		}
		for _, b := range k.Abertura {
			check(b, k.Titulo)
		}
	}
	for _, e := range C.Epilogos {
		for _, b := range e.Batidas {
			check(b, e.Titulo)
		}
	}
	for _, x := range C.Extras {
		check(x.Batida, "extra "+x.Se)
	}
}

// ---- the model clients, against fake servers ----

func TestGeminiRequestAndAnswer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if r.URL.Path != "/v1beta/models/m1:generateContent" || r.Header.Get("x-goog-api-key") != "k" || !strings.Contains(string(body), `"responseMimeType":"application/json"`) {
			http.Error(w, "bad request", 400)
			return
		}
		_, _ = w.Write([]byte(`{"candidates":[{"content":{"parts":[{"text":"{\"batidas\":[]"},{"text":"}"}]}}]}`))
	}))
	defer srv.Close()
	out, err := (&geminiAPI{key: "k", model: "m1", base: srv.URL}).Narrar(context.Background(), "sys", "user")
	if err != nil || string(out) != `{"batidas":[]}` {
		t.Fatalf("%q, %v", out, err)
	}
}

func TestCloudflareRequestAndAnswer(t *testing.T) {
	for _, resp := range []string{`{"batidas":[]}`, `"{\"batidas\":[]}"`} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			body, _ := io.ReadAll(r.Body)
			if r.URL.Path != "/client/v4/accounts/acc/ai/run/@cf/x" || r.Header.Get("Authorization") != "Bearer tok" || !strings.Contains(string(body), `"json_schema"`) {
				http.Error(w, "bad request", 400)
				return
			}
			_, _ = w.Write([]byte(`{"success":true,"result":{"response":` + resp + `}}`))
		}))
		out, err := (&cloudflareAPI{account: "acc", token: "tok", model: "@cf/x", base: srv.URL}).Narrar(context.Background(), "s", "u")
		srv.Close()
		if err != nil || !strings.Contains(string(out), `"batidas"`) {
			t.Fatalf("%s → %q, %v", resp, out, err)
		}
	}
}

func TestTheEnvironmentPicksTheMaster(t *testing.T) {
	for _, k := range []string{"VELASTER_MESTRE", "GEMINI_API_KEY", "CLOUDFLARE_ACCOUNT_ID", "CLOUDFLARE_AI_TOKEN"} {
		t.Setenv(k, "")
	}
	if narradorDoAmbiente() != nil {
		t.Fatal("a master without keys")
	}
	t.Setenv("CLOUDFLARE_ACCOUNT_ID", "a")
	t.Setenv("CLOUDFLARE_AI_TOKEN", "b")
	if _, ok := narradorDoAmbiente().(*cloudflareAPI); !ok {
		t.Fatal("Cloudflare keys not used")
	}
	t.Setenv("GEMINI_API_KEY", "g")
	if _, ok := narradorDoAmbiente().(*geminiAPI); !ok {
		t.Fatal("Gemini not preferred")
	}
	t.Setenv("VELASTER_MESTRE", "reserva")
	if narradorDoAmbiente() != nil {
		t.Fatal("VELASTER_MESTRE=reserva ignored")
	}
}
