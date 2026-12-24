"""Makes the game's small pictures from what fotografar.py pagina=jogo took of the models (relatorio/jogo-*.webp), into
web/static/games/neve/{itens,rostos,elenco}. It never writes over a picture that was there before (raw/ja_havia.json says which ones).

Run with the Python that has Pillow and scipy: python3 icones.py armas | trajes | rostos
Weapons and outfits get the thin dark brown line of the painted things (../../arte/catalogo.json, estilo_objeto), so a bag looks like one hand drew it.
"""
import glob, json, os, sys
import numpy as np
from PIL import Image
from scipy import ndimage as nd
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); GAME = os.path.join(ROOT, '..', '..', '..', '..', '..', 'web', 'static', 'games', 'neve'); SEEN = os.path.join(ROOT, 'relatorio')
KEPT = os.path.join(ROOT, 'raw', 'ja_havia.json')
if not os.path.exists(KEPT): json.dump(sorted(f'{d}/{f}' for d in ('itens', 'rostos', 'cenas') for f in os.listdir(os.path.join(GAME, d))), open(KEPT, 'w'))
kept = set(json.load(open(KEPT))); LINE = np.array([74, 50, 40])


def line(im, px):
    """A line around it, px wide, outside its own shape."""
    a = np.asarray(im).astype(float); al = a[..., 3] / 255; far = nd.distance_transform_edt(al < .5); ring = np.clip(px + .5 - far, 0, 1); ring[al >= .5] = 1; out = np.zeros_like(a)
    out[..., :3] = a[..., :3] * al[..., None] + LINE * (1 - al[..., None]); out[..., 3] = np.maximum(ring, al) * 255; return Image.fromarray(out.clip(0, 255).astype(np.uint8))


def small(src, side, name, border=3.4, quality=88, keep=1):
    """Cut to what it shows, outlined, centered in a square. keep: how much of its height stays, from the top."""
    im = Image.open(src).convert('RGBA')
    if keep < 1: top, bot = (lambda b: (b[1], b[3]))(im.getbbox()); im = im.crop((0, 0, im.width, round(top + (bot - top) * keep)))
    pad = Image.new('RGBA', (im.width + 40, im.height + 40)); pad.paste(im, (20, 20)); b = pad.getchannel('A').point(lambda v: 255 if v > 20 else 0).getbbox(); im = pad.crop((b[0] - 8, b[1] - 8, b[2] + 8, b[3] + 8)); k = max(im.size) / (side - 6)
    if border: im = line(im, border * k / 3.4)
    if keep < 1: im = im.crop((0, 0, im.width, im.height - 10))  # cut straight, with no line under it
    im = im.resize((max(1, round(im.width / k)), max(1, round(im.height / k))), Image.LANCZOS); o = Image.new('RGBA', (side, side)); o.paste(im, ((side - im.width) // 2, (side - im.height) // 2)); save(o, name, quality); return o


def save(o, name, quality):
    if name in kept: sys.exit('there was a picture there before: ' + name)
    p = os.path.join(GAME, name); os.makedirs(os.path.dirname(p), exist_ok=True); o.save(p, quality=quality, method=6)


what = sys.argv[1]
if what == 'armas':
    other = {'malho_de_ferrador', 'cajado_de_ambar', 'ticao_de_baltazar'}  # painted icons that don't look like what is in the hand; the rest do, and stay
    for f in sorted(glob.glob(os.path.join(SEEN, 'jogo-arma-*.webp'))):
        n = os.path.basename(f)[10:-5]; there = f'itens/{n}.webp' in kept
        if there and n not in other: continue
        small(f, 144, f'itens/{"novo-" if there else ""}{n}.webp', border=4.4); print(('novo-' if there else '') + n, end=' ')
elif what == 'trajes':
    for f in sorted(glob.glob(os.path.join(SEEN, 'jogo-traje-*.webp'))): n = os.path.basename(f)[11:-5]; small(f, 144, f'itens/traje-{n}.webp', border=4.4, keep=.66); print(n, end=' ')
elif what == 'rostos':
    for f in sorted(glob.glob(os.path.join(SEEN, 'jogo-rosto-*.webp'))):
        n = os.path.basename(f)[11:-5]; im = Image.open(f).convert('RGBA'); a = np.asarray(im.getchannel('A')); top = int(np.argmax((a > 40).any(1))); k = 704 - max(0, top - 60); im = im.crop(((704 - k) // 2, 704 - k, (704 - k) // 2 + k, 704)).resize((176, 176), Image.LANCZOS); save(im, f'rostos/{n}.webp', 86)
    for f in sorted(glob.glob(os.path.join(SEEN, 'jogo-elenco-*.webp'))):
        n = os.path.basename(f)[12:-5]; im = Image.open(f).convert('RGBA'); im = im.crop(im.getchannel('A').point(lambda v: 255 if v > 20 else 0).getbbox()); save(im, f'elenco/{n}.webp', 86); print(n, im.size, end=' ')
print()
