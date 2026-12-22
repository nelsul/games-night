<script lang="ts">
	// Who could wear this, a row for each hero, and what would change for them.
	import Retrato from '../art/Retrato.svelte';
	import { compare, heroName, item } from '../dados';
	import type { Hero } from '../types';

	let { id, heroes, off, onwear }: { id: string; heroes: Hero[]; off: (h: Hero) => boolean; onwear: (h: Hero, index: number) => void } = $props();
	const places = $derived(item(id).kind === 'acessorio' ? [0, 1] : [0]);
</script>

<div class="vestir">
	{#each heroes as h (h.id)}
		<div class="row">
			<Retrato id={h.id} size={32} />
			{#each places as i (i)}
				<button class="nv-btn small" disabled={off(h)} onclick={() => onwear(h, i)} aria-label="Equipar em {heroName(h.id)}: {compare(h, id, i)}"><b>{places.length > 1 ? (i ? '2º lugar' : '1º lugar') : heroName(h.id)}</b><small>{compare(h, id, i)}</small></button>
			{/each}
		</div>
	{/each}
</div>

<style>
	.vestir {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.row {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.row button {
		flex: 1;
		min-width: 0;
	}
	b {
		width: 100%;
		font-weight: 600;
	}
	small {
		font-variant-numeric: tabular-nums;
	}
</style>
