// Where each of the 40 spaces sits on the 3D board, in board pixels. The ring is the
// classic one: four 150px corners and nine 96px spaces per side, inside a wooden frame.

export const FRAME = 18;
export const CORNER = 150;
export const EDGE = 96;
export const RING = 2 * CORNER + 9 * EDGE; // 1164
export const SIZE = RING + 2 * FRAME; // 1200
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

/** Where a building stands on space i: next to the color band, near the inner edge. */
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
