// A character put together from painted layers and bent by a skeleton, in WebGL. No libraries.
//
// Everything is measured in the base body's own picture (2048 x 2048, y down). All the outfits were painted over
// that same picture, so one mesh and one set of weights serve them all. A joint turns the paint around it little
// by little (each vertex by its share of the angle), so an elbow bends like cloth and nothing is ever cut.

export const J = {
	n: { ombro: [852, 482], cotovelo: [702, 712], pulso: [570, 926], mao: [538, 1012] },   // the arm nearer to us
	f: { ombro: [1204, 484], cotovelo: [1318, 706], pulso: [1484, 908], mao: [1530, 968] }, // the farther one
	pn: { quadril: [958, 1046], joelho: [918, 1428], tornozelo: [866, 1836], chao: [868, 1972] },
	pf: { quadril: [1136, 1046], joelho: [1140, 1418], tornozelo: [1128, 1796], chao: [1180, 1905] },
	cintura: [1042, 860], pescoco: [1036, 372], bacia: [1047, 1020]
};
const BODY = [420, 80, 1200, 1940], HEAD = [200, 90, 600, 870];
const HS = 0.8594, HX = 609.97, HY = -163.47; // the head's picture on the body
const STEP = 26;
const rad = Math.PI / 180;
export const clamp = (x, a, b) => Math.min(b, Math.max(a, x));
export const mix = (a, b, t) => a + (b - a) * t;
const smooth = (a, b, x) => { const t = clamp((x - a) / (b - a), 0, 1); return t * t * (3 - 2 * t); };
const ang = (a, b) => Math.atan2(b[1] - a[1], b[0] - a[0]);
const len = (a, b) => Math.hypot(b[0] - a[0], b[1] - a[1]);
const spin = (p, c, a) => { const s = Math.sin(a), k = Math.cos(a), x = p[0] - c[0], y = p[1] - c[1]; return [c[0] + x * k - y * s, c[1] + x * s + y * k]; };
/** An angle brought into [low, low + 360°). */
const within = (a, low) => { const t = Math.PI * 2; return ((a - low) % t + t) % t + low; };
const segment = (p, a, b) => { const x = b[0] - a[0], y = b[1] - a[1], t = clamp(((p[0] - a[0]) * x + (p[1] - a[1]) * y) / (x * x + y * y), 0, 1); return Math.hypot(p[0] - a[0] - x * t, p[1] - a[1] - y * t); };
const TRUNK = [[930, 400], [1130, 400], [1176, 560], [1168, 860], [1206, 1040], [892, 1040], [922, 860], [900, 560]];
function polygon(p, poly) { // signed distance, negative inside
	let d = 1e9, inside = false;
	for (let i = 0, j = poly.length - 1; i < poly.length; j = i++) {
		const a = poly[i], b = poly[j]; d = Math.min(d, segment(p, a, b));
		if (a[1] > p[1] !== b[1] > p[1] && p[0] < ((b[0] - a[0]) * (p[1] - a[1])) / (b[1] - a[1]) + a[0]) inside = !inside;
	}
	return inside ? -d : d;
}

// ---- the mesh and its weights, once ----
const cols = Math.ceil(BODY[2] / STEP), rows = Math.ceil(BODY[3] / STEP), N = (cols + 1) * (rows + 1);
const base = new Float32Array(N * 2);
const W = { n: [], f: [], nc: [], fc: [], nm: [], fm: [], peito: [], perna: [], lado: [], saia: [], joelho: [], pe: [], fora: [] };
for (let r = 0, i = 0; r <= rows; r++) for (let c = 0; c <= cols; c++, i++) {
	const p = [BODY[0] + (c * BODY[2]) / cols, BODY[1] + (r * BODY[3]) / rows]; base[i * 2] = p[0]; base[i * 2 + 1] = p[1];
	const trunk = polygon(p, TRUNK);
	for (const k of ['n', 'f']) {
		const a = J[k], arm = Math.min(segment(p, a.ombro, a.cotovelo) - mix(108, 62, smooth(20, 190, len(p, a.ombro))), segment(p, a.cotovelo, a.mao) - 50);
		W[k][i] = p[1] > 1130 ? 0 : smooth(58, -58, arm - trunk);
		const up = ang(a.ombro, a.cotovelo), down = ang(a.cotovelo, a.pulso), d = (up + down) / 2;
		W[k + 'c'][i] = smooth(-56, 56, (p[0] - a.cotovelo[0]) * Math.cos(d) + (p[1] - a.cotovelo[1]) * Math.sin(d));
		W[k + 'm'][i] = smooth(-26, 26, (p[0] - a.pulso[0]) * Math.cos(down) + (p[1] - a.pulso[1]) * Math.sin(down));
	}
	W.peito[i] = smooth(990, 700, p[1]);
	const middle = mix(1047, 1002, smooth(1150, 1800, p[1])), s = smooth(middle - 34, middle + 34, p[0]), near = mix(34, 7, smooth(1110, 1230, p[1]));
	W.lado[i] = smooth(middle - near, middle + near, p[0]); W.saia[i] = s; // trousers part at once, a coat's skirt little by little
	W.perna[i] = smooth(985, 1165, p[1]);
	const L = s < 0.5 ? J.pn : J.pf, axis = p[1] < L.joelho[1] ? mix(L.quadril[0], L.joelho[0], clamp((p[1] - 1046) / 380, 0, 1)) : L.joelho[0];
	W.fora[i] = smooth(70, 120, s < 0.5 ? axis - p[0] : p[0] - axis); // cloth hanging outside of the leg
	W.joelho[i] = smooth(L.joelho[1] - 74, L.joelho[1] + 74, p[1]);
	W.pe[i] = smooth(L.tornozelo[1] - 34, L.tornozelo[1] + 34, p[1]);
}

/** Two bones that reach for a point. side says which way the joint in the middle goes. */
function reach(a, t, l1, l2, side) {
	const d = clamp(len(a, t), Math.abs(l1 - l2) + 6, (l1 + l2) * 0.998), k = Math.acos(clamp((l1 * l1 + d * d - l2 * l2) / (2 * l1 * d), -1, 1)), to = ang(a, t), up = to + side * k;
	const m = [a[0] + Math.cos(up) * l1, a[1] + Math.sin(up) * l1], end = [a[0] + Math.cos(to) * d, a[1] + Math.sin(to) * d];
	const f = ang(m, end); return [up, f, m, [m[0] + Math.cos(f) * l2, m[1] + Math.sin(f) * l2]]; // the wrist is where the bones end, even halfway from one side to the other
}

// ---- pictures ----
/** Where a file is: beside the page, or inside it when everything was put in one file (ferramentas/juntar.py). */
export const url = (p) => globalThis.EMBUTIDO?.[p] ?? p;
const cache = new Map();
export function picture(name) {
	if (!cache.has(name)) cache.set(name, new Promise((ok) => { const i = new Image(); i.onload = () => ok(i); i.onerror = () => ok(null); i.src = url(`pecas/${name}.webp`); }));
	return cache.get(name);
}
const canvas = (w, h) => { const c = document.createElement('canvas'); c.width = w; c.height = h; return c; };
function tinted(img, color) {
	const c = canvas(img.width, img.height), g = c.getContext('2d');
	g.drawImage(img, 0, 0); g.globalCompositeOperation = 'multiply'; g.fillStyle = color; g.fillRect(0, 0, c.width, c.height);
	g.globalCompositeOperation = 'destination-in'; g.drawImage(img, 0, 0); return c;
}
const shade = (hex, k) => { const n = parseInt(hex.slice(1), 16); return `rgb(${[16, 8, 0].map((b) => Math.round(clamp(((n >> b) & 255) * k, 0, 255))).join()})`; };

/** The head's picture: skin, face, race, hair and what is worn, in the chosen colors. */
export async function face(look, mood = 0) {
	const c = canvas(HEAD[2], HEAD[3]), g = c.getContext('2d'), s = canvas(HEAD[2], HEAD[3]), k = s.getContext('2d');
	const eyes = mood ? `exolhos_${mood}` : `olhos_${look.olhos}`, mouth = mood ? `exboca_${mood}` : `boca_${look.boca}`, nose = `nariz_${look.nariz}`;
	const get = (n) => (KNOWN.has(n) ? picture(n) : null);
	const skin = await picture(look.raca ? `raca_${look.raca}_pele` : 'cabeca_pele'); k.drawImage(skin, 0, 0);
	k.globalCompositeOperation = 'multiply';
	for (const n of [nose, mouth, eyes]) { const i = await get(n + '_linha'); if (i) k.drawImage(i, 0, 0); }
	k.fillStyle = look.pele; k.fillRect(0, 0, s.width, s.height); k.globalCompositeOperation = 'destination-in'; k.drawImage(skin, 0, 0); g.drawImage(s, 0, 0);
	for (const n of [nose, mouth, eyes]) {
		let i = await get(n + '_tinta'); if (i) g.drawImage(i, 0, 0);
		i = await get(n + '_iris'); if (i) g.drawImage(tinted(i, shade(look.corOlhos, 1.25)), 0, 0);
		i = await get(n + '_sobrancelha'); if (i) g.drawImage(tinted(i, shade(look.corCabelo, 0.8)), 0, 0);
	}
	for (const a of [3, 4, 1, 6]) if (look.adornos.includes(a)) { const i = await picture(`adorno_${a}`); g.drawImage(a === 1 ? tinted(i, look.corCabelo) : i, 0, 0); }
	if (look.cabelo) g.drawImage(tinted(await picture(`cabelo_${look.cabelo}`), look.corCabelo), 0, 0);
	if (look.raca) g.drawImage(await picture(`raca_${look.raca}`), 0, 0);
	if (look.raca === 1) g.drawImage(tinted(await picture('raca_1_orelha'), look.pele), 0, 0);
	for (const a of [2, 5]) if (look.adornos.includes(a)) g.drawImage(await picture(`adorno_${a}`), 0, 0);
	return c;
}
let KNOWN = new Set();
export const known = (list) => (KNOWN = new Set(list));

const VS = 'attribute vec2 p;attribute vec2 u;varying vec2 v;uniform vec4 view;void main(){v=u;gl_Position=vec4(p*view.xy+view.zw,0.,1.);}';
const FS = 'precision mediump float;varying vec2 v;uniform sampler2D t;uniform vec4 f;void main(){vec4 c=texture2D(t,v);gl_FragColor=vec4(mix(c.rgb,f.rgb*c.a,f.a),c.a);}';

export class Boneco {
	constructor(cv, weapons, cape) {
		this.cv = cv; this.weapons = weapons; this.capeSize = cape;
		const gl = (this.gl = cv.getContext('webgl', { alpha: true, premultipliedAlpha: true, antialias: true }));
		const make = (type, src) => { const s = gl.createShader(type); gl.shaderSource(s, src); gl.compileShader(s); return s; };
		const pr = gl.createProgram(); gl.attachShader(pr, make(gl.VERTEX_SHADER, VS)); gl.attachShader(pr, make(gl.FRAGMENT_SHADER, FS)); gl.linkProgram(pr); gl.useProgram(pr);
		this.at = { p: gl.getAttribLocation(pr, 'p'), u: gl.getAttribLocation(pr, 'u'), view: gl.getUniformLocation(pr, 'view'), f: gl.getUniformLocation(pr, 'f') };
		this.vb = gl.createBuffer(); this.ub = gl.createBuffer(); this.ib = gl.createBuffer(); this.tex = {}; this.moods = {};
		gl.enable(gl.BLEND); gl.blendFunc(gl.ONE, gl.ONE_MINUS_SRC_ALPHA); gl.pixelStorei(gl.UNPACK_PREMULTIPLY_ALPHA_WEBGL, true);
		this.pos = new Float32Array(N * 2); this.posN = new Float32Array(N * 2); this.posF = new Float32Array(N * 2); this.uv = new Float32Array(N * 2);
		for (let i = 0; i < N; i++) { this.uv[i * 2] = (base[i * 2] - BODY[0]) / BODY[2]; this.uv[i * 2 + 1] = (base[i * 2 + 1] - BODY[1]) / BODY[3]; }
		this.soft = { hair: chain(), cape: chain() }; this.last = null; this.flash = [1, 1, 1, 0]; this.view = { x: 0, y: 0, s: 1 };
	}

	upload(key, img) {
		const gl = this.gl, t = this.tex[key]?.t ?? gl.createTexture(); gl.bindTexture(gl.TEXTURE_2D, t);
		gl.texImage2D(gl.TEXTURE_2D, 0, gl.RGBA, gl.RGBA, gl.UNSIGNED_BYTE, img);
		for (const [k, v] of [[gl.TEXTURE_WRAP_S, gl.CLAMP_TO_EDGE], [gl.TEXTURE_WRAP_T, gl.CLAMP_TO_EDGE], [gl.TEXTURE_MIN_FILTER, gl.LINEAR], [gl.TEXTURE_MAG_FILTER, gl.LINEAR]]) gl.texParameteri(gl.TEXTURE_2D, k, v);
		this.tex[key] = { t, w: img.width, h: img.height };
	}

	/** Dresses the character. The last call wins, however long the pictures of an earlier one take. */
	async dress(look) {
		const turn = (this.turn = (this.turn ?? 0) + 1), n = `${look.roupa}_${look.corpo}`;
		const [skin, cloth] = await Promise.all([picture(n + '_pele'), picture(n)]);
		const c = canvas(skin.width, skin.height), g = c.getContext('2d', { willReadFrequently: true });
		g.drawImage(tinted(skin, look.pele), 0, 0);
		if (look.tinta && look.roupa !== 'corpo') { g.save(); g.filter = `hue-rotate(${look.tinta}deg)`; g.drawImage(cloth, 0, 0); g.restore(); } else g.drawImage(cloth, 0, 0);
		const heads = await Promise.all([0, 1, 2, 3, 4, 5, 6].map((m) => face(look, m)));
		const backName = `cabelo_${look.cabelo}_tras`, back = look.cabelo && KNOWN.has(backName) ? tinted(await picture(backName), look.corCabelo) : null;
		const things = {};
		for (const [slot, w] of [['arma', look.arma], ['escudo', look.escudo], ['flecha', 'flecha']]) things[slot] = w ? await picture('arma_' + w) : null;
		const cape = look.capa ? tinted(await picture('capa'), look.corCapa ?? '#ffffff') : null;
		if (turn !== this.turn) return;
		this.look = look; this.upload('corpo', c); heads.forEach((h, i) => this.upload('cabeca' + i, h));
		if (back) this.upload('tras', back); this.back = !!back;
		for (const k in things) if (things[k]) this.upload(k, things[k]);
		if (cape) this.upload('capa', cape); this.cape = !!cape;
		this.triangles(g.getImageData(0, 0, c.width, c.height).data, c.width, c.height);
		return heads[0];
	}

	/** Which squares of the mesh have paint in them, and which part of the body each one is. */
	triangles(px, w, h) {
		const part = { tronco: [], f: [], n: [] };
		for (let r = 0; r < rows; r++) for (let c = 0; c < cols; c++) {
			let any = false;
			for (let y = Math.floor((r * h) / rows) - 1; y <= ((r + 1) * h) / rows + 1 && !any; y += 3) for (let x = Math.floor((c * w) / cols) - 1; x <= ((c + 1) * w) / cols + 1; x += 3) if (x >= 0 && y >= 0 && x < w && y < h && px[(y * w + x) * 4 + 3] > 8) { any = true; break; }
			if (!any) continue;
			const a = r * (cols + 1) + c, q = [a, a + 1, a + cols + 1, a + cols + 2], m = (k) => q.reduce((s, i) => s + W[k][i], 0) / 4;
			const two = [q[0], q[1], q[2], q[1], q[3], q[2]]; if (m('n') > 0.28) part.n.push(...two); if (m('f') > 0.28) part.f.push(...two); if (m('n') <= 0.5 && m('f') <= 0.5) part.tronco.push(...two);
		}
		this.part = Object.fromEntries(Object.entries(part).map(([k, v]) => [k, new Uint16Array(v)]));
	}

	// ---- the pose ----
	/** Where every joint goes for a pose, and every vertex with it. */
	pose(P, dt) {
		const L = this.look, leg = L.altura, trunkH = mix(1, L.altura, 0.45), wide = L.porte, big = L.cabeca;
		const shape = (p) => { // height and build, before any bending
			const y = p[1] > 1010 ? 1010 + (p[1] - 1010) * leg : 1010 + (p[1] - 1010) * trunkH, o = clamp(p[0] - 1043, -160, 160);
			return [p[0] + o * (wide - 1), y];
		};
		const at = (p) => shape(p), jn = {}, jf = {}, ln = {}, lf = {};
		for (const k in J.n) { jn[k] = at(J.n[k]); jf[k] = at(J.f[k]); }
		for (const k in J.pn) { ln[k] = at(J.pn[k]); lf[k] = at(J.pf[k]); }
		const u0 = ang(jn.ombro, jn.cotovelo), l0 = len(jn.ombro, jn.cotovelo), less = 1 - P.nl; // the nearer upper arm, foreshortened
		const short = (p, w = 1) => { if (!less) return p; const d = clamp((p[0] - jn.ombro[0]) * Math.cos(u0) + (p[1] - jn.ombro[1]) * Math.sin(u0), 0, l0) * less * w; return [p[0] - Math.cos(u0) * d, p[1] - Math.sin(u0) * d]; };
		const jn0 = { ...jn }; for (const k of ['cotovelo', 'pulso', 'mao']) jn[k] = short(jn[k]);
		const waist = at(J.cintura), neck = at(J.pescoco), hips = at(J.bacia), ground = ln.chao[1];
		const down = P.pz, root = [P.x, P.y];
		const pelvis = (p) => { const q = spin(p, hips, P.pr * rad); return [q[0] + root[0], q[1] + root[1] + down]; };
		const chestA = (P.cr + P.breath * 0.5) * rad, chest = (p) => pelvis(spin(p, waist, chestA));
		// Legs: the feet stay where the pose puts them, whatever the hips do.
		const legs = [[ln, P.fnx, P.fny, P.fnr, P.nk], [lf, P.ffx, P.ffy, P.ffr, P.fk]].map(([a, fx, fy, fr, bend]) => {
			const hip = pelvis(a.quadril), foot = [a.chao[0] + root[0] * P.foot + fx, a.chao[1] + fy + root[1]], heel = a.tornozelo, R = fr * rad, ankle = spin([foot[0] + heel[0] - a.chao[0], foot[1] + heel[1] - a.chao[1]], foot, R);
			const l1 = len(a.quadril, a.joelho), l2 = len(a.joelho, a.tornozelo), k = reach(hip, ankle, l1, l2, bend);
			const c1 = ang(a.quadril, a.joelho), c2 = ang(a.joelho, a.tornozelo), t = within(k[0] - c1 - P.pr * rad, -Math.PI), s = within(k[1] - c2 - (k[0] - c1), -Math.PI);
			return { a, t, s, f: R - (k[1] - c2), lift: 0 };
		});
		const legOf = (p, g, w1, w2, w3) => { let q = spin(p, g.a.tornozelo, g.f * w3); q = spin(q, g.a.joelho, g.s * w2); return pelvis(spin(q, g.a.quadril, g.t * w1)); };
		// Arms: they reach for the hands' places, given from each shoulder.
		const turn = P.pr * rad + chestA, SN = chest(jn.ombro), SF = chest(jf.ombro), hold = this.weapons[L.arma], out = { SN, SF };
		const arm = (a, S, wrist, side, low, handA) => {
			const l1 = len(a.ombro, a.cotovelo), l2 = len(a.cotovelo, a.pulso), k = reach(S, wrist, l1, l2, side), c1 = ang(a.ombro, a.cotovelo), c2 = ang(a.cotovelo, a.pulso);
			const s = within(k[0] - c1 - turn, low), e = within(k[1] - c2 - (k[0] - c1), -Math.PI);
			const palm = [a.mao[0] - a.pulso[0], a.mao[1] - a.pulso[1]], fore = k[1] - c2, h = handA, o = spin(palm, [0, 0], fore + h);
			return { a, s, e, h, wrist: k[3], elbow: k[2], fore: k[1], grip: [k[3][0] + o[0], k[3][1] + o[1]] };
		};
		const wa = P.wa * rad;
		const palmTurn = (fore, rod) => clamp(within(rod - (fore - 1.35), -Math.PI) * 0.35, -0.5, 0.5); // the fist follows what it holds, a little
		const wantN = [SN[0] + P.nx, SN[1] + P.ny];
		let A = arm(jn, SN, wantN, P.nb, -235 * rad, 0); A = arm(jn, SN, wantN, P.nb, -235 * rad, hold && !hold.bow ? palmTurn(A.fore, wa) : 0);
		let grip = A.grip, B;
		const free = [SF[0] + P.fx, SF[1] + P.fy];
		B = arm(jf, SF, free, P.fb, -215 * rad, 0);
		if (hold?.two && P.g2 > 0.01) { // the other hand goes along the shaft
			const p = [grip[0] + Math.cos(wa) * hold.two * P.gd, grip[1] + Math.sin(wa) * hold.two * P.gd];
			for (let i = 0; i < 3; i++) { const o = [B.grip[0] - B.wrist[0], B.grip[1] - B.wrist[1]]; B = arm(jf, SF, [mix(free[0], p[0] - o[0], P.g2), mix(free[1], p[1] - o[1], P.g2)], P.fb, -215 * rad, palmTurn(B.fore, wa) * P.g2); }
		}
		// Every vertex of the body.
		const pos = this.pos, swell = P.breath * 0.006, yaw = P.yaw, coat = L.roupa === 'manto';
		// A shoulder bends like cloth up to a point; past it, the arm slides over the trunk instead of twisting it.
		const cutN = smooth(62 * rad, 118 * rad, Math.abs(A.s)), cutF = smooth(62 * rad, 118 * rad, Math.abs(B.s));
		const place = (i, wn, wf, pos) => {
			let p = [base[i * 2], base[i * 2 + 1]];
			const cx = 1043, u = clamp((p[0] - cx) / 190, -1, 1), tr = (1 - wn) * (1 - wf) * smooth(1250, 900, p[1]);
			p = shape(p);
			if (wn > 0.02 && wide !== 1) p = thick(p, jn0, wide); else if (wf > 0.02 && wide !== 1) p = thick(p, jf, wide);
			p[0] += (yaw * 26 * (1 - u * u) + (p[0] - cx) * swell) * tr;
			if (wn > 0.001) { p = short(p, wn); p = spin(p, jn.pulso, A.h * W.nm[i] * wn); p = spin(p, jn.cotovelo, A.e * W.nc[i] * wn); p = spin(p, jn.ombro, A.s * wn); }
			if (wf > 0.001) { p = spin(p, jf.pulso, B.h * W.fm[i] * wf); p = spin(p, jf.cotovelo, B.e * W.fc[i] * wf); p = spin(p, jf.ombro, B.s * wf); }
			const w1 = W.perna[i] * (1 - Math.max(wn, wf));
			if (w1 > 0.001) {
				const side = coat ? W.saia : W.lado, sk = coat ? 1 - W.fora[i] * 0.86 * (1 - smooth(1560, 1640, base[i * 2 + 1])) : 1, s = side[i];
				let q; if (s < 0.01) q = legOf(p, legs[0], w1, W.joelho[i] * sk, W.pe[i] * sk); else if (s > 0.99) q = legOf(p, legs[1], w1, W.joelho[i] * sk, W.pe[i] * sk);
				else { const a = legOf(p, legs[0], w1, W.joelho[i] * sk, W.pe[i]), b = legOf(p, legs[1], w1, W.joelho[i] * sk, W.pe[i]); q = [mix(a[0], b[0], s), mix(a[1], b[1], s)]; }
				if (coat && W.fora[i] > 0) q[0] += this.soft.cape.off[2] * 0.25 * W.fora[i] * w1; // the skirt follows late
				pos[i * 2] = q[0]; pos[i * 2 + 1] = q[1];
			} else { p = pelvis(spin(p, waist, chestA * Math.max(W.peito[i], wn, wf))); pos[i * 2] = p[0]; pos[i * 2 + 1] = p[1]; }
		};
		for (let i = 0; i < N; i++) {
			const n = W.n[i], f = W.f[i]; place(i, n * (1 - cutN * (n < 0.98)), f * (1 - cutF * (f < 0.98)), pos);
			for (const [w, cut, to] of [[n, cutN, this.posN], [f, cutF, this.posF]]) { if (w > 0.02 && w < 0.98 && cut > 0) place(i, to === this.posN ? mix(n, 1, cut) : 0, to === this.posF ? mix(f, 1, cut) : 0, to); else { to[i * 2] = pos[i * 2]; to[i * 2 + 1] = pos[i * 2 + 1]; } }
		}
		// Head, hair and cape.
		const nk = chest(neck), ha = turn * 0.45 + P.hr * rad, onHead = (x, y, late = 0) => { // a point of the head's picture
			const q = [(x * HS + HX - J.pescoco[0]) * big, (y * HS + HY - J.pescoco[1]) * big]; q[0] += P.yaw * 16 * (1 - clamp((x - 515) / 130, -1, 1) ** 2) * clamp((690 - y) / 120, 0, 1);
			const r = spin(q, [0, 0], ha * (1 - late * 0.75)); return [nk[0] + r[0], nk[1] + r[1]];
		};
		sway(this.soft.hair, nk[0], nk[1], dt, P.wind, 1); sway(this.soft.cape, SN[0], SN[1], dt, P.wind, 1.5);
		const tail = (q, y, from, to) => { const t = clamp((y - from) / (to - from), 0, 1), k = t * 4, i = Math.min(3, Math.floor(k)); q[0] += mix(this.soft.hair.off[i], this.soft.hair.off[i + 1], k - i) * 0.8; return q; };
		const long = L.cabelo === 'tranca';
		this.headMesh = grid(10, 16, HEAD, (x, y) => long ? tail(onHead(x, y, smooth(600, 900, y)), y, 580, 900) : onHead(x, y));
		this.backMesh = grid(8, 18, HEAD, (x, y) => tail(onHead(x, y, smooth(480, 860, y)), y, 420, 930));
		const cw = this.capeSize[0], ch = this.capeSize[1] * mix(1, leg, 0.7), low = ground + 6;
		this.capeMesh = grid(8, 14, [0, 0, 1, 1], (u, v) => {
			const top = chest([mix(jn.ombro[0] + 12, jf.ombro[0] - 26, u), jn.ombro[1] - 62 + Math.abs(u - 0.5) * 60]), k = v * 4, i = Math.min(3, Math.floor(k)), o = mix(this.soft.cape.off[i], this.soft.cape.off[i + 1], k - i);
			const w = mix(1, 0.92, v), x = top[0] + (u - 0.5) * (cw * w - 300) * smooth(0, 0.75, v) + o + Math.sin(this.time * 2.1 + u * 5 + v * 4) * 9 * v * (1 + P.wind), y = top[1] + v * ch - Math.abs(o) * 0.28 * v;
			return [x, Math.min(y, low - (1 - v) * 40)];
		});
		// What is held.
		const bowGrip = B.grip; Object.assign(out, { grip, wa, bowGrip, A, B, nk, ground, head: onHead(515, 470), root, eye: onHead(560, 480) });
		if (hold?.bow) { out.grip = bowGrip; out.hand = A.grip; }
		if (hold) {
			const g = out.grip, tip = (d, side = 0) => [g[0] + Math.cos(wa) * d - Math.sin(wa) * side, g[1] + Math.sin(wa) * d + Math.cos(wa) * side];
			out.tip = hold.bow ? tip(60) : tip(hold.size[hold.wide ? 0 : 1] * (1 - hold.hold)); out.mid = hold.bow ? g : tip(hold.size[hold.wide ? 0 : 1] * (1 - hold.hold) * 0.45); out.point = tip;
		}
		this.time = (this.time ?? 0) + dt; this.P = P; this.o = out; return out;
	}

	// ---- drawing ----
	mesh(key, pos, uv, idx) {
		const gl = this.gl, t = this.tex[key]; if (!t) return; gl.bindTexture(gl.TEXTURE_2D, t.t);
		for (const [b, d, a] of [[this.vb, pos, this.at.p], [this.ub, uv, this.at.u]]) { gl.bindBuffer(gl.ARRAY_BUFFER, b); gl.bufferData(gl.ARRAY_BUFFER, d, gl.STREAM_DRAW); gl.enableVertexAttribArray(a); gl.vertexAttribPointer(a, 2, gl.FLOAT, false, 0, 0); }
		gl.bindBuffer(gl.ELEMENT_ARRAY_BUFFER, this.ib); gl.bufferData(gl.ELEMENT_ARRAY_BUFFER, idx, gl.STREAM_DRAW); gl.drawElements(gl.TRIANGLES, idx.length, gl.UNSIGNED_SHORT, 0);
	}
	/** A flat thing: its size, the point of it that sits at g (0..1), its angle, and what angle it was painted at. */
	thing(key, size, hx, hy, g, a, sx = 1) {
		const [w, h] = size, q = [[0, 0], [1, 0], [0, 1], [1, 1]], p = new Float32Array(8);
		q.forEach(([u, v], i) => { const r = spin([(u - hx) * w * sx, (v - hy) * h], [0, 0], a); p[i * 2] = g[0] + r[0]; p[i * 2 + 1] = g[1] + r[1]; });
		this.mesh(key, p, new Float32Array([0, 0, 1, 0, 0, 1, 1, 1]), new Uint16Array([0, 1, 2, 1, 3, 2]));
	}
	/** view: how the base's coordinates land on the canvas (pixels). */
	draw(view, debug) {
		const gl = this.gl, { width: w, height: h } = this.cv, P = this.P, o = this.o, hold = this.weapons[this.look.arma], q = Math.PI / 2;
		gl.viewport(0, 0, w, h); gl.clearColor(0, 0, 0, 0); gl.clear(gl.COLOR_BUFFER_BIT);
		gl.uniform4f(this.at.view, (2 * view.s) / w, (-2 * view.s) / h, (2 * view.x) / w - 1, 1 - (2 * view.y) / h); gl.uniform4f(this.at.f, ...this.flash);
		const M = (key, m) => this.mesh(key, m.p, m.u, m.i);
		if (this.cape) M('capa', this.capeMesh);
		if (this.back) M('tras', this.backMesh);
		const arma = () => {
			if (!hold) return;
			if (hold.bow) this.thing('arma', hold.size, hold.grip ?? 0.86, 0.5, o.grip, o.wa, 1);
			else if (hold.wide) this.thing('arma', hold.size, hold.hold, 0.42, o.grip, o.wa);
			else this.thing('arma', hold.size, 0.5, 1 - hold.hold, o.grip, o.wa + q, P.flip ? -1 : 1);
		};
		this.mesh('corpo', this.pos, this.uv, this.part.tronco);
		if (P.behind > 0.5) arma();
		M('cabeca' + (P.ex | 0), this.headMesh);
		if (P.behind <= 0.5) arma();
		this.mesh('corpo', this.posF, this.uv, this.part.f);
		if (this.look.escudo) { const s = this.weapons[this.look.escudo], f = P.shield; this.thing('escudo', s.size, 0.5, 0.46, [mix(o.B.wrist[0], o.B.grip[0], 0.5) + 6, mix(o.B.wrist[1], o.B.grip[1], 0.5)], clamp((o.B.fore - 0.9) * 0.16, -0.5, 0.5) + P.sa * rad, f); }
		if (hold?.bow && P.arrow > 0.5) { const n = o.nock, a = Math.atan2(o.grip[1] - n[1], o.grip[0] - n[0]); this.thing('flecha', this.weapons.flecha.size, 0.02, 0.5, n, P.draw > 0.05 ? a : o.wa); }
		this.mesh('corpo', this.posN, this.uv, this.part.n);
	}
}

const thick = (p, a, k) => { // a limb thicker or thinner around its own bone
	const up = segment(p, a.ombro, a.cotovelo) < segment(p, a.cotovelo, a.mao), b = up ? [a.ombro, a.cotovelo] : [a.cotovelo, a.mao], x = b[1][0] - b[0][0], y = b[1][1] - b[0][1], t = ((p[0] - b[0][0]) * x + (p[1] - b[0][1]) * y) / (x * x + y * y);
	const q = [b[0][0] + x * t, b[0][1] + y * t], s = 1 + (k - 1) * 0.8; return [q[0] + (p[0] - q[0]) * s, q[1] + (p[1] - q[1]) * s];
};
function grid(c, r, box, f) {
	const p = new Float32Array((c + 1) * (r + 1) * 2), u = new Float32Array(p.length), i = new Uint16Array(c * r * 6); let k = 0, n = 0;
	for (let y = 0; y <= r; y++) for (let x = 0; x <= c; x++, k += 2) { const q = f(box[0] + (x * box[2]) / c, box[1] + (y * box[3]) / r); p[k] = q[0]; p[k + 1] = q[1]; u[k] = x / c; u[k + 1] = y / r; }
	for (let y = 0; y < r; y++) for (let x = 0; x < c; x++) { const a = y * (c + 1) + x; i.set([a, a + 1, a + c + 1, a + 1, a + c + 2, a + c + 1], n); n += 6; }
	return { p, u, i };
}
/** What hangs (hair, a cape): each stretch follows the one above it, late. */
const chain = () => ({ off: [0, 0, 0, 0, 0], vel: [0, 0, 0, 0, 0], x: null, y: null, t: 0 });
function sway(c, x, y, dt, wind, k) {
	if (c.x === null) { c.x = x; c.y = y; }
	const d = Math.min(dt, 1 / 30), vx = d > 0 ? (x - c.x) / Math.max(dt, 1 / 120) : 0; c.x = x; c.y = y; c.t += dt;
	for (let i = 1; i < 5; i++) {
		const goal = c.off[i - 1] * 1.25 - clamp(vx * 0.05 * k * i * 0.5, -190, 190) - (Math.sin(c.t * 1.7 + i * 0.7) * 5 + 4) * k * i * 0.35 * (0.6 + wind * 3) - wind * 16 * i * k;
		c.vel[i] += ((goal - c.off[i]) * 95 - c.vel[i] * 11) * d; c.off[i] += c.vel[i] * d;
	}
}
