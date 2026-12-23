<script lang="ts">
	// The first-match walkthrough: four short steps, shown once per phone and again from
	// the ? button. Escape (and so Android's back) skips it, like Pular.
	import { fade, fly } from 'svelte/transition';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';
	import CardBack from './art/CardBack.svelte';
	import RoleCard from './art/RoleCard.svelte';
	import type { Options, Role } from './types';

	let { options, onclose }: { options: Options; onclose: () => void } = $props();

	const steps = $derived<{ title: string; text: string; art: 'card' | Role }[]>([
		{
			title: 'Duas cartas',
			text: 'Cada lorde tem 2 cartas viradas para baixo, cada uma com um personagem secreto. Perdeu as duas, está fora. O último lorde com cartas vence.',
			art: 'card'
		},
		{
			title: 'Ações e blefe',
			text: 'Na sua vez, junte moedas ou ataque. Muitas ações dizem "eu sou o Barão", "eu sou o Cavaleiro"... e você pode dizer isso mesmo sem ter a carta.',
			art: 'baron'
		},
		{
			title: 'Duvidar e bloquear',
			text: 'Quando alguém afirma ser um personagem, qualquer um pode duvidar. Quem estiver errado perde uma carta. Algumas ações também podem ser bloqueadas por outro personagem.',
			art: 'guardian'
		},
		{
			title: 'O Cerco',
			text: options.siege_guess
				? 'Com 7 moedas, faça um Cerco: diga qual personagem o alvo tem. Acertou, ele perde aquela carta. Errou, perdeu as moedas.'
				: 'Com 7 moedas, faça um Cerco: ninguém pode impedir, e o alvo escolhe qual carta perde.',
			art: 'mercenary'
		}
	]);
	let i = $state(0);
	const last = $derived(i === steps.length - 1);
</script>

<div class="veil ct-theme" role="dialog" aria-modal="true" aria-labelledby="ct-intro-title" use:dialog={onclose} transition:fade={{ duration: ms(150) }}>
	<div class="card ct-vellum">
		{#key i}
			<div class="step" in:fly={{ x: 30, duration: ms(220) }}>
				<span class="art">
					{#if steps[i].art === 'card'}
						<CardBack size={72} />
					{:else}
						<RoleCard role={steps[i].art as Role} size={110} />
					{/if}
				</span>
				<h2 id="ct-intro-title">{steps[i].title}</h2>
				<p>{steps[i].text}</p>
			</div>
		{/key}
		<div class="dots" aria-hidden="true">
			{#each steps as _, k (k)}<span class:on={k === i}></span>{/each}
		</div>
		<!-- One main button through every step, so the focus stays on it (Enter goes on)
		     instead of falling out of the dialog when the last step swaps it. -->
		<div class="row">
			{#if !last}<button class="ctx-btn ctx-ghost" onclick={onclose}>Pular</button>{/if}
			<button class="ctx-btn ctx-gold" onclick={() => (last ? onclose() : i++)}>{last ? 'Entendi, vamos jogar!' : 'Próximo'}</button>
		</div>
	</div>
</div>

<style>
	.veil {
		position: fixed;
		inset: 0;
		z-index: 50;
		background: rgba(8, 7, 12, 0.78);
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 16px;
	}
	.veil:focus {
		outline: none;
	}
	/* A parchment page with an inked frame. */
	.card {
		width: min(380px, 100%);
		border: 3px solid var(--sepia);
		border-radius: var(--r-lg);
		box-shadow:
			inset 0 0 0 5px var(--vellum),
			inset 0 0 0 6px rgba(43, 34, 25, 0.35),
			0 18px 40px rgba(0, 0, 0, 0.5);
		padding: 22px 20px 16px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.step {
		display: flex;
		flex-direction: column;
		align-items: center;
		text-align: center;
		gap: 8px;
		min-height: 210px;
	}
	.art {
		filter: drop-shadow(0 4px 0 rgba(43, 34, 25, 0.35));
	}
	h2 {
		margin: 0;
		font-family: var(--display);
		font-size: 24px;
		color: var(--fg);
	}
	p {
		margin: 0;
		line-height: 1.45;
		font-size: 15px;
	}
	.dots {
		display: flex;
		justify-content: center;
		gap: 6px;
	}
	.dots span {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--vellum-lo);
	}
	.dots span.on {
		width: 20px;
		border-radius: 4px;
		background: var(--sepia);
	}
	.row {
		display: flex;
		gap: 8px;
	}
	.row :global(.ctx-btn) {
		flex: 1;
	}
</style>
