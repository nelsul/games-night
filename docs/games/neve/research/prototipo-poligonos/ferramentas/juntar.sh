#!/bin/sh
# Turns pagina/oficina.ts, with the game's own animation code, into pagina/oficina.js.
cd "$(dirname "$0")/.." && ../../../../../web/node_modules/.bin/esbuild pagina/oficina.ts --bundle --format=esm --target=es2022 --minify-syntax --external:three "--external:three/addons/*" --outfile=pagina/oficina.js --log-level=warning && ls -la pagina/oficina.js
