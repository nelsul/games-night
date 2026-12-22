# Antes da Neve: the art

**Today every picture is drawn in code** (SVG, in `web/src/lib/games/neve/art/` and `KeyArt.svelte`). The game is complete with them. The tools here make painted ones to take their place, one at a time, the most important first.

- [How a picture is replaced](#how-a-picture-is-replaced)
- [What is in this folder](#what-is-in-this-folder)
- [Painting the game, wave by wave](#painting-the-game-wave-by-wave): the step-by-step to follow
- [Before accepting a picture](#before-accepting-a-picture)
- [When a picture comes out wrong](#when-a-picture-comes-out-wrong)

## How a picture is replaced

`Figura`, `Retrato`, `Cena` and the poster (`KeyArt.svelte`) look for their picture in `web/src/lib/games/neve/art/figuras.json`. If `heroi/bento` is listed there, the painted Bento shows up everywhere; if it isn't, the drawing does. No other file changes, so the game works at every step, with any mix of painted and drawn pictures. Icons and the map stay in code.

| Key in `figuras.json` | Where it shows |
|---|---|
| `cena/poster` | The home page's carousel, the game's page (`/jogos/neve`) and room invites. The game's name sits over its dark bottom edge. |
| `heroi/<id>` | Choosing heroes, fights, a hero's sheet, the round portraits everywhere (map, turn order, cards), and "Comitiva" on the game's page. |
| `inimigo/<id>` | Meeting creatures, fights, and their round portraits on the map and in the turn order. |
| `cena/combate/0` to `3`, `cena/combate/torre` | Behind a fight, by region; `torre` is the last fight. Creatures stand on the upper half, heroes on the lower. |
| `cena/<village>`, `cena/<landmark>`, `cena/<site>` | The top of that place's screen. |
| `cena/fim/sino`, `cena/fim/estrada` | The bell and the ending won; the ending lost. |

## What is in this folder

- `catalogo.json`: every picture in words (who or what it is, the flat background to ask for, its size in the game), the shared style (`estilo`), and the **waves** (`ondas`): the order to make them in.
- `ferramentas/gerar.py`: asks Cloudflare Workers AI (FLUX.2 klein 4B) for each picture, in wave order, and saves the sources in `raw/`. It keeps a neuron budget and stops by itself. Python 3 standard library only.
- `ferramentas/preparar.py`: cuts the flat background out of the figures, trims and sizes everything, and writes the WebP files in `web/static/games/neve/` and the list in `figuras.json`. Needs Pillow.
- `raw/` and `revisao/`: the sources, the day's ledger, rejected pictures and the review sheets. Local only: git ignores them.

## Painting the game, wave by wave

There are 61 pictures in 6 waves. Each wave leaves the game better and whole: stop after any of them.

| Wave | What | Pictures | Budget (ledger) |
|---|---|---|---|
| 1 | The game's face: the poster and the six heroes | 7 | ~1,600 |
| 2 | Campos de Trigal, where every journey starts: its fight scene, village, six creatures, two landmarks and one site | 11 | ~2,500 |
| 3 | Both endings, the tower, the Invernia and her heart, and the five omens | 10 | ~2,300 |
| 4 | Bosque de Cobre | 12 | ~2,750 |
| 5 | Charneca das Brumas | 11 | ~2,500 |
| 6 | Serra do Sino | 10 | ~2,300 |

`python3 -I ferramentas/gerar.py --lista` prints the same plan with every prompt, and what is still missing.

### The quota

- The free allocation is **10,000 neurons per UTC day for the whole Cloudflare account**. It resets at 00:00 UTC (21:00 in Brasília). On the Workers Free plan going over only fails; it never charges.
- Every picture here is 4 tiles of 512×512: about **104 neurons** on the price table (26.05 per tile). On this account real use has come out at 1.6 to 2.2 times the table, so the ledger counts **229 per call**, failed calls included.
- The default cap is **5,000 a day by the ledger: 21 calls**. Other tools and the hub's game master (Vel Aster) may draw from the same account, so don't raise it without asking Nelson. `python3 -I ferramentas/gerar.py 9000` raises it for one run (39 calls).
- The ledger (`raw/ledger.json`) is an estimate. The account's dashboard (Workers AI, usage) is the truth: look at it after the first wave and say in the PR how the two compare.
- Expect to redo about one picture in four. With the default cap that is **about a wave a day, six days in all**; the first day is for wave 1 and for settling the style.

### 0. Once, on the Mac

```bash
cd games-night
git fetch origin && git switch neve/painted-art        # this work's branch
grep -c '^CLOUDFLARE_' .env                            # 2: the account id and the token (never print them)
python3 -m venv ~/.venvs/neve-arte && source ~/.venvs/neve-arte/bin/activate
pip install pillow
cd docs/games/neve/arte
python3 -I ferramentas/gerar.py --lista --onda 1       # needs no credentials: the plan and the prompts
```

`.env` at the repo's root needs `CLOUDFLARE_ACCOUNT_ID` and `CLOUDFLARE_AI_TOKEN`, a token that may use Workers AI: the same two the art tools of Vel Aster and Fundo do Poço read. Git ignores the file. Never print, copy or commit it.

To see the pictures in the game, run it as [CONTRIBUTING.md](../../../../CONTRIBUTING.md#run-it-locally) says: the account service, Postgres, `./dev.sh`, and `npm run dev` in `web/`. Log in as a test person (`ana@example.test`).

### 1. One wave

Do a wave whole before starting the next. From `docs/games/neve/arte/`:

```bash
python3 -I ferramentas/gerar.py --onda 1    # asks for what is missing in the wave; stops at the cap or when the quota ends
python3 ferramentas/preparar.py             # everything in raw/ becomes the game's; writes the review sheets
open revisao/folha.jpg revisao/rostos.jpg   # every picture as the game has it, and the round portraits
```

1. **Read what `gerar.py` printed.** `ok` is a picture saved; `falhou` gives the service's reason. It ends with what each wave still lacks.
2. **Look at every new picture** in `raw/` at full size, then at the two sheets, against [the list below](#before-accepting-a-picture).
3. **Redo what fails.** Change its words in `catalogo.json` if the words were the problem ([what to change](#when-a-picture-comes-out-wrong)), then:
   ```bash
   python3 -I ferramentas/gerar.py --refazer heroi/bento inimigo/salteador   # the old ones go to raw/recusadas/
   python3 ferramentas/preparar.py
   ```
   Two or three tries for a hard picture is normal. After three, rewrite its description instead of trying again.
4. **See it in the game** (`npm run dev` reloads by itself), on a phone-sized window (390 px wide) and on a short one (375×547):
   - wave 1: the home page and `/jogos/neve` (the poster under the game's name, at 390 px and ~1440 px), then create a room, start a match and look at the choice of heroes, their sheets and a first fight;
   - wave 2: the first village, a fight in the fields, the two landmarks and the barn on the map of the first region;
   - later waves: the sheets are enough for most; open the game for the fight scene and one creature of each wave.
5. **Run the site's checks:** `npm run check` and `npm run build` in `web/`.
6. **Commit the wave** (next section) and push. Say in the PR which wave went in and what was redone.

The first wave decides the style for all the others. If the heroes don't look like one hand painted them, change `estilo` in the catalogue now and redo the wave: after it, the style stays.

### 2. What to commit

One commit per wave, in English, for example `neve: painted poster and heroes`:

- `web/static/games/neve/figuras/*.webp` and `web/static/games/neve/cenas/*.webp`;
- `web/src/lib/games/neve/art/figuras.json`;
- `docs/games/neve/arte/catalogo.json`, when a description changed (also any `rosto` or `foco` added).

Never `raw/`, `revisao/`, `.env` or anything outside the game's folders: the pull request is a game one (`neve: …`), and the `scope` check refuses the rest. Before each push, look at `git status` and `git diff --stat` for anything that shouldn't be there.

`preparar.py` rewrites `figuras.json` from what is in `raw/`, so keep `raw/` between days: a picture missing from it goes back to its drawing in code. A figure should come out under about 80 KB and a scene under about 120 KB.

Once waves 1 and 2 are in, retake the six pictures of the game's page (`web/static/games/neve/screens/*.jpg`: same names, a phone 390 px wide, JPEG), since they show the heroes and the first region.

### 3. Done

Merging deploys to production, and Nelson does it. The pull request can be marked ready after any whole wave, once he has looked at the pictures. In it: the review sheet of each wave (`revisao/folha.jpg`), screenshots of the home page and of a fight at 390 px, how many calls and neurons each day took, and which pictures still are drawings.

## Before accepting a picture

Every picture:

- It doesn't look like a known character, creature or place from any anime, game or film. When in doubt, redo it with other words.
- No hero has somebody else's features: no pale-haired elf mage, no long purple hair, no red-haired axe warrior, no blue-haired hero with a cape.
- No letters, numbers, marks, frames or signatures anywhere.
- The same hand as the others: thin ink line, soft watercolor, muted colors, calm light. Not glossy, not 3D, not a photo, not pixel art.
- Nothing cruel or gory: the game is gentle, and creatures are odd more than frightening.

A figure (`heroi/`, `inimigo/`):

- One figure only, whole from head to feet, with nothing cut by the edge and no ground or shadow painted under it.
- The background came out flat, and `preparar.py` cut it clean: no colored fringe, no holes in the figure, no leftover patch between an arm and the body. Look at it on the sheet's light paper and in a fight.
- It matches its description in the catalogue: age, clothes, what it carries. The six heroes keep their height order (`estatura`).
- Its round portrait in `revisao/rostos.jpg` shows the face (or the head, for a creature), centered. It has to read at 44 px.
- It faces the front, turned slightly to one side.

A scene (`cena/`):

- A lot of calm, empty space, and nobody in it (only the poster and `fim/sino` have people, small and seen from behind).
- A fight scene (`combate/…`) has an open sky on top and plain ground below, with nothing that looks like a creature or a person.
- The poster keeps what matters in the middle (it is cut to different shapes), its tower is visible, and its bottom fifth is plain: the game's name goes there.

## When a picture comes out wrong

| What happened | What to do |
|---|---|
| The background isn't flat, or the figure has its color (a green cloak on green) | Change the figure's `"fundo"` in the catalogue: `"magenta"` for green or yellow figures, the default green for red, pink or purple ones. Redo it. |
| Part of the figure was cut away with the background, or a patch of background stayed | Usually the same cause: change `"fundo"` and redo. A pale figure (ice, snow, mist) needs `"magenta"`. |
| Feet, a weapon or a hat cut by the edge | Redo it. If it happens twice, add "small in the frame, with a wide margin on every side" to its `desc`. |
| Two figures, or a figure with a landscape | Redo it. If it insists, take plural or scenery words out of `desc` ("stalks around her feet" may bring a field). |
| The round portrait misses the face | Put `"rosto": [x, y, side]` on the figure: the center and the side of a square, as parts of the picture's **width**, measured on the file in `web/static/games/neve/figuras/`. Run `preparar.py` again: no new call. |
| A scene is cut in the wrong place | Put `"foco": [x, y]` on the scene: `[0.5, 0]` keeps the top, `[0.5, 1]` the bottom. Run `preparar.py` again: no new call. |
| `falhou … flagged` | The content filter. `gerar.py` already tried a gentler wording. Make the description milder and more original: it has happened with old faces, bared teeth, and anything close to a famous character. |
| It looks like a known character | Change what makes it so (hair color and cut, the outfit's colors, the weapon) in `desc`, and redo. Don't keep it "for now". |
| Letters or a signature | Redo it; add "no text, no lettering" to its `desc` if it comes back. |
| One picture's style is off | Redo it. If several are, the style is drifting: add what is missing to `estilo` (it goes into every prompt) and redo the ones already made in this wave. |
| `A cota do dia acabou` | The day's allocation is used up, here or somewhere else on the account. Go on after 00:00 UTC; what is in `raw/` stays. |
| `A conta recusou o pedido` | The `.env` keys are wrong or the token lacks Workers AI access. Stop and ask Nelson. |
| `Quatro imagens seguidas falharam` | Something else is wrong (the service, the network, the model's name). Read the reasons printed, and don't run it in a loop. |

`"estatura"` is how tall someone is next to the tallest hero; `"altura"` is the height of the figure's file, in pixels (twice what a phone shows).
