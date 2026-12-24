<script lang="ts">
	// The shared bag: 16 places. An item opens with what can be done with it now.
	import Item from '../art/Item.svelte';
	import { broken, heroName, item, unique } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import type { Thing } from '../types';
	import CartaoItem from './CartaoItem.svelte';
	import Desgaste from './Desgaste.svelte';
	import Vestir from './Vestir.svelte';

	const jogo = useJogo();
	const v = $derived(jogo.v);
	// By the very thing: somebody else may take or drop others meanwhile.
	let uid = $state(0);
	const open = $derived<Thing | undefined>(v.bag.find((t) => t.uid === uid) ?? v.bag.find((t) => !!kind && t.item === kind));
	/** Of a pile, any of them will do once the one that was picked is used. */
	let kind = $state('');
	const it = $derived(open ? item(open.item) : null);
	/** Things to wear first, the best on top; then what is used, what smiths want, and errands. */
	const order = ['arma', 'escudo', 'traje', 'acessorio', 'consumivel', 'material', 'carga'];
	const ranks = ['lendaria', 'reliquia', 'raro', 'bom', 'comum', 'inicial'];
	const piles = (t: Thing) => ['consumivel', 'material'].includes(item(t.item).kind);
	const count = (t: Thing) => (piles(t) ? v.bag.filter((o) => o.item === t.item).length : 1);
	/** One of each pile: what is used and what beasts leave take one place for each kind. */
	const bag = $derived(
		v.bag.filter((t, i) => !piles(t) || v.bag.findIndex((o) => o.item === t.item) === i).toSorted((a, b) => {
			const [x, y] = [item(a.item), item(b.item)];
			return order.indexOf(x.kind) - order.indexOf(y.kind) || ranks.indexOf(x.rarity) - ranks.indexOf(y.rarity) || x.name.localeCompare(y.name) || b.dur - a.dur;
		})
	);
	const relic = $derived((!!open && unique(open.item)) || it?.kind === 'carga');
	const road = $derived(v.phase === 'estrada');
	const actor = $derived(jogo.current);
	const wearable = $derived(it && ['arma', 'escudo', 'traje', 'acessorio'].includes(it.kind));
	let sure = $state(false);

	function pick(t: Thing) {
		uid = open?.uid === t.uid ? 0 : t.uid;
		kind = uid && piles(t) ? t.item : '';
		sure = false;
	}
	const use = (ally?: string) => jogo.act({ type: 'use', hero: actor?.id, item: open!.item, ally });
	async function wear(hero: string, index: number) {
		const what = open!;
		if (await jogo.act({ type: 'equip', hero, uid: what.uid, index })) jogo.toast(`${heroName(hero)} agora usa: ${item(what.item).name}.`, 'bom');
	}
	async function drop() {
		if (!sure) {
			sure = true;
			return;
		}
		await jogo.act({ type: 'drop', hero: actor?.id, uid: open!.uid });
	}
</script>

<p class="nv-muted">{v.bag_used > v.bag_size ? `${v.bag_used} lugares tomados onde cabem ${v.bag_size}: sem comprar nem guardar mais até sobrar lugar.` : `${v.bag_used} de ${v.bag_size} lugares.`}{road ? '' : ' Fora da estrada, só dá para olhar.'}</p>
<div class="grid">
	{#each bag as t (t.uid)}
		<button class="cell {item(t.item).rarity}" class:on={open?.uid === t.uid || (!!open && piles(t) && open.item === t.item)} class:gone={broken(t)} onclick={() => pick(t)} aria-label="{item(t.item).name}{broken(t) ? ', quebrado' : ''}"><Item id={t.item} size={30} />{#if t.max}<span class="wear"><Desgaste thing={t} /></span>{/if}{#if count(t) > 1}<i>{count(t)}</i>{/if}</button>
	{/each}
	{#each Array(Math.max(0, v.bag_size - v.bag_used)) as _, i (i)}<span class="cell empty" aria-hidden="true"></span>{/each}
</div>
{#if open && it}
	<div class="nv-card" {@attach (n) => n.scrollIntoView({ block: 'nearest' })}>
		<CartaoItem id={open.item} thing={open} />
		{#if road && actor}
			{#if wearable}
				<Vestir id={open.item} heroes={jogo.controlled} off={(h) => jogo.locked || !!h.roll} onwear={(h, i) => wear(h.id, i)} />
			{:else if open.item === 'kit_de_reparo'}
				<p class="nv-muted">Serve no turno de cada herói: é uma das ações, no botão da fogueira.</p>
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
	.cell {
		position: relative;
	}
	.cell i {
		position: absolute;
		right: -5px;
		bottom: -5px;
		min-width: 21px;
		padding: 0 4px;
		border-radius: 11px;
		background: #2b1f1a;
		box-shadow: 0 0 0 1.5px #b98a42;
		color: #f6e9cd;
		font: 800 13px/20px var(--sans);
	}
	.cell.gone :global(img) {
		filter: grayscale(1) opacity(0.6);
	}
	.wear {
		position: absolute;
		inset: auto 5px 3px;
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
	.cell.lendaria {
		border: 3px solid #8b3fb0;
		background: radial-gradient(circle at 50% 35%, #fff0c9, #e3b34f 55%, #b98ad0);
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
