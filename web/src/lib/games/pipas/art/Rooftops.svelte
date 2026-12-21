<script module lang="ts">
	// The hillside town that pokes out of the clouds: small painted houses with flat roofs,
	// water tanks, antennas and clothes on the line. It is the same town every time (the dice
	// are fixed), lower in the middle so the sky has room.
	let dice = 11;
	const roll = () => ((dice = (dice * 16807) % 2147483647) % 10000) / 10000;
	const paints = ['#e08a63', '#e9bd6c', '#7fb0bd', '#d5849a', '#a48fd0', '#d9a07c', '#8fb58d'];

	interface House {
		x: number;
		y: number;
		w: number;
		h: number;
		paint: string;
		windows: { x: number; y: number; lit: boolean }[];
		top: 'tank' | 'antenna' | 'dish' | 'line' | 'plants' | '';
		side: number;
	}
	export const WIDTH = 1200;
	export const HEIGHT = 170;

	function row(floor: number, rise: number, small: number): House[] {
		const out: House[] = [];
		for (let x = -10; x < WIDTH; ) {
			const w = (34 + roll() * 26) * small;
			const away = Math.abs(x + w / 2 - WIDTH / 2);
			// Flat in the middle of a phone, up at its edges, then rolling on.
			const hill = Math.min(1, Math.max(0, (away - 60) / 130)) * rise + Math.sin(x / 70) * 5;
			const y = HEIGHT - floor - hill - roll() * 14;
			const windows = [];
			const cols = w > 46 ? 2 : 1;
			for (let r = 0; r < 4; r++)
				for (let c = 0; c < cols; c++)
					if (roll() > 0.2) windows.push({ x: x + w * ((c + 0.5) / cols) - 3.5 * small, y: y + 9 * small + r * 19 * small, lit: roll() > 0.45 });
			const t = roll();
			out.push({
				x,
				y,
				w,
				h: HEIGHT - y,
				paint: paints[Math.floor(roll() * paints.length)],
				windows,
				top: t < 0.24 ? 'tank' : t < 0.44 ? 'antenna' : t < 0.56 ? 'dish' : t < 0.74 ? 'line' : t < 0.84 ? 'plants' : '',
				side: roll() > 0.5 ? 1 : -1
			});
			x += w - 1;
		}
		return out;
	}
	const rows = [
		{ houses: row(40, 74, 0.72), far: 62, s: 0.72 },
		{ houses: row(16, 52, 1), far: 38, s: 1 }
	];
	const clothes = ['#fff1dc', '#ff9c85', '#84dbe4', '#ffd25e'];
</script>

<script lang="ts">
	/** still: the clothes hang without moving, for the poster. */
	let { still = false }: { still?: boolean } = $props();
</script>

<svg class="town" class:still viewBox="0 0 {WIDTH} {HEIGHT}" preserveAspectRatio="xMidYMax slice" aria-hidden="true">
	{#each rows as r, i (i)}
		{#each r.houses as h, j (j)}
			<g style="--paint: {h.paint}; --far: {r.far}%">
				{#if h.top === 'tank'}
					{@const w = 15 * r.s}
					{@const x = h.x + h.w * (h.side > 0 ? 0.62 : 0.12)}
					<path class="roof" d="M{x + 2} {h.y}v{-4 * r.s}h{w - 4}v{4 * r.s}z" />
					<rect class="tank" {x} y={h.y - 15 * r.s} width={w} height={12 * r.s} rx="2" />
					<rect class="lid" x={x - 1} y={h.y - 17.5 * r.s} width={w + 2} height={4 * r.s} rx="2" />
				{:else if h.top === 'antenna'}
					{@const x = h.x + h.w * 0.5}
					<path class="wire" d="M{x} {h.y}v{-24 * r.s}M{x - 8 * r.s} {h.y - 22 * r.s}h{16 * r.s}M{x - 6 * r.s} {h.y - 18 * r.s}h{12 * r.s}M{x - 4 * r.s} {h.y - 14 * r.s}h{8 * r.s}" />
				{:else if h.top === 'dish'}
					{@const x = h.x + h.w * 0.5}
					<path class="wire" d="M{x} {h.y}v{-8 * r.s}" />
					<ellipse class="lid" cx={x} cy={h.y - 11 * r.s} rx={3.4 * r.s} ry={7 * r.s} transform="rotate({32 * h.side} {x} {h.y - 11 * r.s})" />
				{:else if h.top === 'line'}
					<path class="wire" d="M{h.x + 4} {h.y}v{-13 * r.s}q{h.w / 2 - 4} {5 * r.s} {h.w - 8} 0v{13 * r.s}" />
					{#each [0.26, 0.46, 0.66] as at, c (at)}
						<rect class="cloth" style="animation-delay: {-(j + c) * 0.7}s" x={h.x + h.w * at - 3} y={h.y - 10 * r.s} width={7 * r.s} height={8 * r.s} fill={clothes[(j + c) % 4]} />
					{/each}
				{:else if h.top === 'plants'}
					<path class="leaf" d="M{h.x + 5} {h.y}q-4 -9 3 -11q1 4 3 4q0 -7 5 -8q3 7 -2 15z" />
				{/if}
				<rect class="wall" x={h.x} y={h.y} width={h.w} height={h.h} />
				<rect class="shadow" x={h.x + h.w * 0.78} y={h.y} width={h.w * 0.22} height={h.h} />
				<rect class="roof" x={h.x - 1.5} y={h.y - 2} width={h.w + 3} height={4.5 * r.s} />
				{#each h.windows as w (`${w.x}:${w.y}`)}
					<rect class="glass" x={w.x} y={w.y} width={7 * r.s} height={9 * r.s} rx="1" />
					{#if w.lit}<rect class="light" x={w.x} y={w.y} width={7 * r.s} height={9 * r.s} rx="1" />{/if}
				{/each}
			</g>
		{/each}
	{/each}
</svg>

<style>
	.town {
		display: block;
		width: 100%;
		height: 100%;
		overflow: visible;
	}
	.wall {
		fill: color-mix(in oklab, var(--sky-far) var(--far), var(--paint));
	}
	.shadow {
		fill: var(--sky-near);
		opacity: 0.22;
	}
	.roof {
		fill: color-mix(in oklab, var(--sky-far) calc(var(--far) - 14%), #fff3df);
	}
	.tank {
		fill: color-mix(in oklab, var(--sky-far) 45%, #4f8fc4);
	}
	.lid {
		fill: color-mix(in oklab, var(--sky-far) 40%, #cfe4f2);
	}
	.leaf {
		fill: color-mix(in oklab, var(--sky-far) 55%, #5fa86a);
	}
	.wire {
		fill: none;
		stroke: var(--sky-near);
		stroke-width: 1.4;
		stroke-linecap: round;
	}
	.glass {
		fill: var(--sky-near);
		opacity: 0.62;
	}
	.light {
		fill: #ffdd8f;
		opacity: var(--window);
	}
	.cloth {
		transform-box: fill-box;
		transform-origin: top;
		animation: flap 2.6s ease-in-out infinite alternate;
	}
	@keyframes flap {
		from {
			transform: skewX(-9deg) scaleY(0.94);
		}
		to {
			transform: skewX(12deg) scaleY(1.04);
		}
	}
	.still .cloth {
		animation: none;
	}
	@media (prefers-reduced-motion: reduce) {
		.cloth {
			animation: none;
		}
	}
</style>
