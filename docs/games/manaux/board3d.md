# The 3D board

Banco Manaux has two boards with the same props and camera buttons:

- `web/src/lib/games/manaux/board/Board.svelte`: plain CSS 3D. It is the light version and the fallback.
- `web/src/lib/games/manaux/board3d/Board3D.svelte`: WebGL, with three.js through Threlte. It is the "caprichado" version.

`Manaux.svelte` loads Board3D with a dynamic `import()` only when `richGraphics()` (`$lib/feel`) says so. That means the profile's graphics setting is 'caprichado', or 'auto' in the app or on a computer with WebGL2. So three.js never lands in the chunk every page loads.

<table>
  <tr>
    <td><img src="screenshots/3d-visao-geral.jpg" alt="The 3D board from above, mid-match, with houses and the river" width="180"></td>
    <td><img src="screenshots/3d-dados.jpg" alt="The 3D dice tumbling" width="180"></td>
    <td><img src="screenshots/leve.jpg" alt="The CSS board, the light version" width="180"></td>
  </tr>
  <tr>
    <td align="center"><b>Caprichado</b></td>
    <td align="center"><b>Dados 3D</b></td>
    <td align="center"><b>Leve</b> (CSS)</td>
  </tr>
</table>

## When the CSS board takes over

The light board takes over in these cases:

- there is no WebGL2;
- the WebGL context is lost;
- rendering throws;
- frames drawn back to back average over 40 ms for 5 s;
- the chunk takes over 6 s to load.

With the setting on 'auto', the device remembers a missing WebGL2 or slow frames (`localStorage` `manaux:board` = `leve`) and keeps the light board from then on.

## How it is built

| Piece | How |
|---|---|
| Spaces | Painted on four canvas strips (`board3d/paint.ts`) and repainted one space at a time, only when what it shows changes (owner, rent, mortgage, embargo, the pot). Labels wait for the fonts. |
| Title plaque | The wordmark of `Title.svelte` (the CSS board puts the component itself on its plaque), painted on a canvas with the same proportions. The serif (Bodoni Moda, only the letters of "Banco MANAUX") is loaded with `document.fonts.load` after its stylesheet; the plaque waits a moment for it, falls back to Didot or Georgia, and is painted again if the serif comes later. |
| Map | The same SVG as the CSS board, as a texture. The water over the rivers (`board3d/water.ts`) is a mask of how deep inside the Negro or the Solimões each point is, and a level. In the cheia the water spreads over the banks; in the vazante it pulls back and leaves sand. The boats float with it. |
| Landmarks and constructions | Low-poly, vertex-colored meshes built in code (`board3d/models.ts`), one draw call per landmark set or construction. Roofs are in the owner's color, and riverside constructions stand on stilts. |
| Dice | Real cubes. They fly in from the viewer's side, bounce and land on the server's values near where the camera is heading, moved if they must be to where both are in view (under the news, over the dock), within `Pacing.Roll` (`api/games/manaux/pace.go`), then go back to the map. |
| Pawns | The character art standing toward the camera (never leaning back more than the CSS pawns), on a ring in the seat color. Each hop fits in `Pacing.Step`. |
| Photo bubbles | Stay DOM (photos come from another origin), placed over the pawns' heads on every frame drawn. |
| Taps | A ray from the eye through the tap onto the board, mapped to a space with `board/geometry.ts`. |

Rendering is on demand: nothing is drawn at rest. A frame is drawn only when a prop changes, the camera moves or an animation runs.

The device pixel ratio is capped at 2 (1.5 on weaker phones). There is no realtime shadow; soft blob textures stand in for shadows. The camera uses the CSS board's own math (`board3d/camera.ts`), so both boards frame the same view.

## The camera and the news

- A match opened midway starts on whoever plays now. Each turn and each roll go back to the usual zoom, even after a pinch; the free view (the eye button) never moves by itself.
- The far view fits the whole board between the pills and the buttons (`fitView` in `board/geometry.ts`). It looks a bit nearer than the middle, since the near half takes more of the screen.
- When the dock changes size, it slides (`hud/glide.ts`) and what the camera looks at glides along with it, in 220 ms.
- `Manaux.svelte` shows the match as the news has told it so far (`shown`), not as the server has it: until the dice stop and the pawn arrives, the money, the owners, the ranking and whose turn it is stay as they were.

## Haptics

Haptics go through the hub's `haptic()`, and only for events about this player:

| Event | Haptic |
|---|---|
| My roll starts | 'tap' |
| Each of my dice lands | 'thud' |
| A double | 'success' |
| I pay rent | 'warning', and coins fly to the owner |
| I receive rent | 'success' |
| I buy | 'success' |
| I'm sent to jail | 'warning' |

On the CSS board the thuds follow the 2D dice's beat, and the coins fly between the players' chips.

## Size

The 3D chunk is about 164 KB gzipped. Threlte's `<T>` builds a proxy over `import * as THREE`, which would keep the whole of three.js in it (217 KB gzipped) even though the board doesn't use `<T>`, so the hub's build marks that one module side-effect free (`web/vite.config.ts`) and Rollup drops the unused classes:

```js
treeshake: { moduleSideEffects: (id) => !id.includes('@threlte/core/dist/components/T/T.js') }
```
