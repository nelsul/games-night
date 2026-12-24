<script lang="ts" module>
	/** How tall the actions were in the last fight, in a window this large. */
	let last = { w: 0, h: 0, tall: 0 };
</script>

<script lang="ts">
	// A fight: both sides face to face on the same ground, in two rows each; over each creature,
	// what it means to do; and, below, what the hero whose turn it is can do, odds and damage
	// included, before anything is rolled. Who it is for is chosen on the stage.
	//
	// On a wide screen the stage takes all of it: the company on the left, the creature looked at
	// and what has happened on the right, the actions below, each with its key.
	import { MediaQuery } from 'svelte/reactivity';
	import Figura from '../art/Figura.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Item from '../art/Item.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { atLeast, barehanded, broken, classOf, compare, glyphOf, heroName, inName, item, left, natural, rowName, statusDef, typeRule } from '../dados';
	import { foeKey, heroKey, useJogo } from '../jogo.svelte';
	import Brasas from '../partes/Brasas.svelte';
	import CartaoInimigo from '../partes/CartaoInimigo.svelte';
	import Desgaste from '../partes/Desgaste.svelte';
	import Estados from '../partes/Estados.svelte';
	import Fila from '../partes/Fila.svelte';
	import Folha from '../partes/Folha.svelte';
	import Guia from '../partes/Guia.svelte';
	import Palco from '../partes/Palco.svelte';
	import Pecas from '../partes/Pecas.svelte';
	import PorOutro from '../partes/PorOutro.svelte';
	import Rolagem from '../partes/Rolagem.svelte';
	import Termo from '../partes/Termo.svelte';
	import Texto from '../partes/Texto.svelte';
	import { arrows } from '../partes/teclas';
	import Vida from '../partes/Vida.svelte';
	import type { Foe, Hero, Row, Thing } from '../types';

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
	const wide = new MediaQuery('(min-width: 900px) and (min-height: 560px)');
	/** Room for the creature's sheet and the log beside the stage. */
	const roomy = new MediaQuery('(min-width: 1180px) and (min-height: 560px)');
	const low = new MediaQuery('(max-height: 620px)');

	// ---- What is being chosen ----
	type Pick = { kind: 'basica' | 'especial' | 'classe' | 'defender' | 'fugir' | 'ampulheta' | 'recarregar' } | { kind: 'item'; item: string } | { kind: 'trocar'; uid: number };
	let pick = $state<Pick>({ kind: 'basica' });
	let foeAim = $state(0);
	let allyAim = $state('');

	/** Weapons and shields in the bag that this hero could take up instead. */
	const spare = $derived(actor ? v.bag.filter((t) => ['arma', 'escudo'].includes(item(t.item).kind) && !broken(t)) : []);
	const fists = $derived(!!actor && barehanded(actor.weapon));
	const swallowed = $derived(actor?.weapon.item === 'punhos');
	/** The best of them, for whoever's weapon broke: what comes naturally first, then what hits harder. */
	const better = $derived.by(() => {
		if (!actor || !fists) return undefined;
		const worth = (t: Thing) => (item(t.item).abilities?.[0]?.power ?? 0) * (actor.attr[item(t.item).uses ?? 0] ?? 50) * (natural(actor.id, t.item) ? 1.2 : 1);
		return spare.filter((t) => item(t.item).kind === 'arma').sort((a, b) => worth(b) - worth(a))[0];
	});
	/** What a turn starts from: the crossbow has to be loaded, a broken weapon changed. */
	const first = $derived.by((): Pick => (acts?.load && acts.abilities[0]?.off ? { kind: 'recarregar' } : better ? { kind: 'trocar', uid: better.uid } : { kind: 'basica' }));

	// Each turn starts from there, on the creature aimed at last if it still stands. News that
	// changes nothing here leaves what was being chosen alone.
	const turn = $derived(`${f.round}:${f.at}:${f.acting}:${acts?.class.why ?? ''}:${acts?.hourglass ?? ''}:${acts?.load ?? ''}:${actor?.weapon.uid ?? ''}`);
	$effect(() => {
		void turn;
		pick = first;
		allyAim = '';
	});

	const ability = $derived(pick.kind === 'basica' ? acts?.abilities[0] : pick.kind === 'especial' ? acts?.abilities[1] : undefined);
	const basic = $derived(acts?.abilities[0]);
	/** Who the choice asks for: a creature, a hero, or nobody. */
	const asks = $derived.by((): 'inimigo' | 'aliado' | '' => {
		if (!acts || ['defender', 'fugir', 'ampulheta', 'recarregar', 'trocar'].includes(pick.kind)) return '';
		if (pick.kind === 'item') {
			const aim = item(pick.item).aim;
			return aim === 'inimigo' || aim === 'aliado' ? aim : '';
		}
		if (pick.kind === 'classe') {
			if (acts.class.side === 'inimigo') return basic?.side === 'inimigos' ? '' : 'inimigo';
			return acts.class.side === 'aliado' ? 'aliado' : '';
		}
		return ability?.side === 'inimigo' || ability?.side === 'aliado' ? ability.side : '';
	});
	const up = (e: Foe) => e.hp > 0 && !e.fled;
	/** What the choice does to each creature: a class blow has numbers of its own. */
	const aims = $derived(pick.kind === 'classe' ? acts?.class.aims : ability?.aims);
	const aimOn = (e: Foe) => aims?.find((a) => a.foe === e.id);
	const outOf = (e: Foe) => !!aimOn(e)?.out;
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
		if (pick.kind === 'defender') return (acts?.cover ?? []).map(heroKey);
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
	/** What a Perfeito adds is said next to its chance; the rest, after it. */
	const gain = $derived(acts?.ready ? '' : (/Perfeito: ([^.]+)\.?$/.exec(words ?? '')?.[1] ?? ''));
	const rest = $derived(gain ? words!.slice(0, words!.lastIndexOf('Perfeito: ')).replace(/[. ]+$/, '') : (words ?? ''));
	/** On a phone, with many of them, only the one chosen has a whole label. */
	const slim = (e: Foe) => !wide.current && stage.length > (low.current ? 1 : 2) && (everyone === 'inimigos' || !aimed.includes(foeKey(e.id)));
	/** What the choice would do to a creature: from one success to all of them. */
	function toll(e: Foe): { text: string; most: number; fells: boolean } | null {
		const d = aimOn(e)?.damage;
		if (!d || !d.some((n) => n > 0)) return null;
		const [lo, hi] = [acts?.ready ? d.at(-1)! : d[1], d.at(-1)!];
		return { text: lo === hi ? `−${hi}` : `−${lo} a ${hi}`, most: hi, fells: hi >= e.hp };
	}

	/** Nobody the choice could be for is within reach, and why. */
	const nobody = $derived.by(() => {
		if (!(asks === 'inimigo' || everyone === 'inimigos') || foes.length) return '';
		const why = [...new Set((aims ?? []).map((a) => a.far))];
		if (why.includes('você está atrás')) return `${heroName(actor?.id)} está na fileira de trás: com essa arma, só da frente.`;
		if (why.includes('voando')) return 'No ar, só armas de longe alcançam.';
		return 'Atrás dos outros, só lança, tiro e magia alcançam.';
	});

	const swap = $derived(pick.kind === 'trocar' ? v.bag.find((t) => t.uid === (pick as { uid: number }).uid) : undefined);
	const label = $derived.by(() => {
		if (!acts) return '';
		const on = asks === 'inimigo' && foe ? ` ${inName(foe.name)}` : asks === 'aliado' && ally ? ` em ${heroName(ally.id)}` : everyone ? ' em todos' : '';
		if (pick.kind === 'defender') return 'Confirmar defesa';
		if (pick.kind === 'fugir') return `Tentar fugir (${acts.flee}%)`;
		if (pick.kind === 'ampulheta') return 'Virar a Ampulheta';
		if (pick.kind === 'recarregar') return 'Recarregar a besta';
		if (pick.kind === 'trocar') return swap ? `Pegar ${item(swap.item).name}` : 'Trocar de arma';
		if (pick.kind === 'item') return `${item(pick.item).name}${on}`;
		if (pick.kind === 'classe') return `${acts.class.name}${on}`;
		return `${ability?.name ?? ''}${on}`;
	});
	const ready = $derived(
		mine &&
			!jogo.locked &&
			!ability?.off &&
			(asks !== 'inimigo' || !!foe) &&
			(asks !== 'aliado' || !!ally) &&
			!(ability?.side === 'inimigos' && !foes.length) &&
			!(pick.kind === 'classe' && (!!acts?.class.why || (acts?.class.side === 'inimigo' && !foes.length))) &&
			(pick.kind !== 'trocar' || !!swap)
	);

	/** Once something is done, the next choice starts afresh, the same hero's or not. */
	async function act(action: Parameters<typeof jogo.act>[0]) {
		if (!(await jogo.act(action))) return;
		pick = first;
	}
	function confirm() {
		if (!actor || !ready) return;
		const who = { target: asks === 'inimigo' ? foe?.id : undefined, ally: asks === 'aliado' ? ally?.id : undefined };
		if (pick.kind === 'defender') act({ type: 'defend', hero: actor.id });
		else if (pick.kind === 'fugir') act({ type: 'flee', hero: actor.id });
		else if (pick.kind === 'ampulheta') act({ type: 'hourglass', hero: actor.id });
		else if (pick.kind === 'recarregar') act({ type: 'load', hero: actor.id });
		else if (pick.kind === 'trocar') act({ type: 'equip', hero: actor.id, uid: pick.uid });
		else if (pick.kind === 'item') act({ type: 'item', hero: actor.id, item: pick.item, ...who });
		else if (pick.kind === 'classe') act({ type: 'class', hero: actor.id, ...who });
		else act({ type: 'ability', hero: actor.id, ability: pick.kind, ...who });
	}
	const canMove = $derived(mine && !!acts?.row && !jogo.locked);
	function toRow(row: Row) {
		if (actor && canMove && actor.row !== row) jogo.act({ type: 'row', hero: actor.id, row });
	}
	function onfoe(e: Foe) {
		if (mine && asks === 'inimigo' && !outOf(e) && foe?.id !== e.id) foeAim = e.id;
		else if (roomy.current) look = look === e.id ? 0 : e.id;
		else jogo.open({ kind: 'inimigo', foe: e.id });
	}
	function onhero(h: Hero) {
		if (mine && asks === 'aliado' && allies.some((a) => a.id === h.id) && ally?.id !== h.id) allyAim = h.id;
		else jogo.open({ kind: 'ficha', hero: h.id });
	}
	/** Consumables that work here, one row for each kind. */
	const usable = $derived([...new Set(v.bag.map((t) => t.item))].filter((id) => item(id).kind === 'consumivel' && item(id).where !== 'estrada'));
	const looked = $derived(jogo.sheet?.kind === 'inimigo' ? f.foes.find((e) => e.id === (jogo.sheet as { foe: number }).foe) : undefined);
	/** Each ability has a sign of its own: what it does, before what it is done with. */
	const signs = $derived.by(() => {
		if (!acts || !actor) return [];
		const sign = (a: (typeof acts.abilities)[number]) => (a.heal || a.side.startsWith('aliado') ? 'devocao' : a.side === 'inimigos' ? 'todos' : a.magic ? 'magia' : fists ? 'lutar' : glyphOf(actor.weapon.item));
		const [one, two] = acts.abilities.map(sign);
		const text = acts.abilities[1]?.text ?? '';
		const other = /Protegido/.test(text) ? 'defender' : /Atordoad|Atrapalhad/.test(text) ? 'atordoado' : /Ignora/.test(text) ? 'mira' : /Sangrando/.test(text) ? 'sangrando' : /Exposto/.test(text) ? 'exposto' : 'lutar';
		return [one, two === one ? (other === one ? 'mira' : other) : two];
	});
	/** Whoever's roll waits: whose turn it is, or somebody else's. */
	const roller = $derived(actor?.roll ? actor : fighters.find((h) => h.roll));
	/** The reason fits under the ability's name. */
	const brief = (why: string) => (/usada/i.test(why) ? 'Usada' : why.replace(/\.$/, ''));
	const uses = $derived(actor?.weapon.max && !fists ? actor.weapon.dur : null);
	const about = (h: Hero) =>
		[
			heroName(h.id),
			f.acting === h.id ? 'é a vez' : '',
			h.hp <= 0 ? 'caiu' : `${h.hp} de ${h.max} de vida`,
			`${h.brasa} de ${h.max_brasa} Brasas`,
			(f.rows[h.id] ?? h.row) === 'tras' ? 'na fileira de trás' : 'na frente',
			barehanded(h.weapon) ? 'sem arma' : '',
			f.guard.includes(h.id) ? 'em guarda' : '',
			f.cover.by && f.cover.by !== h.id && h.hp > 0 ? `${heroName(f.cover.by)} protege` : '',
			...h.status.map((s) => statusDef(s.id).name)
		]
			.filter(Boolean)
			.join(', ');

	// ---- The wide screen ----
	/** The creature shown on the right: under the mouse, or touched, or aimed at. */
	let over = $state(0);
	let look = $state(0);
	const detail = $derived(f.foes.find((e) => up(e) && e.id === (over || look)) ?? foe ?? f.foes.find(up));
	/** What has happened, the newest first. */
	let log = $state.raw<{ title: string; lines: string[] }[]>([]);
	$effect(() => {
		const t = jogo.tale;
		if (!t) return;
		const same = log[0]?.title === t.title && t.lines.length >= log[0].lines.length;
		if (same && log[0].lines.length === t.lines.length) return;
		log = [{ title: t.title, lines: [...t.lines] }, ...(same ? log.slice(1) : log)].slice(0, 24);
	});

	// ---- The keyboard ----
	const KEYS: Record<string, () => void> = {
		'1': () => choose('basica'),
		'2': () => choose('especial'),
		q: () => !acts?.class.why && choose('classe'),
		d: () => choose('defender'),
		f: () => choose('fugir'),
		i: () => jogo.open({ kind: 'usar', bySkill: false }),
		t: () => toRow((f.rows[actor!.id] ?? 'frente') === 'frente' ? 'tras' : 'frente'),
		enter: confirm,
		arrowleft: () => step(-1),
		arrowup: () => step(-1),
		arrowright: () => step(1),
		arrowdown: () => step(1)
	};
	function choose(kind: 'basica' | 'especial' | 'classe' | 'defender' | 'fugir') {
		pick = { kind };
	}
	function step(by: number) {
		const [list, now, set] = asks === 'aliado' ? [allies.map((h) => h.id), ally?.id, (id: string | number) => (allyAim = id as string)] : [foes.map((e) => e.id), foe?.id, (id: string | number) => (foeAim = id as number)];
		if (asks && list.length) set(list[(list.indexOf(now as never) + by + list.length) % list.length]);
	}
	function onkeydown(e: KeyboardEvent) {
		if (!mine || jogo.sheet || jogo.term || jogo.scene || jogo.locked || e.metaKey || e.ctrlKey || e.altKey) return;
		const at = document.activeElement as HTMLElement | null;
		// Typing in the chat, or already on a control that answers to it.
		if (at?.matches('input, textarea, [contenteditable="true"]')) return;
		const key = e.key.toLowerCase();
		if (key === 'enter' && at?.matches('button')) return;
		if (key.startsWith('arrow') && at?.closest('[role="radiogroup"]')) return;
		const go = KEYS[key];
		if (!go) return;
		e.preventDefault();
		go();
	}

	// ---- How much of the field is covered ----
	let topH = $state(0);
	let heroesH = $state(0);
	let height = $state(0);
	/** The panel is as tall as the tallest actions so far, whoever acts and whatever plays, so the
	 *  stage never jumps: from the first moment, by its own CSS, and from one fight to the next. */
	let tall = $state(last.w === innerWidth && last.h === innerHeight ? last.tall : 0);
	$effect(() => {
		if (!mine || height <= tall) return;
		tall = height;
		last = { w: innerWidth, h: innerHeight, tall };
	});
	const pad = $derived(wide.current ? { top: topH + 14, right: roomy.current ? 324 : 12, bottom: Math.max(tall, 172) + 28, left: 264 } : { top: topH + 8, right: 0, bottom: heroesH + 6, left: 0 });
	/** The day is as old as how many have had their turn. */
	const late = $derived(['vila', 'porta', 'torre', 'cume'].includes(f.scene) || !fighters.length ? 0.3 : fighters.filter((h) => h.done).length / fighters.length);
</script>

<!-- In another window it is measured again. -->
<svelte:window onresize={() => (tall = height = 0)} {onkeydown} />

{#snippet tag(e: Foe)}
	<CartaoInimigo foe={e} brief={slim(e)} toll={mine && aimed.includes(foeKey(e.id)) ? toll(e) : null} aimed={aimed.includes(foeKey(e.id))} open={mine && asks === 'inimigo' && !outOf(e)} out={mine && outOf(e) ? (aimOn(e)?.far ?? 'fora de alcance') : ''} onpick={() => onfoe(e)} onlook={(on) => (over = on ? e.id : over === e.id ? 0 : over)} />
{/snippet}
{#snippet key(k: string)}{#if wide.current}<kbd>{k}</kbd>{/if}{/snippet}
{#snippet creature(e: Foe)}
	<p>Nível {e.level} · {e.row === 'tras' ? 'fileira de trás' : 'fileira da frente'}</p>
	<Vida hp={e.hp} max={e.max} foe />
	<p class="nv-muted"><Termo id="armadura">Armadura</Termo> {e.armor} · Resistência {e.resist}</p>
	<p class="nv-muted"><Termo id="presteza">Presteza</Termo> {e.speed} · acerta {e.aim}% por slot</p>
{/snippet}
{#snippet more(e: Foe)}
	{#if e.trait}<p>{e.trait}</p>{/if}
	{#if e.no_stun}<p class="nv-muted">Não fica Atordoado: só Atrapalhado.</p>{/if}
	{#if e.status.length}<Estados list={e.status} words />{/if}
	{@const things = [e.weapon, e.shield, e.outfit].filter((t): t is Thing => !!t)}
	{#if things.length}
		<h3>O que carrega</h3>
		{#each things as t (t.uid)}<div class="thing"><Item id={t.item} size={22} /><span><b>{item(t.item).name}</b><Desgaste thing={t} words /></span></div>{/each}
		<p class="nv-muted">O que não quebrar fica para vocês. Sem a arma, ele bate mais fraco.</p>
	{/if}
	<h3>O que costuma fazer</h3>
	{#each e.moves as m (m.name)}<p class="move"><b>{m.name}.</b> <Texto text={m.text} /></p>{/each}
{/snippet}

<div class="fight" class:wide={wide.current} style="--panel: {Math.max(tall, 172)}px; --now: {height}px">
	<div class="field">
		<Palco heroes={fighters} foes={stage} rows={f.rows} acting={f.acting ?? ''} scene={f.scene} {late} {pad} {aimed} threat={jogo.act_?.on} out={(e) => mine && outOf(e)} {tag} {onhero} {onfoe} />
		<div class="top" bind:offsetHeight={topH}><Fila /></div>
		<div class="notes"><Guia choosing={mine && !!acts} /></div>
		<div class="heroes" bind:offsetHeight={heroesH}>
			{#each fighters as h (h.id)}
				{@const down = h.hp <= 0 && !jogo.falling.includes(h.id)}
				<button class="hero {jogo.fx[heroKey(h.id)] ?? ''}" class:now={f.acting === h.id} class:down class:threat={jogo.act_?.on.includes(h.id)} class:aimed={aimed.includes(heroKey(h.id))} class:open={mine && asks === 'aliado' && allies.some((a) => a.id === h.id)} onclick={() => onhero(h)} aria-label={about(h)}>
					{#if wide.current}<Retrato id={h.id} size={46} ring={f.acting === h.id ? '#ffe3a6' : '#8a6533'} />{/if}
					<span class="plate">
						<span class="name"><span>{heroName(h.id)}</span>{#if f.guard.includes(h.id)}<Glifo nome="defender" size={13} />{/if}{#if f.cover.by && f.cover.by !== h.id && h.hp > 0}<Retrato id={f.cover.by} size={14} />{/if}{#if wide.current}<small>{rowName[f.rows[h.id] ?? h.row]}</small>{/if}</span>
						<Vida hp={h.hp} max={h.max} small />
						<span class="line"><Brasas n={h.brasa} max={h.max_brasa} sparks={h.sparks} size={wide.current ? 16 : 14} />{#if wide.current}<Pecas things={[h.weapon, h.shield, h.outfit]} size={20} />{:else if broken(h.weapon)}<Pecas things={[h.weapon]} size={14} />{/if}</span>
					</span>
					{#if h.status.length}<span class="st"><Estados list={h.status} size={12} /></span>{/if}
				</button>
			{/each}
		</div>
		{#if roomy.current}
			<aside class="side nv-wood">
				{#if detail}
					<h2>{detail.name}</h2>
					{@render creature(detail)}
					<div class="rest-of">{@render more(detail)}</div>
				{/if}
				{#if log.length}
					<div class="log">
						<h3>O que aconteceu</h3>
						{#each log as l, i (log.length - i)}<p><b>{l.title}</b>{l.lines.length ? `. ${l.lines.join('. ')}` : ''}</p>{/each}
					</div>
				{/if}
			</aside>
		{/if}
	</div>

	<div class="panel nv-wood" bind:offsetHeight={height} style:min-height={tall ? `${tall}px` : undefined}>
		{#if !inside && jogo.controlled.length}<p class="far">{ran ? 'Quem fugiu espera a luta acabar.' : 'Você está longe demais para ajudar.'}</p>{/if}
		{#if mine && acts && actor}
			{@const row = f.rows[actor.id] ?? actor.row}
			<div class="who">
				<button class="held" class:warn={fists || (uses !== null && uses <= 3)} onclick={() => jogo.open({ kind: 'ficha', hero: actor.id })} aria-label="{heroName(actor.id)}, com {fists ? 'os punhos' : item(actor.weapon.item).name}. Abrir a ficha">
					{#if fists}<Glifo nome="fraco" size={22} />{:else}<Item id={actor.weapon.item} size={22} />{/if}
					<span>
						<b>{fists && !swallowed ? `${item(actor.weapon.item).name}: quebrou` : item(actor.weapon.item).name}</b>
						{#if fists}<small>{swallowed ? 'O sapo engoliu a arma' : 'Luta com os punhos'}</small>
						{:else if uses !== null && uses <= 3}<small>{uses === 1 ? 'Falta 1 uso' : `Faltam ${uses} usos`} para quebrar</small>
						{:else if actor.foreign}<small>Fora do ofício: −10%</small>
						{:else}<Desgaste thing={actor.weapon} />{/if}
					</span>
				</button>
				<div class="rows" role="radiogroup" aria-label="Fileira de {heroName(actor.id)}" title={canMove ? 'Trocar de fileira (T): de graça, uma vez por turno' : 'Já trocou de fileira neste turno'}>
					{#each ['tras', 'frente'] as const as r (r)}<button role="radio" aria-checked={row === r} class:on={row === r} disabled={!canMove && row !== r} onclick={() => toRow(r)}>{rowName[r]}</button>{/each}
				</div>
			</div>
			<div class="what">
				{#if nobody && pick.kind !== 'classe'}<p><b>Ninguém ao alcance.</b></p><p class="nv-muted">{nobody}</p>
				{:else if ability?.off}<p><b>{ability.off}</b></p>
				{:else if shown}
					<p>{#if strong}<b>{acts.ready ? spread.at(-1) : spread.slice(1).join(' / ')}</b> <Termo id="dano">de {shown.heal ? 'cura' : 'dano'}{shown.magic ? ' mágico' : ''}</Termo> ·{' '}{/if}{#if acts.ready}Perfeito, sem rolar{:else}{shown.slots} <Termo id="slot">{shown.slots > 1 ? 'slots' : 'slot'}</Termo> a {chance}%{/if}</p>
					<p class="nv-muted">{#if moved}<b>{moved}</b>{' · '}{/if}{#if !acts.ready}<Termo id="perfeito">Perfeito</Termo> {atLeast(shown.slots, shown.slots, chance)}%{#if gain}: <Texto text={gain} />{/if}{#if shown.slots > 1}{' · '}{shown.slots - 1} ou mais {atLeast(shown.slots - 1, shown.slots, chance)}%{/if}{/if}{#if rest}{acts.ready ? '' : ' · '}<Texto text={rest ?? ''} />{/if}</p>
				{:else if pick.kind === 'classe'}<p><Texto text={acts.class.text} /></p>
				{:else if pick.kind === 'item'}<p><Texto text={item(pick.item).text ?? ''} /></p>
				{:else if pick.kind === 'recarregar'}<p><b>A besta está descarregada.</b> Recarregar gasta a vez.</p>
				{:else if pick.kind === 'trocar' && swap}<p><b>{item(swap.item).name}:</b> {compare(actor, swap.item)}</p><p class="nv-muted">Trocar gasta a vez.</p>
				{:else if pick.kind === 'defender'}<p><b>Metade do dano</b> até a próxima vez de {heroName(actor.id)}{#if acts.cover?.length}. O escudo também protege {acts.cover.map(heroName).join(' e ')}{/if}.</p><p class="nv-muted">{#if acts.spark}Atacaram {heroName(actor.id)} há pouco: ganha também 1 <Termo id="faisca">Faísca</Termo>.{:else}Sem <Termo id="faisca">Faísca</Termo>: {heroName(actor.id)} não foi alvo há pouco.{/if}</p>
				{:else if pick.kind === 'fugir'}<p><b>{acts.flee}% de chance.</b> Só {heroName(actor.id)} sai da luta, e perde os passos do dia.</p><p class="nv-muted">Se falhar, gasta a vez.</p>
				{:else if pick.kind === 'ampulheta'}<p>{heroName(actor.id)} age duas vezes neste turno. <span class="nv-muted">Uma vez por combate.</span></p>{/if}
			</div>
			<div class="picks" role="radiogroup" aria-label="Ações de {heroName(actor.id)}" use:arrows>
				{#each acts.abilities as a, i (a.id)}
					<button role="radio" aria-checked={pick.kind === a.id} class:on={pick.kind === a.id} onclick={() => (pick = { kind: a.id })}>
						<Glifo nome={signs[i]} size={18} /><span>{a.name}{#if a.off}<small>{brief(a.off)}</small>{/if}</span>{@render key(`${i + 1}`)}
					</button>
				{/each}
				<button role="radio" aria-checked={pick.kind === 'classe'} class="class" class:on={pick.kind === 'classe'} disabled={!!acts.class.why} onclick={() => (pick = { kind: 'classe' })}>
					<Glifo nome="coroa" size={18} /><span>{acts.class.name}{#if acts.class.why}<small>{brief(acts.class.why)}</small>{/if}</span>{@render key('Q')}
				</button>
			</div>
			<button class="nv-btn main go" disabled={!ready} onclick={confirm}>{label}{@render key('Enter')}</button>
			<div class="rest">
				{#if acts.load && pick.kind !== 'recarregar'}<button class="nv-btn small" disabled={jogo.locked} onclick={() => (pick = { kind: 'recarregar' })}><Glifo nome="besta" size={16} />Recarregar</button>{/if}
				<button class="nv-btn small" class:on={pick.kind === 'item' || pick.kind === 'trocar'} disabled={jogo.locked || (!usable.length && !spare.length)} onclick={() => jogo.open({ kind: 'usar', bySkill: false })}><Glifo nome="alforje" size={16} />Item{@render key('I')}</button>
				{#each [['defender', 'defender', 'Defender', 'D'], ['fugir', 'fugir', 'Fugir', 'F'], ...(acts.hourglass ? [['ampulheta', 'ampulheta', 'Ampulheta', '']] : [])] as [kind, glyph, name, k] (kind)}
					<button class="nv-btn small" class:on={pick.kind === kind} aria-pressed={pick.kind === kind} disabled={jogo.locked} onclick={() => (pick = pick.kind === kind ? first : { kind: kind as 'defender' })}><Glifo nome={glyph} size={16} />{name}{#if k}{@render key(k)}{/if}</button>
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
						{#if roller}{jogo.can(roller.id) ? 'Decida sobre os slots que falharam.' : `${jogo.waited(roller.owner)} está decidindo.`}
						{:else}Vez de {heroName(actor.id)}, com {jogo.waited(actor.owner)}.{/if}
					{:else}&nbsp;{/if}
				</p>
			{/if}
			{#if jogo.playing}<p class="nv-muted skip" class:under={jogo.roll}>Toque para adiantar.</p>
			{:else}<div class="stand"><PorOutro hero={roller ?? actor} /></div>{/if}
		{/if}
		<Rolagem docked />
	</div>
</div>

{#if looked}
	<Folha title={looked.name} onclose={jogo.close}>
		<div class="look"><Figura tipo="inimigo" id={looked.def} height={130} /><div>{@render creature(looked)}</div></div>
		{@render more(looked)}
	</Folha>
{:else if jogo.sheet?.kind === 'usar' && mine && actor}
	<Folha title="Usar um item" onclose={jogo.close}>
		<p class="nv-muted">Usar um item ou trocar de arma gasta a vez.</p>
		{#each usable as id (id)}
			{@const n = v.bag.filter((t) => t.item === id).length}
			<button class="nv-row" onclick={() => ((pick = { kind: 'item', item: id }), jogo.close())}>
				<Item {id} size={26} /><span class="grow"><b>{item(id).name}{n > 1 ? ` (${n})` : ''}</b><small>{item(id).text}</small></span>
			</button>
		{:else}<p>Nada no alforje serve aqui.</p>{/each}
		{#if spare.length}
			<h3>Trocar de arma ou escudo</h3>
			{#each spare as t (t.uid)}
				<button class="nv-row" onclick={() => ((pick = { kind: 'trocar', uid: t.uid }), jogo.close())}>
					<Item id={t.item} size={26} />
					<span class="grow"><b>{item(t.item).name}{natural(actor.id, t.item) ? '' : ' · fora do ofício'}</b><small>{compare(actor, t.item)}{typeRule[item(t.item).type ?? ''] ? `. ${typeRule[item(t.item).type!]}` : ''}</small><Desgaste thing={t} words /></span>
				</button>
			{/each}
		{/if}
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
	/* Between the top and the actions, over whatever is there. */
	.notes {
		position: absolute;
		inset: 0;
		z-index: 5;
		pointer-events: none;
	}
	.notes > :global(*) {
		pointer-events: auto;
	}
	.wide .notes {
		bottom: calc(max(var(--panel), var(--now)) + 24px);
	}
	.top {
		position: relative;
		z-index: 2;
		align-self: center;
		display: flex;
		flex-direction: column;
		pointer-events: none;
	}
	.heroes {
		position: relative;
		z-index: 2;
		display: flex;
		gap: 6px;
		flex: none;
		margin-top: auto;
		padding: 6px 8px;
		pointer-events: none;
	}
	.heroes > * {
		pointer-events: auto;
	}
	.hero {
		position: relative;
		flex: 1 1 0;
		min-width: 0;
		max-width: 190px;
		display: flex;
		align-items: center;
		padding: 0;
		border: 0;
		background: none;
	}
	.line {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 6px;
	}
	.plate {
		width: 100%;
		min-width: 0;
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
	.name > span {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.name small {
		margin-left: auto;
		font: 600 13px/1 var(--sans);
		color: #d3bd96;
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
		min-height: calc(280px + var(--safe-bottom));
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
	/* What they hold, how long it lasts, and the row they fight in. */
	.who {
		display: flex;
		align-items: stretch;
		gap: 8px;
	}
	.held {
		flex: 1;
		min-width: 0;
		min-height: 44px;
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 2px 8px 2px 4px;
		border: 1px solid var(--nv-line);
		border-radius: 7px;
		background: rgba(20, 12, 9, 0.35);
		text-align: left;
	}
	.held > span {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 3px;
	}
	.held b {
		font-size: 15.5px;
		line-height: 1.05;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.held small {
		font-size: 13.5px;
		line-height: 1;
		color: var(--nv-ink-2);
	}
	.warn {
		border-color: #ff8f7a;
	}
	.warn small {
		color: #ffb3a4;
		font-weight: 700;
	}
	.rows {
		flex: none;
		display: flex;
		border: 1.5px solid #8a6533;
		border-radius: 7px;
		overflow: hidden;
	}
	.rows button {
		min-width: 58px;
		min-height: 44px;
		padding: 0 8px;
		border: 0;
		background: #33251f;
		font-size: 15px;
		font-weight: 700;
	}
	.rows .on {
		background: linear-gradient(#b8692c, #6a3414);
		color: #fff6e6;
	}
	.rows button:disabled {
		color: var(--nv-off);
	}
	kbd {
		margin-left: 6px;
		padding: 1px 5px 2px;
		border: 1px solid rgba(241, 208, 138, 0.5);
		border-radius: 4px;
		background: rgba(20, 12, 9, 0.5);
		color: #f1d08a;
		font: 700 12px/1.1 var(--sans);
		opacity: 0;
		transition: opacity 0.15s;
	}
	@media (hover: hover) and (pointer: fine) {
		.panel:hover kbd,
		button:focus-visible kbd {
			opacity: 1;
		}
	}
	.thing {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.thing > span {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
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
			gap: 5px;
			min-height: calc(228px + var(--safe-bottom));
			padding-bottom: calc(5px + var(--safe-bottom));
			padding-top: 5px;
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
			height: 43px;
			font-size: 15px;
			line-height: 1.1;
		}
		.what .nv-muted {
			font-size: 13px;
			line-height: 1.05;
		}
		.heroes {
			padding-block: 3px;
		}
		.plate {
			gap: 2px;
			padding-block: 3px;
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
	/* A phone on its side: too short for one over the other. */
	@media (min-width: 560px) and (max-height: 559px) {
		.fight {
			flex-direction: row;
		}
		.field {
			flex: 1.35;
		}
		.panel {
			flex: 1;
			min-height: 0;
			padding: calc(6px + var(--safe-top)) 10px 8px;
			overflow-y: auto;
			border-top: 0;
			border-left: 3px solid #b98a42;
		}
		.picks button {
			flex-direction: row;
			min-height: 44px;
			padding: 4px;
			font-size: 14px;
		}
		.picks button :global(svg),
		.rest :global(.nv-btn svg) {
			display: none;
		}
	}
	/* A wide screen: the stage is all of it, and the rest floats around. */
	.wide .field {
		position: absolute;
		inset: 0;
	}
	.wide .top {
		margin-top: 6px;
	}
	.wide .heroes {
		position: absolute;
		left: 20px;
		top: 84px;
		width: 236px;
		flex-direction: column;
		gap: 12px;
		margin: 0;
		padding: 0;
	}
	.wide .hero {
		flex: none;
		width: 100%;
		max-width: none;
		gap: 8px;
	}
	.wide .plate {
		gap: 5px;
		padding: 7px 9px;
	}
	.wide .name {
		font-size: 21px;
	}
	.wide .st {
		top: calc(100% - 4px);
		bottom: auto;
		right: 8px;
		z-index: 1;
	}
	.side {
		position: absolute;
		z-index: 2;
		right: 20px;
		top: 84px;
		bottom: calc(var(--panel) + 40px);
		width: 292px;
		display: flex;
		flex-direction: column;
		gap: 7px;
		padding: 14px 16px;
		border: 2.5px solid #b98a42;
		border-radius: 10px;
		box-shadow: 0 0 0 1.5px #2b1f1a, 0 10px 26px rgba(20, 12, 9, 0.45);
		font-size: 15.5px;
		overflow: hidden;
	}
	.side h2 {
		margin: 0;
		font: 700 25px/1.05 var(--nv-serif);
		color: #f8d894;
	}
	.side h3 {
		font-size: 18px;
		color: #f1d08a;
	}
	.side *,
	.side {
		scrollbar-width: thin;
		scrollbar-color: #8a6533 transparent;
	}
	.rest-of {
		flex: 1 1 auto;
		min-height: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
		overflow-y: auto;
	}
	.log {
		flex: 0 1 34%;
		min-height: 90px;
		padding-top: 6px;
		border-top: 1px solid var(--nv-line);
		overflow-y: auto;
		font-size: 14.5px;
		line-height: 1.25;
	}
	.log h3 {
		margin-top: 0;
	}
	.log p {
		padding-top: 5px;
		color: var(--nv-ink-2);
	}
	.log p:first-of-type {
		color: var(--nv-ink);
	}
	.wide .panel {
		position: absolute;
		z-index: 3;
		left: 50%;
		bottom: 16px;
		width: min(980px, 100vw - 40px);
		min-height: 172px;
		transform: translateX(-50%);
		display: grid;
		grid-template-columns: minmax(270px, 36%) 1fr;
		grid-template-areas: 'who picks' 'what picks' 'go rest';
		align-content: center;
		gap: 10px 18px;
		padding: 14px 18px;
		border: 2.5px solid #b98a42;
		border-radius: 12px;
		box-shadow: 0 0 0 1.5px #2b1f1a, inset 0 14px 18px -12px rgba(0, 0, 0, 0.6), 0 10px 26px rgba(20, 12, 9, 0.5);
	}
	/* A roll takes the whole panel, which grows with it. */
	.wide .panel:has(:global(.veil)) > :global(:not(.veil)) {
		display: none;
	}
	.wide .who {
		grid-area: who;
	}
	.wide .what {
		grid-area: what;
		height: 58px;
	}
	.wide .picks {
		grid-area: picks;
	}
	.wide .picks button {
		min-height: 104px;
		font-size: 17.5px;
	}
	.wide .picks button :global(svg) {
		width: 32px;
		height: 32px;
	}
	.wide .picks kbd {
		position: absolute;
		top: 6px;
		right: 6px;
	}
	.wide .go {
		grid-area: go;
		position: relative;
	}
	.wide .go kbd {
		position: absolute;
		right: 16px;
	}
	.wide .rest {
		grid-area: rest;
	}
	.wide .wait,
	.wide .tale,
	.wide .skip,
	.wide .stand,
	.wide .far {
		grid-column: 1 / -1;
	}
	@media (hover: hover) and (pointer: fine) {
		.picks button:hover:not(:disabled, .on),
		.rows button:hover:not(:disabled, .on),
		.held:hover {
			border-color: #ffe3a6;
			filter: brightness(1.12);
		}
	}
</style>
