// What goes on a head, molded on that very head (hair included) and painted like the weapons. Meters; the face looks along x.
import * as THREE from 'three';
import { pinta, lamina, galho, V, ACO, FERRO, BRONZE, COURO } from './armas.js';

const N = 16;
const giro = (i) => (i / N) * Math.PI * 2;
/** How far from the face a place around the head is, in radians. */
const rosto = (i) => Math.min(giro(i), Math.PI * 2 - giro(i));

/** Asks the head how wide it is at each height. A lock or an ear that sticks out alone doesn't count. */
function molde({ box, pontos }) {
	const c = box.getCenter(V());
	const h = box.max.y - box.min.y;
	const volta = (y) => {
		const r = new Array(N).fill(0);
		for (let i = 0; i < pontos.length; i += 3) {
			if (Math.abs(pontos[i + 1] - y) > h * 0.09) continue;
			const [x, z] = [pontos[i] - c.x, pontos[i + 2] - c.z];
			const k = Math.round((((Math.atan2(z, x) + Math.PI * 2) % (Math.PI * 2)) / (Math.PI * 2)) * N) % N;
			r[k] = Math.max(r[k], Math.hypot(x, z));
		}
		const meio = [...r].sort((a, b) => a - b)[Math.floor(N * 0.55)] || h * 0.4;
		const liso = r.map((v) => Math.min(Math.max(v, meio * 0.8), meio * 1.14));
		return liso.map((v, i) => Math.max(v * 0.9, (liso[(i + N - 1) % N] + v * 2 + liso[(i + 1) % N]) / 4));
	};
	/** A ring at a height, this far from the head; k draws it in, as a dome does. */
	const anel = (y, folga, k = 1, so = () => true) => volta(y).map((r, i) => (so(i) ? [c.x + Math.cos(giro(i)) * (r + folga) * k, y, c.z + Math.sin(giro(i)) * (r + folga) * k] : null));
	/** Rings from a height to over the hair. */
	const cupula = (y, folga, alto, perfil) => {
		const base = volta(y);
		return perfil.map(([t, k]) => base.map((r, i) => [c.x + Math.cos(giro(i)) * (r + folga) * k, y + alto * t, c.z + Math.sin(giro(i)) * (r + folga) * k]));
	};
	const fora = (y, i, folga) => {
		const r = volta(y)[i] + folga;
		return V(c.x + Math.cos(giro(i)) * r, y, c.z + Math.sin(giro(i)) * r);
	};
	return { c, h, topo: box.max.y, anel, cupula, fora };
}
/** A skin of facets over rings; where a ring has nothing, it is open. */
function casca(rings, cor, mais) {
	const pos = [];
	for (let r = 1; r < rings.length; r++) {
		for (let i = 0; i < N; i++) {
			const j = (i + 1) % N;
			const [a, b, e, f] = [rings[r - 1][i], rings[r - 1][j], rings[r][i], rings[r][j]];
			if (a && b && e && f) pos.push(...a, ...b, ...e, ...b, ...f, ...e);
		}
	}
	const g = new THREE.BufferGeometry();
	g.setAttribute('position', new THREE.Float32BufferAttribute(pos, 3));
	return pinta(g, cor, mais);
}
const junta = (...os) => {
	const g = new THREE.Group();
	g.add(...os.flat());
	return g;
};
const rebite = (p, r = 0.012, cor = '#c4ccd0') => {
	const m = pinta(new THREE.IcosahedronGeometry(r, 0), cor, { feito: 'metal' });
	m.position.copy(p);
	return m;
};
/** A band around the head: thicker in the middle. */
const faixa = (m, y, alto, folga, cor, mais) => casca([m.anel(y - alto / 2, folga), m.anel(y - alto / 4, folga + 0.011), m.anel(y + alto / 4, folga + 0.011), m.anel(y + alto / 2, folga)], cor, mais);
/** Where a rim goes along open plates: from one side of the face, around the nape, to the other. */
const orla = (m, y, folga, abre, r, cor) => galho(Array.from({ length: N + 1 }, (_, i) => i % N).filter((i) => rosto(i) >= abre).sort((a, b) => a - b).map((i) => m.fora(y, i, folga)), () => r, cor, 5);
/** The guard for the nose, from the brow to the bridge. */
function nasal(m, y, alto, cor) {
	const g = lamina([[-0.026, 0], [0.026, 0], [0.015, -alto * 0.8], [0, -alto], [-0.015, -alto * 0.8]], [[-0.012, -0.004], [0.012, -0.004], [0.007, -alto * 0.76], [0, -alto * 0.9], [-0.007, -alto * 0.76]], 0.011);
	const o = pinta(g, cor);
	o.rotation.y = Math.PI / 2;
	o.position.copy(m.fora(y, 0, 0.024));
	return o;
}
const REDONDO = [[0, 1], [0.26, 0.98], [0.52, 0.87], [0.76, 0.66], [0.93, 0.36], [1, 0.03]];

export function elmo(cab) {
	const m = molde(cab);
	const y = m.topo - m.h * 0.66;
	const alto = m.topo - y + 0.035;
	const placa = (i) => rosto(i) > 0.95 && rosto(i) < 2.4;
	return junta(
		casca(m.cupula(y, 0.022, alto, REDONDO), ACO, { sombra: (v) => 0.72 + 0.34 * ((v.y - y) / alto) }),
		faixa(m, y + 0.012, 0.055, 0.02, BRONZE),
		casca([m.anel(y + 0.01, 0.027, 1, placa), m.anel(y - m.h * 0.18, 0.03, 1, placa), m.anel(y - m.h * 0.34, 0.026, 1, placa)], COURO, { sombra: (v) => 0.78 + 0.5 * ((v.y - y) / m.h + 0.34) }),
		orla(m, y - m.h * 0.34, 0.028, 0.95, 0.011, COURO),
		nasal(m, y, m.h * 0.26, BRONZE),
		[2, 5, 8, 11, 14].map((i) => rebite(m.fora(y + 0.012, i, 0.033)))
	);
}
/** For the plate armor: a helm like a bell, that flares over the neck and leaves the face and the beard free. */
export function elmoSino(cab) {
	const m = molde(cab);
	const y = m.topo - m.h * 0.64;
	const alto = m.topo - y + 0.05;
	const fecha = (abre) => (i) => rosto(i) >= abre;
	const baixo = y - m.h * 0.52;
	const borda = [3, N - 3].map((i) => galho([m.fora(y, i, 0.026), m.fora(y - m.h * 0.26, i, 0.028), m.fora(baixo, i, 0.05)], () => 0.0125, BRONZE, 5));
	const topo = V(m.c.x, y + alto, m.c.z);
	return junta(
		casca(m.cupula(y, 0.026, alto, [[0, 1], [0.2, 0.985], [0.42, 0.9], [0.64, 0.74], [0.83, 0.5], [0.95, 0.26], [1, 0.08]]), FERRO, { sombra: (v) => 0.86 + 0.42 * ((v.y - y) / alto) }),
		casca([m.anel(y + 0.01, 0.024, 1, fecha(1)), m.anel(y - m.h * 0.2, 0.024, 1, fecha(1)), m.anel(y - m.h * 0.38, 0.032, 1, fecha(1)), m.anel(baixo, 0.052, 1, fecha(1))], FERRO, { sombra: (v) => 0.84 + 0.3 * ((v.y - baixo) / (y - baixo)) }),
		faixa(m, y + 0.015, 0.06, 0.024, BRONZE),
		orla(m, baixo, 0.052, 1, 0.014, BRONZE),
		borda,
		nasal(m, y, m.h * 0.3, BRONZE),
		// Four ribs up to the knob, as on a bell.
		[2, 6, 10, 14].map((i) => galho(m.cupula(y, 0.03, alto, [[0.06, 1], [0.42, 0.91], [0.64, 0.75], [0.83, 0.51], [0.98, 0.16]]).map((r) => V(...r[i])), () => 0.0095, BRONZE, 4)),
		rebite(topo.clone().add(V(0, 0.005, 0)), 0.036, BRONZE),
		rebite(topo.clone().add(V(0, 0.045, 0)), 0.02, '#d09a4c'),
		[1, 4, 7, 9, 12, 15].map((i) => rebite(m.fora(y + 0.015, i, 0.037)))
	);
}
/** For the hunting leathers: a felt cap in a thick roll of fur, made of locks. */
export function gorro(cab) {
	const m = molde(cab);
	const y = m.topo - m.h * 0.47;
	const alto = m.topo - y + 0.03;
	const mechas = [];
	const dado = (n) => Math.abs(Math.sin(n * 91.7) * 43.7) % 1;
	for (let fila = 0; fila < 3; fila++) {
		for (let i = 0; i < 22; i++) {
			const a = ((i + fila * 0.5) / 22) * Math.PI * 2;
			const k = Math.round((a / (Math.PI * 2)) * N) % N;
			const p = m.fora(y, k, 0.016 + (fila === 1 ? 0.016 : 0.004));
			p.y = y + (1 - fila) * m.h * 0.085;
			const l = 0.044 + dado(i + fila * 31) * 0.02;
			const g = new THREE.ConeGeometry(0.03, l, 4).translate(0, l * 0.32, 0);
			const tufo = pinta(g, ['#6b4c37', '#5a3f2e', '#4d3527'][fila], { feito: 'couro', mancha: 0.16 });
			tufo.position.copy(p);
			tufo.rotation.set(0, -a, -(1.9 + fila * 0.42 + dado(i * 3 + fila) * 0.35), 'YXZ'); // out from the head, and more and more down
			mechas.push(tufo);
		}
	}
	return junta(casca(m.cupula(y, 0.018, alto, REDONDO), '#46593f', { feito: 'couro', passo: 0.75, sombra: (v) => 0.76 + 0.3 * ((v.y - y) / alto) }), faixa(m, y, 0.09, 0.012, '#4d3527', { feito: 'couro' }), mechas);
}
/** For the bark armor: a band of carved wood, two antlers and a copper leaf in front. */
export function coroa(cab) {
	const m = molde(cab);
	const y = m.topo - m.h * 0.56;
	const g = junta(faixa(m, y, 0.05, 0.006, '#6b4a33'));
	for (const [i, s] of [[3, 1], [N - 3, -1]]) {
		const b = m.fora(y, i, 0.008);
		const p = (x, up, z) => b.clone().add(V(x, up, z * s));
		g.add(galho([b, p(-0.03, 0.09, 0.05), p(-0.02, 0.19, 0.07), p(0.03, 0.27, 0.05)], (k) => 0.021 - 0.018 * k, '#c9b48c', 5), galho([p(-0.03, 0.09, 0.05), p(-0.08, 0.15, 0.09), p(-0.09, 0.2, 0.1)], (k) => 0.014 - 0.012 * k, '#c9b48c', 5), galho([p(-0.022, 0.17, 0.07), p(-0.06, 0.23, 0.08), p(-0.07, 0.27, 0.075)], (k) => 0.011 - 0.009 * k, '#c9b48c', 5));
	}
	const frente = m.fora(y - 0.012, 0, 0.018);
	for (const [a, l] of [[0.55, 0.072], [0, 0.098], [-0.55, 0.072]]) {
		const folha = pinta(new THREE.ConeGeometry(0.024, l, 4).scale(0.35, 1, 1).translate(0, l / 2, 0), '#b85c2a', { feito: 'couro' });
		folha.position.copy(frente);
		folha.rotation.x = a;
		g.add(folha);
	}
	return g;
}
/** For the frost armor: a silver circlet, with points of ice in front. */
export function diadema(cab) {
	const m = molde(cab);
	const y = m.topo - m.h * 0.56;
	const gelo = { feito: 'metal', brilho: { emissive: '#1c5f92', emissiveIntensity: 0.4 } };
	const g = junta(faixa(m, y, 0.034, 0.004, '#a9b6bf', { feito: 'metal' }));
	for (const [i, l] of [[-3, 0.05], [-2, 0.072], [-1, 0.1], [0, 0.15], [1, 0.1], [2, 0.072], [3, 0.05]]) {
		const k = (i + N) % N;
		const p = pinta(new THREE.CylinderGeometry(0.002, 0.021, l, 5).translate(0, l / 2, 0), i ? '#93cbe6' : '#7fc4e6', gelo);
		p.position.copy(m.fora(y + 0.008, k, 0.01));
		p.rotation.set(Math.sin(giro(k)) * 0.16, 0, -Math.cos(giro(k)) * 0.14);
		g.add(p);
	}
	const gema = pinta(new THREE.OctahedronGeometry(0.024).scale(0.6, 1.3, 1), '#2f63b8', { feito: 'metal', brilho: { emissive: '#12306e', emissiveIntensity: 0.6 } });
	gema.position.copy(m.fora(y, 0, 0.018));
	g.add(gema);
	return g;
}
/** A wide hat with a bent top, an ochre band and three leaves. */
export function chapeu(cab) {
	const m = molde(cab);
	const y = m.topo - m.h * 0.34;
	const base = m.anel(y, 0.012).map(([x, , z]) => [x - m.c.x, z - m.c.z]);
	/** k: how wide · up, back: where, in heads · aba: how the brim waves. */
	const ring = (k, up, back = 0, aba = 0) => base.map(([x, z], i) => [m.c.x + x * k - back * m.h, y + up * m.h + x * k * 0.11 + (i % 2 ? aba : -aba) * m.h, m.c.z + z * k]);
	const couro = { feito: 'couro', passo: 0.75, mancha: 0.07 };
	const g = junta(
		casca([ring(1.95, -0.1, 0, 0.018), ring(1.55, 0), ring(1.04, 0.02)], '#6f4d37', couro),
		casca([ring(1.95, -0.1, 0, 0.018), ring(1, -0.03)], '#4d3426', couro),
		casca([ring(1.06, 0), ring(1.0, 0.2)], '#c18a35', couro),
		casca([ring(1, 0.2), ring(0.82, 0.52, 0.03), ring(0.58, 0.96, 0.1), ring(0.37, 1.3, 0.26), ring(0.2, 1.5, 0.5), ring(0.02, 1.44, 0.82)], '#6f4d37', couro)
	);
	for (const [a, l] of [[0.5, 0.15], [0, 0.18], [-0.5, 0.15]]) {
		const folha = pinta(new THREE.ConeGeometry(0.036, l, 4).scale(1, 1, 0.35).translate(0, l / 2, 0), '#b85c2a', couro);
		folha.position.copy(m.fora(y + m.h * 0.06, 3, 0.02));
		folha.rotation.set(0.25, 0, a);
		g.add(folha);
	}
	return g;
}
