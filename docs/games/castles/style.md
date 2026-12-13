# Castles style guide: "Iluminura"

The look of the Castles match screen: flat cut-paper shapes on a night-ink ground, with
parchment for whatever tells the story. It aims for the calm, storybook feel of a
minimalist card-driven court game while keeping every shape, color and drawing our own.

Tokens and the shared pieces are in `web/src/lib/games/castles/theme.css`. Components use
the semantic tokens (`--fg`, `--tile`…), never raw hex, so the same markup reads right on
both grounds.

## The one rule: raised means tappable

| Looks like | Means | Used for |
|---|---|---|
| **Raised**: solid 2px border plus a solid edge under it (`--edge`, 4px; 3px on small things) that sinks when pressed | Tap it | Buttons (`ctx-btn`), action tiles, hand cards, header buttons, target and guess tiles, rivals' note cards |
| **Flat**: no edge, no border or a thin one | Read it | Seats, the story card, section labels, the history, the ranking |
| **Flat, dashed and faded** | Can't use it now | Disabled actions and buttons, cards already lost |
| **Gilt frame or fill** | Selected / yours / now | Whose turn it is, a chosen target or guess, the winner |

Every tappable thing is at least 44 px tall and shows a 3px gilt focus ring.

## Grounds

- **Night ink** (`.ct-theme`): the table. Dark indigo-ink with a moon and a cut-paper skyline
  (`art/Scenery.svelte`), dim enough that nothing has to fight it.
- **Parchment** (`.ct-vellum`): the story. The moment at hand ("Duvidar que Alan é
  Barão?"), your turn banner, your cards, the sheets, the tutorial and the tips. Text turns
  to sepia ink and tiles to light paper.

## Palette

| Token | Hex | Use |
|---|---|---|
| `--ink-900` | `#14121b` | Page ground |
| `--ink-800` / `--ink-700` / `--ink-600` | `#1d1a27` / `#2a2636` / `#3b3549` | Panels, raised tiles, lines on the dark |
| `--vellum` / `--vellum-hi` / `--vellum-lo` | `#efe3c6` / `#f8f0dc` / `#d9c69c` | Parchment, paper tiles, the paper's edge |
| `--sepia` / `--sepia-soft` | `#2b2219` / `#6e5c45` | Ink on parchment |
| `--gilt` / `--gilt-hi` / `--gilt-deep` | `#e8b54d` / `#f6d58a` / `#96661a` | Primary, selection, coins, "now" |
| `--crimson` / `--crimson-deep` | `#c0453a` / `#6e1f17` | Doubting, losing a card, danger |
| `--royal` / `--royal-deep` | `#4a6fa5` / `#233b63` | Blocking |

Buttons by meaning: `ctx-gold` confirms, `ctx-danger` doubts or ends, `ctx-block` blocks,
`ctx-ghost` is the quiet choice (pass, cancel). All of them are raised.

## Type

- Display: a book serif (`--display`: Palatino, Book Antiqua, Georgia) for headlines, card
  names and sheet titles. No web font beyond the wordmark's.
- Section labels: the display serif in small caps (`ctx-label`), soft color. They are never
  tappable.
- Body and numbers: the hub's font; numbers are tabular.

## Shape and motion

- Radii: 6 / 10 / 16 px (`--r-sm`, `--r-md`, `--r-lg`). Corners stay modest: cut paper,
  not bubbles.
- Pressing drops a raised thing by its edge in 80 ms. Cards turn over in 3D; sheets rise
  from the bottom. All durations go through `ms()`, so reduced motion is respected.
