"""Characters that are always the same person, painted whole in each outfit, with what covers the head, gloves and boots apart.

Run: python3 fixos.py guias     raw/molde/ → raw/guia-<who>-corpo.png and -pecas.png, eight poses on a sheet, and where each one is
     python3 fixos.py           paintings → pagina/fixos/<who>/
     python3 fixos.py exame     measures what fotografar.py exame-fixos photographed
"""
import json, os, sys
import numpy as np
from PIL import Image
Image.MAX_IMAGE_PIXELS = None
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); RAW = os.path.join(ROOT, 'raw'); M = os.path.join(RAW, 'molde')
WHO = ('feiticeira', 'cavaleiro'); CELL = (1360, 1530); GROUND = 1440; BACK = (238, 236, 230, 255)
mould = lambda q: json.load(open(os.path.join(M, f'molde-{q}.json')))
load = lambda n: Image.open(os.path.join(M, n + '.png')).convert('RGBA')


def guides(q):
    m = mould(q); sheet = {'cell': CELL, 'poses': {}}
    for i, n in enumerate(m['poses']):
        b = load(f'{q}-argila-{n}').getbbox(); c = load(f'{q}-pecas-{n}').getbbox(); mid = (min(b[0], c[0]) + max(b[2], c[2])) // 2; top = round(m['chao']) - GROUND; assert min(b[1], c[1]) > top and max(b[2], c[2]) - min(b[0], c[0]) < CELL[0] - 60, (q, n, 'does not fit its cell')
        sheet['poses'][n] = {'at': [i % 4, i // 4], 'left': mid - CELL[0] // 2, 'top': top}
    for what, of in (('corpo', 'argila'), ('pecas', 'pecas')):
        o = Image.new('RGBA', (CELL[0] * 4, CELL[1] * 2), BACK)
        for n, s in sheet['poses'].items(): c = Image.new('RGBA', CELL); c.paste(load(f'{q}-{of}-{n}'), (-s['left'], -s['top'])); o.alpha_composite(c, (s['at'][0] * CELL[0], s['at'][1] * CELL[1]))
        o.convert('RGB').save(os.path.join(RAW, f'guia-{q}-{what}.png'))
    json.dump(sheet, open(os.path.join(RAW, f'folha-{q}.json'), 'w'), indent=1)


if __name__ == '__main__' and 'guias' in sys.argv:
    for q in WHO: guides(q)
    load('feiticeira-cajado-deitado').convert('RGB').save(os.path.join(RAW, 'guia-cajado.png'))


# ---- cutting ----
from scipy import ndimage as nd
from concurrent.futures import ProcessPoolExecutor, ThreadPoolExecutor
import recortar as R
from PIL import ImageDraw
from scipy.spatial import ConvexHull
OUT = os.path.join(ROOT, 'pagina', 'fixos'); PPM = 440; INK = 62
STAFF = {'feiticeira'}; OVER = {'cavaleiro-a': ('luvas', 'botas'), 'cavaleiro-b': ('luvas', 'botas'), 'feiticeira-a': ('luvas',), 'feiticeira-b': ('luvas',)}  # pieces that go over the clothes; the others go under the skirt


def cell(q, sheet, name, i, n):
    s = sheet['poses'][n]; w, h = CELL; one = os.path.join(RAW, f'{name}-{n}.png')
    if os.path.exists(one): return np.asarray(Image.open(one).convert('RGBA').resize((1530, 1530), Image.LANCZOS).crop((85, 0, 85 + w, h)))
    return np.asarray(Image.open(os.path.join(RAW, name + '.png')).convert('RGBA').resize((w * 4, h * 2), Image.LANCZOS).crop((i % 4 * w, i // 4 * h, i % 4 * w + w, i // 4 * h + h)))


def placed(a, s, m, K, W, H):
    """A cell of a sheet, on the whole view of the mould and at the size of the game."""
    lab, c = nd.label(a[..., 3] > 40); size = np.bincount(lab.ravel()); size[0] = 0; a = a.copy(); a[..., 3] *= (size > 160)[lab] | (lab == 0); big = np.zeros((m['H'], m['W'], 4), np.float32); y0, x0 = max(0, s['top']), max(0, s['left']); h, w = min(m['H'], s['top'] + a.shape[0]) - y0, min(m['W'], s['left'] + a.shape[1]) - x0
    big[y0:y0 + h, x0:x0 + w] = a[y0 - s['top']:y0 - s['top'] + h, x0 - s['left']:x0 - s['left'] + w]; return R.small(big, W, H)


def owners(o, kinds):
    """Every point belongs to a kind of thing (skin, wraps, cloth...); a dark line, to the nearest color beside it."""
    lum = o[..., :3].astype(np.float32) @ np.array([.3, .59, .11], np.float32); full = o[..., 3] > 128; ink = full & (lum < INK); who = np.zeros(full.shape, np.uint8); rest = full & ~ink
    for k, where in enumerate(kinds, 1): who[rest & where & (who == 0)] = k
    who[rest & (who == 0)] = len(kinds) + 1; d, j = nd.distance_transform_edt(~rest, return_indices=True); near = who[tuple(j)]; who = np.where(ink & (d < 7), near, who); return who, ink


def clean(mask, least):
    lab, k = nd.label(mask); size = np.bincount(lab.ravel()); size[0] = 0; return (size > least)[lab]


def pose(job):
    q, i, n = job; m = mould(q); sheet = json.load(open(os.path.join(RAW, f'folha-{q}.json'))); s = sheet['poses'][n]; K = PPM / m['ppm']; W, H = round(m['W'] * K), round(m['H'] * K)
    at = lambda k: np.asarray(load(f'{q}-{k}-{n}-longe').resize((W, H))); on = lambda k: at(k)[..., 3] > 128
    def far(k):
        d = np.asarray(load(f'{q}-{k}-{n}-longe')).astype(np.float32); ok = nd.binary_erosion(d[..., 3] > 250, iterations=2); z = d[..., 0] + d[..., 1] / 255; j = nd.distance_transform_edt(~ok, return_distances=False, return_indices=True); return np.asarray(Image.fromarray(nd.median_filter(z[tuple(j)][::2, ::2], 5).astype(np.float32), 'F').resize((W, H), Image.BILINEAR))
    grow = lambda x, k: nd.binary_dilation(x, iterations=k); hands, legs, arms, helm, glove, boot = on('maos'), on('pernas'), on('bracos'), on('elmo'), on('luvas'), on('botas'); out = {}
    # The loose pieces, each by itself: a point goes to the piece of the mould it is nearest to.
    p = placed(R.unpink(cell(q, sheet, f'{q}-pecas', i, n)), s, m, K, W, H); d = np.stack([nd.distance_transform_edt(~x) for x in (helm, glove, boot)]); who = d.argmin(0); solid = p[..., 3] > 0
    for k, name in enumerate(('elmo', 'luvas', 'botas')): a = p.copy(); a[~(solid & (who == k) & (d.min(0) < (90 if name == 'elmo' else 34)))] = 0; a[~grow(clean(a[..., 3] > 120, 40), 3)] = 0; have = a[..., 3] > 150; gap = nd.binary_fill_holes(have) & ~have; gap &= ~clean(gap, 150); j = nd.distance_transform_edt(~nd.binary_erosion(have), return_distances=False, return_indices=True); a[gap] = a[tuple(j)][gap]; out[name] = a
    # A glove cut by an arm in front of it has no line there: it gets one.
    a = out['luvas']; full = a[..., 3] > 128; rim = full & ~nd.binary_erosion(full, iterations=2) & (a[..., :3].max(2) > 90); cutoff = grow(clean(rim, 26), 1) & full; a[cutoff & ~nd.binary_erosion(full, iterations=2), :3] = (26, 19, 20)
    body, z_helm = far('corpo'), far('elmo'); fist = {}
    for t in 'ab':
        if not os.path.exists(os.path.join(RAW, f'{q}-{t}.png')): continue
        o = placed(cell(q, sheet, f'{q}-{t}', i, n).astype(np.float32), s, m, K, W, H); out[t] = o; r, g, b = (o[..., c].astype(int) for c in range(3)); hi, lo = o[..., :3].max(2).astype(int), o[..., :3].min(2).astype(int); full = o[..., 3] > 128
        skin = clean(nd.binary_closing(R.skin(o, grow(hands, 12 if q in STAFF else 5)), iterations=2) & full, 60); wraps = clean((r > 125) & (r - b > 12) & (r - b < 78) & (r - g < 34) & (g > b) & grow(legs, 16) & ~grow(arms, 4), 60); dark = (hi - lo < 34) & (hi < 125)
        kind, ink = owners(o, [skin, wraps, dark & (grow(legs, 40) | grow(hands, 46))]); cloth = kind == 4; from_cloth = nd.distance_transform_edt(~(cloth & ~ink))
        bare = kind == 1; feet = kind == 2; keep = from_cloth > 2.6; over = OVER.get(f'{q}-{t}', ())
        # What a piece doesn't cover. Of a leg only slivers go: a wide part is a gap in the piece, and there the leg has to show. Of a hand, everything.
        # Against the scene it is taken away; over the clothes it takes the color of what is around it.
        thin = lambda x, k: x & ~nd.binary_opening(x, structure=np.hypot(*np.ogrid[-k:k + 1, -k:k + 1]) <= k + .3); free = {k: out[k][..., 3] < 200 for k in ('luvas', 'botas')}; left = {'luvas': (grow(bare, 1) | (ink & grow(bare, 4))) & free['luvas'] & grow(hands, 12), 'botas': thin(grow(feet, 1) & keep & free['botas'], 4)}; scene = grow(o[..., 3] < 30, 4); rub, patch = {}, np.zeros_like(o)
        for k, x in left.items(): x &= ~nd.binary_fill_holes(out[k][..., 3] > 60) | (out[k][..., 3] > 60); rub[k] = np.where(x, np.where(scene, 255, 128), 0); good = full & ~ink & ~grow(x, 1) & (kind != (1 if k == 'luvas' else 2)); j = nd.distance_transform_edt(~good, return_distances=False, return_indices=True); patch[x] = o[tuple(j)][x]
        out[t + '-remendo'] = patch
        # Under the sleeve and under the skirt: the piece shows only where there is no cloth, except the fist itself.
        hide = {'luvas': cloth & ~grow(hands, 7) if 'luvas' not in over else np.zeros_like(cloth), 'botas': cloth & grow(legs, 60) if 'botas' not in over else np.zeros_like(cloth)}
        # Hair that would stick out above what is worn: in each column, whatever is over its lower edge and outside it.
        h = out['elmo'][..., 3] > 100; low = np.where(h.any(0), H - 1 - h[::-1].argmax(0), -1); ys, xs = np.where(h); hull = Image.new('L', (W, H)); pts = np.stack([xs, ys], 1); ImageDraw.Draw(hull).polygon([tuple(map(int, pts[v])) for v in ConvexHull(pts).vertices], fill=255)
        under = nd.binary_fill_holes(h) if q in STAFF else np.asarray(hull) > 0; over_edge = ~h & ((np.arange(H)[:, None] < low[None]) | (low[None] < 0)); sky, k = nd.label(over_edge); sky = np.isin(sky, np.unique(sky[0][sky[0] > 0]))  # what is joined to the sky, and not the hollow under a brim
        rub['elmo'] = sky & (low[None] >= 0) & ~under & ~grow(arms, 9)
        if q not in STAFF: hair, _ = owners(o, [(r - b > 3) & (hi < 128) & (hi - lo < 42)]); cols = np.where(under.any(0))[0]; rub['elmo'] |= grow((hair == 1) & grow(under, 34) & (np.arange(W) < cols.min() + 12) & (np.arange(H)[:, None] < np.where(under.any(1))[0].max() - 34), 1) & ~under & ~grow(arms, 9)  # he looks to the right: his hair sticks out on the left
        lab, k = nd.label(((o[..., 3] > 30) & ~rub['elmo']) | h); size = np.bincount(lab.ravel()); size[0] = 999; rub['elmo'] |= grow((size < 120)[lab], 1)
        if q not in STAFF:  # a scale of stone half under the brow band looks like a chip that came off
            face = full & under & (o[..., 3] > 200); stone = clean(nd.binary_opening(face & (hi - lo < 26) & (hi > 118) & (hi < 215) & on('cabeca')), 24); stone &= ~grow((hi > 215) & face, 5); near = grow(stone, 5) & face & ((hi - lo < 60) | (hi < 150)); near = nd.binary_closing(near, iterations=2) & face; good = face & grow(near, 12) & ~grow(near, 2) & (r - b > 40) & (hi > 190); patch[near] = np.median(o[good], 0) if good.any() else o[near]; rub['elmo'] = np.where(rub['elmo'], 255, np.where(near, 128, 0))
        else: rub['elmo'] = np.where(rub['elmo'], 255, 0)
        hide = {k: clean(nd.median_filter(x.astype(np.uint8), 7) > 0, 30) for k, x in hide.items()}
        hide['elmo'] = grow(arms, 3) & full & (body > z_helm + 2) & ~on('cabeca')
        if q in STAFF: behind = full & (z_helm < body - 3) & grow(on('cabeca'), 12) & helm; hide['elmo'] = hide['elmo'] | (nd.median_filter(behind.astype(np.uint8), 5) > 0)
        fist[t] = R.fists(o, n, W, H) if q not in STAFF else nd.binary_fill_holes(bare | (ink & grow(bare, 3)))
        order = ('luvas', 'botas', 'elmo'); out[t + '-tira'] = np.dstack([rub[k] for k in order]).astype(np.uint8); out[t + '-cobre'] = np.dstack([hide[k] * 255 for k in order]).astype(np.uint8)
    # What is held.
    if q in STAFF:
        a = np.asarray(Image.open(os.path.join(RAW, 'cajado.png')).convert('RGBA').resize((2752, 1536), Image.LANCZOS)).astype(np.float32); mm = 2752 / 1.8; foot, tip = (np.array(m['points'][n][k], float) for k in ('Pe', 'Ponta')); 
        if n in ('pronto', 'arma', 'golpe', 'fim', 'defende'):
            lab, k = nd.label(clean(nd.binary_closing(R.skin(out['a'], grow(hands, 10)), iterations=2), 60)); mids = [np.array(c[::-1]) / K for c in nd.center_of_mass(lab > 0, lab, range(1, k + 1))]; near = lambda s: min(mids, key=lambda c: np.hypot(*(c - np.array(m['points'][n][s][:2])))); a_, b_ = near('RightHand'), near('LeftHand'); D = (tip - foot) / np.linalg.norm(tip - foot); new = b_ - a_; new = new / np.linalg.norm(new) * np.sign(new @ D); turn = np.degrees(np.arccos(np.clip(new @ D, -1, 1)))
            if turn < 14: L = np.linalg.norm(tip - foot); s_ = (a_ - foot) @ D; foot = a_ - new * s_; tip = foot + new * L
        u = (tip - foot) / 1.62; across = np.array([-u[1], u[0]]) / np.linalg.norm(u) * m['ppm'] * 1.02
        # From a point of the view (at twice the size of the game) back to the painting.
        A = np.array([[u[0], across[0]], [u[1], across[1]]]) * K * 2; inv = np.linalg.inv(A) * mm; f = foot * K * 2; c = np.array([(0.9 - 0.81) * mm, 768]) - inv @ f; al = a[..., 3:] / 255; pre = np.dstack([a[..., :3] * al, a[..., 3]]); ch = [np.asarray(Image.fromarray(nd.gaussian_filter(pre[..., k], .8), 'F').transform((W * 2, H * 2), Image.AFFINE, (inv[0, 0], inv[0, 1], c[0], inv[1, 0], inv[1, 1], c[1]), Image.BICUBIC)) for k in range(4)]; al = np.clip(ch[3], 0, 255); big = np.dstack([np.clip(np.stack(ch[:3], 2) / np.maximum(al / 255, 1e-3)[..., None], 0, 255), al]); out['cajado'] = R.small(big, W, H); z = {'cajado': far('cajado')}
    else:
        z = {}
        for k in ('escudo', 'espada'): _, _, o, _, zz = R.piece((k, i, n)); out[k] = o; z[k] = np.asarray(Image.fromarray(zz, 'F').resize((W, H), Image.BILINEAR))
    path = os.path.join(M, f'correia-{n}-longe.png')
    if 'escudo' in z and n in R.INSIDE and os.path.exists(path):  # the strap over this arm, thicker than the one it was measured on
        c = np.asarray(Image.open(path).convert('RGBA').resize((W, H), Image.NEAREST)).astype(np.float32); thin_arm = np.asarray(Image.open(os.path.join(M, f'tunica-f-{n}-longe.png')).convert('RGBA').resize((W, H), Image.NEAREST)).astype(np.float32); seed = nd.binary_opening((c[..., 3] > 250) & (thin_arm[..., 3] > 250) & (c[..., 0] > thin_arm[..., 0]) & (body < c[..., 0] + 30), iterations=1); 
        if seed.any():  # its inner side has no line of its own once the arm covers the rest: it gets one
            strip = nd.median_filter(R.band(out['escudo'], seed).astype(np.uint8), 7) > 0; z['escudo'] = np.where(strip, np.maximum(z['escudo'], body + 8), np.where(grow(strip, 6) & (c[..., 3] > 250), np.minimum(z['escudo'], body - 2), z['escudo'])); rim = strip & ~nd.binary_erosion(strip, iterations=1) & (out['escudo'][..., 3] > 120); out['escudo'] = out['escudo'].copy(); out['escudo'][rim, :3] = (26, 19, 20)
    ks = list(z); out['longe'] = np.dstack([body, z[ks[0]], z[ks[-1]]]).clip(0, 255).round().astype(np.uint8); g = out['luvas'][..., 3] > 100; first = next(iter(fist.values())); g &= grow(hands, 30) if q in STAFF else grow(first & grow(hands, 5), 4); out['mao'] = np.dstack([first * 255, fist.get('b', first) * 255, nd.binary_fill_holes(g) * 255]).astype(np.uint8); return n, out


def cut(q):
    m = mould(q); K = PPM / m['ppm']
    with ProcessPoolExecutor(8) as ex: got = dict(ex.map(pose, [(q, i, n) for i, n in enumerate(m['poses'])]))
    box, place, x, y, tall, WIDE = {}, {}, 0, 0, 0, 3200
    for n, o in got.items(): a = np.max([v[..., 3] for v in o.values() if v.shape[2] == 4], 0) > 0; ys, xs = np.where(a.any(1))[0], np.where(a.any(0))[0]; x0, y0 = int(xs[0]) - 2, int(ys[0]) - 2; box[n] = [x0, y0, int(xs[-1]) - x0 + 4, int(ys[-1]) - y0 + 4]
    for n in sorted(box, key=lambda n: -box[n][3]):
        w, h = box[n][2:]
        if x + w > WIDE: x, y, tall = 0, y + tall, 0
        place[n] = [x, y]; x += w; tall = max(tall, h)
    H = y + tall; d = os.path.join(OUT, q); os.makedirs(d, exist_ok=True); keys = list(next(iter(got.values())))
    def write(k):
        c = got[m['poses'][0]][k].shape[2]; s = np.zeros((H, WIDE, c), np.uint8)
        for n, o in got.items(): (X, Y), (a, b, w, h) = place[n], box[n]; v = o[k][max(0, b):b + h, max(0, a):a + w]; s[Y:Y + v.shape[0], X:X + v.shape[1]] = v
        Image.fromarray(s).save(os.path.join(d, k + '.webp'), **({'quality': 91, 'alpha_quality': 95, 'method': 5} if c == 4 else {'lossless': True, 'method': 5}))
    with ThreadPoolExecutor(8) as ex: list(ex.map(write, keys))
    poses = {}
    for n in got: p = {k: v[0] * K for k, v in m['points'][n].items()}; feet = (p['LeftFoot'] + p['LeftToeBase'] + p['RightFoot'] + p['RightToeBase']) / 4 if n != 'apanha' else (p['RightFoot'] + p['RightToeBase']) / 2; a, b, w, h = box[n]; poses[n] = [*place[n], w, h, round(feet - a), round(m['chao'] * K - b - h)]
    json.dump({'w': WIDE, 'h': int(H), 'tall': json.load(open(os.path.join(ROOT, 'pagina', 'pecas', 'folha.json')))['tall'], 'pecas': keys, 'poses': {k: [int(v) for v in p] for k, p in poses.items()}}, open(os.path.join(d, 'folha.json'), 'w')); print(q, WIDE, H, *(f'{k} {os.path.getsize(os.path.join(d, k + ".webp")) // 1024}KB' for k in keys))


REL = os.path.join(ROOT, 'relatorio', 'fixos')


def examine(name):
    """What is wrong in one combination: pink left, holes, loose points, bare skin under a glove, a fist that isn't where the mould has it."""
    q = name.split('-')[0]; f = json.load(open(os.path.join(OUT, q, 'folha.json'))); m = mould(q); K = PPM / m['ppm']; a = np.asarray(Image.open(os.path.join(REL, name + '.png')).convert('RGBA')).astype(int); base = np.asarray(Image.open(os.path.join(OUT, q, name.split('-')[1] + '.webp')).convert('RGBA')); worst = {}
    for n, (x, y, w, h, ax, up) in f['poses'].items():
        c = a[y:y + h, x:x + w]; r, g, b, al = (c[..., k] for k in range(4)); solid = al > 200; p = m['points'][n]; feet = sum(p[k][0] for k in (('RightFoot', 'RightToeBase') if n == 'apanha' else ('LeftFoot', 'LeftToeBase', 'RightFoot', 'RightToeBase'))) / (2 if n == 'apanha' else 4) * K; X, Y = round(feet) - ax, round(m['chao'] * K - up - h)
        def on(k): v = np.asarray(load(f'{q}-{k}-{n}-longe').resize((round(m['W'] * K), round(m['H'] * K))))[..., 3] > 128; o = np.zeros_like(solid); v = v[max(0, Y):Y + h, max(0, X):X + w]; o[:v.shape[0], :v.shape[1]] = v; return o
        deep = nd.binary_erosion(on('corpo'), iterations=8); inside, k = nd.label(nd.binary_fill_holes(solid) & ~solid); hole = sum(int((inside == i + 1).sum()) for i in range(k) if deep[inside == i + 1].mean() > .6); lab, k = nd.label(al > 30); size = np.bincount(lab.ravel())[1:]; hands = on('maos')
        there = base[y:y + h, x:x + w, 3] > 128; lh, k = nd.label(hands); miss = max([(~there)[lh == i + 1].mean() for i in range(k) if (lh == i + 1).sum() > 150] or [0])
        got = {'rosa': int(((al > 120) & (np.minimum(r, b) - g > 70)).sum()), 'furo': hole, 'solto': int(sum(s for s in size if 6 < s < 700)), 'mao': round(float(miss) * 100)}
        if 'tudo' in name or 'luvas' in name: got['pele'] = int((R.skin(c.astype(np.uint8), nd.binary_dilation(hands, iterations=6)) & solid).sum())
        for k, v in got.items():
            if v > worst.get(k, (-1,))[0]: worst[k] = (v, n)
    return name, worst


if __name__ == '__main__' and 'exame' in sys.argv:
    with ProcessPoolExecutor(8) as ex:
        for name, w in ex.map(examine, sorted(x[:-4] for x in os.listdir(REL) if x.endswith('.png'))): print(f'{name:22}', *(f'{k} {v} ({n})' if v else f'{k} 0' for k, (v, n) in w.items()))
if __name__ == '__main__' and not {'guias', 'exame'} & set(sys.argv):
    for q in [a for a in sys.argv[1:] if a in WHO] or WHO: cut(q)
