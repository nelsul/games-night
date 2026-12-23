# Banco Manaux

A property trading game for 2 to 6 people, each on their own phone, set in Manaus. Same genre as the classic property games (a 40-space board, groups of streets, houses and hotels), with its own city, its own river and rules that give players who fall behind a way back in. The board is 3D: plain CSS 3D in phone browsers, so it works in Safari and Chrome, and a richer WebGL board in the app and on computers with WebGL2, or wherever the graphics setting is *caprichados* (see [board3d.md](board3d.md)). Drag to move, pinch to zoom, two fingers to turn.

Every amount is in real reais (the board is written in thousands, `K`, in `api/games/manaux/board.go`): a neighborhood costs R$ 60 mil to R$ 400 mil. The numbers below live in `api/games/manaux/board.go`; the text people read is in `web/src/lib/games/manaux/rules.ts`.

## Setup

- The host picks 12, 20 or 30 rounds (default 20). In a round everyone plays once.
- Everyone picks a different character (Boto, Sauim, Tucano, Onça, Peixe-boi, Boi-bumbá, Arara, Jacaré, Preguiça, Pirarucu, Ariranha, Curupira). On the board the player's photo floats above it.
- Everyone starts with R$ 1,5 milhão (1.5 million reais) on the Encontro das Águas. Who opens the rounds is drawn.
- In a 12-round match everyone after the opener starts with R$ 50 mil more per place in the round's order (`LateBonus`, `ShortRounds`): 1.5, 1.55, 1.6 million… In so short a match whoever opens buys first and keeps the edge (with 6 bots, 20.5% of wins for the first against 12.6% for the last; with the bonus, between 15.6% and 19.4%). Longer matches start equal.

## The board

40 spaces, clockwise from the Encontro das Águas:

- **22 neighborhoods in 8 groups**, priced by how expensive the neighborhood is: Leste (Jorge Teixeira, Zumbi), Norte (Cidade Nova, Santa Etelvina, Monte das Oliveiras), Centro (Educandos, Cachoeirinha, Centro), Oeste (Compensa, São Raimundo, Glória), Centro-Oeste (Planalto, Alvorada, Dom Pedro), Centro-Sul (Parque 10, Aleixo, Vieiralves), Nobre (Chapada, Nossa Sra. das Graças, Tarumã) and Luxo (Ponta Negra, Adrianópolis).
- **4 transports** (Balsa, Recreio, Catraia, Aeroporto), R$ 200 mil each; rent R$ 25 mil/50/100/200 mil for 1–4 owned.
- **2 technology institutes** (Instituto Sídio, Instituto Eldourado), R$ 150 mil each; rent R$ 4 mil per point of the dice, R$ 10 mil with both.
- **6 card spaces**, 2 per deck: Notícia do Porto, Conversa de Feira, Edital de P&D.
- **IPTU**: pay 10% of everything you own, cofrinho included (rounded up to R$ 1 mil, at least R$ 10 mil).
- **Zona Franca**: building costs half until the end of the turn; with no complete group yet, also R$ 100 mil.
- Corners: **Encontro das Águas** (start), **Djalma Batista** (jail), **Banho no Igarapé** (takes the pot), **Pegou o ônibus errado** (go to jail).

## A turn

1. Roll two dice and move. Doubles roll again after the space is resolved; the third double in a row goes to the Djalma Batista.
2. Passing (or landing on) the start pays R$ 200 mil, or R$ 300 mil to someone in the bottom half of the ranking.
3. The space:
   - unowned: buy at its price, or leave it with the bank (nobody buys it now, and whoever lands there next gets the same choice);
   - someone else's: pay the rent (mortgaged spaces charge nothing; the last player pays the leader half, the "aluguel social", and the log says so);
   - a card space: draw a card (see below);
   - the others as described above.
4. Then build, sell constructions, mortgage, pay a mortgage back, trade and play kept cards, and end the turn. While deciding whether to buy a space you may also sell, mortgage or open the cofrinho to raise the money.

**Before rolling: Tigrinho and Cofrinho CDB** (`api/games/manaux/extras.go`)

- **Tigrinho:** once per turn, bet from R$ 10 mil up to 10% of your worth (in steps of R$ 10 mil) on three dice that don't move your pawn. Whenever you win the bet comes back too: three 6s pay +10× the bet, three alike +5×, two alike +70%; all different lose the bet to the bank (not the pot, so the house really wins). A bet wins something 44% of the time and loses about 10% on average. Without the cap, betting all your cash in the last rounds while behind won 46% of 3-player matches (a bot wins 33%); with it, about 40%: a comeback gamble, not a sure strategy.
- **Cofrinho CDB:** deposit from R$ 10 mil before rolling. It grows 2% at the start of each of your turns (a saver who never buys anything won about two thirds of 3–4 player matches at 5% and 42% at 3%, against 33% for a bot; at 2% about 22%). Every deposit locks the whole cofrinho, money already inside included, until the start of your second turn after it. Unlocked, withdraw all or part of it on your turn (before or after rolling, or to pay a debt). Locked, it only opens to pay a debt, and the bank keeps 10% as a fee (bots open it before selling buildings). It counts in your worth and goes to your creditor if you go bankrupt.

**Leaving it with the bank:** there are no auctions. A space the player who lands on it doesn't buy stays with the bank, for sale to whoever lands there next.

**Rent of a neighborhood:** the deed has a rent per level (terreno, puxadinho, casa, sobrado, prédio). With the whole group and no construction, the terreno rent doubles.

**Building:** only on a full group with no mortgaged space, evenly (a space only goes up when the others are at its level), up to 4 levels. Each level costs the group's build price (R$ 50 mil to R$ 200 mil). Selling gives back half of what was paid (constructions bought at half price in the Zona Franca refund half of that), also evenly. Worth counts constructions at what was paid. Build and pay mortgages back only at the start or the end of your own turn.

**Mortgage:** gives half the price; paying it back costs half plus 10%. A group with constructions can't be mortgaged or traded.

**Djalma Batista:** pay R$ 50 mil before rolling, use a Habeas corpus, or try for doubles (3 tries; after the third miss, pay R$ 50 mil and move). Prisoners still collect rent.

## The river and the IPCA

Rounds 1–3 are cheia, 4–6 vazante, and so on. The "Chuva das três da tarde" card flips it.

- **Cheia:** riverside neighborhoods (Educandos, Centro, Compensa, São Raimundo, Tarumã, Ponta Negra) charge half; boats charge double.
- **Vazante:** riverside charges double; boats charge half. The Aeroporto doesn't change.
- **IPCA de Manaus:** every 4 rounds (at the start of rounds 5, 9, 13…), rents, the cards' money and the Lei de Informática go up 25% over what they already were (`InflationEvery`, `InflationStep` in `board.go`). Prices, constructions, the start money and the bail don't change, so rent weighs more as the match goes on.

## Cards

30 cards, 10 per deck, all listed in `board.go` with their text (and in the Cartas panel during a match). Payments to the bank from cards, taxes and fines go to the **Fundo do Igarapé**, which whoever lands on Banho no Igarapé takes. When a card makes others pay you, whoever can't pay pays what they have.

**Lei de Informática:** every time someone draws an Edital de P&D card, the owner of each (unmortgaged) institute gets R$ 50 mil.

**Kept cards** go to the hand and are played on your turn: Catraia expressa (instead of rolling, go to the next transport), Embargo da prefeitura (pick a group where someone else owns a space: no rent there until your next turn; only one embargo at a time), Habeas corpus (out of jail for free), Promoção da Zona Franca (build at half price until the end of the turn).

## Coming back

The ranking is by worth: cash + cofrinho + spaces at price (half if mortgaged) + constructions at cost. The **bottom half** is whoever has at least half of all players (rounded up) strictly richer: only the last with 2 or 3 players, the last two with 4 or 5, the last three with 6. Ties don't count, so nobody is behind at the start of a 20- or 30-round match; in a 12-round one, whoever plays first starts behind and gets the help.

- R$ 300 mil instead of R$ 200 mil at the start.
- On a card space, see two cards and keep one (the other goes to the bottom).
- The Hackathon pays more to whoever is behind, the Incubadora to whoever has no complete group yet; the Mutirão moves R$ 20 mil from everyone to the player with the least cash.
- **Aluguel social:** the last player (alone in last place) pays half rent on a space of the leader (alone in first place).
- The IPTU takes 10% of everything, so it weighs on the rich; the Auditoria and the Reforma da rua charge per complete group and per construction level.
- Strategy: a space nobody bought stays for sale, so you can come back for it with more money; embargo the leader's best group; and trade to close a group.

## Debt, bankruptcy and the end

- Owing more than you have stops the match on you: open the cofrinho, sell, mortgage or trade, then pay. While in debt you only trade to raise money: no money out, some money in, and at least half the price for each unmortgaged space you hand over. Only when all of that can't cover the debt you declare bankruptcy (an embargo you played ends with you): constructions go back at half price, and everything left goes to whoever you owed (or to the pot). You are out and watch.
- One trade offer at a time on the table, from anyone to anyone, at any moment of the match.
- **Someone left:** there is no clock on a turn. When nobody has moved for 60 seconds, the host (only the host) may play for whoever the table waits on (`api/games/manaux/standin.go`, action `cover`; the button shows in the dock only then). It picks the missing characters, turns down an offer nobody answered, or plays the turn the way a bot would, debts included, up to the next roll or card; the rest of that turn needs no new wait. A stand-in never bets, never saves in the cofrinho and never proposes trades. The log says the host did it, and the person just plays on when they come back.
- The match ends after the last round, or when one player is left. The highest worth wins; ties go to more cash.

## Results

When a match ends the hub records it (`api/games/manaux/results.go`) as the end screen shows it: the winner places first and is the only one who wins, then the other survivors by worth, then cash, then seat (an exact tie doesn't share a place; the end screen says how a tie was broken); the bankrupt come after them, whoever went out later first. Each player's score is their worth in reais (0 for the bankrupt). The history line tells how it ended without names, like "Fim das 20 rodadas: vitória com R$ 3,2 mi de patrimônio" or "Último de pé: os outros 3 jogadores faliram até a rodada 14".

A match the host ends with "Terminar agora" doesn't count for the ranking: nobody places or wins it, so the achievements for winning (Quebrou a Banca, Magnata do Amazonas, Virada no Igarapé) aren't earned either; the others still are. Its history line says so, like "O host encerrou na rodada 6 de 20, fora do ranking: líder com R$ 2,4 mi de patrimônio".

## Conquistas

Banco Manaux's own achievements, on top of the hub's (first match, first win, veteran). They are checked when the match ends, from what everyone could see:

- **Quebrou a Banca:** Vença levando todos os outros jogadores à falência.
- **Magnata do Amazonas:** Vença com pelo menos o dobro do patrimônio do segundo colocado.
- **Skyline da Ponta Negra:** Termine a partida com prédio na Ponta Negra e em Adrianópolis.
- **Dono do Porto:** Termine a partida com os quatro transportes: Balsa, Recreio, Catraia e Aeroporto.
- **Poupança de Vó:** Termine a partida com pelo menos R$ 500 mil no Cofrinho CDB.
- **O Tigrinho Pagou:** Tire três 6 no Tigrinho.
- **Virada no Igarapé:** Vença depois de ter começado uma rodada com menos da metade do patrimônio do líder.
- **Preso na Djalma Batista:** Termine a partida ainda preso no trânsito da Djalma Batista.

"Termine" means still in the match at the end (not bankrupt). The Tigrinho prize counts even for someone who goes bankrupt later. `SIM=1 go test ./games/manaux -run TestBotSimulation -v` shows how often bots earn each one.

## Bots

Bots play for groups: they stretch to buy a space that completes one of their groups or blocks someone else's, propose trades that complete their groups (paying, or completing the other side's too), build while keeping a cushion against the rents out there, pay their way out of jail unless staying in pays off late in the match, use kept cards (the embargo against the leader), use the cofrinho and now and then the Tigrinho, and accept a trade when it is worth more to them than it costs. With fewer than 12 rounds to go (always, in a 12-round match) they don't trade for the dear groups (Centro-Oeste and up): closing one then lost them the match far more often than not. They build on a group in one step.
