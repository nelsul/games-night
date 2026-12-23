<script lang="ts">
	// The weather over the map: leaves in autumn, a few flakes in the frost, snow after the
	// First Snow. Only CSS, and nothing at all for people who asked for less motion.
	import { reducedMotion } from '$lib/feel.svelte';
	/** `storm`: it is just coming down for the first time, or has been for a while ('cheia'). */
	let { season, storm = false }: { season: string; storm?: boolean | 'cheia' } = $props();
	const snow = $derived(season === 'neve' || season === 'geada');
	const n = $derived(storm ? 150 : season === 'neve' ? 26 : season === 'folhas' ? 14 : season === 'dourado' ? 5 : 8);
	const bits = $derived(Array.from({ length: n }, (_, i) => ({ x: (i * 37 + 11) % 100, d: (storm ? 2.4 : 7) + ((i * 53) % 60) / (storm ? 25 : 10), w: storm === 'cheia' ? -((i * 29) % 48) / 10 : storm ? ((i * 29) % 24) / 10 : -((i * 29) % 130) / 10, s: 0.6 + ((i * 17) % 10) / 14, c: i % 3 })));
</script>

{#if !reducedMotion}
	<div class="tempo" class:snow class:storm aria-hidden="true">
		{#each bits as b, i (i)}<i class="c{b.c}" style="left: {b.x}%; animation-duration: {b.d}s; animation-delay: {b.w}s; --s: {b.s}"></i>{/each}
	</div>
{/if}

<style>
	.tempo {
		position: absolute;
		inset: 0;
		overflow: hidden;
		container-type: size;
		pointer-events: none;
	}
	i {
		position: absolute;
		top: -14px;
		width: 9px;
		height: 6px;
		border-radius: 90% 10% 90% 10%;
		background: #b8673a;
		opacity: 0.75;
		animation: fall linear infinite;
	}
	.c1 {
		background: #d08a3e;
	}
	.c2 {
		background: #8c4a2f;
	}
	.snow i {
		width: 6px;
		height: 6px;
		border-radius: 50%;
		background: #fff;
		box-shadow: 0 0 2px rgba(110, 133, 150, 0.6);
		opacity: 0.9;
	}
	.storm i {
		width: 9px;
		height: 9px;
		box-shadow: 0 0 3px 1px rgba(90, 113, 134, 0.55);
	}
	@keyframes fall {
		from {
			transform: translate(0, 0) rotate(0) scale(var(--s));
		}
		50% {
			transform: translate(26px, 45cqh) rotate(190deg) scale(var(--s));
		}
		to {
			transform: translate(-8px, 104cqh) rotate(400deg) scale(var(--s));
		}
	}
</style>
