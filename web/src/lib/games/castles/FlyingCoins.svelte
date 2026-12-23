<script lang="ts">
	// Coins on their way between two seats, or between a seat and the treasury. Only a
	// picture: the numbers under them are already right, and nothing here takes a tap.
	import { feel, reducedMotion } from '$lib/feel.svelte';

	interface Spot {
		x: number;
		y: number;
	}
	interface Coin {
		id: number;
		from: Spot;
		to: Spot;
		delay: number;
	}

	let coins = $state.raw<Coin[]>([]);
	let id = 0;

	/** Sends n coins from one element to the other, if the person likes things moving. */
	export function fly(from: Element | null | undefined, to: Element | null | undefined, n: number) {
		if (reducedMotion || feel.graphics === 'leve' || document.visibilityState !== 'visible') return;
		const a = spot(from);
		const b = spot(to);
		if (!a || !b) return;
		const more = Array.from({ length: Math.min(n, 7) }, (_, i) => ({ id: ++id, from: a, to: b, delay: i * 70 }));
		coins = [...coins, ...more].slice(-14);
	}

	/** The middle of an element, or the nearest point of the screen when it is off it (a
	 * seat scrolled away). */
	function spot(el: Element | null | undefined): Spot | null {
		const r = el?.getBoundingClientRect();
		if (!r?.width) return null;
		return {
			x: Math.min(Math.max(r.left + r.width / 2, 0), document.documentElement.clientWidth),
			y: Math.min(Math.max(r.top + r.height / 2, 0), window.innerHeight)
		};
	}

	function go(node: HTMLElement, c: Coin) {
		const at = (s: Spot, lift = 0, scale = 1) => `translate(${s.x}px, ${s.y - lift}px) translate(-50%, -50%) scale(${scale})`;
		const mid = { x: (c.from.x + c.to.x) / 2, y: (c.from.y + c.to.y) / 2 };
		const path = node.animate(
			[
				{ transform: at(c.from, 0, 0.6), opacity: 0 },
				{ transform: at(mid, 28, 1.25), opacity: 1, offset: 0.5 },
				{ transform: at(c.to, 0, 0.8), opacity: 1, offset: 0.95 },
				{ transform: at(c.to, 0, 0.6), opacity: 0 }
			],
			{ duration: 620, delay: c.delay, easing: 'ease-in-out', fill: 'both' }
		);
		path.onfinish = () => (coins = coins.filter((x) => x.id !== c.id));
		return { destroy: () => path.cancel() };
	}
</script>

<div class="air" aria-hidden="true">
	{#each coins as c (c.id)}<span class="coin" use:go={c}></span>{/each}
</div>

<style>
	.air {
		position: fixed;
		inset: 0;
		z-index: 30;
		overflow: hidden;
		pointer-events: none;
	}
	.coin {
		position: absolute;
		left: 0;
		top: 0;
		width: 16px;
		height: 16px;
		border-radius: 50%;
		background: var(--gilt);
		box-shadow:
			inset 0 0 0 2px var(--gilt-deep),
			inset 0 0 0 3.5px var(--gilt-hi);
		will-change: transform;
	}
</style>
