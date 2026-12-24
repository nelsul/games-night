// A character that is always the same person, painted whole in each outfit: the mould gives the artist a body in clay with
// its head on, and, apart, the pieces that go over it (what covers the head, gloves and boots), each made from the body itself.
export async function fotografa(c) {
	const { P, STAFF, QUEM: q, names, draft, stand, only, CLAY, PINK, line, W, H, send, bends, bend, VISTA, NEAR, DEEP, DENTRO, strap, handle, tunica, depth, shot } = c, { THREE, V, bones, roupas, maos, cabeca, sword, shield, scene, camera, renderer, corpo, root, sun } = P;
	const body = roupas.tunica, bn = body.skeleton.bones.map((b) => b.name.replace(/^mixamorig:?/, '')), extras = [];
	const at = Object.fromEntries(bn.map((n, i) => [n, V().setFromMatrixPosition(body.skeleton.boneInverses[i].clone().invert())])), unit = corpo.at.Hips.distanceTo(corpo.at.LeftFoot) / at.Hips.distanceTo(at.LeftFoot), tint = (g, hex = '#c9c5bc') => { const k = new THREE.Color(hex), n = g.attributes.position.count, a = new Float32Array(n * 3); for (let i = 0; i < n; i++) k.toArray(a, i * 3); g.setAttribute('color', new THREE.BufferAttribute(a, 3)); return g; };
	const weights = (g, i, names) => { let w = 0; for (let j = 0; j < 4; j++) if (names.includes(bnOf[g.attributes.skinIndex.getComponent(i, j)])) w += g.attributes.skinWeight.getComponent(i, j); return w; }; let bnOf = bn;
	const add = (g, skeleton, hex) => { const m = new THREE.SkinnedMesh(tint(g, hex), CLAY); m.frustumCulled = false; body.parent.add(m); m.bind(skeleton, body.bindMatrix); extras.push(m); return m; };
	/** Normals that agree where the paint has a seam: thicker, a mesh would open there. */
	const seams = new Map(), welded = (g) => { if (seams.has(g)) return seams.get(g); const p = g.attributes.position, n = g.attributes.normal, by = new Map(), key = (i) => [p.getX(i), p.getY(i), p.getZ(i)].map((x) => Math.round(x * 2e4)).join(), o = new THREE.BufferAttribute(new Float32Array(p.count * 3), 3); for (let i = 0; i < p.count; i++) { const k = key(i), s = by.get(k) ?? [0, 0, 0]; s[0] += n.getX(i); s[1] += n.getY(i); s[2] += n.getZ(i); by.set(k, s); } for (let i = 0; i < p.count; i++) o.setXYZ(i, ...by.get(key(i))); seams.set(g, o); return o; };
	/** The part of a mesh that keeps(v, i) says, made thicker by fat(v, i) meters. */
	function part(mesh, keep, fat = () => 0, hex) {
		bnOf = mesh.skeleton.bones.map((b) => b.name.replace(/^mixamorig:?/, '')); const g = mesh.geometry, p = g.attributes.position, nn = welded(mesh.geometry), idx = g.index ? g.index.array : [...Array(p.count).keys()], map = new Map(), out = { pos: [], si: [], sw: [], idx: [] }, v = V(), n = V(), ok = new Uint8Array(p.count);
		for (let i = 0; i < p.count; i++) ok[i] = keep(v.fromBufferAttribute(p, i), i, g) ? 1 : 0;
		const take = (i) => { if (!map.has(i)) { map.set(i, map.size); v.fromBufferAttribute(p, i); n.fromBufferAttribute(nn, i).normalize(); const f = fat(v, i, g) / unit; out.pos.push(v.x + n.x * f, v.y + n.y * f, v.z + n.z * f); for (let j = 0; j < 4; j++) { out.si.push(g.attributes.skinIndex.getComponent(i, j)); out.sw.push(g.attributes.skinWeight.getComponent(i, j)); } } return map.get(i); };
		for (let t = 0; t < idx.length; t += 3) if (ok[idx[t]] && ok[idx[t + 1]] && ok[idx[t + 2]]) out.idx.push(take(idx[t]), take(idx[t + 1]), take(idx[t + 2]));
		const o = new THREE.BufferGeometry(); o.setAttribute('position', new THREE.Float32BufferAttribute(out.pos, 3)); o.setAttribute('skinIndex', new THREE.Uint16BufferAttribute(out.si, 4)); o.setAttribute('skinWeight', new THREE.Float32BufferAttribute(out.sw, 4)); o.setIndex(out.idx); o.computeVertexNormals(); return add(o, mesh.skeleton, hex);
	}
	/** Something solid that moves with the head. pts: rows of points, all the same length. */
	function onHead(rows, hex) {
		const pos = rows.flat(), n = rows[0].length, idx = []; for (let r = 1; r < rows.length; r++) for (let i = 1; i < n; i++) { const [a, b, e, f] = [(r - 1) * n + i - 1, (r - 1) * n + i, r * n + i - 1, r * n + i]; if ([a, b, e, f].some((x) => !pos[x])) continue; idx.push(a, b, e, b, f, e); }
		const g = new THREE.BufferGeometry(), h = cabeca.skeleton.bones.findIndex((b) => /Head$/.test(b.name)); g.setAttribute('position', new THREE.Float32BufferAttribute(pos.flatMap((p) => p ?? [0, 0, 0]), 3)); g.setIndex(idx); g.setAttribute('skinIndex', new THREE.Uint16BufferAttribute(pos.flatMap(() => [h, 0, 0, 0]), 4)); g.setAttribute('skinWeight', new THREE.Float32BufferAttribute(pos.flatMap(() => [1, 0, 0, 0]), 4)); g.computeVertexNormals(); return add(g, cabeca.skeleton, hex);
	}

	// ---- the head, measured: x is where he looks, z his right ----
	const hp = cabeca.geometry.attributes.position, box = new THREE.Box3(), v = V(); for (let i = 0; i < hp.count; i++) { v.fromBufferAttribute(hp, i); if (v.y > at.Head.y + 0.03 / unit) box.expandByPoint(v); }
	const top = box.max.y, chin = box.min.y, tall = top - chin, cx = (box.min.x + box.max.x) / 2 - 0.006 / unit, rx = (box.max.x - box.min.x) / 2, rz = (box.max.z - box.min.z) / 2, y = (k) => chin + tall * k, ring = (n, f) => Array.from({ length: n + 1 }, (_, i) => f((i / n) * Math.PI * 2)); // angle 0 is the front
	let cover, above;
	if (STAFF) { // a wide brim, a little down in front, and a tall crown that bends back
		const Y = 0.72, brim = (r, drop) => ring(56, (a) => [cx + Math.cos(a) * rx * r * 1.02, y(Y) - (drop - 0.17 * Math.cos(a) * r + 0.16 * Math.sin(a) ** 2 * (r - 1)) * tall * 0.5, Math.sin(a) * rz * r * 1.06]), crown = (k) => { const r = 1.13 * (1 - k) ** 0.95 + 0.03, bend = k ** 2.2 * 0.62; return ring(56, (a) => [cx + Math.cos(a) * rx * r - bend * tall * 0.8, y(Y) + tall * (k * 1.62 - bend * 0.45) + Math.cos(a) * 0.085 * tall * (1 - k), Math.sin(a) * rz * r]); };
		cover = onHead([brim(2.2, 0.12), brim(1.9, 0.05), brim(1.55, 0.01), brim(1.13, 0), ...Array.from({ length: 22 }, (_, i) => crown(i / 21))]);
		above = [onHead([0.0, 2.2].map((h) => ring(40, (a) => [cx + Math.cos(a) * rx * 2.6, y(Y) + tall * h, Math.sin(a) * rz * 2.6])))];
	} else { // a dome with a brow band, open at the face, cheek plates, a guard over the nose
		const R = 1.17, wall = (k) => (k > 0.62 ? Math.sqrt(Math.max(0, 1 - ((k - 0.62) / 0.5) ** 2)) : 1 - (0.62 - k) * 0.1), open = (a, k) => Math.abs(((a + Math.PI) % (2 * Math.PI)) - Math.PI) < (k < 0.66 ? 0.86 - Math.max(0, 0.42 - k) * 0.7 : -1);
		cover = onHead(Array.from({ length: 40 }, (_, i) => { const k = -0.08 + (i / 39) * 1.2; return ring(72, (a) => (open(a, k) ? null : [cx + Math.cos(a) * rx * R * wall(k), y(k), Math.sin(a) * rz * R * wall(k)])); }));
		const nose = [0.74, 0.42].map((k, i) => [-1, 1].map((s) => [cx + rx * (R + 0.1), y(k), (s * (0.011 + i * 0.004)) / unit])); cover = [cover, onHead(nose), onHead([0.64, 0.74].map((k) => ring(72, (a) => [cx + Math.cos(a) * rx * (R + 0.04), y(k), Math.sin(a) * rz * (R + 0.04)])))];
		above = [onHead([0.62, 2].map((h) => ring(40, (a) => [cx + Math.cos(a) * rx * 2.4, y(h), Math.sin(a) * rz * 2.4]))), onHead([0.0, 0.7].map((h) => ring(40, (a) => [cx + Math.min(0.42, Math.cos(a) * 2.2) * rx, y(h), Math.sin(a) * rz * 2.2])))];
	}
	cover = [cover].flat();
	// ---- gloves and boots, out of the body: along a limb, 0 is where it starts and 1 where it ends ----
	const along = (p, a, b) => { const d = b.clone().sub(a); return p.clone().sub(a).dot(d) / d.lengthSq(); }, side = (p) => (p.z > 0 === at.RightHand.z > 0 ? 'Right' : 'Left'), arm = (p) => along(p, at[side(p) + 'ForeArm'], at[side(p) + 'Hand']), shin = (p) => along(p, at[side(p) + 'Leg'], at[side(p) + 'Foot']);
	const HANDS = ['LeftHand', 'RightHand'], fingers = (g, i) => { let w = 0; for (let j = 0; j < 4; j++) if (/Hand/.test(bnOf[g.attributes.skinIndex.getComponent(i, j)] ?? '')) w += g.attributes.skinWeight.getComponent(i, j); return w; };
	const CUFF = STAFF ? 0.86 : 0.45, gloves = [part(maos, () => true, () => (STAFF ? 0.003 : 0.008)), part(body, (p, i, g) => weights(g, i, ['LeftForeArm', 'RightForeArm']) + fingers(g, i) > 0.6 && arm(p) > CUFF, (p) => (STAFF ? 0.005 : 0.012 + Math.max(0, 1 - arm(p)) * 0.03))];
	const LEGS = ['LeftLeg', 'RightLeg', 'LeftFoot', 'RightFoot', 'LeftToeBase', 'RightToeBase'], KNEE = STAFF ? 0.12 : -0.12, lower = (from) => (p, i, g) => weights(g, i, LEGS) > 0.5 && shin(p) > from, boots = [part(body, lower(KNEE), (p) => (STAFF ? 0.008 : 0.014 + Math.max(0, 0.2 - shin(p)) * 0.05))];
	const legs = [part(body, lower(-0.05))], ARMS = ['LeftArm', 'RightArm', 'LeftForeArm', 'RightForeArm', ...HANDS], arms = [part(body, (p, i, g) => weights(g, i, ARMS) > 0.5), part(maos, () => true)];

	// ---- the staff: a pole of old wood whose top opens like a branch around a stone ----
	const stick = new THREE.Group(), wood = new THREE.MeshToonMaterial({ color: '#8a6748', gradientMap: P.ramp }), LONG = 1.62; {
		const pole = new THREE.CatmullRomCurve3([[0, 0, 0], [0.008, 0.4, 0], [-0.006, 0.8, 0], [0.004, 1.15, 0], [0, 1.36, 0]].map((p) => V(...p))), arc = (s) => new THREE.CatmullRomCurve3([[0, 1.34, 0], [0.055 * s, 1.42, 0], [0.075 * s, 1.5, 0], [0.05 * s, 1.58, 0], [0.012 * s, 1.62, 0]].map((p) => V(...p)));
		for (const [cv, r] of [[pole, 0.0145], [arc(1), 0.012], [arc(-1), 0.011]]) stick.add(new THREE.Mesh(new THREE.TubeGeometry(cv, 60, r, 12), wood)); const stone = new THREE.Mesh(new THREE.SphereGeometry(0.042, 24, 18), new THREE.MeshToonMaterial({ color: '#e0a040', gradientMap: P.ramp })); stone.position.y = 1.49; stick.add(stone); scene.add(stick); stick.visible = false;
	}
	const put = (n) => { const p = c.CHAVES[n], D = V(...p.rd).normalize(), H1 = P.HR, g = H1.h.localToWorld(H1.along.clone().multiplyScalar(H1.size * 0.93).addScaledVector(H1.palm, 0.027).multiplyScalar(1 / H1.h.getWorldScale(V()).x)); stick.quaternion.setFromUnitVectors(V(0, 1, 0), D); stick.position.copy(g).addScaledVector(D, p.rs - LONG); stick.updateMatrixWorld(true); return [stick.localToWorld(V(0, 0, 0)), stick.localToWorld(V(0, LONG, 0)), g]; };

	const seen = (list, more = [], ink = true) => { only(list, ink); for (const e of extras) e.visible = more.includes(e); stick.visible = more.includes(stick); }, px = (p) => { const s = p.clone().project(camera); return [Math.round(((s.x + 1) / 2) * W), Math.round(((1 - s.y) / 2) * H)]; };
	const far = async (name, list, more = []) => { seen(list, more); const was = more.map((m) => m.visible); await depthOf(name, [...list, ...more]); more.forEach((m, i) => (m.visible = was[i])); };
	/** As depth() in molde.js, for these pieces too. */
	const mats = new Map(), depthOf = async (name, list) => {
		seen(list.filter((m) => !extras.includes(m) && m !== stick), list, false); const back = []; for (const m of list) m.traverse((o) => { if (o.isMesh && o.visible && o !== line(m)) { back.push([o, o.material]); if (!mats.has(o)) mats.set(o, c.far(o.isSkinnedMesh, o.material.map, o.material.alphaTest)); o.material = mats.get(o); } });
		const space = renderer.outputColorSpace; renderer.outputColorSpace = THREE.LinearSRGBColorSpace; renderer.render(scene, camera); renderer.outputColorSpace = space; for (const [o, m] of back) o.material = m; await shot(name);
	};
	/** Clay without lines or cast shadows; what is in pink is not to be painted. */
	const clay = async (name, list, more, pink = []) => {
		sun.castShadow = false; seen([...list, ...pink], more); const was = [];
		for (const m of [body, maos, cabeca]) { was.push([m, m.material, line(m).visible]); if (pink.includes(m)) m.material = PINK; else if (m === body) m.material = CLAY; if (m === body || pink.includes(m)) line(m).visible = false; }
		renderer.render(scene, camera); for (const [m, a, l] of was) { m.material = a; line(m).visible = l; } sun.castShadow = true; await shot(name);
	};
	const points = {}, heads = {};
	for (const n of names) {
		stand(n, tunica); const ends = STAFF ? put(n) : null; points[n] = Object.fromEntries(['Head', 'LeftFoot', 'RightFoot', 'LeftToeBase', 'RightToeBase', 'LeftHand', 'RightHand'].map((k) => [k, px(bones[k].getWorldPosition(V()))]));
		if (ends) [points[n].Pe, points[n].Ponta, points[n].Punho] = ends.map(px); else points[n].Tip = px(bones.RightHand.getWorldPosition(V()).add(V(...c.CHAVES[n].rd).normalize().multiplyScalar(0.7)));
		bends[n] = [bend('Right', P.HR), bend('Left', P.HL)]; const held = STAFF ? [] : [sword, shield, ...(DENTRO.includes(n) ? [strap, handle] : [])];
		seen([body, maos, cabeca, ...held], STAFF ? [stick] : []); renderer.render(scene, camera); await shot(`${q}-inteiro-${n}.png`); seen([body, maos, cabeca, ...held], [...cover, ...gloves, ...boots, ...(STAFF ? [stick] : [])]); renderer.render(scene, camera); await shot(`${q}-vestido-${n}.png`); if (draft) continue;
		await clay(`${q}-argila-${n}.png`, [body, maos, cabeca], []); await clay(`${q}-pecas-${n}.png`, [maos], [...cover, gloves[1], ...boots], [body, cabeca]); // the hands with their fingers drawn: in clay a glove is a mitten
		for (const [k, list, more] of [['corpo', [body, maos, cabeca], []], ['maos', [maos], []], ['cabeca', [cabeca], []], ['elmo', [], cover], ['luvas', [], gloves], ['botas', [], boots], ['pernas', [], legs], ['bracos', [], arms], ['acima', [], above], ...(STAFF ? [['cajado', [], [stick]]] : [])]) await depthOf(`${q}-${k}-${n}-longe.png`, [...list, ...more]);
	}
	if (STAFF) { // the staff by itself, lying: one painting serves every pose
		seen([], [stick]); stick.quaternion.setFromUnitVectors(V(0, 1, 0), V(1, 0, 0)); stick.position.set(-LONG / 2, 1.2, 0); stick.updateMatrixWorld(true); renderer.setSize(2752, 1536, false); const cam = new THREE.OrthographicCamera(-0.9, 0.9, 0.5023, -0.5023, 0.1, 10); cam.position.set(0, 1.2, 4); cam.lookAt(0, 1.2, 0); renderer.setClearColor(0xeeece6, 1); renderer.render(scene, cam); await shot(`${q}-cajado-deitado.png`); renderer.setClearColor(0, 0);
	}
	await send(`molde-${q}.json`, JSON.stringify({ W, H, ...VISTA, chao: ((1 - V(0, 0, 0).project(camera).y) / 2) * H, near: NEAR, deep: DEEP, points, bends, poses: names, head: { unit, tall: tall * unit, rx: rx * unit, rz: rz * unit } }));
}
