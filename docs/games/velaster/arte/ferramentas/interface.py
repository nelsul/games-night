"""Interface pieces and simple scenes drawn in code (no AI quota):
the parchment dialogue box, one name plate per house, and two transition skies (night, dawn), 240x160.

Run: python3 -I interface.py   -> pixel/interface/*.png, pixel/cenarios/ceu_*.png
"""
import math, os, random, sys
HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from encaixar import OUT, save  # noqa: E402

def hx(c): c = c.lstrip('#'); return (int(c[0:2], 16), int(c[2:4], 16), int(c[4:6], 16))
def mix(a, b, t): return tuple(round(a[i] + (b[i] - a[i]) * t) for i in range(3))

def box(w, h):
    img = [[None] * w for _ in range(h)]
    for y in range(h):
        for x in range(w):
            edge = min(x, y, w - 1 - x, h - 1 - y)
            corner = (x in (0, w - 1)) and (y in (0, h - 1))
            if corner: continue
            img[y][x] = hx(['#2a1a10', '#e2c36a', '#f6eedb'][min(edge, 2)])
            if edge >= 2 and y >= h - 4: img[y][x] = hx('#e6d8b8')
    return img

def plate(base, light, shade):
    w, h = 42, 12; img = [[hx('#2a1a10')] * w for _ in range(h)]
    for y in range(1, h - 1):
        for x in range(1, w - 1):
            img[y][x] = hx(light) if y <= 2 else hx(shade) if y >= h - 3 else hx(base)
    img[0][0] = img[0][w - 1] = img[h - 1][0] = img[h - 1][w - 1] = None
    return img

def sky(top, mid, low, seed, moon=None, sun=None, stars=0, clouds=0):
    rnd = random.Random(seed); W, H = 240, 160
    stops = [hx(top), hx(mid), hx(low)]
    img = []
    for y in range(H):
        t = y / (H - 1) * 2; i = min(1, int(t)); f = t - i
        row = []
        for x in range(W):
            # ordered dither between the two nearest bands, 6 steps
            lvl = round(f * 6) / 6
            c = mix(stops[i], stops[i + 1], lvl if ((x + y) % 2 == 0 or lvl in (0, 1)) else max(0, lvl - 1 / 6))
            row.append(c)
        img.append(row)
    for _ in range(stars):
        x, y = rnd.randrange(W), rnd.randrange(int(H * .7)); img[y][x] = hx('#dfe6ff' if rnd.random() < .6 else '#9aa6e0')
        if rnd.random() < .08:
            for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1)):
                if 0 <= x + dx < W and 0 <= y + dy < H: img[y + dy][x + dx] = hx('#7a86c8')
    for cx, cy, r, col, halo in ([moon] if moon else []) + ([sun] if sun else []):
        for y in range(max(0, cy - r - 8), min(H, cy + r + 9)):
            for x in range(max(0, cx - r - 8), min(W, cx + r + 9)):
                d = math.hypot(x - cx, y - cy)
                if d <= r: img[y][x] = hx(col)
                elif d <= r + 6 and (x + y) % 2 == 0: img[y][x] = mix(img[y][x], hx(halo), .5)
    for _ in range(clouds):
        cx, cy, L = rnd.randrange(-20, W), rnd.randrange(int(H * .35), int(H * .8)), rnd.randrange(30, 70)
        for k in range(L):
            x = cx + k; th = round(4 * math.sin(math.pi * k / L)) + 1
            for y in range(cy - th, cy + 1):
                if 0 <= x < W and 0 <= y < H: img[y][x] = hx('#ffd6c0') if y == cy - th else hx('#f2a8a0')
            if 0 <= x < W and 0 <= cy + 1 < H: img[cy + 1][x] = hx('#c87a8a')
    return img

if __name__ == '__main__':
    d = os.path.join(OUT, 'interface'); os.makedirs(d, exist_ok=True); os.makedirs(os.path.join(OUT, 'cenarios'), exist_ok=True)
    save(os.path.join(d, 'caixa_dialogo.png'), box(232, 42))
    for name, cols in {'brasa': ('#c8502a', '#f08040', '#88321a'), 'mare': ('#2b8a94', '#3fb2b2', '#1b5c68'),
                       'espinho': ('#7a3a72', '#a85a9a', '#4e1e4a'), 'neutro': ('#4a4560', '#6a6488', '#2e2a40')}.items():
        save(os.path.join(d, f'plaquinha_{name}.png'), plate(*cols))
    save(os.path.join(OUT, 'cenarios', 'ceu_noite.png'), sky('#0c0a1e', '#1c2152', '#3a3f7a', 4, moon=(176, 38, 11, '#f4ecd0', '#8c96c8'), stars=150))
    save(os.path.join(OUT, 'cenarios', 'ceu_amanhecer.png'), sky('#3a4a8a', '#c86a7a', '#ffbe7a', 5, sun=(70, 128, 16, '#fff2c0', '#ffd890'), stars=12, clouds=7))
    print('ok: caixa_dialogo, 4 plaquinhas, ceu_noite, ceu_amanhecer')
