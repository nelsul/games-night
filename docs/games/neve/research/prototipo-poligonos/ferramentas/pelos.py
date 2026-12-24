"""One wolf, three coats: makes the pale wolf's and the lean wolf's textures from the copper one's, for free. The eyes, the teeth and the mouth stay.
Run: python3 pelos.py     (with the Python that has numpy, Pillow and cv2)"""
import os, cv2, numpy as np
from PIL import Image
P = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), 'pagina', 'pecas'); im = np.asarray(Image.open(os.path.join(P, 'lobo_de_cobre.webp')).convert('RGB')).astype(np.float32) / 255; h, s, v = cv2.split(cv2.cvtColor(im, cv2.COLOR_RGB2HSV)); up = lambda x, a, b: np.clip((x - a) / (b - a), 0, 1)
eye = up(h, 34, 38) * up(s, .58, .68) * up(v, .5, .6) * (h < 70); mouth = ((h < 12) | (h > 330)) * up(s, .3, .42); keep = np.clip(cv2.GaussianBlur((eye + mouth).astype(np.float32), (0, 0), 1.6) * 1.3, 0, 1)[..., None]
copper = up(s, .42, .62)  # how much of the dyed coat, and not of the cream below, each dot is
coats = {
    'lobo_claro': (38 + 0 * h, s * (.34 - .02 * copper), np.clip(v ** .72 * (1.06 - .1 * copper), 0, 1)),
    'lobo_magro': (222 + 0 * h, .1 + .1 * copper, np.clip((v * (.62 - .2 * copper)) ** 1.05, 0, 1)),
}
import sys; sys.path.insert(0, os.path.dirname(os.path.abspath(__file__))); import mapa
Q, N, _ = mapa.mapa(os.path.join(P, 'lobo_de_cobre.glb'), 1024); big = lambda x: cv2.resize(x, im.shape[1::-1]); Q, N = big(Q), big(N)
rib = up(Q[..., 0], -.24, -.18) * up(-Q[..., 0], -.1, -.05) * up(Q[..., 1], .25, .3) * up(-Q[..., 1], -.49, -.44) * up(np.abs(N[..., 2]), .3, .6); rib *= up(np.sin(Q[..., 0] * 118 + (Q[..., 1] - .38) * 14), -.1, .75)
h_, s_, v_ = coats['lobo_magro']; coats['lobo_magro'] = (h_, s_, v_ * (1 - .5 * cv2.GaussianBlur(rib.astype(np.float32), (0, 0), 2)))
for name, c in coats.items(): new = cv2.cvtColor(cv2.merge([x.astype(np.float32) for x in c]), cv2.COLOR_HSV2RGB); Image.fromarray(((im * keep + new * (1 - keep)) * 255).clip(0, 255).astype(np.uint8)).save(os.path.join(P, name + '.webp'), quality=88, method=5); print(name)
