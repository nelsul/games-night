<script lang="ts">
	// Two kept cards fanned out, the top one an embargo stamp.
	let { size = 88 }: { size?: number } = $props();
</script>

<svg viewBox="0 0 88 88" width={size} height={size} aria-hidden="true">
	<rect x="14" y="16" width="44" height="60" rx="6" fill="#7aa7ff" stroke="#0b1311" stroke-width="2.5" transform="rotate(-12 36 46)" />
	<rect x="30" y="14" width="44" height="60" rx="6" fill="#f1ead9" stroke="#0b1311" stroke-width="2.5" transform="rotate(8 52 44)" />
	<g transform="rotate(-14 52 44)">
		<rect x="34" y="38" width="36" height="13" rx="2" fill="#e23d3d" />
		<text x="52" y="48" text-anchor="middle" font-family="Inter, sans-serif" font-weight="800" font-size="8" letter-spacing="1" fill="#fff">EMBARGO</text>
	</g>
</svg>
