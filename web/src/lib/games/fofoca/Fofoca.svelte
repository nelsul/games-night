<script lang="ts">
	// A Fofoca match. Everything shown comes from the server's view for this player; this
	// file never decides a rule. Who lives behind each closed window only arrives for the
	// two Fontes (and for everyone once the match is over).
	import { tick, untrack } from 'svelte';
	import { fade, fly, scale } from 'svelte/transition';
	import { backOut } from 'svelte/easing';
	import { feel, haptic, ms, saveFeel, sound } from '$lib/feel.svelte';
	import { api, ApiError, type Room, type RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Announcements from '$lib/components/Announcements.svelte';
	import { Announcer } from '$lib/announcer.svelte';
	import Title from './Title.svelte';
	import WindowArt from './art/WindowArt.svelte';
	import { fit, fitLine, split } from './fit';
	import { groups, sindicoColor, skipAfter, type GameEvent, type MatchView, type WindowView } from './types';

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
	const name = (id?: string) => (!id ? 'Alguém' : id === me ? 'você' : (people[id]?.name ?? 'Alguém').split(' ')[0]);
	const Name = (id?: string) => {
		const n = name(id);
		return n.charAt(0).toUpperCase() + n.slice(1);
	};
	const group = (t: number) => groups[t] ?? groups[0];

	const playing = $derived(match.turn);
	const myTurn = $derived(match.my_team === playing && match.phase !== 'over');
	const canClue = $derived(myTurn && match.is_fonte && match.phase === 'clue');
	const canOpen = $derived(myTurn && !match.is_fonte && match.phase === 'guess');
	const fonteOf = (t: number) => match.teams[t]?.fonte;

	let error = $state('');
	let busy = $state(false);
	/** The question open in the sheet: end the match, or skip a stalled turn. */
	let ask = $state<'stop' | 'skip' | null>(null);

	async function send(action: Record<string, unknown>) {
		if (busy) return false;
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
		}
	}

	// Something just happened, and other buttons may have come up under the same finger: for a
	// moment they don't answer, so the second tap of a double "Abrir" isn't a "Passar a vez".
	const HOLD = 600;
	let still = $state(false);
	let stillTimer: ReturnType<typeof setTimeout> | undefined;
	function hold() {
		still = true;
		clearTimeout(stillTimer);
		stillTimer = setTimeout(() => (still = false), HOLD);
	}
	// What I'm looking at when I act: the server refuses a move made over something newer.
	const seen = $derived(match.events.at(-1)?.seq ?? 0);

	async function stop() {
		ask = null;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}

	function onkeydown(e: KeyboardEvent) {
		if (ask && e.key === 'Escape') ask = null;
	}

	// Nobody has moved for a while (someone's phone died): the host may skip the turn. Not
	// while the host is the one who can play.
	let stalled = $state(false);
	$effect(() => {
		const left = skipAfter - match.idle;
		stalled = left <= 0;
		if (left <= 0) return;
		const t = setTimeout(() => (stalled = true), left * 1000 + 500);
		return () => clearTimeout(t);
	});
	const canSkip = $derived(isHost && stalled && match.phase !== 'over' && !canClue && !canOpen);
	async function skip() {
		ask = null;
		await send({ type: 'skip_turn' });
	}

	function toggleSound() {
		feel.sound = !feel.sound;
		saveFeel();
		if (feel.sound) sound('select');
	}

	// ---- The Fonte writes the clue ----
	let clueWord = $state('');
	/** 0 until one is picked: the keyboard's own send key must not choose for the person. */
	let clueNumber = $state(0);
	let numberMissing = $state(false);
	const clueOk = $derived(/^(?=.{2,24}$)\p{L}+(-\p{L}+)*$/u.test(clueWord.trim()));
	// Why the button is off, while what's typed can't be a clue.
	const clueHint = $derived.by(() => {
		const w = clueWord.trim();
		if (/\s/.test(w)) return 'Uma palavra só, sem espaço.';
		if (/[^\p{L}-]/u.test(w)) return 'Só letras: sem números nem símbolos.';
		if (/^-|-$|--/.test(w)) return 'O hífen só vale no meio da palavra.';
		if (numberMissing) return 'Escolha quantas janelas têm a ver com ela.';
		return '';
	});
	async function giveClue(e: SubmitEvent) {
		e.preventDefault();
		if (!clueOk) return;
		if (!clueNumber) {
			error = '';
			numberMissing = true;
			haptic('warning');
			return;
		}
		if (await send({ type: 'clue', word: clueWord.trim(), number: clueNumber })) {
			sound('push');
			haptic('select');
			clueWord = '';
			clueNumber = 0;
		}
	}

	// On a phone the keyboard takes half the screen, and the Fonte needs the whole building to
	// think of a word: while the field has focus, the page is only the building and the form, in
	// the part of the screen that is left (the visual viewport, as in RoomChat). The size is
	// guessed until the keyboard is up, so the field is already in sight and the phone has no
	// reason to scroll to it.
	let focused = $state(false);
	let screen = $state({ top: 0, height: 0, tallest: 0 });
	const writing = $derived(canClue && focused);
	const space = $derived(screen.tallest - screen.height > 120 ? screen.height : Math.round(screen.tallest * 0.54));
	$effect(() => {
		const vv = window.visualViewport;
		if (!vv) return;
		let width = 0;
		const on = () => {
			const tallest = vv.width === width ? Math.max(untrack(() => screen.tallest), vv.height) : vv.height;
			width = vv.width;
			screen = { top: vv.offsetTop, height: vv.height, tallest };
		};
		on();
		vv.addEventListener('resize', on);
		vv.addEventListener('scroll', on);
		return () => {
			vv.removeEventListener('resize', on);
			vv.removeEventListener('scroll', on);
		};
	});
	$effect(() => {
		if (!canClue) focused = false;
	});
	// Safari paints its status bar with the color at the top of the screen, and keeps it: a strip
	// of the page's own color stays there while writing and a moment after, or the bar would be
	// left with the building's.
	let tinted = $state(false);
	$effect(() => {
		if (writing) {
			tinted = true;
			return;
		}
		const t = setTimeout(() => (tinted = false), 1500);
		return () => clearTimeout(t);
	});
	let scrolled = 0;
	function startWriting() {
		// A computer has no keyboard on the screen, and a phone lying down has the building beside.
		if (!screen.tallest || !matchMedia('(pointer: coarse)').matches || matchMedia('(orientation: landscape) and (max-height: 520px)').matches) return;
		scrolled = window.scrollY;
		focused = true;
	}
	async function stopWriting() {
		if (!focused) return;
		focused = false;
		await tick();
		window.scrollTo({ top: scrolled });
	}
	// Pressing a button of the form leaves the focus in the field, and the keyboard up.
	const keepFocus = (e: MouseEvent) => e.preventDefault();

	// ---- Vizinhos open windows ----
	let selected = $state(-1);
	$effect(() => {
		// A window opened (by anyone) or a turn change drops the pick.
		if (selected >= 0 && (!canOpen || match.windows[selected]?.open)) selected = -1;
	});
	function tapWindow(i: number) {
		if (!canOpen || match.windows[i].open) return;
		sound('tap');
		error = '';
		selected = selected === i ? -1 : i;
	}
	async function openSelected() {
		const i = selected;
		if (i < 0 || still) return;
		await send({ type: 'open', window: i, seq: seen });
	}
	async function pass() {
		if (still) return;
		await send({ type: 'pass', seq: seen });
	}

	// ---- What happened: announcements and sounds ----
	const announcer = new Announcer(() => match.phase);
	let lastSeq = -1;
	// What to say once the window that was just opened has been seen.
	let later: ReturnType<typeof setTimeout> | undefined;
	function soon(wait: number, say: () => void) {
		clearTimeout(later);
		later = setTimeout(say, wait);
	}
	// The window that just opened, and how it went.
	let fresh = $state<{ word: string; how: 'own' | 'nobody' | 'rival' | 'sindico' | 'last' } | null>(null);
	let freshTimer: ReturnType<typeof setTimeout> | undefined;
	// The match just ended: the last window has the screen before anything else shows.
	let settling = $state(false);
	let finale = $state(false);
	const FINALE = 1400;

	// Before the screen changes, so nothing of the end flashes under the last window.
	$effect.pre(() => {
		const events = match.events;
		untrack(() => hear(events));
	});
	$effect(() => () => {
		clearTimeout(later);
		clearTimeout(freshTimer);
		clearTimeout(stillTimer);
	});
	$effect(() => {
		if (!finale || settling || announcer.current) return;
		finale = false;
		onmoment?.(false);
	});

	function hear(events: GameEvent[]) {
		const newest = events.length ? events[events.length - 1].seq : 0;
		if (lastSeq < 0) {
			// Joining (or reloading) mid-match: no replay of the past. A match that just started
			// says who I am in it.
			lastSeq = newest;
			if (newest === 1 && match.idle < 15) welcome(events[0]);
			return;
		}
		if (newest < lastSeq) lastSeq = 0; // another match
		const news = events.filter((e) => e.seq > lastSeq);
		lastSeq = newest;
		if (!news.length) return;
		// Something happened: what was being said (or asked) about the moment before is old.
		error = '';
		if (ask === 'skip') ask = null;
		hold();
		settling = false;
		clearTimeout(later);
		announcer.clear();
		const last = news[news.length - 1];
		for (const e of news) if (e.type === 'open') opened(e, last);
		if (last.type === 'start') welcome(last);
		else if (last.type === 'clue') heardClue(last);
		else if (last.type === 'win') ended(last);
		else if (match.phase === 'clue') turnOver(last);
	}

	function welcome(e: GameEvent) {
		const mine = match.my_team;
		const g = group(mine < 0 ? e.team : mine);
		const starts = `A ${group(e.team).name} começa.`;
		if (canClue) sound('turn');
		announcer.push({
			kicker: 'A fofoca vai começar',
			title: mine < 0 ? `${g.name} começa` : match.is_fonte ? `Você é a Fonte do ${g.short}` : `Você é vizinho do ${g.short}`,
			text:
				mine < 0
					? `A Fonte é ${name(e.player)}.`
					: canClue
						? 'Sua turma começa: solte a primeira fofoca.'
						: match.is_fonte
							? `Só as Fontes veem quem mora em cada janela. ${starts}`
							: `Sua Fonte é ${name(fonteOf(mine))}. ${starts}`,
			tone: g.color,
			faces: [fonteOf(mine < 0 ? e.team : mine)],
			hold: 3500,
			phase: 'clue'
		});
	}

	function heardClue(e: GameEvent) {
		if (e.player === me) return; // whoever wrote it knows
		const g = group(e.team);
		if (canOpen) {
			sound('turn');
			haptic('select');
		} else sound('push');
		announcer.push({
			kicker: `Fofoca do ${g.short}`,
			title: `${(e.word ?? '').toUpperCase()} ·\u00a0${e.number}`,
			text: canOpen ? `Vocês podem abrir até ${(e.number ?? 0) + 1} janelas.` : `${Name(e.player)} soltou a fofoca.`,
			tone: g.color,
			faces: e.player ? [e.player] : [],
			hold: 3000,
			phase: 'guess'
		});
	}

	function opened(e: GameEvent, last: GameEvent) {
		const own = e.owner === `team${e.team}`;
		const how = e.owner === 'sindico' ? 'sindico' : last.type === 'win' ? 'last' : own ? 'own' : e.owner === 'nobody' ? 'nobody' : 'rival';
		fresh = { word: e.word ?? '', how };
		clearTimeout(freshTimer);
		freshTimer = setTimeout(() => (fresh = null), 1800);
		if (how === 'sindico') {
			sound('rollback');
			haptic('warning');
		} else if (own || how === 'last') {
			sound('reveal');
			haptic('select');
		} else {
			sound('rollback');
		}
	}

	// The turn went to the other group: why, and whose it is now.
	function turnOver(e: GameEvent) {
		const now = group(match.turn);
		const before = group(1 - match.turn);
		const why =
			e.type === 'pass'
				? `${Name(e.player)} passou a vez`
				: e.type === 'skip'
					? `${Name(e.player)} pulou a vez do ${before.short}`
					: e.owner === 'nobody'
						? 'Ninguém em casa'
						: e.owner === `team${match.turn}`
							? `Era vizinho do ${now.short}`
							: 'Acabaram as janelas da fofoca';
		if (e.type !== 'open') sound('select');
		soon(e.type === 'open' ? 1100 : 0, () => {
			if (canClue) {
				sound('turn');
				haptic('success');
			}
			announcer.push({
				kicker: why,
				title: canClue ? 'Sua vez de fofocar!' : `Vez do ${now.short}`,
				text: canClue ? 'Escreva uma palavra e um número.' : `${Name(fonteOf(match.turn))} está pensando na fofoca.`,
				tone: now.color,
				hold: 2000,
				phase: 'clue'
			});
		});
	}

	function ended(e: GameEvent) {
		settling = true;
		finale = true;
		onmoment?.(true);
		soon(FINALE, () => {
			// The end card and the key come once the announcement covers the building.
			soon(300, () => (settling = false));
			sound(match.my_team === 1 - e.team ? 'lose' : 'win');
			announcer.push({
				kicker: e.reason === 'sindico' ? 'O síndico apareceu!' : ownGoal ? 'Gol contra!' : 'Fofoca completa',
				title: endTitle,
				text: endText,
				tone: e.reason === 'sindico' ? sindicoColor : group(e.team).color,
				art: e.reason === 'sindico' ? 'sindico' : undefined,
				faces: e.reason === 'sindico' ? [] : (match.teams[e.team]?.players ?? [])
			});
		});
	}

	// How it ended, told to whoever is looking: the last window opened decided it.
	const closing = $derived(match.events.filter((e) => e.type === 'open').at(-1));
	const ownGoal = $derived(match.reason === 'all' && !!closing && closing.team !== match.winner);
	const endTitle = $derived(
		match.my_team < 0 ? `${group(match.winner).name} venceu!` : match.my_team === match.winner ? 'Sua turma venceu!' : 'Sua turma perdeu'
	);
	const endText = $derived.by(() => {
		const g = group(match.winner);
		const lost = match.my_team === 1 - match.winner ? `A ${g.name} venceu. ` : '';
		if (!closing) return lost;
		const did = `${lost}${Name(closing.player)} abriu ${(closing.word ?? '').toUpperCase()}`;
		if (match.reason === 'sindico') return `${did}: era o síndico.`;
		return ownGoal ? `${did} e entregou a vitória ao ${g.short}.` : `${did}, o último vizinho do ${g.short}.`;
	});

	function story(e: GameEvent): string {
		const g = group(e.team);
		switch (e.type) {
			case 'start':
				return `A ${g.name} começa. A Fonte é ${name(e.player)}.`;
			case 'clue':
				return `${Name(e.player)} (${g.short}): “${e.word}”, ${e.number}.`;
			case 'open': {
				const who =
					e.owner === 'sindico'
						? 'o síndico!'
						: e.owner === 'nobody'
							? 'ninguém em casa.'
							: e.owner === `team${e.team}`
								? `um vizinho do ${g.short}.`
								: `um vizinho do ${group(1 - e.team).short}.`;
				return `${Name(e.player)} abriu ${(e.word ?? '').toUpperCase()}: ${who}`;
			}
			case 'pass':
				return `${Name(e.player)} passou a vez do ${g.short}.`;
			case 'skip':
				return `${Name(e.player)} pulou a vez do ${g.short}: ninguém jogava.`;
			case 'win':
				return `${g.name} venceu.`;
		}
		return '';
	}
	const recent = $derived(match.events.filter((e) => !settling || e.type !== 'win').slice(-3).reverse());

	// ---- Looks ----
	// Where each word may break in two, if its window is too narrow for it (fit.ts).
	const pieces = $derived(match.windows.map((w) => split(w.word)));
	const colors = { team0: groups[0].color, team1: groups[1].color, sindico: sindicoColor, nobody: undefined };
	const residents = { team0: 'vizinho do 301', team1: 'vizinho do 302', sindico: 'síndico', nobody: 'ninguém em casa' };
	// The key comes for everyone with the end of the match: it waits for the last window.
	const ownerOf = (w: WindowView) => (settling && !w.open && !match.is_fonte ? undefined : w.owner);
	const waitingText = $derived.by(() => {
		const g = group(playing);
		if (match.phase === 'over') return match.reason === 'sindico' ? 'O síndico!' : 'Era o último vizinho!';
		if (match.phase === 'clue') {
			return match.my_team === playing ? `${Name(fonteOf(playing))} está pensando na fofoca…` : `A Fonte do ${g.short} está pensando na fofoca…`;
		}
		if (myTurn && match.is_fonte) return 'Agora é com os vizinhos. Bico calado!';
		return `A turma do ${g.short} está abrindo janelas…`;
	});
</script>

<svelte:window {onkeydown} />

{#snippet problem()}
	<p class="error" role="alert" transition:fade={{ duration: ms(150) }}>{error}</p>
{/snippet}

<div
	class="ff"
	class:playing={match.phase !== 'over' || settling}
	class:pen={canClue}
	class:writing
	style="--c0:{groups[0].color}; --c1:{groups[1].color}; --now:{group(playing).color}; --vtop:{screen.top}px; --space:{space}px"
>
	<header class="bar">
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		<Title size={26} />
		<span class="bar-actions">
			<button class="pill" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'} aria-pressed={feel.sound}>
				<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
			</button>
			<button class="pill" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
				<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
			</button>
		</span>
	</header>

	<!-- Who is playing and what is going on; beside the building on a wide screen -->
	<div class="top">
		<!-- The two groups: who is in each, the Fonte, and how many neighbors are left -->
		<section class="groups" aria-label="Turmas">
			{#each match.teams as t, i (i)}
				<div class="group" class:active={i === playing && match.phase !== 'over'} class:mine={i === match.my_team} style="--g:{group(i).color}">
					<div class="g-top">
						<strong>{group(i).short}</strong>
						{#if i === match.my_team}<span class="you">sua turma</span>{/if}
						{#key t.left}
							<b class="left" in:scale={{ start: 1.6, duration: ms(260), easing: backOut }} aria-label="Faltam {t.left}">{t.left}</b>
						{/key}
					</div>
					<div class="faces">
						{#each t.players as p (p)}
							<button class="face" class:fonte={p === t.fonte} onclick={() => onplayer?.(p)} aria-label="{Name(p)}{p === t.fonte ? ', Fonte' : ''}">
								<span class="ring"><Avatar user={people[p]} size={26} radius={13} /></span>
								{#if p === t.fonte}
									<svg class="says" viewBox="0 0 16 14" width="15" height="13" aria-hidden="true">
										<path d="M3 1h10a2 2 0 0 1 2 2v5a2 2 0 0 1-2 2H7l-3 3v-3H3a2 2 0 0 1-2-2V3a2 2 0 0 1 2-2z" />
										<circle cx="5" cy="5.5" r="1" /><circle cx="8" cy="5.5" r="1" /><circle cx="11" cy="5.5" r="1" />
									</svg>
								{/if}
							</button>
						{/each}
					</div>
					<span class="g-sub">faltam {t.left} de {t.total}</span>
				</div>
			{/each}
		</section>

		{#if (match.phase !== 'over' || settling) && !canClue}
			<!-- The clue being played, or who is thinking (the Fonte who is writing knows) -->
			{#if match.clue}
				{@const c = match.clue}
				<div class="clue" style="--g:{group(c.team).color}" in:fly={{ y: -8, duration: ms(220) }}>
					<span class="bubble" use:fitLine={c.word}>“{c.word}”</span>
					<span class="num">{c.number}</span>
					<span class="clue-left small">{c.left} {c.left === 1 ? 'janela' : 'janelas'}<br />ainda</span>
				</div>
			{:else}
				<p class="waiting">{waitingText}</p>
			{/if}
		{/if}

		{#if match.is_fonte && match.phase !== 'over'}
			<p class="legend small">
				Só você vê: <span class="sw" style="--s:var(--c0)"></span>301 <span class="sw" style="--s:var(--c1)"></span>302
				<span class="sw striped" style="--s:{sindicoColor}"></span>síndico <span class="sw empty"></span>ninguém
			</p>
		{/if}
	</div>

	<!-- The building -->
	<section class="facade" class:picking={canOpen} class:alarm={fresh?.how === 'sindico'} aria-label="Fachada do prédio">
		{#each match.windows as w, i (i)}
			{@const owner = ownerOf(w)}
			{@const p = pieces[i]}
			{@const how = w.open && fresh?.word === w.word ? fresh.how : ''}
			<button
				class="win {owner ?? 'unknown'} {how && `fresh f-${how}`}"
				class:open={w.open}
				class:keyed={!w.open && !!owner}
				class:sel={selected === i}
				style="--o:{(owner && colors[owner]) ?? 'transparent'}"
				disabled={!canOpen || w.open}
				onclick={() => tapWindow(i)}
				aria-pressed={selected === i}
				aria-label="{w.word}{owner ? `: ${residents[owner]}${w.open ? '' : ', janela fechada'}` : ''}"
			>
				{#if how}<span class="shutters" aria-hidden="true"><i></i><i></i></span>{/if}
				{#if w.open}
					<span class="who" in:scale={{ start: 0.4, duration: ms(320), delay: ms(260), easing: backOut }}>
						<WindowArt kind={owner ?? 'nobody'} size={30} />
					</span>
				{:else if owner && owner !== 'nobody'}
					<!-- Who lives there, not by color alone -->
					<span class="mark" aria-hidden="true">
						{#if owner === 'sindico'}
							<svg viewBox="-1 -1 28 11" width="28" height="11"><path d="M13 2.5C11 0 7 0 5 3 4 4.5 2 5 0 4.5 2 9 9 9.5 13 6 17 9.5 24 9 26 4.5 24 5 22 4.5 21 3 19 0 15 0 13 2.5z" /></svg>
						{:else}{owner === 'team0' ? '301' : '302'}{/if}
					</span>
				{/if}
				<span class="word" use:fit={`${w.word} ${w.open} ${owner}`}
					>{#if p}{p.head}<span class="dash" class:soft={!p.hard}>-</span><span class="tail">{p.tail}</span>{:else}{w.word}{/if}</span
				>
			</button>
		{/each}
	</section>

	<!-- What to do about it, and what happened -->
	<div class="side">
		{#if match.phase === 'over' && !settling}
			<section class="over" in:fly={{ y: 16, duration: ms(320) }} style="--g:{group(match.winner).color}">
				<h1>{endTitle}</h1>
				<p class="muted">{endText} Agora todo mundo vê quem morava onde.</p>
				{#if isHost}
					<button class="btn primary block" onclick={stop}>Jogar de novo</button>
				{:else}
					<p class="muted center small">Esperando o host começar outra partida.</p>
				{/if}
				<button class="btn ghost block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
			</section>
		{/if}

		<!-- The dock: what this person can do now -->
		{#if match.phase !== 'over'}
			<div class="dock" class:still={canClue}>
				{#if canClue}
					<form class="clue-form" onsubmit={giveClue}>
						<!-- One line above the field: what to write, or what's wrong with it -->
						{#if error}
							<p class="note error" id="clue-note" role="alert">{error}</p>
						{:else if clueHint}
							<p class="note warn small" id="clue-note" role="status">{clueHint}</p>
						{:else}
							<p class="note idle small" id="clue-note">Uma palavra e quantas janelas têm a ver com ela</p>
						{/if}
						<input
							class="clue-input"
							aria-label="Sua fofoca, uma palavra só"
							aria-describedby="clue-note"
							autocomplete="off"
							autocapitalize="none"
							autocorrect="off"
							spellcheck="false"
							enterkeyhint="send"
							maxlength="24"
							placeholder="uma palavra"
							bind:value={clueWord}
							oninput={() => (error = '')}
							onfocus={startWriting}
							onblur={stopWriting}
						/>
						<div class="numbers" class:missing={numberMissing} role="radiogroup" aria-label="Quantas janelas">
							{#each [1, 2, 3, 4, 5, 6, 7, 8, 9] as n (n)}
								<button
									type="button"
									role="radio"
									aria-checked={clueNumber === n}
									class:on={clueNumber === n}
									onmousedown={keepFocus}
									onclick={() => {
										clueNumber = n;
										numberMissing = false;
										error = '';
									}}>{n}</button
								>
							{/each}
						</div>
						<button class="btn primary block" disabled={!clueOk || busy} onmousedown={keepFocus} aria-label="Soltar a fofoca"
							>Soltar<span class="rest">&nbsp;a fofoca</span></button
						>
					</form>
				{:else}
					{#if error}{@render problem()}{/if}
					{#if canOpen}
						{#if selected >= 0}
							<button class="btn primary block" disabled={busy || still} onclick={openSelected}>Abrir {match.windows[selected].word.toUpperCase()}</button>
						{:else}
							<p class="hint">
								<span class="talk"
									>Conversem e <span class="toque">toquem</span><span class="clique">cliquem</span> na janela que acham que é da turma.</span
								><span class="brief">Toquem numa janela da turma.</span>
							</p>
						{/if}
						{#if match.clue && match.clue.opened > 0}
							<button class="btn ghost block" disabled={busy || still} onclick={pass}>Passar a vez</button>
						{/if}
					{/if}
				{/if}
			</div>
		{:else if error}
			{@render problem()}
		{/if}

		<ol class="story" aria-live="polite">
			{#each recent as e, i (e.seq)}
				<li class:latest={i === 0} in:fly={{ y: -8, duration: ms(200) }}>{story(e)}</li>
			{/each}
		</ol>

		{#if match.clues.length}
			<section class="history" aria-label="Fofocas da partida">
				<strong class="small">Fofocas</strong>
				<ul>
					{#each match.clues as c, i (i)}
						<li style="--g:{group(c.team).color}">{c.word} <b>{c.number}</b>{#if c.opened}<span class="small">· {c.opened} {c.opened === 1 ? 'aberta' : 'abertas'}</span>{/if}</li>
					{/each}
				</ul>
			</section>
		{/if}

		{#if canSkip}
			<button class="link" transition:fade={{ duration: ms(200) }} onclick={() => (ask = 'skip')}>Pular a vez do {group(playing).short}</button>
		{/if}
		{#if isHost && match.phase !== 'over'}
			<button class="link" onclick={() => (ask = 'stop')}>Encerrar partida</button>
		{/if}
	</div>
</div>

{#if tinted}<div class="tint" aria-hidden="true"></div>{/if}

<!-- Asked in the middle of the screen: the links are at the very end of the page. -->
{#if (ask === 'stop' && isHost && match.phase !== 'over') || (ask === 'skip' && canSkip)}
	<div class="sheet" role="dialog" aria-modal="true" aria-labelledby="ff-ask-title" transition:fade={{ duration: ms(150) }}>
		<button class="sheet-close" tabindex="-1" aria-label="Fechar" onclick={() => (ask = null)}></button>
		<div class="sheet-card" in:fly={{ y: 60, duration: ms(260) }}>
			{#if ask === 'skip'}
				<h2 id="ff-ask-title">Pular a vez do {group(playing).short}?</h2>
				<p class="muted">Faz mais de um minuto que ninguém joga. A vez passa para o {group(1 - playing).short}.</p>
				<button class="btn danger block" onclick={skip}>Pular a vez</button>
				<button class="btn ghost block" onclick={() => (ask = null)} {@attach (b) => b.focus()}>Esperar mais</button>
			{:else}
				<h2 id="ff-ask-title">Encerrar a partida?</h2>
				<p class="muted">Todo mundo volta para o lobby e a partida não conta.</p>
				<button class="btn danger block" onclick={stop}>Encerrar</button>
				<button class="btn ghost block" onclick={() => (ask = null)} {@attach (b) => b.focus()}>Continuar jogando</button>
			{/if}
		</div>
	</div>
{/if}

<Announcements {announcer} {people}>
	{#snippet art()}<WindowArt kind="sindico" size={132} />{/snippet}
</Announcements>

<style>
	/* The game's colors, also for the dialog, which sits outside .ff. */
	.ff,
	.sheet {
		--night: #120d24;
		--wall: #2b2142;
		--brick: #3b2f55;
		--cream: #fff3d6;
		--muted-f: #b9acd6;
	}
	/* Safari shows it behind the status bar and its own bar. */
	:global(body:has(.ff)) {
		background: #120d24;
	}
	.ff {
		min-height: 100dvh;
		padding: calc(4px + var(--safe-top)) 14px calc(24px + var(--safe-bottom));
		background:
			radial-gradient(120% 50% at 50% 0%, #2a1f4a, var(--night) 70%),
			var(--night);
		color: var(--cream);
		display: flex;
		flex-direction: column;
		gap: 10px;
		font-family: var(--sans);
	}
	.bar {
		height: 48px;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.bar a {
		min-width: 44px;
		min-height: 44px;
		display: grid;
		place-items: center;
		color: inherit;
	}
	.bar-actions {
		display: flex;
		gap: 6px;
	}
	.pill {
		position: relative;
		min-width: 44px;
		min-height: 44px;
		display: grid;
		place-items: center;
		border-radius: 999px;
		border: 1px solid #4a3d6a;
		background: rgba(0, 0, 0, 0.25);
		color: var(--cream);
		cursor: pointer;
	}
	.badge {
		position: absolute;
		top: 2px;
		right: 2px;
		min-width: 18px;
		height: 18px;
		padding: 0 4px;
		border-radius: 999px;
		background: var(--c0);
		color: #fff;
		font-size: 11px;
		font-weight: 700;
		display: grid;
		place-items: center;
	}

	.groups {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 8px;
	}
	.group {
		padding: 8px 10px;
		border-radius: 14px;
		border: 2px solid transparent;
		background: rgba(255, 255, 255, 0.05);
		display: flex;
		flex-direction: column;
		gap: 6px;
		transition:
			border-color 0.2s,
			background 0.2s;
	}
	.group.active {
		border-color: var(--g);
		background: color-mix(in srgb, var(--g) 14%, transparent);
	}
	.g-top {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.g-top strong {
		font-family: var(--display);
		font-size: 24px;
		letter-spacing: 1px;
		color: var(--g);
		line-height: 1;
	}
	.you {
		font-size: 10px;
		font-weight: 700;
		text-transform: uppercase;
		letter-spacing: 0.5px;
		padding: 2px 6px;
		border-radius: 999px;
		background: var(--g);
		color: #1b1530;
	}
	.left {
		margin-left: auto;
		font-family: var(--display);
		font-size: 28px;
		line-height: 1;
	}
	/* One row however many people: each face takes up to 44 px and they overlap a little when
	   there are many. What can be tapped is taller than the row. */
	.faces {
		display: flex;
		margin: -7px 0 -7px -7px;
	}
	.face {
		position: relative;
		flex: 0 1 44px;
		min-width: 0;
		height: 44px;
		padding: 0;
		border: none;
		background: none;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	.ring {
		position: relative;
		flex-shrink: 0;
		display: flex;
		border: 2px solid transparent;
		border-radius: 50%;
	}
	.face.fonte {
		z-index: 1;
	}
	.face.fonte .ring {
		border-color: #ffd166;
	}
	.says {
		position: absolute;
		left: calc(50% + 5px);
		top: 1px;
		fill: #1b1530;
	}
	.says path {
		fill: #fff;
		stroke: #1b1530;
	}
	.g-sub {
		font-size: 11px;
		color: var(--muted-f);
	}

	.clue,
	.waiting {
		/* The same height, so the building doesn't move when one gives way to the other. */
		min-height: 54px;
	}
	.clue {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px 12px;
		border-radius: 14px;
		background: color-mix(in srgb, var(--g) 18%, #1b1530);
		border: 1px solid color-mix(in srgb, var(--g) 60%, transparent);
	}
	/* A long word shrinks to its room (fitLine in fit.ts). */
	.bubble {
		flex: 0 1 auto;
		white-space: nowrap;
		font-family: var(--display);
		font-size: calc(var(--fit, 1) * 30px);
		letter-spacing: 1px;
		line-height: 1;
		text-transform: uppercase;
		overflow: hidden;
		min-width: 0;
	}
	.num {
		flex-shrink: 0;
		width: 36px;
		height: 36px;
		border-radius: 50%;
		background: var(--g);
		color: #1b1530;
		font-family: var(--display);
		font-size: 24px;
		display: grid;
		place-items: center;
	}
	.clue-left {
		margin-left: auto;
		flex-shrink: 0;
		text-align: right;
		line-height: 1.25;
		color: var(--muted-f);
	}
	.waiting {
		margin: 0;
		padding: 8px 12px;
		border-radius: 14px;
		background: rgba(255, 255, 255, 0.05);
		display: grid;
		place-items: center;
		text-align: center;
		font-size: 14px;
		color: var(--muted-f);
	}
	.legend {
		margin: 0;
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 4px 6px;
		color: var(--muted-f);
	}
	.sw {
		display: inline-block;
		width: 12px;
		height: 12px;
		border-radius: 3px;
		background: var(--s);
		margin-left: 4px;
	}
	.sw.striped {
		background: repeating-linear-gradient(135deg, var(--s) 0 3px, #1d1733 3px 5px);
		box-shadow: 0 0 0 1px var(--s);
	}
	.sw.empty {
		background: none;
		border: 2px solid #5a4f78;
	}

	.facade {
		position: relative;
		display: grid;
		grid-template-columns: repeat(5, 1fr);
		gap: 6px;
		padding: 10px 8px;
		border-radius: 10px;
		background:
			repeating-linear-gradient(0deg, transparent 0 13px, rgba(0, 0, 0, 0.12) 13px 14px),
			var(--brick);
		box-shadow: inset 0 0 0 4px #4a3d6a;
	}
	.win {
		position: relative;
		aspect-ratio: 1.05;
		padding: 4px 2px;
		border-radius: 6px;
		border: 2px solid #4a3d6a;
		background: linear-gradient(180deg, #1d1733, #2a2246);
		color: var(--cream);
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: flex-end;
		overflow: hidden;
		cursor: default;
		font: inherit;
		/* Its word is sized against it (cqi below, and fit.ts). */
		container-type: inline-size;
		transition:
			transform 0.15s,
			border-color 0.15s,
			box-shadow 0.15s;
	}
	.win:disabled {
		opacity: 1;
	}
	.picking .win:not(.open) {
		cursor: pointer;
	}
	.picking .win:not(.open):active {
		transform: scale(0.96);
	}
	.win.keyed {
		border-color: var(--o);
		box-shadow: inset 0 -18px 18px -10px color-mix(in srgb, var(--o) 55%, transparent);
	}
	.win.keyed.nobody {
		border-color: #4a3d6a;
		border-style: dashed;
	}
	/* The one to stay away from: striped and with a mustache, not just another shade of red. */
	.win.keyed.sindico {
		background:
			repeating-linear-gradient(135deg, transparent 0 6px, color-mix(in srgb, var(--o) 38%, transparent) 6px 10px),
			linear-gradient(180deg, #1d1733, #2a2246);
	}
	.win.keyed.sindico .word {
		text-shadow:
			0 0 3px #1d1733,
			0 0 6px #1d1733;
	}
	.mark {
		position: absolute;
		top: 4px;
		left: 0;
		right: 0;
		display: flex;
		justify-content: center;
		font-family: var(--display);
		font-size: clamp(12px, 11cqi, 18px);
		letter-spacing: 1px;
		line-height: 1;
		color: var(--o);
	}
	.mark svg {
		width: clamp(28px, 30cqi, 48px);
		height: auto;
		fill: var(--o);
		stroke: #1d1733;
		stroke-width: 1.5;
		paint-order: stroke;
	}
	.win.sel {
		border-color: #ffd166;
		box-shadow:
			0 0 0 2px #ffd166,
			0 0 18px rgba(255, 209, 102, 0.55);
		transform: translateY(-2px);
	}
	.win.open {
		background: var(--o);
		border-color: var(--o);
	}
	.win.open.nobody {
		background: #3a3350;
		border-color: #3a3350;
	}
	.win.open .word {
		color: #1b1530;
		background: rgba(255, 243, 214, 0.85);
		border-radius: 4px;
		padding: 0 3px;
	}
	.win.open.nobody .word {
		color: var(--muted-f);
		background: none;
		text-decoration: line-through;
	}
	/* A window that just opened: two shutters swing away and the light comes on, then it
	   reacts to who is there. The gold ring stays a moment, so everyone sees which one it was. */
	.win.fresh {
		z-index: 2;
		box-shadow: 0 0 0 3px #ffd166;
	}
	.shutters i {
		position: absolute;
		top: 0;
		bottom: 0;
		left: 0;
		width: 50%;
		background: linear-gradient(180deg, #1d1733, #2a2246);
		border: 1px solid #4a3d6a;
		transform-origin: left;
		animation: swing 0.5s cubic-bezier(0.5, 0, 0.3, 1) both;
	}
	.shutters i + i {
		left: 50%;
		transform-origin: right;
	}
	.f-own {
		animation: found 0.5s 0.35s ease-out;
	}
	.f-nobody {
		animation: nope 0.45s 0.35s ease-in-out;
	}
	.f-rival {
		--ring: var(--o);
		animation:
			nope 0.45s 0.35s ease-in-out,
			ring 0.6s 0.35s ease-out;
	}
	.f-sindico {
		--ring: var(--o);
		animation:
			alarm 0.8s 0.3s ease-in-out,
			ring 0.5s 0.3s ease-out 2;
	}
	.f-last {
		--ring: #ffd166;
		animation:
			found 0.6s 0.35s ease-out,
			ring 0.7s 0.35s ease-out 2;
	}
	/* The síndico turns the lights red on the whole building. */
	.facade.alarm::after {
		content: '';
		position: absolute;
		inset: 0;
		border-radius: inherit;
		box-shadow: inset 0 0 60px 10px #ff4b3e;
		pointer-events: none;
		opacity: 0;
		animation: redlight 0.5s 0.3s ease-in-out 2;
	}
	@keyframes swing {
		to {
			transform: perspective(160px) rotateY(var(--turn, -92deg));
		}
	}
	.shutters i + i {
		--turn: 92deg;
	}
	@keyframes found {
		40% {
			transform: scale(1.16);
		}
		70% {
			transform: scale(0.98);
		}
	}
	@keyframes nope {
		20%,
		60% {
			transform: translateX(-4px);
		}
		40%,
		80% {
			transform: translateX(4px);
		}
	}
	@keyframes alarm {
		10%,
		50% {
			transform: scale(1.14) rotate(-5deg);
		}
		30%,
		70% {
			transform: scale(1.14) rotate(5deg);
		}
	}
	@keyframes ring {
		from {
			box-shadow: 0 0 0 0 var(--ring);
		}
		to {
			box-shadow: 0 0 0 26px transparent;
		}
	}
	@keyframes redlight {
		50% {
			opacity: 1;
		}
	}
	.who {
		position: absolute;
		top: 2px;
		left: 50%;
		transform: translateX(-50%);
		display: flex;
	}
	.word {
		position: relative;
		max-width: 100%;
		/* At most about a third of the window; fit.ts shrinks it (--fit) until it fits. */
		font-size: calc(var(--fit, 1) * min(34cqi, 30px));
		font-family: var(--display);
		letter-spacing: 0.5px;
		line-height: 1;
		text-transform: uppercase;
		text-align: center;
		white-space: nowrap;
	}
	/* A long word on two lines (fit.ts): the dash ends the first, the tail is the second. */
	.dash.soft {
		display: none;
	}
	.word:global(.two) .dash {
		display: inline;
	}
	.word:global(.two) .tail {
		display: block;
	}

	.dock {
		position: sticky;
		bottom: calc(8px + var(--safe-bottom));
		z-index: 5;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.dock:empty {
		display: none;
	}
	/* The Fonte needs to see the whole building while writing: the form scrolls with the page. */
	.dock.still {
		position: static;
	}
	/* Said for a finger on a phone, for a mouse on a computer. */
	.clique,
	.brief {
		display: none;
	}
	.hint {
		margin: 0;
		padding: 10px 12px;
		border-radius: 12px;
		background: rgba(18, 13, 36, 0.92);
		text-align: center;
		font-size: 14px;
	}
	.clue-form {
		display: flex;
		flex-direction: column;
		gap: 8px;
		padding: 12px;
		border-radius: 16px;
		background: rgba(18, 13, 36, 0.96);
		border: 1px solid color-mix(in srgb, var(--now) 60%, transparent);
		box-shadow: 0 -8px 24px rgba(0, 0, 0, 0.4);
	}
	.note {
		margin: 0;
		color: var(--muted-f);
	}
	.note.warn {
		color: #ffd166;
		font-weight: 600;
	}
	.clue-form .btn {
		gap: 0;
	}
	.clue-input {
		width: 100%;
		min-width: 0;
		height: 50px;
		padding: 0 14px;
		border-radius: 12px;
		border: 2px solid #4a3d6a;
		background: #1b1530;
		color: var(--cream);
		font-family: var(--display);
		font-size: 26px;
		letter-spacing: 1px;
		text-transform: uppercase;
	}
	.clue-input:focus {
		outline: none;
		border-color: var(--now);
	}
	.numbers {
		display: grid;
		grid-template-columns: repeat(9, 1fr);
		gap: 4px;
	}
	.numbers button {
		height: 44px;
		padding: 0;
		border-radius: 10px;
		border: 1px solid #4a3d6a;
		background: #1b1530;
		color: var(--cream);
		font-family: var(--display);
		font-size: 20px;
		cursor: pointer;
	}
	.numbers.missing button {
		border-color: #ffd166;
	}
	.numbers button.on {
		background: var(--now);
		border-color: var(--now);
		color: #1b1530;
	}

	.btn {
		height: 52px;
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
	.btn.block {
		width: 100%;
	}
	.btn.primary {
		background: var(--now);
		color: #1b1530;
	}
	.btn.ghost {
		background: rgba(18, 13, 36, 0.9);
		color: var(--cream);
		border: 1px solid #4a3d6a;
	}

	.over {
		display: flex;
		flex-direction: column;
		gap: 10px;
		padding: 16px;
		border-radius: 16px;
		background: color-mix(in srgb, var(--g) 16%, #1b1530);
		border: 2px solid var(--g);
	}
	.over h1 {
		margin: 0;
		font-family: var(--display);
		font-size: 34px;
		letter-spacing: 1px;
		color: var(--g);
	}
	.over p {
		margin: 0;
	}
	.over .btn.primary {
		background: var(--g);
	}

	.story {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 3px;
		font-size: 13px;
		color: var(--muted-f);
	}
	.story li.latest {
		color: var(--cream);
		font-weight: 600;
	}
	.history {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.history ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.history li {
		padding: 4px 10px;
		border-radius: 999px;
		border: 1px solid var(--g);
		font-size: 13px;
		text-transform: uppercase;
	}
	.history li b {
		color: var(--g);
	}
	.history li span {
		margin-left: 5px;
		text-transform: none;
		color: var(--muted-f);
	}

	.error {
		margin: 0;
		padding: 10px 12px;
		border-radius: 12px;
		background: #3a1214;
		border: 1px solid #e5383b;
		color: #fff;
		font-size: 14px;
	}
	.note.error {
		padding: 8px 10px;
		color: #fff;
		font-size: 13px;
		line-height: 1.3;
	}
	.muted {
		color: var(--muted-f);
	}
	.small {
		font-size: 12px;
	}
	.center {
		text-align: center;
	}
	.link {
		align-self: center;
		border: none;
		background: none;
		color: var(--muted-f);
		text-decoration: underline;
		font: inherit;
		font-size: 14px;
		cursor: pointer;
		min-height: 44px;
		padding: 8px 12px;
	}
	.btn.danger {
		background: #e5383b;
		color: #fff;
	}

	/* The end-the-match question: a sheet from the bottom on a phone, a dialog in the
	   middle on a computer. */
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 60;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		background: rgba(0, 0, 0, 0.65);
		font-family: var(--sans);
	}
	.sheet-close {
		position: absolute;
		inset: 0;
		border: none;
		background: none;
		cursor: default;
	}
	.sheet-card {
		position: relative;
		width: 100%;
		max-width: 560px;
		padding: 22px 20px calc(22px + var(--safe-bottom));
		border-radius: 20px 20px 0 0;
		border: 1px solid #4a3d6a;
		border-bottom: none;
		background: #1b1530;
		color: var(--cream);
		display: flex;
		flex-direction: column;
		gap: 12px;
		text-align: center;
	}
	.sheet-card h2 {
		margin: 0;
		font-family: var(--display);
		font-weight: 400;
		font-size: 30px;
		letter-spacing: 1px;
	}
	.sheet-card p {
		margin: 0;
	}
	/* On a phone everything is one column, the building in the middle. */
	.top,
	.side {
		display: contents;
	}

	/* The Fonte's turn: the form needs the room more than the second count of who is left. */
	.pen .g-sub {
		display: none;
	}

	/* A phone standing up. On a short one the windows get lower while the match runs, so the
	   building and what to do about it (the open button, the Fonte's form) are on the screen
	   together. --rest is the height of everything else. */
	@media (max-width: 899px) and (orientation: portrait) and (max-height: 780px) {
		.playing {
			--rest: 310px;
		}
		.pen {
			--rest: 410px;
		}
		.playing .facade {
			/* Never taller than its windows are at their usual shape. */
			height: clamp(190px, 100svh - var(--safe-top) - var(--safe-bottom) - var(--rest), (100vw - 68px) / 1.05 + 44px);
			grid-template-rows: repeat(5, minmax(0, 1fr));
		}
		.playing .win {
			aspect-ratio: auto;
			min-height: 0;
		}
	}
	@media (max-width: 899px) and (orientation: portrait) and (max-height: 620px) {
		.pen {
			--rest: 332px;
		}
		.playing .facade {
			gap: 4px;
			padding: 6px;
		}
		.playing .win {
			justify-content: center;
			padding: 0 2px;
		}
		/* No room above the word: colors, stripes and labels tell who is there. */
		.playing .who,
		.playing .mark {
			display: none;
		}
		.pen .clue-form {
			display: grid;
			grid-template-columns: minmax(0, 1fr) auto;
			gap: 6px;
			padding: 8px 10px;
		}
		.pen .note,
		.pen .numbers {
			grid-column: 1 / 3;
		}
		.pen .numbers {
			grid-row: 3;
		}
		.pen .clue-input,
		.pen .clue-form .btn {
			height: 44px;
		}
		.pen .clue-form .btn {
			padding: 0 20px;
		}
		.pen .rest {
			display: none;
		}
		/* Over: how it ended and "Jogar de novo" come before the building, on the screen. */
		.ff:not(.playing) :is(.facade, .story, .history) {
			order: 1;
		}
		.dock:not(.still) {
			flex-flow: row wrap;
		}
		.dock:not(.still) > * {
			flex: 1 1 0;
		}
		.dock .error {
			flex-basis: 100%;
		}
		.dock .btn {
			padding: 0 8px;
		}
		.hint .talk {
			display: none;
		}
		.hint .brief {
			display: inline;
		}
		.dock .hint {
			display: grid;
			place-content: center;
			min-height: 52px;
			padding: 6px 12px;
		}
	}

	/* The Fonte's keyboard is up: only the building and the form, in the room it leaves. */
	.ff.writing {
		position: fixed;
		top: var(--vtop);
		left: 0;
		right: 0;
		z-index: 20;
		display: flex;
		width: 100%;
		max-width: 640px;
		height: var(--space);
		min-height: 0;
		margin: 0 auto;
		padding: calc(7px + var(--safe-top)) 8px clamp(4px, (var(--space) - 300px) * 0.2, 28px);
		gap: 6px;
		background: var(--night);
		/* Behind the keyboard too, as it comes and goes. */
		box-shadow: 0 0 0 100vmax var(--night);
	}
	.tint {
		position: fixed;
		top: 0;
		left: 0;
		right: 0;
		z-index: 21;
		height: 6px;
		background: #120d24;
		pointer-events: none;
	}
	.writing .bar,
	.writing .top,
	.writing .story,
	.writing .history,
	.writing .link,
	.writing .who,
	.writing .mark {
		display: none;
	}
	.writing .side {
		display: contents;
	}
	.writing .facade {
		position: relative;
		top: 0;
		flex: 1 1 0;
		height: auto;
		min-height: 0;
		max-height: 380px;
		gap: 4px;
		padding: 5px;
		grid-template-rows: repeat(5, minmax(0, 1fr));
	}
	.writing .win {
		aspect-ratio: auto;
		min-height: 0;
		justify-content: center;
		padding: 0 2px;
	}
	.writing .clue-form {
		position: relative;
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		gap: 5px;
		padding: 6px;
	}
	.writing .clue-input {
		height: 44px;
	}
	.writing .numbers {
		grid-area: 2 / 1 / 3 / 3;
	}
	.writing .clue-form .btn {
		grid-area: 1 / 2;
		height: 44px;
		padding: 0 20px;
	}
	.writing .rest,
	.writing .note.idle {
		display: none;
	}
	/* What's wrong with the word goes over the last windows for a moment, instead of moving
	   everything. */
	.writing .note:not(.idle) {
		position: absolute;
		left: 6px;
		right: 6px;
		bottom: calc(100% + 4px);
		z-index: 3;
		padding: 7px 10px;
		border-radius: 10px;
		box-shadow: 0 4px 16px rgba(0, 0, 0, 0.6);
	}
	.writing .note.warn {
		background: #2b2142;
	}

	@media (hover: hover) and (pointer: fine) {
		.picking .win:not(.open):not(.sel):hover {
			border-color: color-mix(in srgb, #ffd166 70%, #4a3d6a);
		}
		.link:hover {
			color: var(--cream);
		}
		.toque {
			display: none;
		}
		.clique {
			display: inline;
		}
	}

	/* A computer, or a phone lying down: the building on the left, as big as the screen's
	   height allows, and everything else in a column beside it. Only that column grows past
	   the screen (a long history); the building stays in view. */
	@media (min-width: 900px), (orientation: landscape) and (max-height: 520px) {
		.ff {
			/* What the height leaves for the building: the page's padding, and on a computer
			   the bar above it and its gap. */
			--chrome: calc(24px + 48px + 12px + var(--safe-top) + var(--safe-bottom));
			/* The building's width for that height: five rows of windows 1.05 times wider
			   than tall, plus its gaps and padding (44px down, 40px across). */
			--board: calc((100dvh - var(--chrome) - 44px) * 1.05 + 40px);
			/* The column takes what the building leaves, between 300 and 380 px. */
			--column: clamp(300px, 100vw - var(--board) - 76px, 380px);
			display: grid;
			grid-template-columns: minmax(0, var(--board)) var(--column);
			grid-template-rows: auto auto 1fr;
			grid-template-areas:
				'bar bar'
				'board top'
				'board side';
			justify-content: center;
			align-items: start;
			gap: 12px 28px;
			padding: calc(4px + var(--safe-top)) 24px calc(20px + var(--safe-bottom));
		}
		.bar {
			grid-area: bar;
		}
		.top {
			grid-area: top;
		}
		.side {
			grid-area: side;
		}
		.top,
		.side {
			display: flex;
			flex-direction: column;
			gap: 10px;
			min-width: 0;
		}
		.facade {
			grid-area: board;
			position: sticky;
			top: calc(8px + var(--safe-top));
		}
		/* Bigger windows, bigger neighbors behind them. */
		.who :global(svg) {
			width: clamp(30px, 34cqi, 64px);
			height: auto;
		}
	}
	/* A phone lying down has no height to spare: the bar goes to the top of the column. */
	@media (orientation: landscape) and (max-height: 520px) {
		.ff {
			--chrome: calc(12px + var(--safe-top) + var(--safe-bottom));
			--column: clamp(260px, 100vw - var(--board) - 76px, 400px);
			grid-template-areas:
				'board bar'
				'board top'
				'board side';
			column-gap: 20px;
			padding: calc(4px + var(--safe-top)) max(14px, env(safe-area-inset-right)) calc(8px + var(--safe-bottom))
				max(14px, env(safe-area-inset-left));
		}
		.facade {
			top: calc(4px + var(--safe-top));
		}
		.g-sub {
			display: none;
		}
	}
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			max-width: 420px;
			padding: 26px 24px 24px;
			border-radius: 18px;
			border-bottom: 1px solid #4a3d6a;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.win,
		.group {
			transition: none;
		}
		.win.fresh,
		.facade.alarm::after {
			animation: none;
		}
		.shutters {
			display: none;
		}
	}
</style>
