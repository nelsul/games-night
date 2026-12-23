<script lang="ts">
	// The 3D board, in plain CSS 3D (works in Safari and Chrome on phones). One finger
	// pans, two fingers zoom and turn; a tap on a space selects it. The page decides where
	// the pawns stand and which dice show (it plays the news one thing at a time: the dice,
	// then the walk); everything else comes from the match view.
	import { onMount } from 'svelte';
	import type { RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import { ART } from '../art/art';
	import { charSvg } from '../art/chars';
	import { pipBg } from '../dice';
	import Title from '../Title.svelte';
	import { decks, money, type MatchView } from '../types';
	import Box from './Box.svelte';
	import Building from './Building.svelte';
	import Landmarks from './Landmarks.svelte';
	import { GLIDE } from '../hud/glide';
	import { CENTER_AT, FRAME, MAP_SCALE, PAWN_LEAN, PERSP, RING, SIZE, buildingAt, center, fitView, pawnAt, rect } from './geometry';

	let {
		match,
		people,
		colors,
		mySeat = -1,
		selected = -1,
		at = {},
		dice,
		onselect
	}: {
		match: MatchView;
		people: Record<string, RoomPlayer>;
		colors: Record<string, string>;
		/** The viewer's place among the players (-1 when they don't play). */
		mySeat?: number;
		selected?: number;
		/** Where each pawn stands on screen (the match's place when missing). */
		at?: Record<string, number>;
		/** The dice on the table; they tumble when seq changes. */
		dice: { seq: number; values: number[] };
		onselect?: (i: number) => void;
	} = $props();

	const board = $derived(match.board);
	const groups = $derived(match.groups);
	const reduced = typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches;

	// ---------- camera ----------
	let stage: HTMLDivElement;
	let cam = $state({ cx: SIZE / 2, cy: SIZE / 2, z: 0.3, tilt: 48, rot: 0 });
	const clamp = (v: number, a: number, b: number) => Math.max(a, Math.min(b, v));

	// The stage size, kept by a ResizeObserver so gestures never force a layout. While the
	// stage has no size (hidden), it keeps the last one, and the board is fitted once it shows.
	let stageW = 375;
	let stageH = 500;
	let lookY = 0.48; // --focus-y, as Manaux.svelte sets it for short boards
	let zoomer: HTMLDivElement;
	let measured = false;
	function measure() {
		if (!stage.clientWidth || !stage.clientHeight) return false;
		stageW = stage.clientWidth;
		stageH = stage.clientHeight;
		const f = parseFloat(getComputedStyle(stage).getPropertyValue('--focus-y'));
		lookY = Number.isFinite(f) ? f / 100 : 0.48;
		measured = true;
		return true;
	}
	const fitted = (tilt: number) => fitView(stageW, stageH, tilt, lookY);
	const fitZoom = (tilt = cam.tilt) => fitted(tilt).z;
	// From a bit past the whole board to 3×, as pinching allows.
	const inRange = (z: number, tilt = cam.tilt) => clamp(z, fitZoom(tilt) * 0.8, 3);

	let anim = 0;
	// What the running animation is heading to: a second camera button adds to it
	// instead of dropping it (overview, then rotate, ends zoomed out and turned).
	let pending: Partial<typeof cam> = {};
	function animateTo(target: Partial<typeof cam>, duration = 450) {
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
			for (const key of Object.keys(target) as (keyof typeof cam)[]) next[key] = from[key] + (target[key]! - from[key]) * e;
			cam = next;
			if (k < 1) anim = requestAnimationFrame(step);
			else pending = {};
		};
		anim = requestAnimationFrame(step);
	}

	// The whole board is on screen, and stays so when the stage changes size or the camera
	// turns, until a pawn or a finger takes the camera somewhere.
	let whole = true;
	const wholeView = (tilt = cam.tilt, rot = cam.rot) => {
		const v = fitted(tilt);
		const r = (rot * Math.PI) / 180;
		return { cx: SIZE / 2 + v.near * Math.sin(r), cy: SIZE / 2 + v.near * Math.cos(r), z: v.z };
	};
	export function overview() {
		whole = true;
		animateTo(wholeView());
	}
	export function turn() {
		const rot = Math.round(cam.rot / 90) * 90 - 90;
		animateTo(whole ? { rot, ...wholeView(cam.tilt, rot) } : { rot });
	}
	export function tilt() {
		const tilts = [0, 32, 48];
		const k = tilts.findIndex((t) => Math.abs(t - cam.tilt) < 1);
		const next = tilts[(k + 1) % tilts.length];
		animateTo(whole ? { tilt: next, ...wholeView(next) } : { tilt: next, z: Math.min(cam.z, fitZoom(next) * 2.5) });
	}
	// Closer, if the camera isn't already (or on its way there); fresh: exactly that close.
	export function focus(i: number, zoom = 1.15, fresh = false) {
		whole = false;
		const [x, y] = center(i);
		animateTo({ cx: x, cy: y, z: fresh ? zoom : Math.max(zoom, pending.z ?? cam.z), tilt: Math.max(pending.tilt ?? cam.tilt, 32) }, 380);
	}

	onMount(() => {
		if (measure()) cam = { ...cam, ...wholeView() };
		// A new size (the dock grew or shrank): the whole board fits again, or what the camera
		// looks at glides to its new place on screen, along with the dock.
		const ro = new ResizeObserver(() => {
			const first = !measured;
			const was = lookY * stageH;
			if (!measure()) return;
			if (first) {
				if (whole) cam = { ...cam, ...wholeView() };
				return;
			}
			const moved = was - lookY * stageH;
			if (!reduced && Math.abs(moved) >= 4) zoomer.animate([{ translate: `0 ${moved}px` }, { translate: '0 0' }], { duration: GLIDE, easing: 'ease-out' });
			if (whole) animateTo(wholeView(), GLIDE);
			else if (cam.z < fitZoom() * 0.8) cam = { ...cam, z: fitZoom() * 0.8 };
		});
		ro.observe(stage);
		return () => {
			ro.disconnect();
			cancelAnimationFrame(anim);
		};
	});

	// ---------- gestures ----------
	const pts = new Map<number, { x: number; y: number }>();
	let last: { d: number; a: number } | null = null;
	let downAt: { x: number; y: number; t: number } | null = null;
	const pair = () => {
		const [a, b] = [...pts.values()];
		return { d: Math.hypot(b.x - a.x, b.y - a.y), a: Math.atan2(b.y - a.y, b.x - a.x) };
	};
	function pan(dx: number, dy: number) {
		if (dx || dy) whole = false;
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
			whole = false;
			if (last) cam = { ...cam, z: inRange((cam.z * now.d) / last.d), rot: cam.rot + ((now.a - last.a) * 180) / Math.PI };
			last = now;
		}
	}
	function up(e: PointerEvent) {
		if (!pts.has(e.pointerId)) return;
		pts.delete(e.pointerId);
		if (downAt && pts.size === 0 && Math.hypot(e.clientX - downAt.x, e.clientY - downAt.y) < 8 && performance.now() - downAt.t < 350) {
			const hit = document
				.elementsFromPoint(e.clientX, e.clientY)
				.map((n) => (n as HTMLElement).closest?.('[data-space]') as HTMLElement | null)
				.find(Boolean);
			// After this tap's click is over, or the sheet it opens would catch that click and close.
			if (hit) setTimeout(() => onselect?.(Number(hit.dataset.space)), 50);
		}
		downAt = null;
		last = pts.size === 2 ? pair() : null;
	}
	function wheel(e: WheelEvent) {
		e.preventDefault();
		whole = false;
		cam = { ...cam, z: inRange(cam.z * Math.exp(-e.deltaY * 0.0015)) };
	}
	onMount(() => {
		// iOS Safari: keep the page itself from zooming while pinching the board.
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

	// An SVG string as an image source (painted once, no DOM per shape).
	const svgUrl = (svg: string) => 'data:image/svg+xml;charset=utf-8,' + encodeURIComponent(svg.replace('<svg ', '<svg xmlns="http://www.w3.org/2000/svg" '));
	const SKY = svgUrl(ART.skyline);

	// A small jump each time the pawn moves a space, without rebuilding it.
	function hop(node: HTMLElement, n: number) {
		let last = n;
		return {
			update(next: number) {
				if (next === last || reduced) return;
				last = next;
				node.animate(
					[
						{ transform: 'translateY(0)' },
						{ transform: 'translateY(-30px) rotate(-6deg)', offset: 0.45 },
						{ transform: 'translateY(-12px) rotate(3deg)', offset: 0.7 },
						{ transform: 'translateY(0)' }
					],
					{ duration: 320, easing: 'ease-in-out' }
				);
			}
		};
	}

	// ---------- dice tumble on every roll ----------
	// The same dice tumble again on every roll, without being rebuilt.
	function tumble(node: HTMLElement, n: number) {
		return {
			update(next: number) {
				if (next === n || reduced) return;
				n = next;
				node.animate(
					[
						{ transform: 'none' },
						{ transform: 'translateZ(90px) rotateZ(160deg) rotateX(140deg)', offset: 0.35 },
						{ transform: 'translateZ(30px) rotateZ(300deg) rotateY(240deg)', offset: 0.7 },
						{ transform: 'rotateZ(360deg)' }
					],
					{ duration: 700, easing: 'ease-out' }
				);
			}
		};
	}

	// ---------- looks ----------
	const ownerColor = (i: number) => (match.owner[i] ? colors[match.owner[i]] : '');
	// The owner's character on their spaces, painted once per character.
	const charImg: Record<string, string> = {};
	const ownerArt = (i: number) => {
		const id = match.players.find((p) => p.id === match.owner[i])?.char ?? '';
		return (charImg[id] ??= svgUrl(charSvg(id, 40)));
	};
	const iconFor = (i: number) => {
		const sp = board[i];
		if (sp.kind === 'boat') return board[i].name === 'Aeroporto' ? 'plane' : 'boat';
		if (sp.kind === 'inst') return 'chip';
		if (sp.kind === 'card') return decks[sp.deck!].icon;
		if (sp.kind === 'tax') return 'tax';
		return 'tag';
	};
	const iconColor = (i: number) => {
		const sp = board[i];
		if (sp.kind === 'card') return decks[sp.deck!].color;
		if (sp.kind === 'boat') return '#8fd3e8';
		if (sp.kind === 'inst') return '#39d0b8';
		if (sp.kind === 'tax') return '#e8c9b8';
		return '#f2c230';
	};
	const subFor = (i: number) => {
		const sp = board[i];
		if (sp.kind === 'card') return 'Tire uma carta';
		if (sp.kind === 'tax') return '10% de tudo';
		if (sp.kind === 'zf') return 'Construa pela metade';
		// Owned: what it charges now, marked as rent so it isn't read as a price.
		if (match.owner[i]) return match.mortgaged[i] ? 'Hipotecado' : sp.kind === 'inst' ? `${money(match.rent[i] * 1000)} × dados` : `Aluguel ${money(match.rent[i])}`;
		return money(sp.price ?? 0);
	};
	const cornerArt: Record<string, string> = { start: 'start', jail: 'jam', pot: 'igarape', gojail: 'bus' };
	const cornerSub = (i: number) => {
		const subs: Record<string, string> = {
			start: 'Passou? Receba R$ 200 mil',
			jail: 'Ou só de passagem',
			pot: `Fundo: ${money(match.pot)}`,
			gojail: 'Vá para a Djalma'
		};
		return subs[board[i].kind] ?? '';
	};
	const extraIcons: Record<string, string> = {
		plane: `<svg viewBox="0 0 24 24" width="30" height="30" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M2 16l20-6-2-2-8 2-5-6H5l3 7-4 1-2-2H1l1 4z"/><path d="M3 21h18"/></svg>`,
		tax: `<svg viewBox="0 0 24 24" width="30" height="30" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M3 10l9-6 9 6"/><path d="M5 10v9h14v-9"/><path d="M9 19v-5h6v5"/><path d="M15 7h2"/></svg>`
	};
	const icon = (name: string) => (extraIcons[name] ?? ART.icon[name] ?? '').replace('width="34" height="34"', 'width="30" height="30"');

	const CARD_EDGES = 'repeating-linear-gradient(90deg,#f4efe6 0 2px,#cfc6b3 2px 3px)';
	const riverBars = $derived([0, 1, 2].map((k) => k < match.river_in));
	const order = ['porto', 'feira', 'edital'];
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
	<div class="zoomer" bind:this={zoomer} style="transform:scale({cam.z})">
		<div class="persp" style="perspective:{PERSP}px">
			<div
				class="board"
				style="width:{SIZE}px;height:{SIZE}px;transform:rotateX({cam.tilt}deg) rotateZ({cam.rot}deg) translate({-cam.cx}px,{-cam.cy}px)"
			>
				<!-- the wooden slab's edges -->
				<i class="slab" style="left:0;top:0;width:{SIZE}px;transform:rotateX(-90deg);box-shadow:inset 0 0 0 99px rgba(0,0,0,0.3)"></i>
				<i class="slab" style="left:0;top:{SIZE}px;width:{SIZE}px;transform:rotateX(-90deg)"></i>
				<i class="slab v" style="left:0;top:0;height:{SIZE}px;transform:rotateY(90deg);box-shadow:inset 0 0 0 99px rgba(0,0,0,0.15)"></i>
				<i class="slab v" style="left:{SIZE}px;top:0;height:{SIZE}px;transform:rotateY(90deg);box-shadow:inset 0 0 0 99px rgba(0,0,0,0.4)"></i>

				<!-- Everything lying flat on the board, in one layer: in a 3D scene each element is a
				     compositing layer of its own, and the 40 spaces, the map and its plaques as
				     separate ones ran phones out of memory. -->
				<div class="ground" style="width:{SIZE}px;height:{SIZE}px">
					<i class="inner" style="left:{FRAME - 2}px;top:{FRAME - 2}px;width:{RING + 4}px;height:{RING + 4}px"></i>

					<!-- the map and its plaques -->
					<div class="center" style="left:{CENTER_AT}px;top:{CENTER_AT}px;transform:scale({MAP_SCALE})">
						<img class="map" src={svgUrl(ART.map)} alt="" draggable="false" />
						<Landmarks ground />
						<div class="plaque title">
							<Title size={48} />
							<div class="b3">Rodada {match.round} de {match.max_rounds}{match.inflation > 100 ? ` · IPCA +${match.inflation - 100}%` : ''}</div>
						</div>
						<div class="plaque gauge">
							<div class="hd">Rio <b>{match.cheia ? 'Cheia' : 'Vazante'}</b></div>
							<div class="bars">
								{#each riverBars as on, k (k)}<i class:on class:low={!match.cheia}></i>{/each}
							</div>
							<div class="sm">Vira em {match.river_in} {match.river_in === 1 ? 'rodada' : 'rodadas'}</div>
						</div>
					</div>

					<!-- the 40 spaces; an owned one takes its owner's color and shows their character -->
					{#snippet price(i: number)}
						{#if match.owner[i]}
							<span class="pr owner"><img src={ownerArt(i)} alt="" draggable="false" /><span>{subFor(i)}</span></span>
						{:else}
							<span class="pr">{subFor(i)}</span>
						{/if}
					{/snippet}
					{#each board as sp, i (i)}
						{@const r = rect(i)}
						<div
							class="cell {r.side} {sp.kind}"
							class:sel={selected === i}
							class:mort={match.mortgaged[i]}
							class:owned={!!match.owner[i]}
							class:built={sp.kind === 'prop' && match.level[i] > 0}
							data-space={i}
							style="left:{r.x + 1}px;top:{r.y + 1}px;width:{r.w - 2}px;height:{r.h - 2}px;--own:{ownerColor(i)}"
						>
							{#if sp.kind === 'prop'}
								<img class="sky" src={SKY} alt="" draggable="false" />
								<div class="band" style="background:{groups[sp.group].color}">{groups[sp.group].name}</div>
								<div class="txt">
									<b class="nm">{sp.name}</b>
									{#if sp.river}<span class="rv">≈ beira-rio</span>{/if}
									{@render price(i)}
								</div>
							{:else if r.side === 'corner'}
								<img class="art" src={svgUrl(ART.corner[cornerArt[sp.kind]])} alt="" draggable="false" />
								<div class="plate"><b>{sp.name}</b><span>{cornerSub(i)}</span></div>
							{:else}
								<div class="txt special">
									<!-- eslint-disable-next-line svelte/no-at-html-tags -->
									<span class="ico" style="background:{iconColor(i)}">{@html icon(iconFor(i))}</span>
									<b class="nm">{sp.name}</b>
									{@render price(i)}
								</div>
							{/if}
							{#if match.embargo && sp.kind === 'prop' && sp.group === match.embargo.group}<i class="emb">Embargo</i>{/if}
						</div>
					{/each}
				</div>

				<!-- what stands on the map: the landmarks, the decks and the dice -->
				<div class="center solid" style="left:{CENTER_AT}px;top:{CENTER_AT}px;transform:scale3d({MAP_SCALE},{MAP_SCALE},{MAP_SCALE})">
					<Landmarks />
					{#each order as d, k (d)}
						{@const n = match.deck_sizes[d] ?? 0}
						<Box x={30 + k * 86} y={332} w={78} d={104} h={Math.max(3, n * 1.6)} wall="#f4efe6" roof={decks[d].color} pattern={CARD_EDGES}>
							{#snippet top()}
								<div class="deck-top">
									<!-- eslint-disable-next-line svelte/no-at-html-tags -->
									{@html icon(decks[d].icon)}
									<span>{decks[d].name}</span>
								</div>
							{/snippet}
						</Box>
					{/each}
					{#each dice.values as v, k (k)}
						<div class="die" use:tumble={dice.seq} style="left:{80 + k * 56}px;top:{470 + k * 10}px">
							{#each [0, 1, 2, 3] as f (f)}
								<div class="face f{f}" style="background-image:{pipBg(((v + f) % 6) + 1)}"></div>
							{/each}
							<div class="face top" style="background-image:{pipBg(v || 1)}"></div>
						</div>
					{/each}
				</div>

				<!-- constructions -->
				{#each board as sp, i (i)}
					{#if sp.kind === 'prop' && match.level[i] > 0}
						{@const [bx, by] = buildingAt(i, match.level[i])}
						<Building x={bx} y={by} level={match.level[i]} color={ownerColor(i)} river={sp.river} />
					{/if}
				{/each}

				<!-- pawns: the character with the player's photo above -->
				<!-- A pawn faces the camera, but never leans back further than PAWN_LEAN allows. -->
				<div class="pawns" style="--rot:{cam.rot}deg;--lean:{Math.max(cam.tilt, PAWN_LEAN)}deg">
					{#each match.players as p, k (p.id)}
						{#if !p.out}
							{@const spot = at[p.id] ?? p.at}
							{@const [px, py] = pawnAt(spot, k, match.players.length, mySeat)}
							<i class="base" class:now={match.turn === p.id} style="transform:translate3d({px - 20}px,{py - 20}px,0.5px);border-color:{colors[p.id]}"></i>
							<div class="pawn" style="transform:translate3d({px - 24}px,{py - 82}px,2px)">
								<div class="stand">
									<div class="fig" use:hop={spot}>
										<span class="face-photo" style="--c:{colors[p.id]}">
											{#if people[p.id]}<Avatar user={people[p.id]} size={24} radius={12} online={people[p.id].is_bot ? undefined : people[p.id].online} />{/if}
										</span>
										<!-- eslint-disable-next-line svelte/no-at-html-tags -->
										<span class="char">{@html charSvg(p.char, 40)}</span>
									</div>
								</div>
							</div>
						{/if}
					{/each}
				</div>
			</div>
		</div>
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
	/* Where the camera's center sits; a short board moves it down, under the news over it. */
	.zoomer {
		position: absolute;
		left: 50%;
		top: var(--focus-y, 48%);
		width: 0;
		height: 0;
		transform-origin: 0 0;
	}
	.persp {
		position: absolute;
		left: 0;
		top: 0;
		width: 0;
		height: 0;
		perspective-origin: 0 0;
		transform-style: preserve-3d;
	}
	.board {
		position: absolute;
		left: 0;
		top: 0;
		transform-origin: 0 0;
		transform-style: preserve-3d;
		font-family: var(--sans);
	}
	/* Flat: what is inside paints into this one layer. */
	.ground {
		position: absolute;
		left: 0;
		top: 0;
		border-radius: 14px;
		background: #4a3424;
		background-image:
			repeating-linear-gradient(90deg, rgba(0, 0, 0, 0.08) 0 2px, transparent 2px 23px),
			repeating-linear-gradient(90deg, rgba(255, 255, 255, 0.03) 0 1px, transparent 1px 9px);
	}
	.slab {
		position: absolute;
		height: 26px;
		transform-origin: 0 0;
		background: #2e2016;
		background-image: repeating-linear-gradient(0deg, rgba(0, 0, 0, 0.12) 0 2px, transparent 2px 9px);
	}
	.slab.v {
		width: 26px;
	}
	.inner {
		position: absolute;
		background: #1b2723;
		border-radius: 4px;
		box-shadow: 0 0 0 2px #6b4c33;
	}
	.center {
		position: absolute;
		width: 744px;
		height: 744px;
		transform-origin: 0 0;
	}
	.center.solid {
		transform-style: preserve-3d;
	}
	.map {
		position: absolute;
		inset: 0;
		width: 744px;
		height: 744px;
		display: block;
		pointer-events: none;
	}
	.plaque {
		position: absolute;
		background: rgba(11, 19, 17, 0.9);
		border: 2px solid #6b4c33;
		border-radius: 12px;
		color: #f4efe6;
		box-sizing: border-box;
	}
	/* The title plaque: the stacked wordmark (Title.svelte) and the round under it. The 3D
	   board paints the same (board3d/paint.ts, paintTitle). */
	.title {
		left: 60px;
		top: 604px;
		width: 624px;
		height: 116px;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 4px;
	}
	/* A fine double frame just inside the edge, like the border printed on a note. */
	.title::before {
		content: '';
		position: absolute;
		inset: 2px;
		border: 3px double rgba(242, 194, 48, 0.4);
		border-radius: 8px;
		pointer-events: none;
	}
	.title .b3 {
		font-size: 16px;
		line-height: 1;
		color: #b7c2bb;
		font-weight: 600;
	}
	.gauge {
		left: 12px;
		top: 8px;
		width: 230px;
		height: 74px;
		padding: 8px 12px;
		display: flex;
		flex-direction: column;
		gap: 5px;
	}
	.gauge .hd {
		display: flex;
		justify-content: space-between;
		font-size: 12px;
		font-weight: 800;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		color: #8fd3e8;
		line-height: 1;
	}
	.gauge .hd b {
		color: #f4efe6;
		letter-spacing: 0;
		font-size: 15px;
	}
	.gauge .bars {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 4px;
	}
	.gauge .bars i {
		height: 10px;
		border-radius: 3px;
		background: #26342f;
	}
	.gauge .bars i.on {
		background: #3a9fc4;
	}
	.gauge .bars i.on.low {
		background: #c9a26b;
	}
	.gauge .sm {
		font-size: 11px;
		color: #b7c2bb;
		line-height: 1;
	}
	.deck-top {
		position: absolute;
		inset: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 4px;
		text-align: center;
		color: #0b1311;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 13px;
		line-height: 1.05;
		padding: 6px;
		box-sizing: border-box;
		border-radius: 4px;
		box-shadow: inset 0 0 0 3px rgba(255, 255, 255, 0.45);
	}
	.deck-top :global(svg) {
		width: 26px;
		height: 26px;
	}
	.die {
		position: absolute;
		width: 40px;
		height: 40px;
		transform-style: preserve-3d;
	}
	.face {
		position: absolute;
		width: 40px;
		height: 40px;
		background: #fbf7ee;
		border-radius: 6px;
		box-shadow: inset 0 0 0 1px #cfc6b3;
		transform-origin: 0 0;
	}
	.f0 {
		left: 0;
		top: 0;
		transform: rotateX(90deg);
		box-shadow: inset 0 0 0 99px rgba(0, 0, 0, 0.2);
	}
	.f1 {
		left: 0;
		top: 40px;
		transform: rotateX(90deg);
	}
	.f2 {
		left: 0;
		top: 0;
		transform: rotateY(-90deg);
		box-shadow: inset 0 0 0 99px rgba(0, 0, 0, 0.1);
	}
	.f3 {
		left: 40px;
		top: 0;
		transform: rotateY(-90deg);
		box-shadow: inset 0 0 0 99px rgba(0, 0, 0, 0.3);
	}
	.face.top {
		transform: translateZ(40px);
	}

	/* spaces */
	.cell {
		position: absolute;
		box-sizing: border-box;
		background: #f1ead9;
		color: #1b2420;
		display: flex;
		overflow: hidden;
		border-radius: 2px;
	}
	.cell.bottom,
	.cell.top {
		flex-direction: column;
	}
	.cell.top .band,
	.cell.left .band {
		order: 9;
	}
	.cell.left,
	.cell.right {
		flex-direction: row;
	}
	.band {
		flex: none;
		display: flex;
		align-items: center;
		justify-content: center;
		font-size: 10px;
		font-weight: 800;
		letter-spacing: 0.12em;
		color: #0b1311;
		text-transform: uppercase;
	}
	.bottom .band,
	.top .band {
		height: 26px;
		letter-spacing: 0.05em;
		white-space: nowrap;
	}
	.left .band,
	.right .band {
		width: 24px;
		writing-mode: vertical-rl;
		font-size: 9px;
	}
	.txt {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: space-between;
		text-align: center;
		padding: 8px 5px 12px;
		position: relative;
	}
	.left .txt,
	.right .txt {
		padding: 6px 8px 10px;
	}
	.txt.special {
		justify-content: center;
		gap: 5px;
		background: #e7dfcc;
	}
	.nm {
		font-weight: 800;
		font-size: 14px;
		line-height: 1.08;
	}
	.pr {
		font-size: 13px;
		font-weight: 700;
		color: #4a5650;
		font-variant-numeric: tabular-nums;
	}
	.rv {
		font-size: 10px;
		font-weight: 800;
		color: #1f6f8b;
	}
	.ico {
		width: 42px;
		height: 42px;
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		color: #0b1311;
		flex: none;
	}
	.sky {
		position: absolute;
		left: 0;
		bottom: 0;
		width: 100%;
		height: 30px;
		opacity: 0.07;
		pointer-events: none;
	}
	/* An owned space takes its owner's color, so even from afar the board shows who has
	   what; its price becomes a plate with the owner's character. */
	.cell.owned {
		background: color-mix(in srgb, var(--own) 42%, #f1ead9);
	}
	.cell.owned .txt.special {
		background: color-mix(in srgb, var(--own) 42%, #e7dfcc);
	}
	.pr.owner {
		align-self: stretch;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1px;
		padding: 3px 4px 5px;
		border-radius: 8px;
		background: var(--own);
		color: #0b1311;
		font-size: 12px;
		font-weight: 800;
		line-height: 1.1;
		box-shadow: inset 0 -2px 0 rgba(0, 0, 0, 0.18);
	}
	.pr.owner img {
		width: 22px;
		height: 27.5px;
		flex: none;
	}
	/* A space on the left or right is wide and short: the character goes beside the rent, and
	   a transport's icon beside its name, or the last line would fall off the space. */
	.left .pr.owner,
	.right .pr.owner {
		flex-direction: row;
		justify-content: center;
		gap: 4px;
		padding: 3px 4px 4px;
		font-size: 11.5px;
	}
	.left.owned .txt.special,
	.right.owned .txt.special {
		display: grid;
		grid-template-columns: auto auto;
		align-content: center;
	}
	.left.owned .txt.special .ico,
	.right.owned .txt.special .ico {
		width: 34px;
		height: 34px;
	}
	.left.owned .txt.special .pr,
	.right.owned .txt.special .pr {
		grid-column: 1 / -1;
	}
	/* What is built stands next to the color band: the writing keeps clear of it. */
	.left.built .txt {
		padding-right: 46px;
	}
	.right.built .txt {
		padding-left: 46px;
	}
	.bottom.built .txt {
		padding-top: 44px;
	}
	/* On the far side what is built rises over the space: the rent goes right under the name. */
	.top.built .txt {
		justify-content: flex-start;
		gap: 4px;
	}
	.bottom.built .pr.owner img,
	.top.built .pr.owner img {
		display: none;
	}
	.cell.mort .txt {
		background: repeating-linear-gradient(135deg, #e3dccb 0 8px, #d6cfbd 8px 16px);
	}
	.emb {
		position: absolute;
		left: 50%;
		top: 50%;
		transform: translate(-50%, -50%) rotate(-18deg);
		background: #e23d3d;
		color: #fff;
		font-size: 10px;
		font-weight: 800;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		padding: 2px 6px;
		border-radius: 3px;
		font-style: normal;
	}
	.cell.corner {
		flex-direction: column;
		justify-content: flex-end;
	}
	.art {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		pointer-events: none;
	}
	.plate {
		position: relative;
		margin: 0 8px 8px;
		background: #0b1311;
		color: #f4efe6;
		border-radius: 6px;
		padding: 6px 8px;
		display: flex;
		flex-direction: column;
		gap: 2px;
		text-align: center;
	}
	.plate b {
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 15px;
		text-transform: uppercase;
		line-height: 1.02;
	}
	.plate span {
		font-size: 11px;
		color: #d8d0bf;
	}
	.cell.sel {
		box-shadow: inset 0 0 0 4px #f2c230;
	}

	/* pawns */
	.pawns {
		position: absolute;
		left: 0;
		top: 0;
		width: 0;
		height: 0;
		transform-style: preserve-3d;
		pointer-events: none;
	}
	.base {
		position: absolute;
		left: 0;
		top: 0;
		width: 40px;
		height: 40px;
		border-radius: 50%;
		border: 4px solid;
		box-sizing: border-box;
		background: rgba(0, 0, 0, 0.4);
		transition: transform 0.3s ease-in-out;
		pointer-events: none;
	}
	.base.now::after {
		content: '';
		position: absolute;
		inset: -10px;
		border-radius: 50%;
		border: 3px solid rgba(242, 194, 48, 0.7);
		animation: pulse 1.4s ease-in-out 3; /* a few times, then a still ring (see Manaux.svelte) */
	}
	@keyframes pulse {
		0% {
			transform: scale(0.7);
			opacity: 0.9;
		}
		100% {
			transform: scale(1.15);
			opacity: 0;
		}
	}
	/* The pawn moves by transform (cheap); its stand turns to face the camera. */
	.pawn {
		position: absolute;
		left: 0;
		top: 0;
		width: 48px;
		height: 82px;
		transform-style: preserve-3d;
		transition: transform 0.3s ease-in-out;
		pointer-events: none;
	}
	.stand {
		position: absolute;
		inset: 0;
		transform-origin: 50% 100%;
		transform: rotateZ(calc(-1 * var(--rot))) rotateX(calc(-1 * var(--lean)));
	}
	.fig {
		position: absolute;
		inset: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: flex-end;
	}
	.char {
		line-height: 0;
		filter: drop-shadow(0 0 1.5px #fff) drop-shadow(0 2px 2px rgba(0, 0, 0, 0.45));
	}
	.face-photo {
		display: block;
		padding: 2px;
		border-radius: 50%;
		background: var(--c);
		/* over the character's head, so the pawn reads as standing on its own space */
		margin-bottom: -8px;
		position: relative;
		z-index: 1;
		box-shadow: 0 2px 4px rgba(0, 0, 0, 0.4);
		line-height: 0;
	}
	@media (prefers-reduced-motion: reduce) {
		.base,
		.pawn {
			transition: none;
		}
		.base.now::after {
			animation: none;
		}
	}
</style>
