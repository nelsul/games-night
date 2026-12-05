<script lang="ts">
	// The seals of a card as small labels you can read at any size: keywords and when the
	// effect happens. Used under the cards on the table, where the card itself is too small.
	import { sealColor, sealNames } from './types';

	let { ids, max = 3 }: { ids: string[]; max?: number } = $props();
	// the most useful first: what forces a fight, then when the effect happens
	const order = ['escudo', 'rapido', 'impacto', 'entrada', 'fim', 'inicio', 'suspiro', 'dado', 'passiva'];
	const shown = $derived(order.filter((s) => (ids ?? []).includes(s)).slice(0, max));
</script>

{#if shown.length}
	<span class="seals">
		{#each shown as s (s)}<i style="--k:{sealColor[s] ?? '#fff'}">{sealNames[s] ?? s}</i>{/each}
	</span>
{/if}

<style>
	.seals {
		display: flex;
		flex-wrap: nowrap;
		justify-content: center;
		gap: 2px;
		pointer-events: none;
	}
	i {
		font-style: normal;
		font-size: 9.5px;
		font-weight: 800;
		line-height: 1;
		padding: 2px 5px;
		border-radius: 999px;
		white-space: nowrap;
		color: #0b0e1c;
		background: var(--k);
		box-shadow: 0 1px 3px #000a;
	}
</style>
