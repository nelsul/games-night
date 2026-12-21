// Céu de Pipas, as the hub sees it: copy, art and screens. The hub finds this file by
// itself (lib/games.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import CoralArt from './art/suits/Coral.svelte';
import BlueArt from './art/suits/Blue.svelte';
import GoldArt from './art/suits/Gold.svelte';
import VioletArt from './art/suits/Violet.svelte';
import WindArt from './art/suits/Wind.svelte';
import KeyArt from './KeyArt.svelte';
import LobbyOptions from './LobbyOptions.svelte';
import Match from './Match.svelte';
import Title from './Title.svelte';
import { defaultOptions, FLIGHT_LEN, WIND_POINTS } from './types';

export const info: GameInfo = {
	id: 'pipas',
	name: 'Céu de Pipas',
	creators: ['Icaro4fonso'],
	tagline: 'Monte linhas de pipas e esvazie a mão primeiro',
	tags: 'Combinação · Estratégia · Leve',
	players: '2–7 jogadores',
	minutes: '~20 min',
	synopsis:
		'Das lajes acima das nuvens, todo mundo solta pipa no mesmo céu. Junte as suas em sequências de uma cor ou em grupos do mesmo número, encaixe nas linhas dos outros e remonte o céu inteiro para abrir espaço. Uma rabiola bem longa vai embora com o vento e leva mais uma pipa sua. Quem esvaziar a mão primeiro ganha o céu.',
	howTo: [
		`Cada pessoa começa com ${defaultOptions.start_tiles} pipas, de quatro cores, numeradas de 1 a 12.`,
		'As pipas sobem em linhas. A rabiola tem 3 ou mais da mesma cor, em sequência; a revoada tem 3 ou 4 do mesmo número, cada uma de uma cor.',
		`Sua primeira jogada é a decolagem: precisa somar ${defaultOptions.takeoff} pontos ou mais, só com pipas da sua mão.`,
		'Depois de decolar, encaixe pipas em qualquer linha e até desmonte as que já estão no céu. No fim da jogada, todas precisam estar completas.',
		'Não tem o que soltar? Puxe uma pipa do cesto, ou escolha uma das três do varal, e a vez passa.',
		`Uma rabiola com ${FLIGHT_LEN} pipas ou mais voa para longe e leva de carona uma pipa qualquer da sua mão.`,
		'Quem soltar a última pipa ganha. Os outros perdem os pontos que sobraram na mão.'
	],
	rolesLabel: 'Pipas',
	roles: [
		{ name: 'Raia', team: 'Coral', tone: 'good', art: CoralArt, text: 'A pipa clássica, de quatro pontas. Vai de 1 a 12.' },
		{ name: 'Peixinho', team: 'Azul', tone: 'good', art: BlueArt, text: 'Corpo redondo e rabo de peixe. Vai de 1 a 12.' },
		{ name: 'Pandorga', team: 'Amarela', tone: 'good', art: GoldArt, text: 'Seis lados e bastante papel. Vai de 1 a 12.' },
		{ name: 'Capucheta', team: 'Roxa', tone: 'good', art: VioletArt, text: 'Feita de uma folha dobrada, sem vareta. Vai de 1 a 12.' },
		{ name: 'Cata-vento', team: 'Coringa', tone: 'good', art: WindArt, text: `Vale por qualquer pipa numa linha. Na mão, no fim da partida, pesa ${WIND_POINTS} pontos.` }
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	LobbyOptions,
	screenshots: [
		{ src: '/games/pipas/screens/vez.jpg', caption: 'Toque ou arraste as pipas para montar suas linhas' },
		{ src: '/games/pipas/screens/encaixe.jpg', caption: 'As linhas que aceitam a pipa escolhida brilham' },
		{ src: '/games/pipas/screens/voo.jpg', caption: 'Rabiola longa vai embora com o vento' },
		{ src: '/games/pipas/screens/noite.jpg', caption: 'O dia passa conforme o cesto esvazia' },
		{ src: '/games/pipas/screens/fim.jpg', caption: 'Quem esvaziar a mão primeiro ganha o céu' }
	]
};

export default game;
