// CardVerse, as the hub sees it: copy, art and screens. The hub finds this file by
// itself (lib/games.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import Match from './Multiverso.svelte';
import LobbyOptions from './LobbyOptions.svelte';
import type { Room } from '$lib/api';
import Title from './Title.svelte';
import KeyArt from './KeyArt.svelte';
import Criatura from './art/Criatura.svelte';
import Acao from './art/Acao.svelte';
import Reacao from './art/Reacao.svelte';

export const info: GameInfo = {
	id: 'multiverso',
	name: 'CardVerse',
	creators: ['EmmusSouza'],
	tagline: 'Cartas de universos diferentes, um dado e partidas rápidas',
	tags: 'Cartas · Duelo · Dados',
	players: '2–4 jogadores',
	minutes: '~5 min',
	synopsis:
		'Um jogo de cartas rápido, para jogar no celular. Cada coleção é um universo com o seu jeito de jogar: gatos no espaço e a sorte do dado, cães do velho oeste e os duelos, macacos cyberpunk e a sabotagem. Todas seguem as mesmas regras, então qualquer deck enfrenta qualquer outro. Baixe criaturas, use ações e vire reações, e deixe o dado decidir os momentos de risco.',
	howTo: [
		'Cada pessoa tem 20 de vida e quem chegar a zero perde. Em cada turno você compra 1 carta e joga até 2.',
		'Criaturas (até 3 na mesa) atacam no mesmo turno em que entram: uma criatura do adversário ou direto ele. Ações funcionam na hora. A reação fica virada para baixo e dispara sozinha quando a condição acontece.',
		'Segure qualquer carta para ler o texto inteiro dela. O deck tem 15 cartas por coleção, e dá para ver as cartas uma a uma, com tudo explicado, antes de escolher. Criaturas com Escudo precisam ser atacadas antes do jogador: não dá para bater direto em quem tem um Escudo na mesa. Cartas com um dado rolam 1D6 e o resultado decide o efeito, e um 6 de cartas especiais tem animação própria.'
	],
	roles: [
		{ name: 'Criaturas', team: 'O seu deck', tone: 'good', art: Criatura, text: 'Ficam no campo, atacam e protegem você. Têm ataque (ATQ) e vida (PV).' },
		{ name: 'Ações', team: 'O seu deck', tone: 'good', art: Acao, text: 'Efeito imediato: dano, cura, cartas, e depois vão para o cemitério.' },
		{ name: 'Reações', team: 'O seu deck', tone: 'good', art: Reacao, text: 'Viradas para baixo, disparam sozinhas quando a condição da carta acontece: uma criatura sua vai levar dano ou cair, ou um adversário rola o dado.' }
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	LobbyOptions,
	screenshots: [
		{ src: '/games/multiverso/screens/escolha.webp', caption: 'Escolha a coleção do seu deck e o tapete da sua mesa' },
		{ src: '/games/multiverso/screens/deck.webp', caption: 'Ver deck: uma carta por vez, com o que cada selo significa' },
		{ src: '/games/multiverso/screens/tutorial.webp', caption: 'Um tutorial curto na primeira partida' },
		{ src: '/games/multiverso/screens/mesa.webp', caption: 'A mesa cabe na tela, com o ataque e a vida de cada criatura à vista' },
		{ src: '/games/multiverso/screens/cemiterio.webp', caption: 'O cemitério de cada jogador é público e dá para ler cada carta' }
	],
	whyNotStart(room: Room) {
		const teams = !!((room.options ?? {}) as { teams?: boolean }).teams;
		if (teams && room.players.length !== 4) return '2 contra 2 precisa de exatamente 4 pessoas.';
		return null;
	}
};

export default game;
