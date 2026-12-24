// Where the map is looked at from: dragged with a finger (it goes on a little when let go),
// brought near with two, or with a wheel, a trackpad, the keys and the buttons. It only does the
// sums, in the drawing's own units (hex.ts); the board and the model each draw what it says.
import { reducedMotion } from '$lib/feel.svelte';

export interface Frame {
	/** The window onto the land, and how much of it is under something: above, below, on the right. */
	w: number;
	h: number;
	top: number;
	bottom: number;
	side: number;
}
export interface Land {
	w: number;
	h: number;
	/** Pixels per unit with the whole width in sight. */
	fit: number;
	/** How much shorter the land looks from the south: 1 seen from straight above. */
	flat: number;
}

const NEAREST = 2.6;
/** The line, in the free part of the frame, where what is looked at stays. */
const EYE = 0.55;
/** How far into the free part the land's first and last rows can come. */
const NORTH = 0.34;
const SOUTH = 0.74;
const TAP = 9;

const clamp = (n: number, a: number, b: number) => Math.max(a, Math.min(b, n));

export class Camera {
	/** The place looked at, and how near: 1 is the whole width. */
	x = 0;
	y = 0;
	k = 1;
	/** How far a finger has pulled past the land's edges, in pixels: it comes back when let go. */
	over = { x: 0, y: 0 };
	private dragged = false;
	frame: Frame = { w: 0, h: 0, top: 0, bottom: 0, side: 0 };
	land: Land = { w: 1, h: 1, fit: 1, flat: 1 };

	private raf = 0;
	private last = 0;
	private goal: { x: number; y: number; k: number } | null = null;
	private speed = { x: 0, y: 0 };
	private hands = new Map<number, { x: number; y: number; t: number }>();
	private from = { x: 0, y: 0 };
	private left = -1e4;

	/** `draw` is called at each frame in which something changed. */
	constructor(private draw: () => void) {}

	get scale() {
		return this.land.fit * this.k;
	}
	/** Where in the frame the place looked at shows. */
	get eye() {
		const { h, top, bottom } = this.frame;
		return top + (h - top - bottom) * EYE;
	}
	get middle() {
		return (this.frame.w - this.frame.side) / 2;
	}
	get held() {
		return this.hands.size > 0;
	}
	/** As far as it goes: the whole journey in sight. */
	get farthest() {
		const free = this.frame.h - this.frame.top - this.frame.bottom;
		return clamp((free * 0.94) / (this.land.h * this.land.fit * this.land.flat), 0.4, 1);
	}
	/** Where it starts: on a phone a little nearer than the whole width, for faces and numbers to be
	 *  told apart. */
	get snug() {
		return this.middle * 2 < 560 ? 1.28 : 1;
	}
	get nearest() {
		return NEAREST;
	}

	/** Another window, another land: the same place stays in sight. */
	size(frame: Frame, land: Land) {
		const first = !this.frame.w;
		this.frame = frame;
		if (first) this.k = this.snug;
		this.land = land;
		this.k = clamp(this.k, this.farthest, NEAREST);
		Object.assign(this, this.within(this.x, this.y, this.k));
		this.wake();
	}

	/** The closest place to this one that the edges allow. */
	private within(x: number, y: number, k: number) {
		const { h, top, bottom } = this.frame;
		const free = h - top - bottom;
		const sx = this.land.fit * k;
		const sy = sx * this.land.flat;
		const half = this.middle / sx;
		const side = 18 / sx;
		const px = this.land.w <= half * 2 ? this.land.w / 2 : clamp(x, half - side, this.land.w - half + side);
		const north = (EYE - NORTH) * (free / sy);
		const south = this.land.h - (SOUTH - EYE) * (free / sy);
		// All of it in sight, there is nowhere to go.
		const py = north >= south || this.land.h * sy <= free ? this.land.h / 2 + (EYE - 0.5) * (free / sy) : clamp(y, north, south);
		return { x: px, y: py, k };
	}

	/** Goes to a place. */
	go(x: number, y: number, { smooth = true, k = this.goal?.k ?? this.k } = {}) {
		if (!this.frame.w) return void Object.assign(this, { x, y });
		this.speed = { x: 0, y: 0 };
		const to = this.within(x, y, clamp(k, this.farthest, NEAREST));
		if (smooth && !reducedMotion) this.goal = to;
		else {
			this.goal = null;
			Object.assign(this, to);
		}
		this.wake();
	}
	/** Nearer or farther, with the land under a point of the frame staying under it. */
	zoom(by: number, at = { x: this.middle, y: this.eye }, smooth = false) {
		const now = this.goal && smooth ? this.goal : this;
		const k = clamp(now.k * by, this.farthest, NEAREST);
		const [a, b] = [this.land.fit * now.k, this.land.fit * k];
		const x = now.x + (at.x - this.middle) * (1 / a - 1 / b);
		const y = now.y + ((at.y - this.eye) / this.land.flat) * (1 / a - 1 / b);
		this.go(x, y, { smooth, k });
	}
	private pan(dx: number, dy: number) {
		this.goal = null;
		const sx = this.scale;
		const sy = sx * this.land.flat;
		// What is already pulled past an edge comes back before the land moves.
		const pull = this.held ? this.over : { x: 0, y: 0 };
		const [x, y] = [this.x - (dx + pull.x) / sx, this.y - (dy + pull.y) / sy];
		const to = this.within(x, y, this.k);
		if (this.held) this.over = { x: clamp((to.x - x) * sx, -180, 180), y: clamp((to.y - y) * sy, -180, 180) };
		Object.assign(this, to);
	}

	/** Pans by hand, or with a trackpad. */
	move(dx: number, dy: number) {
		this.pan(dx, dy);
		this.wake();
	}

	down(e: PointerEvent) {
		if (!this.hands.size) {
			this.dragged = false;
			this.from = { x: e.clientX, y: e.clientY };
		} else this.dragged = true;
		this.goal = null;
		this.speed = { x: 0, y: 0 };
		this.hands.set(e.pointerId, { x: e.clientX, y: e.clientY, t: e.timeStamp });
	}
	/** Whether the press has just become a drag: from here on, it keeps the pointer. */
	drag(e: PointerEvent, box: DOMRect): boolean {
		const hand = this.hands.get(e.pointerId);
		if (!hand) return false;
		let began = false;
		if (!this.dragged) {
			if (Math.hypot(e.clientX - this.from.x, e.clientY - this.from.y) < TAP) return false;
			this.dragged = began = true;
			// It starts from here: the land doesn't jump the distance that told a drag from a tap.
			Object.assign(hand, { x: e.clientX, y: e.clientY, t: e.timeStamp });
			return began;
		}
		const all = [...this.hands.values()];
		const [dx, dy] = [e.clientX - hand.x, e.clientY - hand.y];
		if (all.length === 1) {
			this.pan(dx, dy);
			const dt = Math.max(1, e.timeStamp - hand.t);
			const mix = Math.min(1, dt / 40);
			this.speed.x += (dx / dt - this.speed.x) * mix;
			this.speed.y += (dy / dt - this.speed.y) * mix;
		} else {
			const other = all.find((o) => o !== hand)!;
			const was = Math.hypot(hand.x - other.x, hand.y - other.y);
			const is = Math.hypot(e.clientX - other.x, e.clientY - other.y);
			this.pan(dx / 2, dy / 2);
			if (was > 8) this.zoom(is / was, { x: (e.clientX + other.x) / 2 - box.x, y: (e.clientY + other.y) / 2 - box.y });
		}
		Object.assign(hand, { x: e.clientX, y: e.clientY, t: e.timeStamp });
		this.wake();
		return began;
	}
	up(e: PointerEvent) {
		const hand = this.hands.get(e.pointerId);
		if (!hand) return;
		this.hands.delete(e.pointerId);
		this.left = e.timeStamp;
		// Held still before letting go, or the end of a pinch: it stays where it is.
		if (this.hands.size || e.timeStamp - hand.t > 60 || reducedMotion) this.speed = { x: 0, y: 0 };
		this.wake();
	}

	/** The click that ends a drag isn't a tap. */
	drop(e: MouseEvent): boolean {
		return this.dragged && e.timeStamp - this.left < 400;
	}

	wake() {
		if (this.raf) return;
		this.last = 0;
		this.raf = requestAnimationFrame(this.tick);
	}
	private tick = (now: number) => {
		this.raf = 0;
		const ms = this.last ? Math.min(50, now - this.last) : 16;
		this.last = now;
		let more = false;
		if (this.goal) {
			const t = 1 - Math.exp(-ms / 95);
			const { x, y, k } = this.goal;
			const s = this.scale;
			if (Math.hypot((x - this.x) * s, (y - this.y) * s) < 0.4 && Math.abs(k - this.k) < 0.002) {
				Object.assign(this, this.goal);
				this.goal = null;
			} else {
				this.x += (x - this.x) * t;
				this.y += (y - this.y) * t;
				this.k += (k - this.k) * t;
				more = true;
			}
		} else if (!this.held && Math.hypot(this.speed.x, this.speed.y) > 0.02) {
			this.pan(this.speed.x * ms, this.speed.y * ms);
			const slow = Math.exp(-ms / 260);
			this.speed.x *= slow;
			this.speed.y *= slow;
			more = true;
		}
		if (!this.held && (this.over.x || this.over.y)) {
			const t = reducedMotion ? 0 : Math.exp(-ms / 90);
			this.over.x = Math.abs(this.over.x * t) < 0.4 ? 0 : this.over.x * t;
			this.over.y = Math.abs(this.over.y * t) < 0.4 ? 0 : this.over.y * t;
			more = true;
		}
		this.draw();
		if (more && !this.raf) this.raf = requestAnimationFrame(this.tick);
	};
	stop() {
		cancelAnimationFrame(this.raf);
		this.raf = -1;
	}
}
