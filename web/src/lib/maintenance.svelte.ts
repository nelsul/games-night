// Games an admin took off the table for a while (api/maintenance.go). They stay listed and
// their pages stay open, but nobody can create a room for them or start a match: the server
// refuses, and the site says so up front. Loaded from the catalog (GET /api/games) when the
// site opens and again whenever it comes back to the screen; a lobby learns it from its own
// room snapshots instead.
import { background, type Game, type GameMaintenance } from './api';

export const MAINTENANCE_MSG = 'Este jogo está em manutenção. Tente de novo mais tarde.';

export const maintenance = $state<{ games: Record<string, GameMaintenance> }>({ games: {} });

export async function refreshMaintenance(): Promise<void> {
	const { status, data } = await background<Game[]>('GET', '/games');
	if (status !== 200 || !data) return; // keep what we had
	maintenance.games = Object.fromEntries(data.filter((g) => g.maintenance).map((g) => [g.id, g.maintenance!]));
}

/** Sets one game's state after an admin changed it here, without waiting for a refresh. */
export function setMaintenance(id: string, m: GameMaintenance | null): void {
	const next = { ...maintenance.games };
	if (m) next[id] = m;
	else delete next[id];
	maintenance.games = next;
}
