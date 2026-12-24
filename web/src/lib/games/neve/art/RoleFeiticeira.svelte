<script lang="ts">
	// One of the company, for the game page.
	import Figura from './Figura.svelte';
	let { size = 96 }: { size?: number } = $props();
</script>

<span style="display: grid; width: {size}px; height: {size}px; place-items: center"><Figura tipo="heroi" id="feiticeira" height={size} /></span>
