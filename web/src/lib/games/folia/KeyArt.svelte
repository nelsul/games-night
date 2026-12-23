<script lang="ts">
	// The poster: the street at dusk seen from behind the cannon, the arches ahead, the bloco
	// running up to the rival truck in the square.
	let { height = 200, foot = true }: { height?: number; foot?: boolean } = $props();

	const paper = ['#ff4f66', '#ffc81e', '#22c4e8', '#4fd97a', '#f25ad8', '#ff8a1f'];
	// A string of little flags along a sagging line from (x1, y) to (x2, y).
	function flags(x1: number, x2: number, y: number, sag: number, n: number) {
		return Array.from({ length: n }, (_, i) => {
			const t = (i + 0.5) / n;
			return { x: x1 + (x2 - x1) * t, y: y + sag * 4 * t * (1 - t), color: paper[i % paper.length] };
		});
	}
	const strings = [flags(70, 330, 52, 9, 13), flags(40, 360, 84, 12, 15), flags(4, 396, 124, 15, 17)];
	// The bloco: rows of heads getting bigger toward the viewer.
	const crowd = Array.from({ length: 46 }, (_, i) => {
		const row = Math.floor(i / 6);
		const t = row / 7;
		const spread = 16 + t * 44;
		return { x: 200 + ((i % 6) - 2.5) * spread * 0.42 + ((i * 37) % 9) - 4, y: 104 + t * 78, r: 3 + t * 5.5, hat: paper[(i * 5) % paper.length], body: i % 3 ? '#ffc52e' : '#ff9a1f' };
	});
</script>

<svg class="fo-art" viewBox="0 0 400 200" preserveAspectRatio="xMidYMid slice" style="height: {height}px" aria-hidden="true">
	<defs>
		<linearGradient id="fo-sky" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0" stop-color="#3b2f8f" />
			<stop offset="0.55" stop-color="#c9557a" />
			<stop offset="1" stop-color="#ffa860" />
		</linearGradient>
		<linearGradient id="fo-street" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0" stop-color="#6d6680" />
			<stop offset="1" stop-color="#3f3a4d" />
		</linearGradient>
		<linearGradient id="fo-foot" x1="0" y1="0" x2="0" y2="1">
			<stop offset="0.5" stop-color="#17122b" stop-opacity="0" />
			<stop offset="0.78" stop-color="#17122b" stop-opacity="0.82" />
			<stop offset="1" stop-color="#17122b" />
		</linearGradient>
	</defs>
	<rect width="400" height="200" fill="url(#fo-sky)" />
	<circle cx="200" cy="70" r="30" fill="#ffd27a" opacity="0.55" />

	<!-- The church at the end of the square -->
	<g fill="#f4efe6">
		<rect x="176" y="40" width="48" height="34" />
		<rect x="168" y="28" width="12" height="46" />
		<rect x="220" y="28" width="12" height="46" />
	</g>
	<path d="M166 28l8-12 8 12zM218 28l8-12 8 12z" fill="#2a6f97" />
	<path d="M174 40l26-11 26 11z" fill="#b5532f" />

	<!-- Houses down both sides, bigger as they come near -->
	<g>
		<path d="M0 20h46v180H0z" fill="#f2b8c6" />
		<path d="M46 44h44v156H46z" fill="#8fc8e8" />
		<path d="M90 60h36v110H90z" fill="#f6d46a" />
		<path d="M126 68h28v84h-28z" fill="#9ad6a0" />
		<path d="M354 20h46v180h-46z" fill="#f6d46a" />
		<path d="M310 44h44v156h-44z" fill="#c8a0e0" />
		<path d="M274 60h36v110h-36z" fill="#f0a070" />
		<path d="M246 68h28v84h-28z" fill="#8fc8e8" />
	</g>
	<g fill="#ffe7a8" opacity="0.9">
		{#each [8, 26, 54, 72, 96, 110, 132, 286, 300, 318, 336, 362, 380] as x, i (x)}
			<rect {x} y={70 + (i % 3) * 8} width="8" height="12" rx="1" />
			<rect {x} y={98 + (i % 2) * 10} width="8" height="12" rx="1" />
		{/each}
	</g>

	<!-- The street, opening toward the viewer -->
	<path d="M176 74h48L330 200H70z" fill="url(#fo-street)" />
	<path d="M176 74L70 200M224 74l106 126" stroke="#d8d2c4" stroke-width="3" />

	<!-- The rival truck -->
	<rect x="183" y="64" width="34" height="11" rx="2" fill="#5a2cb8" />
	<rect x="183" y="56" width="9" height="9" fill="#17122b" />
	<rect x="208" y="56" width="9" height="9" fill="#17122b" />

	<!-- Arches -->
	<g font-family="'Lilita One', sans-serif" font-weight="700" text-anchor="middle" fill="#fff">
		<rect x="163" y="86" width="34" height="13" rx="2" fill="#2db856" />
		<text x="180" y="96.5" font-size="10">×3</text>
		<rect x="203" y="86" width="34" height="13" rx="2" fill="#12a7bd" />
		<text x="220" y="96.5" font-size="10">×2</text>
		<rect x="122" y="116" width="72" height="24" rx="3" fill="#f0479a" />
		<text x="158" y="135" font-size="19">×5</text>
		<rect x="206" y="116" width="72" height="24" rx="3" fill="#2f7bff" />
		<text x="242" y="135" font-size="19">×4</text>
	</g>
	<g stroke="#f4efe6" stroke-width="2.5">
		<path d="M122 116v40M194 116v34M206 116v34M278 116v40" />
	</g>

	<!-- The bloco -->
	{#each crowd as c, i (i)}
		<ellipse cx={c.x} cy={c.y + c.r * 1.5} rx={c.r * 1.1} ry={c.r * 1.5} fill={c.body} />
		<circle cx={c.x} cy={c.y} r={c.r} fill="#d9a070" />
		<path d="M{c.x - c.r * 0.8} {c.y - c.r * 0.7}L{c.x} {c.y - c.r * 2.6}L{c.x + c.r * 0.8} {c.y - c.r * 0.7}z" fill={c.hat} />
	{/each}

	<!-- Flags -->
	{#each strings as string, s (s)}
		{#each string as f, i (i)}
			<path d="M{f.x - 5 - s} {f.y}h{10 + s * 2}l{-5 - s} {9 + s * 3}z" fill={f.color} />
		{/each}
	{/each}

	<!-- The cannon -->
	<g>
		<path d="M178 200l6-34h32l6 34z" fill="#19b7e6" />
		<path d="M181 186h38l-2-10h-34zM184.500 170h31l-0.800-4h-29.400z" fill="#ffc81e" />
		<ellipse cx="200" cy="166" rx="17" ry="5" fill="#f4efe6" />
		<ellipse cx="200" cy="166" rx="12" ry="3" fill="#17122b" />
	</g>

	<!-- The street goes dark at the foot, where the hub writes the game's name -->
	{#if foot}<rect width="400" height="200" fill="url(#fo-foot)" />{/if}
</svg>

<style>
	.fo-art {
		display: block;
		width: 100%;
	}
</style>
