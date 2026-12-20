<script lang="ts">
	// The mark of each kind of die: a blade, a shield, both, a leaf, or rubble.
	import type { Kind } from '../types';
	let { kind, size = 16 }: { kind: Kind; size?: number } = $props();
</script>

<svg viewBox="0 0 24 24" width={size} height={size} fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
	{#if kind === 'ataque'}
		<path d="M19 3l2 2-9.5 9.5-3-1.5-1.5-3zM7 13l4 4M5 19l3.5-3.5M4 16l4 4" />
	{:else if kind === 'escudo'}
		<path d="M12 3l8 3v6c0 4.5-3.2 7.6-8 9-4.8-1.4-8-4.5-8-9V6z" />
	{:else if kind === 'misto'}
		<path d="M12 3l8 3v6c0 4.5-3.2 7.6-8 9-4.8-1.4-8-4.5-8-9V6z" />
		<path d="M15.5 7.5l-6 6M8.5 12.5l3 3" />
	{:else if kind === 'cura'}
		<path d="M5 19C5 10 10 5 20 4c0 10-5 15-13 15zM5 19l8-8" />
	{:else}
		<path d="M3 19l4-7 4 3 3-6 7 10z" />
	{/if}
</svg>
