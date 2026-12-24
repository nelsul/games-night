"""Puts the photographs of the mould on sheets of eight, the way they go to Nano Banana 3, and cuts the references of today's art.

Run: python3 guias.py          writes raw/guia-<piece>.png and raw/folha.json (where each pose is on a sheet)
"""
import json, os
import numpy as np
from PIL import Image
Image.MAX_IMAGE_PIXELS = None
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); RAW = os.path.join(ROOT, 'raw'); M = os.path.join(RAW, 'molde'); m = json.load(open(os.path.join(M, 'molde.json')))
CELL = (1360, 1530); GROUND = 1440; BACK = (238, 236, 230, 255); names = m['poses']; ground = round(m['chao'])
load = lambda n: Image.open(os.path.join(M, n + '.png')).convert('RGBA')
sheet = {'cell': CELL, 'poses': {}}
for i, n in enumerate(names):
    boxes = [load(f'{p}-{n}').getbbox() for p in ('tunica', 'cavaleiro')]; mid = (min(b[0] for b in boxes) + max(b[2] for b in boxes)) // 2
    sheet['poses'][n] = {'at': [i % 4, i // 4], 'left': mid - CELL[0] // 2, 'top': ground - GROUND}
json.dump(sheet, open(os.path.join(RAW, 'folha.json'), 'w'), indent=1)


def body(piece):
    o = Image.new('RGBA', (CELL[0] * 4, CELL[1] * 2), BACK)
    for n, s in sheet['poses'].items():
        c = Image.new('RGBA', CELL); c.paste(load(f'{piece}-{n}'), (-s['left'], -s['top'])); o.alpha_composite(c, (s['at'][0] * CELL[0], s['at'][1] * CELL[1]))
    o.convert('RGB').save(os.path.join(RAW, f'guia-{piece}.png'))


def head(piece):
    w, h = m['perto']['w'], m['perto']['h']; o = Image.new('RGBA', (w * 4, h * 2), BACK)
    for n, s in sheet['poses'].items(): o.alpha_composite(load(f'{piece}-{n}-perto'), (s['at'][0] * w, s['at'][1] * h))
    o.convert('RGB').save(os.path.join(RAW, f'guia-{piece}.png'))


def alone(piece, n):
    """One pose by itself, larger, to paint again what came out wrong on the sheet."""
    s = sheet['poses'][n]; o = Image.new('RGBA', (1530, 1530), BACK); c = Image.new('RGBA', CELL); c.paste(load(f'argila-{n}'), (-s['left'], -s['top'])); o.alpha_composite(c, (85, 0)); o.convert('RGB').save(os.path.join(RAW, f'guia-{piece}-{n}.png'))


alone('tunica', 'fim')
for p in ('tunica', 'argila', 'cavaleiro'): body(p)
for p in ('cabeca', 'curto', 'rabo', 'vazia'): head(p)
for w in ('f',):
    if os.path.exists(os.path.join(M, f'argila-{w}-{names[0]}.png')): body(f'argila-{w}')
ART = '../../arte/raw/gemini/poses/heroi/bento.png'; a = Image.open(ART).convert('RGBA'); w, h = a.size; back = Image.new('RGBA', a.size, (255, 255, 255, 255)); back.alpha_composite(a)
o = Image.new('RGB', (1900, 1530), 'white')
for x0, (l, u, r, d) in ((0, (.525, .09, .76, .47)), (1130, (.81, .5, .95, 1))): c = back.convert('RGB').crop((round(w * l), round(h * u), round(w * r), round(h * d))); c.thumbnail((1120, 1530), Image.LANCZOS); o.paste(c, (x0, 1530 - c.height))
o.save(os.path.join(RAW, 'estilo-corpo.png'))
f = Image.new('RGB', (1500, 1500), 'white')
for i, (x, y) in enumerate([(.13, .125), (.376, .13), (.64, .15), (.871, .125), (.13, .665), (.378, .615), (.591, .6), (.873, .58)][:4] + [(.591, .6), (.873, .58)]):
    c = back.convert('RGB').crop((round(x * w) - 200, round(y * h) - 200, round(x * w) + 200, round(y * h) + 200)).resize((500, 500), Image.LANCZOS); f.paste(c, (i % 3 * 500, i // 3 * 500))
f.crop((0, 0, 1500, 1000)).save(os.path.join(RAW, 'estilo-rosto.png'))

# What is held: the shield and the sword of each pose, on one sheet of sixteen.
TW, TH = 1360, 765; o = Image.new('RGBA', (TW * 4, TH * 4), BACK); things = {}
for k, p in enumerate(('escudo', 'espada')):
    for i, n in enumerate(names):
        a = load(f'{p}-{n}'); b = a.getbbox(); s = min(1.6, (TW - 120) / (b[2] - b[0]), (TH - 90) / (b[3] - b[1])); c = a.crop(b); c = c.resize((round(c.width * s), round(c.height * s)), Image.LANCZOS); x, y = i % 4 * TW + (TW - c.width) // 2, (k * 2 + i // 4) * TH + (TH - c.height) // 2
        o.alpha_composite(c, (x, y)); things[f'{p}-{n}'] = {'at': [x, y], 'from': b[:2], 'scale': s, 'cell': [i % 4 * TW, (k * 2 + i // 4) * TH, TW, TH]}
o.convert('RGB').save(os.path.join(RAW, 'guia-armas.png')); json.dump(things, open(os.path.join(RAW, 'armas.json'), 'w'), indent=1)
S = Image.new('RGB', (2100, 1000), 'white')
for i, (x, y, w2, h2) in enumerate([(.136, .135, .062, .165), (.65, .15, .035, .165), (.405, .67, .035, .15), (.297, .03, .12, .115)]): c = back.convert('RGB').crop((round(w * x), round(h * y), round(w * (x + w2)), round(h * (y + h2)))); c.thumbnail((510, 960), Image.LANCZOS); S.paste(c, (i * 525 + 8, 20))
S.save(os.path.join(RAW, 'estilo-armas.png'))

# The inside of the shield, with the strap for the forearm, larger.
o = Image.new('RGBA', (2720, 1530), BACK)
for k, n in enumerate(('golpe', 'gesto')):
    a = load(f'escudo-{n}'); b = a.getbbox(); s = min(3.2, 1200 / (b[2] - b[0]), 1380 / (b[3] - b[1])); c = a.crop(b); c = c.resize((round(c.width * s), round(c.height * s)), Image.LANCZOS); x, y = k * 1360 + (1360 - c.width) // 2, (1530 - c.height) // 2
    o.alpha_composite(c, (x, y)); things[f'escudo-{n}'] = {'file': 'escudo-dentro', 'at': [x, y], 'from': b[:2], 'scale': s, 'cell': [k * 1360, 0, 1360, 1530]}
o.convert('RGB').save(os.path.join(RAW, 'guia-escudo-dentro.png')); json.dump(things, open(os.path.join(RAW, 'armas.json'), 'w'), indent=1)
