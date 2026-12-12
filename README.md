# Games Night

A hub of party games to play with friends, each person on their own phone. Someone creates a room, the others join with a 4-letter code, a link or a QR code, and the game runs live on everyone's screen.

Live at **https://gamesnight.nelsul.com**. Mobile first (Safari and Chrome), dark only. The site is in Brazilian Portuguese; code and docs are in English.

<table>
  <tr>
    <td><img src="docs/screenshots/inicio.jpg" alt="Início: the games carousel and rooms to continue" width="180"></td>
    <td><img src="docs/screenshots/sala.jpg" alt="A room's lobby: who's in and online, the code, bots and the game's options" width="180"></td>
    <td><img src="docs/screenshots/jogo.jpg" alt="A game's page: synopsis, creator, characters and rules" width="180"></td>
    <td><img src="docs/screenshots/chat.jpg" alt="The room chat with emojis" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Início</b><br>Every game, and rooms to continue</td>
    <td align="center"><b>Sala</b><br>Code, QR, invites, bots and options</td>
    <td align="center"><b>Página do jogo</b><br>Synopsis, creators, characters, rules</td>
    <td align="center"><b>Chat</b><br>In the lobby and during matches</td>
  </tr>
</table>

## Games

| Game | Players | What it is | Made by |
|---|---|---|---|
| **Backdoor** | 5–16 | Social deduction. The devs at Cudia ship sprints for their client Samgung while hidden hackers in the squad try to slip in a backdoor. Squads are reviewed like pull requests, and each sprint is pushed in secret: Deploy or Rollback. | [nelsul](https://github.com/nelsul) |
| **Banco Manaux** | 2–6 | A property trading game across Manaus on a 3D board: buy neighborhoods, build up to a prédio, charge rent, and watch the river change the rents every three rounds. Bet on the Tigrinho or save in the Cofrinho before rolling. | [nelsul](https://github.com/nelsul) |
| **Crazy Capybaras** | 2–8 | A card game of luck and mischief: there are jaguars in the deck, and whoever draws one without a Mergulho is out. The last capybara standing wins. | [nelsul](https://github.com/nelsul), [sisouza](https://github.com/sisouza) |
| **Escala** | 3–16 | Cooperative. Everyone gets a secret number from 1 to 100 and a theme, gives a creative clue, and the table tries to line up from lowest to highest. | [EmmusSouza](https://github.com/EmmusSouza) |
| **Fofoca** | 4–12 | Two teams of neighbors race to find where their own people live behind 25 windows, from a one-word, one-number gossip. Opening the síndico's window loses on the spot. | [nelsul](https://github.com/nelsul), [estherVS](https://github.com/estherVS) |
| **Língua Presa** | 4–16 | Teams take turns getting their partners to say a word without using its five forbidden words, while the other teams listen with a buzzer. | [EmmusSouza](https://github.com/EmmusSouza) |
| **Multiverso Clash** | 2–4 | A quick duel card game: decks from different universes play by the same rules, with creatures, actions, face-down reactions and dice. | [EmmusSouza](https://github.com/EmmusSouza) |

Every game except Fofoca can fill empty seats with bots. Full rules are on each game's page on the site, and in `docs/games/<id>/` for some games.

<table>
  <tr>
    <td><img src="web/static/games/backdoor/screens/review.jpg" alt="Backdoor: the squad as a pull request, to approve or request changes" width="180"></td>
    <td><img src="docs/screenshots/manaux.jpg" alt="Banco Manaux: the 3D board, the players' money and the turn's actions" width="180"></td>
    <td><img src="web/static/games/capybaras/screens/mesa.jpg" alt="Crazy Capybaras: the deck, the jaguars left and your hand" width="180"></td>
    <td><img src="web/static/games/escala/screens/fila.jpg" alt="Escala: the table lines up the cards from lowest to highest" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Backdoor</b><br>The squad as a pull request</td>
    <td align="center"><b>Banco Manaux</b><br>The 3D board on your turn</td>
    <td align="center"><b>Crazy Capybaras</b><br>The deck and your hand</td>
    <td align="center"><b>Escala</b><br>Lining up the clues</td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/fofoca.jpg" alt="Fofoca: the gossip and the building's 25 windows" width="180"></td>
    <td><img src="web/static/games/linguapresa/screens/narrador.jpg" alt="Língua Presa: the word, the five forbidden words and the timer" width="180"></td>
    <td><img src="web/static/games/multiverso/screens/mesa.webp" alt="Multiverso Clash: creatures, a face-down reaction and the graveyard" width="180"></td>
    <td></td>
  </tr>
  <tr>
    <td align="center"><b>Fofoca</b><br>The gossip and the windows</td>
    <td align="center"><b>Língua Presa</b><br>The narrator's card</td>
    <td align="center"><b>Multiverso Clash</b><br>The table mid-duel</td>
    <td></td>
  </tr>
</table>

<sub>Screenshots at phone size from a local copy with test people and bots.</sub>

## The hub

What every game gets for free:

- **Sign-in and people:** a login code by email (no passwords), a name, a unique @handle (suggested from the name) and a photo, and friends found by @. These come from [accounts.nelsul.com](https://github.com/nelsul/accounts), shared by every nelsul.com app.
- **Rooms:** create one for a game; friends join by invite, invite link, code or QR code. The lobby shows who is in and who is online, live over a WebSocket. Hosts set the game's options and can fill seats with bots. A person is in one room at a time (bots in any number): creating or joining another asks first, and "Sair e entrar" leaves the old room on the way. A match being played can't be left until the host ends it, unless nobody has played in it for an hour: leaving it then ends that match for everyone, so nobody stays stuck in a match whose table went home.
- **Playing:** the server runs the match and sends each person only what they may see; reconnecting after the phone locks picks up where it left off. Room chat works in the lobby and during matches.
- **Finding games:** a carousel of every game on the home page, your room to go back to (or leave), and a page per game with its synopsis, characters, rules, screenshots and creators.
- **Feedback:** a button inside every room and a page to send feedback, bug reports or game ideas, with your name or anonymously. Admins read them at `/admin/feedbacks`.
- **Match history:** the home page shows your last matches: the game, when, how it went for you, who played and achievements earned.
- **Rankings:** a game with winners and losers gets a ranking on its page (most wins, then win rate), of everyone or just you and your friends. Bots and cooperative games don't count.
- **Achievements:** earned when a match ends, some for any game and some for one. A toast tells you when you unlock one; each game's page and your profile list them.
- **Notifications:** friend requests and room invites arrive live, and as push notifications in the apps.
- **Cotinha:** a tab for [Cotinha](https://github.com/nelsul/cotinha), the bill-splitting app that shares the login: the balance, payments to confirm, who owes whom and the open cotinhas, in Games Night's look with Cotinha's logo and lime. Every tap opens that page of the full Cotinha.
- **Amigo oculto:** a Secret Santa for friends, outside the games. Create a group with the exchange date and a suggested value, invite friends, write a wish list and draw: each person only sees whom they drew. On the exchange day the organizer runs the reveal, live on everyone's phone: one at a time, each person gives hints about whom they drew while the others guess, then the pair shows up and the person revealed goes next, until everyone knows who drew whom. Everyone also sends photos and videos of the gifts from the page into a shared Christmas album in [Albums](https://github.com/nelsul/albums).

<table>
  <tr>
    <td><img src="docs/screenshots/amigo-oculto/antes-do-sorteio.jpg" alt="Amigo oculto before the draw: date, suggested value, note, members and their wish lists" width="180"></td>
    <td><img src="docs/screenshots/amigo-oculto/quem-voce-tirou.jpg" alt="After the draw: whom you drew and their wish list, shown only to you" width="180"></td>
    <td><img src="docs/screenshots/amigo-oculto/revelacao.jpg" alt="The live reveal on the exchange day: Ana tirou Carla!" width="180"></td>
    <td><img src="docs/screenshots/amigo-oculto/dia-da-troca.jpg" alt="The exchange day: take photos and record videos into the group's album" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Antes do sorteio</b><br>Members and wish lists</td>
    <td align="center"><b>Quem você tirou</b><br>Only you see it</td>
    <td align="center"><b>Revelação</b><br>Live, led by the organizer</td>
    <td align="center"><b>Dia da troca</b><br>Photos and videos to Albums</td>
  </tr>
</table>

**Invite links:** anyone in a room or a Secret Santa group can share a link (WhatsApp, e-mail…) that works for people without an account too. It shows who invited them to what, takes them through sign-up, with an @ made from their name, and straight into the room or group, even if they close the browser to read the login code.

<table>
  <tr>
    <td><img src="docs/screenshots/convite/sala.jpg" alt="A room invite: Ana te chamou para jogar Backdoor, with the room code and a button to create an account" width="180"></td>
    <td><img src="docs/screenshots/convite/criar-conta.jpg" alt="Creating an account, with a reminder of who sent the invite" width="180"></td>
    <td><img src="docs/screenshots/convite/bem-vindo.jpg" alt="The welcome page filling the @ from the name" width="180"></td>
    <td><img src="docs/screenshots/convite/amigo-oculto.jpg" alt="A Secret Santa invite: name, exchange date, suggested value and organizer" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Convite</b><br>Who invited you to what</td>
    <td align="center"><b>Criar conta</b><br>Just an e-mail and a code</td>
    <td align="center"><b>Bem-vindo</b><br>The @ comes from the name</td>
    <td align="center"><b>Amigo oculto</b><br>Join before the draw</td>
  </tr>
</table>

## Apps

Games Night also comes as an iOS and an Android app (`mobile/`), for iOS 26 and Android 16 on: older phones use the site, which does everything the app does. The app is a native shell around the site itself, so every deploy reaches it at once and friends adding games never need an app release. On top of the site it adds what a browser can't do:

- **Haptics:** every vibration the games ask for is a real one on iPhones too, including the ones that come over the socket: your turn, an offer, the dice landing.
- **Push:** room and Secret Santa invites, friend requests, the draw, a match starting, and "sua vez" when it's your turn and you haven't been looking for 20 seconds. Never more than one per turn.
- **Lock screen:** a running match shows on the lock screen and the Dynamic Island as an iOS Live Activity, which the server keeps up to date while the phone sleeps (and on the Apple Watch and in CarPlay), or as a live notification on Android. On an iPhone it starts by itself when the host starts the match, even with the app closed. Widgets show the next Secret Santa and your match, also on tinted and clear home screens.
- **Cotinha:** pushes from [Cotinha](https://github.com/nelsul/cotinha) too (a new cotinha with you, a payment to confirm, yours confirmed), and its tab opens the full Cotinha over the app.
- **Shortcuts:** "Minha partida", "Entrar com código" and "Amigo oculto" from Siri, Spotlight and the Action button, a "Minha partida" control for Control Center and the lock screen (iOS), and long-press shortcuts on the Android icon.
- **Links:** invite, room and Secret Santa links open in the app.
- **Graphics:** games can offer a richer version where the device can take it. Banco Manaux's board is WebGL 3D in the app and on desktops; a setting on the profile page picks *leves* or *caprichados*.

Lock screens can be seen by anyone at the table, so nothing private ever goes there: no giftee, role, hand or vote. How to build and run them: [mobile/README.md](mobile/README.md).

<table>
  <tr>
    <td><img src="docs/screenshots/app/ios-tela-bloqueada.jpg" alt="iPhone lock screen: a Banco Manaux Live Activity with round, turn and cash, and the Games Night widgets" width="180"></td>
    <td><img src="docs/screenshots/app/ios-tabuleiro-3d.jpg" alt="Banco Manaux's 3D board in the iOS app" width="180"></td>
    <td><img src="docs/screenshots/app/android-ao-vivo.jpg" alt="Android: the match as a live notification" width="180"></td>
    <td><img src="docs/screenshots/app/android-widgets.jpg" alt="Android home screen widgets: Amigo oculto and the match, with Sua vez in the status bar" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Tela bloqueada</b><br>Live Activity and widgets</td>
    <td align="center"><b>Tabuleiro 3D</b><br>Banco Manaux, caprichado</td>
    <td align="center"><b>Partida ao vivo</b><br>Android live notification</td>
    <td align="center"><b>Widgets</b><br>Android home screen</td>
  </tr>
</table>

## Stack

| Part | Stack |
|---|---|
| `api/` | Go (chi, pgx, coder/websocket). JSON API under `/api`, one WebSocket per room, and it serves the built web app |
| `web/` | SvelteKit 2 static SPA, Svelte 5 runes, TypeScript |
| `mobile/` | Capacitor 9 apps that open the site: Swift (WidgetKit, ActivityKit) and Kotlin for haptics, push, widgets and the lock screen |
| Database | PostgreSQL 17. Hub migrations in `api/migrations/`, each game's in its own schema; applied when the API starts |
| People | [accounts.nelsul.com](https://github.com/nelsul/accounts): one login, profile and friends list for every nelsul.com app |
| Hosting | Docker Compose on a VPS behind nginx; every merge into `main` deploys |

## How it's organized

The hub doesn't know any game's rules. Each game lives in its own folders and is found automatically, with its own Postgres schema and role so it can't touch the hub or other games:

| Folder | What |
|---|---|
| `api/games/<id>/` | the game's rules engine, bots and migrations |
| `api/games/all/<id>.go` | one import line that adds the game to the hub |
| `web/src/lib/games/<id>/` | the game's screens, art and page info |
| `web/static/games/<id>/` | images and other files |
| `docs/games/<id>/` | rules and notes |

Everything else is the hub: rooms, lobby, profiles, chat, the site shell, CI and docs. Each pull request changes either the hub or exactly one game, and CI checks it.

## Develop

- [CONTRIBUTING.md](CONTRIBUTING.md): running it locally, how changes ship, and adding a game.
- [GLOSSARY.md](GLOSSARY.md): the words used in code, issues and PRs.
- AI agents: [AGENTS.md](AGENTS.md).
