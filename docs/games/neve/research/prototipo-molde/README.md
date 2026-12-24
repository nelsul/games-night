# Antes da Neve: painted over a 3D mould

Test of option D of [the plan](../plano.md): the 3D hero gives the pose, the camera and the cut of each piece; Nano Banana 3
paints each piece in each pose; the page stacks the paintings. What is seen is only painting, and clothes, hair, sword and
shield still change one by one.

| Folder | What |
|---|---|
| `molde/` | `poses.js`, the eight key poses, posed for the game's camera; `corpos.js`, other bodies out of the one there is; `molde.js`, which photographs them whole and piece by piece; `exame.html`, which stacks every combination for the examination |
| `pecas.json` | What is asked of Nano Banana 3, sheet by sheet |
| `ferramentas/` | One script for each step, below |
| `pagina/` | The page: `monta.ts` stacks the pieces, `oficina.ts` is the workshop, moved by the game's own code (`web/src/lib/games/neve/animacao/`) |
| `raw/`, `relatorio/` | Paintings as they came, photographs, reports. Not in git |

## A new outfit, step by step

```sh
python3 ferramentas/fotografar.py     # 3D poses → raw/molde/ (4 s); with corpo=f, the woman's body
python3 ferramentas/guias.py          # → sheets of eight, raw/guia-*.png
sh ferramentas/pintar.sh manto        # Nano Banana 3, inside its budget → raw/manto.png
python3 ferramentas/conferir.py manto # how far the painting is from the mould
python3 ferramentas/recortar.py       # → pagina/pecas/
sh ferramentas/juntar.sh              # pagina/*.ts → pagina/oficina.js
python3 ferramentas/examinar.py       # stacks everything and looks for holes, pink and loose points
```

`guias.py`, `conferir.py`, `recortar.py` and `examinar.py` need numpy, Pillow and scipy. The 3D hero is that of `../prototipo3d/`.

One pose alone can be painted again as `raw/<piece>-<pose>.png` (2K, square): `recortar.py` takes it instead of the sheet's.
`examinar.py` also says when a painted fist isn't where the mould's is: that happened once, and the shield hung in the air.

## Characters that are always the same person

Painted whole, from hair to feet, in each outfit; what covers the head, gloves, boots and weapon go on top. `molde/fixos.js` makes the
clay of those pieces out of the body itself; the staff has eight poses of its own (`CAJADO` in `poses.js`) and one painting, turned in each.

```sh
python3 ferramentas/fotografar.py quem=feiticeira   # and quem=cavaleiro → raw/molde/
python3 ferramentas/fixos.py guias                  # → raw/guia-<who>-corpo.png and -pecas.png
sh ferramentas/pintar.sh feiticeira-a               # then -b, with the first as its model, and -pecas
python3 ferramentas/fixos.py                        # → pagina/fixos/<who>/
npx esbuild pagina/fixo.ts --bundle --format=esm --outfile=raw/fixo.js && python3 ferramentas/fotografar.py exame-fixos && python3 ferramentas/fixos.py exame
```

- **The feet are painted in one flat cream cloth**, so that by its color the cutter knows what a boot replaces and what (skirt, trousers) stays.
- **For each outfit there are two masks**: `-tira` says what of the person a piece takes away (255) or covers with the color around it (128, from `-remendo`), `-cobre` where the piece is behind. Their channels are gloves, boots, head.
- **`longe.webp` is without loss.** With loss, its three channels bleed into each other at the edges and things come out torn.
- **The staff is laid through both fists as they were painted**, not as the mould has them.

## What makes it work

- **The pose decides more than the paint.** With the same painting style, the first two sets lost to today's art because of the poses: a stiff neck, both feet on one line, folded wrists, one head for every body. `molde.json` has how much each wrist bends (`bends`): over 45° it looks broken. The camera looks 7° from above, and the head turns and tilts in every pose.
- **Clay, not the finished 3D.** Painted over the textured model, the art copies its stains. Over plain clay, the artist decides the drawing and the model decides only the pose.
- **One arm blue, the other orange.** Where the arms cross, plain clay doesn't say whose fist is whose, and the sword ended in the wrong hand. With the arms tinted, it came right the first time.
- **A flat pink mask.** What belongs to another piece (the head on the clothes, the face under the hair) is flat magenta in the guide and comes back untouched: it is cut out by color.
- **A finished painting as the third picture** keeps an outfit the same in all eight poses.
- **How far each point is** (`*-longe.webp`, from the 3D) decides what goes in front: the fist over the hilt, the shield over the face. Clothes and hair were painted around the head, so they are always over it.
- **Two bodies, one of everything else.** The woman's body is the man's, narrower here and wider there (`molde/corpos.js`): no model was bought. Height, head and hands stay where they were, so faces, hairs, swords and shields serve both; only clothes are painted once for each. A new body is a few numbers and a sheet for each outfit.
- **Hair needs no model either.** Curly and loose hair were painted straight on the flat pink heads, right the first time. The artist traces the line of the face and the neck with it, though: `wisps()` keeps only what has a body.
- **The design picture carries a body too.** Shown the man's breastplate as the design, the artist drew it on the woman, over a narrower clay. The request has to say what of that picture is not to be copied.
- **What is held goes behind the fist** (`*-mao.webp`), and the near side of the strap over the sleeve, both cut along the lines that were painted, not along the mould's.
- **Skin is a color.** `*-pele.webp` says where there is skin, on faces and on the hands painted with the clothes; `monta.ts` brings both to the tone chosen. `*-sobrancelha.webp` does the same for the brows and the color of the hair.
- **All clothes share one body in clay.** The coat and the armour were painted over the same clay as the tunic: a new outfit needs no 3D model of its own.
