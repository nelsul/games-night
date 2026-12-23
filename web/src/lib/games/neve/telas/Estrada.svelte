<script lang="ts">
	// The road: the map in the middle, the days on top, the company at the bottom. Everyone
	// moves at the same time; the day turns when the whole company has camped.
	import { untrack } from 'svelte';
	import { fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { heroName, join, seasonName, stepsLeft } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import Calendario from '../mapa/Calendario.svelte';
	import Mapa from '../mapa/Mapa.svelte';
	import Alforje from '../partes/Alforje.svelte';
	import CartaoHeroi from '../partes/CartaoHeroi.svelte';
	import Diario from '../partes/Diario.svelte';
	import Dica from '../partes/Dica.svelte';
	import Folha from '../partes/Folha.svelte';
	import PorOutro from '../partes/PorOutro.svelte';
	import Termo from '../partes/Termo.svelte';
	import type { Hero } from '../types';
	import Lugar from './Lugar.svelte';
	import Vila from './Vila.svelte';

	const jogo = useJogo();
	const v = $derived(jogo.v);
	const me = $derived(jogo.current);

	// The season's colors: the ground, the green, the water, the shade, the rock and its top.
	const palettes: Record<string, Record<string, string>> = {
		dourado: { chao: '#e8cd8b', mato: '#8e9b6b', agua: '#a9cfe0', sombra: '#b8923f', rocha: '#b3a792', topo: '#d3c8b2', traco: '#5e5a4a' },
		folhas: { chao: '#dfbd88', mato: '#c0703f', agua: '#b5c9d1', sombra: '#8c4a2f', rocha: '#a89a88', topo: '#cbbda6', traco: '#5a3f33' },
		geada: { chao: '#d3cdb7', mato: '#9a9370', agua: '#c0d2d6', sombra: '#6e8582', rocha: '#a3a9a8', topo: '#e6eaea', traco: '#55625f' },
		neve: { chao: '#eef2f4', mato: '#64807b', agua: '#b5c9d8', sombra: '#8fa3b5', rocha: '#a9b5c0', topo: '#ffffff', traco: '#4b5a66' }
	};

	let map = $state<Mapa>();
	let target = $state<{ x: number; y: number } | null>(null);
	let together = $state(true);
	let watching = $state('');

	const at = $derived(me && v.map?.places.find((p) => p.x === me.x && p.y === me.y));
	const goal = $derived(target && v.map?.places.find((p) => p.x === target!.x && p.y === target!.y));
	const tile = $derived(target && v.map?.tiles.find((t) => t.x === target!.x && t.y === target!.y));
	const step = $derived(target && me ? v.reach[me.id]?.find((s) => s.x === target!.x && s.y === target!.y) : undefined);
	const foes = $derived(goal && !goal.done ? (goal.foes ?? []) : []);
	const others = $derived(me ? v.heroes.filter((h) => h.owner === me.owner && h.id !== me.id && !h.done && !h.roll && h.steps > 0) : []);
	const town = $derived(me && v.towns.find((t) => t.heroes.includes(me.id)));
	const enterable = $derived(!!me && !!at && !at.done && ['evento', 'marco', 'sitio'].includes(at.kind));
	const waiting = $derived(v.heroes.filter((h) => !h.done));
	const allMine = $derived(jogo.controlled.length > 0 && jogo.controlled.every((h) => h.done));
	const late = $derived(jogo.controlled.filter((h) => !h.done && h.steps > 0));

	// Someone standing at a place that needs an answer: this person's own, or one they chose to
	// watch. A roll left waiting comes first.
	// Its sheet stays where it is while a roll settles over it.
	const busy = $derived(jogo.controlled.find((h) => h.busy) ?? v.heroes.find((h) => h.id === watching && h.busy));

	$effect(() => {
		if (watching && !v.heroes.some((h) => h.id === watching && h.busy)) watching = '';
	});

	// What was picked no longer stands once the hero has moved, or another one is chosen. News
	// about somebody else doesn't touch it.
	const spot = $derived(me ? `${me.id}:${me.x},${me.y}` : '');
	let was = '';
	$effect(() => {
		void spot;
		target = null;
	});
	// For screen readers: where a walk ended, once it has.
	$effect(() => {
		void spot;
		if (jogo.playing) return;
		untrack(() => {
			if (me && was && was !== spot && was.split(':')[0] === me.id) jogo.said = `${heroName(me.id)} chegou: ${at?.name ?? ground[v.map?.tiles.find((t) => t.x === me.x && t.y === me.y)?.t ?? ''] ?? ''}. ${me.steps === 1 ? 'Resta' : 'Restam'} ${steps(me.steps)}.`;
			was = spot;
		});
	});

	/** The card about the place goes to whichever end of the map leaves the place in sight. */
	let above = $state(false);
	function pick(x: number, y: number) {
		if (target?.x === x && target?.y === y) {
			target = null;
			return;
		}
		target = me && me.x === x && me.y === y ? null : { x, y };
		if (!target) return;
		above = map?.low(x, y) ?? false;
		jogo.said = step ? `Destino: ${goal?.name ?? ground[tile?.t ?? '']}, ${steps(step.cost)}. Enter de novo para ${foes.length ? 'encarar' : 'ir'}, Esc para desistir.` : 'Fora de alcance hoje.';
	}
	async function go() {
		if (!me || !target) return;
		const { x, y } = target;
		target = null;
		await jogo.act({ type: 'move', hero: me.id, x, y, with: together && others.length > 0 });
	}
	/** The pass closes tonight: ending the day may end the journey. */
	const last = $derived(v.day >= v.close);
	function end() {
		if (last || (jogo.controlled.length > 1 ? late.length : me && me.steps > 0) || (march && (town || enterable))) jogo.open({ kind: 'encerrar' });
		else camp(true);
	}
	async function camp(all: boolean) {
		jogo.close();
		if (!me) return;
		const day = v.day;
		if (!all) return void (await jogo.act({ type: 'end_day', hero: me.id, day }));
		// One person's heroes at a time: the host may be playing for others too.
		const up = jogo.controlled.filter((h) => !h.done);
		for (const h of up.filter((o, i) => up.findIndex((b) => b.owner === o.owner) === i)) {
			if (v.day !== day || !(await jogo.act({ type: 'end_day', hero: h.id, all: true, day }))) return;
		}
	}
	function card(id: string) {
		const h = jogo.hero(id)!;
		if (jogo.can(id)) {
			if (jogo.current?.id === id || jogo.controlled.length === 1) jogo.open({ kind: 'ficha', hero: id });
			jogo.sel = id;
		} else if (h.busy) watching = id;
		else jogo.open({ kind: 'ficha', hero: id });
		map?.show(h.x, h.y);
	}
	function turnTo(h: Hero) {
		const { id, x, y } = h;
		jogo.sel = id;
		map?.show(x, y);
	}
	const ground: Record<string, string> = { estrada: 'Estrada', campo: 'Campo', floresta: 'Floresta', charco: 'Charco', encosta: 'Encosta', neve_funda: 'Neve funda', agua: 'Água', penhasco: 'Penhasco' };
	/** Out of steps at a place with something else to do: the forced march is asked at the end. */
	const march = $derived(!!me && !me.done && me.steps === 0 && !me.marched);
	/** Somebody of this person's who can still walk, once this one can't. */
	const next = $derived(me && !me.done && me.steps === 0 && !town && !enterable ? late.find((h) => h.id !== me.id && !h.roll && !h.busy) : undefined);
	const who = $derived(me ? (others.length + 1 === v.heroes.length ? 'Os três' : join([me, ...others].map((h) => heroName(h.id)))) : '');
	/** The one hint for now, if any. */
	const hint = $derived.by((): 'mover' | 'outros' | 'noite' | '' => {
		if (!me || me.done || me.busy || jogo.held || jogo.sheet) return '';
		if (me.steps === me.max_steps && v.day === 1) return target ? '' : 'mover';
		if (me.steps > 0) return '';
		return next ? 'outros' : v.day <= 2 && !late.length ? 'noite' : '';
	});
	const camping = $derived((jogo.controlled.length > 1 ? jogo.controlled : me ? [me] : []).filter((h) => !h.done));
	const steps = (n: number) => (n === 1 ? '1 passo' : `${n} passos`);
</script>

<svelte:window onkeydown={(e) => e.key === 'Escape' && !jogo.sheet && (target = null)} />

<div class="road">
	<div class="board">
		<div class="sky">
			<Calendario />
			<div class="purse">
				<button class="res" onclick={() => (jogo.term = 'vela')} aria-label="{v.candles === 1 ? '1 Vela' : `${v.candles} Velas`}. O que é?"><Glifo nome="vela" size={17} />{v.candles}</button>
				<button class="res" onclick={() => (jogo.term = 'ouro')} aria-label="{v.purse} de ouro. Para que serve?"><Glifo nome="ouro" size={16} />{v.purse}</button>
				<span class="season">{seasonName[v.season]}</span>
				{#each v.omens as o (o.name)}<button class="omen" onclick={() => jogo.open({ kind: 'calendario' })}><Glifo nome="sineta" size={13} />{o.name}</button>{/each}
			</div>
		</div>

		<div class="map">
			<Mapa bind:this={map} storm={jogo.snowing} {target} onpick={pick} ongo={() => step && go()} colors={palettes[v.season] ?? palettes.dourado} />
			{#if target && (goal || tile)}
				<div class="goal" class:above in:fly={{ y: 10, duration: ms(150) }}>
					{#if foes.length}<Retrato tipo="inimigo" id={foes[0].def} size={40} ring="#b5524a" />{/if}
					<div>
						<b>{goal ? goal.name : ground[tile?.t ?? '']}</b>
						<small>
							{#if foes.length}{foes.map((f) => `${f.name} (nível ${f.level}, ${f.hp} de vida)`).join(', ')}{:else}{goal?.text ?? (tile?.cost ? `Custa ${steps(tile.cost)} para entrar.` : 'Ninguém passa por aqui.')}{/if}
							{#if !step && tile?.cost}<em>Longe demais para hoje.</em>{/if}
						</small>
					</div>
				</div>
			{/if}
		</div>

		{#if hint}{#key hint}<Dica id={hint} hero={me?.id} />{/key}{/if}
		<div class="bar">
			<div class="party">{#each v.heroes as h (h.id)}<CartaoHeroi hero={h} onpick={() => card(h.id)} />{/each}</div>
			{#if target && step && me}
				<div class="acts">
					{#if others.length}
						<button class="nv-btn side" class:on={together} aria-pressed={together} onclick={() => (together = !together)}><span><small>Quem vai: trocar</small>{together ? who : `Só ${heroName(me.id)}`}</span></button>
					{:else}<button class="nv-btn side" onclick={() => (target = null)}>Cancelar</button>{/if}
					<button class="nv-btn main" disabled={jogo.locked} onclick={go}><Glifo nome={foes.length ? 'lutar' : 'passo'} size={18} />{foes.length ? 'Encarar' : 'Ir'} ({steps(step.cost)})</button>
				</div>
			{:else}
				<div class="acts">
					<button class="nv-btn icon only-phone" onclick={() => jogo.open({ kind: 'alforje' })} aria-label="Alforje, {v.bag.length} de {v.bag_size}"><Glifo nome="alforje" size={22} /><i>{v.bag.length}</i></button>
					<button class="nv-btn icon only-phone" onclick={() => jogo.open({ kind: 'diario' })} aria-label="Diário"><Glifo nome="diario" size={22} /></button>
					{#if !me}
						<p class="state">Só assistindo.</p>
					{:else if allMine}
						<p class="state">{waiting.length ? `Esperando ${join([...new Set(waiting.map((h) => jogo.waited(h.owner)))])}` : 'O dia está virando'}</p>
						<PorOutro hero={waiting[0]} />
						{#if !me.rested}<button class="nv-btn side" disabled={jogo.locked} onclick={() => jogo.act({ type: 'wake', hero: me.id })}>Levantar</button>{/if}
					{:else if me.done}
						<button class="nv-btn main" onclick={() => (jogo.sel = jogo.controlled.find((h) => !h.done)?.id ?? '')}>Ir para {heroName(jogo.controlled.find((h) => !h.done)?.id)}</button>
					{:else}
						{#if town}
							<button class="nv-btn main" disabled={jogo.locked} onclick={() => jogo.open({ kind: 'vila', hero: me.id })}>Entrar na vila</button>
						{:else if enterable}
							<button class="nv-btn main" disabled={jogo.locked} onclick={() => jogo.act({ type: 'enter', hero: me.id })}>Entrar</button>
						{/if}
						{#if !town && !enterable && me.steps === 0 && !me.marched}
							{#if !next}<button class="nv-btn side" disabled={jogo.locked} onclick={() => jogo.open({ kind: 'marchar' })}>Marchar mais</button>{/if}
						{/if}
						{#if next}<button class="nv-btn main" onclick={() => turnTo(next)}><Retrato id={next.id} size={26} />Ir para {heroName(next.id)}</button>{/if}
						<button class="nv-btn" class:main={!town && !enterable && !next} class:side={town || enterable || next} disabled={jogo.locked} onclick={end}><Glifo nome="lua" size={18} />{town || enterable || next ? 'Acampar' : 'Encerrar o dia'}</button>
					{/if}
				</div>
			{/if}
		</div>
	</div>

	<aside>
		<section><h2>Alforje</h2><Alforje /></section>
		<section><h2>Diário</h2><Diario /></section>
	</aside>
</div>

{#if jogo.sheet?.kind === 'marchar' && me && march}
	<Folha title="Marcha forçada" onclose={jogo.close}>
		<p class="ask">{heroName(me.id)} tenta andar mais um pouco: 2 slots de <Termo id="vigor">Vigor</Termo>, a {me.march}% cada. Cada acerto dá 1 passo. Sem nenhum acerto, perde 3 de vida ({me.hp} de {me.max} agora).</p>
		<p class="ask nv-muted">Só uma vez por dia.</p>
		{#snippet foot()}
			<button class="nv-btn main" disabled={jogo.locked} onclick={() => (jogo.close(), jogo.act({ type: 'march', hero: me.id }))}>Marchar</button>
			<button class="nv-btn" onclick={jogo.close}>Agora não</button>
		{/snippet}
	</Folha>
{:else if busy}
	<Lugar hero={busy} onclose={() => (watching = '')} />
{:else if jogo.sheet?.kind === 'vila'}
	<Vila heroId={jogo.sheet.hero} />
{:else if jogo.sheet?.kind === 'encerrar' && me}
	<Folha title={last ? 'O passo fecha hoje' : 'Encerrar o dia?'} onclose={jogo.close}>
		{@const left = camping.filter((h) => h.steps > 0)}
		{#if last}<p class="ask"><b>Quando todos dormirem, a neve fecha o passo e a jornada acaba.</b> O Sino ainda não tocou.</p>{/if}
		{#if left.length}<p class="ask">{stepsLeft(left)}. {last ? 'Não há amanhã para guardar passo.' : 'Passo que sobra não fica para amanhã.'}</p>{/if}
		{#if !last}<ul class="ask">{#each camping as h (h.id)}<li><Retrato id={h.id} size={28} /><span><b>{heroName(h.id)}</b> {h.night}</span></li>{/each}</ul>
		<p class="ask nv-muted">Isso é o que cada um ganha dormindo onde está. Perto de um aliado (até 1 hexágono), 1 Brasa; junto a um fogo, todas.</p>{/if}
		{#if march}<button class="nv-btn" disabled={jogo.locked} onclick={() => (jogo.close(), jogo.act({ type: 'march', hero: me.id }))}><span>Marcha forçada de {heroName(me.id)}<small>{me.march}% por slot, 2 slots: +1 passo por acerto. Sem acerto, −3 de vida.</small></span></button>{/if}
		{#snippet foot()}
			<button class="nv-btn main" disabled={jogo.locked} onclick={() => camp(true)}>{jogo.controlled.length > 1 ? 'Todos acampam' : 'Acampar'}</button>
			{#if jogo.controlled.length > 1 && !me.done}<button class="nv-btn" disabled={jogo.locked} onclick={() => camp(false)}>Só {heroName(me.id)} acampa</button>{/if}
			{#if last}<button class="nv-btn" onclick={jogo.close}>Ainda não</button>{/if}
		{/snippet}
	</Folha>
{/if}

<style>
	.road,
	.board {
		flex: 1;
		min-height: 0;
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	aside {
		display: none;
	}
	.sky {
		padding: 0 14px 6px;
		border-bottom: 1px solid var(--nv-line);
	}
	.purse {
		display: flex;
		align-items: center;
		gap: 12px;
		flex-wrap: wrap;
		row-gap: 4px;
		min-height: 24px;
		font-size: 13px;
	}
	.res {
		position: relative;
		padding: 0;
		border: 0;
		background: none;
		font-size: inherit;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	.res::after {
		content: '';
		position: absolute;
		inset: -10px -6px;
	}
	.season {
		color: var(--nv-ink-2);
		white-space: nowrap;
	}
	.omen {
		display: inline-flex;
		align-items: center;
		gap: 3px;
		padding: 2px 8px;
		border: 0;
		border-radius: 10px;
		background: #5a4d7a;
		color: #fff;
		font-size: 12px;
		font-weight: 600;
		white-space: nowrap;
		position: relative;
	}
	.omen::after {
		content: '';
		position: absolute;
		inset: -10px 0;
	}
	.map {
		position: relative;
		flex: 1;
		min-height: 120px;
	}
	.goal {
		position: absolute;
		left: 10px;
		right: 10px;
		bottom: 8px;
		z-index: 4;
		display: flex;
		align-items: center;
		gap: 10px;
		max-width: 460px;
		margin: 0 auto;
		padding: 8px 12px;
		border: 1px solid var(--nv-ink);
		border-radius: 12px;
		background: var(--nv-paper);
		box-shadow: 0 4px 16px rgba(40, 38, 48, 0.22);
	}
	.goal.above {
		top: 8px;
		bottom: auto;
	}
	.goal b {
		display: block;
		font: 600 18px/1.1 var(--nv-serif);
	}
	.goal small {
		font-size: 13px;
		line-height: 1.3;
		color: var(--nv-ink-2);
	}
	.goal em {
		font-style: normal;
		font-weight: 700;
		color: #8a3d35;
	}
	.bar {
		padding: 8px 10px calc(8px + var(--safe-bottom));
		border-top: 1px solid var(--nv-line);
		background: var(--nv-paper);
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.party {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 6px;
	}
	.acts {
		display: flex;
		gap: 8px;
		min-height: 48px;
	}
	.acts .nv-btn {
		padding-inline: 8px;
	}
	.acts .main {
		flex: 1.6;
	}
	.acts .side {
		flex: 1;
	}
	.icon {
		position: relative;
		flex: none;
		width: 48px;
		padding: 0;
	}
	.icon i {
		position: absolute;
		right: 3px;
		top: 3px;
		min-width: 16px;
		padding: 0 3px;
		border-radius: 8px;
		background: var(--nv-ink);
		color: var(--nv-paper);
		font: 700 11px/16px var(--sans);
	}
	.side small {
		display: block;
		font-size: 11px;
		font-weight: 500;
	}
	.state {
		flex: 1;
		margin: 0;
		display: grid;
		place-items: center;
		text-align: center;
		font-size: 14px;
		font-weight: 600;
	}
	.ask {
		margin: 0;
		line-height: 1.45;
	}
	ul.ask {
		padding: 0;
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	ul.ask li {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	h2 {
		margin: 0 0 8px;
		font: 600 21px/1.2 var(--nv-serif);
	}
	/* A phone on its side: the map gets one half, everything else the other. */
	@media (min-width: 560px) and (max-width: 899px) and (max-height: 500px) {
		.board {
			display: grid;
			grid-template: auto 1fr / 1fr 1fr;
		}
		.map {
			grid-area: 1 / 2 / 3 / 3;
		}
		.bar {
			align-self: end;
			border-top: 0;
		}
	}
	@media (min-width: 900px) {
		.road {
			flex-direction: row;
			justify-content: center;
			gap: 24px;
			padding: 0 24px 16px;
		}
		.board {
			flex: 0 1 640px;
			border: 1px solid var(--nv-line);
			border-radius: 16px;
			overflow: hidden;
		}
		.sky {
			padding-top: 6px;
		}
		aside {
			display: flex;
			flex-direction: column;
			gap: 18px;
			flex: 0 1 440px;
			min-height: 0;
			overflow-y: auto;
			padding: 6px 4px 16px;
		}
		aside section {
			display: flex;
			flex-direction: column;
			gap: 8px;
		}
		.only-phone {
			display: none;
		}
	}
</style>
