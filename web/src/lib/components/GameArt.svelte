<script lang="ts">
	// A game's poster filling whatever box it is put in, with its name over the bottom, where
	// every poster goes dark for it. For cards that stand for a game: their own text says which
	// one it is, so this is only a picture. The box needs a height and `position: relative`.
	import { games } from '$lib/games';

	let { game, name = game, size = 26 }: { game: string; /** What to write when this site doesn't have the game. */ name?: string; size?: number } = $props();
	const mod = $derived(games[game]);
</script>

{#if mod}
	<span class="art" inert><mod.KeyArt /></span>
	<span class="title"><mod.Title {size} /></span>
{:else}
	<span class="title alone">{name}</span>
{/if}

<style>
	.art {
		position: absolute;
		inset: 0;
		overflow: hidden;
	}
	/* The key art fills the box, whatever it is drawn with (an SVG, or pictures in a box with a
	   height of its own). */
	.art > :global(:first-child) {
		position: absolute;
		inset: 0;
		height: 100% !important;
	}
	.title {
		position: absolute;
		inset: auto 0 0;
		display: flex;
		justify-content: center;
		overflow: hidden;
		padding: 30px 8px 8px;
		background: linear-gradient(transparent, rgba(0, 0, 0, 0.78));
		text-align: center;
	}
	.alone {
		inset: 0;
		align-items: center;
		padding: 8px;
		background: none;
		font-family: var(--display);
		font-size: 26px;
		letter-spacing: 1px;
		text-transform: uppercase;
	}
</style>
