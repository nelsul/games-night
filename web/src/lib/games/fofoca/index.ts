// Fofoca, as the hub sees it: copy, art and screens. The hub finds this file by itself
// (lib/games.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import Match from './Fofoca.svelte';
import Title from './Title.svelte';
import KeyArt from './KeyArt.svelte';
import RoleFonte from './art/RoleFonte.svelte';
import RoleVizinho from './art/RoleVizinho.svelte';
import RoleSindico from './art/RoleSindico.svelte';
import RoleNinguem from './art/RoleNinguem.svelte';

export const info: GameInfo = {
	id: 'fofoca',
	name: 'Fofoca',
	creators: ['nelsul', 'estherVS'],
	tagline: 'Uma palavra, um número e o prédio inteiro sabendo',
	tags: 'Times · Palavras · Dedução',
	players: '4–12 jogadores',
	minutes: '~15 min',
	synopsis:
		'Duas turmas de vizinhos disputam quem descobre primeiro onde mora cada um dos seus. Na fachada do prédio há 25 janelas, cada uma com uma palavra. Só a Fonte de cada turma sabe quem mora atrás de cada janela, e ela só pode soltar uma fofoca de uma palavra e um número. Mas cuidado: atrás de uma das janelas está o síndico.',
	howTo: [
		'As pessoas são sorteadas em duas turmas, a do 301 e a do 302, e cada turma tem uma Fonte. A turma que começa tem 9 vizinhos escondidos na fachada; a outra, 8. Há 7 janelas sem ninguém e 1 com o síndico.',
		'Na vez da sua turma, a Fonte escreve a fofoca: uma palavra só e um número, que diz quantas janelas têm a ver com ela. Não vale usar uma palavra de janela fechada, nem um pedaço dela, nem começar a fofoca com ela.',
		'Os vizinhos conversam e abrem janelas, uma por vez, até o número mais uma. Achou um vizinho seu? Continua. Ninguém em casa ou vizinho da outra turma? A vez passa (e o vizinho da outra turma conta para ela). Depois da primeira janela, dá para passar a vez. Se alguém sumir e a mesa ficar 60 segundos sem ninguém jogar, o host pode pular a vez.',
		'Ganha a turma que achar todos os seus vizinhos primeiro. Quem abrir a janela do síndico perde na hora.'
	],
	roles: [
		{ name: 'Fonte', team: 'Uma por turma', tone: 'good', art: RoleFonte, text: 'Sabe quem mora em cada janela. Solta a fofoca: uma palavra e um número.' },
		{ name: 'Vizinhos', team: 'O resto da turma', tone: 'good', art: RoleVizinho, text: 'Ouvem a fofoca, discutem e abrem as janelas que acham que são da turma.' },
		{ name: 'Ninguém em casa', team: '7 janelas', tone: 'bad', art: RoleNinguem, text: 'Cortina fechada: a vez passa para a outra turma.' },
		{ name: 'Síndico', team: '1 janela', tone: 'bad', art: RoleSindico, text: 'Abriu a janela do síndico? Sua turma perde na hora.' }
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	screenshots: [
		{ src: '/games/fofoca/screens/fonte.jpg', caption: 'Só a Fonte vê quem mora atrás de cada janela' },
		{ src: '/games/fofoca/screens/fofoca.jpg', caption: 'A fofoca: uma palavra e um número' },
		{ src: '/games/fofoca/screens/janelas.jpg', caption: 'A turma conversa e abre as janelas' },
		{ src: '/games/fofoca/screens/sindico.jpg', caption: 'Abriu a janela do síndico? A turma perde na hora' },
		{ src: '/games/fofoca/screens/fim.jpg', caption: 'No fim, todo mundo vê quem morava onde' }
	]
};

export default game;
