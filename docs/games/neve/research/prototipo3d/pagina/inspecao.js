// Examines the hero: the model, every pose of every movement, and how he moves, with whatever he has on (?roupa= &cabelo=
// &cor=). Nothing here is a matter of taste: each check measures something in meters, degrees or percent, at every frame,
// and says where and when it went wrong. What needs an eye goes to the photographs: every movement from all sides, both
// hands from close, the face.
import * as P3 from './personagem.js';
import { angle, asked, deg, exame, FPS, jpg, r2, r3, W } from './exame.js';
const { THREE, V, Q, rad, root, bones, sword, shield, corpo, HR, HL, MOVIMENTOS, ponha } = P3; P3.veste(Object.fromEntries(['roupa', 'cabelo', 'cor'].filter((k) => asked.get(k)).map((k) => [k, asked.get(k)])));

// ---- the checks: what each one means, its limit, and how bad it is to break it ----
const CHECKS = {
	avesso: ['modelo', 'Dá para ver o avesso da roupa ou da pele', '%', 0.35, 'aviso'],
	degenerados: ['modelo', 'Triângulos sem área', '%', 0.5, 'aviso'],
	normais: ['modelo', 'Triângulos com a luz virada para o lado errado', '%', 1, 'erro'],
	pesos: ['modelo', 'Vértices presos ao esqueleto de forma incompleta', '%', 0.1, 'erro'],
	sombra: ['modelo', 'Partes que não projetam sombra', '', 0, 'erro'],
	alca: ['modelo', 'O que ele segura não tem onde pegar', '', 0, 'erro'],
	cotovelo: ['pose', 'Cotovelo dobrado além do possível', '°', 150, 'erro'],
	joelho: ['pose', 'Joelho dobrado além do possível', '°', 145, 'erro'],
	joelho_lado: ['pose', 'Joelho apontando para longe da ponta do pé', '°', 50, 'erro'],
	ombro_torcido: ['pose', 'Braço torcido no ombro', '°', 115, 'aviso'],
	pulso: ['pose', 'Pulso quebrado', '°', 62, 'erro'],
	antebraco_torcido: ['pose', 'Antebraço torcido', '°', 95, 'erro'],
	pescoco: ['pose', 'Cabeça virada demais para o peito', '°', 78, 'erro'],
	cintura: ['pose', 'Peito virado demais para o quadril', '°', 55, 'erro'],
	alcance: ['pose', 'A mão ou o pé não chega onde a pose pede', 'cm', 2, 'erro'],
	espada_dedos: ['pose', 'Dedos longe do cabo da espada', 'cm', 4.2, 'erro'],
	espada_palma: ['pose', 'Cabo da espada fora da palma', 'cm', 3.5, 'erro'],
	escudo_dedos: ['pose', 'Dedos longe da alça do escudo', 'cm', 4.2, 'erro'],
	escudo_palma: ['pose', 'Alça do escudo fora da palma', 'cm', 3.5, 'erro'],
	escudo_braco: ['pose', 'Punho dobrado demais para segurar o escudo pelo centro', '°', 60, 'erro'],
	fio: ['animação', 'Golpe dado com a chapa da lâmina, não com o fio', '°', 40, 'erro'],
	escudo_dentro: ['pose', 'Escudo atravessando o corpo', 'cm', 2, 'erro'],
	emblema: ['pose', 'Sino do escudo deitado (em guarda ou na defesa)', '°', 32, 'erro'],
	lamina_corpo: ['pose', 'Lâmina atravessando o corpo', 'cm', 1.5, 'erro'],
	lamina_escudo: ['pose', 'Lâmina atravessando o escudo', 'cm', 1, 'erro'],
	braco_tronco: ['pose', 'Braço ou mão dentro do tronco', 'cm', 2.5, 'erro'],
	chao: ['pose', 'Pé dentro do chão', 'cm', 1.2, 'erro'],
	flutua: ['pose', 'Nenhum pé no chão', 'cm', 1.5, 'erro'],
	equilibrio: ['pose', 'Parado fora do próprio equilíbrio', 'cm', 7, 'erro'],
	rosto: ['pose', 'Rosto tapado para quem joga por tempo demais', 's', 0.2, 'erro'],
	cobertura: ['pose', 'Escudo sem cobrir o tronco na defesa', '%', 60, 'erro'],
	esticada: ['animação', 'Pele esticada como borracha', '×', 3, 'aviso'],
	tranco: ['animação', 'Junta que salta de um quadro para o outro', '°', 14, 'erro'],
	escorrega: ['animação', 'Pé no chão que desliza', 'cm', 4, 'erro'],
	volta: ['animação', 'Não termina onde a guarda começa', '°', 3, 'erro'],
	parada: ['animação', 'Em guarda, mas parece congelado', 'mm', 30, 'erro'],
	igual: ['animação', 'A silhueta mal se distingue da guarda', '%', 30, 'erro'],
	bracos_mortos: ['animação', 'Anda só da cintura para baixo', 'cm', 8, 'erro'],
	golpe_curto: ['animação', 'O golpe não chega longe na altura do peito', 'cm', 130, 'erro'],
	golpe_seco: ['animação', 'O golpe não dá tempo de ler (pausa depois do impacto)', 'ms', 80, 'aviso'],
	couro: ['modelo', 'Couro cabeludo aparecendo através do cabelo', '%', 0.6, 'erro'],
	rabo_corpo: ['pose', 'Rabo de cavalo atravessando a roupa', 'cm', 2.5, 'erro']
};
const least = new Set(['cobertura', 'parada', 'golpe_seco', 'igual', 'bracos_mortos', 'golpe_curto']); // these fail for being too little
const actor = { root, malhas: P3.malhas, linhas: P3.linhas, ponha, MOVIMENTOS, leva: [sword, shield], rested: () => { corpo.rested(); root.rotation.set(0, 0, 0); root.position.set(0, 0, 0); } }, X = exame(actor, CHECKS, least), { moves, note, NV, idx, bone, now, P, through, rested, canvas, shot } = X;

// ---- which part of the body each vertex belongs to ----
const partOf = (n) => (/Head|Neck|rabo/.test(n) ? 'cabeca' : /Left(Arm|ForeArm|Hand|Ombreira)/.test(n) ? 'bracoE' : /Right(Arm|ForeArm|Hand|Ombreira)/.test(n) ? 'bracoD' : /Left(UpLeg|Leg|Foot|Toe|Joelheira)/.test(n) ? 'pernaE' : /Right(UpLeg|Leg|Foot|Toe|Joelheira)/.test(n) ? 'pernaD' : 'tronco'), part = bone.map(partOf);
const tris = {}; for (let i = 0; i < idx.length; i += 3) (tris[part[idx[i]]] ??= []).push(idx[i], idx[i + 1], idx[i + 2]);
note('alca', [sword, shield].filter((o) => !o.userData.alca).length, 'modelo', 0);
/** How deep a point is inside a part of the body; 0 outside. */
function depth(p, list) { const far = p.clone().add(V(0.31, 3, 0.17)); if (through(p, far, list).length % 2 === 0) return 0; let d = 9; for (let i = 0; i < list.length; i += 9) { const j = list[i] * 3; d = Math.min(d, Math.hypot(now[j] - p.x, now[j + 1] - p.y, now[j + 2] - p.z)); } return d; }

// ---- each frame ----
const rest = corpo.rest, bw = (k) => bones[k].getWorldQuaternion(Q()), turned = (k) => bw(k).multiply(rest[k].clone().invert());
/** How much a turn twists around an axis. */
const twist = (q, ax) => deg(2 * Math.atan2(Math.abs(ax.x * q.x + ax.y * q.y + ax.z * q.z), Math.abs(q.w)));
const lineDist = (p, a, b) => { const d = b.clone().sub(a), t = THREE.MathUtils.clamp(p.clone().sub(a).dot(d) / d.lengthSq(), 0, 1); return p.distanceTo(a.clone().addScaledVector(d, t)); };
const handle = (o) => { const h = o.userData.alca; return h && [o.localToWorld(V(...h[0])), o.localToWorld(V(...h[1]))]; };
const SH = { R: 0.335, front: (r) => 0.075 * (1 - (r / 0.335) ** 2) + (r > 0.3 ? 0.012 : 0), back: (r) => (r > 0.3 ? -0.03 : -0.02 + 0.06 * (1 - (r / 0.335) ** 2)) };
const MASS = [['Head', 0.08], ['Spine1', 0.3], ['Hips', 0.2], ['LeftArm', 0.028], ['RightArm', 0.028], ['LeftForeArm', 0.026], ['RightForeArm', 0.03], ['LeftUpLeg', 0.05], ['RightUpLeg', 0.05], ['LeftLeg', 0.075], ['RightLeg', 0.075], ['LeftFoot', 0.03], ['RightFoot', 0.03]];
const JOINTS = ['Hips', 'Spine2', 'Head', 'LeftArm', 'LeftForeArm', 'LeftHand', 'RightArm', 'RightForeArm', 'RightHand', 'LeftUpLeg', 'LeftLeg', 'LeftFoot', 'RightUpLeg', 'RightLeg', 'RightFoot'];
const soles = { Left: [], Right: [] }; for (let i = 0; i < NV; i++) if (rested[i * 3 + 1] < 0.02) for (const s of ['Left', 'Right']) if (part[i] === (s === 'Left' ? 'pernaE' : 'pernaD')) soles[s].push(i);
const trunk = []; for (let i = 0; i < NV; i += 3) if (part[i] === 'tronco') trunk.push(i);
const pony = [], spot = V(); for (let i = 0; i < NV; i += 5) if (/rabo[23]/.test(bone[i])) pony.push(i); const cloth = X.parts[0], dressed = []; for (let i = 0; i < idx.length; i += 3) if (idx[i] < cloth.n && part[idx[i]] === 'tronco' && rested[idx[i] * 3 + 1] > 1.2) dressed.push(idx[i], idx[i + 1], idx[i + 2]); // the clothes come first
const torso = tris.tronco, all = Object.entries(tris).filter(([k]) => k !== 'bracoD').flatMap(([, l]) => l);

function measure(move, t, B) {
	const F = {}, n = (k, x, w) => note(k, x, move, t, w);
	const chest = turned('Spine2'), hips = turned('Hips'), base = root.getWorldQuaternion(Q());
	for (const [s, k] of [['Left', 'E'], ['Right', 'D']]) {
		const sh = W(bones[s + 'Arm']), el = W(bones[s + 'ForeArm']), wr = W(bones[s + 'Hand']), up = el.clone().sub(sh), fo = wr.clone().sub(el); n('cotovelo', angle(up, fo), el);
		const H = s === 'Left' ? HL : HR, hq = bw(s + 'Hand'), al = H.along.clone().applyQuaternion(hq); n('pulso', angle(al, fo), wr);
		const a0 = corpo.at[s + 'ForeArm'].clone().sub(corpo.at[s + 'Arm']).normalize(), f0 = corpo.at[s + 'Hand'].clone().sub(corpo.at[s + 'ForeArm']).normalize();
		n('ombro_torcido', twist(chest.clone().invert().multiply(turned(s + 'Arm')), a0), sh); n('antebraco_torcido', twist(turned(s + 'ForeArm').invert().multiply(turned(s + 'Hand')), f0), wr);
		const hp = W(bones[s + 'UpLeg']), kn = W(bones[s + 'Leg']), an = W(bones[s + 'Foot']), toe = W(bones[s + 'ToeBase']); n('joelho', angle(kn.clone().sub(hp), an.clone().sub(kn)), kn);
		const bow = kn.clone().sub(hp.clone().lerp(an, 0.5)).setY(0), ft = toe.clone().sub(an).setY(0); if (bow.length() > 0.05) n('joelho_lado', angle(bow, ft), kn);
		// Inside the trunk: the wrist, the middle of the forearm, the knuckles.
		let d = 0, at = null; for (const p of [wr, el.clone().lerp(wr, 0.5), W(bones[s + 'HandMiddle1'])]) { const x = depth(p, torso); if (x > d) { d = x; at = p; } } n('braco_tronco', d * 100, at ?? wr);
		let low = 9; for (const i of soles[s]) low = Math.min(low, now[i * 3 + 1]); F[s] = { low, at: an.clone().lerp(toe, 0.5), an, toe }; n('chao', Math.max(0, -low) * 100, an);
	}
	n('flutua', Math.max(0, Math.min(F.Left.low, F.Right.low)) * 100, F.Left.an);
	const rel = chest.clone().invert().multiply(turned('Head')); n('pescoco', angle(V(1, 0, 0).applyQuaternion(chest), V(1, 0, 0).applyQuaternion(turned('Head'))), W(bones.Head)); n('cintura', angle(V(1, 0, 0).applyQuaternion(hips), V(1, 0, 0).applyQuaternion(chest)), W(bones.Spine1));
	if (move !== 'andar') for (const s of ['Left', 'Right']) n('alcance', corpo.short[s] * 100, W(bones[s + 'Foot']));
	if (move !== 'andar') for (const [k, T] of [['RightHand', B.rn], ['LeftHand', B.ln]]) n('alcance', root.localToWorld(V(...T)).distanceTo(W(bones[k])) * 100, W(bones[k]));

	// What the hands hold.
	for (const [name, o, s, H] of [['espada', sword, 'Right', HR], ['escudo', shield, 'Left', HL]]) {
		const h = handle(o), hq = bw(s + 'Hand'), knuckles = W(bones[s + 'HandIndex1']).add(W(bones[s + 'HandPinky1'])).multiplyScalar(0.5), palm = knuckles.clone().lerp(W(bones[s + 'Hand']), 0.3).addScaledVector(H.palm.clone().applyQuaternion(hq), 0.022);
		if (!h) { n(name + '_dedos', 99, palm); n(name + '_palma', 99, palm); continue; }
		let far = 0, at = palm; for (const f of ['Index', 'Middle', 'Ring', 'Pinky', 'Thumb']) { const tip = bones[`${s}Hand${f}4`] ?? bones[`${s}Hand${f}3`], x = lineDist(W(tip), ...h); if (x > far) { far = x; at = W(tip); } } n(name + '_dedos', far * 100, at); n(name + '_palma', lineDist(palm, ...h) * 100, palm);
	}
	// The shield against the arm that carries it, and against everything else.
	{
		const nor = V(0, 0, 1).applyQuaternion(shield.getWorldQuaternion(Q())), el = W(bones.LeftForeArm), wr = W(bones.LeftHand), fo = wr.clone().sub(el).normalize(); n('escudo_braco', angle(fo, nor), wr);
		// Whatever goes through the board: how far from its rim. A thin board hides how deep a point is, not where it was crossed.
		let deep = 0, at = null; const m = shield.matrixWorld.clone().invert(), e = m.elements, q = V(), side = new Float32Array(NV), rr = new Float32Array(NV); for (let i = 0; i < NV; i++) { const x = now[i * 3], y = now[i * 3 + 1], z = now[i * 3 + 2], a = e[0] * x + e[4] * y + e[8] * z + e[12], b = e[1] * x + e[5] * y + e[9] * z + e[13], c = e[2] * x + e[6] * y + e[10] * z + e[14], r = Math.hypot(a, b); rr[i] = r; side[i] = Math.abs(c) > 0.2 ? NaN : c - (SH.front(Math.min(r, SH.R)) + SH.back(Math.min(r, SH.R))) / 2; }
		for (let i = 0; i < idx.length; i += 3) { const a = idx[i], b = idx[i + 1], c = idx[i + 2], r = Math.min(rr[a], rr[b], rr[c]); if (r > SH.R - 0.005) continue; const lo = Math.min(side[a], side[b], side[c]), hi = Math.max(side[a], side[b], side[c]); if (lo < 0 && hi > 0 && SH.R - r > deep) { deep = SH.R - r; at = P(a); } } n('escudo_dentro', deep * 100, at ?? wr);
		if (move === 'guarda' || (move === 'defender' && t > 0.1 && t < 1.2)) { const u = V(0, 1, 0).applyQuaternion(shield.getWorldQuaternion(Q())), y = V(0, 1, 0).addScaledVector(nor, -nor.y).normalize(); n('emblema', angle(u, y), W(shield)); }
		if (move === 'defender' && t > 0.15 && t < 0.9) { let c = 0; for (const i of trunk) { q.fromArray(now, i * 3); const p = shield.worldToLocal(q.clone()), dir = V(1, 0, 0).applyQuaternion(base).transformDirection(m); const k = -p.z / dir.z; if (dir.z > 0 ? k > 0 : false) { const x = p.x + dir.x * k, y = p.y + dir.y * k; if (Math.hypot(x, y) < SH.R) c++; } } n('cobertura', (100 * c) / trunk.length, W(shield)); }
	}
	{ // The blade: how much of it is inside something.
		const [y0, y1] = sword.userData.lamina, a = sword.localToWorld(V(0, y0, 0)), b = sword.localToWorld(V(0, y1, 0)), len = a.distanceTo(b), hit = through(a, b, all); let inside = 0; for (let i = 0; i + 1 < hit.length; i += 2) inside += hit[i + 1] - hit[i]; if (hit.length === 1) inside = 1 - hit[0]; n('lamina_corpo', inside * len * 100, hit.length ? a.clone().lerp(b, hit[0]) : a);
		let c = 0, at = a; for (let k = 0; k <= 60; k++) { const p = a.clone().lerp(b, k / 60), q = shield.worldToLocal(p.clone()), r = Math.hypot(q.x, q.y); if (r < SH.R && q.z < SH.front(r) && q.z > SH.back(r)) { c++; at = p; } } n('lamina_escudo', (c / 60) * len * 100, at);
	}
	// Balance: where his weight falls, against the feet that carry it.
	const com = V(); let mass = 0; for (const [k, m] of MASS) { com.addScaledVector(W(bones[k]), m); mass += m; } com.divideScalar(mass); F.com = com;
	const feet = ['Left', 'Right'].filter((s) => F[s].low < 0.03).flatMap((s) => { const d = F[s].toe.clone().sub(F[s].an).setY(0).normalize(), side = V(-d.z, 0, d.x), a = F[s].an, z = F[s].toe; return [a.clone().addScaledVector(d, -0.06).addScaledVector(side, 0.045), a.clone().addScaledVector(d, -0.06).addScaledVector(side, -0.045), z.clone().addScaledVector(d, 0.09).addScaledVector(side, 0.05), z.clone().addScaledVector(d, 0.09).addScaledVector(side, -0.05)]; }); F.out = feet.length ? outside(com, feet) : 0;
	X.stretch(move, t);
	{ // The ponytail, against the clothes.
		let d = 0, at = null; for (const i of pony) { P(i, spot); const x = depth(spot, dressed); if (x > d) { d = x; at = spot.clone(); } } n('rabo_corpo', d * 100, at ?? W(bones.Head));
	}
	F.q = Object.fromEntries(JOINTS.map((k) => [k, bw(k)])); F.w = Object.fromEntries(JOINTS.map((k) => [k, W(bones[k])])); F.tip = sword.localToWorld(V(0, sword.userData.lamina[1], 0)); F.chest = W(bones.Spine2); F.edge = V(1, 0, 0).applyQuaternion(sword.getWorldQuaternion(Q())); F.blade = V(0, 1, 0).applyQuaternion(sword.getWorldQuaternion(Q())); F.trail = B.trail; F.hand = root.worldToLocal(W(bones.RightHand)).x; return F;
}
/** How far a point is outside of the shape around others, on the ground. */
function outside(p, pts) {
	const s = pts.map((q) => [q.x, q.z]).sort((a, b) => a[0] - b[0] || a[1] - b[1]), cr = (o, a, b) => (a[0] - o[0]) * (b[1] - o[1]) - (a[1] - o[1]) * (b[0] - o[0]), half = (l) => { const h = []; for (const q of l) { while (h.length > 1 && cr(h.at(-2), h.at(-1), q) <= 0) h.pop(); h.push(q); } h.pop(); return h; }, hull = [...half(s), ...half([...s].reverse())];
	let d = 9, ins = true; for (let i = 0; i < hull.length; i++) { const a = hull[i], b = hull[(i + 1) % hull.length], q = [p.x, p.z]; if (cr(a, b, q) < 0) ins = false; const dx = b[0] - a[0], dy = b[1] - a[1], t = THREE.MathUtils.clamp(((q[0] - a[0]) * dx + (q[1] - a[1]) * dy) / (dx * dx + dy * dy || 1), 0, 1); d = Math.min(d, Math.hypot(q[0] - a[0] - dx * t, q[1] - a[1] - dy * t)); } return ins ? 0 : d;
}

// ---- how much of the face whoever plays can see, and the scalp nobody should ----
const headPart = X.parts.find((p) => p.mesh === P3.cabeca), hairPart = X.parts.find((p) => Object.values(P3.cabelos).includes(p.mesh)); for (const p of X.parts) p.geo.setAttribute('mark', new THREE.BufferAttribute(new Float32Array(p.n), 1));
const mark = headPart.geo.attributes.mark, facing = headPart.geo.attributes.inkW; for (let i = 0; i < headPart.n; i++) mark.setX(i, facing.getX(i) < 0.5 ? 1 : 0);
function faceSeen() {
	const h = W(bones.Head).add(V(0, 0.1, 0)), others = X.parts.filter((p) => p !== headPart && p !== hairPart), red = (q) => { let c = 0; for (let i = 0; i < q.length; i += 4) if (q[i] > 128) c++; return c; }; X.aim(h, 0, 0, 0.5, 1); X.wear(X.marked); P3.linhas(false); P3.ground.visible = false; for (const p of others) p.mesh.visible = false; X.carried(false); const whole = X.look(red); for (const p of others) p.mesh.visible = true; const keep = [sword, shield].map((o) => o.children[0].material); [sword, shield].forEach((o) => { o.visible = true; o.children[0].material = dark; o.children[1].visible = false; }); const seen = X.look(red);
	[sword, shield].forEach((o, i) => { o.children[0].material = keep[i]; o.children[1].visible = true; }); X.wear(null); P3.linhas(true); P3.ground.visible = true; return whole ? (100 * seen) / whole : 0;
}
const dark = new THREE.MeshBasicMaterial({ color: '#000', side: THREE.DoubleSide });
if (hairPart) { // Skin that has hair right over it: from no side may it be seen.
	actor.rested(); root.updateMatrixWorld(true); X.bend(); const list = []; for (let i = 0; i < idx.length; i += 3) if (idx[i] >= hairPart.from && idx[i] < hairPart.from + hairPart.n) list.push(idx[i], idx[i + 1], idx[i + 2]); const had = mark.array.slice(), mid = W(bones.Head).add(V(0, 0.13, 0)); let covered = 0;
	for (let i = 0; i < headPart.n; i++) { const p = P(headPart.from + i), out = p.clone().sub(mid).normalize(), yes = p.y > mid.y - 0.06 && !(p.x > mid.x + 0.015 && p.y < mid.y + 0.085) && through(p.clone().addScaledVector(out, 0.0005), p.clone().addScaledVector(out, 0.05), list).length && ['x', 'z'].every((k) => [-1, 1].every((s) => through(p.clone().addScaledVector(out, 0.0005), p.clone().addScaledVector(out, 0.05).add(V(k === 'x' ? s * 0.02 : 0, 0, k === 'z' ? s * 0.02 : 0)), list).length)); mark.setX(i, yes ? 1 : 0); covered += yes; }
	mark.needsUpdate = true; for (const [m, t] of [['guarda', 0], ['atacar', 0.42], ['apanhar', 0.1]]) { ponha(m, t); note('couro', X.red(X.marked, W(bones.Head).add(V(0, 0.1, 0)), 0.5)[0], m, t, W(bones.Head).add(V(0, 0.2, 0))); } X.notes.pele_coberta = covered; mark.array.set(had); mark.needsUpdate = true;
}
const wrongSide = (m, t) => X.wrongSide(m, t, V(root.position.x, 0.95, root.position.z), 2.1);

// ---- all of it ----
const times = {}; 
for (const m of moves) {
	const D = MOVIMENTOS[m], frames = Math.round(D * FPS), L = []; let hid = 0;
	for (let f = 0; f <= frames; f++) { const t = f / FPS, B = ponha(m, t); X.bend(); const F = measure(m, r3(t), B); F.t = r3(t); if (f % 12 === 0) wrongSide(m, r3(t)); if (f % 2 === 0) { hid = 100 - faceSeen() > 50 ? hid + 2 / FPS : 0; note('rosto', hid, m, r3(t), W(bones.Head)); } L.push(F); }
	// From one frame to the next.
	X.jolts(L, JOINTS, m);
	for (let f = 1; f < L.length; f++) {
		const a = L[f - 1], b = L[f];
		if (b.trail && a.tip.distanceTo(b.tip) * FPS > 9) { const v = b.tip.clone().sub(a.tip); v.addScaledVector(b.blade, -v.dot(b.blade)); const x = angle(v, b.edge); note('fio', Math.min(x, 180 - x), m, b.t, b.tip); }
		b.still = b.com.distanceTo(a.com) * FPS < 0.25; b.run = b.still && b.out * 100 > CHECKS.equilibrio[3] ? (a.run ?? 0) + 1 : 0; // off balance for an instant is how a body moves; staying there isn't
		if (m !== 'andar') note('equilibrio', b.run > 10 ? b.out * 100 : 0, m, b.t, b.com);
	}
	// A foot on the ground stays where it is. Walking in place, the ground moves under him instead.
	if (m !== 'andar') for (const s of ['Left', 'Right']) { let from = null; for (const F of L) { const on = F[s].low < 0.012; if (on && !from) from = F; else if (!on) from = null; if (on) note('escorrega', F[s].at.clone().sub(from[s].at).setY(0).length() * 100, m, F.t, F[s].at); } }
	if (m !== 'andar' && m !== 'guarda') { ponha('guarda', 0, 0, true); let d = 0, at; for (const k of JOINTS) { const x = deg(bw(k).angleTo(L.at(-1).q[k])); if (x > d) { d = x; at = W(bones[k]); } } note('volta', d, m, L.at(-1).t, at); }
	// What the tip of the sword and the shield do while he breathes: it has to be seen from the game's distance.
	if (m === 'guarda') { let most = 0; for (const F of L) most = Math.max(most, F.tip.distanceTo(L[0].tip)); note('parada', most * 1000, m, 0); }
	if (m === 'andar') { let lo = 9, hi = -9; for (const F of L) { lo = Math.min(lo, F.hand); hi = Math.max(hi, F.hand); } note('bracos_mortos', (hi - lo) * 100, m, 0); }
	if (m === 'atacar') { let far = 0, when = 0; for (const F of L) if (F.t < 0.7 && F.tip.y > 0.95 && F.tip.y < 1.6 && F.tip.x > far) { far = F.tip.x; when = F.t; } note('golpe_curto', far * 100, m, when); }
	// Seen from the game, at its clearest moment, a movement is a different drawing from the guard.
	if (m !== 'guarda' && m !== 'andar') X.clear(m, V(0, 1, 0), 2.7);
	const speed = L.map((F, i) => (i ? F.tip.distanceTo(L[i - 1].tip) * FPS : 0)), peak = speed.indexOf(Math.max(...speed)); times[m] = { segundos: r2(D), ponta_da_espada_m_s: r2(speed[peak]), no_instante: L[peak].t };
	if (m === 'atacar') { const go = speed.findIndex((x, i) => i > 6 && x > 4 && speed[i + 1] > 4), stop = speed.findIndex((x, i) => i > peak && x < 1.2), rest = (() => { let best = 0, n = 0; for (let i = peak; i < speed.length && L[i].t < L[peak].t + 0.6; i++) { n = speed[i] < 1.2 ? n + 1 : 0; best = Math.max(best, n); } return best; })(); /* the longest rest between the impact and going back */ Object.assign(times[m], { preparo_ms: Math.round(L[Math.max(0, go)].t * 1000), golpe_ms: Math.round((L[stop].t - L[go].t) * 1000), pausa_ms: Math.round((rest / FPS) * 1000) }); note('golpe_seco', times[m].pausa_ms, m, L[stop].t); }
}

// ---- photographs ----
const ANGLES = [[0, 'jogo'], [60, 'de frente'], [-60, 'pelas costas'], [180, 'do outro lado']], KEY = { guarda: [0, 0.85, 1.7, 2.55], atacar: [0.12, 0.29, 0.37, 0.42, 0.47, 0.6, 1], defender: [0.08, 0.3, 0.45, 0.62, 0.9, 1.2], apanhar: [0.04, 0.1, 0.25, 0.45, 0.7, 0.95], vencer: [0.2, 0.36, 0.5, 0.72, 1.1, 2], andar: [0, 0.2, 0.4, 0.6, 0.8, 1] };
for (const m of moves) { const T = KEY[m], w = 300, h = 300, [c, g] = canvas(w * T.length, h * 4); T.forEach((t, i) => ANGLES.forEach(([a, name], j) => { ponha(m, t); shot(g, i * w, j * h, w, h, V(root.position.x + 0.12, 1.12, root.position.z), a, 4, 2.75, `${name} ${t}s`); })); await jpg(c, `mov-${m}.jpg`); }
{ // Both hands from close, all around, in the poses that matter.
	const at = [['guarda', 0], ['atacar', 0.29], ['atacar', 0.42], ['defender', 0.3], ['apanhar', 0.1]].filter(([m]) => moves.includes(m)); for (const [s, name] of [['Left', 'escudo'], ['Right', 'espada']]) { const [c, g] = canvas(6 * 240, at.length * 240); at.forEach(([m, t], j) => [0, 60, 120, 180, 240, 300].forEach((a, i) => { ponha(m, t); shot(g, i * 240, j * 240, 240, 240, W(bones[s + 'HandMiddle1']), a, 12, 0.5, `${m} ${t}s ${a}°`); })); await jpg(c, `maos-${name}.jpg`); }
}
{ const [c, g] = canvas(6 * 240, 4 * 300); [['guarda', 0], ['atacar', 0.42], ['apanhar', 0.1], ['vencer', 1]].forEach(([m, t], j) => [-90, -45, 0, 45, 90, 180].forEach((a, i) => { ponha(m, t); shot(g, i * 240, j * 300, 240, 300, W(bones.Head).add(V(0, 0.08, 0)), a - (j ? 0 : 0), 3, 0.5, `${m} ${a}°`); })); await jpg(c, 'rosto.jpg'); }
{ // The model at rest: bare clay, then as it is.
	const [c, g] = canvas(6 * 240, 2 * 420), clay = X.parts.map((p) => new THREE.MeshNormalMaterial({ side: THREE.DoubleSide })); [0, 60, 120, 180, 240, 300].forEach((a, i) => [0, 1].forEach((j) => { actor.rested(); X.carried(false); X.wear(j ? null : clay); P3.linhas(!!j); root.updateMatrixWorld(true); shot(g, i * 240, j * 420, 240, 420, V(0, 0.95, 0), a, 2, 2.05, `${j ? 'pintado' : 'forma'} ${a}°`); })); X.carried(true); X.wear(null); P3.linhas(true); await jpg(c, 'modelo.jpg');
}
await X.failures(() => V(root.position.x, 0.98, root.position.z), 2.4); await X.finish(times);
