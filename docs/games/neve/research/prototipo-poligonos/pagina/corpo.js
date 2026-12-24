// How a skeleton is put in a pose: everything is said as places for hands and feet, and the joints are found. Copied from ../prototipo3d/pagina/poses.js.
import * as THREE from 'three';
const V = (a) => new THREE.Vector3(...a), Q = () => new THREE.Quaternion(), rad = Math.PI / 180, clamp = THREE.MathUtils.clamp;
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
		this.arms(P, RC); if (P.duro) return void (this.short = { Left: 0, Right: 0 }); /* legs too short to bend go with the hips */ this.leg('Left', P.lf, P.lu, P.lh, P.go); this.leg('Right', P.rf, P.ru, P.rh, P.go);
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
		// How deep the arm goes into the trunk, in meters: the trunk is as deep and as wide as this body's, and turns with the chest.
		// With the hand up at the shoulder there is nowhere to go but beside it, and the easiest elbow is the good one.
		const T0 = T.y > A.y - 0.12 ? null : this.tronco, volta = RC.clone().invert(), eixo = this.where('Spine2');
		const fura = (p) => { const v = p.clone().sub(eixo).applyQuaternion(volta); if (!T0 || v.y > T0.alto || v.y < -T0.baixo) return 0; const r = Math.hypot((v.x - T0.x) / T0.rx, v.z / T0.rz); return r < 1 ? (1 - r) * Math.min(T0.rx, T0.rz) : 0; };
		const dentro = (o) => Math.max(fura(o.mid), fura(A.clone().lerp(o.mid, 0.62)), fura(o.mid.clone().lerp(k.end, 0.4)) * 0.8);
		const swung = (a) => with_(k.side.clone().applyAxisAngle(k.n, a * rad));
		// The elbow turns on its circle to where the wrist is easiest: straight, not twisted, clear of the trunk, and not above the shoulder and the hand at once.
		if (this.finding) { let low = 1e9; const tenta = (a) => { const o = swung(a), near = Math.hypot(o.mid.x - spine.x, o.mid.z - spine.z), over = (v, l, w) => (Math.max(0, v - l) / w) ** 2, cost = (a / 60) ** 2 + over(o.bend, 30, 18) + over(Math.abs(o.th) / rad, 50, 30) + over(0.21, near, 0.05) + over(dentro(o), 0.004, 0.018) + over(o.mid.y - Math.max(A.y, T.y), 0.01, 0.025); if (cost < low) { low = cost; this.finding[key] = a; } }; for (let a = T0 ? -84 : -63; a <= (T0 ? 84 : 63); a += 7) tenta(a); const c = this.finding[key]; for (let a = c - 6; a <= c + 6; a++) if (a !== c) tenta(a); } // every seven degrees, and then around the best
		// preso: how deep the arm still is in the trunk.
		const best = swung(this.finding ? this.finding[key] : P[key]); if (this.finding) (this.preso ??= {})[s] = dentro(best); if (this.finding && right && !P.ed?.said) this.finding.ed = this.edge(D, best.f1, P).toArray();
		this.set(up, this.turn(a0, p0, best.mid.clone().sub(A), best.side)); this.set(fo, best.RF.multiply(Q().setFromAxisAngle(f0.clone().normalize(), best.th * 0.5))); this.set(ha, best.RN);
	}
	/** Opens a hand that was modeled as a fist. aberta: from 0 to 1 for all the fingers, or [index, the others, thumb]. leque: how far apart
	 *  the fingers stand, in degrees. palma: how much they still bend toward the palm. */
	abre(s, aberta, { leque = 9, palma = 10 } = {}) {
		const G = this.grip[s[0]], ha = s + 'Hand', rest = (v) => v.clone().applyQuaternion(this.rest[ha]), RN = this.turned(ha), al = rest(G.along), ac = rest(G.across), pa = al.clone().cross(ac).multiplyScalar(s === 'Right' ? -1 : 1); // to the palm
		const [i_, o_, t_] = Array.isArray(aberta) ? aberta : [aberta, aberta, aberta];
		for (const [n, k, lado] of [['Index', i_, 1.5], ['Middle', o_, 0.5], ['Ring', o_, -0.5], ['Pinky', o_, -1.5], ['Thumb', t_, 0]]) {
			if (!k || !this.b[ha + n + 1]) continue;
			const reto = n === 'Thumb' ? al.clone().multiplyScalar(0.62).addScaledVector(ac, 0.75).addScaledVector(pa, 0.2).normalize() : al.clone().applyAxisAngle(pa, 0).addScaledVector(ac, Math.tan(lado * leque * rad)).normalize();
			for (let j = 1; j < 4; j++) {
				const [a, b] = [this.at[ha + n + j], this.at[ha + n + (j + 1)]]; if (!a || !b) break;
				const alvo = reto.clone().addScaledVector(pa, Math.tan(palma * (j - 1) * rad * (n === 'Thumb' ? 0.4 : 1))).normalize();
				this.set(ha + n + j, RN.clone().multiply(Q().slerp(Q().setFromUnitVectors(b.clone().sub(a).normalize(), alvo), k)));
			}
			if (this.b[ha + n + 4]) this.b[ha + n + 4].quaternion.copy(this.local[ha + n + 4][1]);
		}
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
