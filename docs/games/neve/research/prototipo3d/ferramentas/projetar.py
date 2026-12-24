"""Paints a model with our own four views: each point takes its color from the view that sees it best.
The views are first lined up with the model by optical flow. More sheets (other expressions) are laid exactly as the first.
Run: python3 projetar.py model.npz sheet.png out.png [--lado 4096] [--tipo corpo|busto|bicho] [other.png other-out.png ...]"""
import sys, numpy as np, cv2
from PIL import Image
from scipy import ndimage as nd
args = sys.argv[1:]; opt = {k: args.pop(args.index(k) + 1) for k in ('--lado', '--tipo') if k in args}; args = [a for a in args if a[:2] != '--']
npz, sheet, out = args[:3]; more = list(zip(args[3::2], args[4::2])); SIZE = int(opt.get('--lado', 4096)); KIND = opt.get('--tipo', 'corpo')
d = np.load(npz); V, Nn, T, UV = d['v'], d['n'], d['tri'], d['uv']; R = 1400; H = 1.0
tex = np.asarray(Image.open(npz.replace('.npz', '-tripo.png')).convert('RGB')).astype(np.float32)
VIEWS = {'frente': ((1, 0, 0), (0, 1, 0)), 'esquerda': ((0, 1, 0), (-1, 0, 0)), 'costas': ((-1, 0, 0), (0, -1, 0)), 'direita': ((0, -1, 0), (1, 0, 0))}  # toward the camera, and the picture's right


def raster(P, attrs, w, h, depth=None):
    """Fills triangles P (n,3,2) with their corners' attributes; the nearest wins when there is a depth."""
    A = np.zeros((h, w, attrs.shape[-1]), np.float32); Z = np.full((h, w), -1e9, np.float32); hit = np.zeros((h, w), bool)
    lo = np.maximum(np.floor(P.min(1) - .5), 0).astype(int); hi = np.minimum(np.ceil(P.max(1) + .5), (w - 1, h - 1)).astype(int)
    e1, e2 = P[:, 1] - P[:, 0], P[:, 2] - P[:, 0]; D = e1[:, 0] * e2[:, 1] - e1[:, 1] * e2[:, 0]
    for i in np.nonzero(np.abs(D) > 1e-9)[0]:
        (x0, y0), (x1, y1) = lo[i], hi[i]
        if x1 < x0 or y1 < y0: continue
        ys, xs = np.mgrid[y0:y1 + 1, x0:x1 + 1]; qx, qy = xs - P[i, 0, 0], ys - P[i, 0, 1]
        b = (qx * e2[i, 1] - qy * e2[i, 0]) / D[i]; c = (qy * e1[i, 0] - qx * e1[i, 1]) / D[i]; a = 1 - b - c; m = (a >= -.02) & (b >= -.02) & (c >= -.02)
        if not m.any(): continue
        if depth is not None:
            z = a * depth[i, 0] + b * depth[i, 1] + c * depth[i, 2]; m &= z > Z[y0:y1 + 1, x0:x1 + 1]; Z[y0:y1 + 1, x0:x1 + 1][m] = z[m]
        A[y0:y1 + 1, x0:x1 + 1][m] = (a[m][:, None] * attrs[i, 0] + b[m][:, None] * attrs[i, 1] + c[m][:, None] * attrs[i, 2]); hit[y0:y1 + 1, x0:x1 + 1] |= m
    return A, Z, hit


# Our views, cut out of the sheet, all at one scale.
ims = [np.asarray(Image.open(f).convert('RGBA')).astype(np.float32) for f in [sheet] + [m[0] for m in more]]; im = ims[0]; lab, n = nd.label(nd.binary_dilation(im[::8, ::8, 3] > 100, iterations=2))
bx = sorted([s for i, s in enumerate(nd.find_objects(lab)) if (lab[s] == i + 1).sum() > 4000], key=lambda s: s[1].start)
top, bot = min(s[0].start for s in bx) * 8, max(s[0].stop for s in bx) * 8
z0, z1 = V[:, 2].min(), V[:, 2].max(); tall = z1 - z0; k = R * .94 / max(tall, np.ptp(V[:, 0]), np.ptp(V[:, 1]))  # pixels to a unit
FACE = {'corpo': lambda p: p[..., 2] > .335, 'busto': lambda p: p[..., 2] > -9, 'bicho': lambda p: (p[..., 0] > .3) & (p[..., 2] > .06)}[KIND]; BG = np.array([214, 208, 196], np.float32)
tuv = UV.reshape(-1, 2); tc = np.stack([tuv[:, 0] * (tex.shape[1] - 1), (1 - tuv[:, 1]) * (tex.shape[0] - 1)], 1).astype(np.float32)
P = np.stack([UV[..., 0] * SIZE - .5, (1 - UV[..., 1]) * SIZE - .5], -1); pos, _, hit = raster(P, np.concatenate([V[T], Nn[T]], -1).astype(np.float32), SIZE, SIZE)
X, NX = pos[..., :3], pos[..., 3:]; NX /= np.linalg.norm(NX, axis=-1, keepdims=True) + 1e-9
accs = [np.zeros((SIZE, SIZE, 3), np.float32) for _ in ims]; ws = np.zeros((SIZE, SIZE), np.float32)
for s, (name, (dv, rv)) in zip(bx, VIEWS.items()):
    dv, rv = np.array(dv, float), np.array(rv, float)
    to = lambda p: np.stack([(p @ rv) * k + R / 2, (z1 - p[..., 2]) * k + R * .03], -1)
    # The model as it looks now from this side: its texture's color and its depth.
    uvc, Z, seen = raster(to(V)[T], UV.astype(np.float32), R, R, (V @ dv)[T])
    now = cv2.remap(tex, (uvc[..., 0] * (tex.shape[1] - 1)).astype(np.float32), ((1 - uvc[..., 1]) * (tex.shape[0] - 1)).astype(np.float32), cv2.INTER_LINEAR); now[~seen] = BG
    # Ours, brought to the same frame.
    x0, x1 = s[1].start * 8 - 12, s[1].stop * 8 + 12; qs = []
    for i in ims: q = i[top:bot, max(x0, 0):x1]; a = q[..., 3:] / 255; qs.append(np.dstack([q[..., :3] * a + BG * (1 - a), q[..., 3]]))
    q = qs[0]
    xs = np.nonzero(seen.any(0))[0]; cxm = (xs[0] + xs[-1]) / 2; aa = np.nonzero((q[..., 3] > 128).any(0))[0]; cxp = (aa[0] + aa[-1]) / 2; f = q.shape[0] / (tall * k)
    fx = f if KIND == 'corpo' else (aa[-1] - aa[0]) / (xs[-1] - xs[0])      # the model may be a little longer or wider than the painting
    gx, gy = np.meshgrid(np.arange(R, dtype=np.float32), np.arange(R, dtype=np.float32)); mx, my = (gx - cxm) * fx + cxp, (gy - R * .03) * f
    ours = cv2.remap(q, mx.astype(np.float32), my.astype(np.float32), cv2.INTER_AREA, borderValue=(214.0, 208.0, 196.0, 0.0))
    flow = cv2.DISOpticalFlow_create(cv2.DISOPTICAL_FLOW_PRESET_MEDIUM); flow.setFinestScale(1); g = lambda i: cv2.GaussianBlur(cv2.cvtColor(i[..., :3].clip(0, 255).astype(np.uint8), cv2.COLOR_RGB2GRAY), (0, 0), 1.6)
    F = flow.calc(g(now), g(ours), None); F = np.where(seen[..., None], F, 0); raw = F.clip(-26, 26); F = cv2.GaussianBlur(raw, (0, 0), 15) / (cv2.GaussianBlur(seen.astype(np.float32), (0, 0), 15)[..., None] + 1e-3)
    # The head moves as one piece: a flow of its own for each eye would change his face.
    neck = {'corpo': R * .03 + (z1 - .335) * k, 'busto': R * .03 + tall * .8 * k, 'bicho': R * .03 + (z1 - .07) * k}[KIND]; hd = seen & (gy < neck); A = np.stack([gx[hd], gy[hd], np.ones(hd.sum())], 1)
    for _ in range(3):
        fitx = [np.linalg.lstsq(A, raw[..., j][hd], rcond=None)[0] for j in (0, 1)]; res = np.hypot(*[A @ fitx[j] - raw[..., j][hd] for j in (0, 1)]); keep = res < np.percentile(res, 70); hd2 = np.zeros_like(hd); hd2[hd] = keep; hd = hd2; A = A[keep]
    whole = np.dstack([gx * c[0] + gy * c[1] + c[2] for c in fitx]); t = np.clip((neck + 30 - gy) / 60, 0, 1)[..., None] * (KIND == 'corpo' or name == 'frente'); F = (F * (1 - t) + whole * t).astype(np.float32)
    # What each texel sees of it. Paws are small: their toes are worth a slanted look.
    p = to(X).astype(np.float32); zt = X @ dv; zs = cv2.remap(cv2.dilate(Z, cv2.getStructuringElement(cv2.MORPH_ELLIPSE, (23, 23))), p[..., 0], p[..., 1], cv2.INTER_NEAREST, borderValue=-1e9)
    c = NX @ dv; ok = hit & (c > (np.where(X[..., 2] < z0 + .09, .2, .4) if KIND == 'bicho' else .12)) & (zt > zs - (.11 if KIND == 'busto' else .035)); fl = cv2.remap(F, p[..., 0], p[..., 1], cv2.INTER_LINEAR); u = p + fl
    sx, sy = (u[..., 0] - cxm) * fx + cxp, (u[..., 1] - R * .03) * f; cols = [cv2.remap(i, sx.astype(np.float32), sy.astype(np.float32), cv2.INTER_LINEAR, borderValue=(214.0, 208.0, 196.0, 0.0)) for i in qs]
    ok &= cv2.remap(cv2.erode(q[..., 3], np.ones((15, 15) if KIND == 'bicho' else (9, 9))), sx.astype(np.float32), sy.astype(np.float32), cv2.INTER_LINEAR) > 200
    w = np.where(ok, np.clip(c, 0, 1) ** 7, 0)
    if name == 'frente': w = np.where(ok & FACE(X) & (c > .3), w * 6 + (6 if KIND == 'bicho' else .35), w)      # the face is one painting, never a seam across an eye
    for a_, col in zip(accs, cols): a_ += col[..., :3] * w[..., None]
    ws += w; print(name, 'flow mean %.1f px' % np.abs(F[seen]).mean(), 'covers %.0f%%' % (100 * ok.sum() / hit.sum()), flush=True)
old = cv2.remap(tex, *np.meshgrid(np.linspace(0, tex.shape[1] - 1, SIZE, dtype=np.float32), np.linspace(0, tex.shape[0] - 1, SIZE, dtype=np.float32)), cv2.INTER_LINEAR)
# Where no view reaches, Tripo's color, brought to ours: what each of its colors became elsewhere.
known = hit & (ws > .05); small = old[::8, ::8].reshape(-1, 3); _, _, cent = cv2.kmeans(small[hit[::8, ::8].reshape(-1)], 9, None, (3, 20, .5), 3, cv2.KMEANS_PP_CENTERS)
near = np.stack([((old - c) ** 2).sum(-1) for c in cent], -1).argmin(-1); mine = accs[0] / np.maximum(ws, 1e-6)[..., None]
for k in range(len(cent)):
    m = known & (near == k)
    if m.sum() > 500: old[near == k] += np.median(mine[m], 0) - np.median(old[m], 0)
if KIND == 'bicho':     # what no view reaches on an animal takes the color of the fur around it, never of a line or of the mouth
    from scipy.spatial import cKDTree
    st = 6; m_ = known[::st, ::st] & (ws[::st, ::st] > .2); c_ = mine[::st, ::st][m_]; p_ = X[::st, ::st][m_]; lum = c_ @ [.3, .6, .1]; fur = (lum > 175) & (c_[:, 0] - c_[:, 1] < 28); tree = cKDTree(p_[fur]); cf = c_[fur]
    far = hit & (ws < .05); ys_, xs_ = np.nonzero(far[::4, ::4]); _, near_ = tree.query(X[ys_ * 4, xs_ * 4], k=90, workers=-1); low = np.zeros((SIZE // 4, SIZE // 4, 3), np.float32); low[ys_, xs_] = cf[near_].mean(1)
    ii = nd.distance_transform_edt(low[..., 0] == 0, return_distances=False, return_indices=True); up = cv2.resize(low[ii[0], ii[1]], (SIZE, SIZE), interpolation=cv2.INTER_LINEAR); old = np.where(hit[..., None], up, old)
print('left to Tripo %.1f%%' % (100 * (hit & (ws < .004)).sum() / hit.sum())); ii = nd.distance_transform_edt(~hit, return_distances=False, return_indices=True)
for acc, f in zip(accs, [out] + [m[1] for m in more]):
    soft = .03 if KIND == 'bicho' else .004; new = (acc + old * soft) / (ws + soft)[..., None]; new = new[ii[0], ii[1]]                                # the color goes on past each island's edge
    Image.fromarray(new.clip(0, 255).astype(np.uint8)).save(f)
