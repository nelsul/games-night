<script lang="ts">
	// A Crazy Capybaras match. Everything shown comes from the server's view for this
	// player; this file never decides a rule. It only runs the Nem Vem countdown on the
	// phone and asks the server to apply the card once the countdown ends.
	import { onDestroy, untrack } from 'svelte';
	import { fade, fly, scale } from 'svelte/transition';
	import { flip } from 'svelte/animate';
	import { backOut } from 'svelte/easing';
	import { feel, haptic, ms, saveFeel, sound } from '$lib/feel.svelte';
	import { api, ApiError, type Room, type RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Announcements from '$lib/components/Announcements.svelte';
	import { Announcer } from '$lib/announcer.svelte';
	import { dialog } from '$lib/dialog';
	import Icon from '$lib/components/Icon.svelte';
	import Title from './Title.svelte';
	import CardFace from './CardFace.svelte';
	import CardArt from './art/CardArt.svelte';
	import Back from './art/Back.svelte';
	import Crown from './art/Crown.svelte';
	import Flying from './Flying.svelte';
	import { Flights, spotOf } from './flights.svelte';
	import { capys, cardInfo, type Card, type GameEvent, type MatchView } from './types';

	let {
		room,
		match,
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
		match: MatchView;
		me: string;
		isHost: boolean;
		onroom: (r: Room) => void;
		onchat: () => void;
		onleave: () => void;
		unread?: number;
		onplayer?: (userId: string) => void;
		onmoment?: (on: boolean) => void;
	} = $props();

	const people = $derived(Object.fromEntries(room.players.map((p) => [p.id, p])) as Record<string, RoomPlayer>);
	const name = (id?: string) => (!id ? '?' : id === me ? 'você' : (people[id]?.name ?? 'Alguém'));
	const Name = (id?: string) => {
		const n = name(id);
		return n.charAt(0).toUpperCase() + n.slice(1);
	};
	const cardName = (kind?: string) => (kind ? (cardInfo[kind]?.name ?? kind) : 'uma carta');
	const cards = (n: number) => `${n} ${n === 1 ? 'carta' : 'cartas'}`;

	// The match fits the screen at any size, so nothing moves under a finger: short phones
	// (an iPhone SE in Safari leaves 547 px) get a smaller table, and the hand picks its size.
	let screenH = $state(800);
	const short = $derived(screenH < 640);
	const crowded = $derived(match.players.length > 5);
	// What the table shows. While a jaguar is still turning over it stays as it was before her
	// (seats, discard, hand), so nothing tells the end first. What I can do always comes from
	// `match`: nobody waits for the animation.
	const jaguarSeq = $derived(match.events.findLast((e) => e.type === 'eaten' || e.type === 'dive')?.seq ?? 0);
	let revealedSeq = $state(untrack(() => jaguarSeq));
	let before = untrack(() => match); // the last table shown whole
	const view = $derived(jaguarSeq > revealedSeq ? before : match);
	const reveal = () => {
		revealedSeq = jaguarSeq;
		before = match; // another jaguar right after this one starts from here
	};

	const myTurn = $derived(match.turn === me && match.phase === 'play' && !match.pending && !match.me.out);
	const pendingNow = $derived(!!match.pending);
	const canNope = $derived(match.me.can_nope);

	let error = $state('');
	$effect(() => {
		if (!error) return;
		const t = setTimeout(() => (error = ''), 4000);
		return () => clearTimeout(t);
	});
	let busy = $state(false);
	let confirmStop = $state(false);

	async function act(action: Record<string, unknown>, quiet = false) {
		if (!quiet) {
			error = '';
			busy = true;
		}
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, action));
			return true;
		} catch (err) {
			if (!quiet) {
				error = err instanceof ApiError ? err.message : 'Algo deu errado.';
				haptic('warning');
			}
			return false;
		} finally {
			if (!quiet) busy = false;
		}
	}

	async function stop() {
		confirmStop = false;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}

	function toggleSound() {
		feel.sound = !feel.sound;
		saveFeel();
		if (feel.sound) sound('select');
	}

	// ---- Clock: the server's time, whatever this phone's clock says ----
	let offset = $state(0);
	$effect(() => {
		offset = Date.parse(match.server_time) - Date.now();
	});
	let now = $state(Date.now());
	const tick = setInterval(() => (now = Date.now()), 100);
	onDestroy(() => clearInterval(tick));

	const remaining = $derived(match.pending ? Math.max(0, Date.parse(match.pending.deadline) - (now + offset)) : 0);
	const windowMs = 3000;

	// When the countdown ends, ask the server to apply the card. The player who played it
	// asks first; everyone else a moment later, in case that phone is asleep. It asks again
	// while the card is still there: with one person and bots, nobody else would.
	const due = $derived(match.pending && remaining <= 0 ? match.pending.deadline : '');
	const mineIsDue = $derived(match.pending?.player === me);
	$effect(() => {
		if (!due) return;
		const ask = () => {
			act({ type: 'resolve' }, true);
			t = setTimeout(ask, 2000);
		};
		let t = setTimeout(ask, mineIsDue ? 0 : 400 + Math.random() * 900);
		return () => clearTimeout(t);
	});

	// A Nem Vem that just changed the table (mine or anyone's) holds the button for a moment:
	// a finger already on its way was answering what was there before.
	const NOPE_HOLD = 800;
	const nopes = $derived(match.pending?.nopes ?? 0);
	let nopeHeld = $state(false);
	$effect(() => {
		if (!nopes) return;
		nopeHeld = true;
		const t = setTimeout(() => (nopeHeld = false), NOPE_HOLD);
		return () => {
			clearTimeout(t);
			nopeHeld = false;
		};
	});

	// ---- Hand: pick a card, a pair or a trio ----
	let selected = $state<number[]>([]);
	let target = $state('');
	let ask = $state('');
	$effect(() => {
		// A new hand (cards played, stolen or drawn) drops picks that are gone.
		const ids = new Set(match.me.hand.map((c) => c.id));
		if (selected.some((id) => !ids.has(id))) selected = selected.filter((id) => ids.has(id));
	});
	// Same kinds side by side, in the deck's own order: a pair shows without looking for it.
	const groups = $derived.by(() => {
		const by: Record<string, Card[]> = {};
		for (const c of view.me.hand) (by[c.kind] ??= []).push(c);
		return Object.keys(by)
			.sort((a, b) => match.kinds.indexOf(a) - match.kinds.indexOf(b))
			.map((kind) => ({ kind, cards: by[kind] }));
	});
	// The biggest cards that fit the room there is. Equal cards overlap, each leaving STEP px
	// to tap. A hand too big for the smallest cards goes past the right edge and scrolls.
	const STEP = 44;
	const GAP = 6;
	const LIFT = 14; // room above for the picked cards, which stand up
	const SIDE = 8;
	const SIZES = [100, 92, 84, 76, 70, 64, 62, 60];
	const SMALLEST = 60;
	let roomW = $state(0);
	let roomH = $state(0);
	const handFit = $derived.by(() => {
		const width = roomW - 2 * SIDE;
		const height = roomH - LIFT;
		if (width <= 0 || height <= 0) return { card: 84, width: 0 };
		const span = (g: { cards: Card[] }, w: number) => w + (g.cards.length - 1) * STEP;
		const fits = (w: number, width: number) => {
			let rows = 1;
			let x = 0;
			for (const g of groups) {
				if (x && x + GAP + span(g, w) > width) {
					rows++;
					x = 0;
				}
				x += (x ? GAP : 0) + span(g, w);
			}
			return x <= width && rows * w * 1.3 + (rows - 1) * GAP <= height;
		};
		for (const card of SIZES) if (fits(card, width)) return { card, width: 0 };
		const all = groups.reduce((sum, g) => sum + GAP + span(g, SMALLEST), 0);
		let wide = width;
		while (wide < all && !fits(SMALLEST, wide)) wide += 10;
		return { card: SMALLEST, width: wide };
	});
	// A hand that scrolls fades on each side that has more cards.
	let roomEl = $state<HTMLElement>();
	let more = $state({ left: false, right: false });
	function sides() {
		if (!roomEl) return;
		const left = roomEl.scrollLeft > 4;
		const right = roomEl.scrollLeft + roomEl.clientWidth < roomEl.scrollWidth - 4;
		if (left !== more.left || right !== more.right) more = { left, right };
	}
	$effect(() => {
		void handFit;
		void roomEl;
		untrack(sides);
	});
	const picked = $derived(match.me.hand.filter((c) => selected.includes(c.id)));
	const pickedKinds = $derived(picked.map((c) => c.kind));

	type Plan = { ok: boolean; label: string; needsTarget: boolean; needsAsk: boolean; why?: string };
	const plan = $derived.by((): Plan => {
		const k = pickedKinds;
		if (k.length === 0) return { ok: false, label: '', needsTarget: false, needsAsk: false };
		if (k.length === 1) {
			const one = k[0];
			if (one === 'cuddle') return { ok: true, label: 'Pedir cafuné', needsTarget: true, needsAsk: false };
			if (['current', 'nap', 'peek', 'swirl'].includes(one)) return { ok: true, label: `Jogar ${cardName(one)}`, needsTarget: false, needsAsk: false };
			if (one === 'nope') return { ok: false, label: '', needsTarget: false, needsAsk: false, why: 'O Nem Vem é usado quando alguém joga uma carta.' };
			if (one === 'dive') return { ok: false, label: '', needsTarget: false, needsAsk: false, why: 'O Mergulho é usado sozinho quando a onça aparece.' };
			return { ok: false, label: '', needsTarget: false, needsAsk: false, why: 'Junte um par ou uma trinca de capivaras iguais.' };
		}
		const same = k.every((x) => x === k[0]) && capys.includes(k[0]);
		if (!same || k.length > 3) return { ok: false, label: '', needsTarget: false, needsAsk: false, why: 'Pares e trincas são de capivaras iguais.' };
		return k.length === 2
			? { ok: true, label: 'Roubar uma carta', needsTarget: true, needsAsk: false }
			: { ok: true, label: 'Pedir uma carta', needsTarget: true, needsAsk: true };
	});
	const targets = $derived(match.players.filter((p) => p.id !== me && !p.out && p.cards > 0));
	/** Whom the picked cards are for: with only one person it could be, there's nothing to pick. */
	const aim = $derived(targets.length === 1 ? targets[0].id : target);
	const picking = $derived(myTurn && selected.length > 0 && plan.ok && plan.needsTarget);
	const pickQuestion = $derived(
		picked.length === 1 ? 'Pedir cafuné para quem?' : plan.needsAsk ? 'Pedir para quem?' : 'Roubar de quem?'
	);
	function pickTarget(id: string) {
		if (!targets.some((t) => t.id === id)) return;
		sound('tap');
		target = id;
	}
	const askable = $derived(match.kinds.filter((k) => k !== 'jaguar'));
	function unpick() {
		selected = [];
		target = '';
		ask = '';
	}
	const ready = $derived(plan.ok && (!plan.needsTarget || targets.some((t) => t.id === aim)) && (!plan.needsAsk || !!ask));

	// ---- Hold a card to read it ----
	// A long press on any card (the hand, the discard, a card just played, someone's hand
	// when you are out) opens it big, with its text. It works on anyone's turn. With a
	// mouse, a right click on a card in a hand does the same.
	let reading = $state<string | null>(null);
	let held = false;
	function holdToRead(node: HTMLElement, kind: string) {
		let timer: ReturnType<typeof setTimeout> | undefined;
		let x = 0;
		let y = 0;
		const start = (e: PointerEvent) => {
			if (e.button !== 0) return; // a right click reads it through the context menu
			x = e.clientX;
			y = e.clientY;
			held = false;
			clearTimeout(timer);
			timer = setTimeout(() => {
				held = true;
				haptic('select');
				reading = kind;
			}, 420);
		};
		const move = (e: PointerEvent) => {
			if (Math.hypot(e.clientX - x, e.clientY - y) > 10) clearTimeout(timer);
		};
		const stop = () => clearTimeout(timer);
		// No browser menu on a card: a right click (or a long press, where the system sends
		// one) opens the card instead.
		const menu = (e: Event) => {
			e.preventDefault();
			clearTimeout(timer);
			reading = kind;
		};
		node.addEventListener('pointerdown', start);
		node.addEventListener('pointermove', move);
		for (const t of ['pointerup', 'pointercancel', 'pointerleave']) node.addEventListener(t, stop);
		node.addEventListener('contextmenu', menu);
		return {
			update(k: string) {
				kind = k;
			},
			destroy() {
				clearTimeout(timer);
				node.removeEventListener('pointerdown', start);
				node.removeEventListener('pointermove', move);
				for (const t of ['pointerup', 'pointercancel', 'pointerleave']) node.removeEventListener(t, stop);
				node.removeEventListener('contextmenu', menu);
			}
		};
	}
	/** True once, right after a long press: the tap that ends it must not also pick the card. */
	function wasHeld() {
		const h = held;
		held = false;
		return h;
	}

	const giving = $derived(match.phase === 'favor' && match.favor?.from === me);
	const canTouch = $derived(myTurn || giving);
	// Picks belong to one moment: they don't survive into the next.
	$effect(() => {
		void giving;
		if (!canTouch || giving) untrack(unpick);
	});

	function tapCard(c: Card) {
		if (wasHeld()) return;
		if (!canTouch) {
			// A Nem Vem may be on its way: a tap that missed the button must not cover it.
			if (!(pendingNow && canNope)) reading = c.kind;
			return;
		}
		toggle(c);
	}

	function toggle(c: Card) {
		sound('tap');
		if (giving) {
			selected = selected.includes(c.id) ? [] : [c.id];
			return;
		}
		selected = selected.includes(c.id) ? selected.filter((x) => x !== c.id) : [...selected, c.id];
		if (selected.length === 0) {
			target = '';
			ask = '';
		}
	}

	async function playSelected() {
		const ok = await act({ type: 'play', cards: selected, target: plan.needsTarget ? aim : undefined, ask: plan.needsAsk ? ask : undefined });
		if (ok) {
			haptic('select');
			unpick();
		}
	}

	async function draw() {
		if (tapHeld || sheetUp) return;
		tapHeld = true; // until it answers, and then a moment more: with two turns, the button stays
		clearTimeout(tapTimer);
		sound('reveal');
		await act({ type: 'draw' });
		holdTaps();
	}

	async function nope() {
		if (!match.pending || nopeHeld) return;
		haptic('warning');
		sound('rollback');
		// Says which state of the table it answers: if someone was faster, the server
		// refuses it and the card stays in the hand.
		await act({ type: 'nope', deadline: match.pending.deadline });
	}

	// ---- Hiding the jaguar back ----
	const hiding = $derived(match.phase === 'defuse' && match.turn === me);
	// Esc (or Android's back button) tucks the sheet away to look at the table; the dock
	// brings it back, since the turn can't go on until the jaguar is hidden.
	let hideAway = $state(false);
	$effect(() => {
		if (!hiding) hideAway = false;
	});
	let hideAt = $state(0);
	/** Cards from the top that are still mine to draw: with turns left, the jaguar hidden
	 * there would come right back to me. */
	const mineNext = $derived(match.turns_left - 1);
	$effect(() => {
		if (hiding) hideAt = untrack(() => (mineNext > 0 ? Math.floor(match.deck / 2) : 0));
	});
	const hideLabel = (i: number) =>
		(i === 0 ? 'No topo: a próxima carta' : i === match.deck ? 'No fundo do monte' : `${i + 1}ª carta de cima`) +
		(i < mineNext ? ', e quem compra é você' : '');
	async function hide() {
		if (await act({ type: 'hide', index: hideAt })) sound('select');
	}

	async function giveSelected() {
		if (await act({ type: 'give', cards: selected })) unpick();
	}

	// ---- What just happened ----
	function story(e: GameEvent): string {
		const p = Name(e.player);
		const t = name(e.target);
		switch (e.type) {
			case 'start':
				return `${p} começa.`;
			case 'play': {
				const k = e.kinds ?? [];
				if (k.length === 2) return `${p} jogou um par de ${cardName(k[0])} em ${t}.`;
				if (k.length === 3) return `${p} jogou uma trinca e pediu ${cardName(e.card?.kind)} para ${t}.`;
				if (k[0] === 'cuddle') return `${p} pediu um cafuné para ${t}.`;
				return `${p} jogou ${cardName(k[0])}.`;
			}
			case 'nope':
				return e.ok ? `${p}: Nem Vem!` : `${p}: Nem Vem no Nem Vem!`;
			case 'canceled':
				return e.player === me ? 'Sua carta foi cancelada.' : `A carta de ${name(e.player)} foi cancelada.`;
			case 'nap':
				return `${p} tirou uma soneca e não comprou.`;
			case 'current':
				return `A correnteza levou a vez para ${t}: 2 jogadas seguidas.`;
			case 'peek':
				return `${p} espiou o monte de binóculo.`;
			case 'swirl':
				return `${p} embaralhou o monte.`;
			case 'cuddle':
				return `${Name(e.target)} escolhe uma carta para dar a ${name(e.player)}.`;
			case 'favor':
				return `${Name(e.player)} não tinha cartas para dar.`;
			case 'steal':
				return e.ok ? `${p} roubou ${e.card ? cardName(e.card.kind) : 'uma carta'} de ${t}.` : `${Name(e.target)} não tinha cartas.`;
			case 'ask':
				return e.ok ? `${Name(e.target)} entregou ${cardName(e.card?.kind)} para ${name(e.player)}.` : `${Name(e.target)} não tinha ${cardName(e.card?.kind)}.`;
			case 'give':
				return `${p} deu ${e.card ? cardName(e.card.kind) : 'uma carta'} para ${t}.`;
			case 'draw':
				return e.player === me && e.card ? `Você comprou ${cardName(e.card.kind)}.` : `${p} comprou uma carta.`;
			case 'dive':
				return `${p} achou uma onça e mergulhou!`;
			case 'hide':
				return `${p} escondeu a onça de volta no monte.`;
			case 'eaten':
				return e.player === me ? 'A onça te pegou!' : `A onça pegou ${name(e.player)}!`;
			case 'win':
				return `${p} venceu!`;
		}
		return '';
	}

	const recent = $derived(view.events.slice(-3).reverse());

	// Only the jaguar stops the table: a full-screen announcement (shared with every game),
	// and a short one, when she eats someone or I escape her. Everything else is a band over
	// the table that takes no taps. A Nem Vem window and my own turn are never covered.
	const announcer = new Announcer();
	const tones = { jaguar: '#e8902a', dive: '#2a9fd6', turn: '#ff9f1c', cuddle: '#d94f8a' };

	let band = $state<{ title: string; text?: string; tone: string } | null>(null);
	let bandTimer: ReturnType<typeof setTimeout> | undefined;
	function showBand(b: NonNullable<typeof band>, hold = 1500) {
		clearTimeout(bandTimer);
		band = b;
		bandTimer = setTimeout(() => (band = null), hold);
	}

	// ---- Cards in the air ----
	const flights = new Flights();
	let deckEl = $state<HTMLElement>();
	let stageEl = $state<HTMLElement>();
	let handEl = $state<HTMLElement>();
	let seatsEl = $state<HTMLElement>();
	const seatSpot = (id?: string) => spotOf(seatsEl?.querySelector(`[data-seat="${id}"]`), 30);

	/** The jaguar comes out of the deck, turns over, and goes back in or stays to be announced. */
	function flyJaguar(back: boolean) {
		const from = spotOf(deckEl);
		const via = spotOf(stageEl, 116);
		if (!flights.on || !from || !via) return false;
		flights.add({ kind: 'jaguar', from, via, to: back ? from : via, flip: true, rest: 0.3, duration: back ? 1200 : 1100 });
		return true;
	}

	/** A card changes places: into my hand, out of it, or between two other seats. */
	function flyCard(e: GameEvent, from: string | undefined, to: string | undefined) {
		if (!flights.on) return;
		const mine = to === me && e.card?.id !== undefined ? handEl?.querySelector(`[data-card="${e.card.id}"]`) : null;
		mine?.scrollIntoView({ block: 'nearest', inline: 'nearest' });
		const b = to === me ? (spotOf(mine) ?? spotOf(handEl, 60)) : seatSpot(to);
		if (!b) return;
		const deck = spotOf(deckEl);
		if (!from) {
			if (!deck) return;
			const via = spotOf(stageEl, short ? 96 : 120);
			if (to === me && e.card && via) flights.add({ kind: e.card.kind, card: e.card.id, from: deck, via, to: b, flip: true, rest: 0.34, duration: 1000 });
			else if (to !== me && flights.extras) flights.add({ from: deck, via: { ...b, x: (deck.x + b.x) / 2, y: (deck.y + b.y) / 2, w: 44 }, to: b, flip: false, rest: 0, duration: 380 });
			return;
		}
		const a = from === me ? spotOf(handEl, 60) : seatSpot(from);
		if (!a) return;
		const via = { x: (a.x + b.x) / 2, y: (a.y + b.y) / 2 + (to === me || from === me ? 0 : 34), w: 72 };
		flights.add({ kind: e.card?.kind, card: mine ? e.card?.id : undefined, from: a, via, to: b, flip: false, rest: 0.2, duration: 700 });
	}

	// ---- The jaguar's scene: turn over, announce, and only then go on ----
	// 'dive' holds the "Esconda a onça" sheet; 'end' holds the ranking, so the last capybara
	// eaten and the crown are both seen. The state behind has already moved on.
	let scene = $state<'dive' | 'end' | null>(null);
	let sceneUp = false;
	let sceneTimer: ReturnType<typeof setTimeout> | undefined;
	let settled = $state(untrack(() => match.phase === 'over'));
	const ended = $derived(match.phase === 'over' && settled);

	function endScene() {
		if (scene === 'end') {
			settled = true;
			onmoment?.(false);
			sound(match.winner === me ? 'win' : 'lose');
			haptic(match.winner === me ? 'success' : 'warning');
		}
		scene = null;
		sceneUp = false;
	}
	$effect(() => {
		if (!announcer.current && sceneUp) untrack(endScene);
	});
	let revealTimer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => {
		clearTimeout(revealTimer);
		clearTimeout(bandTimer);
		clearTimeout(sceneTimer);
		onmoment?.(false);
	});

	function jaguarScene(e: GameEvent) {
		const mine = e.player === me;
		const over = match.phase === 'over';
		const eaten = e.type === 'eaten';
		if (over) {
			scene = 'end';
			onmoment?.(true);
		} else if (mine && !eaten) scene = 'dive';
		sound('reveal');
		announcer.clear();
		const flew = flyJaguar(!eaten && !mine);
		// Face up at about 400 ms. My own hand, and the last table of the match, only go once
		// the announcement is over them.
		clearTimeout(revealTimer);
		if (flew) revealTimer = setTimeout(reveal, eaten && (mine || over) ? 950 : 420);
		else reveal();
		clearTimeout(sceneTimer);
		sceneTimer = setTimeout(
			() => {
				if (eaten && !over) sound('lose');
				if (!eaten) sound('push');
				haptic(eaten ? 'warning' : 'success');
				if (!eaten && !mine) {
					if (!match.pending && !myTurn) showBand({ title: `${Name(e.player)} mergulhou!`, text: 'Escapou de uma onça.', tone: tones.dive });
					return;
				}
				// Whoever can act now sees the table: the news comes in the band instead.
				if (!scene && !mine && !match.me.out) {
					if (match.pending) return;
					flights.clear();
					if (myTurn) return showBand({ title: `A onça pegou ${name(e.player)}!`, text: 'Sua vez.', tone: tones.jaguar }, 2200);
				}
				sceneUp = !!scene;
				announcer.push(
					eaten
						? {
								kicker: 'Onça!',
								title: mine ? 'A onça te pegou!' : `A onça pegou ${name(e.player)}!`,
								text: over ? (match.winner === me ? 'Só sobrou você na lagoa.' : `${Name(match.winner)} é a última capivara de pé.`) : mine ? 'Agora é torcer pelos outros.' : 'Uma capivara a menos na lagoa.',
								art: 'jaguar',
								tone: tones.jaguar,
								hold: over ? 1900 : mine ? 2500 : 1800
							}
						: { kicker: 'Onça!', title: 'Você mergulhou a tempo!', text: 'Agora esconda a onça no monte.', art: 'dive', tone: tones.dive, hold: 1500 }
				);
			},
			!flew ? 0 : eaten || mine ? 800 : 1150
		);
	}

	let lastSeq = -1;
	let lastTurnKey = '';
	$effect(() => {
		const evs = match.events;
		const top = evs.at(-1)?.seq ?? 0;
		const key = `${match.turn}:${match.turns_left}`;
		const over = match.phase === 'over';
		untrack(() => {
			news(evs, top, key, over);
			if (jaguarSeq <= revealedSeq) before = match;
		});
	});

	function news(evs: GameEvent[], top: number, key: string, over: boolean) {
		if (lastSeq < 0 || top < lastSeq) {
			lastSeq = top; // first render, or another match: nothing just happened
			lastTurnKey = key;
			settled = over;
			reveal();
			return;
		}
		const fresh = evs.filter((x) => x.seq > lastSeq);
		lastSeq = top;
		// Back from the background with a pile of news: the table already shows how it ended up.
		const stale = fresh.length > 4;
		if (stale) reveal();
		let jaguar = false;
		for (const e of fresh) {
			if (e.type === 'peek' && e.player === me && match.me.peek.length) {
				showPeek = true;
				sound('reveal');
			}
			if (stale) continue;
			switch (e.type) {
				case 'eaten':
				case 'dive':
					jaguar = true;
					jaguarScene(e);
					break;
				case 'nope':
					sound('vote');
					haptic('tap');
					break;
				case 'steal':
				case 'ask':
					if (!e.ok) break;
					sound('select');
					if (e.target === me) haptic('warning');
					flyCard(e, e.target, e.player);
					break;
				case 'give':
					sound('select');
					flyCard(e, e.player, e.target);
					break;
				case 'draw':
					if (e.player !== me) sound('tap');
					flyCard(e, undefined, e.player);
					break;
				case 'cuddle':
					if (e.target !== me) break;
					sound('turn');
					haptic('warning');
					break;
				case 'play':
					sound('push');
					break;
			}
		}
		if (over && !settled && !scene) {
			scene = 'end';
			endScene(); // no jaguar to show: straight to the ranking
		}
		if (key !== lastTurnKey && match.turn === me && match.phase === 'play' && !match.me.out) {
			sound('turn');
			haptic('select');
			if (!jaguar) showBand({ title: match.turns_left > 1 ? `Sua vez: ${match.turns_left} jogadas` : 'Sua vez', text: match.turns_left > 1 ? 'A correnteza te trouxe.' : undefined, tone: tones.turn });
		}
		lastTurnKey = key;
	}

	// Something to do: whatever is over the table goes away. A card on its way to the hand
	// lands at once when another one is played.
	$effect(() => {
		if (!pendingNow) return;
		untrack(() => {
			// The jaguar that got me is turning over: that is seen to its end.
			if (match.me.out && jaguarSeq > revealedSeq) return;
			reveal();
			flights.clear();
			clearTimeout(bandTimer);
			band = null;
			if (match.me.out) return;
			announcer.clear();
			reading = null;
			showPeek = false;
		});
	});
	$effect(() => {
		if (myTurn && !scene) announcer.clear();
	});

	// Binóculo: the top cards open by themselves once, and again from the table.
	let showPeek = $state(false);

	// A quick second tap must not land on what the first one uncovered: "Comprar carta" waits
	// where the sheets have their buttons and where the X that drops a play is, and
	// "Esconder aqui" where the button that opens its sheet is. Whatever takes a card or a
	// turn holds for a moment when it shows up.
	const TAP_HOLD = 600;
	let tapHeld = $state(false);
	let tapTimer: ReturnType<typeof setTimeout> | undefined;
	function holdTaps() {
		tapHeld = true;
		clearTimeout(tapTimer);
		tapTimer = setTimeout(() => (tapHeld = false), TAP_HOLD);
	}
	onDestroy(() => clearTimeout(tapTimer));
	const hideSheet = $derived(hiding && !hideAway && scene !== 'dive');
	const sheetUp = $derived(confirmStop || !!reading || (showPeek && match.me.peek.length > 0));
	/** What a tap at the bottom of the screen would do now. */
	const surface = $derived(sheetUp ? 'sheet' : hideSheet ? 'hide' : myTurn && !selected.length ? 'draw' : 'table');
	let lastSurface = untrack(() => surface);
	$effect(() => {
		if (surface !== lastSurface && (surface === 'draw' || surface === 'hide' || lastSurface === 'sheet')) untrack(holdTaps);
		lastSurface = surface;
	});

	// The card on the table has little room: first names and the cards' short names.
	const first = (n: string) => n.split(' ')[0];
	const shortCard = (kind?: string) => (kind && cardInfo[kind]?.short) || cardName(kind);
	const pendingWho = $derived(match.pending ? first(Name(match.pending.player)) : '');
	const pendingText = $derived.by(() => {
		const pd = match.pending;
		if (!pd) return '';
		if (pd.effect === 'pair') return `quer roubar uma carta de ${first(name(pd.target))}`;
		if (pd.effect === 'trio') return `quer ${shortCard(pd.ask)} de ${first(name(pd.target))}`;
		if (pd.effect === 'cuddle') return `pediu um cafuné para ${first(name(pd.target))}`;
		return `jogou ${shortCard(pd.kinds[0])}`;
	});

	/** What the table waits for when it isn't me, where my button would be. */
	const waiting = $derived.by(() => {
		if (view.phase === 'over') return '';
		if (view.pending) return view.pending.player === me ? 'Esperando a mesa responder…' : `${Name(view.pending.player)} jogou…`;
		if (view.favor) return `${Name(view.favor.from)} escolhe uma carta para ${name(view.favor.to)}…`;
		if (view.phase === 'defuse') return view.turn === me ? '' : `${Name(view.turn)} está escondendo a onça…`;
		return view.turn === me ? '' : `Vez de ${name(view.turn)}${view.turns_left > 1 ? `: ${view.turns_left} jogadas` : ''}`;
	});

	/** Every open hand, for whoever is out: the one playing first, then in turn order. */
	const openHands = $derived.by(() => {
		const i = Math.max(0, view.players.findIndex((p) => p.id === view.turn));
		return [...view.players.slice(i), ...view.players.slice(0, i)].filter((p) => view.hands?.[p.id]);
	});

	const ranking = $derived(match.winner ? [match.winner, ...[...match.out].reverse()] : [...match.out].reverse());

	// Esc closes the sheet on top. With focus inside a sheet its dialog action already did;
	// this covers focus left on the page behind (Android's back button sends an Esc too).
	function onkeydown(e: KeyboardEvent) {
		if (e.key !== 'Escape') return;
		if (confirmStop) confirmStop = false;
		else if (reading) reading = null;
		else if (showPeek) showPeek = false;
		else if (hiding && !hideAway) hideAway = true;
		else return;
		e.preventDefault();
	}
</script>

<svelte:window {onkeydown} bind:innerHeight={screenH} />

{#snippet stopLink()}
	{#if isHost && !short}
		<button class="link" onclick={() => (confirmStop = true)}>Encerrar partida</button>
	{/if}
{/snippet}

<div class="cc" class:short>
	<header class="bar">
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		<Title size={short && isHost && !ended ? 19 : 22} />
		<span class="bar-actions">
			{#if isHost && short && !ended}
				<button class="pill" onclick={() => (confirmStop = true)} aria-label="Encerrar partida"><Icon name="close" size={18} /></button>
			{/if}
			<button class="pill" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'} aria-pressed={feel.sound}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
			<button class="pill chat" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
				<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
			</button>
		</span>
	</header>

	{#if ended}
		<section class="over" in:fly={{ y: 20, duration: ms(400) }}>
			<span class="crown" in:scale={{ start: 0.3, duration: ms(500), easing: backOut }}><Crown size={short ? 48 : 68} /></span>
			<h1>{match.winner === me ? 'Você é a última capivara de pé!' : `${Name(match.winner)} venceu!`}</h1>
			<ol class="ranking" class:two={ranking.length > 4}>
				{#each ranking as id, i (id)}
					<li class:me={id === me} in:fly={{ x: -16, duration: ms(260), delay: ms(200 + i * 90) }}>
						<span class="place">{i + 1}º</span>
						<Avatar user={people[id]} size={28} radius={14} />
						<span class="rname">{Name(id)}</span>
						{#if i > 0 && ranking.length <= 4}<span class="muted small">virou janta</span>{/if}
					</li>
				{/each}
			</ol>
			{#if isHost}
				<button class="btn primary block" onclick={stop}>Jogar de novo</button>
			{:else}
				<p class="muted center">Esperando o host começar outra partida.</p>
			{/if}
			<button class="btn ghost block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
		</section>
	{:else}
		<!-- Everyone fits in one row, so the seats are also where a target is picked. -->
		<ul class="seats" class:crowded aria-label="Capivaras na mesa" bind:this={seatsEl}>
			{#each view.players as p (p.id)}
				{@const pickable = picking && targets.some((t) => t.id === p.id)}
				<li class:turn={p.id === view.turn && view.phase !== 'over'} class:out={p.out} class:pickable class:dim={picking && !pickable} class:target={picking && aim === p.id}>
					<button
						onclick={() => (pickable ? pickTarget(p.id) : picking ? undefined : onplayer?.(p.id))}
						aria-pressed={pickable ? aim === p.id : undefined}
						aria-label="{name(p.id)}: {p.out ? 'fora' : cards(p.cards)}{p.turns > 1 ? `, ${p.turns} jogadas` : ''}"
					>
						<span class="face" data-seat={p.id}>
							<Avatar user={people[p.id]} size={crowded || short ? 34 : 44} radius={22} online={people[p.id]?.online} />
							{#if p.out}<span class="eaten" aria-hidden="true"><CardArt kind="jaguar" size={26} /></span>{/if}
							{#if p.turns > 1}<span class="turns" aria-hidden="true">{p.turns}x</span>{/if}
						</span>
						<span class="who">{p.id === me ? 'Você' : (people[p.id]?.name ?? '?').split(' ')[0]}</span>
						<span class="count">
							{#if p.out}fora{:else if crowded}<span class="mini" aria-hidden="true"></span>{p.cards}{:else}{cards(p.cards)}{/if}
						</span>
					</button>
				</li>
			{/each}
		</ul>

		<section class="table" class:mine={myTurn} aria-label="Mesa">
			<div class="stage" bind:this={stageEl}>
				<button class="deck" class:ready={myTurn} disabled={!myTurn || busy || tapHeld} onclick={draw} aria-label="Comprar carta do monte ({cards(match.deck)})">
					<span class="stack" bind:this={deckEl}><Back width={short ? 60 : 78} /></span>
					<span class="deck-count">{match.deck}</span>
				</button>
				<ol class="story" class:hush={flights.items.some((f) => f.flip)} aria-live="polite">
					{#each recent as e, i (e.seq)}
						<li class:latest={i === 0} in:fly={{ y: -10, duration: ms(220) }}>{story(e)}</li>
					{/each}
				</ol>
				<div class="discard" aria-label="Descarte">
					{#if view.discard.length}
						{#key view.discard_len}
							{@const top = view.discard[view.discard.length - 1].kind}
							<button class="peek-card" in:fly={{ y: -30, duration: ms(260) }} onclick={() => !wasHeld() && (reading = top)} aria-label="Descarte: {cardName(top)}. Ler a carta">
								<CardFace kind={top} width={short ? 60 : 72} />
							</button>
						{/key}
					{:else}
						<span class="empty">descarte</span>
					{/if}
				</div>

				{#if match.pending}
					{@const pd = match.pending}
					<div class="over-stage pending" class:noped={pd.nopes % 2 === 1} class:onme={pd.target === me} in:scale={{ start: 0.9, duration: ms(180) }}>
						<div class="pcards">
							{#each pd.kinds as k, i (i)}
								<button class="peek-card" style="transform: rotate({(i - (pd.kinds.length - 1) / 2) * 8}deg)" use:holdToRead={k} onclick={() => !wasHeld() && !match.me.can_nope && (reading = k)} aria-label="{cardName(k)}. Segure para ler a carta">
									<CardFace kind={k} width={short ? 54 : 66} />
								</button>
							{/each}
						</div>
						<div class="ptext">
							<strong>{pendingWho} {pendingText}</strong>
							{#if pd.nopes > 0}<span class="nopes">{pd.nopes % 2 === 0 ? 'Valendo de novo' : short ? 'Cancelada' : 'Cancelada por Nem Vem'}</span>{/if}
							<span class="timer"><span class="fill" style="transform: scaleX({remaining / windowMs})"></span></span>
						</div>
						{#if match.me.can_nope && remaining > 0}
							<button class="nemvem" onclick={nope} disabled={busy || nopeHeld}>{pd.nopes % 2 === 1 ? 'FAZER VALER' : 'NEM VEM!'}</button>
						{/if}
					</div>
				{:else if giving}
					<div class="over-stage giveaway" in:scale={{ start: 0.9, duration: ms(180) }}>
						<span class="hug"><CardArt kind="cuddle" size={short ? 56 : 72} /></span>
						<div class="ptext">
							<strong>{Name(match.favor?.to)} te pediu um cafuné!</strong>
							<span>Escolha na sua mão a carta que você vai dar.</span>
						</div>
					</div>
				{:else if picking && plan.needsAsk}
					<div class="over-stage asking" in:fade={{ duration: ms(140) }}>
						<strong>Qual carta você quer?</strong>
						<div class="ask-row" role="radiogroup" aria-label="Qual carta pedir">
							{#each askable as k (k)}
								<button role="radio" aria-checked={ask === k} class:on={ask === k} onclick={() => (sound('tap'), (ask = k))} aria-label={cardName(k)}>
									<CardFace kind={k} width={short ? 50 : 66} />
								</button>
							{/each}
						</div>
					</div>
				{/if}

				{#if band}
					{#key band}
						<div class="band" role="status" style="--tone: {band.tone}" in:fly={{ y: 14, duration: ms(220) }} out:fade={{ duration: ms(180) }}>
							<strong>{band.title}</strong>
							{#if band.text}<span>{band.text}</span>{/if}
						</div>
					{/key}
				{/if}
			</div>
			<div class="strip">
				<span class="jaguars"><CardArt kind="jaguar" size={20} />{view.jaguars} {view.jaguars === 1 ? 'onça' : 'onças'} em {cards(view.deck)}</span>
				{#if match.me.peek.length}
					<button class="again" onclick={() => (showPeek = true)}><Icon name="eye" size={16} />Ver o topo</button>
				{:else}
					<span class="odds">{view.deck ? Math.round((view.jaguars / view.deck) * 100) : 0}% na próxima</span>
				{/if}
			</div>
		</section>

		{#if view.me.out}
			<div class="hand-head">
				<strong>Todas as mãos</strong>
				<span class="muted small">{waiting}</span>
			</div>
			<section class="open-hands" aria-label="Cartas de quem ainda joga. A onça te pegou: bico calado!">
				{#each openHands as p (p.id)}
					<div class="open-hand" animate:flip={{ duration: ms(300) }}>
						<span class="oh-who" class:now={p.id === view.turn}><Avatar user={people[p.id]} size={20} radius={10} />{Name(p.id)}</span>
						<ul class="oh-cards">
							{#each view.hands?.[p.id] ?? [] as c (c.id)}
								<li>
									<button class="peek-card" use:holdToRead={c.kind} onclick={() => !wasHeld() && (reading = c.kind)} aria-label={cardName(c.kind)}>
										<CardFace kind={c.kind} width={56} />
									</button>
								</li>
							{/each}
						</ul>
					</div>
				{/each}
			</section>
			{@render stopLink()}
		{:else}
			<section class="hand-area" aria-label="Sua mão">
				<div class="hand-head">
					<strong>Sua mão</strong>
					<span class="muted small">
						{#if giving}Uma carta para {name(match.favor?.to)}
						{:else if picking && !aim}<span class="toque">Toque em alguém lá em cima</span><span class="clique">Clique em alguém lá em cima</span>
						{:else if myTurn}<span class="toque">Toque para escolher, segure para ler</span><span class="clique">Clique para escolher, botão direito para ler</span>
						{:else}<span class="toque">Segure uma carta para ler</span><span class="clique">Clique numa carta para ler</span>
						{/if}
					</span>
				</div>
				<div class="hand-room" class:wide={handFit.width > 0} class:more-left={more.left} class:more-right={more.right} bind:this={roomEl} onscroll={sides} bind:clientWidth={roomW} bind:clientHeight={roomH} style="padding: {LIFT}px {SIDE}px 0; margin: 0 -{SIDE}px">
					<ul class="hand" class:giving bind:this={handEl} style="--w: {handFit.card}px; --step: {STEP}px; --gap: {GAP}px; {handFit.width ? `width: ${handFit.width}px` : ''}">
						{#each groups as g (g.kind)}
							<li>
								{#each g.cards as c (c.id)}
									<button
										data-card={c.id}
										class:picked={selected.includes(c.id)}
										class:idle={!canTouch}
										class:coming={flights.carrying(c.id)}
										in:fade={{ duration: ms(200) }}
										use:holdToRead={c.kind}
										onclick={() => tapCard(c)}
										aria-pressed={selected.includes(c.id)}
										aria-label={cardInfo[c.kind]?.name}
									>
										<CardFace kind={c.kind} width={handFit.card} />
									</button>
								{/each}
							</li>
						{/each}
					</ul>
				</div>
			</section>

			<!-- Always the same height, so the hand never moves. -->
			<div class="dock">
				{#if giving}
					<button class="btn primary block" disabled={!picked.length || busy || tapHeld} onclick={giveSelected}>
						{picked.length ? `Dar ${cardName(picked[0].kind)} a ${name(match.favor?.to)}` : 'Escolha uma carta para dar'}
					</button>
				{:else if myTurn && selected.length}
					<button class="btn ghost cancel" onclick={unpick} aria-label="Cancelar a jogada"><Icon name="close" size={20} /></button>
					{#if plan.why}
						<p class="why">{plan.why}</p>
					{:else}
						<button class="btn primary block" disabled={!ready || busy || tapHeld} onclick={playSelected}>
							{#if plan.needsTarget && aim}
								{plan.needsAsk ? (ask ? `Pedir ${cardName(ask)} a ${name(aim)}` : 'Escolha a carta') : picked.length === 1 ? `Pedir cafuné a ${name(aim)}` : `Roubar de ${name(aim)}`}
							{:else if plan.needsTarget}
								{pickQuestion}
							{:else}
								{plan.label}
							{/if}
						</button>
					{/if}
				{:else if myTurn}
					<button class="btn draw block" disabled={busy || tapHeld} onclick={draw}>
						Comprar carta{#if match.turns_left > 1}<span class="small">(faltam {match.turns_left} jogadas)</span>{/if}
					</button>
				{:else if hiding && hideAway}
					<button class="btn primary block" onclick={() => (hideAway = false)}>Esconder a onça</button>
				{:else}
					<p class="waiting">{waiting}</p>
				{/if}
			</div>
			{@render stopLink()}
		{/if}
	{/if}
</div>

<Flying {flights} />
{#if error}<p class="error" role="alert">{error}</p>{/if}

{#if hideSheet}
	<div class="sheet" role="presentation" transition:fade={{ duration: ms(150) }}>
		<div
			class="sheet-card"
			role="dialog"
			aria-modal="true"
			aria-labelledby="hide-title"
			use:dialog={() => (hideAway = true)}
			in:fly={{ y: 60, duration: ms(260) }}
		>
			<CardArt kind="jaguar" size={72} />
			<h2 id="hide-title">Esconda a onça</h2>
			<p class="muted">
				Ninguém vê onde.
				{#if mineNext > 0}<strong class="warn">Você ainda joga {mineNext === 1 ? 'mais uma vez' : `mais ${mineNext} vezes`}: no topo, quem compra é você.</strong>
				{:else}Bem no topo, a próxima capivara compra ela.{/if}
			</p>
			<label class="slider">
				<span>{hideLabel(hideAt)}</span>
				<input type="range" min="0" max={match.deck} bind:value={hideAt} />
			</label>
			<div class="quick">
				<button onclick={() => (hideAt = 0)}>Topo</button>
				<button onclick={() => (hideAt = Math.floor(match.deck / 2))}>Meio</button>
				<button onclick={() => (hideAt = match.deck)}>Fundo</button>
				<button onclick={() => (hideAt = Math.min(match.deck, mineNext + Math.floor(Math.random() * (match.deck + 1 - mineNext))))}>Sorteio</button>
			</div>
			<button class="btn primary block" disabled={busy || tapHeld} onclick={hide}>Esconder aqui</button>
		</div>
	</div>
{/if}

{#if showPeek && match.me.peek.length}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && (showPeek = false)} transition:fade={{ duration: ms(150) }}>
		<div class="sheet-card" role="dialog" aria-modal="true" aria-labelledby="peek-title" use:dialog={() => (showPeek = false)}>
			<h2 id="peek-title">Topo do monte</h2>
			<p class="muted">Só você está vendo. A primeira é a próxima a sair.</p>
			<div class="peek">
				{#each match.me.peek as c, i (c.id)}
					<span class="pk" in:fly={{ y: 30, duration: ms(260), delay: ms(i * 140) }}>
						<span class="pos">{i + 1}ª</span><CardFace kind={c.kind} width={88} />
					</span>
				{/each}
			</div>
			<button class="btn primary block" onclick={() => (showPeek = false)}>Entendi</button>
		</div>
	</div>
{/if}

{#if reading}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && (reading = null)} transition:fade={{ duration: ms(150) }}>
		<div
			class="sheet-card reading"
			role="dialog"
			aria-modal="true"
			aria-label={cardName(reading)}
			use:dialog={() => (reading = null)}
			in:fly={{ y: 40, duration: ms(220) }}
		>
			<CardFace kind={reading} width={190} text />
			<button class="btn primary block" onclick={() => (reading = null)}>Fechar</button>
		</div>
	</div>
{/if}

<Announcements {announcer} {people}>
	{#snippet art(a)}
		{#if a.art === 'jaguar'}
			<span class="big-art"><CardArt kind="jaguar" size={150} /></span>
		{:else if a.art === 'dive'}
			<span class="big-art"><CardArt kind="dive" size={140} /></span>
		{/if}
	{/snippet}
</Announcements>

{#if confirmStop}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && (confirmStop = false)}>
		<div class="sheet-card" role="dialog" aria-modal="true" aria-labelledby="stop-title" use:dialog={() => (confirmStop = false)}>
			<h2 id="stop-title">Encerrar a partida?</h2>
			<p class="muted">Todo mundo volta para o lobby e a partida não conta.</p>
			<button class="btn danger block" onclick={stop}>Encerrar</button>
			<button class="btn ghost block" onclick={() => (confirmStop = false)}>Continuar jogando</button>
		</div>
	</div>
{/if}

<style>
	/* The game's colors, also for the sheets, which sit outside .cc. */
	.cc,
	.sheet {
		--sand: #f6e7c8;
		--lagoon: #0f2a1f;
		--leaf: #1d6b4f;
		--orange: #ff9f1c;
		--muted-c: #a8c3b5;
	}
	.cc {
		background: radial-gradient(120% 60% at 50% 0%, #17402f, var(--lagoon) 60%);
		color: var(--sand);
		height: 100dvh;
		min-height: 480px;
		overflow: clip; /* nothing sliding in makes the page scroll */
		max-width: 560px;
		margin: 0 auto;
		padding: calc(6px + var(--safe-top)) 16px calc(10px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 10px;
		--stage: 134px;
		--strip: 32px;
		--dock: 54px;
	}
	.cc.short {
		gap: 6px;
		padding-top: calc(2px + var(--safe-top));
		padding-bottom: calc(8px + var(--safe-bottom));
		--stage: 98px;
		--strip: 28px;
		--dock: 48px;
	}
	.short .bar {
		height: 44px;
	}
	:global(body:has(.cc)) {
		background: #0f2a1f;
	}
	.bar {
		flex-shrink: 0;
		height: 46px;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.bar a {
		width: 44px;
		height: 44px;
		display: flex;
		align-items: center;
		justify-content: center;
		margin-left: -10px;
		color: var(--sand);
	}
	.bar-actions {
		display: flex;
		gap: 6px;
	}
	.pill {
		position: relative;
		width: 44px;
		height: 44px;
		border-radius: 50%;
		border: 1px solid rgba(246, 231, 200, 0.25);
		background: rgba(0, 0, 0, 0.2);
		color: var(--sand);
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	.badge {
		position: absolute;
		top: -4px;
		right: -4px;
		min-width: 18px;
		height: 18px;
		border-radius: 999px;
		background: var(--orange);
		color: #2b1a0e;
		font-size: 11px;
		font-weight: 800;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.seats {
		flex-shrink: 0;
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		gap: 8px;
	}
	.seats li {
		flex: 1 1 0;
		min-width: 0;
		max-width: 76px;
	}
	/* Six to eight people: 44 px each on the narrowest phone, edge to edge. */
	.seats.crowded {
		margin: 0 -13px;
		gap: 2px;
	}
	.seats li button {
		width: 100%;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		padding: 5px 0;
		border-radius: 12px;
		border: 2px solid transparent;
		background: rgba(0, 0, 0, 0.18);
		color: var(--sand);
		cursor: pointer;
		font: inherit;
		transition:
			opacity 0.15s,
			background 0.15s,
			border-color 0.15s;
	}
	.seats li.turn button {
		border-color: var(--orange);
		background: rgba(255, 159, 28, 0.12);
		animation: bob 1.6s ease-in-out infinite;
	}
	.seats li.out button {
		opacity: 0.45;
	}
	.seats li.dim button {
		opacity: 0.35;
		animation: none;
	}
	.seats li.pickable button {
		border-color: var(--sand);
		background: rgba(246, 231, 200, 0.14);
		animation: bob 1.2s ease-in-out infinite;
	}
	.seats li.target button {
		border-color: var(--orange);
		background: rgba(255, 159, 28, 0.3);
		animation: none;
	}
	.turns {
		position: absolute;
		left: -9px;
		top: -4px;
		padding: 1px 5px;
		border-radius: 999px;
		background: var(--orange);
		color: #2b1a0e;
		font-size: 11px;
		font-weight: 800;
	}
	.face {
		position: relative;
		display: flex;
	}
	.eaten {
		position: absolute;
		right: -10px;
		bottom: -8px;
	}
	.who {
		font-size: 12px;
		font-weight: 700;
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.crowded .who {
		font-size: 11px;
		letter-spacing: -0.02em;
	}
	.count {
		display: flex;
		align-items: center;
		gap: 4px;
		font-size: 11px;
		line-height: 14px;
		color: var(--muted-c);
	}
	.crowded .count {
		font-size: 12px;
		font-weight: 700;
	}
	.mini {
		width: 8px;
		height: 11px;
		border-radius: 2px;
		border: 1.5px solid #f6d365;
		background: var(--leaf);
	}
	.table {
		flex-shrink: 0;
		padding: 10px 12px 0;
		border-radius: 18px;
		background: radial-gradient(circle at 50% 40%, #2a8fb8 0%, #1f6f93 60%, #175a78 100%);
		box-shadow: inset 0 0 0 3px rgba(255, 255, 255, 0.08);
		transition: box-shadow 0.2s;
	}
	.table.mine {
		box-shadow: inset 0 0 0 3px var(--orange);
	}
	/* One height for everything that happens here: the deck, a card waiting for a Nem Vem,
	   a Cafuné, what to ask for. */
	.stage {
		position: relative;
		height: var(--stage);
		display: grid;
		grid-template-columns: auto minmax(0, 1fr) auto;
		align-items: center;
		gap: 12px;
	}
	.strip {
		height: var(--strip);
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		font-size: 13px;
		color: #d7f1ff;
	}
	.again {
		position: relative;
		display: flex;
		align-items: center;
		gap: 5px;
		height: 26px;
		padding: 0 10px;
		border: none;
		border-radius: 999px;
		background: var(--sand);
		color: #2b1a0e;
		font: inherit;
		font-weight: 800;
		cursor: pointer;
	}
	/* 44 px to tap in a slim strip. */
	.again::after {
		content: '';
		position: absolute;
		inset: -9px -6px;
	}
	.deck {
		position: relative;
		border: none;
		background: none;
		padding: 0;
		cursor: pointer;
	}
	.deck:disabled {
		cursor: default;
	}
	.stack {
		display: flex;
		filter: drop-shadow(3px 3px 0 #13513c) drop-shadow(3px 3px 0 #0d3b2b);
	}
	.deck.ready .stack {
		animation: wiggle 1.4s ease-in-out infinite;
	}
	.deck-count {
		position: absolute;
		right: -6px;
		top: -6px;
		min-width: 26px;
		height: 26px;
		padding: 0 6px;
		border-radius: 999px;
		background: var(--sand);
		color: #2b1a0e;
		font-weight: 800;
		font-size: 13px;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.jaguars {
		display: flex;
		align-items: center;
		gap: 5px;
		font-weight: 800;
	}
	.discard {
		display: flex;
		justify-content: center;
	}
	.empty {
		width: 60px;
		height: 84px;
		border-radius: 8px;
		border: 2px dashed rgba(255, 255, 255, 0.35);
		color: rgba(255, 255, 255, 0.6);
		font-size: 11px;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.over-stage {
		position: absolute;
		inset: 0 -4px;
		z-index: 2;
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 8px 10px;
		border-radius: 14px;
		background: #fbf1dc;
		color: #2b1a0e;
		box-shadow: 0 6px 18px rgba(0, 0, 0, 0.35);
	}
	.pending {
		transition: background 0.2s;
	}
	.pending.onme {
		box-shadow:
			0 0 0 3px #e5383b,
			0 6px 18px rgba(0, 0, 0, 0.35);
	}
	.pending.noped {
		background: #ffd9d6;
	}
	.pending.noped .pcards {
		opacity: 0.55;
	}
	.pcards {
		flex-shrink: 0;
		display: flex;
	}
	.pcards .peek-card + .peek-card {
		margin-left: -36px;
	}
	.cc:not(.short) .pcards .peek-card + .peek-card {
		margin-left: -44px;
	}
	.hug {
		flex-shrink: 0;
		display: flex;
	}
	.asking {
		flex-direction: column;
		align-items: stretch;
		justify-content: center;
		gap: 4px;
		padding: 4px 0;
		font-size: 14px;
	}
	.asking strong {
		padding: 0 10px;
	}
	.ask-row {
		display: flex;
		gap: 6px;
		overflow-x: auto;
		padding: 3px 10px;
		scrollbar-width: none;
	}
	.ask-row button {
		flex-shrink: 0;
		display: flex;
		border: none;
		background: none;
		padding: 0;
		border-radius: 8px;
		cursor: pointer;
	}
	.ask-row button.on :global(.cf) {
		box-shadow: 0 0 0 3px var(--orange);
	}
	.band {
		position: absolute;
		left: -4px;
		right: -4px;
		top: 50%;
		z-index: 3;
		translate: 0 -50%;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		padding: 12px 10px;
		border-radius: 14px;
		background: rgba(8, 26, 19, 0.92);
		box-shadow: inset 0 0 0 2px var(--tone);
		text-align: center;
		font-size: 14px;
		pointer-events: none;
	}
	.band strong {
		font-size: 21px;
		line-height: 1.1;
		color: var(--tone);
	}
	.ptext {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 5px;
		font-size: 14px;
		line-height: 1.2;
	}
	.ptext strong {
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 3;
		line-clamp: 3;
		overflow: hidden;
		overflow-wrap: anywhere;
	}
	.nopes {
		font-size: 12px;
		font-weight: 700;
		color: #b3261e;
	}
	.timer {
		height: 6px;
		border-radius: 3px;
		background: rgba(0, 0, 0, 0.12);
		overflow: hidden;
	}
	.fill {
		display: block;
		height: 100%;
		background: var(--orange);
		transform-origin: left;
		transition: transform 0.1s linear;
	}
	.nemvem {
		flex-shrink: 0;
		width: 76px;
		height: 76px;
		border-radius: 50%;
		border: 4px solid #fff;
		background: #e5383b;
		color: #fff;
		font: inherit;
		font-weight: 900;
		font-size: 14px;
		line-height: 1;
		cursor: pointer;
		box-shadow: 0 0 0 0 rgba(229, 56, 59, 0.7);
		animation: pulse 0.9s ease-out infinite;
	}
	.nemvem:disabled {
		animation: none;
		opacity: 0.45;
		cursor: default;
	}
	.story {
		list-style: none;
		margin: 0;
		padding: 0;
		max-height: var(--stage);
		overflow: hidden;
		display: flex;
		flex-direction: column;
		gap: 4px;
		text-align: center;
		transition: opacity 0.2s;
	}
	/* A card turning over tells it first. */
	.story.hush {
		opacity: 0;
	}
	.story li {
		font-size: 12px;
		line-height: 1.2;
		color: #cfe9f5;
	}
	/* A small table: one line each, but the news. */
	.short .story li:not(.latest) {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.story li.latest {
		font-size: 15px;
		font-weight: 700;
		color: #fff;
	}
	.hand-area {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
	}
	.hand-head {
		flex-shrink: 0;
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 8px;
	}
	.hand-room {
		flex: 1;
		min-height: 0;
	}
	.hand-room.wide {
		overflow-x: auto;
		overflow-y: hidden;
		scrollbar-width: none;
		/* A card that arrives stops short of the fade. */
		scroll-padding: 0 30px;
		--l: 0px;
		--r: 0px;
		-webkit-mask-image: linear-gradient(to right, transparent, #000 var(--l), #000 calc(100% - var(--r)), transparent);
		mask-image: linear-gradient(to right, transparent, #000 var(--l), #000 calc(100% - var(--r)), transparent);
	}
	.wide.more-left {
		--l: 28px;
	}
	.wide.more-right {
		--r: 28px;
	}
	.hand {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: var(--gap);
	}
	.wide .hand {
		padding-right: 8px;
		box-sizing: content-box;
	}
	.hand li {
		display: flex;
	}
	.hand button {
		flex-shrink: 0;
		width: var(--w);
		height: calc(var(--w) * 1.3);
		border: none;
		background: none;
		padding: 0;
		cursor: pointer;
		-webkit-touch-callout: none;
		user-select: none;
		-webkit-user-select: none;
		touch-action: pan-x;
		transition: transform 0.18s cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	.hand button + button {
		margin-left: calc(var(--step) - var(--w));
	}
	.hand button :global(.cf) {
		height: 100%;
	}
	.hand button.picked {
		transform: translateY(-12px);
	}
	.hand button.picked :global(.cf) {
		box-shadow:
			0 0 0 3px var(--orange),
			0 10px 20px rgba(0, 0, 0, 0.45);
	}
	.hand button.idle {
		cursor: help;
	}
	/* Its place in the hand is kept while the card flies there. */
	.hand button.coming {
		visibility: hidden;
	}
	.peek-card {
		border: none;
		background: none;
		padding: 0;
		cursor: help;
		display: flex;
		-webkit-touch-callout: none;
		user-select: none;
		-webkit-user-select: none;
	}
	.open-hands {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		scrollbar-width: none;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.open-hand {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.oh-who {
		display: flex;
		align-items: center;
		gap: 8px;
		font-weight: 700;
		font-size: 14px;
	}
	.oh-cards {
		list-style: none;
		margin: 0 -16px;
		padding: 0 16px 4px;
		display: flex;
		gap: 5px;
		overflow-x: auto;
		scrollbar-width: none;
	}
	.oh-cards li {
		flex-shrink: 0;
	}
	.hand.giving {
		animation: bob 1.2s ease-in-out infinite;
	}
	.dock {
		flex-shrink: 0;
		height: var(--dock);
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.waiting {
		flex: 1;
		margin: 0;
		text-align: center;
		font-size: 15px;
		font-weight: 700;
		color: var(--muted-c);
	}
	.btn.cancel {
		flex-shrink: 0;
		width: var(--dock);
		padding: 0;
	}
	.why {
		flex: 1;
		margin: 0;
		padding: 6px 12px;
		border-radius: 12px;
		background: rgba(0, 0, 0, 0.35);
		font-size: 14px;
		line-height: 1.2;
		text-align: center;
	}
	.btn {
		flex-shrink: 0;
		height: var(--dock, 54px);
		border-radius: 999px;
		border: none;
		font: inherit;
		font-weight: 800;
		font-size: 16px;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		cursor: pointer;
	}
	.btn:disabled {
		opacity: 0.5;
		cursor: default;
	}
	.btn.draw:disabled {
		opacity: 0.75;
	}
	.block {
		width: 100%;
		flex-shrink: 1;
	}
	.primary {
		background: var(--orange);
		color: #2b1a0e;
	}
	.draw {
		background: var(--sand);
		color: #2b1a0e;
		box-shadow: 0 6px 18px rgba(0, 0, 0, 0.35);
	}
	.ghost {
		background: transparent;
		color: var(--sand);
		border: 1px solid rgba(246, 231, 200, 0.35);
	}
	.danger {
		background: #da3633;
		color: #fff;
	}
	.link {
		align-self: center;
		background: none;
		border: none;
		color: var(--muted-c);
		text-decoration: underline;
		min-height: 44px;
		cursor: pointer;
		font: inherit;
	}
	.muted {
		color: var(--muted-c);
	}
	.small {
		font-size: 13px;
	}
	.center {
		text-align: center;
	}
	/* Over the bottom of the hand, so it never pushes anything. */
	.error {
		position: fixed;
		left: 16px;
		right: 16px;
		bottom: calc(76px + var(--safe-bottom));
		z-index: 65;
		max-width: 420px;
		margin: 0 auto;
		padding: 10px 14px;
		border-radius: 12px;
		background: #5c1f1a;
		color: #ffe3df;
		font-weight: 700;
		text-align: center;
		pointer-events: none;
	}
	.over {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 10px;
		text-align: center;
	}
	.crown {
		display: flex;
		filter: drop-shadow(0 4px 10px rgba(0, 0, 0, 0.35));
	}
	.over h1 {
		margin: 0;
		font-size: 26px;
		line-height: 1.15;
		text-wrap: balance;
	}
	.short .over h1 {
		font-size: 22px;
	}
	.ranking {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		list-style: none;
		margin: 0;
		padding: 0;
		width: 100%;
		display: grid;
		align-content: start;
		gap: 6px;
	}
	/* From five people on, the winner gets the first row and the rest go two by two. */
	.ranking.two {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	.ranking.two li:first-child {
		grid-column: 1 / -1;
	}
	.ranking li {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px 12px;
		border-radius: 12px;
		background: rgba(0, 0, 0, 0.25);
		text-align: left;
	}
	.ranking li:first-child {
		background: rgba(255, 159, 28, 0.2);
		border: 1px solid var(--orange);
	}
	.ranking li.me {
		box-shadow: inset 0 0 0 2px var(--sand);
	}
	.place {
		width: 28px;
		font-weight: 800;
	}
	.rname {
		flex: 1;
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: 700;
	}
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 60;
		background: rgba(0, 0, 0, 0.65);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.sheet-card {
		width: 100%;
		max-width: 560px;
		background: #143528;
		color: var(--sand);
		border-radius: 20px 20px 0 0;
		padding: 22px 20px calc(22px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		text-align: center;
	}
	.sheet-card:focus {
		outline: none;
	}
	.sheet-card h2 {
		margin: 0;
		font-size: 22px;
	}
	.sheet-card p {
		margin: 0;
	}
	.slider {
		width: 100%;
		display: flex;
		flex-direction: column;
		gap: 8px;
		font-weight: 800;
	}
	.slider input {
		width: 100%;
		height: 44px;
		margin: 0;
		accent-color: var(--orange);
	}
	.quick {
		display: flex;
		gap: 6px;
		flex-wrap: wrap;
		justify-content: center;
	}
	.quick button {
		height: 44px;
		padding: 0 14px;
		border-radius: 999px;
		border: 1px solid rgba(246, 231, 200, 0.35);
		background: rgba(0, 0, 0, 0.25);
		color: var(--sand);
		font: inherit;
		font-size: 13px;
		cursor: pointer;
	}
	.warn {
		display: block;
		color: var(--orange);
	}
	.peek {
		display: flex;
		gap: 8px;
		justify-content: center;
	}
	.pk {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
	}
	.pos {
		font-weight: 800;
		font-size: 13px;
	}
	.big-art {
		display: flex;
		overflow: hidden; /* the dive's water is square: keep it inside the circle */
		border-radius: 50%;
		background: #fbf1dc;
		padding: 10px;
	}
	/* Hints say "toque" on a touch screen and "clique" with a mouse. */
	.clique {
		display: none;
	}
	@media (hover: hover) and (pointer: fine) {
		.toque {
			display: none;
		}
		.clique {
			display: inline;
		}
	}
	/* A mouse can't swipe a row sideways: a slim scrollbar, or a wrap where there's room. */
	@media (pointer: fine), (min-width: 900px) {
		.oh-cards {
			flex-wrap: wrap;
			overflow: visible;
		}
		.hand-room.wide,
		.open-hands {
			scrollbar-width: thin;
		}
		/* Two rows, down to where the hand's cards start. */
		.asking {
			bottom: auto;
			min-height: 100%;
		}
		.ask-row {
			flex-wrap: wrap;
		}
		.hand {
			justify-content: center;
		}
		.seats {
			justify-content: center;
		}
	}
	/* On desktop the sheets are dialogs in the middle of the screen. */
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			max-width: 460px;
			border-radius: 20px;
			padding-bottom: 22px;
		}
		.sheet-card.reading {
			max-width: 340px;
		}
	}
	@keyframes bob {
		0%,
		100% {
			transform: translateY(0);
		}
		50% {
			transform: translateY(-3px);
		}
	}
	@keyframes wiggle {
		0%,
		80%,
		100% {
			transform: rotate(0);
		}
		85% {
			transform: rotate(-4deg);
		}
		90% {
			transform: rotate(4deg);
		}
		95% {
			transform: rotate(-2deg);
		}
	}
	@keyframes pulse {
		to {
			box-shadow: 0 0 0 18px rgba(229, 56, 59, 0);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.seats li button,
		.seats li.turn button,
		.seats li.pickable button,
		.deck.ready .stack,
		.hand.giving,
		.nemvem {
			animation: none;
		}
		.hand button,
		.fill {
			transition: none;
		}
	}
</style>
