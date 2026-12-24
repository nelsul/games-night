// The creatures without a human body: beasts on four legs, birds, a toad and a spider. Each has a small skeleton of its own
// (ferramentas/ossos.py), the same way of being put in a pose as the people, and nine key poses.
// They all look along +x. Lengths in a pose are said for a wolf whose hips are 0.6 m high, and brought to each body.
import * as THREE from 'three';
import { Corpo } from './corpo.js';
import { pinta } from './armas.js';
import { traz } from './bonecos.js';

const V = (x = 0, y = 0, z = 0) => new THREE.Vector3(x, y, z);
const Q = () => new THREE.Quaternion();
const rad = Math.PI / 180;
const clamp = THREE.MathUtils.clamp;
/** Turned to its left, nose down and rolled, in degrees. */
const eul = (y = 0, p = 0, r = 0) => Q().setFromEuler(new THREE.Euler(r * rad, y * rad, -p * rad, 'YZX'));
const X = V(1, 0, 0);
const Z = V(0, 0, 1);

class Bicho extends Corpo {
	constructor(root, bones, escala) {
		super(root, bones);
		this.escala = escala; // how much longer or shorter its steps are than the wolf's
	}
	/** Turns the body around its hips, moved by hp. */
	quadris(P, meio) {
		this.rested();
		this.base = this.root.getWorldQuaternion(Q());
		const R = eul(...P.hr);
		const o = this.b.Raiz;
		const at = this.at.Raiz.clone().sub(meio).applyQuaternion(R).add(meio).add(V(...P.hp).multiplyScalar(this.escala));
		o.position.copy(o.parent.worldToLocal(this.root.localToWorld(at)));
		this.set('Raiz', R);
		return R;
	}
	/** Two bones from the bone a to a place, bent to the side of pole. */
	alcanca(a, b, fim, T, pole) {
		const at = this.at;
		const A = this.where(a);
		const k = this.circle(A, T, at[b].distanceTo(at[a]), at[fim].distanceTo(at[b]), pole);
		const meio = k.at(k.side);
		const reto = at[b].clone().sub(at[a]);
		// Which side it bends to at rest is said by the rest itself.
		const p0 = at[b].clone().sub(at[a].clone().lerp(at[fim], 0.5));
		if (p0.length() < 0.02 * this.escala) p0.copy(pole);
		this.set(a, this.turn(reto, p0, meio.clone().sub(A), k.side));
		this.set(b, this.turn(at[fim].clone().sub(at[b]), p0, k.end.clone().sub(meio), k.side));
		return Math.max(0, T.distanceTo(k.end));
	}
}

/** On four legs. hp, hr: hips, moved and turned · c: chest · n: neck · k: head · j: jaw · o: ears laid back · r: tail (up, to the side,
 *  curled) · fe, fd, te, td: how far each paw is from where it stands at rest, and how loose the leg is, from 0 to 1. */
class Fera extends Bicho {
	constructor(root, bones, escala) {
		super(root, bones, escala);
		this.meio = this.at.TrasE0.clone().lerp(this.at.TrasD0, 0.5);
		this.pes = { fe: 'FrenteE3', fd: 'FrenteD3', te: 'TrasE3', td: 'TrasD3' };
	}
	put(P) {
		const RH = this.quadris(P, this.meio);
		const [RC, RN, RK] = [eul(...P.c), eul(...P.n), eul(...P.k)];
		const entre = (a, b, t) => a.clone().slerp(b, t);
		this.set('Coluna0', entre(RH, RC, 0.3));
		this.set('Coluna1', entre(RH, RC, 0.7));
		this.set('Coluna2', RC);
		this.set('Coluna3', entre(RC, RN, 0.35));
		this.set('Cabeca0', entre(RC, RN, 0.7));
		this.set('Cabeca1', entre(RN, RK, 0.35));
		this.set('Cabeca2', RK);
		this.set('Cabeca3', RK);
		for (const [s, k] of [['E', -1], ['D', 1]]) this.set(`Orelha${s}`, RK.clone().multiply(eul(k * P.o * 0.35, -P.o, k * P.o * 0.25)));
		this.set('Mandibula', RK.clone().multiply(Q().setFromAxisAngle(Z, -P.j * rad)));
		for (let i = 0; this.b[`Rabo${i}`]; i++) this.set(`Rabo${i}`, RH.clone().multiply(eul(P.r[1] * (0.4 + i * 0.35), P.r[0] + P.r[2] * i)));
		for (const [k, n, para] of [['fe', 'FrenteE', -1], ['fd', 'FrenteD', -1], ['te', 'TrasE', 1], ['td', 'TrasD', 1]]) this.pata(n, P[k], para);
	}
	/** Three joints that reach for where the paw is. A paw in the air folds, unless it is thrown forward or left behind. */
	pata(n, [x, y, z, solta = 0], para) {
		const at = this.at;
		const e = this.escala;
		const T = at[n + 3].clone().add(V(x * e, y * e + (this.sola?.[n] ?? 0), z * e));
		const dobra = clamp(y * 210, 0, 62) * (para < 0 ? 1 : 0.55) * (1 - solta) + solta * (para < 0 ? -8 : 24);
		const Rm = Q().setFromAxisAngle(Z, -dobra * rad);
		const pulso = T.clone().add(at[n + 2].clone().sub(at[n + 3]).applyQuaternion(Rm));
		(this.short ??= {})[n] = this.alcanca(n + 0, n + 1, n + 2, pulso, V(para, 0, 0));
		this.set(n + 2, Rm);
		this.set(n + 3, Q().setFromAxisAngle(Z, -(dobra * 0.7 + solta * (para < 0 ? -6 : 30)) * rad));
	}
}

/** A bird. c: chest · n: where the neck ends · k: head · ae, ad: each wing (raised, thrown back, twisted, and how much its tip goes on) ·
 *  env: how much bigger the open wings are · r: tail · pe, pd: feet, and how much each one hangs. */
class Ave extends Bicho {
	constructor(root, bones, escala) {
		super(root, bones, escala);
		this.meio = this.at.PernaE0.clone().lerp(this.at.PernaD0, 0.5);
		this.pes = { pe: 'PernaE2', pd: 'PernaD2' };
		this.vertebras = Object.keys(bones).filter((n) => /^Cabeca\d$/.test(n)).length;
	}
	put(P) {
		const RH = this.quadris(P, this.meio);
		const [RC, RN, RK] = [eul(...P.c), eul(...P.n), eul(...P.k)];
		this.set('Tronco', RC);
		const n = this.vertebras;
		for (let i = 0; i < n; i++) {
			const t = (i + 1) / n;
			// The neck bends along its way, and the head looks where it is told.
			const R = i === n - 1 ? RK : RC.clone().slerp(RN, Math.min(1, t * 1.5));
			this.set(`Cabeca${i}`, i === n - 2 && n > 2 ? RN.clone().slerp(RK, 0.35) : R);
		}
		for (const [s, k, a] of [['E', 1, P.ae], ['D', -1, P.ad]]) {
			const [sobe, atras, torce = 0, ponta = 0] = a;
			const R = RC.clone().multiply(Q().setFromAxisAngle(V(0, 1, 0), k * atras * rad)).multiply(Q().setFromAxisAngle(X, k * sobe * rad)).multiply(Q().setFromAxisAngle(Z, torce * rad));
			this.b[`Asa${s}0`].scale.setScalar(P.env);
			this.set(`Asa${s}0`, R);
			this.set(`Asa${s}1`, R.clone().multiply(Q().setFromAxisAngle(X, k * ponta * rad)));
		}
		this.set('Rabo0', RH.clone().multiply(eul(P.r[1], P.r[0])));
		for (const [n_, F] of [['PernaE', P.pe], ['PernaD', P.pd]]) {
			const e = this.escala;
			const [x, y, z, solto = 0] = F;
			const T = this.at[n_ + 2].clone().add(V(x * e, y * e, z * e));
			(this.short ??= {})[n_] = this.alcanca(n_ + 0, n_ + 1, n_ + 2, T, V(-1, 0, 0));
			this.set(n_ + 2, eul(0, solto * 70, 0));
		}
	}
}

/** The toad. c: chest · k: head · j: jaw · lingua: how far its tongue is out, in meters. */
class Sapo extends Bicho {
	constructor(root, bones, escala) {
		super(root, bones, escala);
		this.meio = this.at.TrasE0.clone().lerp(this.at.TrasD0, 0.5);
		this.pes = { fe: 'FrenteE2', fd: 'FrenteD2', te: 'TrasE2', td: 'TrasD2' };
	}
	put(P) {
		this.quadris(P, this.meio);
		const [RC, RK] = [eul(...P.c), eul(...P.k)];
		this.set('Tronco', RC);
		this.set('Cabeca0', RK);
		this.set('Mandibula', RK.clone().multiply(Q().setFromAxisAngle(Z, -P.j * rad)));
		for (const [k, n, s] of [['fe', 'FrenteE', -1], ['fd', 'FrenteD', 1], ['te', 'TrasE', -1], ['td', 'TrasD', 1]]) {
			const [x, y, z, solto = 0] = P[k];
			const e = this.escala;
			const T = this.at[n + 2].clone().add(V(x * e, y * e, z * e));
			const frente = k[0] === 'f';
			(this.short ??= {})[n] = this.alcanca(n + 0, n + 1, n + 2, T, frente ? V(-0.7, 0, 0.7 * s) : V(1, 0.15, 0.7 * s));
			this.set(n + 2, eul(0, solto * (frente ? 50 : 75), 0));
		}
	}
}

/** The spider. k: head · a: its big belly · p: feelers · 1e … 4d: how far each foot is from where it stands. */
class Aranha extends Bicho {
	constructor(root, bones, escala) {
		super(root, bones, escala);
		this.meio = this.at.Raiz.clone();
		this.pes = Object.fromEntries([1, 2, 3, 4].flatMap((i) => ['E', 'D'].map((s) => [`p${i}${s.toLowerCase()}`, `Perna${i}${s}3`])));
	}
	put(P) {
		const RH = this.quadris(P, this.meio);
		this.set('Cabeca0', eul(...P.k));
		this.set('Abdomen', eul(...P.a));
		for (const s of ['E', 'D']) this.set(`Palpo${s}`, RH.clone().multiply(eul(0, P.p, 0)));
		for (const [k, pe] of Object.entries(this.pes)) {
			const n = pe.slice(0, -1);
			const at = this.at;
			const e = this.escala;
			const T = at[pe].clone().add(V(P[k][0] * e, P[k][1] * e, P[k][2] * e));
			const A = this.where(n + 0);
			const fora = T.clone().sub(A).setY(0).normalize();
			// From the knee down it is one piece.
			const c = this.circle(A, T, at[n + 1].distanceTo(at[n + 0]), at[pe].distanceTo(at[n + 1]), V(fora.x * 0.4, 1, fora.z * 0.4));
			const joelho = c.at(c.side);
			const p0 = at[n + 1].clone().sub(at[n + 0].clone().lerp(at[pe], 0.4));
			this.set(n + 0, this.turn(at[n + 1].clone().sub(at[n + 0]), p0, joelho.clone().sub(A), c.side));
			const R = this.turn(at[pe].clone().sub(at[n + 1]), p0, c.end.clone().sub(joelho), c.side);
			for (const i of [1, 2, 3]) this.set(n + i, R);
			(this.short ??= {})[n] = Math.max(0, T.distanceTo(c.end));
		}
	}
}

// ---- the poses ----
const LOBO = {
	pronto: { hp: [-0.01, -0.075, 0], hr: [0, -4, 0], c: [2, 8, 0], n: [9, 36, 0], k: [22, 10, 3], j: -15, r: [8, 0, 2], fe: [0.05, 0, -0.03], fd: [-0.06, 0, 0.03], te: [-0.07, 0, -0.03], td: [0.05, 0, 0.03], o: 24 },
	arma: { hp: [-0.17, -0.22, 0], hr: [0, -4, 0], c: [0, 4, 0], n: [2, 26, 0], k: [8, 2, 0], j: -14, r: [24, 0, 3], o: 40 },
	golpe: { hp: [0.06, 0.06, 0], hr: [4, 2, 0], c: [6, 12, 0], n: [8, 54, 0], k: [14, 16, -4], j: 30, r: [40, 0, -4], fe: [0.34, 0.2, -0.06, 0.8], fd: [0.16, 0.08, 0.06, 0.5], te: [-0.36, 0.14, -0.03, 0.6], td: [-0.22, 0.06, 0.03, 0.4], o: 46 },
	fim: { hp: [0, -0.12, 0], hr: [0, 2, 0], c: [0, 12, 0], n: [12, 26, 0], k: [20, 14, 12], j: -22, r: [30, 6, 0], fe: [0.14, 0, -0.06], fd: [0.02, 0, 0.06], te: [-0.14, 0, -0.04], td: [-0.04, 0, 0.04], o: 40 },
	defende: { hp: [-0.06, -0.15, 0.02], hr: [2, -2, -1], c: [6, 9, -3], n: [16, 34, 0], k: [22, 24, -8], j: -8, r: [-14, 2, 5], fe: [0.2, 0, -0.03], fd: [-0.04, 0, 0.05], te: [-0.07, 0, -0.05], td: [0.06, 0, 0.05], o: 44 },
	gesto: { hp: [-0.05, -0.095, 0], hr: [0, -5, 0], c: [0, -8, 0], n: [-2, -40, 0], k: [-3, -56, 0], j: 6, r: [-8, 0, 4], o: 48 },
	apanha: { hp: [-0.12, -0.17, 0.04], hr: [6, -9, -4], c: [14, 7, -9], n: [22, 30, 0], k: [34, 24, -18], j: 4, r: [-4, 8, 3], fe: [0.2, 0, -0.03], fd: [0.06, 0.1, 0.08], te: [-0.09, 0, -0.05], td: [0.18, 0, 0.03], o: 66 },
	vence: { hp: [-0.02, -0.03, 0], hr: [0, -3, 0], c: [0, -6, 0], n: [14, -6, 0], k: [34, -4, 6], j: -8, r: [36, 6, -3], o: 8 },
	cai: { deita: 82, hp: [0, -0.02, 0], hr: [0, 3, 0], c: [2, -4, 0], n: [6, -8, 0], k: [8, -24, 0], j: -6, r: [-30, 6, -4], fe: [0.26, 0.05, 0.02, 0.4], fd: [0.1, 0.12, 0, 0.3], te: [-0.02, 0.09, 0, 0.3], td: [-0.2, 0.03, 0, 0.4], o: 50 }
};
/** Another beast says only what it does otherwise. */
const como = (base, muda) => {
	const o = {};
	for (const n of new Set([...Object.keys(base), ...Object.keys(muda)])) o[n] = { ...base.pronto, ...muda.pronto, ...(n === 'pronto' ? {} : base[n]), ...muda[n] };
	return o;
};
const CORVO = {
	pronto: { hp: [0, -0.02, 0], hr: [0, 6, 0], c: [0, 10, 0], n: [6, 8, 0], k: [14, 4, 6], ae: [2, 6, 0, 0], ad: [2, 6, 0, 0], env: 1, r: [-4, 0], pe: [0.05, 0, 0], pd: [-0.06, 0, 0] },
	arma: { hp: [-0.06, -0.08, 0], hr: [26, -12, 0], c: [32, -16, 0], n: [22, -14, 0], k: [10, -2, 0], ae: [92, 24, 0, 8], ad: [84, 58, 0, 6], env: 1.3, r: [10, 0], pe: [0.06, 0, 0], pd: [-0.04, 0, 0] },
	golpe: { hp: [0.12, 0.1, 0], hr: [16, 34, 0], c: [18, 44, 0], n: [8, 52, 0], k: [2, 40, 0], ae: [78, 40, 0, 10], ad: [72, 60, 0, 8], env: 1.3, r: [-14, 0], pe: [-0.02, 0.16, 0, 0.5], pd: [-0.16, 0.12, 0, 0.7] },
	fim: { hp: [0.04, -0.06, 0], hr: [0, 24, 0], c: [0, 34, 0], n: [4, 46, 0], k: [10, 40, -8], ae: [30, 30, 0, 6], ad: [30, 30, 0, 6], env: 1.12, r: [-10, 0] },
	defende: { hp: [-0.04, -0.1, 0], hr: [0, 4, 0], c: [0, 6, 0], n: [10, 14, 0], k: [22, 14, 8], ae: [34, -46, 0, -30], ad: [20, -38, 0, -30], env: 1.18, r: [4, 0] },
	gesto: { hp: [0, 0.0, 0], hr: [34, -8, 0], c: [38, -14, 0], n: [30, -26, 0], k: [22, -34, 0], ae: [64, 30, 0, 12], ad: [62, 34, 0, 12], env: 1.25, r: [6, 0] },
	apanha: { hp: [-0.1, -0.02, 0.02], hr: [6, -16, -10], c: [12, -22, -12], n: [22, -14, -8], k: [36, 4, -20], ae: [76, 10, 0, 24], ad: [30, 24, 0, 4], env: 1.2, r: [16, 6], pe: [0.12, 0.1, 0, 0.5], pd: [-0.08, 0, 0] },
	vence: { hp: [0, 0.01, 0], hr: [0, -4, 0], c: [0, -6, 0], n: [20, -8, 0], k: [44, -6, 10], ae: [10, 20, 0, 0], ad: [10, 20, 0, 0], env: 1.05, r: [-6, 0] },
	cai: { caido: 1, hp: [0, 0, 0], hr: [24, -80, 0], c: [24, -84, 0], n: [22, -88, 0], k: [40, -78, 14], ae: [70, 0, 0, 0], ad: [46, -10, 0, 0], env: 1.15, r: [30, 0], pe: [0.12, 0.8, 0, -0.6], pd: [-0.02, 0.92, 0, -0.4] },
	voo: { voa: 0.4, hp: [0, 0, 0], hr: [42, 26, 0], c: [46, 26, 0], n: [28, 12, 0], k: [16, 4, 0], ae: [88, 14, 0, 14], ad: [62, 0, 0, 14], env: 1.45, r: [-20, 0], pe: [-0.16, 0.2, 0, 1], pd: [-0.22, 0.16, 0, 1] }
};
const SAPO = {
	pronto: { hp: [0, 0, 0], hr: [0, 0, 0], c: [0, 0, 0], k: [14, 0, 2], j: 0, lingua: 0, fe: [0, 0, 0], fd: [0, 0, 0], te: [0, 0, 0], td: [0, 0, 0] },
	arma: { hp: [-0.05, -0.02, 0], hr: [0, -4, 0], c: [0, -10, 0], k: [2, -18, 0], j: 10, lingua: 0 },
	golpe: { hp: [0.05, 0.04, 0], hr: [0, 2, 0], c: [0, 6, 0], k: [0, -8, 0], j: 42, lingua: 1.15 },
	fim: { hp: [0.02, 0.0, 0], hr: [0, 2, 0], c: [0, 5, 0], k: [8, 6, 0], j: 14, lingua: 0.24 },
	defende: { hp: [-0.06, -0.01, 0], hr: [0, 4, 0], c: [0, 8, 0], k: [16, 18, 4], j: 0, lingua: 0 },
	gesto: { hp: [0, 0.03, 0], hr: [0, -8, 0], c: [0, -16, 0], k: [6, -26, 0], j: 30, lingua: 0 },
	apanha: { hp: [-0.1, 0.02, 0.03], hr: [8, -8, -8], c: [14, -14, -10], k: [26, -10, -16], j: 18, lingua: 0, fe: [0.02, 0.1, 0, 0.4] },
	vence: { hp: [0, 0.05, 0], hr: [0, -4, 0], c: [4, -8, 0], k: [30, -6, 6], j: 4, lingua: 0 },
	cai: { deita: 168, hp: [0, 0, 0], hr: [0, 0, 0], c: [0, 0, 0], k: [0, 14, 0], j: 14, lingua: 0.3, fe: [0.04, 0.14, 0.03, 0.6], fd: [0, 0.18, -0.03, 0.6], te: [0.02, 0.1, 0, 0.6], td: [0.06, 0.14, 0, 0.6] },
	salto: { voa: 0.8, hp: [0.06, 0.04, 0], hr: [0, -26, 0], c: [0, -28, 0], k: [0, -18, 0], j: 12, lingua: 0, fe: [0.12, 0.16, 0.02, 0.8], fd: [0.18, 0.1, -0.02, 0.8], te: [-0.3, -0.18, 0.02, 1], td: [-0.36, -0.12, -0.02, 1] }
};
const ANDA = { p1e: [0, 0, 0], p1d: [0, 0, 0], p2e: [0, 0, 0], p2d: [0, 0, 0], p3e: [0, 0, 0], p3d: [0, 0, 0], p4e: [0, 0, 0], p4d: [0, 0, 0] };
const encolhe = { p1e: [-0.4, 0.5, 0.34], p1d: [-0.36, 0.46, -0.36], p2e: [-0.12, 0.56, 0.5], p2d: [-0.08, 0.5, -0.52], p3e: [0.2, 0.52, 0.6], p3d: [0.24, 0.56, -0.6], p4e: [0.5, 0.5, 0.5], p4d: [0.46, 0.54, -0.5] };
const TECELA = {
	pronto: { hp: [0, 0, 0], hr: [0, 0, 0], k: [4, 0, 0], a: [0, 0, 0], p: 0, ...ANDA, p1d: [0.04, 0, 0.02], p2e: [0.03, 0, 0] },
	arma: { hp: [-0.12, 0.05, 0], hr: [0, -16, 0], k: [0, -22, 0], a: [0, -6, 0], p: -20, p1e: [-0.1, 0.62, 0.12], p1d: [-0.02, 0.76, -0.12], p2e: [0.05, 0, 0], p2d: [0.05, 0, 0] },
	golpe: { hp: [0.36, 0.1, 0], hr: [6, -8, 0], k: [8, 4, 0], a: [4, 15, 0], p: -44, p1e: [0.46, 0.5, 0.12], p1d: [0.56, 0.36, -0.12], p2e: [0.5, 0.3, 0.06], p2d: [0.44, 0.42, -0.06], p3e: [0.16, 0, 0], p3d: [0.12, 0, 0], p4e: [0.06, 0, 0], p4d: [0.1, 0, 0] },
	fim: { hp: [0.08, -0.06, 0], hr: [0, 8, 0], k: [0, 12, 0], a: [0, 8, 0], p: -6, p1e: [0.1, 0, 0.06], p1d: [0.12, 0, -0.06], p2e: [0.08, 0, 0], p2d: [0.08, 0, 0] },
	defende: { hp: [-0.06, -0.1, 0], hr: [0, 6, 0], k: [0, 12, 0], a: [0, 10, 0], p: 10, p1e: [-0.24, 0.2, 0.2], p1d: [-0.2, 0.24, -0.2] },
	gesto: { hp: [0.02, 0.08, 0], hr: [0, 16, 0], k: [0, -2, 0], a: [0, 44, 0], p: 0, p1e: [0.02, 0.12, 0], p1d: [0.04, 0, 0] },
	apanha: { hp: [-0.14, 0.0, 0.04], hr: [10, -10, -12], k: [16, -10, -10], a: [-6, -8, -6], p: -30, p1e: [-0.04, 0.4, 0.04], p1d: [0.06, 0.12, 0], p2e: [0, 0.16, 0] },
	vence: { hp: [0, 0.1, 0], hr: [0, -8, 0], k: [16, -10, 0], a: [0, 6, 0], p: -10, p1e: [0, 0.4, 0.1], p1d: [0.02, 0.34, -0.1] },
	cai: { deita: 176, hp: [0, 0, 0], hr: [0, 0, 0], k: [0, 0, 0], a: [0, 0, 0], p: 20, ...encolhe }
};
export const POSES = {
	lobo: como(LOBO, { uivo: LOBO.gesto }),
	raposa: como(LOBO, { pronto: { hr: [0, 0, 0], c: [2, 6, 0], n: [10, 18, 0], k: [26, 4, 6], r: [26, 8, 2], o: 4 }, arma: { hp: [-0.14, -0.2, 0], hr: [0, -14, 0], c: [0, 6, 0], n: [4, 22, 0], k: [8, 2, 0], j: 0, r: [40, 8, 4], o: 30 }, golpe: { hp: [0.06, 0.2, 0], hr: [6, -6, 0], c: [8, 4, 0], n: [8, 44, 0], k: [16, 18, -4], j: 13, r: [46, 6, -10], fe: [0.42, 0.34, -0.05, 0.85], fd: [0.16, 0.2, 0.06, 0.15], te: [-0.42, 0.2, -0.05, 0.9], td: [-0.12, 0.24, 0.06, 0.3], o: 48 }, fim: { j: 2 }, gesto: { hp: [0, -0.02, 0], hr: [0, 0, 0], c: [4, 0, 0], n: [24, -8, 0], k: [52, 0, 14], j: 6, r: [44, 10, -3], o: 0, fe: [0.12, 0.16, 0] }, apanha: { j: 8, r: [16, 8, 2] }, vence: { n: [20, -10, 0], k: [44, -8, 12], j: 4, r: [50, 12, -4], o: 0 } }),
	javali: como(LOBO, { pronto: { hr: [0, -2, 0], c: [2, 6, 0], n: [6, 14, 0], k: [14, 12, 0], j: -4, r: [0, 6, 0], o: 6 }, arma: { hp: [-0.12, -0.08, 0], hr: [0, 2, 0], c: [0, 10, 0], n: [2, 24, 0], k: [6, 32, 0], j: 0, r: [20, 0, 0], fd: [-0.14, 0.12, 0.02], o: 30 }, golpe: { hp: [0.1, 0.03, 0], hr: [6, -4, 0], c: [8, 0, 0], n: [10, 10, 0], k: [16, 10, -6], j: 14, r: [30, 0, 0], fe: [0.34, 0.22, 0, 0.5], fd: [0.08, 0.04, 0, 0.2], te: [-0.3, 0.06, 0, 0.5], td: [-0.1, 0, 0], o: 36 }, fim: { hp: [0, -0.02, 0], c: [2, 2, 0], n: [10, 4, 0], k: [18, 0, 8], j: 6, o: 20 }, defende: { n: [8, 30, 0], k: [14, 40, 0], j: -2 }, gesto: { hp: [-0.02, 0, 0], hr: [4, -6, 0], c: [6, -8, 0], n: [12, -6, 0], k: [22, -8, 0], j: 26, fe: [0.1, 0.18, 0] }, apanha: { hp: [-0.1, -0.08, 0.03], c: [12, 2, -6], n: [16, 8, 0], k: [28, 8, -12], j: 14 }, vence: { hp: [0, 0, 0], n: [14, 2, 0], k: [28, 0, 0], j: 10, r: [30, 10, 0] } }),
	urso: como(LOBO, { pronto: { hr: [0, -2, 0], c: [0, 4, 0], n: [6, 12, 0], k: [16, 12, 4], j: -2, r: [0, 0, 0], o: 6 },
		arma: { hp: [-0.24, 0.12, 0], hr: [0, -52, 0], c: [0, -60, 0], n: [4, -30, 0], k: [8, -8, 0], j: 12, fe: [-0.18, 0.98, -0.1, 0.9], fd: [-0.06, 1.16, 0.12, 0.9], te: [-0.1, 0, -0.06], td: [0.02, 0, 0.06], o: 20 },
		golpe: { hp: [-0.06, 0.09, 0], hr: [0, -36, 0], c: [-14, -38, -6], n: [-6, -14, 0], k: [4, 4, -6], j: 26, fe: [0.02, 0.6, -0.1, 0.8], fd: [0.22, 0.62, -0.02, 0.9], te: [-0.14, 0, -0.06], td: [0.06, 0, 0.06], o: 34 },
		fim: { hp: [0, -0.06, 0], c: [6, 10, 0], n: [10, 18, 0], k: [14, 20, 6], j: 8, fe: [0.1, 0, 0], fd: [0.2, 0, -0.06] }, defende: { hp: [-0.05, -0.08, 0], c: [4, 6, 0], n: [10, 14, 0], k: [18, 26, 0], j: -4, fd: [0.1, 0.2, -0.1] },
		gesto: { hp: [-0.24, 0.13, 0], hr: [0, -58, 0], c: [0, -68, 0], n: [4, -56, 0], k: [10, -40, 0], j: 32, fe: [-0.14, 0.8, -0.2, 0.9], fd: [-0.08, 0.88, 0.2, 0.9], te: [-0.08, 0, -0.08], td: [0.04, 0, 0.08], o: 30 },
		apanha: { n: [18, 6, 0], k: [30, 4, -14], j: 18 }, vence: { hp: [0, 0, 0], n: [10, 6, 0], k: [26, 2, 10], j: 16, o: 0 },
		dorme: { hp: [-0.04, -0.22, 0], hr: [0, 0, 0], c: [2, 6, 0], n: [8, 22, 0], k: [16, 22, 10], j: -4, fe: [0.3, 0.0, 0.0, 0], fd: [0.34, 0.0, 0.0, 0], te: [0.12, 0, -0.08], td: [0.16, 0, 0.08], o: 40 } }),
	cervo: como(LOBO, { pronto: { hp: [0, -0.01, 0], hr: [0, -2, 0], c: [2, 0, 0], n: [8, 6, 0], k: [20, 10, 2], j: -4, r: [0, 0, 0], o: 6 },
		arma: { hp: [-0.1, -0.06, 0], hr: [0, -2, 0], c: [4, 0, 0], n: [12, 26, 0], k: [22, 50, 4], j: 0, fe: [-0.02, 0.24, -0.02], o: 20 },
		golpe: { hp: [0.1, -0.05, 0], hr: [6, 6, 0], c: [10, 12, 0], n: [18, 48, 0], k: [30, 80, 8], j: 0, r: [30, 0, 0], fe: [-0.06, 0.1, -0.03, 0.2], fd: [0.34, 0.1, 0.03, 0.5], te: [-0.14, 0.02, 0, 0.2], td: [-0.06, 0, 0], o: 30 },
		fim: { hp: [0.02, -0.04, 0], c: [0, 8, 0], n: [10, 40, 0], k: [16, 30, 10], j: 2 }, defende: { hp: [-0.06, -0.1, 0], fe: [0.08, 0, 0], c: [2, 6, 0], n: [14, 32, 0], k: [24, 56, 0], j: -2 },
		gesto: { hp: [-0.06, 0.03, 0], hr: [0, -40, 0], c: [0, -44, 0], n: [4, -36, 0], k: [10, -26, 0], j: 16, fe: [0.1, 0.56, -0.06, 0], fd: [0.62, 1.0, 0.08, 1], te: [0.02, 0, -0.04], td: [0.12, 0, 0.04], o: 26 },
		apanha: { hp: [-0.12, -0.08, 0.03], fe: [0.04, 0, 0], c: [12, -4, -6], n: [20, -8, -4], k: [30, 4, -16], j: 10 }, vence: { hr: [0, -4, 0], c: [2, -6, 0], n: [14, -10, 0], k: [34, 2, 4], j: -4, o: 0 },
		cai: { deita: 76, n: [4, 20, 0], k: [6, 10, 0] } }),
	lince: como(LOBO, { pronto: { hp: [0, -0.1, 0], hr: [0, -2, 0], c: [2, 10, 0], n: [8, 20, 0], k: [22, 6, 4], j: -6, r: [30, 10, -4], o: 8 }, arma: { hp: [-0.16, -0.24, 0], hr: [0, -12, 0], c: [0, 8, 0], n: [2, 30, 0], k: [6, 8, 0], j: 6, r: [50, 0, -6], o: 50 },
		golpe: { hp: [0.06, 0.24, 0], hr: [0, -16, 0], c: [0, -14, 0], n: [2, 4, 0], k: [6, -6, 0], j: 26, r: [40, 0, -8], fe: [0.3, 0.5, -0.08, 0.95], fd: [0.22, 0.38, 0.08, 0.9], te: [-0.4, 0.1, -0.03, 0.8], td: [-0.32, 0.04, 0.03, 0.7], o: 56 }, fim: { j: 4 }, defende: { j: 10, r: [30, 0, -4], o: 60 }, gesto: { hp: [-0.02, -0.08, 0], c: [2, 2, 0], n: [10, 6, 0], k: [22, -4, 0], j: 28, r: [60, 10, -10], o: 58, fd: [0.12, 0.3, 0.02, 0.7] }, apanha: { j: 18 }, vence: { n: [18, -4, 0], k: [40, -4, 10], j: 0, r: [50, 14, -8], o: 0 } }),
	uivante: como(LOBO, { pronto: { hp: [0, 0, 0], hr: [0, 0, 0], c: [2, 4, 0], n: [8, 14, 0], k: [20, 6, 2], j: 0, r: [30, 6, -2], o: 30 }, golpe: { hp: [0.16, 0.03, 0], hr: [6, -6, 0], c: [8, 0, 0], n: [10, 42, 0], k: [14, 12, -4], j: 32, r: [52, 0, -6], fe: [0.62, 0.36, -0.05, 0.95], fd: [0.4, 0.16, 0.05, 0.8], te: [-0.44, 0.04, -0.03, 0.8], td: [-0.26, 0, 0.03, 0.4], o: 58 }, fim: { j: 6 }, gesto: { n: [-2, -48, 0], k: [-3, -66, 0], j: 18, r: [20, 0, -4] }, vence: { n: [-2, -48, 0], k: [6, -62, 0], j: 14, r: [30, 0, -4] }, apanha: { j: 14 }, uivo: { n: [-2, -48, 0], k: [-3, -66, 0], j: 18, r: [20, 0, -4], hp: [-0.05, -0.095, 0], c: [0, -8, 0] } }),
	corvo: como(CORVO, {}),
	garca: como(CORVO, { pronto: { hr: [0, 4, 0], c: [0, 6, 0], n: [6, 10, 0], k: [14, 8, 0], ae: [-14, 14, 0, -20], ad: [-14, 14, 0, -20], pe: [0.04, 0, 0], pd: [-0.06, 0, 0] },
		arma: { hp: [-0.04, -0.04, 0], hr: [22, -8, 0], c: [26, -12, 0], n: [14, -34, 0], k: [4, 12, 0], ae: [50, 26, 0, 10], ad: [50, 26, 0, 10], env: 1.2, r: [6, 0] },
		golpe: { hp: [0.12, -0.12, 0], hr: [0, 34, 0], c: [0, 46, 0], n: [0, 96, 0], k: [0, 30, 0], ae: [46, 50, 0, 6], ad: [46, 50, 0, 6], env: 1.2, r: [-20, 0], pe: [0.16, 0, 0], pd: [-0.14, 0, 0] },
		fim: { hp: [0.04, -0.06, 0], hr: [0, 18, 0], c: [0, 24, 0], n: [-4, 58, 0], k: [-10, 34, 0], ae: [16, 30, 0, 0], ad: [16, 30, 0, 0], env: 1.08 },
		defende: { hp: [-0.06, -0.12, 0], hr: [0, 4, 0], c: [0, 4, 0], n: [6, -30, 0], k: [12, 24, 0], ae: [40, -40, 0, -10], ad: [26, -34, 0, -10], env: 1.2 }, gesto: { n: [0, -30, 0], k: [6, -52, 0], env: 1.3 },
		apanha: { hp: [-0.12, -0.04, 0.03], n: [24, -28, -10], k: [40, 0, -24] }, vence: { n: [14, -14, 0], k: [44, -4, 0], ae: [-10, 14, 0, -20], ad: [-10, 14, 0, -20], pe: [0.02, 0.3, 0, 0.6] }, cai: { n: [22, -110, 0], k: [50, -60, 0], pe: [0.3, 0.72, 0, -0.4], pd: [0.1, 0.9, 0, -0.2] }, voo: { voa: 0.34, hr: [40, 38, 0], c: [44, 40, 0], n: [20, 16, 0], k: [10, 10, 0], ae: [86, 14, 0, 14], ad: [60, 0, 0, 14], env: 1.5, pe: [-0.5, 0.5, 0, 1], pd: [-0.56, 0.44, 0, 1] } }),
	coruja: como(CORVO, { pronto: { hr: [0, 2, 0], c: [0, 4, 0], n: [6, 4, 0], k: [20, 4, 8], ae: [6, 4, 0, 0], ad: [6, 4, 0, 0] }, golpe: { hp: [0.06, 0.34, 0], hr: [40, -20, 0], c: [44, -12, 0], n: [26, 10, 0], k: [12, 14, 0], ae: [88, 20, 0, 10], ad: [70, 6, 0, 10], env: 1.45, pe: [0.24, 0.4, 0, -0.5], pd: [0.14, 0.32, 0, -0.5] },
		fim: { hr: [0, 12, 0], c: [0, 18, 0], n: [4, 20, 0], k: [10, 18, -6] }, arma: { hp: [-0.06, -0.08, 0], hr: [44, -10, 0], c: [48, -12, 0], n: [30, -10, 0], k: [14, 2, 0], ae: [96, 14, 0, 6], ad: [78, 4, 0, 8], env: 1.35, pe: [0.06, 0, 0], pd: [-0.04, 0, 0] }, gesto: { hp: [0, 0.02, 0], hr: [40, 0, 0], c: [44, -4, 0], n: [38, 4, 0], k: [26, 8, 34], ae: [70, -10, 0, 6], ad: [70, -10, 0, 6], env: 1.4 }, vence: { n: [40, 0, 0], k: [96, -2, 0] }, voo: { voa: 0.36, hr: [44, 24, 0], c: [48, 22, 0], n: [30, 8, 0], k: [18, -4, 0], ae: [86, 12, 0, 12], ad: [64, 0, 0, 14], env: 1.6 } }),
	sapo: como(SAPO, {}),
	// The old one: it sleeps like a stone.
	sapao: como(SAPO, {
		dorme: { hp: [-0.03, -0.02, 0], hr: [0, 2, 0], c: [0, 6, 0], k: [0, 16, 0], j: -2, lingua: 0 } }),
	tecela: como(TECELA, {})
};
const CORPOS = { lobo: Fera, raposa: Fera, javali: Fera, urso: Fera, cervo: Fera, lince: Fera, uivante: Fera, corvo: Ave, garca: Ave, coruja: Ave, sapo: Sapo, sapao: Sapo, tecela: Aranha };

/** Whatever is between two poses. */
export function mix(a, b, t) {
	const o = {};
	for (const n of new Set([...Object.keys(a), ...Object.keys(b)])) {
		const [x, y] = [a[n], b[n]];
		if (Array.isArray(x) && Array.isArray(y)) o[n] = Array.from({ length: Math.max(x.length, y.length) }, (_, i) => (x[i] ?? 0) + ((y[i] ?? 0) - (x[i] ?? 0)) * t);
		else if (typeof x === 'number' || typeof y === 'number') o[n] = (x ?? 0) + ((y ?? 0) - (x ?? 0)) * t;
		else o[n] = (t < 0.5 ? x : y) ?? x ?? y;
	}
	return o;
}

/** Ribs: whatever belongs to the trunk is drawn in to the spine. */
function emagrece(skin, quanto) {
	const { position: p, skinIndex: si, skinWeight: sw } = skin.geometry.attributes;
	const nomes = skin.skeleton.bones.map((b) => b.name);
	const costas = V().setFromMatrixPosition(skin.skeleton.boneInverses[nomes.indexOf('Coluna1')].clone().invert());
	const volta = skin.bindMatrix.clone().invert();
	const v = V();
	for (let i = 0; i < p.count; i++) {
		let w = 0;
		for (let j = 0; j < 4; j++) if (/^(Raiz|Coluna[0-2])$/.test(nomes[si.getComponent(i, j)])) w += sw.getComponent(i, j);
		if (w < 0.02) continue;
		v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix);
		v.z *= 1 - quanto * w;
		if (v.y < costas.y) v.y += (costas.y - v.y) * quanto * 0.9 * w;
		v.applyMatrix4(volta);
		p.setXYZ(i, v.x, v.y, v.z);
	}
	// And the legs, to their bones.
	const junta = (n) => V().setFromMatrixPosition(skin.skeleton.boneInverses[nomes.indexOf(n)].clone().invert());
	const ossos = new Map();
	for (const l of ['FrenteE', 'FrenteD', 'TrasE', 'TrasD']) for (const k of [0, 1, 2]) ossos.set(nomes.indexOf(l + k), new THREE.Line3(junta(l + k), junta(l + (k + 1))));
	const perto = V();
	for (let i = 0; i < p.count; i++) for (let j = 0; j < 4; j++) {
		const o = ossos.get(si.getComponent(i, j));
		const w = sw.getComponent(i, j);
		if (!o || w < 0.02) continue;
		v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix);
		v.lerp(o.closestPointToPoint(v, true, perto), quanto * 0.62 * w).applyMatrix4(volta);
		p.setXYZ(i, v.x, v.y, v.z);
	}
	p.needsUpdate = true;
	skin.geometry.computeVertexNormals();
}

/** The toad's tongue: it comes out of the mouth and ends in a pad. */
function lingua() {
	const g = new THREE.Group();
	const fita = pinta(new THREE.CylinderGeometry(0.03, 0.045, 1, 6, 4).rotateZ(-Math.PI / 2).translate(0.5, 0, 0), '#c8596a', { feito: 'couro', mancha: 0.1 });
	const ponta = pinta(new THREE.IcosahedronGeometry(0.075, 1).scale(1.1, 0.7, 1.1), '#d96c7a', { feito: 'couro', mancha: 0.1 });
	const fundo = pinta(new THREE.IcosahedronGeometry(1, 1), '#5a1f2a', { feito: 'couro', mancha: 0.12 });
	fundo.material.side = THREE.DoubleSide;
	g.add(fita, ponta);
	return { g, fita, ponta, fundo };
}

/** arquivo: its model · pele: its texture, when it isn't the model's own · forma: which poses and which skeleton · alto: from the ground to
 *  the top, in meters · cresce: bones that grow, for a bigger head or bigger paws · magro: from 0 to 1. */
export async function bicho(quem, { arquivo = quem, pele = arquivo, forma, alto, cresce = {}, magro = 0, muda = {} }) {
	const [gltf, map] = await traz(arquivo, pele);
	const root = new THREE.Group();
	const chao = new THREE.Group();
	const body = gltf.scene;
	const bones = {};
	let skin;
	root.add(chao.add(body));
	body.traverse((o) => {
		if (o.isBone) bones[o.name] = o;
		if (o.isSkinnedMesh) skin = o;
	});
	map.flipY = false;
	map.colorSpace = THREE.SRGBColorSpace;
	map.anisotropy = 8;
	skin.material = new THREE.MeshLambertMaterial({ map });
	skin.frustumCulled = false;
	if (magro) emagrece(skin, magro);
	root.updateMatrixWorld(true);
	const caixa = new THREE.Box3().setFromBufferAttribute(skin.geometry.attributes.position).applyMatrix4(skin.matrixWorld);
	const u = alto / (caixa.max.y - caixa.min.y);
	body.scale.multiplyScalar(u);
	body.position.y = -caixa.min.y * u;
	root.updateMatrixWorld(true);
	const quadril = V();
	(bones.TrasE0 ?? bones.PernaE0 ?? bones.Raiz).getWorldPosition(quadril);
	const Forma = CORPOS[forma];
	const corpo = new Forma(root, bones, Forma === Fera || Forma === Ave ? quadril.y / 0.6 : u / 1.25);
	for (const [n, k] of Object.entries(cresce)) {
		if (!bones[n]) continue;
		bones[n].scale.multiplyScalar(k);
		if (/3$/.test(n) && corpo.at[n].y < 0.2 * alto) (corpo.sola ??= {})[n.slice(0, -1)] = corpo.at[n].y * (k - 1); // a bigger paw stands higher
	}
	const itens = {};
	let boca;
	if (forma === 'sapo' || forma === 'sapao') {
		const desce = forma === 'sapao' ? -0.033 : 0;
		boca = lingua();
		bones.Cabeca0.add(boca.g, boca.fundo);
		const inv = bones.Cabeca0.getWorldQuaternion(Q()).invert();
		const s = 1 / bones.Cabeca0.getWorldScale(V()).x;
		const onde = (x, y) => bones.Cabeca0.worldToLocal(body.localToWorld(V(x, y, 0)));
		boca.g.quaternion.copy(inv);
		boca.g.scale.setScalar(forma === 'sapao' ? s * 1.9 : s);
		boca.g.position.copy(onde(0.36, 0.135 + desce));
		boca.fundo.quaternion.copy(inv);
		boca.fundo.scale.set(0.12, 0.1, 0.2).multiplyScalar(s * u);
		boca.fundo.position.copy(onde(0.3, 0.12 + desce));
		itens.lingua = boca.g;
	}
	const poses = {};
	for (const [n, P] of Object.entries(POSES[forma])) poses[n] = { nome: n, sobe: 0, voa: 0, deita: 0, ...P, ...muda[n] };
	const eu = {
		quem, root, bones, itens, skin, corpo, poses, mix, alto,
		largo: (caixa.max.x - caixa.min.x) * u,
		poe(P) {
			chao.rotation.x = 0;
			chao.position.set(0, 0, 0);
			root.updateMatrixWorld(true);
			corpo.put(P);
			if (boca) {
				const l = P.lingua;
				boca.g.visible = l > 0.02;
				boca.fundo.visible = P.j > 3;
				boca.fita.scale.x = Math.max(0.01, l);
				boca.ponta.position.x = l;
			}
			const a = P.deita * rad;
			chao.rotation.x = a;
			chao.position.set(0, P.voa * alto * 0.62 + P.sobe, -Math.sin(a) * alto * 0.4);
			root.updateMatrixWorld(true);
		},
		larga() {
			root.removeFromParent();
			root.traverse((o) => o.geometry?.dispose());
			map.dispose();
			skin.material.dispose();
			skin.skeleton.dispose();
		}
	};
	// Beaten, it lies on the ground, however its body is.
	const v = V();
	const p = skin.geometry.attributes.position;
	for (const n of Object.keys(poses)) {
		const P = poses[n];
		if (!P.deita && !P.caido) continue;
		eu.poe(P);
		let y = 9;
		for (let i = 0; i < p.count; i += 3) y = Math.min(y, skin.localToWorld(skin.applyBoneTransform(i, v.fromBufferAttribute(p, i))).y);
		P.sobe = 0.004 - y;
	}
	eu.poe(poses.pronto);
	return eu;
}
