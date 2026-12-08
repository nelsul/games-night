<script lang="ts">
	// A character's emblem: a heraldic shield in the character's color with a simple
	// drawn sign (crown and coins, crossed daggers, helm, scroll, tower shield).
	import { roleInfo, type Role } from '../types';
	let { role, size = 64, dim = false }: { role: Role; size?: number; dim?: boolean } = $props();
	const c = $derived(roleInfo[role].color);
	const ink = '#f4e6c4';
</script>

<svg viewBox="0 0 64 64" width={size} height={size} role="img" aria-label={roleInfo[role].name} style="display: block; opacity: {dim ? 0.45 : 1}">
	<path d="M8 6h48v26c0 14-11 22-24 27C19 54 8 46 8 32z" fill={c} stroke="#2a1d10" stroke-width="2.5" stroke-linejoin="round" />
	<path d="M12 10h40v22c0 11-9 18-20 22-11-4-20-11-20-22z" fill="none" stroke={ink} stroke-opacity="0.35" stroke-width="1.5" />
	<g fill="none" stroke={ink} stroke-width="3" stroke-linecap="round" stroke-linejoin="round">
		{#if role === 'baron'}
			<path d="M19 30l3-12 6 7 4-9 4 9 6-7 3 12z" fill={ink} fill-opacity="0.18" />
			<path d="M19 34h26" />
			<circle cx="26" cy="43" r="3.5" />
			<circle cx="38" cy="43" r="3.5" />
		{:else if role === 'mercenary'}
			<path d="M20 18l22 26M44 18L22 44" />
			<path d="M17 21l6-6M47 21l-6-6" />
			<path d="M38 45l5-2M26 45l-5-2" />
		{:else if role === 'knight'}
			<path d="M21 42V28c0-7 5-12 11-12s11 5 11 12v14z" fill={ink} fill-opacity="0.18" />
			<path d="M21 31h22M32 31v11" />
			<path d="M32 16c2-4 6-5 9-4" />
		{:else if role === 'herald'}
			<path d="M20 18h22c2 0 3 2 3 4v20c0 2-1 4-3 4H22" />
			<path d="M20 18c-2 0-3 2-3 4s1 4 3 4h4M22 46c-2 0-3-2-3-4V22" />
			<path d="M27 27h12M27 33h12M27 39h8" />
		{:else}
			<path d="M32 15l12 5v10c0 9-6 14-12 17-6-3-12-8-12-17V20z" fill={ink} fill-opacity="0.18" />
			<path d="M32 22v18M25 30h14" />
		{/if}
	</g>
</svg>
