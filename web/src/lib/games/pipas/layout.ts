// Where everything goes. Pure arithmetic: from the size of the screen to boxes for the
// panels and a spot for every kite, so the screen only has to draw (and move) them.

export interface Box {
	x: number;
	y: number;
	w: number;
	h: number;
}
/** A tile's center, width and tilt in degrees. Tiles are TALL times as high as wide. */
export interface Spot {
	x: number;
	y: number;
	k: number;
	r?: number;
}
export const TALL = 1.12;

// ---- The screen ----

export interface Geo {
	/** Panels side by side at the bottom: computers, tablets and phones lying down. */
	wide: boolean;
	short: boolean;
	head: Box;
	seats: Box;
	/** Where the sets fly, and the strip under them where a new one starts. */
	sky: Box;
	strip: Box;
	/** The edge of my roof: everything below it is the panel with my hand. */
	roof: number;
	/** The clothesline with the face-up kites, and the basket. */
	line: Box;
	pegs: Spot[];
	basket: Box;
	status: Box;
	hand: Box;
	actions: Box;
	grid: Grid;
	/** The biggest a tile may be in the sky. */
	most: number;
}

/**
 * The hand: rows and columns for n kites across w. Two rows while a finger fits in every
 * cell (44), then more of them; and smaller kites only when the hand would take the place of
 * the sky (room).
 */
function handGrid(n: number, w: number, big: number, room: number) {
	const fit = (cols: number) => {
		const cell = Math.min(w / cols, big);
		const k = cell - (big > 56 ? 8 : 5);
		return { cols, rows: Math.max(2, Math.ceil(n / cols)), cell, k, row: Math.max(Math.min(44, cell), k * TALL + 2) };
	};
	let cols = Math.min(Math.max(5, Math.floor(w / 44)), Math.max(7, Math.ceil(n / 2)));
	let grid = fit(cols);
	while (grid.rows * grid.row > room && w / (cols + 1) >= 34) grid = fit(++cols);
	return grid;
}
export type Grid = ReturnType<typeof handGrid>;

/** What the notch and the system's bars take from each side. */
export interface Safe {
	top: number;
	bottom: number;
	left: number;
	right: number;
}

export function geometry(W: number, H: number, safe: Safe, n: number, varal: number): Geo {
	const g = panels(W - safe.left - safe.right, H, safe, n, varal);
	// A phone lying down has its notch on one side.
	const aside = <T extends { x: number }>(b: T): T => ({ ...b, x: b.x + safe.left });
	for (const k of ['head', 'seats', 'sky', 'strip', 'line', 'basket', 'status', 'hand', 'actions'] as const) g[k] = aside(g[k]);
	g.pegs = g.pegs.map(aside);
	return g;
}

function panels(W: number, H: number, safe: Safe, n: number, varal: number): Geo {
	const room = H - safe.top - safe.bottom;
	const wide = W >= 900 || (W > H && room < 560);
	const short = room < (wide ? 560 : 640);
	if (wide && short) return lying(W, H, safe, n, varal);
	const bottom = H - safe.bottom;
	if (wide) {
		const side = Math.min(340, Math.max(270, W * 0.23));
		const grid = handGrid(n, W - side * 2 - 24, 64, room * 0.3);
		const head: Box = { x: 0, y: safe.top, w: W, h: 76 };
		const hand: Box = { x: side + 12, y: 0, w: W - side * 2 - 24, h: grid.rows * grid.row + 8 };
		hand.y = bottom - hand.h - 16;
		const status: Box = { x: hand.x, y: hand.y - 34, w: hand.w, h: 34 };
		const roof = status.y - 12;
		const k = Math.min(56, (side - 120) / Math.max(1, varal) - 6);
		const basket: Box = { x: side - 92, y: roof + (bottom - roof) / 2 - 34, w: 80, h: 70 };
		const line: Box = { x: 16, y: roof + (bottom - roof) / 2 - k * 0.75, w: basket.x - 24, h: k * 1.5 };
		const strip: Box = { x: side, y: roof - 74, w: W - side * 2, h: 62 };
		const sky: Box = { x: 20, y: head.y + head.h, w: W - 40, h: strip.y - head.y - head.h - 4 };
		return { wide, short, head, seats: { x: 200, y: head.y + 7, w: W - 400, h: head.h - 8 }, sky, strip, roof, line, pegs: pegs(line, varal, k), basket, status, hand, actions: { x: W - side + 8, y: roof + 12, w: side - 24, h: bottom - roof - 24 }, grid, most: W >= 1200 && room >= 760 ? 68 : 58 };
	}
	const grid = handGrid(n, W - 12, W > 560 ? 62 : short ? 48 : 53, room * 0.28);
	const head: Box = { x: 0, y: safe.top, w: W, h: short ? 46 : 52 };
	const seats: Box = { x: 4, y: head.y + head.h + 3, w: W - 8, h: short ? 50 : 58 };
	const actions: Box = { x: 10, y: bottom - (short ? 54 : 60), w: W - 20, h: 48 };
	const hand: Box = { x: 6, y: 0, w: W - 12, h: grid.rows * grid.row + (short ? 2 : 6) };
	hand.y = actions.y - hand.h - (short ? 2 : 6);
	const status: Box = { x: 12, y: hand.y - (short ? 26 : 32), w: W - 24, h: short ? 26 : 32 };
	const roof = status.y - 3;
	const k = short ? 40 : W > 560 ? 52 : 45;
	const basket: Box = { x: W - 86, y: roof - (short ? 56 : 64), w: 74, h: 65 };
	const line: Box = { x: 10, y: roof - k * 1.36 - (short ? 2 : 8), w: basket.x - 22, h: k * 1.36 };
	const strip: Box = { x: 10, y: line.y - (short ? 34 : 46), w: W - 20, h: short ? 34 : 42 };
	const sky: Box = { x: 5, y: seats.y + seats.h + 2, w: W - 10, h: strip.y - seats.y - seats.h - 4 };
	return { wide, short, head, seats, sky, strip, roof, line, pegs: pegs(line, varal, k), basket, status, hand, actions, grid, most: W > 560 ? 54 : 46 };
}

/** A phone lying down: the line, the place for a new set and the basket share one row. */
function lying(W: number, H: number, safe: Safe, n: number, varal: number): Geo {
	const bottom = H - safe.bottom;
	const right = Math.min(200, Math.max(138, W * 0.21));
	const grid = handGrid(n, W - right - 26, 48, (H - safe.top - safe.bottom) * 0.36);
	const head: Box = { x: 0, y: safe.top, w: W, h: 52 };
	const hand: Box = { x: 10, y: 0, w: W - right - 26, h: grid.rows * grid.row + 4 };
	hand.y = bottom - hand.h - 4;
	const status: Box = { x: 14, y: hand.y - 24, w: hand.w - 4, h: 24 };
	const roof = status.y - 3;
	const basket: Box = { x: W - 78, y: roof - 52, w: 62, h: 54 };
	const line: Box = { x: 12, y: roof - 51, w: varal * 42 + 24, h: 48 };
	const from = varal ? line.x + line.w + 10 : 12;
	const strip: Box = { x: from, y: roof - 48, w: basket.x - from - 12, h: 44 };
	const sky: Box = { x: 8, y: head.y + head.h, w: W - 16, h: strip.y - head.y - head.h - 6 };
	return { wide: true, short: true, head, seats: { x: 158, y: head.y + 5, w: W - 306, h: head.h - 5 }, sky, strip, roof, line, pegs: pegs(line, varal, 34), basket, status, hand, actions: { x: W - right - 4, y: roof + 8, w: right - 6, h: bottom - roof - 12 }, grid, most: 44 };
}

/** The face-up kites on their line, which sags in the middle. */
function pegs(line: Box, n: number, k: number): Spot[] {
	const gap = Math.min((line.w - 20) / Math.max(1, n), k * 1.75);
	const from = line.x + line.w / 2 - (gap * (n - 1)) / 2;
	return Array.from({ length: n }, (_, i) => {
		const x = from + i * gap;
		return { x, y: line.y + sag(line, x) + k * 0.6, k };
	});
}
export const sag = (line: Box, x: number) => 4 + 9 * Math.sin(Math.PI * Math.min(1, Math.max(0, (x - line.x) / line.w)));

export function handSpots(n: number, box: Box, g: Grid): Spot[] {
	const rows = Math.max(1, Math.ceil(n / g.cols));
	const top = box.y + (box.h - rows * g.row) / 2;
	// Full rows, only that the last one never has a lonely kite or two.
	const tail = rows > 1 ? Math.max(3, n - (rows - 1) * g.cols) : n;
	const spots: Spot[] = [];
	for (let r = 0, left = n; left > 0; r++) {
		const inRow = r === rows - 1 ? left : Math.min(g.cols, left - tail);
		for (let i = 0; i < inRow; i++) spots.push({ x: box.x + box.w / 2 + (i - (inRow - 1) / 2) * g.cell, y: top + (r + 0.5) * g.row, k: g.k });
		left -= inRow;
	}
	return spots;
}

/** Where the other players sit: evenly across their row. */
export function seatSpot(i: number, n: number, box: Box): Spot {
	const w = Math.min(box.w / n, 150);
	return { x: box.x + box.w / 2 + (i - (n - 1) / 2) * w, y: box.y + box.h * 0.4, k: 16 };
}

// ---- The sky ----

export interface Placed {
	/** Center and size of the whole set. */
	x: number;
	y: number;
	w: number;
	h: number;
	k: number;
	spots: Spot[];
	/** Where a ride goes. */
	ride?: Spot;
}
export interface Wants {
	key: string;
	n: number;
	run: boolean;
	ride: boolean;
}
export interface Pack {
	k: number;
	/** Crowded: the sets closer together. */
	tight: boolean;
	rows: string[][];
	at: Map<string, Placed>;
}

const STEP = 0.98; // a tile to the next, in tile widths
/** Around a set, between sets and the least a row takes, in tile widths. */
interface Air {
	pad: number;
	gap: number;
	row: number;
}
const roomy: Air = { pad: 0.16, gap: 0.36, row: TALL + 0.36 };
// A crowded sky gives up the air between the sets first, so the kites shrink less.
const close: Air = { pad: 0.09, gap: 0.24, row: TALL + 0.2 };
const CROWDED = 32;

const widthOf = (s: Wants, k: number, air: Air) => ((s.n + (s.ride ? 1.12 : 0)) * STEP + 2 * air.pad) * k;

/**
 * Places the sets in centered rows, with the biggest tiles that let them all fit. A set stays
 * in the row it was in (before) for as long as that works, so the sky doesn't jump around
 * when someone plays.
 */
export function packSky(sets: Wants[], box: Box, most: number, before?: Pack): Pack {
	const by = new Map(sets.map((s) => [s.key, s]));
	const rowW = (row: string[], k: number, air: Air) => row.reduce((w, key) => w + widthOf(by.get(key)!, k, air), 0) + air.gap * k * (row.length - 1);

	function flow(k: number, air: Air, w = box.w): string[][] {
		const rows: string[][] = [];
		for (const s of sets) {
			const last = rows[rows.length - 1];
			if (last && rowW([...last, s.key], k, air) <= w) last.push(s.key);
			else rows.push([s.key]);
		}
		return rows;
	}
	/** The same number of rows, as even as they get: no lone set under a full row. */
	function even(rows: string[][], k: number, air: Air): string[][] {
		let [no, yes] = [0, box.w];
		while (yes - no > k / 2) {
			const w = (no + yes) / 2;
			const t = flow(k, air, w);
			if (t.length === rows.length) [yes, rows] = [w, t];
			else no = w;
		}
		return rows;
	}
	const fits = (rows: string[][], k: number, air: Air) => rows.length * air.row * k <= box.h && rows.every((r) => rowW(r, k, air) <= box.w);
	function biggest(air: Air) {
		let k = Math.floor(most);
		let rows = flow(k, air);
		while (k > 18 && !fits(rows, k, air)) rows = flow(--k, air);
		return { k, rows: even(rows, k, air), air };
	}

	let best = biggest(roomy);
	if (best.k < Math.min(CROWDED, most)) best = biggest(close);

	if (before) {
		const same = Math.min(before.k, Math.floor(most));
		const air = before.tight ? close : roomy;
		const kept = before.rows.map((r) => r.filter((key) => by.has(key)));
		const known = new Set(kept.flat());
		const homeless = sets.filter((s) => !known.has(s.key)).map((s) => s.key);
		for (const r of kept) while (r.length > 1 && rowW(r, same, air) > box.w) homeless.unshift(r.pop()!);
		for (const key of homeless) {
			const open = kept.filter((r) => rowW([...r, key], same, air) <= box.w);
			// The emptiest row that takes it; the first one in a tie.
			const home = open.sort((a, b) => rowW(a, same, air) - rowW(b, same, air))[0];
			if (home && (kept.length * air.row * same > box.h - air.row * same || home.length < 2)) home.push(key);
			else if (home && rowW(home, same, air) < box.w * 0.6) home.push(key);
			else kept.push([key]);
		}
		const stay = kept.filter((r) => r.length);
		// Start over only when it no longer fits, or when everything could be a good bit bigger.
		if (fits(stay, same, air) && best.k < same * 1.16) best = { k: same, rows: stay, air };
	}
	const { k, rows, air } = best;

	const at = new Map<string, Placed>();
	const h = Math.min(k * (TALL + 0.8), box.h / Math.max(1, rows.length));
	const airy = h > k * (TALL + 0.45) ? 1 : 0.35;
	// A little above the middle: the town is below.
	let y = box.y + Math.max(0, (box.h - rows.length * h) * 0.44) + h * 0.46;
	for (const row of rows) {
		let x = box.x + (box.w - rowW(row, k, air)) / 2;
		for (const key of row) {
			const s = by.get(key)!;
			const w = widthOf(s, k, air);
			const n = s.n + (s.ride ? 1 : 0);
			const spot = (i: number, extra = 0): Spot => {
				const sx = x + (air.pad + (i + 0.5 + extra) * STEP) * k;
				// A run hangs in a light arc, like kites on one line; a flock is a loose bunch.
				if (s.run) return { x: sx, y: y - airy * k * 0.12 * (Math.sin((Math.PI * (i + 0.5)) / n) - 0.5), k, r: airy * (i - (n - 1) / 2) * 1.8 };
				return { x: sx, y: y + airy * k * [0.05, -0.06, 0.03, -0.04][i % 4], k, r: airy * [-4, 2.5, -2, 4][i % 4] };
			};
			at.set(key, { x: x + w / 2, y, w, h: k * TALL, k, spots: Array.from({ length: s.n }, (_, i) => spot(i)), ride: s.ride ? spot(s.n, 0.12) : undefined });
			x += w + air.gap * k;
		}
		y += h;
	}
	return { k, tight: air === close, rows, at };
}

/**
 * Sets get new names when the server takes a play in: this gives each one the place of the
 * set it came from, the one it shares most kites with.
 */
export function rename(pack: Pack, old: { key: string; ids: number[] }[], now: { key: string; ids: number[] }[]): Pack {
	const names = new Set(now.map((s) => s.key));
	const free = old.filter((o) => !names.has(o.key));
	const to = new Map<string, string>();
	for (const s of now) {
		if (old.some((o) => o.key === s.key)) continue;
		const shared = (o: { ids: number[] }) => o.ids.filter((id) => s.ids.includes(id)).length;
		const from = free.filter((o) => !to.has(o.key) && shared(o) > 0).sort((a, b) => shared(b) - shared(a))[0];
		if (from) to.set(from.key, s.key);
	}
	return { ...pack, rows: pack.rows.map((r) => r.map((key) => to.get(key) ?? key)) };
}

/** The spot closest to a point, if any is within reach. */
export function nearest<T extends { x: number; y: number }>(spots: T[], x: number, y: number, reach: number): T | null {
	let best: T | null = null;
	let d = reach;
	for (const s of spots) {
		const far = Math.hypot(s.x - x, s.y - y);
		if (far < d) {
			best = s;
			d = far;
		}
	}
	return best;
}
