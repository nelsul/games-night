// Floating tips for beginners. Each tip shows once per phone, the first time its moment
// comes up, pointing at the part of the screen it talks about (an element with
// data-tip="<anchor>"). Tips only read the player's own view: nothing here knows more
// than the player does.
import { kindInfo, roleInfo, type MatchView } from './types';

export interface Tip {
	id: string;
	/** The data-tip value of the element the balloon points at. */
	anchor: string;
	title: string;
	text: string;
	/** The text for a mouse, when it tells to tap something (Tip shows it on computers). */
	click?: string;
	when: (m: MatchView, me: string) => boolean;
}

const myTurn = (m: MatchView, me: string) => m.phase === 'turn' && m.turn === me && !m.me.out;
const coins = (m: MatchView, me: string) => m.players.find((p) => p.id === me)?.coins ?? 0;

/** In order of priority: when two tips fit, the first one shows. */
export const tips: Tip[] = [
	{
		id: 'castles',
		anchor: 'hand',
		title: 'Suas cartas',
		text: 'Você tem 2 cartas, cada uma com um personagem que só você vê. Cada carta mostra o que ela faz; toque para virá-la e escondê-la de quem espia. Perdeu as duas? Está fora.',
		click: 'Você tem 2 cartas, cada uma com um personagem que só você vê. Cada carta mostra o que ela faz; clique para virá-la e escondê-la de quem espia. Perdeu as duas? Está fora.',
		when: (m) => m.phase !== 'over' && !m.me.out
	},
	{
		id: 'forced',
		anchor: 'actions',
		title: 'Cerco obrigatório',
		text: 'Com 10 moedas ou mais, a única ação permitida é o Cerco.',
		when: (m, me) => myTurn(m, me) && m.options.forced_siege && coins(m, me) >= 10
	},
	{
		id: 'siege',
		anchor: 'act-siege',
		title: 'Cerco liberado',
		text: 'Com 7 moedas você pode fazer um Cerco e tirar uma carta de alguém. Ninguém pode impedir o Cerco.',
		when: (m, me) => myTurn(m, me) && m.me.can.includes('siege') && !m.options.siege_guess
	},
	{
		id: 'siege_guess',
		anchor: 'act-siege',
		title: 'Cerco com palpite',
		text: 'Com 7 moedas você pode sitiar, mas precisa adivinhar um personagem do alvo. Errou? Perde as moedas. Olhe as cartas abertas e o que o alvo já afirmou ter.',
		when: (m, me) => myTurn(m, me) && m.me.can.includes('siege') && m.options.siege_guess
	},
	{
		id: 'ambush',
		anchor: 'act-ambush',
		title: 'Emboscada',
		text: `Com 3 moedas você pode afirmar ser ${roleInfo.mercenary.name} e tirar uma carta do alvo. O alvo pode se defender dizendo que tem a ${roleInfo.guardian.name}.`,
		when: (m, me) => myTurn(m, me) && m.me.can.includes('ambush')
	},
	{
		id: 'turn',
		anchor: 'actions',
		title: 'Sua vez',
		text: `${kindInfo.income.name} é segura: +1 moeda e ninguém impede. As outras ações rendem mais, mas podem ser bloqueadas ou contestadas.`,
		when: myTurn
	},
	{
		id: 'bluff',
		anchor: 'actions',
		title: 'Pode blefar',
		text: 'Você pode usar a ação de qualquer personagem, mesmo sem tê-lo. Mas se alguém duvidar e você não tiver, você perde uma carta.',
		when: (m, me) => myTurn(m, me) && m.events.some((e) => e.type === 'declare' || e.type === 'income')
	},
	{
		id: 'target',
		anchor: 'react',
		title: 'Você é o alvo',
		text: 'Você pode bloquear afirmando ter o personagem que defende dessa ação, ou aceitar o que vem.',
		when: (m, me) => m.phase === 'block' && m.pending?.target === me && m.me.can.some((c) => c.startsWith('block:'))
	},
	{
		id: 'block_aid',
		anchor: 'react',
		title: 'Bloquear o Dízimo',
		text: `Qualquer um pode bloquear o Dízimo do Povo afirmando ser ${roleInfo.baron.name}.`,
		when: (m) => m.phase === 'block' && m.pending?.kind === 'aid' && m.me.can.includes('block:baron')
	},
	{
		id: 'doubt',
		anchor: 'react',
		title: 'Duvidar',
		text: 'Alguém afirmou ter um personagem. Se achar que é blefe, duvide: quem estiver errado perde uma carta. Quem prova troca a carta por outra do baralho.',
		when: (m) => (m.phase === 'challenge' || m.phase === 'block_challenge') && m.me.can.includes('challenge')
	},
	{
		id: 'notes',
		anchor: 'notes',
		title: 'Anote seus palpites',
		text: 'Toque nas cartas de um rival para anotar quem você acha que ele tem. Só você vê, e não é obrigatório.',
		click: 'Clique nas cartas de um rival para anotar quem você acha que ele tem. Só você vê, e não é obrigatório.',
		when: (m, me) => m.phase !== 'over' && !m.me.out && !!m.pending?.claim && m.pending.actor !== me && !m.me.can.includes('lose')
	},
	{
		id: 'timer',
		anchor: 'timer',
		title: 'Tempo para reagir',
		text: 'Quando o tempo acaba, a jogada segue como se todo mundo tivesse passado.',
		when: (m) => !!m.pending?.deadline && m.me.can.includes('pass')
	},
	{
		id: 'lose',
		anchor: 'react',
		title: 'Perder uma carta',
		text: 'Escolha qual carta entregar. Ela fica aberta para todos, então pense no que quer esconder.',
		when: (m) => m.me.can.includes('lose')
	},
	{
		id: 'exchange',
		anchor: 'react',
		title: 'Diplomacia',
		text: 'Escolha quais cartas ficam com você, entre as suas e as que vieram do baralho. As outras voltam para o baralho sem ninguém ver.',
		when: (m) => m.me.can.includes('keep')
	},
	{
		id: 'fallen',
		anchor: 'seats',
		title: 'Cartas abertas',
		text: 'As cartas perdidas ficam abertas. Conte quantos de cada já saíram para pegar blefes.',
		when: (m) => m.players.some((p) => p.fallen.length > 0) && !m.me.out
	},
	{
		id: 'out',
		anchor: 'seats',
		title: 'Você caiu',
		text: 'Você perdeu suas cartas, mas dá para acompanhar o resto da partida daqui.',
		when: (m) => m.me.out && m.phase !== 'over'
	}
];

const SEEN = 'castles.tips.seen';
const OFF = 'castles.tips.off';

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
