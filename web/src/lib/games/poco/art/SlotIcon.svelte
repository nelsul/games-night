<script lang="ts">
	// The mark of each armor slot: a helm, a chest piece, a gauntlet, a boot.
	import type { Slot } from '../types';
	let { slot, size = 20 }: { slot: Slot; size?: number } = $props();
</script>

<svg viewBox="0 0 24 24" width={size} height={size} fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
	{#if slot === 'elmo'}
		<path d="M4 14c0-6 3.5-10 8-10s8 4 8 10v5h-5v-5H9v5H4zM12 4v6" />
	{:else if slot === 'peitoral'}
		<path d="M7 3l5 3 5-3 4 4-3 4v9H6v-9L3 7zM12 6v14" />
	{:else if slot === 'luvas'}
		<path d="M7 21v-5l-3-4V7l3 2V4h3v5-6h3v6-5h3v6l2-2v5l-3 6v3z" />
	{:else}
		<path d="M8 3h6v10l6 4v4H5v-5l3-2z" />
		<path d="M5 18h15" />
	{/if}
</svg>
