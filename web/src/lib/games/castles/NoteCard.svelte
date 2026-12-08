<script lang="ts">
	// One of a rival's face-down cards, as this player has noted it: a question mark until
	// they guess, then the character they guessed. The note lives only on this phone; the
	// card spins whenever spin changes (a tap, a new guess).
	import { cubicOut } from 'svelte/easing';
	import { ms } from '$lib/feel.svelte';
	import RoleArt from './art/RoleArt.svelte';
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
	<span class="note" class:set={!!role} style="width: {Math.round(height * 0.72)}px; height: {height}px" in:turn={{ duration: ms(450) }}>
		{#if role}
			<RoleArt {role} size={Math.round(height * 0.62)} />
		{:else}
			<span class="q" style="font-size: {Math.round(height * 0.5)}px">?</span>
		{/if}
	</span>
{/key}

<style>
	.note {
		display: flex;
		align-items: center;
		justify-content: center;
		border-radius: 5px;
		border: 1.5px dashed rgba(240, 201, 106, 0.55);
		background: linear-gradient(#4a2620, #2e1712);
		box-sizing: border-box;
		backface-visibility: visible;
	}
	.note.set {
		border-style: solid;
		border-color: rgba(240, 201, 106, 0.8);
		background: linear-gradient(#5a3a22, #3a2414);
	}
	.q {
		font-weight: 800;
		line-height: 1;
		color: rgba(240, 201, 106, 0.75);
		font-family: Georgia, 'Times New Roman', serif;
	}
</style>
