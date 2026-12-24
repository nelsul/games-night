// The workshop: a hero to dress, and a wolf to fight. The same scene can be seen as it is painted in the game today.
import * as P3 from './personagem.js';
import * as L3 from './lobo.js';
const { THREE, V, rad, renderer, scene, camera, sun, INK, sword, CORES, usa } = P3, $ = (id) => document.getElementById(id), quiet = matchMedia('(prefers-reduced-motion: reduce)').matches;
const pic = async (f) => { const i = new Image(); i.src = f; await i.decode(); return i; }, [folhas, bento, lobo] = await Promise.all([(await fetch('cena/poses.json')).json(), pic('cena/heroi-bento.webp'), pic('cena/inimigo-lobo_claro.webp')]);

// ---- the fight: who does what, and when ----
// Each scene is a line of movements for each one: [when it starts, movement]. The blow of one is what the other suffers.
const CENAS = {
	atacar: { nome: 'Atacar', heroi: [[0, 'atacar']], lobo: [[0.4, 'apanhar']] }, defender: { nome: 'Defender', heroi: [[0.06, 'defender']], lobo: [[0, 'atacar']] }, apanhar: { nome: 'Apanhar', heroi: [[0.47, 'apanhar']], lobo: [[0, 'atacar']] }, vencer: { nome: 'Vencer', heroi: [[0, 'vencer']], lobo: [] }, uivar: { nome: 'Uivar', heroi: [], lobo: [[0, 'uivar']] }, andar: { nome: 'Andar', heroi: [[0, 'andar']], lobo: [[0, 'andar']], roda: true },
	luta: { nome: 'Luta', heroi: [[0.2, 'atacar'], [2.36, 'defender'], [4.5, 'atacar'], [6.97, 'apanhar'], [8.3, 'atacar'], [9.9, 'vencer']], lobo: [[0.6, 'apanhar'], [2.3, 'atacar'], [4.9, 'apanhar'], [6.5, 'atacar'], [8.7, 'apanhar'], [9.9, 'uivar']], fim: 12.6 }
};
const at = (list, t, D) => { let r = ['guarda', null]; for (const [from, m] of list) if (t >= from && (m === 'andar' || t < from + D[m])) r = [m, t - from]; return r; }, long = (c) => c.fim ?? Math.max(0, ...c.heroi.map(([a, m]) => a + P3.MOVIMENTOS[m]), ...c.lobo.map(([a, m]) => a + L3.MOVIMENTOS[m]));
let cena = null, clock = 0, speed = 1, turn = 0, quem = '3d', tinta = true; const now = { heroi: ['guarda', 0], lobo: ['guarda', 0] };
const play = (k) => { cena = k; clock = 0; air.length = 0; bar(); };

// ---- the buttons ----
function bar() {
	const B = (t, f, on, c = '', label) => { const b = document.createElement('button'); if (typeof t === 'string') b.textContent = t; else b.append(t); b.onclick = f; b.className = c; if (on !== undefined) b.ariaPressed = on; if (label) b.ariaLabel = b.title = label; return b; }, group = (...x) => { const g = document.createElement('div'); g.className = 'grupo'; g.append(...x); return g; }, row = (...x) => { const r = document.createElement('div'); r.className = 'fila'; r.append(...x); return r; }, keep = [...$('barra').children].map((r) => r.scrollLeft), wear = (o) => { P3.veste(o); P3.linhas(tinta); bar(); };
	const dot = (c) => { const i = document.createElement('i'); i.style.background = c; return i; };
	$('barra').replaceChildren(
		row(group(...[['tunica', 'Túnica'], ['cavaleiro', 'Armadura']].map(([k, n]) => B(n, () => wear({ roupa: k }), usa.roupa === k))), group(...[['curto', 'Curto'], ['rabo', 'Rabo de cavalo'], ['careca', 'Careca']].map(([k, n]) => B(n, () => wear({ cabelo: k }), usa.cabelo === k))), group(...Object.entries(CORES).map(([k, c]) => B(dot(c), () => wear({ cor: k }), usa.cor === k, 'cor', `Cabelo ${k}`)))),
		row(group(B('Luta', () => play('luta'), undefined, 'forte'), ...['atacar', 'defender', 'apanhar', 'vencer', 'uivar', 'andar'].map((k) => B(CENAS[k].nome, () => play(cena === k && CENAS[k].roda ? null : k), CENAS[k].roda ? cena === k : undefined))), group(B('Pintado', () => { quem = quem === '3d' ? 'pintado' : '3d'; bar(); }, quem === 'pintado'), B({ 1: '1×', 0.5: '½×', 0.2: '⅕×' }[speed] ?? '1×', () => { speed = speed === 1 ? 0.5 : speed === 0.5 ? 0.2 : 1; bar(); }, undefined, '', 'Velocidade'))));
	[...$('barra').children].forEach((r, i) => (r.scrollLeft = keep[i] ?? 0)); $('c2').hidden = quem === '3d'; $('c3').hidden = quem !== '3d';
}

// ---- the stage ----
let w = 0, h = 0, D = 1; const g = $('c2').getContext('2d');
new ResizeObserver(() => { const r = $('palco').getBoundingClientRect(); w = r.width; h = r.height; D = Math.min(devicePixelRatio || 1, 2); renderer.setPixelRatio(D); renderer.setSize(w, h, false); $('c2').width = w * D; $('c2').height = h * D; }).observe($('palco'));
let drag = null; $('palco').onpointerdown = (e) => { drag = e.clientX; $('palco').setPointerCapture(e.pointerId); }; $('palco').onpointermove = (e) => { if (drag !== null) { turn += (e.clientX - drag) * 0.5; drag = e.clientX; } }; $('palco').onpointerup = $('palco').onpointercancel = () => (drag = null);
Object.assign(sun.shadow.camera, { left: -2.6, right: 2.6, top: 2.6, bottom: -1.2 }); sun.shadow.camera.updateProjectionMatrix(); sun.position.set(2.0, 3.4, 3.7); sun.target.position.set(0.9, 0.9, 0);
const LARGO = 4.15, MEIO = 0.98; let last = 0, frames = 0, since = 0, slow = 0;
/** How much of the world is seen, and from where. */
const frame = () => { const wide = w / h, tall = Math.max(2.62, LARGO / wide); return { tall, y: wide < 1 ? 1.0 : 1.2 }; };
function tick(ms) {
	requestAnimationFrame(tick); const real = (ms - last) / 1000, dt = Math.min(real, 0.05) * speed; last = ms; if (!w) return; frames++; since += real; slow = Math.max(slow, real); if (since > 1) { $('conta').textContent = `${Math.round(frames / since)} quadros/s`; frames = since = slow = 0; }
	clock += dt; const C = CENAS[cena]; if (C && !C.roda && clock >= long(C)) { cena = null; clock = 0; } const c = CENAS[cena], idle = quiet ? 0 : ms / 1000;
	for (const [who, D3] of [['heroi', P3.MOVIMENTOS], ['lobo', L3.MOVIMENTOS]]) { const [m, t] = c ? at(c[who], clock, D3) : ['guarda', null]; now[who] = [m, t ?? idle]; }
	if (quem === 'pintado') return painted(ms / 1000);
	const P = P3.ponha(...now.heroi, turn); L3.ponha(...now.lobo, turn); const { tall, y } = frame(), d = tall / 2 / Math.tan((camera.fov * rad) / 2); camera.aspect = w / h; camera.position.set(MEIO, y, d); camera.lookAt(MEIO, y, 0); camera.updateProjectionMatrix(); INK.width.value = 0.013 / tall; renderer.render(scene, camera); swoosh(P, dt);
}
/** What a fast blade leaves in the air: a ribbon in the scene itself. */
const air = [], ribbon = (() => { const n = 14, geo = new THREE.BufferGeometry(); geo.setAttribute('position', new THREE.BufferAttribute(new Float32Array(n * 6), 3)); geo.setAttribute('color', new THREE.BufferAttribute(new Float32Array(n * 8), 4)); const idx = []; for (let i = 0; i < n - 1; i++) { const a = i * 2; idx.push(a, a + 1, a + 2, a + 1, a + 3, a + 2); } geo.setIndex(idx); const m = new THREE.Mesh(geo, new THREE.MeshBasicMaterial({ vertexColors: true, transparent: true, side: THREE.DoubleSide, depthWrite: false })); m.frustumCulled = false; scene.add(m); return m; })();
function swoosh(P, dt) {
	for (const a of air) a.t += dt; while (air.length && air[0].t > 0.11) air.shift(); if (P.trail) air.push({ a: sword.localToWorld(V(0, 0.32, 0)), b: sword.localToWorld(V(0, sword.userData.lamina[1], 0)), t: 0 }); while (air.length > 14) air.shift(); ribbon.visible = air.length > 1; if (!ribbon.visible) return;
	const p = ribbon.geometry.attributes.position, c = ribbon.geometry.attributes.color; for (let i = 0; i < 14; i++) { const s = air[Math.min(i, air.length - 1)], k = i < air.length ? 0.7 * ((i + 1) / air.length) ** 1.7 : 0; p.setXYZ(i * 2, ...s.a.toArray()); p.setXYZ(i * 2 + 1, ...s.b.toArray()); c.setXYZW(i * 2, 1, 0.97, 0.9, k * 0.5); c.setXYZW(i * 2 + 1, 1, 0.97, 0.9, k); } p.needsUpdate = c.needsUpdate = true;
}
/** The same moment, with the figures the game has today. */
function painted(t) {
	const { tall, y } = frame(), k = (h * D) / tall, X = (x) => (w * D) / 2 + (x - MEIO) * k, Y = (v) => (h * D) / 2 - (v - y) * k; g.clearRect(0, 0, w * D, h * D);
	const [hm, ht] = now.heroi, [lm, lt] = now.lobo, hp = { atacar: ht < 0.35 ? 'arma' : ht < 0.62 ? 'golpe' : ht < 0.95 ? 'fim' : 'pronto', defender: ht < 1.1 ? 'defende' : 'pronto', apanhar: ht < 0.5 ? 'apanha' : 'pronto', vencer: ht < 1.9 ? 'vence' : 'pronto' }[hm] ?? 'pronto', lp = { atacar: lt < 0.32 ? 'arma' : lt < 0.62 ? 'golpe' : 'pronto', apanhar: lt < 0.5 ? 'apanha' : 'pronto', uivar: lt > 0.4 && lt < 2.2 ? 'gesto' : 'pronto' }[lm] ?? 'pronto', ease = (x) => Math.max(0, Math.min(1, x));
	const hgo = hm === 'atacar' ? 0.45 * Math.min(ease((ht - 0.3) / 0.1), ease((1 - ht) / 0.2)) : 0, lgo = lm === 'atacar' ? 0.8 * Math.min(ease((lt - 0.3) / 0.14), ease((1.15 - lt) / 0.35)) : 0, put = (img, s, name, x, high) => { const p = s.poses[name] ?? s.poses.pronto, [sx, sy, sw, sh, foot, up] = p, f = (high * k) / s.tall; g.save(); g.translate(X(x), Y(0)); g.save(); g.scale(1, 0.14); g.fillStyle = 'rgba(58,42,28,.33)'; g.beginPath(); g.arc(0, 0, (high > 1.5 ? 0.42 : 0.62) * k, 0, 7); g.fill(); g.restore(); g.scale(1, 1 + (quiet ? 0 : Math.sin(t * 1.9 + x) * 0.004)); g.drawImage(img, sx, sy, sw, sh, -foot * f, -(sh + up) * f, sw * f, sh * f); g.restore(); };
	put(bento, folhas.bento, hp, hgo, 1.8); put(lobo, folhas.lobo, lp, L3.LUGAR.x - lgo, 1.22);
}
/** For looking at one moment: stops the clock there. */
Object.assign(window, { oficina: { P3, L3, veste: (o) => { P3.veste(o); bar(); }, play, para: (k, t) => { play(k); speed = 0; clock = t; }, solta: () => { speed = 1; play(null); }, gira: (a) => (turn = a), pintado: (on) => { quem = on ? 'pintado' : '3d'; bar(); } } });
$('conta').textContent = ''; play(null); requestAnimationFrame(tick);
