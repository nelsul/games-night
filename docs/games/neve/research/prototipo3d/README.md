# Characters in 3D: the test, and how they are examined

A prototype, not part of the game. `pagina/` is a workshop: a hero to dress and a wolf to fight, and a button that shows
the same scene as it is painted in the game today. `raw/` and `relatorio/` are local only.

| File | What it is |
|---|---|
| `pagina/personagem.js` | the hero, put together from parts: one skeleton, hands and a head, and over them clothes and hair (`veste()`) |
| `pagina/poses.js` | the hero's poses and how a body is put in one |
| `pagina/lobo.js` | the wolf: its poses and movements |
| `pagina/oficina.js`, `index.html` | the page |
| `pagina/exame.js`, `inspecao.js`, `inspecao_lobo.js` | the inspector: what every examination needs, the hero's, and the wolf's |
| `pagina/prova.html` | contact sheets by hand: `folha([...])` in the console |
| `ferramentas/inspecionar.py` | runs the inspector by itself and prints what is wrong |
| `ferramentas/pintar.py`, `tripo.py` | ask Gemini for paintings and Tripo for models, inside a budget |
| `ferramentas/cortar.py`, `projetar.py`, `rostos_busto.py`, `limpar.py` | cut the views, paint the models with them, place the expressions, clean the textures |
| `ferramentas/encaixe.py`, `pecas.py`, `malhas.py`, `entrega.py` | where each head goes on the body; Blender: builds `pagina/pecas/*.glb`; what they share; the textures |

`converter.py`, `rostos.py` and `ver.py` belong to the first test, when Bento was one piece.

## Adding a part

1. **Paint it** as an edit of a sheet that exists (`cavaleiro` from `vistas_2`, `busto_rabo` from `busto_curto`), asking for everything else to stay exactly the same. That is what makes parts fit.
2. `cortar.py`, then `tripo.sh` with the P2 model (`quad`, about 12,000 faces for an outfit, 8,000 for hair). Clothes and animals get a skeleton too (`mixamo`, `quadruped`); hair doesn't need one.
3. `malha.py`, `projetar.py`, `limpar.py`: the painting goes back on the model, and leftovers of outline go away.
4. `pecas.py`: loose pieces come apart by themselves. Metal is told to move as one piece. Look for linings **before** taking the head off, or the light comes in through the collar.
5. Register it in `personagem.js`, and examine it.

## Examining

```bash
python3 ferramentas/inspecionar.py                    # the tunic, the armour and the wolf, all at once, in about 20 seconds
python3 ferramentas/inspecionar.py lobo so=atacar     # one of them, one movement
```

It opens Chromes of its own (no window, an empty profile), looks at every frame of every movement (60 a second), and ends
with 1 when there is an error. `relatorio/<name>/` gets `relatorio.json` and the photographs.

**Nothing is shown to anybody before these three steps:**

1. **The numbers.** No `ERRO`. An `aviso` is looked at in its photograph and either fixed or said out loud.
2. **The photographs, all of them.** The numbers don't know if a pose says what it should: with no error left, the block still didn't look like one. Look at each movement from the four sides, at the hands from close, at the face.
3. **Somebody who doesn't know what was done.** A reviewer who gets only the photographs and the painted originals, and is asked what is wrong with them.

When a mistake gets past the inspector, the fix is two things: the mistake, and a check that would have caught it.

## What it measures

- **Model:** the wrong side of the cloth showing, empty triangles, normals, weights, what casts no shadow, things with nothing to hold them by, scalp showing through the hair.
- **Pose, every frame:** joints inside what a body can do (a man's, or a wolf's spine, neck, tail and legs); hands, feet and paws that reach where they were told; fingers and palm on the grip; shield, blade and ponytail not going through him; feet on the ground, not in it or over it, and no more time in the air than a leap takes; weight over the feet; the shield covering him when he blocks; the face not hidden for long.
- **Movement:** joints that jump between two frames, feet that slide, a blow given with the flat of the blade, a movement that doesn't end where the guard begins, an idle that is frozen, a blow with no pause to read it, skin stretched like rubber, a movement whose outline is hardly different from the guard's, a walk with dead arms, a blow that falls short, a bite that doesn't open and shut or doesn't get there.

The limits are at the top of `inspecao.js` and `inspecao_lobo.js`, each with its reason in Portuguese.
