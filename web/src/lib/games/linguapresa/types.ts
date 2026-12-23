// What the server sends for a Língua Presa match (api/games/linguapresa/view.go).
export interface Team {
	players: string[];
	score: number;
}

export interface Card {
	word: string;
	taboo: string[];
}

/** How a card ended. time and finish: it was still in play when the clock ran out, or when
 *  the narrator ended the turn. */
export type Outcome = 'hit' | 'buzz' | 'skip' | 'time' | 'finish';

export interface Played {
	word: string;
	outcome: Outcome;
}

export interface MatchView {
	phase: 'ready' | 'turn' | 'summary' | 'over';
	turn: number;
	turns: number;
	teams: Team[];
	/** The team of whoever is looking, or -1. */
	my_team: number;
	/** The team playing this turn, -1 when the match is over. */
	active_team: number;
	narrator: string;
	/** narrator: gives clues. mate: guesses. watcher: sees the card and can buzz. */
	role: 'narrator' | 'mate' | 'watcher';
	seconds: number;
	/** Time left on the clock when this snapshot was made, reading time included. */
	remaining_ms: number;
	/** Reading time left at the start of a turn: the clock waits for it. */
	reading_ms: number;
	/** How long until "Proibida!" works again after the last buzz. */
	buzz_wait_ms: number;
	/** Before a turn starts: how long until the host may skip it. */
	skip_wait_ms: number;
	/** Only the narrator and the other teams get the card. */
	card?: Card;
	card_seq: number;
	skips_left: number;
	played: Played[];
	winners?: number[];
}

export interface Options {
	mode: 'two' | 'pairs' | 'trios';
	laps: number;
	seconds: number;
}

/** The hints follow the server's rules (Setup in api/games/linguapresa/engine.go): 4 to 16
 *  people, an even number for pairs, a multiple of 3 from 6 for trios. */
export const modeChoices: { id: Options['mode']; label: string; hint: string }[] = [
	{ id: 'two', label: 'Dois times', hint: 'Qualquer número de pessoas, de 4 a 16' },
	{ id: 'pairs', label: 'Duplas', hint: 'Número par de pessoas, de 4 a 16' },
	{ id: 'trios', label: 'Trios', hint: '6, 9, 12 ou 15 pessoas' }
];
export const lapChoices = [1, 2];
export const secondChoices = [45, 60, 90];

/** Every team gets a color and a name, by position. */
/** Eight, enough for 16 people in pairs. */
export const teamColors = ['#ff4fa3', '#ffb347', '#5fd38d', '#35d4ff', '#c58bff', '#ff6b4a', '#5b7cff', '#d4f25a'];
export const teamNames = ['Rosa', 'Dourado', 'Verde', 'Ciano', 'Roxo', 'Coral', 'Azul', 'Lima'];
