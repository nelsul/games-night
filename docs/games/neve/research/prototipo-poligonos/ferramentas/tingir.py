"""Gives other colors to parts of an outfit that is already on the page, for free: a range of hues, between two heights of the body.

Run: python3 tingir.py [id ...]     (with the Python that has numpy, Pillow, scipy and cv2; again after entregar.sh)
The texture as it was delivered stays in raw/leve/<id>-antes.webp, and it always starts from it.
"""
import json, os, shutil, struct, sys
import cv2, numpy as np
from PIL import Image
HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
# where: heights from the ground (0 to 1), how far from the middle at most and at least; which: hues in degrees, least saturation, least and most light
# to: another hue (None: the same), times the saturation, times the light
CORES = {
    'cavaleiro-escamas': [dict(y=(.45, .57), x=(0, .1), hue=(5, 50), sat=(.08, .62), val=(.5, 1), to=(205, .3, .86))],  # the fish of the buckle looked like a hand
    'monge-bronze': [dict(y=(0, .79), x=(0, 1), hue=(30, 52), sat=(.3, 1), val=(.3, 1), to=(158, .5, .94))],  # old bronze goes green
    'barda-latao': [dict(y=(0, .7), x=(0, 1), hue=(28, 52), sat=(.3, 1), val=(.35, 1), to=(14, .78, 1)), dict(y=(.7, .77), x=(.09, 1), hue=(28, 52), sat=(.3, 1), val=(.35, 1), to=(14, .78, 1))],
    'cavaleira-trigal': [dict(y=(0, .79), x=(0, 1), hue=(32, 54), sat=(.3, 1), val=(.4, 1), to=(None, .5, 1.12))],
    'tanque-muralha': [dict(y=(0, .79), x=(0, 1), hue=(-14, 16), sat=(.42, 1), val=(.15, 1), to=(92, .62, .92)), dict(y=(0, .79), x=(0, 1), hue=(-180, 180), sat=(0, .24), val=(.12, 1), to=(212, 1.5, .8))],
}



def mesh(p):
    b = open(p, 'rb').read(); n = struct.unpack('<I', b[12:16])[0]; j = json.loads(b[20:20 + n]); o = 28 + n; pr = next(m for m in j['meshes'])['primitives'][0]
    def acc(i):
        a = j['accessors'][i]; v = j['bufferViews'][a['bufferView']]; t = {5126: np.float32, 5123: np.uint16, 5125: np.uint32, 5121: np.uint8}[a['componentType']]; k = {'SCALAR': 1, 'VEC2': 2, 'VEC3': 3, 'VEC4': 4}[a['type']]; s = o + v.get('byteOffset', 0) + a.get('byteOffset', 0); step = v.get('byteStride') or k * t().itemsize
        r = np.ndarray((a['count'], k), t, b, s, (step, t().itemsize)).astype(np.float64); return r / np.iinfo(t).max if a.get('normalized') else r
    p, uv, ix = acc(pr['attributes']['POSITION']), acc(pr['attributes']['TEXCOORD_0']), acc(pr['indices']).astype(int).reshape(-1, 3); up = int(np.argmax(p.max(0) - p.min(0))); tall = np.ptp(p[:, up])
    if 'POSITION' and abs(p[:, up].max()) < abs(p[:, up].min()) * .02: p[:, up] *= -1
    side = max((a for a in range(3) if a != up), key=lambda a: np.ptp(p[:, a])); return (p[:, up] - p[:, up].min()) / tall, np.abs(p[:, side] - (p[:, side].max() + p[:, side].min()) / 2) / tall, uv, ix


for i in sys.argv[1:] or list(CORES):
    page, old = os.path.join(HERE, 'pagina', 'pecas', i + '.webp'), os.path.join(HERE, 'raw', 'leve', i + '-antes.webp')
    if not os.path.exists(old): shutil.copy(page, old)
    im = np.asarray(Image.open(old).convert('RGB')).astype(np.float32) / 255; H, W = im.shape[:2]; y, x, uv, ix = mesh(page[:-5] + '.glb'); hsv = cv2.cvtColor(im, cv2.COLOR_RGB2HSV); out = im.copy()
    for c in CORES[i]:
        cy, cx = y[ix].mean(1), x[ix].mean(1); ok = (cy >= c['y'][0]) & (cy <= c['y'][1]) & (cx >= c['x'][0]) & (cx <= c['x'][1]); mask = np.zeros((H, W), np.uint8)
        for t in (uv[ix[ok]] * [W, H]).round().astype(np.int32): cv2.fillConvexPoly(mask, t, 255)
        mask = cv2.dilate(mask, np.ones((5, 5), np.uint8)) > 0; h = (hsv[..., 0] + 180) % 360 - 180; soft = lambda v, a, b, w: np.clip((v - a) / w + 1, 0, 1) * np.clip((b - v) / w + 1, 0, 1)
        k = mask * soft(h, *c['hue'], 4) * soft(hsv[..., 1], *c['sat'], .05) * soft(hsv[..., 2], *c['val'], .06); n = hsv.copy(); hue, s, v = c['to']
        if hue is not None: n[..., 0] = hue
        n[..., 1] = np.clip(n[..., 1] * s, 0, 1); n[..., 2] = np.clip(n[..., 2] * v, 0, 1); k = cv2.GaussianBlur(k.astype(np.float32), (0, 0), .8)[..., None]; out = out * (1 - k) + cv2.cvtColor(n, cv2.COLOR_HSV2RGB) * k; print(i, 'covers %.0f%%' % (k.mean() * 100))
    Image.fromarray((out * 255).clip(0, 255).astype(np.uint8)).save(page, quality=88, method=6)
