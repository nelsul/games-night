<script lang="ts">
	// One die: a chunky tile in its kind's color. With a value it shows the face it landed
	// on; without one (a die still in the hand, a reward) it shows its kind's mark.
	import KindIcon from './art/KindIcon.svelte';
	import type { Kind } from './types';

	let {
		kind,
		value = null,
		size = 56,
		tumbling = false,
		dead = false
	}: {
		kind: Kind;
		/** The face shown; null for a die that hasn't been rolled. 0 is a blank face. */
		value?: number | null;
		size?: number;
		tumbling?: boolean;
		/** A die that just repeated a value. */
		dead?: boolean;
	} = $props();
</script>

<span class="die {kind}" class:tumbling class:dead style="--s: {size}px">
	{#if value === null}
		<KindIcon {kind} size={size * 0.46} />
	{:else}
		<b class:blank={value === 0}>{value === 0 ? '–' : value}</b>
		<i><KindIcon {kind} size={size * 0.24} /></i>
	{/if}
</span>

<style>
	.die {
		--c: #ff7a59;
		--d: #b8442a;
		position: relative;
		width: var(--s);
		height: var(--s);
		flex: none;
		display: grid;
		place-items: center;
		border-radius: calc(var(--s) * 0.24);
		background: linear-gradient(160deg, color-mix(in srgb, var(--c) 88%, #fff), var(--c) 55%, var(--d));
		box-shadow:
			inset 0 calc(var(--s) * -0.07) 0 rgba(0, 0, 0, 0.22),
			inset 0 calc(var(--s) * 0.04) 0 rgba(255, 255, 255, 0.28),
			0 3px 0 rgba(0, 0, 0, 0.35);
		color: #1b1410;
	}
	.escudo {
		--c: #6ab4ff;
		--d: #2f6fbd;
	}
	.misto {
		--c: #c9a0ff;
		--d: #7d54c4;
	}
	.cura {
		--c: #86dd8f;
		--d: #3f9a55;
	}
	.entulho {
		--c: #99a19c;
		--d: #5d6561;
	}
	b {
		font-family: 'Lilita One', var(--display);
		font-weight: 400;
		font-size: calc(var(--s) * 0.62);
		line-height: 1;
		/* Lilita's digits sit a little low in their box. */
		transform: translateY(-4%);
	}
	b.blank {
		opacity: 0.45;
	}
	i {
		position: absolute;
		right: calc(var(--s) * 0.08);
		bottom: calc(var(--s) * 0.1);
		display: grid;
		opacity: 0.6;
	}
	.dead {
		--c: #ff5d5d;
		--d: #a82525;
		color: #fff;
	}
	.tumbling {
		animation: tumble 0.5s cubic-bezier(0.2, 0.9, 0.3, 1.2);
	}
	.tumbling b {
		animation: blur 0.5s linear;
	}
	@keyframes tumble {
		0% {
			transform: translateY(46px) rotate(-200deg) scale(0.5);
			opacity: 0;
		}
		55% {
			transform: translateY(-8px) rotate(14deg) scale(1.08);
			opacity: 1;
		}
		100% {
			transform: none;
		}
	}
	@keyframes blur {
		0%,
		60% {
			filter: blur(3px);
			opacity: 0.4;
		}
		100% {
			filter: none;
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.tumbling,
		.tumbling b {
			animation: none;
		}
	}
</style>
