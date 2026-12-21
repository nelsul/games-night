<script lang="ts">
	// A giant puppet: a long dress, arms out, a wide hat.
	let { size = 64 }: { size?: number } = $props();
</script>

<svg width={size} height={size} viewBox="0 0 64 64" aria-hidden="true">
	<ellipse cx="32" cy="60" rx="17" ry="3" fill="#000" opacity="0.3" />
	<path d="M16 59c2-14 6-26 16-26s14 12 16 26z" fill="#d63aa8" />
	<path d="M22 37L6 43M42 37l16 6" stroke="#d63aa8" stroke-width="5" stroke-linecap="round" />
	<circle cx="6" cy="43" r="3.500" fill="#f2c9a0" />
	<circle cx="58" cy="43" r="3.500" fill="#f2c9a0" />
	<path d="M23 35c3-3 15-3 18 0l-3 3H26z" fill="#f4efe6" />
	<ellipse cx="32" cy="23" rx="11" ry="12" fill="#f2c9a0" />
	<ellipse cx="32" cy="12" rx="18" ry="3.500" fill="#2a2255" />
	<path d="M23 12c0-9 18-9 18 0z" fill="#2a2255" />
	<circle cx="28" cy="22" r="1.800" fill="#17122b" />
	<circle cx="36" cy="22" r="1.800" fill="#17122b" />
	<ellipse cx="32" cy="29" rx="4" ry="1.800" fill="#2a2255" />
</svg>
