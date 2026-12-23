<script lang="ts" module>
	/** How tall the actions were in the last fight, in a window this large. */
	let last = { w: 0, h: 0, tall: 0 };
</script>

<script lang="ts">
	// A fight: the round's order on top, what the creatures mean to do, both sides face to face
	// on the same ground, the heroes' cards, and what the hero whose turn it is can do, odds and
	// damage included, before anything is rolled.
	import Cena from '../art/Cena.svelte';
	import Figura from '../art/Figura.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Item from '../art/Item.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { atLeast, glyphOf, heroName, inName, item, statusDef } from '../dados';
	import { graficos, guarda, luta, pedido } from '../graficos.svelte';
	import { foeKey, heroKey, useJogo } from '../jogo.svelte';
	import { pintada } from '../art/pintadas';
	import Tempo from '../mapa/Tempo.svelte';
	import Brasas from '../partes/Brasas.svelte';
	import CartaoInimigo from '../partes/CartaoInimigo.svelte';
	import Estados from '../partes/Estados.svelte';
	import Fila from '../partes/Fila.svelte';
	import Folha from '../partes/Folha.svelte';
	import Palco from '../partes/Palco.svelte';
	import PorOutro from '../partes/PorOutro.svelte';
	import Rolagem from '../partes/Rolagem.svelte';
	import Dica from '../partes/Dica.svelte';
	import Termo from '../partes/Termo.svelte';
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
	type Pick = { kind: 'basica' | 'especial' | 'classe' | 'defender' | 'fugir' | 'ampulheta' } | { kind: 'item'; item: string; bySkill: boolean };
	let pick = $state<Pick>({ kind: 'basica' });
	let foeAim = $state(0);
	let allyAim = $state('');

	let scene = $state<HTMLElement>();
	// The fight in 3D: one canvas for the whole field. If the phone takes it back, the flat stage
	// goes on and this one is tried again, twice; if it is too much for the device, it isn't.
	let telao = $state<HTMLCanvasElement>();
	let whole = $state(true);
	let losses = 0;
	const mode = $derived(luta());
	const deep = $derived(whole && (mode === 'cena' || mode === 'volume'));
	function onlost(why: 'gone' | 'none' | 'slow') {
		whole = false;
		if (why === 'slow') guarda({ lutaLenta: true });
		if (why === 'gone' && ++losses < 3) setTimeout(() => (whole = true), 1500 * losses);
	}
	// Asked for by hand, it is tried again.
	$effect(() => {
		if (!pedido.luta) return;
		losses = 0;
		whole = true;
	});
	/** Where the painted ground of each land ends, as a part of the picture. */
	const ENDS = [0.62, 0.515, 0.535, 0.63];
	const where = $derived.by(() => {
		const id = f.tower ? 'combate/torre' : `combate/${f.region}`;
		const winter = v.season === 'neve';
		const src = ((winter && pintada(`cena/${id}_neve`)) || pintada(`cena/${id}`))?.src;
		// The day is as old as the steps that were walked.
		const [left, all] = [fighters.reduce((n, h) => n + (h.done ? 0 : h.steps), 0), fighters.reduce((n, h) => n + h.max_steps, 0)];
		return src ? { src, end: f.tower ? 0.79 : ENDS[f.region], region: f.tower ? 3 : f.region, winter, late: f.tower || !all ? 0.3 : 1 - Math.min(1, left / all) } : undefined;
	});
	/** The panel is as tall as the tallest actions so far, whoever acts and whatever plays, so the
	 *  stage never jumps: from the first moment, by its own CSS, and from one fight to the next. */
	let height = $state(0);
	let tall = $state(last.w === innerWidth && last.h === innerHeight ? last.tall : 0);
	$effect(() => {
		if (!mine || height <= tall) return;
		tall = height;
		last = { w: innerWidth, h: innerHeight, tall };
	});

	// Each turn starts from the basic attack, on the creature aimed at last if it still stands.
	// News that changes nothing here leaves what was being chosen alone.
	const turn = $derived(`${f.round}:${f.at}:${f.acting}:${acts?.class.why ?? ''}:${acts?.hourglass ?? ''}`);
	$effect(() => {
		void turn;
		pick = { kind: 'basica' };
		allyAim = '';
	});

	const ability = $derived(pick.kind === 'basica' ? acts?.abilities[0] : pick.kind === 'especial' ? acts?.abilities[1] : undefined);
	const basic = $derived(acts?.abilities[0]);
	/** Who the choice asks for: a creature, a hero, or nobody. */
	const asks = $derived.by((): 'inimigo' | 'aliado' | '' => {
		if (!acts || pick.kind === 'defender' || pick.kind === 'fugir' || pick.kind === 'ampulheta') return '';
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

	/** A blow on every creature, a song for the whole company: all of them are marked. */
	const everyone = $derived.by((): 'inimigos' | 'aliados' | '' => {
		const side = pick.kind === 'classe' ? (acts?.class.side === 'inimigo' ? basic?.side : acts?.class.side) : ability?.side;
		return side === 'inimigos' || side === 'aliados' ? side : '';
	});
	/** While a roll waits or plays, whoever it was for stays marked. */
	const eyed = $derived(jogo.roll ? jogo.roll.foe : actor?.roll?.target);
	const aimed = $derived.by((): string[] => {
		if (!mine) return eyed ? [foeKey(eyed)] : [];
		if (everyone === 'inimigos') return foes.map((e) => foeKey(e.id));
		if (everyone === 'aliados') return fighters.filter((h) => h.hp > 0).map((h) => heroKey(h.id));
		if (asks === 'inimigo') return foe ? [foeKey(foe.id)] : [];
		return asks === 'aliado' && ally ? [heroKey(ally.id)] : [];
	});

	const aim = $derived(aims?.find((a) => a.foe === foe?.id));
	const shown = $derived(ability ?? (pick.kind === 'classe' && acts?.class.side === 'inimigo' ? basic : undefined));
	const chance = $derived(aim?.chance ?? shown?.chance ?? 0);
	/** Why it isn't the hero's own number. */
	const moved = $derived(acts?.ready ? '' : aim ? (aim.why ?? '') : (shown?.why ?? ''));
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
	const words = $derived(pick.kind === 'classe' ? acts?.class.text : (aim?.text ?? shown?.text));

	/** Everybody the choice could be for is in the air. */
	const above = $derived((asks === 'inimigo' || everyone === 'inimigos') && !foes.length);

	const label = $derived.by(() => {
		if (!acts) return '';
		const on = asks === 'inimigo' && foe ? ` ${inName(foe.name)}` : asks === 'aliado' && ally ? ` em ${heroName(ally.id)}` : everyone ? ' em todos' : '';
		if (pick.kind === 'defender') return 'Defender';
		if (pick.kind === 'fugir') return `Tentar fugir (${acts.flee}%)`;
		if (pick.kind === 'ampulheta') return 'Virar a Ampulheta';
		if (pick.kind === 'item') return `${item(pick.item).name}${on}`;
		if (pick.kind === 'classe') return `${acts.class.name}${on}`;
		return `${ability?.name ?? ''}${on}`;
	});
	const ready = $derived(mine && !jogo.locked && (asks !== 'inimigo' || !!foe) && (asks !== 'aliado' || !!ally) && !(ability?.side === 'inimigos' && !foes.length) && !(pick.kind === 'classe' && acts?.class.side === 'inimigo' && !foes.length));

	/** Once something is done, the next choice starts afresh, the same hero's or not. */
	async function act(action: Parameters<typeof jogo.act>[0]) {
		if (!(await jogo.act(action))) return;
		pick = { kind: 'basica' };
	}
	function confirm() {
		if (!actor) return;
		const who = { target: asks === 'inimigo' ? foe?.id : undefined, ally: asks === 'aliado' ? ally?.id : undefined };
		if (pick.kind === 'defender') act({ type: 'defend', hero: actor.id });
		else if (pick.kind === 'fugir') act({ type: 'flee', hero: actor.id });
		else if (pick.kind === 'ampulheta') act({ type: 'hourglass', hero: actor.id });
		else if (pick.kind === 'item') act({ type: pick.bySkill ? 'class' : 'item', hero: actor.id, item: pick.item, ...who });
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
	/** The reason fits under the ability's name. */
	const brief = (why: string) => (/usada/i.test(why) ? 'Usada' : why);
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

<!-- In another window it is measured again. -->
<svelte:window onresize={() => (tall = height = 0)} />

<div class="fight">
	<div class="field">
		<div class="back"><div class="scene" bind:this={scene}><div class="flat"><Cena id={f.tower ? 'combate/torre' : `combate/${f.region}`} winter={v.season === 'neve'} /></div>{#if deep && where}{#key mode}<canvas bind:this={telao} aria-hidden="true"></canvas>{/key}{/if}{#if v.season === 'neve' || v.season === 'geada'}<Tempo season={v.season} />{/if}</div></div>
		<Fila />
		<div class="foes">
			{#each stage as e (e.id)}<CartaoInimigo foe={e} aimed={aimed.includes(foeKey(e.id))} open={mine && asks === 'inimigo' && !outOf(e)} out={mine && outOf(e)} alone={stage.length === 1} onpick={() => onfoe(e)} />{/each}
		</div>
		<Palco heroes={fighters} foes={f.foes} shown={stage} acting={f.acting ?? ''} near={f.tower} behind={scene} telao={deep && where ? (telao ?? null) : undefined} place={where} {onlost} {aimed} threat={jogo.act_?.on} out={(e) => mine && outOf(e)} {onhero} {onfoe} />
		<div class="heroes">
			{#each fighters as h (h.id)}
				{@const down = h.hp <= 0 && !jogo.falling.includes(h.id)}
				<div class="hero {jogo.fx[heroKey(h.id)] ?? ''}" class:now={f.acting === h.id} class:down class:threat={jogo.act_?.on.includes(h.id)} class:aimed={aimed.includes(heroKey(h.id))} class:open={mine && asks === 'aliado' && allies.some((a) => a.id === h.id)}>
					<button onclick={() => onhero(h)} aria-label={about(h)}>
						<span class="plate">
							<span class="name">{heroName(h.id)}{#if f.guard.includes(h.id)}<Glifo nome="defender" size={13} />{/if}{#if f.cover.for === h.id}<Retrato id={f.cover.by ?? ''} size={14} />{/if}</span>
							<Vida hp={h.hp} max={h.max} small />
							<Brasas n={h.brasa} max={h.max_brasa} sparks={h.sparks} size={11} />
						</span>
						{#if h.status.length}<span class="st"><Estados list={h.status} size={12} /></span>{/if}
					</button>
				</div>
			{/each}
		</div>
	</div>

	{#if mine && acts}<Dica id="luta" />{/if}
	<div class="panel nv-wood" bind:offsetHeight={height} style:min-height={tall ? `${tall}px` : undefined}>
		{#if !inside && jogo.controlled.length}<p class="far">{ran ? 'Quem fugiu espera a luta acabar.' : 'Você está longe demais para ajudar.'}</p>{/if}
		{#if mine && acts && actor}
			<div class="what">
				{#if above}<p><b>No ar: só armas de longe alcançam.</b></p><p class="nv-muted">Defenda ou use um item até o inimigo descer.</p>
				{:else if shown}
					<p>{#if strong}<b>{acts.ready ? spread.at(-1) : spread.slice(1).join(' / ')}</b> <Termo id="dano">de {shown.heal ? 'cura' : 'dano'}{shown.magic ? ' mágico' : ''}</Termo> ·{' '}{/if}{acts.ready ? 'Perfeito, sem rolar' : `${shown.slots} ${shown.slots > 1 ? 'slots' : 'slot'} a ${chance}%`}</p>
					<p class="nv-muted">{#if moved}<b>{moved}</b>{' · '}{/if}{acts.ready ? '' : `Perfeito ${atLeast(shown.slots, shown.slots, chance)}%${shown.slots > 1 ? ` · pelo menos ${shown.slots - 1}: ${atLeast(shown.slots - 1, shown.slots, chance)}%` : ''}`}{words ? `${acts.ready ? '' : ' · '}${words}` : ''}</p>
				{:else if pick.kind === 'classe'}<p>{acts.class.text}</p>
				{:else if pick.kind === 'item'}<p>{item(pick.item).text}</p>
				{:else if pick.kind === 'defender'}<p><b>Metade do dano</b> até a próxima vez de {heroName(actor.id)}.</p><p class="nv-muted">{#if acts.spark}Atacaram {heroName(actor.id)} há pouco: ganha também 1 <Termo id="faisca">Faísca</Termo>.{:else}Sem <Termo id="faisca">Faísca</Termo>: ninguém atacou {heroName(actor.id)} desde a última vez.{/if}</p>
				{:else if pick.kind === 'fugir'}<p><b>{acts.flee}% de chance.</b> Só {heroName(actor.id)} sai da luta, e perde os passos do dia.</p><p class="nv-muted">Se falhar, gasta a vez.</p>
				{:else if pick.kind === 'ampulheta'}<p>{heroName(actor.id)} age duas vezes neste turno. <span class="nv-muted">Uma vez por combate.</span></p>{/if}
			</div>
			<div class="picks" role="radiogroup" aria-label="Ações de {heroName(actor.id)}" use:arrows>
				{#each acts.abilities as a (a.id)}
					<button role="radio" aria-checked={pick.kind === a.id} class:on={pick.kind === a.id} onclick={() => (pick = { kind: a.id })}>
						<Glifo nome={a.side.startsWith('aliado') ? 'devocao' : a.magic ? 'magia' : glyphOf(actor.weapon)} size={18} /><span>{a.name}</span>
					</button>
				{/each}
				<button role="radio" aria-checked={pick.kind === 'classe'} class="class" class:on={pick.kind === 'classe'} disabled={!!acts.class.why} onclick={() => (acts.class.side === 'item' ? jogo.open({ kind: 'usar', bySkill: true }) : (pick = { kind: 'classe' }))}>
					<Glifo nome="coroa" size={18} /><span>{acts.class.name}{#if acts.class.why}<small>{brief(acts.class.why)}</small>{/if}</span>
				</button>
			</div>
			<button class="nv-btn main go" disabled={!ready} onclick={confirm}>{label}</button>
			<div class="rest">
				<button class="nv-btn small" class:on={pick.kind === 'item'} disabled={jogo.locked || !usable.length} onclick={() => jogo.open({ kind: 'usar', bySkill: false })}><Glifo nome="alforje" size={16} />Item</button>
				{#each [['defender', 'defender', 'Defender'], ['fugir', 'fugir', 'Fugir'], ...(acts.hourglass ? [['ampulheta', 'ampulheta', 'Ampulheta']] : [])] as [kind, glyph, name] (kind)}
					<button class="nv-btn small" class:on={pick.kind === kind} aria-pressed={pick.kind === kind} disabled={jogo.locked} onclick={() => (pick = pick.kind === kind ? { kind: 'basica' } : { kind: kind as 'defender' })}><Glifo nome={glyph} size={16} />{name}</button>
				{/each}
			</div>
		{:else}
			{#if jogo.playing && jogo.tale && !jogo.roll}
				<div class="tale">
					{#if jogo.tale.was}<small>{jogo.tale.was}</small>{/if}
					<b>{jogo.tale.title}</b>
					{#each jogo.tale.lines as l, i (i)}<p>{l}</p>{/each}
				</div>
			{:else}
				<p class="wait" role="status">
					{#if actor && !jogo.playing}
						{#if actor.roll}{jogo.can(actor.id) ? 'Decida sobre os slots que falharam.' : `${jogo.waited(actor.owner)} está decidindo.`}
						{:else}Vez de {heroName(actor.id)}, com {jogo.waited(actor.owner)}.{/if}
					{:else}&nbsp;{/if}
				</p>
			{/if}
			{#if jogo.playing}<p class="nv-muted skip" class:under={jogo.roll}>Toque para adiantar.</p>
			{:else}<div class="stand"><PorOutro hero={actor} /></div>{/if}
		{/if}
		<Rolagem docked />
	</div>
</div>

{#if looked}
	<Folha title={looked.name} onclose={jogo.close}>
		<div class="look"><Figura tipo="inimigo" id={looked.def} height={130} />
			<div>
				<p>Nível {looked.level}</p>
				<Vida hp={looked.hp} max={looked.max} foe />
				<p class="nv-muted"><Termo id="armadura">Armadura</Termo> {looked.armor} · Resistência {looked.resist}</p>
				<p class="nv-muted"><Termo id="presteza">Presteza</Termo> {looked.speed} · acerta {looked.aim}% por slot</p>
			</div>
		</div>
		{#if looked.trait}<p>{looked.trait}</p>{/if}
		{#if looked.no_stun}<p class="nv-muted">Não fica Atordoado: só Atrapalhado.</p>{/if}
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
		inset: 0;
		overflow: hidden;
	}
	.scene {
		position: relative;
		height: 100%;
		will-change: transform;
	}
	.flat {
		height: 100%;
		opacity: 0.94;
	}
	.scene canvas {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		/* The stage (Palco.svelte) shows it once everybody is in it. */
		opacity: 0;
		transition: opacity 0.15s;
	}
	.foes,
	.heroes {
		position: relative;
		display: flex;
		gap: 6px;
		flex: none;
		padding: 6px 8px;
	}
	/* Each side's cards over or under its own people. */
	.foes {
		z-index: 1;
		justify-content: flex-end;
	}
	.heroes {
		justify-content: flex-start;
	}
	.hero {
		position: relative;
		flex: 1 1 0;
		min-width: 0;
		max-width: 190px;
	}
	.hero button {
		width: 100%;
		display: flex;
		flex-direction: column;
		align-items: center;
		padding: 0;
		border: 0;
		background: none;
	}
	.plate {
		width: 100%;
		display: flex;
		flex-direction: column;
		align-items: stretch;
		gap: 3px;
		padding: 4px 6px;
		border-radius: 6px;
		background: linear-gradient(rgba(62, 45, 37, 0.94), rgba(35, 25, 21, 0.94));
		border: 1.5px solid #8a6533;
		box-shadow: inset 0 0 0 1px #1a100c, 0 3px 6px rgba(20, 12, 9, 0.45);
		color: #f6e9cd;
		--nv-out: 1.7;
	}
	.name {
		display: flex;
		align-items: center;
		gap: 4px;
		font: 700 18px/1 var(--nv-serif);
		text-shadow: 0 1.5px 0 #140c09;
	}
	.now .plate {
		border-color: #ffe3a6;
		box-shadow: inset 0 0 0 1px #1a100c, 0 0 0 1.5px #a8501f, 0 0 12px 2px rgba(255, 190, 96, 0.7);
	}
	.open .plate {
		border-style: dashed;
		border-color: #a9dcbf;
	}
	.aimed .plate {
		border-style: solid;
		background: linear-gradient(#3d6b54, #24483a);
		box-shadow: 0 0 0 1.5px #a9dcbf;
	}
	.down .plate {
		background: rgba(58, 50, 46, 0.92);
	}
	.threat .plate {
		border-color: #ff8f7a;
		box-shadow: 0 0 0 1.5px #942f25, 0 0 12px 2px rgba(236, 100, 76, 0.7);
	}
	/* Over the card, so a new state never moves the field. */
	.st {
		position: absolute;
		bottom: calc(100% + 1px);
		right: 2px;
	}
	.brilho .plate {
		box-shadow: 0 0 0 4px rgba(242, 193, 78, 0.6);
	}
	.panel {
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 8px;
		/* What the actions take, below, when nothing in them needs another line. */
		min-height: calc(236px + var(--safe-bottom));
		padding: 8px 12px calc(8px + var(--safe-bottom));
		border-top: 3px solid #b98a42;
		box-shadow:
			inset 0 1.5px 0 #1a100c,
			inset 0 14px 18px -12px rgba(0, 0, 0, 0.6),
			0 -4px 14px rgba(20, 12, 9, 0.45);
	}
	p {
		margin: 0;
	}
	/* Always as tall as its longest words: choosing never moves the field. */
	.what {
		height: 55px;
		overflow: hidden;
		line-height: 1.2;
		font-size: 17px;
		font-variant-numeric: tabular-nums;
	}
	.what .nv-muted {
		font-size: 14.5px;
		line-height: 1.15;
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
		position: relative;
		min-height: 58px;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 2px;
		padding: 5px 5px 4px;
		border: 2px solid #8a6533;
		border-radius: 7px;
		background: radial-gradient(90% 80% at 50% 20%, #5e4537, #33251f);
		box-shadow:
			inset 0 0 0 1.5px #1a100c,
			inset 0 1px 0 2px rgba(241, 208, 138, 0.2),
			0 3px 0 #140c09;
		font-size: 15px;
		font-weight: 700;
		line-height: 1;
		text-align: center;
	}
	.picks button :global(svg) {
		width: 24px;
		height: 24px;
		color: #f1d08a;
	}
	.picks button:active:not(:disabled) {
		transform: translateY(2px);
	}
	.picks button > span {
		min-width: 0;
		overflow-wrap: anywhere;
	}
	.picks small {
		display: block;
		font-size: 13px;
		font-weight: 500;
	}
	.picks .class {
		border-color: #d9ab5f;
	}
	.picks .on {
		border-color: #ffe3a6;
		background: radial-gradient(90% 90% at 50% 20%, #b8692c, #6a3414);
		box-shadow:
			inset 0 0 0 1.5px #3a1a0c,
			0 0 12px 1px rgba(255, 184, 88, 0.55),
			0 3px 0 #140c09;
		color: #fff6e6;
	}
	.picks .on :global(svg) {
		color: #fff0c8;
	}
	.picks button:disabled {
		background: #2f2723;
		border-color: #5d5046;
		color: var(--nv-off);
	}
	.picks button:disabled :global(svg) {
		color: inherit;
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
	.tale {
		flex: 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 4px;
		text-align: center;
		font-size: 17px;
		font-variant-numeric: tabular-nums;
	}
	.tale small {
		font-size: 15px;
		color: var(--nv-ink-2);
	}
	.tale b {
		font: 700 24px/1.1 var(--nv-serif);
		color: #f8d894;
		text-wrap: balance;
	}
	.skip {
		text-align: center;
		padding-bottom: 12px;
	}
	/* The roll comes up over it. */
	.under {
		visibility: hidden;
	}
	.stand {
		align-self: center;
	}
	.far {
		padding: 6px 10px;
		border-radius: 6px;
		background: rgba(20, 12, 9, 0.5);
		font-size: 15px;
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
	@media (max-height: 620px) {
		.panel {
			gap: 6px;
			min-height: calc(216px + var(--safe-bottom));
			padding-top: 6px;
		}
		.picks button {
			flex-direction: row;
			gap: 5px;
			min-height: 44px;
			font-size: 14.5px;
		}
		.picks button :global(svg) {
			width: 19px;
			height: 19px;
		}
		.panel :global(.nv-btn) {
			min-height: 46px;
		}
		.panel :global(.nv-btn.small) {
			min-height: 44px;
		}
		.what {
			height: 47px;
			font-size: 15.5px;
			line-height: 1.1;
		}
		.what .nv-muted {
			font-size: 13.5px;
			line-height: 1.1;
		}
		.foes,
		.heroes {
			padding-block: 3px;
		}
		.plate {
			gap: 2px;
			padding-block: 3px;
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
			padding: 62px 24px 24px;
		}
		:global(main.neve:has(.fight)) {
			background: #1d120d url(/games/neve/ui/madeira.webp) 0 0 / 420px;
		}
		.field {
			flex: 1.7;
			border: 3px solid #b98a42;
			border-radius: 10px;
			box-shadow: 0 0 0 2px #2b1f1a, 0 10px 26px rgba(20, 12, 9, 0.45);
			overflow: hidden;
		}
		.panel {
			flex: 1;
			max-width: 400px;
			justify-content: center;
			gap: 14px;
			border: 3px solid #b98a42;
			border-radius: 10px;
			padding: 20px;
		}
		.picks {
			grid-template-columns: 1fr;
		}
		.picks button {
			justify-content: flex-start;
			padding: 4px 14px;
			flex-direction: row;
			gap: 12px;
			font-size: 18px;
		}
		.rest {
			flex-wrap: wrap;
		}
		.wait,
		.tale {
			flex: none;
		}
		.what {
			height: 76px;
		}
	}
	@media (max-width: 359px) {
		.picks button {
			gap: 3px;
			padding-inline: 3px;
			font-size: 14px;
		}
		.rest :global(.nv-btn) {
			gap: 4px;
			padding-inline: 4px;
			font-size: 14.5px;
		}
	}
	@media (min-width: 560px) and (max-height: 500px) {
		.fight {
			gap: 8px;
			padding: calc(6px + var(--safe-top)) 60px 8px;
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
			flex-direction: row;
			padding: 4px;
			font-size: 14px;
		}
		.rest {
			flex-wrap: nowrap;
		}
		/* Half a phone's width: the words matter more than the drawings beside them. */
		.picks button :global(svg),
		.rest :global(.nv-btn svg) {
			display: none;
		}
		.picks button {
			justify-content: center;
			text-align: center;
		}
		.what {
			height: 47px;
		}
	}
</style>
