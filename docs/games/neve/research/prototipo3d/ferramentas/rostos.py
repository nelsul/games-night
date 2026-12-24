"""Puts each painted expression in the front view's place on the sheet. Then projetar.py paints the model with it."""
import numpy as np, cv2, os
from PIL import Image
os.chdir(os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), 'raw'))
sheet = Image.open('vistas_1.png').convert('RGBA'); base = np.asarray(Image.open('cabeca-frente.png')).astype(np.float32); X, Y = 406, 107; read = lambda f: np.asarray(Image.open(f).convert('RGBA')).astype(np.float32); left = lambda i: i[:, :i.shape[1] // 2]; right = lambda i: i[:, i.shape[1] // 2:]
flat = lambda i: (i[..., :3] * i[..., 3:] / 255 + 214 * (1 - i[..., 3:] / 255)).astype(np.uint8)
for name, half in (('decidido', left(read('rostos.png'))), ('grito', right(read('rostos.png'))), ('dor', left(read('rostos2.png'))), ('sorriso', right(read('rostos2.png')))):
    g = lambda i: cv2.GaussianBlur(cv2.cvtColor(flat(i), cv2.COLOR_RGB2GRAY), (0, 0), 1.5).astype(np.float32)
    k = 1.0; best = None
    for k in np.linspace(.8, 1.25, 19):      # a first guess of its size, by the hair, which doesn't change
        t = cv2.resize(g(base)[20:270, 120:540], None, fx=k, fy=k); im = g(half)
        if t.shape[0] >= im.shape[0] or t.shape[1] >= im.shape[1]: continue
        r = cv2.matchTemplate(im, t, cv2.TM_CCOEFF_NORMED); _, v, _, at = cv2.minMaxLoc(r)
        if best is None or v > best[0]: best = (v, k, at)
    v, k, at = best; M = np.array([[k, 0, at[0] - 120 * k], [0, k, at[1] - 20 * k]], np.float32)
    mask = np.zeros(half.shape[:2], np.uint8); mask[max(0, at[1]):int(at[1] + 262 * k), max(0, int(at[0] - 20 * k)):int(at[0] + 440 * k)] = 255   # the hair, which is the same in both
    cc, M = cv2.findTransformECC(g(base), g(half), M, cv2.MOTION_AFFINE, (3, 80, 1e-6), mask, 5); print(name, 'size %.3f' % k, 'agreement %.4f' % cc)
    w = cv2.warpAffine(half, M, (660, 660), flags=cv2.INTER_LINEAR | cv2.WARP_INVERSE_MAP)
    face = np.zeros((660, 660), np.float32); cv2.ellipse(face, (335, 370), (128, 150), 0, 0, 360, 1, -1); face[:235] = 0; face = cv2.GaussianBlur(face, (0, 0), 6)[..., None]
    out = base * (1 - face) + w * face; s = np.asarray(sheet).copy(); a = out[..., 3] > 128; s[Y:Y + 660, X:X + 660][a & (face[..., 0] > .01)] = out[a & (face[..., 0] > .01)].clip(0, 255).astype(np.uint8); Image.fromarray(s).save(f'vistas-{name}.png'); Image.fromarray(out.clip(0, 255).astype(np.uint8)).save(f'teste-{name}.png')
