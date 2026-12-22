<script lang="ts">
	// A fight: the round's order on top, the creatures with what they mean to do, the heroes
	// facing them, and what the hero whose turn it is can do, odds and damage included,
	// before anything is rolled.
	import Cena from '../art/Cena.svelte';
	import Figura from '../art/Figura.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Item from '../art/Item.svelte';
	import { pintada } from '../art/pintadas';
	import Retrato from '../art/Retrato.svelte';
	import { atLeast, glyphOf, heroName, inName, item, statusDef } from '../dados';
	import { heroKey, useJogo } from '../jogo.svelte';
	import Brasas from '../partes/Brasas.svelte';
	import CartaoInimigo from '../partes/CartaoInimigo.svelte';
	import Estados from '../partes/Estados.svelte';
	import Fila from '../partes/Fila.svelte';
	import Folha from '../partes/Folha.svelte';
	import PorOutro from '../partes/PorOutro.svelte';
	import { arrows } from '../partes/teclas';
	import Vida from '../partes/Vida.svelte';
	import type { Foe, Hero } from '../types';

	const jogo = useJogo();
	const v = $derived(jogo.v);
	const f = $derived(v.fight!);
	const actor = $derived(jogo.hero(f.acting));
	const acts = $derived(f.acts);
	const mine = $derived(!!actor && !!acts && jogo.can(actor.id) && !jogo.held && !actor.roll);
	const inside = $derived(jogo.controlled.some((h) => f.heroes.includes(h.id)));
	const ran = $derived(jogo.controlled.some((h) => f.left?.includes(h.id)));
	// The fallen leave the stage once what brought them down has been shown.
	const stage = $derived(f.foes.filter((e) => (e.hp > 0 && !e.fled) || jogo.stage.includes(e.id)));
	const fighters = $derived(f.heroes.map((id) => jogo.hero(id)).filter((h): h is Hero => !!h));

	// ---- What is being chosen ----
	type Pick = { kind: 'basica' | 'especial' | 'classe' } | { kind: 'item'; item: string; bySkill: boolean };
	let pick = $state<Pick>({ kind: 'basica' });
	let foeAim = $state(0);
	let allyAim = $state('');

	let sure = $state(false);

	// Each turn starts from the basic attack, on the creature aimed at last if it still stands.
	// News that changes nothing here leaves what was being chosen alone.
	const turn = $derived(`${f.round}:${f.at}:${f.acting}:${acts?.class.why ?? ''}:${acts?.hourglass ?? ''}`);
	$effect(() => {
		void turn;
		pick = { kind: 'basica' };
		allyAim = '';
		sure = false;
	});

	const ability = $derived(pick.kind === 'basica' ? acts?.abilities[0] : pick.kind === 'especial' ? acts?.abilities[1] : undefined);
	const basic = $derived(acts?.abilities[0]);
	/** Who the choice asks for: a creature, a hero, or nobody. */
	const asks = $derived.by((): 'inimigo' | 'aliado' | '' => {
		if (!acts) return '';
		if (pick.kind === 'item') return item(pick.item).aim ?? '';
		if (pick.kind === 'classe') {
			if (acts.class.side === 'inimigo') return basic?.side === 'inimigos' ? '' : 'inimigo';
			return acts.class.side === 'aliado' ? 'aliado' : '';
		}
		return ability?.side === 'inimigo' || ability?.side === 'aliado' ? ability.side : '';
	});
	const up = (e: Foe) => e.hp > 0 && !e.fled;
	/** What the choice does to each creature: a class blow has numbers of its own. */
	const aims = $derived(pick.kind === 'classe' ? acts?.class.aims : ability?.aims);
	const outOf = (e: Foe) => !!aims?.find((a) => a.foe === e.id)?.out;
	const foes = $derived(f.foes.filter((e) => up(e) && !outOf(e)));
	const allies = $derived(fighters.filter((h) => h.hp > 0 && !(pick.kind === 'classe' && h.id === actor?.id)));
	const foe = $derived(foes.find((e) => e.id === foeAim) ?? foes[0]);
	// The one worst off is the likely target of help.
	const ally = $derived(allies.find((h) => h.id === allyAim) ?? [...allies].sort((a, b) => a.hp / a.max - b.hp / b.max)[0]);

	const aim = $derived(aims?.find((a) => a.foe === foe?.id));
	const shown = $derived(ability ?? (pick.kind === 'classe' && acts?.class.side === 'inimigo' ? basic : undefined));
	const chance = $derived(aim?.chance ?? shown?.chance ?? 0);
	const numbers = $derived((shown?.heal ? shown.heal[(asks === 'aliado' ? ally?.id : actor?.id) ?? ''] : aim?.damage) ?? []);
	const strong = $derived(numbers.some((n) => n > 0));
	/** By successes. A blow on everyone may be worth more on one than on another: "6 a 8". */
	const spread = $derived.by(() => {
		const side = pick.kind === 'classe' ? (acts?.class.side === 'inimigo' ? basic?.side : '') : ability?.side;
		const all = side === 'inimigos' && !shown?.heal ? (aims ?? []).filter((a) => !a.out).map((a) => a.damage) : [];
		return numbers.map((n, k) => {
			const ns = all.length ? all.map((d) => d[k] ?? 0) : [n];
			const [lo, hi] = [Math.min(...ns), Math.max(...ns)];
			return lo === hi ? `${lo}` : `${lo} a ${hi}`;
		});
	});
	const words = $derived(pick.kind === 'classe' ? acts?.class.text : shown?.text);

	const label = $derived.by(() => {
		if (!acts) return '';
		const on = asks === 'inimigo' && foe ? ` ${inName(foe.name)}` : asks === 'aliado' && ally ? ` em ${heroName(ally.id)}` : '';
		if (pick.kind === 'item') return `${item(pick.item).name}${on}`;
		if (pick.kind === 'classe') return `${acts.class.name}${on}`;
		return `${ability?.name ?? ''}${on}`;
	});
	const ready = $derived(mine && !jogo.locked && (asks !== 'inimigo' || !!foe) && (asks !== 'aliado' || !!ally) && !(ability?.side === 'inimigos' && !foes.length) && !(pick.kind === 'classe' && acts?.class.side === 'inimigo' && !foes.length));

	/** Once something is done, the next choice starts afresh, the same hero's or not. */
	async function act(action: Parameters<typeof jogo.act>[0]) {
		if (!(await jogo.act(action))) return;
		pick = { kind: 'basica' };
		sure = false;
	}
	function confirm() {
		if (!actor) return;
		const who = { target: asks === 'inimigo' ? foe?.id : undefined, ally: asks === 'aliado' ? ally?.id : undefined };
		if (pick.kind === 'item') act({ type: pick.bySkill ? 'class' : 'item', hero: actor.id, item: pick.item, ...who });
		else if (pick.kind === 'classe') act({ type: 'class', hero: actor.id, ...who });
		else act({ type: 'ability', hero: actor.id, ability: pick.kind, ...who });
	}
	function onfoe(e: Foe) {
		if (mine && asks === 'inimigo' && !outOf(e) && foe?.id !== e.id) foeAim = e.id;
		else jogo.open({ kind: 'inimigo', foe: e.id });
	}
	function onhero(h: Hero) {
		if (mine && asks === 'aliado' && allies.some((a) => a.id === h.id) && ally?.id !== h.id) allyAim = h.id;
		else jogo.open({ kind: 'ficha', hero: h.id });
	}
	const usable = $derived([...new Set(v.bag)].filter((id) => item(id).kind === 'consumivel' && item(id).where !== 'estrada'));
	const looked = $derived(jogo.sheet?.kind === 'inimigo' ? f.foes.find((e) => e.id === (jogo.sheet as { foe: number }).foe) : undefined);
	const about = (h: Hero) =>
		[
			heroName(h.id),
			f.acting === h.id ? 'é a vez' : '',
			h.hp <= 0 ? 'caiu' : `${h.hp} de ${h.max} de vida`,
			`${h.brasa} de ${h.max_brasa} Brasas`,
			f.guard.includes(h.id) ? 'em guarda' : '',
			f.cover.for === h.id ? `${heroName(f.cover.by)} protege` : '',
			...h.status.map((s) => statusDef(s.id).name)
		]
			.filter(Boolean)
			.join(', ');
</script>

<div class="fight">
	<div class="field">
		<div class="back"><Cena id={f.tower ? 'combate/torre' : `combate/${f.region}`} /></div>
		<Fila />
		<div class="foes">
			{#each stage as e (e.id)}<CartaoInimigo foe={e} aimed={mine && asks === 'inimigo' && foe?.id === e.id} open={mine && asks === 'inimigo' && !outOf(e)} out={mine && outOf(e)} onpick={() => onfoe(e)} />{/each}
		</div>
		<div class="heroes">
			{#each fighters as h (h.id)}
				{@const aimed = mine && asks === 'aliado' && ally?.id === h.id}
				<div class="hero {jogo.fx[heroKey(h.id)] ?? ''}" class:now={f.acting === h.id} class:down={h.hp <= 0} class:fallen={h.hp <= 0 && !!pintada(`heroi/${h.id}/caido`)} class:aimed class:open={mine && asks === 'aliado' && allies.some((a) => a.id === h.id)}>
					<button onclick={() => onhero(h)} aria-label={about(h)}>
						<span class="fig"><Figura tipo="heroi" id={h.id} height="100%" pose={h.hp <= 0 ? 'caido' : ''} /></span>
						<span class="plate">
							<span class="name">{heroName(h.id)}{#if f.guard.includes(h.id)}<Glifo nome="defender" size={13} />{/if}{#if f.cover.for === h.id}<Retrato id={f.cover.by ?? ''} size={14} />{/if}</span>
							<Vida hp={h.hp} max={h.max} small />
							<Brasas n={h.brasa} max={h.max_brasa} sparks={h.sparks} size={11} />
							{#if h.status.length}<Estados list={h.status} size={12} />{/if}
						</span>
					</button>
					{#each jogo.floats.filter((x) => x.key === heroKey(h.id)) as x (x.id)}<span class="nv-float {x.tone}">{x.text}</span>{/each}
				</div>
			{/each}
		</div>
	</div>

	<div class="panel">
		{#if !inside && jogo.controlled.length}<p class="far">{ran ? 'Quem fugiu espera a luta acabar.' : 'Você está longe demais para ajudar.'}</p>{/if}
		{#if mine && acts && actor}
			<div class="what">
				{#if shown}
					<p>{#if strong}<b>{acts.ready ? spread.at(-1) : spread.slice(1).join(' / ')}</b> de {shown.heal ? 'cura' : 'dano'}{shown.magic ? ' mágico' : ''} ·{' '}{/if}{acts.ready ? 'Perfeito, sem rolar' : `${shown.slots} ${shown.slots > 1 ? 'slots' : 'slot'} a ${chance}%`}</p>
					<p class="nv-muted">{acts.ready ? '' : `Perfeito ${atLeast(shown.slots, shown.slots, chance)}%${shown.slots > 1 ? ` · pelo menos ${shown.slots - 1}: ${atLeast(shown.slots - 1, shown.slots, chance)}%` : ''}`}{words ? `${acts.ready ? '' : ' · '}${words}` : ''}</p>
				{:else if pick.kind === 'classe'}<p>{acts.class.text}</p>
				{:else if pick.kind === 'item'}<p>{item(pick.item).text}</p>{/if}
			</div>
			<div class="picks" role="radiogroup" aria-label="Ações de {heroName(actor.id)}" use:arrows>
				{#each acts.abilities as a (a.id)}
					<button role="radio" aria-checked={pick.kind === a.id} class:on={pick.kind === a.id} onclick={() => (pick = { kind: a.id })}>
						<Glifo nome={a.side.startsWith('aliado') ? 'devocao' : a.magic ? 'magia' : glyphOf(actor.weapon)} size={18} /><span>{a.name}</span>
					</button>
				{/each}
				<button role="radio" aria-checked={pick.kind === 'classe'} class="class" class:on={pick.kind === 'classe'} disabled={!!acts.class.why} onclick={() => (acts.class.side === 'item' ? jogo.open({ kind: 'usar', bySkill: true }) : (pick = { kind: 'classe' }))}>
					<Glifo nome="coroa" size={18} /><span>{acts.class.name}{#if acts.class.why}<small>{acts.class.why}</small>{/if}</span>
				</button>
			</div>
			<button class="nv-btn main go" disabled={!ready} onclick={confirm}>{label}</button>
			<div class="rest">
				<button class="nv-btn small" disabled={jogo.locked || !usable.length} onclick={() => jogo.open({ kind: 'usar', bySkill: false })}><Glifo nome="alforje" size={16} />Item</button>
				<button class="nv-btn small" disabled={jogo.locked} onclick={() => jogo.act({ type: 'defend', hero: actor.id })}><Glifo nome="defender" size={16} />Defender</button>
				<button class="nv-btn small" disabled={jogo.locked} onclick={() => (sure ? act({ type: 'flee', hero: actor.id }) : (sure = true))}><Glifo nome="fugir" size={16} />{sure ? 'Fugir mesmo?' : `Fugir ${acts.flee}%`}</button>
				{#if acts.hourglass}<button class="nv-btn small" disabled={jogo.locked} onclick={() => jogo.act({ type: 'hourglass', hero: actor.id })}><Glifo nome="ampulheta" size={16} />Ampulheta</button>{/if}
			</div>
		{:else}
			<p class="wait" role="status">
				{#if actor && !jogo.playing}
					{#if actor.roll}{jogo.can(actor.id) ? 'Decida sobre os slots que falharam.' : `${jogo.waited(actor.owner)} está decidindo.`}
					{:else}Vez de {heroName(actor.id)}, com {jogo.waited(actor.owner)}.{/if}
				{:else}&nbsp;{/if}
			</p>
			{#if jogo.playing}<p class="nv-muted skip">Toque para adiantar.</p>
			{:else}<div class="stand"><PorOutro hero={actor} /></div>{/if}
		{/if}
	</div>
</div>

{#if looked}
	<Folha title={looked.name} onclose={jogo.close}>
		<div class="look"><Figura tipo="inimigo" id={looked.def} height={130} />
			<div>
				<p>Nível {looked.level}</p>
				<Vida hp={looked.hp} max={looked.max} foe />
				<p class="nv-muted">Armadura {looked.armor} · Resistência {looked.resist}</p>
				<p class="nv-muted">Presteza {looked.speed} · acerta {looked.aim}% por slot</p>
			</div>
		</div>
		{#if looked.trait}<p>{looked.trait}</p>{/if}
		{#if looked.status.length}<Estados list={looked.status} words />{/if}
		<h3>O que costuma fazer</h3>
		{#each looked.moves as m (m.name)}<p class="move"><b>{m.name}.</b> {m.text}</p>{/each}
	</Folha>
{:else if jogo.sheet?.kind === 'usar' && mine}
	{@const bySkill = jogo.sheet.bySkill}
	<Folha title={bySkill ? (acts?.class.name ?? '') : 'Usar um item'} onclose={jogo.close}>
		<p class="nv-muted">{bySkill ? acts?.class.text : 'Usar um item gasta a vez.'}</p>
		{#each usable as id (id)}
			{@const n = v.bag.filter((b) => b === id).length}
			<button class="nv-row" onclick={() => ((pick = { kind: 'item', item: id, bySkill }), jogo.close())}>
				<Item id={id} size={26} /><span class="grow"><b>{item(id).name}{n > 1 ? ` (${n})` : ''}</b><small>{item(id).text}</small></span>
			</button>
		{:else}<p>Nada no alforje serve aqui.</p>{/each}
	</Folha>
{/if}

<style>
	.fight {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
	}
	.field {
		position: relative;
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
	}
	.back {
		position: absolute;
		inset: 42px 0 0;
		opacity: 0.8;
	}
	.foes,
	.heroes {
		position: relative;
		display: flex;
		justify-content: center;
		gap: 6px;
		min-height: 0;
		padding: 0 8px;
	}
	.foes {
		flex: 1.35;
		padding-top: 6px;
	}
	.heroes {
		flex: 1;
		padding-top: 8px;
		padding-bottom: 6px;
	}
	.hero {
		position: relative;
		flex: 1 1 0;
		min-width: 0;
		max-width: 160px;
		height: 100%;
	}
	.hero button {
		width: 100%;
		height: 100%;
		display: flex;
		flex-direction: column;
		align-items: center;
		padding: 0;
		border: 0;
		background: none;
	}
	.hero .fig {
		flex: 1;
		min-height: 0;
	}
	.plate {
		width: 100%;
		display: flex;
		flex-direction: column;
		align-items: stretch;
		gap: 3px;
		padding: 4px 6px;
		border-radius: 10px;
		background: rgba(250, 245, 233, 0.94);
		border: 1.5px solid rgba(59, 58, 69, 0.25);
	}
	.name {
		display: flex;
		align-items: center;
		gap: 4px;
		font: 600 15px/1 var(--nv-serif);
	}
	.now .plate {
		border-color: #a8501f;
		box-shadow: 0 0 0 1px #a8501f;
	}
	.open .plate {
		border-style: dashed;
		border-color: #35634d;
	}
	.aimed .plate {
		border-style: solid;
		background: #e2efe4;
		box-shadow: 0 0 0 1px #35634d;
	}
	.down .fig {
		filter: grayscale(1);
		opacity: 0.45;
		transform: rotate(-9deg) scale(0.72);
		transform-origin: bottom;
		transition: transform 0.4s;
	}
	/* A hero painted fallen needs no tilting: only the color goes. */
	.down.fallen .fig {
		filter: grayscale(0.55);
		opacity: 0.8;
		transform: none;
	}
	.golpe .fig {
		animation: lunge 0.36s ease-in-out;
	}
	.dano .fig {
		animation: nv-shake 0.4s;
	}
	.brilho .plate {
		box-shadow: 0 0 0 4px rgba(242, 193, 78, 0.6);
	}
	.panel {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 8px;
		min-height: 208px;
		padding: 8px 12px calc(8px + var(--safe-bottom));
		border-top: 1px solid var(--nv-line);
		background: var(--nv-paper);
	}
	p {
		margin: 0;
	}
	.what {
		min-height: 38px;
		font-size: 14px;
		font-variant-numeric: tabular-nums;
	}
	.what .nv-muted {
		font-size: 12.5px;
		line-height: 1.25;
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.picks {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 6px;
	}
	.picks button {
		min-height: 48px;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 5px;
		padding: 4px 5px;
		border: 1px solid var(--nv-ink-2);
		border-radius: 12px;
		background: #fffaf0;
		font-size: 12.5px;
		font-weight: 600;
		line-height: 1.1;
		text-align: left;
	}
	.picks button > span {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.picks small {
		display: block;
		font-size: 10.5px;
		font-weight: 500;
	}
	.picks .class {
		border-color: var(--nv-bronze);
	}
	.picks .on {
		border-color: var(--nv-ember);
		background: #fbe9d3;
		box-shadow: 0 0 0 1px var(--nv-ember);
	}
	.picks button:disabled {
		opacity: 0.55;
	}
	.rest {
		display: flex;
		gap: 6px;
	}
	.rest > * {
		flex: 1;
	}
	.wait {
		flex: 1;
		display: grid;
		place-items: center;
		font-weight: 600;
		text-align: center;
	}
	.skip {
		text-align: center;
		padding-bottom: 12px;
	}
	.stand {
		align-self: center;
	}
	.far {
		padding: 6px 10px;
		border-radius: 10px;
		background: #e9e2d3;
		font-size: 13px;
		text-align: center;
	}
	.look {
		display: flex;
		align-items: center;
		gap: 14px;
	}
	.look div {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	h3 {
		margin: 4px 0 0;
		font: 600 19px/1.2 var(--nv-serif);
	}
	.move {
		font-size: 14.5px;
		line-height: 1.4;
	}
	@keyframes lunge {
		50% {
			transform: translateY(-12px);
		}
	}
	@media (max-height: 620px) {
		.panel {
			gap: 6px;
			min-height: 190px;
			padding-top: 6px;
		}
		.picks button {
			min-height: 44px;
		}
		/* No room for figures behind the plates: the heroes keep their plates. */
		.heroes {
			flex: 0 0 auto;
		}
		.hero .fig {
			display: none;
		}
	}
	/* Side by side: a computer, or a phone on its side, too short for one over the other. */
	@media (min-width: 900px), (min-width: 560px) and (max-height: 500px) {
		.fight {
			flex-direction: row;
			gap: 20px;
			width: 100%;
			max-width: 1160px;
			margin: 0 auto;
			padding: 0 24px 24px;
		}
		.field {
			flex: 1.7;
			border: 1px solid var(--nv-line);
			border-radius: 16px;
			overflow: hidden;
		}
		.panel {
			flex: 1;
			max-width: 400px;
			justify-content: center;
			gap: 14px;
			border: 1px solid var(--nv-line);
			border-radius: 16px;
			padding: 20px;
		}
		.picks {
			grid-template-columns: 1fr;
		}
		.picks button {
			justify-content: flex-start;
			padding: 4px 14px;
			font-size: 15px;
		}
		.rest {
			flex-wrap: wrap;
		}
		.wait {
			flex: none;
		}
	}
	@media (max-width: 359px) {
		.picks button {
			gap: 3px;
			padding-inline: 3px;
			font-size: 12px;
		}
		.rest :global(.nv-btn) {
			gap: 4px;
			padding-inline: 4px;
			font-size: 12.5px;
		}
	}
	@media (min-width: 560px) and (max-height: 500px) {
		.fight {
			gap: 8px;
			padding: 0 8px 8px;
		}
		.panel {
			flex: 1.15;
			justify-content: flex-start;
			gap: 6px;
			min-height: 0;
			padding: 8px;
			overflow-y: auto;
		}
		.picks {
			grid-template-columns: repeat(3, minmax(0, 1fr));
		}
		.picks button {
			padding: 4px;
			font-size: 12.5px;
		}
		.rest {
			flex-wrap: nowrap;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.fig {
			animation: none !important;
			transition: none !important;
		}
	}
</style>
