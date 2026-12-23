<script lang="ts">
	// A Castles match. Everything shown comes from the server's view for this player;
	// this file never decides a rule. It runs the reaction countdown on the phone, asks
	// the server to close the window once it ends, and shows the beginner tips.
	import { onDestroy, untrack } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { cubicOut } from 'svelte/easing';
	import { fade, fly, slide } from 'svelte/transition';
	import { dialog } from '$lib/dialog';
	import { feel, haptic, ms, reducedMotion, saveFeel, sound } from '$lib/feel.svelte';
	import { api, ApiError, type Room, type RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Title from './Title.svelte';
	import Count from './Count.svelte';
	import FlyingCoins from './FlyingCoins.svelte';
	import CardBack from './art/CardBack.svelte';
	import NoteCard from './NoteCard.svelte';
	import RoleArt from './art/RoleArt.svelte';
	import RoleCard from './art/RoleCard.svelte';
	import ActionIcon from './art/ActionIcon.svelte';
	import Scenery from './art/Scenery.svelte';
	import './theme.css';
	import Intro from './Intro.svelte';
	import Reference from './Reference.svelte';
	import Tip from './Tip.svelte';
	import { coinMove, lastResult, MAX_QUEUE, resultsOf, type Result } from './moments';
	import { applyEvents, loadNotes, saveNotes, type Notes } from './notes';
	import { markSeen, seenTips, setTipsOff, tips, tipsOff, type Tip as TipT } from './tips';
	import { blocksOf, kindInfo, kinds, roleInfo, roles, type Card, type GameEvent, type Kind, type MatchView, type Role } from './types';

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
	const name = (id?: string) => (!id ? '?' : id === me ? 'você' : (people[id]?.name ?? 'Alguém').split(' ')[0]);
	const Name = (id?: string) => {
		const n = name(id);
		return n.charAt(0).toUpperCase() + n.slice(1);
	};
	const roleName = (r?: Role) => (r ? roleInfo[r].name : '?');
	// "Toque" on a phone, "clique" with a mouse.
	const mouse = new MediaQuery('(hover: hover) and (pointer: fine)');
	const tap = $derived(mouse.current ? 'clique' : 'toque');
	// An iPhone SE in Safari: everything a bit closer, so the choice at hand fits.
	const short = new MediaQuery('(max-height: 640px)');
	const fallbackUser = (id: string) => ({ id, name: '?', avatar_url: '' });

	const mine = $derived(match.players.find((p) => p.id === me));
	const myTurn = $derived(match.phase === 'turn' && match.turn === me && !match.me.out);
	const can = $derived(new Set(match.me.can));
	const topSeq = $derived(match.events.length ? match.events[match.events.length - 1].seq : 0);
	// The table waits on me: a window I may answer, my turn, a card to choose.
	const asks = $derived(can.size > 0 && match.phase !== 'over');
	// Which moment this is. It changes with every phase, even when the card looks the same.
	const moment = $derived(`${match.phase}:${match.step ?? topSeq}`);

	// ---- Talking to the server ----
	let error = $state('');
	let busy = $state(false);
	let confirmStop = $state(false);

	// When the table moves on, the buttons under a finger change what they do. For a moment
	// they do nothing: the second tap of a double tap was answering what was there before.
	const HOLD = 500;
	let still = $state(false);
	let heldTimer: ReturnType<typeof setTimeout> | undefined;
	function hold() {
		still = true;
		clearTimeout(heldTimer);
		heldTimer = setTimeout(() => (still = false), HOLD);
	}
	let heldFor = '';
	let asked = false;
	$effect.pre(() => {
		const m = moment;
		const a = asks;
		untrack(() => {
			if (m !== heldFor && (a || asked)) hold();
			heldFor = m;
			asked = a;
		});
	});
	onDestroy(() => clearTimeout(heldTimer));

	async function act(action: Record<string, unknown>, quiet = false) {
		if (!quiet) {
			if (busy || still) return false;
			error = '';
			busy = true;
		}
		try {
			// The server refuses an answer to a moment that is already gone.
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, { ...action, step: match.step }));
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

	$effect(() => {
		if (!error) return;
		const t = setTimeout(() => (error = ''), 5000);
		return () => clearTimeout(t);
	});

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
	const tick = setInterval(() => (now = Date.now()), 200);
	onDestroy(() => clearInterval(tick));

	const deadline = $derived(match.pending?.deadline);
	const remaining = $derived(deadline ? Math.max(0, Date.parse(deadline) - (now + offset)) : 0);
	const windowMs = $derived(match.options.react_seconds * 1000);

	// When the countdown ends, ask the server to close the window. The actor's phone asks
	// first; everyone else a moment later, in case that phone is asleep. It asks again while
	// the window is still open: with one person and bots, nobody else would.
	const due = $derived(deadline && remaining <= 0 ? deadline : '');
	const mineIsDue = $derived(match.pending?.actor === me);
	$effect(() => {
		if (!due) return;
		const ask = () => {
			act({ type: 'resolve' }, true);
			t = setTimeout(ask, 2000);
		};
		let t = setTimeout(ask, mineIsDue ? 0 : 400 + Math.random() * 900);
		return () => clearTimeout(t);
	});

	// ---- Choosing an action ----
	let choosing = $state<Kind | null>(null);
	let target = $state('');
	let guess = $state<Role | ''>('');
	const targets = $derived(match.players.filter((p) => p.id !== me && !p.out));
	const needsGuess = $derived(choosing === 'siege' && match.options.siege_guess);
	const ready = $derived(!!choosing && (!kindInfo[choosing].target || !!target) && (!needsGuess || !!guess));

	function choose(k: Kind) {
		if (!can.has(k) || busy || still) return;
		sound('tap');
		if (!kindInfo[k].target) {
			act({ type: k });
			return;
		}
		choosing = k;
		hold(); // the sheet's buttons come up under the same finger
		guess = '';
		target = targets.length === 1 ? targets[0].id : '';
	}
	// The guess comes after the target: with many rivals it is further down the sheet.
	let guessEl = $state<HTMLElement>();
	// Picking scrolls the sheet: the second tap of a double tap would fall on someone else.
	let pickedAt = 0;
	function pickTarget(id: string) {
		if (target && id !== target && performance.now() - pickedAt < 500) return;
		pickedAt = performance.now();
		target = id;
		sound('tap');
		if (needsGuess && !guess) guessEl?.scrollIntoView({ block: 'nearest', behavior: reducedMotion ? 'auto' : 'smooth' });
	}
	async function confirmAction() {
		if (!choosing || !ready) return;
		const a: Record<string, unknown> = { type: choosing, target };
		if (needsGuess) a.guess = guess;
		sending = true;
		if (await act(a)) choosing = null;
		sending = false;
	}
	$effect(() => {
		if (!myTurn) choosing = null;
	});

	// What the open cards say about each character: how many are in sight for me.
	const inSight = $derived.by(() => {
		const n: Record<string, number> = {};
		for (const p of match.players) for (const r of p.fallen) n[r] = (n[r] ?? 0) + 1;
		for (const c of match.me.hand) if (!c.lost) n[c.role] = (n[c.role] ?? 0) + 1;
		return n;
	});

	// What the target sheet shows. It keeps still from "Confirmar" on: the answer comes while it
	// is closing, and a rival who fell or a card turned up there would give the result away.
	let sending = $state(false);
	let sheet = $state.raw<{ targets: typeof targets; inSight: typeof inSight }>({ targets: [], inSight: {} });
	$effect.pre(() => {
		if (choosing && !sending) sheet = { targets, inSight };
	});

	// ---- My guesses about the rivals' cards (only on this phone) ----
	const seatIds = $derived(match.players.map((p) => p.id));
	let notes = $state<Notes>({});
	let noteSeq = 0;
	untrack(() => {
		const saved = loadNotes(room.code, seatIds, topSeq);
		notes = saved.notes;
		noteSeq = saved.seq;
	});
	$effect(() => {
		const top = topSeq;
		if (top <= noteSeq) return;
		const next = applyEvents(untrack(() => notes), match.events, noteSeq, me);
		noteSeq = top;
		notes = next;
		saveNotes(room.code, untrack(() => seatIds), top, next);
	});
	const noteOf = (id: string, i: number) => notes[id]?.[i] ?? null;
	function setNote(id: string, i: number, r: Role | null) {
		const p = match.players.find((x) => x.id === id);
		const list = [...(notes[id] ?? [])];
		while (list.length < (p?.standing ?? 0)) list.push(null);
		list[i] = r;
		notes = { ...notes, [id]: list };
		saveNotes(room.code, seatIds, noteSeq, notes);
		spinCard(id, i);
		sound('tap');
	}
	let spins = $state<Record<string, number>>({});
	const spinOf = (id: string, i: number) => spins[`${id}:${i}`] ?? 0;
	function spinCard(id: string, i: number) {
		const k = `${id}:${i}`;
		spins = { ...spins, [k]: (spins[k] ?? 0) + 1 };
	}
	let noting = $state<{ id: string; slot: number } | null>(null);
	const notingSeat = $derived(noting ? match.players.find((p) => p.id === noting!.id) : undefined);
	function openNote(id: string, slot: number) {
		spinCard(id, slot);
		sound('tap');
		noting = { id, slot };
	}
	// A rival who is out, or a match that ended, has nothing left to guess.
	$effect(() => {
		if (noting && (ended || !notingSeat || notingSeat.out || noting.slot >= notingSeat.standing)) noting = null;
	});
	const firstRival = $derived(match.players.find((p) => p.id !== me && !p.out)?.id);

	// ---- Losing a card, the Diplomacy ----
	let keep = $state<number[]>([]);
	$effect(() => {
		if (!can.has('keep')) keep = [];
	});
	function toggleKeep(id: number) {
		if (keep.includes(id)) keep = keep.filter((x) => x !== id);
		else keep = [...keep, id].slice(-match.me.keep); // one too many: the first picked gives way
		sound('tap');
	}
	const standing = $derived(match.me.hand.filter((c) => !c.lost));

	// Tapping one of my cards turns it over to show what that character does and blocks.
	let flipped = $state<number[]>([]);
	function flip(id: number) {
		flipped = flipped.includes(id) ? flipped.filter((x) => x !== id) : [...flipped, id];
		sound('tap');
	}
	// Owing a card: turn them all face up. A tap picks the one to lose; since it is lost for
	// good, a button that names it confirms.
	let giving = $state(0);
	$effect(() => {
		if (can.has('lose')) flipped = [];
		else giving = 0;
	});
	const givingCard = $derived(standing.find((c) => c.id === giving));
	const actsOf = (r: Role) => kinds.filter((k) => kindInfo[k].claim === r);
	// The action tiles: what everyone may do first, then what each character does.
	const everyoneKinds = kinds.filter((k) => !kindInfo[k].claim);
	const roleKinds = kinds.filter((k) => !!kindInfo[k].claim);
	// Whether an action brings coins in or costs them (the exchange does neither).
	const coinFlow = (k: Kind): 'gain' | 'spend' | null =>
		kindInfo[k].short.startsWith('+') ? 'gain' : kindInfo[k].short.startsWith('-') ? 'spend' : null;

	// Which characters I really hold, so the actions and blocks can say "truth" or "bluff".
	const held = $derived(new Set(standing.map((c) => c.role)));
	// Why an action I can't take now is off, in a few words (the server's Allowed rules).
	function offReason(k: Kind): string {
		if (!myTurn || can.has(k)) return '';
		const coins = mine?.coins ?? 0;
		const cost = kindInfo[k].cost ?? 0;
		if (coins < cost) return '';
		if (k !== 'siege' && match.options.forced_siege && coins >= 10) return 'só o Cerco';
		return '';
	}

	// ---- Reactions ----
	const pd = $derived(match.pending);
	const blocks = $derived(match.me.can.filter((c) => c.startsWith('block:')).map((c) => c.slice(6) as Role));

	function describePending(): string {
		if (!pd) return '';
		const k = kindInfo[pd.kind];
		const who = Name(pd.actor);
		let s = `${who} escolheu ${k.name}`;
		if (pd.target) s += ` contra ${pd.target === me ? 'você' : name(pd.target)}`;
		if (pd.claim) s += `, afirmando ser ${roleName(pd.claim)}`;
		return s + '.';
	}
	// What letting it pass means for me, on the button that does it.
	const pass = $derived.by((): { text: string; note?: string } => {
		const plain = { text: 'Deixar passar' };
		if (!pd) return plain;
		if (match.phase === 'challenge' && pd.target === me) return { text: 'Não duvidar', note: 'você ainda pode bloquear' };
		if (match.phase === 'block' && pd.target === me) {
			if (pd.kind === 'ambush') return { text: `Aceitar: perder ${mine?.standing === 1 ? 'sua última' : 'uma'} carta` };
			const n = Math.min(2, mine?.coins ?? 0);
			return n ? { text: `Aceitar: perder ${n} ${n === 1 ? 'moeda' : 'moedas'}` } : { ...plain, note: 'você não tem moedas' };
		}
		if (match.phase === 'block_challenge' && pd.actor === me)
			return { text: 'Aceitar o bloqueio', note: pd.kind === 'ambush' ? 'as 3 moedas já foram gastas' : undefined };
		return plain;
	});
	const question = $derived.by(() => {
		if (!pd) return '';
		switch (match.phase) {
			case 'challenge':
				return pd.actor === me ? 'Alguém vai duvidar de você?' : `Duvidar que ${name(pd.actor)} é ${roleName(pd.claim)}?`;
			case 'block':
				return pd.target === me ? 'Você quer bloquear?' : pd.kind === 'aid' ? 'Alguém bloqueia como Barão?' : `${Name(pd.target)} vai bloquear?`;
			case 'block_challenge':
				return pd.blocker === me
					? `Você bloqueou como ${roleName(pd.block_claim)}. Alguém vai duvidar?`
					: `${Name(pd.blocker)} bloqueia como ${roleName(pd.block_claim)}. Duvidar?`;
		}
		return '';
	});

	// ---- The table's story ----
	function eventText(e: GameEvent): string {
		const P = Name(e.player);
		const T = e.target === me ? 'você' : name(e.target);
		switch (e.type) {
			case 'declare':
				return `${P}: ${kindInfo[e.kind as Kind]?.name ?? e.kind}${e.target ? ` contra ${T}` : ''}${e.role ? ` (diz ser ${roleName(e.role)})` : ''}.`;
			case 'income':
				return `${P} fez a Colheita: +1.`;
			case 'coins':
				return e.kind === 'steal' ? (e.n ? `${P} saqueou ${e.n} de ${T}.` : `${P} saqueou ${T}, mas não rendeu nada.`) : `${P} ganhou ${e.n} ${e.n === 1 ? 'moeda' : 'moedas'}.`;
			case 'challenge':
				return e.ok ? `${P} duvidou de ${T}: era blefe!` : `${P} duvidou de ${T}, mas era verdade.`;
			case 'proved':
				return e.player === me
					? `Você mostrou ${roleName(e.role)}: a carta voltou para o baralho e você comprou outra.`
					: `${P} mostrou ${roleName(e.role)}: a carta voltou para o baralho e foi trocada por outra.`;
			case 'block':
				return `${P} bloqueia como ${roleName(e.role)}.`;
			case 'blocked':
				return e.player === me ? 'Seu bloqueio valeu.' : `O bloqueio de ${name(e.player)} valeu.`;
			case 'lose':
				return `${P} perdeu uma carta: ${roleName(e.role)}.`;
			case 'out':
				return `${P} perdeu todas as cartas.`;
			case 'siege':
				if (!e.role) return `${P} sitiou ${T}.`;
				return e.ok ? `${P} sitiou ${T} e acertou: ${roleName(e.role)}!` : `${P} sitiou ${T} chutando ${roleName(e.role)} e errou.`;
			case 'exchange':
				return `${P} trocou cartas com o baralho.`;
			case 'win':
				return `${P} venceu!`;
		}
		return '';
	}
	// Who won is not news until the last result had its time on the card.
	const story = $derived(
		match.events
			.filter((e) => ended || e.type !== 'win')
			.slice(-6)
			.reverse()
	);
	// Each player has a color, by seat, so their moves are easy to tell apart. Seven hues
	// spread around the wheel, all light enough to read on the night ground; gold is left
	// out, since it means "now".
	const seatColors = ['#ff8f7a', '#ffb35c', '#a8d672', '#5fd4b8', '#6fb6ff', '#b79cff', '#ff8fc8'];
	const colorOf = (id?: string) => {
		const i = match.players.findIndex((p) => p.id === id);
		return i < 0 ? 'inherit' : seatColors[i % seatColors.length];
	};
	// A history line split around the name of who made the move, to color only that name.
	function storyLine(e: GameEvent): { pre: string; who: string; post: string } {
		const t = eventText(e);
		for (const n of [Name(e.player), name(e.player), 'Seu']) {
			const i = e.player ? t.indexOf(n) : -1;
			if (i >= 0) return { pre: t.slice(0, i), who: n, post: t.slice(i + n.length) };
		}
		return { pre: t, who: '', post: '' };
	}
	// Some people would rather not follow every move: the history hides, and this phone
	// remembers the choice.
	const STORY = 'castles.story.hidden';
	let storyHidden = $state(false);
	untrack(() => {
		try {
			storyHidden = localStorage.getItem(STORY) === '1';
		} catch {
			/* private windows may refuse storage */
		}
	});
	function toggleStory() {
		storyHidden = !storyHidden;
		try {
			localStorage.setItem(STORY, storyHidden ? '1' : '0');
		} catch {
			/* private windows may refuse storage */
		}
	}

	// ---- What just happened ----
	// Each result shows on the card of the moment before the next question, unless that
	// question is mine: then it stays above it, small, and the buttons are there at once.
	let queue = $state.raw<Result[]>([]);
	let pinned = $state.raw<Result[]>([]);
	const showing = $derived(queue[0]);
	const ended = $derived(match.phase === 'over' && !showing);
	let told = untrack(() => topSeq);
	let toldMoment = '';
	$effect.pre(() => {
		const m = moment;
		const a = asks;
		const evs = match.events;
		untrack(() => {
			const news = resultsOf(evs.filter((e) => e.seq > told), name);
			told = topSeq;
			const next = news.length ? [...queue.filter((r) => !r.small), ...news].slice(-MAX_QUEUE) : queue;
			if (m !== toldMoment) pinned = a ? next : [];
			toldMoment = m;
			if (a) queue = [];
			else if (news.length) queue = next;
		});
	});
	$effect(() => {
		if (!showing) return;
		const t = setTimeout(() => (queue = queue.slice(1)), showing.hold);
		return () => clearTimeout(t);
	});
	// Nothing covers the last result of the match.
	const closing = $derived(match.phase === 'over' && !ended);
	$effect(() => {
		if (!closing) return;
		onmoment?.(true);
		return () => onmoment?.(false);
	});

	// Coins fly between seats and the treasury, and a seat that is hit shakes.
	let seatsEl = $state<HTMLUListElement>();
	let momentEl = $state<HTMLDivElement>();
	let air = $state<FlyingCoins>();
	let struck = $state('');
	let struckTimer: ReturnType<typeof setTimeout> | undefined;
	let flyingUntil = 0;
	let moved = untrack(() => topSeq);
	function strike(id = '', wait: number) {
		clearTimeout(struckTimer);
		struckTimer = setTimeout(() => {
			struck = id;
			struckTimer = setTimeout(() => (struck = ''), 1500);
		}, wait);
	}
	const seatOf = (id: string) => seatsEl?.querySelector<HTMLElement>(`[data-seat="${id}"]`);
	$effect(() => {
		const evs = match.events;
		untrack(() => {
			for (const e of evs) {
				if (e.seq <= moved) continue;
				const c = coinMove(e);
				if (c) {
					air?.fly(c.from ? seatOf(c.from)?.querySelector('.coins') : momentEl, c.to ? seatOf(c.to)?.querySelector('.coins') : momentEl, c.n);
					flyingUntil = Date.now() + 1000;
				}
				if (e.type === 'siege') strike(e.target, ms(700)); // once its coins are paid
				else if (e.type === 'lose' && e.kind !== 'siege') strike(e.player, 0);
			}
			moved = topSeq;
		});
	});
	onDestroy(() => clearTimeout(struckTimer));

	// With a full table the seats run off the side: whoever matters now is kept in view.
	const focused = $derived.by(() => {
		if (struck) return struck;
		if (match.phase === 'block' && pd?.target) return pd.target;
		if (match.phase === 'block_challenge' && pd?.blocker) return pd.blocker;
		if (match.phase === 'lose' && match.loser) return match.loser;
		return match.phase === 'over' ? (match.winner ?? '') : match.turn;
	});
	$effect(() => {
		const id = focused;
		const t = setTimeout(
			() => {
				const li = seatOf(id);
				if (!li || !seatsEl) return;
				seatsEl.scrollTo({ left: li.offsetLeft - (seatsEl.clientWidth - li.offsetWidth) / 2, behavior: reducedMotion ? 'auto' : 'smooth' });
			},
			struck ? 0 : Math.max(0, flyingUntil - Date.now())
		);
		return () => clearTimeout(t);
	});

	// Someone reading the history further down sees when the table asks them something.
	$effect(() => {
		void moment;
		if (asks) momentEl?.scrollIntoView({ block: 'nearest', behavior: reducedMotion ? 'auto' : 'smooth' });
	});

	// The hand and the history stay under the card of the moment, which grows and shrinks:
	// they glide to their new place instead of jumping, passing under it.
	let handEl = $state<HTMLElement>();
	let storyEl = $state<HTMLElement>();
	let tops: { el: HTMLElement; top: number }[] = [];
	const layout = $derived(`${moment} ${asks} ${showing?.seq} ${ended}`);
	$effect.pre(() => {
		void layout;
		tops = untrack(() => [handEl, storyEl]).flatMap((el) => (el ? [{ el, top: el.offsetTop }] : []));
	});
	$effect(() => {
		void layout;
		for (const { el, top } of tops) {
			const by = el.isConnected ? top - el.offsetTop : 0;
			if (by && !reducedMotion) el.animate([{ transform: `translateY(${by}px)` }, { transform: 'none' }], { duration: 260, easing: 'ease-out' });
		}
	});

	// The first cards come one by one; a page opened later finds them on the table.
	let dealing = $state(untrack(() => !match.events.length && match.phase === 'turn'));
	const dealt = setTimeout(() => (dealing = false), 2000);
	onDestroy(() => clearTimeout(dealt));

	// A card that falls turns over in its seat, from its back to its face.
	function turnOver(_: Element) {
		return {
			delay: ms(250),
			duration: ms(500),
			easing: cubicOut,
			css: (t: number) => `transform: perspective(240px) rotateY(${(1 - t) * 180}deg) scale(${1 + 0.25 * Math.sin(t * Math.PI)})`
		};
	}

	// A sound and a buzz for the moments that matter to me.
	let lastSeq = $state(-1);
	$effect(() => {
		const evs = match.events;
		const top = evs.length ? evs[evs.length - 1].seq : 0;
		if (lastSeq < 0) {
			lastSeq = top;
			return;
		}
		for (const e of evs) {
			if (e.seq <= lastSeq) continue;
			if (e.type === 'lose' && e.player === me) {
				sound('lose');
				haptic('warning');
			} else if (e.type === 'lose' || e.type === 'siege') sound('reveal');
			else if (e.type === 'challenge') sound('vote');
		}
		lastSeq = top;
	});
	let wasEnded = untrack(() => match.phase === 'over');
	$effect(() => {
		if (ended && !wasEnded) sound('win');
		wasEnded = ended;
	});
	// My card that just fell, marked while it turns grey.
	let fallen = $state(0);
	let fallenTimer: ReturnType<typeof setTimeout> | undefined;
	let lostIds: number[] | null = null;
	$effect(() => {
		const ids = match.me.hand.filter((c) => c.lost).map((c) => c.id);
		untrack(() => {
			const id = lostIds && ids.find((x) => !lostIds!.includes(x));
			lostIds = ids;
			if (!id) return;
			fallen = id;
			clearTimeout(fallenTimer);
			fallenTimer = setTimeout(() => (fallen = 0), 900);
		});
	});
	onDestroy(() => clearTimeout(fallenTimer));
	// A claim of mine that was doubted and held: the card I showed went back into the
	// deck and a fresh one took its place. Marked for a moment, or the swap goes unseen.
	let fresh = $state<number | null>(null);
	let freshTimer: ReturnType<typeof setTimeout> | undefined;
	let handIds: number[] | null = null;
	let provedSeq = -1;
	$effect(() => {
		const ids = match.me.hand.map((c) => c.id);
		const evs = match.events;
		const top = evs.length ? evs[evs.length - 1].seq : 0;
		untrack(() => {
			const before = handIds;
			const swapped = evs.some((e) => e.seq > provedSeq && e.type === 'proved' && e.player === me);
			handIds = ids;
			const first = provedSeq < 0;
			provedSeq = top;
			if (first || !before || !swapped) return;
			const id = ids.find((x) => !before.includes(x));
			if (id === undefined) return;
			fresh = id;
			clearTimeout(freshTimer);
			freshTimer = setTimeout(() => (fresh = null), 6000);
		});
	});
	onDestroy(() => clearTimeout(freshTimer));
	let wasMyTurn = false;
	$effect(() => {
		if (myTurn && !wasMyTurn) {
			sound('turn');
			haptic('select');
		}
		wasMyTurn = myTurn;
	});

	// ---- Tutorial and tips ----
	const INTRO = 'castles.intro.seen';
	let showIntro = $state(false);
	let showRef = $state(false);
	let off = $state(tipsOff());
	let seen = $state(seenTips());
	// The walkthrough opens once, on the first match this phone sees (if the host left the
	// tips on). It waits for a moment with no clock behind it: this player's turn, which has
	// no limit and holds the table.
	let introDue = untrack(() => {
		try {
			return match.options.tips && localStorage.getItem(INTRO) !== '1';
		} catch {
			return match.options.tips;
		}
	});
	$effect(() => {
		if (introDue && !match.me.out && (myTurn || (!match.options.react_seconds && match.phase !== 'over'))) {
			introDue = false;
			showIntro = true;
		}
	});
	function closeIntro() {
		showIntro = false;
		try {
			localStorage.setItem(INTRO, '1');
		} catch {
			/* private windows may refuse storage */
		}
	}
	// "Ver o tutorial" in the reference: the walkthrough opens once the reference has gone
	// and handed the focus back, so the focus lands in the walkthrough.
	let introNext = false;
	function refGone() {
		if (!introNext) return;
		introNext = false;
		showIntro = true;
	}
	const dialogOpen = $derived(showIntro || showRef || !!choosing || !!noting || confirmStop);
	// Safari paints the strip under its bottom bar with the color of what is fixed there, and
	// keeps a sheet's parchment after the sheet is gone. A thin strip of the page's own
	// ground, for a moment, gives the color back.
	let ground = $state(false);
	let wasOpen = false;
	$effect(() => {
		if (dialogOpen) {
			wasOpen = true;
			return;
		}
		if (!wasOpen) return;
		wasOpen = false;
		ground = true;
		const t = setTimeout(() => (ground = false), 1500);
		return () => {
			clearTimeout(t);
			ground = false;
		};
	});
	// Never over a dialog.
	const tip = $derived.by((): TipT | null => {
		if (!match.options.tips || off || dialogOpen || showing || match.phase === 'over') return null;
		return tips.find((t) => !seen.has(t.id) && t.when(match, me)) ?? null;
	});
	function tipOk() {
		if (!tip) return;
		seen = new Set([...seen, tip.id]);
		markSeen(seen);
	}
	function tipsAllOff() {
		off = true;
		setTipsOff(true);
	}
	function toggleTips() {
		off = !off;
		setTipsOff(off);
		if (!off) seen = new Set();
	}

	// Escape, and Android's back (which sends one), closes the dialog on top. Each dialog
	// takes it while the focus is inside (the dialog action); this catches it when the focus
	// fell back to the page, as when a button goes away under it. Another dialog with the
	// focus (the room's chat) handles its own.
	function onKey(e: KeyboardEvent) {
		if (e.key !== 'Escape' || !dialogOpen) return;
		if (e.target instanceof Element && e.target.closest('[aria-modal="true"]')) return;
		if (showIntro) closeIntro();
		else if (showRef) showRef = false;
		else if (confirmStop) confirmStop = false;
		else if (noting) noting = null;
		else choosing = null;
	}

	// ---- The end ----
	const ranking = $derived.by(() => {
		if (match.phase !== 'over') return [];
		// The server keeps the whole order; the story only keeps its last lines.
		const outOrder = match.out ? [...match.out] : match.events.filter((e) => e.type === 'out').map((e) => e.player!);
		const rest = match.players.map((p) => p.id).filter((id) => id !== match.winner && !outOrder.includes(id));
		return [match.winner!, ...rest, ...outOrder.reverse()].filter(Boolean);
	});
	const handOf = (id: string): Card[] => match.hands?.[id] ?? [];
	const how = $derived(match.phase === 'over' ? lastResult(match.events, name) : '');
</script>

<svelte:window onkeydown={onKey} />

<div class="ct ct-theme">
	<Scenery />
	<header class="bar">
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		<Title size={20} />
		<span class="bar-actions">
			<button class="pill" onclick={() => (showRef = true)} aria-label="Personagens e regras">?</button>
			<button class="pill" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'} aria-pressed={feel.sound}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
			<button class="pill chat" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
				<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
			</button>
		</span>
	</header>

	<ul class="seats" class:dealing aria-label="Lordes na mesa" data-tip="seats" bind:this={seatsEl}>
		{#each match.players as p (p.id)}
			{@const pickable = !!choosing && kindInfo[choosing].target && !p.out && p.id !== me}
			{@const notable = p.id !== me && !p.out && !ended}
			<li data-seat={p.id} class:turn={p.id === match.turn && !ended} class:out={p.out} class:struck={struck === p.id} class:picked={pickable && target === p.id} class:pickable>
				<button
					class="seat"
					onclick={() => (pickable ? ((target = p.id), sound('tap')) : onplayer?.(p.id))}
					aria-label="{Name(p.id)}: {p.out ? 'fora' : `${p.standing} ${p.standing === 1 ? 'carta' : 'cartas'}, ${p.coins} moedas`}"
				>
					<Avatar user={people[p.id] ?? fallbackUser(p.id)} size={short.current ? 30 : 40} radius={20} online={people[p.id]?.online} />
					<span class="who" style="color: {colorOf(p.id)}">{p.id === me ? 'Você' : name(p.id)}</span>
					<span class="coins"><span class="coin" aria-hidden="true"></span><Count value={p.coins} /></span>
				</button>
				<span class="keep" data-tip={p.id === firstRival ? 'notes' : undefined}>
					{#if ended && match.hands}
						<!-- The match is over: every hand is shown, the cards that fell dimmed. -->
						{#each handOf(p.id) as c (c.id)}
							<span class="mini" title={roleName(c.role)}><RoleCard role={c.role} size={44} dim={c.lost} /></span>
						{/each}
					{:else}
					{#each Array(p.standing) as _, i (i)}
						{#if notable}
							<button
								class="mini"
								onclick={() => openNote(p.id, i)}
								aria-label="Palpite para a carta {i + 1} de {name(p.id)}: {noteOf(p.id, i) ? roleName(noteOf(p.id, i)!) : 'nenhum'}"
							>
								<NoteCard role={noteOf(p.id, i)} height={44} spin={spinOf(p.id, i)} />
							</button>
						{:else}
							<span class="mini"><CardBack size={44} /></span>
						{/if}
					{/each}
					{#each p.fallen as r, i (i)}
						<span class="mini two" title="{roleName(r)}, à vista" in:turnOver>
							<span class="up"><RoleCard role={r} size={44} dim /></span>
							<span class="down" aria-hidden="true">{#if p.id === me}<CardBack size={44} />{:else}<NoteCard height={44} />{/if}</span>
						</span>
					{/each}
					{/if}
				</span>
			</li>
		{/each}
	</ul>

	{#if ended}
		<section class="over" in:fly={{ y: 20, duration: ms(400) }}>
			{#if match.winner}
				<div class="champion">
					<span class="crown" aria-hidden="true"><ActionIcon kind="tax" size={30} /></span>
					<span class="champ-av"><Avatar user={people[match.winner] ?? fallbackUser(match.winner)} size={short.current ? 48 : 72} radius={36} /></span>
				</div>
			{/if}
			<h1>{match.winner === me ? 'Você venceu!' : `${Name(match.winner)} venceu!`}</h1>
			{#if how}<p class="how">{how}</p>{/if}
			{#if match.winner && handOf(match.winner).length}
				<div class="champ-cards" aria-label="Cartas de {name(match.winner)}">
					{#each handOf(match.winner) as c (c.id)}
						<span class="champ-card" class:lost={c.lost}>
							<RoleCard role={c.role} size={64} dim={c.lost} />
							<span class="small">{roleName(c.role)}{c.lost ? ', perdida' : ''}</span>
						</span>
					{/each}
				</div>
			{/if}
			{#if isHost}
				<button class="ctx-btn ctx-gold" onclick={stop}>Jogar de novo</button>
			{:else}
				<p class="muted center">Esperando o host começar outra partida.</p>
			{/if}
			<button class="ctx-btn ctx-ghost" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
			<ol class="ranking">
				{#each ranking as id, i (id)}
					<li>
						<span class="place">{i + 1}º</span>
						<Avatar user={people[id] ?? fallbackUser(id)} size={32} radius={16} />
						<span class="rname">{Name(id)}</span>
						<span class="rcards">
							{#each handOf(id) as c (c.id)}<RoleCard role={c.role} size={36} dim={c.lost} />{/each}
						</span>
					</li>
				{/each}
			</ol>
		</section>
		{@render history()}
	{:else}
		<!-- The card of the moment, always here: what just happened, then what's happening now.
		     The hand comes right under it. The actions only show on my turn, between the two,
		     so they are in reach on a short phone. -->
		<div class="moment" data-tip="react" aria-live="polite" bind:this={momentEl}>
		{#if showing}
			{#key showing.seq}
				<section class="now result ct-vellum" in:fade={{ duration: ms(180) }}>
					{#if showing.cards.length}
						<div class="shown">
							{#each showing.cards as c, i (i)}
								<span class="shown-card" class:fell={c.lost}>
									<span class="shown-face" style="--d: {i * 250}ms"><RoleCard role={c.role} size={72} /></span>
									<span class="small">{c.label}</span>
								</span>
							{/each}
						</div>
					{/if}
					<p class="headline">{showing.text}</p>
				</section>
			{/key}
		{:else if match.phase === 'turn'}
			<div class="turn-head" class:mine-turn={myTurn} class:ct-vellum={myTurn}>
				{@render before()}
				<div class="sec-head">
					<p class="headline">{myTurn ? 'Sua vez.' : `Vez de ${name(match.turn)}.`}</p>
					{#if !match.me.out}<span class="small muted">{myTurn ? 'escolha uma ação' : 'espere a sua'}</span>{/if}
				</div>
			</div>
		{:else}
		<section class="now ct-vellum">
			{@render before()}
			{#if match.phase === 'lose'}
				{#if match.loser === me}
					{#if !pinned.length}
						<p class="desc">{match.me.owe === 'challenge' ? 'Você perdeu a disputa.' : match.me.owe === 'ambush' ? 'Emboscada!' : 'Cerco!'}</p>
					{/if}
					<p class="headline">Escolha qual carta perder.</p>
					<button class="ctx-btn ctx-danger" data-tip-clear disabled={busy || !givingCard} onclick={() => act({ type: 'lose', card: giving })}>
						{givingCard ? `Perder ${roleName(givingCard.role)}` : `${mouse.current ? 'Clique' : 'Toque'} em uma carta`}
					</button>
				{:else}
					<p class="headline">{Name(match.loser)} escolhe qual carta perder.</p>
				{/if}
			{:else if match.phase === 'exchange'}
				{#if can.has('keep')}
					<p class="headline">Diplomacia: fique com {match.me.keep} {match.me.keep === 1 ? 'carta' : 'cartas'}.</p>
					<button class="ctx-btn ctx-gold" data-tip-clear disabled={busy || keep.length !== match.me.keep} onclick={() => act({ type: 'keep', cards: keep })}>
						{match.me.keep === 1 ? 'Ficar com essa' : 'Ficar com essas'}
					</button>
				{:else}
					<p class="headline">{Name(pd?.actor)} está trocando cartas.</p>
				{/if}
			{:else if pd}
				<p class="desc">{describePending()}</p>
				<p class="headline">{question}</p>
				{#if deadline}
					<div class="timer" data-tip="timer" role="progressbar" aria-label="Tempo para reagir" aria-valuenow={Math.ceil(remaining / 1000)} aria-valuemin="0" aria-valuemax={match.options.react_seconds}>
						<span style="width: {windowMs ? Math.min(100, (remaining / windowMs) * 100) : 0}%"></span>
					</div>
				{/if}
				{#if can.has('pass')}
					<!-- The tips leave these buttons clear (Tip.svelte). They come up
					     faded while they are still (see hold). -->
					{#key moment}
					<div class="reacts" data-tip-clear in:fade={{ duration: ms(HOLD) }}>
						{#if can.has('challenge')}
							<button class="ctx-btn ctx-danger" disabled={busy} onclick={() => act({ type: 'challenge' })}>Duvidar</button>
						{/if}
						{#each blocks as r (r)}
							<button class="ctx-btn ctx-block" disabled={busy} onclick={() => act({ type: 'block', claim: r })}>
								<RoleArt role={r} size={22} />Bloquear como {roleName(r)}
								<span class="tag" class:truth={held.has(r)}>{held.has(r) ? 'você tem' : 'blefe'}</span>
							</button>
						{/each}
						<button class="ctx-btn ctx-ghost" disabled={busy} onclick={() => act({ type: 'pass' })}>
							<span class="pass">{pass.text}{#if pass.note}<span class="small muted">{pass.note}</span>{/if}</span>
						</button>
					</div>
					{/key}
				{:else if pd.waiting.length}
					<p class="muted small">Esperando {pd.waiting.map((id) => name(id)).join(', ')}.</p>
				{/if}
			{/if}
		</section>
		{/if}
		</div>

		{#if error && !choosing}<p class="error" role="alert">{error}</p>{/if}

		{#if myTurn}{@render actionsBlock()}{/if}

		<!-- My cards -->
		<section class="mine" class:dealing data-tip="hand" aria-label="Suas cartas" bind:this={handEl}>
			<div class="mine-head">
				<span class="ctx-label">{match.me.out ? 'Você perdeu suas cartas' : 'Suas cartas'}</span>
				{#if !match.me.out && !myTurn}{@render purse()}{/if}
			</div>
			{#if can.has('keep')}
				<div class="cards">
					{#each [...standing, ...match.me.drawn] as c (c.id)}
						<button class="card ct-vellum" class:sel={keep.includes(c.id)} onclick={() => toggleKeep(c.id)} aria-pressed={keep.includes(c.id)}>
							<RoleCard role={c.role} size={92} />
							<span>{roleName(c.role)}</span>
							<span class="from">{match.me.drawn.some((d) => d.id === c.id) ? 'do baralho' : 'sua'}</span>
						</button>
					{/each}
				</div>
			{:else}
				<div class="cards">
					{#each match.me.hand as c (c.id)}
						{@const losing = can.has('lose') && !c.lost}
						{@const over = !c.lost && flipped.includes(c.id)}
						<!-- A lost card is public: it stays face up and can't be turned over. -->
						<button
							class="card ct-vellum"
							class:lost={c.lost}
							class:losing
							class:giving={losing && giving === c.id}
							class:falling={fallen === c.id}
							class:fresh={fresh === c.id}
							disabled={c.lost || (busy && losing)}
							onclick={() => (losing ? ((giving = c.id), sound('tap')) : flip(c.id))}
							aria-pressed={c.lost ? undefined : losing ? giving === c.id : over}
							aria-label={c.lost
								? `${roleName(c.role)}, perdida, à vista de todos`
								: losing
									? `Escolher ${roleName(c.role)} para perder`
									: over
										? `Carta escondida: ${tap} para mostrar`
										: `${roleName(c.role)}: ${tap} para esconder`}
						>
							{#if c.lost}<span class="ribbon">perdida</span>{:else if fresh === c.id}<span class="ribbon new" transition:fade={{ duration: ms(200) }}>nova</span>{/if}
							<span class="flip" class:over style="--flip: {ms(500)}ms">
								<span class="face front" aria-hidden={over}>
									<RoleCard role={c.role} size={84} dim={c.lost} />
									<span class="front-name">{roleName(c.role)}</span>
									<span class="acts-list">
										{#each actsOf(c.role) as k (k)}
											<span class="act-row" class:usable={myTurn && can.has(k)}>
												<ActionIcon kind={k} size={16} />{kindInfo[k].name} <b>{kindInfo[k].short}</b>
											</span>
										{/each}
										{#each blocksOf[c.role] as k (k)}
											<span class="act-row block"><ActionIcon kind={k} size={16} />Bloqueia {kindInfo[k].name}</span>
										{/each}
									</span>
								</span>
								<!-- Turned over, the card hides who it is from anyone peeking at the phone. -->
								<span class="face back" aria-hidden={!over}>
									<span class="q">?</span>
									<span class="small muted">{tap} para mostrar</span>
								</span>
							</span>
						</button>
					{/each}
				</div>
			{/if}
		</section>

		{@render history()}

		{#if isHost && match.phase !== 'over'}
			<button class="link" onclick={() => (confirmStop = true)}>Encerrar partida</button>
		{/if}
	{/if}
</div>
<div class="ct-theme"><FlyingCoins bind:this={air} /></div>
{#if ground}<div class="ground" aria-hidden="true"></div>{/if}

{#snippet before()}
	<!-- The result I didn't get to see on its own, because the table was already asking me. -->
	{#if pinned.length}<p class="before">{pinned.map((r) => r.text).join(' ')}</p>{/if}
{/snippet}

{#snippet purse()}
	<span class="coins big" data-tip="coins" aria-label="Suas moedas: {mine?.coins ?? 0}"><span class="coin" aria-hidden="true"></span><Count value={mine?.coins ?? 0} /></span>
{/snippet}

{#snippet history()}
		{#if story.length}
			<section class="story" bind:this={storyEl} aria-label="Histórico do jogo">
				<button class="ctx-btn ctx-ghost story-toggle" onclick={toggleStory} aria-expanded={!storyHidden}>
					<svg viewBox="0 0 24 24" width="20" height="20" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
						<path d="M2 12s3.6-7 10-7 10 7 10 7-3.6 7-10 7S2 12 2 12z" /><circle cx="12" cy="12" r="3" />
						{#if !storyHidden}<path d="M3 3l18 18" />{/if}
					</svg>
					{storyHidden ? 'Ver histórico do jogo' : 'Esconder histórico do jogo'}
				</button>
				{#if !storyHidden}
					<ol transition:slide={{ duration: ms(200) }}>
						{#each story as e (e.seq)}
							{@const l = storyLine(e)}
							<li in:fade={{ duration: ms(200) }}>{l.pre}<b style="color: {colorOf(e.player)}">{l.who}</b>{l.post}</li>
						{/each}
					</ol>
				{/if}
			</section>
		{/if}
{/snippet}

{#snippet actionsBlock()}
		<!-- The actions' header carries my coins, since that is what they spend and earn. -->
		<div class="sec-head acts-head" in:fade={{ duration: ms(HOLD) }}>
			<span class="ctx-label">Ações</span>
			{@render purse()}
		</div>
		<!-- What any player may do first, then the characters' actions, three to a row; all of
		     them shown even when they can't be used now. -->
		<section class="actions" data-tip="actions" aria-label="Ações" in:fade={{ duration: ms(HOLD) }}>
			<div class="arow" role="group" aria-label="Ações de qualquer jogador">
				{#each everyoneKinds as k (k)}{@render actTile(k)}{/each}
			</div>
			<div class="arow" role="group" aria-label="Ações de personagens">
				{#each roleKinds as k (k)}{@render actTile(k)}{/each}
			</div>
		</section>
{/snippet}

{#snippet actTile(k: Kind)}
	{@const info = kindInfo[k]}
	{@const why = offReason(k)}
	{@const truth = !!info.claim && held.has(info.claim)}
	{@const flow = coinFlow(k)}
	<button
		class="act"
		class:claim={!!info.claim}
		data-tip="act-{k}"
		disabled={!myTurn || !can.has(k) || busy}
		onclick={() => choose(k)}
		aria-label="{info.name}, {info.short}{flow === 'gain' ? ' moedas' : flow === 'spend' ? ' moedas' : ''}{info.claim ? `, ${roleName(info.claim)}: ${truth ? 'você tem' : 'blefe'}` : ', qualquer jogador'}{why ? `, ${why}` : ''}"
	>
		{#if flow}
			<!-- What it does to my coins: +X or -X, the same neutral look either way. -->
			<span class="flow" aria-hidden="true">{info.short}<span class="coin"></span></span>
		{/if}
		<span class="aicon"><ActionIcon kind={k} size={22} /></span>
		<span class="aname">{info.name}</span>
		{#if why}
			<span class="aclaim why">{why}</span>
		{:else if info.claim}
			<span class="aclaim" class:truth>
				{#if truth}<svg class="tick" viewBox="0 0 12 12" aria-hidden="true"><path d="M2 6.5l2.6 2.5L10 3.5" /></svg>{/if}{roleName(info.claim)}
			</span>
		{:else}
			<span class="aclaim free">Qualquer jogador</span>
		{/if}
	</button>
{/snippet}

{#if choosing}
	<div
		class="veil ct-theme"
		role="dialog"
		aria-modal="true"
		aria-labelledby="ct-pick-title"
		use:dialog={() => (choosing = null)}
		transition:fade={{ duration: ms(150) }}
	>
		<button class="close-area" aria-label="Cancelar" onclick={() => (choosing = null)}></button>
		<div class="sheet has-foot ct-vellum" in:fly={{ y: 60, duration: ms(240) }}>
			<h2 id="ct-pick-title" class="pick-title"><ActionIcon kind={choosing} size={24} />{kindInfo[choosing].name}</h2>
			<p class="muted small">{kindInfo[choosing].text}</p>
			<p class="label">Contra quem?</p>
			<div class="targets">
				{#each sheet.targets as p (p.id)}
					<button class="tgt" class:sel={target === p.id} onclick={() => pickTarget(p.id)} aria-pressed={target === p.id}>
						<Avatar user={people[p.id] ?? fallbackUser(p.id)} size={32} radius={16} />
						<span class="tname">{name(p.id)}</span>
						<span class="tinfo small">
							{p.standing} {p.standing === 1 ? 'carta' : 'cartas'} · {p.coins} {p.coins === 1 ? 'moeda' : 'moedas'}
							{#if choosing === 'steal' && p.coins < 2}<span class="twarn">{p.coins ? 'só rende 1' : 'nada para saquear'}</span>{/if}
						</span>
					</button>
				{/each}
			</div>
			{#if needsGuess}
				<div class="guessing" bind:this={guessEl}>
				<p class="label">Qual personagem {target ? name(target) : 'o alvo'} tem na mão?</p>
				<div class="guesses" data-tip="guess">
					{#each roles as r (r)}
						{@const gone = (sheet.inSight[r] ?? 0) >= match.copies}
						<button class="guess" class:sel={guess === r} onclick={() => ((guess = r), sound('tap'))} aria-pressed={guess === r}>
							<RoleArt role={r} size={36} dim={gone} />
							<span>{roleName(r)}</span>
							<span class="small muted">{sheet.inSight[r] ?? 0}/{match.copies} à vista</span>
							{#if target && notes[target]?.includes(r)}<span class="mynote">seu palpite</span>{/if}
						</button>
					{/each}
				</div>
				<p class="muted small">Errou? As 7 moedas se perdem e o alvo fica com as cartas.</p>
				</div>
			{/if}
			<!-- Always in reach, however long the list above: a short phone scrolls the list. -->
			<div class="foot">
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<button class="ctx-btn ctx-gold" disabled={!ready || busy} onclick={confirmAction}>{!target ? 'Escolha o alvo' : ready ? 'Confirmar' : 'Escolha o palpite'}</button>
				<button class="ctx-btn ctx-ghost" onclick={() => (choosing = null)}>Cancelar</button>
			</div>
		</div>
	</div>
{/if}

{#if noting && notingSeat}
	{@const cur = noteOf(noting.id, noting.slot)}
	<div
		class="veil ct-theme"
		role="dialog"
		aria-modal="true"
		aria-labelledby="ct-note-title"
		use:dialog={() => (noting = null)}
		transition:fade={{ duration: ms(150) }}
	>
		<button class="close-area" aria-label="Fechar" onclick={() => (noting = null)}></button>
		<div class="sheet ct-vellum" in:fly={{ y: 60, duration: ms(240) }}>
			<h2 id="ct-note-title">Palpite: {name(noting.id)}</h2>
			<p class="muted small">Quem você acha que está nas cartas de {name(noting.id)}? Só você vê. Não é obrigatório.</p>
			<div class="note-cards">
				{#each Array(notingSeat.standing) as _, i (i)}
					<button class="note-pick" class:sel={noting.slot === i} onclick={() => ((noting = { id: noting!.id, slot: i }), spinCard(noting!.id, i))} aria-pressed={noting.slot === i} aria-label="Carta {i + 1}">
						<NoteCard role={noteOf(noting.id, i)} height={78} spin={spinOf(noting.id, i)} />
						<span class="small">Carta {i + 1}</span>
					</button>
				{/each}
				{#each notingSeat.fallen as r, i (i)}
					<span class="note-pick open">
						<RoleCard role={r} size={78} dim />
						<span class="small muted">perdida</span>
					</span>
				{/each}
			</div>
			<div class="guesses">
				{#each roles as r (r)}
					{@const gone = (inSight[r] ?? 0) >= match.copies}
					<button class="guess" class:sel={cur === r} onclick={() => setNote(noting!.id, noting!.slot, r)} aria-pressed={cur === r}>
						<RoleArt role={r} size={36} dim={gone} />
						<span>{roleName(r)}</span>
						<span class="small muted">{inSight[r] ?? 0}/{match.copies} à vista</span>
					</button>
				{/each}
				<button class="guess" class:sel={!cur} onclick={() => setNote(noting!.id, noting!.slot, null)} aria-pressed={!cur}>
					<span class="qmark" aria-hidden="true">?</span>
					<span>Não sei</span>
					<span class="small muted">limpar</span>
				</button>
			</div>
			<button class="ctx-btn ctx-gold" onclick={() => (noting = null)}>Pronto</button>
		</div>
	</div>
{/if}

{#if showIntro}
	<Intro options={match.options} onclose={closeIntro} />
{/if}

{#if showRef}
	<Reference
		options={match.options}
		copies={match.copies}
		tipsOff={off}
		ontips={toggleTips}
		onclose={() => (showRef = false)}
		onintro={() => ((introNext = true), (showRef = false))}
		ongone={refGone}
	/>
{/if}

{#if tip}
	{#key tip.id}
		<Tip {tip} onok={tipOk} onoff={tipsAllOff} />
	{/key}
{/if}

{#if confirmStop}
	<div class="veil center ct-theme" role="dialog" aria-modal="true" aria-labelledby="ct-stop-title" use:dialog={() => (confirmStop = false)}>
		<div class="sheet small-sheet ct-vellum">
			<h2 id="ct-stop-title">Encerrar a partida?</h2>
			<p class="muted">Todo mundo volta para o lobby e a partida não conta.</p>
			<button class="ctx-btn ctx-danger" onclick={stop}>Encerrar</button>
			<button class="ctx-btn ctx-ghost" onclick={() => (confirmStop = false)}>Continuar jogando</button>
		</div>
	</div>
{/if}

<style>
	/* Tokens and the shared pieces (ctx-*) live in theme.css; see docs/games/castles/style.md.
	   Raised (an edge under it) = tappable. Flat = information. */
	.ct {
		position: relative;
		background: radial-gradient(130% 70% at 70% 0%, #241f33, var(--ink-900) 60%);
		min-height: 100dvh;
		max-width: 560px;
		margin: 0 auto;
		padding: calc(8px + var(--safe-top)) 14px calc(28px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
		overflow-x: hidden;
	}
	/* Everything sits above the scenery. */
	.ct > * {
		position: relative;
		z-index: 1;
	}
	@media (max-height: 640px) {
		.ct {
			gap: 8px;
			padding-top: calc(4px + var(--safe-top));
		}
		.ct .bar {
			height: 48px;
		}
		.ct .now {
			padding-block: 12px 8px;
			gap: 8px;
		}
	}
	/* What the hand glides under. */
	.ct .moment,
	.ct .acts-head,
	.ct .actions {
		z-index: 2;
	}
	:global(body:has(.ct)) {
		background: #14121b;
	}
	.ground {
		position: fixed;
		inset: auto 0 0;
		z-index: 46;
		height: 6px;
		background: #14121b;
		pointer-events: none;
	}

	/* ---- Header ---- */
	.bar {
		height: 52px;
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
		color: var(--fg);
	}
	.bar-actions {
		display: flex;
		gap: 8px;
	}
	.pill {
		position: relative;
		width: 44px;
		height: 44px;
		border-radius: var(--r-md);
		border: 2px solid var(--line);
		background: var(--tile);
		color: var(--fg);
		display: flex;
		align-items: center;
		justify-content: center;
		font: inherit;
		font-family: var(--display);
		font-weight: 800;
		font-size: 19px;
		box-shadow: 0 3px 0 var(--tile-edge);
		margin-bottom: 3px;
		cursor: pointer;
		transition:
			transform 80ms ease,
			box-shadow 80ms ease;
	}
	.pill:active {
		transform: translateY(2px);
		box-shadow: 0 1px 0 var(--tile-edge);
	}
	.badge {
		position: absolute;
		top: -6px;
		right: -6px;
		min-width: 18px;
		height: 18px;
		padding: 0 4px;
		border-radius: 999px;
		background: var(--crimson);
		color: #fff;
		font-family: inherit;
		font-size: 11px;
		font-weight: 800;
		display: flex;
		align-items: center;
		justify-content: center;
	}

	/* ---- Seats: flat panels (information); the little cards in them are raised ---- */
	.seats {
		list-style: none;
		margin: 0 -14px;
		padding: 2px 14px 6px;
		display: flex;
		gap: 6px;
		overflow-x: auto;
		scrollbar-width: none;
	}
	/* Seats share the row evenly; when they reach their widest, the auto margins keep them
	   centered, and when there are too many they scroll from the first one. */
	.seats li:first-child {
		margin-left: auto;
	}
	.seats li:last-child {
		margin-right: auto;
	}
	.seats li {
		flex: 1 0 80px;
		max-width: 112px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		padding: 4px 4px 7px;
		border-radius: var(--r-md);
		border: 2px solid transparent;
		background: rgba(29, 26, 39, 0.85);
	}
	/* Whose turn: a gilt frame and a pennant on top. */
	.seats li.turn {
		border-color: var(--gilt);
		background: linear-gradient(rgba(232, 181, 77, 0.16), rgba(29, 26, 39, 0.9) 60%);
	}
	.seats li.turn::before {
		content: '';
		position: absolute;
		top: -2px;
		left: 50%;
		width: 16px;
		height: 10px;
		margin-left: -8px;
		background: var(--gilt);
		clip-path: polygon(0 0, 100% 0, 100% 100%, 50% 65%, 0 100%);
	}
	.seats li {
		position: relative;
	}
	/* Out: the lord fades, not the cards, which everyone counts. */
	.seats li.out .seat {
		opacity: 0.45;
		filter: grayscale(0.7);
	}
	.seats li.struck {
		animation: ct-struck 480ms ease-in-out 200ms;
	}
	@keyframes ct-struck {
		20%,
		60% {
			transform: translateX(-5px) rotate(-1.5deg);
			border-color: var(--crimson);
		}
		40%,
		80% {
			transform: translateX(5px) rotate(1.5deg);
			border-color: var(--crimson);
		}
	}
	/* The first hand: a card at a time. */
	.dealing .mini,
	.dealing .card {
		animation: ct-deal 420ms ease-out backwards;
	}
	.dealing li:nth-child(even) .mini {
		animation-delay: 160ms;
	}
	.dealing li:nth-child(3n) .mini {
		animation-delay: 320ms;
	}
	.dealing .mini:nth-child(2) {
		animation-delay: 560ms;
	}
	.dealing .card {
		animation-delay: 800ms;
	}
	.dealing .card:nth-child(2) {
		animation-delay: 1050ms;
	}
	@keyframes ct-deal {
		from {
			transform: translateY(40px) rotate(8deg) scale(0.7);
			opacity: 0;
		}
	}
	/* Picking a target: the seats that can be picked stand up. */
	.seats li.pickable {
		border-color: var(--gilt-deep);
		background: var(--ink-700);
		box-shadow: 0 var(--edge) 0 var(--tile-edge);
	}
	.seats li.picked {
		border-color: var(--gilt);
		background: linear-gradient(rgba(232, 181, 77, 0.35), var(--ink-700));
	}
	.seat {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		width: 100%;
		min-height: 44px;
		padding: 2px 0 0;
		border: none;
		background: none;
		color: inherit;
		font: inherit;
		cursor: pointer;
	}
	.mini {
		display: flex;
		align-items: center;
		justify-content: center;
		width: 34px;
		height: 48px;
		padding: 0;
		border: none;
		background: none;
		border-radius: 6px;
	}
	/* A fallen card has two sides while it turns over (turnOver). */
	.two {
		position: relative;
		transform-style: preserve-3d;
	}
	.up,
	.down {
		display: flex;
		backface-visibility: hidden;
		-webkit-backface-visibility: hidden;
	}
	.down {
		position: absolute;
		inset: 0;
		align-items: center;
		justify-content: center;
		transform: rotateY(180deg);
	}
	/* A rival's card I can note: raised a little, so it reads as a button. */
	button.mini {
		position: relative;
		cursor: pointer;
		filter: drop-shadow(0 3px 0 #08070c);
		transition:
			transform 80ms ease,
			filter 80ms ease;
	}
	/* The card is drawn 34 px wide so two fit a seat; the tap area reaches 44 px by growing
	   8 px outwards and 2 px towards the card next to it (4 px away), so the two never
	   overlap, and neither reaches the cards of the seat beside, even with the seats at
	   their narrowest. */
	button.mini::after {
		content: '';
		position: absolute;
		inset: -2px;
	}
	button.mini:first-child::after {
		left: -8px;
	}
	button.mini:last-of-type::after {
		right: -8px;
	}
	button.mini:active {
		transform: translateY(2px);
		filter: drop-shadow(0 1px 0 #08070c);
	}
	.who {
		font-size: 12px;
		font-weight: 700;
		max-width: 68px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.coins {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 13px;
		font-weight: 800;
		font-variant-numeric: tabular-nums;
	}
	.coins.big {
		font-size: 18px;
		padding: 2px 10px;
		border-radius: 999px;
		background: rgba(0, 0, 0, 0.3);
	}
	/* A flat cut-paper coin: a disc and an inner ring. */
	.coin {
		width: 0.9em;
		height: 0.9em;
		border-radius: 50%;
		background: var(--gilt);
		box-shadow:
			inset 0 0 0 0.12em var(--gilt-deep),
			inset 0 0 0 0.2em var(--gilt-hi);
		display: inline-block;
	}
	.keep {
		display: flex;
		gap: 4px;
	}
	.mynote {
		font-size: 11px;
		font-weight: 700;
		color: var(--accent-fg);
	}

	/* Fallen cards are small here and have to be read. */
	.keep :global(.rc.dim) {
		opacity: 0.85;
		filter: grayscale(0.35);
	}

	/* ---- The moment at hand: a parchment card, the focus of the screen ---- */
	.now {
		border-radius: var(--r-lg);
		border: 2px solid var(--sepia);
		box-shadow:
			0 0 0 3px rgba(239, 227, 198, 0.12),
			0 14px 30px rgba(0, 0, 0, 0.45);
		padding: 16px 14px 12px;
		display: flex;
		flex-direction: column;
		gap: 10px;
		text-align: center;
	}
	.headline {
		margin: 0;
		font-family: var(--display);
		font-size: 21px;
		font-weight: 700;
		line-height: 1.2;
		color: var(--fg);
	}
	.desc {
		margin: 0;
		font-size: 14px;
		color: var(--fg-soft);
	}
	/* What just happened, over the question it led to. */
	.before {
		margin: 0;
		padding-bottom: 8px;
		border-bottom: 1px solid rgba(43, 34, 25, 0.2);
		font-size: 13px;
		font-weight: 700;
		line-height: 1.35;
		color: var(--fg);
	}
	.result {
		min-height: 96px;
		justify-content: center;
	}
	.result .headline {
		font-size: 19px;
	}
	.shown {
		display: flex;
		justify-content: center;
		gap: 24px;
	}
	.shown-card {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		font-weight: 700;
	}
	.shown-face {
		animation: ct-show 480ms ease-out var(--d) backwards;
	}
	.fell {
		color: var(--warn);
	}
	.fell .shown-face {
		border-radius: 6px;
		box-shadow: 0 0 0 3px var(--crimson);
	}
	@keyframes ct-show {
		from {
			transform: perspective(300px) rotateY(90deg) scale(0.7);
			opacity: 0;
		}
	}
	.timer {
		height: 8px;
		background: var(--vellum-lo);
		border-radius: 4px;
		overflow: hidden;
	}
	.timer span {
		display: block;
		height: 100%;
		background: var(--crimson);
		transition: width 0.2s linear;
	}
	.reacts {
		display: flex;
		flex-direction: column;
		gap: 4px;
		text-align: left;
	}
	.pass {
		display: flex;
		flex-direction: column;
		align-items: center;
		line-height: 1.2;
	}
	.pass .small {
		font-weight: 600;
	}
	.tag {
		margin-left: auto;
		font-size: 11px;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.05em;
		white-space: nowrap;
		padding: 2px 7px;
		border-radius: 999px;
		background: rgba(0, 0, 0, 0.28);
		color: #f4f7ff;
	}
	.tag.truth {
		background: var(--gilt);
		color: var(--sepia);
	}

	/* ---- My cards: parchment cards, raised, that turn over ---- */
	.mine {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.mine-head,
	.acts-head {
		display: flex;
		justify-content: space-between;
		align-items: center;
	}
	.cards {
		display: flex;
		gap: 10px;
		flex-wrap: wrap;
	}
	.card {
		position: relative;
		flex: 1 1 0;
		min-width: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		padding: 10px 4px 8px;
		border-radius: var(--r-md);
		border: 2px solid var(--sepia);
		box-shadow: 0 var(--edge) 0 #08070c;
		margin-bottom: var(--edge);
		font: inherit;
		font-weight: 700;
		min-height: 44px;
		perspective: 700px;
		transition:
			transform 80ms ease,
			box-shadow 80ms ease;
		-webkit-tap-highlight-color: transparent;
	}
	.card:disabled {
		opacity: 1;
		cursor: default;
	}
	.card:not(:disabled) {
		cursor: pointer;
	}
	.card:active:not(:disabled) {
		transform: translateY(calc(var(--edge) - 1px));
		box-shadow: 0 1px 0 #08070c;
	}
	.flip {
		position: relative;
		display: grid;
		width: 100%;
		transform-style: preserve-3d;
		transition: transform var(--flip, 500ms) ease;
	}
	.flip.over {
		transform: rotateY(180deg);
	}
	.face {
		grid-area: 1 / 1;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		backface-visibility: hidden;
		-webkit-backface-visibility: hidden;
		min-width: 0;
	}
	.face > span {
		max-width: 100%;
		text-align: center;
		font-size: 12px;
	}
	/* The back fits in the front's height, so turning a card never moves the page. It is
	   the night ground with a gilt question mark: nobody peeking learns anything. */
	.back {
		position: absolute;
		inset: -4px 0;
		transform: rotateY(180deg);
		justify-content: center;
		gap: 6px;
		border-radius: var(--r-sm);
		background:
			repeating-linear-gradient(45deg, rgba(232, 181, 77, 0.07) 0 6px, transparent 6px 12px),
			var(--ink-700);
		box-shadow: inset 0 0 0 2px var(--gilt-deep);
		color: var(--fg-soft);
	}
	.back .small {
		color: #d9cdb2;
	}
	.q {
		font-size: 56px !important;
		font-weight: 700;
		line-height: 1;
		color: var(--gilt);
		font-family: var(--display);
	}
	.front-name {
		font-family: var(--display);
		font-size: 15px !important;
		font-weight: 700;
	}
	.acts-list {
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 2px;
		margin-top: 2px;
	}
	.act-row {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 11px;
		font-weight: 700;
		text-align: left;
	}
	.act-row b {
		color: var(--accent-fg);
	}
	.act-row.usable {
		color: var(--accent-fg);
	}
	.act-row.block {
		font-weight: 500;
		color: var(--fg-soft);
	}
	.card > span:not(.ribbon) {
		max-width: 100%;
		text-align: center;
		font-size: 12px;
		letter-spacing: -0.01em;
	}
	/* Lost: public and settled, so flat like any other information. */
	.card.lost {
		border-style: dashed;
		box-shadow: none;
		transform: translateY(var(--edge));
	}
	.card.lost .flip {
		filter: saturate(0.4) brightness(0.85);
	}
	/* Fresh from the deck after proving a claim: the swap would go unseen otherwise. */
	.card.fresh {
		border-color: var(--gilt);
		box-shadow:
			0 var(--edge) 0 var(--gilt-deep),
			0 0 0 3px rgba(226, 178, 74, 0.45);
		animation: ct-arrive 600ms ease-out;
	}
	.ribbon.new {
		background: var(--gilt);
		color: var(--sepia);
	}
	@keyframes ct-arrive {
		from {
			transform: translateY(-18px) rotate(-3deg);
			opacity: 0;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.card.fresh,
		.card.falling,
		.seats li.struck,
		.shown-face,
		.dealing .mini,
		.dealing .card {
			animation: none;
		}
	}
	/* It just fell: it lifts, turns red and drops flat. */
	.card.falling {
		animation: ct-fall 800ms ease-in-out;
	}
	@keyframes ct-fall {
		0% {
			transform: none;
			border-color: var(--crimson);
		}
		35% {
			transform: translateY(-14px) rotate(-3deg);
			border-color: var(--crimson);
			box-shadow:
				0 16px 18px rgba(0, 0, 0, 0.5),
				0 0 0 4px rgba(192, 69, 58, 0.6);
		}
		70% {
			transform: translateY(var(--edge)) rotate(2deg);
		}
	}
	.card.losing {
		border-color: var(--crimson);
		box-shadow:
			0 var(--edge) 0 var(--crimson-deep),
			0 0 0 3px rgba(192, 69, 58, 0.35);
		animation: gn-pulse 1.2s infinite;
	}
	/* The one about to go. */
	.card.giving {
		background-color: #f0c9b4;
		animation: none;
		box-shadow:
			0 var(--edge) 0 var(--crimson-deep),
			0 0 0 4px var(--crimson);
	}
	/* Where each card came from, in the Diplomacy. */
	.card > .from {
		color: var(--fg-soft);
		font-weight: 600;
		font-size: 11px;
	}
	.card.sel {
		border-color: var(--gilt-deep);
		box-shadow:
			0 var(--edge) 0 var(--gilt-deep),
			0 0 0 3px var(--gilt);
	}
	/* Above the turning card (its 3D layer would otherwise paint over it). */
	.ribbon {
		position: absolute;
		z-index: 2;
		top: 8px;
		right: -6px;
		background: var(--crimson);
		color: #fff;
		font-size: 11px;
		font-weight: 800;
		text-transform: uppercase;
		letter-spacing: 0.04em;
		padding: 2px 8px 2px 6px;
		clip-path: polygon(6px 0, 100% 0, 100% 100%, 6px 100%, 0 50%);
		padding-left: 10px;
	}
	/* ---- Section heads and the turn banner ---- */
	.sec-head {
		display: flex;
		justify-content: space-between;
		align-items: baseline;
		margin-top: 2px;
	}
	.sec-head .small {
		font-size: 12px;
	}
	/* On a turn the header carries whose turn it is. Mine is a parchment banner; someone
	   else's is a flat strip on the ground. */
	.turn-head {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding: 12px 14px;
		border-radius: var(--r-lg);
	}
	.turn-head .sec-head {
		align-items: center;
		margin: 0;
	}
	.turn-head:not(.mine-turn) {
		background: rgba(29, 26, 39, 0.85);
		border: 2px solid var(--ink-600);
	}
	.turn-head.mine-turn {
		border: 2px solid var(--sepia);
		box-shadow:
			0 0 0 3px rgba(232, 181, 77, 0.45),
			0 12px 26px rgba(0, 0, 0, 0.45);
	}
	.turn-head .muted {
		color: var(--fg-soft);
	}

	/* ---- Actions: raised tiles. Everyone's three on the first row, the characters' four
	   on the second. Usable ones share a gilt border and icon. ---- */
	.actions {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	/* Three to a row; a short last row is centered. */
	.arow {
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		gap: 4px 6px;
	}
	.act {
		position: relative;
		flex: 0 0 calc((100% - 12px) / 3);
		min-width: 0;
		min-height: 68px;
		border-radius: var(--r-md);
		/* A quiet border: gold is kept for whose turn it is. The raised edge says "tap". */
		border: 2px solid var(--line);
		background: var(--tile);
		color: var(--fg);
		font: inherit;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 1px;
		padding: 8px 2px 6px;
		box-shadow:
			inset 0 1px 0 rgba(255, 255, 255, 0.07),
			0 var(--edge) 0 var(--tile-edge);
		margin-bottom: var(--edge);
		cursor: pointer;
		transition:
			transform 80ms ease,
			box-shadow 80ms ease;
		-webkit-tap-highlight-color: transparent;
	}
	.act:active:not(:disabled) {
		transform: translateY(calc(var(--edge) - 1px));
		box-shadow: 0 1px 0 var(--tile-edge);
	}
	/* Can't be used now: flat, dashed, faded. */
	.act:disabled {
		cursor: default;
		background: rgba(20, 18, 27, 0.7);
		border-style: dashed;
		border-color: var(--ink-600);
		box-shadow: none;
		transform: translateY(var(--edge));
		opacity: 0.55;
	}
	/* What the action does to my coins, pinned to the tile's top-right corner. */
	.flow {
		position: absolute;
		top: 4px;
		right: 4px;
		height: 18px;
		padding: 0 4px 0 6px;
		gap: 3px;
		border-radius: 999px;
		display: inline-flex;
		align-items: center;
		background: var(--ink-900);
		color: var(--fg);
		font-size: 12px;
		font-weight: 800;
		font-variant-numeric: tabular-nums;
		line-height: 1;
	}
	.flow .coin {
		font-size: 12px;
	}
	.aname {
		font-weight: 800;
		font-size: 13px;
		text-align: center;
	}
	.aicon {
		display: flex;
		color: var(--gilt);
	}
	.aclaim {
		display: inline-flex;
		align-items: center;
		gap: 3px;
		font-size: 11px;
		color: var(--fg-soft);
	}
	/* I hold this character: the claim is the truth. */
	.aclaim.truth {
		color: var(--gilt);
		font-weight: 700;
	}
	.aclaim.why {
		color: var(--warn);
	}
	.tick {
		width: 11px;
		height: 11px;
		fill: none;
		stroke: currentColor;
		stroke-width: 2;
		stroke-linecap: round;
		stroke-linejoin: round;
	}

	/* ---- History ---- */
	.story {
		display: flex;
		flex-direction: column;
		gap: 6px;
		margin-top: 2px;
	}
	.story-toggle {
		align-self: flex-start;
		width: auto;
		min-height: 44px;
		font-size: 14px;
	}
	.story ol {
		list-style: none;
		margin: 0;
		padding: 0 0 0 12px;
		border-left: 2px solid var(--ink-600);
		display: flex;
		flex-direction: column;
		gap: 5px;
		font-size: 13px;
		line-height: 1.4;
		color: var(--fg-soft);
	}
	/* The newest line, on top, is marked by the bar; only the names are highlighted. */
	.story li b {
		font-weight: 800;
	}
	.story li:first-child {
		color: var(--fg);
		margin-left: -14px;
		padding-left: 12px;
		border-left: 2px solid var(--gilt);
	}

	/* ---- End of the match ---- */
	.over {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		padding-top: 12px;
	}
	.champion {
		display: flex;
		flex-direction: column;
		align-items: center;
	}
	.crown {
		color: var(--gilt);
		margin-bottom: -2px;
	}
	.champ-av {
		display: block;
		border-radius: 50%;
		box-shadow:
			0 0 0 3px var(--gilt),
			0 0 0 6px var(--gilt-deep),
			0 0 30px rgba(232, 181, 77, 0.35);
	}
	.champ-cards {
		display: flex;
		gap: 12px;
		margin-top: -4px;
	}
	.champ-card {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 4px;
		font-weight: 700;
	}
	.champ-card.lost {
		color: var(--fg-soft);
		font-weight: 400;
	}
	.how {
		margin: -6px 0 0;
		text-align: center;
		font-weight: 700;
		line-height: 1.35;
	}
	.over h1 {
		margin: 0;
		text-align: center;
		font-family: var(--display);
		color: var(--gilt);
		font-size: 30px;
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
		gap: 8px;
		background: rgba(29, 26, 39, 0.85);
		border-radius: var(--r-md);
		padding: 6px 10px;
	}
	.ranking li:first-child {
		box-shadow: inset 0 0 0 2px var(--gilt-deep);
	}
	.place {
		font-family: var(--display);
		font-weight: 700;
		width: 26px;
	}
	.rname {
		flex: 1;
		font-weight: 700;
	}
	.rcards {
		display: flex;
		gap: 4px;
	}

	/* ---- Small things ---- */
	.link {
		background: none;
		border: none;
		color: var(--fg-soft);
		text-decoration: underline;
		text-underline-offset: 3px;
		font: inherit;
		min-height: 44px;
		align-self: center;
		cursor: pointer;
	}
	.error {
		color: var(--warn);
		margin: 0;
		font-size: 14px;
		font-weight: 700;
	}
	.muted {
		color: var(--fg-soft);
	}
	.small {
		font-size: 12px;
	}
	.center {
		text-align: center;
	}

	/* ---- Sheets: parchment rising from the bottom ---- */
	/* Above the tips (40), and the room's feedback tab (40) too. */
	.veil {
		position: fixed;
		inset: 0;
		z-index: 45;
		background: rgba(8, 7, 12, 0.72);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.veil:focus {
		outline: none;
	}
	.veil.center {
		align-items: center;
		padding: 16px;
	}
	.close-area {
		position: absolute;
		inset: 0;
		background: none;
		border: none;
	}
	.sheet {
		position: relative;
		width: min(560px, 100%);
		max-height: 92dvh;
		overflow-y: auto;
		border-top: 3px solid var(--sepia);
		border-radius: var(--r-lg) var(--r-lg) 0 0;
		padding: 18px 16px calc(16px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 10px;
		box-shadow: 0 -10px 30px rgba(0, 0, 0, 0.4);
	}
	/* A sheet whose buttons stay at the bottom while its list scrolls. */
	.sheet.has-foot {
		padding-bottom: 0;
	}
	.foot {
		position: sticky;
		bottom: 0;
		z-index: 1;
		display: flex;
		flex-direction: column;
		gap: 10px;
		margin: 0 -16px;
		padding: 10px 16px calc(16px + var(--safe-bottom));
		background: var(--vellum) repeating-linear-gradient(0deg, rgba(90, 60, 20, 0.05) 0 1px, transparent 1px 5px);
		border-top: 1px solid rgba(43, 34, 25, 0.2);
	}
	.foot .error {
		flex-basis: 100%;
	}
	/* The guesses come into view clear of the foot. */
	.guessing {
		display: flex;
		flex-direction: column;
		gap: 10px;
		scroll-margin-bottom: calc(150px + var(--safe-bottom));
	}
	@media (max-height: 640px) {
		.foot {
			flex-flow: row-reverse wrap;
			padding-block: 8px calc(8px + var(--safe-bottom));
		}
		.foot .ctx-btn {
			flex: 1.6;
			width: auto;
		}
		.foot .ctx-ghost {
			flex: 1;
		}
		.guessing {
			scroll-margin-bottom: calc(80px + var(--safe-bottom));
		}
	}
	.small-sheet {
		border: 3px solid var(--sepia);
		border-radius: var(--r-lg);
		width: min(380px, 100%);
	}
	.sheet h2 {
		margin: 0;
		font-family: var(--display);
		font-size: 22px;
		color: var(--fg);
	}
	.sheet p {
		margin: 0;
	}
	.label {
		font-family: var(--display);
		font-variant: small-caps;
		letter-spacing: 0.06em;
		font-weight: 700;
		font-size: 16px;
		margin-top: 2px;
	}
	.pick-title {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.targets {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	/* Paper tiles on the parchment: raised, like every button. */
	.tgt,
	.guess,
	.note-pick:not(.open) {
		border: 2px solid var(--line);
		background: var(--tile);
		color: inherit;
		font: inherit;
		box-shadow: 0 3px 0 var(--tile-edge);
		margin-bottom: 3px;
		cursor: pointer;
		transition:
			transform 80ms ease,
			box-shadow 80ms ease,
			background-color 120ms ease;
		-webkit-tap-highlight-color: transparent;
	}
	.tgt:active,
	.guess:active,
	.note-pick:not(.open):active {
		transform: translateY(2px);
		box-shadow: 0 1px 0 var(--tile-edge);
	}
	.tgt {
		display: flex;
		align-items: center;
		gap: 10px;
		min-height: 52px;
		padding: 6px 10px;
		border-radius: var(--r-md);
		text-align: left;
	}
	.tname {
		flex: 1;
		font-weight: 800;
	}
	.tinfo {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		text-align: right;
		color: var(--fg-soft);
	}
	.twarn {
		color: var(--warn);
		font-weight: 700;
	}
	.guesses {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(92px, 1fr));
		gap: 6px;
	}
	.guess {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		padding: 8px 4px 6px;
		min-height: 44px;
		border-radius: var(--r-md);
		font-weight: 800;
		font-size: 13px;
	}
	/* Chosen: gilt, with a thicker frame. */
	.tgt.sel,
	.guess.sel,
	.note-pick.sel {
		background: var(--gilt-hi);
		border-color: var(--gilt-deep);
		box-shadow:
			0 3px 0 var(--gilt-deep),
			inset 0 0 0 1px var(--gilt-deep);
	}
	.note-cards {
		display: flex;
		gap: 10px;
		justify-content: center;
		padding: 4px 0;
	}
	.note-pick {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 4px;
		min-width: 76px;
		padding: 6px;
		border-radius: var(--r-md);
	}
	.note-pick.open {
		border: 2px dashed var(--line);
		opacity: 0.8;
	}
	.qmark {
		height: 36px;
		display: flex;
		align-items: center;
		font-size: 32px;
		font-weight: 700;
		color: var(--accent-fg);
		font-family: var(--display);
	}
</style>
