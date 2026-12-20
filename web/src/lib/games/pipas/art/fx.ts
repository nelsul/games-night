// What the wind does: streaks with a curl in them, ribbon tails that trail behind moving
// kites, and paper bits. One canvas over the whole match that taps go through. It only
// draws while something is in the air.
import { reducedMotion } from '$lib/feel.svelte';

interface Streak {
	pts: [number, number][];
	at: number;
	speed: number;
	len: number;
	wait: number;
	width: number;
}
interface Bit {
	x: number;
	y: number;
	vx: number;
	vy: number;
	rot: number;
	spin: number;
	flip: number;
	size: number;
	color: string;
	life: number;
	age: number;
}
export interface Ribbon {
	/** Where its kite is now; null lets go of it and it fades. */
	follow: () => { x: number; y: number; k: number } | null;
	color: string;
	nodes: { x: number; y: number; px: number; py: number }[];
	fade: number;
}

const NODES = 9;

export function makeFx(canvas: HTMLCanvasElement) {
	const g = canvas.getContext('2d')!;
	let streaks: Streak[] = [];
	let bits: Bit[] = [];
	let ribbons: Ribbon[] = [];
	let raf = 0;
	let last = 0;
	let time = 0;

	function size() {
		const r = Math.min(2, window.devicePixelRatio || 1);
		const w = Math.round(canvas.clientWidth * r);
		const h = Math.round(canvas.clientHeight * r);
		if (canvas.width !== w || canvas.height !== h) {
			canvas.width = w;
			canvas.height = h;
		}
		g.setTransform(r, 0, 0, r, 0, 0);
	}

	function streak(s: Streak, dt: number): boolean {
		if ((s.wait -= dt) > 0) return true;
		s.at += s.speed * dt;
		const n = s.pts.length;
		const head = Math.min(n - 1, Math.floor(s.at));
		const tail = Math.max(0, Math.floor(s.at - s.len));
		if (tail >= n - 1) return false;
		// Flat ends: round ones overlap, and where two see-through pieces do there is a bead.
		g.lineCap = 'butt';
		for (let i = tail + 1; i <= head; i += 2) {
			const p = (i - tail) / s.len;
			g.strokeStyle = `rgb(255 255 255 / ${(0.62 * Math.sin(Math.PI * Math.min(1, p))).toFixed(3)})`;
			g.lineWidth = s.width * (0.4 + 0.6 * Math.sin(Math.PI * Math.min(1, p)));
			g.beginPath();
			g.moveTo(s.pts[i - 1][0], s.pts[i - 1][1]);
			g.lineTo(s.pts[i][0], s.pts[i][1]);
			const b = s.pts[Math.min(head, i + 1)];
			g.lineTo(b[0], b[1]);
			g.stroke();
		}
		return true;
	}

	function bit(b: Bit, dt: number): boolean {
		b.age += dt;
		if (b.age > b.life) return false;
		b.vy += 260 * dt;
		b.vx *= 1 - 1.4 * dt;
		b.vy *= 1 - 1.9 * dt;
		b.x += (b.vx + Math.sin(time * 3 + b.flip) * 26) * dt;
		b.y += b.vy * dt;
		b.rot += b.spin * dt;
		g.save();
		g.globalAlpha = Math.min(1, (b.life - b.age) * 2);
		g.translate(b.x, b.y);
		g.rotate(b.rot);
		g.scale(1, Math.cos(time * 7 + b.flip));
		g.fillStyle = b.color;
		g.fillRect(-b.size / 2, -b.size * 0.36, b.size, b.size * 0.72);
		g.restore();
		return true;
	}

	function ribbon(r: Ribbon, dt: number): boolean {
		const to = r.follow();
		if (!to && (r.fade -= dt * 2.2) <= 0) return false;
		const k = to?.k ?? 40;
		const gap = k * 0.2;
		if (to) {
			r.nodes[0].x = to.x;
			r.nodes[0].y = to.y;
		}
		for (let i = 1; i < NODES; i++) {
			const p = r.nodes[i];
			const vx = (p.x - p.px) * 0.94;
			const vy = (p.y - p.py) * 0.94;
			p.px = p.x;
			p.py = p.y;
			p.x += vx + Math.sin(time * 5 + i * 0.8) * 9 * dt;
			p.y += vy + 620 * dt * dt;
		}
		for (let turn = 0; turn < 3; turn++)
			for (let i = 1; i < NODES; i++) {
				const a = r.nodes[i - 1];
				const b = r.nodes[i];
				const dx = b.x - a.x;
				const dy = b.y - a.y;
				const d = Math.hypot(dx, dy) || 1;
				const pull = (d - gap) / d;
				b.x -= dx * pull;
				b.y -= dy * pull;
			}
		g.globalAlpha = Math.max(0, r.fade);
		g.strokeStyle = 'rgb(255 246 228 / .95)';
		g.lineWidth = 1.6;
		g.beginPath();
		r.nodes.forEach((p, i) => (i ? g.lineTo(p.x, p.y) : g.moveTo(p.x, p.y)));
		g.stroke();
		// Paper bows along the string, smaller towards the end.
		for (let i = 2; i < NODES; i += 2) {
			const a = r.nodes[i - 1];
			const b = r.nodes[i];
			const w = k * (0.2 - i * 0.009);
			g.save();
			g.translate(b.x, b.y);
			g.rotate(Math.atan2(b.y - a.y, b.x - a.x));
			g.fillStyle = i % 4 ? r.color : '#fff3df';
			g.beginPath();
			g.moveTo(0, 0);
			g.lineTo(-w * 0.45, -w);
			g.lineTo(w * 0.45, -w);
			g.lineTo(-w * 0.45, w);
			g.lineTo(w * 0.45, w);
			g.closePath();
			g.fill();
			g.restore();
		}
		g.globalAlpha = 1;
		return true;
	}

	function frame(now: number) {
		raf = 0;
		const dt = Math.min(0.04, (now - last) / 1000 || 0.016);
		last = now;
		time += dt;
		g.clearRect(0, 0, canvas.clientWidth, canvas.clientHeight);
		streaks = streaks.filter((s) => streak(s, dt));
		ribbons = ribbons.filter((r) => ribbon(r, dt));
		bits = bits.filter((b) => bit(b, dt));
		if (streaks.length || ribbons.length || bits.length) raf = requestAnimationFrame(frame);
	}

	function wake() {
		if (raf) return;
		size();
		last = performance.now();
		raf = requestAnimationFrame(frame);
	}

	return {
		/** A gust crossing the screen between two heights: a few long lines, some with a curl. */
		gust(top: number, bottom: number, power = 1) {
			if (reducedMotion) return;
			const w = canvas.clientWidth;
			const n = Math.round(2 + power * 3);
			for (let i = 0; i < n; i++) {
				const y0 = top + ((i + Math.random()) / n) * (bottom - top);
				const wave = 8 + Math.random() * 16;
				const long = 120 + Math.random() * 90;
				const phase = Math.random() * 6;
				const curl = Math.random() < 0.6 ? w * (0.25 + Math.random() * 0.5) : -1;
				const r = 10 + Math.random() * 12;
				const pts: [number, number][] = [];
				const yAt = (x: number) => y0 + Math.sin(x / long + phase) * wave;
				for (let x = -140; x < w + 160; x += 5) {
					pts.push([x, yAt(x)]);
					if (curl > 0 && x <= curl && x + 5 > curl)
						for (let a = 0; a < Math.PI * 2; a += 5 / r) pts.push([x + Math.sin(a) * r, yAt(x) - r + Math.cos(a) * r]);
				}
				streaks.push({ pts, at: 0, speed: 190 + Math.random() * 110 * power, len: 34 + Math.random() * 30, wait: i * 0.09 + Math.random() * 0.1, width: 1.6 + Math.random() * 1.3 });
			}
			wake();
		},
		/** A shooting star, for the quiet of the night. */
		star() {
			if (reducedMotion) return;
			const x = canvas.clientWidth * (0.4 + Math.random() * 0.55);
			const y = canvas.clientHeight * (0.07 + Math.random() * 0.14);
			const long = 150 + Math.random() * 110;
			const pts = Array.from({ length: 60 }, (_, i): [number, number] => [x - (long * i) / 59, y + (long * 0.42 * i) / 59]);
			streaks.push({ pts, at: 0, speed: 92, len: 32, wait: 0, width: 2.4 });
			wake();
		},
		/** Bits of paper thrown from a point. */
		burst(x: number, y: number, colors: string[], n = 16, power = 1) {
			if (reducedMotion) return;
			for (let i = 0; i < n; i++) {
				const a = -Math.PI / 2 + (Math.random() - 0.5) * 2.6;
				const v = (140 + Math.random() * 240) * power;
				bits.push({
					x,
					y,
					vx: Math.cos(a) * v,
					vy: Math.sin(a) * v,
					rot: Math.random() * 6,
					spin: (Math.random() - 0.5) * 9,
					flip: Math.random() * 6,
					size: 5 + Math.random() * 6,
					color: colors[i % colors.length],
					life: 1.2 + Math.random() * 1.4,
					age: 0
				});
			}
			wake();
		},
		/** Hangs a tail on something that moves, until follow returns null. */
		ribbon(follow: Ribbon['follow'], color: string) {
			const at = follow();
			if (reducedMotion || !at) return;
			const nodes = Array.from({ length: NODES }, (_, i) => ({ x: at.x, y: at.y + i * 4, px: at.x, py: at.y + i * 4 }));
			ribbons.push({ follow, color, nodes, fade: 1 });
			wake();
		},
		destroy() {
			cancelAnimationFrame(raf);
			raf = 0;
			streaks = [];
			bits = [];
			ribbons = [];
		}
	};
}
export type Fx = ReturnType<typeof makeFx>;
