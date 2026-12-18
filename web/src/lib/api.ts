// Thin client for the Go API. Errors carry the API's Portuguese message.

export class ApiError extends Error {
	constructor(
		public status: number,
		message: string,
		/** The whole answer, for errors that carry more than a message (a room conflict's `current`). */
		public data: Record<string, unknown> = {}
	) {
		super(message);
	}
}

/**
 * The account service: login, profile (name, @, photo) and friends, shared by every
 * nelsul.com app (github.com/nelsul/accounts). In development it runs on :8092
 * (accounts.dev.yml) next to this site.
 */
export function accountsURL(): string {
	const h = location.hostname;
	if (h === 'nelsul.com' || h.endsWith('.nelsul.com')) return 'https://accounts.nelsul.com';
	return `${location.protocol}//${h}:8092`;
}

async function request<T>(method: string, path: string, body?: unknown, base = ''): Promise<T> {
	const init: RequestInit = { method, credentials: base ? 'include' : 'same-origin', headers: {} };
	if (body instanceof FormData) {
		init.body = body;
	} else if (body instanceof Blob) {
		// Raw bytes (an image preview): sent as they are, with the blob's own type.
		init.body = body;
		(init.headers as Record<string, string>)['Content-Type'] = body.type || 'application/octet-stream';
	} else if (body !== undefined) {
		init.body = JSON.stringify(body);
		(init.headers as Record<string, string>)['Content-Type'] = 'application/json';
	}
	let res: Response;
	try {
		res = await fetch(base + '/api' + path, init);
	} catch {
		throw new ApiError(0, 'Sem conexão. Verifique a internet.');
	}
	const data = await res.json().catch(() => ({}));
	if (!res.ok) {
		// A session that expired mid-use goes back to login. The session check
		// itself (/me) and the login page handle 401 on their own.
		if (res.status === 401 && !base && path !== '/me' && location.pathname !== '/entrar') {
			// Come back here after logging in again.
			const here = location.pathname + location.search;
			location.href = location.pathname === '/' || location.pathname === '/bem-vindo' ? '/entrar' : `/entrar?next=${encodeURIComponent(here)}`;
		}
		throw new ApiError(res.status, data.error ?? 'Algo deu errado.', data);
	}
	return data as T;
}

export const api = {
	get: <T>(path: string) => request<T>('GET', path),
	post: <T>(path: string, body?: unknown) => request<T>('POST', path, body ?? {}),
	patch: <T>(path: string, body: unknown) => request<T>('PATCH', path, body),
	put: <T>(path: string, body: unknown) => request<T>('PUT', path, body),
	del: <T>(path: string) => request<T>('DELETE', path)
};

/**
 * A call the app makes on its own (push tokens, widgets, the lock screen): it never throws and
 * never sends anyone to the login page, since a 401 there only means there's nothing to do.
 * Status 0 when offline; data null when the answer has no body (204).
 */
export async function background<T>(method: string, path: string, body?: unknown): Promise<{ status: number; data: T | null }> {
	try {
		const res = await fetch('/api' + path, {
			method,
			credentials: 'same-origin',
			headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
			body: body === undefined ? undefined : JSON.stringify(body)
		});
		const data = res.status === 204 ? null : ((await res.json().catch(() => null)) as T | null);
		return { status: res.status, data };
	} catch {
		return { status: 0, data: null };
	}
}

/** Calls to the account service, with the shared session cookie. */
export const accounts = {
	get: <T>(path: string) => request<T>('GET', path, undefined, accountsURL()),
	post: <T>(path: string, body?: unknown) => request<T>('POST', path, body ?? {}, accountsURL()),
	patch: <T>(path: string, body: unknown) => request<T>('PATCH', path, body, accountsURL()),
	del: <T>(path: string) => request<T>('DELETE', path, undefined, accountsURL())
};

export interface PublicUser {
	id: string;
	name: string;
	handle: string;
	avatar_url: string;
}

export type Relation = 'self' | 'friend' | 'request_sent' | 'request_received' | 'none';

export interface UserWithRelation extends PublicUser {
	relation: Relation;
}

export interface FriendRequest {
	id: string;
	user: PublicUser;
	created_at: string;
}

export interface Invite {
	id: string;
	code: string;
	game: Game;
	from: PublicUser;
	players: number;
	created_at: string;
}

export interface Inbox {
	/** Friend requests waiting for you, from the account service. */
	requests: number;
	invites: Invite[];
	/** Pending Secret Santa invites (GET /api/inbox's secret_santa_invites). */
	santaInvites: SecretSantaInvite[];
	/** Pending invites to retrospectives still open (GET /api/inbox's retro_invites). */
	retroInvites: RetroInvite[];
}

export interface InvitableFriend extends PublicUser {
	state: 'in_room' | 'invited' | 'none';
}

export interface Me extends PublicUser {
	email: string;
	onboarded: boolean;
	photos_enabled: boolean;
	is_admin: boolean;
}

export type FeedbackKind = 'feedback' | 'bug' | 'idea';

export interface FeedbackItem {
	id: string;
	kind: FeedbackKind;
	body: string;
	/** The game id, when it was sent from inside a room. */
	game?: string;
	/** Null when it was sent anonymously. */
	author: PublicUser | null;
	created_at: string;
	done_at: string | null;
	done_by?: string;
}

/** A game an admin took off the table for a while: listed, but nobody can start it. */
export interface GameMaintenance {
	/** Why, in a few words for players (pt-BR); may be empty. */
	note: string;
	since: string;
}

export interface Game {
	id: string;
	name: string;
	min_players: number;
	max_players: number;
	available: boolean;
	bots: boolean; // the game can play bots (only then may the host add them)
	/** Set in the catalog (GET /games) and in a room's view while the game is in maintenance. */
	maintenance?: GameMaintenance;
}

/** A game on the admins' page (/admin/jogos). */
export interface AdminGame {
	id: string;
	name: string;
	maintenance: GameMaintenance | null;
	/** The admin who put it in maintenance. */
	set_by?: string;
	/** Matches of it being played right now (they finish even in maintenance). */
	playing: number;
}

/** One count over the last 24 hours, 7 days and 30 days, and since the start. */
export interface StatWindows {
	day: number;
	week: number;
	month: number;
	total: number;
}

/** GET /api/admin/stats: how much the site is being used (/admin/estatisticas). Only counts. */
export interface AdminStats {
	at: string;
	rooms: {
		/** Not closed: in the lobby, playing or just finished. */
		open: number;
		/** Of those, with a match being played. */
		playing: number;
		created: StatWindows;
	};
	/** Matches started, whatever became of them. */
	matches: StatWindows;
	secret_santas: StatWindows;
	retros: StatWindows;
	/** Bots are never counted. */
	people: {
		/** With the site open right now. */
		online: number;
		total: number;
		/** Used the site in each window. */
		active: StatWindows;
		/** Arrived in each window. */
		new: StatWindows;
	};
	games: { id: string; name: string; matches: StatWindows; playing: number }[];
}

export type RoomStatus = 'lobby' | 'playing' | 'finished' | 'closed';

export interface RoomPlayer extends PublicUser {
	is_host: boolean;
	online: boolean;
	is_bot: boolean;
}

export interface Room {
	code: string;
	game: Game;
	status: RoomStatus;
	host_id: string;
	created_at: string;
	options: Record<string, unknown>;
	players: RoomPlayer[];
	match: unknown; // the game's view for me, or null outside a match
}

export interface Contributor {
	login: string;
	avatar_url: string;
	url: string;
	contributions: number;
}

export interface Contributors {
	repo: string;
	contributors: Contributor[];
}

export interface RoomSummary {
	code: string;
	game: Game;
	status: RoomStatus;
	is_host: boolean;
	/** Everyone at the table, bots included. */
	players: number;
	/** Only the people: the room closes when the last one leaves, whatever bots are left. */
	people: number;
	updated_at: string;
}

/**
 * The room someone is already in (one room at a time): sent with a 409 when they try to create
 * or join another, and with an invite link's preview.
 */
export interface CurrentRoom {
	code: string;
	game: Game;
	status: RoomStatus;
	/** Switching takes them out of it: false while its match is being played. */
	can_leave: boolean;
	/** They host it: a match they can't leave is theirs to end. */
	is_host: boolean;
}

/** GET /api/links/{token}: what an invite link shows, logged in or not. */
export interface InvitePreview {
	kind: 'room' | 'santa' | 'retro';
	inviter: PublicUser;
	/** The person opening it is already in the room or group. */
	member: boolean;
	/** Why the link can't bring this person in, or "". */
	closed: string;
	/** `closed` is only for now (a match being played, a full room): check again later. */
	waiting: boolean;
	room?: { code: string; game: Game; status: RoomStatus; players: number };
	santa?: {
		name: string;
		/** YYYY-MM-DD */
		exchange_on: string;
		budget: number | null;
		/** The organizer's name. */
		organizer: string;
		members: number;
	};
	retro?: {
		name: string;
		/** The host's name. */
		host: string;
		members: number;
		awards: number;
	};
	/** For a room link: the other room a signed-in visitor is in, which accepting leaves. */
	current?: CurrentRoom;
	/** The rest of their rooms, for someone in several from before the rule: accepting leaves them all. */
	others?: CurrentRoom[];
}

// ---- Retrospectives (retrospectivas) ----

/**
 * open: people join and add awards. voting: the host closed it and everyone votes. reveal: the
 * host shows the winners, one award at a time. done: every award was shown.
 */
export type RetroStatus = 'open' | 'voting' | 'reveal' | 'done';

export interface RetroSummary {
	id: string;
	name: string;
	host: PublicUser;
	is_host: boolean;
	status: RetroStatus;
	members: number;
	awards: number;
	/** Awards I voted in. */
	my_votes: number;
	/** Awards shown so far. */
	revealed: number;
}

export interface RetroMember extends PublicUser {
	is_host: boolean;
	/** Voted in every award. Whom they voted for never leaves the server. */
	voted: boolean;
}

export interface RetroResult {
	user: PublicUser;
	votes: number;
}

export interface RetroAward {
	id: string;
	title: string;
	/** Who added it; null once that account is gone. */
	created_by: PublicUser | null;
	/** While the retrospective is open: whoever added it, and the host. */
	can_delete: boolean;
	/** The member I voted for, or "". Only my own vote is ever sent. */
	my_vote: string;
	revealed: boolean;
	revealed_at: string | null;
	/** Until the host reveals the award these three stay empty. The most voted; several on a tie. */
	winners: PublicUser[];
	/** Everyone who got a vote, most voted first. */
	results: RetroResult[];
	votes: number;
}

export interface Retro {
	id: string;
	name: string;
	host: PublicUser;
	is_host: boolean;
	/** 'invited': a pending invite, not in yet (a preview without the awards). */
	state: 'member' | 'invited';
	/** With state 'invited'. */
	invite_id?: string;
	status: RetroStatus;
	/** Sorted by name. */
	members: RetroMember[];
	/** In the order they were added. */
	awards: RetroAward[];
	award_count: number;
	/** During the reveal, the award on stage ("" between awards): in suspense until it's revealed. */
	stage_award_id: string;
	max_members: number;
	/** How many people it takes to close it and vote. */
	min_members: number;
	max_awards: number;
	created_at: string;
}

export interface RetroInvite {
	id: string;
	retro_id: string;
	name: string;
	from: PublicUser;
	members: number;
	created_at: string;
}

export interface RetroFriend extends PublicUser {
	state: 'member' | 'invited' | 'none';
}

export interface ChatMessage {
	id: number;
	user: PublicUser;
	body: string;
	created_at: string;
}

// ---- Secret Santa (amigo oculto) ----

export interface SecretSantaSummary {
	id: string;
	name: string;
	/** YYYY-MM-DD */
	exchange_on: string;
	/** Suggested value in whole reais. */
	budget: number | null;
	organizer: PublicUser;
	is_organizer: boolean;
	members: number;
	drawn: boolean;
	/** Days from today (America/Sao_Paulo) to the exchange; 0 on the day, negative after it. */
	days_left: number;
	exchange_open: boolean;
}

export interface SecretSantaMember extends PublicUser {
	is_organizer: boolean;
	wishlist: string;
}

export type SantaPhotos = 'off' | 'soon' | 'open';

export interface SecretSanta {
	id: string;
	name: string;
	exchange_on: string;
	budget: number | null;
	note: string;
	organizer: PublicUser;
	is_organizer: boolean;
	/** 'invited': a pending invite, not in yet (a preview without wish lists). */
	state: 'member' | 'invited';
	/** With state 'invited'. */
	invite_id?: string;
	drawn: boolean;
	drawn_at: string | null;
	/** YYYY-MM-DD in America/Sao_Paulo, from the server. */
	today: string;
	days_left: number;
	exchange_open: boolean;
	/** Sorted by name. */
	members: SecretSantaMember[];
	my_wishlist: string;
	/** Whom I drew, only for me and only after the draw. */
	giftee: SecretSantaMember | null;
	photos: SantaPhotos;
	max_members: number;
	/** The live reveal: only for members, once drawn and from the exchange day on. */
	reveal: SantaReveal | null;
}

/** One pair shown in the reveal: who gave to whom. */
export interface SantaPair {
	giver: PublicUser;
	giftee: PublicUser;
}

/**
 * The reveal (revelação): the organizer shows the pairs one at a time, following the draw's
 * circle from the organizer. With n members, step 0 is not started, an odd step 2k+1 is the turn
 * of the k-th giver (who gives hints), the even step 2k+2 shows whom they drew, and 2n is done.
 */
export interface SantaReveal {
	/** 0 … 2 * total. */
	step: number;
	/** How many members (and pairs). */
	total: number;
	/** step === 2 * total: everyone sees who drew whom. */
	done: boolean;
	/** The organizer may go one step back (after a mis-tap): once, and never from the end. */
	can_back: boolean;
	/** The pair at this step: null at step 0 and when done. The giftee only on revealed (even) steps. */
	current: { giver: PublicUser; giftee: PublicUser | null } | null;
	/**
	 * The pairs revealed so far, in the circle's order (all of them when done). A step back
	 * only moves `current`: a pair once shown stays here.
	 */
	revealed: SantaPair[];
}

export interface SecretSantaInvite {
	id: string;
	secret_santa_id: string;
	name: string;
	exchange_on: string;
	from: PublicUser;
	members: number;
	created_at: string;
}

export interface SantaFriend extends PublicUser {
	state: 'member' | 'invited' | 'none';
}

/** A photo or video of the exchange, from the group's album at Albums. */
export interface SantaMedia {
	id: string;
	kind: 'photo' | 'video';
	status: string;
	processing: string;
	created_at: string;
	width: number | null;
	height: number | null;
	duration_s: number | null;
	/** A tiny JPEG as a data: URI, to blur while the rest loads. */
	placeholder: string;
	thumb_url: string;
	preview_url: string;
	display_url: string;
	poster_url: string;
	video_url: string;
	url: string;
	uploader: { name: string; handle: string; avatar_url: string };
	can_delete: boolean;
}

export interface SantaMediaPage {
	items: SantaMedia[];
	next: string | null;
}

export interface SantaUploadStart {
	media: { id: string; kind: 'photo' | 'video'; status: string };
	part_size: number;
	part_count: number;
}
