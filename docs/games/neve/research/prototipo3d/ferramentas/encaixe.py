"""Finds how each head goes on the body: a size and a place. The four view sheets show the same face in the same spot, so
the pictures give a first answer and the shapes correct it. Writes raw/encaixe.json. Run: python3 encaixe.py"""
import json, os, numpy as np
from PIL import Image
from scipy import ndimage as nd
from scipy.spatial import cKDTree
os.chdir(os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), 'raw')); Image.MAX_IMAGE_PIXELS = None
def sheet(f):
    a = np.asarray(Image.open(f).convert('RGBA'))[::4, ::4, 3] > 128; lab, n = nd.label(nd.binary_dilation(a, iterations=3)); bx = sorted([s for i, s in enumerate(nd.find_objects(lab)) if (lab[s] == i + 1).sum() > 9000], key=lambda s: s[1].start); b = bx[1]; q = a[b]; xs = np.nonzero(q.any(0))[0]
    top, bot = [np.nonzero(a.any(1))[0][i] for i in (0, -1)]; return top, bot, b[1].start + (xs[0] + xs[-1]) / 2      # the second view is his left side
def icp(A, B, s=1.0, t=np.zeros(3), n=40, keep=.7, size=True):
    """A small enlargement and a shift that bring A onto B."""
    tree = cKDTree(B)
    for _ in range(n):
        P = A * s + t; d, i = tree.query(P); k = d <= np.quantile(d, keep); a, b = A[k], B[i[k]]; ca, cb = a.mean(0), b.mean(0)
        if size: s = ((a - ca) * (b - cb)).sum() / ((a - ca) ** 2).sum()
        t = cb - ca * s
    return float(s), t, float(np.sqrt((d[k] ** 2).mean()))
M = {k: np.load(f'{k}_p2.npz')['v'] for k in ('bcurto', 'bcareca', 'brabo', 'bento')}; G = {k: sheet(f'busto_{k[1:]}.png') for k in ('bcurto', 'bcareca', 'brabo')}; tall = {k: np.ptp(M[k][:, 2]) for k in G}; px = {k: (G[k][1] - G[k][0]) / tall[k] for k in G}
out = {}; face = lambda v: v[(v[:, 0] > .12) & (np.abs(v[:, 1]) < .2) & (v[:, 2] > -.26) & (v[:, 2] < .1)]
for k in ('bcareca', 'brabo'):
    s = px[k] / px['bcurto']; t = np.array([(G['bcurto'][2] - G[k][2]) / px['bcurto'], 0, M['bcurto'][:, 2].max() - (G[k][0] - G['bcurto'][0]) / px['bcurto'] - M[k][:, 2].max() * s]); first = (round(float(s), 4), t.round(4).tolist())
    f = M[k] * s + t; s2, t2, e = icp(face(f), M['bcurto']); out[k] = (s * s2, t * s2 + t2); print(k, 'pictures say', first, 'shapes', round(s2, 4), t2.round(4).tolist(), 'left %.4f' % e)
body = M['bento']; head = body[body[:, 2] > .355]; A = M['bcurto'][M['bcurto'][:, 2] > -.24]; s = np.ptp(head[:, 1]) / np.ptp(A[:, 1]); t = np.array([head[:, 0].mean() - A[:, 0].mean() * s, 0, head[:, 2].max() - A[:, 2].max() * s]); s, t, e = icp(A, head, s, t, 80, .8); t[1] = 0; print('on the body', round(s, 4), t.round(4).tolist(), 'left %.4f' % e, 'chin at', round(-.27 * s + t[2], 3))
res = {'bcurto': (s, t)}
for k in out: res[k] = (out[k][0] * s, out[k][1] * s + t)
json.dump({k: [float(a), [float(x) for x in b]] for k, (a, b) in res.items()}, open('encaixe.json', 'w'), indent=1); print({k: (round(float(a), 4), np.round(b, 4).tolist()) for k, (a, b) in res.items()})
b = M['bcareca']; [print('neck z', z, 'x', b[np.abs(b[:, 2] - z) < .012][:, 0].min().round(3), b[np.abs(b[:, 2] - z) < .012][:, 0].max().round(3), 'y', b[np.abs(b[:, 2] - z) < .012][:, 1].max().round(3)) for z in (-.3, -.34, -.38, -.42, -.46, -.49)]
b = body; [print('body z', z, 'x', b[np.abs(b[:, 2] - z) < .006][:, 0].min().round(3), b[np.abs(b[:, 2] - z) < .006][:, 0].max().round(3), 'y', b[np.abs(b[:, 2] - z) < .006][:, 1].max().round(3)) for z in (.28, .3, .32, .34, .36, .38)]
