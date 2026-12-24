"""Renders a model from several sides, to look at it. Run:
Blender -b --factory-startup -P ver.py -- model.glb out_prefix [front angle in degrees]"""
import bpy, sys, math, mathutils
src, out, turn, paint = (sys.argv[sys.argv.index('--') + 1:] + ['0', ''][max(0, len(sys.argv) - sys.argv.index('--') - 3):])[:4]
bpy.ops.wm.read_factory_settings(use_empty=True)
if src.endswith('.fbx'): bpy.ops.import_scene.fbx(filepath=src)
else: bpy.ops.import_scene.gltf(filepath=src)
if paint:
    new = bpy.data.images.load(paint)
    for m in bpy.data.materials:
        for n in (m.node_tree.nodes if m.node_tree else []):
            if n.type == 'TEX_IMAGE': n.image = new
sc = bpy.context.scene; ob = [o for o in sc.objects if o.type == 'MESH']
for o in ob: print('MESH', o.name, 'verts', len(o.data.vertices), 'faces', len(o.data.polygons), 'quads', sum(len(p.vertices) == 4 for p in o.data.polygons), 'mats', [m.name for m in o.data.materials], 'groups', len(o.vertex_groups))
for i in bpy.data.images: print('IMAGE', i.name, tuple(i.size))
for o in sc.objects:
    if o.type == 'ARMATURE': print('BONES', len(o.data.bones), [b.name for b in o.data.bones])
co = [o.matrix_world @ mathutils.Vector(c) for o in ob for c in o.bound_box]
lo = mathutils.Vector([min(c[i] for c in co) for i in range(3)]); hi = mathutils.Vector([max(c[i] for c in co) for i in range(3)]); mid = (lo + hi) / 2; H = hi.z - lo.z
print('BOX', tuple(round(x, 3) for x in lo), tuple(round(x, 3) for x in hi))
cam = bpy.data.objects.new('cam', bpy.data.cameras.new('cam')); sc.collection.objects.link(cam); sc.camera = cam; cam.data.type = 'ORTHO'
sc.render.film_transparent = False; sc.render.engine = 'BLENDER_WORKBENCH'; sh = sc.display.shading; sc.display.render_aa = '8'
sh.background_type = 'VIEWPORT'; sh.background_color = (.84, .8, .7); sc.view_settings.view_transform = 'Standard'
def shot(name, a, target, scale, w, h, color, light):
    r = math.radians(a + float(turn)); d = mathutils.Vector((math.sin(r), -math.cos(r), 0)); cam.location = target + d * H * 3; cam.rotation_euler = (-d).to_track_quat('-Z', 'Y').to_euler()
    cam.data.ortho_scale = scale; sc.render.resolution_x, sc.render.resolution_y = w, h; sh.color_type = color; sh.light = light; sh.show_cavity = light == 'STUDIO'
    sh.show_object_outline = False; sc.render.filepath = f'{out}-{name}.png'; bpy.ops.render.render(write_still=True)
face = mathutils.Vector((mid.x, mid.y, hi.z - H * .085))
for n, a in (('0', 0), ('35', 35), ('90', 90), ('180', 180)):
    shot('barro-' + n, a, mid, H * 1.06, 420, 760, 'SINGLE', 'STUDIO'); shot('cor-' + n, a, mid, H * 1.06, 420, 760, 'TEXTURE', 'FLAT')
for n, a in (('0', 0), ('35', 35), ('90', 90)):
    shot('rosto-barro-' + n, a, face, H * .2, 420, 420, 'SINGLE', 'STUDIO'); shot('rosto-cor-' + n, a, face, H * .2, 420, 420, 'TEXTURE', 'FLAT')
