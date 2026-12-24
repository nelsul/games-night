# A new look: simple 3D models in key poses

Two tests of 2026-12-23 for Antes da Neve, where the whole look of the game would change. Everybody is a faceted 3D model with a painted texture, held in key poses instead of moving all the time, in front of a painted scene. The two pictures Tripo rendered of the knight and the sorceress are the quality to keep (`../prototipo3d/raw/p?_v35-rendered_image_url.webp`). A low number of polygons is welcome only where nothing is lost by it.

The first test made a sorceress, a knight and a fight. The second made a hunter, more armors and the first weapons. The third made the whole cast: ten people (six classes, two of each of the five peoples), five outfits for each, their faces in a fight, and thirty-two weapons, all twenty-eight of the game today and four it doesn't have yet. Any of them can use any weapon.

Nothing here is in the game. `raw/` and `relatorio/` are not in git.

## An armor is a whole model

What is worn from the neck to the boots is never laid over something else: each armor is painted and modeled whole, on the same person. The first sheet of a character goes to Gemini with every other one ("the same person exactly, only the clothes change"), and the face stays the same. Only what is hard and has a place of its own is a separate thing: weapons, shields and headgear, built by code from facets, in the same light.

## From a painting to the page

0. **Who, and in what**: `ferramentas/elenco.py` has every person and outfit in words. It writes what to ask for in `pecas.json`, and `pagina/elenco.js` with the outfits whose model is already there: run it again when models arrive.
1. **Four views**, painted by Gemini on one 4K sheet: `ferramentas/pintar.sh id` (one run at a time; `raw/livro.json` counts every call, against a cap in reais). **Look at the sheet before going on.** `ferramentas/cabelo.py` gives light hair another color for free.
2. **Model, skeleton, a light copy, and on the page**: `ferramentas/leva.py id ...`, twelve at a time. It cuts the views apart, asks Tripo for the model (50 credits) and the skeleton (25; a credit is US$ 0.01), and makes the light copy in Blender with `reduzir.py`: from 1.7 million triangles to 16,000, with new texture coordinates and the dense model's color painted on them. It can be run again: nothing is paid for twice, and what Tripo's queue refused (HTTP 429) goes on. `modelar.sh` and `entregar.sh` do the same for one, by steps.
3. **The faces**: first `fotografar.py pagina=rostos`, then `expressoes.py pede person`, `pintar.sh rosto-person-...` and `monta person`. Four expressions are painted once for each person, over the front of the model, and only what changed (brows, eyes, mouth) is kept. In the browser it is projected on the face, so it serves every outfit of theirs.

4. **Another color**, for free: `ferramentas/tingir.py id` changes a range of hues between two heights of the body in the texture on the page (which outfits, and how, is in it).

## The creatures

`pagina/criaturas.js` has all thirty-three: `CRIATURAS` says who each one is, and `criatura(id, { arma, escudo })` hands over the same thing `pessoa()` does (`root`, `poses`, `poe(pose)`, `mix`, `itens`, `alto`…), so a fight doesn't care who is who. They look along +x and show their left side: turn them around (`rotation.y = π`) and they face the heroes. The nine poses are the eight of the people and `cai` (beaten); some have one more (`voo` in the air, `uivo`, `dorme`, `salto`). `congelado(person, outfit, { arma, escudo })` is anybody of ours under the ice, holding whatever is asked for. `quebra('arma')` leaves a stump in the fist, and `quebra('escudo')` takes the shield away.

1. **Paint**: `ferramentas/criaturas.py` writes the requests (from the drawing the game has today) and `pintar.sh id ...` paints them.
2. **With a human body**: `leva.py id ...`, as for the people. Robes that reach the ground and wings get their own bones afterwards, with `ferramentas/vestes.py`.
3. **Beasts, birds, toad and spider**: `leva.py so-modelo id ...` stops at the dense model. `reduzir.py` makes the light copy, `pagina/ossos.html` shows it over a grid, `pagina/ossos.json` says where its joints are, and `ferramentas/ossos.py` builds the skeleton, for free. `pesos.py` works out what each dot follows by how far the bone is walking inside the body.
4. **Last touch of paint**, always after the skeleton: `ferramentas/retoques.py` (ice in three tones with lit ridges and dark creases, the reaper's hat without its ribbon, the ferryman without a face). `mapa.py` tells it where on the body each dot of a texture is.
5. **Hands**: whoever holds nothing has open hands made by code (`pagina/maos.js`; `maos_` in `criaturas.js`), because a painted fist doesn't open. A pose says `maoD` and `maoE` (`GESTO` in that file), and where the right fingers point (`ed`).
6. **Free**: `pelos.py` paints the other two wolves; the wisp, the heart and the ice on the frozen are `pagina/gelo_e_fogo.js`; what they hold is `pagina/armas_criaturas.js`.

```bash
python3 ferramentas/exame.py criaturas
```

```bash
python3 ferramentas/fotografar.py pagina=feras modo=poses so=lobo_de_cobre.nuno
```

`modo=perto poses=arma.golpe cena=combate-3` shows them as large as in a fight, over the game's own places. `modo=bando pose=golpe` puts everybody side by side at their true size, and `modo=roda` shows each one from six sides. In the exam, most of what is left is `estica`: skin that stretches where a beast stands up or a wing opens, looked at one by one.

## In the browser (`pagina/`)

- `bonecos.js`: who there is (`GENTE`), what they can hold (`ARMAS`, `ESCUDOS`, by the ids they have in the game; `novo` is what the game doesn't have yet), and how a body is dressed, armed and put in a pose. When it makes the eight poses of a weapon it corrects them for that body: a foot that would not reach the ground comes nearer, a fist that would not reach the handle slides along it, what would go into the ground is held higher. A long skirt is told from the trousers under it by its shape and its color, and hung from the hips.
- `chaves.js`: the eight poses for each way of fighting (one hand and shield, two hands, spear, staff, bow, crossbow, bells and slings, books, lute), said for a man of 1.80 m. `corpo.js` finds the joints.
- `armas.js`: weapons and shields. `elmos.js`: headgear, molded on the head it goes on. `criaturas.js`, `bichos.js`: the creatures (above). `lobo.js`: the copper wolf, under the name this page calls it. `luz.js`: the light, measured against the approved pictures.
- `oficina.ts`: the page, a dressing room and a fight. The fight uses the game's own `Animador` and effects, so blows land when they do today. The one chosen takes the place of whoever stands where their class does.

## See it

```bash
sh ferramentas/juntar.sh
```

Then serve `pagina/` (`neve-poligonos` in `.claude/launch.json`, port 5191). Every change in `pagina/*.js` or `oficina.ts` needs `juntar.sh` again. An address can say what is worn: `?quem=cavaleiro&traje=placas&arma=malho_de_ferrador&escudo=escudo_da_serra&elmo=elmoSino&modo=luta`.

## Examine it

Every outfit with every weapon in every pose, measured in centimeters (loose hands, weapons in the head or the ground, feet that don't reach), with a sheet for each pose asked for:

```bash
python3 ferramentas/exame.py poses=pronto.golpe
```

Threads: what a pose pulls between an arm and a skirt (`relatorio/fios.json`):

```bash
python3 ferramentas/fotografar.py pagina=fios
```

Several people in a row, before the village:

```bash
python3 ferramentas/fotografar.py pagina=turma nome=x quem=barda:alvorada:alaude::gesto:,mago:inverno:cajado_de_gelo::golpe:
```

Every expression on every outfit of somebody, close and from two sides:

```bash
python3 ferramentas/fotografar.py pagina=caras so=barda
```

One of them in the eight poses, every weapon by itself, moments of the fight, and the small pictures of the page (`so=` a person or `armas`; then `miniaturas.py` puts them all in `pagina/mini.webp`):

```bash
python3 ferramentas/fotografar.py quem=feiticeira:casca:lanca_de_caca elmo=coroa
```

```bash
python3 ferramentas/fotografar.py pagina=armas
```

```bash
python3 ferramentas/fotografar.py folha=luta,330,60,9,3,980 nome=golpe.jpg
```

```bash
python3 ferramentas/fotografar.py pagina=minis so=barda
```

What the new story needs that is flat (places, small things, villagers' faces), painted like the 58 places and 77 things that were there: `ferramentas/cenas.py pede`, `pintar.sh cena-... item-... gente-...`, `cenas.py entrega`. And what the game shows of the models: every weapon and shield, every outfit, the ten faces and the ten whole figures. They land in `web/static/games/neve/`, and nothing that was there is written over:

```bash
python3 ferramentas/fotografar.py pagina=jogo so=armas     # or so=trajes:barda, or so=barda (face and whole figure)
```

```bash
python3 ferramentas/icones.py armas     # or trajes, or rostos (needs Pillow, numpy and scipy)
```

The analysis, the costs and what is still wrong are in `../plano.md`.
