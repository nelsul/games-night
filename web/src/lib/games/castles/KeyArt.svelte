<script lang="ts">
	// The Castles poster, in the match's "Iluminura" look (docs/games/castles/style.md): a
	// dusk sky over cut-paper hills with two castles, a crescent moon, and a fan of three
	// character cards in the middle. One SVG, so the hub can stretch it to any slide; the
	// cards stay near the center, which every crop keeps. The bottom fades to the night ink
	// so the title reads on it.
	import CardFace from './art/CardFace.svelte';

	let { height = 290 }: { height?: number } = $props();
	const id = $props.id();
	// The fan: angle, center x, and how high each card sits.
	const fan = [
		{ role: 'baron', a: -13, x: 158, y: 140 },
		{ role: 'guardian', a: 13, x: 242, y: 140 },
		{ role: 'mercenary', a: 0, x: 200, y: 132 }
	] as const;
</script>

<svg viewBox="0 0 400 290" width="100%" {height} preserveAspectRatio="xMidYMid slice" style="display: block" role="img" aria-label="Arte do Castles: três cartas de personagens diante de dois castelos sob a lua">
	<defs>
		<linearGradient id="sky{id}" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="0" y2="290">
			<stop offset="0" stop-color="#16131f" />
			<stop offset="0.45" stop-color="#2b2440" />
			<stop offset="0.78" stop-color="#55344f" />
			<stop offset="1" stop-color="#7a4352" />
		</linearGradient>
		<linearGradient id="fade{id}" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="0" y2="290">
			<stop offset="0.6" stop-color="#14121b" stop-opacity="0" />
			<stop offset="1" stop-color="#14121b" stop-opacity="1" />
		</linearGradient>
		<filter id="lift{id}" x="-30%" y="-30%" width="160%" height="160%">
			<feDropShadow dx="0" dy="4" stdDeviation="0" flood-color="#08070c" flood-opacity="0.55" />
			<feDropShadow dx="0" dy="8" stdDeviation="6" flood-color="#000" flood-opacity="0.4" />
		</filter>
	</defs>
	<rect x="-400" y="-100" width="1200" height="490" fill="url(#sky{id})" />
	<!-- moon: a gilt halo and a crescent -->
	<circle cx="322" cy="58" r="56" fill="#e8b54d" opacity="0.07" />
	<circle cx="322" cy="58" r="34" fill="#e8b54d" opacity="0.07" />
	<circle cx="322" cy="58" r="20" fill="#efe3c6" />
	<circle cx="332" cy="51" r="18" fill="#201b2e" />
	{#each [[40, 28, 1.3], [96, 58, 1], [130, 18, 1.2], [214, 30, 0.9], [262, 16, 1.1], [372, 120, 1], [24, 96, 0.9], [276, 84, 0.8], [360, 22, 0.8], [-40, 60, 1], [440, 70, 1.1]] as [x, y, r], i (i)}
		<circle cx={x} cy={y} {r} fill="#efe3c6" opacity="0.6" />
	{/each}
	<!-- far ridge, wide enough for any crop -->
	<path d="M-400 176Q-200 150 0 182Q70 150 150 170T300 160Q350 152 400 166Q600 140 800 170V390H-400Z" fill="#3a2b42" />
	<!-- left castle, on its hill -->
	<g fill="#2a2636">
		<path d="M18 176v-58h10v-8h7v8h8v-8h7v8h10v58z" />
		<path d="M32 122h14V92h-3v-6h-8v6h-3z" />
		<path d="M60 176v-36h8v-6h6v6h6v-6h6v6h8v36z" />
	</g>
	<path d="M39 86V70" stroke="#2a2636" stroke-width="2" />
	<path d="M39 70l13 4-13 4z" fill="#c0453a" />
	<g fill="#e8b54d">
		<rect x="37" y="100" width="4" height="6" rx="2" />
		<rect x="26" y="132" width="4" height="6" rx="2" />
		<rect x="74" y="150" width="4" height="6" rx="2" />
	</g>
	<!-- right castle -->
	<g fill="#2a2636">
		<path d="M318 182v-50h9v-7h7v7h8v-7h7v7h9v50z" />
		<path d="M334 132v-30h3v-6h8v6h3v30z" />
		<path d="M296 182v-30h7v-5h5v5h5v-5h5v5h6v30z" />
	</g>
	<path d="M341 96V80" stroke="#2a2636" stroke-width="2" />
	<path d="M341 80l-13 4 13 4z" fill="#e8b54d" />
	<g fill="#e8b54d">
		<rect x="339" y="108" width="4" height="6" rx="2" />
		<rect x="350" y="146" width="4" height="6" rx="2" />
		<rect x="306" y="160" width="4" height="6" rx="2" />
	</g>
	<!-- near hills, in the night ink tones -->
	<path d="M-400 214Q-200 190 0 214Q90 186 200 204T400 198Q600 180 800 206V390H-400Z" fill="#221e2e" />
	<path d="M-400 244Q-200 226 0 244Q120 222 230 238T400 232Q600 218 800 240V390H-400Z" fill="#1a1724" />
	<!-- the fan of cards -->
	{#each fan as f (f.role)}
		<g transform="translate({f.x} {f.y}) rotate({f.a} 0 50)" filter="url(#lift{id})">
			<CardFace role={f.role} x={-36} y={-50} width={72} height={100.8} label={false} />
		</g>
	{/each}
	<rect x="-400" y="-100" width="1200" height="490" fill="url(#fade{id})" />
</svg>
