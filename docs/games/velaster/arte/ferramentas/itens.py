"""Item icons drawn in code (no AI quota): 24x24, light from the upper left, dark outline.
Each icon is a list of shapes; every shape is shaded on its own (lit edge up-left, shadow edge down-right).

Run: python3 -I itens.py   -> pixel/itens/<id>.png and revisao/itens.png
"""
import math, os, sys
HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
from encaixar import OUT, REV, save, scale, sheet  # noqa: E402

N = 24
M = {  # material: (highlight, base, shadow, outline)
    'aco': ('#f4f6fa', '#b8c0cc', '#7a8494', '#262a36'), 'ouro': ('#fff2a8', '#e8b84a', '#a8742a', '#3e2810'),
    'madeira': ('#d8a06a', '#a06838', '#6a3e1e', '#2a160a'), 'couro': ('#c88a5a', '#8e5630', '#5a3218', '#26140a'),
    'vermelho': ('#ff9e9e', '#d83a3a', '#8a1a2a', '#3a0a12'), 'azul': ('#a8dcff', '#3a7ad8', '#1a3a8a', '#0a1636'),
    'verde': ('#c4f29a', '#4ab03a', '#1e6a2a', '#0c2a10'), 'roxo': ('#e6baff', '#9a4ad8', '#5a1e8a', '#220a36'),
    'papel': ('#fffbea', '#efe2b8', '#c8b080', '#4a3a22'), 'vidro': ('#ffffff', '#d6eef6', '#93b8c8', '#2a3a48'),
    'pao': ('#f8d494', '#d08a40', '#8a5020', '#3a1e0a'), 'cristal': ('#effdff', '#6ad8f0', '#2a8aa8', '#0a2e3c'),
    'chama': ('#fff6b0', '#ffb040', '#e0541c', '#5a1a06'), 'escuro': ('#7a7a8c', '#44445a', '#24242e', '#0e0e14'),
    'pano': ('#f4ece0', '#d8ccb8', '#a89a84', '#3a3226'), 'carmim': ('#ff8aa0', '#c02848', '#78102a', '#30040e'),
}

def hx(c): c = c.lstrip('#'); return (int(c[0:2], 16), int(c[2:4], 16), int(c[4:6], 16))

def poly(pts):
    out = set()
    for y in range(N):
        for x in range(N):
            cx, cy = x + .5, y + .5; inside = False; j = len(pts) - 1
            for i in range(len(pts)):
                xi, yi = pts[i]; xj, yj = pts[j]
                if (yi > cy) != (yj > cy) and cx < (xj - xi) * (cy - yi) / (yj - yi) + xi: inside = not inside
                j = i
            if inside: out.add((x, y))
    return out

def circ(cx, cy, r): return {(x, y) for y in range(N) for x in range(N) if (x + .5 - cx) ** 2 + (y + .5 - cy) ** 2 <= r * r}
def rect(x0, y0, x1, y1): return {(x, y) for y in range(y0, y1) for x in range(x0, x1)}
def thick(x0, y0, x1, y1, w):
    dx, dy = x1 - x0, y1 - y0; L = math.hypot(dx, dy); nx, ny = -dy / L * w / 2, dx / L * w / 2
    return poly([(x0 + nx, y0 + ny), (x1 + nx, y1 + ny), (x1 - nx, y1 - ny), (x0 - nx, y0 - ny)])

def draw(shapes):
    """shapes: list of (pixels, material, flat) drawn in order; flat=True skips shading."""
    img = [[None] * N for _ in range(N)]; owner = [[None] * N for _ in range(N)]
    for px, mat, *flat in shapes:
        hi, base, sh, _ = (hx(c) for c in M[mat]) if mat in M else (hx(mat),) * 4
        for (x, y) in px:
            if not (0 <= x < N and 0 <= y < N): continue
            if flat and flat[0]: c = base
            elif (x - 1, y) not in px or (x, y - 1) not in px: c = hi
            elif (x + 1, y) not in px or (x, y + 1) not in px: c = sh
            else: c = base
            img[y][x] = c; owner[y][x] = mat
    out = [list(r) for r in img]
    for y in range(N):
        for x in range(N):
            if img[y][x] is None:
                for dx, dy in ((1, 0), (-1, 0), (0, 1), (0, -1)):
                    if 0 <= x + dx < N and 0 <= y + dy < N and owner[y + dy][x + dx]:
                        o = owner[y + dy][x + dx]; out[y][x] = hx(M[o][3]) if o in M else (20, 16, 24); break
    return out

def book(cover, gem):
    return [(poly([(4, 3), (19, 3), (19, 20), (4, 20)]), cover), (rect(19, 4, 21, 20), 'papel'), (rect(4, 3, 6, 20), M[cover][2], True),
            (circ(12.5, 11.5, 3.2), 'ouro'), (circ(12.5, 11.5, 1.6), gem)]
def potion(liq):
    body = circ(12, 15, 6.2)
    return [(rect(10, 5, 14, 10), 'vidro'), (rect(9, 2, 15, 5), 'madeira'), (body, 'vidro'),
            ({p for p in body if p[1] >= 13}, liq), ({(9, 12), (10, 11), (9, 13)}, '#ffffff', True)]

ITENS = {
    'espada': [(thick(7, 17, 20, 4, 2.6), 'aco'), (thick(4, 13, 11, 20, 2.4), 'ouro'), (thick(3, 21, 7, 17, 2.2), 'couro'), (rect(1, 20, 4, 23), 'ouro')],
    'lanca': [(thick(3, 22, 17, 8, 1.8), 'madeira'), (poly([(15, 9), (20, 2), (22, 2), (22, 4), (16, 10)]), 'aco'), (thick(14, 11, 16, 9, 2.6), 'ouro')],
    'arco': [(poly([(5, 2), (9, 3), (13, 7), (15, 12), (13, 17), (9, 21), (5, 22), (7, 19), (10, 16), (11, 12), (10, 8), (7, 5)]), 'madeira'),
             ({(6, y) for y in range(4, 21)}, '#efe6d2', True), (rect(12, 10, 15, 14), 'couro')],
    # A long haft and a wide crescent blade on one side, a short spike on the other, so it can't read as a shovel.
    'machado': [(thick(7, 23, 13, 2, 2.4), 'madeira'), (poly([(11.5, 5), (15, 3), (18, 0.5), (21, 1.5), (23, 6.5), (21, 11.5), (18, 12.5), (15, 10), (11.5, 8)]), 'aco'),
                ({(21, 3), (21, 4), (22, 5), (22, 6), (22, 7), (22, 8), (21, 9), (21, 10)}, '#ffffff', True),
                (poly([(11, 5), (7, 6), (6, 7.5), (11, 8)]), 'aco'), (thick(11.5, 4, 12.5, 9, 2), 'escuro')],
    'cajado': [(thick(5, 22, 15, 9, 2.2), 'madeira'), (circ(17, 6.5, 4), 'cristal'), (thick(13, 10, 15, 6, 1.4), 'ouro'), (thick(17, 11, 20, 8, 1.4), 'ouro')],
    'tomo_fogo': book('vermelho', 'chama'), 'tomo_gelo': book('azul', 'cristal'), 'tomo_sombra': book('roxo', 'carmim'),
    'pocao_vida': potion('vermelho'), 'pocao_mana': potion('azul'), 'elixir': potion('verde'),
    'chave': [(circ(7, 7, 4.6) - circ(7, 7, 2.2), 'ouro'), (thick(9, 9, 20, 20, 2.4), 'ouro'), (rect(15, 17, 18, 20), 'ouro'), (rect(17, 19, 20, 22), 'ouro')],
    'chave_antiga': [(circ(7, 7, 4.6) - circ(7, 7, 2.2), 'escuro'), (thick(9, 9, 20, 20, 2.4), 'escuro'), (rect(14, 17, 18, 21), 'escuro'), ({(7, 4), (4, 7)}, 'cristal')],
    'pergaminho': [(rect(5, 6, 19, 19), 'papel'), (rect(4, 3, 20, 7), 'pao'), (rect(4, 18, 20, 21), 'pao'),
                   ({(x, y) for y in (9, 12, 15) for x in range(7, 17)}, M['papel'][2], True), (rect(11, 19, 13, 23), 'vermelho')],
    'carta_selada': [(rect(3, 6, 21, 18), 'papel'), (thick(3, 6, 12, 13, 1), M['papel'][2], True), (thick(21, 6, 12, 13, 1), M['papel'][2], True), (circ(12, 13, 3.2), 'carmim')],
    'bolsa_moedas': [(poly([(6, 9), (17, 9), (20, 15), (18, 21), (5, 21), (3, 15)]), 'couro'), (rect(8, 6, 15, 9), 'couro'), (rect(7, 8, 16, 10), 'ouro', True),
                     (circ(19, 19, 3), 'ouro'), (circ(4, 20, 2.6), 'ouro')],
    'escudo': [(poly([(4, 2), (20, 2), (20, 12), (12, 22), (4, 12)]), 'aco'), (poly([(6.5, 4.5), (17.5, 4.5), (17.5, 11.5), (12, 18.5), (6.5, 11.5)]), 'azul'),
               (circ(12, 9.5, 2.6), 'ouro')],
    'anel': [(circ(12, 14, 7) - circ(12, 14, 4.2), 'ouro'), (circ(12, 6.5, 3), 'carmim')],
    'amuleto': [({(x, round(3 + abs(x - 12) * .5)) for x in range(4, 21)}, 'ouro', True), (circ(12, 14, 5.4), 'ouro'), (circ(12, 14, 3), 'cristal')],
    'fragmento_coroa': [(poly([(3, 20), (4, 9), (8, 14), (12, 5), (15, 13), (18, 8), (19, 14), (16, 16), (17, 20)]), 'ouro'), (circ(11.5, 15, 2.2), 'carmim'),
                        ({(17, 16), (18, 17), (17, 18)}, '#3e2810', True)],
    'tocha': [(thick(9, 22, 13, 11, 2.6), 'madeira'), (rect(10, 9, 15, 13), 'pano'), (poly([(9, 9), (11, 3), (12, 6), (14, 1), (16, 9)]), 'chama')],
    'mapa': [(poly([(2, 5), (8, 3), (15, 5), (22, 3), (22, 19), (15, 21), (8, 19), (2, 21)]), 'papel'), (thick(8, 3, 8, 19, 1), M['papel'][2], True),
             (thick(15, 5, 15, 21, 1), M['papel'][2], True), ({(17, 10), (19, 12), (19, 10), (17, 12), (18, 11)}, 'vermelho', True)],
    'pao': [(poly([(3, 15), (5, 10), (10, 7), (16, 7), (20, 10), (21, 15), (19, 18), (5, 18)]), 'pao'), (thick(8, 10, 10, 15, 1), M['pao'][2], True),
            (thick(12, 9, 14, 15, 1), M['pao'][2], True), (thick(16, 10, 17, 14, 1), M['pao'][2], True)],
    'erva': [(thick(12, 22, 12, 6, 1.2), 'verde'), (poly([(12, 9), (6, 5), (5, 9), (11, 12)]), 'verde'), (poly([(12, 13), (19, 9), (19, 14), (13, 16)]), 'verde'),
             (poly([(12, 16), (6, 14), (6, 18), (11, 19)]), 'verde')],
    # The cult's gray porcelain mask: an oval face with a cracked crown motif and violet eye slits.
    'mascara_cinzenta': [(poly([(6, 4), (12, 2), (18, 4), (20, 10), (18, 18), (12, 22), (6, 18), (4, 10)]), 'escuro'),
                         (poly([(7, 5), (12, 3.5), (17, 5), (18.5, 10), (17, 17), (12, 20.5), (7, 17), (5.5, 10)]), '#b4b4c0'),
                         (rect(7, 10, 11, 12), 'roxo', True), (rect(13, 10, 17, 12), 'roxo', True),
                         ({(9, 5), (10, 6), (12, 4), (12, 5), (14, 6), (15, 5), (12, 6), (12, 7), (11, 8)}, '#5a5a6a', True),
                         ({(15, 13), (16, 14), (16, 15), (17, 16)}, '#5a5a6a', True)],
    'cristal': [(poly([(9, 21), (8, 9), (11, 3), (14, 9), (14, 21)]), 'cristal'), (poly([(13, 21), (15, 12), (18, 9), (20, 13), (18, 21)]), 'cristal'),
                (poly([(4, 21), (5, 14), (7, 12), (9, 15), (8, 21)]), 'cristal')],
}

if __name__ == '__main__':
    os.makedirs(os.path.join(OUT, 'itens'), exist_ok=True)
    tiles = []
    for k, shapes in ITENS.items():
        img = draw(shapes); save(os.path.join(OUT, 'itens', f'{k}.png'), img); tiles.append(img)
    save(os.path.join(REV, 'itens.png'), scale(sheet(tiles, 8, gap=4), 5))
    print(len(ITENS), 'itens:', ', '.join(ITENS))
