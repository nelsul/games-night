<script lang="ts">
	// The wordmark: the original's spade and "Truco 2", white with the 2 in its orange.
	import Logo from './art/Logo.svelte';

	let { size = 60 }: { size?: number } = $props();
</script>

<span class="t2-title" style="font-size: {size * 0.62}px">
	<Logo size={size * 0.9} />
	<span>Truco <b>2</b></span>
</span>

<style>
	.t2-title {
		display: inline-flex;
		align-items: center;
		gap: 0.28em;
		font-weight: 800;
		letter-spacing: -0.01em;
		line-height: 1;
		white-space: nowrap;
		color: #fff;
	}
	b {
		color: #fe6b01;
	}
</style>
