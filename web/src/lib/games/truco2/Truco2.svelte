<script lang="ts">
	// A Truco 2 match. Everything shown comes from the server's view for this player; this
	// file never decides a rule. Each answer from the server says what the last action did
	// (its events), and the screen plays them in order before showing the new state: the
	// card goes to the table, the turn's winner lights up, the round's result shows.
	//
	// Look: Truco 2's own. From the original client (Truco-2/truco2-client) it keeps the round
	// wooden table with everyone around it and the vira in the middle, the orange, the spade
	// mark, the black bar on a phone and the sidebar on a wide screen, the white buttons with an
	// orange glow and the classic card faces. Around them, the screen is laid out for the three
	// things a player keeps asking: whose turn it is and how long they have (the status line, a
	// ring round their photo), what beats what (the manilha in the scoreboard strip, the card
	// winning the turn lit up) and how everyone's blefe is going (turns won over turns said, on
	// each name tag). My hand is a fan under the thumb: a tap picks a card, a second one plays it.
	import { onDestroy, tick as settled, untrack } from 'svelte';
	import { flip } from 'svelte/animate';
	import { fade, fly, scale } from 'svelte/transition';
	import { backOut, cubicIn, cubicOut } from 'svelte/easing';
	import { feel, haptic, ms, reducedMotion, saveFeel, sound } from '$lib/feel.svelte';
	import { api, ApiError, type Room, type RoomPlayer } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Card from './Card.svelte';
	import Logo from './art/Logo.svelte';
	import { Music } from './music/engine';
	import { SAIDEIRA, SAMBA } from './music/pieces';
	import { howTo } from './rules';
	import { cardName, rankOf, ranks, showTimes, strength, suitOf, suits, type MatchView, type PlayerView, type RoundResult } from './types';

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
	const name = (id?: string) => (!id ? '?' : id === me ? 'Você' : (people[id]?.name ?? 'Alguém'));
	const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

	// `shown` is what is on screen: the server's view, or a step on the way to it while the
	// last actions' events play. Views wait in line, so a bot's move that arrives while a
	// turn is still being shown plays after it.
	// A match that has just started opens on a bare table, and its first cards are dealt.
	const opening = untrack(() => match.seq === 0 && Date.parse(match.deadline) - Date.parse(match.now) > 28_000);
	const bare = (v: MatchView): MatchView => ({ ...v, current: '', hand: [], players: v.players.map((p) => ({ ...p, cards: 0 })) });
	let shown = $state<MatchView>(
		untrack(() => {
			const first = $state.snapshot(match) as MatchView;
			return opening ? bare(first) : first;
		})
	);
	let newest = untrack(() => (opening ? -1 : match.seq));
	let line: MatchView[] = [];
	let playing = $state(false);
	let runId = 0;

	// What the events light up for a moment.
	let taker = $state('');
	let won = $state('');
	let results = $state<RoundResult[] | null>(null);
	// A new round: its cards going round the table, its vira still face down, its manilha new.
	let dealing = $state(opening);
	let viraUp = $state(!opening);
	let fresh = $state(false);
	let note = $state('');
	let noteMine = false;
	let noteTimer: ReturnType<typeof setTimeout> | undefined;

	let error = $state('');
	let errorTimer: ReturnType<typeof setTimeout> | undefined;
	let busy = $state(false);
	let sheet = $state<'' | 'help' | 'cards' | 'quit'>('');

	const wait = (n: number) => new Promise<void>((r) => setTimeout(r, n));
	// A pause for something that moves; one for something to read keeps its whole time (wait).
	const pause = (n: number) => wait(reducedMotion ? n / 2 : n);

	/** `mine`: about something the table did for me, so it stays even when my turn comes. */
	function say(text: string, mine = false) {
		note = text;
		noteMine = mine;
		clearTimeout(noteTimer);
		noteTimer = setTimeout(() => (note = ''), 3000);
	}
	function fail(err: unknown) {
		error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		clearTimeout(errorTimer);
		errorTimer = setTimeout(() => (error = ''), 4000);
	}

	$effect(() => {
		const next = $state.snapshot(match) as MatchView;
		untrack(() => receive(next));
	});

	function receive(next: MatchView) {
		if (next.seq <= newest) {
			// The same moment again (the socket repeats what an action answered), or a new
			// match's first view: only the clock may have moved.
			if (next.seq < newest || (!playing && next.seq === shown.seq)) jump(next);
			return;
		}
		const missed = next.seq - newest > 1;
		newest = next.seq;
		// The match moved on, so whatever went wrong before is old news.
		error = '';
		if (missed || line.length > 3) {
			// Actions that happened while this screen was away: go straight there.
			jump(next);
			return;
		}
		line.push(next);
		if (!playing) run();
	}

	function jump(next: MatchView) {
		runId++;
		line = [];
		playing = false;
		taker = '';
		won = '';
		results = null;
		dealing = false;
		viraUp = true;
		fresh = false;
		newest = next.seq;
		shown = next;
	}

	async function run() {
		const id = ++runId;
		playing = true;
		while (line.length) {
			const next = line.shift() as MatchView;
			await play(next, id);
			if (id !== runId) return;
			shown = next;
		}
		playing = false;
	}

	const seat = (id?: string) => shown.players.find((p) => p.id === id);

	// What takes longer than a plain move lasts what the server allows for (showTimes).
	async function play(next: MatchView, id: number) {
		for (const e of next.events) {
			const p = seat(e.player);
			switch (e.type) {
				case 'bet':
					shown.current = '';
					fresh = false;
					if (p) p.bet = e.bet ?? 0;
					if (e.auto) say(e.player === me ? `Seu tempo acabou: a mesa blefou ${e.bet} por você.` : `Tempo de ${name(e.player)} esgotado: a mesa blefou ${e.bet}.`, e.player === me);
					sound('select');
					await pause(300);
					break;
				case 'play':
					shown.current = '';
					won = '';
					if (e.player === me) launch = handEl?.querySelector(`[data-card="${e.card}"]`)?.getBoundingClientRect() ?? null;
					if (p) {
						p.play = e.card ?? null;
						p.cards = Math.max(0, p.cards - 1);
					}
					if (e.player === me) shown.hand = shown.hand.filter((c) => c !== e.card);
					if (e.auto) say(e.player === me ? 'Seu tempo acabou: a mesa jogou por você.' : `Tempo de ${name(e.player)} esgotado: a mesa jogou.`, e.player === me);
					sound('tap');
					haptic('tap');
					await pause(450);
					break;
				case 'turn':
					taker = e.player ?? '';
					// What the table did for me stays: the card lit up already says who took it.
					if (!note || !noteMine) say(e.player === me ? 'Você levou o turno!' : `${name(e.player)} levou o turno.`);
					sound(e.player === me ? 'win' : 'vote');
					if (e.player === me) haptic('success');
					await wait(showTimes.turn - GATHER);
					if (id !== runId) return;
					// The cards go to whoever took them, and then it counts.
					for (const s of shown.players) s.play = null;
					await wait(GATHER);
					if (id !== runId) return;
					if (p) {
						p.wins++;
						won = p.id;
					}
					shown.turns_left--;
					taker = '';
					break;
				case 'round':
					note = '';
					results = e.results ?? [];
					if (e.results?.find((r) => r.player === me)?.lost) {
						sound('lose');
						haptic('warning');
					}
					await wait(showTimes.round(e.results?.length ?? 0));
					if (id !== runId) return;
					results = null;
					break;
				case 'deal':
					await deal(next, id);
					break;
				case 'over':
					sound(e.winners?.includes(me) ? 'fanfare' : 'lose');
					break;
			}
			if (id !== runId) return;
		}
	}

	// A new round: the cards go out from the middle of the table, then the vira turns over and
	// says which card is the manilha.
	async function deal(next: MatchView, id: number) {
		dealing = true;
		viraUp = false;
		fresh = false;
		won = '';
		note = '';
		shown = bare(next);
		// The old cards leave first, so that every new one comes in.
		await settled();
		if (id !== runId) return;
		shown = { ...next, current: '' };
		sound('reveal');
		await pause(showTimes.deal - FLIP);
		if (id !== runId) return;
		viraUp = true;
		fresh = true;
		sound('select');
		await pause(FLIP);
		if (id !== runId) return;
		dealing = false;
	}

	// ---- Cards on the move ----

	// How long the cards take to reach whoever took the turn, and the vira to turn over (ms).
	// Both are part of showTimes.
	const GATHER = 300;
	const FLIP = 400;

	let handEl = $state<HTMLElement>();
	// Where the card I am playing was in my hand.
	let launch: DOMRect | null = null;

	/** Moves an element from (or to) dx, dy away at another size. Works with any transform it has. */
	const flight = (dx: number, dy: number, size: number, u: number) =>
		`translate: ${(dx * u).toFixed(1)}px ${(dy * u).toFixed(1)}px; scale: ${(1 + (size - 1) * u).toFixed(3)}`;
	const middle = (b: DOMRect) => [b.left + b.width / 2, b.top + b.height / 2];

	/** A card played comes from where it was: my hand, or the fan of whoever played it. */
	function arrive(node: HTMLElement, { i, n }: { i: number; n: number }) {
		let [dx, dy] = apart(i, i, n);
		let size = fanSize / playedSize;
		if (i === 0 && launch) {
			const [x, y] = middle(launch);
			const [tx, ty] = middle(node.getBoundingClientRect());
			[dx, dy, size] = [x - tx, y - ty, handSize / playedSize];
			launch = null;
		}
		return { duration: ms(300), easing: cubicOut, css: (_: number, u: number) => flight(dx, dy, size, u) };
	}

	/** The turn's cards go to whoever took it. */
	function gather(_: HTMLElement, { i, n }: { i: number; n: number }) {
		const to = seats.findIndex((p) => p.id === taker);
		if (to < 0) return { duration: 0 };
		const [dx, dy] = apart(i, to, n);
		return {
			duration: ms(GATHER - 40),
			easing: cubicIn,
			css: (t: number, u: number) => `${flight(dx, dy, fanSize / playedSize, u)}; opacity: ${Math.min(1, t * 2.5).toFixed(2)}`
		};
	}

	/** Card k of seat i comes from the middle of the table; its fan already faces that way. */
	function dealt(_: HTMLElement, { i, k }: { i: number; k: number }) {
		if (!dealing) return { duration: 0 };
		return {
			delay: ms(k * 45 + i * 15),
			duration: ms(260),
			easing: cubicOut,
			css: (t: number, u: number) => `${flight(0, -tablePx * 0.51, 1, u)}; opacity: ${Math.min(1, t * 4).toFixed(2)}`
		};
	}

	/** The same for card k of my hand. */
	function dealtToMe(node: HTMLElement, { k }: { k: number }) {
		if (!dealing || !tableEl) return { duration: 0 };
		const [x, y] = middle(tableEl.getBoundingClientRect());
		const [tx, ty] = middle(node.getBoundingClientRect());
		return {
			delay: ms(k * 45),
			duration: ms(320),
			easing: cubicOut,
			css: (t: number, u: number) => `${flight(x - tx, y - ty, viraSize / handSize, u)}; opacity: ${Math.min(1, t * 4).toFixed(2)}`
		};
	}

	// ---- The table ----

	const amPlayer = $derived(shown.players.some((p) => p.id === me));
	// Everyone in seat order, starting from me: I sit at the bottom, the others go round.
	const seats = $derived.by(() => {
		const i = shown.players.findIndex((p) => p.id === me);
		return i > 0 ? [...shown.players.slice(i), ...shown.players.slice(0, i)] : shown.players;
	});
	// Where seat i of n is: an angle from the bottom, clockwise, as a point on a circle of
	// radius r (in % of the table).
	const angle = (i: number, n: number) => 90 + (i * 360) / n;
	function point(i: number, n: number, r: number) {
		const a = (angle(i, n) * Math.PI) / 180;
		return [50 + Math.cos(a) * r, 50 + Math.sin(a) * r];
	}
	function at(i: number, n: number, r: number) {
		const [x, y] = point(i, n, r);
		return `left: ${x.toFixed(2)}%; top: ${y.toFixed(2)}%`;
	}
	// Where the seats are, and the cards they play.
	const SEAT = 51;
	const playedAt = $derived(seats.length >= 6 ? 32 : 30);
	// How far seat j is from the card seat i played, in px.
	function apart(i: number, j: number, n: number) {
		const [x, y] = point(i, n, playedAt);
		const [tx, ty] = point(j, n, SEAT);
		return [((tx - x) * tablePx) / 100, ((ty - y) * tablePx) / 100];
	}
	// A seat's cards face the middle of the table.
	const facing = (i: number, n: number) => angle(i, n) - 90;
	// Its name goes on the side away from the table: above for the far half, below for the near.
	const far = (i: number, n: number) => Math.sin((angle(i, n) * Math.PI) / 180) < -0.35;
	// A seat at the table's side: its tag starts at the seat's outer edge and grows toward the
	// middle, so a long name never leaves the screen.
	const side = (i: number, n: number) => {
		const c = Math.cos((angle(i, n) * Math.PI) / 180);
		return far(i, n) || Math.abs(c) < 0.8 ? '' : c < 0 ? 'left' : 'right';
	};
	// A seat off the middle: where its tag may grow outward, so two neighbours' tags never meet
	// (the far seats always; the near ones at a full table on a phone, to stay off my own).
	const lean = (i: number, n: number) => {
		const c = Math.cos((angle(i, n) * Math.PI) / 180);
		return Math.abs(c) < 0.3 || (far(i, n) && Math.abs(c) >= 0.7) ? '' : c < 0 ? 'left' : 'right';
	};

	// A phone or a wide screen, at the hub's own breakpoint.
	let mobile = $state(typeof window !== 'undefined' && window.matchMedia('(max-width: 899px)').matches);
	let short = $state(typeof window !== 'undefined' && window.matchMedia('(max-height: 600px)').matches);
	$effect(() => {
		const w = window.matchMedia('(max-width: 899px)');
		const h = window.matchMedia('(max-height: 600px)');
		const on = () => {
			mobile = w.matches;
			short = h.matches;
		};
		w.addEventListener('change', on);
		h.addEventListener('change', on);
		return () => {
			w.removeEventListener('change', on);
			h.removeEventListener('change', on);
		};
	});
	// Card sizes (1 is 75 by 100 px). What is on the table follows the table's own size, whatever
	// the screen, and a full table plays smaller cards so seven fit round the vira.
	let tableEl = $state<HTMLElement>();
	let tablePx = $state(280);
	let stagePx = $state(360);
	$effect(() => {
		if (!tableEl) return;
		const measure = () => {
			tablePx = tableEl?.offsetWidth || 280;
			stagePx = tableEl?.parentElement?.offsetWidth || 360;
		};
		measure();
		const watch = new ResizeObserver(measure);
		watch.observe(tableEl);
		if (tableEl.parentElement) watch.observe(tableEl.parentElement);
		return () => watch.disconnect();
	});
	const crowd = $derived(seats.length >= 6);
	// How far a seat's middle is from the nearer edge of the room (the stage and the page's
	// padding beside it): a tag is never wider than what it has there.
	const reach = (i: number, n: number) =>
		Math.round((stagePx - tablePx) / 2 + tablePx * (0.5 - Math.abs(Math.cos((angle(i, n) * Math.PI) / 180)) * 0.51) + (mobile ? 12 : 24));
	const playedSize = $derived((tablePx * (crowd ? 0.145 : 0.17)) / 75);
	const viraSize = $derived((tablePx * (crowd ? 0.16 : 0.18)) / 75);
	// Under about 50 px wide, a card on the table shows only its rank and suit, large.
	const compact = $derived(playedSize < 0.7);
	const fanSize = $derived(Math.min(0.5, Math.max(0.24, (tablePx * 0.1) / 75)));
	// A fan turns with its seat, so it gets a square to turn in and never covers the name tag.
	const fanBox = $derived(Math.round(75 * fanSize * 2.9));
	// How far a name tag goes into its fan's square. On a phone, the tag of a seat at the
	// table's side starts below the card that seat plays, even when it wins and grows.
	function tuck(i: number, n: number) {
		const usual = Math.round(75 * fanSize * 0.5);
		if (!mobile || crowd || !side(i, n)) return usual;
		const cardEnd = ((point(i, n, playedAt)[1] - point(i, n, SEAT)[1]) * tablePx) / 100 + 60 * playedSize + 3;
		return Math.min(usual, Math.round(fanBox / 2 - cardEnd));
	}
	// How a fan of n backs opens: each one a step across and a few degrees round.
	function fan(k: number, n: number) {
		const mid = (n - 1) / 2;
		return `transform: translateX(${((k - mid) * 34).toFixed(1)}%) rotate(${((k - mid) * 9).toFixed(1)}deg) translateY(${(Math.abs(k - mid) * 4).toFixed(1)}%)`;
	}

	const over = $derived(shown.phase === 'over');
	const myTurn = $derived(!over && !playing && shown.current === me);
	const betting = $derived(myTurn && shown.phase === 'bet');
	const canPlay = $derived(myTurn && shown.phase === 'play' && !busy);
	const mine = $derived(seat(me));
	const isManilha = (card: number | null) => viraUp && card !== null && Math.floor(card / 4) === shown.manilha;
	const status = $derived.by(() => {
		if (over) return 'Partida encerrada';
		if (results) return `Fim da rodada ${shown.round}`;
		if (dealing) return `Rodada ${shown.round}: nova vira`;
		if (shown.current === me) {
			if (shown.phase === 'play') return 'Sua vez: escolha uma carta';
			// The last of two in a round of one turn: the rule leaves them no choice.
			return shown.options.length === 1 ? 'Seu blefe: só resta esta opção' : 'Seu blefe: quantos turnos você vence?';
		}
		if (!shown.current) return shown.phase === 'bet' ? 'Apostas de blefe' : 'Carta na mesa';
		return shown.phase === 'bet' ? `${name(shown.current)} está blefando` : `Vez de ${name(shown.current)}`;
	});

	// How a blefe is going, from what the whole table sees: 'hit' while the turns won are
	// exactly the ones said, 'miss' once that can't happen any more (too many won, or not
	// enough turns or cards left to get there).
	function tally(p: PlayerView): '' | 'hit' | 'miss' {
		if (p.bet === null || shown.phase !== 'play') return '';
		const chances = Math.min(shown.turns_left, p.cards + (p.play !== null ? 1 : 0));
		if (p.wins > p.bet || p.bet - p.wins > chances) return 'miss';
		return p.wins === p.bet ? 'hit' : '';
	}
	const tallyWord = { '': '', hit: ', no blefe', miss: ', blefe perdido' };
	// The turns everyone said so far: the last to bet can't make it the round's turns.
	const said = $derived(shown.players.reduce((n, p) => n + (p.bet ?? 0), 0));
	// The card taking the turn so far, once there are two to compare.
	const leading = $derived.by(() => {
		const down = shown.players.filter((p) => p.play !== null);
		if (down.length < 2) return '';
		return down.reduce((a, b) => (strength(b.play as number, shown.manilha) > strength(a.play as number, shown.manilha) ? b : a)).id;
	});

	// The ranks from the weakest to the strongest, for whoever doesn't know them: during a
	// round its manilha leaves its usual place and goes last.
	const order = $derived(over ? ranks : ranks.filter((_, i) => i !== shown.manilha));

	// The table by place, for the end: the winners, then whoever lasted longest. Players who
	// left in the same round share a place.
	const better = (a: PlayerView, b: PlayerView) =>
		Number(shown.winners.includes(a.id)) - Number(shown.winners.includes(b.id)) || a.out_round - b.out_round;
	const ranking = $derived(
		[...shown.players]
			.sort((a, b) => better(b, a))
			.map((p) => ({ ...p, place: 1 + shown.players.filter((o) => better(o, p) > 0).length }))
	);
	// Someone with fewer cards than the round has turns waits for its end.
	const noCards = $derived(
		!over && !dealing && !taker && !results && shown.phase === 'play' && shown.turns_left > 0 && !shown.hand.length && mine?.play === null
	);
	// Whether the end has to scroll, so its buttons lie over the ranking and need a ground.
	let endEl = $state<HTMLElement>();
	let longEnd = $state(false);
	function measureEnd() {
		const scrollers = [document.documentElement, endEl?.parentElement];
		longEnd = scrollers.some((el) => !!el && el.scrollHeight > el.clientHeight + 1);
	}
	$effect(() => {
		if (!endEl) return;
		const watch = new ResizeObserver(measureEnd);
		watch.observe(endEl);
		window.addEventListener('resize', measureEnd);
		return () => {
			watch.disconnect();
			window.removeEventListener('resize', measureEnd);
		};
	});
	const list = new Intl.ListFormat('pt-BR');
	const iWon = $derived(shown.winners.includes(me));
	const myResult = $derived(results?.find((r) => r.player === me));

	// ---- My hand ----

	// From the weakest to the strongest of this round, the manilhas last.
	const hand = $derived([...shown.hand].sort((a, b) => strength(a, shown.manilha) - strength(b, shown.manilha)));
	const handSize = $derived(mobile ? (short ? 0.85 : 1.1) : short ? 0.9 : 1.2);
	// A tap picks a card and a second one (or the button) plays it, so a slip of the thumb
	// doesn't cost a card. The last card of a hand needs no picking.
	let picked = $state<number | null>(null);
	const canPick = $derived(!over && shown.phase === 'play' && !mine?.out);
	const chosen = $derived(
		!canPick ? null : picked !== null && shown.hand.includes(picked) ? picked : canPlay && shown.hand.length === 1 ? shown.hand[0] : null
	);
	function tap(card: number) {
		if (!canPick) return;
		if (chosen === card) {
			if (canPlay) act({ type: 'play', card });
			return;
		}
		picked = card;
		sound('select');
		haptic('select');
	}
	// The fan: cards overlap only as much as the screen asks for, and turn a little round.
	let handPx = $state(340);
	const lap = $derived.by(() => {
		const n = hand.length;
		const w = 75 * handSize;
		return n < 2 ? 0 : Math.min(mobile ? 6 : 10, Math.max(-w * 0.45, (handPx - 20 - n * w) / (n - 1)));
	});
	function held(k: number, n: number) {
		const d = k - (n - 1) / 2;
		return `margin-left: ${k ? lap.toFixed(1) : 0}px; transform: rotate(${(d * 3).toFixed(1)}deg) translateY(${(d * d * 1.5).toFixed(1)}px)`;
	}

	// The bets I may make, and the ones the round has that I may not (the last to bet).
	const bets = $derived.by(() => {
		const top = Math.min(shown.turns, mine?.cards ?? 0);
		return Array.from({ length: top + 1 }, (_, n) => ({ n, ok: shown.options.includes(n) }));
	});

	// ---- The timer ----

	// The server's clock, so a phone with the wrong time still counts down right.
	let skew = 0;
	$effect(() => {
		skew = Date.now() - Date.parse(match.now);
	});
	let tick = $state(Date.now());
	let calledAt = 0;
	// Nobody is on the clock while the match's last card and result show.
	const left = $derived(match.phase === 'over' ? 30 : Math.min(30, Math.max(0, Math.ceil((Date.parse(match.deadline) - (tick - skew)) / 1000))));
	const hurry = $derived(left <= 5);
	const clock = setInterval(() => {
		tick = Date.now();
		callTime();
	}, 500);
	onDestroy(() => {
		clearInterval(clock);
		clearTimeout(noteTimer);
		clearTimeout(errorTimer);
		music.destroy();
	});

	// My turn calls me, even with the chat open over the table: once when it comes, and in its
	// last seconds.
	$effect(() => {
		if (!myTurn) return;
		untrack(() => {
			sound('turn');
			haptic('select');
			if (!noteMine) note = '';
		});
	});
	const rush = $derived(myTurn && hurry && left > 0);
	$effect(() => {
		if (rush) untrack(() => haptic('warning'));
	});
	$effect(() => {
		if (rush && left) untrack(() => sound('tick'));
	});

	// ---- Music ----

	// A roda de samba at the back of the bar while the match runs, and a slow last one when
	// it is over. Each phone plays its own, under the game's sounds; the button turns it off
	// on this phone, and it stays off with the hub's sounds off.
	const music = new Music();
	music.setVolume(0.22);
	const MUSIC_KEY = 'truco2:music';
	let musicOn = $state(
		(() => {
			try {
				return localStorage.getItem(MUSIC_KEY) !== 'off';
			} catch {
				return true;
			}
		})()
	);
	const tune = $derived(feel.sound && musicOn);
	$effect(() => music.play(tune ? (over ? SAIDEIRA : SAMBA) : null));
	function toggleMusic() {
		musicOn = !tune;
		// Asking for music with the hub's sounds off turns them on: there is no other way to hear it.
		if (musicOn && !feel.sound) {
			feel.sound = true;
			saveFeel();
		}
		try {
			localStorage.setItem(MUSIC_KEY, musicOn ? 'on' : 'off');
		} catch {
			// private mode: the choice lasts until the page closes
		}
		say(musicOn ? `Música ligada: ${over ? SAIDEIRA.name : SAMBA.name}` : 'Música desligada');
	}

	// When the time of whoever the table waits on runs out, someone has to tell the server,
	// which then bets or plays for them. Their own phone does it first, and plays the card they
	// had picked, if any; the others wait a little longer each, in case that phone is gone.
	function callTime() {
		if (match.phase === 'over' || playing || !amPlayer) return;
		const late = tick - skew - Date.parse(match.deadline);
		const turnOf = match.players.findIndex((p) => p.id === me);
		const mineToCall = match.current === me;
		const grace = mineToCall ? 0 : 1500 + turnOf * 700;
		if (late < grace || tick - calledAt < 2500 || (mineToCall && busy)) return;
		calledAt = tick;
		const send = (action: Record<string, unknown>) => api.post<Room>(`/rooms/${room.code}/action`, action);
		// Read before `busy` goes up: a last card is only chosen while I can play it.
		const card = mineToCall && match.phase === 'play' ? chosen : null;
		if (card === null) {
			send({ type: 'timeout' }).then(onroom, () => {});
			return;
		}
		const mineByTap = picked === card;
		busy = true;
		send({ type: 'play', card })
			.then((r) => {
				say(mineByTap ? 'Seu tempo acabou: foi a carta que você escolheu.' : 'Seu tempo acabou: foi a sua última carta.', true);
				onroom(r);
			})
			.catch((err) => {
				// Refused, whatever the reason: the table plays, so the match never stops here.
				if (err instanceof ApiError && err.status === 400) return send({ type: 'timeout' }).then(onroom);
			})
			.catch(() => {})
			.finally(() => (busy = false));
	}

	// ---- Actions ----

	async function act(action: Record<string, unknown>) {
		if (busy) return;
		error = '';
		busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, action));
		} catch (err) {
			fail(err);
		} finally {
			busy = false;
		}
	}

	function bet(o: { n: number; ok: boolean }) {
		if (o.ok) act({ type: 'bet', bet: o.n });
		else say(`Esse não pode: a soma dos blefes daria ${shown.turns}.`);
	}

	// Once the match is over there is nothing to warn about: out means out.
	const quit = () => (over ? onleave() : (sheet = 'quit'));
	$effect(() => {
		if (over && untrack(() => sheet) === 'quit') sheet = '';
	});

	async function stop() {
		sheet = '';
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			fail(err);
		}
	}
</script>

<!-- Turns won over turns said, colored by how the blefe is going. -->
{#snippet score(p: PlayerView)}
	{#if p.out}
		<span class="pill dead">fora</span>
	{:else if p.bet !== null}
		<span class="pill {tally(p)}" class:won={won === p.id}><b>{p.wins}</b>/{p.bet}</span>
	{/if}
{/snippet}

<!-- A photo with the timer running round it while the table waits on that player. -->
{#snippet face(id: string, size: number)}
	<span class="ring" class:on={!over && shown.current === id} class:hurry style="--p: {left / 30}">
		{#if people[id]}<Avatar user={people[id]} {size} radius={size / 2} />{/if}
	</span>
{/snippet}

<!-- Two cards, one over the other: the button that shows which card beats which. -->
{#snippet cardsIcon(size: number)}
	<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
		<rect x="3" y="7" width="11" height="14" rx="2" />
		<path d="M8 7V5a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v11a2 2 0 0 1-2 2h-2" />
	</svg>
{/snippet}

<!-- A pair of notes, struck through while the music is off. -->
{#snippet musicIcon(size: number)}
	<svg width={size} height={size} viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
		<path d="M9 18V6l10-2v12" />
		<circle cx="6.5" cy="18" r="2.5" />
		<circle cx="16.5" cy="16" r="2.5" />
		{#if !tune}<path d="M4 4l16 16" />{/if}
	</svg>
{/snippet}

{#snippet chatBadge()}
	{#if unread}<b class="unread" aria-hidden="true">{unread > 9 ? '9+' : unread}</b>{/if}
{/snippet}

<div class="t2" class:mobile class:desktop={!mobile} class:short class:crowd class:spread={crowd || !mobile} class:over>
	{#if mobile}
		<header class="bar">
			<div class="brand">
				<span class="logoBox"><Logo size={22} /></span>
				<span class="brandText">Truco 2</span>
			</div>
			<nav class="tools" aria-label="Menu da partida">
				<button class="tool" onclick={() => (sheet = 'help')} aria-label="Como jogar"><Icon name="book" size={20} /></button>
				<button class="tool" onclick={() => (sheet = 'cards')} aria-label="Força das cartas">{@render cardsIcon(20)}</button>
				<button class="tool" class:off={!tune} onclick={toggleMusic} aria-label="Música" aria-pressed={tune}>{@render musicIcon(20)}</button>
				<button class="tool" onclick={onchat} aria-label={unread ? `Chat, ${plural(unread, 'mensagem nova', 'mensagens novas')}` : 'Chat'}>
					<Icon name="chat" size={20} />{@render chatBadge()}
				</button>
				<button class="tool" onclick={quit} aria-label="Sair"><Icon name="logout" size={20} /></button>
			</nav>
		</header>
	{:else}
		<aside class="sidebar">
			<div class="sbHeader">
				<div class="titleRow">
					<span class="logoBox"><Logo size={26} /></span>
					<span class="sbTitle">Truco 2</span>
				</div>
				<p class="sbSub">Olá, {people[me]?.name ?? ''}</p>
			</div>
			<ul class="menu">
				<li><button onclick={() => (sheet = 'help')}><Icon name="book" size={22} /><span>Como jogar</span></button></li>
				<li><button onclick={() => (sheet = 'cards')}>{@render cardsIcon(22)}<span>Força das cartas</span></button></li>
				<li>
					<button role="switch" aria-checked={tune} onclick={toggleMusic}>
						{@render musicIcon(22)}<span>Música</span><small>{tune ? 'ligada' : 'desligada'}</small>
					</button>
				</li>
				<li>
					<button onclick={onchat}>
						<Icon name="chat" size={22} /><span>Chat</span>{@render chatBadge()}
					</button>
				</li>
				<li class="divider" role="separator"></li>
				<li><button onclick={quit}><Icon name="logout" size={22} /><span>Sair</span></button></li>
			</ul>
		</aside>
	{/if}

	<div class="match">
		<div class="room">
			<div class="heads">
				<h1>Sala Do Jogo</h1>
				{#if !over}
					<!-- The round at a glance: one strip, the time left running along its edge. -->
					<div class="hud">
						<dl>
							<div class:hurry><dt>Tempo</dt><dd>{left}<small>s</small></dd></div>
							<div><dt>Rodada</dt><dd>{shown.round}</dd></div>
							<div><dt>Turno</dt><dd>{Math.min(shown.turn, shown.turns)}<small>/{shown.turns}</small></dd></div>
							<div><dt>Blefes</dt><dd>{said}<small>/{shown.turns}</small></dd></div>
							<div class="hot" class:fresh><dt>Manilha</dt><dd>{viraUp ? ranks[shown.manilha] : '?'}</dd></div>
						</dl>
						<i class="time" class:hurry style="width: {(left / 30) * 100}%" aria-hidden="true"></i>
					</div>
				{/if}
			</div>
			<p class="status" class:you={myTurn && !note && !error} class:bad={!!error} role="status">{error || note || status}</p>

			{#if over}
				<section class="end" bind:this={endEl} in:fly={{ y: 20, duration: ms(400) }} onintroend={measureEnd}>
					<span class="trophy" in:scale={{ start: 0.4, duration: ms(500), easing: backOut }}><Logo size={short ? 40 : 72} /></span>
					<h2>
						{#if shown.winners.length > 1}
							Empate: {list.format(shown.winners.map((id) => name(id)))}
						{:else}
							{iWon ? 'Você venceu!' : `${name(shown.winners[0])} venceu!`}
						{/if}
					</h2>
					<p class="lead">
						{shown.winners.length > 1
							? 'Os últimos perderam a última carta na mesma rodada.'
							: `Sobrou só ${iWon ? 'você' : name(shown.winners[0])} com cartas, depois de ${plural(shown.round, 'rodada', 'rodadas')}.`}
					</p>
					<ol class="ranking">
						{#each ranking as p, i (p.id)}
							<li class:first={p.place === 1} class:self={p.id === me} in:fly={{ x: -16, duration: ms(260), delay: ms(150 + i * 80) }}>
								<span class="place">{p.place}º</span>
								{#if people[p.id]}<Avatar user={people[p.id]} size={32} radius={16} />{/if}
								<span class="rname">{name(p.id)}</span>
								<span class="rnote">
									{#if p.place === 1}
										{p.lives > 0 ? plural(p.lives, 'carta', 'cartas') : 'empatou'}
									{:else}
										saiu na rodada {p.out_round}
									{/if}
								</span>
							</li>
						{/each}
					</ol>
					<!-- Always on the screen, however long the ranking is. -->
					<div class="next" class:covers={longEnd}>
						{#if isHost}
							<button class="btn block" onclick={stop}>Jogar de novo</button>
						{:else}
							<p class="lead">Esperando o host começar outra partida.</p>
						{/if}
						<button class="btn ghost block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
					</div>
				</section>
			{:else}
				<div class="stage">
					<div class="table" bind:this={tableEl}>
						{#each seats as p, i (p.id)}
							{#if p.id !== me}
								<button
									class="seat"
									class:turn={shown.current === p.id}
									class:out={p.out}
									class:far={far(i, seats.length)}
									class:left={side(i, seats.length) === 'left'}
									class:right={side(i, seats.length) === 'right'}
									class:ll={lean(i, seats.length) === 'left'}
									class:lr={lean(i, seats.length) === 'right'}
									style="{at(i, seats.length, SEAT)}; --tuck: {tuck(i, seats.length)}px; --reach: {reach(i, seats.length)}px"
									onclick={() => onplayer?.(p.id)}
									aria-label="{name(p.id)}: {p.out ? 'fora da partida' : plural(p.cards, 'carta', 'cartas')}{p.bet !== null ? `, disse ${p.bet} e venceu ${p.wins}${tallyWord[tally(p)]}` : ''}{shown.current === p.id ? ', é a vez' : ''}"
								>
									<!-- As many backs as the player holds, opened like a hand and facing the table. -->
									<span class="fan" style="width: {fanBox}px; height: {fanBox}px; transform: rotate({facing(i, seats.length)}deg)">
										{#each { length: p.cards } as _, k (k)}
											<span style={fan(k, p.cards)} in:dealt={{ i, k }}><Card back scale={fanSize} /></span>
										{/each}
										{#if p.cards === 0}<span class="none"></span>{/if}
									</span>
									<span class="tag">
										<span class="who">{@render face(p.id, mobile ? 18 : 24)}<span class="nm">{name(p.id)}</span></span>
										{@render score(p)}
									</span>
								</button>
							{/if}
							{#if p.play !== null}
								<span
									class="played"
									class:lead={!taker && leading === p.id}
									class:took={taker === p.id}
									class:lost={taker && taker !== p.id}
									style="{at(i, seats.length, playedAt)}; --turn: {facing(i, seats.length) * 0.08}deg"
								>
									<span class="flyer" in:arrive={{ i, n: seats.length }} out:gather={{ i, n: seats.length }}>
										<Card card={p.play} scale={playedSize} manilha={isManilha(p.play)} {compact} />
									</span>
								</span>
							{/if}
						{/each}
						<span class="vira">
							<span class="flipper" class:down={!viraUp}>
								<span class="front"><Card card={shown.vira} scale={viraSize} {compact} /></span>
								{#if dealing}<span class="rear"><Card back scale={viraSize} /></span>{/if}
							</span>
							<small>Vira</small>
						</span>
						<!-- My own tag, at my seat: the bottom of the table. -->
						{#if amPlayer && mine}
							<span class="tag self" class:turn={shown.current === me} class:out={mine.out}>
								<span class="who">{@render face(me, mobile ? 18 : 24)}<span class="nm">Você</span></span>
								{@render score(mine)}
							</span>
						{/if}

						{#if results}
							<div class="results" role="status" transition:scale={{ start: 0.92, duration: ms(180) }}>
								<h3>Fim da rodada {shown.round}</h3>
								{#if myResult}
									<p class="verdict" class:lost={myResult.lost}>
										{#if !myResult.lost}
											Você acertou o blefe
										{:else if myResult.lives === 0}
											Você errou o blefe e está fora
										{:else}
											Você errou o blefe: uma carta a menos
										{/if}
									</p>
								{/if}
								<ul>
									{#each results as r (r.player)}
										<li class:lost={r.lost} class:self={r.player === me}>
											{#if people[r.player]}<Avatar user={people[r.player]} size={20} radius={10} />{/if}
											<span class="rn">{name(r.player)}</span>
											<span class="pill {r.lost ? 'miss' : 'hit'}" aria-label="disse {r.bet}, venceu {r.wins}"><b>{r.wins}</b>/{r.bet}</span>
											<b class="fate">{r.lives === 0 ? 'fora' : r.lost ? `−1, fica com ${r.lives}` : `fica com ${r.lives}`}</b>
										</li>
									{/each}
								</ul>
							</div>
						{/if}
					</div>
				</div>

				{#if amPlayer && mine}
					<section class="me" class:turn={myTurn} aria-label="Você">
						<!-- Always there, so the table doesn't move when the buttons come and go. -->
						<div class="slot">
							{#if betting}
								<div class="bets" role="group" aria-label="Seu blefe: quantos turnos você vence?" in:fly={{ y: 10, duration: ms(200) }}>
									{#each bets as o (o.n)}
										<button
											class="btn"
											class:blocked={!o.ok}
											disabled={busy}
											aria-disabled={!o.ok}
											aria-label={o.ok ? plural(o.n, 'turno', 'turnos') : `${o.n}: não pode, a soma dos blefes daria ${shown.turns}`}
											onclick={() => bet(o)}>{o.n}</button
										>
									{/each}
								</div>
							{:else if canPlay && chosen !== null}
								<button class="btn play" in:fly={{ y: 10, duration: ms(160) }} onclick={() => act({ type: 'play', card: chosen })}>
									Jogar {cardName(chosen)}
								</button>
							{:else if canPlay}
								<p class="hint">Toque numa carta para escolher</p>
							{:else if mine.out}
								<p class="hint">Você está fora da partida.</p>
							{:else if noCards}
								<p class="hint">Suas cartas acabaram: espere o fim da rodada.</p>
							{/if}
						</div>
						<ul class="hand" class:ready={canPlay} class:pickable={canPick} style="--ch: {Math.round(100 * handSize)}px" bind:this={handEl} bind:clientWidth={handPx}>
							{#each hand as c, k (c)}
								<li style={held(k, hand.length)} animate:flip={{ duration: ms(200) }} in:dealtToMe={{ k }}>
									<button
										data-card={c}
										class:picked={chosen === c}
										disabled={!canPick}
										aria-pressed={chosen === c}
										onclick={() => tap(c)}
										aria-label="{cardName(c)}{isManilha(c) ? ', manilha' : ''}{chosen === c && canPlay ? ': toque de novo para jogar' : ''}"
									>
										{#if isManilha(c)}<span class="flag" aria-hidden="true">manilha</span>{/if}
										<Card card={c} scale={handSize} manilha={isManilha(c)} />
									</button>
								</li>
							{/each}
						</ul>
					</section>
				{/if}
			{/if}
		</div>

		{#if !mobile && !over}
			<!-- The wide screen's side column: the round's score, seat by seat. -->
			<aside class="board" aria-label="Placar">
				<h2>Placar</h2>
				<ol>
					{#each shown.players as p (p.id)}
						<li class:turn={shown.current === p.id} class:out={p.out}>
							<button onclick={() => onplayer?.(p.id)} disabled={p.id === me}>
								{@render face(p.id, 28)}
								<span class="bname">{name(p.id)}</span>
								<span class="lives" aria-label={p.out ? 'fora' : plural(p.lives, 'carta', 'cartas')}>
									{#each { length: 5 } as _, k (k)}<i class:on={k < p.lives}></i>{/each}
								</span>
								{@render score(p)}
							</button>
						</li>
					{/each}
				</ol>
				<p class="legend"><span class="pill"><b>1</b>/2</span> venceu 1 turno dos 2 que disse</p>
				<p class="legend"><span class="lives"><i class="on"></i><i class="on"></i><i></i></span> cartas que ainda recebe</p>
			</aside>
		{/if}
	</div>

	{#if sheet}
		<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && (sheet = '')} transition:fade={{ duration: ms(150) }}>
			<div class="sheet-card" role="dialog" aria-modal="true" aria-labelledby="t2-sheet-title" use:dialog={() => (sheet = '')} in:fly={{ y: 40, duration: ms(220) }}>
				{#if sheet === 'help'}
					<div class="sheet-body">
						<h2 id="t2-sheet-title">Como jogar</h2>
						<p class="key">
							Na mesa, <span class="pill"><b>1</b>/2</span> ao lado de um nome quer dizer que a pessoa venceu 1 turno dos 2 que disse.
							<span class="pill hit"><b>2</b>/2</span> está no blefe; <span class="pill miss"><b>3</b>/2</span> já errou. No alto da tela, Blefes 6/5 quer dizer que
							os blefes da mesa somam 6 numa rodada de 5 turnos.
						</p>
						<ol class="how">
							{#each howTo as step, i (i)}<li>{step}</li>{/each}
						</ol>
					</div>
					<div class="sheet-foot"><button class="btn block" onclick={() => (sheet = '')}>Entendi</button></div>
				{:else if sheet === 'cards'}
					<div class="sheet-body">
						<h2 id="t2-sheet-title">Força das cartas</h2>
						{#if over}
							<p>A cada rodada, a carta seguinte à vira é a manilha e ganha de todas as outras. Fora ela, a ordem é esta:</p>
						{:else}
							<p>
								Nesta rodada a vira é
								<b class="vira-name" class:red={suitOf(shown.vira).red}>{rankOf(shown.vira)}{suitOf(shown.vira).glyph}</b>, então a manilha é a carta seguinte,
								<b class="hot-name">{ranks[shown.manilha]}</b>: ela ganha de todas as outras.
							</p>
						{/if}
						<div>
							<ol class="order" aria-label="Da mais fraca para a mais forte">
								{#each order as r (r)}<li>{r}</li>{/each}
								{#if !over}<li class="top"><span class="flag" aria-hidden="true">manilha</span>{ranks[shown.manilha]}</li>{/if}
							</ol>
							<p class="scale" aria-hidden="true"><span>mais fraca</span><i></i><span>mais forte</span></p>
						</div>
						<h3>Na mesma carta, o naipe decide</h3>
						<ol class="suits" aria-label="Do naipe mais fraco para o mais forte">
							{#each suits as st (st.id)}<li class:red={st.red}><b>{st.glyph}</b>{st.id}</li>{/each}
						</ol>
						<p>Vale entre manilhas também: a manilha de paus é a maior carta da rodada.</p>
						{#if amPlayer && !over && !mine?.out}
							<p class="key">A sua mão já fica nessa ordem: a mais fraca à esquerda, a mais forte à direita.</p>
						{/if}
					</div>
					<div class="sheet-foot"><button class="btn block" onclick={() => (sheet = '')}>Entendi</button></div>
				{:else}
					<div class="sheet-body">
						<h2 id="t2-sheet-title">Sair da partida?</h2>
						{#if isHost}
							<p>Você é o host: encerrar a partida leva todo mundo de volta para o lobby, e ela não conta.</p>
						{:else}
							<p>Só o host encerra a partida. Enquanto ela corre, a mesa joga por você quando o seu tempo acabar.</p>
						{/if}
					</div>
					<div class="sheet-foot">
						{#if isHost}<button class="btn primary block" onclick={stop}>Encerrar a partida</button>{/if}
						<button class="btn ghost block" onclick={() => (sheet = '')}>Voltar para a mesa</button>
					</div>
				{/if}
			</div>
		</div>
	{/if}
</div>

<style>
	.t2 {
		--primary: #fe6b01;
		--glow: #db781c;
		--panel: rgba(15, 9, 12, 0.6);
		--line: rgba(254, 107, 1, 0.35);
		--soft: #d6d2cf;
		--dim: #a3a2a6;
		--good: #86dd8f;
		--bad: #ff8a7a;
		font-family: 'Roboto', 'Helvetica', 'Arial', sans-serif;
		color: #fff;
		line-height: 1.4;
		/* The dark room: a warm light over the table, falling off to near black. */
		background: radial-gradient(120% 70% at 50% 42%, #2a1c14 0%, #17110f 45%, #0c0709 100%);
		min-height: 100dvh;
	}
	/* Two quick taps on a card play it; they never zoom the page. */
	.t2,
	.t2 :global(*) {
		touch-action: manipulation;
	}
	:global(body:has(.t2)) {
		background: #0c0709;
	}
	.t2 p,
	.t2 h1,
	.t2 h2,
	.t2 h3 {
		margin: 0;
	}
	.logoBox {
		box-sizing: content-box;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		width: 1.4rem;
		height: 1.4rem;
		padding: 0.3rem;
		border-radius: 9px;
		background-color: #dc8230;
	}

	/* ---- Small pieces used all over: the score pill, the timer ring, the unread count ---- */
	.pill {
		display: inline-flex;
		align-items: baseline;
		padding: 2px 7px;
		border-radius: 999px;
		background: rgba(255, 255, 255, 0.12);
		color: var(--soft);
		font-size: 0.72rem;
		font-weight: 500;
		font-variant-numeric: tabular-nums;
		line-height: 1.25;
		white-space: nowrap;
	}
	.pill b {
		color: #fff;
		font-weight: 800;
	}
	.pill.hit {
		background: rgba(92, 200, 110, 0.2);
		color: #a9e6b0;
	}
	.pill.hit b {
		color: var(--good);
	}
	.pill.miss {
		background: rgba(255, 90, 74, 0.2);
		color: #ffb9b0;
	}
	.pill.miss b {
		color: var(--bad);
	}
	.pill.dead {
		color: var(--dim);
	}
	/* The turn just taken lands on its player's score. */
	.pill.won {
		animation: won 0.5s ease-out;
	}
	@keyframes won {
		30% {
			transform: scale(1.35);
			box-shadow: 0 0 12px var(--glow);
		}
	}
	.ring {
		display: inline-grid;
		place-items: center;
		padding: 2px;
		border-radius: 50%;
		background: rgba(255, 255, 255, 0.16);
		line-height: 0;
		flex-shrink: 0;
	}
	.ring.on {
		background: conic-gradient(var(--primary) calc(var(--p) * 1turn), rgba(255, 255, 255, 0.16) 0);
	}
	.ring.on.hurry {
		background: conic-gradient(#ff5a4a calc(var(--p) * 1turn), rgba(255, 255, 255, 0.16) 0);
	}
	.unread {
		min-width: 18px;
		height: 18px;
		padding: 0 5px;
		box-sizing: border-box;
		border-radius: 9px;
		background: var(--primary);
		color: #fff;
		font-size: 11px;
		font-weight: 700;
		line-height: 18px;
		text-align: center;
	}

	/* ---- The phone's bar: the mark, the name and the three things a match needs ---- */
	.bar {
		position: sticky;
		top: 0;
		z-index: 20;
		box-sizing: content-box;
		height: 52px;
		padding: var(--safe-top) 12px 0 16px;
		display: flex;
		align-items: center;
		justify-content: space-between;
		background: #000;
		border-bottom: 1px solid var(--primary);
	}
	.short .bar {
		height: 46px;
	}
	.brand {
		display: flex;
		align-items: center;
		gap: 0.65rem;
	}
	.brandText {
		font-size: 1.35rem;
		font-weight: bold;
		color: var(--primary);
	}
	/* Five buttons and the name only fit a wide phone: on the others the mark stays alone. */
	@media (max-width: 409px) {
		.brandText {
			display: none;
		}
	}
	.tools {
		display: flex;
		gap: 6px;
	}
	.tool {
		position: relative;
		width: 44px;
		height: 44px;
		border-radius: 50%;
		background: #000;
		border: 1px solid var(--line);
		color: var(--primary);
		display: grid;
		place-items: center;
		padding: 0;
	}
	.tool.off {
		color: var(--dim);
		border-color: rgba(255, 255, 255, 0.2);
	}
	.tool .unread {
		position: absolute;
		top: -2px;
		right: -4px;
	}

	/* ---- The wide screen's sidebar ---- */
	.sidebar {
		width: 15rem;
		flex-shrink: 0;
		background-color: var(--panel);
		border-right: 1px solid var(--line);
	}
	.sbHeader {
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
		padding: 1.25rem 1rem 0.75rem;
	}
	.titleRow {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}
	.sbTitle {
		color: var(--primary);
		font-size: 24px;
		font-weight: 700;
	}
	.sbSub {
		color: var(--soft);
		font-size: 0.95rem;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.menu {
		list-style: none;
		margin: 0;
		padding: 8px;
	}
	.menu button {
		width: 100%;
		min-height: 48px;
		padding: 8px 12px;
		border: 0;
		border-radius: 10px;
		background: none;
		display: flex;
		align-items: center;
		gap: 16px;
		font: inherit;
		font-size: 1rem;
		color: var(--dim);
		text-align: left;
	}
	.menu li:first-child button {
		color: var(--primary);
	}
	.menu .unread,
	.menu small {
		margin-left: auto;
	}
	.menu small {
		font-size: 0.8rem;
	}
	.menu .divider {
		height: 1px;
		margin: 8px 12px;
		background: rgba(255, 255, 255, 0.12);
	}

	/* ---- The room: the round's strip, the status, the table, my side ---- */
	.match {
		display: flex;
		min-width: 0;
	}
	.room {
		flex: 1;
		min-width: 0;
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
	}
	.mobile .room {
		/* The table takes the height the rest leaves (--rest: the bar, the strip, the status, the
		   seats above the table, my line, the buttons and the hand), so the hand never falls off
		   the screen. */
		--h: calc(100dvh - 456px - var(--safe-top) - var(--safe-bottom));
		min-height: calc(100dvh - 53px - var(--safe-top));
		padding: 10px 16px calc(10px + var(--safe-bottom));
		gap: 6px;
	}
	.mobile.short .room {
		--h: calc(100dvh - 364px - var(--safe-top) - var(--safe-bottom));
		min-height: calc(100dvh - 47px - var(--safe-top));
		padding: 8px 16px calc(8px + var(--safe-bottom));
		gap: 4px;
	}
	.t2.desktop {
		display: flex;
		height: 100dvh;
		overflow: hidden;
	}
	.desktop .match {
		flex: 1;
	}
	.desktop .room {
		--h: calc(100dvh - 452px);
		padding: 20px 28px;
		gap: 8px;
		height: 100dvh;
		overflow-y: auto;
	}
	.desktop.short .room {
		--h: calc(100dvh - 396px);
	}
	.heads {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 16px;
	}
	h1 {
		font-size: 1.6rem;
		font-weight: 800;
		line-height: 1.1;
		color: var(--primary);
		white-space: nowrap;
	}
	.mobile h1 {
		display: none;
	}
	.hud {
		position: relative;
		flex: 1;
		max-width: 480px;
		border-radius: 12px;
		background: rgba(255, 255, 255, 0.05);
		border: 1px solid rgba(255, 255, 255, 0.1);
		overflow: hidden;
	}
	.mobile .hud {
		max-width: none;
	}
	.hud dl {
		margin: 0;
		display: grid;
		grid-template-columns: repeat(5, 1fr);
	}
	.hud dl > div {
		min-width: 0;
		padding: 6px 2px 8px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1px;
	}
	.short .hud dl > div {
		padding: 4px 2px 6px;
	}
	.hud dl > div + div {
		border-left: 1px solid rgba(255, 255, 255, 0.08);
	}
	.hud dt {
		font-size: 0.6rem;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--dim);
		line-height: 1.3;
	}
	.hud dd {
		margin: 0;
		font-size: 1.05rem;
		font-weight: 800;
		font-variant-numeric: tabular-nums;
		line-height: 1.15;
	}
	.hud small {
		font-size: 0.7em;
		font-weight: 500;
		color: var(--dim);
	}
	.hud .hot {
		background: rgba(254, 107, 1, 0.14);
	}
	.hud .hot dd {
		color: var(--primary);
	}
	/* The round's new manilha, as the vira turns over. */
	.hud .hot.fresh {
		animation: fresh 1.2s ease-out;
	}
	.hud .hot.fresh dd {
		animation: grow 0.6s ease-out;
	}
	@keyframes fresh {
		0%,
		50% {
			background: rgba(254, 107, 1, 0.5);
		}
	}
	@keyframes grow {
		40% {
			transform: scale(1.5);
		}
	}
	.hud .hurry dd {
		color: var(--bad);
	}
	.time {
		position: absolute;
		left: 0;
		bottom: 0;
		height: 3px;
		border-radius: 0 2px 2px 0;
		background: var(--primary);
		transition: width 0.5s linear;
	}
	.time.hurry {
		background: #ff5a4a;
	}
	/* Two lines' worth of room, always: a long note never moves the table. */
	.status {
		min-height: 2.5em;
		display: grid;
		place-items: center;
		text-align: center;
		text-wrap: balance;
		font-size: 0.95rem;
		font-weight: 700;
		line-height: 1.25;
	}
	.mobile.short .status {
		display: block;
		min-height: 0;
		font-size: 0.88rem;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.desktop .status {
		font-size: 1.1rem;
		min-height: 1.6em;
	}
	.status.you {
		color: var(--primary);
	}
	.status.bad {
		color: var(--bad);
	}
	.stage {
		/* Over my hand, so a card on its way to the table passes in front of the others. */
		position: relative;
		z-index: 1;
		flex: 1;
		display: grid;
		place-items: center;
		padding: 54px 0 20px;
		container-type: inline-size;
	}
	.short .stage {
		padding: 44px 0 18px;
	}
	.desktop .stage {
		padding: 64px 0 30px;
	}
	.table {
		--s: clamp(170px, var(--h), min(80cqw, 440px));
		position: relative;
		width: var(--s);
		height: var(--s);
		border-radius: 50%;
		background: url('/games/truco2/table.svg') center / cover;
		box-shadow:
			0 0 0 1px rgba(0, 0, 0, 0.5),
			0 calc(var(--s) * 0.05) calc(var(--s) * 0.12) rgba(0, 0, 0, 0.6),
			0 0 calc(var(--s) * 0.3) rgba(254, 107, 1, 0.12);
	}
	.desktop .table {
		--s: clamp(200px, var(--h), min(62cqw, 600px));
	}

	/* A seat: the player's cards as a fan of backs, and a tag with who they are. */
	.seat {
		position: absolute;
		transform: translate(-50%, -50%);
		display: grid;
		place-items: center;
		min-width: 44px;
		min-height: 44px;
		padding: 0;
		border: 0;
		background: none;
		color: #fff;
		font: inherit;
		z-index: 2;
	}
	.seat.out .fan {
		opacity: 0.4;
	}
	.seat.out .tag {
		color: var(--dim);
	}
	.fan {
		position: relative;
		display: grid;
		place-items: center;
		line-height: 0;
	}
	.fan > span {
		grid-area: 1 / 1;
		transform-origin: 50% 120%;
		transition: transform 0.2s ease;
	}
	.fan .none {
		width: 24px;
		height: 32px;
		border-radius: 4px;
		border: 1px dashed rgba(255, 255, 255, 0.35);
	}
	/* The tag hangs off the fan on the side away from the table: under it for the near seats and
	   over it for the far ones. At the table's sides it starts at the seat's outer edge and grows
	   inward, so a long name stays on the screen. */
	.tag {
		position: absolute;
		top: calc(100% - var(--tuck));
		left: 50%;
		transform: translateX(-50%);
		display: flex;
		align-items: center;
		gap: 5px;
		padding: 2px 6px 2px 2px;
		border-radius: 999px;
		background: rgba(12, 7, 9, 0.88);
		border: 1px solid rgba(255, 255, 255, 0.14);
		font-size: 0.74rem;
		font-weight: 700;
		line-height: 1.2;
		white-space: nowrap;
		transition:
			border-color 0.2s ease,
			box-shadow 0.2s ease;
	}
	.seat.far .tag {
		top: auto;
		bottom: calc(100% - var(--tuck));
	}
	.seat.left .tag {
		left: 0;
		transform: none;
	}
	.seat.right .tag {
		left: auto;
		right: 0;
		transform: none;
	}
	.seat .tag {
		max-width: calc(var(--reach) * 2);
	}
	.seat.far.ll .tag {
		left: auto;
		right: calc(50% - 34px);
		max-width: calc(var(--reach) + 34px);
		transform: none;
	}
	.seat.far.lr .tag {
		left: calc(50% - 34px);
		max-width: calc(var(--reach) + 34px);
		transform: none;
	}
	/* On a phone the tag of a seat at the table's side goes under its fan, without the photo:
	   centered on it where there is room, and never past the edge of the screen. */
	.mobile:not(.crowd) .seat.left .tag,
	.mobile:not(.crowd) .seat.right .tag {
		max-width: 118px;
		padding-left: 9px;
	}
	.mobile:not(.crowd) .seat.left .tag {
		left: calc(50% - min(var(--reach), 54px));
	}
	.mobile:not(.crowd) .seat.right .tag {
		right: calc(50% - min(var(--reach), 54px));
	}
	.mobile:not(.crowd) .seat.left .ring,
	.mobile:not(.crowd) .seat.right .ring {
		display: none;
	}
	/* A full table on a phone: the name and the score alone (the photo is a tap away). */
	.mobile.crowd .table {
		--s: clamp(170px, var(--h), min(70cqw, 440px));
	}
	.mobile.crowd .seat .tag {
		padding: 3px 5px 3px 9px;
		font-size: 0.7rem;
	}
	.mobile.crowd .seat .pill {
		font-size: 0.68rem;
		padding: 2px 6px;
	}
	.mobile.crowd .seat .ring {
		display: none;
	}
	/* At a full table, and on a wide screen (which has the room beside the table), the near
	   seats' tags lean outward too: clear of the cards played and of my own tag. */
	.spread .seat:not(.far).ll .tag {
		left: auto;
		right: calc(50% - 24px);
		max-width: calc(var(--reach) + 24px);
		transform: none;
	}
	.spread .seat:not(.far).lr .tag {
		left: calc(50% - 24px);
		right: auto;
		max-width: calc(var(--reach) + 24px);
		transform: none;
	}
	.tag.self {
		top: calc(100% - 13px);
		z-index: 2;
	}
	.tag.self.turn {
		border-color: var(--primary);
		box-shadow: 0 0 12px var(--glow);
	}
	.tag.self.out {
		color: var(--dim);
	}
	.desktop .tag {
		font-size: 0.9rem;
		gap: 7px;
		padding: 3px 9px 3px 3px;
	}
	.desktop .tag .pill {
		font-size: 0.8rem;
	}
	.who {
		min-width: 0;
		display: flex;
		align-items: center;
		gap: 5px;
	}
	.tag .pill {
		flex-shrink: 0;
	}
	.desktop .who {
		gap: 7px;
	}
	.nm {
		min-width: 0;
		max-width: 62px;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.mobile.crowd .nm {
		max-width: 52px;
	}
	.desktop .nm {
		max-width: 130px;
	}
	.seat.turn .tag {
		border-color: var(--primary);
		box-shadow: 0 0 12px var(--glow);
	}
	.played,
	.vira {
		position: absolute;
		line-height: 0;
	}
	.played {
		transform: translate(-50%, -50%);
		z-index: 1;
		transition: opacity 0.25s ease;
	}
	.flyer {
		display: block;
		transform: rotate(var(--turn, 0deg));
		transition: transform 0.25s ease;
	}
	.played :global(.card) {
		transition: box-shadow 0.25s ease;
	}
	/* The card taking the turn so far. The light is the card's own shadow (drawn at its full
	   size, then scaled down with it): a filter here gets cut off square on an iPhone. */
	.played.lead {
		z-index: 2;
	}
	.played.lead .flyer {
		transform: rotate(var(--turn, 0deg)) scale(1.07);
	}
	.played.lead :global(.card) {
		box-shadow:
			0 0 6px #fff,
			0 0 24px 2px rgba(255, 255, 255, 0.75);
	}
	.played.took {
		z-index: 3;
	}
	.played.took .flyer {
		transform: scale(1.2);
	}
	.played.took :global(.card) {
		box-shadow:
			0 0 8px 2px #fff,
			0 0 34px 6px rgba(255, 255, 255, 0.8);
	}
	.played.lead :global(.card.manilha),
	.played.took :global(.card.manilha) {
		box-shadow:
			0 0 0 3px #fe6b01,
			0 0 10px 4px #fff,
			0 0 34px 6px rgba(255, 255, 255, 0.8);
	}
	.played.lost {
		opacity: 0.75;
	}
	.vira {
		left: 50%;
		top: 50%;
		transform: translate(-50%, -50%);
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 3px;
		perspective: 500px;
	}
	/* The vira comes face down and turns over once the cards are out. */
	.flipper {
		position: relative;
		display: block;
		transform-style: preserve-3d;
		transition: transform 0.38s cubic-bezier(0.3, 0.1, 0.3, 1);
	}
	.flipper.down {
		transform: rotateY(180deg);
		transition: none;
	}
	.front,
	.rear {
		display: block;
		-webkit-backface-visibility: hidden;
		backface-visibility: hidden;
	}
	.rear {
		position: absolute;
		inset: 0;
		transform: rotateY(180deg);
	}
	.vira small {
		font-size: 0.62rem;
		line-height: 1;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: rgba(255, 255, 255, 0.85);
		text-shadow: 0 1px 2px rgba(0, 0, 0, 0.7);
	}
	.desktop .vira small {
		font-size: 0.75rem;
	}

	/* ---- My side: how my blefe is going, the buttons, my cards ---- */
	.me {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
	}
	.short .me {
		gap: 4px;
	}
	.slot {
		width: 100%;
		min-height: 50px;
		display: grid;
		place-items: center;
	}
	.short .slot {
		min-height: 48px;
	}
	.bets {
		width: 100%;
		display: flex;
		justify-content: center;
		gap: 8px;
	}
	.bets .btn {
		flex: 1 1 0;
		max-width: 58px;
		padding: 0;
		font-size: 1.15rem;
	}
	.btn.blocked {
		background: rgba(255, 255, 255, 0.16);
		color: rgba(255, 255, 255, 0.6);
		box-shadow: none;
		text-decoration: line-through;
	}
	.hint {
		font-size: 0.9rem;
		color: var(--soft);
	}
	.hand {
		list-style: none;
		margin: 0;
		box-sizing: border-box;
		width: 100%;
		min-height: calc(var(--ch) + 26px);
		padding: 16px 0 10px;
		display: flex;
		justify-content: center;
	}
	.hand li {
		line-height: 0;
		transform-origin: 50% 100%;
	}
	.hand button {
		position: relative;
		padding: 0;
		border: 0;
		background: none;
		line-height: 0;
		border-radius: 8px;
		transition: transform 0.15s ease;
	}
	.hand button :global(.card) {
		transition: box-shadow 0.15s ease;
	}
	/* A light behind the whole fan that is gone before the edges of its box. */
	.hand.ready {
		background: radial-gradient(closest-side, rgba(254, 107, 1, 0.38), transparent);
	}
	.hand button.picked {
		transform: translateY(-14px);
	}
	.hand button.picked :global(.card) {
		box-shadow:
			0 0 0 1.5px var(--primary),
			0 0 18px 3px rgba(254, 107, 1, 0.85);
	}
	.flag {
		position: absolute;
		top: -7px;
		left: 50%;
		transform: translateX(-50%);
		z-index: 1;
		padding: 2px 6px;
		border-radius: 999px;
		background: var(--primary);
		color: #fff;
		font-size: 9px;
		font-weight: 800;
		letter-spacing: 0.06em;
		line-height: 1.2;
		text-transform: uppercase;
		white-space: nowrap;
	}

	/* ---- The original's buttons: white (or its orange), bold, with the orange glow ---- */
	.btn {
		min-width: 48px;
		min-height: 46px;
		padding: 0 14px;
		border: 0;
		border-radius: 10px;
		background-color: #fff;
		color: #000;
		font: inherit;
		font-size: 1rem;
		font-weight: 700;
		box-shadow: 0 0 10px var(--glow);
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
	}
	.btn.primary {
		background-color: #dc8230;
		color: #fff;
	}
	.btn.ghost {
		background: transparent;
		color: #fff;
		border: 1px solid rgba(255, 255, 255, 0.35);
		box-shadow: none;
	}
	.btn:disabled {
		opacity: 0.6;
	}
	.btn.block {
		width: 100%;
	}
	.btn.play {
		min-width: min(100%, 240px);
	}

	/* ---- The wide screen's score column ---- */
	.board {
		display: none;
		width: 17rem;
		flex-shrink: 0;
		box-sizing: border-box;
		height: 100dvh;
		overflow-y: auto;
		padding: 20px 14px;
		flex-direction: column;
		gap: 10px;
		border-left: 1px solid var(--line);
		background-color: var(--panel);
	}
	@media (min-width: 1180px) {
		.board {
			display: flex;
		}
		/* The hub's chat panel takes 400px on the right: the score gives it the room. */
		:global(html.chat-panel) .board {
			display: none;
		}
	}
	@media (min-width: 1580px) {
		:global(html.chat-panel) .board {
			display: flex;
		}
	}
	.board h2 {
		padding: 0 6px;
		font-size: 1.4rem;
		font-weight: 700;
		color: var(--primary);
	}
	.board ol {
		list-style: none;
		margin: 0 0 6px;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.board li button {
		width: 100%;
		min-height: 48px;
		padding: 6px 8px 6px 6px;
		border: 1px solid transparent;
		border-radius: 12px;
		background: rgba(255, 255, 255, 0.05);
		color: #fff;
		font: inherit;
		display: flex;
		align-items: center;
		gap: 8px;
		text-align: left;
	}
	.board li.turn button {
		border-color: var(--primary);
		background: rgba(254, 107, 1, 0.12);
	}
	.board li.out button {
		opacity: 0.5;
	}
	.bname {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: 700;
	}
	/* The cards a player still gets each round, out of the five everyone starts with. */
	.lives {
		display: inline-flex;
		gap: 2px;
	}
	.lives i {
		width: 6px;
		height: 9px;
		border-radius: 1.5px;
		border: 1px solid rgba(255, 255, 255, 0.3);
		box-sizing: border-box;
	}
	.lives i.on {
		border-color: var(--primary);
		background: var(--primary);
	}
	.legend {
		padding: 0 6px;
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 0.8rem;
		color: var(--dim);
	}

	/* ---- A round's result, the end, the sheets ---- */
	.results {
		position: absolute;
		left: 50%;
		top: 50%;
		translate: -50% -50%;
		z-index: 5;
		width: max(100%, 290px);
		max-width: 92vw;
		box-sizing: border-box;
		background: rgba(12, 7, 9, 0.97);
		border: 1px solid var(--primary);
		border-radius: 16px;
		padding: 12px 14px 14px;
		box-shadow:
			0 10px 30px rgba(0, 0, 0, 0.6),
			0 0 24px rgba(254, 107, 1, 0.25);
	}
	.results h3 {
		font-size: 0.72rem;
		font-weight: 700;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: var(--primary);
	}
	.results .verdict {
		margin-top: 2px;
		font-size: 1.05rem;
		font-weight: 800;
		line-height: 1.25;
		color: var(--good);
	}
	.results .verdict.lost {
		color: var(--bad);
	}
	.results ul {
		list-style: none;
		margin: 8px 0 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 5px;
		font-size: 0.85rem;
	}
	.results li {
		display: flex;
		align-items: center;
		gap: 7px;
	}
	.results li.self .rn {
		color: var(--primary);
	}
	.rn {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: 700;
	}
	.fate {
		min-width: 7.4em;
		text-align: right;
		color: var(--good);
	}
	.results li.lost .fate {
		color: var(--bad);
	}
	.end {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.8rem;
		width: 100%;
		max-width: 420px;
		margin: 0.5rem auto 0;
	}
	.next {
		position: sticky;
		bottom: 0;
		z-index: 1;
		width: 100%;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.6rem;
		padding: 12px 0 calc(4px + var(--safe-bottom));
	}
	.next.covers {
		background: linear-gradient(180deg, transparent 0, #0f0a09 12px);
	}
	/* A short phone: everything smaller, and what to do next side by side. */
	.short .end {
		gap: 0.4rem;
		margin-top: 0;
	}
	.short .end h2 {
		font-size: 1.4rem;
	}
	.short .end .lead {
		font-size: 0.85rem;
	}
	.short .ranking {
		gap: 4px;
	}
	.short .ranking li {
		padding: 1px 10px;
	}
	.short .next {
		flex-direction: row;
	}
	.short .next > * {
		flex: 1 1 0;
		min-width: 0;
	}
	.trophy {
		position: relative;
		isolation: isolate;
		line-height: 0;
	}
	/* Its light: a filter here gets cut off square on an iPhone. */
	.trophy::before {
		content: '';
		position: absolute;
		inset: -45%;
		z-index: -1;
		background: radial-gradient(closest-side, rgba(254, 107, 1, 0.5), transparent);
	}
	.end h2 {
		font-size: 1.8rem;
		font-weight: 800;
		line-height: 1.15;
		text-align: center;
	}
	.lead {
		text-align: center;
		color: var(--soft);
	}
	.ranking {
		list-style: none;
		margin: 0;
		padding: 0;
		width: 100%;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.ranking li {
		display: flex;
		align-items: center;
		gap: 10px;
		background: rgba(255, 255, 255, 0.06);
		border: 1px solid rgba(255, 255, 255, 0.1);
		border-radius: 12px;
		padding: 8px 12px;
	}
	.ranking li.first {
		border-color: var(--primary);
		background: rgba(254, 107, 1, 0.14);
		box-shadow: 0 0 14px rgba(254, 107, 1, 0.2);
	}
	.place {
		min-width: 1.6em;
		font-weight: 800;
		font-variant-numeric: tabular-nums;
		color: var(--dim);
	}
	.ranking li.first .place {
		color: var(--primary);
	}
	.ranking li.self .rname {
		color: var(--primary);
	}
	.rname {
		flex: 1;
		min-width: 0;
		font-weight: 700;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.rnote {
		font-size: 0.85rem;
		color: var(--soft);
	}
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 30;
		background: rgba(0, 0, 0, 0.65);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.desktop .sheet {
		align-items: center;
	}
	.sheet-card {
		width: 100%;
		max-width: 520px;
		max-height: 86dvh;
		overflow: hidden;
		box-sizing: border-box;
		background: #0c0709;
		border: 1px solid var(--primary);
		border-radius: 18px 18px 0 0;
		display: flex;
		flex-direction: column;
	}
	/* The text scrolls and the buttons stay, however short the screen. */
	.sheet-body {
		min-height: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		padding: 1.25rem 1.25rem 0.9rem;
		display: flex;
		flex-direction: column;
		gap: 0.9rem;
	}
	.sheet-foot {
		flex-shrink: 0;
		padding: 0.75rem 1.25rem calc(1rem + var(--safe-bottom));
		border-top: 1px solid rgba(255, 255, 255, 0.12);
		display: flex;
		flex-direction: column;
		gap: 0.75rem;
	}
	.desktop .sheet-card {
		border-radius: 18px;
	}
	.sheet-card h2 {
		color: var(--primary);
		font-size: 1.5rem;
		font-weight: 800;
	}
	.sheet-card p,
	.how {
		color: var(--soft);
	}
	.how {
		margin: 0;
		padding-left: 20px;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	/* The strength of the cards: the ranks as small cards in a row, the manilha last. */
	.sheet-card h3 {
		font-size: 1rem;
		font-weight: 700;
		color: #fff;
	}
	.vira-name,
	.hot-name {
		display: inline-block;
		padding: 0 6px;
		border-radius: 5px;
		background: #fff;
		color: #14100e;
		font-weight: 800;
	}
	.vira-name.red {
		color: #e01b1b;
	}
	.hot-name {
		box-shadow: 0 0 0 2px var(--primary);
	}
	.order,
	.suits {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
	}
	.order {
		gap: 4px;
		padding-top: 8px;
	}
	.order li {
		position: relative;
		flex: 1 1 0;
		max-width: 44px;
		height: 44px;
		border-radius: 6px;
		background: linear-gradient(180deg, #fff 0%, #f5f0e9 100%);
		color: #14100e;
		font-size: 1.05rem;
		font-weight: 800;
		display: grid;
		place-items: center;
	}
	.order li.top {
		margin-left: 6px;
		box-shadow:
			0 0 0 2px var(--primary),
			0 0 12px var(--primary);
	}
	.order .flag {
		left: auto;
		right: -4px;
		transform: none;
	}
	.sheet-card .scale {
		margin-top: 8px;
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 0.78rem;
		color: var(--dim);
	}
	/* An arrow from the weakest to the strongest. */
	.scale i {
		position: relative;
		flex: 1;
		height: 2px;
		border-radius: 1px;
		background: linear-gradient(90deg, rgba(254, 107, 1, 0.2), var(--primary));
	}
	.scale i::after {
		content: '';
		position: absolute;
		right: 0;
		top: 50%;
		width: 7px;
		height: 7px;
		border-top: 2px solid var(--primary);
		border-right: 2px solid var(--primary);
		transform: translateY(-50%) rotate(45deg);
	}
	.suits {
		gap: 6px;
	}
	.suits li {
		flex: 1 1 0;
		min-width: 0;
		padding: 8px 2px;
		border-radius: 10px;
		background: rgba(255, 255, 255, 0.07);
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		font-size: 0.82rem;
		color: var(--soft);
	}
	.suits b {
		font-size: 1.5rem;
		line-height: 1;
		color: #fff;
	}
	.suits li.red b {
		color: #ff5a4a;
	}
	.suits li + li {
		position: relative;
	}
	.suits li + li::before {
		content: '<';
		position: absolute;
		left: -3px;
		top: 50%;
		transform: translate(-50%, -50%);
		color: var(--dim);
		font-size: 0.8rem;
		font-weight: 700;
	}
	.key {
		padding: 10px 12px;
		border-radius: 12px;
		background: rgba(255, 255, 255, 0.06);
		font-size: 0.9rem;
		line-height: 1.7;
	}

	@media (hover: hover) and (pointer: fine) {
		.hand.pickable button:hover:not(.picked) {
			transform: translateY(-8px);
		}
		.btn:hover:not(:disabled):not(.blocked) {
			box-shadow:
				0 0 5px var(--glow),
				0 0 16px var(--glow);
		}
		.menu button:hover {
			color: #fff;
			background: rgba(255, 255, 255, 0.06);
		}
		.tool:hover {
			border-color: var(--primary);
		}
		.seat:hover .tag {
			border-color: rgba(255, 255, 255, 0.4);
		}
		.board li button:hover:not(:disabled) {
			background: rgba(255, 255, 255, 0.1);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.time,
		.fan > span,
		.hand button,
		.hand button :global(.card),
		.played,
		.played :global(.card),
		.flyer,
		.flipper {
			transition: none;
		}
		.pill.won,
		.hud .hot.fresh,
		.hud .hot.fresh dd {
			animation: none;
		}
	}
</style>
