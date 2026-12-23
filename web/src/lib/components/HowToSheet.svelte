<script lang="ts">
	// "Como jogar" in the lobby: whoever comes in with a code never sees the game's own page,
	// where the same steps are.
	import { fade, fly } from 'svelte/transition';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';

	let { name, steps, onclose }: { name: string; steps: string[]; onclose: () => void } = $props();

	// While there are more steps below, the list fades at the foot.
	let list = $state<HTMLOListElement>();
	let more = $state(false);
	const look = () => {
		more = !!list && list.scrollTop + list.clientHeight < list.scrollHeight - 4;
	};
	$effect(look);
</script>

<svelte:window onresize={look} />

<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && onclose()} transition:fade={{ duration: ms(150) }}>
	<div class="card" role="dialog" aria-modal="true" aria-labelledby="how-title" use:dialog={onclose} in:fly={{ y: 40, duration: ms(220) }}>
		<h2 id="how-title">Como jogar {name}</h2>
		<ol bind:this={list} onscroll={look} class:more>
			{#each steps as step, i (i)}
				<li><span class="num" aria-hidden="true">{i + 1}</span><span>{step}</span></li>
			{/each}
		</ol>
		<button class="btn btn-primary btn-block" onclick={onclose}>Entendi</button>
	</div>
</div>

<style>
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 50;
		background: rgba(0, 0, 0, 0.75);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.card {
		width: 100%;
		max-width: 560px;
		max-height: 88dvh;
		background: var(--surface);
		border-radius: 16px 16px 0 0;
		padding: 24px 16px calc(20px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.card:focus {
		outline: none;
	}
	h2 {
		margin: 0;
		font-size: 20px;
	}
	ol {
		list-style: none;
		margin: 0;
		padding: 0;
		min-height: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	ol.more {
		-webkit-mask-image: linear-gradient(#000 calc(100% - 56px), transparent);
		mask-image: linear-gradient(#000 calc(100% - 56px), transparent);
	}
	li {
		display: flex;
		gap: 12px;
		font-size: 15px;
		line-height: 1.5;
		color: var(--text-2);
	}
	.num {
		flex-shrink: 0;
		width: 28px;
		height: 28px;
		border-radius: 50%;
		background: var(--surface-2);
		display: flex;
		align-items: center;
		justify-content: center;
		font-weight: 700;
		font-size: 14px;
	}
	.btn {
		flex-shrink: 0;
	}
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
		}
		.card {
			border-radius: 16px;
			padding: 28px 24px 24px;
		}
	}
</style>
