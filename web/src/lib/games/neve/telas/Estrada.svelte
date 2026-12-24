<script lang="ts">
	// The road: the map in the middle, the ice's clock on top, the company at the bottom. A day is
	// one turn for each hero, the fastest first: four steps and one action. Then it is the ice's.
	import { untrack } from 'svelte';
	import { fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Item from '../art/Item.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { broken, heroName, item, join, seasonName } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import Calendario from '../mapa/Calendario.svelte';
	import Mapa from '../mapa/Mapa.svelte';
	import Alforje from '../partes/Alforje.svelte';
	import CartaoHeroi from '../partes/CartaoHeroi.svelte';
	import Desgaste from '../partes/Desgaste.svelte';
	import Diario from '../partes/Diario.svelte';
	import Dica from '../partes/Dica.svelte';
	import Folha from '../partes/Folha.svelte';
	import PorOutro from '../partes/PorOutro.svelte';
	import Termo from '../partes/Termo.svelte';
	import type { Thing } from '../types';
	import Lugar from './Lugar.svelte';
	import Vila from './Vila.svelte';

	const jogo = useJogo();
	const v = $derived(jogo.v);
	const me = $derived(jogo.current);
	/** Whose turn it is, and whether it is the turn of whoever is chosen here. */
	const actor = $derived(jogo.hero(v.turn));
	const now = $derived(!!me && jogo.onTurn(me.id));

	// The season's colors: the ground, the green, the water, the shade, the rock and its top.
	const palettes: Record<string, Record<string, string>> = {
		dourado: { chao: '#e8cd8b', mato: '#8e9b6b', agua: '#a9cfe0', sombra: '#b8923f', rocha: '#b3a792', topo: '#d3c8b2', traco: '#5e5a4a' },
		folhas: { chao: '#dfbd88', mato: '#c0703f', agua: '#b5c9d1', sombra: '#8c4a2f', rocha: '#a89a88', topo: '#cbbda6', traco: '#5a3f33' },
		geada: { chao: '#d3cdb7', mato: '#9a9370', agua: '#c0d2d6', sombra: '#6e8582', rocha: '#a3a9a8', topo: '#e6eaea', traco: '#55625f' },
		neve: { chao: '#d9d6c6', mato: '#7f8a78', agua: '#b5c9d8', sombra: '#7d8f98', rocha: '#a9b0b5', topo: '#f2f5f6', traco: '#4f5b62' }
	};

	let map = $state<Mapa>();
	// What floats over the map, so that it keeps what matters in what is left.
	let over = $state(0);
	let under = $state(0);
	let side = $state(0);
	let target = $state<{ x: number; y: number } | null>(null);
	let together = $state(true);
	let watching = $state('');

	const at = $derived(me && v.map?.places.find((p) => p.x === me.x && p.y === me.y));
	const goal = $derived(target && v.map?.places.find((p) => p.x === target!.x && p.y === target!.y));
	const tile = $derived(target && v.map?.tiles.find((t) => t.x === target!.x && t.y === target!.y));
	const step = $derived(target && now && me ? v.reach[me.id]?.find((s) => s.x === target!.x && s.y === target!.y) : undefined);
	const foes = $derived(goal && !goal.done && goal.kind !== 'vila' ? (goal.foes ?? []) : []);
	/** This person's other heroes, who can walk along before their own turn comes. */
	const others = $derived(me ? v.heroes.filter((h) => h.owner === me.owner && h.id !== me.id && !h.done && !h.roll && h.steps > 0) : []);
	const town = $derived(me && v.towns.find((t) => t.heroes.includes(me.id)));
	const enterable = $derived(!!me && !!at && !at.done && ['evento', 'marco', 'sitio', 'vestigio'].includes(at.kind));
	/** Heroes of this person's who still have their turn today, besides the one playing it. */
	const later = $derived(me ? jogo.controlled.filter((h) => h.id !== me.id && !h.done && h.owner === me.owner) : []);
	/** Somebody else's heroes still have theirs. */
	const elsewhere = $derived(v.heroes.some((h) => h.owner !== me?.owner && !h.done));
	/** They walked along and have nowhere left to go: the day can end for all at once. */
	const spent = $derived(later.length > 0 && later.every((h) => h.steps === 0 && !h.busy && !h.roll));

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
		jogo.said = step ? `Destino: ${goal?.name ?? ground[tile?.t ?? '']}, ${steps(step.cost)}. Enter de novo para ${foes.length ? 'encarar' : 'ir'}, Esc para desistir.` : now ? 'Fora de alcance hoje.' : `Agora é a vez de ${heroName(v.turn)}.`;
	}
	async function go() {
		if (!me || !target) return;
		const { x, y } = target;
		target = null;
		await jogo.act({ type: 'move', hero: me.id, x, y, with: together && others.length > 0 });
	}
	/** Nobody else plays this journey: there is no one to point things out to. */
	const alone = $derived(new Set(v.heroes.map((h) => h.owner)).size < 2);
	/** What is picked is right next to whoever is chosen. */
	const beside = $derived.by(() => {
		if (!me || !target) return false;
		const s = me.y & 1;
		return [[-1, 0], [1, 0], [s - 1, 1], [s, 1], [s - 1, -1], [s, -1]].some(([dx, dy]) => target!.x === me.x + dx && target!.y === me.y + dy);
	});
	/** Out of turn, a place can still be pointed at: the others see the flag. */
	const flagged = $derived(!!me?.goal && !!target && me.goal.x === target.x && me.goal.y === target.y);
	async function flag() {
		if (!me || !target) return;
		const { x, y } = target;
		target = null;
		await jogo.act({ type: 'goal', hero: me.id, x, y });
	}
	/** The ice gets home tonight: ending the day may end the journey. */
	const last = $derived(v.ice.days <= 1);
	/** Nothing was done yet with this turn: it is worth asking. */
	const untouched = $derived(!!me && me.steps === me.max_steps && !me.acted);
	function end() {
		if (last || untouched || (me && !me.acted && (enterable || (town?.frozen ?? false)))) jogo.open({ kind: 'encerrar' });
		else pass(spent);
	}
	async function pass(all: boolean) {
		jogo.close();
		if (me) await jogo.act({ type: 'end_day', hero: me.id, all, day: v.day });
	}
	/** Another of this person's goes first: whoever has the turn waits, as many times as it takes. */
	async function first(id: string) {
		for (let i = 0; i < 2 && v.turn && v.turn !== id && jogo.can(v.turn); i++) if (!(await jogo.act({ type: 'wait', hero: v.turn }))) return;
		jogo.sel = id;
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
	const ground: Record<string, string> = { estrada: 'Estrada', campo: 'Campo', floresta: 'Floresta', charco: 'Charco', encosta: 'Encosta', neve_funda: 'Neve funda', agua: 'Água', penhasco: 'Penhasco' };
	const who = $derived(me ? (others.length + 1 === v.heroes.length ? 'Os três' : join([me, ...others].map((h) => heroName(h.id)))) : '');
	/** The one hint for now, if any. */
	const hint = $derived.by((): 'mover' | 'turno' | 'acao' | 'noite' | '' => {
		if (!me || me.busy || jogo.held || jogo.sheet || jogo.scene) return '';
		if (!now) return v.day <= 2 ? 'turno' : '';
		if (me.steps === me.max_steps && v.day <= 2) return target ? '' : 'mover';
		if (me.steps > 0) return '';
		return !me.acted ? 'acao' : v.day <= 2 ? 'noite' : '';
	});
	const stepsOf = (list: typeof later) => {
		const idle = list.filter((h) => h.steps > 0 || !h.acted);
		return idle.length ? `${join(idle.map((h) => heroName(h.id)))} ainda ${idle.length > 1 ? 'têm' : 'tem'} o próprio turno.` : '';
	};
	const steps = (n: number) => (n === 1 ? '1 passo' : `${n} passos`);

	// ---- The turn's action ----
	const kits = $derived(v.bag.filter((t) => t.item === 'kit_de_reparo').length);
	/** What a repair kit could help: on the heroes first, then in the bag. */
	const worn = $derived(
		[...v.heroes.flatMap((h) => [h.weapon, h.shield, h.outfit].map((t) => ({ t, who: heroName(h.id) }))), ...v.bag.map((t) => ({ t, who: 'no alforje' }))].filter(
			(o): o is { t: Thing; who: string } => !!o.t?.max && o.t.dur < o.t.max
		)
	);
	const canMarch = $derived(!!me && me.steps === 0);
	/** Somebody who is away left a roll hanging: nothing moves on until it is answered. */
	const stuck = $derived(v.heroes.find((h) => h.roll && !jogo.can(h.id)));
	const waits = $derived(v.queue.slice(v.queue.indexOf(v.turn ?? '') + 1).some((id) => !jogo.hero(id)?.done));
	/** On a computer: 1 to 3 choose a hero, E goes into the place, A opens the actions, P passes. */
	function onkeydown(e: KeyboardEvent) {
		if (jogo.sheet || jogo.scene || busy || e.ctrlKey || e.metaKey || e.altKey || (e.target as Element).closest?.('input, textarea')) return;
		const k = e.key.toLowerCase();
		if (k === 'escape') target = null;
		else if (/^[123]$/.test(k) && v.heroes[+k - 1]) card(v.heroes[+k - 1].id);
		else if (!now || !me || jogo.locked) return;
		else if (k === 'e' && town) jogo.open({ kind: 'vila', hero: me.id });
		else if (k === 'e' && enterable) jogo.act({ type: 'enter', hero: me.id });
		else if (k === 'a') jogo.open({ kind: 'acoes' });
		else if (k === 'p') end();
	}
	const doing = (action: { type: string } & Record<string, unknown>) => (jogo.close(), jogo.act({ ...action, hero: me?.id }));
</script>

<svelte:window {onkeydown} />

<div class="road">
	<div class="board" style="--dica-top: {over + 4}px">
		<div class="map">
			<Mapa bind:this={map} top={over} bottom={under} {side} storm={jogo.snowing} {target} onpick={pick} ongo={() => step && go()} colors={palettes[v.season] ?? palettes.dourado} />
			{#if target && (goal || tile)}
				<div class="goal nv-plaque nv-paper" class:above style={above ? `top: ${over + 6}px` : `bottom: ${under + 8}px`} in:fly={{ y: 10, duration: ms(150) }}>
					{#if goal?.foes?.length && !goal.done}<Retrato tipo="inimigo" id={goal.foes[0].def} size={40} ring="#b5524a" />{/if}
					<div>
						<b>{goal ? goal.name : ground[tile?.t ?? '']}</b>
						<small>
							{#if foes.length}{#each foes as f, i (i)}<span class="foe">{f.name}<span>nível {f.level} · {f.hp} de vida</span></span>{/each}{#if goal?.roams}Anda à noite.{/if}{:else}{goal?.text ?? (tile?.cost ? `Custa ${steps(tile.cost)} para entrar.` : 'Ninguém passa por aqui.')}{/if}
							{#if tile?.ice}<em class="cold">Dentro do gelo.</em>{/if}
							{#if now && me && !step && tile?.cost}<em>{beside && tile.cost > me.steps ? `Precisa de ${steps(tile.cost)}, e ${heroName(me.id)} tem ${me.steps || 'nenhum'}.` : 'Longe demais para hoje.'}</em>{/if}
						</small>
					</div>
				</div>
			{/if}
		</div>

		<div class="top" bind:clientHeight={over}>
			<div class="days nv-wood nv-plaque"><Calendario /></div>
			<div class="purse">
				<button class="res nv-wood" onclick={() => (jogo.term = 'vela')} aria-label="{v.candles === 1 ? '1 Vela' : `${v.candles} Velas`}. O que é?"><Glifo nome="vela" size={19} />{v.candles}</button>
				<button class="res nv-wood" onclick={() => (jogo.term = 'ouro')} aria-label="{v.purse} de ouro. Para que serve?"><Glifo nome="ouro" size={18} />{v.purse}</button>
				<span class="season">{seasonName[v.season]}</span>
				{#each v.omens as o (o.name)}<button class="res omen" onclick={() => jogo.open({ kind: 'calendario' })}><Glifo nome="sineta" size={15} />{o.name}</button>{/each}
			</div>
		</div>

		{#if hint}{#key hint}<Dica id={hint} hero={hint === 'turno' ? v.turn : me?.id} />{/key}{/if}
		<div class="bar" bind:clientHeight={under}>
			<div class="party">{#each v.heroes as h (h.id)}<CartaoHeroi hero={h} onpick={() => card(h.id)} />{/each}</div>
			{#if target && step && me}
				<div class="acts">
					{#if others.length}
						<button class="nv-btn side" class:on={together} aria-pressed={together} onclick={() => (together = !together)}><span><small>Quem vai: trocar</small>{together ? who : `Só ${heroName(me.id)}`}</span></button>
					{:else}<button class="nv-btn side" onclick={() => (target = null)}>Cancelar</button>{/if}
					<button class="nv-btn main" disabled={jogo.locked} onclick={go}><Glifo nome={foes.length ? 'lutar' : 'passo'} size={18} />{foes.length ? 'Encarar' : 'Ir'} ({steps(step.cost)})</button>
				</div>
			{:else if target && me && tile?.cost}
				<div class="acts">
					<button class="nv-btn side" onclick={() => (target = null)}>{alone ? 'Voltar' : 'Cancelar'}</button>
					{#if !alone}<button class="nv-btn main" disabled={jogo.locked} onclick={flag}><span>{flagged ? 'Tirar a bandeira' : 'Marcar no mapa'}<small>{flagged ? 'ninguém mais a vê' : 'todos veem aonde você quer ir'}</small></span></button>{/if}
				</div>
			{:else}
				{#if me && (stuck || !now)}<PorOutro hero={stuck ?? actor} />{/if}
				<div class="acts">
					<button class="bag nv-wood only-phone" onclick={() => jogo.open({ kind: 'alforje' })} aria-label="Alforje, {v.bag_used} de {v.bag_size} lugares"><Glifo nome="alforje" size={22} /><i class:full={v.bag_used >= v.bag_size}>{v.bag_used}</i></button>
					{#if !me}
						<p class="state">Só assistindo.</p>
					{:else if now}
						<button class="bag nv-wood" class:free={!me.acted} title="Ações do turno (A)" disabled={jogo.locked} onclick={() => jogo.open({ kind: 'acoes' })} aria-label="Ações do turno: {me.acted ? 'a ação já foi usada' : '1 livre'}"><Glifo nome="fogo" size={24} />{#if !me.acted}<i>1</i>{/if}</button>
						{#if town}
							<button class="nv-btn main" title="Entrar (E)" disabled={jogo.locked} onclick={() => jogo.open({ kind: 'vila', hero: me.id })}>{town.frozen ? 'Libertar a vila' : 'Entrar na vila'}</button>
						{:else if enterable}
							<button class="nv-btn main" title="Ver de perto (E)" disabled={jogo.locked} onclick={() => jogo.act({ type: 'enter', hero: me.id })}>{at?.kind === 'vestigio' ? 'Vasculhar' : 'Ver de perto'}</button>
						{/if}
						<button class="nv-btn" class:main={!town && !enterable && !me.steps} class:side={town || enterable || me.steps > 0} title="Passar a vez (P)" disabled={jogo.locked} onclick={end}><Glifo nome="lua" size={18} />{(later.length && !spent) || elsewhere ? 'Passar a vez' : 'Encerrar o dia'}</button>
					{:else}
						{#if town && !town.frozen && me.rested !== 'inn'}<button class="nv-btn side" onclick={() => jogo.open({ kind: 'vila', hero: me.id })}>Vila</button>{/if}
						{#if actor && jogo.can(actor.id) && !me.done && !me.roll}<button class="nv-btn side" disabled={jogo.locked} onclick={() => first(me.id)}><span>{heroName(me.id)} antes<small>troca a ordem</small></span></button>{/if}
						{#if actor && jogo.can(actor.id)}<button class="nv-btn main" onclick={() => ((jogo.sel = actor.id), map?.show(actor.x, actor.y))}><Retrato id={actor.id} size={26} />Vez de {heroName(actor.id)}</button>
						{:else}<p class="state">{actor ? `Vez de ${heroName(actor.id)}, com ${jogo.waited(actor.owner)}` : 'É a vez do gelo'}</p>{/if}
					{/if}
				</div>
			{/if}
		</div>
	</div>

	<aside bind:offsetWidth={side}>
		<section><h2 class="nv-wood">Alforje</h2><div><Alforje /></div></section>
		<section><h2 class="nv-wood">Diário</h2><div><Diario /></div></section>
	</aside>
</div>

{#if busy}
	<Lugar hero={busy} onclose={() => (watching = '')} />
{:else if jogo.sheet?.kind === 'vila'}
	<Vila heroId={jogo.sheet.hero} />
{:else if jogo.sheet?.kind === 'acoes' && me && now}
	<Folha title="O turno de {heroName(me.id)}" onclose={jogo.close}>
		<p class="ask">{me.acted ? 'A ação deste turno já foi usada.' : 'Cada turno tem 1 ação. Decidir num lugar do mapa também conta. Quem encerra sem usar descansa melhor.'}</p>
		<button class="nv-row" disabled={jogo.locked || me.acted} onclick={() => doing({ type: 'ambush' })}>
			<Glifo nome="emboscar" size={26} /><span class="grow"><b>Ficar de tocaia</b><small>Encerra o turno. Se algo encontrar alguém daqui esta noite, vocês atacam primeiro, com +20%.</small></span>
		</button>
		<button class="nv-row" disabled={jogo.locked || me.acted || !canMarch} onclick={() => doing({ type: 'march' })}>
			<Glifo nome="marcha" size={26} /><span class="grow"><b>Marcha forçada</b><small>{canMarch ? `2 slots de Vigor, ${me.march}% cada: +1 passo por acerto. Sem nenhum, −3 de vida.` : 'Só quando os passos acabam.'}</small></span>
		</button>
		<button class="nv-row" disabled={jogo.locked || me.acted || !kits || !worn.length} onclick={() => jogo.open({ kind: 'consertar', hero: me.id })}>
			<Item id="kit_de_reparo" size={26} /><span class="grow"><b>Usar um Kit de Reparo</b><small>{!kits ? 'Não há nenhum no alforje.' : !worn.length ? 'Está tudo inteiro.' : `Devolve metade do uso a uma peça. ${kits === 1 ? '1 no alforje' : `${kits} no alforje`}.`}</small></span>
		</button>
		<button class="nv-row" disabled={jogo.locked || !waits} onclick={() => doing({ type: 'wait' })}>
			<Glifo nome="esperar" size={26} /><span class="grow"><b>Deixar o próximo ir antes</b><small>{waits ? 'A vez volta depois, com os passos e a ação que sobraram.' : `${heroName(me.id)} é quem falta hoje.`}</small></span>
		</button>
		{#if later.length}
			<button class="nv-row" disabled={jogo.locked} onclick={() => (spent ? pass(false) : jogo.open({ kind: 'encerrar', all: true }))}>
				<Glifo nome="lua" size={26} /><span class="grow"><b>{spent ? `Passar só a vez de ${heroName(me.id)}` : 'Encerrar o dia de todos'}</b><small>{spent ? `${join(later.map((h) => heroName(h.id)))} ainda ${later.length > 1 ? 'têm' : 'tem'} a própria ação.` : `${join([me, ...later].map((h) => heroName(h.id)))} dormem onde estão.`}</small></span>
			</button>
		{/if}
		<p class="ask nv-muted">Se {heroName(me.id)} dormir aqui: {me.night}.</p>
	</Folha>
{:else if jogo.sheet?.kind === 'consertar' && me}
	<Folha title="Kit de Reparo" onclose={jogo.close}>
		<p class="ask nv-muted">Gasta 1 kit e a ação de {heroName(me.id)}.</p>
		{#each worn.toSorted((a, b) => a.t.dur / a.t.max! - b.t.dur / b.t.max!) as { t, who: where } (t.uid)}
			<button class="nv-row" disabled={jogo.locked || me.acted} onclick={() => doing({ type: 'use', item: 'kit_de_reparo', uid: t.uid })}>
				<Item id={t.item} size={26} /><span class="grow"><b>{item(t.item).name}</b><small>{where}{broken(t) ? ', quebrado' : ''}</small><Desgaste thing={t} words /></span><span class="more">+{Math.min(Math.ceil(t.max! / 2), t.max! - t.dur)}</span>
			</button>
		{/each}
	</Folha>
{:else if jogo.sheet?.kind === 'encerrar' && me}
	{@const all = spent || !!jogo.sheet.all}
	<Folha title={last ? 'O gelo chega esta noite' : (later.length && !all) || (elsewhere && !later.length) ? 'Passar a vez?' : 'Encerrar o dia?'} onclose={jogo.close}>
		{#if last}<p class="ask"><b>Quando todos dormirem, o gelo entra em Trigal-de-Baixo e a jornada acaba.</b></p>{/if}
		{#if all && stepsOf(later)}<p class="ask">{stepsOf(later)} O que sobra não fica para amanhã.</p>{/if}
		{#if untouched}<p class="ask">{heroName(me.id)} ainda não andou nem agiu hoje. O que sobra não fica para amanhã.</p>
		{:else if !me.acted && (enterable || town?.frozen)}<p class="ask">{at?.name} ainda espera uma decisão, e {heroName(me.id)} tem a ação livre.</p>{/if}
		{#if !last}<ul class="ask">{#each all || later.length === 0 ? [me, ...later] : [me] as h (h.id)}<li><Retrato id={h.id} size={28} /><span><b>{heroName(h.id)}</b> {h.night}</span></li>{/each}</ul>
		<p class="ask nv-muted">É o que cada um ganha dormindo onde está. Perto de um aliado, 1 <Termo id="brasa">Brasa</Termo>; junto a um fogo, todas.</p>{/if}
		{#snippet foot()}
			<button class="nv-btn main" disabled={jogo.locked} onclick={() => pass(all)}>{(later.length && !all) || (elsewhere && !later.length) ? 'Passar a vez' : all && later.length ? (elsewhere ? 'Encerrar o dia dos meus' : 'Encerrar o dia de todos') : 'Encerrar o dia'}</button>
			<button class="nv-btn" onclick={jogo.close}>Ainda não</button>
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
	/* The world takes the whole screen; everything else floats over it. */
	.board {
		position: relative;
	}
	.map {
		position: absolute;
		inset: 0;
	}
	/* The paper darkens under what floats: it reads over any ground. */
	.map::after {
		content: '';
		position: absolute;
		inset: 0;
		z-index: 2;
		background:
			linear-gradient(rgba(38, 24, 17, 0.5), transparent min(150px, 28%)),
			linear-gradient(transparent calc(100% - min(270px, 45%)), rgba(38, 24, 17, 0.62));
		pointer-events: none;
	}
	/* As tall as all that hangs from the top, the notch included: the map and the cards go by it. */
	.top {
		display: flex;
		flex-direction: column;
		padding-top: calc(8px + var(--safe-top));
	}
	.days {
		z-index: 4;
		width: min(100% - 128px, 420px);
		margin: 0 auto;
		padding: 5px 14px 7px;
		container-type: inline-size;
		animation: drop 0.4s 0.1s cubic-bezier(0.2, 1.2, 0.4, 1) backwards;
	}
	@keyframes drop {
		from {
			transform: translateY(-120%);
		}
	}
	.purse {
		z-index: 3;
		display: flex;
		justify-content: center;
		flex-wrap: wrap;
		gap: 5px;
		margin-top: 4px;
		padding: 0 60px;
		pointer-events: none;
	}
	/* Small tags hanging from the plaque. */
	.res {
		position: relative;
		height: 27px;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 0 10px 0 7px;
		border: 1.5px solid #b98a42;
		border-radius: 4px 4px 12px 12px;
		box-shadow: 0 3px 5px rgba(20, 12, 9, 0.45);
		font-size: 16px;
		font-weight: 800;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
		pointer-events: auto;
	}
	.res::after {
		content: '';
		position: absolute;
		inset: -8px -2px -10px;
	}
	.season {
		position: absolute;
		clip-path: inset(50%);
	}
	.omen {
		border-color: #c4a4e8;
		background: #4a3c68;
		color: #fff;
		font-size: 14.5px;
	}
	.goal:global(.nv-plaque) {
		position: absolute;
		left: 14px;
		right: 14px;
		z-index: 4;
		display: flex;
		align-items: center;
		gap: 14px;
		max-width: 460px;
		margin: 0 auto;
		padding: 11px 18px 12px;
	}
	.goal b {
		display: block;
		font: 700 21px/1.05 var(--nv-serif);
	}
	.goal small {
		font-size: 15px;
		line-height: 1.25;
		color: var(--nv-ink-2);
	}
	.goal .foe {
		display: flex;
		justify-content: space-between;
		gap: 14px;
		color: var(--nv-ink);
		font-weight: 600;
	}
	.goal .foe span {
		color: var(--nv-ink-2);
		font-weight: 500;
		white-space: nowrap;
	}
	.goal > div {
		flex: 1;
		min-width: 0;
	}
	.goal em {
		font-style: normal;
		font-weight: 800;
		color: #8a3d35;
	}
	/* Where the place is told, the map's own buttons aren't needed. */
	.map:has(.goal:not(.above)) :global(.lens) {
		visibility: hidden;
	}
	.bar {
		position: relative;
		z-index: 4;
		margin-top: auto;
		padding: 0 8px calc(8px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
		pointer-events: none;
		animation: rise 0.4s 0.1s cubic-bezier(0.2, 1.1, 0.4, 1) backwards;
	}
	.bar > * {
		width: 100%;
		max-width: 560px;
		margin-inline: auto;
	}
	.bar :global(button) {
		pointer-events: auto;
	}
	@keyframes rise {
		from {
			transform: translateY(70%);
			opacity: 0;
		}
	}
	.party {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 7px;
	}
	.acts {
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 54px;
	}
	.acts .nv-btn {
		min-height: 54px;
		padding-inline: 10px;
	}
	/* Over the world, a second choice is of wood. */
	.acts .side:not(.on) {
		--nv-side: url(/games/neve/ui/botao-madeira.svg);
		color: #f6e9cd;
	}
	.acts .main {
		flex: 1.6;
	}
	.acts .side {
		flex: 1;
	}
	.bag {
		position: relative;
		flex: none;
		width: 52px;
		height: 52px;
		display: grid;
		place-items: center;
		padding: 0;
		border: 2.5px solid #b98a42;
		border-radius: 50%;
		box-shadow:
			inset 0 0 0 1.5px #1d120d,
			inset 0 0 0 2.5px rgba(241, 208, 138, 0.35),
			0 4px 8px rgba(20, 12, 9, 0.5);
	}
	/* The turn's action is still there to use. */
	.bag.free {
		border-color: #f1d08a;
		box-shadow:
			inset 0 0 0 1.5px #1d120d,
			0 0 12px 2px rgba(255, 170, 80, 0.55),
			0 4px 8px rgba(20, 12, 9, 0.5);
	}
	.bag:active {
		translate: 0 2px;
	}
	.bag i {
		position: absolute;
		right: -5px;
		top: -4px;
		min-width: 21px;
		padding: 0 4px;
		border-radius: 11px;
		background: #f1d08a;
		box-shadow: 0 0 0 1.5px #20140f;
		color: #2b1f1a;
		font: 800 13.5px/21px var(--sans);
	}
	.more {
		font-weight: 800;
		color: var(--nv-good);
	}
	.goal .cold {
		color: #33658f;
	}
	.bag i.full {
		background: #c4521f;
		color: #fff;
	}
	.side small,
	.main small {
		display: block;
		font-size: 12.5px;
		font-weight: 500;
	}
	.state {
		flex: 1;
		margin: 0;
		padding: 8px 14px;
		display: grid;
		place-items: center;
		border-radius: 6px;
		background: rgba(29, 18, 13, 0.82);
		color: #f6e9cd;
		text-align: center;
		font-size: 16.5px;
		font-weight: 700;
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
		gap: 13px;
	}
	ul.ask li {
		display: flex;
		align-items: center;
		gap: 13px;
		padding-left: 4px;
	}
	/* A phone on its side: everything but the map goes to its left. */
	@media (min-width: 560px) and (max-width: 899px) and (max-height: 500px) {
		.days,
		.purse {
			align-self: flex-start;
			width: 44%;
			margin-left: 62px;
			padding-inline: 14px;
		}
		.purse {
			justify-content: flex-start;
			padding: 0;
		}
		.bar {
			width: 52%;
		}
	}
	@media (min-width: 900px) {
		/* What floats keeps to the middle of what the bags leave free. */
		.days,
		.purse,
		.bar {
			margin-right: calc(min(400px, 27vw) + 18px);
		}
		.top {
			padding-top: 12px;
		}
		.days {
			align-self: center;
			margin-left: 0;
		}
		aside {
			position: absolute;
			z-index: 4;
			top: 74px;
			right: 18px;
			bottom: 18px;
			width: min(400px, 27vw);
			display: flex;
			flex-direction: column;
			gap: 16px;
			pointer-events: none;
		}
		aside section {
			min-height: 0;
			display: flex;
			flex-direction: column;
			border: 2.5px solid #b98a42;
			border-radius: 8px;
			overflow: hidden;
			background: #f7efdd url(/games/neve/ui/pergaminho.webp) 0 0 / 300px;
			box-shadow: 0 8px 22px rgba(20, 12, 9, 0.45);
			pointer-events: auto;
		}
		aside section:first-child {
			max-height: calc(100% - 160px);
		}
		aside section > div {
			min-height: 0;
			overflow-y: auto;
			padding: 12px 14px 14px;
			display: flex;
			flex-direction: column;
			gap: 8px;
		}
		h2 {
			margin: 0;
			padding: 6px 14px;
			border-bottom: 2.5px solid #b98a42;
			font: 700 22px/1.2 var(--nv-serif);
			color: #f8d894;
		}
		.only-phone {
			display: none;
		}
	}
</style>
