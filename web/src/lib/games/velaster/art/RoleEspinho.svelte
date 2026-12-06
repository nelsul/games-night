<script lang="ts">
	// The isadora portrait as a round badge for the game page's roles.
	let { size = 56 }: { size?: number } = $props();
</script>

<img src="/games/velaster/retratos/isadora.png" alt="" width={size} height={size} style="width:{size}px;height:{size}px;object-fit:cover;object-position:60% 15%;border-radius:50%;image-rendering:pixelated;background:#2a2140" />
