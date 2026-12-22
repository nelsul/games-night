# Glossary

Terms used in code, issues and PRs. The site shows the Portuguese word in parentheses.

## Hub

- **Handle** (*@*): a person's unique name for being found, 3 to 20 lower-case letters, digits, `.` or `_`. Required before using the site. The welcome page (*bem-vindo*) suggests a free one made from the name (`ana.souza`, `anasouza`, `ana`, then a number) until the person types their own.
- **Friend** (*amigo*): someone who accepted your **friend request** (*pedido de amizade*), or whose request you accepted. Only friends can be invited to rooms.
- **Current room** (*sua sala*): the one open room (lobby, match being played or just finished) a person is in. Everyone is in one room at a time; bots, shared by every room, are the exception. Creating or joining another room asks first (*Sair e entrar*) and leaves the current one on the way, as leaving would: the next person to have joined becomes host, and a room with only bots left closes. People who were in several rooms before the rule keep them until they leave each one.
- **Host** (*host*): whoever runs a room: its options, starting and ending matches. It starts as the person who created it. A host with no connection to the room for a minute is **stood in for**: the next person to have joined who is connected hosts meanwhile, and the role goes back when the host does (`api/host.go`). A bot never hosts. A host who leaves the room is replaced for good.
- **Stale match** (*partida parada*): a match nobody has made a move in (a player or a bot) for an hour, by the room's `updated_at`. A match being played can't be left until the host ends it, except a stale one: leaving it, directly or by switching rooms, ends it for everyone first, as the host's stop would, and the room goes back to the lobby.
- **Invite** (*convite*): a friend asking you to join their room. Joining the room accepts it; it disappears once the match starts.
- **Invite link** (*link de convite*, `/convite/<token>`): what a member shares outside the site to bring anyone into a room, a Secret Santa group or a retrospective, friends or not, with an account or not. Each member has one per room, group or retrospective (`invite_links`). Opening it shows, without logging in, who invited you to what; someone without an account goes through sign-up and lands straight in the room or group. A room link points at the room, not its code (codes are reused): while a match is on or the room is full the invite page **waits** and checks again, and it ends when the room closes. A group link works until the draw, only while whoever shared it is still in the group, and never brings back someone the organizer removed (a new invite does). A retrospective's link works the same way while the retrospective is open. A signed-in person taps to join; only a sign-up started from the invite on the same phone, by the same e-mail, joins by itself.
- **Next page**: where someone goes after signing in: `?next=`, and also kept on the phone so closing the browser to read the login code loses nothing. Only places someone is headed are kept: the invite they chose to sign up from (a day) or a room address (an hour), the newest winning over the other. They also win over a tab page the site was merely reopened on (`/`, `/salas`…), never over a deeper `?next=`. The e-mail a code went to is kept for the code's 10 minutes.
- **Match history** (*histórico de partidas*, `matches`): the matches someone played that ended, each with every player's result as the game tells it; one the host stopped early shows as *encerrada antes do fim* and never counts for a ranking.
- **Ranking** (*ranking*): a game's players ordered by wins in its ranked matches (ones with winners and losers), then win rate; of everyone or of you and your friends. Bots never count.
- **Achievement** (*conquista*): a goal earned when a match ends, general (*Geral*) or a game's own. Matches with bots never count for one. Shown once as a toast, then listed on `/conquistas`.
- **Statistics** (*estatísticas*, `/admin/estatisticas`): the admins' page of counts (`api/stats.go`). Each count comes in four **windows**: the last 24 hours, 7 days, 30 days, and since the start. A room, a Secret Santa group or a retrospective is counted by when it was created (one deleted since isn't counted any more; rooms are closed, not deleted), a match by when it started, and a person **used** the site in a window if they made any signed-in request in it (`users.last_seen_at`, written at most every 5 minutes). **Online** is people with a socket open right now. Bots never count, and nobody is named.
- **Maintenance** (*manutenção*): a game an admin took off the table for a while (`/admin/jogos`). It stays listed with its page, but nobody can create a room for it or start a match of it; matches already being played finish.
- **Job** (*trabalho*): slow work a game hands the hub, like a call to a language model (`games.Worker`). The hub runs it outside any transaction, gives the result back to the game and updates the screens. One job at a time per room.

## Apps

- **App** (*app*): Games Night for iOS and Android (`mobile/`), a native shell that opens the site itself. The site checks whether it runs inside the app (`isApp()`) and only then uses the native side.
- **Push** (*notificação*): a message to a phone that isn't looking. A phone registers its **device** token (`devices`); a token belongs to whoever registered it last. Invites, friend requests, the Secret Santa draw, a retrospective's voting and reveal, a match starting and Cotinha's notifications go through a queue (`push_queue`), so a restart loses none. iPhones get them through APNs; Android phones through FCM, once Firebase is set up.
- **Your turn** (*sua vez*): the push someone gets when a match waits on them and they've had no socket open on the room for 20 seconds. One per turn (`push_turns`).
- **Glance** (`games.Glancer`): a game's lock-screen summary of a match: title, status, who the table waits on, a few rows, progress and a timer. Only what the whole table may see. Games without one show "Partida em andamento".
- **Live view**: the match on the lock screen. On iOS a **Live Activity** (Dynamic Island too) that the server updates by push (`live_activities`); on Android a **live notification**, updated while the app runs.
- **Start token** (`devices.live_start`): an iPhone's token that lets the server start a match's Live Activity by push when the match begins (*push-to-start*). That activity reports its own token with a **start key** (`live_starts`) that came inside it, good while its match runs, since iOS may wake the app for it with no session.
- **Cotinha tab** (*aba Cotinha*): the tab (site and app) with a short view of the person's Cotinha (cotinha.nelsul.com, same login). The hub asks Cotinha's API as the person (`GET /api/cotinha`, `COTINHA_URL`); the full Cotinha opens in a new tab, or over the app in the system browser. Cotinha's own notifications reach the apps through the hub (`POST /internal/cotinha/push`, Android channel `cotinha`), and tapping one opens that page of the full Cotinha.
- **Native game**: a game whose match the app draws itself instead of the web view (Metal on iOS), for what a page can't draw well: thousands of figures in 3D. Its room, its page, its results and what the server checks are the site's, as for any game; in a browser or an app without it, its match screen says where it runs. Its native code lives in `mobile/ios/App/App/Games/<id>/`, part of the game.
- **Stage**: a native game's full-screen match screen in the app. The game's web code opens it (`playNative`), it reports while it is open (`nativeGameEvent`) and answers when it closes.
- **Shortcuts** (*atalhos*): "Minha partida", "Entrar com código" and "Amigo oculto", from Siri, Spotlight, the Action button, the iOS control and the Android icon's long-press menu. They open the site's own pages.
- **Widgets**: "Amigo oculto" (days left to the next exchange) and "Partida" (your match, and whether it's your turn), fed by `GET /api/me/widget`.
- **Graphics** (*gráficos*): the profile setting *automático*, *leves* or *caprichados*. A game may offer a richer version (Banco Manaux's 3D board) when it is *caprichados*, or *automático* in the app or on a desktop with WebGL2.

## Secret Santa

A hub feature, not a game: friends draw names to swap gifts (`/amigo-oculto`, tables `secret_santa*`).

- **Secret Santa** (*amigo oculto*): a group of members who swap gifts on the **exchange date**. In code, one group is a `secret_santa`.
- **Organizer** (*quem organiza*): the person who created it. Runs the draw, edits the details, removes members and can delete it. Can't leave.
- **Member** (*participante*): someone in the group. Members invite their own friends; an **invite** (*convite*) shows up in the invitee's inbox until they join or decline. Members can also share their **invite link**, which needs no friendship.
- **Exchange date** (*dia da troca*): the day the gifts are given, a date in Brasília time (`America/Sao_Paulo`). The exchange is **open** from that day on.
- **Suggested value** (*valor sugerido*): an optional price for the gifts, in whole reais.
- **Wish list** (*lista de desejos*): a short text each member writes (ideas, sizes). Every member sees every wish list.
- **Draw** (*sorteio*): the organizer's button, with at least 3 members. It arranges everyone in one shuffled circle, each giving to the next, so nobody draws themselves. After it nobody joins or leaves; the organizer can **undo** it (*desfazer*) until the exchange date.
- **Giftee** (*quem você tirou*, `giftee_id`): the member someone gives a gift to. Only the giver sees it, not even the organizer, until the organizer reveals the pairs on the exchange day.
- **Reveal** (*revelação*, `reveal_step`): the organizer's live, step-by-step showing of the pairs on the exchange day, following the draw's circle from the organizer. In each person's **turn** (*vez*) they give hints about whom they drew while the others guess, then the organizer shows the pair and the person revealed goes next. Everyone in the group follows it live on their own phone. A pair once shown stays shown to every member (`reveal_max`, the furthest step reached, never goes down), so the organizer can't see the pairs alone: they can only go back one step after a mis-tap (never from the end, and the pair stays in the list), and once the reveal has started the exchange date can't move past today. When it ends everyone sees who drew whom (*quem tirou quem*), for good. Undoing the draw, or drawing again, starts it over.
- **Exchange album**: the album at [Albums](https://github.com/nelsul/albums) where members send photos and videos of the exchange, a Christmas album (kind `christmas`, with its own look there). The draw creates it (owned by the organizer) and invites every member; only members see it.


## Retrospective

A hub feature, not a game and not a room: friends hand out awards to each other (`/retrospectivas`, tables `retro*`, `/api/retrospectives`).

- **Retrospective** (*retrospectiva*, in the UI also *sala*): a group of members, their awards and their votes. In code, one is a `retro`. It goes through three phases (`status`), and never back from the last: **open**, **voting**, **reveal**. It is **done** (*encerrada*) once the reveal showed every award; done is worked out, never stored.
- **Host** (*host*): the person who created it. Closes and reopens it, starts and runs the reveal, deletes any award, removes members, renames and deletes it. Can't leave.
- **Member** (*participante*): someone in it. Members invite their own friends (an **invite** waits in the invitee's inbox) or share their **invite link**, while it is open. Nobody joins, leaves or is removed after it closes.
- **Award** (*prêmio*, `retro_awards`): a title ("Quem mais dorme") any member adds while the retrospective is open. Whoever added it can delete it; the host can delete any. No two awards of a retrospective have the same title.
- **Close** (*fechar a sala*): the host's button, with at least 2 members and 1 award. It settles the members and the awards and opens the **voting**. Until the reveal starts the host can **reopen** it (*reabrir*): the votes given stay.
- **Vote** (*voto*, `retro_votes`): during the voting each member picks, in each award, one member, themselves included; they can change it or take it back until the reveal starts. Votes are **secret**: a vote is only ever sent to its own voter. Of the others, a member only sees who has **voted** in every award (*votou*).
- **Reveal** (*revelação*): the host's live showing of the winners, one award at a time, in the order the host chooses. Starting it ends the voting for good. The host puts an award **on stage** (*no palco*, `stage_award_id`): first in suspense, with nothing about its votes sent to anyone, the host included; then the host **reveals** it (`revealed_at`) and everyone sees the **winner** and how many votes each person got, never who gave them. A revealed award stays revealed. The host may take an award off the stage before revealing it, to pick another.
- **Winner** (*vencedor*): the member with the most votes in an award. On a tie (*empate*) all of them win. An award nobody voted in has no winner.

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

## CardVerse

The id and schema are still `multiverso`, its first name (Multiverso Clash).

- **Collection** (*coleção*): a universe of cards with its own way of playing: **Gatos Espaciais** (luck and damage to the whole table), **Cães do Velho Oeste** (duels and bounties) and **Macacos Cyberpunk** (control and sabotage). Every collection plays by the same rules.
- **Deck**: the collection's ready-made deck of 15 cards. There is only the quick game: no energy, up to 2 plays a turn, 20 PV.
- **Creatures** (*criaturas*) have ATQ and PV and stay on the table; **actions** (*ações*) work at once; **reactions** (*reações*) are played face down and go off by themselves.
- **Keywords**: **Escudo** (must be attacked first, the player included) and **Sorteio** (rolls 1D6 for the effect). **Seals** (*selos*) under each card say when its effect happens.
- **Trunfo** and **anti-trunfo**: the legendary card of a collection (cost 6 or more), and the card that destroys any creature of cost 6 or more.
- **Silence** (*silenciar*): a creature loses its shield and effects for good.
- Modes by table size: **Duelo** (2), all against all (3–4) and **2 contra 2** (4, the host's choice).
- **Playmat** (*Tapete*): the look of each person's side of the table.

## Castles

- **Lord** (*lorde*): a player. Each holds two face-down **cards**, each a **character** (*personagem*): Barão, Mercenário, Cavaleiro, Arauto, Guardiã. Losing both puts a lord **out** (*fora*).
- **Claim** (*afirmar*): taking a character's action (or block), whether you hold it or not. A claim that isn't true is a **bluff** (*blefe*).
- **Doubt** (*duvidar*): calling a claim. If it was a bluff the claimer loses a card; if it was true the doubter does, and the claimer swaps the card shown for a fresh one.
- **Block** (*bloquear*): stopping an action by claiming a character that blocks it; a block can be doubted too.
- **Reaction window** (*janela de reação*): the time the table has to doubt or block, with a deadline the host picks (or none).
- **Siege** (*Cerco*): 7 coins to take a card; with the host's rule on (the default) the attacker must also name the character. Forced at 10 coins.
- **Diplomacy** (*Diplomacia*): the Arauto's action: draw 2 cards, keep as many as you had standing and return the rest.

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
