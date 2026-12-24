"""How much each dot of a body follows each bone, by how far the bone is walking inside the body (so a leg never follows the other one).
Used by ossos.py: reads an .npz with X (dots), F (triangles), A and B (where each bone starts and ends), S (how soft a joint is) and writes W beside it. Needs numpy and scipy."""
import sys, numpy as np
from scipy import ndimage as nd, sparse
from scipy.sparse.csgraph import dijkstra
from scipy.spatial import cKDTree
z = np.load(sys.argv[1]); X, F, A, B = z['X'], z['F'], z['A'], z['B']; soft = float(z['S']); size = float(z['M']); lo = X.min(0) - size * 3; dim = np.ceil((X.max(0) - lo) / size).astype(int) + 4
# The skin, sampled finely, and then what it closes in.
P = []
for t in X[F]:
    n = int(np.ceil(max(np.linalg.norm(t[1] - t[0]), np.linalg.norm(t[2] - t[0]), np.linalg.norm(t[2] - t[1])) / (size * .6))) + 1; u = np.array([(i, j) for i in range(n + 1) for j in range(n + 1 - i)]) / n; P.append(t[0] + u[:, :1] * (t[1] - t[0]) + u[:, 1:] * (t[2] - t[0]))
G = np.zeros(dim, bool); G[tuple(((np.concatenate(P) - lo) / size).astype(int).T)] = True; C = nd.binary_closing(G, iterations=1) | G
for a in range(3): C |= np.stack([nd.binary_fill_holes(s) for s in np.moveaxis(C, a, 0)]).transpose(np.argsort([a] + [i for i in range(3) if i != a])) & nd.binary_fill_holes(C)
C |= nd.binary_fill_holes(C); own = np.argwhere(C); at = -np.ones(dim, int); at[C] = np.arange(len(own)); tree = cKDTree(own)
rows, cols, cost = [], [], []
for d in [(i, j, k) for i in (-1, 0, 1) for j in (-1, 0, 1) for k in (-1, 0, 1) if (i, j, k) > (0, 0, 0)]:
    to = at[tuple((own + d).T)]; ok = to >= 0; rows.append(np.flatnonzero(ok)); cols.append(to[ok]); cost.append(np.full(ok.sum(), np.linalg.norm(d)))
g = sparse.coo_matrix((np.concatenate(cost), (np.concatenate(rows), np.concatenate(cols))), (len(own), len(own))).tocsr(); D = np.empty((len(A), len(own)))
for b in range(len(A)):
    pts = A[b] + np.linspace(0, 1, max(2, int(np.linalg.norm(B[b] - A[b]) / size * 2)))[:, None] * (B[b] - A[b]); D[b] = dijkstra(g, directed=False, indices=np.unique(tree.query((pts - lo) / size - .5)[1]), min_only=True)
D = np.where(np.isfinite(D), D, 1e4) * size; mine = tree.query((X - lo) / size - .5, k=4); k = 1 / (mine[0] + .3); k /= k.sum(1, keepdims=True); d = (D[:, mine[1]] * k[None]).sum(2).T
W = np.exp(-(d - d.min(1, keepdims=True)) / soft); W[W < .03] = 0; W /= W.sum(1, keepdims=True); np.savez(sys.argv[1][:-4] + '-w.npz', W=W); print(len(own), 'cells', len(A), 'bones')
