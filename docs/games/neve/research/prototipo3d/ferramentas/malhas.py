"""What converter.py and pecas.py share, inside Blender: cleaning a mesh and making loose clothes bend together."""
import bpy, bmesh, math, mathutils, numpy as np
short = lambda n: n.replace('mixamorig:', '')

def abre(src):
    bpy.ops.wm.read_factory_settings(use_empty=True); bpy.ops.import_scene.fbx(filepath=src); sc = bpy.context.scene
    arm = next((o for o in sc.objects if o.type == 'ARMATURE'), None); o = max((o for o in sc.objects if o.type == 'MESH'), key=lambda o: len(o.data.vertices)); alisa(o); return arm, o

def alisa(o):
    """The normals that came with the model point the wrong way here and there: new ones, from the shape itself."""
    bpy.ops.object.select_all(action='DESELECT'); bpy.context.view_layer.objects.active = o; o.select_set(True)
    if o.data.has_custom_normals: bpy.ops.mesh.customdata_custom_splitnormals_clear()
    for p in o.data.polygons: p.use_smooth = True

def cascas(o):
    """Which loose piece each face belongs to, the largest first, and where the points are in the world."""
    M = np.array(o.matrix_world); v = np.array([x.co[:] for x in o.data.vertices]) @ M[:3, :3].T + M[:3, 3]; up = {}; same = [up.setdefault(tuple(np.round(p, 5)), i) for i, p in enumerate(v)]; dad = list(range(len(v)))
    def root(i):
        while dad[i] != i: dad[i] = dad[dad[i]]; i = dad[i]
        return i
    for p in o.data.polygons:
        a = root(same[p.vertices[0]])
        for q in p.vertices[1:]: dad[root(same[q])] = a
    r = np.array([root(same[p.vertices[0]]) for p in o.data.polygons]); ids, n = np.unique(r, return_counts=True); tri = np.array([len(p.vertices) - 2 for p in o.data.polygons]); w = np.array([tri[r == i].sum() for i in ids]); order = np.argsort(-w, kind='stable'); rank = {ids[k]: i for i, k in enumerate(order)}
    return np.array([rank[i] for i in r]), v, w[order]

def cores(o, png):
    """The painted color in the middle of each face."""
    im = bpy.data.images.load(png); w, h = im.size; px = np.empty(w * h * 4, np.float32); im.pixels.foreach_get(px); px = px.reshape(h, w, 4)[..., :3] * 255; uv = o.data.uv_layers.active.data
    c = np.array([np.mean([uv[l].uv[:] for l in p.loop_indices], 0) for p in o.data.polygons]); return px[(c[:, 1] * h).astype(int).clip(0, h - 1), (c[:, 0] * w).astype(int).clip(0, w - 1)]

def tira(o, faces):
    bm = bmesh.new(); bm.from_mesh(o.data); bm.faces.ensure_lookup_table(); bmesh.ops.delete(bm, geom=[bm.faces[int(i)] for i in faces], context='FACES'); bm.to_mesh(o.data); bm.free(); o.data.update()

def forro(o, fora=()):
    """What nobody can see from outside (linings, the inside of the shirt) goes away: it only pokes through when he bends.
    fora: faces to take away too, but only after looking: without the head one would see the inside through the collar."""
    bm = bmesh.new(); bm.from_mesh(o.data); bm.transform(o.matrix_world); tree = mathutils.bvhtree.BVHTree.FromBMesh(bm); bm.faces.ensure_lookup_table(); seen = set(); far = max(v.co.z for v in bm.verts) * 3
    dirs = [mathutils.Vector((math.cos(a) * math.cos(e), math.sin(a) * math.cos(e), math.sin(e))) for e in (math.radians(x) for x in (-14, 0, 12, 38, 70)) for a in (i * math.tau / 30 for i in range(30))]; turned = set()
    for f in bm.faces:
        pts = [f.calc_center_median()] + [v.co.lerp(f.calc_center_median(), .15) for v in f.verts]; open_ = lambda n: sum(d.dot(n) > .06 and tree.ray_cast(p + n * far * 1e-5, d, far)[0] is None for p in pts for d in dirs); front_, back_ = open_(f.normal), open_(-f.normal)
        if front_ or back_: seen.add(f.index)
        if back_ > front_ and back_ > 6: turned.add(f.index)       # its back is what shows: it was made inside out
    plain = set(seen)
    for _ in range(3): seen |= {g.index for i in list(seen) for e in bm.faces[i].edges for g in e.link_faces}
    gone = [f.index for f in bm.faces if f.index not in seen]
    # What stays of a lining, right behind the cloth, goes a little deeper: it was poking through it at the back.
    inner = {f.index for f in bm.faces if f.index in seen and f.index not in plain and (tree.ray_cast(f.calc_center_median() - f.normal * far * 1e-5, -f.normal, far * .012)[0] is not None)}
    sink = {v.index: v.normal.copy() for v in bm.verts if v.link_faces and all(g.index in inner or g.index in gone for g in v.link_faces) and any(g.index in inner for g in v.link_faces)}; bm.free(); back_to = o.matrix_world.inverted()
    for i, n in sink.items(): v = o.data.vertices[i]; v.co = back_to @ (o.matrix_world @ v.co + n * far / 3 * .013)
    bm = bmesh.new(); bm.from_mesh(o.data); bm.faces.ensure_lookup_table(); bmesh.ops.reverse_faces(bm, faces=[bm.faces[i] for i in turned]); bmesh.ops.delete(bm, geom=[bm.faces[i] for i in sorted(set(gone) | {int(i) for i in fora})], context='FACES'); bm.to_mesh(o.data); bm.free(); o.data.update(); print('OK lining: gone', len(gone), 'turned', len(turned), 'sunk', len(sink))

pesos = lambda o: [{short(o.vertex_groups[g.group].name): g.weight for g in v.groups if g.weight > 0} for v in o.data.vertices]
def pesa(o, new):
    """Writes the weights of the points in new: {point: {bone: weight}}."""
    back = {short(g.name): g for g in o.vertex_groups}
    for i, ws in new.items():
        for g in [g.group for g in o.data.vertices[i].groups]: o.vertex_groups[g].remove([i])
        ws = dict(sorted(ws.items(), key=lambda x: -x[1])[:4]); s = sum(ws.values())
        for n, w in ws.items(): back[n].add([i], w / s, 'REPLACE')

def cintura(o, fora=()):
    """Around the waist the shirt, the belt and the trousers are separate shells: they must bend as one. Each point there
    takes the average of what is near it, whatever shell it belongs to."""
    core = ('Hips', 'Spine', 'Spine1', 'Spine2', 'LeftUpLeg', 'RightUpLeg'); co = [o.matrix_world @ v.co for v in o.data.vertices]; H = max(c.z for c in co); W0 = pesos(o); fora = set(fora)
    mine = [i for i, w in enumerate(W0) if w and i not in fora and max(w, key=w.get) in core and .4 < co[i].z / H < .8]; tree = mathutils.kdtree.KDTree(len(mine)); [tree.insert(co[i], i) for i in mine]; tree.balance(); R = .028 * H
    near = {i: [(j, (1 - (d / R) ** 2) ** 2) for _, j, d in tree.find_range(co[i], R)] for i in mine}
    for _ in range(3):
        new = {}
        for i in mine:
            t = {}
            for j, k in near[i]:
                for n, w in W0[j].items(): t[n] = t.get(n, 0) + w * k
            t = dict(sorted(t.items(), key=lambda x: -x[1])[:4]); s_ = sum(t.values()); new[i] = {n: w / s_ for n, w in t.items()}
        for i in mine: W0[i] = new[i]
    pesa(o, {i: W0[i] for i in mine}); print('OK waist', len(mine))

def amacia(o, quais, vezes, presos=()):
    """Weights that change little by little: each point in quais takes the average of its neighbors, some times over. The
    ones in presos give theirs and don't change. Points in the same place count as one."""
    M = o.matrix_world; key = {}; same = [key.setdefault(tuple(round(c, 5) for c in M @ v.co), i) for i, v in enumerate(o.data.vertices)]; W = pesos(o); near = {}
    for e in o.data.edges: a, b = same[e.vertices[0]], same[e.vertices[1]]; near.setdefault(a, set()).add(b); near.setdefault(b, set()).add(a)
    fixed = {same[i] for i in presos}; mine = {same[i] for i in quais} - fixed; now = {i: W[i] for i in near}
    for _ in range(vezes):
        new = {}
        for i in mine:
            if i not in near: continue
            t = {n: w for n, w in now[i].items()}; k = len(near[i]) + 1
            for j in near[i]:
                for n, w in now[j].items(): t[n] = t.get(n, 0) + w
            new[i] = {n: w / k for n, w in t.items()}
        now.update(new)
    pesa(o, {i: now[same[i]] for i in range(len(same)) if same[i] in mine and same[i] in now}); print('OK softened', len(mine))

def sem_textura(o):
    for m in o.data.materials:
        m.use_nodes = True
        for n in list(m.node_tree.nodes):
            if n.type == 'TEX_IMAGE': m.node_tree.nodes.remove(n)

def salva(objs, out, anim=True):
    bpy.ops.object.select_all(action='DESELECT')
    for o in objs: o.select_set(True)
    bpy.context.view_layer.objects.active = objs[0]
    bpy.ops.export_scene.gltf(filepath=out, export_format='GLB', use_selection=True, export_animation_mode='ACTIONS', export_animations=anim, export_yup=True, export_image_format='NONE', export_def_bones=False, export_optimize_animation_size=True); print('OK', out)
