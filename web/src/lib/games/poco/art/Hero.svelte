<script lang="ts">
	// The hero, looking right at the enemy. The more armor they wear, the more armored they
	// are drawn: with the piece they start with, with two or three pieces, and with all four.
	import Sprite from './Sprite.svelte';

	let { hero, pieces = 1, size = 0, label = '' }: { hero: string; pieces?: number; size?: number; label?: string } = $props();

	const stage = $derived(pieces >= 4 ? '_3' : pieces >= 2 ? '_2' : '');
</script>

<Sprite id="{hero}{stage}" {size} {label} />
