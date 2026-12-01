<script lang="ts">
	// The wordmark: Bungee letters that climb like a scale, from cold (1) to warm (100).
	// Only these letters are loaded.
	let { size = 60 }: { size?: number } = $props();
	const steps: [string, string][] = [
		['E', '#5b7cff'],
		['S', '#8a6cf0'],
		['C', '#c35fd0'],
		['A', '#ff6b8a'],
		['L', '#ff9450'],
		['A', '#ffc23d']
	];
	// How far the scale climbs, top to bottom, in em: more on the big title.
	const rise = $derived(size >= 40 ? 0.62 : 0.34);
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Bungee&text=ESCAL&display=swap" />
</svelte:head>

<span class="es-title" style="font-size: {size * 0.82}px; padding: {rise / 2}em 0">
	{#each steps as [ch, color], i (i)}
		<span style="color: {color}; transform: translateY({(rise / 2 - (rise * i) / (steps.length - 1)).toFixed(3)}em)">{ch}</span>
	{/each}
</span>

<style>
	.es-title {
		display: inline-flex;
		align-items: flex-end;
		gap: 0.02em;
		font-family: 'Bungee', var(--display);
		line-height: 1;
		white-space: nowrap;
	}
	.es-title span {
		display: inline-block;
	}
</style>
