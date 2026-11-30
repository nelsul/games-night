# Multiverso Clash

A fast collectible card game for two to four people, each on their own phone. Every collection is a closed universe, but all of them share the same rules, so any deck can play against any other.

## A match

- In the full game each person picks a deck of exactly 30 cards (at most 2 copies of a card, 1 of a legendary) and starts with 5 cards in hand. The quick game (the default) is below.
- Energy: the maximum starts at 1 and grows by 1 every turn, up to 10. It refills at the start of your turn, when you also draw a card. A turn lasts 40 seconds.
- **Creatures** have a cost, ATQ and PV, and stay on the table until their PV reach 0. **Actions** have an immediate effect and go to the discard pile. **Reactions** are played face down and go off by themselves when the condition written on them happens.
- In combat a creature attacks a creature of an opponent (both hit each other) or the opponent directly. A creature that just came in can not attack yet, except an **Rápido** one.

## Keywords

- **Escudo**: it has to be attacked before anything else of its owner.
- **Rápido**: it can attack the turn it comes in.
- **Sorteio**: rolls 1D6 and the result decides the effect.
- **Impacto**: if it destroys a creature, the extra damage goes to its owner.

## The die

- **Sorteio** cards roll by themselves.
- **Bet** (once per turn, before an attack): roll 1D6. 4, 5 or 6 gives the creature +2 ATQ in that combat; 1, 2 or 3 takes 1 away.

## Modes (they follow how many people play)

- **Duelo (2 people):** 20 PV, 4 spaces for creatures and 2 for reactions.
- **Arena do Caos (3 or 4 people, all against all):** 25 PV, 3 spaces for creatures and 1 for a reaction. At the start of each round the one with the most PV wears the **crown** (nobody on a tie): whoever damages them directly gets 1 energy for the next turn and draws a card. Knocking a player out gives you 5 PV and a die roll (1-2: draw a card; 3-4: +2 ATQ to your creatures this turn; 5-6: 2 energy).
- A player with an empty deck takes 1 damage when they should draw.

## What the server hides

The server rolls every die and decides everything. A phone only gets its own hand and its own face-down reactions, and how many of each the others have. A reaction only shows up when it goes off.

## Bots

A bot picks a deck at random, plays the most expensive card it can pay, attacks when it wins a fight or can hit a player, and ends its turn.

## Targets, drag and drop, playmats

- Actions that need a target (Raio Laser de Ponteiro, Abdução de Soneca) wait for you to tap an enemy creature; if nobody picks one, or a bot plays it, a fitting creature is chosen at random.
- Cards can be dragged from the hand onto the table to play them, and a ready creature can be dragged onto an enemy creature (or the enemy's side) to attack. Tapping still works.
- Everybody picks a playmat for their own side of the table; the others see it.

## 2 against 2

With exactly four people the host can choose 2 against 2 in the lobby. The pairs are drawn when the match starts and the turns alternate between them. Everybody keeps their own table, hand and 20 PV (3 creature spaces, 1 reaction). You can not attack your partner, and effects that hit "every opponent" skip them. There is no crown. A pair wins when both opponents are knocked out.

## Quick game (the default)

The host can switch between the quick game and the full game in the lobby. The quick game has 20 life, three creature spaces and one reaction space. Each turn you draw a card and play up to **two** cards (no energy, no card costs). Creatures attack the turn they come in. There are no protectors, no impact and no bet, and no crown. The deck has 15 cards, the ready-made deck of the collection, and the deck screen shows the cards one by one with what every part and seal means. A creature with a **shield** (Escudo) has to be attacked before anything else, the player included; there are three shields in each collection. Turns last 40 seconds. A first-time tutorial of three steps explains it.

## Collections and decks

There are two collections, **Gatos Espaciais** (17 cards) and **Cães do Velho Oeste** (16 cards). In the full game a deck has exactly 30 cards, at most 2 copies of a card and 1 of a legendary. Everybody can use the ready-made deck or build their own card by card before the match starts; the server checks it.

Some creatures have a dice ability that is used on its own (the engineer, the poodle). It can be switched off with a button under the table when it would hurt.

## Results

When a match ends the game tells the hub each player's place: the winners are 1st; in a free-for-all the others place by how long they lasted (people knocked out by the same play share a place), and in 2 against 2 the pairs ("Dupla 1" sits in the first and third seats, "Dupla 2" in the second and fourth) place together. If nobody is left standing it is a draw, and the last ones knocked out share 1st place without a win.

## Conquistas

The game's own achievements (the hub adds the ones every game has, like the first win):

- **Saúde de ferro**: Vença com a vida cheia, como no começo da partida (ou mais).
- **Por um fio de bigode**: Vença com exatamente 1 PV.
- **Vitória de carona**: Seja eliminado e vença mesmo assim, com a sua dupla.
- **Como cão e gato**: Vença em dupla com alguém da outra coleção.
- **A lenda vive**: Vença com um lendário seu em campo.
- **Deck autoral**: Vença com um deck que você fez no draft.
- **Seis lendário**: Tire um 6 quando o seu lendário entrar em campo.
- **Caçador de cabeças**: Elimine 2 adversários na mesma partida.

## Still to come

Painted art for both collections (stand-in drawings are used until then), and more collections.
