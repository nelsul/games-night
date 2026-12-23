<script lang="ts">
	// A row of slots. Each state has its own shape, not only its color: a full circle for a
	// success, a struck one for a failure, a flame in the ones a Brasa lit again.
	import Glifo from '../art/Glifo.svelte';
	import type { Slot } from '../types';

	let { slots, shown = slots.length, size = 44, picked, onpick }: { slots: Slot[]; shown?: number; size?: number; picked?: number[]; onpick?: (i: number) => void } = $props();
	const word = (s: Slot, i: number) => (i >= shown ? 'por resolver' : s.lit ? 'reacendido' : s.ok ? 'sucesso' : 'falha');
</script>

{#snippet face(s: Slot, i: number, on: boolean)}
	{#if on || (i < shown && s.lit)}
		<Glifo nome="brasa" size={size * 0.62} />
	{:else if i < shown && s.ok}
		<svg viewBox="0 0 24 24" width={size * 0.5} height={size * 0.5} aria-hidden="true"><path d="M5 12.5 10 17.5 19 7" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" /></svg>
	{:else if i < shown}
		<svg viewBox="0 0 24 24" width={size * 0.5} height={size * 0.5} aria-hidden="true"><path d="M5 19 19 5" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" /></svg>
	{/if}
{/snippet}

<div class="slots" style="--s: {size}px" role="group" aria-label="Slots">
	{#each slots as s, i (i)}
		{@const on = !!picked?.includes(i)}
		{#if onpick && i < shown && !s.ok}
			<button class="slot no pick" class:on aria-pressed={on} aria-label="Slot {i + 1}: falhou. {on ? 'Não reacender' : 'Reacender'}" onclick={() => onpick(i)}>{@render face(s, i, on)}</button>
		{:else}
			<span class="slot" class:ok={i < shown && s.ok} class:no={i < shown && !s.ok} class:lit={i < shown && s.lit} class:turning={i === shown} role="img" aria-label="Slot {i + 1}: {word(s, i)}">{@render face(s, i, false)}</span>
		{/if}
	{/each}
</div>

<style>
	.slots {
		display: flex;
		justify-content: center;
		gap: calc(var(--s) * 0.24);
	}
	.slot {
		width: var(--s);
		height: var(--s);
		flex: none;
		display: grid;
		place-items: center;
		border-radius: 50%;
		border: calc(var(--s) * 0.055) solid #b98a42;
		background: radial-gradient(circle at 50% 35%, #5b4234, #2b1f1a);
		box-shadow: 0 0 0 1.5px #20140f, 0 2px 4px rgba(20, 12, 9, 0.5);
		color: #f6e9cd;
		padding: 0;
	}
	.ok {
		background: radial-gradient(circle at 50% 35%, #8fd0a4, #37795a);
		border-color: #f1d08a;
		color: #fff;
		animation: land 0.3s ease-out;
	}
	.no {
		background: #2b211d;
		border-color: #7d6a55;
		border-style: dashed;
		color: #ffa493;
		animation: land 0.3s ease-out;
	}
	.lit,
	.on {
		background: radial-gradient(circle at 50% 35%, #fff0c8, #f0a35e);
		border-color: #f1d08a;
		border-style: solid;
	}
	.turning {
		animation: turn 0.34s linear infinite;
		border-top-color: #fff0c8;
	}
	.pick {
		box-shadow: 0 0 0 3px rgba(224, 123, 57, 0.35);
	}
	.pick.on {
		box-shadow: 0 0 0 3px #a8501f;
	}
	@keyframes turn {
		to {
			transform: rotate(360deg);
		}
	}
	@keyframes land {
		from {
			transform: scale(1.25);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.slot {
			animation: none !important;
		}
	}
</style>
