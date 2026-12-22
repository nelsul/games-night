// The hub's side of games: what every game module provides, and the registry that
// finds them. A game lives entirely in lib/games/<id>/ and exports its module from
// lib/games/<id>/index.ts; nothing here names a specific game.
import type { Component } from 'svelte';
import { goto } from '$app/navigation';
import { api, type Room } from './api';
import { enterRoom } from './rooms.svelte';

export interface Role {
	name: string;
	/** The side as shown to people, e.g. "Time Devs". */
	team: string;
	/** Colors the side: good guys green, bad guys red. */
	tone: 'good' | 'bad';
	text: string;
	art: Component<{ size?: number }>;
}

export interface GameInfo {
	id: string;
	name: string;
	tagline: string;
	tags: string;
	players: string;
	minutes: string;
	synopsis: string;
	howTo: string[];
	roles: Role[];
	/**
	 * The game page's tab that lists roles, when they aren't characters: "Peças", "Cartas"…
	 * Optional; "Personagens" when left out.
	 */
	rolesLabel?: string;
	/**
	 * Everyone plays on one side (the game's matches are never ranked): the match history calls
	 * its matches "Cooperativo". Optional; left out, a match nobody won or lost reads as neutral.
	 */
	cooperative?: boolean;
	/**
	 * GitHub usernames (without @) of everyone who made the game, shown on its page.
	 * Required, at least one; CI checks that each is a real GitHub user.
	 */
	creators: [string, ...string[]];
}

/** How long a game may hold the hub's notices: past this they show anyway. */
export const MOMENT_MAX = 15_000;

/** Props the hub passes to a game's match screen. `match` is the game's own view. */
export interface MatchProps {
	room: Room;
	// eslint-disable-next-line @typescript-eslint/no-explicit-any
	match: any;
	me: string;
	isHost: boolean;
	onroom: (r: Room) => void;
	onchat: () => void;
	onleave: () => void;
	unread?: number;
	/** Opens the hub's player card (profile and friend request) for someone in the room. */
	onplayer?: (userId: string) => void;
	/**
	 * The game is showing something nothing should cover (its last scene, say): `true` when it
	 * starts and `false` when it's over. The hub holds the achievements toast meanwhile, for
	 * MOMENT_MAX at most. Say `true` as soon as the match that ended arrives.
	 */
	onmoment?: (on: boolean) => void;
}

export interface LobbyOptionsProps {
	room: Room;
	isHost: boolean;
	onchange: (r: Room) => void;
}

export interface GameModule {
	info: GameInfo;
	/** The game's wordmark. */
	Title: Component<{ size?: number }>;
	/** Poster art for the billboard and the game page. */
	KeyArt: Component<{ height?: number }>;
	/** The whole match screen. */
	Match: Component<MatchProps>;
	/** Host settings shown in the lobby, if the game has any. */
	LobbyOptions?: Component<LobbyOptionsProps>;
	/** A reason the host can't start yet (beyond the player count), or null. */
	whyNotStart?: (room: Room) => string | null;
	/** Phone screenshots for the game page's "Imagens" tab, kept in web/static/games/<id>/. */
	screenshots?: Screenshot[];
}

export interface Screenshot {
	/** Path under web/static, e.g. "/games/<id>/screens/review.jpg". */
	src: string;
	caption: string;
}

const found = import.meta.glob<GameModule>('./games/*/index.ts', { eager: true, import: 'default' });

/** Every game, by id. */
export const games: Record<string, GameModule> = Object.fromEntries(Object.values(found).map((g) => [g.info.id, g]));

/** Every game, in name order. */
export const gameList: GameModule[] = Object.values(games).sort((a, b) => a.info.name.localeCompare(b.info.name));

/**
 * Creates a room for game and opens it. Someone already in a room is asked first (one room at a
 * time); false when they kept their room. replaceState: the room takes the current page's place
 * in history (a game's page, so back from the room doesn't land on its "Criar sala").
 */
export async function createRoom(game: string, opts: { replaceState?: boolean } = {}): Promise<boolean> {
	const room = await enterRoom((switching) => api.post<Room>('/rooms', { game, switch: switching }), {
		creating: true,
		roomPath: (r) => `/sala/${r.code}`
	});
	if (!room) return false;
	await goto(`/sala/${room.code}`, { replaceState: !!opts.replaceState });
	return true;
}
