// What makes a set, on the phone: the same rules as the server's (api/games/pipas/sets.go),
// so a play can be put together, and checked, before it is sent. The server has the last word.
import { MAX_N, MIN_SET, suits, type Face, type Kind, type Suit, type Tile } from './types';

export interface Line {
	kind: Kind;
	/** In reading order. */
	tiles: Tile[];
	faces: Face[];
}

const isWind = (t: Tile) => t.s === 'wind';
export const points = (l: Line) => l.faces.reduce((n, f) => n + f.n, 0);

/** Lays tiles out as a set, or null when they don't make one. Their order doesn't matter. */
export function arrange(tiles: Tile[]): Line | null {
	if (tiles.length < MIN_SET) return null;
	const run = arrangeRun(tiles);
	const flock = arrangeFlock(tiles);
	// One kite and two winds make both: the one worth more counts.
	if (run && (!flock || points(run) >= points(flock))) return run;
	return flock;
}

function arrangeRun(tiles: Tile[]): Line | null {
	const kites = tiles.filter((t) => !isWind(t)).sort((a, b) => a.n - b.n);
	const winds = tiles.filter(isWind);
	if (!kites.length || tiles.length > MAX_N) return null;
	const suit = kites[0].s as Suit;
	if (kites.some((k, i) => k.s !== suit || (i > 0 && k.n === kites[i - 1].n))) return null;
	let lo = kites[0].n;
	let hi = kites[kites.length - 1].n;
	const spare = winds.length - (hi - lo + 1 - kites.length);
	if (spare < 0) return null;
	// The winds no gap needs make the run longer: up first, then down.
	const up = Math.min(spare, MAX_N - hi);
	hi += up;
	lo -= spare - up;
	const line: Line = { kind: 'run', tiles: [], faces: [] };
	for (let n = lo; n <= hi; n++) {
		line.faces.push({ s: suit, n });
		line.tiles.push(kites[0]?.n === n ? kites.shift()! : winds.shift()!);
	}
	return line;
}

function arrangeFlock(tiles: Tile[]): Line | null {
	const kites = tiles.filter((t) => !isWind(t));
	const winds = tiles.filter(isWind);
	if (!kites.length || tiles.length > suits.length) return null;
	const n = kites[0].n;
	if (kites.some((k, i) => k.n !== n || kites.findIndex((o) => o.s === k.s) !== i)) return null;
	const line: Line = { kind: 'flock', tiles: [], faces: [] };
	for (const s of suits) {
		const tile = kites.find((k) => k.s === s) ?? winds.shift();
		if (!tile) continue;
		line.tiles.push(tile);
		line.faces.push({ s, n });
	}
	return line;
}

/**
 * Whether tiles could still become a set with more of them: one color with no number twice,
 * or one number with no color twice.
 */
export function couldBe(tiles: Tile[]): Kind | null {
	const kites = tiles.filter((t) => !isWind(t));
	const winds = tiles.length - kites.length;
	if (!kites.length) return tiles.length < 3 ? 'run' : null;
	const distinct = (key: (t: Tile) => unknown) => new Set(kites.map(key)).size === kites.length;
	const one = (key: (t: Tile) => unknown) => new Set(kites.map(key)).size === 1;
	if (one((t) => t.s) && distinct((t) => t.n) && tiles.length <= MAX_N) return 'run';
	if (one((t) => t.n) && distinct((t) => t.s) && kites.length + winds <= suits.length) return 'flock';
	return null;
}

/** The order to show an unfinished group in. */
export function inOrder(tiles: Tile[]): Tile[] {
	const line = arrange(tiles);
	if (line) return line.tiles;
	const rank = (t: Tile) => (isWind(t) ? 99 : t.n * 10 + suits.indexOf(t.s as Suit));
	return [...tiles].sort((a, b) => rank(a) - rank(b));
}

/**
 * Splits tiles of one color into two runs, when some of them repeat: dropping a 5 on
 * 3-4-5-6-7 makes 3-4-5 and 5-6-7. Null when there is no way.
 */
export function splitInTwo(old: Tile[], added: Tile[]): [Tile[], Tile[]] | null {
	const line = arrange(old);
	if (line?.kind !== 'run') return null;
	let best: [Tile[], Tile[]] | null = null;
	let gap = Infinity;
	for (let cut = 1; cut < line.tiles.length; cut++) {
		const left = line.tiles.slice(0, cut);
		const right = line.tiles.slice(cut);
		for (const [a, b] of [
			[[...left, ...added], right],
			[left, [...added, ...right]]
		]) {
			const uneven = Math.abs(a.length - b.length);
			if (uneven < gap && arrange(a) && arrange(b)) {
				best = [a, b];
				gap = uneven;
			}
		}
	}
	return best;
}

/** The longest set the hand makes around one of its kites, without spending winds. */
export function lineWith(hand: Tile[], t: Tile): number[] | null {
	if (isWind(t)) return null;
	const run = [t];
	for (const step of [-1, 1])
		for (let n = t.n + step; ; n += step) {
			const next = hand.find((x) => x.s === t.s && x.n === n);
			if (!next) break;
			run.push(next);
		}
	const flock = suits.map((s) => (s === t.s ? t : hand.find((x) => x.s === s && x.n === t.n))).filter((x) => !!x);
	const best = run.length >= flock.length ? run : flock;
	return best.length >= MIN_SET ? best.map((x) => x.id) : null;
}
