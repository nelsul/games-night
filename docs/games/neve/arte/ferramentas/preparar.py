"""Turns the pictures in raw/ into the game's: figures cut out of their flat background, everything as WebP, and the
list the site reads (web/src/lib/games/neve/art/figuras.json). A picture that isn't in raw/ keeps its drawing in code.

Run: python3 preparar.py          (needs Pillow; writes revisao/folha.jpg to look at them all at once)
"""
import json, os
from concurrent.futures import ProcessPoolExecutor
from PIL import Image, ImageChops, ImageDraw, ImageFilter

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
REPO = os.path.join(ROOT, '..', '..', '..', '..')
RAW, REV = os.path.join(ROOT, 'raw'), os.path.join(ROOT, 'revisao')
OUT = os.path.join(REPO, 'web', 'static', 'games', 'neve')
LIST = os.path.join(REPO, 'web', 'src', 'lib', 'games', 'neve', 'art', 'figuras.json')
with open(os.path.join(ROOT, 'catalogo.json'), encoding='utf-8') as f:
    cat = json.load(f)


def cut(im, tol=70):
    """Makes the flat background transparent: whatever is close to the border's color and reaches the border, plus
    large patches of it that the figure closes in (between an arm and the body)."""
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
    # The background's color bleeds into the outline: pull the strongest channel of it back to the other two.
    top = max(range(3), key=lambda i: ref[i] - sum(ref) / 3)
    ch = list(im.split())
    others = ImageChops.lighter(*[c for i, c in enumerate(ch) if i != top])
    rim = keep.filter(ImageFilter.MinFilter(7)).point(lambda v: 255 - v)
    ch[top] = Image.composite(ImageChops.darker(ch[top], others), ch[top], rim)
    out = Image.merge('RGB', ch).convert('RGBA')
    out.putalpha(keep)
    return out.crop(keep.point(lambda v: 255 if v > 40 else 0).getbbox())


def face(im):
    """A guess at the head: the middle of what is in the top eighth of the figure, and a square a third of its height."""
    w, h = im.size
    top = im.getchannel('A').crop((0, 0, w, h // 8)).point(lambda v: 255 if v > 128 else 0).getbbox() or (0, 0, w, 1)
    side = min(1, h * 0.3 / w)
    return [round((top[0] + top[2]) / 2 / w, 3), round(side * 0.5, 3), round(side, 3)]


def figure(p):
    src = os.path.join(RAW, p['tipo'], p['id'] + '.jpg')
    if not os.path.exists(src):
        return None
    im = cut(Image.open(src))
    # Everybody stands on the same line, at the bottom of a frame of the same height; the short ones are short in it.
    h = round(p['altura'] * 0.96 * p.get('estatura', 1))
    im = im.resize((max(1, round(im.width * h / im.height)), h), Image.LANCZOS)
    top = round(p['altura'] * 0.98) - h
    x, y, side = face(im)
    frame = Image.new('RGBA', (im.width, p['altura']))
    frame.paste(im, (0, top))
    im, guess = frame, [x, round(y + top / im.width, 3), side]
    name = f"figuras/{p['id']}.webp"
    im.save(os.path.join(OUT, name), quality=84, method=6)
    return f"{p['tipo']}/{p['id']}", {'src': '/games/neve/' + name, 'w': im.width, 'h': im.height, 'face': p.get('rosto') or guess}


def scene(p):
    src = os.path.join(RAW, 'cena', *p['id'].split('/')) + '.jpg'
    if not os.path.exists(src):
        return None
    im = Image.open(src).convert('RGB')
    w, h = p['tamanho']
    k = max(w / im.width, h / im.height)
    im = im.resize((round(im.width * k), round(im.height * k)), Image.LANCZOS)
    x, y = (im.width - w) // 2, (im.height - h) // 2
    name = f"cenas/{p['id'].replace('/', '-')}.webp"
    im.crop((x, y, x + w, y + h)).save(os.path.join(OUT, name), quality=80, method=6)
    return f"cena/{p['id']}", {'src': '/games/neve/' + name, 'w': w, 'h': h}


def main():
    for d in (os.path.join(OUT, 'figuras'), os.path.join(OUT, 'cenas'), REV):
        os.makedirs(d, exist_ok=True)
    with ProcessPoolExecutor(4) as ex:
        done = dict(r for r in [*ex.map(figure, cat['figuras']), *ex.map(scene, cat['cenas'])] if r)
    with open(LIST, 'w', encoding='utf-8', newline='\n') as f:
        json.dump(done, f, ensure_ascii=False, indent='\t')
        f.write('\n')
    if done:
        cols = 8
        page = Image.new('RGB', (cols * 200, -(-len(done) // cols) * 200), '#f4ede0')
        for i, e in enumerate(done.values()):
            im = Image.open(os.path.join(OUT, *e['src'].split('/')[3:]))
            im.thumbnail((190, 190))
            page.paste(im, (i % cols * 200 + 5, i // cols * 200 + 5), im if im.mode == 'RGBA' else None)
        page.save(os.path.join(REV, 'folha.jpg'), quality=88)
    print(len(done), 'de', len(cat['figuras']) + len(cat['cenas']), 'imagens; as outras seguem desenhadas em código')


if __name__ == '__main__':
    main()
