// What only a relic does: the camera closes in on whoever strikes with it, and it leaves
// something of its own in the air. Each one is told in the pixels of the stage, from the moment
// it begins to be raised until a while after it lands.
import type { Selo } from '../figuras/selos';
import type { Lugar } from './animador';

export type RGB = readonly [number, number, number];
/** Draws one of the small pictures over a place of the ground: name, x, y, width, height, turn, how clear, color, how much of it is light. */
export type Pinta = (name: Selo, x: number, y: number, w: number, h: number, rot: number, alpha: number, color?: RGB, add?: number, foot?: { x: number; y: number }) => void;

interface Hora {
	/** Milliseconds since it began, and until it lands (negative after). */
	t: number;
	lands: number;
	from: Lugar;
	to: Lugar;
	/** Where the point of the weapon is. */
	tip: { x: number; y: number };
	pinta: Pinta;
}
/** Somebody's dice: the same spark falls the same way in every frame. */
const dice = (n: number) => {
	const x = Math.sin(n * 127.1 + 311.7) * 43758.5453;
	return x - Math.floor(x);
};
const soft = (a: number, b: number, x: number) => {
	const k = Math.min(1, Math.max(0, (x - a) / (b - a)));
	return k * k * (3 - 2 * k);
};
const FOGO: RGB[] = [[1, 0.62, 0.2], [1, 0.38, 0.14], [1, 0.86, 0.5]];
const AURORA: RGB[] = [[1, 0.72, 0.62], [1, 0.86, 0.55], [0.86, 0.72, 1]];
const chest = (p: Lugar) => p.y - p.h * 0.58;

/** Sparks that gather on a point, or fly from it. */
function sparks(o: Hora, n: number, colors: RGB[], x: number, y: number, k: number, out: boolean, size: number, reach: number, name: Selo = 'luz') {
	for (let i = 0; i < n; i++) {
		const late = dice(i + 7) * 0.35;
		const q = Math.min(1, Math.max(0, (k - late) / (1 - late)));
		if (q <= 0 || q >= 1) continue;
		const a = dice(i) * Math.PI * 2;
		const r = reach * (0.4 + dice(i + 3) * 0.8) * (out ? 1 - (1 - q) ** 2 : 1 - q);
		o.pinta(name, x + Math.cos(a) * r, y + Math.sin(a) * r * 0.8 + (out ? q * q * reach * 0.35 : 0), size, size, a, out ? 1 - q : q, colors[i % colors.length], 0.8);
	}
}

export interface Reliquia {
	/** How long it is held before the blow, in milliseconds. */
	segura: number;
	som: 'fogo' | 'corda' | 'aurora' | 'sino' | 'lenha' | 'tocha' | 'manivela' | 'estrada';
	desenha: (o: Hora) => void;
}

export const RELIQUIAS: Record<string, Reliquia> = {
	// The blade catches fire, and the arc it cuts goes on burning.
	ticao_de_baltazar: {
		segura: 420,
		som: 'fogo',
		desenha(o) {
			const before = soft(0, o.t + o.lands, o.t);
			if (o.lands > 0) {
				sparks(o, 18, FOGO, o.tip.x, o.tip.y, before, false, o.from.h * 0.08, o.from.h * 0.42);
				o.pinta('luz', o.tip.x, o.tip.y, o.from.h * 0.7 * before, o.from.h * 0.7 * before, 0, 0.8 * before, FOGO[0], 1);
				return;
			}
			const k = Math.min(1, -o.lands / 620);
			const [x, y] = [o.to.x - o.from.dir * o.to.w * 0.1, chest(o.to)];
			for (let i = 0; i < 3; i++) o.pinta('corte', x, y, o.from.h * (0.95 + i * 0.2 + k * 0.25), o.from.h * (0.95 + i * 0.2 + k * 0.25), o.from.dir > 0 ? -0.5 : Math.PI + 0.5, (1 - k) * (0.9 - i * 0.25), FOGO[i], 0.85);
			sparks(o, 26, FOGO, x, y, k, true, o.from.h * 0.075, o.from.h * 0.75);
		}
	},
	// Nuno's arrow never goes alone: the others of the company go with it, in light.
	arco_de_nuno: {
		segura: 380,
		som: 'corda',
		desenha(o) {
			if (o.lands > 0) {
				const k = soft(0, o.t + o.lands, o.t);
				o.pinta('estrela', o.tip.x, chest(o.from) - o.from.h * 0.12, o.from.h * 0.5 * k, o.from.h * 0.5 * k, o.t / 500, k, [0.75, 0.9, 1], 1);
				o.pinta('luz', o.tip.x, chest(o.from) - o.from.h * 0.12, o.from.h * 0.8 * k, o.from.h * 0.8 * k, 0, 0.5 * k, [0.5, 0.75, 1], 1);
			}
			const fly = 1 - Math.min(1, Math.max(0, o.lands / 170));
			if (fly <= 0) return;
			const fade = 1 - Math.min(1, Math.max(0, -o.lands / 420));
			for (let i = 0; i < 4; i++) {
				const side = (i - 1.5) * o.from.h * 0.2 * (1 - fly);
				const [x0, y0, x1, y1] = [o.from.x + o.from.dir * o.from.h * 0.4, o.from.y - o.from.h * 0.75, o.to.x, chest(o.to)];
				const [x, y] = [x0 + (x1 - x0) * fly, y0 + (y1 - y0) * fly + side * 1.6 - o.from.h * 0.1 * Math.sin(Math.PI * fly)];
				o.pinta('flecha', x, y, o.from.h * 1.1, o.from.h * 0.08, Math.atan2(y1 - y0, x1 - x0), fade * 0.7, [0.72, 0.9, 1], 0.9);
			}
			if (o.lands <= 0) sparks(o, 16, [[0.75, 0.92, 1], [1, 1, 1]], o.to.x, chest(o.to), Math.min(1, -o.lands / 520), true, o.from.h * 0.06, o.from.h * 0.6, 'estrela');
		}
	},
	// A shaft of the first light, straight down.
	cajado_de_hilda: {
		segura: 460,
		som: 'aurora',
		desenha(o) {
			const come = soft(260, -40, o.lands);
			const go = Math.min(1, Math.max(0, -o.lands / 760));
			if (o.lands > 0) {
				const k = soft(0, o.t + o.lands, o.t);
				sparks(o, 14, AURORA, o.tip.x, o.tip.y, k, false, o.from.h * 0.07, o.from.h * 0.45);
				o.pinta('luz', o.tip.x, o.tip.y, o.from.h * 0.75 * k, o.from.h * 0.75 * k, 0, 0.75 * k, AURORA[1], 1);
			}
			if (come <= 0) return;
			const tall = o.to.h * 2.6;
			const wide = Math.max(o.to.w * 0.7, o.from.h * 0.4);
			for (let i = 0; i < 3; i++) o.pinta('raio', o.to.x + (i - 1) * wide * 0.36, o.to.y - tall / 2 + o.to.h * 0.08, wide * (0.95 - i * 0.2) * (0.35 + come * 0.65), tall, 0, come * (1 - go) * 0.34, AURORA[i], 0.8);
			o.pinta('onda', o.to.x, o.to.y, wide * 2.4 * (0.3 + go), wide * 0.8 * (0.3 + go), 0, come * (1 - go), AURORA[1], 0.8);
			if (o.lands <= 0) sparks(o, 20, AURORA, o.to.x, o.to.y - o.to.h * 0.3, go, true, o.from.h * 0.06, o.to.h * 0.7);
		}
	},
	// One clear note that goes through everybody.
	sineta_de_tobias: {
		segura: 360,
		som: 'sino',
		desenha(o) {
			const gold: RGB[] = [[1, 0.88, 0.55], [1, 0.97, 0.85], [0.86, 0.93, 1]];
			for (let i = 0; i < 4; i++) {
				const k = (o.t - 160 - i * 130) / 900;
				if (k <= 0 || k >= 1) continue;
				const r = o.from.h * (0.3 + k * 3.2);
				o.pinta('onda', o.from.x + o.from.dir * o.from.h * 0.3, o.from.y - o.from.h * 0.62, r, r, 0, (1 - k) * 0.75, gold[i % 3], 0.85);
			}
			if (o.lands <= 0) sparks(o, 18, gold, o.to.x, chest(o.to), Math.min(1, -o.lands / 600), true, o.from.h * 0.075, o.from.h * 0.7, 'estrela');
		}
	},
	// It splits ice as if it were firewood.
	machado_de_alda: {
		segura: 380,
		som: 'lenha',
		desenha(o) {
			const ice: RGB[] = [[0.8, 0.93, 1], [0.55, 0.8, 0.96], [1, 1, 1]];
			if (o.lands > 0) {
				const k = soft(0, o.t + o.lands, o.t);
				o.pinta('luz', o.tip.x, o.tip.y, o.from.h * 0.45 * k, o.from.h * 0.45 * k, 0, 0.7 * k, [1, 0.6, 0.25], 1);
				return;
			}
			const k = Math.min(1, -o.lands / 700);
			// What it hits opens in two, from top to bottom.
			const open = 1 - (1 - k) ** 3;
			for (const s of [-1, 1]) o.pinta('raio', o.to.x + s * open * o.to.h * 0.14, o.to.y - o.to.h * 0.55, o.to.h * 0.1, o.to.h * 1.25, s * open * 0.16, (1 - k) * 0.9, ice[0], 0.8);
			for (let i = 0; i < 24; i++) {
				const [a, v] = [-0.3 - dice(i) * 2.5, o.to.h * (0.5 + dice(i + 5) * 0.9)];
				const [x, y] = [o.to.x + Math.cos(a) * v * open, chest(o.to) + Math.sin(a) * v * open + k * k * o.to.h * 1.1];
				const z = o.from.h * (0.05 + dice(i + 9) * 0.07);
				o.pinta('lasca', x, y, z, z * 0.7, a + k * 9, 1 - k * k, ice[i % 3], 0.25);
			}
		}
	},
	// A road opens in the ground from whoever strikes, and stones jump where it ends.
	marreta_do_marreta_preta: {
		segura: 460,
		som: 'estrada',
		desenha(o) {
			const gold: RGB[] = [[1, 0.8, 0.36], [1, 0.62, 0.16], [1, 0.93, 0.7]];
			const rock: RGB[] = [[0.42, 0.38, 0.36], [0.58, 0.53, 0.48], [0.3, 0.28, 0.3]];
			if (o.lands > 0) {
				const k = soft(0, o.t + o.lands, o.t);
				o.pinta('luz', o.tip.x, o.tip.y, o.from.h * 0.8 * k, o.from.h * 0.8 * k, 0, 0.75 * k, gold[1], 1);
				sparks(o, 16, gold, o.tip.x, o.tip.y, k, false, o.from.h * 0.06, o.from.h * 0.5);
				return;
			}
			const k = Math.min(1, -o.lands / 820);
			const fade = 1 - k * k;
			// The crack: short lit stretches of ground, one after the other, past the target.
			const long = (o.to.x - o.from.x) * 1.35;
			for (let i = 0; i < 9; i++) {
				const at = i / 8;
				const lit = soft(at * 0.22, at * 0.22 + 0.06, k);
				if (lit <= 0) continue;
				const x = o.from.x + o.from.dir * o.from.w * 0.4 + long * at * 0.9;
				const y = o.from.y + (o.to.y - o.from.y) * at + (i % 2 ? 1 : -1) * o.from.h * 0.022;
				o.pinta('luz', x, y, o.from.h * 0.42, o.from.h * 0.1, (i % 2 ? -1 : 1) * 0.3, lit * fade, gold[i % 2], 1, { x, y });
			}
			o.pinta('onda', o.to.x, o.to.y, o.to.w * (0.7 + k * 2.2), o.to.w * (0.7 + k * 2.2) * 0.3, 0, fade * 0.9, gold[2], 0.7, { x: o.to.x, y: o.to.y });
			for (let i = 0; i < 26; i++) {
				const out = 1 - (1 - k) ** 2;
				const [dx, up] = [(dice(i) - 0.5) * o.from.h * 1.9, o.from.h * (0.45 + dice(i + 5) * 0.8)];
				const z = o.from.h * (0.04 + dice(i + 9) * 0.075);
				o.pinta('lasca', o.to.x + dx * out, o.to.y - up * Math.sin(Math.PI * Math.min(1, k * 1.15)) - z * 0.3, z, z * 0.8, dice(i + 2) * 6 + k * 8, 1 - k ** 3, rock[i % 3], 0);
			}
		}
	},
	// The torches of everyone who climbed, one after the other, up to the target.
	lanca_da_promessa: {
		segura: 440,
		som: 'tocha',
		desenha(o) {
			const all = 7;
			const spread = o.t / Math.max(1, o.t + Math.max(0, o.lands));
			const out = Math.min(1, Math.max(0, (-o.lands - 260) / 520));
			for (let i = 0; i < all; i++) {
				const at = i / (all - 1);
				const lit = o.lands > 0 ? soft(at * 0.8, at * 0.8 + 0.18, spread) : 1;
				if (lit <= 0) continue;
				const x = o.from.x + (o.to.x - o.from.x) * at;
				const ground = o.from.y + (o.to.y - o.from.y) * at + o.from.h * 0.03;
				const y = ground - o.from.h * (0.18 + 0.03 * Math.sin(o.t / 90 + i * 2));
				const beat = 0.85 + 0.15 * Math.sin(o.t / 55 + i * 1.7);
				const foot = { x, y: ground };
				o.pinta('luz', x, y, o.from.h * 0.42 * beat, o.from.h * 0.5 * beat, 0, 0.7 * lit * (1 - out), FOGO[1], 1, foot);
				o.pinta('luz', x, y, o.from.h * 0.15, o.from.h * 0.24 * beat, 0, lit * (1 - out), FOGO[2], 1, foot);
			}
			if (o.lands <= 0) sparks(o, 20, FOGO, o.to.x, chest(o.to), Math.min(1, -o.lands / 600), true, o.from.h * 0.07, o.from.h * 0.7);
		}
	},
	// An amber bolt: the line it draws stays in the air for a moment.
	besta_da_vigia: {
		segura: 420,
		som: 'manivela',
		desenha(o) {
			const amber: RGB[] = [[1, 0.7, 0.2], [1, 0.88, 0.5], [1, 0.5, 0.15]];
			const [x0, y0, x1, y1] = [o.from.x + o.from.dir * o.from.h * 0.45, o.from.y - o.from.h * 0.78, o.to.x, chest(o.to)];
			if (o.lands > 0) {
				const k = soft(0, o.t + o.lands, o.t);
				o.pinta('onda', x0, y0, o.from.h * (0.9 - 0.6 * k), o.from.h * (0.9 - 0.6 * k), 0, k * 0.8, amber[0], 0.9);
				o.pinta('estrela', x0, y0, o.from.h * 0.3 * k, o.from.h * 0.3 * k, o.t / 300, k, amber[1], 1);
				return;
			}
			const k = Math.min(1, -o.lands / 520);
			const long = Math.hypot(x1 - x0, y1 - y0);
			const turn = Math.atan2(y1 - y0, x1 - x0);
			o.pinta('luz', (x0 + x1) / 2, (y0 + y1) / 2, long * 1.15, o.from.h * 0.2 * (1 - k * 0.7), turn, (1 - k) * 0.95, amber[0], 1);
			o.pinta('luz', (x0 + x1) / 2, (y0 + y1) / 2, long * 1.05, o.from.h * 0.06, turn, 1 - k, amber[1], 1);
			o.pinta('onda', x1, y1, o.from.h * (0.3 + k * 1.1), o.from.h * (0.3 + k * 1.1), 0, 1 - k, amber[1], 0.9);
			sparks(o, 20, amber, x1, y1, k, true, o.from.h * 0.07, o.from.h * 0.7);
		}
	}
};

/** The shield with the rising sun, when it takes a blow. `k` goes from 0 to 1. */
export function solNasce(p: Lugar, k: number, pinta: Pinta) {
	const [x, y, r] = [p.x + p.dir * p.w * 0.35, p.y - p.h * 0.5, p.h * (0.5 + k * 0.75)];
	pinta('sol', x, y, r, r, k * 0.5, (1 - k) * 0.9, [1, 0.8, 0.5], 0.85);
	pinta('luz', x, y, r * 1.2, r * 1.2, 0, (1 - k) * 0.7, [1, 0.6, 0.55], 1);
}
