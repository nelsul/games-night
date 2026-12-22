<script lang="ts">
	// A sheet over the screen: from the bottom on a phone, a dialog in the middle on a
	// computer. Esc and a tap outside close it. It leaves at once: a way out would keep drawing
	// what it showed after the match has moved on.
	import type { Snippet } from 'svelte';
	import { cubicOut } from 'svelte/easing';
	import { fade, fly } from 'svelte/transition';
	import Icon from '$lib/components/Icon.svelte';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';

	let { title, onclose, children, foot, art, wide = false }: { title: string; onclose: () => void; children: Snippet; foot?: Snippet; art?: Snippet; wide?: boolean } = $props();
	const id = $props.id();
</script>

<div class="back" role="presentation" onclick={(e) => e.target === e.currentTarget && onclose()} in:fade={{ duration: ms(150) }}>
	<div class="folha" class:wide role="dialog" aria-modal="true" aria-labelledby={id} use:dialog={onclose} in:fly={{ y: 48, duration: ms(240), easing: cubicOut }}>
		{#if art}<div class="art">{@render art()}</div>{/if}
		<header>
			<h2 {id}>{title}</h2>
			<button class="x" onclick={onclose} aria-label="Fechar"><Icon name="close" size={20} /></button>
		</header>
		<div class="body">{@render children()}</div>
		{#if foot}<footer>{@render foot()}</footer>{/if}
	</div>
</div>

<style>
	.back {
		position: fixed;
		inset: 0;
		z-index: 30;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		background: rgba(40, 38, 48, 0.5);
	}
	.folha {
		width: 100%;
		max-width: 520px;
		max-height: 90dvh;
		display: flex;
		flex-direction: column;
		background: var(--nv-paper);
		color: var(--nv-ink);
		border-radius: 18px 18px 0 0;
		box-shadow: 0 -8px 40px rgba(40, 38, 48, 0.3);
		overflow: hidden;
		outline: none;
	}
	.art {
		position: relative;
		flex: none;
		height: min(24dvh, 190px);
		border-bottom: 1.5px solid var(--nv-line);
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		padding: 12px 8px 4px 18px;
	}
	h2 {
		margin: 0;
		font: 600 24px/1.15 var(--nv-serif);
	}
	.x {
		width: 44px;
		height: 44px;
		display: grid;
		place-items: center;
		border: 0;
		background: none;
		color: var(--nv-ink-2);
	}
	.body {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		padding: 4px 18px 18px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	/* On a short screen it scrolls: nothing in it is squeezed. */
	.body > :global(*) {
		flex-shrink: 0;
	}
	@media (max-height: 620px) {
		.art {
			height: 80px;
		}
		/* A strip this low would be all sky: it shows where things stand. */
		.art :global(img) {
			object-position: 50% 80%;
		}
	}
	@media (max-height: 460px) {
		.art {
			display: none;
		}
	}
	footer {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding: 10px 18px calc(12px + var(--safe-bottom));
		border-top: 1px solid var(--nv-line);
		background: var(--nv-paper);
	}
	.folha:not(:has(footer)) .body {
		padding-bottom: calc(18px + var(--safe-bottom));
	}
	@media (min-width: 900px) {
		.back {
			align-items: center;
		}
		.folha {
			border-radius: 18px;
			max-height: 86dvh;
		}
		.folha.wide {
			max-width: 760px;
		}
		.wide .art {
			height: min(26dvh, 220px);
		}
	}
</style>
