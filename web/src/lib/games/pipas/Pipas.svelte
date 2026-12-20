<script lang="ts">
	// A match of Céu de Pipas. Everything shown comes from the server's view for this player;
	// this file never decides a rule. It keeps the play being put together (draft.ts), gives
	// every kite its place (layout.ts) and acts out what happens, one move at a time.
	//
	// Every kite in sight is one element that lives as long as it is in sight: moving it from
	// the hand to the sky is only giving it another place, and the browser flies it there.
	import { onDestroy, onMount, tick, untrack } from 'svelte';
	import { backOut } from 'svelte/easing';
	import { fade, fly, scale } from 'svelte/transition';
	import { api, ApiError, type Room, type RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import { dialog } from '$lib/dialog';
	import { feel, haptic, ms, reducedMotion, richGraphics, saveFeel } from '$lib/feel.svelte';
	import Basket from './art/Basket.svelte';
	import { cssVars, paletteAt, type Palette } from './art/day';
	import { makeFx, type Fx } from './art/fx';
	import Rooftops from './art/Rooftops.svelte';
	import { paintSky, type Sky } from './art/sky';
	import Strings from './art/Strings.svelte';
	import { check, flies, isDraft, locked, move, rebase, startDraft, toAction, welcome, type Draft, type Group, type Target } from './draft';
	import End from './End.svelte';
	import Flight, { type Flyer } from './Flight.svelte';
	import Intro from './Intro.svelte';
	import Kite from './Kite.svelte';
	import { geometry, handSpots, nearest, packSky, rename, seatSpot, type Box, type Pack, type Spot, type Wants } from './layout';
	import Reference from './Reference.svelte';
	import { arrange, couldBe, lineWith } from './sets';
	import * as sfx from './sfx';
	import './theme.css';
	import Tip from './Tip.svelte';
	import { markSeen, seenTips, setTipsOff, tips, tipsOff, type Tip as TipT } from './tips';
	import Title from './Title.svelte';
	import { kites, suitInfo, suits, theTile, tileName, VARAL_SIZE, type Face, type GameEvent, type MatchView, type SetView, type Tile } from './types';

	let {
		room,
		match,
		me,
		isHost,
		onroom,
		onchat,
		onleave,
		unread = 0,
		onplayer
	}: {
		room: Room;
		match: MatchView;
		me: string;
		isHost: boolean;
		onroom: (r: Room) => void;
		onchat: () => void;
		onleave: () => void;
		unread?: number;
		onplayer?: (userId: string) => void;
	} = $props();

	const people = $derived(Object.fromEntries(room.players.map((p) => [p.id, p])) as Record<string, RoomPlayer>);
	const first = (id?: string) => (people[id ?? '']?.name ?? 'Alguém').split(' ')[0];
	const Name = (id?: string) => (id === me ? 'Você' : first(id));
	const who = (id: string) => people[id] ?? { id, name: '?', avatar_url: '' };

	// ---- The stage ----
	let W = $state(0);
	let H = $state(0);
	let safe = $state({ top: 0, bottom: 0, left: 0, right: 0 });
	let stage = $state<HTMLElement>();
	let skyCanvas = $state<HTMLCanvasElement>();
	let fxCanvas = $state<HTMLCanvasElement>();
	let sky: Sky | null = null;
	let fx = $state.raw<Fx | null>(null);
	const rich = richGraphics();
	let light = $state.raw<Palette>(paletteAt(untrack(() => match.day)));

	// ---- The match, as last heard from the server ----
	// An answer that took long on the way may come after newer news: the newest is what counts.
	const lastSeq = (v: MatchView) => v.events[v.events.length - 1]?.seq ?? 0;
	let newest = untrack(() => match);
	const live = $derived(lastSeq(match) < lastSeq(newest) ? newest : (newest = match));

	// ---- What is on the screen: a view of the match, and my play over it ----
	let view = $state.raw<MatchView>(untrack(() => match));
	const iFly = (v: MatchView) => v.players.find((p) => p.id === me)?.flying ?? false;
	let base = $state.raw<Draft>(untrack(() => startDraft(view, iFly(view))));
	let draft = $state.raw<Draft>(untrack(() => base));
	let undo = $state.raw<Draft[]>([]);
	let picked = $state.raw<number[]>([]);
	let peg = $state<number | null>(null);
	let byNumber = $state(false);

	const over = $derived(view.phase === 'over');
	const myTurn = $derived(!over && view.turn === me);
	const can = $derived(new Set(view.me.can));
	const chk = $derived(check(draft, base, view.options.takeoff));
	const others = $derived.by(() => {
		const at = view.players.findIndex((p) => p.id === me);
		return at < 0 ? view.players : [...view.players.slice(at + 1), ...view.players.slice(0, at)];
	});

	// ---- Places ----
	// The panel keeps its size while a play is put together, so nothing jumps around.
	const geo = $derived(geometry(W, H, safe, Math.max(1, base.hand.length), view.options.varal ? VARAL_SIZE : 0));
	const K = $derived(geo.wide ? 60 : 50); // the size kites are drawn at, before scaling
	const hand = $derived(
		[...draft.hand].sort((a, b) => {
			const [x, y] = [a, b].map((t) => (t.s === 'wind' ? 999 : byNumber ? t.n * 10 + suits.indexOf(t.s) : suits.indexOf(t.s) * 20 + t.n));
			return x - y || a.id - b.id;
		})
	);
	let packed: Pack | undefined;
	// A run that flew away keeps its place until it is gone, so nothing slides under it.
	let holes = $state.raw<Wants[]>([]);
	const pack = $derived.by(() => {
		const sets: Wants[] = draft.groups.map((g) => ({
			key: g.key,
			n: g.tiles.length,
			run: g.line ? g.line.kind === 'run' : couldBe(g.tiles) === 'run',
			ride: !!g.ride || (myTurn && flies(g, draft))
		}));
		return (packed = packSky([...sets, ...holes], geo.sky, geo.most, packed));
	});

	interface Entry {
		from: string;
		delay: number;
		flip?: boolean;
	}
	// The very start: everyone gets their kites from the basket.
	const dealing = untrack(() => view.turn_no <= 1 && !view.events.length && !reducedMotion);
	const deal = untrack((): Record<number, Entry> => {
		const out: Record<number, Entry> = {};
		if (!dealing) return out;
		hand.forEach((t, i) => (out[t.id] = { from: 'basket', delay: 250 + i * 60, flip: true }));
		view.varal.forEach((t, i) => (out[t.id] = { from: 'basket', delay: 400 + hand.length * 60 + i * 110, flip: true }));
		return out;
	});
	// How kites that just came into sight got there, and where the ones that left are going.
	let entries = $state.raw<Record<number, Entry>>(deal);
	let leaving = $state.raw<{ tile: Tile; to: string }[]>([]);
	let ghosts = $state.raw<{ key: number; from: string; to: string; delay: number }[]>([]);
	let flights = $state.raw<{ key: string; kites: Flyer[]; wait: number }[]>([]);
	let recent = $state.raw(new Set<number>());

	/** The places kites come from and go to: "basket", or "seat:" and a player. */
	function place(at: string): Spot {
		if (!at.startsWith('seat:')) return { x: geo.basket.x + geo.basket.w / 2, y: geo.basket.y + geo.basket.h * 0.3, k: geo.basket.w * 0.4 };
		const i = others.findIndex((p) => p.id === at.slice(5));
		if (i >= 0) return seatSpot(i, others.length, geo.seats);
		return { x: W / 2, y: geo.hand.y + geo.hand.h / 2, k: geo.grid.k };
	}

	interface Actor extends Spot {
		tile: Tile;
		at: 'hand' | 'sky' | 'ride' | 'varal' | 'gone';
		z: number;
		face?: Face;
		group?: string;
		from?: Spot;
		delay: number;
		flip: boolean;
		/** Which set it belongs to, so a set sways as one, and its place in it. */
		beat: number;
		step: number;
	}
	const actors = $derived.by((): Actor[] => {
		if (!W || !H) return [];
		const out: Actor[] = [];
		const add = (tile: Tile, at: Actor['at'], spot: Spot, z: number, more: Partial<Actor> = {}) => {
			const e = entries[tile.id];
			out.push({ ...spot, tile, at, z, from: e && place(e.from), delay: e?.delay ?? 0, flip: !!e?.flip, beat: 0, step: 0, ...more });
		};
		const spots = handSpots(hand.length, geo.hand, geo.grid);
		hand.forEach((t, i) => add(t, 'hand', spots[i], 10, { step: i }));
		draft.groups.forEach((g, beat) => {
			const p = pack.at.get(g.key);
			if (!p) return;
			g.tiles.forEach((t, i) => add(t, 'sky', p.spots[i], 6, { group: g.key, beat, step: i, face: t.s === 'wind' ? g.line?.faces[i] : undefined }));
			if (g.ride && p.ride) add(g.ride, 'ride', p.ride, 6, { group: g.key, beat, step: g.tiles.length });
		});
		view.varal.forEach((t, i) => geo.pegs[i] && add(t, 'varal', geo.pegs[i], 6, { beat: i }));
		for (const l of leaving) add(l.tile, 'gone', place(l.to), 20);
		// In the order of their ids, which never changes: an element that moves in the page
		// would forget where it was flying from.
		return out.sort((a, b) => a.tile.id - b.tile.id);
	});
	const groupOf = (key?: string) => draft.groups.find((g) => g.key === key);

	// ---- Talking to the server ----
	let busy = $state(false);
	let gone = false;
	async function act(action: Record<string, unknown>, quiet = false): Promise<boolean> {
		if (!quiet) busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, action));
			return true;
		} catch (err) {
			if (!quiet) refuse(err instanceof ApiError ? err.message : 'Sem conexão. Tente de novo.');
			return false;
		} finally {
			if (!quiet) busy = false;
		}
	}
	async function stop() {
		sheet = null;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			refuse(err instanceof ApiError ? err.message : 'Sem conexão. Tente de novo.');
		}
	}

	// ---- What people are told ----
	let toast = $state('');
	let toastTimer: ReturnType<typeof setTimeout> | undefined;
	function say(text: string, long = 2600) {
		toast = text;
		clearTimeout(toastTimer);
		toastTimer = setTimeout(() => (toast = ''), long);
	}
	let shaken = $state('');
	function refuse(text: string, key = 'main') {
		if (text) say(text);
		sfx.no();
		haptic('warning');
		shaken = '';
		void tick().then(() => (shaken = key));
		setTimeout(() => (shaken = ''), 500);
	}
	let news = $state('');
	let newsTimer: ReturnType<typeof setTimeout> | undefined;
	let bubbles = $state.raw<{ key: number; player: string; text: string }[]>([]);
	let banner = $state.raw<{ key: number; text: string; small: string } | null>(null);
	let bannerTimer: ReturnType<typeof setTimeout> | undefined;

	function eventText(e: GameEvent): string {
		const P = Name(e.player);
		switch (e.type) {
			case 'play':
				if (e.takeoff) return `${P} decolou com ${e.points} pontos!`;
				if (e.flights?.length) return e.flights.length > 1 ? `${P} fez ${e.flights.length} rabiolas voarem!` : `${P} fez uma rabiola voar!`;
				return `${P} soltou ${kites(e.placed?.length ?? 0)}`;
			case 'draw':
				if (e.late) return `Tempo esgotado: ${e.player === me ? 'você' : P} puxou uma`;
				return e.from === 'varal' && e.tile ? `${P} pegou ${theTile(e.tile)}` : `${P} puxou do cesto`;
			case 'pass':
				return `${P} passou a vez`;
			case 'win':
				return `${P} soltou a última pipa!`;
			case 'calm':
				return 'O vento parou: ninguém tem mais o que soltar';
		}
	}
	function tell(e: GameEvent) {
		news = eventText(e);
		clearTimeout(newsTimer);
		newsTimer = setTimeout(() => (news = ''), 3600);
		if (!e.player || e.player === me || e.type === 'win' || e.type === 'calm') return;
		const text = e.type === 'play' ? `−${(e.placed?.length ?? 0) + (e.rides?.length ?? 0)}` : e.type === 'draw' ? '+1' : 'passou';
		const b = { key: e.seq, player: e.player, text };
		bubbles = [...bubbles, b];
		setTimeout(() => (bubbles = bubbles.filter((x) => x !== b)), 1700);
	}
	/** Sets that just got complete (or "hand", when the turn comes): a wave runs through them. */
	let joy = $state.raw(new Set<string>());
	let joyTimer: ReturnType<typeof setTimeout> | undefined;
	function cheer(keys: string[], after = 0) {
		clearTimeout(joyTimer);
		joyTimer = setTimeout(() => {
			joy = new Set(keys);
			joyTimer = setTimeout(() => (joy = new Set()), 1100);
		}, after);
	}
	let bump = $state(false);
	function shout(text: string, small = '') {
		banner = { key: Math.random(), text, small };
		clearTimeout(bannerTimer);
		bannerTimer = setTimeout(() => (banner = null), 1700);
	}

	// ---- The director: one change of the match at a time, acted out ----
	const wait = (n: number) => new Promise<void>((done) => setTimeout(done, reducedMotion || document.hidden ? 0 : n));
	const idsOf = (d: Draft) => d.groups.map((g) => ({ key: g.key, ids: g.tiles.map((t) => t.id) }));
	let shown = untrack(() => lastSeq(match));
	let queue: MatchView[] = [];
	let playing = false;
	let ended = $state(untrack(() => match.phase === 'over'));

	$effect(() => {
		queue.push(live);
		untrack(() => void direct());
	});
	async function direct() {
		if (playing) return;
		playing = true;
		while (queue.length && !gone) {
			// Too far behind (the phone was asleep): go straight to the last one.
			const m = queue.length > 2 ? queue.splice(0).pop()! : queue.shift()!;
			try {
				await show(m);
			} catch (err) {
				// Whatever went wrong acting it out, the match goes on.
				console.error(err);
				put(m, {});
				ended = m.phase === 'over';
			}
		}
		playing = false;
	}

	/** Puts a view on the screen. Kites in `into` come from somewhere in particular. */
	function put(v: MatchView, into: Record<number, Entry>, rides: Record<string, Tile> = {}) {
		const old = idsOf(draft);
		const fresh = startDraft(v, iFly(v));
		fresh.groups = fresh.groups.map((g) => (rides[g.key] ? { ...g, ride: rides[g.key] } : g));
		if (packed) packed = rename(packed, old, idsOf(fresh));
		entries = into;
		view = v;
		base = draft = fresh;
		undo = [];
		peg = null;
	}

	async function show(m: MatchView) {
		const events = m.events.filter((e) => e.seq > shown);
		if (!events.length && m.turn_no === view.turn_no && m.phase === view.phase) {
			// Nothing happened in the match: someone came back, or the room changed.
			if (m.deadline !== view.deadline) view = { ...view, deadline: m.deadline, clock: m.clock };
			return;
		}
		shown = lastSeq(m);
		const play = events.findLast((e) => e.type === 'play');
		const draw = events.findLast((e) => e.type === 'draw');
		const mine = play?.player === me;
		const planned = !mine && undo.length > 0 ? draft : null;
		const wasMine = view.turn === me;
		const on = new Set(actors.map((a) => a.tile.id));

		const into: Record<number, Entry> = {};
		let last = 0;
		for (const id of [...(play?.placed ?? []), ...(play?.rides ?? []).map((t) => t.id)]) if (!on.has(id)) into[id] = { from: `seat:${play?.player}`, delay: (last += 95) - 95 };
		for (const t of m.varal) if (!on.has(t.id)) into[t.id] = { from: 'basket', delay: 340, flip: true };
		const drawn = m.me.hand.filter((t) => !on.has(t.id));
		for (const t of drawn) into[t.id] = { from: 'basket', delay: 40, flip: true };

		for (const e of events) if (e.type !== 'win' && e.type !== 'calm') tell(e);

		const runs = (play?.flights ?? []).map((tiles, i): SetView => {
			const line = arrange(tiles)!;
			return { id: -(play!.seq * 10 + i), kind: 'run', tiles: line.tiles, faces: line.faces };
		});
		if (play && runs.length) {
			// A long run first gets its last kites, and only then leaves.
			const whole = (s: SetView) => draft.groups.some((g) => g.tiles.length === s.tiles.length && s.tiles.every((t) => g.tiles.some((x) => x.id === t.id)));
			if (!runs.every(whole)) {
				const rides = Object.fromEntries((play.rides ?? []).map((t, i) => [`s${runs[i].id}`, t]));
				put({ ...m, sky: [...m.sky, ...runs], phase: 'turn', turn: play.player!, deadline: undefined, me: { ...m.me, can: [] } }, into, rides);
				launchSound(play, into);
				await wait(520 + last);
				if (gone) return;
			}
			release(runs);
			put(m, into);
			sfx.fly();
			haptic('success');
			const many = runs.reduce((n, r) => n + r.tiles.length, play.rides?.length ?? 0);
			setTimeout(() => !gone && shout(runs.length > 1 ? 'Voaram!' : 'Voou!', `${kites(many)} ganharam o céu`), ms(1250));
			wind(1.4);
		} else {
			if (draw && draw.player !== me) sendOff(draw);
			put(m, into);
			if (play) {
				launchSound(play, into);
				wind(play.takeoff ? 1.2 : 0.7);
				if (play.takeoff) {
					shout(mine ? 'Decolou!' : `${first(play.player)} decolou!`, `${play.points} pontos`);
					sfx.takeoff();
					haptic('success');
				}
			} else {
				sfx.paper();
				wind(0.3);
			}
		}
		if (draw) {
			bump = false;
			void tick().then(() => (bump = true));
			setTimeout(() => (bump = false), 520);
		}
		if (play) cheer(draft.groups.filter((g) => g.tiles.some((t) => play.placed?.includes(t.id))).map((g) => g.key), mine ? 0 : last + 420);
		sky?.day(m.day);
		recent = new Set(play && !mine ? play.placed : drawn.map((t) => t.id));

		if (planned) {
			const r = rebase(planned, base);
			if (r.draft !== base) {
				undo = [base];
				draft = r.draft;
			}
			if (r.lost) say('O céu mudou: parte do seu plano voltou para a mão.', 3200);
		}
		const here = new Set([...m.me.hand, ...m.sky.flatMap((s) => s.tiles)].map((t) => t.id));
		picked = mine ? [] : picked.filter((id) => here.has(id));

		const done = m.phase === 'over';
		await wait(runs.length ? 2300 + runs.length * 200 : play ? 320 + last : 420);
		if (gone) return;
		if (!done && m.turn === me && !wasMine) {
			sfx.turn();
			haptic('select');
			cheer(['hand']);
		}
		if (done) {
			await wait(900);
			if (gone) return;
			ended = true;
			tell(events[events.length - 1]);
			if (m.winner === me) haptic('success');
			sfx.win();
			party();
		}
		// They have landed: from now on they move like all the others.
		setTimeout(() => entries === into && (entries = {}), 700);
	}

	/** The notes of the kites going up, each when it gets there, and their tails. */
	function launchSound(play: GameEvent, into: Record<number, Entry>) {
		const all = draft.groups.flatMap((g) => g.tiles.map((t, i) => ({ t, n: g.line?.faces[i].n ?? t.n })));
		const up = all.filter((x) => play.placed?.includes(x.t.id));
		up.forEach(({ t, n }, i) => sfx.land(t.s, n, play.player === me ? i * 0.05 : (into[t.id]?.delay ?? 0) / 1000 + 0.36));
		if (!reducedMotion) void tick().then(() => up.slice(0, rich ? 10 : 4).forEach(({ t }) => tail(t, (into[t.id]?.delay ?? 0) + 640)));
	}
	function tail(t: Tile, long: number) {
		const el = stage?.querySelector<HTMLElement>(`[data-id="${t.id}"]`);
		if (!el || !stage) return;
		const until = performance.now() + long;
		const at = stage.getBoundingClientRect();
		fx?.ribbon(() => {
			if (performance.now() > until || !el.isConnected) return null;
			const r = el.getBoundingClientRect();
			return { x: r.left - at.left + r.width / 2, y: r.top - at.top + r.height * 0.8, k: r.width };
		}, suitInfo[t.s].paper);
	}
	/** These runs leave the sky, starting from where they are now. */
	function release(runs: SetView[]) {
		if (reducedMotion || document.hidden) return;
		const left: Wants[] = [];
		const now = runs.map((s, i) => {
			const g = draft.groups.find((x) => x.tiles.some((t) => t.id === s.tiles[0].id));
			const p = g && pack.at.get(g.key);
			if (!g || !p) return null;
			const list: Flyer[] = g.tiles.map((tile, j) => ({ tile, face: tile.s === 'wind' ? g.line?.faces[j] : undefined, ...p.spots[j] }));
			if (g.ride && p.ride) list.push({ tile: g.ride, ...p.ride });
			left.push({ key: g.key, n: g.tiles.length, run: true, ride: !!p.ride });
			return { key: `f${s.id}`, kites: list, wait: i * 420 };
		});
		flights = [...flights, ...now.filter((f) => !!f)];
		holes = left;
		setTimeout(() => holes === left && (holes = []), 900 + runs.length * 420);
	}
	/** Someone else draws: a folded kite goes to them, or the one they took from the line. */
	function sendOff(e: GameEvent) {
		const to = `seat:${e.player}`;
		if (e.from === 'varal' && e.tile) {
			const l = { tile: e.tile, to };
			leaving = [...leaving, l];
			setTimeout(() => (leaving = leaving.filter((x) => x !== l)), 620);
		} else ghost('basket', to);
	}
	let ghostKey = 0;
	function ghost(from: string, to: string, delay = 0) {
		if (reducedMotion || document.hidden) return;
		const g = { key: ++ghostKey, from, to, delay };
		ghosts = [...ghosts, g];
		setTimeout(() => (ghosts = ghosts.filter((x) => x !== g)), delay + 640);
	}
	let windy = $state(false);
	let windTimer: ReturnType<typeof setTimeout> | undefined;
	function wind(power: number) {
		sky?.gust(power);
		sfx.gust(power);
		fx?.gust(geo.sky.y, geo.roof - 20, power);
		windy = false;
		void tick().then(() => (windy = true));
		clearTimeout(windTimer);
		windTimer = setTimeout(() => (windy = false), 1700);
	}
	const papers = suits.map((s) => suitInfo[s].paper);
	function party() {
		for (let i = 0; i < 6; i++) setTimeout(() => !gone && fx?.burst(W * (0.12 + 0.76 * Math.random()), H * (0.1 + 0.2 * Math.random()), papers, 22, 1.1), i * 360);
		wind(1.2);
	}

	// The canvas for tails and gusts comes with the stage, once its size is known.
	$effect(() => {
		if (!fxCanvas) return;
		const made = makeFx(fxCanvas);
		fx = made;
		return () => made.destroy();
	});
	const nights = setInterval(() => light.stars > 0.6 && !document.hidden && Math.random() < 0.55 && fx?.star(), 8000);
	onMount(() => {
		if (skyCanvas) sky = paintSky(skyCanvas, { rich, horizon: () => H - geo.roof + (geo.short ? 70 : geo.wide ? 170 : 140), onlight: (p) => (light = p) });
		sky?.day(match.day, true);
		if (!dealing) return;
		others.forEach((p, i) => [0, 1, 2].forEach((j) => ghost('basket', `seat:${p.id}`, 250 + i * 60 + j * 240)));
		hand.forEach((t, i) => i % 2 || sfx.land(t.s, t.n, 0.55 + i * 0.06));
		wind(1);
		setTimeout(() => entries === deal && (entries = {}), 1500 + hand.length * 60);
	});
	onDestroy(() => {
		gone = true;
		sky?.destroy();
		clearInterval(clockTick);
		clearInterval(nights);
		for (const t of [toastTimer, newsTimer, bannerTimer, windTimer, joyTimer]) clearTimeout(t);
	});

	// ---- The clock: the server's time, whatever this phone's clock says ----
	let offset = $state(0);
	$effect(() => {
		offset = Date.parse(live.server_time) - Date.now();
	});
	let now = $state(Date.now());
	const clockTick = setInterval(() => (now = Date.now()), 250);
	const seconds = $derived(view.deadline ? Math.ceil(Math.max(0, Date.parse(view.deadline) - (now + offset)) / 1000) : 0);
	const hurry = $derived(!!view.deadline && seconds <= 10);
	// How much of the string had already burned when this turn came on the screen.
	const burned = $derived.by(() => {
		const d = view.deadline;
		return d ? untrack(() => view.clock - (Date.parse(d) - (Date.now() + offset)) / 1000) : 0;
	});
	$effect(() => {
		if (seconds > 0 && untrack(() => myTurn && hurry)) sfx.tick();
	});
	let sentFor = '';
	let askedAt = 0;
	$effect(() => {
		const d = live.deadline;
		if (!d || live.phase === 'over') return;
		const late = now + offset - Date.parse(d);
		if (late < 0) return;
		untrack(() => {
			// Time is up and my play is ready: it goes up by itself.
			if (myTurn && sentFor !== d && chk.dirty && !chk.no && !busy) {
				sentFor = d;
				void send();
			}
			// A moment later anyone can ask the server to move on; the player's own phone asks first.
			if (late > 1500 && now - askedAt > 5000) {
				askedAt = now;
				setTimeout(() => !gone && live.deadline === d && act({ type: 'resolve' }, true), live.turn === me ? 0 : 300 + Math.random() * 900);
			}
		});
	});

	// ---- Putting a play together ----
	function change(to: Target, ids = picked): boolean {
		const next = move(draft, ids, to);
		if (!isDraft(next)) {
			refuse(next.no, typeof to === 'object' ? ('group' in to ? to.group : to.ride) : to);
			return false;
		}
		const whole = new Set(draft.groups.filter((g) => g.line).map((g) => g.key));
		undo = [...undo, draft];
		draft = next;
		picked = [];
		peg = null;
		toast = '';
		recent = new Set();
		const good = next.groups.find((g) => g.line && g.tiles.some((t) => ids.includes(t.id)));
		const done = good && !whole.has(good.key);
		if (good) cheer([good.key], ms(300));
		if (done) sfx.line(good.line!.faces);
		else
			ids.forEach((id, i) => {
				const g = next.groups.find((x) => x.tiles.some((t) => t.id === id));
				const at = g?.tiles.findIndex((t) => t.id === id) ?? -1;
				if (g) sfx.land(g.tiles[at].s, g.line?.faces[at].n ?? g.tiles[at].n, i * 0.06);
				else if (!i) sfx.paper();
			});
		haptic(done ? 'select' : 'tap');
		return true;
	}
	function back() {
		if (!undo.length) return;
		draft = undo[undo.length - 1];
		undo = undo.slice(0, -1);
		picked = [];
		sfx.paper();
		haptic('tap');
	}

	/** The most obvious place for a kite of the hand: a set that takes it, or one with others of the hand. */
	function best(id: number) {
		const t = draft.hand.find((x) => x.id === id);
		if (!t) return;
		const homes = [...welcome(draft, [id])].map((key) => groupOf(key)!);
		const home = homes.sort((a, b) => Number(!!a.line) - Number(!!b.line) || b.tiles.length - a.tiles.length)[0];
		if (home) return void change({ group: home.key }, [id]);
		const ids = lineWith(draft.hand, t);
		if (ids) return void change('new', ids);
		const run = draft.groups.find((g) => flies(g, draft) && !g.ride);
		if (run) return void change({ ride: run.key }, [id]);
		refuse(draft.free ? 'Essa ainda não encaixa em lugar nenhum.' : 'Ela ainda não forma linha com as da sua mão.');
	}

	const GROUND = 'Para decolar, use só pipas da sua mão.';
	function tapTile(a: Actor, twice = false) {
		const id = a.tile.id;
		if (over || a.at === 'gone') return;
		if (a.at === 'varal') return tapPeg(a.tile);
		if (twice && a.at === 'hand') {
			picked = [];
			return best(id);
		}
		if (picked.includes(id)) {
			picked = picked.filter((x) => x !== id);
			sfx.paper();
			return;
		}
		const g = groupOf(a.group);
		if (g && picked.length) {
			if (a.at === 'ride') return void change({ ride: g.key });
			if (takes.has(g.key)) return void change({ group: g.key });
		}
		if (g && locked(g, draft)) return refuse(GROUND, g.key);
		peg = null;
		picked = [...picked, id];
		sfx.land(a.tile.s, a.face?.n ?? a.tile.n);
		haptic('tap');
	}
	function tapPeg(t: Tile) {
		if (!myTurn) return say('Na sua vez, você pode pegar uma pipa do varal.');
		if (chk.dirty) return say('Desfaça a jogada para pegar uma pipa.');
		picked = [];
		if (peg === t.id) return void draw(t.id);
		peg = t.id;
		sfx.land(t.s, t.n);
		haptic('tap');
	}
	function tapBasket() {
		if (!myTurn) return say(view.basket ? `${view.basket === 1 ? 'Resta 1 pipa' : `Restam ${view.basket} pipas`} no cesto.` : 'O cesto está vazio.');
		if (chk.dirty) return say('Desfaça a jogada para puxar uma pipa.');
		if (!view.basket) return refuse('O cesto está vazio.');
		if (peg) peg = null;
		else void draw();
	}
	function tapSky() {
		if (picked.length) change('new');
	}
	function tapHand() {
		const up = picked.filter((id) => !draft.hand.some((t) => t.id === id));
		if (up.length) change('hand', up);
		else picked = [];
	}

	async function send() {
		if (!busy && (await act(toAction(draft)))) haptic('success');
	}
	async function draw(tile?: number) {
		if (busy) return;
		haptic('tap');
		await act(tile === undefined ? { type: 'draw' } : { type: 'draw', tile });
	}

	const main = $derived.by((): { text: string; go?: () => void; gold?: boolean } => {
		if (over) return { text: 'Fim da partida' };
		if (!myTurn) return { text: `Vez de ${first(view.turn)}` };
		if (chk.dirty) {
			if (chk.no) return { text: chk.no };
			return { text: !draft.free && view.options.takeoff ? 'Decolar!' : chk.flights.length ? 'Soltar e voar!' : `Soltar ${kites(chk.placed)}`, go: send, gold: true };
		}
		if (can.has('pass')) return { text: 'Passar a vez', go: () => void act({ type: 'pass' }) };
		const t = view.varal.find((x) => x.id === peg);
		if (t) return { text: `Pegar ${theTile(t)}`, go: () => void draw(t.id) };
		if (!view.basket) return { text: 'Escolha uma pipa do varal' };
		return { text: 'Puxar do cesto', go: () => void draw() };
	});

	// ---- Fingers and mouse: taps, double taps and dragging, over the whole stage ----
	interface Press {
		x: number;
		y: number;
		hit: Actor | null;
		zone: 'sky' | 'hand' | 'basket' | '';
		touch: boolean;
		id: number;
	}
	let press: Press | null = null;
	let drag = $state.raw<{ ids: number[]; from: Actor['at'] } | null>(null);
	let dragAt = $state.raw({ x: 0, y: 0 });
	let aim = $state.raw<{ to: Target | null; key: string }>({ to: null, key: '' });
	let lastTap = { id: -1, at: -1000 };
	let handled = 0;

	const carried = $derived(drag?.ids ?? picked);
	const takes = $derived(welcome(draft, carried));
	const startsLine = $derived(carried.length > 0 && drag?.from !== 'varal' && isDraft(move(draft, carried, 'new')));

	const point = (e: PointerEvent) => {
		const r = stage!.getBoundingClientRect();
		return { x: e.clientX - r.left, y: e.clientY - r.top };
	};
	const inside = (b: Box, p: { x: number; y: number }, by = 0) => p.x >= b.x - by && p.x <= b.x + b.w + by && p.y >= b.y - by && p.y <= b.y + b.h + by;
	/** The free seat of a long run, when a point is on it. */
	const rideAt = (p: { x: number; y: number }) =>
		draft.groups.find((g) => {
			const r = pack.at.get(g.key)?.ride;
			return r && flies(g, draft) && Math.hypot(r.x - p.x, r.y - p.y) < Math.max(22, r.k * 0.6);
		});

	function down(e: PointerEvent) {
		if (!e.isPrimary || e.button !== 0 || over || !stage) return;
		const p = point(e);
		const touch = e.pointerType !== 'mouse';
		const zone = inside(geo.basket, p, 4) ? 'basket' : inside(geo.hand, p, 4) ? 'hand' : p.y < geo.roof || inside(geo.line, p, 12) ? 'sky' : '';
		// Small kites high in the sky are hard to hit: the closest one within a finger counts.
		const reach = zone === 'hand' ? geo.grid.cell * 0.75 : Math.max(touch ? 30 : 18, pack.k * 0.66);
		const none = zone === 'basket' || (startsLine && inside(geo.strip, p));
		press = { ...p, hit: none ? null : nearest(actors.filter((a) => a.at !== 'gone'), p.x, p.y, reach), zone, touch, id: e.pointerId };
	}
	function moveTo(e: PointerEvent) {
		if (!press || e.pointerId !== press.id) return;
		const p = point(e);
		if (!drag) {
			if (Math.hypot(p.x - press.x, p.y - press.y) < (press.touch ? 9 : 5)) return;
			const a = press.hit;
			const g = groupOf(a?.group);
			if (!a || (g && locked(g, draft)) || (a.at === 'varal' && (!myTurn || chk.dirty))) {
				if (g) refuse(GROUND, g.key);
				press = null;
				return;
			}
			picked = picked.includes(a.tile.id) ? picked : [a.tile.id];
			drag = { ids: picked, from: a.at };
			peg = null;
			haptic('select');
			sfx.paper();
		}
		// Above the finger, where it can be seen.
		dragAt = { x: p.x, y: p.y - (press.touch ? 34 : 0) };
		aim = target(dragAt, p);
	}
	function target(p: { x: number; y: number }, finger: { x: number; y: number }): typeof aim {
		if (finger.y > geo.roof - 6) return { to: 'hand', key: 'hand' };
		if (!drag || drag.from === 'varal') return { to: null, key: '' };
		const seat = rideAt(p);
		if (seat) return { to: { ride: seat.key }, key: seat.key };
		let near: { key: string; far: number } | null = null;
		for (const [key, b] of pack.at) {
			const far = Math.max(0, Math.abs(p.x - b.x) - b.w / 2) + Math.max(0, Math.abs(p.y - b.y) - b.h / 2);
			if (far <= Math.max(14, b.k * 0.5) && (!near || far < near.far)) near = { key, far };
		}
		if (near) return { to: { group: near.key }, key: takes.has(near.key) ? near.key : '' };
		return { to: 'new', key: 'new' };
	}
	function up(e: PointerEvent) {
		if (!press || e.pointerId !== press.id) return;
		const was = press;
		press = null;
		handled = performance.now();
		if (drag) {
			const { ids, from } = drag;
			const to = aim.to;
			drag = null;
			aim = { to: null, key: '' };
			if (from === 'varal') {
				picked = [];
				if (to === 'hand') void draw(ids[0]);
				return;
			}
			// Back where it came from: nothing to do.
			const same = to === 'hand' ? ids.every((id) => draft.hand.some((t) => t.id === id)) : !!to && typeof to === 'object' && 'group' in to && ids.every((id) => groupOf(to.group)?.tiles.some((t) => t.id === id));
			if (!to || same || !change(to, ids)) picked = [];
			return;
		}
		if (was.zone === 'basket') return tapBasket();
		const seat = picked.length ? rideAt(was) : undefined;
		if (seat) return void change({ ride: seat.key });
		// The kite may have moved since the finger went down.
		const a = actors.find((x) => x.tile.id === was.hit?.tile.id);
		if (a) {
			// When the fingers came up, not when a busy phone got around to it.
			const twice = lastTap.id === a.tile.id && e.timeStamp - lastTap.at < 380;
			lastTap = { id: a.tile.id, at: twice ? -1000 : e.timeStamp };
			tapTile(a, twice);
		} else if (was.zone === 'sky') tapSky();
		else if (was.zone === 'hand') tapHand();
	}
	function cancel() {
		press = null;
		if (drag) picked = [];
		drag = null;
		aim = { to: null, key: '' };
	}
	/** Keyboards and screen readers click without a pointer. */
	const byKey = (go: () => void) => () => {
		if (performance.now() - handled > 600) go();
	};

	// One stop for Tab; the arrow keys go to the next kite in that direction.
	let cursor = $state(-1);
	const tabStop = $derived(actors.some((a) => a.tile.id === cursor) ? cursor : (hand[0]?.id ?? -1));
	function arrows(e: KeyboardEvent) {
		const dir = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }[e.key];
		const from = actors.find((a) => a.tile.id === cursor);
		if (!dir || !from) return;
		e.preventDefault();
		let next: Actor | null = null;
		let least = Infinity;
		for (const a of actors) {
			const [dx, dy] = [a.x - from.x, a.y - from.y];
			const along = dx * dir[0] + dy * dir[1];
			const far = along + 2.5 * Math.abs(dx * dir[1] + dy * dir[0]);
			if (a === from || a.at === 'gone' || along < 4 || far >= least) continue;
			next = a;
			least = far;
		}
		if (next) stage?.querySelector<HTMLElement>(`[data-id="${next.tile.id}"]`)?.focus();
	}
	function label(a: Actor): string {
		const t = tileName(a.tile);
		if (a.at === 'hand') return `${t}, na sua mão`;
		if (a.at === 'varal') return `${t}, no varal`;
		if (a.at === 'ride') return `${t}, de carona`;
		const g = groupOf(a.group);
		const kind = !g?.line ? 'linha incompleta' : g.line.kind === 'run' ? 'rabiola' : 'revoada';
		return `${t}${a.face ? `, valendo ${a.face.n}` : ''}, na ${kind} ${g?.tiles.map(tileName).join(', ')}`;
	}

	// ---- Sheets, the walkthrough and the tips ----
	const INTRO = 'pipas.intro.seen';
	let sheet = $state<'intro' | 'rules' | 'stop' | null>(null);
	let off = $state(tipsOff());
	let seen = $state.raw(seenTips());
	untrack(() => {
		if (!match.options.tips || match.phase === 'over') return;
		try {
			if (localStorage.getItem(INTRO) !== '1') sheet = 'intro';
		} catch {
			sheet = 'intro';
		}
	});
	function closeIntro() {
		sheet = null;
		try {
			localStorage.setItem(INTRO, '1');
		} catch {
			/* private windows may refuse storage */
		}
	}
	const moment = $derived({ view, me, myTurn, draft, check: chk, picked: picked.length });
	const tip = $derived.by((): TipT | null => {
		if (!view.options.tips || off || sheet || over || drag || flights.length) return null;
		return tips.find((t) => !seen.has(t.id) && t.when(moment)) ?? null;
	});
	function tipOk() {
		if (!tip) return;
		seen = new Set([...seen, tip.id]);
		markSeen(seen);
	}
	function toggleTips() {
		off = !off;
		setTipsOff(off);
		if (!off) seen = new Set();
	}
	function toggleSound() {
		feel.sound = !feel.sound;
		saveFeel();
		if (feel.sound) sfx.line([3, 4, 5].map((n) => ({ s: 'coral', n })));
	}
	function onKey(e: KeyboardEvent) {
		if (e.key === 'Escape' && !sheet && picked.length) picked = [];
	}

	const boxed = (b: Box) => `left:${b.x}px;top:${b.y}px;width:${b.w}px;height:${b.h}px`;
	const colorOf = (g: Group) => suitInfo[g.line?.faces[0].s ?? g.tiles.find((t) => t.s !== 'wind')?.s ?? 'wind'].paper;
	const townH = $derived(geo.wide ? (geo.short ? 90 : 170) : geo.short ? 100 : 136);
	const status = $derived.by(() => {
		if (over) return '';
		if (news && !(myTurn && chk.dirty)) return news;
		if (!myTurn) return `Vez de ${first(view.turn)}`;
		if (chk.flights.some((g) => !g.ride) && draft.hand.length) return 'Vai voar! Cabe uma pipa de carona';
		if (!chk.dirty && view.me.has_play === false) return 'Sua vez! Nada encaixa: puxe uma pipa';
		return 'Sua vez!';
	});
	const face = $derived(geo.wide ? (geo.short ? 28 : 46) : geo.short ? 32 : 38);
	const takingOff = $derived(myTurn && !draft.free && view.options.takeoff > 0);
</script>

<svelte:window onpointermove={moveTo} onpointerup={up} onpointercancel={cancel} onkeydown={onKey} />
<svelte:head>
	<link rel="stylesheet" href="https://fonts.googleapis.com/css2?family=Londrina+Solid:wght@400;900&display=swap" />
</svelte:head>

<main class="pp pp-theme" class:wide={geo.wide} class:short={geo.short} class:rich bind:clientWidth={W} bind:clientHeight={H} style={cssVars(light)}>
	<i class="probe" style="width: var(--safe-left); height: var(--safe-top)" bind:clientWidth={safe.left} bind:clientHeight={safe.top}></i>
	<i class="probe" style="width: var(--safe-right); height: var(--safe-bottom)" bind:clientWidth={safe.right} bind:clientHeight={safe.bottom}></i>
	<canvas class="sky" bind:this={skyCanvas} aria-hidden="true"></canvas>

	<!-- Only with the whole size known: kites fly from where they were first drawn. -->
	{#if W && H}
		<div class="town" style="top: {geo.roof - townH}px; height: {townH + 10}px"><Rooftops /></div>
		<div class="roof" class:mine={myTurn} style="top: {geo.roof}px"></div>

		<header class="head" style={boxed(geo.head)}>
			<a class="round" href="/" aria-label="Voltar ao início"><Icon name="back" size={20} /></a>
			<span class="mark"><Title size={geo.short ? 22 : 26} /></span>
			<button class="round" onclick={() => (sheet = 'rules')} aria-label="Regras e ajuda">?</button>
			<button class="round" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
			<button class="round" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
				<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
			</button>
		</header>

		<ul class="seats" aria-label="Outros jogadores, na ordem da vez" data-tip="seats" style={boxed(geo.seats)}>
			{#each others as p, i (p.id)}
				{@const on = p.id === view.turn && !over}
				{@const at = seatSpot(i, others.length, geo.seats)}
				<li style="left: {at.x - geo.seats.x}px; width: {Math.min(geo.seats.w / others.length, 150)}px" class:on>
					<button onclick={() => onplayer?.(p.id)} aria-label="{first(p.id)}: {kites(p.tiles)}{p.flying ? ', já decolou' : ''}{on ? ', é a vez' : ''}">
						<span class="face">
							<Avatar user={who(p.id)} size={face} radius={face / 2} online={people[p.id]?.online} />
							{#if on}
								<svg class="ring" viewBox="0 0 48 48" aria-hidden="true">
									<circle cx="24" cy="24" r="21.5" />
									{#key view.deadline}
										<circle class="run" cx="24" cy="24" r="21.5" pathLength="100" style={view.deadline ? `animation: ring ${view.clock}s ${-burned}s linear both` : ''} />
									{/key}
								</svg>
							{/if}
							{#if p.flying}<span class="aloft" in:fly={{ x: 14, y: 60, duration: ms(900) }}><Kite tile={{ id: 0, s: suits[i % 4], n: 0 }} blank /></span>{/if}
							{#key p.tiles}<b class="count" class:few={p.tiles <= 3}>{p.tiles}</b>{/key}
						</span>
						<span class="who">{first(p.id)}</span>
					</button>
					{#each bubbles.filter((b) => b.player === p.id) as b (b.key)}
						<span class="bubble" class:left={at.x > W - 90} in:fly={{ y: 10, duration: ms(220) }} out:fade={{ duration: ms(260) }}>{b.text}</span>
					{/each}
				</li>
			{/each}
		</ul>

		{#if view.options.varal}
			{@const l = geo.line}
			{@const foot = geo.wide && !geo.short ? l.y + l.h + 4 : geo.roof + 4}
			<svg class="wire" viewBox="0 0 {W} {H}" aria-hidden="true">
				<path class="pole" d="M{l.x} {l.y - 2}V{foot}M{l.x + l.w} {l.y - 2}V{foot}" />
				<path class="rope" d="M{l.x} {l.y + 3}Q{l.x + l.w / 2} {l.y + 23} {l.x + l.w} {l.y + 3}" />
			</svg>
		{/if}

		<!-- Dragging is for the whole stage; every kite in it is a button, for taps and keyboards. -->
		<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
		<div class="stage" class:dragging={!!drag} bind:this={stage} onpointerdown={down} onkeydown={arrows} role="group" aria-label="Céu, varal e sua mão">
			<div class="zone" style="left: 0; top: {geo.sky.y}px; width: 100%; height: {geo.roof - geo.sky.y}px" data-tip="sky"></div>
			<div class="zone" style={boxed(geo.hand)} data-tip="hand"></div>
			<div class="spot" style={boxed(geo.line)} data-tip="varal"></div>

			{#each draft.groups as g, i (g.key)}
				{@const at = pack.at.get(g.key)}
				{#if at}
					<div
						class="set"
						class:takes={carried.length > 0 && takes.has(g.key)}
						class:aim={aim.key === g.key}
						class:open={!g.line}
						class:flies={flies(g, draft) && myTurn}
						class:shake={shaken === g.key}
						class:joy={joy.has(g.key)}
						style="--x: {at.x}; --y: {at.y}; --beat: {i}; --w: {at.w}px; --k: {at.k}px"
						in:fade={{ duration: ms(260), delay: ms(140) }}
						out:fade={{ duration: ms(140) }}
					>
						<div class="sy">
							<div class="bob">
								<span class="wisp"></span>
								<span class="halo"></span>
								<Strings {at} kind={g.line?.kind ?? null} color={colorOf(g)} />
								{#if at.ride && !g.ride}<span class="free" data-tip="ride" style="left: {at.ride.x - at.x}px; top: {at.ride.y - at.y}px">+</span>{/if}
							</div>
						</div>
					</div>
				{/if}
			{/each}

			<canvas class="fx" class:front={ended} bind:this={fxCanvas} aria-hidden="true"></canvas>

			{#if startsLine}
				<button class="strip" class:aim={aim.key === 'new'} style={boxed(geo.strip)} onclick={byKey(tapSky)} transition:fly={{ y: 12, duration: ms(180) }} data-tip="strip">
					<Icon name="plus" size={18} />Nova linha
				</button>
			{/if}

			{#each actors as a (a.tile.id)}
				{@const i = drag ? drag.ids.indexOf(a.tile.id) : -1}
				{@const mid = i - ((drag?.ids.length ?? 1) - 1) / 2}
				{@const sel = picked.includes(a.tile.id) || peg === a.tile.id}
				{@const x = i < 0 ? a.x : dragAt.x + mid * geo.grid.k * 0.62}
				{@const y = i < 0 ? a.y - (sel && a.at === 'hand' ? 7 : 0) : dragAt.y}
				{@const s = (i < 0 ? a.k * (sel ? 1.08 : 1) : geo.grid.k * 1.06) / K}
				<div
					class="ax {a.at}"
					class:held={i >= 0}
					class:sel
					class:enter={!!a.from}
					class:flip={a.flip}
					class:recent={recent.has(a.tile.id)}
					class:windy
					class:shake={!!a.group && shaken === a.group}
					class:joy={joy.has(a.group ?? a.at)}
					style="--x: {x}; --y: {y}; --s: {s}; --r: {i < 0 ? (a.r ?? 0) : mid * 5}; --fx: {a.from?.x ?? x}; --fy: {a.from?.y ?? y}; --fs: {(a.from?.k ?? a.k) / K}; --d: {a.delay}ms; --beat: {a.beat}; --step: {a.step}; --k: {K}px; z-index: {i >= 0 ? 40 + i : a.from ? 18 : a.z}"
				>
					<div class="ay">
						<button
							class="tile"
							data-id={a.tile.id}
							data-tip={a.at === 'hand' && a.tile.s === 'wind' ? 'wind' : undefined}
							tabindex={a.tile.id === tabStop ? 0 : -1}
							aria-label={label(a)}
							aria-pressed={sel}
							onfocus={() => (cursor = a.tile.id)}
							onclick={byKey(() => tapTile(a))}
						>
							<span class="bob">
								<span class="flutter">
									{#if a.flip}<span class="back"><Kite /></span>{/if}
									<span class="front"><Kite tile={a.tile} face={a.face} /></span>
									{#if a.at === 'varal'}<i class="clip"></i>{/if}
								</span>
							</span>
						</button>
					</div>
				</div>
			{/each}

			{#each ghosts as g (g.key)}
				{@const a = place(g.from)}
				{@const b = place(g.to)}
				<div class="ax enter ghost" style="--x: {b.x}; --y: {b.y}; --s: {b.k / K}; --r: 0; --fx: {a.x}; --fy: {a.y}; --fs: {a.k / K}; --d: {g.delay}ms; --k: {K}px">
					<div class="ay"><span class="tile"><Kite /></span></div>
				</div>
			{/each}
			{#each flights as f (f.key)}
				<Flight kites={f.kites} wait={f.wait} box={geo.sky} {fx} ondone={() => (flights = flights.filter((x) => x !== f))} />
			{/each}

			<button
				class="basket"
				class:ready={myTurn && !chk.dirty && !peg && view.basket > 0}
				class:bump
				style={boxed(geo.basket)}
				onclick={byKey(tapBasket)}
				aria-label="Cesto: {view.basket === 1 ? 'resta 1 pipa' : `restam ${view.basket} pipas`}"
				data-tip="basket"
			>
				<Basket left={view.basket} />
				{#key view.basket}<b>{view.basket}</b>{/key}
			</button>
		</div>

		<div class="status" style={boxed(geo.status)}>
			{#if takingOff && (chk.dirty || !news)}
				<span class="lift" data-tip="takeoff">
					<span>{chk.points >= view.options.takeoff ? 'Pode decolar!' : 'Decolagem'}</span>
					<span class="meter" role="img" aria-label="{chk.points} de {view.options.takeoff} pontos">
						<i style="width: {Math.min(100, (100 * chk.points) / view.options.takeoff)}%"></i><b>{chk.points}/{view.options.takeoff}</b>
					</span>
				</span>
			{:else}
				{#key status}<p class:mine={myTurn} in:fly={{ y: 8, duration: ms(200) }}>{status}</p>{/key}
			{/if}
			{#if view.deadline && !over}
				<span class="time" class:hurry role="timer" aria-label="{seconds} segundos">
					<span class="cord">
						{#key view.deadline}<i style="animation-duration: {view.clock}s; animation-delay: {-burned}s"></i>{/key}
					</span>
					<b>{Math.floor(seconds / 60)}:{String(seconds % 60).padStart(2, '0')}</b>
				</span>
			{/if}
		</div>

		<div class="actions" style={boxed(geo.actions)}>
			<button class="ppx-btn ppx-plum tool" onclick={back} disabled={!undo.length} aria-label="Desfazer">
				<Icon name="rotate" size={20} /><span class="word">Desfazer</span>
			</button>
			<button class="ppx-btn ppx-plum tool" onclick={() => ((byNumber = !byNumber), sfx.paper())} aria-label="Arrumar a mão por {byNumber ? 'cor' : 'número'}" data-tip="sort">
				{#if byNumber}<span class="dots" aria-hidden="true"><i></i><i></i><i></i></span>{:else}<span class="nums" aria-hidden="true">123</span>{/if}
				<span class="word">{byNumber ? 'Por cor' : 'Por número'}</span>
			</button>
			<button class="ppx-btn main" class:ppx-gold={main.gold} class:shake={shaken === 'main'} onclick={main.go} disabled={!main.go || busy} data-tip="main">{main.text}</button>
		</div>

		{#if banner}
			{#key banner.key}
				<p class="banner" style="bottom: {H - geo.strip.y - (geo.short ? geo.strip.h : 8)}px" in:scale={{ start: 0.3, duration: ms(420), easing: backOut }} out:fly={{ y: -50, duration: ms(340) }}>
					<strong>{banner.text}</strong>
					{#if banner.small}<span class="pp-paper">{banner.small}</span>{/if}
				</p>
			{/key}
		{/if}
		{#if toast}
			<p class="toast pp-paper" style="bottom: {H - geo.strip.y - geo.strip.h}px" role="alert" in:fly={{ y: 14, duration: ms(200) }} out:fade={{ duration: ms(160) }}>{toast}</p>
		{/if}
	{/if}
	<p class="sr-only" aria-live="polite">{news}</p>
</main>

{#if ended}
	<End {view} {me} {people} {isHost} {unread} onagain={stop} {onleave} {onchat} />
{/if}
{#if sheet === 'intro'}
	<Intro options={view.options} onclose={closeIntro} />
{:else if sheet === 'rules'}
	<Reference options={view.options} tipsOn={!off} canStop={isHost && !over} onclose={() => (sheet = null)} onintro={() => (sheet = 'intro')} ontips={toggleTips} onstop={() => (sheet = 'stop')} />
{:else if sheet === 'stop'}
	<div class="veil pp-theme" role="dialog" aria-modal="true" aria-labelledby="pp-stop" use:dialog={() => (sheet = null)} transition:fade={{ duration: ms(150) }}>
		<div class="ask pp-paper">
			<h2 id="pp-stop">Encerrar a partida?</h2>
			<p>Ela acaba para todo mundo, sem vencedor, e a sala volta para o lobby.</p>
			<button class="ppx-btn ppx-coral" onclick={stop}>Encerrar</button>
			<button class="ppx-btn" onclick={() => (sheet = null)}>Continuar jogando</button>
		</div>
	</div>
{/if}
{#if tip}<Tip {tip} now={moment} onok={tipOk} onoff={toggleTips} />{/if}

<style>
	.pp {
		position: relative;
		height: 100dvh;
		overflow: hidden;
		isolation: isolate;
		background: linear-gradient(var(--sky-top), var(--sky-mid) 38%, var(--sky-low) 70%, var(--sky-haze));
		user-select: none;
		-webkit-user-select: none;
		-webkit-touch-callout: none;
		-webkit-tap-highlight-color: transparent;
	}
	.probe {
		position: absolute;
		visibility: hidden;
	}
	.sky,
	.fx {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		pointer-events: none;
	}
	/* Black until the first time it is painted, which then shows it (sky.ts). */
	canvas.sky {
		opacity: 0;
		transition: opacity 0.5s;
	}
	.town {
		position: absolute;
		left: 0;
		right: 0;
		overflow: hidden;
		transition: top 0.4s;
	}

	/* My roof: a low wall of painted blocks, and the floor where my kites lie. */
	.roof {
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		transition: top 0.4s;
		background:
			repeating-linear-gradient(90deg, transparent 0 46px, rgb(0 0 0 / 0.16) 46px 48px) 0 0 / 100% 10px no-repeat,
			linear-gradient(color-mix(in oklab, var(--sky-near) 74%, #ffe6c8), color-mix(in oklab, var(--sky-near) 74%, #ffe6c8)) 0 0 / 100% 10px no-repeat,
			linear-gradient(color-mix(in oklab, var(--sky-near) 92%, #120824), color-mix(in oklab, var(--sky-near) 66%, #120824));
	}
	.roof::after {
		content: '';
		position: absolute;
		inset: -3px 0 auto;
		height: 3px;
		background: var(--pp-gold);
		box-shadow: 0 -6px 26px 4px rgb(255 201 74 / 0.55);
		opacity: 0;
		transition: opacity 0.4s;
	}
	.roof.mine::after {
		opacity: 1;
	}

	/* ---- Header and seats ---- */
	.head {
		position: absolute;
		z-index: 8;
		display: flex;
		align-items: center;
		gap: 2px;
		padding: 0 6px;
		box-sizing: border-box;
	}
	.mark {
		flex: 1;
		min-width: 0;
		padding: 0 6px;
	}
	.round {
		position: relative;
		flex: none;
		display: grid;
		place-items: center;
		width: 44px;
		height: 44px;
		padding: 0;
		border: 0;
		background: none;
		color: var(--pp-ink);
		font: 900 21px / 1 var(--pp-display);
		cursor: pointer;
	}
	.round::before {
		content: '';
		position: absolute;
		inset: 4px 4px 5px;
		z-index: -1;
		border-radius: 12px;
		background: var(--pp-paper);
		box-shadow: 0 3px 0 #b8925f;
		transition:
			translate 0.1s,
			box-shadow 0.1s;
	}
	.round:active::before {
		translate: 0 2px;
		box-shadow: 0 1px 0 #b8925f;
	}
	.round:focus-visible,
	.seats button:focus-visible {
		outline: 3px solid var(--pp-gold);
		outline-offset: -1px;
		border-radius: 14px;
	}
	.badge {
		position: absolute;
		top: 0;
		right: 0;
		min-width: 18px;
		height: 18px;
		padding: 0 4px;
		box-sizing: border-box;
		display: grid;
		place-items: center;
		border-radius: 9px;
		background: var(--pp-coral-deep);
		color: #fff;
		font: 700 11px / 1 Inter, sans-serif;
	}
	.seats {
		position: absolute;
		z-index: 7;
		margin: 0;
		padding: 0;
		list-style: none;
		pointer-events: none;
	}
	.seats li {
		position: absolute;
		top: 0;
		bottom: 0;
		translate: -50% 0;
	}
	.seats button {
		width: 100%;
		height: 100%;
		padding: 0;
		border: 0;
		background: none;
		color: inherit;
		font: inherit;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 2px;
		cursor: pointer;
		pointer-events: auto;
	}
	.face {
		position: relative;
		display: grid;
		border-radius: 50%;
		box-shadow: 0 0 0 2px var(--pp-cream);
		transition: scale 0.3s;
	}
	.on .face {
		scale: 1.06;
	}
	.ring {
		position: absolute;
		inset: -5px;
		width: calc(100% + 10px);
		height: calc(100% + 10px);
		rotate: -90deg;
		fill: none;
		stroke: rgb(34 19 56 / 0.5);
		stroke-width: 4;
	}
	.ring .run {
		stroke: var(--pp-gold);
		stroke-dasharray: 100;
		stroke-linecap: round;
	}
	@keyframes -global-ring {
		to {
			stroke-dashoffset: 100;
		}
	}
	.count {
		position: absolute;
		right: -10px;
		bottom: -5px;
		min-width: 22px;
		height: 20px;
		padding: 0 4px;
		box-sizing: border-box;
		display: grid;
		place-items: center;
		border-radius: 8px;
		background: var(--pp-paper);
		color: var(--pp-ink);
		font: 900 15px / 1 var(--pp-display);
		box-shadow: 0 1px 3px rgb(34 19 56 / 0.5);
	}
	.count.few {
		background: var(--pp-coral-deep);
		color: #fff;
	}
	.aloft {
		--k: 17px;
		position: absolute;
		left: -15px;
		top: 1px;
		rotate: -16deg;
		animation: hover 2.6s ease-in-out infinite alternate;
	}
	@keyframes hover {
		to {
			translate: -1px -4px;
			rotate: -4deg;
		}
	}
	.who {
		max-width: 100%;
		padding: 1px 7px 2px;
		box-sizing: border-box;
		border-radius: 8px;
		background: rgb(34 19 56 / 0.66);
		color: var(--pp-cream);
		font-size: 12px;
		font-weight: 600;
		line-height: 1.2;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.on .who {
		background: var(--pp-gold);
		color: var(--pp-ink);
	}
	.bubble {
		position: absolute;
		z-index: 2;
		left: calc(50% + 12px);
		top: -2px;
		padding: 3px 8px 4px;
		border-radius: 10px 10px 10px 2px;
		background: var(--pp-paper);
		color: var(--pp-ink);
		font: 900 17px / 1 var(--pp-display);
		white-space: nowrap;
		box-shadow: 0 2px 6px rgb(34 19 56 / 0.45);
	}
	.bubble.left {
		left: auto;
		right: calc(50% + 12px);
		border-radius: 10px 10px 2px 10px;
	}
	.wide:not(.short) .who {
		font-size: 13px;
	}

	/* ---- The clothesline ---- */
	.wire {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		fill: none;
		pointer-events: none;
	}
	.pole {
		stroke: #a8733c;
		stroke-width: 5;
		stroke-linecap: round;
	}
	.rope {
		stroke: var(--pp-cream);
		stroke-width: 2;
	}

	/* ---- The stage: everything that moves ---- */
	.stage {
		position: absolute;
		inset: 0;
		z-index: 6;
		pointer-events: none;
		touch-action: pinch-zoom;
	}
	.zone,
	.spot {
		position: absolute;
	}
	.zone {
		pointer-events: auto;
	}
	.set {
		position: absolute;
		left: 0;
		top: 0;
		width: 0;
		height: 0;
		z-index: 3;
		transform: translateX(calc(var(--x) * 1px));
		transition: transform 0.46s cubic-bezier(0.45, 0.05, 0.3, 1);
	}
	.sy {
		transform: translateY(calc(var(--y) * 1px));
		transition: transform 0.46s cubic-bezier(0.2, 0.85, 0.25, 1.08);
	}
	.wisp,
	.halo {
		position: absolute;
		pointer-events: none;
	}
	.wisp {
		left: calc(var(--w) * -0.56);
		top: calc(var(--k) * -0.8);
		width: calc(var(--w) * 1.12);
		height: calc(var(--k) * 1.8);
		background: radial-gradient(closest-side, var(--sky-lit), transparent);
		opacity: 0.5;
	}
	.halo {
		left: calc(var(--w) * -0.5);
		top: calc(var(--k) * -0.66);
		width: var(--w);
		height: calc(var(--k) * 1.32);
		box-sizing: border-box;
		border-radius: calc(var(--k) * 0.4);
		border: 2px solid transparent;
		transition:
			border-color 0.2s,
			background-color 0.2s,
			scale 0.2s;
	}
	.open .halo {
		border: 2px dashed #ffd0c4;
		background: rgb(161 47 28 / 0.42);
	}
	.flies .halo {
		background: rgb(255 214 110 / 0.45);
		box-shadow: 0 0 calc(var(--k) * 0.6) rgb(255 214 110 / 0.8);
	}
	.takes .halo {
		border: 2px solid var(--pp-gold);
		background: rgb(255 201 74 / 0.3);
		animation: pulse 0.9s ease-in-out infinite alternate;
	}
	.aim .halo {
		background: rgb(255 201 74 / 0.62);
		scale: 1.05;
	}
	@keyframes pulse {
		to {
			background: rgb(255 201 74 / 0.12);
		}
	}
	/* The free seat at the end of a run that will fly. */
	.free {
		position: absolute;
		translate: -50% -50%;
		display: grid;
		place-items: center;
		width: calc(var(--k) * 0.9);
		height: calc(var(--k) * 0.98);
		box-sizing: border-box;
		border: 2px dashed var(--pp-ink);
		border-radius: calc(var(--k) * 0.26);
		background: rgb(255 245 228 / 0.72);
		color: var(--pp-ink);
		font: 900 calc(var(--k) * 0.6) / 1 var(--pp-display);
	}
	.strip {
		position: absolute;
		z-index: 5;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 6px;
		padding: 0;
		border: 2px dashed var(--pp-cream);
		border-radius: 14px;
		background: rgb(34 19 56 / 0.6);
		color: var(--pp-cream);
		font: 400 19px / 1 var(--pp-display);
		letter-spacing: 0.02em;
		cursor: pointer;
		pointer-events: auto;
		box-sizing: border-box;
		transition: background-color 0.15s;
	}
	.strip.aim {
		background: rgb(168 101 10 / 0.85);
		border-style: solid;
		border-color: var(--pp-gold);
	}
	.fx {
		z-index: 4;
	}
	.fx.front {
		z-index: 60;
	}

	/* One kite: the outer box goes sideways and the inner one up and down, each at its own
	   pace, so every trip is a curve. */
	.ax {
		--go: 0.46s;
		position: absolute;
		left: 0;
		top: 0;
		width: 0;
		height: 0;
		transform: translateX(calc(var(--x) * 1px));
		transition: transform var(--go) cubic-bezier(0.45, 0.05, 0.3, 1) var(--d);
	}
	.ay {
		transform: translateY(calc(var(--y) * 1px)) rotate(calc(var(--r) * 1deg)) scale(var(--s));
		transition: transform var(--go) cubic-bezier(0.2, 0.85, 0.25, 1.08) var(--d);
	}
	.ax.enter {
		--go: 0.6s;
	}
	.ax.held {
		--go: 0.07s;
	}
	@starting-style {
		.ax {
			transform: translateX(calc(var(--fx) * 1px));
		}
		.ay {
			transform: translateY(calc(var(--fy) * 1px)) rotate(0deg) scale(var(--fs));
		}
	}
	.tile {
		position: absolute;
		left: calc(var(--k) * -0.5);
		top: calc(var(--k) * -0.56);
		width: var(--k);
		height: calc(var(--k) * 1.12);
		padding: 0;
		border: 0;
		background: none;
		cursor: grab;
		pointer-events: auto;
		transition: opacity 0.2s 0.36s;
	}
	.dragging .tile {
		cursor: grabbing;
	}
	.tile:focus-visible {
		outline: 3px solid var(--pp-gold);
		outline-offset: 1px;
		border-radius: 10px;
	}
	.tile::before {
		content: '';
		position: absolute;
		inset: calc(var(--k) * -0.26);
		border-radius: 50%;
		background: radial-gradient(closest-side, rgb(255 222 130 / 0.98) 40%, rgb(255 201 74 / 0.5) 70%, transparent);
		opacity: 0;
		scale: 0.7;
		transition:
			opacity 0.16s,
			scale 0.2s;
	}
	.sel .tile::before {
		opacity: 1;
		scale: 1;
	}
	.recent .tile::before {
		animation: fresh 4.5s ease-out calc(var(--d) + 0.45s) both;
	}
	@keyframes fresh {
		0%,
		100% {
			opacity: 0;
			scale: 0.8;
		}
		8%,
		60% {
			opacity: 0.85;
			scale: 1;
		}
	}
	.bob,
	.flutter,
	.front,
	.back {
		position: relative;
		display: block;
	}
	.gone .tile {
		opacity: 0;
		pointer-events: none;
	}
	.ghost {
		z-index: 22;
	}
	.ghost .tile {
		pointer-events: none;
		animation: passing 0.6s var(--d) both;
	}
	@keyframes passing {
		0%,
		100% {
			opacity: 0;
		}
		14%,
		78% {
			opacity: 1;
		}
	}
	/* A kite nobody had seen opens on its way. */
	.flip .front,
	.flip .back {
		backface-visibility: hidden;
		-webkit-backface-visibility: hidden;
	}
	.flip .back {
		position: absolute;
		inset: 0;
		animation: turn-away 0.42s ease-in-out calc(var(--d) + 0.12s) both;
	}
	.flip .front {
		animation: turn-up 0.42s ease-in-out calc(var(--d) + 0.12s) both;
	}
	@keyframes turn-away {
		from {
			transform: rotateY(0);
		}
		to {
			transform: rotateY(180deg);
		}
	}
	@keyframes turn-up {
		from {
			transform: rotateY(-180deg);
		}
		to {
			transform: rotateY(0);
		}
	}
	/* Swaying: each set as one, the ones on the line from their pegs. */
	.rich .sky .bob,
	.rich .ride .bob,
	.rich .set .bob {
		animation: bob 2.6s ease-in-out calc(var(--beat) * -1.1s) infinite alternate;
	}
	@keyframes bob {
		from {
			transform: translateY(-2px);
		}
		to {
			transform: translateY(3px);
		}
	}
	.varal .bob {
		transform-origin: 50% 0;
		animation: swing 2.2s ease-in-out calc(var(--beat) * -0.8s) infinite alternate;
	}
	@keyframes swing {
		from {
			transform: rotate(-4deg);
		}
		to {
			transform: rotate(4deg);
		}
	}
	.windy.sky .flutter,
	.windy.ride .flutter,
	.windy.varal .flutter {
		transform-origin: 50% 20%;
		animation: flutter 1.15s ease-in-out calc(var(--x) * 0.9ms) both;
	}
	@keyframes flutter {
		20% {
			transform: translate(6px, -4px) rotate(11deg);
		}
		48% {
			transform: translate(-2px, 1px) rotate(-7deg);
		}
		74% {
			transform: rotate(3deg);
		}
	}
	/* A wave through the kites of a line that is now complete, and a ring of light around it. */
	.joy .front {
		animation: hop 0.5s ease-out calc(var(--step) * 55ms) both;
	}
	.joy.hand .front {
		animation-delay: calc(var(--step) * 26ms);
	}
	@keyframes hop {
		30% {
			transform: translateY(-9px) rotate(-5deg) scale(1.1);
		}
		64% {
			transform: translateY(2px) rotate(2deg) scale(0.98);
		}
	}
	.joy .halo {
		animation: ringing 0.8s ease-out both;
	}
	@keyframes ringing {
		from {
			box-shadow: 0 0 10px 0 rgb(255 232 170 / 0.95);
			background: rgb(255 232 170 / 0.55);
		}
		to {
			box-shadow: 0 0 34px 20px rgb(255 232 170 / 0);
			background: rgb(255 232 170 / 0);
		}
	}
	.count,
	.basket b {
		animation: pop 0.36s ease-out;
	}
	@keyframes pop {
		35% {
			scale: 1.34;
		}
	}
	.shake {
		animation: shake 0.42s;
	}
	@keyframes shake {
		20%,
		60% {
			translate: -6px 0;
		}
		40%,
		80% {
			translate: 6px 0;
		}
	}
	.clip {
		position: absolute;
		left: calc(50% - 3px);
		top: -9px;
		width: 6px;
		height: 15px;
		border-radius: 2px;
		background: linear-gradient(90deg, #e9bd7c 45%, #8a5a2b 45% 55%, #d9a45e 55%);
	}

	.basket {
		position: absolute;
		z-index: 12;
		padding: 0;
		border: 0;
		background: none;
		cursor: pointer;
		pointer-events: auto;
		transform-origin: 50% 100%;
	}
	.basket:focus-visible {
		outline: 3px solid var(--pp-gold);
		outline-offset: 2px;
		border-radius: 12px;
	}
	.basket:active {
		scale: 0.96;
	}
	.basket b {
		position: absolute;
		right: -5px;
		bottom: -2px;
		min-width: 28px;
		height: 22px;
		padding: 0 5px;
		box-sizing: border-box;
		display: grid;
		place-items: center;
		border-radius: 7px;
		background: var(--pp-paper);
		color: var(--pp-ink);
		font: 900 17px / 1 var(--pp-display);
		box-shadow: 0 1px 3px rgb(34 19 56 / 0.5);
	}
	.basket.ready {
		animation: nudge 2.4s ease-in-out infinite;
	}
	.basket.bump {
		animation: bump 0.5s ease-out;
	}
	@keyframes bump {
		25% {
			transform: scale(1.09, 0.9);
		}
		55% {
			transform: scale(0.96, 1.07);
		}
	}
	@keyframes nudge {
		0%,
		70%,
		100% {
			transform: none;
		}
		78% {
			transform: rotate(-4deg) scale(1.03);
		}
		88% {
			transform: rotate(4deg) scale(1.03);
		}
	}

	/* ---- The panel ---- */
	.status {
		position: absolute;
		z-index: 8;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
		padding-top: 8px;
		box-sizing: border-box;
		font: 400 18px / 1.1 var(--pp-display);
		letter-spacing: 0.02em;
		pointer-events: none;
	}
	.status p {
		margin: 0;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.status p.mine {
		color: var(--pp-gold);
	}
	.lift {
		display: flex;
		align-items: center;
		gap: 8px;
		color: var(--pp-gold);
		white-space: nowrap;
	}
	.meter {
		position: relative;
		width: 92px;
		height: 19px;
		border-radius: 7px;
		background: rgb(0 0 0 / 0.38);
		overflow: hidden;
	}
	.meter i {
		position: absolute;
		inset: 0 auto 0 0;
		background: #c85a12;
		transition: width 0.35s;
	}
	.meter b {
		position: relative;
		display: block;
		text-align: center;
		color: #fff;
		font-size: 15px;
		line-height: 19px;
	}
	.time {
		flex: none;
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.time b {
		min-width: 34px;
		text-align: right;
		font-size: 19px;
		font-variant-numeric: tabular-nums;
	}
	.cord {
		position: relative;
		width: 64px;
		height: 4px;
		border-radius: 2px;
		background: rgb(0 0 0 / 0.38);
	}
	.cord i {
		position: absolute;
		inset: 0;
		border-radius: 2px;
		background: var(--pp-cream);
		transform-origin: 0 50%;
		animation: burn linear both;
	}
	@keyframes burn {
		to {
			transform: scaleX(0);
		}
	}
	.hurry {
		color: #ffb3a3;
	}
	.hurry .cord i {
		background: var(--pp-coral);
	}
	.hurry b {
		animation: beat 1s ease-in-out infinite;
	}
	@keyframes beat {
		50% {
			scale: 1.16;
		}
	}
	.actions {
		position: absolute;
		z-index: 8;
		display: flex;
		gap: 8px;
	}
	.tool {
		flex: none;
		width: 50px;
		padding-inline: 0;
	}
	.main {
		flex: 1;
		min-width: 0;
		padding-inline: 10px;
		font-size: 21px;
	}
	.word {
		display: none;
	}
	.nums {
		font-weight: 900;
		font-size: 18px;
	}
	.dots {
		display: flex;
		gap: 3px;
	}
	.dots i {
		width: 9px;
		height: 9px;
		border-radius: 3px;
		background: var(--pp-coral);
	}
	.dots i:nth-child(2) {
		background: #46c3d2;
	}
	.dots i:nth-child(3) {
		background: var(--pp-gold);
	}
	.wide .cord {
		width: 120px;
	}
	.wide .actions {
		flex-wrap: wrap;
		align-content: center;
	}
	.wide .main {
		order: -1;
		flex: 1 0 100%;
	}
	.wide .tool {
		flex: 1;
		width: auto;
	}
	.wide:not(.short) .main {
		min-height: 60px;
		font-size: 24px;
	}
	.wide:not(.short) .word {
		display: inline;
		font-size: 17px;
	}
	.wide:not(.short) .status {
		justify-content: center;
		gap: 24px;
		font-size: 21px;
	}

	/* ---- The big moments ---- */
	.banner {
		position: absolute;
		z-index: 50;
		left: 0;
		right: 0;
		margin: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		text-align: center;
		pointer-events: none;
	}
	.banner strong {
		font: 900 clamp(52px, 17vw, 96px) / 0.95 var(--pp-display);
		color: var(--pp-gold);
		-webkit-text-stroke: 10px var(--pp-plum-deep);
		paint-order: stroke fill;
		rotate: -4deg;
	}
	.banner span {
		padding: 4px 12px 5px;
		border-radius: 9px;
		font: 400 20px / 1.1 var(--pp-display);
	}
	.toast {
		position: absolute;
		z-index: 52;
		left: 50%;
		translate: -50% 0;
		width: max-content;
		max-width: min(340px, calc(100% - 32px));
		margin: 0;
		padding: 10px 14px;
		box-sizing: border-box;
		border-radius: 12px;
		font-size: 14.5px;
		font-weight: 600;
		line-height: 1.3;
		text-align: center;
		box-shadow: 0 6px 18px rgb(34 19 56 / 0.5);
		pointer-events: none;
	}
	.veil {
		position: fixed;
		inset: 0;
		z-index: 70;
		display: grid;
		place-items: center;
		padding: 16px;
		background: rgb(20 10 36 / 0.72);
	}
	.veil:focus {
		outline: none;
	}
	.ask {
		width: min(360px, 100%);
		box-sizing: border-box;
		padding: 20px;
		border-radius: 18px;
		display: flex;
		flex-direction: column;
		gap: 10px;
		text-align: center;
	}
	.ask h2 {
		margin: 0;
		font: 900 28px / 1 var(--pp-display);
	}
	.ask p {
		margin: 0 0 4px;
		line-height: 1.4;
	}

	@media (prefers-reduced-motion: reduce) {
		.ax,
		.ax.enter,
		.ax.held {
			--go: 0.01s;
		}
		.set,
		.sy,
		.town,
		.roof {
			transition: none;
		}
		.bob,
		.flutter,
		.front,
		.back,
		.aloft,
		.basket,
		.basket b,
		.count,
		.halo,
		.hurry b,
		.shake {
			animation: none !important;
		}
	}
</style>
