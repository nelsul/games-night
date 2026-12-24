// How everyone stands in a fight: heroes on the left, creatures on the right, in two rows each.
// The front row is near the middle; the back row is behind it, a little higher and smaller.
// Everything here is in pixels of the stage, and knows nothing of how it is drawn.
import { congelado, modelo } from '../figuras/quem';
import type { Row } from '../types';

/** Meters of those whose model isn't here, or says too little: next to a hero of 1.55. */
const TALL: Record<string, number> = { fogo_fatuo: 0.95, eco_da_bruma: 1.6, coracao_da_invernia: 1.4 };
const HERO = 1.55;
const tallOf = (def: string) => modelo(def)?.medida?.y[1] ?? modelo(def)?.alto ?? TALL[def] ?? HERO;
/** How tall a creature is next to a grown hero. */
export const sizeOf = (def: string) => (congelado(def) ? 1 : Math.max(0.42, tallOf(def) / HERO));

/** Creatures with nothing to stand on: they float a little above their shadow. */
const HOVERS = new Set(['coracao_da_invernia', 'fogo_fatuo', 'eco_da_bruma']);
export const hovers = (def: string) => HOVERS.has(def);

/** Somebody to be placed. */
export interface Quem {
	key: string;
	side: 'heroi' | 'inimigo';
	row: Row;
	/** Meters: how tall, and how far they go to their back and to their front. */
	alto: number;
	fundo: number;
	frente: number;
	/** One of the great ones, alone against everybody. */
	grande?: boolean;
}
export interface Posto {
	/** The middle of the feet, from the stage's left and top. */
	x: number;
	y: number;
	/** How much smaller than life next to the others, when there is no room for all of it. */
	size: number;
	/** What it takes of the stage, standing. */
	w: number;
	h: number;
}
export interface Medidas {
	/** Pixels of a meter for whoever has their feet at `ref`. */
	ppm: number;
	ref: number;
	postos: Map<string, Posto>;
}

/** Heights of the feet in a row, in parts of the stage, for one, two, three and more. */
const FRONT = [[0.84], [0.95, 0.75], [0.97, 0.83, 0.7], [0.98, 0.88, 0.78, 0.68]];
const BACK = [[0.7], [0.79, 0.62], [0.84, 0.71, 0.58], [0.86, 0.76, 0.66, 0.56]];
/** Where the eye is, over the stage (cena.ts has the same): who is further back is smaller by it. */
const EYE = 0.35;

/** Where the painted place goes, a square behind everything: its ground begins behind the last row, as far as
 *  the picture still covers what is seen. `end` is where its ground ends, as a part of its height. */
export function pinta(W: number, H: number, area: { top: number; height: number }, end: number): { left: number; top: number; side: number } {
	const side = Math.max(W, H);
	const top = (H - side) / 2;
	const wish = top + side * end - (area.top + area.height * 0.5);
	return { left: (W - side) / 2, top: top - Math.max(0, Math.min(wish, (H + side) / 2 - area.top - area.height)), side };
}

export function arruma(W: number, H: number, all: Quem[]): Medidas {
	const narrow = W < H * 1.15;
	const low = H < 210;
	const hero = low ? Math.min(H * 0.58, W * 0.29) : Math.min(H * (narrow ? 0.4 : 0.44), W * (narrow ? 0.43 : 0.25));
	const ref = H * 0.84;
	const ppm = hero / HERO;
	const at = (y: number) => (y + H * EYE) / (ref + H * EYE);
	const postos = new Map<string, Posto>();
	for (const side of ['heroi', 'inimigo'] as const) {
		const mine = all.filter((q) => q.side === side);
		const alone = mine.length === 1;
		for (const row of ['frente', 'tras'] as const) {
			const line = mine.filter((q) => q.row === row);
			const empty = line.length === mine.length;
			const ys = (row === 'frente' ? FRONT : BACK)[Math.min(line.length, 4) - 1] ?? [];
			line.forEach((q, i) => {
				const f = ys[Math.min(i, ys.length - 1)] ?? 0.8;
				// A low stage has only a strip of ground.
				const y = H * (low ? 0.8 + (f - 0.56) * 0.42 : f);
				const near = f - 0.8;
				let x = row === 'frente' ? (narrow ? 0.34 : 0.375) : narrow ? 0.12 : 0.085;
				// With the front row empty the back one still leaves its corner; the nearest stand further out.
				if (empty && row === 'tras') x += 0.05;
				x -= near * (narrow ? (row === 'frente' ? 0.72 : 0.5) : 0.8);
				// Three or more in a row don't hide behind one another: every other one steps back.
				if (line.length > 2) x += i % 2 ? -0.1 : 0.05;
				if (q.grande) x = narrow ? 0.3 : 0.29;
				else if (alone && row === 'frente') x -= 0.02;
				const k = ppm * at(y);
				const wide = (q.fundo + q.frente) * k;
				// Nobody goes over the middle, nor into the ceiling.
				const room = W * (alone || q.grande ? 0.56 : narrow ? 0.4 : 0.34);
				const size = Math.min(mine.length > 3 ? (narrow ? 0.82 : 0.9) : 1, room / wide, (y - (q.grande ? Math.min(H * 0.3, low ? 88 : 92) : H * (low ? 0 : 0.1))) / (q.alto * k));
				const half = [q.fundo * k * size, q.frente * k * size];
				// Their back stays in the picture.
				const px = Math.max(x * W, half[0] * 0.82 + 4);
				postos.set(q.key, { x: side === 'heroi' ? px : W - px, y, size, w: Math.max(44, half[0] + half[1]), h: Math.max(44, q.alto * k * size) });
			});
		}
	}
	return { ppm, ref, postos };
}

/** Labels that don't cover each other: each one as near as it can be to where it would rather be. */
export interface Rotulo {
	key: string;
	/** Its middle and its foot. */
	x: number;
	y: number;
	w: number;
	h: number;
	/** At the top of the stage, out of the way of a great one's face. */
	alto?: boolean;
}
type Caixa = { l: number; t: number; w: number; h: number };
const common = (a: Caixa, b: Caixa) => Math.max(0, Math.min(a.l + a.w, b.l + b.w) - Math.max(a.l, b.l)) * Math.max(0, Math.min(a.t + a.h, b.t + b.h) - Math.max(a.t, b.t));

/** `faces` are better left in sight. */
export function separa(list: Rotulo[], box: { l: number; r: number; t: number; b: number }, faces: Caixa[] = []): Map<string, { x: number; y: number }> {
	const gap = 4;
	/** One after another, each in the best place that is left. */
	const lay = (order: Rotulo[]) => {
		const put: Caixa[] = [];
		const out = new Map<string, { x: number; y: number }>();
		let total = 0;
		for (const one of order) {
			const pinned = one.alto;
			const cx = (x: number) => Math.min(box.r - one.w / 2, Math.max(box.l + one.w / 2, x));
			const cy = (y: number) => Math.min(box.b, Math.max(box.t + one.h, y));
			const xs = [one.x];
			const ys = [pinned ? box.t + one.h : one.y];
			for (const o of put) {
				xs.push(o.l - gap - one.w / 2, o.l + o.w + gap + one.w / 2);
				ys.push(o.t - gap, o.t + o.h + gap + one.h);
			}
			let best = { x: cx(one.x), y: cy(one.y) };
			let low = Infinity;
			for (const a of xs)
				for (const b of ys) {
					const [x, y] = [cx(a), cy(b)];
					const me = { l: x - one.w / 2, t: y - one.h, w: one.w, h: one.h };
					// Going down, it would cover whom it is about.
					let cost = pinned ? Math.abs(x - one.x) + (y - box.t - one.h) * 20 : Math.abs(x - one.x) * 1.3 + (y > one.y ? (y - one.y) * 3 : one.y - y);
					for (const o of put) cost += common(me, o) * 10;
					for (const o of faces) cost += common(me, o) * 0.02;
					if (cost < low) (low = cost), (best = { x, y });
				}
			total += low;
			put.push({ l: best.x - one.w / 2, t: best.y - one.h, w: one.w, h: one.h });
			out.set(one.key, best);
		}
		return { total, out };
	};
	// Who is nearest first, right over their head; the others go up from there, where there is sky.
	// When that leaves somebody covered, another order may not.
	const near = [...list].sort((a, b) => Number(!!b.alto) - Number(!!a.alto) || b.y - a.y);
	let best = lay(near);
	if (near.length > 2 && near.length < 5) for (const order of orders(near)) {
		const other = lay(order);
		if (other.total < best.total - 1) best = other;
	}
	return best.out;
}
function orders<T>(list: T[]): T[][] {
	return list.length < 2 ? [list] : list.flatMap((x, i) => orders([...list.slice(0, i), ...list.slice(i + 1)]).map((rest) => [x, ...rest]));
}
