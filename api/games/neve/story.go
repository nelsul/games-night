package neve

import "slices"

// The story of the journey, "O nome do Sino", in short scenes. The company hears each one once,
// when it earns it (EvStory); the site has their words in its catalog, so it can show them again.

// Scene is one of them.
type Scene struct {
	ID      string   `json:"id"`
	Title   string   `json:"title"`
	Picture string   `json:"picture"` // cenas/<picture>.webp
	Who     string   `json:"who,omitempty"`
	Lines   []string `json:"lines"`
}

var scenes = []Scene{
	{ID: "ataque", Title: "A noite em que o frio veio", Picture: "historia-ataque", Lines: []string{
		"Há sessenta anos ninguém sobe a montanha mais alta do vale. No outono passado, alguma coisa acordou lá em cima.",
		"O gelo vem descendo, um pouco a cada noite. Quem subiu para lutar não voltou.",
		"Esta noite, eles voltaram. Entraram em Trigal-de-Baixo andando devagar, cobertos de gelo, com as armas na mão.",
	}},
	{ID: "badalo", Title: "A gaveta da Vó Alda", Picture: "historia-badalo", Who: "alda", Lines: []string{
		"Vó Alda abriu a gaveta que nunca abre. Dentro, enrolado num pano, o badalo de um sino.",
		"\"Há sessenta anos, cinco de nós subiram. Lá em cima mora uma feiticeira de gelo, a Invernia. Voltamos quatro. O Nuno morreu na descida.\"",
		"\"No alto da Torre fica o Sino da Alvorada. Quando ele toca, ela dorme. Ponham o badalo no lugar e toquem, antes que o gelo chegue nesta porta.\"",
		"Ela segurou o pano um pouco mais do que precisava. Vocês perguntaram se era só isso. Ela disse que era.",
		"E deixou com vocês um broquel gasto, com um sino na madeira. \"Era de um de nós. Ainda segura.\"",
	}},
	{ID: "cerco", Title: "O gelo na porta", Picture: "historia-ataque", Lines: []string{
		"As lamparinas da rua apagam uma por uma, sem vento.",
		"Vocês ainda estão aqui. Então esta vila não vai cair sozinha.",
	}},
	{ID: "lenda", Title: "Uma fila de tochas", Picture: "historia-lenda", Lines: []string{
		"Embaixo da palha do Ceifador, uma pedra com um desenho gasto: gente subindo uma montanha em fila, cada um com uma tocha.",
		"Em Trigal, as crianças cantam na roda: \"Sobe um, sobe dois, sobe quem prometeu.\" A cantiga para aí. O último verso se perdeu.",
		"Prometeu o quê, nem os mais velhos sabem.",
	}},
	{ID: "promessa", Title: "A promessa", Picture: "historia-promessa", Lines: []string{
		"A Velha Galhada sentiu o cheiro do fogo de vocês e baixou a cabeça. Fazia tempo que fogo não passava por ali. Então contou.",
		"Houve um inverno que ia matar todo mundo. A maior maga do vale subiu sozinha e prendeu ele dentro do próprio corpo.",
		"Em troca, o vale prometeu subir todo ano com fogo, para ela não ficar com frio. E subiu. Os filhos subiram, e os netos também.",
		"Com o tempo, a subida virou festa, e a festa virou cantiga. Cada ano ia menos gente, até o ano em que não foi ninguém.",
	}},
	{ID: "sino", Title: "O nome do Sino", Picture: "historia-sino", Lines: []string{
		"O Barqueiro falou de costas, remando. \"Eu levei os sineiros para cima.\"",
		"\"O frio tinha voltado, e já não sabiam quem ela era. Só tinha sobrado um nome, numa lenda. Puseram esse nome num sino, de medo.\"",
		"\"Sino da Alvorada. Vocês acharam que era por causa do sol?\"",
		"\"É o nome dela. O Sino chama, ela escuta, lembra quem foi por um instante, e dorme. Cada vez que acorda, lembra menos.\"",
	}},
	{ID: "gaveta", Title: "O avesso do pano", Picture: "historia-gaveta", Who: "alda", Lines: []string{
		"Na porta da Torre, vocês desenrolaram o badalo. No avesso do pano, costurada, uma carta da Vó Alda.",
		"\"Quem tocou o Sino fui eu. Ela lembrou quem era, sorriu para mim e se apagou feito vela. Aí eu entendi o que ele faz.\"",
		"\"O Nuno não morreu. Ficou para manter um fogo aceso perto dela. Prometi voltar com lenha, e nunca voltei. Tranquei o badalo e jurei não tocar de novo.\"",
		"\"O sono durava sessenta anos. Acabou no outono passado. Eu sabia, e não avisei. Esse inverno é meu.\"",
	}},
	{ID: "nuno", Title: "Sessenta anos de pé", Picture: "historia-gaveta", Who: "nuno", Lines: []string{
		"O gelo caiu do rosto dele em placas. Por baixo, um velho piscou.",
		"\"A Alda veio?\"",
		"Vocês disseram que não. Ele olhou para as próprias mãos, e depois para o resto de fogo atrás dele, que em sessenta anos não tinha apagado.",
		"\"Tudo bem. Levem o arco. Ela está ali dentro. Não é má, sabe? É que ninguém voltou.\"",
	}},
	{ID: "marreta", Title: "A marreta do Marreta Preta", Picture: "historia-marreta", Lines: []string{
		"O Grande Sapo soltou um arroto que balançou os juncos do charco inteiro, tombou de lado e não levantou mais.",
		"Dentro dele tinha um remo, três chapéus, um sino de vaca. E uma marreta preta, quase do tamanho de vocês.",
		"Em Porto-Bruma todo mundo conhece a história. Antes de ter vila, um herói de armadura pesada abriu a estrada do Passo na pedra, sozinho, a marretadas. O nome dele se perdeu. Ficou o apelido: Marreta Preta.",
		"Um dia ele parou no charco, tirou o elmo para beber água e encostou a marreta numa pedra. A pedra abriu a boca.",
		"No cabo, ainda dá para ver onde ele segurava.",
	}},
	{ID: "alvorada", Title: "Alvorada", Picture: "combate-cume", Lines: []string{
		"O inverno se encolheu para dentro dela, e sobrou uma mulher de pé, muito cansada, com as mãos azuis.",
		"\"No gelo não se esquece ninguém\", ela disse. \"Eu queria que vocês ficassem.\"",
		"Então o frio puxou, e as mãos dela se levantaram sozinhas.",
	}},
	{ID: "fim-matar", Title: "O último golpe", Picture: "fim-matar", Lines: []string{
		"Ela não tentou se defender.",
		"A neve parou no meio do ar e virou chuva. Nas estradas, quem estava preso no gelo acordou e foi para casa. Nuno desceu com vocês. Vó Alda estava na porta, e não achou o que dizer.",
		"Mas agora o inverno está solto. No ano seguinte ele veio um mês mais cedo. No outro, dois.",
	}},
	{ID: "fim-sino", Title: "O Sino", Picture: "fim-sino", Lines: []string{
		"O badalo entrou no lugar como se nunca tivesse saído. Uma badalada só.",
		"Ela levantou a cabeça. Por um instante era outra pessoa, e sorriu para vocês. Depois dormiu.",
		"O gelo foi embora na primavera. Nuno pediu lenha e ficou: quer estar lá quando ela acordar.",
		"Daqui a sessenta anos alguém vai ter que subir de novo. A gaveta da Vó Alda está esperando.",
	}},
	{ID: "fim-nome", Title: "O nome dela", Picture: "fim-lembrar", Lines: []string{
		"Vocês não tocaram o Sino. Disseram o nome dela, baixo, e contaram tudo: a fila de tochas, os netos, o ano em que não foi ninguém.",
		"\"Alvorada\", ela repetiu, devagar, experimentando. O gelo parou.",
		"Vó Alda subiu na primavera, com uma tocha. Nuno abriu a porta. \"Demorei\", ela disse.",
		"No ano seguinte eram quarenta. O inverno continua preso, e ela continua lá em cima. Mas agora não está com frio.",
	}},
}

// tell shows a scene to the company, once.
func (s *State) tell(id string) {
	if id == "" || slices.Contains(s.Stories, id) {
		return
	}
	s.Stories = append(s.Stories, id)
	s.emit(Event{Type: EvStory, Text: id})
}

// clapper is Vó Alda handing the clapper over, once the first night is through. Whatever came
// of that fight, everyone is whole for the road.
func (s *State) clapper() {
	s.tell("badalo")
	s.give("broquel_da_alda")
	for _, h := range s.Heroes {
		h.HP, h.Status = h.maxHP(), nil
	}
	s.morning()
	s.note("Vó Alda entregou o badalo a %s, %s e %s.", s.Heroes[0].name(), s.Heroes[1].name(), s.Heroes[2].name())
}

// cluesNeeded is how much of who she was the company has to know to call her by her name.
const cluesNeeded = 5

// clues is how much it knows: one for each landmark, and one for the old cairn.
func (s *State) clues() int { return len(s.Marks) + min(s.Flags[flagCairn], 1) }

// What the company may do with her. Their ids are kept in finished matches.
const (
	EndKill = "matar"
	EndRing = "tocar"
	EndName = "lembrar"
)

// endingDef is one of the choices.
type endingDef struct{ ID, Name, Text string }

var endingDefs = []endingDef{
	{EndKill, "Matar a Invernia", "O gelo derrete e quem está preso nele acorda. Mas o inverno fica solto, e volta mais forte a cada ano."},
	{EndRing, "Tocar o Sino", "Ela dorme por sessenta anos, e o gelo recua. Quando acordar, vai lembrar ainda menos."},
	{EndName, "Dizer o nome dela", "Contar o que descobriram e prometer que o vale volta a subir com fogo. Se um ano falhar, o gelo desce de novo."},
}

// barred says why a choice can't be made; "" when it can.
func (s *State) barred(id string) string {
	if id == EndName && s.clues() < cluesNeeded {
		return "Vocês sabem o nome, mas pouco da história: " + itoa(s.clues()) + " de " + itoa(cluesNeeded) + " pistas."
	}
	return ""
}

// applyVote takes a vote. When everyone has voted, the most votes win; a tie, or somebody who
// is away, is for whoever leads the room to settle.
func (s *State) applyVote(user string, host bool, a Action) error {
	if a.Type == "decide" && host && !s.counted() {
		if !s.idle {
			return ruleErr("Ainda falta gente votar.")
		}
		// Whoever is away is left out, and the votes there are get counted.
		s.Counted = true
		s.emit(Event{Type: EvVote})
		if best := s.tally(); len(best) == 1 {
			s.settle(best[0])
		}
		return nil
	}
	if !slices.ContainsFunc(endingDefs, func(d endingDef) bool { return d.ID == a.Option }) {
		return ruleErr("Escolha uma das três.")
	}
	if why := s.barred(a.Option); why != "" {
		return ruleErr("%s", why)
	}
	if s.Votes == nil {
		s.Votes = map[string]string{}
	}
	switch a.Type {
	case "vote":
		if s.counted() {
			return ruleErr("Os votos já foram contados.")
		}
		s.Votes[user] = a.Option
		s.emit(Event{Type: EvVote}) // nobody hears what for
		if best := s.tally(); s.counted() && len(best) == 1 {
			s.settle(best[0])
		}
		return nil
	case "decide":
		if !host {
			return ruleErr("Quem desempata é o anfitrião.")
		}
		if best := s.tally(); len(best) > 0 && !slices.Contains(best, a.Option) {
			return ruleErr("Escolha uma das mais votadas.")
		}
		s.settle(a.Option)
		return nil
	}
	return ruleErr("A comitiva precisa decidir o que fazer.")
}

// counted says the votes are open: everyone's are in, or the host went on without the others.
func (s *State) counted() bool { return s.Counted || len(s.Votes) >= len(s.Players) }

// tally is the choices with the most votes.
func (s *State) tally() []string {
	n := map[string]int{}
	most := 0
	for _, v := range s.Votes {
		n[v]++
		most = max(most, n[v])
	}
	var out []string
	for _, d := range endingDefs {
		if most > 0 && n[d.ID] == most {
			out = append(out, d.ID)
		}
	}
	return out
}

func (s *State) settle(how string) {
	switch how {
	case EndRing:
		s.Phase = PhaseBell
		s.emit(Event{Type: EvBell, Hero: s.ringer().ID})
		return
	case EndKill:
		s.note("A comitiva matou a Invernia.")
		s.tell("fim-matar")
	case EndName:
		s.note("A comitiva disse o nome dela: Alvorada.")
		s.tell("fim-nome")
	}
	s.finish(how)
}
