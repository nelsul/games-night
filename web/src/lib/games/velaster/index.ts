// Vel Aster, as the hub sees it: copy, art and screens. The hub finds this file by itself
// (lib/games.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import Match from './VelAster.svelte';
import Title from './Title.svelte';
import KeyArt from './KeyArt.svelte';
import RoleBrasa from './art/RoleBrasa.svelte';
import RoleMare from './art/RoleMare.svelte';
import RoleEspinho from './art/RoleEspinho.svelte';
import RoleArauto from './art/RoleArauto.svelte';
import { C, faixasDeCima } from './types';

export const info: GameInfo = {
	id: 'velaster',
	name: 'Vel Aster',
	cooperative: true,
	rolesLabel: 'Casas',
	creators: ['nelsul'],
	tagline: 'Um RPG de mesa com um mestre de inteligência artificial',
	tags: 'RPG · Narrativo · Campanha',
	players: '1–5 jogadores',
	minutes: 'Campanha de várias noites',
	synopsis: `${C.premissa} Cada pessoa cria um personagem; a cada rodada, todos escrevem o que fazem, o servidor rola os dados e um mestre de inteligência artificial conta o que acontece, com as vozes e os rostos do elenco. As escolhas de vocês mudam o caminho, o mundo e o final.`,
	howTo: [
		'Crie seu personagem: nome, uma das três casas, uma classe (que define seus atributos, vigor e itens), um dos visuais prontos da casa, o que move você e, se quiser, alguém do elenco que você já conhecia.',
		'A cada rodada, escreva o que seu personagem faz, do jeito que quiser: lutar, convencer, enganar, estudar, se esgueirar, ir para outro lugar. Escolha o atributo que a ação testa (Força, Agilidade, Intelecto, Presença ou Arcano), ou "Sem teste" para conversar, observar ou planejar.',
		// The bands as the server rolls them, in the words a roll on stage uses.
		`O servidor rola 2d6 + o atributo. ${faixasDeCima.map((f) => `${f.nome} (${f.faixa}): ${f.sentido}.`).join(' ')}`,
		'Quando todos agem (ou o host chama), o mestre narra o que acontece. Toque na caixa de diálogo para avançar.',
		'O mundo reage: ameaças avançam quando vocês falham ou perdem tempo (os relógios acima da cena), as casas e a rainha lembram do que vocês fizeram, e o elenco pode virar aliado, inimigo, ser preso ou morrer.',
		'A história não é um trilho. O jeito como cada capítulo termina escolhe o próximo, e nas encruzilhadas o grupo vota para onde ir. Se uma ameaça se completar, ela muda tudo, e pode até levar direto ao confronto final.',
		'A cada capítulo seu personagem cresce: mais vigor e um ponto no atributo que mais usou.',
		'O final junta tudo: o destino da Coroa, dos três reinos e de cada um do elenco, e um epílogo para cada personagem.',
		'Vigor é a sua resistência. Poções e ervas recuperam vigor; use pela ficha (toque no seu retrato). Se o grupo inteiro cair, alguém os resgata, mas o tempo perdido custa caro. No confronto final, cair é derrota.',
		'A campanha fica salva na sala: dá para jogar em várias noites.'
	],
	roles: [
		{ name: 'Casa Brasa', team: 'Coragem e lealdade', tone: 'good', art: RoleBrasa, text: 'Do reino do sul, de forjas e desertos. Quem arde não recua.' },
		{ name: 'Casa Maré', team: 'Estratégia e paciência', tone: 'good', art: RoleMare, text: 'Do reino costeiro do oeste. A paciência vence a pedra.' },
		{ name: 'Casa Espinho', team: 'Astúcia e ambição', tone: 'good', art: RoleEspinho, text: 'Do reino das montanhas do norte. Toda rosa tem defesa.' },
		{ name: 'O Arauto Cinzento', team: 'O inimigo', tone: 'bad', art: RoleArauto, text: 'Um mascarado que quer reunir a Coroa Partida. Ninguém sabe quem está sob a máscara.' }
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	screenshots: [
		{ src: '/games/velaster/screens/criacao.jpg', caption: 'Cada pessoa cria seu personagem: casa, classe, visual, o que o move e quem já conhecia' },
		{ src: '/games/velaster/screens/dialogo.jpg', caption: 'O mestre conta a história, com os rostos e as vozes do elenco; acima, as ameaças avançam' },
		{ src: '/games/velaster/screens/acao.jpg', caption: 'A cada rodada, escreva o que você faz e escolha o atributo testado' },
		{ src: '/games/velaster/screens/dados.jpg', caption: 'O servidor rola 2d6 + atributo' },
		{ src: '/games/velaster/screens/rumo.jpg', caption: 'Nas encruzilhadas, o grupo vota para onde a história vai' },
		{ src: '/games/velaster/screens/final.jpg', caption: 'O final junta o destino da Coroa, dos reinos e de cada um' },
		{ src: '/games/velaster/screens/diario.jpg', caption: 'O diário guarda o mundo e a história da campanha' }
	]
};

export default game;
