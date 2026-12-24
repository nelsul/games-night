// What only creatures hold, built as the rest of the weapons are (armas.js): along y, the fist at 0. Meters, for a hand of ours.
import * as THREE from 'three';
import { V, pinta, lamina, galho, pilha, roda, cabo, empunha, anel, pedra, junta, poe, corpoDeSino, machado, FERRO, COURO } from './armas.js';
import { ARMAS, DAS_CRIATURAS } from './bonecos.js';
import { PESADA, CAJADO, LANCA, CHAVES, PUNHOS, GESTOS } from './chaves.js';

const FERRUGEM = '#8d6a50';
/** The great scythe of the straw giant: a bent pole, and a blade as long as an arm. */
export function foice() {
	const topo = 0.86;
	const fora = [[0.0, 0.05], [0.16, 0.075], [0.34, 0.03], [0.5, -0.08], [0.62, -0.26]];
	const dentro = [[0.62, -0.26], [0.44, -0.12], [0.29, -0.045], [0.14, -0.02], [0.0, -0.03]];
	const a = [...fora, ...dentro.slice(1)].map(([x, y]) => [x + 0.02, topo + y]);
	const m = a.map(([x, y], i) => (i < 5 ? [x, y - (i === 4 ? 0 : 0.018)] : [x, y + 0.012]));
	const folha = pinta(lamina(a, m, 0.016), '#8f999d', { feito: 'metal', mancha: 0.07, sombra: (v) => (v.y < topo - 0.02 - (v.x > 0.3 ? (v.x - 0.3) * 0.6 : 0) ? 1.3 : 0.86) });
	return junta(galho([V(0.03, -0.62), V(-0.02, -0.3), V(0.012, 0.06), V(0, 0.45), V(0.0, topo + 0.05)], (k) => 0.024 + 0.003 * k, '#6e4d33', 7), folha, poe(pinta(pilha([[-0.05, roda(6, 0.04)], [0.06, roda(6, 0.04)]]), FERRO), 0.0, topo + 0.01), anel(topo - 0.07, 0.036, 0.03, '#8a6a42'), galho([V(0.0, 0.3), V(0.06, 0.32), V(0.1, 0.33)], () => 0.014, '#6e4d33', 5), empunha(-0.08, 0.08, 0.029, '#8a6a42'));
}
/** A small hand sickle of ice-cold iron. */
export function foicinha() {
	const n = 9;
	const arco = (r, dy, a0, a1) => Array.from({ length: n }, (_, i) => { const t = a0 + ((a1 - a0) * i) / (n - 1); return [0.13 - Math.cos(t) * r, 0.24 + dy + Math.sin(t) * r * 1.12]; });
	const fora = arco(0.17, 0, -0.75, 2.2);
	const dentro = arco(0.143, -0.012, -0.7, 2.12).reverse();
	const a = [...fora, ...dentro];
	const c = a.map(([x, y], i) => { const o = a[a.length - 1 - i]; return [x + (o[0] - x) * 0.42, y + (o[1] - y) * 0.42]; });
	return junta(pinta(lamina(a, c, 0.011), '#9fc0d2', { feito: 'metal', mancha: 0.08, sombra: () => 1.12, brilho: { emissive: '#1d4f74', emissiveIntensity: 0.25 } }), cabo(-0.12, 0.1, 0.018, '#5c4636'), anel(0.1, 0.022, 0.03, FERRO), empunha(-0.09, 0.07, 0.0205, '#3f5168'));
}
/** The ferryman's oar. */
export function remo() {
	const y = 0.66;
	const a = [[0.02, y], [0.062, y + 0.09], [0.075, y + 0.26], [0.062, y + 0.44], [0, y + 0.475], [-0.062, y + 0.44], [-0.075, y + 0.26], [-0.062, y + 0.09], [-0.02, y]];
	return junta(cabo(-0.72, y + 0.12, 0.022, '#74583c', 7), pinta(lamina(a, a.map(([x, v]) => [x * 0.3, y + (v - y) * 0.9 + 0.02]), 0.016), '#86694a', { feito: 'madeira', mancha: 0.1, sombra: (v) => 1.05 - Math.max(0, v.y - y - 0.25) * 1.1 }), poe(cabo(-0.05, 0.05, 0.02, '#74583c', 6), 0, -0.73, 0, Math.PI / 2), empunha(-0.09, 0.09, 0.026, '#6b6f5c'), [0.42, 0.45, 0.48].map((v) => anel(v, 0.0245, 0.02, '#b5a076')));
}
/** A soft light that always looks at whoever watches. */
function halo(r, cor, forca = 0.7) {
	const c = Object.assign(document.createElement('canvas'), { width: 64, height: 64 });
	const g = c.getContext('2d');
	const luz = g.createRadialGradient(32, 32, 0, 32, 32, 32);
	luz.addColorStop(0, 'rgba(255,255,255,1)');
	luz.addColorStop(0.3, 'rgba(255,255,255,.42)');
	luz.addColorStop(1, 'rgba(255,255,255,0)');
	g.fillStyle = luz;
	g.fillRect(0, 0, 64, 64);
	const s = new THREE.Sprite(new THREE.SpriteMaterial({ map: new THREE.CanvasTexture(c), color: cor, transparent: true, opacity: forca, blending: THREE.AdditiveBlending, depthWrite: false }));
	s.scale.setScalar(r * 2);
	return s;
}
/** An ember in the dark: an eye with nobody behind it. */
export function brasa(r, longe, cor) {
	return junta(new THREE.Mesh(new THREE.IcosahedronGeometry(r, 1), new THREE.MeshBasicMaterial({ color: cor })), halo(longe, cor, 0.55));
}
/** The lantern at his belt: it hangs from its ring, at 0. Six panes, darker at the corners, a flame inside and its light around. */
export function lampiao() {
	const n = 6;
	const vidro = pinta(pilha([[-0.182, roda(n, 0.04)], [-0.15, roda(n, 0.05)], [-0.1, roda(n, 0.05)], [-0.068, roda(n, 0.036)]]), '#e9a24a', { feito: 'papel', mancha: 0.16, sombra: (v) => 1.3 - Math.abs(v.y + 0.135) * 9, brilho: { emissive: '#c4610f', emissiveIntensity: 0.55 } });
	const chama = pinta(pilha([[-0.165, roda(5, 0.012)], [-0.145, roda(5, 0.021)], [-0.12, roda(5, 0.012)], [-0.092, roda(5, 0.001)]]), '#fff0c0', { feito: 'papel', brilho: { emissive: '#ffcf6a', emissiveIntensity: 1 } });
	chama.name = 'pedra';
	chama.scale.set(2.3, 1, 2.3);
	const barra = (a) => galho([V(Math.cos(a) * 0.042, -0.188, Math.sin(a) * 0.042), V(Math.cos(a) * 0.056, -0.15, Math.sin(a) * 0.056), V(Math.cos(a) * 0.056, -0.1, Math.sin(a) * 0.056), V(Math.cos(a) * 0.04, -0.062, Math.sin(a) * 0.04)], () => 0.0062, '#4a4038', 4);
	const h = halo(0.2, '#ffa94a', 0.6);
	h.position.y = -0.125;
	return junta(poe(pinta(new THREE.TorusGeometry(0.024, 0.0055, 4, 8), '#4a4038', { feito: 'metal' }), 0, -0.012), pinta(pilha([[-0.072, roda(n, 0.06)], [-0.06, roda(n, 0.064)], [-0.046, roda(n, 0.03)], [-0.034, roda(n, 0.012)]]), '#5a4c3e', { feito: 'metal' }), vidro, chama, Array.from({ length: n }, (_, i) => barra((i * Math.PI * 2) / n)), pinta(pilha([[-0.208, roda(n, 0.046)], [-0.196, roda(n, 0.058)], [-0.18, roda(n, 0.052)]]), '#5a4c3e', { feito: 'metal' }), h);
}
/** A lance grown out of ice. */
export function lancaDeGelo() {
	const gelo = (g, k = 1) => pinta(g, '#5e9fcc', { feito: 'metal', mancha: 0.3, sombra: (v) => k * (0.72 + (v.y + 0.7) * 0.26), brilho: { emissive: '#0f3f78', emissiveIntensity: 0.3 } });
	const lasca = (x, y, z, l, r, a, b) => { const o = gelo(new THREE.ConeGeometry(r, l, 5).translate(0, l / 2, 0), 1.12); o.position.set(x, y, z); o.rotation.set(b, 0, a); return o; };
	return junta(gelo(pilha([[-0.74, roda(6, 0.004)], [-0.6, roda(6, 0.026)], [-0.2, roda(6, 0.022, 0.026, 0.3)], [0.2, roda(6, 0.028)], [0.6, roda(6, 0.024, 0.028, 0.4)], [0.86, roda(6, 0.034)]])), gelo(pilha([[0.8, roda(6, 0.03)], [0.92, roda(6, 0.066, 0.034)], [1.06, roda(6, 0.05, 0.028)], [1.34, roda(6, 0.002)]]), 1.15), lasca(0.02, 0.84, 0, 0.2, 0.024, -0.7, 0), lasca(-0.02, 0.8, 0, 0.17, 0.022, 0.75, 0), lasca(0, 0.78, 0.02, 0.13, 0.018, 0, 0.7), lasca(0.015, 0.42, 0, 0.1, 0.014, -0.8, 0.2), lasca(-0.015, -0.42, 0, 0.09, 0.013, 2.2, 0.1));
}
/** A branch from the kiln, still burning at its end. */
export function ticao() {
	const chama = (x, y, z, l, g, cor, t) => poe(pinta(pilha([[0, roda(5, g * 0.7)], [l * 0.28, roda(5, g)], [l * 0.62, roda(5, g * 0.55)], [l, roda(5, 0.002)]]), cor, { mancha: 0.4, brilho: { emissive: cor, emissiveIntensity: 0.75 } }), x, y, z, t);
	const brasa = pinta(pilha([[0.44, roda(6, 0.034)], [0.52, roda(6, 0.038)], [0.58, roda(6, 0.02)]]), '#d9481a', { mancha: 0.5, brilho: { emissive: '#c23a08', emissiveIntensity: 0.8 } });
	brasa.name = 'pedra';
	return junta(galho([V(0.01, -0.16), V(-0.008, 0.02), V(0.014, 0.22), V(-0.004, 0.46)], (k) => 0.022 + 0.012 * k, '#352b27', 7), galho([V(0.01, 0.26), V(0.05, 0.31), V(0.07, 0.37)], (k) => 0.011 - 0.005 * k, '#352b27', 5), brasa, chama(0, 0.5, 0, 0.17, 0.034, '#e8641c', 0.12), chama(0.018, 0.5, 0.012, 0.12, 0.024, '#ffa838', -0.3), empunha(-0.08, 0.08, 0.0255, '#3f3029'));
}
/** A woodcutter's hatchet, small and plain. */
export const machadinha = () => { const o = machado({ dentes: false }); o.scale.set(0.82, 0.86, 0.82); return o; };
/** The bell that lost its voice: cracked from the mouth up. It hangs from 0. */
export function sinoRachado() {
	const s = corpoDeSino(0.085, 0.15, '#77673f');
	s.rotation.z = Math.PI;
	const racha = pinta(lamina([[0.0, -0.035], [0.012, -0.075], [-0.004, -0.1], [0.014, -0.15], [-0.012, -0.15], [-0.018, -0.1], [-0.004, -0.075]], Array(7).fill([0, -0.1]), 0.004), '#1d1a16', { feito: 'couro' });
	racha.position.z = 0.072;
	return junta(galho([V(0, 0.09), V(0.004, 0.04), V(0, 0)], () => 0.0055, '#b59a6c', 4), s, racha);
}
/** A splinter that floats ahead of an open hand, along its fingers (x). */
export function estilhaco() {
	const gelo = (l, r, cor) => pinta(pilha([[-l * 0.42, roda(5, 0.001)], [-l * 0.12, roda(5, r)], [l * 0.1, roda(5, r * 0.86)], [l * 0.58, roda(5, 0.001)]]), cor, { feito: 'metal', mancha: 0.18, sombra: (v) => 0.85 + (v.y / l) * 0.5, brilho: { emissive: '#1d6fb0', emissiveIntensity: 0.45 } });
	const g = junta(gelo(0.44, 0.052, '#8fd0ee'), poe(gelo(0.17, 0.02, '#d2f0fb'), 0.085, -0.1), poe(gelo(0.14, 0.017, '#d2f0fb'), -0.07, -0.13), poe(gelo(0.1, 0.014, '#5fa6d6'), 0.03, -0.2, 0.06));
	g.rotation.z = -Math.PI / 2;
	g.position.x = 0.36;
	return junta(g);
}
/** What is left of a dawn, over an open palm. */
export function aurora() {
	const o = pinta(new THREE.IcosahedronGeometry(0.05, 1), '#ffd9a0', { feito: 'papel', mancha: 0.12, brilho: { emissive: '#e0701a', emissiveIntensity: 0.5 } });
	const raio = (a, l) => { const r = pinta(pilha([[0.075, roda(4, 0.002)], [0.095, roda(4, 0.011)], [0.075 + l, roda(4, 0.001)]]), '#f7a865', { feito: 'papel', brilho: { emissive: '#d8541a', emissiveIntensity: 0.55 } }); r.rotation.x = a; return r; };
	const g = junta(o, Array.from({ length: 10 }, (_, i) => raio((i * Math.PI) / 5, i % 2 ? 0.035 : 0.065)));
	g.position.x = 0.17;
	return junta(g);
}
/** Nothing in the hands. */
export const nada = () => new THREE.Group();

/** Weapons from the game that heroes can take home are not here, but in ARMAS (bonecos.js). */
Object.assign(DAS_CRIATURAS, {
	foice: { nome: 'Foice do Ceifador', faz: foice, chaves: PESADA, duas: true, vira: 'chapa', corre: true, alcance: 1.6 },
	foicinha: { nome: 'Foice Fria', faz: foicinha, chaves: CHAVES, alcance: 1.1 },
	remo: { nome: 'Remo', faz: remo, chaves: CAJADO, duas: true, vira: 'chapa', corre: true, alcance: 1.7 },
	lanca_de_gelo: { nome: 'Lança de Gelo', faz: lancaDeGelo, chaves: LANCA, duas: true, vira: 'chapa', corre: true, alcance: 1.8 },
	ticao_da_carvoaria: { nome: 'Tição', faz: ticao, chaves: CHAVES, muda: ARMAS.malho_de_ferrador.muda, alcance: 1.0 },
	punhos: { nome: 'Punhos', faz: nada, chaves: PUNHOS, duas: true, alcance: 0.9 },
	ordem: { nome: 'Uma ordem', faz: nada, chaves: GESTOS, duas: true, tiro: 'arcano', luz: 'estilhaco' },
	amanhecer: { nome: 'O que sobrou de um amanhecer', faz: nada, chaves: GESTOS, duas: true, tiro: 'arcano', luz: 'aurora' },
	estilhaco: { nome: 'Estilhaço', faz: estilhaco },
	aurora: { nome: 'Aurora', faz: aurora },
	gestos: { nome: 'Mãos nuas', faz: nada, chaves: GESTOS, duas: true, tiro: 'arcano' }
});
