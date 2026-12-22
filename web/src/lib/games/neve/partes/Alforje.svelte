<script lang="ts">
	// The shared bag: 16 places. An item opens with what can be done with it now.
	import Glifo from '../art/Glifo.svelte';
	import { glyphOf, heroName, item } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import CartaoItem from './CartaoItem.svelte';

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
			<button class="cell {item(id).rarity}" class:on={at === i} onclick={() => pick(i)} aria-label={item(id).name}><Glifo nome={glyphOf(id)} size={30} /></button>
		{:else}<span class="cell empty" aria-hidden="true"></span>{/if}
	{/each}
</div>
{#if open && it}
	<div class="nv-card" {@attach (n) => n.scrollIntoView({ block: 'nearest' })}>
		<CartaoItem id={open} />
		{#if road && actor}
			{#if wearable}
				<div class="acts">
					{#each jogo.controlled as h (h.id)}
						{#if it.kind === 'acessorio'}
							{#each [0, 1] as i (i)}
								<button class="nv-btn small" disabled={jogo.locked || !!h.roll} onclick={() => wear(h.id, i)}>{heroName(h.id)}<small>{h.trinkets[i] ? `troca ${item(h.trinkets[i]).name}` : 'lugar vazio'}</small></button>
							{/each}
						{:else}
							{@const old = it.kind === 'arma' ? h.weapon : h.outfit}
							<button class="nv-btn small" disabled={jogo.locked || !!h.roll} onclick={() => wear(h.id, 0)}>{heroName(h.id)}<small>{old ? `troca ${item(old).name}` : 'lugar vazio'}</small></button>
						{/if}
					{/each}
				</div>
			{:else if it.kind === 'consumivel' && it.where !== 'combate'}
				<div class="acts">
					{#if it.aim === 'aliado'}
						{#each v.heroes as h (h.id)}
							<button class="nv-btn small" disabled={jogo.locked || !!actor.roll} onclick={() => use(h.id)}>Em {heroName(h.id)}<small>{h.hp}/{h.max} de vida · {h.brasa}/{h.max_brasa} Brasas</small></button>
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
		border-radius: 12px;
		border: 1px solid var(--nv-ink-2);
		background: #fffaf0;
		padding: 0;
	}
	.cell.empty {
		border: 1px dashed var(--nv-line);
		background: none;
	}
	.cell.bom {
		border: 3px double var(--nv-ink);
	}
	.cell.raro {
		border: 4px double #4d6f8f;
		background: #edf2f4;
	}
	.cell.reliquia {
		border: 3px solid var(--nv-bronze);
		background: #f7ecd2;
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
