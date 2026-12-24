<script lang="ts">
	// A hero in full: how they are, what they wear, what their weapon and their class do. Outside a
	// fight, tapping a place on them swaps what is worn there; with a mouse or a finger, a thing
	// can also be dragged onto them.
	import { MediaQuery } from 'svelte/reactivity';
	import Glifo from '../art/Glifo.svelte';
	import Item from '../art/Item.svelte';
	import { attrIcons, attrs, broken, classOf, compare, heroDef, item, kindName, natural, peopleOf } from '../dados';
	import Modelo from '../figuras/Modelo.svelte';
	import { fotoTraje } from '../figuras/quem';
	import { attrTerms } from '../glossario';
	import { useJogo } from '../jogo.svelte';
	import type { Hero, Row, Thing } from '../types';
	import Brasas from './Brasas.svelte';
	import CartaoItem from './CartaoItem.svelte';
	import Desgaste from './Desgaste.svelte';
	import Estados from './Estados.svelte';
	import Termo from './Termo.svelte';
	import Vida from './Vida.svelte';

	let { hero }: { hero: Hero } = $props();
	const jogo = useJogo();
	const def = $derived(heroDef(hero.id));
	const free = $derived(jogo.v.phase === 'estrada' && jogo.can(hero.id) && !hero.roll);

	const wide = new MediaQuery('(min-width: 900px)');
	const cls = $derived(classOf(hero.id));
	const folk = $derived(peopleOf(hero.id));
	type Place = { kind: 'arma' | 'escudo' | 'traje' | 'acessorio'; index: number; thing?: Thing | null; name: string };
	const places = $derived<Place[]>([
		{ kind: 'arma', index: 0, thing: hero.weapon, name: 'Arma' },
		{ kind: 'escudo', index: 0, thing: hero.shield, name: 'Escudo' },
		{ kind: 'traje', index: 0, thing: hero.outfit, name: 'Traje' },
		{ kind: 'acessorio', index: 0, thing: hero.trinkets[0], name: 'Acessório' },
		{ kind: 'acessorio', index: 1, thing: hero.trinkets[1], name: 'Acessório' }
	]);
	let at = $state(-1);
	const place = $derived(places[at]);
	const wearable = $derived(jogo.v.bag.filter((t) => ['arma', 'escudo', 'traje', 'acessorio'].includes(item(t.item).kind)));
	const fits = $derived(place ? wearable.filter((t) => item(t.item).kind === place.kind).toSorted((a, b) => Number(natural(hero.id, b.item)) - Number(natural(hero.id, a.item))) : []);

	async function wear(t: Thing, index = place?.index ?? 0) {
		if (await jogo.act({ type: 'equip', hero: hero.id, uid: t.uid, index })) at = -1;
	}
	async function strip() {
		if (place.thing && (await jogo.act({ type: 'unequip', hero: hero.id, uid: place.thing.uid }))) at = -1;
	}
	const stand = (row: Row) => hero.row !== row && jogo.act({ type: 'row', hero: hero.id, row });

	// ---- Dressing by dragging ----
	let held = $state<{ t: Thing; x: number; y: number; sx: number; sy: number; moved: boolean } | null>(null);
	let body = $state<HTMLElement>();
	const over = $derived.by(() => {
		if (!held?.moved || !body) return false;
		const r = body.getBoundingClientRect();
		return held.x > r.left && held.x < r.right && held.y > r.top && held.y < r.bottom;
	});
	function grab(e: PointerEvent, t: Thing) {
		if (!free || jogo.locked) return;
		held = { t, x: e.clientX, y: e.clientY, sx: e.clientX, sy: e.clientY, moved: false };
		(e.currentTarget as Element).setPointerCapture(e.pointerId);
	}
	function drag(e: PointerEvent) {
		if (!held) return;
		held = { ...held, x: e.clientX, y: e.clientY, moved: held.moved || Math.hypot(e.clientX - held.sx, e.clientY - held.sy) > 9 };
	}
	/** The place something would go to: an empty one first. */
	const placeFor = (kind: string) => {
		const free = places.findIndex((p) => p.kind === kind && !p.thing);
		return free >= 0 ? free : places.findIndex((p) => p.kind === kind);
	};
	function letGo() {
		const h = held;
		const put = over;
		held = null;
		if (!h) return;
		const kind = item(h.t.item).kind;
		if (put) return void wear(h.t, kind === 'acessorio' && hero.trinkets[0] && !hero.trinkets[1] ? 1 : 0);
		// A tap opens the place it would go to.
		if (!h.moved) at = placeFor(kind);
	}
</script>

<div class="top" class:held={held?.moved}>
	<div class="body" class:over bind:this={body}><Modelo {hero} height={wide.current ? 260 : 150} /></div>
	<div class="how">
		<small>{def.craft} · {folk.name} · {jogo.person(hero.owner)}</small>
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

<div class="rows" role="radiogroup" aria-label="Fileira">
	{#each [['frente', 'Na frente', 'golpes de perto acertam aqui'], ['tras', 'Atrás', 'só lança, tiro e magia alcançam']] as const as [id, name, text] (id)}
		<button role="radio" aria-checked={hero.row === id} class:on={hero.row === id} disabled={!free || jogo.locked} onclick={() => stand(id)}><b>{name}</b><small>{text}</small></button>
	{/each}
</div>

<div class="worn">
	{#each places as p, i (i)}
		<button class:open={at === i} class:off={(p.kind === 'escudo' && !!hero.no_shield) || broken(p.thing)} disabled={!p.thing && !free} onclick={() => (at = at === i ? -1 : i)} aria-expanded={at === i}>
			{#if p.thing && p.kind === 'traje'}<img class="dress" src={fotoTraje(hero.id, p.thing)} alt="" width="34" height="34" />{:else if p.thing}<Item id={p.thing.item} size={24} />{:else}<i class="none" aria-hidden="true"></i>{/if}
			<span><small>{p.name}{p.kind === 'escudo' && p.thing && hero.no_shield ? `: ${hero.no_shield.toLowerCase().replace(/\.$/, '')}` : ''}</small>{p.thing ? item(p.thing.item).name : 'Vazio'}{#if p.thing?.max}<Desgaste thing={p.thing} />{/if}</span>
		</button>
	{/each}
</div>
{#if hero.foreign}<p class="nv-muted">{item(hero.weapon.item).name} não é arma de {cls.name}: 10% a menos em cada slot.</p>{/if}
{#if place}
	<div class="nv-card" {@attach (n) => n.scrollIntoView({ block: 'nearest' })}>
		{#if place.thing}<CartaoItem id={place.thing.item} thing={place.thing} />{:else}<p class="nv-muted">Nada aí ainda.</p>{/if}
		{#if free}
			{#each fits as t (t.uid)}
				<button class="nv-row" disabled={jogo.locked} onclick={() => wear(t)}>
					<Item id={t.item} size={24} />
					<span class="grow"><b>{item(t.item).name}</b><small>{compare(hero, t.item, place.index)}</small><Desgaste thing={t} words /></span>
					<span class="go">Equipar</span>
				</button>
			{:else}
				<p class="nv-muted">Não há outro item de {kindName[place.kind].toLowerCase()} no alforje.</p>
			{/each}
			{#if place.thing && place.kind !== 'arma'}<button class="nv-link" disabled={jogo.locked} onclick={strip}>Tirar e guardar</button>{/if}
		{/if}
	</div>
{:else if free && wearable.length}
	<div class="tray" role="group" aria-label="No alforje, de vestir">
		<small>No alforje: arraste até {def.name}, ou toque para comparar</small>
		<div>
			{#each wearable as t (t.uid)}
				<button class="chip {item(t.item).rarity}" class:lift={held?.t.uid === t.uid && held.moved} aria-label="{item(t.item).name}: comparar" onpointerdown={(e) => grab(e, t)} onpointermove={drag} onpointerup={letGo} onpointercancel={() => (held = null)} onclick={(e) => e.detail === 0 && (at = placeFor(item(t.item).kind))}><Item id={t.item} size={28} /></button>
			{/each}
		</div>
	</div>
{/if}
{#if held?.moved}<span class="ghost" style="left: {held.x}px; top: {held.y}px"><Item id={held.t.item} size={40} /></span>{/if}

<section>
	<h3>{cls.name}: {cls.skill.name}</h3>
	<p>{cls.skill.text} <span class="nv-muted">Uma vez por combate.</span></p>
	<h3>{cls.passive[0]}</h3>
	<p>{cls.passive[1]}</p>
	<h3>{folk.name}: {folk.trait[0]}</h3>
	<p>{folk.trait[1]}</p>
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
	/* Something is being dragged: they come to where the finger can reach them. */
	.held .body {
		position: fixed;
		z-index: 60;
		top: calc(var(--safe-top, 0px) + 74px);
		left: 50%;
		translate: -50% 0;
		padding: 6px 26px;
		border: 2.5px solid #b98a42;
		border-radius: 10px;
		background: #f7efdd url(/games/neve/ui/pergaminho.webp) 0 0 / 300px;
		box-shadow: 0 10px 30px rgba(20, 12, 9, 0.5);
		pointer-events: none;
	}
	.dress {
		flex: none;
		margin: -4px -3px;
		object-fit: contain;
	}
	.how {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 5px;
	}
	.how b {
		font: 700 23px/1 var(--nv-serif);
	}
	small {
		font-size: 14px;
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
		font-size: 16px;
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
		border: 1.5px solid #b99a63;
		border-radius: 7px;
		background: var(--nv-face);
		font-size: 15.5px;
		font-weight: 600;
	}
	.worn button.open {
		border-color: var(--nv-ink);
	}
	.worn button > span {
		flex: 1;
		min-width: 0;
	}
	.worn button.off {
		background: var(--nv-off-bg);
		color: var(--nv-off);
	}
	.rows {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 8px;
	}
	.rows button {
		min-height: 48px;
		padding: 4px 10px;
		border: 1.5px solid #b99a63;
		border-radius: 7px;
		background: var(--nv-face);
		text-align: left;
		line-height: 1.15;
	}
	.rows .on {
		border-color: var(--nv-ember);
		background: var(--nv-face-on);
		box-shadow: 0 0 0 1px var(--nv-ember);
	}
	.rows small {
		display: block;
	}
	.body {
		border-radius: 12px;
		transition: background 0.15s;
	}
	.body.over {
		background: radial-gradient(closest-side, rgba(255, 190, 96, 0.75), transparent);
	}
	.tray > div {
		display: flex;
		gap: 8px;
		margin-top: 6px;
		padding: 2px 2px 8px;
		overflow-x: auto;
	}
	.chip {
		flex: none;
		width: 52px;
		height: 52px;
		display: grid;
		place-items: center;
		padding: 0;
		border: 2px solid #a8813f;
		border-radius: 7px;
		background: radial-gradient(circle at 50% 35%, #fffaf0, #e2d0a8);
		touch-action: pan-x;
		cursor: grab;
	}
	.chip.bom {
		border-color: #6f8f6a;
	}
	.chip.raro {
		border-color: #4d7fb0;
	}
	.chip.reliquia {
		border-color: #d9942a;
	}
	.chip.lendaria {
		border-color: #8b3fb0;
	}
	.chip.lift {
		opacity: 0.35;
	}
	.ghost {
		position: fixed;
		z-index: 50;
		translate: -50% -70%;
		filter: drop-shadow(0 6px 8px rgba(20, 12, 9, 0.5));
		pointer-events: none;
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
		font: 700 20px/1.2 var(--nv-serif);
	}
	section p {
		margin: 0;
		font-size: 16.5px;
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
