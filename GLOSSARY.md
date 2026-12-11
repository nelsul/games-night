# Glossary

Terms used in code, issues and PRs. The site shows the Portuguese word in parentheses.

## Hub

- **Handle** (*@*): a person's unique name for being found, 3 to 20 lower-case letters, digits, `.` or `_`. Required before using the site.
- **Friend** (*amigo*): someone who accepted your **friend request** (*pedido de amizade*), or whose request you accepted. Only friends can be invited to rooms.
- **Invite** (*convite*): a friend asking you to join their room. Joining the room accepts it; it disappears once the match starts.
- **Inbox**: your pending friend requests and invites. The site keeps it fresh over your own WebSocket (`/api/me/ws`), which only says "refetch".
- **Hub**: the part of Games Night shared by every game: sign-in, profiles, rooms, the lobby and live updates.
- **Game** (*jogo*): one entry in the catalog, like Backdoor. Has an **id** (its folders, its Postgres schema and the prefix of its PR titles), a name and a minimum and maximum number of players. Each game registers itself (`api/games/all/<id>.go`); the hub never names one.
- **Game page** (*página do jogo*): `/jogos/<id>`, with the synopsis, the **characters** (*personagens*, the game's roles or pieces), the rules (*como jogar*), the **screenshots** (*imagens*) and the **creators** (*criadores*), the GitHub accounts in the game's `info.creators`.
- **Contributors**: everyone who has committed to the repository, from GitHub, shown on the home page.
- **Room** (*sala*): where a group meets to play one game. Identified by its **code**.
- **Code** (*código*): 4 characters from an alphabet without look-alikes (no 0/O, 1/I/L). Unique only among open rooms.
- **Host** (*host*): the person who controls the room (starts the match). The first to join after the host leaves becomes host.
- **Player**: a person in a room. Shown as **online** while they have the room open on some device.
- **Bot** (*bot*): a house player the host adds in the lobby (Ada, Alan, …) to fill seats. The game decides its moves (`games.BotPlayer`) and the hub plays them with a short pause, longer when the game says a move takes a while to show (`games.BotPacer`). Not every game has bots.
- **Lobby**: a room's state before a match starts (*quem está na sala?*).
- **Lobby options**: the host's settings for the game, shown in the lobby and kept as JSON on the room; the game validates them.
- **Room status**: `lobby` → `playing` → `finished`; `closed` when everyone left.
- **Match** (*partida*): one play-through of a game inside a room.
- **Room chat** (*chat da sala*): messages everyone in the room sees, in the lobby and during matches (`room_messages`).
- **Snapshot**: the full state sent over the WebSocket. Clients never merge diffs.
- **View**: the part of a match one player may see, built by the game for each player (`View`). Hidden information never leaves the server.
- **Announcement**: a full-screen moment during a match (*Vez de Ana*, *A onça pegou Bruno!*), shared by every game. It stays on screen at least 5 seconds; a double tap skips it.
- **Feedback** (*feedback*): a message someone sends from the site, of one of three kinds: **feedback**, **bug** or **game idea** (*ideia de jogo*). Sent with the person's name or **anonymously** (*anônimo*); anonymous feedback stores no user at all. Only admins read it.
- **Admin**: a person with `users.is_admin`. For now admins can only see feedback, mark it **done** (*concluído*) or delete it. The first admin is @nelsul (migration `007_feedback.sql`).

## Secret Santa

A hub feature, not a game: friends draw names to swap gifts (`/amigo-oculto`, tables `secret_santa*`).

- **Secret Santa** (*amigo oculto*): a group of members who swap gifts on the **exchange date**. In code, one group is a `secret_santa`.
- **Organizer** (*quem organiza*): the person who created it. Runs the draw, edits the details, removes members and can delete it. Can't leave.
- **Member** (*participante*): someone in the group. Members invite their own friends; an **invite** (*convite*) shows up in the invitee's inbox until they join or decline.
- **Exchange date** (*dia da troca*): the day the gifts are given, a date in Brasília time (`America/Sao_Paulo`). The exchange is **open** from that day on.
- **Suggested value** (*valor sugerido*): an optional price for the gifts, in whole reais.
- **Wish list** (*lista de desejos*): a short text each member writes (ideas, sizes). Every member sees every wish list.
- **Draw** (*sorteio*): the organizer's button, with at least 3 members. It arranges everyone in one shuffled circle, each giving to the next, so nobody draws themselves. After it nobody joins or leaves; the organizer can **undo** it (*desfazer*) until the exchange date.
- **Giftee** (*quem você tirou*, `giftee_id`): the member someone gives a gift to. Only the giver sees it, not even the organizer, until the organizer reveals the pairs on the exchange day.
- **Reveal** (*revelação*, `reveal_step`): the organizer's live, step-by-step showing of the pairs on the exchange day, following the draw's circle from the organizer. In each person's **turn** (*vez*) they give hints about whom they drew while the others guess, then the organizer shows the pair and the person revealed goes next. Everyone in the group follows it live on their own phone. A pair once shown stays shown to every member (`reveal_max`, the furthest step reached, never goes down), so the organizer can't see the pairs alone: they can only go back one step after a mis-tap (never from the end, and the pair stays in the list), and once the reveal has started the exchange date can't move past today. When it ends everyone sees who drew whom (*quem tirou quem*), for good. Undoing the draw, or drawing again, starts it over.
- **Exchange album**: the album at [Albums](https://github.com/nelsul/albums) where members send photos and videos of the exchange, a Christmas album (kind `christmas`, with its own look there). The draw creates it (owned by the organizer) and invites every member; only members see it.

## Backdoor

- **Cudia**: the made-up software company the players work for. **Samgung**: its made-up client.
- **Devs** (*Time Devs*): the majority team. Wins by delivering 3 sprints, unless the Social Engineer then finds the Security Analyst.
- **Hackers** (*Time Hackers*): the hidden minority, about 40% of the table (2 with 5–6 players, 3 with 7–9, 4 with 10–11, 5 with 12–13, 6 with 14–15, 7 with 16). They know each other (except the Freelancer). Win with 3 rollbacks, 5 failed meetings in a row, or the Social Engineer's correct guess.
- **Badge** (*crachá*): a player's secret role card.
- **Roles**, always in play: **Dev**; **Security Analyst** (*Analista de Segurança*, a dev who sees the hackers except the Zero-day); **Hacker**; **Social Engineer** (*Engenharia Social*, a hacker who gets one last guess at the Security Analyst if the devs ship 3 sprints).
- **Optional roles** (host options): **Product Owner** (a dev who sees the Security Analyst, and the Deepfake as a second candidate when it's in play); **Zero-day** (a hacker the Security Analyst can't see, 7+ players); **Deepfake** (a hacker the Product Owner sees as a possible Security Analyst; only with the Product Owner); **Freelancer** (a hacker who doesn't know the other hackers and whom they don't know, 7+ players). Special hackers replace regular ones, and every role that is on is always dealt: a match only starts when the table has a hacker seat for each hacker role that is on (the Social Engineer always takes one).
- **Sprint**: one of up to 5 rounds. Ends **Deploy** or **Rollback**. With 7+ players, sprint 4 needs 2 backdoors to roll back; with 13+, sprint 5 too.
- **Scrum Master**: the player proposing the squad this round. Rotates around the table.
- **Squad**: the players the Scrum Master proposes for a sprint, shown as a pull request.
- **Discussion timer**: optional advisory countdown while the Scrum Master builds the squad.
- **Review**: everyone's open vote on the squad: **approve** (*Approve*/LGTM) or **request changes**.
- **Failed meeting** (*reunião sem decisão*): a squad that was not approved. Five in a row and the hackers win.
- **Push**: each squad member's secret choice: a clean `git push`, or (hackers only) `git push --backdoor`. One backdoor rolls the sprint back.
- **Reveal** (*conferir os commits*): after the pushes, the Scrum Master opens the sprint's commits one at a time, shuffled, so the table sees each clean push or backdoor but never who made it. The sprint is recorded when the Scrum Master closes it.
- **Match** data lives in the game's own Postgres schema (`backdoor.matches`, `backdoor.actions`), never in the hub's tables.
- **Post-mortem**: the end screen that reveals every badge.

## Banco Manaux

- **Board** (*tabuleiro*): 40 **spaces** (*casas*) around Manaus, shown in 3D. Data that never changes (board, cards, numbers) ships with the web code (`static.json`), kept in sync by a test.
- **Character** (*personagem*): the pawn each player picks at the start, one of 12 animals and folklore figures of the region (phase `pick`).
- **Neighborhood** (*bairro*, `prop`): a space to buy and build on. 22 in 8 **groups** (*grupos*, Leste to Luxo). Owning a whole group doubles its rent and allows building.
- **Riverside** (*beira-rio*): a neighborhood by the river, whose rent follows the river.
- **Levels** (*níveis*): what is built on a neighborhood: terreno, **puxadinho**, **casa**, **sobrado** and **prédio**. Built evenly across the group.
- **Boats** (*barcos*, `boat`): Balsa, Recreio, Catraia and Aeroporto. Rent grows with how many one person owns.
- **Institutes** (*institutos*, `inst`): Instituto Sídio and Instituto Eldourado. Rent is the dice times 4 or 10, and they pay out when someone draws an Edital de P&D.
- **River** (*rio*): turns every three rounds between **cheia** (high: riverside rents halve, boats double) and **vazante** (low: the other way round).
- **IPCA** (*IPCA de Manaus*): every four rounds (from round 5), rents, the cards' money and the Lei de Informática go up 25% over what they already were. Prices, constructions, the start money and the bail don't change.
- **Corners**: **Encontro das Águas** (start, paid when you pass), **Djalma Batista** (jail, stuck in traffic), **Banho no Igarapé** (takes the pot) and **Pegou o ônibus errado** (go to the Djalma Batista).
- **Pot** (*Fundo do Igarapé*): taxes and fines collect here for whoever lands on the Banho no Igarapé.
- **IPTU**: pay 10% of everything you own. **Zona Franca**: build at half price this turn.
- **Decks** (*cartas*): **Notícia do Porto**, **Conversa de Feira** and **Edital de P&D**. **Kept cards** (*cartas guardadas*: Catraia, Embargo, Habeas corpus, Promoção) stay in hand until played.
- **Worth** (*patrimônio*): cash, cofrinho, spaces and buildings. The highest worth after the last round wins.
- **Behind** (*atrás no ranking*): in the bottom half of the ranking (ties don't count). Gets more at the Encontro das Águas and picks one of two cards (phase `card`).
- **Social rent** (*aluguel social*): the last player pays half rent to the leader.
- **Leave with the bank** (*não comprar*): a space for sale that the player who lands on it doesn't buy stays with the bank for whoever lands there next. There are no auctions.
- **Mortgage** (*hipoteca*), **trade** (*troca*), **debt** (*dívida*, phase `debt`) and **bankruptcy** (*falência*): raising money, swapping spaces and money, owing more than you have, and leaving the match when you can't pay. Bankruptcy is refused while the debt can still be paid.
- **Embargo** (*Embargo da prefeitura*): a kept card that picks another player's group: nobody pays rent there until the card's owner plays again. One at a time.
- **Tigrinho**: before rolling, a bet of up to 10% of your worth on three dice that don't move the pawn. Once per turn.
- **Cofrinho** (*Cofrinho CDB*): savings that grow 2% at the start of each of your turns. Every deposit locks it for two of your turns; locked, it only opens to pay a debt, with a 10% fee.

## Crazy Capybaras

- **Deck** (*monte*): where everyone draws at the end of their turn. **Hand** (*mão*): your cards.
- **Jaguar** (*Onça*, `jaguar`): draw it without a Dive and you're out. The deck has one fewer than the players.
- **Dive** (*Mergulho*, `dive`): saves you from a Jaguar; you then hide it back in the deck wherever you like (phase `defuse`).
- **Nope** (*Nem Vem*, `nope`): cancels the card just played, even off your turn, within the **reaction window** (3 seconds, renewed by each Nem Vem). Nem Vem cancels Nem Vem.
- **Action cards**: **Current** (*Correnteza*, end without drawing, the next player takes two turns), **Nap** (*Soneca*, end one turn without drawing), **Peek** (*Binóculo*, see the top 3), **Swirl** (*Redemoinho*, shuffle the deck) and **Cuddle** (*Cafuné*, someone gives you a card of their choice, phase `favor`).
- **Capybaras** (*capivaras*: orange, shades, dj, spa, surf): do nothing alone. A **pair** steals a random card; a **trio** asks for any card.
- **Out** (*virou janta*): caught by a jaguar. Keeps watching with every hand open. The last capybara standing wins.

## Escala

- **Theme** (*tema*): the round's scale, like "tamanho de animais", from 1 (the smallest end) to 100. The table can vote to **swap** it (*trocar o tema*) a few times a round.
- **Number** (*número*): each person's secret number from 1 to 100 for the round.
- **Clue** (*dica*): a few words that place your number on the theme, without saying it (phase `clues`).
- **Line** (*fila*): the table orders the cards from lowest to highest (phase `order`), then they turn over (phase `reveal`).
- **Score** (*pontos do time*): rounds the table sorted right. Cooperative: nobody loses.

## Fofoca

- **Groups** (*turmas*): the **Turma do 301** and the **Turma do 302**, drawn at random.
- **Fonte**: one per group. Sees who lives behind every window and gives the **gossip** (*fofoca*): one word and a number (phase `clue`).
- **Neighbors** (*vizinhos*): the rest of the group, who open windows (phase `guess`), up to the number plus one.
- **Windows** (*janelas*): the 25 words on the building's front. Behind each one lives a neighbor of one group, **nobody** (*ninguém em casa*, ends the turn) or the **síndico** (the group that opens it loses on the spot).
- The group that finds all its neighbors first wins. No bots: giving clues needs people.

## Língua Presa

- **Teams** (*times*): two teams, pairs or trios, the host's choice, drawn when the match starts.
- **Narrator** (*narrador*): the person giving clues out loud this turn. Rotates inside the team, 1 or 2 laps.
- **Card** (*carta*): a word and its five **forbidden words** (*proibidas*). Only the narrator and the other teams see it.
- **Hit** (*acertou*, +1), **skip** (*pular*, up to 3 per turn) and **buzz** (*Proibida!*, the other teams' button when they hear a forbidden word: −1 and the card is dropped, then the buzzer rests 5 seconds).
- **Turn** (*vez*): the narrator's clock (45, 60 or 90 seconds), then a **summary** of the cards played.

## Multiverso Clash

- **Collection** (*coleção*): a universe of cards, like **Gatos Espaciais** or **Cães do Velho Oeste**. Every collection plays by the same rules.
- **Deck**: the cards a person plays with: ready-made, built card by card, or (quick game) a **draft**, taking one of three cards eight times.
- **Creatures** (*criaturas*) have ATQ and PV and stay on the table; **actions** (*ações*) work at once; **reactions** (*reações*) are played face down and go off by themselves.
- **Keywords**: **Escudo** (must be attacked first), **Rápido** (attacks the turn it comes in), **Sorteio** (rolls 1D6 for the effect), **Impacto** (extra damage goes through to the owner).
- **Bet** (*aposta*): once per turn before an attack, roll 1D6 for +2 or −1 ATQ (full game).
- **Quick game** (*Rápido*, the default) and **full game** (*Completo*, with energy, the bet and built decks). Modes by table size: **Duelo** (2), **Arena do Caos** (3–4, all against all, with a **crown** for whoever has the most PV) and **2 contra 2** (4, the host's choice).
- **Playmat** (*Tapete*): the look of each person's side of the table.
