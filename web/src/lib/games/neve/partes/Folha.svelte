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
	let body = $state<HTMLElement>();
	// Another page in the same sheet starts at its top.
	$effect(() => {
		void title;
		body?.scrollTo(0, 0);
	});
</script>

<div class="back" role="presentation" onclick={(e) => e.target === e.currentTarget && onclose()} in:fade={{ duration: ms(150) }}>
	<div class="folha" class:wide role="dialog" aria-modal="true" aria-labelledby={id} use:dialog={onclose} in:fly={{ y: 48, duration: ms(240), easing: cubicOut }}>
		{#if art}<div class="art">{@render art()}</div>{/if}
		<header class="nv-wood">
			<h2 {id}>{title}</h2>
			<button class="x" onclick={onclose} aria-label="Fechar"><Icon name="close" size={20} /></button>
		</header>
		<div class="body" bind:this={body}>{@render children()}</div>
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
		background: rgba(26, 17, 13, 0.62);
	}
	.folha {
		width: 100%;
		max-width: 520px;
		max-height: 90dvh;
		display: flex;
		flex-direction: column;
		background: var(--nv-paper) url(/games/neve/ui/pergaminho.webp) 0 0 / 300px;
		color: var(--nv-ink);
		border: solid #4a352a;
		border-width: 0 5px;
		border-radius: 12px 12px 0 0;
		box-shadow:
			0 0 0 2px #b98a42,
			0 -10px 40px rgba(20, 12, 9, 0.55);
		overflow: hidden;
		outline: none;
	}
	.art {
		position: relative;
		flex: none;
		height: min(24dvh, 190px);
		order: 1;
		border-bottom: 2.5px solid #b98a42;
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		flex: none;
		margin: 0 -5px;
		padding: 5px 9px 5px 20px;
		border-bottom: 2.5px solid #b98a42;
		box-shadow: inset 0 1.5px 0 rgba(241, 208, 138, 0.5);
	}
	h2 {
		margin: 0;
		font: 700 26px/1.1 var(--nv-serif);
		color: #f8d894;
		text-shadow: 0 1.5px 0 #140c09;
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
		order: 2;
		padding: 14px 16px 18px;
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
			height: 62px;
		}
		header {
			padding-block: 1px;
		}
		.body {
			padding-top: 10px;
			gap: 9px;
		}
		footer {
			padding-block: 7px calc(8px + var(--safe-bottom));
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
		order: 3;
		padding: 10px 14px calc(12px + var(--safe-bottom));
		border-top: 1.5px solid #c9ae7c;
	}
	.folha:not(:has(footer)) .body {
		padding-bottom: calc(18px + var(--safe-bottom));
	}
	@media (min-width: 900px) {
		.back {
			align-items: center;
		}
		.folha {
			border-width: 0 5px 5px;
			border-radius: 12px;
			max-height: 86dvh;
		}
		.folha.wide {
			max-width: 760px;
		}
		.wide .art {
			height: min(19dvh, 160px);
		}
		.wide .art :global(img) {
			object-position: 50% 78%;
		}
	}
</style>
