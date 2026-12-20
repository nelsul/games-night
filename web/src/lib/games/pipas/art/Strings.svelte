<script lang="ts">
	// What holds a set together in the sky: a wisp of cloud behind it and its string. A run
	// hangs on one line with a ribbon tail at the end; the strings of a flock meet in a knot.
	import type { Placed } from '../layout';
	import type { Kind } from '../types';

	let { at, kind, color }: { at: Placed; kind: Kind | null; color: string } = $props();
	const k = $derived(at.k);
	// Everything below is measured from the middle of the set.
	const pts = $derived([...at.spots, ...(at.ride ? [at.ride] : [])].map((s) => ({ x: s.x - at.x, y: s.y - at.y })));
	const line = $derived.by(() => {
		const a = pts[0];
		const b = pts[pts.length - 1];
		return `M${a.x - k * 0.45} ${a.y + k * 0.06}${pts.map((p) => `L${p.x} ${p.y}`).join('')}L${b.x + k * 0.45} ${b.y + k * 0.06}`;
	});
	const end = $derived(at.spots[at.spots.length - 1]);
	const tx = $derived(end.x - at.x + k * 0.08);
	const ty = $derived(end.y - at.y + k * 0.5);
	const tail = $derived(`M${tx} ${ty}c${k * 0.14} ${k * 0.2} ${-k * 0.1} ${k * 0.3} ${-k * 0.34} ${k * 0.28}s${-k * 0.42} ${k * 0.16} ${-k * 0.72} ${k * 0.08}`);
	const bows = $derived([
		[tx - k * 0.1, ty + k * 0.24, 10],
		[tx - k * 0.46, ty + k * 0.31, -14],
		[tx - k * 0.84, ty + k * 0.38, 8]
	]);
	const knot = $derived(k * 0.94);
</script>

<svg class="strings" style="left: {-at.w / 2}px; top: {-k}px" width={at.w} height={k * 2.2} viewBox="{-at.w / 2} {-k} {at.w} {k * 2.2}" aria-hidden="true">
	{#if kind === 'flock'}
		{#each pts as p, i (i)}<path d="M{p.x} {p.y + k * 0.42}Q{p.x * 0.55} {k * 0.84} 0 {knot}" />{/each}
		<path class="bow" style:fill={color} transform="translate(0 {knot}) scale({k / 40})" d="M0 0-5 3.5V-3.5ZM0 0 5 3.5V-3.5Z" />
	{:else if kind === 'run'}
		<path d={line} />
		<g class="tail">
			<path d={tail} />
			{#each bows as [x, y, a], i (i)}
				<path class="bow" style:fill={i % 2 ? '#fff3df' : color} transform="translate({x} {y}) rotate({a}) scale({k / 40})" d="M0 0-5 3.5V-3.5ZM0 0 5 3.5V-3.5Z" />
			{/each}
		</g>
	{:else}
		<path class="loose" d={line} />
	{/if}
</svg>

<style>
	.strings {
		position: absolute;
		overflow: visible;
		fill: none;
		stroke: #fff6e4;
		stroke-width: 1.5;
		stroke-linecap: round;
		stroke-linejoin: round;
		pointer-events: none;
	}
	.bow {
		stroke: rgb(59 36 96 / 0.4);
		stroke-width: 0.6;
	}
	.tail {
		transform-box: fill-box;
		transform-origin: 100% 0;
		animation: wag 2.8s ease-in-out infinite alternate;
	}
	.loose {
		stroke-dasharray: 3 6;
	}
	@keyframes wag {
		from {
			transform: rotate(-4deg);
		}
		to {
			transform: rotate(6deg);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.tail {
			animation: none;
		}
	}
</style>
