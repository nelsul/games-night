# AGENTS.md

Guide for AI coding agents working in this repo. Humans: start with [README.md](README.md) and [CONTRIBUTING.md](CONTRIBUTING.md); this file sums up what an agent needs.

## The project

Games Night is a hub of party games played with friends, each person on their own phone. A host creates a room, others join with a 4-letter code, and the game runs live. Live at https://gamesnight.nelsul.com. The owner is Nelson.

Thirteen games so far, each with its own id: `neve` (Antes da Neve), `backdoor` (Backdoor), `manaux` (Banco Manaux), `multiverso` (CardVerse; the id and schema keep its first name), `castles` (Castles), `capybaras` (Crazy Capybaras), `escala` (Escala), `fofoca` (Fofoca), `folia` (Folia, a native game: only the iPhone app plays it), `poco` (Fundo do Poço), `linguapresa` (Língua Presa), `truco2` (Truco 2) and `velaster` (Vel Aster, a tabletop RPG campaign whose game master is a language model, through `games.Worker`). README.md has a line on each. Some are made by other people: check a game's `info.creators` before changing it.

| Folder | What | Stack |
|---|---|---|
| `api/` | JSON API under `/api`, one WebSocket per room, and it serves the built web app | Go, chi, pgx, coder/websocket, PostgreSQL 17 |
| `web/` | The site people use | SvelteKit 2 (static SPA), Svelte 5 runes, TypeScript |
| `mobile/` | iOS and Android apps: a native shell around the live site (iOS 26 / Android 16 and later) | Capacitor 9, Swift, Kotlin |
| `.github/workflows/` | `ci.yml` (`check`) and `deploy.yml` | GitHub Actions, deploy over SSH to Docker on a VPS |

Key ideas:

- **The hub doesn't know game rules, or even game names.** Games are plugins in their own folders (`api/games/<id>/`, `api/games/all/<id>.go`, `web/src/lib/games/<id>/`, `web/static/games/<id>/`, `docs/games/<id>/`, and `mobile/ios/App/App/Games/<id>/` for a **native game**, whose match the iOS app draws itself), found automatically. Each game has **its own Postgres schema and role** (`game_<id>`): its migrations and queries run as that role, which can't touch the hub or other games. See CONTRIBUTING.md → Adding a game.
- **The server is authoritative.** Phones send actions; the server validates them and decides outcomes.
- **Hidden information never leaves the server.** Each player only receives their own view of the game state. Never send another player's secret role "to hide it in the UI". Someone who isn't in the room gets the room (they need it to join) but never its match.
- **Jobs:** a game that implements `games.Worker` hands the hub slow work (a language model call); the hub runs it with no database transaction open and gives the result back. Optional keys for that work (`GEMINI_API_KEY`, `CLOUDFLARE_ACCOUNT_ID`, `CLOUDFLARE_AI_TOKEN`) come from the environment: `.env` locally (git ignores it), GitHub secrets in production.
- **Every live message is a full snapshot**, so reconnecting (Safari drops sockets when the screen locks) needs no replay. Data that never changes in a match (a board, a deck) can ship with the web code instead.
- **Optional game interfaces** (`api/games/games.go`) let the hub do more with a game: `Glancer` (the apps' lock screen, widgets and "sua vez" pushes), `Resulter` (`Outcome`: each player's result for the match history and, only when `Ranked`, the ranking; cooperative Antes da Neve, Escala and Vel Aster and the solo Folia and Fundo do Poço aren't ranked), `Achiever` (the game's own achievements: stable ids, earned through `Outcome.Earned`), `BotPlayer` (bots: the lobby offers them only in games that implement it, so not in Antes da Neve, Fofoca, Folia, Fundo do Poço or Vel Aster) and `BotPacer` (bots whose moves take a while to show). **A Glance and an Outcome are public to the whole table**: never a role still hidden, a hand, a secret word or a vote. Each game implements them in its own game PR. Details: CONTRIBUTING.md → Optional interfaces. The hub keeps the history, rankings and achievements (`api/history.go`, `api/achievements.go`).
- **Statistics:** admins see usage counts at `/admin/estatisticas` (`api/stats.go`): rooms, matches, Secret Santa groups, retrospectives and people over the last 24 hours, 7 days and 30 days, and the games ranked by matches. Only counts, never names; `users.last_seen_at` exists for these counts alone.
- **Maintenance:** an admin can take a game off the table at `/admin/jogos` (`api/maintenance.go`, table `game_maintenance`). It stays listed and viewable, but creating a room for it and starting a match of it are refused (409, checked on the server); matches already running finish. A game needs nothing to support it.
- **One room per person** (`api/one_room.go`; bots exempt). Creating or joining a room while in another gets a 409 naming the current room, unless the request says `{"switch": true}`, which leaves the old room in the same transaction. A match being played can't be left until the host ends it, unless nobody has moved in it for an hour.
- **The host role moves** (`api/host.go`): a host with no connection to the room for a minute is stood in for by the next person to have joined who is connected (`rooms.host_id`), and gets the role back on reconnecting (`rooms.host_from`). Never cache who the host is: read it from the room, or from `games.IsHost` in a game.
- **Creators:** each game's `info.creators` (in `web/src/lib/games/<id>/index.ts`) lists the GitHub usernames of who made it. CI fails if it's missing or names an account that doesn't exist.
- **People come from the account service** ([nelsul/accounts](https://github.com/nelsul/accounts), accounts.nelsul.com), shared by every nelsul.com app: login, name, @, photo and friends live there. The site calls it from the browser (`accounts` in `web/src/lib/api.ts`); the API asks it who a session belongs to (`api/accounts.go`) and keeps a local `users` row per account (`account_id`, a copy of name, @ and photo) for its own tables. Games Night sends no email.
- **Amigo oculto** (Secret Santa, `/amigo-oculto`, `api/secret_santa.go`) is a hub feature, not a game. Its photos and videos go to an album in the **Albums** app ([nelsul/albums](https://github.com/nelsul/albums), contract in its `api/API.md`): the API calls Albums (`ALBUMS_URL`, `api/albums.go`) as the person, with their own session token, the way the Albums phone apps do, and the browser uploads the files straight to Albums' storage with its signed URLs. Without `ALBUMS_URL` the photos part is off. In production the browser's uploads only work because the Albums R2 bucket has a CORS rule allowing `PUT` from https://gamesnight.nelsul.com and exposing `ETag`. The draw's pairs never leave the server until the organizer reveals them, one by one, on the exchange day: before that each person only gets whom they drew, and the reveal only ever sends the pairs shown so far. The album at Albums is of kind `christmas`. Open group pages follow changes live over the group's own WebSocket (`/api/secret-santas/{id}/ws`, members only), which only sends refetch pokes.
- **Retrospectivas** (`/retrospectivas`, `api/retro.go`) are a hub feature too, not a game and not a room: friends add awards, the host closes the retrospective, everyone votes in each award for a member, and the host reveals the winners one award at a time, in the order they choose. The votes are the secret: a vote is only ever sent to its own voter, and what an award got is only read, counted per nominee, once the host reveals it, never before and not for the host either. Who voted for whom never leaves the server. Open pages follow changes live over the retrospective's own WebSocket (`/api/retrospectives/{id}/ws`, members only), which only sends refetch pokes; the stage and its animations are `RetroStage.svelte`.
- **The Cotinha tab** (`/cotinha`, `api/cotinha.go`) shows a short view of the person's [Cotinha](https://github.com/nelsul/cotinha). The API asks Cotinha (`COTINHA_URL`) as the person, passing their own session as the cookie Cotinha reads; that session is never logged, stored or sent anywhere else. Without `COTINHA_URL` the tab says Cotinha is unavailable. Cotinha sends its notifications to `POST /internal/cotinha/push` on the internal address, and the hub pushes them to the person's phones.
- **The apps** ([mobile/README.md](mobile/README.md)) load the site itself, so every deploy reaches them; the site calls the native side only when `isApp()` (`web/src/lib/native.ts`). A sync with `GN_APP_URL` bakes a dev URL into the build and lets the Android project allow plain HTTP: **sync again without `GN_APP_URL` before committing**.
- **After an app release, `api/release.json`** gets the new version, build and address of that app, once the APK is in the `apps` volume and the TestFlight build is processed: older apps show a notice on the home page that sends people there (`GET /api/app/release`). Never point it at a build people can't get yet.

Use the terms in [GLOSSARY.md](GLOSSARY.md) (room, host, lobby, match, squad, sprint…) in code, issues and PRs. Game rules live in each game's code and, for some games, in `docs/games/<id>/`.

## Rules

### Secrets and privacy (most important)

- **Never commit or print secrets**: `.env`, R2 keys, SMTP credentials, the database password, server addresses, SSH keys, and the apps' git-ignored local files (`Local.xcconfig`, `keystore.properties` and its keystore, `local.properties`, `google-services.json`). The repo is **public**.
- Never put real people's email addresses in code, tests, screenshots, commits, issues or PRs. Test people use `@example.test`.
- Before every push, check the diff and new files for anything secret-looking.

### Workflow

- `main` is protected: work on a branch and open a PR. Never push to `main`. Nelson reviews and merges every PR; never enable auto-merge.
- **Every PR is either a hub change (title `hub: …`) or a change to exactly one game (title `<id>: …`).** The required `scope` check enforces it, plus append-only migrations, game SQL limited to its own schema, and no imports between games. Don't mix kinds; split the work into separate PRs. Only Nelson can allow an exception, with the `hub+games` label; never add it yourself.
- **Merging a PR that touches `api/`, `web/`, `Dockerfile`, `docker-compose.yml` or the workflows deploys to production.** Treat a merge as a deploy.
- CI's `check` job must pass: `gofmt`, `go vet`, `go test` (with the Postgres isolation tests), `npm run check`, `npm run build`. And `scope` (see above).
- PRs merge by **rebase** (the only option; `main` keeps a linear history), so every commit in a PR lands on `main` as is: keep commits small and meaningful, each one building and passing tests, with a clear message. Commit messages, PR descriptions and issues are in English.

### Test locally first

- Run changes locally: `docker compose -f accounts.dev.yml up -d --build` (the account service), `docker compose -f docker-compose.dev.yml up -d` (Postgres), `./dev.sh`, `npm run dev` in `web/`. CONTRIBUTING.md → Run it locally has the details.
- Test people Ana … Lia (`<handle>@example.test`) exist in the local account service. Act as one with the cookie `nelsul_session=tok-<handle>`; login codes are in `docker compose -f accounts.dev.yml logs accounts`. **Never send real emails while testing.**
- Go tests use a fake account service (`api/accounts_test.go`); they never need the real one.
- **Never run migrations or test writes against production.** Production applies `api/migrations/*.sql` by itself when the API starts. Add new numbered files; never edit one already on `main`.
- Multiplayer: test with several test people in private windows joined to the same room.

### Language and look

- Everything people see is in **Portuguese (pt-BR)**, API error messages included. Code, comments, commits and docs are in English.
- The hub's look: tokens in `web/src/app.css`, icons in `web/src/lib/components/Icon.svelte`. Each game's art lives in its own folder (for example `web/src/lib/games/backdoor/art/`). No emoji in the UI.
- Games are original: no real companies' names, logos or exact brand colors, and no copied names, characters or text from existing games.
- Mobile first: check at ~390 px, and on a short phone too (an iPhone SE in Safari leaves 375×547 for the page); nothing should scroll sideways, and a screen's main button should be reachable without scrolling. Buttons at least 44 px.
- The hub also has a desktop layout from **900 px** wide (the one breakpoint; check at ~1440 px too): the tab bar moves to the top (`TabBar.svelte`), `.page.wide` pages go up to 1200 px, bottom sheets become centered dialogs that Esc closes, and the room chat is a panel on the right. A new hub sheet or page follows the same pattern (a `@media (min-width: 900px)` block in its own styles); hover styles go under `@media (hover: hover) and (pointer: fine)` so touch screens never get them. Match screens are each game's own (a game PR).

## Agent skills

### Issue tracker

Issues live in GitHub Issues for `nelsul/games-night`, managed with the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The default five-role vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), created as GitHub labels. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
