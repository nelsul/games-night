<script lang="ts">
	// The Fofoca poster for the billboard and the game page: a building at night, windows
	// lit in the two groups' colors, one red window with the síndico, and gossip bubbles.
	let { height = 290 }: { height?: number } = $props();
	const id = $props.id();
	const lit = [
		'#ff5fa2', '#3a3350', '#2ed3c0', '#ff5fa2',
		'#2ed3c0', '#ffd166', '#3a3350', '#2ed3c0',
		'#3a3350', '#ff5fa2', '#ff4b3e', '#ff5fa2'
	];
</script>

<svg viewBox="0 0 358 290" width="100%" {height} preserveAspectRatio="xMidYMid slice" style="display: block" role="img" aria-label="Arte do Fofoca: um prédio à noite com janelas acesas em rosa e verde, uma janela vermelha e balões de conversa">
	<defs>
		<linearGradient id="sky{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0" stop-color="#120d24" />
			<stop offset="1" stop-color="#2b1f4a" />
		</linearGradient>
		<linearGradient id="fade{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0.6" stop-color="#120d24" stop-opacity="0" />
			<stop offset="1" stop-color="#120d24" stop-opacity="1" />
		</linearGradient>
	</defs>
	<rect width="358" height="290" fill="url(#sky{id})" />
	<circle cx="252" cy="34" r="18" fill="#fff3d6" opacity="0.9" />
	<circle cx="245" cy="29" r="18" fill="#120d24" opacity="0.95" />
	<rect x="74" y="58" width="210" height="250" rx="6" fill="#3b2f55" />
	<rect x="66" y="50" width="226" height="16" rx="4" fill="#4a3d6a" />
	{#each lit as c, i (i)}
		{@const x = 92 + (i % 4) * 46}
		{@const y = 80 + Math.floor(i / 4) * 62}
		<rect {x} {y} width="34" height="44" rx="3" fill={c} />
		{#if c !== '#3a3350'}
			<circle cx={x + 17} cy={y + 20} r="6" fill="#1b1530" />
			<path d="M{x + 7} {y + 44}c1-9 5-13 10-13s9 4 10 13z" fill="#1b1530" />
		{/if}
		<path d="M{x + 17} {y}v44" stroke="#3b2f55" stroke-width="2" />
	{/each}
	<g font-family="Bebas Neue, Impact, sans-serif" letter-spacing="1">
		<path d="M18 70h70a8 8 0 0 1 8 8v22a8 8 0 0 1-8 8H48l-12 10v-10H18a8 8 0 0 1-8-8V78a8 8 0 0 1 8-8z" fill="#ff5fa2" />
		<text x="53" y="98" text-anchor="middle" font-size="22" fill="#fff">PSIU!</text>
		<path d="M262 128h74a8 8 0 0 1 8 8v22a8 8 0 0 1-8 8h-18v10l-12-10h-44a8 8 0 0 1-8-8v-22a8 8 0 0 1 8-8z" fill="#2ed3c0" />
		<text x="299" y="156" text-anchor="middle" font-size="22" fill="#12302c">SABIA?</text>
	</g>
	<rect width="358" height="290" fill="url(#fade{id})" />
</svg>
