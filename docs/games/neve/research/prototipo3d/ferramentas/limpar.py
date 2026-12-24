"""Cleans a painted model's texture, piece by piece, knowing where on the body each texel is.
careca: no painted outlines outside eyes, brows, nose, mouth and ears (the page draws the outline itself).
cabelo: a lock of hair has no skin on it; and the alpha says what is hair, to cut it from the head it came with.
lobo: no leftovers of outline on the tail and the back, no line down the legs.
Run: python3 limpar.py careca|cabelo:1,2+0|lobo model.npz picture.png out.png [picture2 out2 ...]"""
import sys, numpy as np, cv2
from PIL import Image
from scipy import ndimage as nd
from scipy.sparse import coo_matrix
from scipy.sparse.csgraph import connected_components
kind, npz = sys.argv[1:3]; kind, _, which = kind.partition(':'); which, _, base = which.partition('+'); pairs = list(zip(sys.argv[3::2], sys.argv[4::2])); d = np.load(npz); V, T, UV = d['v'], d['tri'], d['uv']; S = Image.open(pairs[0][0]).size[0]
ids = np.full((S, S), -1, np.int32); P = np.round(np.stack([UV[..., 0] * S - .5, (1 - UV[..., 1]) * S - .5], -1) * 16).astype(np.int32)
for i, p in enumerate(P): cv2.fillConvexPoly(ids, p, i, shift=4)
hit = ids >= 0; C = V[T].mean(1)[np.maximum(ids, 0)]
u, inv = np.unique(np.round(V, 5), axis=0, return_inverse=True); W = inv.ravel()[T]
def shells(tris):
    g = coo_matrix((np.ones(len(tris) * 3), (np.r_[tris[:, 0], tris[:, 1], tris[:, 2]], np.r_[tris[:, 1], tris[:, 2], tris[:, 0]])), shape=(len(u),) * 2); return connected_components(g, False)[1][tris[:, 0]]
shell = shells(W); size = np.bincount(shell); order = np.argsort(-size); rank = np.empty(len(size), int); rank[order] = range(len(size)); shell = rank[shell]; SH = np.where(hit, shell[np.maximum(ids, 0)], -1)
lum = lambda i: i @ np.array([.3, .6, .1], np.float32)
def fill(img, bad, good, soft):
    """What is bad takes the color of the nearest good texel, softened."""
    ii = nd.distance_transform_edt(~good, return_distances=False, return_indices=True); near = img[ii[0], ii[1]]; near = cv2.GaussianBlur(near, (0, 0), soft); return np.where(bad[..., None], near, img)
for src, out in pairs:
    a = np.asarray(Image.open(src).convert('RGB')).astype(np.float32); L = lum(a); alpha = None
    if kind == 'careca':
        x, y, z = C[..., 0], C[..., 1], C[..., 2]; eyes = (x > .1) & (z > -.02) & (z < .22); mouth = (x > .2) & (np.abs(y) < .15) & (z > -.235) & (z < .02); ears = (np.abs(y) > .235) & (x < .08) & (z > -.16) & (z < .14)
        line = cv2.dilate(((L < 165) & hit & ~eyes & ~mouth & ~ears).astype(np.uint8), np.ones((9, 9))) > 0; bad = line & ~eyes & ~mouth & ~ears; a = fill(a, bad, hit & ~bad, 5)
        brow = (x > .1) & (z > .06) & (z < .27) & (a[..., 0] - a[..., 2] > 52) & (a[..., 2] / (a[..., 0] + 1e-3) < .62) & hit; brow = cv2.dilate(cv2.medianBlur((brow * 255).astype(np.uint8), 5), np.ones((5, 5))) > 0; print('brows', brow.sum())
    if kind == 'lobo':
        x, y, z = C[..., 0], C[..., 1], C[..., 2]; head = (x > .29) & (z > .02); tone = lambda m: np.median(a[m], 0)
        grey = hit & ~head & (z < .06) & (a[..., 0] - a[..., 2] < 34) & (L > 120) & (L < 214); cream = hit & (z < -.05) & (z > -.3) & (L > 218); a[grey] += (tone(cream) - tone(grey)) * .8; L = lum(a)      # the far legs were painted in the shade; here each leg has its own light
        dark = (L < 118) & hit & ~head & (z > -.29); lab, n = nd.label(cv2.dilate(dark.astype(np.uint8), np.ones((3, 3)))); area = np.bincount(lab.ravel()); dot = dark & (area[lab] < S * S / 4096 ** 2 * 2600); leg = (L < 150) & hit & (z < -.02) & (z > -.29)
        bad = (cv2.dilate((dot | leg).astype(np.uint8), np.ones((11, 11))) > 0) & hit & ~head; a = fill(a, bad, hit & ~bad & (L > 170), 9)
        # The mouth inside: one dark, one tongue. The fangs are shapes of their own (lobo.js).
        nn = np.cross(V[T[:, 1]] - V[T[:, 0]], V[T[:, 2]] - V[T[:, 0]]); nn /= np.linalg.norm(nn, axis=1, keepdims=True) + 1e-12; NT = nn[np.maximum(ids, 0)]; mid = .178 - (x - .382) * .49; box = hit & (x > .365) & (x < .458) & (np.abs(y) < .046) & (z > .11) & (z < .2)
        lip = np.interp(x, [.38, .41, .43, .45, .465], [.177, .178, .164, .154, .154]); floor = np.interp(x, [.38, .41, .43, .45, .465], [.176, .164, .153, .139, .136]); cave = box & (((NT[..., 2] < -.25) & (z > mid) & (z > lip - .002)) | ((NT[..., 2] > .25) & (z < mid) & (z > floor - .016)) | ((x < .39) & (NT[..., 0] > .3) & (z > .15) & (z < .186)))
        a[cave] = (66, 34, 36); tongue = SH == 1; a[tongue] = np.where((np.abs(y[tongue] - .0015) < .0016)[:, None], (176, 92, 94), (208, 122, 120)); L = lum(a)
        eye = hit & (x > .27) & (x < .45) & (z > .16) & (z < .3); amber = cv2.dilate((eye & (a[..., 0] - a[..., 2] > 75) & (L > 110)).astype(np.uint8), np.ones((3, 3))) > 0; bold = cv2.erode(a, np.ones((7, 7))); k = np.where(eye & ~amber & (lum(bold) < 110), .8, 0)[..., None]; a = a * (1 - k) + bold * k      # eyes that can be read from the other side of the field
    if kind == 'cabelo':
        hairs = [int(k) for k in which.split(',')]; dark = lum(np.median(a[SH == hairs[0]], 0)) < 130; ratio = lambda c: c[..., 2] / (c[..., 0] + 1e-3)
        like = (lambda c: (lum(c) < 150) & (c[..., 0] - c[..., 2] > 8)) if dark else (lambda c: ratio(c) < .58); alpha = np.zeros((S, S), bool)
        for k in hairs:
            m = SH == k; bad = m & ((lum(a) > 150) if dark else (lum(a) > 105) & (ratio(a) > .575) & (a[..., 1] / (a[..., 0] + 1e-3) < .9))      # skin is pinker than a shine on straw
            if dark: pale = m & (cv2.GaussianBlur(lum(a).astype(np.float32), (0, 0), 3) > 104); lb, _ = nd.label(pale); bad |= pale & (np.bincount(lb.ravel())[lb] > S * S / 2048 ** 2 * 1500)      # a shine is a thin stroke; a big pale patch is the cheek behind
            bad = m & (cv2.dilate(bad.astype(np.uint8), np.ones((7, 7))) > 0); a = fill(a, bad, m & ~bad, 2); alpha |= m
        ink = alpha & (lum(a) < np.median(lum(a[alpha])) * .62); lab, n = nd.label(cv2.dilate(ink.astype(np.uint8), np.ones((3, 3)))); area = np.bincount(lab.ravel()); wide = np.array([1] + [max(b[0].stop - b[0].start, b[1].stop - b[1].start) for b in nd.find_objects(lab)]); u_ = S * S / 2048 ** 2; spot = ink & ((area < u_ * 420) | (area < u_ * 4000) & (area / wide ** 2 > .22))[lab]; spot = alpha & (cv2.dilate(spot.astype(np.uint8), np.ones((7, 7))) > 0); a = fill(a, spot, alpha & ~spot & ~ink, 3)     # crumbs of outline
        if base:      # the combed hair is one piece with the head: only its largest patch, not the brows
            tri = np.nonzero(shell == 0)[0]; c = UV[tri].mean(1); col = a[((1 - c[:, 1]) * S).astype(int).clip(0, S - 1), (c[:, 0] * S).astype(int).clip(0, S - 1)]; h = tri[like(col)]; lab = shells(W[h]); big = np.zeros(len(T), bool); big[h[lab == np.bincount(lab).argmax()]] = True
            zone = big.copy(); near = np.zeros(len(u), bool)
            for _ in range(2): near[:] = False; near[W[zone]] = True; zone = near[W].any(1) & (shell == 0)
            m = zone[np.maximum(ids, 0)] & hit & (SH == 0); face = (C[..., 0] > .04) & (C[..., 2] < .17) & (np.abs(C[..., 1]) < .235); alpha |= m & ~face & (cv2.dilate(cv2.erode(cv2.medianBlur((like(a) * 255).astype(np.uint8), 5), np.ones((9, 9))), np.ones((9, 9))) > 0); keep = np.union1d(np.nonzero(zone)[0], np.nonzero(np.isin(shell, hairs))[0])
        else: keep = np.nonzero(np.isin(shell, hairs))[0]
        np.save(npz.replace('.npz', '-cabelo.npy'), keep); print('hair shells', hairs, [int(size[order[k]]) for k in hairs], 'triangles', len(keep), 'of', len(T))
        a = fill(a, ~alpha, alpha, 1)         # past the cut the color goes on, so no pale edge shows
        alpha |= ~hit & (nd.distance_transform_edt(~(alpha & hit)) < 6)
    # Half transparent says: a brow, it follows the color of the hair.
    im = a.clip(0, 255).astype(np.uint8); im = np.dstack([im, 255 - brow * 127]).astype(np.uint8) if kind == 'careca' else im if alpha is None else np.dstack([im, alpha * 255]).astype(np.uint8); Image.fromarray(im).save(out); print('ok', out)
