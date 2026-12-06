<script lang="ts">
	// The wordmark: "Vel Aster" in a pixel face, gold with a dark drop shadow, like the title
	// of a handheld RPG. Only these letters are loaded.
	let { size = 60 }: { size?: number } = $props();
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Pixelify+Sans:wght@600&text=VelAstr&display=swap" />
</svelte:head>

<span class="va-title" style="font-size: {size * 0.8}px">Vel Aster</span>

<style>
	.va-title {
		font-family: 'Pixelify Sans', monospace;
		font-weight: 600;
		color: #f0cf7a;
		text-shadow:
			0.06em 0.06em 0 #5a3410,
			0.1em 0.1em 0 #14111d;
		letter-spacing: 0.02em;
		line-height: 1.1;
		white-space: nowrap;
	}
</style>
