<script lang="ts">
	// The poster: three small figures on the road north, and the mountains they have to cross.
	import Cena from './art/Cena.svelte';
	let { height = 290 }: { height?: number } = $props();
</script>

<div class="poster" style="height: {height}px" role="img" aria-label="Arte de Antes da Neve: três viajantes numa estrada de outono, com a serra nevada ao fundo">
	<Cena id="poster" />
</div>

<style>
	.poster {
		position: relative;
		width: 100%;
		overflow: hidden;
	}
</style>
