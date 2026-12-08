<script lang="ts">
	// A small drawn sign for each action: a wheat stalk, the people's coins, a crown, a loot
	// sack, a dagger, swapping arrows and a siege tower. Lines take the current color.
	import type { Kind } from '../types';
	let { kind, size = 22 }: { kind: Kind; size?: number } = $props();
</script>

<svg viewBox="0 0 24 24" width={size} height={size} aria-hidden="true" style="display: block" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
	{#if kind === 'income'}
		<path d="M12 21V7" />
		<path d="M12 9c-3-.5-4.5-2.5-4.5-5 3 .5 4.5 2.5 4.5 5zM12 9c3-.5 4.5-2.5 4.5-5-3 .5-4.5 2.5-4.5 5z" />
		<path d="M12 14c-3-.5-4.5-2.5-4.5-5 3 .5 4.5 2.5 4.5 5zM12 14c3-.5 4.5-2.5 4.5-5-3 .5-4.5 2.5-4.5 5z" />
		<path d="M12 19c-3-.5-4.5-2.5-4.5-5 3 .5 4.5 2.5 4.5 5zM12 19c3-.5 4.5-2.5 4.5-5-3 .5-4.5 2.5-4.5 5z" />
	{:else if kind === 'aid'}
		<ellipse cx="9" cy="16" rx="5" ry="2" />
		<path d="M4 16v3c0 1.1 2.2 2 5 2s5-.9 5-2v-3" />
		<ellipse cx="15" cy="7" rx="5" ry="2" />
		<path d="M10 7v3c0 1.1 2.2 2 5 2s5-.9 5-2V7" />
	{:else if kind === 'tax'}
		<path d="M4 17L5.5 7l4.5 4.5L12 5l2 6.5L18.5 7 20 17z" />
		<path d="M4 20.5h16" />
		<circle cx="12" cy="14" r="1.2" fill="currentColor" stroke="none" />
	{:else if kind === 'steal'}
		<path d="M9 8h6c3 2.5 5 6 5 9a4 4 0 0 1-4 4H8a4 4 0 0 1-4-4c0-3 2-6.5 5-9z" />
		<path d="M9 8L7.5 4h9L15 8" />
		<path d="M10 15h4M12 13v4" />
	{:else if kind === 'ambush'}
		<path d="M19.5 4.5l-9 9" stroke-width="2.6" />
		<path d="M20 4l-1.2 3.8L10 16.6 7.4 14 16.2 5.2z" />
		<path d="M6 12l6 6" />
		<path d="M8.5 15.5L4 20" stroke-width="2.4" />
	{:else if kind === 'exchange'}
		<path d="M4 8h15M15.5 4.5L19 8l-3.5 3.5" />
		<path d="M20 16H5M8.5 12.5L5 16l3.5 3.5" />
	{:else}
		<path d="M6 21V9h2V6h2.5v3h3V6H16v3h2v12z" />
		<path d="M10 21v-4a2 2 0 0 1 4 0v4" />
		<path d="M10 12.5h4" />
	{/if}
</svg>
