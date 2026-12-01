// Thin client for the Go API. Errors carry the API's Portuguese message.

export class ApiError extends Error {
	constructor(
		public status: number,
		message: string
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
			location.href = '/entrar';
		}
		throw new ApiError(res.status, data.error ?? 'Algo deu errado.');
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

export interface Game {
	id: string;
	name: string;
	min_players: number;
	max_players: number;
	available: boolean;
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
	players: number;
	updated_at: string;
}

export interface ChatMessage {
	id: number;
	user: PublicUser;
	body: string;
	created_at: string;
}
