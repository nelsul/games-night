<script lang="ts">
	// A word of the game's own that explains itself when tapped.
	import type { Snippet } from 'svelte';
	import type { Palavra } from '../glossario';
	import { useJogo } from '../jogo.svelte';

	let { id, children }: { id: Palavra; children: Snippet } = $props();
	const jogo = useJogo();
</script>

<button type="button" class="termo" onclick={(e) => (e.stopPropagation(), (jogo.term = id))}>{@render children()}</button>

<style>
	.termo {
		position: relative;
		display: inline;
		padding: 0;
		border: 0;
		background: none;
		font: inherit;
		color: inherit;
		text-decoration: underline dotted;
		text-decoration-thickness: 1.5px;
		text-underline-offset: 3px;
	}
	/* A small word, with a finger's room around it. */
	.termo::after {
		content: '';
		position: absolute;
		inset: -13px -4px;
	}
</style>
