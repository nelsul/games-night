# CardVerse

A fast collectible card game for two to four people, each on their own phone. Every collection is a closed universe with its own way of playing, but all of them share the same rules, so any deck can play against any other. There is only one way to play: the quick game, about five minutes a match.

## A match

- Everybody has **20 life** (PV). Whoever reaches 0 is out; the last one standing wins. With 4 people the host can play **2 against 2**.
- Each person picks one of the collections and plays its ready-made deck of **15 cards**. You start with 4 cards in hand, draw 1 at the start of each turn and play up to **2 cards** a turn (whoever starts plays only 1 and draws nothing in their first turn). A turn lasts **40 seconds**; when it runs out the turn passes, and everybody is told. A hand holds 10 cards at most.
- There is no energy and no card cost. The cost on a card only matters for the **anti-trunfo** cards (see below).
- **Creatures** (at most 3 on the table) have ATQ and PV, and attack the turn they come in. **Actions** work right away and go to the graveyard. **Reactions** (1 space) are played face down and go off by themselves when the condition written on them happens.
- In combat a creature attacks a creature of an opponent (both hit each other) or the opponent directly.
- A player with an empty deck takes 1 damage when they should draw.

## Keywords

- **Escudo**: it has to be attacked before anything else of its owner, the player included.
- **Sorteio**: rolls 1D6 and the result decides the effect.

Every card also has seals that say when its effect happens: on entering, at the start or the end of the turn, when it is destroyed, or all the time. On a small screen a creature on the table only shows its art, first name, shield, ATQ and PV; hold any card to read it whole.

## Trunfos and anti-trunfos

Legendary cards (1 copy per deck) are the **trunfos**: a high cost (6 or more) and a lot of power. Each collection has an **anti-trunfo** that destroys any creature with cost 6 or more on the spot: Raio Laser de Ponteiro (gatos), Procurado: Vivo ou Banho (cães) and Banana Empanada em Curto-Circuito (macacos).

## Collections: one way of playing each

- **Gatos Espaciais**: pure luck and damage to the whole table. Dice cards, the black hole and the emperor that hits every opponent.
- **Cães do Velho Oeste**: direct duels, brute force and bounties. A price on a creature's head pays 2 cards to whoever destroys it, plus lassos, a noon duel and a stampede.
- **Macacos Cyberpunk** (Sindicato Neon): control and sabotage. *Hackear o Dado* turns an opponent's die into a 1, *Clonagem Holográfica* copies the best creature of the table, *Lêmure Contrabandista* steals a card from a hand, *Apagão na Cidade* silences every enemy creature (they lose their shield and effects) and the banana brings down any trunfo.

## The die

Cards with the **Sorteio** keyword (and a few abilities) roll by themselves. A creature with a dice ability (the engineer, the clandestine server) can be switched off with a button next to your life when it would hurt.

## What the server hides

The server rolls every die and decides everything. A phone only gets its own hand and its own face-down reactions, and how many of each the others have. A reaction only shows up when it goes off.

## The pace

A play is shown in order: the card, the die, the blow, what it did. The server gives each event its time (`Event.Show`, in `api/games/multiverso/pace.go`), and the phones, the pause between bot moves and the clock of the next turn all use it.

## Results

When a match ends the game tells the hub each player's place: the winners are 1st; in a free-for-all the others place by how long they lasted (people knocked out by the same play share a place), and in 2 against 2 the pairs ("Dupla 1" sits in the first and third seats, "Dupla 2" in the second and fourth) place together. If nobody is left standing it is a draw, and the last ones knocked out share 1st place without a win.

## Conquistas

The game's own achievements (the hub adds the ones every game has, like the first win):

- **Saúde de ferro**: Vença com a vida cheia, como no começo da partida (ou mais).
- **Por um fio de bigode**: Vença com exatamente 1 PV.
- **Vitória de carona**: Seja eliminado e vença mesmo assim, com a sua dupla.
- **Como cão e gato**: Vença em dupla com alguém de outra coleção.
- **A lenda vive**: Vença com um lendário seu em campo.
- **Seis lendário**: Tire um 6 quando o seu lendário entrar em campo.
- **Caçador de cabeças**: Elimine 2 adversários na mesma partida.

## Bots

A bot picks a collection at random, plays the best card it can, attacks when it wins a fight or can hit a player, and ends its turn. With more than one opponent it goes for whoever was attacked the least since their last turn, and for the weakest only when it can knock them out.

## Targets, drag and drop, playmats

- Actions that need a target wait for you to tap an enemy creature; if nobody picks one, or a bot plays it, a fitting creature is chosen at random.
- Cards can be dragged from the hand onto the table to play them (dropped on a creature or an opponent, they aim at it), and a ready creature can be dragged onto an enemy creature (or the enemy's side) to attack. Tapping still works.
- Everybody picks a playmat for their own side of the table; the others see it. It can be changed during the match, in the menu.
- The deck screen shows the 15 cards of a deck one by one, with what every part and seal means.
