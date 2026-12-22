// Where the hexes go on the drawing. The grid is the engine's (api/games/neve/hex.go):
// pointy-top hexes, row 0 is the south and is drawn at the bottom, and odd rows sit half a
// hex to the right.

/** From the center of a hex to a corner, in the drawing's units. */
export const R = 30;
export const W = R * Math.sqrt(3);
const ROW = R * 1.5;

export function center(x: number, y: number, rows: number): { cx: number; cy: number } {
	return { cx: W * (x + 0.5 + (y & 1 ? 0.5 : 0)), cy: ROW * (rows - 1 - y) + R };
}

export const width = (cols: number) => W * (cols + 0.5);
export const height = (rows: number) => ROW * (rows - 1) + R * 2;

/** A hex's outline around 0,0, a hair smaller than its cell. */
export function outline(r = R): string {
	const pts: string[] = [];
	for (let i = 0; i < 6; i++) {
		const a = (Math.PI / 3) * i - Math.PI / 2;
		pts.push(`${(r * Math.cos(a)).toFixed(2)},${(r * Math.sin(a)).toFixed(2)}`);
	}
	return pts.join(' ');
}

export const key = (x: number, y: number) => `${x},${y}`;

export function dist(ax: number, ay: number, bx: number, by: number): number {
	const aq = ax - (ay - (ay & 1)) / 2;
	const bq = bx - (by - (by & 1)) / 2;
	const dq = aq - bq;
	const dr = ay - by;
	return (Math.abs(dq) + Math.abs(dr) + Math.abs(dq + dr)) / 2;
}

/** The neighbor in a direction, for moving with the arrow keys. */
export function next(x: number, y: number, dir: 'cima' | 'baixo' | 'esquerda' | 'direita'): [number, number] {
	switch (dir) {
		case 'esquerda':
			return [x - 1, y];
		case 'direita':
			return [x + 1, y];
		case 'cima':
			return [x, y + 1];
		case 'baixo':
			return [x, y - 1];
	}
}
