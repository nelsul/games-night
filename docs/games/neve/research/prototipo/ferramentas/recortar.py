"""Cuts the painted pictures into the layers the page puts together, all in the coordinates of the base body.

Everything a player can color is kept as shading (1 = the lit color) to be multiplied by the chosen color.
Run: python3 recortar.py [corpos] [cabeca] [grades] [armas]    (needs pillow, numpy, scipy; no names = all)
"""
import json, os, sys
import numpy as np
from PIL import Image, ImageDraw
from scipy import ndimage as nd, optimize as op

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
RAW, OUT = os.path.join(ROOT, 'raw'), os.path.join(ROOT, 'pagina', 'pecas')
SKIN = np.array([248., 215, 184])
BODY = (420, 80, 1620, 2020); BS = .75          # the crop of the body, and its scale in the files
EAR = [(340, 430), (372, 424), (418, 452), (440, 470), (446, 500), (440, 522), (430, 538), (418, 546), (400, 540), (380, 520), (350, 470)]
HEAD = (200, 90, 800, 960)                      # the crop of the head's picture (scale 1)


def load(n): return np.asarray(Image.open(os.path.join(RAW, n + '.png')).convert('RGBA')).astype(np.float32)


def save(n, rgb, a, crop=None, scale=1):
    im = np.dstack([np.clip(rgb, 0, 255), np.clip(a, 0, 1) * 255]).round().astype(np.uint8)
    if crop: im = im[crop[1]:crop[3], crop[0]:crop[2]]
    im = Image.fromarray(im)
    if scale != 1:
        p = im.convert('RGBa').resize((round(im.width * scale), round(im.height * scale)), Image.LANCZOS); im = p.convert('RGBA')
    im.save(os.path.join(OUT, n + '.webp'), quality=90, alpha_quality=95, method=4)


def soft(m, s=.8): return nd.gaussian_filter(m.astype(np.float32), s)
def step(x, a, b): t = np.clip((x - a) / (b - a), 0, 1); return t * t * (3 - 2 * t)


def skinish(p, least=.22):
    r, g, b = p[..., 0], p[..., 1], p[..., 2]
    k = (r - b) / np.maximum(r, 1)
    return (r > 150) & (k > least) & (k < .46) & (r > g) & (g > b) & (g / np.maximum(r, 1) > .66) & (p[..., 3] > 128)


def split_skin(p, where, least=.22):
    """The skin as shading, and all the rest with nothing of the skin's color on its edges."""
    m = nd.binary_opening(skinish(p, least) & where, iterations=2)
    m = nd.binary_closing(m, iterations=2)
    ring = nd.binary_dilation(m, iterations=6)
    shade = np.clip(p[..., :3] / SKIN, 0, 1) * 255
    rest, a = p[..., :3].copy(), p[..., 3] / 255 * (1 - m)
    near = nd.binary_dilation(m, iterations=3) & ~m
    dark = np.clip((248 - p[..., 0]) / 205, 0, 1)
    rest[near] = (38, 24, 22)
    a = np.where(near, a * dark, a)
    return shade, soft(ring & (p[..., 3] > 0), .6) * p[..., 3] / 255, rest, a


def bodies():
    yy, xx = np.mgrid[0:2048, 0:2048]
    hands = ((xx > 460) & (xx < 790) & (yy > 860)) | ((xx > 1340) & (xx < 1590) & (yy > 840) & (yy < 1060))
    beyond = lambda d: ((xx < 800) & ((xx - 568) * -.519 + (yy - 931) * .854 > d)) | ((xx > 1300) & ((xx - 1490) * .672 + (yy - 912) * .741 > d))   # past the wrists
    neck = (xx > 900) & (xx < 1210) & (yy < 540)
    blank = nd.map_coordinates(jaw(load('cabeca')).astype(np.float32), [(yy + 163.47) / .8594, (xx - 609.97) / .8594], order=1) > .2   # the base's own head
    blank = nd.binary_dilation(blank, iterations=5) & ~((xx > 978) & (xx < 1072) & (yy > 325))
    for n in ('corpo', 'couro', 'placas', 'manto', 'viajante'):
        for s in 'ab':
            p = load(f'{n}_{s}')
            p[:300, :, 3] = 0; p[blank, 3] = 0                    # the head is a piece of its own
            hole = hands & (p[..., :3].min(-1) > 205) & (p[..., 3] > 0) & (xx < 640) & (yy > 960)   # inside the fist
            p[nd.binary_dilation(hole, iterations=2)] = (52, 34, 32, 255)
            shade, sa, rest, ra = split_skin(p, np.ones_like(neck) if n == 'corpo' else (hands & beyond(-22 if n == 'viajante' else -60)) | (neck & (yy < 470)), .235 if n == 'viajante' else .22)
            save(f'{n}_{s}_pele', shade, sa, BODY, BS); save(f'{n}_{s}', rest, ra, BODY, BS)


def fit(src, dst, guess, only=None):
    """Where dst's head is in src: the scale and place that make both outlines agree."""
    n = 6
    d = nd.zoom(dst, 1 / n, order=1); ys, xs = np.mgrid[0:d.shape[0], 0:d.shape[1]] * n
    sm = nd.gaussian_filter(src, 3); w = np.ones_like(d) if only is None else only(ys, xs)
    def bad(v):
        s, tx, ty = v
        return (np.abs(nd.map_coordinates(sm, [ys * s + ty, xs * s + tx], order=1) - d) * w).sum() / w.sum()
    best = min((op.minimize(bad, (guess[0] * k, guess[1] + dx - (k - 1) * guess[0] * 510, guess[2] - (k - 1) * guess[0] * 470), method='Nelder-Mead', options={'xatol': .002, 'fatol': 1e-6, 'maxiter': 260, 'initial_simplex': None}) for k in (.94, 1, 1.06) for dx in (-12, 12)), key=lambda r: r.fun)
    return best.x, best.fun


def warp(p, v, shape=(1024, 1024)):
    s, tx, ty = v; ys, xs = np.mgrid[0:shape[0], 0:shape[1]]
    q = np.dstack([p[..., :3] * p[..., 3:] / 255, p[..., 3]])
    if s > 1.15: q = nd.gaussian_filter(q, (s * .32, s * .32, 0))
    q = np.dstack([nd.map_coordinates(q[..., c], [ys * s + ty, xs * s + tx], order=1) for c in range(4)])
    q[..., :3] = q[..., :3] * 255 / np.maximum(q[..., 3:], 1)
    return q


def jaw(p):
    """The head without its neck: what the line of the jaw closes in, with that line."""
    lit = (np.abs(p[..., :3] - SKIN).max(-1) < 34) & (p[..., 3] > 200)
    lab, _ = nd.label(lit); face = lab == lab[480, 540]
    yy = np.arange(p.shape[0])[:, None]
    m = nd.binary_fill_holes(nd.binary_closing(face, iterations=4)) | ((p[..., 3] > 0) & (yy < 512))
    m = nd.binary_opening(m, iterations=3)
    return nd.binary_dilation(m, iterations=6) & (p[..., 3] > 0)


def cells(name, base):
    p = load(name); h, w = p.shape[0] // 2, p.shape[1] // 3
    for i in range(6):
        q = p[(i // 3) * h:(i // 3 + 1) * h, (i % 3) * w:(i % 3 + 1) * w]
        a = q[..., 3] > 128; ys, xs = np.nonzero(a[int(h * .55):])          # the neck and jaw are the same in all
        bottom = ys.max() + int(h * .55); right = np.nonzero(a[int(h * .3):int(h * .6)].any(0))[0].max()
        s0 = (bottom - np.nonzero(a[:, int(w * .52)])[0].min()) / 398
        v, bad = fit(q[..., 3] / 255, base[..., 3] / 255, (s0, right - 629 * s0, bottom - 710 * s0) if name != 'racas' else (1.5855, -389, -361), (lambda y, x: ((x > 480) & (y > 440)) | (y > 640)) if name == 'racas' else None)
        print(f'  {name} {i + 1}: scale {v[0]:.3f} place {v[1]:.0f},{v[2]:.0f} mismatch {bad:.4f}', flush=True)
        yield i, warp(q, v)


def feature(name, p, base, where, brow=None):
    """What was painted on the blank face: lines and shades to multiply, colors on top, iris and brows to color."""
    d = np.abs(p[..., :3] - base[..., :3]).max(-1) * where
    d *= nd.binary_dilation(nd.binary_opening(d > 26, iterations=1), iterations=5)
    r, g, b = p[..., 0], p[..., 1], p[..., 2]; hi, lo = p[..., :3].max(-1), p[..., :3].min(-1)
    here = d > 12
    iris = here & (g > r + 10) & (g > b + 6)
    iris = nd.binary_closing(iris, iterations=1)
    gray = here & (hi - lo < 34)
    out = {}
    if brow is not None:
        lab, n = nd.label(nd.binary_opening(gray & (hi > 60) & (hi < 190), iterations=1)); keep = np.zeros_like(here)
        for k in range(1, n + 1):
            ys, xs = np.nonzero(lab == k)
            if ys.mean() < brow and len(ys) > 60: keep |= lab == k
        keep = nd.binary_dilation(keep, iterations=2) & here
        out['sobrancelha'] = (np.repeat(np.clip(hi / 125, 0, 1)[..., None], 3, 2) * 255, soft(keep, .6)); gray &= ~keep; iris &= ~keep
        d = np.where(keep, 0, d)
    if name == 'olhos_6': iris = here & (hi > 48) & (hi < 150) & (r >= g) & (hi - lo > 12) & (hi - lo < 70) & (yy6(r) > 470) & (yy6(r) < 500) & nd.binary_dilation(nd.binary_opening(gray & (hi > 190), iterations=1), iterations=9); iris = nd.binary_opening(iris, iterations=2)
    red = here & (r > 90) & (g / np.maximum(r, 1) < .64) & (r > 110)
    solid = (gray & (hi > 150)) | red | iris
    solid = nd.binary_closing(solid, iterations=1)
    out['tinta'] = (p[..., :3], soft(solid & ~iris, .6))
    out['iris'] = (np.repeat(np.clip(g / 150, 0, 1.15)[..., None], 3, 2) * 220, soft(iris, .6))
    out['linha'] = (np.clip(p[..., :3] / SKIN, 0, 1) * 255, step(d, 8, 26) * (1 - .0 * solid))
    for k, (rgb, a) in out.items():
        if (a > .3).sum() > 12: save(f'{name}_{k}', rgb, a, HEAD); made.append(f'{name}_{k}')


def yy6(a): return np.arange(a.shape[0])[:, None] * np.ones((1, a.shape[1]))


made = []


def head():
    c = load('cabeca'); body = load('corpo_a')[..., 3] / 255
    region = body.copy(); region[345:] = 0
    cc = c[..., 3] / 255 * jaw(c)
    def bad(v):
        s, tx, ty = v; ys, xs = np.mgrid[290:560:4, 370:660:4]
        yb, xb = ys * s + ty, xs * s + tx
        return np.abs(nd.map_coordinates(body, [yb, xb], order=1) - cc[290:560:4, 370:660:4]).mean()
    r = min((op.minimize(bad, (k, 1150 - 629 * k, 105 - 313 * k), method='Nelder-Mead') for k in (.78, .82, .86, .9)), key=lambda r: r.fun)
    print('head on body: scale %.4f place %.1f,%.1f mismatch %.4f' % (*r.x, r.fun)); meta['cabeca'] = [round(float(x), 4) for x in r.x]
    m = m0 = jaw(c)
    save('cabeca_pele', np.clip(c[..., :3] / SKIN, 0, 1) * 255, soft(m, .6) * c[..., 3] / 255, HEAD)
    for n in ('curto', 'longo', 'rabo', 'cacheado', 'tranca', 'moicano'):
        p = load('cabelo_' + n); hi, lo = p[..., :3].max(-1), p[..., :3].min(-1)
        cand = (p[..., 3] > 60) & (hi - lo < 36)
        core = nd.binary_opening(cand & ((np.abs(p - c).max(-1) > 16)), iterations=2)
        m = core.copy()
        for _ in range(7): m = nd.binary_dilation(m) & cand
        m |= nd.binary_closing(m, iterations=1) & (p[..., 3] > 60)
        lab, k = nd.label(m); sizes = nd.sum(m, lab, range(1, k + 1)); m = np.isin(lab, [i + 1 for i, z in enumerate(sizes) if z > 90])
        rgb = np.repeat(np.clip(p[..., :3].mean(-1) / 206, 0, 1.2)[..., None], 3, 2) * 212
        a = soft(m, .6) * np.maximum(p[..., 3] / 255, 0); yy, xx = np.mgrid[0:1024, 0:1024]
        cut = {'longo': 560, 'rabo': 0, 'cacheado': 575, 'curto': 1024, 'moicano': 1024, 'tranca': 1024}[n]
        back = (yy > cut) if n != 'rabo' else (xx < 446) & (yy > 300)
        if n == 'rabo':  # the tail hangs from the back of the head
            back = xx < 446
        fa = np.where(nd.binary_dilation(~back, iterations=5), a, 0) if n != 'moicano' else a
        if n == 'rabo': fa = np.where(nd.binary_dilation(m0 & (yy < 500), iterations=3) | (xx > 446), a, 0)
        save(f'cabelo_{n}', rgb, fa, HEAD)
        if (a * back > .3).sum() > 400: save(f'cabelo_{n}_tras', rgb, np.where(nd.binary_dilation(back, iterations=14), a, 0), HEAD); made.append(f'cabelo_{n}_tras')


def grids():
    c = load('cabeca'); yy, xx = np.mgrid[0:1024, 0:1024]; inside = nd.binary_erosion(jaw(c), iterations=7)
    face = nd.binary_dilation(inside, iterations=9)
    which = set(sys.argv[2:]) or {'olhos', 'bocas', 'expressoes', 'adornos', 'racas'}
    if 'olhos' in which:
        for i, p in cells('olhos', c): feature(f'olhos_{i + 1}', p, c, inside & (yy > 400) & (yy < 535) & (xx > 430), brow=463)
    if 'bocas' in which:
        for i, p in cells('bocas', c):
            d = nd.binary_dilation(nd.binary_opening(np.abs(p[..., :3] - c[..., :3]).max(-1) * inside > 26), iterations=2); lab, n = nd.label(d); low = np.zeros_like(d)
            for k in range(1, n + 1):
                if nd.center_of_mass(lab == k)[0] > 550: low |= lab == k
            feature(f'nariz_{i + 1}', p, c, inside & ~nd.binary_dilation(low, iterations=3) & (yy > 420) & (xx > 480)); feature(f'boca_{i + 1}', p, c, inside & nd.binary_dilation(low, iterations=3))
    if 'expressoes' in which:
        for i, p in cells('expressoes', c):
            feature(f'exolhos_{i + 1}', p, c, inside & (yy > 400) & (yy < 537) & (xx > 430), brow=463); feature(f'exboca_{i + 1}', p, c, inside & (yy >= 537) & (xx > 470))
    if 'adornos' in which:
        for i, p in cells('adornos', c):
            d = np.abs(p[..., :3] - c[..., :3]).max(-1); d = np.where((c[..., 3] < 60) & (p[..., 3] > 60), 255, d) * (p[..., 3] / 255)
            keep = nd.binary_dilation(nd.binary_opening(d > 30, iterations=1), iterations=3); lab, n = nd.label(keep); z = nd.sum(keep, lab, range(1, n + 1)); keep = np.isin(lab, [k + 1 for k, v in enumerate(z) if v > 160])
            q = p[..., :3]; hi, lo = q.max(-1), q.min(-1); gold = (q[..., 0] - q[..., 2] > 70) & (q[..., 1] / np.maximum(q[..., 0], 1) > .6)
            box = [(yy > 450) & (yy < 700) & (xx > 434) & ((hi - lo < 34) | inside), (yy > 420) & (yy < 540), inside & (yy < 600), inside & (q[..., 2] > q[..., 0]),
                   ((yy > 365) & (yy < 440)) | ((xx < 455) & (yy > 520) & (yy < 592)), hi < 95][i]
            near = nd.binary_dilation(nd.binary_opening(keep & box & ((d > 60) | (i == 2)), iterations=2 if i in (0, 5) else 1), iterations=4)
            if i == 0: near = nd.binary_closing(nd.binary_opening(keep & box & (hi - lo < 30) & (yy < 690), iterations=2), iterations=4); near = nd.binary_dilation(near, iterations=4) & ((hi - lo < 34) | (hi < 90))
            if i == 4: near &= nd.binary_dilation(nd.binary_opening(gold & keep, iterations=1), iterations=6)
            if i == 5: near &= nd.binary_dilation(inside, iterations=5)
            keep = keep & near & (box if i in (3, 4) else True)
            a = step(d, 14, 40) * keep * p[..., 3] / 255
            rgb = p[..., :3]
            if i == 0: rgb = np.repeat(np.clip(p[..., :3].mean(-1) / 206, 0, 1.2)[..., None], 3, 2) * 212
            save(f'adorno_{i + 1}', rgb, a, HEAD)
    if 'racas' in which:
        for i, p in cells('racas', c):
            m = jaw(p) if i not in (3, 5) else jaw(p); sk = skinish(p)
            shade = np.clip(p[..., :3] / SKIN, 0, 1) * 255
            d = np.abs(p[..., :3] - c[..., :3]).max(-1); d = np.where(c[..., 3] < 60, 255, d)
            new = (d > 26) & (p[..., 3] > 60)
            color = new & ~nd.binary_opening(sk, iterations=2)
            if i == 3: color |= new & (xx < 480) & (yy < 640)
            color = nd.binary_dilation(nd.binary_opening(color, iterations=2), iterations=3) & (new | color)
            color &= (yy < 640) if i != 1 else (yy < 660)
            lab, n = nd.label(color); z = nd.sum(color, lab, range(1, n + 1)); color = np.isin(lab, [k + 1 for k, v in enumerate(z) if v > 220])
            if i == 5: color = nd.binary_fill_holes(nd.binary_closing(color, iterations=5)) & (p[..., 3] > 60)
            if i == 4: color &= ~nd.binary_opening(sk, iterations=1)
            save(f'raca_{i + 1}_pele', shade, soft(m | (sk & (yy < 500) & (p[..., 3] > 60)), .6) * p[..., 3] / 255, HEAD)
            save(f'raca_{i + 1}', p[..., :3], soft(color, .6) * p[..., 3] / 255, HEAD)
            if i == 0:  # the pointed ear goes over the hair
                ear = Image.new('L', (1024, 1024)); ImageDraw.Draw(ear).polygon(EAR, fill=1); ear = (np.asarray(ear) > 0) & (p[..., 3] > 60); save('raca_1_orelha', shade, soft(ear, .8) * p[..., 3] / 255, HEAD)


def weapons():
    want = {  # id: sheet, order from the left (row first), length on the body, part of the picture the hand holds, mirrored
        'espada': ('armas_1', 0, 800, .13), 'machado': ('armas_1', 1, 1050, .18), 'lanca': ('armas_1', 2, 1750, .42), 'cajado': ('armas_1', 3, 1450, .55),
        'arco': ('armas_2', 0, 1250, .5), 'besta': ('armas_2', 1, 760, .36), 'broquel': ('armas_2', 2, 480, .5), 'escudo': ('armas_2', 3, 760, .5), 'flecha': ('armas_2', 4, 640, .0),
        'espada_brasa': ('armas_3', 0, 930, .12), 'machado_gelo': ('armas_3', 1, 1180, .2), 'cajado_sol': ('armas_3', 2, 1520, .55), 'arco_lua': ('armas_3', 3, 1350, .5)}
    for sheet in ('armas_1', 'armas_2', 'armas_3'):
        p = load(sheet); lab, n = nd.label(nd.binary_dilation(p[..., 3] > 40, iterations=6))
        boxes = [(s, k + 1) for k, s in enumerate(nd.find_objects(lab)) if ((lab[s] == k + 1).sum() > 6000)]
        boxes.sort(key=lambda b: ((b[0][0].start > 1000) if sheet == 'armas_2' else 0, b[0][1].start))
        print(sheet, len(boxes), 'things')
        for w, (sh, i, length, hold) in want.items():
            if sh != sheet: continue
            s, k = boxes[i]; q = p[s].copy(); q[..., 3] *= lab[s] == k
            if w == 'arco_lua': q = q[:, ::-1]
            wide = w in ('besta', 'flecha'); f = length / (q.shape[1] if wide else q.shape[0])
            save('arma_' + w, q[..., :3], q[..., 3] / 255, None, f * BS); meta['armas'][w] = [round(q.shape[1] * f), round(q.shape[0] * f), hold]
    q = load('capa'); ys, xs = np.nonzero(q[..., 3] > 60); q = q[ys.min():ys.max() + 1, xs.min():xs.max() + 1]
    f = 1330 / q.shape[0]; save('capa', q[..., :3], q[..., 3] / 255, None, min(1, f * BS)); meta['capa'] = [round(q.shape[1] * f), 1330]


def effects():
    p = load('efeitos'); lab, n = nd.label(nd.binary_dilation(p[..., 3] > 40, iterations=14))
    boxes = sorted(((s, k + 1) for k, s in enumerate(nd.find_objects(lab)) if (lab[s] == k + 1).sum() > 20000), key=lambda b: (b[0][0].start > 850, b[0][1].start))
    for name, (s, k) in zip(('gelo', 'fogo', 'sol', 'lua'), boxes):
        q = p[s].copy(); q[..., 3] *= lab[s] == k; save('efeito_' + name, q[..., :3], q[..., 3] / 255, None, .7); print(name, q.shape)


jobs = {'efeitos': effects, 'corpos': bodies, 'cabeca': head, 'grades': grids, 'armas': weapons}
meta = {'armas': {}}
for j in ([sys.argv[1]] if len(sys.argv) > 1 else jobs):
    made.clear(); jobs[j]()
    json.dump({'meta': meta, 'feitas': made}, open(os.path.join(RAW, f"meta_{j}_{'_'.join(sys.argv[2:])}.json"), 'w'))
