"""Where on the body each dot of a texture is. mapa(glb, side) -> (P, N, on): place and direction, in the page's axes (x ahead, y up, z to its
right), in heights of the body from the ground, and which dots are used. edges(glb, side) -> (ridges, hollows): lines along the facets that stand
out and along the ones that sink, from 0 to 1. Needs numpy and cv2."""
import json, struct, cv2, numpy as np


def malha(p):
    b = open(p, 'rb').read(); n = struct.unpack('<I', b[12:16])[0]; j = json.loads(b[20:20 + n]); o = 28 + n; pr = next(m for m in j['meshes'])['primitives'][0]
    def acc(i):
        a = j['accessors'][i]; v = j['bufferViews'][a['bufferView']]; t = {5126: np.float32, 5123: np.uint16, 5125: np.uint32, 5121: np.uint8}[a['componentType']]; k = {'SCALAR': 1, 'VEC2': 2, 'VEC3': 3, 'VEC4': 4}[a['type']]; step = v.get('byteStride') or k * t().itemsize
        r = np.ndarray((a['count'], k), t, b, o + v.get('byteOffset', 0) + a.get('byteOffset', 0), (step, t().itemsize)).astype(np.float64); return r / np.iinfo(t).max if a.get('normalized') else r
    X, uv, ix = acc(pr['attributes']['POSITION']), acc(pr['attributes']['TEXCOORD_0']), acc(pr['indices']).astype(int).reshape(-1, 3)
    if j.get('skins'):  # said for the skeleton at rest: bring it to the page's axes
        nodes = j['nodes']; par = {c: i for i, n in enumerate(nodes) for c in n.get('children', [])}
        def local(n):
            if 'matrix' in n: return np.array(n['matrix']).reshape(4, 4).T
            m = np.eye(4); x, y, z, w = n.get('rotation', [0, 0, 0, 1]); m[:3, :3] = np.array([[1 - 2 * (y * y + z * z), 2 * (x * y - z * w), 2 * (x * z + y * w)], [2 * (x * y + z * w), 1 - 2 * (x * x + z * z), 2 * (y * z - x * w)], [2 * (x * z - y * w), 2 * (y * z + x * w), 1 - 2 * (x * x + y * y)]]) * np.array(n.get('scale', [1, 1, 1])); m[:3, 3] = n.get('translation', [0, 0, 0]); return m
        def world(i): m = local(nodes[i]); return world(par[i]) @ m if i in par else m
        sk = j['skins'][0]; k = sk['joints'][0]; ib = acc(sk['inverseBindMatrices']) if False else None
        a = j['accessors'][sk['inverseBindMatrices']]; v = j['bufferViews'][a['bufferView']]; inv = np.frombuffer(b, np.float32, 16, o + v.get('byteOffset', 0) + a.get('byteOffset', 0)).reshape(4, 4).T; M = world(k) @ inv; X = X @ M[:3, :3].T + M[:3, 3]
    X[:, 1] -= X[:, 1].min(); X /= X[:, 1].max(); return X, uv, ix


def mapa(p, side):
    X, uv, ix = malha(p); P, N, on = np.zeros((side, side, 3), np.float32), np.zeros((side, side, 3), np.float32), np.zeros((side, side), bool); T = X[ix]; n = np.cross(T[:, 1] - T[:, 0], T[:, 2] - T[:, 0]); n /= np.maximum(np.linalg.norm(n, axis=1, keepdims=True), 1e-12)
    for t, nn, q in zip(uv[ix] * side, n, T):
        a, b = np.floor(t.min(0)).astype(int) - 1, np.ceil(t.max(0)).astype(int) + 2; a, b = np.maximum(a, 0), np.minimum(b, side)
        if (b <= a).any(): continue
        y, x = np.mgrid[a[1]:b[1], a[0]:b[0]] + .5; m = np.array([[t[0, 0] - t[2, 0], t[1, 0] - t[2, 0]], [t[0, 1] - t[2, 1], t[1, 1] - t[2, 1]]]); d = np.linalg.det(m)
        if abs(d) < 1e-9: continue
        k = np.linalg.inv(m) @ np.stack([(x - t[2, 0]).ravel(), (y - t[2, 1]).ravel()]); k = np.vstack([k, 1 - k.sum(0)]); ok = (k > -.06).all(0).reshape(x.shape); w = (k.T @ q).reshape(*x.shape, 3); s = np.s_[a[1]:b[1], a[0]:b[0]]; P[s][ok] = w[ok]; N[s][ok] = nn; on[s] |= ok
    return P, N, on


def edges(p, side, wide=3):
    X, uv, ix = malha(p); key = np.unique(np.round(X, 5), axis=0, return_inverse=True)[1].ravel(); T = X[ix]; n = np.cross(T[:, 1] - T[:, 0], T[:, 2] - T[:, 0]); n /= np.maximum(np.linalg.norm(n, axis=1, keepdims=True), 1e-12); mid = T.mean(1); by = {}
    for f, t in enumerate(ix):
        for a, b in ((0, 1), (1, 2), (2, 0)): by.setdefault(tuple(sorted((key[t[a]], key[t[b]]))), []).append((f, t[a], t[b]))
    up, down = np.zeros((side, side), np.uint8), np.zeros((side, side), np.uint8)
    for l in by.values():
        if len(l) != 2: continue
        (f, *_), (g, *_) = l; c = float(np.clip(n[f] @ n[g], -1, 1)); turn = np.degrees(np.arccos(c))
        if turn < 14: continue
        out = (mid[g] - mid[f]) @ n[f] < 0; v = int(min(255, (turn - 8) * 5.2))
        for _, a, b in l: cv2.line(up if out else down, tuple(np.round(uv[a] * side * 8).astype(int)), tuple(np.round(uv[b] * side * 8).astype(int)), v, wide, cv2.LINE_AA, 3)
    return up.astype(np.float32) / 255, down.astype(np.float32) / 255
