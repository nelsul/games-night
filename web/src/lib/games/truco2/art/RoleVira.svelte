<script lang="ts">
	// The vira: any card, turned up in the middle of the table.
	import Card from '../Card.svelte';
	let { size = 64 }: { size?: number } = $props();
</script>

<Card card={12} scale={(size * 0.66) / 75} />
