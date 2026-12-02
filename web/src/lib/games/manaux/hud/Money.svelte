<script lang="ts">
	// An amount of reais that counts up or down when it changes, flashes green or red and
	// (with `float`) sends a little "+R$ 200" up from it.
	import { Tween } from 'svelte/motion';
	import { cubicOut } from 'svelte/easing';
	import { fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import { money, moneyShort } from '../types';

	let { value, float = false, short = false }: { value: number; float?: boolean; short?: boolean } = $props();

	const shown = new Tween(0, { duration: ms(600), easing: cubicOut });
	let last: number | null = null;
	let flash = $state<'up' | 'down' | ''>('');
	let deltas = $state<{ id: number; v: number }[]>([]);
	let n = 0;

	$effect(() => {
		const v = value;
		if (last === null) {
			shown.set(v, { duration: 0 });
		} else if (v !== last) {
			shown.set(v);
			flash = v > last ? 'up' : 'down';
			if (float) {
				const id = ++n;
				deltas = [...deltas, { id, v: v - last }];
				setTimeout(() => (deltas = deltas.filter((d) => d.id !== id)), 1400);
			}
			setTimeout(() => (flash = ''), 700);
		}
		last = v;
	});
</script>

<span class="money {flash}">
	{(short ? moneyShort : money)(Math.round(shown.current))}
	{#each deltas as d (d.id)}
		<span class="delta" class:neg={d.v < 0} out:fly={{ y: -24, duration: ms(400) }} in:fly={{ y: 8, duration: ms(250) }}>
			{d.v > 0 ? '+' : '−'}{money(Math.abs(d.v))}
		</span>
	{/each}
</span>

<style>
	.money {
		position: relative;
		font-variant-numeric: tabular-nums;
		transition: color 0.3s;
	}
	.up {
		color: #6ee39a;
	}
	.down {
		color: #ff8a7a;
	}
	.delta {
		position: absolute;
		left: 50%;
		bottom: 100%;
		transform: translateX(-50%);
		white-space: nowrap;
		font-size: 12px;
		font-weight: 800;
		color: #0b1311;
		background: #6ee39a;
		border-radius: 999px;
		padding: 2px 7px;
		margin-bottom: 4px;
		box-shadow: 0 4px 10px rgba(0, 0, 0, 0.4);
		animation: rise 1.4s ease-out forwards;
		pointer-events: none;
	}
	@media (prefers-reduced-motion: reduce) {
		.delta {
			animation: none;
		}
	}
	.delta.neg {
		background: #ff8a7a;
	}
	@keyframes rise {
		0% {
			translate: 0 6px;
		}
		20% {
			translate: 0 0;
		}
		100% {
			translate: 0 -14px;
			opacity: 0.2;
		}
	}
</style>
