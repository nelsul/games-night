<script lang="ts">
	// Who could wear this, a row for each hero, and what would change for them.
	import Retrato from '../art/Retrato.svelte';
	import { fotoTraje } from '../figuras/quem';
	import { compare, heroName, item, natural, verdict } from '../dados';
	import type { Hero } from '../types';

	let { id, heroes, off, onwear }: { id: string; heroes: Hero[]; off: (h: Hero) => boolean; onwear: (h: Hero, index: number) => void } = $props();
	const trinket = $derived(item(id).kind === 'acessorio');
	/** Where it could go: with a place empty, there; with none, one button for each. */
	const placesOf = (h: Hero) => (!trinket ? [0] : h.trinkets[0] && h.trinkets[1] ? [0, 1] : [h.trinkets[0] ? 1 : 0]);
	const text = (h: Hero, i: number) => compare(h, id, i) || (trinket ? 'tem um lugar vazio' : '');
	// Whoever it comes naturally to is asked first.
	const list = $derived(heroes.toSorted((a, b) => Number(natural(b.id, id)) - Number(natural(a.id, id))));
</script>

<div class="vestir">
	{#each list as h (h.id)}
		{@const places = placesOf(h)}
		<div class="row">
			{#if item(id).kind === 'traje'}<img src={fotoTraje(h.id, { uid: 0, item: id, dur: 1, max: 1 })} alt="" width="54" height="54" />{:else}<Retrato id={h.id} size={32} />{/if}
			{#each places as i (i)}
				<button class="nv-btn small" disabled={off(h)} onclick={() => onwear(h, i)} aria-label="Equipar em {heroName(h.id)}: {text(h, i)}"><b>{places.length > 1 ? `${heroName(h.id)}, no lugar de ${item(h.trinkets[i]!.item).name}` : heroName(h.id)}</b><small class={verdict(h, id, i)}>{text(h, i)}</small></button>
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
	/* How it looks on them. */
	img {
		flex: none;
		object-fit: contain;
	}
	.row button {
		flex: 1;
		min-width: 0;
	}
	b {
		width: 100%;
		font-weight: 600;
	}
	.row :global(.nv-btn) {
		padding: 9px 14px 10px;
	}
	.melhor {
		color: #2f6b4b;
	}
	.pior {
		color: #9a3a2e;
	}
	small {
		font-variant-numeric: tabular-nums;
	}
</style>
