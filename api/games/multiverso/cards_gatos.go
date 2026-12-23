package multiverso

// Gatos Espaciais. 17 cards: eight creatures and a tower, the emperor, and seven actions
// and reactions. Only the cards with the Sorteio keyword (and the engineer) deal with dice.

// special tells phones to play the big animation of a card, for a six.
func (g *game) special(p int, c *Creature, id string) {
	uid := 0
	if c != nil {
		uid = c.UID
	}
	g.logc("special", p, 6, Cards[id].Name+" tirou um seis!", uid, 0, id)
	if Cards[id].Legendary {
		g.s.Players[p].LegendSixes++
	}
}

func addGatos() {
	add(&CardDef{ID: "recruta_novelo", Name: "Recruta Novelo", Collection: "gatos", Kind: KindCreature, Cost: 1, Atk: 2, Hp: 2, Keywords: []string{KwAgile},
		Flavor:    "Entrou na academia pelo fio. Sai pelo mesmo caminho, enrolado.",
		QuickText: "Sem habilidade especial.",
		Text:      "Rápido. Pode atacar no turno em que entra."})

	add(&CardDef{ID: "miauldrin", Name: "Cadete Miauldrin", Collection: "gatos", Kind: KindCreature, Cost: 1, Atk: 2, Hp: 2, Keywords: []string{KwDraw},
		Flavor: "A pistola é maior que ele. O ego, maior que a pistola.",
		Text:   "Sorteio: role 1D6 ao entrar. Se tirar 4 ou mais, ganha +2 ATQ neste turno.",
		OnPlay: func(g *game, p int, c *Creature) {
			if g.roll(p) >= 4 {
				c.Bonus += 2
				g.log("text", p, 0, "Cadete Miauldrin ganhou +2 ATQ neste turno.")
			}
		}})

	add(&CardDef{ID: "patrulheiro", Name: "Patrulheiro da Órbita", Collection: "gatos", Kind: KindCreature, Cost: 2, Atk: 2, Hp: 4, Keywords: []string{KwProtector},
		Flavor: "Protege o setor inteiro. Só não pede para ele sair do sol.",
		Text:   "Escudo: os inimigos precisam atacar esta criatura antes de qualquer outra coisa."})

	add(&CardDef{ID: "piloto_sardinha", Name: "Piloto de Sardinha", Collection: "gatos", Kind: KindCreature, Cost: 2, Atk: 3, Hp: 3, Keywords: []string{KwAgile, KwDraw},
		Flavor:    "A lata é apertada. O ego não cabe, mas ele leva mesmo assim.",
		QuickText: "Ao atacar uma criatura, role 1D6: se sair par (2, 4 ou 6), não sofre dano de contra-ataque.",
		Text:      "Rápido. Ao atacar uma criatura, role 1D6: se sair par (2, 4 ou 6), não sofre dano de contra-ataque.",
		OnAttack: func(g *game, owner int, c *Creature) bool {
			if g.roll(owner)%2 == 0 {
				g.log("text", owner, 0, "Piloto de Sardinha desviou do contra-ataque.")
				return true
			}
			return false
		}})

	add(&CardDef{ID: "engenheiro", Name: "Engenheiro de Dobra Felino", Collection: "gatos", Kind: KindCreature, Cost: 3, Atk: 2, Hp: 4, PlusOne: true, Keywords: []string{KwProtector},
		Flavor: "Conserta o motor com uma chave inglesa e destrói o novelo com a outra.",
		Text:   "Escudo: os inimigos precisam atacá-lo primeiro. Soma +1 em todo dado que você rolar (máximo 6). Dá para desligar."})

	add(&CardDef{ID: "gatastronauta", Name: "Gatastronauta de Gravidade Zero", Collection: "gatos", Kind: KindCreature, Cost: 3, Atk: 3, Hp: 2, Keywords: []string{KwAgile, KwDraw},
		Flavor:    "Desvia de asteroides com a mesma cara de tédio de quem desvia do aspirador.",
		QuickText: "No fim do seu turno, role 1D6: se tirar 6, volta para a sua mão.",
		Text:      "Rápido. No fim do seu turno, role 1D6: se tirar 6, volta para a sua mão.",
		OnEnd: func(g *game, p int, c *Creature) {
			if g.roll(p) == 6 {
				g.returnToHand(p, c)
			}
		}})

	add(&CardDef{ID: "torre", Name: "Torre de Lançamento Antigravidade", Collection: "gatos", Kind: KindCreature, Cost: 3, Atk: 0, Hp: 4, CantAttack: true, Keywords: []string{KwProtector},
		Flavor: "Ninguém sabe onde fica o botão. Todo gato já apertou.",
		Text:   "Escudo: os inimigos precisam atacá-la primeiro. Não ataca. No fim do seu turno, dá +1/+1 para um gato aleatório seu (ela mesma não conta).",
		OnEnd: func(g *game, p int, c *Creature) {
			var gatos []*Creature
			for _, t := range g.s.Players[p].Field {
				if t != c && Cards[t.Card].Collection == "gatos" {
					gatos = append(gatos, t)
				}
			}
			if len(gatos) == 0 {
				return
			}
			t := gatos[g.env.Rng.IntN(len(gatos))]
			t.Atk++
			t.Hp++
			g.log("text", p, 0, Cards[t.Card].Name+" ganhou +1/+1 por causa de Torre de Lançamento Antigravidade.")
		}})

	add(&CardDef{ID: "biscoita", Name: "Biscoita, Gata dos Cometas Recheados", Collection: "gatos", Kind: KindCreature, Cost: 4, Atk: 3, Hp: 3,
		Flavor: "Dois cometas, um recheio. Ela sempre escolhe o lado do creme.",
		Text:   "Ao entrar em campo, todos os seus gatos ganham +2 de Vida.",
		OnPlay: func(g *game, p int, c *Creature) {
			for _, t := range g.s.Players[p].Field {
				if Cards[t.Card].Collection == "gatos" {
					t.Hp += 2
				}
			}
			g.log("text", p, 0, "Os gatos de "+g.name(p)+" ganharam +2 de Vida"+g.because()+".")
		}})

	add(&CardDef{ID: "comandante", Name: "Comandante Garras Estelares", Collection: "gatos", Kind: KindCreature, Cost: 5, Atk: 4, Hp: 4, AuraAtk: 1, AuraColl: "gatos",
		Flavor: "Aponta a espada laser para a frente. Para trás, ninguém o viu apontar.",
		Text:   "Enquanto estiver em campo, seus outros gatos ganham +1 ATQ."})

	add(&CardDef{ID: "meowpatine", Name: "Imperador Meowpatine", Collection: "gatos", Kind: KindCreature, Cost: 7, Atk: 6, Hp: 6, Keywords: []string{KwDraw}, Legendary: true,
		Flavor: "Poder ilimitado. Paciência limitada. Sofá reservado.",
		Text:   "Sorteio: role 1D6 ao entrar. Causa o valor rolado em dano direto a todos os oponentes. Um 6 solta o raio inteiro.",
		OnPlay: func(g *game, p int, c *Creature) {
			v := g.roll(p)
			if v == 6 {
				g.special(p, c, "meowpatine")
			}
			for _, e := range g.enemies(p) {
				g.hurt(e, v, p)
			}
		}})

	add(&CardDef{ID: "raio_laser", Name: "Raio Laser de Ponteiro", Collection: "gatos", Kind: KindAction, Cost: 1,
		Flavor: "Ninguém sabe o que é o pontinho vermelho. Todo mundo corre atrás, até um imperador.",
		Text:   "Anti-trunfo. Escolha uma criatura inimiga: ela sofre 2 de dano. Se o custo dela for 6 ou mais (o Imperador Meowpatine, por exemplo), é destruída na hora!",
		Aim:    anyCreature,
		OnPlay: func(g *game, p int, c *Creature) {
			f, ok := g.target(p, anyCreature)
			if !ok {
				g.log("text", p, 0, "Não havia criatura inimiga para acertar.")
				return
			}
			if Cards[f.c.Card].Cost >= 6 {
				g.destroy(f.player, f.c)
				return
			}
			g.hit(f.player, f.c, 2)
		}})

	add(&CardDef{ID: "campo_forca", Name: "Campo de Força de Caixa de Areia", Collection: "gatos", Kind: KindReaction, Cost: 1, Trigger: "damage", Prevent: 99, CreatureOnly: true,
		Flavor: "Nenhum gato sabe por que funciona. Todos sentam dentro mesmo assim.",
		Text:   "Ativa quando uma criatura sua for sofrer dano: previne todo esse dano."})

	add(&CardDef{ID: "troca_coleira", Name: "Troca de Coleira", Collection: "gatos", Kind: KindAction, Cost: 2, Keywords: []string{KwDraw},
		Flavor: "Mudou de dono por um petisco. Volta quando o petisco acabar.",
		Text:   "Escolha uma criatura sua e uma inimiga e role 1D6: com 3 ou mais, elas trocam de lugar (e de dono).",
		Aim:    anyCreature, AimMine: anyCreature,
		OnPlay: func(g *game, p int, c *Creature) {
			mine := g.ownTarget(p, anyCreature)
			f, ok := g.target(p, anyCreature)
			if mine == nil || !ok {
				g.log("text", p, 0, "Não deu para trocar a coleira de ninguém.")
				return
			}
			if g.roll(p) >= 3 {
				g.swapCreatures(p, mine, f)
			} else {
				g.log("text", p, 0, "A troca de coleira não pegou.")
			}
		}})

	add(&CardDef{ID: "reativar", Name: "Reativar Cápsula", Collection: "gatos", Kind: KindAction, Cost: 2,
		Flavor: "Nove vidas. A cápsula só conta até a oitava.",
		Text:   "Traga de volta para a sua mão a última criatura que foi destruída do seu cemitério.",
		OnPlay: func(g *game, p int, c *Creature) { g.reviveToHand(p) }})

	add(&CardDef{ID: "abducao", Name: "Abdução de Soneca", Collection: "gatos", Kind: KindAction, Cost: 3,
		Flavor:    "O dragão dormia tão bem. Agora dorme numa tigela, o que é pior.",
		QuickText: "Escolha uma criatura inimiga e devolva-a à mão do dono.",
		Text:      "Escolha uma criatura inimiga e devolva-a à mão do dono. Se o dono tiver a Tigela Dourada (a coroa), você compra 1 carta.",
		Aim:       anyCreature,
		OnPlay: func(g *game, p int, c *Creature) {
			f, ok := g.target(p, anyCreature)
			if !ok {
				g.log("text", p, 0, "Não havia criatura inimiga para abduzir.")
				return
			}
			g.returnToHand(f.player, f.c)
			if g.s.Arena && g.s.Crown == f.player {
				g.draw(p, 1)
			}
		}})

	add(&CardDef{ID: "meteoros", Name: "Chuva de Meteoros de Ração", Collection: "gatos", Kind: KindAction, Cost: 4, Keywords: []string{KwDraw},
		Flavor: "Do céu cai o jantar. Do jantar cai o exército.",
		Text:   "Role 1D6: esse tanto de dano é dividido aleatoriamente entre as criaturas inimigas.",
		OnPlay: func(g *game, p int, c *Creature) {
			v := g.roll(p)
			for i := 0; i < v; i++ {
				var all []foe
				for _, e := range g.enemies(p) {
					for _, t := range g.s.Players[e].Field {
						all = append(all, foe{e, t})
					}
				}
				if len(all) == 0 {
					return
				}
				f := all[g.env.Rng.IntN(len(all))]
				g.hit(f.player, f.c, 1)
			}
		}})

	add(&CardDef{ID: "buraco_negro", Name: "Buraco Negro de Caixa de Areia", Collection: "gatos", Kind: KindAction, Cost: 6,
		Flavor: "Ninguém sabe para onde vai tudo o que cai ali. Os gatos sentam na beirada mesmo assim.",
		Text:   "Destrói todas as criaturas em campo, as suas e as dos inimigos.",
		OnPlay: func(g *game, p int, c *Creature) {
			all := make([]int, len(g.s.Players))
			for i := range all {
				all[i] = i
			}
			g.destroyAll(all)
		}})
}
