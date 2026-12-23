<script lang="ts">
	// An Escala match. Everything shown comes from the server's view for this player;
	// this file never decides a rule. Other people's numbers only arrive after the reveal.
	//
	// Look: the theme is a big poster card, your secret number is a big playing card you can
	// flip face down, the table's line is made of big cards that flip open on the reveal, and
	// a dock at the bottom keeps your card and the main button within thumb reach.
	import { flushSync, untrack } from 'svelte';
	import { flip } from 'svelte/animate';
	import { fade, fly, scale, slide } from 'svelte/transition';
	import { cubicOut, backOut } from 'svelte/easing';
	import { MediaQuery } from 'svelte/reactivity';
	import Title from './Title.svelte';
	import CountUp from './CountUp.svelte';
	import { feel, haptic, ms, reducedMotion, saveFeel, sound } from '$lib/feel.svelte';
	import { api, ApiError, type Room } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import HowToSheet from '$lib/components/HowToSheet.svelte';
	import Announcements from '$lib/components/Announcements.svelte';
	import { Announcer } from '$lib/announcer.svelte';
	import { howTo } from './rules';
	import type { MatchView } from './types';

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

	const motion = (n: number) => ms(n);
	const people = $derived(Object.fromEntries(room.players.map((p) => [p.id, p])));
	const name = (id: string) => people[id]?.name ?? 'Alguém';
	// Someone who left the room is still in the match.
	const face = (id: string) => people[id] ?? { id, name: name(id), avatar_url: '' };
	const first = (id: string) => name(id).split(' ')[0];
	const player = (id: string) => match.players.find((p) => p.id === id);

	// Every message brings a whole new match, even when someone only reconnected: effects and
	// animations follow these plain values, which only change when the game moves.
	const phase = $derived(match.phase);
	const round = $derived(match.round);
	const step = $derived(`${round}:${phase}`);

	let error = $state('');
	let busy = $state(false);
	// The secret card starts every round face down, so nobody sees the number over a shoulder.
	let openedRound = $state(-1);
	const faceDown = $derived(openedRound !== round);
	function flipCard() {
		openedRound = faceDown ? round : -1;
		sound('tap');
		haptic('tap');
	}

	let clue = $state('');
	let clueInput = $state<HTMLInputElement>();
	let editing = $state(false);
	// A clue half written belongs to its theme: it never follows into another one.
	const themeKey = $derived(`${round}:${match.theme.title}`);
	$effect.pre(() => {
		void themeKey;
		stopEditing();
	});
	function editClue() {
		// Drawn right away, so the keyboard may open from this same tap.
		flushSync(() => {
			clue = myPlayer?.clue ?? '';
			editing = true;
		});
		clueInput?.focus();
	}
	function stopEditing() {
		editing = false;
		clue = '';
	}

	let confirmStop = $state(false);
	let showRules = $state(false);
	// Short screens (an iPhone SE in Safari) get the theme as a strip from the start.
	const short = new MediaQuery('(max-height: 640px)');
	const compact = $derived(phase !== 'clues' || short.current);

	// Big tables get a tighter line, so 16 cards and their slots don't run on forever.
	const dense = $derived(match.players.length > 8);
	const myPlayer = $derived(player(me));
	const myPos = $derived(match.line.findIndex((c) => c.player === me));
	const waiting = $derived(match.players.filter((p) => !p.placed));
	// Who this step still waits on, and which of them have no connection.
	const missing = $derived(
		phase === 'clues' ? match.players.filter((p) => !p.has_clue) : phase === 'order' ? waiting : []
	);
	const offline = (id: string) => id !== me && !people[id]?.online;
	const gone = $derived(missing.filter((p) => offline(p.id)));
	/** "Ana", "Ana e Bruno", or "4 pessoas" when the names would fill the line. */
	function names(list: { id: string }[]) {
		const who = list.map((p) => (p.id === me ? 'você' : first(p.id)));
		if (who.length > 3) return `${who.length} pessoas`;
		return who.length > 1 ? `${who.slice(0, -1).join(', ')} e ${who.at(-1)}` : (who[0] ?? '');
	}
	const lastRound = $derived(match.round + 1 >= match.rounds);
	const wrongCount = $derived(match.line.filter((c) => c.wrong).length);
	const perfect = $derived(wrongCount === 0);
	const markerLeft = $derived(((match.me.number - 1) / 99) * 100);
	const stepAt = $derived(phase === 'clues' ? 0 : phase === 'order' ? 1 : 2);
	const steps = ['Dicas', 'Ordem', 'Revelação'];

	// Each theme gets its own color, so a swapped theme feels like a new card.
	const hue = $derived(
		[265, 335, 18, 192, 150, 42][[...match.theme.title].reduce((n, c) => n + c.charCodeAt(0), 0) % 6]
	);

	// The spot of a card in the line, from the cool end of the scale to the warm one.
	const spotHue = (i: number, n: number) => Math.round(210 - (n < 2 ? 0 : i / (n - 1)) * 210);

	// Nothing tells how the round went (the marks, the score, the colors) before every card
	// is open here.
	let settled = $state(false);
	const suspense = $derived(phase === 'reveal' && !settled);
	const score = $derived(match.score - (suspense && match.results[round]?.ok ? 1 : 0));
	const pips = $derived(
		Array.from({ length: match.rounds }, (_, i) => {
			const r = suspense && i === round ? undefined : match.results[i];
			return r ? (r.ok ? 'ok' : 'miss') : i === round && phase !== 'over' ? 'now' : 'todo';
		})
	);

	// ---- Theme change vote ----
	const swap = $derived(match.swap);
	const iVoted = $derived(swap ? me in swap.votes : false);
	const canPropose = $derived(
		!swap && match.swaps_left > 0 && (match.phase === 'clues' || match.phase === 'order')
	);
	const yesCount = $derived(swap ? Object.values(swap.votes).filter(Boolean).length : 0);
	const needed = $derived(Math.floor(match.players.length / 2) + 1);
	const nonVoters = $derived(swap ? match.players.filter((p) => !(p.id in swap.votes)) : []);
	let voteEl = $state<HTMLElement>();
	const vote = (yes: boolean) => act({ type: 'swap_vote', yes });

	async function act(action: Record<string, unknown>) {
		error = '';
		busy = true;
		const at = step;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, action));
			if (action.type === 'clue') {
				stopEditing();
				sound('select');
				haptic('select');
			}
		} catch (err) {
			// Two people tapped at once and the table moved on: nobody did anything wrong.
			if (err instanceof ApiError && step !== at) return;
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			haptic('warning');
		} finally {
			busy = false;
		}
	}

	// The host's "end the match?" sheet, while there is a match left to end.
	const stopOpen = $derived(confirmStop && isHost && phase !== 'over');

	async function stop() {
		if (busy) return;
		confirmStop = false;
		busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}

	// Slot k sits before the k-th card of the line. The server gets whose card mine goes
	// after, so it lands there even if the line moved while the tap was on its way.
	function place(slot: number) {
		// The line has just moved under the finger: it was aiming at another slot.
		if (performance.now() - movedAt < FINGER_LIGHT) return;
		const after = match.line.slice(0, slot).filter((c) => c.player !== me).at(-1)?.player ?? '';
		sound('tap');
		haptic('tap');
		act({ type: 'place', after });
	}
	// Dropping my card where it already is would do nothing.
	const slotUseful = (slot: number) => myPos < 0 || (slot !== myPos && slot !== myPos + 1);

	function toggleSound() {
		feel.sound = !feel.sound;
		saveFeel();
		if (feel.sound) sound('select');
	}

	// ---- The line stays put under a finger ----
	// Someone else's card going in above pushes the rest down: the page scrolls by as much, so
	// what is in the middle of the screen stays there. (Not at the top of the page, where the
	// theme is what people look at.)
	let listEl = $state<HTMLElement>();
	let movedAt = 0;
	let anchor: { el: HTMLElement; top: number } | null = null;
	const othersKey = $derived(
		phase === 'order' ? match.line.filter((c) => c.player !== me).map((c) => c.player).join() : ''
	);
	$effect.pre(() => {
		void othersKey;
		anchor = null;
		if (!listEl || window.scrollY <= 0) return;
		for (const el of listEl.children as Iterable<HTMLElement>) {
			if (!anchor || el.getBoundingClientRect().top < window.innerHeight * 0.45) anchor = { el, top: el.offsetTop };
		}
	});
	$effect(() => {
		void othersKey;
		movedAt = performance.now();
		const by = anchor?.el.isConnected ? anchor.el.offsetTop - anchor.top : 0;
		if (by) window.scrollBy({ top: by, behavior: 'instant' });
	});
	const voting = $derived(!!swap);
	$effect(() => {
		void voting; // the vote opens and closes above the line
		void myPos; // and the second tap of a double one would move my card again
		movedAt = performance.now();
	});

	// A vote that left the theme alone only gets a line: people may be writing.
	let swapNote = $state('');

	// A vote and its note open above the clue form, or below it for someone writing: the field
	// would end up behind the keyboard. Decided once, as it opens, so it never changes sides.
	const voteOpen = $derived(!!swap || !!swapNote);
	const voteBelow = $derived.by(() => {
		void voteOpen;
		return untrack(() => phase === 'clues' && !!clueInput && document.activeElement === clueInput);
	});

	// ---- Going on without someone who lost the connection ----
	// The host may, once they have been offline for a minute here and the server agrees
	// (standin.go). For someone the table already went on without there is no new wait.
	const AWAY_MS = 60_000;
	let clock = $state(Date.now());
	const offlineSince: Record<string, number> = {};
	const offlineKey = $derived(match.players.filter((p) => offline(p.id)).map((p) => p.id).join());
	$effect(() => {
		const ids = offlineKey.split(',');
		for (const id of Object.keys(offlineSince)) if (!ids.includes(id)) delete offlineSince[id];
		for (const id of ids) offlineSince[id] ??= Date.now();
	});
	const allowedAt = $derived(match.stand_in_ms > 0 ? Date.now() + match.stand_in_ms : 0);
	const watching = $derived(isHost && gone.length > 0);
	$effect(() => {
		if (!watching) return;
		clock = Date.now();
		const t = setInterval(() => (clock = Date.now()), 1000);
		return () => clearInterval(t);
	});
	const skippable = $derived(
		watching && !swap
			? gone.filter((p) => p.away || (clock >= allowedAt && clock - (offlineSince[p.id] ?? clock) >= AWAY_MS))
			: []
	);
	const skip = () => act({ type: 'stand_in', players: skippable.map((p) => p.id) });

	// Full-screen announcements between moments (shared with every game).
	const announcer = new Announcer(() => match.phase);

	// ---- The dock ----
	let confirming = $state(false);
	let canGoOn = $state(false);
	const dockMode = $derived.by(() => {
		if (phase === 'over') return 'over';
		if (phase === 'reveal') return canGoOn ? 'next' : 'opening';
		if (phase === 'clues') return '';
		if (editing) return 'edit';
		if (swap) return 'vote';
		// My own card comes first: "wait" is what asks for it.
		if (waiting.length) return skippable.length && myPos >= 0 ? 'skip' : 'wait';
		return confirming ? 'confirm' : 'ready';
	});
	let dockEl = $state<HTMLElement>();

	// ---- Buttons born under a finger ----
	// A tap, or someone else's move, puts other buttons where the last ones were, and the second
	// tap of a double one would press them. After every such change they ignore taps for a
	// moment: longer when what they do can't be undone.
	const FINGER = 700;
	const FINGER_LIGHT = 350;
	const layout = $derived(
		[step, dockMode, editing, myPlayer?.has_clue, stopOpen, showRules, !!announcer.current, skippable.length > 0, voting, iVoted].join()
	);
	let bornAt = 0;
	$effect.pre(() => {
		void layout;
		bornAt = performance.now();
	});
	const sure = (go: () => void, wait = FINGER) => () => {
		if (performance.now() - bornAt >= wait) go();
	};
	const light = (go: () => void) => sure(go, FINGER_LIGHT);
	// Whoever is about to confirm agreed to the line as it was.
	const lineKey = $derived(match.line.map((c) => c.player).join() + voting);
	$effect(() => {
		void lineKey;
		void step;
		confirming = false;
	});

	// ---- What just happened: sounds, announcements and the card-by-card reveal ----

	let started = false;
	let prevRound = -1;
	let prevSwapSeq = -1;
	let prevSwapProposer = '';

	// The reveal opens one card at a time, smallest first, so the table sees the order build up.
	let shown = $state(0);
	// Each burst of confetti gets a number, so one can follow another.
	let burst = $state(0);
	const OPEN_MS = 800;
	const OPEN_ALL_MS = 5200;
	// The page follows the card being opened until the person scrolls by hand.
	let follow = false;
	function byHand() {
		follow = false;
	}

	function showCard(i: number) {
		const el = listEl?.children[i];
		if (!follow || !el) return;
		const box = el.getBoundingClientRect();
		const bottom = (dockEl?.getBoundingClientRect().top ?? window.innerHeight) - 8;
		// Out of sight: up to near the top, so the next few fit without scrolling again.
		if (box.top < 40 || box.bottom > bottom) window.scrollBy({ top: box.top - 64, behavior: reducedMotion ? 'auto' : 'smooth' });
	}

	function openCards() {
		const n = match.line.length;
		const each = Math.min(OPEN_MS, OPEN_ALL_MS / Math.max(1, n - 1));
		let timer: ReturnType<typeof setTimeout>;
		const settle = () => {
			settled = true;
			if (perfect) burst += 1;
			sound(perfect ? 'deploy' : 'rollback');
			haptic(perfect ? 'success' : 'warning');
		};
		if (reducedMotion) {
			// The cards are all open at once, but the others are still watching theirs.
			shown = n;
			settle();
			timer = setTimeout(() => (canGoOn = true), 1200 + each * (n - 1));
			return () => clearTimeout(timer);
		}
		const open = () => {
			shown += 1;
			sound('reveal');
			haptic('tap');
			showCard(shown - 1);
			if (shown < n) timer = setTimeout(open, each);
			else
				timer = setTimeout(() => {
					settle();
					canGoOn = true;
				}, 700);
		};
		follow = true;
		showCard(0);
		timer = setTimeout(open, 500);
		return () => clearTimeout(timer);
	}

	function introduce() {
		announcer.push({
			phase: 'clues',
			kicker: `Rodada ${round + 1} de ${match.rounds}`,
			title: match.theme.title,
			text: `1 é ${match.theme.low}, 100 é ${match.theme.high}. Vire a sua carta e escreva a dica.`,
			tone: '#ffb347',
			hold: 3500
		});
	}

	function endMatch() {
		if (match.score === match.rounds) {
			burst += 1;
			sound('win');
			haptic('success');
		} else {
			sound(match.score === 0 ? 'lose' : 'win');
		}
		// The stars and the score first, then the achievements.
		onmoment?.(true);
		const timer = setTimeout(() => onmoment?.(false), 3000);
		return () => clearTimeout(timer);
	}

	$effect(() => {
		void step;
		return untrack(() => {
			const reload = !started;
			const newRound = round !== prevRound;
			started = true;
			prevRound = round;
			error = '';
			burst = 0;
			follow = false;
			shown = phase === 'clues' || phase === 'order' ? 0 : phase === 'over' || reload ? match.line.length : 0;
			settled = canGoOn = reload && phase === 'reveal';
			announcer.clear();
			if (reload) {
				// The first round of a match that has just started, not a page opened again later.
				if (phase === 'clues' && round === 0 && !match.players.some((p) => p.has_clue)) introduce();
				return;
			}
			if (phase === 'reveal') return openCards();
			window.scrollTo({ top: 0, behavior: 'instant' });
			if (phase === 'over') return endMatch();
			if (phase === 'order') {
				sound('vote');
				announcer.push({
					phase: 'order',
					kicker: 'Todo mundo deu a dica',
					title: 'Hora de montar a fila',
					text: 'Conversem e coloquem as cartas do menor para o maior.',
					tone: '#6ee08f',
					hold: 2500
				});
			} else if (newRound) {
				sound('turn');
				haptic('tap');
				introduce();
			}
		});
	});
	const swapSeq = $derived(match.swap_seq);
	$effect(() => {
		const seq = swapSeq;
		return untrack(() => {
			const closed = prevSwapSeq >= 0 && seq !== prevSwapSeq;
			prevSwapSeq = seq;
			swapNote = '';
			if (!closed) return;
			sound(match.swap_ok ? 'turn' : 'rollback');
			haptic(match.swap_ok ? 'success' : 'warning');
			if (match.swap_ok) {
				announcer.push({
					kicker: 'A mesa votou',
					title: 'Tema trocado!',
					text: `Agora é "${match.theme.title}". Escrevam novas dicas.`,
					tone: '#ffb347',
					hold: 3500
				});
				return;
			}
			const by = match.swap_by;
			swapNote = `${!by ? 'A mesa recusou a troca' : by === me ? 'Você encerrou a votação' : `${first(by)} encerrou a votação`}: o tema continua.`;
			const timer = setTimeout(() => (swapNote = ''), 5000);
			return () => clearTimeout(timer);
		});
	});
	const proposer = $derived(match.swap?.proposer ?? '');
	$effect(() => {
		if (proposer && proposer !== prevSwapProposer && proposer !== me) {
			sound('vote');
			haptic('tap');
		}
		prevSwapProposer = proposer;
	});

	const stars = $derived(match.score === match.rounds ? 3 : match.score * 2 >= match.rounds ? 2 : match.score > 0 ? 1 : 0);

	const confetti = Array.from({ length: 34 }, (_, i) => ({
		left: (i * 37 + 11) % 100,
		delay: (i % 8) * 0.09,
		dur: 1.7 + (i % 5) * 0.25,
		color: ['#ffb347', '#6ee08f', '#4aa3ff', '#ff8a8a', '#fff4e0'][i % 5],
		spin: (i % 2 ? 1 : -1) * (180 + (i % 4) * 90)
	}));
</script>

{#snippet clueForm()}
	<form
		class="clue-form"
		class:editing
		onsubmit={(e) => {
			e.preventDefault();
			act({ type: 'clue', text: clue });
		}}
	>
		<label class="sr" for="clue">Sua dica</label>
		<span class="field">
			<input
				id="clue"
				bind:this={clueInput}
				bind:value={clue}
				maxlength="30"
				placeholder="Ex.: um gato gordo"
				autocomplete="off"
				enterkeyhint="send"
			/>
			{#if clue}<span class="left" aria-hidden="true">{clue.length}/30</span>{/if}
		</span>
		{#if editing}<button type="button" class="btn ghost" onclick={light(stopEditing)}>Cancelar</button>{/if}
		<button class="btn primary" disabled={busy || !clue.trim()}>Enviar</button>
	</form>
{/snippet}

<!-- Words for a tap on a touch screen, or for a click with a mouse (CSS picks one). -->
{#snippet tap(touch: string, mouse: string)}<span class="touch">{touch}</span><span class="mouse">{mouse}</span>{/snippet}

<!-- Next to where the person was acting, so it never shows up out of sight. -->
{#snippet voteBox()}
	<!-- A vote to change the theme -->
	{#if swap}
		<section class="vote" bind:this={voteEl} transition:slide={{ duration: motion(260) }} aria-live="polite">
			<p class="vote-title">
				<Icon name="rotate" size={18} />
				<span><strong>{swap.proposer === me ? 'Você quer' : `${first(swap.proposer)} quer`}</strong> trocar o tema. Precisa de {needed} votos.</span>
			</p>
			<div class="voters">
				{#each match.players as p (p.id)}
					{@const v = swap.votes[p.id]}
					<span class="voter" class:yes={v === true} class:no={v === false} title="{name(p.id)}{offline(p.id) ? ' (sem conexão)' : ''}">
						<Avatar user={face(p.id)} size={36} online={offline(p.id) ? false : undefined} />
						<span class="vmark" aria-hidden="true">{v === true ? '✓' : v === false ? '✕' : '…'}</span>
					</span>
				{/each}
			</div>
			{#if !iVoted}
				<div class="vote-actions">
					<button class="btn ghost" onclick={sure(() => vote(false))} disabled={busy}>Manter o tema</button>
					<button class="btn primary" onclick={sure(() => vote(true))} disabled={busy}>Trocar</button>
				</div>
			{:else}
				<p class="small">
					{yesCount} de {needed} votos para trocar. Falta votar: {names(nonVoters)}{nonVoters.length === 1 && offline(nonVoters[0].id) ? ' (sem conexão)' : ''}.
				</p>
			{/if}
			{#if swap.proposer === me || isHost || iVoted}
				<div class="vote-actions">
					{#if iVoted && swap.proposer !== me}
						<button class="ghost" onclick={sure(() => vote(!swap.votes[me]))} disabled={busy}>Mudar meu voto</button>
					{/if}
					{#if swap.proposer === me || isHost}
						<button class="ghost" onclick={sure(() => act({ type: 'swap_cancel' }))} disabled={busy}>
							{swap.proposer === me ? 'Desistir da troca' : 'Encerrar a votação'}
						</button>
					{/if}
				</div>
			{/if}
			{#if phase === 'clues'}{@render problem()}{/if}
		</section>
	{:else if swapNote}
		<p class="swap-note" role="status" in:fade={{ duration: motion(200) }}>{swapNote}</p>
	{/if}
{/snippet}
{#snippet problem()}
	{#if error}<p class="error" role="alert" in:fly={{ y: 8, duration: motion(200) }}>{error}</p>{/if}
{/snippet}

{#snippet goneNote()}
	{#if gone.length}
		<p class="small">
			{names(gone)}
			{gone.length === 1 ? 'está' : 'estão'} sem conexão.
			{#if skippable.length}
				{phase === 'clues' ? 'O jogo pode dar uma dica simples no lugar.' : 'O jogo pode colocar a carta no lugar.'} Quem voltar pode mudar.
			{:else if isHost && !swap}
				Depois de um minuto, dá para seguir sem esperar.
			{/if}
		</p>
	{/if}
{/snippet}

<svelte:window
	onkeydown={(e) => stopOpen && e.key === 'Escape' && (confirmStop = false)}
	ontouchmove={byHand}
	onwheel={byHand}
/>

<div class="es">
	{#if burst}
		{#key burst}
			<div class="confetti" aria-hidden="true">
				{#each confetti as c, i (i)}
					<i style="left:{c.left}%;animation-delay:{c.delay}s;animation-duration:{c.dur}s;background:{c.color};--spin:{c.spin}deg"></i>
				{/each}
			</div>
		{/key}
	{/if}

	<header class="bar">
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		<Title size={28} />
		<span class="bar-actions">
			<button class="pill" onclick={() => (showRules = true)} aria-label="Como jogar">
				<Icon name="book" size={18} />
			</button>
			<button class="pill" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'} aria-pressed={feel.sound}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
			<button class="pill" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
				<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
			</button>
		</span>
	</header>

	{#if phase !== 'over'}
		<div class="status">
			<ol class="steps" aria-label="Etapa da rodada">
				{#each steps as s, i (s)}
					<li class:now={i === stepAt} class:past={i < stepAt} aria-current={i === stepAt ? 'step' : undefined}>
						<span class="dot">{#if i < stepAt}<Icon name="check" size={12} />{:else}{i + 1}{/if}</span>{s}
					</li>
				{/each}
			</ol>
			<span class="score">
				{#key score}<b in:scale={{ start: 1.6, duration: motion(300), easing: backOut }}>{score}</b>{/key}
				{score === 1 ? 'acerto' : 'acertos'}
			</span>
		</div>

		<!-- The theme: a big poster card in its own color while people write, a strip once the
		     line is what matters -->
		{#key match.theme.title}
			<section
				class="theme"
				class:compact
				style="--h:{hue}"
				aria-label="Tema da rodada"
				in:fly={{ y: -28, duration: motion(480), easing: cubicOut }}
			>
				<div class="theme-top">
					<span class="kicker">
						Rodada {round + 1} de {match.rounds}
						<span class="pips" role="img" aria-label="Andamento das rodadas">
							{#each pips as p, i (i)}<span class="pip {p}"></span>{/each}
						</span>
					</span>
					{#if canPropose}
						<button class="swap-btn" onclick={sure(() => act({ type: 'swap_propose' }))} disabled={busy} aria-label="Pedir para trocar o tema, {match.swaps_left} restantes">
							<Icon name="rotate" size={16} />Trocar{compact ? '' : ' tema'}
						</button>
					{/if}
				</div>
				<h1>{match.theme.title}</h1>
				<div class="gauge">
					<div class="track">
						{#if !faceDown}
							<span class="marker" style="left:{markerLeft}%" in:fly={{ y: -14, duration: motion(500), delay: motion(350) }} aria-hidden="true">
								<em>{match.me.number}</em>
							</span>
						{/if}
					</div>
					<div class="ends">
						<span><b>1</b>{match.theme.low}</span>
						<span><b>100</b>{match.theme.high}</span>
					</div>
				</div>
			</section>
		{/key}

		{#if !voteBelow}{@render voteBox()}{/if}
	{/if}

	{#key phase}
		<div class="phase" in:fly={{ y: 18, duration: motion(320), easing: cubicOut }}>
			{#if phase === 'clues'}
				<!-- Your secret card, with what to do beside it -->
				<section class="hand" aria-label="Seu número">
					<button
						class="bigcard"
						class:flipped={faceDown}
						onclick={light(flipCard)}
						aria-pressed={faceDown}
						aria-label={faceDown ? 'Mostrar meu número' : 'Esconder meu número'}
					>
						<span class="inner">
							<span class="face front">
								<span class="big">{match.me.number}</span>
								<span class="mini-scale"><i style="left:{markerLeft}%"></i></span>
							</span>
							<span class="face back"><span class="logo">ES<br />CA<br />LA</span></span>
						</span>
					</button>
					<div class="hand-text">
						<h2>{myPlayer?.has_clue && !editing ? 'Dica enviada' : 'Dê uma dica'}</h2>
						{#if faceDown}
							<p class="hint">{@render tap('Toque na carta para ver o seu número secreto.', 'Clique na carta para ver o seu número secreto.')}</p>
						{:else}
							<p class="hint">Mostre o tamanho do seu número com um exemplo do tema.</p>
							<p class="small">{@render tap('Toque na carta para esconder.', 'Clique na carta para esconder.')}</p>
						{/if}
					</div>
				</section>

				<section class="panel">
					{#if myPlayer?.has_clue && !editing}
						<div class="sent-row">
							<p class="sent"><Icon name="check" size={18} /> <strong>“{myPlayer.clue}”</strong></p>
							<button class="ghost" onclick={light(editClue)}>Trocar a dica</button>
						</div>
					{:else}
						{@render clueForm()}
					{/if}
					{#if voteBelow}{@render voteBox()}{/if}
					{#if !swap}{@render problem()}{/if}
					{#if myPlayer?.has_clue && missing.length > gone.length}
						<p class="small" aria-live="polite">Esperando {names(missing)}.</p>
					{/if}
					{@render goneNote()}
					{#if skippable.length}
						<button class="btn ghost block" onclick={sure(skip)} disabled={busy}>Seguir sem {names(skippable)}</button>
					{/if}
					<!-- Everyone's clue as soon as it is written, so nobody repeats one -->
					<ul class="clues" aria-label="Dicas da mesa">
						{#each match.players.filter((p) => p.id !== me) as p (p.id)}
							<li class:done={p.has_clue}>
								<Avatar user={face(p.id)} size={26} online={offline(p.id) ? false : undefined} />
								{#key p.clue}
									<span class="said" in:scale={{ start: 0.8, duration: motion(320), easing: backOut }}>
										<b>{first(p.id)}</b>
										{p.has_clue ? `“${p.clue}”` : offline(p.id) ? 'sem conexão' : 'pensando…'}
									</span>
								{/key}
							</li>
						{/each}
					</ul>
				</section>
			{:else if phase === 'order' || phase === 'reveal'}
				<div class="line-head">
					<h2>{phase === 'order' ? 'Montem a fila' : settled ? 'Resultado' : 'Revelando…'}</h2>
					{#if phase === 'order'}
						<p class="small">
							Combinem de viva voz.
							{#if myPos < 0}
								{@render tap('Toque num + para colocar a sua carta.', 'Clique num + para colocar a sua carta.')}
							{:else}
								Dá para mover a sua carta até revelar.
							{/if}
						</p>
					{/if}
				</div>

				<div class="rail-end low"><span>▲</span> menor · {match.theme.low}</div>
				<ol class="line" class:dense bind:this={listEl}>
					{#each match.line as c, i (c.player)}
						{@const open = phase === 'reveal' && i < shown}
						{@const isMe = c.player === me}
						<li class="item" animate:flip={{ duration: motion(340) }} in:fly={{ x: -28, duration: motion(340), easing: cubicOut }}>
							{#if phase === 'order' && slotUseful(i)}
								<button class="slot" onclick={light(() => place(i))} disabled={busy} aria-label="Colocar minha carta na posição {i + 1}" in:fade={{ duration: motion(150) }}>
									<span class="plus">+</span> colocar aqui
								</button>
							{/if}
							<div
								class="lcard"
								class:wrong={open && settled && c.wrong}
								class:right={open && settled && !c.wrong}
								class:mine={isMe}
								style="--spot:{spotHue(i, match.line.length)}"
							>
								<span class="rank" aria-label="Posição {i + 1}">{i + 1}</span>
								<button class="who" onclick={light(() => performance.now() - movedAt >= FINGER_LIGHT && onplayer?.(c.player))} aria-label="Ver {name(c.player)}">
									<Avatar user={face(c.player)} size={dense ? 36 : 48} online={offline(c.player) ? false : undefined} />
								</button>
								<span class="txt">
									<span class="pname">{name(c.player)}{isMe ? ' (você)' : ''}</span>
									<span class="clue">“{player(c.player)?.clue}”</span>
								</span>
								<span class="tiny" class:flipped={open || (isMe && !faceDown && phase === 'order')}>
									<span class="inner">
										<span class="face front" class:good={settled && !c.wrong} class:bad={settled && c.wrong}>
											{#if open && c.number !== undefined}
												<span class="tn"><CountUp value={c.number} duration={500} /></span>
											{:else if isMe}
												<span class="tn gold">{match.me.number}</span>
											{/if}
										</span>
										<span class="face back"><span class="q">?</span></span>
									</span>
								</span>
							</div>
						</li>
					{/each}
					{#if phase === 'order' && slotUseful(match.line.length)}
						<li class="item" in:fade={{ duration: motion(150) }}>
							<button class="slot" onclick={light(() => place(match.line.length))} disabled={busy} aria-label="Colocar minha carta no fim">
								<span class="plus">+</span> colocar aqui
							</button>
						</li>
					{/if}
				</ol>
				<div class="rail-end high"><span>▼</span> maior · {match.theme.high}</div>

				{#if phase === 'order' && waiting.length}
					<section class="panel">
						<h3>Falta colocar</h3>
						<ul class="pending">
							{#each waiting as p (p.id)}
								<li out:fly={{ x: 30, duration: motion(220) }}>
									<Avatar user={face(p.id)} size={32} online={offline(p.id) ? false : undefined} />
									<span>
										<strong>{name(p.id)}{p.id === me ? ' (você)' : ''}</strong> “{p.clue}”
										{#if offline(p.id)}<span class="small">sem conexão</span>{/if}
									</span>
								</li>
							{/each}
						</ul>
						{@render goneNote()}
					</section>
				{/if}
			{:else}
				<section class="panel over">
					<div class="stars" role="img" aria-label="{stars} de 3 estrelas">
						{#each [0, 1, 2] as s (s)}
							<span class="star" class:on={s < stars} in:scale|global={{ start: 0, duration: motion(420), delay: motion(250 + s * 220), easing: backOut }}>★</span>
						{/each}
					</div>
					<h1 class:good={match.score === match.rounds}>
						<CountUp value={match.score} duration={900} /> de {match.rounds} rodadas certas
					</h1>
					<p>
						{match.score === match.rounds
							? 'Sincronia perfeita! Todo mundo se entendeu.'
							: match.score === 0
								? 'Nenhuma desta vez. Que tal outra partida?'
								: 'Bom trabalho em equipe. Dá para melhorar na próxima.'}
					</p>
					<ul class="history">
						{#each match.results as r, i (i)}
							<li in:fly|global={{ x: -16, duration: motion(260), delay: motion(300 + i * 90) }}>
								<span class="mark" class:good={r.ok}>{r.ok ? 'ok' : 'x'}</span>{r.theme.title}
							</li>
						{/each}
					</ul>
					{#if match.line.length}
						<details class="last">
							<summary>Última ordem</summary>
							<ol class="final">
								{#each match.line as c (c.player)}
									<li class:wrong={c.wrong}>{name(c.player)} <b>{c.number}</b></li>
								{/each}
							</ol>
						</details>
					{/if}
				</section>
			{/if}
		</div>
	{/key}

	{#if isHost && phase !== 'over'}
		<button class="link" onclick={light(() => (confirmStop = true))}>Encerrar partida</button>
	{/if}

	<!-- The dock: your card, your clue and the main button, always within reach. It is the
	     page's last thing, so it sticks to the bottom however far down the line starts. -->
	{#if dockMode}
		<div class="dock" bind:this={dockEl} in:fly={{ y: 40, duration: motion(300) }}>
			{@render problem()}
			{#if dockMode === 'edit'}
				{@render clueForm()}
			{:else if dockMode === 'confirm'}
				<p class="ask">Revelar para todo mundo? Depois não dá para mudar.</p>
				<!-- "Ainda não" is what sits where "Revelar" was. -->
				<div class="dock-row">
					<button class="btn primary grow arm" onclick={sure(() => act({ type: 'reveal' }))} disabled={busy}>Revelar agora</button>
					<button class="btn ghost grow arm" onclick={sure(() => (confirming = false))}>Ainda não</button>
				</div>
			{:else if phase === 'order'}
				<div class="dock-row">
					<button class="dockcard" class:flipped={faceDown} onclick={light(flipCard)} aria-pressed={faceDown} aria-label={faceDown ? 'Mostrar meu número' : 'Esconder meu número'}>
						<span class="inner">
							<span class="face front">{match.me.number}</span>
							<span class="face back">?</span>
						</span>
					</button>
					<button class="ghost" onclick={light(editClue)} aria-label="Trocar a sua dica">Trocar dica</button>
					{#if dockMode === 'vote'}
						<button class="btn primary grow" onclick={light(() => voteEl?.scrollIntoView({ block: 'center', behavior: reducedMotion ? 'auto' : 'smooth' }))}>
							{iVoted ? 'Ver a votação' : 'Votar no tema'}
						</button>
					{:else if dockMode === 'skip'}
						<button class="btn primary grow arm" onclick={sure(skip)} disabled={busy}>Seguir sem {names(skippable)}</button>
					{:else if dockMode === 'ready'}
						<button class="btn primary grow pulse arm" onclick={sure(() => (confirming = true))} disabled={busy}>Revelar</button>
					{:else}
						<span class="dock-text">
							{myPos < 0 ? 'Coloque a sua carta na fila.' : `${waiting.length === 1 ? 'Falta' : 'Faltam'} ${names(waiting)}${gone.length === waiting.length ? ' (sem conexão)' : ''}.`}
						</span>
					{/if}
				</div>
			{:else if phase === 'reveal'}
				{#if settled}
					<p class="verdict" class:good={perfect} role="status" in:scale={{ start: 0.8, duration: motion(360), easing: backOut }}>
						{perfect
							? 'Ordem perfeita! Rodada certa.'
							: `${wrongCount === 1 ? 'Uma carta ficou' : 'Algumas cartas ficaram'} fora de ordem.${lastRound ? '' : ' Na próxima vocês acertam.'}`}
					</p>
				{/if}
				{#if canGoOn}
					<button class="btn primary block arm" onclick={sure(() => act({ type: 'next' }))} disabled={busy}>
						{lastRound ? 'Ver resultado final' : 'Próxima rodada'}
					</button>
				{:else}
					<p class="small center">{settled ? 'Esperando a mesa ver as cartas…' : 'Abrindo as cartas…'}</p>
				{/if}
			{:else}
				{#if !isHost}<p class="small center">Esperando o host começar outra partida.</p>{/if}
				<div class="dock-row">
					<button class="btn ghost" class:grow={!isHost} onclick={sure(onleave)}><Icon name="door" size={18} />Sair{isHost ? '' : ' da sala'}</button>
					{#if isHost}<button class="btn primary grow arm" onclick={sure(stop)}>Jogar de novo</button>{/if}
				</div>
			{/if}
		</div>
	{/if}

	<!-- A sheet, not a row under the link: the link sits at the very bottom of a long page, where
	     a row would open out of sight. Escape (and Android's back) closes it. -->
	{#if stopOpen}
		<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && light(() => (confirmStop = false))()} transition:fade={{ duration: motion(150) }}>
			<div
				class="sheet-card"
				role="dialog"
				aria-modal="true"
				aria-labelledby="es-stop-title"
				aria-describedby="es-stop-text"
				use:dialog={() => (confirmStop = false)}
				in:fly={{ y: 40, duration: motion(220), easing: cubicOut }}
			>
				<h2 id="es-stop-title">Encerrar a partida?</h2>
				<p id="es-stop-text" class="small">Todo mundo volta para o lobby e a partida não conta.</p>
				<button class="btn danger block" onclick={sure(stop)}>Encerrar</button>
				<button class="btn ghost block" onclick={light(() => (confirmStop = false))}>Continuar jogando</button>
			</div>
		</div>
	{/if}

	{#if showRules}<HowToSheet name="Escala" steps={howTo} onclose={light(() => (showRules = false))} />{/if}
</div>

<Announcements {announcer} {people} />

<style>
	.es {
		--gold: #ffb347;
		--ink: #2b1636;
		--wine: #7a2e3a;
		position: relative;
		overflow-x: clip;
		/* The page keeps the line still itself, where the browser can't (Safari). */
		overflow-anchor: none;
		background:
			radial-gradient(120% 50% at 50% -10%, #4a2260 0%, transparent 60%),
			linear-gradient(180deg, #1a0f22, #241230 60%, #2b1636);
		color: #fff4e0;
		min-height: 100dvh;
		max-width: 560px;
		margin: 0 auto;
		padding: calc(10px + var(--safe-top)) 16px calc(24px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	:global(body:has(.es)) {
		background: #1a0f22;
	}
	/* Room under the page while someone writes on a phone: when a vote or a note below the field
	   goes away, Safari would pull the page down and the field behind the keyboard. */
	@media (pointer: coarse) {
		:global(body:has(.es .panel #clue:focus)) {
			padding-bottom: 300px;
		}
	}
	.phase {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	@media (max-height: 640px) {
		.es,
		.phase {
			gap: 10px;
		}
	}
	.bar {
		height: 48px;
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
		border: 1px solid #5a3a68;
		background: transparent;
		color: inherit;
		transition: transform 0.12s, background 0.2s;
	}
	.pill:active {
		transform: scale(0.92);
		background: #3a2148;
	}
	.badge {
		position: absolute;
		top: 2px;
		right: 2px;
		background: var(--gold);
		color: var(--ink);
		border-radius: 999px;
		font-size: 11px;
		font-weight: 700;
		padding: 1px 5px;
	}
	/* ---- steps ---- */
	.status {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
	}
	.steps {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		gap: 12px;
		font-size: 13px;
		font-weight: 600;
		color: #8f7a9b;
	}
	.steps li {
		display: flex;
		align-items: center;
		gap: 6px;
		transition: color 0.3s;
	}
	.steps .dot {
		width: 20px;
		height: 20px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		font-size: 11px;
		border: 1px solid #5a3a68;
		transition: background 0.3s, color 0.3s, border-color 0.3s;
	}
	.steps .now {
		color: #fff4e0;
	}
	.steps .now .dot {
		background: var(--gold);
		border-color: var(--gold);
		color: var(--ink);
	}
	.steps .past .dot {
		background: #46d369;
		border-color: #46d369;
		color: #0c2a14;
	}
	.score {
		font-size: 13px;
		font-weight: 600;
		white-space: nowrap;
	}
	.score b {
		display: inline-block;
		color: var(--gold);
		font-family: var(--display);
		font-size: 22px;
		line-height: 1;
	}

	/* ---- theme poster ---- */
	.theme {
		position: relative;
		overflow: hidden;
		border-radius: 22px;
		padding: 16px 18px 18px;
		background: hsl(var(--h) 52% 30%);
		box-shadow: 0 14px 34px #0007, inset 0 0 0 1px #ffffff1f;
		color: #fff;
	}
	.theme-top {
		display: flex;
		justify-content: space-between;
		align-items: center;
		gap: 8px;
		min-height: 36px;
	}
	.kicker {
		display: flex;
		flex-direction: column;
		gap: 6px;
		font-size: 12px;
		font-weight: 700;
		text-transform: uppercase;
		letter-spacing: 1.5px;
		opacity: 0.9;
	}
	.pips {
		display: flex;
		gap: 5px;
	}
	.pip {
		width: 20px;
		height: 6px;
		border-radius: 999px;
		background: #ffffff40;
		transition: background 0.4s;
	}
	.pip.ok {
		background: #6ee08f;
	}
	.pip.miss {
		background: #ff8a8a;
	}
	.pip.now {
		background: #fff;
		animation: breathe 1.6s ease-in-out infinite;
	}
	.swap-btn {
		min-height: 44px;
		padding: 0 14px;
		display: inline-flex;
		align-items: center;
		gap: 6px;
		border-radius: 999px;
		border: 1px solid #ffffff66;
		background: #00000030;
		color: #fff;
		font: inherit;
		font-size: 13px;
		font-weight: 700;
		transition: transform 0.12s, background 0.2s;
	}
	.swap-btn:active:not(:disabled) {
		transform: scale(0.95);
		background: #00000055;
	}
	.theme h1 {
		margin: 10px 0 30px;
		font-family: var(--display);
		font-size: clamp(34px, 10vw, 54px);
		line-height: 0.95;
		letter-spacing: 1px;
		text-shadow: 0 2px 0 #0004;
		overflow-wrap: anywhere;
	}
	/* The strip: round, title and the two ends on one line, so the line of cards has the screen. */
	.theme.compact {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		column-gap: 12px;
		align-items: center;
		padding: 10px 14px 12px;
		border-radius: 18px;
	}
	.compact .theme-top {
		display: contents;
	}
	.compact .kicker {
		flex-direction: row;
		flex-wrap: wrap;
		align-items: center;
		gap: 4px 10px;
		font-size: 11px;
		letter-spacing: 1px;
	}
	.compact .pip {
		width: 14px;
		height: 5px;
	}
	.compact .swap-btn {
		grid-area: 1 / 2 / 3 / 3;
	}
	.compact h1 {
		grid-area: 2 / 1;
		margin: 4px 0 0;
		font-size: 24px;
		line-height: 1;
		letter-spacing: 0.5px;
	}
	.compact .gauge {
		grid-column: 1 / -1;
		margin-top: 10px;
		display: grid;
		grid-template-columns: fit-content(36%) minmax(48px, 1fr) fit-content(36%);
		align-items: center;
		gap: 10px;
	}
	.compact .track {
		grid-area: 1 / 2;
		height: 8px;
		box-shadow: 0 0 0 2px #00000040;
	}
	.compact .marker {
		top: -4px;
	}
	.compact .marker em {
		display: none;
	}
	.compact .marker::after {
		width: 12px;
		height: 12px;
		border: 2px solid var(--ink);
		border-radius: 50%;
		background: #fff4e0;
	}
	.compact .ends {
		display: contents;
	}
	.compact .ends span {
		grid-row: 1;
		max-width: none;
		flex-direction: row;
		align-items: baseline;
		gap: 5px;
		font-size: 12px;
		line-height: 1.15;
	}
	.compact .ends span:last-child {
		flex-direction: row-reverse;
		align-items: baseline;
	}
	.compact .ends b {
		font-size: 18px;
	}
	.gauge .track {
		position: relative;
		height: 14px;
		border-radius: 999px;
		background: linear-gradient(90deg, #4aa3ff, #ffb347, #e5383b);
		box-shadow: 0 0 0 3px #00000040;
	}
	.marker {
		position: absolute;
		top: -30px;
		transform: translateX(-50%);
		display: flex;
		flex-direction: column;
		align-items: center;
		transition: left 0.4s;
	}
	.marker em {
		font-style: normal;
		font-family: var(--display);
		font-size: 20px;
		line-height: 1;
		background: #fff4e0;
		color: var(--ink);
		border-radius: 7px;
		padding: 3px 7px;
	}
	.marker::after {
		content: '';
		border: 6px solid transparent;
		border-top-color: #fff4e0;
	}
	.ends {
		display: flex;
		justify-content: space-between;
		gap: 12px;
		margin-top: 10px;
		font-size: 14px;
		font-weight: 600;
	}
	.ends span {
		display: flex;
		flex-direction: column;
		max-width: 48%;
	}
	.ends span:last-child {
		text-align: right;
		align-items: flex-end;
	}
	.ends b {
		font-family: var(--display);
		font-size: 28px;
		line-height: 1;
		opacity: 0.85;
	}

	/* ---- theme vote ---- */
	.vote {
		background: #3a2148;
		border: 1px solid var(--gold);
		border-radius: 16px;
		padding: 14px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.vote-title {
		margin: 0;
		display: flex;
		gap: 8px;
		align-items: flex-start;
	}
	.voters {
		display: flex;
		gap: 10px;
		flex-wrap: wrap;
	}
	.voter {
		position: relative;
		opacity: 0.55;
		transition: opacity 0.3s;
	}
	.voter.yes,
	.voter.no {
		opacity: 1;
	}
	.vmark {
		position: absolute;
		right: -5px;
		bottom: -5px;
		min-width: 20px;
		height: 20px;
		border-radius: 50%;
		display: grid;
		place-items: center;
		font-size: 12px;
		font-weight: 800;
		background: #5a3a68;
		color: #fff;
	}
	.voter.yes .vmark {
		background: #46d369;
		color: #0c2a14;
	}
	.voter.no .vmark {
		background: #ff6b6b;
		color: #3a0a0a;
	}
	.vote-actions {
		display: flex;
		gap: 8px;
	}
	.vote-actions > button {
		flex: 1;
		font-size: 14px;
	}
	.swap-note {
		margin: 0;
		padding: 10px 14px;
		border-radius: 12px;
		background: #3a2148;
		font-size: 14px;
		font-weight: 600;
	}

	/* ---- your big card ---- */
	.hand {
		display: flex;
		align-items: center;
		gap: 16px;
	}
	.hand-text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.hand-text h2 {
		margin: 0;
		font-size: 20px;
	}
	.hint {
		margin: 0;
		font-size: 15px;
		line-height: 1.35;
	}
	.bigcard {
		position: relative;
		/* Small enough that the clue box shows below it on every phone. */
		width: clamp(86px, 17svh, 150px);
		aspect-ratio: 5 / 7;
		flex: none;
		perspective: 1000px;
		border: 0;
		padding: 0;
		background: none;
		cursor: pointer;
		transition: transform 0.15s;
		container-type: inline-size;
	}
	.bigcard:active {
		transform: scale(0.97);
	}
	.inner {
		position: absolute;
		inset: 0;
		transform-style: preserve-3d;
		transition: transform 0.6s cubic-bezier(0.3, 0.8, 0.3, 1);
	}
	.flipped > .inner {
		transform: rotateY(180deg);
	}
	.face {
		position: absolute;
		inset: 0;
		backface-visibility: hidden;
		-webkit-backface-visibility: hidden;
		display: grid;
		place-items: center;
		border-radius: 18px;
	}
	.bigcard .front {
		background: linear-gradient(160deg, #fff8ea, #ffe6bd);
		color: var(--ink);
		box-shadow: 0 16px 36px #0008, inset 0 0 0 4px #fff8ea, inset 0 0 0 7px var(--gold);
		animation: float 4s ease-in-out infinite;
	}
	.big {
		font-family: var(--display);
		font-size: 62cqw;
		line-height: 1;
		color: var(--wine);
	}
	.mini-scale {
		position: absolute;
		left: 14%;
		right: 14%;
		bottom: 11%;
		height: 6px;
		border-radius: 999px;
		background: linear-gradient(90deg, #4aa3ff, #ffb347, #e5383b);
	}
	.mini-scale i {
		position: absolute;
		top: -3px;
		width: 12px;
		height: 12px;
		margin-left: -6px;
		border-radius: 50%;
		background: var(--ink);
		border: 2px solid #fff8ea;
	}
	.bigcard .back,
	.tiny .back,
	.dockcard .back {
		transform: rotateY(180deg);
		background:
			repeating-linear-gradient(45deg, #ffffff10 0 8px, transparent 8px 16px),
			linear-gradient(160deg, #7a2e3a, #4a1a3a);
		box-shadow: 0 16px 36px #0008, inset 0 0 0 4px #4a1a3a, inset 0 0 0 6px var(--gold);
		color: var(--gold);
	}
	.logo {
		font-family: var(--display);
		font-size: 32cqw;
		line-height: 0.9;
		letter-spacing: 3px;
		text-align: center;
	}

	/* ---- panels ---- */
	.panel {
		background: #2f1a3d;
		border: 1px solid #4a2d59;
		border-radius: 18px;
		padding: 16px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.panel h3,
	.line-head h2 {
		margin: 0;
		font-size: 18px;
	}
	.panel h3 {
		font-size: 14px;
		color: #cdb8d6;
	}
	.line-head {
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.small {
		font-size: 13px;
		color: #cdb8d6;
		margin: 0;
	}
	.center {
		text-align: center;
	}
	.clue-form {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
		width: 100%;
	}
	.field {
		position: relative;
		flex: 1;
		min-width: 0;
		display: flex;
	}
	/* Changing a clue: the whole width for the words, the buttons below. */
	.editing .field {
		flex-basis: 100%;
	}
	.editing .btn {
		flex: 1;
	}
	.left {
		position: absolute;
		right: 10px;
		bottom: 3px;
		font-size: 10px;
		color: #cdb8d6;
		pointer-events: none;
	}
	input {
		flex: 1;
		min-width: 0;
		min-height: 48px;
		font-size: 16px;
		padding: 0 14px;
		border-radius: 12px;
		border: 1px solid #5a3a68;
		background: #1a0f22;
		color: inherit;
		transition: border-color 0.2s, box-shadow 0.2s;
	}
	input:focus-visible {
		outline: none;
		border-color: var(--gold);
		box-shadow: 0 0 0 3px #ffb34740;
	}
	.sr {
		position: absolute;
		left: -9999px;
	}
	.btn {
		min-height: 48px;
		padding: 0 20px;
		border-radius: 12px;
		border: 1px solid transparent;
		font: inherit;
		font-weight: 700;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		transition: transform 0.12s, opacity 0.2s, filter 0.2s;
	}
	.btn:active:not(:disabled) {
		transform: scale(0.97);
	}
	.btn.primary {
		background: linear-gradient(180deg, #ffc067, var(--gold));
		color: var(--ink);
		box-shadow: 0 4px 14px #ffb34733;
	}
	.btn.ghost {
		border-color: #5a3a68;
		background: transparent;
		color: inherit;
	}
	.btn:disabled {
		opacity: 0.5;
	}
	.block {
		width: 100%;
	}
	.ghost {
		min-height: 44px;
		padding: 0 14px;
		border-radius: 10px;
		border: 1px solid #5a3a68;
		background: transparent;
		color: inherit;
		font: inherit;
		transition: transform 0.12s, background 0.2s;
	}
	.ghost:active {
		transform: scale(0.96);
		background: #3a2148;
	}
	.pulse {
		animation: glow 1.8s ease-in-out infinite;
	}
	.sent-row {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	.sent-row .ghost {
		flex: none;
		font-size: 14px;
	}
	.sent {
		display: flex;
		align-items: center;
		gap: 6px;
		margin: 0;
		min-width: 0;
		color: #6ee08f;
	}
	.sent :global(svg) {
		flex: none;
	}
	.sent strong {
		min-width: 0;
		overflow-wrap: anywhere;
		color: #fff4e0;
	}
	.clues {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.clues li {
		display: flex;
		align-items: center;
		gap: 8px;
		max-width: 100%;
		padding: 5px 12px 5px 5px;
		border-radius: 10px;
		border: 1px solid #4a2d59;
		font-size: 14px;
		line-height: 1.2;
		color: #cdb8d6;
	}
	.clues li.done {
		background: #3a2148;
		border-color: #ffb34766;
		color: #fff4e0;
	}
	.said {
		min-width: 0;
		overflow-wrap: anywhere;
	}

	/* ---- the line of big cards ---- */
	.rail-end {
		font-size: 12px;
		font-weight: 700;
		letter-spacing: 1px;
		text-transform: uppercase;
	}
	.rail-end.low {
		color: #7bb8ff;
	}
	.rail-end.high {
		color: #ff8a8a;
		text-align: right;
	}
	.line {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.item {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.line.dense,
	.line.dense .item {
		gap: 6px;
	}
	.line.dense .slot {
		min-height: 44px;
		border-radius: 10px;
		font-size: 14px;
	}
	.line.dense .plus {
		font-size: 18px;
	}
	.line.dense .lcard {
		min-height: 62px;
		gap: 10px;
		padding: 8px 10px 8px 14px;
		border-radius: 14px;
	}
	.line.dense .rank {
		font-size: 22px;
	}
	.line.dense .who {
		min-width: 44px;
		min-height: 44px;
	}
	.line.dense .clue {
		font-size: 16px;
	}
	.line.dense .tiny {
		width: 40px;
		height: 56px;
	}
	.line.dense .tn {
		font-size: 24px;
	}
	.line.dense .q {
		font-size: 22px;
	}
	.slot {
		width: 100%;
		min-height: 48px;
		border-radius: 14px;
		border: 2px dashed #ffb34799;
		background: #ffb3470d;
		color: var(--gold);
		font: inherit;
		font-weight: 700;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 10px;
		transition: background 0.2s, transform 0.12s;
		animation: breathe 2.2s ease-in-out infinite;
	}
	.plus {
		font-size: 24px;
		line-height: 1;
	}
	.slot:active:not(:disabled) {
		background: #ffb34733;
		transform: scale(0.98);
	}
	.lcard {
		position: relative;
		display: grid;
		grid-template-columns: auto auto 1fr auto;
		align-items: center;
		gap: 12px;
		min-height: 96px;
		padding: 12px 14px 12px 16px;
		border-radius: 18px;
		background: #fff4e0;
		color: var(--ink);
		overflow: hidden;
		box-shadow: 0 8px 20px #0005;
		transition: background 0.4s, box-shadow 0.4s;
	}
	.lcard::before {
		content: '';
		position: absolute;
		left: 0;
		top: 0;
		bottom: 0;
		width: 7px;
		background: hsl(var(--spot) 85% 55%);
	}
	.lcard.mine {
		box-shadow: 0 0 0 3px var(--gold), 0 8px 20px #0005;
	}
	.lcard.wrong {
		background: #ffd9d9;
		animation: shake 0.5s;
	}
	.lcard.right {
		background: #d8f7e1;
		animation: pop 0.4s;
	}
	.rank {
		font-family: var(--display);
		font-size: 30px;
		line-height: 1;
		color: hsl(var(--spot) 70% 38%);
		min-width: 18px;
		text-align: center;
	}
	.who {
		border: 0;
		background: none;
		padding: 0;
		min-width: 48px;
		min-height: 48px;
		display: grid;
		place-items: center;
	}
	.txt {
		display: flex;
		flex-direction: column;
		min-width: 0;
		gap: 2px;
	}
	.pname {
		font-size: 13px;
		font-weight: 700;
		color: #6b4a7a;
	}
	.clue {
		font-size: 19px;
		font-weight: 600;
		font-style: italic;
		line-height: 1.15;
		overflow-wrap: anywhere;
	}
	.tiny {
		position: relative;
		width: 58px;
		height: 80px;
		perspective: 600px;
	}
	.tiny .face {
		border-radius: 10px;
	}
	/* Line cards start face down; "flipped" here means face up. */
	.tiny > .inner {
		transform: rotateY(180deg);
	}
	.tiny.flipped > .inner {
		transform: rotateY(0deg);
	}
	.tiny .front {
		background: linear-gradient(160deg, #fff, #f2e6d0);
		box-shadow: inset 0 0 0 2px #fff, inset 0 0 0 3px #d9c8a8;
		color: var(--ink);
	}
	.tiny .front.good {
		color: #1d7a3c;
	}
	.tiny .front.bad {
		color: #c0262b;
	}
	.tiny .back {
		box-shadow: inset 0 0 0 2px #4a1a3a, inset 0 0 0 3px var(--gold);
	}
	.tn {
		font-family: var(--display);
		font-size: 34px;
		line-height: 1;
	}
	.tn.gold {
		color: var(--wine);
	}
	.q {
		font-family: var(--display);
		font-size: 32px;
	}
	.verdict {
		margin: 0;
		text-align: center;
		font-weight: 700;
		font-size: 17px;
		color: #ff8a8a;
	}
	.verdict.good,
	.over h1.good {
		color: #6ee08f;
	}
	.pending {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.pending li {
		display: flex;
		align-items: center;
		gap: 10px;
		overflow-wrap: anywhere;
	}

	/* ---- dock ---- */
	.dock {
		position: sticky;
		bottom: 0;
		z-index: 10;
		margin: auto -16px calc(-24px - var(--safe-bottom));
		padding: 10px 16px calc(12px + var(--safe-bottom));
		background: linear-gradient(180deg, #241230d9, #1a0f22);
		backdrop-filter: blur(10px);
		border-top: 1px solid #4a2d59;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.dock-row {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.dock-text {
		flex: 1;
		min-width: 0;
		font-size: 14px;
		line-height: 1.3;
		overflow-wrap: anywhere;
	}
	.dock .btn {
		padding: 0 12px;
		line-height: 1.15;
		overflow-wrap: anywhere;
	}
	.grow {
		flex: 1;
		min-width: 0;
	}
	.ask {
		margin: 0;
		font-size: 14px;
		font-weight: 600;
		text-align: center;
	}
	/* While a button that was just born ignores taps (FINGER), it is still coming in. */
	.arm {
		animation: arm 0.7s ease-in;
	}
	.arm.pulse {
		animation: arm 0.7s ease-in, glow 1.8s ease-in-out 0.7s infinite;
	}
	.dockcard {
		position: relative;
		width: 44px;
		height: 60px;
		perspective: 600px;
		border: 0;
		padding: 0;
		background: none;
		flex: none;
	}
	.dockcard .front {
		background: linear-gradient(160deg, #fff8ea, #ffe6bd);
		color: var(--wine);
		font-family: var(--display);
		font-size: 30px;
		border-radius: 10px;
		box-shadow: inset 0 0 0 2px #fff8ea, inset 0 0 0 3px var(--gold);
	}
	.dockcard .face {
		border-radius: 10px;
		font-family: var(--display);
		font-size: 28px;
	}

	/* ---- the end ---- */
	.over {
		text-align: center;
		align-items: stretch;
	}
	.stars {
		display: flex;
		justify-content: center;
		gap: 10px;
		font-size: 52px;
		line-height: 1;
	}
	.star {
		color: #4a2d59;
	}
	.star.on {
		color: var(--gold);
		text-shadow: 0 0 18px #ffb347aa;
	}
	.over h1 {
		margin: 0;
		font-family: var(--display);
		font-size: 40px;
		line-height: 1;
		color: #ffd29a;
	}
	.over p {
		margin: 0;
	}
	.history,
	.final {
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: 6px;
		text-align: left;
	}
	.mark {
		display: inline-block;
		min-width: 28px;
		text-align: center;
		border-radius: 6px;
		background: #7a2e3a;
		font-weight: 700;
		font-size: 12px;
		padding: 2px 6px;
		margin-right: 8px;
	}
	.mark.good {
		background: #1d7a3c;
	}
	.last summary {
		min-height: 44px;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		font-weight: 700;
		color: #cdb8d6;
		cursor: pointer;
		list-style: none;
	}
	.last summary::-webkit-details-marker {
		display: none;
	}
	.last summary::after {
		content: '▾';
		transition: rotate 0.2s;
	}
	.last[open] summary::after {
		rotate: 180deg;
	}
	.final li {
		display: flex;
		justify-content: space-between;
	}
	.final li.wrong {
		color: #ff8a8a;
	}
	.error {
		color: #ff8a8a;
		margin: 0;
	}
	.link {
		align-self: center;
		min-height: 44px;
		background: none;
		border: 0;
		color: #cdb8d6;
		text-decoration: underline;
		font: inherit;
	}

	/* ---- the host's "end the match?" sheet: from the bottom on a phone, centered on a computer ---- */
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 65;
		background: #0d0612c4;
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.sheet-card {
		width: 100%;
		max-width: 560px;
		background: #2f1a3d;
		border: 1px solid #4a2d59;
		border-bottom: 0;
		border-radius: 20px 20px 0 0;
		padding: 22px 16px calc(20px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
		box-shadow: 0 -12px 34px #0008;
	}
	.sheet-card:focus {
		outline: none;
	}
	.sheet-card h2 {
		margin: 0;
		font-size: 20px;
	}
	.btn.danger {
		background: #c9302c;
		color: #fff;
	}

	/* A phone says "toque"; a mouse says "clique". */
	.mouse {
		display: none;
	}
	@media (hover: hover) and (pointer: fine) {
		.touch {
			display: none;
		}
		.mouse {
			display: inline;
		}
		.btn:hover:not(:disabled) {
			filter: brightness(1.08);
		}
		.btn.ghost:hover:not(:disabled) {
			background: #3a2148;
			filter: none;
		}
		.link:hover {
			color: #fff4e0;
		}
	}
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			max-width: 420px;
			border-bottom: 1px solid #4a2d59;
			border-radius: 20px;
			padding-bottom: 22px;
		}
	}

	/* ---- confetti ---- */
	.confetti {
		position: fixed;
		inset: 0;
		pointer-events: none;
		overflow: hidden;
		z-index: 40;
	}
	.confetti i {
		position: absolute;
		top: -12px;
		width: 9px;
		height: 14px;
		border-radius: 2px;
		animation-name: fall;
		animation-timing-function: cubic-bezier(0.3, 0.6, 0.5, 1);
		animation-fill-mode: both;
	}

	@keyframes arm {
		from {
			opacity: 0.45;
		}
	}
	@keyframes breathe {
		50% {
			opacity: 0.6;
		}
	}
	@keyframes float {
		50% {
			transform: translateY(-5px);
		}
	}
	@keyframes glow {
		50% {
			box-shadow: 0 0 0 6px #ffb34726, 0 4px 14px #ffb34744;
		}
	}
	@keyframes shake {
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
		40% {
			transform: scale(1.03);
		}
	}
	@keyframes fall {
		to {
			transform: translateY(105vh) rotate(var(--spin));
			opacity: 0.9;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.es *,
		.es *::before {
			animation: none !important;
			transition: none !important;
		}
		.confetti {
			display: none;
		}
	}
</style>
