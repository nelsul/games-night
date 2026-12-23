<script lang="ts">
	// The wordmark. "NEVE" is drawn here, letter by letter: it starts in the gold of autumn and
	// ends in snow, which has already settled on its last letters, and the Sino hangs in the V.
	// On the match's own paper (`ink`), it is just the name and a small bell, in one color.
	let { size = 60, ink = false }: { size?: number; ink?: boolean } = $props();
	const id = $props.id();

	const T = 52;
	const B = 132;
	/** An upright with bracketed serifs, `l` and `r` wide on each side. */
	const stem = (x: number, w: number, l: number, r: number) =>
		`M${x - l} ${T}H${x + w + r}v3Q${x + w} ${T + 4} ${x + w} ${T + 15}V${B - 15}Q${x + w} ${B - 4} ${x + w + r} ${B - 3}v3H${x - l}v-3Q${x} ${B - 4} ${x} ${B - 15}V${T + 15}Q${x} ${T + 4} ${x - l} ${T + 3}z`;
	const arms = (x: number) => [
		`M${x} ${T}h45l2 21h-3Q${x + 41} ${T + 6} ${x + 27} ${T + 5}H${x}z`,
		`M${x} ${T + 37}h22q8 0 9-9h3v23h-3q-1-9-9-9H${x}z`,
		`M${x} ${B - 5}h28q16-1 21-20h3l-5 25H${x}z`
	];
	const N = 14;
	const E1 = 108;
	const V = 160;
	const E2 = 260;
	const letters = [
		`M${N - 6} ${T}h27L${N + 66} ${B - 25}V${B + 4}h-5L${N + 9} ${T + 15}Q${N + 5} ${T + 5} ${N - 6} ${T + 3}z`,
		`M${N + 5} ${T + 9}h5V${B - 15}Q${N + 10} ${B - 4} ${N + 20} ${B - 3}v3H${N - 6}v-3Q${N + 5} ${B - 4} ${N + 5} ${B - 15}z`,
		`M${N + 50} ${T}h27v3Q${N + 66} ${T + 4} ${N + 66} ${T + 15}V${B - 2}h-5V${T + 15}Q${N + 61} ${T + 4} ${N + 50} ${T + 3}z`,
		stem(E1, 15, 8, 0),
		...arms(E1 + 4),
		`M${V} ${T}h36v3q-10 1-7 10L${V + 51} ${B - 22} ${V + 45} ${B + 4}h-4L${V + 10} ${T + 12}Q${V + 7} ${T + 4} ${V} ${T + 3}z`,
		`M${V + 61} ${T}h27v3q-8 1-12 10L${V + 45} ${B + 4}h-4L${V + 70} ${T + 13}q3-9-9-10z`,
		stem(E2, 15, 8, 0),
		...arms(E2 + 4)
	];
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Alegreya+Sans:wght@500;700;800&family=Cormorant+Garamond:ital,wght@0,500;0,600;0,700;1,500;1,600&display=swap" />
</svelte:head>

{#if ink}
	<span class="nv-title" style="font-size: {size * 0.62}px">
		<svg viewBox="0 0 40 48" aria-hidden="true"><path d="M20 4v5M9 34c4-4 4-9 4-14a7 7 0 0 1 14 0c0 5 0 10 4 14zM6 34h28M20 34v5" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" /><circle cx="20" cy="41" r="2.6" fill="#e07b39" /></svg>
		<span>Antes da Neve</span>
	</span>
{:else}
	<svg class="nv-mark" viewBox="0 0 320 146" style="height: {size * 1.42}px" role="img" aria-label="Antes da Neve">
		<defs>
			<linearGradient id="f{id}" gradientUnits="userSpaceOnUse" x1="8" y1="0" x2="312" y2="0">
				<stop offset="0" stop-color="#ef9f3c" />
				<stop offset="0.3" stop-color="#f8cf7c" />
				<stop offset="0.6" stop-color="#fff3dc" />
				<stop offset="1" stop-color="#b9dcf0" />
			</linearGradient>
			<linearGradient id="b{id}" x1="0" y1="0" x2="1" y2="0">
				<stop offset="0" stop-color="#ffdf8f" />
				<stop offset="1" stop-color="#c07f2c" />
			</linearGradient>
		</defs>
		<g class="small">
			<path d="M40 28h40M240 28h44" stroke="#f8cf7c" stroke-width="1.6" stroke-linecap="round" />
			<path d="M86 28l4-4 4 4-4 4zM226 28l4-4 4 4-4 4z" fill="#f8cf7c" />
			<text x="160" y="38" text-anchor="middle" font-size="40" textLength="118" lengthAdjust="spacingAndGlyphs">Antes da</text>
		</g>
		<g fill="none" stroke="#1c1218" stroke-width="7" stroke-linejoin="round" opacity=".62">{#each letters as d, i (i)}<path {d} />{/each}</g>
		<g fill="url(#f{id})">{#each letters as d, i (i)}<path {d} />{/each}</g>
		<!-- The Sino, in the V. -->
		<path d="M{V + 29} {T + 5}H{V + 69}" stroke="#7a4f22" stroke-width="3.4" stroke-linecap="round" />
		<circle cx={V + 48.5} cy={T + 35} r="3.6" fill="#e07b39" stroke="#1c1218" stroke-width="1.4" />
		<path d="M{V + 48.5} {T + 6}v3M{V + 36} {T + 32}q5-4 5-12a7.500 9 0 0 1 15 0q0 8 5 12z" fill="url(#b{id})" stroke="#1c1218" stroke-width="1.800" stroke-linejoin="round" />
		<!-- What has already fallen. -->
		<g fill="#fff" stroke="#8fb4c9" stroke-width="1.2" stroke-linejoin="round">
			<path d="M{V + 58} {T + 3}q-1-8 7-8 4-6 11-2 9-3 12 4 5 2 2 7-3 3-6 0-3 5-6 0-9 3-20-1z" />
			<path d="M{E2 - 10} {T + 3}q-2-8 6-9 4-7 13-4 7-7 16-1 9-4 14 3 9-1 11 6 3 5-1 8-3 2-5-1-1 9-4 9t-4-8q-8 3-14 0-2 7-5 6t-3-6q-14 3-24-3z" />
			<path d="M{E2 + 38} {B - 25}q5-6 10-3 6 1 5 6-6 3-15-3z" />
		</g>
		<g fill="#fff"><circle cx="246" cy="14" r="2.200" /><circle cx="297" cy="20" r="2.600" /><circle cx="309" cy="40" r="1.800" /><circle cx="214" cy="42" r="1.700" /></g>
		<!-- And a last leaf. -->
		<path d="M24 24q-15 0-18 14 14 3 18-14zM6 38l-4 6" fill="#d9672b" stroke="#1c1218" stroke-width="1.400" stroke-linejoin="round" />
	</svg>
{/if}

<style>
	.nv-title {
		display: inline-flex;
		align-items: center;
		gap: 0.22em;
		font-family: 'Cormorant Garamond', Georgia, serif;
		font-weight: 600;
		line-height: 1;
		letter-spacing: 0.01em;
		white-space: nowrap;
	}
	.nv-title svg {
		width: 0.82em;
		height: 0.98em;
		flex: none;
	}
	.nv-mark {
		display: block;
		width: auto;
		max-width: 100%;
		flex: none;
	}
	.small text {
		font-family: 'Cormorant Garamond', Georgia, serif;
		font-style: italic;
		font-weight: 600;
		fill: #fff3dc;
		paint-order: stroke;
		stroke: rgba(28, 18, 24, 0.55);
		stroke-width: 4px;
		stroke-linejoin: round;
	}
</style>
