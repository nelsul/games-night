// Bento's poses, in his own space: x toward the enemy, y up, z toward us (his right side). Meters, degrees.
// hp hips (place) · hr hips (turn y, pitch p, roll r) · c chest over the hips · k head (its own turn, from the front)
// ln, rn left and right wrist (place) · ld, rd what they hold: the shield's face, the blade's direction
// lf, rf feet on the ground (x z turn), which stay there while the body moves over them · lh, rh heel's angle
// ed where the edge of the blade looks: found by itself, and in a blow (cut) it's where the blade goes
// chapa the flat of the blade turned to whoever watches
// go how far the body has gone · e how the mark is reached · lag how late the blade comes after the hand · face 0 calm, 1 set, 2 shout, 3 pain, 4 smile · trail the blade leaves one
// A mark keeps whatever it doesn't say from the mark before. A foot that changes place takes a step to get there.
import * as THREE from 'three';
const V = (a) => new THREE.Vector3(...a), Q = () => new THREE.Quaternion(), rad = Math.PI / 180, clamp = THREE.MathUtils.clamp;
export const GUARDA = { hp: [-0.02, -0.095, 0], hr: [-34, 4, 0], c: [-14, 5, 0], k: [-44, 4, 0], rn: [0.0, 0.93, 0.35], rd: [0.84, 0.5, 0.2], ln: [0.41, 1.13, -0.05], ld: [0.72, 0.05, 0.69], lf: [0.3, -0.13, -20], rf: [-0.33, 0.09, -62], lh: 0, rh: 0, re: 0, le: 0, go: 0, face: 1, trail: 0 };
const M = {
	atacar: [
		// Weight on the back leg, the chest turned away, the hand behind the ear: he gathers it.
		{ t: 0.1, e: 'io', hp: [-0.08, -0.115, 0.015], hr: [-44, 2, 1], c: [-24, -3, 0], k: [-40, 5, 0], rn: [-0.28, 1.12, 0.38], rd: [0.1, 0.98, 0.12], ln: [0.42, 1.15, -0.02], ld: [0.8, 0.05, 0.6] },
		{ t: 0.21, e: 'out', hp: [-0.14, -0.13, 0.03], hr: [-52, 1, 3], c: [-28, -8, 0], k: [-36, 5, 0], rn: [-0.3, 1.49, 0.31], rd: [-0.55, 0.81, -0.18], ln: [0.42, 1.17, 0.0], ld: [0.86, 0.05, 0.5] },
		{ t: 0.3, e: 'io', hp: [-0.16, -0.14, 0.03], c: [-32, -11, 0], rn: [-0.32, 1.52, 0.3], rd: [-0.76, 0.6, -0.22], face: 2, trail: 1, cut: 0.045 },
		// It lands with the arm long and the blade coming level, and bites for an instant.
		{ t: 0.42, e: 'in', lag: 1.35, cut: -0.02, go: 0.23, hp: [0.05, -0.18, 0], hr: [-14, 12, -2], c: [16, 13, 0], k: [-32, -3, 0], rn: [0.6, 1.06, 0.13], rd: [0.92, 0.32, -0.2], ln: [0.2, 1.1, -0.43], ld: [0.8, 0.05, -0.6], lf: [0.62, -0.12, -8], rh: 34 },
		{ t: 0.5, e: 'out', cut: 0.05, go: 0.235, hp: [0.06, -0.195, 0], c: [18, 15, 0], rn: [0.59, 0.99, 0.09], rd: [0.96, 0.1, -0.25] },
		// And goes on, down and across, with the weight still over the front leg.
		{ t: 0.63, e: 'io', cut: -0.05, go: 0.24, hp: [0.06, -0.225, -0.01], hr: [-8, 17, -4], c: [22, 21, 0], k: [-34, -8, 0], rn: [0.49, 0.8, 0.01], rd: [0.79, -0.4, -0.46], trail: 0 },
		{ t: 0.86, e: 'io', cut: 0, hp: [0.05, -0.22, -0.01], c: [21, 20, 0], rn: [0.48, 0.81, 0.02], face: 1 },
		// The weight goes back first, over the leg that stayed; only then the front foot comes. The sword comes back on his right before the shield closes.
		{ t: 1.02, e: 'io', go: 0.13, hp: [-0.09, -0.19, 0], hr: [-20, 7, 0], c: [6, 6, 0], k: [-38, 2, 0], rn: [0.26, 0.84, 0.24], rd: [0.9, 0.05, 0.02], ln: [0.33, 1.06, -0.34], rh: 12 },
		{ t: 1.24, e: 'io', go: 0.05, hp: [-0.05, -0.14, 0], hr: [-28, 6, 0], c: [-8, 6, 0], k: [-40, 0, 0], rn: [0.08, 0.9, 0.4], rd: [0.9, 0.3, 0.24], ln: [0.38, 1.1, -0.2], ld: [0.86, 0.05, 0.3], lf: [0.3, -0.13, -20], rh: 4 },
		{ t: 1.52, e: 'io', back: 1 }],
	defender: [
		// Behind the board: down, chin in, the rim at his mouth, the shield between him and everybody.
		{ t: 0.15, e: 'out', hp: [-0.05, -0.23, 0.02], hr: [-28, 16, 0], c: [-4, 16, 0], k: [-32, 2, 0], ln: [0.34, 0.985, 0.17], ld: [0.79, 0.12, 0.6], rn: [-0.2, 0.86, 0.44], rd: [0.78, 0.5, 0.36], chapa: 1, rf: [-0.46, 0.12, -62] },
		{ t: 0.38, e: 'io', hp: [-0.04, -0.24, 0.02] },
		// The blow: the shield is driven into him and it goes down the back leg.
		{ t: 0.44, e: 'out', go: -0.06, hp: [-0.13, -0.28, 0.03], hr: [-30, 14, 2], c: [-6, 14, 3], k: [-38, 6, 4], ln: [0.27, 0.94, 0.16], ld: [0.76, 0.2, 0.62], rn: [-0.34, 0.88, 0.42], face: 3 },
		{ t: 0.62, e: 'io', hp: [-0.12, -0.285, 0.03], ln: [0.28, 0.94, 0.16] },
		// He pushes back.
		{ t: 0.86, e: 'out', go: 0, hp: [0.02, -0.2, 0], hr: [-26, 15, 0], c: [-4, 14, 0], k: [-28, 0, 0], ln: [0.43, 1.03, 0.14], ld: [0.78, 0.08, 0.6], rn: [-0.2, 0.94, 0.4], face: 1 },
		{ t: 1.05, e: 'io' },
		{ t: 1.4, e: 'io', back: 1 }],
	apanhar: [
		// Head and shoulders thrown back, the shield knocked up and open, the point down.
		{ t: 0.08, e: 'out', go: -0.05, hp: [-0.1, -0.1, 0.03], hr: [-22, -11, 6], c: [8, -20, 6], k: [-44, -26, 14], rn: [-0.18, 0.95, 0.44], rd: [0.66, -0.36, 0.5], ln: [0.1, 1.27, -0.42], ld: [0.68, 0.42, -0.58], face: 3 },
		// He has to take a step back not to fall, and the other foot follows.
		{ t: 0.27, e: 'io', go: -0.12, hp: [-0.18, -0.15, 0.03], hr: [-26, -8, 6], c: [4, -13, 6], k: [-40, -14, 12], rn: [-0.24, 0.93, 0.44], ln: [0.02, 1.2, -0.4], rf: [-0.64, 0.14, -66] },
		{ t: 0.5, e: 'io', go: -0.14, hp: [-0.16, -0.21, 0.02], hr: [-28, 10, 3], c: [0, 13, 3], k: [-36, 12, 6], rn: [-0.18, 0.86, 0.4], rd: [0.82, -0.05, 0.38], ln: [0.16, 1.08, -0.3], ld: [0.88, 0.1, -0.25], lf: [0.13, -0.12, -24] },
		{ t: 0.82, e: 'io', go: -0.05, hp: [-0.08, -0.13, 0], hr: [-32, 6, 1], c: [-10, 7, 1], k: [-42, 6, 2], rn: [-0.05, 0.91, 0.38], rd: [0.86, 0.3, 0.26], ln: [0.32, 1.1, -0.12], ld: [0.8, 0.05, 0.45], lf: [0.3, -0.13, -20], face: 1 },
		{ t: 1.12, e: 'io', back: 1 }],
	vencer: [
		{ t: 0.22, e: 'io', hp: [0.04, -0.1, -0.02], hr: [-44, 5, 0], c: [-8, 5, 0], k: [-54, 6, 0], rn: [-0.14, 1.0, 0.42], rd: [0.24, 0.95, 0.18], ln: [0.36, 1.03, -0.08], rf: [-0.19, 0.08, -72], face: 1 },
		// The arm all the way up, the weight on the back leg.
		{ t: 0.48, e: 'out', hp: [-0.05, -0.03, 0.02], hr: [-58, -4, 4], c: [-10, -12, -7], k: [-66, -10, 0], rn: [-0.38, 1.8, 0.24], rd: [-0.62, 0.78, 0.06], chapa: 1, ln: [0.36, 0.99, 0.0], ld: [0.74, -0.16, 0.65], lf: [0.22, -0.08, -40], face: 4 },
		{ t: 0.72, e: 'io', hp: [-0.05, -0.045, 0.02], c: [-10, -9, -7], rn: [-0.42, 1.71, 0.26], rd: [-0.72, 0.69, 0.06], chapa: 1 },
		{ t: 0.95, e: 'out', hp: [-0.05, -0.022, 0.02], c: [-10, -14, -7], k: [-66, -13, 0], rn: [-0.37, 1.83, 0.24], rd: [-0.58, 0.81, 0.06], chapa: 1 },
		{ t: 1.7, e: 'io', hp: [-0.045, -0.03, 0.02], c: [-10, -11, -6], k: [-66, -9, 0], rn: [-0.38, 1.8, 0.24], rd: [-0.63, 0.77, 0.06], chapa: 1 },
		{ t: 1.82, e: 'io', hp: [-0.06, -0.05, 0.01], hr: [-52, 0, 2], c: [-11, -4, -3], k: [-60, -4, 0], rn: [-0.24, 1.36, 0.38], rd: [0.1, 0.98, 0.16], chapa: 0 },
		{ t: 1.97, e: 'io', hp: [-0.07, -0.08, 0], hr: [-44, 3, 0], c: [-12, 3, 0], k: [-52, 2, 0], rn: [-0.1, 1.05, 0.42], rd: [0.55, 0.8, 0.2], ln: [0.38, 1.08, -0.05], ld: [0.74, 0, 0.67], rf: [-0.33, 0.09, -62], face: 0 },
		{ t: 2.25, e: 'io', back: 1 }]
};
/** Walking, the legs come from the clip and the arms carry what they carry: the shield at his side, the blade low. */
export const CARREGA = { rn: [0.03, 0.86, 0.35], rd: [0.84, -0.4, 0.14], ln: [0.27, 1.02, -0.22], ld: [0.86, 0.05, 0.3], re: 0, le: 0 };
export const MARCAS = M;
const E = { out: (k) => 1 - (1 - k) ** 2.3, in: (k) => k ** 1.8, io: (k) => k * k * (3 - 2 * k) }, KEYS = Object.keys(GUARDA), ARM = ['rn', 'ln', 'rd', 'ld', 'ed'];
for (const m of Object.values(M)) { let last = { ...GUARDA, t: 0 }; m.unshift(last); for (let i = 1; i < m.length; i++) { const s = m[i]; for (const k of KEYS) if (s.back) s[k] = GUARDA[k]; else if (!(k in s)) s[k] = last[k]; last = s; } }
export const DURA = Object.fromEntries(Object.entries(M).map(([k, m]) => [k, m.at(-1).t]));
const mix = (a, b, k) => (Array.isArray(a) ? a.map((x, i) => x + (b[i] - x) * k) : a + (b - a) * k), turnY = ([x, y, z], a) => { const s = Math.sin(a * rad), c = Math.cos(a * rad); return [x * c + z * s, y, -x * s + z * c]; };
/** Where the tip of the blade is going at a moment, across the blade: in a blow the edge looks there. */
export function corte(name, t) {
	const tip = (u) => { const n = pose(name, u); return V(n.rn).addScaledVector(V(n.rd).normalize(), 0.71).add(V([n.go, 0, 0])); }, v = tip(t + 0.008).sub(tip(t - 0.008)), D = V(pose(name, t).rd).normalize(); return v.addScaledVector(D, -v.dot(D)).normalize().toArray();
}
/** The pose of a movement at a moment. */
export function pose(name, t) {
	const m = M[name]; if (!m) return { ...GUARDA, lu: 0, ru: 0 };
	let i = 1; while (i < m.length - 1 && t > m[i].t) i++; const a = m[i - 1], b = m[i], x = clamp((t - a.t) / (b.t - a.t), 0, 1), k = E[b.e](x), P = {};
	for (const n of KEYS) if (n === 'face' || n === 'trail') P[n] = (x >= 1 ? b : t > b.t - 0.04 && n === 'face' ? b : a)[n]; else if (!ARM.includes(n) && n !== 'lf' && n !== 'rf') P[n] = mix(a[n], b[n], k);
	// The hands go around the body with the chest, not through it in a straight line.
	const ya = a.hr[0] + a.c[0], yb = b.hr[0] + b.c[0], y = P.hr[0] + P.c[0]; for (const n of ARM) { if (!a[n] || !b[n]) continue; const at = n[1] === 'n', from = (s, yaw) => turnY(at ? s[n].map((q, j) => q - s.hp[j]) : s[n], -yaw); let v = turnY(mix(from(a, ya), from(b, yb), n[1] === 'd' && n !== 'ld' && b.lag ? E[b.e](x) ** b.lag : k), y); if (at) v = v.map((q, j) => q + P.hp[j]); P[n] = v; }
	// A foot is on the ground or on its way: it goes up, across, and down.
	for (const [f, u] of [['lf', 'lu'], ['rf', 'ru']]) { const d = Math.hypot(b[f][0] - a[f][0], b[f][1] - a[f][1]); if (d < 0.004) { P[f] = mix(a[f], b[f], k); P[u] = 0; } else { P[f] = mix(a[f], b[f], E.io(clamp((x - 0.16) / 0.7, 0, 1))); P[u] = Math.min(0.11, 0.05 + d * 0.13) * Math.sin(Math.PI * clamp(x, 0, 1)) ** 0.7; } }
	return P;
}

/** Puts a body in a pose. The bones' own axes don't matter: everything is said as a turn from the rest pose. */
export class Corpo {
	constructor(root, bones, HR, HL) {
		root.rotation.set(0, 0, 0); root.position.set(0, 0, 0); root.updateMatrixWorld(true); Object.assign(this, { root, b: bones, rest: {}, at: {}, grip: { R: HR, L: HL } });
		for (const k in bones) { this.rest[k] = bones[k].getWorldQuaternion(Q()); this.at[k] = bones[k].getWorldPosition(new THREE.Vector3()); }
		this.local = Object.fromEntries(Object.entries(bones).map(([k, o]) => [k, [o.position.clone(), o.quaternion.clone()]]));
	}
	rested() { for (const k in this.local) { this.b[k].position.copy(this.local[k][0]); this.b[k].quaternion.copy(this.local[k][1]); } }
	/** Turns a bone by R from its rest, whatever its parents did. */
	set(k, R) { const o = this.b[k]; o.parent.updateWorldMatrix(true, false); o.quaternion.copy(o.parent.getWorldQuaternion(Q()).invert().multiply(this.base).multiply(R).multiply(this.rest[k])); o.updateWorldMatrix(false, false); }
	turned(k) { return this.base.clone().invert().multiply(this.b[k].getWorldQuaternion(Q())).multiply(this.rest[k].clone().invert()); }
	where(k) { this.b[k].updateWorldMatrix(true, false); return this.root.worldToLocal(this.b[k].getWorldPosition(new THREE.Vector3())); }
	put(P) {
		this.rested(); this.base = this.root.getWorldQuaternion(Q()); const eul = (y, p, r = 0) => Q().setFromEuler(new THREE.Euler(r * rad, y * rad, -p * rad, 'YZX'));
		const H = this.b.Hips; H.position.copy(H.parent.worldToLocal(this.root.localToWorld(V(P.hp).add(this.at.Hips))));
		const RH = eul(...P.hr), RC = eul(P.hr[0] + P.c[0], P.hr[1] + P.c[1], P.hr[2] + P.c[2]), RK = eul(...P.k); this.set('Hips', RH);
		this.set('Spine', RH.clone().slerp(RC, 0.3)); this.set('Spine1', RH.clone().slerp(RC, 0.65)); this.set('Spine2', RC); this.set('Neck', RC.clone().slerp(RK, 0.5)); this.set('Head', RK);
		this.arms(P, RC); this.leg('Left', P.lf, P.lu, P.lh, P.go); this.leg('Right', P.rf, P.ru, P.rh, P.go);
	}
	arms(P, RC) { this.base = this.root.getWorldQuaternion(Q()); this.arm('Right', V(P.rn), V(P.rd).normalize(), RC, P, 're'); this.arm('Left', V(P.ln), V(P.ld).normalize(), RC, P, 'le'); }
	/** Finds the easiest elbows for a pose and keeps them in it. Between two poses they go from one to the other. */
	settle(P, put = () => this.put(P)) { this.finding = P; put(); this.finding = null; }
	frame(a, p) { const x = a.clone().normalize(), y = p.clone().addScaledVector(x, -p.dot(x)).normalize(); return Q().setFromRotationMatrix(new THREE.Matrix4().makeBasis(x, y, x.clone().cross(y))); }
	/** From one direction and side in the rest pose to another. */
	turn(a0, p0, a1, p1) { return this.frame(a1, p1).multiply(this.frame(a0, p0).invert()); }
	/** Two bones that reach for a place; where the joint between them can go is a circle. */
	circle(A, T, l1, l2, pole) { const d = T.clone().sub(A), L = clamp(d.length(), Math.abs(l1 - l2) + 0.01, (l1 + l2) * 0.997), n = d.normalize(), c = clamp((l1 * l1 + L * L - l2 * l2) / (2 * l1 * L), -1, 1), side = pole.clone().addScaledVector(n, -pole.dot(n)).normalize(); return { n, side, end: A.clone().addScaledVector(n, L), at: (s) => A.clone().addScaledVector(n, l1 * c).addScaledVector(s, l1 * Math.sqrt(1 - c * c)) }; }
	arm(s, T, D, RC, P, key) {
		const at = this.at, right = s === 'Right', sh = s + 'Shoulder', up = s + 'Arm', fo = s + 'ForeArm', ha = s + 'Hand', G = this.grip[s[0]], c0 = at[up].clone().sub(at[sh]).normalize().applyQuaternion(RC);
		// The collarbone gives a little toward the hand.
		const want = T.clone().sub(this.where(sh)).normalize(); this.set(sh, Q().setFromUnitVectors(c0, c0.clone().lerp(want, 0.2).normalize()).multiply(RC));
		const A = this.where(up), l1 = at[fo].distanceTo(at[up]), l2 = at[ha].distanceTo(at[fo]), a0 = at[fo].clone().sub(at[up]), f0 = at[ha].clone().sub(at[fo]), p0 = V([-1, 0, 0]), spine = this.where('Spine1');
		const pole = V(right ? [-0.6, -0.8, 0.5] : [-0.35, -1, -0.45]).applyQuaternion(Q().setFromAxisAngle(V([0, 1, 0]), Math.atan2(-V([1, 0, 0]).applyQuaternion(RC).z, V([1, 0, 0]).applyQuaternion(RC).x))), k = this.circle(A, T, l1, l2, pole);
		const rest = (v) => v.clone().applyQuaternion(this.rest[ha]), al = rest(G.along), ac = rest(G.across), hold = right ? rest(G.blade) : null, UP = V(P.lb ?? [0, 1, 0]); // lb: where a bar held in the left fist points, when it isn't the shield's
		/** Everything a place of the elbow decides: the hand follows what it holds. */
		const with_ = (side) => {
			const mid = k.at(side), f1 = k.end.clone().sub(mid).normalize(), RF = this.turn(f0, p0, f1, side), RN = right ? this.turn(hold, al, D, this.edge(D, f1, P)) : this.turn(al, ac, D, UP); // the shield's bar stands upright in the fist, its face where it is told

			const tw = RF.clone().invert().multiply(RN), ax = f0.clone().normalize(); let th = 2 * Math.atan2(ax.x * tw.x + ax.y * tw.y + ax.z * tw.z, tw.w); if (th > Math.PI) th -= 2 * Math.PI; if (th < -Math.PI) th += 2 * Math.PI;
			return { mid, f1, side, RF, RN, th, bend: al.clone().applyQuaternion(RN).angleTo(f1) / rad };
		};
		const swung = (a) => with_(k.side.clone().applyAxisAngle(k.n, a * rad));
		// The elbow turns on its circle to where the wrist is easiest: straight, not twisted, clear of the trunk.
		if (this.finding) { let low = 1e9; for (let a = -70; a <= 70; a += 1) { const o = swung(a), near = Math.hypot(o.mid.x - spine.x, o.mid.z - spine.z), over = (v, l, w) => (Math.max(0, v - l) / w) ** 2, cost = (a / 60) ** 2 + over(o.bend, 30, 18) + over(Math.abs(o.th) / rad, 50, 30) + over(0.21, near, 0.05); if (cost < low) { low = cost; this.finding[key] = a; } } }
		const best = swung(this.finding ? this.finding[key] : P[key]); if (this.finding && right && !P.ed?.said) this.finding.ed = this.edge(D, best.f1, P).toArray();
		this.set(up, this.turn(a0, p0, best.mid.clone().sub(A), best.side)); this.set(fo, best.RF.multiply(Q().setFromAxisAngle(f0.clone().normalize(), best.th * 0.5))); this.set(ha, best.RN);
	}
	/** Where the edge looks: with the forearm when a mark says nothing else. Marks keep it (ed), and between two of them it goes from one to the other. */
	edge(D, f1, P) { const e = P.ed && (!this.finding || P.ed.said) ? V(P.ed) : f1.clone(); return e.addScaledVector(D, -e.dot(D)).normalize(); }
	leg(s, F, lift, heel, go) {
		const at = this.at, up = s + 'UpLeg', lo = s + 'Leg', fo = s + 'Foot', to = s + 'ToeBase', yaw = Q().setFromAxisAngle(V([0, 1, 0]), F[2] * rad), RF = yaw.clone().multiply(Q().setFromAxisAngle(V([0, 0, 1]), -heel * rad));
		// F is where the middle of the foot stands; it turns up over the ball of the foot.
		const ball = V([at[to].x, 0.02, at[to].z]), mid = V([(at[fo].x + at[to].x) / 2, 0, (at[fo].z + at[to].z) / 2]), place = V([F[0] - go, 0, F[1]]), T = at[fo].clone().sub(ball).applyQuaternion(RF).add(ball.clone().sub(mid).applyQuaternion(yaw)).add(place); T.y += lift;
		const A = this.where(up), l1 = at[lo].distanceTo(at[up]), l2 = at[fo].distanceTo(at[lo]), pole = V([1, 0.05, 0]).applyQuaternion(yaw), k = this.circle(A, T, l1, l2, pole), p0 = V([1, 0, 0]), knee = k.at(k.side); (this.short ??= {})[s] = Math.max(0, T.distanceTo(k.end));
		this.set(up, this.turn(at[lo].clone().sub(at[up]), p0, knee.clone().sub(A), k.side)); this.set(lo, this.turn(at[fo].clone().sub(at[lo]), p0, k.end.clone().sub(knee), k.side)); this.set(fo, RF); if (heel) this.set(to, yaw);
	}
}
