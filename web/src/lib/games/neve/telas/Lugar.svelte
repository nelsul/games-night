<script lang="ts">
	// An event, a landmark, a site or a chest: what is there, what can be done about it with
	// the odds in plain sight, and what came of it. At a landmark the memory comes first, a
	// line at a time, with the music box.
	import { fade } from 'svelte/transition';
	import { ms, reducedMotion } from '$lib/feel.svelte';
	import Cena from '../art/Cena.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { pintada } from '../art/pintadas';
	import { sfx } from '../audio/sfx';
	import { attrIcons, attrs, classOf, gain, heroName, join, peopleOf } from '../dados';
	import CartaoItem from '../partes/CartaoItem.svelte';
	import { useJogo } from '../jogo.svelte';
	import Folha from '../partes/Folha.svelte';
	import PorOutro from '../partes/PorOutro.svelte';
	import { arrows } from '../partes/teclas';
	import type { Choice, Hero } from '../types';

	let { hero, onclose }: { hero: Hero; onclose: () => void } = $props();
	const jogo = useJogo();
	const b = $derived(hero.busy!);
	const mine = $derived(jogo.can(hero.id));
	const got = $derived(jogo.got.at === jogo.gotAt(hero) ? jogo.got.ids : []);
	const region = $derived(Math.min(3, Math.floor(hero.y / 8)));
	// A landmark and a site have a picture of their own. An event and a chest have one once it
	// is painted; until then, the region's.
	const own = $derived(b.kind === 'evento' ? `evento/${b.def}` : b.kind === 'vestigio' ? `combate/${region}` : `bau/${region}`);
	/** The ice has come to this land. */
	const cold = $derived(hero.y >= jogo.v.ice.row);
	const scene = $derived(b.kind === 'marco' || b.kind === 'sitio' ? (b.def ?? '') : pintada(`cena/${own}`) ? own : `combate/${region}`);
	const mark = $derived(b.kind === 'marco');

	// The music box, once a visit: news about somebody else doesn't start it over.
	const memory = $derived(mark && !b.over ? `${hero.id}:${b.def}` : '');
	$effect(() => {
		if (memory) sfx.mark();
	});

	const leave = () => (mine ? jogo.act({ type: 'leave', hero: hero.id }) : onclose());
	const choose = (c: Choice) => jogo.act({ type: 'choose', hero: hero.id, option: c.option ?? c.id, ally: c.ally, item: c.item, room: b.rooms ? (b.room ?? 0) : undefined });
	/** Whoever is here can be the one to try: this one steps back and the other steps in. */
	// Only in their own turn: the others would have nothing to do it with.
	const tries = $derived(jogo.v.turn !== hero.id ? [] : (b.choices.find((c) => !c.ally && (c.tries?.length ?? 0) > 1)?.tries ?? []).filter((t) => jogo.can(t.hero) && t.hero === hero.id));
	const single = $derived(b.choices.filter((c) => c.slots).length === 1);
	async function swap(id: string) {
		if (id === hero.id || !(await jogo.act({ type: 'leave', hero: hero.id }))) return;
		jogo.sel = id;
		await jogo.act({ type: 'enter', hero: id });
	}
	const attrIcon = (name?: string) => attrIcons[attrs.indexOf(name ?? '')] ?? 'vigor';
</script>

<Folha title={b.name} onclose={leave} wide={mark || b.kind === 'sitio'}>
	{#snippet art()}<Cena id={scene} winter={cold} />{/snippet}
	{#if b.rooms && b.rooms > 1}
		<p class="rooms nv-muted">Sala {(b.room ?? 0) + 1} de {b.rooms}<span aria-hidden="true">{#each Array(b.rooms) as _, i (i)}<i class:on={i <= (b.room ?? 0)}></i>{/each}</span></p>
	{/if}
	<div class="lines" class:mark>
		{#each b.lines as l, i (l)}
			<p in:fade|global={{ duration: ms(900), delay: mark && !reducedMotion ? 300 + i * 900 : 0 }}>{l}</p>
		{/each}
	</div>
	{#if b.result}<p class="result" role="status">{b.result}</p>{/if}
	{#each got as id, i (i)}
		{@const best = jogo.v.heroes.filter((h) => gain(h, { uid: 0, item: id, dur: 1, max: 1 }) > 0).map((h) => heroName(h.id))}
		<div class="nv-card"><CartaoItem {id} slim />{#if best.length}<small class="best">Melhor para {join(best.slice(0, 2))}. Está no alforje.</small>{/if}</div>
	{/each}
	{#if !b.over}
		{#if mine && tries.length > 1}
			<div class="tries" role="radiogroup" aria-label="Quem tenta" use:arrows>
				{#each tries as t (t.hero)}<button role="radio" aria-checked={t.hero === hero.id} class:on={t.hero === hero.id} disabled={jogo.locked} onclick={() => swap(t.hero)}><Retrato id={t.hero} size={28} /><span>{heroName(t.hero)}{#if single}<small>{t.pass ?? t.chance}%{t.pass === undefined ? ' por slot' : ''}</small>{/if}</span></button>{/each}
			</div>
		{:else if b.choices.some((c) => c.slots) && !b.choices.some((c) => c.ally)}<p class="nv-muted">Quem tenta é {heroName(hero.id)}.</p>{/if}
		<div class="choices" class:pair={mark && b.choices.length === 2}>
			{#each b.choices as c (c.id)}
				<button class="choice" disabled={!mine || jogo.locked || !!c.why} onclick={() => choose(c)}>
					<b>{c.label}</b>
					{#if c.only}<span class="only">Porque {heroName(hero.id)} é {classOf(hero.id).id === c.only ? classOf(hero.id).name : `dos ${peopleOf(hero.id).name}`}</span>{/if}
					{#if c.text}<span>{c.text}</span>{/if}
					{#if c.slots}
						<span class="test"><Glifo nome={attrIcon(c.attr)} size={16} />{c.attr} {c.chance}%, {c.slots} {c.slots === 1 ? 'slot' : 'slots'}{c.need ? `, precisa de ${c.need}` : ''}{#if c.odds}<strong>{c.odds}% de dar certo</strong>{/if}</span>
					{/if}
					{#if c.gold}<span class="test"><Glifo nome="ouro" size={15} />Custa {c.gold} de ouro</span>{/if}
					{#if c.why}<span class="why">{c.why}</span>{/if}
				</button>
			{/each}
		</div>
		{#if !mine}<p class="nv-muted">{jogo.waited(hero.owner)} está escolhendo por {heroName(hero.id)}.</p><PorOutro {hero} />{/if}
	{/if}
	{#snippet foot()}
		{#if b.kind === 'marco' && b.over}<p class="nv-muted">Pistas sobre a Invernia: {jogo.v.clues} de {jogo.v.clues_needed}.</p>{/if}
		<button class="nv-btn" class:main={b.over} disabled={jogo.locked} onclick={leave}>{!mine ? 'Voltar ao mapa' : b.over ? 'Seguir viagem' : 'Deixar para depois'}</button>
	{/snippet}
</Folha>

<style>
	p {
		margin: 0;
		line-height: 1.45;
	}
	.lines {
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 17.5px;
	}
	.lines.mark {
		font: italic 600 22px/1.3 var(--nv-serif);
	}
	.rooms {
		display: flex;
		align-items: center;
		gap: 10px;
		font-size: 13px;
	}
	.rooms i {
		display: inline-block;
		width: 9px;
		height: 9px;
		margin-right: 4px;
		border-radius: 50%;
		border: 1px solid var(--nv-ink-2);
	}
	.rooms i.on {
		background: var(--nv-ember);
	}
	.best {
		display: block;
		margin-top: 6px;
		font-size: 14.5px;
		font-weight: 700;
		color: var(--nv-good);
	}
	.result {
		padding: 10px 14px;
		border-left: 3px solid var(--nv-bronze);
		background: #fbf4e4;
		font-size: 17px;
	}
	.tries {
		display: flex;
		gap: 8px;
	}
	.tries button {
		flex: 1;
		min-width: 0;
		min-height: 48px;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		padding: 2px 6px;
		border: 1.5px solid #b99a63;
		border-radius: 7px;
		background: var(--nv-face);
		font-size: 16px;
		font-weight: 600;
		line-height: 1.15;
		text-align: left;
	}
	.tries .on {
		border-color: var(--nv-ember);
		box-shadow: 0 0 0 1px var(--nv-ember);
	}
	.tries small {
		display: block;
		font-size: 14px;
		font-weight: 500;
	}
	.choices {
		display: grid;
		gap: 8px;
	}
	.choice {
		display: flex;
		flex-direction: column;
		gap: 3px;
		min-height: 52px;
		padding: 10px 14px;
		text-align: left;
		border: 1.5px solid #a8813f;
		border-radius: 7px;
		background: var(--nv-face);
		box-shadow:
			inset 0 0 0 2.5px var(--nv-face),
			inset 0 0 0 3.5px rgba(168, 129, 63, 0.4),
			0 3px 0 rgba(120, 88, 44, 0.55);
		font-size: 16px;
	}
	.choice:active:not(:disabled) {
		transform: translateY(2px);
	}
	.choice b {
		font: 700 22px/1.05 var(--nv-serif);
	}
	.choice:disabled {
		border-color: var(--nv-line);
		background: var(--nv-off-bg);
		color: var(--nv-off);
	}
	.test {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 5px;
		color: var(--nv-ink-2);
		font-size: 15px;
	}
	.test strong {
		margin-left: auto;
		color: var(--nv-ink);
		font-variant-numeric: tabular-nums;
	}
	.only {
		font-size: 14.5px;
		font-weight: 700;
		color: #35634d;
	}
	.why {
		font-weight: 600;
		color: #8a3d35;
	}
	@media (min-width: 900px) {
		.choices.pair {
			grid-template-columns: 1fr 1fr;
		}
	}
</style>
