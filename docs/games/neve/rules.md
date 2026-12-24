# Antes da Neve

A cooperative journey for one to three people. A sorceress of ice woke up on the highest mountain, and the ice comes down the valley a little more each day. Three travelers go up to meet it, across four regions, with the clapper of the only bell she listens to. A journey takes a little over an hour.

The genre is familiar (a party on a hex map, turn-based fights, a clock that presses on). The world, the characters, the creatures, the texts, the drawings and the music are the game's own.

Where the rules live, all in `api/games/neve/`: the journey and its turns in `engine.go`, rolls in `roll.go`, the road in `road.go`, the ice in `ice.go`, the map in `mapgen.go`, fights in `combat.go`, wear and repair in `gear.go`, the story in `story.go`, and what the game is made of in `heroes.go`, `items.go`, `foes.go`, `events.go`, `places.go` and `town.go`. `web/src/lib/games/neve/catalogo.json` is written from them by `catalog_test.go` (`UPDATE_WEB=1 go test ./games/neve -run Catalog`), so the site never repeats a number by hand.

## The company

Always three out of ten, whoever is playing: one person leads all three, two people pick in turns, three take one each. The host can choose heroes and play for anyone whose phone is off or who left the room. When nothing has happened for 40 seconds, anybody in the match may play a hero for whoever is away, and goes on doing so with no more waiting until the owner acts.

Each hero is of a **people**, which gives something small and constant, and of a **class**, which gives an ability once per fight, something constant, and the weapons that come naturally. Any hero may use any weapon: outside the class's own, each slot has 10% less.

| Hero | People | Class |
|---|---|---|
| Jurema, a Feiticeira (`feiticeira`) | Galhados | Mago |
| Petrúcio, o Cavaleiro (`cavaleiro`) | Pedreiros | Cavaleiro |
| Junco, o Caçador (`cacador`) | Brumeiros | Caçador |
| Sabiá, a Barda (`barda`) | Penados | Bardo |
| Benedita, a Curandeira (`curandeira`) | Valeiros | Curandeiro |
| Berila, a Guardiã (`tanque`) | Pedreiros | Tanque |
| Nimbo, o Mago (`mago`) | Brumeiros | Mago |
| Teodora, a Lanceira (`cavaleira`) | Valeiros | Cavaleiro |
| Jatobá, o Besteiro (`besteiro`) | Galhados | Caçador |
| Urutau, o Monge (`monge`) | Penados | Curandeiro |

| People | Always |
|---|---|
| Valeiros, of the wheat fields | 1 more Brasa, at the start and at most |
| Galhados, of the copper wood | Woods cost 1 step |
| Brumeiros, of the misty moor | See 1 hex farther |
| Pedreiros, of the mountain | What they wear lasts twice as long |
| Penados, who come and go | +6 of Presteza |

| Class | Natural weapons | Once per fight | Always |
|---|---|---|---|
| Cavaleiro | sword, spear, axe | **Investida:** the basic attack with +15% on each slot and a quarter more damage, ignoring armor | +1 Armadura in the front row |
| Caçador | bow, crossbow, sling, daggers | **Tocaia:** the basic attack; each slot that fails rolls once more | Ambushes have +15%, and in an event nobody acts before them |
| Bardo | instrument, bell, sword | **Refrão:** everyone is Inspirado and gets a Faísca; it takes no turn | Shares Faíscas when somebody rolls a Perfeito |
| Mago | staff, wand, book | **Sem Pressa:** the next weapon ability is a Perfeito; it takes no turn | 1 more Brasa at most |
| Curandeiro | bell, staff of prayer, censer | **Consolo:** everyone gets 4 plus the level back and loses one bad status | Their cures are worth 15% more |
| Tanque | hammer, axe, shield | **Interpor:** takes the blows aimed at anybody else for a round, and gets 2 Faíscas | The first time they would fall in a fight, they stay at 1 |

A level gives 4 life (Tanque 5), a Brasa and 1 point in the hero's two best attributes: what makes them stronger is mostly what they carry. The eighth and last comes at 700 of experience.

## A roll

Anything risky is a row of one to four **slots**. The attribute is the chance, in percent, of each slot: never over 90, and whatever is wrong with the hero takes 15 away at most. Damage follows how many slots came good. All of them is a **Perfeito**: a quarter more damage, and the ability's extra effect.

**Brasa** mends a roll *after* it is seen: one Brasa turns one failed slot into a good one. The game only stops to ask when that would change something. Bad luck pays back: a roll that ends with a failed slot gives a **Faísca**, and four of those become a Brasa.

## Things, and how they wear

A hero has a weapon, a shield, an outfit and two trinkets. Two-handed weapons leave no hand for the shield: it stays on their back and does nothing. Every weapon, shield and outfit is an object of its own, with its **wear**: a weapon loses 1 each time it attacks, a shield and an outfit 1 each time their hero is hit. Trinkets don't wear.

The bag has 16 places. Food, potions and what beasts leave pile up, one place for each kind. After a fight, what is better than what somebody wears is pointed out, and the rest of the gear can be scrapped for a little gold.

What reaches 0 is **broken**: it stays where it is and does nothing. With a broken weapon one fights with the fists. A smith (one in every village) mends anything whole, for gold (one thing, what is being worn, or all of it); a **Kit de Reparo** gives half back, on the road, and takes the turn's action.

| Type | Hands | What only it does |
|---|---|---|
| Espada | 1 (montantes 2) | Balanced; a Perfeito makes it bleed |
| Machado | 1 or 2 | Wears the enemy's armor and shield twice as fast, and their weapon too |
| Malho | 1 (the Marreta do Marreta Preta 2) | Stuns |
| Lança | 2 | Reaches the back row |
| Adagas | 2 | Many small cuts |
| Arco | 2 | From afar, any row; reaches what flies |
| Besta | 2 | The strongest shot; then a turn to load it again |
| Funda | 2 | From afar, and stuns |
| Cajado, varinha, livro | 2, 1, 2 | Magic, from afar: Resistência counts instead of Armadura |
| Bordão | 1 or 2 | Devoção, from close |
| Sineta, turíbulo, instrumento | 2 | Devoção, from afar: hurts and cures |
| Escudo | the other one | Armadura; defending with it also protects whoever is in the same row |

Outfits are light, medium or heavy: more protection for less Presteza.

**What the enemy wears is what falls.** Whoever carries a weapon, a shield or an armor uses it, wears it, and leaves behind whatever didn't break. Breaking a weapon halves its owner's blows and loses the prize. Beasts carry nothing: they leave leather, claws and fangs, which a smith takes as part of the payment for making a weapon or an armor better.

## The road, in turns

A day is one turn for each hero, in order of Presteza, and then the turn of the ice.

- **A hero's turn:** 4 steps and 1 action. Fields and the road cost 1 step; woods, marsh, slopes and deep snow cost 2 (deep snow 3 where the ice has come). The action is one of: decide something in a place, search a trace on the ground, use a repair kit, lie in ambush, or a forced march; an ambush on a group just found takes it too. Whoever ends their turn with the action unspent camps well: that night gives them more life and one more Brasa. Whoever isn't in their turn can still dress, use the bag, shop where they are, and point at a place on the map. A hero may wait and let the next one go first. Heroes of the same person can walk together.
- **The turn of the ice:** everyone sleeps, the ice comes down, and what roams, roams. A patrol or an omen that reaches a hero starts a fight: with the company first, if that hero was lying in ambush.

The fog lifts 2 hexes around each hero.

### The ice

The ice starts beyond the tower and comes south a row and a bit each day. It is the only clock: **when it reaches Trigal-de-Baixo, the journey is lost.** Where it has come:

- a night away from a village, a campfire or a shelter costs a Brasa (or 4 life);
- creatures roll 5% better, and below the last region groups of two get one more;
- a village it reaches **freezes**: no bed, no market, no smith.

If a hero is within 2 hexes of a village the night the ice gets to it, the company **defends** it: a fight in its streets. A frozen village can be **freed** by beating those who stand in it. Either way it stays lit until the end and asks a fifth less for everything. The ice loses a day when a village is freed, and two when it never went dark. Each village but the first can also send a cartload of **firewood** up the mountain, once, for 180 gold: the ice loses a day. With the ice, a **patrol** of frozen warriors comes into each of the three regions below the Serra. It walks two hexes a night toward whoever it senses.

| | Passeio | Jornada | Invernada |
|---|---|---|---|
| Days until the ice gets to Trigal | 32 | 25 | 22 |
| Candles | 4 | 3 | 2 |
| Creatures' life, of what their table says | 85% | 92% | 102%, and +1 to every hit |
| Omens wake on days | 8, 14, 20 | 6, 11, 16 | 5, 9, 13 |

The errands of a village are marked on the map from the moment they are taken.

An **omen** puts one effect on the whole company and sets an elite creature walking toward it. Beating the creature ends the effect. Three of the five wake in each journey.

On the way there are villages, campfires, chests, events with a choice, sites of two or three rooms, and the **landmarks** the last Company left behind: each gives one of two blessings and a **clue** about who the Invernia was. All of them count in the last fight. A guardian stands in the only passage between two regions. The third one, O Barqueiro, can be paid instead (120 gold).

## A fight

The hero who meets a group fights it along with everyone up to 2 hexes away, but for whoever is in bed at an inn. Before it starts, the hero can also try an ambush, or step back.

**Two rows on each side.** From close, one only reaches the enemy's front row, and only from one's own; with nobody left in front, the back row is the front. Spears reach one row farther. From afar, any row. Changing rows is free until the hero acts.

Each round the creatures show what they are about to do, to whom, and for how much at most; one that has already acted shows what it will do in the next. Turns follow Presteza. On a turn a hero does one thing: the weapon's basic or special ability, the class ability, an item, defend, load the crossbow, take another weapon or shield out of the bag (a crossbow comes loaded), or flee. Defending halves what comes until the next turn, and gives a Faísca when a creature went for the hero since their last one. The target of a creature is drawn among those it reaches, with twice the weight for whoever hurt them most in the last round.

A creature is stunned once in a fight at most: after that, and always for guardians, omens and the great ones, a stun only rattles it (Atrapalhado). From round 8 on, in fights with none of the great creatures, the weapons' cures are worth half.

When everybody still standing runs, the creatures stay as they were left; the great ones (guardians, omens, Nuno) get half their life back each night. If the fight is lost, they are all whole again. Nobody dies. A fallen hero gets up after the fight at the price of a **candle**. With none left, each fallen hero costs the company 2 days instead, up to 3 days a fight.

**The Grande Sapo Lendário** sleeps in the marsh of every map, off the road, where nobody has to pass. Whoever gets to Porto-Bruma has it marked on the map by Quim. It looks like a stone: it does nothing in the first round. **Engolir** takes the weapon out of its target's hands, who fights with their fists or with another one out of the bag until the **Barrigada** spits it back; whoever runs, falls or wins always gets it back too. Inside it, and nowhere else, is the **Marreta do Marreta Preta**, the game's one *lendária*: two hands, 25 of damage that ignores 4 of armor and stuns, or 16 to everybody, for 48 uses. Marreta Preta was a Black hero in heavy armor who opened the road of the Passo with it, alone, before there were villages.

At the tower, the last door is held by **Nuno**, and behind it the **Invernia** has three phases. When the first ends, the landmarks visited heal the company and give Brasa back. In the second, the Coração in the back row gives her of its own life, round by round (two of its own for every three she gets), until it runs out or is brought down. The storm she gathers can be broken by 40 of damage in the round. In the third she is Alvorada, and with 5 clues she stops for a moment before the first blow. Running from any of them starts over.

## The end

When she falls, the company votes on what to do. Nobody sees what the others want until everyone has voted, or whoever leads the room goes on without somebody who is away; from then on no vote changes. The most votes win, and a tie goes to whoever leads the room:

- **Matar a Invernia.** The snow stops, and nobody holds the winter any more.
- **Tocar o Sino.** She sleeps for sixty more years.
- **Dizer o nome dela.** Only with 5 clues or more.

All three win. The journey is lost when the ice reaches Trigal-de-Baixo. The score goes to the match history only: 1,000 for the end, 40 for each day to spare, 60 for each landmark, 100 for each omen beaten, 80 for each village kept, 50 for each candle left and, when lost, 10 for each row reached. All of it times 1.5 on Invernada and 0.75 on Passeio. It isn't ranked: everybody wins or loses together.

## The story

"O nome do Sino", told in short scenes along the way (`story.go`), in the order the company earns them.

1. **The attack.** The first cold comes to Trigal-de-Baixo at night, with frozen warriors in it. The journey starts with that fight.
2. **The clapper.** Vó Alda opens the locked drawer and hands it over. She says what everyone knows: a sorceress of ice, whoever goes up doesn't come back. She doesn't say the rest.
3. **The legend.** People once went up the mountain every year with fire, and nobody remembers why.
4. **The promise.** The greatest mage of the valley, Alvorada, locked a deadly winter inside her own body. The founders promised to go up every year with fire. They did, for generations. It became a legend, and one year nobody went.
5. **The bell.** When the winter came back only the name was left. Afraid, the valley cast a bell with it. It doesn't announce the dawn: it calls her. Each time, she remembers for a moment, sleeps, and wakes up worse.
6. **The drawer.** Alda knew. The last Company found out sixty years ago; Nuno stayed up there keeping the fire, and she went home and locked the clapper away. This winter is her fault.
7. **Nuno** holds the last door, frozen, with his bow.

## Hidden information

The company shares everything it knows. What the server keeps to itself is the map under the fog, the seed, the omens that haven't been announced, and the next rolls. `TestViewLeaksNothing` checks it.

## Matches from before

`State.V` is the version of the rules a match was started with. One from an older version can't go on: it shows as over, says why, and the room can start another.

## Balance

`sim_test.go` has a simulated company that plays whole journeys. `TestBalance` keeps the numbers honest. In the last report, someone who plays carefully gets to the end in about two of every three journeys on Jornada, nine of ten on Passeio and one of four on Invernada, around day 24 of 25. Every hero is within 12 points of that. About one in ten of those journeys loses a fight to the Invernia. Someone who runs north without stopping never gets there, and neither does someone who doesn't think. A journey came out at about 73 minutes, with some 20 fights, six or seven of them against the great ones, and one or two villages kept lit. One thing breaks in a journey, and smiths take about 8% of the gold. Half of the companies learn enough to say her name.

`TestEverythingOfferedWorks` presses whatever the screens offer, in every region and up to the vote: nothing the view offers may be refused, and there is always something to press.

For the full report:

```bash
NEVE_SIM=600 go test ./games/neve -run TestSimReport -v
```

## Art

The people, the creatures and what they hold are faceted 3D models in key poses: see [graficos.md](graficos.md). Places, items and the villages' people are painted: see [arte/README.md](arte/README.md). How we got here, with everything that was tried and what it cost, is in [research/](research/README.md).

## Sound

All of it is synthesized in the browser with Web Audio, with no audio files: `web/src/lib/games/neve/audio/`. The music is original, and most of it grows from one short tune, the bell's, that is only heard whole at the end. Music and effects have their own switches in the match's menu.
