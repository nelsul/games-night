<script lang="ts">
	// A two-deck recreio boat on the river.
	let { size = 88 }: { size?: number } = $props();
</script>

<svg viewBox="0 0 88 88" width={size} height={size} aria-hidden="true">
	<path d="M0 66 q11-6 22 0 t22 0 t22 0 t22 0 V88 H0z" fill="#2a1d14" />
	<g stroke="#0b1311" stroke-width="2.5" stroke-linejoin="round">
		<path d="M8 56 L80 56 L72 68 L16 68 Z" fill="#f4efe6" />
		<rect x="18" y="42" width="52" height="14" fill="#f4efe6" />
		<rect x="28" y="30" width="32" height="12" fill="#f4efe6" />
		<path d="M14 42 L74 42 L70 37 L18 37 Z M24 30 L64 30 L60 25 L28 25 Z" fill="#e23d3d" />
	</g>
	<rect x="10" y="59" width="68" height="3" fill="#3a6ff0" />
	<g fill="#2c4a5a"><rect x="22" y="46" width="7" height="5" /><rect x="33" y="46" width="7" height="5" /><rect x="44" y="46" width="7" height="5" /><rect x="55" y="46" width="7" height="5" /></g>
</svg>
