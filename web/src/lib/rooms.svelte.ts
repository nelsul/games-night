// One room at a time: someone already in a room who creates or joins another is asked first
// (RoomSwitchSheet, in the root layout). "Sair e entrar" leaves that room on the way in; the
// server refuses while its match is being played (unless nobody has moved for an hour). The
// question belongs to the page that asked: going to another page drops it. Leaving a room
// (here, or by switching on another device) closes the leaver's sockets on it: the room page
// tells its own leave from one elsewhere (leftFromHere), and says so on the way home (RoomNote).
import { goto } from '$app/navigation';
import { page } from '$app/state';
import { api, ApiError, type CurrentRoom, type RoomStatus } from './api';

/**
 * The rooms someone is in: current, the one that matters most (a match being played, or else the
 * newest), and others, only for someone in several from before the rule.
 */
export interface HeldRooms {
	current: CurrentRoom;
	others: CurrentRoom[];
}

/** The rooms a 409 says the person is in, when that is why they were refused. */
export function roomConflict(err: unknown): HeldRooms | null {
	if (!(err instanceof ApiError) || err.status !== 409) return null;
	const current = err.data.current as CurrentRoom | undefined;
	if (!current || typeof current.code !== 'string') return null;
	const others = Array.isArray(err.data.others) ? (err.data.others as CurrentRoom[]) : [];
	return { current, others };
}

/** Room codes as a list: "ABCD", "ABCD e EFGH", "ABCD, EFGH e JKLM". */
export function codeList(rooms: CurrentRoom[]): string {
	const codes = rooms.map((r) => r.code);
	return codes.length > 1 ? `${codes.slice(0, -1).join(', ')} e ${codes[codes.length - 1]}` : (codes[0] ?? '');
}

/**
 * What leaving rooms to switch costs, when one of them has a stale match (nobody has played in
 * it for an hour, so it can be left): leaving ends that match for everyone. Null when none has.
 * RoomSwitchSheet and the invite page both say it before switching.
 */
export function staleWarning(rooms: CurrentRoom[]): string | null {
	const stale = rooms.filter((r) => r.status === 'playing' && r.can_leave);
	if (!stale.length) return null;
	if (rooms.length === 1) return 'Ninguém joga lá há mais de 1 hora: sair encerra aquela partida para todos.';
	return stale.length === 1
		? `Ninguém joga na sala ${stale[0].code} há mais de 1 hora: sair encerra aquela partida para todos.`
		: `Ninguém joga nas salas ${codeList(stale)} há mais de 1 hora: sair encerra aquelas partidas para todos.`;
}

/** What RoomSwitchSheet shows: null when closed. */
export const roomSwitch = $state<{
	current: CurrentRoom | null;
	/** The rest of the rooms switching leaves (someone in several from before the rule). */
	others: CurrentRoom[];
	/** Creating a new room rather than joining one. */
	creating: boolean;
	error: string;
	busy: boolean;
}>({ current: null, others: [], creating: false, error: '', busy: false });

let pending: {
	attempt: (switching: boolean) => Promise<unknown>;
	resolve: (v: unknown) => void;
	/** Where the room attempt gets into is. */
	roomPath: (r: unknown) => string;
	/** The page that asked (its path). */
	from: string;
} | null = null;

/** The page shown now, by path: a question is its page's own. */
const here = () => page.url.pathname;

/**
 * Creates or joins a room with attempt (switching false at first, unless the person already
 * agreed to leave their room). If they are in another room, the sheet asks: "Sair e entrar" runs
 * attempt(true); "Voltar para a sala" goes back there. Resolves to attempt's result, or null when
 * they didn't switch, or went to another page meanwhile. Any other error is thrown as usual.
 * roomPath says where the room is, for when the person left the page while switching: they are
 * taken there, since they are in it now.
 */
export async function enterRoom<T>(
	attempt: (switching: boolean) => Promise<T>,
	opts: { roomPath: (r: T) => string; creating?: boolean; switching?: boolean }
): Promise<T | null> {
	const from = here();
	try {
		return await attempt(!!opts.switching);
	} catch (err) {
		const held = roomConflict(err);
		if (!held) throw err;
		if (here() !== from) return null; // the page that would ask is gone
		pending?.resolve(null); // one question at a time: an older one counts as declined
		return new Promise<T | null>((resolve) => {
			pending = { attempt, resolve: resolve as (v: unknown) => void, roomPath: opts.roomPath as (r: unknown) => string, from };
			roomSwitch.current = held.current;
			roomSwitch.others = held.others;
			roomSwitch.creating = !!opts.creating;
			// A room that can't be left says so right away (from the server).
			roomSwitch.error = held.current.can_leave ? '' : (err as ApiError).message;
			roomSwitch.busy = false;
		});
	}
}

function settle(v: unknown) {
	const p = pending;
	pending = null;
	roomSwitch.current = null;
	roomSwitch.busy = false;
	p?.resolve(v);
}

/**
 * Another page is shown (RoomSwitchSheet calls it after each navigation: the back button, a link,
 * a notification that opened the app). The question of the page left behind is dropped, as if
 * declined, so "Sair e entrar" never switches for a page nobody sees. One already switching
 * carries on: switchRooms then takes the person to the room they got into.
 */
export function pageChanged(): void {
	if (pending && !roomSwitch.busy && here() !== pending.from) settle(null);
}

/** "Sair e entrar": tries again, leaving the current room on the way. */
export async function switchRooms(): Promise<void> {
	const p = pending;
	if (!p || roomSwitch.busy) return;
	roomSwitch.busy = true;
	roomSwitch.error = '';
	let r: unknown;
	try {
		r = await p.attempt(true);
	} catch (err) {
		if (pending !== p) return;
		// The page that asked is gone, and nothing changed: just close.
		if (here() !== p.from) return settle(null);
		const again = roomConflict(err);
		if (again) {
			// A match being played (in one of them): stay there.
			roomSwitch.current = again.current;
			roomSwitch.others = again.others;
		}
		roomSwitch.error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		roomSwitch.busy = false;
		return;
	}
	if (pending !== p) return; // a newer question took its place
	if (here() === p.from) return settle(r);
	// The person went to another page while switching: nobody is left to use the result, but they
	// are in that room now, so they go there.
	settle(null);
	await goto(p.roomPath(r)).catch(() => {});
}

/**
 * "Encerrar a partida e criar/entrar", for the host of the match being played in their room: ends
 * it for everyone, as the match's own "Encerrar partida" would, and then switches.
 */
export async function endMatchAndSwitch(): Promise<void> {
	const p = pending;
	const code = roomSwitch.current?.code;
	if (!p || !code || roomSwitch.busy) return;
	roomSwitch.busy = true;
	roomSwitch.error = '';
	try {
		await api.post(`/rooms/${code}/stop`);
	} catch (err) {
		// Already over (409): switching is all that's left.
		if (!(err instanceof ApiError && err.status === 409)) {
			if (pending === p) {
				roomSwitch.error = err instanceof ApiError ? err.message : 'Não deu para encerrar a partida. Tente de novo.';
				roomSwitch.busy = false;
			}
			return;
		}
	}
	if (pending !== p) return;
	roomSwitch.busy = false;
	await switchRooms();
}

/** "Voltar para a sala XXXX": there first, then the page that asked hears it was declined. */
export async function backToCurrentRoom(): Promise<void> {
	const code = roomSwitch.current?.code;
	const p = pending;
	pending = null;
	roomSwitch.current = null;
	roomSwitch.busy = false;
	// Asked on the other room's own page: this room takes its place in history, or going back
	// would land there and ask again.
	if (code) await goto(`/sala/${code}`, { replaceState: here().startsWith('/sala/') }).catch(() => {});
	p?.resolve(null);
}

/** Closed without switching (Cancelar, Escape, Android's back). */
export function keepCurrentRoom(): void {
	if (!roomSwitch.busy) settle(null);
}

/** A room's status as the site says it. */
export function roomStatusLabel(status: RoomStatus): string {
	switch (status) {
		case 'playing':
			return 'Em partida';
		case 'finished':
			return 'Partida encerrada';
		default:
			return 'No lobby';
	}
}

// Rooms this tab left, or is leaving, with leaveRoom. The server closes the leaver's sockets on
// the room before it answers, so the room page must tell its own leave from one on another device.
const leftHere = new Set<string>();

/** Whether this tab left the room (or is leaving it) itself, since it last went in. */
export function leftFromHere(code: string): boolean {
	return leftHere.has(code);
}

/** In the room (again) on this tab: a later leave is someone else's doing until leaveRoom. */
export function backInRoom(code: string): void {
	leftHere.delete(code);
}

/** Leaves a room; throws the server's reason (a match being played) as an ApiError. */
export async function leaveRoom(code: string): Promise<void> {
	leftHere.add(code);
	try {
		await api.post(`/rooms/${code}/leave`);
	} catch (err) {
		leftHere.delete(code);
		throw err;
	}
}

/** A short note over any page (RoomNote, in the root layout), gone after a few seconds. */
export const roomNote = $state({ text: '' });
let noteTimer: ReturnType<typeof setTimeout> | undefined;

export function showRoomNote(text: string): void {
	roomNote.text = text;
	clearTimeout(noteTimer);
	noteTimer = setTimeout(() => (roomNote.text = ''), 5000);
}
