"""Builds the parts of the character creator from the models: everything on the same skeleton, or on the same head.
corpo.glb: the skeleton, the walk, the hands and the green tunic. cavaleiro.glb: the knight's clothes. cabecas.glb: a bald
head and two heads of hair, already in place. lobo.glb: the wolf, its walk, and a jaw.
Blender -b --factory-startup -P pecas.py -- corpo|cavaleiro|cabecas|lobo"""
import bpy, bmesh, sys, os, json, mathutils, numpy as np
HERE = os.path.dirname(os.path.abspath(__file__)); sys.path.insert(0, HERE); sys.dont_write_bytecode = True
from malhas import *
RAW = os.path.join(HERE, '..', 'raw', ''); OUT = os.path.join(HERE, '..', 'pagina', 'pecas', ''); what = sys.argv[-1]; V3 = mathutils.Vector
def so_anda():
    for a in list(bpy.data.actions):
        if 'walk' not in a.name: bpy.data.actions.remove(a)
def skin_or_hair(c):
    r, g, b = c[:, 0], c[:, 1], c[:, 2]; return (r > 150) & ((b / r > .55) & (g / r < .9) | (b / r < .66) & (g / r > .7))

if what == 'corpo':
    arm, o = abre(RAW + 'bento_anims.fbx'); so_anda(); part, v, n = cascas(o); col = cores(o, RAW + 'bento_pintado.png'); z = np.array([np.mean([v[i][2] for i in p.vertices]) for p in o.data.polygons]) - .5
    hands = np.isin(part, (2, 3)); xy = np.array([np.mean([v[i][:2] for i in p.vertices], 0) for p in o.data.polygons]); throat = (z > .3) & (np.hypot(xy[:, 0] + .002, xy[:, 1]) < .037); head = ~hands & (throat | (z > .385) | (z > .31) & skin_or_hair(col) | (z > .352)); print('OK hands', hands.sum(), 'head', head.sum())
    m = o.copy(); m.data = o.data.copy(); bpy.context.scene.collection.objects.link(m); m.name = m.data.name = 'maos'; o.name = o.data.name = 'tunica'
    tira(m, np.nonzero(~hands | (col[:, 1] > col[:, 0] * .97))[0]);      # the wrist brought a thread of sleeve along
    alisa(m); forro(o, np.nonzero(head | hands)[0]); alisa(o); cintura(o); sem_textura(o); sem_textura(m); salva([arm, o, m], OUT + 'corpo.glb')

if what == 'cavaleiro':
    arm, o = abre(RAW + 'cav_rig.fbx'); part, v, n = cascas(o); print('OK pieces', len(n), n[:16].tolist()); col = cores(o, RAW + 'cav_pintado.png'); mid = {k: np.mean([v[i][2] for p in np.nonzero(part == k)[0] for i in o.data.polygons[p].vertices]) - .5 for k in range(len(n))}
    drop = [k for k in range(len(n)) if mid[k] > .375 or k in (3, 7, 8)]; keep = ~np.isin(part, drop); W = pesos(o); of = {}
    for p, k in zip(o.data.polygons, part):
        for i in p.vertices: of[i] = k
    mean = lambda idx: {n_: float(np.mean([W[i].get(n_, 0) for i in idx])) for n_ in {b for i in idx for b in W[i]}}; new = {}
    # Steel doesn't bend: every plate, bracer and strap moves as one piece, with the average of what its points would do.
    faces = lambda f: sorted({i for p in np.nonzero(f)[0] for i in o.data.polygons[p].vertices}); zc = np.array([np.mean([v[i][2] for i in p.vertices]) for p in o.data.polygons]) - .5; yc = np.array([np.mean([v[i][1] for i in p.vertices]) for p in o.data.polygons])
    grey = np.ptp(col, axis=1); steel = (part == 2) & (zc > .095) & (zc < .31) & ((np.abs(yc) < .098) & (grey < 26) & (col.mean(1) > 60) | (np.abs(yc) < .125) & (zc < .26) & (grey < 12) & (col.mean(1) > 105)); chest = {'Spine1': 1.0}; print('OK breastplate faces', steel.sum(), {b: round(w, 2) for b, w in chest.items()})
    for i in faces(steel | (part == 2) & (np.abs(yc) < .075) & (zc > .09)): new[i] = chest                                  # the breastplate, and the cloth under it
    for k in range(len(n)):
        if k in drop or k in (0, 2, 4, 5, 6, 11, 16, 17, 20, 32, 45): continue                                   # cloth, belt and boots do bend
        idx = [i for i, q in of.items() if q == k]; w = mean(idx); new_w = chest if mid[k] > .12 and abs(np.mean([v[i][1] for i in idx])) < .105 and k not in (12, 13, 21, 22) else w
        for i in idx: new[i] = new_w
    collar = [i for i, q in of.items() if q == 0]; w = {b: x for b, x in mean(collar).items() if b in ('Spine2', 'Neck')}; w = {'Spine2': .75, 'Neck': .25}
    for i in collar: new[i] = w                                                                                  # the fur goes with the chest, and a little with the neck
    # Shoulder and knee plates get bones of their own: they turn part of the way with the limb, each one a little more than the one above.
    plates = {k: ('Left' if np.mean([v[i][1] for i in of if of[i] == k]) > 0 else 'Right') + n_ for ks, n_ in (((12, 13), 'Ombreira1'), ((25, 26), 'Ombreira2'), ((27, 28), 'Ombreira3'), ((14, 15, 18, 19), 'Joelheira')) for k in ks}; bpy.context.view_layer.objects.active = arm; bpy.ops.object.mode_set(mode='EDIT'); eb = arm.data.edit_bones; pre = 'mixamorig:'
    for n_ in sorted(set(plates.values())): side = 'Left' if n_.startswith('Left') else 'Right'; joint = eb[pre + side + ('Leg' if 'Joelheira' in n_ else 'Arm')]; e = eb.new(pre + n_); e.head = joint.head; e.tail = joint.tail; e.roll = joint.roll; e.parent = eb[pre + side + ('UpLeg' if 'Joelheira' in n_ else 'Shoulder')]
    bpy.ops.object.mode_set(mode='OBJECT'); [o.vertex_groups.new(name=pre + n_) for n_ in sorted(set(plates.values()))]
    for i, k in of.items():
        if k in plates: new[i] = {plates[k]: 1.0}
        if k in (21, 22): new[i] = {('Left' if v[i][1] > 0 else 'Right') + 'Arm': 1.0}
    pesa(o, new); rigid = set(new); amacia(o, [i for i, q in of.items() if q == 2 and .02 < v[i][2] - .5 < .36], 14, rigid)          # from the breastplate to the sleeve, little by little
    rigid = set(new); o.name = o.data.name = 'cavaleiro'; mark = o.vertex_groups.new(name='duro'); mark.add(sorted(rigid), 1, 'REPLACE'); forro(o, np.nonzero(~keep)[0]); alisa(o)
    hard = [x.index for x in o.data.vertices if any(g.group == mark.index for g in x.groups)]; o.vertex_groups.remove(o.vertex_groups['duro']); cintura(o, hard); sem_textura(o); bpy.data.actions and [bpy.data.actions.remove(a) for a in list(bpy.data.actions)]; salva([arm, o], OUT + 'cavaleiro.glb', False)

if what == 'cabecas':
    fit = json.load(open(RAW + 'encaixe.json')); made = []; bald = None; bpy.ops.wm.read_factory_settings(use_empty=True)
    for src, name in (('bcareca', 'cabeca'), ('bcurto', 'curto'), ('brabo', 'rabo')):
        was = set(bpy.data.objects); bpy.ops.import_scene.fbx(filepath=RAW + src + '_p2.fbx'); o = max((x for x in bpy.data.objects if x not in was and x.type == 'MESH'), key=lambda x: len(x.data.vertices)); o.data.transform(o.matrix_world); o.parent = None; o.matrix_world = mathutils.Matrix(); o.name = o.data.name = name; s, t = fit[src]
        if name == 'cabeca':
            for v in o.data.vertices:        # under the jaw the neck goes straight down into the collar: no shoulders
                if v.co.z < -.35:
                    x, y = (v.co.x + .11) / .18, v.co.y / .168; r = max(1, (x * x + y * y) ** .5); v.co = V3((x / r * .18 - .11, y / r * .168, -.35 + (v.co.z + .35) * 2.1))
            bm = bmesh.new(); bm.from_mesh(o.data); bmesh.ops.remove_doubles(bm, verts=[v for v in bm.verts if v.is_boundary and abs(v.co.y) > .2 and v.co.z > -.2], dist=1e-5); uv = bm.loops.layers.uv.active; ring = [e for e in bm.edges if e.is_boundary and all(abs(v.co.y) > .17 and abs(v.co.x) < .12 and -.2 < v.co.z < .2 for v in e.verts)]; old = {f for f in bm.faces}; got = bmesh.ops.holes_fill(bm, edges=ring, sides=80)['faces']
            for f in got:
                for l in f.loops: q = next((k for g in l.vert.link_faces if g in old for k in g.loops if k.vert is l.vert), None); l[uv].uv = q[uv].uv if q else (0, 0)
            print('OK ears closed', len(got)); bm.to_mesh(o.data); bm.free()
        else:
            keep = set(np.load(RAW + src + '_p2-cabelo.npy').tolist()); o.data.calc_loop_triangles(); polys = {x.polygon_index for i, x in enumerate(o.data.loop_triangles) if i in keep}
            if name == 'rabo':                # how far down the ponytail each point is goes in a second set of texture coordinates
                part, v, _ = cascas(o); swing = {i for p, k in zip(o.data.polygons, part) if k == 2 for i in p.vertices}; tie = V3((-.2, 0, .37)); far = max((o.data.vertices[i].co - tie).length for i in swing); uv2 = o.data.uv_layers.new(name='solto')
                for l in o.data.loops: uv2.data[l.index].uv = ((o.data.vertices[l.vertex_index].co - tie).length / far if l.vertex_index in swing else 0, 0)
                o.data.uv_layers.active_index = 0; print('OK ponytail points', len(swing))
            tira(o, [p.index for p in o.data.polygons if p.index not in polys])
        for v in o.data.vertices: v.co = v.co * s + V3(t) + V3((0, 0, .5))
        alisa(o)
        if name == 'cabeca': bald = mathutils.bvhtree.BVHTree.FromPolygons([v.co for v in o.data.vertices], [p.vertices[:] for p in o.data.polygons])
        else:                                 # hair never goes under the skin: where it did, it comes out
            out = 0; gap = .0016
            for v in o.data.vertices:
                p, n, _, d = bald.find_nearest(v.co); side = (v.co - p).dot(n)
                if side < gap and d < .02: v.co += n * (gap - side); out += 1
            o.data.update(); print('OK', name, 'came out', out, 'of', len(o.data.vertices))
        sem_textura(o); made.append(o)
    for x in list(bpy.data.objects):
        if x not in made: bpy.data.objects.remove(x)
    salva(made, OUT + 'cabecas.glb', False)

if what == 'lobo':
    arm, o = abre(RAW + 'lobo_rig.fbx'); was = set(bpy.data.objects)          # the file with the walk lost the paws and the tip of the tail: only its movement is used
    bpy.ops.import_scene.fbx(filepath=RAW + 'lobo_anda.fbx'); other = next(x for x in bpy.data.objects if x not in was and x.type == 'ARMATURE'); act = other.animation_data.action; slot = other.animation_data.action_slot
    print('OK rests differ by', max((arm.data.bones[b.name].head_local - b.head_local).length for b in other.data.bones)); arm.animation_data_create(); arm.animation_data.action = act; arm.animation_data.action_slot = slot; act.name = 'anda'
    for x in list(bpy.data.objects):
        if x not in was: bpy.data.objects.remove(x)
    for a in list(bpy.data.actions):
        if a != act: bpy.data.actions.remove(a)
    print('OK actions', [(a.name, tuple(a.frame_range)) for a in bpy.data.actions], bpy.context.scene.render.fps); part, v, n = cascas(o); print('OK pieces', n.tolist()); lo, hi = v.min(0), v.max(0); print('OK box', lo.round(3).tolist(), hi.round(3).tolist())
    NAMES = {'tripo::Root': 'Raiz', 'bone_4': 'OmbroE', 'bone_9': 'OmbroD', 'bone_19': 'TrasD0', 'bone_23': 'Rabo0', 'bone_24': 'Rabo1', 'bone_25': 'Rabo2', 'bone_26': 'Rabo3', 'tripo::Tail_0': 'Rabo4', 'tripo::Tail_1': 'Rabo5', **{f'tripo::Spine_{i}': f'Coluna{i}' for i in range(4)}, **{f'tripo::Head_{i}': f'Cabeca{i}' for i in range(4)}, **{f'tripo::0_{a}_Limb_{i}': f'Frente{b}{i}' for a, b in (('Left', 'E'), ('Right', 'D')) for i in range(4)}, **{f'tripo::1_Left_Limb_{i}': f'TrasE{i}' for i in range(4)}, **{f'tripo::1_Right_Limb_{i}': f'TrasD{i + 1}' for i in range(3)}}
    for b in arm.data.bones: b.name = NAMES.get(b.name, b.name)
    print('OK bones', [b.name for b in arm.data.bones])
    # The jaw: what is under the line of the open mouth.
    z0 = lo[2] + .385 * (hi[2] - lo[2]) / .769 if False else lo[2] + .3845; S_ = hi[0] - lo[0]; at = lambda x, z: V3((x, 0, z + z0)); inv = arm.matrix_world.inverted()
    bpy.context.view_layer.objects.active = arm; bpy.ops.object.mode_set(mode='EDIT'); e = arm.data.edit_bones.new('Mandibula'); e.head = inv @ at(.365, .17); e.tail = inv @ at(.45, .115); e.parent = arm.data.edit_bones['Cabeca2']
    for n_, y in (('OrelhaE', .075), ('OrelhaD', -.075)): q = arm.data.edit_bones.new(n_); q.head = inv @ (at(.318, .312) + V3((0, y, 0))); q.tail = inv @ (at(.33, .385) + V3((0, y * 1.1, 0))); q.parent = arm.data.edit_bones['Cabeca2']
    # The base of an ear goes down outward; the crown between them stays where it is.
    bpy.ops.object.mode_set(mode='OBJECT'); jaw = o.vertex_groups.new(name='Mandibula'); ears = {i: ('OrelhaE' if p[1] > 0 else 'OrelhaD', max(0, min(1, (p[2] - z0 - .33 + (abs(p[1]) - .05) * .8) / .026)) * max(0, min(1, (abs(p[1]) - .034) / .014))) for i, p in enumerate(v) if .24 < p[0] < .4 and abs(p[1]) > .034 and p[2] - z0 > .28}; [o.vertex_groups.new(name=n_) for n_ in ('OrelhaE', 'OrelhaD')]; W = pesos(o); new = {}; tongue = {i for p, k in zip(o.data.polygons, part) if k == 1 for i in p.vertices}
    for i, p in enumerate(v):
        x, z = p[0], p[2] - z0; line = .178 - (x - .382) * .49; below = line - z; k = max(0, min(1, (x - .355) / .035)) * max(0, min(1, (below + .004) / .01)) * max(0, min(1, (z - .045) / .02 + 1)) if x > .355 and z > .03 else 0
        if i in tongue: k = 1
        if k > 0: w = {b: a * (1 - k) for b, a in W[i].items()}; w['Mandibula'] = k; new[i] = {b: a for b, a in w.items() if a > 0}
    amacia(o, [i for i in range(len(v)) if i not in tongue], 5)
    W = pesos(o); new = {i: {**{b: a * (1 - w['Mandibula']) for b, a in W[i].items()}, 'Mandibula': w['Mandibula']} for i, w in new.items()}; pesa(o, new); W = pesos(o); pesa(o, {i: {**{b: a * (1 - k) for b, a in W[i].items() if a * (1 - k) > 0}, n_: k} for i, (n_, k) in ears.items() if k > 0}); print('OK jaw points', len(new), 'ears', len(ears)); o.name = o.data.name = 'lobo'; sem_textura(o); salva([arm, o], OUT + 'lobo.glb')
