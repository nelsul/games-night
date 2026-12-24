package neve

// Move is one of a creature's attacks.
type Move struct {
	Name    string
	Power   int
	Slots   int
	All     bool
	Magic   bool
	Pierce  int
	Perfect *Effect // on whoever it hit
	// A move that hurts nobody works when it gets Need successes.
	Need    int
	Effect  *Effect // To: alvo, or aliados for the whole company
	Special string  // rules of its own (combat.go, special)
	Aloft   bool    // it ends in the air, until the creature's next turn
	Far     bool    // it reaches the back row; magic always does
	Arm     bool    // done with what it carries: weaker once that breaks, and it wears
	Text    string  // for moves whose rule needs words
	Brief   string  // the same in few words, for the creature's card; Text when it is short enough
}

// FoeDef is a kind of creature.
type FoeDef struct {
	ID       string
	Name     string
	Level    int
	Life     int
	Armor    int
	Resist   int
	Speed    int
	Aim      int
	Moves    []Move
	Pattern  []int // its moves in order; then it starts again
	Trait    string
	TraitTxt string
	Elite    bool // guardians, omens, Nuno and the Invernia: never stunned
	Guardian int  // gold of a guardian; 0 for everyone else
	Region   int
	Back     bool   // it stands in the back row
	Weapon   string // what it carries, and leaves behind
	Shield   string
	Outfit   string
	Leaves   string // what a beast leaves, now and then
}

// far says a move reaches whoever stands in the back.
func (m *Move) far() bool { return m.Far || m.Magic || m.All }

// Traits with rules of their own.
const (
	TraitStraw  = "palha"     // magic hurts it 2 more
	TraitShy    = "arisco"    // the first attack against it has -15%
	TraitPounce = "bote"      // +2 damage when it acts before its target
	TraitCoward = "covarde"   // runs with 5 life or less
	TraitPack   = "matilha"   // +1 damage per other wolf standing
	TraitSleepy = "sonolento" // does nothing on the first round
	TraitCloud  = "nuvem"     // poisons whoever fells it from close
	TraitGhost  = "sem_corpo" // physical damage is 3 less
	TraitWisp   = "tremeluz"  // four-slot attacks have -10% against it
	TraitFlies  = "voa"       // only ranged weapons reach it after its dive
	TraitBrittl = "fragil"    // +3 from an attack that spent Brasa
	TraitMelts  = "derrete"   // magic hurts it 3 more
	TraitRage   = "galhada"   // at half life its Galhada hits harder
	TraitTide   = "mare"      // at half life the mist comes every even turn
)

// Regions of whoever comes from no region at all.
const (
	regionOmen = -1
	regionIce  = -2
)

var foes = map[string]*FoeDef{}

var foeOrder []string

func addFoe(region int, list ...*FoeDef) {
	for _, f := range list {
		f.Region = region
		foes[f.ID] = f
		foeOrder = append(foeOrder, f.ID)
	}
}

func init() {
	addFoe(0,
		&FoeDef{ID: "espantalho_torto", Name: "Espantalho Torto", Level: 1, Life: 18, Speed: 40, Aim: 65,
			Trait: TraitStraw, TraitTxt: "Palha seca: magia causa +2.",
			Moves: []Move{
				{Name: "Braçada", Power: 6, Slots: 3},
				{Name: "Susto", Slots: 2, Need: 1, Far: true, Effect: st("alvo", StRattled, 0)},
			}, Pattern: []int{0, 0, 1}},
		&FoeDef{ID: "corvo_do_restolho", Back: true, Leaves: "garra_de_fera", Name: "Corvo-do-Restolho", Level: 1, Life: 14, Speed: 85, Aim: 70,
			Trait: TraitShy, TraitTxt: "Arisco: o primeiro ataque só contra ele tem −15%.",
			Moves: []Move{
				{Name: "Bicada", Power: 5, Slots: 2, Far: true},
				{Name: "Furto", Special: "furto", Text: "leva 5 de ouro; volta se ele cair nesta luta", Brief: "leva 5 de ouro"},
			}, Pattern: []int{0, 1, 0}},
		&FoeDef{ID: "raposa_gatuna", Leaves: "couro_de_fera", Name: "Raposa Gatuna", Level: 1, Life: 16, Speed: 75, Aim: 70,
			Trait: TraitPounce, TraitTxt: "Bote: se age antes do alvo, causa +2.",
			Moves: []Move{{Name: "Mordida", Power: 6, Slots: 2, Perfect: st("alvo", StBleed, 1)}}, Pattern: []int{0}},
		&FoeDef{ID: "javali_ruivo", Leaves: "presa_de_fera", Name: "Javali Ruivo", Level: 2, Life: 28, Armor: 1, Speed: 55, Aim: 68,
			Moves: []Move{
				{Name: "Fuçar", Special: "preparo", Text: "a próxima Investida causa +3", Brief: "+3 na Investida"},
				{Name: "Investida", Power: 8, Slots: 3, Perfect: st("alvo", StStunned, 0)},
				{Name: "Mordida", Power: 6, Slots: 2},
			}, Pattern: []int{0, 1, 2}},
		&FoeDef{ID: "salteador", Weapon: "machadinha_de_lenha", Outfit: "gibao_acolchoado", Name: "Salteador", Level: 2, Life: 26, Speed: 60, Aim: 70,
			Trait: TraitCoward, TraitTxt: "Covarde: com 5 de vida ou menos, tenta fugir.",
			Moves: []Move{
				{Name: "Machadada", Power: 7, Slots: 3, Arm: true},
				{Name: "Rasteira", Power: 5, Slots: 2, Perfect: st("alvo", StExposed, 0)},
			}, Pattern: []int{0, 1, 0}},
		&FoeDef{ID: "ceifador_de_palha", Name: "O Ceifador de Palha", Level: 3, Life: 130, Armor: 1, Speed: 50, Aim: 72,
			Elite: true, Guardian: 40, Trait: TraitStraw, TraitTxt: "Palha seca: magia causa +2.",
			Moves: []Move{
				{Name: "Colher", Power: 13, Slots: 3, Perfect: st("alvo", StBleed, 2)},
				{Name: "Foice Larga", Power: 6, Slots: 4, All: true},
				{Name: "Erguer Espantalhos", Special: "erguer", Text: "chama 1 Espantalho Torto", Brief: "+1 Espantalho"},
			}, Pattern: []int{0, 1, 2}},
	)
	addFoe(1,
		&FoeDef{ID: "lobo_de_cobre", Leaves: "couro_de_fera", Name: "Lobo-de-Cobre", Level: 3, Life: 35, Speed: 78, Aim: 72,
			Trait: TraitPack, TraitTxt: "Matilha: +1 de dano por outro lobo em pé.",
			Moves: []Move{
				{Name: "Mordida", Power: 12, Slots: 2, Perfect: st("alvo", StBleed, 2)},
				{Name: "Uivo", Special: "uivo", Text: "todos os lobos ficam Inspirados", Brief: "inspira os lobos"},
			}, Pattern: []int{0, 0, 1}},
		&FoeDef{ID: "urso_sonolento", Leaves: "couro_de_fera", Name: "Urso Sonolento", Level: 4, Life: 54, Armor: 2, Speed: 35, Aim: 70,
			Trait: TraitSleepy, TraitTxt: "Sonolento: não age na primeira rodada.",
			Moves: []Move{
				{Name: "Patada", Power: 15, Slots: 3},
				{Name: "Abraço", Power: 12, Slots: 3, Perfect: st("alvo", StStunned, 0)},
			}, Pattern: []int{0, 1}},
		&FoeDef{ID: "cogumelo_andante", Name: "Cogumelo Andante", Level: 3, Life: 32, Resist: 2, Speed: 30, Aim: 68,
			Trait: TraitCloud, TraitTxt: "Nuvem: quem o derruba de perto fica Envenenado 1.",
			Moves: []Move{
				{Name: "Esporos", Power: 5, Slots: 3, All: true, Perfect: st("alvo", StPoison, 2)},
				{Name: "Cabeçada", Power: 10, Slots: 2},
			}, Pattern: []int{0, 1}},
		&FoeDef{ID: "tecela_de_folhas", Name: "Tecelã-de-Folhas", Level: 4, Life: 40, Armor: 1, Speed: 70, Aim: 74,
			Moves: []Move{
				{Name: "Teia", Slots: 3, Need: 2, Far: true, Effect: st("alvo", StSlow, 0)},
				{Name: "Picada", Power: 12, Slots: 2, Perfect: st("alvo", StPoison, 2)},
			}, Pattern: []int{0, 1, 1}},
		&FoeDef{ID: "carvoeiro_renegado", Back: true, Outfit: "couro_fervido", Name: "Carvoeiro Renegado", Level: 4, Life: 42, Resist: 1, Speed: 55, Aim: 74,
			Moves: []Move{
				{Name: "Fumaça", Slots: 3, Need: 2, All: true, Effect: st("alvo", StRattled, 0)},
				{Name: "Tição", Power: 13, Slots: 3, Magic: true, Perfect: st("alvo", StExposed, 0)},
			}, Pattern: []int{0, 1, 1}},
		&FoeDef{ID: "lobo_claro", Leaves: "presa_de_fera", Name: "Lobo de Pelo Claro", Level: 5, Life: 54, Speed: 80, Aim: 74,
			Trait: TraitPack, TraitTxt: "Matilha: +1 de dano por outro lobo em pé.",
			Moves: []Move{
				{Name: "Mordida", Power: 13, Slots: 2, Perfect: st("alvo", StBleed, 2)},
				{Name: "Uivo", Special: "uivo", Text: "todos os lobos ficam Inspirados", Brief: "inspira os lobos"},
			}, Pattern: []int{1, 0, 0}},
		&FoeDef{ID: "velha_galhada", Name: "A Velha Galhada", Level: 5, Life: 235, Armor: 2, Resist: 2, Speed: 60, Aim: 75,
			Elite: true, Guardian: 60, Trait: TraitRage, TraitTxt: "Com metade da vida, a Galhada fica mais forte.",
			Moves: []Move{
				{Name: "Bramido", Slots: 3, Need: 2, All: true, Effect: st("alvo", StRattled, 0), Special: "bramido", Text: "e ela fica Protegida"},
				{Name: "Galhada", Power: 19, Slots: 3},
				{Name: "Pisotear", Power: 10, Slots: 4, All: true, Perfect: st("alvo", StSlow, 0)},
			}, Pattern: []int{0, 1, 2, 1}},
	)
	addFoe(2,
		&FoeDef{ID: "eco_da_bruma", Back: true, Name: "Eco da Bruma", Level: 5, Life: 42, Resist: 4, Speed: 65, Aim: 75,
			Trait: TraitGhost, TraitTxt: "Sem corpo: golpes físicos causam −3.",
			Moves: []Move{
				{Name: "Voz Conhecida", Slots: 3, Need: 2, Far: true, Special: "voz", Text: "tira 1 Brasa, ou 2 Faíscas", Brief: "tira Brasa/Faísca"},
				{Name: "Toque Frio", Power: 15, Slots: 3, Magic: true, Perfect: st("alvo", StSlow, 0)},
			}, Pattern: []int{0, 1, 1}},
		&FoeDef{ID: "sapo_boi", Leaves: "couro_de_fera", Name: "Sapo-Boi do Charco", Level: 5, Life: 61, Armor: 1, Speed: 40, Aim: 72,
			Moves: []Move{
				{Name: "Coaxo", Slots: 3, Need: 2, All: true, Effect: st("alvo", StRattled, 0)},
				{Name: "Linguada", Power: 14, Slots: 2, Far: true, Perfect: st("alvo", StExposed, 0)},
				{Name: "Salto", Power: 17, Slots: 3},
			}, Pattern: []int{0, 1, 2}},
		&FoeDef{ID: "fogo_fatuo", Back: true, Name: "Fogo-Fátuo", Level: 5, Life: 30, Resist: 3, Speed: 90, Aim: 78,
			Trait: TraitWisp, TraitTxt: "Tremeluz: ataques de 4 slots só contra ele têm −10%.",
			Moves: []Move{
				{Name: "Atrair", Slots: 2, Need: 1, Far: true, Effect: st("alvo", StExposed, 0)},
				{Name: "Fagulha", Power: 13, Slots: 2, Magic: true},
			}, Pattern: []int{0, 1, 1}},
		&FoeDef{ID: "cavaleiro_afogado", Weapon: "espada_longa_da_guarda", Shield: "broquel_de_tabua", Outfit: "cota_de_malha", Name: "Cavaleiro Afogado", Level: 6, Life: 70, Resist: 1, Speed: 35, Aim: 75,
			Moves: []Move{
				{Name: "Escudo de Limo", Special: "proteger", Text: "fica Protegido"},
				{Name: "Espada Enferrujada", Power: 18, Slots: 3, Arm: true, Perfect: st("alvo", StBleed, 3)},
			}, Pattern: []int{0, 1, 1}},
		&FoeDef{ID: "garca_cinzenta", Leaves: "garra_de_fera", Name: "Garça Cinzenta", Level: 6, Life: 53, Resist: 1, Speed: 80, Aim: 76,
			Trait: TraitFlies, TraitTxt: "Voa: depois do Voo Rasante, só armas de longe a alcançam até o próximo turno dela. Depois da Bicada Longa, fica no chão.",
			Moves: []Move{
				{Name: "Bicada Longa", Power: 17, Slots: 2, Far: true, Pierce: pierceAll},
				{Name: "Voo Rasante", Power: 11, Slots: 3, All: true, Aloft: true},
			}, Pattern: []int{0, 1}},
		&FoeDef{ID: "barqueiro", Name: "O Barqueiro", Level: 7, Life: 240, Armor: 2, Resist: 3, Speed: 55, Aim: 78,
			Elite: true, Guardian: 80, Trait: TraitTide, TraitTxt: "Com metade da vida, a Maré de Bruma vem em todo turno par.",
			Moves: []Move{
				{Name: "Remo", Power: 20, Slots: 3, Perfect: st("alvo", StStunned, 0)},
				{Name: "Maré de Bruma", Power: 11, Slots: 3, All: true, Magic: true, Perfect: st("alvo", StSlow, 0)},
				{Name: "Cobrar a Travessia", Special: "cobrar", Text: "leva 15 de ouro; sem ouro, 12 de dano em todos", Brief: "−15 de ouro, ou 12 em todos"},
				{Name: "Chamar o Afogado", Special: "afogado", Text: "chama 1 Cavaleiro Afogado", Brief: "+1 Afogado"},
			}, Pattern: []int{0, 1, 2, 0, 3}},
		// Nobody has to fight it: it sleeps off the road, with the hammer inside.
		&FoeDef{ID: toad, Name: "O Grande Sapo Lendário", Level: 7, Life: 300, Armor: 3, Resist: 1, Speed: 25, Aim: 76,
			Elite: true, Trait: TraitSleepy, TraitTxt: "Parece pedra: não age na primeira rodada.",
			Moves: []Move{
				{Name: "Linguada", Power: 23, Slots: 2, Far: true, Perfect: st("alvo", StExposed, 0)},
				{Name: "Engolir", Slots: 2, Need: 1, Far: true, Special: "engolir", Text: "engole a arma do alvo, até a Barrigada", Brief: "engole a arma"},
				{Name: "Barrigada", Power: 17, Slots: 4, All: true, Special: "cuspir", Text: "cospe a arma engolida", Brief: "cospe a arma", Perfect: st("alvo", StSlow, 0)},
			}, Pattern: []int{0, 0, 1, 0, 2}},
	)
	addFoe(3,
		&FoeDef{ID: "gelido", Name: "Gélido", Level: 7, Life: 69, Armor: 3, Resist: 2, Speed: 50, Aim: 78,
			Trait: TraitBrittl, TraitTxt: "Frágil ao calor: ataques com slot reacendido causam +3.",
			Moves: []Move{
				{Name: "Lança de Gelo", Power: 21, Slots: 3, Far: true, Perfect: st("alvo", StSlow, 0)},
				{Name: "Estilhaçar", Power: 13, Slots: 4, All: true},
			}, Pattern: []int{0, 0, 1}},
		&FoeDef{ID: "lince_das_neves", Leaves: "garra_de_fera", Name: "Lince-das-Neves", Level: 7, Life: 58, Speed: 92, Aim: 80,
			TraitTxt: "Rondar: se ninguém o ferir até o próximo turno dele, o Bote é Perfeito.",
			Moves: []Move{
				{Name: "Rondar", Special: "rondar", Text: "se não levar dano, o próximo Bote é Perfeito", Brief: "ileso: Bote Perfeito"},
				{Name: "Bote", Power: 20, Slots: 2, Perfect: st("alvo", StBleed, 3)},
			}, Pattern: []int{0, 1, 1}},
		&FoeDef{ID: "rola_neve", Name: "Rola-Neve", Level: 7, Life: 87, Armor: 2, Speed: 30, Aim: 74,
			Trait: TraitMelts, TraitTxt: "Derrete: magia causa +3. Cresce a cada rolada.",
			Moves: []Move{{Name: "Rolar", Power: 12, Slots: 4, All: true, Special: "rolar"}}, Pattern: []int{0}},
		&FoeDef{ID: "gargula_de_gelo", Name: "Gárgula de Gelo", Level: 8, Life: 84, Armor: 4, Resist: 4, Speed: 45, Aim: 78,
			Trait: TraitFlies, TraitTxt: "Voa: depois do Mergulho, só armas de longe a alcançam até o próximo turno dela. Depois da Casca de Gelo, fica no chão.",
			Moves: []Move{
				{Name: "Casca de Gelo", Special: "proteger", Text: "fica Protegida"},
				{Name: "Mergulho", Power: 24, Slots: 3, Far: true, Aloft: true, Perfect: st("alvo", StStunned, 0)},
			}, Pattern: []int{0, 1, 1}},
		&FoeDef{ID: "monge_oco", Back: true, Weapon: "bordao_de_peregrino", Name: "Monge Oco", Level: 8, Life: 72, Armor: 1, Resist: 3, Speed: 55, Aim: 78,
			Moves: []Move{
				{Name: "Sino Mudo", Slots: 3, Need: 2, Far: true, Effect: st("alvo", StMuted, 0)},
				{Name: "Cajadada", Power: 21, Slots: 3, Arm: true},
				{Name: "Ladainha", Special: "ladainha", Text: "cura 15 do companheiro mais ferido, ou dele mesmo", Brief: "cura 15 de um"},
			}, Pattern: []int{0, 1, 2}},
		&FoeDef{ID: "nuno", Name: "Nuno, o da última porta", Level: 9, Life: 250, Armor: 2, Resist: 2, Speed: 72, Aim: 82, Elite: true, Guardian: 90, Back: true, Weapon: "arco_de_nuno",
			TraitTxt: "Sessenta anos de pé. A cada rodada par, ele protege a porta.",
			Moves: []Move{
				{Name: "Flecha Gelada", Power: 24, Slots: 3, Far: true, Arm: true, Perfect: st("alvo", StSlow, 0)},
				{Name: "Revoada", Power: 13, Slots: 3, All: true, Arm: true},
				{Name: "Guardar a Porta", Special: "proteger", Text: "fica Protegido"},
				{Name: "Flecha-guia", Power: 28, Slots: 2, Far: true, Arm: true, Pierce: pierceAll, Perfect: st("alvo", StExposed, 0)},
			}, Pattern: []int{0, 2, 1, 3}},
		&FoeDef{ID: "invernia", Name: "A Invernia", Level: 10, Life: 230, Armor: 3, Resist: 3, Speed: 60, Aim: 80, Elite: true,
			TraitTxt: "O Manto. Quando ele cair, a lembrança de quem veio antes aquece a comitiva.",
			Moves: []Move{
				{Name: "Garra de Gelo", Power: 30, Slots: 3, Perfect: st("alvo", StExposed, 0)},
				{Name: "Sopro Branco", Power: 17, Slots: 4, All: true, Magic: true, Perfect: st("alvo", StSlow, 0)},
				{Name: "Apagar", Special: "apagar", Text: "cada herói perde 1 Brasa, ou 6 de vida", Brief: "todos: −1 Brasa ou −6 de vida"},
				{Name: "Nevasca", Special: "nevasca", Text: "prepara " + itoa(stormPower) + " de dano em todos; " + itoa(stormBreaks) + " de dano nela cancelam", Brief: itoa(stormPower) + " em todos depois; " + itoa(stormBreaks) + " nela cancelam"},
				{Name: "Nevasca cai", Special: "nevasca_cai", Text: itoa(stormPower) + " de dano em todos"},
			}, Pattern: []int{0, 1, 2, 3, 4}},
		&FoeDef{ID: "invernia_tormenta", Name: "A Tormenta", Level: 10, Life: 170, Armor: 2, Resist: 2, Speed: 75, Aim: 82, Elite: true,
			TraitTxt: "O inverno preso nela quer sair. O Coração, atrás dela, lhe dá a vida que tem.",
			Moves: []Move{
				{Name: "Estilhaços", Power: 15, Slots: 3, All: true},
				{Name: "Silêncio", Special: "silencio", Text: "ninguém cura até a próxima rodada"},
				{Name: "Último Frio", Power: 33, Slots: 3, Magic: true},
			}, Pattern: []int{0, 1, 2}},
		&FoeDef{ID: "coracao_da_invernia", Name: "O Coração da Invernia", Level: 10, Life: 60, Armor: 1, Resist: 1, Speed: 20, Aim: 80, Elite: true, Back: true,
			TraitTxt: "O inverno que ela prendeu. Fica atrás: só lança, tiro e magia alcançam.",
			Moves: []Move{
				{Name: "Bater", Special: "bater", Text: "dá " + itoa(beat) + " da própria vida à Tormenta", Brief: "dá " + itoa(beat) + " de vida a ela"},
			}, Pattern: []int{0}},
		&FoeDef{ID: "alvorada", Name: "Alvorada", Level: 10, Life: 120, Resist: 1, Speed: 55, Aim: 78, Elite: true,
			TraitTxt: "Quem ela era. Às vezes, ela lembra.",
			Moves: []Move{
				{Name: "Não me esqueçam", Power: 16, Slots: 3, All: true, Magic: true, Perfect: st("alvo", StWeak, 0)},
				{Name: "Mãos Frias", Power: 28, Slots: 3, Magic: true, Perfect: st("alvo", StSlow, 0)},
				{Name: "Lembrar", Special: "lembrar", Text: "ela para, e fica Exposta"},
			}, Pattern: []int{0, 1, 2}},
	)
	// The frozen warriors are written for the first region: each one after it makes them stronger,
	// and gives them better things to carry (frozenGear).
	addFoe(regionIce,
		&FoeDef{ID: "congelado_espada", Name: "Cavaleiro Congelado", Level: 2, Life: 24, Speed: 45, Aim: 70,
			TraitTxt: "Subiu e não voltou. Vencido, dorme no gelo e larga o que leva.",
			Moves: []Move{
				{Name: "Golpe Duro", Power: 7, Slots: 3, Arm: true, Perfect: st("alvo", StBleed, 2)},
				{Name: "Erguer o Escudo", Special: "proteger", Text: "fica Protegido"},
			}, Pattern: []int{0, 0, 1}},
		&FoeDef{ID: "congelado_lanca", Name: "Lanceira Congelada", Level: 2, Life: 20, Speed: 55, Aim: 72,
			TraitTxt: "A lança alcança a fileira de trás.",
			Moves: []Move{
				{Name: "Estocada Longa", Power: 7, Slots: 3, Far: true, Arm: true, Perfect: st("alvo", StExposed, 0)},
				{Name: "Varrer com o Cabo", Power: 4, Slots: 3, All: true, Arm: true},
			}, Pattern: []int{0, 0, 1}},
		&FoeDef{ID: "congelado_arco", Name: "Arqueiro Congelado", Level: 2, Life: 16, Speed: 65, Aim: 74, Back: true,
			TraitTxt: "Atira de trás, em qualquer um.",
			Moves: []Move{
				{Name: "Flecha de Gelo", Power: 6, Slots: 2, Far: true, Arm: true, Perfect: st("alvo", StSlow, 0)},
			}, Pattern: []int{0}},
		&FoeDef{ID: "congelado_mago", Name: "Maga Congelada", Level: 2, Life: 15, Resist: 2, Speed: 50, Aim: 72, Back: true,
			TraitTxt: "A magia dela ignora Armadura.",
			Moves: []Move{
				{Name: "Friagem", Power: 7, Slots: 3, Magic: true, Arm: true},
				{Name: "Sopro", Power: 4, Slots: 3, Magic: true, All: true, Arm: true, Perfect: st("alvo", StSlow, 0)},
			}, Pattern: []int{0, 1}},
		&FoeDef{ID: "congelado_malho", Name: "Guardiã Congelada", Level: 2, Life: 26, Armor: 1, Speed: 30, Aim: 70,
			TraitTxt: "Lenta e pesada. Protege quem está ao lado.",
			Moves: []Move{
				{Name: "Pancada", Power: 9, Slots: 3, Arm: true, Perfect: st("alvo", StRattled, 0)},
				{Name: "Muralha", Special: "muralha", Text: "todos os inimigos ficam Protegidos", Brief: "protege todos"},
			}, Pattern: []int{1, 0, 0}},
	)
	// The omens' creatures are written for level 6; fightOmen moves them to their region.
	addFoe(regionOmen,
		&FoeDef{ID: "uivante", Name: "O Uivante", Level: 6, Life: 117, Armor: 1, Resist: 2, Speed: 85, Aim: 78, Elite: true,
			Moves: []Move{
				{Name: "Uivo", Slots: 3, Need: 2, All: true, Effect: st("alvo", StRattled, 0)},
				{Name: "Rajada", Power: 11, Slots: 3, All: true, Magic: true, Perfect: st("alvo", StSlow, 0)},
			}, Pattern: []int{0, 1, 1}},
		&FoeDef{ID: "ceifeira_de_geada", Name: "A Ceifeira de Geada", Level: 6, Life: 126, Armor: 2, Resist: 2, Speed: 60, Aim: 78, Elite: true,
			Moves: []Move{
				{Name: "Murchar", Slots: 3, Need: 2, All: true, Effect: st("alvo", StWeak, 0)},
				{Name: "Foice Fria", Power: 20, Slots: 3, Special: "sugar", Text: "cura metade do dano"},
			}, Pattern: []int{0, 1, 1}},
		&FoeDef{ID: "coruja_palida", Name: "A Coruja Pálida", Level: 6, Life: 105, Resist: 2, Speed: 95, Aim: 82, Elite: true,
			Moves: []Move{
				{Name: "Garras Silenciosas", Power: 18, Slots: 2, Far: true, Pierce: pierceAll},
				{Name: "Olhar", Slots: 3, Need: 3, Far: true, Effect: st("alvo", StStunned, 0)},
			}, Pattern: []int{0, 0, 1}},
		&FoeDef{ID: "lobo_magro", Name: "O Lobo Magro", Level: 6, Life: 135, Armor: 1, Speed: 75, Aim: 78, Elite: true,
			Moves: []Move{
				{Name: "Rosnar", Slots: 2, Need: 1, Far: true, Effect: st("alvo", StExposed, 0)},
				{Name: "Devorar", Power: 19, Slots: 3, Special: "devorar", Text: "com 2 sucessos leva 1 consumível"},
			}, Pattern: []int{0, 1, 1}},
		&FoeDef{ID: "dama_do_silencio", Name: "A Dama do Silêncio", Level: 6, Life: 108, Resist: 4, Speed: 65, Aim: 80, Elite: true,
			Moves: []Move{
				{Name: "Calar", Slots: 3, Need: 2, Far: true, Effect: st("alvo", StMuted, 0)},
				{Name: "Dedos Frios", Power: 17, Slots: 3, Magic: true, Special: "dedos", Text: "com 2 sucessos tira 1 Brasa"},
			}, Pattern: []int{0, 1, 1}},
	)
}

// OmenDef is one of winter's five omens; three come in a journey.
type OmenDef struct {
	ID   string
	Name string
	Text string
	Foe  string
}

var omens = []OmenDef{
	{"vento_cortante", "Vento Cortante", "Todos têm 1 passo a menos por dia.", "uivante"},
	{"geada_negra", "Geada Negra", "Toda cura vale 30% menos.", "ceifeira_de_geada"},
	{"noite_comprida", "Noite Comprida", "A comitiva só vê 1 hexágono à volta.", "coruja_palida"},
	{"fome_de_inverno", "Fome de Inverno", "Preços 50% mais altos, e a estalagem só devolve metade da vida.", "lobo_magro"},
	{"silencio_branco", "Silêncio Branco", "Faíscas não viram Brasa.", "dama_do_silencio"},
}

func omenIDs() []string {
	var out []string
	for _, o := range omens {
		out = append(out, o.ID)
	}
	return out
}

func omenDef(id string) *OmenDef {
	for i := range omens {
		if omens[i].ID == id {
			return &omens[i]
		}
	}
	return nil
}

// groups are the six companies each region draws four from.
var groups = [4][][]string{
	{
		{"espantalho_torto", "corvo_do_restolho"},
		{"raposa_gatuna", "raposa_gatuna"},
		{"javali_ruivo"},
		{"salteador", "raposa_gatuna"},
		{"salteador", "salteador"},
		{"espantalho_torto", "espantalho_torto", "corvo_do_restolho"},
	},
	{
		{"lobo_de_cobre", "lobo_de_cobre"},
		{"urso_sonolento"},
		{"cogumelo_andante", "cogumelo_andante", "lobo_de_cobre"},
		{"tecela_de_folhas", "cogumelo_andante"},
		{"carvoeiro_renegado", "lobo_de_cobre"},
		{"lobo_de_cobre", "lobo_de_cobre", "lobo_de_cobre"},
	},
	{
		{"eco_da_bruma", "fogo_fatuo"},
		{"sapo_boi", "garca_cinzenta"},
		{"cavaleiro_afogado", "eco_da_bruma"},
		{"fogo_fatuo", "fogo_fatuo", "eco_da_bruma"},
		{"garca_cinzenta", "garca_cinzenta"},
		{"cavaleiro_afogado", "sapo_boi"},
	},
	{
		{"gelido", "lince_das_neves"},
		{"rola_neve", "gelido"},
		{"gargula_de_gelo", "monge_oco"},
		{"gelido", "gelido"},
		{"lince_das_neves", "monge_oco"},
		{"lince_das_neves", "lince_das_neves", "rola_neve"},
	},
}

// extras join groups of two where the ice has come: the lowest level of each region below it.
var extras = [regions - 1]string{"espantalho_torto", "lobo_de_cobre", "fogo_fatuo"}

// toad is the Grande Sapo.
const toad = "grande_sapo"

var guardians = [3]string{"ceifador_de_palha", "velha_galhada", "barqueiro"}

// frozenBands are the companies of frozen warriors, as the ice has them walk.
var frozenBands = [][]string{
	{"congelado_espada", "congelado_arco"},
	{"congelado_lanca", "congelado_mago"},
	{"congelado_malho", "congelado_arco"},
	{"congelado_espada", "congelado_lanca"},
	{"congelado_malho", "congelado_mago"},
}

// frozenGear is what a frozen warrior went up the mountain with, by region.
var frozenGear = map[string][regions][3]string{ // weapon, shield, outfit
	"congelado_espada": {
		{"espada_de_feira", "broquel_de_tabua", "couro_fervido"}, {"espada_longa_da_guarda", "broquel_de_tabua", "cota_de_malha"},
		{"espada_longa_da_guarda", "escudo_da_guarda", "placas_amassadas"}, {"espada_longa_da_guarda", "escudo_da_serra", "placas_amassadas"},
	},
	"congelado_lanca": {
		{"lanca_de_colheita", "", "gibao_acolchoado"}, {"lanca_de_caca", "", "couro_fervido"},
		{"lanca_de_caca", "", "cota_de_malha"}, {"lanca_do_passo", "", "cota_de_malha"},
	},
	"congelado_arco": {
		{"arco_de_teixo", "", "gibao_acolchoado"}, {"arco_composto", "", "capote_de_batedor"},
		{"arco_composto", "", "capote_de_batedor"}, {"besta_de_manivela", "", "capote_de_batedor"},
	},
	"congelado_mago": {
		{"varinha_de_aveleira", "", "manto_de_estudante"}, {"cajado_de_vidro", "", "manto_de_estudante"},
		{"cajado_de_vidro", "", "habito_de_romeiro"}, {"cajado_de_gelo", "", "manto_forrado"},
	},
	"congelado_malho": {
		{"malho_de_ferrador", "broquel_de_tabua", "couro_fervido"}, {"machado_dentado", "broquel_de_tabua", "cota_de_malha"},
		{"machado_dentado", "escudo_da_guarda", "placas_amassadas"}, {"machado_de_guerra", "", "couraca_da_guarda"},
	},
}

// bosses is who comes next when one of the Invernia's faces falls.
var bosses = map[string]string{"invernia": "invernia_tormenta", "invernia_tormenta": "alvorada"}

// great says a creature is one of the Invernia's faces.
func great(id string) bool { return id == "alvorada" || bosses[id] != "" }
