<script lang="ts">
	// One kite: the paper of its color, with its number. A wind is a paper windmill; in a set
	// it wears a small tag with the kite it stands in for. Without a tile it is a folded kite
	// nobody has seen yet, and `blank` leaves the number out. It fills a box --k wide, so
	// whoever places it picks the size.
	import type { Face, Tile } from './types';

	let { tile = null, face, size, blank = false }: { tile?: Tile | null; face?: Face; size?: number; blank?: boolean } = $props();
</script>

<span class="kite {tile ? tile.s : 'folded'}" style:--k={size ? `${size}px` : undefined}>
	{#if tile?.s === 'wind'}
		<span class="mill"></span>
		{#if face}<span class="as {face.s}">{face.n}</span>{/if}
	{:else if tile && !blank}{tile.n}{/if}
</span>

<style>
	.kite {
		position: relative;
		display: grid;
		place-items: center;
		width: var(--k);
		height: calc(var(--k) * 1.12);
		padding-bottom: calc(var(--k) * 0.14);
		box-sizing: border-box;
		background: center / 100% 100% no-repeat;
		font: 900 calc(var(--k) * 0.52) / 1 var(--pp-display, 'Londrina Solid', sans-serif);
		letter-spacing: 0.01em;
		user-select: none;
		-webkit-user-select: none;
	}
	.coral {
		background-image: url('./art/kites/coral.svg');
		color: #6b1508;
	}
	.blue {
		background-image: url('./art/kites/blue.svg');
		color: #0b4a57;
	}
	.gold {
		background-image: url('./art/kites/gold.svg');
		color: #553600;
	}
	.violet {
		background-image: url('./art/kites/violet.svg');
		color: #3f1c74;
	}
	.folded {
		background-image: url('./art/kites/folded.svg');
	}
	.mill {
		position: absolute;
		top: calc(var(--k) * 0.03);
		left: 0;
		width: var(--k);
		height: var(--k);
		background: url('./art/kites/wind.svg') center / 100% 100% no-repeat;
		filter: drop-shadow(0 calc(var(--k) * 0.04) 0 rgb(36 17 69 / 0.3));
		animation: turn 9s linear infinite;
	}
	@keyframes turn {
		to {
			rotate: 360deg;
		}
	}
	/* What the windmill counts as, in the color of that kite. */
	.as {
		position: absolute;
		right: calc(var(--k) * -0.04);
		bottom: calc(var(--k) * 0.02);
		min-width: calc(var(--k) * 0.46);
		height: calc(var(--k) * 0.46);
		padding: 0 calc(var(--k) * 0.06);
		box-sizing: border-box;
		display: grid;
		place-items: center;
		border-radius: calc(var(--k) * 0.14);
		border: calc(var(--k) * 0.035) solid currentColor;
		font-size: calc(var(--k) * 0.36);
		background-image: none;
	}
	.as.coral {
		background-color: #ffb9a6;
	}
	.as.blue {
		background-color: #a9e9ec;
	}
	.as.gold {
		background-color: #ffe08c;
	}
	.as.violet {
		background-color: #dcc4fb;
	}
	@media (prefers-reduced-motion: reduce) {
		.mill {
			animation: none;
		}
	}
</style>
