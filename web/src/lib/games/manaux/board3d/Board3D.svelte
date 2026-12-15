<script lang="ts">
	// The rich board, in WebGL (three.js through Threlte), loaded only when the graphics
	// setting asks for it (Manaux.svelte). It takes the same props and has the same camera
	// buttons as the CSS board (board/Board.svelte), which stays the light version and the
	// fallback: when WebGL2 is missing or lost, or frames stay slow, onfail asks for it.
	// The gestures are the CSS board's; the photo bubbles over the pawns stay DOM.
	import { onDestroy, onMount } from 'svelte';
	import { Canvas } from '@threlte/core';
	import { NoToneMapping, WebGLRenderer } from 'three';
	import type { RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import type { MatchView } from '../types';
	import { SIZE, center } from '../board/geometry';
	import { fitZoom as fit, type Cam } from './camera';
	import Scene from './Scene.svelte';

	let {
		match,
		people,
		colors,
		selected = -1,
		at = {},
		dice,
		onselect,
		ondie,
		onfail
	}: {
		match: MatchView;
		people: Record<string, RoomPlayer>;
		colors: Record<string, string>;
		selected?: number;
		/** Where each pawn stands on screen (the match's place when missing). */
		at?: Record<string, number>;
		/** The dice on the table; they're thrown when seq changes. */
		dice: { seq: number; values: number[] };
		onselect?: (i: number) => void;
		/** A thrown die hit the board (k = 0, 1). */
		ondie?: (k: number) => void;
		/** This device can't show the 3D board well: 'webgl' (none), 'lost', 'slow'. */
		onfail?: (why: 'webgl' | 'lost' | 'slow') => void;
	} = $props();

	const reduced = typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

	// ---------- camera (the same as the CSS board's) ----------
	let stage: HTMLDivElement;
	let cam = $state<Cam>({ cx: SIZE / 2, cy: SIZE / 2, z: 0.3, tilt: 48, rot: 0 });
	const clamp = (v: number, a: number, b: number) => Math.max(a, Math.min(b, v));
	// While the stage has no size (hidden), it keeps the last one, and the board is fitted
	// once it shows.
	let stageW = 375;
	let stageH = 500;
	let measured = false;
	// Where the camera's center sits on the stage; Manaux.svelte moves it for short boards.
	let focusY = $state(0.48);
	const fitZoom = (tilt = cam.tilt) => fit(stageW, stageH, tilt);
	// From a bit past the whole board to 3×, as pinching allows.
	const inRange = (z: number, tilt = cam.tilt) => clamp(z, fitZoom(tilt) * 0.8, 3);
	function measure() {
		if (!stage.clientWidth || !stage.clientHeight) return false;
		stageW = stage.clientWidth;
		stageH = stage.clientHeight;
		const f = parseFloat(getComputedStyle(stage).getPropertyValue('--focus-y'));
		focusY = Number.isFinite(f) ? f / 100 : 0.48;
		measured = true;
		return true;
	}

	let anim = 0;
	let pending: Partial<Cam> = {};
	function animateTo(target: Partial<Cam>, duration = 450) {
		target = { ...pending, ...target };
		if (target.z !== undefined) target.z = inRange(target.z, target.tilt);
		pending = target;
		const from = { ...cam };
		const t0 = performance.now();
		const ms = reduced ? 1 : duration;
		cancelAnimationFrame(anim);
		const step = (t: number) => {
			// A frame's time is when it began, which can be a little before t0: k starts at 0,
			// or the easing would overshoot (by far, with reduced motion's 1 ms).
			const k = clamp((t - t0) / ms, 0, 1);
			const e = k < 0.5 ? 2 * k * k : 1 - Math.pow(-2 * k + 2, 2) / 2;
			const next = { ...cam };
			for (const key of Object.keys(target) as (keyof Cam)[]) next[key] = from[key] + (target[key]! - from[key]) * e;
			cam = next;
			if (k < 1) anim = requestAnimationFrame(step);
			else pending = {};
		};
		anim = requestAnimationFrame(step);
	}
	/** Where the camera is going (or is): the dice land there. */
	const aim = (): Cam => ({ ...cam, ...pending });

	export function overview() {
		animateTo({ cx: SIZE / 2, cy: SIZE / 2, z: fitZoom() });
	}
	export function turn() {
		animateTo({ rot: Math.round(cam.rot / 90) * 90 - 90 });
	}
	export function tilt() {
		const tilts = [0, 32, 48];
		const k = tilts.findIndex((t) => Math.abs(t - cam.tilt) < 1);
		const next = tilts[(k + 1) % tilts.length];
		animateTo({ tilt: next, z: Math.min(cam.z, fitZoom(next) * 2.5) });
	}
	// Closer, if the camera isn't already (or on its way there).
	export function focus(i: number, zoom = 1.15) {
		const [x, y] = center(i);
		animateTo({ cx: x, cy: y, z: Math.max(zoom, pending.z ?? cam.z), tilt: Math.max(pending.tilt ?? cam.tilt, 32) }, 380);
	}
	/** Coins fly from one player's pawn to another's (rent). */
	export function coins(from: string, to: string) {
		scene?.coins(from, to);
	}

	onMount(() => {
		if (measure()) cam = { ...cam, z: fitZoom() };
		const ro = new ResizeObserver(() => {
			const wasFit = !measured || cam.z <= fitZoom() * 1.05;
			if (!measure()) return;
			const f = fitZoom();
			if (wasFit || cam.z < f) cam = { ...cam, z: f };
		});
		ro.observe(stage);
		return () => {
			ro.disconnect();
			cancelAnimationFrame(anim);
		};
	});

	// ---------- gestures (as the CSS board) ----------
	let scene = $state<ReturnType<typeof Scene>>();
	const pts = new Map<number, { x: number; y: number }>();
	let last: { d: number; a: number } | null = null;
	let downAt: { x: number; y: number; t: number } | null = null;
	const pair = () => {
		const [a, b] = [...pts.values()];
		return { d: Math.hypot(b.x - a.x, b.y - a.y), a: Math.atan2(b.y - a.y, b.x - a.x) };
	};
	function pan(dx: number, dy: number) {
		const r = (cam.rot * Math.PI) / 180;
		const t = Math.cos((cam.tilt * Math.PI) / 180);
		const vx = dx / cam.z;
		const vy = dy / cam.z / Math.max(t, 0.35);
		cam = {
			...cam,
			cx: clamp(cam.cx - (vx * Math.cos(r) + vy * Math.sin(r)), 0, SIZE),
			cy: clamp(cam.cy - (-vx * Math.sin(r) + vy * Math.cos(r)), 0, SIZE)
		};
	}
	function down(e: PointerEvent) {
		stage.setPointerCapture(e.pointerId);
		cancelAnimationFrame(anim);
		pending = {};
		pts.set(e.pointerId, { x: e.clientX, y: e.clientY });
		last = pts.size === 2 ? pair() : null;
		downAt = pts.size === 1 ? { x: e.clientX, y: e.clientY, t: performance.now() } : null;
	}
	function move(e: PointerEvent) {
		const p = pts.get(e.pointerId);
		if (!p) return;
		const dx = e.clientX - p.x;
		const dy = e.clientY - p.y;
		p.x = e.clientX;
		p.y = e.clientY;
		if (pts.size === 1) pan(dx, dy);
		else if (pts.size === 2) {
			const now = pair();
			if (last) cam = { ...cam, z: inRange((cam.z * now.d) / last.d), rot: cam.rot + ((now.a - last.a) * 180) / Math.PI };
			last = now;
		}
	}
	function up(e: PointerEvent) {
		if (!pts.has(e.pointerId)) return;
		pts.delete(e.pointerId);
		if (downAt && pts.size === 0 && Math.hypot(e.clientX - downAt.x, e.clientY - downAt.y) < 8 && performance.now() - downAt.t < 350) {
			// The ray from the eye through the tap, onto the board: the space it lands in.
			const box = stage.getBoundingClientRect();
			const i = scene?.spaceUnder(e.clientX - box.left, e.clientY - box.top) ?? -1;
			// After this tap's click is over, or the sheet it opens would catch that click and close.
			if (i >= 0) setTimeout(() => onselect?.(i), 50);
		}
		downAt = null;
		last = pts.size === 2 ? pair() : null;
	}
	function wheel(e: WheelEvent) {
		e.preventDefault();
		cam = { ...cam, z: inRange(cam.z * Math.exp(-e.deltaY * 0.0015)) };
	}
	onMount(() => {
		const stop = (e: Event) => e.preventDefault();
		const touch = (e: TouchEvent) => {
			if (e.touches.length > 1) e.preventDefault();
		};
		document.addEventListener('gesturestart', stop);
		document.addEventListener('gesturechange', stop);
		stage.addEventListener('touchmove', touch, { passive: false });
		stage.addEventListener('wheel', wheel, { passive: false });
		return () => {
			document.removeEventListener('gesturestart', stop);
			document.removeEventListener('gesturechange', stop);
			stage.removeEventListener('touchmove', touch);
			stage.removeEventListener('wheel', wheel);
		};
	});

	// ---------- WebGL, and when to give up on it ----------
	let gl = $state(false);
	let ready = $state(false);
	let failed = false;
	function fail(why: 'webgl' | 'lost' | 'slow') {
		if (failed) return;
		failed = true;
		onfail?.(why);
	}
	onMount(() => {
		try {
			const probe = document.createElement('canvas').getContext('webgl2');
			probe?.getExtension('WEBGL_lose_context')?.loseContext();
			if (probe) gl = true;
			else fail('webgl');
		} catch {
			fail('webgl');
		}
	});
	// Weaker phones draw at a lower resolution; nobody draws above 2x.
	const nav = typeof navigator !== 'undefined' ? (navigator as Navigator & { deviceMemory?: number }) : null;
	const maxDpr = (nav?.hardwareConcurrency ?? 8) <= 4 || (nav?.deviceMemory ?? 8) <= 3 ? 1.5 : 2;
	let renderer: WebGLRenderer | null = null;
	let leaving = false;
	function makeRenderer(canvas: HTMLCanvasElement) {
		canvas.addEventListener('webglcontextlost', (e) => {
			e.preventDefault();
			if (!leaving) fail('lost');
		});
		renderer = new WebGLRenderer({ canvas, antialias: true, alpha: true, powerPreference: 'default' });
		return renderer;
	}
	// Threlte disposes the renderer; the context itself is let go here, so going in and
	// out of rooms never piles up WebGL contexts (browsers cap them).
	onDestroy(() => {
		leaving = true;
		const r = renderer;
		setTimeout(() => r?.forceContextLoss(), 0);
	});

	const bubbles = $state<Record<string, HTMLElement | null | undefined>>({});
</script>

<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Bricolage+Grotesque:opsz,wght@12..96,800&display=swap" />
</svelte:head>

<div
	class="stage"
	bind:this={stage}
	onpointerdown={down}
	onpointermove={move}
	onpointerup={up}
	onpointercancel={up}
	aria-hidden="true"
>
	{#if gl}
		<div class="gl" class:ready>
			<svelte:boundary onerror={() => fail('webgl')}>
				<Canvas renderMode="on-demand" toneMapping={NoToneMapping} shadows={false} dpr={[1, maxDpr]} createRenderer={makeRenderer}>
					<Scene
						bind:this={scene}
						{match}
						{colors}
						{selected}
						{at}
						{dice}
						{cam}
						{focusY}
						{aim}
						{bubbles}
						{ondie}
						onready={() => (ready = true)}
						onslow={() => fail('slow')}
					/>
				</Canvas>
			</svelte:boundary>
		</div>
	{/if}
	<div class="bubbles" class:ready>
		{#each match.players as p (p.id)}
			{#if !p.out}
				<span class="bubble" bind:this={bubbles[p.id]} style="--c:{colors[p.id]}">
					{#if people[p.id]}<Avatar user={people[p.id]} size={40} radius={20} online={people[p.id].is_bot ? undefined : people[p.id].online} />{/if}
				</span>
			{/if}
		{/each}
	</div>
</div>

<style>
	.stage {
		position: absolute;
		inset: 0;
		z-index: 0;
		isolation: isolate;
		overflow: hidden;
		touch-action: none;
		cursor: grab;
		user-select: none;
		-webkit-user-select: none;
		background: radial-gradient(120% 80% at 50% 45%, #13211d 0%, #0b1311 70%);
	}
	.gl,
	.bubbles {
		position: absolute;
		inset: 0;
		opacity: 0;
		transition: opacity 0.4s ease;
	}
	.gl.ready,
	.bubbles.ready {
		opacity: 1;
	}
	.bubbles {
		pointer-events: none;
		overflow: hidden;
	}
	/* Placed by the scene on every frame it draws: x, y at the pawn's head. */
	.bubble {
		position: absolute;
		left: 0;
		top: 0;
		display: block;
		padding: 2px;
		border-radius: 50%;
		background: var(--c);
		box-shadow: 0 2px 4px rgba(0, 0, 0, 0.4);
		line-height: 0;
		transform-origin: 50% 100%;
		transform: translate3d(-200px, -200px, 0);
		will-change: transform;
	}
	@media (prefers-reduced-motion: reduce) {
		.gl,
		.bubbles {
			transition: none;
		}
	}
</style>
