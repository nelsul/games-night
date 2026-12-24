<script lang="ts">
	// How much of a thing is left before it breaks: a thin bar that goes from bronze to red, and
	// a word once it is worth saying. Nothing at all for what doesn't wear.
	import { broken, left } from '../dados';
	import type { Thing } from '../types';

	let { thing, words = false }: { thing?: Thing | null; words?: boolean } = $props();
	const n = $derived(left(thing));
	const low = $derived(n !== null && n > 0 && n <= 0.25);
	const text = $derived(n === null ? '' : broken(thing) ? 'Quebrado' : `${thing!.dur} de ${thing!.max} usos`);
</script>

{#if n !== null}
	<span class="wear" class:low class:out={n === 0} class:words role="img" aria-label="Estado: {text}">
		<span class="track"><i style="width: {n * 100}%"></i></span>
		{#if words}<small>{text}</small>{/if}
	</span>
{/if}

<style>
	.wear {
		display: flex;
		align-items: center;
		gap: 8px;
		width: 100%;
	}
	.track {
		flex: 1;
		height: 5px;
		border-radius: 3px;
		background: rgba(60, 42, 30, 0.28);
		box-shadow: inset 0 0 0 1px rgba(43, 31, 26, 0.35);
		overflow: hidden;
	}
	.words .track {
		max-width: 120px;
	}
	i {
		display: block;
		height: 100%;
		background: #b08d57;
	}
	.low i {
		background: #c4521f;
	}
	.out .track {
		background: repeating-linear-gradient(115deg, #8a3d35 0 4px, #d9b2a6 4px 8px);
	}
	small {
		font-size: 14px;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.low small,
	.out small {
		font-weight: 700;
		color: var(--nv-bad, #8a3d35);
	}
</style>
