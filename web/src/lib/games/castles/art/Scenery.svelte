<script lang="ts">
	// The night behind the table: a moon, a few stars, and cut-paper hills with far-off
	// towers along the bottom. Flat shapes in the ink tones, dim enough that nothing on top
	// has to fight it. Decoration only: it never takes a tap.
</script>

<div class="scene" aria-hidden="true">
	<svg class="sky" viewBox="0 0 400 220" preserveAspectRatio="xMidYMin slice">
		<circle cx="318" cy="58" r="64" fill="#e8b54d" opacity="0.05" />
		<circle cx="318" cy="58" r="22" fill="#efe3c6" opacity="0.16" />
		<circle cx="327" cy="52" r="20" fill="#14121b" opacity="0.9" />
		{#each [[40, 30, 1.2], [92, 70, 0.9], [150, 22, 1.1], [210, 56, 0.8], [252, 18, 1], [372, 104, 0.9], [24, 120, 0.8], [182, 110, 0.7]] as [x, y, r], i (i)}
			<circle cx={x} cy={y} {r} fill="#efe3c6" opacity="0.35" />
		{/each}
	</svg>
	<svg class="land" viewBox="0 0 400 160" preserveAspectRatio="xMidYMax slice">
		<!-- far ridge with towers -->
		<path
			d="M0 92 Q60 70 120 84 L120 62 h6 v-6 h4 v6 h4 v-6 h4 v6 h6 v26 Q190 70 250 80 L250 54 h5 v-5 h4 v5 h4 v-5 h4 v5 h5 v30 Q330 66 400 82 V160 H0 Z"
			fill="#1d1a27"
		/>
		<!-- banner on the far keep -->
		<path d="M261 49 v-12" stroke="#1d1a27" stroke-width="2" />
		<path d="M261 37 l10 3 -10 3 z" fill="#c0453a" opacity="0.55" />
		<!-- near hills -->
		<path d="M0 122 Q80 98 170 116 T400 112 V160 H0 Z" fill="#191622" />
		<path d="M0 142 Q120 124 230 140 T400 136 V160 H0 Z" fill="#15131d" />
	</svg>
</div>

<style>
	.scene {
		position: fixed;
		inset: 0;
		z-index: 0;
		pointer-events: none;
		overflow: hidden;
	}
	svg {
		position: absolute;
		left: 0;
		width: 100%;
		display: block;
	}
	.sky {
		top: 0;
		height: 220px;
	}
	.land {
		bottom: 0;
		height: 160px;
	}
</style>
