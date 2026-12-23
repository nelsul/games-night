# Truco 2

A card game of bets for 2 to 7 people. Everyone starts with five cards; each round, everyone says how many of its turns they will win (their *blefe*), and whoever misses gets one card fewer from then on. Out of cards, out of the game; the last one with cards wins. A match takes from about 5 minutes with two people to about 50 with seven.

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

A player has **30 seconds** to bet or play. After that the table does it for them, at random, as the original did: one of the bets allowed, or any card of their hand. If they had a card picked, or only one left, their own phone plays that one instead (and asks the table to play if the server refuses it). The 30 seconds start once the screens are done showing the last action (`ShowTime` in `game.go`), so the end of a turn, a round's result and the new cards don't eat into them. The server keeps the deadline; a phone at the table tells it when the time is up (the action `timeout`), and the server checks its own clock.

## In the hub

- **Hands never leave the server** for anyone but their owner (`view.go`): the table sees how many cards each one holds, the bets, the turns taken and the cards played.
- **Bots** can sit at the table (the original had none to play with): a bot bets as many turns as its cards should take, adding up how likely each is to beat a card it hasn't seen from every rival, and plays to take exactly that many (`bots.go`).
- **Ranked**: a match has a winner. Five achievements: Blefe certeiro, Mão cheia, Última carta, Limpa a mesa, Zap.
- **Not brought over** from the original: its own rooms, login and chat (the hub's are used), the 30 seconds of waiting before a match starts, and the fields `littleCorner` and `sky`, which its server never used.

## Look

Truco 2's own look, brought up to date. The original (truco2-api and truco2-client) was run locally and a match played in it to see exactly how it looked; a first pass here reproduced it piece by piece, and the owner then asked for a more modern one: dark, with a better card back, the cards themselves in place of a number, and made for a phone and a desktop alike. A second pass kept those colors and that art and laid the screen out again around what a player keeps asking: whose turn it is, what beats what, and how everyone's blefe is going.

**Kept from the original**

- The round wooden table (the original's own image, `web/static/games/truco2/table.svg`) with everyone around it and the vira in the middle.
- Its orange (`#FE6B01`, `#dc8230`), the spade mark on its orange square (`art/Logo.svelte`, from the original's `Logo.tsx`) and, on a wide screen, "Sala Do Jogo".
- On a phone (up to 900 px wide, the hub's breakpoint), the black bar with the mark and "Truco 2"; on a wide screen, the sidebar (the mark, "Truco 2", a greeting with the name and the menu).
- The white buttons with an orange glow.
- The card faces: white, the rank and the suit small in the top left corner, the suit repeated in the middle as many times as the rank, a pawn, a queen and a king for J, Q and K, one big suit for the ace. The original used the CSS Playing Cards library (Anika Henke, CC BY-SA 3.0) for them; `Card.svelte` gives the same look with its own code, and none of the library's files.

**New here**

- **A dark room on every screen** (the original's phone layout was green felt), with a warm light over the table.
- **A card back of its own:** dark, an orange frame over a lattice, the spade mark in a medallion.
- **A fan of backs for each player**, as many as the cards they hold and facing the middle of the table, where the original wrote a number on one card.
- **One strip for the round:** the time left, the round, the turn, the turns everyone said against the turns there are, and the manilha, with the time running out along its edge. It takes the place of the original's "Timer", "Rodada" and "Turno" lines.
- **A status line that says whose move it is** ("Vez de Bia", "Seu blefe: quantos turnos você vence?"), and what just happened (who took the turn, whose time ran out, an action the server refused).
- **Names that always read upright**, on a tag with the person's photo and their score as *turns won / turns said* (`1/2`): green while they are exactly on their blefe, red once they can't make it any more. My own tag sits at my seat, the bottom of the table. The timer runs round the photo of whoever the table waits on. A tag hangs off its fan on the side away from the table and never leaves the screen or covers the cards played.
- **What a match needs, one tap away** on the phone's bar (Como jogar, Força das cartas, Música, Chat, Sair), where the original had a round arrow that opened a menu. Five buttons leave no room for the name on most phones, so there the mark stands alone.
- **Força das cartas**, for whoever doesn't know the order: the ranks from the weakest to the strongest as a row of small cards, with the round's vira named and its manilha moved to the end, and the four suits in their order.
- **My hand as a fan under the thumb**, sorted from the weakest card to the strongest of the round, the manilhas marked. **A tap picks a card and a second tap (or the button) plays it**, so a slip of the thumb doesn't cost a card; the last card of a hand needs no picking.
- **The bets as a row of buttons** right over the hand. The one the last player may not make is there, struck out, and a tap on it says why.
- **What the original didn't show:** the card taking the turn so far (it glows), who took the turn, a round's result (mine first, then everyone's score and who lost a card) and the end of the match, by place.
- **A score column on a wide screen** (from 1180 px), in place of the original's chat column: every player with the cards they still get each round, out of five, and their score. The hub's chat opens from the sidebar, and the column gives it the room.

- **The poster** the hub shows (`KeyArt.svelte`): the table from above, a hand of the original's cards in its middle and the other players' backs round it. Its bottom fades out, because the hub writes the game's name there; the first poster had cards and backs under the name.

**Movement**

- **A new round is dealt:** the cards go out from the middle of the table to every fan and to my hand, then the vira turns over and the manilha lights up in the strip. A card played travels from my hand, or from its player's fan, to the table; the turn's cards go to whoever took it, and their score jumps. With reduced motion asked for, everything is just there.
- The times are the same on the screen (`showTimes` in `types.ts`) and on the server (`ShowTime` in `game.go`): a turn's end 1.8 s, a round's result 2.6 s plus a quarter of a second for each player over four, a deal 1 s.
- **My turn calls me** with a sound and a vibration, and again in its last five seconds, so it is noticed with the chat open over the table.

**Made for a phone and a desktop**

- The table takes the height that the strip, the status, the seats and my hand leave, so the hand never falls off the screen (checked at 375×547, 390×844, 960×700, 1280×800 and 1440×900, with tables of three, five and seven).
- The cards on the table are sized from the table itself, and a table of six or seven plays smaller ones so they fit round the vira. Under about 50 px wide a card shows only its rank and suit, large. On a phone such a table also shows names without photos, to keep every tag on the screen.
- Everything that can be tapped is at least 44 px, and hover styles only exist where there is a mouse.

The menus hold what a match in the hub needs (Como jogar, Força das cartas, Música, Chat, Sair), and Chat opens the hub's chat.

## Music

The original had none. Here a match has the music of a Brazilian boteco: a small roda de samba at the back of the bar. It is all original and made live with Web Audio (`web/src/lib/games/truco2/music/`), with no audio files: `engine.ts` is the band (cavaquinho, violão and its seven-string bass, bandolim, flute, surdo, pandeiro, tamborim, ganzá and the table's claps) and `pieces.ts` the two pieces it plays.

- **Samba da Mesa**, while the match runs: a samba in G, A A B A, 32 bars. The first time round the batucada comes in by ear and the roda plays the first A alone; after that the bandolim and the flute take turns with the tune, and the last A has both, with the table clapping along.
- **Saideira**, once the match is over: the last one before closing, slow, a violão and a flute.

Each phone plays its own, under the game's sounds. It starts on (from the first tap, as phones ask), the Música button turns it off on that phone (kept in `localStorage`), and it stays off while the hub's sounds are off; asking for music then turns those on. In the background it pauses.

