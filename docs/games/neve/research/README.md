# Antes da Neve: the research behind the new look

Everything that was tried on 23 December 2026 to change how the game looks, what each try cost, why it was kept or dropped, and the tools and files it left. The game itself uses only what came out of the last one; nothing here is loaded by the site.

The story of it, with pictures and every number, is in [plano.md](plano.md) (in Portuguese, as it was decided with Nelson). This page says where things are and how to use them again.

## What was tried, in order

| | Idea | Verdict | Spent | Where |
|---|---|---|---|---|
| B | A character creator out of painted 2D pieces, bent by code | **Dropped**: beside the game's painted heroes the difference in quality was too large | R$ 7.43 | [prototipo/](prototipo) |
| C | Anime characters in 3D, modeled by Tripo from our own paintings | It worked (moves, swaps clothes, a wolf), but the painting was still prettier, and it was the dearest | R$ 54.99 | [prototipo3d/](prototipo3d) |
| D | A clay 3D mold for the pose, and the painting on top | It won 5 of 8 poses against the old art; dropped when the look below came up | R$ 24.38 | [prototipo-molde/](prototipo-molde) |
| 4 | Ready characters painted whole, with helmet, gloves and boots over them | Dropped: laying pieces over a painting never looked consistent | R$ 4.27 | [prototipo-molde/](prototipo-molde) |
| **E** | **Simple faceted 3D models with painted textures, held in key poses** | **Chosen.** Ten people with five outfits each, their weapons, and every creature of the game | see plano.md | [prototipo-poligonos/](prototipo-poligonos) |

Costs are in reais, at R$ 5.66 a dollar.

## What each folder keeps

Each one has its own README with how to run it. They are siblings because they use each other's tools: `prototipo-poligonos` calls Tripo through `prototipo3d/ferramentas`, so keep them side by side.

- `plano.md`, `plano-imagens/`: the plan, its decisions and its pictures.
- `jogo-antes/`: how the game looked until now: the painted figures and the code that bent them in a fight, which the second and third tries are compared with.
- `prototipo*/ferramentas/`: the scripts that paint (Gemini Nano Banana 3), model and rig (Tripo), make models light (Blender), measure poses and take pictures.
- `prototipo*/pagina/`: a page for each try, with what it shows. `prototipo-poligonos/pagina/pecas/` are the **masters** of every model in the game, at full texture size. The game's copies in `web/static/games/neve/modelos/` are made from them (see [../arte/README.md](../arte/README.md)).
- `prototipo-poligonos/folhas/`: every sheet that was painted for a model, small. The words that asked for each are in `pecas.json`, and what each call to Gemini cost in `custos.json` (each folder has its own; Tripo's are in plano.md).

## What is not in git

`raw/` and `relatorio/` in each folder: about 14 GB. They stay on Nelson's computer, in these same folders:

- the sheets as Gemini painted them (4K PNG) and the four views cut from each;
- the dense models as Tripo sent them (around 1.7 million triangles each), before they were made light;
- pictures of the exams.

Nothing in the game needs them. To make a model again from scratch, paint its sheet again from the words in `pecas.json`: it won't come out identical.

## What was learned

- **A picture at the size it is played decides, not a close-up.** Three ideas looked fine alone and lost beside the old art.
- **Change the pose, not the paint.** The same painting went from losing 8 of 8 to winning 5 when only the poses changed.
- **One light for everything.** What made pieces look glued on was never their drawing: it was each one bringing its own light.
- **An armor is a whole model.** Only what is hard and separate (weapons, shields, helmets) is laid over.
- **The first sheet of a character is the reference for all the others**, or the face changes from one armor to the next.
- **Measure every combination.** Two hands on a shaft, feet on the ground, a blade out of the head: thousands of pairs can't be looked at one by one, and a page that measures them all takes a minute.
- **Fresh eyes are worth more than another pass.** Reviewers who had never seen the work found in minutes what the exams couldn't.
- **When Gemini refuses a picture, leave it.** Two were refused with no clear reason: the game goes without one, and keeps an older portrait for the other.
