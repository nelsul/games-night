// The server's view of a match (api/games/truco2/view.go). Nothing is decided on the phone.

export interface PlayerView {
	id: string;
	/** Cards they get next round; 0 when out. */
	lives: number;
	/** Cards in their hand now. */
	cards: number;
	bet: number | null;
	wins: number;
	/** The card they put down this turn. */
	play: number | null;
	out: boolean;
	/** The round they lost their last card in; 0 while they play. */
	out_round: number;
}

export interface Played {
	player: string;
	card: number;
}

export interface RoundResult {
	player: string;
	bet: number;
	wins: number;
	lost: boolean;
	lives: number;
}

export interface GameEvent {
	type: 'deal' | 'bet' | 'play' | 'turn' | 'round' | 'over';
	player?: string;
	bet?: number;
	card?: number;
	auto?: boolean;
	plays?: Played[];
	results?: RoundResult[];
	round?: number;
	winners?: string[];
}

export interface MatchView {
	phase: 'bet' | 'play' | 'over';
	round: number;
	turn: number;
	turns: number;
	turns_left: number;
	vira: number;
	/** The rank that beats all the others this round (0 a four ... 9 a three). */
	manilha: number;
	players: PlayerView[];
	order: string[];
	/** Who the table waits on, until `deadline`; `now` is the server's clock. */
	current: string;
	deadline: string;
	now: string;
	hand: number[];
	options: number[];
	seq: number;
	events: GameEvent[];
	winners: string[];
}

/** Ranks from the weakest: a card's rank is its number divided by 4. */
export const ranks = ['4', '5', '6', '7', 'Q', 'J', 'K', 'A', '2', '3'];
/** Suits from the weakest: a card's suit is its number modulo 4. */
export const suits = [
	{ id: 'ouros', glyph: '♦', red: true },
	{ id: 'espadas', glyph: '♠', red: false },
	{ id: 'copas', glyph: '♥', red: true },
	{ id: 'paus', glyph: '♣', red: false }
];

export const rankOf = (card: number) => ranks[Math.floor(card / 4)];
export const suitOf = (card: number) => suits[card % 4];
export const cardName = (card: number) => `${rankOf(card)} de ${suitOf(card).id}`;
/** How strong a card is this round: the manilhas above all the others. */
export const strength = (card: number, manilha: number) => (Math.floor(card / 4) === manilha ? card + 100 : card);
