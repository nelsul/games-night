"""Measures how faithful a painted sheet is to the mould: how much each mask and each silhouette moved, in millimeters of the hero.

Run: python3 conferir.py [sheet ...]
"""
import json, os, sys
import numpy as np
from PIL import Image
from scipy import ndimage as nd
from concurrent.futures import ProcessPoolExecutor
Image.MAX_IMAGE_PIXELS = None
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); RAW = os.path.join(ROOT, 'raw')
BODY = {'tunica': 'tunica', 'manto': 'argila', 'cavaleiro': 'cavaleiro'}; HEAD = ('cabeca', 'curto', 'rabo')
pink = lambda a: (a[..., 3] > 128) & (a[..., 0] > 150) & (a[..., 2] > 150) & (a[..., 1] < 110)


def edge(a, b):
    """How far the outline of a is from that of b: the middle distance and the worst twentieth."""
    line = lambda m: m & ~nd.binary_erosion(m); d = nd.distance_transform_edt(~line(b))[line(a)]
    return np.median(d), np.percentile(d, 95)


def one(job):
    name, i, n = job; body = name in BODY; w, h = (1360, 1530) if body else (680, 765); mm = 1000 / (700 if body else 1520)
    box = (i % 4 * w, i // 4 * h, i % 4 * w + w, i // 4 * h + h); a = np.asarray(Image.open(os.path.join(RAW, name + '.png')).convert('RGBA').resize((w * 4, h * 2)).crop(box))
    g = np.asarray(Image.open(os.path.join(RAW, f'guia-{BODY.get(name, name)}.png')).convert('RGB').crop(box)).astype(int); g = np.dstack([g, np.full(g.shape[:2], 255)]); whole = np.abs(g[..., :3] - (238, 236, 230)).max(2) > 12
    if name == 'cabeca': pa, pg = a[..., 3] > 128, whole
    else: pa, pg = pink(a), pink(g)
    r = [n, *(round(float(x * mm), 1) for x in edge(pa, pg))]; fa = a[..., 3] > 128; iou = (fa & whole).sum() / (fa | whole).sum(); return name, r + [round(float(iou), 3)]


if __name__ == '__main__':
    names = sys.argv[1:] or [x for x in (*BODY, *HEAD) if os.path.exists(os.path.join(RAW, x + '.png'))]; poses = list(json.load(open(os.path.join(RAW, 'folha.json')))['poses'])
    with ProcessPoolExecutor(8) as ex: out = list(ex.map(one, [(x, i, n) for x in names for i, n in enumerate(poses)]))
    for x in names: print(x, '· pose: máscara mediana e pior vigésimo em mm, silhueta em comum'); print('  ', '  '.join(f'{r[0]} {r[1]}/{r[2]} {r[3]}' for k, r in out if k == x))
