package neve

import (
	"strconv"
	"strings"
)

// Kinds of item.
const (
	ItemWeapon  = "arma"
	ItemShield  = "escudo"
	ItemOutfit  = "traje"
	ItemTrinket = "acessorio"
	ItemUse     = "consumivel"
	ItemStuff   = "material" // what beasts leave: smiths take it as payment
	ItemCargo   = "carga"    // an errand's load: it only takes up room
)

// gear is every kind of thing that is worn and found.
var gear = []string{ItemWeapon, ItemShield, ItemOutfit, ItemTrinket}

// Types of weapon.
const (
	TypeFists   = "punhos"
	TypeSword   = "espada"
	TypeAxe     = "machado"
	TypeHammer  = "malho"
	TypeSpear   = "lanca"
	TypeDaggers = "adagas"
	TypeBow     = "arco"
	TypeCross   = "besta"
	TypeSling   = "funda"
	TypeStaff   = "cajado"
	TypeWand    = "varinha"
	TypeBook    = "livro"
	TypeBell    = "sineta"
	TypeLute    = "instrumento"
	TypePrayer  = "bordao" // walking staves and scepters: Devoção, from close
)

// Weights of outfit.
const (
	Light  = "leve"
	Medium = "media"
	Heavy  = "pesada"
)

// Rarities.
const (
	RarityStart  = "inicial"
	RarityCommon = "comum"
	RarityGood   = "bom"
	RarityRare   = "raro"
	RarityRelic  = "reliquia"
	RarityLegend = "lendaria" // one in the whole valley, inside whoever swallowed it
)

// pierceAll ignores every point of armor or resistance.
const pierceAll = 99

// Effect is what a move does besides damage or healing.
type Effect struct {
	To      string // alvo, inimigos, si, aliado (the next to act), aliados
	Status  string
	N       int
	Brasa   int
	Cleanse int  // bad statuses taken away
	Mark    bool // the next ally's attack on the same target has +20%
	Lift    bool // takes Lento and Atrapalhado away
	First   bool // acts before the creatures in the next round
}

// Ability is one of a weapon's two.
type Ability struct {
	Name    string
	Power   int
	Heal    int
	Slots   int
	Mod     int  // added to every slot's chance
	All     bool // every enemy, or every ally when it heals
	Magic   bool
	Pierce  int
	Hit     *Effect // with one success or more
	Perfect *Effect
	Sure    *Effect // always, whatever the slots say
	Bolt    bool    // it shoots what was loaded: then the crossbow has to be loaded again
}

// helps says the ability is for the company rather than against a creature.
func (a *Ability) helps() bool { return a.Heal > 0 }

// Item is anything that goes in the bag or on a hero.
type Item struct {
	ID     string
	Name   string
	Kind   string
	Rarity string
	Price  int
	Text   string
	// Weapons.
	Type      string
	Hands     int
	Uses      Attr
	Far       bool
	Abilities [2]Ability
	Plus      bool // it went through a forge
	// Outfits: how heavy, and which of each hero's five looks it is (0 what they start in, 4 a relic).
	Weight string
	Look   int
	// How much it takes before it breaks; 0 for what doesn't wear.
	Dur int
	// What it adds while worn.
	Attr   [6]int
	Armor  int
	Resist int
	Life   int
	Hearth int
}

var items = map[string]*Item{}

// Pools by kind and rarity, in the order they are declared: markets and loot draw from them.
var itemOrder []string

func item(id string) *Item { return items[id] }

func itemName(id string) string {
	if it := items[id]; it != nil {
		return it.Name
	}
	return id
}

func itoa(n int) string { return strconv.Itoa(n) }

func st(to, status string, n int) *Effect { return &Effect{To: to, Status: status, N: n} }

func add(list ...*Item) {
	for _, it := range list {
		items[it.ID] = it
		itemOrder = append(itemOrder, it.ID)
	}
}

// lasts is how much a thing takes before it breaks, by rarity.
func lasts(rarity string) int {
	switch rarity {
	case RarityGood:
		return 20
	case RarityRare:
		return 26
	case RarityRelic:
		return 36
	case RarityLegend:
		return 48
	}
	return 16
}

func weapon(id, name, kind string, hands int, uses Attr, rarity string, price int, basic, special Ability) *Item {
	far := false
	switch kind {
	case TypeBow, TypeCross, TypeSling, TypeStaff, TypeWand, TypeBook, TypeBell, TypeLute:
		far = true
	}
	return &Item{ID: id, Name: name, Kind: ItemWeapon, Type: kind, Hands: hands, Uses: uses, Far: far, Rarity: rarity, Price: price, Dur: lasts(rarity), Abilities: [2]Ability{basic, special}}
}

// hammer opened the road of the Passo, and then a toad swallowed it: only whoever beats the
// Grande Sapo has it.
const hammer = "marreta_do_marreta_preta"

// fists is what is left to somebody whose weapon broke, or is in a toad's belly.
var fists = &Item{ID: "punhos", Name: "Punhos", Kind: ItemWeapon, Type: TypeFists, Hands: 1, Uses: For, Rarity: RarityStart, Abilities: [2]Ability{
	{Name: "Soco", Power: 4, Slots: 3},
	{Name: "Empurrão", Power: 2, Slots: 2, Perfect: st("alvo", StRattled, 0)},
}}

func init() {
	c, g, r, relic := RarityCommon, RarityGood, RarityRare, RarityRelic
	items[fists.ID] = fists
	add(
		// Força: close, physical.
		weapon("espada_de_feira", "Espada de Feira", TypeSword, 1, For, c, 20,
			Ability{Name: "Corte", Power: 7, Slots: 3, Perfect: st("alvo", StBleed, 2)},
			Ability{Name: "Estocada", Power: 5, Slots: 2, Mod: 5, Pierce: 3}),
		weapon("alfanje_gasto", "Alfanje Gasto", TypeSword, 1, For, c, 20,
			Ability{Name: "Talho", Power: 8, Slots: 3, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Varrer", Power: 5, Slots: 3, Mod: -5, All: true}),
		weapon("machadinha_de_lenha", "Machadinha de Lenha", TypeAxe, 1, For, c, 22,
			Ability{Name: "Lascar", Power: 8, Slots: 3, Mod: -5, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Quebrar", Power: 5, Slots: 2, Pierce: 4}),
		weapon("malho_de_ferrador", "Malho de Ferrador", TypeHammer, 1, For, c, 26,
			Ability{Name: "Pancada", Power: 9, Slots: 4, Mod: -10, Perfect: st("alvo", StStunned, 0)},
			Ability{Name: "Quebra-guarda", Power: 5, Slots: 2, Pierce: pierceAll}),
		weapon("espada_longa_da_guarda", "Espada Longa da Guarda", TypeSword, 1, For, g, 50,
			Ability{Name: "Corte firme", Power: 11, Slots: 3, Perfect: st("alvo", StBleed, 3)},
			Ability{Name: "Aparar", Power: 6, Slots: 2, Sure: st("si", StProtected, 0)}),
		weapon("machado_dentado", "Machado Dentado", TypeAxe, 1, For, g, 55,
			Ability{Name: "Rachar", Power: 13, Slots: 4, Mod: -10, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Giro", Power: 8, Slots: 4, All: true}),
		weapon("montante", "Montante de Ferro", TypeSword, 2, For, g, 58,
			Ability{Name: "Golpe largo", Power: 14, Slots: 4, Mod: -5, Perfect: st("alvo", StBleed, 3)},
			Ability{Name: "Ceifar", Power: 8, Slots: 3, All: true}),
		weapon("montante_do_passo", "Montante do Passo", TypeSword, 2, For, r, 110,
			Ability{Name: "Golpe de montante", Power: 19, Slots: 4, Mod: -10, Perfect: st("alvo", StStunned, 0)},
			Ability{Name: "Meia-lua", Power: 12, Slots: 4, Mod: -5, All: true}),
		weapon("machado_de_guerra", "Machado de Guerra", TypeAxe, 2, For, r, 112,
			Ability{Name: "Derrubar", Power: 20, Slots: 4, Mod: -15, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Partir a armadura", Power: 11, Slots: 2, Pierce: pierceAll}),
		weapon("ticao_de_baltazar", "Tição de Baltazar", TypeSword, 1, For, relic, 0,
			Ability{Name: "Corte em brasa", Power: 18, Slots: 3, Perfect: &Effect{To: "si", Brasa: 1}},
			Ability{Name: "Arco de fogo", Power: 12, Slots: 3, All: true, Magic: true}),
		weapon("machado_de_alda", "Machado da Alda", TypeAxe, 1, For, relic, 0,
			Ability{Name: "Lenha de inverno", Power: 17, Slots: 3, Perfect: st("si", StInspired, 0)},
			Ability{Name: "Rachar o gelo", Power: 11, Slots: 2, Pierce: pierceAll, Perfect: st("alvo", StExposed, 0)}),
		weapon(hammer, "Marreta do Marreta Preta", TypeHammer, 2, For, RarityLegend, 0,
			Ability{Name: "Marretada", Power: 25, Slots: 4, Mod: -10, Pierce: 4, Perfect: st("alvo", StStunned, 0)},
			Ability{Name: "Abrir estrada", Power: 16, Slots: 4, Mod: -5, All: true, Perfect: st("inimigos", StExposed, 0)}),

		// Destreza.
		weapon("arco_de_teixo", "Arco de Teixo", TypeBow, 2, Des, c, 20,
			Ability{Name: "Flechada", Power: 7, Slots: 3, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Tiro rápido", Power: 4, Slots: 1, Mod: 10, Sure: &Effect{To: "si", First: true}}),
		weapon("besta_de_mateiro", "Besta de Mateiro", TypeCross, 2, Des, c, 26,
			Ability{Name: "Virote", Power: 15, Slots: 2, Mod: -5, Bolt: true},
			Ability{Name: "Coronhada", Power: 5, Slots: 2, Perfect: st("alvo", StRattled, 0)}),
		weapon("funda_de_pastor", "Funda de Pastor", TypeSling, 2, Des, c, 20,
			Ability{Name: "Pedrada", Power: 6, Slots: 2, Perfect: st("alvo", StRattled, 0)},
			Ability{Name: "Pedra grande", Power: 9, Slots: 3, Mod: -10, Perfect: st("alvo", StStunned, 0)}),
		weapon("par_de_adagas", "Par de Adagas", TypeDaggers, 2, Des, c, 24,
			Ability{Name: "Retalhar", Power: 9, Slots: 4, Mod: 10, Perfect: st("alvo", StBleed, 3)},
			Ability{Name: "Ponto fraco", Power: 6, Slots: 2, Pierce: pierceAll}),
		weapon("lanca_de_colheita", "Lança de Colheita", TypeSpear, 2, Des, c, 22,
			Ability{Name: "Espetar", Power: 7, Slots: 3, Pierce: 1},
			Ability{Name: "Afastar", Power: 4, Slots: 2, Perfect: st("alvo", StSlow, 0)}),
		weapon("lanca_de_caca", "Lança de Caça", TypeSpear, 2, Des, g, 48,
			Ability{Name: "Estocada longa", Power: 11, Slots: 3, Pierce: 2},
			Ability{Name: "Manter distância", Power: 6, Slots: 2, Perfect: st("alvo", StSlow, 0)}),
		weapon("arco_composto", "Arco Composto", TypeBow, 2, Des, g, 55,
			Ability{Name: "Tiro longo", Power: 12, Slots: 3, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Chuva de flechas", Power: 8, Slots: 4, All: true}),
		weapon("lanca_do_passo", "Lança do Passo", TypeSpear, 2, Des, r, 108,
			Ability{Name: "Atravessar", Power: 16, Slots: 3, Mod: -5, Pierce: 3, Perfect: st("alvo", StBleed, 3)},
			Ability{Name: "Roda de lança", Power: 10, Slots: 3, All: true}),
		weapon("besta_de_manivela", "Besta de Manivela", TypeCross, 2, Des, r, 115,
			Ability{Name: "Virote pesado", Power: 28, Slots: 2, Mod: -5, Pierce: 3, Bolt: true},
			Ability{Name: "Virote farpado", Power: 18, Slots: 2, Perfect: st("alvo", StBleed, 5), Bolt: true}),
		weapon("arco_de_nuno", "Arco de Nuno", TypeBow, 2, Des, relic, 0,
			Ability{Name: "Flecha-guia", Power: 16, Slots: 3, Mod: 5, Perfect: &Effect{To: "alvo", Mark: true}},
			Ability{Name: "Revoada", Power: 11, Slots: 3, All: true}),
		weapon("lanca_da_promessa", "Lança da Promessa", TypeSpear, 2, Des, relic, 0,
			Ability{Name: "Tocha erguida", Power: 17, Slots: 3, Magic: true, Perfect: st("aliado", StInspired, 0)},
			Ability{Name: "Abrir caminho", Power: 11, Slots: 3, All: true, Sure: &Effect{To: "si", Lift: true}}),
		weapon("besta_da_vigia", "Besta da Vigia", TypeCross, 2, Des, relic, 0,
			Ability{Name: "Virote de âmbar", Power: 34, Slots: 2, Pierce: pierceAll, Bolt: true, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Coronhada", Power: 11, Slots: 2, Perfect: st("alvo", StRattled, 0)}),

		// Arcano: from afar, magic.
		weapon("cartilha_de_feiticos", "Cartilha de Feitiços", TypeBook, 2, Arc, c, 20,
			Ability{Name: "Centelha", Power: 8, Slots: 3, Magic: true, Perfect: st("alvo", StRattled, 0)},
			Ability{Name: "Friagem", Power: 5, Slots: 2, Magic: true, Perfect: st("alvo", StSlow, 0)}),
		weapon("varinha_de_aveleira", "Varinha de Aveleira", TypeWand, 1, Arc, c, 22,
			Ability{Name: "Faísca", Power: 6, Slots: 2, Magic: true},
			Ability{Name: "Clarão", Power: 4, Slots: 3, Magic: true, All: true, Perfect: st("inimigos", StRattled, 0)}),
		weapon("cajado_nodoso", "Cajado Nodoso", TypeStaff, 2, Arc, c, 26,
			Ability{Name: "Raio", Power: 9, Slots: 4, Magic: true, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Bordoada", Power: 5, Slots: 2}),
		weapon("cajado_de_vidro", "Cajado de Vidro-da-Serra", TypeStaff, 2, Arc, g, 52,
			Ability{Name: "Lança de luz", Power: 11, Slots: 3, Magic: true, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Estilhaço", Power: 7, Slots: 3, Mod: -5, Magic: true, All: true}),
		weapon("grimorio_do_moleiro", "Grimório do Moleiro", TypeBook, 2, Arc, g, 55,
			Ability{Name: "Mó de vento", Power: 8, Slots: 4, Magic: true, All: true},
			Ability{Name: "Sono leve", Slots: 3, Magic: true, Perfect: st("alvo", StStunned, 0)}),
		weapon("cajado_de_ambar", "Cajado de Âmbar", TypeStaff, 2, Arc, r, 115,
			Ability{Name: "Relâmpago", Power: 16, Slots: 3, Mod: -10, Magic: true, Perfect: st("alvo", StStunned, 0)},
			Ability{Name: "Corrente", Power: 10, Slots: 3, Magic: true, All: true}),
		weapon("cajado_de_gelo", "Cajado de Gelo", TypeStaff, 2, Arc, r, 112,
			Ability{Name: "Estalactite", Power: 15, Slots: 3, Mod: -5, Magic: true, Perfect: st("alvo", StSlow, 0)},
			Ability{Name: "Geada mansa", Power: 9, Slots: 3, Magic: true, All: true, Perfect: st("inimigos", StSlow, 0)}),
		weapon("cajado_de_hilda", "Cajado de Hilda", TypeStaff, 2, Arc, relic, 0,
			Ability{Name: "Raio da alvorada", Power: 18, Slots: 3, Magic: true, Pierce: pierceAll, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Clareira", Power: 11, Slots: 3, Magic: true, All: true, Sure: &Effect{To: "aliados", Lift: true}}),

		// Devoção.
		weapon("sineta_de_capela", "Sineta de Capela", TypeBell, 2, Dev, c, 20,
			Ability{Name: "Badalada", Power: 6, Slots: 3, Magic: true, Perfect: st("aliado", StInspired, 0)},
			Ability{Name: "Alento", Heal: 7, Slots: 2}),
		weapon("bordao_de_peregrino", "Bordão de Peregrino", TypePrayer, 2, Dev, c, 22,
			Ability{Name: "Bordoada", Power: 9, Slots: 3},
			Ability{Name: "Prece", Heal: 5, Slots: 3, All: true}),
		weapon("alaude", "Alaúde de Estrada", TypeLute, 2, Dev, c, 24,
			Ability{Name: "Nota aguda", Power: 9, Slots: 3, Magic: true, Perfect: st("alvo", StRattled, 0)},
			Ability{Name: "Cantiga", Heal: 7, Slots: 2, Sure: st("aliado", StInspired, 0)}),
		weapon("turibulo", "Turíbulo", TypeBell, 2, Dev, c, 26,
			Ability{Name: "Fumaça benta", Power: 5, Slots: 3, Magic: true, All: true},
			Ability{Name: "Incenso", Heal: 4, Slots: 2, Sure: &Effect{To: "alvo", Cleanse: 1}}),
		weapon("sino_de_bronze", "Sino de Bronze", TypeBell, 2, Dev, g, 52,
			Ability{Name: "Repique", Power: 12, Slots: 3, Magic: true, Perfect: st("aliado", StInspired, 0)},
			Ability{Name: "Alento forte", Heal: 12, Slots: 2}),
		weapon("cetro_da_romaria", "Cetro da Romaria", TypePrayer, 1, Dev, g, 55,
			Ability{Name: "Golpe de cetro", Power: 11, Slots: 3, Perfect: st("si", StProtected, 0)},
			Ability{Name: "Amparo", Heal: 6, Slots: 2, Sure: st("alvo", StProtected, 0)}),
		weapon("carrilhao_de_viagem", "Carrilhão de Viagem", TypeBell, 2, Dev, r, 115,
			Ability{Name: "Carrilhão", Power: 12, Slots: 3, Magic: true, All: true, Perfect: st("aliados", StInspired, 0)},
			Ability{Name: "Coro", Heal: 9, Slots: 3, All: true}),
		weapon("alaude_de_festa", "Alaúde de Festa", TypeLute, 2, Dev, g, 54,
			Ability{Name: "Acorde", Power: 8, Slots: 3, Magic: true, All: true, Perfect: st("aliados", StInspired, 0)},
			Ability{Name: "Moda de viola", Heal: 8, Slots: 3, All: true}),
		weapon("sineta_de_tobias", "Sineta de Tobias", TypeBell, 2, Dev, relic, 0,
			Ability{Name: "Toque limpo", Power: 15, Slots: 3, Magic: true, Perfect: &Effect{To: "aliados", Cleanse: 1}},
			Ability{Name: "Alento maior", Heal: 18, Slots: 2, Sure: &Effect{To: "alvo", Cleanse: 99}}),
	)

	outfit := func(id, name, rarity, weight string, look, price, arm, res, speed int, text string) *Item {
		it := &Item{ID: id, Name: name, Kind: ItemOutfit, Rarity: rarity, Weight: weight, Look: look, Price: price, Armor: arm, Resist: res, Text: text, Dur: lasts(rarity)}
		it.Attr[Pre] = speed
		return it
	}
	mantle := outfit("capa_da_comitiva", "Capa dos Cinco", relic, Light, 4, 0, 2, 2, 0, "")
	mantle.Hearth = 1
	add(
		outfit("roupa_de_estrada", "Roupa de Estrada", RarityStart, Light, 0, 0, 0, 0, 0, "O que se tinha em casa."),
		outfit("gibao_acolchoado", "Gibão Acolchoado", c, Light, 0, 22, 1, 0, 0, ""),
		outfit("capa_de_la", "Capa de Lã Grossa", c, Light, 1, 24, 0, 1, 0, "Não perde Brasa na noite gelada."),
		outfit("couro_fervido", "Couro Fervido", c, Medium, 2, 28, 2, 0, -3, ""),
		outfit("manto_de_estudante", "Manto de Estudante", c, Light, 1, 26, 0, 2, 0, ""),
		outfit("cota_de_malha", "Cota de Malha", g, Medium, 2, 55, 3, 0, -5, ""),
		outfit("placas_amassadas", "Placas Amassadas", g, Heavy, 3, 58, 4, 0, -10, ""),
		outfit("habito_de_romeiro", "Hábito de Romeiro", g, Light, 1, 52, 1, 2, 0, "Curas recebidas valem 25% mais."),
		outfit("capote_de_batedor", "Capote de Batedor", g, Light, 1, 50, 1, 1, 5, ""),
		outfit("couraca_da_guarda", "Couraça da Guarda do Passo", r, Heavy, 3, 115, 5, 1, -8, ""),
		outfit("manto_forrado", "Manto Forrado", r, Medium, 2, 110, 1, 4, 0, "Não fica Lento."),
		mantle,
	)

	shield := func(id, name, rarity string, price, arm, res, speed int, text string) *Item {
		it := &Item{ID: id, Name: name, Kind: ItemShield, Rarity: rarity, Price: price, Armor: arm, Resist: res, Text: text, Dur: lasts(rarity)}
		it.Attr[Pre] = speed
		return it
	}
	add(
		shield("broquel_de_tabua", "Broquel de Tábua", c, 24, 1, 0, 0, ""),
		shield("broquel_da_alda", "Broquel da Alda", RarityStart, 0, 1, 1, 0, "Com Interpor, dá mais 1 de Armadura."),
		shield("escudo_da_guarda", "Escudo da Guarda", g, 50, 2, 1, 0, ""),
		shield("escudo_da_serra", "Escudo da Serra", r, 108, 3, 2, -5, ""),
		shield("escudo_da_alvorada", "Escudo da Alvorada", relic, 0, 3, 3, 0, "Defender com ele também dá 1 Faísca."),
	)

	trinket := func(id, name, rarity string, price int, text string, set func(*Item)) *Item {
		it := &Item{ID: id, Name: name, Kind: ItemTrinket, Rarity: rarity, Price: price, Text: text}
		if set != nil {
			set(it)
		}
		return it
	}
	plus := func(a Attr, n int) func(*Item) { return func(it *Item) { it.Attr[a] = n } }
	add(
		trinket("anel_de_cobre", "Anel de Cobre", c, 20, "", func(it *Item) { it.Life = 4 }),
		trinket("pena_de_corvo", "Pena de Corvo", c, 20, "", plus(Pre, 4)),
		trinket("cachecol_listrado", "Cachecol Listrado", c, 24, "Não perde Brasa na noite gelada.", func(it *Item) { it.Resist = 1 }),
		trinket("pederneira", "Pederneira", c, 26, "Dormir na estrada dá +1 Brasa, mesmo sozinho.", nil),
		trinket("trevo_prensado", "Trevo Prensado", c, 28, "Uma vez por combate, uma ação sem nenhum sucesso ganha 1.", nil),
		trinket("dedal_de_prata", "Dedal de Prata", g, 45, "", plus(Des, 5)),
		trinket("fivela_de_touro", "Fivela de Touro", g, 45, "", plus(For, 5)),
		trinket("lente_de_aumento", "Lente de Aumento", g, 45, "", plus(Arc, 5)),
		trinket("terco_de_madeira", "Terço de Madeira", g, 45, "", plus(Dev, 5)),
		trinket("botas_ferradas", "Botas Ferradas", g, 58, "+1 passo por dia.", nil),
		trinket("luneta_de_latao", "Luneta de Latão", g, 40, "Vê 1 hexágono mais longe.", nil),
		trinket("amuleto_de_sorveira", "Amuleto de Sorveira", g, 50, "Não fica Fraco nem Atrapalhado.", nil),
		trinket("bolsa_de_fundo_duplo", "Bolsa de Fundo Duplo", g, 48, "Combates com este herói dão 25% mais ouro.", nil),
		trinket("guizo_de_gato", "Guizo de Gato", g, 42, "Emboscada com +15%.", nil),
		trinket("pingente_de_ambar", "Pingente de Âmbar", r, 110, "", func(it *Item) { it.Hearth = 1 }),
		trinket("luvas_de_ferreiro", "Luvas de Ferreiro", r, 100, "Seus Perfeitos causam +2 de dano.", nil),
		trinket("relicario_vazio", "Relicário Vazio", r, 105, "+1 em todos os atributos para cada marco que a comitiva visitou.", nil),
		trinket("ampulheta_rachada", "Ampulheta Rachada", r, 120, "Uma vez por combate, age duas vezes no mesmo turno.", nil),
		trinket("ramo_de_azevinho", "Ramo de Azevinho", r, 95, "Começa todo combate Protegido.", nil),
	)

	use := func(id, name string, price int, text string) *Item {
		return &Item{ID: id, Name: name, Kind: ItemUse, Rarity: RarityCommon, Price: price, Text: text}
	}
	add(
		use("pao_de_viagem", "Pão de Viagem", 6, "Cura 8; fora de combate, 12."),
		use("caldo_quente", "Caldo Quente", 14, "Cura 15 e tira Lento."),
		use("mel_de_urze", "Mel de Urze", 26, "Cura 25."),
		use("cha_de_casca", "Chá de Casca", 14, "+1 Brasa."),
		use("unguento_de_arnica", "Unguento de Arnica", 12, "Tira Sangrando e Envenenado e cura 5."),
		use("sal_bento", "Sal Bento", 18, "Tira todos os estados ruins de um aliado."),
		use("pedra_de_amolar", "Pedra de Amolar", 16, "Até o fim do combate, os golpes físicos de um herói causam +2."),
		use("giz_de_runas", "Giz de Runas", 16, "Até o fim do combate, a magia de um herói causa +2."),
		use("rojao_de_feira", "Rojão de Feira", 24, "10 de dano a todos os inimigos, sem rolar."),
		use("pergaminho_do_sono", "Pergaminho do Sono", 22, "Um inimigo comum fica Atordoado, sem rolar."),
		use("bomba_de_fumaca", "Bomba de Fumaça", 20, "A comitiva inteira sai do combate, sem teste."),
		use("lenha_seca", "Lenha Seca", 18, "Esta noite, este hexágono e os vizinhos valem como Fogueira."),
		use("pergaminho_do_vento_sul", "Pergaminho do Vento Sul", 14, "Revela a névoa a 4 hexágonos do herói."),
		use("pergaminho_do_atalho", "Pergaminho do Atalho", 20, "Leva o herói para a vila visitada mais próxima."),
		use("vela_benta", "Vela Benta", 70, "+1 Vela para a comitiva."),
		use("geleia_da_vo", "Geleia da Vó", 30, "+2 de vida máxima, para sempre."),
		use("kit_de_reparo", "Kit de Reparo", 10, "Devolve metade do uso a uma arma, um escudo ou um traje, até quebrado. Na estrada, gasta a ação do turno."),
		&Item{ID: "couro_de_fera", Name: "Couro de Fera", Kind: ItemStuff, Rarity: RarityStart, Price: 24, Text: "Vale 15 de ouro para um ferreiro reforçar um traje ou um escudo."},
		&Item{ID: "garra_de_fera", Name: "Garra de Fera", Kind: ItemStuff, Rarity: RarityStart, Price: 24, Text: "Vale 15 de ouro para um ferreiro melhorar uma arma."},
		&Item{ID: "presa_de_fera", Name: "Presa de Fera", Kind: ItemStuff, Rarity: RarityStart, Price: 32, Text: "Vale 20 de ouro para um ferreiro melhorar uma arma."},
		&Item{ID: "ferro_velho", Name: "Ferro-Velho", Kind: ItemStuff, Rarity: RarityStart, Price: 20, Text: "Vale 12 de ouro em qualquer trabalho de ferreiro."},
		&Item{ID: "fardo_de_lenha", Name: "Fardo de Lenha", Kind: ItemCargo, Rarity: RarityStart, Text: "Encomenda para o Refúgio do Passo."},
	)

	// Every weapon can go through a forge once, for two more points on both abilities; and every
	// shield and outfit, for one more of what it is best at.
	for _, id := range itemOrder {
		it := items[id]
		up := *it
		up.ID, up.Name, up.Plus = id+"+", it.Name+" +", true
		up.Dur += up.Dur / 4
		switch it.Kind {
		case ItemWeapon:
			for i := range up.Abilities {
				if up.Abilities[i].Power > 0 {
					up.Abilities[i].Power += 2
				}
				if up.Abilities[i].Heal > 0 {
					up.Abilities[i].Heal += 2
				}
			}
		case ItemShield, ItemOutfit:
			if up.Resist > up.Armor {
				up.Resist++
			} else {
				up.Armor++
			}
		default:
			continue
		}
		items[up.ID] = &up
	}
}

func baseID(id string) string { return strings.TrimSuffix(id, "+") }

// isRelic says a thing is one of a kind: it can't be sold, dropped or taken apart.
func isRelic(id string) bool {
	it := items[id]
	return it != nil && (it.Rarity == RarityRelic || it.Rarity == RarityLegend)
}

// pool lists the items of a rarity, of the given kinds.
func pool(rarity string, kinds ...string) []string {
	var out []string
	for _, id := range itemOrder {
		it := items[id]
		if it.Rarity != rarity {
			continue
		}
		for _, k := range kinds {
			if it.Kind == k {
				out = append(out, id)
			}
		}
	}
	return out
}

// needsFight and needsRoad say where a consumable works; the rest work anywhere.
func needsFight(id string) bool {
	switch id {
	case "pedra_de_amolar", "giz_de_runas", "rojao_de_feira", "pergaminho_do_sono", "bomba_de_fumaca":
		return true
	}
	return false
}

func needsRoad(id string) bool {
	switch id {
	case "lenha_seca", "pergaminho_do_vento_sul", "pergaminho_do_atalho", "vela_benta", "geleia_da_vo", "kit_de_reparo":
		return true
	}
	return false
}

// justHeals says giving life is all a consumable does: it is no use to whoever has it all.
func justHeals(id string) bool { return id == "pao_de_viagem" || id == "mel_de_urze" }

// aim says who a consumable is for: "aliado", "inimigo" or "" for nobody in particular.
func aimOf(id string) string {
	switch id {
	case "pergaminho_do_sono":
		return "inimigo"
	case "kit_de_reparo":
		return "peca"
	case "rojao_de_feira", "bomba_de_fumaca", "vela_benta", "lenha_seca", "pergaminho_do_vento_sul", "pergaminho_do_atalho":
		return ""
	}
	return "aliado"
}

// effectText puts an effect in words.
func effectText(e *Effect) string {
	who := map[string]string{"alvo": "", "inimigos": "todos: ", "si": "você: ", "aliado": "o próximo aliado a agir: ", "aliados": "todos os aliados: "}[e.To]
	switch {
	case e.Status != "":
		t := statusNames[e.Status]
		if e.N > 0 {
			t += " " + itoa(e.N)
		}
		return who + t
	case e.Brasa > 0:
		return "+" + itoa(e.Brasa) + " Brasa"
	case e.Cleanse > 1:
		return who + "tira todos os estados ruins"
	case e.Cleanse == 1:
		return who + "tira 1 estado ruim"
	case e.Mark:
		return "o próximo ataque no mesmo alvo tem +20%"
	case e.First:
		return "age antes dos inimigos na próxima rodada"
	case e.Lift:
		return who + "tira Lento e Atrapalhado"
	}
	return ""
}

// text puts what an ability does, besides its numbers, in words.
func (a *Ability) text() string {
	var out []string
	if a.Pierce >= pierceAll {
		if a.Magic {
			out = append(out, "Ignora Resistência")
		} else {
			out = append(out, "Ignora Armadura")
		}
	} else if a.Pierce > 0 {
		out = append(out, "Ignora "+itoa(a.Pierce)+" de Armadura")
	}
	if a.Bolt {
		out = append(out, "Depois, é preciso recarregar")
	}
	if a.Sure != nil {
		out = append(out, "Sempre: "+effectText(a.Sure))
	}
	if a.Hit != nil {
		out = append(out, "Se acertar: "+effectText(a.Hit))
	}
	if a.Perfect != nil {
		out = append(out, "Perfeito: "+effectText(a.Perfect))
	}
	return strings.Join(out, ". ")
}
