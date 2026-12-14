"""Turns the AI sources in raw/ into real pixel art in pixel/:
- portraits 96x80, transparent background, one 24-colour palette per character shared by all its expressions,
  a dark outline around the silhouette;
- backgrounds and cutscenes 240x160 with 32 colours, plus night versions of some day scenes (colour-graded here, no AI);
- review sheets in revisao/.

Run: python3 -I encaixar.py
"""
import json, os, random, struct, subprocess, tempfile, zlib

ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))            # docs/games/velaster/arte
RAW, REV = os.path.join(ROOT, 'raw'), os.path.join(ROOT, 'revisao')             # local only (see .gitignore)
OUT = os.path.join(ROOT, '..', '..', '..', '..', 'web', 'static', 'games', 'velaster')  # what the game serves
cat = json.load(open(os.path.join(ROOT, 'catalogo.json')))
TMP = tempfile.mkdtemp()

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

def d2(a, b): return (a[0] - b[0]) ** 2 + (a[1] - b[1]) ** 2 + (a[2] - b[2]) ** 2

def kmeans(px, k, it=12):
    rnd = random.Random(3); cs = rnd.sample(px, k)
    for _ in range(it):
        acc = [[0, 0, 0, 0] for _ in range(k)]
        for p in px:
            i = min(range(k), key=lambda j: d2(p, cs[j])); a = acc[i]
            a[0] += p[0]; a[1] += p[1]; a[2] += p[2]; a[3] += 1
        cs = [(a[0] / a[3], a[1] / a[3], a[2] / a[3]) if a[3] else cs[j] for j, a in enumerate(acc)]
    return [tuple(round(v) for v in c) for c in cs]

def chroma(ref):
    """The model drew a flat saturated backdrop (green), as asked, rather than a gray one."""
    return max(ref) - min(ref) > 80

def bg_mask(w, h, rows, tol=34):
    """Flood fill from the borders over pixels close to the border's main colour. With a saturated
    backdrop, large patches of it that the figure encloses (between a ponytail and the neck, say)
    are background too. Returns the mask and the backdrop colour."""
    edge = [rows[0][x] for x in range(w)] + [rows[h - 1][x] for x in range(w)] + [rows[y][0] for y in range(h)] + [rows[y][w - 1] for y in range(h)]
    edge.sort(key=lambda c: c[0] + c[1] + c[2]); ref = edge[len(edge) // 2]
    t2 = tol * tol; mask = [[False] * w for _ in range(h)]
    stack = [(x, 0) for x in range(w)] + [(x, h - 1) for x in range(w)] + [(0, y) for y in range(h)] + [(w - 1, y) for y in range(h)]
    while stack:
        x, y = stack.pop()
        if 0 <= x < w and 0 <= y < h and not mask[y][x] and d2(rows[y][x], ref) < t2:
            mask[y][x] = True; stack += [(x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)]
    if chroma(ref):
        seen = [[False] * w for _ in range(h)]
        for sy in range(h):
            for sx in range(w):
                if mask[sy][sx] or seen[sy][sx] or d2(rows[sy][sx], ref) >= t2: continue
                comp, stack = [], [(sx, sy)]; seen[sy][sx] = True
                while stack:
                    x, y = stack.pop(); comp.append((x, y))
                    for nx, ny in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
                        if 0 <= nx < w and 0 <= ny < h and not seen[ny][nx] and not mask[ny][nx] and d2(rows[ny][nx], ref) < t2:
                            seen[ny][nx] = True; stack.append((nx, ny))
                if len(comp) >= w * h // 1500:  # a real hole, not a green detail
                    for x, y in comp: mask[y][x] = True
    return mask, ref

# Expressions that bring colours the neutral face doesn't have: a state for everyone (Elara's glowing eyes
# and runes) or one portrait's face, '<id>_<state>' (teeth on a face whose neutral mouth is closed).
NOVAS_CORES = {'desperta',
               # Dario's base palette has no white: eye whites and teeth came out amber.
               'dario', 'dario_sorriso', 'dario_bravo', 'dario_triste', 'dario_surpreso', 'dario_determinado'}

def extra(estado, w, h, rows, mask, pal, ref, far=45, n=3, nome=''):
    """Up to n colours of this expression that the character's palette can't show (never the
    backdrop's own tint, which lingers on the silhouette's edge)."""
    if estado not in NOVAS_CORES and nome not in NOVAS_CORES: return []
    fg = [rows[y][x] for y in range(0, h, 2) for x in range(0, w, 2) if not mask[y][x]]
    out = [c for c in fg if min(d2(c, q) for q in pal) > far * far and not (chroma(ref) and d2(c, ref) < 150 * 150)]
    if len(out) < max(n, len(fg) // 300): return []
    return kmeans(random.Random(2).sample(out, min(3000, len(out))), n)

def defringe(img, ref, tol=75):
    """Drops cells on the silhouette's edge whose colour is still close to a saturated backdrop:
    the anti-aliased fringe the snap would otherwise keep as stray green pixels."""
    if not chroma(ref): return img
    h, w = len(img), len(img[0]); t2 = tol * tol
    for _ in range(2):
        out = [list(r) for r in img]
        for y in range(h):
            for x in range(w):
                c = img[y][x]
                if c and d2(c, ref) < t2 and any(not (0 <= x + dx < w and 0 <= y + dy < h) or img[y + dy][x + dx] is None
                                                  for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))):
                    out[y][x] = None
        img = out
    return img

def snap(rows, box, gw, gh, pal, mask=None):
    x0, y0, x1, y1 = box; cw = (x1 - x0) / gw; ch = (y1 - y0) / gh
    near = {}
    def idx(p):
        if p not in near: near[p] = min(range(len(pal)), key=lambda j: d2(p, pal[j]))
        return near[p]
    out = []
    for gy in range(gh):
        line = []
        for gx in range(gw):
            votes = {}
            for sy in range(5):
                for sx in range(5):
                    x = int(x0 + (gx + (sx + .5) / 5) * cw); y = int(y0 + (gy + (sy + .5) / 5) * ch)
                    i = -1 if mask and mask[y][x] else idx(rows[y][x]); votes[i] = votes.get(i, 0) + 1
            best = max(votes, key=votes.get)
            line.append(None if best == -1 else pal[best])
        out.append(line)
    return out

def outline(img, col=(20, 16, 32)):
    h, w = len(img), len(img[0]); out = [list(r) for r in img]
    for y in range(h):
        for x in range(w):
            if img[y][x] is None and any(0 <= x + dx < w and 0 <= y + dy < h and img[y + dy][x + dx] for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1))):
                out[y][x] = col
    return out

def night(img):
    """Moonlit grade: darker, bluer, highlights cooled; applied per colour so the pixel art stays crisp."""
    def g(c):
        if c is None: return None
        r, gg, b = c; lum = .3 * r + .59 * gg + .11 * b
        return (round(r * .32 + lum * .05 + 10), round(gg * .38 + lum * .08 + 14), round(min(255, b * .62 + lum * .18 + 40)))
    return [[g(c) for c in row] for row in img]

def scale(img, s, bg=(28, 24, 40)):
    return [[(img[y // s][x // s] or bg) for x in range(len(img[0]) * s)] for y in range(len(img) * s)]

def sheet(tiles, cols, gap=6, bg=(28, 24, 40)):
    tw = max(len(t[0]) for t in tiles); th = max(len(t) for t in tiles)
    rows_n = (len(tiles) + cols - 1) // cols
    W = cols * tw + (cols + 1) * gap; H = rows_n * th + (rows_n + 1) * gap
    img = [[bg] * W for _ in range(H)]
    for i, t in enumerate(tiles):
        ox = gap + (i % cols) * (tw + gap); oy = gap + (i // cols) * (th + gap)
        for y, row in enumerate(t):
            for x, c in enumerate(row):
                img[oy + y][ox + x] = c or (58, 54, 80)
    return img

def main():
    for d in ('retratos', 'cenarios', 'cenas', 'cenarios_noite'): os.makedirs(os.path.join(OUT, d), exist_ok=True)
    os.makedirs(REV, exist_ok=True)
    report = {'retratos': [], 'cenarios': [], 'cenas': [], 'faltando': []}
    # portraits
    rows_for_sheet = []
    for p in cat['retratos']:
        base = os.path.join(RAW, 'retratos', f"{p['id']}.jpg")
        if not os.path.exists(base): report['faltando'].append(p['id']); continue
        w, h, rows = load(base)
        mask, ref = bg_mask(w, h, rows)
        fg = [rows[y][x] for y in range(0, h, 2) for x in range(0, w, 2) if not mask[y][x]]
        pal = kmeans(random.Random(1).sample(fg, min(9000, len(fg))), 24)
        box = (0, 0, w, round(w / 1.2))
        line = []
        for e in ['neutro'] + p['estados']:
            src = base if e == 'neutro' else os.path.join(RAW, 'retratos', f"{p['id']}_{e}.jpg")
            if not os.path.exists(src): report['faltando'].append(f"{p['id']}_{e}"); continue
            if src != base: w, h, rows = load(src); m, r = bg_mask(w, h, rows)
            else: m, r = mask, ref
            img = outline(defringe(snap(rows, box, 96, 80, pal + extra(e, w, h, rows, m, pal, r, nome=f"{p['id']}_{e}"), m), r))
            name = p['id'] if e == 'neutro' else f"{p['id']}_{e}"
            save(os.path.join(OUT, 'retratos', f'{name}.png'), img)
            report['retratos'].append(name); line.append(img)
        rows_for_sheet.append(line)
    if rows_for_sheet:
        cols = max(len(l) for l in rows_for_sheet)
        tiles = [t for l in rows_for_sheet for t in (l + [[[None] * 96 for _ in range(80)]] * (cols - len(l)))]
        save(os.path.join(REV, 'retratos.png'), scale(sheet(tiles, cols), 3))
    # backgrounds and cutscenes
    for kind in ('cenarios', 'cenas'):
        tiles = []
        items = cat[kind] + ([{'id': n} for n in HAND_NIGHT] if kind == 'cenarios' else [])
        for s in items:
            src = os.path.join(RAW, kind, f"{s['id']}.jpg")
            if not os.path.exists(src): report['faltando'].append(s['id']); continue
            w, h, rows = load(src)
            ch = min(h, round(w / 1.5)); y0 = (h - ch) // 2
            sample = [rows[random.randrange(y0, y0 + ch)][random.randrange(w)] for _ in range(12000)]
            img = snap(rows, (0, y0, w, y0 + ch), 240, 160, kmeans(sample, 32))
            dest = 'cenarios_noite' if s['id'] in HAND_NIGHT else kind
            save(os.path.join(OUT, dest, f"{s['id']}.png"), img); report[kind].append(s['id']); tiles.append(img)
            if kind == 'cenarios' and s['id'] in NIGHT:
                n = night(img); save(os.path.join(OUT, 'cenarios_noite', f"{s['id']}_noite.png"), n); tiles.append(n)
                report['cenarios'].append(s['id'] + '_noite')
        if tiles: save(os.path.join(REV, f'{kind}.png'), scale(sheet(tiles, 4), 2))
    json.dump(report, open(os.path.join(REV, 'relatorio.json'), 'w'), ensure_ascii=False, indent=1)
    print({k: len(v) for k, v in report.items()}, 'faltando:', report['faltando'])

NIGHT = {'salao_principal', 'patio_treino', 'sala_aula', 'vila_mercado', 'floresta', 'ruinas', 'porto', 'portao_academia', 'arena_torneio', 'cidade_capital', 'palacio_trono', 'templo_antigo', 'navio', 'estabulo'}
# Night versions drawn as pictures of their own (raw/cenarios/<id>.jpg, not in the catalog): a candlelit hall,
# a library lit by runes, a moonlit dorm or a camp by its fire says more than a graded day scene. They land in
# cenarios_noite/ like the graded ones, and their day places stay out of NIGHT so grading never overwrites them.
HAND_NIGHT = ['biblioteca_noite', 'refeitorio_noite', 'dormitorio_noite', 'corredor_noite',
              'taverna_noite', 'acampamento_noite', 'cemiterio_noite', 'observatorio_noite',
              'esconderijo_bandidos_noite']
random.seed(9)
if __name__ == '__main__':
    main()
