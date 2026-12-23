<script lang="ts">
	// A CardVerse match. Everything shown comes from the server's view for this player;
	// this file never decides a rule or rolls a die. You see your own hand and your own
	// face-down reactions, and only how many of each the others have.
	//
	// Playing: tap a card in your hand and press "Jogar". To attack, tap one of your creatures,
	// then a creature of theirs (or the button to hit the player). Hold any card to read it.
	//
	// The server sends how the table ended up plus the events that led there. The screen shows
	// them in order (the card, the die, the blow, what it did), moving its own copy of the table
	// one event at a time, and then takes the server's.
	import { onDestroy, setContext, tick, untrack } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { fade, fly, scale } from 'svelte/transition';
	import { cubicOut, backOut } from 'svelte/easing';
	import Title from './Title.svelte';
	import Card from './Card.svelte';
	import TableCard from './TableCard.svelte';
	import Dice6 from './Dice6.svelte';
	import SpaceArt from './SpaceArt.svelte';
	import { feel, haptic, ms, reducedMotion, saveFeel, sound } from '$lib/feel.svelte';
	import { dialog } from '$lib/dialog';
	import { burst, centerOf, confetti, floatUp, ring, streak } from './fx';
	import { cardSfx, sfx } from './sfx';
	import { api, ApiError, type Room } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Announcements from '$lib/components/Announcements.svelte';
	import Seals from './Seals.svelte';
	import DeckViewer from './DeckViewer.svelte';
	import { Announcer } from '$lib/announcer.svelte';
	import { abilityNames, palette, sealHelp, sealNames, type CardInfo, type CreatureView, type GameEvent, type MatchView, type PlayerView } from './types';

	let {
		room,
		match: live,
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

	// The table on the screen: the server's (live) once everything that happened was shown.
	let match = $state.raw<MatchView>(untrack(() => live));

	const motion = (n: number) => ms(n);
	const quick = $derived(!!match.quick);
	// The play screen fits the phone: the table takes what is left, and the cards of both sides
	// and of the hand are sized from the room they have.
	let vh = $state(800);
	let vw = $state(390);
	let boxH = $state(0);
	let boxW = $state(0);
	// The table on the left and what you touch on the right: computers, big tablets and phones
	// on their side. The same query as in the styles.
	const wideScreen = new MediaQuery('(min-width: 820px), (min-width: 560px) and (max-height: 480px)');
	const wide = $derived(wideScreen.current);
	// A short screen (an iPhone SE in Safari has 549 px) keeps the turn in the header.
	const short = $derived(vh <= 640);
	// The seals under a creature only when there is room for them.
	const sealRoom = $derived(boxH >= 118 ? 18 : 0);
	// How big a creature is on the table: like a card when there is height, wider when there isn't.
	const tile = $derived.by(() => {
		if (match.phase === 'over') return { w: 76, h: 88 };
		const maxW = Math.max(46, Math.min(Math.floor((boxW - 6 * (match.slots - 1)) / match.slots) - 2, wide ? 150 : 124));
		const h = Math.max(56, Math.min(boxH - 6 - sealRoom, maxW * 1.4));
		const w = Math.min(maxW, Math.max(h / 1.4, Math.min(h, 84)));
		return { w: Math.floor(w), h: Math.floor(Math.min(h, w * 1.4)) };
	});
	const compact = $derived(tile.w < 120);
	const handW = $derived(wide ? Math.max(54, Math.min(Math.floor(vh * 0.15), 120)) : Math.max(54, Math.min(Math.floor(vh * 0.095), 110)));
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
	// Only what is really in the deck: the quick game leaves some cards of a collection out.
	const deckCards = $derived.by(() => {
		const preset = match.collections?.find((c) => c.id === viewDeck)?.preset;
		return Object.values(match.cards)
			.filter((c) => c.collection === viewDeck && (!preset || preset.includes(c.id)))
			.sort((a, b) => a.number - b.number);
	});
	setContext('mv-quick', () => !!match.quick);

	// ---- How to play, shown once on this phone in the quick game ----
	const tutorialSteps = $derived([
		{ title: 'Jogue até 2 cartas', text: 'Todo turno você compra 1 carta e pode jogar até 2. Criaturas ficam na mesa (até 3), ações funcionam na hora e a reação fica virada até a hora certa.' },
		{ title: 'Segure para ler', text: `${mouse.current ? 'Clique e segure' : 'Segure o dedo em'} qualquer carta, da mão ou da mesa, para ler o texto inteiro. Na mão, também dá para escolher a carta e usar o botão Ler.` },
		{ title: 'Ataque!', text: `As criaturas atacam no mesmo turno em que entram. ${tapWord} numa criatura sua e depois no alvo, ou arraste a criatura até ele. Quem tem Escudo precisa ser atacado antes.` },
		{ title: 'Zere a vida do outro', text: 'Todo mundo começa com 20 de vida. No primeiro turno, quem começa joga só 1 carta e não compra. Quem chegar a zero perde. Cartas com dado rolam 1D6 e o resultado decide o efeito.' }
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
	let menu = $state(false);
	let leaving = $state<number | null>(null); // the card of the hand being played right now
	let selected = $state<number | null>(null); // a card in the hand
	let attackUid = $state<number | null>(null); // one of my creatures, about to attack
	let focus = $state<number | null>(null); // the opponent being looked at
	let bet = $state(false);
	let zoom = $state<{ card: string; c?: CreatureView } | null>(null);
	// only the back of this one is ever drawn
	const blank = { id: '', name: '', collection: '', kind: 'creature', cost: 0, atk: 0, hp: 0, keywords: [], text: '', number: 0, total: 0, copies: 0, seals: [] } as CardInfo;
	let graveOf = $state<number | null>(null); // whose graveyard is open
	let aiming = $state<false | 'own' | 'foe' | 'player'>(false); // an aimed action is waiting for its target
	let ownPick = $state<number | null>(null); // the creature of mine picked for it
	let builder = $state<{ collection: string; counts: Record<string, number> } | null>(null);
	let banner = $state<string | null>(null); // a legendary coming in
	let quake = $state(false);
	let playing = $state(false); // events are being shown: nothing can be played until they end
	const locked = $derived(busy || playing);
	const isAlly = (p: PlayerView) => !!match.teams && p.index !== match.me && p.team === mine.team;
	const matList = $derived(
		match.mats ?? [
			{ id: 'nebulosa', name: 'Nebulosa' },
			{ id: 'estacao', name: 'Estação orbital' },
			{ id: 'asteroides', name: 'Campo de asteroides' },
			{ id: 'retro', name: 'Grade retrô' }
		]
	);

	const firstFoe = $derived(foes.find((f) => f.alive && !isAlly(f)) ?? foes[0]);
	const focusIndex = $derived(count === 2 ? foes[0].index : (focus ?? firstFoe.index));
	const foe = $derived(match.players[focusIndex]);
	const partner = $derived(foes.find(isAlly));
	const selectedCard = $derived(selected !== null ? (match.cards[match.hand[selected]] ?? null) : null);

	/** Whether a creature of theirs can be the target of a card. */
	function fits(c: CreatureView, aim?: string) {
		const card = match.cards[c.card];
		return aim === 'any' || (aim === 'small' && c.hp <= 3) || (aim === 'common' && !card.legendary && card.cost < 6);
	}
	/** Whether a card aimed at an opponent can go for this one: an action needs creatures there. */
	const canAim = (f: PlayerView, card: CardInfo) => f.alive && !isAlly(f) && (card.kind === 'creature' || f.field.length > 0);

	/** Why a card can't be played right now; empty when it can. */
	function whyNot(card: CardInfo): string {
		if (!myTurn) return 'Espere a sua vez';
		if (match.quick ? mine.plays <= 0 : card.cost > mine.energy) return match.quick ? 'Sem jogadas neste turno' : `Falta energia (${card.cost})`;
		if (card.kind === 'creature' && mine.field.length >= match.slots) return 'O seu campo está cheio';
		if (card.kind === 'reaction' && mine.traps >= match.support) return 'Você já tem uma reação virada';
		if (card.aim_own && !mine.field.length) return 'Precisa de uma criatura sua';
		const aim = card.aim;
		if (aim && !foes.some((f) => (aim === 'player' ? canAim(f, card) : f.alive && !isAlly(f) && f.field.some((c) => fits(c, aim))))) return 'Nenhum alvo agora';
		return '';
	}
	const cantPlay = $derived(selectedCard ? whyNot(selectedCard) : '');

	// ---- Attacking ----
	const attacker = $derived.by(() => {
		const i = attackUid === null ? -1 : mine.field.findIndex((c) => c.uid === attackUid && c.can_attack);
		return i < 0 ? null : i;
	});
	// The creature with a shield that stands in the way of the one attacking.
	const wall = $derived(attacker !== null && !mine.field[attacker].pierces ? foe.field.find((c) => c.shield) : undefined);
	const canHit = (c: CreatureView) => attacker !== null && !isAlly(foe) && !c.hidden && (!wall || !!c.shield);
	const canHitFace = $derived(attacker !== null && foe.alive && !isAlly(foe) && !wall);

	// What is left to do this turn: ending it with a tap too many would waste it.
	const canStillAttack = $derived(myTurn && mine.field.some((c) => c.can_attack));
	const canStillPlay = $derived(myTurn && match.hand.some((id) => !whyNot(match.cards[id])));
	let endAsk = $state(false);
	let endTimer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => clearTimeout(endTimer));
	function endTurn() {
		if (locked) return;
		if (!endAsk && (canStillAttack || canStillPlay)) {
			endAsk = true;
			clearTimeout(endTimer);
			endTimer = setTimeout(() => (endAsk = false), 4000);
			sound('tap');
			return;
		}
		endAsk = false;
		void send({ type: 'end' });
	}

	// A new turn starts with nothing picked, and shows the table of whoever is playing. On my
	// turn it stays on the last one seen.
	const turnKey = $derived(`${match.phase} ${match.turn} ${match.round}`);
	$effect(() => {
		void turnKey;
		untrack(() => {
			dropPick();
			attackUid = null;
			bet = false;
			endAsk = false;
			if (match.phase !== 'play') return;
			if (match.turn !== match.me) focus = match.turn;
			else if (focus === null || !match.players[focus].alive || isAlly(match.players[focus])) focus = firstFoe.index;
		});
	});
	function dropPick() {
		selected = null;
		aiming = false;
		ownPick = null;
	}

	function pretty(text: string): string {
		return text.replace(/\bJ([1-4])\b/g, (_, d) => {
			const p = match.players[Number(d) - 1];
			return p ? first(p.id) : 'Alguém';
		});
	}

	let errorTimer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => clearTimeout(errorTimer));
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
				clearTimeout(errorTimer);
				errorTimer = setTimeout(() => (error = ''), 6000);
			}
			return false;
		} finally {
			busy = false;
		}
	}

	async function stop() {
		confirmStop = false;
		menu = false;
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

	/** Plays the card picked in the hand, aimed at someone when it needs to. */
	async function play(at?: { player: number; creature: number }) {
		if (selected === null || locked) return;
		leaving = selected; // it is out of the hand from here on, not only when the server answers
		if (await send({ type: 'play', hand: selected, own: ownPick ?? undefined, at })) {
			sound('select');
			haptic('select');
			dropPick();
		}
		leaving = null;
	}

	/** Plays the picked card, or asks for the targets it still needs. */
	async function playSelected() {
		if (!selectedCard || cantPlay || locked) return;
		const aim = selectedCard.aim;
		if (selectedCard.aim_own && ownPick === null) {
			aiming = 'own';
			sound('tap');
		} else if (aim === 'player') {
			const card = selectedCard;
			const targets = foes.filter((f) => canAim(f, card));
			if (targets.length === 1) return play({ player: targets[0].index, creature: -1 });
			aiming = 'player';
			sound('tap');
		} else if (aim) {
			aiming = 'foe';
			sound('tap');
			// open a table that has something to aim at
			const good = (f: PlayerView) => f.alive && !isAlly(f) && f.field.some((c) => fits(c, aim));
			if (!good(foe)) focus = foes.find(good)?.index ?? focus;
		} else {
			return play();
		}
	}

	async function pickOwn(ci: number) {
		if (locked) return;
		ownPick = ci;
		aiming = false;
		sound('tap');
		await playSelected();
	}

	/** A tap on an opponent: aims at them, hits them (in a duel), or looks at their table. */
	function tapFoe(o: PlayerView) {
		if (aiming === 'player') {
			if (selectedCard && canAim(o, selectedCard)) void play({ player: o.index, creature: -1 });
		} else if (count === 2 && attacker !== null) {
			void attackWith(o.index, -1);
		} else {
			focus = o.index;
			sound('tap');
		}
	}

	/** A tap on one of their creatures: aims, attacks, or opens it to be read. */
	function tapCreature(c: CreatureView, ci: number) {
		if (aiming === 'foe' && !isAlly(foe) && fits(c, selectedCard?.aim)) void play({ player: foe.index, creature: ci });
		else if (attacker !== null && !isAlly(foe)) void attackWith(foe.index, ci);
		else read(c.card, c);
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
	// A card from the hand dropped on the table is played, right on its target when it lands on
	// one; one of my ready creatures dropped on a creature of theirs (or on them) attacks.
	let drag = $state<{ card: string; idx: number; x: number; y: number; kind: 'hand' | 'creature' } | null>(null);
	// The card about to be aimed: its targets light up while it waits for one or is dragged.
	const aimCard = $derived(drag?.kind === 'hand' ? match.cards[drag.card] : aiming === 'foe' || aiming === 'own' ? selectedCard : null);
	let endDrag: (() => void) | undefined;
	onDestroy(() => endDrag?.());
	function startDrag(e: PointerEvent, kind: 'hand' | 'creature', idx: number, card: string) {
		if (locked || (kind === 'hand' ? !myTurn : !mine.field[idx]?.can_attack)) return;
		const sx = e.clientX;
		const sy = e.clientY;
		const uid = kind === 'creature' ? mine.field[idx].uid : 0;
		let moved = false;
		const move = (ev: PointerEvent) => {
			if (held) return; // the card is open to be read
			if (!moved && Math.hypot(ev.clientX - sx, ev.clientY - sy) > 12) {
				moved = true;
				clearTimeout(holdTimer);
				dropPick();
				// a creature on its way to attack shows what it can hit, as if it had been tapped
				attackUid = kind === 'creature' ? uid : null;
			}
			if (moved) drag = { card, idx, x: ev.clientX, y: ev.clientY, kind };
		};
		const cancel = () => {
			stop();
			if (moved) attackUid = null;
		};
		const stop = () => {
			window.removeEventListener('pointermove', move);
			window.removeEventListener('pointerup', up);
			window.removeEventListener('pointercancel', cancel);
			endDrag = undefined;
			drag = null;
		};
		const up = (ev: PointerEvent) => {
			stop();
			if (!moved) return;
			settledAt = performance.now(); // no click for this
			const el = document.elementFromPoint(ev.clientX, ev.clientY);
			const at = (name: string) => {
				const v = el?.closest(`[data-${name}]`)?.getAttribute(`data-${name}`);
				return v == null ? null : Number(v);
			};
			if (el && kind === 'hand') dropCard(idx, el, at);
			else if (el) {
				const player = at('foebar') ?? at('foeside');
				if (player === null || isAlly(match.players[player])) attackUid = null;
				else void attackWith(player, at('foe-slot') ?? -1);
			}
		};
		endDrag = stop;
		window.addEventListener('pointermove', move);
		window.addEventListener('pointerup', up);
		window.addEventListener('pointercancel', cancel);
	}

	function dropCard(idx: number, el: Element, at: (name: string) => number | null) {
		const player = at('foebar') ?? at('foeside');
		if (player === null && !el.closest('[data-drop]')) return;
		dropPick();
		selected = idx;
		attackUid = null;
		if (!selectedCard || cantPlay) return; // the button says why
		const card = selectedCard;
		const own = at('own-slot');
		const ci = at('foe-slot');
		if (card.aim_own && own !== null) ownPick = own;
		if (card.aim === 'player' && player !== null && canAim(match.players[player], card)) void play({ player, creature: -1 });
		else if (card.aim && !card.aim_own && ci !== null && !isAlly(foe) && fits(foe.field[ci], card.aim)) void play({ player: foe.index, creature: ci });
		else void playSelected();
	}

	async function attackWith(player: number, target: number) {
		if (attacker === null || locked) return;
		const ok = await send({ type: 'attack', from: attacker, player, target, bet });
		if (ok) {
			sound('push');
			haptic('tap');
			attackUid = null;
			bet = false;
		}
	}

	function chooseAttacker(i: number) {
		const c = mine.field[i];
		if (!c.can_attack) {
			read(c.card, c);
			return;
		}
		attackUid = attackUid === c.uid ? null : c.uid;
		dropPick();
		sound('tap');
	}

	// ---- Holding a card to read it ----
	let holdTimer: ReturnType<typeof setTimeout> | undefined;
	let held = false;
	function read(card: string, c?: CreatureView) {
		zoom = { card, c };
	}
	function hold(card: string, c?: CreatureView) {
		held = false;
		clearTimeout(holdTimer);
		holdTimer = setTimeout(() => {
			held = true;
			// letting go ends in a click on the card that is now over everything: it must not close it
			const letGo = () => {
				window.removeEventListener('pointerup', letGo);
				window.removeEventListener('pointercancel', letGo);
				settledAt = performance.now();
			};
			window.addEventListener('pointerup', letGo);
			window.addEventListener('pointercancel', letGo);
			read(card, c);
			haptic('tap');
		}, 380);
	}
	function release() {
		clearTimeout(holdTimer);
	}
	onDestroy(() => clearTimeout(holdTimer));

	// ---- The clock ----
	let deadline = 0;
	let now = $state(performance.now());
	$effect(() => {
		// the end is still being shown when the server is done with the match: the clock stays put
		if (live.phase !== 'over') deadline = performance.now() + live.remaining_ms;
		now = performance.now();
	});
	const clockTick = setInterval(() => (now = performance.now()), 250);
	onDestroy(() => clearInterval(clockTick));
	const left = $derived(match.phase === 'play' ? Math.max(deadline - now, 0) : 0);
	// a new turn comes with a little extra, for the end of the last one to be shown
	const secondsLeft = $derived(Math.min(Math.ceil(left / 1000), match.turn_seconds || 40));
	const clockShare = $derived(Math.min(1, left / ((match.turn_seconds || 35) * 1000)));
	let askedAt = 0;
	$effect(() => {
		if (live.phase !== 'play' || left > 0) return;
		const t = performance.now();
		if (t - askedAt < 2500) return;
		askedAt = t;
		send({ type: 'time_up' }, true);
	});

	// ---- What just happened ----
	// Two dice against each other (a duel): the second one shows next to what the first gave.
	let dice = $state<{ seq: number; value: number; who: number; tense: boolean; against?: { who: number; value: number } } | null>(null);
	let lastRoll: { who: number; value: number } | null = null;
	let special = $state<{ card: string } | null>(null);
	// A card shown big in the middle for a moment: a spell used, a reaction going off.
	let flash = $state<{ card: string; label: string } | null>(null);
	let histOpen = $state(false);
	const orbOf = (player: number) => document.querySelector(`[data-orb="${player}"]`);
	const topOf = (m: MatchView) => m.events[m.events.length - 1]?.seq ?? 0;

	let queue: GameEvent[] = [];
	let lastSeq = untrack(() => topOf(live));
	let run = 0; // the show going on; another number stops it
	let wake: (() => void) | undefined;
	/** Waits, or less when somebody taps to move on. */
	const pause = (n: number) =>
		new Promise<void>((done) => {
			const end = () => {
				clearTimeout(timer);
				wake = undefined;
				done();
			};
			const timer = setTimeout(end, Math.max(0, n));
			wake = end;
		});

	$effect(() => {
		const next = live;
		untrack(() => take(next));
	});
	function take(next: MatchView) {
		const fresh = next.events.filter((e) => e.seq > lastSeq);
		const missed = topOf(next) < lastSeq || (fresh.length > 0 && fresh[0].seq > lastSeq + 1);
		lastSeq = topOf(next);
		if (next.phase !== 'over') wasOut = !next.players[next.me].alive;
		// back from the background, a new match, the decks: nothing to tell, or too much
		if (missed || document.hidden || next.phase === 'pick' || match.phase !== 'play') return catchUp();
		if (!fresh.length) {
			if (!playing) arrive();
			return;
		}
		if (next.phase === 'over') onmoment?.(true);
		match = { ...match, cards: { ...match.cards, ...next.cards } };
		// what I played leaves my hand at once (and what was picked doesn't slide to the next
		// card); what I got or lost by it shows in its turn, and so does falling
		if (next.players[next.me].alive && fresh.some((e) => e.kind === 'play' && e.player === next.me)) {
			const kept = [...next.hand];
			const stays = (id: string) => {
				const i = kept.indexOf(id);
				if (i >= 0) kept.splice(i, 1);
				return i >= 0;
			};
			dropPick();
			match = { ...match, hand: match.hand.filter(stays) };
			change(match.me, () => ({ plays: next.players[next.me].plays, energy: next.players[next.me].energy }));
		}
		queue.push(...fresh);
		if (!playing) void tell();
	}
	/** Takes the server's table. */
	function arrive() {
		if (live.hand.length < match.hand.length) dropPick();
		match = live;
	}
	/** Goes straight to the server's table, without the show. */
	function catchUp() {
		run++;
		wake?.();
		queue = [];
		clearShow();
		playing = false;
		arrive();
		onmoment?.(false);
	}
	onDestroy(() => {
		run++;
		wake?.();
	});
	function clearShow() {
		dice = null;
		special = null;
		flash = null;
		banner = null;
	}
	async function tell() {
		const id = ++run;
		playing = true;
		lastRoll = null;
		for (let e = queue.shift(); e; e = queue.shift()) {
			// a die is only in the log once it stopped
			if (e.kind !== 'roll') write(e);
			tellOne(e);
			if (e.show) {
				await pause(e.show - 160);
				if (id !== run) return;
				clearShow();
				if (e.kind === 'roll') write(e);
				await pause(160);
				if (id !== run) return;
			}
		}
		playing = false;
		arrive();
		onmoment?.(false);
	}
	const write = (e: GameEvent) => (match = { ...match, events: [...match.events, e] });
	/** Changes one player of the table on the screen. */
	function change(player: number, to: (p: PlayerView) => Partial<PlayerView>) {
		match = { ...match, players: match.players.map((p) => (p.index === player ? { ...p, ...to(p) } : p)) };
	}
	const changeCreature = (player: number, uid: number, to: (c: CreatureView) => Partial<CreatureView>) =>
		change(player, (p) => ({ field: p.field.map((c) => (c.uid === uid ? { ...c, ...to(c) } : c)) }));

	const dying = new Set<number>(); // creatures that break apart as they leave
	function tellOne(e: GameEvent) {
		const mineEvent = e.player === match.me;
		const who = first(match.players[e.player].id);
		const own = e.card ? cardSfx[e.card] : undefined;
		if (e.kind !== 'roll' && e.kind !== 'text' && e.kind !== 'trap') lastRoll = null;
		if (e.kind === 'turn') {
			// a new turn starts clean: what attacked last time is ready, and the plays are back
			const { plays, energy, max_energy } = live.players[e.player];
			match = { ...match, turn: e.player, round: live.round };
			change(e.player, (p) => ({ plays, energy, max_energy, field: p.field.map((c) => ({ ...c, attacked: false, sick: false })) }));
		} else if (e.kind === 'timeup') {
			showBanner(mineEvent ? 'Seu tempo acabou' : `O tempo de ${who} acabou`, '', false);
			if (mineEvent) haptic('warning');
		} else if (e.kind === 'draw' && mineEvent && live.players[live.me].alive) {
			match = { ...match, hand: live.hand };
		} else if (e.kind === 'roll' && e.value) {
			const { seq, value, tense } = e;
			dice = { seq, value, who: e.player, tense: !!tense, against: lastRoll && lastRoll.who !== e.player ? lastRoll : undefined };
			lastRoll = { who: e.player, value };
			sound('reveal');
			if (value === 6 && tense) setTimeout(() => dice?.seq === seq && burst(centerOf(document.querySelector('.bigdice')), '#ffd24a', 18, 90), 1560);
		} else if (e.kind === 'special' && e.card) {
			special = { card: e.card };
			sfx(own ?? 'lightning');
			haptic('success');
			setTimeout(shakeTable, 500);
		} else if (e.kind === 'attack' && e.uid) {
			const target = (e.uid2 && (slotOf(e.uid2) ?? miniOf(e.uid2))) || orbOf((e.value ?? 1) - 1);
			lunge(e.uid, mineEvent ? -1 : 1);
			streak(centerOf(slotOf(e.uid)), centerOf(target), mineEvent ? '#ffd24a' : '#ff6b6b');
			changeCreature(e.player, e.uid, () => ({ attacked: true, can_attack: false }));
			sfx('whoosh');
		} else if (e.kind === 'damage') {
			const value = e.value ?? 0;
			// a creature on a table that isn't open is hit in the bar of its owner, by its numbers:
			// over the face it would look like the player lost life
			const seen = e.uid ? slotOf(e.uid) : null;
			const at = centerOf(e.uid ? (seen ?? miniOf(e.uid)) : orbOf(e.player));
			sfx(value >= 5 ? 'bighit' : 'hit');
			burst(at, '#ff5a5a', e.uid ? (seen ? 10 : 6) : 12, e.uid ? (seen ? 46 : 18) : 40);
			if (e.uid) {
				shake(e.uid);
				floatUp(at, `-${value}`, seen ? 30 : 17);
				changeCreature(e.player, e.uid, (c) => ({ hp: c.hp - value }));
			} else {
				change(e.player, (p) => ({ hp: Math.max(0, p.hp - value) }));
			}
			if (mineEvent) haptic('warning');
			if (value >= 5) shakeTable();
		} else if (e.kind === 'heal') {
			sfx('heal');
			burst(centerOf(orbOf(e.player)), '#7be8a0', 10, 36);
			change(e.player, (p) => ({ hp: p.hp + (e.value ?? 0) }));
		} else if (e.kind === 'play') {
			const card = e.card ? match.cards[e.card] : undefined;
			if (own) sfx(own);
			else if (card) sound(card.kind === 'action' ? 'select' : 'deploy');
			if (card && e.uid) {
				enter(e.player, e.uid, card);
				if (card.legendary) banner = card.id;
			} else if (card) {
				const aimed = e.uid2 ? nameOnTable(e.uid2) : e.value ? (e.value - 1 === match.me ? 'você' : first(match.players[e.value - 1].id)) : '';
				flash = { card: card.id, label: `${mineEvent ? 'Você' : who} usou${aimed ? ` em ${aimed}` : ''}` };
			}
		} else if (e.kind === 'trap' && e.card) {
			const used = e.card;
			flash = { card: used, label: mineEvent ? 'A sua reação!' : `Reação de ${who}!` };
			sfx(own ?? 'shield');
			change(e.player, (p) => ({ traps: Math.max(0, p.traps - 1) }));
			if (mineEvent) {
				const i = match.my_traps.indexOf(used);
				match = { ...match, my_traps: match.my_traps.filter((_, j) => j !== i) };
			}
		} else if (e.kind === 'die') {
			sfx('shatter');
			if (e.uid) dying.add(e.uid);
			change(e.player, (p) => ({ field: p.field.filter((c) => c.uid !== e.uid) }));
		} else if (e.kind === 'out') {
			sfx('shatter');
			for (const c of match.players[e.player].field) dying.add(c.uid);
			change(e.player, () => ({ alive: false, hp: 0, field: [], traps: 0 }));
		}
	}
	/** A creature comes in with the numbers of its card; what a die or a blow changes comes later. */
	function enter(player: number, uid: number, card: CardInfo) {
		const now = live.players[player].field.find((c) => c.uid === uid);
		const c: CreatureView = {
			...(now ?? { uid, card: card.id, atk: card.atk, hp: card.hp, sick: false, attacked: false, can_attack: false }),
			can_attack: false
		};
		if (queue.some((e) => e.kind === 'roll')) c.atk = card.atk;
		if (queue.some((e) => e.kind === 'damage' && e.uid === uid)) c.hp = card.hp;
		change(player, (p) => (p.field.length < match.slots ? { field: [...p.field, c] } : {}));
		void tick().then(() => slam(uid));
	}
	function nameOnTable(uid: number) {
		const c = match.players.flatMap((p) => p.field).find((x) => x.uid === uid);
		return c ? match.cards[c.card].name.split(' ')[0].replace(/,$/, '') : '';
	}
	function shakeTable() {
		quake = true;
		setTimeout(() => (quake = false), 420);
	}

	let turnBanner = $state<{ text: string; sub: string; mine: boolean } | null>(null);
	let turnTimer: ReturnType<typeof setTimeout> | undefined;
	onDestroy(() => clearTimeout(turnTimer));
	function showBanner(text: string, sub: string, mine: boolean) {
		turnBanner = { text, sub, mine };
		clearTimeout(turnTimer);
		turnTimer = setTimeout(() => (turnBanner = null), sub ? 2400 : 1100);
	}

	// ---- Where each creature stands ----
	// A side has fixed places, and a creature keeps its own while others come and go.
	const places: Record<number, (number | null)[]> = {};
	function seatsOf(p: PlayerView): (number | null)[] {
		const uids = p.field.map((c) => c.uid);
		const row = Array.from({ length: match.slots }, (_, i) => {
			const uid = places[p.index]?.[i] ?? null;
			return uid !== null && uids.includes(uid) ? uid : null;
		});
		for (const uid of uids) {
			const free = row.indexOf(null);
			if (!row.includes(uid) && free >= 0) row[free] = uid;
		}
		places[p.index] = row;
		return row;
	}
	/** The creatures of a side by place, each with its index in the field (null: nobody there). */
	const standing = (p: PlayerView) => seatsOf(p).map((uid) => p.field.flatMap((c, ci) => (c.uid === uid ? [{ c, ci }] : [])));
	const foeSeats = $derived(standing(foe));
	const mySeats = $derived(standing(mine));

	/** What is going on with a creature, in a word. */
	function status(c: CreatureView, own: boolean): string {
		if (c.hidden) return 'Fingindo';
		if (c.held) return 'Laçado';
		if (c.silenced) return 'Silenciado';
		if (c.wanted) return 'Procurado';
		if (own && myTurn && c.sick) return 'Chegou';
		if (own && myTurn && c.attacked) return 'Atacou';
		return '';
	}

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

	/** A creature leaving the table breaks apart when it was destroyed, and just goes otherwise. */
	function leave(_node: Element, uid: number) {
		if (!dying.delete(uid)) return { duration: motion(260), css: (t: number) => `opacity:${t};transform:translateY(${(1 - t) * -24}px) scale(${0.8 + 0.2 * t})` };
		return {
			duration: motion(420),
			css: (t: number) => `opacity:${t};transform:scale(${0.7 + 0.3 * t}) rotate(${(1 - t) * 14}deg);filter:brightness(${1 + (1 - t) * 2.2}) blur(${(1 - t) * 2}px)`
		};
	}

	// ---- Moving things when something happens ----
	const miniOf = (uid: number) => document.querySelector(`[data-mini="${uid}"]`);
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
	// Numbers that float up when somebody's life changes.
	let lastHp: number[] = []; // empty until the match starts: being dealt 20 is not a heal
	let pops = $state<{ id: number; player: number; delta: number }[]>([]);
	let popId = 0;
	$effect(() => {
		if (match.phase === 'pick') return;
		const hps = match.players.map((p) => p.hp);
		if (lastHp.length === hps.length) {
			hps.forEach((hp, i) => {
				const d = hp - lastHp[i];
				if (d !== 0) {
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
			// the first one also says who the partner is
			const sub = prevTurn < 0 && match.round === 1 && partner ? `A sua dupla é ${first(partner.id)}` : '';
			showBanner(t === match.me ? 'Sua vez!' : `Vez de ${first(match.players[t].id)}`, sub, t === match.me);
		}
		prevTurn = t;
	});
	let announced = false;
	$effect(() => {
		if (match.phase !== 'over' || announced) return;
		announced = true;
		untrack(() => {
			turnBanner = null;
			sound(won ? 'win' : 'lose');
			if (won) confetti();
			announcer.clear();
			announcer.push({
				phase: 'over',
				kicker: won ? 'Vitória!' : 'Fim de jogo',
				title: result,
				faces: match.winners?.length ? match.winners : match.winner ? [match.winner] : [],
				tone: '#ffd36e',
				hold: 2800
			});
		});
	});
	// Falling before the end: say so, and stay to watch.
	let wasOut = $state(untrack(() => !live.players[live.me].alive)); // already out before the last play
	// The strip stays through the last blow of the others. When it is my own fall that ends the
	// match there is nothing left to watch: the hand stays until the end is announced.
	const watching = $derived(match.phase === 'play' && !mine.alive && (live.phase === 'play' || wasOut));
	let wasIn = false;
	$effect(() => {
		const out = watching;
		if (out && wasIn && untrack(() => live.phase) === 'play') {
			announcer.push({ phase: 'play', kicker: 'Fim da linha', title: 'Você caiu', text: match.teams ? 'A sua dupla ainda pode vencer por vocês.' : 'Fique para ver quem vence.', tone: '#ff6b6b', hold: 2500 });
		}
		wasIn = !out;
	});
	const recent = $derived(match.events.slice(-2));
	const share = (p: PlayerView) => Math.max(0, Math.min(1, p.hp / Math.max(match.start_hp, p.hp, 1)));
	const handCount = $derived(match.hand.length);
	// A card keeps its key while others leave the hand; copies of it count up.
	const handKeys = $derived(match.hand.map((id, i) => `${id} ${match.hand.slice(0, i).filter((x) => x === id).length}`));
	const won = $derived(match.winners?.length ? match.winners.includes(me) : match.winner === me);
	const result = $derived(match.winner ? (won ? (match.teams ? 'A sua dupla venceu' : 'Você venceu') : match.teams ? 'A outra dupla venceu' : `${first(match.winner)} venceu`) : 'Empate');
	// The fan of the hand: at most 16 degrees from end to end, and as much overlap as it takes
	// for the leaning cards at the ends to stay on the screen.
	let handBox = $state(0);
	const fan = $derived.by(() => {
		const half = (handCount - 1) / 2;
		const turn = half ? Math.min(4, 8 / half) : 0;
		const lean = 1.7 * handW * Math.sin((half * turn * Math.PI) / 180);
		const room = (handBox || vw - 20) + (wide ? 0 : 8) - 2 * lean;
		const overlap = handCount > 1 ? Math.max(6, (handCount * handW - room) / (handCount - 1)) : 0;
		return { half, turn, overlap, sink: half ? Math.min(1.6, 10 / half ** 2) : 0 };
	});

	// ---- Taps that land on something that was just born ----
	// The second tap of a double tap was for what was there before: it must not end the turn,
	// cancel an aim or open a card over the play. When what the buttons do has just changed, a
	// tap on the same spot (or the same row of buttons) as the one before does nothing. When the
	// whole screen changed by itself (the match began or ended, I fell, an announcement closed)
	// or a finger let go of a card it held or dragged, no tap counts, wherever it lands.
	const NEWBORN = 600;
	let settledAt = performance.now();
	let stepAt = 0;
	let lastTap: { x: number; y: number; row: Element } | null = null;
	const screen = $derived(`${match.phase} ${watching} ${!!announcer.current}`);
	const step = $derived(
		[myTurn, aiming, ownPick, selected, attackUid, endAsk, menu, confirmStop, histOpen, graveOf, viewDeck, tutorial && tutorialStep, !!builder, !!zoom].join()
	);
	$effect.pre(() => {
		void screen;
		settledAt = performance.now();
	});
	$effect.pre(() => {
		void step;
		stepAt = performance.now();
	});
	function guard(e: MouseEvent) {
		const on = e.target instanceof Element && e.target.closest('.mv') ? e.target : null;
		if (!on) return;
		const row = on.closest('.controls, .tut-actions, .menu-body, button') ?? on;
		const box = row.getBoundingClientRect();
		// a click from the keyboard has no place of its own
		const at = e.detail ? { x: e.clientX, y: e.clientY, row } : { x: box.x + box.width / 2, y: box.y + box.height / 2, row };
		const now = performance.now();
		const again = !!lastTap && (lastTap.row === row || Math.hypot(at.x - lastTap.x, at.y - lastTap.y) < 24);
		if (now - settledAt < NEWBORN || (again && now - stepAt < NEWBORN)) {
			e.preventDefault();
			e.stopImmediatePropagation();
		} else {
			lastTap = at;
		}
	}

	// The middle of the table: what to do next, or else the last things that happened.
	const hint = $derived.by(() => {
		if (match.phase !== 'play' || !myTurn) return '';
		if (aiming === 'own') return `${tapWord} numa criatura sua para ser o alvo.`;
		if (aiming === 'player') return `${tapWord} no adversário que vai levar.`;
		if (aiming === 'foe') return `${tapWord} na criatura que será o alvo.${count > 2 ? ' Para ver outra mesa, escolha o adversário lá em cima.' : ''}`;
		if (attacker !== null && isAlly(foe)) return 'Escolha lá em cima quem você quer atacar.';
		if (attacker !== null && wall) return `Ataque primeiro quem tem Escudo: ${match.cards[wall.card].name}.`;
		if (attacker !== null) return `${tapWord} numa criatura de ${first(foe.id)} ou ataque direto.${bet ? ' A aposta rola 1D6: 4 ou mais dá +2 de ataque; senão -1.' : count > 2 ? ' Para trocar de alvo, escolha lá em cima.' : ''}`;
		if (endAsk) return canStillAttack ? 'Você ainda tem uma criatura que pode atacar.' : 'Você ainda pode jogar uma carta.';
		return '';
	});
</script>

<svelte:document onvisibilitychange={() => !document.hidden && playing && catchUp()} />
<svelte:window bind:innerHeight={vh} bind:innerWidth={vw} onclickcapture={guard} />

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
						<button class="rslot set" onpointerdown={() => hold(match.my_traps[i])} onpointerup={release} onpointerleave={release} onpointercancel={release} onclick={() => read(match.my_traps[i])} aria-label="Sua reação virada: {match.cards[match.my_traps[i]].name}">
							<Card card={match.cards[match.my_traps[i]]} width={30} />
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

{#snippet creature(c: CreatureView, own: boolean)}
	{@const card = match.cards[c.card]}
	{@const word = status(c, own)}
	{@const dim = own && myTurn && (c.attacked || c.sick)}
	{@const shine = own && (attackUid === c.uid || (ownPick !== null && mine.field[ownPick]?.uid === c.uid))}
	{#if compact}
		<TableCard {card} {c} width={tile.w} height={tile.h} status={word} {dim} {shine} />
	{:else}
		<Card {card} width={tile.w} atk={c.atk} hp={c.hp} {dim} {shine} />
		{#if word}<span class="tag">{word}</span>{/if}
	{/if}
	{#if sealRoom}<span class="slotseals"><Seals ids={card.seals} max={tile.w >= 110 ? 2 : 1} /></span>{/if}
{/snippet}

<!-- in a duel, what the other one rolled, next to the die still tumbling -->
{#snippet rival()}
	{#if dice?.against}<span class="rival">{dice.against.who === match.me ? 'Você' : first(match.players[dice.against.who].id)}: <b>{dice.against.value}</b></span>{/if}
{/snippet}

{#snippet matPicker()}
	<div class="mats" role="radiogroup" aria-label="Tapete">
		{#each matList as m (m.id)}
			<button class="mat" class:on={mine.mat === m.id} role="radio" aria-checked={mine.mat === m.id} disabled={busy} onclick={() => pickMat(m.id)} style="--mat:url(/games/multiverso/mats/{m.id}.svg)">
				<span>{m.name}</span>
			</button>
		{/each}
	</div>
{/snippet}

{#snippet turnChips()}
	<span class="chip turn" class:mine={myTurn}>{myTurn ? 'Sua vez' : `Vez de ${first(turnPlayer.id)}`}</span>
	{#if short && !wide}
		<span class="chip" aria-label="Rodada {match.round}" title="Rodada {match.round}">R{match.round}</span>
	{:else}
		<span class="chip">{match.teams ? '2 contra 2' : match.arena ? 'Arena do Caos' : count === 2 ? 'Duelo' : 'Todos contra todos'} · rodada {match.round}</span>
	{/if}
{/snippet}

<div class="mv" class:quake class:isquick={quick} class:picking={match.phase === 'pick'} class:playing={match.phase === 'play'} class:ended={match.phase === 'over'} class:short>
	<header class="bar">
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		{#if match.phase === 'play' && short}<span class="chips">{@render turnChips()}</span>{:else}<Title size={vw < 380 ? 18 : 22} />{/if}
		<span class="bar-actions">
			<button class="pill" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'} aria-pressed={feel.sound}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
			<button class="pill" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
				<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
			</button>
			<button class="pill" onclick={() => { confirmStop = false; menu = true; }} aria-label="Mais opções" aria-haspopup="dialog">
				<svg width="18" height="18" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true"><circle cx="12" cy="5" r="2" /><circle cx="12" cy="12" r="2" /><circle cx="12" cy="19" r="2" /></svg>
			</button>
		</span>
	</header>

	{#if match.phase === 'pick'}
		<h1 class="title">Escolha o seu deck</h1>
		<p class="small center">{roomy.current ? '' : mouse.current ? 'Use as setas para ver as coleções. ' : 'Deslize para ver as coleções. '}O tapete da mesa fica abaixo, e dá para trocar na partida.</p>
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
		{@render matPicker()}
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
		{#if match.phase === 'over'}
			<section class="over" in:fly={{ y: 16, duration: motion(260) }}>
				<span class="kicker">{won ? 'Vitória!' : 'Fim de jogo'}</span>
				<h1>{result}</h1>
				{#if !won && !match.teams && count > 2 && match.winner && mine.place}<p class="place">Você ficou em {mine.place}º lugar.</p>{/if}
				{#if isHost}
					<button class="btn primary block" onclick={stop}>Jogar de novo</button>
				{:else}
					<p class="small center">Esperando o host começar outra partida.</p>
				{/if}
				<div class="two">
					<button class="btn ghost" onclick={() => (histOpen = true)}>O que aconteceu</button>
					<button class="btn ghost" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
				</div>
			</section>
		{:else if !short}
			<!-- Whose turn it is; a short screen has it in the header -->
			<div class="hud">{@render turnChips()}</div>
		{/if}

		<!-- The others, as medallions -->
		<section class="foes" class:many={foes.length > 2}>
			{#each foes as o (o.index)}
				<button
					class="foe"
					class:turn={match.turn === o.index && match.phase === 'play'}
					class:out={!o.alive}
					class:ally={isAlly(o)}
					class:focus={count > 2 && focusIndex === o.index}
					class:aim={aiming === 'player' ? !!selectedCard && canAim(o, selectedCard) : count === 2 && canHitFace}
					data-foebar={o.index}
					onclick={() => tapFoe(o)}
					aria-pressed={count > 2 ? focusIndex === o.index : undefined}
					aria-label="{first(o.id)}{isAlly(o) ? ', a sua dupla' : ''}, {o.hp} pontos de vida, {o.field.length} criaturas"
				>
					<span class="orb" data-orb={o.index} style="--p:{share(o) * 100}">
						<span class="face"><Avatar user={people[o.id]} size={22} /></span>
						<b class="hpnum">{o.hp}</b>
						{#if o.crown}<span class="crown" title="Tem a coroa">♛</span>{/if}
						{#each pops.filter((q) => q.player === o.index) as q (q.id)}
							<span class="pop" class:heal={q.delta > 0}>{q.delta > 0 ? '+' : ''}{q.delta}</span>
						{/each}
					</span>
					<span class="who2"><strong>{first(o.id)}</strong>
					<span class="stats">
						{#if isAlly(o)}<em class="ally">Dupla</em>{/if}
						{#if !match.quick}<span class="gemcount" title="Energia"><i></i>{o.energy}/{o.max_energy}</span>{/if}
						<span class="cardcount" title="Cartas na mão"><i></i>{o.hand}</span>
						{#if o.traps}<span class="trapcount" title="Reações viradas"><i></i>{o.traps}</span>{/if}
					</span></span>
					{#if count > 2}
						<span class="minis" aria-hidden="true">{#each o.field as c (c.uid)}<i class="mini" class:guard={c.shield} data-mini={c.uid}>{c.atk}/{c.hp}</i>{/each}</span>
					{/if}
				</button>
			{/each}
		</section>

		<!-- The table -->
		<section class="table" class:dropping={drag?.kind === 'hand'} data-drop="table">
			<div class="side foeside" data-foeside={foe.index} style="--mat:url(/games/multiverso/mats/{foe.mat}.svg)" aria-label="Mesa de {first(foe.id)}">
				<div class="sidemain">
					<div class="rowbox">
						{#key foe.index}
							<div class="row">
								{#each foeSeats as seat, i (i)}
									<span class="seat" style="width:{tile.w}px;height:{tile.h}px">
										{#each seat as { c, ci } (c.uid)}
											<button
												class="slot"
												class:aim={canHit(c)}
												class:off={attacker !== null && !isAlly(foe) && !canHit(c)}
												class:target={!!aimCard && aiming !== 'own' && !isAlly(foe) && fits(c, aimCard.aim)}
												data-foe-slot={ci}
												data-uid={c.uid}
												onpointerdown={() => hold(c.card, c)}
												onpointerup={release}
												onpointerleave={release}
												onpointercancel={release}
												onclick={() => tapCreature(c, ci)}
												aria-label="{aiming === 'foe' ? 'Escolher' : attacker !== null && !isAlly(foe) ? 'Atacar' : 'Ler'} {match.cards[c.card].name}, ataque {c.atk}, vida {c.hp}{c.shield ? ', com Escudo' : ''}"
												out:leave={c.uid}
											>
												{@render creature(c, false)}
											</button>
										{/each}
									</span>
								{/each}
							</div>
						{/key}
					</div>
					{@render supportRow(foe, false)}
				</div>
			</div>

			<div class="midline" aria-live="polite" role="button" tabindex="0" onclick={() => (histOpen = true)} onkeydown={(e) => e.key === 'Enter' && (histOpen = true)} title="Ver o histórico">
				{#if error && match.phase === 'play'}
					<p class="hint bad" role="alert" in:fly={{ y: 6, duration: motion(180) }}>{error}</p>
				{:else if hint}
					<p class="hint" in:fly={{ y: 6, duration: motion(180) }}>{hint}</p>
				{:else}
					<ul class="log">
						{#each recent as e (e.seq)}<li class="ev-{e.kind}" in:fly={{ y: 6, duration: motion(180) }}>{pretty(e.text)}</li>{/each}
					</ul>
				{/if}
				{#if dice && !dice.tense}
					{#key dice.seq}
						<div class="dice" class:versus={dice.against} in:scale={{ start: 0.5, duration: motion(220), easing: backOut }} out:fade={{ duration: motion(140) }}>
							{@render rival()}
							<Dice6 value={dice.value} size={48} spin={500} />
							<span>{dice.who === match.me ? 'Você rolou' : `${first(match.players[dice.who].id)} rolou`}</span>
						</div>
					{/key}
				{/if}
			</div>

			<div class="side myside" style="--mat:url(/games/multiverso/mats/{mine.mat}.svg)">
				<div class="sidemain">
					<div class="rowbox" bind:clientHeight={boxH} bind:clientWidth={boxW}>
						<div class="row">
							{#each mySeats as seat, i (i)}
								<span class="seat" style="width:{tile.w}px;height:{tile.h}px">
									{#each seat as { c, ci } (c.uid)}
										<button
											class="slot mine"
											class:ready={c.can_attack}
											class:picked={attacker === ci || ownPick === ci}
											class:target={aiming === 'own' || (drag?.kind === 'hand' && !!aimCard?.aim_own)}
											data-own-slot={ci}
											data-uid={c.uid}
											onpointerdown={(e) => {
												hold(c.card, c);
												startDrag(e, 'creature', ci, c.card);
											}}
											onpointerup={release}
											onpointerleave={release}
											onpointercancel={release}
											onclick={() => (aiming === 'own' ? pickOwn(ci) : chooseAttacker(ci))}
											aria-pressed={attacker === ci}
											aria-label="{match.cards[c.card].name}, ataque {c.atk}, vida {c.hp}{c.shield ? ', com Escudo' : ''}"
											out:leave={c.uid}
										>
											{@render creature(c, true)}
										</button>
									{/each}
								</span>
							{/each}
						</div>
					</div>
					{@render supportRow(mine, true)}
				</div>
			</div>
		</section>

		{#if match.phase === 'play'}
		<div class="dock">
		{#if watching}
			<section class="watching" in:fade={{ duration: motion(260) }}>
				<Icon name="eye" size={22} />
				<div>
					<strong>Você caiu</strong>
					<p class="small">{match.teams ? (live.phase === 'play' ? 'Assistindo. A sua dupla ainda pode vencer por vocês.' : 'Assistindo.') : `Assistindo. ${tapWord} num jogador para ver a mesa dele.`}</p>
				</div>
			</section>
		{:else}
		<!-- My life, my energy -->
		<section class="mybar">
			<span class="orb me" data-orb={match.me} style="--p:{share(mine) * 100}" aria-label="{mine.hp} pontos de vida">
				<b class="hpnum">{mine.hp}</b>
				{#each pops.filter((q) => q.player === match.me) as q (q.id)}
					<span class="pop" class:heal={q.delta > 0}>{q.delta > 0 ? '+' : ''}{q.delta}</span>
				{/each}
			</span>
			{#if match.quick}
				<span class="plays" aria-label={myTurn ? `Você ainda pode jogar ${mine.plays} cartas neste turno` : 'Espere a sua vez para jogar cartas'}>
					{#each Array(2) as _, i (i)}<i class:on={myTurn && i < mine.plays}></i>{/each}
					{#if myTurn}<b>{mine.plays === 1 ? '1 jogada' : `${mine.plays} jogadas`}</b>{/if}
				</span>
			{:else}
				<span class="energy" aria-label="Energia {mine.energy} de {mine.max_energy}">
					{#each Array(mine.max_energy) as _, i (i)}<i class:on={i < mine.energy}></i>{/each}
					<b>{mine.energy}/{mine.max_energy}</b>
				</span>
			{/if}
			<span class="piles"><span title="Cartas no baralho"><i class="deckicon"></i>{mine.deck}</span></span>
			<span class="switches">
				{#each mine.field as c, ci (c.uid)}
					{#if c.ability}
						<button class="switch" class:used={c.used} role="switch" aria-checked={!c.off} disabled={locked} onclick={() => send({ type: 'ability', from: ci })} aria-label="{abilityNames[c.card] ?? 'Habilidade'}, de {match.cards[c.card].name}{c.used ? ', já usado neste turno' : ''}">
							<b>{abilityNames[c.card] ?? 'Habilidade'}</b><span>{c.off ? 'desligado' : c.used ? 'já usado' : 'ligado'}</span>
						</button>
					{/if}
				{/each}
			</span>
		</section>

		<!-- The hand, in a fan -->
		<section class="hand" aria-label="Sua mão" bind:clientWidth={handBox} style="height:{Math.round(handW * 1.4) + (short ? 14 : 22)}px">
			{#each match.hand as id, i (handKeys[i])}
				{@const c = match.cards[id]}
				<button
					class="hcard"
					class:picked={selected === i}
					class:poor={match.quick ? myTurn && mine.plays <= 0 : c.cost > mine.energy}
					class:lifted={drag?.kind === 'hand' && drag.idx === i}
					class:gone={leaving === i}
					style="margin-left:{i === 0 ? 0 : -fan.overlap}px;--rot:{(i - fan.half) * fan.turn}deg;--drop:{(i - fan.half) ** 2 * fan.sink}px;--round:{(handW * 18) / 280}px;z-index:{selected === i ? 50 : i}"
					onpointerdown={(e) => {
						hold(id);
						startDrag(e, 'hand', i, id);
					}}
					onpointerup={release}
					onpointerleave={release}
					onpointercancel={release}
					onclick={() => {
						const next = selected === i ? null : i;
						dropPick();
						selected = next;
						attackUid = null;
						sound('tap');
					}}
					aria-pressed={selected === i}
					in:fly={{ y: 40, duration: motion(300), delay: motion(50 * i), easing: cubicOut }}
				>
					<Card card={c} width={handW} shine={selected === i} hand />
				</button>
			{/each}
			{#if handCount === 0}<p class="small">Sua mão está vazia.</p>{/if}
		</section>

		<div class="controls">
			<span class="clock" class:low={secondsLeft <= 8} style="--p:{clockShare * 100}" aria-label="{secondsLeft} segundos para jogar"><b>{secondsLeft}</b></span>
			{#if selectedCard && aiming}
				<button class="btn ghost" onclick={() => { aiming = false; ownPick = null; }}>Cancelar</button>
			{:else if selectedCard}
				<button class="btn ghost narrow" onclick={() => read(selectedCard.id)} aria-label="Ler {selectedCard.name}">Ler</button>
				<button class="btn primary" disabled={!!cantPlay || locked} onclick={playSelected}>
					<span class="two-lines">{cantPlay || `Jogar ${selectedCard.name}${match.quick ? '' : ` (${selectedCard.cost})`}`}</span>
				</button>
			{:else if attacker !== null}
				{#if !match.quick}
					<button class="btn ghost" class:on={bet} disabled={mine.bet_used} onclick={() => (bet = !bet)} aria-pressed={bet}>
						{mine.bet_used ? 'Já apostou' : bet ? 'Apostando no dado' : 'Apostar no dado'}
					</button>
				{/if}
				<button class="btn ghost" class:narrow={!isAlly(foe)} onclick={() => (attackUid = null)}>Cancelar</button>
				{#if !isAlly(foe)}
					<button class="btn hit" disabled={!canHitFace || locked} onclick={() => attackWith(foe.index, -1)}>
						<span class="two-lines">{wall ? `${first(foe.id)} tem Escudo na mesa` : `Atacar ${first(foe.id)} direto`}</span>
					</button>
				{/if}
			{:else}
				<!-- quiet while there is something left to do, so it doesn't look like the next step -->
				<button class="btn" class:primary={myTurn && !canStillAttack && !canStillPlay} class:ghost={!myTurn || canStillAttack || canStillPlay} class:on={endAsk} disabled={!myTurn || locked} onclick={endTurn}>
					{!myTurn ? `Vez de ${first(turnPlayer.id)}` : endAsk ? 'Encerrar mesmo assim' : 'Encerrar turno'}
				</button>
			{/if}
		</div>
		{/if}
		</div>
		{/if}
	{/if}

	{#if error && match.phase !== 'play'}<p class="error" role="alert" in:fly={{ y: 8, duration: motion(200) }}>{error}</p>{/if}

	{#if dice?.tense}
		{#key dice.seq}
		<div class="bigdice tense" class:six={dice.value === 6} class:one={dice.value === 1} aria-hidden="true" in:scale={{ start: 0.4, duration: motion(260), easing: backOut }} out:fade={{ duration: motion(260) }}>
			{@render rival()}
			<Dice6 value={dice.value} size={112} spin={1500} />
			<span>{dice.who === match.me ? 'Você rolou' : `${first(match.players[dice.who].id)} rolou`}</span>
		</div>
		{/key}
	{/if}

	{#if special && match.cards[special.card]}
		{@const art = special.card}
		<!-- a tap moves on -->
		<div class="special" role="presentation" onclick={() => wake?.()} transition:fade={{ duration: motion(160) }}>
			<img
				src="/games/multiverso/special/{art}.webp"
				alt=""
				onerror={(e) => {
					// a legendary without art of its own for the six uses the picture of its card
					const img = e.currentTarget as HTMLImageElement;
					if (img.src.includes('/special/')) img.src = `/games/multiverso/cards/${art}.webp`;
					else img.style.display = 'none';
				}}
			/>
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
				{#each [...match.events].reverse() as e (e.seq)}<li class="ev-{e.kind}">{pretty(e.text)}</li>{/each}
			</ul>
			<footer><button class="btn ghost" onclick={() => (histOpen = false)}>Fechar</button></footer>
		</div>
	{/if}

	{#if turnBanner}
		<div class="turnbanner" class:mine={turnBanner.mine} aria-hidden="true" in:fly={{ x: -240, duration: motion(260), easing: cubicOut }} out:fly={{ x: 240, duration: motion(260) }}>{turnBanner.text}{#if turnBanner.sub}<small>{turnBanner.sub}</small>{/if}</div>
	{/if}

	{#if flash && match.cards[flash.card]}
		<div class="flash" aria-hidden="true" in:scale={{ start: 0.5, duration: motion(260), easing: backOut }} out:fade={{ duration: motion(160) }}>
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
					<button class="gcard" onclick={() => read(id)} aria-label={match.cards[id].name}>
						<Card card={match.cards[id]} width={166} />
					</button>
				{:else}
					<p class="small center">Nenhuma carta aqui ainda.</p>
				{/each}
			</div>
			<footer><button class="btn ghost" onclick={() => (graveOf = null)}>Fechar</button></footer>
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
		<div class="legend" aria-hidden="true" in:scale={{ start: 0.6, duration: motion(260), easing: backOut }} out:fade={{ duration: motion(160) }}>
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

	{#if menu}
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<div class="tutorial" role="dialog" aria-modal="true" aria-label="Opções da partida" tabindex="-1" onclick={(e) => e.target === e.currentTarget && (menu = false)} use:dialog={() => (menu = false)} transition:fade={{ duration: motion(160) }}>
			<div class="menu-body" in:scale={{ start: 0.94, duration: motion(180), easing: cubicOut }}>
				{#if confirmStop}
					<strong>Encerrar a partida para todo mundo?</strong>
					<div class="two">
						<button class="btn ghost" onclick={() => (confirmStop = false)}>Voltar</button>
						<button class="btn hit" onclick={stop}>Encerrar</button>
					</div>
				{:else}
					{#if match.quick}<button class="btn ghost" onclick={() => { menu = false; openTutorial(); }}>Como jogar</button>{/if}
					{#if match.phase !== 'pick'}
						<button class="btn ghost" onclick={() => { menu = false; histOpen = true; }}>O que aconteceu</button>
						<span class="small center">Tapete da sua mesa</span>
						{@render matPicker()}
					{/if}
					{#if isHost && match.phase !== 'over'}<button class="btn ghost danger" onclick={() => (confirmStop = true)}>Encerrar partida</button>{/if}
					<button class="btn primary" onclick={() => (menu = false)}>Fechar</button>
				{/if}
			</div>
		</div>
	{/if}

	{#if zoom && match.cards[zoom.card]}
		{@const z = match.cards[zoom.card]}
		{@const now = zoom.c}
		<!-- a click anywhere closes it; the keyboard's Escape (and Android's back) come through the dialog action -->
		<!-- svelte-ignore a11y_click_events_have_key_events -->
		<div class="zoom" role="dialog" aria-modal="true" aria-label={z.name} tabindex="-1" onclick={() => (zoom = null)} use:dialog={() => (zoom = null)} transition:fade={{ duration: motion(160) }}>
			<div class="zoom-body" in:scale={{ start: 0.85, duration: motion(220), easing: cubicOut }}>
				<Card card={z} width={Math.round(Math.max(220, Math.min(300, (vh - 150) / 1.4)))} atk={now?.atk ?? null} hp={now?.hp ?? null} shine />
				<ul class="kw">
					{#if now && (now.atk !== z.atk || now.hp !== z.hp)}<li><strong>Agora {now.atk}/{now.hp}</strong> Na carta, é {z.atk}/{z.hp}.</li>{/if}
					{#if now?.silenced}<li><strong>Silenciado</strong> Perdeu o Escudo e todos os efeitos.</li>{/if}
					{#if now?.held}<li><strong>Laçado</strong> Não pode atacar no próximo turno do dono.</li>{/if}
					{#if now?.hidden}<li><strong>Fingindo</strong> Não pode ser atacado agora.</li>{/if}
					{#if now?.wanted}<li><strong>Procurado</strong> Quem destruir esta criatura compra 2 cartas.</li>{/if}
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
		gap: 10px;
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
	/* the creatures of each opponent, when there is more than one table to look at */
	.minis {
		display: flex;
		gap: 3px;
		min-height: 15px;
		margin-left: auto;
	}
	.many .foe {
		flex-wrap: wrap;
		row-gap: 4px;
	}
	.many .who2 {
		flex: 1;
	}
	.many .minis {
		flex: 0 0 100%;
		margin-left: 0;
	}
	.mini {
		font-style: normal;
		font-size: 11px;
		line-height: 15px;
		font-weight: 900;
		padding: 0 5px;
		border-radius: 4px;
		background: #243456;
		color: #ffe9b0;
	}
	.mini.guard {
		background: #6ad7ff;
		color: #06253a;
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
	}


	.foeside {
		padding-top: 6px;
	}

	/* a fixed place on a side; a creature keeps its own while others come and go */
	.seat {
		position: relative;
		flex: none;
		display: block;
		border-radius: 12px;
		box-shadow: inset 0 0 0 1.5px #ffffff1f;
		background: #0a122855;
	}
	.slot {
		position: absolute;
		inset: 0;
		padding: 0;
		border: 0;
		border-radius: 12px;
		background: none;
		font: inherit;
		transition: transform 0.15s, box-shadow 0.15s, opacity 0.15s;
	}
	/* can't be attacked now: a shield is in the way */
	.slot.off {
		opacity: 0.5;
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
	.history li.ev-damage,
	.history li.ev-die,
	.history li.ev-out {
		color: #ff9a9a;
	}
	.history li.ev-heal {
		color: #7be8a0;
	}
	.history li.ev-roll,
	.history li.ev-special {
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
	.turnbanner small {
		display: block;
		font-family: system-ui, sans-serif;
		font-size: 15px;
		font-weight: 700;
		letter-spacing: 0;
		text-transform: none;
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
			box-shadow: 0 0 0 2.5px #7be8a0, 0 0 20px #7be8a0aa;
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
		min-width: 0;
		min-height: 0;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	/* the seals hang under the creatures: keep the row a little up for them */
	.rowbox:has(.slotseals) {
		padding-bottom: 14px;
		box-sizing: border-box;
	}
	.mv.ended .rslot.empty,
	.mv.ended .pile {
		display: none;
	}
	.mv.ended .gtext em {
		display: block;
		letter-spacing: 0;
	}
	.place {
		margin: 0;
		font-size: 17px;
		font-weight: 700;
		color: #c8d6f0;
	}
	.mv.ended .sidemain {
		flex: none;
		height: 96px;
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
		bottom: -16px;
		display: flex;
		justify-content: center;
		pointer-events: none;
	}





	/* the log is two short lines and never covers the cards; the die is over it all */
	.mv.playing .midline {
		flex: none;
		height: 36px;
		min-height: 0;
		z-index: 3;
	}
	/* the last line is always whole: when it takes both, the one before goes */
	.mv.playing .log {
		height: 32px;
		line-height: 16px;
		gap: 0;
		justify-content: flex-end;
		overflow: hidden;
	}
	.mv.playing .log li {
		flex: none;
		text-wrap: balance;
	}
	.mv.playing .log li:not(:last-child) {
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
	}

	.dock {
		display: contents;
	}
	/* wide screens and phones on their side: the table on the left, and on the right
	   everything you touch (life, plays, hand, buttons) */
	@media (min-width: 820px), (min-width: 560px) and (max-height: 480px) {
		.mv.playing {
			max-width: 1120px;
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(280px, 390px);
			grid-template-rows: auto auto auto minmax(0, 1fr);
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
			grid-row: 4;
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
	.mv .support {
		flex: none;
		flex-direction: column;
		justify-content: center;
		width: 50px;
		gap: 5px;
		padding: 0;
	}
	.mv .grave {
		flex-direction: column;
		gap: 1px;
		min-height: 0;
		padding: 3px 2px;
		width: 100%;
		justify-content: center;
	}
	.mv .gtext em {
		display: none;
	}
	.mv .gtext {
		align-items: center;
	}
	.mv .rslots {
		justify-content: center;
		flex-wrap: wrap;
		gap: 4px;
	}
	.mv .rslot {
		width: 26px;
		height: 36px;
	}
	.mv button.rslot.set {
		width: 34px;
		height: 38px;
	}
	/* an iPhone SE in Safari: every line is as low as a finger allows, the rest is the table */
	.mv.playing.short {
		padding-bottom: calc(6px + var(--safe-bottom));
	}
	.mv.playing.short .bar {
		height: 44px;
	}
	.short .orb.me {
		width: 44px;
		height: 44px;
	}
	.short .plays i {
		width: 17px;
		height: 24px;
	}
	.short .controls .btn {
		min-height: 46px;
	}
	.mv.playing.short .table {
		padding: 4px;
		gap: 2px;
	}
	/* short phones: the side column keeps only the counts */
	@media (max-height: 760px) {
		.mv .support {
			width: 48px;
			gap: 3px;
		}
		.mv .pile,
		.mv .rslot.empty {
			display: none;
		}
		.mv .gtext em {
			display: block;
			font-size: 9px;
			letter-spacing: 0;
		}
		.mv .grave {
			min-height: 40px;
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
	.foe.ally {
		background: linear-gradient(180deg, #0f3a4a, #0c2438);
	}
	em.ally {
		font-style: normal;
		color: #3fe6ff;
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

	.legend {
		position: fixed;
		inset: 0;
		z-index: 250;
		display: grid;
		place-content: center;
		justify-items: center;
		gap: 6px;
		pointer-events: none;
		background:
			radial-gradient(60% 22% at 50% 50%, #ffd24a44, transparent 75%),
			linear-gradient(180deg, transparent 32%, #070b1ae0 42%, #070b1ae0 58%, transparent 68%);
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
		/* under the notch the close button can't be touched */
		padding: var(--safe-top) 0 var(--safe-bottom);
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

	.slot.aim {
		box-shadow: 0 0 0 3px var(--ruby);
		animation: pulse 1s ease-in-out infinite;
	}
	.slot.mine.ready {
		box-shadow: 0 0 0 2.5px #7be8a0, 0 0 12px #7be8a066;
	}
	.slot.mine.picked {
		transform: translateY(-5px);
		box-shadow: 0 0 0 3px var(--gold), 0 0 18px #ffd36e99;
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
			box-shadow: 0 0 0 3px var(--ruby), 0 0 16px #ff6b6bcc;
		}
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
	/* the die rolls over the middle of the table, never behind a card */
	.dice {
		position: absolute;
		left: 50%;
		top: 50%;
		translate: -50% -50%;
		z-index: 5;
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 8px 18px 8px 10px;
		border-radius: 16px;
		background: #070b1af2;
		box-shadow: 0 0 0 2px #ffffff22, 0 10px 24px #000a;
		font-size: 15px;
		font-weight: 800;
		white-space: nowrap;
		pointer-events: none;
	}
	.rival {
		padding-right: 12px;
		border-right: 2px solid #ffffff33;
	}
	.rival b {
		font-size: 1.5em;
		vertical-align: -0.08em;
	}
	.bigdice .rival {
		padding: 0 0 4px;
		border: 0;
		font-size: 17px;
	}
	.hint {
		margin: 0;
		font-size: 13px;
		font-weight: 600;
		line-height: 1.25;
		text-align: center;
		color: #ffe9b0;
	}
	.hint.bad {
		color: #ff9b9b;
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
	.log li.ev-roll,
	.log li.ev-special {
		color: var(--gold);
	}
	.log li.ev-damage,
	.log li.ev-die,
	.log li.ev-out {
		color: #ff9b9b;
	}
	.log li.ev-heal {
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
		border-radius: var(--round);
		transform: translateY(var(--drop)) rotate(var(--rot));
		transform-origin: 50% 120%;
		transition: transform 0.2s, box-shadow 0.2s;
	}
	/* a box shadow: Safari cuts a drop-shadow filter into a rectangle */
	.hcard.picked {
		transform: translateY(-26px) scale(1.14);
		box-shadow: 0 0 14px 2px var(--gold);
	}
	.hcard.lifted {
		opacity: 0.3;
	}
	.hcard.gone {
		opacity: 0;
	}
	.short .hcard.picked {
		transform: translateY(-13px) scale(1.12);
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
		min-width: 0;
		padding: 0 10px;
		line-height: 1.15;
	}
	.controls .btn.narrow {
		flex: 0 0 auto;
		padding: 0 16px;
	}
	.two-lines {
		min-width: 0;
		white-space: normal;
		display: -webkit-box;
		-webkit-box-orient: vertical;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		overflow: hidden;
	}
	.switches {
		flex: 1;
		min-width: 0;
		display: flex;
		justify-content: flex-end;
		gap: 6px;
	}
	.switch {
		min-width: 0;
		min-height: 44px;
		padding: 2px 9px;
		border-radius: 12px;
		border: 1.5px solid #2a4064;
		background: #0e1730aa;
		color: #9fb3d6;
		font: inherit;
		font-size: 11px;
		line-height: 1.2;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
	}
	.switch[aria-checked='true'] {
		border-color: #7be8a0;
		color: #c9ffdc;
	}
	.switch.used {
		border-style: dashed;
		opacity: 0.7;
	}
	.watching {
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 12px;
		padding: 14px;
		border-radius: 14px;
		background: #121c34;
		box-shadow: inset 0 0 0 1px #2a4064;
	}
	.menu-body {
		width: min(100%, 340px);
		box-sizing: border-box;
		max-height: 100%;
		overflow-y: auto;
		padding: 16px;
		border-radius: 20px;
		background: linear-gradient(180deg, #16223e, #0d1530);
		box-shadow: 0 0 0 2px #2a4064, 0 24px 60px #000c;
		display: grid;
		gap: 10px;
	}
	.menu-body .mats {
		margin: 0;
	}
	.menu-body .mat {
		height: 48px;
	}
	.btn.danger {
		color: #ff9b9b;
	}
	.chips {
		min-width: 0;
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.chips .chip {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		padding: 5px 10px;
	}
	.chips .chip:last-child {
		flex: none;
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
		min-width: 0;
		padding: 0 8px;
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
