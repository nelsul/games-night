<script lang="ts">
	// A village: its doors, what each one asks and what the company can still pay. The hero
	// who is there does the business; whoever else is in the village can be picked on top.
	import Cena from '../art/Cena.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import Item from '../art/Item.svelte';
	import { heroName, item, join, rarityName } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import CartaoItem from '../partes/CartaoItem.svelte';
	import Folha from '../partes/Folha.svelte';
	import { arrows } from '../partes/teclas';

	let { heroId }: { heroId: string } = $props();
	const jogo = useJogo();
	const v = $derived(jogo.v);
	const town = $derived(v.towns.find((t) => t.heroes.includes(heroId)));
	const here = $derived((town?.heroes ?? []).filter((id) => jogo.can(id) && !jogo.hero(id)?.done));
	const who = $derived(jogo.hero(here.includes(jogo.sel) ? jogo.sel : (here[0] ?? heroId)));
	// Who a bed for everyone is for: the heroes here of the same person, as the server counts.
	const beds = $derived(
		(town?.heroes ?? []).filter((id) => {
			const h = jogo.hero(id);
			return h && h.owner === who?.owner && h.rested !== 'inn' && !h.roll;
		})
	);
	let look = $state('');
	let door = $state<'' | 'mercado' | 'vender'>('');

	$effect(() => {
		if (!town || !here.length) jogo.close();
	});
	const does = (what: string, more: Record<string, unknown> = {}) => jogo.act({ type: 'town', hero: who?.id, do: what, ...more });
	const weapon = $derived(who ? item(who.weapon) : null);
	const forged = $derived(!!who?.weapon.endsWith('+'));
	const short = (n: number) => v.purse < n;
</script>

{#snippet door_(glyph: string, title: string, text: string, price: number | null, go: () => void, off = '')}
	<button class="nv-row" disabled={jogo.locked || !!off || (price !== null && short(price))} onclick={go}>
		<Glifo nome={glyph} size={26} />
		<span class="grow"><b>{title}</b><small>{off || text}</small></span>
		{#if price !== null}<span class="price" class:short={short(price)}><Glifo nome="ouro" size={15} />{price || 'grátis'}</span>{/if}
	</button>
{/snippet}

{#if town && who}
	{#snippet picture()}<Cena id={town.def} />{/snippet}
	<Folha title={door ? `Mercado de ${town.name}` : town.name} onclose={jogo.close} wide art={door ? undefined : picture}>
		<div class="folk">
			{#if door}<p class="nv-muted">A comitiva tem</p>{:else}<p><b>{town.folk}:</b> {town.line}</p>{/if}
			<span class="price big"><Glifo nome="ouro" size={18} />{v.purse}</span>
		</div>
		{#if here.length > 1 && !door}
			<div class="who" role="radiogroup" aria-label="Quem está falando" use:arrows>
				{#each here as id (id)}<button role="radio" aria-checked={who.id === id} class:on={who.id === id} onclick={() => (jogo.sel = id)}><Retrato {id} size={30} />{heroName(id)}</button>{/each}
			</div>
		{/if}
		{#if town.quim}<p class="nv-muted">Quim conhece todo mundo aqui: 20% mais barato, e uma oferta a mais.</p>{/if}

		{#if !door}
			{#if town.relic}
				{@render door_('relicario', item(town.relic).name, 'Alguém guardou isto para vocês.', null, () => does('relic'))}
			{/if}
			{@render door_('cama', `Estalagem: ${heroName(who.id)} dorme`, `Cura ${town.half ? 'metade da vida (é a Fome de Inverno)' : 'tudo'}, tira os estados e devolve as Brasas. Encerra o dia.`, town.inn, () => does('inn', { day: v.day }), who.rested === 'inn' ? 'Já tem cama.' : '')}
			{#if beds.length > 1}
				{@render door_('cama', `Estalagem: ${join(beds.map(heroName))} dormem`, 'Uma cama para cada um. Encerra o dia deles.', town.inn * beds.length, () => does('inn', { all: true, day: v.day }))}
			{/if}
			{@render door_('tigela', 'Sopa', `Cura ${town.broth} de ${heroName(who.id)} (${who.hp} de ${who.max}).`, town.soup, () => does('soup'), who.hp >= who.max ? `${heroName(who.id)} está sem fome.` : '')}
			<button class="nv-row" onclick={() => (door = 'mercado')}>
				<Glifo nome="mercado" size={26} /><span class="grow"><b>Mercado</b><small>{town.offers.filter((o) => !o.sold).length} coisas à venda</small></span><span class="go">Ver</span>
			</button>
			{#if town.candle !== undefined || town.bless !== undefined}
				{@render door_('vela', 'Capela: uma Vela', `A comitiva tem ${v.candles} de ${v.max_candles}.`, town.candle ?? null, () => does('candle'), town.candle === undefined ? 'Não há mais Velas aqui.' : v.candles >= v.max_candles ? 'Vocês já levam todas que podem.' : '')}
				{@render door_('capela', 'Capela: bênção', `Tira os estados ruins de ${heroName(who.id)}.`, town.bless ?? null, () => does('bless'), who.status.length ? '' : `${heroName(who.id)} não precisa.`)}
			{/if}
			{#if town.forge !== undefined}
				{@render door_('forja', `Forja: ${weapon?.name}`, 'Mais 2 de dano (ou de cura) em cada ataque, de uma vez por todas.', town.free ? 0 : town.forge, () => does('forge'), forged ? 'Essa arma já passou pela forja.' : '')}
			{/if}
			{#if town.quest}
				<button class="nv-row" disabled={jogo.locked} onclick={() => does('quest')}>
					<Glifo nome="quadro" size={26} /><span class="grow"><b>{town.quest.name}</b><small>{town.quest.text} Em troca: {town.quest.reward}</small></span><span class="go">Aceitar</span>
				</button>
			{/if}
		{:else}
			<div class="tabs" role="tablist" use:arrows>
				{#each [['mercado', 'Comprar'], ['vender', 'Vender']] as const as [d, name] (d)}<button role="tab" aria-selected={door === d} class:on={door === d} onclick={() => (door = d)}>{name}</button>{/each}
			</div>
		{/if}
		{#if door === 'mercado'}
			{#each town.offers as o, i (o.item + i)}
				<div class="offer" class:sold={o.sold}>
					<button class="nv-row" onclick={() => (look = look === o.item ? '' : o.item)} aria-expanded={look === o.item}>
						<Item id={o.item} size={26} />
						<span class="grow"><b>{item(o.item).name}</b><small>{o.sold ? 'Vendido' : rarityName[item(o.item).rarity]}</small></span>
						<span class="price" class:short={short(o.price)}><Glifo nome="ouro" size={15} />{o.price}</span>
					</button>
					{#if look === o.item && !o.sold}
						<div class="nv-card" {@attach (n) => n.scrollIntoView({ block: 'nearest' })}>
							<CartaoItem id={o.item} slim />
							<button class="nv-btn main" disabled={jogo.locked || short(o.price) || v.bag.length >= v.bag_size} onclick={() => does('buy', { item: o.item })}>{v.bag.length >= v.bag_size ? 'O alforje está cheio' : short(o.price) ? 'Falta ouro' : `Comprar por ${o.price}`}</button>
						</div>
					{/if}
				</div>
			{/each}
		{:else if door === 'vender'}
			{#each v.bag as id, i (id + i)}
				{#if town.sell[id]}
					<div class="nv-row">
						<Item id={id} size={26} /><span class="grow"><b>{item(id).name}</b><small>{rarityName[item(id).rarity]}</small></span>
						<button class="nv-btn small" disabled={jogo.locked} onclick={() => does('sell', { item: id })}>Vender por {town.sell[id]}</button>
					</div>
				{/if}
			{/each}
			{#if !v.bag.some((id) => town.sell[id])}<p class="nv-muted">Nada no alforje interessa a eles.</p>{/if}
		{/if}
		{#snippet foot()}
			{#if door}<button class="nv-btn" onclick={() => (door = '')}>Voltar à praça</button>
			{:else}<button class="nv-btn main" onclick={jogo.close}>Voltar à estrada</button>{/if}
		{/snippet}
	</Folha>
{/if}

<style>
	p {
		margin: 0;
		font-size: 14.5px;
		line-height: 1.4;
	}
	.folk {
		display: flex;
		gap: 12px;
		align-items: flex-start;
		justify-content: space-between;
	}
	.price {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		flex: none;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	.price.big {
		font-size: 17px;
	}
	.price.short {
		color: #8a3d35;
	}
	.go {
		font-weight: 700;
		color: var(--nv-ember);
	}
	.who,
	.tabs {
		display: flex;
		gap: 8px;
	}
	.who button,
	.tabs button {
		flex: 1;
		min-width: 0;
		min-height: 44px;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		border: 1px solid var(--nv-line);
		border-radius: 12px;
		background: #fffaf0;
		font-weight: 600;
		font-size: 14px;
	}
	.who .on,
	.tabs .on {
		border-color: var(--nv-ember);
		box-shadow: 0 0 0 1px var(--nv-ember);
	}
	@media (max-width: 359px) {
		.who button {
			gap: 4px;
			padding: 0 4px;
			font-size: 13px;
		}
	}
	.offer.sold {
		opacity: 0.55;
	}
</style>
