// Every weapon and shield, built from a few big facets and painted here, face by face, as the characters are: darker at the
// ends and in the hollows, lighter on the edges that catch the light. Meters. A weapon goes along y and its fist closes at 0.
import * as THREE from 'three';

export const V = (x = 0, y = 0, z = 0) => new THREE.Vector3(x, y, z);
export const ACO = '#98a3a9';
export const FERRO = '#686f76';
export const BRONZE = '#a8743a';
export const COURO = '#5d3c28';
export const PAU = '#7d5839';
export const PAU_ESCURO = '#5f412c';

/** The same dice for everybody: a weapon looks the same each time it is made. */
const dado = (n) => {
	const x = Math.sin(n * 127.1 + 311.7) * 43758.5453;
	return x - Math.floor(x);
};

/** Brush work to lay over a color: long strokes for wood, soft smears and a few scratches for metal, blots for leather. */
const pinceis = {};
function pincel(tipo) {
	if (pinceis[tipo]) return pinceis[tipo];
	const n = 512;
	const c = Object.assign(document.createElement('canvas'), { width: n, height: n });
	const g = c.getContext('2d');
	g.fillStyle = '#dcdcdc';
	g.fillRect(0, 0, n, n);
	const traco = (i, comprido, largo, forte, torto) => {
		const [x, y, l, w] = [dado(i) * n, dado(i + 0.3) * n, comprido * (0.4 + dado(i + 0.5)), largo * (0.4 + dado(i + 0.7))];
		const claro = dado(i + 0.9) > 0.5;
		g.strokeStyle = claro ? `rgba(255,252,240,${forte * 1.1})` : `rgba(52,38,44,${forte})`;
		g.lineWidth = w;
		g.lineCap = 'round';
		for (const [dx, dy] of [[0, 0], [n, 0], [-n, 0], [0, n], [0, -n]]) { // strokes that leave one side come in by the other
			g.beginPath();
			g.moveTo(x + dx, y + dy);
			g.quadraticCurveTo(x + dx + torto * (dado(i + 0.2) - 0.5) * 60, y + dy + l / 2, x + dx + torto * (dado(i + 0.4) - 0.5) * 40, y + dy + l);
			g.stroke();
		}
	};
	if (tipo === 'madeira') for (let i = 0; i < 230; i++) traco(i, 260, i % 5 ? 7 : 2.4, i % 5 ? 0.13 : 0.42, 0.7);
	if (tipo === 'metal') {
		g.filter = 'blur(20px)';
		for (let i = 0; i < 44; i++) traco(i + 500, 300, 90, 0.05, 2.4);
		g.filter = 'none';
		for (let i = 0; i < 26; i++) traco(i + 900, 70, 2, 0.24, 1.2);
	}
	if (tipo === 'papel') {
		g.filter = 'blur(6px)';
		for (let i = 0; i < 40; i++) traco(i + 2100, 120, 40, 0.035, 3);
		g.filter = 'none';
	}
	if (tipo === 'couro') {
		g.filter = 'blur(3px)';
		for (let i = 0; i < 240; i++) traco(i + 1300, 34, 24, 0.14, 3);
		g.filter = 'none';
	}
	const map = new THREE.CanvasTexture(c);
	map.wrapS = map.wrapT = THREE.RepeatWrapping;
	map.colorSpace = THREE.SRGBColorSpace;
	map.anisotropy = 8;
	return (pinceis[tipo] = map);
}
const FEITO = { [ACO]: 'metal', [FERRO]: 'metal', [BRONZE]: 'metal', [COURO]: 'couro', '#c4ccd0': 'metal', '#cfd9de': 'metal', '#7fc4e6': 'metal', '#f0a93a': 'metal', '#2f3f63': 'couro', '#b98a35': 'metal', '#8f6526': 'metal', '#efe6cf': 'papel', '#8d969c': 'metal', '#565e65': 'metal' };

/** Paints a shape face by face. sombra(p) says how light a place is, 1 being the color itself. */
export function pinta(g, cor, { sombra = () => 1, mancha = 0.05, brilho = {}, feito = FEITO[cor] ?? 'madeira', passo = 0.3 } = {}) {
	const geo = g.index ? g.toNonIndexed() : g;
	geo.deleteAttribute('uv');
	geo.computeVertexNormals();
	const p = geo.attributes.position;
	const base = new THREE.Color(cor);
	const c = new Float32Array(p.count * 3);
	const v = V();
	const uv = new Float32Array(p.count * 2);
	const normal = geo.attributes.normal;
	const lado = V();
	for (let i = 0; i < p.count; i += 3) {
		// The brush goes along y; on faces that look up or down, along x.
		v.fromBufferAttribute(normal, i);
		const deitada = Math.abs(v.y) > 0.8;
		if (deitada) lado.set(0, 0, 1);
		else lado.set(v.z, 0, -v.x).normalize();
		const salto = dado(i * 0.37) * 0.8;
		for (let j = 0; j < 3; j++) {
			v.fromBufferAttribute(p, i + j);
			uv[(i + j) * 2] = v.dot(lado) / passo + (feito === 'couro' ? salto : 0);
			uv[(i + j) * 2 + 1] = (deitada ? v.x : v.y) / passo + (feito === 'couro' ? salto : 0);
		}
		const face = 1 + (dado(i / 3 + p.count) - 0.5) * 2 * mancha;
		for (let j = 0; j < 3; j++) {
			const k = 1.22 * face * sombra(v.fromBufferAttribute(p, i + j));
			// Shadows go a little to the violet and lights to the yellow, as in the painted clothes.
			c.set([base.r * k * (k > 1 ? 1.03 : 1), base.g * k, base.b * k * (k < 1 ? 1.05 : 0.96)], (i + j) * 3);
		}
	}
	geo.setAttribute('color', new THREE.BufferAttribute(c, 3));
	geo.setAttribute('uv', new THREE.BufferAttribute(uv, 2));
	return new THREE.Mesh(geo, new THREE.MeshLambertMaterial({ map: pincel(feito), vertexColors: true, flatShading: true, side: THREE.DoubleSide, ...brilho }));
}

/** Rings of points one above the other, closed at both ends. Each ring: [y, [[x, z], ...]]. */
export function pilha(rings) {
	const pos = [];
	const t = (...ps) => ps.forEach(([x, y, z]) => pos.push(x, y, z));
	const at = (r, i) => {
		const [y, pts] = rings[r];
		const [x, z] = pts[i % pts.length];
		return [x, y, z];
	};
	for (let r = 1; r < rings.length; r++) {
		for (let i = 0; i < rings[r][1].length; i++) {
			t(at(r - 1, i), at(r - 1, i + 1), at(r, i));
			t(at(r - 1, i + 1), at(r, i + 1), at(r, i));
		}
	}
	for (const r of [0, rings.length - 1]) for (let i = 1; i < rings[r][1].length - 1; i++) t(at(r, 0), at(r, i), at(r, i + 1));
	const g = new THREE.BufferGeometry();
	g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3));
	return g;
}
export const roda = (n, rx, rz = rx, a0 = 0) => Array.from({ length: n }, (_, i) => [Math.cos(a0 + (i / n) * Math.PI * 2) * rx, Math.sin(a0 + (i / n) * Math.PI * 2) * rz]);

/** A flat shape with a thick middle and thin edges: pts go around it in x, y; meio is what stays thick. */
export function lamina(pts, meio, t) {
	const pos = [];
	const n = pts.length;
	for (const s of [1, -1]) {
		for (let i = 0; i < n; i++) {
			const [a, b, c, d] = [pts[i], pts[(i + 1) % n], meio[i], meio[(i + 1) % n]];
			for (const [x, y, z] of [[...a, 0], [...b, 0], [...c, s * t], [...b, 0], [...d, s * t], [...c, s * t]]) pos.push(x, y, z);
		}
		const [mx, my] = [meio.reduce((k, m) => k + m[0], 0) / n, meio.reduce((k, m) => k + m[1], 0) / n];
		for (let i = 0; i < n; i++) for (const [x, y] of [meio[i], meio[(i + 1) % n], [mx, my]]) pos.push(x, y, s * t);
	}
	const g = new THREE.BufferGeometry();
	g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3));
	return g;
}

/** A stick that follows points, thinner or thicker along the way. */
export function galho(pts, raio, cor, lados = 6) {
	const curve = new THREE.CatmullRomCurve3(pts);
	const n = Math.max(3, pts.length * 2);
	const g = new THREE.TubeGeometry(curve, n, 1, lados);
	const p = g.attributes.position;
	const v = V();
	const at = V();
	for (let i = 0; i <= n; i++) {
		curve.getPointAt(i / n, at);
		for (let j = 0; j <= lados; j++) {
			const q = i * (lados + 1) + j;
			v.fromBufferAttribute(p, q).sub(at).multiplyScalar(raio(i / n)).add(at);
			p.setXYZ(q, v.x, v.y, v.z);
		}
	}
	return pinta(g, cor, { mancha: 0.09 });
}
export const cabo = (de, ate, r, cor = PAU, lados = 7) => pinta(pilha([[de, roda(lados, r * 0.9)], [(de + ate) / 2, roda(lados, r)], [ate, roda(lados, r * 0.92)]]), cor, { mancha: 0.08 });
/** Leather wound around a handle: rings, one lighter and one darker. */
export function empunha(de, ate, r, cor = COURO) {
	const n = Math.max(2, Math.round((ate - de) / 0.028));
	const g = new THREE.Group();
	for (let i = 0; i < n; i++) {
		const [a, b] = [de + ((ate - de) * i) / n, de + ((ate - de) * (i + 1)) / n];
		g.add(pinta(pilha([[a, roda(7, r)], [(a + b) / 2, roda(7, r * 1.14)], [b, roda(7, r)]]), cor, { sombra: () => (i % 2 ? 0.82 : 1.08) }));
	}
	return g;
}
export const anel = (y, r, h = 0.03, cor = BRONZE) => pinta(pilha([[y - h / 2, roda(8, r)], [y, roda(8, r * 1.12)], [y + h / 2, roda(8, r)]]), cor);
export const pedra = (r, cor, luz) => {
	const m = pinta(new THREE.IcosahedronGeometry(r, 0), cor, { mancha: 0.16, brilho: { emissive: luz, emissiveIntensity: 0.55 } });
	m.name = 'pedra';
	return m;
};
export const junta = (...os) => {
	const g = new THREE.Group();
	g.add(...os.flat());
	return g;
};
export const poe = (o, x, y, z = 0, rz = 0) => {
	o.position.set(x, y, z);
	o.rotation.z = rz;
	return o;
};
export const fio = (y0, y1) => (v) => 0.7 + 0.26 * ((v.y - y0) / (y1 - y0)) + (Math.abs(v.z) < 0.002 ? 0.42 : 0);

/** A strip of cloth that hangs. */
export const tira = (l, cor) => pinta(pilha([[-l, roda(4, 0.017, 0.004)], [-l * 0.5, roda(4, 0.013, 0.004)], [0, roda(4, 0.009, 0.004)]]), cor, { feito: 'couro' });

// ---- one hand ----
function gume(L, w, t, y0, ponta = 0.16) {
	const a = [[w, y0], [w * 0.9, y0 + L - ponta], [0, y0 + L], [-w * 0.9, y0 + L - ponta], [-w, y0]];
	const m = [[w * 0.28, y0], [w * 0.24, y0 + L - ponta], [0, y0 + L - ponta * 0.35], [-w * 0.24, y0 + L - ponta], [-w * 0.28, y0]];
	return pinta(lamina(a, m, t), ACO, { sombra: fio(y0, y0 + L), mancha: 0.02 });
}
/** The plain sword of a fair: short and broad, with a wooden grip. */
export function espada() {
	const guarda = pinta(pilha([[-0.13, roda(6, 0.02, 0.022)], [-0.03, roda(6, 0.026, 0.03)], [0.03, roda(6, 0.026, 0.03)], [0.13, roda(6, 0.02, 0.022)]]), FERRO);
	guarda.rotation.z = Math.PI / 2;
	guarda.position.y = 0.085;
	return junta(gume(0.58, 0.056, 0.016, 0.09), guarda, cabo(-0.09, 0.075, 0.019, '#a57a4a'), poe(pinta(new THREE.IcosahedronGeometry(0.031, 0), FERRO), 0, -0.11));
}
/** The edge of an axe looks along x. */
function machadinha(y, alto, longe, t, dentes = false) {
	const gume = dentes ? [[0.9, 0.52], [0.97, 0.34], [0.89, 0.27], [1.0, 0.14], [1.02, -0.02], [0.92, -0.08], [1.0, -0.2], [0.93, -0.33], [0.9, -0.5]] : [[0.9, 0.52], [1, 0.16], [1.02, -0.12], [0.88, -0.5]];
	const a = [[0.012, y + alto * 0.24], [longe * 0.55, y + alto * 0.3], ...gume.map(([x, v]) => [longe * x, y + alto * v]), [longe * 0.5, y - alto * 0.26], [0.012, y - alto * 0.22]];
	const m = a.map(([x, v], i) => (i > 1 && i < 2 + gume.length ? [longe * 0.7, y + (v - y) * 0.72] : [x, v]));
	return pinta(lamina(a, m, t), ACO, { sombra: (v) => (v.x > longe * 0.74 ? 1.38 : 0.62 + (v.x / longe) * 0.3), mancha: 0.03 });
}
/** dentes: an old edge, with pieces missing. */
export function machado({ dentes = true } = {}) {
	const topo = 0.4;
	const costas = junta(pinta(pilha([[topo - 0.062, roda(6, 0.026)], [topo - 0.04, roda(6, 0.036)], [topo + 0.04, roda(6, 0.036)], [topo + 0.062, roda(6, 0.026)]]), FERRO), poe(pinta(pilha([[-0.045, roda(5, 0.022)], [0.02, roda(5, 0.03)]]), FERRO), -0.045, topo, 0, Math.PI / 2), anel(topo - 0.052, 0.0365, 0.022), anel(topo + 0.052, 0.0365, 0.022));
	return junta(cabo(-0.13, topo + 0.08, 0.019), costas, machadinha(topo, 0.26, 0.19, 0.02, dentes), empunha(-0.09, 0.08, 0.021), anel(-0.135, 0.022, 0.03, FERRO));
}
export function malho() {
	const topo = 0.42;
	const cabeca = pinta(pilha([[-0.13, roda(8, 0.058)], [-0.105, roda(8, 0.075)], [-0.05, roda(8, 0.066)], [0.05, roda(8, 0.066)], [0.105, roda(8, 0.075)], [0.13, roda(8, 0.058)]]), FERRO, { sombra: (v) => (Math.abs(v.y) > 0.1 ? 1.22 : 0.92), mancha: 0.06 });
	cabeca.rotation.z = Math.PI / 2;
	cabeca.position.y = topo;
	const cintas = [-0.045, 0.045].map((x) => {
		const c = anel(0, 0.069, 0.022);
		c.rotation.z = Math.PI / 2;
		c.position.set(x, topo, 0);
		return c;
	});
	return junta(cabo(-0.13, topo, 0.021), cabeca, cintas, empunha(-0.1, 0.08, 0.023), anel(-0.135, 0.024));
}

// ---- two hands ----
/** gelo: the great sword of the mountain pass, its blade a splinter of ice. */
export function espadao({ gelo = false } = {}) {
	const guarda = pinta(pilha([[-0.19, roda(6, 0.014, 0.018)], [-0.15, roda(6, 0.03, 0.032)], [-0.03, roda(6, 0.026, 0.034)], [0.03, roda(6, 0.026, 0.034)], [0.15, roda(6, 0.03, 0.032)], [0.19, roda(6, 0.014, 0.018)]]), FERRO);
	guarda.rotation.z = Math.PI / 2;
	guarda.position.y = 0.1;
	const sulco = poe(pinta(new THREE.BoxGeometry(0.017, 0.4, 0.043), '#77828a', { feito: 'metal' }), 0, 0.33);
	if (gelo) {
		const lado = [[0.07, 0.1], [0.062, 0.2], [0.074, 0.27], [0.06, 0.36], [0.068, 0.48], [0.055, 0.56], [0.06, 0.68], [0.044, 0.8]];
		const a = [...lado, [0.004, 0.98], ...[...lado].reverse().map(([x, y], i) => [-x * (i % 2 ? 0.9 : 1.08), y + (i % 2 ? 0.02 : -0.015)])];
		const lasca = pinta(lamina(a, a.map(([x, y]) => [x * 0.36, y > 0.95 ? 0.9 : y]), 0.024), '#8cc6e4', { feito: 'metal', mancha: 0.16, sombra: (v) => (Math.abs(v.z) < 0.002 ? 1.35 : 0.86 + v.y * 0.2), brilho: { emissive: '#1d5f94', emissiveIntensity: 0.3 } });
		return junta(lasca, guarda, empunha(-0.3, 0.085, 0.019, '#2b2a30'), poe(pinta(new THREE.IcosahedronGeometry(0.04, 0), FERRO), 0, -0.335));
	}
	return junta(gume(0.84, 0.068, 0.02, 0.1, 0.18), sulco, guarda, empunha(-0.3, 0.085, 0.019), poe(pinta(new THREE.IcosahedronGeometry(0.04, 0), FERRO), 0, -0.335));
}
export function machadao() {
	const topo = 0.66;
	const outro = machadinha(topo, 0.36, 0.25, 0.026);
	outro.rotation.y = Math.PI;
	const ponta = pinta(pilha([[topo + 0.09, roda(5, 0.03)], [topo + 0.24, roda(5, 0.002)]]), ACO);
	return junta(cabo(-0.42, topo + 0.1, 0.022, PAU_ESCURO), machadinha(topo, 0.36, 0.25, 0.026), outro, pinta(pilha([[topo - 0.08, roda(6, 0.04)], [topo + 0.09, roda(6, 0.04)]]), BRONZE), ponta, empunha(-0.1, 0.09, 0.024), empunha(-0.38, -0.2, 0.024), anel(-0.43, 0.027));
}
export function lanca() {
	const y = 0.98;
	const folha = [[0.018, y], [0.058, y + 0.09], [0.04, y + 0.19], [0, y + 0.34], [-0.04, y + 0.19], [-0.058, y + 0.09], [-0.018, y]];
	const meio = folha.map(([x, v]) => [x * 0.25, y + (v - y) * 0.86]);
	const fita = [[-0.6, 0.1], [0.5, 0.14]].map(([a, l]) => {
		const f = pinta(pilha([[-l, roda(4, 0.02, 0.004)], [0, roda(4, 0.012, 0.004)]]), '#a3392c');
		return poe(f, 0.02 * Math.sign(a), y - 0.05, 0.02, a);
	});
	const asas = [1, -1].map((s) => poe(pinta(pilha([[0, roda(5, 0.013)], [0.07, roda(5, 0.007)]]), FERRO), 0.012 * s, y - 0.012, 0, -1.25 * s));
	return junta(asas, cabo(-0.72, y, 0.019), pinta(lamina(folha, meio, 0.016), ACO, { sombra: fio(y, y + 0.34), mancha: 0.02 }), anel(y - 0.01, 0.026, 0.07), fita, empunha(-0.12, 0.1, 0.0215), empunha(0.2, 0.4, 0.0215), anel(-0.73, 0.024, 0.05, FERRO));
}
export function cajado() {
	// Its head is 0.9 above the fist when a pose says nothing else.
	const topo = 0.55;
	const casca = '#8a6a4c';
	const g = junta(galho([V(0.004, -0.62), V(-0.008, -0.25), V(0.01, 0.1), V(-0.004, 0.36), V(0, topo)], (k) => 0.018 + 0.004 * k, casca));
	for (const s of [1, -1]) g.add(galho([V(0, topo - 0.02), V(0, topo + 0.07, 0.062 * s), V(0, topo + 0.17, 0.088 * s), V(0, topo + 0.26, 0.055 * s), V(0, topo + 0.31, 0.012 * s)], (k) => 0.018 - 0.011 * k, casca, 5));
	g.add(galho([V(0, topo + 0.1, 0.07), V(0, topo + 0.11, 0.095), V(0, topo + 0.125, 0.12)], (k) => 0.009 - 0.005 * k, casca, 4), galho([V(0, topo + 0.05, -0.05), V(0, topo + 0.07, -0.075), V(0, topo + 0.09, -0.1)], (k) => 0.009 - 0.005 * k, casca, 4));
	return junta(g, poe(pedra(0.052, '#f0a93a', '#a85a10'), 0, topo + 0.155), empunha(-0.055, 0.095, 0.023), anel(-0.61, 0.023, 0.06, FERRO));
}
export function cajadoGelo() {
	const topo = 0.55;
	const g = junta(cabo(-0.62, topo, 0.019, '#56646f'));
	for (const s of [1, -1]) {
		const chifre = [[0, topo - 0.03], [0.055 * s, topo + 0.03], [0.12 * s, topo + 0.15], [0.095 * s, topo + 0.29], [0.07 * s, topo + 0.14], [0.03 * s, topo + 0.07]].map(([z, y]) => [z, y]);
		const garra = pinta(lamina(chifre, chifre.map(([z, y]) => [z * 0.92, topo + 0.09 + (y - topo - 0.09) * 0.82]), 0.016), '#cfd9de', { mancha: 0.05 });
		garra.rotation.y = -Math.PI / 2;
		g.add(garra);
	}
	const cristal = pinta(pilha([[-0.1, roda(6, 0.004)], [0.03, roda(6, 0.05)], [0.17, roda(6, 0.003)]]), '#7fc4e6', { mancha: 0.2, brilho: { emissive: '#1c6ea8', emissiveIntensity: 0.55 } });
	cristal.name = 'pedra';
	return junta(g, poe(cristal, 0, topo + 0.16), anel(topo - 0.02, 0.028, 0.06, '#cfd9de'), empunha(-0.055, 0.095, 0.022, '#2f3f63'), anel(-0.61, 0.023, 0.06, '#cfd9de'));
}

// ---- from afar ----
/** Held in the left fist, its belly along x. corda(p) pulls the string to a place in the bow's own space, or lets it go.
 *  volta: how much the tips turn forward, as in a recurve bow. */
export function arco({ cor = '#8a5434', pontas = '#e6d9b8', volta = 0, faixas = [], fita } = {}) {
	const ponta = 0.5;
	const pts = [V(-0.13 + volta, -ponta), V(-0.03 - volta * 0.25, -0.37), V(0.03, -0.17), V(0, 0), V(0.03, 0.17), V(-0.03 - volta * 0.25, 0.37), V(-0.13 + volta, ponta)];
	const pau = galho(pts, (k) => 0.021 - 0.012 * Math.abs(k - 0.5) * 2, cor, 6);
	const chifres = [1, -1].map((s) => poe(pinta(pilha([[-0.04, roda(5, 0.013)], [0.04, roda(5, 0.004)]]), pontas), -0.137 + volta, ponta * s, 0, s > 0 ? 0.5 - volta * 9 : Math.PI - 0.5 + volta * 9));
	// The string: two threads thick enough to be seen from the other side of a fight.
	const fioDe = () => { const m = new THREE.Mesh(new THREE.CylinderGeometry(0.0042, 0.0042, 1, 4), new THREE.MeshLambertMaterial({ color: '#b9a37c' })); m.frustumCulled = false; return m; };
	const linha = junta(fioDe(), fioDe());
	const flecha = junta(cabo(-0.02, 0.62, 0.0075, '#6a4a33', 5), pinta(pilha([[0.6, roda(4, 0.018)], [0.69, roda(4, 0.001)]]), ACO), [0, 1, 2].map((i) => {
		const pena = pinta(lamina([[0.006, 0], [0.032, 0.015], [0.032, 0.085], [0.006, 0.12]], [[0.008, 0.01], [0.028, 0.02], [0.028, 0.08], [0.008, 0.11]], 0.002), '#e9e2d0', { feito: 'couro' });
		pena.rotation.y = (i * Math.PI * 2) / 3;
		return pena;
	}));
	const g = junta(pau, chifres, empunha(-0.06, 0.06, 0.025), linha, flecha, faixas.flatMap((y) => [1, -1].map((s) => poe(empunha(-0.028, 0.028, 0.0235, '#8e3a2e'), 0.026 - Math.abs(y - 0.17) * 0.24, y * s, 0, (y - 0.17) * 1.1 * s))), fita ? [0.5, -0.1].map((a, i) => poe(tira(0.13 + i * 0.03, fita), 0.0, -0.065, 0.024, a)) : []);
	const eixo = V(0, 1, 0);
	g.userData.corda = (p) => {
		const q = p ?? V(-0.13, 0, 0);
		linha.children.forEach((m, i) => {
			const t = V(-0.13 + volta, i ? -ponta : ponta);
			m.position.copy(t).lerp(q, 0.5);
			m.scale.y = t.distanceTo(q);
			m.quaternion.setFromUnitVectors(V(0, 1, 0), t.sub(q).normalize());
		});
		flecha.visible = !!p;
		flecha.position.copy(q);
		flecha.quaternion.setFromUnitVectors(eixo, V(0.02, 0.03, 0).sub(q).normalize());
	};
	g.userData.corda(null);
	return g;
}
/** Its stock goes along y, from the shoulder to the bow; the fist closes on the trigger. */
export function besta() {
	const coronha = pinta(pilha([[-0.3, roda(4, 0.03, 0.05, Math.PI / 4)], [-0.16, roda(4, 0.028, 0.036, Math.PI / 4)], [0.02, roda(4, 0.03, 0.032, Math.PI / 4)], [0.42, roda(4, 0.027, 0.03, Math.PI / 4)]]), PAU, { mancha: 0.08 });
	const arcos = pinta(lamina([[-0.29, 0.27], [-0.16, 0.365], [0, 0.4], [0.16, 0.365], [0.29, 0.27], [0.16, 0.335], [0, 0.365], [-0.16, 0.335]], [[-0.28, 0.274], [-0.16, 0.358], [0, 0.392], [0.16, 0.358], [0.28, 0.274], [0.16, 0.342], [0, 0.373], [-0.16, 0.342]], 0.018), FERRO, { sombra: () => 1.08 });
	const estribo = poe(pinta(new THREE.TorusGeometry(0.036, 0.008, 4, 6), FERRO), 0, 0.455);
	const linha = new THREE.Line(new THREE.BufferGeometry().setFromPoints([V(-0.287, 0.271, 0.004), V(0, 0.13, 0.034), V(0.287, 0.271, 0.004)]), new THREE.LineBasicMaterial({ color: '#cdb98f' }));
	linha.frustumCulled = false;
	const arma = junta(coronha, arcos, estribo, linha, junta(cabo(0.1, 0.42, 0.008, '#c9b088', 5), pinta(pilha([[0.41, roda(4, 0.018)], [0.49, roda(4, 0.001)]]), ACO)), anel(0.3, 0.034, 0.03), anel(-0.1, 0.034, 0.025));
	arma.children.at(-3).position.z = 0.034;
	const gatilho = poe(pinta(pilha([[-0.05, roda(4, 0.008)], [0.03, roda(4, 0.008)]]), FERRO), 0, 0.0, -0.045);
	const manivela = junta(poe(cabo(0, 0.09, 0.008, FERRO, 5), 0.03, -0.17, 0, -1.2), poe(cabo(0, 0.05, 0.013, PAU_ESCURO, 5), 0.115, -0.14, 0, 0));
	return junta(arma, gatilho, manivela);
}

// ---- shields: the face looks along x, the fist is at 0 ----
const baixa = (g) => {
	const pega = g.children.at(-1);
	for (const o of g.children) if (o !== pega) o.position.y -= 0.1;
	return g;
};
/** A rim that follows a closed outline without breaking at the corners. pts are [x, y, z]. */
function aroDe(pts, r, cor) {
	const n = pts.length;
	const secao = Array.from({ length: 6 }, (_, k) => [Math.cos((k * Math.PI) / 3), Math.sin((k * Math.PI) / 3)]);
	const voltas = pts.map(([x, y, z], i) => {
		const [a, b] = [pts[(i + n - 1) % n], pts[(i + 1) % n]];
		const [ay, az, by, bz] = [y - a[1], z - a[2], b[1] - y, b[2] - z];
		const [la, lb] = [Math.hypot(ay, az), Math.hypot(by, bz)];
		let [ny, nz] = [az / la + bz / lb, -(ay / la + by / lb)];
		const l = Math.hypot(ny, nz);
		[ny, nz] = [ny / l, nz / l];
		if (ny * y + nz * z < 0) [ny, nz] = [-ny, -nz];
		const quina = 1 / Math.max(0.6, l / 2);
		return secao.map(([c, s]) => [x + c * r, y + ny * s * r * quina, z + nz * s * r * quina]);
	});
	const pos = [];
	for (let i = 0; i < n; i++) {
		for (let k = 0; k < 6; k++) {
			const [a, b, c, d] = [voltas[i][k], voltas[i][(k + 1) % 6], voltas[(i + 1) % n][k], voltas[(i + 1) % n][(k + 1) % 6]];
			pos.push(...a, ...b, ...c, ...b, ...d, ...c);
		}
	}
	const g = new THREE.BufferGeometry();
	g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3));
	return pinta(g, cor, { mancha: 0.06 });
}
/** An outline in y and z, with a painted face, a raised rim and a grip behind. */
export function placa(borda, { cores, emblema, aro = FERRO, grosso = 0.022, curva = 0 }) {
	const off = 0.05;
	const n = borda.length;
	const fundo = (y, z) => off - curva * (z * z) * 6;
	const face = (x0, cor, k) => {
		const pos = [];
		for (let i = 0; i < n; i++) for (const [y, z] of [borda[i], borda[(i + 1) % n], [0, 0]]) pos.push(fundo(y * k, z * k) + x0 + (y === 0 && z === 0 ? 0.012 : 0), y * k, z * k);
		const g = new THREE.BufferGeometry();
		g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3));
		return pinta(g, cor, { mancha: 0.07, sombra: (v) => (0.8 + 0.34 * (v.y + 0.35)) * (Math.hypot(v.y, v.z) > 0.1 ? 0.82 : 1.06), passo: 0.42 });
	};
	const partes = [face(grosso, cores[0], 1), face(-0.004, cores[1], 1), aroDe(borda.map(([y, z]) => [fundo(y, z) + grosso / 2, y, z]), 0.023, aro)];
	for (let i = 0; i < n; i++) {
		const a = V(fundo(...borda[i]) + grosso / 2, ...borda[i]);
		if (i % Math.max(1, Math.round(n / 6)) === 0) partes.push(poe(pinta(new THREE.IcosahedronGeometry(0.019, 0), '#9aa3a8', { feito: 'metal' }), a.x + 0.018, a.y * 0.99, a.z * 0.99));
	}
	const pega = junta(cabo(-0.09, 0.09, 0.017, COURO));
	for (const s of [1, -1]) pega.add(poe(pinta(new THREE.BoxGeometry(0.06, 0.026, 0.034), COURO), 0.02, 0.088 * s));
	return junta(partes, emblema(fundo(0, 0) + grosso + 0.016), pega);
}
export const desenho = (x, pts, cor) => {
	const forma = new THREE.Shape(pts.map(([z, y]) => new THREE.Vector2(-z, y)));
	const m = pinta(new THREE.ExtrudeGeometry(forma, { depth: 0.008, bevelEnabled: false }), cor, { mancha: 0.03 });
	m.rotation.y = Math.PI / 2;
	m.position.x = x;
	return m;
};
const SINO = [[0, 0.13], [0.03, 0.12], [0.052, 0.06], [0.064, -0.03], [0.095, -0.07], [-0.095, -0.07], [-0.064, -0.03], [-0.052, 0.06], [-0.03, 0.12]];
const BADALO = [[0.024, -0.08], [0.016, -0.115], [-0.016, -0.115], [-0.024, -0.08]];
export const escudoRedondo = () => placa(roda(12, 0.27, 0.27, Math.PI / 12), {
	cores: ['#8d5f38', '#5f3f28'],
	emblema: (x) => junta(desenho(x, SINO, '#e2d3ae'), desenho(x, BADALO, '#e2d3ae'), [-0.135, -0.045, 0.045, 0.135].map((z) => {
		const h = Math.sqrt(0.0676 - z * z);
		return desenho(x - 0.014, [[z - 0.003, h], [z + 0.003, h], [z + 0.003, -h], [z - 0.003, -h]], '#5a3a24');
	}))
});
/** Taller than the round one, and held above its middle, or it would cover the face. */
export const escudoTorre = () => baixa(placa([[0.33, -0.16], [0.365, 0], [0.33, 0.16], [0.09, 0.22], [-0.15, 0.185], [-0.37, 0], [-0.15, -0.185], [0.09, -0.22]], {
	cores: ['#8f3a2d', '#5a4030'],
	aro: BRONZE,
	curva: 0.12,
	// The three peaks of the mountain people, over a bronze bar.
	emblema: (x) => junta(desenho(x, [[0, 0.21], [0.045, 0.125], [0.075, 0.155], [0.155, 0.0], [-0.155, 0.0], [-0.075, 0.155], [-0.045, 0.125]], '#d9c9a2'), desenho(x + 0.002, [[0, 0.21], [0.03, 0.15], [0.008, 0.165], [-0.008, 0.14], [-0.03, 0.15]], '#f2ead2'), desenho(x, [[0.165, -0.03], [0.16, -0.06], [-0.16, -0.06], [-0.165, -0.03]], BRONZE), desenho(x, [[0, -0.11], [0.045, -0.17], [0, -0.26], [-0.045, -0.17]], BRONZE))
}));
/** The board shield: plain planks around an iron boss. */
export const broquelTabua = () => placa(roda(14, 0.25, 0.25, Math.PI / 14), {
	cores: ['#7d6550', '#5f3f28'],
	emblema: (x) => {
		const bossa = pinta(pilha([[0, roda(10, 0.092)], [0.012, roda(10, 0.09)], [0.016, roda(10, 0.062)], [0.045, roda(10, 0.05)], [0.062, roda(10, 0.022)], [0.066, roda(10, 0.003)]]), '#7d868d', { feito: 'metal' });
		bossa.rotation.z = -Math.PI / 2;
		bossa.position.x = x - 0.012;
		return junta(bossa, [-0.15, -0.075, 0, 0.075, 0.15].map((z) => {
			const h = Math.sqrt(0.058 - z * z);
			return desenho(x - 0.014, [[z - 0.003, h], [z + 0.003, h], [z + 0.003, -h], [z - 0.003, -h]], '#463528');
		}));
	}
});

// ---- the rest of what the game has, each as its own painting shows it ----
/** A worn cutlass: a curved blade that widens, and a bow of iron over the fist. */
export function alfanje() {
	const fora = [[0.034, 0.09], [0.046, 0.24], [0.034, 0.4], [-0.004, 0.55], [-0.075, 0.68]];
	const dentro = [[-0.075, 0.68], [-0.09, 0.55], [-0.05, 0.4], [-0.026, 0.24], [-0.03, 0.09]];
	const a = [...fora, ...dentro.slice(1)];
	const m = a.map(([x, y], i) => (i < 5 ? [x - 0.03, y - (i === 4 ? 0.05 : 0)] : [x + 0.012, y]));
	return junta(pinta(lamina(a, m, 0.013), ACO, { sombra: fio(0.09, 0.68), mancha: 0.05 }), poe(pinta(pilha([[-0.055, roda(6, 0.014, 0.03)], [0.055, roda(6, 0.014, 0.03)]]), FERRO), 0, 0.082, 0, Math.PI / 2), galho([V(0.05, 0.08), V(0.085, 0.02), V(0.075, -0.06), V(0.012, -0.095)], () => 0.0085, FERRO, 5), empunha(-0.08, 0.075, 0.018, '#4a2f22'));
}
/** The Guard's long sword: slim and straight, blue leather on the grip. */
export function espadaLonga() {
	const guarda = poe(pinta(pilha([[-0.14, roda(6, 0.018, 0.018)], [-0.11, roda(6, 0.012, 0.014)], [0, roda(6, 0.022, 0.026)], [0.11, roda(6, 0.012, 0.014)], [0.14, roda(6, 0.018, 0.018)]]), FERRO), 0, 0.09, 0, Math.PI / 2);
	const pomo = pinta(pilha([[-0.012, roda(9, 0.034)], [0.012, roda(9, 0.034)]]), FERRO);
	pomo.rotation.x = Math.PI / 2;
	pomo.position.y = -0.125;
	return junta(gume(0.78, 0.038, 0.014, 0.095, 0.15), guarda, empunha(-0.095, 0.08, 0.0165, '#34506f'), pomo);
}
export function adaga() {
	const guarda = poe(pinta(pilha([[-0.065, roda(5, 0.013, 0.016)], [0.065, roda(5, 0.013, 0.016)]]), FERRO), 0, 0.07, 0, Math.PI / 2);
	return junta(gume(0.32, 0.037, 0.012, 0.075, 0.13), guarda, empunha(-0.075, 0.062, 0.0165, '#7a4b2c'), anel(-0.085, 0.017, 0.022, FERRO));
}
/** Baltazar's firebrand: a charred log that never quite goes out. */
export function ticao() {
	const brasa = pinta(pilha([[0.4, roda(7, 0.041)], [0.47, roda(7, 0.044)], [0.53, roda(7, 0.034)], [0.555, roda(7, 0.012)]]), '#e2571c', { mancha: 0.5, brilho: { emissive: '#d8400a', emissiveIntensity: 0.9 } });
	brasa.name = 'pedra';
	const chama = (x, y, z, l, g, cor, tomba) => poe(pinta(pilha([[0, roda(5, g * 0.7)], [l * 0.28, roda(5, g)], [l * 0.62, roda(5, g * 0.55)], [l, roda(5, 0.002)]]), cor, { mancha: 0.4, brilho: { emissive: cor, emissiveIntensity: 0.75 } }), x, y, z, tomba);
	const fogo = junta(chama(0, 0.43, 0, 0.24, 0.05, '#f0701c', 0.1), chama(0.026, 0.44, 0.016, 0.16, 0.034, '#ffa02e', -0.28), chama(-0.026, 0.43, -0.012, 0.17, 0.032, '#e2571c', 0.42), chama(0.004, 0.46, 0.03, 0.12, 0.026, '#ffcf5a', 0.05));
	return junta(galho([V(0, -0.12), V(0.006, 0.05), V(-0.006, 0.25), V(0.004, 0.44)], (k) => 0.021 + 0.02 * k, '#2c2523', 7), brasa, fogo, [[0.36, 0.036, 0.4], [0.31, -0.033, 2.4], [0.26, 0.03, 4]].map(([y, x, a]) => {
		const veio = pinta(new THREE.TetrahedronGeometry(0.014, 0).scale(0.5, 2, 0.6), '#ff8a2a', { brilho: { emissive: '#e0560e', emissiveIntensity: 1 } });
		return poe(veio, Math.cos(a) * Math.abs(x), y, Math.sin(a) * Math.abs(x));
	}), empunha(-0.09, 0.09, 0.025), poe(tira(0.08, COURO), 0.02, -0.08, 0.016, 0.4));
}
/** The staff of a pilgrimage: gilded, with a jingle bell at its head and three ribbons. */
export function cetro() {
	const ouro = '#b98a35';
	const guizo = junta(poe(pinta(new THREE.IcosahedronGeometry(0.066, 1), ouro), 0, 0.5), poe(pinta(new THREE.TorusGeometry(0.066, 0.007, 4, 10).rotateX(Math.PI / 2), '#8f6526'), 0, 0.5), poe(pinta(new THREE.TorusGeometry(0.018, 0.006, 4, 7), ouro), 0, 0.582));
	return junta(cabo(-0.13, 0.42, 0.018, ouro, 8), guizo, [-0.13, 0.12, 0.3, 0.415].map((y) => anel(y, 0.024, 0.036, ouro)), empunha(-0.08, 0.08, 0.021), [['#b2453a', 0.5, 0.2], ['#5f8fb0', 0.15, 0.24], ['#e8dfc8', -0.25, 0.18]].map(([c, a, l], i) => poe(tira(l, c), 0.012, 0.4, 0.016 * (i - 1), a)));
}
/** A forked hazel twig, with two leaves still on it. */
export function varinha() {
	const folha = (x, y, rz) => poe(pinta(new THREE.ConeGeometry(0.018, 0.06, 4).scale(1, 1, 0.3).translate(0, 0.03, 0), '#7fa24a', { feito: 'couro' }), x, y, 0, rz);
	const ponta = pedra(0.017, '#cfe08a', '#6f9a2a');
	return junta(galho([V(0, -0.1), V(0.008, 0.05), V(-0.004, 0.2), V(0.01, 0.33), V(0, 0.43)], (k) => 0.018 - 0.009 * k, '#8a6644', 6), galho([V(0.004, 0.27), V(0.035, 0.32), V(0.052, 0.38)], (k) => 0.009 - 0.004 * k, '#8a6644', 5), folha(0.052, 0.375, -0.6), folha(0.012, 0.36, 0.9), poe(ponta, 0, 0.445));
}
/** A shepherd's sling: two braided cords and a pouch with its stone. */
export function funda() {
	const corda = (s) => galho([V(0, -0.02), V(0.012 * s, 0.12), V(0.03 * s, 0.26), V(0.05 * s, 0.37)], () => 0.0065, '#b59a6c', 5);
	const bolsa = pinta(lamina([[0.052, 0.36], [0.07, 0.42], [0.04, 0.475], [-0.04, 0.475], [-0.07, 0.42], [-0.052, 0.36]], [[0.035, 0.38], [0.048, 0.42], [0.028, 0.455], [-0.028, 0.455], [-0.048, 0.42], [-0.035, 0.38]], 0.03), '#a2583f', { feito: 'couro' });
	return junta(corda(1), corda(-1), bolsa, poe(pinta(new THREE.IcosahedronGeometry(0.036, 0), '#b3a894', { feito: 'metal' }), 0, 0.415, 0.02), poe(galho([V(0, 0), V(0.02, -0.07), V(-0.01, -0.13)], () => 0.006, '#b59a6c', 5), 0, -0.02));
}
/** What every long staff has in common. */
const vara = (cor, pts, r = 0.018) => galho(pts ?? [V(0.004, -0.62), V(-0.008, -0.25), V(0.01, 0.1), V(-0.004, 0.36), V(0, 0.55)], (k) => r + 0.004 * k, cor);
/** A pilgrim's staff, with its gourd. */
export const bordao = () => junta(vara('#7a5638', [V(0.006, -0.62), V(-0.01, -0.2), V(0.012, 0.2), V(-0.006, 0.55), V(0.01, 0.82)], 0.02), anel(-0.6, 0.026, 0.07, FERRO), empunha(-0.055, 0.095, 0.0245), galho([V(0.01, 0.62), V(0.05, 0.6), V(0.062, 0.55)], () => 0.005, '#b59a6c', 4), poe(pinta(pilha([[-0.1, roda(7, 0.02)], [-0.075, roda(7, 0.052)], [-0.035, roda(7, 0.05)], [-0.008, roda(7, 0.022)], [0.012, roda(7, 0.03)], [0.035, roda(7, 0.024)], [0.05, roda(7, 0.008)]]), '#cda866', { feito: 'couro' }), 0.066, 0.5), poe(cabo(-0.03, 0.03, 0.012, PAU_ESCURO), 0.066, 0.555));
/** A staff whose head is one big knot of the root. */
export function cajadoNodoso() {
	const cor = '#957048';
	const volta = (r, g, x, y, z, a, b) => {
		const o = pinta(new THREE.TorusGeometry(r, g, 6, 9, Math.PI * 1.75), cor, { mancha: 0.12 });
		o.position.set(x, y, z);
		o.rotation.set(a, b, 0.6);
		return o;
	};
	const raiz = junta(galho([V(0, -0.62), V(0.012, -0.3), V(-0.014, 0.05), V(0.014, 0.36), V(-0.01, 0.6)], (k) => 0.019 + 0.012 * k, cor, 6), volta(0.075, 0.03, 0, 0.7, 0, 0.1, Math.PI / 2 - 0.1), volta(0.045, 0.027, 0, 0.705, 0.012, 0.3, Math.PI / 2 + 0.4), volta(0.062, 0.022, 0, 0.69, 0, 1.1, 0.4));
	const luz = pedra(0.024, '#e8d79a', '#a8842a');
	return junta(raiz, poe(luz, 0, 0.705), empunha(-0.055, 0.095, 0.0245));
}
/** Birch and a splinter of mountain glass. */
export function cajadoVidro() {
	const marcas = [-0.5, -0.36, -0.2, 0.16, 0.24, 0.35, 0.44].map((y, i) => poe(pinta(new THREE.BoxGeometry(0.02, 0.008, 0.006), '#3a332f'), i % 2 ? 0.006 : -0.006, y, 0.0215));
	const vidro = pinta(pilha([[-0.02, roda(6, 0.03)], [0.06, roda(6, 0.048)], [0.15, roda(6, 0.03)], [0.22, roda(6, 0.002)]]), '#bfe3f0', { feito: 'metal', mancha: 0.22, brilho: { emissive: '#3d8fb8', emissiveIntensity: 0.4 } });
	vidro.name = 'pedra';
	return junta(cabo(-0.62, 0.55, 0.021, '#ddd3c0', 8), marcas, empunha(0.4, 0.5, 0.0235), anel(0.545, 0.03, 0.06, FERRO), poe(vidro, 0, 0.58), empunha(-0.055, 0.095, 0.0235), anel(-0.61, 0.024, 0.06, FERRO));
}
/** Hilda's staff: a dark branch that still has its autumn leaves. */
export function cajadoHilda() {
	const folha = (rz, rx, l) => {
		const o = pinta(lamina([[0, 0], [0.05, 0.045], [0.075, 0.05], [0.055, 0.09], [0.05, 0.13], [0, 0.2], [-0.05, 0.13], [-0.055, 0.09], [-0.075, 0.05], [-0.05, 0.045]].map(([x, y]) => [x * l, y * l]), Array(10).fill([0, 0.085 * l]), 0.012), '#c65a26', { feito: 'couro', brilho: { emissive: '#7a2606', emissiveIntensity: 0.35 } });
		o.rotation.set(rx, Math.PI / 2, 0);
		const g = junta(o);
		g.rotation.x = rz;
		g.position.y = 0.58;
		return g;
	};
	const centro = pedra(0.022, '#ffbf5a', '#c26a10');
	return junta(vara('#4d382c', [V(0.004, -0.62), V(-0.012, -0.25), V(0.014, 0.12), V(-0.008, 0.4), V(0, 0.6)], 0.019), galho([V(0, 0.44), V(0, 0.5, 0.04), V(0, 0.56, 0.055)], (k) => 0.01 - 0.005 * k, '#4d382c', 5), folha(0, 0, 1.15), folha(0.95, 0, 1), folha(-0.95, 0, 1), poe(centro, 0.014, 0.6), empunha(0.24, 0.36, 0.0235, '#a89166'), empunha(-0.055, 0.095, 0.0235, '#a89166'));
}

// ---- bells: held by the handle, the mouth away from the fist ----
/** A bell from its crown to its mouth, r wide and h long, with the clapper showing. */
export function corpoDeSino(r, h, cor, brilho) {
	const casco = pinta(pilha([[0, roda(10, r * 0.2)], [h * 0.04, roda(10, r * 0.46)], [h * 0.2, roda(10, r * 0.58)], [h * 0.55, roda(10, r * 0.68)], [h * 0.8, roda(10, r * 0.84)], [h * 0.93, roda(10, r * 1.02)], [h, roda(10, r)]]), cor, { feito: 'metal', sombra: (v) => 0.78 + 0.36 * (v.y / h), brilho });
	return junta(casco, [0.76, 0.88].map((k) => poe(pinta(new THREE.TorusGeometry(r * (k < 0.8 ? 0.83 : 0.96), r * 0.045, 4, 10).rotateX(Math.PI / 2), cor, { feito: 'metal' }), 0, h * k)), poe(pinta(new THREE.IcosahedronGeometry(r * 0.24, 0), '#5c4630', { feito: 'metal' }), 0, h * 1.05));
}
export function sineta({ cor = '#c08f3e', pau = '#8f5f38', fio: linha = false } = {}) {
	const torneado = pinta(pilha([[-0.1, roda(8, 0.012)], [-0.085, roda(8, 0.022)], [-0.055, roda(8, 0.016)], [0, roda(8, 0.022)], [0.05, roda(8, 0.016)], [0.075, roda(8, 0.022)], [0.095, roda(8, 0.012)]]), pau);
	const prata = linha ? { emissive: '#3f5f78', emissiveIntensity: 0.25 } : {};
	return junta(torneado, anel(0.1, 0.015, 0.026, linha ? '#cfd9de' : BRONZE), poe(corpoDeSino(0.092, 0.17, cor, prata), 0, 0.105), linha ? galho([V(0.012, -0.08), V(0.045, -0.04), V(0.05, 0.03), V(0.035, 0.075)], () => 0.0055, '#efe6d2', 4) : []);
}
/** A big bronze bell on a loop of leather. */
export const sinoDeBronze = () => junta(galho([V(0.012, 0.09), V(0.04, 0.03), V(0.034, -0.045), V(0, -0.075), V(-0.034, -0.045), V(-0.04, 0.03), V(-0.012, 0.09)], () => 0.0125, '#7a4a2c', 5), poe(corpoDeSino(0.125, 0.22, '#7d6a3c'), 0, 0.09));
/** Five small bells in a wooden frame. */
export function carrilhao() {
	const pau = '#b98a58';
	const trave = (y, l, r) => poe(cabo(-l, l, r, pau, 6), 0, y, 0, Math.PI / 2);
	return junta(cabo(-0.12, 0.17, 0.02, pau), trave(0.18, 0.15, 0.017), trave(0.36, 0.17, 0.022), [1, -1].map((s) => poe(cabo(0.18, 0.36, 0.016, pau, 6), 0.145 * s, 0)), [-2, -1, 0, 1, 2].map((i) => {
		const s = corpoDeSino(0.027, 0.062, '#c08f3e');
		s.rotation.z = Math.PI; // these hang from the far bar, back toward the fist
		s.position.set(i * 0.053, 0.335, 0);
		return s;
	}), empunha(-0.07, 0.07, 0.0225));
}
/** A censer on three chains, with something alight inside. */
export function turibulo() {
	const bola = '#b08c48';
	const elo = (s, k) => poe(pinta(new THREE.TorusGeometry(0.012, 0.0038, 4, 6).rotateY(k % 2 ? Math.PI / 2 : 0), bola, { feito: 'metal' }), Math.cos(s) * 0.0112 * k, 0.026 + k * 0.0262, Math.sin(s) * 0.0112 * k);
	const fogo = pedra(0.05, '#ffb24a', '#e07a14');
	const furos = Array.from({ length: 8 }, (_, i) => {
		const a = (i / 8) * Math.PI * 2;
		return poe(pinta(new THREE.TetrahedronGeometry(0.018, 0), '#ffa63c', { brilho: { emissive: '#d8700e', emissiveIntensity: 0.8 } }), Math.cos(a) * 0.081, 0.31, Math.sin(a) * 0.081);
	});
	// It hangs: y goes down, from the ring in the hand to the bowl, and the lid is up.
	return junta(poe(pinta(new THREE.TorusGeometry(0.028, 0.007, 4, 8), bola, { feito: 'metal' }), 0, 0), [0.4, 2.5, 4.6].flatMap((s) => Array.from({ length: 9 }, (_, k) => elo(s, k + 1))), poe(pinta(pilha([[-0.075, roda(9, 0.02)], [-0.06, roda(9, 0.05)], [-0.02, roda(9, 0.082)], [0.02, roda(9, 0.09)], [0.026, roda(9, 0.1)], [0.036, roda(9, 0.1)], [0.042, roda(9, 0.09)], [0.075, roda(9, 0.074)], [0.1, roda(9, 0.036)], [0.112, roda(9, 0.034)]]), bola, { feito: 'metal' }), 0, 0.335), poe(fogo, 0, 0.33), furos, poe(anel(0, 0.04, 0.02, bola), 0, 0.43));
}

// ---- books: open on the left hand; y goes up the page, and z out of it ----
export function livro({ capa = '#4f7d94', folhas = '#efe6cf', fecho } = {}) {
	const g = new THREE.Group();
	for (const s of [1, -1]) {
		const lado = junta(poe(pinta(new THREE.BoxGeometry(0.165, 0.235, 0.012), capa, { feito: 'couro' }), 0.083 * s, 0.0, 0), poe(pinta(new THREE.BoxGeometry(0.15, 0.215, 0.026), folhas, { mancha: 0.02 }), 0.077 * s, 0.0, 0.017));
		for (let i = 0; i < 6; i++) lado.add(poe(pinta(new THREE.BoxGeometry(0.1 - (i === 5 ? 0.04 : 0), 0.0042, 0.002), '#9a8872', { feito: 'papel' }), (0.08 - (i === 5 ? 0.02 : 0)) * s, 0.07 - i * 0.026, 0.031));
		lado.rotation.y = -0.32 * s;
		g.add(lado);
	}
	g.add(poe(pinta(new THREE.BoxGeometry(0.028, 0.235, 0.012), capa, { feito: 'couro' }), 0, 0, -0.008), poe(tira(0.1, '#a3392c'), 0.02, -0.1, 0.022, 0.1));
	if (fecho) g.add(poe(pinta(new THREE.TorusGeometry(0.02, 0.008, 4, 8), fecho, { feito: 'metal' }), 0.17, 0, 0.055));
	return g;
}
/** A spark over the free hand of whoever reads. */
export function orbe({ cor = '#9fd0ff', luz = '#2f7fd0' } = {}) {
	const o = pedra(0.048, cor, luz);
	return junta(poe(o, 0, 0.13), [0, 2.1, 4.2].map((a) => poe(pinta(new THREE.OctahedronGeometry(0.014), cor, { brilho: { emissive: luz, emissiveIntensity: 1 } }), Math.cos(a) * 0.075, 0.13 + Math.sin(a) * 0.03, Math.sin(a) * 0.075)));
}

// ---- the bard's ----
/** A lute: y goes up its neck, and z out of its table. The right fist is over the strings, at 0. */
export function alaude({ bojo: corDoBojo = '#8a5a34', mesa = '#d2a266', braco = '#5f3c25', festa = false } = {}) {
	const bojo = [[-0.2, 0.05], [-0.17, 0.115], [-0.1, 0.16], [-0.01, 0.165], [0.08, 0.13], [0.15, 0.075], [0.2, 0.034]];
	const fundo = pinta(pilha(bojo.map(([y, r]) => [y, Array.from({ length: 10 }, (_, i) => {
		const a = Math.PI + (i / 9) * Math.PI;
		return [Math.cos(a) * r, Math.sin(a) * r * 0.72 - 0.004];
	})])), corDoBojo, { mancha: 0.16 });
	const tampo = (k, z, cor) => {
		const forma = new THREE.Shape([...bojo.map(([y, r]) => new THREE.Vector2(r * k, y * k)), ...[...bojo].reverse().map(([y, r]) => new THREE.Vector2(-r * k, y * k))]);
		return poe(pinta(new THREE.ExtrudeGeometry(forma, { depth: 0.006, bevelEnabled: false }), cor), 0, 0, z);
	};
	const cravelhas = poe(junta(cabo(0, 0.13, 0.02, braco), [0.03, 0.06, 0.09].flatMap((y) => [1, -1].map((s) => poe(cabo(-0.02, 0.02, 0.007, '#e6d9b8', 5), 0.03 * s, y, 0, Math.PI / 2)))), 0, 0.56, -0.008);
	cravelhas.rotation.x = -0.9;
	const fios = [-1.5, -0.5, 0.5, 1.5].map((i) => new THREE.Line(new THREE.BufferGeometry().setFromPoints([V(i * 0.012, -0.13, 0.016), V(i * 0.007, 0.56, 0.02)]), new THREE.LineBasicMaterial({ color: '#f3ead2' })));
	// Painted for a fair: two flowers and their leaves on the table, and ribbons at the head.
	const flor = (x, y, r, cor) => [0, 1, 2, 3, 4].map((k) => poe(pinta(new THREE.CircleGeometry(r * 0.62, 6), cor, { feito: 'couro' }), x + Math.cos(k * 1.257) * r * 0.75, y + Math.sin(k * 1.257) * r * 0.75, 0.0118)).concat(poe(pinta(new THREE.CircleGeometry(r * 0.5, 7), '#e9b45a', { feito: 'couro' }), x, y, 0.0126));
	const folha = (x, y, a) => poe(pinta(new THREE.CircleGeometry(0.021, 5).scale(1, 0.42, 1), '#5f8a4e', { feito: 'couro' }), x, y, 0.0114, a);
	const enfeites = festa ? [flor(0.092, -0.055, 0.03, '#b2453a'), flor(-0.092, -0.055, 0.03, '#b2453a'), flor(0.0, -0.172, 0.02, '#5f8fb0'), folha(0.112, 0.005, 1.2), folha(-0.112, 0.005, 1.9), folha(0.055, -0.098, 0.6), folha(-0.055, -0.098, 2.5), [['#b2453a', 0.5, 0.2], ['#5f8fb0', -0.3, 0.23], ['#e9b45a', 0.15, 0.17]].map(([c, a, l], k) => poe(tira(l, c), 0.02 * Math.sign(a), 0.57, -0.02 - 0.008 * k, a))].flat() : [];
	return junta(enfeites, fundo, tampo(1, 0, festa ? '#c9a04c' : corDoBojo), tampo(0.94, 0.004, mesa), poe(pinta(pilha([[0, roda(10, 0.046)], [0.004, roda(10, 0.046)]]).rotateX(Math.PI / 2), '#3a2418'), 0, 0.03, 0.0095), poe(pinta(new THREE.TorusGeometry(0.05, 0.006, 4, 12), festa ? '#b2453a' : braco), 0, 0.03, 0.012), poe(pinta(new THREE.BoxGeometry(0.075, 0.014, 0.014), braco), 0, -0.13, 0.012), poe(pinta(new THREE.BoxGeometry(0.038, 0.4, 0.024), braco), 0, 0.37, 0.002), [0.24, 0.3, 0.36, 0.42, 0.48].map((y) => poe(pinta(new THREE.BoxGeometry(0.04, 0.004, 0.004), '#e6d9b8'), 0, y, 0.0155)), cravelhas, fios);
}

// ---- four relics for the kinds of weapon that had none ----
const chamas = (lista) => junta(lista.map(([x, y, z, l, g, cor, tomba]) => poe(pinta(pilha([[0, roda(5, g * 0.7)], [l * 0.28, roda(5, g)], [l * 0.62, roda(5, g * 0.55)], [l, roda(5, 0.002)]]), cor, { mancha: 0.4, brilho: { emissive: cor, emissiveIntensity: 0.75 } }), x, y, z, tomba)));
/** The axe Alda split wood with for the oven, and took up the mountain: a bent ash handle bound in kitchen cloth, a broad beard, and an edge that
 *  has never cooled since. */
export function machadoDaAlda() {
	const topo = 0.4;
	const [alto, longe] = [0.3, 0.205];
	const gume = [[0.93, 0.5], [1.01, 0.3], [1.05, 0.06], [1.04, -0.2], [0.97, -0.46], [0.84, -0.68]].map(([x, y]) => [longe * x, topo + alto * y]);
	const a = [[0.012, topo + 0.066], [longe * 0.5, topo + 0.074], ...gume, [longe * 0.62, topo - 0.12], [longe * 0.42, topo - 0.066], [0.012, topo - 0.06]];
	const m = a.map(([x, y], i) => (i > 1 && i < 2 + gume.length ? [longe * 0.68, topo + (y - topo) * 0.66] : [x, y]));
	const ferro = pinta(lamina(a, m, 0.021), '#5f676d', { feito: 'metal', sombra: (v) => (v.x > longe * 0.72 ? 1.5 : 0.8 + (v.x / longe) * 0.25), mancha: 0.05 });
	const fora = gume.map(([x, y], i) => [x + 0.007, y + (i === 0 ? 0.006 : i === gume.length - 1 ? -0.006 : 0)]);
	const dentro = gume.map(([x, y]) => [x - 0.017, topo + (y - topo) * 0.95]).reverse();
	const fio_ = [...fora, ...dentro];
	const brasa = pinta(lamina(fio_, fio_.map(([x, y], i) => [x + (i < fora.length ? -0.006 : 0.004), y]), 0.0095), '#e8601e', { feito: 'metal', mancha: 0.55, brilho: { emissive: '#d8400a', emissiveIntensity: 0.85 } });
	brasa.name = 'pedra';
	const olho = pinta(pilha([[topo - 0.066, roda(6, 0.028)], [topo - 0.045, roda(6, 0.04)], [topo + 0.05, roda(6, 0.04)], [topo + 0.07, roda(6, 0.03)]]), '#4f565c', { feito: 'metal' });
	const nuca = poe(pinta(pilha([[-0.04, roda(4, 0.034, 0.03, Math.PI / 4)], [0.03, roda(4, 0.036, 0.032, Math.PI / 4)]]), '#5f676d', { feito: 'metal' }), -0.05, topo, 0, Math.PI / 2);
	const pau = galho([V(-0.02, -0.17), V(0.012, -0.1), V(0.004, 0.04), V(-0.006, 0.22), V(0, topo + 0.1)], (k) => (k < 0.12 ? 0.027 - k * 0.05 : 0.02), '#a97b4c', 7);
	const pano = [-0.075, -0.045, -0.015, 0.015, 0.045, 0.072].map((y, i) => pinta(pilha([[y - 0.017, roda(7, 0.0235)], [y, roda(7, 0.0275)], [y + 0.017, roda(7, 0.0235)]]), i % 2 ? '#e4d6b8' : '#a93f34', { feito: 'couro' }));
	const veios = [[0.1, 0.02, 0.5], [0.12, -0.05, -0.4], [0.085, -0.015, 0.1]].flatMap(([x, y, a_]) => [1, -1].map((s) => { const v = poe(pinta(new THREE.BoxGeometry(0.05, 0.004, 0.003), '#ff8a2a', { brilho: { emissive: '#e0560e', emissiveIntensity: 1 } }), x, topo + y, 0.0205 * s, a_); return v; }));
	return junta(pau, olho, nuca, ferro, brasa, veios, pano, poe(tira(0.12, '#a93f34'), 0.018, -0.085, 0.018, 0.35), poe(tira(0.09, '#e4d6b8'), 0.012, -0.085, 0.02, -0.1), anel(topo - 0.078, 0.0265, 0.02));
}
/** The Marreta Preta's own: a road was opened with it, and then a toad kept it. Black iron worn bright where it strikes, two gold bands, and moss that came along. */
export function marreta() {
	const topo = 0.68;
	const deitado = (o, x = 0) => (o.position.set(x, topo, 0), (o.rotation.z = Math.PI / 2), o);
	const PRETO = '#2a2c33';
	const cabeca = deitado(pinta(pilha([[-0.2, roda(8, 0.1, 0.1, Math.PI / 8)], [-0.177, roda(8, 0.128, 0.128, Math.PI / 8)], [-0.115, roda(8, 0.128, 0.128, Math.PI / 8)], [-0.095, roda(8, 0.1, 0.1, Math.PI / 8)], [0.095, roda(8, 0.1, 0.1, Math.PI / 8)], [0.115, roda(8, 0.128, 0.128, Math.PI / 8)], [0.177, roda(8, 0.128, 0.128, Math.PI / 8)], [0.2, roda(8, 0.1, 0.1, Math.PI / 8)]]), PRETO, { feito: 'metal', sombra: (v) => (Math.abs(v.y) > 0.19 ? 1.7 : Math.abs(v.y) > 0.17 ? 1.35 : 0.95), mancha: 0.09 }));
	const faces = [1, -1].map((s) => deitado(pinta(pilha([[-0.008, roda(8, 0.098, 0.098, Math.PI / 8)], [0.008, roda(8, 0.084, 0.084, Math.PI / 8)]].map(([y, r]) => [y * s, r])), '#8d969c', { feito: 'metal', mancha: 0.1 }), 0.203 * s));
	const ouro = [1, -1].map((s) => deitado(pinta(pilha([[-0.017, roda(8, 0.104, 0.104, Math.PI / 8)], [0, roda(8, 0.113, 0.113, Math.PI / 8)], [0.017, roda(8, 0.104, 0.104, Math.PI / 8)]]), '#c99a3a', { feito: 'metal', brilho: { emissive: '#7a4e08', emissiveIntensity: 0.4 } }), 0.072 * s));
	// A road cut on both cheeks, still lit from inside.
	const curvas = [[-0.045, -0.052], [0.034, -0.019], [-0.034, 0.017], [0.045, 0.052]];
	const estrada = [1, -1].flatMap((s) => curvas.slice(1).map(([x, y], i) => {
		const [x0, y0] = curvas[i];
		return poe(pinta(new THREE.BoxGeometry(Math.hypot(x - x0, y - y0) + 0.008, 0.012, 0.006), '#ffc65a', { feito: 'metal', brilho: { emissive: '#e08a14', emissiveIntensity: 0.9 } }), (x + x0) / 2, topo + (y + y0) / 2, 0.0935 * s, Math.atan2(y - y0, x - x0));
	}));
	const cunha = pinta(pilha([[topo + 0.085, roda(6, 0.036)], [topo + 0.12, roda(6, 0.034)], [topo + 0.15, roda(6, 0.016)]]), '#c99a3a', { feito: 'metal' });
	const musgo = [[-0.15, 0.05, 0.1, 0.12], [-0.13, -0.06, 0.075, -0.1], [0.145, -0.05, 0.09, 0.1], [0.05, 0.07, 0.06, -0.14]].map(([x, z, l, a]) => poe(pinta(pilha([[-l, roda(4, 0.004)], [-l * 0.45, roda(4, 0.017, 0.012)], [0.012, roda(4, 0.026, 0.02)]]), '#7a9a34', { feito: 'couro', mancha: 0.14 }), x, topo - 0.112, z, a));
	return junta(cabo(-0.46, topo + 0.1, 0.025, '#3b2a22'), cabeca, faces, ouro, estrada, cunha, musgo, empunha(-0.12, 0.1, 0.027, '#5b3a2a'), empunha(-0.42, -0.2, 0.027, '#5b3a2a'), anel(topo - 0.13, 0.032, 0.035, '#c99a3a'), anel(-0.47, 0.031, 0.05, '#c99a3a'));
}
/** What the generations climbed with, joined in one: a torch with a point. Bronze ribs hold a small flame, and each family left its ribbon. */
export function lancaDaPromessa() {
	const y = 0.9;
	const costelas = Array.from({ length: 4 }, (_, i) => {
		const g = galho([V(0.02, y), V(0.074, y + 0.055), V(0.066, y + 0.13), V(0.016, y + 0.185)], () => 0.0095, '#b98a35', 5);
		g.rotation.y = (i * Math.PI) / 2 + Math.PI / 4;
		return g;
	});
	const fogo = chamas([[0, y + 0.012, 0, 0.165, 0.048, '#f0701c', 0], [0.02, y + 0.012, 0.016, 0.115, 0.032, '#ffa02e', -0.16], [-0.019, y + 0.012, -0.01, 0.125, 0.032, '#e2571c', 0.18], [0, y + 0.02, 0.034, 0.09, 0.024, '#ffcf5a', 0]]);
	fogo.name = 'pedra';
	const b = y + 0.18;
	const folha = [[0.016, b], [0.05, b + 0.075], [0.034, b + 0.16], [0, b + 0.27], [-0.034, b + 0.16], [-0.05, b + 0.075], [-0.016, b]];
	const ponta = pinta(lamina(folha, folha.map(([x, v]) => [x * 0.25, b + (v - b) * 0.86]), 0.016), '#c9a04c', { feito: 'metal', sombra: fio(b, b + 0.27), mancha: 0.03 });
	const fitas = [['#a93f34', 0.84, 0.17, 0.5], ['#5f8fb0', 0.84, 0.14, -0.35], ['#e4d6b8', 0.79, 0.16, 0.25], ['#7d8f4a', 0.79, 0.13, -0.6], ['#c9737a', 0.73, 0.15, 0.45], ['#d9a23c', 0.73, 0.12, -0.2]];
	return junta(cabo(-0.72, 0.87, 0.0195, '#6a4a34'), [0.6, -0.5].map((h) => poe(pinta(pilha([[-0.05, roda(7, 0.0205)], [0.05, roda(7, 0.0205)]]), '#33261f'), 0, h)), anel(y - 0.02, 0.03, 0.07, '#b98a35'), costelas, fogo, poe(pinta(pilha([[-0.018, roda(8, 0.026)], [0.014, roda(8, 0.02)]]), '#b98a35'), 0, b), ponta, fitas.map(([c, h, l, a_], i) => poe(tira(l, c), 0.02 * Math.sign(a_), h, 0.016 * (i % 2 ? -1 : 1), a_)), [0.84, 0.79, 0.73].map((h, i) => anel(h, 0.0235, 0.022, ['#a93f34', '#e4d6b8', '#c9737a'][i])), empunha(-0.12, 0.1, 0.022), empunha(0.2, 0.4, 0.022), anel(-0.735, 0.025, 0.06, '#b98a35'));
}
/** The crossbow of the pass's watch: copper limbs in two leaves over dark wood, brass plates, and a drop of amber to aim through. */
export function bestaDaVigia() {
	const COBRE = '#b5673a';
	const LATAO = '#b98a35';
	const coronha = pinta(pilha([[-0.31, roda(4, 0.034, 0.062, Math.PI / 4)], [-0.24, roda(4, 0.032, 0.052, Math.PI / 4)], [-0.15, roda(4, 0.028, 0.034, Math.PI / 4)], [0.02, roda(4, 0.032, 0.034, Math.PI / 4)], [0.42, roda(4, 0.029, 0.032, Math.PI / 4)]]), '#5b3a29', { mancha: 0.08 });
	const asa = (y, k, cor, t) => {
		const fora = [[-0.31 * k, y - 0.15], [-0.25 * k, y - 0.065], [-0.13 * k, y - 0.012], [0, y], [0.13 * k, y - 0.012], [0.25 * k, y - 0.065], [0.31 * k, y - 0.15]];
		const dentro = [[0.22 * k, y - 0.09], [0.12 * k, y - 0.046], [0, y - 0.036], [-0.12 * k, y - 0.046], [-0.22 * k, y - 0.09]];
		const a = [...fora, ...dentro];
		return pinta(lamina(a, a.map(([x, v], i) => [x * 0.98, v + (i < 7 ? -0.007 : 0.006)]), t), cor, { feito: 'metal', sombra: () => 1.06 });
	};
	const pontas = [1, -1].map((s) => poe(pinta(new THREE.IcosahedronGeometry(0.02, 0), LATAO), 0.308 * s, 0.253));
	const linha = new THREE.Line(new THREE.BufferGeometry().setFromPoints([V(-0.305, 0.255, 0.004), V(0, 0.12, 0.036), V(0.305, 0.255, 0.004)]), new THREE.LineBasicMaterial({ color: '#e8d9b0' }));
	linha.frustumCulled = false;
	const virote = junta(cabo(0.09, 0.42, 0.008, '#d9c49a', 5), pinta(pilha([[0.41, roda(4, 0.019)], [0.5, roda(4, 0.001)]]), LATAO));
	virote.position.z = 0.036;
	// The sight: a ring that stands on the stock with the amber in it.
	const mira = poe(junta(poe(pinta(new THREE.TorusGeometry(0.034, 0.0075, 5, 10).rotateX(Math.PI / 2), LATAO, { feito: 'metal' }), 0, 0, 0.052), poe(cabo(-0.02, 0.02, 0.008, LATAO, 5), 0, 0, 0.018, 0)), 0, 0.215, 0.026);
	mira.children[1].rotation.x = Math.PI / 2;
	const ambar = pedra(0.021, '#f0a93a', '#c26a10');
	ambar.position.set(0, 0.215, 0.078);
	const chapa = (y, h) => pinta(pilha([[y - h / 2, roda(4, 0.0345, 0.037, Math.PI / 4)], [y + h / 2, roda(4, 0.0345, 0.037, Math.PI / 4)]]), LATAO, { feito: 'metal' });
	const estribo = poe(pinta(new THREE.TorusGeometry(0.038, 0.009, 4, 6), LATAO), 0, 0.46);
	const gatilho = poe(pinta(pilha([[-0.05, roda(4, 0.008)], [0.03, roda(4, 0.008)]]), LATAO), 0, 0, -0.047);
	const roda_ = poe(pinta(new THREE.CylinderGeometry(0.036, 0.036, 0.014, 9).rotateZ(Math.PI / 2), COBRE, { feito: 'metal' }), 0.042, -0.12, 0);
	const manivela = junta(roda_, poe(cabo(0, 0.085, 0.008, LATAO, 5), 0.055, -0.12, 0, -0.5), poe(cabo(0, 0.05, 0.013, PAU_ESCURO, 5), 0.098, -0.05, 0, -1.4));
	return junta(coronha, asa(0.385, 1, COBRE, 0.02), asa(0.345, 0.74, LATAO, 0.015), pontas, linha, virote, mira, ambar, chapa(0.33, 0.05), chapa(-0.02, 0.03), chapa(-0.285, 0.035), estribo, gatilho, manivela);
}
/** A round shield with the sun coming up in it, rose and gold: the color she wore before the ice. */
export const escudoDaAlvorada = () => placa(roda(14, 0.275, 0.275, Math.PI / 14), {
	cores: ['#b9626b', '#6b3f3a'],
	aro: '#b98a35',
	emblema: (x) => {
		const chao = -0.06;
		const raio = (a, largo, longe, cor) => desenho(x - 0.01, [[Math.sin(a - largo) * 0.115, chao + Math.cos(a - largo) * 0.115], [Math.sin(a) * longe, chao + Math.cos(a) * longe], [Math.sin(a + largo) * 0.115, chao + Math.cos(a + largo) * 0.115]].reverse(), cor);
		const sol = desenho(x + 0.004, [...Array.from({ length: 9 }, (_, i) => [Math.cos((i / 8) * Math.PI) * 0.1, chao + Math.sin((i / 8) * Math.PI) * 0.1])], '#ffcf6a');
		sol.material.emissive.set('#c9781a');
		sol.material.emissiveIntensity = 0.45;
		sol.name = 'pedra';
		return junta([-1.32, -0.66, 0, 0.66, 1.32].map((a) => raio(a, 0.2, Math.abs(a) > 1 ? 0.225 : a ? 0.25 : 0.285, '#e9b45a')), [-0.99, -0.33, 0.33, 0.99].map((a) => raio(a, 0.13, 0.2, '#f0d6a8')), sol, desenho(x, [[-0.225, chao], [0.225, chao], [0.215, chao - 0.028], [-0.215, chao - 0.028]], '#b98a35'), [[0.17, -0.12], [0.12, -0.16]].map(([w, y]) => desenho(x - 0.008, [[-w, y], [w, y], [w - 0.02, y - 0.014], [-w + 0.02, y - 0.014]], '#e4a98f')));
	}
});

// ---- plainer and finer kin of what is above ----
/** A hatchet for firewood: a short light handle and a small wedge of iron, nothing else. */
export function machadinhaDeLenha() {
	const topo = 0.3;
	const cunha = [[-0.035, topo + 0.035], [0.02, topo + 0.04], [0.09, topo + 0.05], [0.132, topo + 0.074], [0.142, topo + 0.01], [0.128, topo - 0.066], [0.08, topo - 0.04], [0.02, topo - 0.038], [-0.035, topo - 0.035]];
	const ferro = pinta(lamina(cunha, cunha.map(([x, y]) => (x > 0.1 ? [0.098, topo + (y - topo) * 0.7] : [x, y])), 0.021), '#6d757b', { feito: 'metal', sombra: (v) => (v.x > 0.1 ? 1.5 : 0.92), mancha: 0.06 });
	return junta(galho([V(-0.012, -0.13), V(0.01, -0.06), V(0.002, 0.08), V(-0.003, 0.22), V(0, topo + 0.06)], (k) => (k < 0.14 ? 0.025 - k * 0.045 : 0.0185), '#b98a58', 6), ferro, poe(galho([V(0, 0), V(0.028, -0.04), V(0.008, -0.075), V(-0.02, -0.035), V(0, 0)], () => 0.0045, '#b59a6c', 4), 0.004, -0.1, 0.012));
}
/** A harvest scythe set straight on its pole and tied with rope: what a farmer has when there is no spear. */
export function lancaDeColheita() {
	const y = 0.86;
	const fora = [[0.02, y - 0.02], [0.05, y + 0.1], [0.048, y + 0.24], [0.01, y + 0.38], [-0.075, y + 0.5]];
	const dentro = [[-0.032, y + 0.36], [-0.016, y + 0.24], [-0.014, y + 0.1], [-0.02, y - 0.02]];
	const a = [...fora, ...dentro];
	const m = a.map(([x, v], i) => (i < 5 ? [x - 0.026, v - (i === 4 ? 0.04 : 0)] : [x + 0.006, v]));
	return junta(galho([V(0.006, -0.72), V(-0.008, -0.3), V(0.01, 0.15), V(-0.006, 0.55), V(0, y)], () => 0.0195, '#a98456', 6), pinta(lamina(a, m, 0.011), '#8e979c', { feito: 'metal', sombra: fio(y, y + 0.5), mancha: 0.06 }), poe(empunha(-0.075, 0.075, 0.0245, '#c2a56e'), 0, y - 0.075), empunha(-0.1, 0.08, 0.0215, '#8a7a5c'), poe(tira(0.12, '#c2a56e'), 0.016, y - 0.14, 0.016, 0.35));
}
/** The spear of the pass: a leaf of bright steel as long as a forearm, wings under it, and the blue of the Guard. */
export function lancaDoPasso() {
	const y = 0.9;
	const folha = [[0.018, y], [0.05, y + 0.05], [0.07, y + 0.14], [0.052, y + 0.28], [0, y + 0.44], [-0.052, y + 0.28], [-0.07, y + 0.14], [-0.05, y + 0.05], [-0.018, y]];
	const asa = (s) => { const p = [[0.012 * s, y - 0.03], [0.07 * s, y - 0.005], [0.115 * s, y + 0.055], [0.085 * s, y - 0.03], [0.02 * s, y - 0.065]]; return pinta(lamina(p, p.map(([x, v]) => [x * 0.94, y - 0.02 + (v - y + 0.02) * 0.7]), 0.01), '#c4ccd0', { feito: 'metal' }); };
	const flamula = pinta(lamina([[0.02, y - 0.08], [0.2, y - 0.105], [0.155, y - 0.15], [0.21, y - 0.2], [0.02, y - 0.215]], [[0.022, y - 0.084], [0.196, y - 0.107], [0.151, y - 0.15], [0.204, y - 0.198], [0.022, y - 0.211]], 0.004), '#34506f', { feito: 'couro' });
	return junta(cabo(-0.72, y, 0.0195, '#4a3428'), pinta(lamina(folha, folha.map(([x, v]) => [x * 0.24, y + (v - y) * 0.88]), 0.018), '#c4ccd0', { feito: 'metal', sombra: fio(y, y + 0.44), mancha: 0.02 }), poe(pinta(new THREE.BoxGeometry(0.015, 0.2, 0.038), '#34506f', { feito: 'metal' }), 0, y + 0.13), asa(1), asa(-1), flamula, anel(y - 0.045, 0.027, 0.07, '#c4ccd0'), anel(y - 0.225, 0.0235, 0.022, '#c4ccd0'), empunha(-0.12, 0.1, 0.022, '#34506f'), empunha(0.2, 0.4, 0.022, '#34506f'), anel(-0.735, 0.026, 0.07, '#c4ccd0'));
}
/** A woodsman's crossbow: all of wood, its bow a bent branch lashed on with cord. */
export function bestaDeMateiro() {
	const coronha = pinta(pilha([[-0.28, roda(4, 0.03, 0.05, Math.PI / 4)], [-0.15, roda(4, 0.026, 0.034, Math.PI / 4)], [0.02, roda(4, 0.028, 0.03, Math.PI / 4)], [0.38, roda(4, 0.025, 0.028, Math.PI / 4)]]), '#a98456', { mancha: 0.1 });
	const ramo = galho([V(-0.27, 0.25), V(-0.17, 0.325), V(0, 0.352), V(0.17, 0.325), V(0.27, 0.25)], (k) => 0.021 - 0.011 * Math.abs(k - 0.5) * 2, '#6f4f34', 6);
	const linha = new THREE.Line(new THREE.BufferGeometry().setFromPoints([V(-0.268, 0.252, 0.004), V(0, 0.12, 0.032), V(0.268, 0.252, 0.004)]), new THREE.LineBasicMaterial({ color: '#d8c79c' }));
	linha.frustumCulled = false;
	const virote = junta(cabo(0.09, 0.38, 0.008, '#d9c49a', 5), pinta(pilha([[0.37, roda(4, 0.017)], [0.45, roda(4, 0.001)]]), ACO));
	virote.position.z = 0.032;
	const laco = [0.6, -0.6].map((a) => { const g = poe(empunha(-0.045, 0.045, 0.0085, '#c2a56e'), 0, 0.35, 0.026, a); return g; });
	return junta(coronha, ramo, linha, virote, laco, poe(empunha(-0.02, 0.02, 0.034, '#c2a56e'), 0, 0.315), poe(pinta(pilha([[-0.05, roda(4, 0.008)], [0.03, roda(4, 0.008)]]), PAU_ESCURO), 0, 0, -0.043));
}
/** The Guard's shield: one round of iron with the notch of the pass in blue. */
export const escudoDaGuarda = () => placa(roda(16, 0.26, 0.26, Math.PI / 16), {
	cores: ['#8d969c', '#5a4030'],
	aro: '#565e65',
	emblema: (x) => junta(desenho(x - 0.008, [[-0.215, 0.115], [-0.12, 0.115], [0, -0.03], [0.12, 0.115], [0.215, 0.115], [0.235, 0.05], [0.15, 0.05], [0, -0.13], [-0.15, 0.05], [-0.235, 0.05]], '#34506f'), poe(pinta(new THREE.IcosahedronGeometry(0.036, 0), '#c4ccd0', { feito: 'metal' }), x + 0.002, 0.075, 0), [[0, -0.19], [0.15, -0.13], [-0.15, -0.13]].map(([z, y]) => poe(pinta(new THREE.IcosahedronGeometry(0.016, 0), '#c4ccd0', { feito: 'metal' }), x - 0.006, y, z)))
});
