<script lang="ts" module>
	/** The first fight on this device, one thing at a time. The notes sit between the creatures and
	 *  the actions, over the company's lives: what they talk about stays in sight, above or below. */
	const PASSOS = {
		'luta-balao': 'O balão sobre cada inimigo diz o que ele vai fazer. O número é o maior dano; o rosto é quem vai apanhar.',
		'luta-ataque': 'Escolha um ataque nos botões de baixo e toque no inimigo. A etiqueta dele mostra quanto o golpe pode tirar.',
		'luta-slots': 'Cada bolinha é um slot, sorteado à parte. Quanto mais slots certos, mais dano. Todos certos é um Perfeito.',
		'luta-brasa': 'Um slot falhou. Você pode gastar 1 Brasa para ele dar certo, ou ficar assim: Brasa é pouca e demora a voltar.'
	} as const;
	type Passo = keyof typeof PASSOS;
	const KEY = 'gn-neve-dicas-2';
	const read = (): string[] => {
		try {
			return JSON.parse(localStorage.getItem(KEY) ?? '[]');
		} catch {
			return [];
		}
	};
</script>

<script lang="ts">
	import { fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import { useJogo } from '../jogo.svelte';
	import Texto from './Texto.svelte';

	/** `choosing`: this person has a hero to act with now. */
	let { choosing }: { choosing: boolean } = $props();
	const jogo = useJogo();
	let seen = $state(read());
	const mark = (id: Passo) => {
		if (seen.includes(id)) return;
		seen = [...new Set([...read(), ...seen, id])];
		try {
			localStorage.setItem(KEY, JSON.stringify(seen));
		} catch {
			// Private windows may refuse: it is only said again.
		}
	};
	const roll = $derived(jogo.hero(jogo.v.fight?.acting)?.roll);
	/** A roll of ours stopped, waiting for an answer. */
	const waits = $derived(!!roll && !jogo.roll && !jogo.held && jogo.can(jogo.v.fight?.acting ?? ''));
	const now = $derived.by((): Passo | '' => {
		const due: Passo[] = choosing ? ['luta-balao', 'luta-ataque'] : waits ? ['luta-slots', 'luta-brasa'] : [];
		return due.find((id) => !seen.includes(id)) ?? '';
	});
	// Whoever did what a note says doesn't need it any more.
	let was = false;
	$effect(() => {
		if (was && !choosing && jogo.roll) mark('luta-balao'), mark('luta-ataque');
		was = choosing;
	});
</script>

{#if now}
	{#key now}
		<div class="guia" role="note" in:fly={{ y: 12, duration: ms(220) }}>
			<p><Texto text={PASSOS[now]} /></p>
			<button class="nv-btn small" onclick={() => mark(now as Passo)}>Entendi</button>
		</div>
	{/key}
{/if}

<style>
	.guia {
		position: absolute;
		z-index: 6;
		left: 50%;
		bottom: 8px;
		width: min(100% - 16px, 470px);
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 7px 8px 7px 14px;
		border: 1.5px solid #a8813f;
		border-radius: 8px;
		background: #f7efdd url(/games/neve/ui/pergaminho.webp) 0 0 / 300px;
		box-shadow: 0 0 0 1px #2b1f1a, 0 8px 22px rgba(20, 12, 9, 0.5);
		color: #3b3a45;
		font-size: 16px;
		line-height: 1.25;
		transform: translateX(-50%);
	}
	p {
		flex: 1;
		min-width: 0;
		margin: 0;
	}
	.guia :global(.nv-btn) {
		flex: none;
		width: auto;
	}
	@media (max-height: 620px) {
		.guia {
			padding-block: 4px;
			font-size: 14.5px;
			line-height: 1.15;
		}
	}
</style>
