<script lang="ts">
	// A six-sided die with pips. It tumbles for a moment and settles on `value`.
	import { onDestroy } from 'svelte';
	import { reducedMotion } from '$lib/feel.svelte';

	let { value, size = 84, spin = 700 }: { value: number; size?: number; spin?: number } = $props();

	let shown = $state(1);
	let rolling = $state(false);
	let timer: ReturnType<typeof setInterval> | undefined;
	let stop: ReturnType<typeof setTimeout> | undefined;

	// Where the pips go on a 3 by 3 grid, for each face.
	const faces: Record<number, number[]> = {
		1: [4],
		2: [0, 8],
		3: [0, 4, 8],
		4: [0, 2, 6, 8],
		5: [0, 2, 4, 6, 8],
		6: [0, 2, 3, 5, 6, 8]
	};

	$effect(() => {
		const target = value;
		clearInterval(timer);
		clearTimeout(stop);
		if (reducedMotion) {
			shown = target;
			rolling = false;
			return;
		}
		rolling = true;
		timer = setInterval(() => (shown = 1 + Math.floor(Math.random() * 6)), 80);
		stop = setTimeout(() => {
			clearInterval(timer);
			shown = target;
			rolling = false;
		}, spin);
	});
	onDestroy(() => {
		clearInterval(timer);
		clearTimeout(stop);
	});
</script>

<div class="die" class:rolling style="width:{size}px;height:{size}px;padding:{size * 0.11}px" role="img" aria-label="Dado: {shown}">
	{#each Array(9) as _, i (i)}
		<span class="cell">{#if faces[shown].includes(i)}<i></i>{/if}</span>
	{/each}
</div>

<style>
	.die {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		grid-template-rows: repeat(3, 1fr);
		flex: none;
		box-sizing: border-box;
		border-radius: 20%;
		background: linear-gradient(160deg, #fff8ea, #d9c9a8);
		box-shadow: 0 8px 18px #000a, inset 0 -4px 0 #00000022;
	}
	.die.rolling {
		animation: tumble 0.35s linear infinite;
	}
	.cell {
		display: grid;
		place-items: center;
	}
	i {
		width: 70%;
		aspect-ratio: 1;
		border-radius: 50%;
		background: #2a1a14;
	}
	@keyframes tumble {
		to {
			transform: rotate(360deg);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.die.rolling {
			animation: none;
		}
	}
</style>
