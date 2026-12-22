<script lang="ts">
	// The wordmark: the name in an old book's letters, with a small bell drawn in one line.
	let { size = 60 }: { size?: number } = $props();
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Cormorant+Garamond:ital,wght@0,500;0,600;1,500&display=swap" />
</svelte:head>

<span class="nv-title" style="font-size: {size * 0.62}px">
	<svg viewBox="0 0 40 48" aria-hidden="true"><path d="M20 4v5M9 34c4-4 4-9 4-14a7 7 0 0 1 14 0c0 5 0 10 4 14zM6 34h28M20 34v5" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" /><circle cx="20" cy="41" r="2.6" fill="#e07b39" /></svg>
	<span>Antes da Neve</span>
</span>

<style>
	.nv-title {
		display: inline-flex;
		align-items: center;
		gap: 0.22em;
		font-family: 'Cormorant Garamond', Georgia, serif;
		font-weight: 600;
		line-height: 1;
		letter-spacing: 0.01em;
		white-space: nowrap;
	}
	svg {
		width: 0.82em;
		height: 0.98em;
		flex: none;
	}
</style>
