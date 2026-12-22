// How each kind of body lives while it waits: who breathes, who sways, who flickers.

export interface Corpo {
	/** Seconds of a breath. */
	pace: number;
	breath?: number;
	/** The weight going from one leg to the other. */
	sway?: number;
	/** Hair, coats and robes. */
	wind?: number;
	tail?: number;
	nod?: number;
	wings?: number;
	flame?: number;
	ghost?: number;
	/** The whole body gives, like dough. */
	soft?: number;
	/** Beats, like a heart. */
	beat?: number;
}

const gente: Corpo = { pace: 3.5, breath: 1, sway: 1, wind: 1 };
const manto: Corpo = { pace: 4.6, breath: 0.7, sway: 1.2, wind: 2.2 };
const fera: Corpo = { pace: 2.8, breath: 1.1, sway: 0.4, tail: 1, nod: 1 };
const palha: Corpo = { pace: 5, sway: 2.4, wind: 1.6 };
const mole: Corpo = { pace: 3, breath: 0.8, sway: 0.6, soft: 1 };

const CORPOS: Record<string, Corpo> = {
	espantalho_torto: palha,
	ceifador_de_palha: { ...palha, breath: 0.6, sway: 1.3 },
	corvo_do_restolho: { pace: 2.2, breath: 1, sway: 0.5, nod: 1.6, tail: 0.7 },
	garca_cinzenta: { pace: 3.4, breath: 0.6, sway: 0.7, wings: 0.8, nod: 0.8 },
	coruja_palida: { pace: 3.2, breath: 1, sway: 0.4, wings: 1 },
	raposa_gatuna: { ...fera, pace: 2.3, tail: 1.5 },
	javali_ruivo: { ...fera, pace: 2.6, tail: 0.6 },
	lobo_de_cobre: fera,
	lobo_claro: fera,
	lobo_magro: { ...fera, pace: 2.4 },
	uivante: { ...fera, wind: 2, tail: 1.6, nod: 0.4 },
	lince_das_neves: { ...fera, pace: 2.4, tail: 0.8 },
	velha_galhada: { ...fera, pace: 4.2, tail: 0.3, nod: 0.6 },
	urso_sonolento: { pace: 4.8, breath: 2, sway: 0.4, nod: 0.5 },
	tecela_de_folhas: { pace: 2, breath: 1.2, sway: 0.5, soft: 0.6 },
	cogumelo_andante: mole,
	rola_neve: { ...mole, pace: 3.8 },
	sapo_boi: { pace: 2.4, breath: 1.6, soft: 0.8 },
	eco_da_bruma: { pace: 4, sway: 1.4, ghost: 1, wind: 1 },
	fogo_fatuo: { pace: 2.2, breath: 0.6, sway: 0.6, flame: 1, soft: 0.5 },
	barqueiro: manto,
	monge_oco: manto,
	ceifeira_de_geada: manto,
	dama_do_silencio: manto,
	invernia: { ...manto, pace: 5.2 },
	gelido: { pace: 4.4, breath: 0.7, sway: 0.7 },
	gargula_de_gelo: { pace: 3.8, breath: 0.8, sway: 0.3, wings: 0.7 },
	coracao_da_invernia: { pace: 1.5, beat: 1 }
};

/** A creature's body, or a person's: every hero is one, and so are most of the rest. */
export const corpo = (tipo: string, id: string): Corpo => (tipo === 'heroi' ? gente : (CORPOS[id] ?? gente));
