// Other bodies out of the one we have. They keep his height, his head and where his hands go, so that every hair, face,
// sword and shield serves all of them: only how wide each part is changes, and where the shoulders are.
// widths: how thick each limb is, beside his · torso: [height as a part of the way from hips to neck, across, deep] · ombros: as in DESENHO · pes: how far apart the feet are, beside his
export const CORPOS = {
	m: null,
	f: {
		ombros: 0.78, pes: 0.78, membros: { Arm: 0.68, ForeArm: 0.68, Hand: 0.82, UpLeg: 1.0, Leg: 0.8, Foot: 0.8 },
		torso: [[-0.75, 1.2, 1.16], [-0.3, 1.22, 1.18], [-0.1, 1.2, 1.14], [0.06, 1.06, 1.0], [0.2, 0.74, 0.78], [0.32, 0.62, 0.72], [0.46, 0.68, 0.84], [0.6, 0.78, 1.12], [0.7, 0.8, 1.22], [0.8, 0.8, 1.02], [0.95, 0.84, 0.88], [1.1, 0.78, 0.82]]
	},
	// A Pedreiro: as wide as a door, the trunk one block, thick wrists and ankles.
	p: {
		ombros: 1.3, pes: 1.12, membros: { Arm: 1.42, ForeArm: 1.38, Hand: 1.12, UpLeg: 1.24, Leg: 1.26, Foot: 1.16 },
		torso: [[-0.75, 1.16, 1.18], [-0.3, 1.2, 1.24], [0, 1.24, 1.34], [0.2, 1.32, 1.46], [0.4, 1.34, 1.46], [0.6, 1.32, 1.36], [0.8, 1.28, 1.26], [0.95, 1.3, 1.28], [1.1, 1.3, 1.3]]
	}
};
/** Changes a mesh in its rest pose. */
export function molda(THREE, mesh, B) {
	const g = mesh.geometry, p = g.attributes.position, si = g.attributes.skinIndex, sw = g.attributes.skinWeight, list = mesh.skeleton.bones.map((b, i) => [b.name.replace(/^mixamorig:?/, ''), new THREE.Vector3().setFromMatrixPosition(mesh.skeleton.boneInverses[i].clone().invert())]), at = Object.fromEntries(list), v = new THREE.Vector3(), q = new THREE.Vector3(), sum = new THREE.Vector3();
	const NEXT = { Arm: 'ForeArm', ForeArm: 'Hand', Hand: 'HandMiddle1', UpLeg: 'Leg', Leg: 'Foot', Foot: 'ToeBase' }, from = at.Hips.y, to = at.Neck.y, cx = (at.Hips.x + at.Spine2.x) / 2;
	const curve = (k, c) => { const T = B.torso; if (k <= T[0][0]) return T[0][c]; for (let i = 1; i < T.length; i++) if (k < T[i][0]) { const a = T[i - 1], b = T[i], x = (k - a[0]) / (b[0] - a[0]); return a[c] + (b[c] - a[c]) * x * x * (3 - 2 * x); } return T.at(-1)[c]; };
	for (let i = 0; i < p.count; i++) {
		v.fromBufferAttribute(p, i); sum.set(0, 0, 0);
		for (let j = 0; j < 4; j++) {
			const w = sw.getComponent(i, j); if (!w) continue; const [name] = list[si.getComponent(i, j)], m = name.match(/^(Left|Right)(Arm|ForeArm|Hand|UpLeg|Leg|Foot|ToeBase)/), part = m && (m[2] === 'ToeBase' ? 'Foot' : m[2]);
			if (part) { const a = at[m[1] + part], b = at[m[1] + NEXT[part]] ?? a, d = q.copy(b).sub(a), L = d.lengthSq() || 1, t = v.clone().sub(a).dot(d) / L, on = a.clone().addScaledVector(d, t); sum.addScaledVector(on.lerp(v, B.membros[part]).sub(v), w); }
			else { const k = (v.y - from) / (to - from); sum.addScaledVector(q.set((v.x - cx) * (curve(k, 2) - 1), 0, v.z * (curve(k, 1) - 1)), w); }
		}
		p.setXYZ(i, v.x + sum.x, v.y + sum.y, v.z + sum.z);
	}
	p.needsUpdate = true; g.computeVertexNormals(); g.attributes.inkN?.copy(g.attributes.normal);
	return Object.fromEntries(['Hips', 'Spine2', 'Neck', 'LeftArm', 'RightArm', 'LeftUpLeg', 'LeftFoot'].map((k) => [k, at[k]?.toArray().map((x) => +x.toFixed(3))]));
}
