package velaster

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"
)

// The game master. Each round becomes one background job (games.Worker): the server
// writes what the model needs to know (the chapter, the cast in play, the party, the story
// so far, this round's actions and dice) and the model answers with beats and changes in
// JSON. Nothing from the answer is trusted: unknown people, places, items and flags are
// dropped, damage is capped, text is trimmed. If there's no model, or it fails twice, a
// scripted stand-in tells the round, so a match never gets stuck.

// Resposta is what the game master answers for a round.
type Resposta struct {
	Batidas   []Batida  `json:"batidas"`
	Mudancas  []Mudanca `json:"mudancas"`
	Flags     []string  `json:"flags"`
	Resumo    string    `json:"resumo"`
	Gancho    string    `json:"gancho"`
	Sugestoes []string  `json:"sugestoes"`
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

// MaxTentativas is how often a round goes to the model before the stand-in tells it.
const MaxTentativas = 2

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
	return key, func(ctx context.Context) ([]byte, error) { return n.Narrar(ctx, sistema, usuario) }
}

// terminar applies a job's answer, or retries / falls back to the stand-in on failure. It
// returns why the model's answer was not used ("" when it was, or when there's no model).
func (s *State) terminar(key string, result []byte, runErr error, rng *rand.Rand) (falha string) {
	if s.Fase != FaseMestre || s.Trabalho == nil || key != fmt.Sprintf("%s/%d", s.Trabalho.Chave, s.Trabalho.Tentativas) {
		return "" // stale: the match moved on while the model was thinking
	}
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
		r = s.reserva(rng)
		s.Reserva = true
	} else {
		s.Reserva = false
	}
	s.aplicar(r)
	s.fecharRodada()
	return falha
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

// aplicar validates the game master's answer and plays it into the match.
func (s *State) aplicar(r Resposta) {
	for i, b := range r.Batidas {
		if i >= 16 {
			break
		}
		b.Texto = cleanText(b.Texto, 420)
		if b.Texto == "" {
			continue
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
		b.Cena = "" // cutscene pictures are for scripted beats only
		if !slices.Contains(C.Climas, b.Clima) {
			b.Clima = ""
		}
		if !slices.Contains(C.Efeitos, b.Efeito) {
			b.Efeito = ""
		}
		b.Entra = slices.DeleteFunc(slices.Clone(b.Entra), func(q string) bool { return !s.quemValido(q) })
		b.Sai = slices.DeleteFunc(slices.Clone(b.Sai), func(q string) bool { return !s.quemValido(q) })
		b.Rolagem, b.Atributo, b.Seq, b.Rodada = nil, "", 0, 0
		s.add(b)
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
			f.Vigor = novo
			txt := fmt.Sprintf("%s perde %d de vigor.", f.Nome, -delta)
			if delta > 0 {
				txt = fmt.Sprintf("%s recupera %d de vigor.", f.Nome, delta)
			} else if f.Vigor == 0 {
				txt = fmt.Sprintf("%s perde %d de vigor e cai, sem forças.", f.Nome, -delta)
			}
			s.add(Batida{Tipo: "mudanca", Quem: m.Alvo, Texto: txt})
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
		if !ok || s.temFlag(id) || (f.Fim && s.fim() != "") { // one way out of a chapter
			continue
		}
		s.Flags = append(s.Flags, id)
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

func (s *State) prompt() (sistema, usuario string) {
	k := C.Capitulos[s.Capitulo]
	var b strings.Builder
	fmt.Fprintf(&b, `Você é o mestre de uma campanha de RPG de mesa jogada por amigos no celular: "%s".
%s

Escreva SEMPRE em português do Brasil, com frases curtas e vivas, no tom de um RPG de fantasia (aventura, mistério, humor leve; nada explícito).
Os jogadores escrevem o que fazem; o servidor rola 2d6 + atributo e diz o resultado:
- sucesso (10+): a ação dá certo como o jogador queria;
- parcial (7 a 9): dá certo, mas com um custo, uma escolha difícil ou uma complicação;
- falha (6-): não dá certo e a situação piora (dano, perda, ameaça, um segredo exposto).
Ações sem teste acontecem, mas não resolvem perigos sozinhas.

Regras para você:
- Narre só o que acontece por causa das ações desta rodada e reaja a elas. Nunca decida o que um jogador sente, pensa ou fala além do que ele escreveu.
- Use falas curtas dos personagens do elenco, cada um com sua personalidade. Faça a história andar rumo ao objetivo do capítulo, sem resolver tudo de uma vez.
- Marque uma flag só quando o fato acontecer na história. Quando o objetivo do capítulo for cumprido, marque a flag final dele.
- Dano: no máximo 4 de vigor por mudança, e só em falhas ou parciais arriscadas.
- Use só os ids listados abaixo (elenco, jogadores, cenários, estados, climas, efeitos, itens, flags).

Responda SOMENTE um objeto JSON neste formato:
{"batidas":[{"tipo":"narracao|fala","quem":"id do elenco ou do jogador (só em fala)","texto":"...","estado":"%s","cenario":"id (só quando o lugar muda)","clima":"%s","efeito":"%s","entra":["ids que entram em cena"],"sai":["ids que saem"]}],
 "mudancas":[{"tipo":"vigor|item|afinidade","alvo":"j1","valor":-2,"item":"id","npc":"id","motivo":"..."}],
 "flags":["flag"],
 "resumo":"o que aconteceu nesta rodada, em 1 ou 2 frases",
 "gancho":"a situação agora, como uma pergunta aos jogadores",
 "sugestoes":["até 3 ideias curtas do que fazer"]}
Escreva de 3 a 8 batidas.`, C.Titulo, C.Premissa, strings.Join(C.Estados, "|"), strings.Join(C.Climas, "|"), strings.Join(C.Efeitos, "|"))
	sistema = b.String()

	b.Reset()
	fmt.Fprintf(&b, "CAPÍTULO %d: %s\n%s\nObjetivo: %s\nPistas que podem surgir: %s\n", s.Capitulo+1, k.Titulo, k.Resumo, k.Objetivo, strings.Join(k.Pistas, " | "))
	b.WriteString("SEGREDOS (só você sabe; revele aos poucos, pelas pistas e pelas escolhas dos jogadores):\n")
	for _, x := range append(slices.Clone(C.Segredos), k.Segredos...) {
		fmt.Fprintf(&b, "- %s\n", x)
	}
	b.WriteString("\nFLAGS DO CAPÍTULO (marque quando acontecer; as FINAIS encerram o capítulo, cada uma de um jeito, e mudam o que vem depois; os jogadores decidem qual):\n")
	for _, f := range k.Flags {
		marca := ""
		if f.Fim {
			marca = " [FINAL]"
		}
		if s.temFlag(f.ID) {
			marca += " (já aconteceu)"
		}
		fmt.Fprintf(&b, "- %s: %s%s\n", f.ID, f.Desc, marca)
	}
	if s.RodadasNo >= 6 {
		b.WriteString("O capítulo já está longo: conduza a cena para um dos finais.\n")
	}
	if len(s.Flags) > 0 {
		fmt.Fprintf(&b, "Já aconteceu na campanha: %s\n", strings.Join(s.Flags, ", "))
	}
	b.WriteString("\n")

	b.WriteString("ELENCO DISPONÍVEL (id: nome, papel; jeito; rostos além do neutro):\n")
	elenco := slices.Clone(k.NPCs)
	for _, p := range s.Palco.Presentes {
		if _, ok := C.NPCs[p.Quem]; ok && !slices.Contains(elenco, p.Quem) {
			elenco = append(elenco, p.Quem)
		}
	}
	for _, id := range elenco {
		n := C.NPCs[id]
		fmt.Fprintf(&b, "- %s: %s, %s; %s; rostos: %s\n", id, n.Nome, n.Papel, n.Personalidade, strings.Join(n.Estados, ", "))
	}
	b.WriteString("\nCENÁRIOS (ids): ")
	var cen []string
	for _, c := range k.Cenarios {
		cen = append(cen, c)
		if slices.Contains(C.Noite, c) {
			cen = append(cen, c+"_noite")
		}
	}
	b.WriteString(strings.Join(cen, ", "))
	itens := make([]string, 0, len(C.Itens))
	for id := range C.Itens {
		itens = append(itens, id)
	}
	slices.Sort(itens)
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
		for npc, por := range s.Afinidade {
			if v := por[s.alias(u)]; v != 0 {
				fmt.Fprintf(&b, "  %s pensa %s dele(a) (%+d)\n", C.NPCs[npc].Nome, map[bool]string{true: "bem", false: "mal"}[v > 0], v)
			}
		}
	}

	b.WriteString("\nA HISTÓRIA ATÉ AQUI:\n")
	for _, r := range s.Resumos[max(0, len(s.Resumos)-8):] {
		fmt.Fprintf(&b, "- %s\n", r)
	}
	b.WriteString("\nÚLTIMAS BATIDAS:\n")
	ult := s.Batidas[max(0, len(s.Batidas)-14):]
	for _, x := range ult {
		switch x.Tipo {
		case "fala":
			fmt.Fprintf(&b, "%s: \"%s\"\n", s.nomeDe(x.Quem), x.Texto)
		case "narracao", "mudanca", "capitulo":
			fmt.Fprintf(&b, "(%s)\n", x.Texto)
		}
	}
	presentes := make([]string, 0, len(s.Palco.Presentes))
	for _, p := range s.Palco.Presentes {
		presentes = append(presentes, p.Quem)
	}
	fmt.Fprintf(&b, "\nEM CENA AGORA: cenário %s; presentes: %s\n", s.Palco.Cenario, strings.Join(presentes, ", "))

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
			fmt.Fprintf(&b, "- %s (%s): \"%s\" — testou %s: %d, %s.\n", s.alias(u), f.Nome, in.Texto, C.atributoNome(in.Atributo), in.Rolagem.Total, in.Rolagem.Resultado)
		default:
			fmt.Fprintf(&b, "- %s (%s): \"%s\" — sem teste.\n", s.alias(u), f.Nome, in.Texto)
		}
	}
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

// ---- the stand-in ----

// reserva tells a round without a model: each action gets a beat that follows its dice,
// someone from the chapter's cast reacts, and after a few rounds the chapter's goal is
// reached so the story keeps moving.
func (s *State) reserva(rng *rand.Rand) Resposta {
	var r Resposta
	k := C.Capitulos[s.Capitulo]
	for _, u := range s.Jogadores {
		in, f := s.Intencoes[u], s.Fichas[u]
		if in == nil || f == nil || in.Passou {
			continue
		}
		res := "sem teste"
		if in.Rolagem != nil {
			res = in.Rolagem.Resultado
		}
		var t string
		switch res {
		case "sucesso":
			t = pick(rng, []string{"%s consegue: \"%s\". Funciona melhor do que o esperado.", "Com firmeza, %s faz o que queria: \"%s\".", "\"%s\": %s acerta em cheio."})
		case "parcial":
			t = pick(rng, []string{"%s consegue — \"%s\" —, mas algo sai do controle no processo.", "Dá certo, por pouco: \"%s\". %s paga um preço por isso."})
		case "falha":
			t = pick(rng, []string{"%s tenta: \"%s\". Não dá certo, e a situação piora.", "\"%s\" — %s erra, e alguém percebe."})
			r.Mudancas = append(r.Mudancas, Mudanca{Tipo: "vigor", Alvo: s.alias(u), Valor: -1 - rng.IntN(2)})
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
	if len(k.NPCs) > 0 {
		npc := k.NPCs[rng.IntN(len(k.NPCs))]
		falas := []string{"Isso não vai ficar assim. Vamos em frente.", "Vocês viram aquilo? Tem alguma coisa errada aqui.", "Fiquem perto. A noite ainda não acabou.", "Hum. Interessante. Muito interessante."}
		r.Batidas = append(r.Batidas, Batida{Tipo: "fala", Quem: npc, Estado: pick(rng, []string{"neutro", "surpreso", "determinado"}), Entra: []string{npc}, Texto: pick(rng, falas)})
	}
	// Move the story: one open flag per round, and after three rounds the chapter's first
	// way out (the hopeful one).
	for _, f := range k.Flags {
		if !s.temFlag(f.ID) && (!f.Fim || s.RodadasNo >= 2) {
			r.Flags = []string{f.ID}
			if f.Fim {
				r.Batidas = append(r.Batidas, Batida{Tipo: "narracao", Texto: "Com isso, o que vocês vieram buscar neste capítulo finalmente se revela."})
			}
			break
		}
	}
	if len(r.Batidas) == 0 {
		r.Batidas = []Batida{{Tipo: "narracao", Texto: "O tempo passa em silêncio. Algo está para acontecer."}}
	}
	r.Gancho = k.Objetivo
	r.Resumo = fmt.Sprintf("Rodada %d do capítulo %d.", s.Rodada, s.Capitulo+1)
	return r
}

func pick(rng *rand.Rand, xs []string) string { return xs[rng.IntN(len(xs))] }
