#!/bin/sh
# Hands the key to pintar.py without printing it.
GEMINI_API_KEY="$(sed -n 's/^GAMESNIGHT_GEMINI_API_KEY=//p' "$HOME/dev/hostinger/.env" | tr -d "\"'\r")" exec python3 -I "$(dirname "$0")/pintar.py" "$@"
