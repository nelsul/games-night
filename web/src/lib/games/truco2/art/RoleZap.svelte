<script lang="ts">
	// The manilha of paus, the strongest card of a round.
	import Card from '../Card.svelte';
	let { size = 64 }: { size?: number } = $props();
</script>

<Card card={19} scale={(size * 0.66) / 75} />
