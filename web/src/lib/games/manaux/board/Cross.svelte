<script lang="ts">
	// A flat picture standing up at (x, y): n copies crossed around a vertical axis, so a
	// tree or a dome keeps its volume from every side. n = 1 is a single upright panel.
	let {
		svg,
		x,
		y,
		w,
		h,
		n = 3,
		z = 0
	}: { svg: string; x: number; y: number; w: number; h: number; n?: number; z?: number } = $props();
</script>

<div class="cross" style="left:{x}px;top:{y}px;transform:translateZ({z}px)">
	{#each Array(n) as _, k (k)}
		<div class="turn" style="transform:rotateZ({(k * 180) / n}deg)">
			<div class="plane" style="left:{-w / 2}px;top:{-h}px;width:{w}px;height:{h}px">
				<!-- eslint-disable-next-line svelte/no-at-html-tags -->
				{@html svg}
			</div>
		</div>
	{/each}
</div>

<style>
	.cross,
	.turn {
		position: absolute;
		width: 0;
		height: 0;
		transform-style: preserve-3d;
		pointer-events: none;
	}
	.turn {
		left: 0;
		top: 0;
	}
	.plane {
		position: absolute;
		transform-origin: 50% 100%;
		transform: rotateX(-90deg);
		line-height: 0;
		backface-visibility: visible;
	}
	.plane :global(svg) {
		width: 100%;
		height: 100%;
		display: block;
	}
</style>
