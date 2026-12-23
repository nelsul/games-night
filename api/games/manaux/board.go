package manaux

// The board: 40 spaces around Manaus, starting at the Encontro das Águas and going
// clockwise (the same layout as the classic property game: four corners and nine
// spaces per side). Prices follow how expensive each neighborhood is.

// Space kinds.
const (
	KindStart  = "start"  // Encontro das Águas: R$ 200 every time you pass
	KindProp   = "prop"   // a neighborhood you can buy and build on
	KindBoat   = "boat"   // transport: rent grows with how many you own
	KindInst   = "inst"   // technology institute: rent is the dice times 4 or 10
	KindCard   = "card"   // draw a card from Deck
	KindTax    = "tax"    // IPTU: pay 10% of everything you own
	KindJail   = "jail"   // Djalma Batista: stuck in traffic (or just passing by)
	KindPot    = "pot"    // Banho no Igarapé: take the pot
	KindGoJail = "gojail" // Pegou o ônibus errado: go to the Djalma Batista
	KindFree   = "zf"     // Zona Franca: build at half price this turn
)

// Decks.
const (
	DeckPorto  = "porto"  // Notícia do Porto: city news, mostly moves you
	DeckFeira  = "feira"  // Conversa de Feira: money from the street
	DeckEdital = "edital" // Edital de P&D: technology money (institute owners get R$ 50)
)

// Group is a set of neighborhoods. Own all of them to double the rent and to build.
type Group struct {
	Name  string `json:"name"`
	Color string `json:"color"`
	// Build is the price of one construction step on any neighborhood of the group.
	Build int `json:"build"`
}

var Groups = []Group{
	{"Leste", "#9b6a4a", 50 * K},
	{"Norte", "#5fb4e8", 50 * K},
	{"Centro", "#e8559a", 100 * K},
	{"Oeste", "#f0913a", 100 * K},
	{"Centro-Oeste", "#b07cf0", 150 * K},
	{"Centro-Sul", "#3fbf6f", 150 * K},
	{"Nobre", "#e23d3d", 200 * K},
	{"Luxo", "#f2c230", 200 * K},
}

// Levels are the construction steps on a neighborhood; Rent has one value per level.
var Levels = []string{"Terreno", "Puxadinho", "Casa", "Sobrado", "Prédio"}

const MaxLevel = 4

type Space struct {
	Name  string `json:"name"`
	Kind  string `json:"kind"`
	Group int    `json:"group"` // -1 when it's not a neighborhood
	Price int    `json:"price,omitempty"`
	// Rent of a neighborhood at each level (Terreno, Puxadinho, Casa, Sobrado, Prédio).
	Rent []int `json:"rent,omitempty"`
	// River: a riverside neighborhood (half rent in the cheia, double in the vazante) or
	// a boat (double in the cheia, half in the vazante).
	River bool   `json:"river,omitempty"`
	Deck  string `json:"deck,omitempty"`
}

// K is a thousand reais: the board is written in thousands and played in reais.
const K = 1000

func prop(name string, g, price int, river bool, rent ...int) Space {
	r := make([]int, len(rent))
	for i, v := range rent {
		r[i] = v * K
	}
	return Space{Name: name, Kind: KindProp, Group: g, Price: price * K, Rent: r, River: river}
}
func other(name, kind string) Space { return Space{Name: name, Kind: kind, Group: -1} }
func card(name, deck string) Space  { return Space{Name: name, Kind: KindCard, Group: -1, Deck: deck} }
func boat(name string, river bool) Space {
	return Space{Name: name, Kind: KindBoat, Group: -1, Price: 200 * K, River: river}
}
func institute(name string) Space {
	return Space{Name: name, Kind: KindInst, Group: -1, Price: 150 * K}
}

var Board = []Space{
	other("Encontro das Águas", KindStart),
	prop("Jorge Teixeira", 0, 60, false, 2, 10, 30, 90, 250),
	card("Conversa de Feira", DeckFeira),
	prop("Zumbi", 0, 60, false, 4, 20, 60, 180, 450),
	other("IPTU", KindTax),
	boat("Balsa", true),
	prop("Cidade Nova", 1, 100, false, 6, 30, 90, 270, 550),
	card("Notícia do Porto", DeckPorto),
	prop("Santa Etelvina", 1, 100, false, 6, 30, 90, 270, 550),
	prop("Monte das Oliveiras", 1, 120, false, 8, 40, 100, 300, 600),
	other("Djalma Batista", KindJail),
	prop("Educandos", 2, 140, true, 10, 50, 150, 450, 750),
	institute("Instituto Sídio"),
	prop("Cachoeirinha", 2, 140, false, 10, 50, 150, 450, 750),
	prop("Centro", 2, 160, true, 12, 60, 180, 500, 900),
	boat("Recreio", true),
	prop("Compensa", 3, 180, true, 14, 70, 200, 550, 950),
	card("Edital de P&D", DeckEdital),
	prop("São Raimundo", 3, 180, true, 14, 70, 200, 550, 950),
	prop("Glória", 3, 200, false, 16, 80, 220, 600, 1000),
	other("Banho no Igarapé", KindPot),
	prop("Planalto", 4, 220, false, 18, 90, 250, 700, 1050),
	card("Notícia do Porto", DeckPorto),
	prop("Alvorada", 4, 220, false, 18, 90, 250, 700, 1050),
	prop("Dom Pedro", 4, 240, false, 20, 100, 300, 750, 1100),
	boat("Catraia", true),
	prop("Parque 10", 5, 260, false, 22, 110, 330, 800, 1150),
	prop("Aleixo", 5, 260, false, 22, 110, 330, 800, 1150),
	institute("Instituto Eldourado"),
	prop("Vieiralves", 5, 280, false, 24, 120, 360, 850, 1200),
	other("Pegou o ônibus errado", KindGoJail),
	prop("Chapada", 6, 300, false, 26, 130, 390, 900, 1275),
	prop("Nossa Sra. das Graças", 6, 300, false, 26, 130, 390, 900, 1275),
	card("Conversa de Feira", DeckFeira),
	prop("Tarumã", 6, 320, true, 28, 150, 450, 1000, 1400),
	boat("Aeroporto", false),
	card("Edital de P&D", DeckEdital),
	prop("Ponta Negra", 7, 350, true, 35, 175, 500, 1100, 1500),
	other("Zona Franca", KindFree),
	prop("Adrianópolis", 7, 400, false, 50, 200, 600, 1400, 2000),
}

const (
	SpaceStart = 0
	SpaceJail  = 10
	SpacePot   = 20
	SpaceGo    = 30
)

// BoatRent is a transport's rent by how many transports the owner has.
var BoatRent = []int{0, 25 * K, 50 * K, 100 * K, 200 * K}

// Money.
const (
	StartCash   = 1500 * K
	LateBonus   = 50 * K // in a match of ShortRounds: more start money per place in the round's order
	PassStart   = 200 * K
	PassStartUp = 300 * K // for whoever is in the bottom half of the ranking
	JailFine    = 50 * K
	TaxPercent  = 10
	ZFIncentive = 100 * K // Zona Franca pays this to someone with no complete group yet
	EditalBonus = 50 * K  // Lei de Informática: per institute owned, whenever an Edital is drawn
	// IPCA de Manaus: every InflationEvery rounds, from round 1+InflationEvery on,
	// rents, the cards' money and the Lei de Informática go up InflationStep percent over
	// what they already were. Prices, constructions, the pass-start money and the bail
	// stay, so rents weigh more and more as the players get richer.
	InflationEvery = 4
	InflationStep  = 25
)

// Card is one card of a deck. Keep cards go to your hand and are played when you choose.
type Card struct {
	ID    string `json:"id"`
	Deck  string `json:"deck"`
	Title string `json:"title"`
	Text  string `json:"text"`
	Keep  bool   `json:"keep,omitempty"`
}

var Cards = []Card{
	{"atraso", DeckPorto, "A balsa atrasou", "Volte 3 casas.", false},
	{"carona", DeckPorto, "Carona de lancha", "Avance até o Encontro das Águas e receba o dinheiro da volta.", false},
	{"onibus", DeckPorto, "Pegou o ônibus errado", "Vá direto para a Djalma Batista, sem passar pelo Encontro das Águas.", false},
	{"parintins", DeckPorto, "Festival de Parintins", "Passagem e abadá: pague R$ 100 mil para o Fundo do Igarapé.", false},
	{"show", DeckPorto, "Show na Ponta Negra", "Avance até a Ponta Negra. Se passar pelo Encontro das Águas, receba o dinheiro da volta.", false},
	{"aeroporto", DeckPorto, "Voo marcado", "Avance até o Aeroporto. Se passar pelo Encontro das Águas, receba o dinheiro da volta.", false},
	{"chuva", DeckPorto, "Chuva das três da tarde", "O rio vira agora: se estava na cheia, entra na vazante, e vice-versa.", false},
	{"reforma", DeckPorto, "Reforma da rua", "Pague R$ 30 mil por nível de construção em todos os seus bairros (um prédio são 4 níveis).", false},
	{"catraia", DeckPorto, "Catraia expressa", "Guarde. No começo da sua vez, em vez de jogar os dados, vá até o próximo transporte.", true},
	{"embargo", DeckPorto, "Embargo da prefeitura", "Guarde. Na sua vez, escolha um grupo de bairros de outro jogador: ninguém paga aluguel nele até a sua próxima vez.", true},
	{"cupuacu", DeckFeira, "Cupuaçu do quintal", "Vendeu tudo na feira: receba R$ 100 mil.", false},
	{"tambaqui", DeckFeira, "Tambaqui na promoção", "Economizou no almoço de domingo: receba R$ 50 mil.", false},
	{"aniversario", DeckFeira, "Seu aniversário", "Cada jogador te dá R$ 20 mil.", false},
	{"luz", DeckFeira, "Conta de luz", "O ar-condicionado não perdoa: pague R$ 80 mil para o Fundo do Igarapé.", false},
	{"rifa", DeckFeira, "Rifa do bairro", "Ganhou a rifa: receba R$ 150 mil.", false},
	{"mutirao", DeckFeira, "Mutirão", "Cada jogador dá R$ 20 mil para quem tem menos dinheiro na mão (pode ser você).", false},
	{"acai", DeckFeira, "Açaí derramado", "Pague R$ 30 mil para o Fundo do Igarapé.", false},
	{"devolucao", DeckFeira, "Restituição do imposto", "Receba R$ 60 mil.", false},
	{"vaquinha", DeckFeira, "Vaquinha", "Cada jogador te dá R$ 10 mil.", false},
	{"habeas", DeckFeira, "Habeas corpus", "Guarde. Use para sair da Djalma Batista sem pagar.", true},
	{"projeto", DeckEdital, "Projeto aprovado", "Receba R$ 150 mil.", false},
	{"bolsa", DeckEdital, "Bolsa de pesquisa", "Receba R$ 100 mil.", false},
	{"hackathon", DeckEdital, "Hackathon", "Receba R$ 200 mil se você está na metade de baixo do ranking; senão, R$ 50 mil.", false},
	{"startup", DeckEdital, "A startup quebrou", "Pague R$ 100 mil para o Fundo do Igarapé.", false},
	{"patente", DeckEdital, "Patente licenciada", "Cada jogador te paga R$ 20 mil.", false},
	{"visita", DeckEdital, "Visita técnica", "Avance até o próximo instituto. Se tiver dono, pague R$ 10 mil por ponto dos dados que você jogou.", false},
	{"auditoria", DeckEdital, "Auditoria", "Pague R$ 50 mil por grupo completo de bairros que você tem.", false},
	{"contrato", DeckEdital, "Contrato com a indústria", "Receba R$ 75 mil.", false},
	{"incubadora", DeckEdital, "Incubadora", "Receba R$ 150 mil se você ainda não tem nenhum grupo completo; senão, R$ 25 mil.", false},
	{"promo", DeckEdital, "Promoção da Zona Franca", "Guarde. Na sua vez, use para construir pela metade do preço até o fim da vez.", true},
}

// cardByID finds a card.
func cardByID(id string) (Card, bool) {
	for _, c := range Cards {
		if c.ID == id {
			return c, true
		}
	}
	return Card{}, false
}

// Characters people pick at the start (drawn on the web side).
var Characters = []string{"boto", "sauim", "tucano", "onca", "peixeboi", "boi", "arara", "jacare", "preguica", "pirarucu", "ariranha", "curupira"}
