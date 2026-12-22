# Antes da Neve: the art

**Today every picture is drawn in code** (SVG, in `web/src/lib/games/neve/art/`): `Heroi.svelte`, `Inimigo.svelte`, `Cena.svelte` and the icons in `icones.ts`. The game is complete with them. The tools here make painted ones to take their place, one at a time and in any order.

How a picture is replaced: `Figura`, `Retrato` and `Cena` look for it in `web/src/lib/games/neve/art/figuras.json`. If `heroi/bento` is listed there, the painted Bento shows up everywhere; if it isn't, the drawing does. No other file changes. Icons stay in code.

1. `catalogo.json` describes every picture in words: who or what it is, the flat background to ask for, and its size in the game.
2. `ferramentas/gerar.py` asks Cloudflare Workers AI for each one and saves the sources in `raw/` (not in git). It keeps a neuron budget, and reads the account's keys from the repo's `.env`.
3. `ferramentas/preparar.py` cuts the background out of the figures, trims them, and writes the WebP files in `web/static/games/neve/` and the list in `figuras.json`. `revisao/folha.jpg` (not in git) shows them all at once.

```bash
cd docs/games/neve/arte/ferramentas
python3 -I gerar.py --lista       # what would be asked, without asking
python3 -I gerar.py               # only what is missing in raw/; delete a file there to redo it
python3 preparar.py               # everything in raw/; needs Pillow
```

`preparar.py` guesses where a figure's face is, for the round portraits. When it misses, put `"rosto": [x, y, side]` in the catalogue (center and side of a square, as parts of the figure's width). `"estatura"` is how tall someone is next to the tallest hero.

## Before accepting a picture

- It doesn't look like a known character from any anime, game or film. When in doubt, redo it with other words.
- No hero ends up with the features of somebody else's: no pale-haired elf mage, no long purple hair, no red-haired axe warrior, no blue-haired hero with a cape.
- No letters, marks or signatures anywhere.
- The figure reads at 44 px in a round portrait, and next to the ones already there.
