<script lang="ts">
	// The wordmark: "Fofoca" handwritten like a sign on the building, in Pacifico, with a
	// speech bubble saying "psiu". Only these letters are loaded.
	let { size = 60 }: { size?: number } = $props();
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Pacifico&text=Fofca&display=swap" />
</svelte:head>

<span class="ff-title" style="font-size: {size * 0.82}px">
	<span class="name">Fofoca</span>
	<span class="bubble">psiu</span>
</span>

<style>
	.ff-title {
		display: inline-flex;
		align-items: flex-start;
		gap: 0.08em;
		white-space: nowrap;
	}
	.name {
		font-family: 'Pacifico', cursive;
		color: #ff5fa2;
		line-height: 1.15;
	}
	.bubble {
		font-family: var(--display);
		font-size: 0.36em;
		letter-spacing: 0.1em;
		line-height: 1;
		color: #12302c;
		background: #2ed3c0;
		padding: 0.12em 0.4em 0.08em;
		border-radius: 0.6em 0.6em 0.6em 0.1em;
		margin-top: 0.3em;
	}
</style>
