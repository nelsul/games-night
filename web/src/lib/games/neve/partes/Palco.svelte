<script lang="ts">
	// The stage of a fight, from side to side of the field: the place, the company on the left and
	// the creatures on the right, in two rows each. The figures are 3D (../figuras, loaded only
	// here); what is touched, what is written over them and the creatures' labels are the page's,
	// and follow each figure as the camera moves.
	//
	// Without the 3D (no WebGL2, less motion asked for, light graphics) the same figures show as
	// still pictures, in the same places. They also show while the models are on their way.
	import { onDestroy, untrack, type Snippet } from 'svelte';
	import type { Attachment } from 'svelte/attachments';
	import type { Lugar, Tranco } from '../animacao/animador';
	import type { RGB } from '../animacao/reliquias';
	import Cena from '../art/Cena.svelte';
	import Figura from '../art/Figura.svelte';
	import Parado from '../figuras/Parado.svelte';
	import { pintada } from '../art/pintadas';
	import type { Boneco } from '../figuras/boneco';
	import type { Ator, Camera, Cena as Cena3 } from '../figuras/cena';
	import type { Clima } from '../figuras/luz';
	import { igual, manejo, modelo, vesteHeroi, vesteInimigo, type Quadro, type Vestido } from '../figuras/quem';
	import { graficos, guarda, luta, pedido, vigia } from '../graficos.svelte';
	import { foeKey, heroKey, useJogo } from '../jogo.svelte';
	import type { Foe, Hero, Row } from '../types';
	import { arruma, hovers, pinta, separa, type Quem } from './palco';

	let {
		heroes,
		foes,
		rows,
		acting,
		scene,
		late = 0,
		pad,
		aimed,
		threat = [],
		out,
		tag,
		onhero,
		onfoe
	}: {
		heroes: Hero[];
		foes: Foe[];
		rows: Record<string, Row>;
		acting: string;
		/** The place: cenas/combate-<scene>. */
		scene: string;
		/** How late in the day it is, 0 to 1. */
		late?: number;
		/** What floats over the field takes this much of each side: everybody stays in the rest. */
		pad: { top: number; right: number; bottom: number; left: number };
		/** Whoever the choice is for, by their keys. */
		aimed: string[];
		/** Heroes about to be hit. */
		threat?: string[];
		/** Out of reach of what is being chosen. */
		out: (e: Foe) => boolean;
		/** A creature's label, over its head. */
		tag: Snippet<[Foe]>;
		onhero: (h: Hero) => void;
		onfoe: (e: Foe) => void;
	} = $props();
	const jogo = useJogo();
	const anim = jogo.anim;

	/** Where the ground of each painting ends, as a part of its height. */
	const ENDS: Record<string, number> = { '0': 0.62, '1': 0.515, '2': 0.535, '3': 0.63, '0_neve': 0.62, '1_neve': 0.515, '2_neve': 0.535, vila: 0.6, porta: 0.72, torre: 0.79, cume: 0.7 };
	const GREAT = ['grande_sapo', 'ceifador_de_palha', 'velha_galhada', 'barqueiro', 'nuno', 'invernia', 'invernia_tormenta', 'alvorada', 'uivante', 'ceifeira_de_geada', 'coruja_palida', 'lobo_magro', 'dama_do_silencio'];

	// ---- Who is there, and where ----

	let W = $state(0);
	let H = $state(0);
	const area = $derived({ left: pad.left, top: pad.top, width: Math.max(80, W - pad.left - pad.right), height: Math.max(80, H - pad.top - pad.bottom) });

	interface Alguem {
		key: string;
		side: 'heroi' | 'inimigo';
		id: string;
		veste: Vestido;
		quem: Quem;
		name: string;
		pick: () => void;
		foe?: Foe;
		down: boolean;
		gone: boolean;
		up: boolean;
		out: boolean;
		rest: Quadro;
	}
	const measure = (v: Vestido, weapon: string) => {
		const m = modelo(v.modelo);
		const x = m?.medida?.x ?? [-0.35, 0.35];
		// What they hold goes out in front of them.
		const reach = v.fera ? 0 : manejo(weapon).duas ? 0.32 : 0.2;
		return { alto: m?.medida?.y[1] ?? m?.alto ?? 1.55, fundo: -x[0], frente: x[1] + reach };
	};
	/** Behind the shield since their last turn, or at full stretch while someone decides about a Brasa. */
	const restOf = (h: Hero): Quadro => (h.roll?.kind === 'habilidade' ? 'mira' : jogo.v.fight?.guard.includes(h.id) ? 'defende' : 'pronto');
	const all = $derived([
		...heroes.map((h): Alguem => {
			const veste = vesteHeroi(h);
			const down = h.hp <= 0 && !jogo.falling.includes(h.id);
			return { key: heroKey(h.id), side: 'heroi', id: h.id, veste, quem: { key: heroKey(h.id), side: 'heroi', row: rows[h.id] ?? h.row, ...measure(veste, veste.arma) }, name: h.id, pick: () => onhero(h), down, gone: jogo.ran.includes(h.id), up: false, out: false, rest: down ? 'cai' : restOf(h) };
		}),
		...foes.map((e): Alguem => {
			const veste = vesteInimigo(e);
			const sleeps = ['urso_sonolento', 'grande_sapo'].includes(e.def) && e.intent?.kind === 'espera';
			return { key: foeKey(e.id), side: 'inimigo', id: e.def, veste, quem: { key: foeKey(e.id), side: 'inimigo', row: e.row, ...measure(veste, veste.arma), grande: GREAT.includes(e.def) && foes.length < 3 }, name: e.name, pick: () => onfoe(e), foe: e, down: false, gone: e.hp <= 0 || !!e.fled, up: !!e.aloft, out: out(e), rest: e.aloft ? 'voa' : sleeps ? 'dorme' : 'pronto' };
		})
	]);
	const layout = $derived(arruma(area.width, area.height, all.map((a) => a.quem)));
	const place = $derived(pinta(W, H, area, ENDS[scene] ?? 0.6));
	/** Everything is in its place, once: from then on it walks there instead. */
	let settled = $state(false);
	$effect(() => {
		if (!W || settled) return;
		const t = setTimeout(() => (settled = true), 500);
		return () => clearTimeout(t);
	});
	/** In pixels of the field. */
	const spot = (key: string) => {
		const p = layout.postos.get(key)!;
		return { ...p, x: p.x + area.left, y: p.y + area.top };
	};

	// ---- The labels ----

	const tags = new Map<string, HTMLElement>();
	/** Counts the times a label changed its size. */
	let measured = $state(0);
	const watch =
		(key: string): Attachment<HTMLElement> =>
		(node) => {
			tags.set(key, node);
			const o = new ResizeObserver(() => measured++);
			o.observe(node);
			return () => {
				o.disconnect();
				if (tags.get(key) === node) tags.delete(key);
			};
		};
	const labels = $derived.by(() => {
		void measured;
		const list = all.flatMap((a) => {
			const el = a.foe && !a.gone && tags.get(a.key);
			if (!el) return [];
			const p = spot(a.key);
			return [{ key: a.key, x: p.x, y: p.y - p.h - (a.up ? p.h * 0.3 : 0) - 4, w: el.offsetWidth, h: el.offsetHeight, alto: a.quem.grande }];
		});
		// Whoever stands in front keeps their head in sight.
		const heads = all.flatMap((a) => {
			if (!a.foe || a.gone) return [];
			const p = spot(a.key);
			const w = Math.min(p.w * 0.6, p.h * 0.36);
			return [{ l: p.x - w / 2, t: p.y - p.h, w, h: p.h * 0.36 }];
		});
		return separa(list, { l: area.left + area.width * (area.height < 230 ? 0.45 : area.width < 500 ? 0.36 : 0.34), r: area.left + area.width - 4, t: area.top, b: area.top + area.height * 0.8 }, heads);
	});

	// ---- The 3D ----

	type Modulos = { Cena: typeof Cena3; Boneco: typeof Boneco; climaDe: (s: string) => Clima; hora: (c: Clima, late: number) => Clima };
	let modulos = $state.raw<Modulos | null>(null);
	let cena = $state.raw<Cena3 | null>(null);
	/** The phone took the canvas back, or there is no 3D here. */
	let gl = $state(true);
	let losses = 0;
	// Asked for by hand, it is tried again.
	$effect(() => {
		if (pedido.luta) (losses = 0), (gl = true);
	});
	const mode = $derived(luta());
	const wants = $derived(mode !== 'parada' && gl);
	$effect(() => {
		if (!wants || modulos) return;
		let on = true;
		Promise.all([import('../figuras/cena'), import('../figuras/boneco'), import('../figuras/luz')]).then(
			([c, b, l]) => on && (modulos = { Cena: c.Cena, Boneco: b.Boneco, climaDe: l.climaDe, hora: l.hora }),
			() => on && (gl = false)
		);
		return () => (on = false);
	});

	/** Who is ready to be drawn, by key. */
	const bodies = new Map<string, { b: Boneco; v: Vestido }>();
	/** Counts changes in `bodies`, which is outside the page's state. */
	let ready = $state(0);
	let placed = $state('');
	const drawn = (a: Alguem) => (void ready, bodies.has(a.key));
	/** The curtain: the canvas shows once everybody can be drawn, or after a while without them. */
	let open = $state(false);
	/** The still pictures show meanwhile: on a slow line the 3D itself takes a while to arrive. */
	let bare = $state(false);
	$effect(() => {
		if (!wants || open || bare) return;
		const patience = setTimeout(() => (bare = true), 450);
		return () => clearTimeout(patience);
	});
	const FADE = 180;

	const canvas: Attachment<HTMLCanvasElement> = (node) => untrack(() => start(node));
	function start(node: HTMLCanvasElement) {
		let c: Cena3;
		try {
			c = new modulos!.Cena(node, mode === 'leve');
		} catch {
			gl = false;
			return;
		}
		let frame = 0;
		let last = 0;
		const slow = vigia(() => {
			// First without shadows, and then without movement.
			if (graficos.luta === 'auto') guarda({ lutaLenta: Math.min(2, graficos.lutaLenta + 1) });
		});
		const loop = (now: number) => {
			frame = requestAnimationFrame(loop);
			// Breathing is fine at half the frames, and the phone stays cool.
			if (!anim.busy && !moving && now - last < 30) return;
			const step = last ? now - last : 0;
			if (step) slow(step);
			last = now;
			anim.tick(Math.min(step, 50));
			paint(c, now / 1000, Math.min(step, 50) / 1000);
		};
		const lost = (e: Event) => {
			e.preventDefault();
			gl = false;
			if (++losses < 3) setTimeout(() => (gl = true), 1500 * losses);
		};
		node.addEventListener('webglcontextlost', lost);
		cena = c;
		open = false;
		placed = '';
		anim.on = true;
		frame = requestAnimationFrame(loop);
		again = () => paint(c, performance.now() / 1000, 0);
		return () => {
			again = null;
			cancelAnimationFrame(frame);
			node.removeEventListener('webglcontextlost', lost);
			anim.on = false;
			anim.clear();
			for (const { b } of bodies.values()) b.larga();
			bodies.clear();
			cena = null;
			open = false;
			c.larga();
		};
	}
	onDestroy(() => (anim.on = false));

	// The place, and its light.
	const picture = $derived(pintada(`cena/combate/${scene}`)?.src);
	$effect(() => {
		const c = cena;
		if (!c || !picture) return;
		c.lugar(picture, ENDS[scene] ?? 0.6).then(
			() => cena === c && ((placed = scene), untrack(measureUp)),
			() => {}
		);
	});
	const clima = $derived(modulos ? modulos.hora(modulos.climaDe(scene), late) : null);
	$effect(() => {
		if (cena && clima) cena.veste(clima);
	});
	let again: (() => void) | null = null;
	/** The lens, for a stage of this size. */
	function measureUp() {
		// A canvas of another size is an empty one: it is painted before anybody sees it.
		if (cena && W && H && cena.mede(W, H, area, layout.ppm, area.top + layout.ref, place) && open) again?.();
	}
	$effect(() => {
		void [area, layout, place];
		measureUp();
	});

	// Who comes in, who changes what they hold, who leaves.
	const dressed = $derived(all.map((a) => ({ key: a.key, v: a.veste })));
	const asking = new Map<string, Vestido>();
	$effect(() => {
		const [c, m] = [cena, modulos];
		if (!c || !m) return;
		const list = dressed;
		untrack(() => {
			for (const [key, had] of bodies) if (!list.some((d) => d.key === key)) had.b.larga(), bodies.delete(key), ready++;
			for (const { key, v } of list) {
				const now = asking.get(key) ?? bodies.get(key)?.v;
				if (now && igual(now, v) && (asking.has(key) || bodies.has(key))) continue;
				if (!modelo(v.modelo)) continue;
				asking.set(key, v);
				m.Boneco.faz(v)
					.then(async (b) => {
						await c.entra(b);
						if (cena !== c || asking.get(key) !== v) return b.larga();
						asking.delete(key);
						bodies.get(key)?.b.larga();
						bodies.set(key, { b, v });
						ready++;
					})
					.catch(() => asking.get(key) === v && asking.delete(key));
			}
		});
	});
	const full = $derived((void ready, !!cena && placed === scene && all.every((a) => bodies.has(a.key) || !modelo(a.veste.modelo))));
	$effect(() => {
		if (!full || open) return;
		// One frame drawn behind the curtain first.
		const t = setTimeout(() => (open = true), 60);
		return () => clearTimeout(t);
	});
	const still = (a: Alguem) => (!wants || bare || open) && !(open && drawn(a));

	// ---- Each frame ----

	/** Where each one is now, on the way to their place: changing rows, they walk there. */
	const walked = new Map<string, { x: number; y: number }>();
	const nodes = new Map<string, HTMLElement[]>();
	const keep =
		(key: string): Attachment<HTMLElement> =>
		(node) => {
			nodes.set(key, [...(nodes.get(key) ?? []), node]);
			return () => {
				nodes.set(key, (nodes.get(key) ?? []).filter((n) => n !== node));
			};
		};
	const REST: Camera = { az: 0, near: 0, fx: 0, fy: 0, x: 0, y: 0 };
	let cam: Camera = REST;
	let asked = 0;
	let moving = false;
	let jab: { at: number; k: Tranco } | null = null;
	const CHIPS: Record<string, RGB[]> = {
		gelo: [[0.8, 0.93, 1], [0.6, 0.82, 0.95], [1, 1, 1]],
		palha: [[0.93, 0.78, 0.42], [0.8, 0.62, 0.3], [1, 0.9, 0.62]],
		mato: [[0.55, 0.62, 0.3], [0.82, 0.45, 0.2], [0.42, 0.32, 0.22]],
		pelo: [[0.85, 0.6, 0.4], [0.62, 0.44, 0.32], [0.95, 0.88, 0.76]],
		pano: [[0.85, 0.8, 0.7], [0.65, 0.35, 0.28], [0.5, 0.56, 0.6]]
	};
	const chipsOf = (a: Alguem): RGB[] => {
		if (a.side === 'heroi') return CHIPS.pano;
		if (a.veste.gelo || /gelid|gelo|neve|invernia|alvorada|nuno|uivante|geada/.test(a.id)) return CHIPS.gelo;
		if (/palha|espantalho/.test(a.id)) return CHIPS.palha;
		if (/folhas|cogumelo|sapo/.test(a.id)) return CHIPS.mato;
		return /lobo|raposa|javali|urso|lince|galhada|corvo|coruja|garca/.test(a.id) ? CHIPS.pelo : CHIPS.pano;
	};

	/** Follows the blows: a little behind whoever winds up, closer; with a relic, much closer. */
	function camera(t: number, dt: number): Camera {
		const doing = (side: string, ...names: Parameters<typeof anim.doing>[1][]) => all.some((a) => a.side === side && anim.doing(a.key, ...names));
		const side = !graficos.camera ? 0 : doing('heroi', 'empunha', 'tensiona', 'solta', 'tiro', 'golpe', 'desfere', 'arremessa') ? -1 : doing('inimigo', 'prepara', 'bote', 'espalha') ? 1 : 0;
		const low = area.height < 210;
		const [mx, my] = [area.left + area.width / 2, area.top + area.height * 0.62];
		const close = graficos.camera ? anim.close : null;
		const at = close?.k ? anim.places.get(close.key) : undefined;
		// Closer, but nobody it is about leaves the picture.
		const near = at ? Math.min(0.42, (W - 16) / Math.max(1, at.w * 1.25) - 1) : side && !low ? 0.07 : 0;
		const inside = (x: number, half: number) => {
			const [l, r] = [((x - half) * (1 + near) - 8) / near, ((x + half) * (1 + near) - W + 8) / near];
			return (from: number) => Math.min(l, Math.max(r, from));
		};
		const to: Camera = { az: asked + (asked ? 0 : side * 3.2 + Math.sin(t * 0.42) * 0.7), near, fx: at && near > 0 ? inside(at.x, at.w * 0.62)(at.x + at.dir * at.w * 0.3) : mx, fy: at ? at.y - at.h * 0.6 : my, x: 0, y: 0 };
		if (!graficos.camera && !asked) to.az = 0;
		const k = 1 - Math.exp(-dt * (asked ? 12 : at ? 7 : 4.2));
		const next = { ...cam };
		if (!next.fx) (next.fx = to.fx), (next.fy = to.fy);
		for (const n of ['az', 'near', 'fx', 'fy'] as const) next[n] += (to[n] - cam[n] || 0) * k;
		moving = !!asked || !!at || Math.abs(to.az - next.az) > 0.2 || Math.abs(to.near - next.near) > 0.004;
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
		return { ...cam, near: cam.near + jab.k.zoom * fade * 0.8, x: Math.sin(s * 34) * jab.k.shake * fade, y: Math.cos(s * 27) * jab.k.shake * 0.6 * fade };
	}

	/** One frame. `t` in seconds. */
	function paint(c: Cena3, t: number, dt: number) {
		if (!W || !H || !c.pronto) return;
		const actors: (Ator & { key: string })[] = [];
		const here = new Set<string>();
		for (const a of all) {
			const p = layout.postos.get(a.key);
			const body = bodies.get(a.key)?.b;
			if (!p) continue;
			const goal = { x: p.x + area.left, y: p.y + area.top };
			const was = (settled && walked.get(a.key)) || goal;
			const k = 1 - Math.exp(-dt * 9);
			const at = Math.hypot(goal.x - was.x, goal.y - was.y) < 0.5 ? goal : { x: was.x + (goal.x - was.x) * k, y: was.y + (goal.y - was.y) * k };
			walked.set(a.key, at);
			if (at !== goal) moving = true;
			here.add(a.key);
			const dir = a.side === 'heroi' ? 1 : -1;
			const px = c.escala(at.y) * p.size;
			const shot = a.side === 'heroi' && manejo(a.veste.arma).alcance;
			const old = anim.places.get(a.key);
			anim.places.set(a.key, { x: at.x, y: at.y, w: Math.min(p.w, p.h * 1.5), h: p.h, dir, reach: a.veste.fera ? 0 : (shot || 1) * px * 0.82, colors: chipsOf(a), tip: old?.tip });
			if (!body) continue;
			const pose = anim.pose(a.key);
			// Beaten or gone: until the move that shows it has ended.
			const alpha = a.gone && !anim.doing(a.key, 'dano', 'perfeito', 'some', 'foge') ? 0 : pose.alpha;
			const awake = a.down || pose.quadro === 'cai' ? 0 : 1;
			// Nobody breathes in time with somebody else.
			const phase = a.key.length * 1.3 + (a.foe?.id ?? 0) * 2.1;
			const breath = Math.sin((t * 2 * Math.PI) / (a.side === 'heroi' ? 3.5 : 3) + phase) * 0.0075 * awake;
			// Their poses already hold them off the ground: here they only go up and down a little.
			const bob = a.up || hovers(a.id) ? (1 - Math.cos((t * 2 * Math.PI) / 3.2 + phase)) * p.h * 0.03 : 0;
			// One that flies comes down only to strike.
			const quadro = pose.quadro && pose.quadro !== 'pronto' && !(a.up && pose.quadro === 'arma') ? pose.quadro : a.rest;
			const [now, aim, scared] = [acting && a.key === heroKey(acting), aimed.includes(a.key), a.side === 'heroi' && threat.includes(a.id)];
			actors.push({
				key: a.key,
				boneco: body,
				quadro,
				x: at.x + pose.dx + Math.sin(t * 95) * pose.shake * 1.4,
				y: at.y + pose.dy,
				up: pose.up + (quadro === 'cai' ? 0 : bob),
				dir,
				size: p.size,
				tall: pose.sy + breath,
				lean: pose.lean + Math.sin(t * 0.9 + phase) * 0.006 * awake,
				alpha,
				flash: pose.flash * (anim.lit(a.key) ? 0.4 : 0.8),
				gray: a.down ? 0.45 : a.out ? 0.55 : 0,
				ring: now || aim || scared ? { kind: scared ? 2 : 1, color: scared ? '#c4402f' : a.side === 'heroi' && aim ? '#2f7a56' : '#c2571b', wide: Math.min(1.25, Math.max(0.78, (a.quem.fundo + a.quem.frente) * 0.72)) * p.size } : undefined
			});
		}
		for (const k of anim.places.keys()) if (!here.has(k)) anim.places.delete(k), walked.delete(k);
		const view = camera(t, dt);
		const ref = area.top + layout.ref;
		c.aim(view, ref);
		// Everybody stays in the picture: the camera steps back, or aside, until they fit.
		if (!anim.close?.k && anim.places.size) {
			const [l0, r0] = [area.left, area.left + area.width];
			let [a, b] = [Infinity, -Infinity];
			for (const p of anim.places.values()) {
				const s = c.seen(p.x, p.y);
				a = Math.min(a, s.x - (p.w / 2) * s.k);
				b = Math.max(b, s.x + (p.w / 2) * s.k);
			}
			const shift = b - a > r0 - l0 ? 0 : a < l0 ? a - l0 : b > r0 ? b - r0 : 0;
			if (Math.abs(shift) > 0.5) c.aim({ ...view, x: view.x + shift }, ref);
		}
		const seen = (x: number, y: number, foot: { x: number; y: number }) => c.seen(foot.x + (x - foot.x), foot.y, foot.y - y);
		air(c, t);
		anim.drawRest(c.selos, seen);
		const white = anim.whiteness;
		if (white > 0) c.selos.poe('floco', W / 2, H / 2, Math.max(W, H) * 5, Math.max(W, H) * 5, 0, white, [0.96, 0.99, 1]);
		c.draw(actors, anim.clock, false, anim.glow());
		for (const a of actors) {
			const place = anim.places.get(a.key)!;
			const tip = a.boneco.root.visible ? c.ponta(a.boneco) : null;
			if (tip) place.tip = tip;
		}
		follow(c);
	}

	/** What is in the air of the place: snow, leaves, mist. */
	function air(c: Cena3, t: number) {
		const kind = clima?.air;
		if (!kind) return;
		const n = kind === 'bruma' ? 7 : kind === 'folhas' ? 9 : kind === 'tempestade' ? 90 : 46;
		for (let i = 0; i < (mode === 'leve' ? n / 2 : n); i++) {
			const r = (k: number) => ((Math.sin(i * 127.1 + k * 311.7) * 43758.5453) % 1 + 1) % 1;
			const depth = 0.4 + r(1) * 0.9;
			if (kind === 'bruma') {
				const x = (((r(2) + t * 0.006 * depth) % 1.4) - 0.2) * W;
				c.selos.poe('luz', x, area.top + area.height * (0.45 + r(3) * 0.5), W * (0.6 + r(4) * 0.5), area.height * 0.3, 0, 0.17, [0.86, 0.9, 0.9]);
			} else if (kind === 'folhas') {
				const k = (r(2) + t * 0.045 * depth) % 1;
				c.selos.poe('folha', ((r(3) + k * 0.35 + Math.sin(t * 0.9 + i) * 0.02) % 1.1) * W, (k * 1.2 - 0.1) * H, 11 * depth, 9 * depth, t * (0.6 + r(5)) + i, 0.85, r(6) > 0.5 ? [0.85, 0.45, 0.16] : [0.93, 0.7, 0.25]);
			} else {
				const storm = kind === 'tempestade';
				const k = (r(2) + t * (storm ? 0.3 : 0.06) * depth) % 1;
				const x = (((r(3) - k * (storm ? 1.5 : 0.25) + Math.sin(t * 0.7 + i) * 0.015) % 1) + 1) % 1;
				const z = (storm ? 4 : 5) * depth + 1.5;
				c.selos.poe('floco', x * W * 1.1 - W * 0.05, (k * 1.1 - 0.05) * H, storm ? z * 2.6 : z, z, storm ? 2.5 : 0, 0.75, [0.97, 0.99, 1]);
			}
		}
	}

	/** What is touched, and what is written over them, goes where the camera shows each one. */
	function follow(c: Cena3) {
		for (const [key, p] of anim.places) {
			const s = c.seen(p.x, p.y);
			const goal = spot(key);
			if (!goal) continue;
			const [dx, dy] = [Math.round((s.x - goal.x) * 2) / 2, Math.round((s.y - goal.y) * 2) / 2];
			for (const n of nodes.get(key) ?? []) {
				n.style.translate = `${dx}px ${dy}px`;
				if (n.tagName === 'BUTTON') n.style.scale = s.k.toFixed(2);
			}
		}
	}

	// A finger (or the mouse) on the empty ground turns the camera; letting go brings it back.
	let from: { x: number; id: number } | null = null;
	let ground: HTMLElement;
	function peek(e: PointerEvent) {
		if (!cena) return;
		if (e.type === 'pointerdown' && e.isPrimary) from = { x: e.clientX, id: e.pointerId };
		else if (e.type === 'pointermove') {
			if (!from || from.id !== e.pointerId) return;
			if (!e.buttons) return void ((from = null), (asked = 0));
			const d = e.clientX - from.x;
			if (!asked && Math.abs(d) < 8) return;
			if (!asked) ground.setPointerCapture(e.pointerId);
			asked = Math.max(-9, Math.min(9, -d * 0.07)) || 0.01;
		} else {
			// Turning the camera isn't a tap: it neither chooses anybody nor hurries a blow.
			if (asked) {
				const swallow = (x: Event) => (x.stopPropagation(), x.preventDefault());
				addEventListener('click', swallow, true);
				setTimeout(() => removeEventListener('click', swallow, true), 60);
			}
			from = null;
			asked = 0;
		}
	}
	const ringed = (a: Alguem) => (a.key === heroKey(acting) || aimed.includes(a.key) ? (a.side === 'heroi' && aimed.includes(a.key) ? 'help' : 'now') : a.side === 'heroi' && threat.includes(a.id) ? 'threat' : '');
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="palco" class:settled bind:clientWidth={W} bind:clientHeight={H} bind:this={ground} onpointerdown={peek} onpointermove={peek} onpointerup={peek} onpointercancel={peek} style="--fade: {FADE}ms">
	{#each [0, 1] as k (k)}<div class="back" class:turned={k} style="left: {place.left}px; top: {place.top + k * (place.side - 1)}px; width: {place.side}px; height: {place.side}px"><Cena id="combate/{scene.replace('_neve', '')}" winter={scene.endsWith('_neve')} /></div>{/each}
	{#if wants && modulos}{#key mode}<canvas class:open {@attach canvas} aria-hidden="true"></canvas>{/key}{/if}
	{#if W}
		{#each all as a (a.key)}
			{@const p = spot(a.key)}
			<button class="who {ringed(a)} {jogo.fx[a.key] ?? ''}" class:foe={a.side === 'inimigo'} class:down={a.down} class:gone={a.gone} class:up={a.up} class:out={a.out} class:still={still(a)} style="left: {p.x}px; top: {p.y}px; width: {p.w}px; height: {p.h}px; z-index: {Math.round(p.y)}" tabindex="-1" aria-hidden="true" disabled={a.gone} onclick={a.pick} {@attach keep(a.key)}>
				{#if still(a)}<span class="mark"></span><span class="fig">{#if wants}<Figura tipo={a.side} id={a.id} height="100%" pose={a.down ? 'caido' : ''} />{:else}<Parado tipo={a.side} id={a.id} veste={a.veste} quadro={a.down ? 'cai' : a.up ? 'voa' : 'pronto'} />{/if}</span>{/if}
			</button>
		{/each}
		{#each all as a (a.key)}
			{@const p = spot(a.key)}
			<div class="over" style="left: {Math.max(area.left + 52, Math.min(area.left + area.width - 52, p.x))}px; top: {p.y - p.h * (a.up ? 0.9 : 0.62)}px" aria-hidden="true" {@attach keep(a.key)}>
				{#each jogo.floats.filter((x) => x.key === a.key) as x (x.id)}<span class="nv-float {x.tone}">{x.text}</span>{/each}
			</div>
			{#if a.foe}
				{@const at = labels.get(a.key)}
				<div class="tag" class:gone={a.gone} class:aimed={aimed.includes(a.key)} style="left: {at?.x ?? p.x}px; top: {at?.y ?? p.y - p.h}px" {@attach watch(a.key)}>{@render tag(a.foe)}</div>
			{/if}
		{/each}
	{/if}
</div>

<style>
	.palco {
		position: absolute;
		inset: 0;
		overflow: hidden;
		/* Who is in front of whom is a matter of the stage: nobody covers a roll or a sheet. */
		isolation: isolate;
		touch-action: pan-y;
	}
	.back,
	canvas {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
	}
	/* What the picture doesn't reach, under the actions, is its own ground turned over. */
	.turned {
		transform: scaleY(-1);
	}
	canvas {
		opacity: 0;
		transition: opacity var(--fade);
		pointer-events: none;
	}
	canvas.open {
		opacity: 1;
	}
	.who {
		position: absolute;
		padding: 0;
		border: 0;
		background: none;
		/* Its feet are where it is put. */
		transform: translate(-50%, -100%);
		transform-origin: 0 0;
		transition: opacity 0.3s;
	}
	/* The page makes a pressed button smaller, which would take this one from under the finger. */
	.palco .who:active {
		transform: translate(-50%, -100%);
	}
	.settled .who,
	.settled .over {
		transition:
			left 0.4s,
			top 0.4s,
			opacity 0.3s;
	}
	.fig {
		position: absolute;
		inset: 0;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		transition: opacity var(--fade);
	}
	.up .fig {
		transform: translateY(-24%);
	}
	.out .fig {
		opacity: 0.75;
		filter: saturate(0.45);
	}
	.gone {
		opacity: 0;
		pointer-events: none;
	}
	.down .fig {
		filter: grayscale(0.5);
	}
	.mark {
		position: absolute;
		left: 50%;
		bottom: 0;
		width: min(104%, 150px);
		aspect-ratio: 4 / 1;
		border-radius: 50%;
		transform: translate(-50%, 42%);
		background: radial-gradient(closest-side, rgba(30, 24, 36, 0.62), rgba(30, 24, 36, 0.34) 55%, transparent);
	}
	.now .mark {
		border: 2.5px solid #a8501f;
		background: radial-gradient(closest-side, rgba(30, 24, 36, 0.5), rgba(168, 80, 31, 0.24) 70%);
	}
	.help .mark {
		border: 2.5px solid #35634d;
		background: radial-gradient(closest-side, rgba(30, 24, 36, 0.5), rgba(53, 99, 77, 0.26) 70%);
	}
	.threat .mark {
		border: 2.5px dashed #8a3d35;
		background: radial-gradient(closest-side, rgba(30, 24, 36, 0.5), rgba(138, 61, 53, 0.24) 70%);
	}
	/* What happens to somebody is written on them, one line under another, the newest on top. */
	.over {
		position: absolute;
		z-index: 2000;
		width: 0;
		display: flex;
		flex-direction: column-reverse;
		align-items: center;
		gap: 3px;
		pointer-events: none;
	}
	.over :global(.nv-float) {
		position: relative;
		left: 0;
		top: 0;
		transform: none;
		animation-name: nv-rise-on;
	}
	@keyframes -global-nv-rise-on {
		from {
			transform: translateY(8px) scale(0.8);
			opacity: 0;
		}
		12% {
			transform: translateY(0) scale(1.12);
			opacity: 1;
		}
		22%,
		72% {
			transform: translateY(0) scale(1);
			opacity: 1;
		}
		to {
			transform: translateY(-14px);
			opacity: 0;
		}
	}
	.tag {
		position: absolute;
		z-index: 1500;
		transform: translate(-50%, -100%);
		transition: opacity 0.4s;
	}
	.settled .tag {
		transition:
			left 0.3s,
			top 0.3s,
			opacity 0.4s;
	}
	.tag.aimed {
		z-index: 1600;
	}
	.palco .tag.gone {
		opacity: 0;
		pointer-events: none;
		/* The life is seen to end before the label goes. */
		transition-delay: 0.38s;
	}
	/* The still pictures say it too, with less. */
	.still.golpe .fig {
		animation: strike-right 0.36s ease-in-out;
	}
	.still.foe.golpe .fig {
		animation: strike-left 0.36s ease-in-out;
	}
	.still.dano .fig,
	.still.perfeito .fig,
	.still.estouro .fig {
		animation: nv-shake 0.4s;
	}
	.still.relique .fig {
		filter: brightness(1.35) drop-shadow(0 0 10px #ffcf74);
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
	@media (prefers-reduced-motion: reduce) {
		.who,
		.over,
		.tag,
		.fig {
			animation: none !important;
			transition: none;
		}
	}
</style>
