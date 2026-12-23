<script lang="ts">
	// One die. Still in the hand (no value) it is a dark tile with the die's own picture: a
	// sword, a spear, a feather. Rolled, it is a bright tile with the face it landed on.
	// While it tumbles it is a real cube with the die's six faces, thrown up from the hand,
	// spinning and coming down on the face the server rolled, with one small bounce.
	import KindIcon from './art/KindIcon.svelte';
	import { reducedMotion } from '$lib/feel.svelte';
	import type { Kind } from './types';

	let {
		kind,
		def = '',
		value = null,
		faces = [],
		size = 56,
		tumbling = false,
		dead = false
	}: {
		kind: Kind;
		/** The die's id, for its picture (web/static/games/poco/sprites/dados). */
		def?: string;
		/** The face shown; null for a die that hasn't been rolled. 0 is a blank face. */
		value?: number | null;
		/** The die's six faces, for the cube. */
		faces?: number[];
		size?: number;
		tumbling?: boolean;
		/** A die that just repeated a value. */
		dead?: boolean;
	} = $props();

	// How the cube is turned to show each of its faces to the front: front, right, back,
	// left, top, bottom.
	const TURN = [
		[0, 0],
		[0, -90],
		[0, -180],
		[0, 90],
		[-90, 0],
		[90, 0]
	];

	// The cube of this tumble: the rolled value on a face picked at random, the die's other
	// faces around it, and a spin of its own, so no two throws look the same.
	const cube = $derived.by(() => {
		if (!tumbling || value === null || faces.length !== 6 || reducedMotion) return null;
		const rest = [...faces];
		const at = rest.indexOf(value);
		rest.splice(at >= 0 ? at : 0, 1);
		const front = Math.floor(Math.random() * 6);
		rest.splice(front, 0, value);
		const sign = () => (Math.random() < 0.5 ? -1 : 1);
		return {
			vals: rest,
			rx: TURN[front][0],
			ry: TURN[front][1],
			tx: sign() * (720 + 360 * Math.floor(Math.random() * 2)),
			ty: sign() * (540 + 180 * Math.floor(Math.random() * 3)),
			tz: sign() * 180,
			from: Math.round((Math.random() - 0.5) * 60)
		};
	});

	// The ring that spreads from a die the moment it comes to rest.
	let landed = $state(false);
	let was = false;
	$effect(() => {
		if (was && !tumbling) {
			landed = true;
			setTimeout(() => (landed = false), 420);
		}
		was = tumbling;
	});

	// A blank face shows a dot, drawn by the style below, as in the list of faces.
	const face = (v: number) => (v === 0 ? '' : v);
</script>

<span class="die {kind}" class:dead class:raw={value === null} class:rolling={!!cube} class:landed style="--s: {size}px">
	{#if cube}
		<span class="shadow"></span>
		<span class="scene" style="--from: {cube.from}px">
			<span class="cube" style="--rx: {cube.rx}deg; --ry: {cube.ry}deg; --tx: {cube.tx}deg; --ty: {cube.ty}deg; --tz: {cube.tz}deg">
				{#each cube.vals as v, i (i)}
					<span class="face f{i}"><b class:blank={v === 0}>{face(v)}</b></span>
				{/each}
			</span>
		</span>
	{:else if value === null}
		{#if def}
			<img src="/games/poco/sprites/dados/{def}.png" alt="" draggable="false" />
		{:else}
			<KindIcon {kind} size={size * 0.46} />
		{/if}
		<!-- The kind's mark in the corner, where the tile is big enough for it. -->
		{#if size >= 36}<i><KindIcon {kind} size={size * 0.22} /></i>{/if}
	{:else}
		<b class:blank={value === 0}>{face(value)}</b>
		<i><KindIcon {kind} size={size * 0.24} /></i>
	{/if}
</span>

<style>
	.die {
		--c: #ff7a59;
		--d: #b8442a;
		--half: calc(var(--s) / 2);
		position: relative;
		width: var(--s);
		height: var(--s);
		flex: none;
		display: grid;
		/* A cell as big as the tile, so a picture sized in % has something to be a share of. */
		grid-template: 100% / 100%;
		place-items: center;
		border-radius: calc(var(--s) * 0.24);
		background: linear-gradient(160deg, color-mix(in srgb, var(--c) 88%, #fff), var(--c) 55%, var(--d));
		box-shadow:
			inset 0 calc(var(--s) * -0.07) 0 rgba(0, 0, 0, 0.22),
			inset 0 calc(var(--s) * 0.04) 0 rgba(255, 255, 255, 0.28),
			0 3px 0 rgba(0, 0, 0, 0.35);
		color: #1b1410;
	}
	.escudo {
		--c: #6ab4ff;
		--d: #2f6fbd;
	}
	.misto {
		--c: #c9a0ff;
		--d: #7d54c4;
	}
	.cura {
		--c: #86dd8f;
		--d: #3f9a55;
	}
	.entulho {
		--c: #99a19c;
		--d: #5d6561;
	}

	/* In the hand: dark, in the kind's color, so the picture stands out. */
	.raw {
		background: linear-gradient(160deg, color-mix(in srgb, var(--c) 42%, #1d1612), color-mix(in srgb, var(--d) 34%, #120d0a));
		box-shadow:
			inset 0 0 0 2px var(--c),
			inset 0 calc(var(--s) * -0.08) 0 rgba(0, 0, 0, 0.3),
			0 3px 0 rgba(0, 0, 0, 0.4);
		color: var(--c);
	}
	.raw img {
		width: 72%;
		height: 72%;
		object-fit: contain;
		image-rendering: pixelated;
		filter: drop-shadow(0 2px 0 rgba(0, 0, 0, 0.45));
	}
	.raw i {
		opacity: 0.95;
	}

	b {
		font-family: 'Lilita One', var(--display);
		font-weight: 400;
		font-size: calc(var(--s) * 0.62);
		line-height: 1;
		/* Lilita's digits sit a little low in their box. */
		transform: translateY(-4%);
	}
	b.blank {
		width: 0.26em;
		height: 0.26em;
		border-radius: 50%;
		background: currentColor;
		opacity: 0.45;
	}
	i {
		position: absolute;
		right: calc(var(--s) * 0.08);
		bottom: calc(var(--s) * 0.1);
		display: grid;
		opacity: 0.6;
	}
	.dead {
		--c: #ff5d5d;
		--d: #a82525;
		color: #fff;
		animation: crack 0.5s;
	}

	/* ---- The tumble ---- */
	.rolling {
		background: none;
		box-shadow: none;
	}
	.scene {
		position: absolute;
		inset: 0;
		perspective: calc(var(--s) * 5);
		animation: toss 0.82s both;
	}
	.cube {
		position: absolute;
		inset: 0;
		transform-style: preserve-3d;
		animation: spin 0.82s cubic-bezier(0.1, 0.62, 0.22, 1) both;
	}
	.face {
		position: absolute;
		inset: 0;
		display: grid;
		place-items: center;
		border-radius: calc(var(--s) * 0.2);
		background: linear-gradient(160deg, color-mix(in srgb, var(--c) 88%, #fff), var(--c) 55%, var(--d));
		box-shadow: inset 0 0 0 2px rgba(0, 0, 0, 0.18);
		backface-visibility: hidden;
	}
	.f0 {
		transform: translateZ(var(--half));
	}
	.f1 {
		transform: rotateY(90deg) translateZ(var(--half));
	}
	.f2 {
		transform: rotateY(180deg) translateZ(var(--half));
	}
	.f3 {
		transform: rotateY(-90deg) translateZ(var(--half));
	}
	.f4 {
		transform: rotateX(90deg) translateZ(var(--half));
	}
	.f5 {
		transform: rotateX(-90deg) translateZ(var(--half));
	}
	.shadow {
		position: absolute;
		left: 8%;
		right: 8%;
		bottom: -10%;
		height: 18%;
		border-radius: 50%;
		background: rgba(0, 0, 0, 0.5);
		filter: blur(3px);
		animation: shade 0.82s both;
	}
	/* Thrown up from the hand below, over the top, down on the table at 78%, one bounce. */
	@keyframes toss {
		0% {
			transform: translate(var(--from), 110px) scale(0.55);
			opacity: 0;
			animation-timing-function: cubic-bezier(0.2, 0.7, 0.4, 1);
		}
		10% {
			opacity: 1;
		}
		46% {
			transform: translate(calc(var(--from) * 0.3), -34px) scale(1.18);
			animation-timing-function: cubic-bezier(0.55, 0, 0.9, 0.5);
		}
		78% {
			transform: translate(0, 0) scale(1.06, 0.9);
			animation-timing-function: cubic-bezier(0.2, 0.8, 0.5, 1);
		}
		89% {
			transform: translate(0, -9px) scale(1);
			animation-timing-function: cubic-bezier(0.5, 0, 0.9, 0.5);
		}
		100% {
			transform: translate(0, 0) scale(1);
		}
	}
	@keyframes spin {
		from {
			transform: translateZ(calc(var(--half) * -1)) rotateX(calc(var(--rx) + var(--tx))) rotateY(calc(var(--ry) + var(--ty))) rotateZ(var(--tz));
		}
		to {
			transform: translateZ(calc(var(--half) * -1)) rotateX(var(--rx)) rotateY(var(--ry)) rotateZ(0deg);
		}
	}
	@keyframes shade {
		0%,
		10% {
			opacity: 0;
			transform: scale(0.3);
		}
		46% {
			opacity: 0.35;
			transform: scale(0.6);
		}
		78% {
			opacity: 1;
			transform: scale(1.05);
		}
		89% {
			opacity: 0.7;
			transform: scale(0.9);
		}
		100% {
			opacity: 1;
			transform: scale(1);
		}
	}
	/* Come to rest: a ring spreads out and the tile settles. */
	.landed {
		animation: settle 0.3s;
	}
	.landed::after {
		content: '';
		position: absolute;
		inset: -2px;
		border-radius: inherit;
		border: 3px solid color-mix(in srgb, var(--c) 70%, #fff);
		animation: ring 0.4s ease-out forwards;
		pointer-events: none;
	}
	@keyframes settle {
		0% {
			transform: scale(1.08);
		}
		100% {
			transform: none;
		}
	}
	@keyframes ring {
		from {
			opacity: 0.9;
			transform: scale(1);
		}
		to {
			opacity: 0;
			transform: scale(1.5);
		}
	}
	@keyframes crack {
		0%,
		100% {
			transform: none;
		}
		15% {
			transform: translateX(-5px) rotate(-8deg) scale(1.12);
		}
		35% {
			transform: translateX(5px) rotate(7deg) scale(1.12);
		}
		55% {
			transform: translateX(-3px) rotate(-4deg);
		}
		75% {
			transform: translateX(2px) rotate(2deg);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.dead,
		.landed,
		.landed::after {
			animation: none;
		}
	}
</style>
