<script lang="ts">
	// The poster: late afternoon over a sea of clouds, the rooftops below, and the four kites
	// with a windmill climbing in an arc. One SVG, so the hub can stretch it to any slide; what
	// matters stays near the center, which every crop keeps. The bottom goes dark so the title
	// reads on it.
	import { cssVars, paletteAt } from './art/day';
	import coral from './art/kites/coral.svg';
	import blue from './art/kites/blue.svg';
	import gold from './art/kites/gold.svg';
	import violet from './art/kites/violet.svg';
	import wind from './art/kites/wind.svg';
	import Rooftops, { HEIGHT, WIDTH } from './art/Rooftops.svelte';

	let { height = 290 }: { height?: number } = $props();
	const id = $props.id();

	const flying = [
		{ src: coral, n: 7, ink: '#6b1508', x: 74, y: 150, w: 62, r: -18, c: '#ff7a63' },
		{ src: blue, n: 8, ink: '#0b4a57', x: 134, y: 94, w: 66, r: -9, c: '#46c3d2' },
		{ src: wind, n: 0, ink: '', x: 203, y: 66, w: 66, r: 10, c: '#fff3df' },
		{ src: gold, n: 10, ink: '#553600', x: 272, y: 88, w: 66, r: 8, c: '#ffc94a' },
		{ src: violet, n: 11, ink: '#3f1c74', x: 332, y: 142, w: 62, r: 17, c: '#a778e8' }
	];
	// Cloud banks, far to near: a row of puffs each, always the same ones.
	const bank = (y: number, r: number, step: number, seed: number) =>
		Array.from({ length: Math.ceil(1300 / step) }, (_, i) => ({ x: -440 + i * step, y: y + Math.sin(i * 1.7 + seed) * r * 0.24, r: r * (0.8 + 0.35 * Math.abs(Math.sin(i * 2.3 + seed * 2))) }));
	const banks = [
		{ puffs: bank(206, 26, 34, 1), lit: '#ffd9a4', shade: '#b08fbb' },
		{ puffs: bank(236, 36, 46, 4), lit: '#ffe3b8', shade: '#9a80b8' },
		{ puffs: bank(276, 50, 62, 2), lit: '#ffeccd', shade: '#7f68a8' }
	];
</script>

<svg viewBox="0 0 400 290" width="100%" {height} preserveAspectRatio="xMidYMid slice" style="display: block; {cssVars(paletteAt(0.62))}" role="img" aria-label="Arte do Céu de Pipas: cinco pipas de papel sobem em arco sobre um mar de nuvens ao entardecer">
	<defs>
		<linearGradient id="sky{id}" gradientUnits="userSpaceOnUse" x1="0" y1="-60" x2="0" y2="240">
			<stop offset="0" stop-color="#3c5a9e" />
			<stop offset="0.42" stop-color="#8f7fb4" />
			<stop offset="0.72" stop-color="#f3a88a" />
			<stop offset="1" stop-color="#ffd08a" />
		</linearGradient>
		<radialGradient id="sun{id}" gradientUnits="userSpaceOnUse" cx="200" cy="196" r="230">
			<stop offset="0" stop-color="#fff2c4" />
			<stop offset="0.16" stop-color="#ffe09a" stop-opacity="0.9" />
			<stop offset="1" stop-color="#ffb86b" stop-opacity="0" />
		</radialGradient>
		{#each banks as b, i (i)}
			<linearGradient id="b{i}{id}" x1="0" y1="0" x2="0" y2="1">
				<stop offset="0" stop-color={b.lit} />
				<stop offset="0.75" stop-color={b.shade} />
			</linearGradient>
		{/each}
		<linearGradient id="fade{id}" gradientUnits="userSpaceOnUse" x1="0" y1="170" x2="0" y2="290">
			<stop offset="0" stop-color="#1d1030" stop-opacity="0" />
			<stop offset="1" stop-color="#1d1030" stop-opacity="0.96" />
		</linearGradient>
		<filter id="soft{id}" x="-20%" y="-20%" width="140%" height="140%"><feGaussianBlur stdDeviation="1.6" /></filter>
		<filter id="lift{id}" x="-40%" y="-40%" width="180%" height="180%"><feDropShadow dx="0" dy="5" stdDeviation="4" flood-color="#2b1a45" flood-opacity="0.4" /></filter>
	</defs>
	<rect x="-440" y="-120" width="1280" height="540" fill="url(#sky{id})" />
	<rect x="-440" y="-120" width="1280" height="540" fill="url(#sun{id})" />
	{#each banks as b, i (i)}
		<g filter="url(#soft{id})">
			{#each b.puffs as p, j (j)}<circle cx={p.x} cy={p.y} r={p.r} fill="url(#b{i}{id})" />{/each}
			<rect x="-440" y={b.puffs[0].y + 8} width="1280" height="200" fill={b.shade} />
		</g>
	{/each}
	<svg x="-442" y="132" width="1284" height="182" viewBox="0 0 {WIDTH} {HEIGHT}"><Rooftops still /></svg>
	<rect x="-440" y="312" width="1280" height="110" fill="#1d1030" />
	<!-- the strings, down to one rooftop -->
	<g fill="none" stroke="#fff3df" stroke-width="1.1" opacity="0.8">
		{#each flying as k, i (i)}<path d="M{k.x} {k.y + k.w * 0.4}Q{(k.x + 200) / 2 + (k.x < 200 ? 26 : -26)} {k.y + 96} 200 268" />{/each}
	</g>
	{#each flying as k, i (i)}
		<g transform="translate({k.x} {k.y}) rotate({k.r})" filter="url(#lift{id})">
			<path d="M0 {k.w * 0.5}q10 12 2 24t4 22" fill="none" stroke="#fff3df" stroke-width="1.4" />
			{#each [14, 28, 42] as d (d)}<path d="M0 0-6 4V-4ZM0 0 6 4V-4Z" transform="translate({3 + (d % 3)} {k.w * 0.5 + d})" fill={d === 28 ? '#fff3df' : k.c} />{/each}
			<image href={k.src} x={-k.w / 2} y={-k.w * (k.n ? 0.56 : 0.5)} width={k.w} height={k.w * (k.n ? 1.12 : 1)} />
			{#if k.n}<text y={k.w * 0.11} text-anchor="middle" font-family="'Londrina Solid', 'Arial Narrow', Impact, sans-serif" font-weight="900" font-size={k.w * 0.52} fill={k.ink}>{k.n}</text>{/if}
		</g>
	{/each}
	<rect x="-440" y="-120" width="1280" height="540" fill="url(#fade{id})" />
</svg>
