<script lang="ts">
	// A character card at a given height (size), for the screens: the face is CardFace.
	import CardFace from './CardFace.svelte';
	import type { Role } from '../types';

	let { role, size = 96, dim = false }: { role: Role; size?: number; dim?: boolean } = $props();

	const w = $derived(Math.round(size * (100 / 140)));
</script>

<span class="rc" class:dim style="width: {w}px; height: {size}px">
	<CardFace {role} width={w} height={size} />
</span>

<style>
	.rc {
		position: relative;
		display: inline-block;
		flex: none;
		line-height: 0;
	}
	.rc.dim {
		opacity: 0.5;
		filter: grayscale(0.6);
	}
</style>
