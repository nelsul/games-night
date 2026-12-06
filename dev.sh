#!/bin/sh
# Runs the API against the local Postgres (docker compose -f docker-compose.dev.yml up -d) and
# the local account service (docker compose -f accounts.dev.yml up -d --build), which handles
# login, profiles and friends. Login codes are printed in the account service's logs:
#   docker compose -f accounts.dev.yml logs -f accounts
# Photos of a Secret Santa exchange go to the Albums app (nelsul/albums). They are off unless
# ALBUMS_URL is set, so the draw works without Albums. To try them, run Albums' own ./dev.sh
# (API on :8096) and start this one with ALBUMS_URL=http://127.0.0.1:8096 ./dev.sh.
cd "$(dirname "$0")/api"
# Optional keys (language model, images) from the repo's .env, which git ignores.
[ -f ../.env ] && { set -a; . ../.env; set +a; }
export DATABASE_URL=postgres://gamesnight:gamesnight@127.0.0.1:5435/gamesnight
export ACCOUNTS_INTERNAL_URL=http://127.0.0.1:8093 ACCOUNTS_TOKEN=dev-internal-token
export ALBUMS_URL="${ALBUMS_URL-}"
export ADDR=127.0.0.1:8090 INTERNAL_ADDR=127.0.0.1:8091 PUBLIC_URL=http://localhost:5175
exec go run .
