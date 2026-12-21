<script module lang="ts">
	import type { Spot } from './layout';
	import type { Face, Tile } from './types';

	export interface Flyer extends Spot {
		tile: Tile;
		face?: Face;
	}
	const ribbonOf = { coral: '#ff6f57', blue: '#35b8c9', gold: '#ffc233', violet: '#9a6be0', wind: '#ff6f57' };
</script>

<script lang="ts">
	// A long run leaves: its kites light up one by one, then follow the leader in a long curl
	// over the sky and away. It starts exactly where the set was, so nobody sees the swap.
	import { onMount } from 'svelte';
	import type { Fx } from './art/fx';
	import Kite from './Kite.svelte';
	import type { Box } from './layout';

	let { kites, box, fx, wait = 0, ondone }: { kites: Flyer[]; box: Box; fx: Fx | null; wait?: number; ondone: () => void } = $props();
	const els = $state<HTMLElement[]>([]);

	const RISE = 460; // ms lighting up before the first one leaves
	const LAG = 62; // ms between one kite and the next
	const TRIP = 1750; // ms each one takes
	const SLOW = 0.35; // the part of the trip spent picking up speed

	onMount(() => {
		const n = kites.length;
		const cx = kites.reduce((s, k) => s + k.x, 0) / n;
		const cy = kites.reduce((s, k) => s + k.y, 0) / n;
		const at = (x: number, y: number) => ({ x: box.x + box.w * x, y: box.y + box.h * y });
		// Out to the left, over the top, down the right side, back under, and off.
		const knots = [{ x: cx, y: cy }, { x: cx - box.w * 0.12, y: cy + box.h * 0.1 }, at(0.14, 0.42), at(0.36, 0.12), at(0.72, 0.2), at(0.74, 0.56), at(0.42, 0.6), at(0.38, 0.28), at(0.8, 0.02), { x: box.x + box.w * 1.15, y: box.y - 140 }];
		const path: { x: number; y: number; far: number }[] = [];
		let far = 0;
		for (let i = 0; i < knots.length - 1; i++) {
			const [p0, p1, p2, p3] = [knots[Math.max(0, i - 1)], knots[i], knots[i + 1], knots[Math.min(knots.length - 1, i + 2)]];
			for (let s = 0; s < 16; s++) {
				const t = s / 16;
				const mix = (a: number, b: number, c: number, d: number) => 0.5 * (2 * b + (c - a) * t + (2 * a - 5 * b + 4 * c - d) * t * t + (3 * b - a - 3 * c + d) * t * t * t);
				const p = { x: mix(p0.x, p1.x, p2.x, p3.x), y: mix(p0.y, p1.y, p2.y, p3.y) };
				const last = path[path.length - 1];
				if (last) far += Math.hypot(p.x - last.x, p.y - last.y);
				path.push({ ...p, far });
			}
		}
		function along(u: number) {
			const want = u * far;
			let i = 1;
			while (i < path.length - 1 && path[i].far < want) i++;
			const [a, b] = [path[i - 1], path[i]];
			const t = Math.min(1, (want - a.far) / (b.far - a.far || 1));
			return { x: a.x + (b.x - a.x) * t, y: a.y + (b.y - a.y) * t, tilt: Math.atan2(b.y - a.y, b.x - a.x) };
		}

		const pos = kites.map((s) => ({ x: s.x, y: s.y, k: s.k }));
		let flying = true;
		let raf = 0;
		let start = 0;
		const ribbons = setTimeout(() => kites.forEach((s, i) => fx?.ribbon(() => (flying ? pos[i] : null), ribbonOf[s.tile.s])), wait + 200);
		function frame(now: number) {
			start ||= now + wait;
			const t = now - start;
			let left = 0;
			kites.forEach((s, i) => {
				const order = n - 1 - i; // the highest number leads
				const hop = Math.max(0, Math.min(1, (t - order * 38) / 260));
				const u = Math.max(0, Math.min(1, (t - RISE - order * LAG) / TRIP));
				if (u < 1) left++;
				const p = along(u < SLOW ? (u * u) / (2 * SLOW - SLOW * SLOW) : (2 * u - SLOW) / (2 - SLOW));
				const own = 1 - Math.min(1, u / 0.3);
				const keep = own * own * (3 - 2 * own);
				const lift = Math.sin(hop * Math.PI) * 12;
				const x = p.x + (s.x - cx) * keep;
				const y = p.y + (s.y - cy) * keep - lift - hop * 5 * keep;
				const size = 1 + 0.28 * Math.sin(Math.PI * Math.min(1, u * 1.15)) - 0.55 * Math.max(0, u - 0.72) * 3.2;
				const turn = u > 0.02 ? Math.max(-26, Math.min(26, Math.sin(p.tilt) * 30)) : (s.r ?? 0);
				pos[i].x = x;
				pos[i].y = y;
				pos[i].k = s.k * size;
				const el = els[i];
				if (el) el.style.transform = `translate(${x - s.k / 2}px, ${y - s.k * 0.56}px) rotate(${turn}deg) scale(${Math.max(0.2, size)})`;
			});
			if (left) raf = requestAnimationFrame(frame);
			else {
				flying = false;
				ondone();
			}
		}
		raf = requestAnimationFrame(frame);
		return () => {
			flying = false;
			cancelAnimationFrame(raf);
			clearTimeout(ribbons);
		};
	});
</script>

{#each kites as s, i (s.tile.id)}
	<span class="flyer" bind:this={els[i]} style="--k: {s.k}px; --lit: {wait + (kites.length - 1 - i) * 38}ms; transform: translate({s.x - s.k / 2}px, {s.y - s.k * 0.56}px) rotate({s.r ?? 0}deg)">
		<Kite tile={s.tile} face={s.face} />
	</span>
{/each}

<style>
	.flyer {
		position: absolute;
		left: 0;
		top: 0;
		z-index: 30;
		pointer-events: none;
		will-change: transform;
	}
	.flyer::before {
		content: '';
		position: absolute;
		inset: calc(var(--k) * -0.35);
		border-radius: 50%;
		background: radial-gradient(closest-side, rgb(255 226 140 / 0.95), rgb(255 201 74 / 0.35) 60%, transparent);
		animation: lit 0.5s var(--lit) both;
	}
	.flyer :global(.kite) {
		position: relative;
	}
	@keyframes lit {
		from {
			opacity: 0;
			scale: 0.4;
		}
		60% {
			opacity: 1;
			scale: 1.1;
		}
		to {
			opacity: 0.75;
			scale: 1;
		}
	}
</style>
