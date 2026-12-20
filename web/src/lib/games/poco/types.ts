// The server's view of a run (api/games/poco/view.go). Nothing here is decided on the
// phone: every roll, risk and total comes from the server.

export type Kind = 'ataque' | 'escudo' | 'misto' | 'cura' | 'entulho';

export interface Die {
	id: number;
	def: string;
	name: string;
	text: string;
	kind: Kind;
	faces: number[];
	/** In the hand: how many of the six faces would bust right now. */
	risk: number;
	/** On the table: the face it landed on. */
	value: number;
}

export type Slot = 'elmo' | 'peitoral' | 'luvas' | 'botas';

/** A piece of armor. `look` says how the hero's drawing shows it (art/Hero.svelte). */
export interface Gear {
	id: string;
	name: string;
	text: string;
	slot: Slot;
	slot_name: string;
	rare: boolean;
	look: string;
}

export interface SlotView {
	slot: Slot;
	name: string;
	gear: Gear | null;
}

export interface HeroOption {
	id: string;
	name: string;
	text: string;
	hp: number;
	dice: Die[];
	gear: Gear;
}

export interface Intent {
	atk: number;
	stones: number;
	junk: number;
	heal: number;
	rage: number;
}

export interface Enemy {
	id: string;
	name: string;
	text: string;
	hp: number;
	max_hp: number;
	shell: number;
	rage: number;
	guardian: boolean;
	intent: Intent;
}

export interface Option {
	type: 'die' | 'gear' | 'heal' | 'toss';
	die?: Die;
	gear?: Gear;
	/** What the hero wears where `gear` goes, if anything. */
	replaces?: Gear;
	amount?: number;
}

export interface GameEvent {
	type:
		| 'roll'
		| 'reroll'
		| 'forgiven'
		| 'bust'
		| 'hit'
		| 'shield'
		| 'heal'
		| 'kill'
		| 'enemy_hit'
		| 'thorns'
		| 'enemy_heal'
		| 'rage'
		| 'junk'
		| 'stones'
		| 'floor'
		| 'won'
		| 'dead';
	die?: number;
	value?: number;
	amount?: number;
	values?: number[];
}

export interface Stats {
	cleared: number;
	turns: number;
	busts: number;
	best_hit: number;
	max_dice: number;
	taken: number;
}

export interface MatchView {
	phase: 'hero' | 'fight' | 'reward' | 'over';
	hard: boolean;
	hero: string;
	hero_name: string;
	heroes: HeroOption[];
	floor: number;
	floors: number;
	layer: string;
	hp: number;
	max_hp: number;
	block: number;
	turn: number;
	enemy: Enemy | null;
	hand: Die[];
	table: Die[];
	stones: number[];
	tally: { damage: number; shield: number; heal: number };
	left: number;
	used: number;
	bag: Die[];
	worn: SlotView[];
	pack: Gear[];
	can_wear: boolean;
	offer: Option[];
	can_toss: boolean;
	hood_ready: boolean;
	luck_ready: boolean;
	revenge: boolean;
	won: boolean;
	score: number;
	stats: Stats;
	seq: number;
	events: GameEvent[];
}

export interface Options {
	hard: boolean;
}

/** What each kind of die does, for labels and screen readers. */
export const kindName: Record<Kind, string> = {
	ataque: 'Ataque',
	escudo: 'Escudo',
	misto: 'Ataque e escudo',
	cura: 'Cura',
	entulho: 'Entulho'
};
