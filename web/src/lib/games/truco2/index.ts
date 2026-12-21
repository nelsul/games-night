// Truco 2, as the hub sees it: copy, art and screens. The hub finds this file by itself
// (lib/games.ts), so the game never has to edit hub code.
//
// The game, its rules and its look are the Truco-2 group's (github.com/Truco-2: truco2-api
// and truco2-client); this is that game written again for the hub.
import type { GameInfo, GameModule } from '$lib/games';
import Match from './Truco2.svelte';
import Title from './Title.svelte';
import KeyArt from './KeyArt.svelte';
import RoleVira from './art/RoleVira.svelte';
import RoleManilha from './art/RoleManilha.svelte';
import RoleZap from './art/RoleZap.svelte';
import RoleBack from './art/RoleBack.svelte';
import { howTo } from './rules';

export const info: GameInfo = {
	id: 'truco2',
	name: 'Truco 2',
	creators: ['RonaldKauan', 'Icaro4fonso', 'r-fael', 'nelsul'],
	tagline: 'Diga quantos turnos vai vencer. Quem erra o blefe perde uma carta',
	tags: 'Cartas · Blefe · Eliminação',
	players: '2 a 7 jogadores',
	minutes: '~15 min',
	synopsis:
		'Todo mundo começa com cinco cartas. A cada rodada vira uma carta na mesa, e a carta seguinte a ela é a manilha, que ganha de todas. Antes de jogar, cada um diz quantos turnos da rodada vai vencer: é o seu blefe. Depois é carta na mesa, a mais forte leva o turno. Quem não fizer exatamente o que disse perde uma carta para o resto da partida, e quem ficar sem carta está fora. Ganha quem sobrar.',
	howTo,
	rolesLabel: 'Cartas',
	roles: [
		{ name: 'Vira', team: 'No meio da mesa', tone: 'good', art: RoleVira, text: 'A carta virada no começo de cada rodada. Ela não joga: só diz qual é a manilha.' },
		{ name: 'Manilha', team: 'Ganha de todas', tone: 'good', art: RoleManilha, text: 'As quatro cartas seguintes à vira. Com a vira num 7, são as damas; com a vira num 3, os quatros.' },
		{ name: 'Zap', team: 'A maior de todas', tone: 'good', art: RoleZap, text: 'A manilha de paus. Entre manilhas o naipe decide, e paus é o mais forte.' },
		{ name: 'Carta perdida', team: 'Blefe errado', tone: 'bad', art: RoleBack, text: 'Cada blefe errado custa uma carta nas rodadas seguintes. Sem cartas, você sai da mesa.' }
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	screenshots: [
		{ src: '/games/truco2/screens/blefe.jpg', caption: 'A vira no meio da mesa e a hora do blefe' },
		{ src: '/games/truco2/screens/mesa.jpg', caption: 'Carta na mesa: a mais forte leva o turno' },
		{ src: '/games/truco2/screens/rodada.jpg', caption: 'Quem errou o blefe perde uma carta' },
		{ src: '/games/truco2/screens/fim.jpg', caption: 'Ganha quem sobrar com cartas' }
	]
};

export default game;
