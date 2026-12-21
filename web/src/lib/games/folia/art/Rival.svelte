<script lang="ts">
	// One of the rival bloco: purple, with a top hat.
	let { size = 64 }: { size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
	<ellipse cx="32" cy="58" rx="15" ry="3.500" fill="#000" opacity="0.3" />
	<path d="M19 56c-3-12 2-24 13-24s16 12 13 24z" fill="#7a3fe0" />
	<circle cx="15" cy="35" r="4" fill="#a56a43" />
	<circle cx="49" cy="35" r="4" fill="#a56a43" />
	<circle cx="32" cy="28" r="10" fill="#a56a43" />
	<rect x="21" y="18" width="22" height="3.500" rx="1.500" fill="#1a1433" />
	<rect x="25" y="6" width="14" height="13" rx="1.500" fill="#1a1433" />
	<rect x="25" y="14" width="14" height="3" fill="#f03a9a" />
	<circle cx="28.500" cy="28" r="1.300" fill="#1a0f08" />
	<circle cx="35.500" cy="28" r="1.300" fill="#1a0f08" />
	<path d="M28 33c2.500-1.500 5.500-1.500 8 0" fill="none" stroke="#1a0f08" stroke-width="1.500" stroke-linecap="round" />
</svg>
