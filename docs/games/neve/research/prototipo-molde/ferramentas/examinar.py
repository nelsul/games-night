"""Examines the characters put together from pieces: holes between two pieces, pink left behind, and what came loose.

It stacks them with the page's own code, measures them against the mould, and leaves the photographs in relatorio/.
Run: python3 examinar.py            ends with 1 when something is wrong
"""
import json, os, subprocess, sys
import numpy as np
from PIL import Image, ImageDraw
from scipy import ndimage as nd
from concurrent.futures import ProcessPoolExecutor
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); M = os.path.join(ROOT, 'raw', 'molde'); R = os.path.join(ROOT, 'relatorio'); PEC = os.path.join(ROOT, 'pagina', 'pecas')
# Openings of 116, between the two arms of the coat, and of 147, between an arm and a narrower waist, were looked at: the scene is meant to show there.
LIM = {'furo': 160, 'rosa': 12, 'solto': 25, 'mao': 30}; NOTE = {'furo': 'px de furo entre peças', 'rosa': 'px rosa', 'solto': 'px soltos', 'mao': '% de uma mão fora do lugar'}


def one(name):
    f = json.load(open(os.path.join(PEC, 'folha.json'))); m = json.load(open(os.path.join(M, 'molde.json'))); a = np.asarray(Image.open(os.path.join(R, name)).convert('RGBA')).astype(int); roupa, who = name.split('-')[:2]; clay = 'tunica' if who == 'm' else 'tunica-f'; out = {}; cloth = np.asarray(Image.open(os.path.join(PEC, roupa + ('' if who == 'm' else '-f') + '.webp')).convert('RGBA'))[..., 3]
    for n, (x, y, w, h, ax, up) in f['poses'].items():
        c = a[y:y + h, x:x + w]; solid = c[..., 3] > 200; k = 440 / m['ppm']; box = lambda s: s[y:y + h, x:x + w]
        body = np.zeros_like(solid); hands = np.zeros_like(solid)
        for p in ('maos', clay, 'cabeca', 'espada', 'escudo'):
            g = Image.open(os.path.join(M, f'{p}-{n}-longe.png')).getchannel('A'); g = np.asarray(g.resize((round(g.width * k), round(g.height * k)))) > 200; ground = m['chao'] * k; feet = ax; left = round((sum(m['points'][n][q][0] for q in (('RightFoot', 'RightToeBase') if n == 'apanha' else ('LeftFoot', 'LeftToeBase', 'RightFoot', 'RightToeBase'))) / (2 if n == 'apanha' else 4)) * k) - ax; top = round(ground - up - h); q = g[max(0, top):top + h, max(0, left):left + w]; (hands if p == 'maos' else body)[:q.shape[0], :q.shape[1]] |= q
        deep = nd.binary_erosion(body, iterations=8); inside, q = nd.label(nd.binary_fill_holes(solid) & ~solid); hole = np.isin(inside, [i + 1 for i in range(q) if deep[inside == i + 1].mean() > .6]); # see-through inside the figure, where the mould is solid
        pink = (c[..., 3] > 120) & ((np.minimum(c[..., 0], c[..., 2]) - c[..., 1] > 46) | ((c[..., 0] > 200) & (c[..., 2] - c[..., 1] > 8) & (c[..., 0] - c[..., 1] > 40))); lab, q = nd.label(c[..., 3] > 30); size = np.bincount(lab.ravel())[1:]
        there = cloth[y:y + h, x:x + w] > 128; lh, qh = nd.label(hands); miss = max([(~there)[lh == i + 1].mean() for i in range(qh) if (lh == i + 1).sum() > 150] or [0])  # a painted fist has to be where the mould's is, or it holds the air
        out[n] = {'mao': round(float(miss) * 100), 'furo': int(hole.sum()), 'rosa': int(pink.sum()), 'solto': int(sum(s for s in size if 6 < s < 900))}
        if hole.sum() > LIM['furo'] or pink.sum() > LIM['rosa']: Y, X = np.where(hole | pink); out[n]['onde'] = [int(X.mean()), int(Y.mean())]
    return name, out


def sheet(name):
    f = json.load(open(os.path.join(PEC, 'folha.json'))); a = Image.open(os.path.join(R, name)).convert('RGBA'); W, H = 960, 1090; o = Image.new('RGBA', (W * 4, H * 2), (226, 217, 195, 255))
    for i, n in enumerate(('pronto', 'arma', 'golpe', 'fim', 'defende', 'gesto', 'apanha', 'vence')):
        x, y, w, h, ax, up = f['poses'][n]; c = a.crop((x, y, x + w, y + h)); o.alpha_composite(c, (i % 4 * W + min(W - w, max(0, 440 - (ax + w // 2) // 2)), max(0, i // 4 * H + H - 60 - h - up)))
    o.convert('RGB').save(os.path.join(R, name[:-4] + '-fotos.jpg'), quality=92)


if __name__ == '__main__':
    os.makedirs(R, exist_ok=True); [os.remove(os.path.join(R, x)) for x in os.listdir(R) if x.endswith(('.png', '-fotos.jpg'))]
    subprocess.run(['../../../../../web/node_modules/.bin/esbuild', 'pagina/monta.ts', '--bundle', '--format=esm', '--outfile=raw/monta.js', '--log-level=warning'], cwd=ROOT, check=True)
    subprocess.run([sys.executable, os.path.join(ROOT, 'ferramentas', 'fotografar.py'), 'exame'], check=True); names = sorted(x for x in os.listdir(R) if x.endswith('.png')); bad = 0
    with ProcessPoolExecutor(8) as ex: a, b = ex.map(one, names), ex.map(sheet, names); got = list(a); list(b)
    for name, out in got:
        wrong = [f"{n} {out[n][k]} {NOTE[k]}{' em ' + str(out[n]['onde']) if 'onde' in out[n] else ''}" for n in out for k in LIM if out[n][k] > LIM[k]]; bad += len(wrong)
        print('ok   ' if not wrong else 'ERRO ', name[:-4], '· pior furo', max(o['furo'] for o in out.values()), 'rosa', max(o['rosa'] for o in out.values()), 'solto', max(o['solto'] for o in out.values()), 'mão', max(o['mao'] for o in out.values()), *(['\n      ' + w for w in wrong]))
    print(bad, 'erros · montar leva, em ms:', open(os.path.join(R, 'tempos.json')).read()); sys.exit(bool(bad))
