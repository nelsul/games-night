<script lang="ts">
	// A playing card. Its face is the original client's: white, the rank and the suit small in
	// the top left corner, the suit repeated in the middle as many times as the rank (a pawn, a
	// queen or a king for J, Q and K; one big suit for the ace). The original used the CSS
	// Playing Cards library for it; this is the same look, written again. Its back is Truco 2's
	// own: dark, with an orange frame over a lattice and the spade mark in a medallion.
	//
	// The card is drawn at one size (75 by 100 px) and scaled as a whole (`scale`).
	import Logo from './art/Logo.svelte';
	import { cardName, rankOf, suitOf } from './types';

	let {
		card = null,
		back = false,
		scale = 1,
		manilha = false,
		compact = false
	}: {
		card?: number | null;
		back?: boolean;
		scale?: number;
		/** Marks a manilha of this round with an orange edge. */
		manilha?: boolean;
		/** Only the rank and the suit, large: for a card too small to read otherwise. */
		compact?: boolean;
	} = $props();

	const W = 75;
	const H = 100;
	const NB = '\u00a0';
	// The suit in the middle, row by row, as the original laid it out.
	function pips(rank: string, g: string): string {
		const pair = `${g}${NB}${NB}${NB}${g} `;
		switch (rank) {
			case '2':
				return `${g} \n\n${g}`;
			case '3':
				return `${g} \n${g} \n${g}`;
			case '4':
				return `${pair}\n\n${pair.trimEnd()}`;
			case '5':
				return `${pair}\n${g} \n${pair.trimEnd()}`;
			case '6':
				return `${pair}\n${pair}\n${pair.trimEnd()}`;
			case '7':
				return `${g}${NB}${NB}${g} \n${g}${NB}${g}${NB}${g} \n${g}${NB}${NB}${g}`;
			case 'J':
				// The pawn is also an emoji: the selector asks for the plain glyph, in the suit's color.
				return '\u265f\ufe0e';
			case 'Q':
				return '\u265b';
			case 'K':
				return '\u265a';
			default:
				return g;
		}
	}
	const rank = $derived(card === null ? '' : rankOf(card));
	const suit = $derived(card === null ? null : suitOf(card));
	const kind = $derived('JQK'.includes(rank) && rank ? 'face' : rank === 'A' ? 'ace' : 'pips');
</script>

<span class="box" style="width: {W * scale}px; height: {H * scale}px">
	{#if !back && card !== null && suit}
		<span
			class="card {suit.id} r{rank}"
			class:red={suit.red}
			class:manilha
			class:compact
			style="transform: scale({scale})"
			role="img"
			aria-label={cardName(card) + (manilha ? ', manilha' : '')}
		>
			{#if compact}
				<span class="big">{rank}</span>
				<span class="big">{suit.glyph}</span>
			{:else}
				<span class="rank">{rank}</span>
				<span class="suit">{suit.glyph}<span class={kind}>{pips(rank, suit.glyph)}</span></span>
			{/if}
		</span>
	{:else}
		<span class="card back" style="transform: scale({scale})" aria-hidden="true">
			<svg viewBox="0 0 75 100" preserveAspectRatio="none">
				<defs>
					<pattern id="t2-lattice" width="7" height="7" patternUnits="userSpaceOnUse" patternTransform="rotate(45)">
						<path d="M0 0h7M0 0v7" stroke="#fe6b01" stroke-opacity="0.3" stroke-width="0.9" />
					</pattern>
				</defs>
				<rect x="4.500" y="4.500" width="66" height="91" rx="4.500" fill="url(#t2-lattice)" stroke="#fe6b01" stroke-width="1.300" />
				<rect x="8" y="8" width="59" height="84" rx="2.500" fill="none" stroke="#dc8230" stroke-opacity="0.6" stroke-width="0.600" />
				<circle cx="37.500" cy="50" r="19.500" fill="#0c0709" stroke="#fe6b01" stroke-width="1.300" />
				<circle cx="37.500" cy="50" r="16.800" fill="none" stroke="#dc8230" stroke-opacity="0.6" stroke-width="0.600" />
				{#each [[13, 14], [62, 14], [13, 86], [62, 86]] as [x, y] (x + '-' + y)}
					<path d="M{x} {y - 3.200}l3.200 3.200-3.200 3.200-3.200-3.200z" fill="#fe6b01" />
				{/each}
			</svg>
			<span class="mark"><Logo size={27} /></span>
		</span>
	{/if}
</span>

<style>
	.box {
		position: relative;
		display: inline-block;
		flex-shrink: 0;
		line-height: 0;
	}
	.card {
		position: absolute;
		left: 0;
		top: 0;
		transform-origin: 0 0;
		box-sizing: content-box;
		width: 3.3em;
		height: 4.6em;
		border: 1px solid rgba(0, 0, 0, 0.3);
		border-radius: 0.36em;
		padding: 0.25em;
		text-align: center;
		font-size: 19.2px;
		font-weight: normal;
		font-family: Arial, sans-serif;
		line-height: normal;
		background: linear-gradient(180deg, #fff 0%, #f5f0e9 100%);
		box-shadow:
			0 0.05em 0.1em rgba(0, 0, 0, 0.4),
			0 0.25em 0.6em rgba(0, 0, 0, 0.35);
		color: #14100e;
		user-select: none;
	}
	.red {
		color: #e01b1b;
	}
	.manilha {
		border-color: #fe6b01;
		box-shadow:
			0 0 0 1.500px #fe6b01,
			0 0 0.55em #fe6b01;
	}
	.compact {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
	}
	.big {
		font-size: 2.6em;
		font-weight: 700;
		line-height: 0.92;
	}
	.back {
		border-color: #7a3a10;
		background: linear-gradient(160deg, #2e1c11 0%, #150d0a 55%, #0c0709 100%);
		box-shadow:
			0 0.05em 0.1em rgba(0, 0, 0, 0.5),
			0 0.2em 0.5em rgba(0, 0, 0, 0.55);
	}
	.back svg {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
	}
	.mark {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		line-height: 0;
	}
	.rank,
	.suit {
		display: block;
		line-height: 1;
		text-align: left;
	}
	.suit {
		line-height: 0.7;
	}
	/* The suits in the middle. */
	.pips {
		display: block;
		/* Down and to the right of the corner's suit, which would read as one more of them. */
		margin: -0.6em 0 0 0.45em;
		text-align: center;
		white-space: pre;
		line-height: 0.9;
		font-size: 1.3em;
		word-spacing: -0.05em;
	}
	.copas .pips {
		word-spacing: -0.15em;
	}
	.paus .pips {
		letter-spacing: -0.125em;
	}
	.face,
	.ace {
		position: absolute;
		font-family: Georgia, serif;
		font-size: 3em;
		right: 0.1em;
		bottom: 0.25em;
		line-height: 1;
	}
	.rJ .face {
		right: 0.15em;
	}
	.ace {
		font-family: Arial, sans-serif;
		line-height: 0.9;
		bottom: 0.35em;
		right: 0.35em;
	}
	.ouros .ace {
		right: 0.4em;
	}
	.paus .ace {
		right: 0.3em;
	}
</style>
