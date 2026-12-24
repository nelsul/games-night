# Contributing

Thanks for helping build Games Night! 🎲

## Workflow

`main` is protected: nobody pushes to it directly. Every change goes through a pull request, **Nelson reviews and approves every pull request**, and **merging into `main` deploys to https://gamesnight.nelsul.com automatically** when it touches the API, the site, the `Dockerfile`, `docker-compose.yml` or the workflows. Nothing merges by itself.

**Each pull request is either a hub change or a change to exactly one game, never both** ([Two kinds of pull requests](#two-kinds-of-pull-requests)). Split work that touches both.

1. Create a branch from `main`: `git switch -c <game-or-hub>/short-name`. Fork the repo first if you don't have write access.
2. Make your change and run it locally (see [Run it locally](#run-it-locally)).
3. Run the checks for what you touched:
   - API: `gofmt -l .` (must print nothing), `go vet ./...` and `go test ./...` in `api/`. The database isolation tests run when `TEST_DATABASE_URL` points at a Postgres where you may create databases, for example the dev one: `TEST_DATABASE_URL=postgres://gamesnight:gamesnight@127.0.0.1:5435/gamesnight go test ./...`
   - website: `npm run check` and `npm run build` in `web/`
   - apps: the tests in [mobile/README.md](mobile/README.md) (CI doesn't build the apps)
4. Open a pull request with a short description in English, following the template. Add screenshots for anything visual, at phone size (about 390 px wide), and for hub pages at desktop size too (about 1440 px wide).
5. CI runs two required checks: **`check`** (format, vet, tests, builds) and **`scope`** (below). Nelson reviews; once approved and green, he merges, and the Deploy workflow ships it. Watch it in the Actions tab.

**Pull requests merge by rebase** (the only option; `main` keeps a linear history). Your commits land on `main` one by one, as you wrote them, so:

- make each commit a small, meaningful step that builds and passes the tests, with a clear message in English;
- tidy up before asking for review (`git rebase -i main` to squash "fix typo" commits into the ones they fix);
- keep the branch up to date with `git fetch && git rebase origin/main` (not merge commits), then `git push --force-with-lease`.

## Two kinds of pull requests

Every pull request is exactly one of these. The **`scope`** check works it out from the files you changed and fails anything in between.

| Kind | Title starts with | May change |
|---|---|---|
| **Hub** | `hub: ` | anything outside the games' folders: rooms, lobby, profiles, friends, chat, history, rankings and achievements, Amigo oculto, the Cotinha tab, the site shell, the apps, CI, docs |
| **One game** | `<game id>: ` (e.g. `backdoor: `) | only that game's folders (next section) |

A game pull request may not touch the hub or any other game, and a hub pull request may not touch a game. If a change really has to cross that line (for example, changing the interface every game implements), say so in the PR: Nelson can allow it with the `hub+games` label.

`scope` also fails when:

- a migration already on `main` is edited, renamed or deleted (add a new numbered file instead);
- a game's SQL names anything outside its own schema (other than `REFERENCES public.rooms(id)` / `public.users(id)`), uses an unqualified table name, or uses functions, triggers, `DO` blocks, grants or roles;
- hub SQL touches a game's schema;
- a game imports another game's code (Go or web), or the hub's Go package;
- a game doesn't name its creators (next section).

## Adding a game

A game lives entirely in its own folders, named after its **id** (lower case, letters, digits and `_`, e.g. `quiz`). The id is also its Postgres schema and the prefix of its pull request titles.

| Folder | What goes there |
|---|---|
| `api/games/<id>/` | the Go package: rules engine with unit tests, plus the `games.Engine` implementation (see `api/games/games.go`) |
| `api/games/<id>/migrations/` | `001_init.sql`, `002_….sql`…: tables in schema `<id>`, e.g. `CREATE TABLE <id>.matches (…)` |
| `api/games/all/<id>.go` | one line, `import _ "github.com/nelsul/games-night/api/games/<id>"`, so the hub includes the game |
| `web/src/lib/games/<id>/` | the screens; `index.ts` exports the game module (`GameModule` in `web/src/lib/games.ts`): info (with its creators), title, poster art, match screen, optional lobby options |
| `web/static/games/<id>/` | images, sounds and other files, if any |
| `docs/games/<id>/` | rules and notes, if any |
| `mobile/ios/App/App/Games/<id>/` | only for a [native game](#native-games): the match screen the iOS app draws itself |

**Creators.** `info.creators` lists the GitHub username of everyone who made the game, without the @: `creators: ['nelsul', 'your-username']`. It is required, takes one or more people, and the game page shows them with a link to their GitHub. CI fails if the list is missing or empty, has a malformed or repeated name, or names an account that doesn't exist on GitHub. Whoever adds real work to a game later can add themselves in a PR for that game.

The hub finds the game by itself (Go `init()` registration and Vite's `import.meta.glob`), so adding one never touches hub files. Backdoor (`api/games/backdoor`, `web/src/lib/games/backdoor`) is the reference: copy its structure.

**How a game's data stays isolated.** The hub creates a Postgres role `game_<id>` that owns schema `<id>` and nothing else, runs the game's migrations as that role, and switches to it around every call into the game. The role can only point foreign keys at `public.rooms(id)` and `public.users(id)`. It can't read the hub's tables (not even emails) or touch another game's schema: the database refuses, whatever the code does. `api/isolation_test.go` proves it in CI.

**What a game gets from the hub:** the room and its players (with names, photos, online status and bots), the host, lobby options stored as JSON (validated by the game), live updates (every player gets their own view of the match from `View`), the room chat, match history and achievements, and whatever the optional interfaces below add. The host can change during a match, when their phone is gone for a minute: always use the `isHost` prop and `games.IsHost`, never a copy kept in the game's state. A match screen can also call `onmoment(true)` when its last scene starts and `onmoment(false)` when it's over: the hub keeps the achievements toast for later (15 seconds at most).

### Optional interfaces

`games.Engine` is all a game needs. On top of it, a game can implement any of these interfaces from `api/games/games.go`; the hub checks for each one and calls it as the game's own role, like every other call. Implementing one belongs in the game's own pull request; adding or changing an interface is a hub change.

| Interface | What the hub does with it |
|---|---|
| `Glancer` (`Glance`) | After every change: the apps' lock screen (iOS Live Activity, Android live notification), the "Partida" widget, and a "sua vez" push to each player in `Waiting` who isn't looking. Without it the lock screen says "Partida em andamento". |
| `Resulter` (`Outcome`) | When a match ends: each player's result in the match history and, for a `Ranked` match, the game's ranking. It also hands out the game's own achievements. |
| `Achiever` (`Achievements`) | Lists the game's own achievements on its page and in *Conquistas*, next to the ones every game gets from the hub (first match, first win, veteran). |
| `BotPlayer` (`BotStep`) | The host can fill seats with bots; the hub calls `BotStep` with a pause until no bot has anything to do. Without it the lobby offers no bots, and a match can't start with one in the room. |
| `BotPacer` (`BotStepPaced`) | For moves that take a while to show (dice, a pawn walking): the hub waits the pause it returns, at most `MaxBotPause`, before the next bot moves. |
| `Worker` (`NextJob`, `FinishJob`) | Background jobs for slow work that must not hold the database, like asking a language model what happens next: after a start, an action or a reconnect the hub asks for the next job, runs it with no transaction open (at most two minutes), hands the result back in a new transaction and sends everyone the new view. One job at a time per room. The keys a game needs come from the server's environment. |

- **Glances and Outcomes are public to the whole table.** Anyone at the table can see a lock screen, and everyone who played sees the history. A Glance holds only what everyone sees during the match, and an Outcome only what the end screen shows everyone: never a hand, a secret word or a vote. Roles may be named in an Outcome only because a finished match reveals them anyway.
- **Outcome** runs once per match, inside the transaction where the hub first sees `Over` report true, while the match is still the room's open one. Return nil when there is no finished match. Fill in:
  - `Ranked`: true only for competitive games, where a match has winners and losers. Cooperative games (Escala) report false and `Place` 0 for everyone: their matches show in the history, with no ranking.
  - `Results`: one per player, bots included, in seat order, with `Place` (1 for the winners, who share it, then 2, 3…), `Won` (first place, or on the winning team), and `Team` ("Devs", "Time Azul") and `Score` (money, points) when the game has them.
  - `Summary`: one short pt-BR line for the history, like "Os hackers venceram com 3 rollbacks".
  - `Earned`: by user id, the ids of the game's own achievements each player earned in this match. Unknown ids and bots are ignored; earning one again is fine. A match with bots earns no achievements at all, the game's own included, so the hub ignores `Earned` then.
- **Achievements** have a kebab-case `ID`, unique in the game, and a pt-BR `Name` and `Description` (how to earn it). The id is stored for everyone who earns it, so it is **stable**: never rename or reuse one. `estreia`, `primeira-vitoria` and `veterano` are the hub's.
- **Glance** is short pt-BR text: a `Title` ("Rodada 7 de 20"), a `Status` ("Vez de Ana"), `Waiting` (each player the table waits on, with their push text), up to 4 rows (`Shared`, then that player's `Rows`), `Progress` and a timer's `EndsAt`.

### When a game panics

A panic inside a call from the hub (`View`, `Act`, `BotStep`, a job's `Run`…) comes back as an error: that transaction is rolled back, the stack goes to the log, and the server and the other rooms carry on. The people in that room get an error, or the room with no match in it, until the match can be read again. The hub can't catch a panic in a goroutine the game starts itself, and one of those takes the whole server down: don't start goroutines in a game, use `Worker` for slow work.

### Native games

A game can have its match drawn by the iOS app itself instead of the web view, when a page can't draw it well (Folia puts thousands of 3D figures on screen with Metal). Everything else stays as for any game: the room, the game's page, the Go package that keeps the match and checks what it is told, and a web match screen. That screen asks the app whether it has the game's **stage** (`nativeGame(id)` in `web/src/lib/native.ts`), opens it (`playNative(id, config, onEvent)`), sends the server what the stage reports, and tells people in a browser, or in an app without the stage, where the game runs.

- The native code lives in `mobile/ios/App/App/Games/<id>/` and is part of the game: it goes in the game's pull requests. One class there, named for Objective-C `GNNativeGame_<id>`, implements `NativeGame` (`mobile/ios/App/App/NativeGames.swift`); the app finds it by the id, so nothing in the hub names the game. Everything else the game declares stays inside a namespace of its own (`enum Quiz { … }`), since all games compile into one module.
- `Games/<id>/Core/` is the game with no screen (its rules, its simulation) and `Games/<id>/Tests/` its unit tests: both build into `AppTests` (`xcodebuild test -scheme App`), and `Tests/` stays out of the app.
- Shaders are compiled when the stage opens (`makeLibrary(source:)`, from a Swift string), so building the app needs no Metal toolchain. Art is made in code or shipped in the game's folder; there is no shared asset catalog for games.
- **A match played on the phone is decided on the phone.** The server can't replay a real-time street, so it only refuses what no match could be (a score above the most possible, moves faster than anyone can) and such a game is **never ranked**.
- The stage reaches people with the next app release, not with a deploy: the web screen must work, and say so, in an app from before the game. `NativeGame.stageVersion` goes up when the web code needs a newer stage.
- There is no Android side yet: `nativeGame` answers null there.

How the bridge works, and how to open a stage alone in the simulator: [mobile/README.md](mobile/README.md#native-games).

### Checklist for a new game

- [ ] Everything is in the game's own folders, and `info.creators` names who made it.
- [ ] The server decides everything, and `View` only sends each player what they may see.
- [ ] **Results:** it implements `Resulter`, with `Ranked` only if a match has winners and losers, and a pt-BR `Summary`.
- [ ] **Achievements:** a few of its own through `Achiever`, with stable ids, earned through `Outcome.Earned`.
- [ ] **Nothing secret in an `Outcome`** (or a `Glance`): only what the end screen shows everyone.
- [ ] Bots if people can be replaced (`BotPlayer`, plus `BotPacer` for slow moves), and a `Glance` if the table takes turns.
- [ ] Original names, art and text (familiar mechanics are fine, copied names, characters or art aren't), Portuguese for everything people see, and mobile first.

## Run it locally

You need Docker, Go (the version in `api/go.mod`) and Node 22+.

Login, profiles (name, @, photo) and friends come from the **account service** shared by every nelsul.com app ([nelsul/accounts](https://github.com/nelsul/accounts)). You don't need to clone it: `accounts.dev.yml` runs a local copy in Docker.

```bash
docker compose -f accounts.dev.yml up -d --build  # the account service on :8092 (first run builds it, ~1 min)
docker compose -f docker-compose.dev.yml up -d    # Games Night's Postgres on :5435
./dev.sh                                          # API on :8090; migrations run on start
cd web && npm install && npm run dev              # site on http://localhost:5175
```

- **Test people** are ready: Ana, Bruno, Carla, Davi, Elisa, Fábio, Gabi, Hugo, Íris, João, Kika and Lia, as `<handle>@example.test` (for example `ana@example.test`). Ana, Bruno, Carla and Davi are friends; Elisa has asked Ana.
- **Logging in:** type a test address; no email is sent in development. The login code is printed in the account service's logs: `docker compose -f accounts.dev.yml logs -f accounts`.
- **Scripts and curl** can skip the code: every test person has the session cookie `nelsul_session=tok-<handle>` (for example `curl -b nelsul_session=tok-ana http://localhost:5175/api/me`).
- **Several people:** sign in as other test people in private windows (or other browsers) and join the same room by its code.
- **One login for every app:** on localhost cookies ignore the port, so if Cotinha is running too (it uses the same `accounts.dev.yml`), logging in on one logs you in on the other, as in production.
- **Changes to login, profiles or friends** belong in the accounts repo. To run it from source instead of the container, see its README.
- **Amigo oculto photos** go to a local [Albums](https://github.com/nelsul/albums) API. Without one the photos part is simply off and everything else works. To try it, clone nelsul/albums and, in it, run `docker compose -f docker-compose.dev.yml up -d --build` (its Postgres, a local S3 and the media worker) and `./dev.sh` (API on :8096); then start Games Night with `ALBUMS_URL=http://127.0.0.1:8096 ./dev.sh`. Both apps use the same local account service.
- **The Cotinha tab** asks a local [Cotinha](https://github.com/nelsul/cotinha) API, as the signed-in person. Without one the tab says Cotinha isn't available and everything else works. To try it, clone nelsul/cotinha and, in it, run `docker compose -f docker-compose.dev.yml up -d` and `./dev.sh` (API on :8080); then start Games Night with `COTINHA_URL=http://127.0.0.1:8080 ./dev.sh`. The tab's links open the real Cotinha unless you also set `COTINHA_PUBLIC_URL=http://localhost:5173`, Cotinha's local site.
- **The phone apps** wrap the site, so most work never needs them. To build and run them on a simulator or emulator, follow [mobile/README.md](mobile/README.md): sync with `GN_APP_URL=http://localhost:5175` to open your local site, and sync again without it before committing, so the committed Android project doesn't allow plain HTTP.
- The ports differ from Cotinha's, so both projects can run side by side.

## How the code is organized

- **The hub** (`api/*.go`, `web/src/routes/`, `web/src/lib/` outside `games/<id>/`, `mobile/`) owns people, rooms (one at a time per person), the lobby, chat, bots, live updates, match history, rankings and achievements, Amigo oculto, the Cotinha tab and the apps. It never names a specific game.
- **Games** plug in as described in [Adding a game](#adding-a-game). A [native game](#native-games) also has a folder inside `mobile/`, the one part of it that isn't the hub's.
- **Live updates:** each room has a WebSocket (`/api/rooms/{code}/ws`). The server always sends a full snapshot of the room, never a diff, so a phone that wakes up or reconnects is up to date at once.
- **Secrets stay on the server.** When games have hidden information (like who the hackers are), the server only ever sends each player what that player may see.

## Guidelines

- **Mobile first.** People play in the living room, each on their own phone, on Safari and Chrome. Check 390 px width; nothing should scroll sideways. Buttons at least 44 px. Inputs at least 16 px so iOS doesn't zoom.
- **Desktop too, for the hub.** From 900 px wide (the one breakpoint, noted in `web/src/app.css`) the hub has a desktop layout: the tab bar moves to the top, pages with `class="page wide"` go up to 1200 px, the lobby has two columns, bottom sheets become centered dialogs that Esc closes, and the chat is a panel on the right. A new hub page or sheet gets the same treatment in a `@media (min-width: 900px)` block of its own styles; hover effects go under `@media (hover: hover) and (pointer: fine)`. Check 1440 px and 1024 px as well as 390 px. A game's match screen may stay a centered phone layout; making it use a big screen is up to the game.
- **Portuguese UI** (pt-BR) for everything people see, including API error messages and `aria-label`s. Code, comments, commits, issues, PRs and docs are in English.
- **Two looks:** the hub has a streaming-style look (near-black, red accent, Bebas Neue titles), with tokens in `web/src/app.css`. Each game has its own look; Backdoor's is inspired by phone settings screens and code review tools (dark, green and red status colors, monospace details). Don't use real companies' names, logos or exact brand colors: the game's companies are the made-up **Cudia** and **Samgung**.
- **Original games only.** Mechanics can be familiar, but names, characters, art and text are ours.
- **Database changes** are new files in `api/migrations/` for the hub, or in `api/games/<id>/migrations/` for a game (`002_….sql`, `003_….sql`…). They are embedded in the API and applied in order when it starts. Never edit a migration that is already on `main`: production has run it.
- **Accessibility:** visible focus, labels on inputs, `aria-label` on icon-only buttons, and nothing communicated by color alone.

## Never commit secrets 🔒

- `.env` files are git-ignored. Keep it that way. `.env.example` only has placeholders.
- So are the apps' local files: `mobile/ios/Config/Local.xcconfig` (your Apple team), and in `mobile/android/` `local.properties`, `keystore.properties` with its keystore, and `google-services.json`.
- No real API keys, passwords, tokens, server addresses or anyone's email address in code, tests, screenshots, issues or PRs. Test people use `@example.test`.
- Production secrets live only in GitHub (environment `production`, used by `main` only) and on the server.
- If you leaked something by accident, tell Nelson right away. The key has to be rotated; deleting the commit isn't enough.
