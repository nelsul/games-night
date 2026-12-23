// What the server sends for a Castles match (api/games/castles/view.go), plus the
// Portuguese names and texts of characters and actions.

export type Role = 'baron' | 'mercenary' | 'knight' | 'herald' | 'guardian';
export type Kind = 'income' | 'aid' | 'tax' | 'ambush' | 'steal' | 'exchange' | 'siege';
export type Phase = 'turn' | 'challenge' | 'block' | 'block_challenge' | 'lose' | 'exchange' | 'over';

export interface Card {
	id: number;
	role: Role;
	lost: boolean;
}

export interface PlayerView {
	id: string;
	coins: number;
	standing: number;
	fallen: Role[];
	out: boolean;
}

export interface PendingView {
	actor: string;
	kind: Kind;
	target?: string;
	claim?: Role;
	blocker?: string;
	block_claim?: Role;
	waiting: string[];
	deadline?: string;
}

export interface GameEvent {
	seq: number;
	type: 'declare' | 'income' | 'coins' | 'challenge' | 'proved' | 'block' | 'blocked' | 'lose' | 'out' | 'siege' | 'exchange' | 'win';
	player?: string;
	target?: string;
	kind?: string;
	role?: Role;
	n?: number;
	ok?: boolean;
}

export interface Options {
	siege_guess: boolean;
	start_coins: number;
	forced_siege: boolean;
	react_seconds: number;
	tips: boolean;
}

export const defaultOptions: Options = {
	siege_guess: true,
	start_coins: 2,
	forced_siege: true,
	react_seconds: 20,
	tips: true
};

export interface MatchView {
	phase: Phase;
	/** This moment's number: an answer sends it back, and is refused if the table moved on. */
	step?: number;
	players: PlayerView[];
	turn: string;
	pending?: PendingView;
	loser?: string;
	deck: number;
	copies: number;
	events: GameEvent[];
	winner?: string;
	options: Options;
	server_time: string;
	me: {
		hand: Card[];
		drawn: Card[];
		keep: number;
		out: boolean;
		can: string[];
		owe?: 'challenge' | 'ambush' | 'siege';
	};
	hands?: Record<string, Card[]>;
	/** Who lost their last card, in order (absent in matches from before it was kept). */
	out?: string[];
}

export const roles: Role[] = ['baron', 'mercenary', 'knight', 'herald', 'guardian'];

export const roleInfo: Record<Role, { name: string; action: string; block?: string; text: string; color: string }> = {
	baron: {
		name: 'Barão',
		action: 'Tributo: +3 moedas',
		block: 'Bloqueia o Dízimo do Povo',
		text: 'Cobra impostos dos vassalos. Pega 3 moedas e impede que outros peçam o Dízimo.',
		color: '#d9a441'
	},
	mercenary: {
		name: 'Mercenário',
		action: 'Emboscada: paga 3, o alvo perde uma carta',
		text: 'Por 3 moedas, ataca um lorde de surpresa: ele perde uma carta, se ninguém impedir.',
		color: '#b8433a'
	},
	knight: {
		name: 'Cavaleiro',
		action: 'Saque: toma 2 moedas de alguém',
		block: 'Bloqueia o Saque',
		text: 'Saqueia as terras vizinhas e leva 2 moedas. Também defende as suas de outro saque.',
		color: '#5d7fb8'
	},
	herald: {
		name: 'Arauto',
		action: 'Diplomacia: compra 2 cartas e devolve 2',
		block: 'Bloqueia o Saque',
		text: 'Negocia com outras cortes: troca seus personagens por outros do baralho. Também impede saques.',
		color: '#4f9a6a'
	},
	guardian: {
		name: 'Guardiã',
		action: 'Não tem ação própria',
		block: 'Bloqueia a Emboscada',
		text: 'Protege as muralhas: nenhuma Emboscada passa por ela.',
		color: '#8a6bbf'
	}
};

/** The actions each character can block (the server's blockersOf, turned around). */
export const blocksOf: Record<Role, Kind[]> = {
	baron: ['aid'],
	mercenary: [],
	knight: ['steal'],
	herald: ['steal'],
	guardian: ['ambush']
};

export const kindInfo: Record<Kind, { name: string; short: string; claim?: Role; cost?: number; target?: boolean; text: string }> = {
	income: { name: 'Colheita', short: '+1', text: 'Pega 1 moeda. Ninguém pode impedir.' },
	aid: { name: 'Dízimo do Povo', short: '+2', text: 'Pega 2 moedas. Quem afirmar ser Barão pode bloquear.' },
	tax: { name: 'Tributo', short: '+3', claim: 'baron', text: 'Afirma ser Barão e pega 3 moedas.' },
	steal: { name: 'Saque', short: '+2', claim: 'knight', target: true, text: 'Afirma ser Cavaleiro e toma 2 moedas de alguém.' },
	ambush: { name: 'Emboscada', short: '-3', claim: 'mercenary', cost: 3, target: true, text: 'Afirma ser Mercenário: paga 3 e o alvo perde uma carta.' },
	exchange: { name: 'Diplomacia', short: 'troca', claim: 'herald', text: 'Afirma ser Arauto: compra 2 cartas e devolve 2.' },
	siege: { name: 'Cerco', short: '-7', cost: 7, target: true, text: 'Paga 7. Ninguém pode impedir.' }
};

export const kinds: Kind[] = ['income', 'aid', 'tax', 'steal', 'ambush', 'exchange', 'siege'];

export const reactChoices = [0, 10, 20, 30];
export const coinChoices = [1, 2, 3];
