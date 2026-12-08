<script lang="ts">
	// A card face down: a gold-edged back with a shield and crossed lines. size is the
	// card's height; it is a little narrower than tall.
	let { size = 40 }: { size?: number } = $props();
</script>

<svg viewBox="0 0 36 50" width={Math.round(size * 0.72)} height={size} aria-hidden="true" style="display: block">
	<rect x="1" y="1" width="34" height="48" rx="4" fill="#5a2a22" stroke="#d9a441" stroke-width="1.6" />
	<rect x="4.5" y="4.5" width="27" height="41" rx="2" fill="none" stroke="#d9a441" stroke-width="0.8" opacity="0.6" />
	<path d="M4.5 4.5l27 41M31.5 4.5l-27 41" stroke="#d9a441" stroke-width="0.6" opacity="0.25" />
	<path d="M18 15l7 2.5v6.5c0 5-3.2 8-7 9.5-3.8-1.5-7-4.5-7-9.5v-6.5z" fill="#3a1a14" stroke="#f0c96a" stroke-width="1.4" stroke-linejoin="round" />
	<path d="M18 19v10M14.5 23h7" stroke="#f0c96a" stroke-width="1.4" stroke-linecap="round" />
</svg>
