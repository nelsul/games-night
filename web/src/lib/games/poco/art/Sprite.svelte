<script lang="ts">
	// One pixel-art figure of the game (web/static/games/poco/sprites, made by the tools in
	// docs/games/poco/arte). Figures keep their scale to each other: a goblin is small and
	// the dragon is big, whatever the room they are given. `size` is that room's height in
	// pixels, as tall as the tallest figure; without it the figure sizes itself by the
	// height of what it is inside.
	import sizes from './sprites.json';

	let { id, size = 0, label = '' }: { id: string; size?: number; label?: string } = $props();

	// The tallest figure there is, in sprite pixels.
	const TALLEST = 104;
	const dims = $derived((sizes as Record<string, number[]>)[id] ?? [64, 86]);
	const share = $derived(Math.min(1, dims[1] / TALLEST));
</script>

<img
	class="sprite"
	src="/games/poco/sprites/{id}.png"
	width={dims[0]}
	height={dims[1]}
	alt={label}
	draggable="false"
	style={size ? `height: ${Math.round(size * share)}px` : `height: ${(share * 100).toFixed(1)}%`}
/>

<style>
	.sprite {
		display: block;
		width: auto;
		image-rendering: pixelated;
		user-select: none;
		-webkit-user-drag: none;
	}
</style>
