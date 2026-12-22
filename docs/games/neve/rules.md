# Antes da Neve

A cooperative journey for one to three people. Every sixty years the Sino da Alvorada has to ring before the first snow, and its clapper is at the bottom of the valley. Three neighbors carry it north, across four regions, to the bell tower. A journey takes about an hour.

The genre is familiar (a party on a hex map, turn-based fights, a calendar that presses on). The world, the characters, the creatures, the texts, the drawings and the music are the game's own.

Where the rules live, all in `api/games/neve/`: the journey and its calendar in `engine.go`, rolls in `roll.go`, the road in `road.go` and `mapgen.go`, fights in `combat.go`, and what the game is made of in `heroes.go`, `items.go`, `foes.go`, `events.go`, `places.go` and `town.go`. `web/src/lib/games/neve/catalogo.json` is written from them by `catalog_test.go` (`NEVE_CATALOG=1`), so the site never repeats a number by hand.

## The company

Always three heroes out of six, whoever is playing: one person leads all three, two people pick in turns, three take one each. The host can choose heroes and play for anyone whose phone is off or who left the room.

| Hero | Is good at | Class ability (once per fight) | Always |
|---|---|---|---|
| **Bento**, o Escudeiro | Força, Vigor | Takes the hits aimed at a friend for a round | The first time he would fall in a fight, he stays at 1 |
| **Isolda**, a Andarilha | Força, Presteza | A surer hit that ignores Armadura | 5 steps a day instead of 4 |
| **Coruja**, a Batedora | Destreza, Presteza | Every slot that fails rolls once more | Sees 3 hexes away; ambushes better |
| **Anselmo**, o Aprendiz | Arcano, Devoção | Defends now; his next spell is a Perfeito | 25% more experience, one more Brasa |
| **Dália**, a Sineira | Devoção, Arcano | Heals everyone and takes one bad status off each | Shares Faíscas when somebody rolls a Perfeito |
| **Quim**, o Mascate | Destreza, Força | Uses an item and still acts | Villages charge 20% less |

## A roll

Anything risky is a row of one to four **slots**. The attribute is the chance, in percent, of each slot. Damage follows how many slots came good. All of them is a **Perfeito**: a quarter more damage, and the ability's extra effect.

**Brasa** mends a roll *after* it is seen: one Brasa turns one failed slot into a good one. Bad luck pays back: a roll that ends with a failed slot gives a **Faísca**, and four of those become a Brasa. Sleeping at an inn or ending the day at a campfire fills it.

## A day on the road

Everybody walks at the same time, 4 steps each. Fields and the road cost 1 step; woods, marsh, slopes and deep snow cost 2, and deep snow 3 after the first snow. The fog lifts 2 hexes around each hero. The day turns when all three have ended it.

On the way there are villages (inn, market, chapel, forge, a board with an errand), campfires, chests, events with a choice, sites of two or three rooms, and the **landmarks** the last Company left behind: each one gives one of two blessings, and all of them count in the last fight.

A guardian stands in the only passage between two regions. The third one, O Barqueiro, can be paid instead (60 gold).

## The calendar

| | Passeio | Jornada | Invernada |
|---|---|---|---|
| First snow falls on the night of day | 25 | 20 | 17 |
| The pass closes at the end of day | 31 | 26 | 23 |
| Candles | 4 | 3 | 2 |
| Creatures' life | −15% | | +15%, and +1 to every hit |
| Omens wake on days | 8, 14, 20 | 6, 11, 16 | 5, 9, 13 |

After the first snow, a night away from a village, a campfire or a shelter costs a Brasa (or 4 life), and creatures roll 10% better.

An **omen** puts one effect on the whole company and sets an elite creature walking toward it. Beating the creature ends the effect. Three of the five wake in each journey.

## A fight

The hero who meets a group fights it along with everyone up to 2 hexes away. The others watch. Before it starts, the hero can also try an ambush, or step back.

Each round the creatures show what they are about to do, to whom, and for how much at most. Turns follow Presteza. On a turn a hero does one thing: the weapon's basic or special ability, the class ability, an item, defend, or flee. The target of a creature is drawn among those standing, with twice the weight for whoever hurt them most in the last round.

Nobody dies. A fallen hero gets up after the fight at the price of a **candle**. With none left, each fallen hero costs the company 2 days instead.

A Invernia, at the tower, has two phases. When the first ends, the landmarks visited heal the company and give Brasa back. Whoever is standing at the tower with the most Devoção gets to ring the bell.

## The end

The journey is won when the bell rings, and lost when the pass closes. The score goes to the match history only: 1,000 for the bell, 40 for each day to spare, 60 for each landmark, 100 for each omen beaten, 50 for each candle left and, when the pass closed first, 10 for each row reached. All of it times 1.5 on Invernada and 0.75 on Passeio. It isn't ranked: everybody wins or loses together.

## Hidden information

The company shares everything it knows. What the server keeps to itself is the map under the fog, the seed, the omens that haven't been announced, and the next rolls. `TestViewLeaksNothing` checks it.

## Balance

`sim_test.go` has a simulated company that plays whole journeys. `TestBalance` keeps the numbers honest. In the last report, someone who plays carefully rings the bell in about three of every four journeys on Jornada, nearly nine of ten on Passeio and four of ten on Invernada. Someone who runs north without stopping almost never does, and someone who doesn't think never does. A journey came out at about 60 minutes, with some 15 fights. For the full report:

```bash
NEVE_SIM=600 go test ./games/neve -run TestSimReport -v
```

## Art

Drawn in code for now, and ready to be replaced picture by picture: see [arte/README.md](arte/README.md).

## Sound

All of it is synthesized in the browser with Web Audio, with no audio files: `web/src/lib/games/neve/audio/`. The music is original, and most of it grows from one short tune, the bell's, that is only heard whole at the end. Music and effects have their own switches in the match's menu.
