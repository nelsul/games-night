# AGENTS.md

Guide for AI coding agents working in this repo. Humans: start with [README.md](README.md) and [CONTRIBUTING.md](CONTRIBUTING.md); this file sums up what an agent needs.

## The project

Games Night is a hub of party games played with friends, each person on their own phone. A host creates a room, others join with a 4-letter code, and the game runs live. The first game is **Backdoor**, a social deduction game themed on a software company (the made-up Cudia, building an app for the made-up client Samgung). Live at https://gamesnight.nelsul.com. The owner is Nelson.

| Folder | What | Stack |
|---|---|---|
| `api/` | JSON API under `/api`, one WebSocket per room, and it serves the built web app | Go, chi, pgx, coder/websocket, PostgreSQL 17 |
| `web/` | The site people use | SvelteKit 2 (static SPA), Svelte 5 runes, TypeScript |
| `.github/workflows/` | `ci.yml` (`check`) and `deploy.yml` | GitHub Actions, deploy over SSH to Docker on a VPS |

Key ideas:

- **The hub doesn't know game rules, or even game names.** Games are plugins in their own folders (`api/games/<id>/`, `api/games/all/<id>.go`, `web/src/lib/games/<id>/`, `web/static/games/<id>/`, `docs/games/<id>/`), found automatically. Each game has **its own Postgres schema and role** (`game_<id>`): its migrations and queries run as that role, which can't touch the hub or other games. See CONTRIBUTING.md → Adding a game.
- **The server is authoritative.** Phones send actions; the server validates them and decides outcomes.
- **Hidden information never leaves the server.** Each player only receives their own view of the game state. Never send another player's secret role "to hide it in the UI".
- **Every live message is a full snapshot**, so reconnecting (Safari drops sockets when the screen locks) needs no replay.
- **People come from the account service** ([nelsul/accounts](https://github.com/nelsul/accounts), accounts.nelsul.com), shared by every nelsul.com app: login, name, @, photo and friends live there. The site calls it from the browser (`accounts` in `web/src/lib/api.ts`); the API asks it who a session belongs to (`api/accounts.go`) and keeps a local `users` row per account (`account_id`, a copy of name, @ and photo) for its own tables. Games Night sends no email.

Use the terms in [GLOSSARY.md](GLOSSARY.md) (room, host, lobby, match, squad, sprint…) in code, issues and PRs.

## Rules

### Secrets and privacy (most important)

- **Never commit or print secrets**: `.env`, R2 keys, SMTP credentials, the database password, server addresses, SSH keys. The repo is **public**.
- Never put real people's email addresses in code, tests, screenshots, commits, issues or PRs. Test people use `@example.test`.
- Before every push, check the diff and new files for anything secret-looking.

### Workflow

- `main` is protected: work on a branch and open a PR. Never push to `main`. Nelson reviews and merges every PR; never enable auto-merge.
- **Every PR is either a hub change (title `hub: …`) or a change to exactly one game (title `<id>: …`).** The required `scope` check enforces it, plus append-only migrations, game SQL limited to its own schema, and no imports between games. Don't mix kinds; split the work into separate PRs.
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
- The hub's look: tokens in `web/src/app.css`, icons in `web/src/lib/components/Icon.svelte`, character art in `web/src/lib/art/`. No emoji in the UI.
- Games are original: no real companies' names, logos or exact brand colors, and no copied names, characters or text from existing games.
- Mobile first: check at ~390 px; nothing should scroll sideways. Buttons at least 44 px.

## Agent skills

### Issue tracker

Issues live in GitHub Issues for `nelsul/games-night`, managed with the `gh` CLI. See `docs/agents/issue-tracker.md`.

### Triage labels

The default five-role vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), created as GitHub labels. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context: one `GLOSSARY.md` and `docs/adr/` at the repo root. See `docs/agents/domain.md`.
