<script lang="ts">
	// A Backdoor match. The look borrows from phone settings screens (big titles, actions
	// at the bottom) and code review tools (PRs, diffs, pipelines). Everything shown comes
	// from the server's view for this player; this file never decides a rule.
	import { onDestroy, type Snippet } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { fly } from 'svelte/transition';
	import Title from './Title.svelte';
	import { feel, haptic, ms, saveFeel, sound } from '$lib/feel.svelte';
	import { api, ApiError, type Room, type RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Badge from './Badge.svelte';
	import { Announcer, MIN_HOLD, type Announcement } from '$lib/announcer.svelte';
	import Announcements from '$lib/components/Announcements.svelte';
	import Commits from './Commits.svelte';
	import Rules from './Rules.svelte';
	import Votes from './Votes.svelte';
	import { dialog } from '$lib/dialog';
	import { roleInfo, type MatchView, type Proposal } from './types';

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

	// From 9 people the pick lists go to two columns, so the whole table fits on a phone.
	const bigTable = $derived(match.players.length > 8);
	/** A short phone (an iPhone SE in Safari): the screen keeps only what the moment needs. The
	 * styles below use the same height. */
	const low = new MediaQuery('(max-height: 700px)');
	const twoColumns = $derived(bigTable || low.current);
	/** Sprints still ahead (1-based) that need 2 backdoors to roll back. */
	const doubleLeft = $derived(
		match.backdoors_per_sprint.flatMap((need, i) => (need > 1 && i >= match.sprint ? [i + 1] : []))
	);
	const onlineCount = $derived(room.players.filter((p) => p.online).length);

	// What just happened at the table: sounds, haptics and the announcements between
	// phases ("Vez de Ana montar o squad"), so a new turn never just swaps the screen.
	const announcer = new Announcer(() => match.phase);
	/** One line about whose turn it is; the moment itself is on the screen behind. */
	const TURN_HOLD = 3500;
	const tones = { turn: '#d29922', good: '#3fb950', bad: '#f85149' };
	let prev: { phase: string; proposals: number } | null = null;
	$effect(() => {
		const cur = { phase: match.phase, proposals: match.proposals.length };
		if (!prev) {
			prev = cur; // first render: nothing happened yet
			return;
		}
		const queue: Announcement[] = [];
		const pr = match.proposals.at(-1);
		const sprintLabel = `Sprint ${Math.min(match.sprint + 1, 5)}`;
		if (cur.proposals > prev.proposals && pr) {
			sound('vote');
			const yes = Object.values(pr.votes).filter(Boolean).length;
			if (!pr.approved && match.phase !== 'over') {
				// No phase: how each person voted is the table's best clue, so it always shows, in
				// full, even when the next Scrum Master is quick.
				queue.push({
					art: `votes:${match.proposals.length - 1}`,
					kicker: `${yes} de ${match.players.length} approves`,
					title: 'PR recusado',
					text: `Reunião ${match.failed_meetings} de ${match.max_failed} sem decisão.`,
					tone: tones.bad
				});
			}
		}
		if (cur.phase !== prev.phase) {
			window.scrollTo(0, 0); // a new phase starts at its top, wherever the last one was scrolled to
			const mine =
				(cur.phase === 'proposal' && match.me.is_leader) ||
				(cur.phase === 'push' && match.me.in_squad) ||
				(cur.phase === 'reveal' && match.me.is_leader) ||
				(cur.phase === 'guess' && match.me.role === 'social_engineer');
			if (cur.phase === 'over') {
				sound(won ? 'win' : 'lose');
				haptic(won ? 'success' : 'warning');
			} else if (mine) {
				sound('turn');
				haptic('select');
			}
			const a = announcementFor(cur.phase, sprintLabel, mine);
			if (a) queue.push(a);
		}
		if (queue.length) announcer.push(...queue);
		prev = cur;
	});

	// "Hora do push" is over once the pushes are in: an announcement about a phase that ended makes
	// way for the next one, so the commits never open behind it. It still gets time to be read.
	let shown: Announcement | null = null;
	let shownAt = 0;
	$effect(() => {
		const cur = announcer.current;
		if (cur !== shown) {
			shown = cur;
			shownAt = Date.now();
		}
		// A commit opened: that is what everyone should be looking at.
		if (match.phase === 'reveal' && match.commits.length) return announcer.clear();
		if (!cur?.phase || cur.phase === match.phase) return;
		const t = setTimeout(announcer.next, Math.max(0, MIN_HOLD - (Date.now() - shownAt)));
		return () => clearTimeout(t);
	});
	/** Things that arrive with a phase wait for the announcement over them, or nobody sees it. */
	const covered = $derived(!!announcer.current);

	function announcementFor(phase: string, sprintLabel: string, mine: boolean): Announcement | null {
		const squad = match.selection;
		switch (phase) {
			case 'proposal':
				return {
					phase,
					kicker: sprintLabel,
					title: mine ? 'Sua vez' : `Vez de ${leaderName}`,
					text: mine ? `Monte um squad de ${match.squad_size} pessoas.` : `Montando um squad de ${match.squad_size} pessoas.`,
					faces: [match.leader],
					tone: tones.turn,
					hold: mine ? 4500 : TURN_HOLD
				};
			case 'review':
				return {
					phase,
					kicker: match.me.is_leader ? 'Seu PR' : `PR de ${leaderName}`,
					title: 'Hora do review',
					text: 'Todo mundo vota: approve ou request changes.',
					faces: squad,
					hold: TURN_HOLD
				};
			case 'push':
				return {
					phase,
					kicker: 'PR aprovado',
					title: mine ? 'Faça seu push' : 'Hora do push',
					text: mine ? 'Ninguém vai ver o seu commit.' : 'O squad está commitando em segredo.',
					faces: squad,
					tone: tones.good,
					hold: TURN_HOLD
				};
			case 'reveal':
				return {
					phase,
					kicker: 'Todos fizeram push',
					title: 'Conferindo os commits',
					text: mine ? 'Você abre um por um.' : `${leaderName} abre um por um.`,
					faces: [match.leader],
					hold: TURN_HOLD
				};
			case 'guess':
				return {
					phase,
					kicker: '3 deploys',
					title: 'Última chance',
					text: mine
						? 'Você é a Engenharia Social: ache o Analista e os hackers vencem.'
						: `${name(match.social_engineer ?? '')}, a Engenharia Social, vai tentar achar o Analista.`,
					faces: match.social_engineer ? [match.social_engineer] : [],
					tone: tones.bad,
					hold: 6000
				};
			case 'over':
				return {
					phase,
					kicker: 'Fim de jogo',
					title: won ? 'Você venceu' : 'Você perdeu',
					text: winners,
					tone: won ? tones.good : tones.bad,
					hold: 6000
				};
		}
		return null;
	}

	function toggleSound() {
		feel.sound = !feel.sound;
		saveFeel();
		if (feel.sound) sound('select');
	}

	const people = $derived(Object.fromEntries(room.players.map((p) => [p.id, p])) as Record<string, RoomPlayer>);
	const name = (id: string) => (id === me ? 'você' : (people[id]?.name ?? '?'));
	const leaderName = $derived(name(match.leader));
	const prOf = (id: string) => (id === me ? 'Seu PR' : `PR de ${name(id)}`);
	const won = $derived(match.winner === match.me.team);
	const winners = $derived(match.winner === 'devs' ? 'Os devs venceram.' : 'Os hackers venceram.');

	let error = $state('');
	let busy = $state(false);
	// One sheet at a time: Esc, Android's back, the backdrop and its own button close it.
	let sheet = $state<'badge' | 'stop' | 'rules' | 'votes' | 'people' | null>(null);
	const closeSheets = () => (sheet = null);

	async function act(action: Record<string, unknown>) {
		error = '';
		busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, action));
			if (action.type === 'push') sound('push');
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}

	async function stop() {
		sheet = null;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}

	// Squad picking: the Scrum Master's taps show at once and are sent right away, so everyone sees
	// them live. Taps made while one is on its way only send the latest squad when it is back.
	let draft = $state.raw<string[] | null>(null);
	let sending: Promise<void> | null = null;
	const selection = $derived(draft && match.phase === 'proposal' && match.me.is_leader ? draft : match.selection);

	function toggle(id: string) {
		if (!match.me.is_leader || busy) return;
		if (selection.includes(id)) draft = selection.filter((x) => x !== id);
		else if (selection.length < match.squad_size) draft = [...selection, id];
		else return;
		sound('select');
		sending ??= sendSquad().finally(() => (sending = null));
	}

	async function sendSquad() {
		error = '';
		while (draft) {
			const squad = draft;
			try {
				onroom(await api.post<Room>(`/rooms/${room.code}/action`, { type: 'select', squad }));
			} catch (err) {
				error = err instanceof ApiError ? err.message : 'Algo deu errado.';
				draft = null; // back to what the server has
				return;
			}
			if (draft === squad) draft = null;
		}
	}

	async function propose() {
		if (sending) {
			busy = true;
			await sending;
			busy = false;
			if (error) return;
		}
		act({ type: 'propose' });
	}

	let pushChoice = $state<'clean' | 'backdoor'>('clean');
	let guessTarget = $state('');
	// Every sprint starts from a clean push, so a backdoor is never chosen by accident.
	$effect(() => {
		void match.sprint;
		pushChoice = 'clean';
		pushRefused = false;
	});
	// The push screen is the same for everyone, so a glance at a phone tells nothing: a dev can tap
	// the backdoor too, and only hears "no" when confirming it.
	let pushRefused = $state(false);
	function choosePush(choice: 'clean' | 'backdoor') {
		pushChoice = choice;
		pushRefused = false;
	}
	function push() {
		if (pushChoice === 'backdoor' && !match.me.can_backdoor) {
			choosePush('clean');
			pushRefused = true;
			return;
		}
		act({ type: 'push', backdoor: pushChoice === 'backdoor' });
	}
	const mustPush = $derived(match.phase === 'push' && match.me.in_squad && !match.me.pushed);

	// The final guess: the hackers the Social Engineer already knows can't be the Analyst.
	const known = $derived(new Set(match.me.knows.map((k) => k.id)));

	// Discussion timer: advisory countdown while the squad is being built.
	let now = $state(Date.now());
	const tick = setInterval(() => (now = Date.now()), 500);
	onDestroy(() => clearInterval(tick));
	const remaining = $derived(
		match.options.timer_seconds > 0 && match.phase === 'proposal'
			? Math.max(0, match.options.timer_seconds - Math.floor((now - Date.parse(match.phase_started_at)) / 1000))
			: null
	);
	// It rings once, and only for who saw it running: not again for someone who just reloaded.
	let running = false;
	$effect(() => {
		if (remaining === 0 && running) {
			sound('vote');
			haptic('warning');
		}
		running = !!remaining;
	});
	const mmss = (s: number) => `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')}`;

	const lastProposal = $derived(match.proposals.at(-1));
	const lastResult = $derived(match.results.at(-1));
	// Show the latest review right after it happened (push phase, or a new squad after a refusal).
	const showReview = $derived(
		lastProposal &&
			((match.phase === 'push' && lastProposal.approved) ||
				(match.phase === 'proposal' && !lastProposal.approved && match.failed_meetings > 0))
	);
	// Show the latest sprint's result at the start of the next one.
	const showResult = $derived(lastResult && match.phase === 'proposal' && match.failed_meetings === 0 && match.results.length === match.sprint);
	// The host's "Mostrar squads anteriores": a list under the sprints while people weigh who to
	// trust. During the push and the reveal, and on a short phone, it is only in the votes sheet,
	// so what's happening keeps the screen.
	const historyList = $derived(
		match.options.squad_history && match.results.length > 0 && ['proposal', 'review', 'guess'].includes(match.phase) && !low.current
	);
	const backdoorsText = (n: number) => (n === 0 ? 'nenhuma backdoor' : n === 1 ? '1 backdoor' : `${n} backdoors`);

	const readyCount = $derived(match.players.filter((p) => p.ready).length);
	const votedCount = $derived(match.players.filter((p) => p.voted).length);
	const pushedCount = $derived(match.players.filter((p) => p.pushed).length);
	const deploys = $derived(match.results.filter((r) => !r.rollback).length);
	const rollbacks = $derived(match.results.filter((r) => r.rollback).length);

	const reasonText: Record<string, string> = {
		rollbacks: '3 sprints com rollback. Os hackers derrubaram a release.',
		meetings: '5 reuniões seguidas sem decisão. O projeto foi cancelado.',
		guess: 'A Engenharia Social achou o Analista de Segurança.',
		guess_missed: 'A Engenharia Social errou o palpite. A release está no ar.'
	};
</script>

<!-- Who was in each sprint and how it ended (the host's option). -->
{#snippet squads()}
	<ul class="squads" aria-label="Quem estava em cada sprint">
		{#each match.results as r, i (i)}
			<li class:bad={r.rollback}>
				<span class="sq-n">S{i + 1}</span>
				<span class="sq-who">
					<span class="sq-faces">
						{#each r.squad as id (id)}<Avatar user={people[id]} size={22} />{/each}
					</span>
					<span class="tiny muted">{r.squad.map(name).join(', ')}</span>
				</span>
				<span class="sq-res">{r.backdoors} {r.backdoors === 1 ? 'backdoor' : 'backdoors'}</span>
			</li>
		{/each}
	</ul>
{/snippet}

<!-- The latest review. A short phone gets one line; the votes are a tap away. -->
{#snippet review()}
	{#if lastProposal}
		{@const yes = Object.values(lastProposal.votes).filter(Boolean).length}
		<section class="card event" class:bad={!lastProposal.approved} class:covered>
			<div class="event-head">
				<span><strong>{prOf(lastProposal.leader)}: {lastProposal.approved ? 'aprovado' : 'recusado'}</strong>
					{#if low.current}<span class="muted small">{yes} de {match.players.length}</span>{/if}</span>
				{#if twoColumns}<button class="see" onclick={() => (sheet = 'votes')}>Ver votos</button>{/if}
			</div>
			{#if !low.current}<Votes votes={lastProposal.votes} {people} {name} names={!bigTable} />{/if}
		</section>
	{/if}
{/snippet}

<!-- One PR, with its votes and, once its sprint is closed, how that ended. -->
{#snippet prItem(pr: Proposal)}
	{@const r = pr.approved ? match.results[pr.sprint] : undefined}
	<div class="h-item">
		<strong>Sprint {pr.sprint + 1} · {prOf(pr.leader)} · {pr.approved ? 'aprovado' : 'recusado'}</strong>
		{#if r}<span class="small h-res" class:bad={r.rollback}>{r.rollback ? 'Rollback' : 'Deploy'} · {backdoorsText(r.backdoors)}</span>{/if}
		<span class="muted small">Squad: {pr.squad.map(name).join(', ')}</span>
		{#each [true, false] as yes (yes)}
			<span class="muted small"
				>{yes ? 'Approve' : 'Request changes'}: {Object.keys(pr.votes).filter((id) => pr.votes[id] === yes).map(name).join(', ') || 'ninguém'}</span
			>
		{/each}
	</div>
{/snippet}

<!-- What went wrong, right above the main button. -->
{#snippet problem()}
	{#if error}<p class="error" role="alert">{error}</p>{/if}
{/snippet}

<!-- Who already pushed this sprint. -->
{#snippet pipeline()}
	<section class="card pipeline mono small">
		{#each match.selection as id (id)}
			{@const pushed = match.players.find((p) => p.id === id)?.pushed}
			<div class="step">
				<span class="dot" class:done={pushed}>{#if pushed}<Icon name="check" size={12} />{/if}</span>
				<span class="step-name">{name(id)}</span>
				<span class="muted right">{pushed ? 'push feito' : 'aguardando'}</span>
			</div>
		{/each}
	</section>
{/snippet}

<div class="bd">
	<header class="bar">
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		<Title size={26} />
		<span class="bar-actions">
		<button class="pill icon" onclick={toggleSound} aria-label={feel.sound ? 'Desligar sons' : 'Ligar sons'} aria-pressed={feel.sound}>
			<Icon name={feel.sound ? 'sound' : 'mute'} size={18} />
		</button>
		<button class="pill icon chat" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
			<Icon name="chat" size={18} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
		</button>
		<button class="pill" onclick={() => (sheet = 'badge')} aria-label="Ver meu crachá">
			<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" aria-hidden="true"
				><rect x="5" y="3" width="14" height="18" rx="3" /><circle cx="12" cy="10" r="3" /><path d="M8 17h8" /></svg
			>
			Crachá
		</button>
		</span>
	</header>

	<div class="tools">
		<button class="pill" onclick={() => (sheet = 'people')} aria-label="Quem está na partida: {onlineCount} de {room.players.length} online">
			<span class="faces" aria-hidden="true">
				{#each room.players.slice(0, 3) as p (p.id)}<Avatar user={p} size={22} />{/each}
			</span>
			<span class:warn={onlineCount < room.players.length}>{onlineCount}/{room.players.length}{' '}<span class="word">online</span></span>
		</button>
		<span class="tools-right">
			{#if match.proposals.length && match.phase !== 'over'}
				<button class="pill" onclick={() => (sheet = 'votes')}>Votos</button>
			{/if}
			<button class="pill" onclick={() => (sheet = 'rules')}><Icon name="book" size={16} />Regras</button>
		</span>
	</div>

	{#if match.phase !== 'badges'}
	<section class="card sprints" aria-label="Sprints">
		<div class="row muted small">
			<span class="score">Sprint {Math.min(match.sprint + 1, 5)} de 5 · {deploys} {deploys === 1 ? 'deploy' : 'deploys'} · {rollbacks} {rollbacks === 1 ? 'rollback' : 'rollbacks'}</span>
			<span>Reuniões <strong class:warn={match.failed_meetings >= 3}>{match.failed_meetings}</strong>/{match.max_failed}</span>
		</div>
		<ol class="track">
			{#each match.squad_sizes as size, i (i)}
				{@const r = match.results[i]}
				<li
					class:ok={r && !r.rollback}
					class:fresh={showResult && i === match.results.length - 1 && !covered}
					class:bad={r?.rollback}
					class:now={!r && i === match.sprint && match.phase !== 'over'}
					aria-label="Sprint {i + 1}: {r ? (r.rollback ? 'rollback' : 'deploy') : `${size} pessoas`}{match.backdoors_per_sprint[i] > 1
						? ', precisa de 2 backdoors'
						: ''}"
				>
					{#if r && !r.rollback}<Icon name="check" size={18} />
					{:else if r}<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" aria-hidden="true"><path d="M4 12a8 8 0 1 0 2.3-5.7M4 4v5h5" /></svg>
					{:else}{size}{#if match.backdoors_per_sprint[i] > 1}<sup>★</sup>{/if}{/if}
				</li>
			{/each}
		</ol>
		{#if doubleLeft.length && match.phase !== 'over' && match.phase !== 'guess' && (!low.current || (match.backdoors_needed > 1 && (match.phase === 'proposal' || match.phase === 'review')))}
			<p class="muted tiny">★ {doubleLeft.length === 1 ? `Na sprint ${doubleLeft[0]}` : `Nas sprints ${doubleLeft.join(' e ')}`}, só dá rollback com 2 backdoors.</p>
		{/if}
		{#if historyList}
			{@render squads()}
		{/if}
	</section>

	{/if}

	{#if showResult && lastResult && !historyList}
		<section class="card event" class:bad={lastResult.rollback} class:covered>
			<strong>Sprint {match.results.length}: {lastResult.rollback ? 'Rollback' : 'Deploy em produção'}</strong>
			<span class="muted small"
				>{lastResult.backdoors === 0
					? 'Nenhuma backdoor no código.'
					: lastResult.backdoors === 1
						? '1 backdoor encontrada no código.'
						: `${lastResult.backdoors} backdoors encontradas no código.`}
				{#if !low.current}Squad: {lastResult.squad.map(name).join(', ')}{/if}</span
			>
		</section>
	{/if}

	{#if showReview && !mustPush}{@render review()}{/if}

	<main class="phase">
		{#key match.phase}
		<div class="phase-body" in:fly={{ y: 18, duration: ms(280) }}>
		{#if match.phase === 'badges'}
			<h1 class="roomy">Seu crachá</h1>
			<p class="muted roomy">Veja quem você é antes de a primeira sprint começar.</p>
			<Badge {match} {people} />
			<div class="bottom">
				{@render problem()}
				<p class="muted small center roomy">{readyCount} de {match.players.length} prontos</p>
				<button class="btn bd-primary btn-block" disabled={match.me.ready || busy} onclick={() => act({ type: 'ready' })}>
					{match.me.ready ? `Esperando os outros… ${low.current ? `${readyCount}/${match.players.length}` : ''}` : 'Entendi, bora codar'}
				</button>
			</div>
		{:else if match.phase === 'proposal'}
			<div class="head">
				<h1>{match.me.is_leader ? 'Monte o squad' : 'Montando o squad'}</h1>
				{#if remaining !== null}
					<span class="timer" class:done={remaining === 0} role="timer" aria-live="off">{remaining === 0 ? 'Tempo!' : mmss(remaining)}</span>
				{/if}
			</div>
			<p class="muted">
				{#if match.me.is_leader}
					Você é o Scrum Master. Escolha {match.squad_size} pessoas e abra o PR.
				{:else}
					<strong class="hl">{leaderName}</strong> é o Scrum Master e está escolhendo {match.squad_size} pessoas.
				{/if}
			</p>
			<ul class="pick" class:grid={twoColumns} aria-label="Jogadores">
				{#each match.players as p (p.id)}
					{@const on = selection.includes(p.id)}
					<li>
						<button
							type="button"
							class="person"
							class:on
							aria-pressed={on}
							disabled={!match.me.is_leader || busy}
							onclick={() => toggle(p.id)}
						>
							<Avatar user={people[p.id]} size={twoColumns ? 28 : 36} online={people[p.id]?.online} />
							<span class="pname"><span class="cut">{name(p.id)}</span>{#if p.is_leader}<span class="tag">Scrum Master</span>{/if}</span>
							<span class="check" aria-hidden="true">{#if on}<Icon name="check" size={18} />{/if}</span>
						</button>
					</li>
				{/each}
			</ul>
			{#if match.me.is_leader}
				<div class="bottom">
					{@render problem()}
					<p class="muted small center">{selection.length} de {match.squad_size} escolhidos</p>
					<button
						class="btn bd-primary btn-block"
						disabled={selection.length !== match.squad_size || busy}
						onclick={propose}>Abrir PR</button
					>
				</div>
			{:else}
				{@render problem()}
			{/if}
		{:else if match.phase === 'review'}
			<h1>Review do squad</h1>
			<section class="card pr">
				<div class="pr-head">
					<span class="open">Open</span>
					<strong>Squad da sprint {match.sprint + 1}</strong>
				</div>
				<span class="muted small">{match.me.is_leader ? 'Você' : leaderName} quer escalar {match.squad_size} pessoas</span>
				<div class="diff">
					{#each match.selection as id (id)}
						<div><span class="plus">+</span><Avatar user={people[id]} size={24} /><span class="cut">{name(id)}</span></div>
					{/each}
				</div>
				<div class="muted small">Reviews {votedCount}/{match.players.length} · aparecem todos juntos no final</div>
			</section>
			<div class="bottom">
				{@render problem()}
				{#if match.me.vote === null}
					<div class="two">
						<button class="btn bd-ghost red" disabled={busy} onclick={() => act({ type: 'vote', approve: false })}>
							<span class="vote-btn">Request changes<small>recusar</small></span>
						</button>
						<button class="btn bd-green" disabled={busy} onclick={() => act({ type: 'vote', approve: true })}>
							<Icon name="check" size={18} /><span class="vote-btn">Approve<small>aprovar</small></span>
						</button>
					</div>
				{:else}
					<p class="muted center">Você votou <strong class="hl">{match.me.vote ? 'Approve' : 'Request changes'}</strong>. Esperando os outros…</p>
				{/if}
			</div>
		{:else if match.phase === 'push'}
			<h1>Hora do push</h1>
			<p class="muted">Ninguém vê o seu commit. Só quantas backdoors entraram.</p>
			{#if !mustPush}{@render pipeline()}{/if}
			{#if mustPush}
				<div class="choices" role="radiogroup" aria-label="Seu commit">
					<button type="button" role="radio" aria-checked={pushChoice === 'clean'} class="choice" onclick={() => choosePush('clean')}>
						<span class="mono big">git push</span><span class="small">Commit limpo. A sprint segue.</span>
					</button>
					<button type="button" role="radio" aria-checked={pushChoice === 'backdoor'} class="choice" onclick={() => choosePush('backdoor')}>
						<span class="mono big">git push --backdoor</span>
						<span class="small">{match.backdoors_needed > 1 ? `Só derruba se houver ${match.backdoors_needed} backdoors.` : 'Derruba a sprint.'}</span>
					</button>
				</div>
				{@render pipeline()}
				{@render review()}
				<div class="bottom">
					{@render problem()}
					{#if pushRefused}<p class="muted small center" role="alert">Seu crachá só permite push limpo.</p>{/if}
					<button class="btn bd-primary btn-block" disabled={busy} onclick={push}>Fazer push</button>
				</div>
			{:else}
				{@render problem()}
				<p class="muted center bottom">
					{match.me.in_squad ? 'Push feito.' : 'Você não está no squad.'} Esperando {match.selection.length - pushedCount}
					{match.selection.length - pushedCount === 1 ? 'push' : 'pushes'}…
				</p>
			{/if}
		{:else if match.phase === 'reveal'}
			<Commits {match} {leaderName} {busy} {problem} onopen={() => act({ type: 'open' })} oncontinue={() => act({ type: 'continue' })} />
		{:else if match.phase === 'guess'}
			<h1>Última chance</h1>
			<p class="muted">
				Os devs entregaram 3 sprints.
				{#if match.me.role === 'social_engineer'}
					Agora você aponta quem acha que é o Analista de Segurança.
				{:else}
					Agora <strong class="hl">{name(match.social_engineer ?? '')}</strong>, a Engenharia Social, aponta quem acha que é o
					Analista de Segurança.
				{/if}
				Se acertar, os hackers vencem.
			</p>
			{#if match.me.role === 'social_engineer'}
				<ul class="pick" class:grid={twoColumns} aria-label="Quem é o Analista?">
					{#each match.players.filter((p) => p.id !== me) as p (p.id)}
						{@const mate = known.has(p.id)}
						<li>
							<button type="button" class="person" class:on={guessTarget === p.id} class:mate disabled={mate} aria-pressed={guessTarget === p.id} onclick={() => (guessTarget = p.id)}>
								<Avatar user={people[p.id]} size={twoColumns ? 28 : 36} />
								<span class="pname"><span class="cut">{name(p.id)}</span>{#if mate}<span class="tag">hacker</span>{/if}</span>
								<span class="check" aria-hidden="true">{#if guessTarget === p.id}<Icon name="check" size={18} />{/if}</span>
							</button>
						</li>
					{/each}
				</ul>
				<div class="bottom">
					{@render problem()}
					<button class="btn bd-red btn-block" disabled={!guessTarget || busy} onclick={() => act({ type: 'guess', target: guessTarget })}>
						<span class="cut">{guessTarget ? `Acusar ${name(guessTarget)}` : 'Escolha uma pessoa'}</span>
					</button>
				</div>
			{:else}
				{@render problem()}
				<p class="muted center bottom">{match.me.team === 'hackers' ? 'Ajudem a Engenharia Social a escolher.' : 'Esperando o palpite…'}</p>
			{/if}
		{:else if match.phase === 'over'}
			<span class="sev" class:won>POST-MORTEM · {match.winner === 'devs' ? 'RELEASE 1.0 NO AR' : 'INCIDENTE SEV-1'}</span>
			<h1>{won ? 'Você venceu' : 'Você perdeu'}</h1>
			<p class="muted">
				<strong class="hl">{winners}</strong>
				{reasonText[match.reason ?? ''] ?? ''}
				{#if match.guess}Palpite: {name(match.guess)}.{/if}
			</p>
			<ul class="reveal">
				{#each match.players as p, i (p.id)}
					{@const role = match.roles?.[p.id] ?? 'dev'}
					<li class:covered style="animation-delay: {ms(150 + i * 90)}ms">
						<button class="reveal-row" onclick={() => onplayer?.(p.id)} aria-label="Ver {name(p.id)}">
							<Avatar user={people[p.id]} size={32} />
							<span class="pname">{name(p.id)}</span>
							<span class="role-tag" class:hk={roleInfo[role].team === 'hackers'}>{roleInfo[role].name}</span>
						</button>
					</li>
				{/each}
			</ul>
			<details class="history">
				<summary>Histórico das sprints<span class="chevron" aria-hidden="true"><Icon name="next" size={18} /></span></summary>
				{#each match.proposals as pr, i (i)}{@render prItem(pr)}{/each}
			</details>
			<div class="bottom end" class:host={isHost}>
				{@render problem()}
				{#if isHost}
					<button class="btn bd-primary btn-block" onclick={stop}>Jogar de novo</button>
				{:else}
					<p class="muted center">Esperando o host começar outra partida.</p>
				{/if}
				<button class="btn bd-ghost btn-block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
			</div>
		{/if}

		</div>
		{/key}

		{#if isHost && match.phase !== 'over'}
			<button class="link" onclick={() => (sheet = 'stop')}>Encerrar partida</button>
		{/if}
	</main>
</div>

<Announcements {announcer} {people}>
	{#snippet art(a)}
		{@const pr = match.proposals[Number(a.art?.split(':')[1])]}
		{#if pr}<span class="art-votes"><Votes votes={pr.votes} {people} {name} names={!bigTable} center /></span>{/if}
	{/snippet}
</Announcements>

<!-- Esc closes a sheet even when focus left it, and so does Android's back (lib/app-shell.ts). -->
<svelte:window onkeydown={(e) => e.key === 'Escape' && closeSheets()} />

{#snippet panel(title: string, body: Snippet)}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && closeSheets()}>
		<div class="sheet-card tall bd" role="dialog" aria-modal="true" aria-labelledby="panel-title" use:dialog={closeSheets}>
			<h2 id="panel-title">{title}</h2>
			<div class="sheet-body">{@render body()}</div>
			<button class="btn bd-primary btn-block" onclick={closeSheets}>Fechar</button>
		</div>
	</div>
{/snippet}

{#snippet rulesBody()}<Rules {match} />{/snippet}

{#snippet peopleBody()}
	<ul class="pick">
		{#each room.players as p (p.id)}
			<li>
				<button
					class="person"
					onclick={() => {
						closeSheets();
						onplayer?.(p.id);
					}}
				>
					<Avatar user={p} size={32} online={p.online} />
					<span class="pname"><span class="cut">{name(p.id)}</span>{#if p.id === match.leader && match.phase !== 'over'}<span class="tag">Scrum Master</span>{/if}</span>
					{#if !p.online}<span class="muted small">fora do app</span>{/if}
				</button>
			</li>
		{/each}
	</ul>
{/snippet}

<!-- Everyone's votes in the latest PR, at any moment; every PR when the host chose to show the past. -->
{#snippet votesBody()}
	{#if lastProposal}
		<p class="small">
			<strong>Sprint {lastProposal.sprint + 1} · {prOf(lastProposal.leader)}: {lastProposal.approved ? 'aprovado' : 'recusado'}</strong><br />
			<span class="muted">Squad: {lastProposal.squad.map(name).join(', ')}</span>
		</p>
		<Votes votes={lastProposal.votes} {people} {name} />
	{/if}
	{#if match.options.squad_history}
		{#if match.results.length}
			<h3>Sprints</h3>
			{@render squads()}
		{/if}
		{#if match.proposals.length > 1}
			<h3>PRs anteriores</h3>
			<div>{#each match.proposals.slice(0, -1).reverse() as pr, i (i)}{@render prItem(pr)}{/each}</div>
		{/if}
	{/if}
{/snippet}

{#if sheet === 'rules'}
	{@render panel('Como jogar', rulesBody)}
{:else if sheet === 'votes'}
	{@render panel('Votos do último PR', votesBody)}
{:else if sheet === 'people'}
	{@render panel('Quem está na partida', peopleBody)}
{/if}

{#if sheet === 'badge'}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && closeSheets()}>
		<div class="sheet-card bd" role="dialog" aria-modal="true" aria-label="Seu crachá" use:dialog={closeSheets}>
			<Badge {match} {people} />
			<button class="btn bd-primary btn-block" onclick={closeSheets}>Fechar</button>
		</div>
	</div>
{/if}

{#if sheet === 'stop'}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && closeSheets()}>
		<div class="sheet-card bd" role="dialog" aria-modal="true" aria-labelledby="stop-title" use:dialog={closeSheets}>
			<h2 id="stop-title">Encerrar a partida?</h2>
			<p class="muted">Todo mundo volta para o lobby e a partida não conta.</p>
			<button class="btn bd-red btn-block" onclick={stop}>Encerrar</button>
			<button class="btn bd-ghost btn-block" onclick={closeSheets}>Continuar jogando</button>
		</div>
	</div>
{/if}

<style>
	.bd {
		--bd-bg: #0d1117;
		--bd-surface: #161b22;
		--bd-line: #30363d;
		--bd-text: #e6edf3;
		--bd-muted: #9198a1;
		--bd-green: #3fb950;
		--bd-green-btn: #238636;
		--bd-red: #f85149;
		--bd-amber: #d29922;
		--bd-blue: #4493f8;
		background: var(--bd-bg);
		color: var(--bd-text);
		min-height: 100dvh;
		max-width: 560px;
		margin: 0 auto;
		padding: calc(10px + var(--safe-top)) 16px calc(24px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	:global(body:has(.bd)) {
		background: #0d1117;
	}
	.bar {
		height: 48px;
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
	}
	.tools {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
		margin-top: -4px;
	}
	.tools-right {
		display: flex;
		gap: 8px;
	}
	.tools .pill {
		padding: 0 10px;
		color: var(--bd-muted);
		white-space: nowrap;
	}
	@media (max-width: 370px) {
		.word {
			display: none;
		}
	}
	.faces {
		display: flex;
		gap: 3px;
	}
	.reveal-row {
		width: 100%;
		display: flex;
		align-items: center;
		gap: 12px;
		border: none;
		background: none;
		padding: 8px 12px; /* here and not on the row, so all of it answers a tap */
		border-radius: 14px;
		text-align: left;
		cursor: pointer;
	}
	.phase-body {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.pill.icon {
		width: 44px;
		justify-content: center;
		padding: 0;
	}
	.track li.fresh {
		animation: gn-pop 0.45s ease-out;
	}
	.track li.now {
		animation: bd-now 2s ease-in-out infinite;
	}
	@keyframes bd-now {
		0%,
		100% {
			box-shadow: 0 0 0 0 rgba(210, 153, 34, 0.45);
		}
		50% {
			box-shadow: 0 0 0 6px rgba(210, 153, 34, 0);
		}
	}
	/* Behind an announcement these keep their place, hidden; their entrance plays once it leaves. */
	.event {
		animation: bd-drop 0.3s ease-out;
	}
	.event.bad {
		animation:
			bd-drop 0.3s ease-out,
			gn-shake 0.5s ease-in-out 0.3s;
	}
	.event.covered,
	.reveal li.covered {
		visibility: hidden;
		animation: none;
	}
	@keyframes bd-drop {
		from {
			opacity: 0;
			transform: translateY(-12px);
		}
	}
	@keyframes bd-slide {
		from {
			opacity: 0;
			transform: translateX(-16px);
		}
	}
	.sev {
		animation: gn-pop 0.5s ease-out;
	}
	.person {
		transition:
			border-color 0.15s ease,
			background-color 0.15s ease,
			transform 0.12s ease;
	}
	.pill {
		display: inline-flex;
		align-items: center;
		gap: 6px;
		height: 44px;
		padding: 0 12px;
		border-radius: 999px;
		border: 1px solid var(--bd-line);
		background: var(--bd-surface);
		font-size: 13px;
		font-weight: 600;
		cursor: pointer;
	}
	.bar-actions {
		display: flex;
		gap: 8px;
	}
	.pill.chat {
		position: relative;
		justify-content: center;
		padding: 0;
	}
	.badge {
		position: absolute;
		top: -6px;
		right: -6px;
		min-width: 18px;
		height: 18px;
		padding: 0 5px;
		border-radius: 9px;
		background: var(--bd-red);
		color: #fff;
		font-size: 11px;
		font-weight: 700;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.card {
		background: var(--bd-surface);
		border: 1px solid var(--bd-line);
		border-radius: 20px;
		padding: 12px 14px;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.row {
		display: flex;
		justify-content: space-between;
		gap: 8px;
	}
	.warn {
		color: var(--bd-amber);
	}
	.track {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		grid-template-columns: repeat(5, minmax(0, 1fr));
		gap: 8px;
	}
	.squads {
		list-style: none;
		margin: 4px 0 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.squads li {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 6px 10px;
		border-radius: 10px;
		background: rgba(63, 185, 80, 0.1);
		border-left: 3px solid #3fb950;
	}
	.squads li.bad {
		background: rgba(248, 81, 73, 0.1);
		border-left-color: #f85149;
	}
	.sq-n {
		font-weight: 700;
		font-size: 13px;
		flex: none;
	}
	.sq-who {
		display: flex;
		flex-direction: column;
		gap: 3px;
		min-width: 0;
		flex: 1;
	}
	.sq-faces {
		display: flex;
		flex-wrap: wrap;
		gap: 3px;
	}
	.sq-res {
		font-size: 12px;
		color: var(--bd-muted);
		flex: none;
		white-space: nowrap;
	}
	.track li {
		height: 40px;
		border-radius: 12px;
		border: 2px dashed var(--bd-line);
		display: flex;
		align-items: center;
		justify-content: center;
		font-weight: 700;
		color: var(--bd-muted);
	}
	.track li.now {
		border: 2px solid var(--bd-amber);
		color: var(--bd-amber);
	}
	.track li.ok {
		border: none;
		background: var(--bd-green-btn);
		color: #fff;
	}
	.track li.bad {
		border: none;
		background: #da3633;
		color: #fff;
	}
	.event {
		border-left: 3px solid var(--bd-green);
	}
	.event.bad {
		border-left-color: var(--bd-red);
	}
	.event-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
	}
	.see {
		flex: none;
		min-height: 44px;
		margin: -10px -8px -10px 0;
		padding: 0 8px;
		border: none;
		background: none;
		color: var(--bd-blue);
		font-size: 14px;
		font-weight: 600;
		cursor: pointer;
	}
	.art-votes {
		max-width: 330px;
	}
	.phase {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding-top: 6px;
	}
	h1 {
		margin: 8px 0 0;
		font-size: 32px;
		font-weight: 300;
		letter-spacing: -0.6px;
	}
	.head {
		display: flex;
		align-items: flex-end;
		justify-content: space-between;
		gap: 8px;
	}
	.timer {
		font-family: var(--mono);
		font-size: 20px;
		font-weight: 700;
		padding: 4px 12px;
		border-radius: 999px;
		background: #2b2111;
		color: var(--bd-amber);
	}
	.timer.done {
		background: #da3633;
		color: #fff;
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	.muted {
		color: var(--bd-muted);
	}
	.hl {
		color: var(--bd-text);
	}
	.small {
		font-size: 13px;
	}
	.tiny {
		font-size: 12px;
	}
	.center {
		text-align: center;
	}
	.mono {
		font-family: var(--mono);
	}
	.pick,
	.reveal {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.person {
		width: 100%;
		min-height: 56px;
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 8px 12px;
		border-radius: 16px;
		border: 1px solid var(--bd-line);
		background: var(--bd-surface);
		text-align: left;
		cursor: pointer;
	}
	.pick.grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	.pick.grid .person {
		min-height: 48px;
		gap: 8px;
		padding: 6px 8px;
		border-radius: 12px;
	}
	.pick.grid .pname {
		flex-direction: column;
		align-items: flex-start;
		gap: 0;
		font-size: 14px;
	}
	.pick.grid .cut,
	.pick.grid .tag {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		max-width: 100%;
	}
	.pick.grid .tag {
		font-size: 10px;
	}
	.pick.grid .check {
		width: 20px;
		height: 20px;
		flex: none;
	}
	.person:disabled {
		cursor: default;
		opacity: 1;
	}
	.person.mate {
		opacity: 0.5;
	}
	.mate .tag {
		color: var(--bd-red);
	}
	.person.on {
		border-color: var(--bd-green);
		background: rgba(46, 160, 67, 0.15);
	}
	.pname {
		flex: 1;
		display: flex;
		align-items: center;
		gap: 8px;
		font-weight: 600;
		min-width: 0;
	}
	.tag {
		font-size: 11px;
		font-weight: 700;
		color: var(--bd-blue);
	}
	.check {
		width: 24px;
		height: 24px;
		border-radius: 50%;
		border: 2px solid var(--bd-line);
		display: flex;
		align-items: center;
		justify-content: center;
		color: #fff;
	}
	.on .check {
		border-color: var(--bd-green);
		background: var(--bd-green-btn);
	}
	/* The main button never leaves the screen: the page scrolls under it. */
	.bottom {
		position: sticky;
		bottom: 0;
		z-index: 3;
		margin: auto -16px 0;
		padding: 16px 16px max(10px, var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 10px;
		background: linear-gradient(transparent, var(--bd-bg) 14px);
	}
	.cut {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.vote-btn {
		display: flex;
		flex-direction: column;
		align-items: center;
		line-height: 1.2;
	}
	.vote-btn small {
		font-size: 12px;
		font-weight: 500;
		opacity: 0.85;
	}
	.error {
		padding: 10px 14px;
		border-radius: 12px;
		background: #2a1215;
		color: #ffa198;
	}
	.two {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 10px;
	}
	.btn {
		border-radius: 999px;
		height: 54px;
	}
	.bd-primary {
		background: var(--bd-text);
		color: var(--bd-bg);
	}
	.bd-green {
		background: var(--bd-green-btn);
		color: #fff;
	}
	.bd-red {
		background: #da3633;
		color: #fff;
	}
	.bd-ghost {
		background: #21262d;
		border: 1px solid var(--bd-line);
		color: var(--bd-text);
	}
	.bd-ghost.red {
		color: var(--bd-red);
	}
	.pr-head {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.open {
		font-size: 12px;
		font-weight: 600;
		padding: 3px 10px;
		border-radius: 999px;
		background: var(--bd-green-btn);
		color: #fff;
	}
	.diff {
		font-family: var(--mono);
		font-size: 14px;
		border-radius: 10px;
		overflow: hidden;
	}
	.diff div {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 8px 10px;
		background: rgba(46, 160, 67, 0.15);
	}
	.diff div + div {
		border-top: 1px solid var(--bd-bg);
	}
	.plus {
		color: var(--bd-green);
		font-weight: 700;
	}
	.step {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.step-name {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.right {
		flex: none;
		margin-left: auto;
	}
	.dot {
		width: 20px;
		height: 20px;
		border-radius: 50%;
		flex: none;
		border: 2px dashed var(--bd-muted);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.dot.done {
		border: none;
		background: var(--bd-green-btn);
		color: #fff;
	}
	.choices {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.choice {
		display: flex;
		flex-direction: column;
		gap: 4px;
		align-items: flex-start;
		padding: 14px 16px;
		border-radius: 18px;
		border: 2px solid var(--bd-line);
		background: var(--bd-surface);
		text-align: left;
		cursor: pointer;
	}
	.choice .big {
		font-size: 17px;
		font-weight: 700;
	}
	/* One neutral color for both: nobody nearby can tell what was picked, or by whom. */
	.choice[aria-checked='true'] {
		border-color: var(--bd-text);
		background: #21262d;
	}
	.sev {
		align-self: flex-start;
		font-family: var(--mono);
		font-size: 12px;
		font-weight: 700;
		padding: 4px 10px;
		border-radius: 999px;
		background: #da3633;
		color: #fff;
		margin-top: 12px;
	}
	.sev.won {
		background: var(--bd-green-btn);
	}
	.reveal li {
		border-radius: 14px;
		background: var(--bd-surface);
		animation: bd-slide 0.26s ease-out backwards;
	}
	.role-tag {
		font-size: 12px;
		font-weight: 600;
		padding: 3px 10px;
		border-radius: 999px;
		background: #12261e;
		color: var(--bd-green);
	}
	.role-tag.hk {
		background: #2a1215;
		color: var(--bd-red);
	}
	.history {
		background: var(--bd-surface);
		border-radius: 14px;
		padding: 10px 12px;
	}
	.history summary {
		cursor: pointer;
		font-weight: 600;
		min-height: 44px;
		margin: -6px 0;
		display: flex;
		align-items: center;
		justify-content: space-between;
		list-style: none;
	}
	.history summary::-webkit-details-marker {
		display: none;
	}
	.history[open] summary {
		margin-bottom: 0;
	}
	.chevron {
		display: flex;
		color: var(--bd-muted);
		transform: rotate(90deg);
		transition: transform 0.2s ease;
	}
	.history[open] .chevron {
		transform: rotate(-90deg);
	}
	.h-res {
		font-weight: 600;
		color: var(--bd-green);
	}
	.h-res.bad {
		color: var(--bd-red);
	}
	.h-item {
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 8px 0;
		border-top: 1px solid var(--bd-line);
		font-size: 14px;
	}
	.link {
		align-self: center;
		background: none;
		border: none;
		color: var(--bd-muted);
		text-decoration: underline;
		min-height: 44px;
		cursor: pointer;
		font-size: 14px;
	}
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 50;
		background: rgba(0, 0, 0, 0.8);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.sheet-card {
		width: 100%;
		min-height: auto;
		border-radius: 24px 24px 0 0;
		padding: 20px 16px calc(20px + var(--safe-bottom));
		gap: 14px;
	}
	.sheet-card:focus {
		outline: none;
	}
	.sheet-card h2 {
		margin: 0;
		font-size: 20px;
	}
	.sheet-card h3 {
		margin: 4px 0 0;
		font-size: 15px;
	}
	/* A long sheet scrolls inside itself, its title and button always there. */
	.sheet-card.tall {
		max-height: 88dvh;
	}
	.sheet-body {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		overscroll-behavior: contain;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.sheet-card .btn {
		flex: none;
	}
	/* A short phone: smaller type and one line for the sprints, so the choice of the moment and
	   its button fit together. */
	@media (max-height: 700px) {
		.bd {
			gap: 8px;
			padding-top: calc(4px + var(--safe-top));
		}
		.bar {
			height: 46px;
		}
		.sprints {
			flex-direction: row;
			flex-wrap: wrap;
			align-items: center;
			gap: 6px 12px;
			padding: 7px 12px;
			border-radius: 14px;
		}
		.sprints .row {
			order: 2;
		}
		.sprints .score {
			display: none;
		}
		.sprints .track {
			flex: 1;
			gap: 6px;
		}
		.sprints .tiny {
			order: 3;
			width: 100%;
		}
		.track li {
			height: 30px;
			border-radius: 9px;
		}
		.phase,
		.phase-body {
			gap: 8px;
			padding-top: 0;
		}
		h1 {
			margin: 0;
			font-size: 24px;
		}
		p {
			line-height: 1.35;
		}
		.phase-body > .muted {
			font-size: 14px;
		}
		.roomy {
			display: none;
		}
		.card.event,
		.card.pr {
			padding: 9px 12px;
			border-radius: 14px;
			gap: 4px;
		}
		.card.pr {
			gap: 6px;
		}
		.timer {
			font-size: 16px;
			padding: 2px 10px;
		}
		.diff {
			display: grid;
			grid-template-columns: repeat(2, minmax(0, 1fr));
			gap: 1px;
			font-size: 13px;
		}
		.diff div {
			gap: 7px;
			padding: 6px 8px;
		}
		.diff div + div {
			border-top: none;
		}
		.choices {
			gap: 6px;
		}
		.choice {
			gap: 1px;
			padding: 9px 14px;
			border-radius: 14px;
		}
		.choice .big {
			font-size: 16px;
		}
		.btn {
			height: 50px;
		}
		.bottom {
			gap: 6px;
		}
		.bottom.end.host {
			flex-flow: row-reverse wrap;
		}
		.end.host .error {
			width: 100%;
		}
		.end.host .btn {
			flex: 1;
			padding: 0 8px;
			font-size: 15px;
		}
		.sheet-card {
			padding-top: 14px;
			gap: 10px;
		}
	}
	/* On desktop a sheet becomes a dialog in the middle of the screen. */
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			max-width: 460px;
			border-radius: 24px;
			padding: 24px;
		}
	}
</style>
