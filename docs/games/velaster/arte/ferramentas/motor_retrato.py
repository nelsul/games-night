"""Pixel-art portraits in the style of GBA tactics-RPG mugs: 96x80, three-quarter view facing left,
dark outlines, hue-shifted ramps, hair drawn as clumps (each with its own light and shadow).

Run: python3 -I fe.py  -> writes fe_sheet.png next to this file.
"""
import math, os, struct, zlib

W, H = 96, 80
HERE = os.path.dirname(os.path.abspath(__file__))

# ---------- raster helpers ----------
def poly(pts):
    xs = [p[0] for p in pts]; ys = [p[1] for p in pts]
    out = set()
    for y in range(max(0, int(min(ys)) - 1), min(H, int(max(ys)) + 2)):
        cy = y + .5
        for x in range(max(0, int(min(xs)) - 1), min(W, int(max(xs)) + 2)):
            cx = x + .5; inside = False; j = len(pts) - 1
            for i in range(len(pts)):
                xi, yi = pts[i]; xj, yj = pts[j]
                if (yi > cy) != (yj > cy) and cx < (xj - xi) * (cy - yi) / (yj - yi) + xi:
                    inside = not inside
                j = i
            if inside: out.add((x, y))
    return out

def bez(p0, p1, p2, t):
    a = (1 - t) ** 2; b = 2 * (1 - t) * t; c = t * t
    return (a * p0[0] + b * p1[0] + c * p2[0], a * p0[1] + b * p1[1] + c * p2[1])

class Strand:
    """A tapered clump of hair along a quadratic curve root -> ctrl -> tip."""
    def __init__(s, root, ctrl, tip, w, taper=1.0):
        s.samples = []
        n = 24
        for i in range(n + 1):
            t = i / n
            p = bez(root, ctrl, tip, t)
            q = bez(root, ctrl, tip, min(1, t + .01)); r = bez(root, ctrl, tip, max(0, t - .01))
            dx, dy = q[0] - r[0], q[1] - r[1]; L = math.hypot(dx, dy) or 1
            nx, ny = -dy / L, dx / L
            ww = w * (1 - t) ** taper + .25
            s.samples.append((t, p, (nx, ny), ww))
        left = [(p[0] + nx * ww, p[1] + ny * ww) for t, p, (nx, ny), ww in s.samples]
        right = [(p[0] - nx * ww, p[1] - ny * ww) for t, p, (nx, ny), ww in s.samples]
        s.px = poly(left + right[::-1])
    def coords(s, x, y):
        best = None
        for t, p, (nx, ny), ww in s.samples:
            d = (x + .5 - p[0]) ** 2 + (y + .5 - p[1]) ** 2
            if best is None or d < best[0]:
                best = (d, t, ((x + .5 - p[0]) * nx + (y + .5 - p[1]) * ny) / max(ww, .5))
        return best[1], best[2]   # t along, s across (-1..1, sign = side)

class Canvas:
    def __init__(s, bg=None):
        s.c = [[bg] * W for _ in range(H)]
        s.tag = [[None] * W for _ in range(H)]
        s.id = [[0] * W for _ in range(H)]
    def fill(s, px, col, tag=None, clip=None, ident=None):
        for (x, y) in px:
            if 0 <= x < W and 0 <= y < H and (clip is None or (x, y) in clip):
                s.c[y][x] = col
                if tag: s.tag[y][x] = tag
                if ident is not None: s.id[y][x] = ident
    def put(s, x, y, col, tag=None):
        if 0 <= x < W and 0 <= y < H and col:
            s.c[y][x] = col
            if tag: s.tag[y][x] = tag
    def t(s, x, y): return s.tag[y][x] if 0 <= x < W and 0 <= y < H else None
    def stamp(s, x0, y0, rows, key):
        for dy, row in enumerate(rows):
            for dx, ch in enumerate(row.split()):
                if ch != '.': s.put(x0 + dx, y0 + dy, key[ch])

def shade_strand(cv, st, ramp, ident, flip=False, clip=None):
    """ramp = [hi, lt, base, sh, dk]; light comes from the upper left."""
    for (x, y) in st.px:
        if clip is not None and (x, y) not in clip: continue
        t, s = st.coords(x, y)
        if flip: s = -s
        if s < -.45: k = 1
        elif s > .5: k = 3
        else: k = 2
        if t > .72: k = min(4, k + 1)
        if .12 < t < .34 and -.35 < s < .2: k = 0 if t < .26 else 1
        cv.put(x, y, ramp[k], 'hair'); cv.id[y][x] = ident

# ---------- the head (three-quarter view, facing left) ----------
# Head shapes are written in a small design space and scaled up 1.3x here, so the head fills the frame like the genre's mugs.
HS = 1.3
def T(p): return (46 + (p[0] - 46) * HS, 33 + (p[1] - 30) * HS)
def TP(pts): return [T(p) for p in pts]
def ST(root, ctrl, tip, w, taper=1.0): return Strand(T(root), T(ctrl), T(tip), w * HS, taper)
FACE = [(39, 16), (36.5, 21), (35.6, 26), (35.2, 30), (35.6, 33), (34.2, 35.6), (35.4, 37), (35.4, 38.6), (35.0, 40.0),
        (35.8, 41.6), (37.2, 44.2), (40.0, 46.6), (43.5, 46.6), (47.6, 44.2), (51.6, 40), (54.4, 35), (55.2, 28), (54.8, 21), (50.6, 15.5), (45, 14.5)]
FACE_M = [(39, 16), (36.6, 21), (35.8, 26), (35.4, 30), (35.8, 33), (34.4, 35.6), (35.6, 37), (35.6, 38.8), (35.2, 40.4),
          (36.0, 42.4), (37.6, 45.4), (40.6, 48.0), (44.6, 48.2), (49.6, 45.6), (53.6, 41), (56.2, 35), (57, 28), (56.4, 21), (51, 15.5), (45, 14.5)]
EAR = [(53.8, 29), (57.4, 28), (58.8, 31), (57.8, 35.4), (55.4, 37.6), (53.4, 36)]

def neck(cv, P):
    n = poly(TP([(42, 42), (52.5, 40), (53.6, 52), (41.6, 52)]))
    cv.fill(n, P['skin'], 'skin')
    cv.fill(n, P['skin_sh'], clip=poly(TP([(41, 42), (54, 40), (54, 49), (47, 51.5), (41, 48)])))
    cv.fill(n, P['skin_dk'], clip=poly(TP([(41, 42), (54, 40), (54, 44.5), (47, 47.5), (41, 45)])))

def head(cv, P, male=False, old=False):
    face = poly(TP(FACE_M if male else FACE))
    ear = poly(TP(EAR))
    cv.fill(ear, P['skin'], 'skin')
    cv.fill(ear, P['skin_sh'], clip=poly(TP([(55.2, 30), (57.2, 30), (56.8, 34.6), (55.2, 35.6)])))
    cv.fill(face, P['skin'], 'skin')
    # far side lit, the side toward the ear in shadow
    cv.fill(face, P['skin_sh'], clip=poly(TP([(49.6, 15), (56, 21), (56.4, 28), (55, 35.4), (52, 41), (48, 45.4), (44, 48.4),
                                           (46.2, 43.4), (49.6, 38.6), (51.4, 32.6), (51.8, 25), (50.4, 19)])))
    cv.fill(face, P['skin_dk'], clip=poly(TP([(52.6, 21), (56, 21), (56.4, 28), (55.2, 35), (54.2, 33), (54.6, 27)])))
    cv.fill(face, P['skin_hi'], clip=poly(TP([(37.6, 31.4), (39, 31.6), (38.8, 32.8), (37.6, 32.7)])))
    if old:
        for (x, y) in ((41, 46), (42, 47), (34, 45), (35, 46), (52, 40), (53, 41), (46, 39), (50, 33)):
            cv.put(x, y, P['skin_sh'])
    return face

def features(cv, P, expr, male=False):
    K = P['line']
    key = {'K': K, 'W': P['white'], 'D': P['iris_dk'], 'I': P['iris'], 'L': P['iris_lt'], 'H': '#ffffff', 'S': P['skin_sh'], 'k': P['skin_dk']}
    FX, NX, EY = 32, 43, 30          # far eye, near eye (left x), eye row (top y)
    if expr == 'sorriso':
        far = ['. K K K . .', 'K . . . K .', '. . . . . .']
        near = ['. . K K K K K K .', '. K . . . . . . K', 'K . . . . . . . .']
        cv.stamp(FX, EY + 1, far, key); cv.stamp(NX, EY + 1, near, key)
    else:
        far = ['K K K K K .',
               'K D D W W k',
               '. D H I W .',
               '. I L I . .',
               '. . S . . .']
        near = ['. . . K K K K K .',
                '. K K K K K K K K',
                'K D D D D W W W k',
                '. D H H I W W . .',
                '. D I L I W . . .',
                '. . I I S . . . .',
                '. . . S S S . . .']
        if expr == 'brava':
            far = ['K K . . . .', 'K K K K K k', '. D H I W .', '. I L I . .', '. . S . . .']
            near = ['. . . . . . K K K', '. K K K K K K K K', 'K K K K K K W W k', '. D H H I W W . .', '. D I L I W . . .', '. . I I S . . . .', '. . . S S S . . .']
        cv.stamp(FX, EY, far, key); cv.stamp(NX, EY - 1, near, key)
    brow = P['brow']
    if expr == 'brava':
        bf = [(31, 25), (32, 25), (33, 26), (34, 26), (35, 27), (36, 27)]
        bn = [(43, 27), (44, 26), (45, 26), (46, 25), (47, 25), (48, 24), (49, 24), (50, 24)]
    elif expr == 'triste':
        bf = [(31, 26), (32, 26), (33, 25), (34, 25), (35, 24), (36, 24)]
        bn = [(43, 24), (44, 24), (45, 25), (46, 25), (47, 26), (48, 26), (49, 26), (50, 27)]
    elif expr == 'surpreso':
        bf = [(31, 25), (32, 24), (33, 23), (34, 23), (35, 23), (36, 24)]
        bn = [(43, 24), (44, 23), (45, 22), (46, 22), (47, 22), (48, 22), (49, 22), (50, 23)]
    elif expr == 'sorriso':
        bf = [(31, 26), (32, 25), (33, 24), (34, 24), (35, 24), (36, 25)]
        bn = [(43, 25), (44, 24), (45, 23), (46, 23), (47, 23), (48, 23), (49, 23), (50, 24)]
    else:
        bf = [(31, 27), (32, 26), (33, 25), (34, 25), (35, 25), (36, 26)]
        bn = [(43, 26), (44, 25), (45, 24), (46, 24), (47, 24), (48, 24), (49, 24), (50, 25)]
    for (x, y) in bf + bn:
        cv.put(x, y, brow)
        if male: cv.put(x, y - 1, brow)
    # nose: the bridge is the outline; a shadow under the tip and along the near side
    for (x, y, c) in ((32, 41, 'skin_dk'), (33, 41, 'skin_sh'), (34, 40, 'skin_sh'), (34, 38, 'skin_sh'), (34, 37, 'skin_sh'), (31, 39, 'skin_hi')):
        cv.put(x, y, P[c])
    m = {'neutro': [(32, 46, 'lip_line'), (33, 46, 'lip_line'), (34, 46, 'lip_line'), (35, 46, 'lip_line'), (36, 46, 'lip_soft'), (33, 47, 'lip'), (34, 47, 'lip')],
         'sorriso': [(31, 45, 'lip_soft'), (32, 46, 'lip_line'), (33, 46, 'lip_line'), (34, 46, 'lip_line'), (35, 46, 'lip_line'), (36, 45, 'lip_line'),
                     (37, 44, 'lip_soft'), (33, 47, 'lip'), (34, 47, 'lip')],
         'triste': [(32, 47, 'lip_soft'), (33, 46, 'lip_line'), (34, 46, 'lip_line'), (35, 46, 'lip_line'), (36, 47, 'lip_soft')],
         'surpreso': [(33, 45, 'lip_line'), (34, 45, 'lip_line'), (32, 46, 'lip_line'), (33, 46, 'lip_line'), (34, 46, 'lip_line'), (35, 46, 'lip_line'),
                      (33, 47, 'lip_line'), (34, 47, 'lip_line')],
         'brava': [(32, 47, 'lip_line'), (33, 46, 'lip_line'), (34, 46, 'lip_line'), (35, 46, 'lip_line'), (36, 46, 'lip_line'), (37, 47, 'lip_line'),
                   (33, 47, 'teeth'), (34, 47, 'teeth'), (35, 47, 'teeth'), (36, 47, 'teeth')]}
    for x, y, c in m[expr]:
        cv.put(x, y, P[c])

def outline(cv, P):
    out = {}
    for y in range(H):
        for x in range(W):
            if cv.tag[y][x] is None:
                for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1)):
                    tg = cv.t(x + dx, y + dy)
                    if tg:
                        out[(x, y)] = P['out_' + tg] if 'out_' + tg in P else P['line']; break
    for (x, y), c in out.items():
        cv.put(x, y, c)
    # inner lines: hair over skin, clump against clump, cloth against skin
    for y in range(H):
        for x in range(W):
            tg = cv.tag[y][x]
            if tg == 'hair':
                for dx, dy in ((1, 0), (-1, 0), (0, 1)):
                    if cv.t(x + dx, y + dy) == 'skin': cv.put(x, y, P['hair'][4]); break
                    if cv.t(x + dx, y + dy) == 'hair' and cv.id[y + dy][x + dx] > cv.id[y][x] and dy == 1: cv.put(x, y, P['hair'][4]); break
            elif tg in ('coat', 'cape', 'robe') and any(cv.t(x + dx, y + dy) == 'skin' for dx, dy in ((1, 0), (-1, 0), (0, -1))):
                cv.put(x, y, P['line'])

# ---------- characters ----------
BASE = {
    'line': '#1d1424', 'white': '#f7f2ee',
    'skin_hi': '#ffe8d2', 'skin': '#f6caa2', 'skin_sh': '#e09c76', 'skin_dk': '#b0604e', 'out_skin': '#4e2228',
    'lip_line': '#8a3c44', 'lip_soft': '#c27064', 'lip': '#eaa48c', 'teeth': '#fbf5ee',
    'gold_hi': '#fff3a6', 'gold': '#e9b84a', 'gold_sh': '#a5702a', 'gold_dk': '#5e3c16',
}

def maren(expr):
    P = dict(BASE)
    P.update({'hair': ['#ffffff', '#dfe3f6', '#aeb4d6', '#7b7fae', '#4a4a7c'], 'out_hair': '#262444', 'brow': '#7a7eae',
              'iris_dk': '#0b434c', 'iris': '#1f9096', 'iris_lt': '#78dccf',
              'coat': ['#56669e', '#323e76', '#20264c', '#121430'], 'out_coat': '#0a0b1c',
              'cape': ['#8ae0d6', '#3fb2b2', '#2a8a94', '#1b5c68', '#0f3844'], 'out_cape': '#0a2a32'})
    cv = Canvas()
    Hh = P['hair']
    # long hair behind everything
    back = poly(TP([(40, 12), (50, 9), (60, 13), (65, 22), (66, 36), (67, 48), (64, 56), (30, 56), (29, 46), (31, 36), (33, 26), (35, 18)]))
    cv.fill(back, Hh[3], 'hair', ident=1)
    for i, (r, c, tp, w) in enumerate([((60, 20), (66, 40), (65, 56), 4.0), ((36, 22), (29, 38), (30, 56), 3.6), ((48, 14), (69, 28), (67, 52), 3.6),
                                       ((40, 14), (31, 24), (31.5, 46), 2.8)]):
        st = ST(r, c, tp, w); shade_strand(cv, st, [Hh[1], Hh[2], Hh[3], Hh[4], Hh[4]], 2 + i, clip=back)
    neck(cv, P)
    # body: coat, collar, cape over the near shoulder
    coat = poly([(38, 63), (26, 66), (14, 70), (7, 75), (5, 80), (92, 80), (90, 75), (82, 69), (68, 64), (58, 62)])
    C = P['coat']
    cv.fill(coat, C[1], 'coat')
    cv.fill(coat, C[0], clip=poly([(7, 75), (14, 70), (26, 66), (32, 66), (22, 70), (12, 76), (8, 80)]))
    cv.fill(coat, C[2], clip=poly([(48, 66), (68, 64), (82, 69), (90, 75), (92, 80), (50, 80)]))
    collar = poly([(36, 58), (57, 55), (59, 65), (48, 69), (35, 66)])
    cv.fill(collar, C[1], 'coat')
    cv.fill(collar, C[2], clip=poly([(48, 56.5), (57, 55), (59, 65), (48, 69)]))
    for i in range(23):
        x = round(36 + 21 * i / 22); y = round(58 - 3 * i / 22)
        cv.put(x, y, P['gold']); cv.put(x, y + 1, P['gold_sh'])
    for y in range(67, 80):
        x = 41 + (y - 67) // 4
        cv.put(x, y, P['gold']); cv.put(x + 1, y, P['gold_sh']); cv.put(x - 1, y, P['gold_hi'] if y % 3 == 0 else P['gold'])
    for y in (71, 76):
        cv.stamp(36 + (y - 67) // 4, y, ['g G', 'G s'], {'g': P['gold_hi'], 'G': P['gold'], 's': P['gold_sh']})
    cape = poly([(58, 60), (68, 61), (80, 65), (88, 71), (92, 80), (60, 80), (62, 72), (59, 66)])
    K = P['cape']
    cv.fill(cape, K[2], 'cape')
    cv.fill(cape, K[1], clip=poly([(58, 60), (68, 61), (80, 65), (72, 66), (63, 65)]))
    cv.fill(cape, K[0], clip=poly([(62, 60.6), (68, 61), (72, 62.6), (66, 62.6)]))
    for (a, b) in (((71, 67), (73, 80)), ((79, 69), (83, 80)), ((65, 70), (65, 80))):
        for i in range(15):
            x = round(a[0] + (b[0] - a[0]) * i / 14); y = round(a[1] + (b[1] - a[1]) * i / 14)
            cv.put(x, y, K[3], 'cape'); cv.put(x + 1, y, K[4] if y > 75 else K[3], 'cape')
    cv.stamp(58, 60, ['. y G .', 'y G G s', 'G G s s', '. s s .'], {'y': P['gold_hi'], 'G': P['gold'], 's': P['gold_sh']})
    cv.stamp(30, 72, ['. G .', 'G y G', '. G .'], {'G': P['gold_sh'], 'y': P['gold']})
    head(cv, P)
    features(cv, P, expr)
    # front hair: crown, then clumps sweeping toward the face
    crown = poly(TP([(34.6, 23), (35.6, 14), (42, 9), (50, 8), (58, 10.6), (61.6, 17), (60.6, 25), (55, 21.6), (48, 21), (41, 21.4), (37, 23.6)]))
    cv.fill(crown, Hh[2], 'hair', ident=10)
    clumps = [
        ((50, 9), (39, 11), (34.2, 26), 4.2),      # sweeps over the far brow
        ((50, 10), (42, 15), (38.6, 26.6), 3.8),
        ((51, 10.6), (45, 17), (42.6, 25.6), 3.6),
        ((52, 11), (48.6, 18), (46.8, 24.8), 3.4), # between the eyes
        ((55, 11), (53.6, 18), (51.6, 25.4), 3.6),
        ((57.4, 12), (57.8, 19.4), (55.4, 26.4), 3.4),
        ((60, 15), (61, 23), (57.6, 30.6), 3.2),
        ((58, 18), (59.6, 32), (57.6, 48), 2.8),   # lock in front of the ear, down to the chest
    ]
    for i, (r, c, tp, w) in enumerate(clumps):
        shade_strand(cv, ST(r, c, tp, w), Hh, 20 + i)
    # crown sheen: one clean arc, brighter toward the light
    for (x, y, k) in [(36, 13, 1), (37, 12, 0), (38, 12, 0), (39, 11, 0), (41, 11, 0), (42, 10, 0), (44, 10, 1), (45, 10, 0), (47, 10, 1),
                      (48, 10, 1), (50, 10, 1), (52, 11, 1), (37, 13, 1), (40, 12, 1), (43, 11, 1), (46, 11, 1)]:
        if cv.t(x, y) == 'hair': cv.put(x, y, Hh[k])
    # brows read through the bangs, as in the genre
    outline(cv, P)
    return cv

def bento(expr='neutro'):
    P = dict(BASE)
    P.update({'skin': '#eebc90', 'skin_sh': '#d0885e', 'skin_dk': '#9c5240', 'skin_hi': '#ffdcb8',
              'hair': ['#ffd89a', '#e0a050', '#a8622a', '#6e3a18', '#3e1e0c'], 'out_hair': '#24120a', 'brow': '#4a2410',
              'iris_dk': '#4a2a08', 'iris': '#a8661c', 'iris_lt': '#e8b25a',
              'coat': ['#5a4a44', '#3a2e2c', '#241c1c', '#120c0c'], 'out_coat': '#0c0808',
              'cape': ['#ffc08a', '#f08040', '#c4502a', '#88321a', '#4e1a0e'], 'out_cape': '#2c0e06'})
    cv = Canvas()
    Hh = P['hair']
    neck(cv, P)
    coat = poly([(38, 62), (26, 65), (14, 69), (6, 75), (4, 80), (93, 80), (91, 75), (82, 68), (68, 63), (58, 61)])
    C = P['coat']
    cv.fill(coat, C[1], 'coat')
    cv.fill(coat, C[0], clip=poly([(6, 75), (14, 69), (26, 65), (32, 65), (22, 70), (12, 76), (7, 80)]))
    cv.fill(coat, C[2], clip=poly([(48, 66), (68, 63), (82, 68), (91, 75), (93, 80), (50, 80)]))
    # leather pauldron and a red scarf
    paul = poly([(64, 62), (74, 63), (82, 66), (87, 72), (78, 73), (68, 69), (62, 66)])
    cv.fill(paul, '#8a5a32', 'coat'); cv.fill(paul, '#b47a46', clip=poly([(64, 62), (74, 63), (80, 65.6), (68, 65.6)])); cv.fill(paul, '#5a3418', clip=poly([(72, 69), (87, 72), (78, 73)]))
    scarf = poly([(34, 58), (58, 55), (62, 62), (54, 68), (44, 69), (33, 65)])
    K = P['cape']
    cv.fill(scarf, K[2], 'cape'); cv.fill(scarf, K[1], clip=poly([(34, 58), (46, 56.6), (42, 63), (34, 63.6)])); cv.fill(scarf, K[3], clip=poly([(52, 60), (62, 62), (54, 68), (49, 66)]))
    tail = poly([(42, 67), (49, 68), (48, 80), (41, 80), (40, 74)])
    cv.fill(tail, K[2], 'cape'); cv.fill(tail, K[3], clip=poly([(46, 68), (49, 68), (48, 80), (46, 80)]))
    head(cv, P, male=True)
    features(cv, P, expr, male=True)
    crown = poly(TP([(34.6, 24), (35, 14), (41, 8), (50, 6.5), (59, 9), (62.6, 16), (61.6, 26), (54, 21), (46, 20.4), (38, 22.6)]))
    cv.fill(crown, Hh[2], 'hair', ident=10)
    clumps = [((50, 9), (38, 8), (31.6, 14), 3.4), ((54, 7.6), (53, 2.6), (57.6, 0.6), 3.0), ((58, 9), (65, 6.4), (68.6, 9.4), 3.0),
              ((61, 14), (67, 16), (68.6, 22), 3.0), ((50, 10), (40, 15), (34.6, 24.6), 3.8), ((52, 11), (46, 17), (41.6, 26), 3.4),
              ((55, 11), (52, 18), (48, 24.6), 3.2), ((58, 12), (58, 20), (54.6, 25.6), 3.2), ((61, 16), (62, 24), (58, 30), 3.0),
              ((62, 19), (63, 28), (58.6, 36), 2.6)]
    for i, (r, c, tp, w) in enumerate(clumps):
        shade_strand(cv, ST(r, c, tp, w), Hh, 20 + i)
    outline(cv, P)
    return cv

def professor(expr='neutro'):
    P = dict(BASE)
    P.update({'skin': '#e8b48c', 'skin_sh': '#c4805e', 'skin_dk': '#8e4c3e', 'skin_hi': '#f8d2b0',
              'hair': ['#ffffff', '#e2e0dc', '#b4b0aa', '#807a76', '#4c4644'], 'out_hair': '#28221f', 'brow': '#6a625c',
              'iris_dk': '#1c2a3a', 'iris': '#3c5a7a', 'iris_lt': '#7ea0c4',
              'coat': ['#7a4a8a', '#56306a', '#3a1e4a', '#200e2a'], 'out_coat': '#14081a',
              'cape': ['#d8c8a8', '#b8a480', '#8c7856', '#5e4e36', '#3a2e1e'], 'out_cape': '#22190e'})
    cv = Canvas()
    Hh = P['hair']; C = P['coat']; K = P['cape']
    neck(cv, P)
    robe = poly([(36, 60), (24, 64), (12, 68), (5, 75), (3, 80), (94, 80), (92, 75), (84, 68), (68, 62), (58, 59)])
    cv.fill(robe, C[1], 'robe')
    cv.fill(robe, C[0], clip=poly([(5, 75), (12, 68), (24, 64), (30, 64), (20, 70), (10, 76), (6, 80)]))
    cv.fill(robe, C[2], clip=poly([(48, 64), (68, 62), (84, 68), (92, 75), (94, 80), (50, 80)]))
    stole = poly([(33, 61), (42, 59), (44, 80), (34, 80)])
    cv.fill(stole, K[2], 'cape'); cv.fill(stole, K[1], clip=poly([(33, 61), (37, 60), (37.6, 80), (34, 80)]))
    for y in range(66, 80, 6):
        cv.stamp(37, y, ['G G', 'G g'], {'G': P['gold'], 'g': P['gold_sh']})
    head(cv, P, male=True, old=True)
    features(cv, P, expr, male=True)
    # beard and moustache
    beard = poly(TP([(35.6, 40.6), (40, 42.4), (44, 41), (49, 41.6), (52.6, 37.6), (53.6, 42), (50, 50.6), (43.6, 55.6), (38.6, 53.6), (35.2, 47)]))
    cv.fill(beard, Hh[2], 'hair', ident=5)
    cv.fill(beard, Hh[3], clip=poly(TP([(46, 44), (54, 40), (50, 50.6), (43.6, 55.6), (44, 48)])))
    cv.fill(beard, Hh[1], clip=poly(TP([(35.6, 43), (39.6, 44.6), (38.6, 50.6), (36, 47.6)])))
    for (x, y) in [(33, 52), (36, 55), (40, 57), (44, 56), (47, 53), (37, 51), (43, 51)]:
        if cv.t(x, y) == 'hair': cv.put(x, y, Hh[3])
    for x, y in [(31, 45), (32, 45), (33, 45), (34, 45), (35, 46), (36, 45), (37, 45), (38, 45), (39, 46)]:
        cv.put(x, y, Hh[2], 'hair')
    for x in (33, 34, 35): cv.put(x, 47, P['lip_line'])
    # receding grey hair, swept back
    crown = poly(TP([(42, 14), (48, 11), (56, 12), (61.6, 17), (62, 27), (59, 32), (56, 24), (52, 17.6), (46, 16.6)]))
    cv.fill(crown, Hh[2], 'hair', ident=10)
    for i, (r, c, tp, w) in enumerate([((50, 12), (60, 12), (63, 24), 3.4), ((54, 13), (61, 18), (61.4, 30), 3.0), ((47, 13), (56, 14), (60, 22), 2.8),
                                       ((43, 15), (52, 10.6), (61, 15), 2.6), ((45, 16.6), (55, 13.6), (62.4, 20), 2.6), ((49, 17.4), (58, 16.6), (62.6, 26), 2.4)]):
        shade_strand(cv, ST(r, c, tp, w), Hh, 20 + i)
    # forehead lines
    for (x, y) in [(36, 17), (37, 17), (38, 17), (40, 16), (41, 16), (37, 20), (38, 20), (39, 20)]:
        if cv.t(x, y) == 'skin': cv.put(x, y, P['skin_sh'])
    outline(cv, P)
    return cv

# ---------- sheet ----------
def hex2(c):
    c = c.lstrip('#'); return tuple(int(c[i:i + 2], 16) for i in (0, 2, 4))

def sheet(cvs, cols, scale=4, gap=12, pad=12, bg='#a6c79c', panel='#b8d6ad'):
    rows = (len(cvs) + cols - 1) // cols
    pw, ph = W * scale, H * scale
    sw = pad * 2 + cols * pw + (cols - 1) * gap; sh = pad * 2 + rows * ph + (rows - 1) * gap
    B, Pn = hex2(bg), hex2(panel)
    img = [[B] * sw for _ in range(sh)]
    for i, cv in enumerate(cvs):
        ox = pad + (i % cols) * (pw + gap); oy = pad + (i // cols) * (ph + gap)
        for y in range(ph):
            row = cv.c[y // scale]
            for x in range(pw):
                c = row[x // scale]
                img[oy + y][ox + x] = hex2(c) if c else Pn
    return sw, sh, img

def write_png(path, w, h, rows):
    raw = b''.join(b'\x00' + bytes(v for px in row for v in px) for row in rows)
    def chunk(t, d): return struct.pack('>I', len(d)) + t + d + struct.pack('>I', zlib.crc32(t + d) & 0xffffffff)
    open(path, 'wb').write(b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 2, 0, 0, 0)) + chunk(b'IDAT', zlib.compress(raw, 9)) + chunk(b'IEND', b''))

if __name__ == '__main__':
    import sys
    which = sys.argv[1] if len(sys.argv) > 1 else 'all'
    if which == 'maren':
        cvs = [maren('neutro')]; cols = 1
    else:
        cvs = [maren('neutro'), maren('sorriso'), maren('brava'), bento(), professor()]; cols = 5
    w, h, img = sheet(cvs, cols, scale=4 if which != 'maren' else 6)
    write_png(os.path.join(HERE, 'fe_sheet.png' if which != 'maren' else 'fe_maren.png'), w, h, img)
    print('ok', w, h)
