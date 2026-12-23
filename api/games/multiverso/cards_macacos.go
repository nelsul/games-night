package multiverso

import "slices"

// Macacos Cyberpunk (Sindicato Neon). 16 cards: eight creatures, a server, the supreme
// trunfo and eight actions and reactions. This collection plays by control and sabotage:
// it hacks the dice of the opponent, copies the best creatures on the table, steals cards
// from a hand and brings down any trunfo.

func addMacacos() {
	add(&CardDef{ID: "sagui", Name: "Sagui Hacker de Fliperama", Collection: "macacos", Kind: KindCreature, Cost: 1, Atk: 1, Hp: 2,
		Flavor: "Zerou o fliperama com uma mão. Com a outra, zerou a conta do dono.",
		Text:   "Ao entrar, invade o baralho: compra 1 carta.",
		OnPlay: func(g *game, p int, c *Creature) { g.draw(p, 1) }})

	add(&CardDef{ID: "mico_leao", Name: "Mico-Leão Cibernético", Collection: "macacos", Kind: KindCreature, Cost: 1, Atk: 2, Hp: 1, Keywords: []string{KwDraw},
		Flavor: "A juba é de fibra ótica. O mau humor, de fábrica.",
		Text:   "Sorteio: role 1D6 ao entrar. Se tirar 4 ou mais, você ganha 1 jogada extra neste turno.",
		OnPlay: func(g *game, p int, c *Creature) {
			if g.roll(p) >= 4 {
				g.s.Players[p].Plays++
				g.log("text", p, 0, g.name(p)+" ganhou uma jogada extra"+g.because()+".")
			}
		}})

	add(&CardDef{ID: "gorila", Name: "Gorila Guarda-Costas de Titânio", Collection: "macacos", Kind: KindCreature, Cost: 2, Atk: 1, Hp: 4, Keywords: []string{KwProtector}, Thorns: 1,
		Flavor: "Não está na lista, não entra. Estar na lista também não ajuda.",
		Text:   "Escudo: os inimigos precisam atacá-lo primeiro. Toda vez que sobrevive a um ataque, dá um choque de 1 de dano em quem atacou."})

	add(&CardDef{ID: "babuino", Name: "Babuíno Motoboy Neon", Collection: "macacos", Kind: KindCreature, Cost: 2, Atk: 3, Hp: 1, DrawsOnFace: true,
		Flavor: "Entrega em dez minutos ou a moto empina de graça.",
		Text:   "Quando machuca um jogador diretamente, compra 1 carta (a entrega saiu!)."})

	add(&CardDef{ID: "orangotango", Name: "Orangotango Mecânico de Sucata", Collection: "macacos", Kind: KindCreature, Cost: 3, Atk: 2, Hp: 3,
		Flavor: "Quatro braços extras e nenhum deles sabe ficar parado.",
		Text:   "No fim do seu turno, conserta a sua criatura com menos vida: ela ganha +2 de vida.",
		OnEnd: func(g *game, p int, c *Creature) {
			var low *Creature
			for _, t := range g.s.Players[p].Field {
				if low == nil || t.Hp < low.Hp {
					low = t
				}
			}
			if low != nil {
				low.Hp += 2
				g.log("text", p, 0, Cards[low.Card].Name+" foi consertado: +2 de vida"+g.because()+".")
			}
		}})

	add(&CardDef{ID: "chimpanze", Name: "Chimpanzé Atirador de Elite", Collection: "macacos", Kind: KindCreature, Cost: 3, Atk: 3, Hp: 2, Keywords: []string{KwDraw}, IgnoresShield: true, AttackRoll: true,
		Flavor: "Mira pelo visor. Erra só de propósito.",
		Text:   "Atira por cima de qualquer Escudo: pode atacar qualquer criatura ou jogador. Sorteio: ao atacar, role 1D6. Se tirar 6, causa o dobro de dano."})

	add(&CardDef{ID: "mandril", Name: "Mandril DJ das Ruas", Collection: "macacos", Kind: KindCreature, Cost: 4, Atk: 2, Hp: 4,
		Flavor: "O grave faz o chão tremer. O dado também.",
		Text:   "Sempre que você rolar um número par (2, 4 ou 6) no dado, suas outras criaturas ganham +1 ATQ neste turno.",
		OnAnyRoll: func(g *game, owner int, c *Creature, roller, v int) {
			if roller != owner || v%2 != 0 {
				return
			}
			for _, t := range g.s.Players[owner].Field {
				if t != c {
					t.Bonus++
				}
			}
			g.log("text", owner, 0, "As outras criaturas de "+g.name(owner)+" dançaram: +1 ATQ"+g.because()+".")
		}})

	add(&CardDef{ID: "lemure", Name: "Lêmure Contrabandista de Chips", Collection: "macacos", Kind: KindCreature, Cost: 4, Atk: 3, Hp: 3, AimPlayer: true,
		Flavor: "Tudo que cabe no sobretudo é dele. Tudo que não cabe, também.",
		Text:   "Ao entrar, rouba 1 carta aleatória da mão de um oponente à sua escolha. Ele compra 1 carta extra no próximo turno.",
		OnPlay: func(g *game, p int, c *Creature) {
			e, ok := g.pickEnemy(p)
			if !ok {
				return
			}
			foe := &g.s.Players[e]
			if len(foe.Hand) == 0 {
				g.log("text", p, 0, "A mão de "+g.name(e)+" estava vazia.")
				return
			}
			i := g.env.Rng.IntN(len(foe.Hand))
			card := foe.Hand[i]
			foe.Hand = slices.Delete(foe.Hand, i, i+1)
			foe.Owed++
			me := &g.s.Players[p]
			if len(me.Hand) < HandMax {
				me.Hand = append(me.Hand, card)
			} else {
				me.Discard = append(me.Discard, card)
			}
			g.log("text", p, 0, g.name(p)+" roubou uma carta da mão de "+g.name(e)+g.because()+".")
		}})

	add(&CardDef{ID: "servidor", Name: "Servidor Clandestino de Bananas", Collection: "macacos", Kind: KindCreature, Cost: 3, Atk: 0, Hp: 4, CantAttack: true, Rerolls: true,
		Flavor: "Hospeda mil sites. Nenhum deles é legal. Todos têm banana.",
		Text:   "Não ataca. Uma vez por turno, se um dado seu sair 1, 2 ou 3, ele rola de novo e vale o novo resultado. Dá para desligar."})

	add(&CardDef{ID: "kong", Name: "Kong.EXE, o Vírus Supremo", Collection: "macacos", Kind: KindCreature, Cost: 7, Atk: 6, Hp: 6, Keywords: []string{KwProtector, KwDraw}, Legendary: true,
		Flavor:      "Ninguém sabe quem o instalou. Ninguém consegue desinstalar.",
		Text:        "Escudo. Sorteio: ao entrar e no começo de cada turno seu, hackeia a mesa: role 1D6 e cause metade do valor (arredondado para cima) de dano a todos os oponentes e às criaturas inimigas.",
		OnPlay:      func(g *game, p int, c *Creature) { g.hackTable(p, c) },
		OnTurnStart: func(g *game, p int, c *Creature) { g.hackTable(p, nil) }})

	add(&CardDef{ID: "banana", Name: "Banana Empanada em Curto-Circuito", Collection: "macacos", Kind: KindAction, Cost: 1,
		Flavor: "O robô gigante só queria um lanche. A casca tinha outros planos.",
		Text:   "Anti-trunfo. Escolha uma criatura inimiga: ela sofre 2 de dano e fica atordoada (não ataca no próximo turno dela). Se for o Kong.EXE (ou qualquer criatura de custo 6 ou mais), causa um bug fatal e a destrói na hora!",
		Aim:    anyCreature,
		OnPlay: func(g *game, p int, c *Creature) {
			f, ok := g.target(p, anyCreature)
			if !ok {
				g.log("text", p, 0, "Não havia criatura inimiga para escorregar.")
				return
			}
			if Cards[f.c.Card].Cost >= 6 {
				g.destroy(f.player, f.c)
				return
			}
			f.c.Lassoed = true
			g.hit(f.player, f.c, 2)
		}})

	add(&CardDef{ID: "sobrecarga", Name: "Sobrecarga de Neon", Collection: "macacos", Kind: KindAction, Cost: 2,
		Flavor:  "Vai até o limite. Passa um pouco. Ele nunca soube onde era o limite.",
		Text:    "Dê +3 ATQ a uma criatura sua neste turno. No fim do turno, ela sofre 2 de dano de superaquecimento.",
		AimMine: anyCreature,
		OnPlay: func(g *game, p int, c *Creature) {
			if t := g.ownTarget(p, anyCreature); t != nil {
				t.Bonus += 3
				t.Burn += 2
			}
		}})

	add(&CardDef{ID: "hackear", Name: "Hackear o Dado", Collection: "macacos", Kind: KindReaction, Cost: 1, Trigger: "roll",
		Flavor: "Seis? Que azar. Foi um 1 o tempo todo.",
		Text:   "Ativa no próximo dado que um oponente rolar, seja qual for: o resultado vira 1!"})

	add(&CardDef{ID: "chuva_chips", Name: "Chuva de Chips Piratas", Collection: "macacos", Kind: KindAction, Cost: 3,
		Flavor: "Caiu do céu. Caiu da carga. Ninguém perguntou de qual caminhão.",
		Text:   "Todos os jogadores compram 2 cartas. Você ganha 1 jogada extra neste turno para cada oponente na mesa.",
		OnPlay: func(g *game, p int, c *Creature) {
			for i, pl := range g.s.Players {
				if pl.Alive {
					g.draw(i, 2)
				}
			}
			n := len(g.enemies(p))
			g.s.Players[p].Plays += n
			g.log("text", p, 0, g.name(p)+" ganhou "+itoa(n)+" jogada(s) extra(s)"+g.because()+".")
		}})

	add(&CardDef{ID: "clonagem", Name: "Clonagem Holográfica", Collection: "macacos", Kind: KindAction, Cost: 3,
		Flavor: "O original reclama. A cópia só sorri, igualzinha.",
		Text:   "Escolha uma criatura inimiga: você cria uma cópia dela, com 1 de vida, do seu lado da mesa. Não funciona em lendárias nem em criaturas de custo 6 ou mais.",
		Aim:    cloneable,
		OnPlay: func(g *game, p int, c *Creature) {
			f, ok := g.target(p, cloneable)
			if !ok {
				g.log("text", p, 0, "Não havia nada para clonar.")
				return
			}
			cl := g.summon(p, f.c.Card, true)
			if cl == nil {
				g.log("text", p, 0, "Não há espaço no campo para o clone.")
				return
			}
			cl.Hp = 1
			g.logc("play", p, 0, "Um clone de "+Cards[f.c.Card].Name+" apareceu para "+g.name(p)+".", cl.UID, 0, f.c.Card)
		}})

	add(&CardDef{ID: "apagao", Name: "Apagão na Cidade", Collection: "macacos", Kind: KindAction, Cost: 5,
		Flavor: "Só dá para ver os olhos. Todos estão olhando para você.",
		Text:   "Silencia todas as criaturas inimigas (perdem o Escudo e todos os efeitos para sempre) e causa 1 de dano a todas elas.",
		OnPlay: func(g *game, p int, c *Creature) {
			for _, e := range g.enemies(p) {
				for _, t := range slices.Clone(g.s.Players[e].Field) {
					t.Silenced = true
					g.hit(e, t, 1)
				}
			}
			g.refreshAuras()
		}})
}

// cloneable are the creatures the hologram can copy.
func cloneable(c *Creature) bool {
	d := Cards[c.Card]
	return d != nil && !d.Legendary && d.Cost < 6
}

// hackTable is the virus: a die, and half of it (rounded up) in damage to every opponent
// and every creature of theirs. entering is the virus itself when it is coming in: a 6 then
// is a legendary six, like the ones of Billy and Meowpatine.
func (g *game) hackTable(p int, entering *Creature) {
	v := g.roll(p)
	if v == 6 && entering != nil {
		g.special(p, entering, entering.Card)
	}
	n := (v + 1) / 2
	for _, e := range g.enemies(p) {
		g.hurt(e, n, p)
		for _, t := range slices.Clone(g.s.Players[e].Field) {
			g.hit(e, t, n)
		}
	}
}
