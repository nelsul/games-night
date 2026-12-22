# Antes da Neve: the art

**Today every picture is drawn in code** (SVG, in `web/src/lib/games/neve/art/`, `mapa/` and `KeyArt.svelte`). The game is complete with them. The tools here make painted ones to take their place, one at a time, the most important first, until the whole game is painted: **196 pictures in 12 waves**.

- [How a picture is replaced](#how-a-picture-is-replaced)
- [What is in this folder](#what-is-in-this-folder)
- [Step 0: once, on the Mac](#step-0-once-on-the-mac)
- [Step 1: choose the painter](#step-1-choose-the-painter-workers-ai-or-nano-banana-3): the comparison between Workers AI and Nano Banana 3
- [Step 2: paint the game, wave by wave](#step-2-paint-the-game-wave-by-wave)
- [Before accepting a picture](#before-accepting-a-picture)
- [When a picture comes out wrong](#when-a-picture-comes-out-wrong)
- [What stays drawn in code](#what-stays-drawn-in-code)

## How a picture is replaced

The game looks for each picture in `web/src/lib/games/neve/art/figuras.json` (through `art/pintadas.ts`). If `heroi/bento` is listed there, the painted Bento shows up everywhere; if it isn't, the drawing does. No other file changes, so the game works at every step, with any mix of painted and drawn pictures.

| Key in `figuras.json` | How many | Where it shows |
|---|---|---|
| `cena/poster` | 1 | The home page's carousel, the game's page (`/jogos/neve`) and room invites. The game's name sits over its dark bottom edge. |
| `heroi/<id>` | 6 | Choosing heroes, fights, a hero's sheet, "Comitiva" on the game's page, and the round portraits everywhere (map, turn order, cards). |
| `heroi/<id>/caido` | 6 | A hero at 0 of life in a fight, in place of the tilted gray figure. |
| `inimigo/<id>` | 31 | Meeting creatures, fights, and their round portraits on the map and in the turn order. |
| `cena/combate/0` to `3`, `cena/combate/torre` | 5 | Behind a fight, by region; `torre` is the last fight. Creatures stand on the upper half, heroes on the lower. |
| `cena/<village>`, `cena/<landmark>`, `cena/<site>` | 16 | The top of that place's screen. |
| `cena/evento/<id>` | 24 | The top of an event's screen. Until it is painted, the region's fight scene. |
| `cena/bau/0` to `3` | 4 | The top of a chest's screen, by region. Until it is painted, the region's fight scene. |
| `cena/fim/sino`, `cena/fim/estrada` | 2 | The bell and the ending won; the ending lost. |
| `item/<id>` | 77 | Every item, small: the bag, a hero's sheet, shops, loot, the item list in a fight. An item and its improved version (`+`) share one. Until it is painted, its glyph. |
| `mapa/<kind>` | 9 | What stands on a hex: `vila`, `fogueira`, `marco`, `sitio`, `evento`, `bau`, `passagem`, `passagem_aberta`, `torre`. |
| `mapa/terreno/<name>` | 15 | The patch drawn on each hex: `campo`, `floresta`, `pinhal`, `charco`, `encosta`, `neve_funda`, `agua`, `penhasco`, and a `_inverno` version of seven of them, shown from the frost on. The hex's color under it is still the season's. |

A figure also gets its round portrait as a small file of its own (`rostos/`), cut from the picture as it was painted, so portraits stay sharp.

## What is in this folder

- `catalogo.json`: every picture in words (who or what it is, the background to ask for, its size in the game), the shared styles (`estilo`, and `estilo_objeto` for items and map pieces), the **waves** (`ondas`: the order to make them in), the pictures both services paint to be compared (`comparacao`), and **which service paints the game** (`servico`).
- `ferramentas/gerar.py`: asks a service for each picture, in wave order, and saves the sources in `raw/<service>/`. It keeps a budget and stops by itself. Python 3 standard library only.
  - `cloudflare`: Workers AI, FLUX.2 klein 4B, counted in neurons. Figures are asked for on a flat green or magenta background, which `preparar.py` cuts away.
  - `gemini`: the Gemini API, Nano Banana 3 (`gemini-nano-banana-3`), counted in dollars. Figures are asked for with a transparent background.
- `ferramentas/preparar.py`: cuts the figures, items and map pieces out of their background, trims and sizes everything, and writes the WebP files in `web/static/games/neve/` and the list in `figuras.json`, from **one** service's pictures. Needs Pillow.
- `ferramentas/comparar.py`: the two services side by side, for the comparison. Needs Pillow. Changes nothing in the game.
- `raw/` and `revisao/`: the sources, each service's ledger, rejected pictures and the review sheets. Local only: git ignores them.

## Step 0: once, on the Mac

```bash
cd games-night
git fetch origin && git switch neve/painted-art        # this work's branch
grep -cE '^(CLOUDFLARE_|GEMINI_API_KEY)' .env        # 3: never print the values
python3 -m venv ~/.venvs/neve-arte && source ~/.venvs/neve-arte/bin/activate
pip install pillow
cd docs/games/neve/arte
python3 -I ferramentas/gerar.py --lista --onda 1                      # needs no credentials: the plan and the prompts
python3 -I ferramentas/gerar.py --lista --servico gemini --comparacao
```

`.env` at the repo's root needs `CLOUDFLARE_ACCOUNT_ID` and `CLOUDFLARE_AI_TOKEN` (a token that may use Workers AI), and `GEMINI_API_KEY` for the comparison: the same three the hub's game master (Vel Aster) and the other games' art tools read. Git ignores the file. **Never print, copy or commit it.**

Two things to know about the Gemini key before the first call:

- **Pictures are never free on Gemini.** The key's project needs billing turned on; if it isn't, the first call fails, and the tool says what the service answered. Ask Nelson: don't turn billing on, and don't make another key.
- The request was written from Google's documentation on 2026-12-22 and **has not been run against the real service** (no key where it was written). If the first call fails with `INVALID_ARGUMENT`, compare `banana()` in `gerar.py` with the REST example in [the image generation guide](https://ai.google.dev/gemini-api/docs/image-generation) and fix the field it names. Say so in the PR.

To see the pictures in the game, run it as [CONTRIBUTING.md](../../../../CONTRIBUTING.md#run-it-locally) says: the account service, Postgres, `./dev.sh`, and `npm run dev` in `web/`. Log in as a test person (`ana@example.test`).

## Step 1: choose the painter (Workers AI or Nano Banana 3)

One service paints the whole game, so that everything looks like one hand made it. Before any wave, both paint the same **18 pictures** from the same words, and Nelson picks.

| | Cloudflare Workers AI | Gemini API |
|---|---|---|
| Model | FLUX.2 klein 4B | Nano Banana 3 |
| Price | Free up to 10,000 neurons a day for the whole account; ~104 neurons a picture on the price table, 229 by the ledger | $0.0504 a picture at 2K, $0.0336 at 1K; no free pictures |
| Size asked | 768×1024, 1024×1024, 1024×576; 512×512 for items and map pieces | 2K (3:4, 1:1, 16:9, 5:4); 1K for items and map pieces |
| Background of a figure | Flat green or magenta, cut away by `preparar.py` | Transparent, straight from the model |
| The 18 pictures | ~3,500 neurons by the ledger: one day, under the cap | ~$0.85 |
| The whole game, once each | ~27,850 neurons by the ledger | ~$8.20 |
| The whole game, with redos | ~35,000 at one redo in four: 7 days at the cap, 4 days at 9,000 | ~$10 at one redo in four; ~$33 at four tries each |

The 18 (`comparacao` in the catalogue): the poster, the six heroes, three creatures (a simple one, an animal, a giant), a fight scene, a village, an event, three items and two map pieces. They are the first pictures of the game either way, so nothing is painted twice for the winner.

### Run it

```bash
python3 -I ferramentas/gerar.py --comparacao                      # Cloudflare; day 1, under the default cap
python3 -I ferramentas/gerar.py --servico gemini --comparacao     # Gemini; under the default cap of $5
python3 ferramentas/comparar.py
open revisao/comparacao-*.jpg
```

Each service may redo a picture **twice at most** (`--refazer`, with `--servico gemini` for Gemini's), and never by changing its words: the words are the same for both. Write down every redo and why.

Then see each in the game, one after the other, and take the same four screenshots of each at 390 px wide (home page, the choice of heroes, a hero's sheet, the first fight):

```bash
python3 ferramentas/preparar.py --servico cloudflare    # the game now shows Cloudflare's 18
python3 ferramentas/preparar.py --servico gemini        # the game now shows Gemini's 18
```

### What to look at

Score each service from 1 to 5 on each line, looking at the sheets and the screenshots, and say what decided each score in a few words:

| | What to look at |
|---|---|
| The style | Thin ink line, soft watercolor, muted colors, calm light. Not glossy, not 3D, not a photo. |
| One hand | Put the six heroes side by side: could one person have painted them all? And the creatures with them? |
| The description | Age, clothes, what each one carries, as the catalogue says. |
| Original | Nothing that looks like a known character or creature. A single doubt here is a "would not ship". |
| The cut-out | No colored fringe, no holes, no patch of background left, feet and weapons whole. |
| The round portrait | The face reads at 44 px (the small circle on the sheet). |
| Small pieces | The three items and two map pieces read at 28 px (the smallest on the sheet). |
| The scenes | Calm, empty, nobody in them, no letters; the poster's bottom fifth plain. |
| Defects | Hands, eyes, extra limbs, letters, signatures, frames. |
| First try | How many of the 18 were good at once, after one redo, after two, never. |
| Cost and time | Calls, the ledger's count, **what the service's own dashboard shows**, and minutes from start to end. |

### Decide

Post in the PR: the three `comparacao-*.jpg` sheets, the two sets of four screenshots, the score table and the costs. **Nelson decides.** As a recommendation to give him:

- Count the pictures of each service that would not ship even after two redos. The one with fewer wins.
- If they are level, Cloudflare wins: it is free and its tools have been used in two other games.
- Gemini wins only if it is clearly better where it matters most (the six heroes as one cast, and the small pieces), since the whole game then costs about $10 to $33.

The tools paint and prepare one service at a time on purpose: don't mix the two inside the game.

Once decided, set `"servico"` in `catalogo.json` to the winner and commit that. Its 18 pictures are already in `raw/<service>/` and count as done.

## Step 2: paint the game, wave by wave

Each wave leaves the game better and whole: stop after any of them.

| Wave | What | Pictures | Cloudflare (ledger) | Gemini |
|---|---|---|---|---|
| 1 | The game's face: the poster and the six heroes | 7 | ~1,600 | $0.35 |
| 2 | Campos de Trigal, where every journey starts: fight scene, village, six creatures, two landmarks, one site | 11 | ~2,500 | $0.55 |
| 3 | Both endings, the tower, the Invernia and her heart, the five omens | 10 | ~2,300 | $0.50 |
| 4 | The map: what stands on a hex, and the ground | 24 small | ~1,400 | $0.81 |
| 5 | Bosque de Cobre | 12 | ~2,750 | $0.60 |
| 6 | Charneca das Brumas | 11 | ~2,500 | $0.55 |
| 7 | Serra do Sino | 10 | ~2,300 | $0.50 |
| 8 | Everyday items: what heroes start with, what shops sell, what gets used up | 41 small | ~2,350 | $1.38 |
| 9 | The events and chests of the Campos and the Bosque | 14 | ~3,200 | $0.71 |
| 10 | The events and chests of the Charneca and the Serra | 14 | ~3,200 | $0.71 |
| 11 | Good and rare items, and the relics | 36 small | ~2,050 | $1.21 |
| 12 | The fallen heroes | 6 | ~1,650 | $0.31 |
| | | **196** | **~27,850** | **~$8.20** |

`python3 -I ferramentas/gerar.py --lista` prints the same plan with every prompt, and what is still missing.

The fallen heroes come last because each is painted from the hero's own accepted picture, which goes along as a reference.

### The budget

**Cloudflare**

- The free allocation is **10,000 neurons per UTC day for the whole account**. It resets at 00:00 UTC (21:00 in Brasília). On the Workers Free plan going over only fails; it never charges.
- A picture of 4 tiles of 512×512 is about 104 neurons on the price table; a small one (1 tile), 26. Real use on this account has come out at 1.6 to 2.2 times the table, so the ledger counts **229 and 57 per call**, failed calls included.
- The default cap is **5,000 a day by the ledger**. Other tools and the hub's game master (Vel Aster) may draw from the same account, so don't raise it without asking Nelson. `--teto 9000` raises it for one run.
- At the default cap, with one redo in four: **about seven days** for the whole game.

**Gemini**

- Every call is paid: $0.0504 at 2K, $0.0336 at 1K, a fraction of a cent more for a reference picture.
- The default cap is **$5 a day by the ledger**. `--teto 12` raises it for one run. The whole game fits in one or two days; the service's own limits (1,000 calls a day and $10 each ten minutes on the first paid tier) are far above what a wave needs.
- Its pictures carry an invisible watermark (SynthID). Nothing to do about it; it doesn't show.

**Both:** the ledger (`raw/<service>/ledger.json`) is an estimate. The service's dashboard is the truth: look at it after the first wave and say in the PR how the two compare.

### One wave

Do a wave whole before starting the next. From `docs/games/neve/arte/`:

```bash
python3 -I ferramentas/gerar.py --onda 1    # asks for what is missing in the wave; stops at the cap or when the service says so
python3 ferramentas/preparar.py             # everything in raw/<service>/ becomes the game's; writes the review sheets
open revisao/folha.jpg revisao/rostos.jpg revisao/miudos.jpg
```

1. **Read what `gerar.py` printed.** `ok` is a picture saved; `falhou` gives the service's reason; `espera` is a picture waiting for another to be painted first. It ends with what each wave still lacks.
2. **Look at every new picture** in `raw/<service>/` at full size, then at the sheets (`folha.jpg`: everything; `rostos.jpg`: the round portraits; `miudos.jpg`: items and map pieces at a phone's size and at twice that), against [the list below](#before-accepting-a-picture).
3. **Redo what fails.** Change its words in `catalogo.json` if the words were the problem ([what to change](#when-a-picture-comes-out-wrong)), then:
   ```bash
   python3 -I ferramentas/gerar.py --refazer heroi/bento inimigo/salteador   # the old ones go to raw/<service>/recusadas/
   python3 ferramentas/preparar.py
   ```
   Two or three tries for a hard picture is normal. After three, rewrite its description instead of trying again.
4. **See it in the game** (`npm run dev` reloads by itself), on a phone-sized window (390 px wide) and on a short one (375×547):
   - wave 1: the home page and `/jogos/neve` (the poster under the game's name, at 390 px and ~1440 px), then create a room, start a match and look at the choice of heroes, their sheets and a first fight;
   - wave 2: the first village, a fight in the fields, the two landmarks and the barn;
   - wave 4: the map on day 1 and, late in a match, under frost and snow; a village, a campfire, a chest, a gate closed and open;
   - waves 8 and 11: the bag, a hero's sheet, a village's market and the loot after a fight;
   - waves 9 and 10: walk onto an event and a chest in each region;
   - wave 12: a fight where a hero falls;
   - other waves: the sheets are enough for most; open the game for the fight scene and one creature of each.
5. **Run the site's checks:** `npm run check` and `npm run build` in `web/`.
6. **Commit the wave** (below) and push. Say in the PR which wave went in and what was redone.

The first wave decides the style for all the others. If the heroes don't look like one hand painted them, change `estilo` in the catalogue now and redo the wave: after it, the style stays.

**Wave 4 is the one to judge hardest.** The drawn map is clean, and its ground follows the season; painted pieces have to beat it at the size of a fingertip. If the ground patches look busy or muddy on a phone, keep the pieces that stand on a hex (`mapa/vila` … `mapa/torre`) and leave the ground drawn: move the `mapa/terreno/…` files out of `raw/<service>/` and run `preparar.py` again.

### What to commit

One commit per wave, in English, for example `neve: painted poster and heroes`:

- `web/static/games/neve/figuras/`, `rostos/`, `cenas/`, `itens/` and `mapa/` (`*.webp`; `preparar.py` owns these folders and removes from them what it no longer makes);
- `web/src/lib/games/neve/art/figuras.json`;
- `docs/games/neve/arte/catalogo.json`, when a description changed (also any `rosto` or `foco` added).

Never `raw/`, `revisao/`, `.env` or anything outside the game's folders: the pull request is a game one (`neve: …`), and the `scope` check refuses the rest. Before each push, look at `git status` and `git diff --stat` for anything that shouldn't be there.

`preparar.py` rewrites `figuras.json` from what is in `raw/<service>/`, so keep `raw/` between days: a picture missing from it goes back to its drawing in code.

A picture is never made larger than it was painted. As a guide, a figure should come out under about 150 KB, a scene under about 250 KB, an item or a map piece under about 15 KB, and the whole game under about 20 MB (`du -sh web/static/games/neve`).

Once waves 1, 2 and 4 are in, retake the six pictures of the game's page (`web/static/games/neve/screens/*.jpg`: same names, a phone 390 px wide, JPEG), since they show the heroes, the first region and the map.

### Done

Merging deploys to production, and Nelson does it. The pull request can be marked ready after any whole wave, once he has looked at the pictures. In it: the review sheets of each wave, screenshots of the home page, the map and a fight at 390 px, how many calls each day took and what they cost, and which pictures still are drawings.

## Before accepting a picture

Every picture:

- It doesn't look like a known character, creature or place from any anime, game or film. When in doubt, redo it with other words.
- No hero has somebody else's features: no pale-haired elf mage, no long purple hair, no red-haired axe warrior, no blue-haired hero with a cape.
- No letters, numbers, marks, frames or signatures anywhere.
- The same hand as the others: thin ink line, soft watercolor, muted colors, calm light. Not glossy, not 3D, not a photo, not pixel art.
- Nothing cruel or gory: the game is gentle, and creatures are odd more than frightening.

A figure (`heroi/`, `inimigo/`):

- One figure only, whole from head to feet, with nothing cut by the edge and no ground or shadow painted under it.
- Cut clean from its background: no colored fringe, no holes in the figure, no leftover patch between an arm and the body. Look at it on the sheet's light paper and in a fight.
- It matches its description in the catalogue: age, clothes, what it carries. The six heroes keep their height order (`estatura`).
- Its round portrait in `revisao/rostos.jpg` shows the face (or the head, for a creature), centered. It has to read at 44 px.
- It faces the front, turned slightly to one side.

A fallen hero (`heroi/<id>/caido`):

- Plainly the same person as the standing picture: face, hair, clothes, colors. Put the two side by side.
- Down but not hurt: kneeling or sitting, tired. No wounds, no blood.
- Lower than the standing figure, and still whole inside the picture.

A scene (`cena/`):

- A lot of calm, empty space. Nobody in it, except where the catalogue says so (the poster, `fim/sino` and a few events), and then small, far, and seen from behind.
- A fight scene (`combate/…`) has an open sky on top and plain ground below, with nothing that looks like a creature or a person.
- The poster keeps what matters in the middle (it is cut to different shapes), its tower is visible, and its bottom fifth is plain: the game's name goes there.
- An event shows what its text says is there, and nothing that gives away how it ends.

An item (`item/`) or a map piece (`mapa/`):

- One thing only, whole, with a clear outline, large in its square.
- It reads on `revisao/miudos.jpg` at the smaller size: you can tell a bow from a staff, a village from a campfire. If you have to guess, redo it with fewer details.
- Two items never look alike: the three scrolls differ by their ribbon, the bells by their metal and size, the staffs by what is on top.
- A map piece is seen a little from above, like a piece on a board, and its winter version is the same thing under snow, not another thing.

## When a picture comes out wrong

| What happened | What to do |
|---|---|
| Cloudflare: the background isn't flat, or the figure has its color (a green cloak on green) | Change the picture's `"fundo"` in the catalogue: `"magenta"` for green or yellow things, `"green"` for red, pink or purple ones. Redo it. |
| Cloudflare: part of the figure was cut away with the background, or a patch of background stayed | Usually the same cause: change `"fundo"` and redo. A pale figure (ice, snow, mist) needs `"magenta"`. |
| Gemini: the picture came with a background painted in | Redo it. `preparar.py` treats a picture with nothing transparent in it like Cloudflare's, and cuts away the color of its border. |
| Feet, a weapon or a hat cut by the edge | Redo it. If it happens twice, add "small in the frame, with a wide margin on every side" to its `desc`. |
| Two figures, or a figure with a landscape | Redo it. If it insists, take plural or scenery words out of `desc` ("stalks around her feet" may bring a field). |
| The round portrait misses the face | Put `"rosto": [x, y, side]` on the figure: the center and the side of a square, as parts of the picture's **width**, measured on the file in `web/static/games/neve/figuras/`. Run `preparar.py` again: no new call. |
| A scene is cut in the wrong place | Put `"foco": [x, y]` on the scene: `[0.5, 0]` keeps the top, `[0.5, 1]` the bottom. Run `preparar.py` again: no new call. |
| A fallen hero isn't the same person | Redo it. If it insists, the standing picture may be hard to copy: add what is being lost (the scar, the hat, the color of the coat) to the hero's `pose`. |
| `espera … falta pintar antes` | That picture is painted from another (a fallen hero from the standing one). Paint that one first. |
| An item or a map piece is a blur when small | Redo it with fewer details in `desc`. If many are, make the line thicker in `estilo_objeto` and redo the wave. |
| `falhou … flagged`, or Gemini answers with words in place of a picture | The content filter. `gerar.py` already tried a gentler wording. Make the description milder and more original: it has happened with old faces, bared teeth, and anything close to a famous character. |
| It looks like a known character | Change what makes it so (hair color and cut, the outfit's colors, the weapon) in `desc`, and redo. Don't keep it "for now". |
| Letters or a signature | Redo it; add "no text, no lettering" to its `desc` if it comes back. |
| One picture's style is off | Redo it. If several are, the style is drifting: add what is missing to `estilo` (it goes into every prompt) and redo the ones already made in this wave. |
| `O serviço disse que por agora acabou` | Cloudflare: the day's allocation is used up, here or somewhere else on the account; go on after 00:00 UTC. Gemini: a limit of the key's project; wait ten minutes, and if it comes back, stop and ask Nelson. What is in `raw/` stays. |
| `A conta recusou o pedido` | The `.env` keys are wrong, or the key may not use the service (on Gemini: no billing). Stop and ask Nelson. |
| `Quatro imagens seguidas falharam` | Something else is wrong (the service, the network, the model's name, the request's fields). Read the reasons printed, and don't run it in a loop. |

`"estatura"` is how tall someone is next to the tallest hero; `"altura"` and `"tamanho"` are the most pixels a picture's file gets (a figure's height, a scene's width and height); `"lado"` is the side of a map piece's square.

## What stays drawn in code

On purpose, even when every picture above is painted:

- **The game's name and every word.** Models can't be trusted with letters; `Title.svelte` sets the name in type.
- **The small signs of the interface:** attributes, states, buttons, the dice, the calendar, the weather. They are read, not looked at, and have to be sharp at 13 px.
- **The map's board:** the hexes, their color (which follows the season), the road, the fog, the way a hero will walk. Only what is drawn on a hex is painted.
