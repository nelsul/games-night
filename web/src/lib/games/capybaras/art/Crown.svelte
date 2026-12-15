<script lang="ts">
	// The winner's crown on the end screen: orange like the CRAZY tag, with the wordmark's brown outline.
	let { size = 64 }: { size?: number } = $props();
</script>

<svg viewBox="0 0 64 50" width={size} height={(size * 50) / 64} aria-hidden="true" style="display: block">
	<g stroke="#5a3418" stroke-width="3" stroke-linejoin="round">
		<path d="M10 38 L6 14 L20 25 L32 8 L44 25 L58 14 L54 38 Z" fill="#ff9f1c" />
		<rect x="9" y="36" width="46" height="10" rx="3" fill="#e07f0c" />
		<circle cx="6" cy="13" r="4" fill="#f6e7c8" />
		<circle cx="32" cy="7" r="4.5" fill="#f6e7c8" />
		<circle cx="58" cy="13" r="4" fill="#f6e7c8" />
	</g>
	<circle cx="21" cy="41" r="2.4" fill="#1d6b4f" />
	<circle cx="32" cy="41" r="2.4" fill="#f6e7c8" />
	<circle cx="43" cy="41" r="2.4" fill="#1d6b4f" />
	<path d="M15 33 L13 22 L20 27.5" fill="none" stroke="#ffc46b" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" />
</svg>
