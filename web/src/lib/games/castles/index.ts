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
		'Cada lorde governa dois castelos, guardados por personagens secretos. Junte ouro, diga que tem o Barão ou o Mercenário mesmo sem ter, e duvide de quem parece estar blefando. Para derrubar um castelo com o Cerco, não basta ouro: é preciso adivinhar quem o guarda. O último lorde de pé vence.',
	howTo: [
		'Cada lorde começa com 2 castelos (cartas viradas para baixo) e algumas moedas. Perdeu os dois castelos, está fora.',
		'Na sua vez, escolha uma ação. Colheita (+1) e Dízimo do Povo (+2) servem para qualquer um; Tributo, Saque, Emboscada e Diplomacia dizem que você tem um certo personagem.',
		'Você pode afirmar qualquer personagem, mesmo sem tê-lo. Qualquer um pode duvidar: se era blefe, um castelo seu cai; se era verdade, cai um castelo de quem duvidou.',
		'Algumas ações podem ser bloqueadas por outro personagem, e o bloqueio também pode ser contestado.',
		'Com 7 moedas, faça um Cerco: diga qual personagem guarda um castelo do alvo. Acertou, aquele castelo cai. Errou, perdeu as moedas. Com 10 moedas o Cerco é obrigatório.',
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
	LobbyOptions
};

export default game;
