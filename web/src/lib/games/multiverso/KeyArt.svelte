<script lang="ts">
	// The CardVerse poster used by the billboard and the game page: cards from three
	// universes in a fan, and a die.
	let { height = 290 }: { height?: number } = $props();
	const id = $props.id();
	const cards = [
		{ x: 70, y: 168, r: -16, c1: '#d9b25c', c2: '#4a5a72', n: '3' },
		{ x: 179, y: 150, r: 0, c1: '#ff9f43', c2: '#6a3a8a', n: '5' },
		{ x: 288, y: 168, r: 16, c1: '#6ad7ff', c2: '#2a3a8a', n: '4' }
	];
</script>

<svg viewBox="0 0 358 290" width="100%" {height} preserveAspectRatio="xMidYMid slice" style="display: block" role="img" aria-label="Arte do CardVerse: três cartas de universos diferentes abertas em leque e um dado">
	<defs>
		<linearGradient id="g{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0" stop-color="#0a1020" />
			<stop offset="1" stop-color="#1f3a6a" />
		</linearGradient>
		<linearGradient id="f{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0.7" stop-color="#070b16" stop-opacity="0" />
			<stop offset="1" stop-color="#070b16" stop-opacity="1" />
		</linearGradient>
	</defs>
	<rect width="358" height="290" fill="url(#g{id})" />
	{#each cards as c, i (i)}
		<g transform="translate({c.x} {c.y}) rotate({c.r}) translate(-52 -92)">
			<rect width="104" height="146" rx="10" fill={c.c2} stroke={c.c1} stroke-width="4" />
			<rect x="8" y="8" width="88" height="130" rx="6" fill="#141018" />
			<rect x="12" y="30" width="80" height="58" rx="4" fill={c.c2} opacity=".7" />
			<circle cx="82" cy="20" r="9" fill={c.c1} /><text x="82" y="25" text-anchor="middle" font-family="Bebas Neue, Impact, sans-serif" font-size="14" fill="#1a0d05">{c.n}</text>
			<path d="M20 100h64M20 110h50M20 120h58" stroke="#ffffff33" stroke-width="3" stroke-linecap="round" />
		</g>
	{/each}
	<g transform="translate(262 196) rotate(14)">
		<rect width="52" height="52" rx="10" fill="#fff8ea" stroke="#d9c9a8" stroke-width="2" />
		<g fill="#2a1a14"><circle cx="14" cy="14" r="5" /><circle cx="38" cy="14" r="5" /><circle cx="14" cy="26" r="5" /><circle cx="38" cy="26" r="5" /><circle cx="14" cy="38" r="5" /><circle cx="38" cy="38" r="5" /></g>
	</g>
	<rect width="358" height="290" fill="url(#f{id})" />
</svg>
