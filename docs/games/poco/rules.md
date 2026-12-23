# Fundo do Poço

A medieval dice roguelike for one person. A hero goes down the nine floors of the well under a castle, one enemy per floor, with a dragon at the bottom. A run takes about ten minutes. The genre is familiar (push your luck, a bag you build as you go); the names, the art and the "no repeated value" rule are the game's own.

The rules live in `api/games/poco/engine.go` and everything a run is made of (heroes, dice, armor, enemies) in `api/games/poco/content.go`.

## A turn

1. The hero draws **5 dice** from the bag, a new hand every turn. The enemy shows what it will do after the hero's turn.
2. The player rolls the dice of the hand **one at a time**, in any order. A rolled die goes to the table with the value it landed on.
3. The player may **stop** at any time. The table then pays out: attack dice add their value to the damage, shield dice to the shield, and the enemy acts (its attack is reduced by the shield).
4. Rolling a value that is **already on the table** busts the turn ("estourou"): the table is lost and the enemy still acts.

A blank face (shown as `·`) is worth nothing and never repeats. Stones are values an enemy blocked for one turn: they count as already on the table. Shield is lost at the end of the turn. Dice played go to a discard pile and come back when the bag runs out.

Every die shows its six faces, and the ones that would bust right now are struck in red, so the risk of each roll is in plain sight. Under the table the player reads what stopping now would do: the damage, the shield, the healing, the life the enemy's turn would take (or that the hit wins, or that the hero falls), and what each piece of armor is adding. Nothing is hidden from the player except the order of the dice still in the bag.

## Heroes

| Hero | Life | Dice | Starts wearing |
|---|---|---|---|
| **Cavaleiro** | 38 | 4 Espada, 3 Escudo (both 1 to 6) | Elmo de ferro: 2 of shield at the start of every turn |
| **Arqueira** | 32 | 4 Flecha (2 to 7), 2 Escudo, 1 Broquel | Capuz da sorte: the first bust of each fight is forgiven |
| **Mago** | 28 | 3 Centelha (two blanks, then 2, 4, 6, 8), 3 Escudo, 1 Ervas | Manto estrelado: heals 3 after every fight |

## Armor

Four slots: **elmo**, **peitoral**, **luvas** and **botas**, one piece each. A piece changes a rule in the hero's favor while it is worn, and the hero is drawn more armored the more pieces they wear (one, two or three, all four). Elmo de chifres gives 12 of damage on the turn after a bust. A new piece for a slot already in use can be worn at once or kept in the pack; what is worn can be changed **between fights**, never in the middle of one. Rare pieces only come from guardians.

## The well

Three layers of three floors. The third floor of each layer has a **guardian** (Ogro, Cavaleiro negro, Dragão), which heals the hero 10 and offers three pieces of armor, two of them rare. Every other fight offers three rewards to pick one from: two dice and one of a heal, throwing a die away or a common piece of armor.

Enemies repeat a fixed pattern of intents: hit, block values with stones, throw junk dice in the bag (they leave after the fight), heal, or grow stronger. Some have a shell that takes 2 or 3 off every hit.

## Ending and score

The run ends when the Dragão falls or the hero's life reaches zero. Each enemy beaten is worth 100 points; reaching the bottom adds 200 plus 5 per point of life left. Hard mode (a lobby option: enemies have a tenth more life and hit for 1 more) multiplies the score by 1.5.

The best hit of a run ("Maior golpe", and the 30 that "Pancada" asks for) is the life a hit took: damage past the enemy's last point doesn't count.

A run isn't ranked: the match history keeps whether the hero reached the bottom and the score.

## Balance

`sim_test.go` has a simulated player that plays whole runs. `TestBalance` keeps the numbers honest: someone who plays carefully (looks two rolls ahead) reaches the bottom in about half of their runs with any of the three heroes, in about a fifth on hard, and someone who doesn't think almost never does. For the full report, with how often each piece of armor and each die ends up in a winning run:

```bash
POCO_SIM=3000 go test ./games/poco -run TestSimReport -v
```

## Art

Pixel art made offline: see [arte/README.md](arte/README.md).

## Sound

All of it is synthesized in the browser with Web Audio, with no audio files: `web/src/lib/games/poco/audio/`.

- **Effects** (`sfx.ts`): the die rattling and landing, blows, a shield ringing, the bust, heals, an enemy falling, armor going on. They follow the hub's sound setting.
- **Music** (`tracks.ts`, played by `music.ts`): four original tunes written as notes. A calm one while choosing a hero or a reward, a fight tune that drops lower with each layer of the well, one for the guardians of floors 3 and 6, and one for the dragon. The music has its own switch on the match screen, kept between visits.

Sound only starts after the first tap, as browsers require, and stops while the page is hidden.
