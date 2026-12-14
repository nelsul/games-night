package velaster

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"math/rand/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

func rng() *rand.Rand { return rand.New(rand.NewPCG(1, 2)) }

// withNarrador swaps the game master for one test.
func withNarrador(t *testing.T, n Narrador) {
	old := narradorAtual
	narradorAtual = func() Narrador { return n }
	t.Cleanup(func() { narradorAtual = old })
}

func ficha(nome, casa, classe, retrato string) Action {
	return Action{Type: "personagem", Nome: nome, Casa: casa, Classe: classe, Retrato: retrato, Motivacao: "verdade"}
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

// at moves a started match into a chapter, as if the story had got there.
func at(t *testing.T, id string) *State {
	t.Helper()
	s := started(t)
	s.Capitulo = C.capitulo(id)
	s.Numero = C.Capitulos[s.Capitulo].Ato
	if s.Capitulo < 0 {
		t.Fatalf("no chapter %q", id)
	}
	return s
}

func said(s *State, from int, texto string) bool {
	return slices.ContainsFunc(s.Batidas[from:], func(b Batida) bool { return strings.Contains(b.Texto, texto) })
}

func TestCharactersThenTheOpening(t *testing.T) {
	s := started(t)
	if s.Fase != FaseCena || s.Rodada != 1 || s.Numero != 1 || C.Capitulos[s.Capitulo].ID != "chegada" {
		t.Fatalf("after the sheets: fase %s, rodada %d, capítulo %d", s.Fase, s.Rodada, s.Numero)
	}
	if got := len(s.Batidas); got != 1+len(C.Capitulos[0].Abertura) || s.Batidas[0].Texto != "Capítulo 1: A chegada" {
		t.Fatalf("opening beats: %d, %q", got, s.Batidas[0].Texto)
	}
	if s.Palco.Cenario != "dormitorio_noite" || s.Palco.Clima != "misterio" {
		t.Fatalf("stage after the opening: %+v", s.Palco)
	}
	f := s.Fichas["id-ana"]
	if f.Vigor != 12 || f.Attrs["forca"] != 2 || !slices.Contains(f.Itens, "espada") || f.Motivacao != "verdade" {
		t.Fatalf("sheet from the class: %+v", f)
	}
}

func TestBadSheetsAreRefused(t *testing.T) {
	s, _ := Setup([]string{"id-ana"})
	semMotivo := ficha("Kael", "brasa", "mago", "aluno_brasa")
	semMotivo.Motivacao = ""
	lacoEstranho := ficha("Kael", "brasa", "mago", "aluno_brasa")
	lacoEstranho.Laco = "arauto"
	for _, a := range []Action{
		ficha("K", "brasa", "mago", "aluno_brasa"),
		ficha("Kael", "lua", "mago", "aluno_brasa"),
		ficha("Kael", "brasa", "bardo", "aluno_brasa"),
		ficha("Kael", "brasa", "mago", "maren"),
		semMotivo,
		lacoEstranho,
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

func TestAnOldFriendStartsOnYourSide(t *testing.T) {
	s, _ := Setup([]string{"id-ana"})
	a := ficha("Kael", "brasa", "espadachim", "aluno_brasa")
	a.Laco = "dario"
	if err := Apply(s, "id-ana", a, true, rng()); err != nil {
		t.Fatal(err)
	}
	if s.Afinidade["dario"]["j1"] != 2 {
		t.Fatalf("affinity: %v", s.Afinidade)
	}
	s.Intencoes["id-ana"] = &Intencao{Texto: "Procuro o Dario"}
	_, usuario := s.prompt()
	if !strings.Contains(usuario, "já conhecia Dario") || !strings.Contains(usuario, "motivação: Descobrir a verdade") {
		t.Fatalf("the master doesn't know Kael's past: %s", usuario)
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
	// The stage plays the roll as a beat that says what it needed.
	i := slices.IndexFunc(s.Batidas, func(b Batida) bool { return b.Tipo == "rolagem" })
	if i < 0 {
		t.Fatal("no roll beat")
	}
	b := s.Batidas[i]
	if b.Quem != "j1" || b.Atributo != "forca" || b.Rolagem == nil || *b.Rolagem != *r {
		t.Fatalf("roll beat: %+v", b)
	}
	if !strings.HasPrefix(b.Texto, "Kael testa Força: 2d6 (") || !strings.Contains(b.Texto, " + 2 = ") || !strings.Contains(b.Texto, "("+faixa(r.Resultado).Faixa+"): ") {
		t.Fatalf("roll text: %q", b.Texto)
	}
	if len(s.Registro) != 1 || s.Registro[0].Alias != "j1" || s.Registro[0].Resultado != r.Resultado {
		t.Fatalf("the chapter's record: %+v", s.Registro)
	}
	if err := Apply(s, "id-ana", Action{Type: "agir", Texto: "outra coisa"}, true, rng()); err == nil {
		t.Fatal("acted while the master narrates")
	}
}

// 2d6 plus the attribute: 6 or less fails, 7 to 9 succeeds with a cost, 10 or more succeeds.
func TestTheDiceHaveThreeBands(t *testing.T) {
	for total, want := range map[int]string{-1: "falha", 2: "falha", 6: "falha", 7: "parcial", 9: "parcial", 10: "sucesso", 15: "sucesso"} {
		if got := resultado(total); got != want {
			t.Errorf("%d gave %s, want %s", total, got, want)
		}
	}
	for _, f := range Faixas {
		if f.Nome == "" || f.Faixa == "" || f.Sentido == "" {
			t.Errorf("band without words: %+v", f)
		}
	}
	if faixa("falha").Faixa != "6 ou menos" || faixa("parcial").Faixa != "7 a 9" || faixa("sucesso").Faixa != "10 ou mais" {
		t.Errorf("bands: %+v", Faixas)
	}
	// The phones draw the same bands, and the master's rules tell them.
	teste, _ := C.Publico()["teste"].(map[string]any)
	if fs, _ := teste["faixas"].([]Faixa); teste["sucesso"] != MinSucesso || teste["parcial"] != MinParcial || !slices.Equal(fs, Faixas) {
		t.Errorf("public test rules: %+v", teste)
	}
	for _, f := range Faixas {
		if !strings.Contains(regrasDoMestre, "- "+f.ID+" ("+f.Faixa+"): "+f.Sentido) {
			t.Errorf("the master's rules miss the %s band: %s", f.ID, regrasDoMestre)
		}
	}
}

// A roll's beat says the dice, the bonus with its own sign, the total, the band and what it
// means.
func TestARollSaysWhatItNeeded(t *testing.T) {
	for _, c := range []struct {
		r    Rolagem
		want string
	}{
		{Rolagem{Dados: [2]int{2, 2}, Bonus: 1, Total: 5, Resultado: "falha"},
			"Nelsul testa Intelecto: 2d6 (2 + 2) + 1 = 5. Falha (6 ou menos): não dá certo, e a situação piora."},
		{Rolagem{Dados: [2]int{5, 1}, Bonus: 2, Total: 8, Resultado: "parcial"},
			"Nelsul testa Intelecto: 2d6 (5 + 1) + 2 = 8. Sucesso com custo (7 a 9): dá certo, mas com um custo."},
		{Rolagem{Dados: [2]int{6, 5}, Bonus: -1, Total: 10, Resultado: "sucesso"},
			"Nelsul testa Intelecto: 2d6 (6 + 5) − 1 = 10. Sucesso (10 ou mais): dá certo como queria."},
		{Rolagem{Dados: [2]int{3, 4}, Bonus: 0, Total: 7, Resultado: "parcial"},
			"Nelsul testa Intelecto: 2d6 (3 + 4) + 0 = 7. Sucesso com custo (7 a 9): dá certo, mas com um custo."},
	} {
		if got := textoRolagem("Nelsul", "Intelecto", c.r); got != c.want {
			t.Errorf("got  %q\nwant %q", got, c.want)
		}
	}
}

// The game master reads each roll with what it means, as the players do, so the narration
// can't turn a success with a cost into a clean success.
func TestTheMasterKnowsWhatEachRollMeans(t *testing.T) {
	s := roundWith(t, &fakeNarrador{answers: []string{"{}"}})
	r := s.Intencoes["id-ana"].Rolagem
	_, usuario := s.prompt()
	f := faixa(r.Resultado)
	if !strings.Contains(usuario, "testou Força: ") || !strings.Contains(usuario, ", "+r.Resultado+" ("+f.Faixa+"): "+f.Sentido+"; a narração precisa mostrar isso.") {
		t.Errorf("prompt: %s", usuario)
	}
	if !strings.Contains(usuario, "Pergunto ao Odo sobre as runas\" — sem teste.") {
		t.Errorf("an action without a roll: %s", usuario)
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
	if b := s.Batidas[len(s.Batidas)-1]; b.Quem != "j1" || b.Antes == nil || *b.Antes != (Barra{5, 12}) {
		t.Fatalf("the potion's beat doesn't hold the bar before it: %+v", b)
	}
	if err := Apply(s, "id-ana", Action{Type: "usar", Item: "espada"}, true, rng()); err == nil {
		t.Fatal("used a sword like a potion")
	}
}

// Every beat that changes a character's vigor carries the bar as it was, after the beats
// that tell the round, so the phones hold the bars until the story gets there. Only the
// server writes it.
func TestAVigorBeatCarriesTheBarBeforeIt(t *testing.T) {
	n := &fakeNarrador{answers: []string{`{"batidas":[
		{"tipo":"narracao","texto":"A estante range e tomba.","antes":{"vigor":99,"vigor_max":99}}],
	 "mudancas":[{"tipo":"vigor","alvo":"j1","valor":-3,"motivo":"A estante desaba sobre ele."},
	             {"tipo":"vigor","alvo":"j1","valor":2},
	             {"tipo":"vigor","alvo":"j2","valor":-4,"motivo":"Odo a empurra sem querer"},
	             {"tipo":"vigor","alvo":"j1","valor":-1}],
	 "resumo":"r","gancho":"g"}`}}
	s := roundWith(t, n)
	s.Fichas["id-bia"].Vigor = 3
	semMotivo := s.porqueDoDado("id-ana") // the last loss has no reason: Kael's roll gives one
	before := len(s.Batidas)
	runJob(s)
	novas := s.Batidas[before:]
	if novas[0].Texto != "A estante range e tomba." || novas[0].Antes != nil {
		t.Fatalf("the master wrote a bar: %+v", novas[0])
	}
	want := []struct {
		quem  string
		antes Barra
		texto string
	}{
		{"j1", Barra{12, 12}, "Kael perde 3 de vigor: a estante desaba sobre ele."},
		{"j1", Barra{9, 12}, "Kael recupera 2 de vigor."},
		{"j2", Barra{3, 8}, "Lis perde 3 de vigor e cai, sem forças: Odo a empurra sem querer."},
		{"j1", Barra{11, 12}, "Kael perde 1 de vigor: " + semMotivo},
	}
	var got []Batida
	for _, b := range novas[1:] {
		if b.Antes != nil {
			got = append(got, b)
		}
	}
	if len(got) != len(want) {
		t.Fatalf("%d beats move a bar: %+v", len(got), got)
	}
	for i, w := range want {
		if b := got[i]; b.Tipo != "mudanca" || b.Quem != w.quem || *b.Antes != w.antes || b.Texto != w.texto {
			t.Errorf("beat %d: %q by %s from %+v, want %q by %s from %+v", i, b.Texto, b.Quem, *b.Antes, w.texto, w.quem, w.antes)
		}
	}
	if a, b := s.Fichas["id-ana"].Vigor, s.Fichas["id-bia"].Vigor; a != 10 || b != 0 {
		t.Fatalf("vigor after the round: Kael %d, Lis %d", a, b)
	}
}

// A loss of vigor says why in its own beat, from the master's reason or the stand-in's (or,
// with neither, the dice), even when the narration left it out.
func TestALossOfVigorSaysWhy(t *testing.T) {
	s := started(t)
	for motivo, want := range map[string]string{
		"A estante desaba sobre ele.":     "a estante desaba sobre ele.",
		"  o feitiço volta contra ela!! ": "o feitiço volta contra ela.",
		"Élan sombrio do selo":            "élan sombrio do selo.",
		"O Arauto Cinzento ri":            "o Arauto Cinzento ri.",
		"Odo, assustado, a empurra":       "Odo, assustado, a empurra.",
		"Lis erra o feitiço":              "Lis erra o feitiço.",
		"Seraphine não perdoa":            "Seraphine não perdoa.",
		// The story's names keep their capitals, however the master wrote them; a word
		// that only looks like one doesn't.
		"A investida certeira de dario na arena":         "a investida certeira de Dario na arena.",
		"o empurrão de elara e a magia da coroa":         "o empurrão de Elara e a magia da Coroa.",
		"a coroa partida pulsa em vel aster":             "a Coroa Partida pulsa em Vel Aster.",
		"a espada do cavaleiro negro, de aço negro":      "a espada do Cavaleiro Negro, de aço negro.",
		"a lança de tomas e o feitiço de lis":            "a lança de Tomás e o feitiço de Lis.",
		"a professora lys, a mestre de armas e o arauto": "a Professora Lys, a mestre de armas e o Arauto.",
		"a fúria da casa brasa":                          "a fúria da Casa Brasa.",
		"um cultista, o guarda e um soldado inimigo":     "um cultista, o guarda e um soldado inimigo.",
		"vel aster treme":                                "Vel Aster treme.",
		" ... ":                                          "",
		strings.Repeat("a queda ", 20):                   strings.Repeat("a queda ", 12) + "a q…",
	} {
		if got := s.porque(motivo); got != want {
			t.Errorf("%q → %q, want %q", motivo, got, want)
		}
	}
	if sistema, _ := s.prompt(); strings.Count(sistema, "nomes próprios com maiúscula") != 2 {
		t.Error("the master isn't told to write the reason's names with capitals")
	}
	s.Fichas["id-bia"].Nome = "?!" // a name with no letters names nothing
	if got := s.porque("o golpe de lis"); got != "o golpe de lis." {
		t.Errorf("with a character named %q: %q", s.Fichas["id-bia"].Nome, got)
	}

	// The stand-in's failures hurt, and the damage says why, after the line that tells it.
	withNarrador(t, nil)
	s = started(t)
	_ = Apply(s, "id-ana", Action{Type: "agir", Texto: "Empurro a estante selada", Atributo: "forca"}, true, rng())
	_ = Apply(s, "id-bia", Action{Type: "passar"}, false, rng())
	s.Intencoes["id-ana"].Rolagem = &Rolagem{Dados: [2]int{1, 1}, Bonus: 2, Total: 4, Resultado: "falha"}
	before := len(s.Batidas)
	runJob(s)
	novas := s.Batidas[before:]
	falhou := slices.IndexFunc(novas, func(b Batida) bool { return strings.Contains(b.Texto, "Empurro a estante selada") })
	dano := slices.IndexFunc(novas, func(b Batida) bool { return b.Quem == "j1" && b.Antes != nil })
	if falhou < 0 || dano < falhou || *novas[dano].Antes != (Barra{12, 12}) {
		t.Fatalf("the failure at %d, its damage at %d: %+v", falhou, dano, novas)
	}
	motivo := map[bool]string{true: "a tentativa sai cara", false: "o erro cobra seu preço"}[strings.HasPrefix(novas[falhou].Texto, "Kael tenta:")]
	if perdeu := 12 - s.Fichas["id-ana"].Vigor; novas[dano].Texto != "Kael perde "+string(rune('0'+perdeu))+" de vigor: "+motivo+"." {
		t.Fatalf("after %q: %q (lost %d)", novas[falhou].Texto, novas[dano].Texto, perdeu)
	}

	// The master left the reason out, and the narration doesn't show the blow: the roll that
	// failed, or cost something, says why; without one, the danger does.
	for resultado, want := range map[string]string{
		"falha":   "Kael perde 2 de vigor: a falha no teste de Força sai cara.",
		"parcial": "Kael perde 2 de vigor: o custo do sucesso no teste de Força.",
		"sucesso": "Kael perde 2 de vigor: o perigo cobra seu preço.",
	} {
		s = started(t)
		s.Intencoes = map[string]*Intencao{"id-ana": {Texto: "Empurro a estante", Atributo: "forca", Rolagem: &Rolagem{Resultado: resultado}}, "id-bia": {Texto: "Olho em volta"}}
		s.Fichas["id-bia"].Vigor = 1
		before = len(s.Batidas)
		s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "O selo brilha e se apaga."}},
			Mudancas: []Mudanca{{Tipo: "vigor", Alvo: "j1", Valor: -2, Motivo: " . "}, {Tipo: "vigor", Alvo: "j2", Valor: -1}}})
		novas = s.Batidas[before:]
		if len(novas) != 3 || novas[1].Texto != want || novas[2].Texto != "Lis perde 1 de vigor e cai, sem forças: o perigo cobra seu preço." {
			t.Errorf("a loss without a reason after a %s: %+v", resultado, novas)
		}
	}
}

// vigorNeverChangesInSilence returns a check to call between steps of a match: every
// character whose bar moved since the last call has a beat holding the bar as it was, so
// the phones' bars never move before the story says why.
func vigorNeverChangesInSilence(t *testing.T, s *State) func() {
	antes, desde := map[string]Barra{}, 0
	foto := func() {
		for _, u := range s.Jogadores {
			if f := s.Fichas[u]; f != nil {
				antes[s.alias(u)] = *f.barra()
			}
		}
		desde = s.Seq
	}
	foto()
	return func() {
		t.Helper()
		for alias, era := range antes {
			agora := *s.Fichas[s.byAlias(alias)].barra()
			i := slices.IndexFunc(s.Batidas, func(b Batida) bool { return b.Seq > desde && b.Quem == alias && b.Antes != nil })
			switch {
			case i >= 0 && *s.Batidas[i].Antes != era:
				t.Fatalf("%s's bar was %+v, but %q says %+v", alias, era, s.Batidas[i].Texto, *s.Batidas[i].Antes)
			case i < 0 && agora != era:
				t.Fatalf("%s's bar went from %+v to %+v without a beat", alias, era, agora)
			}
		}
		foto()
	}
}

// play runs stand-in rounds where everyone does texto (no roll, so only words steer),
// voting for the first road at crossroads, until the campaign ends or stop says so.
func play(t *testing.T, s *State, texto, atributo string, stop func(*State) bool) {
	t.Helper()
	withNarrador(t, nil)
	r := rng()
	for round := 0; s.Fase != FaseFim && !stop(s); round++ {
		if round > 120 {
			t.Fatalf("stuck in %s with flags %v", C.Capitulos[s.Capitulo].ID, s.Flags)
		}
		switch s.Fase {
		case FaseCena:
			for _, u := range s.Jogadores {
				if s.Fase == FaseCena {
					if err := Apply(s, u, Action{Type: "agir", Texto: texto, Atributo: atributo}, u == "id-ana", r); err != nil {
						t.Fatal(err)
					}
				}
			}
		case FaseRumo:
			for _, u := range s.Jogadores {
				if s.Fase == FaseRumo {
					if err := Apply(s, u, Action{Type: "votar", Rumo: s.Encruzilhada.Opcoes[0].Para}, u == "id-ana", r); err != nil {
						t.Fatal(err)
					}
				}
			}
			continue
		}
		key, run := s.job()
		if run == nil {
			t.Fatalf("no job in fase %s", s.Fase)
		}
		out, err := run(context.Background())
		s.terminar(key, out, err, r)
	}
}

func nunca(*State) bool { return false }

// The whole campaign plays to an ending with the scripted stand-in, through a vote.
func TestTheStandInPlaysTheWholeCampaign(t *testing.T) {
	s := started(t)
	var caminho []string
	vigor := vigorNeverChangesInSilence(t, s)
	play(t, s, "Procuro pistas pela sala", "intelecto", func(s *State) bool {
		if id := C.Capitulos[s.Capitulo].ID; !slices.Contains(caminho, id) {
			caminho = append(caminho, id)
		}
		vigor()
		return false
	})
	vigor()
	if !C.Capitulos[s.Capitulo].Final || s.Numero != 6 {
		t.Fatalf("ended in %s after %d chapters (%v)", C.Capitulos[s.Capitulo].ID, s.Numero, caminho)
	}
	if s.Final == "" || !slices.ContainsFunc(s.Batidas, func(b Batida) bool { return b.Texto == "Final: "+s.Final }) || !s.Reserva {
		t.Fatalf("no ending played: %q", s.Final)
	}
	if !said(s, 0, "O grupo decide:") {
		t.Fatal("the party never chose a road")
	}
	t.Logf("path %v → %q", caminho, s.Final)
	f := s.Fichas["id-ana"]
	if f.Attrs["intelecto"] != MaxAtributo || f.VigorMax <= 12 {
		t.Fatalf("Kael did not grow: %+v", f)
	}
}

// What the players write steers the stand-in: three ways out of the first chapter.
func TestThePlayersWordsPickTheRoad(t *testing.T) {
	for texto, want := range map[string]string{
		"Sigo o som até a biblioteca, escondido":    "selo",
		"Conto tudo à diretora Seraphine":           "inquerito",
		"Ignoro o barulho e volto a dormir na cama": "roubo",
	} {
		s := started(t)
		play(t, s, texto, "", func(s *State) bool { return s.Numero > 1 })
		if got := C.Capitulos[s.Capitulo].ID; got != want {
			t.Errorf("%q led to %s, want %s", texto, got, want)
		}
	}
}

func TestHowAChapterEndsPicksTheNext(t *testing.T) {
	next := func(cap string, flags []string, relogios map[string]int) string {
		s := at(t, cap)
		s.Flags = flags
		maps.Copy(s.Relogios, relogios)
		s.fecharRodada()
		return C.Capitulos[s.Capitulo].ID
	}
	for _, c := range []struct {
		cap      string
		flags    []string
		relogios map[string]int
		want     string
	}{
		{"torneio", []string{"sabotador_descoberto"}, nil, "baile"},
		{"torneio", []string{"torneio_em_chamas"}, nil, "cerco"},
		{"torneio", []string{"sabotador_escapou"}, map[string]int{"guerra": 4}, "cerco"},
		{"capital", []string{"partida_sozinhos"}, nil, "santuario"},
		{"ruinas", []string{"partida_com_aliados"}, nil, "santuario"},
	} {
		if got := next(c.cap, c.flags, c.relogios); got != c.want {
			t.Errorf("%s with %v → %s, want %s", c.cap, c.flags, got, c.want)
		}
	}
}

func TestWhatHappenedChangesTheNextOpening(t *testing.T) {
	s := at(t, "selo")
	s.Flags = []string{"fragmento_perdido"}
	from := len(s.Batidas)
	s.fecharRodada()
	if C.Capitulos[s.Capitulo].ID != "torneio" || !said(s, from, "levaram o fragmento") {
		t.Fatal("the tournament did not open with the lost fragment")
	}
	s = at(t, "ruinas")
	s.Flags = []string{"elara_capturada", "partida_sozinhos"}
	from = len(s.Batidas)
	s.fecharRodada()
	if C.Capitulos[s.Capitulo].ID != "santuario" || slices.ContainsFunc(s.Batidas[from:], func(b Batida) bool { return b.Quem == "elara" }) {
		t.Fatal("Elara speaks at the fortress although the Arauto took her")
	}
}

func TestThePartyVotesWhereToGo(t *testing.T) {
	s := at(t, "baile")
	s.Flags = []string{"fuga_com_elara"}
	s.fecharRodada()
	if s.Fase != FaseRumo || len(s.Encruzilhada.Opcoes) != 2 {
		t.Fatalf("no vote: fase %s", s.Fase)
	}
	if err := Apply(s, "id-ana", Action{Type: "agir", Texto: "Vou sozinho"}, true, rng()); err == nil {
		t.Fatal("acted during a vote")
	}
	if err := Apply(s, "id-bia", Action{Type: "votar", Rumo: "santuario"}, false, rng()); err == nil {
		t.Fatal("voted for a road that isn't open")
	}
	if err := Apply(s, "id-bia", Action{Type: "resolver"}, false, rng()); err == nil {
		t.Fatal("a guest decided the vote")
	}
	_ = Apply(s, "id-bia", Action{Type: "votar", Rumo: "ruinas"}, false, rng())
	v := ViewFor(s, "id-ana")
	if v.Rumo == nil || v.Rumo.Votos["j2"] != "ruinas" || v.Rumo.Opcoes[0].Titulo == "" {
		t.Fatalf("view of the vote: %+v", v.Rumo)
	}
	_ = Apply(s, "id-ana", Action{Type: "votar", Rumo: "capital"}, true, rng())
	if s.Fase != FaseCena || C.Capitulos[s.Capitulo].ID != "capital" {
		t.Fatalf("a tie should go the host's way: %s", C.Capitulos[s.Capitulo].ID)
	}

	s = at(t, "cerco")
	s.Flags = []string{"academia_defendida"}
	s.fecharRodada()
	_ = Apply(s, "id-bia", Action{Type: "votar", Rumo: "ruinas"}, false, rng())
	if err := Apply(s, "id-ana", Action{Type: "resolver"}, true, rng()); err != nil {
		t.Fatal(err)
	}
	if C.Capitulos[s.Capitulo].ID != "ruinas" {
		t.Fatalf("the host called the vote: %s", C.Capitulos[s.Capitulo].ID)
	}
}

func TestOnlyOneWayOutOfAChapter(t *testing.T) {
	s := at(t, "santuario")
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "Escolhas."}}, Flags: []string{"coroa_partilhada", "coroa_tomada", "coroa_destruida", "flag_inventada"}})
	if !slices.Equal(s.Flags, []string{"coroa_tomada"}) {
		t.Fatalf("flags: %v (sharing the Crown needs the oath first)", s.Flags)
	}
}

func TestFlagsHaveConsequences(t *testing.T) {
	s := started(t)
	from := len(s.Batidas)
	s.marcar("noite_perdida")
	if s.Relogios["despertar"] != 2 || !said(s, from, "O despertar da Coroa avança: 2 de 8.") {
		t.Fatalf("clock %d", s.Relogios["despertar"])
	}
	s = at(t, "selo")
	s.marcar("lys_aliada")
	if s.Destinos["lys"] != "aliada" {
		t.Fatalf("fates: %v", s.Destinos)
	}
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "Lys aponta Odo."}}, Flags: []string{"lys_acusada"}})
	if s.temFlag("lys_acusada") {
		t.Fatal("accused the Lys the party trusts")
	}
}

func TestAFullClockFires(t *testing.T) {
	s := at(t, "selo")
	s.Relogios["guerra"] = 5
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "Insultos voam."}}, Relogios: []Ajuste{{ID: "guerra", Valor: 3}}})
	if s.Relogios["guerra"] != 6 {
		t.Fatalf("the master moved a clock %d steps at once", s.Relogios["guerra"]-5)
	}
	s.fecharRodada()
	if !s.temFlag("reinos_em_guerra") || C.Capitulos[s.Capitulo].ID != "selo" {
		t.Fatalf("war: %v, chapter %s", s.Flags, C.Capitulos[s.Capitulo].ID)
	}
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "."}}, Relogios: []Ajuste{{ID: "guerra", Valor: -1}}})
	if s.Relogios["guerra"] != 6 {
		t.Fatal("a fired clock moved again")
	}

	s = at(t, "torneio")
	s.Relogios["despertar"] = 8
	from := len(s.Batidas)
	s.fecharRodada()
	if C.Capitulos[s.Capitulo].ID != "santuario" || s.Numero != 4 || !said(s, from, "despertou antes da hora") || !said(s, from, "arrasta vocês") {
		t.Fatalf("the Crown woke but the story is in %s (%d)", C.Capitulos[s.Capitulo].ID, s.Numero)
	}
}

func TestTheMasterMovesTheWorldWithinLimits(t *testing.T) {
	s := started(t)
	s.aplicar(Resposta{
		Batidas:   []Batida{{Tipo: "narracao", Texto: "O mundo gira."}},
		Relogios:  []Ajuste{{ID: "guerra", Valor: 5}, {ID: "relogio_inventado", Valor: 1}},
		Reputacao: []Ajuste{{ID: "brasa", Valor: -3}, {ID: "brasa", Valor: -1}, {ID: "dragoes", Valor: 1}},
		Destinos:  []NovoDestino{{NPC: "lys", Destino: "morta"}, {NPC: "dario", Destino: "aliado"}, {NPC: "maren", Destino: "rainha"}},
	})
	if s.Relogios["guerra"] != 1 || s.Reputacao["brasa"] != -1 || len(s.Relogios) != 1 || len(s.Reputacao) != 1 {
		t.Fatalf("clocks %v, reputation %v", s.Relogios, s.Reputacao)
	}
	if s.Destinos["lys"] != "" || s.Destinos["dario"] != "aliado" || s.Destinos["maren"] != "" {
		t.Fatalf("fates %v (Lys can't die in chapter 1)", s.Destinos)
	}
	s.Numero = 3
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "Lys cai."}}, Destinos: []NovoDestino{{NPC: "lys", Destino: "morta"}}})
	from := len(s.Batidas)
	s.aplicar(Resposta{
		Batidas:  []Batida{{Tipo: "fala", Quem: "lys", Texto: "Voltei!"}, {Tipo: "narracao", Texto: "Silêncio.", Entra: []string{"lys", "maren"}}},
		Destinos: []NovoDestino{{NPC: "lys", Destino: "aliada"}},
	})
	if said(s, from, "Voltei!") || slices.Contains(s.Batidas[len(s.Batidas)-1].Entra, "lys") || s.Destinos["lys"] != "morta" {
		t.Fatal("the dead came back")
	}
	_, usuario := s.prompt()
	if !strings.Contains(usuario, "MORTO(A)") || !strings.Contains(usuario, "A guerra entre os reinos): 1/6") {
		t.Fatalf("the master doesn't see the world: %s", usuario)
	}
}

func TestCharactersGrowBetweenChapters(t *testing.T) {
	s := started(t)
	s.Registro = []Feito{{Alias: "j1", Atributo: "intelecto"}, {Alias: "j1", Atributo: "intelecto"}, {Alias: "j1", Atributo: "forca"}, {Alias: "j2", Texto: "olho"}}
	s.Fichas["id-ana"].Vigor = 2
	s.marcar("selo_visto")
	s.fecharRodada()
	a, b := s.Fichas["id-ana"], s.Fichas["id-bia"]
	if a.Attrs["intelecto"] != 1 || a.Attrs["forca"] != 2 || a.VigorMax != 13 || a.Vigor != 9 {
		t.Fatalf("Kael after chapter 1: %+v", a)
	}
	if b.Attrs["intelecto"] != 1 || b.VigorMax != 9 {
		t.Fatalf("Lis after chapter 1: %+v", b)
	}
	if C.Capitulos[s.Capitulo].ID != "selo" || len(s.Registro) != 0 {
		t.Fatal("the next chapter did not start clean")
	}
	// The rest moves the bars on the beat that tells it.
	cresce := func(s *State, alias string) Batida {
		t.Helper()
		i := slices.IndexFunc(s.Batidas, func(b Batida) bool { return b.Quem == alias && b.Antes != nil })
		if i < 0 {
			t.Fatalf("no beat moves %s's bar", alias)
		}
		return s.Batidas[i]
	}
	if b := cresce(s, "j1"); *b.Antes != (Barra{2, 12}) || b.Texto != "Kael cresce com o que viveu: Intelecto +1, vigor máximo 13. Descansa e recupera 7 de vigor." {
		t.Errorf("Kael's growth: %q, before %+v", b.Texto, *b.Antes)
	}
	if b := cresce(s, "j2"); *b.Antes != (Barra{8, 8}) || !strings.HasSuffix(b.Texto, "recupera 1 de vigor.") {
		t.Errorf("Lis's growth: %q, before %+v", b.Texto, *b.Antes)
	}
	// Nothing left to learn, but the rest still heals, and says so.
	s = started(t)
	s.Fichas["id-bia"].VigorMax, s.Fichas["id-bia"].Vigor = MaxVigor, 3
	s.crescer()
	if b := cresce(s, "j2"); *b.Antes != (Barra{3, MaxVigor}) || b.Texto != "Lis descansa e recupera 8 de vigor." {
		t.Errorf("Lis's rest: %q, before %+v", b.Texto, *b.Antes)
	}
}

// finish ends the finale with these flags (and fates) and tells the ending with the stand-in.
func finish(t *testing.T, flags []string, destinos map[string]string) *State {
	t.Helper()
	withNarrador(t, nil)
	s := at(t, "santuario")
	s.Flags = flags
	maps.Copy(s.Destinos, destinos)
	s.fecharRodada()
	if s.Fase != FaseMestre || s.Trabalho.Chave != ChaveEpilogo {
		t.Fatalf("flags %v did not call for the epilogue: %s", flags, s.Fase)
	}
	runJob(s)
	if s.Fase != FaseFim {
		t.Fatalf("flags %v did not end the campaign", flags)
	}
	return s
}

func TestEachChoiceHasItsEnding(t *testing.T) {
	for flags, want := range map[string]string{
		"coroa_destruida juramento_das_casas":  "A Aliança das Três Casas · Uma paz frágil",
		"coroa_partilhada juramento_das_casas": "Os Três Guardiões · Uma paz frágil",
		"coroa_destruida paz_selada":           "A Luz de Elara · Reinos em paz",
		"coroa_selada reinos_em_guerra":        "O Selo Renovado · Reinos em guerra",
		"coroa_tomada reinos_em_guerra":        "O Novo Soberano",
		"coroa_do_arauto":                      "A Era Dourada do Arauto",
		"derrota":                              "A Noite sem Fim",
	} {
		if got := finish(t, strings.Fields(flags), nil).Final; got != want {
			t.Errorf("%s → %q, want %q", flags, got, want)
		}
	}
	good := finish(t, []string{"coroa_selada"}, map[string]string{"seraphine": "salva", "lys": "aliada", "odo": "preso"})
	dark := finish(t, []string{"coroa_tomada"}, map[string]string{"seraphine": "salva"})
	says := func(s *State, who string) bool { // after the ending's title
		i := slices.IndexFunc(s.Batidas, func(b Batida) bool { return strings.HasPrefix(b.Texto, "Final: ") })
		return i >= 0 && slices.ContainsFunc(s.Batidas[i:], func(b Batida) bool { return b.Quem == who && b.Tipo == "fala" })
	}
	if !says(good, "lys") || !says(good, "seraphine") || !said(good, 0, "cela da capital") {
		t.Error("a hopeful ending is missing the fates earned on the way")
	}
	if says(dark, "seraphine") {
		t.Error("a dark ending got a grace note")
	}
	if !said(good, 0, "Kael passou anos escrevendo") || !said(dark, 0, "Lis passou anos escrevendo") {
		t.Error("a character has no last page")
	}
}

// The Crown's fate, the kingdoms' and the cast's make many different endings.
func TestManyEndings(t *testing.T) {
	titulos := map[string]bool{}
	for _, coroa := range [][]string{{"coroa_destruida", "juramento_das_casas"}, {"coroa_partilhada"}, {"coroa_destruida"}, {"coroa_selada"}, {"coroa_tomada"}, {"coroa_do_arauto"}, {"derrota"}} {
		for _, mundo := range [][]string{nil, {"paz_selada"}, {"reinos_em_guerra"}} {
			s := at(t, "santuario")
			s.Flags = append(slices.Clone(coroa), mundo...)
			e, m := s.desfecho()
			titulos[e.Titulo+"/"+map[bool]string{true: "", false: m.Sub}[e.SemExtras]] = true
		}
	}
	t.Logf("%d endings before the cast's fates and the characters' last pages", len(titulos))
	if len(titulos) < 15 {
		t.Fatalf("only %d endings: %v", len(titulos), titulos)
	}
}

func TestAFallenPartyIsRescuedButLosesTheLastFight(t *testing.T) {
	s := started(t)
	for _, f := range s.Fichas {
		f.Vigor = 0
	}
	s.fecharRodada()
	if s.Fase != FaseCena || s.Fichas["id-ana"].Vigor != 6 || s.Palco.Cenario != "enfermaria" || s.Relogios["despertar"] != 1 {
		t.Fatalf("not rescued: fase %s, vigor %d, %s, clock %d", s.Fase, s.Fichas["id-ana"].Vigor, s.Palco.Cenario, s.Relogios["despertar"])
	}
	celine := slices.IndexFunc(s.Batidas, func(b Batida) bool { return b.Quem == "celine" })
	if celine < 0 {
		t.Fatal("nobody found the party")
	}
	for alias, want := range map[string]string{"j1": "Kael recupera 6 de vigor.", "j2": "Lis recupera 4 de vigor."} {
		i := slices.IndexFunc(s.Batidas, func(b Batida) bool { return b.Quem == alias && b.Antes != nil })
		if i < celine || s.Batidas[i].Texto != want || s.Batidas[i].Antes.Vigor != 0 {
			t.Errorf("%s's bar comes back without a word after Celine's: %+v", alias, s.Batidas[max(i, 0)])
		}
	}
	withNarrador(t, nil)
	s = at(t, "santuario")
	for _, f := range s.Fichas {
		f.Vigor = 0
	}
	s.fecharRodada()
	runJob(s)
	if s.Final != "A Noite sem Fim" {
		t.Fatalf("falling in the finale ended as %q", s.Final)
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

// The game master wakes the Crown one step a chapter at most: a language model tends to push
// it every round. The story's own consequences still move it.
func TestTheMasterWakesTheCrownOnceAChapter(t *testing.T) {
	s := started(t)
	sobe := Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "O selo pulsa."}},
		Relogios: []Ajuste{{ID: "despertar", Valor: 1}, {ID: "guerra", Valor: 1}}}
	if sistema, usuario := s.prompt(); !strings.Contains(sistema+usuario, "no máximo 1 vez por capítulo") {
		t.Error("the master isn't told how far the Crown may wake")
	}
	s.aplicar(sobe)
	s.aplicar(sobe)
	if s.Relogios["despertar"] != 1 || s.Relogios["guerra"] != 2 {
		t.Fatalf("after two rounds: %v", s.Relogios)
	}
	if _, usuario := s.prompt(); !strings.Contains(usuario, "agora só recua") {
		t.Error("the master isn't told the Crown is done for this chapter")
	}
	s.aplicar(Resposta{Batidas: sobe.Batidas, Relogios: []Ajuste{{ID: "despertar", Valor: -1}}})
	s.aplicar(sobe)
	if s.Relogios["despertar"] != 0 {
		t.Fatalf("pushing the Crown back gave the master another step: %v", s.Relogios)
	}
	s.efeito("relogio:despertar+2")
	if s.Relogios["despertar"] != 2 {
		t.Fatalf("a consequence of the story was held back: %v", s.Relogios)
	}
	s.comecarCapitulo(C.capitulo("selo"))
	s.aplicar(sobe)
	if s.Relogios["despertar"] != 3 {
		t.Fatalf("a new chapter didn't let the Crown wake again: %v", s.Relogios)
	}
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
	 "relogios":[{"id":"guerra","valor":1,"motivo":"a briga correu a academia"}],
	 "resumo":"Kael forçou a estante; Odo se assustou.","gancho":"O que vocês fazem agora?","sugestoes":["Acalmar o Odo","Olhar as runas","Chamar a Maren","Fugir"]}` + "\n```"
	n := &fakeNarrador{answers: []string{answer}}
	s := roundWith(t, n)
	before := len(s.Batidas)
	runJob(s)
	if s.Fase != FaseCena || s.Rodada != 2 {
		t.Fatalf("fase %s rodada %d", s.Fase, s.Rodada)
	}
	novas := s.Batidas[before:]
	// The party never met Odo: the server introduces him before his first line.
	if novas[0].Texto != C.NPCs["odo"].Apresentacao || !slices.Equal(novas[0].Entra, []string{"odo"}) {
		t.Errorf("Odo speaks before he is introduced: %+v", novas[0])
	}
	if novas[1].Quem != "odo" || novas[1].Estado != "surpreso" || slices.Contains(novas[1].Entra, "rei_inventado") {
		t.Errorf("Odo's line: %+v", novas[1])
	}
	if novas[2].Tipo != "narracao" || novas[2].Quem != "" {
		t.Errorf("unknown speaker kept: %+v", novas[2])
	}
	if novas[3].Cenario != "" || novas[3].Cena != "" || novas[3].Efeito != "tremer" {
		t.Errorf("made-up place or a cutscene kept: %+v", novas[3])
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
	if !s.temFlag("ouviu_o_som") || s.temFlag("coroa_destruida") || s.Relogios["guerra"] != 1 {
		t.Errorf("flags: %v, clocks %v", s.Flags, s.Relogios)
	}
	if len(s.Sugestoes) != 3 || s.Gancho != "O que vocês fazem agora?" || s.Reserva {
		t.Errorf("hook %q, ideas %v, reserva %v", s.Gancho, s.Sugestoes, s.Reserva)
	}
	// The prompt names players by alias, carries this round's dice and the table's rules.
	if strings.Contains(n.usuario, "id-ana") || !strings.Contains(n.usuario, "j1 (Kael)") || !strings.Contains(n.usuario, "testou Força") {
		t.Errorf("prompt: %s", n.usuario)
	}
	if !strings.Contains(n.sistema, "movimento de mestre") || !strings.Contains(n.usuario, "OUTROS LUGARES") {
		t.Errorf("system prompt: %s", n.sistema)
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

func TestTheMasterWritesTheLastPages(t *testing.T) {
	n := &fakeNarrador{answers: []string{`{"batidas":[{"tipo":"narracao","texto":"Kael virou bibliotecário, para espanto geral."},{"tipo":"fala","quem":"maren","estado":"sorriso","texto":"Eu sabia."}],"resumo":"","gancho":""}`}}
	withNarrador(t, n)
	s := at(t, "santuario")
	s.Flags = []string{"coroa_selada"}
	s.Destinos["odo"] = "preso"
	s.fecharRodada()
	runJob(s)
	if s.Fase != FaseFim || s.Reserva || !said(s, 0, "Kael virou bibliotecário") || !said(s, 0, "cela da capital") {
		t.Fatalf("ending: %q, reserva %v", s.Final, s.Reserva)
	}
	if !strings.Contains(n.usuario, "O FINAL: O Selo Renovado") || !strings.Contains(n.usuario, "motivação: Descobrir a verdade") || !strings.Contains(n.usuario, "odo (Mestre Odo): preso") {
		t.Fatalf("epilogue prompt: %s", n.usuario)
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
	s.Relogios["guerra"] = 2
	s.Reputacao["povo"] = -1
	s.Destinos["lys"] = "aliada"
	v = ViewFor(s, "id-bia")
	b, _ = json.Marshal(v)
	if len(v.Mundo.Relogios) != len(C.Relogios) || v.Mundo.Reputacao["povo"] != -1 || strings.Contains(string(b), "aliada") || v.Capitulo != 0 {
		t.Fatalf("world view: %+v", v.Mundo)
	}
}

// ---- the hour ----

// The hour picks the picture: a place shows its day or its night version, and whoever is on
// stage stays when only the hour turns, or when the same place is named again.
func TestTheHourPicksThePicture(t *testing.T) {
	s := started(t)
	if s.Palco.Hora != "noite" || s.Palco.Cenario != "dormitorio_noite" {
		t.Fatalf("after the first opening: %+v", s.Palco)
	}
	ultima := func() Batida { return s.Batidas[len(s.Batidas)-1] }
	s.add(Batida{Tipo: "narracao", Hora: "dia", Texto: "Amanhece."})
	if s.Palco.Hora != "dia" || s.Palco.Cenario != "dormitorio" || ultima().Cenario != "dormitorio" {
		t.Fatalf("dawn in the dormitory: beat %+v, stage %+v", ultima(), s.Palco)
	}
	s.add(Batida{Tipo: "narracao", Cenario: "salao_baile", Texto: "O salão de baile."})
	s.add(Batida{Tipo: "narracao", Hora: "noite", Texto: "Anoitece."})
	s.add(Batida{Tipo: "narracao", Hora: "dia", Texto: "Amanhece."})
	if s.Palco.Hora != "dia" || s.Palco.Cenario != "salao_baile" || ultima().Cenario != "" {
		t.Fatalf("a place drawn only at night changed by day: %+v", s.Palco)
	}
	s.add(Batida{Tipo: "narracao", Cenario: "refeitorio", Entra: []string{"maren", "dario"}, Texto: "O refeitório."})
	if s.Palco.Cenario != "refeitorio" {
		t.Fatalf("by day: %+v", s.Palco)
	}
	s.add(Batida{Tipo: "narracao", Hora: "noite", Texto: "Anoitece."})
	if ultima().Cenario != "refeitorio_noite" || s.Palco.Cenario != "refeitorio_noite" || !s.presente("maren") || !s.presente("dario") {
		t.Fatalf("dusk in the same place: beat %+v, stage %+v", ultima(), s.Palco)
	}
	s.add(Batida{Tipo: "fala", Quem: "maren", Cenario: "refeitorio", Texto: "Ainda aqui?"})
	if ultima().Cenario != "refeitorio_noite" || !s.presente("dario") {
		t.Fatalf("the same place again: beat %+v, stage %+v", ultima(), s.Palco)
	}
	s.add(Batida{Tipo: "narracao", Hora: "dia", Texto: "Amanhece de novo."})
	s.add(Batida{Tipo: "narracao", Cenario: "biblioteca_noite", Texto: "A biblioteca."})
	if ultima().Cenario != "biblioteca" || s.Palco.Cenario != "biblioteca" || len(s.Palco.Presentes) != 0 {
		t.Fatalf("the night library by day: beat %+v, stage %+v", ultima(), s.Palco)
	}
	// Dusk behind a cutscene: the place's picture turns once it shows again.
	s.add(Batida{Tipo: "narracao", Cena: "cg_coroa", Hora: "noite", Texto: "Os sinos tocam sozinhos."})
	s.add(Batida{Tipo: "narracao", Texto: "Ninguém sabe por quê."})
	if s.Palco.Cena != "cg_coroa" || s.Palco.Cenario != "biblioteca" {
		t.Fatalf("the cutscene was cut: %+v", s.Palco)
	}
	s.conhecer("odo") // met before: a newcomer's introduction brings the place back itself
	s.add(Batida{Tipo: "fala", Quem: "odo", Texto: "Saiam daqui!"})
	if ultima().Cenario != "biblioteca_noite" || s.Palco.Cena != "" || s.Palco.Cenario != "biblioteca_noite" || !s.presente("odo") {
		t.Fatalf("after the cutscene: beat %+v, stage %+v", ultima(), s.Palco)
	}
	// A match saved before the stage kept the hour guesses it from the picture.
	for cenario, hora := range map[string]string{"biblioteca_noite": "noite", "dormitorio_noite": "noite", "observatorio_noite": "noite", "salao_baile": "noite", "ceu_noite": "noite", "refeitorio": "dia", "salao_principal": "dia"} {
		if got := (&State{Palco: Palco{Cenario: cenario}}).hora(); got != hora {
			t.Errorf("a saved match in %s: %s", cenario, got)
		}
	}
}

// A model that forgets "hora", or marks it only on a beat that never plays, still turns it
// when its narration tells the day breaking or the night falling. A mere mention of a time
// never does ("de manhã", "madrugada", "meia-noite"), nor a time inside a sentence that may
// point elsewhere ("promete voltar ao amanhecer"), nor anyone's quoted words.
func TestTheMastersNarrationTurnsTheHour(t *testing.T) {
	for hora, textos := range map[string][]string{
		"dia": {
			"Amanhece.",
			"Ao amanhecer, os sinos tocam.",
			"A manhã chega fria ao refeitório.",
			"O dia nasce sobre Vel Aster.",
			"Ao raiar do dia, Kael já está de pé.",
			"Kael dorme pouco. Na manhã seguinte, o pátio está vazio.",
			"A noite passa sem mais interrupções. Os primeiros raios de sol dourado cortam as janelas.",
			`Odo resmunga: "Saiam." Ao amanhecer, ninguém fala do assunto.`,
		},
		"noite": {
			"Naquela noite, perto da meia-noite, um som grave atravessa as paredes de pedra.",
			"O sol se põe atrás das torres.",
			"Ao anoitecer, os portões se fecham.",
			"Ao amanhecer, partem. Horas depois, cai a noite.",
		},
		"": {
			"O cheiro de pergaminho velho enche a sala.",
			"Amanhã eu continuo.",
			"O sol da manhã banha os arcos de pedra, mas ninguém fala do som da madrugada.",
			"Odo manda Kael voltar para a cama e só aparecer de manhã.",
			"Kael atravessa os pátios desertos de manhã e empurra a porta.",
			"Mestre Odo avisa que a biblioteca só reabre pela manhã.",
			"Até o amanhecer, ninguém sai do dormitório.",
			"Ainda faltam horas para o amanhecer.",
			"Pouco antes do amanhecer, cavaleiros saem a galope.",
			"Lys promete voltar ao amanhecer.",
			"Lys promete encontrá-los amanhã de manhã.",
			"Um novo dia trará respostas.",
			"No refeitório, Maren lembra que o toque de recolher é à meia-noite.",
			"O cansaço da madrugada em claro pesa nos olhos.",
			"Kael ainda pensa no som que ouviu naquela noite.",
			`Kael: "Pergunto aos mercadores quem viu os cavaleiros saindo de madrugada. Ao amanhecer, sigo".`,
			"Odo grita “Anoitece cedo aqui!” e bate a porta.",
		},
	} {
		for _, texto := range textos {
			if got := horaDoTexto(texto); got != hora {
				t.Errorf("%q: hour %q, want %q", texto, got, hora)
			}
		}
	}
	// A beat keeps an hour it marks; a made-up one is dropped. The guess is the answer's.
	s := started(t)
	for _, c := range []struct {
		b    Batida
		hora string
	}{
		{Batida{Tipo: "narracao", Hora: "noite", Texto: "Uma coruja pia."}, "noite"},
		{Batida{Tipo: "fala", Quem: "maren", Hora: "dia", Texto: "Bom dia."}, "dia"},
		{Batida{Tipo: "narracao", Hora: "tarde", Texto: "Uma coruja pia."}, ""},
		{Batida{Tipo: "narracao", Texto: "Amanhece."}, ""},
	} {
		if b, ok := s.limpar(c.b); !ok || b.Hora != c.hora {
			t.Errorf("%q: hour %q, want %q", c.b.Texto, b.Hora, c.hora)
		}
	}
	bs := []Batida{{Tipo: "fala", Quem: "maren", Texto: "Amanhece."}, {Tipo: "narracao", Hora: "tarde", Texto: "Amanhece."}}
	if s.adivinharHora(bs); bs[0].Hora != "" || bs[1].Hora != "dia" {
		t.Errorf("guessed: %+v", bs)
	}
	bs = []Batida{{Tipo: "narracao", Texto: "Ao anoitecer, tudo para."}, {Tipo: "narracao", Hora: "dia", Texto: "Uma coruja pia."}}
	if s.adivinharHora(bs); bs[0].Hora != "" {
		t.Errorf("an answer that marks the hour was guessed: %+v", bs)
	}
	// An hour marked only on a beat that never plays doesn't count: a line put in a player's
	// mouth, or an empty one.
	for _, solta := range []Batida{
		{Tipo: "fala", Quem: "j1", Hora: "dia", Texto: "Bom dia, mundo! Hoje eu descubro tudo."},
		{Tipo: "narracao", Hora: "noite", Texto: "   "},
	} {
		bs = []Batida{{Tipo: "narracao", Texto: "Kael deita e fecha os olhos."}, solta,
			{Tipo: "narracao", Texto: "A noite passa. Os primeiros raios de sol entram pela janela redonda do dormitório."}}
		if s.adivinharHora(bs); bs[2].Hora != "dia" {
			t.Errorf("an hour on a dropped beat hid the dawn: %+v", bs)
		}
	}
	// Nor one past the round's cap, which aplicar cuts.
	_, cabem := s.batidasDaRodada()
	bs = []Batida{{Tipo: "narracao", Texto: "A noite passa. Os primeiros raios de sol entram pela janela redonda do dormitório."}}
	for len(bs) < cabem {
		bs = append(bs, Batida{Tipo: "narracao", Texto: "Kael se espreguiça."})
	}
	bs = append(bs, Batida{Tipo: "narracao", Hora: "noite", Texto: "Uma coruja pia."})
	if s.adivinharHora(bs); bs[0].Hora != "dia" {
		t.Errorf("an hour on a beat past the cap hid the dawn: %+v", bs[0])
	}
	s.add(Batida{Tipo: "narracao", Texto: "Ao amanhecer, tudo muda."})
	if s.Palco.Hora != "noite" {
		t.Fatal("a scripted beat's words turned the hour")
	}
}

// An answer that marks the hour is taken as it is: a mention of another time later in it
// never undoes the model's own call.
func TestTheMastersOwnHourStands(t *testing.T) {
	s := roundWith(t, &fakeNarrador{answers: []string{`{"batidas":[
		{"tipo":"narracao","hora":"dia","cenario":"refeitorio","texto":"Os primeiros raios de sol entram no refeitório."},
		{"tipo":"narracao","texto":"O sol da manhã banha os arcos de pedra, mas ninguém fala do som da madrugada."},
		{"tipo":"narracao","texto":"Naquela noite, conta Maren, alguém andou pela biblioteca."}],
	 "resumo":"r","gancho":"g"}`}})
	runJob(s)
	if s.Palco.Hora != "dia" || s.Palco.Cenario != "refeitorio" {
		t.Fatalf("a mention undid the master's dawn: %+v", s.Palco)
	}
}

// At night, a model's narration that only mentions the morning, or quotes a player who does,
// leaves the night picture on.
func TestAMentionOfTheMorningKeepsTheNight(t *testing.T) {
	s := roundWith(t, &fakeNarrador{answers: []string{`{"batidas":[
		{"tipo":"narracao","cenario":"biblioteca","texto":"Odo manda Kael voltar para a cama e só aparecer de manhã."},
		{"tipo":"narracao","texto":"Kael responde: \"Amanhece daqui a pouco. Eu volto.\""},
		{"tipo":"narracao","texto":"No caminho, Lis lembra que o toque de recolher é à meia-noite e que um novo dia trará respostas."}],
	 "resumo":"r","gancho":"g"}`}})
	runJob(s)
	if s.Palco.Hora != "noite" || s.Palco.Cenario != "biblioteca_noite" {
		t.Fatalf("a mention turned the hour: %+v", s.Palco)
	}
}

// The stand-in quotes what the players wrote, and their words never turn the hour: not even
// when their own quotation marks leave a dawn outside the quote.
func TestThePlayersWordsNeverTurnTheHour(t *testing.T) {
	withNarrador(t, nil)
	s := started(t)
	_ = Apply(s, "id-ana", Action{Type: "agir", Texto: `Grito "amanhece!" pela janela`}, true, rng())
	_ = Apply(s, "id-bia", Action{Type: "agir", Texto: "Pergunto quem saiu de madrugada e digo que volto ao amanhecer"}, false, rng())
	from := len(s.Batidas)
	runJob(s)
	i := slices.IndexFunc(s.Batidas[from:], func(b Batida) bool { return strings.Contains(b.Texto, "amanhece!") })
	if !s.Reserva || i < 0 || horaDoTexto(s.Batidas[from+i].Texto) != "dia" {
		t.Fatalf("not the stand-in round this test needs: %+v", s.Batidas[from:])
	}
	if s.Palco.Hora != "noite" || s.Palco.Cenario != C.figura("dormitorio", "noite") || slices.ContainsFunc(s.Batidas[from:], func(b Batida) bool { return b.Hora != "" }) {
		t.Fatalf("the players' words turned the hour: %+v", s.Palco)
	}
}

// Rounds 5 and 6 of a real match (beats 32 to 39), as the master told them, without "hora":
// morning came in the narration, the master kept naming the night library, and wrote lines
// for the player. The pictures follow the hour anyway.
func TestARealMorningShowsTheDayPictures(t *testing.T) {
	n := &fakeNarrador{answers: []string{
		`{"batidas":[
			{"tipo":"narracao","texto":"O silêncio do dormitório acolhe o cansaço de Kael, que deixa o corpo afundar no colchão duro enquanto a respiração aos poucos se acalma.","cenario":"dormitorio","clima":"calma","entra":["j1"]},
			{"tipo":"narracao","texto":"Lá fora, o vento uiva fraco contra os pinheiros do penhasco, trazendo o eco distante de uma batida metálica que parece vir das profundezas da terra.","cenario":"dormitorio","clima":"misterio","efeito":"gelo"},
			{"tipo":"fala","quem":"j1","estado":"triste","texto":"Preciso estar inteiro se quiser descobrir o que Odo esconde naquela biblioteca... Amanhã eu continuo.","cenario":"dormitorio","clima":"calma"},
			{"tipo":"narracao","texto":"A noite passa sem mais interrupções mágicas. Os primeiros raios de sol dourado cortam as janelas em ogiva de Vel Aster, anunciando o início de um novo dia na academia.","cenario":"refeitorio","clima":"calma","entra":["j1"]}],
		 "mudancas":[{"tipo":"vigor","alvo":"j1","valor":2}],
		 "resumo":"r","gancho":"g"}`,
		`{"batidas":[
			{"tipo":"narracao","texto":"O sol da manhã banha os arcos de pedra de Vel Aster com uma luz fria. O refeitório zune com o falatório dos alunos das três casas.","cenario":"refeitorio","clima":"calma"},
			{"tipo":"fala","quem":"j1","estado":"determinado","texto":"Vou direto à biblioteca agora que o sol está alto e o lugar deve estar vazio. Quero ver o que Odo esconde naquela estante."},
			{"tipo":"narracao","texto":"Kael atravessa os pátios desertos de manhã e empurra a pesada porta de carvalho da biblioteca. O cheiro de pergaminho velho e cera de abelha preenche o ar.","cenario":"biblioteca_noite","clima":"misterio","entra":["odo"]}],
		 "resumo":"r","gancho":"g"}`}}
	s := roundWith(t, n)
	from := len(s.Batidas)
	runJob(s)
	cenario := func(texto string) string {
		i := slices.IndexFunc(s.Batidas[from:], func(b Batida) bool { return strings.Contains(b.Texto, texto) })
		if i < 0 {
			t.Fatalf("%q was not told: %+v", texto, s.Batidas[from:])
		}
		return s.Batidas[from+i].Cenario
	}
	noite := C.figura("dormitorio", "noite")
	if cenario("O silêncio do dormitório") != noite || cenario("Lá fora, o vento") != noite || cenario("Os primeiros raios de sol") != "refeitorio" ||
		said(s, from, "Amanhã eu continuo") || s.Palco.Hora != "dia" || s.Palco.Cenario != "refeitorio" {
		t.Fatalf("after dawn: %+v", s.Palco)
	}
	_ = Apply(s, "id-ana", Action{Type: "agir", Texto: "Vou à biblioteca"}, true, rng())
	_ = Apply(s, "id-bia", Action{Type: "passar"}, false, rng())
	from = len(s.Batidas)
	runJob(s)
	if cenario("O sol da manhã") != "refeitorio" || cenario("porta de carvalho") != "biblioteca" || said(s, from, "Vou direto à biblioteca") ||
		s.Palco.Hora != "dia" || s.Palco.Cenario != "biblioteca" {
		t.Fatalf("the library in the morning: %+v", s.Palco)
	}
	if _, usuario := s.prompt(); !strings.Contains(usuario, "EM CENA AGORA: cenário biblioteca, de dia;") {
		t.Errorf("prompt: %s", usuario)
	}
}

// A match saved before the stage kept the hour reads it from the story before the picture:
// the latest narration that turned it, or the hour the latest chapter's opening set.
func TestASavedMatchReadsTheHourFromTheStory(t *testing.T) {
	titulo := func(n, id string) Batida {
		return Batida{Tipo: "capitulo", Texto: "Capítulo " + n + ": " + C.Capitulos[C.capitulo(id)].Titulo}
	}
	narra := func(texto string) Batida { return Batida{Tipo: "narracao", Texto: texto} }
	// A real match, saved in the morning library it kept calling biblioteca_noite.
	manha := []Batida{titulo("1", "chegada"),
		narra("Naquela noite, perto da meia-noite, um som grave atravessa as paredes de pedra."),
		narra("A noite passa sem mais interrupções mágicas. Os primeiros raios de sol dourado cortam as janelas em ogiva de Vel Aster."),
		narra("O sol da manhã banha os arcos de pedra de Vel Aster com uma luz fria."),
		{Tipo: "fala", Quem: "j1", Texto: "Amanhã eu continuo. Hoje à noite, não."},
		narra("Kael atravessa os pátios desertos de manhã e empurra a pesada porta de carvalho da biblioteca."),
	}
	for _, c := range []struct {
		nome    string
		batidas []Batida
		cenario string
		hora    string
	}{
		{"the latest narration that turned the hour", manha, "biblioteca_noite", "dia"},
		{"an opening that names no hour keeps the one before", append(slices.Clone(manha), titulo("2", "selo"), narra("Hoje Mestre Odo chegou primeiro à biblioteca.")), "biblioteca_noite", "dia"},
		{"an opening that names it", append(slices.Clone(manha), narra("Naquela noite, as runas se acendem."), titulo("2", "roubo")), "biblioteca_noite", "dia"},
		{"a mention of the morning", []Batida{narra("Odo manda Kael voltar para a cama e só aparecer de manhã.")}, "biblioteca_noite", "noite"},
		{"a story that never told it", []Batida{narra("A estante range.")}, "refeitorio", "dia"},
	} {
		s := &State{Palco: Palco{Cenario: c.cenario}, Batidas: c.batidas}
		if got := s.hora(); got != c.hora {
			t.Errorf("%s: %s, want %s", c.nome, got, c.hora)
		}
	}
}

// salva is a match as the database gives it back.
type salva struct{ id, state string }

func (r salva) QueryRow(context.Context, string, ...any) pgx.Row { return r }
func (r salva) Scan(dest ...any) error {
	*dest[0].(*string), *dest[1].(*[]byte) = r.id, []byte(r.state)
	return nil
}

// A match saved before the stage kept the hour, paused in chapter 1 at night in the dormitory.
// Back then "dormitorio" and "corredor" named those places' only pictures, the night ones; now
// they name the day ones. It reopens on the night it showed, and no other place changes.
func TestASavedMatchReopensOnTheNightItShowed(t *testing.T) {
	const antes = `{"fase":"cena","seq":7,"rodada":1,"capitulo":0,"numero":1,"rodadas_no_capitulo":1,
		"jogadores":["id-ana"],
		"fichas":{"id-ana":{"nome":"Kael","casa":"brasa","classe":"espadachim","retrato":"aluno_brasa","motivacao":"verdade",
			"attrs":{"forca":2,"agilidade":1,"intelecto":0,"presenca":0,"arcano":0},"vigor":10,"vigor_max":10,"itens":[]}},
		"intencoes":{},"flags":[],"afinidade":{},"relogios":{},"disparados":[],"reputacao":{},"destinos":{},"registro":[],
		"palco":{"cenario":"dormitorio","clima":"misterio","presentes":[]},
		"batidas":[
			{"seq":1,"tipo":"capitulo","texto":"Capítulo 1: A chegada"},
			{"seq":2,"tipo":"narracao","cena":"cg_chegada","clima":"calma","texto":"Ao amanhecer, a carroça para diante dos portões de Vel Aster."},
			{"seq":3,"tipo":"narracao","cenario":"salao_principal","texto":"No Salão Principal, três estandartes pendem do teto."},
			{"seq":4,"tipo":"narracao","cenario":"dormitorio","clima":"misterio","texto":"Naquela noite, perto da meia-noite, um som grave atravessa as paredes de pedra."},
			{"seq":5,"rodada":1,"tipo":"narracao","cenario":"corredor","texto":"Kael segue o som pelo corredor das armaduras."},
			{"seq":6,"rodada":1,"tipo":"narracao","cenario":"biblioteca_noite","texto":"A porta da biblioteca está trancada."},
			{"seq":7,"rodada":1,"tipo":"narracao","cenario":"dormitorio","texto":"Kael volta para a cama, sem sono."}],
		"resumos":[],"gancho":"O som vem da biblioteca.","sugestoes":[],"reserva":false}`
	m, err := load(context.Background(), salva{"m1", antes}, "sala", false)
	if err != nil {
		t.Fatal(err)
	}
	s := &m.state
	cenarios := func() []string {
		var out []string
		for _, b := range ViewFor(s, "id-ana").Batidas {
			out = append(out, b.Cenario)
		}
		return out
	}
	want := []string{"", "", "salao_principal", "dormitorio_noite", "corredor_noite", "biblioteca_noite", "dormitorio_noite"}
	if v := ViewFor(s, "id-ana"); v.Palco.Cenario != "dormitorio_noite" || !slices.Equal(cenarios(), want) || s.hora() != "noite" {
		t.Fatalf("stage %+v, beats %q, hour %s", v.Palco, cenarios(), s.hora())
	}
	if s.antesDaHora(); s.Palco.Cenario != "dormitorio_noite" || !slices.Equal(cenarios(), want) {
		t.Fatalf("again: stage %+v, beats %q", s.Palco, cenarios())
	}
	// The next beat keeps the hour, and from then on the pictures are named by it.
	s.add(Batida{Tipo: "narracao", Hora: "dia", Texto: "Amanhece."})
	if s.antesDaHora(); s.Palco.Cenario != "dormitorio" || s.Batidas[len(s.Batidas)-1].Cenario != "dormitorio" {
		t.Fatalf("dawn: %+v", s.Palco)
	}
	// Every place that was drawn only at night then and has a day picture now keeps its night
	// one; the places still drawn only at night keep the id that names their one picture.
	s = &State{Palco: Palco{Cenario: "acampamento"}, Batidas: []Batida{{Cenario: "taverna"}, {Cenario: "cemiterio"}, {Cenario: "observatorio"}, {Cenario: "salao_baile"}}}
	if s.antesDaHora(); s.Palco.Cenario != "acampamento_noite" || s.Batidas[0].Cenario != "taverna_noite" || s.Batidas[1].Cenario != "cemiterio_noite" || s.Batidas[2].Cenario != "observatorio_noite" || s.Batidas[3].Cenario != "salao_baile" || s.hora() != "noite" {
		t.Fatalf("a place drawn only at night before: %+v", s)
	}
	for _, c := range noiteAntes {
		if !slices.Contains(C.Noite, c) {
			t.Errorf("%s is in noiteAntes but has no night picture of its own", c)
		}
	}
}

// A night the party slept through ends in the dormitory, at night, even when the round's
// narration already showed the morning somewhere else.
func TestALostNightEndsInTheDormitory(t *testing.T) {
	s := started(t)
	s.add(Batida{Tipo: "narracao", Hora: "dia", Cenario: "refeitorio", Texto: "Amanhece."})
	s.Flags = []string{"noite_perdida"}
	from := len(s.Batidas)
	s.fecharRodada()
	f, _ := C.Capitulos[0].flag("noite_perdida")
	i := slices.IndexFunc(s.Batidas[from:], func(b Batida) bool { return b.Texto == f.Fecho[0].Texto })
	if i < 0 || s.Batidas[from+i].Cenario != C.figura("dormitorio", "noite") || s.Batidas[from+i].Hora != "noite" {
		t.Fatalf("the lost night: %+v", s.Batidas[from:])
	}
}

// Chapter 1's night ends in the dormitory, so the likeliest dawn in the game comes there, told
// by a master that doesn't move the party nor say "hora": the room turns to its day picture,
// and so does the corridor outside.
func TestDawnInTheDormitoryShowsItByDay(t *testing.T) {
	n := &fakeNarrador{answers: []string{`{"batidas":[
		{"tipo":"narracao","texto":"Kael desiste da estante e volta para a cama.","cenario":"dormitorio"},
		{"tipo":"narracao","texto":"A noite passa em silêncio. Os primeiros raios de sol entram pela janela redonda do dormitório."},
		{"tipo":"narracao","texto":"Lá fora, o corredor das armaduras.","cenario":"corredor"}],
	 "resumo":"r","gancho":"g"}`}}
	s := roundWith(t, n)
	runJob(s)
	cenario := func(texto string) string {
		i := slices.IndexFunc(s.Batidas, func(b Batida) bool { return strings.Contains(b.Texto, texto) })
		if i < 0 {
			t.Fatalf("no beat says %q", texto)
		}
		return s.Batidas[i].Cenario
	}
	if a, b, c := cenario("volta para a cama"), cenario("primeiros raios"), cenario("corredor das armaduras"); a != "dormitorio_noite" || b != "dormitorio" || c != "corredor" || s.Palco.Hora != "dia" {
		t.Fatalf("pictures %q, %q, %q; stage %+v", a, b, c, s.Palco)
	}
	s.add(Batida{Tipo: "narracao", Hora: "noite", Texto: "Anoitece."})
	if s.Palco.Cenario != "corredor_noite" {
		t.Fatalf("the corridor at night: %+v", s.Palco)
	}
}

// A chapter whose opening tells a morning shows every place it lists by day: a morning told in
// a place drawn only at night, a tavern at noon or a camp at dawn, would play over its moonlit
// picture.
func TestADaytimeChapterHasEveryPlaceByDay(t *testing.T) {
	for _, k := range C.Capitulos {
		aberturas := [][]Batida{k.Abertura}
		for _, v := range k.Aberturas {
			aberturas = append(aberturas, v.Batidas)
		}
		// A chapter can be played by day when an opening sets the day, or sets no hour at all
		// and so keeps the one the last chapter ended in.
		if !slices.ContainsFunc(aberturas, func(a []Batida) bool {
			i := slices.IndexFunc(a, func(b Batida) bool { return b.Hora != "" })
			return i < 0 || a[i].Hora == "dia"
		}) {
			continue
		}
		for _, c := range k.Cenarios {
			// The night sky is night by name: nobody goes there by day.
			if slices.Contains(C.SoNoite, c) && !strings.HasSuffix(c, "_noite") {
				t.Errorf("%s opens by day, but %s is drawn only at night", k.ID, c)
			}
		}
	}
}

// A chapter that doesn't say the hour opens in the one the last chapter ended in.
func TestTheNextChapterKeepsTheHour(t *testing.T) {
	for hora, cenario := range map[string]string{"dia": "biblioteca", "noite": "biblioteca_noite"} {
		s := started(t)
		s.add(Batida{Tipo: "narracao", Hora: hora, Texto: "O tempo passa."})
		s.comecarCapitulo(C.capitulo("selo"))
		if s.Palco.Cenario != cenario || s.Palco.Hora != hora {
			t.Errorf("chapter 2 after a chapter that ended by %s: %+v", hora, s.Palco)
		}
	}
}

// The master reads places by id and the hour in words; which picture shows is the server's call.
func TestTheMasterReadsTheHour(t *testing.T) {
	s := started(t)
	_, usuario := s.prompt()
	if !strings.Contains(usuario, "EM CENA AGORA: cenário dormitorio, de noite;") || !strings.Contains(usuario, "salao_baile (só de noite)") {
		t.Errorf("prompt: %s", usuario)
	}
	for _, id := range C.Noite {
		if strings.Contains(usuario, id+"_noite") {
			t.Errorf("the prompt lists the picture %s_noite", id)
		}
		if strings.Contains(usuario, id+" (só de noite)") {
			t.Errorf("the prompt keeps the master away from %s by day, which has its day picture", id)
		}
	}
	s.add(Batida{Tipo: "narracao", Hora: "dia", Cenario: "biblioteca", Texto: "Amanhece."})
	if _, usuario := s.prompt(); !strings.Contains(usuario, "EM CENA AGORA: cenário biblioteca, de dia;") {
		t.Errorf("prompt by day: %s", usuario)
	}
}

// The stand-in never knows the hour, so its lines never name one.
func TestTheStandInNamesNoHour(t *testing.T) {
	s := started(t)
	for seed := range uint64(100) {
		for _, b := range s.reserva(rand.New(rand.NewPCG(seed, 1))).Batidas {
			if strings.Contains(b.Texto, "noite") {
				t.Fatalf("the stand-in says %q", b.Texto)
			}
		}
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
	for _, secret := range []string{"Odo, o bibliotecário", "selo vivo", "Juramento", "enfraquece o selo", "passou anos escrevendo",
		`"resumo"`, `"segredos"`, `"personalidade"`, `"papel"`, `"epilogos"`, `"destinos"`, `"rumos"`, `"ao_encher"`, `"capitulos"`,
		`"apresentacao"`, `"fecho"`} {
		if bytes.Contains(got, []byte(secret)) {
			t.Errorf("the public campaign leaks %q", secret)
		}
	}
}

// Every condition and consequence in the campaign names something that exists.
func TestTheMapHoldsTogether(t *testing.T) {
	flags := map[string]bool{}
	for _, k := range C.Capitulos {
		for _, f := range k.Flags {
			flags[f.ID] = true
		}
	}
	for _, r := range C.Relogios {
		flags[r.AoEncher.Flag] = true
	}
	known := func(where, c string) {
		c = strings.TrimPrefix(c, "!")
		kind, expr, ok := strings.Cut(c, ":")
		switch {
		case !ok:
			if !flags[c] {
				t.Errorf("%s: unknown flag %q", where, c)
			}
		case kind == "destino":
			npc, d, _ := strings.Cut(expr, "=")
			if _, ok := C.NPCs[npc].destino(d); !ok {
				t.Errorf("%s: unknown fate %q", where, c)
			}
		case kind == "relogio" || kind == "reputacao":
			id := expr[:strings.IndexAny(expr, "<>=+-")]
			_, okR := C.relogio(id)
			_, okF := C.faccao(id)
			if (kind == "relogio" && !okR) || (kind == "reputacao" && !okF) {
				t.Errorf("%s: unknown %s %q", where, kind, id)
			}
		default:
			t.Errorf("%s: unknown condition %q", where, c)
		}
	}
	if C.Capitulos[0].ID != "chegada" {
		t.Fatal("the campaign must start at the arrival")
	}
	finais := 0
	alcancados := map[string]bool{"chegada": true}
	for _, r := range C.Relogios {
		if r.AoEncher.Capitulo != "" {
			alcancados[r.AoEncher.Capitulo] = true
		}
		for _, b := range r.AoEncher.Batidas {
			for _, c := range b.Se {
				known(r.ID, c)
			}
		}
	}
	for _, k := range C.Capitulos {
		if k.Final {
			finais++
		}
		if !slices.ContainsFunc(k.Flags, func(f Flag) bool { return f.Fim && len(f.Se) == 0 && f.ID != "derrota" }) {
			t.Errorf("%s: no way out the stand-in can always take", k.ID)
		}
		for _, f := range k.Flags {
			for _, c := range append(slices.Clone(f.Se), f.Efeitos...) {
				known(k.ID+"/"+f.ID, c)
			}
		}
		for _, v := range append(slices.Clone(k.Aberturas), k.Preludios...) {
			for _, c := range v.Se {
				known(k.ID, c)
			}
		}
		for _, r := range k.Rumos {
			alcancados[r.Para] = true
			n := C.capitulo(r.Para)
			if n < 0 || C.Capitulos[n].Ato <= k.Ato {
				t.Errorf("%s: road to %q goes nowhere, or backwards", k.ID, r.Para)
			}
			for _, c := range r.Se {
				known(k.ID+" → "+r.Para, c)
			}
		}
		// Every way out of a chapter leads somewhere.
		for _, f := range k.Flags {
			if !f.Fim || k.Final {
				continue
			}
			s := at(t, k.ID)
			s.Flags = []string{f.ID}
			if len(s.rumos()) == 0 {
				t.Errorf("%s ending in %s leads nowhere", k.ID, f.ID)
			}
		}
		if len(k.Rumos) > 1 && k.Pergunta == "" && len(slices.DeleteFunc(slices.Clone(k.Rumos), func(r Rumo) bool { return len(r.Se) > 0 })) > 1 {
			t.Errorf("%s asks the party to choose without a question", k.ID)
		}
	}
	if finais != 1 {
		t.Errorf("%d final chapters", finais)
	}
	for _, k := range C.Capitulos {
		if !alcancados[k.ID] {
			t.Errorf("no road leads to %s", k.ID)
		}
	}
	for _, x := range append(slices.Clone(C.Epilogos), Epilogo{}) {
		for _, c := range x.Se {
			known("final "+x.Titulo, c)
		}
	}
	for _, m := range C.Mundos {
		for _, c := range m.Se {
			known("mundo "+m.Sub, c)
		}
	}
	for _, x := range C.Extras {
		for _, c := range x.Se {
			known("extra", c)
		}
	}
	for _, id := range C.Lacos {
		if _, ok := C.NPCs[id]; !ok {
			t.Errorf("unknown bond %q", id)
		}
	}
	for _, m := range C.Motivacoes {
		if !strings.Contains(m.Fim, "%s") {
			t.Errorf("drive %s: its last page doesn't name the character", m.ID)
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
	// Chapters name places, never their night pictures, and a place is drawn by day and by
	// night or only at night.
	for _, k := range C.Capitulos {
		for _, c := range k.Cenarios {
			if C.lugar(c) != c {
				t.Errorf("%s lists the picture %q: name the place, %q", k.ID, c, C.lugar(c))
			}
		}
	}
	for _, id := range append(slices.Clone(C.Noite), C.SoNoite...) {
		if !slices.Contains(C.cenarios(), id) {
			t.Errorf("%q is in no chapter", id)
		}
	}
	for _, id := range C.SoNoite {
		if slices.Contains(C.Noite, id) {
			t.Errorf("%q is in both noite and so_noite", id)
		}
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
		if l := C.lugar(b.Cenario); l != b.Cenario {
			t.Errorf("%s: %q is a picture; name the place, %q, and the hour", where, b.Cenario, l)
		}
		if b.Hora != "" && b.Hora != "dia" && b.Hora != "noite" {
			t.Errorf("%s: unknown hour %q", where, b.Hora)
		}
		// The server never guesses a scripted beat's hour: one that tells it turning marks it.
		if h := horaDoTexto(b.Texto); b.Tipo == "narracao" && h != "" && b.Hora != h {
			t.Errorf("%s: %q turns the hour to %s; mark \"hora\"", where, b.Texto, h)
		}
		for _, q := range append(slices.Clone(b.Entra), b.Quem) {
			if _, ok := C.NPCs[q]; q != "" && !ok {
				t.Errorf("%s: unknown cast %q", where, q)
			}
		}
		if b.Quem != "" && b.Estado != "" && b.Estado != "neutro" && !slices.Contains(C.NPCs[b.Quem].Estados, b.Estado) {
			t.Errorf("%s: %s has no %q face", where, b.Quem, b.Estado)
		}
	}
	for _, k := range C.Capitulos {
		for _, v := range append(slices.Clone(k.Aberturas), k.Preludios...) {
			for _, b := range v.Batidas {
				check(b, k.ID)
			}
		}
		for _, n := range k.NPCs {
			if _, ok := C.NPCs[n]; !ok {
				t.Errorf("%s: unknown cast %q", k.ID, n)
			}
		}
		for _, b := range k.Abertura {
			check(b, k.ID)
		}
		for _, f := range k.Flags {
			for _, b := range f.Fecho {
				check(b, k.ID+"/"+f.ID)
			}
		}
	}
	for _, e := range C.Epilogos {
		for _, b := range e.Batidas {
			check(b, e.Titulo)
		}
	}
	for _, m := range C.Mundos {
		for _, b := range m.Batidas {
			check(b, m.Sub)
		}
	}
	for _, r := range C.Relogios {
		for _, b := range r.AoEncher.Batidas {
			check(b.Batida, r.ID)
		}
	}
	for _, x := range C.Extras {
		check(x.Batida, "extra "+strings.Join(x.Se, " "))
	}
	for id, n := range C.NPCs {
		for _, d := range n.Destinos {
			if d.Epilogo != nil {
				check(*d.Epilogo, id+"="+d.ID)
			}
		}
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

// A provider that holds the model to the schema (Workers AI) must still let it send every
// field the prompt asks a beat or a change for, the hour included.
func TestTheSchemaHasWhatThePromptAsksFor(t *testing.T) {
	sistema, _ := started(t).prompt()
	for _, lista := range []string{"batidas", "mudancas"} {
		i := strings.Index(sistema, `"`+lista+`":[{`)
		j := strings.Index(sistema[max(i, 0):], "}]")
		if i < 0 || j < 0 {
			t.Fatalf("no %s in the prompt's format", lista)
		}
		props := respostaSchema["properties"].(map[string]any)[lista].(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)
		partes := strings.Split(sistema[i+len(lista)+5:i+j], `":`)
		for _, p := range partes[:len(partes)-1] {
			campo := p[strings.LastIndex(p, `"`)+1:]
			if _, ok := props[campo]; !ok {
				t.Errorf("the prompt asks %s for %q, and the schema has no such field", lista, campo)
			}
		}
	}
	batida := respostaSchema["properties"].(map[string]any)["batidas"].(map[string]any)["items"].(map[string]any)["properties"].(map[string]any)
	if h, _ := batida["hora"].(map[string]any); h == nil || !slices.Equal(h["enum"].([]string), []string{"dia", "noite"}) {
		t.Errorf("the beat's hour in the schema: %v", batida["hora"])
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
