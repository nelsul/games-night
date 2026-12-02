<script lang="ts" module>
	// The game's own stroke icons for the panels around the board.
	export type GIconName =
		| 'dice'
		| 'wallet'
		| 'cards'
		| 'swap'
		| 'book'
		| 'wave'
		| 'coin'
		| 'hammer'
		| 'home'
		| 'flag'
		| 'lock'
		| 'arrow'
		| 'check'
		| 'x'
		| 'alert'
		| 'up'
		| 'crown'
		| 'eye'
		| 'expand'
		| 'rotate'
		| 'tilt'
		| 'menu'
		| 'clock'
		| 'stop'
		| 'music';
</script>

<script lang="ts">
	let { name, size = 20 }: { name: GIconName; size?: number } = $props();
</script>

<svg style="flex: none" width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
	{#if name === 'dice'}
		<rect x="3" y="3" width="18" height="18" rx="4" /><circle cx="8" cy="8" r="1.3" fill="currentColor" /><circle cx="16" cy="16" r="1.3" fill="currentColor" /><circle cx="12" cy="12" r="1.3" fill="currentColor" /><circle cx="16" cy="8" r="1.3" fill="currentColor" /><circle cx="8" cy="16" r="1.3" fill="currentColor" />
	{:else if name === 'wallet'}
		<path d="M3 7a2 2 0 0 1 2-2h12v4" /><rect x="3" y="7" width="18" height="13" rx="2" /><path d="M16 13.5h2" />
	{:else if name === 'cards'}
		<rect x="7" y="3" width="12" height="16" rx="2" /><path d="M5 6.5 3.6 7a2 2 0 0 0-1.2 2.5l3.4 9.9A2 2 0 0 0 8.3 20.6L10 20" />
	{:else if name === 'swap'}
		<path d="M4 8h14l-4-4" /><path d="M20 16H6l4 4" />
	{:else if name === 'book'}
		<path d="M4 5a2 2 0 0 1 2-2h13v16H6a2 2 0 0 0-2 2z" /><path d="M4 19V5" /><path d="M8 7h7M8 11h5" />
	{:else if name === 'wave'}
		<path d="M2 9c2.5-2 4.5-2 7 0s4.5 2 7 0 4.5-2 6 0" /><path d="M2 15c2.5-2 4.5-2 7 0s4.5 2 7 0 4.5-2 6 0" />
	{:else if name === 'coin'}
		<circle cx="12" cy="12" r="9" /><path d="M14.5 9.5c-.5-1-1.5-1.5-2.5-1.5-1.5 0-2.5.8-2.5 2s1 1.7 2.5 2 2.5.8 2.5 2-1 2-2.5 2c-1 0-2-.5-2.5-1.5M12 6.5v1.5M12 16v1.5" />
	{:else if name === 'hammer'}
		<path d="m14 13-8.5 8.5a2.1 2.1 0 0 1-3-3L11 10" /><path d="m16 16 6-6" /><path d="m8 8 6-6" /><path d="m9 7 8 8" />
	{:else if name === 'home'}
		<path d="M3 11 12 4l9 7" /><path d="M5 10v10h14V10" /><path d="M10 20v-6h4v6" />
	{:else if name === 'flag'}
		<path d="M5 21V4" /><path d="M5 4h11l-2 4 2 4H5" />
	{:else if name === 'lock'}
		<rect x="4" y="10" width="16" height="11" rx="2" /><path d="M8 10V7a4 4 0 0 1 8 0v3" />
	{:else if name === 'arrow'}
		<path d="M5 12h14" /><path d="m13 6 6 6-6 6" />
	{:else if name === 'check'}
		<path d="m5 12 5 5 9-10" />
	{:else if name === 'x'}
		<path d="M6 6l12 12M18 6 6 18" />
	{:else if name === 'alert'}
		<path d="M12 3 2 20h20z" /><path d="M12 10v4M12 17.5v.5" />
	{:else if name === 'up'}
		<path d="m6 14 6-6 6 6" />
	{:else if name === 'crown'}
		<path d="m3 8 4 4 5-7 5 7 4-4-2 11H5z" />
	{:else if name === 'eye'}
		<path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12z" /><circle cx="12" cy="12" r="3" />
	{:else if name === 'expand'}
		<path d="M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5" />
	{:else if name === 'rotate'}
		<path d="M20 12a8 8 0 1 1-2.3-5.7" /><path d="M20 4v5h-5" />
	{:else if name === 'tilt'}
		<path d="M3 17 9 7h12l-6 10z" />
	{:else if name === 'menu'}
		<path d="M4 7h16M4 12h16M4 17h16" />
	{:else if name === 'clock'}
		<circle cx="12" cy="12" r="9" /><path d="M12 7v5l3 2" />
	{:else if name === 'stop'}
		<circle cx="12" cy="12" r="9" /><rect x="9" y="9" width="6" height="6" rx="1" />
	{:else if name === 'music'}
		<path d="M9 18V5l11-2v13" /><circle cx="6.5" cy="18" r="2.5" /><circle cx="17.5" cy="16" r="2.5" />
	{/if}
</svg>
