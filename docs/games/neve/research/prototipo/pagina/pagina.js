// The page: the choices, the stage and its effects.
import { Boneco, face, known, url, clamp, mix } from './motor.js';
import { animacao, guarda, laco, temEspecial } from './animacoes.js';

const $ = (id) => document.getElementById(id), rad = Math.PI / 180;
const { pecas, armas, capa } = globalThis.LISTA ?? (await (await fetch('pecas/lista.json')).json()); known(pecas);
const S = (id, more = {}) => ({ size: armas[id].slice(0, 2), hold: armas[id][2], ...more });
const ARMAS = {
	espada: S('espada'), machado: S('machado', { two: 330 }), lanca: S('lanca', { two: 400 }), cajado: { size: [235, 1668], hold: 0.62 }, arco: S('arco', { bow: true, grip: 0.82 }), besta: S('besta', { wide: true, two: 215 }),
	espada_brasa: S('espada_brasa'), machado_gelo: S('machado_gelo', { two: 340 }), cajado_sol: { size: [284, 1680], hold: 0.62 }, arco_lua: S('arco_lua', { bow: true, grip: 0.74 }),
	broquel: S('broquel'), escudo: S('escudo'), flecha: S('flecha')
};
const TIPO = { espada: 'espada', espada_brasa: 'espada', machado: 'machado', machado_gelo: 'machado', lanca: 'lanca', cajado: 'cajado', cajado_sol: 'cajado', arco: 'arco', arco_lua: 'arco', besta: 'besta' };
const NOMES = {
	raca: [[0, 'Valeiro'], [1, 'Galhado'], [2, 'Brumeiro'], [3, 'Pedreiro'], [4, 'Penado'], [5, 'Chifrudo'], [6, 'Raposo']],
	cabelo: [['curto', 'Curto'], ['longo', 'Longo'], ['rabo', 'Rabo de cavalo'], ['cacheado', 'Cacheado'], ['tranca', 'Tranças'], ['moicano', 'Raspado'], ['', 'Careca']],
	roupa: [['viajante', 'Viajante'], ['couro', 'Couro'], ['placas', 'Placas'], ['manto', 'Manto'], ['corpo', 'Sem armadura']],
	arma: [['espada', 'Espada'], ['machado', 'Machado'], ['lanca', 'Lança'], ['cajado', 'Cajado'], ['arco', 'Arco'], ['besta', 'Besta'], ['espada_brasa', 'Espada de Brasa', 1], ['machado_gelo', 'Machado de Gelo', 1], ['cajado_sol', 'Cajado do Sol', 1], ['arco_lua', 'Arco da Lua', 1], ['', 'Mãos vazias']],
	escudo: [['', 'Nenhum'], ['broquel', 'Broquel'], ['escudo', 'Escudo']],
	adornos: [[1, 'Barba'], [2, 'Óculos'], [3, 'Cicatriz'], [4, 'Pintura'], [5, 'Tiara e argola'], [6, 'Tapa-olho']]
};
const CORES = {
	pele: ['#fbe3cf', '#f4cfae', '#e3b48c', '#c48f68', '#9a6442', '#7a4e36', '#55362a', '#9db4c8', '#b7ab9a', '#a9bd92'],
	corCabelo: ['#241c1c', '#4b2f22', '#7d4a2a', '#b5652f', '#d9b36c', '#efe3c8', '#b9b9bd', '#a5382c', '#5b3a86', '#2f5d73', '#3f7a55', '#e08fa8'],
	corOlhos: ['#4a78b8', '#4f9a63', '#8a5a34', '#d39a2e', '#8a8f98', '#8a4fb0', '#c2443a', '#46b3b0']
};
const PADRAO = { corpo: 'a', raca: 0, pele: '#e3b48c', cabelo: 'curto', corCabelo: '#4b2f22', olhos: 1, corOlhos: '#4a78b8', nariz: 1, boca: 1, adornos: [], roupa: 'couro', tinta: 0, capa: true, corCapa: '#ffffff', arma: 'espada', escudo: 'broquel', altura: 1, porte: 1, cabeca: 1 };
let look = { ...PADRAO }; try { look = { ...PADRAO, ...JSON.parse(localStorage.getItem('oficina') ?? '{}') }; } catch { /* starts anew */ }

const boneco = new Boneco($('gente'), ARMAS, capa); window.boneco = boneco; // for looking inside
const inHand = () => (boneco.look ?? look).arma; // what is drawn now: the choice may still be on its way
const kind = () => TIPO[inHand()] ?? 'nada';
const two = () => ['machado', 'lanca', 'arco', 'besta'].includes(TIPO[look.arma]);
const worn = () => ({ ...look, escudo: two() ? '' : look.escudo });

// ---- the stage ----
const fundo = $('fundo').getContext('2d'), fx = $('efeitos').getContext('2d'), quiet = matchMedia('(prefers-reduced-motion: reduce)').matches;
const cena = {}; for (const n of ['lobo_de_cobre', 'bento']) { const i = new Image(); i.src = url(`cena/${n}.webp`); cena[n] = i; }
for (const n of ['gelo', 'fogo', 'sol', 'lua']) { const i = new Image(); i.src = url(`pecas/efeito_${n}.webp`); cena[n] = i; }
$('palco').style.backgroundImage = `url(${url('cena/combate-1.webp')})`;
let W = 0, H = 0, D = 1, view = { x: 0, y: 0, s: 1 };
function measure() { const r = $('palco').getBoundingClientRect(); D = Math.min(devicePixelRatio || 1, 2); W = r.width; H = r.height; for (const c of ['fundo', 'gente', 'efeitos']) { $(c).width = Math.round(W * D); $(c).height = Math.round(H * D); } }
new ResizeObserver(measure).observe($('palco')); measure();

const LOBO = { x: 1960, hit: 0, shake: 0 };
let speed = 1, bones = false, compare = false, loop = 'parado', now = null, clock = 0, animT = 0, done = new Set(), shake = 0, slow = 0, zoom = 0, up = 0;
const bits = [], trail = [], shots = [], marks = [];
const rnd = (a, b) => a + Math.random() * (b - a);
const spark = (x, y, o = {}) => bits.push({ x, y, vx: rnd(-1, 1) * (o.v ?? 500), vy: rnd(-1, 1) * (o.v ?? 500) - (o.up ?? 0), life: 0, end: rnd(0.3, 0.8) * (o.long ?? 1), r: rnd(3, 11) * (o.size ?? 1), c: o.c ?? '#ffe2a8', g: o.g ?? 900, sh: o.sh ?? 0 });
const PALETA = { brasa: ['#ff8a2b', '#ffd36b', '#ff5a1f'], gelo: ['#bfeaff', '#7cc8ff', '#ffffff'], sol: ['#ffe27a', '#fff6cf', '#ffb93b'], lua: ['#cfd8ff', '#9fb4ff', '#ffffff'] };
const style = () => (now?.fx ? now.fx : { espada_brasa: 'brasa', machado_gelo: 'gelo', cajado_sol: 'sol', arco_lua: 'lua' }[inHand()]);
const pick = (l) => l[Math.floor(Math.random() * l.length)];

function strike(big) {
	const p = PALETA[style()] ?? ['#fff2cf', '#ffd890', '#ffffff'], y = boneco.o.ground - 420; LOBO.hit = 1;
	for (let i = 0; i < (big ? 60 : 24); i++) spark(LOBO.x - 190, y, { v: big ? 1100 : 700, c: pick(p), up: 200, size: big ? 1.6 : 1.1 });
	marks.push({ x: LOBO.x - 190, y, life: 0, a: rnd(-0.6, 0.6), c: p[0], big }); shake = quiet ? 0 : big ? 26 : 11; slow = big ? 0.12 : 0.05;
}
function play(name) {
	const a = animacao(name, kind(), inHand(), worn().escudo); if (!a) return;
	now = a; animT = 0; done = new Set(); shots.length = 0; trail.length = 0; marks.length = 0;
}
function events(before, after) {
	const once = (list, f) => (list ?? []).forEach((t, i) => { const k = f.name + t + i; if (t > before - 1e-6 && t <= after && !done.has(k)) { done.add(k); f(i, t); } });
	once(now.hits, function hit(i) { strike(now.name === 'especial' ? now.big && i === (now.hits.length - 1) : now.heavy); });
	once(now.hurt, function hurt() { boneco.flash = [1, 0.25, 0.2, 0.55]; shake = quiet ? 0 : 14; for (let i = 0; i < 16; i++) spark(boneco.o.nk[0], boneco.o.nk[1] + 260, { v: 600, c: '#fff' }); });
	once(now.block, function block() { const q = look.escudo && !two() ? boneco.o.B.grip : boneco.o.mid; if (q) for (let i = 0; i < 26; i++) spark(q[0] + 60, q[1], { v: 760, c: pick(['#fff', '#ffe2a8']) }); shake = quiet ? 0 : 12; boneco.flash = [1, 1, 1, 0.35]; });
	once(now.cast, function cast() { shots.push({ from: [...boneco.o.tip], t: 0, end: 0.26, kind: 'orbe' }); });
	once(now.shot, function shot() { const o = boneco.o, lua = inHand() === 'arco_lua' && now.name === 'especial'; for (let i = 0; i < (lua ? 4 : 1); i++) shots.push({ from: [...o.grip], t: -i * 0.12, end: lua ? 0.26 : 0.14, kind: lua ? 'lua' : 'flecha', arc: lua ? -260 + i * 150 : -20 }); });
}

function frame(ms) {
	requestAnimationFrame(frame);
	const real = Math.min((ms - (frame.last ?? ms)) / 1000, 0.05); frame.last = ms;
	if (!boneco.look || !W) return;
	let dt = real * speed; if (slow > 0) { slow -= real; dt *= 0.12; } clock += dt;
	const k = kind(), rest = guarda(k, worn().escudo); let P;
	if (now) { const b = animT; animT += dt; P = now.at(Math.min(animT, now.end)); boneco.pose(P, dt); events(b, animT); if (animT >= now.end) now = null; }
	else { P = laco(loop, clock, rest); boneco.pose(P, dt); }
	const o = boneco.o, arma = ARMAS[inHand()]; o.nock = arma?.bow ? [mix(o.point(-170 * 1)[0], o.hand[0], P.draw), mix(o.point(-170)[1], o.hand[1], P.draw)] : null;
	// The camera: the whole of the character always fits; the target too, where there is room.
	zoom += (P.zoom - zoom) * Math.min(1, real * 6);
	up += (P.y - up) * Math.min(1, real * 7);
	const tall = 2150 - up * 1.75, wide = W / H < 0.9 ? 2250 : 2500, top = innerWidth < 900 ? 46 * D : 0, s = Math.min((H * D - top) / tall, (W * D) / wide) * (1 + zoom * 0.1), mid = compare ? 1200 : 1390;
	shake *= Math.exp(-real * 9); const sx = rnd(-1, 1) * shake, sy = rnd(-1, 1) * shake;
	view = { s, x: (W * D) / 2 - (mid + sx) * s, y: H * D * 0.93 - (o.ground + sy) * s };
	$('sombra').style.opacity = P.dark * 0.62;
	const to = (c) => c.setTransform(view.s, 0, 0, view.s, view.x, view.y);
	for (const c of [fundo, fx]) { c.setTransform(1, 0, 0, 1, 0, 0); c.clearRect(0, 0, W * D, H * D); to(c); }
	behind(fundo, P, o, real); boneco.draw(view); boneco.flash[3] *= Math.exp(-real * 12);
	if (boneco.flash[3] < 0.01) boneco.flash[3] = 0;
	effects(fx, P, o, dt, real);
	if (bones) skeleton(fx, o);
}

function behind(c, P, o, dt) {
	const shadow = (x, w, a) => { c.save(); c.translate(x, o.ground - 14); c.scale(1, 0.16); c.beginPath(); c.arc(0, 0, w, 0, 7); c.fillStyle = `rgba(40,28,20,${a})`; c.fill(); c.restore(); };
	const high = clamp(1 + P.y / 700, 0.35, 1); shadow(1040 + P.x, 330 * high, 0.34 * high);
	if (compare) { const i = cena.bento, h = 1890, w = (h * i.width) / i.height; shadow(1900, 330, 0.34); c.drawImage(i, 1900 - w / 2, o.ground - h + 8, w, h); return; }
	const i = cena.lobo_de_cobre; if (!i.width) return; const h = 930, w = (h * i.width) / i.height; LOBO.hit *= Math.exp(-dt * 7); shadow(LOBO.x + 40, 430, 0.34);
	c.save(); c.translate(LOBO.x + LOBO.hit * 90 + (w / 2 - 230), o.ground); c.rotate(LOBO.hit * 0.09); c.scale(1 + LOBO.hit * 0.04, 1 - LOBO.hit * 0.07 + Math.sin(clock * 2) * 0.006); if (LOBO.hit > 0.35) c.filter = `brightness(${1 + LOBO.hit})`; c.drawImage(i, -w / 2, -h, w, h); c.restore();
	if (P.glow > 0.05 && style() === 'sol') sun(c, o, P);
	if (now?.fx === 'lua') { const r = 1000, x = 760, y = o.ground - 2420; c.save(); c.globalAlpha = clamp(P.dark * 1.1, 0, 1); const g = c.createRadialGradient(x, y + 380, 60, x, y + 380, 760); g.addColorStop(0, 'rgba(190,205,255,.5)'); g.addColorStop(1, 'rgba(120,150,255,0)'); c.fillStyle = g; c.fillRect(x - 800, y - 400, 1600, 1600); const i = cena.lua, k = r / i.height; c.drawImage(i, x - (i.width * k) / 2, y, i.width * k, r); c.restore(); }
}
function sun(c, o, P) {
	const [x, y] = [o.tip[0], o.tip[1] + 110], r = 300 * P.glow; c.save(); c.globalCompositeOperation = 'lighter'; const g = c.createRadialGradient(x, y, 10, x, y, r * 1.7); g.addColorStop(0, 'rgba(255,238,170,.95)'); g.addColorStop(0.35, 'rgba(255,190,70,.5)'); g.addColorStop(1, 'rgba(255,150,30,0)'); c.fillStyle = g; c.beginPath(); c.arc(x, y, r * 1.7, 0, 7); c.fill();
	c.globalCompositeOperation = 'source-over'; c.translate(x, y); c.rotate(clock * 0.5); c.globalAlpha = Math.min(1, P.glow); const q = r * 1.5; c.drawImage(cena.sol, -q / 2, -q / 2, q, q); c.restore();
}

function effects(c, P, o, dt, real) {
	const arma = ARMAS[inHand()], p = PALETA[style()];
	c.lineCap = 'round'; c.lineJoin = 'round';
	if (arma?.bow) { // the string
		const s = arma.size, x = inHand() === 'arco_lua' ? 0.1 : 0.06, a = o.point((x - arma.grip) * s[0], -s[1] * 0.485), b = o.point((x - arma.grip) * s[0], s[1] * 0.485), n = P.draw > 0.02 ? o.nock : [(a[0] + b[0]) / 2, (a[1] + b[1]) / 2];
		c.beginPath(); c.moveTo(...a); c.lineTo(...n); c.lineTo(...b); c.strokeStyle = inHand() === 'arco_lua' ? '#dfe6ff' : '#efe6d2'; c.lineWidth = 5; c.stroke();
	}
	if (arma?.wide) { const s = arma.size, q = (u, v) => o.point((u - arma.hold) * s[0], (v - 0.42) * s[1]); c.beginPath(); c.moveTo(...q(0.665, 0.05)); c.lineTo(...q(now?.name === 'atacar' && animT > 0.63 && animT < 1.5 ? 0.66 : 0.44, 0.36)); c.lineTo(...q(0.65, 0.95)); c.strokeStyle = '#efe6d2'; c.lineWidth = 4.5; c.stroke(); }
	// The trail of a blow: from the middle of the weapon to its tip.
	if (P.trail && o.tip) trail.push({ a: [...o.mid], b: [...o.tip], life: 0 });
	for (const t of trail) t.life += dt; while (trail.length && trail[0].life > 0.13) trail.shift();
	if (trail.length > 1 && kind() !== 'lanca') { c.save(); c.globalCompositeOperation = p ? 'lighter' : 'source-over'; for (let i = 1; i < trail.length; i++) { const a = trail[i - 1], b = trail[i], k = (i / trail.length) ** 1.6; c.beginPath(); c.moveTo(...a.a); c.lineTo(...a.b); c.lineTo(...b.b); c.lineTo(...b.a); c.closePath(); c.fillStyle = p?.[0] ?? '#fff8e6'; c.globalAlpha = k * (p ? 0.75 : 0.62); c.fill(); } c.restore(); }
	else if (trail.length > 1) { const t = trail.at(-1).b; c.save(); c.globalAlpha = 0.7; c.strokeStyle = '#fff8e6'; for (const d of [-26, 0, 26]) { c.lineWidth = d ? 6 : 12; c.beginPath(); c.moveTo(t[0] - 40, t[1] + d); c.lineTo(t[0] - 40 - Math.min(420, trail.length * 60), t[1] + d); c.stroke(); } c.restore(); }
	if (P.glow > 0.05 && o.tip) glow(c, P, o, p ?? ['#a8dcff', '#e4f5ff', '#7cc0ff']);
	if (now?.name === 'especial') special(c, P, o, p, dt);
	for (let i = shots.length - 1; i >= 0; i--) { const s = shots[i]; s.t += dt; if (s.t < 0) continue; const k = clamp(s.t / s.end, 0, 1), at = (q) => [mix(s.from[0], LOBO.x - 150, q), mix(s.from[1], o.ground - 470, q) + (s.arc ?? 0) * 4 * q * (1 - q)], a = at(Math.max(0, k - 0.12)), b = at(k); if (k >= 1) { shots.splice(i, 1); continue; } projectile(c, s, a, b, p); }
	for (let i = marks.length - 1; i >= 0; i--) { const m = marks[i]; m.life += real; const k = m.life / 0.22; if (k > 1) { marks.splice(i, 1); continue; } c.save(); c.translate(m.x, m.y); c.rotate(m.a); c.globalAlpha = 1 - k; const r = (m.big ? 460 : 270) * (0.4 + k); for (const [col, w] of [[m.c, 1], ['#fff', 0.55]]) { c.fillStyle = col; c.beginPath(); for (let j = 0; j < 8; j++) { const an = (j * Math.PI) / 4, q = (j % 2 ? 0.16 : 1) * r * w; c.lineTo(Math.cos(an) * q, Math.sin(an) * q * (j % 4 ? 0.7 : 1)); } c.fill(); } c.restore(); }
	for (let i = bits.length - 1; i >= 0; i--) { const b = bits[i]; b.life += dt; if (b.life > b.end) { bits.splice(i, 1); continue; } b.vy += b.g * dt; b.vx *= 1 - 2.4 * dt; b.x += b.vx * dt; b.y += b.vy * dt; c.globalAlpha = 1 - b.life / b.end; c.fillStyle = b.c; c.beginPath(); c.arc(b.x, b.y, b.r * (1 - 0.5 * b.life / b.end), 0, 7); c.fill(); } c.globalAlpha = 1;
}
function glow(c, P, o, p) {
	const k = kind(), t = k === 'cajado' ? o.point(ARMAS[inHand()].size[1] * (1 - ARMAS[inHand()].hold) * 0.82) : o.tip; c.save(); c.globalCompositeOperation = 'lighter';
	if (k !== 'arco') { const r = (k === 'cajado' ? 190 : 120) * P.glow * (1 + 0.08 * Math.sin(clock * 20)), g = c.createRadialGradient(...t, 4, ...t, r); g.addColorStop(0, p[1]); g.addColorStop(1, 'rgba(0,0,0,0)'); c.fillStyle = g; c.globalAlpha = 0.85; c.beginPath(); c.arc(...t, r, 0, 7); c.fill(); }
	c.restore(); if (speed && Math.random() < 0.7 * speed) { const q = Math.random(), x = mix(o.mid?.[0] ?? t[0], t[0], q), y = mix(o.mid?.[1] ?? t[1], t[1], q); spark(x, y, { v: 130, up: 170, g: -260, c: pick(p), long: 1.4, size: 0.9 }); }
}
function projectile(c, s, a, b, p) {
	c.save(); const cor = s.kind === 'flecha' ? '#fff8e6' : (p ?? ['#a8dcff'])[0]; const g = c.createLinearGradient(...a, ...b); g.addColorStop(0, 'rgba(255,255,255,0)'); g.addColorStop(1, cor); c.strokeStyle = g; c.lineWidth = s.kind === 'flecha' ? 14 : 40; c.beginPath(); c.moveTo(a[0] - (b[0] - a[0]) * 1.4, a[1] - (b[1] - a[1]) * 1.4); c.lineTo(...b); c.stroke();
	if (s.kind === 'orbe') { c.globalCompositeOperation = 'lighter'; const r = c.createRadialGradient(...b, 4, ...b, 130); r.addColorStop(0, '#fff'); r.addColorStop(0.4, cor); r.addColorStop(1, 'rgba(0,0,0,0)'); c.fillStyle = r; c.beginPath(); c.arc(...b, 130, 0, 7); c.fill(); }
	if (s.kind !== 'flecha') spark(...b, { v: 160, c: cor, g: 0 }); c.restore();
}
function special(c, P, o, p, dt) {
	const t = animT, y = o.ground;
	// Painted, and stretched out of the ground by code.
	const burst = (img, from, list) => list.forEach(([x, h, tilt, late, flip], i) => {
		const k = clamp((t - from - late) / 0.13, 0, 1); if (!k || !img.width) return;
		const out = clamp((now.end - 0.25 - t) / 0.3, 0, 1), live = now.fx === 'brasa' ? 1 + 0.09 * Math.sin(clock * 17 + i * 2) : 1, H = h * (1 - (1 - k) ** 3) * live, w = (h * img.width) / img.height;
		c.save(); c.translate(x, y + 14); c.transform(flip ? -1 : 1, 0, tilt + (now.fx === 'brasa' ? 0.06 * Math.sin(clock * 11 + i) : 0), 1, 0, 0); c.globalAlpha = out; c.drawImage(img, -w / 2, -H, w, H); c.restore();
	});
	if (now.fx === 'brasa') { burst(cena.fogo, 2, [[2420, 560, 0.1, 0.14, 1], [2170, 760, 0, 0.07], [1900, 540, -0.08, 0, 1]]); if (dt && t > 2 && t < 2.9) spark(rnd(1750, 2500), y - 80, { v: 220, up: 620, g: -120, c: pick(p) }); }
	if (now.fx === 'gelo') burst(cena.gelo, 1.64, [[2480, 520, -0.12, 0.13, 1], [2200, 820, 0, 0.07], [1850, 480, 0.1, 0]]);
	if (now.fx === 'sol' && t > 1.82 && t < 2.62) { const a = o.point(ARMAS.cajado_sol.size[1] * 0.38 * 0.82), b = [LOBO.x - 60, y - 430], w = 120 * Math.min(1, (t - 1.82) / 0.08) * clamp((2.62 - t) / 0.12, 0, 1) * (1 + 0.12 * Math.sin(clock * 60)); c.save(); c.globalCompositeOperation = 'lighter'; for (const [col, k] of [['rgba(255,170,40,.5)', 1.7], ['rgba(255,225,120,.8)', 1], ['#fffbe6', 0.45]]) { c.strokeStyle = col; c.lineWidth = w * k; c.beginPath(); c.moveTo(...a); c.lineTo(b[0] + 260, b[1] + 40); c.stroke(); } c.restore(); if (dt) spark(...b, { v: 900, c: pick(p) }); }
	if (now.fx === 'lua' && P.draw > 0.3 && o.nock) { c.save(); c.globalCompositeOperation = 'lighter'; const a = Math.atan2(o.grip[1] - o.nock[1], o.grip[0] - o.nock[0]); for (const d of [-0.22, -0.11, 0.11]) { c.strokeStyle = 'rgba(200,215,255,.9)'; c.lineWidth = 11 * P.draw; c.beginPath(); c.moveTo(...o.nock); c.lineTo(o.nock[0] + Math.cos(a + d) * 640, o.nock[1] + Math.sin(a + d) * 640); c.stroke(); } c.restore(); }
}
function skeleton(c, o) {
	const b = boneco, q = b.pos; c.save(); c.strokeStyle = 'rgba(20,90,160,.35)'; c.lineWidth = 2; c.beginPath(); for (const k in b.part) for (let i = 0; i < b.part[k].length; i += 3) { const [x, y, z] = b.part[k].subarray(i, i + 3); c.moveTo(q[x * 2], q[x * 2 + 1]); c.lineTo(q[y * 2], q[y * 2 + 1]); c.lineTo(q[z * 2], q[z * 2 + 1]); } c.stroke();
	c.strokeStyle = '#d3331f'; c.fillStyle = '#fff'; c.lineWidth = 9; for (const [s, a] of [[o.SN, o.A], [o.SF, o.B]]) { c.beginPath(); c.moveTo(...s); c.lineTo(...a.elbow); c.lineTo(...a.wrist); c.stroke(); for (const d of [s, a.elbow, a.wrist]) { c.beginPath(); c.arc(...d, 15, 0, 7); c.fill(); c.stroke(); } } c.restore();
}

// ---- the choices ----
const ABAS = ['Raça', 'Rosto', 'Cabelo', 'Corpo', 'Itens'];
let aba = 'Raça', drawn = 0;
const el = (tag, o = {}, ...kids) => { const e = Object.assign(document.createElement(tag), o); e.append(...kids); return e; };
const say = (t) => { const a = $('aviso'); a.textContent = t; a.classList.add('on'); clearTimeout(say.t); say.t = setTimeout(() => a.classList.remove('on'), 1800); };
async function change(o, redraw = true) { Object.assign(look, o); if (!look.arma || !temEspecial(look.arma)) { if (now?.name === 'especial') now = null; } if ('arma' in o || 'escudo' in o) { now = null; actions(); } localStorage.setItem('oficina', JSON.stringify(look)); if (redraw) panel(); await boneco.dress(worn()); $('carga')?.remove(); }
const CROP = { inteiro: [20, 0, 560, 560], rosto: [190, 330, 250, 230], alto: [40, 40, 520, 520] };
async function thumb(cv, o, crop) { cv.width = 168; cv.height = 148; const i = await face({ ...look, ...o }), [x, y, w, h] = CROP[crop], k = Math.min(168 / w, 148 / h); cv.getContext('2d').drawImage(i, x, y, w, h, (168 - w * k) / 2, (148 - h * k) / 2, w * k, h * k); }
function heads(title, list, key, crop, over = {}) {
	const g = el('div', { className: 'grade' });
	for (const [v, name] of list) { const on = key === 'adornos' ? look.adornos.includes(v) : look[key] === v, cv = el('canvas'), b = el('button', { className: 'op', onclick: () => change({ [key]: key === 'adornos' ? (on ? look.adornos.filter((x) => x !== v) : [...look.adornos, v]) : v }) }, cv); if (name) b.append(el('span', { textContent: name })); else b.ariaLabel = `${title} ${v}`; b.ariaPressed = on; thumb(cv, { ...over, [key]: key === 'adornos' ? [v] : v }, crop); g.append(b); }
	return [el('h2', { textContent: title }), g];
}
function things(title, list, key, src) {
	const g = el('div', { className: 'grade' });
	for (const [v, name, star] of list) { const b = el('button', { className: 'op', onclick: () => { if (key === 'escudo' && v && two()) return say('Esta arma ocupa as duas mãos'); change({ [key]: v }); } }); b.ariaPressed = (key === 'escudo' ? worn().escudo : look[key]) === v; if (v) b.append(el('img', { src: url(src(v)), alt: '' })); b.append(el('span', { textContent: name })); if (star) b.append(el('span', { className: 'estrela', textContent: 'especial' })); g.append(b); }
	return [el('h2', { textContent: title }), g];
}
function colors(title, key) {
	const d = el('div', { className: 'cores' });
	for (const c of CORES[key]) { const b = el('button', { className: 'cor', ariaLabel: `${title} ${c}`, onclick: () => change({ [key]: c }) }); b.style.background = c; b.ariaPressed = look[key] === c; d.append(b); }
	const free = el('input', { type: 'color', value: look[key], ariaLabel: `${title}: outra cor`, oninput: (e) => change({ [key]: e.target.value }, false), onchange: () => panel() }), l = el('label', { className: 'cor livre' }, free); l.setAttribute('aria-pressed', !CORES[key].includes(look[key])); d.append(l);
	return [el('h2', { textContent: title }), d];
}
const slider = (name, key, a, b, step = 0.01) => el('label', { className: 'regua' }, name, el('input', { type: 'range', min: a, max: b, step, value: look[key], oninput: (e) => { look[key] = +e.target.value; if (boneco.look) boneco.look[key] = look[key]; if (key === 'tinta') { clearTimeout(slider.t); slider.t = setTimeout(() => change({}, false), 60); } }, onchange: () => localStorage.setItem('oficina', JSON.stringify(look)) }));
const six = [1, 2, 3, 4, 5, 6].map((n) => [n]);
function panel() {
	$('abas').replaceChildren(...ABAS.map((a) => { const b = el('button', { textContent: a, onclick: () => { aba = a; panel(); $('opcoes').scrollTop = 0; } }); b.role = 'tab'; b.ariaSelected = a === aba; return b; }));
	const P = $('opcoes'), top = P.scrollTop, corpo = el('div', { className: 'grade' });
	for (const [v, n] of [['a', 'Silhueta A'], ['b', 'Silhueta B']]) { const b = el('button', { className: 'op', onclick: () => change({ corpo: v }) }, el('img', { src: url(`pecas/${look.roupa}_${v}.webp`), alt: '' }), el('span', { textContent: n })); b.ariaPressed = look.corpo === v; corpo.append(b); }
	P.replaceChildren(...{
		'Raça': () => [...heads('Raça', NOMES.raca, 'raca', 'alto'), ...colors('Cor da pele', 'pele')],
		'Rosto': () => [...heads('Olhos', six, 'olhos', 'rosto'), ...colors('Cor dos olhos', 'corOlhos'), ...heads('Nariz', six, 'nariz', 'rosto'), ...heads('Boca', six, 'boca', 'rosto'), ...heads('Barba e acessórios', NOMES.adornos, 'adornos', 'alto')],
		'Cabelo': () => [...heads('Cabelo', NOMES.cabelo, 'cabelo', 'inteiro'), ...colors('Cor do cabelo', 'corCabelo')],
		'Corpo': () => [el('h2', { textContent: 'Silhueta' }), corpo, el('h2', { textContent: 'Medidas' }), slider('Altura', 'altura', 0.8, 1.14), slider('Porte', 'porte', 0.86, 1.22), slider('Cabeça', 'cabeca', 0.92, 1.24)],
		'Itens': () => { const cape = el('div', { className: 'grade' }); for (const [v, n] of [[true, 'Com capa'], [false, 'Sem capa']]) { const b = el('button', { className: 'op', onclick: () => change({ capa: v }) }); if (v) b.append(el('img', { src: url('pecas/capa.webp'), alt: '' })); b.append(el('span', { textContent: n })); b.ariaPressed = look.capa === v; cape.append(b); } return [...things('Arma', NOMES.arma, 'arma', (v) => `pecas/arma_${v}.webp`), ...things('Escudo', NOMES.escudo, 'escudo', (v) => `pecas/arma_${v}.webp`), ...things('Roupa e armadura', NOMES.roupa, 'roupa', (v) => `pecas/${v}_${look.corpo}.webp`), slider('Tom da roupa', 'tinta', 0, 330, 10), el('h2', { textContent: 'Capa' }), cape]; }
	}[aba]()); P.scrollTop = top;
}
function actions() {
	const bar = $('acoes'), left = bar.scrollLeft, special = temEspecial(look.arma);
	const one = (t, f, c = '', p) => { const b = el('button', { className: 'acao ' + c, textContent: t, onclick: f }); if (p !== undefined) b.ariaPressed = p; return b; };
	const loopTo = (n) => () => { loop = n; now = null; actions(); }, sp = one('Golpe especial', () => (special ? play('especial') : say('Escolha uma arma marcada como especial')), special ? 'forte' : ''); if (!special) sp.style.opacity = 0.5;
	bar.replaceChildren(one('Atacar', () => play('atacar'), 'forte'), sp, one('Parado', loopTo('parado'), '', loop === 'parado'), one('Andar', loopTo('andar'), '', loop === 'andar'), one('Correr', loopTo('correr'), '', loop === 'correr'), one('Defender', () => play('defender')), one('Apanhar', () => play('apanhar')), one('Cair', () => play('cair')), one('Vencer', () => play('vencer')), one('Acenar', () => play('acenar'))); bar.scrollLeft = left;
}
$('ritmo').onclick = () => { speed = speed === 1 ? 0.5 : speed === 0.5 ? 0.2 : 1; $('ritmo').querySelector('b').textContent = { 1: '1×', 0.5: '½×', 0.2: '⅕×' }[speed]; };
$('malha').onclick = (e) => { bones = !bones; e.currentTarget.ariaPressed = bones; };
$('comparar').onclick = (e) => { compare = !compare; e.currentTarget.ariaPressed = compare; if (compare) say('À direita, o Bento pintado que está no jogo hoje'); };
$('sortear').onclick = () => { const n = (k) => pick(NOMES[k])[0], six = () => 1 + Math.floor(Math.random() * 6); change({ corpo: pick(['a', 'b']), raca: Math.random() < 0.4 ? 0 : n('raca'), pele: pick(CORES.pele.slice(0, 7)), cabelo: n('cabelo'), corCabelo: pick(CORES.corCabelo), corOlhos: pick(CORES.corOlhos), olhos: six(), nariz: six(), boca: six(), adornos: Math.random() < 0.5 ? [] : [n('adornos')], roupa: pick(['viajante', 'couro', 'placas', 'manto']), tinta: pick([0, 0, 40, 120, 200, 290]), arma: pick(NOMES.arma.slice(0, 10))[0], escudo: pick(['', 'broquel', 'escudo']), capa: Math.random() < 0.6, altura: rnd(0.84, 1.1), porte: rnd(0.9, 1.15), cabeca: rnd(0.98, 1.12) }); };
window.oficina = { change, play, look, freeze(name, t) { speed = 0; loop = 'parado'; now = null; if (name) { play(name); animT = t; } }, go(n) { loop = n; }, thaw() { speed = 1; now = null; } };
actions(); panel(); await change({}, false); requestAnimationFrame(frame);
