#!/bin/sh
# Hands the key to tripo.py without printing it.
TRIPO3D_API_KEY="$(sed -n 's/^TRIPO3D_API_KEY=//p' "$HOME/dev/hostinger/.env" | tr -d "\"'\r")" exec python3 -I "$(dirname "$0")/tripo.py" "$@"
