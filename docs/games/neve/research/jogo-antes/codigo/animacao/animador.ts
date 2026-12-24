// What is moving in a fight right now. The game says what happened (jogo.svelte.ts plays the
// server's events: this one strikes that one); the stage (Palco.svelte) asks, each frame, how
// everybody is. Nothing here is state of the match: dropping it all leaves everyone standing.
import type { Quadro } from '../art/poses';
import { RETO, type Dobra, type Malha, type Pe, type Pintura } from './malha';
import { MOVIMENTOS, valor, type Movimento, type Nome } from './movimentos';

/** Where somebody stands on the canvas, in CSS pixels: the middle of their feet, and their size. */
export interface Lugar {
	x: number;
	y: number;
	w: number;
	h: number;
	/** 1 faces right, -1 faces left. */
	dir: number;
	/** How far ahead of their feet their painted blow goes, in pixels; 0 without one. */
	reach: number;
	colors: Pintura['colors'];
}

/** How a body is, besides how it breathes. dx and dy are pixels from its place. */
export interface Pose {
	dx: number;
	dy: number;
	up: number;
	sy: number;
	lean: number;
	flash: number;
	alpha: number;
	wind: number;
	shake: number;
	/** Out of its place, toward a target: it is drawn in front. */
	away: boolean;
	/** Which of their poses, when a move asks for one. */
	quadro?: Quadro;
}

const PARADO: Pose = { dx: 0, dy: 0, up: 0, sy: 1, lean: 0, flash: 0, alpha: 1, wind: 1, shake: 0, away: false };
/** These begin somewhere else on purpose: nothing leads into them. */
const NOVOS: Nome[] = ['cai', 'levanta', 'surge'];
const BLEND = 90;

interface Ato {
	nome: Nome | 'volta';
	move: Movimento;
	at: number;
	to?: string;
	from: Pose;
	/** The weapon in hand isn't the one they were painted with: the body moves, and an arm goes out
	 *  when the blow does. */
	plain?: boolean;
}
export type Tiro = 'flecha' | 'pedra' | 'arcano' | 'devocao' | 'rojao';
interface Voo {
	tipo: Tiro;
	from: string;
	to: string;
	at: number;
	ms: number;
}
interface Lasca {
	x: number;
	y: number;
	vx: number;
	vy: number;
	fall: number;
	rot: number;
	size: number;
	at: number;
	ms: number;
	color: [number, number, number];
	soft: boolean;
	/** The ground under it. */
	foot: Pe;
}
interface Marca {
	key: string;
	tipo: 'corte' | 'clarao';
	at: number;
	color: [number, number, number];
	dir: number;
}
/** What a blow does to the picture: how much closer, how much of a shake, and around whom. */
export interface Tranco {
	zoom: number;
	shake: number;
	at: Lugar;
}
const LUZ: Partial<Record<string, [number, number, number]>> = { arcano: [0.62, 0.72, 1], devocao: [1, 0.86, 0.5], rojao: [1, 0.6, 0.26] };
const FAISCAS: [number, number, number][] = [[1, 0.72, 0.3], [1, 0.5, 0.24], [1, 0.92, 0.66]];
const CURA: [number, number, number][] = [[0.56, 0.78, 0.6], [1, 0.9, 0.6], [0.8, 0.93, 0.75]];

export class Animador {
	/** A stage is drawing. Without one (less motion asked for, light graphics, no WebGL) nobody
	 *  waits for a blow to land. */
	on = false;
	/** In milliseconds, and it stands still for an instant when a blow lands. */
	clock = 0;
	places = new Map<string, Lugar>();

	private acts = new Map<string, Ato>();
	private last = new Map<string, Pose>();
	private stop = 0;
	private flying: Voo[] = [];
	private chips: Lasca[] = [];
	private marks: Marca[] = [];
	/** A blow the camera hasn't answered yet. */
	private jolt: Tranco | null = null;

	/** Something is happening: worth every frame. Otherwise half of them will do. */
	get busy(): boolean {
		return this.acts.size > 0 || this.flying.length > 0 || this.chips.length > 0 || this.marks.length > 0;
	}

	play(key: string, nome: Nome, to?: string, plain = false) {
		if (!this.on) return;
		const from = NOVOS.includes(nome) ? undefined : this.last.get(key);
		this.acts.set(key, { nome, move: MOVIMENTOS[nome], at: this.clock, to, from: from ?? PARADO, plain });
	}
	/** Whether somebody is in the middle of this. */
	doing(key: string, ...nomes: Nome[]): boolean {
		return nomes.includes(this.acts.get(key)?.nome as Nome);
	}

	shoot(tipo: Tiro, from: string, to: string, after: number, ms: number) {
		if (this.on) this.flying.push({ tipo, from, to, at: this.clock + after, ms });
	}

	/** A blow lands: everything stops for an instant, chips fly, the picture shakes a little. */
	land(key: string, weight: number, perfect: boolean, how: Tiro | 'corte' | '') {
		const p = this.places.get(key);
		if (!this.on || !p) return;
		this.stop = perfect ? 130 : 75;
		this.jolt = { zoom: perfect ? 0.075 : 0.03, shake: perfect ? 6 : 2 + 3 * Math.min(1, weight), at: p };
		const light = LUZ[how];
		if (how === 'corte' || light) this.marks.push({ key, tipo: light ? 'clarao' : 'corte', at: this.clock, color: light ?? [1, 0.99, 0.94], dir: p.dir });
		for (let i = 0, n = perfect ? 20 : 11; i < n; i++) {
			const color = light && i % 2 ? light : p.colors[i % p.colors.length];
			this.chips.push({ x: p.x + p.dir * p.w * 0.1, y: p.y - p.h * 0.58, vx: -p.dir * p.h * (0.2 + Math.random() * 0.95), vy: -p.h * (0.15 + Math.random() * 0.95), fall: p.h * 3.4, rot: Math.random() * 6, size: 3 + p.h * (0.025 + Math.random() * 0.04), at: this.clock, ms: 420 + Math.random() * 420, color, soft: false, foot: p });
		}
		// A firework: sparks all around, that hang in the air and fall slowly.
		if (how === 'rojao')
			for (let i = 0; i < 26; i++) {
				const [turn, speed] = [(i / 26) * 6.28 + Math.random() * 0.2, p.h * (0.7 + Math.random() * 0.8)];
				this.chips.push({ x: p.x, y: p.y - p.h * 0.55, vx: Math.cos(turn) * speed, vy: Math.sin(turn) * speed - p.h * 0.2, fall: p.h * 1.3, rot: 0, size: p.h * (0.05 + Math.random() * 0.05), at: this.clock, ms: 480 + Math.random() * 360, color: FAISCAS[i % 3], soft: true, foot: p });
			}
	}
	/** Motes that rise around somebody. */
	rise(key: string) {
		const p = this.places.get(key);
		if (!this.on || !p) return;
		for (let i = 0; i < 10; i++) this.chips.push({ x: p.x + (Math.random() - 0.5) * p.w * 0.9, y: p.y - p.h * Math.random() * 0.5, vx: 0, vy: -p.h * (0.35 + Math.random() * 0.35), fall: 0, rot: 0, size: p.h * (0.035 + Math.random() * 0.03), at: this.clock + i * 35, ms: 620 + Math.random() * 300, color: CURA[i % 3], soft: true, foot: p });
	}

	/** Everybody back in place, at once: it was skipped, or another fight begins. */
	clear() {
		this.acts.clear();
		this.last.clear();
		this.flying = [];
		this.chips = [];
		this.marks = [];
		this.stop = 0;
		this.jolt = null;
	}
	/** Those who stayed as a move left them (beaten, gone) are the server's to tell from here on. */
	settle() {
		for (const [key, a] of this.acts) if (a.move.stay) this.acts.delete(key);
	}

	tick(ms: number) {
		if (this.stop > 0) {
			this.stop -= ms;
			return;
		}
		this.clock += ms;
	}

	pose(key: string): Pose {
		const a = this.acts.get(key);
		if (!a) return PARADO;
		const t = this.clock - a.at;
		const m = a.move;
		if (t >= m.ms && !m.stay) {
			const end = this.last.get(key);
			this.acts.delete(key);
			this.last.delete(key);
			// A move that ends out of place (a long wait, crouched) is walked back, not cut.
			if (end && a.nome !== 'volta' && (Math.abs(end.sy - 1) > 0.02 || Math.abs(end.dx) > 2)) {
				this.acts.set(key, { nome: 'volta', move: { ms: 160 }, at: this.clock, from: end });
				return end;
			}
			return PARADO;
		}
		const me = this.places.get(key);
		const it = a.to ? this.places.get(a.to) : undefined;
		const h = me?.h ?? 0;
		const dir = me?.dir ?? 1;
		const go = valor(m.go, t);
		// Up to the target, not into it, and never backwards.
		const far = me && it ? (it.x - me.x) * dir : 0;
		const way = me && it ? Math.max(0, far - (me.reach && !a.plain ? me.reach * 0.88 : (it.w + me.w) * 0.36)) : h * 0.5;
		const p: Pose = {
			dx: dir * (go * way + valor(m.x, t) * h),
			dy: me && it ? go * (it.y - me.y) * 0.8 : 0,
			up: valor(m.up, t) * h,
			sy: valor(m.sy, t, 1),
			lean: valor(m.lean, t),
			flash: valor(m.flash, t),
			alpha: valor(m.alpha, t, 1),
			wind: valor(m.wind, t, 1),
			shake: valor(m.shake, t),
			away: go > 0.05,
			quadro: ((q) => (!a.plain ? q : q === 'golpe' || q === 'fim' ? 'gesto' : undefined))(m.pose?.findLast(([at]) => at <= t)?.[1])
		};
		if (t < BLEND) {
			const k = t / BLEND;
			for (const n of ['dx', 'dy', 'up', 'sy', 'lean'] as const) p[n] = a.from[n] + (p[n] - a.from[n]) * k;
		}
		this.last.set(key, p);
		return p;
	}

	/** The ground shakes, with nobody hit. */
	quake() {
		const p = [...this.places.values()].at(-1);
		if (this.on && p) this.jolt = { zoom: 0.03, shake: 9, at: p };
	}
	/** The blow that landed since this was last asked. */
	jolted(): Tranco | null {
		const j = this.jolt;
		this.jolt = null;
		return j;
	}

	/** A light has just burst over them: with it, they flash less, or they would be gone for an instant. */
	lit(key: string): boolean {
		return this.marks.some((m) => m.tipo === 'clarao' && m.key === key);
	}
	/** The brightest light in the air or just landed, for a scene that is lit by it. */
	glow(): { x: number; y: number; foot: Pe; color: [number, number, number]; k: number } | null {
		for (const f of this.flying) {
			const [a, b] = [this.places.get(f.from), this.places.get(f.to)];
			if (!(f.tipo in LUZ) || !a || !b || this.clock < f.at) continue;
			const k = Math.min(1, (this.clock - f.at) / f.ms);
			const y = a.y + (b.y - a.y) * k;
			return { x: a.x + (b.x - a.x) * k, y: y - a.h * 0.7, foot: { x: a.x + (b.x - a.x) * k, y }, color: LUZ[f.tipo]!, k: 0.8 };
		}
		const c = this.marks.find((m) => m.tipo === 'clarao');
		const p = c && this.places.get(c.key);
		return c && p ? { x: p.x, y: p.y - p.h * 0.55, foot: p, color: c.color, k: 1.5 * (1 - (this.clock - c.at) / 210) } : null;
	}

	// ---- What isn't a body: arrows, lights, chips ----

	/** `kit` are the small pictures these are drawn with (see `utensilios`). */
	drawRest(m: Malha, kit: Utensilios) {
		const now = this.clock;
		const small = (p: Pintura, x: number, y: number, w: number, h: number, rot: number, alpha: number, foot: Pe, tint: [number, number, number] = [1, 1, 1]) => {
			const b: Dobra = { ...RETO, rot, alpha, tint };
			m.draw(p, x - w / 2, y - h / 2, w, h, b, 0, undefined, foot);
		};
		// An arrow stays in for a moment.
		this.flying = this.flying.filter((f) => now < f.at + f.ms + (f.tipo === 'flecha' ? 240 : 0));
		for (const f of this.flying) {
			const [a, b] = [this.places.get(f.from), this.places.get(f.to)];
			if (now < f.at || !a || !b) continue;
			const k = Math.min(1, (now - f.at) / f.ms);
			// From the bow's middle, or from the hand.
			const [x0, y0] = [a.x + a.dir * a.h * (f.tipo === 'flecha' ? 0.4 : 0.36), a.y - a.h * (f.tipo === 'flecha' ? 0.78 : 0.74)];
			const [x1, y1] = [b.x + b.dir * b.w * 0.1, b.y - b.h * 0.58];
			// A stone goes over, the rest almost straight.
			const arc = f.tipo === 'pedra' || f.tipo === 'rojao' ? a.h * 0.5 : a.h * 0.04;
			const x = x0 + (x1 - x0) * k;
			const y = y0 + (y1 - y0) * k - Math.sin(Math.PI * k) * arc;
			const slope = Math.atan2(y1 - y0 - Math.cos(Math.PI * k) * Math.PI * arc, x1 - x0);
			const foot = { x, y: a.y + (b.y - a.y) * k };
			if (f.tipo === 'flecha') small(kit.flecha, x - Math.cos(slope) * a.h * 0.3, y - Math.sin(slope) * a.h * 0.3, a.h * 1.05, a.h * 0.075, slope, k < 1 ? 1 : Math.max(0, 1 - (now - f.at - f.ms) / 240), foot);
			else if (f.tipo === 'pedra') small(kit.lasca, x, y, a.h * 0.075, a.h * 0.075, now / 40, 1, foot, [0.42, 0.4, 0.42]);
			else {
				const tint = LUZ[f.tipo];
				small(kit.luz, x, y, a.h * 0.42, a.h * 0.42, 0, 0.85, foot, tint);
				small(kit.luz, x - (x1 - x0) * 0.05, y, a.h * 0.6, a.h * 0.2, slope, 0.5, foot, tint);
				small(kit.luz, x, y, a.h * 0.16, a.h * 0.16, 0, 1, foot);
			}
		}
		this.marks = this.marks.filter((c) => now < c.at + 210);
		for (const c of this.marks) {
			const p = this.places.get(c.key);
			if (!p) continue;
			const k = (now - c.at) / 210;
			const s = Math.min(p.h, p.w * 1.6) * (0.85 + k * 0.35);
			if (c.tipo === 'corte') small(kit.corte, p.x, p.y - p.h * 0.55, s, s, c.dir * -0.5, (1 - k) * 0.85, p, c.color);
			else small(kit.luz, p.x, p.y - p.h * 0.55, s * 1.3, s * 1.3, 0, (1 - k) * 0.5, p, c.color);
		}
		this.chips = this.chips.filter((c) => now < c.at + c.ms);
		for (const c of this.chips) {
			const t = (now - c.at) / 1000;
			if (t < 0) continue;
			const k = (t * 1000) / c.ms;
			const [x, y] = [c.x + c.vx * t, c.y + c.vy * t + (c.fall * t * t) / 2];
			if (c.soft) small(kit.luz, x + Math.sin(t * 5 + c.x) * 3, y, c.size * 1.6, c.size * 1.6, 0, Math.sin(Math.PI * k), c.foot, c.color);
			else small(kit.lasca, x, y, c.size, c.size * 0.5, c.rot + t * 9, 1 - k * k, c.foot, c.color);
		}
	}
}

export type Utensilios = Record<'flecha' | 'lasca' | 'luz' | 'corte', Pintura>;

/** The small pictures everything loose is drawn with, made on the spot. */
export const utensilios = (m: Malha): Utensilios => ({
	flecha: m.make(512, 32, (g) => {
		// Its tip is near the right end; behind it, the air it cuts.
		const trail = g.createLinearGradient(0, 0, 300, 0);
		trail.addColorStop(0, 'rgba(96,74,58,0)');
		trail.addColorStop(1, 'rgba(96,74,58,.6)');
		g.fillStyle = trail;
		g.fillRect(0, 13, 320, 6);
		g.fillStyle = '#5d3a22';
		g.fillRect(270, 13, 210, 6);
		g.fillStyle = '#4d5661';
		g.beginPath();
		g.moveTo(511, 16);
		g.lineTo(474, 5);
		g.lineTo(482, 16);
		g.lineTo(474, 27);
		g.fill();
		g.fillStyle = '#efe6d2';
		g.beginPath();
		g.moveTo(262, 4);
		g.lineTo(312, 4);
		g.lineTo(326, 16);
		g.lineTo(312, 28);
		g.lineTo(262, 28);
		g.lineTo(276, 16);
		g.fill();
	}),
	lasca: m.make(32, 32, (g) => {
		g.fillStyle = '#fff';
		g.beginPath();
		g.ellipse(16, 16, 14, 14, 0, 0, 7);
		g.fill();
	}),
	luz: m.make(128, 128, (g) => {
		const r = g.createRadialGradient(64, 64, 0, 64, 64, 62);
		r.addColorStop(0, 'rgba(255,255,255,1)');
		r.addColorStop(0.35, 'rgba(255,255,255,.55)');
		r.addColorStop(1, 'rgba(255,255,255,0)');
		g.fillStyle = r;
		g.fillRect(0, 0, 128, 128);
	}),
	corte: m.make(256, 256, (g) => {
		g.fillStyle = '#fff';
		g.beginPath();
		g.arc(100, 128, 118, -1.15, 1.15);
		g.arc(72, 128, 124, 0.98, -0.98, true);
		g.fill();
	})
});
