package multiverso

import (
	"slices"
	"sync"
)

// CardDef is a card as it is written: its numbers, its text, and what it does. The effects
// are code, so the state only needs to remember which card is where.
type CardDef struct {
	ID         string
	Name       string
	Collection string
	Kind       string
	Cost       int
	Atk        int
	Hp         int
	Keywords   []string
	Text       string
	Flavor     string
	Legendary  bool
	CantAttack bool
	// Trigger is when a reaction goes off: "attack" (a creature attacks its owner or one
	// of their creatures), "destroyed" (one of its owner's creatures is destroyed) or
	// "damage" (its owner or one of their creatures is about to take damage).
	Trigger string
	// OnPlay runs when a creature comes in or an action is used (c is nil for an action).
	OnPlay func(g *game, p int, c *Creature)
	// OnEnd runs at the end of its owner's turn, for a creature on the table.
	OnEnd func(g *game, p int, c *Creature)
	// OnAnyRoll runs whenever anybody rolls a die.
	OnAnyRoll func(g *game, owner int, c *Creature, roller, v int)
	// OnAttacked is a reaction to an attack; it returns true when it stops the attack.
	OnAttacked func(g *game, owner int, attacker *Creature, attackerOwner int) bool
	// OnAttack runs when this creature attacks; it returns true when the creature takes no
	// damage back from this fight.
	OnAttack func(g *game, owner int, c *Creature) bool
	// BoostsRolls marks a creature that can pay 1 energy, once a turn, to add 1 to its
	// owner's die.
	BoostsRolls bool
	// Aim says which creatures of an opponent the action can be aimed at; nil when it has
	// no target. When nobody picks one, a fitting creature is chosen at random.
	Aim func(c *Creature) bool
	// AimMine is the same for one of the player's own creatures.
	AimMine func(c *Creature) bool
	// OnDeath runs when this creature is destroyed.
	OnDeath func(g *game, owner int, c *Creature)
	// Wary makes whoever attacks this creature hit 1 weaker.
	Wary bool
	// PlusOne adds 1 to every die its owner rolls.
	PlusOne bool
	// AuraAtk is the ATQ this creature gives, while on the table, to the other creatures of
	// AuraColl on the same side.
	AuraAtk  int
	AuraColl string
	// CreatureOnly makes a "damage" reaction work only for creatures, not for the player.
	CreatureOnly bool
	// GrowsOnSurvive gives the creature +1 ATQ every time it survives an attack.
	GrowsOnSurvive bool
	// OnTurnStart runs at the start of the turn of its owner, for a creature on the table.
	OnTurnStart func(g *game, p int, c *Creature)
	// AimPlayer marks an action aimed at an opponent (the player, not one of their creatures).
	AimPlayer bool
	// QuickText replaces Text in the quick game, for cards that mention rules it does not have.
	QuickText string
	// Prevent is how much damage a "damage" reaction turns away, without a die.
	Prevent int
	// NoCounter makes the creature take no damage back from a creature it attacks.
	NoCounter bool
	// SwapsRolls marks a creature that can turn a die into a 1 or a 6, once a turn.
	SwapsRolls bool
	// Bounty marks a creature that hunts the player with the crown.
	Bounty bool
	// Thorns is the damage the creature gives back to whoever attacks it and does not
	// destroy it, on top of the usual counterattack.
	Thorns int
	// IgnoresShield lets the creature attack anything, whatever shields stand in the way.
	IgnoresShield bool
	// AttackRoll makes the creature roll a die when it attacks: a 6 doubles its damage.
	AttackRoll bool
	// DrawsOnFace makes its owner draw a card when it hits a player.
	DrawsOnFace bool
	// Rerolls lets its owner, once a turn, roll again a low die (1 to 3) and keep the new one.
	Rerolls bool
}

// silent is what a silenced creature has left: its name, its numbers and nothing else.
var silent sync.Map

// eff is the card of a creature as it works right now: a silenced creature has lost its
// shield and every special effect.
func eff(c *Creature) *CardDef {
	d := Cards[c.Card]
	if !c.Silenced {
		return d
	}
	if q, ok := silent.Load(c.Card); ok {
		return q.(*CardDef)
	}
	q := &CardDef{ID: d.ID, Name: d.Name, Collection: d.Collection, Kind: d.Kind, Cost: d.Cost, Atk: d.Atk, Hp: d.Hp, Text: d.Text, Flavor: d.Flavor, CantAttack: d.CantAttack}
	silent.Store(c.Card, q)
	return q
}

// Mat is a playmat people can choose for their side of the table.
type Mat struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Mats are the playmats; the first is the one everybody starts with.
var Mats = []Mat{
	{ID: "nebulosa", Name: "Nebulosa"},
	{ID: "estacao", Name: "Estação orbital"},
	{ID: "asteroides", Name: "Campo de asteroides"},
	{ID: "retro", Name: "Grade retrô"},
	{ID: "deserto", Name: "Deserto ao pôr do sol"},
	{ID: "saloon", Name: "Chão do saloon"},
	{ID: "neon", Name: "Rua neon sob chuva"},
}

// target is the creature an action goes for: the one that was picked, or else a random
// fitting enemy creature.
func (g *game) target(p int, fits func(*Creature) bool) (foe, bool) {
	if g.aim != nil {
		return *g.aim, true
	}
	var all []foe
	for _, e := range g.enemies(p) {
		for _, t := range g.s.Players[e].Field {
			if fits(t) {
				all = append(all, foe{e, t})
			}
		}
	}
	if len(all) == 0 {
		return foe{}, false
	}
	return all[g.env.Rng.IntN(len(all))], true
}

// ownTarget is the own creature an action goes for: the one that was picked, or else a
// random fitting one.
func (g *game) ownTarget(p int, fits func(*Creature) bool) *Creature {
	if g.own != nil {
		return g.own
	}
	var all []*Creature
	for _, c := range g.s.Players[p].Field {
		if fits(c) {
			all = append(all, c)
		}
	}
	if len(all) == 0 {
		return nil
	}
	return all[g.env.Rng.IntN(len(all))]
}

// randomEnemy picks an opponent still in the match.
func (g *game) randomEnemy(p int) (int, bool) {
	e := g.enemies(p)
	if len(e) == 0 {
		return 0, false
	}
	return e[g.env.Rng.IntN(len(e))], true
}

// validDeck checks a deck somebody built: 30 cards of the collection, at most two copies
// of each and one of a legendary.
func validDeck(collection string, cards []string) error {
	if len(cards) != DeckSize {
		return ruleErr("O deck precisa ter exatamente " + itoa(DeckSize) + " cartas.")
	}
	count := map[string]int{}
	for _, id := range cards {
		d := Cards[id]
		if d == nil || d.Collection != collection {
			return ruleErr("Tem carta que não é dessa coleção.")
		}
		count[id]++
		if count[id] > copiesOf(d) {
			return ruleErr("Muitas cópias de " + d.Name + ".")
		}
	}
	return nil
}

// copiesOf is how many copies of a card a deck may have.
func copiesOf(d *CardDef) int {
	if d.Legendary {
		return 1
	}
	return MaxCopies
}

// presetDeck is the ready-made deck of a collection: two copies of every card (one of a
// legendary), without the copies named in drop, to make thirty.
func presetDeck(collection string, drop ...string) []string {
	var out []string
	for _, id := range order {
		if d := Cards[id]; d.Collection == collection {
			for i := 0; i < copiesOf(d); i++ {
				out = append(out, id)
			}
		}
	}
	for _, id := range drop {
		if i := slices.Index(out, id); i >= 0 {
			out = slices.Delete(out, i, i+1)
		}
	}
	return out
}

// takeControl moves an enemy creature to the table of p, ready to attack, until the end of
// p's turn. It says no when p has no room.
func (g *game) takeControl(p int, f foe) bool {
	pl := &g.s.Players[p]
	if len(pl.Field) >= g.s.Slots {
		return false
	}
	owner := &g.s.Players[f.player]
	i := slices.Index(owner.Field, f.c)
	if i < 0 {
		return false
	}
	owner.Field = slices.Delete(owner.Field, i, i+1)
	f.c.Loan = f.player + 1
	f.c.Sick, f.c.Attacked, f.c.Hidden = false, false, false
	pl.Field = append(pl.Field, f.c)
	g.log("text", p, 0, g.name(p)+" assumiu o controle de "+Cards[f.c.Card].Name+g.because()+".")
	return true
}

// giveBack returns a creature taken from somebody to its owner, or sends it to the
// graveyard when the owner has no room.
func (g *game) giveBack(from int, c *Creature) {
	pl := &g.s.Players[from]
	i := slices.Index(pl.Field, c)
	if i < 0 {
		return
	}
	pl.Field = slices.Delete(pl.Field, i, i+1)
	owner := c.Loan - 1
	c.Loan = 0
	op := &g.s.Players[owner]
	if op.Alive && len(op.Field) < g.s.Slots {
		c.Attacked = true
		op.Field = append(op.Field, c)
		g.log("text", owner, 0, Cards[c.Card].Name+" voltou para "+g.name(owner)+".")
		return
	}
	op.Discard = append(op.Discard, c.Card)
}

// reviveToHand brings the last creature in the graveyard of p back to their hand.
func (g *game) reviveToHand(p int) bool {
	pl := &g.s.Players[p]
	for i := len(pl.Discard) - 1; i >= 0; i-- {
		id := pl.Discard[i]
		if Cards[id].Kind != KindCreature {
			continue
		}
		pl.Discard = slices.Delete(pl.Discard, i, i+1)
		if len(pl.Hand) < HandMax {
			pl.Hand = append(pl.Hand, id)
		} else {
			pl.Discard = append(pl.Discard, id)
		}
		g.log("text", p, 0, Cards[id].Name+" voltou do cemitério para a mão"+g.because()+".")
		return true
	}
	g.log("text", p, 0, "O cemitério não tem nenhuma criatura.")
	return false
}

// reviveToField brings the last creature of a collection in the graveyard of p back to the
// table with hp life.
func (g *game) reviveToField(p int, collection string, hp int) bool {
	pl := &g.s.Players[p]
	for i := len(pl.Discard) - 1; i >= 0; i-- {
		id := pl.Discard[i]
		if Cards[id].Kind != KindCreature || (collection != "" && Cards[id].Collection != collection) {
			continue
		}
		if len(pl.Field) >= g.s.Slots {
			g.log("text", p, 0, "Não há espaço no campo para a criatura voltar.")
			return false
		}
		pl.Discard = slices.Delete(pl.Discard, i, i+1)
		c := g.summon(p, id, true)
		if hp > 0 {
			c.Hp = hp
		}
		g.logc("play", p, 0, Cards[id].Name+" voltou do cemitério"+g.because()+".", c.UID, 0, id)
		return true
	}
	g.log("text", p, 0, "O cemitério não tem uma criatura para voltar.")
	return false
}

// swapCreatures trades one creature of p for one of an opponent: each goes to the other table.
func (g *game) swapCreatures(p int, mine *Creature, f foe) {
	me, other := &g.s.Players[p], &g.s.Players[f.player]
	i, j := slices.Index(me.Field, mine), slices.Index(other.Field, f.c)
	if i < 0 || j < 0 {
		return
	}
	me.Field[i], other.Field[j] = f.c, mine
	f.c.Sick, mine.Sick = true, true
	g.refreshAuras()
	g.log("text", p, 0, Cards[mine.Card].Name+" e "+Cards[f.c.Card].Name+" trocaram de lugar"+g.because()+".")
}

// pickEnemy is the opponent an action goes for: the one that was picked, or else the one with
// the strongest creatures.
func (g *game) pickEnemy(p int) (int, bool) {
	if g.aimPlayer > 0 {
		return g.aimPlayer - 1, true
	}
	best, bestV := -1, -1.0
	for _, e := range g.enemies(p) {
		if v := boardValue(g.s.Players[e]); v > bestV {
			best, bestV = e, v
		}
	}
	return best, best >= 0
}

// refreshAuras recomputes the ATQ that creatures get from others on their side (the commander).
func (g *game) refreshAuras() {
	for pi := range g.s.Players {
		field := g.s.Players[pi].Field
		for _, c := range field {
			a := 0
			for _, o := range field {
				if d := eff(o); o != c && d.AuraAtk > 0 && Cards[c.Card].Collection == d.AuraColl {
					a += d.AuraAtk
				}
			}
			if c.Silenced {
				a = 0
			}
			c.Aura = a
		}
	}
}

// destroyAll destroys every creature of the given players.
func (g *game) destroyAll(players []int) {
	for _, pi := range players {
		for _, c := range slices.Clone(g.s.Players[pi].Field) {
			g.destroy(pi, c)
		}
	}
}

func anyCreature(*Creature) bool     { return true }
func smallCreature(c *Creature) bool { return c.Hp <= 3 }

// Collection is a universe: a set of cards that are played together.
type Collection struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	About string `json:"about"`
	// Preset is the ready-made deck, filled in when the collections are sent to phones.
	Preset []string `json:"preset,omitempty"`
}

// Collections are the universes people can pick a deck from.
var Collections = []Collection{
	{ID: "caes", Name: "Cães do Velho Oeste", About: "Pistoleiros de coleira: cães de chapéu torto, lenço no pescoço e revólver que dispara osso. Duelos diretos, trapaças com o dado e recompensa por quem cair primeiro."},
	{ID: "macacos", Name: "Macacos Cyberpunk", About: "Sindicato Neon: macacos de jaqueta holográfica, visor de realidade virtual e braço robótico. Controle e sabotagem: hackeiam o dado do adversário, copiam as melhores criaturas da mesa e derrubam qualquer trunfo."},
	{ID: "gatos", Name: "Gatos Espaciais", About: "Invasores da Galáxia: gatos de capacete de vidro, macacão justo e naves em forma de caixa de areia ou lata de sardinha. Controlam território, manipulam dados em gravidade zero e acertam vários oponentes de uma vez."},
}

// Cards is every card, by id.
var Cards = map[string]*CardDef{}

// Decks is the ready-made deck of each collection.
var Decks = map[string][]string{}

// QuickDecks are the 15-card decks of the quick game.
var QuickDecks = map[string][]string{}

// QuickBase is what every drafted deck starts with, and QuickPool what is drafted from.
var (
	QuickBase = map[string][]string{}
	QuickPool = map[string][]string{}
)

// order keeps the cards in the order they are written, to number them inside a collection.
var order []string

func add(c *CardDef) {
	Cards[c.ID] = c
	order = append(order, c.ID)
}

// returnToHand takes a creature off the table without destroying it.
func (g *game) returnToHand(owner int, c *Creature) {
	pl := &g.s.Players[owner]
	i := slices.Index(pl.Field, c)
	if i < 0 {
		return
	}
	pl.Field = slices.Delete(pl.Field, i, i+1)
	if len(pl.Hand) < HandMax {
		pl.Hand = append(pl.Hand, c.Card)
	} else {
		pl.Discard = append(pl.Discard, c.Card)
	}
	g.refreshAuras()
	g.log("text", owner, 0, Cards[c.Card].Name+" voltou para a mão.")
}

func init() {
	addGatos()
	addCaes()
	addMacacos()
	Decks["gatos"] = presetDeck("gatos", "buraco_negro", "troca_coleira", "reativar")
	Decks["caes"] = presetDeck("caes", "boiada")
	Decks["macacos"] = presetDeck("macacos", "sobrecarga")
	QuickDecks["gatos"] = []string{"miauldrin", "patrulheiro", "gatastronauta", "comandante", "meowpatine", "raio_laser", "abducao", "campo_forca", "recruta_novelo", "piloto_sardinha", "torre", "biscoita", "buraco_negro", "troca_coleira", "engenheiro"}
	QuickBase["gatos"] = []string{"miauldrin", "patrulheiro", "recruta_novelo", "biscoita", "gatastronauta", "raio_laser", "abducao"}
	QuickPool["gatos"] = []string{"comandante", "meowpatine", "campo_forca", "piloto_sardinha", "torre", "buraco_negro", "troca_coleira", "reativar", "engenheiro", "meteoros"}
	QuickBase["caes"] = []string{"basse", "salsicha", "galgo", "pitbull", "rottweiler", "sopa", "laco"}
	QuickPool["caes"] = []string{"chihuahua", "billy", "duelo", "procurado", "fingir", "tocaia", "do_fundo", "boiada", "poodle"}
	QuickDecks["macacos"] = []string{"sagui", "mico_leao", "gorila", "babuino", "orangotango", "chimpanze", "mandril", "lemure", "servidor", "kong", "banana", "hackear", "chuva_chips", "clonagem", "apagao"}
	QuickDecks["caes"] = []string{"chihuahua", "basse", "salsicha", "galgo", "billy", "duelo", "sopa", "procurado", "fingir", "pitbull", "rottweiler", "laco", "tocaia", "do_fundo", "boiada"}
}
