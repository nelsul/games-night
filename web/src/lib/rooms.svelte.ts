// One room at a time: someone already in a room who creates or joins another is asked first
// (RoomSwitchSheet, in the root layout). "Sair e entrar" leaves that room on the way in; the
// server refuses while its match is being played (unless nobody has moved for an hour).
import { goto } from '$app/navigation';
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

let pending: { attempt: (switching: boolean) => Promise<unknown>; resolve: (v: unknown) => void } | null = null;

/**
 * Creates or joins a room with attempt (switching false at first, unless the person already
 * agreed to leave their room). If they are in another room, the sheet asks: "Sair e entrar" runs
 * attempt(true); "Voltar para a sala" goes back there. Resolves to attempt's result, or null when
 * they didn't switch. Any other error is thrown as usual.
 */
export async function enterRoom<T>(attempt: (switching: boolean) => Promise<T>, opts: { creating?: boolean; switching?: boolean } = {}): Promise<T | null> {
	try {
		return await attempt(!!opts.switching);
	} catch (err) {
		const held = roomConflict(err);
		if (!held) throw err;
		pending?.resolve(null); // one question at a time: an older one counts as declined
		return new Promise<T | null>((resolve) => {
			pending = { attempt, resolve: resolve as (v: unknown) => void };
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

/** "Sair e entrar": tries again, leaving the current room on the way. */
export async function switchRooms(): Promise<void> {
	const p = pending;
	if (!p || roomSwitch.busy) return;
	roomSwitch.busy = true;
	roomSwitch.error = '';
	try {
		const r = await p.attempt(true);
		if (pending === p) settle(r);
	} catch (err) {
		if (pending !== p) return;
		const again = roomConflict(err);
		if (again) {
			// A match being played (in one of them): stay there.
			roomSwitch.current = again.current;
			roomSwitch.others = again.others;
		}
		roomSwitch.error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		roomSwitch.busy = false;
	}
}

/** "Voltar para a sala XXXX": there first, then the page that asked hears it was declined. */
export async function backToCurrentRoom(): Promise<void> {
	const code = roomSwitch.current?.code;
	const p = pending;
	pending = null;
	roomSwitch.current = null;
	roomSwitch.busy = false;
	if (code) await goto(`/sala/${code}`).catch(() => {});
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

/** Leaves a room; throws the server's reason (a match being played) as an ApiError. */
export async function leaveRoom(code: string): Promise<void> {
	await api.post(`/rooms/${code}/leave`);
}
