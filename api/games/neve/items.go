package neve

import (
	"strconv"
	"strings"
)

// Kinds of item.
const (
	ItemWeapon  = "arma"
	ItemOutfit  = "traje"
	ItemTrinket = "acessorio"
	ItemUse     = "consumivel"
	ItemCargo   = "carga" // an errand's load: it only takes up room
)

// Rarities.
const (
	RarityStart  = "inicial"
	RarityCommon = "comum"
	RarityGood   = "bom"
	RarityRare   = "raro"
	RarityRelic  = "reliquia"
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
	Uses      Attr
	Far       bool
	Abilities [2]Ability
	Plus      bool // it went through a forge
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

func weapon(id, name string, uses Attr, far bool, rarity string, price int, basic, special Ability) *Item {
	return &Item{ID: id, Name: name, Kind: ItemWeapon, Uses: uses, Far: far, Rarity: rarity, Price: price, Abilities: [2]Ability{basic, special}}
}

func init() {
	c, g, r, relic := RarityCommon, RarityGood, RarityRare, RarityRelic
	add(
		// Força: close, physical.
		weapon("espada_de_feira", "Espada de Feira", For, false, c, 20,
			Ability{Name: "Corte", Power: 7, Slots: 3, Perfect: st("alvo", StBleed, 2)},
			Ability{Name: "Estocada", Power: 5, Slots: 2, Mod: 5, Pierce: 3}),
		weapon("alfanje_gasto", "Alfanje Gasto", For, false, c, 20,
			Ability{Name: "Talho", Power: 8, Slots: 3, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Varrer", Power: 5, Slots: 3, Mod: -5, All: true}),
		weapon("malho_de_ferrador", "Malho de Ferrador", For, false, c, 26,
			Ability{Name: "Pancada", Power: 9, Slots: 4, Mod: -10, Perfect: st("alvo", StStunned, 0)},
			Ability{Name: "Quebra-guarda", Power: 5, Slots: 2, Pierce: pierceAll}),
		weapon("espada_longa_da_guarda", "Espada Longa da Guarda", For, false, g, 50,
			Ability{Name: "Corte firme", Power: 11, Slots: 3, Perfect: st("alvo", StBleed, 3)},
			Ability{Name: "Aparar", Power: 6, Slots: 2, Sure: st("si", StProtected, 0)}),
		weapon("machado_dentado", "Machado Dentado", For, false, g, 55,
			Ability{Name: "Rachar", Power: 13, Slots: 4, Mod: -10, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Giro", Power: 8, Slots: 4, All: true}),
		weapon("montante_do_passo", "Montante do Passo", For, false, r, 110,
			Ability{Name: "Golpe de montante", Power: 17, Slots: 4, Mod: -10, Perfect: st("alvo", StStunned, 0)},
			Ability{Name: "Meia-lua", Power: 11, Slots: 4, Mod: -5, All: true}),
		weapon("ticao_de_baltazar", "Tição de Baltazar", For, false, relic, 0,
			Ability{Name: "Corte em brasa", Power: 18, Slots: 3, Perfect: &Effect{To: "si", Brasa: 1}},
			Ability{Name: "Arco de fogo", Power: 12, Slots: 3, All: true, Magic: true}),

		// Destreza.
		weapon("arco_de_teixo", "Arco de Teixo", Des, true, c, 20,
			Ability{Name: "Flechada", Power: 7, Slots: 3, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Tiro rápido", Power: 4, Slots: 1, Mod: 10, Sure: &Effect{To: "si", First: true}}),
		weapon("funda_de_pastor", "Funda de Pastor", Des, true, c, 20,
			Ability{Name: "Pedrada", Power: 6, Slots: 2, Perfect: st("alvo", StRattled, 0)},
			Ability{Name: "Pedra grande", Power: 9, Slots: 3, Mod: -10, Perfect: st("alvo", StStunned, 0)}),
		weapon("par_de_adagas", "Par de Adagas", Des, false, c, 24,
			Ability{Name: "Retalhar", Power: 8, Slots: 4, Mod: 10, Perfect: st("alvo", StBleed, 3)},
			Ability{Name: "Ponto fraco", Power: 5, Slots: 2, Pierce: pierceAll}),
		weapon("lanca_de_caca", "Lança de Caça", Des, false, g, 48,
			Ability{Name: "Estocada longa", Power: 10, Slots: 3, Pierce: 2},
			Ability{Name: "Manter distância", Power: 6, Slots: 2, Perfect: st("alvo", StSlow, 0)}),
		weapon("arco_composto", "Arco Composto", Des, true, g, 55,
			Ability{Name: "Tiro longo", Power: 11, Slots: 3, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Chuva de flechas", Power: 7, Slots: 4, All: true}),
		weapon("besta_de_manivela", "Besta de Manivela", Des, true, r, 115,
			Ability{Name: "Virote", Power: 16, Slots: 2, Mod: -15},
			Ability{Name: "Virote farpado", Power: 10, Slots: 2, Perfect: st("alvo", StBleed, 4)}),
		weapon("arco_de_nuno", "Arco de Nuno", Des, true, relic, 0,
			Ability{Name: "Flecha-guia", Power: 16, Slots: 3, Mod: 5, Perfect: &Effect{To: "alvo", Mark: true}},
			Ability{Name: "Revoada", Power: 11, Slots: 3, All: true}),

		// Arcano: from afar, magic.
		weapon("cartilha_de_feiticos", "Cartilha de Feitiços", Arc, true, c, 20,
			Ability{Name: "Centelha", Power: 7, Slots: 3, Magic: true, Perfect: st("alvo", StRattled, 0)},
			Ability{Name: "Friagem", Power: 4, Slots: 2, Magic: true, Perfect: st("alvo", StSlow, 0)}),
		weapon("varinha_de_aveleira", "Varinha de Aveleira", Arc, true, c, 22,
			Ability{Name: "Faísca", Power: 6, Slots: 2, Magic: true},
			Ability{Name: "Clarão", Power: 4, Slots: 3, Magic: true, All: true, Perfect: st("inimigos", StRattled, 0)}),
		weapon("cajado_nodoso", "Cajado Nodoso", Arc, true, c, 26,
			Ability{Name: "Raio", Power: 9, Slots: 4, Magic: true, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Bordoada", Power: 5, Slots: 2}),
		weapon("cajado_de_vidro", "Cajado de Vidro-da-Serra", Arc, true, g, 52,
			Ability{Name: "Lança de luz", Power: 11, Slots: 3, Magic: true, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Estilhaço", Power: 7, Slots: 3, Mod: -5, Magic: true, All: true}),
		weapon("grimorio_do_moleiro", "Grimório do Moleiro", Arc, true, g, 55,
			Ability{Name: "Mó de vento", Power: 9, Slots: 4, Magic: true, All: true},
			Ability{Name: "Sono leve", Slots: 3, Magic: true, Perfect: st("alvo", StStunned, 0)}),
		weapon("cajado_de_ambar", "Cajado de Âmbar", Arc, true, r, 115,
			Ability{Name: "Relâmpago", Power: 16, Slots: 3, Mod: -10, Magic: true, Perfect: st("alvo", StStunned, 0)},
			Ability{Name: "Corrente", Power: 10, Slots: 3, Magic: true, All: true}),
		weapon("cajado_de_hilda", "Cajado de Hilda", Arc, true, relic, 0,
			Ability{Name: "Raio da alvorada", Power: 18, Slots: 3, Magic: true, Pierce: pierceAll, Perfect: st("alvo", StExposed, 0)},
			Ability{Name: "Clareira", Power: 11, Slots: 3, Magic: true, All: true, Sure: &Effect{To: "aliados", Lift: true}}),

		// Devoção.
		weapon("sineta_de_capela", "Sineta de Capela", Dev, true, c, 20,
			Ability{Name: "Badalada", Power: 6, Slots: 3, Magic: true, Perfect: st("aliado", StInspired, 0)},
			Ability{Name: "Alento", Heal: 7, Slots: 2}),
		weapon("bordao_de_peregrino", "Bordão de Peregrino", Dev, false, c, 22,
			Ability{Name: "Bordoada", Power: 8, Slots: 3},
			Ability{Name: "Prece", Heal: 4, Slots: 3, All: true}),
		weapon("turibulo", "Turíbulo", Dev, true, c, 26,
			Ability{Name: "Fumaça benta", Power: 5, Slots: 3, Magic: true, All: true},
			Ability{Name: "Incenso", Heal: 4, Slots: 2, Sure: &Effect{To: "alvo", Cleanse: 1}}),
		weapon("sino_de_bronze", "Sino de Bronze", Dev, true, g, 52,
			Ability{Name: "Repique", Power: 10, Slots: 3, Magic: true, Perfect: st("aliado", StInspired, 0)},
			Ability{Name: "Alento forte", Heal: 12, Slots: 2}),
		weapon("cetro_da_romaria", "Cetro da Romaria", Dev, false, g, 55,
			Ability{Name: "Golpe de cetro", Power: 11, Slots: 3, Perfect: st("si", StProtected, 0)},
			Ability{Name: "Amparo", Heal: 6, Slots: 2, Sure: st("alvo", StProtected, 0)}),
		weapon("carrilhao_de_viagem", "Carrilhão de Viagem", Dev, true, r, 115,
			Ability{Name: "Carrilhão", Power: 10, Slots: 3, Magic: true, All: true, Perfect: st("aliados", StInspired, 0)},
			Ability{Name: "Coro", Heal: 9, Slots: 3, All: true}),
		weapon("sineta_de_tobias", "Sineta de Tobias", Dev, true, relic, 0,
			Ability{Name: "Toque limpo", Power: 15, Slots: 3, Magic: true, Perfect: &Effect{To: "aliados", Cleanse: 1}},
			Ability{Name: "Alento maior", Heal: 18, Slots: 2, Sure: &Effect{To: "alvo", Cleanse: 99}}),
	)

	outfit := func(id, name, rarity string, price, arm, res, speed int, text string) *Item {
		it := &Item{ID: id, Name: name, Kind: ItemOutfit, Rarity: rarity, Price: price, Armor: arm, Resist: res, Text: text}
		it.Attr[Pre] = speed
		return it
	}
	mantle := outfit("capa_da_comitiva", "Capa da Comitiva", relic, 0, 2, 2, 0, "+1 de Brasa máxima.")
	mantle.Hearth = 1
	add(
		outfit("roupa_de_estrada", "Roupa de Estrada", RarityStart, 0, 0, 0, 0, "O que se tinha em casa."),
		outfit("gibao_acolchoado", "Gibão Acolchoado", c, 22, 1, 0, 0, ""),
		outfit("capa_de_la", "Capa de Lã Grossa", c, 24, 0, 1, 0, "Não perde Brasa na noite gelada."),
		outfit("couro_fervido", "Couro Fervido", c, 28, 2, 0, -3, ""),
		outfit("manto_de_estudante", "Manto de Estudante", c, 26, 0, 2, 0, ""),
		outfit("cota_de_malha", "Cota de Malha", g, 55, 3, 0, -5, ""),
		outfit("habito_de_romeiro", "Hábito de Romeiro", g, 52, 1, 2, 0, "Curas recebidas valem 25% mais."),
		outfit("capote_de_batedor", "Capote de Batedor", g, 50, 1, 1, 5, ""),
		outfit("couraca_da_guarda", "Couraça da Guarda do Passo", r, 115, 5, 1, -8, ""),
		outfit("manto_forrado", "Manto Forrado", r, 110, 1, 4, 0, "Não fica Lento."),
		mantle,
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
		trinket("broquel_da_alda", "Broquel da Alda", RarityStart, 0, "Com Interpor, dá mais 1 de Armadura.", func(it *Item) { it.Armor = 1 }),
		trinket("broquel_de_tabua", "Broquel de Tábua", c, 24, "", func(it *Item) { it.Armor = 1 }),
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
		trinket("pingente_de_ambar", "Pingente de Âmbar", r, 110, "+1 de Brasa máxima.", func(it *Item) { it.Hearth = 1 }),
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
		&Item{ID: "fardo_de_lenha", Name: "Fardo de Lenha", Kind: ItemCargo, Rarity: RarityStart, Text: "Encomenda para o Refúgio do Passo."},
	)

	// Every weapon can go through a forge once: two more points on both abilities.
	for _, id := range itemOrder {
		it := items[id]
		if it.Kind != ItemWeapon {
			continue
		}
		up := *it
		up.ID, up.Name, up.Plus = id+"+", it.Name+" +", true
		for i := range up.Abilities {
			if up.Abilities[i].Power > 0 {
				up.Abilities[i].Power += 2
			}
			if up.Abilities[i].Heal > 0 {
				up.Abilities[i].Heal += 2
			}
		}
		items[up.ID] = &up
	}
}

func baseID(id string) string { return strings.TrimSuffix(id, "+") }

func isRelic(id string) bool {
	it := items[id]
	return it != nil && it.Rarity == RarityRelic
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
	case "lenha_seca", "pergaminho_do_vento_sul", "pergaminho_do_atalho", "vela_benta", "geleia_da_vo":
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
