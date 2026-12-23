// Retrospectives (retrospectivas): status lines in pt-BR and small helpers shared by the home,
// the list and a retrospective's page. The API decides everything; here things are only said.
import type { PublicUser, Retro, RetroAward, RetroSummary } from './api';

export function people(n: number): string {
	return `${n} ${n === 1 ? 'pessoa' : 'pessoas'}`;
}

export function awards(n: number): string {
	return `${n} ${n === 1 ? 'prêmio' : 'prêmios'}`;
}

export function votes(n: number): string {
	return `${n} ${n === 1 ? 'voto' : 'votos'}`;
}

/** Where a retrospective stands and what comes next, for lists. */
export function retroStatusLine(s: RetroSummary): string {
	switch (s.status) {
		case 'open':
			return s.awards ? `Criando prêmios · ${awards(s.awards)}` : `Criando prêmios · ${people(s.members)}`;
		case 'voting':
			return s.my_votes >= s.awards ? 'Votação aberta · você já votou' : `Vote agora · faltam ${s.awards - s.my_votes} de ${s.awards}`;
		case 'reveal':
			return `Revelação ao vivo · ${s.revealed} de ${s.awards}`;
		default:
			return `Encerrada · ${awards(s.awards)}`;
	}
}

/** The retrospective to show on the home card: the first still going (the API lists those first). */
export function currentRetro(list: RetroSummary[]): RetroSummary | undefined {
	return list.find((s) => s.status !== 'done');
}

/** Ideas for awards, offered while the list is short. */
export const awardIdeas = [
	'Quem mais dorme',
	'Quem mais trabalha',
	'Mais popular',
	'Mais falante',
	'Sempre atrasado',
	'Rei ou rainha do meme',
	'Some do grupo',
	'Melhor conselho',
	'Mais animado do rolê',
	'Quem mais reclama'
];

/** "Ana", "Ana e Bia", "Ana, Bia e Caio". */
export function nameList(users: PublicUser[], me = ''): string {
	const names = users.map((u) => (u.id === me ? 'Você' : u.name));
	if (names.length <= 1) return names[0] ?? '';
	return `${names.slice(0, -1).join(', ')} e ${names[names.length - 1]}`;
}

/** What a revealed award's winners got: "3 de 5 votos". */
export function winnerVotes(a: RetroAward): string {
	const top = a.results[0]?.votes ?? 0;
	return `${top} de ${votes(a.votes)}`;
}

/** How many awards each member won, most first. Ties share the award, and the place: 1, 1, 3. */
export function podium(retro: Retro): { user: PublicUser; wins: number; place: number }[] {
	const wins = new Map<string, { user: PublicUser; wins: number }>();
	for (const a of retro.awards) {
		if (!a.revealed) continue;
		for (const u of a.winners) {
			const w = wins.get(u.id) ?? { user: u, wins: 0 };
			w.wins++;
			wins.set(u.id, w);
		}
	}
	const list = [...wins.values()].sort((x, y) => y.wins - x.wins || x.user.name.localeCompare(y.user.name, 'pt-BR'));
	return list.map((w) => ({ ...w, place: 1 + list.filter((o) => o.wins > w.wins).length }));
}
