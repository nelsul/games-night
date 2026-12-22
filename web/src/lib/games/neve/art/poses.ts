// The poses of a fight: several paintings of somebody in one picture (poses.json, written by
// docs/games/neve/arte/ferramentas/preparar.py). Whoever isn't listed fights with their one picture.
import poses from './poses.json';

/** ready · winding up · at full stretch · the blow · after it · guarding · a sign, an item or a howl · hit · cheering · off the ground · beaten */
export type Quadro = 'pronto' | 'arma' | 'mira' | 'golpe' | 'fim' | 'defende' | 'gesto' | 'apanha' | 'vence' | 'voa' | 'cai';

export interface Folha {
	src: string;
	w: number;
	h: number;
	/** How tall they are standing straight, in the picture's pixels. */
	tall: number;
	/** Where each pose is (x, y, width, height), the middle of its feet from its left, and how far above the ground it ends. */
	poses: Partial<Record<Quadro, [number, number, number, number, number, number]>>;
}

const all = poses as unknown as Record<string, Folha>;

/** Somebody's poses ("heroi/bento"), if they were painted. */
export const folha = (key: string): Folha | undefined => all[key];

/** The nearest pose there is. */
const INSTEAD: Partial<Record<Quadro, Quadro>> = { mira: 'arma', arma: 'pronto', fim: 'golpe', golpe: 'pronto', defende: 'pronto', gesto: 'pronto', apanha: 'pronto', vence: 'gesto', voa: 'pronto', cai: 'apanha' };
export function quadro(f: Folha, want: Quadro) {
	let q = want;
	while (!f.poses[q] && INSTEAD[q]) q = INSTEAD[q]!;
	return f.poses[q];
}

/** The kinds of weapon a hero was also painted with: up close, a bow, a staff or a bell. */
export type Familia = 'perto' | 'arco' | 'luz';
/** The same, from the picture of a hero with other people's weapons ("heroi/bento/outras", poses
 *  "arco_golpe"). Nothing for what that picture doesn't have, a fall say. */
export function quadroDe(f: Folha, family: Familia, want: Quadro) {
	const poses = f.poses as Record<string, [number, number, number, number, number, number]>;
	for (let q: Quadro | undefined = want; q; q = q === 'cai' || q === 'voa' ? undefined : INSTEAD[q]) {
		const found = poses[`${family}_${q}`];
		if (found) return found;
	}
	return undefined;
}
