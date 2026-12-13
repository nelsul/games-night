<script lang="ts">
	// One of a rival's face-down cards, as this player has noted it: a question mark until
	// they guess, then the character they guessed. The note lives only on this phone; the
	// card spins whenever spin changes (a tap, a new guess).
	import { cubicOut } from 'svelte/easing';
	import { ms } from '$lib/feel.svelte';
	import RoleCard from './art/RoleCard.svelte';
	import type { Role } from './types';

	let { role = null, height = 50, spin = 0 }: { role?: Role | null; height?: number; spin?: number } = $props();

	function turn(_: Element, { duration }: { duration: number }) {
		return {
			duration,
			easing: cubicOut,
			css: (t: number) => `transform: perspective(240px) rotateY(${(1 - t) * 360}deg)`
		};
	}
</script>

{#key `${spin}:${role}`}
	{#if role}
		<span class="guessed" in:turn={{ duration: ms(450) }}><RoleCard {role} size={height} /></span>
	{:else}
		<span class="note" style="width: {Math.round(height * (100 / 140))}px; height: {height}px" in:turn={{ duration: ms(450) }}>
			<span class="q" style="font-size: {Math.round(height * 0.5)}px">?</span>
		</span>
	{/if}
{/key}

<style>
	.note {
		display: flex;
		align-items: center;
		justify-content: center;
		border-radius: 5px;
		border: 1.5px dashed var(--gilt-deep, #96661a);
		background:
			repeating-linear-gradient(45deg, rgba(232, 181, 77, 0.08) 0 4px, transparent 4px 8px),
			var(--ink-700, #2a2636);
		box-sizing: border-box;
		backface-visibility: visible;
	}
	/* A guess, not a fact: the card a little faded, with a pencil-like dashed edge. */
	.guessed {
		position: relative;
		display: block;
		line-height: 0;
		opacity: 0.88;
	}
	.guessed::after {
		content: '';
		position: absolute;
		inset: -2px;
		border: 1.5px dashed var(--gilt, #e8b54d);
		border-radius: 6px;
		pointer-events: none;
	}
	.q {
		font-weight: 800;
		line-height: 1;
		color: var(--gilt, #e8b54d);
		font-family: var(--display, Georgia, serif);
	}
</style>
