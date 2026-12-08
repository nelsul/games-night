<script lang="ts">
	// The Castles poster: two castles on hills under a dusk sky, banners up, and a ring of
	// torches marching between them.
	let { height = 290 }: { height?: number } = $props();
	const id = $props.id();
</script>

<svg viewBox="0 0 358 290" width="100%" {height} preserveAspectRatio="xMidYMid slice" style="display: block" role="img" aria-label="Arte do Castles: dois castelos em colinas ao entardecer, com tochas entre eles">
	<defs>
		<linearGradient id="sky{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0" stop-color="#1d1b3a" />
			<stop offset="0.55" stop-color="#6b3a4a" />
			<stop offset="1" stop-color="#d9824a" />
		</linearGradient>
		<linearGradient id="fade{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0.6" stop-color="#1a130c" stop-opacity="0" />
			<stop offset="1" stop-color="#1a130c" stop-opacity="1" />
		</linearGradient>
	</defs>
	<rect width="358" height="290" fill="url(#sky{id})" />
	<circle cx="180" cy="70" r="26" fill="#f6e2b0" opacity="0.85" />
	{#each [[30, 30], [90, 20], [300, 40], [250, 18], [140, 34]] as [x, y], i (i)}
		<circle cx={x} cy={y} r="1.3" fill="#fff" opacity="0.7" />
	{/each}
	<!-- hills -->
	<path d="M0 200q60-70 140-30q40 20 80 10q70-40 138 10v100H0z" fill="#2c2418" />
	<!-- left castle -->
	<g fill="#3d3326" stroke="#120d07" stroke-width="2" stroke-linejoin="round">
		<path d="M30 175v-60h12v-8h8v8h10v-8h8v8h12v60z" />
		<path d="M44 130h14v-30h-4v-6h-6v6h-4z" />
	</g>
	<path d="M51 94v-16" stroke="#120d07" stroke-width="2" />
	<path d="M51 78l14 4-14 4z" fill="#c8453a" />
	<path d="M48 175v-16a6 6 0 0 1 12 0v16z" fill="#120d07" />
	<!-- right castle -->
	<g fill="#3d3326" stroke="#120d07" stroke-width="2" stroke-linejoin="round">
		<path d="M262 178v-54h10v-8h8v8h10v-8h8v8h10v54z" />
		<path d="M296 124v-34h-4v-6h-6v6h-4v34z" />
	</g>
	<path d="M289 84v-16" stroke="#120d07" stroke-width="2" />
	<path d="M289 68l-14 4 14 4z" fill="#d9a441" />
	<path d="M278 178v-14a6 6 0 0 1 12 0v14z" fill="#120d07" />
	<!-- torches -->
	{#each [120, 146, 172, 198, 224] as x, i (x)}
		<g transform="translate({x} {196 - Math.abs(i - 2) * 4})">
			<path d="M0 0v12" stroke="#120d07" stroke-width="2" />
			<circle cy="-2" r="3.2" fill="#ffb347" />
			<circle cy="-2" r="7" fill="#ffb347" opacity="0.2" />
		</g>
	{/each}
	<rect width="358" height="290" fill="url(#fade{id})" />
</svg>
