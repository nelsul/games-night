<script lang="ts">
	// The wordmark, printed like a banknote: MANAUX in a heavy engraved serif (Bodoni Moda),
	// cream with a gold plate offset, and "Banco" in gold italic. From 40px it stacks: "Banco"
	// between two fine rules, MANAUX, and a guilloche of two crossing waves underneath, gold
	// and river blue, for the Rio Negro and the Solimões meeting. Smaller, it runs on one
	// line and wraps between the words when there is no room. Only these letters are loaded.
	// The board's title plaque uses it too, and the 3D board paints the same (paintTitle).
	import { WORDMARK_CSS } from './wordmark';

	let { size = 60 }: { size?: number } = $props();
	const big = $derived(size >= 40);
</script>

<svelte:head>
	<link rel="stylesheet" href={WORDMARK_CSS} />
</svelte:head>

<span class="bm-title" class:big style="font-size: {big ? size : size * 0.84}px" aria-label="Banco Manaux">
	<span class="banco" aria-hidden="true">Banco</span>
	<span class="manaux" aria-hidden="true">MANAUX</span>
	{#if big}<span class="waves" aria-hidden="true"></span>{/if}
</span>

<style>
	.bm-title {
		display: inline-flex;
		/* Never stretched by a column layout: the rules and waves follow the word's width. */
		width: fit-content;
		max-width: 100%;
		flex-wrap: wrap;
		justify-content: center;
		align-items: baseline;
		column-gap: 0.22em;
		font-family: 'Bodoni Moda', 'Didot', Georgia, serif;
		/* The small-print cut at every size: sturdier hairlines, so it stays crisp in lists. */
		font-variation-settings: 'opsz' 11;
		line-height: 1;
		color: #f4efe6;
	}
	.banco {
		font-style: italic;
		font-weight: 700;
		font-size: 0.8em;
		color: #f2c230;
		white-space: nowrap;
	}
	.manaux {
		font-weight: 900;
		letter-spacing: 0.015em;
		white-space: nowrap;
		/* The second plate of the print: a thin gold edge under the cream letters. */
		text-shadow: 0.035em 0.035em 0 #9a7417;
	}
	.big {
		flex-direction: column;
		align-items: center;
		row-gap: 0.02em;
	}
	/* "Banco" between two fine double rules, as wide as MANAUX. */
	.big .banco {
		align-self: stretch;
		display: flex;
		align-items: center;
		gap: 0.3em;
		font-size: 0.4em;
	}
	.big .banco::before,
	.big .banco::after {
		content: '';
		flex: 1;
		height: 0.24em;
		border-top: 0.06em solid #f2c230;
		border-bottom: 0.06em solid #f2c230;
		opacity: 0.75;
	}
	.big .manaux {
		letter-spacing: 0.03em;
		line-height: 0.9;
	}
	/* Two waves crossing, like the guilloche on a note and the two rivers meeting. */
	.waves {
		align-self: stretch;
		height: 0.16em;
		margin-top: 0.08em;
		background: url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 40 10'%3E%3Cpath d='M0 5 C10 -1 10 -1 20 5 S30 11 40 5' fill='none' stroke='%23f2c230' stroke-width='1.6'/%3E%3Cpath d='M0 5 C10 11 10 11 20 5 S30 -1 40 5' fill='none' stroke='%238fd3e8' stroke-width='1.6'/%3E%3C/svg%3E")
			center / 0.64em 100% repeat-x;
	}
</style>
