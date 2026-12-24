// The wolf: its body, its poses, its movements. It faces the hero. Everything about it is said in its own space, in
// meters: x ahead of it, y up, z to its right. Angles in degrees; a positive pitch puts the front lower.
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js';
import { Corpo } from './poses.js';
import { THREE, V, Q, rad, scene, drawn, ink, toon } from './personagem.js';
const [gltf, paint, shut] = await Promise.all([new GLTFLoader().loadAsync('pecas/lobo.glb'), new THREE.TextureLoader().loadAsync('pecas/lobo.webp'), new THREE.TextureLoader().loadAsync('pecas/lobo-dor.webp')]); for (const t of [paint, shut]) { t.flipY = false; t.colorSpace = THREE.SRGBColorSpace; t.anisotropy = 8; }
export const TAMANHO = 1.62, root = new THREE.Group(), bones = {}; const body = gltf.scene; root.add(body); scene.add(root); body.traverse((o) => { if (o.isBone) bones[o.name] = o; });
let raw; body.traverse((o) => { if (o.isSkinnedMesh) raw = o; }); body.updateMatrixWorld(true);
// Small tufts get no line of their own; the legs and the face do.
{ const g = raw.geometry, n = g.attributes.position.count, z = new Float32Array(n).fill(0.55), p = g.attributes.position; for (let i = 0; i < n; i++) if (p.getX(i) > -0.36 && p.getX(i) < 0.33 && p.getY(i) > 0.3) z[i] = 1.6; g.setAttribute('inkZ', new THREE.BufferAttribute(z, 1)); }
export const pele = drawn(raw.geometry, new THREE.Skeleton(raw.skeleton.bones, raw.skeleton.boneInverses), paint); raw.removeFromParent(); root.add(pele, pele.userData.line); 
// Four fangs, big enough to be seen from the hero's side of the field. With the mouth shut they go in behind the lip.
const fangs = [];
const bone4 = (() => { const c = document.createElement('canvas'); c.width = c.height = 4; const g = c.getContext('2d'); g.fillStyle = '#fbf6ea'; g.fillRect(0, 0, 4, 4); const t = new THREE.CanvasTexture(c); t.colorSpace = THREE.SRGBColorSpace; return t; })(), CHAO = 0.3845;
for (const [b, x, y, z, len, lean] of [['Cabeca2', 0.4515, 0.0165, 0.159, 0.031, 0.1], ['Cabeca2', 0.4515, -0.0165, 0.159, 0.031, 0.1], ['Mandibula', 0.4435, 0.0135, 0.137, 0.024, 0.45], ['Mandibula', 0.4435, -0.0135, 0.137, 0.024, 0.45]]) {
	const up = b === 'Mandibula', geo = new THREE.ConeGeometry(0.0056, len, 7).translate(0, len / 2, 0), m = new THREE.Mesh(geo, toon(bone4)), l = new THREE.Mesh(geo, ink(bone4)), g = new THREE.Group(); g.add(m, l); const at = new THREE.Matrix4().compose(V(x, z + CHAO, -y), Q().setFromEuler(new THREE.Euler(0, 0, up ? -lean : Math.PI + lean)), V(1, 1, 1)); bones[b].matrixWorld.clone().invert().multiply(at).decompose(g.position, g.quaternion, g.scale); bones[b].add(g); fangs.push(g);
}
body.scale.multiplyScalar(TAMANHO); root.updateMatrixWorld(true);
export const linhas = (on) => (pele.userData.line.visible = on), malhas = () => [pele];
const LEGS = [['fe', 'FrenteE', -1], ['fd', 'FrenteD', -1], ['te', 'TrasE', 1], ['td', 'TrasD', 1]], clamp = THREE.MathUtils.clamp, W = (o, v = V()) => o.getWorldPosition(v);

class Fera extends Corpo {
	constructor() { super(root, bones); this.hip = this.at.TrasE0.clone().lerp(this.at.TrasD0, 0.5); }
	put(P) {
		this.rested(); this.base = this.root.getWorldQuaternion(Q()); const eul = (y, p, r = 0) => Q().setFromEuler(new THREE.Euler(r * rad, y * rad, -p * rad, 'YZX')), RH = eul(...P.hr), RC = eul(...P.c), RN = eul(...P.n), RK = eul(...P.k), H = this.b.Raiz;
		H.position.copy(H.parent.worldToLocal(this.root.localToWorld(this.at.Raiz.clone().sub(this.hip).applyQuaternion(RH).add(this.hip).add(V(...P.hp))))); this.set('Raiz', RH);
		this.set('Coluna0', RH.clone().slerp(RC, 0.3)); this.set('Coluna1', RH.clone().slerp(RC, 0.7)); this.set('Coluna2', RC); this.set('Coluna3', RC.clone().slerp(RN, 0.35)); this.set('Cabeca0', RC.clone().slerp(RN, 0.7)); this.set('Cabeca1', RN.clone().slerp(RK, 0.35)); this.set('Cabeca2', RK); this.set('Cabeca3', RK);
		for (const [s, k] of [['E', -1], ['D', 1]]) this.set(`Orelha${s}`, RK.clone().multiply(eul(k * P.o * 0.35, -P.o, k * P.o * 0.25)));      // back, and a little to the side
		this.set('Mandibula', RK.clone().multiply(Q().setFromAxisAngle(V(0, 0, 1), -P.j * rad)));
		for (let i = 0; i < 6; i++) this.set(`Rabo${i}`, RH.clone().multiply(eul(P.r[1] * (0.4 + i * 0.35), P.r[0] + P.r[2] * i))); // [raised, to the side, curled]
		for (const [k, n, way] of LEGS) this.paw(n, P[k], P.go, way);
	}
	/** One leg: three joints that reach for where the paw is. F says how far the paw is from where it stands at rest, and
	    how stretched the leg is, from 0 to 1: a paw in the air folds, unless it is thrown forward or left behind. */
	paw(n, F, go, way) {
		const at = this.at, T = at[n + 3].clone().addScaledVector(this.along, F[0] - go).add(V(0, F[1], F[2])), loose = F[3] ?? 0, fold = clamp(F[1] * 210, 0, 62) * (way < 0 ? 1 : 0.55) * (1 - loose) + loose * (way < 0 ? -8 : 24), Rm = Q().setFromAxisAngle(V(0, 0, 1), -fold * rad), wrist = T.clone().add(at[n + 2].clone().sub(at[n + 3]).applyQuaternion(Rm)), A = this.where(n + 0), l1 = at[n + 1].distanceTo(at[n + 0]), l2 = at[n + 2].distanceTo(at[n + 1]), pole = V(way, 0, 0), k = this.circle(A, wrist, l1, l2, pole), mid = k.at(k.side); (this.short ??= {})[n] = Math.max(0, wrist.distanceTo(k.end));
		this.set(n + 0, this.turn(at[n + 1].clone().sub(at[n + 0]), pole, mid.clone().sub(A), k.side)); this.set(n + 1, this.turn(at[n + 2].clone().sub(at[n + 1]), pole, k.end.clone().sub(mid), k.side)); this.set(n + 2, Rm); this.set(n + 3, Q().setFromAxisAngle(V(0, 0, 1), -(fold * 0.7 + loose * (way < 0 ? -6 : 30)) * rad));
	}
}
export const fera = new Fera();

// ---- its poses ----
// o ears laid back · olho 1 with its eyes shut
// go how far it has gone · hp hips (place) · hr hips, c chest, n neck, k head (turn, pitch, roll) · j jaw, 0 as painted, -24 shut
// r tail (raised, to the side, curled) · fe fd te td left and right, front and back paws: how far from rest (x y z)
export const GUARDA = { go: 0, hp: [-0.01, -0.075, 0], hr: [0, -4, 0], c: [2, 8, 0], n: [9, 36, 0], k: [22, 10, 3], j: -15, r: [8, 0, 2], fe: [0.05, 0, -0.03], fd: [-0.06, 0, 0.03], te: [-0.07, 0, -0.03], td: [0.05, 0, 0.03], o: 24, olho: 0 };
const M = {
	atacar: [
		// It gathers itself: down on its back legs, the head low.
		{ t: 0.24, e: 'out', hp: [-0.15, -0.2, 0], hr: [0, -4, 0], c: [0, 6, 0], n: [2, 26, 0], k: [8, 2, 0], j: -14, r: [18, 0, 3], o: 40 },
		{ t: 0.31, e: 'io', hp: [-0.17, -0.22, 0], c: [0, 4, 0], r: [24, 0, 3] },
		// The leap: all of it stretched, the mouth as far open as it goes.
		{ t: 0.43, e: 'in', go: 0.55, hp: [0.0, 0.12, 0], hr: [0, -15, 0], c: [0, -9, 0], n: [2, 20, 0], k: [9, -8, -4], j: 24, r: [58, 0, -5], o: 52, fe: [1.08, 0.62, -0.06, 1], fd: [0.86, 0.36, 0.07, 1], te: [0.22, 0.2, -0.03, 1], td: [0.3, 0.26, 0.03, 0.8] },
		// The bite, still in the air, and it lands on it.
		{ t: 0.5, e: 'out', go: 0.78, hp: [0.04, 0.045, 0], hr: [0, -4, 0], c: [0, 3, 0], n: [2, 20, 0], k: [8, -10, -4], j: 26, r: [46, 0, -4], fe: [1.04, 0.16, -0.06, 0.6], fd: [0.9, 0.06, 0.06, 0.4], te: [0.44, 0.18, -0.03, 0.4], td: [0.52, 0.16, 0.03, 0.3] },
		{ t: 0.55, e: 'in', go: 0.83, hp: [0.03, -0.03, 0], n: [-2, 27, 0], k: [-2, 6, -4], j: -22, fe: [1.0, 0.03, -0.05, 0.2], fd: [0.9, 0, 0.05], te: [0.58, 0.12, -0.04, 0.1], td: [0.66, 0.1, 0.04] }, // the jaws shut as it arrives
		{ t: 0.63, e: 'io', go: 0.84, hp: [0.0, -0.12, 0], hr: [0, 2, 0], c: [0, 12, 0], n: [-14, 26, 0], k: [-24, 14, -12], j: -26, r: [30, 6, 0], o: 40, fe: [0.98, 0, -0.06], fd: [0.86, 0, 0.06], te: [0.7, 0, -0.04], td: [0.8, 0, 0.04] },
		// It shakes what it has got.
		{ t: 0.72, e: 'io', n: [10, 26, 0], k: [20, 14, 14], r: [30, -8, 0] },
		{ t: 0.84, e: 'io', n: [-10, 24, 0], k: [-20, 12, -10], j: -10, r: [26, 6, 0] },
		// And jumps back.
		{ t: 1.02, e: 'io', go: 0.42, hp: [-0.03, 0.03, 0], hr: [0, 6, 0], c: [0, 0, 0], n: [-3, 14, 0], k: [-6, 4, 0], j: -8, r: [20, 0, 1], o: 24, fe: [0.44, 0.13, -0.04], fd: [0.36, 0.09, 0.04], te: [0.3, 0.1, -0.03], td: [0.36, 0.12, 0.03] },
		{ t: 1.18, e: 'out', go: 0.03, hp: [-0.05, -0.13, 0], hr: [0, -5, 0], c: [0, 7, 0], n: [-3, 25, 0], k: [-6, 5, 0], j: -20, r: [10, 0, 2], fe: [0.05, 0, -0.03], fd: [-0.06, 0, 0.03], te: [-0.07, 0, -0.03], td: [0.05, 0, 0.03] },
		{ t: 1.5, e: 'io', back: 1 }],
	apanhar: [
		// The head goes with the blow, a front paw comes off the ground.
		{ t: 0.08, e: 'out', go: -0.07, hp: [-0.06, -0.07, 0.02], hr: [4, -5, -3], c: [12, 2, -10], n: [20, 30, 0], k: [32, 26, -20], j: -4, r: [-20, 8, 7], o: 66, olho: 1, fd: [0.04, 0.12, 0.05] },
		{ t: 0.22, e: 'io', go: -0.18, hp: [-0.12, -0.17, 0.04], hr: [6, -9, -4], c: [14, 7, -9], n: [22, 38, 0], k: [34, 32, -18], j: -10, fd: [-0.12, 0.1, 0.08], te: [-0.27, 0, -0.05] },
		{ t: 0.4, e: 'io', go: -0.2, hp: [-0.06, -0.15, 0.02], hr: [2, -2, -1], c: [6, 9, -3], n: [16, 34, 0], k: [22, 24, -8], j: -22, r: [-14, 2, 5], o: 44, olho: 0, fd: [-0.24, 0, 0.05], td: [-0.14, 0, 0.05] },
		{ t: 0.62, e: 'io', go: -0.1, hp: [-0.03, -0.09, 0], n: [2, 27, 0], k: [0, 10, 0], o: 26, fe: [0.05, 0, -0.03], te: [-0.07, 0, -0.03] },
		{ t: 0.95, e: 'io', back: 1 }],
	uivar: [
		{ t: 0.35, e: 'io', hp: [-0.03, -0.07, 0], hr: [0, -4, 0], c: [0, 1, 0], n: [-3, 16, 0], k: [-5, 20, 0], j: -26, r: [0, 0, 3] },
		{ t: 0.95, e: 'io', hp: [-0.05, -0.095, 0], hr: [0, -5, 0], c: [0, -7, 0], n: [-2, -40, 0], k: [-3, -56, 0], j: -12, r: [-8, 0, 4], o: 48, olho: 1 },
		{ t: 1.25, e: 'io', c: [0, -8, 0], n: [-2, -45, 0], k: [-3, -61, 0], j: -5 },
		{ t: 1.9, e: 'io', c: [0, -7.5, 0], n: [-2, -43, 0], k: [-3, -58, 0], j: -9 },
		{ t: 2.6, e: 'io', back: 1 }]
};
const E = { out: (k) => 1 - (1 - k) ** 2.3, in: (k) => k ** 1.7, io: (k) => k * k * (3 - 2 * k) }, KEYS = Object.keys(GUARDA), mix = (a, b, k) => (Array.isArray(a) || Array.isArray(b) ? [0, 1, 2, 3].slice(0, Math.max(a.length, b.length)).map((i) => (a[i] ?? 0) + ((b[i] ?? 0) - (a[i] ?? 0)) * k) : a + (b - a) * k);
for (const m of Object.values(M)) { let last = { ...GUARDA, t: 0 }; m.unshift(last); for (let i = 1; i < m.length; i++) { const s = m[i]; for (const k of KEYS) if (s.back) s[k] = GUARDA[k]; else if (!(k in s)) s[k] = last[k]; last = s; } }
export const DURA = Object.fromEntries(Object.entries(M).map(([k, m]) => [k, m.at(-1).t]));
export function pose(name, t) {
	const m = M[name]; if (!m) return { ...GUARDA }; let i = 1; while (i < m.length - 1 && t > m[i].t) i++; const a = m[i - 1], b = m[i], x = clamp((t - a.t) / (b.t - a.t), 0, 1), k = E[b.e](x), P = {};
	for (const n of KEYS) if (n.length !== 2 || !/^[ft][ed]$/.test(n)) P[n] = n === 'olho' ? (x > 0.75 || !b[n] ? b : a)[n] : mix(a[n], b[n], k); else {
		// A paw on the ground either stays there or takes a step: up, across, down.
		const down = !a[n][1] && !b[n][1], up = !a[n][1] && b[n][1], far = Math.hypot(b[n][0] - a[n][0], b[n][2] - a[n][2]); if (!down || far < 0.004) { P[n] = mix(a[n], b[n], k); if (far > 0.004 && (up || !b[n][1])) { const s = up ? k * k : 1 - (1 - k) ** 2, y = P[n][1]; P[n] = mix(a[n], b[n], s); P[n][1] = y; } continue; } // it leaves the ground before it goes, and arrives before it comes down
		 const s = E.io(clamp((x - 0.14) / 0.72, 0, 1)); P[n] = mix(a[n], b[n], s); P[n][1] = Math.min(0.12, 0.03 + far * 0.2) * Math.sin(Math.PI * x) ** 0.7;
	}
	return P;
}
/** On guard: it breathes, looks from one side to the other, and the tail never stops. */
function alive(P, t) {
	const b = Math.sin(t * 2.4), c = Math.sin(t * 2.4 - 0.9), w = Math.sin(t * 1.85 + 0.5), s = Math.sin(t * 3.7); return { ...P, hp: [P.hp[0] + w * 0.012, P.hp[1] + b * 0.008, P.hp[2] + w * 0.012], c: [P.c[0] + w * 1.5, P.c[1] - b * 1.6, P.c[2]], n: [P.n[0] + w * 5, P.n[1] + c * 2.6, 0], k: [P.k[0] + w * 7, P.k[1] + c * 2, w * 3], j: P.j + Math.max(0, c) * 4, r: [P.r[0] + c * 4, s * 7, P.r[2] + c] };
}

// ---- movement ----
const clip = gltf.animations[0], TRACKS = clip.tracks.filter((t) => !/scale$/.test(t.name)).map((t) => { const [n, prop] = t.name.split('.'); return { o: bones[n], prop, at: t.createInterpolant() }; }).filter((t) => t.o), sample = (q) => { for (const t of TRACKS) t.o[t.prop].fromArray(t.at.evaluate(clamp(q, 0, clip.duration))); };
const soles = Object.fromEntries(LEGS.map(([k]) => [k, []])); { fera.rested(); root.updateMatrixWorld(true); const g = pele.geometry, v = V(), si = g.attributes.skinIndex, sw = g.attributes.skinWeight, names = pele.skeleton.bones.map((b) => b.name); for (let i = 0; i < g.attributes.position.count; i++) { if (pele.getVertexPosition(i, v).applyMatrix4(pele.matrixWorld).y > 0.022) continue; let best = 0; for (let j = 1; j < 4; j++) if (sw.getComponent(i, j) > sw.getComponent(i, best)) best = j; const n = names[si.getComponent(i, best)], l = LEGS.find(([, p]) => n.startsWith(p)); if (l) soles[l[0]].push(i); } }
export { soles };
const lowest = (k) => { let low = 9; const v = V(); for (const i of soles[k]) low = Math.min(low, pele.getVertexPosition(i, v).applyMatrix4(pele.matrixWorld).y); return low; };
const walk = (() => {
	const dt = 1 / 30, N = Math.floor(clip.duration / dt), keys = LEGS.flatMap(([, n]) => [n + 0, n + 1, n + 2]), S = []; for (let i = 0; i < N; i++) { sample(i * dt); S.push(keys.map((k) => bones[k].quaternion.clone())); }
	const far = (i, j) => keys.reduce((s, _, k) => s + S[i][k].angleTo(S[j][k]), 0); let best = [9e9, 0, N - 1]; for (let i = 3; i < N - 24; i++) for (let j = i + 22; j < N - 2; j++) { const d = far(i, j) + far(i + 1, j + 1); if (d < best[0]) best = [d, i, j]; } return { from: best[1] * dt, long: (best[2] - best[1]) * dt, erro: best[0] };
})();
export { walk };
export const MOVIMENTOS = { guarda: 3.4, atacar: DURA.atacar, apanhar: DURA.apanhar, uivar: DURA.uivar, andar: walk.long }, LUGAR = V(2.08, 0, 0), ABERTO = 17; // it stands a little open to whoever watches, and goes straight for the hero all the same
/** Puts it at a moment of a movement, seen from any side. */
export function ponha(name, t, turn = 0, still = false) {
	const a = turn * rad + Math.PI, along = V(Math.cos(ABERTO * rad), 0, Math.sin(ABERTO * rad)); fera.along = along; root.rotation.set(0, a + ABERTO * rad, 0); root.position.copy(LUGAR); let P = GUARDA; fera.rested();
	if (name === 'andar') {
		const x = ((t % walk.long) + walk.long) % walk.long, melt = 0.16; sample(walk.from + x); if (x > walk.long - melt) { const now = {}; for (const b in bones) now[b] = [bones[b].quaternion.clone(), bones[b].position.clone()]; sample(walk.from + x - walk.long); const k = (x - walk.long + melt) / melt, s = k * k * (3 - 2 * k); for (const b in bones) { bones[b].quaternion.slerpQuaternions(now[b][0], bones[b].quaternion, s); bones[b].position.lerpVectors(now[b][1], bones[b].position, s); } }
		root.updateMatrixWorld(true); fera.base = root.getWorldQuaternion(Q()); const K = fera.turned('Cabeca2'), w = (x / walk.long) * Math.PI * 2; fera.set('Mandibula', K.multiply(Q().setFromAxisAngle(V(0, 0, 1), 16 * rad))); for (let i = 0; i < 6; i++) { const o = bones[`Rabo${i}`]; o.quaternion.multiply(Q().setFromAxisAngle(V(0, 0, 1).applyQuaternion(Q()), Math.sin(w - i * 0.5) * 0.05)); }
		root.updateMatrixWorld(true); root.position.y = -Math.min(...LEGS.map(([k]) => lowest(k))) - 0.009; // fur gives a little under its weight
	} else { P = pose(name, t); if (name === 'guarda' && !still) P = alive(P, t); if (name === 'uivar') P = { ...P, k: [P.k[0], P.k[1] + (P.k[1] < -40 ? Math.sin(t * 31) * 0.7 : 0), P.k[2]] }; root.position.add(V(P.go * Math.cos(a), 0, -P.go * Math.sin(a))); fera.put(P); }
	pele.material.map = P.olho ? shut : paint; for (const g of fangs) g.scale.y = clamp(((name === 'andar' ? -16 : P.j) + 27) / 34, 0.3, 1); root.updateMatrixWorld(true); under.forEach((m, i) => { const p = W(bones[LEGS[i][1] + 3]), up = Math.max(0, p.y - fera.at[LEGS[i][1] + 3].y - 0.004); m.position.set(p.x, 0.0032 + i * 0.0004, p.z); m.rotation.y = root.rotation.y; m.material.opacity = Math.max(0, 1 - up / 0.09); }); return P;
}
const under = LEGS.map(() => { const c = document.createElement('canvas'); c.width = c.height = 64; const g = c.getContext('2d'), d = g.createRadialGradient(32, 32, 4, 32, 32, 31); d.addColorStop(0, 'rgba(40,26,16,.7)'); d.addColorStop(0.55, 'rgba(40,26,16,.38)'); d.addColorStop(1, 'rgba(40,26,16,0)'); g.fillStyle = d; g.fillRect(0, 0, 64, 64); const m = new THREE.Mesh(new THREE.PlaneGeometry(0.27, 0.17), new THREE.MeshBasicMaterial({ map: new THREE.CanvasTexture(c), transparent: true, depthWrite: false })); m.rotation.order = 'YXZ'; m.rotation.x = -Math.PI / 2; root.parent.add(m); return m; });
/** Hides or shows it, with what it leaves on the ground. */
export function mostra(on) { root.visible = on; for (const m of under) m.visible = on; }
export { LEGS, body };
