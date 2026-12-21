<script lang="ts">
	// A card lost: every missed bet costs one.
	import Card from '../Card.svelte';
	let { size = 64 }: { size?: number } = $props();
</script>

<Card back scale={(size * 0.66) / 75} />
