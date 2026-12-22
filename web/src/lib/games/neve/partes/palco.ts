// How everyone stands in a fight: heroes on the left, creatures on the right, face to face on
// the same ground. Who is further back stands higher on the picture and a little smaller.

/** How tall a creature is next to a grown hero. */
const SIZE: Record<string, number> = {
	corvo_do_restolho: 0.55,
	raposa_gatuna: 0.55,
	javali_ruivo: 0.68,
	salteador: 0.98,
	espantalho_torto: 1.08,
	ceifador_de_palha: 1.6,
	lobo_de_cobre: 0.7,
	lobo_claro: 0.8,
	urso_sonolento: 1.15,
	cogumelo_andante: 0.62,
	tecela_de_folhas: 0.58,
	carvoeiro_renegado: 1.02,
	velha_galhada: 1.6,
	eco_da_bruma: 1.02,
	sapo_boi: 0.72,
	fogo_fatuo: 0.6,
	cavaleiro_afogado: 1.05,
	garca_cinzenta: 1,
	barqueiro: 1.35,
	gelido: 1.2,
	lince_das_neves: 0.5,
	rola_neve: 0.85,
	gargula_de_gelo: 1.12,
	monge_oco: 1.1,
	uivante: 1.2,
	ceifeira_de_geada: 1.3,
	coruja_palida: 1.15,
	lobo_magro: 1.15,
	dama_do_silencio: 1.35,
	invernia: 1.7,
	coracao_da_invernia: 1.3
};
export const sizeOf = (def: string) => SIZE[def] ?? 1;

/** Creatures with nothing to stand on: they float a little above their shadow. */
const HOVERS = new Set(['coracao_da_invernia', 'fogo_fatuo', 'eco_da_bruma']);
export const hovers = (def: string) => HOVERS.has(def);

/** Painted figures that look away from the other side, to be mirrored. The drawn ones never are. */
const MIRRORED = new Set(['heroi/isolda', 'heroi/coruja', 'heroi/anselmo', 'heroi/dalia', 'heroi/bento/caido', 'heroi/coruja/caido', 'heroi/anselmo/caido', 'heroi/quim/caido', 'inimigo/corvo_do_restolho', 'inimigo/salteador']);
export const mirrored = (key: string) => MIRRORED.has(key);

export interface Spot {
	/** The middle of the figure, in % of the stage's width. */
	x: number;
	/** The feet, in % of the stage's height from its bottom. */
	y: number;
	/** How much smaller the distance makes it. */
	depth: number;
}

/** Where the i-th of n stands, against how many. Both sides open toward whoever is looking, like a V. */
export function spot(side: 'heroi' | 'inimigo', i: number, n: number, against = n): Spot {
	if (n < 2) return { x: side === 'heroi' ? 25 : 73, y: 11, depth: 0.95 };
	const t = i / (n - 1);
	const back = side === 'heroi' ? t : 1 - t;
	// The ones at the back, closest to the other side, still leave a gap in the middle.
	const x = side === 'heroi' ? 11 + (against < 2 ? 27 : n > 2 ? 21 : 19) * t : 65 + 25 * t;
	return { x, y: 2 + (n > 2 ? 30 : 22) * back, depth: 1 - 0.14 * back };
}
