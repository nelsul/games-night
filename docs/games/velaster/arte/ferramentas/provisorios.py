"""Stand-in portraits drawn in code for the catalog entries the AI hasn't made yet.
They live in pixel/retratos/ with the same names the AI ones will have, so the game works now and the
final art just replaces the files. A file the AI already made is never overwritten.

Run: python3 -I provisorios.py
"""
import json, os, sys
HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)
import motor_retrato as m  # noqa: E402
from motor_retrato import Canvas, poly, TP, ST, shade_strand, head, neck, features, outline, BASE  # noqa: E402
from encaixar import OUT, REV, save, scale, sheet, load  # noqa: E402

def ramp(*c): return list(c)
SKIN = {
    'clara': ('#ffe8d2', '#f6caa2', '#e09c76', '#b0604e'),
    'morena': ('#f2c79a', '#d8a070', '#b0704a', '#7a4430'),
    'escura': ('#c8865a', '#9a5a36', '#6e3a22', '#48220f'),
    'palida': ('#f8eef0', '#e6d4d8', '#b8a0b0', '#80667c'),
}
EXPR = {'neutro': 'neutro', 'sorriso': 'sorriso', 'bravo': 'brava', 'triste': 'triste', 'surpreso': 'surpreso', 'determinado': 'brava'}

def palette(spec):
    P = dict(BASE)
    hi, sk, sh, dk = SKIN[spec.get('pele', 'clara')]
    P.update({'skin_hi': hi, 'skin': sk, 'skin_sh': sh, 'skin_dk': dk,
              'hair': spec['cabelo'], 'out_hair': spec.get('out_hair', '#1e1828'), 'brow': spec['cabelo'][4],
              'iris_dk': spec['olhos'][0], 'iris': spec['olhos'][1], 'iris_lt': spec['olhos'][2],
              'coat': spec['roupa'], 'out_coat': '#0a0b16',
              'cape': spec.get('capa', ['#d8d8e0', '#b0b0c0', '#8a8aa0', '#5e5e74', '#3a3a4c']), 'out_cape': '#14141e'})
    return P

def body(cv, P, spec):
    C = P['coat']
    coat = poly([(38, 63), (26, 66), (14, 70), (7, 75), (5, 80), (92, 80), (90, 75), (82, 69), (68, 64), (58, 62)])
    cv.fill(coat, C[1], 'coat')
    cv.fill(coat, C[0], clip=poly([(7, 75), (14, 70), (26, 66), (32, 66), (22, 70), (12, 76), (8, 80)]))
    cv.fill(coat, C[2], clip=poly([(48, 66), (68, 64), (82, 69), (90, 75), (92, 80), (50, 80)]))
    collar = poly([(36, 58), (57, 55), (59, 65), (48, 69), (35, 66)])
    cv.fill(collar, C[1], 'coat'); cv.fill(collar, C[2], clip=poly([(48, 56.5), (57, 55), (59, 65), (48, 69)]))
    trim = spec.get('detalhe', ('#e9b84a', '#a5702a'))
    for i in range(23):
        x = round(36 + 21 * i / 22); y = round(58 - 3 * i / 22)
        cv.put(x, y, trim[0]); cv.put(x, y + 1, trim[1])
    for y in range(67, 80):
        x = 41 + (y - 67) // 4
        cv.put(x, y, trim[0]); cv.put(x + 1, y, trim[1])
    if spec.get('capa'):
        K = P['cape']
        cape = poly([(58, 60), (68, 61), (80, 65), (88, 71), (92, 80), (60, 80), (62, 72), (59, 66)])
        cv.fill(cape, K[2], 'cape'); cv.fill(cape, K[1], clip=poly([(58, 60), (68, 61), (80, 65), (72, 66), (63, 65)]))
        for (a, b) in (((71, 67), (73, 80)), ((79, 69), (83, 80))):
            for i in range(15):
                x = round(a[0] + (b[0] - a[0]) * i / 14); y = round(a[1] + (b[1] - a[1]) * i / 14)
                cv.put(x, y, K[3], 'cape')
    if spec.get('pelo'):
        fur = poly([(30, 62), (40, 57), (58, 55), (70, 60), (66, 66), (50, 66), (36, 68)])
        cv.fill(fur, '#8a6a4a', 'cape')
        for x in range(31, 69, 2): cv.put(x, 61 + (x % 3), '#b89470'); cv.put(x + 1, 64 + (x % 2), '#5a4230')

def hair_long(cv, H, ident=20):
    back = poly(TP([(40, 12), (50, 9), (60, 13), (65, 22), (66, 36), (67, 48), (64, 56), (30, 56), (29, 46), (31, 36), (33, 26), (35, 18)]))
    cv.fill(back, H[3], 'hair', ident=1)
    for i, (r, c, tp, w) in enumerate([((60, 20), (66, 40), (65, 56), 4.0), ((36, 22), (29, 38), (30, 56), 3.6), ((48, 14), (69, 28), (67, 52), 3.6)]):
        shade_strand(cv, ST(r, c, tp, w), [H[1], H[2], H[3], H[4], H[4]], 2 + i, clip=back)

def fringe_long(cv, H):
    crown = poly(TP([(34.6, 23), (35.6, 14), (42, 9), (50, 8), (58, 10.6), (61.6, 17), (60.6, 25), (55, 21.6), (48, 21), (41, 21.4), (37, 23.6)]))
    cv.fill(crown, H[2], 'hair', ident=10)
    for i, (r, c, tp, w) in enumerate([((50, 9), (39, 11), (34.2, 26), 4.2), ((50, 10), (42, 15), (38.6, 26.6), 3.8), ((51, 10.6), (45, 17), (42.6, 25.6), 3.6),
                                       ((52, 11), (48.6, 18), (46.8, 24.8), 3.4), ((55, 11), (53.6, 18), (51.6, 25.4), 3.6), ((57.4, 12), (57.8, 19.4), (55.4, 26.4), 3.4),
                                       ((60, 15), (61, 23), (57.6, 30.6), 3.2), ((58, 18), (59.6, 32), (57.6, 48), 2.8)]):
        shade_strand(cv, ST(r, c, tp, w), H, 20 + i)

def fringe_short(cv, H, curly=False):
    crown = poly(TP([(34.6, 24), (35, 14), (41, 8), (50, 6.5), (59, 9), (62.6, 16), (61.6, 26), (54, 21), (46, 20.4), (38, 22.6)]))
    cv.fill(crown, H[2], 'hair', ident=10)
    cl = [((50, 9), (40, 8), (33, 16), 3.4), ((50, 10), (40, 15), (34.6, 24.6), 3.8), ((52, 11), (46, 17), (41.6, 26), 3.4),
          ((55, 11), (52, 18), (48, 24.6), 3.2), ((58, 12), (58, 20), (54.6, 25.6), 3.2), ((61, 16), (62, 24), (58, 30), 3.0), ((62, 19), (63, 28), (58.6, 36), 2.6)]
    for i, (r, c, tp, w) in enumerate(cl):
        shade_strand(cv, ST(r, c, tp, w, taper=0.5 if curly else 1.0), H, 20 + i)
    if curly:
        for (x, y) in [(36, 12), (40, 9), (45, 7), (51, 7), (57, 9), (62, 13), (64, 19), (38, 16), (60, 24)]:
            for dx, dy in ((0, 0), (1, 0), (0, 1)): cv.put(x + dx, y + dy, H[1], 'hair')

def braid(cv, H):
    for i in range(7):
        y = 40 + i * 5; x = 57 - i
        st = ST((x, y), (x + 1, y + 2), (x - 0.5, y + 4.4), 2.4)
        shade_strand(cv, st, H, 40 + i)

def crown(cv):
    c = poly([(34, 14), (36, 6), (40, 11), (45, 3), (50, 10), (55, 4), (59, 11), (62, 7), (63, 15), (50, 13)])
    cv.fill(c, '#e9b84a', 'coat'); cv.fill(c, '#fff3a6', clip=poly([(34, 14), (36, 6), (40, 11), (45, 3), (47, 8), (40, 13)]))
    cv.fill(c, '#a5702a', clip=poly([(52, 13), (59, 11), (62, 7), (63, 15)]))
    for (x, y, col) in ((45, 9, '#d83a3a'), (55, 10, '#3a7ad8'), (39, 12, '#4ab03a')): cv.put(x, y, col); cv.put(x + 1, y, col)

def glasses(cv):
    for (x0, y0) in ((31, 31), (42, 30)):
        for x in range(x0, x0 + 7): cv.put(x, y0 - 1, '#3a2e2a'); cv.put(x, y0 + 5, '#3a2e2a')
        for y in range(y0, y0 + 5): cv.put(x0 - 1, y, '#3a2e2a'); cv.put(x0 + 7, y, '#3a2e2a')
    for x in range(38, 41): cv.put(x, 30, '#3a2e2a')

def eyepatch(cv):
    for (x, y) in [(41, 29), (42, 29), (43, 28), (44, 28), (45, 28), (46, 28), (47, 28), (48, 28), (49, 29), (50, 29), (51, 29)]:
        cv.put(x, y, '#1c1416')
    patch = poly([(43, 29), (50, 29), (50, 35), (46, 36.5), (43, 34)])
    cv.fill(patch, '#241a1c', 'coat')
    for x in range(52, 60): cv.put(x, 27 - (x - 52) // 3, '#1c1416')

def beard(cv, H):
    b = poly(TP([(35.6, 40.6), (40, 42.4), (44, 41), (49, 41.6), (52.6, 37.6), (53.6, 42), (50, 51.6), (43.6, 57.6), (38.6, 55.6), (35.2, 47)]))
    cv.fill(b, H[2], 'hair', ident=5)
    cv.fill(b, H[3], clip=poly(TP([(46, 44), (54, 40), (50, 51.6), (43.6, 57.6), (44, 48)])))
    for x, y in [(31, 45), (32, 45), (33, 45), (34, 45), (35, 46), (36, 45), (37, 45), (38, 45), (39, 46)]: cv.put(x, y, H[3], 'hair')
    for x in (33, 34, 35): cv.put(x, 47, '#5a2a2a')

def hood(cv, color, inner):
    h = poly([(28, 30), (30, 14), (40, 4), (52, 2), (64, 8), (70, 22), (72, 40), (68, 58), (60, 62), (58, 44), (60, 26), (54, 16), (44, 15), (36, 24), (33, 40), (30, 56), (24, 52)])
    cv.fill(h, color[1], 'cape')
    cv.fill(h, color[0], clip=poly([(28, 30), (30, 14), (40, 4), (46, 4), (38, 12), (32, 26), (30, 44), (26, 46)]))
    cv.fill(h, color[2], clip=poly([(60, 10), (70, 22), (72, 40), (68, 58), (60, 62), (60, 30)]))
    cv.fill(h, inner, clip=poly([(36, 24), (44, 15), (54, 16), (58, 22), (52, 19), (44, 19), (38, 26), (35, 36)]))

def helmet(cv, steel, visor):
    hm = poly([(28, 34), (29, 18), (36, 8), (48, 4), (60, 7), (68, 16), (70, 32), (66, 50), (56, 58), (40, 60), (30, 52)])
    cv.fill(hm, steel[1], 'coat')
    cv.fill(hm, steel[0], clip=poly([(29, 18), (36, 8), (48, 4), (52, 6), (40, 12), (33, 22), (31, 36), (28, 34)]))
    cv.fill(hm, steel[2], clip=poly([(60, 7), (68, 16), (70, 32), (66, 50), (56, 58), (58, 36), (62, 20)]))
    cv.fill(poly([(31, 31), (58, 28), (58, 32), (31, 35)]), '#120a0c', 'coat')
    cv.fill(poly([(33, 32), (56, 29.4), (56, 31), (33, 33.6)]), visor, 'coat')
    for y in range(36, 56, 4):
        for x in range(36, 56, 3): cv.put(x, y, steel[2])
    spike = poly([(46, 4), (50, -4), (52, 5)])
    cv.fill(spike, steel[1], 'coat')

def person(spec, expr):
    P = palette(spec); cv = Canvas(); H = P['hair']
    if spec.get('cabelo_tipo') == 'longo': hair_long(cv, H)
    neck(cv, P); body(cv, P, spec)
    if spec.get('fera'):
        return wolf(spec)
    head(cv, P, male=spec.get('homem', False), old=spec.get('velho', False))
    if not spec.get('elmo'):
        features(cv, P, EXPR.get(expr, 'neutro'), male=spec.get('homem', False))
    t = spec.get('cabelo_tipo')
    if t == 'longo': fringe_long(cv, H)
    elif t in ('curto', 'cacheado'): fringe_short(cv, H, curly=t == 'cacheado')
    if spec.get('tranca'): braid(cv, H)
    if spec.get('barba'): beard(cv, H)
    if spec.get('tapaolho'): eyepatch(cv)
    if spec.get('oculos'): glasses(cv)
    if spec.get('coroa'): crown(cv)
    if spec.get('capuz'): hood(cv, spec['capuz'], '#141018')
    if spec.get('tatuagem'):
        for (x, y) in [(33, 37), (34, 38), (33, 39), (47, 37), (48, 38), (47, 39)]: cv.put(x, y, '#9a4ad8')
    if spec.get('cicatriz'):
        for (x, y) in [(36, 49), (37, 50), (38, 51)]: cv.put(x, y, P['skin_dk'])
    if spec.get('elmo'): helmet(cv, spec['elmo'], spec.get('visor', '#ff3a3a'))
    outline(cv, P)
    return cv

def wolf(spec):
    cv = Canvas(); fur = ['#5a5a7a', '#3a3a52', '#24243a', '#14141f']
    headp = poly([(14, 46), (22, 38), (34, 30), (40, 18), (46, 8), (52, 16), (58, 6), (64, 18), (72, 30), (80, 44), (86, 62), (84, 80), (30, 80), (34, 66), (24, 60), (12, 56), (8, 52)])
    cv.fill(headp, fur[1], 'coat')
    cv.fill(headp, fur[0], clip=poly([(14, 46), (22, 38), (34, 30), (40, 18), (46, 8), (48, 14), (40, 30), (26, 44), (16, 50)]))
    cv.fill(headp, fur[2], clip=poly([(64, 18), (72, 30), (80, 44), (86, 62), (84, 80), (60, 80), (66, 50)]))
    for i in range(14):
        x = 20 + i * 4; y = 62 + (i % 3) * 4
        for k in range(6): cv.put(x - k // 2, y + k, fur[2])
    mouth = poly([(10, 54), (30, 58), (36, 64), (20, 62), (12, 58)])
    cv.fill(mouth, '#2a0c14', 'coat')
    for x in range(13, 33, 3): cv.put(x, 56 + (x - 13) // 6, '#f2ece0'); cv.put(x + 1, 61, '#f2ece0')
    cv.fill(poly([(8, 50), (13, 47), (14, 52), (9, 53)]), '#141018', 'coat')
    for (x, y) in [(38, 36), (39, 36), (40, 36), (38, 37), (39, 37), (40, 37), (41, 37), (52, 34), (53, 34), (54, 34), (53, 35), (54, 35), (55, 35)]:
        cv.put(x, y, '#d8a8ff')
    for (x, y) in [(39, 36), (53, 34)]: cv.put(x, y, '#ffffff')
    for i in range(30):
        x = 30 + (i * 7) % 50; y = 20 + (i * 11) % 50
        if cv.t(x, y) is None: cv.put(x, y, '#3a2a52')
    P = dict(BASE); P['coat'] = fur; P['out_coat'] = '#0a0a12'
    outline(cv, P)
    return cv

SPECS = {
    'rainha': dict(pele='clara', cabelo=ramp('#ffd0a8', '#e08a5a', '#b0502e', '#7a301e', '#4a1a10'), olhos=('#2a4a3a', '#5a8a6a', '#a8d0b0'),
                   roupa=ramp('#3a8a5a', '#24683e', '#164828', '#0a2a16'), capa=ramp('#ffffff', '#ecebf2', '#c8c6d4', '#9a98aa', '#6a6878'),
                   cabelo_tipo='longo', coroa=True),
    'reva': dict(pele='clara', cabelo=ramp('#fffbe0', '#efe2b0', '#cdbb84', '#9a8a5c', '#5e5232'), olhos=('#1c2a4a', '#3a5a8a', '#8ab0e0'),
                 roupa=ramp('#c8ccd8', '#9aa0b0', '#6a7084', '#3a3e50'), capa=ramp('#8ac0ff', '#3a7ad8', '#2a5ab0', '#1a3a7a', '#0e2048'),
                 cabelo_tipo='curto', cicatriz=True),
    'cavaleiro_negro': dict(pele='palida', cabelo=ramp('#000', '#000', '#000', '#000', '#000'), olhos=('#000', '#000', '#000'),
                            roupa=ramp('#4a4a5a', '#2a2a36', '#18181f', '#0a0a0f'), capa=ramp('#8a2a3a', '#6a1a2a', '#4a1020', '#2e0a14', '#180408'),
                            elmo=('#5a5a6c', '#34343f', '#1c1c24'), visor='#ff3030', homem=True),
    'mago_sombrio': dict(pele='palida', cabelo=ramp('#5a5a6a', '#3a3a48', '#24242e', '#16161c', '#0c0c10'), olhos=('#3a0a5a', '#9a4ad8', '#d8a8ff'),
                         roupa=ramp('#3a3446', '#24202e', '#16141c', '#0a0a0e'), capuz=('#3a3446', '#24202e', '#141018'), homem=True, tatuagem=True),
    'chefe_bandido': dict(pele='morena', cabelo=ramp('#6a5a4a', '#4a3a2c', '#2e241a', '#1c1610', '#0e0a06'), olhos=('#2a1a0a', '#5a3a1a', '#9a6a3a'),
                          roupa=ramp('#8e6a48', '#6a4a2e', '#48301c', '#241608'), cabelo_tipo='curto', barba=True, tapaolho=True, pelo=True, homem=True,
                          detalhe=('#b8b0a0', '#6a6458')),
    'fera': dict(pele='palida', cabelo=ramp('#000', '#000', '#000', '#000', '#000'), olhos=('#000', '#000', '#000'), roupa=ramp('#000', '#000', '#000', '#000'), fera=True),
    'aluna_brasa': dict(pele='escura', cabelo=ramp('#6a5a6a', '#3a2e3a', '#221a22', '#140e14', '#080608'), olhos=('#2a1408', '#6a3a14', '#b07a3a'),
                        roupa=ramp('#5a3a3a', '#3a2222', '#241414', '#120808'), capa=ramp('#ffc08a', '#f08040', '#c4502a', '#88321a', '#4e1a0e'),
                        cabelo_tipo='cacheado', detalhe=('#f08040', '#a8461e')),
    'aluna_espinho': dict(pele='clara', cabelo=ramp('#9a7a5a', '#6a4a30', '#4a301c', '#2e1c10', '#180c06'), olhos=('#2a1a3a', '#5a3a7a', '#a88ad0'),
                          roupa=ramp('#a86aa0', '#7a3a72', '#4e1e4a', '#2a0c28'), cabelo_tipo='longo', tranca=True, oculos=True,
                          detalhe=('#d8dce8', '#8a8ea0')),
    # ready-made looks for players (the AI versions replace these)
    'aluno_brasa_2': dict(pele='morena', cabelo=ramp('#ff9a8a', '#c8463a', '#8a2a24', '#5a1a18', '#300a0a'), olhos=('#1e3a1e', '#3a8a3a', '#8ad08a'),
                          roupa=ramp('#5a3a3a', '#3a2222', '#241414', '#120808'), capa=ramp('#ffc08a', '#f08040', '#c4502a', '#88321a', '#4e1a0e'),
                          cabelo_tipo='longo', homem=True, detalhe=('#f08040', '#a8461e')),
    'aluna_brasa_2': dict(pele='clara', cabelo=ramp('#ffd8a0', '#ff9a40', '#d8641e', '#a0400e', '#5a2006'), olhos=('#4a2a08', '#a8661c', '#e8b25a'),
                          roupa=ramp('#5a3a3a', '#3a2222', '#241414', '#120808'), capa=ramp('#ffc08a', '#f08040', '#c4502a', '#88321a', '#4e1a0e'),
                          cabelo_tipo='curto', cicatriz=True, detalhe=('#f08040', '#a8461e')),
    'aluno_mare': dict(pele='escura', cabelo=ramp('#5a5a6a', '#2e2e3a', '#1a1a22', '#0e0e14', '#060608'), olhos=('#2a1408', '#6a3a14', '#b07a3a'),
                       roupa=ramp('#56669e', '#323e76', '#20264c', '#121430'), capa=ramp('#8ae0d6', '#3fb2b2', '#2a8a94', '#1b5c68', '#0f3844'),
                       cabelo_tipo='cacheado', homem=True),
    'aluna_mare_2': dict(pele='clara', cabelo=ramp('#5a5a7a', '#2e2e44', '#1a1a2a', '#0e0e18', '#06060c'), olhos=('#1a1410', '#4a3a2a', '#8a7a6a'),
                         roupa=ramp('#56669e', '#323e76', '#20264c', '#121430'), capa=ramp('#8ae0d6', '#3fb2b2', '#2a8a94', '#1b5c68', '#0f3844'),
                         cabelo_tipo='longo'),
    'aluno_mare_2': dict(pele='clara', cabelo=ramp('#f0d0a0', '#c89a60', '#9a6a3a', '#6a4220', '#3a2210'), olhos=('#1a2a4a', '#3a6aa8', '#8ab8e8'),
                         roupa=ramp('#56669e', '#323e76', '#20264c', '#121430'), capa=ramp('#8ae0d6', '#3fb2b2', '#2a8a94', '#1b5c68', '#0f3844'),
                         cabelo_tipo='curto', homem=True),
    'aluna_espinho_2': dict(pele='palida', cabelo=ramp('#ffffff', '#ecebf2', '#c8c6d4', '#9a98aa', '#6a6878'), olhos=('#2a1a3a', '#7a4ab0', '#c8a0f0'),
                            roupa=ramp('#a86aa0', '#7a3a72', '#4e1e4a', '#2a0c28'), cabelo_tipo='curto', detalhe=('#d8dce8', '#8a8ea0')),
    'aluno_espinho_2': dict(pele='morena', cabelo=ramp('#5a5a6a', '#2e2e3a', '#1a1a22', '#0e0e14', '#060608'), olhos=('#2a2a32', '#6a6a78', '#b0b0c0'),
                            roupa=ramp('#a86aa0', '#7a3a72', '#4e1e4a', '#2a0c28'), cabelo_tipo='longo', homem=True, detalhe=('#d8dce8', '#8a8ea0')),
}

def awaken(path_in):
    """Elara 'desperta': warm gold light over her portrait, glowing eyes and runes around her (stand-in)."""
    w, h, rows = load(path_in)
    gold = (255, 214, 110)
    out = []
    for y in range(h):
        line = []
        for x in range(w):
            r, g, b = rows[y][x]
            if (r, g, b) == (0, 0, 0): line.append(None); continue
            line.append((min(255, round(r * .9 + gold[0] * .14)), min(255, round(g * .9 + gold[1] * .1)), min(255, round(b * .86 + gold[2] * .04))))
        out.append(line)
    for (x, y) in [(10, 20), (14, 12), (86, 18), (82, 30), (8, 44), (90, 46), (20, 6), (76, 8)]:
        for dx, dy in ((0, 0), (1, 0), (-1, 0), (0, 1), (0, -1)):
            if 0 <= x + dx < w and 0 <= y + dy < h: out[y + dy][x + dx] = (255, 236, 160) if (dx, dy) == (0, 0) else gold
    return out

def main():
    cat = json.load(open(os.path.join(os.path.dirname(HERE), 'catalogo.json')))
    d = os.path.join(OUT, 'retratos'); os.makedirs(d, exist_ok=True)
    made, tiles = [], []
    listed = os.path.join(REV, 'provisorios_retratos.json')
    before = set(json.load(open(listed))) if os.path.exists(listed) else set()
    for p in cat['retratos']:
        spec = SPECS.get(p['id'])
        for e in ['neutro'] + p['estados']:
            name = p['id'] if e == 'neutro' else f"{p['id']}_{e}"
            path = os.path.join(d, f'{name}.png')
            if os.path.exists(path) and name not in before: continue   # the AI made it: never overwrite
            if p['id'] == 'elara' and e == 'desperta':
                img = awaken(os.path.join(d, 'elara.png'))
            elif spec:
                cv = person(spec, e)
                img = [[cv.c[y][x] and tuple(int(cv.c[y][x].lstrip('#')[i:i + 2], 16) for i in (0, 2, 4)) for x in range(96)] for y in range(80)]
            else:
                continue
            save(path, img); made.append(name); tiles.append(img)
    if tiles: save(os.path.join(REV, 'provisorios_retratos.png'), scale(sheet(tiles, 6), 3))
    json.dump(sorted(made), open(os.path.join(REV, 'provisorios_retratos.json'), 'w'), indent=1)
    print(len(made), 'retratos provisórios:', ', '.join(made))

if __name__ == '__main__':
    main()
