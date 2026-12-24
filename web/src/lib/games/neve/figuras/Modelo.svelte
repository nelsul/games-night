<script lang="ts">
	// A hero as they are now, in 3D: what they wear and hold, what broke. Dragging aside turns them.
	// Until it is here, and for whoever sees the fight in still pictures, their picture.
	import { onDestroy, untrack } from 'svelte';
	import Figura from '../art/Figura.svelte';
	import { heroName, item } from '../dados';
	import { luta } from '../graficos.svelte';
	import type { Hero } from '../types';
	import type { Boneco } from './boneco';
	import { trajeDe, vesteHeroi } from './quem';

	let { hero, height = 150 }: { hero: Hero; height?: number } = $props();
	/** A little to whoever looks. */
	const REST = -0.5;
	const deep = $derived(luta() !== 'parada');
	const veste = $derived(vesteHeroi(hero));
	const key = $derived(JSON.stringify(veste));

	let canvas = $state<HTMLCanvasElement>();
	let here = $state(false);
	let v: typeof import('./vitrine') | null = null;
	let b: Boneco | null = null;
	let angle = REST;
	let speed = 0;
	let gone = false;
	let frame = 0;
	let asked = 0;

	function draw() {
		if (!v || !b || !canvas || gone) return;
		try {
			v.desenha(b, angle, canvas, height);
			here = true;
		} catch {
			here = false; // no room for another context: the picture stays
		}
	}
	/** Goes into a pose as on the stage, then rests. */
	function pose(name: 'gesto' | 'pronto', then?: () => void) {
		cancelAnimationFrame(frame);
		const start = performance.now();
		const step = (t: number) => {
			b?.poe(name, t);
			draw();
			if (t - start < 160) frame = requestAnimationFrame(step);
			else then?.();
		};
		frame = requestAnimationFrame(step);
	}

	$effect(() => {
		void key;
		if (!deep || !canvas) return;
		const mine = ++asked;
		const dress = untrack(() => veste);
		Promise.all([import('./vitrine'), import('./boneco')])
			.then(async ([module, { Boneco }]) => {
				const next = await Boneco.faz(dress);
				if (gone || mine !== asked) return next.larga();
				if (!v) module.entra();
				v = module;
				const first = !b;
				b?.larga();
				b = next;
				// Something new on them: they show it.
				if (first) draw();
				else pose('gesto', () => setTimeout(() => !gone && mine === asked && pose('pronto'), 520));
			})
			.catch(() => {});
	});
	$effect(() => {
		void height;
		untrack(draw);
	});
	onDestroy(() => {
		gone = true;
		cancelAnimationFrame(frame);
		b?.larga();
		if (v) v.sai();
	});

	// ---- Turning ----
	let from: { id: number; x: number; angle: number } | null = null;
	function down(e: PointerEvent) {
		if (!here || !e.isPrimary) return;
		from = { id: e.pointerId, x: e.clientX, angle };
		speed = 0;
		cancelAnimationFrame(frame);
		b?.poe('pronto', performance.now(), true);
		(e.currentTarget as Element).setPointerCapture(e.pointerId);
	}
	function move(e: PointerEvent) {
		if (from?.id !== e.pointerId) return;
		const next = from.angle + ((e.clientX - from.x) / height) * 2.6;
		speed = next - angle;
		angle = next;
		cancelAnimationFrame(frame);
		frame = requestAnimationFrame(draw);
	}
	function up(e: PointerEvent) {
		if (from?.id !== e.pointerId) return;
		from = null;
		const spin = () => {
			angle += speed;
			speed *= 0.92;
			draw();
			if (Math.abs(speed) > 0.002) frame = requestAnimationFrame(spin);
		};
		if (Math.abs(speed) > 0.01) spin();
	}
	function key_(e: KeyboardEvent) {
		if (e.key !== 'ArrowLeft' && e.key !== 'ArrowRight') return;
		e.preventDefault();
		angle += e.key === 'ArrowLeft' ? -0.3 : 0.3;
		draw();
	}
	const said = $derived(`${heroName(hero.id)}, com ${trajeDe(hero.id, hero.outfit)?.[1] ?? 'seu traje'}${veste.arma ? ` e ${item(hero.weapon.item).name}` : ''}. Setas para girar`);
</script>

<div class="modelo" style="height: {height}px; --wide: {deep ? 1.36 : 1}" class:here>
	{#if !here}<Figura tipo="heroi" id={hero.id} height="92%" />{/if}
	{#if deep}
		<canvas bind:this={canvas} aria-label={said} tabindex={here ? 0 : -1} onpointerdown={down} onpointermove={move} onpointerup={up} onpointercancel={up} onkeydown={key_}></canvas>
	{/if}
</div>

<style>
	.modelo {
		position: relative;
		/* The body's own width; what they hold goes over the sides. */
		aspect-ratio: 0.72;
		display: grid;
		place-items: end center;
	}
	canvas {
		position: absolute;
		left: 50%;
		bottom: 0;
		height: 100%;
		aspect-ratio: var(--wide);
		transform: translateX(-50%);
		opacity: 0;
		touch-action: pan-y;
		cursor: grab;
	}
	canvas:active {
		cursor: grabbing;
	}
	.here canvas {
		opacity: 1;
	}
	canvas:focus-visible {
		outline: 2px solid #ffe3a6;
		outline-offset: -2px;
		border-radius: 10px;
	}
</style>
