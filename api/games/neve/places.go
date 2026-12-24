package neve

import (
	"math/rand/v2"
	"slices"
)

var (
	gateIDs = [3]string{"ponte_velha", "portao_das_raizes", "calcada_do_barqueiro"}
	siteIDs = [regions]string{"celeiro_abandonado", "gruta_das_raizes", "torre_torta", "mina_do_sino_rachado"}

	regionMarks = [regions][]string{
		{"banco_do_mirante", "forno_de_pedra"},
		{"arvore_de_hilda", "marcas_na_porta"},
		{"canoa_emborcada", "sino_pequeno"},
		{"abrigo_dos_cinco", "pedra_do_nuno"},
	}
	regionNames = [regions]string{"Campos de Trigal", "Bosque de Cobre", "Charneca das Brumas", "Serra do Sino"}
	// "com a comitiva na …", for the ending.
	regionIn = [regions]string{"nos Campos de Trigal", "no Bosque de Cobre", "na Charneca das Brumas", "na Serra do Sino"}

	placeNames = map[string]string{
		"ponte_velha": "Ponte Velha", "portao_das_raizes": "Portão das Raízes", "calcada_do_barqueiro": "Calçada do Barqueiro",
		"torre_do_sino": "Torre do Sino",
	}
)

// Blessing is one of a landmark's two gifts.
type Blessing struct {
	Name string
	Text string
	One  bool // it is for a hero the company chooses
	Vela bool // it is a candle and nothing else: no use to a company that has them all
	Run  func(s *State, h *Hero)
}

// MarkDef is a place the Comitiva stopped at, sixty years ago.
type MarkDef struct {
	ID     string
	Name   string
	Memory []string // its lines, shown one at a time
	A, B   Blessing
}

func (s *State) everyone(f func(h *Hero)) {
	for _, h := range s.Heroes {
		f(h)
	}
}

func raiseAttr(attrs ...Attr) func(*State, *Hero) {
	return func(s *State, _ *Hero) {
		s.everyone(func(h *Hero) {
			for _, a := range attrs {
				h.Attr[a] += 4
			}
		})
	}
}

func (s *State) addCandle() {
	if s.Candles >= MaxCandles {
		return
	}
	s.Candles = min(s.Candles+1, MaxCandles)
	s.emit(Event{Type: EvCandle, Amount: s.Candles})
}

func (s *State) healAll() {
	s.everyone(func(h *Hero) { s.heal(h, h.maxHP()*2, "") })
}

var markDefs = map[string]*MarkDef{
	"banco_do_mirante": {ID: "banco_do_mirante", Name: "O Banco do Mirante",
		Memory: []string{"Baltazar levou uma tarde inteira para fazer um banco torto.", "Disse que era para ver o pôr do sol.", "Era para a Alda descansar as pernas, e todo mundo sabia.", "No encosto, riscado por alguém mais antigo que ele: uma pessoinha segurando uma tocha."},
		A: Blessing{Name: "Pernas descansadas", Text: "Todos ganham +5 de vida máxima.", Run: func(s *State, _ *Hero) {
			s.everyone(func(h *Hero) { h.Life += 5; h.HP += 5 })
		}},
		B: Blessing{Name: "Tarde inteira", Text: "Um herói ganha +1 de Brasa máxima.", One: true, Run: func(s *State, h *Hero) {
			h.Hearth++
			s.addBrasa(h, 1)
		}}},
	"forno_de_pedra": {ID: "forno_de_pedra", Name: "O Forno de Pedra",
		Memory: []string{"Tobias assou pão para uma vila que a geada tinha deixado sem colheita.", "Errou a conta e fez o dobro.", "O forno já estava aqui quando ele chegou. Na boca, uma frase quase apagada: PARA QUEM SOBE COM FOGO."},
		A: Blessing{Name: "Pão dobrado", Text: "3 Pães de Viagem, e todos curam tudo.", Run: func(s *State, _ *Hero) {
			for range 3 {
				s.give("pao_de_viagem")
			}
			s.healAll()
		}},
		B: Blessing{Name: "Mão de padeiro", Text: "Até o fim da jornada, toda cura vale 20% mais.", Run: func(s *State, _ *Hero) { s.Flags[flagBaker] = 1 }}},
	"arvore_de_hilda": {ID: "arvore_de_hilda", Name: "A Árvore de Hilda",
		Memory: []string{"Hilda plantou uma bolota aqui.", "Alguém perguntou para quê, se ela não ia ver a árvore crescer.", "Ela disse: \"Alguém vai.\"", "Numa estaca, uma fita com a letra dela: \"Antes vinha gente todo ano, com fogo. Está nos livros do Refúgio.\""},
		A:      Blessing{Name: "Sombra", Text: "+1 Vela.", Vela: true, Run: func(s *State, _ *Hero) { s.addCandle() }},
		B:      Blessing{Name: "Raiz", Text: "Todos ganham +4 de Arcano e de Devoção.", Run: raiseAttr(Arc, Dev)}},
	"marcas_na_porta": {ID: "marcas_na_porta", Name: "As Marcas na Porta",
		Memory: []string{"Numa cabana vazia, cinco riscos na ombreira da porta, cada um com uma inicial.", "O da Alda é o mais baixo.", "Tem um segundo risco dela, um dedo acima, feito na volta.", "Na volta são quatro riscos. Falta o do Nuno."},
		A: Blessing{Name: "Um dedo acima", Text: "Todos ganham 30 de experiência.", Run: func(s *State, _ *Hero) {
			s.everyone(func(h *Hero) { s.gainXP(h, 30) })
		}},
		B: Blessing{Name: "Cinco riscos", Text: "Todos ganham +4 de Força e de Destreza.", Run: raiseAttr(For, Des)}},
	"canoa_emborcada": {ID: "canoa_emborcada", Name: "A Canoa Emborcada",
		Memory: []string{"Nuno ensinou a Alda a ler a bruma debaixo desta canoa, numa noite de chuva.", "Ela diz que não aprendeu.", "No casco, com faca, na letra da Alda: \"Ele tinha razão. Quem prendeu o inverno também sente frio.\""},
		A: Blessing{Name: "Ler a bruma", Text: "Todos veem 1 hexágono mais longe, e charco custa 1 passo.", Run: func(s *State, _ *Hero) {
			s.Flags[flagMist] = 1
			s.everyone(s.reveal)
		}},
		B: Blessing{Name: "Noite de chuva", Text: "Todos ficam com as Brasas cheias, e a comitiva ganha 1 Chá de Casca.", Run: func(s *State, _ *Hero) {
			s.everyone(func(h *Hero) { s.addBrasa(h, h.maxBrasa()) })
			s.give("cha_de_casca")
		}}},
	"sino_pequeno": {ID: "sino_pequeno", Name: "O Sino Pequeno",
		Memory: []string{"Um sininho num poste, com um cordão.", "Os Cinco deixaram para quem se perdesse na bruma.", "O cordão é novo: alguém troca todo ano.", "Quando ele toca, o vento da serra para. Por um segundo só, como quem escuta o próprio nome."},
		A:      Blessing{Name: "Tocar", Text: "+1 Vela.", Vela: true, Run: func(s *State, _ *Hero) { s.addCandle() }},
		B:      Blessing{Name: "Trocar o cordão", Text: "Até o fim da jornada, a primeira habilidade de arma de cada herói em todo combate tem +10%.", Run: func(s *State, _ *Hero) { s.Flags[flagCord] = 1 }}},
	"abrigo_dos_cinco": {ID: "abrigo_dos_cinco", Name: "O Abrigo dos Cinco",
		Memory: []string{"Cinco nomes riscados numa viga.", "Embaixo, um espaço vazio.", "E uma faca velha enfiada na madeira, esperando.", "Do outro lado da viga: \"Ela tinha um nome. Puseram num sino.\""},
		A:      Blessing{Name: "O que ficou no gancho", Text: "A Capa dos Cinco, uma relíquia.", Run: func(s *State, _ *Hero) { s.give("capa_da_comitiva") }},
		B:      Blessing{Name: "Lugar na viga", Text: "Ninguém da comitiva perde Brasa na noite gelada.", Run: func(s *State, _ *Hero) { s.Flags[flagBeam] = 1 }}},
	"pedra_do_nuno": {ID: "pedra_do_nuno", Name: "A Pedra do Nuno",
		Memory: []string{"Uma pilha de pedras à beira do caminho.", "A Alda contou na vila que enterrou o Nuno aqui, na descida.", "Não tem ninguém embaixo das pedras. Tem um machado de lenha, embrulhado num avental. No cabo, o nome da Alda."},
		A:      Blessing{Name: "Levar o machado", Text: "O Machado da Alda, uma relíquia.", Run: func(s *State, _ *Hero) { s.give("machado_de_alda") }},
		B: Blessing{Name: "Refazer a pilha", Text: "+1 Vela, e todos curam tudo.", Run: func(s *State, _ *Hero) {
			s.addCandle()
			s.healAll()
		}}},
}

// Room is one of a site's rooms: a fight, a test or a chest.
type Room struct {
	Name string
	Text string
	Foes []string
	// A test one of the heroes there takes.
	Attr  Attr
	Slots int
	Need  int
	Hurt  int    // life everyone loses when it fails
	Daze  string // or the status they start the next fight with
	// The chest.
	Gold   int
	Items  []string
	Rarity string
	Flag   string
	Relic  string
}

// SiteDef is a short sequence of rooms with something worth it at the end.
type SiteDef struct {
	ID    string
	Name  string
	Text  string
	Rooms []Room
}

var siteDefs = map[string]*SiteDef{
	"celeiro_abandonado": {ID: "celeiro_abandonado", Name: "Celeiro Abandonado", Text: "A porta está encostada. Lá dentro, alguém conta moedas.",
		Rooms: []Room{
			{Name: "O térreo", Text: "Um salteador e duas raposas dividem o que não é deles.", Foes: []string{"salteador", "raposa_gatuna", "raposa_gatuna"}},
			{Name: "O palheiro", Text: "Um baú debaixo do feno.", Gold: 20, Rarity: RarityCommon, Items: []string{"pedra_de_amolar"}},
		}},
	"gruta_das_raizes": {ID: "gruta_das_raizes", Name: "Gruta das Raízes", Text: "As raízes do bosque inteiro parecem descer para cá.",
		Rooms: []Room{
			{Name: "Raízes que Apertam", Text: "O corredor se fecha devagar em volta de quem passa.", Attr: Des, Slots: 3, Need: 2, Hurt: 4},
			{Name: "O ninho", Text: "Folhas costuradas umas nas outras, do chão ao teto.", Foes: []string{"tecela_de_folhas", "cogumelo_andante", "cogumelo_andante"}},
			{Name: "O fundo", Text: "O minério brilha pouco, como brasa no fim.", Gold: 30, Rarity: RarityGood, Flag: flagOre},
		}},
	"torre_torta": {ID: "torre_torta", Name: "A Torre Torta", Text: "Foi de Hilda. Ela dizia que o chão é que estava torto.",
		Rooms: []Room{
			{Name: "As Quatro Runas", Text: "Quatro marcas na porta. Uma delas está errada de propósito.", Attr: Arc, Slots: 3, Need: 2, Daze: StRattled},
			{Name: "A escada", Text: "Duas armaduras cheias d'água sobem atrás de vocês.", Foes: []string{"cavaleiro_afogado", "cavaleiro_afogado"}},
			{Name: "O quarto do alto", Text: "Um baú, um caderno em branco e um cajado encostado na janela.", Gold: 40, Relic: "cajado_de_hilda"},
		}},
	"mina_do_sino_rachado": {ID: "mina_do_sino_rachado", Name: "Mina do Sino Rachado", Text: "Daqui saiu o bronze do Sino. O primeiro que fundiram rachou, e ainda está lá dentro.",
		Rooms: []Room{
			{Name: "Teto Solto", Text: "Cada passo derruba um pouco de poeira. Depois, um pouco de pedra.", Attr: Pre, Slots: 3, Need: 2, Hurt: 6},
			{Name: "A fundição", Text: "Um monge sem rosto vela o sino rachado.", Foes: []string{"gargula_de_gelo", "monge_oco"}},
			{Name: "O veio", Text: "Bronze bruto, e um escudo que alguém fez com a sobra do Sino. O sol dele tem rosto de mulher.", Gold: 50, Relic: "escudo_da_alvorada", Flag: flagBronze},
		}},
}

// enter opens what stands on a hero's hex. Only that hero stops: the others keep walking.
func (s *State) enter(h *Hero, p *Place, rng *rand.Rand) {
	switch p.Kind {
	case KindEvent, KindMark, KindSite, KindTrace:
		if !p.Gone {
			h.Busy = &Busy{Kind: p.Kind, Place: p.ID}
		}
	case KindChest:
		if p.Gone {
			return
		}
		p.Gone = true
		s.Purse += p.Gold
		s.emit(Event{Type: EvGold, Amount: p.Gold})
		h.Busy = &Busy{Kind: p.Kind, Place: p.ID, Over: true, Text: "Dentro havia " + itoa(p.Gold) + " de ouro. E mais uma coisa: " + itemName(p.Item) + "."}
		s.note("%s abriu um baú: %s.", h.name(), itemName(p.Item))
		s.give(p.Item)
	}
}

// near lists the heroes close enough to share what one of them walked into.
func (s *State) near(at Hex) []*Hero {
	var out []*Hero
	for _, h := range s.Heroes {
		if dist(h.At, at) <= 2 {
			out = append(out, h)
		}
	}
	return out
}

// joins says a hero shares a fight or a trap that starts at a hex: they are close enough, and
// not in bed at an inn.
func (h *Hero) joins(at Hex) bool { return dist(h.At, at) <= 2 && h.Rested != "inn" }

// testing is the hero with a roll waiting at a place.
func (s *State) testing(p *Place) *Hero {
	for _, h := range s.Heroes {
		if h.Roll != nil && h.Roll.Place == p.ID {
			return h
		}
	}
	return nil
}

// choose answers what a hero is looking at.
func (s *State) choose(h *Hero, a Action, rng *rand.Rand) error {
	if h.Busy == nil || h.Busy.Over {
		return ruleErr("Não há nada para decidir aqui.")
	}
	p := s.Map.place(h.Busy.Place)
	if p == nil || p.Gone {
		h.Busy = nil
		return ruleErr("Outro herói já passou por aqui.")
	}
	if o := s.testing(p); o != nil {
		return ruleErr("%s já está tentando.", o.name())
	}
	switch h.Busy.Kind {
	case KindMark:
		def := markDefs[p.Def]
		b := &def.A
		if a.Option == "b" {
			b = &def.B
		} else if a.Option != "a" {
			return ruleErr("Escolha uma das duas bênçãos.")
		}
		if b.Vela && s.Candles >= MaxCandles {
			return ruleErr("A comitiva não leva mais de %d Velas.", MaxCandles)
		}
		who := h
		if b.One && a.Ally != "" {
			if who = s.hero(a.Ally); who == nil {
				return ruleErr("Esse herói não está na comitiva.")
			}
		}
		p.Gone, p.Visited = true, true
		h.Acted = true
		s.Marks = append(s.Marks, p.Def)
		h.Busy.Over = true
		h.Busy.Text = b.Name + ". " + b.Text
		s.emit(Event{Type: EvBlessing, Hero: h.ID, Text: b.Name})
		s.note("%s: %s.", def.Name, b.Name)
		if p.Def == "abrigo_dos_cinco" {
			var names []string
			for _, o := range s.Heroes {
				names = append(names, o.name())
			}
			s.note("Três nomes novos na viga: %s.", joinNames(names))
			h.Busy.Text += " No espaço vazio da viga, agora: " + joinNames(names) + "."
		}
		b.Run(s, who)
		return nil
	case KindSite:
		return s.chooseRoom(h, p, a, rng)
	case KindEvent:
		return s.chooseEvent(h, p, a, rng)
	case KindTrace:
		attr := s.traceAttr(p)
		h.Acted = true
		r := &Roll{Kind: RollChoice, Hero: h.ID, Label: "Vasculhar", Attr: attr, Chance: h.chance(s, attr), Place: p.ID}
		r.Slots = throw(3, r.Chance, rng)
		s.roadPlay(h, r, rng)
		return nil
	}
	return ruleErr("Ação inválida.")
}

// traceText is what a piece of ground worth searching looks like, by its terrain.
var traceText = map[string]string{
	Road:   "Marcas de roda que saem da estrada e não voltam.",
	Field:  "O mato está amassado, como se alguém tivesse dormido aqui.",
	Forest: "Um galho quebrado à altura do ombro, e um pano preso nele.",
	Swamp:  "Uma bota de pé na lama, cheia de água da chuva.",
	Slope:  "Uma pilha de pedras que não caiu sozinha.",
	Drift:  "A neve está mais baixa num pedaço quadrado.",
}

// traceAttr is what searching somewhere asks for.
func (s *State) traceAttr(p *Place) Attr {
	switch s.Map.tile(p.At) {
	case Forest:
		return Des
	case Swamp:
		return Vig
	case Slope, Drift:
		return For
	}
	return Pre
}

// search is what a hero finds in a place, by how well they looked.
func (s *State) search(h *Hero, p *Place, hits int, rng *rand.Rand) {
	p.Gone = true
	found := func(text string) {
		h.Busy = &Busy{Kind: KindTrace, Place: p.ID, Text: text, Over: true}
	}
	gold := 4 + 2*p.At.region() + rng.IntN(6)
	switch hits {
	case 0:
		found("Nada. Quem passou por aqui levou tudo, ou não tinha nada.")
		return
	case 1:
		found("No chão, " + itoa(gold) + " de ouro.")
	case 2:
		id := drawItem(rng, RarityCommon, ItemUse)
		if rng.IntN(3) == 0 {
			id = "ferro_velho"
		}
		s.give(id)
		found("Uma bolsa com " + itoa(gold) + " de ouro e " + itemName(id) + ".")
	default:
		// Something somebody had to leave behind: it has seen some use.
		t := s.used(drawGear(p.At.region(), rng), 40+rng.IntN(40))
		s.put(t)
		gold *= 2
		found("Embrulhado num pano: " + t.def().Name + ". E mais " + itoa(gold) + " de ouro.")
	}
	s.Purse += gold
	s.emit(Event{Type: EvGold, Amount: gold})
}

func (s *State) chooseRoom(h *Hero, p *Place, a Action, rng *rand.Rand) error {
	def := siteDefs[p.Def]
	if a.Room != nil && *a.Room != p.Room {
		return ruleErr("Essa sala já passou.")
	}
	room := &def.Rooms[p.Room]
	h.Acted = true
	switch {
	case len(room.Foes) > 0:
		s.startFight(h, &Fight{Site: p.ID, From: h.At}, room.Foes, nil, rng)
	case room.Slots > 0:
		who := h
		if a.Ally != "" {
			who = s.hero(a.Ally)
		}
		if who == nil || dist(who.At, p.At) > 2 {
			return ruleErr("Esse herói está longe demais.")
		}
		if who.Roll != nil {
			return ruleErr("%s não pode agora.", who.name())
		}
		r := &Roll{Kind: RollChoice, Hero: who.ID, Label: room.Name, Attr: room.Attr, Chance: who.chance(s, room.Attr), Need: room.Need, Place: p.ID}
		r.Slots = throw(room.Slots, r.Chance, rng)
		s.roadPlay(who, r, rng)
	default:
		p.Gone, p.Visited = true, true
		got := slices.Clone(room.Items)
		if room.Rarity != "" {
			got = append(got, drawItem(rng, room.Rarity, gear...))
		}
		if room.Relic != "" {
			got = append(got, room.Relic)
		}
		names := []string{itoa(room.Gold) + " de ouro"}
		for _, id := range got {
			names = append(names, itemName(id))
		}
		switch room.Flag {
		case flagOre:
			names = append(names, "o Minério de Raiz")
		case flagBronze:
			names = append(names, "o Veio de Bronze (a próxima melhoria na forja sai de graça)")
		}
		if room.Flag != "" {
			s.Flags[room.Flag] = 1
		}
		s.Purse += room.Gold
		s.emit(Event{Type: EvGold, Amount: room.Gold})
		for _, id := range got {
			s.give(id)
		}
		h.Busy.Over = true
		h.Busy.Text = "No baú: " + joinNames(names) + "."
		s.note("%s: %s.", def.Name, joinNames(names))
	}
	return nil
}

func (s *State) roomResolve(h *Hero, p *Place, r *Roll) {
	room := &siteDefs[p.Def].Rooms[p.Room]
	p.Room++
	text := room.Name + ": passaram."
	if r.hits() < r.Need {
		text = room.Name + ": não deu."
		for _, o := range s.Heroes {
			if !o.joins(p.At) {
				continue
			}
			if room.Hurt > 0 {
				s.scrape(o, room.Hurt)
			}
			if room.Daze != "" {
				o.Pending = append(o.Pending, room.Daze)
			}
		}
		if room.Hurt > 0 {
			text += " Todos perderam " + itoa(room.Hurt) + " de vida."
		} else {
			text += " A porta abriu mesmo assim, mas a cabeça de todos ficou girando."
		}
	}
	for _, o := range s.Heroes {
		if o.Busy != nil && o.Busy.Place == p.ID {
			o.Busy.Text = text
		}
	}
}

func (s *State) choiceResolve(h *Hero, r *Roll, rng *rand.Rand) {
	p := s.Map.place(r.Place)
	switch p.Kind {
	case KindSite:
		s.roomResolve(h, p, r)
		return
	case KindTrace:
		s.search(h, p, r.hits(), rng)
		return
	}
	if c := eventDefs[p.Def].choice(r.Option); c != nil {
		s.eventResult(h, p, c, r.hits(), r.perfect(), rng)
	}
}
