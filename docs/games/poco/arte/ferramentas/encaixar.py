"""Turns the AI sources in raw/ into the pixel-art sprites the game serves (web/static/games/poco/sprites/):
the flat background is cut out, the figure is brought down to a real pixel grid (catalogo.json says how big each one
may be), its colors are reduced to one small palette and it gets a dark outline, so it reads on the dungeon wall.
Heroes are mirrored when the source looks left ("espelha"), since they face the enemy on the right.

Only the standard library and macOS's sips (to read the JPEGs). A review sheet goes to revisao/folha.png, and the
size of every figure to web/src/lib/games/poco/art/sprites.json, so the screen can keep them in scale with each other.

Run: python3 -I encaixar.py [id ...]     (with ids, only those sprites)
"""
import json, os, random, struct, subprocess, sys, tempfile, zlib

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))            # docs/games/poco/arte
RAW, REV = os.path.join(ROOT, 'raw'), os.path.join(ROOT, 'revisao')             # local only (see .gitignore)
WEB = os.path.join(ROOT, '..', '..', '..', '..', 'web')
OUT = os.path.join(WEB, 'static', 'games', 'poco', 'sprites')
SIZES = os.path.join(WEB, 'src', 'lib', 'games', 'poco', 'art', 'sprites.json')
cat = json.load(open(os.path.join(ROOT, 'catalogo.json')))
TMP = tempfile.mkdtemp()
ONLY = set(sys.argv[1:])
COLORS = 28
OUTLINE = (20, 14, 12)

def load(path):
    bmp = os.path.join(TMP, 'x.bmp')
    subprocess.run(['sips', '-s', 'format', 'bmp', path, '--out', bmp], check=True, capture_output=True)
    b = open(bmp, 'rb').read()
    off = struct.unpack_from('<I', b, 10)[0]; w, h = struct.unpack_from('<ii', b, 18); bpp = struct.unpack_from('<H', b, 28)[0]
    step = bpp // 8; stride = (w * step + 3) & ~3; flip = h > 0; h = abs(h)
    rows = []
    for y in range(h):
        r = b[off + (h - 1 - y if flip else y) * stride:]
        rows.append([(r[x * step + 2], r[x * step + 1], r[x * step]) for x in range(w)])
    return w, h, rows

def save(path, rows):
    """rows of (r,g,b) or None (transparent) -> RGBA PNG"""
    h, w = len(rows), len(rows[0])
    raw = b''.join(b'\x00' + bytes(v for c in row for v in ((*c, 255) if c else (0, 0, 0, 0))) for row in rows)
    def chunk(t, d): return struct.pack('>I', len(d)) + t + d + struct.pack('>I', zlib.crc32(t + d) & 0xffffffff)
    open(path, 'wb').write(b'\x89PNG\r\n\x1a\n' + chunk(b'IHDR', struct.pack('>IIBBBBB', w, h, 8, 6, 0, 0, 0)) + chunk(b'IDAT', zlib.compress(raw, 9)) + chunk(b'IEND', b''))

def is_bg(c, kind):
    """The flat background and the shadow the model likes to paint on it: by hue, so darker patches count too."""
    r, g, b = c
    if kind == 'green': return g > 70 and g > r * 1.3 and g > b * 1.3
    if kind == 'magenta': return r > 110 and b > 90 and r > g * 1.7 and b > g * 1.5
    if kind == 'blue': return b > 90 and b > r * 1.5 and b > g * 1.35
    raise SystemExit(f'unknown background {kind}')

def d2(a, b): return (a[0] - b[0]) ** 2 + (a[1] - b[1]) ** 2 + (a[2] - b[2]) ** 2

def kmeans(px, k, it=10):
    uniq = list(set(px))
    if len(uniq) <= k: return uniq
    rnd = random.Random(3); cs = rnd.sample(uniq, k)
    for _ in range(it):
        sums = [[0, 0, 0, 0] for _ in cs]
        for p in px:
            i = min(range(len(cs)), key=lambda j: d2(p, cs[j]))
            s = sums[i]; s[0] += p[0]; s[1] += p[1]; s[2] += p[2]; s[3] += 1
        cs = [(s[0] // s[3], s[1] // s[3], s[2] // s[3]) if s[3] else c for s, c in zip(sums, cs)]
    return cs

def sprite(p):
    w, h, rows = load(os.path.join(RAW, p['id'] + '.jpg'))
    kind = p['fundo']
    solid = [[not is_bg(c, kind) for c in row] for row in rows]
    # The figure's box, ignoring lone specks: rows and columns with a real run of figure pixels.
    xs = [x for x in range(w) if sum(solid[y][x] for y in range(h)) >= 4]
    ys = [y for y in range(h) if sum(solid[y]) >= 4]
    x0, x1, y0, y1 = min(xs), max(xs) + 1, min(ys), max(ys) + 1
    cell = max((x1 - x0) / p['largo'], (y1 - y0) / p['alto'])
    gw, gh = max(1, round((x1 - x0) / cell)), max(1, round((y1 - y0) / cell))
    grid = [[None] * gw for _ in range(gh)]
    for gy in range(gh):
        ya, yb = int(y0 + gy * cell), max(int(y0 + (gy + 1) * cell), int(y0 + gy * cell) + 1)
        for gx in range(gw):
            xa, xb = int(x0 + gx * cell), max(int(x0 + (gx + 1) * cell), int(x0 + gx * cell) + 1)
            fig = [rows[y][x] for y in range(ya, min(yb, h)) for x in range(xa, min(xb, w)) if solid[y][x]]
            if len(fig) * 2 < (yb - ya) * (xb - xa): continue
            # The color most of the cell agrees on, not a blur of all of them: that keeps pixels crisp.
            buckets = {}
            for c in fig: buckets.setdefault((c[0] >> 4, c[1] >> 4, c[2] >> 4), []).append(c)
            best = max(buckets.values(), key=len)
            grid[gy][gx] = tuple(sum(c[i] for c in best) // len(best) for i in range(3))
    # Islands of a few pixels away from the figure are noise from the background.
    seen = [[False] * gw for _ in range(gh)]
    for sy in range(gh):
        for sx in range(gw):
            if grid[sy][sx] is None or seen[sy][sx]: continue
            comp, todo = [], [(sx, sy)]; seen[sy][sx] = True
            while todo:
                x, y = todo.pop(); comp.append((x, y))
                for nx, ny in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
                    if 0 <= nx < gw and 0 <= ny < gh and grid[ny][nx] is not None and not seen[ny][nx]:
                        seen[ny][nx] = True; todo.append((nx, ny))
            if len(comp) < 8:
                for x, y in comp: grid[y][x] = None
    pal = kmeans([c for row in grid for c in row if c], COLORS)
    grid = [[min(pal, key=lambda q: d2(c, q)) if c else None for c in row] for row in grid]
    if p.get('espelha'): grid = [row[::-1] for row in grid]
    # One pixel of room all around, and a dark outline on it.
    gw += 2; gh += 2
    grid = [[None] * gw] + [[None] + row + [None] for row in grid] + [[None] * gw]
    out = [row[:] for row in grid]
    for y in range(gh):
        for x in range(gw):
            if grid[y][x] is None and any(0 <= x + dx < gw and 0 <= y + dy < gh and grid[y + dy][x + dx] is not None
                                          for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))):
                out[y][x] = OUTLINE
    return out

def sheet(done):
    """Every sprite three times its size on the dungeon's brown, to look at them all at once."""
    z, pad, bg = 3, 8, (58, 46, 36)
    per_row = 8
    cw = max(len(g[0]) for _, g in done) * z + pad * 2; ch = max(len(g) for _, g in done) * z + pad * 2
    lines = -(-len(done) // per_row)
    img = [[bg] * (cw * per_row) for _ in range(ch * lines)]
    for i, (_, g) in enumerate(done):
        ox, oy = (i % per_row) * cw + pad, (i // per_row) * ch + ch - pad - len(g) * z
        for y, row in enumerate(g):
            for x, c in enumerate(row):
                if c:
                    for dy in range(z):
                        for dx in range(z): img[oy + y * z + dy][ox + x * z + dx] = c
    os.makedirs(REV, exist_ok=True)
    save(os.path.join(REV, 'folha.png'), img)

def main():
    os.makedirs(OUT, exist_ok=True)
    done = []
    for sub in ('itens', 'dados'): os.makedirs(os.path.join(OUT, sub), exist_ok=True)
    # Armor icons and dice icons go to their own folders; a die's file drops the "dado-" of its catalog id.
    items = {p['id'] for p in cat['itens'] + cat['dados']}
    for p in cat['herois'] + cat['inimigos'] + cat['itens'] + cat['dados']:
        if not os.path.exists(os.path.join(RAW, p['id'] + '.jpg')): continue
        if ONLY and p['id'] not in ONLY: continue
        g = sprite(p)
        name = p['id'] + '.png'
        if p['id'].startswith('dado-'): where = os.path.join(OUT, 'dados', name[5:])
        else: where = os.path.join(OUT, 'itens' if p['id'] in items else '', name)
        save(where, g)
        done.append((p['id'], g))
        print(f"{p['id']}: {len(g[0])}x{len(g)}")
    if done: sheet(done)
    # Sizes of the figures (not the item icons), merged into what is already there when only some were redone.
    try: sizes = json.load(open(SIZES))
    except Exception: sizes = {}
    sizes.update({i: [len(g[0]), len(g)] for i, g in done if i not in items})
    with open(SIZES, 'w') as f: f.write(json.dumps(dict(sorted(sizes.items())), separators=(',', ':')) + '\n')

if __name__ == '__main__':
    main()
