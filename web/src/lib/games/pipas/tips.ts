// Balloons for beginners. Each one shows once per phone, the first time its moment comes
// up, pointing at the part of the screen it talks about (an element with
// data-tip="<anchor>"). They only read what the player already sees.
import { flies, type Check, type Draft } from './draft';
import type { MatchView } from './types';

export interface Now {
	view: MatchView;
	me: string;
	myTurn: boolean;
	draft: Draft;
	check: Check;
	/** How many kites are selected. */
	picked: number;
}
export interface Tip {
	id: string;
	/** The data-tip value of the element the balloon points at. */
	anchor: string;
	title: string;
	text: string | ((n: Now) => string);
	/** The text for a mouse, when it tells to tap something. */
	click?: string;
	when: (n: Now) => boolean;
}

const ground = (n: Now) => !n.draft.free && n.view.options.takeoff > 0;

/** In order of priority: when two fit, the first one shows. */
export const tips: Tip[] = [
	{
		id: 'strip',
		anchor: 'strip',
		title: 'Nova linha',
		text: 'Toque aqui, ou em qualquer pedaço vazio do céu, para soltar as pipas escolhidas numa linha nova.',
		click: 'Clique aqui, ou em qualquer pedaço vazio do céu, para soltar as pipas escolhidas numa linha nova.',
		when: (n) => n.myTurn && n.picked > 1 && n.check.placed === 0
	},
	{
		id: 'hand',
		anchor: 'hand',
		title: 'Suas pipas',
		text: 'Toque nas que formam uma linha e depois no céu, ou arraste. Dois toques mandam a pipa direto para o melhor lugar.',
		click: 'Clique nas que formam uma linha e depois no céu, ou arraste. Dois cliques mandam a pipa direto para o melhor lugar.',
		when: (n) => n.myTurn && n.picked === 0 && !n.check.dirty
	},
	{
		id: 'takeoff',
		anchor: 'takeoff',
		title: 'Primeiro, a decolagem',
		text: (n) => `Sua primeira jogada precisa somar ${n.view.options.takeoff} pontos, só com pipas da sua mão. Vale juntar várias linhas.`,
		when: (n) => n.myTurn && ground(n)
	},
	{
		id: 'draw',
		anchor: 'basket',
		title: 'Sem jogada?',
		text: 'Puxe uma pipa do cesto ou escolha uma do varal. Isso encerra a sua vez.',
		when: (n) => n.myTurn && n.view.me.has_play === false && !n.check.dirty
	},
	{
		id: 'ride',
		anchor: 'ride',
		title: 'Essa vai voar!',
		text: 'Rabiola com 6 pipas ou mais vai embora do céu e leva uma pipa de carona. Coloque no “+” a que mais atrapalha você.',
		when: (n) => n.myTurn && n.draft.groups.some((g) => flies(g, n.draft) && !g.ride) && n.draft.hand.length > 0
	},
	{
		id: 'rearrange',
		anchor: 'sky',
		title: 'O céu é de todo mundo',
		text: 'Agora que você decolou, pode mexer nas linhas de qualquer pessoa. No fim da jogada, todas precisam estar completas.',
		when: (n) => n.myTurn && n.draft.free && n.view.sky.length > 1
	},
	{
		id: 'wind',
		anchor: 'wind',
		title: 'Cata-vento',
		text: 'Vale por qualquer pipa. Mas não fique com ele na mão: no fim, são 20 pontos contra você.',
		when: (n) => n.myTurn && n.draft.hand.some((t) => t.s === 'wind')
	},
	{
		id: 'plan',
		anchor: 'hand',
		title: 'Planeje enquanto espera',
		text: 'Dá para montar a próxima jogada na vez dos outros. Se o céu mudar, ela se ajusta.',
		when: (n) => !n.myTurn && n.view.turn_no > n.view.players.length
	},
	{
		id: 'few',
		anchor: 'seats',
		title: 'Alguém está quase lá',
		text: 'O número é quantas pipas a pessoa ainda tem na mão. Quem zerar primeiro ganha o céu.',
		when: (n) => n.view.players.some((p) => p.id !== n.me && p.tiles <= 3)
	}
];

const SEEN = 'pipas.tips.seen';
const OFF = 'pipas.tips.off';

// Private windows may refuse storage: then tips just show again next time.
export function seenTips(): Set<string> {
	try {
		return new Set(JSON.parse(localStorage.getItem(SEEN) ?? '[]'));
	} catch {
		return new Set();
	}
}

export function markSeen(seen: Set<string>) {
	try {
		localStorage.setItem(SEEN, JSON.stringify([...seen]));
	} catch {
		/* ignore */
	}
}

export function tipsOff(): boolean {
	try {
		return localStorage.getItem(OFF) === '1';
	} catch {
		return false;
	}
}

export function setTipsOff(off: boolean) {
	try {
		if (off) localStorage.setItem(OFF, '1');
		else {
			localStorage.removeItem(OFF);
			localStorage.removeItem(SEEN);
		}
	} catch {
		/* ignore */
	}
}
