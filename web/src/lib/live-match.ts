// The lock-screen view of a match, in the app only: a Live Activity on iOS, a live ongoing
// notification on Android (the GamesNight plugin). The room page starts it when a match I play
// in is running, keeps it in step with the room's snapshots and ends it with the final state
// (a match the host stopped just goes). Leaving the page doesn't end it while the match runs: on
// iOS the server keeps it current by push (with the token app-shell sends), and coming back to the
// app refreshes it. The room pages on screen also tell app-shell what they show (onRoomScreen).
import { background, type Room } from './api';
import { isApp, refreshWidget, withGamesNight, type MatchState } from './native';

// The room whose lock-screen view this phone shows, so it can be ended later from anywhere
// (the next visit, coming back to the app, signing out), even after the page reloaded.
const KEY = 'gn-live-match';
// At most one glance a second, however fast the snapshots come; the last one always goes.
const EVERY = 1000;
// iOS: the last Live Activity push token per room, newest last, so dropping it at the server
// drops only this phone's (I may have the same room open on another device).
const TOKENS = 'gn-live-tokens';

function tracked(): string | null {
	try {
		return localStorage.getItem(KEY);
	} catch {
		return null;
	}
}

function track(code: string | null): void {
	try {
		if (code) localStorage.setItem(KEY, code);
		else localStorage.removeItem(KEY);
	} catch {
		/* not kept: only the end after a reload is lost */
	}
}

function tokens(): [string, string][] {
	try {
		const v: unknown = JSON.parse(localStorage.getItem(TOKENS) ?? '[]');
		const pair = (e: unknown): e is [string, string] => Array.isArray(e) && typeof e[0] === 'string' && typeof e[1] === 'string';
		return Array.isArray(v) ? v.filter(pair) : [];
	} catch {
		return [];
	}
}

function keepTokens(list: [string, string][]): void {
	try {
		// A few rooms at most: one view at a time, and an ended one's token is useless anyway.
		if (list.length) localStorage.setItem(TOKENS, JSON.stringify(list.slice(-4)));
		else localStorage.removeItem(TOKENS);
	} catch {
		/* not kept: the server then forgets all of my tokens for the room */
	}
}

/**
 * iOS: a Live Activity's (new) push token. Kept for this room and sent, so the server can update
 * the view while the app sleeps.
 */
export async function matchToken(room: string, token: string, sandbox: boolean): Promise<void> {
	keepTokens([...tokens().filter(([r]) => r !== room), [room, token]]);
	await background('POST', `/rooms/${room}/activity`, { token, sandbox });
}

/** The server stops updating this phone's view of the room: only its own token when known. */
function dropActivity(code: string): Promise<unknown> {
	const list = tokens();
	const token = list.find(([r]) => r === code)?.[1];
	keepTokens(list.filter(([r]) => r !== code));
	return background('DELETE', `/rooms/${code}/activity${token ? `?token=${encodeURIComponent(token)}` : ''}`);
}

function isState(v: unknown): v is MatchState {
	return !!v && typeof v === 'object' && typeof (v as MatchState).title === 'string' && Array.isArray((v as MatchState).rows);
}

/** My view of the room's match: null when none is running (204) or it can't be had now. */
async function glance(code: string): Promise<{ state: MatchState | null; status: number }> {
	const r = await background<MatchState>('GET', `/rooms/${code}/glance`);
	return { state: r.status === 200 && isState(r.data) ? r.data : null, status: r.status };
}

/**
 * The last state, marked over, for when the server couldn't be asked for the final one: it reads
 * "Fim de jogo" as the server's own does (api/apps.go), not the running title over the old status.
 */
function finalFrom(state: MatchState): MatchState {
	return { ...state, title: 'Fim de jogo', status: '', yourTurn: false, endsAt: null, over: true };
}

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

export interface LiveMatch {
	/** Each room snapshot, the first one included. */
	room(room: Room, me: string): void;
	/** I left the room for good: the view goes away now. */
	left(): void;
	/** The page is going away; the view stays while the match runs. */
	stop(): void;
}

/** What the room pages on screen show me, for app-shell. */
export interface RoomScreen {
	/** A match I play in is running. */
	playing: boolean;
	/** I'm in a room's lobby: a calm moment. */
	lobby: boolean;
}

// The rooms open on a page right now, and what each shows: their page keeps the view current.
const onPage = new Map<string, RoomScreen>();
let screen: RoomScreen = { playing: false, lobby: false };
const screenWatchers = new Set<(s: RoomScreen) => void>();

function screenChanged(): void {
	const all = [...onPage.values()];
	const next = { playing: all.some((s) => s.playing), lobby: all.some((s) => s.lobby) };
	if (next.playing === screen.playing && next.lobby === screen.lobby) return;
	screen = next;
	for (const fn of screenWatchers) fn(next);
}

/** Calls fn with what the room pages on screen show (now, and on each change). In the app only. */
export function onRoomScreen(fn: (s: RoomScreen) => void): () => void {
	screenWatchers.add(fn);
	fn(screen);
	return () => screenWatchers.delete(fn);
}

/** Follows one room page's match on the lock screen. Does nothing outside the app. */
export function liveMatch(): LiveMatch {
	if (!isApp()) return { room() {}, left() {}, stop() {} };

	let code = '';
	let gameId = '';
	// What the room says: a match I play in is running.
	let want = false;
	// A view left from before (the app was closed mid-match): ended if the match is over.
	let stale = false;
	let started = false;
	// The system said no (Live Activities off, no notification permission): not tried again
	// until this match is over.
	let refused = false;
	// Leaving for good: end without a final state.
	let gone = false;
	let last: MatchState | null = null;
	let busy = false;
	let again = false;
	let lastAt = 0;
	let stopped = false;

	// One step at a time, in order; changes that come meanwhile are folded into the next step,
	// which still runs after the page is gone (an ending must never be dropped).
	async function sync() {
		if (busy) {
			again = true;
			return;
		}
		busy = true;
		try {
			do {
				again = false;
				// Updates wait their turn; starting and ending don't.
				if (want && started) await sleep(Math.max(0, lastAt + EVERY - Date.now()));
				lastAt = Date.now();
				await step();
			} while (again);
		} finally {
			busy = false;
		}
	}

	async function step() {
		if (want && !refused) {
			const { state } = await glance(code);
			if (!state || !want) return; // not running yet as far as the server knows: the next snapshot asks again
			const before = last;
			last = state;
			if (!started) {
				// One match on the lock screen at a time: one left from another room goes.
				const other = tracked();
				if (other && other !== code) {
					await withGamesNight((gn) => gn.endMatch({ room: other }));
					track(null);
				}
				// Also takes over a view already up for this room (after a reload).
				const r = await withGamesNight((gn) => gn.startMatch({ room: code, gameId, state }));
				if (r?.started) {
					started = true;
					stale = false;
					track(code);
					refreshWidget();
				} else {
					refused = true;
				}
			} else {
				await withGamesNight((gn) => gn.updateMatch({ room: code, state }));
				// The widgets say whose turn it is too.
				if (before?.yourTurn !== state.yourTurn) refreshWidget();
			}
		} else if (!want && (started || stale)) {
			let state: MatchState | undefined;
			if (!gone) {
				// Over (the server's final state), or stopped by the host and back in the lobby (204):
				// nothing to show for a match that doesn't count, so the view just goes.
				const g = await glance(code);
				state = g.state ? { ...g.state, over: true } : g.status === 204 ? undefined : last ? finalFrom(last) : undefined;
			}
			await withGamesNight((gn) => gn.endMatch({ room: code, state }));
			started = stale = false;
			if (tracked() === code) track(null);
			refreshWidget();
		}
	}

	return {
		room(room, me) {
			if (stopped || !room?.code) return;
			if (!code) {
				code = room.code;
				const other = tracked();
				stale = other === code;
				// A view left from another room (I switched rooms elsewhere, leaving that one): ended
				// if I'm out of it or its match is over.
				if (other && other !== code && !onPage.has(other)) void resumeLiveMatch();
			}
			if (room.code !== code) return;
			gameId = room.game.id;
			const player = room.players.some((p) => p.id === me && !p.is_bot);
			want = room.status === 'playing' && player;
			gone = !player;
			// A no stands for this match only: the next one asks again (permission may be on by then).
			if (!want) refused = false;
			onPage.set(code, { playing: want, lobby: room.status === 'lobby' && player });
			screenChanged();
			void sync();
		},
		left() {
			if (!code) return;
			const shown = started || stale;
			want = false;
			gone = true;
			if (!shown) return; // nothing on the lock screen, nothing at the server
			stale = true;
			void sync();
			void dropActivity(code);
		},
		stop() {
			stopped = true;
			onPage.delete(code);
			screenChanged();
		}
	};
}

/**
 * Coming back to the app, or opening it: brings the view of a room that no page has open up to
 * date, or ends it when its match is over (on Android nothing else would: only iOS gets the
 * server's pushes).
 */
export async function resumeLiveMatch(): Promise<void> {
	const code = tracked();
	if (!code || onPage.has(code)) return; // the page's own socket takes care of it
	const { state, status } = await glance(code);
	if (tracked() !== code || onPage.has(code)) return; // its page opened meanwhile (a cold start on a link)
	if (state && !state.over) {
		await withGamesNight((gn) => gn.updateMatch({ room: code, state }));
	} else if (state || status === 204 || status === 403 || status === 404) {
		// Over, or I'm no longer in the room.
		await withGamesNight((gn) => gn.endMatch({ room: code, state: state ?? undefined }));
		if (tracked() === code) track(null); // unless another room's view started meanwhile
	}
}

/** Signing out: every lock-screen view goes, and the server forgets this phone's activities. */
export async function endLiveMatches(): Promise<void> {
	if (!isApp()) return;
	const rooms = new Set([tracked(), ...tokens().map(([r]) => r)].filter((r): r is string => !!r));
	track(null);
	await Promise.allSettled([...[...rooms].map(dropActivity), withGamesNight((gn) => gn.endMatch({}))]);
}
