# Antes da Neve: how it is drawn

Each person chooses, on each device, in the game's menu (**Gráficos**). The choices are in `web/src/lib/games/neve/graficos.svelte.ts`, kept in `localStorage` (`gn-neve-graficos`).

| | Choices | What *automático* picks |
|---|---|---|
| **Luta** | *Clássica*: the figures move on a flat stage. *Cena 3D*: the same paintings stand on a ground with depth, and the camera follows the blows. *Cena 3D com volume*: the light also goes around each body. | *Cena 3D* where `richGraphics()` (`$lib/feel`) says so (the app and computers, with WebGL2), *Clássica* in phone browsers |
| **Mapa** | *Clássico*: the drawn board. *Em relevo*: a model of the land. | *Em relevo* in the same places, *Clássico* elsewhere |
| **Câmera em movimento** | On or off: whether the fight's camera sways and closes in | on |

With the profile's graphics on *leves*, *automático* means still pictures in a fight and the drawn board. Whoever asked their system for less motion always gets still pictures in a fight, and a relief without glides. A choice made here wins over the profile's.

## How a fight comes on stage

`partes/Palco.svelte` never shows anybody by halves. The stage stays empty until everybody can be drawn (their picture and all their poses, and in 3D the place too), for 600 ms at most, and then it fades in, in 150 ms. Whoever the canvas can't draw by then shows as a still picture, and fades into the drawn one when it arrives. From one way of drawing to another, the last frame of the old canvas stays as a picture and fades out over the new one. If the phone takes the canvas back, the still pictures take its place at once.

The panel below is as tall as the actions from the first moment, and never gets shorter in a fight, so the stage keeps its size.

What is written over the heads takes the first free place above whoever it is about, clear of what is written over their neighbors, and below when there is none above. On a low stage, the older one makes way.

## A tap nobody meant

`Neve.svelte` has one guard for every screen (`early`). For half a second, a second tap in the same place does nothing, counted from the first one or from its answer. Neither does a tap on a button that came up by itself as something ended. Another button, elsewhere, answers at once, and so does the map.

## A fight in 3D

`animacao/cena3d.ts`, a subclass of the flat canvas (`animacao/malha.ts`). Raw WebGL2: it adds nothing to download.

- **The same picture, seen from elsewhere.** Everything is still said in pixels of the stage. A fixed first camera turns those into places on a ground, and a second one, which moves, looks at them. With the second at rest over the first, both canvases draw the same image. So every move, arrow and chip of the flat stage works in it unchanged.
- **The place** is the painted scene, cast from the first camera onto the ground and onto a backdrop that stands where the painted ground ends (`ENDS` in `telas/Combate.svelte`: a new scene needs its number).
- Its picture is made as large as it will show before the graphics card has it (`loadPlace`), which takes less than half the memory.
- **Shadows** are the figures' own paintings laid on the ground, so there is no shadow map.
- **Volume:** each silhouette is blown up like a cushion on the device, once per sheet of poses, and gives the shader a thickness and a slope to light. The front is all there is: hence the short range of the camera.
- **Nobody leaves the picture:** after each camera move, the scene steps back or aside until everybody fits as they did with the camera at rest.
- **The hour:** the light goes from day to dusk to night with the steps the company has walked, and at night there is a fire, which shadows run away from. A blow of magic (or a firework) is a second light, weaker by day, and what is already bright takes less of it: the ground and whoever was hit stay in sight.
- **What is touched and what floats** (the buttons under the figures, the damage) is the page's, and follows each figure as the camera moves.

Dragging the ground sideways turns the camera up to 14°; letting go brings it back.

## The map in relief

`mapa/maquete.ts` (three.js) and `mapa/Relevo.svelte`, loaded with a dynamic `import()` only by who sees it.

- It stands still in the frame while the page scrolls behind it, and the scroll says which part of the land it looks at. The drawn board stays underneath as what scrolls, so the thumb, the wheel, the keyboard and `show()` work the same in both.
- **It draws only when something changed:** a scroll, a walk, a choice. At rest it costs nothing.
- Hexes, woods, villages, the tower: all built in code, one draw call per kind.
- Snow comes down from the Serra as the First Snow gets near, and is everywhere after it. It is only for show: what a step costs is still in the numbers. Water never gets covered, because nobody can cross it, and roads, roofs and trees are only dusted, so they are still told apart.
- Faces, costs and ticks are the page's, placed where the camera shows each hex. A tap goes to the hex, or to what stands on it, even under a face; on the heroes' own hex, to the closest face.
- The scroll goes past both ends of the land (`slack`), because the perspective makes the first rows larger than the frame would leave room for. The first row comes up to 70% of the frame: on day 1 it is nearly all there is to see.

## When it is too much

| What happens | What the player gets |
|---|---|
| no WebGL2, or the module doesn't load | the classic one |
| the phone takes the canvas back | the classic one; the fight tries again twice, the map on the next visit. Choosing it again in **Gráficos** tries at once |
| frames of over 40 ms on average for 4 s, on *automático* | the classic one from then on, on this device (`lutaLenta`, `mapaLento`), until the person taps *Automático* or picks a mode |

The real-time shadow of the map uses `BasicShadowMap`: with `PCFShadowMap`, whose comparison is the hardware's, WebKit on the iOS simulator showed everything in shadow.

The small pictures of the choices are `web/static/games/neve/opcoes/*.webp`, cut from the game itself.
