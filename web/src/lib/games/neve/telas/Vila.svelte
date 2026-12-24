<script lang="ts">
	// A village: who lives there, its doors, what each one asks and what the company can still pay.
	// The hero who is there does the business; whoever else is in the village can be picked on top.
	// One the ice took has only one door: whoever stands in its streets.
	import { onDestroy } from 'svelte';
	import Cena from '../art/Cena.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import Item from '../art/Item.svelte';
	import { broken, compare, gist, heroName, item, join, left, stepsLeft } from '../dados';
	import Desgaste from '../partes/Desgaste.svelte';
	import type { Hero, Thing } from '../types';
	import { useJogo } from '../jogo.svelte';
	import Tempo from '../mapa/Tempo.svelte';
	import CartaoItem from '../partes/CartaoItem.svelte';
	import Folha from '../partes/Folha.svelte';
	import { arrows } from '../partes/teclas';

	let { heroId }: { heroId: string } = $props();
	const jogo = useJogo();
	const v = $derived(jogo.v);
	const town = $derived(v.towns.find((t) => t.heroes.includes(heroId)));
	const here = $derived((town?.heroes ?? []).filter((id) => jogo.can(id) && jogo.hero(id)?.rested !== 'inn'));
	const who = $derived(jogo.hero(here.includes(jogo.sel) ? jogo.sel : here.includes(heroId) ? heroId : (here[0] ?? heroId)));
	// Who a bed for everyone is for: the heroes here of the same person, as the server counts.
	const beds = $derived(
		(town?.heroes ?? []).filter((id) => {
			const h = jogo.hero(id);
			return h && h.owner === who?.owner && h.rested !== 'inn' && !h.roll;
		})
	);
	// Whoever was picked here was for the business: the road goes on with whose turn it is.
	onDestroy(() => {
		if (jogo.v.turn && jogo.can(jogo.v.turn)) jogo.sel = jogo.v.turn;
	});
	let look = $state('');
	let door = $state<'' | 'mercado' | 'vender' | 'cama' | 'ferreiro' | 'forja'>('');
	let talk = $state(0);
	const folk = $derived(town?.folks[talk] ?? town?.folks[0]);
	const resting = $derived(beds.map((id) => jogo.hero(id)!));
	/** Worth a bed: what a night outside gives back wouldn't be enough. */
	const tired = (h: Hero) => h.max - h.hp > 10 || h.max_brasa - h.brasa > 1 || h.status.length > 0;
	const cure = $derived(`Cura ${town?.half ? 'metade da vida (é a Fome de Inverno)' : 'toda a vida'}, tira os estados e devolve as Brasas.`);


	$effect(() => {
		if (!town || !here.length) jogo.close();
	});
	const does = (what: string, more: Record<string, unknown> = {}) => jogo.act({ type: 'town', hero: who?.id, do: what, ...more });
	/** Everything of the company's, by the very thing: what they wear first, then the bag. */
	const things = $derived(
		[...v.heroes.flatMap((h) => [h.weapon, h.shield, h.outfit].map((t) => ({ t, where: heroName(h.id) }))), ...v.bag.map((t) => ({ t, where: 'no alforje' }))].filter((o): o is { t: Thing; where: string } => !!o.t?.max)
	);
	const worn = $derived(things.filter((o) => town?.mend?.[o.t.uid]).toSorted((a, b) => left(a.t)! - left(b.t)!));
	const mendAll = $derived(worn.reduce((n, o) => n + town!.mend[o.t.uid], 0));
	/** What somebody is wearing: the rest may be on its way to the market. */
	const used = $derived(worn.filter((o) => o.where !== 'no alforje'));
	const mendUsed = $derived(used.reduce((n, o) => n + town!.mend[o.t.uid], 0));
	const better = $derived(things.filter((o) => town?.forge?.[o.t.uid]));
	/** Bread goes on top of bread. */
	const isFull = (id: string) => v.bag_used >= v.bag_size && !(['consumivel', 'material'].includes(item(id).kind) && v.bag.some((t) => t.item === id));
	const sells = $derived(v.bag.filter((t) => town?.sell?.[t.uid]));
	/** The ice has come to this land, though the village still has its fires. */
	const cold = $derived((who?.y ?? 0) >= v.ice.row);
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
	{#snippet picture()}<Cena id={town.frozen ? 'vila-congelada' : town.def} winter={cold} />{#if cold || town.frozen}<Tempo season="neve" />{/if}{/snippet}
	{#if town.frozen}
		<Folha title={town.name} onclose={jogo.close} wide art={picture}>
			<p class="ice">Nenhuma chaminé solta fumaça. As pessoas estão paradas no meio do que faziam, cobertas de gelo. Alguém ainda anda pelas ruas, armado.</p>
			<div class="foes">{#each town.foes ?? [] as f, i (i)}<span><Retrato tipo="inimigo" id={f.def} size={40} ring="#b5524a" /><span><b>{f.name}</b><small>nível {f.level} · {f.hp} de vida{f.back ? ' · atrás' : ''}</small></span></span>{/each}</div>
			<p class="nv-muted">Vencendo, a vila acorda e não congela mais, tudo passa a custar menos, e o gelo perde 1 dia. Entra na luta quem estiver a até 2 hexágonos.</p>
			{#snippet foot()}
				<button class="nv-btn main" disabled={jogo.locked || !jogo.onTurn(who.id)} onclick={() => does('free')}>{jogo.onTurn(who.id) ? 'Lutar para acender as lareiras' : `Espere o turno de ${heroName(who.id)}`}</button>
				<button class="nv-btn" onclick={jogo.close}>Agora não</button>
			{/snippet}
		</Folha>
	{:else}
	<Folha title={{ '': town.name, cama: 'Estalagem', mercado: `Mercado de ${town.name}`, vender: `Mercado de ${town.name}`, ferreiro: 'Conserto', forja: 'Forja' }[door]} onclose={jogo.close} wide art={door ? undefined : picture}>
		<div class="folk">
			{#if door}<p class="nv-muted">A comitiva tem</p>
			{:else if folk}<Retrato tipo="gente" id={folk.id} size={52} ring="#c98f45" /><p><b>{folk.name}</b><br />{folk.line}</p>{/if}
			<span class="price big"><Glifo nome="ouro" size={18} />{v.purse}</span>
		</div>
		{#if !door && town.folks.length > 1}
			<div class="people" role="radiogroup" aria-label="Com quem falar" use:arrows>
				{#each town.folks as f, i (f.id)}<button role="radio" aria-checked={talk === i} class:on={talk === i} onclick={() => (talk = i)}>{f.name.split(',')[0]}</button>{/each}
			</div>
		{/if}
		{#if here.length > 1 && (!door || door === 'cama')}
			<div class="who" role="radiogroup" aria-label="Quem está falando" use:arrows>
				{#each here as id (id)}<button role="radio" aria-checked={who.id === id} class:on={who.id === id} onclick={() => (jogo.sel = id)}><Retrato {id} size={30} />{heroName(id)}</button>{/each}
			</div>
		{/if}
		{#if town.held && !door}<p class="good">Vocês seguraram esta vila: tudo custa menos.</p>{/if}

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
			<button class="nv-row" disabled={!worn.length} onclick={() => (door = 'ferreiro')}>
				<Glifo nome="malho" size={26} /><span class="grow"><b>Conserto, com {town.smith}</b><small>{worn.length ? `${worn.length === 1 ? '1 peça gasta' : `${worn.length} peças gastas`}${worn.some((o) => broken(o.t)) ? ', e tem coisa quebrada' : ''}` : 'Está tudo inteiro.'}</small></span>{#if worn.length}<span class="go">Ver</span>{/if}
			</button>
			{#if town.forge}
				<button class="nv-row" disabled={!better.length} onclick={() => (door = 'forja')}>
					<Glifo nome="forja" size={26} /><span class="grow"><b>Forja</b><small>{better.length ? 'Melhora uma arma, um escudo ou um traje, de uma vez por todas.' : 'Tudo o que vocês têm já passou por aqui.'}</small></span>{#if better.length}<span class="go">Ver</span>{/if}
				</button>
			{/if}
			{#if town.wood}
				{@render door_('fogo', 'Mandar lenha para o alto', 'Uma carroça sobe a montanha, como antigamente. O gelo perde 1 dia. Só uma vez.', town.wood, () => does('wood'))}
			{/if}
			{#if town.quest}
				<button class="nv-row" disabled={jogo.locked} onclick={() => does('quest')}>
					<Glifo nome="quadro" size={26} /><span class="grow"><b>{town.quest.name}</b><small>{town.quest.text} Em troca: {town.quest.reward}</small></span><span class="go">Aceitar</span>
				</button>
			{/if}
		{:else if door === 'cama'}
			<ul class="free">{#each resting as h (h.id)}<li><Retrato id={h.id} size={26} /><span><b>{heroName(h.id)}</b> ({h.hp} de {h.max}) sem pagar: {h.night}</span></li>{/each}</ul>
			<p>{cure} Quem dorme aqui encerra o dia e não sai mais até amanhã, nem para ajudar numa luta. A cama paga não tem volta.</p>
			{#if v.ice.days <= 1}<p class="warn">O gelo chega a Trigal esta noite: quando todos dormirem, a jornada acaba.</p>{/if}
			{#if resting.some((h) => h.steps > 0)}<p class="warn">{stepsLeft(resting)}. Passo que sobra não fica para amanhã.</p>{/if}
			{#if beds.length > 1}<button class="nv-btn" class:main={resting.filter(tired).length > 1} disabled={jogo.locked || short(town.inn * beds.length)} onclick={async () => (await does('inn', { all: true, day: v.day })) && (door = '')}>{join(beds.map(heroName))} dormem ({town.inn * beds.length ? `${town.inn * beds.length} de ouro` : 'grátis'})</button>{/if}
			<button class="nv-btn" class:main={resting.filter(tired).length < 2 && tired(who)} disabled={jogo.locked || who.rested === 'inn' || short(town.inn)} onclick={async () => (await does('inn', { day: v.day })) && (door = '')}>{who.rested === 'inn' ? `${heroName(who.id)} já tem cama` : `Só ${heroName(who.id)} dorme (${town.inn ? `${town.inn} de ouro` : 'grátis'})`}</button>
		{:else if door === 'ferreiro'}
			{#each worn as { t, where } (t.uid)}
				<div class="nv-row">
					<Item id={t.item} size={26} /><span class="grow"><b>{item(t.item).name}</b><small>{where}</small><Desgaste thing={t} words /></span>
					<button class="nv-btn small" disabled={jogo.locked || short(town.mend[t.uid])} onclick={() => does('mend', { uid: t.uid })}>Consertar: {town.mend[t.uid]}</button>
				</div>
			{:else}<p class="nv-muted">Está tudo inteiro.</p>{/each}
			{#if used.length && used.length < worn.length}<button class="nv-btn main" disabled={jogo.locked || short(mendUsed)} onclick={() => does('mend', { all: true, option: 'uso' })}>Consertar o que está em uso ({mendUsed} de ouro)</button>{/if}
			{#if worn.length > 1}<button class="nv-btn" class:main={!used.length || used.length === worn.length} disabled={jogo.locked || short(mendAll)} onclick={() => does('mend', { all: true })}>Consertar tudo ({mendAll} de ouro)</button>{/if}
		{:else if door === 'forja'}
			<p class="nv-muted">Arma: +2 de dano ou cura em cada habilidade. Escudo e traje: +1 no que protegem mais. Tudo dura mais. O que as feras deixam abate do preço.</p>
			{#each better as { t, where } (t.uid)}
				{@const f = town.forge![t.uid]}
				<div class="nv-row">
					<Item id={t.item} size={26} /><span class="grow"><b>{item(t.item).name}</b><small>{where}{f.stuff && !town.free ? ` · leva 1 ${item(f.stuff).name}` : ''}</small></span>
					<button class="nv-btn small" disabled={jogo.locked || (!town.free && short(f.gold))} onclick={() => does('forge', { uid: t.uid })}>{town.free ? 'Melhorar grátis' : `Melhorar: ${f.gold}`}</button>
				</div>
			{/each}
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
						<span class="grow"><b>{item(o.item).name}</b><small>{o.sold ? 'Vendido' : gist(o.item)}</small></span>
						<span class="price" class:short={short(o.price)}><Glifo nome="ouro" size={15} />{o.price}</span>
					</button>
					{#if look === o.item && !o.sold}
						<div class="nv-card" {@attach (n) => n.scrollIntoView({ block: 'nearest' })}>
							<CartaoItem id={o.item} slim />
							{#if ['arma', 'escudo', 'traje', 'acessorio'].includes(item(o.item).kind)}<ul class="swap">{#each jogo.controlled as h (h.id)}<li><Retrato id={h.id} size={24} /><span><b>{heroName(h.id)}:</b> {compare(h, o.item)}</span></li>{/each}</ul>{/if}
							<button class="nv-btn main" disabled={jogo.locked || short(o.price) || isFull(o.item)} onclick={() => does('buy', { item: o.item })}>{isFull(o.item) ? 'O alforje está cheio' : short(o.price) ? 'Falta ouro' : `Comprar por ${o.price}`}</button>
						</div>
					{/if}
				</div>
			{/each}
		{:else if door === 'vender'}
			{#each sells as t (t.uid)}
				<div class="nv-row">
					<Item id={t.item} size={26} /><span class="grow"><b>{item(t.item).name}</b><small>{gist(t.item)}</small>{#if t.max}<Desgaste thing={t} words />{/if}</span>
					<button class="nv-btn small" disabled={jogo.locked} onclick={() => does('sell', { uid: t.uid })}>Vender por {town.sell[t.uid]}</button>
				</div>
			{:else}<p class="nv-muted">Nada no alforje interessa a eles.</p>{/each}
		{/if}
		{#snippet foot()}
			<button class="nv-btn" onclick={() => (door ? (door = '') : jogo.close())}>{door ? 'Voltar à praça' : 'Voltar à estrada'}</button>
		{/snippet}
	</Folha>
	{/if}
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
	.folk p {
		flex: 1;
	}
	.good {
		color: var(--nv-good);
		font-weight: 700;
	}
	.ice {
		font: italic 600 20px/1.35 var(--nv-serif);
	}
	.foes {
		display: grid;
		gap: 8px;
	}
	.foes > span {
		display: flex;
		align-items: center;
		gap: 14px;
	}
	.foes small {
		display: block;
		color: var(--nv-ink-2);
	}
	.people {
		display: flex;
		gap: 6px;
		overflow-x: auto;
	}
	.people button {
		flex: 1 0 auto;
		min-height: 44px;
		padding: 0 14px;
		border: 0;
		border-bottom: 3px solid var(--nv-line);
		background: none;
		font-size: 16px;
		font-weight: 700;
		color: var(--nv-ink-2);
	}
	.people .on {
		border-color: var(--nv-ember);
		color: var(--nv-ink);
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
	/* A short phone: what they say takes less, so that the doors are in sight. */
	@media (max-height: 620px) {
		.folk p {
			font-size: 14.5px;
			line-height: 1.18;
		}
		.people button {
			min-height: 36px;
		}
	}
	.free {
		padding-inline: 4px !important;
		margin: 0;
		padding: 0;
		list-style: none;
		display: grid;
		gap: 8px;
		font-size: 15.5px;
	}
	.free li {
		display: flex;
		align-items: center;
		gap: 10px;
	}
</style>
