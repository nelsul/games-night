# Antes da Neve: the art

Three kinds of pictures, each made its own way:

| What | How it is made | Where the tools are |
|---|---|---|
| People, creatures, and what they hold | Faceted 3D models. The game draws them in a fight, and shows stills of them everywhere else. | `ferramentas/modelos/` here, from the masters in [../research/prototipo-poligonos/](../research/prototipo-poligonos/README.md) |
| Places, the villages' people, the poster, and the scenes of the story | Painted with Gemini (Nano Banana 3) | `ferramentas/` here, and for the newest ones `cenas.py` in the same research folder |
| Items | Painted by the same hand; weapons, shields and outfits after their own 3D models | `icones.py`, in the same research folder |

A scene or an item that isn't in `figuras.json` goes back to a drawing in code (SVG, in `web/src/lib/games/neve/art/` and `mapa/`). This guide is for changing a picture or painting a new one.

- [How a picture is replaced](#how-a-picture-is-replaced)
- [What is in this folder](#what-is-in-this-folder)
- [Step 0: once, on the Mac](#step-0-once-on-the-mac)
- [Step 1: the painter and the style](#step-1-the-painter-and-the-style)
- [Step 2: paint the game, wave by wave](#step-2-paint-the-game-wave-by-wave)
- [Before accepting a picture](#before-accepting-a-picture)
- [When a picture comes out wrong](#when-a-picture-comes-out-wrong)
- [What stays drawn in code](#what-stays-drawn-in-code)

## How a picture is replaced

The game looks for each picture in `web/src/lib/games/neve/art/figuras.json` (through `art/pintadas.ts`). If `heroi/bento` is listed there, the painted Bento shows up everywhere; if it isn't, the drawing does. No other file changes, so the game works at every step, with any mix of painted and drawn pictures.

| Key in `figuras.json` | How many | Where it shows |
|---|---|---|
| `cena/poster` | 1 | The home page's carousel, the game's page (`/jogos/neve`) and room invites. The game's name sits over its dark bottom edge. |
| `heroi/<id>` | 10 | Choosing heroes, still fights, and the round portraits everywhere. **Not painted:** pictures of the 3D figures (see below). |
| `heroi/<id>/caido` | 10 | The same hero fallen, for still fights. A picture of the 3D figure. |
| `inimigo/<id>` | 39 | Meeting creatures, still fights, and their round portraits on the map and in the turn order. Pictures of the 3D figures. |
| `cena/combate/0` to `3`, `cena/combate/torre` | 5 | Behind a fight, by region; `torre` is the last fight. Heroes stand on the left and creatures on the right, face to face, all on the ground of the picture's lower half (`partes/Palco.svelte`), so that half has to be open ground. |
| `cena/<village>`, `cena/<landmark>`, `cena/<site>` | 16 | The top of that place's screen. |
| `cena/evento/<id>` | 24 | The top of an event's screen. Until it is painted, the region's fight scene. |
| `cena/bau/0` to `3` | 4 | The top of a chest's screen, by region. Until it is painted, the region's fight scene. |
| `cena/fim/sino`, `cena/fim/estrada` | 2 | The top of the tower and the ending won; the ending lost. |
| `peca/sino` | 1 | The great bell, alone and cut out, so it can swing. `"sino": [x, y, width]` on `cena/fim/sino` says where it hangs: its pivot and its width, as parts of the scene's width, height and width. |
| `cena/combate/0_neve` to `2_neve`, `cena/<village>_neve` | 6 | The same place under snow, for the fights and villages of the first three regions once winter is here. The Serra is always white. |
| `item/<id>` | 77 | Every item, small: the bag, a hero's sheet, shops, loot, the item list in a fight. An item and its improved version (`+`) share one. Until it is painted, its glyph. |
| `mapa/<kind>` | 9 | What stands on a hex: `vila`, `fogueira`, `marco`, `sitio`, `evento`, `bau`, `passagem`, `passagem_aberta`, `torre`. |
| `mapa/terreno/<name>` | 13 | The patch drawn on each hex: `campo`, `floresta`, `pinhal`, `charco`, `encosta`, `neve_funda`, `penhasco`, and a `_inverno` version of six of them, shown from the frost on. Water stays drawn: a river crosses many hexes, and painted it was a row of little ponds. The hex's color under it is still the season's. |

A figure also gets its round portrait as a small file of its own (`rostos/`), cut from the picture as it was painted, so portraits stay sharp.

**Heroes and creatures are 3D figures now**, and their pictures are taken from them by `ferramentas/modelos/` (how: [graficos.md](../graficos.md#where-the-figures-come-from)). What this guide says about painting figures and poses is how they were made before. `preparar.py` still thinks those pictures are its own: running it would remove them and put the old ones back, so take `heroi`, `inimigo` and the poses out of it first.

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
grep -cE '^GEMINI_API_KEY' .env                       # 1: never print the values
python3 -m venv ~/.venvs/neve-arte && source ~/.venvs/neve-arte/bin/activate
pip install pillow
cd docs/games/neve/arte
python3 -I ferramentas/gerar.py --lista --onda 1                      # needs no credentials: the plan and the prompts
```

`.env` at the repo's root needs `GEMINI_API_KEY` (and `CLOUDFLARE_ACCOUNT_ID` and `CLOUDFLARE_AI_TOKEN` only for `--servico cloudflare`): the same ones the hub's game master (Vel Aster) and the other games' art tools read. Git ignores the file. **Never print, copy or commit it.**

**Pictures are never free on Gemini.** The key's project needs billing turned on, and it has a monthly spending cap that Vel Aster may share: when it is reached, `gerar.py` stops and says so. Ask Nelson to raise it. Don't turn billing on, don't make another key, and don't go on with the other service.

To see the pictures in the game, run it as [CONTRIBUTING.md](../../../../CONTRIBUTING.md#run-it-locally) says: the account service, Postgres, `./dev.sh`, and `npm run dev` in `web/`. Log in as a test person (`ana@example.test`).

## Step 1: the painter and the style

One service paints the whole game, so that everything looks like one hand made it. Workers AI (FLUX.2 klein 4B) and Gemini (Nano Banana 3) painted the same 18 pictures (`comparacao` in the catalogue) and **Nelson chose Gemini**: `"servico": "gemini"`. Don't mix the two inside the game.

The style is that of a quiet modern Japanese fantasy anime: thin clean lines, flat pale colors with one soft shadow, calm daylight; scenes in soft gouache. Characters and creatures are original. The words are in the catalogue: `estilo` (heroes), `estilo_inimigo`, `estilo_cena`, `estilo_objeto` (items and map pieces).

What the first waves taught, now in the prompts:

- **A fight is one place.** Everybody stands on the same ground, heroes on the left and creatures on the right, facing each other, in sizes that make sense together (`SIZE` in `partes/palco.ts`) and with a shadow. Only what flies or hovers leaves the ground, and then its shadow stays there. So a fight scene has flat open ground over its lower half and nothing standing in front.
- **In a fight the pictures move** (`web/src/lib/games/neve/animacao/`). Code bends each figure while it breathes, strikes and takes a blow. What kind of body a creature has (a beast with a tail, a robe, mist, a flame) is in `animacao/corpos.ts`: a new creature that isn't a person needs a line there.
- **The poses of one person are painted in one picture**, in two rows of cells. Asked for one by one, the face, the clothes and the size change. In the catalogue (`poses`), each has a name the game knows: `pronto` (ready), `arma` (winding up), `mira` (at full stretch, held while the slots settle), `golpe` (the blow), `fim` (after it), `defende`, `gesto` (a skill, an item, a howl, a blow on everybody), `apanha` (hit), `vence`, `voa` (off the ground, out of reach) and `cai` (a creature beaten). `mira` or `fim` may be missing: the nearest one shows. Creatures have `pronto`, `arma`, `golpe`, `gesto`, `apanha` and `cai`. Heroes face the right and creatures the left; a pose that came out looking the other way goes in `espelhar` and is turned when it is cut. The weapon a hero is painted with is the one they start with: with another kind of weapon in hand, their body moves and the pose stays.
- **A pose is held by a point that doesn't move** (`hold` in `preparar.py`): people by their feet, creatures by the middle of their body, because their paws on the ground change from pose to pose and the whole animal would jump. `"ancora": {"apanha": 0.1}` on somebody's poses moves one of them toward its front, in heights of the figure.
- **The same place in another season is painted over its own picture** (`"ref"` and `"muda"` on a scene): nothing in it moves, and the game can go from one to the other.
- **What moves is painted apart from where it is** (`pecas`): the tower without its bell, and the bell.
- **One tower.** The map's piece, the last fight and the ending show the same one: a square base of gray stone and an open frame of dark timber.
- **Nothing loose around a figure or an item:** no sparks, smoke, steam, dust, spores or falling snow. They are cut badly and look like dirt.
- **The subject is large in the picture.** A scene is a strip about 390 px wide on a phone: ask for "a close view" or "large in the picture".
- **Long weapons and tools lie on the same diagonal**, lower left to upper right, short and thick in proportion: upright, they are a scratch at 31 px.
- **Read the game's text first** (`events.go`, `places.go`, `items.go`): the picture shows what it says, and the same thing looks the same everywhere (Alda's buckler has the bell that Bento's shield has).
- **Say what the world isn't** when it slips: "no poles, no wires, no paved road", "no laces, no eyelets".

## Step 2: paint the game, wave by wave

All fifteen are done. The game was whole after each of them, and the same steps serve for a new picture.

| Wave | What | Pictures | Once each |
|---|---|---|---|
| 1 | The game's face: the poster and the six heroes | 7 | $0.35 |
| 2 | Campos de Trigal, where every journey starts: fight scene, village, six creatures, two landmarks, one site | 11 | $0.55 |
| 3 | Both endings, the tower, the Invernia and her heart, the five omens | 10 | $0.50 |
| 4 | The map: what stands on a hex, and the ground | 22 small | $0.74 |
| 5 | Bosque de Cobre | 12 | $0.60 |
| 6 | Charneca das Brumas | 11 | $0.55 |
| 7 | Serra do Sino | 10 | $0.50 |
| 8 | Everyday items: what heroes start with, what shops sell, what gets used up | 41 small | $1.38 |
| 9 | The events and chests of the Campos and the Bosque | 14 | $0.71 |
| 10 | The events and chests of the Charneca and the Serra | 14 | $0.71 |
| 11 | Good and rare items, and the relics | 36 small | $1.21 |
| 12 | The fallen heroes | 6 | $0.31 |
| 13 | The heroes in motion: eight poses each | 6 large | $0.69 |
| 14 | The creatures in motion | 31 large | $3.57 |
| 15 | The heroes with other weapons, the bell, and winter | 6 large, 7 | $1.05 |
| | | **244** | **~$13.50** |

`python3 -I ferramentas/gerar.py --lista` prints the same plan with every prompt, and what is still missing.

The fallen heroes come last because each is painted from the hero's own accepted picture, which goes along as a reference.

### The budget

- Every call is paid: $0.113 at 4K (a sheet of poses), $0.0504 at 2K, $0.0336 at 1K, a fraction of a cent more for a reference picture.
- The default cap is **$5 a day by the ledger** (`raw/gemini/ledger.json`). `--teto 12` raises it for one run.
- The ledger is an estimate: the service's dashboard is the truth.
- Its pictures carry an invisible watermark (SynthID). Nothing to do about it; it doesn't show.

### One wave

Do a wave whole before starting the next. From `docs/games/neve/arte/`:

```bash
python3 -I ferramentas/gerar.py --onda 1    # asks for what is missing in the wave; stops at the cap or when the service says so
python3 ferramentas/preparar.py             # everything in raw/<service>/ becomes the game's; writes the review sheets
open revisao/folha.jpg revisao/rostos.jpg revisao/miudos.jpg revisao/poses.jpg
```

1. **Read what `gerar.py` printed.** `ok` is a picture saved; `falhou` gives the service's reason; `espera` is a picture waiting for another to be painted first. It ends with what each wave still lacks.
2. **Look at every new picture** in `raw/<service>/` at full size, then at the sheets (`folha.jpg`: everything; `rostos.jpg`: the round portraits; `miudos.jpg`: items and map pieces at a phone's size and at twice that; `poses.jpg`: everybody's poses on the line of the ground), against [the list below](#before-accepting-a-picture).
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
   - wave 13: a blow, a defense and a victory with each hero;
   - wave 15: a hero with each kind of weapon, the bell ringing, a fight and a village after the first snow;
   - wave 14: each creature waiting, striking, taking a blow and beaten;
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
- The same hand as the others: thin clean line, flat pale colors, calm light. Not glossy, not 3D, not a photo, not pixel art.
- Nothing cruel or gory: the game is gentle, and creatures are odd more than frightening.

A figure (`heroi/`, `inimigo/`):

- One figure only, whole from head to feet, with nothing cut by the edge and no ground or shadow painted under it.
- Cut clean from its background: no colored fringe, no holes in the figure, no leftover patch between an arm and the body. Look at it on the sheet's light paper and in a fight.
- It matches its description in the catalogue: age, clothes, what it carries. The six heroes keep their height order (`estatura`).
- Its round portrait in `revisao/rostos.jpg` shows the face (or the head, for a creature), centered. It has to read at 44 px.
- It is turned a little to one side: a creature to the left, toward the heroes. A figure that came out looking the other way goes in `MIRRORED`, in `partes/palco.ts`.

A fallen hero (`heroi/<id>/caido`):

- Plainly the same person as the standing picture: face, hair, clothes, colors. Put the two side by side.
- Down but not hurt: kneeling or sitting, tired. No wounds, no blood.
- Lower than the standing figure, and still whole inside the picture.

A scene (`cena/`):

- Calm space around one clear subject, large enough to read on a phone. Nobody in it, except where the catalogue says so (the poster, `fim/sino` and the events whose text has somebody).
- A fight scene (`combate/…`) has an open sky on top and plain ground below, with nothing that looks like a creature or a person.
- The poster keeps what matters in the middle (it is cut to different shapes), its tower is visible, and its bottom fifth is plain: the game's name goes there.
- An event shows what its text says is there, and nothing that gives away how it ends.

An item (`item/`) or a map piece (`mapa/`):

- One thing only, whole, with a clear outline, large in its square.
- It reads on `revisao/miudos.jpg` at the smaller size: you can tell a bow from a staff, a village from a campfire. If you have to guess, redo it with fewer details.
- Two items never look alike: the three scrolls differ by their ribbon, the bells by their metal and size, the staffs by what is on top.
- A map piece is seen from the front and only a little from above, all at the same angle, with no slab of earth under it. Its winter version is the same thing under snow, not another thing, and the open gate is the closed one: `"de"` in the catalogue names the picture each starts from.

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
| `two drawings touch; paint it again` | A blade or a cloak reaches the next cell. Redo it; if it insists, add "short enough to stay inside its own cell" to that pose. |
| In a sheet of poses, something disappears in one of them (a weapon, a feather), or a blow goes the wrong way | Say it in that pose's words ("the falchion still gripped in the other hand", "toward the RIGHT edge of the picture") and redo the sheet. |
| A gesture is ignored twice (a finger on the lips came out as folded hands) | Ask for another one that says the same with the whole body (an arm raised, palm open). |
| A creature jumps when it changes pose | Its body is held in the middle already; if one pose still looks off, give it an `"ancora"`. Run `preparar.py` again: no new call. |
| Somebody changes size when they move | `"pronto"` on their poses is how tall the ready pose is next to the figure standing straight (Bento stands in a crouch: 0.94). In a sheet of other weapons `"regua"` names the pose that is measured. Run `preparar.py` again: no new call. |
| An item or a map piece is a blur when small | Redo it with fewer details in `desc`. If many are, make the line thicker in `estilo_objeto` and redo the wave. |
| `falhou … flagged`, or Gemini answers with words in place of a picture | The content filter. `gerar.py` already tried a gentler wording. Make the description milder and more original: it has happened with old faces, bared teeth, and anything close to a famous character. |
| It looks like a known character | Change what makes it so (hair color and cut, the outfit's colors, the weapon) in `desc`, and redo. Don't keep it "for now". |
| Letters or a signature | Redo it; add "no text, no lettering" to its `desc` if it comes back. |
| One picture's style is off | Redo it. If several are, the style is drifting: add what is missing to `estilo` (it goes into every prompt) and redo the ones already made in this wave. |
| `O serviço disse que por agora acabou` | Cloudflare: the day's allocation is used up, here or somewhere else on the account; go on after 00:00 UTC. Gemini: a limit of the key's project, often its monthly spending cap: stop and ask Nelson. What is in `raw/` stays. |
| `A conta recusou o pedido` | The `.env` keys are wrong, or the key may not use the service (on Gemini: no billing). Stop and ask Nelson. |
| `Quatro imagens seguidas falharam` | Something else is wrong (the service, the network, the model's name, the request's fields). Read the reasons printed, and don't run it in a loop. |

`"estatura"` is how tall someone is next to the tallest hero; `"altura"` and `"tamanho"` are the most pixels a picture's file gets (a figure's height, a scene's width and height); `"lado"` is the side of a map piece's square, and `"escala"` how much of it the piece fills (grass isn't as tall as a tree).

## What stays drawn in code

On purpose, even when every picture above is painted:

- **The game's name and every word.** Models can't be trusted with letters; `Title.svelte` sets the name in type.
- **The small signs of the interface:** attributes, states, buttons, the dice, the calendar, the weather. They are read, not looked at, and have to be sharp at 13 px.
- **The map's board:** the hexes, their color (which follows the season), the road, the fog, the way a hero will walk. Only what is drawn on a hex is painted.
