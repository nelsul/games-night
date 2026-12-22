"""Puts the two services side by side: for each picture in the catalogue's "comparacao", what Cloudflare painted
and what Gemini painted, prepared the same way (cut out, on the game's paper), with the round portrait for the
figures and the phone's size for the small pieces.

Run: python3 comparar.py          (needs Pillow; reads raw/cloudflare/ and raw/gemini/)

Writes revisao/comparacao-1.jpg, -2.jpg ...: six pictures a page, Cloudflare on the left, Gemini on the right.
It changes nothing in the game.
"""
import os
from PIL import Image, ImageDraw
import preparar as pre

BOX, GAP, HEAD = 420, 16, 26
SERVICES = ('cloudflare', 'gemini')


def shown(key, service):
    """The picture as the game would have it, inside a box, on the game's paper."""
    cell = Image.new('RGBA', (BOX, BOX), pre.PAPER)
    src = pre.source(key, service)
    if not src:
        ImageDraw.Draw(cell).text((BOX // 2 - 16, BOX // 2), 'falta', fill='#8a8275')
        return cell
    im = Image.open(src)
    group = key.split('/')[0]
    if group == 'cena':
        im = im.convert('RGBA')
        im.thumbnail((BOX, BOX), Image.LANCZOS)
        cell.alpha_composite(im, ((BOX - im.width) // 2, (BOX - im.height) // 2))
        return cell
    whole = pre.cut(im)
    im = whole.copy()
    im.thumbnail((BOX - 110, BOX - 20), Image.LANCZOS)
    cell.alpha_composite(im, (10, BOX - 10 - im.height))
    pen = ImageDraw.Draw(cell)
    if group in ('heroi', 'inimigo'):
        # the round portrait, at twice and at once a phone's size
        x, y, side = pre.face(whole)
        w = whole.width
        head = whole.crop([round(v) for v in ((x - side / 2) * w, (y - side / 2) * w, (x + side / 2) * w, (y + side / 2) * w)])
        for size, top in ((88, 12), (44, 112)):
            small = head.resize((size, size), Image.LANCZOS)
            mask = Image.new('L', (size, size), 0)
            ImageDraw.Draw(mask).ellipse((0, 0, size - 1, size - 1), fill=255)
            at = (BOX - 10 - size, top)
            pen.ellipse((at[0] - 2, at[1] - 2, at[0] + size + 1, at[1] + size + 1), fill='#3b3a45')
            pen.ellipse((at[0], at[1], at[0] + size - 1, at[1] + size - 1), fill='#f4ede0')
            cell.paste(small, at, Image.composite(small.getchannel('A'), Image.new('L', small.size, 0), mask))
    else:
        # an item or a piece of the map: as small as the game shows it
        square = Image.new('RGBA', (max(whole.size),) * 2)
        square.paste(whole, ((square.width - whole.width) // 2, (square.height - whole.height) // 2))
        for size, top in ((56, 12), (28, 80)):
            cell.alpha_composite(square.resize((size, size), Image.LANCZOS), (BOX - 10 - size, top))
    return cell


def main():
    keys = pre.cat['comparacao']
    os.makedirs(pre.REV, exist_ok=True)
    width = GAP * 3 + BOX * 2
    for n in range(0, len(keys), 6):
        rows = keys[n:n + 6]
        page = Image.new('RGB', (width, HEAD + len(rows) * (BOX + HEAD)), '#f4ede0')
        pen = ImageDraw.Draw(page)
        for i, service in enumerate(SERVICES):
            pen.text((GAP + i * (BOX + GAP) + 4, 7), service, fill='#3a3640')
        for r, key in enumerate(rows):
            y = HEAD + r * (BOX + HEAD)
            pen.text((GAP + 4, y + BOX + 6), key, fill='#3a3640')
            for i, service in enumerate(SERVICES):
                page.paste(shown(key, service).convert('RGB'), (GAP + i * (BOX + GAP), y))
        name = f'comparacao-{n // 6 + 1}.jpg'
        page.save(os.path.join(pre.REV, name), quality=90)
        print('revisao/' + name)
    have = {s: sum(1 for k in keys if pre.source(k, s)) for s in SERVICES}
    print(', '.join(f'{s}: {have[s]} de {len(keys)}' for s in SERVICES))


if __name__ == '__main__':
    main()
