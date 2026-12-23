// How to play and what each role does: the game's page, the lobby and the rules sheet inside a
// match (Rules.svelte) all read them from here.
import type { Role } from '$lib/games';
import Dev from './art/Dev.svelte';
import Security from './art/Security.svelte';
import Hacker from './art/Hacker.svelte';
import Social from './art/Social.svelte';
import ProductOwner from './art/ProductOwner.svelte';
import ZeroDay from './art/ZeroDay.svelte';
import Deepfake from './art/Deepfake.svelte';
import Freelancer from './art/Freelancer.svelte';

export const howTo: string[] = [
	'Cada pessoa recebe um crachá secreto: dev ou hacker. Os hackers sabem quem são os outros hackers.',
	'A cada sprint, o Scrum Master da vez monta um squad e todo mundo aprova ou pede mudanças. Cinco reuniões seguidas sem decisão e os hackers vencem.',
	'Quem está no squad faz um push em segredo. Depois o Scrum Master abre os commits um por um, embaralhados, na frente de todos. Basta uma backdoor para a sprint levar rollback. Com 7 pessoas ou mais, a 4ª sprint só cai com duas; com 13 ou mais, a 5ª também.',
	'Três sprints com rollback e os hackers vencem. Três deploys e os devs quase vencem: a Engenharia Social ainda tem um palpite para achar o Analista.'
];

export const roles: Role[] = [
	{ name: 'Dev', team: 'Time Devs', tone: 'good', art: Dev, text: 'Entrega as sprints. Só pode fazer push limpo.' },
	{
		name: 'Analista de Segurança',
		team: 'Time Devs', tone: 'good',
		art: Security,
		text: 'Sabe quem são os hackers. Precisa guiar o time sem dar bandeira.'
	},
	{ name: 'Hacker', team: 'Time Hackers', tone: 'bad', art: Hacker, text: 'Conhece os outros hackers. Pode derrubar a sprint.' },
	{
		name: 'Engenharia Social',
		team: 'Time Hackers', tone: 'bad',
		art: Social,
		text: 'Se os devs vencerem, tem uma última chance: apontar o Analista.'
	},
	{
		name: 'Product Owner',
		team: 'Time Devs', tone: 'good',
		art: ProductOwner,
		text: 'Opcional. Sabe quem é o Analista e ajuda a protegê-lo.'
	},
	{ name: 'Zero-day', team: 'Time Hackers', tone: 'bad', art: ZeroDay, text: 'Opcional, 7+. Um hacker que o Analista não enxerga.' },
	{
		name: 'Deepfake',
		team: 'Time Hackers', tone: 'bad',
		art: Deepfake,
		text: 'Opcional, com o Product Owner. O PO vê dois possíveis Analistas: o verdadeiro e o Deepfake.'
	},
	{
		name: 'Freelancer',
		team: 'Time Hackers', tone: 'bad',
		art: Freelancer,
		text: 'Opcional, 7+. Hacker que trabalha sozinho: não conhece os outros hackers.'
	}
];
