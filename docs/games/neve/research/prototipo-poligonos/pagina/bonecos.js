// The people of the new look: one skeleton and one set of measures for each, any of their outfits, and any weapon in their hands.
// An outfit is a whole model, from the neck to the boots, so nothing on it is ever laid over something else.
import * as THREE from 'three';
import { GLTFLoader } from 'three/addons/loaders/GLTFLoader.js';
import { Corpo } from './corpo.js';
import { CAIDO, CHAVES, CAJADO, PESADA, LANCA, ARCO, BESTA, TOQUE, LIVRO, ALAUDE, PUNHOS, GESTOS } from './chaves.js';
import * as arsenal from './armas.js';
import { TRAJES } from './elenco.js';
import * as cabecas from './elmos.js';
import { mao, GESTO } from './maos.js';

const V = (x = 0, y = 0, z = 0) => new THREE.Vector3(x, y, z);
const Q = () => new THREE.Quaternion();
export const NOMES = ['pronto', 'arma', 'golpe', 'fim', 'defende', 'gesto', 'apanha', 'vence'];

/** What has a big head can't rest behind the neck. */
const OMBRO = { arma: { rn: [-0.5, 1.56, 0.16], rd: [0.42, 0.9, 0.08] }, vence: { rn: [-0.36, 1.16, 0.3], rd: [-0.36, 0.93, 0.06] } };
const AO_LADO = { arma: { rn: [-0.5, 1.56, 0.16], rd: [0.6, 0.79, 0.08] }, vence: OMBRO.vence }; // nor what is curved or short, that would be lost behind the head
const A = arsenal;
const uma = (nome, faz, alcance, mais) => ({ nome, faz, chaves: CHAVES, alcance, ...mais });
const pesada = (nome, faz, alcance, mais) => ({ nome, faz, chaves: PESADA, duas: true, vira: 'chapa', alcance, ...mais });
const vara = (nome, faz, mais) => ({ nome, faz, chaves: CAJADO, duas: true, vira: 'garfo', corre: true, tiro: 'arcano', ...mais });
const arco = (nome, como, mais) => ({ nome, faz: () => A.arco(como), chaves: ARCO, duas: true, esquerda: true, tiro: 'flecha', ...mais });
const sino = (nome, faz, mais) => ({ nome, faz, chaves: TOQUE, duas: true, tiro: 'devocao', ...mais });
const livro = (nome, como, mais) => ({ nome, faz: () => A.livro(como), chaves: LIVRO, duas: true, esquerda: true, livro: true, tiro: 'arcano', ...mais });
/** Every weapon of the game, by the id it has there; novo: the plan asks for it and the game doesn't have it yet.
 *  faz: builds it · chaves: its poses · muda: what it says otherwise in one of them · duas: no shield goes with it · esquerda: held in the
 *  left fist · vira: what of it looks at whoever watches: its flat side, its fork, or its top · corre: it slides in the fists ·
 *  tiro: what it shoots · alcance: or how far from its target it strikes, in meters · par: what goes in the other hand ·
 *  boa: how good it is, from 0 (common) to 3 (a relic). */
export const ARMAS = {
	espada_de_feira: uma('Espada de Feira', A.espada, 1.12, { muda: AO_LADO }),
	alfanje_gasto: uma('Alfanje Gasto', A.alfanje, 1.15, { muda: AO_LADO }),
	malho_de_ferrador: uma('Malho de Ferrador', A.malho, 1.05, { muda: OMBRO }),
	espada_longa_da_guarda: uma('Espada Longa da Guarda', A.espadaLonga, 1.3, { boa: 1 }),
	machado_dentado: uma('Machado Dentado', A.machado, 1.05, { boa: 1, muda: OMBRO }),
	montante: pesada('Montante de Ferro', A.espadao, 1.4, { boa: 1, novo: true }),
	machado_de_guerra: pesada('Machado de Guerra', A.machadao, 1.25, { boa: 2, novo: true }),
	montante_do_passo: pesada('Montante do Passo', () => A.espadao({ gelo: true }), 1.45, { boa: 2 }),
	ticao_de_baltazar: uma('Tição de Baltazar', A.ticao, 1.1, { boa: 3, muda: OMBRO }),
	arco_de_teixo: arco('Arco de Teixo', { cor: '#8c4a30' }),
	funda_de_pastor: { nome: 'Funda de Pastor', faz: A.funda, chaves: TOQUE, duas: true, tiro: 'pedra' },
	par_de_adagas: uma('Par de Adagas', A.adaga, 0.95, { duas: true, par: 'adaga', muda: AO_LADO }),
	lanca_de_caca: { nome: 'Lança de Caça', faz: A.lanca, chaves: LANCA, duas: true, vira: 'chapa', corre: true, alcance: 1.75, boa: 1 },
	arco_composto: arco('Arco Composto', { cor: '#4a342b', pontas: '#eadfc4', volta: 0.055, faixas: [0.17, 0.3] }, { boa: 1 }),
	besta_de_manivela: { nome: 'Besta de Manivela', faz: A.besta, chaves: BESTA, duas: true, vira: 'topo', tiro: 'flecha', boa: 2 },
	arco_de_nuno: arco('Arco de Nuno', { cor: '#c2a578', pontas: '#d9c8a0', volta: 0.03, fita: '#6f9cb5' }, { boa: 3 }),
	cartilha_de_feiticos: livro('Cartilha de Feitiços', { capa: '#4f7d94' }),
	varinha_de_aveleira: { nome: 'Varinha de Aveleira', faz: A.varinha, chaves: CHAVES, muda: AO_LADO, tiro: 'arcano' },
	cajado_nodoso: vara('Cajado Nodoso', A.cajadoNodoso),
	cajado_de_vidro: vara('Cajado de Vidro-da-Serra', A.cajadoVidro, { boa: 1 }),
	grimorio_do_moleiro: livro('Grimório do Moleiro', { capa: '#cdbb96', fecho: '#a5762f' }, { boa: 1 }),
	cajado_de_ambar: vara('Cajado de Âmbar', A.cajado, { boa: 2 }),
	cajado_de_gelo: vara('Cajado de Gelo', A.cajadoGelo, { boa: 2, novo: true }),
	cajado_de_hilda: vara('Cajado de Hilda', A.cajadoHilda, { boa: 3 }),
	sineta_de_capela: sino('Sineta de Capela', A.sineta),
	bordao_de_peregrino: vara('Bordão de Peregrino', A.bordao, { tiro: undefined, alcance: 1.35 }),
	turibulo: sino('Turíbulo', A.turibulo, { pende: { golpe: [0.9, -0.42, 0.05], arma: [-0.3, -0.9, 0.32], vence: [-0.12, -0.97, 0.22], fim: [0.6, -0.8, 0.05], apanha: [-0.4, -0.9, 0.05] } }),
	sino_de_bronze: sino('Sino de Bronze', A.sinoDeBronze, { boa: 1 }),
	cetro_da_romaria: uma('Cetro da Romaria', A.cetro, 1.1, { boa: 1, muda: OMBRO }),
	alaude: { nome: 'Alaúde de Estrada', faz: A.alaude, chaves: ALAUDE, duas: true, vira: 'chapa', atras: 0.05, tiro: 'devocao', boa: 1, novo: true },
	carrilhao_de_viagem: sino('Carrilhão de Viagem', A.carrilhao, { boa: 2 }),
	sineta_de_tobias: sino('Sineta de Tobias', () => A.sineta({ cor: '#c3ccd2', pau: '#6b3f2a', fio: true }), { boa: 3 }),
	machado_de_alda: uma('Machado da Alda', A.machadoDaAlda, 1.08, { boa: 3, muda: OMBRO, novo: true }),
	marreta_do_marreta_preta: pesada('Marreta do Marreta Preta', A.marreta, 1.3, { boa: 3, novo: true }),
	lanca_da_promessa: { nome: 'Lança da Promessa', faz: A.lancaDaPromessa, chaves: LANCA, duas: true, vira: 'chapa', corre: true, alcance: 1.75, boa: 3, novo: true },
	besta_da_vigia: { nome: 'Besta da Vigia', faz: A.bestaDaVigia, chaves: BESTA, duas: true, vira: 'topo', tiro: 'flecha', boa: 3, novo: true },
	machadinha_de_lenha: uma('Machadinha de Lenha', A.machadinhaDeLenha, 0.98, { muda: AO_LADO, novo: true }),
	lanca_de_colheita: { nome: 'Lança de Colheita', faz: A.lancaDeColheita, chaves: LANCA, duas: true, vira: 'chapa', corre: true, alcance: 1.75, novo: true },
	lanca_do_passo: { nome: 'Lança do Passo', faz: A.lancaDoPasso, chaves: LANCA, duas: true, vira: 'chapa', corre: true, alcance: 1.8, boa: 2, novo: true },
	besta_de_mateiro: { nome: 'Besta de Mateiro', faz: A.bestaDeMateiro, chaves: BESTA, duas: true, vira: 'topo', tiro: 'flecha', novo: true },
	alaude_de_festa: { nome: 'Alaúde de Festa', faz: () => A.alaude({ bojo: '#3f6f7d', mesa: '#ecd9ac', braco: '#4a2f3a', festa: true }), chaves: ALAUDE, duas: true, vira: 'chapa', atras: 0.05, tiro: 'devocao', boa: 1, novo: true }
};
/** The weapons as the page shows them. */
export const GRUPOS = {
	'De perto': ['espada_de_feira', 'alfanje_gasto', 'machadinha_de_lenha', 'lanca_de_colheita', 'lanca_do_passo', 'par_de_adagas', 'malho_de_ferrador', 'espada_longa_da_guarda', 'machado_dentado', 'cetro_da_romaria', 'lanca_de_caca', 'bordao_de_peregrino', 'montante', 'machado_de_guerra', 'montante_do_passo', 'ticao_de_baltazar', 'machado_de_alda', 'lanca_da_promessa', 'marreta_do_marreta_preta'],
	'De longe': ['arco_de_teixo', 'funda_de_pastor', 'besta_de_mateiro', 'arco_composto', 'besta_de_manivela', 'arco_de_nuno', 'besta_da_vigia'],
	Magia: ['varinha_de_aveleira', 'cartilha_de_feiticos', 'cajado_nodoso', 'cajado_de_vidro', 'grimorio_do_moleiro', 'cajado_de_ambar', 'cajado_de_gelo', 'cajado_de_hilda'],
	'Sinos e música': ['sineta_de_capela', 'turibulo', 'sino_de_bronze', 'alaude', 'alaude_de_festa', 'carrilhao_de_viagem', 'sineta_de_tobias']
};
export const ESCUDOS = {
	broquel_de_tabua: { nome: 'Broquel de Tábua', faz: A.broquelTabua },
	broquel_da_alda: { nome: 'Broquel da Alda', faz: A.escudoRedondo },
	escudo_da_serra: { nome: 'Escudo da Serra', faz: A.escudoTorre, novo: true },
	escudo_da_guarda: { nome: 'Escudo da Guarda', faz: A.escudoDaGuarda, novo: true },
	escudo_da_alvorada: { nome: 'Escudo da Alvorada', faz: A.escudoDaAlvorada, novo: true }
};
/** What only creatures hold (armas_criaturas.js puts them here). */
export const DAS_CRIATURAS = {};
const qual = (n) => ARMAS[n] ?? DAS_CRIATURAS[n];
const OUTROS = { adaga: A.adaga, orbe: A.orbe };

/** alto: meters · pes, maos, frente, cabeca: how this body says a pose made for another · ajuste: a big head takes the place where a
 *  hand was, in meters, for each set of poses · saia: the outfit has a long skirt, and its legs are this thick, as told in heights
 *  · esconde: the color of something under it that would come through (a strap around a thigh). */
const corpo_ = (nome, classe, povo, alto, pes, maos, elmos, arma, escudo) => ({ nome, classe, povo, alto, pes, maos, frente: 0.05, cabeca: 0.62, elmos, arma, escudo });
export const GENTE = {
	feiticeira: corpo_('Feiticeira', 'Mago', 'Galhados', 1.5, 0.78, 0.9, { chapeu: 'Chapéu', coroa: 'Coroa de galhos', diadema: 'Diadema de gelo' }, 'cajado_de_ambar'),
	cavaleiro: corpo_('Cavaleiro', 'Cavaleiro', 'Pedreiros', 1.42, 0.86, 0.92, { elmo: 'Elmo', elmoSino: 'Elmo do Sino', gorro: 'Gorro de pele' }, 'espada_longa_da_guarda', 'broquel_da_alda'),
	cacador: corpo_('Caçador', 'Caçador', 'Brumeiros', 1.56, 0.8, 0.92, { gorro: 'Gorro de pele', chapeu: 'Chapéu' }, 'arco_composto'),
	barda: corpo_('Barda', 'Bardo', 'Penados', 1.5, 0.78, 0.9, {}, 'alaude'),
	curandeira: corpo_('Curandeira', 'Curandeiro', 'Valeiros', 1.42, 0.76, 0.9, { chapeu: 'Chapéu', coroa: 'Coroa de galhos' }, 'sineta_de_capela'),
	tanque: corpo_('Guardiã', 'Tanque', 'Pedreiros', 1.48, 0.86, 0.92, { elmo: 'Elmo', elmoSino: 'Elmo do Sino', gorro: 'Gorro de pele' }, 'malho_de_ferrador', 'escudo_da_serra'),
	mago: corpo_('Mago', 'Mago', 'Brumeiros', 1.62, 0.78, 0.9, { chapeu: 'Chapéu', diadema: 'Diadema de gelo' }, 'grimorio_do_moleiro'),
	cavaleira: corpo_('Lanceira', 'Cavaleiro', 'Valeiros', 1.6, 0.8, 0.92, { elmo: 'Elmo', elmoSino: 'Elmo do Sino', diadema: 'Diadema de gelo' }, 'lanca_de_caca'),
	besteiro: corpo_('Besteiro', 'Caçador', 'Galhados', 1.54, 0.8, 0.92, {}, 'besta_de_manivela'),
	monge: corpo_('Monge', 'Curandeiro', 'Penados', 1.5, 0.8, 0.9, { gorro: 'Gorro de pele', chapeu: 'Chapéu' }, 'bordao_de_peregrino')
};
for (const [k, trajes] of Object.entries(TRAJES)) GENTE[k].trajes = trajes;
if (GENTE.feiticeira.trajes.geada) GENTE.feiticeira.trajes.geada.esconde = (r, g, b) => r > g * 1.22 && r > b * 1.4;
for (const k of Object.keys(GENTE)) if (!Object.keys(GENTE[k].trajes ?? {}).length) delete GENTE[k]; // nobody without a body yet

/** The window on a face, for the expressions: how wide, and where its middle is, in heights of the body. */
export const ROSTO = { lado: 0.3, meio: 0.885 };
export const CARAS = ['firme', 'grito', 'dor', 'alegria'];
const CARA = { arma: 'firme', golpe: 'grito', fim: 'firme', defende: 'firme', gesto: 'grito', apanha: 'dor', vence: 'alegria' };
const AJUSTE = new Map([
	[CHAVES, { pronto: [-0.06, -0.05, 0.12], arma: [-0.16, 0.05, 0], defende: [-0.1, -0.07, 0.17], gesto: [-0.17, 0.06, 0], apanha: [-0.06, -0.05, 0.1], vence: [-0.12, 0, 0] }],
	[CAJADO, { arma: [-0.1, -0.02, 0.05], golpe: [0.03, -0.02, 0.16], gesto: [-0.2, 0.02, 0], apanha: [-0.1, 0, 0], vence: [-0.17, -0.02, 0], defende: [0.05, 0, 0.03] }],
	[LANCA, { gesto: [-0.2, 0.02, 0], apanha: [-0.1, 0, 0], vence: [-0.17, -0.02, 0], golpe: [0, -0.02, 0.1], arma: [0, -0.04, 0.08], fim: [0, 0, 0.06] }],
	[PESADA, { arma: [-0.12, 0, 0.06], gesto: [-0.16, 0.04, 0], apanha: [-0.08, -0.04, 0], vence: [-0.12, 0, 0] }],
	[BESTA, { gesto: [-0.18, 0.02, 0], apanha: [-0.1, -0.04, 0], vence: [-0.16, 0, 0], arma: [0.02, -0.06, 0.06], golpe: [0.02, -0.06, 0.06] }],
	[ARCO, {}],
	[TOQUE, { arma: [-0.15, -0.02, 0], gesto: [-0.16, 0.02, 0], vence: [-0.12, 0, 0], defende: [0.08, -0.03, 0.02] }],
	[LIVRO, { arma: [-0.17, -0.02, 0], gesto: [-0.18, 0.02, 0], vence: [-0.14, 0, 0], defende: [0.06, -0.12, 0.02] }],
	[ALAUDE, {}],
	[PUNHOS, { arma: [-0.1, 0.02, 0.06], gesto: [-0.1, 0.06, 0.1] }],
	[GESTOS, { arma: [-0.08, 0.02, 0.05], gesto: [-0.08, 0.04, 0.08] }]
]);
const BENTO = { peito: V(-0.04, 1.416, 0), braco: 0.531, quadril: 0.945 }; // the man the poses were made for

const guardados = new Map();
/** A model and its paint. The file is asked for once, and a body is made from it each time: three wolves are three bodies in one coat. */
export const traz = async (n, pele = n) => {
	const guarda = (k, pede) => {
		if (!guardados.has(k)) {
			guardados.set(k, pede());
			guardados.get(k).catch(() => guardados.delete(k));
		}
		return guardados.get(k);
	};
	const [corpo, tinta_] = await Promise.all([
		guarda(`${n}.glb`, async () => {
			const r = await fetch(`pecas/${n}.glb`);
			if (!r.ok) throw new Error(`${n}.glb: ${r.status}`);
			return r.arrayBuffer();
		}),
		guarda(`${pele}.webp`, () => new THREE.TextureLoader().loadAsync(`pecas/${pele}.webp`).then(async (t) => (await t.image.decode(), t)))
	]);
	return [await new GLTFLoader().parseAsync(corpo.slice(0), ''), tinta_];
};
const nada = new THREE.DataTexture(new Uint8Array(4), 1, 1);
/** Lays another expression over the face: a painting of it seen straight from the front, that only covers what changed. */
function comRosto(material, u) {
	material.onBeforeCompile = (s) => {
		Object.assign(s.uniforms, u);
		s.vertexShader = s.vertexShader.replace('#include <common>', '#include <common>\nuniform mat4 uRepouso; uniform vec3 uJanela; varying vec3 vRosto; varying float vFrente;').replace('#include <begin_vertex>', '#include <begin_vertex>\nvec3 aqui = (uRepouso * vec4(position, 1.)).xyz; vRosto = vec3(.5 - (aqui.z - uJanela.x) / uJanela.z, .5 + (aqui.y - uJanela.y) / uJanela.z, normalize(mat3(uRepouso) * normal).x); vFrente = aqui.x;');
		s.fragmentShader = s.fragmentShader.replace('#include <common>', '#include <common>\nuniform sampler2D uCaras; uniform float uCara; uniform float uFundo; varying vec3 vRosto; varying float vFrente;').replace('#include <map_fragment>', `#include <map_fragment>
			if (uCara >= 0. && vFrente > uFundo && vRosto.x > 0. && vRosto.x < 1. && vRosto.y > 0. && vRosto.y < 1.) { vec4 cara = texture2D(uCaras, vec2((clamp(vRosto.x, .004, .996) + uCara) / ${CARAS.length}., vRosto.y)); diffuseColor.rgb = mix(diffuseColor.rgb, cara.rgb, cara.a * smoothstep(.12, .34, vRosto.z)); }`);
	};
	material.customProgramCacheKey = () => 'rosto';
	return material;
}
export const tinta = (map) => {
	map.flipY = false;
	map.colorSpace = THREE.SRGBColorSpace;
	map.anisotropy = 8;
	return new THREE.MeshLambertMaterial({ map });
};
const ease = (a, b, x) => {
	const t = Math.min(1, Math.max(0, (x - a) / (b - a)));
	return t * t * (3 - 2 * t);
};

/** Where the legs are at rest, as the calves show it under any skirt: how far forward, and how far to the side. */
export function pernas(skin) {
	const p = skin.geometry.attributes.position;
	const v = V();
	let [x, z, n] = [0, 0, 0];
	for (let i = 0; i < p.count; i++) {
		v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix);
		if (v.y > 0.1 && v.y < 0.15 && Math.abs(v.z) < 0.17) (x += v.x), (z += Math.abs(v.z)), n++;
	}
	const canela = n > 30 ? { x: x / n, z: z / n } : { x: 0.03, z: 0.07 };
	const i = skin.skeleton.bones.findIndex((b) => /LeftUpLeg$/.test(b.name));
	const q = V().setFromMatrixPosition(skin.skeleton.boneInverses[i].clone().invert()).applyMatrix4(skin.bindMatrix);
	const reta = (y) => {
		const k = Math.min(1, Math.max(0, (y - 0.125) / (q.y - 0.125)));
		return { x: canela.x + (q.x - canela.x) * k, z: canela.z + (Math.abs(q.z) - canela.z) * k };
	};
	// The middle of the leg in each slice, as the mesh has it: it starts from the line above and goes to where the dots near it are.
	const fatias = Array.from({ length: 24 }, (_, i) => ({ y: 0.01 + i * 0.02, dots: [] }));
	for (let i = 0; i < p.count; i++) {
		v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix);
		fatias[Math.floor(v.y / 0.02)]?.dots.push([v.x, Math.abs(v.z)]);
	}
	for (const f of fatias) {
		Object.assign(f, reta(f.y));
		for (let go = 0; go < 4; go++) {
			const near = f.dots.filter(([a, b]) => Math.hypot(a - f.x, b - f.z) < 0.052);
			if (near.length < 12) break;
			f.x = near.reduce((s, d) => s + d[0], 0) / near.length;
			f.z = near.reduce((s, d) => s + d[1], 0) / near.length;
		}
	}
	const em = (y) => fatias[Math.min(23, Math.max(0, Math.floor(y / 0.02)))];
	return { em, canela, quadril: { x: q.x, y: q.y, z: Math.abs(q.z) } };
}
/** Tells whether a place is part of an arm: the bones of both at rest are lines, and whatever is near one is arm. */
function bracos(skin, name) {
	const junta = (n) => V().setFromMatrixPosition(skin.skeleton.boneInverses[name.indexOf(n)].clone().invert());
	const ossos = ['Left', 'Right'].flatMap((s) => {
		const [a, b, c, d] = ['Arm', 'ForeArm', 'Hand', 'HandMiddle1'].map((n) => junta(s + n));
		return [[a, b], [b, c], [c, d.clone().add(d.clone().sub(c))]].map(([x, y], i) => [new THREE.Line3(x, y), [0.085, 0.08, 0.058][i]]);
	});
	const perto = V();
	return (v, a_mais = 1) => ossos.some(([o, grosso]) => o.closestPointToPoint(v, true, perto).distanceTo(v) < grosso * a_mais);
}
/** What color each dot of the mesh has in its painting, as [r, g, b]. */
function cores(skin, image) {
	const { uv } = skin.geometry.attributes;
	const n = 512;
	const c = Object.assign(document.createElement('canvas'), { width: n, height: n });
	const g = c.getContext('2d', { willReadFrequently: true });
	g.drawImage(image, 0, 0, n, n);
	const dots = g.getImageData(0, 0, n, n).data;
	return (i) => {
		const at = (Math.min(n - 1, Math.floor(uv.getY(i) * n)) * n + Math.min(n - 1, Math.floor(uv.getX(i) * n))) * 4;
		return [dots[at], dots[at + 1], dots[at + 2]];
	};
}
/** Evens out, between neighbors, whom the dots of the hips follow, so that no hem tears where one belonged to a thigh and the next to
 *  the waist. Arms are left alone, and layers that don't touch don't mix. */
function alisa(skin, aperto, desde) {
	const { position: p, skinIndex: si, skinWeight: sw } = skin.geometry.attributes;
	const index = skin.geometry.index;
	const name = skin.skeleton.bones.map((b) => b.name.replace(/^mixamorig:?/, ''));
	const braco = bracos(skin, name);
	const v = V();
	const ids = new Map();
	const de = new Int32Array(p.count);
	const donos = [];
	for (let i = 0; i < p.count; i++) {
		const k = `${p.getX(i).toFixed(4)} ${p.getY(i).toFixed(4)} ${p.getZ(i).toFixed(4)}`;
		if (!ids.has(k)) ids.set(k, donos.length), donos.push(i);
		de[i] = ids.get(k);
	}
	const muda = donos.map((i) => {
		v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix);
		return v.y > desde && v.y < 0.66 && !braco(v, aperto);
	});
	let pesos = donos.map((i) => {
		const m = new Map();
		for (let j = 0; j < 4; j++) if (sw.getComponent(i, j) > 0) m.set(si.getComponent(i, j), (m.get(si.getComponent(i, j)) ?? 0) + sw.getComponent(i, j));
		return m;
	});
	const juntos = donos.map(() => new Set());
	for (let i = 0; i < index.count; i += 3) for (let j = 0; j < 3; j++) {
		const [a, b] = [de[index.getX(i + j)], de[index.getX(i + ((j + 1) % 3))]];
		if (a !== b) juntos[a].add(b), juntos[b].add(a);
	}
	for (let go = 0; go < 5; go++) pesos = pesos.map((m, a) => {
		if (!muda[a] || !juntos[a].size) return m;
		const o = new Map([...m].map(([b, w]) => [b, w * 0.5]));
		const k = 0.5 / juntos[a].size;
		for (const c of juntos[a]) for (const [b, w] of pesos[c]) o.set(b, (o.get(b) ?? 0) + w * k);
		return o;
	});
	for (let i = 0; i < p.count; i++) {
		if (!muda[de[i]]) continue;
		const l = [...pesos[de[i]]].sort((a, b) => b[1] - a[1]).slice(0, 4);
		const s = l.reduce((x, y) => x + y[1], 0);
		for (let j = 0; j < 4; j++) si.setComponent(i, j, l[j]?.[0] ?? 0), sw.setComponent(i, j, (l[j]?.[1] ?? 0) / s);
	}
	si.needsUpdate = sw.needsUpdate = true;
}
/** The model hangs its skirt from the hands beside it: it is hung from the hips and the thighs. In the model's own units, as tall as 1. */
function saia(skin, { saia: normal, perna = normal, manga, fino: aperta = 0.66, largo = 1, segue = 0.76 }, image) {
	const J = pernas(skin);
	const folga = 1 + Math.max(0, J.canela.z - 0.074) * 6; // a broad body is wider in everything
	const { position: p, skinIndex: si, skinWeight: sw } = skin.geometry.attributes;
	const name = skin.skeleton.bones.map((b) => b.name.replace(/^mixamorig:?/, ''));
	const [hips, spine, lu, ru] = ['Hips', 'Spine', 'LeftUpLeg', 'RightUpLeg'].map((n) => name.indexOf(n));
	const braco = bracos(skin, name);
	const rest = skin.bindMatrix;
	const back = rest.clone().invert();
	const v = V();
	const longe = (y) => {
		const E = J.em(y);
		return Math.hypot(v.x - E.x, Math.abs(v.z) - E.z);
	};
	// Where the skirt ends: below the hips only cloth goes from one side of the body to the other, so it is the lowest edge that crosses.
	const index = skin.geometry.index;
	const cruza = [];
	const w = V();
	for (let i = 0; i < index.count; i += 3) for (let j = 0; j < 3; j++) {
		v.fromBufferAttribute(p, index.getX(i + j)).applyMatrix4(rest);
		w.fromBufferAttribute(p, index.getX(i + ((j + 1) % 3))).applyMatrix4(rest);
		if (v.z * w.z < 0) cruza.push(v.y + ((w.y - v.y) * v.z) / (v.z - w.z));
	}
	const barra = cruza.sort((a, b) => a - b)[4] - 0.014;
	const cor = cores(skin, image);
	const tons = { dentro: [], fora: [] };
	/** A color without its light: the shadows are painted too. */
	const tom = (i) => {
		const [r, g, b] = cor(i);
		const s = r + g + b + 40;
		return [r / s, g / s, b / s, s / 2400];
	};
	for (let i = 0; i < p.count; i++) {
		v.fromBufferAttribute(p, i).applyMatrix4(rest);
		if (v.y > 0.45 || v.y < 0 || Math.abs(v.z) > (0.112 + (0.55 - v.y) * 0.34) * folga * largo) continue;
		const d = longe(v.y);
		if (v.y > 0.22 && v.y < 0.42) d < 0.036 ? tons.dentro.push(tom(i)) : d > 0.1 * folga && tons.fora.push(tom(i));
	}
	const meio = (l) => [0, 1, 2, 3].map((j) => l.map((c) => c[j]).sort((a, b) => a - b)[l.length >> 1]);
	const dif = (a, b) => Math.hypot(...a.map((x, j) => x - b[j]));
	const [calca, vestido] = tons.dentro.length > 20 && tons.fora.length > 20 ? [meio(tons.dentro), meio(tons.fora)] : [];
	const sabe = calca && dif(calca, vestido) > 0.07;
	skin.userData.saia = { barra, sabe, folga, calca, vestido, dentro: tons.dentro.length, fora: tons.fora.length };
	for (let i = 0; i < p.count; i++) {
		v.fromBufferAttribute(p, i).applyMatrix4(rest);
		if (v.y > 0.55 || v.y < 0.1 || Math.abs(v.z) > (0.112 + (0.55 - v.y) * 0.34) * folga * largo) continue;
		if (manga && v.y > (manga > 1 ? 0.33 : 0.43) && braco(v, Number(manga))) continue; // a wide sleeve, right beside the skirt
		let arm = 0;
		for (let j = 0; j < 4; j++) if (/Arm|Hand|Shoulder/.test(name[si.getComponent(i, j)])) arm += sw.getComponent(i, j);
		const E = J.em(v.y);
		const leg = longe(v.y);
		// Close to the leg it is trousers, far from it cloth; between the two, the color says.
		const calcado = sabe && v.y > 0.17 && v.y < 0.44 && leg < 0.1 * folga && dif(tom(i), calca) < dif(tom(i), vestido) * 0.6;
		const cloth = leg > perna * folga && !calcado && v.y < 0.5 && v.y > Math.max(0.12, barra);
		if (!cloth && arm < 0.02) {
			// Trousers and boots stay with the legs, thinner under the robe so that they don't come through it.
			if (v.y > Math.max(0.12, barra - 0.02) && v.y < 0.44 && (calcado || leg < perna * folga)) {
				const z = Math.sign(v.z) * E.z;
				const fino = 1 + ((leg < perna * folga ? aperta : 0.4) - 1) * ease(barra - 0.02, barra + 0.04, v.y); // little by little from the hem up
				v.set(E.x + (v.x - E.x) * fino, v.y, z + (v.z - z) * fino).applyMatrix4(back);
				p.setXYZ(i, v.x, v.y, v.z);
			}
			continue;
		}
		const k = segue * ease(0.47, Math.max(0.2, barra), v.y); // a short skirt follows the knees sooner
		const side = ease(-0.07, 0.07, v.z);
		const up = v.y > 0.47 ? ease(0.47, 0.55, v.y) : 0;
		[[hips, (1 - k) * (1 - up)], [spine, (1 - k) * up], [ru, k * side], [lu, k * (1 - side)]].forEach(([b, x], j) => {
			si.setComponent(i, j, b);
			sw.setComponent(i, j, x);
		});
	}
	si.needsUpdate = sw.needsUpdate = p.needsUpdate = true;
}

/** Draws in, to the middle of the thigh, whatever has this color between the hips and the knees. */
function esconde(skin, image, cor) {
	const p = skin.geometry.attributes.position;
	const tinge = cores(skin, image);
	const back = skin.bindMatrix.clone().invert();
	const v = V();
	const some = new Set();
	for (let i = 0; i < p.count; i++) {
		v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix);
		if (v.y > 0.5 || v.y < 0.24 || Math.abs(v.z) > 0.15) continue;
		if (cor(...tinge(i))) some.add(i);
	}
	// A facet with one corner of that color goes whole. Seams double the corners, so they are told apart by place.
	const index = skin.geometry.index;
	const onde = (i) => `${p.getX(i).toFixed(4)} ${p.getY(i).toFixed(4)} ${p.getZ(i).toFixed(4)}`;
	const lugares = new Set([...some].map(onde));
	for (let i = 0; i < index.count; i += 3) {
		const canto = [0, 1, 2].map((j) => index.getX(i + j));
		if (canto.some((c) => lugares.has(onde(c)))) for (const c of canto) some.add(c);
	}
	const todos = new Set([...some].map(onde));
	const quais = Array.from({ length: p.count }, (_, i) => i).filter((i) => todos.has(onde(i)));
	for (const i of quais) {
		v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix);
		if (Math.abs(v.z) > 0.16 || Math.hypot(v.x - 0.03, Math.abs(v.z) - 0.053) > 0.1) continue; // the skirt itself stays
		const z = Math.sign(v.z) * 0.053;
		v.set(0.03 + (v.x - 0.03) * 0.15, v.y, z + (v.z - z) * 0.15).applyMatrix4(back);
		p.setXYZ(i, v.x, v.y, v.z);
	}
	p.needsUpdate = true;
}
/** The same for the skirts of a tunic, a mail shirt or a suit of plates: what is beside the hips and is not the arm itself belongs
 *  to the hips and the thighs, whatever the skeleton said. */
function abas(skin, grosso = 1) {
	const { position: p, skinIndex: si, skinWeight: sw } = skin.geometry.attributes;
	const name = skin.skeleton.bones.map((b) => b.name.replace(/^mixamorig:?/, ''));
	const [hips, spine, lu, ru] = ['Hips', 'Spine', 'LeftUpLeg', 'RightUpLeg'].map((n) => name.indexOf(n));
	const v = V();
	const braco = bracos(skin, name);
	for (let i = 0; i < p.count; i++) {
		v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix);
		if (v.y > 0.56 || v.y < 0.25 || Math.abs(v.z) > 0.185) continue;
		if (braco(v, grosso)) continue;
		let arm = 0;
		for (let j = 0; j < 4; j++) if (/Arm|Hand|Shoulder/.test(name[si.getComponent(i, j)])) arm += sw.getComponent(i, j);
		if (arm < 0.02) continue;
		const k = 0.45 * ease(0.46, 0.3, v.y);
		const up = ease(0.47, 0.56, v.y);
		[[hips, (1 - k) * (1 - up)], [spine, (1 - k) * up], [v.z > 0 ? ru : lu, k], [hips, 0]].forEach(([b, x], j) => {
			si.setComponent(i, j, b);
			sw.setComponent(i, j, x);
		});
	}
	si.needsUpdate = sw.needsUpdate = true;
}
/** me: who it is, for a creature with a human body (criaturas.js). */
export async function pessoa(quem, traje, { nu = false, me = GENTE[quem] } = {}) {
	traje ??= Object.keys(me.trajes)[0];
	const roupa = me.trajes[traje];
	const [gltf, map] = await traz(roupa.arquivo);
	const root = new THREE.Group();
	const body = gltf.scene;
	const bones = {};
	let skin;
	const chao = new THREE.Group(); // lays the whole body down, or takes it off the ground, without touching where root stands
	root.add(chao.add(body));
	body.traverse((o) => {
		if (o.isBone) bones[o.name.replace(/^mixamorig:?/, '')] = o;
		if (o.isSkinnedMesh) skin = o;
	});
	skin.material = tinta(map);
	skin.frustumCulled = false;
	body.scale.multiplyScalar(me.alto);
	root.updateMatrixWorld(true);
	const rosto = { y: ROSTO.meio * me.alto, z: 0 };
	const u = { uRepouso: { value: skin.matrixWorld.clone() }, uJanela: { value: V(rosto.z, rosto.y, ROSTO.lado * me.alto) }, uCaras: { value: nada }, uCara: { value: -1 }, uFundo: { value: 0 } };
	const caras = nu ? null : await new THREE.TextureLoader().loadAsync(`pecas/rosto-${roupa.arquivo}.webp`).catch(() => null);
	if (caras) {
		caras.colorSpace = THREE.SRGBColorSpace;
		caras.generateMipmaps = false;
		caras.minFilter = THREE.LinearFilter;
		u.uCaras.value = caras;
	}
	if (!nu) comRosto(skin.material, u);
	if (me.molda) {
		// Another shape for part of the body, said for each dot at rest.
		const p = skin.geometry.attributes.position;
		const volta = skin.bindMatrix.clone().invert();
		const v = V();
		for (let i = 0; i < p.count; i++) {
			me.molda(v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix));
			v.applyMatrix4(volta);
			p.setXYZ(i, v.x, v.y, v.z);
		}
		p.needsUpdate = true;
		skin.geometry.computeVertexNormals();
	}
	if (roupa.esconde) esconde(skin, map.image, roupa.esconde);
	if (roupa.saia) saia(skin, roupa, map.image);
	else if (!roupa.pronta) abas(skin, roupa.braco);
	if (!roupa.pronta) alisa(skin, roupa.braco ?? (roupa.manga > 1 ? roupa.manga : 1), roupa.saia ? 0.43 : 0.12); // a skirt is even already, and its layers go together
	const W = (n, v = V()) => bones[n].getWorldPosition(v);
	const wq = (o) => o.getWorldQuaternion(Q());

	// ---- the fists, each in its hand's own space: along the fingers, across the palm, and the middle of what it closes on ----
	const g = skin.geometry;
	const names = skin.skeleton.bones.map((b) => b.name);
	// The body is at rest here, and there a dot is where the model says: no need to ask the skeleton.
	const inHand = (s) => {
		const box = new THREE.Box3();
		const v = V();
		for (let i = 0; i < g.attributes.position.count; i++) {
			let w = 0;
			for (let j = 0; j < 4; j++) if (names[g.attributes.skinIndex.getComponent(i, j)]?.includes(s + 'Hand')) w += g.attributes.skinWeight.getComponent(i, j);
			if (w > 0.85) box.expandByPoint(v.fromBufferAttribute(g.attributes.position, i).applyMatrix4(skin.matrixWorld));
		}
		return box.getCenter(V());
	};
	const hand = (s) => {
		const h = bones[s + 'Hand'];
		const inv = wq(h).invert();
		const [o, m] = [W(s + 'Hand'), W(s + 'HandMiddle1')];
		const along = m.clone().sub(o).normalize();
		const across = V(1, 0, 0);
		across.addScaledVector(along, -across.dot(along)).normalize();
		const local = (d) => d.clone().applyQuaternion(inv);
		return { h, size: m.distanceTo(o), along: local(along), across: local(across), blade: local(across), palm: local(along.clone().cross(across)), meio: h.worldToLocal(inHand(s)) };
	};
	const [HR, HL] = [hand('Right'), hand('Left')];
	const corpo = new Corpo(root, bones, HR, HL);
	for (const [n, k] of Object.entries(me.cresce ?? {})) bones[n]?.scale.multiplyScalar(k);
	const at = corpo.at;
	// The trunk with what is worn on it, seen from above: how far it goes to the front, to the back and to the sides.
	{
		const v = V();
		const [frente, tras, lado] = [[], [], []];
		const p = skin.geometry.attributes.position;
		const braco = bracos(skin, skin.skeleton.bones.map((b) => b.name.replace(/^mixamorig:?/, '')));
		for (let i = 0; i < p.count; i++) {
			v.fromBufferAttribute(p, i).applyMatrix4(skin.bindMatrix);
			if (braco(v, 0.72)) continue;
			v.fromBufferAttribute(p, i).applyMatrix4(skin.matrixWorld);
			if (v.y > at.RightArm.y - 0.05 * me.alto || v.y < at.Spine.y || Math.abs(v.z) > at.RightArm.z + 0.03 * me.alto) continue;
			(v.x > at.Spine2.x ? frente : tras).push(Math.abs(v.x - at.Spine2.x));
			lado.push(Math.abs(v.z));
		}
		const quase = (l, k) => l.sort((a, b) => a - b)[Math.floor(l.length * k)] ?? 0.1 * me.alto;
		const [f, t, z] = [quase(frente, 0.9), quase(tras, 0.9), quase(lado, 0.93)];
		corpo.tronco = { x: (f - t) / 2, rx: (f + t) / 2 + 0.024, rz: z + 0.012, alto: at.RightArm.y - at.Spine2.y - 0.01 * me.alto, baixo: at.Spine2.y - at.Hips.y };
	}
	u.uFundo.value = at.Head.x + 0.025 * me.alto; // a hood or a pony tail behind the face looks forward too
	const arm = at.RightArm.distanceTo(at.RightForeArm) + at.RightForeArm.distanceTo(at.RightHand);
	const k = (arm / BENTO.braco) * me.maos;
	const chest = at.RightArm.clone().add(at.LeftArm).multiplyScalar(0.5);
	const leg = at.Hips.y / BENTO.quadril;
	const wide = at.RightArm.z / 0.172;

	// ---- hands that open, for whoever holds nothing: the fists are drawn into the cuffs, and hands made here take their place ----
	let maos = null;
	if (me.maos_) {
		const p = skin.geometry.attributes.position;
		const cor = cores(skin, map.image);
		const back = skin.matrixWorld.clone().invert();
		maos = {};
		for (const [s, H] of [['Right', HR], ['Left', HL]]) {
			const dele = [];
			const v = V();
			const pulso = W(s + 'Hand');
			const dir = (d) => d.clone().applyQuaternion(wq(H.h));
			const [al, ac] = [dir(H.along), dir(H.across)];
			const med = { al: [], ac: [], tons: [] };
			for (let i = 0; i < p.count; i++) {
				let w = 0;
				for (let j = 0; j < 4; j++) if (names[g.attributes.skinIndex.getComponent(i, j)]?.includes(s + 'Hand')) w += g.attributes.skinWeight.getComponent(i, j);
				if (w < 0.5) continue;
				dele.push(i);
				v.fromBufferAttribute(p, i).applyMatrix4(skin.matrixWorld).sub(pulso);
				med.al.push(v.dot(al)), med.ac.push(v.dot(ac));
				med.tons.push(cor(i));
			}
			const faixa = (l) => (l.sort((a, b) => a - b), l[Math.floor(l.length * 0.96)] - l[Math.floor(l.length * 0.04)]);
			const [L, Wd] = [faixa(med.al) * 0.8, faixa(med.ac) * 0.86];
			// The lit half of what the fist was painted with.
			const tons = med.tons.sort((a, b) => a[0] + a[1] + a[2] - b[0] - b[1] - b[2]).slice(Math.floor(med.tons.length * 0.6), Math.floor(med.tons.length * 0.97));
			const c = me.maos_[s] ?? new THREE.Color().setRGB(...[0, 1, 2].map((k) => tons.reduce((t, x) => t + x[k], 0) / tons.length / 255), THREE.SRGBColorSpace).getStyle();
			const o = mao({ L, W: Wd, cor: c, dentro: s === 'Right' ? 1 : -1, ...me.maos_ });
			const dentro = back.clone();
			const fundo = pulso.clone().addScaledVector(al, -0.2 * L).applyMatrix4(dentro);
			for (const i of dele) p.setXYZ(i, fundo.x, fundo.y, fundo.z);
			const f = bones[s + 'ForeArm'];
			f.add(o);
			o.scale.setScalar(1 / f.getWorldScale(V()).x);
			o.position.copy(f.worldToLocal(pulso.clone()));
			// From the hand bone to the hand's own axes: x across, y along.
			const eixos = Q().setFromRotationMatrix(new THREE.Matrix4().makeBasis(ac, al, ac.clone().cross(al)));
			maos[s] = { o, inv: wq(H.h).invert().multiply(eixos) };
		}
		p.needsUpdate = true;
	}

	// ---- the poses, for this body and this kind of weapon ----
	const grip = (H) => root.worldToLocal(H.h.localToWorld(H.meio.clone()));
	/** A pose made for a tall man, said for this body. */
	const bring = (p, d = [0, 0, 0]) => {
		const P = { lu: 0, ru: 0, lh: 0, rh: 0, re: 0, le: 0, go: 0, puxa: 0, ...p };
		const hp = V(...p.hp).multiplyScalar(leg);
		const place = (n) => {
			const v = V(...n).sub(BENTO.peito).sub(V(...p.hp));
			return chest.clone().add(hp).add(V(v.x * k + me.frente, v.y * k, v.z * k * Math.max(1, wide))).toArray();
		};
		P.hp = hp.toArray();
		P.rn = place(p.rn).map((x, i) => x + d[i]);
		if (p.ln) P.ln = place(p.ln);
		P.lf = [p.lf[0] * me.pes, p.lf[1] * me.pes, p.lf[2]];
		P.rf = [p.rf[0] * me.pes, p.rf[1] * me.pes, p.rf[2]];
		P.lu *= leg;
		P.k = [p.k[0], p.k[1] * me.cabeca, p.k[2]];
		return P;
	};
	const prontas = new Map();
	/** The lowest place of the weapon in the hand. */
	const embaixo = () => {
		let y = 1;
		const v = V();
		itens.arma.traverse((m) => {
			const p = m.isMesh && m.geometry.attributes.position;
			for (let i = 0; p && i < p.count; i += 3) y = Math.min(y, m.localToWorld(v.fromBufferAttribute(p, i)).y);
		});
		return y;
	};
	/** And the lowest place of the body, as it is now. */
	const fundo = () => {
		let y = 9;
		const v = V();
		const p = skin.geometry.attributes.position;
		for (let i = 0; i < p.count; i += 5) y = Math.min(y, skin.localToWorld(skin.applyBoneTransform(i, v.fromBufferAttribute(p, i))).y);
		return y;
	};
	/** Works out the eight poses for the weapon now in the hand. A foot that would not reach the ground comes nearer, a fist that would
	 *  not reach the handle slides along it, and what would go into the ground is held higher. */
	const posesDe = (nome) => {
		if (prontas.has(nome)) return prontas.get(nome);
		const tipo = qual(nome);
		const poses = {};
		const resolve = (n, longe) => {
			const d = AJUSTE.get(tipo.chaves)?.[n] ?? [0, 0, 0];
			const chave = { ...(tipo.chaves[n] ?? tipo.chaves.pronto), ...tipo.muda?.[n], ...me.muda?.[n] };
			if (tipo.chaves === PESADA && n === 'arma' && corpo.tronco.rz > 0.122 * me.alto) {
				// Across a broad chest the left hand doesn't reach a handle held so far back: it keeps the balance instead.
				delete chave.ls;
				Object.assign(chave, { ln: CHAVES.arma.ln, ld: CHAVES.arma.ld });
			}
			const P = bring(chave, [d[0] + longe * 0.012, d[1], d[2] + longe * 0.026]);
			if (roupa.saia && n === 'defende') (P.hp[1] *= 0.5), (P.lf[0] *= 0.8), (P.rf[0] *= 0.8);
			if (roupa.saia && n === 'golpe') (P.hp[1] *= 0.6), (P.lf[0] *= 0.82), (P.rf[0] *= 0.86); // knees that bend far come through a skirt
			P.ln ??= [...P.rn];
			for (let i = 0; i < 12; i++) {
				corpo.settle(P);
				const falta = { lf: corpo.short.Left, rf: corpo.short.Right };
				if (Math.max(falta.lf, falta.rf) < 0.008) break;
				for (const f of ['lf', 'rf']) P[f][0] -= Math.sign(P[f][0] - P.hp[0]) * Math.min(falta[f] * 0.9, 0.6 * Math.abs(P[f][0] - P.hp[0]));
				P.hp[1] -= Math.max(falta.lf, falta.rf) * 0.4; // and the hips come down a little
			}
			const D = V(...P.rd).normalize();
			const junto = (move) => {
				for (let i = 0; i < 7; i++) {
					if (i) corpo.put(P); // the elbows were found the first time
					else corpo.settle(P);
					root.updateMatrixWorld(true);
					move();
				}
			};
			if (tipo.esquerda) {
				if (P.lb) P.lb = V(...P.lb).normalize().toArray();
				if (P.mede) junto(() => (P.rn = V(...P.rn).add(grip(HL).addScaledVector(V(...P.ld).normalize(), -P.mede * k).sub(grip(HR))).toArray()));
				corpo.settle(P);
			} else if (tipo.duas) {
				// Both fists on one handle.
				if (P.ls !== undefined) {
					P.lb = D.toArray();
					const L = V(...P.ld);
					P.ld = L.addScaledVector(D, -L.dot(D)).normalize().toArray();
					for (let i = 0; i < 12; i++) {
						const falta = () => grip(HR).addScaledVector(D, P.ls * k).sub(grip(HL));
						P.ln = V(...P.rn).addScaledVector(D, P.ls * k).toArray();
						junto(() => (P.ln = V(...P.ln).add(falta()).toArray()));
						const d = falta();
						if (d.length() < 0.02) break;
						// Out of reach: the fist slides nearer to the other one, and both come nearer to the shoulder.
						if (Math.abs(P.ls) > 0.14) P.ls *= 0.88;
						P.rn = V(...P.rn).addScaledVector(d.normalize(), -0.02 * me.alto).toArray();
						P.rn[2] = Math.max(P.rn[2], chest.z + 0.1 * me.alto);
					}
				}
				corpo.settle(P);
			} else {
				// The flat of a blade looks at whoever watches.
				corpo.settle(P);
				const e = V(0, 0, 1).cross(D).normalize();
				if (e.dot(V(...P.ed)) < 0) e.negate();
				P.ed = Object.assign(e.toArray(), { said: true });
				corpo.settle(P);
			}
			return [P, D, Math.max(corpo.preso.Right, tipo.esquerda ? 0 : corpo.preso.Left * 0.7)];
		};
		for (const n of [...NOMES, ...(me.mais ?? [])]) {
			// On a broad body an arm can be caught in the chest or in the belly: the hands go a little further out until it isn't.
			let [P, D, preso] = resolve(n, 0);
			for (let longe = 1; longe < 6 && preso > 0.012; longe++) {
				const outra = resolve(n, longe);
				if (outra[2] < preso - 0.002) [P, D, preso] = outra;
			}
			corpo.settle(P);
			P.ed = [...P.ed];
			P.cara = CARA[n] ?? '';
			P.nome = n;
			P.preso = preso;
			for (let i = 0; i < 3; i++) {
				eu.poe(P);
				const falta = 0.012 - embaixo();
				if (falta <= 0 && !(P.planta && tipo.corre)) break; // planta: its foot rests on the ground
				// A staff slides up in the fists; anything else is lifted, with both hands.
				if (tipo.corre) P.rs = (P.rs ?? 0.9) + (Math.sign(D.y) * falta) / (k * Math.max(0.3, Math.abs(D.y)));
				else for (const h of ['rn', 'ln']) if (h === 'rn' ? !tipo.esquerda : tipo.esquerda || (tipo.duas && P.ls !== undefined)) P[h][1] += falta;
			}
			if (P.deita) {
				// Thrown over: the ground is measured again, and it can leave it (salta, in meters).
				P.sobe = 0;
				eu.poe(P);
				P.sobe = 0.004 - fundo() + (P.salta ?? 0);
			}
			poses[n] = P;
		}
		// Down on the back, feet to the enemy; how high that leaves the body is measured on the body itself.
		const caido = { ...CAIDO, ...me.muda?.cai };
		if (tipo.esquerda) Object.assign(caido, { ln: [-0.12, 0.9, 0.6], ld: [0.2, 0.3, 1], lb: [0, 1, 0.3], rn: CAIDO.ln, rd: [0, 0.4, 1] });
		if (roupa.saia || me.tunica) Object.assign(caido, { lu: 0.12, lh: 26 }); // no knee up under a skirt
		const P = Object.assign(bring(caido), { cara: 'dor', nome: 'cai', sobe: 0 });
		P.ln ??= [...P.rn];
		corpo.settle(P);
		P.ed = [...P.ed];
		eu.poe(P);
		P.sobe = 0.004 - fundo();
		poses.cai = P;
		prontas.set(nome, poses);
		return poses;
	};

	// ---- what is held and worn ----
	const itens = {};
	const level = (o, bone, pos, x, y) => {
		const X = x.clone().normalize();
		const Y = y.clone().addScaledVector(X, -y.dot(X)).normalize();
		o.scale.setScalar((me.armas ?? 1) / bone.getWorldScale(V()).x); // armas: how much bigger than ours are the weapons of a giant
		o.quaternion.setFromRotationMatrix(new THREE.Matrix4().makeBasis(X, Y, X.clone().cross(Y)));
		o.position.copy(pos);
	};
	corpo.rested();
	root.updateMatrixWorld(true);
	const skull = new THREE.Box3();
	const pontos = []; // the head as it is, hair and all, for what is molded on it
	for (let i = 0, v = V(); i < g.attributes.position.count; i++) {
		v.fromBufferAttribute(g.attributes.position, i).applyMatrix4(skin.matrixWorld);
		const perto = Math.hypot(v.x - at.Head.x, v.z) < 0.14 * me.alto;
		if (v.y > at.Head.y + 0.06 * me.alto && perto) skull.expandByPoint(v);
		if (v.y > at.Head.y - 0.06 * me.alto && perto) pontos.push(v.x, v.y, v.z);
	}
	const headInv = wq(bones.Head).invert();
	const headAt = bones.Head.worldToLocal(V(0, 0, 0));
	const headScale = 1 / bones.Head.getWorldScale(V()).x;
	/** Puts something in a hand or on the head. slot: arma, escudo (whatever the other hand has), luz or elmo. */
	const usa = (slot, nome) => {
		itens[slot]?.removeFromParent();
		itens[slot]?.traverse((o) => o.geometry?.dispose());
		delete itens[slot];
		if (!nome) return;
		const o = slot === 'elmo' ? cabecas[nome]({ box: skull, pontos }) : (qual(nome) ?? ESCUDOS[nome])?.faz() ?? OUTROS[nome]();
		o.name = nome;
		if (slot === 'elmo') {
			bones.Head.add(o);
			o.quaternion.copy(headInv);
			o.scale.setScalar(headScale);
			o.position.copy(headAt);
		} else {
			const H = slot === 'escudo' || qual(nome)?.esquerda ? HL : HR;
			H.h.add(o);
			level(o, H.h, H.meio, H.along, H === HL ? H.across : H.blade);
		}
		itens[slot] = o;
	};
	const Z = V(0, 0.12, 1); // to whoever watches
	/** Turns what both hands hold around itself, and slides it in the fists. */
	const segura = (P) => {
		const o = itens.arma;
		const tipo = o && qual(o.name);
		if (!tipo) return;
		if (itens.luz) itens.luz.visible = !!P.brilha;
		if (tipo.livro) {
			// The pages open to the reader, and a little to whoever watches.
			const n = V(-0.42, 0.62, 0.66).applyQuaternion(wq(root)).normalize();
			const y = V(0.35, 1, 0).applyQuaternion(wq(root));
			y.addScaledVector(n, -y.dot(n)).normalize();
			o.quaternion.copy(wq(HL.h).invert().multiply(Q().setFromRotationMatrix(new THREE.Matrix4().makeBasis(y.clone().cross(n), y, n))));
			o.position.copy(HL.h.worldToLocal(HL.h.localToWorld(HL.meio.clone()).addScaledVector(n, 0.05)));
			return;
		}
		if (tipo.esquerda) {
			o.userData.corda?.(P.puxa > 0.5 ? o.worldToLocal(HR.h.localToWorld(HR.meio.clone())) : null);
			return;
		}
		if (tipo.pende) {
			const y = V(...(tipo.pende[P.nome] ?? [0.05, -1, 0])).applyQuaternion(wq(root)).normalize(); // thrown forward in a strike, or straight down
			const z = V(0, 0, 1).applyQuaternion(wq(root));
			z.addScaledVector(y, -z.dot(y)).normalize();
			o.quaternion.copy(wq(HR.h).invert().multiply(Q().setFromRotationMatrix(new THREE.Matrix4().makeBasis(y.clone().cross(z), y, z))));
			return;
		}
		if (!tipo.vira) return;
		const q = wq(HR.h);
		const Y = HR.blade.clone().applyQuaternion(q).normalize();
		const z = (P.deita ? V(1, 0, 0) : tipo.vira === 'topo' ? V(0, 0.85, 0.55) : Z.clone()).applyQuaternion(wq(root)); // on the ground it lies flat
		z.addScaledVector(Y, -z.dot(Y)).normalize();
		const X = tipo.vira === 'garfo' ? z : Y.clone().cross(z);
		o.quaternion.copy(q.invert().multiply(Q().setFromRotationMatrix(new THREE.Matrix4().makeBasis(X, Y, X.clone().cross(Y)))));
		o.position.copy(tipo.atras ? HR.h.worldToLocal(HR.h.localToWorld(HR.meio.clone()).addScaledVector(z, -tipo.atras)) : HR.meio);
		if (tipo.corre) o.position.addScaledVector(HR.blade, (((P.rs ?? 0.9) - 0.9) * k) / HR.h.getWorldScale(V()).x);
	};
	const mix = (a, b, t) => {
		const o = {};
		for (const n of new Set([...Object.keys(a), ...Object.keys(b)])) {
			const [x, y] = [a[n], b[n]];
			if (Array.isArray(x) && Array.isArray(y)) o[n] = x.map((v, i) => v + (y[i] - v) * t);
			else if (typeof x === 'number' && typeof y === 'number') o[n] = x + (y - x) * t;
			else o[n] = (t < 0.5 ? x : y) ?? x ?? y;
		}
		return o;
	};
	const eu = {
		quem, traje, root, bones, itens, skin, corpo, mix, usa, rosto, maos,
		repouso: u.uRepouso.value,
		alto: me.alto,
		poses: null,
		/** Gives back what they take on the graphics card. They have to be made again to come back. */
		larga() {
			root.removeFromParent();
			root.traverse((o) => o.geometry?.dispose());
			for (const t of [map, caras]) t?.dispose();
			skin.material.dispose();
			skin.skeleton.dispose();
			for (const k of ['glb', 'webp']) guardados.delete(`${roupa.arquivo}.${k}`);
		},
		/** Changes the weapon, and with it every pose. A shield goes only with what one hand holds. */
		arma(nome, escudo) {
			const keep = [root.position.clone(), root.quaternion.clone(), root.scale.clone()];
			root.position.set(0, 0, 0);
			root.quaternion.identity();
			root.scale.set(1, 1, 1);
			chao.rotation.z = 0;
			chao.position.set(0, 0, 0);
			root.updateMatrixWorld(true);
			corpo.rested();
			root.updateMatrixWorld(true);
			usa('arma', nome);
			usa('escudo', qual(nome).par ?? (qual(nome).duas ? null : escudo));
			usa('luz', qual(nome).livro ? 'orbe' : (qual(nome).luz ?? null));
			eu.poses = posesDe(nome);
			root.position.copy(keep[0]);
			root.quaternion.copy(keep[1]);
			root.scale.copy(keep[2]);
		},
		poe(P) {
			chao.rotation.z = 0;
			chao.position.set(0, 0, 0);
			root.updateMatrixWorld(true);
			u.uCara.value = caras ? CARAS.indexOf(P.cara) : -1;
			corpo.put(P);
			for (const [s, k] of [['Right', P.maoD], ['Left', P.maoE]]) {
				if (!maos) k && corpo.abre(s, k);
				else {
					// The hand made here goes where the fist was, turned as it is.
					const { o, inv } = maos[s];
					o.quaternion.copy(o.parent.getWorldQuaternion(Q()).invert().multiply(bones[s + 'Hand'].getWorldQuaternion(Q())).multiply(inv));
					o.userData.posa(Array.isArray(k) ? k : (GESTO[k] ?? GESTO.calma));
				}
			}
			if (bones.Chao) {
				// A robe that reaches the ground: its hem stays there, and turns only part of the way.
				const c = bones.Chao;
				c.position.copy(c.parent.worldToLocal(root.localToWorld(V(P.hp[0] * 0.6, 0, P.hp[2] * 0.6).add(V(...(P.barra ?? [0, 0, 0]))).add(at.Chao))));
				corpo.set('Chao', Q().setFromEuler(new THREE.Euler(((P.gira?.[1] ?? 0) * Math.PI) / 180, (P.hr[0] * 0.8 * Math.PI) / 180, ((P.gira?.[0] ?? 0) * Math.PI) / 180, 'YZX')));
			}
			for (const [n, a] of Object.entries({ ...me.ossos, ...P.ossos })) corpo.set(n, corpo.turned('Spine2').multiply(Q().setFromEuler(new THREE.Euler((a[2] * Math.PI) / 180, (a[0] * Math.PI) / 180, (a[1] * Math.PI) / 180, 'YZX')))); // wings, said from the chest: to the back, up, twisted
			root.updateMatrixWorld(true);
			segura(P);
			const deita = ((P.deita ?? 0) * Math.PI) / 180;
			chao.rotation.z = deita;
			chao.position.set((P.deita ? 0.45 * me.alto : 0) * Math.sin(deita), (P.voa ?? me.flutua ?? 0) + (P.sobe ?? 0), 0);
			root.updateMatrixWorld(true);
		}
	};
	eu.arma(me.arma, me.escudo);
	return eu;
}
