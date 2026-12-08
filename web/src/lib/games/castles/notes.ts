// A player's own guesses about the rivals' face-down cards. They never leave this phone:
// the server doesn't know them and nobody else sees them. A rival's cards have no ids in
// the view, so a note is just a slot; when one of their cards is shown, the note that
// matches it goes (or an empty one, or the last).
import type { GameEvent, Role } from './types';

export type Notes = Record<string, (Role | null)[]>;

interface Saved {
	room: string;
	players: string;
	seq: number;
	notes: Notes;
}

const KEY = 'castles.notes';

/** The saved notes, if they belong to this match (same room and table, and the match
 * hasn't gone back to an earlier event, which would mean a new match). */
export function loadNotes(room: string, players: string[], top: number): { notes: Notes; seq: number } {
	try {
		const s = JSON.parse(localStorage.getItem(KEY) ?? 'null') as Saved | null;
		if (s && s.room === room && s.players === players.join(',') && s.seq <= top) return { notes: s.notes ?? {}, seq: s.seq };
	} catch {
		/* private windows may refuse storage */
	}
	return { notes: {}, seq: top };
}

export function saveNotes(room: string, players: string[], seq: number, notes: Notes) {
	try {
		localStorage.setItem(KEY, JSON.stringify({ room, players: players.join(','), seq, notes } satisfies Saved));
	} catch {
		/* ignore */
	}
}

/** Notes after the events since seq: a card that fell takes its note with it, and a card
 * proved and shuffled back leaves its slot unknown again. */
export function applyEvents(notes: Notes, events: GameEvent[], seq: number, me: string): Notes {
	let out = notes;
	for (const e of events) {
		if (e.seq <= seq || !e.player || e.player === me) continue;
		if (e.type !== 'lose' && e.type !== 'proved') continue;
		const list = [...(out[e.player] ?? [])];
		let i = e.role ? list.indexOf(e.role) : -1;
		if (e.type === 'proved') {
			if (i >= 0) list[i] = null;
		} else {
			if (i < 0) i = list.indexOf(null);
			if (i < 0) i = list.length - 1;
			if (i >= 0) list.splice(i, 1);
		}
		out = { ...out, [e.player]: list };
	}
	return out;
}
