<script lang="ts">
	// One of the game's glyphs (icones.ts). With a label it is an image; without, decoration.
	import { icones } from './icones';

	let { nome, size = 20, label = '' }: { nome: string; size?: number; label?: string } = $props();
</script>

<svg
	viewBox="0 0 24 24"
	width={size}
	height={size}
	fill="none"
	stroke="currentColor"
	stroke-width="1.5"
	stroke-linecap="round"
	stroke-linejoin="round"
	role={label ? 'img' : undefined}
	aria-label={label || undefined}
	aria-hidden={label ? undefined : 'true'}
>
	<!-- eslint-disable-next-line svelte/no-at-html-tags -- our own static drawings -->
	{@html icones[nome] ?? icones.saquinho}
</svg>

<style>
	svg {
		display: block;
		flex: none;
	}
</style>
