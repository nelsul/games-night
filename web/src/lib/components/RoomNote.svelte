<script lang="ts">
	// A short note about the person's room, over whatever page they are on (showRoomNote in
	// lib/rooms.svelte.ts): "Você saiu da sala XXXX em outro aparelho." Lives once, in the root
	// layout, and goes away by itself.
	import { fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import { roomNote } from '$lib/rooms.svelte';
</script>

<!-- Always there, so screen readers hear the note when it appears. -->
<div role="status">
	{#if roomNote.text}
		<p class="note" transition:fly={{ y: -20, duration: ms(200) }}>{roomNote.text}</p>
	{/if}
</div>

<style>
	.note {
		position: fixed;
		left: 50%;
		top: calc(10px + var(--safe-top));
		transform: translateX(-50%);
		z-index: 90;
		width: min(92vw, 520px);
		margin: 0;
		background: rgba(40, 40, 40, 0.97);
		border: 1px solid var(--line-strong);
		border-radius: 14px;
		padding: 12px 14px;
		color: #fff;
		font-size: 14px;
		line-height: 1.35;
		box-shadow: 0 8px 24px rgba(0, 0, 0, 0.5);
		pointer-events: none;
	}
</style>
