// A play being put together on the phone: the sky as the player has it now, what is left in
// their hand, and who rides with the runs that will fly. Every change gives a new draft, so
// undoing is going back to the one before. Nothing here talks to the server.
import { arrange, couldBe, inOrder, points, splitInTwo, type Line } from './sets';
import { FLIGHT_LEN, MIN_SET, type MatchView, type Tile } from './types';

export interface Group {
	/** Stays the same while the group changes, so the screen can follow it. */
	key: string;
	/** The server's id of the set it was, or null for one made this turn. */
	id: number | null;
	tiles: Tile[];
	/** The set it makes, or null while it is unfinished. */
	line: Line | null;
	/** Tiles split off the same set go back together by themselves. */
	from: string;
	/** A tile of the hand that goes along when this run flies away. */
	ride?: Tile;
}

export interface Draft {
	groups: Group[];
	hand: Tile[];
	/** Tiles that were in the sky when the turn began: they can't go to the hand. */
	up: Set<number>;
	/** Whether the player may touch the sets that were already in the sky. */
	free: boolean;
	flight: boolean;
	next: number;
}

export type Target = { group: string } | { ride: string } | 'new' | 'hand';

export function startDraft(view: Pick<MatchView, 'sky' | 'me' | 'options'>, flying: boolean): Draft {
	return {
		groups: view.sky.map((s) => ({
			key: `s${s.id}`,
			id: s.id,
			tiles: s.tiles,
			line: { kind: s.kind, tiles: s.tiles, faces: s.faces },
			from: `s${s.id}`
		})),
		hand: [...view.me.hand],
		up: new Set(view.sky.flatMap((s) => s.tiles.map((t) => t.id))),
		free: flying,
		flight: view.options.flight,
		next: 1
	};
}

const group = (key: string, id: number | null, from: string, tiles: Tile[], ride?: Tile): Group => ({
	key,
	id,
	from,
	ride,
	tiles: inOrder(tiles),
	line: arrange(tiles)
});

export const flies = (g: Group, d: Draft) => d.flight && g.line?.kind === 'run' && g.tiles.length >= FLIGHT_LEN;
/** A set that was in the sky before the player took off: look, don't touch. */
export const locked = (g: Group, d: Draft) => !d.free && g.tiles.some((t) => d.up.has(t.id));

/** What is left of a run after taking tiles out of it: it comes apart at the gaps, if that leaves a whole set. */
function pieces(g: Group, gone: Set<number>): Tile[][] {
	const rest = g.tiles.filter((t) => !gone.has(t.id));
	if (!rest.length) return [];
	if (arrange(rest) || g.line?.kind !== 'run') return [rest];
	const out: Tile[][] = [[]];
	g.line.tiles.forEach((t) => {
		if (!gone.has(t.id)) out[out.length - 1].push(t);
		else if (out[out.length - 1].length) out.push([]);
	});
	const parts = out.filter((p) => p.length);
	return parts.some((p) => arrange(p)) ? parts : [rest];
}

/**
 * Moves tiles, from the hand or the sky, to a group, to a new one, along for a ride or back
 * to the hand. Returns the new draft, or why not.
 */
export function move(d: Draft, ids: number[], to: Target): Draft | { no: string } {
	const moving = new Set(ids);
	const tiles: Tile[] = [];
	for (const t of [...d.hand, ...d.groups.flatMap((g) => [...g.tiles, ...(g.ride ? [g.ride] : [])])])
		if (moving.has(t.id)) tiles.push(t);
	if (!tiles.length) return { no: '' };
	const free = 'Para decolar, use só pipas da sua mão.';
	if (d.groups.some((g) => locked(g, d) && g.tiles.some((t) => moving.has(t.id)))) return { no: free };

	if (to === 'hand' && tiles.some((t) => d.up.has(t.id))) return { no: 'Pipa que já está no céu não volta para a mão.' };
	const target = typeof to === 'object' ? d.groups.find((g) => g.key === ('group' in to ? to.group : to.ride)) : undefined;
	if (typeof to === 'object') {
		if (!target) return { no: '' };
		if (locked(target, d)) return { no: free };
		if ('ride' in to) {
			if (!flies(target, d)) return { no: 'Só uma rabiola que voa leva carona.' };
			if (tiles.length > 1) return { no: 'Cabe só uma pipa de carona.' };
			if (d.up.has(tiles[0].id)) return { no: 'A carona é uma pipa da sua mão.' };
		} else if (tiles.every((t) => target.tiles.some((x) => x.id === t.id))) return { no: '' };
	}

	// Take them from where they are.
	let next = d.next;
	const hand = d.hand.filter((t) => !moving.has(t.id));
	let groups: Group[] = [];
	for (const g of d.groups) {
		const ride = g.ride && !moving.has(g.ride.id) ? g.ride : undefined;
		if (!g.tiles.some((t) => moving.has(t.id))) {
			groups.push(ride === g.ride ? g : { ...g, ride });
			continue;
		}
		const parts = pieces(g, moving);
		// The biggest piece goes on being the same set.
		const main = parts.reduce((best, p, i) => (p.length > parts[best].length ? i : best), 0);
		parts.forEach((p, i) => groups.push(i === main ? group(g.key, g.id, g.from, p, ride) : group(`n${next++}`, null, g.from, p)));
	}

	// Put them where they go.
	if (to === 'hand') hand.push(...tiles);
	else if (to === 'new') {
		if (!couldBe(tiles)) return { no: 'Essas pipas não formam linha.' };
		const key = `n${next++}`;
		groups.push(group(key, null, key, tiles));
	} else if ('ride' in to) {
		groups = groups.map((g) => {
			if (g.key !== to.ride) return g;
			if (g.ride) hand.push(g.ride);
			return { ...g, ride: tiles[0] };
		});
	} else {
		const at = groups.findIndex((g) => g.key === to.group);
		if (at < 0) return { no: '' };
		const g = groups[at];
		const all = [...g.tiles, ...tiles];
		const two = arrange(all) ? null : splitInTwo(g.tiles, tiles);
		if (two) {
			groups.splice(at, 1, group(g.key, g.id, g.from, two[0], g.ride), group(`n${next++}`, null, g.from, two[1]));
		} else if (couldBe(all)) groups[at] = group(g.key, g.id, g.from, all, g.ride);
		else return { no: 'Essa pipa não combina com essa linha.' };
	}

	// A run that no longer flies leaves its ride behind.
	const out: Draft = { ...d, groups: heal(groups), hand, next };
	out.groups = out.groups.map((g) => {
		if (!g.ride || flies(g, out)) return g;
		hand.push(g.ride);
		return { ...g, ride: undefined };
	});
	return out;
}

/** Unfinished pieces of the same set go back together when that makes a whole one. */
function heal(groups: Group[]): Group[] {
	for (let i = 0; i < groups.length; i++)
		for (let j = 0; j < groups.length; j++) {
			const a = groups[i];
			const b = groups[j];
			if (i === j || a.from !== b.from || (a.line && b.line)) continue;
			const both = [...a.tiles, ...b.tiles];
			if (!arrange(both)) continue;
			const [keep, drop] = a.id !== null || b.id === null ? [a, b] : [b, a];
			return heal(groups.filter((g) => g !== drop).map((g) => (g === keep ? group(keep.key, keep.id, keep.from, both, keep.ride ?? drop.ride) : g)));
		}
	return groups;
}

export const isDraft = (x: Draft | { no: string }): x is Draft => 'groups' in x;

/** Where a tile could go to make a whole set (or, for the sets it can join, keep one whole). */
export function welcome(d: Draft, ids: number[]): Set<string> {
	const out = new Set<string>();
	if (!ids.length) return out;
	for (const g of d.groups) {
		if (g.tiles.some((t) => ids.includes(t.id))) continue;
		const next = move(d, ids, { group: g.key });
		if (!isDraft(next)) continue;
		const now = next.groups.find((x) => x.key === g.key);
		if (now?.line || (!g.line && now)) out.add(g.key);
	}
	return out;
}

export interface Check {
	/** Tiles of the hand that are going up, rides included. */
	placed: number;
	/** What a takeoff adds up to so far. */
	points: number;
	/** Whether the player has changed anything. */
	dirty: boolean;
	unfinished: number;
	flights: Group[];
	/** Why it can't be sent, or '' when it can. */
	no: string;
}

/** Whether a draft can be sent, and what it would do. */
export function check(d: Draft, start: Draft, takeoff: number): Check {
	const left = new Set(d.hand.map((t) => t.id));
	const placed = start.hand.filter((t) => !left.has(t.id)).length;
	const mine = d.groups.filter((g) => g.line && !g.tiles.some((t) => d.up.has(t.id)));
	const sum = d.free ? 0 : mine.reduce((n, g) => n + points(g.line!), 0);
	const unfinished = d.groups.filter((g) => !g.line).length;
	const flights = d.groups.filter((g) => flies(g, d));
	const same = (a: Group, b?: Group) => !!b && a.tiles.length === b.tiles.length && a.tiles.every((t) => b.tiles.some((x) => x.id === t.id));
	const dirty = placed > 0 || d.groups.length !== start.groups.length || d.groups.some((g) => !same(g, start.groups.find((x) => x.key === g.key)));
	let no = '';
	if (unfinished) no = missing(d.groups.find((g) => !g.line)!, unfinished);
	else if (!placed) no = 'Solte pelo menos uma pipa da sua mão';
	else if (!d.free && sum < takeoff) no = `Decolagem: faltam ${takeoff - sum} pontos`;
	return { placed, points: sum, dirty, unfinished, flights, no };
}

function missing(g: Group, n: number): string {
	if (n > 1) return `${n} linhas incompletas`;
	const short = MIN_SET - g.tiles.length;
	return short > 0 ? `Falta${short > 1 ? 'm' : ''} ${short} ${short > 1 ? 'pipas' : 'pipa'} nessa linha` : 'Uma linha tem um buraco no meio';
}

/** The draft as the server wants it. */
export const toAction = (d: Draft) => ({
	type: 'play' as const,
	sets: d.groups.map((g) => g.tiles.map((t) => t.id)),
	rides: d.groups.filter((g) => g.ride && flies(g, d)).map((g) => g.ride!.id)
});

/**
 * The sky changed under a draft (someone else played): puts what it still can back in
 * place over the new sky. Says whether something had to go back to the hand.
 */
export function rebase(old: Draft, fresh: Draft): { draft: Draft; lost: boolean } {
	let draft = fresh;
	let lost = false;
	const hand = new Set(fresh.hand.map((t) => t.id));
	for (const g of old.groups) {
		const mine = g.tiles.filter((t) => hand.has(t.id)).map((t) => t.id);
		if (!mine.length) continue;
		const own = mine.length === g.tiles.length;
		const to: Target = own ? 'new' : { group: g.key };
		const next = move(draft, mine, to);
		if (isDraft(next) && (own || next.groups.find((x) => x.key === g.key)?.line)) draft = next;
		else lost = true;
	}
	return { draft, lost };
}
