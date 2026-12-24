# Games Night

A hub of party games to play with friends, each person on their own phone. Someone creates a room, the others join with a 4-letter code, a link or a QR code, and the game runs live on everyone's screen.

Live at **https://gamesnight.nelsul.com**. Mobile first (Safari and Chrome), with a [desktop layout](#on-a-computer) for bigger screens; dark only. The site is in Brazilian Portuguese; code and docs are in English.

<table>
  <tr>
    <td><img src="docs/screenshots/inicio.jpg" alt="Início: the field for a room's code, your room to go back to or leave, the games carousel and the five tabs" width="180"></td>
    <td><img src="docs/screenshots/sala.jpg" alt="A room's lobby: who's in and online, the code, bots and the game's options" width="180"></td>
    <td><img src="docs/screenshots/jogo.jpg" alt="A game's page: synopsis, creator, and tabs for characters, rules, screenshots, ranking and achievements" width="180"></td>
    <td><img src="docs/screenshots/chat.jpg" alt="The room chat with emojis" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Início</b><br>Your room and every game</td>
    <td align="center"><b>Sala</b><br>Code, QR, invites, bots and options</td>
    <td align="center"><b>Página do jogo</b><br>Rules, ranking and achievements</td>
    <td align="center"><b>Chat</b><br>In the lobby and during matches</td>
  </tr>
</table>

## Contents

- [Games](#games)
- [The hub](#the-hub)
  - [Rooms and playing](#rooms-and-playing)
  - [On a computer](#on-a-computer)
  - [Friends, invites and notifications](#friends-invites-and-notifications)
  - [History, rankings and achievements](#history-rankings-and-achievements)
  - [Amigo oculto](#amigo-oculto)
  - [Retrospectivas](#retrospectivas)
  - [Cotinha](#cotinha)
- [Apps](#apps)
- [Stack](#stack)
- [How it's organized](#how-its-organized)
- [Develop](#develop)

## Games

| Game | Players | What it is | Made by |
|---|---|---|---|
| **Antes da Neve** | 1–3 | Cooperative. Three of ten heroes climb the valley with the clapper of an old bell while the ice comes down it, a bit over an hour a journey: walk a map of hexes in turns, keep the villages lit, mend gear that wears out, fight creatures that show what they are about to do, and spend Brasas on the rolls that fail. | [nelsul](https://github.com/nelsul) |
| **Backdoor** | 5–16 | Social deduction. The devs at Cudia ship sprints for their client Samgung while hidden hackers in the squad try to slip in a backdoor. Squads are reviewed like pull requests, and each sprint is pushed in secret: Deploy or Rollback. | [nelsul](https://github.com/nelsul) |
| **Banco Manaux** | 2–6 | A property trading game across Manaus on a 3D board: buy neighborhoods, build up to a prédio, charge rent, and watch the river change the rents every three rounds. Bet on the Tigrinho or save in the Cofrinho before rolling. | [nelsul](https://github.com/nelsul) |
| **CardVerse** | 2–4 | A quick card game, about five minutes a match: pick a collection (Gatos Espaciais, Cães do Velho Oeste or Macacos Cyberpunk), each with its own way of playing under the same rules, and fight with creatures, actions, face-down reactions and dice. Free-for-all or 2 against 2. | [EmmusSouza](https://github.com/EmmusSouza) |
| **Castles** | 3–7 | Medieval bluffing. Each lord holds two secret character cards: claim any character's action, bluff if you like, and doubt whoever looks like they're bluffing. A Siege must name the character it takes. The last lord with a card wins. | [Icaro4fonso](https://github.com/Icaro4fonso) |
| **Crazy Capybaras** | 2–8 | A card game of luck and mischief: there are jaguars in the deck, and whoever draws one without a Mergulho is out. The last capybara standing wins. | [nelsul](https://github.com/nelsul), [sisouza](https://github.com/sisouza) |
| **Escala** | 3–16 | Cooperative. Everyone gets a secret number from 1 to 100 and a theme, gives a creative clue, and the table tries to line up from lowest to highest. | [EmmusSouza](https://github.com/EmmusSouza) |
| **Fofoca** | 4–12 | Two teams of neighbors race to find where their own people live behind 25 windows, from a one-word, one-number gossip. Opening the síndico's window loses on the spot. | [nelsul](https://github.com/nelsul), [estherVS](https://github.com/estherVS) |
| **Folia** | 1 | Carnival street action in 3D, drawn by the iPhone app itself, so it only plays there: aim the confetti cannon through the arches that multiply your crowd and take the rival block's trio, ten streets in a row. | [nelsul](https://github.com/nelsul) |
| **Fundo do Poço** | 1 | A dice descent down the castle's well, nine floors with a dragon at the bottom: roll one die at a time and stop when you like, but a value already on the table busts the turn. New dice and armor along the way. | [nelsul](https://github.com/nelsul) |
| **Língua Presa** | 4–16 | Teams take turns getting their partners to say a word without using its five forbidden words, while the other teams listen with a buzzer. | [EmmusSouza](https://github.com/EmmusSouza) |
| **Truco 2** | 2–7 | Cards and bluffing: before each round, everyone says how many of its turns they will win. Whoever misses their number plays with one card fewer from then on, and the last one with cards wins. | [RonaldKauan](https://github.com/RonaldKauan), [Icaro4fonso](https://github.com/Icaro4fonso), [r-fael](https://github.com/r-fael), [nelsul](https://github.com/nelsul) |
| **Vel Aster** | 1–5 | Cooperative. A tabletop RPG campaign at a fortress academy, told by a language-model game master: each player makes a character and writes what they do, the server rolls the dice, and the master tells what happens. The party's choices pick the road through the chapters, move the world and decide the ending. | [nelsul](https://github.com/nelsul) |

Every game except Antes da Neve, Fofoca, Vel Aster and the solo ones (Folia and Fundo do Poço) can fill empty seats with bots. Each game's page on the site has its full rules, its achievements and, for competitive games, a ranking (the cooperative ones, Antes da Neve, Escala and Vel Aster, and the solo ones have none). Some games also have rules and notes in `docs/games/<id>/`.

<table>
  <tr>
    <td><img src="web/static/games/backdoor/screens/review.jpg" alt="Backdoor: the squad as a pull request, to approve or request changes" width="180"></td>
    <td><img src="docs/screenshots/manaux.jpg" alt="Banco Manaux: the 3D board, the players' money and the turn's actions" width="180"></td>
    <td><img src="web/static/games/multiverso/screens/mesa.webp" alt="CardVerse: creatures, a face-down reaction and the graveyard" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Backdoor</b><br>The squad as a pull request</td>
    <td align="center"><b>Banco Manaux</b><br>The 3D board on your turn</td>
    <td align="center"><b>CardVerse</b><br>The table mid-duel</td>
  </tr>
  <tr>
    <td><img src="web/static/games/castles/screens/reacao.jpg" alt="Castles: a lord claims the Barão, and the table can doubt or let it pass" width="180"></td>
    <td><img src="web/static/games/capybaras/screens/mesa.jpg" alt="Crazy Capybaras: the deck, the jaguars left and your hand" width="180"></td>
    <td><img src="web/static/games/escala/screens/fila.jpg" alt="Escala: the table lines up the cards from lowest to highest" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Castles</b><br>Doubt or let it pass</td>
    <td align="center"><b>Crazy Capybaras</b><br>The deck and your hand</td>
    <td align="center"><b>Escala</b><br>Lining up the clues</td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/fofoca.jpg" alt="Fofoca: the gossip and the building's 25 windows" width="180"></td>
    <td><img src="web/static/games/linguapresa/screens/narrador.jpg" alt="Língua Presa: the word, the five forbidden words and the timer" width="180"></td>
    <td><img src="web/static/games/velaster/screens/dialogo.jpg" alt="Vel Aster: a line of the game master's story on the stage, under the threat clocks" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Fofoca</b><br>The gossip and the windows</td>
    <td align="center"><b>Língua Presa</b><br>The narrator's card</td>
    <td align="center"><b>Vel Aster</b><br>The master tells the scene</td>
  </tr>
</table>

<sub>Screenshots at phone size from a local copy with test people and bots.</sub>

## The hub

What every game gets for free, plus a few things outside the games. Sign-in and people come from [accounts.nelsul.com](https://github.com/nelsul/accounts), shared by every nelsul.com app: a login code by email (no passwords), a name, a unique @handle (suggested from the name), a photo and friends.

### Rooms and playing

- **Rooms:** create one for a game; friends join by invite, invite link, code or QR code. The lobby shows who is in and who is online, live over a WebSocket. Hosts set the game's options and, in games that play them, can fill seats with bots.
- **One room at a time:** a person is in one room at a time (bots in any number). Creating or joining another asks first, and "Sair e entrar" leaves the old room on the way. "Sair da sala" is a labeled button in the lobby, on the home page and in Salas. A match being played can't be left until the host ends it, unless nobody has played in it for an hour: leaving it then ends that match for everyone, so nobody stays stuck in a match whose table went home.
- **A host who disappears:** after a minute without the host, somebody else who is there hosts, so the match can still be ended. The role goes back as soon as the host does.
- **Playing:** the server runs the match and sends each person only what they may see; reconnecting after the phone locks picks up where it left off. Room chat works in the lobby and during matches.
- **Finding games:** on the home page, a field for a room's code, your room to go back to (or leave), a carousel of every game, and under it all of them in a grid that a group filters by its size (alone, two, 3 to 4, 5 to 8, 9 or more); and a page per game with its synopsis, characters, rules, screenshots, creators, achievements and ranking. What the hub does besides games (Amigo oculto, Retrospectivas, Cotinha, achievements) has a tile each there, with what is going on in it.
- **Feedback:** a button inside every room and a page to send feedback, bug reports or game ideas, with your name or anonymously. Admins read them at `/admin/feedbacks`.
- **Statistics:** admins see how much the site is being used at `/admin/estatisticas`: people with the site open and open rooms right now; rooms created, matches started, people who used the site, new people, Secret Santa groups and retrospectives over the last 24 hours, 7 days and 30 days; and the games ranked by matches. Only counts, and bots never count.
- **Maintenance:** admins can put a game in maintenance at `/admin/jogos`, with an optional note. It stays listed and its page stays open, with an *Em manutenção* badge, but nobody can create a room for it or start a match of it until it's back; matches already being played finish as usual.

<table>
  <tr>
    <td><img src="docs/screenshots/hub/sair-da-sala.jpg" alt="A room's lobby with a labeled Sair da sala button under Começar partida" width="180"></td>
    <td><img src="docs/screenshots/hub/trocar-de-sala.jpg" alt="Opening another room while in one: Você está na sala 6U67 (Banco Manaux). Sair dela e entrar nesta? with Sair e entrar, Voltar para a sala and Cancelar" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Sair da sala</b><br>A labeled button in the lobby</td>
    <td align="center"><b>Trocar de sala</b><br>One room at a time asks first</td>
  </tr>
</table>

### On a computer

The same site, laid out for a bigger screen from 900 px wide.

- The tabs move to a bar across the top, with the logo.
- The home page spreads out: the carousel puts the art beside the title, synopsis and buttons (with arrows to change games), the games' grid takes as many columns as fit, and the tiles sit in one row with what each is for.
- The lobby has two columns: who is in the room on the left; bots, the game's options and the start and leave buttons on the right.
- The chat opens as a panel on the right, so the lobby or the match stays in view.
- Sheets (inviting, the QR code, a player's card, leaving or switching rooms…) open as dialogs in the middle of the screen, and Esc closes them.
- A game's page keeps its poster on the left while the details scroll on the right.
- Buttons, posters and links light up under a mouse.

Match screens are each game's own: most keep their phone layout, centered.

<table>
  <tr>
    <td><img src="docs/screenshots/desktop/inicio.jpg" alt="Início on a computer: the tabs in a bar across the top, the field for a room's code, your room, and the carousel with Escala's art beside its title, synopsis and buttons" width="400"></td>
    <td><img src="docs/screenshots/desktop/sala.jpg" alt="A lobby on a computer: the players on the left; bots, Língua Presa's rules, Começar partida and Sair da sala on the right" width="400"></td>
  </tr>
  <tr>
    <td align="center"><b>Início</b><br>The carousel beside its text</td>
    <td align="center"><b>Sala</b><br>Two columns</td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/desktop/chat.jpg" alt="The room chat as a panel on the right of the lobby" width="400"></td>
    <td><img src="docs/screenshots/desktop/jogo.jpg" alt="Língua Presa's page on a computer: the poster on the left, the synopsis, creator and characters on the right" width="400"></td>
  </tr>
  <tr>
    <td align="center"><b>Chat</b><br>A panel on the right</td>
    <td align="center"><b>Página do jogo</b><br>The poster stays put</td>
  </tr>
</table>

### Friends, invites and notifications

Friends are found by their @. Friend requests and room invites arrive live, and as push notifications in the [iOS app](#apps) (Android's wait on Firebase).

**Invite links:** anyone in a room, a Secret Santa group or a retrospective can share a link (WhatsApp, e-mail…) that works for people without an account too. It shows who invited them to what, takes them through sign-up, with an @ made from their name, and straight into the room or group, even if they close the browser to read the login code.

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

### History, rankings and achievements

Every match that ends is kept, with each player's result as the game tells it.

- **Match history:** the home page shows your last matches: the game, when, how it went for you, who played and achievements earned. A match the host stopped early shows as *encerrada antes do fim*.
- **Rankings:** a game with winners and losers gets a ranking on its page once it has had a ranked match (most wins, then win rate), of everyone or just you and your friends. Bots, cooperative games and matches stopped early don't count.
- **Achievements:** earned when a match ends: general ones (*Geral*, like a first match or a match of every game) and each game's (a first match, a first win and ten matches of it, plus the game's own). Matches with bots don't count: they earn none and don't add up toward any (the lobby says so once a bot sits down). A toast tells you when you unlock one; each game's page and *Conquistas* (from your profile) list them.

<table>
  <tr>
    <td><img src="docs/screenshots/hub/ultimas-partidas.jpg" alt="Últimas partidas on the home page: Crazy Capybaras, Venceu, +4 conquistas; Backdoor, Seu time perdeu" width="180"></td>
    <td><img src="docs/screenshots/hub/ranking.jpg" alt="A game's Ranking tab: Todos or Amigos, the first place with a medal and Você" width="180"></td>
    <td><img src="docs/screenshots/hub/conquistas.jpg" alt="A game's Conquistas tab: unlocked ones in gold with their date, locked ones with how to earn them" width="180"></td>
    <td><img src="docs/screenshots/hub/conquista-desbloqueada.jpg" alt="The unlock toast on the home page: 3 conquistas desbloqueadas! Primeira rodada, Estreia (Crazy Capybaras), Petisco da Onça (Crazy Capybaras)" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Últimas partidas</b><br>On the home page</td>
    <td align="center"><b>Ranking</b><br>Everyone or friends</td>
    <td align="center"><b>Conquistas</b><br>Per game and general</td>
    <td align="center"><b>Desbloqueada!</b><br>A toast when you earn one</td>
  </tr>
  <tr>
    <td><img src="docs/screenshots/hub/perfil-conquistas.jpg" alt="The profile's Conquistas card: progress, Ver todas and the latest unlocks with their game and date, above the Gráficos setting" width="180"></td>
    <td><img src="docs/screenshots/hub/todas-conquistas.jpg" alt="All achievements: overall progress, then Geral with unlocked ones in gold and locked ones with how to earn them" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Perfil</b><br>Latest unlocks</td>
    <td align="center"><b>Todas as conquistas</b><br>General, then each game</td>
  </tr>
</table>

### Amigo oculto

A Secret Santa for friends, outside the games. Create a group with the exchange date and a suggested value, invite friends, write a wish list and draw: each person only sees whom they drew. On the exchange day the organizer runs the reveal, live on everyone's phone: one at a time, each person gives hints about whom they drew while the others guess, then the pair shows up and the person revealed goes next, until everyone knows who drew whom. Everyone also sends photos and videos of the gifts from the page into a shared Christmas album in [Albums](https://github.com/nelsul/albums).

<table>
  <tr>
    <td><img src="docs/screenshots/amigo-oculto/antes-do-sorteio.jpg" alt="Amigo oculto before the draw: date and countdown, suggested value, note, the Sorteio card and members with their wish lists" width="180"></td>
    <td><img src="docs/screenshots/amigo-oculto/quem-voce-tirou.jpg" alt="After the draw: whom you drew and their wish list, shown only to you" width="180"></td>
    <td><img src="docs/screenshots/amigo-oculto/revelacao.jpg" alt="The live reveal on the exchange day: Ana tirou Carla!" width="180"></td>
    <td><img src="docs/screenshots/amigo-oculto/dia-da-troca.jpg" alt="The exchange day for a member: the Revelação card, the Você tirou cover, and the exchange's photos and videos, also in Albums" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Antes do sorteio</b><br>Members and wish lists</td>
    <td align="center"><b>Quem você tirou</b><br>Only you see it</td>
    <td align="center"><b>Revelação</b><br>Live, led by the organizer</td>
    <td align="center"><b>Dia da troca</b><br>Photos and videos to Albums</td>
  </tr>
</table>

### Retrospectivas

An awards night for friends, outside the games. Someone opens a retrospective and brings friends in, by invite or by link. While it's open everyone adds awards ("quem mais dorme", "mais falante"…): whoever added one can delete it, and the host can delete any. When the host closes it, nobody else joins and the voting starts: in each award, everyone votes for someone in the room, in secret. Then the host reveals the winners one award at a time, in the order they choose, live on everyone's phone: the award goes on stage under the spotlights, faces spin in the frame, and on the host's tap the spin slows down over a drum roll until it lands on the winner, with confetti and how the votes went. Ties share the award. Until an award is revealed nobody sees its votes, the host included, and who voted for whom is never shown.

<table>
  <tr>
    <td><img src="docs/screenshots/retrospectivas/premios.jpg" alt="An open retrospective as its host sees it: the three steps, the Fechar a sala card, the field to add an award with ideas to tap, and the awards so far" width="180"></td>
    <td><img src="docs/screenshots/retrospectivas/votacao.jpg" alt="Voting: the award Mais falante, everyone in the room to pick from, Bruno chosen, 2 de 3 votados" width="180"></td>
    <td><img src="docs/screenshots/retrospectivas/no-palco.jpg" alt="An award on stage in suspense, under two spotlights: Quem mais dorme, E o prêmio vai para…, a face spinning in a golden frame and the host's Revelar button" width="180"></td>
    <td><img src="docs/screenshots/retrospectivas/vencedor.jpg" alt="The winner revealed: Carla, 4 de 5 votos, with a trophy, golden rays, confetti and the votes as bars" width="180"></td>
    <td><img src="docs/screenshots/retrospectivas/premiados.jpg" alt="The end: Os premiados, the three people with the most awards and who won each one" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Prêmios</b><br>Everyone adds them</td>
    <td align="center"><b>Votação</b><br>Secret, one tap each</td>
    <td align="center"><b>No palco</b><br>Live, led by the host</td>
    <td align="center"><b>Vencedor</b><br>And how the votes went</td>
    <td align="center"><b>Os premiados</b><br>Who won what</td>
  </tr>
</table>

### Cotinha

A tab, on the site and in the apps, for [Cotinha](https://github.com/nelsul/cotinha), the bill-splitting app that shares the login: the balance, payments to confirm, who owes whom and the open cotinhas, in Games Night's look with Cotinha's logo and lime. Every tap opens that page of the full Cotinha: in a new tab on the web, over the app in the apps. In the apps, Cotinha's notifications arrive as pushes too.

<table>
  <tr>
    <td><img src="docs/screenshots/hub/cotinha.jpg" alt="The Cotinha tab on the site: Cotinha's logo, the balance, a payment to confirm, people and open cotinhas" width="180"></td>
    <td><img src="docs/screenshots/app/ios-cotinha.jpg" alt="The Cotinha tab in the iOS app: Cotinha's logo, the balance, a payment to confirm, people and open cotinhas" width="180"></td>
    <td><img src="docs/screenshots/app/ios-push-cotinha.jpg" alt="iPhone lock screen: a Cotinha notification, Pagamento para conferir, Davi diz que te pagou R$ 30,00. Toque para conferir." width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>No site</b><br>The middle of five tabs</td>
    <td align="center"><b>No app</b><br>Cotinha opens over it</td>
    <td align="center"><b>Notificação</b><br>Cotinha's news on the phone</td>
  </tr>
</table>

## Apps

Games Night also comes as an iOS and an Android app (`mobile/`), for iOS 26 and Android 16 on: older phones use the site, which does everything the app does. The iOS app is in TestFlight for invited testers (0.1.0, December 2026); neither app is in the App Store or Google Play yet. The app is a native shell around the site itself, so every deploy reaches it at once and friends adding games never need an app release. On top of the site it adds what a browser can't do:

- **Haptics:** every vibration the games ask for is a real one on iPhones too, including the ones that come over the socket: your turn, an offer, the dice landing.
- **Push:** room, Secret Santa and retrospective invites, friend requests, the draw, a retrospective's voting opening and its reveal starting, a match starting, and "sua vez" when it's your turn and you haven't been looking for 20 seconds (never more than one per turn). [Cotinha](#cotinha)'s too: a new cotinha with you, a payment to confirm, yours confirmed or refused. On iPhones they're on; on Android they start once Firebase is set up ([mobile/android/README.md › Push](mobile/android/README.md#push-firebase)).
- **Lock screen:** a running match shows on the lock screen and the Dynamic Island as an iOS Live Activity, which the server keeps up to date while the phone sleeps (and on the Apple Watch and in CarPlay), or as a live notification on Android. On an iPhone it starts by itself when the host starts the match, even with the app closed. Widgets show the next Secret Santa and your match, also on tinted and clear home screens.
- **Shortcuts:** "Minha partida", "Entrar com código" and "Amigo oculto" from Siri, Spotlight and the Action button, a "Minha partida" control for Control Center and the lock screen (iOS), and long-press shortcuts on the Android icon.
- **Links:** taps on notifications, widgets and shortcuts open the right page in the app (`gamesnight://` links). Invite, room, Secret Santa and retrospective links (`https://`) will open it too once the Apple team ID and the Android signing certificate are set ([mobile/README.md › Still to do](mobile/README.md#still-to-do-only-the-owner)); until then they open the site.
- **Graphics:** games can offer a richer version where the device can take it. Banco Manaux's board is WebGL 3D in the app and on desktops; a setting on the profile page picks *automático* (the default: rich in the app and on computers with WebGL2), *leves* or *caprichados*.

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
  <tr>
    <td><img src="docs/screenshots/app/ios-push-sua-vez.jpg" alt="iPhone lock screen: the Sua vez no Banco Manaux notification under the match's Live Activity (Rodada 4 de 12, SUA VEZ) and the Games Night widgets" width="180"></td>
    <td><img src="docs/screenshots/app/ios-widgets.jpg" alt="iPhone home screen: the Partida widget (room, an invite, Banco Manaux, SUA VEZ!), the Amigo oculto widget (Faltam 12 dias) and the GN icon, with the match in the Dynamic Island" width="180"></td>
    <td><img src="docs/screenshots/app/ios-fim-de-jogo.jpg" alt="iPhone lock screen: the Live Activity's final state, FIM DE JOGO, Boto venceu!, with the winner's worth, my cash and place" width="180"></td>
    <td><img src="docs/screenshots/app/android-atalhos.jpg" alt="Android launcher: long-pressing the GN icon shows Entrar com código, Amigo oculto, Partida: Banco Manaux and Natal da Família" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Sua vez</b><br>A push on the lock screen</td>
    <td align="center"><b>Widgets</b><br>iPhone home screen</td>
    <td align="center"><b>Fim de jogo</b><br>Stays 15 minutes</td>
    <td align="center"><b>Atalhos</b><br>Android icon long-press</td>
  </tr>
</table>

<img src="docs/screenshots/app/ios-ilha-dinamica.jpg" alt="The match in the Dynamic Island: compact (GN, Sua vez) and expanded by a long press (Banco Manaux, SUA VEZ, Rodada 4 de 12, Vez do Boto, leader, river, cash and place)" width="372">

## Stack

| Part | Stack |
|---|---|
| `api/` | Go (chi, pgx, coder/websocket). JSON API under `/api`, one WebSocket per room, and it serves the built web app |
| `web/` | SvelteKit 2 static SPA, Svelte 5 runes, TypeScript |
| `mobile/` | Capacitor 9 apps that open the site: Swift (WidgetKit, ActivityKit) and Kotlin for haptics, push, widgets and the lock screen |
| Database | PostgreSQL 17. Hub migrations in `api/migrations/`, each game's in its own schema; applied when the API starts |
| People | [accounts.nelsul.com](https://github.com/nelsul/accounts): one login, profile and friends list for every nelsul.com app |
| Hosting | Docker Compose on a VPS behind nginx; every merge into `main` that touches `api/`, `web/`, the `Dockerfile`, `docker-compose.yml` or the workflows deploys |

## How it's organized

The hub doesn't know any game's rules. Each game lives in its own folders and is found automatically, with its own Postgres schema and role so it can't touch the hub or other games:

| Folder | What |
|---|---|
| `api/games/<id>/` | the game's rules engine, bots and migrations |
| `api/games/all/<id>.go` | one import line that adds the game to the hub |
| `web/src/lib/games/<id>/` | the game's screens, art and page info |
| `web/static/games/<id>/` | images and other files |
| `mobile/ios/App/App/Games/<id>/` | the match screen the iOS app draws itself, for a native game |
| `docs/games/<id>/` | rules and notes |

A game can tell the hub more through optional interfaces: what a lock screen may show, how a match ended (for the history and the ranking), its own achievements, how bots play, and slow work for the hub to run outside the database (Vel Aster's game master asks a language model). See [CONTRIBUTING.md → Optional interfaces](CONTRIBUTING.md#optional-interfaces).

Everything else is the hub: rooms, lobby, profiles, chat, history and achievements, Amigo oculto, Retrospectivas, the Cotinha tab, the apps, the site shell, CI and docs. Each pull request changes either the hub or exactly one game, and CI checks it.

## Develop

- [CONTRIBUTING.md](CONTRIBUTING.md): running it locally, how changes ship, and adding a game.
- [mobile/README.md](mobile/README.md): building and running the iOS and Android apps.
- [GLOSSARY.md](GLOSSARY.md): the words used in code, issues and PRs.
- AI agents: [AGENTS.md](AGENTS.md).
