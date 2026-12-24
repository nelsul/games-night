<script lang="ts">
	// The top of the tower, with the Bell hanging in it. The scene is one picture and the Bell
	// another, so it can swing: a breath of wind while nobody touches it, wide when it is rung.
	import { reducedMotion } from '$lib/feel.svelte';
	import Cena from '../art/Cena.svelte';
	import { pintada } from '../art/pintadas';

	let { ringing = false, calm = false }: { ringing?: boolean; /** It has just been rung, and is settling. */ calm?: boolean } = $props();
	const scene = pintada('cena/fim/sino');
	const bell = pintada('peca/sino');
	const at = scene?.sino;
	let lost = $state(false);
</script>

{#if scene && bell && at && !lost}
	<div class="torre" class:ringing class:calm class:still={reducedMotion}>
		<div class="pic" style="--r: {scene.w / scene.h}; --x: {at[0]}; --y: {at[1] + at[2] * 0.55 * (scene.w / scene.h)}">
			<img class="back" src={scene.src} alt="" draggable="false" onerror={() => (lost = true)} />
			<span class="glow" style="left: {at[0] * 100}%; top: {at[1] * 100}%; width: {at[2] * 260}%"></span>
			<span class="bell" style="left: {at[0] * 100}%; top: {at[1] * 100}%; width: {at[2] * 100}%; aspect-ratio: {bell.w} / {bell.h}"><img src={bell.src} alt="" draggable="false" onerror={() => (lost = true)} /></span>
			{#if ringing && !reducedMotion}{#each [0, 1, 2] as i (i)}<i class="wave" style="left: {at[0] * 100}%; top: {(at[1] + at[2] * 0.6) * 100}%; animation-delay: {i * 1.5}s"></i>{/each}{/if}
		</div>
	</div>
{:else}<Cena id="fim/sino" />{/if}

<style>
	.torre {
		position: relative;
		width: 100%;
		height: 100%;
		overflow: hidden;
		container-type: size;
	}
	/* The picture covers the box, as `object-fit: cover` would, and the Bell keeps its place on it. */
	.pic {
		position: absolute;
		--w: max(100cqw, 100cqh * var(--r));
		--h: calc(var(--w) / var(--r));
		/* The Bell goes to the middle, as far as the picture still covers everything. */
		left: clamp(100cqw - var(--w), 50cqw - var(--x) * var(--w), 0px);
		top: clamp(100cqh - var(--h), 50cqh - var(--y) * var(--h), 0px);
		width: var(--w);
		height: var(--h);
	}
	img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
	}
	.bell {
		position: absolute;
		translate: -50% -6%;
		transform-origin: 50% 6%;
		animation: breeze 5s ease-in-out infinite;
	}
	.glow {
		position: absolute;
		aspect-ratio: 1;
		translate: -50% -32%;
		border-radius: 50%;
		background: radial-gradient(closest-side, rgba(255, 224, 150, 0.9), rgba(255, 224, 150, 0.35) 45%, transparent);
		opacity: 0;
	}
	.wave {
		position: absolute;
		width: 40%;
		aspect-ratio: 1;
		translate: -50% -50%;
		border-radius: 50%;
		border: 3px solid rgba(255, 236, 184, 0.9);
		opacity: 0;
		animation: wave 2.4s ease-out forwards;
	}
	.ringing .bell {
		animation: ring 5.6s ease-in-out both;
	}
	.ringing .glow {
		animation: glow 5.6s ease-out both;
	}
	.ringing .back {
		animation: tremble 5.6s linear both;
	}
	.calm .bell {
		animation-duration: 3.4s;
	}
	.calm .glow {
		opacity: 0.45;
	}
	.still *,
	.still .bell {
		animation: none;
	}
	.still.ringing .glow {
		opacity: 0.8;
	}
	@keyframes breeze {
		0%,
		100% {
			transform: rotate(-1.1deg);
		}
		50% {
			transform: rotate(1.1deg);
		}
	}
	/* Three strokes, one and a half seconds apart, each wider: the sound is sfx.ring. */
	@keyframes ring {
		0% {
			transform: rotate(0);
		}
		4% {
			transform: rotate(-9deg);
		}
		14% {
			transform: rotate(8deg);
		}
		27% {
			transform: rotate(-14deg);
		}
		40% {
			transform: rotate(13deg);
		}
		54% {
			transform: rotate(-19deg);
		}
		67% {
			transform: rotate(16deg);
		}
		80% {
			transform: rotate(-11deg);
		}
		91% {
			transform: rotate(6deg);
		}
		100% {
			transform: rotate(-2deg);
		}
	}
	@keyframes glow {
		0%,
		26%,
		53% {
			opacity: 0.15;
		}
		4% {
			opacity: 0.6;
		}
		31% {
			opacity: 0.8;
		}
		58% {
			opacity: 1;
		}
		100% {
			opacity: 0.5;
		}
	}
	@keyframes wave {
		from {
			scale: 0.4;
			opacity: 0.95;
		}
		to {
			scale: 3.4;
			opacity: 0;
		}
	}
	@keyframes tremble {
		0%,
		8%,
		26%,
		34%,
		53%,
		63%,
		100% {
			transform: none;
		}
		2%,
		28%,
		55% {
			transform: translate(1.5px, 1px);
		}
		5%,
		31%,
		59% {
			transform: translate(-1.5px, -1px);
		}
	}
</style>
