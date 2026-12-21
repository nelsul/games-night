// The shapes the server sends (api/games/pipas/view.go) and the words for them.

export type Suit = 'coral' | 'blue' | 'gold' | 'violet';
export type TileSuit = Suit | 'wind';

/** One kite. A wind (cata-vento) has no number of its own: n is 0. */
export interface Tile {
	id: number;
	s: TileSuit;
	n: number;
}
/** What a tile counts as in a set: itself, or the kite a wind stands in for. */
export interface Face {
	s: Suit;
	n: number;
}
export type Kind = 'run' | 'flock';

export interface PlayerView {
	id: string;
	tiles: number;
	/** Has taken off: may rearrange the sky. */
	flying: boolean;
	/** Only once the match is over. */
	hand?: Tile[];
}
export interface SetView {
	id: number;
	kind: Kind;
	tiles: Tile[];
	faces: Face[];
}
export interface GameEvent {
	seq: number;
	type: 'play' | 'draw' | 'pass' | 'win' | 'calm';
	player?: string;
	placed?: number[];
	points?: number;
	takeoff?: boolean;
	flights?: Tile[][];
	rides?: Tile[];
	from?: 'basket' | 'varal';
	tile?: Tile;
	late?: boolean;
}
export interface Options {
	takeoff: number;
	start_tiles: number;
	turn_seconds: number;
	varal: boolean;
	flight: boolean;
	tips: boolean;
}
export interface Standing {
	player: string;
	place: number;
	tiles: number;
	points: number;
	score: number;
}
export interface MatchView {
	id: string;
	phase: 'turn' | 'over';
	players: PlayerView[];
	turn: string;
	turn_no: number;
	deadline?: string;
	/** Seconds this turn was given. */
	clock: number;
	sky: SetView[];
	varal: Tile[];
	basket: number;
	gone: number;
	/** How far the match has come: 0 at dawn, 1 at night. */
	day: number;
	events: GameEvent[];
	options: Options;
	server_time: string;
	me: { hand: Tile[]; can: ('play' | 'draw' | 'pass')[]; has_play?: boolean };
	winner?: string;
	standings?: Standing[];
}

// The same numbers as the server's (engine.go, sets.go); a Go test compares them.
export const MAX_N = 12;
export const MIN_SET = 3;
export const FLIGHT_LEN = 6;
export const VARAL_SIZE = 3;
export const WIND_POINTS = 20;

export const defaultOptions: Options = {
	takeoff: 20,
	start_tiles: 13,
	turn_seconds: 60,
	varal: true,
	flight: true,
	tips: true
};
export const takeoffChoices = [0, 20, 30];
export const startChoices = [10, 13];
export const clockChoices = [0, 45, 60, 90];

export const suits: Suit[] = ['coral', 'blue', 'gold', 'violet'];

/** Each color is a kind of kite too, so nobody has to tell colors apart. */
export const suitInfo: Record<TileSuit, { kite: string; the: 'a' | 'o'; color: string; paper: string }> = {
	coral: { kite: 'Raia', the: 'a', color: 'coral', paper: '#ff7a63' },
	blue: { kite: 'Peixinho', the: 'o', color: 'azul', paper: '#46c3d2' },
	gold: { kite: 'Pandorga', the: 'a', color: 'amarela', paper: '#ffc94a' },
	violet: { kite: 'Capucheta', the: 'a', color: 'roxa', paper: '#a778e8' },
	wind: { kite: 'Cata-vento', the: 'o', color: '', paper: '#fff3df' }
};

/** "raia 7", "cata-vento": a tile in a sentence. */
export const tileName = (t: Tile) => (t.s === 'wind' ? 'cata-vento' : `${suitInfo[t.s].kite.toLowerCase()} ${t.n}`);

/** "a raia 7", "o cata-vento". */
export const theTile = (t: Tile) => `${suitInfo[t.s].the} ${tileName(t)}`;

/** "1 pipa", "7 pipas". */
export const kites = (n: number) => `${n} ${n === 1 ? 'pipa' : 'pipas'}`;
