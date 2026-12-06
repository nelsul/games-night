<script lang="ts">
	// The first-match walkthrough: four short steps, shown once per phone and again from
	// the ? button.
	import { fade, fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import Castle from './art/Castle.svelte';
	import RoleArt from './art/RoleArt.svelte';
	import type { Options, Role } from './types';

	let { options, onclose }: { options: Options; onclose: () => void } = $props();

	const steps = $derived<{ title: string; text: string; art: 'castle' | Role }[]>([
		{
			title: 'Dois castelos',
			text: 'Cada lorde governa 2 castelos, cada um guardado por um personagem secreto. Perdeu os dois, está fora. O último lorde de pé vence.',
			art: 'castle'
		},
		{
			title: 'Ações e blefe',
			text: 'Na sua vez, junte moedas ou ataque. Muitas ações dizem "eu sou o Barão", "eu sou o Cavaleiro"... e você pode dizer isso mesmo sem ter a carta.',
			art: 'baron'
		},
		{
			title: 'Duvidar e bloquear',
			text: 'Depois de cada ação, qualquer um pode duvidar. Quem estiver errado perde um castelo. Algumas ações também podem ser bloqueadas por outro personagem.',
			art: 'guardian'
		},
		{
			title: 'O Cerco',
			text: options.siege_guess
				? 'Com 7 moedas, faça um Cerco: diga qual personagem guarda um castelo do alvo. Acertou, aquele castelo cai. Errou, perdeu as moedas.'
				: 'Com 7 moedas, faça um Cerco: ninguém pode impedir, e o alvo escolhe qual castelo cai.',
			art: 'mercenary'
		}
	]);
	let i = $state(0);
	const last = $derived(i === steps.length - 1);
</script>

<div class="veil" role="dialog" aria-modal="true" aria-labelledby="ct-intro-title" transition:fade={{ duration: ms(150) }}>
	<div class="card">
		{#key i}
			<div class="step" in:fly={{ x: 30, duration: ms(220) }}>
				<span class="art">
					{#if steps[i].art === 'castle'}
						<Castle size={72} />
					{:else}
						<RoleArt role={steps[i].art as Role} size={72} />
					{/if}
				</span>
				<h2 id="ct-intro-title">{steps[i].title}</h2>
				<p>{steps[i].text}</p>
			</div>
		{/key}
		<div class="dots" aria-hidden="true">
			{#each steps as _, k (k)}<span class:on={k === i}></span>{/each}
		</div>
		<div class="row">
			{#if !last}
				<button class="ghost" onclick={onclose}>Pular</button>
				<button class="go" onclick={() => i++}>Próximo</button>
			{:else}
				<button class="go wide" onclick={onclose}>Entendi, vamos jogar!</button>
			{/if}
		</div>
	</div>
</div>

<style>
	.veil {
		position: fixed;
		inset: 0;
		z-index: 50;
		background: rgba(10, 6, 2, 0.75);
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 16px;
	}
	.card {
		width: min(380px, 100%);
		background: #2a1f14;
		border: 2px solid #8a5a22;
		border-radius: 12px;
		padding: 20px;
		color: #f4e6c4;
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
	h2 {
		margin: 0;
		font-size: 20px;
		color: #f0c96a;
	}
	p {
		margin: 0;
		line-height: 1.4;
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
		background: #5a4630;
	}
	.dots span.on {
		background: #f0c96a;
	}
	.row {
		display: flex;
		gap: 8px;
	}
	button {
		flex: 1;
		min-height: 44px;
		border-radius: 8px;
		font: inherit;
		font-weight: 700;
		cursor: pointer;
	}
	.ghost {
		background: none;
		border: 1px solid #5a4630;
		color: #f4e6c4;
	}
	.go {
		background: #f0c96a;
		border: none;
		color: #2a1d10;
	}
</style>
