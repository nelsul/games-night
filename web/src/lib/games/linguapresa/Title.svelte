<script lang="ts">
	// The wordmark: round Titan One letters, and PRESA held on a crooked red censor tape.
	// From 40px up it stacks (game page, billboard); smaller it's one line (two where it doesn't fit, like the posters), for headers
	// and room cards. Only these letters are loaded.
	let { size = 60 }: { size?: number } = $props();
	const stacked = $derived(size >= 40);
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Titan+One&text=L%C3%8DNGUAPRES%20&display=swap" />
</svelte:head>

<span class="lp-title" class:stacked style="font-size: {size * (stacked ? 0.78 : 0.7)}px">
	<span class="lingua">LÍNGUA</span>
	<span class="tape">PRESA</span>
</span>

<style>
	.lp-title {
		display: inline-flex;
		flex-wrap: wrap;
		justify-content: center;
		align-items: center;
		gap: 0.1em 0.25em;
		max-width: 100%;
		font-family: 'Titan One', var(--display);
		line-height: 1;
		white-space: nowrap;
	}
	.lingua {
		color: #ff4fa3;
		letter-spacing: 0.02em;
	}
	.tape {
		color: #fff4e0;
		background: #e23d3d;
		padding: 0.04em 0.3em 0.08em;
		border-radius: 0.06em;
		letter-spacing: 0.08em;
		transform: rotate(-3deg);
	}
	.stacked {
		flex-direction: column;
		gap: 0;
	}
	.stacked .tape {
		font-size: 0.68em;
		letter-spacing: 0.14em;
		padding: 0.04em 0.4em 0.1em;
		margin-top: -0.12em;
		transform: rotate(-4deg);
	}
</style>
