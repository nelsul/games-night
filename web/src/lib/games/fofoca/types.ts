// Mirrors api/games/fofoca/view.go: what one player may see of a match.

export type Owner = 'team0' | 'team1' | 'nobody' | 'sindico';

export interface WindowView {
	word: string;
	/** Only for open windows, for the Fontes, and for everyone once it's over. */
	owner?: Owner;
	open: boolean;
	open_by?: string;
}

export interface TeamView {
	players: string[];
	fonte: string;
	/** Neighbors still behind closed windows. */
	left: number;
	total: number;
}

export interface Clue {
	team: number;
	word: string;
	number: number;
	/** Windows the group may still open for this clue. */
	left: number;
	opened: number;
	/** The group's own neighbors found for this clue. */
	hits: number;
}

export interface GameEvent {
	seq: number;
	type: 'start' | 'clue' | 'open' | 'pass' | 'skip' | 'win';
	team: number;
	player?: string;
	word?: string;
	number?: number;
	owner?: Owner;
	reason?: 'all' | 'sindico';
}

export interface MatchView {
	phase: 'clue' | 'guess' | 'over';
	turn: number;
	teams: TeamView[];
	windows: WindowView[];
	clue?: Clue;
	clues: Clue[];
	events: GameEvent[];
	winner: number;
	reason?: 'all' | 'sindico';
	/** -1 for someone watching. */
	my_team: number;
	is_fonte: boolean;
	/** Seconds since the last move, when this was sent. */
	idle: number;
}

/** Seconds without a move before the host may skip the turn (SkipAfter in engine.go). */
export const skipAfter = 60;

/** The two groups of neighbors, by position. */
export const groups = [
	{ name: 'Turma do 301', short: '301', color: '#ff5fa2', glow: '#ff9fc8' },
	{ name: 'Turma do 302', short: '302', color: '#2ed3c0', glow: '#8ff0e4' }
];

export const sindicoColor = '#ff4b3e';
