// Which model somebody is, and what it holds, from what the server says of them. The models are
// made by docs/games/neve/arte/ferramentas/modelos: modelos.json and armas.json are its tables.
// Nothing here loads three.js.
import { broken, item } from '../dados';
import type { Foe, Thing } from '../types';
import armas from './armas.json';
import modelos from './modelos.json';

/** ready · winding up · at full stretch · the blow · after it · guarding · a sign, an item or a howl · hit · cheering · off the ground · beaten */
export type Quadro = 'pronto' | 'arma' | 'mira' | 'golpe' | 'fim' | 'defende' | 'gesto' | 'apanha' | 'vence' | 'voa' | 'cai' | 'dorme';

export interface Modelo {
	/** Meters, standing. */
	alto: number;
	/** From where they stand: back and front, below and above, to the sides. */
	medida?: { x: number[]; y: number[]; z: number[] };
	/** The poses of a creature, in order; a person has those of each way of fighting. */
	poses?: string[];
	/** By pose: 1 when the hand has the string of the bow. */
	sinais?: number[];
	/** There are painted expressions. */
	rosto?: boolean;
	/** It has no picture of its own: its colors are in its corners. */
	liso?: boolean;
	/** Parts that show only in some poses (open hands, a tongue, a light): 1 for each pose where they do. */
	vezes?: Record<string, number[]>;
	/** By pose, for what is all flame: which way its tip bends. */
	curvas?: number[][];
	/** Things of the game that this creature carries when nobody says otherwise, and what the years did to their color. */
	arma?: string;
	escudo?: string;
	tinge?: { arma?: string; escudo?: string };
	/** Ice over it: how much, and how much of its own color still shows. */
	gelo?: { forca: number; resto: number };
}
/** How a weapon is held, drawn and swung. */
export interface Manejo {
	/** Its set of poses, among those every person has. */
	modo?: number;
	duas?: boolean;
	/** Held in the left hand. */
	esquerda?: boolean;
	/** Something for the other hand too. */
	par?: string;
	livro?: boolean;
	/** How far it strikes from, in meters. */
	alcance?: number;
	/** The tips of a bow, and where its string rests. */
	corda?: number[][];
	/** How far its point is from the fist, in meters. */
	ponta?: number;
}
const all = modelos.modelos as unknown as Record<string, Modelo>;
const looks = modelos.trajes as unknown as Record<string, [string, string][]>;
const holds = armas.armas as unknown as Record<string, Manejo>;
/** The poses every person has, once for each way of fighting. */
export const POSES = armas.poses as string[];
/** By pose of a person: 1 when the hand has the string, 2 when the book shines. */
export const SINAIS = modelos.sinais as number[];

export const modelo = (id: string): Modelo | undefined => all[id];
export const manejo = (weapon: string): Manejo => holds[weapon] ?? holds.punhos;
const base = (id: string) => id.replace(/\+$/, '');

/** How somebody is dressed for the stage. */
export interface Vestido {
	/** The model's file. */
	modelo: string;
	/** Item ids; '' for empty hands. */
	arma: string;
	escudo: string;
	/** The weapon went through a forge. */
	boa: boolean;
	/** One of the frozen: ice over them, and a helmet if there is one. */
	gelo: boolean;
	/** Turned to a creature that holds what is its own. */
	fera: boolean;
}
/** The same clothes and things: nothing to make again. */
export const igual = (a: Vestido, b: Vestido) => a.modelo === b.modelo && a.arma === b.arma && a.escudo === b.escudo && a.boa === b.boa && a.gelo === b.gelo;

/** The name of an outfit as this hero wears it ("Cota de Malha" is somebody's "Armadura de casca"). */
export const trajeDe = (hero: string, outfit?: Thing | null) => looks[hero]?.[outfit && !broken(outfit) ? (item(outfit.item).look ?? 0) : 0];
/** A small picture of that outfit as this hero wears it. */
export function fotoTraje(hero: string, outfit?: Thing | null): string {
	const model = trajeDe(hero, outfit)?.[0] ?? hero;
	return `/games/neve/itens/traje-${model === hero ? `${hero}-partida` : model}.webp`;
}

interface Coisas {
	weapon?: Thing | null;
	shield?: Thing | null;
	outfit?: Thing | null;
}
function gente(hero: string, h: Coisas, gelo: boolean): Vestido {
	const arma = h.weapon && !broken(h.weapon) ? base(h.weapon.item) : '';
	return {
		// Frozen, they came in armor: what breaks is what it protects, not how they look.
		modelo: (gelo && h.outfit ? looks[hero]?.[item(h.outfit.item).look ?? 0] : trajeDe(hero, h.outfit))?.[0] ?? hero,
		arma: holds[arma] ? arma : '',
		escudo: h.shield && !broken(h.shield) ? base(h.shield.item) : '',
		boa: !!h.weapon?.item.endsWith('+'),
		gelo,
		fera: false
	};
}
/** What a creature holds that is only its own: it comes with the model. */
const SUA = 'sua';
export const vesteHeroi = (h: { id: string } & Coisas): Vestido => gente(h.id, h, false);

/** Some of them were once somebody who went up: they have a hero's body. */
export const congelado = (def: string) => def.startsWith('congelado_');
export function vesteInimigo(e: Pick<Foe, 'def' | 'look' | 'weapon' | 'shield' | 'outfit'>): Vestido {
	if (congelado(e.def)) return gente(e.look || 'cavaleiro', e, true);
	const own = all[e.def];
	const has = (t: Thing | null | undefined, mine?: string) => (t ? (broken(t) ? '' : base(t.item)) : (mine ?? SUA));
	return { modelo: e.def, arma: has(e.weapon, own?.arma), escudo: has(e.shield, own?.escudo), boa: false, gelo: false, fera: true };
}

const INSTEAD: Partial<Record<Quadro, string>> = { mira: 'arma', voa: 'voo' };
/** Where a pose is among the rows of a model's joints. */
export function linha(v: Vestido, want: Quadro): number {
	const name = INSTEAD[want] ?? want;
	if (v.fera) {
		const list = all[v.modelo]?.poses ?? [];
		return Math.max(0, list.indexOf(name) >= 0 ? list.indexOf(name) : list.indexOf('pronto'));
	}
	return (manejo(v.arma).modo ?? 0) * POSES.length + Math.max(0, POSES.indexOf(name));
}

/** Expressions in a face's picture, from its left. */
export const CARAS = ['firme', 'grito', 'dor', 'alegria'];
const CARA: Partial<Record<Quadro, string>> = { arma: 'firme', mira: 'firme', golpe: 'grito', fim: 'firme', defende: 'firme', gesto: 'grito', apanha: 'dor', vence: 'alegria', cai: 'dor' };
export const caraDe = (q: Quadro) => CARAS.indexOf(CARA[q] ?? '');

/** Where the files are. */
export const PASTA = '/games/neve/modelos/';
