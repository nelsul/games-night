<script lang="ts">
	// A neighborhood deed with a little sobrado on it.
	let { size = 88 }: { size?: number } = $props();
</script>

<svg viewBox="0 0 88 88" width={size} height={size} aria-hidden="true">
	<rect x="14" y="10" width="60" height="72" rx="6" fill="#f1ead9" stroke="#0b1311" stroke-width="2.5" />
	<path d="M14 16a6 6 0 0 1 6-6h48a6 6 0 0 1 6 6v10H14z" fill="#3fbf6f" stroke="#0b1311" stroke-width="2.5" />
	<rect x="30" y="44" width="28" height="26" fill="#f4c9c9" stroke="#0b1311" stroke-width="2" />
	<path d="M26 45 L44 32 L62 45 Z" fill="#e23d3d" stroke="#0b1311" stroke-width="2" stroke-linejoin="round" />
	<rect x="40" y="58" width="8" height="12" fill="#3b2a1c" />
	<rect x="34" y="49" width="6" height="6" fill="#2c4a5a" /><rect x="48" y="49" width="6" height="6" fill="#2c4a5a" />
</svg>
