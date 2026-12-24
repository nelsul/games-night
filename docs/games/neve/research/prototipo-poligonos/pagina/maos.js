// Open hands, for whoever was modeled with closed fists and has nothing to hold: a palm, four fingers and a thumb, in facets, in the
// color of the fist they take the place of. x goes to the thumb, y along the fingers.
import * as THREE from 'three';
import { pinta, pilha, roda } from './armas.js';

const rad = Math.PI / 180;
/** How each finger bends, in degrees: index, middle, ring, little, thumb, and how far apart they stand. */
export const GESTO = {
	aberta: [2, 6, 10, 16, 8, 9],
	ordem: [0, 16, 26, 36, 14, 6],
	palma: [-4, -2, -2, 0, 4, 7],
	pede: [14, 20, 26, 34, 6, 8],
	calma: [26, 34, 42, 50, 22, 4],
	aponta: [0, 88, 96, 100, 58, 2],
	garra: [44, 40, 42, 48, 34, 14],
	fecha: [84, 88, 92, 96, 60, 2]
};
/** L: how long the palm is · W: how wide · dentro: 1 when the palm looks along z, -1 when it looks the other way · unhas: pointed fingers. */
export function mao({ L, W, cor, dentro = 1, unhas = false, longos = 1 }) {
	const g = new THREE.Group();
	const tom = (y0, y1) => (v) => 0.94 + 0.18 * Math.min(1, Math.max(0, (v.y - y0) / (y1 - y0)));
	const faz = (rings) => pinta(pilha(rings), cor, { feito: 'papel', mancha: 0.03, passo: 0.6, sombra: tom(rings[0][0], rings.at(-1)[0]) });
	g.add(faz([[-0.12 * L, roda(7, 0.3 * W, 0.24 * W)], [0.06 * L, roda(7, 0.36 * W, 0.25 * W)], [0.34 * L, roda(7, 0.5 * W, 0.24 * W, 0.2)], [0.6 * L, roda(7, 0.49 * W, 0.19 * W, 0.2)], [0.68 * L, roda(7, 0.42 * W, 0.12 * W, 0.2)]]));
	const dedo = (x, y, comprido, r, partes) => {
		const juntas = [];
		let em = g;
		let raio = r;
		partes.forEach((k, i) => {
			const j = new THREE.Group();
			const l = comprido * k;
			const fim = i === partes.length - 1;
			const menor = fim ? (unhas ? 0.02 : 0.6) : 0.9;
			j.position.set(i ? 0 : x, i ? comprido * partes[i - 1] : y, 0);
			j.add(faz(fim ? [[-0.25 * raio, roda(5, raio * 0.9)], [l * 0.62, roda(5, raio * (unhas ? 0.6 : 0.94))], [l * (unhas ? 1.35 : 1), roda(5, raio * menor)]] : [[-0.25 * raio, roda(5, raio * 0.94)], [l * 0.5, roda(5, raio)], [l + 0.1 * raio, roda(5, raio * menor)]]));
			em.add(j);
			juntas.push(j);
			em = j;
			raio *= 0.9;
		});
		return juntas;
	};
	const quatro = [[0.35, 0.62], [0.12, 0.7], [-0.12, 0.65], [-0.34, 0.5]].map(([x, c], i) => dedo(x * W, (0.62 - Math.abs(i - 1.2) * 0.03) * L, c * L * longos, 0.125 * W, [0.44, 0.32, 0.24]));
	const polegar = dedo(0.4 * W, 0.16 * L, 0.62 * L * longos, 0.145 * W, [0.52, 0.48]);
	/** Bends the fingers as said in GESTO. */
	g.userData.posa = (c) => {
		quatro.forEach((js, i) => js.forEach((j, k) => j.rotation.set(dentro * c[i] * [0.42, 0.62, 0.42][k] * 1.0 * rad, 0, (k ? 0 : (i - 1.5) * c[5]) * rad)));
		polegar.forEach((j, k) => j.rotation.set(dentro * (k ? c[4] : c[4] * 0.5 + 14) * rad, 0, (k ? 14 : -52 + c[4] * 0.35) * rad));
	};
	g.userData.posa(GESTO.aberta);
	return g;
}
