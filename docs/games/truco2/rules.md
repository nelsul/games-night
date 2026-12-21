# Truco 2

A card game of bets for 2 to 7 people. Everyone starts with five cards; each round, everyone says how many of its turns they will win (their *blefe*), and whoever misses gets one card fewer from then on. Out of cards, out of the game; the last one with cards wins. A match takes about fifteen minutes.

Truco 2 is the Truco-2 group's game ([github.com/Truco-2](https://github.com/Truco-2)): [truco2-api](https://github.com/Truco-2/truco2-api) by Icaro4fonso and [truco2-client](https://github.com/Truco-2/truco2-client) by RonaldKauan and r-fael. This is that game written again for the hub, with **the original's rules and look**; the code is new. The rules come from the original server (`app/src/modules/match/services/match.service.ts`) and live here in `api/games/truco2/engine.go`.

## The cards

Forty cards, numbered 0 to 39, and a higher number beats a lower one.

- **Rank** (the number divided by 4), from the weakest: 4, 5, 6, 7, Q, J, K, A, 2, 3.
- **Suit** (the remainder), which breaks ties between cards of a rank, from the weakest: ouros ♦, espadas ♠, copas ♥, paus ♣.
- Each round turns one card up in the middle of the table, the **vira**. The rank after the vira's is the **manilha** (a four after a three), and the four manilhas beat every other card. Between manilhas the suit decides, so the manilha of paus (the *zap*) is the best card of a round.

## A round

1. A new vira, and everyone still in gets as many cards as they have left to get (five at the start).
2. The round has as many **turns** as its **second biggest hand**: with hands of 5, 3 and 1 it has 3, and whoever holds more cards than that keeps the rest unplayed.
3. **Blefes.** In order, each player bets how many turns they will win, from none to all (never more than their cards). The **last to bet can't make the bets add up to the round's turns**: someone always misses.
4. **Turns.** In order, each player puts one card down; any card, there is no following suit. The strongest card takes the turn, and whoever took it opens the next one. Someone out of cards skips.
5. **The end of the round.** Whoever took exactly the turns they bet stays as they are. Whoever missed, over or under, gets **one card fewer** in every round from then on; at none they are out.

The first round is opened by the first player; each new round, the opening moves one seat on.

## The end

The match ends when fewer than two players have cards. The one left wins. The original says nothing for when the last players lose their last card in the same round; here **they share the win**. Everyone else is placed by how long they lasted.

## The timer

A player has **30 seconds** to bet or play. After that the table does it for them, at random, as the original did: one of the bets allowed, or any card of their hand. The server keeps the deadline; a phone at the table tells it when the time is up (the action `timeout`), and the server checks its own clock.

## In the hub

- **Hands never leave the server** for anyone but their owner (`view.go`): the table sees how many cards each one holds, the bets, the turns taken and the cards played.
- **Bots** can sit at the table (the original had none to play with): a bot bets about as many turns as it has strong cards and plays to take exactly that many (`bots.go`).
- **Ranked**: a match has a winner. Five achievements: Blefe certeiro, Mão cheia, Última carta, Limpa a mesa, Zap.
- **Not brought over** from the original: its own rooms, login and chat (the hub's are used), the 30 seconds of waiting before a match starts, and the fields `littleCorner` and `sky`, which its server never used.

## Look

Truco 2's own look, brought up to date. The original (truco2-api and truco2-client) was run locally and a match played in it to see exactly how it looked; a first pass here reproduced it piece by piece, and the owner then asked for a more modern one: dark, with a better card back, the cards themselves in place of a number, and made for a phone and a desktop alike.

**Kept from the original**

- The round wooden table (the original's own image, `web/static/games/truco2/table.svg`) with everyone around it and the vira in the middle.
- Its orange (`#FE6B01`, `#dc8230`), the spade mark on its orange square (`art/Logo.svelte`, from the original's `Logo.tsx`), "Sala Do Jogo" and the status lines ("Aguardando Apostas de Blefe", "Aguardando Jogada").
- On a phone (up to 800 px wide, the original's breakpoint), the black bar with the mark, "Truco 2" and the round arrow button that opens the menu; on a wide screen, the sidebar (the mark, "Truco 2", "Hi" and the name) and the "Chat Do Jogo" column.
- The white buttons with an orange glow.
- The card faces: white, the rank and the suit small in the top left corner, the suit repeated in the middle as many times as the rank, a pawn, a queen and a king for J, Q and K, one big suit for the ace. The original used the CSS Playing Cards library (Anika Henke, CC BY-SA 3.0) for them; `Card.svelte` gives the same look with its own code, and none of the library's files.

**New here**

- **A dark room on every screen** (the original's phone layout was green felt), with a warm light over the table.
- **A card back of its own:** dark, an orange frame over a lattice, the spade mark in a medallion.
- **A fan of backs for each player**, as many as the cards they hold and facing the middle of the table, where the original wrote a number on one card.
- **Names that always read upright**, on a tag with the person's photo, their bet and the turns they took; the original turned them with the seats. The tag hangs off the fan on the side away from the table, so it never covers the cards played.
- **My hand docked at the bottom**, big enough for a thumb, with the bet buttons right over it; the manilhas in it have an orange edge.
- **Chips** for the timer, the round, the turn and the manilha, and a bar that runs out with the time.
- **What the original didn't show:** who took the turn (the card lights up and the status says it), a round's result, and the end of the match.

**Made for a phone and a desktop**

- The table takes the height that the titles, the seats and my hand leave, so the hand never falls off the screen (checked at 375×547, 390×844 and 1280×800, with tables of five and of seven).
- The cards on the table are sized from the table itself, and a table of six or seven plays smaller ones so they fit round the vira.
- On a wide screen the side seats' tags stand beside their fans; on a phone they slide toward the screen's edge.
- Everything that can be tapped is at least 44 px, and hover styles only exist where there is a mouse.

The menus hold what a match in the hub needs (Como jogar, Chat, Sair), and the chat column opens the hub's chat.
