"""Turns the pictures in raw/<service>/ into the game's: figures, items and map pieces cut out of their background,
everything as WebP, and the list the site reads (web/src/lib/games/neve/art/figuras.json). A picture that isn't in
raw/ keeps its drawing in code.

Run: python3 preparar.py [--servico cloudflare|gemini]          (needs Pillow)

The service is the catalogue's ("servico") unless --servico says otherwise. The game shows one service's pictures
at a time: what this writes replaces what was there, and files it no longer makes are removed.

It also writes sheets to look at, in revisao/: folha.jpg, with every picture as the game will have it; rostos.jpg,
with the round portraits; and miudos.jpg, with the items and the map's pieces at the size a phone shows them.
"""
import json, os, sys
from concurrent.futures import ProcessPoolExecutor
from PIL import Image, ImageChops, ImageDraw, ImageFilter

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
REPO = os.path.join(ROOT, '..', '..', '..', '..')
REV = os.path.join(ROOT, 'revisao')
OUT = os.path.join(REPO, 'web', 'static', 'games', 'neve')
LIST = os.path.join(REPO, 'web', 'src', 'lib', 'games', 'neve', 'art', 'figuras.json')
FOLDERS = ('figuras', 'rostos', 'cenas', 'itens', 'mapa')  # only this tool writes in them
PAPER = '#e6dcc6'
with open(os.path.join(ROOT, 'catalogo.json'), encoding='utf-8') as f:
    cat = json.load(f)
SERVICE = sys.argv[sys.argv.index('--servico') + 1] if '--servico' in sys.argv else cat.get('servico', 'cloudflare')


def source(key, service=None):
    """The picture's file in raw/, if it has been painted."""
    for ext in ('.jpg', '.png'):
        path = os.path.join(ROOT, 'raw', service or SERVICE, *key.split('/')) + ext
        if os.path.exists(path):
            return path
    return None


def cut(im, tol=28):
    """Makes the flat background transparent: whatever is close to the border's color and reaches the border, plus
    large patches of it that the figure closes in (between an arm and the body). A picture that already came with
    nothing behind it is only trimmed."""
    if im.mode == 'RGBA' and im.getchannel('A').getextrema()[0] < 16:
        return im.crop(im.getchannel('A').point(lambda v: 255 if v > 40 else 0).getbbox())
    im = im.convert('RGB')
    w, h = im.size
    edge = sorted([im.getpixel((x, y)) for x in range(0, w, 4) for y in (0, h - 1)] + [im.getpixel((x, y)) for y in range(0, h, 4) for x in (0, w - 1)], key=sum)
    ref = edge[len(edge) // 2]
    r, g, b = ImageChops.difference(im, Image.new('RGB', im.size, ref)).split()
    far = ImageChops.lighter(ImageChops.lighter(r, g), b)
    near = far.point(lambda v: 255 if v < tol else 0)  # 255 where it looks like the background
    marked = near.copy()
    for x in range(0, w, 5):
        for y in range(0, h, 5):
            if marked.getpixel((x, y)) != 255:
                continue
            before = marked.histogram()[128]
            ImageDraw.floodfill(marked, (x, y), 128)
            size = marked.histogram()[128] - before
            on_edge = x < 8 or y < 8 or x >= w - 8 or y >= h - 8
            if not on_edge and size < w * h // 9000:  # a speck of that color, not a hole
                ImageDraw.floodfill(marked, (x, y), 1)
    keep = marked.point(lambda v: 0 if v == 128 else 255)
    keep = keep.filter(ImageFilter.MinFilter(3)).filter(ImageFilter.GaussianBlur(0.8))
    # The background's color bleeds into the outline: take out of the rim what its strong channels (green's one,
    # magenta's two) have above the others.
    top = [i for i in range(3) if ref[i] > sum(ref) / 3]
    ch = list(im.split())
    rim = keep.filter(ImageFilter.MinFilter(7)).point(lambda v: 255 - v)
    if 0 < len(top) < 3:
        rest = [c for i, c in enumerate(ch) if i not in top]
        strong = ch[top[0]] if len(top) == 1 else ImageChops.darker(ch[top[0]], ch[top[1]])
        spill = ImageChops.subtract(strong, rest[0] if len(rest) == 1 else ImageChops.lighter(*rest))
        for i in top:
            ch[i] = Image.composite(ImageChops.subtract(ch[i], spill), ch[i], rim)
    out = Image.merge('RGB', ch).convert('RGBA')
    out.putalpha(keep)
    return out.crop(keep.point(lambda v: 255 if v > 40 else 0).getbbox())


def face(im):
    """A guess at the head: the middle of what is in the top eighth of the figure, and a square a third of its
    height. As the game wants it: center x, center y and side, as parts of the picture's width."""
    w, h = im.size
    top = im.getchannel('A').crop((0, 0, w, h // 8)).point(lambda v: 255 if v > 128 else 0).getbbox() or (0, 0, w, 1)
    side = min(1, h * 0.3 / w)
    return [round((top[0] + top[2]) / 2 / w, 3), round(side * 0.5, 3), round(side, 3)]


def figure(p, service=None):
    key = f"{p['tipo']}/{p['id']}"
    src = source(key, service)
    if not src:
        return None
    whole = cut(Image.open(src))
    # Everybody stands on the same line, at the bottom of a frame of the same height; the short ones are short in
    # it. A picture is never made larger than it was painted: the frame shrinks instead.
    part = 0.96 * p.get('estatura', 1)
    tall = min(p['altura'], round(whole.height / part))
    h = round(tall * part)
    im = whole.resize((max(1, round(whole.width * h / whole.height)), h), Image.LANCZOS)
    top = round(tall * 0.98) - h
    frame = Image.new('RGBA', (im.width, tall))
    frame.paste(im, (0, top))
    name = f"figuras/{p['id'].replace('/', '-')}.webp"
    entry = {'src': '/games/neve/' + name, 'w': frame.width, 'h': frame.height}
    if 'de' not in p:
        x, y, side = face(im)
        entry['face'] = p.get('rosto') or [x, round(y + top / im.width, 3), side]
        # The round portrait gets a file of its own, cut from the picture as it was painted: sharper and lighter.
        x, y, side = entry['face']
        k = whole.height / h
        box = [round(v * k) for v in ((x - side / 2) * im.width, (y - side / 2) * im.width - top, (x + side / 2) * im.width, (y + side / 2) * im.width - top)]
        small = f"rostos/{p['tipo']}-{p['id']}.webp"
        whole.crop(box).resize((176, 176), Image.LANCZOS).save(os.path.join(OUT, small), quality=86, method=6)
        entry['retrato'] = '/games/neve/' + small
    frame.save(os.path.join(OUT, name), quality=86, method=6)
    return key, entry


def scene(p, service=None):
    key = f"cena/{p['id']}"
    src = source(key, service)
    if not src:
        return None
    im = Image.open(src).convert('RGB')
    rim = round(min(im.size) * 0.015)  # a painting's edge sometimes fades into paper
    im = im.crop((rim, rim, im.width - rim, im.height - rim))
    w, h = p['tamanho']
    k = max(w / im.width, h / im.height)
    if k > 1:  # asked for more than was painted: keep the shape, at the size there is
        w, h, k = round(w / k), round(h / k), 1
    im = im.resize((max(w, round(im.width * k)), max(h, round(im.height * k))), Image.LANCZOS)
    # "foco" says which part must stay when the picture is cut to its shape: [0.5, 0] keeps the top.
    fx, fy = p.get('foco', [0.5, 0.5])
    x, y = round((im.width - w) * fx), round((im.height - h) * fy)
    name = f"cenas/{p['id'].replace('/', '-')}.webp"
    im.crop((x, y, x + w, y + h)).save(os.path.join(OUT, name), quality=82, method=6)
    return key, {'src': '/games/neve/' + name, 'w': w, 'h': h}


def piece(group, folder, p, side, service=None):
    """An item or a piece of the map: cut out and centered in a square."""
    key = f"{group}/{p['id']}"
    src = source(key, service)
    if not src:
        return None
    im = cut(Image.open(src))
    # What stands on a hex stands on one line, the same for every piece.
    ground = round(side * 0.88) if group == 'mapa' else 0
    k = p.get('escala', 1)  # grass isn't as tall as a tree
    im.thumbnail((round((side - 8) * k), round(((ground or side - 4) - 4) * k)), Image.LANCZOS)
    frame = Image.new('RGBA', (side, side))
    frame.paste(im, ((side - im.width) // 2, ground - im.height if ground else (side - im.height) // 2))
    name = f"{folder}/{p['id'].replace('/', '-')}.webp"
    frame.save(os.path.join(OUT, name), quality=88, method=6)
    return key, {'src': '/games/neve/' + name, 'w': side, 'h': side}


def item(p, service=None):
    return piece('item', 'itens', p, 144, service)


def stamp(p, service=None):
    return piece('mapa', 'mapa', p, p['lado'], service)


def opened(e):
    return Image.open(os.path.join(OUT, *e['src'].split('/')[3:])).convert('RGBA')


def portrait(e):
    """The round portrait as the game shows it, at twice a phone's size."""
    im = Image.open(os.path.join(OUT, *e['retrato'].split('/')[3:])).convert('RGBA').resize((88, 88), Image.LANCZOS)
    back = Image.new('RGBA', im.size, PAPER)
    back.alpha_composite(im)
    mask = Image.new('L', (88, 88), 0)
    ImageDraw.Draw(mask).ellipse((0, 0, 87, 87), fill=255)
    out = Image.new('RGBA', (88, 88))
    out.paste(back, (0, 0), mask)
    return out


def tiny(e):
    """A small picture at the size a phone shows it, and at twice that."""
    im = opened(e)
    out = Image.new('RGBA', (96, 60))
    for side, x in ((28, 4), (56, 38)):
        small = im.resize((side, side), Image.LANCZOS)
        out.alpha_composite(small, (x, (60 - side) // 2))
    return out


def sheet(name, entries, cell, show):
    """A page with every picture and its name under it."""
    cols = 8
    page = Image.new('RGB', (cols * cell, -(-len(entries) // cols) * (cell + 14)), '#f4ede0')
    pen = ImageDraw.Draw(page)
    for i, (key, e) in enumerate(entries.items()):
        im = show(e)
        x, y = i % cols * cell, i // cols * (cell + 14)
        page.paste(im, (x + (cell - im.width) // 2, y + 5), im)
        pen.text((x + 4, y + cell), key.split('/', 1)[1].replace('terreno/', '').replace('evento/', '')[:cell // 6], fill='#3a3640')
    page.save(os.path.join(REV, name), quality=88)


def main():
    for d in (*[os.path.join(OUT, f) for f in FOLDERS], REV):
        os.makedirs(d, exist_ok=True)
    with ProcessPoolExecutor(4) as ex:
        done = dict(r for r in [*ex.map(figure, cat['figuras']), *ex.map(scene, cat['cenas']), *ex.map(item, cat['itens']), *ex.map(stamp, cat['mapa'])] if r)
    with open(LIST, 'w', encoding='utf-8', newline='\n') as f:
        json.dump(done, f, ensure_ascii=False, indent='\t')
        f.write('\n')
    made = {v.split('/', 3)[3] for e in done.values() for k, v in e.items() if k in ('src', 'retrato')}
    for folder in FOLDERS:  # what an earlier run made and this one didn't
        for name in os.listdir(os.path.join(OUT, folder)):
            if f'{folder}/{name}' not in made:
                os.remove(os.path.join(OUT, folder, name))
    if done:
        sheet('folha.jpg', done, 200, lambda e: (lambda im: im.thumbnail((190, 190)) or im)(opened(e)))
        faces = {k: e for k, e in done.items() if 'retrato' in e}
        if faces:
            sheet('rostos.jpg', faces, 110, portrait)
        small = {k: e for k, e in done.items() if k.startswith(('item/', 'mapa/'))}
        if small:
            sheet('miudos.jpg', small, 110, tiny)
    total = len(cat['figuras']) + len(cat['cenas']) + len(cat['itens']) + len(cat['mapa'])
    print(f'{SERVICE}: {len(done)} de {total} imagens; as outras seguem desenhadas em código')


if __name__ == '__main__':
    main()
