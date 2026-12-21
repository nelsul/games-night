<script lang="ts">
	// A manilha: the rank after the vira's (a queen after a seven).
	import Card from '../Card.svelte';
	let { size = 64 }: { size?: number } = $props();
</script>

<Card card={18} scale={(size * 0.66) / 75} />
