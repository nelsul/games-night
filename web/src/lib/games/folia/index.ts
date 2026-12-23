// Folia, as the hub sees it: copy, art and screens. The hub finds this file by itself
// (lib/games.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import Match from './Folia.svelte';
import Title from './Title.svelte';
import KeyArt from './KeyArt.svelte';
import Foliao from './art/Foliao.svelte';
import Rival from './art/Rival.svelte';
import Bonecao from './art/Bonecao.svelte';
import Trio from './art/Trio.svelte';

export const info: GameInfo = {
	id: 'folia',
	name: 'Folia',
	creators: ['nelsul'],
	tagline: 'Bote o bloco na rua: dispare foliões, multiplique nos arcos e tome o trio rival',
	tags: 'Solo · Ação em 3D · Só no app do iPhone',
	players: '1 jogador',
	minutes: '~8 min',
	synopsis:
		'É carnaval e a rua é disputada. Do seu lado, um canhão de confete que dispara foliões; do outro, na praça, o bloco rival em volta do trio elétrico. Arraste o canhão para os lados e escolha por quais arcos o seu bloco passa: cada arco multiplica quem corre por baixo dele. São dez ruas, cada uma com um bloco rival maior, e um reforço para escolher entre uma e outra. A Folia é desenhada pelo próprio app, em 3D, com milhares de foliões na tela: por isso só roda no app do Games Night para iPhone.',
	howTo: [
		'O canhão dispara sozinho. Arraste o dedo para os lados, em qualquer lugar da tela, para mirar.',
		'Cada arco multiplica quem passa por baixo: ×2, ×3, ×5. Os foliões correm em linha reta, então a mira decide por quais arcos o bloco passa.',
		'Arco cinza com nuvem é chuva: metade de quem passa vai para casa. Arco de balões vale muito, mas estoura depois de um tanto de gente. Alguns arcos andam de um lado para o outro.',
		'Quando um folião encontra um rival, os dois saem da rua. O bloco rival manda grupos descendo a rua atrás do seu canhão, e bonecões que aguentam muitos foliões.',
		'A rua é sua quando os foliões acabam com o bloco da praça e tomam o trio. Parte dos rivais não para para ninguém e corre direto para a linha do seu canhão: mire neles antes que cheguem. O coração embaixo mostra quantos ainda podem passar; quando ele zera, a rua está perdida.',
		'Depois de cada rua, escolha um reforço: canhão mais rápido, cano duplo, uma linha que aguenta mais rivais. A folia acaba na décima rua ou na primeira que você perder; rua tomada depressa e com a linha inteira vale mais pontos.'
	],
	rolesLabel: 'Na rua',
	roles: [
		{ name: 'Folião', team: 'Seu bloco', tone: 'good', art: Foliao, text: 'Sai do canhão correndo e não para. Um sozinho não faz carnaval; mil fazem.' },
		{ name: 'Rival', team: 'Bloco rival', tone: 'bad', art: Rival, text: 'De cartola e roxo. Fica na praça em volta do trio, ou desce a rua em grupo atrás do seu canhão.' },
		{ name: 'Bonecão', team: 'Bloco rival', tone: 'bad', art: Bonecao, text: 'Boneco gigante que desce a rua devagar. Leva dezenas de foliões para cair, e pesa muito se chegar à sua linha.' },
		{ name: 'Trio rival', team: 'Bloco rival', tone: 'bad', art: Trio, text: 'O carro de som no fundo da praça. O número em cima dele é quantos foliões ainda faltam chegar para a rua ser sua.' }
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	screenshots: [
		{ src: '/games/folia/screens/rua.jpg', caption: 'O canhão, os arcos e a rua até a praça' },
		{ src: '/games/folia/screens/bloco.jpg', caption: 'Mais de mil foliões subindo a rua' },
		{ src: '/games/folia/screens/noite.jpg', caption: 'As ruas grandes são de noite' },
		{ src: '/games/folia/screens/apoteose.jpg', caption: 'A última rua: a Praça da Apoteose' },
		{ src: '/games/folia/screens/reforco.jpg', caption: 'Um reforço entre uma rua e outra' }
	]
};

export default game;
