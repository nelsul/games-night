<script lang="ts">
	// One of yours: gold, with a paper party hat.
	let { size = 64 }: { size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
	<ellipse cx="32" cy="58" rx="15" ry="3.500" fill="#000" opacity="0.3" />
	<path d="M19 56c-3-12 2-24 13-24s16 12 13 24z" fill="#ffc52e" />
	<circle cx="15" cy="35" r="4" fill="#d9a070" />
	<circle cx="49" cy="35" r="4" fill="#d9a070" />
	<circle cx="32" cy="27" r="10" fill="#d9a070" />
	<path d="M24 20L32 3l8 17z" fill="#22c4e8" />
	<circle cx="32" cy="4" r="2.500" fill="#ff4f66" />
	<circle cx="28.500" cy="27" r="1.300" fill="#2a1a10" />
	<circle cx="35.500" cy="27" r="1.300" fill="#2a1a10" />
	<path d="M28 31c2.500 2.500 5.500 2.500 8 0" fill="none" stroke="#2a1a10" stroke-width="1.500" stroke-linecap="round" />
</svg>
