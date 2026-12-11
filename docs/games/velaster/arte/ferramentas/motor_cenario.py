"""Stand-in backgrounds and cutscenes drawn in code (240x160), for the catalog entries the AI hasn't made yet.
Built from small blocks (sky, mountains, walls, windows, fire, crowds…) with dithered pixel-art shading.
A file the AI already made is never overwritten.

Run: python3 -I motor_cenario.py
"""
import json, math, os, random, sys
HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from encaixar import OUT, REV, save, scale, sheet, night, NIGHT  # noqa: E402

W, H = 240, 160

def hx(c):
    if isinstance(c, tuple): return c
    c = c.lstrip('#'); return (int(c[0:2], 16), int(c[2:4], 16), int(c[4:6], 16))
def mix(a, b, t): a, b = hx(a), hx(b); return tuple(round(a[i] + (b[i] - a[i]) * t) for i in range(3))

class Img:
    def __init__(s, c='#000000'): s.p = [[hx(c)] * W for _ in range(H)]
    def put(s, x, y, c):
        x, y = int(x), int(y)
        if 0 <= x < W and 0 <= y < H: s.p[y][x] = hx(c)
    def get(s, x, y): return s.p[min(H - 1, max(0, int(y)))][min(W - 1, max(0, int(x)))]
    def rect(s, x0, y0, x1, y1, c):
        for y in range(max(0, int(y0)), min(H, int(y1))):
            for x in range(max(0, int(x0)), min(W, int(x1))): s.p[y][x] = hx(c)
    def poly(s, pts, c, outline=None):
        xs = [p[0] for p in pts]; ys = [p[1] for p in pts]
        inside = set()
        for y in range(max(0, int(min(ys))), min(H, int(max(ys)) + 1)):
            cy = y + .5
            for x in range(max(0, int(min(xs))), min(W, int(max(xs)) + 1)):
                cx = x + .5; ins = False; j = len(pts) - 1
                for i in range(len(pts)):
                    xi, yi = pts[i]; xj, yj = pts[j]
                    if (yi > cy) != (yj > cy) and cx < (xj - xi) * (cy - yi) / (yj - yi) + xi: ins = not ins
                    j = i
                if ins: inside.add((x, y))
        for (x, y) in inside: s.p[y][x] = hx(c)
        if outline:
            for (x, y) in inside:
                if any((x + dx, y + dy) not in inside for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))): s.p[y][x] = hx(outline)
        return inside
    def circle(s, cx, cy, r, c):
        for y in range(int(cy - r - 1), int(cy + r + 2)):
            for x in range(int(cx - r - 1), int(cx + r + 2)):
                if (x + .5 - cx) ** 2 + (y + .5 - cy) ** 2 <= r * r: s.put(x, y, c)
    def line(s, x0, y0, x1, y1, c, w=1):
        n = int(max(abs(x1 - x0), abs(y1 - y0))) + 1
        for i in range(n + 1):
            x = x0 + (x1 - x0) * i / n; y = y0 + (y1 - y0) * i / n
            for k in range(w): s.put(x + k, y, c)
    def glow(s, cx, cy, r, c, k=.35):
        c = hx(c)
        for y in range(int(cy - r), int(cy + r) + 1):
            for x in range(int(cx - r), int(cx + r) + 1):
                d = math.hypot(x - cx, y - cy) / r
                if d < 1 and 0 <= x < W and 0 <= y < H:
                    t = k * (1 - d)
                    if d > .55 and (x + y) % 2: continue
                    s.p[y][x] = mix(s.p[y][x], c, t)
    def shade(s, x0, y0, x1, y1, c, k):
        for y in range(max(0, y0), min(H, y1)):
            for x in range(max(0, x0), min(W, x1)): s.p[y][x] = mix(s.p[y][x], c, k)

def gradient(img, y0, y1, cols):
    n = len(cols) - 1
    for y in range(y0, y1):
        t = (y - y0) / max(1, y1 - y0 - 1) * n; i = min(n - 1, int(t)); f = t - i
        for x in range(W):
            lvl = round(f * 4) / 4
            if (x + y) % 2 and 0 < lvl < 1: lvl -= .25
            img.p[y][x] = mix(cols[i], cols[i + 1], lvl)

def stars(img, n, y1, seed=1):
    r = random.Random(seed)
    for _ in range(n): img.put(r.randrange(W), r.randrange(y1), '#dfe6ff' if r.random() < .6 else '#8a96d0')

def mountains(img, base, peak, cols, seed=2, snow=None):
    r = random.Random(seed); x = -20; pts = [(-20, base + 30)]
    while x < W + 20:
        pts.append((x, base - r.uniform(peak * .4, peak))); x += r.uniform(18, 36); pts.append((x, base - r.uniform(0, peak * .3))); x += r.uniform(10, 24)
    pts += [(W + 20, base + 30)]
    img.poly(pts, cols[0])
    for i in range(1, len(pts) - 2, 2):
        px, py = pts[i]
        img.poly([(px, py), (px + 14, base + 20), (px + 4, base + 20)], cols[1])
        if snow: img.poly([(px, py), (px + 6, py + 7), (px - 6, py + 7)], snow)

def trees(img, base, cols, n, seed=3, kind='pine', h=(18, 34)):
    r = random.Random(seed)
    for _ in range(n):
        x = r.uniform(-5, W + 5); th = r.uniform(*h); y = base + r.uniform(0, 8)
        if kind == 'pine':
            img.poly([(x, y - th), (x + th * .32, y), (x - th * .32, y)], cols[0])
            img.poly([(x, y - th), (x + th * .32, y), (x + 1, y)], cols[1])
        elif kind == 'dead':
            img.line(x, y, x, y - th, cols[0], 2)
            for k in range(4):
                yy = y - th * (.4 + k * .15); d = r.choice((-1, 1))
                img.line(x, yy, x + d * th * .3, yy - th * .2, cols[0])
        else:
            img.rect(x - 1, y - th * .4, x + 2, y, cols[2] if len(cols) > 2 else cols[1])
            img.circle(x, y - th * .6, th * .35, cols[0]); img.circle(x + th * .12, y - th * .55, th * .22, cols[1])

def bricks(img, x0, y0, x1, y1, base, line, bw=12, bh=6):
    img.rect(x0, y0, x1, y1, base)
    for y in range(y0, y1, bh):
        img.rect(x0, y, x1, y + 1, line)
        off = (y // bh) % 2 * bw // 2
        for x in range(x0 + off, x1, bw): img.rect(x, y, x + 1, y + bh, line)

def floor_tiles(img, y0, a, b, line):
    for y in range(y0, H):
        persp = (y - y0 + 4)
        for x in range(W):
            u = (x - W / 2) * 6 / persp; v = 60 / persp
            img.p[y][x] = hx(a if (int(u) + int(v * 3)) % 2 else b)
            if abs(u - round(u)) < .06 or y % max(2, int(persp / 4)) == 0: img.p[y][x] = hx(line)

def arch_window(img, x, y, w, h, sky, frame='#0c0a18', moon=None, panes=True):
    r = w / 2
    for yy in range(int(y), int(y + h)):
        for xx in range(int(x), int(x + w)):
            if yy >= y + r or (xx + .5 - x - r) ** 2 + (yy + .5 - y - r) ** 2 <= r * r:
                t = (yy - y) / h; img.put(xx, yy, mix(sky[0], sky[1], t))
    if moon: img.circle(x + w * .65, y + r * .9, max(2, w * .12), moon)
    if panes:
        img.line(x + w / 2, y + 2, x + w / 2, y + h, frame); img.line(x, y + h * .55, x + w, y + h * .55, frame)
    for yy in range(int(y) - 1, int(y + h) + 1):
        for xx in range(int(x) - 1, int(x + w) + 1):
            ins = lambda a, b: b >= y + r or (a + .5 - x - r) ** 2 + (b + .5 - y - r) ** 2 <= r * r
            if not (x <= xx < x + w and y <= yy < y + h and ins(xx, yy)):
                if any(x <= xx + dx < x + w and y <= yy + dy < y + h and ins(xx + dx, yy + dy) for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))):
                    img.put(xx, yy, frame)

def banner(img, x, y, w, h, col, emblem):
    img.rect(x - 2, y - 2, x + w + 2, y, '#5a3a20')
    img.poly([(x, y), (x + w, y), (x + w, y + h), (x + w / 2, y + h - w * .4), (x, y + h)], col, outline=mix(col, '#000000', .5))
    img.circle(x + w / 2, y + h * .4, w * .22, emblem)

def fire(img, x, y, s=1.0):
    img.glow(x, y - 4 * s, 30 * s, '#ffb050', .3)
    img.poly([(x - 7 * s, y), (x - 3 * s, y - 12 * s), (x, y - 6 * s), (x + 3 * s, y - 15 * s), (x + 7 * s, y)], '#ff7a2a')
    img.poly([(x - 4 * s, y), (x, y - 8 * s), (x + 4 * s, y)], '#ffd27a')

def candle(img, x, y):
    img.glow(x, y - 3, 14, '#ffb060', .28); img.rect(x, y, x + 2, y + 6, '#efe4c8'); img.put(x, y - 1, '#ffd27a'); img.put(x, y - 2, '#fff2b0')

def person(img, x, y, h, col, hood=False, glow=None, arms=None):
    """A simple standing silhouette, feet at (x, y)."""
    hd = h * .16
    img.poly([(x - h * .18, y), (x - h * .14, y - h * .62), (x + h * .14, y - h * .62), (x + h * .18, y)], col)
    img.circle(x, y - h * .62 - hd * .8, hd, col)
    if hood: img.poly([(x - hd * 1.3, y - h * .58), (x, y - h * .62 - hd * 2.4), (x + hd * 1.3, y - h * .58)], col)
    if glow:
        img.put(x - 1, y - h * .64 - hd, glow); img.put(x + 1, y - h * .64 - hd, glow)
    if arms: img.line(x, y - h * .5, x + arms[0], y - h * .5 + arms[1], col, 2)

def vignette(img, k=.45):
    for y in range(H):
        for x in range(W):
            d = math.hypot((x - W / 2) / (W / 2), (y - H / 2) / (H / 2))
            if d > .75 and (d > .95 or (x + y) % 2): img.p[y][x] = mix(img.p[y][x], '#000000', min(k, (d - .75) * 1.4))

def sky_scene(top, mid, low, horizon=100, n_stars=0, moon=None, sun=None):
    img = Img(); gradient(img, 0, horizon + 10, [top, mid, low]); stars(img, n_stars, horizon - 10)
    if moon: img.glow(*moon[:2], moon[2] * 3, '#9aa6e0', .3); img.circle(*moon, '#f4ecd0')
    if sun: img.glow(*sun[:2], sun[2] * 3, '#ffd890', .4); img.circle(*sun, '#fff2c0')
    return img

# ---------------- scenes ----------------
def common_room(wall, wall2, accent, emblem, extra):
    img = Img(); bricks(img, 0, 0, W, 112, wall, wall2)
    floor_tiles(img, 112, mix(wall, '#3a2a1a', .5), mix(wall, '#2a1a10', .6), '#1a120c')
    img.rect(70, 118, 170, 150, mix(accent, '#000000', .3)); img.rect(74, 121, 166, 147, accent)
    banner(img, 26, 12, 22, 44, accent, emblem); banner(img, 192, 12, 22, 44, accent, emblem)
    extra(img)
    for x in (50, 186):
        img.rect(x - 10, 92, x + 14, 116, '#4a2a1a'); img.rect(x - 8, 86, x + 12, 96, mix(accent, '#000000', .2))
    vignette(img); return img

def brasa_extra(img):
    img.rect(92, 52, 148, 112, '#3a2a24'); img.rect(98, 62, 142, 112, '#140c0a'); img.rect(88, 48, 152, 54, '#6a4a3a'); fire(img, 120, 110, 1.6)
    img.circle(120, 34, 8, '#ffb040'); img.poly([(116, 36), (120, 26), (124, 36)], '#ffe27a')
def mare_extra(img):
    for cx in (84, 156):
        img.circle(cx, 46, 15, '#0c0a18'); img.circle(cx, 46, 13, '#3a6aa8'); img.rect(cx - 13, 48, cx + 14, 60, '#1e4a7a')
        for k in range(4): img.line(cx - 12, 50 + k * 3, cx + 12, 50 + k * 3 + (k % 2), '#7ab8e0')
    img.rect(104, 26, 136, 70, '#d8c898'); img.line(108, 40, 132, 36, '#8a6a4a'); img.line(110, 56, 130, 48, '#8a6a4a'); img.circle(124, 44, 3, '#c83a3a')
def espinho_extra(img):
    r = random.Random(4)
    for _ in range(70):
        x, y = r.randrange(0, W), r.randrange(0, 100); img.put(x, y, '#2a4a2a'); img.put(x + 1, y + 1, '#2a4a2a')
        if r.random() < .3: img.circle(x, y, 1.5, '#b02a4a')
    img.rect(100, 88, 140, 100, '#e6e0d6')
    for i in range(8):
        for j in range(3): img.rect(100 + i * 5, 88 + j * 4, 105 + i * 5, 92 + j * 4, '#2a1a20' if (i + j) % 2 else '#e6e0d6')

def ballroom():
    img = Img('#1a1430'); bricks(img, 0, 0, W, 108, '#3a2a4a', '#2a1e38', 20, 10)
    for x in (18, 70, 150, 202):
        arch_window(img, x, 14, 22, 64, ('#1a2552', '#33478a'), moon='#f4ecd0' if x == 150 else None)
        img.rect(x - 4, 10, x, 84, '#8a1a2a'); img.rect(x + 22, 10, x + 26, 84, '#8a1a2a')
    for y in range(108, H):
        for x in range(W): img.p[y][x] = hx('#e8e0f0' if ((x // 12) + (y // 6)) % 2 else '#4a4060')
    for cx in (60, 120, 180):
        img.line(cx, 0, cx, 18, '#c8a84a'); img.glow(cx, 22, 26, '#fff0b0', .35)
        img.poly([(cx - 12, 20), (cx + 12, 20), (cx + 6, 28), (cx - 6, 28)], '#e8c86a', outline='#8a6a2a')
        for k in range(-10, 12, 5): candle(img, cx + k, 14)
    vignette(img); return img

def arena():
    img = sky_scene('#5a9ae0', '#9ac8f0', '#d8ecff', 70)
    for row in range(5):
        y = 40 + row * 8; img.rect(0, y, W, y + 8, ['#6a4a30', '#5a3e28'][row % 2])
        r = random.Random(row)
        for x in range(0, W, 3): img.put(x + r.randrange(2), y + 3, r.choice(['#d8643a', '#2b93a0', '#9a4c8c', '#e8c86a', '#f0e0d0']))
    for i, c in enumerate(('#d8643a', '#2b93a0', '#9a4c8c', '#d8643a', '#2b93a0', '#9a4c8c')):
        banner(img, 14 + i * 40, 24, 12, 22, c, '#e8c86a')
    img.rect(0, 80, W, 84, '#3a2a1a'); gradient(img, 84, H, ['#e8c890', '#c8a060'])
    img.poly([(30, 158), (60, 96), (180, 96), (210, 158)], '#e0c088')
    vignette(img, .3); return img

def lake():
    img = sky_scene('#3a3a7a', '#c86a7a', '#ffb87a', 84, n_stars=20)
    mountains(img, 84, 34, ('#4a3a6a', '#3a2e58'), seed=5)
    img.poly([(150, 84), (156, 50), (160, 50), (160, 40), (166, 30), (172, 40), (172, 50), (186, 50), (186, 36), (192, 26), (198, 36), (198, 84)], '#2a2244')
    for y in range(84, H):
        for x in range(W):
            src = img.get(x, 84 - (y - 84) * .8 - 1); k = .35 + (y - 84) / 160
            img.p[y][x] = mix(src, '#1a2a4a', k) if (x + y) % 5 else mix(src, '#ffd0a0', .2)
    img.rect(20, 120, 100, 124, '#5a3a24'); [img.rect(x, 124, x + 2, 140, '#3a2416') for x in range(24, 100, 16)]
    r = random.Random(6)
    for _ in range(18): img.put(r.randrange(W), r.randrange(90, 150), '#fff2a0')
    vignette(img); return img

def graveyard():
    img = sky_scene('#0a0a1e', '#1e1e44', '#3a3a6a', 110, n_stars=80, moon=(180, 34, 12))
    img.poly([(-10, 160), (-10, 110), (60, 96), (140, 100), (250, 116), (250, 160)], '#1a2a24')
    trees(img, 104, ('#0e0e18', '#0e0e18'), 6, seed=8, kind='dead', h=(30, 50))
    r = random.Random(9)
    for _ in range(14):
        x = r.uniform(10, 230); y = r.uniform(112, 150); s = r.uniform(.7, 1.3)
        img.poly([(x - 5 * s, y), (x - 5 * s, y - 10 * s), (x, y - 14 * s), (x + 5 * s, y - 10 * s), (x + 5 * s, y)], '#6a6a7a', outline='#2a2a36')
    img.poly([(110, 108), (112, 84), (118, 78), (124, 84), (126, 108)], '#8a8a9a', outline='#3a3a4a')
    for y in range(120, 160, 3):
        for x in range(0, W, 2):
            if (x + y) % 4 == 0: img.p[y][x] = mix(img.p[y][x], '#9aa0c0', .35)
    vignette(img); return img

def crystal_cave():
    img = Img('#0e0a1a'); gradient(img, 0, H, ['#120c24', '#1a1438', '#0e0a1a'])
    r = random.Random(10)
    for _ in range(26):
        x = r.uniform(0, W); y = r.choice([r.uniform(0, 30), r.uniform(100, 160)]); h = r.uniform(12, 40); up = y > 80
        col = r.choice(['#6ad8f0', '#9a6af0', '#4aa8e0'])
        tip = y - h if up else y + h
        img.glow(x, (y + tip) / 2, h * .8, col, .25)
        img.poly([(x - h * .18, y), (x, tip), (x + h * .18, y)], col, outline=mix(col, '#000000', .55))
        img.line(x - 1, y, x - 1, tip, mix(col, '#ffffff', .5))
    img.poly([(40, 150), (80, 126), (170, 124), (210, 150)], '#1a3a6a')
    for x in range(60, 190, 4): img.put(x, 136 + (x % 3), '#6ad8f0')
    vignette(img); return img

def capital():
    img = sky_scene('#5a9ae0', '#9ac8f0', '#e0f0ff', 90, sun=(40, 30, 10))
    img.poly([(80, 90), (120, 40), (160, 90)], '#8aa07a')
    for (x, w, h) in [(104, 10, 40), (116, 12, 54), (130, 10, 40)]:
        img.rect(x, 90 - h, x + w, 90, '#f4f0e8'); img.poly([(x - 2, 90 - h), (x + w / 2, 90 - h - 10), (x + w + 2, 90 - h)], '#3a6ad8')
    r = random.Random(11)
    for x in range(0, W, 18):
        h = r.uniform(18, 36)
        img.rect(x, 110 - h, x + 16, 112, '#ece6da'); img.poly([(x - 2, 110 - h), (x + 8, 100 - h), (x + 18, 110 - h)], '#3a6ad8')
        for k in range(2): img.rect(x + 3 + k * 6, 116 - h, x + 6 + k * 6, 121 - h, '#5a6a8a')
    gradient(img, 112, H, ['#c8c0b0', '#a8a090']); img.poly([(100, 112), (140, 112), (190, 160), (50, 160)], '#d8d0c0')
    vignette(img, .3); return img

def throne_room():
    img = Img(); gradient(img, 0, 110, ['#f4f0e6', '#ddd6c6'])
    for x in (20, 60, 172, 212):
        img.rect(x, 0, x + 12, 110, '#efe8da'); img.rect(x + 9, 0, x + 12, 110, '#c8c0b0'); img.rect(x - 2, 0, x + 14, 6, '#e8c86a')
    for x in (88, 140):
        img.rect(x, 0, x + 12, 50, '#e8f0ff'); img.glow(x + 6, 40, 30, '#ffffff', .3)
        banner(img, x - 26 if x == 88 else x + 18, 8, 14, 40, '#2a5ab0', '#e8c86a')
    floor_tiles(img, 110, '#e8e0d0', '#d0c8b8', '#b8ae9c')
    img.poly([(104, 110), (136, 110), (160, 160), (80, 160)], '#2a5ab0')
    img.rect(106, 60, 134, 104, '#e8c86a'); img.rect(110, 66, 130, 104, '#f8f4ec'); img.poly([(104, 60), (120, 44), (136, 60)], '#e8c86a', outline='#a8742a')
    vignette(img, .25); return img

def prison():
    img = Img(); bricks(img, 0, 0, W, 120, '#3a3a44', '#26262e', 14, 8)
    gradient(img, 120, H, ['#5a4a30', '#3a3020'])
    r = random.Random(12)
    for _ in range(120): img.put(r.randrange(W), r.randrange(122, H), '#a8904a')
    img.line(40, 30, 40, 60, '#1a1a1e', 2); img.circle(40, 62, 3, '#1a1a1e'); img.line(70, 30, 74, 58, '#1a1a1e', 2)
    fire(img, 200, 50, .6); img.rect(198, 50, 202, 64, '#5a3a20')
    for x in range(10, W, 22):
        img.rect(x, 0, x + 4, H, '#2a2a30'); img.rect(x, 0, x + 1, H, '#5a5a66')
    img.rect(0, 10, W, 14, '#2a2a30'); img.rect(0, 140, W, 144, '#2a2a30')
    vignette(img, .6); return img

def temple():
    img = sky_scene('#7ab0e0', '#c8e0f0', '#f0f4d8', 80, sun=(200, 26, 10))
    trees(img, 92, ('#2a6a3a', '#1e4a2a', '#3a2a1a'), 30, seed=13, kind='round', h=(26, 44))
    img.poly([(70, 110), (80, 60), (160, 60), (170, 110)], '#e8e2d0', outline='#8a846e')
    img.poly([(64, 62), (120, 36), (176, 62)], '#d8d2c0', outline='#8a846e')
    for x in range(84, 160, 14): img.rect(x, 66, x + 6, 110, '#f4f0e2'); img.rect(x + 4, 66, x + 6, 110, '#b8b2a0')
    for x in (30, 196):
        img.poly([(x, 110), (x + 4, 70), (x + 10, 62), (x + 16, 70), (x + 20, 110)], '#c8c2b0', outline='#6a6450'); img.circle(x + 10, 58, 6, '#c8c2b0')
    gradient(img, 110, H, ['#4a7a3a', '#2a4a24'])
    for x in range(0, W, 3): img.line(x, 110, x + 2, 100 + (x * 7) % 10, '#3a6a2a')
    vignette(img, .3); return img

def sanctum():
    img = Img('#08060e'); gradient(img, 0, H, ['#0a0614', '#140a24', '#0a0614'])
    img.glow(120, 110, 80, '#9a4ad8', .45); img.glow(120, 110, 40, '#ffd86a', .4)
    img.poly([(60, 160), (90, 112), (150, 112), (180, 160)], '#000000'); img.poly([(84, 118), (120, 108), (156, 118), (120, 128)], '#ffd86a')
    for i in range(8):
        a = i / 8 * math.tau; x = 120 + math.cos(a) * 46; y = 58 + math.sin(a) * 16
        img.poly([(x - 5, y + 4), (x - 3, y - 4), (x, y), (x + 3, y - 6), (x + 5, y + 4)], '#e8b84a', outline='#5a3a10'); img.glow(x, y, 10, '#ffd86a', .25)
    for k in range(6): img.rect(20 + k * 6, 160 - k * 8, 60 + k * 6, 168 - k * 8, '#141020'); img.rect(180 - k * 6, 160 - k * 8, 220 - k * 6, 168 - k * 8, '#141020')
    vignette(img); return img

def burned_village():
    img = sky_scene('#3a2030', '#a04a2a', '#e08a4a', 100)
    r = random.Random(14)
    for x in range(-10, W, 34):
        h = r.uniform(26, 44)
        img.poly([(x, 112), (x, 112 - h), (x + 12, 102 - h - r.uniform(0, 10)), (x + 26, 112 - h), (x + 26, 112)], '#1a1210')
        img.rect(x + 8, 112 - h * .5, x + 14, 112, '#ff7a2a' if r.random() < .4 else '#2a1a14')
    for _ in range(14):
        cx = r.uniform(0, W)
        for k in range(10): img.circle(cx + k * 2, 90 - k * 8, 6 + k, mix('#4a3a3a', '#a04a2a', k / 14))
    gradient(img, 112, H, ['#3a2a20', '#1e1410'])
    for _ in range(60): img.put(r.randrange(W), r.randrange(0, 150), '#ffb050')
    vignette(img); return img

def dark_forest():
    img = Img(); gradient(img, 0, H, ['#0c0618', '#1e1036', '#120a20'])
    r = random.Random(15)
    for layer, col in ((0, '#2a1a40'), (1, '#1a0e2a'), (2, '#0c0614')):
        for _ in range(9):
            x = r.uniform(-10, W + 10); base = 150 + layer * 4
            img.poly([(x - 6 - layer * 2, base), (x - 2, 20), (x + 3, 20), (x + 6 + layer * 2, base)], col)
            for k in range(3):
                yy = r.uniform(30, 100); d = r.choice((-1, 1)); img.line(x, yy, x + d * 26, yy - 14, col, 2 + layer)
    for y in range(90, H, 2):
        for x in range(0, W, 2):
            if (x + y) % 6 == 0: img.p[y][x] = mix(img.p[y][x], '#9a6ad8', .4)
    for _ in range(6):
        x, y = r.uniform(20, 220), r.uniform(70, 120); img.put(x, y, '#ffe040'); img.put(x + 4, y, '#ffe040')
    vignette(img); return img

def ship():
    img = sky_scene('#5a9ae0', '#a8d0f0', '#e8f4ff', 92)
    gradient(img, 92, 120, ['#3a7ab0', '#2a5a90'])
    for y in range(92, 120, 3):
        for x in range(0, W, 7): img.put(x + y % 5, y, '#a8d8f0')
    img.poly([(-10, 160), (-10, 116), (250, 104), (250, 160)], '#7a5030')
    for x in range(0, W, 12): img.line(x, 112 - x * .05, x + 30, 160, '#5a3820')
    img.rect(110, 0, 116, 116, '#5a3820'); img.rect(60, 22, 170, 24, '#4a3018')
    img.poly([(70, 24), (160, 24), (166, 84), (64, 84)], '#f4ece0', outline='#a89a84'); img.line(74, 56, 158, 56, '#d8ccb8')
    img.line(116, 0, 230, 104, '#3a2a1a'); img.line(110, 0, 10, 110, '#3a2a1a')
    for (x, y) in ((40, 30), (52, 26), (190, 40)): img.put(x, y, '#ffffff'); img.put(x - 1, y - 1, '#ffffff'); img.put(x + 1, y - 1, '#ffffff')
    vignette(img, .3); return img

def stable():
    img = Img(); gradient(img, 0, H, ['#8a5a30', '#6a4224'])
    for x in range(0, W, 10): img.rect(x, 0, x + 1, 120, '#4a2c16')
    img.rect(0, 30, W, 34, '#4a2c16'); gradient(img, 120, H, ['#c8a050', '#a07a38'])
    for i, x in enumerate((20, 90, 160)):
        img.rect(x, 60, x + 60, 120, '#5a3820'); img.rect(x + 2, 62, x + 58, 118, '#3a2414')
        hc = ('#8a5a3a', '#e8e0d0', '#2a2020')[i]
        img.poly([(x + 22, 84), (x + 26, 66), (x + 34, 62), (x + 40, 70), (x + 38, 90), (x + 30, 96)], hc, outline='#1a1008')
        img.put(x + 30, 70, '#000000')
    for x in range(10, W, 46): img.rect(x, 124, x + 24, 140, '#e0c070'); img.line(x, 128, x + 24, 128, '#b89040')
    img.glow(120, 10, 60, '#ffe0a0', .25)
    vignette(img, .35); return img

def rope_bridge():
    img = sky_scene('#7ab0e0', '#c0d8ec', '#e8f0f4', 120)
    img.poly([(-10, 160), (-10, 30), (40, 40), (70, 160)], '#5a5a6a'); img.poly([(250, 160), (250, 26), (196, 44), (170, 160)], '#4a4a5a')
    img.rect(110, 40, 126, 160, '#c8e0f0'); img.rect(114, 40, 122, 160, '#ffffff')
    for y in range(110, 160, 2):
        for x in range(60, 190): img.p[y][x] = mix(img.p[y][x], '#ffffff', .25 if (x + y) % 3 else .1)
    for i in range(41):
        t = i / 40; x = 46 + t * 150; y = 70 + math.sin(t * math.pi) * 16
        img.rect(x, y, x + 3, y + 2, '#8a5a30')
    for k in (0, -10):
        pts = [(46 + t / 40 * 150, 70 + k + math.sin(t / 40 * math.pi) * 16) for t in range(41)]
        for (a, b) in zip(pts, pts[1:]): img.line(a[0], a[1], b[0], b[1], '#5a3a20')
    vignette(img, .3); return img

def alchemy():
    img = Img(); bricks(img, 0, 0, W, 116, '#4a4a52', '#34343c', 16, 8); gradient(img, 116, H, ['#3a3430', '#2a2420'])
    r = random.Random(16)
    for sy in (20, 46, 72):
        img.rect(10, sy, 90, sy + 3, '#6a4a2a'); img.rect(150, sy, 230, sy + 3, '#6a4a2a')
        for x in list(range(14, 86, 9)) + list(range(154, 226, 9)):
            c = r.choice(['#d83a3a', '#3a7ad8', '#4ab03a', '#9a4ad8', '#e8b84a'])
            img.rect(x, sy - 10, x + 6, sy, '#c8e0e8'); img.rect(x, sy - 6, x + 6, sy, c); img.rect(x + 2, sy - 13, x + 4, sy - 10, '#c8e0e8')
    img.glow(120, 104, 40, '#6af08a', .35); img.poly([(96, 96), (144, 96), (138, 126), (102, 126)], '#2a2a30', outline='#141418')
    img.rect(98, 92, 142, 98, '#6af08a')
    for k in range(6): img.circle(110 + k * 4, 90 - (k % 3) * 4, 2, '#a8ffb8')
    fire(img, 120, 132, .7)
    img.rect(160, 110, 236, 118, '#6a4a2a'); img.rect(170, 104, 190, 110, '#efe2b8')
    vignette(img, .4); return img

def council():
    img = Img(); bricks(img, 0, 0, W, 104, '#5a5260', '#46404c', 18, 9)
    arch_window(img, 100, 10, 40, 70, ('#d84a4a', '#3a7ad8'), frame='#141018')
    for (x, y, c) in ((110, 30, '#e8b84a'), (128, 40, '#4ab03a'), (116, 56, '#9a4ad8')): img.circle(x, y, 5, c)
    img.glow(120, 70, 60, '#fff0d0', .2); floor_tiles(img, 104, '#6a6070', '#585060', '#3a3444')
    img.poly([(60, 130), (90, 112), (150, 112), (180, 130), (150, 146), (90, 146)], '#7a7280', outline='#3a3444')
    for (x, c) in ((70, '#d8643a'), (120, '#2b93a0'), (170, '#9a4c8c')):
        img.rect(x - 10, 84, x + 10, 116, '#4a3020'); img.rect(x - 7, 88, x + 7, 110, c)
    vignette(img, .35); return img

# ---------------- cutscenes ----------------
def cg_oath():
    img = Img(); gradient(img, 0, 110, ['#8a7a60', '#c8b890']); floor_tiles(img, 110, '#b8a888', '#a89878', '#7a6a50')
    for x in (30, 196): arch_window(img, x, 10, 20, 60, ('#fff0c0', '#f8e0a0'), frame='#6a5a40')
    img.glow(120, 40, 50, '#fff0c0', .3)
    for (x, c, d) in ((70, '#d8643a', 1), (120, '#2b93a0', 0), (170, '#9a4c8c', -1)):
        person(img, x, 140, 70, mix(c, '#1a1010', .35))
        img.line(x + d * -4, 96, 120 - d * 4, 52, '#e8ecf4', 1); img.line(x + d * -4 + 1, 96, 121 - d * 4, 52, '#9aa0b0', 1)
    img.glow(120, 52, 14, '#ffffff', .6); vignette(img, .3); return img

def cg_ball():
    img = ballroom()
    r = random.Random(20)
    for i in range(6):
        x = 30 + i * 36; y = 150 - (i % 2) * 6
        person(img, x, y, 46, r.choice(['#5a2a4a', '#2a3a6a', '#6a3a2a', '#2a5a4a'])); person(img, x + 9, y, 42, r.choice(['#e8c0d0', '#c8d8f0', '#f0e0b0']))
    return img

def cg_tourney():
    img = arena()
    person(img, 96, 140, 60, '#a8461e', arms=(18, -10)); person(img, 146, 140, 60, '#1b5c68', arms=(-18, -12))
    img.line(110, 106, 132, 98, '#e8ecf4'); img.glow(121, 102, 8, '#ffffff', .6); return img

def cg_betrayal():
    img = Img(); bricks(img, 0, 0, W, 120, '#2a2430', '#1c1822', 16, 8); gradient(img, 120, H, ['#1a1420', '#0c0a10'])
    img.glow(120, 70, 50, '#b03a3a', .25)
    person(img, 120, 140, 76, '#120c10'); img.rect(114, 80, 126, 84, '#f0f0f0'); img.put(120, 86, '#d82a3a')
    for x in (60, 84, 156, 180): person(img, x, 132, 60, '#2a2630', hood=True, glow='#c88aff')
    vignette(img, .5); return img

def cg_elara():
    img = Img(); gradient(img, 0, H, ['#0a0614', '#1a1030', '#0a0614'])
    img.glow(120, 70, 70, '#ffd86a', .45)
    for i in range(16):
        a = i / 16 * math.tau; x = 120 + math.cos(a) * 52; y = 74 + math.sin(a) * 22
        img.put(x, y, '#ffe8a0'); img.put(x + 1, y, '#ffd86a'); img.put(x, y + 1, '#ffd86a')
    person(img, 120, 118, 64, '#f4f0e8', hood=True, glow='#ffd040')
    for y in range(118, 140, 3): img.put(120 + (y % 5) - 2, y, '#ffe8a0')
    vignette(img, .5); return img

def cg_mourning():
    img = Img(); gradient(img, 0, H, ['#0c0a16', '#1a1428', '#0c0a16'])
    arch_window(img, 104, 12, 32, 56, ('#2a3a7a', '#3a2a5a'), frame='#0a0812')
    for row in range(3):
        for i in range(7):
            x = 24 + i * 32 + row * 8; y = 120 + row * 14
            person(img, x, y, 40, '#141020', hood=True); candle(img, x + 5, y - 22)
    vignette(img, .5); return img

def cg_departure():
    img = sky_scene('#3a4a8a', '#c86a7a', '#ffbe7a', 96, sun=(60, 92, 12))
    mountains(img, 100, 30, ('#5a4a7a', '#4a3a6a'), seed=21)
    img.poly([(170, 100), (172, 70), (180, 66), (184, 76), (194, 60), (200, 74), (206, 100)], '#2a2034')
    gradient(img, 100, H, ['#6a5a4a', '#3a3028']); img.poly([(110, 100), (126, 100), (190, 160), (40, 160)], '#a08a6a')
    for i, x in enumerate((96, 108, 120, 132, 144)): person(img, x, 150 - i % 2 * 2, 34, '#1a1420')
    vignette(img, .35); return img

def cg_crown_end():
    img = Img(); gradient(img, 0, H, ['#120a1e', '#2a1a3a', '#120a1e'])
    for i in range(14):
        a = i / 14 * math.tau
        img.line(120, 70, 120 + math.cos(a) * 140, 70 + math.sin(a) * 140, '#fff0b0')
    img.glow(120, 70, 60, '#ffffff', .6); img.glow(120, 70, 30, '#ffe8a0', .7)
    for (x, y) in ((104, 64), (136, 62), (112, 80), (130, 82)): img.poly([(x - 4, y + 3), (x - 2, y - 3), (x, y), (x + 2, y - 4), (x + 4, y + 3)], '#e8b84a', outline='#5a3a10')
    img.rect(96, 110, 144, 130, '#2a2030'); img.rect(92, 106, 148, 112, '#3a3044')
    for x in (50, 74, 166, 190): person(img, x, 150, 40, '#0c0810', arms=(8 if x < 120 else -8, -14))
    return img

SCENES = {'sala_comum_brasa': lambda: common_room('#6a3a2a', '#4a2418', '#c8502a', '#ffb040', brasa_extra),
          'sala_comum_mare': lambda: common_room('#2a4a5a', '#1a3440', '#2b8a94', '#e8ecf4', mare_extra),
          'sala_comum_espinho': lambda: common_room('#4a3446', '#32222f', '#7a3a72', '#d8dce8', espinho_extra),
          'salao_baile': ballroom, 'arena_torneio': arena, 'lago': lake, 'cemiterio': graveyard, 'caverna_cristal': crystal_cave,
          'cidade_capital': capital, 'palacio_trono': throne_room, 'prisao': prison, 'templo_antigo': temple, 'santuario_coroa': sanctum,
          'vila_queimada': burned_village, 'floresta_sombria': dark_forest, 'navio': ship, 'estabulo': stable, 'ponte_suspensa': rope_bridge,
          'oficina_alquimia': alchemy, 'sala_conselho': council}
CUTS = {'cg_juramento': cg_oath, 'cg_baile': cg_ball, 'cg_torneio': cg_tourney, 'cg_traicao': cg_betrayal, 'cg_elara': cg_elara,
        'cg_luto': cg_mourning, 'cg_partida': cg_departure, 'cg_coroa_final': cg_crown_end}

def main():
    listed = os.path.join(REV, 'provisorios_cenarios.json')
    before = set(json.load(open(listed))) if os.path.exists(listed) else set()
    made, tiles = [], []
    for kind, table in (('cenarios', SCENES), ('cenas', CUTS)):
        os.makedirs(os.path.join(OUT, kind), exist_ok=True)
        for k, fn in table.items():
            path = os.path.join(OUT, kind, f'{k}.png')
            if os.path.exists(path) and k not in before: continue  # the AI made it
            img = fn().p; save(path, img); made.append(k); tiles.append(img)
            if kind == 'cenarios' and k in NIGHT:
                os.makedirs(os.path.join(OUT, 'cenarios_noite'), exist_ok=True)
                n = night(img); save(os.path.join(OUT, 'cenarios_noite', f'{k}_noite.png'), n); tiles.append(n)
    if tiles: save(os.path.join(REV, 'provisorios_cenarios.png'), scale(sheet(tiles, 4), 2))
    json.dump(sorted(made), open(listed, 'w'), indent=1)
    print(len(made), 'cenários e cenas provisórios')

if __name__ == '__main__':
    main()
