// Where each of the 40 spaces sits on the 3D board, in board pixels. The ring is the
// classic one: four corners and nine 96px spaces per side, inside a wooden frame. A
// space is deep enough for two zones that never meet: the constructions next to the
// color band, the pawns in the outer part.

export const FRAME = 18;
export const CORNER = 174;
export const EDGE = 96;
export const RING = 2 * CORNER + 9 * EDGE; // 1212
export const SIZE = RING + 2 * FRAME; // 1248
/** The map in the middle: a square from CENTER_AT, CENTER_SIZE wide. */
export const CENTER_AT = FRAME + CORNER;
export const CENTER_SIZE = RING - 2 * CORNER; // 864
/** The map is drawn 744 wide and scaled to fit. */
export const MAP_SCALE = CENTER_SIZE / 744;

export type Side = 'bottom' | 'left' | 'top' | 'right' | 'corner';

export interface Rect {
	x: number;
	y: number;
	w: number;
	h: number;
	side: Side;
}

export function rect(i: number): Rect {
	const far = FRAME + RING - CORNER;
	if (i === 0) return { x: far, y: far, w: CORNER, h: CORNER, side: 'corner' };
	if (i < 10) return { x: far - i * EDGE, y: far, w: EDGE, h: CORNER, side: 'bottom' };
	if (i === 10) return { x: FRAME, y: far, w: CORNER, h: CORNER, side: 'corner' };
	if (i < 20)
		return {
			x: FRAME,
			y: far - (i - 10) * EDGE,
			w: CORNER,
			h: EDGE,
			side: 'left'
		};
	if (i === 20) return { x: FRAME, y: FRAME, w: CORNER, h: CORNER, side: 'corner' };
	if (i < 30)
		return {
			x: FRAME + CORNER + (i - 21) * EDGE,
			y: FRAME,
			w: EDGE,
			h: CORNER,
			side: 'top'
		};
	if (i === 30) return { x: far, y: FRAME, w: CORNER, h: CORNER, side: 'corner' };
	return {
		x: far,
		y: FRAME + CORNER + (i - 31) * EDGE,
		w: CORNER,
		h: EDGE,
		side: 'right'
	};
}

export function center(i: number): [number, number] {
	const r = rect(i);
	return [r.x + r.w / 2, r.y + r.h / 2];
}

/** Footprint of a building by level (w, d), as in Building.svelte. */
const FOOT = [
	[0, 0],
	[26, 22],
	[30, 26],
	[32, 28],
	[34, 34]
];

/** Where a building stands on space i: next to the color band, near the inner edge, at
 * most BUILT deep. */
export function buildingAt(i: number, level: number): [number, number] {
	const r = rect(i);
	const [w, d] = FOOT[level];
	switch (r.side) {
		case 'bottom':
			return [r.x + r.w - w - 8, r.y + 32];
		case 'top':
			return [r.x + 8, r.y + r.h - 32 - d];
		case 'left':
			return [r.x + r.w - 32 - w, r.y + r.h - d - 8];
		default:
			return [r.x + 32, r.y + 8];
	}
}

/** How deep into a space (from its inner edge) the tallest construction reaches. */
export const BUILT = 66;
/** A pawn stands at least this upright (degrees from the board), so it leans back over
 * at most 82 × cos(55°) ≈ 47px: it never reaches into the constructions. */
export const PAWN_LEAN = 55;
const LEAN_REACH = 47;
/** The first row of pawns, from the inner edge: past the constructions and the lean. */
const PAWN_ROW = BUILT + LEAN_REACH + 7; // 120
const ROW_GAP = 34;
const COLUMN_GAP = 30;

/** Where the pawn of seat k (of n) stands on space i. On the bottom and top, three to a row
 * in the outer part of the space; on the left and right, two to a row from the space's lower
 * edge up, since a pawn leans back over what is above it on screen: higher, it would seem to
 * stand on the next space. On a corner, around the middle. The viewer's own pawn (seat mine,
 * -1 when they don't play) takes the place in front, so nobody hides it. */
export function pawnAt(i: number, k: number, n = 1, mine = -1): [number, number] {
	const r = rect(i);
	const sideways = r.side === 'left' || r.side === 'right';
	// The front place is in the last row where rows go toward the viewer.
	const front = mine < 0 ? -1 : r.side === 'corner' || r.side === 'bottom' ? (n > 3 ? n - 1 : mine) : 0;
	const slot = k === mine ? front : k === front ? mine : k;
	if (sideways) {
		const v = PAWN_ROW + (slot % 2) * ROW_GAP;
		return [r.side === 'left' ? r.x + r.w - v : r.x + v, r.y + r.h - 18 - Math.floor(slot / 2) * 28];
	}
	const u = ((slot % 3) - 1) * COLUMN_GAP; // across the space
	const row = Math.floor(slot / 3);
	if (r.side === 'corner') {
		const [x, y] = center(i);
		return [x + u, y + (row - 0.5) * ROW_GAP];
	}
	const v = PAWN_ROW + row * ROW_GAP; // depth from the inner edge
	return r.side === 'bottom' ? [r.x + r.w / 2 + u, r.y + v] : [r.x + r.w / 2 - u, r.y + r.h - v];
}

// ---------- the camera's view of the whole board ----------

/** How far the eye is, in board pixels, on both boards. */
export const PERSP = 1700;

/** The view that fits the whole board between the pills above it and the buttons below, on
 * a stage w × h whose point focusY (0..1 from the top) the camera looks at: the zoom, and
 * how far toward the viewer from the board's middle to look. The near half takes more of the
 * screen than the far one, so looking at the middle would waste a short stage. */
export function fitView(w: number, h: number, tilt: number, focusY: number): { z: number; near: number } {
	const t = (tilt * Math.PI) / 180;
	const half = SIZE / 2;
	const top = Math.min(100, h * 0.3);
	const bottom = h - (h > 380 ? 66 : 20);
	/** On screen at zoom 1, down from the point looked at: a point v toward the viewer. */
	const down = (v: number) => (PERSP * v * Math.cos(t)) / (PERSP - v * Math.sin(t));
	let [lo, hi, near, z] = [-half, half, 0, 1];
	for (let k = 0; k < 24; k++) {
		near = (lo + hi) / 2;
		const [a, b] = [down(-half - near), down(half - near)];
		const wide = ((SIZE + 30) * PERSP) / (PERSP - (half - near) * Math.sin(t));
		z = Math.min(w / wide, (bottom - top) / (b - a));
		// Too low on the stage: look nearer, and the board goes up.
		if (focusY * h + (z * (a + b)) / 2 > (top + bottom) / 2) lo = near;
		else hi = near;
	}
	return { z, near };
}
