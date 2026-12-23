<script lang="ts">
	// Everything inside the 3D board's canvas: the slab, the 40 spaces, the map with its
	// rivers and landmarks, the decks, the dice, the pawns and the constructions. It only
	// draws when something changes (Threlte's on-demand mode): a prop, the camera, or an
	// animation still running. At rest the GPU does nothing.
	import { onDestroy, untrack } from 'svelte';
	import { useCamera, useTask, useThrelte } from '@threlte/core';
	import {
		CanvasTexture,
		Color,
		DirectionalLight,
		DoubleSide,
		Group,
		HemisphereLight,
		LinearMipmapLinearFilter,
		Material,
		Mesh,
		MeshBasicMaterial,
		MeshLambertMaterial,
		Object3D,
		PerspectiveCamera,
		PlaneGeometry,
		Quaternion,
		RingGeometry,
		SRGBColorSpace,
		Shape,
		ShapeGeometry,
		Vector3,
		type BufferGeometry
	} from 'three';
	import { RoundedBoxGeometry } from 'three/addons/geometries/RoundedBoxGeometry.js';
	import { mergeGeometries } from 'three/addons/utils/BufferGeometryUtils.js';
	import { ART } from '../art/art';
	import { CENTER_AT, CENTER_SIZE, MAP_SCALE, PAWN_LEAN, RING, SIZE, buildingAt, pawnAt, rect } from '../board/geometry';
	import { PACE, type MatchView } from '../types';
	import { onMap, pick, place, spaceAt, wx, wz, type Cam } from './camera';
	import { FOOT, MAP_SHADOWS, boats, building, coin, landmarks } from './models';
	import {
		FIGURE,
		STRIPS,
		canvas,
		fontsReady,
		lookKey,
		lookOf,
		paintBase,
		paintBlob,
		paintCardEdges,
		paintDeckTop,
		paintDieFace,
		paintFigure,
		paintGauge,
		paintSpace,
		paintTitle,
		paintWood,
		picturesFor,
		serifReady,
		svgImage,
		type Look
	} from './paint';
	import { LEVEL, riverTexture, waterMaterial } from './water';

	let {
		match,
		colors,
		mySeat,
		selected,
		at,
		dice,
		cam,
		focusY,
		aim,
		bubbles,
		ondie,
		onready,
		onslow
	}: {
		match: MatchView;
		colors: Record<string, string>;
		mySeat: number;
		selected: number;
		at: Record<string, number>;
		dice: { seq: number; values: number[] };
		cam: Cam;
		focusY: number;
		/** Where the camera is heading (the dice land there). */
		aim: () => Cam;
		/** The photo bubbles over the pawns (DOM), placed on every frame drawn. */
		bubbles: Record<string, HTMLElement | null | undefined>;
		/** A die landed (k = 0, 1). */
		ondie?: (k: number) => void;
		/** The board is painted and can be shown. */
		onready?: () => void;
		/** Frames stay slow: better the CSS board. */
		onslow?: () => void;
	} = $props();

	const { invalidate, renderer, size, renderStage, scene } = useThrelte();
	const reduced = matchMedia('(prefers-reduced-motion: reduce)').matches;
	const aniso = Math.min(8, renderer.capabilities.getMaxAnisotropy());
	// Canvas pixels per board pixel for the spaces: sharp at the usual zoom.
	const S = (window.devicePixelRatio ?? 1) >= 2 ? 2.5 : 2;

	const root = new Group();
	const owned: { dispose(): void }[] = [];
	const keep = <X extends { dispose(): void }>(x: X) => (owned.push(x), x);
	const tex = (c: HTMLCanvasElement | HTMLImageElement, srgb = true) => {
		const t = keep(new CanvasTexture(c as HTMLCanvasElement));
		if (srgb) t.colorSpace = SRGBColorSpace;
		t.anisotropy = aniso;
		t.minFilter = LinearMipmapLinearFilter;
		return t;
	};
	const flat = (g: BufferGeometry) => g.rotateX(-Math.PI / 2);
	/** Puts an object at board pixel (x, y), h above the board. */
	const put = (o: Object3D, x: number, y: number, h = 0) => o.position.set(wx(x), h, wz(y));

	// ---------- camera and light ----------
	// Set up by hand, not with Threlte's <T>: that one pulls all of three.js into the chunk.
	const camera = new PerspectiveCamera();
	{
		const c = useCamera();
		c.makeDefaultCameras.add(camera);
		c.makeDefaultCameraManual.set(camera, true);
		c.camera.set(camera);
		c.manual.set(true);
	}
	scene.add(root);
	$effect(() => {
		const { width, height } = size.current;
		if (!width || !height) return;
		place(camera, cam, width, height, focusY);
		faceCamera();
		invalidate();
	});
	const hemi = new HemisphereLight('#fff6e6', '#3b3024', 2.3);
	const sun = new DirectionalLight('#fff0dc', 1.7);
	sun.position.set(-500, 900, 420);
	root.add(hemi, sun);

	/** The board point under a point of the stage (for taps). */
	export function spaceUnder(x: number, y: number) {
		const { width, height } = size.current;
		const p = pick(camera, x, y, width, height);
		return p ? spaceAt(p[0], p[1]) : -1;
	}

	// ---------- animations: the frame loop runs only while one is going ----------
	type Anim = { t0: number; ms: number; step: (k: number) => void; done?: () => void };
	let anims: Anim[] = [];
	let animating = $state(false);
	function animate(ms: number, step: (k: number) => void, done?: () => void, delay = 0) {
		if (reduced) ms = 1;
		const a = { t0: performance.now() + delay, ms, step, done };
		anims.push(a);
		animating = true;
		return a;
	}
	const stop = (a: Anim | null | undefined) => (anims = anims.filter((x) => x !== a));
	useTask(
		() => {
			const now = performance.now();
			for (const a of [...anims]) {
				if (now < a.t0) continue;
				const k = Math.min(1, (now - a.t0) / a.ms);
				a.step(k);
				if (k >= 1) {
					stop(a);
					a.done?.();
				}
			}
			if (!anims.length) animating = false;
		},
		{ running: () => animating }
	);
	const ease = (k: number) => (k < 0.5 ? 2 * k * k : 1 - Math.pow(-2 * k + 2, 2) / 2);
	const back = (k: number) => 1 + 2.2 * Math.pow(k - 1, 3) + 1.2 * Math.pow(k - 1, 2);

	// Frames that stay slow while things move: hand over to the CSS board. Only frames
	// drawn back to back count (at rest nothing is drawn): the loop's tick tells them
	// apart from two draws with a quiet moment between.
	let tick = 0;
	let drawnAt = -9;
	let lastFrame = 0;
	let avg = 16;
	let slowFor = 0;
	let since = performance.now();
	useTask(() => void tick++, { autoInvalidate: false });
	useTask(
		() => {
			const now = performance.now();
			// A pause nobody announced (a long stall, a webview without visibilitychange)
			// counts as one 250 ms frame at most: it can't make the 5 s on its own, and a
			// board that really draws at 3 fps still gives up.
			const dt = Math.min(now - lastFrame, 250);
			const together = tick === drawnAt + 1;
			lastFrame = now;
			drawnAt = tick;
			if (!together || now - since < 3000) return;
			avg = avg * 0.9 + dt * 0.1;
			slowFor = avg > 40 ? slowFor + dt : 0;
			if (slowFor > 5000) {
				slowFor = -Infinity;
				onslow?.();
			}
		},
		{ stage: renderStage, autoInvalidate: false }
	);
	// A hidden tab or a locked phone stops the loop mid-animation: that gap isn't a frame,
	// and the first moments back (the system's own animation) don't count, as at the start.
	$effect(() => {
		const back = () => {
			drawnAt = -9;
			since = performance.now();
		};
		document.addEventListener('visibilitychange', back);
		return () => document.removeEventListener('visibilitychange', back);
	});

	// ---------- the slab and the ring ----------
	const woodTop = tex(paintWood(1024, 1024, '#4a3424', 'x'));
	const woodSide = tex(paintWood(1024, 64, '#2e2016', 'x'));
	{
		const slab = new Mesh(keep(new RoundedBoxGeometry(SIZE, 26, SIZE, 2, 8)), [
			keep(new MeshLambertMaterial({ map: woodSide })),
			keep(new MeshLambertMaterial({ map: woodSide })),
			keep(new MeshLambertMaterial({ map: woodTop })),
			keep(new MeshLambertMaterial({ map: woodSide })),
			keep(new MeshLambertMaterial({ map: woodSide })),
			keep(new MeshLambertMaterial({ map: woodSide }))
		]);
		slab.position.y = -13;
		root.add(slab);
		// Under the spaces: a dark inlay with a thin wooden line around it.
		const line = new Mesh(keep(flat(new PlaneGeometry(RING + 8, RING + 8))), keep(new MeshBasicMaterial({ color: '#6b4c33' })));
		put(line, SIZE / 2, SIZE / 2, 0.1);
		const inlay = new Mesh(keep(flat(new PlaneGeometry(RING + 4, RING + 4))), keep(new MeshBasicMaterial({ color: '#1b2723' })));
		put(inlay, SIZE / 2, SIZE / 2, 0.2);
		root.add(line, inlay);
	}

	// The four strips of spaces, painted space by space.
	const strips = STRIPS.map((st) => {
		const c = canvas(st.w * S, st.h * S);
		const t = tex(c);
		const mesh = new Mesh(keep(flat(new PlaneGeometry(st.w, st.h))), keep(new MeshBasicMaterial({ map: t })));
		put(mesh, st.x + st.w / 2, st.y + st.h / 2, 0.4);
		root.add(mesh);
		return { st, c, ctx: c.getContext('2d')!, t };
	});
	const stripOf = (i: number) => strips.findIndex((s) => s.st.cells.includes(i));
	const keys: string[] = [];
	const latest: Look[] = [];
	const fonts = fontsReady();
	let queue = Promise.resolve();
	let painted = false;
	function paint(cells: number[]) {
		queue = queue.then(async () => {
			await fonts;
			const pics = cells.flatMap((i) => picturesFor(latest[i], rect(i), S));
			await Promise.all(pics);
			const touched = new Set<number>();
			for (const i of cells) {
				const k = stripOf(i);
				paintSpace(strips[k].ctx, strips[k].st, i, latest[i], S);
				touched.add(k);
			}
			for (const k of touched) strips[k].t.needsUpdate = true;
			if (!painted) {
				painted = true;
				onready?.();
			}
			invalidate();
		});
	}
	$effect(() => {
		const dirty: number[] = [];
		for (let i = 0; i < match.board.length; i++) {
			const look = lookOf(match, i, colors);
			const key = lookKey(look);
			latest[i] = look;
			if (keys[i] !== key) {
				keys[i] = key;
				dirty.push(i);
			}
		}
		if (dirty.length) paint(dirty);
	});
	// Fonts that came after the first paint: paint everything again with them.
	fonts.then((all) => {
		if (!all) document.fonts?.ready.then(() => paint([...Array(40).keys()]));
	});

	// The selected space: a gold frame.
	const selMat = keep(new MeshBasicMaterial({ color: '#f2c230', side: DoubleSide }));
	const sel = new Mesh(undefined, selMat);
	sel.rotation.x = Math.PI / 2;
	sel.position.y = 0.9;
	root.add(sel);
	$effect(() => {
		sel.geometry?.dispose();
		sel.visible = selected >= 0;
		if (selected >= 0) {
			const r = rect(selected);
			const [x, y, w, h] = [wx(r.x + 1), wz(r.y + 1), r.w - 2, r.h - 2];
			const s = new Shape().moveTo(x, y).lineTo(x + w, y).lineTo(x + w, y + h).lineTo(x, y + h).closePath();
			const hole = new Shape().moveTo(x + 4, y + 4).lineTo(x + 4, y + h - 4).lineTo(x + w - 4, y + h - 4).lineTo(x + w - 4, y + 4).closePath();
			s.holes.push(hole);
			sel.geometry = new ShapeGeometry(s);
		}
		invalidate();
	});

	// ---------- the map in the middle (map units, 744 wide) ----------
	const map = new Group();
	map.position.set(wx(CENTER_AT), 0, wz(CENTER_AT));
	map.scale.setScalar(MAP_SCALE);
	root.add(map);
	/** A flat picture on the map: (x, y) its top-left corner, h above it. */
	const decal = (m: Material, x: number, y: number, w: number, d: number, h: number) => {
		const mesh = new Mesh(keep(flat(new PlaneGeometry(w, d))), m);
		mesh.position.set(x + w / 2, h, y + d / 2);
		map.add(mesh);
		return mesh;
	};
	{
		const n = S > 2 ? 2048 : 1536;
		const c = canvas(n, n);
		const mapTex = tex(c);
		decal(keep(new MeshBasicMaterial({ map: mapTex })), 0, 0, 744, 744, 0.5);
		svgImage(ART.map, n, n).then((img) => {
			if (!img) return;
			c.getContext('2d')!.drawImage(img, 0, 0, n, n);
			mapTex.needsUpdate = true;
			invalidate();
		});
	}
	// The rivers' water, and the boats on it.
	const mask = keep(riverTexture());
	const water = keep(waterMaterial(mask, untrack(() => (match.cheia ? LEVEL.cheia : LEVEL.vazante))));
	const waterMesh = decal(water, 0, 0, 744, 744, 0);
	waterMesh.renderOrder = 2;
	const blobTex = tex(paintBlob());
	const blobMat = keep(new MeshBasicMaterial({ map: blobTex, transparent: true, depthWrite: false }));
	/** Soft shadows as one mesh: [x, y, w, d] ellipses on the board, h above it. */
	const blobs = (list: number[][], h: number) => {
		const parts = list.map(([x, y, w, d]) => flat(new PlaneGeometry(w, d)).translate(x, h, y));
		const g = parts.length ? mergeGeometries(parts) : new PlaneGeometry(0, 0);
		for (const p of parts) p.dispose();
		return g;
	};
	map.add(new Mesh(keep(blobs(MAP_SHADOWS, 0.9)), blobMat));
	const solid = keep(new MeshLambertMaterial({ vertexColors: true }));
	map.add(new Mesh(keep(landmarks()), solid));
	const boatMesh = new Mesh(keep(boats()), solid);
	map.add(boatMesh);
	const waterAt = (level: number) => 1 + ((LEVEL.vazante - level) / (LEVEL.vazante - LEVEL.cheia)) * 3;
	const setLevel = (level: number) => {
		water.uniforms.level.value = level;
		waterMesh.position.y = waterAt(level);
		boatMesh.position.y = waterAt(level) - 1;
	};
	setLevel(water.uniforms.level.value);
	let riverAnim: Anim | null = null;
	$effect(() => {
		const to = match.cheia ? LEVEL.cheia : LEVEL.vazante;
		const from = water.uniforms.level.value as number;
		if (Math.abs(to - from) < 0.001) return;
		stop(riverAnim);
		riverAnim = animate(2600, (k) => setLevel(from + (to - from) * ease(k)));
	});

	// The plaques: the title with the round, and the river gauge.
	const PL = 2.6;
	const titleC = canvas(624 * PL, 116 * PL);
	const gaugeC = canvas(230 * PL, 74 * PL);
	const titleT = tex(titleC);
	const gaugeT = tex(gaugeC);
	decal(keep(new MeshBasicMaterial({ map: titleT, transparent: true })), 60, 604, 624, 116, 1.6).renderOrder = 3;
	decal(keep(new MeshBasicMaterial({ map: gaugeT, transparent: true })), 12, 8, 230, 74, 1.6).renderOrder = 3;
	let titleKey = '';
	let gaugeKey = '';
	let title: [number, number, number] | null = null;
	const paintTitleNow = () => {
		if (!title) return;
		paintTitle(titleC, PL, ...title);
		titleT.needsUpdate = true;
		invalidate();
	};
	$effect(() => {
		const [round, max, infl] = [match.round, match.max_rounds, match.inflation];
		if (titleKey === (titleKey = `${round}/${max}/${infl}`)) return;
		title = [round, max, infl];
		fonts.then(paintTitleNow);
	});
	// The wordmark's serif may come after the first paint: the plaque again, with it.
	serifReady().then((ok) => {
		if (ok) fonts.then(paintTitleNow);
	});
	$effect(() => {
		const [cheia, turns] = [match.cheia, match.river_in];
		if (gaugeKey === (gaugeKey = `${cheia}/${turns}`)) return;
		fonts.then(() => {
			paintGauge(gaugeC, PL, cheia, turns);
			gaugeT.needsUpdate = true;
			invalidate();
		});
	});

	// The three decks: stacks of cards as tall as what's left in them.
	const edges = tex(paintCardEdges());
	const deckBoxes = (['porto', 'feira', 'edital'] as const).map((d, k) => {
		const top = keep(new MeshLambertMaterial({ color: '#ffffff' }));
		paintDeckTop(d, 3).then((c) => {
			top.map = tex(c);
			top.needsUpdate = true;
			invalidate();
		});
		const side = keep(new MeshLambertMaterial({ map: edges }));
		const box = new Mesh(keep(new RoundedBoxGeometry(78, 1, 104, 1, 0.2)), [side, side, top, side, side, side]);
		box.position.set(30 + k * 86 + 39, 0, 332 + 52);
		map.add(box);
		return { d, box };
	});
	$effect(() => {
		for (const { d, box } of deckBoxes) {
			const h = Math.max(3, (match.deck_sizes[d] ?? 0) * 1.6);
			if (box.scale.y === h) continue;
			box.scale.y = h;
			box.position.y = 0.5 + h / 2;
			invalidate();
		}
	});

	// ---------- dice ----------
	const DIE = 40 * MAP_SCALE;
	// Which value faces each side of the box: +x, -x, +y, -y, +z, -z (opposites add to 7).
	const FACES = [2, 5, 1, 6, 3, 4];
	const UPS = [new Vector3(1, 0, 0), new Vector3(-1, 0, 0), new Vector3(0, 1, 0), new Vector3(0, -1, 0), new Vector3(0, 0, 1), new Vector3(0, 0, -1)];
	const dieGeo = keep(new RoundedBoxGeometry(DIE, DIE, DIE, 3, 6));
	const dieMats = FACES.map((v) => keep(new MeshLambertMaterial({ map: tex(paintDieFace(v)) })));
	const Y = new Vector3(0, 1, 0);
	/** The turn that shows v on top, turned yaw around the vertical. */
	const showing = (v: number, yaw: number) =>
		new Quaternion().setFromAxisAngle(Y, yaw).multiply(new Quaternion().setFromUnitVectors(UPS[Math.max(0, FACES.indexOf(v))], Y));
	/** Where the dice rest on the map (as the CSS board), in board pixels. */
	const restAt = (k: number): [number, number] => [CENTER_AT + (80 + k * 56 + 20) * MAP_SCALE, CENTER_AT + (470 + k * 10 + 20) * MAP_SCALE];
	const dieObjs = [0, 1].map((k) => {
		const mesh = new Mesh(dieGeo, dieMats);
		const shadow = new Mesh(keep(flat(new PlaneGeometry(DIE * 1.5, DIE * 1.5))), blobMat);
		const [x, y] = restAt(k);
		put(mesh, x, y, DIE / 2);
		put(shadow, x, y, 1.2);
		mesh.quaternion.copy(showing(dice.values[k] || 1, (k ? -8 : 6) * (Math.PI / 180)));
		root.add(mesh, shadow);
		return { mesh, shadow, anim: null as Anim | null, yaw: 0 };
	});
	let lastSeq = untrack(() => dice.seq);
	$effect(() => {
		const { seq, values } = dice;
		if (seq === lastSeq) return;
		lastSeq = seq;
		throwDice(values);
	});
	function setDie(k: number, x: number, y: number, h: number, q: Quaternion) {
		const d = dieObjs[k];
		put(d.mesh, x, y, h);
		d.mesh.quaternion.copy(q);
		put(d.shadow, x, y, 1.2);
		const s = Math.max(0.4, 1 - (h - DIE / 2) / 260);
		d.shadow.scale.setScalar(s);
	}
	// The camera as it will be when the dice land, to see where on screen that is.
	const probe = new PerspectiveCamera();
	const seen = new Vector3();
	/** (x, y) moved, if it must be, to where a pair of dice lying along side is all in view:
	 * under the pills and the news, over the dock, inside both edges. */
	function inView(goal: Cam, x: number, y: number, side: [number, number]): [number, number] {
		const { width: w, height: h } = size.current;
		if (!w || !h) return [x, y];
		place(probe, goal, w, h, focusY);
		const at = (px: number, py: number): [number, number] => {
			seen.set(wx(px), 0, wz(py)).project(probe);
			return [((seen.x + 1) / 2) * w, ((1 - seen.y) / 2) * h];
		};
		const [sx, sy] = at(x, y);
		const [ex, ey] = at(x + side[0] * 40, y + side[1] * 40);
		const die = DIE * 0.75 * goal.z;
		const [mx, my] = [Math.abs(ex - sx) + die + 6, Math.abs(ey - sy) + die];
		const within = (v: number, lo: number, hi: number) => (lo > hi ? (lo + hi) / 2 : Math.max(lo, Math.min(hi, v)));
		const [nx, ny] = [within(sx, mx, w - mx), within(sy, (h > 340 ? 108 : 78) + my, h - 16 - my)];
		if (nx === sx && ny === sy) return [x, y];
		return pick(probe, nx, ny, w, h) ?? [x, y];
	}
	/** The dice fly in from the viewer's side, bounce twice and land on the server's
	 * values near where the camera is heading, within PACE.roll; then they go back to the
	 * map. */
	function throwDice(values: number[]) {
		const goal = aim();
		const r = (goal.rot * Math.PI) / 180;
		const toward: [number, number] = [Math.sin(r), Math.cos(r)]; // from the board toward the eye
		let [lx, ly] = [goal.cx, goal.cy];
		let side: [number, number] = [toward[1], -toward[0]]; // across the throw
		if (!onMap(lx, ly)) {
			// From a space on the ring: just inside the map on that side, past the
			// constructions, the pair lying along the ring (on screen, near the pawn).
			const [lo, hi] = [CENTER_AT, CENTER_AT + CENTER_SIZE];
			const nx = lx < lo ? 1 : lx > hi ? -1 : 0;
			const ny = ly < lo ? 1 : ly > hi ? -1 : 0;
			if (nx) lx = nx > 0 ? lo + 32 : hi - 32;
			if (ny) ly = ny > 0 ? lo + 32 : hi - 32;
			const n = Math.hypot(nx, ny) || 1;
			// The first die on the left as seen from the eye, as the dock reads them.
			const flip = -ny * side[0] + nx * side[1] < 0 ? -1 : 1;
			side = [(flip * -ny) / n, (flip * nx) / n];
		}
		[lx, ly] = inView(goal, lx, ly, side);
		dieObjs.forEach((d, k) => {
			stop(d.anim);
			const v = values[k] || 1;
			const yaw = r + (Math.random() - 0.5) * 0.9;
			const final = showing(v, yaw);
			if (reduced) {
				setDie(k, ...restAt(k), DIE / 2, showing(v, 0));
				return;
			}
			const off = (k ? 1 : -1) * 30 + (Math.random() - 0.5) * 12;
			const L: [number, number] = [lx + side[0] * off, ly + side[1] * off + (Math.random() - 0.5) * 10];
			const from: [number, number] = [L[0] + toward[0] * 300, L[1] + toward[1] * 300];
			// Rolling away from the eye: the spin's axis lies across the throw.
			const axis = new Vector3(-toward[1], 0, toward[0]).add(new Vector3(Math.random() - 0.5, Math.random() - 0.5, Math.random() - 0.5).multiplyScalar(0.6)).normalize();
			const spin = Math.PI * 2 * (1.6 + Math.random() * 0.8);
			let landed = false;
			const spinQ = new Quaternion();
			d.anim = animate(
				860,
				(t) => {
					// Ground progress and height: a long fall, a bounce, a hop, a short slide.
					let u: number;
					let h: number;
					if (t < 0.48) {
						const s = t / 0.48;
						u = 0.78 * s;
						h = 230 * (1 - s * s) + 60 * 4 * s * (1 - s);
					} else if (t < 0.75) {
						const s = (t - 0.48) / 0.27;
						u = 0.78 + 0.17 * s;
						h = 36 * 4 * s * (1 - s);
						if (!landed) {
							landed = true;
							ondie?.(k);
						}
					} else if (t < 0.88) {
						const s = (t - 0.75) / 0.13;
						u = 0.95 + 0.045 * s;
						h = 9 * 4 * s * (1 - s);
					} else {
						u = 0.995 + 0.005 * ((t - 0.88) / 0.12);
						h = 0;
					}
					const left = Math.pow(1 - Math.min(1, t / 0.92), 2.2);
					spinQ.setFromAxisAngle(axis, spin * left);
					const lift = 9 * Math.min(1, left * 6);
					setDie(k, from[0] + (L[0] - from[0]) * u, from[1] + (L[1] - from[1]) * u, DIE / 2 + h + lift, spinQ.multiply(final));
				},
				() => {
					// Read, then home to the map.
					const [hx, hy] = restAt(k);
					const home = showing(v, (k ? -8 : 6) * (Math.PI / 180));
					const q = new Quaternion();
					d.anim = animate(
						560,
						(t) => {
							const e = ease(t);
							q.slerpQuaternions(final, home, e);
							setDie(k, L[0] + (hx - L[0]) * e, L[1] + (hy - L[1]) * e, DIE / 2 + 110 * 4 * e * (1 - e), q);
						},
						undefined,
						PACE.roll - 860 - k * 90
					);
				},
				k * 90
			);
		});
	}

	// ---------- pawns ----------
	const figureGeo = keep(new PlaneGeometry(FIGURE.w, FIGURE.h).translate(0, FIGURE.h / 2 - FIGURE.pad, 0));
	const baseGeo = keep(flat(new PlaneGeometry(48, 48)));
	const figureMats = new Map<string, MeshBasicMaterial>();
	const baseMats = new Map<string, MeshBasicMaterial>();
	function figureMat(char: string) {
		let m = figureMats.get(char);
		if (!m) {
			const mat = keep(new MeshBasicMaterial({ transparent: false, alphaTest: 0.5, alphaToCoverage: true, side: DoubleSide, visible: false }));
			paintFigure(char).then((c) => {
				mat.map = tex(c);
				mat.visible = true;
				mat.needsUpdate = true;
				invalidate();
			});
			figureMats.set(char, (m = mat));
		}
		return m;
	}
	function baseMat(color: string) {
		let m = baseMats.get(color);
		if (!m) baseMats.set(color, (m = keep(new MeshBasicMaterial({ map: tex(paintBase(color)), transparent: true, depthWrite: false }))));
		return m;
	}
	type Pawn = { group: Group; fig: Mesh; base: Mesh; x: number; y: number; spot: number; anim: Anim | null; char: string; color: string };
	const pawns = new Map<string, Pawn>();
	const ringMat = keep(new MeshBasicMaterial({ color: '#f2c230', transparent: true, opacity: 0.7, depthWrite: false }));
	const turnRing = new Mesh(keep(flat(new RingGeometry(27, 30.5, 48))), ringMat);
	turnRing.position.y = 0.8;
	const lean = () => Math.max(cam.tilt, PAWN_LEAN);
	/** The figures stand up toward the eye, never leaning back further than PAWN_LEAN. */
	function faceCamera() {
		const e = (lean() * Math.PI) / 180;
		const r = (cam.rot * Math.PI) / 180;
		for (const p of pawns.values()) p.fig.rotation.set(-(Math.PI / 2 - e), r, 0, 'YXZ');
	}
	$effect(() => {
		const seen = new Set<string>();
		let changed = false;
		match.players.forEach((pl, k) => {
			if (pl.out) return;
			seen.add(pl.id);
			const spot = at[pl.id] ?? pl.at;
			const color = colors[pl.id] ?? '#f2c230';
			let p = pawns.get(pl.id);
			if (!p) {
				const group = new Group();
				const base = new Mesh(baseGeo, baseMat(color));
				base.position.y = 0.6;
				base.renderOrder = 1;
				const fig = new Mesh(figureGeo, figureMat(pl.char));
				fig.position.y = 2;
				group.add(base, fig);
				const [x, y] = pawnAt(spot, k, match.players.length, mySeat);
				put(group, x, y);
				root.add(group);
				p = { group, fig, base, x, y, spot, anim: null, char: pl.char, color };
				pawns.set(pl.id, p);
				untrack(faceCamera);
				changed = true;
			}
			if (p.char !== pl.char) {
				p.char = pl.char;
				p.fig.material = figureMat(pl.char);
				changed = true;
			}
			if (p.color !== color) {
				p.color = color;
				p.base.material = baseMat(color);
				changed = true;
			}
			const [tx, ty] = pawnAt(spot, k, match.players.length, mySeat);
			if (tx !== p.x || ty !== p.y) hop(p, tx, ty, spot !== p.spot);
			p.spot = spot;
		});
		for (const [id, p] of pawns) {
			if (seen.has(id)) continue;
			root.remove(p.group);
			pawns.delete(id);
			changed = true;
		}
		if (changed) invalidate();
	});
	/** A small jump to (x, y), as the CSS pawn's hop; a long way is a higher leap. */
	function hop(p: Pawn, x: number, y: number, jump: boolean) {
		stop(p.anim);
		const [x0, y0] = [p.x, p.y];
		[p.x, p.y] = [x, y];
		const dist = Math.hypot(x - x0, y - y0);
		const high = jump ? 30 + Math.min(dist, 500) * 0.09 : 4;
		p.anim = animate(jump ? 300 : 220, (k) => {
			const e = ease(k);
			put(p.group, x0 + (x - x0) * e, y0 + (y - y0) * e, high * 4 * k * (1 - k));
			// A lean into the jump, and a little squash when it lands.
			p.fig.rotation.z = jump ? Math.sin(k * Math.PI * 2) * -0.1 : 0;
			const sq = k > 0.8 ? 1 - Math.sin(((k - 0.8) / 0.2) * Math.PI) * 0.12 : 1;
			p.fig.scale.set(2 - sq, sq, 1);
		});
	}
	// The ring around whoever plays now: it pulses a few times, then stays lit.
	let ringAnim: Anim | null = null;
	$effect(() => {
		const p = pawns.get(match.turn);
		const over = match.phase === 'over' || match.phase === 'pick';
		if (p && !over && turnRing.parent === p.group) return;
		turnRing.removeFromParent();
		if (!p || over) return invalidate();
		p.group.add(turnRing);
		stop(ringAnim);
		ringAnim = animate(4200, (k) => {
			const c = (k * 3) % 1;
			const s = k >= 1 ? 1 : 0.7 + 0.45 * c;
			turnRing.scale.set(s, 1, s);
			ringMat.opacity = k >= 1 ? 0.7 : 0.9 * (1 - c);
		});
	});

	// The photo bubbles follow the pawns' heads on every frame drawn.
	const head = new Vector3();
	const side = new Vector3();
	const camRight = new Vector3();
	const zs = new Map<HTMLElement, string>();
	useTask(
		() => {
			const { width, height } = size.current;
			camRight.setFromMatrixColumn(camera.matrixWorld, 0);
			for (const [id, p] of pawns) {
				const el = bubbles[id];
				if (!el) continue;
				p.group.updateMatrixWorld();
				head.set(0, 50 - 6, 0);
				p.fig.localToWorld(head);
				side.copy(head).addScaledVector(camRight, 10);
				head.project(camera);
				side.project(camera);
				const x = ((head.x + 1) / 2) * width;
				const y = ((1 - head.y) / 2) * height;
				const perUnit = (Math.abs(side.x - head.x) / 2) * width * 0.1;
				const k = Math.max(0.3, Math.min(1.15, (28 * perUnit) / 44));
				el.style.transform = `translate3d(${x.toFixed(1)}px,${y.toFixed(1)}px,0) translate(-50%,-100%) scale(${k.toFixed(3)})`;
				const z = String(Math.round((1 - head.z) * 1e5));
				if (zs.get(el) !== z) {
					el.style.zIndex = z;
					zs.set(el, z);
				}
			}
		},
		{ stage: renderStage, autoInvalidate: false }
	);

	// ---------- constructions ----------
	type Built = { mesh: Mesh; shadow: number[]; key: string };
	const built = new Map<number, Built>();
	const buildingGeos = new Map<string, BufferGeometry>();
	const buildingShadows: Mesh<BufferGeometry, MeshBasicMaterial> = new Mesh(new PlaneGeometry(0, 0), blobMat);
	root.add(buildingShadows);
	let firstBuild = true;
	$effect(() => {
		let changed = false;
		match.board.forEach((sp, i) => {
			const level = sp.kind === 'prop' ? match.level[i] : 0;
			const color = match.owner[i] ? (colors[match.owner[i]] ?? '#f2c230') : '#f2c230';
			const key = level ? `${level}:${color}:${!!sp.river}` : '';
			const had = built.get(i);
			if ((had?.key ?? '') === key) return;
			changed = true;
			if (had) {
				root.remove(had.mesh);
				built.delete(i);
			}
			if (!level) return;
			let geo = buildingGeos.get(key);
			if (!geo) buildingGeos.set(key, (geo = keep(building(level, color, !!sp.river))));
			const mesh = new Mesh(geo, solid);
			const [bx, by] = buildingAt(i, level);
			put(mesh, bx, by);
			const [w, d] = FOOT[level];
			root.add(mesh);
			built.set(i, { mesh, shadow: [wx(bx + w / 2 + 3), wz(by + d / 2 + 2), w * 1.7, d * 1.7], key });
			// A new construction pops up from the ground.
			if (!firstBuild) {
				mesh.scale.set(1, 0.05, 1);
				animate(380, (k) => mesh.scale.set(1, Math.max(0.05, back(k)), 1));
			}
		});
		firstBuild = false;
		if (!changed) return;
		buildingShadows.geometry.dispose();
		buildingShadows.geometry = blobs([...built.values()].map((b) => b.shadow), 0.7);
		invalidate();
	});

	// ---------- coins for rent ----------
	const coinGeo = keep(coin());
	const coinMat = keep(new MeshLambertMaterial({ color: new Color('#f2c230'), emissive: new Color('#5a3d00') }));
	/** Coins fly from one pawn to another (rent paid). */
	export function coins(from: string, to: string) {
		const a = pawns.get(from);
		const b = pawns.get(to);
		if (!a || !b || reduced) return;
		for (let n = 0; n < 6; n++) {
			const m = new Mesh(coinGeo, coinMat);
			m.visible = false;
			root.add(m);
			const tilt = Math.random() * Math.PI;
			animate(
				620,
				(k) => {
					m.visible = true;
					const e = ease(k);
					put(m, a.x + (b.x - a.x) * e, a.y + (b.y - a.y) * e, 34 + 90 * 4 * k * (1 - k));
					m.rotation.set(tilt + k * 9, 0, k * 6);
				},
				() => root.remove(m),
				n * 60
			);
		}
	}

	onDestroy(() => {
		anims = [];
		buildingShadows.geometry.dispose();
		for (const x of owned) x.dispose();
		scene.remove(root);
		root.clear();
	});
</script>
