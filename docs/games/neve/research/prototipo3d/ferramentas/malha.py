"""Writes a model's triangles, UVs and normals to an .npz, for projetar.py. Blender -b --factory-startup -P malha.py -- in out.npz"""
import bpy, sys, numpy as np
src, out = sys.argv[sys.argv.index('--') + 1:]; bpy.ops.wm.read_factory_settings(use_empty=True)
(bpy.ops.import_scene.fbx if src.endswith('.fbx') else bpy.ops.import_scene.gltf)(filepath=src)
o = max((o for o in bpy.context.scene.objects if o.type == 'MESH'), key=lambda o: len(o.data.vertices)); me = o.data; me.calc_loop_triangles(); M = np.array(o.matrix_world)
v = np.array([x.co[:] for x in me.vertices]); v = v @ M[:3, :3].T + M[:3, 3]; t = me.loop_triangles
R = np.linalg.inv(M[:3, :3]).T; n = np.array([x.normal[:] for x in me.vertices]) @ R.T; n /= np.linalg.norm(n, axis=1, keepdims=True) + 1e-9
np.savez(out, v=v, n=n, tri=np.array([x.vertices[:] for x in t]), uv=np.array([[me.uv_layers.active.data[l].uv[:] for l in x.loops] for x in t]), poly=np.array([x.polygon_index for x in t]))
for i in bpy.data.images:
    if i.size[0]: i.filepath_raw = out.replace('.npz', '-tripo.png'); i.file_format = 'PNG'; i.save(); break
print('OK', v.shape, len(t), v.min(0), v.max(0))
