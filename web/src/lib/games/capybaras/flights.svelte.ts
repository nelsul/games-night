// Cards in the air: the one drawn, turning over on its way to the hand, and the ones that
// change hands. Only a picture of what the server already decided: the state on screen
// never waits for them, and clear() puts every card in its place at once.
import { feel, reducedMotion } from '$lib/feel.svelte';

/** The middle of a card on screen and how wide it is there. */
export interface Spot {
	x: number;
	y: number;
	w: number;
}

export interface Flight {
	id: number;
	/** What it shows once turned over; a card nobody told us about stays face down. */
	kind?: string;
	/** The hand's card it becomes, kept invisible until it lands. */
	card?: number;
	from: Spot;
	/** Where it stops for a moment to be read (a drawn card) or the top of its arc. */
	via: Spot;
	to: Spot;
	/** Turns over on the way instead of flying face up. */
	flip: boolean;
	/** How much of the time it rests at `via`, from 0 to 1. */
	rest: number;
	duration: number;
}

export const spotOf = (el: Element | null | undefined, w?: number): Spot | null => {
	const r = el?.getBoundingClientRect();
	return r?.width ? { x: r.left + r.width / 2, y: r.top + r.height / 2, w: w ?? r.width } : null;
};

export class Flights {
	items = $state<Flight[]>([]);
	#id = 0;

	/** Whether cards fly at all: not with less motion asked for, nor on a page nobody sees. */
	get on() {
		return !reducedMotion && document.visibilityState === 'visible';
	}
	/** Whether the small ones do too (someone else drawing): not with light graphics. */
	get extras() {
		return this.on && feel.graphics !== 'leve';
	}

	add(f: Omit<Flight, 'id'>) {
		this.items = [...this.items.slice(-3), { ...f, id: ++this.#id }];
	}
	land = (id: number) => {
		this.items = this.items.filter((f) => f.id !== id);
	};
	clear() {
		if (this.items.length) this.items = [];
	}
	carrying(card: number) {
		return this.items.some((f) => f.card === card);
	}
}
