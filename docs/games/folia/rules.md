# Folia

A street carnival for one person, played in the Games Night app for iPhone, which draws it natively in 3D. A confetti cannon at the near end of a street shoots revelers (*foliões*); arches along the street multiply the ones who run under them; at the far end, in the square, the rival *bloco* stands in front of its sound truck (*trio*). Take the truck and the street is yours. Ten streets make a run of about eight minutes.

The genre is familiar (a cannon, multiplier gates, two crowds that cancel each other out); the carnival, the names, the look and the tug of war sized from the arches are the game's own.

Folia is a **native game** (CONTRIBUTING.md › Native games): the streets are played on the phone, in real time, by code in `mobile/ios/App/App/Games/folia/`. In a browser, in the Android app or in an iPhone app from before the game, its match screen says where it runs.

| Where | What |
|---|---|
| `mobile/ios/App/App/Games/folia/Core/` | the game with no screen: the streets (`FoliaStage.swift`), a street being played (`FoliaSim.swift`), the run's points and upgrades (`FoliaRun.swift`), a bot (`FoliaBot.swift`) |
| `mobile/ios/App/App/Games/folia/` | the stage: Metal renderer, shaders, models made in code, HUD, sound |
| `api/games/folia/` | the run as the server keeps it, and what it refuses |
| `web/src/lib/games/folia/` | the screen around the stage: start, continue, the result |

## A street

- The cannon fires by itself, 4.5 foliões a second. **Dragging a finger sideways, anywhere on the screen, moves it.** Foliões run straight up the street, so the aim decides which arches the bloco runs under.
- **Arches** stand in rows across the street. Nobody passes two arches of the same row.
  - **×2 … ×6:** everyone who runs under it becomes that many.
  - **Rain (÷2, grey, under a cloud):** half of the ones who run under it go home.
  - **Balloons (gold, with a count):** a big number, but it pops after that many people.
  - **Sliding:** a narrow arch with a big number that moves from side to side.
- The street holds 3,200 foliões. The arches stop multiplying at 3,000, so the cannon never has to stop.
- A folião and a rival who touch **both leave the street**.
- The **rival bloco** stands in the square. Every 4.5 seconds a **group** leaves for the cannon, a little bigger each time. Some of it goes for the foliões on its way; the rest (3 in 10 on the first street, 6 in 10 on the others) are *bold*: they run straight for the cannon's line, and only the aim stops them. From street 3 on, **giant puppets** (*bonecões*) walk down too: each takes many foliões to bring down.
- Past the last arch, foliões go after whoever comes down the street; in the square they take on the rival bloco, front first, and then the truck. The number over the truck is how many foliões it still takes.
- **The line** takes a number of rivals sized from the street's own groups: 15 on the first streets, a few hundred on the last. Each rival that crosses it costs 1, a giant puppet two fifths of the whole. From street 4 on a group of 40 or more comes in two sides, 1.4 seconds apart, and one side never costs more than nine twentieths of the line, however many of it cross: a whole line always outlasts one group. The screen goes red from below when enough rivals to matter are about to cross. **At 0 the street is lost and the run ends. The street is taken when the truck's number reaches 0.**

## A run

Ten streets, each laid out from the run's seed: later ones have more rows of arches, bigger numbers, more rain. Streets 5 and 10 are the big ones, at night, with more puppets. After each street taken the player picks **one of three upgrades**:

| Upgrade | Levels | What it does |
|---|---|---|
| Fôlego | 4 | the cannon fires 18% faster per level |
| Cano duplo | 2 | every other shot sends two foliões; then every shot |
| Sombrinha | 3 | rain sends home 33%, then 16%, then nobody |
| Coração | 3 | the line takes half as many rivals more per level |
| Bateria | 3 | each folião at the truck has a 30% chance per level of counting twice |
| Purpurina | 3 | a folião has a 10% chance per level of staying after an encounter |

**Points:** a street taken is worth 400, plus 100 times its number, plus up to 450 for speed (6 for every second under 75) and up to 300 for the line left. The street where the run ends is worth up to 200 for how much of the rival side was gone. The most a run can be worth is 17,200.

## What the server keeps

The phone decides a street, so the server can't replay one. It keeps the run (`api/games/folia/engine.go`): the seed, the streets taken, the score, the upgrades. The stage reports as each street is taken, again once its upgrade is picked, and at the end, always with the run's totals, so a report that got lost is covered by the next; one that can't be sent at all waits on the phone, and the match screen sends it when the connection is back. The same end told twice is accepted and changes nothing. The server refuses what no run could be: a score above the most the streets taken can give, more upgrades than streets, a level above its maximum, anything going backwards, streets taken in under 8 seconds each. **Folia is never ranked**; a run shows in the match history with its score, and earns the game's achievements.

Leaving a street in the middle (pause › *Sair da rua*) ends nothing: the run goes on from the start of that street, also on another day. A run left between a street and its upgrade is offered the same three upgrades when it is opened again.

## Balance

A street's rival side is sized from its own arches. `par` is how many foliões a second a good aim sends up the street: the cannon's rate times the best the arches multiply (averaged over the first seconds, since arches slide, and with balloons counted as the ×2 they leave behind), times what a typical run's upgrades add by that street. The bloco in the square is 3.4 seconds of par (1,400 at most), the truck 5.3 seconds, each puppet 0.8, and the groups start at about a sixth of what par sends up between two of them and grow 7.5% each. The line takes 0.3 of the first group (15 at least). Big streets get 15% more.

So every street is a tug of war that a good aim wins in 20 to 45 seconds and a careless one loses, whatever the numbers on its arches. Once the rival groups outgrow what the aim sends up, the front comes down the street past the arches, the bloco stops being multiplied, and the street falls fast.

`docs/games/folia/ferramentas/simular.swift` plays whole runs on a Mac with the bot (`FoliaBot.swift`), which picks upgrades at random. With these numbers a bot that looks again only every 0.6 seconds and aims up to 0.4 m off (skill 0.6) takes all ten streets in 32% of its runs (200 runs); one that always reads the street, in 43% (100 runs, as the next); one that picks the best aim at the start of each street and never moves again, in 2%. A quarter of the streets it takes end with the line touched. In the ones it loses, the median time from the first rival across to the end is 18 seconds, and the line never went from four fifths to nothing in under a second. Runs of ten streets end with 14,700 to 16,000 points; the achievement *Nota dez* asks for 15,700, about one in five of them.

Which upgrade is worth most, always picking it when it is offered (100 runs each): Cano duplo 53% of runs won, Fôlego 41%, Purpurina 31%, Bateria 23%, Sombrinha 19%, Coração 18%.

The same bot plays the stage in a debug build (`"autoplay": true` in the stage's config, see mobile/README.md › Native games).

## Look and sound

Everything is made in code: there are no model, texture or audio files.

- **Models** (`FoliaMeshes.swift`) are boxes, balls and profiles turned around an axis: the foliões (party hats, gold) and the rivals (top hats, purple) differ in shape and not only in color.
- **Renderer** (`FoliaRenderer.swift`): every folião is an instance of the same mesh, animated in the vertex shader; the ones far from the camera use a plainer mesh. One shadow map for the sun, 4× multisampling, fog toward the horizon, three moods (afternoon, sunset, night with lit windows). `"lean": true` (the site's *Gráficos: leve*) turns shadows and multisampling off. Shaders are a Swift string compiled when the stage opens, away from the main thread: the street's name is on screen meanwhile. With the phone's *Reduce Motion* on, the camera neither shakes nor flies to the cannon when a street is lost.
- **Sound** (`FoliaAudio.swift`): a samba *bateria* in six looped layers (surdo, ganzá, cavaquinho, tamborim, agogô, caixa); the fuller the street, the more of them play, and the big streets play a little faster and higher. Effects play over it: an arch rings one step higher for each group it multiplies.
