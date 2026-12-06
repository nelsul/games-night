<script lang="ts">
	// The Vel Aster poster for the billboard and the game page: the academy on its cliff at
	// dusk (the title screen picture), with three portraits of the cast in front.
	import { ART } from './types';
	let { height = 290 }: { height?: number } = $props();
</script>

<div class="va-art" style="height: {height}px" role="img" aria-label="Arte de Vel Aster: a academia no alto de um penhasco ao entardecer, com Maren, Isadora e Bento à frente">
	<img class="bg" src="{ART}/cenas/titulo.png" alt="" />
	<img class="p p1" src="{ART}/retratos/isadora.png" alt="" />
	<img class="p p2" src="{ART}/retratos/maren.png" alt="" />
	<img class="p p3" src="{ART}/retratos/bento_sorriso.png" alt="" />
</div>

<style>
	.va-art {
		position: relative;
		width: 100%;
		overflow: hidden;
		background: #14111d;
	}
	img {
		image-rendering: pixelated;
		position: absolute;
	}
	.bg {
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
	}
	.p {
		bottom: 0;
		height: 46%;
		aspect-ratio: 96 / 80;
		filter: drop-shadow(0 0 0 #000);
	}
	.p1 {
		left: 0;
		transform: scaleX(-1);
	}
	.p2 {
		left: 50%;
		translate: -50% 0;
		height: 52%;
	}
	.p3 {
		right: 0;
	}
</style>
