// What just happened, in the words of the table: the server's events of one action turned
// into the one or two results the card of the moment shows (Castles.svelte) before it goes
// on to the next question.
import { kindInfo, roleInfo, type GameEvent, type Kind, type Role } from './types';

export interface Result {
	/** The last event it tells. */
	seq: number;
	text: string;
	/** Cards the table saw: the one that proved a claim, the ones that fell. */
	cards: { role: Role; label: string; lost: boolean }[];
	/** How long it stays, in ms. */
	hold: number;
	/** A line that gives way as soon as something else happens. */
	small: boolean;
}

/** The same times as api/games/castles/pace.go, which the bots wait for: change them together. */
const holds = { small: 1500, steal: 2000, fight: 2600, loss: 2000, also: 600, out: 400 };

/** The longest queue: whoever is behind skips to the latest. */
export const MAX_QUEUE = 2;

const theRole = (r?: Role) => (!r ? '?' : `${r === 'guardian' ? 'a' : 'o'} ${roleInfo[r].name}`);
const coins = (n = 0) => `${n} ${n === 1 ? 'moeda' : 'moedas'}`;
const upper = (s: string) => s.charAt(0).toUpperCase() + s.slice(1);

/** The results in events, oldest first. name gives a player's name, "você" for this one. */
export function resultsOf(events: GameEvent[], name: (id?: string) => string): Result[] {
	const out: Result[] = [];
	let fight: Result | null = null;
	const add = (e: GameEvent, text: string, hold: number) => {
		const r: Result = { seq: e.seq, text, cards: [], hold, small: hold === holds.small };
		out.push(r);
		return r;
	};
	for (const e of events) {
		const who = name(e.player);
		const other = name(e.target);
		const last = out.at(-1);
		switch (e.type) {
			case 'challenge':
				fight = add(e, e.ok ? `${upper(who)} duvidou de ${other}: era blefe!` : `${upper(who)} duvidou de ${other}, mas era verdade.`, holds.fight);
				break;
			case 'proved':
				if (fight && e.role) {
					fight.seq = e.seq;
					fight.cards.push({ role: e.role, label: `${upper(who)} mostrou`, lost: false });
				}
				break;
			case 'siege':
				fight = add(
					e,
					!e.role
						? `${upper(who)} sitiou ${other}.`
						: e.ok
							? `${upper(who)} sitiou ${other} e acertou o palpite!`
							: `${upper(who)} sitiou ${other} com o palpite ${roleInfo[e.role].name} e errou: 7 moedas perdidas.`,
					holds.fight
				);
				break;
			case 'lose': {
				const r = fight ?? add(e, '', holds.loss);
				if (fight) r.hold += holds.also;
				r.seq = e.seq;
				r.text = `${r.text} ${upper(who)} perdeu ${theRole(e.role)}${!fight && e.kind === 'ambush' ? ' na Emboscada' : !fight && e.kind === 'siege' ? ' no Cerco' : ''}.`.trim();
				if (e.role) r.cards.push({ role: e.role, label: `${upper(who)} perdeu`, lost: true });
				break;
			}
			case 'out':
				if (last) {
					last.seq = e.seq;
					last.hold += holds.out;
					last.text = `${last.text.replace(/\.$/, '')} e está fora.`;
				}
				break;
			case 'coins':
				if (e.kind === 'steal') add(e, e.n ? `${upper(who)} saqueou ${coins(e.n)} de ${other}.` : `${upper(who)} saqueou ${other}, mas o saque não rendeu nada.`, holds.steal);
				else add(e, `${upper(who)} recebeu ${coins(e.n)}: ${kindInfo[e.kind as Kind]?.name ?? ''}.`, holds.small);
				break;
			case 'income':
				add(e, `${upper(who)} fez a Colheita: +1 moeda.`, holds.small);
				break;
			case 'blocked':
				add(e, `${who === 'você' ? 'Seu bloqueio' : `O bloqueio de ${who}`} valeu: nada de ${kindInfo[e.kind as Kind]?.name ?? 'ação'} para ${other}.`, holds.small);
				break;
			case 'exchange':
				add(e, `${upper(who)} trocou cartas com o baralho.`, holds.small);
				break;
		}
	}
	return out;
}

/** The result that decided the match, for its end screen: the server keeps the last events. */
export function lastResult(events: GameEvent[], name: (id?: string) => string): string {
	return resultsOf(events, name).at(-1)?.text ?? '';
}

/** Coins that change hands in an event: from a lord or the treasury ('') to the other. */
export function coinMove(e: GameEvent): { from: string; to: string; n: number } | null {
	switch (e.type) {
		case 'income':
			return { from: '', to: e.player ?? '', n: 1 };
		case 'coins':
			return e.n ? { from: e.kind === 'steal' ? (e.target ?? '') : '', to: e.player ?? '', n: e.n } : null;
		case 'declare':
			return e.kind === 'ambush' ? { from: e.player ?? '', to: '', n: kindInfo.ambush.cost! } : null;
		case 'siege':
			return { from: e.player ?? '', to: '', n: kindInfo.siege.cost! };
	}
	return null;
}
