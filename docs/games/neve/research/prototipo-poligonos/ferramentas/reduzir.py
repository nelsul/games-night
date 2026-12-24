"""Makes a dense model light enough for a phone without changing how it looks: its own paint, its own facets, fewer triangles.
Blender -b --factory-startup -P reduzir.py -- in.glb out.glb triangles[,triangles...] texture-side [texture.png] [foto] [alcance.01: how far, in heights, the paint is looked for] [rosto.5: how much more the face keeps] [sombra.6: how dark the hollows get]
The simpler mesh gets a paint layout of its own, and the dense one's color is baked on it: simplified along with the mesh, painted hems tore.
With several numbers it writes out-<n>.glb for each. foto: also the dense one's picture, to compare (relatorio/)."""
import bpy, sys, os, math, mathutils, time, numpy as np
src, out, many, side, *more = sys.argv[sys.argv.index('--') + 1:]; many = [int(x) for x in many.split(',')]; side = int(side); photo = 'foto' in more; REACH = next((float(x[7:]) for x in more if x.startswith('alcance')), .003); tex = next((x for x in more if x.endswith('.png')), None); SHADE = next((float(x[6:]) for x in more if x.startswith('sombra')), 0); KEEP = next((float(x[5:]) for x in more if x.startswith('rosto')), .75); t0 = time.time(); say = lambda *a: print('OK', f'{time.time() - t0:.0f}s', *a, flush=True)
bpy.ops.wm.read_factory_settings(use_empty=True); bpy.ops.import_scene.gltf(filepath=src); sc = bpy.context.scene; arm = next((o for o in sc.objects if o.type == 'ARMATURE'), None); high = max((o for o in sc.objects if o.type == 'MESH'), key=lambda o: len(o.data.vertices))
for x in [x for x in sc.objects if x.type == 'MESH' and x is not high]: bpy.data.objects.remove(x)
if arm: arm.data.pose_position = 'REST'
def only(o): bpy.ops.object.select_all(action='DESELECT'); o.select_set(True); bpy.context.view_layer.objects.active = o
def use(o, kind, **k):
    m = o.modifiers.new('x', kind); [setattr(m, a, b) for a, b in k.items()]; only(o); bpy.ops.object.modifier_move_to_index(modifier='x', index=0); bpy.ops.object.modifier_apply(modifier='x')
R = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), 'relatorio'); os.makedirs(R, exist_ok=True); co = np.empty(len(high.data.vertices) * 3); high.data.vertices.foreach_get('co', co); M = np.array(high.matrix_world); w = co.reshape(-1, 3) @ M[:3, :3].T + M[:3, 3]; lo, hi = w.min(0), w.max(0); H = float((hi - lo)[2]); mid = mathutils.Vector((lo + hi) / 2); say('read', len(high.data.polygons), 'triangles, tall', round(H, 3), 'wide', (hi - lo).round(2), 'textures', [tuple(i.size) for i in bpy.data.images if i.size[0]])
def picture(o, name):
    """From where Tripo takes hers."""
    sc.render.engine = 'BLENDER_WORKBENCH'; sh = sc.display.shading; sh.light = 'STUDIO'; sh.color_type = 'TEXTURE'; sh.show_specular_highlight = False; sc.render.resolution_x = sc.render.resolution_y = 1000; sc.view_settings.view_transform = 'Standard'
    if not sc.camera: cam = bpy.data.objects.new('c', bpy.data.cameras.new('c')); sc.collection.objects.link(cam); sc.camera = cam; cam.data.type = 'ORTHO'
    sc.camera.data.ortho_scale = max(hi - lo) * 1.12
    for x in sc.objects:
        if x.type == 'MESH': x.hide_render = x is not o
    for i, a in enumerate((-60, 10, 120)): d = mathutils.Vector((math.cos(math.radians(a)), math.sin(math.radians(a)), .17)).normalized(); sc.camera.location = mid + d * H * 4; sc.camera.rotation_euler = d.to_track_quat('Z', 'Y').to_euler(); sc.render.filepath = os.path.join(R, f'{name}-{i}.png'); bpy.ops.render.render(write_still=True)
base = os.path.splitext(os.path.basename(out))[0]
if photo: picture(high, base + '-cheio')
img = bpy.data.images.load(tex) if tex else max((i for i in bpy.data.images if i.size[0]), key=lambda i: i.size[0]); 
mat = bpy.data.materials.new('alta'); mat.use_nodes = True; n = mat.node_tree.nodes; n.clear(); tx, em, ou = n.new('ShaderNodeTexImage'), n.new('ShaderNodeEmission'), n.new('ShaderNodeOutputMaterial'); tx.image = img; mat.node_tree.links.new(tx.outputs[0], em.inputs[0]); mat.node_tree.links.new(em.outputs[0], ou.inputs[0]); high.data.materials.clear(); high.data.materials.append(mat)
sc.cycles.device = 'CPU'; sc.cycles.samples = 1; sc.render.bake.use_selected_to_active = True; sc.render.bake.margin = 12; sc.view_settings.view_transform = 'Standard'
only(high)
if high.data.has_custom_normals: bpy.ops.mesh.customdata_custom_splitnormals_clear()
use(high, 'WELD', merge_threshold=2e-5); heads = {g.index for g in high.vertex_groups if g.name.split(':')[-1] in ('Head', 'HeadTop_End', 'Cabeca1', 'Cabeca2', 'Cabeca3', 'Mandibula')}
for tris in sorted(many, reverse=True):
    o = high.copy(); o.data = high.data.copy(); sc.collection.objects.link(o)
    if heads: # the face keeps more: that is where everybody looks
        few = o.vertex_groups.new(name='simples')
        for v in o.data.vertices: few.add([v.index], 1 - KEEP * min(1, sum(g.weight for g in v.groups if g.group in heads)), 'REPLACE')
    if len(o.data.polygons) > tris: use(o, 'DECIMATE', ratio=tris / len(o.data.polygons), use_collapse_triangulate=True, **({'vertex_group': 'simples', 'vertex_group_factor': 1.5} if heads else {}))
    if heads: o.vertex_groups.remove(o.vertex_groups['simples'])
    only(o); bpy.ops.object.shade_smooth(); o.data.set_sharp_from_angle(angle=math.radians(18))  # its facets stay facets
    bpy.ops.object.mode_set(mode='EDIT'); bpy.ops.mesh.select_all(action='SELECT'); bpy.ops.uv.smart_project(angle_limit=math.radians(66), island_margin=.002, area_weight=0); bpy.ops.object.mode_set(mode='OBJECT')
    path = os.path.splitext(out)[0] + (f'-{tris}' if len(many) > 1 else ''); new = bpy.data.images.new('cor', side, side); low = bpy.data.materials.new('pele'); low.use_nodes = True; tn = low.node_tree.nodes.new('ShaderNodeTexImage'); tn.image = new; low.node_tree.nodes.active = tn; o.data.materials.clear(); o.data.materials.append(low); low.node_tree.links.new(tn.outputs[0], low.node_tree.nodes['Principled BSDF'].inputs['Base Color'])
    sc.render.engine = 'CYCLES'; bpy.ops.object.select_all(action='DESELECT'); high.hide_render = o.hide_render = False; high.select_set(True); o.select_set(True); bpy.context.view_layer.objects.active = o; bpy.ops.object.bake(type='EMIT', cage_extrusion=H * REACH, max_ray_distance=H * REACH * 3); 
    if SHADE: # the soft dark of hollows (under the chin, an arm, a cape), painted in once and for all
        soft = bpy.data.images.new('sombra', side // 2, side // 2); tn.image = soft; sc.render.bake.use_selected_to_active = False; sc.cycles.samples = 48; high.hide_render = True; only(o); sc.world = sc.world or bpy.data.worlds.new('w'); sc.world.light_settings.distance = H * .16; bpy.ops.object.bake(type='AO'); soft.scale(side, side); a, b = np.empty(side * side * 4, np.float32), np.empty(side * side * 4, np.float32); new.pixels.foreach_get(a); soft.pixels.foreach_get(b); a, b = a.reshape(-1, 4), b.reshape(-1, 4); a[:, :3] *= 1 - SHADE * (1 - np.clip(b[:, :3] * 1.12, .42, 1)) * np.array([.92, 1, .96]); new.pixels.foreach_set(a.ravel()); tn.image = new; sc.render.bake.use_selected_to_active = True; sc.cycles.samples = 1
    new.filepath_raw = path + '.png'; new.file_format = 'PNG'; new.save(); only(o); say('painted', side)
    if o.vertex_groups: bpy.ops.object.vertex_group_limit_total(group_select_mode='ALL', limit=4); bpy.ops.object.vertex_group_normalize_all(lock_active=False)
    path += '.glb'; bpy.ops.object.select_all(action='DESELECT'); [x.select_set(True) for x in (o, arm) if x]; bpy.ops.export_scene.gltf(filepath=path, export_format='GLB', use_selection=True, export_image_format='NONE', export_animations=False, export_yup=True)
    say(os.path.basename(path), len(o.data.polygons), 'triangles', os.path.getsize(path) // 1024, 'KB, bones', len(arm.data.bones) if arm else 0); picture(o, os.path.basename(path)[:-4])
