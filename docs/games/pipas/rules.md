# Céu de Pipas

A tile game for 2 to 7 people, each on their own phone. Everyone stands on their rooftop above the clouds and flies numbered paper kites in the same sky: in runs, in flocks, and on the lines of everyone else. The first to fly their last kite wins.

It belongs to the old family of rummy games played with tiles. The theme, the names, the art and two of its rules, the varal and the flight, are its own.

## The kites

Four colors, numbered **1 to 12**. Each color is also a shape of kite, so nobody has to tell colors apart:

| Color | Kite | Shape |
|---|---|---|
| Coral | **Raia** | diamond |
| Blue | **Peixinho** | a little fish |
| Gold | **Pandorga** | six sides |
| Violet | **Capucheta** | one folded sheet |

Plus the **cata-vento** (windmill), which stands for whatever kite its line needs.

| Players | Copies of each kite | Cata-ventos | Total |
|---|---|---|---|
| 2 to 4 | 2 | 3 | 99 |
| 5 to 7 | 3 | 4 | 148 |

Each player starts with **13** (the host can pick 10). Three more hang face up on the **varal**, the clothesline; the rest wait in the basket (**cesto**).

## Lines

Kites go up in lines of 3 or more:

- **Rabiola** (run): one color, numbers in a row. 1 doesn't follow 12.
- **Revoada** (flock): the same number in 3 or 4 different colors.

## A turn

One of these:

- **Play** (soltar) any number of kites.
- **Draw** one kite: blind from the basket, or any of the three on the varal, which is filled up again from the basket. Drawing ends the turn.
- **Pass**, only when the basket and the varal are both empty.

**The takeoff (decolagem).** A player's first play may use only kites of their own hand, in new lines that add up to **20 points** or more (each kite is worth its number, a cata-vento the number it stands for). Several lines count together. Until then they can't touch the sky.

**After the takeoff the whole sky is theirs to rearrange**: add to any line, split it, join two, move a cata-vento somewhere else. When the play is sent:

- every line must be whole;
- no kite that was already in the sky may go back to a hand;
- at least one kite of their hand must have gone up.

**The flight (voo).** A run with **6 kites or more** wins the sky: it flies away, out of the match, and takes along **one more kite of the player's hand, any one** (the *carona*, a ride). The ride is optional, and it may be the kite that empties the hand.

## The clock

60 seconds a turn (host option), twice that in the first round. When it runs out, a play that is ready on the player's screen is sent by itself; otherwise the basket picks a kite for them. The server takes plays for another second and a half, the time it takes a message to arrive.

Someone who lets the clock run out twice in a row gets 15 seconds a turn until they act again, so an absent player doesn't hold up a table of seven.

## The end

- **Someone flies their last kite**: they win.
- **The wind stops (calmaria)**: the basket and the varal are empty and everyone passed in a row. The lightest hand wins.

Each kite left in a hand counts its number, and a cata-vento **20**. Everyone loses the points they hold; the winner scores the sum of everyone else's. In a calm, equal hands share the place (fewer kites break a tie in points), and winners who tie split the sum.

## Host options

| Option | Values | Default |
|---|---|---|
| Decolagem | free, 20, 30 points | 20 |
| Pipas na mão | 10, 13 | 13 |
| Tempo por vez | no limit, 45, 60, 90 s | 60 s |
| Varal | on / off | on |
| Voo da rabiola | on / off | on |
| Dicas para iniciantes | on / off | on |

With the varal off, a draw is always blind. With the flight off, long runs stay in the sky.

## Beginner help

- **Walkthrough**: four short pages the first time a phone joins a match, again from the `?` button.
- **Floating tips**: a balloon pointing at what it talks about the first time each moment comes up (the takeoff, nothing to play, a run about to fly…). Each shows once per phone; a player can turn them off, and the host can turn them off for the table.
- **The lines that take the kite in hand light up**, and two taps send a kite to its best place.
- **The main button says what is missing** ("Falta 1 pipa nessa linha", "Decolagem: faltam 6 pontos") instead of an error after the fact.
- When nothing in the hand fits, the turn says so. This comes from the server, which looks only at what that player can see.
- **Planning**: the next play can be put together while others think. If the sky changes, whatever still fits stays in place and the rest goes back to the hand.

## Achievements

| Achievement | How |
|---|---|
| Decolagem Alta | take off with 50 points or more in one play |
| Ganhou o Céu | complete a run that flies |
| Chuva de Pipas | fly 8 kites or more in one play |
| Nó Desfeito | move 6 kites that were already up to other lines in one play |
| Sem Cata-vento | win without playing one |
| De Virada | win after holding 20 kites or more |
| Céu Lotado | win at a table of 6 or more |

## What is secret

A hand is sent only to its owner. Everyone else sees how many kites it holds, what gets picked off the varal and what goes up. The lock screen shows counts only, and hands are shown when the match ends.

## Bots

They look at the sky, the varal and their own hand, never at the basket or other hands. A bot that found every move ended a table of seven in three or four rounds, so most of their turns find one move, some find two, and about one in seven looks for moves that take two lines apart. Over 60 matches between bots for each size, with the default options:

| Players | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|
| Turns per player | 35 | 19 | 11 | 10 | 8 | 7 |
| Turns in the match | 69 | 56 | 42 | 51 | 46 | 49 |
| Runs that flew away | 2.1 | 2.3 | 2.2 | 2.5 | 2.6 | 3.2 |

## Mechanics considered

| Mechanic | In? | Why |
|---|---|---|
| Runs and flocks on one shared table | Yes | The heart of the genre |
| Rearranging everyone's sets | Yes | Where the good plays are |
| Wild tiles | Yes | Cata-ventos, heavy to be caught with |
| Numbers up to 13 | Changed | 12: the longest line fits across a phone |
| A first play of 30 points | Changed | 20 by default: a first play comes sooner, and beginners aren't stuck |
| Drawing blind only | Changed | The varal makes a turn without a play a choice too |
| Long runs stay on the table | Changed | They fly away: a reason to go long, and room on a small screen |
| Up to 4 players | Changed | Up to 7, with a third copy of every kite from 5 on |
| Penalty tiles for a wrong play | No | The phone never sends one |
| Several matches for a total score | No | A match is the unit of the hub's history and ranking |
