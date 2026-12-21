<script lang="ts">
	// The wordmark: "Folia", each letter a different paper color, tilted like letters cut out
	// and hung on a string.
	let { size = 60 }: { size?: number } = $props();

	const letters = [
		{ ch: 'F', color: '#ffc81e', turn: -7 },
		{ ch: 'o', color: '#ff4f66', turn: 5 },
		{ ch: 'l', color: '#22c4e8', turn: -4 },
		{ ch: 'i', color: '#4fd97a', turn: 6 },
		{ ch: 'a', color: '#f25ad8', turn: -5 }
	];
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Lilita+One&display=swap" />
</svelte:head>

<span class="fo-title" style="font-size: {size}px" aria-label="Folia">
	{#each letters as l (l.ch)}
		<span aria-hidden="true" style="color: {l.color}; transform: rotate({l.turn}deg)">{l.ch}</span>
	{/each}
</span>

<style>
	.fo-title {
		display: inline-flex;
		font-family: 'Lilita One', var(--display);
		line-height: 1;
		white-space: nowrap;
		letter-spacing: 0.01em;
		padding: 0 0.08em;
	}
	.fo-title span {
		display: inline-block;
		text-shadow:
			0 0.045em 0 rgba(0, 0, 0, 0.55),
			0 0 0.02em rgba(0, 0, 0, 0.6);
	}
</style>
