<script lang="ts">
	// The straw basket with the kites nobody has drawn yet, folded: fewer stick out as it empties.
	let { left, full = 60 }: { left: number; full?: number } = $props();
	const out = $derived(left === 0 ? 0 : left < full * 0.2 ? 1 : left < full * 0.55 ? 2 : 3);
	const id = $props.id();
</script>

<svg viewBox="0 0 76 66" class="basket" aria-hidden="true">
	<defs>
		<pattern id="w{id}" width="12" height="8" patternUnits="userSpaceOnUse">
			<rect width="12" height="8" fill="#c98a45" />
			<path d="M0 2h6M6 6h6" stroke="#e7b36f" stroke-width="3.2" />
			<path d="M6 2h6M0 6h6" stroke="#a86a2c" stroke-width="3.2" />
		</pattern>
	</defs>
	<g stroke="#7d5a38" stroke-width="1.6" stroke-linejoin="round">
		{#if out > 1}<path d="M18 6 32 20 22 42 8 26Z" fill="#f6e7d0" /><path d="M18 6 22 42M8 26 32 20" stroke-opacity=".5" />{/if}
		{#if out > 2}<path d="M58 8 70 26 56 44 44 22Z" fill="#ecd6b6" /><path d="M58 8 56 44M44 22 70 26" stroke-opacity=".5" />{/if}
		{#if out > 0}<path d="M38 2 53 18 38 44 23 18Z" fill="#fff3e0" /><path d="M38 2V44M23 18H53" stroke-opacity=".5" />{/if}
	</g>
	<path d="M6 30H70L63 60Q62 64 58 64H18Q14 64 13 60Z" fill="url(#w{id})" stroke="#6d4118" stroke-width="2" stroke-linejoin="round" />
	<path d="M6 30H70L63 60Q62 64 58 64H48L54 30Z" fill="#5a2f0e" opacity=".22" />
	<rect x="2.5" y="25" width="71" height="9" rx="4.5" fill="#dca25c" stroke="#6d4118" stroke-width="2" />
	<path d="M10 26.5l5 6M22 26.5l5 6M34 26.5l5 6M46 26.5l5 6M58 26.5l5 6" stroke="#8a5420" stroke-width="2" stroke-linecap="round" />
</svg>

<style>
	.basket {
		display: block;
		width: 100%;
		height: auto;
		overflow: visible;
	}
</style>
