package poco

// What a run is made of: the heroes, the dice, the armor and the creatures under the
// castle. Names and texts are what people see (Portuguese). The ids are stored in match
// states, so a finished run can always be read: don't rename one, add new ones.

// Kind is what a die's value does when the player stops.
type Kind string

const (
	KindAttack Kind = "ataque"  // adds its value to the damage
	KindShield Kind = "escudo"  // adds its value to the shield
	KindBoth   Kind = "misto"   // adds its value to both
	KindHeal   Kind = "cura"    // heals its value
	KindJunk   Kind = "entulho" // can't be rolled; it only takes a place in the hand
)

// DieDef is a kind of die. A face of 0 is blank: it adds nothing and never repeats.
type DieDef struct {
	ID    string
	Name  string
	Text  string
	Kind  Kind
	Faces [6]int
	// Weight is how often the die shows up among the rewards of each layer of the
	// well (0: never there).
	Weight [3]int
}

const (
	dieSword  = "espada"
	dieShield = "escudo"
	dieJunk   = "entulho"
)

var diceList = []DieDef{
	{ID: dieSword, Name: "Espada", Kind: KindAttack, Faces: [6]int{1, 2, 3, 4, 5, 6},
		Text: "Um dado comum de ataque."},
	{ID: dieShield, Name: "Escudo", Kind: KindShield, Faces: [6]int{1, 2, 3, 4, 5, 6},
		Text: "Um dado comum de escudo."},
	{ID: "flecha", Name: "Flecha", Kind: KindAttack, Faces: [6]int{2, 3, 4, 5, 6, 7},
		Text: "Um ataque que vai um pouco mais longe: de 2 a 7."},
	{ID: "centelha", Name: "Centelha", Kind: KindAttack, Faces: [6]int{0, 0, 2, 4, 6, 8},
		Text: "Magia instável: às vezes falha, às vezes queima até 8."},
	{ID: dieJunk, Name: "Entulho", Kind: KindJunk,
		Text: "Não dá para rolar: só ocupa um lugar na sua mão."},

	{ID: "martelo", Name: "Martelo", Kind: KindAttack, Faces: [6]int{5, 5, 6, 6, 7, 7}, Weight: [3]int{5, 4, 2},
		Text: "Bate forte, mas só tem três valores."},
	{ID: "maca", Name: "Maça", Kind: KindAttack, Faces: [6]int{5, 5, 5, 5, 5, 5}, Weight: [3]int{4, 4, 3},
		Text: "Sempre cai no 5: você sabe o que vem."},
	{ID: "mangual", Name: "Mangual", Kind: KindAttack, Faces: [6]int{1, 3, 5, 7, 7, 9}, Weight: [3]int{4, 5, 4},
		Text: "Gira para onde quer: tem 7 e 9, que quase ninguém mais tem."},
	{ID: "broquel", Name: "Broquel", Kind: KindBoth, Faces: [6]int{1, 1, 2, 2, 3, 3}, Weight: [3]int{4, 4, 3},
		Text: "Escudo pequeno que também bate: vale como ataque e como escudo."},
	{ID: "besta", Name: "Besta", Kind: KindAttack, Faces: [6]int{0, 0, 0, 11, 11, 11}, Weight: [3]int{2, 4, 4},
		Text: "Ou erra, ou acerta em cheio. As faces lisas nunca repetem."},
	{ID: "lanca", Name: "Lança", Kind: KindAttack, Faces: [6]int{7, 7, 8, 8, 9, 9}, Weight: [3]int{0, 3, 5},
		Text: "Só valores altos, longe dos dados comuns."},

	{ID: "paves", Name: "Pavês", Kind: KindShield, Faces: [6]int{4, 4, 5, 5, 6, 6}, Weight: [3]int{4, 4, 2},
		Text: "Escudo alto: segura bem, mas só tem três valores."},
	{ID: "rodela", Name: "Rodela", Kind: KindShield, Faces: [6]int{4, 4, 4, 4, 4, 4}, Weight: [3]int{4, 4, 3},
		Text: "Sempre cai no 4: escudo garantido."},
	{ID: "esquiva", Name: "Esquiva", Kind: KindShield, Faces: [6]int{0, 0, 7, 7, 8, 8}, Weight: [3]int{2, 4, 4},
		Text: "Ou não dá nada, ou livra você de quase tudo."},
	{ID: "escudo-torre", Name: "Escudo-torre", Kind: KindShield, Faces: [6]int{7, 7, 8, 8, 9, 9}, Weight: [3]int{0, 2, 4},
		Text: "Escudo alto, longe dos dados comuns."},

	{ID: "ervas", Name: "Ervas", Kind: KindHeal, Faces: [6]int{0, 0, 1, 1, 2, 3}, Weight: [3]int{2, 3, 3},
		Text: "Curam um pouco de vida quando você para."},
}

// Slot is a place on the hero's body for one piece of armor.
type Slot string

const (
	SlotHead  Slot = "elmo"
	SlotBody  Slot = "peitoral"
	SlotHands Slot = "luvas"
	SlotFeet  Slot = "botas"
)

// slots in the order they are shown, head to feet.
var slots = []Slot{SlotHead, SlotBody, SlotHands, SlotFeet}

var slotNames = map[Slot]string{SlotHead: "Elmo", SlotBody: "Peitoral", SlotHands: "Luvas", SlotFeet: "Botas"}

// Armor ids. They are checked by name in the rules (engine.go).
const (
	gearHelm    = "elmo-de-ferro"        // shield at the start of every turn
	gearHood    = "capuz-da-sorte"       // the first bust of a fight is forgiven
	gearHorns   = "elmo-de-chifres"      // more damage on the turn after a bust
	gearCrown   = "coroa-enferrujada"    // four dice or more double the damage
	gearCloak   = "manto-estrelado"      // heals after every fight
	gearMail    = "cota-de-malha"        // a bust keeps the table's shield
	gearSpikes  = "armadura-de-espinhos" // hits back whoever hurts the hero
	gearPlate   = "couraca-do-paladino"  // shield isn't lost at the end of the turn
	gearScales  = "escamas-de-dragao"    // more life
	gearEdge    = "manoplas-afiadas"     // attack dice are worth one more
	gearThief   = "luvas-de-larapio"     // ones and twos are worth three more
	gearTwins   = "bracadeiras-gemeas"   // exactly two dice deal more
	gearLuck    = "luvas-da-sorte"       // once a turn, a repeat rolls again
	gearGold    = "manoplas-douradas"    // sixes are worth twelve
	gearRun     = "botas-de-corrida"     // the first die of a turn is worth more
	gearClimb   = "botas-de-escalar"     // three values in a row deal more
	gearLeagues = "botas-de-sete-leguas" // a hand of six dice
)

// scalesLife is the life the dragon scales add while worn, and heal when found.
const scalesLife = 12

// GearDef is a piece of armor: a rule that bends in the hero's favor while it is worn.
// Each piece has a picture named after its id (docs/games/poco/arte).
type GearDef struct {
	ID   string
	Name string
	Text string
	// Short names the piece in the tag the table shows while it adds to the total. Only the
	// pieces that change what the table is worth have one.
	Short string
	Slot  Slot
	// Rare armor only comes from guardians.
	Rare bool
}

var gearList = []GearDef{
	{ID: gearHelm, Slot: SlotHead, Name: "Elmo de ferro", Text: "Você começa cada turno com 2 de escudo."},
	{ID: gearHood, Slot: SlotHead, Name: "Capuz da sorte", Text: "O primeiro estouro de cada combate é perdoado: o dado repetido sai da mesa e o turno continua."},
	{ID: gearHorns, Slot: SlotHead, Name: "Elmo de chifres", Short: "Chifres", Text: "Depois de estourar, o seu próximo turno dá 12 de dano a mais."},
	{ID: gearCrown, Slot: SlotHead, Rare: true, Name: "Coroa enferrujada", Short: "Coroa", Text: "Parar com 4 dados ou mais na mesa dobra o dano."},

	{ID: gearCloak, Slot: SlotBody, Name: "Manto estrelado", Text: "Vencer um combate cura 3 de vida."},
	{ID: gearMail, Slot: SlotBody, Name: "Cota de malha", Text: "Ao estourar, o escudo que estava na mesa ainda vale."},
	{ID: gearSpikes, Slot: SlotBody, Name: "Armadura de espinhos", Text: "Quando um inimigo te machuca, ele leva 3 de dano."},
	{ID: gearPlate, Slot: SlotBody, Rare: true, Name: "Couraça do paladino", Text: "O escudo que sobra não some no fim do turno."},
	{ID: gearScales, Slot: SlotBody, Rare: true, Name: "Escamas de dragão", Text: "12 de vida máxima a mais enquanto você vestir. Ao achar, cura 12."},

	{ID: gearEdge, Slot: SlotHands, Name: "Manoplas afiadas", Short: "Afiadas", Text: "Cada dado de ataque na mesa vale 1 a mais."},
	{ID: gearThief, Slot: SlotHands, Name: "Luvas de larápio", Short: "Larápio", Text: "Cada 1 ou 2 na mesa vale 3 a mais."},
	{ID: gearTwins, Slot: SlotHands, Name: "Braçadeiras gêmeas", Short: "Gêmeas", Text: "Parar com exatamente 2 dados na mesa dá 4 de dano a mais."},
	{ID: gearLuck, Slot: SlotHands, Rare: true, Name: "Luvas da sorte", Text: "Uma vez por turno, um dado que repetiria um valor rola de novo sozinho."},
	{ID: gearGold, Slot: SlotHands, Rare: true, Name: "Manoplas douradas", Short: "Douradas", Text: "Cada 6 na mesa vale 12."},

	{ID: gearRun, Slot: SlotFeet, Name: "Botas de corrida", Short: "Corrida", Text: "O primeiro dado de cada turno vale 2 a mais."},
	{ID: gearClimb, Slot: SlotFeet, Name: "Botas de escalar", Short: "Escalar", Text: "Parar com 3 valores seguidos na mesa (como 2, 3 e 4) dá 8 de dano a mais."},
	{ID: gearLeagues, Slot: SlotFeet, Rare: true, Name: "Botas de sete léguas", Text: "Sua mão tem 6 dados em vez de 5."},
}

// HeroDef is who goes down the well: their life, the dice they bring and the piece of
// armor they already wear.
type HeroDef struct {
	ID   string
	Name string
	// The is the name with its article, to start a sentence: "A Arqueira".
	The  string
	Text string
	HP   int
	Dice []string
	Gear string
}

var heroList = []HeroDef{
	{ID: "cavaleiro", Name: "Cavaleiro", The: "O Cavaleiro", HP: 38, Gear: gearHelm,
		Dice: []string{dieSword, dieSword, dieSword, dieSword, dieShield, dieShield, dieShield},
		Text: "Aguenta pancada. Espadas e escudos comuns, e um elmo que já começa cada turno protegendo."},
	{ID: "arqueira", Name: "Arqueira", The: "A Arqueira", HP: 32, Gear: gearHood,
		Dice: []string{"flecha", "flecha", "flecha", "flecha", dieShield, dieShield, "broquel"},
		Text: "Bate de longe e se arrisca mais. As flechas vão até 7, e o capuz perdoa um estouro por combate."},
	{ID: "mago", Name: "Mago", The: "O Mago", HP: 28, Gear: gearCloak,
		Dice: []string{"centelha", "centelha", "centelha", dieShield, dieShield, dieShield, "ervas"},
		Text: "Pouca vida e magia instável: as centelhas ora falham, ora queimam até 8. O manto cura um pouco depois de cada combate."},
}

// Intent is what a creature does on its turn. The player sees it a turn ahead.
type Intent struct {
	Atk    int `json:"atk,omitempty"`    // damage, before the hero's shield
	Stones int `json:"stones,omitempty"` // values it blocks on the table next turn
	Junk   int `json:"junk,omitempty"`   // Entulho dice it throws in the hero's bag
	Heal   int `json:"heal,omitempty"`   // life it recovers
	Rage   int `json:"rage,omitempty"`   // added to every attack of its from now on
}

// EnemyDef is a creature of the well. It repeats Pattern in order for the whole fight.
type EnemyDef struct {
	ID   string
	Name string
	Text string
	HP   int
	// Shell is taken off the damage of each of the hero's hits.
	Shell   int
	Pattern []Intent
}

// The well has three layers of three floors: two creatures, then the layer's guardian.
const (
	Floors      = 9
	layerFloors = 3
)

var layerNames = [3]string{"Boca do poço", "Galerias", "Covil"}

var creatures = [3][]EnemyDef{
	{
		{ID: "goblin", Name: "Goblin", HP: 15, Text: "Bate fraco duas vezes e forte na terceira.",
			Pattern: []Intent{{Atk: 3}, {Atk: 3}, {Atk: 6}}},
		{ID: "morcego", Name: "Morcego", HP: 12, Text: "Pouca vida, mas não para de morder.",
			Pattern: []Intent{{Atk: 4}, {Atk: 2}, {Atk: 5}}},
		{ID: "ratazana", Name: "Ratazana", HP: 14, Text: "Enche a sua bolsa de entulho.",
			Pattern: []Intent{{Atk: 3}, {Atk: 2, Junk: 1}, {Atk: 5}}},
		{ID: "aranha", Name: "Aranha", HP: 17, Text: "Prende pedras na teia: valores que já contam como repetidos na mesa.",
			Pattern: []Intent{{Stones: 1}, {Atk: 4}, {Atk: 4, Stones: 1}}},
	},
	{
		{ID: "armadura", Name: "Armadura oca", HP: 24, Shell: 2, Text: "Não tem ninguém dentro. O aço tira 2 de cada golpe seu.",
			Pattern: []Intent{{Atk: 5}, {Atk: 5}, {Atk: 8}}},
		{ID: "lobo", Name: "Lobo", HP: 24, Text: "Um turno rosna, no outro morde de verdade.",
			Pattern: []Intent{{Atk: 3}, {Atk: 10}, {Atk: 3}, {Atk: 12}}},
		{ID: "gosma", Name: "Gosma", HP: 28, Text: "Suja a sua bolsa e se recompõe.",
			Pattern: []Intent{{Junk: 1}, {Atk: 7}, {Atk: 4, Heal: 4}}},
		{ID: "gargula", Name: "Gárgula", HP: 22, Text: "Joga pedras na mesa e ataca em seguida.",
			Pattern: []Intent{{Atk: 3, Stones: 2}, {Atk: 7}}},
	},
	{
		{ID: "golem", Name: "Golem", HP: 34, Shell: 3, Text: "Pedra maciça: tira 3 de cada golpe seu.",
			Pattern: []Intent{{Atk: 7}, {Atk: 7, Stones: 1}, {Atk: 11}}},
		{ID: "fantasma", Name: "Fantasma", HP: 32, Text: "Enche a mesa de pedras antes de dar o susto.",
			Pattern: []Intent{{Stones: 3}, {Atk: 13}, {Atk: 6, Junk: 1}}},
		{ID: "esqueletos", Name: "Esqueletos", HP: 34, Text: "Cada golpe vem mais forte que o anterior.",
			Pattern: []Intent{{Atk: 5, Rage: 2}}},
		{ID: "vampiro", Name: "Vampiro", HP: 36, Text: "Recupera vida enquanto te morde.",
			Pattern: []Intent{{Atk: 7, Heal: 5}, {Atk: 9}}},
	},
}

var guardians = [3]EnemyDef{
	{ID: "ogro", Name: "Ogro", HP: 30, Text: "Guardião da boca do poço. Joga pedras na mesa e depois desce o porrete.",
		Pattern: []Intent{{Stones: 2}, {Atk: 7}, {Atk: 4, Stones: 1}, {Atk: 9}}},
	{ID: "cavaleiro-negro", Name: "Cavaleiro negro", HP: 42, Text: "Guardião das galerias. Fica mais bravo a cada rodada.",
		Pattern: []Intent{{Atk: 7}, {Stones: 1, Rage: 1}, {Atk: 7}, {Atk: 10}}},
	{ID: "dragao", Name: "Dragão", HP: 56, Text: "Dorme no fundo do poço desde antes do castelo. Não gosta de visita.",
		Pattern: []Intent{{Atk: 5, Stones: 2}, {Atk: 10}, {Junk: 1, Rage: 1}, {Atk: 9, Stones: 1}, {Atk: 12}}},
}

var (
	dice   = map[string]*DieDef{}
	gear   = map[string]*GearDef{}
	heroes = map[string]*HeroDef{}
	foes   = map[string]*EnemyDef{}
)

func init() {
	for i := range diceList {
		dice[diceList[i].ID] = &diceList[i]
	}
	for i := range gearList {
		gear[gearList[i].ID] = &gearList[i]
	}
	for i := range heroList {
		heroes[heroList[i].ID] = &heroList[i]
	}
	for l := range creatures {
		for i := range creatures[l] {
			foes[creatures[l][i].ID] = &creatures[l][i]
		}
		foes[guardians[l].ID] = &guardians[l]
	}
}
