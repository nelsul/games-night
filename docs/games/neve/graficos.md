# Antes da Neve: how it is drawn

Each person chooses, on each device, in the game's menu (**Gráficos**). The choices are in `web/src/lib/games/neve/graficos.svelte.ts`, kept in `localStorage` (`gn-neve-graficos`).

| | Choices | What *automático* picks |
|---|---|---|
| **Luta** | *Completa*: the figures in 3D, with their shadows on the ground and all the sharpness of the screen. *Leve*: the same figures without those shadows, with half of what falls from the sky, and at 1.5 pixels per point at most. *Parada*: still pictures of the same figures, with what they wear and hold now. | *Completa* where `richGraphics()` (`$lib/feel`) says so (the app and computers, with WebGL2), *Leve* in phone browsers |
| **Mapa** | *Clássico*: the drawn board. *Em relevo*: a model of the land. | *Em relevo* in the same places, *Clássico* elsewhere |
| **Câmera em movimento** | On or off: whether the fight's camera sways and closes in | on |

With the profile's graphics on *leves*, *automático* means still pictures in a fight and the drawn board. Whoever asked their system for less motion always gets still pictures in a fight, and a relief without glides. A choice made here wins over the profile's.

## What the interface is made of

The world (the map, the stage of a fight) takes the whole screen, and what is pressed floats over it. There is no page around it.

- **Wood and brass** is for what is pressed or watched: `.nv-wood` in `Neve.svelte` sets the ground and swaps the color tokens (`--nv-ink`, `--nv-face`…), so whatever is inside it follows. `.nv-plaque` puts a brass frame with cut corners around it.
- **Paper** is for what is read: the sheets, the loot, the ending. It is the ground when nothing else is said.
- **Buttons** are nine-slice pictures in `web/static/games/neve/ui/`: ember for the main one, wood or paper for the others (`--nv-side`), grey when they can't be pressed. They go down when pressed.
- The wood and the paper are drawn by code: `arte/ferramentas/texturas.js`.
- The map is told how much of it is covered (`top`, `bottom`, `side` in `Mapa.svelte`), so that whoever is chosen stays in the free part.

## How a fight comes on stage

`partes/Palco.svelte` never shows anybody by halves. The painted place is there from the first moment; the figures come in together, once the place and every one of them can be drawn. After 450 ms without them, their still pictures stand in for them, and each one gives way to its figure as it arrives. If the phone takes the canvas back, the still pictures take its place at once. While the company walks, `figuras/espera.ts` brings its three figures and whoever they are about to meet, in the browser's idle time, so most fights open at once.

The panel below is as tall as the actions from the first moment, and never gets shorter in a fight, so the stage keeps its size.

**Where everybody stands** is `partes/palco.ts`, in pixels and with no idea of how it is drawn: heroes on the left, creatures on the right, the front row near the middle and the back row behind it, higher and smaller. The painted place goes up as far as it takes for its ground to begin behind the last row (`pinta`). The labels over the creatures (`separa`) go to the first free place over whoever they are about; with three or four, every order is tried and the one that covers the least wins.

## A tap nobody meant

`Neve.svelte` has one guard for every screen (`early`). For half a second, a second tap in the same place does nothing, counted from the first one or from its answer. Neither does a tap on a button that came up by itself as something ended. Another button, elsewhere, answers at once, and so does the map.

## A fight in 3D

three.js, loaded only by who sees a fight (or a hero's sheet) in 3D. `web/src/lib/games/neve/figuras/`:

| File | What |
|---|---|
| `quem.ts` | who looks like what: from a hero or a creature to a model, what they hold and a row of poses. No three.js: any screen can ask it |
| `carrega.ts` | brings the files, keeps the last eight figures nobody shows, paints what is made of facets |
| `boneco.ts` | somebody: a body put in key poses, with what they hold, their expression, the ice over the frozen |
| `cena.ts` | the picture: the place, the shadows, the figures, what is in the air |
| `luz.ts` | the light of each place and of each hour |
| `selos.ts` | everything flat (arrows, flashes, snow, sparks), in one draw call |
| `espera.ts` | what is brought ahead of time |
| `Modelo.svelte`, `vitrine.ts` | a hero as they are now, on their sheet, to be turned by hand |
| `Parado.svelte` | somebody in a still fight: one picture taken of their figure, so what they wear and hold is right in *Parada* too |

- **Said in pixels of the stage.** With the camera at rest, somebody at (x, y) has their feet exactly there. So the moves of `animacao/` (how far they go, when a blow lands) know nothing of 3D.
- **Key poses.** A figure has nine (ready, winding up, striking, its end, defending, a gesture, hurt, cheering, fallen), and some creatures a few more (flying, howling, sleeping). Going from one to another takes two frames of a cartoon, a little too far and back; the whole body is carried by `animacao/movimentos.ts`. A person has the nine for each of the 13 ways of holding a weapon.
- **The place** is the painted scene, cast from the camera at rest onto a ground and onto a backdrop that stands where the painted ground ends (`ENDS` in `Palco.svelte`: a new scene needs its number).
- **Shadows** are the figures themselves, flattened on the ground away from the sun, so there is no shadow map. There is always a soft dark spot under each one, in *Leve* too.
- **The frozen** are the heroes' own models in any outfit, with ice in the shader (their light and dark in blue, white where snow would lie, a bright edge), splinters and a helmet of their own, mirrored.
- **Relics** (`animacao/reliquias.ts`): the camera closes in, and each of the seven, and the legendary hammer, leaves its own light, with its own sound (`sfx.relic`); the shield of the Alvorada has a sun of its own.
- **Nobody leaves the picture:** after each camera move, the scene steps aside until everybody fits.
- **What is touched and what floats** (the buttons over the figures, the labels, the damage) is the page's, and follows each figure as the camera moves.

Dragging the ground sideways turns the camera up to 14°; letting go brings it back.

## Where the figures come from

The game never works out a pose: everything is done beforehand and it only reads. The workshop (the page the models were made in) computes skirts, weights, hands and where each weapon sits; `arte/ferramentas/modelos/` writes the result down, once for each way of fighting.

```bash
cd docs/games/neve/arte/ferramentas/modelos
python3 modelos.py <workshop> all                      # or: armas, pessoas, criaturas, or some ids
node retratos.mjs                                      # the still pictures and the round portraits, with the site running
```

- `assar.html` + `assar.js` run in a headless Chrome, build each figure with the workshop's own code and export it with all its poses as one track per joint (a row for each pose). What isn't the same in every pose (open hands, a tongue, a light in a palm) is made once for each way it is, and `vezes` in `modelos.json` says when each shows.
- `comprimir.mjs` packs it: small numbers, meshopt, and only the joints that move. `modelos.py` drives it all and writes the textures (WebP) and the two lists the game reads, `figuras/modelos.json` and `figuras/armas.json`.
- `retratos.mjs` takes the pictures with the game's own code and light, so they are the same figures: `figuras/<creature>.webp`, `elenco/<hero>-caido.webp`, `rostos/inimigo-<creature>.webp`, and their lines in `art/figuras.json`.
- **Weight:** a figure is about 300 KB of shape and 60 to 140 KB of texture; all 85, with every weapon and shield, are 38 MB, and a fight brings only its own. Textures are 1024 pixels wide: at the size figures are drawn on a phone and on a large screen, 1280 and 2048 look the same.

## Moving the map

`mapa/camera.ts` says where the map is looked at from, for the drawn board and for the model alike: a place, in the drawing's own units, and how near. Neither of them scrolls.

- One finger (or the mouse) drags it, and it goes on a little when let go. Two fingers, a wheel, a trackpad's pinch, `+` and `-`, or the buttons bring it near and far, always keeping the land under the fingers where it was. The third button (or `0`) goes back to the chosen hero.
- From 1 (the whole width in sight) it goes to 2.6 times nearer, and as far as the whole road. From afar, the costs of the steps go away.
- It never shows the land past its edges by more than a margin; its first and last rows come to a comfortable place in what is free of the frame (`top` and `bottom` are what floats over the map).
- The end of a drag is never a tap, and a tap that trembles less than 9 px is never a drag.
- A pinch only stretches the drawn board; it is laid out again, sharp, once the fingers are still.
- When the chosen hero walks, the map follows them, as near as it was.

## The map in relief

`mapa/maquete.ts` (three.js) and `mapa/Relevo.svelte`, loaded with a dynamic `import()` only by who sees it.

- **It draws only when something changed:** a scroll, a walk, a choice. At rest it costs nothing.
- Hexes, woods, villages, the tower: all built in code, one draw call per kind.
- Snow comes down from the Serra as the First Snow gets near, and is everywhere after it. It is only for show: what a step costs is still in the numbers. Water never gets covered, because nobody can cross it, and roads, roofs and trees are only dusted, so they are still told apart.
- Faces, costs and ticks are the page's, placed where the camera shows each hex. A tap goes to the hex, or to what stands on it, even under a face; on the heroes' own hex, to the closest face.
- Pulled past its sides, it turns a little, and comes back when let go.

## When it is too much

| What happens | What the player gets |
|---|---|
| no WebGL2, or the module doesn't load | still pictures; the drawn board |
| the phone takes the canvas back | still pictures, and the drawn board; the fight tries again twice, the map on the next visit. Choosing it again in **Gráficos** tries at once |
| frames of over 40 ms on average for 4 s, on *automático* | the fight goes to *Leve*, and if that is still too much to *Parada*; the map, to the drawn board. It stays so on this device (`lutaLenta`, `mapaLento`) until the person taps *Automático* or picks a mode |

The real-time shadow of the map uses `BasicShadowMap`: with `PCFShadowMap`, whose comparison is the hardware's, WebKit on the iOS simulator showed everything in shadow.

The small pictures of the choices are `web/static/games/neve/opcoes/*.webp`, cut from the game itself.
