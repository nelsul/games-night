<script lang="ts">
	// The ground of a fight, with everybody on it: the company on the left, the creatures on the
	// right. Names, life and intentions are on the cards above and below; touching a figure does
	// the same as touching its card.
	//
	// The painted figures are drawn on a canvas that bends them (../animacao): they breathe, strike
	// and take blows. Where each one stands is still the page's: the canvas reads it from the
	// buttons, which are there to be touched. Without the canvas (light graphics, less motion asked
	// for, no WebGL2), or until a picture arrives, the still pictures show in the same places.
	//
	// In 3D (../graficos.svelte.ts) the canvas is the whole field's (`telao`) and draws the ground
	// and the scene behind too (../animacao/cena3d.ts). What is touched and what floats over the
	// heads follows the figures as the camera moves.
	import { untrack } from 'svelte';
	import type { Attachment } from 'svelte/attachments';
	import { utensilios, type Lugar, type Tranco } from '../animacao/animador';
	import { corpo } from '../animacao/corpos';
	import { Cena3D, PARADA, type Camera, type Lugares, type Luz } from '../animacao/cena3d';
	import { Malha, RETO, type Dobra, type Pintura, type Recorte } from '../animacao/malha';
	import Figura from '../art/Figura.svelte';
	import { pintada } from '../art/pintadas';
	import { folha, quadro, quadroDe, type Familia, type Quadro } from '../art/poses';
	import { graficos, luta, vigia } from '../graficos.svelte';
	import { foeKey, gestureOf, heroKey, useJogo } from '../jogo.svelte';
	import type { Foe, Hero } from '../types';
	import { hovers, mirrored, sizeOf, spot, type Spot } from './palco';

	let {
		heroes,
		foes,
		shown,
		acting,
		near = false,
		aimed,
		threat = [],
		out,
		behind,
		telao,
		place: where,
		onlost,
		onhero,
		onfoe
	}: {
		heroes: Hero[];
		foes: Foe[];
		shown: Foe[];
		acting: string;
		/** The picture behind has little ground (the tower's wall starts low): nobody stands far back. */
		near?: boolean;
		/** Whoever the choice is for, by their keys. */
		aimed: string[];
		/** Heroes about to be hit. */
		threat?: string[];
		out: (e: Foe) => boolean;
		/** The scene behind, which moves with the stage when a blow lands. */
		behind?: HTMLElement;
		/** The canvas of the whole field, when the fight is in 3D. */
		telao?: HTMLCanvasElement;
		/** The scene in 3D: its picture, where its ground ends, and how late in the day it is (0 to 1). */
		place?: { src: string; end: number; region: number; winter: boolean; late: number };
		/** The canvas of the field can't go on: the flat one takes over, for a while or for good. */
		onlost?: (why: 'gone' | 'none' | 'slow') => void;
		onhero: (h: Hero) => void;
		onfoe: (e: Foe) => void;
	} = $props();
	const jogo = useJogo();
	const anim = jogo.anim;

	const place = (s: Spot, size: number, ratio: number) => `--x: ${s.x}; --y: ${s.y}; --s: ${size * s.depth}; --r: ${ratio}; z-index: ${Math.round(40 - s.y)}`;
	/** The tallest one there, and how crowded the fuller side is: both make everybody a bit smaller. */
	const top = $derived(Math.max(1, ...foes.map((e) => sizeOf(e.def))));
	const crowd = $derived(Math.max(heroes.length, foes.length) > 2 ? 39 : 43);
	const ratioOf = (key: string, drawn: number) => {
		const p = pintada(key);
		return p ? p.w / p.h : drawn;
	};

	interface Alguem {
		side: 'heroi' | 'inimigo';
		id: string;
		key: string;
		/** Their picture's key. */
		art: string;
		style: string;
		pick: () => void;
		now: boolean;
		aimed: boolean;
		threat: boolean;
		down: boolean;
		/** Down, and painted so. */
		fallen: boolean;
		gone: boolean;
		up: boolean;
		hover: boolean;
		out: boolean;
		/** The pose they are in while nothing happens to them. */
		rest: Quadro;
		/** Holding a weapon of another kind than the one they were painted with. */
		other?: Familia;
	}
	/** Behind the shield since their last turn, or at full stretch while someone decides about a Brasa. */
	const restOf = (h: Hero): Quadro => (h.roll?.kind === 'habilidade' && (jogo.own(h) || !!folha(`heroi/${h.id}/outras`)) ? 'mira' : jogo.v.fight?.guard.includes(h.id) ? 'defende' : 'pronto');
	const familyOf = (h: Hero): Familia | undefined => (jogo.own(h) ? undefined : ((g) => (g === '' ? 'perto' : g === 'luz' ? 'luz' : 'arco'))(gestureOf(h.weapon)));
	const all = $derived([
		...heroes.map((h, i): Alguem => {
			const down = h.hp <= 0 && !jogo.falling.includes(h.id);
			const fallen = down && !!pintada(`heroi/${h.id}/caido`);
			const art = fallen ? `heroi/${h.id}/caido` : `heroi/${h.id}`;
			const style = place(spot('heroi', i, heroes.length, foes.length), 1, ratioOf(art, 160 / 240));
			return { side: 'heroi', id: h.id, key: heroKey(h.id), art, style, pick: () => onhero(h), now: acting === h.id, aimed: aimed.includes(heroKey(h.id)), threat: threat.includes(h.id), down, fallen, gone: jogo.ran.includes(h.id), up: false, hover: false, out: false, rest: restOf(h), other: familyOf(h) };
		}),
		...foes.flatMap((e, i): Alguem[] => {
			if (!shown.includes(e)) return [];
			const art = `inimigo/${e.def}`;
			const style = place(spot('inimigo', i, foes.length), sizeOf(e.def), ratioOf(art, 1));
			return [{ side: 'inimigo', id: e.def, key: foeKey(e.id), art, style, pick: () => onfoe(e), now: false, aimed: aimed.includes(foeKey(e.id)), threat: false, down: false, fallen: false, gone: e.hp <= 0 || !!e.fled, up: !!e.aloft, hover: hovers(e.def), out: out(e), rest: e.aloft ? 'voa' : 'pronto' }];
		})
	]);

	// ---- The canvas ----

	/** How far the canvas goes beyond the stage, above and below, for leaps and tall ones. */
	const OVER = 90;
	const UNDER = 34;
	let ground: HTMLElement;
	let malha = $state.raw<Malha | null>(null);
	/** The same, outside the page's state: while one is taken down, that still tells how it was. */
	let owner: Malha | null = null;
	/** The pictures that are ready to be drawn. The others still show as pictures. */
	let ready = $state.raw(new Map<string, Pintura>());
	/** The same, of the sheets of poses, by whose they are. */
	const sheets = new Map<string, Pintura>();
	const spots = new Map<string, HTMLElement>();
	const shadows = new Map<string, HTMLElement>();
	const keep =
		(where: Map<string, HTMLElement>, key: string): Attachment<HTMLElement> =>
		(node) => {
			where.set(key, node);
			return () => {
				if (where.get(key) === node) where.delete(key);
			};
		};
	/** The canvas has them: painted, arrived, and with a picture for how they are. */
	const drawn = (a: Alguem) => ready.has(a.art) && !(a.down && !a.fallen);

	const wants = $derived(luta() !== 'parada' && !telao);
	// The heart of the last fight comes from under the mantle: its pictures arrive before it does.
	const next = $derived(foes.some((e) => e.def === 'invernia') ? ['inimigo/coracao_da_invernia'] : []);
	const arts = $derived([...new Set([...heroes.flatMap((h) => [`heroi/${h.id}`, `heroi/${h.id}/caido`, ...(familyOf(h) ? [`heroi/${h.id}/outras`] : [])]), ...foes.map((e) => `inimigo/${e.def}`), ...next])].filter((k) => pintada(k) || folha(k)).join(' '));
	/** The phone took the canvas back: without it the still pictures show, and it is tried again twice. */
	let gl = $state(true);
	let losses = 0;

	const canvas: Attachment<HTMLCanvasElement> = (node) => {
		try {
			return start(node, new Malha(node));
		} catch {
			// The still pictures stay.
		}
	};
	$effect(() => {
		if (!telao) return;
		const node = telao;
		return untrack(() => {
			try {
				return start(node, new Cena3D(node, luta() === 'volume'));
			} catch {
				onlost?.('none');
			}
		});
	});

	function start(node: HTMLCanvasElement, m: Malha) {
		const c3 = m instanceof Cena3D ? m : null;
		const kit = utensilios(m);
		let last = 0;
		let frame = 0;
		const watch = vigia(() => graficos.luta === 'auto' && onlost?.('slow'));
		const stop = () => {
			cancelAnimationFrame(frame);
			from = null;
			asked = 0;
			// The other canvas may already be drawing, when one takes the other's place.
			if (owner !== m) return;
			owner = null;
			anim.on = false;
			anim.clear();
			malha = null;
			ready = new Map();
			sheets.clear();
			for (const a of [...spots.values(), ...heads.values()]) for (const what of ['translate', 'scale']) a.style.removeProperty(what);
			cam = PARADA;
			for (const s of shadows.values()) for (const what of ['translate', 'scale', 'opacity']) s.style.removeProperty(what);
		};
		const loop = (now: number) => {
			frame = requestAnimationFrame(loop);
			// Breathing is fine at half the frames, and the phone stays cool.
			if (!anim.busy && !moving && now - last < 30) return;
			const step = last ? now - last : 0;
			// At rest a frame comes each 33 ms, and in a blow each 16: longer than 40 is a slow device.
			if (c3 && step) watch(step);
			anim.tick(Math.min(step, 50));
			last = now;
			paint(m, kit, now / 1000, c3, Math.min(step, 50) / 1000);
		};
		// The phone took the canvas back (it slept, or ran short of memory).
		const lost = (e: Event) => {
			e.preventDefault();
			stop();
			if (c3) return onlost?.('gone');
			gl = false;
			if (++losses < 3) setTimeout(() => (gl = true), 1200 * losses);
		};
		node.addEventListener('webglcontextlost', lost);
		malha = owner = m;
		// Another canvas' pictures are of no use here.
		ready = new Map();
		sheets.clear();
		pieces = {};
		anim.on = true;
		frame = requestAnimationFrame(loop);
		return () => {
			node.removeEventListener('webglcontextlost', lost);
			stop();
			m.free();
		};
	}

	$effect(() => {
		const m = malha;
		if (!m) return;
		for (const k of arts.split(' ').filter(Boolean)) {
			if (untrack(() => ready.has(k))) continue;
			const still = pintada(k);
			if (still)
				m.load(still.src).then(
					(p) => {
						if (malha === m) ready = new Map(ready).set(k, p);
					},
					() => {}
				);
			const f = folha(k);
			if (f)
				m.load(f.src).then(
					(p) => {
						if (malha === m) sheets.set(k, p);
					},
					() => {}
				);
		}
	});
	// What the frames read, without the canvas starting over when it changes.
	let scene: HTMLElement | undefined;
	$effect(() => {
		scene = behind;
	});

	/** From their feet to the end of their painted blow. */
	function ahead(a: Alguem, tall: number): number {
		const key = a.other ? `${a.art}/outras` : a.art;
		const f = folha(key);
		const q = f && (a.other ? quadroDe(f, a.other, 'golpe') : f.poses.golpe);
		if (!f || !q || !sheets.has(key)) return 0;
		return ((a.side === 'heroi' ? q[2] - q[4] : q[4]) * tall) / f.tall;
	}

	// ---- The scene in 3D ----

	/** Small paintings of its own: the place, a tuft of grass, a fire. */
	let pieces = $state.raw<Record<string, Pintura>>({});
	const grass = $derived(where && where.region !== 3 ? pintada(`mapa/terreno/campo${where.winter ? '_inverno' : ''}`)?.src : undefined);
	$effect(() => {
		const m = malha;
		if (!(m instanceof Cena3D) || !where) return;
		for (const src of [where.src, grass, pintada('mapa/fogueira')?.src]) {
			if (!src || untrack(() => pieces[src])) continue;
			(src === where.src ? m.loadPlace(src, Math.max(telao?.clientWidth ?? 0, telao?.clientHeight ?? 0)) : m.load(src)).then(
				(p) => {
					if (malha === m) pieces = { ...pieces, [src]: p };
				},
				() => {}
			);
		}
		return () => {
			if (malha !== m) pieces = {};
		};
	});
	/** Where grass stands, in parts of the stage, and how large: at the back and on the corners. */
	const TUFTS = [[0.03, 0.62, 0.15], [0.3, 0.57, 0.12], [0.52, 0.6, 0.13], [0.72, 0.565, 0.11], [0.97, 0.63, 0.16], [0.44, 0.86, 0.17], [-0.03, 1.1, 0.3], [0.5, 1.16, 0.26], [1.04, 1.08, 0.3]];
	const heads = new Map<string, HTMLElement>();
	/** The camera now, where a finger asks it to be, and whether it is on its way. */
	let cam: Camera = PARADA;
	let asked = 0;
	let moving = false;
	let jab: { at: number; k: Tranco } | null = null;

	/** Follows the blows: a little behind whoever winds up, closer, and a jolt when it lands. */
	function camera(t: number, dt: number, W: number, H: number): Camera {
		const side = !graficos.camera ? 0 : all.some((a) => a.side === 'heroi' && anim.doing(a.key, 'empunha', 'tensiona', 'solta', 'tiro', 'golpe', 'desfere', 'arremessa')) ? -1 : all.some((a) => a.side === 'inimigo' && anim.doing(a.key, 'prepara', 'bote', 'espalha')) ? 1 : 0;
		const low = H <= 190;
		const idle = graficos.camera ? Math.sin(t * 0.42) * 1.5 : 0;
		const to: Camera = { az: asked + (asked ? 0 : side * 7 + idle), el: side && !asked ? -1 : 0, near: side && !low ? 0.09 : 0, x: side * W * 0.02, y: 0 };
		const k = 1 - Math.exp(-dt * (asked ? 12 : 4.2));
		const next = { ...cam };
		for (const n of ['az', 'el', 'near', 'x', 'y'] as const) next[n] += (to[n] - cam[n]) * k;
		moving = !!asked || Math.abs(to.az - next.az) > 0.25 || Math.abs(to.near - next.near) > 0.004;
		cam = next;
		const hit = anim.jolted();
		if (hit) jab = { at: t, k: hit };
		if (!jab || !graficos.camera) return cam;
		const s = (t - jab.at) / 0.5;
		if (s >= 1) {
			jab = null;
			return cam;
		}
		moving = true;
		const fade = (1 - s) ** 2;
		return { ...cam, near: cam.near + jab.k.zoom * fade * 0.8, x: cam.x + Math.sin(s * 34) * jab.k.shake * fade, y: cam.y + Math.cos(s * 27) * jab.k.shake * 0.6 * fade };
	}

	// A finger (or the mouse) on the empty ground turns the camera; letting go brings it back.
	let from: { x: number; id: number } | null = null;
	function peek(e: PointerEvent) {
		if (!telao) return;
		if (e.type === 'pointerdown' && e.isPrimary) from = { x: e.clientX, id: e.pointerId };
		else if (e.type === 'pointermove' && from && !e.buttons) from = null, (asked = 0);
		else if (e.type === 'pointermove') {
			if (from?.id !== e.pointerId) return;
			const d = e.clientX - from.x;
			if (!asked && Math.abs(d) < 8) return;
			if (!asked) ground.setPointerCapture(e.pointerId);
			asked = Math.max(-14, Math.min(14, -d * 0.12)) || 0.01;
		} else if (e.type !== 'pointermove') {
			// Turning the camera isn't a tap: it neither chooses anybody nor hurries a blow.
			if (asked) {
				const swallow = (c: Event) => (c.stopPropagation(), c.preventDefault());
				addEventListener('click', swallow, true);
				setTimeout(() => removeEventListener('click', swallow, true), 60);
			}
			from = null;
			asked = 0;
		}
	}

	const wave = (t: number, pace: number, phase = 0) => Math.sin((t * 2 * Math.PI) / pace + phase);

	/** One frame. `t` in seconds. */
	function paint(m: Malha, kit: ReturnType<typeof utensilios>, t: number, c3: Cena3D | null, dt: number) {
		const [W, H] = [ground.clientWidth, ground.clientHeight];
		// Where the stage is in the canvas.
		let [ox, oy] = [0, OVER];
		if (c3 && telao) {
			const [a, b] = [telao.getBoundingClientRect(), ground.getBoundingClientRect()];
			[ox, oy] = [b.left - a.left, b.top - a.top];
			m.begin(a.width, a.height);
		} else m.begin(W, H + OVER + UNDER);
		/** What the scene in 3D draws under everybody. */
		const under: (() => void)[] = [];
		const line: { z: number; draw: () => void }[] = [];
		const here = new Set<string>();
		for (const a of all) {
			const el = spots.get(a.key);
			const pic = ready.get(a.art);
			if (!el || !pic || !drawn(a)) continue;
			here.add(a.key);
			const [x, y, w, h] = [el.offsetLeft + ox, el.offsetTop + oy, el.offsetWidth, el.offsetHeight];
			const flip = mirrored(a.art);
			const tall = (pic.base - pic.top) * h;
			const dir = a.side === 'heroi' ? 1 : -1;
			anim.places.set(a.key, { x: x + (flip ? 1 - pic.mid : pic.mid) * w, y: y + pic.base * h, w: Math.min(w, tall * 1.5), h: tall, dir, reach: ahead(a, tall), colors: pic.colors });
			const p = anim.pose(a.key);
			// Beaten or gone: until the move that shows it has ended.
			const alpha = a.gone && !anim.doing(a.key, 'dano', 'perfeito', 'some', 'foge') ? 0 : p.alpha;
			const shadow = shadows.get(a.key);
			if (shadow && !c3) {
				shadow.style.translate = `${p.dx}px ${p.dy}px`;
				shadow.style.scale = `${Math.max(0.5, 1 - p.up / (h * 0.5))}`;
				shadow.style.opacity = `${alpha}`;
			}
			if (alpha <= 0) continue;

			// Off the ground on purpose: the shadow stays where it was.
			const beaten = p.quadro === 'cai';
			const lift = beaten ? 0 : a.up ? h * (H <= 190 ? 0.2 : 0.34) : a.hover ? h * 0.09 : 0;
			const bob = lift ? (1 - Math.cos((t * 2 * Math.PI) / 3.2)) * h * 0.02 : 0;
			const c = corpo(a.side, a.id);
			// Nobody breathes in time with somebody else, and the fallen only breathe.
			const phase = (x * 0.037 + a.key.length * 1.3) % 6.28;
			const awake = a.down || beaten ? 0 : 1;
			const breath = wave(t, c.pace, phase);
			const slow = wave(t, c.pace * 2.3, phase) * awake;
			const beat = c.beat ? Math.max(0, wave(t, c.pace)) ** 6 * 0.045 : 0;
			const sy = p.sy * (1 + breath * 0.012 * (c.soft ?? 0) * awake + beat);
			// Painted in many poses: the one for this moment, at the size of the standing figure.
			let f = folha(a.art);
			let sheet = sheets.get(a.art);
			// One that flies comes down only to strike: whatever else happens to it, it happens up there.
			const want = p.quadro && p.quadro !== 'pronto' && !(a.up && p.quadro === 'arma') ? p.quadro : a.rest;
			let q = f && sheet ? quadro(f, want) : undefined;
			const [other, held] = a.other ? [folha(`${a.art}/outras`), sheets.get(`${a.art}/outras`)] : [];
			const mine = other && held && !a.down ? quadroDe(other, a.other!, want) : undefined;
			if (mine) [f, sheet, q] = [other, held, mine];
			let [bx, by, bw, bh, turned] = [x, y, w, h, flip];
			let piece: Recorte | undefined;
			if (f && q) {
				const [px, py, pw, ph, ax, above] = q;
				const k = tall / f.tall;
				const at = anim.places.get(a.key)!;
				[bx, by, bw, bh, turned] = [at.x - ax * k, at.y - (ph + above) * k, pw * k, ph * k, false];
				const base = (ph + above) / ph;
				piece = { uv: [px / f.w, py / f.h, pw / f.w, ph / f.h], base, top: base - f.tall / ph, mid: ax / pw };
			}
			const at = anim.places.get(a.key)!;
			const foot = { x: at.x + p.dx, y: at.y + p.dy };
			const [px, py] = [bx + p.dx + Math.sin(t * 95) * p.shake * 1.6, by + p.dy - p.up - lift - bob];
			const bent: Dobra = {
							...RETO,
							dir,
							flip: turned,
							sx: beat ? 1 + beat : 2 - sy,
							sy,
							lean: p.lean + slow * 0.007 * (c.sway ?? 0) * (p.away ? 0.3 : 1),
							breath: breath * (c.breath ?? 0) * (a.down ? 0.6 : 1),
							wind: (c.wind ?? 0.4) * p.wind * awake,
							tail: (c.tail ?? 0) * awake,
							nod: slow * (c.nod ?? 0),
							wings: (c.wings ?? 0) * awake,
							flame: c.flame ?? 0,
							ghost: c.ghost ?? 0,
							flash: p.flash,
							alpha: alpha * (a.out ? 0.8 : 1),
							gray: a.down || a.out ? 0.45 : 0
						};
			const what = piece ? sheet! : pic;
			if (c3) {
				const wide = Math.min(at.w, tall * 0.8);
				under.push(() => {
					const ring = a.now || a.aimed ? 1 : a.threat ? 2 : 0;
					if (ring && alpha > 0.5) c3.mark(at, Math.min(wide * 0.62, wide * 0.4 + 26), a.threat ? [0.54, 0.24, 0.21] : a.side === 'heroi' && a.aimed ? [0.21, 0.39, 0.3] : [0.66, 0.31, 0.12], 0.95, ring);
					c3.shadow(what, px, py, bw, bh, bent, t, piece, foot, 0.8 + late * 0.7, hearth(c3, ox, oy, W, H));
					c3.mark(foot, wide * 0.46 * Math.max(0.55, 1 - (p.up + lift) / (h * 0.7)), [0.17, 0.13, 0.2], 0.34 * alpha);
				});
			}
			line.push({ z: Number(el.style.zIndex) + (p.away ? 60 : 0), draw: () => m.draw(what, px, py, bw, bh, bent, t, piece, foot) });
		}
		for (const k of anim.places.keys()) if (!here.has(k)) anim.places.delete(k);
		if (c3) stageIn3D(c3, under, [ox, oy, W, H], t, dt);
		for (const l of line.sort((a, b) => a.z - b.z)) l.draw();
		anim.drawRest(m, kit);
		if (c3) return follow(c3, ox, W);

		const jolt = anim.jolted();
		if (jolt) shake(jolt);
	}

	/** How late it is: the light goes gold, then blue, and somebody has lit a fire. */
	const late = $derived(where?.late ?? 0);
	const HOURS: [number, [number, number, number]][] = [[0, [1, 1, 1]], [0.55, [1.02, 0.97, 0.88]], [0.8, [0.98, 0.82, 0.72]], [1, [0.6, 0.64, 0.86]]];
	const hour = $derived.by((): [number, number, number] => {
		const i = Math.max(1, HOURS.findIndex(([at]) => late <= at));
		const [[a, from], [b, to]] = [HOURS[i - 1], HOURS[i]];
		const k = (late - a) / (b - a);
		return [0, 1, 2].map((n) => from[n] + (to[n] - from[n]) * k) as [number, number, number];
	});

	/** Where the fire is, at night: on the ground, however little of it a low stage shows. */
	const hearth = (c3: Cena3D, left: number, top: number, width: number, height: number) => (late > 0.9 ? { x: left + width * 0.5, y: Math.max(top + height * 0.72, c3.end + 9) } : null);

	function stageIn3D(c3: Cena3D, under: (() => void)[], [left, top, width, height]: number[], t: number, dt: number) {
		const s: Lugares = { left, top, width, height, end: where?.end ?? 0.6, back: Math.min(...[...anim.places.values()].map((p) => p.y), top + height * 0.9) };
		const fire = hearth(c3, left, top, width, height);
		const flicker = 1 + 0.07 * Math.sin(t * 12.7) + 0.05 * Math.sin(t * 7.3);
		const lamps: (Luz | null)[] = [fire && { x: fire.x, y: fire.y - height * 0.12, foot: fire, color: [1, 0.56, 0.24], k: 0.95 * flicker }, anim.glow()];
		const c = { ...camera(t, dt, width, height) };
		c3.look(s, c, hour, lamps);
		// Everybody stays in the picture, as much as they were with the camera at rest: it steps
		// back if they don't fit, then goes to the side.
		const all = [...anim.places.values()];
		const sides = (at: (p: Lugar) => { x: number; k: number }) => all.reduce(([a, b], p) => ((q) => [Math.min(a, q.x - (p.w / 2) * q.k), Math.max(b, q.x + (p.w / 2) * q.k)])(at(p)), [Infinity, -Infinity]);
		const [a0, b0] = sides((p) => ({ x: p.x, k: 1 }));
		const [from, to] = [Math.min(left + 4, a0), Math.max(left + width - 4, b0)];
		for (let i = 0; all.length && i < 2; i++) {
			const [a, b] = sides((p) => c3.seen(p));
			if (b - a > to - from) c.near -= 1 - (to - from) / (b - a);
			else if (a < from) c.x -= from - a;
			else if (b > to) c.x += b - to;
			else break;
			c3.look(s, c, hour, lamps);
		}
		// Turned, the ground on one side comes down: nobody's feet go under the cards.
		const sunk = Math.max(0, ...all.map((p) => c3.seen(p).y - Math.max(p.y, top + height - 6)));
		if (sunk > 0.5) c3.look(s, { ...c, y: c.y + sunk }, hour, lamps);
		const place = where && pieces[where.src];
		if (place) c3.scenery(place);
		const tuft = grass && pieces[grass];
		const green: [number, number, number] = where?.region === 2 && !where.winter ? [0.78, 0.92, 0.62] : [1, 1, 1];
		const tufts = (front: boolean) => {
			if (tuft && height > 190) for (const [x, y, k] of TUFTS) if (y > 1 === front) c3.stand(tuft, { x: left + x * width, y: Math.max(top + y * height, c3.end + 6 + k * 20) }, k * Math.min(width, height), green, 0.6, t);
		};
		tufts(false);
		for (const u of under) u();
		const burn = pieces[pintada('mapa/fogueira')?.src ?? ''];
		if (fire && burn) c3.stand(burn, fire, Math.min(width, height) * 0.2, [1 / hour[0], 1 / hour[1], 1 / hour[2]]);
		tufts(true);
	}

	/** What is touched, and what floats over the heads, goes where the camera shows each one. */
	function follow(c3: Cena3D, ox: number, W: number) {
		for (const [key, p] of anim.places) {
			const s = c3.seen(p);
			const [dx, dy] = [Math.round((s.x - p.x) * 2) / 2, Math.round((s.y - p.y) * 2) / 2];
			const [spot, head] = [spots.get(key), heads.get(key)];
			if (spot) {
				spot.style.translate = `${dx}px ${dy}px`;
				spot.style.scale = s.k.toFixed(2);
			}
			// What is written stays in the stage (its CSS keeps it 46 px from the edges at rest).
			const inside = (x: number) => Math.max(46, Math.min(W - 46, x));
			if (head) head.style.translate = `${inside(s.x - ox) - inside(p.x - ox)}px ${dy - p.h * (s.k - 1)}px`;
		}
	}

	/** The stage and the scene behind it jump together, around whoever took the blow. The browser
	 *  runs it by itself, so it stays smooth whatever else the page is doing. */
	function shake({ zoom, shake: n, at }: Tranco) {
		const steps = [0, 1, -0.8, 0.55, -0.3, 0.12, 0].map((k, i) => ({ offset: i * 0.05, transform: `translate(${k * n}px, ${k * n * (i % 2 ? 0.6 : -0.4)}px) scale(${1 + zoom * Math.min(1, i / 2)})` }));
		steps.push({ offset: 1, transform: 'none' });
		const [x, y] = [at.x, at.y - OVER - at.h / 2];
		for (const el of [ground, scene]) {
			if (!el) continue;
			const [stage, box] = [ground.parentElement!, el.parentElement!];
			el.style.transformOrigin = el === ground ? `${x}px ${y}px` : `${x + stage.offsetLeft - box.offsetLeft}px ${y + stage.offsetTop - box.offsetTop}px`;
			for (const old of el.getAnimations()) old.cancel();
			el.animate(steps, { duration: 640, easing: 'ease-out' });
		}
	}
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="palco">
	<div class="ground" class:deep={!!telao && !!malha} onpointerdown={peek} onpointermove={peek} onpointerup={peek} onpointercancel={peek} bind:this={ground} style="--top: {top}; --crowd: {crowd}; --depth: {near ? 0.5 : 1}">
		<div class="floor">
			{#each all as a (a.key)}
				<span class="who {a.side === 'heroi' ? 'hero' : 'foe'}" class:gone={a.gone && !drawn(a)} class:down={a.down} class:fallen={a.fallen} class:painted={!!pintada(a.art)} class:up={a.up} class:hover={a.hover} class:now={a.now} class:aimed={a.aimed} class:threat={a.threat} class:drawn={drawn(a)} style={a.style}><span class="mark"></span><span class="shadow" {@attach keep(shadows, a.key)}></span></span>
			{/each}
		</div>
		{#if wants && gl}<canvas {@attach canvas} style="top: {-OVER}px; height: calc(100% + {OVER + UNDER}px)" aria-hidden="true"></canvas>{/if}
		{#each all as a (a.key)}
			<button class="who {a.side === 'heroi' ? 'hero' : 'foe'} {jogo.fx[a.key] ?? ''}" class:down={a.down} class:fallen={a.fallen} class:gone={a.gone} class:up={a.up} class:hover={a.hover} class:out={a.out} class:drawn={drawn(a)} style={a.style} tabindex="-1" aria-hidden="true" disabled={a.gone} onclick={a.pick} {@attach keep(spots, a.key)}>
				<span class="fig"><span class="face" class:turned={!!pintada(a.art) && mirrored(a.art)}><Figura tipo={a.side} id={a.id} height="100%" pose={a.down ? 'caido' : ''} /></span></span>
			</button>
		{/each}
		{#each all as a (a.key)}
			<span class="who words {a.side === 'heroi' ? 'hero' : 'foe'}" class:up={a.up} style={a.style} aria-hidden="true" {@attach keep(heads, a.key)}>
				{#each jogo.floats.filter((x) => x.key === a.key) as x (x.id)}<span class="nv-float {x.tone}" style="--row: {x.row % 3}">{x.text}</span>{/each}
			</span>
		{/each}
	</div>
</div>

<style>
	.palco {
		position: relative;
		flex: 1;
		min-height: 0;
		/* Who is in front of whom is a matter of the stage: nobody covers a roll or a sheet. */
		isolation: isolate;
		container: palco / size;
	}
	.ground {
		position: absolute;
		inset: 0;
		/* A layer of its own, so a blow moves it without painting it again. */
		will-change: transform;
	}
	.who {
		/* A grown hero's height; --k flattens the depth when there is little room for it. */
		--u: min(48cqh, var(--crowd) * 1cqw);
		--k: var(--depth);
		--h: min(var(--s) * var(--u), (99 - var(--y) * var(--k)) * 1cqh, 50cqw / var(--r));
		--w: calc(var(--h) * var(--r));
		position: absolute;
		bottom: calc(var(--y) * var(--k) * 1cqh);
		--c: clamp(var(--w) / 2, var(--x) * 1cqw, 100cqw - var(--w) / 2);
		left: var(--c);
		width: var(--w);
		height: var(--h);
		margin-left: calc(var(--w) / -2);
		padding: 0;
		border: 0;
		background: none;
		transition:
			left 0.4s,
			bottom 0.4s,
			opacity 0.4s;
	}
	/* A wide one keeps to its own side: the middle belongs to whoever leaps. */
	.foe.who {
		--c: clamp(42cqw + var(--w) / 2, var(--x) * 1cqw, 100cqw - var(--w) / 2);
	}
	/* What happens to somebody is written over their head, one line above another, inside the stage. */
	.words {
		z-index: 90 !important;
		pointer-events: none;
	}
	.words :global(.nv-float) {
		--head: calc(var(--h) * (1 + var(--air, 0)));
		top: auto;
		bottom: calc(min(var(--head) - 6px, (100 - var(--y) * var(--k)) * 1cqh - 72px) + var(--row) * 27px);
		left: calc(clamp(46px, var(--c), 100cqw - 46px) - var(--c) + var(--w) / 2);
	}
	.words.up {
		--air: 0.34;
	}
	@container palco (max-height: 190px) {
		.who {
			--u: min(86cqh, 96cqh / var(--top), 34cqw);
			--k: 0.12;
		}
	}
	/* Shadows and marks under everybody, then the canvas, then what is touched and what floats. */
	.floor {
		position: absolute;
		inset: 0;
		z-index: 0;
		pointer-events: none;
	}
	/* The scene in 3D brings its own shadows and marks, on its own ground. */
	.deep .floor .drawn {
		display: none;
	}
	.deep {
		touch-action: pan-y;
	}
	.deep > button.who {
		transform-origin: bottom;
	}
	canvas {
		position: absolute;
		left: 0;
		z-index: 1;
		width: 100%;
		pointer-events: none;
	}
	.drawn .fig {
		visibility: hidden;
	}
	/* Its going is drawn; what floats over it still shows. */
	.drawn.gone {
		opacity: 1;
	}
	.fig,
	.face {
		position: absolute;
		inset: 0;
		display: flex;
		justify-content: center;
	}
	.turned {
		transform: scaleX(-1);
	}
	/* The shadow is what puts a figure on the ground. The drawn ones bring their own. */
	.shadow,
	.mark {
		position: absolute;
		left: 50%;
		bottom: 0;
		width: min(86%, var(--h) * 0.8);
		aspect-ratio: 5 / 1;
		border-radius: 50%;
		transform: translate(-50%, 38%);
	}
	.painted .shadow {
		background: radial-gradient(closest-side, rgba(47, 42, 51, 0.5), rgba(47, 42, 51, 0.28) 55%, transparent);
	}
	.mark {
		display: none;
		width: min(104%, var(--h));
	}
	.now .mark,
	.aimed .mark {
		display: block;
		border: 2.5px solid #a8501f;
		background: rgba(242, 193, 78, 0.35);
	}
	.threat .mark {
		display: block;
		border: 2.5px dashed #8a3d35;
		background: rgba(181, 82, 74, 0.28);
	}
	.hero.aimed .mark {
		border-color: #35634d;
		background: rgba(143, 190, 160, 0.4);
	}
	/* Off the ground on purpose: the shadow stays where it was, smaller. */
	.up .fig,
	.hover .fig {
		animation: nv-hover 3.2s ease-in-out infinite;
	}
	.up {
		--lift: -34%;
	}
	.hover {
		--lift: -9%;
	}
	.up .shadow,
	.hover .shadow {
		width: 74%;
	}
	/* With nothing touching the ground, the shadow alone says where they are: darker. */
	.painted.up .shadow,
	.painted.hover .shadow {
		background: radial-gradient(closest-side, rgba(47, 42, 51, 0.72), rgba(47, 42, 51, 0.45) 60%, transparent);
	}
	@container palco (max-height: 190px) {
		.up {
			--u: min(66cqh, 34cqw);
			--lift: -20%;
		}
	}
	.out .fig {
		opacity: 0.8;
		filter: saturate(0.55);
	}
	.gone {
		opacity: 0;
		pointer-events: none;
	}
	.down .fig {
		/* Lying on the ground, until there is a picture of them fallen. */
		filter: grayscale(0.6);
		transform: translate(calc(var(--h) * -0.3), calc(var(--w) * -0.22)) rotate(84deg) scale(0.86);
		transform-origin: bottom;
		transition: transform 0.4s;
	}
	.down:not(.fallen) .shadow {
		width: calc(var(--h) * 0.9);
		transform: translate(-30%, 38%);
	}
	/* A hero painted fallen needs no turning: only the color goes. */
	.down.fallen .fig {
		filter: grayscale(0.45);
		transform: none;
	}
	.hero.golpe .fig {
		animation: strike-right 0.36s ease-in-out;
	}
	.foe.golpe .fig {
		animation: strike-left 0.36s ease-in-out;
	}
	.dano .fig,
	.perfeito .fig {
		animation: nv-shake 0.4s;
	}
	.perfeito::after {
		content: '';
		position: absolute;
		top: 50%;
		left: 50%;
		width: 90px;
		height: 90px;
		margin: -45px;
		border-radius: 50%;
		border: 3px solid var(--nv-bronze);
		animation: ring 0.5s ease-out forwards;
	}
	@keyframes nv-hover {
		0%,
		100% {
			transform: translateY(var(--lift));
		}
		50% {
			transform: translateY(calc(var(--lift) - 4%));
		}
	}
	@keyframes strike-right {
		50% {
			transform: translateX(18px);
		}
	}
	@keyframes strike-left {
		50% {
			transform: translateX(-18px);
		}
	}
	@keyframes ring {
		from {
			transform: scale(0.3);
		}
		to {
			transform: scale(1.5);
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.who,
		.who .fig,
		.perfeito::after {
			animation: none;
			transition: none;
		}
		.up .fig,
		.hover .fig {
			transform: translateY(var(--lift));
		}
	}
</style>
