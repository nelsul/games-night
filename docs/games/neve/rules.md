# Antes da Neve

A cooperative journey for one to three people. Every sixty years the Sino da Alvorada has to ring before the first snow, and its clapper is at the bottom of the valley. Three neighbors carry it north, across four regions, to the bell tower. A journey takes about an hour.

The genre is familiar (a party on a hex map, turn-based fights, a calendar that presses on). The world, the characters, the creatures, the texts, the drawings and the music are the game's own.

Where the rules live, all in `api/games/neve/`: the journey and its calendar in `engine.go`, rolls in `roll.go`, the road in `road.go` and `mapgen.go`, fights in `combat.go`, and what the game is made of in `heroes.go`, `items.go`, `foes.go`, `events.go`, `places.go` and `town.go`. `web/src/lib/games/neve/catalogo.json` is written from them by `catalog_test.go` (`UPDATE_WEB=1 go test ./games/neve -run Catalog`), so the site never repeats a number by hand.

## The company

Always three heroes out of six, whoever is playing: one person leads all three, two people pick in turns, three take one each. The host can choose heroes and play for anyone whose phone is off or who left the room. When nothing has happened for 40 seconds, anybody in the match may play a hero for whoever is away, and goes on doing so with no more waiting until the owner acts.

| Hero | Is good at | Class ability (once per fight) | Always |
|---|---|---|---|
| **Bento**, o Escudeiro | Força, Vigor | Takes the hits aimed at a friend for a round, and gets 2 Faíscas | The first time he would fall in a fight, he stays at 1 |
| **Isolda**, a Andarilha | Força, Presteza | A surer hit that ignores Armadura | 5 steps a day instead of 4 |
| **Coruja**, a Batedora | Destreza, Presteza | Every slot that fails rolls once more | Sees 3 hexes away; ambushes better |
| **Anselmo**, o Aprendiz | Arcano, Devoção | His next weapon ability is a Perfeito; it takes no turn | 25% more experience, one more Brasa |
| **Dália**, a Sineira | Devoção, Arcano | Heals everyone by 4 plus her level and takes one bad status off each | Shares Faíscas when somebody rolls a Perfeito |
| **Quim**, o Mascate | Destreza, Força | Uses an item and still acts | Villages charge 20% less |

A level gives 4 life (Bento 5), a Brasa and 2 points in the hero's two best attributes, which stop growing at 95. The eighth and last comes at 700 of experience.

## A roll

Anything risky is a row of one to four **slots**. The attribute is the chance, in percent, of each slot. Damage follows how many slots came good. All of them is a **Perfeito**: a quarter more damage, and the ability's extra effect.

**Brasa** mends a roll *after* it is seen: one Brasa turns one failed slot into a good one. The game only stops to ask when that would change something: a test that already passed, or a blow that already brings the creature down, goes on by itself. When a Perfeito is still worth something else (a Faísca for Dália, the last ember on a guardian), it asks and says what. Bad luck pays back: a roll that ends with a failed slot gives a **Faísca**, and four of those become a Brasa. Sleeping at an inn or ending the day at a campfire fills it.

The heaviest weapons take 10% or 15% off each slot of their strong blow, so the lighter ability is a real alternative.

## A day on the road

Everybody walks at the same time, 4 steps each. Fields and the road cost 1 step; woods, marsh, slopes and deep snow cost 2, and deep snow 3 after the first snow. The fog lifts 2 hexes around each hero. The day turns when all three have ended it.

On the way there are villages (inn, market, chapel, forge, a board with an errand), campfires, chests, events with a choice, sites of two or three rooms, and the **landmarks** the last Company left behind: each one gives one of two blessings, and all of them count in the last fight. The events that carry a hero north are only dealt where there is somewhere north to go.

A consumable that would change nothing is refused and stays in the bag. The chapels sell one candle each: 45 gold for the first the company buys, 70 for the second, 100 for the third.

A guardian stands in the only passage between two regions. The third one, O Barqueiro, can be paid instead (120 gold).

## The calendar

| | Passeio | Jornada | Invernada |
|---|---|---|---|
| First snow falls on the night of day | 25 | 20 | 17 |
| The pass closes at the end of day | 31 | 26 | 23 |
| Candles | 4 | 3 | 2 |
| Creatures' life | −15% | | +5%, and +1 to every hit |
| Omens wake on days | 8, 14, 20 | 6, 11, 16 | 5, 9, 13 |

After the first snow, a night away from a village, a campfire or a shelter costs a Brasa (or 4 life), and creatures roll 10% better.

An **omen** puts one effect on the whole company and sets an elite creature walking toward it. Beating the creature ends the effect. Three of the five wake in each journey.

## A fight

The hero who meets a group fights it along with everyone up to 2 hexes away, but for whoever is in bed at an inn. The others watch. Before it starts, the hero can also try an ambush, or step back.

Each round the creatures show what they are about to do, to whom, and for how much at most. Turns follow Presteza. On a turn a hero does one thing: the weapon's basic or special ability, the class ability, an item, defend, or flee. Defending halves what comes until the next turn, and gives a Faísca when a creature went for the hero since their last one. The target of a creature is drawn among those standing, with twice the weight for whoever hurt them most in the last round.

A creature is stunned once in a fight at most: after that, and always for guardians, omens and the Invernia, a stun only rattles it (Atrapalhado). The Garça Cinzenta and the Gárgula de Gelo are out of reach of close weapons after their dive, until their next turn, and on the ground after their other move. From round 8 on, in fights with none of the great creatures, the weapons' cures are worth half.

When everybody still standing runs, the creatures stay as they were left. Whatever had already fallen counts, in experience and gold, once the group is beaten. If the fight is lost, they are all whole again.

Nobody dies. A fallen hero gets up after the fight at the price of a **candle**. With none left, each fallen hero costs the company 2 days instead, up to 3 days a fight.

A Invernia, at the tower, has two phases. When the first ends, the landmarks visited heal the company and give Brasa back. It can be lost, and the landmarks are what tips it. Whoever is standing at the tower with the most Devoção gets to ring the bell.

## The end

The journey is won when the bell rings, and lost when the pass closes. The score goes to the match history only: 1,000 for the bell, 40 for each day to spare, 60 for each landmark, 100 for each omen beaten, 50 for each candle left and, when the pass closed first, 10 for each row reached. All of it times 1.5 on Invernada and 0.75 on Passeio. It isn't ranked: everybody wins or loses together.

## Hidden information

The company shares everything it knows. What the server keeps to itself is the map under the fog, the seed, the omens that haven't been announced, and the next rolls. `TestViewLeaksNothing` checks it.

## Balance

`sim_test.go` has a simulated company that plays whole journeys. `TestBalance` keeps the numbers honest. In the last report, someone who plays carefully rings the bell in about two of every three journeys on Jornada, nine of ten on Passeio and one of three on Invernada. About one in twelve of its last fights on Jornada is lost. Someone who runs north without stopping almost never does, and someone who doesn't think never does. A journey came out at about 60 minutes, with some 15 fights. For the full report:

```bash
NEVE_SIM=600 go test ./games/neve -run TestSimReport -v
```

## Art

Painted, with the first drawings in code kept as a fallback: see [arte/README.md](arte/README.md).

## Sound

All of it is synthesized in the browser with Web Audio, with no audio files: `web/src/lib/games/neve/audio/`. The music is original, and most of it grows from one short tune, the bell's, that is only heard whole at the end. Music and effects have their own switches in the match's menu.
