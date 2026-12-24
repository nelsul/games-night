// Every creature of the game, in the same shape as a person of bonecos.js: { quem, root, bones, itens, skin, corpo, poses, mix, alto, poe(pose) }.
// They all look along +x and show their left side: in a fight they are turned around (root.rotation.y = π), and look at the heroes.
import * as THREE from 'three';
import { pessoa, ARMAS } from './bonecos.js';
import { bicho, mix } from './bichos.js';
import { fogoFatuo, coracao, gela, crosta } from './gelo_e_fogo.js';
import { lampiao, brasa, sinoRachado, machadinha } from './armas_criaturas.js';
import { galho } from './armas.js';

const V = (x = 0, y = 0, z = 0) => new THREE.Vector3(x, y, z);
const Q = () => new THREE.Quaternion();
/** A woodcutter's hatchet is in the game's bag too. */
ARMAS.machadinha_de_lenha ??= { nome: 'Machadinha de Lenha', faz: machadinha, chaves: ARMAS.machado_dentado.chaves, muda: ARMAS.machado_dentado.muda, alcance: 0.95 };

const gente = (alto, mais) => ({ alto, pes: 0.8, maos: 0.92, frente: 0.05, cabeca: 0.62, elmos: {}, armas: Math.max(1, alto / 1.55), ...mais });
/** Where the fingers of the right hand point; its thumb is rd. For the left one they are ld and lb. */
const dedos = (...v) => Object.assign(v, { said: true });
/** The scarecrow keeps its arms open, as on the pole it came down from, and strikes with a whole arm. */
const CRUZ = {
	pronto: { hr: [-58, 2, 6], k: [-46, 6, -14], rn: [-0.5, 1.26, 0.5], rd: [0, 1, 0.2], ln: [0.52, 1.46, -0.16], ld: [0.95, 0.1, -0.3], lb: [0, 1, 0] },
	arma: { hr: [-84, -6, 8], c: [-14, -8, 6], k: [-50, 0, 10], rn: [-0.62, 1.52, 0.1], rd: [0.1, 1, 0], ln: [0.6, 1.2, 0.0], ld: [1, -0.1, 0], lb: [0, 1, 0] },
	golpe: { hr: [2, 16, -8], c: [16, 18, -6], k: [-20, 4, -10], rn: [0.74, 1.12, 0.3], rd: [0.1, 1, 0.1], ln: [-0.5, 1.36, -0.4], ld: [-0.9, 0.2, -0.5], lb: [0, 1, 0] },
	fim: { hr: [-30, 10, -6], k: [-34, 8, -12], rn: [0.42, 0.82, 0.5], rd: [0.4, 0.9, 0], ln: [0.12, 1.4, -0.56], ld: [0.3, 0.1, -0.9], lb: [0, 1, 0] },
	gesto: { hp: [0.06, -0.08, 0], hr: [-44, 14, 0], c: [-2, 16, 0], k: [-40, 2, 12], rn: [0.06, 1.66, 0.66], rd: [-0.4, 0.8, 0.2], ln: [0.22, 1.7, -0.36], ld: [0.4, 0.9, -0.2], lb: [-0.8, 0.4, 0] },
	vence: { hr: [-64, 0, 0], k: [-54, 0, 16], rn: [-0.4, 1.4, 0.44], rd: [0, 1, 0], ln: [0.46, 1.4, -0.2], ld: [1, 0, -0.3], lb: [0, 1, 0] }
};
/** Legs as short as these don't bend. */
const baixo = (hr, c, k, mais) => ({ duro: 1, hp: [0, 0, 0], hr, c, k, ...mais });
const BAIXO = { pronto: baixo([-34, 0, 0], [0, 4, 0], [-34, 8, 0]), arma: baixo([-44, -6, 4], [0, -18, 4], [-44, -26, 4]), golpe: baixo([-42, 40, 0], [0, 6, 0], [-46, 36, 0], { voa: 0.1, rn: [-0.4, 0.9, 0.6], ln: [-0.2, 0.96, -0.36] }), fim: baixo([-26, 4, 0], [0, 14, 0], [-26, 24, 0]), defende: baixo([-36, 0, 0], [0, 10, 0], [-36, 22, 0]), gesto: baixo([-40, 0, 0], [0, -8, 0], [-40, -14, 0]), apanha: baixo([-40, -10, 8], [0, -14, 8], [-40, -20, 18]), vence: baixo([-44, 0, 0], [0, -2, 0], [-44, -4, -6]), cai: { duro: 1 } };
/** The same for a ball of snow, that throws its arms and its belly. */
const REDONDO = {
	pronto: baixo([-38, 2, 0], [0, 4, 0], [-36, 4, -4], { rn: [-0.06, 0.92, 0.72], ln: [0.42, 1.02, 0.02] }), arma: baixo([-46, -10, 5], [0, -10, 4], [-40, -8, 6], { rn: [-0.3, 1.66, 0.62], ln: [0.32, 1.7, -0.3] }), golpe: baixo([-34, 8, 0], [0, 26, 0], [-34, 48, 0], { deita: -66, salta: 0.1, rn: [0.42, 0.86, 0.46], ln: [0.46, 0.9, 0.0] }), fim: baixo([-30, 8, 0], [0, 12, 0], [-30, 10, 0], { rn: [0.5, 0.8, 0.5], ln: [0.54, 0.86, 0.0] }),
	defende: baixo([-36, 2, 0], [0, 10, 0], [-36, 10, 4], { rn: [0.4, 1.2, 0.46], ln: [0.5, 1.26, 0.1] }), gesto: baixo([-40, -4, 0], [0, -6, 0], [-38, -8, 0], { rn: [-0.3, 1.6, 0.7], ln: [0.36, 1.64, -0.3] }), apanha: baixo([-44, -14, 10], [0, -10, 8], [-44, -14, 14], { rn: [-0.4, 1.1, 0.66], ln: [0.3, 1.4, -0.1] }), vence: baixo([-46, 0, 0], [0, -2, 0], [-46, -4, 8], { rn: [-0.1, 0.9, 0.7], ln: [0.36, 1.0, -0.1] }), cai: { duro: 1 }
};
/** A ghost throws all of itself: its tail stays behind. barra: where the end of the tail goes; gira: how it turns. */
const BRUMA = {
	pronto: { hr: [-50, 6, 0], rn: [0.16, 0.98, 0.5], ed: dedos(0.7, -0.5, 0.2), rd: [0.2, 0.2, -0.95], maoD: 'garra', ln: [0.5, 1.06, 0.02], ld: [0.8, -0.5, 0], lb: [0.2, 0.2, 0.95], maoE: 'garra', barra: [-0.06, 0, 0], gira: [-10, 0] },
	arma: { hp: [-0.1, 0.06, 0], hr: [-54, -16, 4], c: [-8, -14, 3], rn: [-0.4, 1.72, 0.56], ed: dedos(-0.1, 0.95, 0.2), rd: [0.1, 0, -0.95], maoD: 'garra', ln: [0.36, 1.76, -0.26], ld: [0.3, 0.95, -0.1], lb: [0, 0, 1], maoE: 'garra', barra: [0.24, 0, 0], gira: [22, 0] },
	golpe: { hp: [0.24, 0.0, 0], hr: [-28, 20, -2], c: [4, 4, -1], k: [-30, -8, -4], rn: [0.98, 1.44, 0.34], ed: dedos(0.97, -0.12, 0), rd: [0, 0.2, -1], maoD: 'garra', ln: [0.94, 1.62, -0.12], ld: [0.98, 0.05, 0], lb: [0, 0.2, 1], maoE: 'garra', barra: [-0.5, 0.16, 0], gira: [-46, 0] },
	fim: { hp: [0.08, 0, 0], hr: [-40, 18, 0], barra: [-0.26, 0.06, 0], gira: [-26, 0] },
	defende: { hr: [-48, 2, 0], barra: [0.1, 0, 0], gira: [12, 0] },
	gesto: { hp: [0, 0.08, 0], hr: [-50, -8, 0], rn: [-0.3, 1.5, 0.7], ed: dedos(-0.3, 0.7, 0.6), rd: [0.5, 0, -0.8], maoD: 'aberta', ln: [0.56, 1.56, -0.2], ld: [0.7, 0.7, -0.1], lb: [-0.3, 0.1, 0.9], maoE: 'aberta', barra: [0.08, 0, 0], gira: [10, 0] },
	apanha: { hp: [-0.14, 0, 0], hr: [-50, -26, 10], barra: [0.34, 0.1, 0], gira: [40, 0] },
	vence: { hr: [-50, 0, 0], barra: [-0.04, 0, 0] }
};
/** The queen gives an order, and it is the ice that moves. */
const RAINHA = {
	pronto: { hp: [0, 0, 0], hr: [-54, 0, 0], c: [-6, -3, 0], k: [-42, -2, -2], rn: [-0.12, 0.98, 0.58], ed: dedos(0.7, -0.5, 0.5), rd: [0.3, 0.2, -0.9], maoD: 'ordem', ln: [0.3, 1.0, 0.1], ld: [0.4, -0.1, 0.85], lb: [0.3, 0.9, 0], maoE: 'calma' },
	arma: { hp: [-0.05, 0, 0], hr: [-66, -6, 3], c: [-10, -8, 3], k: [-46, -4, 4], rn: [-0.44, 1.8, 0.4], ed: dedos(0.05, 1, 0.1), rd: [0, 0, -1], maoD: 'aberta', brilha: 1, ln: [0.36, 0.96, -0.04], ld: [0.7, -0.6, -0.1], lb: [0, 0.5, -0.8], maoE: 'ordem' },
	golpe: { hp: [0.07, -0.05, 0], hr: [-34, 5, -2], c: [4, 6, -1], k: [-34, 4, -3], rn: [0.76, 1.12, 0.32], ed: dedos(0.97, -0.24, 0), rd: [0, 0.1, -1], maoD: 'ordem', brilha: 1, ln: [-0.18, 0.92, -0.36], ld: [-0.5, -0.8, -0.2], lb: [0.7, -0.4, 0], maoE: 'aberta' },
	fim: { hp: [0.03, -0.02, 0], hr: [-44, 2, -1], c: [0, 3, 0], k: [-38, 2, -2], rn: [0.42, 0.86, 0.5], ed: dedos(0.6, -0.75, 0.2), rd: [0.3, 0.1, -0.9], maoD: 'ordem', ln: [0.1, 0.94, -0.2], ld: [0.3, -0.9, -0.1], lb: [0.7, 0.3, 0], maoE: 'calma' },
	defende: { hp: [-0.04, -0.03, 0], hr: [-52, 0, 0], c: [-4, -2, 0], k: [-46, 4, 3], rn: [0.42, 1.36, 0.34], ed: dedos(0.12, 1, 0.05), rd: [0, 0, -1], maoD: 'palma', ln: [0.26, 1.1, 0.1], ld: [0.2, 0.6, 0.7], lb: [-0.7, 0.6, 0], maoE: 'calma' },
	gesto: { hp: [0, 0.01, 0], hr: [-54, -6, 0], c: [-6, -8, 0], k: [-44, -14, 0], rn: [-0.36, 1.62, 0.66], ed: dedos(-0.25, 0.9, 0.35), rd: [0.35, -0.1, -0.9], maoD: 'aberta', ln: [0.52, 1.7, -0.22], ld: [0.45, 0.88, -0.1], lb: [-0.2, 0.1, 0.95], maoE: 'aberta' },
	apanha: { maoD: 'garra', maoE: 'aberta' }, vence: { hr: [-56, -2, 0], c: [-4, -4, 0], k: [-50, -8, 2], rn: [-0.1, 1.0, 0.56], ed: dedos(0.5, -0.7, 0.4), rd: [0.5, 0.2, -0.8], maoD: 'ordem', ln: [0.3, 1.02, 0.1], ld: [0.4, -0.1, 0.85], lb: [0.3, 0.9, 0], maoE: 'calma' }, cai: { maoD: 'calma', maoE: 'calma' }
};
/** Without the mantle there is no queen left, only the storm: it is thrown from the hip, with both arms and the whole back. */
const TORMENTA = {
	pronto: { hp: [0, -0.1, 0], hr: [-50, 12, 0], c: [-6, 14, 0], k: [-44, 4, -3], rn: [-0.1, 0.92, 0.62], ed: dedos(0.75, -0.1, 0.4), rd: [0.1, 0.5, -0.8], maoD: 'garra', ln: [0.5, 1.02, -0.02], ld: [0.95, 0.1, -0.1], lb: [0, 0.5, 0.8], maoE: 'garra' },
	arma: { hp: [-0.12, -0.17, 0.02], hr: [-96, 2, 5], c: [-22, 8, 5], k: [-54, 6, 6], rn: [-0.6, 0.86, 0.46], ed: dedos(-0.6, -0.35, 0.6), rd: [0.1, 0.9, 0.3], maoD: 'garra', brilha: 1, ln: [-0.3, 0.98, 0.64], ld: [-0.6, -0.15, 0.75], lb: [0.1, 0.95, 0], maoE: 'garra', lf: [0.4, 0.12, -30], rf: [-0.4, -0.06, -80] },
	golpe: { hp: [0.18, -0.15, 0], hr: [-8, 18, -7], c: [18, 16, -5], k: [-14, 0, -9], rn: [0.72, 1.36, 0.22], ed: dedos(0.9, 0.42, 0.05), rd: [0, 0.4, -0.9], maoD: 'aberta', brilha: 1, ln: [0.6, 1.16, -0.3], ld: [0.95, 0.2, -0.2], lb: [0, 0.4, 0.9], maoE: 'aberta', lf: [0.52, 0.1, -12], rf: [-0.54, -0.06, -58], rh: 30 },
	fim: { hp: [0.08, -0.14, 0], hr: [-30, 18, -3], c: [8, 18, -2], k: [-32, 8, -4], rn: [0.36, 0.84, 0.5], ed: dedos(0.7, -0.5, 0.2), rd: [0.2, 0.3, -0.9], maoD: 'garra', ln: [0.42, 0.9, -0.24], ld: [0.7, -0.6, -0.1], lb: [0.2, 0.3, 0.9], maoE: 'garra' },
	defende: { hp: [-0.06, -0.18, 0], hr: [-56, 14, 0], c: [-6, 16, 0], k: [-52, 12, 4], rn: [0.3, 1.34, 0.34], ed: dedos(-0.1, 0.9, -0.4), rd: [-0.4, 0.3, -0.8], maoD: 'garra', ln: [0.34, 1.16, 0.02], ld: [0, 0.8, 0.55], lb: [-0.7, 0.4, 0.4], maoE: 'garra' },
	gesto: { hp: [0.02, -0.06, 0], hr: [-46, -10, 0], c: [-2, -20, 0], k: [-40, -34, 0], rn: [-0.5, 1.04, 0.62], ed: dedos(-0.5, -0.4, 0.7), rd: [0.6, 0.4, 0.5], maoD: 'aberta', ln: [0.34, 1.1, -0.44], ld: [0.4, -0.2, -0.85], lb: [0.6, 0.6, 0.2], maoE: 'aberta', lf: [0.28, -0.12, -20], rf: [-0.26, 0.16, -78] },
	apanha: { maoD: 'aberta', maoE: 'garra' }, vence: { hr: [-54, 2, 0], c: [-4, 2, 0], k: [-48, -6, 3], rn: [-0.12, 0.94, 0.56], ed: dedos(0.6, -0.4, 0.4), rd: [0.2, 0.4, -0.8], maoD: 'garra', ln: [0.42, 0.98, -0.02], ld: [0.8, -0.3, -0.1], lb: [0, 0.5, 0.8], maoE: 'garra' }, cai: { maoD: 'calma', maoE: 'calma' }
};
/** She doesn't strike: she asks, with one hand, and holds the other to the ice on her chest. */
const PEITO_E = { ln: [0.3, 1.14, 0.1], ld: [0.1, 0.5, 0.8], lb: [0.3, 0.8, -0.4], maoE: 'calma' };
const ALVORADA = {
	pronto: { hp: [0, -0.03, 0], hr: [-52, 6, 0], c: [-6, 8, 0], k: [-44, 16, -5], rn: [0.2, 0.98, 0.42], ed: dedos(0.5, 0.2, -0.7), rd: [0.1, 0.9, 0.3], maoD: 'calma', ...PEITO_E },
	arma: { hp: [-0.05, -0.04, 0], hr: [-58, 0, 2], c: [-8, 0, 2], k: [-46, 10, 4], rn: [-0.06, 1.3, 0.5], ed: dedos(0.7, 0.35, 0.35), rd: [-0.3, 0.2, 0.9], maoD: 'pede', brilha: 1, ...PEITO_E },
	golpe: { hp: [0.13, -0.1, 0], hr: [-36, 16, -3], c: [2, 14, -2], k: [-32, 8, -10], rn: [0.74, 1.24, 0.26], ed: dedos(0.95, 0.22, 0), rd: [0, 0.62, 0.72], maoD: 'pede', brilha: 1, ...PEITO_E, lf: [0.42, 0.06, -14], rf: [-0.4, -0.04, -62], rh: 20 },
	fim: { hp: [0.05, -0.06, 0], hr: [-44, 12, -1], c: [-2, 12, 0], k: [-38, 18, -8], rn: [0.46, 1.0, 0.42], ed: dedos(0.8, -0.4, 0.1), rd: [0, 0.5, 0.8], maoD: 'pede', ...PEITO_E },
	defende: { hp: [-0.05, -0.08, 0], hr: [-50, 8, 0], c: [-4, 10, 0], k: [-50, 14, 6], rn: [0.42, 1.32, 0.34], ed: dedos(0.15, 1, 0), rd: [0, 0, -1], maoD: 'palma', ...PEITO_E },
	gesto: { hp: [0.02, -0.02, 0], hr: [-50, 2, 0], c: [-4, 2, 0], k: [-42, 14, -4], rn: [0.42, 1.12, 0.46], ed: dedos(0.8, 0.4, -0.25), rd: [-0.15, 0.2, 0.95], maoD: 'pede', brilha: 1, ln: [0.5, 1.14, 0.04], ld: [0.75, 0.35, 0.35], lb: [-0.1, 0.2, -0.95], maoE: 'pede' },
	apanha: { maoD: 'aberta', ...PEITO_E, ln: [0.3, 1.2, 0.06] }, vence: { hr: [-54, 2, 0], c: [-4, 4, 0], k: [-50, 12, -4], rn: [0.2, 0.98, 0.42], ed: dedos(0.5, 0.2, -0.7), rd: [0.1, 0.9, 0.3], maoD: 'calma', ...PEITO_E }, cai: { maoD: 'pede', maoE: 'calma' }
};
/** The lady never hurries: a palm that pushes the sound away, and a finger to the lips. */
const MANGA = { ln: [0.16, 1.06, 0.26], ld: [-0.1, 0.05, 0.98], lb: [0.3, 0.9, 0], maoE: 'calma' };
const SILENCIO = {
	pronto: { hp: [0, 0, 0], hr: [-54, 0, 0], c: [-4, 0, 0], k: [-46, 8, 0], rn: [0.22, 1.0, 0.38], ed: dedos(0.4, 0.05, -0.85), rd: [0.1, 0.95, 0.1], maoD: 'calma', ...MANGA },
	arma: { hp: [-0.03, 0, 0], hr: [-60, -2, 2], c: [-6, -2, 2], k: [-46, 4, 3], rn: [-0.02, 1.38, 0.5], ed: dedos(0.05, 1, 0.1), rd: [0, 0, -1], maoD: 'palma', ...MANGA },
	golpe: { hp: [0.05, 0, 0], hr: [-36, 3, -1], c: [2, 4, 0], k: [-34, 8, -2], rn: [0.68, 1.3, 0.3], ed: dedos(0.3, 0.95, 0), rd: [0, 0, -1], maoD: 'palma', ...MANGA },
	fim: { hp: [0.02, 0, 0], hr: [-44, 2, 0], c: [0, 2, 0], k: [-40, 8, 0], rn: [0.46, 1.14, 0.42], ed: dedos(0.8, 0.3, 0), rd: [0, 0.2, -0.95], maoD: 'ordem', ...MANGA },
	defende: { hp: [-0.03, 0, 0], hr: [-50, 2, 0], c: [-2, 4, 0], k: [-50, 12, 4], rn: [0.4, 1.34, 0.36], ed: dedos(0.1, 1, 0), rd: [0, 0, -1], maoD: 'palma', ...MANGA },
	gesto: { hp: [0, 0, 0], hr: [-62, 0, 0], c: [-6, 0, 0], k: [-56, 6, -4], rn: [0.27, 1.38, 0.35], ed: dedos(-0.12, 0.98, -0.1), rd: [-0.75, 0.1, -0.6], maoD: 'aponta', ...MANGA },
	apanha: { maoD: 'aberta', maoE: 'aberta' }, vence: { hr: [-62, 0, 0], c: [-6, 0, 0], k: [-58, 2, 4], rn: [0.27, 1.38, 0.35], ed: dedos(-0.12, 0.98, -0.1), rd: [-0.75, 0.1, -0.6], maoD: 'aponta', ...MANGA }, cai: { maoD: 'calma', maoE: 'calma' }
};
/** Wings are said from the chest: thrown back, up, twisted. */
const asa = (atras, sobe) => ({ AsaE: [atras, 0, sobe], AsaD: [-atras, 0, -sobe] });
const ASAS = {
	pronto: { hp: [0, -0.14, 0], hr: [-68, 10, 0], c: [-8, 14, 0], k: [-46, 2, -3], rn: [-0.02, 1.0, 0.6], ed: dedos(0.8, 0.1, 0.3), rd: [0.1, 0.5, -0.8], maoD: [1, 1, 0], ln: [0.5, 1.12, 0.02], ld: [0.9, 0.3, 0], lb: [0, 0.4, 0.9], maoE: [1, 1, 0], ossos: asa(-16, 4) },
	arma: { hr: [-78, -4, 4], c: [-10, -4, 4], k: [-50, 2, 6], rn: [-0.44, 1.56, 0.46], ed: dedos(-0.1, 0.9, 0.3), rd: [-0.2, 0.2, -0.9], maoD: [1, 1, 0], ln: [0.46, 1.24, 0.04], ld: [0.9, 0.4, 0], lb: [0, 0.4, 0.9], maoE: [1, 1, 0], ossos: asa(-14, 26) },
	golpe: { hr: [-30, 18, -4], c: [8, 18, -2], k: [-28, 0, -6], rn: [0.76, 1.12, 0.22], ed: dedos(0.95, 0.2, 0), rd: [0, 0.3, -0.95], maoD: [1, 1, 0], ln: [0.42, 1.36, -0.16], ld: [0.8, 0.6, 0], lb: [0, 0.4, 0.9], maoE: [1, 1, 0], ossos: asa(34, -8) },
	fim: { hr: [-48, 14, -2], rn: [0.44, 0.76, 0.42], ed: dedos(0.7, -0.5, 0), rd: [0.2, 0.3, -0.9], maoD: [1, 1, 0], ln: [0.4, 1.0, 0], ld: [0.9, 0, 0], lb: [0, 0.4, 0.9], maoE: [1, 1, 0], ossos: asa(16, 0) },
	defende: { hr: [-60, 14, 0], rn: [0.3, 1.3, 0.34], ed: dedos(0, 0.95, -0.3), rd: [-0.3, 0.2, -0.9], maoD: [1, 1, 0], maoE: [1, 1, 0], ossos: asa(-46, 0) },
	gesto: { hr: [-70, -6, 0], k: [-50, -14, 0], rn: [-0.34, 1.6, 0.6], ed: dedos(-0.2, 0.9, 0.4), rd: [0.3, 0, -0.9], maoD: [1, 1, 0], ln: [0.44, 1.68, -0.2], ld: [0.4, 0.9, -0.1], lb: [-0.2, 0.1, 0.9], maoE: [1, 1, 0], ossos: asa(-14, 30) },
	apanha: { maoD: [1, 1, 0], maoE: [1, 1, 0], ossos: asa(24, 10) }, vence: { hr: [-66, 0, 0], k: [-54, -6, 3], maoD: [0.6, 0.6, 0], maoE: [0.6, 0.6, 0], ossos: asa(-10, 18) }, cai: { maoD: [0.7, 0.7, 0], maoE: [0.7, 0.7, 0], ossos: asa(0, 34) },
	voo: { face: 2, voa: 0.5, hp: [0, 0, 0], hr: [-62, 20, 0], c: [-6, 18, 0], k: [-46, 4, 0], rn: [0.5, 1.2, 0.42], ed: dedos(0.7, -0.5, 0), rd: [0, 0.2, -0.95], maoD: [1, 1, 0], ln: [0.52, 1.24, -0.1], ld: [0.8, -0.5, 0], lb: [0, 0.2, 0.95], maoE: [1, 1, 0], lf: [-0.2, -0.06, -20], rf: [-0.36, 0.1, -40], lu: 0.24, ru: 0.3, lh: 50, rh: 60, ossos: asa(-24, 34) }
};
/** The brute draws the lance back over its shoulder, and goes after it with all its weight. */
const ARREMESSO = {
	arma: { hp: [-0.14, -0.1, 0.02], hr: [-84, -8, 6], c: [-10, -12, 6], k: [-52, 0, 8], rn: [-0.5, 1.6, 0.42], rd: [0.97, 0.2, 0.06], rs: 0.95, ls: undefined, ln: [0.62, 1.36, -0.02], ld: [0.95, 0.25, 0], lb: [0, 0.9, 0.2] },
	golpe: { hp: [0.3, -0.3, 0], hr: [-26, 30, -5], c: [8, 28, -3], k: [-26, 4, -7], rn: [0.32, 0.98, 0.3], rd: [0.99, -0.1, 0.02], rs: 1.36, ls: 0.3, ld: [0.4, -0.1, 0.9], lf: [0.68, 0.1, -12], rf: [-0.74, -0.08, -58], rh: 36 }
};
/** An empty habit that swings its staff from above, bell and all. */
const BORDOADA = {
	arma: { hp: [-0.08, -0.03, 0], hr: [-70, -8, 5], c: [-10, -10, 5], k: [-50, 0, 7], rn: [-0.3, 1.66, 0.42], rd: [-0.55, 0.83, 0.04], rs: 0.98, ls: -0.32, ld: [0.4, 0.4, 0.75] },
	golpe: { hp: [0.18, -0.08, 0], hr: [-32, 16, -4], c: [6, 26, -3], k: [-32, 16, -6], rn: [0.56, 1.04, 0.34], rd: [0.9, -0.43, 0.04], rs: 1.04, ls: -0.28, ld: [0.5, -0.4, 0.75] },
	fim: { hp: [0.08, -0.06, 0], hr: [-42, 12, -2], c: [0, 20, 0], k: [-38, 14, 2], rn: [0.36, 0.84, 0.42], rd: [0.72, -0.69, 0.06], rs: 1.0, ls: -0.26, ld: [0.4, -0.5, 0.75] }
};
/** A hat that has seen too many harvests: tall, bent, its brim fallen and eaten away. In heights of the body. */
function chapeuVelho(v) {
	const r = Math.hypot(v.x, v.z);
	const a = Math.atan2(v.z, v.x);
	if (v.y > 0.905 && r < 0.125) {
		const h = (v.y - 0.905) / 0.09;
		const fino = 1 - 0.6 * Math.min(1, h);
		v.x = v.x * fino - 0.085 * h * h;
		v.z = v.z * fino + 0.03 * h * h;
		v.y = 0.905 + h * 0.235 - 0.05 * h * h * h;
	} else if (r > 0.105 && v.y > 0.77) {
		const longe = r - 0.105;
		const roido = 0.84 + 0.15 * Math.sin(a * 3 + 0.9) + 0.09 * Math.sin(a * 7 + 2);
		const k = (0.105 + longe * roido) / r;
		v.x *= k;
		v.z *= k;
		// It falls at the sides and behind; in front it is only bent, and lets the eyes be seen.
		const frente = Math.max(0, Math.cos(a));
		v.y += longe * 0.22 * frente - (longe * (0.36 + 0.26 * Math.sin(a * 2 + 2.2)) + longe * longe * 1.4) * (1 - frente);
	}
}
/** Under the ferryman's hat there is nobody: what was a face is a hollow. */
function semRosto(v) {
	if (v.x > 0.056 && v.y > 0.768 && v.y < 0.888 && Math.abs(v.z) < 0.063) v.x = 0.056 - (0.063 - Math.abs(v.z)) * 0.5;
}
/** On guard, the giant leans on the scythe, planted beside him. */
const CEIFA = {
	pronto: { hp: [0, -0.05, 0], hr: [-56, 4, 0], c: [-6, 6, 0], k: [-44, 12, -4], rn: [-0.38, 1.2, 0.56], rd: [0.05, 0.99, 0.03], planta: 1, ls: undefined, ln: [0.36, 0.96, 0.02], ld: [0.8, -0.4, 0.2], lb: [0.1, 0.8, 0.4] },
	arma: { hp: [-0.12, -0.08, 0.02], hr: [-78, -4, 6], c: [-10, -8, 6], k: [-50, 6, 8], rn: [-0.56, 1.44, 0.44], rd: [-0.55, 0.83, 0.05], ls: undefined, ln: [0.4, 1.24, 0.04], ld: [0.9, 0.3, 0], lb: [0, 0.9, 0.3] },
	golpe: { hp: [0.18, -0.24, 0], hr: [-24, 20, -6], c: [12, 24, -4], k: [-28, 4, -8], rn: [0.6, 0.9, 0.36], rd: [0.99, -0.06, 0.06] }
};
/** And the ferryman on his oar; he strikes with it as with an axe. */
const REMO = {
	pronto: { hp: [0, -0.03, 0], hr: [-56, 2, 0], c: [-6, 3, 0], k: [-46, 10, -3], rn: [-0.34, 1.16, 0.56], rd: [0.02, 1, 0.02], planta: 1, ls: undefined, ln: [0.3, 0.98, 0.08], ld: [0.6, -0.4, 0.5], lb: [0.2, 0.8, 0.2] },
	arma: { hp: [-0.1, -0.1, 0.02], hr: [-74, -4, 5], c: [-12, -6, 5], k: [-52, 4, 8], rn: [-0.44, 1.5, 0.4], rd: [-0.5, 0.86, 0.02], rs: 1.0, ls: -0.34, ld: [0.4, 0.4, 0.75] },
	golpe: { hp: [0.17, -0.2, 0], hr: [-30, 20, -5], c: [8, 22, -3], k: [-32, 4, -7], rn: [0.44, 1.0, 0.34], rd: [0.95, -0.3, 0.04], rs: 1.06, ls: -0.3, ld: [0.5, -0.4, 0.75], lf: [0.52, 0.1, -12], rf: [-0.56, -0.08, -58], rh: 30 },
	fim: { hp: [0.06, -0.16, 0], hr: [-42, 16, -2], c: [2, 18, 0], rn: [0.2, 0.8, 0.44], rd: [0.8, -0.58, 0.1], rs: 1.0, ls: -0.28, ld: [0.4, -0.5, 0.75] }
};
/** nome: as the game says it · alto: from the ground to the top, in meters (a hero is about 1.5) · onde: the bone of its chest, where blows
 *  land and lights shine · fonte: the bone its breath or its magic comes from · gente or bicho: how it is made · arma, escudo: what it holds
 *  when nobody says otherwise. A weapon of the game (ARMAS, ESCUDOS) is one that can be taken from it. */
export const CRIATURAS = {
	// Campos de Trigal
	espantalho_torto: { nome: 'Espantalho Torto', alto: 1.66, gente: gente(1.66, { roupa: {}, muda: CRUZ }), arma: 'punhos' },
	corvo_do_restolho: { nome: 'Corvo-do-Restolho', alto: 0.72, bicho: { forma: 'corvo' } },
	raposa_gatuna: { nome: 'Raposa Gatuna', alto: 0.86, bicho: { forma: 'raposa', cresce: { Cabeca1: 1.12 } } },
	javali_ruivo: { nome: 'Javali Ruivo', alto: 1.06, bicho: { forma: 'javali' } },
	salteador: { nome: 'Salteador', alto: 1.52, gente: gente(1.52, { roupa: {} }), arma: 'machadinha_de_lenha' },
	ceifador_de_palha: { nome: 'O Ceifador de Palha', alto: 2.6, gente: gente(2.6, { roupa: {}, molda: chapeuVelho, muda: CEIFA }), arma: 'foice' },
	// Bosque de Cobre
	lobo_de_cobre: { nome: 'Lobo-de-Cobre', alto: 1.22, bicho: { forma: 'lobo' } },
	urso_sonolento: { nome: 'Urso Sonolento', alto: 1.42, bicho: { forma: 'urso' } },
	cogumelo_andante: { nome: 'Cogumelo Andante', alto: 1.18, gente: gente(1.18, { roupa: {}, pes: 0.36, muda: BAIXO }), arma: 'punhos' },
	tecela_de_folhas: { nome: 'Tecelã-de-Folhas', alto: 1.1, bicho: { forma: 'tecela' } },
	carvoeiro_renegado: { nome: 'Carvoeiro Renegado', alto: 1.62, gente: gente(1.62, { roupa: {} }), arma: 'ticao_da_carvoaria' },
	lobo_claro: { nome: 'Lobo de Pelo Claro', alto: 1.3, bicho: { forma: 'lobo', arquivo: 'lobo_de_cobre', pele: 'lobo_claro' } },
	velha_galhada: { nome: 'A Velha Galhada', alto: 2.75, bicho: { forma: 'cervo', cresce: { Cabeca1: 1.18 } } },
	// Charneca das Brumas
	eco_da_bruma: { nome: 'Eco da Bruma', alto: 1.6, gente: gente(1.6, { maos_: { unhas: true, longos: 1.25 }, roupa: { pronta: true }, tunica: true, flutua: 0.14, muda: BRUMA }), arma: 'gestos' },
	sapo_boi: { nome: 'Sapo-Boi do Charco', alto: 0.82, bicho: { forma: 'sapo' } },
	grande_sapo: { nome: 'O Grande Sapo Lendário', alto: 1.8, bicho: { forma: 'sapao' } },
	fogo_fatuo: { nome: 'Fogo-Fátuo', alto: 0.85, faz: fogoFatuo },
	cavaleiro_afogado: { nome: 'Cavaleiro Afogado', alto: 1.74, gente: gente(1.74, { roupa: {} }), arma: 'espada_longa_da_guarda', escudo: 'broquel_de_tabua', tinge: { arma: '#b98a68', escudo: '#93a876' } },
	garca_cinzenta: { nome: 'Garça Cinzenta', alto: 1.5, bicho: { forma: 'garca' } },
	barqueiro: { nome: 'O Barqueiro', alto: 2.35, gente: gente(2.35, { roupa: {}, molda: semRosto, muda: REMO }), arma: 'remo' },
	// Serra da Alvorada
	gelido: { nome: 'Gélido', alto: 2.0, gente: gente(2.0, { roupa: {}, muda: ARREMESSO, armas: 1.08 }), arma: 'lanca_de_gelo' },
	lince_das_neves: { nome: 'Lince-das-Neves', alto: 1.04, bicho: { forma: 'lince' } },
	rola_neve: { nome: 'Rola-Neve', alto: 1.72, gente: gente(1.72, { roupa: {}, muda: REDONDO }), arma: 'punhos' },
	gargula_de_gelo: { nome: 'Gárgula de Gelo', alto: 1.9, gente: gente(1.9, { roupa: {}, cresce: { AsaE: 1.42, AsaD: 1.42 }, muda: ASAS, mais: ['voo'] }), arma: 'punhos' },
	monge_oco: { nome: 'Monge Oco', alto: 1.74, gente: gente(1.74, { roupa: { pronta: true }, tunica: true, muda: BORDOADA }), arma: 'bordao_de_peregrino' },
	// What waits at the tower
	nuno: { nome: 'Nuno', alto: 1.64, gente: gente(1.64, { roupa: {} }), arma: 'arco_de_nuno', gelo: { forca: 0.62, resto: 0.3 } },
	invernia: { nome: 'A Invernia', alto: 2.5, gente: gente(2.5, { maos_: {}, muda: RAINHA, roupa: { pronta: true }, tunica: true }), arma: 'ordem' },
	invernia_tormenta: { nome: 'A Invernia', alto: 2.3, gente: gente(2.3, { maos_: { unhas: true }, muda: TORMENTA, roupa: { saia: 0.052, manga: 2.4, braco: 2.4 } }), arma: 'ordem' },
	alvorada: { nome: 'Alvorada', alto: 1.62, gente: gente(1.62, { maos_: {}, muda: ALVORADA, roupa: { saia: 0.052, manga: 1.8, braco: 1.6 } }), arma: 'amanhecer' },
	coracao_da_invernia: { nome: 'O Coração da Invernia', alto: 1.5, faz: coracao },
	// The omens
	uivante: { nome: 'O Uivante', alto: 1.62, bicho: { forma: 'uivante', cresce: { Cabeca1: 1.12 } } },
	ceifeira_de_geada: { nome: 'A Ceifeira de Geada', alto: 1.95, gente: gente(1.95, { roupa: { pronta: true }, tunica: true }), arma: 'foicinha' },
	coruja_palida: { nome: 'A Coruja Pálida', alto: 1.75, bicho: { forma: 'coruja' } },
	lobo_magro: { nome: 'O Lobo Magro', alto: 1.42, bicho: { forma: 'lobo', arquivo: 'lobo_de_cobre', pele: 'lobo_magro', magro: 0.5 } },
	dama_do_silencio: { nome: 'A Dama do Silêncio', alto: 1.92, gente: gente(1.92, { maos_: {}, roupa: { pronta: true }, tunica: true, muda: SILENCIO }), arma: 'gestos' }
};
const PEITO = { gente: 'Spine2', Fera: 'Coluna2', Ave: 'Tronco', Sapo: 'Tronco', Aranha: 'Raiz' };

/** Rust, moss or frost over what is held. */
function tinge(o, cor) {
	o?.traverse((m) => m.isMesh && m.material.color.set(cor));
}
/** What is left of a broken weapon: what the fist holds, and little more. A shield is gone. */
function quebra(o, sim, escudo) {
	if (!o) return;
	if (escudo) return void (o.visible = !sim);
	const caixa = new THREE.Box3();
	for (const m of o.children) {
		caixa.makeEmpty();
		m.traverse((x) => x.geometry && (x.geometry.computeBoundingBox(), caixa.union(x.geometry.boundingBox.clone().applyMatrix4(x === m ? x.matrix : new THREE.Matrix4().multiplyMatrices(m.matrix, x.matrix)))));
		m.visible = !sim || caixa.max.y < 0.26 || caixa.min.y < -0.3;
	}
}
/** A person made for a hero's side shows the other one: whoever fights against them is their mirror. */
function espelho(b) {
	const root = new THREE.Group();
	const vidro = new THREE.Group();
	vidro.scale.z = -1;
	root.add(vidro.add(b.root));
	const quebrados = {};
	return {
		...b,
		root,
		get poses() { return b.poses; },
		poe(P) {
			b.root.removeFromParent(); // a mirrored parent would confuse whoever measures inside
			b.poe(P);
			for (const o of b.pendurados ?? []) o.quaternion.copy(o.parent.getWorldQuaternion(Q()).invert().multiply(b.root.getWorldQuaternion(Q()))); // what hangs, hangs
			vidro.add(b.root);
			root.updateMatrixWorld(true);
		},
		arma(...a) {
			b.root.removeFromParent();
			b.arma(...a);
			vidro.add(b.root);
		},
		/** qual: arma or escudo · sim: it broke, or it is whole again */
		quebra(qual, sim = true) { quebra(b.itens[qual], (quebrados[qual] = sim), qual === 'escudo'); }
	};
}
/** Ties something to a bone, said from the body at rest: where, and hanging as it was made. */
function prende(b, osso, o, [x, y, z], giro) {
	b.poe(b.poses.pronto);
	b.corpo.rested();
	b.root.updateMatrixWorld(true);
	const B = b.bones[osso];
	B.add(o);
	o.quaternion.copy(B.getWorldQuaternion(Q()).invert());
	if (giro) o.quaternion.multiply(giro);
	o.scale.setScalar(1 / B.getWorldScale(V()).x);
	o.position.copy(B.worldToLocal(b.root.localToWorld(V(x, y, z))));
}
const ENFEITES = {
	barqueiro: (b) => {
		const l = lampiao();
		prende(b, 'Hips', l, [0.115 * b.alto, 0.47 * b.alto, 0.1 * b.alto]);
		l.scale.multiplyScalar(1.6);
		// Two small lights, far back in the shadow.
		for (const z of [-1, 1]) prende(b, 'Head', brasa(0.0075 * b.alto, 0.034 * b.alto, '#ffb45a'), [0.05 * b.alto, 0.846 * b.alto, z * 0.029 * b.alto]);
		b.pendurados = [l];
	},
	ceifador_de_palha: (b) => {
		// Straw that comes out of the broken top of the hat.
		for (const [x, y, z, a, c, l] of [[-0.085, 1.075, 0.03, 0.9, 0.2, 0.09], [-0.09, 1.08, 0.022, 1.5, -0.3, 0.07], [-0.075, 1.085, 0.03, 0.3, 0.4, 0.08], [-0.03, 1.0, 0.05, -0.5, 0.8, 0.06]]) prende(b, 'Head', galho([V(0, 0), V(0, l * 0.5 * b.alto), V(0.01 * b.alto, l * b.alto)], (k) => 0.009 * b.alto * (1 - k * 0.9), '#c9a75c', 4), [x * b.alto, y * b.alto, z * b.alto], Q().setFromEuler(new THREE.Euler(c, 0, a)));
	},
	monge_oco: (b) => {
		const s = sinoRachado();
		s.position.set(-0.05, 0.8, 0);
		if (b.itens.arma?.name !== 'bordao_de_peregrino') return;
		b.itens.arma.add(s, galho([V(0, 0.78), V(-0.03, 0.82), V(-0.05, 0.8)], () => 0.007, '#7a5638', 5));
		b.pendurados = [s];
	}
};
/** Covers a person, and what they hold, with ice. */
function cobre(b, como = {}) {
	gela(b.skin.material, { repouso: b.repouso, pescoco: como.rosto ? 1e6 : b.corpo.at.Neck.y + 0.01 * b.alto, ...como });
	b.pendurados = [...(b.pendurados ?? []), ...crosta(b, { quantos: como.forca ?? 1 })];
	for (const o of Object.values(b.itens)) o?.traverse((m) => m.isMesh && gela(m.material, { forca: (como.forca ?? 1) * 0.6, resto: 0.3 }));
}
/** One of those who climbed before, kept standing by the ice: any person in any outfit, still holding what they had.
 *  arma, escudo: ids of the game. The rest is as in criatura. */
export async function congelado(quem, traje, { arma, escudo, ...como } = {}) {
	const b = await pessoa(quem, traje);
	b.arma(arma ?? 'espada_de_feira', escudo);
	cobre(b, como);
	for (const P of Object.values(b.poses)) P.cara = P.nome === 'golpe' || P.nome === 'gesto' ? 'grito' : P.nome === 'apanha' || P.nome === 'cai' ? 'dor' : 'firme'; // nobody smiles in there
	b.poe(b.poses.pronto);
	const e = espelho(b);
	return { ...e, get poses() { return e.poses; }, quem: 'congelado', nome: 'Guerreiro congelado', onde: b.bones.Spine2 };
}
/** A creature ready to fight. arma, escudo: ids of the game, for whoever carries something that can be taken. */
export async function criatura(id, { arma, escudo } = {}) {
	const c = CRIATURAS[id];
	let b;
	if (c.faz) b = c.faz(c.alto);
	else if (c.bicho) b = await bicho(id, { alto: c.alto, ...c.bicho });
	else {
		b = await pessoa(id, 'unico', { nu: true, me: { ...c.gente, nome: c.nome, trajes: { unico: { arquivo: id, ...c.gente.roupa } }, arma: arma ?? c.arma, escudo: escudo ?? (arma ? undefined : c.escudo) } });
		if (c.tinge) for (const [k, cor] of Object.entries(c.tinge)) tinge(b.itens[k], cor);
		ENFEITES[id]?.(b);
		if (c.gelo) cobre(b, c.gelo);
		b.poe(b.poses.pronto);
		b = espelho(b);
	}
	return { ...b, get poses() { return b.poses; }, quem: id, nome: c.nome, onde: b.bones?.[c.onde ?? (c.gente ? PEITO.gente : PEITO[b.corpo?.constructor.name])] ?? b.root };
}
export { mix };
