<script lang="ts">
	// A chip: the technology institutes.
	let { size = 88 }: { size?: number } = $props();
</script>

<svg viewBox="0 0 88 88" width={size} height={size} aria-hidden="true">
	<circle cx="44" cy="44" r="36" fill="#39d0b8" stroke="#0b1311" stroke-width="2.5" />
	<g fill="none" stroke="#0b1311" stroke-width="3" stroke-linecap="round">
		<rect x="30" y="30" width="28" height="28" rx="3" fill="#0f3d36" />
		<path d="M36 22v8M44 22v8M52 22v8M36 58v8M44 58v8M52 58v8M22 36h8M22 44h8M22 52h8M58 36h8M58 44h8M58 52h8" />
	</g>
	<path d="M38 44h12" stroke="#39d0b8" stroke-width="3" stroke-linecap="round" />
</svg>
