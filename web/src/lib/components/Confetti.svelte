<script lang="ts">
	// Confetti over the whole screen, drawn on one canvas that taps go through. burst() fires
	// two cannons from the bottom corners and a shower from the top; nothing is drawn (and no
	// frame is asked for) while there is no confetti in the air. With reduced motion it does nothing.
	import { onDestroy } from 'svelte';
	import { reducedMotion } from '$lib/feel.svelte';

	interface Piece {
		x: number;
		y: number;
		vx: number;
		vy: number;
		w: number;
		h: number;
		rot: number;
		spin: number;
		/** Phase and speed of the flutter (the piece turning on its own axis as it falls). */
		flip: number;
		flipSpeed: number;
		color: string;
		round: boolean;
		life: number;
	}

	const COLORS = ['#e3b341', '#f6d77a', '#fff3c4', '#ffffff', '#e5383b', '#46d369'];
	const GRAVITY = 1500; // px/s²
	const MAX = 420;

	let canvas = $state<HTMLCanvasElement>();
	let pieces: Piece[] = [];
	let raf = 0;
	let last = 0;
	let width = 0;
	let height = 0;

	const rand = (a: number, b: number) => a + Math.random() * (b - a);

	function piece(x: number, y: number, angle: number, speed: number): Piece {
		return {
			x,
			y,
			vx: Math.cos(angle) * speed,
			vy: Math.sin(angle) * speed,
			w: rand(6, 11),
			h: rand(9, 16),
			rot: rand(0, Math.PI * 2),
			spin: rand(-8, 8),
			flip: rand(0, Math.PI * 2),
			flipSpeed: rand(6, 14),
			color: COLORS[Math.floor(Math.random() * COLORS.length)],
			round: Math.random() < 0.18,
			life: rand(3.2, 4.8)
		};
	}

	function fit() {
		if (!canvas) return;
		const dpr = Math.min(2, window.devicePixelRatio || 1);
		width = window.innerWidth;
		height = window.innerHeight;
		canvas.width = Math.round(width * dpr);
		canvas.height = Math.round(height * dpr);
		canvas.getContext('2d')?.setTransform(dpr, 0, 0, dpr, 0, 0);
	}

	/** Fires the confetti. power scales how much (1 is a full celebration). */
	export function burst(power = 1) {
		if (reducedMotion || !canvas) return;
		fit();
		const n = Math.round(70 * power);
		// How hard the cannons fire: enough to cross a phone held upright or a wide monitor.
		const reach = Math.min(2600, Math.max(900, height * 1.5, Math.hypot(width, height) * 1.25));
		for (let i = 0; i < n; i++) {
			// Up and inwards from each bottom corner.
			pieces.push(piece(-10, height + 10, rand(-1.35, -0.75), rand(0.55, 1) * reach));
			pieces.push(piece(width + 10, height + 10, Math.PI - rand(-1.35, -0.75), rand(0.55, 1) * reach));
		}
		for (let i = 0; i < n; i++) {
			pieces.push(piece(rand(0, width), rand(-height * 0.5, -10), rand(1.2, 1.9), rand(40, 220)));
		}
		if (pieces.length > MAX) pieces = pieces.slice(-MAX);
		if (!raf) {
			last = performance.now();
			raf = requestAnimationFrame(frame);
		}
	}

	function frame(now: number) {
		const ctx = canvas?.getContext('2d');
		if (!ctx) {
			raf = 0;
			return;
		}
		const dt = Math.min(0.05, (now - last) / 1000);
		last = now;
		ctx.clearRect(0, 0, width, height);
		const alive: Piece[] = [];
		for (const p of pieces) {
			p.vy += GRAVITY * dt;
			// Air: paper slows down fast and then drifts.
			p.vx *= 1 - 1.6 * dt;
			p.vy *= 1 - 1.1 * dt;
			p.x += p.vx * dt + Math.sin(p.flip) * 22 * dt;
			p.y += p.vy * dt;
			p.rot += p.spin * dt;
			p.flip += p.flipSpeed * dt;
			p.life -= dt;
			if (p.life <= 0 || p.y > height + 40) continue;
			alive.push(p);
			ctx.save();
			ctx.globalAlpha = Math.min(1, p.life * 1.5);
			ctx.translate(p.x, p.y);
			ctx.rotate(p.rot);
			ctx.scale(1, Math.cos(p.flip));
			ctx.fillStyle = p.color;
			if (p.round) {
				ctx.beginPath();
				ctx.arc(0, 0, p.w / 2, 0, Math.PI * 2);
				ctx.fill();
			} else {
				ctx.fillRect(-p.w / 2, -p.h / 2, p.w, p.h);
			}
			ctx.restore();
		}
		pieces = alive;
		if (pieces.length) {
			raf = requestAnimationFrame(frame);
		} else {
			ctx.clearRect(0, 0, width, height);
			raf = 0;
		}
	}

	onDestroy(() => {
		cancelAnimationFrame(raf);
		pieces = [];
	});
</script>

<canvas bind:this={canvas} aria-hidden="true"></canvas>

<style>
	canvas {
		position: fixed;
		inset: 0;
		width: 100%;
		height: 100%;
		z-index: 70;
		pointer-events: none;
	}
</style>
