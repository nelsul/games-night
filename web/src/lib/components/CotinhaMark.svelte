<script lang="ts">
	// Cotinha's logo, as on cotinha.nelsul.com: a lime ring and the coin rolling off it, on its
	// dark tile.
	let { size = 32 }: { size?: number } = $props();
</script>

<svg viewBox="0 0 64 64" width={size} height={size} aria-hidden="true">
	<rect width="64" height="64" rx="16" fill="#0B0F0D" />
	<circle cx="32" cy="32" r="18" fill="none" stroke="#C6F432" stroke-width="7" />
	<circle cx="45" cy="45" r="5" fill="#C6F432" />
</svg>
