// What every examination needs, whoever is examined: the list of checks and what broke them, the mesh as it is at each
// moment, the wrong side of the cloth, the outline, and the photographs. inspecao.js examines the hero with it, and
// inspecao_lobo.js the wolf.
import { THREE, V, Q, rad, renderer, scene, camera, INK, sun, ground } from './personagem.js';
export const asked = new URLSearchParams(location.search), FPS = 60, deg = (a) => a / rad, angle = (a, b) => deg(a.angleTo(b)), r2 = (x) => Math.round(x * 100) / 100, r3 = (x) => Math.round(x * 1000) / 1000, W = (o) => o.getWorldPosition(V());
export const post = (name, body) => fetch('/_relatorio/' + (asked.get('pasta') ? asked.get('pasta') + '/' : '') + name, { method: 'POST', body }), jpg = (c, name) => new Promise((ok) => c.toBlob((b) => post(name, b).then(ok), 'image/jpeg', 0.9));

/** actor: { root, malhas(), linhas(on), ponha(move, t, turn, still), MOVIMENTOS, leva: what it carries, rested(): the pose it was made in }
    checks: { key: [group, what it means, unit, limit, how bad] } · least: the ones that fail for being too little */
export function exame(actor, checks, least = new Set()) {
	const only = asked.get('so')?.split(','), moves = Object.keys(actor.MOVIMENTOS).filter((m) => !only || only.includes(m)), found = {}, notes = {}; for (const k in checks) found[k] = { worst: null, frames: 0, total: 0, by: {} };
	/** One measure. where is a point of the world to circle in the photograph. */
	function note(k, value, move, t, where) {
		const f = found[k], [, , , limit] = checks[k], bad = least.has(k) ? value < limit : value > limit; f.total++; const worse = (a, b) => (least.has(k) ? a < b : a > b);
		if (!f.worst || worse(value, f.worst.value)) f.worst = { value, move, t, where: where?.toArray() };
		if (bad) { f.frames++; const b = (f.by[move] ??= { frames: 0, value, t, from: t }); b.frames++; b.to = t; if (worse(value, b.value) || b.frames === 1) Object.assign(b, { value, t, where: where?.toArray() }); }
	}

	// ---- all it has on, as one mesh ----
	const parts = actor.malhas().map((m) => ({ mesh: m, geo: m.geometry, n: m.geometry.attributes.position.count, own: m.material })); let NV = 0; for (const p of parts) { p.from = NV; NV += p.n; }
	const idx = new Uint32Array(parts.reduce((s, p) => s + p.geo.index.count, 0)), bone = new Array(NV); let loose = 0, at = 0;
	for (const p of parts) {
		const names = p.mesh.skeleton.bones.map((b) => b.name.replace(/^mixamorig:?/, '')), si = p.geo.attributes.skinIndex, sw = p.geo.attributes.skinWeight; for (let i = 0; i < p.geo.index.count; i++) idx[at++] = p.geo.index.array[i] + p.from;
		for (let i = 0; i < p.n; i++) { let best = 0, sum = 0; for (let j = 0; j < 4; j++) { const w = sw.getComponent(i, j); sum += w; if (w > sw.getComponent(i, best)) best = j; } bone[p.from + i] = names[si.getComponent(i, best)]; if (Math.abs(sum - 1) > 0.02) loose++; }
	}
	const now = new Float32Array(NV * 3), v = V(), P = (i, o = V()) => o.fromArray(now, i * 3), attr = (k, i, o = V()) => { const p = parts.findLast((x) => x.from <= i); return o.fromBufferAttribute(p.geo.attributes[k], i - p.from); };
	const bend = () => { for (const p of parts) for (let i = 0, k = p.from * 3; i < p.n; i++, k += 3) { p.mesh.getVertexPosition(i, v).applyMatrix4(p.mesh.matrixWorld); now[k] = v.x; now[k + 1] = v.y; now[k + 2] = v.z; } };
	/** Every place a segment goes through some triangles. */
	function through(a, b, list) {
		const out = [], d = b.clone().sub(a), dx = d.x, dy = d.y, dz = d.z, ox = a.x, oy = a.y, oz = a.z;
		for (let i = 0; i < list.length; i += 3) { const p = list[i] * 3, q = list[i + 1] * 3, r = list[i + 2] * 3, ax = now[p], ay = now[p + 1], az = now[p + 2], e1x = now[q] - ax, e1y = now[q + 1] - ay, e1z = now[q + 2] - az, e2x = now[r] - ax, e2y = now[r + 1] - ay, e2z = now[r + 2] - az, hx = dy * e2z - dz * e2y, hy = dz * e2x - dx * e2z, hz = dx * e2y - dy * e2x, det = e1x * hx + e1y * hy + e1z * hz; if (det > -1e-12 && det < 1e-12) continue; const f = 1 / det, sx = ox - ax, sy = oy - ay, sz = oz - az, u = f * (sx * hx + sy * hy + sz * hz); if (u < 0 || u > 1) continue; const qx = sy * e1z - sz * e1y, qy = sz * e1x - sx * e1z, qz = sx * e1y - sy * e1x, w = f * (dx * qx + dy * qy + dz * qz); if (w < 0 || u + w > 1) continue; const t = f * (e2x * qx + e2y * qy + e2z * qz); if (t >= 0 && t <= 1) out.push(t); }
		return out.sort((x, y) => x - y);
	}

	// ---- the model by itself ----
	const rested = new Float32Array(NV * 3), edges = [];
	{
		actor.rested(); actor.root.updateMatrixWorld(true); bend(); rested.set(now); const key = new Map(), weld = new Int32Array(NV); for (let i = 0; i < NV; i++) { const k = [0, 1, 2].map((j) => Math.round(rested[i * 3 + j] * 2e4)).join(); if (!key.has(k)) key.set(k, i); weld[i] = key.get(k); }
		const count = new Map(), where = {}; let flat = 0, wrong = 0; const a = V(), b = V(), c = V(), m = V();
		for (let i = 0; i < idx.length; i += 3) {
			const t = [idx[i], idx[i + 1], idx[i + 2]], w = t.map((x) => weld[x]); P(t[0], a); P(t[1], b); P(t[2], c); if (b.clone().sub(a).cross(c.clone().sub(a)).length() / 2 < 1e-9 || w[0] === w[1] || w[1] === w[2] || w[0] === w[2]) { flat++; continue; }
			// The model's own shape here, before any bone moves it.
			m.set(0, 0, 0); for (const x of t) m.add(attr('inkN', x)); const g = t.map((x) => attr('position', x)), own = g[1].sub(g[0]).cross(g[2].sub(g[0])).normalize(); if (own.dot(m.normalize()) < -0.2) { wrong++; where[bone[t[0]]] = (where[bone[t[0]]] ?? 0) + 1; }
			for (let j = 0; j < 3; j++) { const p = w[j], q = w[(j + 1) % 3], k = p < q ? p * NV + q : q * NV + p; if (!count.has(k)) count.set(k, [t[j], t[(j + 1) % 3]]); }
		}
		for (const [x, y] of count.values()) { const l = Math.hypot(rested[x * 3] - rested[y * 3], rested[x * 3 + 1] - rested[y * 3 + 1], rested[x * 3 + 2] - rested[y * 3 + 2]); if (l > 0.004) edges.push(x, y, l); }
		const T = idx.length / 3; note('degenerados', (100 * flat) / T, 'modelo', 0); note('normais', (100 * wrong) / T, 'modelo', 0); notes.normais_viradas = where; note('pesos', (100 * loose) / NV, 'modelo', 0); note('sombra', [...parts.map((p) => p.mesh), ...actor.leva.map((o) => o.children[0])].filter((o) => !o.castShadow || !o.receiveShadow).length, 'modelo', 0);
	}
	/** Skin against its shape at rest. */
	function stretch(move, t) { let worst = 1, w2 = null; for (let i = 0; i < edges.length; i += 3) { const x = edges[i] * 3, y = edges[i + 1] * 3, k = Math.hypot(now[x] - now[y], now[x + 1] - now[y + 1], now[x + 2] - now[y + 2]) / edges[i + 2]; if (k > worst) { worst = k; w2 = edges[i]; } } note('esticada', worst, move, t, w2 !== null ? P(w2) : null); if (w2 !== null && worst > checks.esticada[3]) (notes[move] ??= {})[bone[w2]] = Math.max(notes[move]?.[bone[w2]] ?? 0, r2(worst)); }

	// ---- pictures to count ----
	const small = new THREE.WebGLRenderTarget(160, 160), px = new Uint8Array(160 * 160 * 4), flatShader = (body) => (p) => new THREE.ShaderMaterial({ side: THREE.DoubleSide, uniforms: { map: { value: p.own.map }, cut: { value: p.own.alphaTest } }, vertexShader: '#include <common>\n#include <skinning_pars_vertex>\nattribute float mark; varying vec2 vU; varying float vM;\nvoid main(){ vU = uv; vM = mark;\n#include <beginnormal_vertex>\n#include <skinbase_vertex>\n#include <skinnormal_vertex>\n#include <begin_vertex>\n#include <skinning_vertex>\n#include <project_vertex>\n}', fragmentShader: `uniform sampler2D map; uniform float cut; varying vec2 vU; varying float vM; void main(){ if (cut > 0. && texture2D(map, vU).a < cut) discard; ${body} }` });
	const inside = parts.map(flatShader('gl_FragColor = gl_FrontFacing ? vec4(0.,1.,0.,1.) : vec4(1.,0.,0.,1.);')), marked = parts.map(flatShader('gl_FragColor = vec4(step(.5, vM), 1., 0., 1.);'));
	const wear = (mats) => parts.forEach((p, i) => (p.mesh.material = mats ? mats[i] : p.own)), carried = (on) => actor.leva.forEach((o) => (o.visible = on));
	const look = (count) => { renderer.setRenderTarget(small); renderer.setClearColor(0, 0); renderer.clear(); renderer.render(scene, camera); renderer.readRenderTargetPixels(small, 0, 0, 160, 160, px); renderer.setRenderTarget(null); return count(px); };
	/** A camera that looks at a point: turn around it, height angle, how much it takes in. */
	function aim(p, turn, up, tall, aspect) { const cam = camera, d = tall / 2 / Math.tan((cam.fov * rad) / 2), a = turn * rad, e = up * rad; cam.aspect = aspect; cam.position.set(p.x + Math.sin(a) * Math.cos(e) * d, p.y + Math.sin(e) * d, p.z + Math.cos(a) * Math.cos(e) * d); cam.lookAt(p); cam.updateProjectionMatrix(); cam.updateMatrixWorld(true); }
	const seenInside = [];
	/** How much of what is seen, from eight sides, is red under some materials. */
	function red(mats, p, tall) { let worst = [0, 0]; wear(mats); actor.linhas(false); carried(false); ground.visible = false; for (let a = 0; a < 360; a += 45) { aim(p, a, 6, tall, 1); const x = look((q) => { let bad = 0, all = 0; for (let i = 0; i < q.length; i += 4) { if (q[i] > 128) bad++; if (q[i + 3] > 128) all++; } return (100 * bad) / (all || 1); }); if (x > worst[0]) worst = [x, a]; } wear(null); actor.linhas(true); carried(true); ground.visible = true; return worst; }
	/** The wrong side of the cloth, where nobody should see it. */
	function wrongSide(move, t, p, tall) { const w = red(inside, p, tall); note('avesso', w[0], move, t); if (w[0] > checks.avesso[3]) seenInside.push([w[0], move, t, w[1]]); }
	/** Its outline from the game's camera, with what it holds, seen from where it stood on guard. */
	function outlineOf(move, t, p, tall) { actor.ponha(move, t); aim(p, 0, 0, tall, 1); actor.linhas(false); ground.visible = false; const o = look((q) => { const o = new Uint8Array(160 * 160); for (let i = 0; i < o.length; i++) o[i] = q[i * 4 + 3] > 200 ? 1 : 0; return o; }); actor.linhas(true); ground.visible = true; return o; }
	/** Seen from the game, at its clearest moment, a movement is a different drawing from the guard. */
	function clear(m, p, tall) { const G = outlineOf('guarda', 0, p, tall); let best = 0, when = 0; for (let t = 0; t <= actor.MOVIMENTOS[m]; t += 0.05) { const o = outlineOf(m, t, p, tall); let both = 0, any = 0; for (let i = 0; i < o.length; i++) { if (o[i] && G[i]) both++; if (o[i] || G[i]) any++; } const d = 100 * (1 - both / any); if (d > best) { best = d; when = r2(t); } } note('igual', best, m, when); }
	/** From one frame to the next: no joint jumps. */
	function jolts(L, joints, m) { for (let f = 1; f < L.length; f++) { const a = L[f - 1], b = L[f]; for (const k of joints) { const s = deg(a.q[k].angleTo(b.q[k])), before = f > 1 ? deg(L[f - 2].q[k].angleTo(a.q[k])) : s, after = f + 1 < L.length ? deg(b.q[k].angleTo(L[f + 1].q[k])) : s, jump = s - Math.max(before, after) * 1.6; note('tranco', Math.max(0, jump), m, b.t, jump > 0 ? b.w?.[k] : undefined); } } }

	// ---- photographs ----
	const canvas = (w, h) => { renderer.setPixelRatio(1); const c = document.createElement('canvas'); c.width = w; c.height = h; const g = c.getContext('2d'); g.fillStyle = '#e3dac4'; g.fillRect(0, 0, w, h); g.font = '600 13px sans-serif'; return [c, g]; };
	function shot(g, x, y, w, h, p, turn, up, tall, label, mark) {
		renderer.setSize(w, h, false); aim(p, turn, up, tall, w / h); INK.width.value = 0.013 / tall; const r = actor.root.position; sun.position.set(1.1, 3.4, 3.7).add(V(r.x, 0, r.z)); sun.target.position.set(r.x, 0.9, r.z); sun.target.updateMatrixWorld(); renderer.setClearColor(0, 0); renderer.render(scene, camera); g.drawImage(renderer.domElement, x, y, w, h);
		if (mark) { const q = V(...mark).project(camera); g.strokeStyle = '#e0261b'; g.lineWidth = 3; g.beginPath(); g.arc(x + ((q.x + 1) / 2) * w, y + ((1 - q.y) / 2) * h, 17, 0, 7); g.stroke(); }
		g.fillStyle = 'rgba(43,31,26,.82)'; g.fillRect(x, y, g.measureText(label).width + 10, 19); g.fillStyle = '#fff'; g.fillText(label, x + 5, y + 14); g.strokeStyle = 'rgba(0,0,0,.18)'; g.lineWidth = 1; g.strokeRect(x + 0.5, y + 0.5, w - 1, h - 1);
	}
	/** The worst frame of everything that failed, from the game and from two more sides, with the place circled. */
	async function failures(centre, tall) {
		const bad = Object.entries(found).flatMap(([k, f]) => Object.entries(f.by).filter(([m]) => m in actor.MOVIMENTOS).map(([m, b]) => [k, m, b])).sort((a, b) => (checks[a[0]][4] === 'erro' ? 0 : 1) - (checks[b[0]][4] === 'erro' ? 0 : 1)).slice(0, 14);
		if (bad.length) { const [c, g] = canvas(1500, Math.ceil(bad.length / 2) * 270); bad.forEach(([k, m, b], i) => [0, 75, 180].forEach((a, j) => { actor.ponha(m, b.t); const p = b.where ? V(...b.where) : centre(); shot(g, (i % 2) * 750 + j * 250, Math.floor(i / 2) * 270, 250, 270, j ? p : centre(), a, 8, j ? 0.95 : tall, j ? `${a}°` : `${k} · ${m} ${b.t}s`, b.where); })); await jpg(c, 'falhas.jpg'); }
		if (seenInside.length) { const top = seenInside.sort((a, b) => b[0] - a[0]).filter((x, i, l) => l.findIndex((y) => y[1] === x[1]) === i).slice(0, 6), [c, g] = canvas(top.length * 250, 760); top.forEach(([v, m, t, a], i) => [0, 1].forEach((j) => { actor.ponha(m, t); if (!j) { wear(inside); actor.linhas(false); } shot(g, i * 250, j * 380, 250, 380, centre(), a, 6, tall * 0.88, j ? `${a}°` : `${m} ${t}s: ${r2(v)}%`); wear(null); actor.linhas(true); })); await jpg(c, 'avesso.jpg'); }
	}
	async function finish(times) {
		const report = { feito: new Date().toISOString(), triangulos: idx.length / 3, vertices: NV, tempos: times, esticou_em: notes, medidas: Object.fromEntries(Object.entries(found).filter(([, f]) => f.total).map(([k, f]) => { const [grupo, o_que, unidade, limite, peso] = checks[k], n = Object.values(f.by).length; return [k, { grupo, o_que, unidade, limite, menor_e_pior: least.has(k), passou: !n, peso, pior: f.worst && { valor: r2(f.worst.value), movimento: f.worst.move, t: f.worst.t }, falhas: Object.fromEntries(Object.entries(f.by).map(([m, b]) => [m, { quadros: b.frames, valor: r2(b.value), t: b.t, de: b.from, ate: b.to }])) }]; })) };
		await post('relatorio.json', JSON.stringify(report, null, 1)); await post('_fim', 'ok'); document.title = 'pronto';
	}
	return { moves, note, notes, parts, NV, idx, bone, now, P, attr, bend, through, rested, edges, stretch, inside, marked, wear, carried, look, aim, red, wrongSide, clear, jolts, canvas, shot, failures, finish };
}
