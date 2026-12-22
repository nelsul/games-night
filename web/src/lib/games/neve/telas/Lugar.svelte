<script lang="ts">
	// An event, a landmark, a site or a chest: what is there, what can be done about it with
	// the odds in plain sight, and what came of it. At a landmark the memory comes first, a
	// line at a time, with the music box.
	import { fade } from 'svelte/transition';
	import { ms, reducedMotion } from '$lib/feel.svelte';
	import Cena from '../art/Cena.svelte';
	import Glifo from '../art/Glifo.svelte';
	import { pintada } from '../art/pintadas';
	import { sfx } from '../audio/sfx';
	import { attrIcons, attrs, heroName } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import Folha from '../partes/Folha.svelte';
	import PorOutro from '../partes/PorOutro.svelte';
	import type { Choice, Hero } from '../types';

	let { hero, onclose }: { hero: Hero; onclose: () => void } = $props();
	const jogo = useJogo();
	const b = $derived(hero.busy!);
	const mine = $derived(jogo.can(hero.id));
	const region = $derived(Math.min(3, Math.floor(hero.y / 8)));
	// A landmark and a site have a picture of their own. An event and a chest have one once it
	// is painted; until then, the region's.
	const own = $derived(b.kind === 'evento' ? `evento/${b.def}` : `bau/${region}`);
	const scene = $derived(b.kind === 'marco' || b.kind === 'sitio' ? (b.def ?? '') : pintada(`cena/${own}`) ? own : `combate/${region}`);
	const mark = $derived(b.kind === 'marco');

	// The music box, once a visit: news about somebody else doesn't start it over.
	const memory = $derived(mark && !b.over ? `${hero.id}:${b.def}` : '');
	$effect(() => {
		if (memory) sfx.mark();
	});

	const leave = () => (mine ? jogo.act({ type: 'leave', hero: hero.id }) : onclose());
	const choose = (c: Choice) => jogo.act({ type: 'choose', hero: hero.id, option: c.option ?? c.id, ally: c.ally, item: c.item, room: b.rooms ? (b.room ?? 0) : undefined });
	const attrIcon = (name?: string) => attrIcons[attrs.indexOf(name ?? '')] ?? 'vigor';
</script>

<Folha title={b.name} onclose={leave} wide={mark || b.kind === 'sitio'}>
	{#snippet art()}<Cena id={scene} />{/snippet}
	{#if b.rooms && b.rooms > 1}
		<p class="rooms nv-muted">Sala {(b.room ?? 0) + 1} de {b.rooms}<span aria-hidden="true">{#each Array(b.rooms) as _, i (i)}<i class:on={i <= (b.room ?? 0)}></i>{/each}</span></p>
	{/if}
	<div class="lines" class:mark>
		{#each b.lines as l, i (l)}
			<p in:fade|global={{ duration: ms(900), delay: mark && !reducedMotion ? 300 + i * 900 : 0 }}>{l}</p>
		{/each}
	</div>
	{#if b.result}<p class="result" role="status">{b.result}</p>{/if}
	{#if !b.over}
		{#if b.choices.some((c) => c.slots) && !b.choices.some((c) => c.ally)}<p class="nv-muted">Quem tenta é {heroName(hero.id)}.</p>{/if}
		<div class="choices" class:pair={mark && b.choices.length === 2}>
			{#each b.choices as c (c.id)}
				<button class="choice" disabled={!mine || jogo.locked || !!c.why} onclick={() => choose(c)}>
					<b>{c.label}</b>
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
		font-size: 15.5px;
	}
	.lines.mark {
		font: italic 500 20px/1.35 var(--nv-serif);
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
	.result {
		padding: 10px 14px;
		border-left: 3px solid var(--nv-bronze);
		background: #fbf4e4;
		font-size: 15.5px;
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
		border: 1.5px solid var(--nv-ink);
		border-radius: 14px;
		background: #fffaf0;
		font-size: 14px;
	}
	.choice b {
		font: 600 19px/1.15 var(--nv-serif);
	}
	.choice:disabled {
		border-color: var(--nv-line);
		color: var(--nv-ink-2);
	}
	.test {
		display: flex;
		flex-wrap: wrap;
		align-items: center;
		gap: 5px;
		color: var(--nv-ink-2);
		font-size: 13px;
	}
	.test strong {
		margin-left: auto;
		color: var(--nv-ink);
		font-variant-numeric: tabular-nums;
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
