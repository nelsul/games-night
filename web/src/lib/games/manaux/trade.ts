// What a trade means beyond its list: the groups it closes and the ones it breaks up,
// for the offer someone gets (Manaux.svelte) and the one being made (hud/TradeSheet.svelte).
import type { MatchView } from './types';

export interface GroupChanges {
	/** Groups I'd have whole, and ones I'd no longer have whole. */
	closes: string[];
	breaks: string[];
	/** Groups the other side would have whole. */
	theirs: string[];
}

/** What changes when `me` gives some spaces to `other` and gets some back. */
export function groupChanges(match: MatchView, me: string, other: string, gives: number[], gets: number[]): GroupChanges {
	const after = [...match.owner];
	for (const i of gives) after[i] = other;
	for (const i of gets) after[i] = me;
	const has = (owner: string[], who: string, g: number) => match.board.every((sp, i) => sp.kind !== 'prop' || sp.group !== g || owner[i] === who);
	const out: GroupChanges = { closes: [], breaks: [], theirs: [] };
	match.groups.forEach((group, g) => {
		const [had, have] = [has(match.owner, me, g), has(after, me, g)];
		if (have && !had) out.closes.push(group.name);
		if (had && !have) out.breaks.push(group.name);
		if (has(after, other, g) && !has(match.owner, other, g)) out.theirs.push(group.name);
	});
	return out;
}

/** The changes as short lines, the good ones first. */
export function groupNotes(c: GroupChanges, other: string): { text: string; bad: boolean }[] {
	const names = (list: string[]) => `${list.length > 1 ? 'os grupos' : 'o grupo'} ${list.join(' e ')}`;
	const out: { text: string; bad: boolean }[] = [];
	if (c.closes.length) out.push({ text: `Fecha ${names(c.closes)} para você`, bad: false });
	if (c.breaks.length) out.push({ text: `Desfaz ${names(c.breaks)}, que você tem completo${c.breaks.length > 1 ? 's' : ''}`, bad: true });
	if (c.theirs.length) out.push({ text: `Fecha ${names(c.theirs)} para ${other}`, bad: true });
	return out;
}
