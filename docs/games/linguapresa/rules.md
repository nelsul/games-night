# Língua Presa

A team word game for 4 to 16 people, each on their own phone, in the same room (people talk out loud).

## Teams

The host picks in the lobby how the table splits, and the teams are drawn when the match starts:

- **Two teams**: any number of people from 4 to 16.
- **Pairs**: an even number (4 to 16).
- **Trios**: 6, 9, 12 or 15 people.

## A turn

- Teams take turns. Inside a team the narrator rotates, for 1 or 2 laps (the host's choice). Every team gets the same number of turns: with equal teams everyone narrates once per lap, and with an odd number of people in two teams someone on the smaller team narrates more often (the lobby says so).
- The narrator sees a **word** and **five forbidden words**, and makes their team say the word out loud without saying any forbidden word, the word itself or a piece of it (no *leite* for *doce de leite*). The table judges that. The team never sees the card.
- The clock is the server's (45, 60 or 90 seconds, the host's choice).
- The narrator gets 10 seconds to read the first card before the clock starts, and can end the turn early (**Encerrar turno**, two taps).
- Narrator: **Acertou** (+1 point for the team) or **Pular** (up to 3 skips per turn, no cost).
- The other teams see the card too. If they hear a forbidden word they tap **Proibida!**: the card is dropped and the team loses 1 point. The buzzer then rests 5 seconds, so a table tapping at once costs one point.
- When the turn ends everyone sees its cards, then someone taps to move on. The card still in play is shown too, worth nothing: **Tempo** when the clock ran out, **Encerrou** when the narrator ended the turn.
- If the narrator doesn't start the turn within 60 seconds (their phone died, say), the room's host can skip it (`skip_turn`): the next team plays, and nobody loses points.

The host can fix a team's score, one point at a time, until the match ends (a mis-tap, say).

The team with the most points at the end wins; ties are shared.

## What the server hides

The card on the table is only sent to the narrator and to the teams that are not playing. Between turns nobody has a card. A late tap on an old card is refused (each card has a number). The card left in play is only shown once the turn is over.

## Bots

A bot can narrate: it starts its turn, skips a few cards and ends it. It never scores, since nobody is guessing, so a bot's turn is really a pause for its team. It usually ends within the reading time, before **Proibida!** opens; if it goes on longer, people can tap it on the bot's cards. Bots never buzz and never move the table to the next turn.

## Conquistas

The game's own achievements (`api/games/linguapresa/results.go`), on top of the ones every game gets from the hub. They come from the end of the match and its action log; bots don't earn them.

- **Metralhadora de dicas**: Como narrador, faça seu time acertar 8 palavras ou mais num só turno.
- **Ficha limpa**: Como narrador, faça 5 acertos ou mais na partida sem levar nenhum "Proibida!".
- **Dedo-duro**: Aperte "Proibida!" 3 vezes ou mais numa partida.
- **Travou a língua**: Narre um turno inteiro sem nenhum acerto.
- **Lavada**: Vença com 5 pontos ou mais de vantagem sobre o segundo colocado.
- **Por um fio**: Vença com só 1 ponto de vantagem.
- **Virada**: Vença depois de estar 3 pontos ou mais atrás no fim de um turno.
- **No vermelho**: Termine a partida com o placar do seu time abaixo de zero.

A match where every team ties has no winner: everyone shares first place, and nobody wins.
