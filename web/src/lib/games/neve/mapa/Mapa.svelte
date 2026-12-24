<script lang="ts" module>
	import type RelevoType from './Relevo.svelte';
	/** Once loaded, the model is there at once every time the map comes back. */
	let loaded: typeof RelevoType | null = null;
</script>

<script lang="ts">
	// The road north: a tall board of hexes, south at the bottom, dragged with a finger and
	// brought near with two (camera.ts). Only what somebody has seen is drawn; the rest is blank
	// paper. Tapping a hex picks it as the destination; with a keyboard, the arrows walk a cursor,
	// Enter picks, + and - come near and go far.
	// Who chose the map in relief sees a model of the same land over it (Relevo.svelte), and this
	// board stays for when the model can't be shown.
	import { onMount, untrack } from 'svelte';
	import { reducedMotion } from '$lib/feel.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { pintada } from '../art/pintadas';
	import { heroName, regions } from '../dados';
	import { mapa, pedido } from '../graficos.svelte';
	import { useJogo } from '../jogo.svelte';
	import type { Hero, Place, Step } from '../types';
	import { Camera } from './camera';
	import { center, height, key, next, outline, R, width, W } from './hex';
	import Marcador from './Marcador.svelte';
	import Tempo from './Tempo.svelte';
	import type Relevo from './Relevo.svelte';
	import Terrenos from './Terrenos.svelte';

	let { target, onpick, ongo, colors, storm = false, top = 0, bottom = 0, side = 0 }: { storm?: boolean; /** How much of it is under what floats over the map. */ top?: number; bottom?: number; side?: number; target: { x: number; y: number } | null; onpick: (x: number, y: number) => void; ongo: () => void; colors: Record<string, string> } = $props();

	const jogo = useJogo();
	const map = $derived(jogo.v.map!);
	const w = $derived(width(map.cols));
	const h = $derived(height(map.rows));
	const at = $derived(new Map(map.tiles.map((t) => [key(t.x, t.y), t])));
	const places = $derived(new Map(map.places.map((p) => [key(p.x, p.y), p])));
	const current = $derived(jogo.current);
	const reach = $derived<Map<string, Step>>(new Map((current && !jogo.playing ? (jogo.v.reach[current.id] ?? []) : []).map((s) => [key(s.x, s.y), s])));
	const path = $derived.by((): [number, number][] => {
		const s = target && reach.get(key(target.x, target.y));
		if (!s || !current) return [];
		const pts: [number, number][] = [[current.x, current.y]];
		for (let i = 0; i < s.way.length; i += 2) pts.push([s.way[i], s.way[i + 1]]);
		return pts;
	});
	const way = $derived(path.length ? path.map(([x, y]) => center(x, y, map.rows)) : null);

	const hex = outline(R - 0.6);
	const full = outline(R + 0.4);
	const hash = (x: number, y: number) => ((x * 73 + y * 151 + x * y * 31) % 97) / 97;

	// The road is one line through the hexes it crosses.
	const roads = $derived.by(() => {
		let d = '';
		for (const t of map.tiles) {
			if (t.t !== 'estrada') continue;
			const c = center(t.x, t.y, map.rows);
			const s = t.y & 1;
			for (const [nx, ny] of [[t.x + 1, t.y], [t.x - 1 + s, t.y + 1], [t.x + s, t.y + 1]]) {
				if (at.get(key(nx, ny))?.t !== 'estrada') continue;
				const n = center(nx, ny, map.rows);
				d += `M${c.cx.toFixed(1)} ${c.cy.toFixed(1)}L${n.cx.toFixed(1)} ${n.cy.toFixed(1)}`;
			}
			d += `M${c.cx.toFixed(1)} ${c.cy.toFixed(1)}h.01`;
		}
		return d;
	});
	const symbol = (t: string, y: number) => (t === 'floresta' && y >= 24 ? 'pinhal' : t);
	// A painted patch of ground listed in figuras.json ("mapa/terreno/<name>") takes a symbol's
	// place; where the ice has come, its winter version ("<name>_inverno") if there is one.
	const patch = (name: string, cold = false) => (cold && pintada(`mapa/terreno/${name}_inverno`)) || pintada(`mapa/terreno/${name}`);
	/** The first frozen row: its southern edges are the front of the ice. */
	const front = $derived(Math.ceil(jogo.v.ice.row));
	const brink = `M${-W / 2} ${R / 2}L0 ${R}L${W / 2} ${R / 2}`;

	// Creatures stand on the map as portraits, not as drawings in it.
	const CROWDS = ['grupo', 'pressagio', 'patrulha'];
	const crowds = $derived(map.places.filter((p) => CROWDS.includes(p.kind) && !p.done && p.foes?.length));
	const marks = $derived(map.places.filter((p) => !CROWDS.includes(p.kind)));
	/** Where somebody said they mean to go. */
	const flags = $derived(jogo.v.heroes.filter((o) => o.goal && !(o.goal.x === o.x && o.goal.y === o.y)));
	const pc = (x: number, y: number) => {
		const c = center(x, y, map.rows);
		return `left: ${(c.cx / w) * 100}%; top: ${(c.cy / h) * 100}%`;
	};
	/** Heroes on the same hex stand side by side. */
	function shift(o: Hero): string {
		const same = jogo.v.heroes.filter((b) => b.x === o.x && b.y === o.y);
		const i = same.findIndex((b) => b.id === o.id);
		const n = same.length;
		const crowd = places.get(key(o.x, o.y)) ? 13 : 0;
		const [dx, dy] = n === 1 ? [0, crowd] : [(i - (n - 1) / 2) * 21, (n === 3 && i === 1 ? -9 : 7) + crowd];
		return `--dx: ${dx}px; --dy: ${dy}px`;
	}

	// ---- The model ----
	let Model = $state.raw<typeof Relevo | null>(loaded);
	/** It couldn't be shown: the drawn board stays for the rest of this visit. */
	let failed = $state(false);
	const relief = $derived(!failed && mapa() === 'relevo');
	/** The model is there to be seen; the drawn board shows until then. */
	let ready = $state(false);
	let model = $state<Relevo>();
	/** The model takes a moment the first time: past it, the drawn board shows meanwhile. */
	let late = $state(false);
	$effect(() => {
		const t = setTimeout(() => (late = true), 700);
		return () => clearTimeout(t);
	});
	$effect(() => {
		// Asked for by hand, it is tried again.
		if (pedido.mapa) failed = false;
	});
	$effect(() => {
		if (!relief) {
			ready = false;
			return;
		}
		import('./Relevo.svelte').then(
			(m) => (Model = loaded = m.default),
			() => (failed = true)
		);
	});
	const deep = $derived(relief && ready);

	// ---- Where it is looked at from ----
	/** Whom the map follows: whoever only watches follows the first of the company. */
	const eyed = $derived(current ?? jogo.v.heroes[0]);
	let box = $state<HTMLDivElement>();
	let sheet = $state<HTMLDivElement>();
	let frame = $state({ w: 0, h: 0 });
	/** How large the board is laid out: a pinch only stretches that picture, and it is drawn again,
	 *  sharp, once the fingers are still. */
	let laid = $state(1);
	let settle: ReturnType<typeof setTimeout> | undefined;
	/** For the buttons: how near it is, and whether whoever is chosen is out of sight. */
	let near = $state({ least: false, most: false });
	const fit = $derived(Math.min(frame.w, 640) / w);
	const camera = new Camera(() => {
		if (deep) model?.look();
		else lay();
		const now = { least: camera.k <= camera.farthest + 0.005, most: camera.k >= camera.nearest - 0.005 };
		if (now.least !== near.least || now.most !== near.most) near = now;
	});
	function lay() {
		if (!sheet || !frame.w) return;
		const s = camera.scale;
		const x = camera.middle - camera.x * s + camera.over.x * 0.35;
		const y = camera.eye - camera.y * s + camera.over.y * 0.35;
		sheet.style.transform = `translate3d(${x.toFixed(2)}px, ${y.toFixed(2)}px, 0) scale(${(camera.k / laid).toFixed(4)})`;
		// The faces grow with the land, but less: told from afar, and never over all of it from near.
		sheet.style.setProperty('--face', ((camera.k ** 0.5 * laid) / camera.k).toFixed(3));
		sheet.style.setProperty('--coin', (camera.k ** -0.5).toFixed(3));
		sheet.classList.toggle('afar', camera.k < 0.72);
		clearTimeout(settle);
		if (Math.abs(camera.k - laid) > 0.001) settle = setTimeout(() => (laid = camera.k), 160);
	}
	$effect(() => {
		void laid;
		lay();
	});
	$effect(() => {
		const land = deep && model ? { w, h, ...model.land(frame.w) } : { w, h, fit, flat: 1 };
		const at = { w: frame.w, h: frame.h, top, bottom, side };
		if (at.w) untrack(() => camera.size(at, land));
	});
	export function show(x: number, y: number, smooth = true) {
		const c = center(x, y, map.rows);
		camera.go(c.cx, c.cy, { smooth });
	}
	/** Whether a hex is in the lower half of what is showing. */
	export function low(x: number, y: number): boolean {
		return center(x, y, map.rows).cy > camera.y;
	}
	/** Back to whoever is chosen, as near as at the start; from there, the whole road. */
	function home() {
		if (!eyed) return;
		const c = center(eyed.x, eyed.y, map.rows);
		camera.go(c.cx, c.cy, { k: camera.snug });
	}

	onMount(() => {
		const node = box!;
		const watch = new ResizeObserver(() => (frame = { w: node.clientWidth, h: node.clientHeight }));
		watch.observe(node);
		// A wheel comes in steps and brings the land near; two fingers on a trackpad drag it. How
		// a turn of it begins tells one from the other.
		let last = 0;
		let steps = false;
		const wheel = (e: WheelEvent) => {
			e.preventDefault();
			const r = node.getBoundingClientRect();
			const at = { x: e.clientX - r.x, y: e.clientY - r.y };
			if (e.timeStamp - last > 220) steps = e.deltaMode !== 0 || (!e.deltaX && Math.abs(e.deltaY) >= 60);
			last = e.timeStamp;
			if (e.ctrlKey) camera.zoom(Math.exp(-e.deltaY * 0.012), at);
			else if (steps) camera.zoom(e.deltaY > 0 ? 1 / 1.22 : 1.22, at, true);
			else camera.move(-e.deltaX, -e.deltaY);
		};
		// Safari on a computer tells of a pinch in its own way.
		let was = 1;
		const pinch = (e: Event) => {
			e.preventDefault();
			const { scale, clientX, clientY } = e as Event & { scale: number; clientX: number; clientY: number };
			if (e.type === 'gesturechange' && !camera.held) {
				const r = node.getBoundingClientRect();
				camera.zoom(scale / was, { x: clientX - r.x, y: clientY - r.y });
			}
			was = e.type === 'gesturechange' ? scale : 1;
		};
		node.addEventListener('wheel', wheel, { passive: false });
		for (const k of ['gesturestart', 'gesturechange', 'gestureend']) node.addEventListener(k, pinch, { passive: false });
		return () => {
			watch.disconnect();
			clearTimeout(settle);
			camera.stop();
		};
	});
	let grabbed = $state(false);
	function drag(e: PointerEvent) {
		if (e.pointerType === 'mouse' && !e.buttons) return lift(e);
		if (!camera.drag(e, box!.getBoundingClientRect())) return;
		grabbed = true;
		box!.setPointerCapture(e.pointerId);
	}
	function lift(e: PointerEvent) {
		camera.up(e);
		grabbed = false;
	}
	/** The end of a drag is no tap on what it ends over. */
	function drop(e: MouseEvent) {
		if (!camera.drop(e)) return;
		e.stopPropagation();
		e.preventDefault();
	}
	let seen = '';
	$effect(() => {
		if (!eyed || !frame.w) return;
		const id = `${eyed.id}:${eyed.x},${eyed.y}`;
		const first = !seen;
		if (id === seen) return;
		seen = id;
		const { x, y } = eyed;
		untrack(() => show(x, y, !first));
	});

	// ---- The keyboard ----
	let cursor = $state<{ x: number; y: number } | null>(null);
	const describe = (x: number, y: number): string => {
		const t = at.get(key(x, y));
		if (!t) return 'Ninguém viu ainda';
		const names: Record<string, string> = { estrada: 'estrada', campo: 'campo', floresta: 'floresta', charco: 'charco', encosta: 'encosta', neve_funda: 'neve funda', agua: 'água', penhasco: 'penhasco' };
		const p = places.get(key(x, y));
		const s = reach.get(key(x, y));
		const who = jogo.v.heroes.filter((o) => o.x === x && o.y === y).map((o) => heroName(o.id));
		return [p?.name, names[t.t] ?? t.t, who.join(', '), s ? `${s.cost} ${s.cost === 1 ? 'passo' : 'passos'}` : 'fora de alcance hoje'].filter(Boolean).join(', ');
	};
	function onkey(e: KeyboardEvent) {
		const dirs: Record<string, 'cima' | 'baixo' | 'esquerda' | 'direita'> = { ArrowUp: 'cima', ArrowDown: 'baixo', ArrowLeft: 'esquerda', ArrowRight: 'direita' };
		const dir = dirs[e.key];
		if (dir) {
			e.preventDefault();
			const from = cursor ?? target ?? (current ? { x: current.x, y: current.y } : { x: 3, y: 0 });
			const [x, y] = next(from.x, from.y, dir);
			if (x < 0 || y < 0 || x >= map.cols || y >= map.rows) return;
			cursor = { x, y };
			jogo.said = describe(x, y);
			show(x, y);
		} else if ((e.key === 'Enter' || e.key === ' ') && cursor) {
			e.preventDefault();
			// On the hex already chosen, Enter goes there.
			if (target && target.x === cursor.x && target.y === cursor.y) ongo();
			else onpick(cursor.x, cursor.y);
		} else if (e.key === '+' || e.key === '=') camera.zoom(1.3, undefined, true);
		else if (e.key === '-') camera.zoom(1 / 1.3, undefined, true);
		else if (e.key === '0') home();
	}

	// A tap on one of this person's heroes chooses them, unless they stand where the hero already
	// chosen could go: then it picks the place, and a second tap chooses the one standing there.
	function tap(o: Hero) {
		const there = target?.x === o.x && target?.y === o.y;
		if (!jogo.can(o.id) || o.id === current?.id || (!there && reach.has(key(o.x, o.y)))) onpick(o.x, o.y);
		else jogo.sel = o.id;
	}

	const label = (p: Place) => `${p.name}${p.foes?.length ? `: ${p.foes.map((f) => f.name).join(', ')}` : ''}`;
</script>

{#snippet token(o: Hero)}
	<button class="token" class:mine={jogo.can(o.id)} class:sel={current?.id === o.id} class:done={o.done} style={deep ? undefined : `${pc(o.x, o.y)}; ${shift(o)}`} tabindex="-1" onclick={() => tap(o)} aria-label="{heroName(o.id)}{o.done ? ', acampou' : ''}">
		<Retrato id={o.id} size={32} ring={jogo.can(o.id) ? '#c98f45' : '#6f93b8'} twice={current?.id === o.id} />
	</button>
{/snippet}
{#snippet foes(p: Place)}
	<span class="crowd" class:omen={p.kind === 'pressagio'} style={deep ? undefined : pc(p.x, p.y)} role="img" aria-label={label(p)}>
		<Retrato tipo="inimigo" id={p.foes![0].def} size={34} ring={p.kind === 'pressagio' ? '#a98be0' : '#d0503f'} />
		{#if p.foes!.length > 1}<i>×{p.foes!.length}</i>{/if}
		{#if p.quest}<i class="quest">!</i>{/if}
		{#if p.roams}<i class="walks"><Glifo nome="lua" size={11} /></i>{/if}
	</span>
{/snippet}
{#snippet flag(o: Hero)}
	<span class="flag" style={deep ? undefined : pc(o.goal!.x, o.goal!.y)} role="img" aria-label="{heroName(o.id)} quer ir para cá"><Retrato id={o.id} size={20} ring={jogo.can(o.id) ? '#c98f45' : '#6f93b8'} /></span>
{/snippet}

<!-- Two fingers may land on the buttons too. -->
<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
<div class="frame" class:deep onpointerdown={(e) => camera.down(e)} onpointermove={drag} onpointerup={lift} onpointercancel={lift} onclickcapture={drop}>
	<!-- svelte-ignore a11y_no_noninteractive_tabindex, a11y_no_noninteractive_element_interactions -->
	<div class="box" class:grabbed bind:this={box} tabindex="0" role="application" aria-label="Mapa. Use as setas para andar com o cursor, Enter para escolher, mais e menos para aproximar e afastar." onkeydown={onkey} onblur={() => (cursor = null)}>
		{#if relief && Model && box}<Model bind:this={model} {box} {camera} {map} {reach} way={path} {target} {cursor} {crowds} {marks} {onpick} onhero={tap} onready={() => (ready = true)} onfail={() => (failed = true)} {flags} face={token} crowd={foes} {flag} />{/if}
		<div class="sheet" bind:this={sheet} style="width: {(w * fit * laid).toFixed(1)}px; height: {(h * fit * laid).toFixed(1)}px; {Object.entries(colors).map(([k, c]) => `--${k}: ${c}`).join(';')}">
			{#if !deep && (!relief || late)}
			<svg viewBox="0 0 {w} {h}" aria-hidden="true">
				<Terrenos />
				<!-- the names of the four lands, on the paper -->
				{#each regions as r, i (r)}
					<text x={w / 2} y={center(0, i * 8 + 4, map.rows).cy} class="land">{r}</text>
				{/each}
				{#each map.tiles as t (key(t.x, t.y))}
					{@const c = center(t.x, t.y, map.rows)}
					{@const k = hash(t.x, t.y)}
					<g transform="translate({c.cx.toFixed(2)} {c.cy.toFixed(2)})" class="tile" class:far={!t.near}>
						<polygon points={full} class="ground {t.t}" />
						<polygon points={hex} fill="#fff" opacity={k * 0.16} />
						{#if t.t !== 'estrada'}
							{@const painted = patch(symbol(t.t, t.y), t.ice)}
							{#if painted}
								<image href={painted.src} x="-25" y="-26" width="50" height="50" transform={k > 0.5 ? 'scale(-1 1)' : undefined} />
							{:else}
								<use href="#nv-{symbol(t.t, t.y)}" transform={k > 0.5 ? 'scale(-1 1)' : undefined} />
							{/if}
						{/if}
						{#if t.ice}<polygon points={full} class="frozen" />{/if}
					</g>
				{/each}
				<path d={roads} class="road edge" /><path d={roads} class="road" />
				{#each map.tiles as t (key(t.x, t.y))}
					{@const s = reach.get(key(t.x, t.y))}
					{@const c = center(t.x, t.y, map.rows)}
					<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
					<polygon points={hex} transform="translate({c.cx.toFixed(2)} {c.cy.toFixed(2)})" class="cell" class:can={!!s} onclick={() => onpick(t.x, t.y)} />
				{/each}
				{#each map.tiles as t (key(t.x, t.y))}{#if t.ice && t.y === front}{@const c = center(t.x, t.y, map.rows)}<path d={brink} transform="translate({c.cx.toFixed(2)} {c.cy.toFixed(2)})" class="brink" />{/if}{/each}
				{#each marks as p, i (`${p.id}:${i}`)}
					{@const c = center(p.x, p.y, map.rows)}
					<g transform="translate({c.cx.toFixed(2)} {(c.cy - 1).toFixed(2)})" class="mark"><Marcador place={p} /></g>
				{/each}
				{#if way}
					<polyline points={way.map((p) => `${p.cx},${p.cy}`).join(' ')} class="way" />
				{/if}
				{#if target}
					{@const c = center(target.x, target.y, map.rows)}
					<polygon points={hex} transform="translate({c.cx} {c.cy})" class="aim" />
				{/if}
				{#if cursor}
					{@const c = center(cursor.x, cursor.y, map.rows)}
					<polygon points={hex} transform="translate({c.cx} {c.cy})" class="cursor" />
				{/if}
			</svg>
			{#each crowds as p (p.id)}{@render foes(p)}{/each}
			{#each marks.filter((p) => p.quest) as p (p.id)}<span class="pin" style={pc(p.x, p.y)} role="img" aria-label="Missão: {p.name}">!</span>{/each}
			{#each flags as o (o.id)}{@render flag(o)}{/each}
			<!-- what each step costs, over whoever stands there -->
			<svg class="costs" viewBox="0 0 {w} {h}" aria-hidden="true">
				{#each reach.values() as s (key(s.x, s.y))}
					{@const c = center(s.x, s.y, map.rows)}
					<g class="cost" transform="translate({(c.cx + W * 0.3).toFixed(1)} {(c.cy + R * 0.42).toFixed(1)})"><g class="coin"><circle r="7.6" /><text y="3.9">{s.cost}</text></g></g>
				{/each}
			</svg>
			{#each jogo.v.heroes as o (o.id)}{@render token(o)}{/each}
			{/if}
		</div>
	</div>
	<Tempo season={(eyed?.y ?? 0) >= jogo.v.ice.row ? 'neve' : jogo.v.season === 'neve' ? 'geada' : jogo.v.season} {storm} />
	<div class="lens" style="top: {top}px; --under: {bottom}px; right: {side ? side + 28 : 8}px">
		<button class="nv-wood" onclick={() => camera.zoom(1.5, undefined, true)} disabled={near.most} aria-label="Aproximar o mapa"><Glifo nome="mais" size={20} /></button>
		<button class="nv-wood" onclick={() => camera.zoom(1 / 1.5, undefined, true)} disabled={near.least} aria-label="Afastar o mapa"><Glifo nome="menos" size={20} /></button>
		<button class="nv-wood" onclick={home} disabled={!eyed} aria-label={eyed ? `Voltar a ${heroName(eyed.id)}` : 'Voltar à comitiva'}><Glifo nome="mira" size={20} /></button>
	</div>
</div>

<style>
	.frame {
		position: relative;
		width: 100%;
		height: 100%;
		touch-action: none;
		container-type: size;
		background: #e6ddcb url(/games/neve/ui/pergaminho.webp) 0 0 / 300px;
	}
	.box {
		position: relative;
		height: 100%;
		overflow: hidden;
		cursor: grab;
	}
	.box.grabbed,
	.box.grabbed :global(*) {
		cursor: grabbing;
	}
	/* The board would paint over the box's own ring. */
	.box:focus-visible {
		outline: none !important;
	}
	.frame:has(.box:focus-visible)::after {
		content: '';
		position: absolute;
		inset: 0;
		z-index: 5;
		border: 3px solid #3b5a7a;
		pointer-events: none;
	}
	.sheet {
		position: absolute;
		left: 0;
		top: 0;
		transform-origin: 0 0;
		will-change: transform;
	}
	/* From far enough to see the whole road, only who and where. */
	.sheet:global(.afar) .costs {
		display: none;
	}
	svg {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		display: block;
		overflow: visible;
	}
	.costs {
		pointer-events: none;
		z-index: 1;
	}
	.land {
		font: 600 22px var(--nv-serif);
		letter-spacing: 0.12em;
		fill: #6f6452;
		text-anchor: middle;
	}
	.ground {
		fill: var(--chao);
		transition: fill 2s;
	}
	.ground.agua {
		fill: var(--agua);
	}
	.ground.charco {
		fill: color-mix(in srgb, var(--chao) 55%, var(--agua));
	}
	.ground.floresta {
		fill: color-mix(in srgb, var(--chao) 72%, var(--mato));
	}
	.ground.encosta,
	.ground.penhasco {
		fill: color-mix(in srgb, var(--chao) 74%, var(--rocha));
	}
	.ground.neve_funda {
		fill: color-mix(in srgb, var(--chao) 25%, #f3f7f9);
	}
	.tile.far {
		opacity: 0.68;
	}
	.road {
		fill: none;
		stroke: #f0e3c2;
		stroke-width: 12;
		stroke-linecap: round;
		stroke-linejoin: round;
		pointer-events: none;
	}
	.road.edge {
		stroke: var(--sombra);
		stroke-width: 15;
		opacity: 0.55;
	}
	.cell {
		fill: transparent;
		stroke: rgba(59, 58, 69, 0.12);
		stroke-width: 0.8;
	}
	.cell.can {
		fill: rgba(255, 250, 235, 0.3);
		stroke: rgba(59, 58, 69, 0.6);
		stroke-width: 1.5;
		cursor: pointer;
	}
	.mark,
	.cost {
		pointer-events: none;
	}
	.coin {
		transform: scale(var(--coin, 1));
	}
	.cost circle {
		fill: #fffaf0;
		stroke: rgba(59, 58, 69, 0.5);
		stroke-width: 0.8;
	}
	.cost text {
		font: 700 11px var(--sans);
		fill: #3b3a45;
		text-anchor: middle;
	}
	.way {
		fill: none;
		stroke: #3b3a45;
		stroke-width: 3;
		stroke-dasharray: 1 7;
		stroke-linecap: round;
		pointer-events: none;
	}
	.aim {
		fill: rgba(224, 123, 57, 0.22);
		stroke: #a8501f;
		stroke-width: 3;
		pointer-events: none;
	}
	.cursor {
		fill: none;
		stroke: #3b3a45;
		stroke-width: 2.4;
		stroke-dasharray: 6 4;
		pointer-events: none;
	}
	.crowd,
	.token {
		position: absolute;
		transform: scale(var(--face, 1)) translate(calc(-50% + var(--dx, 0px)), calc(-50% + var(--dy, 0px)));
		transform-origin: 0 0;
	}
	/* On the model, each one is where its pin is. */
	.deep .crowd,
	.deep .token,
	.deep .token:not(:disabled):active {
		position: relative;
		display: block;
		transform: none;
		transition: none;
	}
	.deep .box {
		isolation: isolate;
	}
	.deep .sheet {
		background: none;
		pointer-events: none;
	}
	.crowd {
		pointer-events: none;
	}
	.crowd i {
		position: absolute;
		right: -10px;
		top: -8px;
		padding: 0 5px;
		height: 18px;
		box-shadow: 0 0 0 1.5px #20140f;
		display: grid;
		place-items: center;
		border-radius: 8px;
		background: #8a3d35;
		color: #fff;
		font: 800 13px/1 var(--sans);
	}
	.crowd i.quest {
		right: auto;
		left: -7px;
		min-width: 17px;
		background: #35634d;
	}
	.crowd i.walks {
		right: auto;
		left: -8px;
		top: auto;
		bottom: -4px;
		min-width: 18px;
		padding: 0 2px;
		background: #3f4b72;
	}
	/* An errand ends here. */
	.pin {
		position: absolute;
		z-index: 1;
		transform: scale(var(--face, 1)) translate(8px, -34px);
		transform-origin: 0 0;
		width: 24px;
		height: 24px;
		border-radius: 50% 50% 50% 4px;
		background: #35634d;
		box-shadow: 0 0 0 2px #f1d08a, 0 3px 6px rgba(20, 12, 9, 0.5);
		color: #fff;
		font: 800 16px/24px var(--sans);
		text-align: center;
		pointer-events: none;
	}
	/* A pennant with a face on it, where somebody means to go. */
	.flag {
		position: absolute;
		transform: scale(var(--face, 1)) translate(-50%, -120%);
		transform-origin: 0 0;
		padding: 4px 4px 9px;
		background: #f7efdd;
		clip-path: polygon(0 0, 100% 0, 100% 74%, 50% 100%, 0 74%);
		pointer-events: none;
	}
	.deep .flag {
		position: relative;
		display: block;
		transform: none;
	}
	/* The land under the ice, and the edge it comes with. */
	.frozen {
		fill: #e9f4fd;
		opacity: 0.62;
		pointer-events: none;
	}
	.brink {
		fill: none;
		stroke: #fff;
		stroke-width: 5;
		stroke-linecap: round;
		stroke-linejoin: round;
		filter: drop-shadow(0 2px 3px #4f86b8);
		pointer-events: none;
		animation: brink 2.6s ease-in-out infinite alternate;
	}
	@keyframes brink {
		to {
			stroke: #bfe0ff;
		}
	}
	.crowd.omen {
		filter: drop-shadow(0 0 7px rgba(90, 77, 122, 0.8));
	}
	.token {
		z-index: 2;
		padding: 0;
		border: 0;
		background: none;
		border-radius: 50%;
		transition:
			left 0.17s linear,
			top 0.17s linear;
	}
	/* The site's pressed buttons shrink with a transform, which would take this one off its hex
	   and lose the tap. */
	.token:not(:disabled):active {
		transform: scale(var(--face, 1)) translate(calc(-50% + var(--dx, 0px)), calc(-50% + var(--dy, 0px)));
	}
	/* The token is small, but its place to tap isn't. */
	.token::before {
		content: '';
		position: absolute;
		inset: -6px;
	}
	.token.sel {
		z-index: 3;
	}
	.token.done {
		filter: saturate(0.45) brightness(0.92);
	}
	.lens {
		position: absolute;
		bottom: var(--under);
		z-index: 3;
		/* Over the south, which is behind them already. */
		display: flex;
		align-items: flex-end;
		padding-bottom: 8px;
		pointer-events: none;
	}
	/* Wide enough for them to stand beside what is at the bottom. */
	@container (min-width: 1300px) {
		.lens {
			bottom: 10px;
		}
	}
	.lens button {
		width: 44px;
		height: 44px;
		display: grid;
		place-items: center;
		border: 2px solid #b98a42;
		border-left-width: 0;
		padding: 0;
		box-shadow: inset 0 0 0 1.5px #1a100c, 0 3px 7px rgba(20, 12, 9, 0.45);
		pointer-events: auto;
	}
	.lens button:first-child {
		border-left-width: 2px;
		border-radius: 8px 0 0 8px;
	}
	.lens button:last-child {
		border-radius: 0 8px 8px 0;
	}
	.lens button:disabled :global(svg) {
		opacity: 0.35;
	}
	@media (prefers-reduced-motion: reduce) {
		.token,
		.ground {
			transition: none;
		}
		.brink {
			animation: none;
		}
	}
</style>
