// Match history, game rankings and achievements (api/history.go, api/achievements.go): the
// API's shapes, the calls, and how the site words them.
import { api, background } from './api';
import { gameList, games } from './games';

// ---- Match history ----

/** One player in a finished or stopped match, as the game told the hub how it ended. */
export interface MatchPlayer {
	id: string;
	name: string;
	avatar_url: string;
	is_bot: boolean;
	/**
	 * 1 for the winners (who share it), then 2, 3…; 0 when the game doesn't place anyone (cooperative
	 * games, a match that ended without a ranking); null when the game doesn't say.
	 */
	place: number | null;
	won: boolean | null;
	/** The side, when the game has sides ("Devs"), or "". */
	team: string;
	score: number | null;
}

export interface MatchEntry {
	id: string;
	game: string;
	/** The room's code back then (codes are reused). */
	room: string;
	/** stopped: the host ended it early. */
	status: 'finished' | 'stopped';
	/** Had winners and losers, so it counts for the game's ranking. */
	ranked: boolean;
	/** The game's public one-liner, pt-BR, or "". */
	summary: string;
	ended_at: string;
	me: MatchPlayer;
	/** Everyone who played, me included, in seat order. */
	players: MatchPlayer[];
	/** How many achievements I earned in it. */
	unlocked: number;
}

/** My latest matches that ended, newest first. */
export function myMatches(limit = 10): Promise<MatchEntry[]> {
	return api.get<MatchEntry[]>(`/me/matches?limit=${limit}`);
}

export type ResultTone = 'win' | 'lose' | 'coop' | 'stopped' | 'done';

export interface MatchResult {
	/** "Venceu", "2º lugar", "Time Devs venceu"… */
	label: string;
	/** A second line, when there is one (the cooperative summary). */
	detail: string;
	tone: ResultTone;
}

/** A side's name as a subject: "Devs" reads "Time Devs", "Turma do 301" stays as it is. */
function teamName(team: string): string {
	return /^(time|turma|equipe|os|as)\s/i.test(team) ? team : `Time ${team}`;
}

/**
 * How a match went for me, in a few words. A match that wasn't ranked had no winners and losers:
 * a cooperative game's (its GameInfo says so), or a competitive one that ended without a
 * ranking (a host ending Banco Manaux early). Both report place 0 for everyone, so the game's
 * own word decides which; the summary tells the rest.
 */
export function matchResult(m: MatchEntry): MatchResult {
	const me = m.me;
	if (m.status === 'stopped') return { label: 'Encerrada antes do fim', detail: '', tone: 'stopped' };
	if (!m.ranked) {
		return games[m.game]?.info.cooperative
			? { label: 'Cooperativo', detail: m.summary, tone: 'coop' }
			: { label: 'Partida concluída', detail: m.summary, tone: 'done' };
	}
	if (me.team && me.won !== null) {
		return me.won
			? { label: `${teamName(me.team)} venceu`, detail: '', tone: 'win' }
			: { label: 'Seu time perdeu', detail: '', tone: 'lose' };
	}
	if (me.won || me.place === 1) return { label: 'Venceu', detail: '', tone: 'win' };
	if (me.place !== null && me.place > 1) {
		// Places only matter when there are more than winners and everyone else.
		const placed = m.players.some((p) => (p.place ?? 0) > 2);
		return { label: placed ? `${me.place}º lugar` : 'Perdeu', detail: '', tone: 'lose' };
	}
	if (me.won === false) return { label: 'Perdeu', detail: '', tone: 'lose' };
	// The game didn't say how it went for me.
	return { label: 'Partida concluída', detail: m.summary, tone: 'done' };
}

const relative = new Intl.RelativeTimeFormat('pt-BR', { numeric: 'auto' });
const dayMonth = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'short' });
const dayMonthYear = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'short', year: 'numeric' });

function midnight(d: Date): number {
	return new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();
}

/** "agora mesmo", "há 5 minutos", "há 3 horas", "ontem", "há 4 dias", "2 de nov." */
export function relativeTime(iso: string, now = new Date()): string {
	const t = new Date(iso);
	const minutes = Math.floor((now.getTime() - t.getTime()) / 60_000);
	if (minutes < 1) return 'agora mesmo';
	if (minutes < 60) return relative.format(-minutes, 'minute');
	const days = Math.round((midnight(now) - midnight(t)) / 86_400_000);
	if (days <= 0) return relative.format(-Math.floor(minutes / 60), 'hour');
	if (days < 7) return relative.format(-days, 'day');
	return (t.getFullYear() === now.getFullYear() ? dayMonth : dayMonthYear).format(t);
}

// ---- Rankings ----

export type RankingScope = 'all' | 'friends';

export interface RankingRow {
	/** Ties share a position. */
	position: number;
	id: string;
	name: string;
	avatar_url: string;
	matches: number;
	wins: number;
}

export interface Ranking {
	game: string;
	/** The game has had a ranked match (cooperative games never do). */
	ranked: boolean;
	/** The top 20, plus my own row when I'm further down. */
	rows: RankingRow[];
}

/** A game's ranking: everyone, or me and my friends. */
export function gameRanking(game: string, scope: RankingScope): Promise<Ranking> {
	return api.get<Ranking>(`/games/${encodeURIComponent(game)}/ranking?scope=${scope}`);
}

/** Wins over matches, as a whole percentage. */
export function winRate(row: RankingRow): number {
	return row.matches ? Math.round((row.wins / row.matches) * 100) : 0;
}

// ---- Achievements ----

export interface Achievement {
	key: string;
	/** The game it belongs to, or "" for the general ones. */
	game: string;
	name: string;
	description: string;
	unlocked_at: string | null;
	/** Unlocked, and I haven't been told yet. */
	new: boolean;
}

export interface Achievements {
	total: number;
	unlocked: number;
	/** The general ones first, then each game's. */
	items: Achievement[];
}

/** Every achievement and where I stand on it; only one game's with game. */
export function myAchievements(game?: string): Promise<Achievements> {
	return api.get<Achievements>(game ? `/me/achievements?game=${encodeURIComponent(game)}` : '/me/achievements');
}

/**
 * The achievements I unlocked and haven't been told about. A background call: it never throws
 * and never sends anyone to the login page (nothing to tell, then).
 */
export async function unseenAchievements(): Promise<Achievement[]> {
	const res = await background<Achievements>('GET', '/me/achievements?new=1');
	return res.status === 200 ? (res.data?.items ?? []).filter((a) => a.new) : [];
}

/** I've been told about these achievements (only these: one unlocked meanwhile still shows later). */
export async function markAchievementsSeen(keys: string[]): Promise<void> {
	if (keys.length) await background('POST', '/me/achievements/seen', { keys });
}

/** A game's name from the registry; the id when this version of the site doesn't have it. */
export function gameName(id: string): string {
	return games[id]?.info.name ?? id;
}

const unlockedFmt = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'long' });
const unlockedFmtYear = new Intl.DateTimeFormat('pt-BR', { day: 'numeric', month: 'long', year: 'numeric' });

/** "12 de dezembro" (with the year when it isn't this one). */
export function unlockedOn(iso: string, now = new Date()): string {
	const t = new Date(iso);
	return (t.getFullYear() === now.getFullYear() ? unlockedFmt : unlockedFmtYear).format(t);
}

/** The most recently unlocked first. */
export function recentlyUnlocked(items: Achievement[], count: number): Achievement[] {
	return items
		.filter((a) => a.unlocked_at)
		.sort((a, b) => (b.unlocked_at ?? '').localeCompare(a.unlocked_at ?? ''))
		.slice(0, count);
}

export interface AchievementGroup {
	/** "" for the general ones. */
	game: string;
	name: string;
	items: Achievement[];
	unlocked: number;
}

/** "Geral" first, then one group per game in the site's game order (unknown games last). */
export function groupAchievements(items: Achievement[]): AchievementGroup[] {
	const byGame = new Map<string, Achievement[]>();
	for (const a of items) {
		const list = byGame.get(a.game);
		if (list) list.push(a);
		else byGame.set(a.game, [a]);
	}
	const order = ['', ...gameList.map((g) => g.info.id)];
	const keys = [...byGame.keys()].sort((a, b) => {
		const i = order.indexOf(a);
		const j = order.indexOf(b);
		return (i < 0 ? order.length : i) - (j < 0 ? order.length : j);
	});
	return keys.map((game) => {
		const list = byGame.get(game) ?? [];
		return { game, name: game ? gameName(game) : 'Geral', items: list, unlocked: list.filter((a) => a.unlocked_at).length };
	});
}
