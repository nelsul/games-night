// Antes da Neve, as the hub sees it: copy, art and screens. The hub finds this file by itself
// (lib/games.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import KeyArt from './KeyArt.svelte';
import LobbyOptions from './LobbyOptions.svelte';
import Match from './Neve.svelte';
import Title from './Title.svelte';
import Anselmo from './art/RoleAnselmo.svelte';
import Bento from './art/RoleBento.svelte';
import Coruja from './art/RoleCoruja.svelte';
import Dalia from './art/RoleDalia.svelte';
import Isolda from './art/RoleIsolda.svelte';
import Quim from './art/RoleQuim.svelte';
import { rules } from './rules';

export const info: GameInfo = {
	id: 'neve',
	name: 'Antes da Neve',
	creators: ['nelsul'],
	tagline: 'Levem o badalo até o Sino antes que a neve feche o caminho',
	tags: 'Cooperativo · Aventura · RPG de estrada',
	players: '1–3 jogadores',
	minutes: '60 min',
	synopsis:
		'A cada sessenta anos o Sino da Alvorada precisa tocar antes da primeira neve. Da última comitiva só resta a Vó Alda, e o badalo ficou com ela. Este outono ele vai com vocês: três vizinhos, uma estrada para o norte, e os marcos que quem veio antes deixou pelo caminho.',
	howTo: rules,
	rolesLabel: 'Comitiva',
	cooperative: true,
	roles: [
		{ name: 'Bento', team: 'Escudeiro', tone: 'good', art: Bento, text: 'Aguenta pancada e se põe na frente dos outros.' },
		{ name: 'Isolda', team: 'Andarilha', tone: 'good', art: Isolda, text: 'Uma velha guarda de estrada, que acha a brecha em qualquer armadura.' },
		{ name: 'Coruja', team: 'Batedora', tone: 'good', art: Coruja, text: 'Atira de longe e quase não erra. Enxerga mais longe no mapa.' },
		{ name: 'Anselmo', team: 'Aprendiz', tone: 'good', art: Anselmo, text: 'Magia forte e sem pressa: prepara um turno, acerta tudo no seguinte.' },
		{ name: 'Dália', team: 'Sineira', tone: 'good', art: Dalia, text: 'Cura com a sineta e mantém a comitiva de pé.' },
		{ name: 'Quim', team: 'Mascate', tone: 'good', art: Quim, text: 'Rápido, cheio de truques, e paga menos em toda vila.' }
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	LobbyOptions,
	screenshots: [
		{ src: '/games/neve/screens/preparo.jpg', caption: 'Seis vizinhos, três lugares na comitiva' },
		{ src: '/games/neve/screens/estrada.jpg', caption: 'A estrada para o norte, no outono' },
		{ src: '/games/neve/screens/combate.jpg', caption: 'Os inimigos mostram o que vão fazer' },
		{ src: '/games/neve/screens/rolagem.jpg', caption: 'Um slot falhou? Uma Brasa reacende' },
		{ src: '/games/neve/screens/marco.jpg', caption: 'Os marcos que a última comitiva deixou' },
		{ src: '/games/neve/screens/serra.jpg', caption: 'A serra, depois da Primeira Neve' }
	]
};

export default game;
