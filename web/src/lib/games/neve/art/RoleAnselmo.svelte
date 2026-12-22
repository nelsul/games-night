<script lang="ts">
	// Anselmo, for the game page's list of the company.
	import Figura from './Figura.svelte';
	let { size = 96 }: { size?: number } = $props();
</script>

<span style="display: grid; width: {size}px; height: {size}px; place-items: center"><Figura tipo="heroi" id="anselmo" height={size} /></span>
