package velaster

import (
	"encoding/json"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"
)

// How the story is told on screen: who shows up and how, who speaks, how fast it goes.

// apresentado says the beat right before id's first line from `from` on is their introduction.
func apresentado(s *State, from int, id string) bool {
	i := slices.IndexFunc(s.Batidas[from:], func(b Batida) bool { return b.Tipo == "fala" && b.Quem == id })
	if i < 1 {
		return false
	}
	b := s.Batidas[from+i-1]
	return b.Tipo == "narracao" && b.Texto == C.NPCs[id].Apresentacao && slices.Equal(b.Entra, []string{id})
}

func TestNewFacesAreIntroducedOnce(t *testing.T) {
	s := started(t)
	from := len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "fala", Quem: "odo", Estado: "bravo", Cenario: "biblioteca_noite", Clima: "tensao", Texto: "Alunos fora da cama a esta hora?"}}})
	novas := s.Batidas[from:]
	if len(novas) != 2 || !apresentado(s, from, "odo") {
		t.Fatalf("Odo spoke without an introduction: %+v", novas)
	}
	// He is shown where the line happens: the place moves to the introduction.
	if novas[0].Cenario != "biblioteca_noite" || novas[0].Clima != "tensao" || novas[1].Cenario != "" || novas[1].Clima != "" {
		t.Errorf("the place came with the line, after the introduction: %+v", novas)
	}
	if !s.conhece("odo") || !s.presente("odo") || s.Palco.Cenario != "biblioteca_noite" {
		t.Errorf("after Odo's introduction: known %v, stage %+v", s.conhecidos(), s.Palco)
	}
	s.Rodada++
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "fala", Quem: "odo", Texto: "De novo vocês?"}}})
	if len(s.Batidas)-from != 1 {
		t.Errorf("Odo was introduced twice: %+v", s.Batidas[from:])
	}

	// A newcomer's line that also turns the hour: dawn comes with the introduction, so the
	// newcomer is seen in the morning picture.
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "fala", Quem: "bento", Cenario: "refeitorio", Hora: "dia", Texto: "Bom dia, calouros."}}})
	novas = s.Batidas[from:]
	if len(novas) != 2 || !apresentado(s, from, "bento") || novas[0].Hora != "dia" || novas[0].Cenario != "refeitorio" || novas[1].Hora != "" || s.Palco.Hora != "dia" {
		t.Errorf("the hour stayed on the line after the introduction: %+v, stage %+v", novas, s.Palco)
	}

	// The master's own introduction counts: the narration that brings him in names him.
	s = started(t)
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{
		{Tipo: "narracao", Texto: "Mestre Odo surge entre as estantes, de lanterna na mão.", Entra: []string{"odo"}},
		{Tipo: "narracao", Texto: "A chama treme."},
		{Tipo: "fala", Quem: "odo", Texto: "Quem está aí?"},
	}})
	if len(s.Batidas)-from != 3 || said(s, from, C.NPCs["odo"].Apresentacao) {
		t.Errorf("a canned introduction after the master named Odo: %+v", s.Batidas[from:])
	}
	// The villain, by the name the story calls him.
	for _, texto := range []string{"Uma máscara cinzenta e rachada ergue a mão: é o Arauto, e todos obedecem.", "O Arauto surge no alto da escada."} {
		s = started(t)
		from = len(s.Batidas)
		s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: texto, Entra: []string{"arauto"}}, {Tipo: "fala", Quem: "arauto", Texto: "A Coroa chama."}}})
		if len(s.Batidas)-from != 2 || said(s, from, C.NPCs["arauto"].Apresentacao) {
			t.Errorf("the Arauto was introduced again after %q: %+v", texto, s.Batidas[from:])
		}
	}
	// Named and shown with the listed look, right before his line, but left out of "entra":
	// that narration is his introduction and brings him in; the same look again would only
	// repeat it.
	s = started(t)
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{
		{Tipo: "narracao", Texto: "Entre as estantes surge Mestre Odo, um senhor calvo de barba branca comprida, de lanterna na mão."},
		{Tipo: "fala", Quem: "odo", Texto: "Alunos fora da cama a esta hora?"},
	}})
	if novas = s.Batidas[from:]; len(novas) != 2 || !slices.Equal(novas[0].Entra, []string{"odo"}) || !s.presente("odo") || !s.conhece("odo") {
		t.Errorf("Odo was shown twice, or not brought in: %+v", novas)
	}
	// Shown, then one more narration, then his line: the description still counts.
	s = started(t)
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{
		{Tipo: "narracao", Texto: "Entre as estantes surge Mestre Odo, um senhor calvo de barba branca comprida, de lanterna na mão."},
		{Tipo: "narracao", Texto: "A chama da lanterna treme."},
		{Tipo: "fala", Quem: "odo", Texto: "Alunos fora da cama a esta hora?"},
	}})
	if novas = s.Batidas[from:]; len(novas) != 3 || !slices.Equal(novas[0].Entra, []string{"odo"}) || said(s, from, C.NPCs["odo"].Apresentacao) {
		t.Errorf("Odo was shown twice after a narration in between: %+v", novas)
	}
	// But a look told before the scene changed was another moment: he is introduced here.
	s = started(t)
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{
		{Tipo: "narracao", Texto: "Entre as estantes surge Mestre Odo, um senhor calvo de barba branca comprida, de lanterna na mão."},
		{Tipo: "narracao", Cenario: "corredor", Texto: "Mais tarde, no corredor, passos se aproximam."},
		{Tipo: "fala", Quem: "odo", Texto: "Alunos fora da cama a esta hora?"},
	}})
	if !apresentado(s, from, "odo") || slices.Contains(s.Batidas[from].Entra, "odo") {
		t.Errorf("a look from another scene stood for Odo's introduction: %+v", s.Batidas[from:])
	}
	// Named with a word of the look in passing is no introduction: his own follows.
	s = started(t)
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{
		{Tipo: "narracao", Texto: "Mestre Odo, dizem, nunca larga a barba nem os livros."},
		{Tipo: "fala", Quem: "odo", Texto: "Alunos fora da cama a esta hora?"},
	}})
	if !apresentado(s, from, "odo") || slices.Contains(s.Batidas[from].Entra, "odo") {
		t.Errorf("Odo spoke after a passing mention, unintroduced: %+v", s.Batidas[from:])
	}
	// A name said in passing shows nobody: a warning about him, then his line.
	s = started(t)
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{
		{Tipo: "narracao", Texto: "Kael lembra do aviso de Maren: o bibliotecário, Mestre Odo, não gosta de visitas."},
		{Tipo: "fala", Quem: "odo", Texto: "Quem está aí?"},
	}})
	if !apresentado(s, from, "odo") {
		t.Errorf("Odo spoke after a mention, unintroduced: %+v", s.Batidas[from:])
	}

	// Brought in by a narration that doesn't say who: introduced right after it.
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "Passos descem a escada.", Entra: []string{"lys"}}}})
	novas = s.Batidas[from:]
	if len(novas) != 2 || slices.Contains(novas[0].Entra, "lys") || novas[1].Texto != C.NPCs["lys"].Apresentacao || !slices.Equal(novas[1].Entra, []string{"lys"}) || !s.presente("lys") {
		t.Errorf("Lys came in unannounced: %+v", novas)
	}

	// The scripted beats too: the nurse after the party falls.
	for _, f := range s.Fichas {
		f.Vigor = 0
	}
	from = len(s.Batidas)
	s.fecharRodada()
	i := slices.IndexFunc(s.Batidas[from:], func(b Batida) bool { return strings.HasPrefix(b.Texto, "Tudo escurece.") })
	if !apresentado(s, from, "celine") || i < 0 || slices.Contains(s.Batidas[from+i].Entra, "celine") {
		t.Errorf("Celine was not introduced after the rescue: %+v", s.Batidas[from:])
	}
}

func TestScriptedOpeningsIntroduceNewcomers(t *testing.T) {
	s := started(t)
	// The arrival introduces its four by hand (TestCharactersThenTheOpening counts its beats).
	if got := s.conhecidos(); !slices.Equal(got, []string{"seraphine", "dario", "maren", "isadora"}) {
		t.Fatalf("met at the arrival: %v", got)
	}
	from := len(s.Batidas)
	s.comecarCapitulo(C.capitulo("selo"))
	if !apresentado(s, from, "odo") || !apresentado(s, from, "lys") {
		t.Errorf("the library's opening shows strangers: %+v", s.Batidas[from:])
	}
	// A party that suspected the librarian without meeting him: the prelude that remembers it
	// assumes no scene, and he is still introduced before his line.
	for _, k := range []string{"selo", "inquerito"} {
		s = started(t)
		s.Flags = append(s.Flags, "suspeita_de_odo")
		from = len(s.Batidas)
		s.comecarCapitulo(C.capitulo(k))
		if p := s.Batidas[from+1]; !strings.Contains(p.Texto, "de olho no bibliotecário") || C.NPCs["odo"].nomeadoEm(p.Texto) {
			t.Errorf("%s's prelude: %q", k, p.Texto)
		}
		if k == "selo" && !apresentado(s, from, "odo") {
			t.Errorf("Odo speaks unintroduced after the prelude: %+v", s.Batidas[from:])
		}
	}
	// As in a real match: Odo caught the party in the first chapter, Lys is new.
	s = started(t)
	s.conhecer("odo")
	from = len(s.Batidas)
	s.comecarCapitulo(C.capitulo("selo"))
	if said(s, from, C.NPCs["odo"].Apresentacao) || !apresentado(s, from, "lys") {
		t.Errorf("introductions in the library's opening after meeting Odo: %+v", s.Batidas[from:])
	}
}

// A cutscene hides whoever is on stage, so a newcomer introduced while one is up brings the
// place back with them: they are drawn as they are described, among those already there.
func TestANewcomerIsSeenAfterACutscene(t *testing.T) {
	s := at(t, "baile")
	s.comecarCapitulo(s.Capitulo)
	if s.Palco.Cena != "cg_traicao" || !s.presente("vharos") {
		t.Fatalf("the ball's opening: %+v", s.Palco)
	}
	from := len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "fala", Quem: "arauto", Texto: "A Coroa chama."}}})
	if !apresentado(s, from, "arauto") || C.lugar(s.Batidas[from].Cenario) != "salao_baile" || s.Palco.Cena != "" || !s.presente("vharos") {
		t.Errorf("the Arauto was introduced behind the cutscene: %+v, stage %+v", s.Batidas[from:], s.Palco)
	}
	// The master's own introduction too: the narration that names him brings the hall back.
	s = at(t, "baile")
	s.comecarCapitulo(s.Capitulo)
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{
		{Tipo: "narracao", Entra: []string{"arauto"}, Texto: "Uma figura de capuz escuro, de máscara cinzenta e rachada, avança entre os mascarados: o Arauto Cinzento."},
		{Tipo: "narracao", Texto: "Ninguém ousa se mexer."},
	}})
	if n := s.Batidas[from:]; len(n) != 2 || C.lugar(n[0].Cenario) != "salao_baile" || n[1].Cenario != "" || s.Palco.Cena != "" || !s.presente("arauto") || !s.presente("vharos") {
		t.Errorf("the master's Arauto came in behind the cutscene: %+v, stage %+v", n, s.Palco)
	}
	// The master shows him in a narration without "entra", then gives him a line: that
	// narration is his introduction, and it brings the hall back.
	s = at(t, "baile")
	s.comecarCapitulo(s.Capitulo)
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{
		{Tipo: "narracao", Texto: "Uma figura de capuz escuro, de máscara cinzenta e rachada, avança entre os mascarados: o Arauto Cinzento."},
		{Tipo: "fala", Quem: "arauto", Texto: "A Coroa chama."},
	}})
	if n := s.Batidas[from:]; len(n) != 2 || C.lugar(n[0].Cenario) != "salao_baile" || !slices.Contains(n[0].Entra, "arauto") || s.Palco.Cena != "" || !s.presente("vharos") {
		t.Errorf("the master's own Arauto was told behind the cutscene: %+v, stage %+v", n, s.Palco)
	}
	// A threat's cutscene too: the Crown wakes, and Elara, never met, speaks.
	s = started(t)
	s.Relogios["despertar"] = 8
	from = len(s.Batidas)
	s.fecharRodada()
	i := slices.IndexFunc(s.Batidas[from:], func(b Batida) bool { return b.Texto == C.NPCs["elara"].Apresentacao })
	if !apresentado(s, from, "elara") || C.lugar(s.Batidas[from+i].Cenario) != "dormitorio" {
		t.Errorf("Elara was introduced behind the cutscene: %+v", s.Batidas[from:])
	}
}

// A match saved before the party's acquaintances were kept: whoever already spoke or stood on
// stage counts as met.
func TestOldMatchesRememberWhoTheyMet(t *testing.T) {
	s := started(t)
	s.Seq++
	s.Batidas = append(s.Batidas, Batida{Seq: s.Seq, Rodada: s.Rodada, Tipo: "fala", Quem: "odo", Texto: "Silêncio, por favor."})
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	delete(m, "conhecidos")
	raw, _ = json.Marshal(m)
	var old State
	if err := json.Unmarshal(raw, &old); err != nil || old.Conhecidos != nil {
		t.Fatalf("decoding an old match: %v, %v", err, old.Conhecidos)
	}
	old.Rodada++
	from := len(old.Batidas)
	old.aplicar(Resposta{Batidas: []Batida{{Tipo: "fala", Quem: "odo", Texto: "De novo vocês?"}, {Tipo: "fala", Quem: "lys", Texto: "Deixe-os, Odo."}}})
	if said(&old, from, C.NPCs["odo"].Apresentacao) || !apresentado(&old, from, "lys") {
		t.Errorf("an old match: %+v", old.Batidas[from:])
	}
	if !slices.Equal(old.Conhecidos, []string{"seraphine", "dario", "maren", "isadora", "odo", "lys"}) {
		t.Errorf("met: %v", old.Conhecidos)
	}
}

func TestTheMasterKnowsWhoIsNew(t *testing.T) {
	linha := func(s *State, prefixo string) string {
		_, usuario := s.prompt()
		for _, l := range strings.Split(usuario, "\n") {
			if strings.HasPrefix(l, prefixo) {
				return l
			}
		}
		t.Fatalf("no %q in the prompt", prefixo)
		return ""
	}
	s := started(t)
	// A newcomer comes with the look the portrait shows, so the master doesn't make one up.
	if odo := linha(s, "- odo:"); !strings.Contains(odo, "[NOVO: o grupo ainda não conhece; apresentação: "+C.NPCs["odo"].Apresentacao+"]") || strings.Contains(linha(s, "- seraphine:"), "NOVO") {
		t.Errorf("cast: %q, %q", odo, linha(s, "- seraphine:"))
	}
	if outros := linha(s, "OUTROS QUE PODEM APARECER"); !strings.Contains(outros, "gaspar (Gaspar, mercador da vila) [NOVO; apresentação: "+C.NPCs["gaspar"].Apresentacao+"]") {
		t.Errorf("others: %s", outros)
	}
	s.conhecer("odo")
	if odo := linha(s, "- odo:"); strings.Contains(odo, "NOVO") || strings.Contains(odo, "apresentação") {
		t.Error("Odo is still new after meeting him")
	}
	sistema, _ := s.prompt()
	for _, regra := range []string{"marcado NOVO", "apresentação listada", "3 a 6 batidas", "Não pule o tempo", "No máximo uma novidade por rodada", `"motivo"`, `"hora":"dia|noite`} {
		if !strings.Contains(sistema, regra) {
			t.Errorf("the rules miss %q", regra)
		}
	}
}

// A place drawn only at night has no day picture. Rather than only avoid it, the master is
// told what to do when it is day there: show the party next door, the one move it makes
// unasked, so the morning is never told over a night picture.
func TestTheMasterKnowsWhereTheDayGoes(t *testing.T) {
	s := started(t)
	sistema, usuario := s.prompt()
	for _, regra := range []string{
		"leve o grupo a outro lugar se os jogadores não pediram (dormir, esperar, viajar, ir até lá). A única exceção é o dia num lugar (só de noite)",
		`Se for de dia num deles, porque os jogadores vão até lá ou porque amanhece ali, mostre o grupo num lugar vizinho que tenha imagem de dia: ponha o id dele em "cenario"`,
	} {
		if !strings.Contains(sistema, regra) {
			t.Errorf("the rules miss %q", regra)
		}
	}
	if strings.Contains(sistema, "evite-os") {
		t.Error("the rules still only say to avoid night-only places by day")
	}
	for _, id := range C.SoNoite {
		if !strings.Contains(usuario, id+" (só de noite)") {
			t.Errorf("%s is not marked as night-only", id)
		}
	}
}

// A long chapter is steered to an end, and the master is told when a round is the last one
// before the server closes the chapter itself.
func TestTheMasterKnowsTheChapterIsEnding(t *testing.T) {
	s := started(t)
	for _, c := range []struct {
		rodadas       int
		longo, ultima bool
	}{{0, false, false}, {5, false, false}, {6, true, false}, {MaxRodadasCapitulo - 2, true, false}, {MaxRodadasCapitulo - 1, false, true}} {
		s.RodadasNo = c.rodadas
		_, usuario := s.prompt()
		if longo, ultima := strings.Contains(usuario, "O capítulo já está longo"), strings.Contains(usuario, "Esta é a última rodada do capítulo"); longo != c.longo || ultima != c.ultima {
			t.Errorf("after %d rounds: long %v, last %v", c.rodadas, longo, ultima)
		}
	}
	// It is the last indeed: the server closes the chapter after it.
	s.RodadasNo = MaxRodadasCapitulo - 1
	s.fecharRodada()
	if s.Numero != 2 {
		t.Errorf("the chapter went on after its last round")
	}
}

// A round is a moment, but every player's action needs its beat: the master is asked for more
// beats, and more of them play, as the party grows. Beats that are dropped don't count.
func TestARoundFitsTheParty(t *testing.T) {
	for jogadores, c := range map[int]struct {
		pede  string
		cabem int
	}{1: {"3 a 5 batidas", 8}, 2: {"3 a 6 batidas", 10}, 3: {"3 a 7 batidas", 12}, 5: {"3 a 8 batidas", 14}} {
		s := started(t)
		s.Jogadores = s.Jogadores[:min(2, jogadores)]
		for len(s.Jogadores) < jogadores {
			s.Jogadores = append(s.Jogadores, "id-"+string(rune('c'+len(s.Jogadores))))
		}
		if sistema, _ := s.prompt(); !strings.Contains(sistema, "Escreva de "+c.pede+".") {
			t.Errorf("%d players: not asked for %s", jogadores, c.pede)
		}
		r := Resposta{Batidas: []Batida{{Tipo: "fala", Quem: "j1", Texto: "Eu sabia!"}, {Tipo: "narracao", Texto: " "}}}
		for i := range 20 {
			r.Batidas = append(r.Batidas, Batida{Tipo: "narracao", Texto: "Batida " + string(rune('A'+i)) + "."})
		}
		from := len(s.Batidas)
		s.aplicar(r)
		if n := len(s.Batidas) - from; n != c.cabem || s.Batidas[len(s.Batidas)-1].Texto != "Batida "+string(rune('A'+c.cabem-1))+"." {
			t.Errorf("%d players: %d beats played, want %d", jogadores, n, c.cabem)
		}
	}
}

func TestTheMasterNeverSpeaksForThePlayers(t *testing.T) {
	s := started(t)
	from := len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{
		{Tipo: "narracao", Texto: "Kael ergue o cajado.", Entra: []string{"j1"}},
		{Tipo: "fala", Quem: "j1", Texto: "Droga, o feitiço foi forte demais."},
	}})
	if said(s, from, "Droga") || !said(s, from, "Kael ergue o cajado.") || !s.presente("j1") {
		t.Errorf("a player's line got played: %+v", s.Batidas[from:])
	}
	// Nor by the character's name. But the player's own words, turned into a line, stay on
	// screen as theirs, so the answer that follows has its question.
	s.Intencoes = map[string]*Intencao{"id-ana": {Texto: "Pergunto à professora: o que exatamente nos espera lá embaixo?"}}
	for _, c := range []struct{ quem, texto, want string }{
		{"Kael", "Droga, o feitiço foi forte demais.", ""},
		{"kael", "Professora, o que exatamente nos espera lá embaixo?", "Kael: “Professora, o que exatamente nos espera lá embaixo?”"},
		{"j1", "“O que exatamente nos espera lá embaixo?”", "Kael: “O que exatamente nos espera lá embaixo?”"},
		{"j1", "O que exatamente nos espera lá embaixo, e por que ninguém volta?", ""},
		{"j1", "Embaixo?", ""},
		{"j2", "O que exatamente nos espera lá embaixo?", ""},
	} {
		b, ok := s.limpar(Batida{Tipo: "fala", Quem: c.quem, Texto: c.texto})
		if got := map[bool]string{true: b.Texto}[ok]; got != c.want || ok && (b.Tipo != "narracao" || b.Quem != "") {
			t.Errorf("%s says %q: %+v (kept %v), want %q", c.quem, c.texto, b, ok, c.want)
		}
	}
	if sistema, _ := s.prompt(); strings.Contains(sistema, "ou do jogador") || !strings.Contains(sistema, "Nunca escreva falas dos personagens dos jogadores") {
		t.Errorf("the rules still let the master speak for the players: %s", sistema)
	}
	// Nor in the last pages.
	withNarrador(t, &fakeNarrador{answers: []string{`{"batidas":[{"tipo":"fala","quem":"j2","texto":"Eu sempre soube."},{"tipo":"narracao","texto":"Lis virou professora."}]}`}})
	s = at(t, "santuario")
	s.Flags = []string{"coroa_selada"}
	s.fecharRodada()
	runJob(s)
	if s.Fase != FaseFim || s.Reserva || said(s, 0, "Eu sempre soube.") || !said(s, 0, "Lis virou professora.") {
		t.Errorf("epilogue: fase %s, reserva %v", s.Fase, s.Reserva)
	}
}

func TestAChapterClosesOnScreen(t *testing.T) {
	for _, k := range C.Capitulos {
		for _, f := range k.Flags {
			if f.Fim && !k.Final && len(f.Fecho) == 0 {
				t.Errorf("%s ends in %s off screen", k.ID, f.ID)
			}
		}
	}
	s := at(t, "chegada")
	s.Flags = []string{"selo_visto"}
	from := len(s.Batidas)
	s.fecharRodada()
	f, _ := C.Capitulos[0].flag("selo_visto")
	fecho := slices.IndexFunc(s.Batidas[from:], func(b Batida) bool { return b.Texto == f.Fecho[0].Texto })
	titulo := slices.IndexFunc(s.Batidas[from:], func(b Batida) bool { return b.Texto == "Capítulo 2: O selo da biblioteca" })
	if fecho < 0 || titulo < fecho {
		t.Fatalf("the chapter ended off screen: %+v", s.Batidas[from:])
	}
	// The end comes before the threats it sets off: the brawl that ends the tournament, then
	// the war it starts, not the other way round.
	s = at(t, "torneio")
	s.Relogios["guerra"] = 4
	from = len(s.Batidas)
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "A arquibancada inteira entra na briga."}}, Flags: []string{"torneio_em_chamas"}})
	s.fecharRodada()
	f, _ = C.Capitulos[C.capitulo("torneio")].flag("torneio_em_chamas")
	fecho = slices.IndexFunc(s.Batidas[from:], func(b Batida) bool { return b.Texto == f.Fecho[0].Texto })
	guerra := slices.IndexFunc(s.Batidas[from:], func(b Batida) bool { return strings.Contains(b.Texto, "declararam guerra") })
	if fecho < 0 || guerra < fecho || C.Capitulos[s.Capitulo].ID != "cerco" {
		t.Fatalf("the war came before the brawl ended: %+v", s.Batidas[from:])
	}
	// A chapter that runs out of rounds still closes with its own beats.
	s = started(t)
	s.RodadasNo = MaxRodadasCapitulo - 1
	from = len(s.Batidas)
	s.fecharRodada()
	f, _ = C.Capitulos[0].flag(s.Flags[len(s.Flags)-1])
	if !said(s, from, "O tempo não espera") || !said(s, from, f.Fecho[0].Texto) || s.Numero != 2 {
		t.Fatalf("a chapter out of rounds: %+v", s.Batidas[from:])
	}
}

// A chapter's close is its aftermath, told where it happens: closing beats that take the
// party somewhere show the place (and its people leave), the weeks after pass by day, and the
// moment right after an event keeps the hour it happened in.
func TestAChapterClosesWhereItEnds(t *testing.T) {
	for _, c := range []struct{ cap, flag, lugar string }{
		{"selo", "fragmento_achado", "biblioteca"}, {"selo", "fragmento_perdido", "biblioteca"},
		{"roubo", "fragmento_achado", "portao_academia"}, {"roubo", "fragmento_perdido", "portao_academia"},
		{"baile", "fuga_com_elara", "portao_academia"}, {"cerco", "fuga_com_elara", "acampamento_exercitos"},
		{"capital", "partida_com_aliados", "floresta"}, {"capital", "partida_sozinhos", "floresta"},
		{"ruinas", "partida_com_aliados", "passo_montanha"}, {"ruinas", "partida_sozinhos", "passo_montanha"},
	} {
		if f, _ := C.Capitulos[C.capitulo(c.cap)].flag(c.flag); f.Fecho[0].Cenario != c.lugar {
			t.Errorf("%s ends in %s without going to %s: %+v", c.cap, c.flag, c.lugar, f.Fecho[0])
		}
	}
	for _, k := range C.Capitulos {
		for _, f := range k.Flags {
			for _, b := range f.Fecho {
				if strings.HasPrefix(b.Texto, "As semanas seguintes") && (b.Cenario == "" || b.Hora != "dia") {
					t.Errorf("%s/%s: weeks pass nowhere in particular: %+v", k.ID, f.ID, b)
				}
			}
		}
	}
	// The master shows the shelf opening in the morning: its aftermath follows in the morning
	// library, and the shelf doesn't open a second time.
	s := started(t)
	s.add(Batida{Tipo: "narracao", Hora: "dia", Cenario: "biblioteca", Texto: "A manhã chega à biblioteca."})
	s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "As runas da estante selada brilham, e a madeira se abre com um rangido."}}, Flags: []string{"selo_visto"}})
	from := len(s.Batidas)
	s.fecharRodada()
	f, _ := C.Capitulos[0].flag("selo_visto")
	if b := s.Batidas[from]; b.Texto != f.Fecho[0].Texto || b.Cenario != "biblioteca" || s.Palco.Hora != "dia" {
		t.Errorf("the shelf's aftermath: %+v, stage %+v", b, s.Palco)
	}
	if n := len(slices.DeleteFunc(slices.Clone(s.Batidas), func(b Batida) bool { return !strings.Contains(b.Texto, "se abre") })); n != 1 {
		t.Errorf("the shelf opened %d times on screen", n)
	}
}

// The Arauto's people take Elara, and that fills the Crown's clock: the capture is told, the
// Crown wakes, and the fortress opens with her in chains. After the story said she was gone,
// she neither speaks nor stands with the party.
func TestACapturedElaraStaysOffStage(t *testing.T) {
	for _, de := range []string{"baile", "cerco"} {
		s := at(t, de)
		s.comecarCapitulo(s.Capitulo)
		s.conhecer("elara")
		s.add(Batida{Tipo: "fala", Quem: "elara", Texto: "Fiquem perto de mim."})
		s.Relogios["despertar"] = 7
		s.aplicar(Resposta{Batidas: []Batida{{Tipo: "narracao", Texto: "Mãos enluvadas arrastam alguém para a escuridão."}}, Flags: []string{"elara_capturada"}})
		from := len(s.Batidas)
		s.fecharRodada()
		f, _ := C.Capitulos[C.capitulo(de)].flag("elara_capturada")
		novas := s.Batidas[from:]
		em := func(texto string) int {
			return slices.IndexFunc(novas, func(b Batida) bool { return strings.Contains(b.Texto, texto) })
		}
		fecho, coroa, titulo, abertura := em(f.Fecho[0].Texto), em("despertou antes da hora"), em("O santuário da Coroa"), em("arrasta vocês até a fortaleza do Arauto.")
		if fecho < 0 || coroa < fecho || titulo < coroa || abertura < titulo || C.Capitulos[s.Capitulo].ID != "santuario" {
			t.Fatalf("%s: the capture, the Crown and the fortress, out of order: %+v", de, novas)
		}
		if !slices.Contains(novas[fecho].Sai, "elara") {
			t.Errorf("%s: Elara stays on stage as the capture is told: %+v", de, novas[fecho])
		}
		if i := slices.IndexFunc(novas, func(b Batida) bool { return b.Quem == "elara" || slices.Contains(b.Entra, "elara") }); i >= 0 || s.presente("elara") {
			t.Errorf("%s: Elara is back after the capture: %+v", de, novas)
		}
	}
}

// The party may have slipped out of Vel Aster in the night. What the director told them
// before they left is told as already said, so it fits every way out, and she never steps on
// stage at a gate that is behind them.
func TestSeraphinesWordFitsEveryWayOut(t *testing.T) {
	for _, para := range []string{"capital", "ruinas"} {
		for _, de := range []string{"baile", "cerco"} {
			s := at(t, de)
			s.Destinos["seraphine"] = "salva"
			s.Flags = []string{"fuga_com_elara"}
			from := len(s.Batidas)
			s.fecharRodada()
			_ = Apply(s, "id-bia", Action{Type: "votar", Rumo: para}, false, rng())
			_ = Apply(s, "id-ana", Action{Type: "votar", Rumo: para}, true, rng())
			if C.Capitulos[s.Capitulo].ID != para {
				t.Fatalf("%s → %s: the party is in %s", de, para, C.Capitulos[s.Capitulo].ID)
			}
			if !said(s, from, "Antes da partida, Seraphine chamou vocês num canto") || slices.ContainsFunc(s.Batidas[from:], func(b Batida) bool {
				return b.Quem == "seraphine" || slices.Contains(b.Entra, "seraphine")
			}) {
				t.Errorf("%s → %s: Seraphine after the escape: %+v", de, para, s.Batidas[from:])
			}
		}
	}
}

// Without a model, a chapter still has room to breathe: the stand-in closes it from its 4th
// round, with the flag's own closing beats instead of a line that fits any ending.
func TestTheStandInGivesAChapterRoom(t *testing.T) {
	s := started(t)
	play(t, s, "Sigo o som até a biblioteca, escondido", "", func(s *State) bool { return s.Numero > 1 })
	if s.Rodada != RodadasReserva+2 || C.Capitulos[s.Capitulo].ID != "selo" {
		t.Fatalf("the first chapter ended in round %d, into %s", s.Rodada-1, C.Capitulos[s.Capitulo].ID)
	}
	f, _ := C.Capitulos[0].flag("selo_visto")
	if !said(s, 0, f.Fecho[0].Texto) || said(s, 0, "chega a um desfecho") {
		t.Error("the stand-in's chapter did not close with its own beats")
	}
	// One step a round, as before the 4th round: the round that closes the chapter sets
	// nothing on its own, so no prelude remembers a scene that never played.
	if !slices.Equal(s.Flags, []string{"ouviu_o_som", "conheceu_lideres", "amizade_rival", "selo_visto"}) || !apresentado(s, 0, "odo") {
		t.Errorf("flags after the stand-in's first chapter: %v", s.Flags)
	}
}

// The stand-in answers with whoever is there; with nobody on stage, with someone the party
// already met before a stranger.
func TestTheStandInAnswersFromTheStage(t *testing.T) {
	quem := func(s *State, seed uint64) string {
		for _, b := range s.reserva(rand.New(rand.NewPCG(seed, 7))).Batidas {
			if b.Tipo == "fala" {
				return b.Quem
			}
		}
		return ""
	}
	s := started(t)
	s.Intencoes = map[string]*Intencao{"id-ana": {Texto: "Olho em volta"}, "id-bia": {Passou: true, Texto: "fica observando"}}
	s.Palco.Presentes = []Presente{{Quem: "j1"}, {Quem: "celine"}}
	if got := quem(s, 1); got != "celine" {
		t.Errorf("the nurse on stage, but %q answered", got)
	}
	s.Palco.Presentes = nil
	for seed := range uint64(20) {
		if got := quem(s, seed); !s.conhece(got) {
			t.Errorf("a stranger (%q) answered while the party knows %v", got, s.conhecidos())
		}
	}
	// The lines are an ally's: at the ball, where the opening leaves only the traitor on
	// stage, someone the party knows answers instead, and an enemy never does.
	s = at(t, "baile")
	s.comecarCapitulo(s.Capitulo)
	s.Intencoes = map[string]*Intencao{"id-ana": {Texto: "Procuro uma saída"}}
	if !slices.Equal(s.Palco.Presentes, []Presente{{Quem: "vharos", Estado: "sorriso"}}) {
		t.Fatalf("the ball's stage: %+v", s.Palco.Presentes)
	}
	for seed := range uint64(20) {
		if got := quem(s, seed); slices.Contains(hostis, got) || !s.conhece(got) {
			t.Errorf("at the ball, %q answered like an ally", got)
		}
	}
	s.Palco.Presentes = []Presente{{Quem: "cultista"}, {Quem: "isadora"}}
	if got := quem(s, 1); got != "isadora" {
		t.Errorf("Isadora among the cultists, but %q answered", got)
	}
	for _, id := range hostis {
		if _, ok := C.NPCs[id]; !ok {
			t.Errorf("unknown enemy %q", id)
		}
	}
	// A captured Elara is the Arauto's prisoner: she never answers, until she is freed.
	s = at(t, "ruinas")
	s.Flags = append(s.Flags, "elara_capturada")
	s.conhecer("elara")
	s.conhecer("maren")
	s.Palco.Presentes = []Presente{{Quem: "bandido"}}
	if got := s.quemReage(C.Capitulos[s.Capitulo]); slices.Contains(got, "elara") {
		t.Errorf("a captured Elara may answer: %v", got)
	}
	s.Flags = append(s.Flags, "elara_libertada")
	if got := s.quemReage(C.Capitulos[s.Capitulo]); !slices.Contains(got, "elara") && slices.Contains(C.Capitulos[s.Capitulo].NPCs, "elara") {
		t.Errorf("a freed Elara is left out: %v", got)
	}
	// Nobody else: nobody answers.
	s.Palco.Presentes = []Presente{{Quem: "cavaleiro_negro"}}
	if got := s.quemReage(Capitulo{NPCs: []string{"cultista", "fera"}}); len(got) > 0 {
		t.Errorf("only enemies around, but %v may answer", got)
	}
}

// The stand-in's reactions go by the round: nobody repeats a line within a chapter.
func TestTheStandInNeverRepeatsItselfInAChapter(t *testing.T) {
	if len(reacoes) < MaxRodadasCapitulo {
		t.Fatalf("%d lines for chapters of up to %d rounds", len(reacoes), MaxRodadasCapitulo)
	}
	s := started(t)
	play(t, s, "Procuro pistas pela sala", "intelecto", nunca)
	ditas := map[string]bool{}
	for _, b := range s.Batidas {
		switch {
		case b.Tipo == "capitulo":
			ditas = map[string]bool{}
		case b.Tipo == "fala" && slices.Contains(reacoes, b.Texto):
			if ditas[b.Texto] {
				t.Errorf("%q again in the same chapter (round %d, by %s)", b.Texto, b.Rodada, b.Quem)
			}
			ditas[b.Texto] = true
		}
	}
}

func TestEveryoneHasAnIntroduction(t *testing.T) {
	for id, n := range C.NPCs {
		if !n.nomeadoEm(n.Apresentacao) {
			t.Errorf("%s: the introduction doesn't say who they are: %q", id, n.Apresentacao)
		}
		// It fits any scene: the look and a bearing, nothing done to the party, who may be
		// watching from afar.
		if t2 := normalizar(n.Apresentacao); palavraEm(t2, "voces") || palavraEm(t2, "diante de") {
			t.Errorf("%s: the introduction needs the party in front: %q", id, n.Apresentacao)
		}
		// One introduction never counts as another's.
		for outro, m := range C.NPCs {
			if outro != id && m.nomeadoEm(n.Apresentacao) {
				t.Errorf("%s's introduction names %s", id, outro)
			}
		}
	}
}

func TestNamesAreFoundAsWholeWords(t *testing.T) {
	odo := C.NPCs["odo"]
	for texto, want := range map[string]bool{
		"Mestre Odo ergue a lanterna.": true,
		"— Odo! — grita alguém.":       true,
		"O som vem de todo lado.":      false,
		"Odorico não está aqui.":       false,
	} {
		if odo.nomeadoEm(texto) != want {
			t.Errorf("Odo in %q: %v", texto, !want)
		}
	}
	if !C.NPCs["tomas"].nomeadoEm("TOMAS acena.") || !C.NPCs["arauto"].nomeadoEm("o arauto cinzento sussurra") || C.NPCs["arauto"].nomeadoEm("um arauto do rei") {
		t.Error("names with accents or titles")
	}
	// The article and the first word are the name the story uses; joined to another word
	// ("do", "ao", "pelo") they only mention him.
	for texto, want := range map[string]bool{
		"O Arauto surge no alto da escada.": true,
		"Todos se calam: é o Arauto.":       true,
		"O selo do Arauto brilha.":          false,
		"Kael jura lealdade ao Arauto.":     false,
		"Pelo Arauto!":                      false,
	} {
		if C.NPCs["arauto"].nomeadoEm(texto) != want {
			t.Errorf("the Arauto in %q: %v", texto, !want)
		}
	}
}
