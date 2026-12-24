// Examines the wolf: the same measures as the hero's where they make sense for four legs, and its own: a mouth that
// really opens and shuts, a bite that gets there, time in the air.
import * as L3 from './lobo.js';
import * as P3 from './personagem.js';
import { angle, deg, exame, FPS, jpg, r2, r3, W } from './exame.js';
const { THREE, V, Q } = P3, { root, bones, fera, LEGS, soles, MOVIMENTOS, ponha } = L3; root.updateMatrixWorld(true); P3.root.visible = false; for (const o of P3.scene.children) if (o.isMesh && o !== P3.ground && !o.isSkinnedMesh && o.geometry.type === 'PlaneGeometry') o.visible = false; L3.mostra(true);
const CHECKS = {
	avesso: ['modelo', 'Dá para ver o avesso do pelo', '%', 0.6, 'aviso'], degenerados: ['modelo', 'Triângulos sem área', '%', 0.5, 'aviso'], normais: ['modelo', 'Triângulos com a luz virada para o lado errado', '%', 1, 'erro'], pesos: ['modelo', 'Vértices presos ao esqueleto de forma incompleta', '%', 0.1, 'erro'], sombra: ['modelo', 'Partes que não projetam sombra', '', 0, 'erro'],
	dobra_frente: ['pose', 'Cotovelo da pata da frente dobrado além do possível', '°', 125, 'erro'], dobra_tras: ['pose', 'Joelho da pata de trás dobrado além do possível', '°', 130, 'erro'], pescoco: ['pose', 'Pescoço quebrado (um osso para o outro)', '°', 48, 'erro'], coluna: ['pose', 'Coluna quebrada (um osso para o outro)', '°', 26, 'erro'], rabo: ['pose', 'Rabo quebrado (um osso para o outro)', '°', 45, 'erro'],
	alcance: ['pose', 'A pata não chega onde a pose pede', 'cm', 2.5, 'erro'], chao: ['pose', 'Pata dentro do chão', 'cm', 1.4, 'erro'], corpo_chao: ['pose', 'Barriga, cabeça ou rabo dentro do chão', 'cm', 0.5, 'erro'], voo: ['pose', 'Nenhuma pata no chão por tempo demais', 's', 0.42, 'erro'], equilibrio: ['pose', 'Parado fora do próprio equilíbrio', 'cm', 8, 'erro'],
	esticada: ['animação', 'Pele esticada como borracha', '×', 3, 'aviso'], tranco: ['animação', 'Junta que salta de um quadro para o outro', '°', 14, 'erro'], escorrega: ['animação', 'Pata no chão que desliza', 'cm', 4, 'erro'], volta: ['animação', 'Não termina onde a guarda começa', '°', 3, 'erro'], parada: ['animação', 'Em guarda, mas parece congelado', 'mm', 30, 'erro'], igual: ['animação', 'A silhueta mal se distingue da guarda', '%', 28, 'erro'],
	boca: ['animação', 'A boca não abre e fecha na mordida', '°', 40, 'erro'], mordida: ['animação', 'A mordida não chega no herói', 'cm', 12, 'erro']
}, least = new Set(['parada', 'igual', 'boca']);
const actor = { root, malhas: L3.malhas, linhas: L3.linhas, ponha, MOVIMENTOS, leva: [], rested: () => { fera.rested(); root.rotation.set(0, 0, 0); root.position.set(0, 0, 0); } }, X = exame(actor, CHECKS, least), { note, now, NV, bone } = X, JOINTS = Object.keys(bones).filter((b) => !/3$|Rabo[2345]|Ombro/.test(b));
const chain = (list) => list.slice(1).map((b, i) => [list[i], b]), NECK = chain(['Coluna3', 'Cabeca0', 'Cabeca1', 'Cabeca2']), BACK = [...chain(['Raiz', 'Coluna0', 'Coluna1', 'Coluna2'])], TAIL = chain(['Rabo0', 'Rabo1', 'Rabo2', 'Rabo3', 'Rabo4', 'Rabo5']), turned = (k) => bones[k].getWorldQuaternion(Q()).multiply(fera.rest[k].clone().invert()), paws = {}; for (const [k, l] of Object.entries(soles)) paws[k] = l;
const bellies = []; for (let i = 0; i < NV; i += 2) if (!/Frente|Tras/.test(bone[i])) bellies.push(i);
/** Where a hero stands on guard, or behind his shield: what the teeth have to reach. */
const HERO = 0.5;
function measure(move, t) {
	const F = { t }, n = (k, x, w) => note(k, x, move, t, w), feet = []; let up = true;
	for (const [k, name, way] of LEGS) {
		const [a, b, c, d] = [0, 1, 2, 3].map((i) => W(bones[name + i])); n(way < 0 ? 'dobra_frente' : 'dobra_tras', angle(b.clone().sub(a), c.clone().sub(b)), b); if (move !== 'andar') n('alcance', fera.short[name] * 100, c);
		let low = 9; for (const i of paws[k]) low = Math.min(low, now[i * 3 + 1]); n('chao', Math.max(0, -low) * 100, d); F[k] = { low, at: d }; if (low < 0.02) { up = false; feet.push(d); }
	}
	F.up = up; let low = 9, at = 0; for (const i of bellies) if (now[i * 3 + 1] < low) { low = now[i * 3 + 1]; at = i; } n('corpo_chao', Math.max(0, -low) * 100, X.P(at));
	for (const [list, key] of [[NECK, 'pescoco'], [BACK, 'coluna'], [TAIL, 'rabo']]) for (const [a, b] of list) n(key, deg(turned(a).angleTo(turned(b))), W(bones[b]));
	const com = W(bones.Raiz).setY(0).multiplyScalar(0).addScaledVector(W(bones.TrasE0).lerp(W(bones.TrasD0), 0.5), 0.4).addScaledVector(W(bones.Coluna2), 0.4).addScaledVector(W(bones.Cabeca2), 0.2); F.com = com; F.out = feet.length > 1 ? Math.max(0, Math.min(...feet.map((p) => p.x)) - com.x - 0.06, com.x - Math.max(...feet.map((p) => p.x)) - 0.06) : 0;
	X.stretch(move, t); F.q = Object.fromEntries(JOINTS.map((k) => [k, bones[k].getWorldQuaternion(Q())])); F.w = Object.fromEntries(JOINTS.map((k) => [k, W(bones[k])])); F.jaw = deg(turned('Mandibula').angleTo(turned('Cabeca2'))) * Math.sign(L3.pose(move, t).j ?? 0); F.nose = W(bones.Cabeca3); let x = 9; for (let i = 0; i < NV; i += 1) if (bone[i] === 'Cabeca3' || bone[i] === 'Mandibula') x = Math.min(x, now[i * 3]); F.muzzle = x; return F;
}
const times = {};
for (const m of X.moves) {
	const D = MOVIMENTOS[m], frames = Math.round(D * FPS), L = []; let air = 0;
	for (let f = 0; f <= frames; f++) { const t = r3(f / FPS); ponha(m, f / FPS); X.bend(); const F = measure(m, t); air = F.up ? air + 1 / FPS : 0; note('voo', air, m, t, F.nose); if (f % 12 === 0) X.wrongSide(m, t, V(root.position.x, 0.65, root.position.z), 1.9); L.push(F); }
	X.jolts(L, JOINTS, m); let off = 0; for (let f = 1; f < L.length; f++) { off = L[f].com.distanceTo(L[f - 1].com) * FPS < 0.25 && L[f].out * 100 > CHECKS.equilibrio[3] ? off + 1 : 0; if (m !== 'andar') note('equilibrio', off > 10 ? L[f].out * 100 : 0, m, L[f].t, L[f].com); }
	if (m !== 'andar') for (const [k] of LEGS) { let from = null; for (const F of L) { const on = F[k].low < 0.012; if (on && !from) from = F; else if (!on) from = null; if (on) note('escorrega', F[k].at.clone().sub(from[k].at).setY(0).length() * 100, m, F.t, F[k].at); } }
	if (m !== 'andar' && m !== 'guarda') { ponha('guarda', 0, 0, true); let d = 0, at; for (const k of JOINTS) { const x = deg(bones[k].getWorldQuaternion(Q()).angleTo(L.at(-1).q[k])); if (x > d) { d = x; at = W(bones[k]); } } note('volta', d, m, L.at(-1).t, at); }
	if (m === 'guarda') note('parada', Math.max(...L.map((F) => F.nose.distanceTo(L[0].nose))) * 1000, m, 0);
	if (m === 'atacar') { const j = L.map((F) => F.jaw), wide = j.indexOf(Math.max(...j)), after = j.slice(wide), near = L.reduce((a, F) => (F.muzzle < a.muzzle ? F : a)); note('boca', Math.max(...j) - Math.min(...after), m, L[wide].t, L[wide].nose); note('mordida', Math.max(0, near.muzzle - HERO) * 100, m, near.t, near.nose); times[m] = { boca_aberta_no_instante: L[wide].t, focinho_mais_perto_m: r2(near.muzzle), no_instante: near.t }; }
	if (m !== 'guarda' && m !== 'andar') X.clear(m, V(1.75, 0.8, 0), 2.6); (times[m] ??= {}).segundos = r2(D);
}
// ---- photographs ----
const ANGLES = [[0, 'jogo'], [-60, 'de frente'], [60, 'por trás'], [180, 'do outro lado']], KEY = { guarda: [0, 0.85, 1.7, 2.55], atacar: [0.12, 0.3, 0.38, 0.43, 0.5, 0.6, 0.72, 1.02], apanhar: [0.04, 0.1, 0.22, 0.4, 0.65], uivar: [0.35, 0.7, 1.25, 1.9, 2.3], andar: [0, 0.3, 0.6, 0.9, 1.2, 1.5] };
for (const m of X.moves) { const T = KEY[m], w = 340, h = 280, [c, g] = X.canvas(w * T.length, h * 4); T.forEach((t, i) => ANGLES.forEach(([a, name], j) => { ponha(m, t); X.shot(g, i * w, j * h, w, h, V(root.position.x, 0.68, root.position.z), a, 5, 1.95, `${name} ${t}s`); })); await jpg(c, `mov-${m}.jpg`); }
{ const [c, g] = X.canvas(6 * 300, 5 * 300); [['guarda', 0], ['atacar', 0.43], ['atacar', 0.62], ['apanhar', 0.1], ['uivar', 1.3]].forEach(([m, t], j) => [0, -30, -60, -90, 45, 180].forEach((a, i) => { ponha(m, t); X.shot(g, i * 300, j * 300, 300, 300, W(bones.Cabeca2).add(V(-0.06, -0.04, 0)), a, 4, 0.72, `${m} ${t}s ${a}°`); })); await jpg(c, 'rosto.jpg'); }
{ const [c, g] = X.canvas(6 * 300, 2 * 300), clay = [new THREE.MeshNormalMaterial({ side: THREE.DoubleSide })]; [0, 60, 120, 180, 240, 300].forEach((a, i) => [0, 1].forEach((j) => { actor.rested(); root.rotation.y = a * Math.PI / 180; X.wear(j ? null : clay); L3.linhas(!!j); root.updateMatrixWorld(true); X.shot(g, i * 300, j * 300, 300, 300, V(0, 0.62, 0), 0, 4, 1.8, `${j ? 'pintado' : 'forma'} ${a}°`); })); X.wear(null); L3.linhas(true); await jpg(c, 'modelo.jpg'); }
await X.failures(() => V(root.position.x, 0.68, root.position.z), 2.0); await X.finish(times);
