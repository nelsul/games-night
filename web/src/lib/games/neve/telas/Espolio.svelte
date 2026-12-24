<script lang="ts">
	// What a fight left. Each piece can go straight on somebody, or into the bag; whatever is
	// left on the ground goes into the bag when the company moves on.
	import Glifo from '../art/Glifo.svelte';
	import Item from '../art/Item.svelte';
	import { gain, heroName, item, join, scrapOf, trinketAt } from '../dados';
	import Desgaste from '../partes/Desgaste.svelte';
	import { useJogo } from '../jogo.svelte';
	import type { Hero } from '../types';
	import CartaoItem from '../partes/CartaoItem.svelte';
	import Vestir from '../partes/Vestir.svelte';
	import Vida from '../partes/Vida.svelte';
	import Retrato from '../art/Retrato.svelte';

	const jogo = useJogo();
	const v = $derived(jogo.v);
	const l = $derived(v.loot!);
	const taken = $derived(l.items.some((i) => i.by));
	const left = $derived(l.items.filter((i) => !i.by).length);
	const room = $derived(Math.max(0, v.bag_size - v.bag_used));
	const over = $derived(!l.one && left > room);
	// Each one dresses their own heroes; the host, anyone's.
	const dressed = $derived(v.heroes.filter((h) => jogo.host || jogo.can(h.id)));
	const wearable = (id: string) => ['arma', 'escudo', 'traje', 'acessorio'].includes(item(id).kind);
	/** Who would be better off with each thing, the most first. */
	const everyone = $derived(l.items.map((it) => v.heroes.map((h) => ({ h, n: gain(h, it) })).filter((o) => o.n > 0).sort((a, b) => b.n - a.n)));
	const wanted = $derived(everyone.map((all) => all.filter((o) => dressed.some((h) => h.id === o.h.id))));
	const order = $derived(l.items.map((_, i) => i).sort((a, b) => Number(!!l.items[a].by) - Number(!!l.items[b].by) || (wanted[b][0]?.n ?? 0) - (wanted[a][0]?.n ?? 0) || Number(!!l.items[a].max) - Number(!!l.items[b].max)));
	/** Gear nobody is better off with: it can all go for gold at once. */
	const scrap = $derived(l.one ? [] : l.items.map((_, i) => i).filter((i) => !l.items[i].by && l.items[i].max && !everyone[i].length && item(l.items[i].item).rarity !== 'reliquia'));
	const melts = $derived(scrap.reduce((n, i) => n + scrapOf(l.items[i]), 0));
	/** Asked once more: it can't be undone. */
	let melting = $state(false);
	const melt = async () => {
		if (!melting) return void (melting = true);
		await jogo.act({ type: 'scrap', slots: scrap });
		melting = false;
	};
	/** Where the best one for it would put it. */
	const spotOn = (h: Hero, id: string) => (item(id).kind === 'acessorio' && trinketAt(h) ? '1' : undefined);
	let dress = $state(-1);
	let bag = $state(false);

	/** Somebody else may still want something: moving on takes it from in front of them. */
	const others = $derived([...new Set(l.items.flatMap((it, i) => (it.by || l.one ? [] : everyone[i].slice(0, 1).filter((o) => !jogo.v.mine.includes(o.h.id)).map((o) => jogo.person(o.h.owner)))))]);
	let sure = $state(false);
	const go = () => (others.length && !sure ? (sure = true) : jogo.act({ type: 'move_on' }));

	const take = async (index: number, hero?: string, option?: string) => {
		if (await jogo.act({ type: 'take', index, hero, option })) dress = -1;
	};
</script>

<div class="loot">
	<div class="scroll" class:many={l.items.length > 1}>
		<h2>{l.title}</h2>
		<p class="sum"><span><Glifo nome="ouro" size={18} />+{l.gold} de ouro</span>{#if l.xp}<span>+{l.xp} de experiência para cada um</span>{/if}</p>
		<div class="company">{#each v.heroes as h (h.id)}<span><Retrato id={h.id} size={30} /><Vida hp={h.hp} max={h.max} small label="Vida de {heroName(h.id)}" /></span>{/each}</div>
		{#each l.notes ?? [] as n, i (i)}<p class="note">{n}</p>{/each}
		{#if l.one && !taken}<p><b>Escolham um para levar.</b></p>{/if}
		{#if !l.items.length}<p class="nv-muted">Nada além do ouro desta vez.</p>{/if}
		{#if l.items.some((i) => i.from)}<p class="nv-muted">O que os inimigos usavam e não quebrou ficou no chão.</p>{/if}
		{#each order as i (i)}
			{@const it = l.items[i]}
			{@const best = wanted[i][0]}
			<div class="nv-card" class:gone={!!it.by || (l.one && taken)}>
				{#if everyone[i].length && !it.by}<small class="better">Melhor para {join(everyone[i].slice(0, 2).map((o) => heroName(o.h.id)))}</small>{/if}
				{#if it.from}<small class="from">De {it.from}</small>{/if}
				<CartaoItem id={it.item} thing={it} />
				{#if it.by}<p class="nv-muted">{it.by === 'alforje' ? 'No alforje.' : it.by === 'ouro' ? 'Virou ouro.' : `Com ${heroName(it.by)}.`}</p>
				{:else if !(l.one && taken)}
					{#if dress === i}
						<Vestir id={it.item} heroes={dressed} off={() => jogo.locked} onwear={(h, n) => take(i, h.id, n ? '1' : undefined)} />
						<button class="nv-link" onclick={() => (dress = -1)}>Cancelar</button>
					{:else}
						<div class="two">
							{#if best}<button class="nv-btn small on" disabled={jogo.locked} onclick={() => take(i, best.h.id, spotOn(best.h, it.item))}>{heroName(best.h.id)} usa</button>{/if}
							{#if wearable(it.item) && dressed.length}<button class="nv-btn small" disabled={jogo.locked} onclick={() => (dress = i)}>{best ? 'Outro…' : 'Equipar em…'}</button>{/if}
							<button class="nv-btn small" disabled={jogo.locked || room < 1} onclick={() => take(i)}>{room < 1 ? 'Alforje cheio' : 'Guardar'}</button>
						</div>
					{/if}
				{/if}
			</div>
		{/each}
		{#if room < 3 || bag}
			<button class="nv-link" onclick={() => (bag = !bag)}>Alforje: {v.bag_used} de {v.bag_size}. {bag ? 'Fechar' : 'Largar algo'}</button>
			{#if bag}
				{#each v.bag as t (t.uid)}
					{#if item(t.item).rarity !== 'reliquia' && item(t.item).kind !== 'carga'}
						<div class="nv-row"><Item id={t.item} size={24} /><span class="grow"><b>{item(t.item).name}</b><Desgaste thing={t} words /></span><button class="nv-btn small" disabled={jogo.locked} onclick={() => jogo.act({ type: 'drop', uid: t.uid })}>Largar</button></div>
					{/if}
				{/each}
			{/if}
		{/if}
	</div>
	<footer>
		{#if sure && others.length}<p class="nv-muted">{join(others)} ainda {others.length > 1 ? 'podem' : 'pode'} querer uma peça. Seguir leva todo mundo embora daqui.</p>{/if}
		{#if over}<p class="nv-muted">Não cabe tudo: {left - room === 1 ? '1 item fica' : `${left - room} itens ficam`} para trás.</p>
		{:else if left && !l.one}<p class="nv-muted">O que ficar aqui vai para o alforje.</p>{/if}
		<div class="go">
			{#if scrap.length > 1}<button class="nv-btn" disabled={jogo.locked} onclick={melt}><span>{melting ? `Virar ${melts} de ouro?` : `Desmanchar ${scrap.length}: +${melts} de ouro`}<small>{melting ? 'toque de novo, não tem volta' : 'o que não melhora ninguém'}</small></span></button>{/if}
			<button class="nv-btn main" disabled={jogo.locked || (l.one && !taken && l.items.length > 0)} onclick={go}>{sure && others.length ? 'Seguir assim mesmo' : over ? 'Seguir viagem assim mesmo' : 'Seguir viagem'}</button>
		</div>
	</footer>
</div>

<style>
	.loot {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		width: 100%;
		max-width: 560px;
		margin: 0 auto;
	}
	.scroll {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding: calc(var(--nv-top) + 8px) 16px 16px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	h2 {
		margin: 0;
		font: 700 32px/1 var(--nv-serif);
	}
	p {
		margin: 0;
	}
	.sum {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 16px;
		font-weight: 600;
	}
	.sum span {
		display: inline-flex;
		align-items: center;
		gap: 5px;
	}
	.company {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 10px;
	}
	.company span {
		display: flex;
		align-items: center;
		gap: 7px;
	}
	.company :global(.vida) {
		flex: 1;
	}
	.note {
		padding-left: 12px;
		border-left: 2px solid var(--nv-bronze);
		font-size: 14.5px;
		line-height: 1.4;
	}
	.better {
		align-self: flex-start;
		margin-bottom: -2px;
		padding: 1px 9px;
		border-radius: 4px;
		background: #35634d;
		color: #fff;
		font-size: 14px;
		font-weight: 700;
	}
	.from {
		margin-bottom: -4px;
		font-size: 14px;
		font-weight: 700;
		color: var(--nv-ember);
	}
	@media (max-height: 620px) {
		.scroll {
			padding-top: calc(var(--safe-top) + 12px);
			gap: 8px;
		}
		/* Between the two medallions. */
		h2,
		.sum {
			justify-content: center;
			text-align: center;
			padding-inline: 48px;
		}
		.sum {
			font-size: 14.5px;
			gap: 0 12px;
		}
		.note {
			line-height: 1.2;
		}
	}
	.gone {
		opacity: 0.6;
	}
	.two {
		display: flex;
		gap: 8px;
	}
	.two > * {
		flex: 1;
	}
	@media (min-width: 900px) {
		.loot {
			max-width: 1120px;
		}
		.scroll {
			display: grid;
			grid-template-columns: repeat(2, minmax(0, 1fr));
			align-content: start;
			align-items: start;
		}
		.scroll > :global(:not(.nv-card)) {
			grid-column: 1 / -1;
		}
		.company {
			max-width: 560px;
		}
		footer > * {
			width: 100%;
			max-width: 480px;
			margin-inline: auto;
		}
	}
	.go {
		display: flex;
		gap: 8px;
	}
	.go > * {
		flex: 1;
		min-width: 0;
		padding-inline: 8px;
	}
	.go .main {
		flex: 1.25;
	}
	.go small {
		display: block;
		font-size: 13.5px;
		font-weight: 500;
	}
	footer {
		border-top: 1.5px solid #c9ae7c;
		padding: 10px 16px calc(12px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 6px;
		text-align: center;
	}
</style>
