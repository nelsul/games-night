<script lang="ts">
	// The wordmark: CASTLES in a blackletter-flavored serif, gold on dark with a stone
	// outline, between two small banners. Only these letters are loaded.
	let { size = 60 }: { size?: number } = $props();
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Cinzel+Decorative:wght@700&text=CASTLE&display=swap" />
</svelte:head>

<span class="ct-title" style="font-size: {size}px"><span class="tick" aria-hidden="true"></span>CASTLES<span class="tick" aria-hidden="true"></span></span>

<style>
	.ct-title {
		font-family: 'Cinzel Decorative', Georgia, serif;
		font-weight: 700;
		color: #f0c96a;
		-webkit-text-stroke: 0.04em #3a2610;
		paint-order: stroke fill;
		letter-spacing: 0.04em;
		line-height: 1;
		white-space: nowrap;
		display: inline-flex;
		align-items: center;
		gap: 0.18em;
	}
	.tick {
		width: 0.28em;
		height: 0.42em;
		background: #c8453a;
		clip-path: polygon(0 0, 100% 0, 100% 100%, 50% 75%, 0 100%);
	}
</style>
