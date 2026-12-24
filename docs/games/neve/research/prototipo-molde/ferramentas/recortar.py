"""Cuts the painted sheets into pieces the page can put on top of each other.

Every piece goes to pagina/pecas/<piece>.webp with the same layout, so that a character is one sheet over another. Next to it,
<piece>-longe.webp says how far from us each point is, read from the 3D mould and stretched past its outline: that is what
decides, point by point, whether the fingers are in front of the hilt or the shield in front of the face.
Run: python3 recortar.py
"""
import json, os, shutil, tempfile
import numpy as np
from PIL import Image
from scipy import ndimage as nd
from concurrent.futures import ProcessPoolExecutor, ThreadPoolExecutor
Image.MAX_IMAGE_PIXELS = None
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); RAW = os.path.join(ROOT, 'raw'); M = os.path.join(RAW, 'molde'); OUT = os.path.join(ROOT, 'pagina', 'pecas')
m = json.load(open(os.path.join(M, 'molde.json'))); assert all(0 < y < m['H'] for p in m['points'].values() for _, y, *_ in p.values()), 'a point of the mould is out of its picture'; f = json.load(open(os.path.join(RAW, 'folha.json'))); POSES = m['poses']; PPM = 440; K = PPM / m['ppm']
# Outfits, and the body in clay each one was painted over. Faces, and what tells straw brows from the skin: how vivid, how green.
BODY = {'tunica': 'tunica', 'manto': 'tunica', 'cavaleiro': 'tunica', 'tunica-f': 'tunica-f', 'manto-f': 'tunica-f', 'cavaleiro-f': 'tunica-f'}; FACE = {'cabeca': (.37, .775), 'moca': (.35, .8), 'velho': (.275, .845)}
# Hairs, and whose depth they have: those painted straight on the bald head are as far as the head is.
HAIR = {'curto': 'curto', 'rabo': 'rabo', 'cacheado': 'cabeca', 'solto': 'cabeca'}; HEAD = (*FACE, *HAIR); DEPTH = {**BODY, **HAIR, **{k: 'cabeca' for k in FACE}}; THING = ('espada', 'escudo'); EDGE = 70
INSIDE = ('golpe', 'gesto')  # where the shield is seen from the inside
BEHIND = ('vence',)  # where the blade rests on the shoulder, behind the neck
GUARD = .098  # from the middle of the fist to the crossguard, in meters
NEAR = ('pronto', 'defende', 'apanha')  # where the whole sword is on our side, pommel too


def unpink(a):
    """Takes the flat pink out, and what of it got into the line around."""
    a = a.astype(np.float32); m = np.clip((np.minimum(a[..., 0], a[..., 2]) - a[..., 1] - 26) / 200, 0, 1); m[m > .9] = 1; m[(a[..., 0] > 190) & (a[..., 2] - a[..., 1] > 5) & (a[..., 0] - a[..., 1] > 36)] = 1  # skin has more green than blue: a rosy one is the mask, washed out
    rgb = (a[..., :3] - m[..., None] * np.array([255, 0, 255], np.float32)) / np.maximum(1 - m, .1)[..., None]; near = nd.binary_dilation(m > .5, iterations=4) & (m < 1)
    over = np.clip(np.minimum(rgb[..., 0], rgb[..., 2]) - rgb[..., 1] - 12, 0, None) * near; rgb[..., 0] -= over; rgb[..., 2] -= over
    return np.dstack([np.clip(rgb, 0, 255), a[..., 3] * (1 - m)])


def hemmed(a, raw):
    """The edge of clothes against the head: without teeth, and with the line an artist would close it with."""
    pink = (np.minimum(raw[..., 0], raw[..., 2]).astype(int) - raw[..., 1] > 120) & (raw[..., 3] > 128); lab, k = nd.label(pink); size = np.bincount(lab.ravel()); size[0] = 0; pink = lab == size.argmax(); calm = nd.gaussian_filter(pink.astype(np.float32), 5) > .5; a = a.copy()
    a[nd.binary_dilation(pink, iterations=70) & (a[..., 0] > 205) & (a[..., 2] > 135) & (a[..., 0] - a[..., 1] > 40), 3] = 0  # a throat painted with the clothes: the head has its own
    cloth = (a[..., 3] > 200) & ~pink; near = nd.binary_dilation(pink, iterations=16); grow = near & pink & ~calm & nd.binary_dilation(cloth, iterations=14); j = nd.distance_transform_edt(~cloth, return_distances=False, return_indices=True); a[grow] = a[tuple(j)][grow]; a[calm] = 0
    ring = near & ~calm & ~nd.binary_erosion(cloth | grow | calm, iterations=1) & (a[..., 3] < 200); a[ring & ~nd.binary_dilation(cloth, iterations=2)] = 0; d = nd.distance_transform_edt(~calm); line = np.clip(4.6 - d, 0, 1) * (~calm) * (a[..., 3] > 0); a[(d < 5) & (a[..., 3] < 120)] = 0; a[..., 3] = np.where(line > 0, np.maximum(a[..., 3], 255 * line), a[..., 3]); line = line[..., None]; a[..., :3] = a[..., :3] * (1 - line) + np.array([26, 19, 20], np.float32) * line; return a


def small(a, w, h):
    """Shrinks a picture without dark or pink edges: the color counts as much as it is seen."""
    al = a[..., 3:] / 255; p = np.dstack([a[..., :3] * al, a[..., 3:]]); q = np.dstack([np.asarray(Image.fromarray(p[..., i].astype(np.float32), 'F').resize((w, h), Image.LANCZOS)) for i in range(4)]); al = np.clip(q[..., 3:], 0, 255); rgb = q[..., :3] / np.maximum(al / 255, 1e-3)
    al[al < 3] = 0; return np.dstack([np.clip(rgb, 0, 255) * (al > 0), al]).round().astype(np.uint8)


def thicker(a):
    """Heads are painted twice as large as bodies: their lines come out thinner when they shrink. Inside, a line grows a little; the outline grows more."""
    ball = lambda r: (lambda y, x: x * x + y * y <= r * r + .5)(*np.ogrid[-r:r + 1, -r:r + 1]); INK = np.array([26, 19, 20], np.float32); al = a[..., 3]; rgb = a[..., :3].copy(); lum = rgb @ np.array([.3, .59, .11], np.float32); lum[al < 128] = 255
    rim = nd.binary_dilation(al < 128, iterations=7)
    for r, where, much in ((1, ~rim, .6), (2, rim, 1)): low = nd.grey_erosion(lum, footprint=ball(r)); ink = (np.clip((lum - low) / 60, 0, 1) * np.clip((75 - low) / 35, 0, 1) * where * much)[..., None]; rgb = rgb * (1 - ink) + INK * ink
    edge = nd.binary_dilation(lum < 70, structure=ball(2)) & (al < 128); rgb[edge] = INK; return np.dstack([rgb, np.where(edge, np.maximum(al, nd.grey_dilation(al, footprint=ball(2))), al)])


def skin(a, near=None, blue=.5):
    """Where there is skin in a painting, lit or in the shade: not the lines, the teeth, the mouth or leather."""
    r, g, b, al = (a[..., k].astype(int) for k in range(4)); s = (al > 150) & (r > 105) & (r - g > 14) & (g > b - 4) & (r - b > 26) & (r - b < 128) & (g > r * .58) & (g - b < 52) & (b > r * blue); return s if near is None else s & near


def sheet_of(name, i, n):
    fixed = os.path.join(RAW, f'{name}-{n}.png'); body = name in BODY; w, h = f['cell'] if body else (m['perto']['w'], m['perto']['h'])
    if os.path.exists(fixed): q = Image.open(fixed).convert('RGBA').resize((1530, 1530), Image.LANCZOS); return np.asarray(q.crop((85, 0, 85 + w, h)))
    e = 0 if body else EDGE; return np.asarray(Image.open(os.path.join(RAW, name + '.png')).convert('RGBA').resize((w * 4, h * 2), Image.LANCZOS).crop((i % 4 * w - e, i // 4 * h, i % 4 * w + w + e, i // 4 * h + h)))


def fists(o, n, W, H):
    """The fists that hold something, whole, with their lines, as they were painted: the hilt and the handle go behind them."""
    g = Image.open(os.path.join(M, f'maos-{n}-longe.png')).getchannel('A'); hands = np.asarray(g.resize((W, H))) > 128; lab, k = nd.label(nd.binary_dilation(hands, iterations=2)); out = np.zeros((H, W), bool)
    for side in ('RightHand', *(('LeftHand',) if n in INSIDE else ())):
        x, y = (v * K for v in m['points'][n][side][:2]); at = np.argwhere(lab); own = lab == lab[tuple(at[np.abs(at - (y, x)).sum(1).argmin()])]; near = nd.binary_dilation(own, iterations=12); s = nd.binary_closing(skin(o, near), iterations=4) & near; l2, k2 = nd.label(s); size = np.bincount(l2.ravel()); size[0] = 0
        if k2 and size.max() > own.sum() * .4: out |= nd.binary_fill_holes(nd.binary_dilation(l2 == size.argmax(), iterations=2))
        else: out |= own
    hx, hy = m['points'][n]['RightHand'][:2]; tx, ty = m['points'][n]['Tip']; Y, X = np.mgrid[0:H, 0:W] / K; along = ((X - hx) * (tx - hx) + (Y - hy) * (ty - hy)) / np.hypot(tx - hx, ty - hy) / m['ppm']
    return out & ~((along > GUARD) & (np.hypot(X - hx, Y - hy) < .25 * m['ppm']))  # a big fist stops at the crossguard


def band(o, seed):
    """The near side of the strap as it was painted, whole, up to its own dark lines."""
    lum = o[..., :3].astype(np.float32) @ np.array([.3, .59, .11], np.float32); lab, k = nd.label((o[..., 3] > 170) & (lum > 52)); hit = np.bincount(lab.ravel(), seed.ravel()); hit[0] = 0; own = lab == hit.argmax()
    if own.sum() > seed.sum() * 3: own &= nd.binary_dilation(seed, iterations=6)  # its line is open somewhere: not the whole board
    j = nd.distance_transform_edt(lab == 0, return_distances=False, return_indices=True); mine = own[tuple(j)]  # a line belongs to the color it is nearest to: not the rim's
    return nd.binary_dilation(own, iterations=3) & mine & (o[..., 3] > 40)


def wisps(n, o, W, H):
    """Hair without the lines of the face, the jaw and the neck that were traced with it: along the edge of the head, a lock has a body, a line hasn't."""
    own = np.asarray(Image.open(os.path.join(M, f'cabeca-{n}-longe.png')).getchannel('A').resize((W, H))) > 128; edge = nd.binary_dilation(own, iterations=6) & ~nd.binary_erosion(own, iterations=6)
    solid = o[..., 3] > 110; body = nd.binary_opening(solid, structure=np.hypot(*np.ogrid[-2:3, -2:3]) < 2.4); o = o.copy(); o[edge & ~nd.binary_dilation(body, iterations=4)] = 0
    lab, k = nd.label(o[..., 3] > 40); size = np.bincount(lab.ravel()); size[0] = 99; o[(size < 60)[lab]] = 0; return o


def napes(got):
    """Between the back of the neck and the collar a chink of the scene was left: it is filled with the shadow that is there."""
    by = {(x, n): o for x, n, o, *_ in got}
    for n in POSES:
        neck = np.logical_and.reduce([by[k, n][..., 3] > 200 for k in FACE]); ys, xs = np.where(neck); zone = np.zeros_like(neck); zone[(ys.min() + ys.max()) // 2:ys.max(), :int(xs[ys > ys.max() - 60].mean())] = True
        for b in BODY:  # everybody looks to the right: the collar is on the left of the chink, the neck on its right
            o = by[b, n]; cloth = o[..., 3] > 120; seen = neck & ~cloth; right, left = np.full(cloth.shape, 99), np.full(cloth.shape, 99)
            for k in range(17, 0, -1): right[:, :-k][seen[:, k:]] = k; left[:, k:][cloth[:, :-k]] = k
            lab, k = nd.label(zone & ~neck & ~cloth & (right + left < 19))  # wider than that, it is no chink; size = np.bincount(lab.ravel()); size[0] = 0; tall = [False, *(s[0].stop - s[0].start > 1.3 * (s[1].stop - s[1].start) for s in nd.find_objects(lab))]; o[nd.binary_dilation(((size > 5) & tall)[lab], iterations=2) & ~cloth] = [44, 30, 30, 255]


def piece(job):
    """One piece in one pose, on the whole view of the mould."""
    name, i, n = job; W, H = round(m['W'] * K), round(m['H'] * K); o = np.zeros((H, W, 4), np.uint8)
    if name in THING:
        q = json.load(open(os.path.join(RAW, 'armas.json')))[f'{name}-{n}']; x, y, w, h = q['cell']; s = q['scale']; a = np.asarray(Image.open(os.path.join(RAW, q.get('file', 'armas') + '.png')).convert('RGBA').crop((x, y, x + w, y + h))).astype(np.float32)
        lab, c = nd.label(a[..., 3] > 40); size = np.bincount(lab.ravel()); size[0] = 0; a[..., 3] *= (lab == size.argmax()) | (lab == 0)
        big = np.zeros((round(m['H'] * s), round(m['W'] * s), 4), np.float32); X, Y = round(q['from'][0] * s - (q['at'][0] - x)), round(q['from'][1] * s - (q['at'][1] - y)); y0, x0 = max(0, Y), max(0, X); y1, x1 = min(big.shape[0], Y + h), min(big.shape[1], X + w); big[y0:y1, x0:x1] = a[y0 - Y:y1 - Y, x0 - X:x1 - X]; o = small(big, W, H)
    else:
        raw = sheet_of(name, i, n); a = unpink(raw)
        if name in BODY: a = hemmed(a, raw)
        if name in tones(): g, o_ = tones()[name]; same = ~skin(a); a[..., :3] = np.where(same[..., None], np.clip(a[..., :3] * np.array(g, np.float32) + np.array(o_, np.float32), 0, 255), a[..., :3])
        if name in HEAD: a = thicker(a)
        if name in BODY: s = f['poses'][n]; k, left, top = K, s['left'] * K, s['top'] * K
        else: x, y = m['heads'][n]; k = PPM / m['perto']['ppm']; left, top = x * K - (m['perto']['w'] * .56 + EDGE) * k, y * K - m['perto']['h'] * k / 2
        # A neighbor's sleeve can cross into the cell: only what is joined to the figure stays.
        lab, c = nd.label(a[..., 3] > 40); size = np.bincount(lab.ravel()); size[0] = 0; a[..., 3] *= (size > size.max() * (.004 if name in BODY else .3))[lab] | (lab == 0)
        big = np.zeros((round(H / k) + 8, round(W / k) + 8, 4), np.float32); X, Y = round(left / k), round(top / k); h, w = a.shape[:2]; y0, x0 = max(0, Y), max(0, X); y1, x1 = min(big.shape[0], Y + h), min(big.shape[1], X + w); big[y0:y1, x0:x1] = a[y0 - Y:y1 - Y, x0 - X:x1 - X]
        big = big[:round(H / k), :round(W / k)]; o = small(big, W, H)
    d = np.asarray(Image.open(os.path.join(M, f'{DEPTH.get(name, name)}-{n}-longe.png')).convert('RGBA')).astype(np.float32); on = d[..., 3] > 250; on &= nd.binary_erosion(on, iterations=2) | ~nd.binary_dilation(nd.binary_erosion(on, iterations=2), iterations=4)
    z = d[..., 0] + d[..., 1] / 255; j = nd.distance_transform_edt(~on, return_distances=False, return_indices=True); z = nd.median_filter(z[tuple(j)][::2, ::2], 7)
    if name == 'espada': # the blade passes over whatever it crosses, except where it rests on the shoulder; the pommel stays under the arm
        hx, hy = m['points'][n]['RightHand'][:2]; tx, ty = m['points'][n]['Tip']; Y, X = np.mgrid[0:z.shape[0], 0:z.shape[1]] * 2; along = ((X - hx) * (tx - hx) + (Y - hy) * (ty - hy)) / np.hypot(tx - hx, ty - hy) / m['ppm']; blade = np.clip((along - .125) / .008, 0, 1); z = z + (28 * ((along > 0) | (n in NEAR)) if n not in BEHIND else 12 * (1 - blade) - 45 * blade)
    path = os.path.join(M, f'correia-{n}-longe.png')
    if name == 'escudo' and n in INSIDE and os.path.exists(path): # the near side of the strap goes over any sleeve, however wide
        c, b = (np.asarray(Image.open(x).convert('RGBA')).astype(np.float32) for x in (path, os.path.join(M, f'tunica-f-{n}-longe.png'))); over = (c[..., 3] > 250) & (b[..., 3] > 250) & (c[..., 0] > b[..., 0]); over = nd.binary_opening(over, iterations=2); as_ = lambda x, w, h: np.asarray(Image.fromarray(x).resize((w, h), Image.NEAREST)); z = np.where(as_(band(o, as_(over, W, H)), z.shape[1], z.shape[0]), z + 26, z)
    marks = {}
    if name in BODY: # the hands take the color of the face
        g = Image.open(os.path.join(M, f'maos-{n}-longe.png')).getchannel('A'); near = nd.binary_dilation(np.asarray(g.resize((W, H))) > 128, iterations=13); s = nd.binary_opening(skin(o, near)); lab, k = nd.label(nd.binary_dilation(s, iterations=2)); big = np.bincount(lab.ravel(), s.ravel()) > 420; big[0] = False; s &= big[lab]; s |= (nd.binary_closing(s, iterations=9) | nd.binary_dilation(s, iterations=4)) & skin(o, near, .4); marks['pele'] = nd.gaussian_filter(nd.binary_dilation(s).astype(np.float32), .8); marks['mao'] = nd.gaussian_filter(fists(o, n, W, H).astype(np.float32), .6)
    if name in HAIR and DEPTH[name] == 'cabeca': o = wisps(n, o, W, H); marks = beyond(n, o, W, H)
    if name in FACE: o, marks = face(name, n, o, W, H)
    return name, n, o, marks, np.asarray(Image.fromarray(z.astype(np.float32), 'F').resize((W // 2, H // 2), Image.BILINEAR))


def tones():
    """The same outfit came out a little paler on the other body: how to bring its colors back. Worked out once."""
    if not hasattr(tones, 'got'):
        path = os.path.join(TEMP, 'tons.json'); tones.got = json.load(open(path)) if os.path.exists(path) else {}
    return tones.got


def matched(name):
    look = lambda x: (lambda a: a[(a[..., 3] > 200) & (a[..., :3].max(2) > 45) & ~skin(a) & ~((a[..., 0].astype(int) - a[..., 1] > 90) & (a[..., 2].astype(int) - a[..., 1] > 90))][:, :3].astype(np.float32))(np.asarray(Image.open(os.path.join(RAW, x + '.png')).convert('RGBA'))[::3, ::3])
    a, b = look(name[:-2]), look(name); g = np.clip(a.std(0) / b.std(0), .85, 1.18); return name, [g.tolist(), (a.mean(0) - b.mean(0) * g).tolist()]


def beyond(n, o, W, H):
    """Hair painted straight on the bald head ends where the skull does, and the line of the skull shows beside it: there, the head isn't drawn."""
    own = np.asarray(Image.open(os.path.join(M, f'cabeca-{n}-longe.png')).getchannel('A').resize((W, H))) > 128; ys, xs = np.where(own); top, cy, cx = ys.min(), ys.min() + (ys.max() - ys.min()) * .4, xs[ys < ys.min() + (ys.max() - ys.min()) * .5].mean(); hair = o[..., 3] > 110
    ring = nd.binary_dilation(own, iterations=8) & ~nd.binary_erosion(own, iterations=4) & ~hair; Y, X = np.where(ring); d = np.hypot(cx - X, cy - Y) + 1e-6; keep = Y < cy; inside = np.zeros(len(Y), bool)
    for r in (5, 8): inside |= hair[np.clip((Y + (cy - Y) / d * r).round().astype(int), 0, H - 1), np.clip((X + (cx - X) / d * r).round().astype(int), 0, W - 1)]
    out = np.zeros((H, W), np.float32); on = keep & inside; out[Y[on], X[on]] = 1; return {'apaga': out}


def face(name, n, o, W, H):
    """A head ready to wear: only its own neck, that goes on under the collar, and where its brows and its skin are."""
    own = np.asarray(Image.open(os.path.join(M, f'cabeca-{n}-longe.png')).getchannel('A').resize((W, H))) > 128; o[~nd.binary_dilation(own, iterations=13)] = 0; deep = np.where(own.any(0), H - 1 - own[::-1].argmax(0), -1)
    solid = o[..., 3] > 200; low = np.where(solid.any(0), H - 1 - solid[::-1].argmax(0), -1); base = low.max(); cols = [c for c in np.where((low > base - 40) & (low >= 0) & (deep > deep.max() - 30))[0] if o[max(0, low[c] - 6):low[c] + 1, c, 1].min() > 120]  # a chin ends in a line, the neck in nothing
    tone = np.median(o[base - 16:base - 4][solid[base - 16:base - 4]], 0).astype(np.uint8) if len(cols) else np.array([222, 160, 134, 255], np.uint8)
    for c in cols: o[max(0, low[c] - 3):low[c] + 46, c] = [*tone[:3], 255]
    solid = o[..., 3] > 200; top, bot = np.where(solid.any(1))[0][[0, -1]]; shade = [*(tone[:3] * .88).astype(np.uint8), 255]
    worn = [np.load(os.path.join(TEMP, f'{b}-{n}.npy')) for b in BODY]; under = np.logical_and.reduce(worn)
    for w in worn:  # an open collar shows the throat, wherever the neck doesn't reach; a chink of a few points is only line
        all_ = solid | w; lab, k = nd.label(nd.binary_fill_holes(all_) & ~all_)
        for q, s in enumerate(nd.find_objects(lab), 1):
            size = (lab[s] == q).sum()
            if top + (bot - top) * .5 < s[0].start and s[0].stop < bot + 40 and size < 900: hole = lab == q; o[(hole | (nd.binary_dilation(hole, iterations=6) & under)) & ~solid] = shade if size > 40 else [26, 19, 20, 255]
    # The brows take the color of the hair: they are the only straw there is on a face.
    vivid, green = FACE[name]; q = o.astype(np.float32); hi, lo = q[..., :3].max(2), q[..., :3].min(2); s = (hi - lo) / np.maximum(hi, 1); brow = (q[..., 3] > 200) & (hi > 72) & (hi < 218) & (s > vivid) & (q[..., 1] > q[..., 0] * green) & (q[..., 1] < q[..., 0] * 1.02); lab, c = nd.label(nd.binary_dilation(brow, iterations=1)); size = np.bincount(lab.ravel(), brow.ravel()); brow = nd.binary_dilation(brow & (size > 9)[lab], iterations=1)
    return o, {'sobrancelha': nd.gaussian_filter(brow.astype(np.float32), .7), 'pele': nd.gaussian_filter((skin(o) & ~brow).astype(np.float32), .6)}


TEMP = os.path.join(tempfile.gettempdir(), 'neve-molde')
if __name__ == '__main__':
    os.makedirs(OUT, exist_ok=True); shutil.rmtree(TEMP, ignore_errors=True); os.makedirs(TEMP); names = [*BODY, *HAIR, *THING, *FACE]
    with ProcessPoolExecutor(8) as ex: json.dump(dict(ex.map(matched, [x for x in BODY if x.endswith('-f')])), open(os.path.join(TEMP, 'tons.json'), 'w'))
    with ProcessPoolExecutor(8) as ex: # faces last: their throat depends on every collar
        got = list(ex.map(piece, [(x, i, n) for x in names if x not in FACE for i, n in enumerate(POSES)]))
        for x, n, o, *_ in got:
            if x in BODY: np.save(os.path.join(TEMP, f'{x}-{n}.npy'), o[..., 3] > 200)
        got += ex.map(piece, [(x, i, n) for x in FACE for i, n in enumerate(POSES)])
    napes(got); box = {}
    for n in POSES:
        a = np.max([o[..., 3] for x, p, o, *_ in got if p == n], 0) > 0; ys, xs = np.where(a.any(1))[0], np.where(a.any(0))[0]; x0, y0 = xs[0] // 2 * 2 - 2, ys[0] // 2 * 2 - 2; box[n] = [x0, y0, (xs[-1] - x0) // 2 * 2 + 4, (ys[-1] - y0) // 2 * 2 + 4]
    place = {}; x = y = tall = 0; WIDE = 3200
    for n in sorted(POSES, key=lambda n: -box[n][3]):
        w, h = box[n][2:]
        if x + w > WIDE: x, y, tall = 0, y + tall, 0
        place[n] = [x, y]; x += w; tall = max(tall, h)
    H = y + tall; lo = min(z.min() for *_, z in got); hi = max(z.max() for *_, z in got); ground = m['chao'] * K
    tons = {}
    def write(x):
        s, d, c = np.zeros((H, WIDE, 4), np.uint8), np.zeros((H // 2, WIDE // 2), np.uint8), {}
        for _, n, o, marks, z in (g for g in got if g[0] == x):
            (X, Y), (a, b, w, h) = place[n], box[n]; q = o[b:b + h, a:a + w]; s[Y:Y + q.shape[0], X:X + q.shape[1]] = q
            for k, b8 in marks.items(): b8 = b8[b:b + h, a:a + w]; c.setdefault(k, np.zeros((H, WIDE), np.uint8))[Y:Y + b8.shape[0], X:X + b8.shape[1]] = (np.clip(b8, 0, 1) * 255).round()
            q = z[b // 2:(b + h) // 2, a // 2:(a + w) // 2]; d[Y // 2:Y // 2 + q.shape[0], X // 2:X // 2 + q.shape[1]] = ((q - lo) / (hi - lo) * 255).round()
        Image.fromarray(s).save(os.path.join(OUT, x + '.webp'), quality=90, alpha_quality=95, method=5)
        for k, v in c.items(): Image.fromarray(v).save(os.path.join(OUT, f'{x}-{k}.webp'), quality=85, method=5)
        on = (c['pele'] > 200) & (s[..., 0] > 200) if 'pele' in c else (s[..., 3] > 200) & (s[..., :3].max(2) > 55)
        if 'pele' in c or x in HAIR: tons[x] = np.percentile(s[on][:, :3], 65 if 'pele' in c else 50, axis=0).round().astype(int).tolist()
        if x in THING or DEPTH[x] == x: Image.fromarray(d).save(os.path.join(OUT, x + '-longe.webp'), quality=92, method=5)
    with ThreadPoolExecutor(8) as ex: list(ex.map(write, names))
    poses = {}
    for n in POSES:
        p = {k: v[0] * K for k, v in m['points'][n].items()}; feet = (p['LeftFoot'] + p['LeftToeBase'] + p['RightFoot'] + p['RightToeBase']) / 4 if n != 'apanha' else (p['RightFoot'] + p['RightToeBase']) / 2
        a, b, w, h = box[n]; poses[n] = [*place[n], w, h, round(feet - a), round(ground - b - h)]
    json.dump({'tons': tons, 'w': WIDE, 'h': int(H), 'tall': int(ground - next(np.where(o[..., 3].max(1) > 128)[0][0] for x, n, o, *_ in got if x == 'curto' and n == 'vence')), 'mm': round(float(hi - lo) / 255 * m['deep'] * 1000 / 255, 2), 'poses': {k: [int(v) for v in q] for k, q in poses.items()}}, open(os.path.join(OUT, 'folha.json'), 'w'))
    print(WIDE, H, 'mm por tom:', (hi - lo) / 255 * m['deep'] * 1000 / 255, *(f"{x} {os.path.getsize(os.path.join(OUT, x + '.webp')) // 1024}KB" for x in names))
