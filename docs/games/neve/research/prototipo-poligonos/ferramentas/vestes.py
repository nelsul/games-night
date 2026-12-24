"""What a human skeleton doesn't have, for the creatures that need it: wings, and robes that reach the ground.

Blender -b --factory-startup -P vestes.py -- id [id ...]      raw/leve/<id>.glb (reduzir.py) -> pagina/pecas/<id>.glb
  tunica: everything below the hips hangs from them at the top and stays with the ground at the hem (bone Chao). fica: how far up the hem stays
  fino: how much of the usual thickness an arm has · manto, atras: up to where a mantle hangs, and how far behind an arm it starts
  asas: [the line of the wings seen from above], two bones, AsaE and AsaD, from the back
Places are said in heights of the body: x forward, y up, z to its right.
"""
import bpy, sys, os, numpy as np, mathutils
HERE = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
QUEM = {
    'gargula_de_gelo': {'asas': {'raiz': (-.075, .74, .09), 'ponta': (-.16, .6, .24), 'linha': (.08, -.07, .42), 'acima': .5}},
    'monge_oco': {'tunica': (.04, .47)}, 'ceifeira_de_geada': {'tunica': (.04, .5)}, 'dama_do_silencio': {'tunica': (.04, .5)}, 'invernia': {'tunica': (.04, .5), 'manto': .74, 'atras': .022, 'fino': .5}, 'eco_da_bruma': {'tunica': (.02, .5)},
}
soft = lambda x: np.clip(x, 0, 1) ** 2 * (3 - 2 * np.clip(x, 0, 1))
for name in sys.argv[sys.argv.index('--') + 1:]:
    q = QUEM[name]; bpy.ops.wm.read_factory_settings(use_empty=True); bpy.ops.import_scene.gltf(filepath=os.path.join(HERE, 'raw', 'leve', name + '.glb')); sc = bpy.context.scene
    low = next(o for o in sc.objects if o.type == 'MESH' and len(o.data.vertices) > 500); arm = next(o for o in sc.objects if o.type == 'ARMATURE')
    for x in [x for x in sc.objects if x not in (low, arm)]: bpy.data.objects.remove(x)
    X = np.array([low.matrix_world @ v.co for v in low.data.vertices]); lo = X[:, 2].min(); H = X[:, 2].max() - lo; page = np.c_[X[:, 0], X[:, 2] - lo, -X[:, 1]] / H
    back = arm.matrix_world.inverted(); world = lambda p: back @ mathutils.Vector((p[0] * H, -p[2] * H, p[1] * H + lo)); short = lambda n: n.split(':')[-1]; full = {short(b.name): b.name for b in arm.data.bones}
    joint = lambda n: (lambda w: np.array([w.x, w.z - lo, -w.y]) / H)(arm.matrix_world @ arm.data.bones[full[n]].head_local)
    bpy.context.view_layer.objects.active = arm; bpy.ops.object.mode_set(mode='EDIT'); eb = arm.data.edit_bones
    def bone(n, a, b, dad): e = eb.new(n); e.head, e.tail = world(a), world(b); e.parent = eb[full[dad]]
    if 'asas' in q:
        r, p = q['asas']['raiz'], q['asas']['ponta']
        for s, k in (('E', -1), ('D', 1)): bone('Asa' + s, (r[0], r[1], r[2] * k), (p[0], p[1], p[2] * k), 'Spine2')
    if 'tunica' in q: bone('Chao', (0, 0, 0), (0, .1, 0), 'Hips')
    bpy.ops.object.mode_set(mode='OBJECT'); names = [b.name for b in arm.data.bones]
    for n in names:
        if n not in low.vertex_groups: low.vertex_groups.new(name=n)
    g = {v.index: names.index(v.name) for v in low.vertex_groups if v.name in names}; W = np.zeros((len(X), len(names)))
    for v in low.data.vertices:
        for e in v.groups:
            if e.group in g: W[v.index, g[e.group]] = e.weight
    W /= np.maximum(W.sum(1, keepdims=True), 1e-6); at = lambda n: names.index(full.get(n, n))
    # An arm is what is near its bones.
    far = np.full(len(X), 9.)
    for s in ('Left', 'Right'):
        a, b, c, d = (joint(s + n) for n in ('Arm', 'ForeArm', 'Hand', 'HandMiddle1'))
        for p0, p1, r in ((a, b, .085 * q.get('fino', 1)), (b, c, .085 * q.get('fino', 1)), (c, d + (d - c) * 1.4, .09 * (1 + q.get('fino', 1)) / 2)): t = np.clip((page - p0) @ (p1 - p0) / ((p1 - p0) @ (p1 - p0)), 0, 1); far = np.minimum(far, np.linalg.norm(page - p0 - t[:, None] * (p1 - p0), axis=1) / r)
    if 'atras' in q:  # a mantle hangs behind the arm: what is that far behind it is cloth, however near
        ax = np.full(len(X), 9.); best = np.full(len(X), 9.)
        for s in ('Left', 'Right'):
            a, b, c = (joint(s + n) for n in ('Arm', 'ForeArm', 'Hand'))
            for p0, p1 in ((a, b), (b, c)): t = np.clip((page - p0) @ (p1 - p0) / ((p1 - p0) @ (p1 - p0)), 0, 1); near = p0 + t[:, None] * (p1 - p0); d = np.linalg.norm(page - near, axis=1); m = d < best; best[m] = d[m]; ax[m] = (page[:, 0] - near[:, 0])[m]
        far = np.where((ax < -q['atras']) & (page[:, 1] < q['manto']), 9., far)
    limb = np.array([any(k in short(n) for k in ('Shoulder', 'Arm', 'Hand')) for n in names]); loose = soft((far - 1) / .15)
    if 'tunica' in q:
        y0, y1 = q['tunica']; cloth = loose * soft((y1 + .1 - page[:, 1]) / .08); t = soft((page[:, 1] - y0) / (y1 - y0)); N = np.zeros_like(W); N[:, at('Hips')], N[:, at('Chao')] = t, 1 - t; W = W * (1 - cloth[:, None]) + N * cloth[:, None]
        # Higher up, cloth beside an arm still belongs to the trunk.
        k = loose * (page[:, 1] < q.get('manto', .64)) * (W[:, limb].sum(1)); stray = W[:, limb].sum(1); W[:, limb] *= (1 - loose * (page[:, 1] < q.get('manto', .64)))[:, None]; up = soft((page[:, 1] - .5) / .2); W[:, at('Spine')] += k * (1 - up); W[:, at('Spine2')] += k * up
    if 'asas' in q:
        z0, x0, s = q['asas']['linha']; z = np.abs(page[:, 2]); k = soft((z - .065) / .03) * soft((x0 - (z - z0) * s + .024 - page[:, 0]) / .012) * (page[:, 1] > q['asas']['acima'])
        for b, side in (('AsaE', page[:, 2] < 0), ('AsaD', page[:, 2] > 0)): m = k * side; W *= (1 - m)[:, None]; W[:, at(b)] += m
    key = np.unique(np.round(X, 5), axis=0, return_inverse=True)[1].ravel(); n = key.max() + 1; M = np.zeros((n, len(names))); np.add.at(M, key, W); M /= np.bincount(key, minlength=n)[:, None]; E = np.unique(np.sort(np.array([[key[a], key[b]] for p in low.data.polygons for a, b in p.edge_keys]), 1), axis=0); deg = np.bincount(E.ravel(), minlength=n)[:, None]
    for _ in range(2): A = np.zeros_like(M); np.add.at(A, E[:, 0], M[E[:, 1]]); np.add.at(A, E[:, 1], M[E[:, 0]]); M = np.where(deg > 0, M * .6 + A / np.maximum(deg, 1) * .4, M)
    W = M[key]; low.vertex_groups.clear()
    for b in names: low.vertex_groups.new(name=b)
    for i, t in enumerate(np.argsort(-W, 1)[:, :4]):
        w = W[i, t]; w = np.where(w < .02, 0, w); w /= w.sum()
        for b, x in zip(t, w):
            if x > 0: low.vertex_groups[int(b)].add([i], float(x), 'REPLACE')
    bpy.ops.object.select_all(action='DESELECT'); low.select_set(True); arm.select_set(True); out = os.path.join(HERE, 'pagina', 'pecas', name + '.glb'); bpy.ops.export_scene.gltf(filepath=out, export_format='GLB', use_selection=True, export_image_format='NONE', export_animations=False, export_yup=True); print('OK', name, len(names), 'bones', os.path.getsize(out) // 1024, 'KB', flush=True)
