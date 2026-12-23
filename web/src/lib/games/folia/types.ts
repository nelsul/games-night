// The server's view of a run (api/games/folia/view.go) and what the app's native stage sends
// back (mobile/ios/App/App/Games/folia/Folia.swift).

export type UpgradeKind = 'rate' | 'barrels' | 'umbrella' | 'heart' | 'drums' | 'glitter';

export interface MatchView {
	/** Lays out the run's streets: the app draws them from it. */
	seed: number;
	streets: number;
	cleared: number;
	/** The street to play next, 1...streets. */
	stage: number;
	score: number;
	upgrades: Partial<Record<UpgradeKind, number>>;
	phase: 'run' | 'over';
	won: boolean;
	/** The player's best finished run before this one. */
	best: number | null;
}

/** The run's totals, as the stage reports them after each street and when it closes. */
export interface Totals {
	cleared: number;
	score: number;
	upgrades: Partial<Record<UpgradeKind, number>>;
}

/** What the stage answers when it closes. `over` false: the person left in the middle of a street. */
export interface StageResult extends Totals, Record<string, unknown> {
	over: boolean;
	won: boolean;
	/** Whether the street's sound was left on; older stages don't say. */
	sound?: boolean;
	/** The street couldn't be drawn on this phone; older stages don't say. */
	failed?: boolean;
}

/** The version of the native stage this screen needs (FoliaGame.stageVersion in the app). */
export const STAGE_VERSION = 1;

export const streetNames = [
	'Rua do Sol',
	'Beco do Batuque',
	'Ladeira da Alegria',
	'Rua das Flores',
	'Largo do Mercado',
	'Travessa do Frevo',
	'Rua do Amanhecer',
	'Ladeira do Farol',
	'Avenida das Bandeiras',
	'Praça da Apoteose'
];

export const upgradeNames: Record<UpgradeKind, string> = {
	rate: 'Fôlego',
	barrels: 'Cano duplo',
	umbrella: 'Sombrinha',
	heart: 'Coração',
	drums: 'Bateria',
	glitter: 'Purpurina'
};

/** A street with its preposition: "na Rua do Sol", "no Beco do Batuque". */
export function inStreet(n: number): string {
	const name = streetNames[Math.min(Math.max(n, 1), streetNames.length) - 1];
	return (/^(Beco|Largo)\b/.test(name) ? 'no ' : 'na ') + name;
}

/** 12340 as "12.340". */
export function points(n: number): string {
	return n.toLocaleString('pt-BR');
}
