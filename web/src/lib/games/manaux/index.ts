// Banco Manaux, as the hub sees it: copy, art and screens. The hub finds this file by
// itself (lib/games.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import Match from './Manaux.svelte';
import Title from './Title.svelte';
import KeyArt from './KeyArt.svelte';
import LobbyOptions from './LobbyOptions.svelte';
import RoleBairro from './art/RoleBairro.svelte';
import RoleBarco from './art/RoleBarco.svelte';
import RoleInstituto from './art/RoleInstituto.svelte';
import RoleCarta from './art/RoleCarta.svelte';
import { rules, synopsis } from './rules';

export const info: GameInfo = {
	id: 'manaux',
	name: 'Banco Manaux',
	creators: ['nelsul'],
	tagline: 'Compre Manaus bairro a bairro e fique de olho no rio',
	tags: 'Negociação · Estratégia · Tabuleiro 3D',
	players: '2–6 jogadores',
	minutes: '45–90 min',
	synopsis,
	// Every rule, one per step, named by its section (the same text as the Regras sheet
	// in a match).
	howTo: rules.flatMap((s) => s.items.map((item) => `${s.title}: ${item}`)),
	roles: [
		{
			name: 'Bairros',
			team: '22 em 8 grupos',
			tone: 'good',
			art: RoleBairro,
			text: 'Compre, feche o grupo e construa até o prédio. Na beira-rio, o aluguel cai na cheia e dobra na vazante.'
		},
		{
			name: 'Barcos e aeroporto',
			team: '4 transportes',
			tone: 'good',
			art: RoleBarco,
			text: 'Quanto mais transportes você tem, mais caro fica para os outros. Na cheia, os barcos cobram o dobro.'
		},
		{
			name: 'Institutos',
			team: 'Sídio e Eldourado',
			tone: 'good',
			art: RoleInstituto,
			text: 'Cobram R$ 4 mil ou R$ 10 mil por ponto dos dados, e pela Lei de Informática rendem R$ 50 mil a cada Edital de P&D tirado.'
		},
		{
			name: 'Cartas guardadas',
			team: 'Para virar o jogo',
			tone: 'bad',
			art: RoleCarta,
			text: 'Catraia, Embargo, Habeas corpus e Promoção ficam na mão até a hora certa. Quem está atrás escolhe entre duas cartas.'
		}
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	LobbyOptions,
	screenshots: [
		{ src: '/games/manaux/screens/personagens.jpg', caption: 'Cada pessoa escolhe um bicho ou personagem da região' },
		{ src: '/games/manaux/screens/tabuleiro.jpg', caption: 'O tabuleiro 3D de Manaus, com o rio e o Teatro Amazonas' },
		{ src: '/games/manaux/screens/tigrinho.jpg', caption: 'Antes dos dados, uma aposta no Tigrinho' },
		{ src: '/games/manaux/screens/cofrinho.jpg', caption: 'O Cofrinho CDB rende 2% a cada vez sua' },
		{ src: '/games/manaux/screens/leilao.jpg', caption: 'Ninguém comprou? Todo mundo dá lance no leilão' },
		{ src: '/games/manaux/screens/escritura.jpg', caption: 'A escritura: o aluguel de cada nível e quem tem o resto do grupo' },
		{ src: '/games/manaux/screens/fim.jpg', caption: 'No fim das rodadas, ganha o maior patrimônio' }
	]
};

export default game;
