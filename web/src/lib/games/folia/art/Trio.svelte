<script lang="ts">
	// The rival bloco's sound truck: walls of speakers on wheels.
	let { size = 64 }: { size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
	<ellipse cx="32" cy="58" rx="27" ry="3" fill="#000" opacity="0.3" />
	<rect x="5" y="38" width="54" height="13" rx="2" fill="#5a2cb8" />
	<rect x="4" y="35" width="56" height="4" rx="1" fill="#f03a9a" />
	<rect x="6" y="11" width="17" height="25" rx="1.500" fill="#17122b" />
	<rect x="41" y="11" width="17" height="25" rx="1.500" fill="#17122b" />
	{#each [14.500, 49.500] as x (x)}
		<circle cx={x} cy="18" r="5" fill="#f03a9a" />
		<circle cx={x} cy="18" r="2" fill="#17122b" />
		<circle cx={x} cy="30" r="4" fill="#f03a9a" />
		<circle cx={x} cy="30" r="1.600" fill="#17122b" />
	{/each}
	<path d="M25 36V16h14v20" fill="none" stroke="#f03a9a" stroke-width="2.500" />
	<rect x="24" y="12" width="16" height="6" rx="1" fill="#ffc81e" />
	<circle cx="15" cy="53" r="5" fill="#17122b" />
	<circle cx="32" cy="53" r="5" fill="#17122b" />
	<circle cx="49" cy="53" r="5" fill="#17122b" />
	<circle cx="15" cy="53" r="1.800" fill="#e6e0d4" />
	<circle cx="32" cy="53" r="1.800" fill="#e6e0d4" />
	<circle cx="49" cy="53" r="1.800" fill="#e6e0d4" />
</svg>
