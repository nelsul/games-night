# Vel Aster art

Pixel art in the style of 32-bit handheld tactics RPGs. Every picture the game shows is made here and ships with it; nothing is generated while playing, and players pick from ready-made looks (four per house). Portraits are 96×80 and face left (the game mirrors them on the left side of the stage). Places and cutscenes are 240×160. The game serves the final files from `web/static/games/velaster/`.

## Where things are

- `catalogo.json`: every portrait (with its states), place and cutscene, with the prompt description the AI draws from. The game's own campaign data is `api/games/velaster/campanha.json`, whose ids match these.
- `ferramentas/`: the scripts (Python 3, standard library only; macOS `sips` for picture conversion).
- `raw/` and `revisao/`: the AI's original pictures, the day's neuron ledger and review sheets. Local only: git ignores them.

## Making more

1. Add a portrait, a state, a place or a cutscene to `catalogo.json`.
2. Run `python3 -I ferramentas/gerar.py`. It generates what's missing with FLUX.2 klein 4B on Cloudflare Workers AI and skips what exists.
   - Credentials: `CLOUDFLARE_ACCOUNT_ID` and `CLOUDFLARE_AI_TOKEN` in the repo's `.env`, which git ignores.
   - The free tier is 10,000 neurons a day and resets at 00:00 UTC. A portrait is about 26 neurons on the price table, an expression about 31 and a place about 52. Real use came out at 1.6 to 2.2 times that (expression edits cost the most), so the script plans with a 2.2 margin: about 95 pictures a day.
   - The script stops by itself when the day's quota runs out. On the Workers Free plan going over only fails, it never charges.
   - The game master can also use Workers AI for text, from the same daily quota: don't play with the model on a day you need the quota for art.
   - To redo a picture, move its file out of `raw/` and run the script again.
3. Run `python3 -I ferramentas/encaixar.py`. It snaps everything to a real pixel grid and remakes the review sheets.
   - Each character has one 24-color palette shared by all its expressions, so colors don't jump when the face changes. Expressions in `NOVAS_CORES` (Elara's awakening) may add up to 3 colors of their own.
   - The backdrop is removed by flood fill from the borders. With the green backdrop, patches of it the figure encloses and the green fringe on the silhouette's edge go too.
   - Places use 32 colors.
   - Day places listed in `NIGHT` also get a night version, color-graded in code.
   - Places in `HAND_NIGHT` have a night picture of their own instead: its source is `raw/cenarios/<id>_noite.jpg`, outside the catalog, and the catalog describes the day picture.
   - A place drawn only at night gets a day picture the same way: rename its source to `<id>_noite.jpg`, add that to `HAND_NIGHT`, describe the day scene in the catalog and generate it. Then move the place from `so_noite` to `noite` in `api/games/velaster/campanha.json` and run `UPDATE_WEB=1 go test ./games/velaster` in `api/`.
   - A morning must have nothing lit. The model lights anything named a campfire or a lantern, so describe what is there instead ("a ring of stones with cold gray ash"). Warm sunlight can also turn white clouds peach in the 32-color snap, which reads as a sunset: ask for a cloudless sky or cool daylight, and judge the snapped picture, not the source.
4. Some art is drawn entirely in code, with no quota:
   - item icons: `ferramentas/itens.py`;
   - interface pieces and transition skies: `ferramentas/interface.py`;
   - stand-ins for portraits, places and cutscenes the AI hasn't made yet: `ferramentas/provisorios.py` and `ferramentas/motor_cenario.py`.

   Stand-ins use the final file names. Once the AI makes a file, the code never overwrites it again; the review folder keeps the list of what is still a stand-in.

   On 2026-12-13 every portrait, face, place and cutscene the campaign uses is AI art, the bandit chief's angry face included.

## Details the edits lose

An expression is an edit of the base portrait, and the model sometimes drops a detail on the way (an eye patch, eye color). Two optional catalog fields help:
- `manter`: a sentence appended to every edit of that portrait, like "Keep the black leather eye patch over his right eye."
- `estados_desc`: that portrait's own wording for a state, which wins over the shared one in `estados`. The beast's `triste` is "calm and tamed", for example.

When the model won't draw a detail from text at all, edit the picture it did make. The bandit chief always came out in sunglasses; an edit asking to swap them for an eye patch worked on the first try.

It also helps to ask for two or three versions of a hard picture and keep the best: three heroes in three house colors, three chairs, a crest mural.

## The content filter

Workers AI sometimes refuses a generated picture ("Your output has been flagged"). It happened with:
- older faces;
- angry faces showing teeth;
- a character too close to a famous red-haired hero.

`gerar.py` retries with gentler wording. If a picture still won't pass, make its description more original and milder.
