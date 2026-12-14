package velaster

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// The game master. Each round becomes one background job (games.Worker): the server
// writes what the model needs to know (the chapter, the world, the cast in play, the party,
// the story so far, this round's actions and dice) and the model answers with beats and
// changes in JSON: sheets, flags, threat clocks, reputations, fates. Nothing from the
// answer is trusted: unknown ids are dropped, every change is capped, text is trimmed. If
// there's no model, or it fails twice, a scripted stand-in tells the round, steered by
// the players' words and dice, so a match never gets stuck. The ending is one more job:
// the model writes each character's last page.

// Resposta is what the game master answers for a round.
type Resposta struct {
	Batidas   []Batida      `json:"batidas"`
	Mudancas  []Mudanca     `json:"mudancas"`
	Flags     []string      `json:"flags"`
	Relogios  []Ajuste      `json:"relogios"`
	Reputacao []Ajuste      `json:"reputacao"`
	Destinos  []NovoDestino `json:"destinos"`
	Resumo    string        `json:"resumo"`
	Gancho    string        `json:"gancho"`
	Sugestoes []string      `json:"sugestoes"`
}

// Mudanca changes a sheet: vigor (valor −4…4), item (valor 1 gains, −1 loses) or
// afinidade (what a cast member thinks of a player, valor −1…1).
type Mudanca struct {
	Tipo   string `json:"tipo"`
	Alvo   string `json:"alvo"`
	Valor  int    `json:"valor"`
	Item   string `json:"item,omitempty"`
	NPC    string `json:"npc,omitempty"`
	Motivo string `json:"motivo,omitempty"`
}

// Ajuste moves a threat clock or a faction's reputation by valor (−1 … 1 a round).
type Ajuste struct {
	ID     string `json:"id"`
	Valor  int    `json:"valor"`
	Motivo string `json:"motivo,omitempty"`
}

// NovoDestino is what became of a cast member.
type NovoDestino struct {
	NPC     string `json:"npc"`
	Destino string `json:"destino"`
}

// MaxTentativas is how often a round goes to the model before the stand-in tells it.
const MaxTentativas = 2

// ChaveEpilogo is the job that writes the characters' last pages.
const ChaveEpilogo = "epilogo"

var errSemMestre = errors.New("no game master configured")

// Narrador is a language model that answers the prompt with Resposta JSON.
type Narrador interface {
	Nome() string
	Narrar(ctx context.Context, sistema, usuario string) ([]byte, error)
}

// narradorAtual picks the model from the environment (see llm.go); nil means stand-in only.
var narradorAtual = narradorDoAmbiente

// job is the game master's turn for this state, as the hub runs it.
func (s *State) job() (key string, run func(ctx context.Context) ([]byte, error)) {
	if s.Fase != FaseMestre || s.Trabalho == nil {
		return "", nil
	}
	key = fmt.Sprintf("%s/%d", s.Trabalho.Chave, s.Trabalho.Tentativas)
	n := narradorAtual()
	if n == nil {
		return key, func(context.Context) ([]byte, error) { return nil, errSemMestre }
	}
	sistema, usuario := s.prompt()
	if s.Trabalho.Chave == ChaveEpilogo {
		sistema, usuario = s.promptEpilogo()
	}
	return key, func(ctx context.Context) ([]byte, error) { return n.Narrar(ctx, sistema, usuario) }
}

// terminar applies a job's answer, or retries / falls back to the stand-in on failure. It
// returns why the model's answer was not used ("" when it was, or when there's no model).
func (s *State) terminar(key string, result []byte, runErr error, rng *rand.Rand) (falha string) {
	if s.Fase != FaseMestre || s.Trabalho == nil || key != fmt.Sprintf("%s/%d", s.Trabalho.Chave, s.Trabalho.Tentativas) {
		return "" // stale: the match moved on while the model was thinking
	}
	epilogo := s.Trabalho.Chave == ChaveEpilogo
	var r Resposta
	err := runErr
	if err == nil {
		r, err = lerResposta(result)
	}
	if err != nil {
		s.Trabalho.Tentativas++
		s.Trabalho.Erro = err.Error()
		if !errors.Is(err, errSemMestre) {
			falha = err.Error()
			if s.Trabalho.Tentativas < MaxTentativas {
				return falha // the hub asks for the job again
			}
		}
		if epilogo {
			r = s.reservaEpilogo()
		} else {
			r = s.reserva(rng)
		}
		s.Reserva = true
	} else {
		s.Reserva = false
	}
	if epilogo {
		var pessoais []Batida
		for _, b := range r.Batidas {
			if b, ok := s.limpar(b); ok && len(pessoais) < 2*len(s.Jogadores)+2 {
				pessoais = append(pessoais, b)
			}
		}
		s.epilogo(pessoais)
		return falha
	}
	if !s.Reserva { // never the stand-in's answer: it quotes the players
		s.adivinharHora(r.Batidas)
	}
	s.aplicar(r)
	s.fecharRodada()
	return falha
}

// podeAvancar says the game master may still advance the clock in this chapter.
func (s *State) podeAvancar(id string) bool {
	r, ok := C.relogio(id)
	return !ok || r.PorCapitulo == 0 || s.Avancos[id] < r.PorCapitulo
}

func lerResposta(raw []byte) (Resposta, error) {
	var r Resposta
	t := strings.TrimSpace(string(raw))
	// Some models wrap JSON in a code fence or add a sentence around it.
	if i, j := strings.Index(t, "{"), strings.LastIndex(t, "}"); i >= 0 && j > i {
		t = t[i : j+1]
	}
	if err := json.Unmarshal([]byte(t), &r); err != nil {
		return r, fmt.Errorf("game master answer is not JSON: %w", err)
	}
	if len(r.Batidas) == 0 {
		return r, errors.New("game master answer has no beats")
	}
	return r, nil
}

func (s *State) presente(q string) bool {
	return slices.ContainsFunc(s.Palco.Presentes, func(p Presente) bool { return p.Quem == q })
}

func (s *State) cenarioValido(id string) bool {
	if slices.Contains(C.cenarios(), id) {
		return true
	}
	base, ok := strings.CutSuffix(id, "_noite")
	return ok && slices.Contains(C.Noite, base)
}

// quemValido is a cast id or a player's alias.
func (s *State) quemValido(q string) bool {
	if _, ok := C.NPCs[q]; ok {
		return true
	}
	return s.byAlias(q) != ""
}

// jogadorQueFala is the player whose character a line from the model speaks for, by alias or
// by the character's name, or "".
func (s *State) jogadorQueFala(b Batida) string {
	if _, ok := C.NPCs[b.Quem]; ok || b.Tipo != "fala" {
		return ""
	}
	if u := s.byAlias(b.Quem); u != "" {
		return u
	}
	quem := normalizar(strings.TrimSpace(b.Quem))
	for _, u := range s.Jogadores {
		if f := s.Fichas[u]; f != nil && normalizar(f.Nome) == quem {
			return u
		}
	}
	return ""
}

// palavrasDoJogador shows a line the model wrote for a player's character as the player's
// own words ("Kael: “…”"), when its words are part of what that player wrote this round;
// else "". The model tends to turn an action into speech, and dropping it would leave the
// cast answering a question nobody saw asked.
func (s *State) palavrasDoJogador(u, fala string) string {
	in, f := s.Intencoes[u], s.Fichas[u]
	t := strings.Trim(cleanText(fala, 280), ` "“”'`)
	if in == nil || in.Passou || f == nil {
		return ""
	}
	if p := palavras(t); utf8.RuneCountInString(p) < 8 || !strings.Contains(" "+palavras(in.Texto)+" ", " "+p+" ") {
		return ""
	}
	return fmt.Sprintf("%s: “%s”", f.Nome, t)
}

// palavras is a text's words alone, normalized, one space apart: "Professora, o que há?"
// is "professora o que ha".
func palavras(t string) string {
	return strings.Join(strings.FieldsFunc(normalizar(t), foraDaPalavra), " ")
}

// limpar checks one beat from the model; false drops it (empty, the dead speaking, or a
// player's character speaking words the player never wrote: only the players speak for
// their characters, and a line in the first person can't become narration).
func (s *State) limpar(b Batida) (Batida, bool) {
	if u := s.jogadorQueFala(b); u != "" {
		if b.Texto = s.palavrasDoJogador(u, b.Texto); b.Texto == "" {
			return b, false
		}
		b.Tipo, b.Quem = "narracao", ""
	}
	b.Texto = cleanText(b.Texto, 420)
	if b.Texto == "" || (b.Tipo == "fala" && s.morto(b.Quem)) {
		return b, false
	}
	if b.Tipo != "fala" || !s.quemValido(b.Quem) {
		b.Tipo, b.Quem = "narracao", ""
	}
	if b.Quem == "" || !slices.Contains(C.Estados, b.Estado) {
		b.Estado = ""
	}
	if !s.cenarioValido(b.Cenario) {
		b.Cenario = ""
	}
	if b.Hora != "dia" && b.Hora != "noite" {
		b.Hora = "" // a made-up hour keeps the one on stage
	}
	b.Cena = "" // cutscene pictures are for scripted beats only
	if !slices.Contains(C.Climas, b.Clima) {
		b.Clima = ""
	}
	if !slices.Contains(C.Efeitos, b.Efeito) {
		b.Efeito = ""
	}
	fora := func(q string) bool { return !s.quemValido(q) || s.morto(q) }
	b.Entra = slices.DeleteFunc(slices.Clone(b.Entra), fora)
	b.Sai = slices.DeleteFunc(slices.Clone(b.Sai), func(q string) bool { return !s.quemValido(q) })
	b.Rolagem, b.Atributo, b.Seq, b.Rodada = nil, "", 0, 0
	b.Antes = nil // the server says what the bars were, from the sheets
	return b, true
}

// adivinharHora fills in the hour of a model's answer that marks none, from narrations that
// say plainly that the day breaks or the night falls. An answer that marks the hour on a beat
// that plays is taken as it is, so a passing word never undoes the model's own call; an hour
// on a beat that doesn't play (one limpar drops, a line put in a player's mouth, one past the
// round's cap) turns nothing, so it can't keep the dawn the narration tells from being read. Only the model's answers are read
// this way: the stand-in quotes what the players wrote, and their words never turn the hour;
// scripted beats carry their own.
func (s *State) adivinharHora(bs []Batida) {
	_, cabem := s.batidasDaRodada() // as aplicar counts them: a beat past the cap never plays
	for _, b := range bs {
		if cabem == 0 {
			break
		}
		if x, ok := s.limpar(b); ok {
			if x.Hora != "" {
				return
			}
			cabem--
		}
	}
	for i, b := range bs {
		if b.Tipo != "fala" { // what limpar keeps as narration; a line of speech never turns the hour
			bs[i].Hora = horaDoTexto(b.Texto)
		}
	}
}

// horasDoTexto are phrases that tell the hour turning, as whole words of the normalized text.
// A mention of a time is not one ("de manhã", "madrugada", "meia-noite", "um novo dia", "até
// o amanhecer"): it often points to another moment ("volte de manhã"). The ones marked abre
// are times, not events, so they count only when they open a sentence and set its scene
// ("Ao amanhecer, os sinos tocam"); inside one they may point elsewhere too ("Lys promete
// voltar ao amanhecer", "o som que ouviu naquela noite").
var horasDoTexto = []struct {
	frase, hora string
	abre        bool
}{
	{"amanhece", "dia", false}, {"amanheceu", "dia", false},
	{"o dia nasce", "dia", false}, {"o dia nasceu", "dia", false}, {"nasce o dia", "dia", false},
	{"o sol nasce", "dia", false}, {"o sol nasceu", "dia", false}, {"nasce o sol", "dia", false},
	{"a manha chega", "dia", false}, {"a manha chegou", "dia", false}, {"chega a manha", "dia", false},
	{"os primeiros raios de sol", "dia", false}, {"os primeiros raios do sol", "dia", false},
	{"ao amanhecer", "dia", true}, {"ao raiar do dia", "dia", true}, {"ao nascer do sol", "dia", true}, {"na manha seguinte", "dia", true},
	{"anoitece", "noite", false}, {"anoiteceu", "noite", false},
	{"cai a noite", "noite", false}, {"caiu a noite", "noite", false}, {"a noite cai", "noite", false}, {"a noite caiu", "noite", false},
	{"a noite chega", "noite", false}, {"a noite chegou", "noite", false}, {"chega a noite", "noite", false},
	{"o sol se poe", "noite", false}, {"o sol se pos", "noite", false},
	{"ao anoitecer", "noite", true}, {"ao cair da noite", "noite", true}, {"ao por do sol", "noite", true}, {"naquela noite", "noite", true}, {"na noite seguinte", "noite", true},
}

// entreAspas is what someone says inside a narration: their words never turn the hour.
var entreAspas = regexp.MustCompile(`"[^"]*"|“[^”]*”|«[^»]*»`)

// fimDeFrase says the text ends a sentence.
func fimDeFrase(t string) bool {
	t = strings.TrimRight(t, ` "”»`)
	return strings.HasSuffix(t, ".") || strings.HasSuffix(t, "!") || strings.HasSuffix(t, "?") || strings.HasSuffix(t, "…")
}

// horaDoTexto is the hour a narration turns to, "" when it doesn't: the phrase that ends last
// wins ("A noite passa. Os primeiros raios de sol…" is day).
func horaDoTexto(texto string) string {
	t := entreAspas.ReplaceAllStringFunc(normalizar(texto), func(q string) string {
		if fimDeFrase(q) {
			return "." // the quote ended a sentence, so the next words open one
		}
		return " "
	})
	t = " " + strings.Join(strings.Fields(t), " ") + " "
	letra := func(c byte) bool { return c >= 'a' && c <= 'z' }
	hora, fim := "", 0
	for _, x := range horasDoTexto {
		for i := 0; ; {
			j := strings.Index(t[i:], x.frase)
			if j < 0 {
				break
			}
			j += i
			e := j + len(x.frase)
			abre := !x.abre || strings.TrimSpace(t[:j]) == "" || fimDeFrase(t[:j])
			if !letra(t[j-1]) && !letra(t[e]) && abre && e > fim {
				hora, fim = x.hora, e
			}
			i = j + 1
		}
	}
	return hora
}

// batidasDaRodada is how many beats the game master is asked for at most, and how many of its
// answer play (introductions come on top). A round is a moment, but each player's action
// needs its beat.
func (s *State) batidasDaRodada() (pede, cabem int) {
	n := len(s.Jogadores)
	return min(8, 4+n), min(14, 6+2*n)
}

// aplicar validates the game master's answer and plays it into the match.
func (s *State) aplicar(r Resposta) {
	// Only the beats that play count, so a blow told late isn't cut after dropped ones while
	// its damage stays.
	_, cabem := s.batidasDaRodada()
	for _, b := range r.Batidas {
		if cabem == 0 {
			break
		}
		if b, ok := s.limpar(b); ok {
			s.add(b)
			cabem--
		}
	}
	perda := map[string]int{}
	for i, m := range r.Mudancas {
		if i >= 12 {
			break
		}
		u := s.byAlias(m.Alvo)
		if u == "" {
			continue
		}
		f := s.Fichas[u]
		switch m.Tipo {
		case "vigor":
			v := max(-4, min(4, m.Valor))
			if v < 0 && perda[u]+v < -6 { // no more than 6 lost in one round
				v = -6 - perda[u]
			}
			novo := max(0, min(f.VigorMax, f.Vigor+v))
			if novo == f.Vigor {
				continue
			}
			perda[u] += novo - f.Vigor
			delta := novo - f.Vigor
			antes := f.barra()
			f.Vigor = novo
			txt := fmt.Sprintf("%s recupera %d de vigor.", f.Nome, delta)
			if delta < 0 {
				txt = fmt.Sprintf("%s perde %d de vigor", f.Nome, -delta)
				if f.Vigor == 0 {
					txt += " e cai, sem forças"
				}
				txt += ": " + cmp.Or(s.porque(m.Motivo), s.porqueDoDado(u))
			}
			s.add(Batida{Tipo: "mudanca", Quem: m.Alvo, Antes: antes, Texto: txt})
		case "item":
			it, ok := C.Itens[m.Item]
			if !ok {
				continue
			}
			if m.Valor >= 0 && len(f.Itens) < MaxItens {
				f.Itens = append(f.Itens, m.Item)
				s.add(Batida{Tipo: "mudanca", Quem: m.Alvo, Texto: fmt.Sprintf("%s recebe: %s.", f.Nome, strings.ToLower(it.Nome))})
			} else if j := slices.Index(f.Itens, m.Item); m.Valor < 0 && j >= 0 {
				f.Itens = slices.Delete(f.Itens, j, j+1)
				s.add(Batida{Tipo: "mudanca", Quem: m.Alvo, Texto: fmt.Sprintf("%s perde: %s.", f.Nome, strings.ToLower(it.Nome))})
			}
		case "afinidade":
			if _, ok := C.NPCs[m.NPC]; !ok {
				continue
			}
			if s.Afinidade[m.NPC] == nil {
				s.Afinidade[m.NPC] = map[string]int{}
			}
			s.Afinidade[m.NPC][m.Alvo] = max(-5, min(5, s.Afinidade[m.NPC][m.Alvo]+max(-1, min(1, m.Valor))))
		}
	}
	k := C.Capitulos[s.Capitulo]
	for _, id := range r.Flags {
		f, ok := k.flag(id)
		if !ok || s.temFlag(id) || !s.conds(f.Se) || (f.Fim && s.fim() != "") { // one way out of a chapter
			continue
		}
		s.marcar(id)
	}
	// The world moves a step at a time: one point per clock or faction a round.
	feitos := map[string]bool{}
	for i, a := range r.Relogios {
		if i < 4 && !feitos["r:"+a.ID] {
			feitos["r:"+a.ID] = true
			v := max(-1, min(1, a.Valor))
			if v > 0 && !s.podeAvancar(a.ID) {
				continue
			}
			antes := s.Relogios[a.ID]
			s.mexerRelogio(a.ID, v)
			if v > 0 && s.Relogios[a.ID] > antes {
				if s.Avancos == nil {
					s.Avancos = map[string]int{}
				}
				s.Avancos[a.ID]++
			}
		}
	}
	for i, a := range r.Reputacao {
		if i < 4 && !feitos["f:"+a.ID] {
			feitos["f:"+a.ID] = true
			s.mexerReputacao(a.ID, max(-1, min(1, a.Valor)))
		}
	}
	for i, d := range r.Destinos {
		if i < 3 {
			s.mudarDestino(d.NPC, d.Destino)
		}
	}
	if t := cleanText(r.Resumo, 500); t != "" {
		s.Resumos = append(s.Resumos, t)
		if len(s.Resumos) > MaxResumos {
			s.Resumos = slices.Clone(s.Resumos[len(s.Resumos)-MaxResumos:])
		}
	}
	if t := cleanText(r.Gancho, 220); t != "" {
		s.Gancho = t
	}
	s.Sugestoes = nil
	for _, t := range r.Sugestoes {
		if t = cleanText(t, 70); t != "" && len(s.Sugestoes) < 3 {
			s.Sugestoes = append(s.Sugestoes, t)
		}
	}
}

// ---- the prompt ----

// regrasDoMestre are the game master's rules. The dice bands come from Faixas, so the master
// reads the same thresholds and meanings the players see.
var regrasDoMestre = `Escreva SEMPRE em português do Brasil, no tom de um RPG de fantasia (aventura, mistério, humor leve; nada explícito).
Os jogadores escrevem o que fazem; o servidor rola 2d6 + atributo e diz o resultado:
` + faixasDoMestre() + `
Ações sem teste acontecem, mas não resolvem perigos sozinhas.

Como um bom mestre de mesa:
- Os jogadores decidem o que os personagens deles fazem, pensam, sentem e falam; você decide como o mundo responde. Nunca escreva falas dos personagens dos jogadores ("quem" é sempre alguém do elenco) nem decida o próximo passo deles: narre a ação de cada um como o jogador escreveu, em terceira pessoa.
- Apresente situações, não soluções. Todo problema tem vários jeitos de resolver (lutar, convencer, enganar, estudar, se esgueirar, usar magia): aceite o plano dos jogadores e faça-o valer.
- Se eles saírem do roteiro, siga-os: improvise com os lugares e o elenco listados. Não bloqueie; deixe o mundo reagir (as ameaças avançam, alguém percebe).
- Quando alguém falha ou hesita, faça um movimento de mestre: mostrar sinais de uma ameaça, causar dano, tirar ou quebrar algo, oferecer uma oportunidade com custo, revelar uma verdade incômoda, separar o grupo, pôr alguém querido em perigo, avançar um relógio.
- O elenco tem vontade própria: cada um quer algo, lembra do que os jogadores fizeram (afinidade) e age de acordo. Aliados podem virar inimigos, e inimigos, aliados.
- Use as motivações e os laços dos personagens dos jogadores: crie cenas que os testem.
- Termine cada rodada numa situação aberta, com uma pergunta aos jogadores.

Ritmo:
- Uma rodada é um momento: conte o resultado das ações desta rodada e a reação imediata do mundo, e pare. No máximo uma novidade por rodada (alguém chega, algo é descoberto, um perigo aparece).
- Não pule o tempo nem leve o grupo a outro lugar se os jogadores não pediram (dormir, esperar, viajar, ir até lá). A única exceção é o dia num lugar (só de noite), explicada abaixo.
- Descreva antes de agir: quando o lugar muda, a primeira batida é uma narração que mostra o lugar. O cenário muda numa narração, nunca numa fala.
- A história tem hora: quando amanhecer ou anoitecer, marque "hora" na batida em que isso acontece. Os lugares marcados (só de noite) não têm imagem de dia. Se for de dia num deles, porque os jogadores vão até lá ou porque amanhece ali, mostre o grupo num lugar vizinho que tenha imagem de dia: ponha o id dele em "cenario" e conte a cena ali.
- Quem está marcado NOVO ainda não foi visto pelo grupo. Antes da primeira fala dessa pessoa, apresente-a numa narração com o id dela em "entra": o nome, a aparência da apresentação listada (é como ela aparece na tela; não invente outra) e o que ela está fazendo. O grupo só sabe o nome de quem já foi apresentado.
- Papel, jeito, segredos e destinos do elenco são anotações suas: o grupo só sabe o que as batidas mostraram. Revele os segredos aos poucos, ao longo de vários capítulos, e só quando os jogadores investigarem.

Escrita:
- Português correto e natural; frases curtas e concretas, com o que se vê, se ouve e se sente.
- Cada batida traz algo novo: não repita a anterior nem explique o que a cena já mostrou.
- Cada pessoa do elenco fala do seu jeito.

O mundo muda com as ações dos jogadores, e você registra isso:
- flags: marque só quando o fato acontecer nas batidas desta rodada. As FINAIS encerram o capítulo, cada uma de um jeito, e abrem caminhos diferentes. Quem decide qual acontece são as ações dos jogadores, não você.
- relogios: ameaças. Avance (+1) quando os jogadores falham, ignoram um perigo ou perdem tempo; recue (-1) quando agem contra ela com sucesso. Quando um relógio enche, a consequência acontece.
- reputacao: facções que lembram do grupo. +1 ou -1 quando uma ação as ajuda ou as prejudica.
- destinos: o que acontece com alguém do elenco (virar aliado, ser preso, morrer…). Só mude quando acontecer na história; quem morre não volta.
- Dano: no máximo 4 de vigor por mudança, e só em falhas ou parciais arriscadas. Toda perda de vigor aparece antes nas batidas (o golpe, a queda, o feitiço que se volta contra quem o lançou). Toda mudança de vigor leva "motivo": curto, só com a primeira letra minúscula e os nomes próprios com maiúscula, como "a rajada do mago sombrio" ou "o empurrão de Dario"; os jogadores o leem logo depois das batidas.
- Use só os ids listados (elenco, jogadores, cenários, estados, climas, efeitos, itens, flags, relógios, facções, destinos).`

// faixasDoMestre are the dice bands as the master's rules tell them, the best first, with
// how to tell each one.
func faixasDoMestre() string {
	como := map[string]string{
		"parcial": " (uma escolha difícil, uma complicação ou um preço)",
		"falha":   ". Uma falha nunca para a história: empurra para um lugar pior e mais interessante",
	}
	var ls []string
	for _, f := range slices.Backward(Faixas) {
		ls = append(ls, fmt.Sprintf("- %s (%s): %s%s", f.ID, f.Faixa, f.Sentido, como[f.ID]))
	}
	return strings.Join(ls, ";\n") + "."
}

func (s *State) prompt() (sistema, usuario string) {
	k := C.Capitulos[s.Capitulo]
	pede, _ := s.batidasDaRodada()
	var b strings.Builder
	fmt.Fprintf(&b, `Você é o mestre de uma campanha de RPG de mesa jogada por amigos no celular: "%s".
%s

%s

Responda SOMENTE um objeto JSON neste formato:
{"batidas":[{"tipo":"narracao|fala","quem":"id do elenco (só em fala; nunca um jogador)","texto":"...","estado":"%s","cenario":"id do lugar (só quando o lugar muda)","hora":"dia|noite (só na batida em que amanhece ou anoitece)","clima":"%s","efeito":"%s","entra":["ids que entram em cena"],"sai":["ids que saem"]}],
 "mudancas":[{"tipo":"vigor|item|afinidade","alvo":"j1","valor":-2,"item":"id","npc":"id","motivo":"o que causou, curto; só a primeira letra minúscula, nomes próprios com maiúscula (obrigatório no vigor)"}],
 "flags":["flag"],
 "relogios":[{"id":"relógio","valor":1,"motivo":"..."}],
 "reputacao":[{"id":"facção","valor":-1,"motivo":"..."}],
 "destinos":[{"npc":"id","destino":"id"}],
 "resumo":"o que aconteceu nesta rodada, em 1 ou 2 frases",
 "gancho":"a situação agora, como uma pergunta aos jogadores",
 "sugestoes":["até 3 ideias curtas e diferentes entre si do que fazer"]}
Escreva de 3 a %d batidas.`, C.Titulo, C.Premissa, regrasDoMestre, strings.Join(C.Estados, "|"), strings.Join(C.Climas, "|"), strings.Join(C.Efeitos, "|"), pede)
	sistema = b.String()

	b.Reset()
	fmt.Fprintf(&b, "CAPÍTULO %d: %s\n%s\nObjetivo: %s\nPistas que podem surgir: %s\n", s.Numero, k.Titulo, k.Resumo, k.Objetivo, strings.Join(k.Pistas, " | "))
	b.WriteString("SEGREDOS (só você sabe; revele aos poucos, pelas pistas e pelas escolhas dos jogadores):\n")
	for _, x := range append(slices.Clone(C.Segredos), k.Segredos...) {
		fmt.Fprintf(&b, "- %s\n", x)
	}
	b.WriteString("\nFLAGS DO CAPÍTULO (marque quando acontecer; as FINAIS encerram o capítulo, cada uma de um jeito, e abrem caminhos diferentes):\n")
	for _, f := range k.Flags {
		if !s.conds(f.Se) && !s.temFlag(f.ID) {
			continue
		}
		marca := ""
		if f.Fim {
			marca = " [FINAL]"
		}
		if s.temFlag(f.ID) {
			marca += " (já aconteceu)"
		}
		fmt.Fprintf(&b, "- %s: %s%s\n", f.ID, f.Desc, marca)
	}
	// A chapter that runs out of rounds is closed by the server, with a line that fits any end:
	// the master gets to close it first.
	switch {
	case s.RodadasNo >= MaxRodadasCapitulo-1:
		b.WriteString("Esta é a última rodada do capítulo: mostre nas batidas um dos finais que as ações dos jogadores apontam e marque a flag FINAL dele.\n")
	case s.RodadasNo >= 6:
		b.WriteString("O capítulo já está longo: nas próximas rodadas, leve a cena a um dos finais que as ações dos jogadores apontam. Mostre o fato nas batidas antes de marcar a flag FINAL.\n")
	}
	if len(s.Flags) > 0 {
		fmt.Fprintf(&b, "Já aconteceu na campanha: %s\n", strings.Join(s.Flags, ", "))
	}

	b.WriteString("\nO MUNDO\nRelógios (ameaças):\n")
	for _, r := range C.Relogios {
		estado := fmt.Sprintf("%d/%d", s.Relogios[r.ID], r.Tamanho)
		if slices.Contains(s.Disparados, r.ID) {
			estado = "JÁ ACONTECEU"
		}
		regra := ""
		if r.PorCapitulo > 0 && !slices.Contains(s.Disparados, r.ID) {
			regra = fmt.Sprintf(" Você pode avançá-lo no máximo %d vez por capítulo.", r.PorCapitulo)
			if !s.podeAvancar(r.ID) {
				regra = " Neste capítulo ele já avançou o que podia: agora só recua."
			}
		}
		fmt.Fprintf(&b, "- %s (%s): %s. %s%s\n", r.ID, r.Nome, estado, r.Desc, regra)
	}
	b.WriteString("Reputação do grupo (−3 a 3): ")
	var reps []string
	for _, f := range C.Faccoes {
		reps = append(reps, fmt.Sprintf("%s (%s) %+d", f.ID, f.Nome, s.Reputacao[f.ID]))
	}
	b.WriteString(strings.Join(reps, ", ") + "\n")

	b.WriteString("\nELENCO NESTE CAPÍTULO (id: nome, papel; jeito; rostos além do neutro; destino):\n")
	elenco := slices.Clone(k.NPCs)
	for _, p := range s.Palco.Presentes {
		if _, ok := C.NPCs[p.Quem]; ok && !slices.Contains(elenco, p.Quem) {
			elenco = append(elenco, p.Quem)
		}
	}
	// The party hasn't met whoever is marked NOVO: the game master introduces them first, by
	// the look their portrait shows. That introduction is public: the server plays it as is
	// when the master doesn't say who they are.
	novo := func(id, marca string) string {
		if s.conhece(id) {
			return ""
		}
		return fmt.Sprintf(" [%s; apresentação: %s]", marca, C.NPCs[id].Apresentacao)
	}
	for _, id := range elenco {
		n := C.NPCs[id]
		fmt.Fprintf(&b, "- %s: %s, %s; %s; rostos: %s%s%s\n", id, n.Nome, n.Papel, n.Personalidade, strings.Join(n.Estados, ", "), s.destinoTexto(id), novo(id, "NOVO: o grupo ainda não conhece"))
	}
	var outros []string
	for _, id := range slices.Sorted(maps.Keys(C.NPCs)) {
		if !slices.Contains(elenco, id) {
			n := C.NPCs[id]
			outros = append(outros, fmt.Sprintf("%s (%s, %s%s)%s", id, n.Nome, n.Papel, s.destinoTexto(id), novo(id, "NOVO")))
		}
	}
	fmt.Fprintf(&b, "OUTROS QUE PODEM APARECER SE FIZER SENTIDO: %s\n", strings.Join(outros, "; "))

	// Places go by id alone: the server picks the day or the night picture by the hour.
	cen := func(ids []string) string {
		var out []string
		for _, c := range ids {
			if slices.Contains(C.SoNoite, c) {
				c += " (só de noite)"
			}
			out = append(out, c)
		}
		return strings.Join(out, ", ")
	}
	var longe []string
	for _, c := range C.cenarios() {
		if !slices.Contains(k.Cenarios, c) {
			longe = append(longe, c)
		}
	}
	fmt.Fprintf(&b, "\nLUGARES DO CAPÍTULO (ids; o servidor mostra a imagem de dia ou de noite conforme a hora): %s\nOUTROS LUGARES (se os jogadores forem até lá): %s", cen(k.Cenarios), cen(longe))
	itens := slices.Sorted(maps.Keys(C.Itens))
	fmt.Fprintf(&b, "\nITENS (ids): %s\n\n", strings.Join(itens, ", "))

	b.WriteString("JOGADORES:\n")
	for _, u := range s.Jogadores {
		f := s.Fichas[u]
		if f == nil {
			continue
		}
		k, _ := C.classe(f.Classe)
		var attrs []string
		for _, a := range C.Atributos {
			attrs = append(attrs, fmt.Sprintf("%s %+d", a.Nome, f.Attrs[a.ID]))
		}
		fmt.Fprintf(&b, "- %s: %s, %s da %s; vigor %d/%d; %s; itens: %s\n", s.alias(u), f.Nome, k.Nome, C.Casas[f.Casa].Nome, f.Vigor, f.VigorMax, strings.Join(attrs, ", "), strings.Join(f.Itens, ", "))
		if m, ok := C.motivacao(f.Motivacao); ok {
			fmt.Fprintf(&b, "  motivação: %s (%s)\n", m.Nome, m.Desc)
		}
		if f.Laco != "" {
			fmt.Fprintf(&b, "  já conhecia %s antes de chegar a Vel Aster\n", C.NPCs[f.Laco].Nome)
		}
		for _, npc := range slices.Sorted(maps.Keys(s.Afinidade)) {
			if v := s.Afinidade[npc][s.alias(u)]; v != 0 {
				fmt.Fprintf(&b, "  %s pensa %s dele(a) (%+d)\n", C.NPCs[npc].Nome, map[bool]string{true: "bem", false: "mal"}[v > 0], v)
			}
		}
	}

	b.WriteString("\nA HISTÓRIA ATÉ AQUI:\n")
	for _, r := range s.Resumos[max(0, len(s.Resumos)-8):] {
		fmt.Fprintf(&b, "- %s\n", r)
	}
	b.WriteString("\nÚLTIMAS BATIDAS:\n")
	s.escreverUltimas(&b, 14)
	presentes := make([]string, 0, len(s.Palco.Presentes))
	for _, p := range s.Palco.Presentes {
		presentes = append(presentes, p.Quem)
	}
	fmt.Fprintf(&b, "\nEM CENA AGORA: cenário %s, de %s; presentes: %s\n", C.lugar(s.Palco.Cenario), s.hora(), strings.Join(presentes, ", "))

	fmt.Fprintf(&b, "\nAÇÕES DA RODADA %d:\n", s.Rodada)
	for _, u := range s.Jogadores {
		in := s.Intencoes[u]
		f := s.Fichas[u]
		if in == nil || f == nil {
			continue
		}
		switch {
		case in.Passou:
			fmt.Fprintf(&b, "- %s (%s) observa, sem agir.\n", s.alias(u), f.Nome)
		case in.Rolagem != nil:
			// The players read the band and its meaning on screen: the narration has to agree.
			fx := faixa(in.Rolagem.Resultado)
			fmt.Fprintf(&b, "- %s (%s): \"%s\" — testou %s: %d, %s (%s): %s; a narração precisa mostrar isso.\n", s.alias(u), f.Nome, in.Texto, C.atributoNome(in.Atributo), in.Rolagem.Total, in.Rolagem.Resultado, fx.Faixa, fx.Sentido)
		default:
			fmt.Fprintf(&b, "- %s (%s): \"%s\" — sem teste.\n", s.alias(u), f.Nome, in.Texto)
		}
	}
	return sistema, b.String()
}

// destinoTexto is a cast member's fate for the prompt: the current one and the possible ones.
func (s *State) destinoTexto(id string) string {
	n := C.NPCs[id]
	if s.morto(id) {
		return "; MORTO(A): não aparece mais"
	}
	if len(n.Destinos) == 0 {
		return ""
	}
	var ds []string
	for _, d := range n.Destinos {
		if d.Desde == 0 || s.Numero >= d.Desde {
			ds = append(ds, fmt.Sprintf("%s = %s", d.ID, d.Desc))
		}
	}
	atual := "nenhum ainda"
	if d := s.Destinos[id]; d != "" {
		atual = d
	}
	if len(ds) == 0 {
		return "; destino: " + atual
	}
	return fmt.Sprintf("; destino: %s (possíveis: %s)", atual, strings.Join(ds, "; "))
}

func (s *State) escreverUltimas(b *strings.Builder, n int) {
	for _, x := range s.Batidas[max(0, len(s.Batidas)-n):] {
		switch x.Tipo {
		case "fala":
			fmt.Fprintf(b, "%s: \"%s\"\n", s.nomeDe(x.Quem), x.Texto)
		case "narracao", "mudanca", "capitulo":
			fmt.Fprintf(b, "(%s)\n", x.Texto)
		}
	}
}

// promptEpilogo asks for each character's last page, once the ending is decided.
func (s *State) promptEpilogo() (sistema, usuario string) {
	sistema = fmt.Sprintf(`Você é o mestre de uma campanha de RPG de mesa jogada por amigos no celular: "%s". A campanha terminou.
Escreva SEMPRE em português do Brasil, com frases curtas e vivas; nada explícito.
Escreva o epílogo pessoal de cada personagem dos jogadores: o que foi feito dele(a) depois, à luz do final, da motivação dele(a), das pessoas com quem criou laços e do que fez na campanha. Uma ou duas batidas por personagem (narração; uma fala curta de alguém do elenco é bem-vinda), e uma batida final que feche a história do grupo.
Não contradiga o final nem os destinos do elenco. Não invente o que os jogadores sentiram além do que a história mostra; conte o que o mundo viu.
Responda SOMENTE um objeto JSON: {"batidas":[{"tipo":"narracao|fala","quem":"id do elenco (só em fala)","texto":"...","estado":"%s"}],"resumo":"","gancho":""}`,
		C.Titulo, strings.Join(C.Estados, "|"))
	var b strings.Builder
	e, m := s.desfecho()
	fmt.Fprintf(&b, "O FINAL: %s", e.Titulo)
	bs := slices.Clone(e.Batidas)
	if m.Sub != "" && !e.SemExtras {
		fmt.Fprintf(&b, " · %s", m.Sub)
		bs = append(bs, m.Batidas...)
	}
	b.WriteString("\n")
	for _, x := range bs {
		fmt.Fprintf(&b, "- %s\n", x.Texto)
	}
	b.WriteString("\nDESTINOS DO ELENCO:\n")
	for _, id := range slices.Sorted(maps.Keys(s.Destinos)) {
		fmt.Fprintf(&b, "- %s (%s): %s\n", id, C.NPCs[id].Nome, s.Destinos[id])
	}
	b.WriteString("\nA CAMPANHA:\n")
	for _, r := range s.Resumos {
		fmt.Fprintf(&b, "- %s\n", r)
	}
	fmt.Fprintf(&b, "Fatos: %s\n\nOS PERSONAGENS:\n", strings.Join(s.Flags, ", "))
	for _, u := range s.Jogadores {
		f := s.Fichas[u]
		if f == nil {
			continue
		}
		k, _ := C.classe(f.Classe)
		m, _ := C.motivacao(f.Motivacao)
		fmt.Fprintf(&b, "- %s, %s da %s; motivação: %s", f.Nome, k.Nome, C.Casas[f.Casa].Nome, m.Nome)
		if f.Laco != "" {
			fmt.Fprintf(&b, "; já conhecia %s", C.NPCs[f.Laco].Nome)
		}
		if f.Vigor == 0 {
			b.WriteString("; terminou caído(a)")
		}
		b.WriteString("\n")
		for _, npc := range slices.Sorted(maps.Keys(s.Afinidade)) {
			if v := s.Afinidade[npc][s.alias(u)]; v != 0 {
				fmt.Fprintf(&b, "  %s pensa %s dele(a) (%+d)\n", C.NPCs[npc].Nome, map[bool]string{true: "bem", false: "mal"}[v > 0], v)
			}
		}
	}
	b.WriteString("\nÚLTIMAS BATIDAS:\n")
	s.escreverUltimas(&b, 10)
	return sistema, b.String()
}

func (s *State) nomeDe(q string) string {
	if n, ok := C.NPCs[q]; ok {
		return n.Nome
	}
	if u := s.byAlias(q); u != "" && s.Fichas[u] != nil {
		return s.Fichas[u].Nome
	}
	return q
}

// porque is the master's reason for a loss of vigor, as the end of the beat that shows it
// ("Kael perde 2 de vigor: o feitiço volta contra ele."), so a bar never drops without a
// why, even when the narration left it out. It carries on that sentence: the first letter
// is lowercase, and the story's names have their capitals ("o empurrão de Dario"), however
// the master wrote them.
func (s *State) porque(motivo string) string {
	t := strings.TrimRight(cleanText(motivo, 100), ".!?;:, ")
	if t == "" {
		return ""
	}
	for _, r := range t { // just the first letter
		t = strings.ToLower(string(r)) + t[len(string(r)):]
		break
	}
	t = s.comMaiusculas(t)
	if strings.HasSuffix(t, "…") { // cut short by cleanText
		return t
	}
	return t + "."
}

// porqueDoDado is the reason for a loss the master left without one: the player's roll this
// round, when it failed or cost something, else the danger itself. No bar drops without a
// why, and the roll's beat already told what it meant.
func (s *State) porqueDoDado(u string) string {
	if in := s.Intencoes[u]; in != nil && in.Rolagem != nil {
		switch in.Rolagem.Resultado {
		case "falha":
			return fmt.Sprintf("a falha no teste de %s sai cara.", C.atributoNome(in.Atributo))
		case "parcial":
			return fmt.Sprintf("o custo do sucesso no teste de %s.", C.atributoNome(in.Atributo))
		}
	}
	return "o perigo cobra seu preço."
}

// comMaiusculas writes the story's names in t the way the story does, whole words only and
// whatever the case and accents: the cast whose introduction writes their name that way
// ("Mestre Odo", or "Odo"; "um cultista" is no name), the characters, the houses, the Crown
// and Vel Aster.
func (s *State) comMaiusculas(t string) string {
	nomes := []string{"Vel Aster", "Coroa Partida", "Coroa", "Arauto"}
	for _, n := range C.NPCs {
		nome := strings.TrimPrefix(n.Nome, "O ")
		if !strings.Contains(n.Apresentacao, nome) {
			continue
		}
		nomes = append(nomes, nome)
		if ps := strings.Fields(nome); len(ps) > 1 && slices.Contains(titulos, normalizar(ps[0])) {
			nomes = append(nomes, strings.Join(ps[1:], " "))
		}
	}
	for _, c := range C.Casas {
		nomes = append(nomes, c.Nome)
	}
	for _, f := range s.Fichas {
		if f != nil {
			nomes = append(nomes, f.Nome)
		}
	}
	// The longer name first: "a coroa partida" is the Coroa Partida, not the Coroa.
	slices.SortStableFunc(nomes, func(a, b string) int {
		return len(strings.FieldsFunc(b, foraDaPalavra)) - len(strings.FieldsFunc(a, foraDaPalavra))
	})
	// partes alternates what lies between words and the words: between, word, …, between.
	var partes []string
	inicio, palavra := 0, false
	for i, r := range t {
		if dentro := !foraDaPalavra(r); dentro != palavra {
			partes = append(partes, t[inicio:i])
			inicio, palavra = i, dentro
		}
	}
	partes = append(partes, t[inicio:])
	if palavra {
		partes = append(partes, "")
	}
	// e says the name's words ws are the words from partes[k] on, one space apart.
	e := func(k int, ws []string) bool {
		for m, w := range ws {
			if k+2*m >= len(partes) || normalizar(partes[k+2*m]) != normalizar(w) || m > 0 && strings.TrimSpace(partes[k+2*m-1]) != "" {
				return false
			}
		}
		return true
	}
	for k := 1; k < len(partes); k += 2 {
		for _, nome := range nomes {
			if ws := strings.FieldsFunc(nome, foraDaPalavra); len(ws) > 0 && e(k, ws) {
				for m, w := range ws {
					partes[k+2*m] = w
				}
				k += 2 * (len(ws) - 1)
				break
			}
		}
	}
	return strings.Join(partes, "")
}

// foraDaPalavra is what separates words: anything but a letter or a digit.
func foraDaPalavra(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }

// ---- the stand-in ----

// semAcento lowercases and drops Portuguese accents, so "Diretora" matches "diretora".
var semAcento = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "é", "e", "ê", "e", "í", "i", "ó", "o", "ô", "o", "õ", "o", "ú", "u", "ü", "u", "ç", "c")

func normalizar(t string) string { return semAcento.Replace(strings.ToLower(t)) }

func menciona(texto string, palavras []string) int {
	n := 0
	for _, p := range palavras {
		if strings.Contains(texto, normalizar(p)) {
			n++
		}
	}
	return n
}

// escolherFim is the way out of the chapter the players' deeds point to: the words they
// used count most, then how the dice went. Ties go to the first in the campaign's order.
func (s *State) escolherFim() string {
	var textos strings.Builder
	boas, ruins := 0, 0
	for _, x := range s.Registro {
		textos.WriteString(normalizar(x.Texto) + " ")
		switch x.Resultado {
		case "sucesso":
			boas++
		case "falha":
			ruins++
		}
	}
	sorte := max(-4, min(4, boas-ruins))
	melhor, pontos := "", 0
	for _, f := range C.Capitulos[s.Capitulo].Flags {
		if !f.Fim || f.ID == "derrota" || !s.conds(f.Se) {
			continue
		}
		p := 5 * menciona(textos.String(), f.Palavras)
		switch f.Sorte {
		case "boa":
			p += sorte
		case "ruim":
			p -= sorte
		}
		if melhor == "" || p > pontos {
			melhor, pontos = f.ID, p
		}
	}
	return melhor
}

// RodadasReserva is how many rounds the stand-in plays in a chapter before it closes it (from
// the next one on), so even a story told without a model has room to breathe.
const RodadasReserva = 3

// reserva tells a round without a model: each action gets a beat that follows its dice,
// someone reacts (see quemReage), what the players wrote can make things happen, failures
// feed the chapter's threat, and after a few rounds the chapter ends the way the party's
// deeds point to.
func (s *State) reserva(rng *rand.Rand) Resposta {
	var r Resposta
	k := C.Capitulos[s.Capitulo]
	var textos strings.Builder
	sucessos, falhas := 0, 0
	for _, u := range s.Jogadores {
		in, f := s.Intencoes[u], s.Fichas[u]
		if in == nil || f == nil || in.Passou {
			continue
		}
		textos.WriteString(normalizar(in.Texto) + " ")
		res := "sem teste"
		if in.Rolagem != nil {
			res = in.Rolagem.Resultado
		}
		var t string
		switch res {
		case "sucesso":
			sucessos++
			t = pick(rng, []string{"%s consegue: \"%s\". Funciona melhor do que o esperado.", "Com firmeza, %s faz o que queria: \"%s\".", "\"%s\": %s acerta em cheio."})
		case "parcial":
			t = pick(rng, []string{"%s consegue — \"%s\" —, mas algo sai do controle no processo.", "Dá certo, por pouco: \"%s\". %s paga um preço por isso."})
		case "falha":
			falhas++
			// Each failure comes with the reason its damage gives.
			i := rng.IntN(2)
			t = []string{"%s tenta: \"%s\". Não dá certo, e a situação piora.", "\"%s\" — %s erra, e alguém percebe."}[i]
			r.Mudancas = append(r.Mudancas, Mudanca{Tipo: "vigor", Alvo: s.alias(u), Valor: -1 - rng.IntN(2), Motivo: []string{"a tentativa sai cara", "o erro cobra seu preço"}[i]})
		default:
			t = "%s: \"%s\"."
		}
		if strings.HasPrefix(t, "\"%s\"") || strings.HasPrefix(t, "Dá certo") {
			t = fmt.Sprintf(t, in.Texto, f.Nome)
		} else {
			t = fmt.Sprintf(t, f.Nome, in.Texto)
		}
		r.Batidas = append(r.Batidas, Batida{Tipo: "narracao", Texto: t})
	}
	vivos := s.quemReage(k)
	if len(vivos) > 0 {
		npc := vivos[rng.IntN(len(vivos))]
		// The line goes by the round, so nobody says the same thing twice in a chapter.
		r.Batidas = append(r.Batidas, Batida{Tipo: "fala", Quem: npc, Estado: pick(rng, []string{"neutro", "surpreso", "determinado"}), Entra: []string{npc}, Texto: reacoes[s.Rodada%len(reacoes)]})
	}
	// What the players wrote can make things happen; otherwise the story takes its next step,
	// though not in the round that closes the chapter: that step is set without a beat, and
	// later preludes would remember a scene nobody played.
	for _, f := range k.Flags {
		if !f.Fim && !s.temFlag(f.ID) && s.conds(f.Se) && menciona(textos.String(), f.Palavras) > 0 && len(r.Flags) < 2 {
			r.Flags = append(r.Flags, f.ID)
		}
	}
	if len(r.Flags) == 0 && s.RodadasNo < RodadasReserva {
		for _, f := range k.Flags {
			if !f.Fim && !s.temFlag(f.ID) && s.conds(f.Se) {
				r.Flags = []string{f.ID}
				break
			}
		}
	}
	if k.Relogio != "" {
		switch {
		case falhas > 0:
			r.Relogios = []Ajuste{{ID: k.Relogio, Valor: 1}}
		case sucessos >= 2:
			r.Relogios = []Ajuste{{ID: k.Relogio, Valor: -1}}
		}
	}
	// How the chapter ended is told by its flag's closing beats (see fecharRodada).
	if s.RodadasNo >= RodadasReserva {
		if f := s.escolherFim(); f != "" {
			r.Flags = append(r.Flags, f)
		}
	}
	if len(r.Batidas) == 0 {
		r.Batidas = []Batida{{Tipo: "narracao", Texto: "Por um instante, tudo fica em silêncio. Algo está para acontecer."}}
	}
	r.Gancho = k.Objetivo
	r.Resumo = fmt.Sprintf("Rodada %d do capítulo %d.", s.Rodada, s.Numero)
	return r
}

// reacoes are the stand-in's answers to the party, one a round: as many as a chapter has
// rounds at most, and fit for anyone of the cast.
var reacoes = []string{
	"Isso não vai ficar assim. Vamos em frente.",
	"Vocês viram aquilo? Tem alguma coisa errada aqui.",
	"Fiquem perto. Isso ainda não acabou.",
	"Hum. Interessante. Muito interessante.",
	"Cuidado. Nem tudo aqui é o que parece.",
	"Pensem bem no próximo passo. Aqui, cada passo conta.",
	"Ainda é cedo para contar vitória.",
	"Se vão fazer isso, façam direito.",
	"Alguém mais ouviu isso?",
	"Cada escolha tem um preço. Lembrem-se disso.",
	"Devagar. Pressa aqui custa caro.",
	"Então é assim que vai ser.",
}

// quemReage is who may answer the party in a stand-in round: the cast on stage; if nobody
// is, someone of the chapter the party already met; only then anyone of the chapter (who
// is introduced first, like any newcomer). The lines are an ally's, so the party's enemies
// never say them; with nobody else, nobody answers.
func (s *State) quemReage(k Capitulo) []string {
	fora := func(id string) bool {
		// A captured Elara is the Arauto's prisoner until the party frees her.
		preso := id == "elara" && s.temFlag("elara_capturada") && !s.temFlag("elara_libertada")
		return s.morto(id) || preso || slices.Contains(hostis, id)
	}
	var palco []string
	for _, p := range s.Palco.Presentes {
		if _, ok := C.NPCs[p.Quem]; ok && !fora(p.Quem) {
			palco = append(palco, p.Quem)
		}
	}
	if len(palco) > 0 {
		return palco
	}
	vivos := slices.DeleteFunc(slices.Clone(k.NPCs), fora)
	if conhecidos := slices.DeleteFunc(slices.Clone(vivos), func(id string) bool { return !s.conhece(id) }); len(conhecidos) > 0 {
		return conhecidos
	}
	return vivos
}

// hostis are the cast who stand against the party: the Arauto and those who serve him, the
// enemy soldiers, the road's bandits, the beast, and the count who betrays the academy.
var hostis = []string{"arauto", "cavaleiro_negro", "mago_sombrio", "cultista", "soldado", "bandido", "chefe_bandido", "fera", "vharos"}

// reservaEpilogo is each character's last page without a model: what drove them, and who
// stood by them.
func (s *State) reservaEpilogo() Resposta {
	var r Resposta
	for _, u := range s.Jogadores {
		f := s.Fichas[u]
		if f == nil {
			continue
		}
		m, _ := C.motivacao(f.Motivacao)
		t := fmt.Sprintf(cmp.Or(m.Fim, "%s seguiu seu caminho, levando Vel Aster consigo."), f.Nome)
		amigo, melhor := "", 1
		for _, npc := range slices.Sorted(maps.Keys(s.Afinidade)) {
			if v := s.Afinidade[npc][s.alias(u)]; v > melhor && !s.morto(npc) {
				amigo, melhor = npc, v
			}
		}
		if amigo != "" {
			t += fmt.Sprintf(" %s nunca esqueceu o que viveram juntos.", C.NPCs[amigo].Nome)
		}
		r.Batidas = append(r.Batidas, Batida{Tipo: "narracao", Texto: t})
	}
	r.Batidas = append(r.Batidas, Batida{Tipo: "narracao", Texto: "E assim termina esta história de Vel Aster. Outras escolhas teriam contado outra."})
	return r
}

func pick(rng *rand.Rand, xs []string) string { return xs[rng.IntN(len(xs))] }
