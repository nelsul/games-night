<script lang="ts">
	// The wordmark: BANCO in spaced gold over a heavy MANAUX whose X is gold too, like the
	// plaque in the middle of the board. From 40px it stacks; smaller, it runs on one line
	// and wraps between the words when there is no room. Only these letters are loaded.
	let { size = 60 }: { size?: number } = $props();
	const big = $derived(size >= 40);
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Bricolage+Grotesque:opsz,wght@12..96,800&text=BANCOMUX&display=swap" />
</svelte:head>

<span class="bm-title" class:big style="font-size: {big ? size : size * 0.82}px" aria-label="Banco Manaux">
	<span class="banco" aria-hidden="true">BANCO</span>
	<span class="manaux" aria-hidden="true">MANAU<span class="x">X</span></span>
</span>

<style>
	.bm-title {
		display: inline-flex;
		flex-wrap: wrap;
		align-items: baseline;
		column-gap: 0.28em;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		line-height: 0.92;
		color: #f4efe6;
	}
	.banco {
		color: #f2c230;
		font-size: 0.62em;
		letter-spacing: 0.08em;
	}
	.big {
		flex-direction: column;
		align-items: flex-start;
		row-gap: 0.04em;
	}
	.big .banco {
		font-size: 0.36em;
		letter-spacing: 0.42em;
	}
	.manaux {
		letter-spacing: -0.01em;
		white-space: nowrap;
	}
	.x {
		color: #f2c230;
	}
</style>
