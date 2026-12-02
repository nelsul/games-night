<script lang="ts">
	// A bottom sheet over the board: a title, a close button and the content. It scrolls
	// inside when it's taller than the screen.
	import type { Snippet } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import Icon from '$lib/components/Icon.svelte';

	let { title, onclose, children }: { title: string; onclose: () => void; children: Snippet } = $props();
	const id = $props.id();

	function onkeydown(e: KeyboardEvent) {
		if (e.key === 'Escape') onclose();
	}
</script>

<svelte:window {onkeydown} />

<div class="sheet" role="dialog" aria-modal="true" aria-labelledby="t{id}" transition:fade={{ duration: ms(140) }}>
	<button class="backdrop" onclick={onclose} aria-label="Fechar"></button>
	<div class="card" in:fly={{ y: 60, duration: ms(240) }}>
		<header>
			<h2 id="t{id}">{title}</h2>
			<button class="close" onclick={onclose} aria-label="Fechar"><Icon name="close" size={20} /></button>
		</header>
		{@render children()}
	</div>
</div>

<style>
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 60;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		background: rgba(0, 0, 0, 0.55);
	}
	.backdrop {
		position: absolute;
		inset: 0;
		border: none;
		background: none;
		cursor: default;
	}
	.card {
		position: relative;
		width: 100%;
		max-width: 560px;
		max-height: calc(100dvh - 40px - var(--safe-top));
		overflow-y: auto;
		overscroll-behavior: contain;
		background: #121c19;
		color: #f4efe6;
		border-radius: 18px 18px 0 0;
		border-top: 1px solid #2a3833;
		padding: 14px 16px calc(18px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
		box-sizing: border-box;
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		position: sticky;
		top: -14px;
		background: #121c19;
		padding: 2px 0;
		z-index: 1;
	}
	h2 {
		margin: 0;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 22px;
	}
	.close {
		width: 44px;
		height: 44px;
		margin-right: -8px;
		border: none;
		background: none;
		color: inherit;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
</style>
