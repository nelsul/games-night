"""The faces of a fight: four expressions for each person, painted once and laid over the face in every outfit.

1. python3 fotografar.py pagina=rostos          (every face from the front, in relatorio/frente-*.png)
2. python3 expressoes.py pede [person ...]      (says in pecas.json what to paint; then: sh pintar.sh rosto-<person>-<expression> ...)
3. python3 expressoes.py monta [person ...]     (pagina/pecas/rosto-<outfit>.webp, four side by side; relatorio/caras-<person>.jpg to look at)

The painting comes back a little moved and of a slightly different color: it is brought over the original by what did not change,
and only what did change (brows, eyes, mouth) is kept, with soft edges. Needs numpy, Pillow, scipy and cv2.
"""
import json, os, re, shutil, sys
HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); RAW, REL, OUT = (os.path.join(HERE, x) for x in ('raw', 'relatorio', 'pagina/pecas'))
CARAS = {
    'firme': 'determined and ready to fight: the brows pulled down and together, the eyes a little narrowed and fixed straight ahead, the teeth clenched and showing between tight lips.',
    'grito': 'a loud battle shout: the mouth wide open with the upper teeth and the tongue showing, the brows pulled down hard, the eyes wide open and fierce.',
    'dor': 'hurt by a heavy blow: both eyes squeezed tightly shut, the inner ends of the brows raised, the mouth twisted open in a grimace with clenched teeth.',
    'alegria': 'overjoyed after a victory: a broad open smile that shows the upper teeth, the cheeks raised, bright eyes a little narrowed by the smile, the brows relaxed and high.',
}
EDITA = ('This picture is the head of a character of a video game, seen straight from the front: a simple 3D model with a painted texture. Paint exactly the same picture again, so exactly that the two could be laid one over the other: '
         'the same framing, size and position, the same head shape, hair, ears, beard, skin color, marks, clothes, painting style, flat even light and plain gray background. Change one thing only, the expression of the face, which is now ')


def trajes():
    t = open(os.path.join(HERE, 'pagina', 'elenco.js'), encoding='utf-8').read(); out = {}
    for who, body in re.findall(r'^\t(\w+): \{\n(.*?)^\t\},', t, re.S | re.M): out[who] = re.findall(r"arquivo: '([\w-]+)'", body)
    return out


def pede(who):
    p = os.path.join(HERE, 'pecas.json'); d = json.load(open(p, encoding='utf-8')); ids = []
    for q in who:
        shutil.copy(os.path.join(REL, f'frente-{q}.png'), os.path.join(RAW, f'frente-{q}.png'))
        for c, words in CARAS.items():
            i = f'rosto-{q}-{c}'; ids.append(i); d['pecas'] = [x for x in d['pecas'] if x['id'] != i] + [{'id': i, 'size': '1K', 'ratio': '1:1', 'refs': [f'frente-{q}'], 'text': EDITA + words}]
    json.dump(d, open(p, 'w', encoding='utf-8'), indent=1, ensure_ascii=False); print(*ids)


def monta(who):
    import cv2, numpy as np
    from PIL import Image
    from scipy import ndimage as nd
    S, N = 768, 512; BG = np.array([143, 141, 136], np.float32)
    def le(p):
        a = np.asarray(Image.open(p).convert('RGBA').resize((S, S), Image.LANCZOS)).astype(np.float32); return a[..., :3] * a[..., 3:] / 255 + BG * (1 - a[..., 3:] / 255)
    def traz(a, b, weigh):
        """Moves b over a: shift, turn and size, found on what the weight says did not change."""
        g = [cv2.GaussianBlur(cv2.cvtColor(x.astype(np.uint8), cv2.COLOR_RGB2GRAY), (0, 0), 1.5) for x in (a, b)]; M = np.eye(2, 3, dtype=np.float32)
        try: cc, M = cv2.findTransformECC(g[0], g[1], M, cv2.MOTION_AFFINE, (cv2.TERM_CRITERIA_EPS | cv2.TERM_CRITERIA_COUNT, 200, 1e-6), weigh, 5)
        except cv2.error: cc = 0
        return cc, M
    yy, xx = np.mgrid[0:S, 0:S] / S; face = np.exp(-(((xx - .5) / .2) ** 4 + ((yy - .61) / .285) ** 4)); near = np.exp(-(((xx - .5) / .2) ** 4 + ((yy - .56) / .24) ** 4)) > .12; outside = (face < .25).astype(np.uint8) * 255
    for q in who:
        base = le(os.path.join(RAW, f'frente-{q}.png')); sheet = [Image.fromarray(base.astype(np.uint8))]; patches = []
        for c in CARAS:
            p = os.path.join(RAW, f'rosto-{q}-{c}.png')
            if not os.path.exists(p): print(q, c, 'not painted'); patches.append(None); continue
            b = le(p); cc, M = traz(base, b, outside); b = cv2.warpAffine(b, M, (S, S), flags=cv2.INTER_LINEAR | cv2.WARP_INVERSE_MAP, borderMode=cv2.BORDER_REPLICATE)
            still = (face > .3) & (np.abs(b - base).max(-1) < 26)
            b = b + (np.median((base - b)[still], 0) if still.sum() > 500 else 0)
            d = nd.gaussian_filter(np.abs(b - base).max(-1), 2.0); a = nd.binary_closing(d > 17, iterations=7); a = nd.binary_opening(a, iterations=2); a = nd.binary_dilation(a, iterations=6)
            a = np.clip(nd.gaussian_filter(a.astype(np.float32), 5) * 1.25, 0, 1) * np.clip(face * 1.7, 0, 1); patches.append(np.dstack([b.clip(0, 255), a * 255]).astype(np.float32))
            print(q, c, 'match %.3f' % cc, 'moved %.1f %.1f' % (M[0, 2], M[1, 2]), 'covers %.0f%%' % (a.mean() * 100)); sheet.append(Image.fromarray((b * a[..., None] + base * (1 - a[..., None])).clip(0, 255).astype(np.uint8)))
        for f in trajes().get(q, []):
            other = le(os.path.join(REL, f'frente-{f}.png')) if f != q else base; cc, M = traz(other, base, near.astype(np.uint8) * 255) if f != q else (1, np.eye(2, 3, dtype=np.float32)); strip = Image.new('RGBA', (N * len(CARAS), N))
            for k, p in enumerate(patches):
                if p is not None: strip.paste(Image.fromarray(cv2.warpAffine(p, M, (S, S), flags=cv2.INTER_LINEAR | cv2.WARP_INVERSE_MAP).clip(0, 255).astype(np.uint8)).resize((N, N), Image.LANCZOS), (k * N, 0))
            strip.save(os.path.join(OUT, f'rosto-{f}.webp'), quality=88, method=5, exact=True); print('  ', f, 'match %.3f' % cc)
        o = Image.new('RGB', (S * len(sheet) // 2, S // 2))
        for k, im in enumerate(sheet): o.paste(im.resize((S // 2, S // 2)), (k * S // 2, 0))
        o.save(os.path.join(REL, f'caras-{q}.jpg'), quality=92)


cmd, *who = sys.argv[1:]; who = who or list(trajes()); {'pede': pede, 'monta': monta}[cmd](who)
