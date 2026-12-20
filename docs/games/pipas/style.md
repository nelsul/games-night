# Céu de Pipas style guide: "Papel de seda"

Tissue paper, bamboo and string over a sky of soft clouds. The mood is calm and warm: big skies, light that changes slowly, things that move as if the air carried them. Every shape, color and drawing is our own.

Tokens and the shared pieces are in `web/src/lib/games/pipas/theme.css`. The colors of the sky and the rooftops come from `art/day.ts`.

## The one rule: raised means tappable

| Looks like | Means | Used for |
|---|---|---|
| **Raised**: a solid edge under it (`--pp-edge`, 4px) that sinks when pressed | Tap it | Buttons (`ppx-btn`), the header's buttons |
| **A kite** | Tap it or drag it | The hand, the sky and the varal |
| **Flat** | Read it | Counts, names, the status line, the ranking |
| **Dashed, no fill** | Can't use it now | Disabled buttons |
| **Dashed, with a fill** | Something can go here | "Nova linha", the free seat of a run that will fly |
| **Golden light** | Selected, yours or now | A picked kite, a line that takes it, whose turn it is |
| **Dashed red** | Not whole yet | A line that would stop the play |

Tappable things are at least 44 px, and focus is a 3px golden ring. Kites in the sky are smaller when it gets crowded, so a tap counts for the closest one within a finger.

## Grounds

- **The sky**: the table. It takes all the room the panels leave. Names and text over it sit on a plum chip, never straight on the clouds.
- **My roof**: the plum panel at the bottom, with my hand and the buttons. Its edge lights up in gold on my turn.
- **Paper** (`.pp-paper`): sheets, dialogs, tips and messages. Plum ink on cream, at any hour.

## Palette

| Token | Hex | Use |
|---|---|---|
| `--pp-paper` / `--pp-paper-lo` / `--pp-line` | `#fff5e4` / `#f2ddbd` / `#d9bd94` | Paper, buttons on paper, rules on paper |
| `--pp-ink` / `--pp-ink-soft` | `#2b1a45` / `#66547f` | Text on paper |
| `--pp-plum` / `--pp-plum-deep` | `#3a2560` / `#221338` | Panels, the outline of big words |
| `--pp-cream` / `--pp-cream-soft` | `#fff3df` / `#d8c8e6` | Text on plum |
| `--pp-gold` / `--pp-gold-deep` | `#ffc94a` / `#a8650a` | Selection, "now", the button that sends a play |
| `--pp-coral` / `--pp-coral-deep` | `#ff7a63` / `#a12f1c` | Little time, few kites left, ending the match |

The kites: coral `#ff7a63`, blue `#46c3d2`, gold `#ffc94a`, violet `#a778e8`, each with its number in a dark ink of its own color (at least 4.5:1 on the paper). Color never works alone: every color has its own silhouette, and the two kinds of line are tied differently (a run along one string with a tail of bows, a flock with all its strings to one knot).

## The day

The match is one day. `State.Day` goes from 0 to 1 as the basket empties or the smallest hand shrinks, never backwards, and the whole scene follows it: morning, afternoon, sunset, dusk, night, with the sun going down, the moon coming up, stars and lit windows. People can tell how far along they are without reading a number.

`art/day.ts` has five stops (0, 0.3, 0.58, 0.8, 1) and mixes everything in between. Anything drawn in front of the sky takes its colors from those variables (`--sky-*`), so nothing looks pasted on.

## Type

- **Londrina Solid**, a Brazilian display face inspired by the street lettering of São Paulo: numbers, buttons, titles and short status lines. Outside a match only the letters of the wordmark and the digits are loaded.
- **The hub's font** for anything longer than a line.

## Motion

Nothing cuts. Everything goes from where it was to where it will be.

- **One kite, one element.** A kite on the screen is the same element from the basket to the hand, to the sky, to wherever it goes next. `layout.ts` says where it belongs and CSS takes it there; sideways and up-and-down have different curves, so every trip bends.
- **One thing at a time.** `show()` in `Pipas.svelte` plays each change of the match in order and waits for it. A screen that falls far behind, or comes back from the background, goes straight to the last one.
- **The server waits for the show.** Bots give each play 0.6 s, plus 0.11 s per kite and 2.6 s per flight (`showTime` in `game.go`). A new animation has to fit, or that has to grow with it.

| Moment | What happens | How long |
|---|---|---|
| The deal | Folded kites leave the basket one by one, opening on their way; two notes a kite apart | ~2 s |
| Someone plays | Their kites leave their seat with ribbons behind them; gusts cross the sky and every line flutters | 0.6 s + 95 ms a kite |
| A line is whole | A wave runs through its kites and a ring of light opens around it | 0.8 s |
| Takeoff | "Decolou!" and a small kite that stays by the player's picture | 1.7 s |
| A run flies away | Its kites light up, follow the leader in a long curl over the sky and leave | 2.6 s |
| My turn | The roof's edge lights up and a wave goes through my hand | 0.7 s |
| Drawing | The basket bounces and the kite opens on its way | 0.6 s |
| Nothing going on | Clouds drift, lines bob, the varal swings, clothes flap, a shooting star at night | always |
| The end | Paper confetti in the four colors | ~3 s |

With reduced motion kites appear in place, the sky stands still and nothing loops. Phones that can't keep up (`richGraphics()`) get a simpler sky and fewer ribbons. Everything stops while the page is hidden.

## Sound

All of it is made with Web Audio (`sfx.ts`), no files. Each number is a note of a pentatonic scale on a thumb piano, so a run climbs the scale and a flock rings as a chord. Paper rustles when kites are picked up; wind when they leave.

## The clouds

They were made once, offline, by [clouds.html](clouds.html): banks of cumulus ray marched from 3D noise. Each picture in `web/static/games/pipas/sky/` holds four gray panels, one above the other: how much light reaches each point from the left, from the right and from above, and how opaque it is. `art/sky.ts` puts them in the four channels of one texture and lights them from wherever the sun is, so four pictures (about 135 KB in all) do for every hour of the day.

The match comes first: the sky starts a few frames after it and fades in over a gradient of the same hour. Where there is no WebGL, that gradient is the sky.

## What to keep away from

No capes, candles, lanterns, winged or glowing figures, temples or constellations: the clouds and the warm light are a mood, and the rest of this world is kites, rooftops and clotheslines.
