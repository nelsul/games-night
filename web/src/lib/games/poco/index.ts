// Fundo do Poço, as the hub sees it: copy, art and screens. The hub finds this file by
// itself (lib/games.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import Match from './Poco.svelte';
import LobbyOptions from './LobbyOptions.svelte';
import Title from './Title.svelte';
import KeyArt from './KeyArt.svelte';
import Cavaleiro from './art/Cavaleiro.svelte';
import Arqueira from './art/Arqueira.svelte';
import Mago from './art/Mago.svelte';
import Dragao from './art/Dragao.svelte';

export const info: GameInfo = {
	id: 'poco',
	name: 'Fundo do Poço',
	creators: ['nelsul'],
	tagline: 'Desça o poço do castelo um dado de cada vez, sem repetir valor',
	tags: 'Solo · Dados · Medieval',
	players: '1 jogador',
	minutes: '~10 min',
	synopsis:
		'Embaixo do castelo há um poço de nove andares, um inimigo em cada um e um dragão no fundo. Escolha seu herói e desça. Role um dado por vez e pare quando quiser: o que está na mesa vira dano e escudo. Mas se sair um valor que já está na mesa, o turno estoura e você fica sem nada. Pelo caminho você acha dados novos e peças de armadura para vestir.',
	howTo: [
		'Escolha quem desce: o Cavaleiro, a Arqueira ou o Mago. Cada um tem sua vida, seus dados e uma peça de armadura.',
		'No seu turno, toque num dado da mão para rolar. Ele vai para a mesa com o valor que saiu.',
		'Pare quando quiser: dados de ataque viram dano no inimigo, dados de escudo seguram o golpe que ele já avisou que vai dar. O escudo que sobra some no fim do turno, e a cada turno você recebe outra mão.',
		'Cada inimigo repete sempre a mesma sequência de jogadas: depois de uma volta, você já sabe o que vem.',
		'Se sair um valor que já está na mesa, o turno estoura: você perde tudo o que estava na mesa e o inimigo ainda ataca. Cada dado mostra as faces que tem, e quais delas estourariam agora.',
		'Depois de cada inimigo, escolha um prêmio: um dado novo, uma peça de armadura, um pouco de vida ou jogar fora um dado fraco. Elmo, peitoral, luvas e botas: cada peça muda uma regra a seu favor, e você troca o que veste entre um combate e outro.',
		'Os andares 3, 6 e 9 têm guardiões, que dão armaduras raras. A descida acaba com o Dragão vencido ou quando a sua vida chega a zero. Cada inimigo vencido vale 100 pontos; chegar ao fundo dá bônus pela vida que sobrou.'
	],
	rolesLabel: 'Heróis',
	roles: [
		{ name: 'Cavaleiro', team: 'Herói', tone: 'good', art: Cavaleiro, text: 'Aguenta pancada. Espadas e escudos comuns, e um elmo que já começa cada turno protegendo.' },
		{ name: 'Arqueira', team: 'Heroína', tone: 'good', art: Arqueira, text: 'Bate de longe e se arrisca mais. As flechas vão até 7, e o capuz perdoa um estouro por combate.' },
		{ name: 'Mago', team: 'Herói', tone: 'good', art: Mago, text: 'Pouca vida e magia instável: as centelhas ora falham, ora queimam até 8. O manto cura um pouco depois de cada combate.' },
		{ name: 'Dragão', team: 'Guardião do fundo', tone: 'bad', art: Dragao, text: 'Dorme no último andar desde antes do castelo. Não gosta de visita.' }
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	LobbyOptions,
	screenshots: [
		{ src: '/games/poco/screens/herois.jpg', caption: 'Três heróis, cada um com seus dados e sua armadura' },
		{ src: '/games/poco/screens/combate.jpg', caption: 'O herói de um lado, o inimigo do outro, e os dados na mesa' },
		{ src: '/games/poco/screens/galerias.jpg', caption: 'As faces em vermelho estourariam o turno' },
		{ src: '/games/poco/screens/premio.jpg', caption: 'Guardiões dão armaduras raras' },
		{ src: '/games/poco/screens/armadura.jpg', caption: 'O que você veste aparece no herói' },
		{ src: '/games/poco/screens/fim.jpg', caption: 'O fim de uma descida' }
	]
};

export default game;
