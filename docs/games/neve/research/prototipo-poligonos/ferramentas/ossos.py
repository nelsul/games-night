"""Gives a skeleton to the creatures without a human body, for free. Where each joint is was read from the model itself, over a grid
(pagina/ossos.html draws it), and is written in pagina/ossos.json; the left side is mirrored to the right.

Blender -b --factory-startup -P ossos.py -- id [id ...]      raw/leve/<id>.glb (reduzir.py) -> pagina/pecas/<id>.glb
What each dot follows is worked out by pesos.py (PY: a Python with numpy and scipy). ossos.json can say more:
  mole: how soft the joints are (0.02)
  rasga: the mouth is painted shut, and has to be cut
  boca: [hinge, front], the line between the jaws: what is under it and ahead of the hinge goes with Mandibula
  inteiras: {viva, acima}: leaves stuck on the coat, told by how vivid their color is (saturation), above a height
  regioes: [{osso, caixa: [[x0, x1], [y0, y1], [z0, z1]], borda}]: a box that belongs to one bone, whatever the distance said (antlers, tusks); z is said for one side
"""
import bpy, sys, os, json, re, subprocess, numpy as np, mathutils
HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__))); ALL = json.load(open(os.path.join(HERE, 'pagina', 'ossos.json'), encoding='utf-8'))
V = lambda p: mathutils.Vector((p[0], -p[2], p[1]))  # from the page's axes to Blender's
def only(o): bpy.ops.object.select_all(action='DESELECT'); o.select_set(True); bpy.context.view_layer.objects.active = o
def both(d):
    """The left side, and the same on the right."""
    out = {}
    for n, p in d.items():
        out[n] = p
        if re.search(r'E\d?$', n): out[re.sub(r'E(\d?)$', r'D\1', n)] = [p[0], p[1], -p[2]]
    return out


for name in sys.argv[sys.argv.index('--') + 1:]:
    q = ALL[name]; bpy.ops.wm.read_factory_settings(use_empty=True); bpy.ops.import_scene.gltf(filepath=os.path.join(HERE, 'raw', 'leve', name + '.glb')); sc = bpy.context.scene
    low = next(o for o in sc.objects if o.type == 'MESH'); only(low); bpy.ops.object.parent_clear(type='CLEAR_KEEP_TRANSFORM'); bpy.ops.object.transform_apply(location=True, rotation=True, scale=True)
    if q.get('rasga'):
        # A mouth painted shut is cut open along its line, so that the jaw can fall.
        import bmesh
        (hx, hy), (fx, fy) = q['boca']; bm = bmesh.new(); bm.from_mesh(low.data); no = mathutils.Vector((-(fy - hy), 0, fx - hx)).normalized(); h = mathutils.Vector((hx, 0, hy)); reach = [e for e in bm.faces if e.calc_center_median().x > hx - .02 and abs((e.calc_center_median() - h).dot(no)) < .06]
        geo = list({x for e in reach for x in list(e.verts) + list(e.edges)} | set(reach)); cut = bmesh.ops.bisect_plane(bm, geom=geo, plane_co=h, plane_no=no)['geom_cut']; bmesh.ops.split_edges(bm, edges=[e for e in cut if isinstance(e, bmesh.types.BMEdge) and min(v.co.x for v in e.verts) > hx]); bm.to_mesh(low.data); bm.free()
    J, P = both(q['juntas']), both(q['pontas']); parent = both({}) ; parent.update(q.get('pais', {}))
    for n in list(parent):
        if re.search(r'E\d?$', n): parent[re.sub(r'E(\d?)$', r'D\1', n)] = re.sub(r'E(\d?)$', r'D\1', parent[n])
    def dad(n):
        if n in parent: return parent[n]
        m = re.match(r'(.*?)(\d)$', n)
        if m and int(m[2]) > 0 and m[1] + str(int(m[2]) - 1) in J: return m[1] + str(int(m[2]) - 1)
        return None
    kids = {n: [k for k in J if dad(k) == n] for n in J}
    arm = bpy.data.objects.new('Esqueleto', bpy.data.armatures.new('Esqueleto')); sc.collection.objects.link(arm); only(arm); bpy.ops.object.mode_set(mode='EDIT'); eb = arm.data.edit_bones
    for n, p in J.items():
        b = eb.new(n); b.head = V(p); m = re.match(r'(.*?)(\d)$', n); nxt = m and m[1] + str(int(m[2]) + 1)
        b.tail = V(P[n]) if n in P else V(J[nxt]) if nxt in J else V(J[kids[n][0]]) if kids[n] else V(p) + mathutils.Vector((0, 0, .03))
    for n in J:
        if dad(n): eb[n].parent = eb[dad(n)]
    bpy.ops.object.mode_set(mode='OBJECT')
    names = [b.name for b in arm.data.bones]; low.vertex_groups.clear(); X = np.array([v.co for v in low.data.vertices]); low.data.calc_loop_triangles(); t = os.path.join(HERE, 'raw', 'leve', name + '-pesos.npz')
    np.savez(t, X=X, F=np.array([x.vertices for x in low.data.loop_triangles]), A=np.array([b.head_local for b in arm.data.bones]), B=np.array([b.tail_local for b in arm.data.bones]), S=q.get('mole', .02), M=q.get('malha', .008))
    said = subprocess.run([os.environ.get('PY', 'python3'), os.path.join(HERE, 'ferramentas', 'pesos.py'), t], capture_output=True, text=True); W = np.load(t[:-4] + '-w.npz')['W']; os.remove(t); os.remove(t[:-4] + '-w.npz')
    page = np.c_[X[:, 0], X[:, 2], -X[:, 1]]; soft = lambda x: np.clip(x, 0, 1) ** 2 * (3 - 2 * np.clip(x, 0, 1))
    def takes(bone, k):
        """k of the way, from 0 to 1, to belong to that bone alone."""
        W[:] = W * (1 - k)[:, None]; W[:, names.index(bone)] += k
    if 'boca' in q:
        (hx, hy), (fx, fy) = q['boca']; line = hy + (page[:, 0] - hx) * (fy - hy) / (fx - hx); jaw = names.index('Mandibula'); W[:, names.index(q.get('cranio', 'Cabeca3'))] += W[:, jaw]; W[:, jaw] = 0  # the distance can't tell one jaw from the other
        under = line - page[:, 1]
        if q.get('rasga'):  # along the cut there are two dots in each place: the face they belong to says which jaw
            mid = np.zeros(len(page)); cnt = np.zeros(len(page))
            for p in low.data.polygons: c = np.array(p.center); mid[list(p.vertices)] += hy + (c[0] - hx) * (fy - hy) / (fx - hx) - c[2]; cnt[list(p.vertices)] += 1
            seam = np.abs(under) < .002; under = np.where(seam, np.sign(mid / np.maximum(cnt, 1)) * .02, under)
        takes('Mandibula', soft((page[:, 0] - hx + .01) / q.get('dobra', .04)) * soft(under / .006 + .5) * (page[:, 1] > line - q.get('queixo', .12)))
    for r in q.get('regioes', []):
        for side in ((1, -1) if re.search(r'E\d?$', r['osso']) else (0,)):
            bone = r['osso'] if side >= 0 else re.sub(r'E(\d?)$', r'D\1', r['osso']); e = r.get('borda', .02); k = np.ones(len(page))
            for a in range(3):
                c = page[:, a] if a < 2 else page[:, 2] * side if side else np.abs(page[:, 2]); lo, hi = r['caixa'][a]; k *= soft((c - lo) / e + .5) * soft((hi - c) / e + .5)
            if 'longe' in r:  # but not what is this close to those bones
                away = np.full(len(X), 9.)
                for b in arm.data.bones:
                    if b.name.startswith(r['longe'][0]): a0, b0 = np.array(b.head_local), np.array(b.tail_local); t = np.clip((X - a0) @ (b0 - a0) / max(1e-9, (b0 - a0) @ (b0 - a0)), 0, 1); away = np.minimum(away, np.linalg.norm(X - a0 - t[:, None] * (b0 - a0), axis=1))
                k *= soft((away - r['longe'][1]) / .01 + .5)
            takes(bone, k)
    # Dots in the same place (the seams of the paint) follow the same bones; and everything is evened out a little between neighbors.
    where = np.c_[X, W[:, names.index('Mandibula')] > .5] if q.get('rasga') else X
    key = np.unique(np.round(where, 5), axis=0, return_inverse=True)[1].ravel(); n = key.max() + 1; M = np.zeros((n, len(names))); cnt = np.bincount(key, minlength=n)[:, None]; np.add.at(M, key, W); M /= cnt
    E = np.array([[key[a], key[b]] for p in low.data.polygons for a, b in p.edge_keys]); E = np.unique(np.sort(E, 1), axis=0); deg = np.bincount(E.ravel(), minlength=n)[:, None]
    for _ in range(q.get('alisa', 2)): A = np.zeros_like(M); np.add.at(A, E[:, 0], M[E[:, 1]]); np.add.at(A, E[:, 1], M[E[:, 0]]); M = np.where(deg > 0, M * .5 + A / np.maximum(deg, 1) * .5, M)
    if 'inteiras' in q:
        # Leaves stuck on the coat move whole: whatever has their color and touches follows one same mix of bones.
        im = bpy.data.images.load(os.path.join(HERE, 'raw', 'leve', name + '.png')); w, h = im.size; px = np.empty(w * h * 4, np.float32); im.pixels.foreach_get(px); px = px.reshape(h, w, 4); lay = low.data.uv_layers.active.data; C = np.zeros((n, 3)); c2 = np.zeros(n)
        for l in low.data.loops: u = lay[l.index].uv; C[key[l.vertex_index]] += px[min(h - 1, int(u.y * h)), min(w - 1, int(u.x * w)), :3]; c2[key[l.vertex_index]] += 1
        C /= np.maximum(c2, 1)[:, None]; top_, low_ = C.max(1), C.min(1); leaf = ((top_ - low_) / np.maximum(top_, 1e-3) > q['inteiras']['viva']); Y = np.zeros(n); Y[key] = page[:, 1]; leaf &= Y > q['inteiras'].get('acima', -9)
        for _ in range(q['inteiras'].get('volta', 1)): grow = leaf.copy(); grow[E[:, 0]] |= leaf[E[:, 1]]; grow[E[:, 1]] |= leaf[E[:, 0]]; leaf = grow  # and the fur right around it
        lab = np.arange(n); E2 = E[leaf[E[:, 0]] & leaf[E[:, 1]]]
        for _ in range(200):
            m0 = np.minimum(lab[E2[:, 0]], lab[E2[:, 1]]); new = lab.copy(); np.minimum.at(new, E2[:, 0], m0); np.minimum.at(new, E2[:, 1], m0)
            if (new == lab).all(): break
            lab = new
        for l in np.unique(lab[leaf]):
            who = leaf & (lab == l)
            if 2 < who.sum() < q['inteiras'].get('maior', 1e9): M[who] = M[who].mean(0)
        print('leaves', sorted((int((lab[leaf] == l).sum()) for l in np.unique(lab[leaf])), reverse=True)[:30], len(np.unique(lab[leaf])), 'dots', int(leaf.sum()))
    W = M[key]; top = np.argsort(-W, 1)[:, :4]; low.parent = None
    for b in names: low.vertex_groups.new(name=b)
    for i, t in enumerate(top):
        w = W[i, t]; w = np.where(w < .02, 0, w); w /= w.sum()
        for b, x in zip(t, w):
            if x > 0: low.vertex_groups[int(b)].add([i], float(x), 'REPLACE')
    low.parent = arm; m = low.modifiers.new('Esqueleto', 'ARMATURE'); m.object = arm
    bpy.ops.object.select_all(action='DESELECT'); low.select_set(True); arm.select_set(True); out = os.path.join(HERE, 'pagina', 'pecas', name + '.glb'); bpy.ops.export_scene.gltf(filepath=out, export_format='GLB', use_selection=True, export_image_format='NONE', export_animations=False, export_yup=True)
    print('OK', name, len(names), 'bones,', said.stdout.strip(), said.stderr[-200:], os.path.getsize(out) // 1024, 'KB', flush=True)
