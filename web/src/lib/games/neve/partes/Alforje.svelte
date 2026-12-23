<script lang="ts">
	// The shared bag: 16 places. An item opens with what can be done with it now.
	import Item from '../art/Item.svelte';
	import { heroName, item } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import CartaoItem from './CartaoItem.svelte';
	import Vestir from './Vestir.svelte';

	const jogo = useJogo();
	const v = $derived(jogo.v);
	let at = $state(-1);
	const open = $derived(at >= 0 ? (v.bag[at] ?? '') : '');
	const it = $derived(open ? item(open) : null);
	const relic = $derived(it?.rarity === 'reliquia' || it?.kind === 'carga');
	const road = $derived(v.phase === 'estrada');
	const actor = $derived(jogo.current);
	const wearable = $derived(it && ['arma', 'traje', 'acessorio'].includes(it.kind));
	let sure = $state(false);

	// Somebody else may take or drop things meanwhile: what is open stays open while it is
	// still in the bag, wherever it went.
	let was = '';
	let had = 0;
	$effect(() => {
		const n = v.bag.filter((id) => id === was).length;
		if (was && open !== was) at = n && n >= had ? v.bag.indexOf(was) : -1;
		was = at >= 0 ? (v.bag[at] ?? '') : '';
		had = v.bag.filter((id) => id === was).length;
	});
	function pick(i: number) {
		was = '';
		at = at === i ? -1 : i;
		sure = false;
	}
	const use = (ally?: string) => jogo.act({ type: 'use', hero: actor?.id, item: open, ally });
	const wear = (hero: string, index: number) => jogo.act({ type: 'equip', hero, item: open, index });
	async function drop() {
		if (!sure) {
			sure = true;
			return;
		}
		await jogo.act({ type: 'drop', hero: actor?.id, item: open });
	}
</script>

<p class="nv-muted">{v.bag.length > v.bag_size ? `${v.bag.length} coisas onde cabem ${v.bag_size}: sem comprar nem guardar mais até sobrar lugar.` : `${v.bag.length} de ${v.bag_size} lugares.`}{road ? '' : ' Fora da estrada, só dá para olhar.'}</p>
<div class="grid">
	{#each Array(Math.max(v.bag_size, v.bag.length)) as _, i (i)}
		{@const id = v.bag[i]}
		{#if id}
			<button class="cell {item(id).rarity}" class:on={at === i} onclick={() => pick(i)} aria-label={item(id).name}><Item id={id} size={30} /></button>
		{:else}<span class="cell empty" aria-hidden="true"></span>{/if}
	{/each}
</div>
{#if open && it}
	<div class="nv-card" {@attach (n) => n.scrollIntoView({ block: 'nearest' })}>
		<CartaoItem id={open} />
		{#if road && actor}
			{#if wearable}
				<Vestir id={open} heroes={jogo.controlled} off={(h) => jogo.locked || !!h.roll} onwear={(h, i) => wear(h.id, i)} />
			{:else if it.kind === 'consumivel' && it.where !== 'combate'}
				<div class="acts">
					{#if it.aim === 'aliado'}
						{#each v.heroes as h (h.id)}
							{@const full = !!it.heals && h.hp >= h.max}
							<button class="nv-btn small" disabled={jogo.locked || !!actor.roll || full} onclick={() => use(h.id)}>Em {heroName(h.id)}<small>{full ? 'está com a vida cheia' : `${h.hp}/${h.max} de vida · ${h.brasa}/${h.max_brasa} Brasas`}</small></button>
						{/each}
					{:else}
						<button class="nv-btn small" disabled={jogo.locked || !!actor.roll} onclick={() => use()}>Usar<small>onde {heroName(actor.id)} está</small></button>
					{/if}
				</div>
			{/if}
			{#if !relic}<button class="nv-link" disabled={jogo.locked} onclick={drop}>{sure ? 'Largar mesmo? Não dá para pegar de volta.' : 'Largar'}</button>{/if}
		{/if}
	</div>
{/if}

<style>
	p {
		margin: 0;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(56px, 1fr));
		gap: 8px;
	}
	.cell {
		aspect-ratio: 1;
		display: grid;
		place-items: center;
		border-radius: 7px;
		border: 2px solid #a8813f;
		background: radial-gradient(circle at 50% 35%, #fffaf0, #e2d0a8);
		box-shadow: inset 0 0 0 1.5px rgba(43, 31, 26, 0.55), 0 2px 0 rgba(120, 88, 44, 0.5);
		padding: 0;
	}
	.cell.empty {
		border: 2px solid #c6ad7d;
		background: rgba(92, 66, 40, 0.16);
		box-shadow: inset 0 3px 6px rgba(72, 48, 26, 0.35);
	}
	.cell.bom {
		border: 3px solid #6f8f6a;
	}
	.cell.raro {
		border: 3px solid #4d7fb0;
		background: radial-gradient(circle at 50% 35%, #fff, #bcd3e6);
	}
	.cell.reliquia {
		border: 3px solid #d9942a;
		background: radial-gradient(circle at 50% 35%, #fff6d8, #f0c566);
	}
	.cell.on {
		box-shadow: 0 0 0 3px var(--nv-ember);
	}
	.acts {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(130px, 1fr));
		gap: 8px;
	}
</style>
