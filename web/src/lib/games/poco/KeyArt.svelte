<script lang="ts">
	// The poster for the hub's billboard and the game page: looking down the castle's well,
	// three dice falling toward the dragon's eyes in the dark.
	let { height = 290 }: { height?: number } = $props();
	const id = $props.id();
	const rings = [0, 1, 2, 3, 4, 5];
</script>

<svg viewBox="0 0 358 290" width="100%" {height} preserveAspectRatio="xMidYMid slice" style="display: block" role="img" aria-label="Arte do Fundo do Poço: dados caindo num poço de pedra, com os olhos do dragão lá embaixo">
	<defs>
		<radialGradient id="g{id}" cx="0.5" cy="0.52" r="0.75">
			<stop offset="0" stop-color="#070504" />
			<stop offset="0.35" stop-color="#1d1611" />
			<stop offset="0.7" stop-color="#4a3a2a" />
			<stop offset="1" stop-color="#8a6a48" />
		</radialGradient>
		<linearGradient id="f{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0.6" stop-color="#15110e" stop-opacity="0" />
			<stop offset="1" stop-color="#15110e" stop-opacity="1" />
		</linearGradient>
	</defs>
	<rect width="358" height="290" fill="url(#g{id})" />
	<!-- The stones of the wall, ring after ring, smaller as they go down. -->
	{#each rings as r (r)}
		<ellipse cx="179" cy="150" rx={250 - r * 42} ry={190 - r * 32} fill="none" stroke="#120d09" stroke-opacity={0.6 - r * 0.05} stroke-width={10 - r} stroke-dasharray="{46 - r * 6} {7 - r * 0.6}" stroke-dashoffset={r * 17} />
	{/each}
	<ellipse cx="179" cy="150" rx="46" ry="34" fill="#050302" />
	<ellipse cx="179" cy="158" rx="30" ry="12" fill="#d94a34" opacity="0.18" />
	<g fill="#ffb03a">
		<ellipse cx="165" cy="150" rx="7" ry="4.5" />
		<ellipse cx="193" cy="150" rx="7" ry="4.5" />
	</g>
	<g fill="#050302">
		<ellipse cx="165" cy="150" rx="2" ry="4" />
		<ellipse cx="193" cy="150" rx="2" ry="4" />
	</g>
	<!-- Three dice on their way down. -->
	<g font-family="Lilita One, Bebas Neue, Impact, sans-serif" text-anchor="middle" fill="#1b1410">
		<g transform="translate(86 74) rotate(-18)">
			<rect x="-30" y="-30" width="60" height="60" rx="14" fill="#ff7a59" stroke="#b8442a" stroke-width="4" />
			<text y="14" font-size="40">5</text>
		</g>
		<g transform="translate(262 96) rotate(14)">
			<rect x="-24" y="-24" width="48" height="48" rx="11" fill="#6ab4ff" stroke="#2f6fbd" stroke-width="4" />
			<text y="11" font-size="32">3</text>
		</g>
		<g transform="translate(214 196) rotate(-9)">
			<rect x="-15" y="-15" width="30" height="30" rx="7" fill="#86dd8f" stroke="#3f9a55" stroke-width="3" />
			<text y="7" font-size="20">2</text>
		</g>
	</g>
	<rect width="358" height="290" fill="url(#f{id})" />
</svg>
