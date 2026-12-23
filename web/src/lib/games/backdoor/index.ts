// Backdoor, as the hub sees it: copy, art and screens. The hub finds this file by
// itself (lib/games/registry.ts), so the game never has to edit hub code.
import type { GameInfo, GameModule } from '$lib/games';
import { howTo, roles } from './rules';
import { optionsProblem, type Options } from './types';
import Match from './Backdoor.svelte';
import LobbyOptions from './LobbyOptions.svelte';
import Title from './Title.svelte';
import KeyArt from './art/KeyArt.svelte';

export const info: GameInfo = {
	id: 'backdoor',
	name: 'Backdoor',
	creators: ['nelsul'],
	tagline: 'Tem hacker no squad da Cudia',
	tags: 'Dedução · Blefe · Vida de dev',
	players: '5–16 jogadores',
	minutes: '~30 min',
	synopsis:
		'Os devs da Cudia precisam entregar o app da Samgung. O problema: tem hacker infiltrado no squad, e ninguém sabe quem é. Aprove PRs, desconfie de todo mundo e não caia na engenharia social.',
	howTo,
	roles
};

const game: GameModule = {
	info,
	Title,
	KeyArt,
	Match,
	LobbyOptions,
	screenshots: [
		{ src: '/games/backdoor/screens/cracha.jpg', caption: 'Seu crachá secreto, só enquanto você segura' },
		{ src: '/games/backdoor/screens/review.jpg', caption: 'O squad vira um PR: Approve ou Request changes' },
		{ src: '/games/backdoor/screens/push.jpg', caption: 'O push em segredo: a tela é igual para dev e hacker' },
		{ src: '/games/backdoor/screens/postmortem.jpg', caption: 'Post-mortem: quem venceu e todos os crachás' }
	],
	// Every role that is on must fit the table; the server checks it too.
	whyNotStart: (room) => optionsProblem((room.options ?? {}) as Partial<Options>, room.players.length)
};

export default game;
