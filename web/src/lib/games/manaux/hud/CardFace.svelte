<script lang="ts">
	// One game card, like a printed card: a frame in its deck's color, the deck's name on
	// a ribbon, the picture, the title and what it does. Cards kept in hand get a "Guarde"
	// stamp. `row` lays it out sideways (picture on the left) for lists; `flip` turns it
	// over when it appears.
	import { ART } from '../art/art';
	import { cardArt } from '../art/cards';
	import { decks, inflateText, type Card } from '../types';

	let {
		card,
		row = false,
		flip = false,
		delay = 0,
		infl = 100
	}: { card: Card; row?: boolean; flip?: boolean; delay?: number; /** The IPCA index: the money in the text follows it. */ infl?: number } = $props();
	const deck = $derived(decks[card.deck]);
</script>

<article class="card" class:row class:flip style="--c:{deck.color}; --d:{delay}ms">
	<div class="pic">
		<!-- eslint-disable-next-line svelte/no-at-html-tags -->
		{@html row ? cardArt(card.id).replace('xMidYMid meet', 'xMidYMid slice') : cardArt(card.id)}
		<span class="ribbon">
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			<i>{@html ART.icon[deck.icon]}</i>{deck.name}
		</span>
	</div>
	<div class="words">
		<b>{card.title}</b>
		<p>{inflateText(card.text, infl).replace(/^Guarde\. /, '').replace(/R\$ ([\d,]+) (mil|mi)/g, 'R$\u00a0$1\u00a0$2')}</p>
		{#if card.keep}<span class="keep">Guarde na mão</span>{/if}
	</div>
</article>

<style>
	.card {
		position: relative;
		display: flex;
		flex-direction: column;
		background: #fbf7ee;
		color: #1b2420;
		border-radius: 16px;
		border: 4px solid var(--c);
		box-shadow:
			0 6px 18px rgba(0, 0, 0, 0.35),
			inset 0 0 0 2px rgba(255, 255, 255, 0.7);
		overflow: hidden;
		text-align: left;
	}
	.pic {
		position: relative;
		aspect-ratio: 16 / 9;
		background:
			radial-gradient(120% 90% at 50% 100%, color-mix(in srgb, var(--c) 55%, #fff) 0%, var(--c) 70%),
			var(--c);
		line-height: 0;
		border-bottom: 3px solid rgba(11, 19, 17, 0.85);
	}
	.pic :global(svg) {
		width: 100%;
		height: 100%;
	}
	.ribbon {
		position: absolute;
		left: 8px;
		top: 8px;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		background: #0b1311;
		color: #f4efe6;
		font-size: 10px;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		line-height: 1;
		padding: 4px 8px 4px 5px;
		border-radius: 999px;
	}
	.ribbon i {
		display: inline-flex;
		width: 14px;
		height: 14px;
		color: var(--c);
	}
	.ribbon :global(svg) {
		width: 14px;
		height: 14px;
	}
	.words {
		padding: 10px 12px 12px;
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	b {
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 19px;
		line-height: 1.1;
	}
	p {
		margin: 0;
		font-size: 14px;
		line-height: 1.4;
		color: #3a4640;
	}
	.keep {
		align-self: flex-start;
		margin-top: 4px;
		font-size: 11px;
		font-weight: 800;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: #8a1f1f;
		border: 2px solid #8a1f1f;
		border-radius: 6px;
		padding: 2px 6px;
		transform: rotate(-3deg);
	}

	/* Sideways, for the list of every card */
	.row {
		flex-direction: row;
		border-width: 3px;
		border-radius: 14px;
	}
	.row .pic {
		flex: none;
		width: 104px;
		aspect-ratio: auto;
		border-bottom: none;
		border-right: 3px solid rgba(11, 19, 17, 0.85);
	}
	.row .ribbon {
		display: none;
	}
	.row .words {
		padding: 8px 10px;
		min-width: 0;
	}
	.row b {
		font-size: 15px;
	}
	.row p {
		font-size: 12.5px;
	}

	.flip {
		animation: flip 0.55s cubic-bezier(0.2, 0.9, 0.3, 1.2) both;
		animation-delay: var(--d);
		transform-origin: 50% 50%;
	}
	@keyframes flip {
		0% {
			transform: perspective(700px) rotateY(90deg) scale(0.9);
			opacity: 0;
		}
		100% {
			transform: none;
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.flip {
			animation: none;
		}
	}
</style>
