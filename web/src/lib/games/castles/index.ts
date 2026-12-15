// Castles, as the hub sees it: copy, art and screens. The hub finds this file by itself
// (lib/games.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import Match from './Castles.svelte';
import LobbyOptions from './LobbyOptions.svelte';
import Title from './Title.svelte';
import KeyArt from './KeyArt.svelte';
import RoleBaron from './art/RoleBaron.svelte';
import RoleMercenary from './art/RoleMercenary.svelte';
import RoleKnight from './art/RoleKnight.svelte';
import RoleHerald from './art/RoleHerald.svelte';
import RoleGuardian from './art/RoleGuardian.svelte';
import { roleInfo } from './types';

const role = (r: keyof typeof roleInfo) => `${roleInfo[r].action}.${roleInfo[r].block ? ` ${roleInfo[r].block}.` : ''}`;

export const info: GameInfo = {
	id: 'castles',
	name: 'Castles',
	creators: ['Icaro4fonso'],
	tagline: 'Blefe, intriga e cercos medievais',
	tags: 'Blefe · Dedução · Eliminação',
	players: '3–7 jogadores',
	minutes: '~15 min',
	synopsis:
		'Cada lorde tem duas cartas, com personagens secretos. Junte ouro, diga que tem o Barão ou o Mercenário mesmo sem ter, e duvide de quem parece estar blefando. Para tirar uma carta com o Cerco, não basta ouro: é preciso adivinhar o personagem. O último lorde com cartas vence.',
	howTo: [
		'Cada lorde começa com 2 cartas viradas para baixo e algumas moedas. Perdeu as duas cartas, está fora.',
		'Na sua vez, escolha uma ação. Colheita (+1) e Dízimo do Povo (+2) servem para qualquer um; Tributo, Saque, Emboscada e Diplomacia dizem que você tem um certo personagem.',
		'Você pode afirmar qualquer personagem, mesmo sem tê-lo. Qualquer um pode duvidar: se era blefe, você perde uma carta; se era verdade, quem duvidou perde uma.',
		'Algumas ações podem ser bloqueadas por outro personagem, e o bloqueio também pode ser contestado.',
		'Com 7 moedas, faça um Cerco: diga qual personagem o alvo tem. Acertou, ele perde aquela carta. Errou, perdeu as moedas. Com 10 moedas o Cerco é obrigatório.',
		'O host escolhe as regras no lobby: Cerco com palpite, moedas iniciais, tempo para reagir e dicas para iniciantes.'
	],
	roles: [
		{ name: roleInfo.baron.name, team: 'Ouro', tone: 'good', art: RoleBaron, text: role('baron') },
		{ name: roleInfo.mercenary.name, team: 'Ataque', tone: 'bad', art: RoleMercenary, text: role('mercenary') },
		{ name: roleInfo.knight.name, team: 'Saque e defesa', tone: 'good', art: RoleKnight, text: role('knight') },
		{ name: roleInfo.herald.name, team: 'Troca e defesa', tone: 'good', art: RoleHerald, text: role('herald') },
		{ name: roleInfo.guardian.name, team: 'Defesa', tone: 'good', art: RoleGuardian, text: role('guardian') }
	]
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	LobbyOptions,
	screenshots: [
		{ src: '/games/castles/screens/vez.jpg', caption: 'Na sua vez, escolha uma ação, com ou sem blefe' },
		{ src: '/games/castles/screens/reacao.jpg', caption: 'Alguém diz ser o Barão: duvidar ou deixar passar?' },
		{ src: '/games/castles/screens/perder.jpg', caption: 'Perdeu a disputa? Escolha a carta que vai perder' },
		{ src: '/games/castles/screens/cerco.jpg', caption: 'O Cerco: escolha o alvo e adivinhe o personagem' },
		{ src: '/games/castles/screens/fim.jpg', caption: 'O último lorde com cartas vence' }
	]
};

export default game;
