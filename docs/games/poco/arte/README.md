# Fundo do Poço: the art

The heroes, the enemies, the armor icons and the picture on each die are pixel art made offline and shipped with the game; nothing is generated while people play.

1. `catalogo.json` describes every picture in words: who it is, the flat background to ask for, and how many pixels the sprite may take.
2. `ferramentas/gerar.py` asks Cloudflare Workers AI (FLUX.2 klein 4B) for each one and saves the sources in `raw/` (not in git). The three stages of a hero's armor are edits of the hero's first picture, so the character stays the same. It keeps a neuron budget, and reads the account's keys from `games-night/.env`.
3. `ferramentas/encaixar.py` cuts the background out, brings each figure down to a real pixel grid with a small palette and a dark outline, and writes `web/static/games/poco/sprites/` plus the sizes in `web/src/lib/games/poco/art/sprites.json`. `revisao/folha.png` (not in git) shows them all at once.

```bash
cd docs/games/poco/arte/ferramentas
python3 -I gerar.py            # only what is missing in raw/; delete a file there to redo it
python3 -I encaixar.py         # every sprite again, from raw/
```

To redo one picture, change its words in `catalogo.json`, delete `raw/<id>.jpg` and run both. A picture whose subject shares a color with its background (a green goblin on green) comes out with holes: give it another `fundo` (`green`, `magenta` or `blue`).

Hand-made parts stay in the web code: the dice themselves (their tiles and the cube that tumbles), the wordmark, the poster and the icons of empty armor slots.
