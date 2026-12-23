<script lang="ts">
	// A Banco Manaux match. The 3D board fills the middle; everything you read or tap to
	// play (money, cards, deeds, trades, rules) lives in panels around it.
	// Everything shown comes from the server's view; this file never decides a rule.
	import { tick, untrack } from 'svelte';
	import { fade, fly, scale } from 'svelte/transition';
	import { backOut } from 'svelte/easing';
	import { feel, haptic, ms, reducedMotion, richGraphics, saveFeel, sound } from '$lib/feel.svelte';
	import { api, ApiError, type Room, type RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Announcements from '$lib/components/Announcements.svelte';
	import { Announcer } from '$lib/announcer.svelte';
	import Title from './Title.svelte';
	import Board from './board/Board.svelte';
	import Sheet from './hud/Sheet.svelte';
	import Deed from './hud/Deed.svelte';
	import MiniDeed from './hud/MiniDeed.svelte';
	import CardFace from './hud/CardFace.svelte';
	import TradeSheet from './hud/TradeSheet.svelte';
	import Tigrinho, { REELS_MS } from './hud/Tigrinho.svelte';
	import Cofrinho from './hud/Cofrinho.svelte';
	import Foot from './hud/Foot.svelte';
	import { glide } from './hud/glide';
	import { groupChanges, groupNotes } from './trade';
	import { piggy, tiger } from './art/extras';
	import { cardArt } from './art/cards';
	import Money from './hud/Money.svelte';
	import GIcon from './hud/GIcon.svelte';
	import { CHARS, charById, charSvg } from './art/chars';
	import { rules } from './rules';
	import STATIC from './static.json';
	import { pipBg } from './dice';
	import { Music, type Piece } from './music/engine';
	import { BOSSA, COFRINHO, IGARAPE, TIGRINHO, TOADA } from './music/pieces';
	import { PACE, decks, inflateText, money, moneyShort, nextInflation, perPoint, seatColors, unmortgageCost, type Card, type GameEvent, type MatchView, type PlayerView } from './types';

	let {
		room,
		match: view,
		me,
		isHost,
		onroom,
		onchat,
		onleave,
		unread = 0,
		onplayer,
		onmoment
	}: {
		room: Room;
		match: Omit<MatchView, keyof typeof STATIC>;
		me: string;
		isHost: boolean;
		onroom: (r: Room) => void;
		onchat: () => void;
		onleave: () => void;
		unread?: number;
		onplayer?: (userId: string) => void;
		onmoment?: (on: boolean) => void;
	} = $props();

	// The rules that never change (board, cards...) live in static.json, kept in sync with
	// the engine by a Go test; the server only sends what changes.
	// `match` is the match as the screen has told it so far: while the dice roll and the pawn
	// walks, everything drawn from it (money, owners, the ranking, whose turn it is) stays as
	// it was before them. `latest` is what the server says now, for the news itself.
	let shown = $state.raw(untrack(() => view));
	const match = $derived({ ...STATIC, ...shown } as unknown as MatchView);
	const latest = $derived({ ...STATIC, ...view } as unknown as MatchView);
	// The hub's own news (achievements) waits for the end to show here too.
	$effect(() => onmoment?.(view.phase === 'over' && match.phase !== 'over'));

	const people = $derived(Object.fromEntries(room.players.map((p) => [p.id, p])) as Record<string, RoomPlayer>);
	const first = (id?: string) => (!id ? 'Alguém' : id === me ? 'você' : (people[id]?.name ?? 'Alguém').split(' ')[0]);
	const Name = (id?: string) => {
		const n = first(id);
		return n.charAt(0).toUpperCase() + n.slice(1);
	};
	const colors = $derived(Object.fromEntries(match.players.map((p, k) => [p.id, seatColors[k % seatColors.length]])) as Record<string, string>);
	const cardById = Object.fromEntries((STATIC.cards as unknown as Card[]).map((c) => [c.id, c])) as Record<string, Card>;
	const spaceName = (i: number) => match.board[i]?.name ?? '';
	const spaceColor = (i: number) => {
		const sp = match.board[i];
		if (!sp) return '#f2c230';
		return sp.kind === 'prop' ? match.groups[sp.group].color : sp.kind === 'inst' ? '#39d0b8' : sp.kind === 'boat' ? '#8fd3e8' : '#f2c230';
	};

	const mine = $derived(match.players.find((p) => p.id === me));
	const playing = $derived(!!mine && !mine.out);
	const current = $derived(match.players.find((p) => p.id === match.turn));
	const myTurn = $derived(playing && match.turn === me && match.phase !== 'over' && match.phase !== 'pick');
	const ranking = $derived([...match.players].filter((p) => !p.out).sort((a, b) => a.rank - b.rank));
	const medal = (rank: number) => `${rank}º`;
	// Places count ties: everyone with the same worth shares the best place.
	const place = (p: PlayerView) => {
		const alive = match.players.filter((q) => !q.out);
		const at = 1 + alive.filter((q) => q.worth > p.worth).length;
		const tie = alive.some((q) => q.id !== p.id && q.worth === p.worth);
		return `${medal(at)}${tie ? ' (empate)' : ''}`;
	};

	// ---- sending actions ----
	let error = $state('');
	let busy = $state(false);
	async function send(action: Record<string, unknown>) {
		error = '';
		busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, action));
			return true;
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			haptic('warning');
			return false;
		} finally {
			busy = false;
			movedAt = performance.now();
		}
	}

	// ---- taps that land on a button that was just born ----
	// The second tap of a double tap was for what was there before: it must not roll the dice,
	// bet or go bankrupt. Right after the buttons change (or an action answers), taps on them
	// do nothing. The dock keeps its own clock: it changes all the time while others play, and
	// nothing else should stop answering for that.
	const NEWBORN = 600;
	const AFTER_NEWS = 1000; // the end's buttons, once "Fulano venceu!" is skipped with more taps
	let movedAt = 0;
	let dockAt = 0;
	let newsAt = 0;
	function guard(e: MouseEvent) {
		const at = e.target instanceof Element ? e.target.closest('.dock, .sheet, .pick, .over') : null;
		if (!at) return;
		const now = performance.now();
		const early =
			now - movedAt < NEWBORN || (at.matches('.dock') && now - dockAt < NEWBORN) || now - newsAt < (at.matches('.over') ? AFTER_NEWS : NEWBORN);
		if (!early) return;
		e.preventDefault();
		e.stopImmediatePropagation();
	}
	// The host can end the match at any time: finish it now (whoever is worth the most
	// wins, as when the rounds run out) or cancel it (back to the room, no winner).
	let confirmEnd = $state<'' | 'finish' | 'cancel'>('');
	async function stop() {
		confirmEnd = '';
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}
	async function finish() {
		confirmEnd = '';
		if (await send({ type: 'finish' })) close();
	}
	function toggleSound() {
		feel.sound = !feel.sound;
		saveFeel();
		if (feel.sound) sound('select');
	}

	// ---- music ----
	// The character pick gets the toada; the match follows the river (Igarapé in the
	// cheia, Beira-Rio in the vazante); the Tigrinho and the Cofrinho have their own.
	// Each phone plays its own, under the sounds; the menu turns it off or down, and the
	// speaker button above silences everything.
	const music = new Music();
	const MUSIC_KEY = 'manaux:music';
	const NAMES: Record<string, string> = { toada: 'Toada do Encontro', igarape: 'Igarapé', bossa: 'Beira-Rio', tigrinho: 'Tecnobrega do Tigrinho', cofrinho: 'Valsa do CDB' };
	function loadMusic() {
		try {
			const v = JSON.parse(localStorage.getItem(MUSIC_KEY) ?? '{}');
			return { on: v.on !== false, volume: typeof v.volume === 'number' ? v.volume : 0.4 };
		} catch {
			return { on: true, volume: 0.4 };
		}
	}
	let tunes = $state(loadMusic());
	function saveMusic() {
		try {
			localStorage.setItem(MUSIC_KEY, JSON.stringify(tunes));
		} catch {
			// private mode: the choice lasts until the page closes
		}
	}
	let cheiaShown = $state(true); // the river as the news has shown it

	// ---- panels ----
	type Panel = 'wallet' | 'cards' | 'rules' | 'trade' | 'player' | 'space' | 'tigrinho' | 'cofre' | 'history' | 'menu' | null;
	let panel = $state<Panel>(null);
	const tune = $derived.by((): Piece | null => {
		if (match.phase === 'pick') return TOADA;
		if (panel === 'tigrinho') return TIGRINHO;
		if (panel === 'cofre') return COFRINHO;
		return cheiaShown ? IGARAPE : BOSSA;
	});
	let lastTune: Piece | null = null;
	$effect(() => {
		const next = feel.sound && tunes.on ? tune : null;
		// Into and out of a sheet's own music quickly; the river turns slowly.
		const quick = [TIGRINHO, COFRINHO].some((t) => t === next || t === lastTune);
		music.play(next, quick ? 0.5 : 2);
		lastTune = next;
	});
	$effect(() => music.setVolume(tunes.volume * 0.6));
	$effect(() => () => music.destroy());
	// Under a sheet the page is inert and still. Waking it styles and paints the whole board
	// again, a long frame that swallowed the sheet's way out on an iPhone: it waits for the
	// sheet to be gone.
	const SHEET_OUT = ms(220); // a bit more than hud/Sheet.svelte's way out
	let covered = $state(false);
	$effect.pre(() => {
		if (panel !== null) {
			covered = true;
			return;
		}
		const t = setTimeout(() => (covered = false), SHEET_OUT);
		return () => clearTimeout(t);
	});
	let selected = $state(-1);
	let who = $state('');
	let tradeWith = $state('');
	let embargoPick = $state(false);
	let confirmBankrupt = $state(false);
	let follow = $state(true);

	// ---- the board ----
	// With rich graphics (the profile's setting, $lib/feel), the 3D board: three.js in its
	// own chunk, loaded only here and only then. The CSS board stays the light version, and
	// takes over when WebGL is missing or lost or the frames stay slow; on 'auto' this
	// device remembers that and keeps the light board, until a match is opened with
	// another setting.
	type BoardApi = { overview(): void; turn(): void; tilt(): void; focus(i: number, zoom?: number, fresh?: boolean, inward?: number): void; coins?(from: string, to: string): void };
	const FLAT_KEY = 'manaux:board';
	let Board3D = $state<typeof import('./board3d/Board3D.svelte').default | null>(null);
	let flat = $state(false);
	const flatHere = () => {
		try {
			return localStorage.getItem(FLAT_KEY) === 'leve';
		} catch {
			return false;
		}
	};
	// A setting picked by hand starts over: back on 'auto' later, this device tries 3D again.
	$effect(() => {
		if (feel.graphics === 'auto') return;
		try {
			localStorage.removeItem(FLAT_KEY);
		} catch {
			// private mode: nothing was kept
		}
	});
	const wants3d = $derived(!flat && richGraphics() && !(feel.graphics === 'auto' && flatHere()));
	const rich = $derived(wants3d && !!Board3D);
	$effect(() => {
		if (!wants3d || Board3D) return;
		// A slow network: after a while, the light board for this match.
		const late = setTimeout(() => (flat = !Board3D), 6000);
		import('./board3d/Board3D.svelte')
			.then((m) => (Board3D = m.default))
			.catch(() => (flat = true))
			.finally(() => clearTimeout(late));
	});
	function boardFailed(why: 'webgl' | 'lost' | 'slow') {
		if (why !== 'lost' && feel.graphics === 'auto') {
			try {
				localStorage.setItem(FLAT_KEY, 'leve');
			} catch {
				// private mode: light for this match only
			}
		}
		flat = true;
	}
	let board = $state<BoardApi>();
	// Opened mid-match, the board starts on whoever plays now, not on the far view.
	$effect(() => {
		if (!board) return;
		untrack(() => {
			if (match.phase !== 'pick' && match.phase !== 'over') look(match.turn, spotOf(match.turn), 0.9, true);
		});
	});
	const mySeat = $derived(match.players.findIndex((p) => p.id === me));
	let strip = $state<HTMLDivElement>();
	// Only when the turn changes (match is a new object on every update).
	const turnId = $derived(match.turn);
	$effect(() => {
		const id = turnId;
		const el = strip?.querySelector<HTMLElement>(`[data-player="${id}"]`);
		el?.scrollIntoView({ behavior: ms(1) ? 'smooth' : 'auto', inline: 'center', block: 'nearest' });
	});

	// What opened the first panel gets the focus back when the last one closes; a deed
	// opened from the wallet goes back to the wallet.
	let opener: HTMLElement | null = null;
	let back: Panel = null;
	function openPanel(p: Panel) {
		if (panel === null) opener = document.activeElement as HTMLElement | null;
		panel = p;
		sound('tap');
	}
	function openSpace(i: number) {
		back = panel === 'wallet' ? 'wallet' : null;
		selected = i;
		openPanel('space');
	}
	function openPlayer(id: string) {
		if (id === me && playing) return openPanel('wallet');
		who = id;
		openPanel('player');
	}
	function openTrade(id = '') {
		tradeWith = id;
		openPanel('trade');
	}
	function close() {
		selected = -1;
		embargoPick = false;
		if (back) {
			panel = back;
			back = null;
			return;
		}
		panel = null;
		setTimeout(() => {
			const at = document.activeElement;
			if (at && at !== document.body && at.isConnected) return;
			// The opener, unless it is gone or now disabled (the Tigrinho after a bet): then the dock.
			if (opener?.isConnected && !(opener as HTMLButtonElement).disabled) opener.focus(quietly());
			else dockEl?.querySelector<HTMLElement>('.dock-body button:not(:disabled)')?.focus(quietly());
		}, SHEET_OUT + 60);
	}

	// ---- what my spaces can do now ----
	const can = $derived({
		build: new Set(match.mine.build),
		sell: new Set(match.mine.sell),
		mortgage: new Set(match.mine.mortgage),
		unmortgage: new Set(match.mine.unmortgage)
	});
	const buildCost = (i: number) => {
		const g = match.groups[match.board[i].group];
		return match.discount ? g.build / 2 : g.build;
	};
	const myProps = $derived(match.board.map((sp, i) => ({ sp, i })).filter(({ i }) => match.owner[i] === me));
	const hand = $derived(mine?.hand ?? []);
	const playable = (id: string) => {
		if (!myTurn) return false;
		switch (id) {
			case 'habeas':
				return match.phase === 'roll' && !!mine?.in_jail;
			case 'catraia':
				return match.phase === 'roll' && !mine?.in_jail;
			case 'promo':
				return (match.phase === 'roll' || match.phase === 'done') && !match.discount;
			case 'embargo':
				return (match.phase === 'roll' || match.phase === 'done') && !match.embargo;
		}
		return false;
	};
	const usableNow = $derived(hand.filter(playable).length);
	// Why a neighborhood of mine can't get a construction now (empty when it can, and while
	// raising money: nobody asks then).
	function whyNotBuild(i: number): string {
		const sp = match.board[i];
		if (myTurn && match.phase !== 'roll' && match.phase !== 'done') return '';
		if (sp.kind !== 'prop' || can.build.has(i)) return '';
		const group = match.board.map((b, j) => ({ b, j })).filter(({ b }) => b.kind === 'prop' && b.group === sp.group);
		if (group.some(({ j }) => match.owner[j] !== me)) return `Complete o grupo ${match.groups[sp.group].name} para construir.`;
		if (match.level[i] >= 4) return 'Prédio pronto: o máximo.';
		if (group.some(({ j }) => match.mortgaged[j])) return 'Tire o grupo da hipoteca para construir.';
		const low = group.reduce((m, { j }) => Math.min(m, match.level[j]), 9);
		if (match.level[i] > low) return 'Construa por igual: primeiro nos outros bairros do grupo.';
		if (!myTurn) return 'Construa na sua vez.';
		return `Falta dinheiro: ${money(buildCost(i))}.`;
	}
	// Groups where one tap can raise every lowest space by one level.
	const groupBuilds = $derived(
		match.groups
			.map((g, k) => {
				const spaces = match.board.map((b, j) => ({ b, j })).filter(({ b }) => b.kind === 'prop' && b.group === k);
				const low = Math.min(...spaces.map(({ j }) => match.level[j]));
				const next = spaces.filter(({ j }) => match.level[j] === low).map(({ j }) => j);
				const cost = next.reduce((t, j) => t + buildCost(j), 0);
				return { g, k, next, cost };
			})
			.filter(({ next, cost }) => next.length > 1 && next.every((j) => can.build.has(j)) && (mine?.cash ?? 0) >= cost)
	);
	async function buildGroup(next: number[]) {
		for (const j of next) if (!(await send({ type: 'build', space: j }))) return;
	}
	const embargoGroups = $derived(
		match.groups
			.map((g, k) => ({ g, k }))
			.filter(({ k }) => match.board.some((sp, i) => sp.kind === 'prop' && sp.group === k && match.owner[i] && match.owner[i] !== me))
	);
	async function play(id: string) {
		if (id === 'embargo') {
			embargoPick = true;
			return;
		}
		if (await send({ type: 'play', card: id })) close();
	}

	// ---- what happened: sounds, announcements, the ticker ----
	const focusOnMount = (node: HTMLElement) => node.focus({ preventScroll: true });
	const reveal = (node: HTMLElement) => node.scrollIntoView({ behavior: ms(1) ? 'smooth' : 'auto', block: 'nearest' });
	const announcer = new Announcer(() => match.phase);
	let live = $state('');
	let spoken: string[] = [];
	let speakTimer: ReturnType<typeof setTimeout> | undefined;
	// Screen readers hear what happened, a batch at a time (cleared first, so the same
	// words are spoken again).
	function say(text: string) {
		spoken.push(text);
		clearTimeout(speakTimer);
		live = '';
		speakTimer = setTimeout(() => {
			live = spoken.join(' ');
			spoken = [];
		}, 80);
	}
	// ---- the news, one thing at a time ----
	// New events play in order: the dice tumble and rest so everyone reads them, then the
	// pawn walks space by space, and a card is read before anything moves again. The
	// news of each thing (ticker, history, the dock) waits until it shows. More than a
	// roll behind (a phone that slept), the older moves jump so the screen catches up.
	// The bots wait for this too (api/games/manaux/pace.go).
	let at = $state<Record<string, number>>({}); // where pawns stand on screen, while news plays
	let dice = $state({ seq: 0, values: [0, 0], player: '' }); // the dice on the table
	let dockDice = $state({ seq: 0, values: [0, 0], player: '' }); // the same, in the dock, once they land
	let rollFx = $state<{ seq: number; dice: number[]; stuck: boolean } | null>(null); // the dice over the board
	let walker = $state(''); // whose dice or walk is showing
	let walking = $state(false); // false while the dice show, true while the pawn walks
	let shownSeq = $state(Infinity); // the newest event shown, while newer ones wait
	let lastSeq = -1;
	let newsPlaying = false;
	let waiting: { seq: number; view: typeof view }[] = []; // views not told yet, by their newest event
	let alive = true;
	$effect(() => () => {
		alive = false;
	});
	const nextNews = () => view.events.find((e) => e.seq > lastSeq);
	// When both dice have stopped, on either board (Scene.svelte, .d2).
	const LANDED = reducedMotion ? 0 : 950;
	const wait = (n: number) => new Promise<void>((done) => (document.hidden || !alive ? done() : setTimeout(done, n)));
	// What is on screen full screen (a card...) is read before anything moves.
	async function readFirst() {
		for (let t = 0; announcer.current && alive && !document.hidden && t < 8000; t += 100) await wait(100);
	}
	const spotOf = (id: string) => at[id] ?? match.players.find((p) => p.id === id)?.at ?? 0;
	// fresh: back to that zoom even if someone pinched closer (a turn or a roll begins).
	// inward: the camera leans toward the map, where the 3D dice land (on the other board
	// they tumble over everything).
	function look(id: string, space: number, zoom?: number, fresh = false, inward = 0) {
		if (follow && id) board?.focus(space, zoom, fresh, inward);
	}
	// The free view lets go of the pawns: the camera backs off to the whole board, turning
	// around its middle, and stays wherever the player takes it. Following again goes back
	// to whoever plays now.
	function toggleFollow() {
		follow = !follow;
		if (follow) board?.focus(spotOf(match.turn), 0.9);
		else board?.overview();
	}
	// Whose dice or walk comes next in the news: until it shows, the dock says that instead of
	// offering what came before it.
	function whoMoves() {
		const e = view.events.find((x) => x.seq > lastSeq && (x.type === 'roll' || x.type === 'move'));
		walker = e?.player ?? '';
		walking = e?.type === 'move';
	}
	// The news up to seq has shown: the screen moves to the newest view that ends there.
	function catchUp(seq: number) {
		const k = waiting.findLastIndex((w) => w.seq <= seq);
		if (k < 0) return;
		shown = waiting[k].view;
		waiting = waiting.slice(k + 1);
	}
	// Before the screen updates, so nothing shows ahead of its time even for a frame.
	$effect.pre(() => {
		const v = view;
		untrack(() => {
			const last = v.events.at(-1)?.seq ?? 0;
			if (lastSeq < 0) {
				lastSeq = last;
				const roll = v.events.findLast((e) => e.type === 'roll');
				dice = dockDice = { seq: roll?.seq ?? 0, values: v.dice, player: roll?.player ?? '' };
				cheiaShown = v.cheia;
			}
			if (last <= lastSeq && !waiting.length) {
				shown = v;
				return;
			}
			waiting.push({ seq: last, view: v });
			if (newsPlaying) return;
			shownSeq = lastSeq;
			whoMoves();
			playNews();
		});
	});
	async function playNews() {
		newsPlaying = true;
		try {
			for (let e = nextNews(); e && alive; e = nextNews()) {
				const seq = e.seq;
				const late = document.hidden || view.events.some((x) => x.seq > seq && x.type === 'roll');
				if (e.type !== 'roll') shownSeq = seq; // a roll is told when the dice stop
				lastSeq = seq;
				await show(e, late);
				catchUp(seq);
				whoMoves();
			}
		} finally {
			newsPlaying = false;
			walker = '';
			rollFx = null;
			catchUp(Infinity);
			shownSeq = Infinity;
			at = {};
			cheiaShown = shown.cheia;
		}
	}
	async function show(e: GameEvent, late: boolean) {
		const id = e.player ?? '';
		switch (e.type) {
			case 'roll': {
				if (!late) {
					await readFirst();
					sound('tap');
					look(id, spotOf(id), 1.15, true, 45);
				}
				dice = { seq: e.seq, values: e.dice ?? [], player: id };
				if (!late) {
					// The dice tumble over the board, wherever the camera is, and rest a moment. What
					// they say (the dock, the history) comes when they stop.
					const p = match.players.find((x) => x.id === id);
					const d = e.dice ?? [];
					rollFx = { seq: e.seq, dice: d, stuck: !!p?.in_jail && p.jail_tries < 2 && d[0] !== d[1] };
					if (id === me) rollFeel(d);
					await wait(LANDED);
				}
				dockDice = dice;
				shownSeq = e.seq;
				react(e);
				if (late) return;
				await wait(PACE.roll - LANDED);
				rollFx = null;
				return;
			}
			case 'move': {
				const steps = e.amount ?? 0;
				const n = match.board.length;
				if (!late) await readFirst();
				react(e);
				if (late || reducedMotion || steps === 0 || Math.abs(steps) > PACE.walk) {
					at[id] = e.space;
					look(id, e.space);
					if (!late) await wait(PACE.land);
					return;
				}
				walker = id;
				walking = true;
				const from = (((e.space - steps) % n) + n) % n;
				for (let k = 1; k <= Math.abs(steps) && alive; k++) {
					const space = (from + Math.sign(steps) * k + n) % n;
					at[id] = space;
					look(id, space);
					await wait(PACE.step);
				}
				await wait(PACE.land);
				return;
			}
			case 'jail':
				react(e);
				at[id] = e.space;
				if (!late) look(id, e.space);
				if (!late && id === me) haptic('warning');
				return;
			case 'turn':
				react(e);
				if (!late) look(id, spotOf(id), 0.9, true);
				return;
			case 'build':
				react(e);
				if (!late) look(id, e.space);
				return;
			case 'tigrinho':
				// My reels are still turning in their sheet: nothing else may tell first.
				if (id === me && panel === 'tigrinho' && !late) await wait(REELS_MS);
				react(e);
				return;
			default:
				react(e);
				if (!late) feelMoney(e);
		}
	}

	// ---- what I feel (haptics) and the coins of a rent ----
	// My dice: a tap as they leave my hand, a thud as each one lands, a cheer for a double.
	// The 3D board says when each die lands; the CSS dice land on a fixed beat.
	let myDice: number[] = [];
	let myRollUntil = 0;
	function rollFeel(d: number[]) {
		haptic('tap');
		myDice = d;
		myRollUntil = performance.now() + PACE.roll;
		if (!rich || reducedMotion) for (const k of [0, 1]) setTimeout(() => dieLanded(k), 560 + k * 90);
	}
	function dieLanded(k: number) {
		if (performance.now() > myRollUntil) return;
		haptic('thud');
		if (k === 1 && myDice[0] === myDice[1]) setTimeout(() => haptic('success'), 160);
	}
	function feelMoney(e: GameEvent) {
		if (e.type === 'buy' && e.player === me) haptic('success');
		if (e.type !== 'pay' || !e.text?.startsWith('Aluguel') || !e.player || !e.to || e.to === 'bank') return;
		if (e.player === me) {
			haptic('warning');
			coins(me, e.to);
		} else if (e.to === me) {
			haptic('success');
			coins(e.player, me);
		}
	}
	// Coins fly from who pays to who gets the rent: between the pawns on the 3D board,
	// between their chips at the top otherwise. They never hold up the news.
	let flying = $state<{ id: number; x0: number; y0: number; x1: number; y1: number; d: number }[]>([]);
	let coinId = 0;
	function coins(from: string, to: string) {
		if (reducedMotion) return;
		if (rich && board?.coins) return board.coins(from, to);
		const chip = (id: string) => strip?.querySelector<HTMLElement>(`[data-player="${id}"]`)?.getBoundingClientRect();
		const [a, b] = [chip(from), chip(to)];
		if (!a || !b) return;
		const batch = [0, 1, 2, 3, 4].map((n) => ({
			id: ++coinId,
			x0: a.left + a.width / 2 - 7 + (n - 2) * 3,
			y0: a.top + a.height / 2 - 7,
			x1: b.left + b.width / 2 - 7,
			y1: b.top + b.height / 2 - 7,
			d: n * 70
		}));
		flying = [...flying, ...batch];
		setTimeout(() => (flying = flying.filter((c) => !batch.includes(c))), 1100);
	}

	const riverText = (cheia: boolean) =>
		cheia ? 'Beira-rio cobra metade do aluguel; barcos cobram o dobro.' : 'A praia apareceu: beira-rio cobra o dobro; barcos cobram metade.';

	const SPOKEN = ['turn', 'roll', 'start', 'buy', 'skip', 'inflation', 'pay', 'debt', 'gain', 'card', 'jail', 'free', 'pot', 'trade', 'offer', 'cover', 'reject', 'bankrupt', 'over', 'river', 'tigrinho', 'cofre_yield', 'lei', 'zf'];
	function react(e: GameEvent) {
		if (SPOKEN.includes(e.type) && (e.type !== 'offer' || e.to === me)) say(story(e));
		switch (e.type) {
			case 'turn':
				if (e.player === me) {
					sound('turn');
					haptic('select');
				}
				break;
			case 'buy':
				sound('reveal');
				break;
			case 'jail':
				sound('rollback');
				break;
			case 'card': {
				const c = cardById[e.card ?? ''];
				if (!c) break;
				sound('push');
				announcer.push({
					kicker: `${Name(e.player)} · ${decks[c.deck].name}`,
					title: c.title,
					text: inflateText(c.keep ? `${c.text.replace(/^Guarde\. /, '')} Foi para a mão.` : c.text, match.inflation),
					tone: decks[c.deck].color,
					art: c.id,
					faces: e.player ? [e.player] : []
				});
				break;
			}
			case 'tigrinho':
				// My own result shows in the Tigrinho sheet; if it was closed, here.
				if (e.player === me && panel !== 'tigrinho') {
					const won = (e.amount ?? 0) > 0;
					announcer.push({
						kicker: `Tigrinho · ${e.dice?.join(' ')}`,
						title: `Você ${won ? 'ganhou' : 'perdeu'} ${money(Math.abs(e.amount ?? 0))}`,
						text: `Apostou ${money(e.stake ?? 0)}.`,
						tone: '#ff8a1f'
					});
				}
				if (e.player !== me) {
					const won = (e.amount ?? 0) > 0;
					sound(won ? 'reveal' : 'rollback');
					if (!people[e.player ?? '']?.is_bot) {
						announcer.push({
							kicker: `Tigrinho · ${e.dice?.join(' ')}`,
							title: `${Name(e.player)} ${won ? 'ganhou' : 'perdeu'} ${money(Math.abs(e.amount ?? 0))}`,
							text: `Apostou ${money(e.stake ?? 0)}.`,
							tone: '#ff8a1f',
							faces: e.player ? [e.player] : []
						});
					}
				}
				break;
			case 'inflation':
				sound('push');
				announcer.push({
					kicker: 'IPCA de Manaus',
					title: `Tudo subiu ${match.extras.inflation_step}%`,
					text: `Aluguéis e o dinheiro das cartas agora valem ${e.amount}% do começo da partida. Preços de compra e de construção não mudam.`,
					tone: '#ff7a6b'
				});
				break;
			case 'river':
				cheiaShown = e.text === 'cheia';
				announcer.push({ kicker: 'O rio virou', title: e.text === 'cheia' ? 'Cheia' : 'Vazante', text: riverText(e.text === 'cheia'), tone: '#8fd3e8' });
				break;
			case 'trade':
				sound('deploy');
				announcer.push({ kicker: 'Troca feita', title: `${Name(e.player)} e ${first(e.to)}`, text: tradeSides(e), tone: '#f2c230', faces: [e.player ?? '', e.to ?? ''] });
				break;
			case 'offer':
				if (e.to === me) {
					sound('chat');
					haptic('select');
				}
				break;
			case 'bankrupt':
				sound('lose');
				announcer.push({ kicker: 'Falência', title: `${Name(e.player)} faliu`, text: ends(e) ? 'A partida acaba aqui.' : 'Está fora da partida e fica assistindo.', tone: '#e23d3d', faces: e.player ? [e.player] : [] });
				break;
			case 'over':
				sound(e.player === me ? 'win' : 'lose');
				announcer.push({
					kicker: endedBy(e),
					title: `${Name(e.player)} venceu!`,
					text: `Patrimônio de ${money(e.amount ?? 0)}.`,
					tone: '#f2c230',
					faces: e.player ? [e.player] : []
				});
				break;
		}
	}

	// How the match ended: only the host can end it early, so the host reads it was them.
	const endedBy = (e?: GameEvent) => (e?.text !== 'host' ? 'Fim da partida' : isHost ? 'Você terminou a partida' : 'O host terminou a partida');

	// Whether this bankruptcy is the one that ends the match.
	const ends = (e: GameEvent) => view.events.some((x) => x.seq > e.seq && x.type === 'over' && x.text === 'last') && !view.events.some((x) => x.seq > e.seq && x.type === 'turn');
	// A payment's reason, to read inside parentheses or after a colon.
	const reason = (text = '') => text.replace(' (aluguel social: metade)', ', aluguel social pela metade');

	function story(e: GameEvent): string {
		const p = Name(e.player);
		const sp = spaceName(e.space);
		switch (e.type) {
			case 'begin':
				return `A partida começou. ${p} abre a rodada.`;
			case 'turn':
				return e.player === me ? 'Sua vez!' : `Vez de ${first(e.player)}.`;
			case 'roll':
				return `${p} tirou ${e.dice?.[0]} + ${e.dice?.[1]}${e.dice?.[0] === e.dice?.[1] ? ' (dupla!)' : ''}.`;
			case 'start':
				return `${p} passou pelo Encontro das Águas: +${money(e.amount ?? 0)}.`;
			case 'buy':
				return `${p} comprou ${sp} por ${money(e.amount ?? 0)}.`;
			case 'skip':
				return `${p} deixou ${sp} com o banco.`;
			case 'pay':
				if (!e.to) return `${p} pagou ${money(e.amount ?? 0)} para o Fundo do Igarapé (${reason(e.text)}).`;
				if (e.to === 'bank') return `${p} pagou ${money(e.amount ?? 0)} ao banco (${reason(e.text)}).`;
				if (e.text?.startsWith('Aluguel'))
					return `${p} pagou ${money(e.amount ?? 0)} de aluguel por ${sp} para ${first(e.to)}${e.text.includes('social') ? ' (aluguel social: metade)' : ''}.`;
				return `${p} pagou ${money(e.amount ?? 0)} para ${first(e.to)} (${reason(e.text)}).`;
			case 'debt':
				return `${p} deve ${money(e.amount ?? 0)} (${reason(e.text)}) e precisa levantar dinheiro.`;
			case 'gain':
				return `${p} recebeu ${money(e.amount ?? 0)}: ${e.text}.`;
			case 'card':
				return `${p} tirou “${cardById[e.card ?? '']?.title ?? ''}”.`;
			case 'choice':
				return `${p} está escolhendo entre duas cartas.`;
			case 'lei':
				return `${p} recebeu ${money(e.amount ?? 0)} pela Lei de Informática.`;
			case 'jail':
				return `${p} foi parar na Djalma Batista.`;
			case 'free':
				return `${p} tirou dupla e saiu da Djalma Batista.`;
			case 'pot':
				return `${p} levou ${money(e.amount ?? 0)} do Fundo do Igarapé!`;
			case 'zf':
				return `${p} chegou na Zona Franca: construção pela metade nesta vez.`;
			case 'build':
				return `${p} construiu em ${sp}: ${match.levels[e.amount ?? 0]}${e.stake ? ` (${money(e.stake)})` : ''}.`;
			case 'sell':
				return `${p} vendeu uma construção em ${sp}${e.stake ? ` por ${money(e.stake)}` : ''}.`;
			case 'mortgage':
				return `${p} hipotecou ${sp}.`;
			case 'unmortgage':
				return `${p} tirou ${sp} da hipoteca.`;
			case 'offer':
				return `${p} propôs uma troca para ${first(e.to)}.`;
			case 'reject':
				return e.to === me ? `${p} recusou sua proposta de troca.` : `${p} recusou a proposta de ${first(e.to)}.`;
			case 'trade':
				return tradeStory(e);
			case 'play':
				return `${p} usou “${cardById[e.card ?? '']?.title ?? ''}”${e.card === 'embargo' ? ` no grupo ${match.groups[e.amount ?? 0]?.name}` : ''}.`;
			case 'cover':
				if (e.text === 'pick') return e.player === me ? 'O host escolheu seu personagem.' : `O host escolheu o personagem de ${first(e.player)}.`;
				if (e.text === 'trade') return `O host recusou a troca por ${first(e.player)}.`;
				return `O host está jogando por ${first(e.player)}.`;
			case 'bankrupt':
				return `${p} faliu.`;
			case 'river':
				return `O rio virou: ${e.text}.`;
			case 'inflation':
				return `O IPCA subiu ${match.extras.inflation_step}%: aluguéis e cartas agora valem ${e.amount}% do começo.`;
			case 'tigrinho':
				return `${p} jogou ${money(e.stake ?? 0)} no Tigrinho (${e.dice?.join(' ')}) e ${(e.amount ?? 0) > 0 ? `ganhou ${money(e.amount ?? 0)}` : `perdeu ${money(-(e.amount ?? 0))}`}.`;
			case 'deposit':
				return `${p} guardou ${money(e.amount ?? 0)} no cofrinho.`;
			case 'withdraw':
				return e.stake
					? `${p} abriu o cofrinho antes da hora para pagar uma dívida: recebeu ${money(e.amount ?? 0)} e pagou ${money(e.stake)} de multa.`
					: `${p} resgatou ${money(e.amount ?? 0)} do cofrinho.`;
			case 'cofre_yield':
				return e.player === me ? `Seu cofrinho rendeu ${money(e.amount ?? 0)}.` : `O cofrinho de ${first(e.player)} rendeu ${money(e.amount ?? 0)}.`;
			case 'over':
				return e.text === 'host' ? `${endedBy(e)}: ${first(e.player)} venceu.` : `${p} venceu a partida.`;
		}
		return '';
	}
	function tradeStory(e: GameEvent): string {
		const t = e.trade;
		return t ? `Troca: ${tradeSides(e)}` : `${Name(e.player)} e ${first(e.to)} fizeram uma troca.`;
	}
	function tradeSides(e: GameEvent): string {
		const t = e.trade;
		if (!t) return '';
		return `${Name(t.from)} deu ${tradeSummary(t.give_spaces, t.give_money)} e ${first(t.to)} deu ${tradeSummary(t.get_spaces, t.get_money)}.`;
	}
	// Who still bets: my own Tigrinho line waits for the reels to stop.
	const ticker = $derived(
		latest.events
			.filter((e) => e.seq <= shownSeq)
			.reverse()
			.filter((e) => !['move', 'land', 'turn', 'choice'].includes(e.type) && story(e))
			.filter((e) => !(panel === 'tigrinho' && e.type === 'tigrinho' && e.player === me))
			.slice(0, 2)
	);

	// Newest turn first, each under its own "Vez de …" line, newest event first inside it.
	const history = $derived.by(() => {
		const turns: GameEvent[][] = [[]];
		for (const e of latest.events) {
			if (e.seq > shownSeq || ['move', 'land'].includes(e.type) || (e.type !== 'turn' && !story(e))) continue;
			if (e.type === 'turn') turns.push([e]);
			else turns[turns.length - 1].push(e);
		}
		return turns.reverse().flatMap((t) => (t[0]?.type === 'turn' ? [t[0], ...t.slice(1).reverse()] : [...t].reverse()));
	});
	// What just happened to me since I last moved, said above "Encerrar a vez" (a double's
	// first half is old news by then).
	const turnNews = $derived.by(() => {
		if (!myTurn || match.phase !== 'done') return '';
		const from = match.events.findLastIndex((e) => ['turn', 'roll'].includes(e.type) || (e.type === 'play' && e.card === 'catraia'));
		const news = match.events.slice(from + 1).findLast((e) => ['pay', 'gain', 'card', 'pot', 'zf', 'lei', 'jail', 'buy', 'skip', 'start', 'build'].includes(e.type));
		if (news) return story(news);
		if (match.events[from]?.type === 'roll' && mine?.in_jail) return `Não deu dupla: você continua preso (tentativa ${mine.jail_tries} de 3).`;
		return '';
	});
	// A board too short for the news over it (small phones, most of all on my turn): the dock
	// says the latest instead. As my turn begins, first what someone paid me meanwhile.
	let arenaH = $state(0);
	const quiet = $derived(arenaH > 0 && arenaH <= 260);
	// The line over the board already says it: twice would only take room from the board.
	const told = $derived(!quiet && !!ticker[0] && story(ticker[0]) === turnNews);
	const lately = $derived.by(() => {
		if (!quiet || turnNews || match.phase === 'pick' || match.phase === 'over') return null;
		const news = latest.events.filter((e) => e.seq <= shownSeq);
		const turn = news.findLastIndex((e) => e.type === 'turn');
		if (myTurn && turn >= 0 && news[turn].player === me && turn === news.length - 1) {
			const before = news.slice(news.slice(0, turn).findLastIndex((e) => e.type === 'turn' && e.player === me) + 1, turn);
			const paid = before.findLast((e) => e.type === 'pay' && e.to === me);
			if (paid) return paid;
		}
		return ticker[0] ?? null;
	});

	// ---- playing for someone who left ----
	// The server says for whom and how long the table must still be quiet (standin.go).
	let coverReady = $state(false);
	$effect(() => {
		const c = view.cover;
		coverReady = false;
		if (!isHost || !c) return;
		const t = setTimeout(() => (coverReady = true), c.wait_ms ? c.wait_ms + 500 : 0);
		return () => clearTimeout(t);
	});
	const cover = $derived.by(() => {
		const c = view.cover;
		if (!isHost || !c || !coverReady || walker || shown !== view) return '';
		const who = c.who.map(first);
		const names = who.length > 1 ? `${who.slice(0, -1).join(', ')} e ${who.at(-1)}` : who[0];
		return c.why === 'pick' ? `Escolher por ${names}` : c.why === 'trade' ? `Recusar a troca por ${names}` : `Jogar por ${names}`;
	});

	// ---- the dock ----
	const pendingSpace = $derived(match.pending >= 0 ? match.board[match.pending] : null);
	const dockKey = $derived(`${match.phase}:${match.turn}:${myTurn}:${!!walker}`);
	// Buying without the money at hand: what is missing, and whether selling and mortgaging
	// would cover it (a locked cofrinho doesn't open for this).
	const price = $derived(pendingSpace?.price ?? 0);
	const missing = $derived(Math.max(0, price - (mine?.cash ?? 0)));
	const canCover = $derived.by(() => {
		const locked = mine?.cofre_lock ? mine.cofre - Math.floor((mine.cofre * match.extras.cofre_fee) / 100) : 0;
		return match.mine.raisable - locked >= price;
	});
	// After the dock changes (an action went through), the keyboard focus goes to its
	// first button instead of falling back to the top of the page.
	let dockEl = $state<HTMLElement>();
	// The ring around it is only for who plays with a keyboard.
	let keyboard = false;
	const quietly = (): FocusOptions => ({ preventScroll: true, focusVisible: keyboard }) as FocusOptions;
	$effect(() => {
		void dockKey;
		tick().then(() => {
			const at = document.activeElement;
			if (panel !== null || (at && at !== document.body && at.isConnected)) return;
			dockEl?.querySelector<HTMLElement>('.dock-body button:not(:disabled)')?.focus(quietly());
		});
	});
	const waitingFor = $derived.by(() => {
		switch (match.phase) {
			case 'roll':
				return current?.in_jail ? 'está preso na Djalma Batista' : 'vai jogar os dados';
			case 'buy':
				return `decide se compra ${pendingSpace?.name ?? ''}`;
			case 'card':
				return 'está escolhendo uma carta';
			case 'debt':
				return 'está levantando dinheiro para pagar uma dívida';
			case 'done':
				return 'está construindo e negociando';
		}
		return '';
	});
	const owed = $derived(Math.max(0, (match.debt?.amount ?? 0) - (mine?.cash ?? 0)));
	const tradeIn = $derived(match.trade && match.trade.to === me ? match.trade : null);
	const tradeOut = $derived(match.trade && match.trade.from === me ? match.trade : null);
	const tradeNotes = $derived(tradeIn ? groupNotes(groupChanges(match, me, tradeIn.from, tradeIn.get_spaces, tradeIn.give_spaces), first(tradeIn.from)) : []);
	const listSpaces = (spaces: number[]) => spaces.map(spaceName).join(', ');
	const tradeSummary = (give: number[], giveMoney: number) =>
		[listSpaces(give), giveMoney ? money(giveMoney) : ''].filter(Boolean).join(' + ') || 'nada';
	// My latest Tigrinho bet, for the tiger's face on the button.
	const lastBet = $derived(match.events.findLast((e) => e.type === 'tigrinho' && e.player === me));
	const roundPct = $derived(Math.round(((match.round - 1) / match.max_rounds) * 100));
	const nextIpca = $derived(nextInflation(match.round, match.max_rounds, match.extras.inflation_every));

	// The clocks of guard: started before the change is on screen.
	$effect.pre(() => {
		void [panel, embargoPick, confirmEnd, match.phase === 'over', match.phase === 'pick'];
		movedAt = performance.now();
	});
	$effect.pre(() => {
		void [dockKey, !!tradeIn, cover, confirmBankrupt];
		dockAt = performance.now();
	});
	$effect.pre(() => {
		void [announcer.current, match.phase === 'over'];
		newsAt = performance.now();
	});
</script>

<svelte:window onkeydown={() => (keyboard = true)} onpointerdown={() => (keyboard = false)} onclickcapture={guard} />

<div class="bm" inert={covered || match.phase === 'pick'}>
	<header class="bar">
		<a class="back" href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		<Title size={22} />
		<span class="bar-actions">
			<button class="pill" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'} aria-pressed={feel.sound}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
			<button class="pill" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
				<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
			</button>
			<button class="pill" onclick={() => openPanel('menu')} aria-label={isHost ? 'Menu da partida: regras, histórico, música e encerrar' : 'Menu da partida: regras, histórico e música'}>
				<GIcon name="menu" size={20} />
			</button>
		</span>
	</header>

	<!-- Everyone at the table: photo (with the online dot), character, money -->
	<div class="players" class:fit={match.players.length <= 3} class:many={match.players.length > 3} class:more={match.players.length > 4} style="--n:{match.players.length}" role="group" aria-label="Jogadores" bind:this={strip}>
		{#each match.players as p, k (p.id)}
			<button
				class="pl"
				class:turn={match.turn === p.id && match.phase !== 'over' && match.phase !== 'pick'}
				class:out={p.out}
				style="--c:{colors[p.id]}"
				onclick={() => openPlayer(p.id)}
				data-player={p.id}
				aria-label="{Name(p.id)}: {money(p.cash)}, em {spaceName(spotOf(p.id))}{people[p.id]?.online ? ', online' : ''}"
				in:fly={{ y: -10, delay: ms(k * 60), duration: ms(260) }}
			>
				<span class="ph">
					{#if people[p.id]}<Avatar
							user={people[p.id]}
							size={match.players.length <= 3 ? 28 : 24}
							radius={match.players.length <= 3 ? 14 : 12}
							online={people[p.id].is_bot ? undefined : people[p.id].online}
						/>{/if}
					<!-- eslint-disable-next-line svelte/no-at-html-tags -->
					{#if p.char}<span class="mini">{@html charSvg(p.char, 18)}</span>{/if}
					{#if !p.out && p.rank === 1 && match.leader === p.id}<span class="crown" title="Em primeiro lugar"><GIcon name="crown" size={13} /></span>{/if}
					{#if p.in_jail}<span class="jail-badge" title="Na Djalma Batista"><GIcon name="lock" size={11} /></span>{/if}
				</span>
				<span class="tx">
					<span class="nm">
						{p.id === me ? 'Você' : first(p.id)}
					</span>
					<b class:long={moneyShort(p.cash).length > 10}>{#if p.out}Faliu{:else}<Money value={p.cash} short />{/if}</b>
				</span>
				{#if p.behind && !p.out}<span class="help" title="Na metade de baixo do ranking: recebe ajudas"><GIcon name="up" size={11} /></span>{/if}
			</button>
		{/each}
	</div>

	{#each flying as c (c.id)}
		<i class="coin-fly" style="--x0:{c.x0}px;--y0:{c.y0}px;--x1:{c.x1}px;--y1:{c.y1}px;--d:{c.d}ms" aria-hidden="true"></i>
	{/each}

	<div class="arena" bind:clientHeight={arenaH}>
		{#if rich && Board3D}
			<Board3D bind:this={board} {match} {people} {colors} {mySeat} {selected} {at} {dice} onselect={openSpace} ondie={dieLanded} onfail={boardFailed} />
		{:else if wants3d}
			<div class="board-wait" aria-hidden="true"></div>
		{:else}
			<Board bind:this={board} {match} {people} {colors} {mySeat} {selected} {at} {dice} onselect={openSpace} />
		{/if}

		<!-- status of the match and the latest news, over the board -->
		<div class="hud-top">
		<div class="status-row">
			<span class="sp round">
				<span><span class="lbl">Rodada</span> <b>{match.round}</b>/{match.max_rounds}</span>
				<i class="bar-fill" style="width:{roundPct}%"></i>
			</span>
			<button
				class="sp river"
				class:low={!match.cheia}
				onclick={() => openPanel('rules')}
				aria-label="Rio na {match.cheia ? 'cheia' : 'vazante'}, vira em {match.river_in} {match.river_in === 1 ? 'rodada' : 'rodadas'}. Ver as regras"
			>
				<GIcon name="wave" size={14} />{match.cheia ? 'Cheia' : 'Vazante'}<span class="lbl"> · vira em {match.river_in}</span>
			</button>
			<button class="sp pot" onclick={() => openPanel('rules')} aria-label="Fundo do Igarapé: {money(match.pot)}. Ver as regras"
				><GIcon name="coin" size={14} /><span class="lbl">Igarapé</span> <span class="cut"><Money value={match.pot} short /></span></button
			>
			{#if match.discount}<span class="sp hot" in:scale={{ duration: ms(240), easing: backOut }}><span class="cut">Construção −50%</span></span>{/if}
			{#if match.embargo}<span class="sp emb" in:scale={{ duration: ms(240), easing: backOut }}><span class="cut">Embargo: {match.groups[match.embargo.group].name}</span></span>{/if}
		</div>
		<button class="ticker" onclick={() => openPanel('history')} aria-label="{ticker[0] ? story(ticker[0]) : ''} Ver o histórico da partida">
			{#each ticker as e, i (e.seq)}
				<span class="tk" class:latest={i === 0} in:fly={{ x: -16, duration: ms(240) }}>
					{#if e.player && people[e.player]}<Avatar user={people[e.player]} size={16} radius={8} />{/if}
					<span class="tx1">{story(e)}</span>
				</span>
			{/each}
		</button>
		</div>
		{#if rollFx}
			{#key rollFx.seq}
				{@const [a, b] = rollFx.dice}
				<div class="rollfx" class:rich aria-hidden="true" out:fade={{ duration: ms(250) }}>
					<span class="pair">
						{#each rollFx.dice as v, k (k)}<span class="d2" style="background-image:{pipBg(v)};--k:{k}"></span>{/each}
					</span>
					<b class="sum" class:double={a === b}
						>{#if rollFx.stuck}<small>Não deu dupla</small>{:else}{a + b}{#if a === b}<small>dupla!</small>{/if}{/if}</b
					>
				</div>
			{/key}
		{/if}
		<div class="cam" use:glide={'parent'} role="group" aria-label="Câmera">
			<button onclick={() => board?.overview()} aria-label="Ver o tabuleiro todo"><GIcon name="expand" size={20} /></button>
			<button onclick={() => board?.turn()} aria-label="Girar o tabuleiro"><GIcon name="rotate" size={20} /></button>
			<button onclick={() => board?.tilt()} aria-label="Mudar a inclinação"><GIcon name="tilt" size={20} /></button>
			<button aria-pressed={follow} onclick={toggleFollow} aria-label={follow ? 'Visão livre: parar de seguir os peões' : 'Seguir os peões'}><GIcon name="eye" size={20} /></button>
		</div>
	</div>

	<!-- The dock: what this person can do now -->
	<section class="dock" class:mine={myTurn} bind:this={dockEl} use:glide>
		{#if tradeIn}
			<div class="trade-in" in:fly={{ y: 16, duration: ms(260) }}>
				<div class="t-hd">
					{#if people[tradeIn.from]}<Avatar user={people[tradeIn.from]} size={24} radius={12} />{/if}
					<b>{Name(tradeIn.from)} propõe uma troca</b>
				</div>
				<div class="t-sides">
					{@render tradeSide('Você recebe', tradeIn.give_spaces, tradeIn.give_money)}
					{@render tradeSide('Você dá', tradeIn.get_spaces, tradeIn.get_money)}
				</div>
				{#each tradeNotes as n (n.text)}<p class="t-note" class:bad={n.bad}>{n.text}.</p>{/each}
				<div class="row">
					<button class="btn ghost" disabled={busy} onclick={() => send({ type: 'reject' })}><GIcon name="x" size={16} />Recusar</button>
					<button class="btn gold" disabled={busy} onclick={() => send({ type: 'accept' })}><GIcon name="check" size={16} />Aceitar</button>
				</div>
			</div>
		{:else if tradeOut}
			<div class="trade-in out" in:fly={{ y: 16, duration: ms(260) }}>
				<p>Proposta para <b>{first(tradeOut.to)}</b>: você dá {tradeSummary(tradeOut.give_spaces, tradeOut.give_money)} e recebe {tradeSummary(tradeOut.get_spaces, tradeOut.get_money)}.</p>
				<button class="btn ghost sm" disabled={busy} onclick={() => send({ type: 'cancel' })}>Cancelar proposta</button>
			</div>
		{/if}

		{#if !tradeIn}<div class="dock-hd">
			{#if match.phase === 'over'}
				<span class="who"><GIcon name="flag" size={16} />Fim da partida</span>
			{:else if myTurn}
				<span class="who you"><i class="dot"></i>Sua vez</span>
			{:else if current && match.phase !== 'pick'}
				<span class="who">
					{#if people[current.id]}<Avatar user={people[current.id]} size={20} radius={10} />{/if}Vez de {first(current.id)}
				</span>
			{/if}
			{#if lately}
				<button class="lately" onclick={() => openPanel('history')} aria-label="{story(lately)} Ver o histórico da partida">{story(lately)}</button>
			{/if}
			{#if dockDice.seq && dockDice.player === match.turn}
				{#key dockDice.seq}
					<span class="dice" in:scale={{ start: 0.4, duration: ms(320), easing: backOut }} aria-label="Últimos dados: {dockDice.values[0]} e {dockDice.values[1]}">
						<i>{dockDice.values[0]}</i><i>{dockDice.values[1]}</i>
					</span>
				{/key}
			{/if}
		</div>{/if}

		<!-- An offer to answer takes the dock by itself: the rest comes back with the answer. -->
		{#if !tradeIn}{#key dockKey}
			<div class="dock-body" in:fly={{ y: 10, duration: ms(220), opacity: 1 }}>
				{#if walker}
					<p class="status wait">
						<b>{walker === me ? 'Você' : first(walker)}</b>
						{walking ? 'está andando' : 'jogou os dados'}<span class="dots" aria-hidden="true"><i>.</i><i>.</i><i>.</i></span>
					</p>
				{:else if match.phase === 'over'}
					<p class="status">Veja o ranking final abaixo.</p>
				{:else if myTurn && match.phase === 'roll'}
					{#if mine?.in_jail}
						<div class="alert jail"><GIcon name="lock" size={18} /><span>Preso na Djalma Batista · tentativa {(mine?.jail_tries ?? 0) + 1} de 3{#if mine?.jail_tries === 2}: sem dupla, você paga {money(50_000)} e anda{/if}</span></div>
						<div class="row">
							<button class="btn gold shine" disabled={busy} onclick={() => send({ type: 'roll' })}><GIcon name="dice" size={18} />Tentar dupla</button>
							<button class="btn ghost" disabled={busy || (mine?.cash ?? 0) < 50_000} onclick={() => send({ type: 'pay_jail' })}>Pagar {money(50_000)}</button>
						</div>
						{#if hand.includes('habeas')}<button class="btn ghost block" disabled={busy} onclick={() => play('habeas')}>Usar o habeas corpus</button>{/if}
					{:else}
						<button class="btn gold block big shine" disabled={busy} onclick={() => send({ type: 'roll' })}>
							<GIcon name="dice" size={22} />{match.again ? 'Dupla! Jogar de novo' : 'Jogar dados'}
						</button>
						{#if hand.includes('catraia')}<button class="btn ghost block" disabled={busy} onclick={() => play('catraia')}>Usar a catraia expressa no lugar dos dados</button>{/if}
					{/if}
					{@render extras()}
				{:else if myTurn && match.phase === 'buy' && pendingSpace}
					<MiniDeed {match} space={match.pending} label="Você caiu em · sem dono" onopen={() => openSpace(match.pending)} />
					{#if missing}
						<p class="status">Faltam <b>{money(missing)}</b> para comprar{canCover ? '' : ', e o que você tem não cobre'}.</p>
					{/if}
					<div class="row">
						{#if missing && canCover}
							<button class="btn gold" onclick={() => openPanel('wallet')}><GIcon name="wallet" size={18} />Levantar dinheiro</button>
						{:else}
							<button class="btn gold shine" disabled={busy || missing > 0} onclick={() => send({ type: 'buy' })}>
								<GIcon name="home" size={18} />Comprar {money(price)}
							</button>
						{/if}
						<button class="btn ghost" disabled={busy} onclick={() => send({ type: 'skip' })}>Não comprar</button>
					</div>
					{#if !missing}<p class="small muted center">Sem comprar, o terreno fica com o banco para quem cair aqui depois.</p>{/if}
				{:else if myTurn && match.phase === 'card' && match.choice}
					<p class="status">Você está atrás no ranking: <b>escolha uma das duas</b>.</p>
					<div class="choices">
						{#each match.choice as id, k (id)}
							<button class="choice" disabled={busy} onclick={() => send({ type: 'choose', index: k })}>
								{#if cardById[id]}<CardFace card={cardById[id]} flip delay={k * 160} infl={match.inflation} />{/if}
							</button>
						{/each}
					</div>
				{:else if myTurn && match.phase === 'debt' && match.debt}
					<div class="alert debt">
						<GIcon name="alert" size={20} />
						<span>
							Você deve <b>{money(match.debt.amount)}</b> para {match.debt.to === '' ? 'o Fundo do Igarapé' : match.debt.to === 'bank' ? 'o banco' : first(match.debt.to)} ({reason(match.debt.reason)}).
							{#if owed}Faltam <b>{money(owed)}</b>.{:else}Você já tem o dinheiro.{/if}
						</span>
					</div>
					{#if (mine?.cofre ?? 0) > 0}
						{#if mine?.cofre_lock}
							{@const fee = Math.floor(((mine?.cofre ?? 0) * match.extras.cofre_fee) / 100)}
							<button class="btn pinkb block" disabled={busy} onclick={() => send({ type: 'withdraw' })}>
								<span class="two">Abrir o cofrinho travado<small>+{money((mine?.cofre ?? 0) - fee)} · multa de {money(fee)}</small></span>
							</button>
						{:else}
							<button class="btn pinkb block" disabled={busy} onclick={() => send({ type: 'withdraw' })}><span class="two">Resgatar o cofrinho<small>+{money(mine?.cofre ?? 0)}</small></span></button>
						{/if}
					{/if}
					<div class="row">
						<button class="btn gold" disabled={busy || owed > 0} onclick={() => send({ type: 'pay' })}>Pagar</button>
						{#if match.mine.sell.length || match.mine.mortgage.length}
							<button class="btn ghost" onclick={() => openPanel('wallet')}><GIcon name="wallet" size={16} />Levantar dinheiro</button>
						{/if}
					</div>
					{#if match.mine.raisable >= match.debt.amount}
						<p class="status">Dá para pagar: tudo o que você pode levantar soma {money(match.mine.raisable)}.</p>
					{:else if confirmBankrupt}
						<p class="status">
							Tudo o que sobrar vai para {match.debt.to === '' ? 'o Fundo do Igarapé' : match.debt.to === 'bank' ? 'o banco' : first(match.debt.to)}, e você sai da partida.
						</p>
						<div class="row">
							<button class="btn danger" disabled={busy} onclick={() => send({ type: 'bankrupt' })}>Confirmar falência</button>
							<button class="btn ghost" onclick={() => (confirmBankrupt = false)}>Voltar</button>
						</div>
					{:else}
						<button class="link" onclick={() => (confirmBankrupt = true)}>Não tem como pagar? Declarar falência</button>
					{/if}
				{:else if myTurn && match.phase === 'done'}
					{#if turnNews && !told}<p class="news">{turnNews}</p>{/if}
					{#if match.mine.build.length || usableNow}<div class="tips">
						{#if match.mine.build.length}<button class="tip" onclick={() => openPanel('wallet')}><GIcon name="home" size={14} />Dá para construir</button>{/if}
						{#if usableNow}<button class="tip" onclick={() => openPanel('cards')}><GIcon name="cards" size={14} />{usableNow} carta{usableNow > 1 ? 's' : ''} para usar</button>{/if}
					</div>{/if}
					<button class="btn gold block big" disabled={busy} onclick={() => send({ type: 'end' })}>Encerrar a vez<GIcon name="arrow" size={20} /></button>
				{:else if match.phase !== 'pick' && current}
					<p class="status wait">
						<b>{first(current.id)}</b>
						{waitingFor}<span class="dots" aria-hidden="true"><i>.</i><i>.</i><i>.</i></span>
					</p>
				{/if}
			</div>
		{/key}{/if}
		{#if match.phase !== 'pick'}{@render coverFor()}{/if}
	</section>

	<nav class="tabs" aria-label="Painéis">
		<button onclick={() => openPanel('wallet')}>
			<GIcon name="wallet" size={20} />
			<span>Carteira</span>
			<b><Money value={mine?.cash ?? 0} float /></b>
		</button>
		<button onclick={() => openPanel('cards')}>
			<GIcon name="cards" size={20} />
			<span>Cartas</span>
			{#key hand.length}<b in:scale={{ start: 1.6, duration: ms(300), easing: backOut }}>{hand.length} na mão</b>{/key}
			{#if usableNow}<i class="ping" aria-hidden="true"></i>{/if}
		</button>
		<button onclick={() => openTrade()} disabled={!playing || match.phase === 'pick' || match.phase === 'over' || !!match.trade}>
			<GIcon name="swap" size={20} />
			<span>Trocar</span>
			<b>Propor</b>
		</button>
		<button onclick={() => openPanel('rules')}>
			<GIcon name="book" size={20} />
			<span>Regras</span>
			<b>Como jogar</b>
		</button>
	</nav>

	<!-- The board for the keyboard and screen readers: hidden until it gets the focus. -->
		<nav class="spaces" aria-label="Casas do tabuleiro">
		{#each match.board as sp, i (i)}
			{@const here = match.players.filter((p) => !p.out && p.at === i).map((p) => first(p.id))}
			<button onclick={() => openSpace(i)}>
				{sp.name}{sp.price ? `, ${money(sp.price)}` : ''}{match.owner[i] ? `, dono ${first(match.owner[i])}` : ''}{here.length ? `, aqui: ${here.join(', ')}` : ''}
			</button>
		{/each}
	</nav>
</div>

<!-- Picking characters -->
{#if match.phase === 'pick'}
	<section class="pick" transition:fade={{ duration: ms(200) }} aria-labelledby="pick-title">
		<Title size={44} />
		<h1 id="pick-title" tabindex="-1" use:focusOnMount>{mine?.char ? 'Esperando os outros escolherem…' : 'Escolha seu personagem'}</h1>
		<p class="muted">Cada pessoa joga com um bicho ou personagem da região. Sua foto aparece em cima dele no tabuleiro.</p>
		{@render coverFor()}
		<div class="grid">
			{#each CHARS as c, k (c.id)}
				{@const owner = match.players.find((p) => p.char === c.id)}
				<button
					class="ch"
					class:mine={owner?.id === me}
					disabled={busy || !playing || (!!owner && owner.id !== me)}
					onclick={() => send({ type: 'pick', char: c.id })}
					aria-pressed={owner?.id === me}
					in:scale={{ start: 0.8, delay: ms(k * 35), duration: ms(280), easing: backOut }}
				>
					<!-- eslint-disable-next-line svelte/no-at-html-tags -->
					<span class="art">{@html charSvg(c.id, 56)}</span>
					<span>{c.name}</span>
					{#if owner && people[owner.id]}<span class="taken" in:scale={{ duration: ms(240), easing: backOut }}><Avatar user={people[owner.id]} size={22} radius={11} /></span>{/if}
				</button>
			{/each}
		</div>
		<div class="waiting">
			{#each match.players as p (p.id)}
				<span class="w" class:done={!!p.char}>
					{#if people[p.id]}<Avatar user={people[p.id]} size={28} radius={14} online={people[p.id].is_bot ? undefined : people[p.id].online} />{/if}
					{#if p.char}<i in:scale={{ duration: ms(240), easing: backOut }}><GIcon name="check" size={10} /></i>{/if}
				</span>
			{/each}
		</div>
		{#if isHost}
			{#if confirmEnd === 'cancel'}
				<p class="ask">Cancelar a partida? Todo mundo volta para a sala.</p>
				<div class="row">
					<button class="btn ghost" use:focusOnMount onclick={() => (confirmEnd = '')}>Voltar</button>
					<button class="btn danger" onclick={stop}>Cancelar para todos</button>
				</div>
			{:else}
				<button class="link" onclick={() => (confirmEnd = 'cancel')}>Cancelar a partida</button>
			{/if}
		{/if}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
	</section>
{/if}

<!-- End of the match -->
{#if match.phase === 'over'}
	<!-- The server's places, the same ones the history keeps. -->
	{@const final = [...match.players].sort((a, b) => (a.place ?? 9) - (b.place ?? 9))}
	{@const tied = final[1] && !final[1].out && final[1].worth === final[0].worth}
	<section class="over" in:fly={{ y: 40, duration: ms(420), easing: backOut }}>
		<span class="kicker">{endedBy(match.events.findLast((e) => e.type === 'over'))}</span>
		<h1>{Name(match.winner)} venceu!</h1>
		<ol class="rank">
			{#each final as p, k (p.id)}
				<li class:win={p.id === match.winner} in:fly={{ x: -20, delay: ms(200 + k * 90), duration: ms(280) }}>
					<span class="pos">{#if p.id === match.winner}<GIcon name="crown" size={16} />{:else}{p.out ? '–' : (p.place ?? k + 1)}{/if}</span>
					{#if people[p.id]}<Avatar user={people[p.id]} size={32} radius={16} />{/if}
					<!-- eslint-disable-next-line svelte/no-at-html-tags -->
					<span class="c">{@html charSvg(p.char, 18)}</span>
					<span class="nm">{p.id === me ? 'Você' : first(p.id)}</span>
					<b>{p.out ? 'Faliu' : money(p.worth)}</b>
				</li>
			{/each}
		</ol>
		{#if tied}
			<p class="muted small center">Empate no patrimônio: {final[0].cash > final[1].cash ? 'venceu quem tem mais dinheiro na mão' : 'com o mesmo dinheiro na mão, venceu quem se sentou primeiro à mesa'}.</p>
		{/if}
		{#if isHost}
			<button class="btn gold block" onclick={stop}>Jogar de novo</button>
		{:else}
			<p class="muted center">Esperando o host começar outra partida.</p>
		{/if}
		<button class="btn ghost block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
	</section>
{/if}

{#if panel === 'space' && selected >= 0}
	<Sheet title={spaceName(selected)} icon={match.board[selected].kind === 'prop' ? 'home' : match.board[selected].kind === 'card' ? 'cards' : 'flag'} tone={spaceColor(selected)} onclose={close}>
		<Deed {match} space={selected} ownerName={match.owner[selected] ? Name(match.owner[selected]) : ''} nameOf={(id) => (id === me ? 'você' : first(id))} />
		{#if match.owner[selected] === me}
			{@render manage(selected)}
		{/if}
	</Sheet>
{/if}

{#if panel === 'wallet'}
	<Sheet title="Sua carteira" icon="wallet" onclose={close}>
		{#if mine}
			<div class="stats">
				<div><span>Dinheiro</span><b><Money value={mine.cash} /></b></div>
				<div><span>Patrimônio</span><b><Money value={mine.worth} /></b></div>
				<div><span>Posição</span><b>{mine.out ? 'Faliu' : `${place(mine)} de ${ranking.length}`}</b></div>
			</div>
			<button class="cofre-row" onclick={() => openPanel('cofre')}>
				<!-- eslint-disable-next-line svelte/no-at-html-tags -->
				<span class="xart">{@html piggy}</span>
				<span class="xt">
					<b>Cofrinho CDB: {money(mine.cofre)}</b>
					<small>{mine.cofre === 0 ? `Rende ${match.extras.cofre_rate}% a cada vez sua` : mine.cofre_lock ? `Travado por mais ${mine.cofre_lock} ${mine.cofre_lock === 1 ? 'vez' : 'vezes'}` : 'Liberado para resgate'}</small>
				</span>
				<span class="more" aria-hidden="true">›</span>
			</button>
			{#if mine.behind && !mine.out}
				<p class="perk"><GIcon name="up" size={16} /><span>Você está na metade de baixo do ranking: recebe R$ 300 mil ao passar pelo Encontro das Águas e escolhe entre duas cartas{match.last === me ? ', e paga metade do aluguel ao primeiro colocado' : ''}.</span></p>
			{/if}
			{#if match.discount && myTurn}<p class="perk hot">Construção pela metade até o fim desta vez.</p>{/if}
		{/if}
		{#if myProps.length === 0}
			<div class="empty">
				<GIcon name="home" size={28} />
				<p>{mine && !mine.out ? 'Você ainda não tem bairros nem transportes. Caia num espaço sem dono para comprar, ou proponha uma troca.' : 'Você faliu: o que era seu mudou de dono. Dá para assistir até o fim.'}</p>
			</div>
		{:else}
			{#each groupBuilds as gb (gb.k)}
				<button class="btn gold block" disabled={busy} onclick={() => buildGroup(gb.next)}>
					<GIcon name="home" size={18} /><span class="two">Construir +1 em todo o {gb.g.name}<small>{money(gb.cost)}</small></span>
				</button>
			{/each}
			<ul class="props">
				{#each myProps as { sp, i } (i)}
					<li style="--c:{spaceColor(i)}" in:fly={{ y: 10, duration: ms(220) }}>
						<button class="pname" onclick={() => openSpace(i)}>
							<i class="sw"></i>
							<span class="pinfo">
								<b>{sp.name}</b>
								<small>
									{#if match.mortgaged[i]}Hipotecado{:else if match.embargo && sp.kind === 'prop' && sp.group === match.embargo.group}Embargado: não cobra agora{:else}cobra {sp.kind === 'inst' ? perPoint(match.rent[i]) : money(match.rent[i])}{/if}
								</small>
							</span>
							{#if sp.kind === 'prop'}
								<span class="lv" aria-label={match.levels[match.level[i]]}>
									{#each [1, 2, 3, 4] as l (l)}<i class:on={match.level[i] >= l}></i>{/each}
								</span>
							{/if}
						</button>
						{@render manage(i)}
						{#if whyNotBuild(i)}<small class="why">{whyNotBuild(i)}</small>{/if}
					</li>
				{/each}
			</ul>
		{/if}
		{#if !myTurn && playing && match.phase !== 'over'}<p class="muted small">Construir, vender e hipotecar só na sua vez.</p>{/if}
		<!-- Raising money: how much is still missing, always in sight, and the way out. -->
		{#if myTurn && match.phase === 'debt' && match.debt}
			<Foot>
				<p class="owed">{#if owed}Faltam <b>{money(owed)}</b> de {money(match.debt.amount)}{:else}Pronto: você já tem os {money(match.debt.amount)}{/if}</p>
				<button class="btn gold block" disabled={busy || owed > 0} onclick={async () => (await send({ type: 'pay' })) && close()}>Pagar a dívida</button>
			</Foot>
		{:else if myTurn && match.phase === 'buy' && pendingSpace}
			<Foot>
				<p class="owed">{pendingSpace.name}: {#if missing}faltam <b>{money(missing)}</b> de {money(price)}{:else}você já tem os {money(price)}{/if}</p>
				<button class="btn gold block" disabled={busy || missing > 0} onclick={async () => (await send({ type: 'buy' })) && close()}>Comprar</button>
			</Foot>
		{/if}
	</Sheet>
{/if}

{#snippet extras()}
	<div class="extras">
		<button class="xbtn tiger" disabled={!!mine?.bet || (mine?.cash ?? 0) < match.extras.min_bet} onclick={() => openPanel('tigrinho')}>
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			<span class="xart">{@html tiger(mine?.bet ? ((lastBet?.amount ?? 0) > 0 ? 'happy' : 'sad') : 'idle')}</span>
			<span class="xt"
				><b>Tigrinho</b><small
					>{mine?.bet ? 'Já apostou' : (mine?.cash ?? 0) < match.extras.min_bet ? `Mínimo ${money(match.extras.min_bet)}` : 'Aposte nos dados'}</small
				></span
			>
		</button>
		<button class="xbtn pig" onclick={() => openPanel('cofre')}>
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			<span class="xart">{@html piggy}</span>
			<span class="xt"
				><b>Cofrinho</b><small
					>{#if (mine?.cofre ?? 0) > 0}<Money value={mine?.cofre ?? 0} float />{#if mine?.cofre_lock}<span class="lock" title="Travado"
								><GIcon name="lock" size={11} /><span class="sr-only">, travado</span></span
							>{:else}{' · livre'}{/if}{:else}Rende {match.extras.cofre_rate}% por vez{/if}</small
				></span
			>
		</button>
	</div>
{/snippet}

<!-- Quiet, and only for the host, once the table has been still for a minute. -->
{#snippet coverFor()}
	{#if cover}
		<button class="cover" disabled={busy} onclick={() => send({ type: 'cover', seq: view.cover?.seq })} in:fade={{ duration: ms(200) }}><b>{cover}</b><small>A mesa está esperando</small></button>
	{/if}
{/snippet}

{#snippet tradeSide(label: string, spaces: number[], cash: number)}
	<div>
		<span>{label}</span>
		{#each spaces as i (i)}
			<button class="t-item" onclick={() => openSpace(i)}>
				<i style="background:{spaceColor(i)}"></i>
				<b>{spaceName(i)}<small>{money((match.board[i].price ?? 0) / (match.mortgaged[i] ? 2 : 1))}{match.mortgaged[i] ? ', hipotecado' : ''}</small></b>
			</button>
		{/each}
		{#if cash}<b class="t-cash">{money(cash)}</b>{/if}
		{#if !spaces.length && !cash}<b class="t-cash">Nada</b>{/if}
	</div>
{/snippet}

{#snippet manage(i: number)}
	{#if can.build.has(i) || can.sell.has(i) || can.mortgage.has(i) || can.unmortgage.has(i)}
		<div class="acts">
			{#if can.build.has(i)}<button class="btn gold sm" disabled={busy} onclick={() => send({ type: 'build', space: i })}><span class="two">Construir<small>{money(buildCost(i))}</small></span></button>{/if}
			{#if can.sell.has(i)}<button class="btn ghost sm" disabled={busy} onclick={() => send({ type: 'sell', space: i })}><span class="two">Vender obra<small>+{money(match.refund[i] ?? 0)}</small></span></button>{/if}
			{#if can.mortgage.has(i)}<button class="btn ghost sm" disabled={busy} onclick={() => send({ type: 'mortgage', space: i })}><span class="two">Hipotecar<small>+{money((match.board[i].price ?? 0) / 2)}</small></span></button>{/if}
			{#if can.unmortgage.has(i)}<button class="btn ghost sm" disabled={busy} onclick={() => send({ type: 'unmortgage', space: i })}><span class="two">Tirar da hipoteca<small>{money(unmortgageCost(match.board[i].price ?? 0))}</small></span></button>{/if}
		</div>
	{/if}
{/snippet}

{#if panel === 'cards'}
	<Sheet title="Cartas" icon="cards" tone="#7aa7ff" onclose={close}>
		<h3 class="sub">Na sua mão</h3>
		{#if hand.length === 0}
			<div class="empty">
				<GIcon name="cards" size={28} />
				<p>Nenhuma carta guardada. As cartas marcadas “Guarde na mão” vêm para cá.</p>
			</div>
		{/if}
		<div class="hand">
			{#each hand as id, k (id)}
				{#if cardById[id]}
					<div class="held">
						<CardFace card={cardById[id]} flip delay={k * 120} infl={match.inflation} />
						{#if id === 'embargo' && embargoPick}
							<div class="acts pickg" in:fly={{ y: 8, duration: ms(200) }} use:reveal>
								<p class="status">Qual grupo embargar?</p>
								{#each embargoGroups as { g, k: gi } (gi)}
									<button
										class="btn sm"
										style="background:{g.color};border-color:{g.color};color:#0b1311"
										disabled={busy}
										onclick={async () => {
											if (await send({ type: 'play', card: 'embargo', group: gi })) close();
										}}>{g.name}</button
									>
								{:else}
									<p class="muted small">Nenhum outro jogador tem bairros ainda.</p>
								{/each}
							</div>
						{:else if playable(id)}
							<button class="btn gold block shine" disabled={busy} onclick={() => play(id)}>Usar agora</button>
						{/if}
					</div>
				{/if}
			{/each}
		</div>
		{#each Object.entries(decks) as [key, d] (key)}
			<h3 class="sub" style="--c:{d.color}"><i class="deckdot"></i>{d.name} <small>· {match.deck_sizes[key] ?? 0} no monte</small></h3>
			<div class="catalog">
				{#each match.cards.filter((c) => c.deck === key) as c (c.id)}
					<CardFace card={c} row infl={match.inflation} />
				{/each}
			</div>
		{/each}
	</Sheet>
{/if}

{#if panel === 'rules'}
	<Sheet title="Como jogar" icon="book" tone="#8fd3e8" onclose={close}>
		<div class="river-now" class:low={!match.cheia}>
			<GIcon name="wave" size={22} />
			<span>Agora: <b>{match.cheia ? 'cheia' : 'vazante'}</b>, vira em {match.river_in} {match.river_in === 1 ? 'rodada' : 'rodadas'}. {riverText(match.cheia)} Fundo do Igarapé: <b>{money(match.pot)}</b>.
				IPCA: <b>{match.inflation > 100 ? `+${match.inflation - 100}%` : 'ainda nada'}</b>{nextIpca ? `, sobe ${match.extras.inflation_step}% na rodada ${nextIpca}` : ''}.</span>
		</div>
		{#each rules as s, k (s.title)}
			<details class="rules" open={k < 2}>
				<summary>{s.title}</summary>
				<ul>
					{#each s.items as item, j (j)}<li>{item}</li>{/each}
				</ul>
			</details>
		{/each}
	</Sheet>
{/if}

{#if panel === 'menu'}
	<Sheet title="Partida" icon="menu" onclose={close}>
		<nav class="menu" aria-label="Partida">
			<button onclick={() => openPanel('rules')}><GIcon name="book" size={20} /><span>Como jogar<small>Regras, o rio e o Fundo do Igarapé</small></span></button>
			<button onclick={() => openPanel('history')}><GIcon name="clock" size={20} /><span>Histórico<small>As últimas jogadas, vez por vez</small></span></button>
		</nav>
		<div class="tunes">
			<button
				class="tunes-on"
				role="switch"
				aria-checked={tunes.on}
				onclick={() => {
					tunes.on = !tunes.on;
					saveMusic();
				}}
			>
				<GIcon name="music" size={20} />
				<span
					>Música<small
						>{#if !feel.sound}Os sons estão desligados no alto-falante, lá em cima{:else if tunes.on}Tocando {NAMES[tune?.id ?? '']}{match.phase === 'pick' ? '' : panel === 'menu' ? (cheiaShown ? ', da cheia' : ', da vazante') : ''}{:else}Desligada neste celular{/if}</small
					></span
				>
				<i class="knob" aria-hidden="true"></i>
			</button>
			{#if tunes.on}
				<label class="vol" for="music-vol">
					Volume
					<input id="music-vol" type="range" min="0" max="1" step="0.05" bind:value={tunes.volume} onchange={saveMusic} />
				</label>
			{/if}
		</div>
		{#if isHost && match.phase !== 'over'}
			{@const top = ranking[0]}
			<section class="host-end" aria-labelledby="end-title">
				<h3 id="end-title">Encerrar a partida <small>Só o host vê isto</small></h3>
				{#if confirmEnd === 'finish' && top}
					<p class="ask" role="alert">
						Terminar agora? <b>{Name(top.id)}</b> vence com {money(top.worth)} de patrimônio, e todo mundo vê a classificação final. Terminada assim, a partida não conta para o ranking do jogo.
					</p>
					<div class="row">
						<button class="btn ghost" use:focusOnMount onclick={() => (confirmEnd = '')}>Voltar</button>
						<button class="btn gold" disabled={busy} onclick={finish}><GIcon name="flag" size={18} />Terminar</button>
					</div>
				{:else if confirmEnd === 'cancel'}
					<p class="ask" role="alert">Cancelar a partida? Todo mundo volta para a sala, sem vencedor.</p>
					<div class="row">
						<button class="btn ghost" use:focusOnMount onclick={() => (confirmEnd = '')}>Voltar</button>
						<button class="btn danger" onclick={stop}>Cancelar para todos</button>
					</div>
				{:else}
					<button class="end" onclick={() => (confirmEnd = 'finish')}>
						<GIcon name="flag" size={20} /><span>Terminar agora<small>Vence quem tem mais patrimônio{top ? ` (neste momento, ${first(top.id)})` : ''}</small></span>
					</button>
					<button class="end bad" onclick={() => (confirmEnd = 'cancel')}>
						<GIcon name="stop" size={20} /><span>Cancelar a partida<small>Volta para a sala, sem vencedor</small></span>
					</button>
				{/if}
				{#if error}<p class="error" role="alert">{error}</p>{/if}
			</section>
		{:else if match.phase !== 'over'}
			<p class="muted small">Quer parar? Só o host pode encerrar a partida e liberar a sala.</p>
		{/if}
	</Sheet>
{/if}

{#if panel === 'player' && who}
	{@const p = match.players.find((x) => x.id === who)}
	{#if p}
		<Sheet title={p.id === me ? 'Você' : Name(p.id)} tone={colors[p.id]} onclose={close}>
			<div class="pcard" style="--c:{colors[p.id]}">
				<span class="pphoto">
					{#if people[p.id]}<Avatar user={people[p.id]} size={64} radius={32} online={people[p.id].is_bot ? undefined : people[p.id].online} />{/if}
					<!-- eslint-disable-next-line svelte/no-at-html-tags -->
					<span class="pchar">{@html charSvg(p.char, 36)}</span>
				</span>
				<span>
					<b>{charById(p.char).name}</b>
					<small>
						{p.out ? 'Faliu' : `${place(p)} lugar`}{people[p.id]?.is_bot ? ' · bot' : people[p.id]?.online ? ' · online' : ' · offline'}{p.in_jail ? ' · preso na Djalma' : ''}
					</small>
					{#if p.behind && !p.out}<small class="up"><GIcon name="up" size={12} />recebe ajuda por estar atrás</small>{/if}
				</span>
			</div>
			<div class="stats">
				<div><span>Dinheiro</span><b>{money(p.cash)}</b></div>
				<div><span>Patrimônio</span><b>{money(p.worth)}</b></div>
				<div><span>Cartas</span><b>{p.hand_count}</b></div>
			</div>
			{#if p.cofre > 0}
				<p class="perk pinkp"><span>Cofrinho: <b>{money(p.cofre)}</b>{p.cofre_lock ? `, travado por mais ${p.cofre_lock} ${p.cofre_lock === 1 ? 'vez' : 'vezes'}` : ', liberado'}.</span></p>
			{/if}
			<ul class="props">
				{#each match.board.map((sp, i) => ({ sp, i })).filter(({ i }) => match.owner[i] === p.id) as { sp, i } (i)}
					<li style="--c:{spaceColor(i)}">
						<button class="pname" onclick={() => openSpace(i)}>
							<i class="sw"></i>
							<span class="pinfo"><b>{sp.name}</b><small>{match.mortgaged[i] ? 'Hipotecado' : sp.kind === 'prop' ? match.levels[match.level[i]] : ''}</small></span>
						</button>
					</li>
				{:else}
					<li class="muted">Nenhum espaço ainda.</li>
				{/each}
			</ul>
			<div class="row">
				{#if p.id !== me && playing && !p.out && match.phase !== 'pick' && match.phase !== 'over' && !match.trade}
					<button class="btn gold" onclick={() => openTrade(p.id)}><GIcon name="swap" size={16} />Propor troca</button>
				{/if}
				{#if onplayer}<button class="btn ghost" onclick={() => onplayer?.(p.id)}>Ver perfil</button>{/if}
			</div>
		</Sheet>
	{/if}
{/if}

{#if panel === 'history'}
	<Sheet title="Histórico" icon="book" onclose={close}>
		<ol class="hist">
			{#each history as e (e.seq)}
				<li class:turnline={e.type === 'turn'}>
					{#if e.player && people[e.player] && e.type !== 'turn'}<Avatar user={people[e.player]} size={18} radius={9} />{/if}
					<span>{story(e)}</span>
				</li>
			{/each}
		</ol>
	</Sheet>
{/if}

{#if panel === 'tigrinho'}
	<Tigrinho match={latest} {me} {busy} {send} onclose={close} />
{/if}

{#if panel === 'cofre'}
	<Cofrinho {match} {me} {busy} {send} onclose={close} />
{/if}

{#if panel === 'trade'}
	<TradeSheet
		{match}
		{me}
		{people}
		{colors}
		partner={tradeWith}
		{busy}
		onclose={close}
		onsend={async (a) => {
			if (await send(a)) close();
		}}
	/>
{/if}

{#if error}
	<div class="toast" role="alert" transition:fly={{ y: -20, duration: ms(200) }}>
		<GIcon name="alert" size={18} /><span>{error}</span>
		<button class="toast-x" onclick={() => (error = '')} aria-label="Fechar o aviso"><GIcon name="x" size={16} /></button>
	</div>
{/if}

<p class="sr-only" role="status" aria-live="polite">{live}</p>

<Announcements {announcer} {people}>
	{#snippet art(a)}
		{#if a.art && cardById[a.art]}
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			<div class="ann-art" style="--c:{decks[cardById[a.art].deck].color}">{@html cardArt(a.art)}</div>
		{/if}
	{/snippet}
</Announcements>

<style>
	/* Safari shows it behind the status bar and its own bar. */
	:global(body:has(.bm)) {
		background: #0e1714;
	}
	.bm {
		--gold: #f2c230;
		--paper: #fbf7ee;
		--ink: #0b1311;
		--panel: #121c19;
		--line: #26342f;
		--muted: #b7c2bb;
		position: fixed;
		inset: 0;
		display: flex;
		flex-direction: column;
		background: #0b1311;
		color: #f4efe6;
		font-family: var(--sans);
		padding-top: var(--safe-top);
		padding-left: env(safe-area-inset-left);
		padding-right: env(safe-area-inset-right);
	}
	.bar {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 6px 12px 2px;
	}
	.back {
		color: inherit;
		display: flex;
		align-items: center;
		justify-content: center;
		width: 44px;
		height: 44px;
		margin-left: -10px;
	}
	.bar-actions {
		display: flex;
		gap: 6px;
		margin-left: auto;
	}
	.pill {
		position: relative;
		width: 44px;
		height: 44px;
		border-radius: 999px;
		border: 1px solid var(--line);
		background: #16211d;
		color: inherit;
		display: flex;
		align-items: center;
		justify-content: center;
		transition: transform 0.15s;
	}
	.pill:active {
		transform: scale(0.92);
	}
	.badge {
		position: absolute;
		top: -4px;
		right: -4px;
		min-width: 18px;
		height: 18px;
		border-radius: 9px;
		background: #e5383b;
		color: #fff;
		font-size: 11px;
		font-weight: 700;
		display: flex;
		align-items: center;
		justify-content: center;
		padding: 0 4px;
		animation: bump 0.4s ease;
	}

	/* players */
	.players {
		display: flex;
		gap: 8px;
		padding: 6px 12px 10px;
		overflow-x: auto;
		scrollbar-width: none;
		mask-image: linear-gradient(90deg, #000 calc(100% - 28px), transparent);
		-webkit-mask-image: linear-gradient(90deg, #000 calc(100% - 28px), transparent);
	}
	/* Up to three players: all chips on screen, side by side (a chip cut at the edge
	   could make "R$ 730 mil" read as "R$ 730"). */
	@media (min-width: 361px) {
		.players.fit {
			display: grid;
			grid-template-columns: repeat(var(--n), minmax(0, 1fr));
			gap: 6px;
			padding: 6px 8px 10px;
			mask-image: none;
			-webkit-mask-image: none;
		}
		.players.fit .pl {
			min-width: 0;
			gap: 5px;
			padding: 5px 6px 5px 5px;
		}
		.players.fit .tx {
			min-width: 0;
		}
		.players.fit .tx b {
			font-size: clamp(11.5px, 3.2vw, 13px);
			letter-spacing: -0.02em;
			max-width: 100%;
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
		}
	}
	/* Four or more: narrow chips, the money under the photo and the name. Four fit whole; with
	   five or six the next one only peeks in, so no amount is ever seen cut. */
	.players.many {
		--show: 4;
		--peek: 0px;
		gap: 6px;
		padding: 6px 8px 8px;
		scroll-snap-type: x proximity;
		scroll-padding: 0 8px;
		mask-image: none;
		-webkit-mask-image: none;
	}
	.players.more {
		--peek: 22px;
	}
	.players.many .pl {
		flex: 0 0 calc((100% - (var(--show) - 1) * 6px - var(--peek)) / var(--show));
		min-width: 0;
		scroll-snap-align: start;
		display: grid;
		grid-template-columns: auto minmax(0, 1fr);
		grid-template-areas: 'ph nm' 'b b';
		align-items: center;
		gap: 3px 6px;
		padding: 4px 5px 6px;
	}
	.players.many .ph {
		grid-area: ph;
	}
	.players.many .mini {
		left: -6px;
		bottom: -3px;
	}
	.players.many .tx {
		display: contents;
	}
	.players.many .nm {
		grid-area: nm;
		display: block;
		min-width: 0;
		overflow: hidden;
		white-space: nowrap;
		text-overflow: ellipsis;
	}
	.players.more .pl {
		column-gap: 4px;
		padding-inline: 4px;
	}
	.players.more .nm {
		font-size: 11px;
		letter-spacing: -0.02em;
	}
	.players.many .tx b {
		grid-area: b;
		justify-self: center;
		font-size: 12.5px;
		letter-spacing: -0.02em;
		white-space: nowrap;
	}
	.players.many .tx b.long {
		font-size: 11px;
	}
	.pl {
		position: relative;
		flex: none;
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 6px 12px 6px 6px;
		border-radius: 16px;
		border: 2px solid transparent;
		background: linear-gradient(180deg, #1a2723, #131d1a);
		color: inherit;
		font: inherit;
		box-shadow: inset 0 -3px 0 var(--c);
		transition:
			transform 0.2s,
			border-color 0.3s,
			background 0.3s;
	}
	.pl:active {
		transform: scale(0.96);
	}
	/* Behind an open panel, the looping animations stop: nobody sees them there. */
	.bm[inert] :global(*),
	.bm[inert] :global(*::after) {
		animation-play-state: paused !important;
	}
	.pl.turn {
		border-color: var(--gold);
		background: linear-gradient(180deg, #2e3a22, #1a2420);
	}
	/* The glow is a ring whose opacity changes: no repaint of the chip every frame. */
	/* Attention animations run a few times and rest on a still frame that says the same
	   (the ring stays lit, the dot stays on). One that never stops makes the phone redraw
	   the 3D board 60 times a second while nothing happens, and that heats it up. */
	.pl.turn::after {
		content: '';
		position: absolute;
		inset: -1px;
		border-radius: inherit;
		box-shadow: 0 0 0 4px rgba(242, 194, 48, 0.3);
		pointer-events: none;
		animation: glow 1.8s ease-in-out 3;
	}
	.pl.out {
		opacity: 0.45;
		filter: grayscale(0.8);
	}
	.ph {
		position: relative;
		display: flex;
	}
	.mini {
		position: absolute;
		left: -8px;
		bottom: -8px;
		line-height: 0;
		filter: drop-shadow(0 0 1px #fff) drop-shadow(0 0 1px #fff);
	}
	.jail-badge {
		position: absolute;
		right: -4px;
		top: -4px;
		width: 18px;
		height: 18px;
		border-radius: 50%;
		background: #e23d3d;
		color: #fff;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.tx {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		line-height: 1.15;
	}
	.tx .nm {
		display: flex;
		align-items: center;
		gap: 3px;
		font-size: 12px;
		color: var(--muted);
	}
	/* On the photo, like the lock: next to the name it was cut off on a full table. */
	.crown {
		position: absolute;
		left: -4px;
		top: -4px;
		color: var(--gold);
		display: flex;
		rotate: -18deg;
		filter: drop-shadow(0 0 1px #0b1311) drop-shadow(0 0 1px #0b1311);
	}
	.tx b {
		font-size: 15px;
	}
	.help {
		position: absolute;
		top: -6px;
		right: -6px;
		width: 18px;
		height: 18px;
		border-radius: 50%;
		background: #3fbf6f;
		color: #0b1311;
		display: flex;
		align-items: center;
		justify-content: center;
		animation: bob 1.6s ease-in-out 3;
	}

	/* arena */
	.arena {
		position: relative;
		flex: 1;
		min-height: 0;
		container-type: size;
	}
	/* The status pills and the news, in one column over the board: pills that don't fit
	   go to a second line and push the news down instead of covering it. */
	.hud-top {
		position: absolute;
		z-index: 2;
		left: 10px;
		right: 10px;
		top: 8px;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 6px;
		pointer-events: none;
	}
	.status-row {
		max-width: 100%;
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.sp {
		position: relative;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		white-space: nowrap;
		flex: none;
		font-size: 12px;
		font-weight: 700;
		padding: 6px 9px;
		border-radius: 999px;
		background: rgba(16, 26, 23, 0.85);
		border: 1px solid var(--line);
		color: #e6e0d4;
		overflow: hidden;
		font-family: inherit;
	}
	.sp b {
		color: #fff;
	}
	.round .bar-fill {
		position: absolute;
		left: 0;
		bottom: 0;
		height: 3px;
		background: var(--gold);
		transition: width 0.6s ease;
	}
	.sp.river,
	.sp.pot {
		pointer-events: auto;
		min-height: 32px;
		cursor: pointer;
	}
	.sp.river {
		background: rgba(143, 211, 232, 0.92);
		border-color: #8fd3e8;
		color: #0b1311;
	}
	.sp.river.low {
		background: rgba(201, 162, 107, 0.95);
		border-color: #c9a26b;
	}
	.sp.pot {
		color: #f2d57a;
	}
	/* The last pills give way first when the row is too narrow. */
	.sp.pot,
	.sp.hot,
	.sp.emb {
		flex: 0 1 auto;
		min-width: 0;
	}
	.sp .cut {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.sp.hot {
		background: var(--gold);
		color: #0b1311;
		border-color: var(--gold);
	}
	.sp.emb {
		background: #e23d3d;
		border-color: #e23d3d;
		color: #fff;
	}
	.ticker {
		max-width: 100%;
		pointer-events: auto;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 4px;
		padding: 0;
		border: none;
		background: none;
		color: inherit;
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.tk {
		max-width: 100%;
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 12px;
		line-height: 1.3;
		color: #c9c2b4;
		background: #0e1714;
		border: 1px solid #1f2b27;
		padding: 4px 9px 4px 4px;
		border-radius: 10px;
	}
	.tk .tx1 {
		min-width: 0;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	/* Who got the money, or why it was paid, comes last: the newest line has room for it. */
	.tk.latest .tx1 {
		white-space: normal;
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
	}
	.tk.latest {
		font-size: 13px;
		color: #fff;
		font-weight: 600;
		border-left: 3px solid var(--gold);
	}
	.cam {
		z-index: 2;
		position: absolute;
		left: max(8px, env(safe-area-inset-left));
		bottom: 22px;
		display: flex;
		flex-direction: row;
		gap: 6px;
	}
	.cam button {
		width: 44px;
		height: 44px;
		border-radius: 12px;
		border: 1px solid #3a4a44;
		background: rgba(16, 26, 23, 0.94);
		color: #f4efe6;
		display: flex;
		align-items: center;
		justify-content: center;
		transition: transform 0.15s;
	}
	.cam button:active {
		transform: scale(0.9);
	}
	.cam button[aria-pressed='true'] {
		border-color: var(--gold);
		color: var(--gold);
	}

	/* dock */
	.dock {
		position: relative;
		padding: 10px 12px 8px;
		display: flex;
		flex-direction: column;
		gap: 8px;
		background: linear-gradient(180deg, #14201c, #0e1714);
		border-top: 1px solid var(--line);
		border-radius: 22px 22px 0 0;
		margin-top: -14px;
		box-shadow: 0 -10px 30px rgba(0, 0, 0, 0.45);
		max-height: 56dvh;
		overflow-y: auto;
		z-index: 2;
	}
	.dock.mine {
		border-top-color: rgba(242, 194, 48, 0.6);
	}
	.dock-hd {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		min-height: 26px;
	}
	/* The latest news, when the board is too short to carry it. */
	.lately {
		position: relative;
		flex: 1;
		min-width: 0;
		border: none;
		background: none;
		padding: 0;
		color: #e6e0d4;
		font: inherit;
		font-size: 12px;
		line-height: 1.2;
		text-align: right;
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		overflow: hidden;
	}
	.who {
		flex: none;
		display: inline-flex;
		align-items: center;
		gap: 6px;
		font-size: 12px;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.who.you {
		color: var(--gold);
	}
	.dot {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: var(--gold);
		animation: pulse 1.2s ease-in-out 3;
	}
	.dice {
		display: flex;
		gap: 4px;
	}
	.dice i {
		width: 24px;
		height: 24px;
		border-radius: 6px;
		background: var(--paper);
		color: var(--ink);
		font-style: normal;
		font-weight: 800;
		font-size: 14px;
		display: flex;
		align-items: center;
		justify-content: center;
		box-shadow: inset 0 -2px 0 #cfc6b3;
	}
	.dock-body {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.row {
		display: flex;
		gap: 8px;
	}
	.row > :global(*) {
		flex: 1;
	}
	.row > .btn.gold {
		flex: 1.6;
	}
	@media (max-width: 360px) {
		.xt small,
		.tabs b {
			display: none;
		}
	}
	/* The site's own .btn is one line of a fixed height: here a long label wraps, so an
	   amount is never cut ("R$ 450 mil" must not read "R$ 450 mi"). */
	.btn {
		position: relative;
		overflow: hidden;
		height: auto;
		min-height: 48px;
		white-space: normal;
		text-wrap: balance;
		line-height: 1.2;
		border-radius: 14px;
		border: 1px solid #4a5a54;
		background: rgba(255, 255, 255, 0.02);
		color: #f4efe6;
		font: inherit;
		font-weight: 700;
		font-size: 15px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		padding: 6px 12px;
		cursor: pointer;
		transition:
			transform 0.12s,
			filter 0.2s,
			opacity 0.2s;
	}
	.btn:active:not(:disabled) {
		transform: scale(0.97);
	}
	.btn :global(svg) {
		flex: none;
	}
	.btn:disabled {
		opacity: 0.42;
	}
	.btn.gold {
		background: linear-gradient(180deg, #f7d258, #e6b21f);
		border-color: #f2c230;
		color: #1c1600;
		box-shadow:
			0 6px 16px rgba(242, 194, 48, 0.22),
			inset 0 1px 0 rgba(255, 255, 255, 0.5);
	}
	.btn.shine:not(:disabled)::after {
		content: '';
		position: absolute;
		top: 0;
		bottom: 0;
		width: 40%;
		left: -60%;
		background: linear-gradient(100deg, transparent, rgba(255, 255, 255, 0.55), transparent);
		animation: shine 2.6s ease-in-out 2;
		pointer-events: none;
	}
	.btn.danger {
		background: #e23d3d;
		border-color: #e23d3d;
		color: #fff;
	}
	.btn.block {
		width: 100%;
	}
	.btn.big {
		min-height: 56px;
		font-size: 18px;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
	}
	/* A label with its amount under it. */
	.two {
		display: grid;
		gap: 1px;
		text-align: center;
	}
	.two small {
		font-size: 0.86em;
		font-weight: 700;
		opacity: 0.85;
	}
	.btn.sm {
		min-height: 44px;
		font-size: 13px;
		padding: 4px 8px;
		border-radius: 11px;
	}
	.link {
		background: none;
		border: none;
		color: var(--muted);
		text-decoration: underline;
		font: inherit;
		font-size: 13px;
		min-height: 40px;
	}
	/* The match menu: big rows, the host's way out set apart below. */
	.menu {
		display: grid;
		gap: 8px;
	}
	.menu button,
	.host-end .end {
		display: flex;
		align-items: center;
		gap: 12px;
		width: 100%;
		min-height: 56px;
		padding: 8px 14px;
		border-radius: 14px;
		border: 1px solid var(--line);
		background: #16211d;
		color: inherit;
		font: inherit;
		font-size: 15px;
		font-weight: 700;
		text-align: left;
	}
	.menu button span,
	.host-end .end span {
		display: grid;
		gap: 2px;
	}
	.menu small,
	.host-end .end small {
		font-size: 12.5px;
		font-weight: 500;
		color: var(--muted);
	}
	/* Music: an on/off switch and its volume. */
	.tunes {
		display: grid;
		gap: 4px;
		margin-top: 8px;
	}
	.tunes-on {
		display: flex;
		align-items: center;
		gap: 12px;
		width: 100%;
		min-height: 56px;
		padding: 8px 14px;
		border-radius: 14px;
		border: 1px solid var(--line);
		background: #16211d;
		color: inherit;
		font: inherit;
		font-size: 15px;
		font-weight: 700;
		text-align: left;
	}
	.tunes-on span {
		display: grid;
		gap: 2px;
		flex: 1;
		min-width: 0;
	}
	.tunes-on small {
		font-size: 12.5px;
		font-weight: 500;
		color: var(--muted);
	}
	.tunes-on :global(svg) {
		color: #8fd3e8;
	}
	.knob {
		flex: none;
		position: relative;
		width: 44px;
		height: 26px;
		border-radius: 999px;
		background: #33423c;
		transition: background 0.2s;
	}
	.knob::after {
		content: '';
		position: absolute;
		top: 3px;
		left: 3px;
		width: 20px;
		height: 20px;
		border-radius: 50%;
		background: #fbf7ee;
		transition: transform 0.2s;
	}
	.tunes-on[aria-checked='true'] .knob {
		background: #3fbf6f;
	}
	.tunes-on[aria-checked='true'] .knob::after {
		transform: translateX(18px);
	}
	.vol {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 6px 14px;
		font-size: 13px;
		font-weight: 600;
		color: var(--muted);
	}
	.vol input {
		flex: 1;
		min-width: 0;
		accent-color: #3fbf6f;
	}
	.host-end {
		display: grid;
		gap: 8px;
		margin-top: 18px;
		padding-top: 14px;
		border-top: 1px solid var(--line);
	}
	.host-end h3 {
		margin: 0 0 2px;
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 8px;
		font-size: 15px;
	}
	.host-end h3 small {
		font-size: 12px;
		font-weight: 500;
		color: var(--muted);
	}
	.host-end .end :global(svg) {
		color: #f2c230;
	}
	.host-end .end.bad :global(svg) {
		color: #ff7a6b;
	}
	.ask {
		margin: 0;
		font-size: 14.5px;
		line-height: 1.4;
		color: #e6e0d4;
	}
	.status {
		margin: 0;
		font-size: 14px;
		color: #d8d0bf;
		text-align: center;
	}
	.status.wait {
		padding: 10px 0;
	}
	.dots i {
		font-style: normal;
		animation: blink 1.2s 5;
	}
	.dots i:nth-child(2) {
		animation-delay: 0.2s;
	}
	.dots i:nth-child(3) {
		animation-delay: 0.4s;
	}
	.error {
		margin: 0;
		color: #ff8a7a;
		font-size: 14px;
		text-align: center;
		animation: shake 0.4s;
	}
	.alert {
		display: flex;
		align-items: center;
		gap: 10px;
		border-radius: 14px;
		padding: 10px 12px;
		font-size: 14px;
		line-height: 1.4;
	}
	.alert.jail {
		background: #2a1f24;
		border: 1px solid #6a3a44;
		color: #ffd2d8;
	}
	.alert.debt {
		background: #3a1616;
		border: 1px solid #e23d3d;
		color: #ffd2c7;
		animation: shake 0.5s;
	}
	.choices {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 10px;
	}
	.choice {
		display: flex;
		border: none;
		background: none;
		padding: 0;
		font: inherit;
		color: inherit;
		cursor: pointer;
		transition: transform 0.15s;
	}
	.choice:active {
		transform: scale(0.97);
	}
	.choice :global(.card) {
		flex: 1;
	}
	.choice :global(.card b) {
		font-size: 15px;
	}
	.choice :global(.card p) {
		font-size: 12.5px;
	}
	/* Away from "Encerrar a vez", which can't be taken back. */
	.tips {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		justify-content: center;
		margin-bottom: 6px;
	}
	.tip {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		font: inherit;
		font-size: 13px;
		font-weight: 700;
		min-height: 44px;
		padding: 6px 14px;
		border-radius: 999px;
		border: 1px solid #3a4a44;
		background: #16211d;
		color: #e6e0d4;
		animation: pop 0.35s ease;
	}
	.trade-in {
		background: linear-gradient(180deg, #2e3a22, #1f2a20);
		border: 1px solid var(--gold);
		border-radius: 16px;
		padding: 10px;
		display: flex;
		flex-direction: column;
		gap: 8px;
		box-shadow: 0 8px 24px rgba(242, 194, 48, 0.15);
	}
	/* The offer may be long; its two answers are always in sight. */
	.dock:has(.trade-in) {
		max-height: 66dvh;
	}
	.trade-in > .row {
		position: sticky;
		bottom: -6px;
		margin: 0 -10px -10px;
		padding: 6px 10px 10px;
		border-radius: 0 0 16px 16px;
		background: #1f2a20;
	}
	.trade-in.out {
		border-color: #3a4a44;
		background: #16211d;
		box-shadow: none;
	}
	.trade-in p {
		margin: 0;
		font-size: 13px;
		line-height: 1.4;
	}
	.t-hd {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.t-sides {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 8px;
	}
	.t-sides div {
		background: rgba(0, 0, 0, 0.25);
		border-radius: 10px;
		padding: 6px 8px;
		display: flex;
		flex-direction: column;
		color: #f4efe6;
	}
	.t-sides span {
		font-size: 11px;
		color: var(--muted);
	}
	.t-item {
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 44px;
		padding: 2px 0;
		border: none;
		background: none;
		color: inherit;
		font: inherit;
		text-align: left;
	}
	.t-item + .t-item {
		border-top: 1px solid rgba(255, 255, 255, 0.1);
	}
	.t-item i {
		flex: none;
		width: 10px;
		height: 24px;
		border-radius: 3px;
	}
	.t-item b {
		min-width: 0;
		font-size: 13px;
		line-height: 1.15;
	}
	.t-item small {
		display: block;
		font-size: 12px;
		font-weight: 600;
		color: var(--muted);
	}
	.t-cash {
		padding: 6px 0;
		font-size: 15px;
	}
	.trade-in .t-note {
		font-weight: 700;
		color: #8fe3ac;
	}
	.trade-in .t-note.bad {
		color: #ffcf8a;
	}
	.cover {
		align-self: center;
		display: grid;
		gap: 1px;
		min-height: 44px;
		padding: 4px 14px;
		border: none;
		background: none;
		color: #e6e0d4;
		font: inherit;
		font-size: 14px;
	}
	.cover b {
		text-decoration: underline;
		text-underline-offset: 3px;
	}
	.cover small {
		font-size: 12px;
		font-weight: 500;
		color: var(--muted);
	}
	.owed {
		margin: 0;
		font-size: 14px;
		text-align: center;
		color: #ffd2c7;
	}

	/* The spaces as a list for the keyboard: out of sight until one of them has focus. */
	.spaces {
		position: fixed;
		left: 10px;
		right: 10px;
		top: calc(60px + var(--safe-top, 0px));
		max-height: 50dvh;
		overflow: auto;
		z-index: 5;
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 8px;
		border-radius: 14px;
		background: #0e1714;
		border: 1px solid var(--line);
		box-shadow: 0 12px 30px rgba(0, 0, 0, 0.6);
	}
	.spaces:not(:focus-within) {
		width: 1px;
		height: 1px;
		padding: 0;
		overflow: hidden;
		clip-path: inset(50%);
		border: 0;
	}
	.spaces button {
		min-height: 40px;
		text-align: left;
		border-radius: 10px;
		border: 1px solid var(--line);
		background: #16211d;
		color: inherit;
		font: inherit;
		font-size: 14px;
		padding: 6px 10px;
	}
	.news {
		margin: 0;
		font-size: 14px;
		line-height: 1.35;
		color: #e6e0d4;
		text-align: center;
	}
	/* The 3D board's dice are real and land on the map, past the pawn: only the total
	   shows, low on the stage (the board's near edge), once they land. */
	.rollfx.rich {
		top: 72%;
	}
	.rollfx.rich .pair {
		display: none;
	}
	.rollfx.rich .sum {
		animation-delay: 0.95s;
	}
	/* While the 3D board loads (it is quick, and cached after the first time). */
	.board-wait {
		position: absolute;
		inset: 0;
		background: radial-gradient(120% 80% at 50% 45%, #13211d 0%, #0b1311 70%);
	}
	/* Coins of a rent, from the chip of who pays to the chip of who gets it. */
	.coin-fly {
		position: absolute;
		z-index: 6;
		left: 0;
		top: 0;
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background: radial-gradient(circle at 35% 35%, #ffe58a, #f2c230 55%, #b8860b);
		box-shadow: 0 2px 4px rgba(0, 0, 0, 0.45);
		pointer-events: none;
		animation: coin-fly 0.75s cubic-bezier(0.3, 0.6, 0.4, 1) var(--d) both;
	}
	@keyframes coin-fly {
		0% {
			transform: translate(var(--x0), var(--y0)) scale(0.5);
			opacity: 0;
		}
		15% {
			opacity: 1;
		}
		50% {
			transform: translate(calc((var(--x0) + var(--x1)) / 2), calc((var(--y0) + var(--y1)) / 2 + 46px)) scale(1.1);
		}
		85% {
			opacity: 1;
		}
		100% {
			transform: translate(var(--x1), var(--y1)) scale(0.7);
			opacity: 0;
		}
	}
	/* The dice of the last roll tumble over the board, wherever the camera is. */
	.rollfx {
		position: absolute;
		z-index: 3;
		left: 50%;
		top: 46%;
		translate: -50% -50%;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		pointer-events: none;
	}
	.rollfx .pair {
		display: flex;
		gap: 14px;
	}
	/* The total, once the dice stop, so nobody has to add them up. */
	.sum {
		display: flex;
		align-items: baseline;
		gap: 8px;
		min-width: 64px;
		justify-content: center;
		padding: 4px 16px;
		border-radius: 999px;
		background: rgba(10, 16, 14, 0.82);
		box-shadow: 0 8px 20px rgba(0, 0, 0, 0.45);
		color: #fbf7ee;
		font-size: 28px;
		font-weight: 800;
		line-height: 1.1;
		font-variant-numeric: tabular-nums;
		animation: sum-in 0.32s cubic-bezier(0.2, 0.9, 0.3, 1.4) 0.78s both;
	}
	.sum.double {
		color: #f2c230;
	}
	.sum small {
		font-size: 15px;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.04em;
	}
	@keyframes sum-in {
		from {
			transform: scale(0.4);
			opacity: 0;
		}
		to {
			transform: none;
			opacity: 1;
		}
	}
	.d2 {
		--pip: 5px;
		width: 54px;
		height: 54px;
		border-radius: 12px;
		background-color: #fbf7ee;
		box-shadow:
			0 10px 22px rgba(0, 0, 0, 0.5),
			inset 0 0 0 2px #cfc6b3;
		animation: tumble2 0.7s cubic-bezier(0.2, 0.9, 0.3, 1.2) both;
		animation-delay: calc(var(--k) * 90ms);
	}
	@keyframes tumble2 {
		from {
			transform: translateY(-70px) rotate(-220deg) scale(0.5);
			opacity: 0;
		}
		to {
			transform: none;
			opacity: 1;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.d2,
		.sum {
			animation: none;
		}
	}
	.sr-only {
		position: absolute;
		width: 1px;
		height: 1px;
		padding: 0;
		margin: -1px;
		overflow: hidden;
		clip: rect(0 0 0 0);
		white-space: nowrap;
		border: 0;
	}
	.toast {
		position: fixed;
		left: 12px;
		right: 12px;
		top: calc(10px + var(--safe-top));
		z-index: 90;
		max-width: 520px;
		margin: 0 auto;
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 12px 14px;
		border-radius: 14px;
		border: 1px solid #e23d3d;
		background: #3a1616;
		color: #ffd2c7;
		font: inherit;
		font-size: 14px;
		text-align: left;
		box-shadow: 0 10px 30px rgba(0, 0, 0, 0.5);
	}
	.toast span {
		flex: 1;
	}
	.toast-x {
		width: 44px;
		height: 44px;
		margin: -10px -8px -10px 0;
		border: none;
		background: none;
		color: inherit;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.hist {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.hist li {
		display: flex;
		align-items: flex-start;
		gap: 8px;
		font-size: 14px;
		line-height: 1.4;
		color: #e6e0d4;
	}
	.hist li.turnline {
		margin-top: 8px;
		padding-top: 8px;
		border-top: 1px solid #26342f;
		font-weight: 700;
		color: var(--gold);
	}
	.why {
		font-size: 12px;
		color: #b7c2bb;
		padding: 0 4px 2px;
	}
	:global(.ann-art) {
		width: min(260px, 70vw);
		aspect-ratio: 16 / 9;
		border-radius: 14px;
		border: 4px solid var(--c);
		background: var(--c);
		overflow: hidden;
		line-height: 0;
		margin: 0 auto;
	}
	:global(.ann-art svg) {
		width: 100%;
		height: 100%;
	}

	/* Phones lying down and big screens: the board on the left, everything else in a
	   column on the right. */
	@media (orientation: landscape) and (max-height: 520px), (min-width: 900px) {
		.bm {
			display: grid;
			grid-template-columns: minmax(0, 1fr) min(380px, 46vw);
			grid-template-rows: auto auto minmax(0, 1fr) auto;
		}
		.bar {
			grid-column: 2;
			grid-row: 1;
		}
		.players {
			grid-column: 2;
			grid-row: 2;
		}
		.arena {
			grid-column: 1;
			grid-row: 1 / -1;
		}
		.dock {
			grid-column: 2;
			grid-row: 3;
			margin-top: 0;
			border-radius: 18px 18px 0 0;
			max-height: none;
		}
		.tabs {
			grid-column: 2;
			grid-row: 4;
		}
	}

	/* Tigrinho and Cofrinho, before rolling */
	.extras {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 8px;
	}
	.xbtn {
		min-width: 0;
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 54px;
		padding: 6px 10px 6px 6px;
		border-radius: 14px;
		font: inherit;
		color: #f4efe6;
		text-align: left;
		transition: transform 0.12s;
	}
	.xbtn:active:not(:disabled) {
		transform: scale(0.97);
	}
	.xbtn:disabled {
		opacity: 0.5;
	}
	.xbtn.tiger {
		border: 1px solid #a3561a;
		background: linear-gradient(180deg, #3a1f0c, #24140a);
	}
	.xbtn.pig {
		border: 1px solid #8a4a64;
		background: linear-gradient(180deg, #3a1a28, #24121a);
	}
	.xart {
		width: 40px;
		flex: none;
		line-height: 0;
	}
	.xart :global(svg) {
		width: 100%;
		height: auto;
	}
	.xt {
		display: flex;
		flex-direction: column;
		min-width: 0;
		line-height: 1.2;
	}
	.xt b {
		font-size: 14px;
	}
	.xt small {
		font-size: 11.5px;
		color: #d8cfc4;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.xt .lock {
		display: inline-flex;
		vertical-align: -1px;
		margin-left: 4px;
		color: #ffb3cc;
	}
	.btn.pinkb {
		border-color: #ff8fb3;
		background: linear-gradient(180deg, #ffb3cc, #ff7aa6);
		color: #2a0a16;
	}
	.cofre-row {
		display: flex;
		align-items: center;
		gap: 10px;
		width: 100%;
		padding: 8px 10px;
		border-radius: 14px;
		border: 1px solid #5a3346;
		background: linear-gradient(180deg, #2a1820, #1c1216);
		color: inherit;
		font: inherit;
		text-align: left;
	}
	.cofre-row .xart {
		width: 46px;
	}
	.cofre-row .more {
		margin-left: auto;
		font-size: 24px;
		color: #9a8a92;
	}
	.perk.pinkp {
		background: #2a1820;
		border-color: #5a3346;
		color: #ffd2e0;
	}

	/* tabs */
	.tabs {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 6px;
		padding: 6px 12px calc(8px + var(--safe-bottom));
		background: #0e1714;
		/* over the dock, which slides up from behind it when it grows */
		position: relative;
		z-index: 3;
	}
	.tabs button {
		position: relative;
		min-height: 58px;
		border-radius: 14px;
		border: 1px solid var(--line);
		background: linear-gradient(180deg, #18241f, #121b18);
		color: #e6e0d4;
		font: inherit;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 2px;
		min-width: 0;
		transition: transform 0.15s;
	}
	.tabs button:active {
		transform: scale(0.95);
	}
	.tabs button:disabled {
		opacity: 0.4;
	}
	.tabs span {
		font-size: 12px;
		font-weight: 700;
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.tabs b {
		overflow: hidden;
		text-overflow: ellipsis;
		font-size: 11px;
		color: var(--muted);
		font-weight: 600;
		white-space: nowrap;
		max-width: 100%;
	}
	.ping {
		position: absolute;
		top: 6px;
		right: 10px;
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: var(--gold);
		animation: pulse 1.2s ease-in-out 3;
	}

	/* picking characters */
	.pick {
		position: fixed;
		inset: 0;
		z-index: 50;
		background:
			radial-gradient(120% 50% at 50% 0%, #1c3329, transparent 60%),
			#0b1311;
		overflow-y: auto;
		/* one column, as wide as the grid, in the middle of a wide screen */
		padding: calc(20px + var(--safe-top)) max(16px, calc((100% - 520px) / 2)) calc(20px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
		color: #f4efe6;
	}
	@media (min-width: 900px) {
		.pick {
			justify-content: safe center;
		}
	}
	.pick h1 {
		margin: 0;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 26px;
	}
	.grid {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 10px;
		max-width: 520px;
	}
	.ch {
		position: relative;
		background: linear-gradient(180deg, #1a2723, #121b18);
		border: 2px solid #26342f;
		border-radius: 18px;
		padding: 12px 4px 10px;
		color: inherit;
		font: inherit;
		font-weight: 700;
		font-size: 13px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		transition:
			transform 0.15s,
			border-color 0.2s;
	}
	.ch .art {
		line-height: 0;
		transition: transform 0.25s;
	}
	.ch:not(:disabled):active {
		transform: scale(0.95);
	}
	@media (hover: hover) and (pointer: fine) {
		.ch:not(:disabled):hover .art {
			transform: translateY(-3px) rotate(-3deg);
		}
	}
	.ch.mine {
		border-color: var(--gold);
		background: linear-gradient(180deg, #2e3a22, #1a2420);
	}
	.ch.mine .art {
		animation: hopc 1.2s ease-in-out 3;
	}
	.ch:disabled:not(.mine) {
		opacity: 0.4;
	}
	.taken {
		position: absolute;
		top: 6px;
		right: 6px;
	}
	.waiting {
		display: flex;
		gap: 10px;
		flex-wrap: wrap;
	}
	.w {
		position: relative;
		opacity: 0.5;
		transition: opacity 0.3s;
	}
	.w.done {
		opacity: 1;
	}
	.w i {
		position: absolute;
		right: -3px;
		bottom: -3px;
		width: 14px;
		height: 14px;
		border-radius: 50%;
		background: #3fbf6f;
		color: #0b1311;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.muted {
		margin: 0;
		color: var(--muted);
		font-size: 14px;
	}
	.small {
		font-size: 12px;
	}
	.center {
		text-align: center;
	}

	/* end */
	.over {
		position: fixed;
		left: 12px;
		right: 12px;
		bottom: calc(12px + var(--safe-bottom));
		z-index: 45;
		max-width: 520px;
		margin: 0 auto;
		background:
			radial-gradient(120% 60% at 50% 0%, rgba(242, 194, 48, 0.22), transparent 60%),
			#121c19;
		border: 1px solid var(--gold);
		border-radius: 22px;
		padding: 16px;
		max-height: calc(100dvh - 64px - var(--safe-top) - var(--safe-bottom));
		overflow-y: auto;
		display: flex;
		flex-direction: column;
		gap: 10px;
		box-shadow: 0 20px 60px rgba(0, 0, 0, 0.6);
	}
	.over .kicker {
		font-size: 12px;
		font-weight: 800;
		letter-spacing: 0.12em;
		text-transform: uppercase;
		color: var(--gold);
	}
	.over h1 {
		margin: 0;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 30px;
	}
	.rank {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.rank li {
		display: flex;
		align-items: center;
		gap: 8px;
		background: #17231f;
		border-radius: 12px;
		padding: 6px 10px;
	}
	.rank li.win {
		background: linear-gradient(90deg, #4a3d10, #2a2410);
		box-shadow: inset 0 0 0 1px var(--gold);
	}
	.rank .pos {
		width: 20px;
		font-weight: 800;
		color: var(--gold);
		display: flex;
	}
	.rank .c {
		line-height: 0;
	}
	.rank .nm {
		flex: 1;
	}

	/* sheets content */
	.stats {
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 6px;
	}
	.stats div {
		background: linear-gradient(180deg, #1a2723, #141e1b);
		border: 1px solid var(--line);
		border-radius: 12px;
		padding: 8px 10px;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.stats span {
		font-size: 11px;
		color: var(--muted);
	}
	.stats b {
		font-size: clamp(13px, 3.8vw, 16px);
		font-variant-numeric: tabular-nums;
	}
	.perk {
		margin: 0;
		display: flex;
		gap: 8px;
		align-items: flex-start;
		background: #183126;
		border: 1px solid #2f5a44;
		border-radius: 12px;
		padding: 8px 10px;
		font-size: 13px;
		line-height: 1.4;
		color: #dff2e6;
	}
	.perk.hot {
		background: #3a3212;
		border-color: var(--gold);
		color: #fff3c4;
	}
	.empty {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		text-align: center;
		color: var(--muted);
		padding: 14px;
		border: 1px dashed #3a4a44;
		border-radius: 14px;
	}
	.empty p {
		margin: 0;
		font-size: 14px;
	}
	.props {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.props li {
		background: linear-gradient(180deg, #1a2723, #141e1b);
		border: 1px solid var(--line);
		border-left: 6px solid var(--c);
		border-radius: 14px;
		padding: 6px 8px;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.pname {
		display: flex;
		align-items: center;
		gap: 10px;
		background: none;
		border: none;
		color: inherit;
		font: inherit;
		text-align: left;
		padding: 2px;
		min-height: 44px;
		width: 100%;
	}
	.sw {
		display: none;
	}
	.pinfo {
		flex: 1;
		display: flex;
		flex-direction: column;
	}
	.pinfo small {
		color: var(--muted);
		font-size: 12px;
	}
	.lv {
		display: flex;
		gap: 3px;
	}
	.lv i {
		width: 8px;
		height: 14px;
		border-radius: 2px;
		background: #2a3833;
	}
	.lv i.on {
		background: var(--c);
	}
	.acts {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.acts .btn {
		flex: 1 1 0;
		min-width: 92px;
	}
	.acts .status {
		flex-basis: 100%;
	}
	.sub {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 8px 0 0;
		font-size: 13px;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--muted);
	}
	.sub small {
		text-transform: none;
		letter-spacing: 0;
	}
	.deckdot {
		width: 10px;
		height: 10px;
		border-radius: 3px;
		background: var(--c);
	}
	.hand {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.held {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.catalog {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.rules {
		background: #16211d;
		border: 1px solid var(--line);
		border-radius: 14px;
		padding: 0 12px;
	}
	.rules summary {
		cursor: pointer;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 16px;
		padding: 12px 0;
		list-style: none;
		display: flex;
		justify-content: space-between;
	}
	.rules summary::after {
		content: '+';
		color: var(--gold);
	}
	.rules[open] summary::after {
		content: '–';
	}
	.rules ul {
		margin: 0 0 12px;
		padding-left: 18px;
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 14px;
		line-height: 1.45;
		color: #e6e0d4;
	}
	.river-now {
		display: flex;
		gap: 10px;
		align-items: flex-start;
		background: #12303a;
		border: 1px solid #2f6a7e;
		color: #d9f3fb;
		border-radius: 14px;
		padding: 10px 12px;
		font-size: 13px;
		line-height: 1.4;
	}
	.river-now.low {
		background: #3a2e1a;
		border-color: #8a6a3a;
		color: #f8e6c4;
	}
	.pcard {
		display: flex;
		align-items: center;
		gap: 14px;
	}
	.pphoto {
		position: relative;
		padding: 3px;
		border-radius: 50%;
		background: var(--c);
	}
	.pchar {
		position: absolute;
		right: -14px;
		bottom: -10px;
		line-height: 0;
		filter: drop-shadow(0 0 1.5px #fff) drop-shadow(0 0 1.5px #fff);
	}
	.pcard > span:last-child {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.pcard b {
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 20px;
	}
	.pcard small {
		color: var(--muted);
	}
	.pcard small.up {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		color: #6ee39a;
	}

	@keyframes glow {
		0%,
		100% {
			opacity: 0;
		}
		50% {
			opacity: 1;
		}
	}
	@keyframes pulse {
		0%,
		100% {
			transform: scale(1);
			opacity: 1;
		}
		50% {
			transform: scale(1.5);
			opacity: 0.6;
		}
	}
	@keyframes bob {
		50% {
			transform: translateY(-3px);
		}
	}
	/* 190% of the button is 475% of the 40%-wide streak; transform, not left, so no layout */
	@keyframes shine {
		0% {
			transform: translateX(0);
		}
		60%,
		100% {
			transform: translateX(475%);
		}
	}
	@keyframes blink {
		0%,
		100% {
			opacity: 0.2;
		}
		50% {
			opacity: 1;
		}
	}
	@keyframes shake {
		0%,
		100% {
			transform: none;
		}
		20% {
			transform: translateX(-6px);
		}
		40% {
			transform: translateX(6px);
		}
		60% {
			transform: translateX(-4px);
		}
		80% {
			transform: translateX(3px);
		}
	}
	@keyframes pop {
		0% {
			transform: scale(0.6);
			opacity: 0;
		}
		100% {
			transform: none;
			opacity: 1;
		}
	}
	@keyframes bump {
		0% {
			transform: scale(1.6);
		}
		100% {
			transform: none;
		}
	}
	@keyframes hopc {
		0%,
		100% {
			transform: translateY(0);
		}
		40% {
			transform: translateY(-6px) rotate(-4deg);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pl.turn::after,
		.dot,
		.help,
		.btn.shine::after,
		.dots i,
		.ping,
		.ch.mine .art,
		.alert.debt,
		.error,
		.tip,
		.badge {
			animation: none;
		}
	}

	/* Phones lying down, short phones and a short or narrow board: last, so they win over
	   the rules above (a media or container query adds nothing to a selector's weight). */
	@media (orientation: landscape) and (max-height: 520px) {
		/* The column is narrow: each chip puts the money under the photo and the name. */
		.players.fit .pl {
			display: grid;
			grid-template-columns: auto minmax(0, 1fr);
			grid-template-areas: 'ph nm' 'b b';
			align-items: center;
			column-gap: 6px;
			row-gap: 3px;
		}
		.players.fit .tx {
			display: contents;
		}
		.players.fit .ph {
			grid-area: ph;
		}
		.players.fit .nm {
			grid-area: nm;
			min-width: 0;
		}
		.players.fit .tx b {
			grid-area: b;
		}
		.tabs b {
			display: none;
		}
		.tabs button {
			min-height: 44px;
		}
		/* The dock scrolls here: its main button stays in reach at the bottom. */
		.dock-body > .btn.big {
			position: sticky;
			bottom: 0;
			z-index: 1;
		}
		.players.many {
			--show: 3;
			--peek: 22px;
		}
		.tips {
			flex-wrap: nowrap;
			margin-bottom: 0;
		}
		.tip {
			padding: 6px 10px;
			white-space: nowrap;
		}
		.over {
			max-height: calc(100dvh - 24px);
		}
	}
	/* Short phones (an iPhone SE, standing up in Safari or lying down): slimmer bars and
	   buttons, so the board keeps room for the pawns. */
	@media (orientation: portrait) and (max-height: 620px), (orientation: landscape) and (max-height: 520px) {
		.bar {
			padding: 0 12px;
		}
		.players,
		.players.many,
		.players.fit {
			padding-top: 2px;
			padding-bottom: 6px;
		}
		.dock {
			padding: 8px 12px 6px;
			gap: 6px;
		}
		.btn.big {
			min-height: 48px;
		}
		.xbtn {
			min-height: 44px;
			padding: 4px 10px 4px 6px;
		}
		.xart {
			width: 32px;
		}
		.tabs {
			padding: 4px 12px calc(6px + var(--safe-bottom));
		}
	}
	@media (orientation: portrait) and (max-height: 620px) {
		.tabs button {
			min-height: 48px;
			gap: 0;
			line-height: 1.1;
		}
		.dock-body {
			gap: 6px;
		}
		/* Six people fit under the bar, with its way back, chat and menu. */
		.over {
			gap: 6px;
			padding: 12px;
		}
		.over h1 {
			font-size: 24px;
		}
		.rank {
			gap: 4px;
		}
		.rank li {
			padding: 1px 10px;
		}
	}
	/* A short board (small phones): fewer things over it, and the camera
	   looks a bit lower, so a pawn and the photo over it stay clear of the news. */
	@container (max-height: 380px) {
		.arena > :global(.stage) {
			--focus-y: 57%;
		}
	}
	@container (max-height: 340px) {
		.tk:not(.latest) {
			display: none;
		}
	}
	@container (max-height: 260px) {
		.ticker {
			display: none;
		}
	}
	@container (max-height: 240px) {
		.cam {
			display: none;
		}
		.arena > :global(.stage) {
			--focus-y: 66%;
		}
	}
	@container (max-height: 120px) {
		.hud-top {
			display: none;
		}
		.arena > :global(.stage) {
			--focus-y: 72%;
		}
	}
	/* A narrow board (small phones, phones lying down): shorter pills. */
	@container (max-width: 420px) {
		.sp.pot .lbl,
		.sp.river .lbl {
			display: none;
		}
	}
	@container (max-width: 360px) {
		.sp.round .lbl {
			display: none;
		}
	}
</style>
