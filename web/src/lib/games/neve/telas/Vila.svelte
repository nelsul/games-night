<script lang="ts">
	// A village: its doors, what each one asks and what the company can still pay. The hero
	// who is there does the business; whoever else is in the village can be picked on top.
	import Cena from '../art/Cena.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import Item from '../art/Item.svelte';
	import { compare, heroName, item, join, rarityName, stepsLeft } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import Tempo from '../mapa/Tempo.svelte';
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
	let door = $state<'' | 'mercado' | 'vender' | 'cama'>('');
	const resting = $derived(beds.map((id) => jogo.hero(id)!));
	const cure = $derived(`Cura ${town?.half ? 'metade da vida (é a Fome de Inverno)' : 'toda a vida'}, tira os estados e devolve as Brasas.`);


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
	{#snippet picture()}<Cena id={town.def} winter={v.season === 'neve'} />{#if v.season === 'neve'}<Tempo season="neve" />{/if}{/snippet}
	<Folha title={door === 'cama' ? 'Estalagem' : door ? `Mercado de ${town.name}` : town.name} onclose={jogo.close} wide art={door ? undefined : picture}>
		<div class="folk">
			{#if door}<p class="nv-muted">A comitiva tem</p>{:else}<p><b>{town.folk}:</b> {town.line}</p>{/if}
			<span class="price big"><Glifo nome="ouro" size={18} />{v.purse}</span>
		</div>
		{#if here.length > 1 && (!door || door === 'cama')}
			<div class="who" role="radiogroup" aria-label="Quem está falando" use:arrows>
				{#each here as id (id)}<button role="radio" aria-checked={who.id === id} class:on={who.id === id} onclick={() => (jogo.sel = id)}><Retrato {id} size={30} />{heroName(id)}</button>{/each}
			</div>
		{/if}
		{#if town.quim && door !== 'cama'}<p class="nv-muted">Quim conhece todo mundo aqui: 20% mais barato, e uma oferta a mais.</p>{/if}

		{#if !door}
			{#if town.relic}
				{@render door_('relicario', item(town.relic).name, 'Alguém guardou isto para vocês.', null, () => does('relic'))}
			{/if}
			<button class="nv-row" disabled={!beds.length} onclick={() => (door = 'cama')}>
				<Glifo nome="cama" size={26} /><span class="grow"><b>Estalagem</b><small>{beds.length ? cure : 'Todos já têm cama.'}</small></span>
				<span class="price" class:short={short(town.inn)}><Glifo nome="ouro" size={15} />{town.inn || 'grátis'}</span>
			</button>
			<button class="nv-row" onclick={() => (door = 'mercado')}>
				<Glifo nome="mercado" size={26} /><span class="grow"><b>Mercado</b><small>{town.offers.filter((o) => !o.sold).length} coisas à venda</small></span><span class="go">Ver</span>
			</button>
			{@render door_('tigela', 'Sopa', `Cura ${town.broth} de ${heroName(who.id)} (${who.hp} de ${who.max}).`, town.soup, () => does('soup'), who.hp >= who.max ? `${heroName(who.id)} está sem fome.` : '')}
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
		{:else if door === 'cama'}
			<p>{cure} Quem dorme aqui encerra o dia e não sai mais até amanhã, nem para ajudar numa luta. A cama paga não tem volta.</p>
			{#if v.day >= v.close}<p class="warn">O passo fecha hoje: quando todos dormirem, a jornada acaba.</p>{/if}
			{#if resting.some((h) => h.steps > 0)}<p class="warn">{stepsLeft(resting)}. Passo que sobra não fica para amanhã.</p>{/if}
			{#if beds.length > 1}<button class="nv-btn main" disabled={jogo.locked || short(town.inn * beds.length)} onclick={async () => (await does('inn', { all: true, day: v.day })) && (door = '')}>{join(beds.map(heroName))} dormem ({town.inn * beds.length ? `${town.inn * beds.length} de ouro` : 'grátis'})</button>{/if}
			<button class="nv-btn" class:main={beds.length < 2} disabled={jogo.locked || who.rested === 'inn' || short(town.inn)} onclick={async () => (await does('inn', { day: v.day })) && (door = '')}>{who.rested === 'inn' ? `${heroName(who.id)} já tem cama` : `Só ${heroName(who.id)} dorme (${town.inn ? `${town.inn} de ouro` : 'grátis'})`}</button>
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
							{#if ['arma', 'traje', 'acessorio'].includes(item(o.item).kind)}<ul class="swap">{#each jogo.controlled as h (h.id)}<li><Retrato id={h.id} size={24} /><span><b>{heroName(h.id)}:</b> {compare(h, o.item)}</span></li>{/each}</ul>{/if}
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
		font-size: 16.5px;
		line-height: 1.3;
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
		border: 1.5px solid #b99a63;
		border-radius: 7px;
		background: var(--nv-face);
		font-weight: 700;
		font-size: 16.5px;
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
		filter: grayscale(1);
	}
	.warn {
		padding: 8px 12px;
		border-left: 3px solid #8a3d35;
		background: #f7e1d8;
	}
	.swap {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 13.5px;
	}
	.swap li {
		display: flex;
		align-items: center;
		gap: 8px;
	}
</style>
