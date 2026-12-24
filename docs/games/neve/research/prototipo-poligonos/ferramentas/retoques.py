"""The last touch of paint on some creatures, for free, always from the texture as it was delivered (raw/leve/<id>.png).

Run: python3 retoques.py [id ...]     (with the Python that has numpy, Pillow, scipy and cv2; after the skeleton is made)
Ice has three tones, dark in the creases and white on the ridges, and one accent; the reaper's hat loses its ribbon; the ferryman has no face.
"""
import os, sys, cv2, numpy as np
from PIL import Image
from scipy import ndimage as nd
sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
import mapa
ROOT = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); PECAS = os.path.join(ROOT, 'pagina', 'pecas'); S = 2048
up = lambda x, a, b: np.clip((x - a) / (b - a), 0, 1) ** 2 * (3 - 2 * np.clip((x - a) / (b - a), 0, 1))
rgb = lambda *c: np.array(c, np.float32) / 255
mix = lambda a, b, k: a * (1 - k[..., None]) + b * k[..., None]


def limpa(i):
    """As entregar.sh does: dots no ray reached take the color of the nearest painted one."""
    a = np.asarray(Image.open(os.path.join(ROOT, 'raw', 'leve', i + '.png')).convert('RGB')); hole = nd.binary_dilation(a.max(-1) < 14, iterations=2); at = nd.distance_transform_edt(hole, return_distances=False, return_indices=True); return a[tuple(at)].astype(np.float32) / 255


def lugar(i):
    P, N, on = mapa.mapa(os.path.join(PECAS, i + '.glb'), S // 2); at = nd.distance_transform_edt(~on, return_distances=False, return_indices=True); big = lambda x: cv2.resize(x[tuple(at)], (S, S), interpolation=cv2.INTER_LINEAR); return big(P), big(N), on


def gelo(i, tons, arestas=.34, fundos=.6, topo=.12, base=.2):
    """Light and dark as they were painted, stretched to the whole ramp; ridges catch the light and creases go deep."""
    im = limpa(i); P, N, on = lugar(i); v = im @ np.array([.3, .59, .11], np.float32); m = cv2.resize(on.astype(np.uint8), (S, S), interpolation=cv2.INTER_NEAREST) > 0; lo, hi = np.percentile(v[m], (4, 96)); v = np.clip((v - lo) / (hi - lo), 0, 1); r, d = mapa.edges(os.path.join(PECAS, i + '.glb'), S, 5)
    r, d = cv2.GaussianBlur(r, (0, 0), 2.2) * 1.15, cv2.GaussianBlur(d, (0, 0), 4) * 1.6; v = np.clip(.1 + v * .74 + r * arestas - d * fundos + topo * up(N[..., 1], .3, .85) - base * up(-N[..., 1], .1, .8), 0, 1); stops = np.linspace(0, 1, len(tons)); out = np.stack([np.interp(v, stops, [t[c] / 255 for t in tons]) for c in range(3)], -1).astype(np.float32); return im, out, P, N, v


def grava(i, a): Image.fromarray((np.clip(a, 0, 1) * 255).astype(np.uint8)).save(os.path.join(PECAS, i + '.webp'), quality=90, method=5); print(i)
def perto(P, *c): return np.linalg.norm(P - np.array(c, np.float32), axis=-1)


def gelido():
    im, a, P, N, v = gelo('gelido', [(10, 34, 72), (38, 100, 152), (112, 180, 214), (236, 249, 253)]); d = perto(P, .1, .66, 0); a = mix(a, rgb(14, 70, 190) * (.55 + v[..., None] * .9), up(-d, -.13, -.05) * .85); a = mix(a, rgb(150, 226, 255), up(-d, -.045, -.012) * .9)
    eyes = up(-np.minimum(perto(P, .15, .905, .034), perto(P, .15, .905, -.034)), -.02, -.01); return mix(a, rgb(238, 252, 255), eyes * .9)


def gargula_de_gelo():
    im, a, P, N, v = gelo('gargula_de_gelo', [(9, 22, 48), (34, 78, 122), (88, 146, 184), (214, 236, 246)], arestas=.3); wing = up(-P[..., 0] - .42 * np.maximum(np.abs(P[..., 2]) - .08, 0), .06, .085) * up(np.abs(P[..., 2]), .075, .11) * up(P[..., 1], .48, .54); a = mix(a, a * rgb(150, 150, 255) * 1.02 + rgb(10, 8, 34), wing * .75)
    horn = np.maximum(up(P[..., 1], .925, .95), up(P[..., 0], .115, .135) * up(-P[..., 1], -.045, -.03)); a = mix(a, rgb(30, 34, 74) + v[..., None] * rgb(120, 130, 170), horn * .85); eyes = up(-np.minimum(perto(P, .098, .852, .036), perto(P, .098, .852, -.036)), -.021, -.011); return mix(a, rgb(240, 252, 255), eyes)


def uivante():
    im, a, P, N, v = gelo('uivante', [(16, 44, 96), (58, 114, 178), (142, 194, 228), (248, 252, 255)], arestas=.26, fundos=.72); low = up(-P[..., 1], -.42, -.08) + up(np.abs(P[..., 0]) * (P[..., 0] < -.3), .34, .62); a = mix(a, rgb(26, 78, 158) + v[..., None] * rgb(110, 130, 90), np.clip(low, 0, 1) * .6); return a


def invernia():
    im, a, P, N, v = gelo('invernia', [(12, 40, 84), (62, 122, 176), (150, 200, 228), (244, 251, 255)], arestas=.2, fundos=.55); g = im.mean(-1, keepdims=True); own = (g + (im - g) * 1.45) * .88; return mix(own, a, np.full(P.shape[:2], .55, np.float32))


def ceifador_de_palha():
    im = limpa('ceifador_de_palha'); P, N, on = lugar('ceifador_de_palha'); h, s, v = cv2.split(cv2.cvtColor(im, cv2.COLOR_RGB2HSV)); red = ((h < 14) | (h > 345)) * up(s, .4, .5) * (P[..., 1] > .84); red = cv2.GaussianBlur(cv2.dilate(red.astype(np.float32), np.ones((5, 5))), (0, 0), 1.2); rope = rgb(74, 54, 38) * (.45 + v[..., None] * .8)
    a = mix(im, rope, np.clip(red, 0, 1)); hat = up(P[..., 1], .865, .9) * (1 - np.clip(red, 0, 1)); return mix(a, a * rgb(214, 196, 178), hat * .8)  # a hat older than the rest of him


def barqueiro():
    im = limpa('barqueiro'); P, N, on = lugar('barqueiro'); face = up(P[..., 0], .044, .052) * up(-np.abs(P[..., 2]), -.072, -.064) * up(P[..., 1], .765, .78) * up(-P[..., 1], -.895, -.885); dark = im.max(-1) < .42; eye = up(P[..., 0], .055, .06) * (P[..., 1] > .83) * (P[..., 1] < .885) * (np.abs(P[..., 2]) < .058); k = np.maximum(face * cv2.GaussianBlur(dark.astype(np.float32), (0, 0), 1), eye); return mix(im, rgb(9, 10, 14), np.clip(k, 0, 1))


TODOS = {f.__name__: f for f in (gelido, gargula_de_gelo, uivante, invernia, ceifador_de_palha, barqueiro)}
if __name__ == '__main__':
    for i in sys.argv[1:] or TODOS: grava(i, TODOS[i]())
