"""Turns the rigged model and its animations into one small .glb for the page: painted texture outside it, smooth
normals, and a face lit as a simple round shape. Blender -b --factory-startup -P converter.py -- anims.fbx out.glb"""
import bpy, sys, numpy as np, mathutils
src, out = sys.argv[sys.argv.index('--') + 1:]; bpy.ops.wm.read_factory_settings(use_empty=True); bpy.ops.import_scene.fbx(filepath=src)
sc = bpy.context.scene; arm = next(o for o in sc.objects if o.type == 'ARMATURE'); o = max((o for o in sc.objects if o.type == 'MESH'), key=lambda o: len(o.data.vertices))
print('ACTIONS', [(a.name, tuple(round(x, 1) for x in a.frame_range)) for a in bpy.data.actions], 'fps', sc.render.fps)
print('ARM scale', tuple(arm.scale), 'rot', tuple(round(x, 2) for x in arm.rotation_euler), 'mesh scale', tuple(o.scale), 'parent', o.parent and o.parent.name)
for b in ('Hips', 'Head', 'LeftHand', 'RightHand', 'RightForeArm', 'RightArm', 'LeftForeArm', 'LeftFoot'):
    b = arm.data.bones['mixamorig:' + b]; print('BONE', b.name, 'head', tuple(round(x, 3) for x in b.head_local), 'y', tuple(round(x, 2) for x in b.y_axis), 'x', tuple(round(x, 2) for x in b.x_axis))
for a in list(bpy.data.actions):          # only the walk is used: the rest are our own poses
    if 'walk' not in a.name: bpy.data.actions.remove(a)
# The normals that came with the model point the wrong way here and there: new ones, from the shape itself.
bpy.context.view_layer.objects.active = o; o.select_set(True)
if o.data.has_custom_normals: bpy.ops.mesh.customdata_custom_splitnormals_clear()
for p in o.data.polygons: p.use_smooth = True
# What nobody can see from outside (linings, the inside of the shirt) goes away: it only pokes through when he bends.
import bmesh, math, mathutils
bm = bmesh.new(); bm.from_mesh(o.data); bm.transform(o.matrix_world); tree = mathutils.bvhtree.BVHTree.FromBMesh(bm); bm.faces.ensure_lookup_table(); seen = set(); far = max(v.co.z for v in bm.verts) * 3
dirs = [mathutils.Vector((math.cos(a) * math.cos(e), math.sin(a) * math.cos(e), math.sin(e))) for e in (math.radians(x) for x in (-14, 0, 12, 38, 70)) for a in (i * math.tau / 30 for i in range(30))]
turned = set()
for f in bm.faces:
    pts = [f.calc_center_median()] + [v.co.lerp(f.calc_center_median(), .15) for v in f.verts]
    open_ = lambda n: sum(d.dot(n) > .06 and tree.ray_cast(p + n * far * 1e-5, d, far)[0] is None for p in pts for d in dirs)
    front_, back_ = open_(f.normal), open_(-f.normal)
    if front_ or back_: seen.add(f.index)
    if back_ > front_ and back_ > 6: turned.add(f.index)       # its back is what shows: it was made inside out
plain = set(seen)
for _ in range(3): seen |= {g.index for i in list(seen) for e in bm.faces[i].edges for g in e.link_faces}
gone = [f.index for f in bm.faces if f.index not in seen]
# What stays of a lining, right behind the cloth, goes a little deeper: it was poking through it at the back.
inner = {f.index for f in bm.faces if f.index in seen and f.index not in plain and (tree.ray_cast(f.calc_center_median() - f.normal * far * 1e-5, -f.normal, far * .012)[0] is not None)}
sink = {v.index: v.normal.copy() for v in bm.verts if v.link_faces and all(g.index in inner or g.index in gone for g in v.link_faces) and any(g.index in inner for g in v.link_faces)}; print('OK lining', len(inner), 'faces', len(sink), 'points'); bm.free(); print('OK hidden', len(gone), 'of', len(o.data.polygons))
back_to = o.matrix_world.inverted()
for i, n in sink.items(): v = o.data.vertices[i]; v.co = back_to @ (o.matrix_world @ v.co + n * far / 3 * .013)
bm = bmesh.new(); bm.from_mesh(o.data); bm.faces.ensure_lookup_table(); bmesh.ops.reverse_faces(bm, faces=[bm.faces[i] for i in turned]); print('OK turned', len(turned)); bmesh.ops.delete(bm, geom=[bm.faces[i] for i in gone], context='FACES'); bm.to_mesh(o.data); bm.free(); o.data.update()
# Around the waist the shirt, the belt and the trousers are separate shells: they must bend as one. Each point there
# takes the average of what is near it, whatever shell it belongs to.
names = {g.index: g.name for g in o.vertex_groups}; core = ('Hips', 'Spine', 'Spine1', 'Spine2', 'LeftUpLeg', 'RightUpLeg'); short = lambda n: n.replace('mixamorig:', '')
co = [o.matrix_world @ v.co for v in o.data.vertices]; H = max(c.z for c in co); W0 = [{short(names[g.group]): g.weight for g in v.groups if g.weight > 0} for v in o.data.vertices]
mine = [i for i, w in enumerate(W0) if w and max(w, key=w.get) in core and .4 < co[i].z / H < .8]; tree = mathutils.kdtree.KDTree(len(mine)); [tree.insert(co[i], i) for i in mine]; tree.balance(); R = .028 * H
near = {i: [(j, (1 - (d / R) ** 2) ** 2) for _, j, d in tree.find_range(co[i], R)] for i in mine}
for _ in range(3):
    new = {}
    for i in mine:
        t = {}
        for j, k in near[i]:
            for n, w in W0[j].items(): t[n] = t.get(n, 0) + w * k
        t = dict(sorted(t.items(), key=lambda x: -x[1])[:4]); s_ = sum(t.values()); new[i] = {n: w / s_ for n, w in t.items()}
    for i in mine: W0[i] = new[i]
back = {short(g.name): g for g in o.vertex_groups}
for i in mine:
    for g in list(o.data.vertices[i].groups): o.vertex_groups[g.group].remove([i])
    for n, w in W0[i].items(): back[n].add([i], w, 'REPLACE')
print('OK waist', len(mine))
m = o.data.materials[0]; m.use_nodes = True
for n in list(m.node_tree.nodes):
    if n.type == 'TEX_IMAGE': m.node_tree.nodes.remove(n)
bpy.ops.object.select_all(action='DESELECT'); o.select_set(True); arm.select_set(True); bpy.context.view_layer.objects.active = arm
bpy.ops.export_scene.gltf(filepath=out, export_format='GLB', use_selection=True, export_animation_mode='ACTIONS', export_yup=True, export_image_format='NONE', export_def_bones=False, export_optimize_animation_size=True)
print('OK')
