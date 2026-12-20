<script lang="ts">
	// The wordmark: "Fundo do" small over a big blackletter "Poço", gold like a coin at
	// the bottom of a well.
	let { size = 60 }: { size?: number } = $props();
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Pirata+One&family=Lilita+One&display=swap" />
</svelte:head>

<span class="po-title" style="font-size: {size * 0.5}px">
	<span class="top">Fundo do</span>
	<span class="well">Poço</span>
</span>

<style>
	.po-title {
		display: inline-flex;
		flex-direction: column;
		align-items: center;
		font-family: 'Pirata One', var(--display);
		line-height: 0.86;
		white-space: nowrap;
	}
	.top {
		font-size: 0.74em;
		letter-spacing: 0.04em;
		color: #e9dcc0;
	}
	.well {
		font-size: 1.7em;
		background: linear-gradient(180deg, #ffe08a 15%, #e8b84a 55%, #a9741f 100%);
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
		filter: drop-shadow(0 0.05em 0 rgba(0, 0, 0, 0.55));
		padding: 0 0.06em 0.06em;
	}
</style>
