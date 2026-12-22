<script lang="ts">
	// A hero in full: how they are, what they wear, what their weapon and their craft do.
	// Outside a fight, tapping a place on them swaps what is worn there.
	import Figura from '../art/Figura.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Item from '../art/Item.svelte';
	import { attrIcons, attrs, compare, heroDef, item, kindName } from '../dados';
	import { attrTerms } from '../glossario';
	import { useJogo } from '../jogo.svelte';
	import type { Hero } from '../types';
	import Brasas from './Brasas.svelte';
	import CartaoItem from './CartaoItem.svelte';
	import Estados from './Estados.svelte';
	import Termo from './Termo.svelte';
	import Vida from './Vida.svelte';

	let { hero }: { hero: Hero } = $props();
	const jogo = useJogo();
	const def = $derived(heroDef(hero.id));
	const free = $derived(jogo.v.phase === 'estrada' && jogo.can(hero.id) && !hero.roll);

	type Place = { kind: 'arma' | 'traje' | 'acessorio'; index: number; id: string; name: string };
	const places = $derived<Place[]>([
		{ kind: 'arma', index: 0, id: hero.weapon, name: 'Arma' },
		{ kind: 'traje', index: 0, id: hero.outfit, name: 'Traje' },
		{ kind: 'acessorio', index: 0, id: hero.trinkets[0], name: 'Acessório' },
		{ kind: 'acessorio', index: 1, id: hero.trinkets[1], name: 'Acessório' }
	]);
	let at = $state(-1);
	const place = $derived(places[at]);
	const fits = $derived(place ? [...new Set(jogo.v.bag)].filter((id) => item(id).kind === place.kind) : []);

	async function wear(id: string) {
		if (await jogo.act({ type: 'equip', hero: hero.id, item: id, index: place.index })) at = -1;
	}
	async function strip() {
		if (await jogo.act({ type: 'unequip', hero: hero.id, do: place.kind, index: place.index })) at = -1;
	}
</script>

<div class="top">
	<Figura tipo="heroi" id={hero.id} height={150} />
	<div class="how">
		<small>{def.craft} · {jogo.person(hero.owner)}</small>
		<b>Nível {hero.level}</b>
		<Vida hp={hero.hp} max={hero.max} />
		<Brasas n={hero.brasa} max={hero.max_brasa} sparks={hero.sparks} size={18} />
		<small><Termo id="brasa">Brasas</Termo> e <Termo id="faisca">Faíscas</Termo></small>
		{#if hero.xp_to > hero.xp_from}
			<span class="xp" role="img" aria-label="Experiência: {hero.xp - hero.xp_from} de {hero.xp_to - hero.xp_from} para o próximo nível"><i style="width: {Math.min(100, ((hero.xp - hero.xp_from) / (hero.xp_to - hero.xp_from)) * 100)}%"></i></span>
			<small>{hero.xp_to - hero.xp} de experiência para o nível {hero.level + 1}</small>
		{:else}<small>Nível máximo</small>{/if}
		<small><Termo id="armadura">Armadura</Termo> {hero.armor} · Resistência {hero.resist}</small>
	</div>
</div>

{#if hero.status.length}<Estados list={hero.status} words />{/if}

<dl class="attrs">
	{#each hero.attr as n, i (i)}
		<div class:key={def.keys.includes(i)}>
			<Glifo nome={attrIcons[i]} size={18} />
			<dt><Termo id={attrTerms[i]}>{attrs[i]}</Termo></dt>
			<dd>{n}</dd>
		</div>
	{/each}
</dl>

<div class="worn">
	{#each places as p, i (i)}
		<button class:open={at === i} disabled={!p.id && !free} onclick={() => (at = at === i ? -1 : i)} aria-expanded={at === i}>
			{#if p.id}<Item id={p.id} size={24} />{:else}<i class="none" aria-hidden="true"></i>{/if}
			<span><small>{p.name}</small>{p.id ? item(p.id).name : 'Vazio'}</span>
		</button>
	{/each}
</div>
{#if place}
	<div class="nv-card" {@attach (n) => n.scrollIntoView({ block: 'nearest' })}>
		{#if place.id}<CartaoItem id={place.id} />{:else}<p class="nv-muted">Nada aí ainda.</p>{/if}
		{#if free}
			{#each fits as id (id)}
				<button class="nv-row" disabled={jogo.locked} onclick={() => wear(id)}>
					<Item id={id} size={24} />
					<span class="grow"><b>{item(id).name}</b><small>{compare(hero, id, place.index)}</small></span>
					<span class="go">Equipar</span>
				</button>
			{:else}
				<p class="nv-muted">Não há outro item de {kindName[place.kind].toLowerCase()} no alforje.</p>
			{/each}
			{#if place.id && place.kind !== 'arma'}<button class="nv-link" disabled={jogo.locked} onclick={strip}>Tirar e guardar</button>{/if}
		{/if}
	</div>
{/if}

<section>
	<h3>{def.skill.name}</h3>
	<p>{def.skill.text} <span class="nv-muted">Uma vez por combate.</span></p>
	<h3>{def.passive[0]}</h3>
	<p>{def.passive[1]}</p>
</section>
<blockquote>{def.line}</blockquote>
{#if jogo.stand.includes(hero.id) || jogo.canStandIn(hero)}
	<button class="nv-btn" onclick={() => (jogo.stand.includes(hero.id) ? jogo.giveBack(...jogo.kin(hero.id)) : jogo.standIn(hero.id))}>
		{jogo.stand.includes(hero.id) ? `Devolver ${def.name} a ${jogo.person(hero.owner)}` : `Jogar por ${jogo.person(hero.owner)}`}
	</button>
{/if}

<style>
	.top {
		display: flex;
		gap: 14px;
		align-items: flex-end;
	}
	.how {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 5px;
	}
	.how b {
		font: 600 20px/1 var(--nv-serif);
	}
	small {
		font-size: 12.5px;
		color: var(--nv-ink-2);
	}
	.xp {
		display: block;
		height: 5px;
		border-radius: 3px;
		background: #e2d8c4;
		overflow: hidden;
	}
	.xp i {
		display: block;
		height: 100%;
		background: var(--nv-bronze);
	}
	.attrs {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 4px 14px;
		margin: 0;
	}
	.attrs div {
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 14px;
		padding: 3px 0;
		border-bottom: 1px solid var(--nv-line);
	}
	.attrs .key {
		font-weight: 700;
	}
	dt {
		flex: 1;
	}
	dd {
		margin: 0;
		font-variant-numeric: tabular-nums;
	}
	.worn {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 8px;
	}
	.worn button {
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 52px;
		padding: 6px 10px;
		text-align: left;
		border: 1px solid var(--nv-line);
		border-radius: 12px;
		background: #fffaf0;
		font-size: 13.5px;
		font-weight: 600;
	}
	.worn button.open {
		border-color: var(--nv-ink);
	}
	.none {
		width: 22px;
		height: 22px;
		border: 1.5px dashed var(--nv-ink-2);
		border-radius: 6px;
	}
	.worn small {
		display: block;
		font-weight: 400;
	}
	h3 {
		margin: 6px 0 2px;
		font: 600 18px/1.2 var(--nv-serif);
	}
	section p {
		margin: 0;
		font-size: 14.5px;
		line-height: 1.4;
	}
	blockquote {
		margin: 0;
		padding-left: 12px;
		border-left: 2px solid var(--nv-bronze);
		font: italic 500 18px/1.3 var(--nv-serif);
	}
	.go {
		font-weight: 700;
		color: var(--nv-ember);
	}
</style>
