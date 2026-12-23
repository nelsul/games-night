<script lang="ts">
	// The map as a model of the land (maquete.ts). It stands still in the frame while the page
	// scrolls behind it, and the scroll says which part of the land is looked at; so a thumb, a
	// wheel and the keyboard move it just as they move the drawn board. The faces, the costs and
	// the ticks are the page's own, put where the camera shows each hex.
	import { onMount, untrack, type Snippet } from 'svelte';
	import { reducedMotion } from '$lib/feel.svelte';
	import { regions } from '../dados';
	import { graficos, guarda, vigia } from '../graficos.svelte';
	import { useJogo } from '../jogo.svelte';
	import type { Hero, JourneyMap, Place, Step } from '../types';
	import { height } from './hex';
	import { EYE, Maquete } from './maquete';

	let {
		box,
		map,
		reach,
		way,
		target,
		cursor,
		crowds,
		marks,
		onpick,
		onhero,
		onready,
		onfail,
		face,
		crowd
	}: {
		/** What scrolls. */
		box: HTMLElement;
		map: JourneyMap;
		reach: Map<string, Step>;
		way: [number, number][];
		target: { x: number; y: number } | null;
		cursor: { x: number; y: number } | null;
		crowds: Place[];
		marks: Place[];
		onpick: (x: number, y: number) => void;
		/** One of the heroes who stand on a hex was tapped. */
		onhero: (h: Hero) => void;
		/** The land is drawn; how tall the scroll has to be, and how much further it goes at each end. */
		onready: (tall: number, north: number, south: number) => void;
		onfail: () => void;
		face: Snippet<[Hero]>;
		crowd: Snippet<[Place]>;
	} = $props();
	const jogo = useJogo();

	let canvas: HTMLCanvasElement;
	let layer: HTMLDivElement;
	let model: Maquete | undefined;
	let ready = $state(false);
	let size = $state({ w: 0, h: 0 });

	/** How many rows from the north the snow has reached: it comes down from the Serra as the First
	 *  Snow gets near, and is everywhere after it. */
	const snow = $derived.by(() => {
		if (jogo.v.season === 'neve') return map.rows + 2;
		const k = (jogo.v.day - (jogo.v.snow - 11)) / 12;
		return k <= 0 ? -3 : k * map.rows * 0.45;
	});
	const ticked = $derived(marks.filter((p) => p.done && !['vila', 'passagem', 'fogueira', 'lenha'].includes(p.kind)));

	// ---- Frames: only when something changed ----
	let frame = 0;
	let last = 0;
	let turn = 0;
	let slack = { north: 0, south: 0 };
	let asked = 0;
	/** Where each hero is on the land now, on the way to where they are in the match. */
	const walkers = new Map<string, { x: number; y: number; z: number }>();
	const slow = vigia(() => graficos.mapa === 'auto' && (guarda({ mapaLento: true }), onfail()));
	/** When the last frame was done, to tell a slow one from one that nobody asked for. */
	let done = 0;
	let steady = false;
	function wake() {
		if (frame) return;
		steady = performance.now() - done < 14;
		frame = requestAnimationFrame(tick);
	}
	function tick(now: number) {
		frame = 0;
		if (!model || !size.w) return;
		const ms = last ? now - last : 16;
		const dt = steady ? Math.min(ms, 50) / 1000 : 0.016;
		if (last && steady) slow(ms);
		let more = false;
		const ease = (from: number, to: number, speed: number, near: number) => {
			if (reducedMotion || Math.abs(to - from) < near) return to;
			more = true;
			return from + (to - from) * (1 - Math.exp(-dt * speed));
		};
		turn = ease(turn, asked, asked ? 16 : 6, 0.05);
		for (const h of jogo.v.heroes) {
			const to = model.spot(h.x, h.y);
			const at = walkers.get(h.id) ?? to;
			walkers.set(h.id, { x: ease(at.x, to.x, 16, 0.01), y: ease(at.y, to.y, 16, 0.01), z: ease(at.z, to.z, 16, 0.01) });
		}
		const tall = Maquete.length(size.w, map, height(map.rows));
		const z = ((box.scrollTop - slack.north + box.clientHeight * EYE) / tall) * (height(map.rows) / 30);
		model.look(size.w, size.h, z, turn);
		model.draw();
		place();
		last = now;
		done = performance.now();
		if (more) wake();
	}

	/** Puts what is the page's where the land shows it. */
	function place() {
		const same = new Map<string, number>();
		// The faces first: a cost goes to the other side of its hex when one is over it.
		const faces: { x: number; y: number }[] = [];
		const all = [...(layer.children as HTMLCollectionOf<HTMLElement>)];
		for (const el of [...all.filter((o) => o.dataset.hero), ...all.filter((o) => !o.dataset.hero)]) {
			const { hero, at, up = '0', dx = '0', dz = '0' } = el.dataset;
			let p;
			if (hero) p = walkers.get(hero);
			else {
				const [x, y] = at!.split(',').map(Number);
				p = model!.spot(x, y);
			}
			if (!p) continue;
			const cost = el.className.includes('cost');
			let s = model!.seen(p.x + Number(dx), p.y + Number(up), p.z + Number(dz));
			const off = s.y < -60 || s.y > size.h + 60;
			el.style.visibility = off ? 'hidden' : '';
			if (off) continue;
			if (cost) {
				const clear = (o: { x: number; y: number }) => faces.every((f) => Math.hypot(f.x - o.x, f.y - o.y) > 27);
				const other = [[-Number(dx), Number(dz)], [Number(dx), 0.55], [-Number(dx), 0.55]].map(([x, z]) => model!.seen(p.x + x, p.y + Number(up), p.z + z));
				if (!clear(s)) s = other.find(clear) ?? s;
			}
			let x = s.x;
			if (hero) {
				// Heroes on the same hex stand side by side.
				const h = jogo.hero(hero)!;
				const all = jogo.v.heroes.filter((b) => b.x === h.x && b.y === h.y);
				const i = same.get(`${h.x},${h.y}`) ?? 0;
				same.set(`${h.x},${h.y}`, i + 1);
				const gap = 23;
				const half = ((all.length - 1) / 2) * gap + 20;
				x = Math.max(half, Math.min(size.w - half, x)) + (i - (all.length - 1) / 2) * gap;
				faces.push({ x, y: s.y });
			} else if (cost) x = Math.max(12, Math.min(size.w - 12, x));
			el.style.transform = `translate(${x.toFixed(1)}px, ${s.y.toFixed(1)}px) translate(-50%, -50%)`;
			el.style.zIndex = `${Math.max(0, Math.round(s.y)) + (hero ? 2000 : cost ? 4000 : 0)}`;
		}
	}

	onMount(() => {
		try {
			model = new Maquete(canvas);
		} catch {
			onfail();
			return;
		}
		const lost = (e: Event) => {
			e.preventDefault();
			onfail();
		};
		canvas.addEventListener('webglcontextlost', lost);
		const watch = new ResizeObserver(() => {
			size = { w: box.clientWidth, h: box.clientHeight };
		});
		watch.observe(box);
		size = { w: box.clientWidth, h: box.clientHeight };
		box.addEventListener('scroll', wake, { passive: true });
		// The names on the paper are written in the game's own letters.
		const face = "600 76px 'Cormorant Garamond'";
		const letters = () => document.fonts.check(face) && [...document.fonts].some((f) => f.family.includes('Cormorant') && f.status === 'loaded') && (fonts = true);
		document.fonts?.load(face).then(letters, () => {});
		document.fonts?.addEventListener('loadingdone', letters);
		ready = true;
		return () => {
			canvas.removeEventListener('webglcontextlost', lost);
			box.removeEventListener('scroll', wake);
			watch.disconnect();
			document.fonts?.removeEventListener('loadingdone', letters);
			cancelAnimationFrame(frame);
			frame = -1;
			model?.free();
			model = undefined;
		};
	});
	let fonts = $state(false);

	// The land is built again when it changes: what is known, what is in sight, the season.
	const shape = $derived(`${jogo.v.season}|${snow.toFixed(1)}|${fonts}|${map.tiles.map((t) => `${t.t[0]}${t.t[1]}${t.near ? 1 : 0}`).join('')}|${map.places.map((p) => `${p.kind}${p.x},${p.y}${p.done ? 1 : 0}`).join('')}`);
	$effect(() => {
		void shape;
		if (!ready) return;
		untrack(() => model?.build(map, jogo.v.season, snow, regions));
		wake();
	});
	$effect(() => {
		if (!ready || !size.w) return;
		untrack(() => {
			if (!model) return;
			slack = model.slack(size.w, size.h);
			onready(Maquete.length(size.w, map, height(map.rows)), slack.north, slack.south);
		});
		wake();
	});
	$effect(() => {
		void shape;
		const m = { reach: [...reach.values()], way, target, cursor };
		if (!ready) return;
		untrack(() => model?.mark(m));
		wake();
	});
	$effect(() => {
		// Whoever walks, whoever is chosen, whatever stands there: the page's own pieces moved.
		void jogo.v.heroes.map((h) => `${h.x},${h.y}`).join();
		void [crowds, ticked, reach];
		if (ready) wake();
	});

	// ---- Hands ----
	let from: { x: number; y: number; id: number } | null = null;
	let dragged = false;
	function down(e: PointerEvent) {
		if (!e.isPrimary) return;
		from = { x: e.clientX, y: e.clientY, id: e.pointerId };
		dragged = false;
	}
	function move(e: PointerEvent) {
		if (from?.id !== e.pointerId) return;
		if (!e.buttons) return up();
		const [dx, dy] = [e.clientX - from.x, e.clientY - from.y];
		if (!dragged) {
			if (Math.abs(dx) < 10 && Math.abs(dy) < 10) return;
			dragged = true;
			canvas.setPointerCapture(e.pointerId);
		}
		asked = Math.max(-28, Math.min(28, -dx * 0.16)) || 0.01;
		// A mouse has no thumb to scroll with: dragging up and down moves the land.
		if (e.pointerType === 'mouse') {
			box.scrollTop -= e.movementY;
		}
		wake();
	}
	function up() {
		from = null;
		asked = 0;
		wake();
	}
	function click(e: MouseEvent) {
		if (dragged) return void (dragged = false);
		const r = canvas.getBoundingClientRect();
		const t = model?.hit(e.clientX - r.left, e.clientY - r.top);
		if (!t) return;
		// On the heroes' own hex, whoever's face is closest; anywhere else, the hex, even under a face.
		const here = jogo.v.heroes.filter((h) => h.x === t.x && h.y === t.y);
		const near = here.map((h) => ({ h, r: layer.querySelector(`[data-hero="${h.id}"]`)!.getBoundingClientRect() })).sort((a, b) => Math.abs(e.clientX - a.r.x - a.r.width / 2) - Math.abs(e.clientX - b.r.x - b.r.width / 2))[0];
		if (near) onhero(near.h);
		else onpick(t.x, t.y);
	}
</script>

<div class="view" style="height: {size.h}px; margin-bottom: {-size.h}px">
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
	<canvas bind:this={canvas} class:ready onpointerdown={down} onpointermove={move} onpointerup={up} onpointercancel={up} onclick={click} aria-hidden="true"></canvas>
	<div class="layer" bind:this={layer}>
		{#each reach.values() as s (`${s.x},${s.y}`)}<span class="cost" data-at="{s.x},{s.y}" data-dx="0.5" data-dz="0.06" data-up="0.05" aria-hidden="true">{s.cost}</span>{/each}
		{#each ticked as p, i (`${p.id}:${i}`)}<span class="tick" data-at="{p.x},{p.y}" data-dx="-0.45" data-dz="0.4" data-up="0.1" aria-hidden="true"><svg viewBox="0 0 16 16"><path d="M4 8.5l3 3 5-6" /></svg></span>{/each}
		{#each crowds as p (p.id)}<span class="who" data-at="{p.x},{p.y}" data-up="0.55">{@render crowd(p)}</span>{/each}
		{#each jogo.v.heroes as h (h.id)}<span class="who mine" class:many={jogo.v.heroes.some((o) => o !== h && o.x === h.x && o.y === h.y)} data-hero={h.id} data-up="0.45">{@render face(h)}</span>{/each}
	</div>
</div>

<style>
	.view {
		position: sticky;
		top: 0;
		z-index: 1;
		overflow: hidden;
	}
	canvas {
		display: block;
		width: 100%;
		height: 100%;
		opacity: 0;
		touch-action: pan-y;
		cursor: grab;
	}
	canvas.ready {
		opacity: 1;
	}
	canvas:active {
		cursor: grabbing;
	}
	.layer {
		position: absolute;
		inset: 0;
		pointer-events: none;
	}
	.layer > * {
		position: absolute;
		left: 0;
		top: 0;
		will-change: transform;
	}
	.cost {
		display: grid;
		place-items: center;
		min-width: 19px;
		height: 19px;
		border: 1px solid rgba(59, 58, 69, 0.55);
		border-radius: 50%;
		background: #fffaf0;
		color: #3b3a45;
		font: 700 12.5px/1 var(--sans);
	}
	.tick {
		width: 18px;
		height: 18px;
		border: 1.4px solid #3b3a45;
		border-radius: 50%;
		background: #f4ede0;
	}
	.tick svg {
		display: block;
		fill: none;
		stroke: #3b3a45;
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}
	/* A face on a pin: its point is on the hex, and its shadow under it. */
	.who::before {
		content: '';
		position: absolute;
		left: 50%;
		top: calc(100% - 3px);
		margin-left: -5px;
		border: 5px solid transparent;
		border-top: 9px solid #7c4a33;
		border-bottom: 0;
	}
	/* Smaller side by side: the hex they walk to stays in sight. */
	.who.many :global(.token) {
		zoom: 0.84;
	}
	.who.mine::before {
		border-top-color: #3b3a45;
	}
</style>
