<script lang="ts">
	// One game card, colored by its deck, with a "Guarde" tag on the ones that go to the hand.
	import { ART } from '../art/art';
	import { decks, type Card } from '../types';

	let { card, small = false }: { card: Card; small?: boolean } = $props();
	const deck = $derived(decks[card.deck]);
</script>

<article class="card" class:small style="--c:{deck.color}">
	<header>
		<!-- eslint-disable-next-line svelte/no-at-html-tags -->
		<span class="ico">{@html ART.icon[deck.icon]}</span>
		<span class="deck">{deck.name}</span>
		{#if card.keep}<span class="keep">Guarde</span>{/if}
	</header>
	<b>{card.title}</b>
	<p>{card.text}</p>
</article>

<style>
	.card {
		background: var(--c);
		color: #0b1311;
		border-radius: 14px;
		padding: 12px 14px;
		display: flex;
		flex-direction: column;
		gap: 6px;
		box-shadow: inset 0 0 0 3px rgba(255, 255, 255, 0.4);
	}
	header {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.ico {
		line-height: 0;
	}
	.ico :global(svg) {
		width: 20px;
		height: 20px;
	}
	.deck {
		font-size: 11px;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		flex: 1;
	}
	.keep {
		font-size: 11px;
		font-weight: 800;
		background: #0b1311;
		color: #f4efe6;
		border-radius: 999px;
		padding: 2px 8px;
	}
	b {
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 20px;
		line-height: 1.1;
	}
	p {
		margin: 0;
		font-size: 14px;
		line-height: 1.4;
	}
	.small {
		padding: 10px 12px;
	}
	.small b {
		font-size: 16px;
	}
	.small p {
		font-size: 13px;
	}
</style>
