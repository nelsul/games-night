// What the server sends for a Banco Manaux match (api/games/manaux/view.go). The board,
// groups and cards come in the view too, so this screen never repeats a rule.
import STATIC from './static.json';

export interface Space {
	name: string;
	kind: 'start' | 'prop' | 'boat' | 'inst' | 'card' | 'tax' | 'jail' | 'pot' | 'gojail' | 'zf';
	group: number;
	price?: number;
	rent?: number[];
	river?: boolean;
	deck?: string;
}

export interface Group {
	name: string;
	color: string;
	build: number;
}

export interface Card {
	id: string;
	deck: 'porto' | 'feira' | 'edital';
	title: string;
	text: string;
	keep?: boolean;
}

export interface PlayerView {
	id: string;
	char: string;
	cash: number;
	at: number;
	in_jail: boolean;
	jail_tries: number;
	hand?: string[];
	hand_count: number;
	out: boolean;
	worth: number;
	rank: number;
	behind: boolean;
	/** Money in the Cofrinho CDB, and how many of their turns it stays locked. */
	cofre: number;
	cofre_lock: number;
	/** Already played the Tigrinho this turn. */
	bet: boolean;
	/** Where they finished (1 is the winner), once the match is over. */
	place?: number;
}

export interface Debt {
	to: string;
	amount: number;
	reason: string;
}

export interface Trade {
	from: string;
	to: string;
	give_money: number;
	give_spaces: number[];
	get_money: number;
	get_spaces: number[];
}

export interface GameEvent {
	seq: number;
	type: string;
	player?: string;
	space: number;
	amount?: number;
	to?: string;
	card?: string;
	dice?: number[];
	text?: string;
	/** Tigrinho: the bet (amount is the net result). */
	stake?: number;
	/** A trade that went through. */
	trade?: Trade;
}

export interface MatchView {
	phase: 'pick' | 'roll' | 'buy' | 'card' | 'debt' | 'done' | 'over';
	round: number;
	max_rounds: number;
	/** The IPCA index in percent (100 at the start): rents and the cards' money follow it. */
	inflation: number;
	turn: string;
	players: PlayerView[];
	owner: string[];
	level: number[];
	mortgaged: boolean[];
	rent: number[];
	dice: [number, number];
	again: boolean;
	pending: number;
	choice?: string[];
	debt?: Debt;
	trade?: Trade;
	pot: number;
	cheia: boolean;
	river_in: number;
	embargo?: { group: number; by: string };
	discount: boolean;
	tax: number;
	winner?: string;
	events: GameEvent[];
	deck_sizes: Record<string, number>;
	mine: {
		build: number[];
		sell: number[];
		mortgage: number[];
		unmortgage: number[];
		max_bet: number;
		raisable: number;
	};
	leader: string;
	last: string;
	/** What selling one construction on each space gives back. */
	refund: number[];
	/** Who the host could play for once the table has been still for wait_ms more. */
	cover?: { why: 'pick' | 'trade' | 'turn'; who: string[]; wait_ms: number; seq: number };
	board: Space[];
	groups: Group[];
	levels: string[];
	cards: Card[];
	characters: string[];
	boat_rent: number[];
	extras: {
		min_bet: number;
		min_deposit: number;
		cofre_rate: number;
		cofre_lock: number;
		cofre_fee: number;
		inflation_every: number;
		inflation_step: number;
	};
	pace: Pace;
}

/** How long the screens take to show a move, in ms (api/games/manaux/pace.go). The page
 * plays the news with these numbers, and the bots wait for them. */
export interface Pace {
	/** The dice tumble and rest, so everyone reads them before the pawn walks. */
	roll: number;
	/** A pawn's hop from one space to the next. */
	step: number;
	/** The longest move walked space by space; longer ones jump. */
	walk: number;
	/** After the last hop, before the news of the landing. */
	land: number;
	/** A card, the river turning, a trade or a bankruptcy, shown full screen. */
	announce: number;
}

export const PACE: Pace = STATIC.pace;

export interface Options {
	rounds: number;
}

export const roundChoices = [12, 20, 30];

/** Each seat's color: the ring under the pawn, the owner stripe on spaces, chips. */
export const seatColors = ['#ff8a5c', '#7aa7ff', '#3fbf6f', '#c79bff', '#f2c230', '#ff5fa2'];

export const decks: Record<string, { name: string; color: string; icon: string }> = {
	porto: { name: 'Notícia do Porto', color: '#7aa7ff', icon: 'news' },
	feira: { name: 'Conversa de Feira', color: '#ff8a5c', icon: 'feira' },
	edital: { name: 'Edital de P&D', color: '#39d0b8', icon: 'lab' }
};

/** A rent or a card's money corrected by the IPCA index (percent), to the nearest R$ 1
 * mil, exactly as the server does (api/games/manaux/engine.go, inflate). */
export const inflated = (v: number, infl: number) => Math.floor((Math.floor((v * infl) / 100) + 500) / 1000) * 1000;

/** A card's text with its amounts corrected by the index ("R$ 100 mil" → "R$ 125 mil"). */
export const inflateText = (text: string, infl: number) =>
	infl === 100 ? text : text.replace(/R\$ (\d+) mil/g, (_, n: string) => money(inflated(Number(n) * 1000, infl)));

/** The next round the IPCA goes up, or 0 when it won't before the end. */
export const nextInflation = (round: number, maxRounds: number, every: number) => {
	const next = round + every - ((round - 1) % every);
	return next <= maxRounds ? next : 0;
};

/** Money in few characters, for tight spots: no decimals below a million. */
export const moneyShort = (n: number) => {
	const a = Math.abs(n);
	if (a < 1_000_000 && a >= 1000) return (n < 0 ? '−' : '') + 'R$\u00a0' + Math.floor(a / 1000) + '\u00a0mil';
	return money(n);
};

/** Reais the way people say them: R$ 60 mil, R$ 1,5 mi (amounts are real reais). */
export const money = (n: number) => {
	const a = Math.abs(n);
	let s: string;
	if (a >= 1_000_000) s = (a / 1_000_000).toLocaleString('pt-BR', { maximumFractionDigits: 2 }) + ' mi';
	else if (a >= 1000) s = (a / 1000).toLocaleString('pt-BR', { maximumFractionDigits: 1 }) + ' mil';
	else s = a.toLocaleString('pt-BR');
	// Non-breaking spaces: "R$ 100 mil" never splits across lines.
	return (n < 0 ? '−' : '') + 'R$\u00a0' + s.replace(' ', '\u00a0');
};

/** What an institute charges per point of the dice, with mult = 4 or 10 (in thousands). */
export const perPoint = (mult: number) => `${money(mult * 1000)} por ponto dos dados`;

/** Half the price plus 10% (rounded up to R$ 1 mil), as in the engine. */
export const unmortgageCost = (price: number) => {
	const m = Math.floor(price / 2);
	return m + Math.ceil(Math.floor(m / 10) / 1000) * 1000;
};
