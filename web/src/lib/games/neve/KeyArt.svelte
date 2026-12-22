<script lang="ts">
	// The poster: the last warm afternoon on the road, three neighbors seen from behind, and the
	// winter already sitting on the mountains where the bell tower is. The bottom goes dark so
	// the hub's title can sit on it, and what matters stays in the middle, whatever the crop.
	// A painted poster listed in figuras.json ("cena/poster") takes the drawing's place.
	import figuras from './art/figuras.json';

	let { height = 290 }: { height?: number } = $props();
	const id = $props.id();
	const painted = (figuras as Record<string, { src: string }>)['cena/poster'];
	const flakes = [[34, 40, 2.4], [70, 84, 1.8], [112, 30, 2], [150, 70, 2.6], [186, 28, 1.7], [226, 58, 2.200], [262, 26, 2.400], [410, 44, 2.600], [446, 88, 2], [380, 24, 1.700], [96, 128, 1.800], [204, 108, 1.600], [440, 134, 1.600], [52, 150, 1.500], [388, 104, 2]];
	const clouds = [[52, 74, 24, 0.5], [176, 40, 17, 0.42], [424, 66, 23, 0.5], [372, 22, 14, 0.35], [92, 24, 13, 0.3]];
	const leaves = [[96, 196, 20], [142, 168, -35], [172, 232, 60], [330, 216, 15], [362, 262, -50], [118, 262, 80], [404, 196, 40]];
	const wheat = [[24, 306], [52, 322], [84, 300], [112, 330], [142, 312], [318, 316], [346, 300], [372, 326], [402, 306], [434, 322], [462, 302], [160, 340], [300, 344], [28, 346], [446, 350]];
</script>

{#snippet tree(x: number, y: number, s: number, c: string)}
	<g transform="translate({x} {y}) scale({s})">
		<path d="M0 0v-26" stroke="#5b4334" stroke-width="5" />
		<path d="M-22-20c-10-10-4-24 7-24 2-13 22-15 27-3 12-1 17 13 9 22-5 8-15 7-21 5-7 5-17 5-22 0z" fill={c} />
	</g>
{/snippet}

<svg viewBox="0 0 480 400" width="100%" {height} preserveAspectRatio="xMidYMid slice" style="display: block" role="img" aria-label="Arte de Antes da Neve: três viajantes de costas numa estrada de outono, a caminho da torre do sino, no alto da serra nevada">
	<defs>
		<linearGradient id="s{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0" stop-color="#4f6f8c" />
			<stop offset="0.28" stop-color="#9ab8c8" />
			<stop offset="0.5" stop-color="#f2dcb8" />
			<stop offset="0.66" stop-color="#f6b96e" />
		</linearGradient>
		<radialGradient id="g{id}" gradientUnits="userSpaceOnUse" cx="300" cy="118" r="150">
			<stop offset="0" stop-color="#fff6da" />
			<stop offset="0.35" stop-color="#ffe9b4" stop-opacity=".7" />
			<stop offset="1" stop-color="#ffe9b4" stop-opacity="0" />
		</radialGradient>
		<linearGradient id="m{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0" stop-color="#7f9db4" />
			<stop offset="1" stop-color="#c9b9a6" />
		</linearGradient>
		<linearGradient id="r{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0" stop-color="#fbe7b8" />
			<stop offset="1" stop-color="#d9b377" />
		</linearGradient>
		<linearGradient id="d{id}" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0.68" stop-color="#1d0b10" stop-opacity="0" />
			<stop offset="0.84" stop-color="#1d0b10" stop-opacity=".62" />
			<stop offset="1" stop-color="#1d0b10" />
		</linearGradient>
	</defs>

	{#if painted}
	<image href={painted.src} width="480" height="400" preserveAspectRatio="xMidYMid slice" />
	{:else}
	<rect width="480" height="400" fill="url(#s{id})" />
	<!-- Winter's clouds, coming from the north. -->
	<g fill="#e8eff3">
		{#each clouds as [x, y, r, o], i (i)}<g opacity={o}><ellipse cx={x} cy={y} rx={r * 2.6} ry={r * 0.62} /><ellipse cx={x - r * 0.9} cy={y - r * 0.4} rx={r} ry={r * 0.72} /><ellipse cx={x + r * 0.5} cy={y - r * 0.62} rx={r * 1.2} ry={r * 0.9} /></g>{/each}
	</g>
	<rect width="480" height="400" fill="url(#g{id})" />

	<!-- The Serra do Sino. -->
	<g stroke-linejoin="round" stroke-linecap="round" transform="translate(0 44) scale(1 .96)">
		<path d="M-10 214 60 128l30 26 52-66 44 52 26-22 78-40 22 2 74 62 28-22 90 94z" fill="url(#m{id})" />
		<g fill="#f7fbfd">
			<path d="M60 128l30 26 52-66 44 52-16-6-10 10-16-22-14 20-12-8-20 32-12-8-10 6-14-14-14 10-6-8z" opacity=".95" />
			<path d="M212 118l78-40h22l74 62 28-22 40 42-18-6-10 8-18-16-14 14-22-8-14 14-20-24-12 16-18-24-10 20-16-12-14 22-14-18-18 18-14-16-16 4z" />
		</g>
		<path d="M142 88l6 26M300 80l4 40M414 118l4 20" stroke="#8fabbe" stroke-width="1.600" fill="none" opacity=".7" />
		<!-- The tower, and the Sino in it. -->
		<g stroke="#3a3640" stroke-width="1.800">
			<path d="M289 80l3-44h18l3 44z" fill="#cdbfae" />
			<path d="M286 36h30l-3-6h-24z" fill="#b9a994" />
			<path d="M288 30l13-22 13 22z" fill="#54677a" />
			<path d="M291 27l10-18 4 7-5 1-3 6z" fill="#fff" stroke="none" />
			<path d="M295 58v-10a6 6 0 0 1 12 0v10z" fill="#ffd56b" />
			<path d="M297 55q2-2 2-5a2 2 0 0 1 4 0q0 3 2 5z" fill="#a8691f" stroke-width="1" />
		</g>
		<path d="M283 42q-6 9 0 18M277 38q-9 13 0 26M319 42q6 9 0 18M325 38q9 13 0 26" stroke="#fff0c2" stroke-width="1.800" fill="none" />
	</g>

	<!-- Hills that still have their autumn. -->
	<path d="M-10 212c60-34 120-26 170-4 60-26 130-22 180 2 50-22 100-18 150 2v80H-10z" fill="#7d8f7c" />
	<g fill="#55695f">
		{#each [196, 208, 219, 232, 352, 364, 377, 390, 30, 42, 55] as x, i (x)}<path d="M{x} {200 + (i % 3) * 3}l6-20 6 20z" />{/each}
	</g>
	<path d="M-10 246c50-34 110-30 160-10 50-18 100-16 150 0 60-24 130-20 190 8v80H-10z" fill="#b8763f" />
	<g stroke="#3a3640" stroke-width="1.600" stroke-linejoin="round">
		{@render tree(48, 242, 0.8, '#d07a3a')}
		{@render tree(90, 238, 0.62, '#e0a348')}
		{@render tree(140, 240, 0.7, '#c25e34')}
		{@render tree(346, 240, 0.66, '#e0a348')}
		{@render tree(384, 236, 0.84, '#c25e34')}
		{@render tree(434, 240, 0.72, '#d98a3c')}
	</g>
	<path d="M-10 268c70-26 160-26 240-10 90-16 180-14 260 8v140H-10z" fill="#e3b04c" />
	<path d="M-10 300c90-22 170-16 250-6 90-12 170-8 250 10v100H-10z" fill="#d39a3a" />

	<!-- The road. -->
	<path d="M148 400c26-38 64-52 92-74 26-20 92-14 100-34 6-16-34-16-32-30 1-8 10-10 12-18l4 0c0 9-6 12-6 18 2 12 42 12 38 32-6 24-62 24-78 42-16 20-30 40-42 64z" fill="url(#r{id})" stroke="#a87a3c" stroke-width="1.600" />

	<g stroke="#8a5f22" stroke-width="2" stroke-linecap="round" fill="none">
		{#each wheat as [x, y], i (i)}<path d="M{x} {y}q-1-10-5-16M{x + 3} {y}q0-12 0-20M{x + 6} {y}q1-10 6-15" /><path d="M{x - 5} {y - 16}l-1-5M{x + 3} {y - 20}v-6M{x + 12} {y - 15}l2-5" stroke="#f6d27a" stroke-width="3.400" />{/each}
	</g>

	<!-- Three neighbors, from behind. -->
	<ellipse cx="238" cy="312" rx="62" ry="6" fill="#6e4a1e" opacity=".35" />
	<g stroke="#2f2a33" stroke-width="2.200" stroke-linejoin="round" stroke-linecap="round">
		<!-- Isolda: the cloak and the braid. -->
		<g transform="translate(196 312)">
			<path d="M-7 0v-14M7 0v-14" stroke-width="7" />
			<path d="M-19-10c2-30 6-48 12-54h14c6 6 10 24 12 54-12 5-26 5-38 0z" fill="#7d5a41" />
			<path d="M-8-60c-2 18-4 34-5 50M9-58c2 18 3 32 4 47" stroke="#5d4130" stroke-width="1.600" fill="none" />
			<path d="M-9-62c4 5 14 5 18 0l-2-6H-7z" fill="#96694a" />
			<circle cx="0" cy="-75" r="10" fill="#29242c" />
			<path d="M1-68q6 12 2 30" stroke="#29242c" stroke-width="5" fill="none" />
			<path d="M2-38l2 5" stroke="#c0453a" stroke-width="4" />
		</g>
		<!-- Bento: the shield with the bell on his back, and the clapper he carries. -->
		<g transform="translate(240 316)">
			<path d="M-8 0v-22M8 0v-22" stroke-width="9" stroke="#2f2a33" /><path d="M-8-2v-20M8-2v-20" stroke-width="5" stroke="#6b5745" />
			<path d="M-17-20c0-24 2-40 8-46h18c6 6 8 22 8 46-10 4-24 4-34 0z" fill="#7f9562" />
			<path d="M-16-60c-6 8-8 20-7 30M16-60c6 8 8 20 7 30" stroke-width="8" /><path d="M-16-60c-6 8-8 20-7 30M16-60c6 8 8 20 7 30" stroke="#7f9562" stroke-width="4" />
			<circle cx="0" cy="-43" r="16" fill="#c18e55" />
			<path d="M-9-56v26M0-59v32M9-56v26" stroke="#8f6335" stroke-width="1.400" />
			<path d="M-7-37q3-3 3-8a4 5 0 0 1 8 0q0 5 3 8z" fill="#f6ead0" stroke-width="1.600" />
			<circle cx="0" cy="-78" r="11" fill="#e4bd62" />
			<path d="M-7-72q3 4 7 1 4 3 7-1" stroke-width="1.600" fill="none" />
		</g>
		<!-- Coruja: small, the big coat, the feather and the bow. -->
		<g transform="translate(282 312)">
			<path d="M-5 0v-12M6 0v-12" stroke-width="7" />
			<path d="M-15-9c1-22 3-34 8-40H8c5 6 7 18 8 40-10 4-21 4-31 0z" fill="#6f8ba0" />
			<path d="M-9-47c5 4 13 4 18 0" stroke="#c96f3b" stroke-width="5" fill="none" />
			<path d="M-14-42Q16-34 14-4" stroke="#8a5a2c" stroke-width="3" fill="none" /><path d="M-14-42 14-4" stroke="#f1e7d2" stroke-width="1" />
			<path d="M-10-58c-2-12 8-17 14-14 8 1 9 10 7 15-5 5-16 5-21-1z" fill="#29242c" />
			<path d="M6-68q3-13 13-15-1 12-10 18z" fill="#d6a45a" stroke-width="1.600" />
		</g>
	</g>

	<!-- The first snow above, the last leaves below. -->
	<g fill="#fff">{#each flakes as [x, y, r], i (i)}<circle cx={x} cy={y} {r} opacity=".92" />{/each}</g>
	<g fill="#d9672b" stroke="#7c3516" stroke-width="1">{#each leaves as [x, y, a], i (i)}<path transform="translate({x} {y}) rotate({a})" d="M-7 0q7-7 14 0-7 7-14 0z" />{/each}</g>
	{/if}
	<rect width="480" height="400" fill="url(#d{id})" />
</svg>
