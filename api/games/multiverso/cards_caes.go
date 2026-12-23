package multiverso

import "slices"

// Cães do Velho Oeste. 16 cards: eight creatures and eight actions and reactions. Duels,
// a few cheats with the die (the chihuahua, the poodle, Billy and the noon duel), and the
// rest is plain: bounties, lassos, a stampede and a few comebacks from the grave.

func addCaes() {
	add(&CardDef{ID: "chihuahua", Name: "Chihuahua Gatilho Rápido", Collection: "caes", Kind: KindCreature, Cost: 1, Atk: 2, Hp: 1, Keywords: []string{KwAgile, KwDraw},
		Flavor:    "Dois revólveres, zero paciência e um tremor que ninguém sabe se é raiva ou frio.",
		QuickText: "Sorteio: role 1D6 ao entrar. Se tirar 1, ele treme de raiva e sofre 1 de dano. Se tirar 6, ganha +2 ATQ neste turno.",
		Text:      "Rápido. Sorteio: role 1D6 ao entrar. Se tirar 1, ele treme de raiva e sofre 1 de dano. Se tirar 6, ganha +2 ATQ neste turno.",
		OnPlay: func(g *game, p int, c *Creature) {
			switch g.roll(p) {
			case 1:
				g.hit(p, c, 1)
			case 6:
				c.Bonus += 2
			}
		}})

	add(&CardDef{ID: "basse", Name: "Bassê Xerife Rabugento", Collection: "caes", Kind: KindCreature, Cost: 2, Atk: 2, Hp: 4, Keywords: []string{KwProtector}, Wary: true,
		Flavor: "A estrela é torta, a lei também. Mas ninguém tem coragem de reclamar.",
		Text:   "Escudo: os inimigos precisam atacá-lo primeiro, e quem atacar o Xerife causa 1 de dano a menos."})

	add(&CardDef{ID: "salsicha", Name: "Salsicha Dinamite", Collection: "caes", Kind: KindCreature, Cost: 2, Atk: 2, Hp: 2,
		Flavor: "Chegou correndo, saiu voando. Em pedaços, mas feliz.",
		Text:   "Suspiro Final: quando for destruído, causa 2 de dano a todas as criaturas em campo, inclusive as suas.",
		OnDeath: func(g *game, owner int, c *Creature) {
			for pi := range g.s.Players {
				for _, t := range slices.Clone(g.s.Players[pi].Field) {
					g.hit(pi, t, 2)
				}
			}
		}})

	add(&CardDef{ID: "poodle", Name: "Poodle Trapaceiro do Saloon", Collection: "caes", Kind: KindCreature, Cost: 3, Atk: 2, Hp: 3, SwapsRolls: true,
		Flavor: "Quatro ases no topete e nenhuma culpa.",
		Text:   "Uma vez por turno, transforma o resultado de um dado em 1 ou 6: seus dados baixos viram 6 e os dados altos dos outros viram 1. Dá para desligar."})

	add(&CardDef{ID: "pitbull", Name: "Pitbull Capanga do Saloon", Collection: "caes", Kind: KindCreature, Cost: 3, Atk: 3, Hp: 3, Keywords: []string{KwProtector}, GrowsOnSurvive: true,
		Flavor: "Cobra as dívidas com o sorriso. O sorriso é o problema.",
		Text:   "Escudo: os inimigos precisam atacá-lo primeiro. Toda vez que sobrevive a um ataque, ganha +1 ATQ para sempre."})

	add(&CardDef{ID: "rottweiler", Name: "Rottweiler Banqueiro", Collection: "caes", Kind: KindCreature, Cost: 4, Atk: 3, Hp: 5, Keywords: []string{KwProtector},
		Flavor:    "Não empresta osso nem pra parente. Cobra juros do latido.",
		QuickText: "Escudo: os inimigos precisam atacá-lo primeiro. No começo do seu turno, você ganha 1 jogada extra.",
		Text:      "Escudo: os inimigos precisam atacá-lo primeiro. No começo do seu turno, você ganha 1 Petisco (energia) extra.",
		OnTurnStart: func(g *game, p int, c *Creature) {
			if g.s.Quick {
				g.s.Players[p].Plays++
			} else {
				g.s.Players[p].Energy++
			}
			g.log("text", p, 0, g.name(p)+" ganhou um petisco extra por causa de Rottweiler Banqueiro.")
		}})

	add(&CardDef{ID: "galgo", Name: "Galgo Caçador de Recompensas", Collection: "caes", Kind: KindCreature, Cost: 4, Atk: 4, Hp: 4, Keywords: []string{KwAgile}, Bounty: true,
		Flavor:    "Rápido no gatilho, ainda mais rápido no cheque.",
		QuickText: "Se atacar uma criatura com 3 ou menos de PV, ganha +2 ATQ nesse combate.",
		Text:      "Rápido. Se atacar uma criatura de quem tem a Tigela Dourada (a coroa), ganha +2 ATQ nesse combate."})

	add(&CardDef{ID: "billy", Name: "Billy the Cão", Collection: "caes", Kind: KindCreature, Cost: 6, Atk: 5, Hp: 4, Keywords: []string{KwDraw}, Legendary: true,
		Flavor: "Procurado em sete cidades. Em todas, por roubar linguiça.",
		Text:   "Sorteio: role 1D6 ao entrar e distribua tiros entre os oponentes, um por ponto do dado, cada um causando 1 de dano direto. Se tirar 6, atira de novo!",
		OnPlay: func(g *game, p int, c *Creature) {
			foes := g.enemies(p)
			if len(foes) == 0 {
				return
			}
			shots := map[int]int{}
			announced := false
			for round := 0; round < 4; round++ {
				v := g.roll(p)
				for i := 0; i < v; i++ {
					shots[foes[g.env.Rng.IntN(len(foes))]]++
				}
				if v != 6 {
					break
				}
				if !announced {
					announced = true
					g.special(p, c, "billy")
				}
			}
			for _, e := range foes {
				if shots[e] > 0 {
					g.hurt(e, shots[e], p)
				}
			}
		}})

	add(&CardDef{ID: "sopa", Name: "Sopa de Feijão Picante", Collection: "caes", Kind: KindAction, Cost: 1, Keywords: []string{KwDraw},
		Flavor:  "Dá coragem. E um pouco de fumaça pelas orelhas.",
		Text:    "Dê +3 ATQ a uma criatura sua neste turno. No fim do turno, role 1D6: se tirar 1, ela passa mal e volta para a sua mão.",
		AimMine: anyCreature,
		OnPlay: func(g *game, p int, c *Creature) {
			if t := g.ownTarget(p, anyCreature); t != nil {
				t.Bonus += 3
				t.Soup = true
			}
		}})

	add(&CardDef{ID: "fingir", Name: "Fingir de Morto", Collection: "caes", Kind: KindReaction, Cost: 1, Trigger: "lethal",
		Flavor: "Tá morto. Não tá olhando. Pode ir embora.",
		Text:   "Ativa quando uma criatura sua for sofrer dano letal: ela sobrevive com 1 PV."})

	add(&CardDef{ID: "laco", Name: "Corda de Laço", Collection: "caes", Kind: KindAction, Cost: 2,
		Flavor: "Laçou a criatura. Laçou o chapéu. Laçou o próprio pé.",
		Text:   "Escolha uma criatura inimiga: ela não pode atacar no próximo turno dela.",
		Aim:    anyCreature,
		OnPlay: func(g *game, p int, c *Creature) {
			if f, ok := g.target(p, anyCreature); ok {
				f.c.Lassoed = true
				g.log("text", p, 0, Cards[f.c.Card].Name+" foi laçado.")
			}
		}})

	add(&CardDef{ID: "duelo", Name: "Duelo ao Meio-Dia", Collection: "caes", Kind: KindAction, Cost: 2, Keywords: []string{KwDraw},
		Flavor: "A bola de feno atravessou a rua primeiro. Ela sabia o que vinha.",
		Text:   "Escolha uma criatura sua e uma inimiga. Os dois jogadores rolam 1D6 e quem tirar mais destrói a criatura do outro. Empate: nada acontece.",
		Aim:    anyCreature, AimMine: anyCreature,
		OnPlay: func(g *game, p int, c *Creature) {
			mine := g.ownTarget(p, anyCreature)
			f, ok := g.target(p, anyCreature)
			if mine == nil || !ok {
				g.log("text", p, 0, "Faltou alguém para o duelo.")
				return
			}
			a := g.roll(p)
			b := g.roll(f.player)
			switch {
			case a > b:
				g.destroy(f.player, f.c)
			case b > a:
				g.by = f.player + 1
				g.destroy(p, mine)
			default:
				g.log("text", p, 0, "Empate no duelo: os dois guardam o revólver.")
			}
		}})

	add(&CardDef{ID: "procurado", Name: "Procurado: Vivo ou Banho", Collection: "caes", Kind: KindAction, Cost: 3,
		Flavor: "Recompensa: um osso. Crime: fugir do banho.",
		Text:   "Anti-trunfo. Escolha uma criatura inimiga: quem destruí-la compra 2 cartas. Se for o Billy the Cão (ou qualquer criatura de custo 6 ou mais), ele foge do banho e é destruído na hora!",
		Aim:    anyCreature,
		OnPlay: func(g *game, p int, c *Creature) {
			f, ok := g.target(p, anyCreature)
			if !ok {
				return
			}
			if Cards[f.c.Card].Cost >= 6 {
				g.destroy(f.player, f.c)
				return
			}
			f.c.Wanted = p + 1
			g.log("text", p, 0, Cards[f.c.Card].Name+" agora está na lista de procurados.")
		}})

	add(&CardDef{ID: "tocaia", Name: "Emboscada no Desfiladeiro", Collection: "caes", Kind: KindAction, Cost: 3, AimPlayer: true,
		Flavor: "Cem cães atrás de uma pedra. A pedra nunca foi tão popular.",
		Text:   "Escolha um oponente: todas as criaturas dele sofrem 2 de dano.",
		OnPlay: func(g *game, p int, c *Creature) {
			e, ok := g.pickEnemy(p)
			if !ok {
				return
			}
			for _, t := range slices.Clone(g.s.Players[e].Field) {
				g.hit(e, t, 2)
			}
		}})

	add(&CardDef{ID: "do_fundo", Name: "Do Fundo da Cova", Collection: "caes", Kind: KindAction, Cost: 3,
		Flavor: "O xerife disse que ele não podia morrer. Ele obedeceu.",
		Text:   "Ressuscite o último cão do seu cemitério direto para a mesa, com 1 de Vida.",
		OnPlay: func(g *game, p int, c *Creature) { g.reviveToField(p, "caes", 1) }})

	add(&CardDef{ID: "boiada", Name: "Estouro da Boiada", Collection: "caes", Kind: KindAction, Cost: 5,
		Flavor: "Ninguém avisou o gado. Nem o gado sabe para onde vai.",
		Text:   "Todos os seus cães em campo ganham +2 ATQ neste turno.",
		OnPlay: func(g *game, p int, c *Creature) {
			for _, t := range g.s.Players[p].Field {
				if Cards[t.Card].Collection == "caes" {
					t.Bonus += 2
				}
			}
		}})
}
