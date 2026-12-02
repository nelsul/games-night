<script lang="ts">
	// A sheet's main button, kept in reach at the bottom of the sheet while the rest
	// scrolls (short phones). It covers the sheet's bottom padding with its own, so
	// nothing that scrolls under it shows below or through it.
	import type { Snippet } from 'svelte';

	let { children }: { children: Snippet } = $props();
</script>

<div class="foot">{@render children()}</div>

<style>
	.foot {
		position: sticky;
		bottom: calc(-18px - var(--safe-bottom));
		z-index: 1;
		display: flex;
		flex-direction: column;
		gap: 8px;
		margin: 0 -16px;
		padding: 8px 16px calc(18px + var(--safe-bottom));
		background: linear-gradient(180deg, rgba(16, 26, 23, 0), #101a17 8px);
	}
	/* Last in the sheet: the sheet's own bottom padding would come on top of this one. */
	.foot:last-child {
		margin-bottom: calc(-18px - var(--safe-bottom));
	}
</style>
