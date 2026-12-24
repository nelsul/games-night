// Antes da Neve, as the hub sees it: copy, art and screens. The hub finds this file by itself
// (lib/games.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import KeyArt from './KeyArt.svelte';
import LobbyOptions from './LobbyOptions.svelte';
import Match from './Neve.svelte';
import Title from './Title.svelte';
import Barda from './art/RoleBarda.svelte';
import Besteiro from './art/RoleBesteiro.svelte';
import Cacador from './art/RoleCacador.svelte';
import Cavaleiro from './art/RoleCavaleiro.svelte';
import Curandeira from './art/RoleCurandeira.svelte';
import Feiticeira from './art/RoleFeiticeira.svelte';
import Guardia from './art/RoleGuardia.svelte';
import Lanceira from './art/RoleLanceira.svelte';
import Mago from './art/RoleMago.svelte';
import Monge from './art/RoleMonge.svelte';
import { rules } from './rules';

export const info: GameInfo = {
	id: 'neve',
	name: 'Antes da Neve',
	creators: ['nelsul'],
	tagline: 'Subam a serra e parem o gelo, antes que ele chegue em casa',
	tags: 'Cooperativo · Aventura · RPG',
	players: '1–3 jogadores',
	minutes: '60–75 min',
	synopsis:
		'Na montanha mais alta, uma feiticeira de gelo acordou, e o inverno vem descendo. Quem subiu para lutar não voltou. Vó Alda abriu a gaveta que nunca abre e entregou o badalo do único sino que a feiticeira escuta. São três viajantes, uma estrada para o norte e uma história que a vó contou pela metade.',
	howTo: rules,
	rolesLabel: 'Comitiva',
	cooperative: true,
	roles: [
		{ name: 'Jurema', team: 'Feiticeira', tone: 'good', art: Feiticeira, text: 'Magia forte e sem pressa: prepara o golpe e não erra.' },
		{ name: 'Petrúcio', team: 'Cavaleiro', tone: 'good', art: Cavaleiro, text: 'Acha a brecha em qualquer armadura, sempre na linha de frente.' },
		{ name: 'Junco', team: 'Caçador', tone: 'good', art: Cacador, text: 'Atira de trás e quase não falha. Enxerga longe na bruma.' },
		{ name: 'Sabiá', team: 'Barda', tone: 'good', art: Barda, text: 'Um refrão dela, e a comitiva inteira acerta mais.' },
		{ name: 'Benedita', team: 'Curandeira', tone: 'good', art: Curandeira, text: 'Mantém todo mundo de pé, com sineta e teimosia.' },
		{ name: 'Berila', team: 'Guardiã', tone: 'good', art: Guardia, text: 'Recebe o golpe no lugar dos outros. Nem parece que doeu.' },
		{ name: 'Nimbo', team: 'Mago', tone: 'good', art: Mago, text: 'Estuda o tempo há cinquenta anos, e tem uma teoria.' },
		{ name: 'Teodora', team: 'Lanceira', tone: 'good', art: Lanceira, text: 'A lança dela passa pela primeira fileira e acerta a segunda.' },
		{ name: 'Jatobá', team: 'Besteiro', tone: 'good', art: Besteiro, text: 'O tiro mais forte da estrada. Depois, precisa recarregar.' },
		{ name: 'Urutau', team: 'Monge', tone: 'good', art: Monge, text: 'Bate com o bordão, cura com a prece e boceja no meio.' }
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	LobbyOptions,
	screenshots: [
		{ src: '/games/neve/screens/preparo.jpg', caption: 'Dez viajantes, três lugares na comitiva' },
		{ src: '/games/neve/screens/estrada.jpg', caption: 'A estrada, em turnos, com o gelo descendo' },
		{ src: '/games/neve/screens/combate.jpg', caption: 'Duas fileiras, e os inimigos avisam o que vão fazer' },
		{ src: '/games/neve/screens/espolio.jpg', caption: 'O que o inimigo usava fica para vocês' },
		{ src: '/games/neve/screens/vila.jpg', caption: 'Vilas para descansar, consertar e defender' },
		{ src: '/games/neve/screens/historia.jpg', caption: 'O que ninguém contou sobre a Invernia' }
	]
};

export default game;
