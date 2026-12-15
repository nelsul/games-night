<script lang="ts">
	// A CardVerse match. Everything shown comes from the server's view for this player;
	// this file never decides a rule or rolls a die. You see your own hand and your own
	// face-down reactions, and only how many of each the others have.
	//
	// Playing: tap a card in your hand and press "Jogar". To attack, tap one of your creatures,
	// then a creature of theirs (or the button to hit the player). Hold any card to read it.
	import { onDestroy, setContext } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { fade, fly, scale } from 'svelte/transition';
	import { cubicOut, backOut } from 'svelte/easing';
	import Title from './Title.svelte';
	import Card from './Card.svelte';
	import Dice6 from './Dice6.svelte';
	import SpaceArt from './SpaceArt.svelte';
	import { feel, haptic, ms, reducedMotion, saveFeel, sound } from '$lib/feel.svelte';
	import { dialog } from '$lib/dialog';
	import { burst, centerOf, confetti, ring, streak } from './fx';
	import { cardSfx, sfx } from './sfx';
	import { api, ApiError, type Room } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Announcements from '$lib/components/Announcements.svelte';
	import Seals from './Seals.svelte';
	import DeckViewer from './DeckViewer.svelte';
	import { Announcer } from '$lib/announcer.svelte';
	import { palette, sealHelp, sealNames, type CardInfo, type MatchView, type PlayerView } from './types';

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

	const motion = (n: number) => ms(n);
	const quick = $derived(!!match.quick);
	// The play screen fits the phone: the table takes what is left, and the cards of both sides
	// and of the hand are sized from the room they have.
	let vh = $state(800);
	let vw = $state(390);
	let boxH = $state(0);
	let boxW = $state(0);
	const wide = $derived(vw >= 820);
	const slotW = $derived(Math.max(46, Math.min(Math.floor((boxH - 20) / 1.4), Math.floor((boxW - 6 * (match.slots - 1)) / match.slots) - 2, wide ? 150 : 124)));
	const handW = $derived(wide ? Math.max(64, Math.min(Math.floor(vh * 0.15), 120)) : Math.max(54, Math.min(Math.floor(vh * 0.095), 110)));
	let viewDeck = $state<string | null>(null);
	// A mouse or trackpad, not a finger: it can't swipe the row of decks, so it gets arrows,
	// and the hints say "clique" instead of "toque".
	const mouse = new MediaQuery('(hover: hover) and (pointer: fine)');
	const tapWord = $derived(mouse.current ? 'Clique' : 'Toque');
	// From 900 px the collections sit side by side instead of in a row you swipe.
	const roomy = new MediaQuery('(min-width: 900px)');
	let carousel = $state<HTMLElement | null>(null);
	let carouselIdx = $state(0);
	function showDeck(i: number) {
		const el = carousel?.children[Math.max(0, Math.min(carousel.children.length - 1, i))];
		if (carousel && el instanceof HTMLElement) carousel.scrollTo({ left: el.offsetLeft, behavior: reducedMotion ? 'auto' : 'smooth' });
	}
	const deckCards = $derived(
		Object.values(match.cards)
			.filter((c) => c.collection === viewDeck)
			.sort((a, b) => a.number - b.number)
	);
	setContext('mv-quick', () => !!match.quick);

	// ---- How to play, shown once on this phone in the quick game ----
	const tutorialSteps = $derived([
		{ title: 'Jogue até 2 cartas', text: 'Todo turno você compra 1 carta e pode jogar até 2. Criaturas ficam na mesa (até 3), ações funcionam na hora e a reação fica virada até a hora certa.' },
		{ title: 'Ataque!', text: `As criaturas atacam no mesmo turno em que entram. ${tapWord} numa criatura sua e depois no alvo, ou arraste a criatura até ele.` },
		{ title: 'Zere a vida do outro', text: 'Todo mundo começa com 20 de vida. Quem joga primeiro joga só 1 carta no primeiro turno. Quem chegar a zero perde. Cartas com dado rolam 1D6 e o resultado decide o efeito.' }
	]);
	let tutorial = $state(false);
	let tutorialStep = $state(0);
	let tutorialOffered = false; // once per match screen, so a new snapshot doesn't start it over
	function openTutorial() {
		tutorialStep = 0;
		tutorial = true;
	}
	function closeTutorial() {
		tutorial = false;
		try {
			localStorage.setItem('mv_tutorial_seen', '1');
		} catch {
			/* private windows may refuse storage */
		}
	}
	$effect(() => {
		// shown while the decks are picked, before the clock of any turn is running
		if (tutorialOffered || !match.quick || match.phase !== 'pick') return;
		tutorialOffered = true;
		try {
			if (!localStorage.getItem('mv_tutorial_seen')) openTutorial();
		} catch {
			/* no storage, no tutorial */
		}
	});
	const people = $derived(Object.fromEntries(room.players.map((p) => [p.id, p])));
	const name = (id: string) => people[id]?.name ?? 'Alguém';
	const first = (id: string) => name(id).split(' ')[0];
	const count = $derived(match.players.length);
	const mine = $derived(match.players[match.me]);
	const myTurn = $derived(match.phase === 'play' && match.turn === match.me);
	const turnPlayer = $derived(match.players[match.turn]);
	// The others, in the order the turns come to them: the one to your left first.
	const foes = $derived(
		match.players.filter((p) => p.index !== match.me).sort((a, b) => ((a.index - match.me + count) % count) - ((b.index - match.me + count) % count))
	);

	let error = $state('');
	let busy = $state(false);
	let confirmStop = $state(false);
	let selected = $state<number | null>(null); // a card in the hand
	let attacker = $state<number | null>(null); // one of my creatures
	let focus = $state<number | null>(null); // the opponent being looked at
	let bet = $state(false);
	let zoom = $state<string | null>(null);
	// only the back of this one is ever drawn
	const blank = { id: '', name: '', collection: '', kind: 'creature', cost: 0, atk: 0, hp: 0, keywords: [], text: '', number: 0, total: 0, copies: 0, seals: [] } as CardInfo;
	let graveOf = $state<number | null>(null); // whose graveyard is open
	let aiming = $state<false | 'own' | 'foe' | 'player'>(false); // an aimed action is waiting for its target
	let ownPick = $state<number | null>(null); // the creature of mine picked for it
	let builder = $state<{ collection: string; counts: Record<string, number> } | null>(null);
	let banner = $state<string | null>(null); // a legendary coming in
	let quake = $state(false);
	const isAlly = (p: PlayerView) => !!match.teams && p.index !== match.me && p.team === mine.team;
	const matList = $derived(
		match.mats ?? [
			{ id: 'nebulosa', name: 'Nebulosa' },
			{ id: 'estacao', name: 'Estação orbital' },
			{ id: 'asteroides', name: 'Campo de asteroides' },
			{ id: 'retro', name: 'Grade retrô' }
		]
	);

	const focusIndex = $derived(focus ?? (count === 2 ? (foes[0]?.index ?? null) : null));
	const foe = $derived(focusIndex === null ? null : match.players[focusIndex]);
	const selectedCard = $derived(selected !== null ? match.cards[match.hand[selected]] : null);
	const hasTarget = $derived(!!selectedCard?.aim && foes.some((f) => f.alive && !isAlly(f) && (selectedCard.aim === 'player' ? f.field.length > 0 : f.field.some((c) => fits(c, selectedCard.aim)))));
	const canPlay = $derived(
		!!selectedCard &&
			myTurn &&
			(match.quick ? mine.plays > 0 : selectedCard.cost <= mine.energy) &&
			(selectedCard.kind !== 'creature' || mine.field.length < match.slots) &&
			(selectedCard.kind !== 'reaction' || mine.traps < match.support) &&
			(!selectedCard.aim_own || mine.field.length > 0) &&
			(!selectedCard.aim || hasTarget)
	);

	// A new turn starts with nothing picked.
	$effect(() => {
		void match.turn;
		void match.phase;
		selected = null;
		attacker = null;
		aiming = false;
		ownPick = null;
		bet = false;
	});

	function pretty(text: string): string {
		return text.replace(/\bJ([1-4])\b/g, (_, d) => {
			const p = match.players[Number(d) - 1];
			return p ? first(p.id) : 'Alguém';
		});
	}

	async function send(action: Record<string, unknown>, quiet = false) {
		if (!quiet) error = '';
		busy = true;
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
			busy = false;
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

	/** Whether a creature of theirs can be the target of the card in hand. */
	function fits(c: { hp: number }, aim?: string) {
		return aim === 'any' || (aim === 'small' && c.hp <= 3);
	}

	async function playSelected() {
		if (selected === null || !canPlay || !selectedCard) return;
		if (selectedCard.aim_own && ownPick === null) {
			aiming = 'own';
			sound('tap');
			return;
		}
		if (selectedCard.aim === 'player') {
			const targets = foes.filter((f) => f.alive && !isAlly(f) && f.field.length > 0);
			if (aiming !== 'player' && targets.length === 1) {
				if (await send({ type: 'play', hand: selected, own: ownPick ?? undefined, at: { player: targets[0].index, creature: -1 } })) {
					sound('select');
					haptic('select');
					selected = null;
					aiming = false;
					ownPick = null;
				}
				return;
			}
			if (aiming !== 'player') {
				aiming = 'player';
				sound('tap');
				return;
			}
		} else if (selectedCard.aim && aiming !== 'foe') {
			aiming = 'foe';
			sound('tap');
			return;
		}
		const idx = selected;
		if (await send({ type: 'play', hand: idx, own: ownPick ?? undefined })) {
			sound('select');
			haptic('select');
			selected = null;
			aiming = false;
			ownPick = null;
		}
	}

	async function pickOwn(ci: number) {
		ownPick = ci;
		aiming = false;
		sound('tap');
		await playSelected();
	}

	async function aimAt(player: number, creature: number) {
		if (selected === null || (aiming !== 'foe' && aiming !== 'player')) return;
		if (await send({ type: 'play', hand: selected, at: { player, creature }, own: ownPick ?? undefined })) {
			sound('select');
			haptic('select');
			selected = null;
			aiming = false;
			ownPick = null;
		}
	}

	// ---- Building a deck ----
	const deckSize = 30;
	function openBuilder(c: { id: string; preset?: string[] }) {
		const counts: Record<string, number> = {};
		for (const id of c.preset ?? []) counts[id] = (counts[id] ?? 0) + 1;
		builder = { collection: c.id, counts };
	}
	const builderCards = $derived(
		builder
			? Object.values(match.cards)
					.filter((c) => c.collection === builder!.collection)
					.sort((a, b) => a.number - b.number)
			: []
	);
	const builderTotal = $derived(builder ? Object.values(builder.counts).reduce((a, b) => a + b, 0) : 0);
	function bump(id: string, d: number, max: number) {
		if (!builder) return;
		const n = Math.max(0, Math.min(max, (builder.counts[id] ?? 0) + d));
		if (d > 0 && builderTotal >= deckSize) return;
		builder.counts = { ...builder.counts, [id]: n };
		sound('tap');
	}
	async function confirmBuilder() {
		if (!builder || builderTotal !== deckSize) return;
		const cards = Object.entries(builder.counts).flatMap(([id, n]) => Array<string>(n).fill(id));
		if (await send({ type: 'deck', collection: builder.collection, cards })) builder = null;
	}

	async function pickMat(id: string) {
		await send({ type: 'mat', mat: id });
	}

	// ---- Dragging ----
	// A card from the hand dropped on the table is played; one of my ready creatures dropped
	// on a creature of theirs (or on their side) attacks.
	let drag = $state<{ card: string; x: number; y: number; kind: 'hand' | 'creature' } | null>(null);
	let noTapUntil = 0;
	function startDrag(e: PointerEvent, kind: 'hand' | 'creature', idx: number, card: string) {
		if (kind === 'hand' ? !myTurn : !(myTurn && mine.field[idx]?.can_attack)) return;
		const sx = e.clientX;
		const sy = e.clientY;
		let moved = false;
		const move = (ev: PointerEvent) => {
			if (!moved && Math.hypot(ev.clientX - sx, ev.clientY - sy) > 12) {
				moved = true;
				clearTimeout(holdTimer);
			}
			if (moved) drag = { card, x: ev.clientX, y: ev.clientY, kind };
		};
		const up = (ev: PointerEvent) => {
			window.removeEventListener('pointermove', move);
			window.removeEventListener('pointerup', up);
			window.removeEventListener('pointercancel', up);
			if (!moved) return;
			noTapUntil = performance.now() + 300;
			drag = null;
			const el = document.elementFromPoint(ev.clientX, ev.clientY);
			if (!el) return;
			if (kind === 'hand') {
				if (el.closest('[data-drop="table"]')) {
					selected = idx;
					attacker = null;
					aiming = false;
					void playSelected();
				}
			} else if (foe && !isAlly(foe)) {
				const slot = el.closest('[data-foe-slot]') as HTMLElement | null;
				if (slot) {
					attacker = idx;
					void attackWith(foe.index, Number(slot.dataset.foeSlot));
				} else if (el.closest('[data-foeside]')) {
					attacker = idx;
					void attackWith(foe.index, -1);
				}
			}
		};
		window.addEventListener('pointermove', move);
		window.addEventListener('pointerup', up);
		window.addEventListener('pointercancel', up);
	}

	async function attackWith(player: number, target: number) {
		if (attacker === null) return;
		const ok = await send({ type: 'attack', from: attacker, player, target, bet });
		if (ok) {
			sound('push');
			haptic('tap');
			attacker = null;
			bet = false;
		}
	}

	function chooseAttacker(i: number) {
		if (!myTurn || !mine.field[i].can_attack) return;
		attacker = attacker === i ? null : i;
		selected = null;
		sound('tap');
	}

	// ---- Holding a card to read it ----
	let holdTimer: ReturnType<typeof setTimeout> | undefined;
	let held = false;
	function hold(id: string) {
		held = false;
		clearTimeout(holdTimer);
		holdTimer = setTimeout(() => {
			held = true;
			zoom = id;
			haptic('tap');
		}, 380);
	}
	function release() {
		clearTimeout(holdTimer);
	}
	/** Runs a tap, unless it was really a long press that opened the zoom. */
	function tap(fn: () => void) {
		if (performance.now() < noTapUntil) return;
		if (held) {
			held = false;
			return;
		}
		fn();
	}
	onDestroy(() => clearTimeout(holdTimer));

	// ---- The clock ----
	let deadline = 0;
	let now = $state(performance.now());
	$effect(() => {
		deadline = performance.now() + match.remaining_ms;
		now = performance.now();
	});
	const tick = setInterval(() => (now = performance.now()), 250);
	onDestroy(() => clearInterval(tick));
	const left = $derived(match.phase === 'play' ? Math.max(deadline - now, 0) : 0);
	const secondsLeft = $derived(Math.ceil(left / 1000));
	const clockShare = $derived(Math.min(1, left / ((match.turn_seconds || 35) * 1000)));
	let askedAt = 0;
	$effect(() => {
		if (match.phase !== 'play' || left > 0) return;
		const t = performance.now();
		if (t - askedAt < 2500) return;
		askedAt = t;
		send({ type: 'time_up' }, true);
	});

	// ---- What just happened ----
	let lastSeq = -1;
	let dice = $state<{ value: number; who: number; tense: boolean } | null>(null);
	let special = $state<{ card: string; text: string } | null>(null);
	let histOpen = $state(false);
	let diceTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		const events = match.events;
		const top = events.length ? events[events.length - 1].seq : 0;
		if (lastSeq < 0) {
			lastSeq = top;
			return;
		}
		const fresh = events.filter((e) => e.seq > lastSeq);
		lastSeq = top;
		// What happens to the target waits for the streak of the attack to get there.
		let delay = 0;
		const later = (fn: () => void) => (delay ? setTimeout(fn, delay) : fn());
		const orbOf = (player: number) => document.querySelector(`[data-orb="${player}"]`);
		for (const e of fresh) {
			if (e.kind === 'roll' && e.value) {
				const tense = match.players.some((p) => p.alive && p.hp <= Math.max(6, match.start_hp * 0.3));
				dice = { value: e.value, who: e.player, tense };
				clearTimeout(diceTimer);
				diceTimer = setTimeout(() => (dice = null), tense ? 2800 : 1500);
				sound('reveal');
				if (e.value === 6 && tense) setTimeout(() => burst(centerOf(document.querySelector('.bigdice')), '#ffd24a', 18, 90), 1560);
			} else if (e.kind === 'attack' && e.uid) {
				lunge(e.uid, e.player === match.me ? -1 : 1);
				const target = e.uid2 ? slotOf(e.uid2) : orbOf((e.value ?? 1) - 1);
				streak(centerOf(slotOf(e.uid)), centerOf(target), e.player === match.me ? '#ffd24a' : '#ff6b6b');
				delay = 230;
				sfx('whoosh');
			} else if (e.kind === 'damage') {
				const hit = e;
				later(() => {
					sfx((hit.value ?? 0) >= 5 ? 'bighit' : 'hit');
					if (hit.uid) {
						shake(hit.uid);
						floatOn(hit.uid, '-' + hit.value);
						burst(centerOf(slotOf(hit.uid)), '#ff5a5a', 10, 46);
					} else {
						burst(centerOf(orbOf(hit.player)), '#ff5a5a', 12, 40);
					}
					if (hit.player === match.me) haptic('warning');
					if ((hit.value ?? 0) >= 5) {
						quake = true;
						setTimeout(() => (quake = false), 420);
					}
				});
			} else if (e.kind === 'special' && e.card) {
				special = { card: e.card, text: e.text };
				sfx(cardSfx[e.card] ?? 'lightning');
				haptic('success');
				setTimeout(() => {
					quake = true;
					setTimeout(() => (quake = false), 420);
				}, 500);
				clearTimeout(specialTimer);
				specialTimer = setTimeout(() => (special = null), 1500);
			} else if (e.kind === 'heal') {
				const healed = e;
				later(() => {
					sfx('heal');
					burst(centerOf(orbOf(healed.player)), '#7be8a0', 10, 36);
				});
			} else if (e.kind === 'play') {
				const played = e;
				const own = played.card ? cardSfx[played.card] : undefined;
				if (own) sfx(own);
				if (played.uid) setTimeout(() => slam(played.uid!), 30);
				if (played.card && match.cards[played.card]?.legendary) {
					banner = played.card;
					if (!own) sound('deploy');
					setTimeout(() => (banner = null), 1000);
				} else if (played.card && match.cards[played.card]?.kind === 'action') {
					showFlash(played.card, `${played.player === match.me ? 'Você usou' : first(match.players[played.player].id) + ' usou'}`);
					if (!own) sound('select');
				} else if (played.uid) {
					if (!own) sound('deploy');
				}
			} else if (e.kind === 'die' || e.kind === 'out') {
				sfx('shatter');
			} else if (e.kind === 'trap') {
				if (e.card) showFlash(e.card, 'Reação ativada!');
				sfx((e.card && cardSfx[e.card]) || 'shield');
			}
		}
	});
	onDestroy(() => clearTimeout(diceTimer));

	// A card shown big in the middle for a moment: a spell used, a reaction going off.
	let flash = $state<{ card: string; label: string } | null>(null);
	let flashTimer: ReturnType<typeof setTimeout> | undefined;
	function showFlash(card: string, label: string) {
		flash = { card, label };
		clearTimeout(flashTimer);
		flashTimer = setTimeout(() => (flash = null), 1300);
	}
	onDestroy(() => clearTimeout(flashTimer));
	let specialTimer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => clearTimeout(specialTimer));
	let turnBanner = $state<{ text: string; mine: boolean } | null>(null);
	let turnTimer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => clearTimeout(turnTimer));

	/** A creature that just came in drops onto the table and shakes it a little. */
	function slam(uid: number) {
		const el = slotOf(uid);
		if (!el || reducedMotion) return;
		el.animate(
			[
				{ transform: 'translateY(-80px) scale(1.55)', opacity: 0, filter: 'brightness(2.4)' },
				{ transform: 'translateY(0) scale(0.94)', opacity: 1, filter: 'brightness(1.4)', offset: 0.6 },
				{ transform: 'translateY(0) scale(1)', opacity: 1, filter: 'brightness(1)' }
			],
			{ duration: 440, easing: 'cubic-bezier(.2,.9,.3,1)' }
		);
		setTimeout(() => {
			ring(centerOf(el), '#ffffff', 96);
			burst(centerOf(el), '#ffffff', 8, 38);
		}, 260);
	}

	/** A creature leaving the table breaks apart. */
	function shatter(_node: Element) {
		return {
			duration: motion(420),
			css: (t: number) => `opacity:${t};transform:scale(${0.7 + 0.3 * t}) rotate(${(1 - t) * 14}deg);filter:brightness(${1 + (1 - t) * 2.2}) blur(${(1 - t) * 2}px)`
		};
	}

	// ---- Moving things when something happens ----
	const slotOf = (uid: number) => document.querySelector(`[data-uid="${uid}"]`) as HTMLElement | null;
	function lunge(uid: number, dir: number) {
		const el = slotOf(uid);
		if (!el || reducedMotion) return;
		el.animate([{ transform: 'translateY(0) scale(1)' }, { transform: `translateY(${dir * 26}px) scale(1.12)`, offset: 0.35 }, { transform: 'translateY(0) scale(1)' }], { duration: 380, easing: 'ease-out' });
	}
	function shake(uid: number) {
		const el = slotOf(uid);
		if (!el || reducedMotion) return;
		el.animate(
			[
				{ transform: 'translateX(0)', filter: 'brightness(1)' },
				{ transform: 'translateX(-6px) rotate(-3deg)', filter: 'brightness(2.2) saturate(2)', offset: 0.2 },
				{ transform: 'translateX(5px) rotate(2deg)', filter: 'brightness(1.4)', offset: 0.45 },
				{ transform: 'translateX(-3px)', offset: 0.7 },
				{ transform: 'translateX(0)', filter: 'brightness(1)' }
			],
			{ duration: 420, easing: 'ease-out' }
		);
	}
	function floatOn(uid: number, text: string) {
		const el = slotOf(uid);
		if (!el || reducedMotion) return;
		const n = document.createElement('span');
		n.className = 'cpop';
		n.textContent = text;
		el.appendChild(n);
		setTimeout(() => n.remove(), 1000);
	}

	// Numbers that float up when somebody's life changes.
	let lastHp: number[] = [];
	let pops = $state<{ id: number; player: number; delta: number }[]>([]);
	let popId = 0;
	$effect(() => {
		const hps = match.players.map((p) => p.hp);
		if (lastHp.length === hps.length) {
			hps.forEach((hp, i) => {
				const d = hp - lastHp[i];
				if (d !== 0 && match.phase !== 'pick') {
					const id = ++popId;
					pops = [...pops, { id, player: i, delta: d }];
					setTimeout(() => (pops = pops.filter((p) => p.id !== id)), 1500);
				}
			});
		}
		lastHp = hps;
	});

	// The end of the match is announced full screen, like in the other games.
	const announcer = new Announcer(() => match.phase);
	let prevTurn = -1;
	$effect(() => {
		const t = match.phase === 'play' ? match.turn : -1;
		if (t === match.me && prevTurn !== match.me) {
			sound('turn');
			haptic('tap');
		}
		// a short banner for every turn: a full-screen announcement would cover the table while
		// the others play, and that is when you want to see their creatures come in and attack
		if (t >= 0 && t !== prevTurn) {
			turnBanner = { text: t === match.me ? 'Sua vez!' : `Vez de ${first(match.players[t].id)}`, mine: t === match.me };
			clearTimeout(turnTimer);
			turnTimer = setTimeout(() => (turnBanner = null), 1100);
		}
		prevTurn = t;
	});
	$effect(() => {
		if (match.phase === 'over') {
			sound(won ? 'win' : 'lose');
			if (won) confetti();
			announcer.push({
				phase: 'over',
				kicker: won ? 'Vitória!' : 'Fim de jogo',
				title: won ? (match.teams ? 'A sua dupla venceu' : 'Você venceu') : match.teams ? 'A outra dupla venceu' : match.winner ? `${first(match.winner)} venceu` : 'Empate',
				faces: match.winners?.length ? match.winners : match.winner ? [match.winner] : [],
				tone: '#ffd36e'
			});
		}
	});
	const recent = $derived(match.events.slice(-3));
	const share = (p: PlayerView) => Math.max(0, Math.min(1, p.hp / Math.max(match.start_hp, p.hp, 1)));
	const handCount = $derived(match.hand.length);
	// How much the cards of the hand overlap so that all of them fit on the screen.
	const won = $derived(match.winners?.length ? match.winners.includes(me) : match.winner === me);
	const overlap = $derived(handCount > 1 ? Math.max(6, (handCount * handW - (wide ? 360 : Math.min(vw - 28, 520))) / (handCount - 1)) : 0);
</script>

<svelte:window bind:innerHeight={vh} bind:innerWidth={vw} />

{#snippet supportRow(p: PlayerView, mineSide: boolean)}
	<div class="support">
		<button class="grave" onclick={() => (graveOf = p.index)} aria-label="Cemitério de {mineSide ? 'você' : first(p.id)}, {p.graveyard.length} cartas">
			<span class="pile">
				{#if p.graveyard.length}<Card card={match.cards[p.graveyard[p.graveyard.length - 1]]} width={30} dim />{:else}<i class="nopile"></i>{/if}
			</span>
			<span class="gtext"><b>{p.graveyard.length}</b><em>Cemitério</em></span>
		</button>
		<div class="rslots" aria-label="Reações">
			{#each Array(match.support) as _, i (i)}
				{#if i < p.traps}
					{#if mineSide && match.my_traps[i]}
						<button class="rslot set" onpointerdown={() => hold(match.my_traps[i])} onpointerup={release} onpointerleave={release} onpointercancel={release} onclick={() => tap(() => (zoom = match.my_traps[i]))} aria-label="Sua reação virada: {match.cards[match.my_traps[i]].name}">
							<Card card={match.cards[match.my_traps[i]]} width={26} />
						</button>
					{:else}
						<span class="rslot set" aria-label="Reação virada"><Card card={blank} width={26} faceDown /></span>
					{/if}
				{:else}
					<span class="rslot empty" aria-hidden="true">R</span>
				{/if}
			{/each}
		</div>
	</div>
{/snippet}

<div class="mv" class:quake class:isquick={quick} class:picking={match.phase === 'pick'} class:playing={match.phase === 'play'}>
	<header class="bar">
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		<Title size={vw < 380 ? 18 : 22} />
		<span class="bar-actions">
			{#if match.quick}
				<button class="pill" onclick={openTutorial} aria-label="Como jogar"><b aria-hidden="true">?</b></button>
			{/if}
			<button class="pill" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'} aria-pressed={feel.sound}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
			<button class="pill" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
				<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
			</button>
		</span>
	</header>

	{#if match.phase === 'pick'}
		<h1 class="title">Escolha o seu deck</h1>
		<p class="small center">{roomy.current ? '' : mouse.current ? 'Use as setas para ver as coleções. ' : 'Deslize para ver as coleções. '}Qualquer deck enfrenta qualquer outro.</p>
		<div class="carousel" bind:this={carousel} onscroll={() => carousel && (carouselIdx = Math.round(carousel.scrollLeft / carousel.clientWidth))}>
			{#each match.collections ?? [] as c (c.id)}
				{@const chosen = mine.collection === c.id}
				<article class="deck" class:chosen style="--c1:{palette[c.id]?.c1};--c2:{palette[c.id]?.c2}">
					<div class="deck-cards" aria-hidden="true">
						{#each c.id === 'caes' ? ['billy', 'galgo', 'chihuahua'] : c.id === 'macacos' ? ['kong', 'lemure', 'sagui'] : ['meowpatine', 'comandante', 'miauldrin'] as id, i (id)}
							<span class="tile" style="--r:{(i - 1) * 8}deg">
								<SpaceArt {id} kind="creature" collection={c.id} />
								<img src="/games/multiverso/cards/{id}.webp" alt="" onerror={(e) => ((e.currentTarget as HTMLElement).style.display = 'none')} />
							</span>
						{/each}
					</div>
					<h2>{c.name}</h2>
					<p>{c.about}</p>
					<div class="two">
						<button class="btn primary" disabled={busy || chosen} onclick={() => send({ type: 'deck', collection: c.id })}>{chosen ? 'Escolhido' : 'Escolher este deck'}</button>
						<button class="btn ghost" onclick={() => (viewDeck = c.id)}>Ver deck</button>
					</div>
					{#if !match.quick}
						<button class="btn ghost block" disabled={busy || chosen} onclick={() => openBuilder(c)}>Montar o meu</button>
					{/if}
				</article>
			{/each}
		</div>
		{#if (match.collections?.length ?? 0) > 1}
			{@const last = (match.collections?.length ?? 1) - 1}
			<div class="dots" role="group" aria-label="Coleções">
				{#if mouse.current}
					<button class="arrow" disabled={carouselIdx <= 0} onclick={() => showDeck(carouselIdx - 1)} aria-label="Coleção anterior"><Icon name="back" size={20} /></button>
				{/if}
				{#each match.collections ?? [] as c, i (c.id)}
					<button class="dot" class:on={i === carouselIdx} aria-current={i === carouselIdx} aria-label={c.name} onclick={() => showDeck(i)}><i></i></button>
				{/each}
				{#if mouse.current}
					<button class="arrow" disabled={carouselIdx >= last} onclick={() => showDeck(carouselIdx + 1)} aria-label="Próxima coleção"><Icon name="next" size={20} /></button>
				{/if}
			</div>
		{/if}
		<h2 class="subtitle">Tapete da sua mesa</h2>
		<div class="mats" role="radiogroup" aria-label="Tapete">
			{#each matList as m (m.id)}
				<button class="mat" class:on={mine.mat === m.id} role="radio" aria-checked={mine.mat === m.id} disabled={busy} onclick={() => pickMat(m.id)} style="--mat:url(/games/multiverso/mats/{m.id}.svg)">
					<span>{m.name}</span>
				</button>
			{/each}
		</div>
		<ul class="who" aria-label="Quem já escolheu">
			{#each match.players as p (p.index)}
				<li class:ready={!!p.collection}>
					<Avatar user={people[p.id]} size={30} />
					<span>{p.index === match.me ? 'Você' : first(p.id)}</span>
					<em>{p.collection ? 'pronto' : 'escolhendo...'}</em>
				</li>
			{/each}
		</ul>
	{:else}
		<!-- Whose turn it is, and the clock -->
		<div class="hud">
			<span class="chip turn" class:mine={myTurn}>{myTurn ? 'Sua vez' : `Vez de ${first(turnPlayer.id)}`}</span>
			<span class="chip">{match.quick ? 'Modo rápido' : match.teams ? '2 contra 2' : match.arena ? 'Arena do Caos' : 'Duelo'} · rodada {match.round}</span>
		</div>

		<!-- The others, as medallions -->
		<section class="foes" class:many={foes.length > 2}>
			{#each foes as o (o.index)}
				<button
					class="foe"
					class:turn={match.turn === o.index && match.phase === 'play'}
					class:out={!o.alive}
					class:focus={focusIndex === o.index}
					class:aim={(attacker !== null || aiming === 'player') && o.alive && !isAlly(o)}
					onclick={() => (aiming === 'player' && !isAlly(o) && o.alive ? aimAt(o.index, -1) : (focus = focus === o.index ? null : o.index))}
					aria-label="{first(o.id)}, {o.hp} pontos de vida"
				>
					<span class="orb" data-orb={o.index} style="--p:{share(o) * 100}">
						<span class="face"><Avatar user={people[o.id]} size={22} /></span>
						<b class="hpnum">{o.hp}</b>
						{#if o.crown}<span class="crown" title="Tem a coroa">♛</span>{/if}
						{#each pops.filter((q) => q.player === o.index) as q (q.id)}
							<span class="pop" class:heal={q.delta > 0}>{q.delta > 0 ? '+' : ''}{q.delta}</span>
						{/each}
					</span>
					<span class="who2"><strong>{first(o.id)}{#if isAlly(o)} <em class="ally">dupla</em>{/if}</strong>
					<span class="stats">
						{#if !match.quick}<span class="gemcount" title="Energia"><i></i>{o.energy}/{o.max_energy}</span>{/if}
						<span class="cardcount" title="Cartas na mão"><i></i>{o.hand}</span>
						{#if o.traps}<span class="trapcount" title="Reações viradas"><i></i>{o.traps}</span>{/if}
					</span></span>
				</button>
			{/each}
		</section>

		<!-- The table -->
		<section class="table" class:dropping={drag?.kind === 'hand'} data-drop="table">
			{#if foe && foe.alive}
				<div class="side foeside" data-foeside style="--mat:url(/games/multiverso/mats/{foe.mat}.svg)" aria-label="Mesa de {first(foe.id)}">
					<div class="sidemain"><div class="rowbox"><div class="row">
						{#each foe.field as c, ci (c.uid)}
							<button
								class="slot"
								style="width:{slotW}px;height:{Math.round(slotW * 1.4)}px"
								class:aim={(attacker !== null || aiming === 'foe') && !isAlly(foe)}
								class:target={aiming === 'foe' && !isAlly(foe) && fits(c, selectedCard?.aim)}
								data-foe-slot={ci}
								data-uid={c.uid}
								disabled={busy}
								onpointerdown={() => hold(c.card)}
								onpointerup={release}
								onpointerleave={release}
								onpointercancel={release}
								onclick={() => tap(() => (isAlly(foe) ? (zoom = c.card) : aiming === 'foe' ? (fits(c, selectedCard?.aim) ? aimAt(foe.index, ci) : (zoom = c.card)) : attacker !== null ? attackWith(foe.index, ci) : (zoom = c.card)))}
								aria-label={aiming === 'foe' ? `Escolher ${match.cards[c.card].name}` : attacker !== null ? `Atacar ${match.cards[c.card].name}` : `Ler ${match.cards[c.card].name}`}
								out:shatter
							>
								<Card card={match.cards[c.card]} width={slotW} atk={c.atk} hp={c.hp} />
								<span class="slotseals"><Seals ids={match.cards[c.card].seals} max={slotW >= 110 ? 2 : 1} /></span>
								{#if c.hidden}<span class="tag">Fingindo</span>{:else if c.silenced}<span class="tag">Silenciado</span>{:else if c.held}<span class="tag">Laçado</span>{:else if c.wanted}<span class="tag wanted">Procurado</span>{/if}
							</button>
						{/each}
						{#each Array(Math.max(0, match.slots - foe.field.length)) as _, i (i)}<span class="slot empty" style="width:{slotW}px;height:{Math.round(slotW * 1.4)}px" aria-hidden="true"></span>{/each}
					</div>
					</div>
					{@render supportRow(foe, false)}
					</div>
					{#if attacker !== null && !isAlly(foe)}
						<button class="btn hit block" disabled={busy} onclick={() => attackWith(foe.index, -1)} in:scale={{ start: 0.9, duration: motion(180) }}>Atacar {first(foe.id)} direto</button>
					{/if}
				</div>
			{:else if count > 2}
				<p class="small center hintline">{tapWord} num adversário para ver a mesa dele.</p>
			{/if}

			<div class="midline" aria-live="polite" role="button" tabindex="0" onclick={() => (histOpen = true)} onkeydown={(e) => e.key === 'Enter' && (histOpen = true)} title="Ver o histórico">
				{#if dice && !dice.tense}
				<div class="dice" in:scale={{ start: 0.5, duration: motion(220), easing: backOut }} out:fade={{ duration: motion(180) }}>
					<Dice6 value={dice.value} size={40} spin={500} />
					<span>{dice.who === match.me ? 'Você rolou' : `${first(match.players[dice.who].id)} rolou`}</span>
				</div>
			{:else}
			<ul class="log">
					{#each recent as e (e.seq)}<li class={e.kind} in:fly={{ y: 6, duration: motion(180) }}>{pretty(e.text)}</li>{/each}
				</ul>
			{/if}
			</div>

			<div class="side myside" style="--mat:url(/games/multiverso/mats/{mine.mat}.svg)">
				<div class="sidemain"><div class="rowbox" bind:clientHeight={boxH} bind:clientWidth={boxW}><div class="row">
					{#each mine.field as c, ci (c.uid)}
						<button
							class="slot mine"
							style="width:{slotW}px;height:{Math.round(slotW * 1.4)}px"
							class:ready={c.can_attack}
							class:picked={attacker === ci}
							class:target={aiming === 'own'}
							data-uid={c.uid}
							onpointerdown={(e) => {
								hold(c.card);
								startDrag(e, 'creature', ci, c.card);
							}}
							onpointerup={release}
							onpointerleave={release}
							onpointercancel={release}
							onclick={() => tap(() => (aiming === 'own' ? pickOwn(ci) : chooseAttacker(ci)))}
							aria-pressed={attacker === ci}
							aria-label={match.cards[c.card].name}
							out:shatter
						>
							<span class="slotseals"><Seals ids={match.cards[c.card].seals} max={slotW >= 110 ? 2 : 1} /></span>
							<Card card={match.cards[c.card]} width={slotW} atk={c.atk} hp={c.hp} dim={c.attacked || (c.sick && myTurn)} shine={attacker === ci} />
							{#if c.hidden}<span class="tag">Fingindo</span>{:else if c.silenced}<span class="tag">Silenciado</span>{:else if c.held}<span class="tag">Laçado</span>{:else if c.sick}<span class="tag">Chegou</span>{:else if c.attacked}<span class="tag">Atacou</span>{/if}{#if c.wanted}<span class="tag wanted">Procurado</span>{/if}
						</button>
					{/each}
					{#each Array(Math.max(0, match.slots - mine.field.length)) as _, i (i)}<span class="slot empty" style="width:{slotW}px;height:{Math.round(slotW * 1.4)}px" aria-hidden="true"></span>{/each}
				</div>
				</div>
				{@render supportRow(mine, true)}
				</div>
			</div>
		</section>

		<div class="dock">
		<!-- My life, my energy -->
		<section class="mybar">
			<span class="orb me" data-orb={match.me} style="--p:{share(mine) * 100}" aria-label="{mine.hp} pontos de vida">
				<b class="hpnum">{mine.hp}</b>
				{#each pops.filter((q) => q.player === match.me) as q (q.id)}
					<span class="pop" class:heal={q.delta > 0}>{q.delta > 0 ? '+' : ''}{q.delta}</span>
				{/each}
			</span>
			{#if match.quick}
				<span class="plays" aria-label="Você ainda pode jogar {mine.plays} cartas neste turno">
					{#each Array(2) as _, i (i)}<i class:on={i < mine.plays}></i>{/each}
					<b>{mine.plays === 1 ? '1 jogada' : `${mine.plays} jogadas`}</b>
				</span>
			{:else}
				<span class="energy" aria-label="Energia {mine.energy} de {mine.max_energy}">
					{#each Array(mine.max_energy) as _, i (i)}<i class:on={i < mine.energy}></i>{/each}
					<b>{mine.energy}/{mine.max_energy}</b>
				</span>
			{/if}
			<span class="piles"><span title="Cartas no baralho"><i class="deckicon"></i>{mine.deck}</span></span>
		</section>

		<!-- The hand, in a fan -->
		<section class="hand" aria-label="Sua mão" style="height:{Math.round(handW * 1.4) + 22}px">
			{#each match.hand as id, i (i + id)}
				{@const c = match.cards[id]}
				{@const mid = (handCount - 1) / 2}
				<button
					class="hcard"
					class:picked={selected === i}
					class:poor={match.quick ? mine.plays <= 0 : c.cost > mine.energy}
					style="margin-left:{i === 0 ? 0 : -overlap}px;--rot:{(i - mid) * 4}deg;--drop:{Math.abs(i - mid) ** 2 * 1.6}px;z-index:{selected === i ? 50 : i}"
					onpointerdown={(e) => {
						hold(id);
						startDrag(e, 'hand', i, id);
					}}
					onpointerup={release}
					onpointerleave={release}
					onpointercancel={release}
					onclick={() => tap(() => { aiming = false; selected = selected === i ? null : i; attacker = null; sound('tap'); })}
					aria-pressed={selected === i}
					in:fly={{ y: 40, duration: motion(300), delay: motion(50 * i), easing: cubicOut }}
				>
					<Card card={c} width={handW} shine={selected === i} />
				</button>
			{/each}
			{#if handCount === 0}<p class="small">Sua mão está vazia.</p>{/if}
		</section>

		{#if match.phase === 'play'}
			<div class="controls">
				<span class="clock" class:low={secondsLeft <= 8} style="--p:{clockShare * 100}" aria-label="{secondsLeft} segundos para jogar"><b>{secondsLeft}</b></span>
				{#if selectedCard && aiming}
					<button class="btn ghost" onclick={() => { aiming = false; ownPick = null; }}>Cancelar</button>
				{:else if selectedCard}
					<button class="btn primary" disabled={!canPlay || busy} onclick={playSelected}>
						{#if !myTurn}Espere a sua vez{:else if match.quick && mine.plays <= 0}Sem jogadas neste turno{:else if !match.quick && selectedCard.cost > mine.energy}Falta energia ({selectedCard.cost}){:else}Jogar {selectedCard.name}{match.quick ? '' : ` (${selectedCard.cost})`}{/if}
					</button>
				{:else if attacker !== null}
					{#if !match.quick}
						<button class="btn ghost" class:on={bet} disabled={mine.bet_used} onclick={() => (bet = !bet)} aria-pressed={bet}>
							{mine.bet_used ? 'Já apostou' : bet ? 'Apostando no dado' : 'Apostar no dado'}
						</button>
					{/if}
					<button class="btn ghost" onclick={() => (attacker = null)}>Cancelar</button>
				{:else}
					{#each mine.field as c, ci (c.uid)}
						{#if c.ability}
							<button class="btn ghost small" disabled={busy} onclick={() => send({ type: 'ability', from: ci })} aria-pressed={!c.off}>
								{match.cards[c.card].name.split(' ')[0]}: {c.off ? 'desligado' : 'ligado'}
							</button>
						{/if}
					{/each}
					<button class="btn primary" disabled={!myTurn || busy} onclick={() => send({ type: 'end' })}>Encerrar turno</button>
				{/if}
			</div>
			{#if aiming === 'own'}
				<p class="small center">{tapWord} numa criatura sua para ser o alvo.</p>
			{:else if aiming === 'player'}
				<p class="small center">{tapWord} no adversário que vai levar.</p>
			{:else if aiming === 'foe'}
				<p class="small center">{tapWord} na criatura inimiga que será o alvo. Em arena, {tapWord.toLowerCase()} antes no adversário para ver a mesa dele.</p>
			{:else if attacker !== null}
				<p class="small center">{tapWord} numa criatura do adversário, ou no botão para atacar o jogador.{bet ? ' A aposta rola 1D6: 4 ou mais dá +2 de ataque; senão -1.' : ''}</p>
			{/if}
		{/if}
		</div>
	{/if}

	{#if match.phase === 'over'}
		<section class="over" in:fly={{ y: 16, duration: motion(260) }}>
			<span class="kicker">{won ? 'Vitória!' : 'Fim de jogo'}</span>
			<h1>{match.winner ? (won ? (match.teams ? 'A sua dupla venceu' : 'Você venceu') : match.teams ? 'A outra dupla venceu' : `${first(match.winner)} venceu`) : 'Empate'}</h1>
			{#if isHost}
				<button class="btn primary block" onclick={stop}>Jogar de novo</button>
			{:else}
				<p class="small center">Esperando o host começar outra partida.</p>
			{/if}
			<button class="btn ghost block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
		</section>
	{/if}

	{#if error}<p class="error" role="alert" in:fly={{ y: 8, duration: motion(200) }}>{error}</p>{/if}

	{#if match.phase !== 'over'}
		<div class="footer">
			{#if isHost}
				{#if confirmStop}
					<span class="small">Encerrar para todo mundo?</span>
					<button class="btn ghost small" onclick={() => (confirmStop = false)}>Cancelar</button>
					<button class="btn primary small" onclick={stop}>Encerrar</button>
				{:else}
					<button class="link" onclick={() => (confirmStop = true)}>Encerrar partida</button>
				{/if}
			{/if}
		</div>
	{/if}

	{#if dice?.tense}
		<div class="bigdice tense" class:six={dice.value === 6} class:one={dice.value === 1} aria-hidden="true" in:scale={{ start: 0.4, duration: motion(260), easing: backOut }} out:fade={{ duration: motion(260) }}>
			<Dice6 value={dice.value} size={112} spin={1500} />
			<span>{dice.who === match.me ? 'Você rolou' : `${first(match.players[dice.who].id)} rolou`}{dice.value === 6 ? ' — seis!' : dice.value === 1 ? ' — um...' : ''}</span>
		</div>
	{/if}

	{#if special && match.cards[special.card]}
		<div class="special" role="presentation" onclick={() => (special = null)} transition:fade={{ duration: motion(200) }}>
			<img src="/games/multiverso/special/{special.card}.webp" alt="" onerror={(e) => ((e.currentTarget as HTMLElement).style.display = 'none')} />
			<span class="six">6!</span>
			<strong>{match.cards[special.card].name}</strong>
		</div>
	{/if}

	{#if histOpen}
		<div class="builder grave-view" role="dialog" aria-modal="true" aria-label="Histórico" use:dialog={() => (histOpen = false)} transition:fade={{ duration: motion(160) }}>
			<header>
				<strong>O que aconteceu</strong>
				<button class="pill" onclick={() => (histOpen = false)} aria-label="Fechar"><Icon name="close" size={18} /></button>
			</header>
			<ul class="history">
				{#each [...match.events].reverse() as e (e.seq)}<li class={e.kind}>{pretty(e.text)}</li>{/each}
			</ul>
		</div>
	{/if}

	{#if turnBanner}
		<div class="turnbanner" class:mine={turnBanner.mine} aria-hidden="true" in:fly={{ x: -240, duration: motion(260), easing: cubicOut }} out:fly={{ x: 240, duration: motion(260) }}>{turnBanner.text}</div>
	{/if}

	{#if flash && match.cards[flash.card]}
		<div class="flash" aria-hidden="true" in:scale={{ start: 0.5, duration: motion(260), easing: backOut }} out:fade={{ duration: motion(240) }}>
			<Card card={match.cards[flash.card]} width={168} shine />
			<span>{flash.label}</span>
		</div>
	{/if}

	{#if graveOf !== null && match.players[graveOf]}
		{@const gp = match.players[graveOf]}
		<div class="builder grave-view" role="dialog" aria-modal="true" aria-label="Cemitério" use:dialog={() => (graveOf = null)} transition:fade={{ duration: motion(160) }}>
			<header>
				<strong>{gp.index === match.me ? 'Seu cemitério' : 'Cemitério de ' + first(gp.id)} ({gp.graveyard.length})</strong>
				<button class="pill" onclick={() => (graveOf = null)} aria-label="Fechar"><Icon name="close" size={18} /></button>
			</header>
			<div class="bgrid">
				{#each [...gp.graveyard].reverse() as id, i (i)}
					<button class="gcard" onclick={() => (zoom = id)} aria-label={match.cards[id].name}>
						<Card card={match.cards[id]} width={166} />
					</button>
				{:else}
					<p class="small center">Nenhuma carta aqui ainda.</p>
				{/each}
			</div>
		</div>
	{/if}

	{#if viewDeck && deckCards.length}
		<DeckViewer
			cards={deckCards}
			title={match.collections?.find((c) => c.id === viewDeck)?.name ?? ''}
			{quick}
			chosen={mine.collection === viewDeck}
			onclose={() => (viewDeck = null)}
			onchoose={async () => {
				if (await send({ type: 'deck', collection: viewDeck })) viewDeck = null;
			}}
		/>
	{/if}

	{#if tutorial}
		<div class="tutorial" role="dialog" aria-modal="true" aria-label="Como jogar" use:dialog={closeTutorial} transition:fade={{ duration: motion(160) }}>
			<div class="tut-body" in:scale={{ start: 0.92, duration: motion(220), easing: cubicOut }}>
				{#each tutorialSteps as step, i (i)}
					{#if i === tutorialStep}
						<div class="tut-step" in:fly={{ x: 40, duration: motion(220) }}>
							<span class="tut-num">{i + 1}</span>
							<h2>{step.title}</h2>
							<p>{step.text}</p>
						</div>
					{/if}
				{/each}
				<div class="tut-dots" aria-hidden="true">
					{#each tutorialSteps as _, i (i)}<i class:on={i === tutorialStep}></i>{/each}
				</div>
				<div class="tut-actions">
					{#if tutorialStep < tutorialSteps.length - 1}
						<button class="btn ghost" onclick={closeTutorial}>Pular</button>
						<button class="btn primary" onclick={() => (tutorialStep += 1)}>Próximo</button>
					{:else}
						<button class="btn primary block" onclick={closeTutorial}>Entendi, vamos jogar!</button>
					{/if}
				</div>
			</div>
		</div>
	{/if}

	{#if banner && match.cards[banner]}
		<div class="legend" aria-hidden="true" in:scale={{ start: 0.6, duration: motion(260), easing: backOut }} out:fade={{ duration: motion(300) }}>
			<span>Lendária</span>
			<strong>{match.cards[banner].name}</strong>
		</div>
	{/if}

	{#if builder}
		<div class="builder" role="dialog" aria-modal="true" aria-label="Montar o deck" use:dialog={() => (builder = null)} transition:fade={{ duration: motion(160) }}>
			<header>
				<strong>Montar deck</strong>
				<span class="count" class:ok={builderTotal === deckSize}>{builderTotal}/{deckSize}</span>
				<button class="pill" onclick={() => (builder = null)} aria-label="Fechar"><Icon name="close" size={18} /></button>
			</header>
			<div class="bgrid">
				{#each builderCards as c (c.id)}
					{@const n = builder.counts[c.id] ?? 0}
					<div class="bitem" class:has={n > 0}>
						<Card card={c} width={104} dim={n === 0} />
						<div class="step">
							<button class="sbtn" disabled={n === 0} onclick={() => bump(c.id, -1, c.copies)} aria-label="Tirar uma cópia de {c.name}">−</button>
							<b>{n}</b>
							<button class="sbtn" disabled={n >= c.copies || builderTotal >= deckSize} onclick={() => bump(c.id, 1, c.copies)} aria-label="Pôr uma cópia de {c.name}">+</button>
						</div>
					</div>
				{/each}
			</div>
			<footer>
				<button class="btn ghost" onclick={() => (builder = null)}>Voltar</button>
				<button class="btn primary" disabled={builderTotal !== deckSize || busy} onclick={confirmBuilder}>
					{builderTotal === deckSize ? 'Usar este deck' : `Faltam ${deckSize - builderTotal}`}
				</button>
			</footer>
		</div>
	{/if}

	{#if drag && match.cards[drag.card]}
		<div class="dragghost" style="left:{drag.x}px;top:{drag.y}px" aria-hidden="true"><Card card={match.cards[drag.card]} width={96} shine /></div>
	{/if}

	{#if zoom && match.cards[zoom]}
		{@const z = match.cards[zoom]}
		<!-- a click anywhere closes it; the keyboard's Escape (and Android's back) come through the dialog action -->
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<div class="zoom" role="dialog" aria-modal="true" aria-label={z.name} tabindex="-1" onclick={() => (zoom = null)} use:dialog={() => (zoom = null)} transition:fade={{ duration: motion(160) }}>
			<div class="zoom-body" in:scale={{ start: 0.85, duration: motion(220), easing: cubicOut }}>
				<Card card={z} width={300} shine />
				<ul class="kw">
					{#each z.seals ?? [] as k (k)}<li><strong>{sealNames[k]}</strong> {sealHelp[k]}</li>{/each}
				</ul>
				<p class="small center">{mouse.current ? 'Clique ou aperte Esc para fechar' : 'Toque para fechar'}</p>
			</div>
		</div>
	{/if}
</div>

<Announcements {announcer} {people} />

<style>
	.mv {
		--gold: #ffd36e;
		--ruby: #ff6b6b;
		--sapphire: #6ad7ff;
		position: relative;
		overflow-x: clip;
		background:
			radial-gradient(100% 40% at 50% 0%, #2a3f7a66 0%, transparent 70%),
			radial-gradient(80% 50% at 50% 100%, #3a1f6a55 0%, transparent 70%),
			repeating-linear-gradient(45deg, #ffffff05 0 2px, transparent 2px 18px),
			linear-gradient(180deg, #080d1f, #0c1330 55%, #0f1738);
		color: #eaf0ff;
		min-height: 100dvh;
		max-width: 560px;
		margin: 0 auto;
		padding: calc(6px + var(--safe-top)) 10px calc(14px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 8px;
		user-select: none;
		-webkit-user-select: none;
		-webkit-touch-callout: none;
	}
	:global(body:has(.mv)) {
		background: #080d1f;
	}
	.bar {
		height: 42px;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.bar-actions {
		display: flex;
		gap: 6px;
	}
	.bar a {
		min-width: 44px;
		min-height: 44px;
		display: grid;
		place-items: center;
		color: inherit;
	}
	.pill {
		position: relative;
		min-width: 44px;
		min-height: 44px;
		display: grid;
		place-items: center;
		border-radius: 999px;
		border: 1px solid #2a4064;
		background: #0e1730aa;
		color: inherit;
	}
	.badge {
		position: absolute;
		top: 2px;
		right: 2px;
		background: var(--gold);
		color: #10182c;
		border-radius: 999px;
		font-size: 11px;
		font-weight: 700;
		padding: 1px 5px;
	}
	.title {
		margin: 0;
		text-align: center;
		font-family: var(--display);
		font-size: 36px;
		letter-spacing: 1px;
	}
	.small {
		margin: 0;
		font-size: 13px;
		color: #9fb3d6;
	}
	.center {
		text-align: center;
	}

	/* ---- picking a deck ---- */
	.decks {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.deck {
		position: relative;
		overflow: hidden;
		padding: 14px;
		border-radius: 18px;
		background: linear-gradient(160deg, color-mix(in srgb, var(--c2) 40%, #0c1330), #0c1330 75%);
		border: 2px solid color-mix(in srgb, var(--c1) 40%, #1a2a4a);
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.deck.chosen {
		border-color: var(--c1);
		box-shadow: 0 0 22px color-mix(in srgb, var(--c1) 45%, transparent);
	}
	.deck-cards {
		display: flex;
		justify-content: center;
		height: 146px;
		margin-bottom: 4px;
	}
	.tile {
		position: relative;
		width: 100px;
		height: 140px;
		overflow: hidden;
		border-radius: 10px;
		border: 3px solid var(--c1);
		margin: 0 -14px;
		transform: rotate(var(--r));
		box-shadow: 0 6px 12px #000a;
		background: #10182c;
	}
	.tile img {
		position: absolute;
		inset: 0;
		width: 100%;
		height: 100%;
		object-fit: cover;
		image-rendering: pixelated;
	}
	.deck h2 {
		margin: 0;
		font-family: var(--display);
		font-size: 30px;
		letter-spacing: 1px;
		color: var(--c1);
	}
	.deck p {
		margin: 0;
		font-size: 14px;
		color: #c8d6f0;
	}
	.who {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.who li {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 6px 10px;
		border-radius: 12px;
		background: #121c34;
	}
	.who em {
		margin-left: auto;
		font-style: normal;
		font-size: 13px;
		color: #9fb3d6;
	}
	.who li.ready em {
		color: #7be8a0;
		font-weight: 700;
	}

	/* ---- the top bar of the match ---- */
	.hud {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
	}
	.chip {
		padding: 5px 12px;
		border-radius: 999px;
		font-size: 12px;
		font-weight: 800;
		background: #16223ecc;
		color: #c8d6f0;
		box-shadow: inset 0 0 0 1px #2a4064;
	}
	.chip.turn.mine {
		background: linear-gradient(180deg, #ffe08a, var(--gold));
		color: #10182c;
		box-shadow: 0 0 12px #ffd36e88;
	}
	.clock {
		width: 38px;
		height: 38px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: conic-gradient(var(--sapphire) calc(var(--p) * 1%), #1a2848 0);
		position: relative;
	}
	.clock::before {
		content: '';
		position: absolute;
		inset: 4px;
		border-radius: 50%;
		background: #0c1330;
	}
	.clock b {
		position: relative;
		font-size: 14px;
		font-variant-numeric: tabular-nums;
	}
	.clock.low {
		background: conic-gradient(var(--ruby) calc(var(--p) * 1%), #2a1618 0);
		animation: tick 0.8s ease-in-out infinite;
	}
	@keyframes tick {
		50% {
			transform: scale(1.1);
		}
	}

	/* ---- the others ---- */
	.foes {
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: minmax(0, 1fr);
		gap: 6px;
	}
	.foe {
		display: flex;
		flex-direction: row;
		align-items: center;
		gap: 7px;
		padding: 4px 8px 4px 5px;
		border-radius: 12px;
		border: 2px solid transparent;
		background: linear-gradient(180deg, #14204099, #0c1330cc);
		color: inherit;
		font: inherit;
		min-width: 0;
		transition: border-color 0.2s, transform 0.2s;
	}
	.foe strong {
		font-size: 12px;
		text-align: left;
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.foe.turn {
		border-color: var(--gold);
		box-shadow: 0 0 14px #ffd36e55;
	}
	.foe.focus {
		background: linear-gradient(180deg, #1c2c58, #0f1a3c);
	}
	.foe.out {
		opacity: 0.35;
		filter: grayscale(1);
	}
	.foe.aim {
		border-color: var(--ruby);
	}
	/* a medallion: a ring that empties with the life, the face, and the number */
	.orb {
		position: relative;
		flex: none;
		width: 34px;
		height: 34px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		background: conic-gradient(var(--ruby) calc(var(--p) * 1%), #2a1618 0);
		box-shadow: 0 4px 10px #000a;
	}
	.orb::before {
		content: '';
		position: absolute;
		inset: 4px;
		border-radius: 50%;
		background: #0c1330;
	}
	.foes.many .orb {
		width: 30px;
		height: 30px;
	}
	.who2 {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		min-width: 0;
		line-height: 1.1;
	}
	.face {
		position: relative;
		line-height: 0;
		border-radius: 50%;
		overflow: hidden;
	}
	.hpnum {
		position: absolute;
		right: -7px;
		bottom: -5px;
		min-width: 22px;
		height: 22px;
		padding: 0 4px;
		box-sizing: border-box;
		display: grid;
		place-items: center;
		border-radius: 999px;
		font-size: 13px;
		font-weight: 900;
		background: linear-gradient(180deg, #ff8a7a, #c8283a);
		box-shadow: 0 0 0 2px #0c1330;
		color: #fff;
	}
	.crown {
		position: absolute;
		left: 50%;
		top: -12px;
		translate: -50% 0;
		font-size: 20px;
		color: var(--gold);
		text-shadow: 0 0 8px #ffd36e, 0 2px 0 #000;
	}
	.pop {
		position: absolute;
		left: 50%;
		top: -6px;
		translate: -50% 0;
		font-size: 22px;
		font-weight: 900;
		color: var(--ruby);
		text-shadow: 0 2px 0 #000, 0 0 8px #000;
		animation: rise 1.4s ease-out forwards;
		pointer-events: none;
		z-index: 5;
	}
	.pop.heal {
		color: #7be8a0;
	}
	@keyframes rise {
		0% {
			opacity: 0;
			transform: translateY(8px) scale(0.7);
		}
		20% {
			opacity: 1;
			transform: translateY(-4px) scale(1.2);
		}
		100% {
			opacity: 0;
			transform: translateY(-34px) scale(1);
		}
	}
	.stats {
		display: flex;
		flex-wrap: wrap;
		justify-content: flex-start;
		gap: 2px 6px;
		font-size: 10px;
		font-weight: 700;
		color: #b9c9e8;
	}
	.stats i {
		display: inline-block;
		width: 9px;
		height: 11px;
		margin-right: 3px;
		vertical-align: -1px;
		border-radius: 2px;
	}
	.gemcount i {
		background: var(--sapphire);
		transform: skewX(-12deg);
		box-shadow: 0 0 5px var(--sapphire);
	}
	.cardcount i {
		background: #d9c9a8;
		border: 1px solid #5a4a2a;
	}
	.trapcount i {
		background: #5ad7c8;
		border: 1px solid #1f6a6a;
	}
	.minis {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 3px;
		min-height: 14px;
	}
	.mini {
		font-style: normal;
		font-size: 10px;
		font-weight: 900;
		padding: 0 5px;
		border-radius: 4px;
		background: #243456;
		color: #ffe9b0;
	}

	/* ---- the table: the felt where the creatures stand ---- */
	.table {
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 8px 6px;
		border-radius: 18px;
		background:
			radial-gradient(90% 60% at 50% 50%, #1d3a6a99, transparent 70%),
			linear-gradient(180deg, #0f1c3e, #0a1330);
		box-shadow: inset 0 0 0 2px #1e3260, inset 0 0 30px #00000088;
	}
	/* the playmat of each deck is the floor of its side: replace the files in static/games/multiverso/mats to change them */
	.side {
		display: flex;
		flex-direction: column;
		gap: 6px;
		padding: 10px 6px 4px;
		border-radius: 14px;
		background:
			linear-gradient(180deg, #0a1330b0, #0a133080 50%, #0a1330b0),
			var(--mat, none) center / 100% 100% no-repeat,
			#0a1330;
		image-rendering: pixelated;
		box-shadow: inset 0 0 0 2px #00000099, inset 0 0 0 3px #ffffff1a;
	}
	.row {
		display: flex;
		gap: 6px;
		justify-content: center;
		padding-bottom: 8px;
	}
	.foeside .row {
		gap: 5px;
		padding-bottom: 2px;
	}
	.foeside .slot,
	.foeside .slot.empty {
		width: 66px;
		height: 93px;
	}
	.foeside {
		padding-top: 6px;
	}
	.isquick .foeside .slot,
	.isquick .foeside .slot.empty {
		width: 76px;
		height: 107px;
	}
	.slot {
		position: relative;
		width: 82px;
		height: 115px;
		padding: 0;
		border: 2px solid transparent;
		border-radius: 12px;
		background: none;
		flex: none;
		transition: transform 0.15s, border-color 0.15s, box-shadow 0.15s;
	}
	.support {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		padding: 0 2px 2px;
	}
	.grave {
		display: flex;
		align-items: center;
		gap: 6px;
		min-height: 44px;
		padding: 2px 8px 2px 4px;
		border-radius: 10px;
		border: 1px solid #ffffff22;
		background: #0009;
		color: #c8d6f0;
		font: inherit;
	}
	.pile {
		position: relative;
		width: 32px;
		height: 45px;
		display: block;
		border-radius: 5px;
		line-height: 0;
	}
	.pile .nopile {
		display: block;
		width: 100%;
		height: 100%;
		border-radius: 5px;
		border: 1px dashed #4a5f88;
	}
	.gtext {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		line-height: 1.05;
	}
	.gtext b {
		font-size: 15px;
	}
	.gtext em {
		font-style: normal;
		font-size: 9px;
		opacity: 0.75;
		letter-spacing: 0.4px;
	}
	.rslots {
		display: flex;
		gap: 6px;
	}
	.rslot {
		position: relative;
		width: 34px;
		height: 48px;
		padding: 0;
		border-radius: 6px;
		display: grid;
		place-items: center;
		line-height: 0;
		overflow: hidden;
		background: none;
		border: 0;
	}
	.rslot.set {
		box-shadow: 0 0 0 2px #ffcf4a, 0 0 10px #ffcf4a88;
	}
	button.rslot.set {
		min-width: 44px;
		width: 44px;
		height: 48px;
		overflow: visible;
	}
	.rslot.empty {
		border: 1px dashed #28406e;
		color: #4a5f88;
		font-size: 11px;
		font-weight: 800;
		line-height: 1;
	}
	.bigdice {
		position: fixed;
		left: 50%;
		top: 42%;
		translate: -50% -50%;
		z-index: 230;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 8px;
		padding: 18px 26px 14px;
		border-radius: 20px;
		background: #070b1ad9;
		box-shadow: 0 0 0 2px #ffffff22, 0 18px 40px #000a;
		font-weight: 800;
		pointer-events: none;
	}
	.bigdice.tense {
		box-shadow: 0 0 0 3px #ff5a5a, 0 0 60px #ff2a2a99;
		animation: heartbeat 0.9s ease-in-out infinite;
	}
	@keyframes heartbeat {
		50% {
			transform: scale(1.05);
		}
	}
	.special {
		position: fixed;
		inset: 0;
		z-index: 260;
		display: grid;
		place-content: center;
		justify-items: center;
		gap: 6px;
		background: radial-gradient(70% 55% at 50% 45%, #1b0a3acc, #000000e6);
		pointer-events: none;
		animation: specialFlash 0.6s ease-out;
	}
	.special img {
		width: min(78vw, 340px);
		border-radius: 16px;
		image-rendering: pixelated;
		box-shadow: 0 0 0 3px #ffd24a, 0 0 60px #ffd24acc;
		animation: specialIn 0.7s cubic-bezier(0.2, 0.9, 0.3, 1.2) both, specialPulse 0.5s 0.7s ease-in-out 3;
	}
	.special .six {
		font-family: var(--display);
		font-size: 76px;
		line-height: 1;
		color: #ffd24a;
		text-shadow: 0 0 24px #ffd24a, 0 5px 0 #000;
		animation: specialIn 0.5s 0.25s cubic-bezier(0.2, 0.9, 0.3, 1.4) both;
	}
	.special strong {
		font-family: var(--display);
		font-size: 24px;
		letter-spacing: 2px;
		text-transform: uppercase;
		color: #fff;
		text-shadow: 0 3px 0 #000;
	}
	@keyframes specialFlash {
		0% {
			background: #ffffff;
		}
	}
	@keyframes specialIn {
		0% {
			transform: scale(0.4) rotate(-6deg);
			opacity: 0;
			filter: brightness(3);
		}
		100% {
			transform: scale(1) rotate(0);
			opacity: 1;
			filter: brightness(1);
		}
	}
	@keyframes specialPulse {
		50% {
			transform: scale(1.04);
			filter: brightness(1.25);
		}
	}
	.midline[role='button'] {
		cursor: pointer;
	}
	.history {
		flex: 1;
		overflow-y: auto;
		margin: 0;
		padding: 8px 16px 24px;
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.history li {
		padding: 8px 10px;
		border-radius: 8px;
		background: #ffffff0d;
		font-size: 14px;
		line-height: 1.3;
	}
	.history li.damage,
	.history li.die,
	.history li.out {
		color: #ff9a9a;
	}
	.history li.heal {
		color: #7be8a0;
	}
	.history li.roll,
	.history li.special {
		color: #ffd24a;
	}
	.bigdice.six {
		box-shadow: 0 0 0 3px #ffd24a, 0 0 40px #ffd24acc;
	}
	.bigdice.six span {
		color: #ffd24a;
	}
	.bigdice.one {
		box-shadow: 0 0 0 3px #ff5a5a88;
		animation: quake 0.5s 0.7s;
	}
	.turnbanner {
		position: fixed;
		left: 0;
		right: 0;
		top: 34%;
		z-index: 220;
		padding: 12px 0;
		text-align: center;
		font-family: var(--display);
		font-size: 34px;
		letter-spacing: 3px;
		text-transform: uppercase;
		color: #fff;
		background: linear-gradient(90deg, transparent, #16223ee6 20%, #16223ee6 80%, transparent);
		text-shadow: 0 3px 0 #000;
		pointer-events: none;
	}
	.turnbanner.mine {
		color: #10182c;
		background: linear-gradient(90deg, transparent, #ffd24af0 20%, #ffd24af0 80%, transparent);
		text-shadow: none;
	}
	.flash {
		position: fixed;
		left: 50%;
		top: 44%;
		translate: -50% -50%;
		z-index: 240;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 10px;
		pointer-events: none;
		filter: drop-shadow(0 16px 26px #000c);
	}
	.flash span {
		padding: 4px 16px;
		border-radius: 999px;
		background: #000c;
		font-weight: 900;
		font-size: 15px;
		color: #ffd24a;
	}
	.grave-view .bgrid {
		grid-template-columns: repeat(2, 1fr);
		gap: 16px 10px;
	}
	.gcard {
		background: none;
		border: 0;
		padding: 0;
		line-height: 0;
	}
	.slot.ready:not(.picked) {
		animation: ready 1.6s ease-in-out infinite;
	}
	@keyframes ready {
		50% {
			box-shadow: 0 0 20px #7be8a0aa;
		}
	}
	.offer {
		display: flex;
		justify-content: center;
		gap: 8px;
		margin: 10px 0 6px;
	}
	.offercard {
		background: none;
		border: 0;
		padding: 0;
		line-height: 0;
		border-radius: 14px;
		transition: transform 0.15s;
	}
	.offercard:active {
		transform: scale(0.96);
	}
	.picked {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 6px;
		margin-bottom: 8px;
	}
	.pchip {
		padding: 4px 10px;
		border-radius: 999px;
		font-size: 11px;
		font-weight: 700;
		background: #16223e;
		color: #c8d6f0;
		box-shadow: inset 0 0 0 1px #2a4064;
	}
	.plays {
		display: flex;
		align-items: center;
		gap: 6px;
		font-weight: 800;
		font-size: 14px;
		color: #c8d6f0;
	}
	.plays i {
		display: block;
		width: 22px;
		height: 30px;
		border-radius: 5px;
		border: 2px solid #ffd24a66;
		background: transparent;
	}
	.plays i.on {
		background: linear-gradient(180deg, #ffe08a, #e0a82e);
		border-color: #ffd24a;
		box-shadow: 0 0 10px #ffd24a88;
	}
	.tutorial {
		position: fixed;
		inset: 0;
		z-index: 280;
		display: grid;
		place-items: center;
		padding: 18px;
		background: #050814e6;
		backdrop-filter: blur(6px);
	}
	.tut-body {
		width: min(100%, 360px);
		padding: 22px 20px 18px;
		border-radius: 22px;
		background: linear-gradient(180deg, #16223e, #0d1530);
		box-shadow: 0 0 0 2px #2a4064, 0 24px 60px #000c;
		display: grid;
		gap: 16px;
		text-align: center;
	}
	.tut-num {
		display: inline-grid;
		place-items: center;
		width: 64px;
		height: 64px;
		border-radius: 50%;
		font-family: var(--display);
		font-size: 38px;
		color: #10182c;
		background: linear-gradient(180deg, #ffe08a, #e0a82e);
		box-shadow: 0 0 22px #ffd24a88;
	}
	.tut-step h2 {
		margin: 12px 0 6px;
		font-family: var(--display);
		font-size: 26px;
		letter-spacing: 1px;
	}
	.tut-step p {
		margin: 0;
		font-size: 16px;
		line-height: 1.4;
		color: #c8d6f0;
	}
	.tut-dots {
		display: flex;
		justify-content: center;
		gap: 8px;
	}
	.tut-dots i {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: #2a4064;
	}
	.tut-dots i.on {
		background: #ffd24a;
	}
	.tut-actions {
		display: flex;
		gap: 10px;
	}
	.tut-actions .btn {
		flex: 1;
	}
	/* ---- the play screen fits the phone: no scrolling up and down ---- */
	.mv.playing {
		height: 100dvh;
		min-height: 0;
		overflow: hidden;
	}
	.mv.playing .table {
		flex: 1 1 0;
		min-height: 0;
	}
	.mv.playing .side {
		flex: 1 1 0;
		min-height: 0;
		padding: 4px 6px 2px;
		gap: 2px;
	}
	.rowbox {
		flex: 1 1 0;
		min-height: 0;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.rowbox .row,
	.foeside .rowbox .row {
		padding-bottom: 18px;
	}
	.mv.playing .midline {
		min-height: 36px;
	}
	.mv.playing .hand {
		min-height: 0;
		padding: 4px 8px 0;
		flex: none;
	}
	.slotseals {
		position: absolute;
		left: -6px;
		right: -6px;
		bottom: -17px;
		display: flex;
		justify-content: center;
		pointer-events: none;
	}
	.footer {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 10px;
		min-height: 44px;
	}
	.footer .link {
		min-height: 40px;
	}
	.footer .btn.small {
		min-height: 40px;
		padding: 0 12px;
	}
	.mv .special,
	.mv .legend {
		pointer-events: auto;
		cursor: pointer;
	}

	/* the log is two short lines and never covers the cards */
	.mv.playing .midline {
		flex: none;
		height: 40px;
		min-height: 0;
		overflow: hidden;
	}
	.mv.playing .log li {
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.mv.playing .log li:nth-last-child(n + 3) {
		display: none;
	}
	.dock {
		display: contents;
	}
	/* wide screens and phones on their side: the table on the left, and on the right
	   everything you touch (life, plays, hand, buttons) */
	@media (min-width: 820px) {
		.mv.playing {
			max-width: 1120px;
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(300px, 390px);
			grid-template-rows: auto auto auto minmax(0, 1fr) auto;
			gap: 8px 18px;
		}
		.mv.playing > .bar {
			grid-column: 1 / -1;
			grid-row: 1;
		}
		.mv.playing > .hud {
			grid-column: 1;
			grid-row: 2;
		}
		.mv.playing > .foes {
			grid-column: 1;
			grid-row: 3;
		}
		.mv.playing > .table {
			grid-column: 1;
			grid-row: 4 / 6;
		}
		.mv.playing > .dock {
			grid-column: 2;
			grid-row: 2 / 5;
			display: flex;
			flex-direction: column;
			justify-content: flex-end;
			gap: 10px;
			min-height: 0;
		}
		.mv.playing > .footer {
			grid-column: 2;
			grid-row: 5;
		}
		.mv.playing > .error {
			grid-column: 1 / -1;
		}
	}
	/* ---- the deck carousel ---- */
	.carousel {
		position: relative; /* the decks' offsetLeft counts from here */
		display: flex;
		gap: 12px;
		overflow-x: auto;
		scroll-snap-type: x mandatory;
		scrollbar-width: none;
		padding: 2px 0 6px;
	}
	.carousel::-webkit-scrollbar {
		display: none;
	}
	.carousel .deck {
		flex: 0 0 100%;
		scroll-snap-align: center;
		box-sizing: border-box;
	}
	.dots {
		display: flex;
		justify-content: center;
		align-items: center;
	}
	.dot {
		width: 44px;
		height: 44px;
		display: grid;
		place-items: center;
		padding: 0;
		border: 0;
		background: none;
		cursor: pointer;
	}
	.dot i {
		width: 10px;
		height: 10px;
		border-radius: 50%;
		background: #2a4064;
		transition: background 0.2s;
	}
	.dot.on i {
		background: #ffd24a;
	}
	.arrow {
		width: 44px;
		height: 44px;
		margin: 0 6px;
		display: grid;
		place-items: center;
		border-radius: 999px;
		border: 1px solid #2a4064;
		background: #0e1730aa;
		color: inherit;
		cursor: pointer;
	}
	.arrow:disabled {
		opacity: 0.35;
		cursor: default;
	}
	@media (hover: hover) and (pointer: fine) {
		.dot:hover:not(.on) i {
			background: #4a6894;
		}
		.arrow:hover:not(:disabled) {
			background: #1a2848;
			border-color: #3c5a8a;
		}
	}
	/* computers and big tablets: the collections side by side, nothing to swipe */
	@media (min-width: 900px) {
		.mv.picking {
			max-width: 1120px;
		}
		.carousel {
			display: grid;
			grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
			overflow: visible;
		}
		.carousel .deck .two {
			margin-top: auto;
		}
		.dots {
			display: none;
		}
		.picking .mats {
			grid-template-columns: repeat(4, 1fr);
		}
		.picking .who {
			display: grid;
			grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
		}
	}
	.zoom-body .kw li {
		margin-bottom: 4px;
	}
	.sidemain {
		flex: 1 1 0;
		min-height: 0;
		display: flex;
		align-items: stretch;
		gap: 6px;
	}
	.sidemain .rowbox {
		align-self: stretch;
		height: auto;
	}
	.sidemain .support {
		align-self: center;
	}
	.mv.playing .support {
		flex: none;
		flex-direction: column;
		justify-content: center;
		width: 50px;
		gap: 5px;
		padding: 0;
	}
	.mv.playing .grave {
		flex-direction: column;
		gap: 1px;
		min-height: 0;
		padding: 3px 2px;
		width: 100%;
		justify-content: center;
	}
	.mv.playing .gtext em {
		display: none;
	}
	.mv.playing .gtext {
		align-items: center;
	}
	.mv.playing .rslots {
		justify-content: center;
		flex-wrap: wrap;
		gap: 4px;
	}
	.mv.playing .rslot {
		width: 26px;
		height: 36px;
	}
	.mv.playing button.rslot.set {
		width: 34px;
		height: 38px;
	}
	/* short phones: the side column keeps only the counts */
	@media (max-height: 760px) {
		.mv.playing .support {
			width: 40px;
			gap: 3px;
		}
		.mv.playing .pile,
		.mv.playing .rslot.empty {
			display: none;
		}
		.mv.playing .gtext em {
			display: block;
			font-size: 8px;
		}
		.mv.playing .grave {
			min-height: 36px;
		}
		.mv.playing .hud {
			gap: 6px;
		}
		.mv.playing {
			gap: 5px;
		}
	}
	.controls .clock {
		flex: none;
		align-self: center;
	}
	.slot.target {
		outline: 3px solid #ffd24a;
		border-radius: 10px;
		box-shadow: 0 0 16px #ffd24acc;
		animation: aimpulse 0.9s ease-in-out infinite;
	}
	@keyframes aimpulse {
		50% {
			box-shadow: 0 0 6px #ffd24a66;
		}
	}
	.table.dropping {
		outline: 2px dashed #3fe6ff99;
		outline-offset: -4px;
		border-radius: 14px;
	}
	.hcard,
	.slot.mine.ready {
		touch-action: none;
		user-select: none;
	}
	.dragghost {
		position: fixed;
		z-index: 300;
		transform: translate(-50%, -60%) rotate(4deg);
		pointer-events: none;
		filter: drop-shadow(0 12px 18px #000c);
	}
	.subtitle {
		margin: 10px 0 0;
		text-align: center;
		font-size: 14px;
		letter-spacing: 0.4px;
	}
	.mats {
		display: grid;
		grid-template-columns: repeat(2, 1fr);
		gap: 8px;
		margin: 8px 0;
	}
	.mat {
		height: 64px;
		border-radius: 12px;
		border: 2px solid #ffffff22;
		background: var(--mat) center/cover, #0d0a1e;
		display: flex;
		align-items: flex-end;
		padding: 0;
		overflow: hidden;
		color: #fff;
		cursor: pointer;
	}
	.mat span {
		width: 100%;
		padding: 4px 8px;
		font-size: 12px;
		font-weight: 700;
		text-align: left;
		background: linear-gradient(transparent, #000b);
	}
	.mat.on {
		border-color: #3fe6ff;
		box-shadow: 0 0 12px #3fe6ff88;
	}
	.ally {
		margin-left: 4px;
		font-style: normal;
		font-size: 10px;
		color: #3fe6ff;
	}
	.cpop {
		position: absolute;
		left: 50%;
		top: 30%;
		translate: -50% 0;
		font-size: 30px;
		font-weight: 900;
		color: #ff5a5a;
		text-shadow: 0 3px 0 #000, 0 0 12px #000;
		pointer-events: none;
		z-index: 9;
		animation: rise 1s ease-out forwards;
	}
	.mv.quake {
		animation: quake 0.42s ease-out;
	}
	@keyframes quake {
		20% {
			transform: translate(-4px, 3px);
		}
		40% {
			transform: translate(4px, -3px);
		}
		60% {
			transform: translate(-3px, 2px);
		}
		80% {
			transform: translate(2px, -1px);
		}
	}
	.tag.wanted {
		top: auto;
		bottom: 18px;
		background: #7a1f12;
		color: #ffd9a0;
	}
	.legend {
		position: fixed;
		inset: 0;
		z-index: 250;
		display: grid;
		place-content: center;
		justify-items: center;
		gap: 6px;
		pointer-events: none;
		background: radial-gradient(70% 40% at 50% 50%, #ffd24a55, transparent 70%);
		text-align: center;
	}
	.legend span {
		font-size: 14px;
		letter-spacing: 6px;
		text-transform: uppercase;
		font-weight: 800;
		color: #ffd24a;
	}
	.legend strong {
		font-family: var(--display);
		font-size: 38px;
		line-height: 1;
		color: #fff;
		text-shadow: 0 0 22px #ffd24a, 0 4px 0 #000;
		padding: 0 16px;
	}
	.builder {
		position: fixed;
		inset: 0;
		z-index: 200;
		display: flex;
		flex-direction: column;
		background: #070b1aee;
		backdrop-filter: blur(6px);
	}
	.builder header,
	.builder footer {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 10px 14px;
	}
	.builder header strong {
		flex: 1;
		font-size: 18px;
	}
	.count {
		font-weight: 900;
		font-size: 18px;
		color: #ffb0a0;
	}
	.count.ok {
		color: #7be8a0;
	}
	.bgrid {
		flex: 1;
		overflow-y: auto;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(112px, 1fr));
		gap: 14px 8px;
		padding: 8px 12px 20px;
		justify-items: center;
	}
	.bitem {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
	}
	.step {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.step b {
		min-width: 18px;
		text-align: center;
		font-size: 18px;
	}
	.sbtn {
		width: 44px;
		height: 44px;
		border-radius: 12px;
		border: 2px solid #ffffff33;
		background: #16223e;
		color: #fff;
		font-size: 24px;
		font-weight: 900;
	}
	.sbtn:disabled {
		opacity: 0.3;
	}
	.builder footer {
		justify-content: space-between;
	}
	.builder footer .btn {
		flex: 1;
	}
	.slot.empty {
		border: 2px dashed #28406e;
		background: radial-gradient(circle at 50% 40%, #16264c, #0a1228);
		box-shadow: inset 0 2px 8px #000a;
	}
	.slot.aim:not(:disabled) {
		border-color: var(--ruby);
		animation: pulse 1s ease-in-out infinite;
	}
	.slot.mine.ready {
		border-color: #7be8a0;
		box-shadow: 0 0 12px #7be8a066;
	}
	.slot.mine.picked {
		border-color: var(--gold);
		transform: translateY(-8px);
		box-shadow: 0 0 18px #ffd36e99;
	}
	.kws {
		position: absolute;
		left: 50%;
		bottom: -9px;
		translate: -50% 0;
		padding: 1px 7px;
		border-radius: 999px;
		font-size: 9px;
		font-weight: 800;
		background: #000d;
		color: #ffe9b0;
		white-space: nowrap;
		z-index: 2;
	}
	.tag {
		position: absolute;
		left: 50%;
		top: 36px;
		translate: -50% 0;
		padding: 1px 7px;
		border-radius: 999px;
		font-size: 9px;
		font-weight: 800;
		background: #000c;
		color: #fff1d6;
		white-space: nowrap;
	}
	@keyframes pulse {
		50% {
			box-shadow: 0 0 14px #ff6b6bcc;
		}
	}
	.hintline {
		padding: 22px 0;
	}
	.midline {
		position: relative;
		min-height: 44px;
		display: flex;
		align-items: center;
		justify-content: center;
		border-block: 1px solid #ffffff14;
		background: linear-gradient(90deg, transparent, #ffffff0a, transparent);
	}
	.dice {
		display: flex;
		align-items: center;
		gap: 12px;
		font-size: 13px;
		font-weight: 800;
	}
	.log {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 1px;
		width: 100%;
		font-size: 12px;
		text-align: center;
		color: #8fa3c8;
	}
	.log li:last-child {
		color: #eaf0ff;
		font-weight: 700;
	}
	.log li.roll {
		color: var(--gold);
	}
	.log li.damage,
	.log li.die,
	.log li.out {
		color: #ff9b9b;
	}
	.log li.heal {
		color: #9be8b3;
	}
	.traps {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 5px;
	}
	.trap {
		padding: 3px 10px;
		border-radius: 8px;
		font-size: 11px;
		border: 1px solid #3a9a9a;
		background: linear-gradient(180deg, #14444e, #0c2a32);
		color: #bff5ff;
		font-family: inherit;
	}
	.trap.empty {
		border: 1px dashed #28406e;
		background: transparent;
		color: #4a5f88;
	}

	/* ---- my life and energy ---- */
	.mybar {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 0 4px;
	}
	.orb.me {
		width: 58px;
		height: 58px;
		flex: none;
	}
	.orb.me .hpnum {
		position: relative;
		right: auto;
		bottom: auto;
		min-width: 0;
		height: auto;
		background: none;
		box-shadow: none;
		font-size: 22px;
		text-shadow: 0 2px 0 #000;
	}
	.energy {
		flex: 1;
		display: flex;
		align-items: center;
		gap: 3px;
		flex-wrap: wrap;
	}
	.energy i {
		width: 14px;
		height: 22px;
		clip-path: polygon(50% 0, 100% 30%, 100% 70%, 50% 100%, 0 70%, 0 30%);
		background: #1a2848;
	}
	.energy i.on {
		background: linear-gradient(160deg, #e4fbff, var(--sapphire) 45%, #1f6aff);
		filter: drop-shadow(0 0 4px #6ad7ffcc);
	}
	.energy b {
		margin-left: 6px;
		font-size: 14px;
	}
	.piles {
		display: flex;
		gap: 8px;
		font-size: 12px;
		font-weight: 700;
		color: #9fb3d6;
	}
	.deckicon {
		display: inline-block;
		width: 12px;
		height: 16px;
		margin-right: 4px;
		vertical-align: -3px;
		border-radius: 2px;
		background: #5a6678;
		box-shadow: 2px 2px 0 #3a4658;
	}

	/* ---- the hand, in a fan ---- */
	.hand {
		display: flex;
		justify-content: center;
		padding: 18px 8px 6px;
		min-height: 150px;
	}
	.hcard {
		flex: none;
		padding: 0;
		border: 0;
		background: none;
		border-radius: 12px;
		transform: translateY(var(--drop)) rotate(var(--rot));
		transform-origin: 50% 120%;
		transition: transform 0.2s, filter 0.2s;
	}
	.hcard.picked {
		transform: translateY(-26px) scale(1.14);
		filter: drop-shadow(0 0 12px var(--gold));
	}
	.hcard.poor {
		filter: saturate(0.5) brightness(0.8);
	}
	.controls {
		display: flex;
		gap: 8px;
	}
	.controls .btn {
		flex: 1;
	}
	.btn {
		min-height: 50px;
		padding: 0 16px;
		border-radius: 14px;
		border: 1px solid transparent;
		font: inherit;
		font-weight: 800;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		transition: transform 0.12s, opacity 0.2s;
	}
	.btn:active:not(:disabled) {
		transform: scale(0.97);
	}
	.btn:disabled {
		opacity: 0.5;
	}
	.btn.primary {
		background: linear-gradient(180deg, #ffe9a0, var(--gold) 55%, #e0a93a);
		color: #10182c;
		box-shadow: 0 4px 0 #8a6a1a, 0 8px 18px #ffd36e33;
	}
	.btn.hit {
		background: linear-gradient(180deg, #ff8a7a, #e0483a);
		color: #fff;
		box-shadow: 0 4px 0 #8a1a1a;
	}
	.btn.ghost {
		border-color: #2a4064;
		background: #0e1730aa;
		color: inherit;
	}
	.btn.ghost.on {
		background: #243456;
		border-color: var(--gold);
	}
	.block {
		width: 100%;
	}
	.two {
		display: flex;
		gap: 8px;
	}
	.two .btn {
		flex: 1;
	}
	.link {
		align-self: center;
		min-height: 44px;
		background: none;
		border: 0;
		color: #9fb3d6;
		text-decoration: underline;
		font: inherit;
	}
	.error {
		margin: 0;
		color: #ff9b9b;
		font-size: 14px;
		text-align: center;
	}
	.over {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding: 18px;
		border-radius: 18px;
		background: linear-gradient(160deg, #1a2a58, #0c1330);
		border: 2px solid var(--gold);
		box-shadow: 0 0 26px #ffd36e44;
	}
	.over h1 {
		margin: 0;
		font-family: var(--display);
		font-size: 46px;
		line-height: 0.95;
	}
	.kicker {
		font-size: 12px;
		font-weight: 800;
		letter-spacing: 2px;
		text-transform: uppercase;
		color: var(--gold);
	}
	.zoom {
		position: fixed;
		inset: 0;
		z-index: 300; /* above the graveyard, the history and the deck builder */
		background: #000d;
		display: grid;
		place-items: center;
		padding: 16px;
		overflow-y: auto;
	}
	.zoom-body {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		padding-block: 14px;
	}
	.kw {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 4px;
		max-width: 300px;
		font-size: 13px;
		color: #c8d6f0;
	}
	.kw strong {
		color: var(--gold);
	}
</style>
