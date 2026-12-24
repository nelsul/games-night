"""Puts each expression painted on the bald head over the bald turnaround's front view, for projetar.py.
Only the face changes, so skull and ears say where it goes. Run: python3 rostos_busto.py"""
import numpy as np, cv2, os
from PIL import Image
os.chdir(os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), 'raw'))
read = lambda f: np.asarray(Image.open(f).convert('RGBA')).astype(np.float32); sheet = read('busto_careca.png'); W = sheet.shape[1]; a = sheet[:, :W // 4, 3] > 128
ys, xs = np.nonzero(a); y0, y1, x0, x1 = ys.min(), ys.max() + 1, xs.min(), xs.max() + 1; base = sheet[y0:y1, x0:x1]; H = y1 - y0
gray = lambda i: cv2.cvtColor((i[..., :3] * i[..., 3:] / 255 + 214 * (1 - i[..., 3:] / 255)).astype(np.uint8), cv2.COLOR_RGB2GRAY)
for name, f, right in (('decidido', 'rostos_c', 0), ('grito', 'rostos_c', 1), ('dor', 'rostos2_c', 0), ('sorriso', 'rostos2_c', 1)):
    i = read(f + '.png'); w = i.shape[1] // 2; i = i[:, w * right:w * (right + 1)]; b = i[..., 3] > 128; yy, xx = np.nonzero(b)
    s = (yy.max() + 1 - yy.min()) / H; M = np.array([[s, 0, xx.min()], [0, s, yy.min()]], np.float32); k = .5     # skull top and neck cut give the first guess
    small = cv2.resize(gray(base), None, fx=k, fy=k); T = M.copy(); T[:, :2] /= k; mask = np.full(small.shape, 255, np.uint8); mask[int(H * .36 * k):int(H * .8 * k), int(base.shape[1] * .25 * k):int(base.shape[1] * .75 * k)] = 0
    im = gray(i); cc, T = cv2.findTransformECC(cv2.GaussianBlur(small, (0, 0), 1), cv2.GaussianBlur(im, (0, 0), .6), T, cv2.MOTION_AFFINE, (3, 100, 1e-6), None, 3)
    big = T.copy(); big[:, :2] *= k; put = cv2.warpAffine(i, big, (base.shape[1], H), flags=cv2.INTER_CUBIC | cv2.WARP_INVERSE_MAP)
    face = np.zeros((H, base.shape[1]), np.float32); cv2.ellipse(face, (base.shape[1] // 2, int(H * .58)), (int(base.shape[1] * .37), int(H * .27)), 0, 0, 360, 1, -1); face = cv2.GaussianBlur(face, (0, 0), 14)[..., None]
    col = put[..., :3] + (np.median(base[int(H * .2):int(H * .28), base.shape[1] // 2 - 60:base.shape[1] // 2 + 60, :3], (0, 1)) - np.median(put[int(H * .2):int(H * .28), base.shape[1] // 2 - 60:base.shape[1] // 2 + 60, :3], (0, 1)))
    o = sheet.copy(); q = o[y0:y1, x0:x1]; keep = q[..., 3:].copy(); q[..., :3] = q[..., :3] * (1 - face) + col * face; q[..., 3:] = keep; Image.fromarray(o.clip(0, 255).astype(np.uint8)).save(f'busto-{name}.png'); Image.fromarray(q.clip(0, 255).astype(np.uint8)).resize((q.shape[1] // 2, H // 2)).save(f'teste-b{name}.png'); print(name, 'agreement %.4f' % cc)
