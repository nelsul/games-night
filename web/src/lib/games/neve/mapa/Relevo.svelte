<script lang="ts">
	// The map as a model of the land (maquete.ts), looked at from where the map's camera is
	// (camera.ts). The faces, the costs and the ticks are the page's own, put where the model
	// shows each hex.
	import { onMount, untrack, type Snippet } from 'svelte';
	import { reducedMotion } from '$lib/feel.svelte';
	import Glifo from '../art/Glifo.svelte';
	import { regions } from '../dados';
	import { graficos, guarda, vigia } from '../graficos.svelte';
	import { useJogo } from '../jogo.svelte';
	import type { Hero, JourneyMap, Place, Step } from '../types';
	import type { Camera } from './camera';
	import { R, width } from './hex';
	import { Maquete } from './maquete';

	let {
		box,
		camera,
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
		crowd,
		flags,
		flag
	}: {
		box: HTMLElement;
		camera: Camera;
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
		/** The land is drawn. */
		onready: () => void;
		onfail: () => void;
		face: Snippet<[Hero]>;
		crowd: Snippet<[Place]>;
		/** Heroes with somewhere they mean to go, and how that is shown. */
		flags: Hero[];
		flag: Snippet<[Hero]>;
	} = $props();
	const jogo = useJogo();

	let canvas: HTMLCanvasElement;
	let layer: HTMLDivElement;
	let model: Maquete | undefined;
	let ready = $state(false);
	let rest: ReturnType<typeof setTimeout> | undefined;
	let size = $state({ w: 0, h: 0 });

	/** How many rows from the north the ice has come. */
	const snow = $derived(map.rows - jogo.v.ice.row - 0.5);
	/** Villages the ice took, and those that stood. */
	const signs = $derived(marks.filter((p) => p.frozen || p.held));
	const ticked = $derived(marks.filter((p) => p.done && !['vila', 'passagem', 'fogueira', 'lenha'].includes(p.kind)));

	// ---- Frames: only when something changed ----
	let frame = 0;
	let last = 0;
	let turn = 0;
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
	/** How large and how flat it looks, for the camera. */
	export const land = (w: number) => ({ fit: Maquete.scale(w, map) / R, flat: Maquete.flat });
	/** The camera moved: drawn at once, with it. */
	export function look() {
		if (frame < 0) return;
		cancelAnimationFrame(frame);
		steady = performance.now() - done < 24;
		tick(performance.now());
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
		// Pulled past its sides, the land turns a little.
		turn = ease(turn, -camera.over.x * 0.16, camera.held ? 16 : 6, 0.05);
		for (const h of jogo.v.heroes) {
			const to = model.spot(h.x, h.y);
			const at = walkers.get(h.id) ?? to;
			walkers.set(h.id, { x: ease(at.x, to.x, 16, 0.01), y: ease(at.y, to.y, 16, 0.01), z: ease(at.z, to.z, 16, 0.01) });
		}
		model.look(size.w, size.h, { x: (camera.x - width(map.cols) / 2) / R, z: (camera.y - camera.over.y * 0.3 / (camera.scale * Maquete.flat)) / R, eye: camera.eye, middle: camera.middle, near: camera.k, turn });
		model.draw();
		place();
		last = now;
		done = performance.now();
		if (more) wake();
	}

	/** Where houses stand, whoever is there shows over the roofs. */
	const housed = $derived(new Set(marks.filter((p) => p.kind === 'vila').map((p) => `${p.x},${p.y}`)));

	/** Puts what is the page's where the land shows it. */
	function place() {
		const same = new Map<string, number>();
		// They grow with the land, but less: a face is told from afar, and doesn't cover it from near.
		const grown = camera.k ** 0.5;
		layer.classList.toggle('afar', camera.k < 0.72);
		// Kept as pictures only while they move: at rest they are drawn again, sharp at their size.
		layer.classList.add('moving');
		clearTimeout(rest);
		rest = setTimeout(() => layer?.classList.remove('moving'), 180);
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
				const clear = (o: { x: number; y: number }) => faces.every((f) => Math.hypot(f.x - o.x, f.y - o.y) > 27 * grown);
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
				const gap = 23 * grown;
				const half = ((all.length - 1) / 2) * gap + 20;
				// At its own width the land's edge never cuts a face; nearer, it goes off with its hex.
				x = (camera.k > 1.16 ? x : Math.max(half, Math.min(size.w - half, x))) + (i - (all.length - 1) / 2) * gap;
				faces.push({ x, y: s.y });
			} else if (cost && camera.k <= 1.16) x = Math.max(12, Math.min(size.w - 12, x));
			el.style.transform = `translate(${x.toFixed(1)}px, ${s.y.toFixed(1)}px) translate(-50%, -50%) scale(${grown.toFixed(3)})`;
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
		// The names on the paper are written in the game's own letters.
		const face = "600 76px 'Cormorant Garamond'";
		const letters = () => document.fonts.check(face) && [...document.fonts].some((f) => f.family.includes('Cormorant') && f.status === 'loaded') && (fonts = true);
		document.fonts?.load(face).then(letters, () => {});
		document.fonts?.addEventListener('loadingdone', letters);
		ready = true;
		return () => {
			canvas.removeEventListener('webglcontextlost', lost);
			watch.disconnect();
			document.fonts?.removeEventListener('loadingdone', letters);
			cancelAnimationFrame(frame);
			clearTimeout(rest);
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
			onready();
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
		void [crowds, ticked, reach, signs, flags];
		void crowds.map((p) => `${p.x},${p.y}`).join();
		if (ready) wake();
	});

	// ---- Hands ----
	function click(e: MouseEvent) {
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

<div class="view">
	<!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
	<canvas bind:this={canvas} class:ready onclick={click} aria-hidden="true"></canvas>
	<div class="layer" bind:this={layer}>
		{#each reach.values() as s (`${s.x},${s.y}`)}<span class="cost" data-at="{s.x},{s.y}" data-dx="0.5" data-dz="0.06" data-up="0.05" aria-hidden="true">{s.cost}</span>{/each}
		{#each ticked as p, i (`${p.id}:${i}`)}<span class="tick" data-at="{p.x},{p.y}" data-dx="-0.45" data-dz="0.4" data-up="0.1" aria-hidden="true"><svg viewBox="0 0 16 16"><path d="M4 8.5l3 3 5-6" /></svg></span>{/each}
		{#each signs as p (p.id)}<span class="sign" class:held={p.held} data-at="{p.x},{p.y}" data-dx="0.45" data-dz="0.35" data-up="0.35" aria-hidden="true"><Glifo nome={p.held ? 'fogo' : 'neve'} size={15} /></span>{/each}
		{#each marks.filter((p) => p.quest) as p (p.id)}<span class="errand" data-at="{p.x},{p.y}" data-dx="0.4" data-up="1" aria-hidden="true">!</span>{/each}
		{#each flags as h (h.id)}<span data-at="{h.goal!.x},{h.goal!.y}" data-up="0.75">{@render flag(h)}</span>{/each}
		{#each crowds as p (p.id)}<span class="who" data-at="{p.x},{p.y}" data-up="0.55">{@render crowd(p)}</span>{/each}
		{#each jogo.v.heroes as h (h.id)}<span class="who mine" class:many={jogo.v.heroes.some((o) => o !== h && o.x === h.x && o.y === h.y)} data-hero={h.id} data-up={housed.has(`${h.x},${h.y}`) ? 1.25 : 0.45}>{@render face(h)}</span>{/each}
	</div>
</div>

<style>
	.view {
		position: absolute;
		inset: 0;
		z-index: 1;
		overflow: hidden;
	}
	canvas {
		display: block;
		width: 100%;
		height: 100%;
		opacity: 0;
	}
	canvas.ready {
		opacity: 1;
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
	}
	.layer:global(.moving) > * {
		will-change: transform;
	}
	.cost {
		display: grid;
		place-items: center;
		min-width: 19px;
		height: 19px;
		border: 1px solid rgba(59, 58, 69, 0.55);
		border-radius: 50%;
		background: var(--nv-face);
		color: #3b3a45;
		font: 700 12.5px/1 var(--sans);
	}
	/* From far enough to see the whole road, only who and where. */
	.layer:global(.afar) .cost,
	.layer:global(.afar) .tick {
		display: none;
	}
	.tick {
		width: 18px;
		height: 18px;
		border: 1.4px solid #3b3a45;
		border-radius: 50%;
		background: #f4ede0;
	}
	.errand {
		width: 24px;
		height: 24px;
		border-radius: 50% 50% 50% 4px;
		background: #35634d;
		box-shadow: 0 0 0 2px #f1d08a, 0 3px 6px rgba(20, 12, 9, 0.5);
		color: #fff;
		font: 800 16px/24px var(--sans);
		text-align: center;
	}
	.sign {
		display: grid;
		place-items: center;
		width: 24px;
		height: 24px;
		border: 1.5px solid #20140f;
		border-radius: 50%;
		background: #cfe6fb;
		color: #2f567d;
	}
	.sign.held {
		background: #ffd27a;
		color: #a8501f;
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
