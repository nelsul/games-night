<script lang="ts">
	// A Língua Presa match. Everything shown comes from the server's view for this player;
	// this file never decides a rule. The card (the word and the forbidden ones) only
	// arrives for the narrator and the teams that are not playing, so the narrator's own
	// team can't see it. The clock is the server's: the phone counts down from the time
	// left in each snapshot and asks the server to end the turn when it hits zero.
	import { onDestroy } from 'svelte';
	import { MediaQuery } from 'svelte/reactivity';
	import { flip } from 'svelte/animate';
	import { fly, scale, type TransitionConfig } from 'svelte/transition';
	import { cubicOut, backOut } from 'svelte/easing';
	import Title from './Title.svelte';
	import { feel, haptic, ms, saveFeel, sound } from '$lib/feel.svelte';
	import { api, ApiError, type Room } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Announcements from '$lib/components/Announcements.svelte';
	import { Announcer } from '$lib/announcer.svelte';
	import { dialog } from '$lib/dialog';
	import { teamColors, teamNames, type MatchView, type Outcome } from './types';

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
	const people = $derived(Object.fromEntries(room.players.map((p) => [p.id, p])));
	const name = (id: string) => people[id]?.name ?? 'Alguém';
	const first = (id: string) => name(id).split(' ')[0];
	/** A bot narrating gives no clues (BotAction in bots.go): nobody has anything to guess or watch for. */
	const botTurn = $derived(match.role !== 'narrator' && (people[match.narrator]?.is_bot ?? false));
	const botText = $derived(`${first(match.narrator)} é um bot: não dá dicas, só passa a vez.`);
	const color = (t: number) => teamColors[t % teamColors.length];
	// Big tables (more than 4 teams, or teams of 5+) and short screens (an iPhone SE, a
	// phone in Safari) get a shorter scoreboard, so the card stays on screen above the
	// turn's buttons. The same height as the "short screens" block in the styles.
	const short = new MediaQuery('max-height: 760px');
	const compact = $derived(short.current || match.teams.length > 4 || match.teams.some((t) => t.players.length > 4));
	const teamName = (t: number) => teamNames[t % teamNames.length];

	let error = $state('');
	let errorTimer: ReturnType<typeof setTimeout> | undefined;
	let busy = $state(false);
	let confirmStop = $state(false);

	// An error is about the tap that was just made: it goes away by itself, and with the phase.
	function fail(err: unknown) {
		error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		haptic('warning');
		clearTimeout(errorTimer);
		errorTimer = setTimeout(() => (error = ''), 4000);
	}

	// silent: 'all' errors, or only the 'rules' ones, for what anyone may do and someone else
	// just did (moving the table on): the server's "no" then only means it's already done.
	async function send(action: Record<string, unknown>, silent?: 'all' | 'rules') {
		if (silent !== 'all') error = '';
		busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, action));
		} catch (err) {
			const rule = err instanceof ApiError && err.status === 400;
			if (silent !== 'all' && !(silent === 'rules' && rule)) fail(err);
		} finally {
			busy = false;
		}
	}

	async function stop() {
		confirmStop = false;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			fail(err);
		}
	}

	// ---- Taps meant for what was there a moment ago ----
	// People tap fast here, and the next card (or the end of the turn) comes up right under the
	// finger. A tap that lands before anyone could have read what's on screen does nothing.
	const CARD_GUARD = 600;
	const PHASE_GUARD = 1000;
	const cardSeq = $derived(match.card_seq);
	const moment = $derived(match.phase + ':' + match.turn);
	let cardAt = 0;
	let momentAt = 0;
	/** The small link waiting for its second tap (see twice). */
	let armed = $state<'finish' | 'skip_turn' | null>(null);
	$effect.pre(() => {
		void cardSeq;
		cardAt = performance.now();
	});
	$effect.pre(() => {
		void moment;
		momentAt = performance.now();
		error = '';
		armed = null;
	});
	const settled = () => performance.now() - momentAt >= PHASE_GUARD;

	function play(type: 'hit' | 'skip' | 'buzz') {
		if (performance.now() - cardAt < CARD_GUARD) return;
		send({ type, seq: match.card_seq });
	}

	// ---- Small links that ask for a second tap ----
	let armedAt = 0;
	let armedTimer: ReturnType<typeof setTimeout> | undefined;
	function twice(type: 'finish' | 'skip_turn') {
		const t = performance.now();
		if (armed === type) {
			if (t - armedAt < 400) return; // a double tap isn't a yes
			armed = null;
			send({ type }, 'rules');
			return;
		}
		armed = type;
		armedAt = t;
		haptic('tap');
		clearTimeout(armedTimer);
		armedTimer = setTimeout(() => (armed = null), 4000);
	}

	function toggleSound() {
		feel.sound = !feel.sound;
		saveFeel();
		if (feel.sound) sound('select');
	}

	// ---- The clock ----
	let deadline = 0;
	let readDeadline = 0;
	let buzzDeadline = 0;
	let skipDeadline = 0;
	let now = $state(performance.now());
	$effect.pre(() => {
		// Every snapshot restarts the count from what the server says is left, before anything
		// is drawn with the old one.
		const t = performance.now();
		deadline = t + match.remaining_ms;
		readDeadline = t + (match.reading_ms ?? 0);
		buzzDeadline = t + (match.buzz_wait_ms ?? 0);
		skipDeadline = t + (match.skip_wait_ms ?? 0);
		now = t;
	});
	const tick = setInterval(() => (now = performance.now()), 200);
	const left = $derived(match.phase === 'turn' ? Math.max(deadline - now, 0) : 0);
	// The first seconds of a turn are for reading the card: the clock waits, full.
	const readLeft = $derived(match.phase === 'turn' ? Math.max(readDeadline - now, 0) : 0);
	const reading = $derived(readLeft > 0);
	const readSeconds = $derived(Math.ceil(readLeft / 1000));
	const buzzSeconds = $derived(match.phase === 'turn' ? Math.ceil(Math.max(buzzDeadline - now, 0) / 1000) : 0);
	const clockLeft = $derived(Math.min(left, match.seconds * 1000));
	const secondsLeft = $derived(Math.ceil(clockLeft / 1000));
	const share = $derived(match.seconds ? clockLeft / (match.seconds * 1000) : 0);
	// The narrator never started (their phone died, say): the host may pass over the turn.
	const canSkipTurn = $derived(isHost && match.phase === 'ready' && match.role !== 'narrator' && now >= skipDeadline);

	// ---- Fixing the score (host only) ----
	let fixing = $state(false);

	// When the clock runs out any phone asks the server to end the turn. The first one
	// wins; the rest are told it is already over, which is fine.
	let askedAt = 0;
	$effect(() => {
		// Reads the clock itself, not what's left (which stays at 0), so a request that failed
		// is made again.
		if (match.phase !== 'turn' || now < deadline) return;
		const t = performance.now();
		if (t - askedAt < 2000) return;
		askedAt = t;
		send({ type: 'time_up' }, 'all');
	});

	// The narrator looks at their team, not at the phone: the clock starting and the last
	// seconds are heard (and felt).
	let wasReading = false;
	const LAST_SECONDS = 5;
	let ticked = 0;
	$effect(() => {
		if (match.phase !== 'turn') {
			wasReading = false;
			ticked = LAST_SECONDS + 1;
			return;
		}
		if (wasReading && !reading) {
			sound('turn');
			haptic('tap');
		}
		wasReading = reading;
		// Each second once: a snapshot may put the count back a little.
		if (!reading && secondsLeft > 0 && secondsLeft < ticked) {
			sound('tick');
			haptic('tap');
			ticked = secondsLeft;
		}
	});
	/** The end of a turn: an alarm clock's three beeps, the same for everyone. */
	function alarm() {
		sound('vote');
		for (const at of [220, 440]) setTimeout(() => sound('vote'), at);
		haptic('warning');
	}

	// ---- What just happened ----
	const announcer = new Announcer(() => match.phase);
	let prevTurn = -1;
	let prevPhase = '';
	let prevPlayed = -1;
	$effect(() => {
		const phase = match.phase;
		const turn = match.turn;
		if (phase === 'ready' && turn !== prevTurn) {
			const t = match.active_team;
			const who = first(match.narrator);
			announcer.push({
				phase: 'ready',
				kicker: `Turno ${turn + 1} de ${match.turns}`,
				title: `Vez do time ${teamName(t)}`,
				text: botTurn ? botText : {
					narrator: 'Você narra: dê as dicas em voz alta.',
					mate: `Você adivinha: escute ${who} e diga a palavra em voz alta.`,
					watcher: `Você é fiscal: ${who} narra, e você aperta "Proibida!" se ouvir uma palavra proibida.`
				}[match.role],
				tone: color(t),
				faces: [match.narrator],
				hold: 3000
			});
			sound('turn');
			haptic('tap');
		}
		// The clock is running: nothing may cover the card or the buzzer.
		if (phase === 'turn' && prevPhase !== 'turn') {
			announcer.clear();
			fixing = false;
		}
		if (phase === 'summary' && prevPhase === 'turn') alarm();
		if (phase === 'over' && prevPhase && prevPhase !== 'over') {
			announcer.clear();
			sound(iWon ? 'win' : draw ? 'reveal' : 'lose');
			haptic(iWon ? 'success' : 'tap');
		}
		prevTurn = turn;
		prevPhase = phase;
	});
	$effect(() => {
		const n = match.phase === 'turn' ? match.played.length : 0;
		// Not on the first look: after a reload those cards are old news.
		if (prevPlayed >= 0 && n > prevPlayed) {
			const last = match.played[n - 1];
			mark(last.outcome);
			if (last.outcome === 'hit') sound('select');
			else if (last.outcome === 'buzz') {
				sound('rollback');
				haptic('warning');
			}
		}
		prevPlayed = n;
	});
	onDestroy(() => {
		clearInterval(tick);
		clearTimeout(errorTimer);
		clearTimeout(armedTimer);
		clearTimeout(stampTimer);
	});

	// How the last card went, stamped over the clock for a moment (never over the new card,
	// which the narrator is already reading).
	const STAMP = 900;
	const stampText: Partial<Record<Outcome, string>> = { hit: '+1', buzz: 'Proibida! −1', skip: 'Pulou' };
	let stamp = $state<{ n: number; outcome: Outcome } | null>(null);
	let stampCount = 0;
	let stampTimer: ReturnType<typeof setTimeout> | undefined;
	function mark(outcome: Outcome) {
		stamp = { n: ++stampCount, outcome };
		clearTimeout(stampTimer);
		stampTimer = setTimeout(() => (stamp = null), STAMP);
	}

	/** The old card leaves by how it went: up to the score, shaken off the table, or aside. */
	function leave(_: Element): TransitionConfig {
		const how = match.played.at(-1)?.outcome;
		if (how === 'buzz') {
			return {
				duration: motion(440),
				css: (_t, u) => {
					const fall = Math.max(0, (u - 0.55) / 0.45);
					const shake = Math.sin(u * 40) * 9 * (1 - fall);
					return `transform: translate(${shake}px, ${fall * 70}px) rotate(${fall * -7}deg); opacity: ${1 - fall}`;
				}
			};
		}
		const to = how === 'hit' ? (u: number) => `translateY(${u * -70}px) scale(${1 - u * 0.15})` : (u: number) => `translateX(${u * -90}px)`;
		return { duration: motion(240), easing: cubicOut, css: (t, u) => `transform: ${to(u)}; opacity: ${t}` };
	}
	/** Out of the layout and over the new card while it leaves, so there is never an empty frame. */
	function leaving(e: CustomEvent & { currentTarget: HTMLElement }) {
		e.currentTarget.classList.add('gone', match.played.at(-1)?.outcome ?? 'skip');
	}

	const turnScore = $derived(
		match.played.reduce((n, p) => n + (p.outcome === 'hit' ? 1 : p.outcome === 'buzz' ? -1 : 0), 0)
	);
	const ranking = $derived(
		match.teams.map((t, i) => ({ ...t, i })).sort((a, b) => b.score - a.score)
	);
	/** Teams with the same points share the place, as on the server (outcomeOf in results.go). */
	const place = (score: number) => 1 + match.teams.filter((t) => t.score > score).length;
	/** Every team tied: nobody wins. */
	const draw = $derived(match.winners?.length === match.teams.length);
	const iWon = $derived(!draw && (match.winners?.includes(match.my_team) ?? false));
	const list = new Intl.ListFormat('pt-BR');
	const ending = $derived.by(() => {
		const w = (match.winners ?? []).map(teamName);
		if (draw && w.length > 2) return 'Todos os times empataram';
		return w.length > 1 ? `Empate entre ${list.format(w)}` : `Time ${w[0] ?? ''} ganhou`;
	});
	const nextTeam = $derived((match.turn + 1) % match.teams.length);
	const outcomeLabel: Record<Outcome, string> = { hit: 'Acertou', buzz: 'Proibida', skip: 'Pulou', time: 'Tempo', finish: 'Encerrou' };
</script>

<div class="lp">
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

	<!-- The scoreboard: every team, the one playing is lit up -->
	<section class="board" class:crowd={match.teams.length > 2} class:many={match.teams.length > 4} class:compact class:turn={match.phase === 'turn'} aria-label="Placar">
		{#each match.teams as t, i (i)}
			<div class="team" class:active={i === match.active_team} class:mine={i === match.my_team} style="--c:{color(i)}">
				<div class="team-top">
					<span class="dot"></span>
					<strong>{teamName(i)}</strong>
					{#if i === match.my_team}<span class="you">seu time</span>{/if}
				</div>
				<div class="faces">
					{#each t.players as p (p)}
						<span class="face" class:narr={p === match.narrator && match.phase !== 'over'}>
							<Avatar user={people[p]} size={compact ? 24 : 30} />
						</span>
					{/each}
				</div>
				{#key t.score}
					<b class="score" in:scale={{ start: 1.5, duration: motion(260), easing: backOut }}>{t.score}</b>
				{/key}
			</div>
		{/each}
	</section>

	{#if match.phase !== 'over'}
		<p class="turnline small center">
			Turno {match.turn + 1} de {match.turns}
			{#if isHost}· <button class="link fix-toggle" onclick={() => (fixing = !fixing)}>{fixing ? 'Pronto' : 'Ajustar placar'}</button>{/if}
			<!-- During a turn an error shows here: below the buttons a short phone would hide it. -->
			{#if error && match.phase === 'turn'}<span class="oops" role="alert">{error}</span>{/if}
		</p>
		{#if isHost && fixing}
			<!-- The host can undo a mistake: a buzz that shouldn't count, a hit marked late. -->
			<ul class="fix" class:many={match.teams.length > 2} aria-label="Ajustar placar">
				{#each match.teams as t, i (i)}
					<li style="--c:{color(i)}">
						<span class="fix-name"><span class="dot"></span>{teamName(i)}</span>
						<button class="fix-btn" onclick={() => send({ type: 'score', team: i, delta: -1 })} disabled={busy} aria-label="Tirar um ponto do time {teamName(i)}">−</button>
						<b class="fix-score">{t.score}</b>
						<button class="fix-btn" onclick={() => send({ type: 'score', team: i, delta: 1 })} disabled={busy} aria-label="Dar um ponto ao time {teamName(i)}">+</button>
					</li>
				{/each}
			</ul>
		{/if}
	{/if}

	{#key match.phase + ':' + match.turn}
		<div class="phase" in:fly={{ y: 16, duration: motion(300), easing: cubicOut }}>
			{#if match.phase === 'ready'}
				<section class="panel hero" style="--c:{color(match.active_team)}">
					<span class="kicker">Vez do time {teamName(match.active_team)}</span>
					{#if match.role === 'narrator'}
						<h1>Você narra</h1>
						<p>
							Você vai ver uma palavra e cinco proibidas. Faça seu time falar a palavra, sem dizer nenhuma delas (nem um pedaço da palavra), e pule só se travar (até 3 vezes).
						</p>
						<button class="btn primary block big" onclick={() => send({ type: 'start' })} disabled={busy}>Começar o turno de {match.seconds}s</button>
						<p class="small center">Só aperte quando o seu time estiver pronto para ouvir.</p>
					{:else if botTurn}
						<h1>{first(match.narrator)} passa a vez</h1>
						<p>{botText} Este turno acaba em poucos segundos.</p>
						{@render skipTurn()}
					{:else if match.role === 'mate'}
						<h1>{first(match.narrator)} vai narrar</h1>
						<p>Você não vê a carta. Escute as dicas e diga a palavra em voz alta, o mais rápido que puder.</p>
						<p class="small center">Esperando {first(match.narrator)} começar.</p>
						{@render skipTurn()}
					{:else}
						<h1>Você é fiscal</h1>
						<p>
							{first(match.narrator)} vai narrar para o time {teamName(match.active_team)}. Você verá a carta: se ouvir uma palavra proibida, aperte "Proibida!".
						</p>
						<p class="small center">Esperando {first(match.narrator)} começar.</p>
						{@render skipTurn()}
					{/if}
				</section>
			{:else if match.phase === 'turn'}
				{#if reading}
					<p class="reading" style="--c:{color(match.active_team)}" role="status">
						{#if match.role === 'narrator'}Leia a carta: o relógio começa em <b>{readSeconds}</b>
						{:else if botTurn}{first(match.narrator)} está passando a vez
						{:else if match.role === 'mate'}Prepare-se: {first(match.narrator)} está lendo a carta · <b>{readSeconds}</b>
						{:else}{first(match.narrator)} está lendo a carta · <b>{readSeconds}</b>{/if}
					</p>
				{/if}
				<div class="clock" class:low={!reading && secondsLeft <= 10} class:paused={reading} style="--c:{color(match.active_team)}" role="timer" aria-label="{secondsLeft} segundos">
					<span class="clock-n">{secondsLeft}</span>
					<span class="clock-bar"><i style="width:{share * 100}%"></i></span>
				</div>

				<div class="stage">
					{#if match.card}
						{#key match.card_seq}
							<section
								class="card"
								in:fly={{ x: 60, duration: motion(260), easing: cubicOut }}
								out:leave
								onoutrostart={leaving}
								aria-label="Carta"
							>
								<span class="card-word" class:long={match.card.word.split(' ').some((w) => w.length > 10)}>{match.card.word}</span>
								<ul class="taboo" aria-label="Palavras proibidas">
									{#each match.card.taboo as w (w)}
										<li>{w}</li>
									{/each}
								</ul>
							</section>
						{/key}
					{:else}
						<section class="panel guess">
							{#if botTurn}
								<h2>Só um instante</h2>
								<p>{botText}</p>
							{:else}
								<h2>Adivinhe!</h2>
								<p>Você não vê a carta. Fale em voz alta o que {first(match.narrator)} está descrevendo.</p>
							{/if}
						</section>
					{/if}
					<div class="stamp-spot" role="status">
						{#if stamp}{#key stamp.n}<span class="stamp {stamp.outcome}">{stampText[stamp.outcome]}</span>{/key}{/if}
					</div>
				</div>

				<!-- The turn's buttons stay at the bottom of the screen while the clock runs, even
				     where the card doesn't fit above them (a short phone, Safari's toolbar). -->
				{#if match.role === 'narrator'}
					<div class="dock">
						<div class="actions">
							<button class="btn skip" onclick={() => play('skip')} disabled={busy || match.skips_left === 0}>
								Pular ({match.skips_left})
							</button>
							<button class="btn hit" onclick={() => play('hit')} disabled={busy || reading}>
								<Icon name="check" size={22} />Acertou
							</button>
						</div>
					</div>
					<p class="small center">
						Quando o seu time disser a palavra, <span class="touch">toque</span><span class="mouse">clique</span> em Acertou. Não diga as proibidas, nem um pedaço da palavra.
					</p>
					<button class="link" onclick={() => twice('finish')}>
						{armed === 'finish' ? 'Confirmar: encerrar o turno' : 'Encerrar turno'}
					</button>
				{:else if match.role === 'watcher'}
					<div class="dock">
						<button class="btn buzz block" onclick={() => play('buzz')} disabled={busy || reading || buzzSeconds > 0}>
							{buzzSeconds > 0 ? `Proibida! · ${buzzSeconds}` : 'Proibida!'}
						</button>
					</div>
					<p class="small center">
						{botTurn ? botText : `${first(match.narrator)} disse uma proibida, a própria palavra ou um pedaço dela? Aperte.`}
					</p>
				{/if}

				{#if match.played.length}
					<ul class="played" aria-label="Cartas deste turno">
						{#each match.played.slice().reverse() as p, i (match.played.length - i)}
							<li class={p.outcome} animate:flip={{ duration: motion(200) }} in:fly={{ y: -10, duration: motion(220) }}>
								<span class="tag">{outcomeLabel[p.outcome]}</span><span class="word">{p.word}</span>
							</li>
						{/each}
					</ul>
				{/if}
			{:else if match.phase === 'summary'}
				<section class="panel hero" style="--c:{color(match.active_team)}">
					<span class="kicker">Fim do turno · time {teamName(match.active_team)}</span>
					<h1 class:neg={turnScore < 0}>{turnScore > 0 ? '+' : ''}{turnScore} {Math.abs(turnScore) === 1 ? 'ponto' : 'pontos'}</h1>
					{#if match.played.length}
						<ul class="played full">
							{#each match.played as p, i (i)}
								<li class={p.outcome} in:fly|global={{ y: 10, duration: motion(220), delay: motion(120 + 60 * i) }}>
									<span class="tag">{outcomeLabel[p.outcome]}</span><span class="word">{p.word}</span>
								</li>
							{/each}
						</ul>
					{:else}
						<p>Nenhuma carta neste turno.</p>
					{/if}
					<!-- A good turn makes a long list: the button stays on screen below it. -->
					<div class="dock">
						{#if error}<p class="error" role="alert">{error}</p>{/if}
						<button class="btn primary block big" onclick={() => settled() && send({ type: 'next' }, 'rules')} disabled={busy}>
							{match.turn + 1 >= match.turns ? 'Ver o resultado' : `Próximo turno: time ${teamName(nextTeam)}`}
						</button>
					</div>
				</section>
			{:else}
				<section class="panel hero over" style="--c:{color(match.winners?.[0] ?? 0)}">
					<span class="kicker">{draw ? 'Empate!' : iWon ? 'Vitória!' : 'Fim de jogo'}</span>
					<h1>{ending}</h1>
					<ol class="rank" class:tight={match.teams.length > 4}>
						{#each ranking as t, k (t.i)}
							<li style="--c:{color(t.i)}" class:win={!draw && match.winners?.includes(t.i)} in:fly|global={{ y: 14, duration: motion(260), delay: motion(120 + 120 * k) }}>
								<span class="pos">{place(t.score)}</span>
								<span class="rank-team">
									<strong>Time {teamName(t.i)}</strong>
									<span class="rank-faces">{t.players.map((p) => first(p)).join(', ')}</span>
								</span>
								<b>{t.score}</b>
							</li>
						{/each}
					</ol>
					{#if isHost}
						<button class="btn primary block" onclick={() => settled() && stop()}>Jogar de novo</button>
					{:else}
						<p class="small center">Esperando o host começar outra partida.</p>
					{/if}
					<button class="btn ghost block" onclick={() => settled() && onleave()}><Icon name="door" size={18} />Sair da sala</button>
				</section>
			{/if}
		</div>
	{/key}

	{#if error && match.phase !== 'turn' && match.phase !== 'summary'}<p class="error" role="alert" in:fly={{ y: 8, duration: motion(200) }}>{error}</p>{/if}

	{#if isHost && match.phase !== 'over'}
		<button class="link" onclick={() => (confirmStop = true)}>Encerrar partida</button>
	{/if}
</div>

{#snippet skipTurn()}
	{#if canSkipTurn}
		<button class="link" onclick={() => twice('skip_turn')} disabled={busy}>
			{armed === 'skip_turn' ? 'Confirmar: pular a vez' : `Pular a vez de ${first(match.narrator)}`}
		</button>
	{/if}
{/snippet}

<Announcements {announcer} {people} />

<!-- The link sits at the very bottom of the match, so the question opens over it: a sheet on
     phones, a dialog in the middle of the screen on a computer. Esc closes it even when focus
     left it, and so does Android's back (lib/app-shell.ts). -->
<svelte:window onkeydown={(e) => e.key === 'Escape' && (confirmStop = false)} />
{#if confirmStop && isHost && match.phase !== 'over'}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && (confirmStop = false)}>
		<div
			class="sheet-card"
			role="dialog"
			aria-modal="true"
			aria-labelledby="lp-stop-title"
			aria-describedby="lp-stop-text"
			use:dialog={() => (confirmStop = false)}
			in:fly={{ y: 40, duration: motion(220) }}
		>
			<h2 id="lp-stop-title">Encerrar a partida?</h2>
			<p id="lp-stop-text">Todo mundo volta para o lobby e a partida não conta.</p>
			<button class="btn danger block" onclick={stop}>Encerrar</button>
			<button class="btn ghost block" onclick={() => (confirmStop = false)}>Continuar jogando</button>
		</div>
	</div>
{/if}

<style>
	.lp {
		--gold: #ffb347;
		--ink: #1f1038;
		position: relative;
		overflow-x: clip;
		background:
			radial-gradient(120% 50% at 50% -10%, #5a2a8a 0%, transparent 60%),
			linear-gradient(180deg, #140a24, #1f1038 60%, #2a1650);
		color: #f3f7ff;
		min-height: 100dvh;
		max-width: 560px;
		margin: 0 auto;
		padding: calc(10px + var(--safe-top)) 16px calc(24px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	:global(body:has(.lp)) {
		background: #140a24;
	}
	.phase {
		display: flex;
		flex-direction: column;
		gap: 14px;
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
		border: 1px solid #5a3a8a;
		background: transparent;
		color: inherit;
		transition: transform 0.12s, background 0.2s;
	}
	.pill:active {
		transform: scale(0.92);
		background: #3a2268;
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

	/* ---- scoreboard ---- */
	.board {
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: minmax(0, 1fr);
		gap: 8px;
	}
	.team {
		position: relative;
		padding: 10px;
		border-radius: 14px;
		background: #2a1850;
		border: 2px solid transparent;
		display: flex;
		flex-direction: column;
		gap: 6px;
		opacity: 0.72;
		transition: opacity 0.25s, border-color 0.25s, transform 0.25s;
	}
	/* Big tables: the score sits next to the team name instead of under the faces. */
	.board.compact .team {
		display: grid;
		grid-template-columns: minmax(0, 1fr) auto;
		grid-template-areas: 'top score' 'faces faces';
		align-items: center;
		column-gap: 4px;
	}
	.board.compact .team-top {
		grid-area: top;
	}
	.board.compact .faces {
		grid-area: faces;
		gap: 3px;
	}
	.board.compact .score {
		grid-area: score;
		font-size: 22px;
	}
	.board.compact .team-top {
		gap: 4px;
	}
	.board.compact .you {
		letter-spacing: 0;
	}
	/* Up to 8 pairs: two rows of four. */
	.board.many {
		grid-auto-flow: row;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 6px;
	}
	.board.many .team {
		padding: 8px 6px;
		gap: 4px;
	}
	/* Three teams or more: smaller names, and a ring instead of the "seu time" tag. */
	.board.crowd .team-top {
		font-size: 12px;
		gap: 4px;
	}
	.board.crowd .dot {
		width: 7px;
		height: 7px;
	}
	.board.crowd .you {
		display: none;
	}
	.board.crowd .team.mine {
		box-shadow: inset 0 0 0 1px #fff6;
	}
	.board.crowd .team.mine.active {
		box-shadow: inset 0 0 0 1px #fff6, 0 8px 22px #0006;
	}
	.team-top strong {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.team.active {
		opacity: 1;
		border-color: var(--c);
		transform: translateY(-2px);
		box-shadow: 0 8px 22px #0006;
	}
	.team-top {
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 13px;
		min-width: 0;
	}
	.dot {
		width: 10px;
		height: 10px;
		border-radius: 50%;
		background: var(--c);
		flex: none;
	}
	.you {
		font-size: 10px;
		text-transform: uppercase;
		letter-spacing: 0.5px;
		color: #c9aee8;
	}
	.faces {
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
	}
	.face {
		border-radius: 8px;
		line-height: 0;
	}
	.face.narr {
		outline: 2px solid var(--c);
		outline-offset: 1px;
	}
	.score {
		font-family: var(--display);
		font-size: 34px;
		line-height: 1;
		color: var(--c);
	}
	.turnline {
		position: relative;
		margin: -4px 0 0;
	}

	.oops {
		position: absolute;
		top: 50%;
		left: 50%;
		z-index: 3;
		transform: translate(-50%, -50%);
		width: max-content;
		max-width: 100%;
		padding: 6px 14px;
		border-radius: 999px;
		background: #4a1430;
		border: 1px solid #ff8a8a;
		color: #ffd0d0;
		font-weight: 600;
	}

	/* ---- panels ---- */
	.panel {
		background: #2a1850;
		border: 1px solid #4a2a7a;
		border-radius: 18px;
		padding: 18px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.panel p {
		margin: 0;
	}
	.hero {
		border-color: var(--c);
		background: linear-gradient(180deg, color-mix(in srgb, var(--c) 22%, #2a1850), #2a1850 70%);
	}
	.kicker {
		font-size: 12px;
		font-weight: 800;
		letter-spacing: 1.5px;
		text-transform: uppercase;
		color: var(--c);
	}
	.hero h1 {
		margin: 0;
		font-family: var(--display);
		font-size: clamp(36px, 11vw, 48px);
		line-height: 0.95;
		letter-spacing: 1px;
	}
	.hero h1.neg {
		color: #ff8a8a;
	}
	.guess h2 {
		margin: 0;
		font-family: var(--display);
		font-size: 34px;
		letter-spacing: 1px;
	}

	/* ---- the clock ---- */
	.clock {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.clock-n {
		font-family: var(--display);
		font-size: 54px;
		line-height: 1;
		min-width: 64px;
		color: var(--c);
	}
	.clock.low .clock-n {
		color: #ff6b6b;
		animation: breathe 0.8s ease-in-out infinite;
	}
	.clock-bar {
		flex: 1;
		height: 12px;
		border-radius: 999px;
		background: #3a2268;
		overflow: hidden;
	}
	.clock-bar i {
		display: block;
		height: 100%;
		background: var(--c);
		border-radius: 999px;
		transition: width 0.2s linear;
	}
	.clock.low .clock-bar i {
		background: #ff6b6b;
	}
	@keyframes breathe {
		50% {
			transform: scale(1.12);
		}
	}

	/* ---- the card ---- */
	.stage {
		position: relative;
	}
	.card:global(.gone) {
		position: absolute;
		inset: 0 0 auto;
		z-index: 1;
		pointer-events: none;
	}
	.card:global(.gone.buzz) {
		border-color: #e23d3d;
	}
	.card:global(.gone.buzz) .card-word {
		background: #e23d3d;
	}
	/* How the last card went, in the clock's place: just above the card, never on it. */
	.stamp-spot {
		position: absolute;
		left: 0;
		right: 0;
		bottom: calc(100% + 2px);
		z-index: 3;
		display: grid;
		justify-items: center;
		pointer-events: none;
	}
	.stamp {
		padding: 6px 18px 4px;
		border-radius: 12px;
		border: 3px solid #1f1038;
		font-family: var(--display);
		font-size: 34px;
		line-height: 1;
		letter-spacing: 1px;
		text-transform: uppercase;
		white-space: nowrap;
		transform: rotate(-3deg);
		animation: stamp 0.9s ease-out both;
	}
	.stamp.hit {
		background: #4fcf7e;
		color: #06240f;
	}
	.stamp.buzz {
		background: #e23d3d;
		color: #fff;
		animation-name: stamp-shake;
	}
	.stamp.skip {
		background: #5a3a8a;
		color: #f3f7ff;
		font-size: 26px;
	}
	@keyframes stamp {
		0% {
			opacity: 0;
			transform: rotate(-3deg) scale(1.7);
		}
		18%,
		80% {
			opacity: 1;
			transform: rotate(-3deg);
		}
		100% {
			opacity: 0;
			transform: rotate(-3deg) translateY(-10px);
		}
	}
	@keyframes stamp-shake {
		0% {
			opacity: 0;
			transform: rotate(-3deg) scale(1.7);
		}
		16% {
			opacity: 1;
			transform: rotate(-3deg);
		}
		24%,
		40% {
			transform: rotate(-3deg) translateX(-8px);
		}
		32%,
		48% {
			transform: rotate(-3deg) translateX(8px);
		}
		56%,
		85% {
			opacity: 1;
			transform: rotate(-3deg);
		}
		100% {
			opacity: 0;
			transform: rotate(-3deg);
		}
	}
	.card {
		background: #fff4e0;
		color: #3a1a22;
		border-radius: 20px;
		overflow: hidden;
		box-shadow: 0 14px 34px #0008;
		border: 3px solid #ff4fa3;
	}
	/* A long word ("Reconhecimento facial") gets a smaller size, so it never runs off the card. */
	.card-word.long {
		font-size: clamp(30px, 9.5vw, 44px);
	}
	.card-word {
		display: block;
		background: #ff4fa3;
		color: #fff;
		text-align: center;
		font-family: var(--display);
		font-size: clamp(40px, 13vw, 58px);
		letter-spacing: 2px;
		line-height: 1;
		padding: 16px 10px 12px;
		text-transform: uppercase;
		overflow-wrap: anywhere;
	}
	.taboo {
		list-style: none;
		margin: 0;
		padding: 10px 16px 16px;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.taboo li {
		text-align: center;
		font-weight: 800;
		font-size: 22px;
		line-height: 1.5;
		color: #a3263a;
		text-transform: uppercase;
		letter-spacing: 1px;
		border-bottom: 1px dashed #e8c9a6;
	}
	.taboo li:last-child {
		border-bottom: 0;
	}

	/* ---- buttons ---- */
	/* The turn's buttons: in their place when everything fits, held at the bottom of the
	   screen (above the home indicator) when the card runs under them. The negative margins
	   keep the spacing the same as without the dock. */
	.dock {
		position: sticky;
		bottom: 0;
		z-index: 2;
		margin: -10px -16px;
		padding: 10px 16px max(10px, var(--safe-bottom));
		background: linear-gradient(180deg, #1f103800, #1f1038f0 10px);
	}
	/* Inside a panel (the end of a turn) it covers the panel's padding, in its color. */
	.panel .dock {
		margin: -6px -18px -18px;
		padding: 6px 18px max(18px, var(--safe-bottom));
		border-radius: 0 0 17px 17px;
		background: linear-gradient(180deg, #2a185000, #2a1850 6px);
	}
	.actions {
		display: grid;
		grid-template-columns: 1fr 2fr;
		gap: 10px;
	}
	.small {
		font-size: 13px;
		color: #d0b8ec;
		margin: 0;
	}
	.center {
		text-align: center;
	}
	/* Words for a finger on phones and for a mouse on computers. */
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
	}
	.btn {
		min-height: 52px;
		padding: 0 20px;
		border-radius: 14px;
		border: 1px solid transparent;
		font: inherit;
		font-weight: 800;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		transition: transform 0.12s, opacity 0.2s, filter 0.2s;
	}
	.btn:active:not(:disabled) {
		transform: scale(0.97);
	}
	.btn:disabled {
		opacity: 0.5;
	}
	.btn.primary {
		background: linear-gradient(180deg, #ff7cbf, #ff4fa3);
		color: #2a0a1e;
		box-shadow: 0 4px 14px #ff4fa340;
	}
	.btn.ghost {
		border-color: #5a3a8a;
		background: transparent;
		color: inherit;
	}
	.btn.hit {
		min-height: 72px;
		font-size: 22px;
		background: linear-gradient(180deg, #7be8a0, #4fcf7e);
		color: #06240f;
		box-shadow: 0 4px 0 #2c8a50;
	}
	.btn.skip {
		min-height: 72px;
		background: #3a2268;
		border-color: #5a3a8a;
		color: inherit;
	}
	.btn.buzz {
		min-height: 88px;
		font-size: 28px;
		font-family: var(--display);
		letter-spacing: 2px;
		text-transform: uppercase;
		background: linear-gradient(180deg, #ff6b6b, #e23d3d);
		color: #fff;
		box-shadow: 0 5px 0 #8f1f1f;
	}
	.btn.big {
		min-height: 60px;
		font-size: 18px;
	}
	.block {
		width: 100%;
	}
	.btn.danger {
		background: linear-gradient(180deg, #ff6b6b, #e23d3d);
		color: #fff;
	}
	.link {
		align-self: center;
		min-height: 44px;
		background: none;
		border: 0;
		color: #d0b8ec;
		text-decoration: underline;
		font: inherit;
	}
	.error {
		margin: 0;
		color: #ff8a8a;
		font-size: 14px;
		text-align: center;
	}

	/* ---- cards played this turn ---- */
	.played {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.played.full {
		flex-direction: column;
		flex-wrap: nowrap;
	}
	.played li {
		display: flex;
		align-items: center;
		gap: 8px;
		padding: 6px 12px 6px 6px;
		border-radius: 999px;
		font-weight: 700;
		background: #3a2268;
		border: 1px solid #5a3a8a;
	}
	.played li .tag {
		font-size: 11px;
		letter-spacing: 0.5px;
		text-transform: uppercase;
		padding: 3px 8px;
		border-radius: 999px;
		background: #5a3a8a;
	}
	.played li.hit .tag {
		background: #4fcf7e;
		color: #06240f;
	}
	.played li.buzz .tag {
		background: #e23d3d;
		color: #fff;
	}
	.played li.buzz .word {
		text-decoration: line-through;
		text-decoration-color: #e23d3d88;
	}
	.played li.skip,
	.played li.time,
	.played li.finish {
		opacity: 0.75;
	}

	/* ---- reading time and fixing the score ---- */
	.reading {
		margin: 0;
		padding: 10px 14px;
		border-radius: 12px;
		background: color-mix(in srgb, var(--c) 20%, #1f1038);
		border: 1px solid var(--c);
		text-align: center;
		font-weight: 600;
	}
	.reading b {
		font-family: var(--display);
		font-size: 20px;
		color: var(--c);
	}
	.clock.paused {
		opacity: 0.55;
	}
	.fix-toggle {
		font-size: inherit;
	}
	.fix {
		list-style: none;
		margin: 0;
		padding: 0;
		display: grid;
		gap: 6px;
	}
	.fix.many {
		grid-template-columns: repeat(2, minmax(0, 1fr));
	}
	.fix li {
		display: flex;
		align-items: center;
		gap: 6px;
		padding: 6px 8px;
		border-radius: 12px;
		background: #2a1850;
	}
	/* Two columns: the name gets a line of its own, so both buttons can be big enough. */
	.fix.many li {
		flex-wrap: wrap;
		justify-content: space-between;
	}
	.fix.many .fix-name {
		flex: 1 0 100%;
	}
	.fix-name {
		flex: 1;
		min-width: 0;
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 13px;
		font-weight: 700;
		overflow: hidden;
		white-space: nowrap;
	}
	.fix-btn {
		width: 44px;
		height: 44px;
		border-radius: 10px;
		border: 1px solid #ffffff33;
		background: #ffffff14;
		color: #fff;
		font-size: 20px;
		line-height: 1;
	}
	.fix-score {
		min-width: 22px;
		text-align: center;
		font-family: var(--display);
		font-size: 20px;
		color: var(--c);
	}

	/* ---- the end ---- */
	.rank {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.rank li {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 12px;
		border-radius: 14px;
		background: #1f1038;
		border: 2px solid transparent;
	}
	.rank li.win {
		border-color: var(--c);
		background: color-mix(in srgb, var(--c) 18%, #1f1038);
	}
	/* The winner takes a bow once every team is on the board. */
	.rank li.win {
		animation: bow 0.7s ease-in-out 0.6s 2;
	}
	@keyframes bow {
		50% {
			transform: scale(1.035);
			box-shadow: 0 0 26px color-mix(in srgb, var(--c) 60%, transparent);
		}
	}
	.pos {
		font-family: var(--display);
		font-size: 26px;
		width: 28px;
		color: var(--c);
	}
	/* Many teams: shorter rows, so "Jogar de novo" is not a long scroll away. */
	.rank.tight {
		gap: 6px;
	}
	.rank.tight li {
		padding: 7px 12px;
	}
	.rank.tight .pos {
		font-size: 20px;
		width: 22px;
	}
	.rank.tight b {
		font-size: 26px;
	}
	.rank-team {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	.rank-faces {
		font-size: 13px;
		color: #d0b8ec;
	}
	.rank b {
		font-family: var(--display);
		font-size: 36px;
		color: var(--c);
	}

	/* Four teams side by side on a phone: every name fits whole, next to a score of two
	   digits. The score has the team's color, so the dot can go. */
	@media (max-width: 430px) {
		.board.crowd:has(.team:nth-child(4)) .team {
			padding-inline: 5px;
		}
		.board.crowd:has(.team:nth-child(4)) .team-top {
			font-size: 11px;
			letter-spacing: -0.3px;
		}
		.board.crowd:has(.team:nth-child(4)) .dot {
			display: none;
		}
	}

	/* ---- short screens ----
	   An iPhone SE in Safari leaves 375×547 for the page, a big iPhone about 400×710. The
	   card, the clock and the turn's buttons must all fit, reading time included. 760 px is
	   also the "short" in the script, which makes the scoreboard compact. */
	@media (max-height: 760px) {
		.lp,
		.phase {
			gap: 10px;
		}
		.board.compact:not(.many) .team {
			padding: 8px 10px;
		}
		.reading {
			padding: 6px 12px;
		}
		.clock-n {
			font-size: 44px;
			min-width: 52px;
		}
		.card-word {
			padding: 12px 10px 10px;
		}
		.taboo li {
			line-height: 1.4;
		}
		.btn.hit,
		.btn.skip {
			min-height: 64px;
		}
		.btn.buzz {
			min-height: 72px;
		}
	}
	@media (max-height: 600px) {
		.bar {
			height: 44px;
		}
		/* While the clock runs the scoreboard is only names and scores: the reading line,
		   the hint and the guessers' panel name the narrator. */
		.board.turn .faces {
			display: none;
		}
		.board.compact.turn .team {
			grid-template-areas: 'top score';
		}
		.board.many.turn .team {
			padding-block: 5px;
		}
		.clock-n {
			font-size: 40px;
			min-width: 48px;
		}
		/* During the reading time the line above already says when the clock starts: it
		   takes the clock's place, about as tall, so the card doesn't move when it ends. */
		.clock.paused {
			display: none;
		}
		.reading {
			padding: 7px 12px;
		}
		.card-word {
			font-size: clamp(32px, 10vw, 44px);
			padding: 10px 10px 8px;
		}
		.card-word.long {
			font-size: clamp(26px, 8vw, 36px);
		}
		.taboo {
			padding: 6px 14px 10px;
		}
		.taboo li {
			font-size: 18px;
			line-height: 1.3;
		}
		.btn.hit,
		.btn.skip {
			min-height: 56px;
		}
		.btn.buzz {
			min-height: 64px;
			font-size: 24px;
		}
	}

	/* ---- "Encerrar a partida?" ---- */
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 80;
		background: rgba(8, 3, 18, 0.75);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.sheet-card {
		width: 100%;
		max-width: 560px;
		background: #2a1850;
		border: 1px solid #4a2a7a;
		border-bottom: 0;
		border-radius: 20px 20px 0 0;
		color: #f3f7ff;
		padding: 22px 16px calc(20px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
		text-align: center;
	}
	.sheet-card:focus {
		outline: none;
	}
	.sheet-card h2 {
		margin: 0;
		font-family: var(--display);
		font-size: 30px;
		letter-spacing: 1px;
		line-height: 1;
	}
	.sheet-card p {
		margin: 0 0 4px;
		color: #d0b8ec;
	}
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			max-width: 420px;
			border-bottom: 1px solid #4a2a7a;
			border-radius: 20px;
			padding-bottom: 22px;
		}
	}
	@media (hover: hover) and (pointer: fine) {
		.btn.danger:hover:not(:disabled),
		.btn.ghost:hover:not(:disabled) {
			filter: brightness(1.12);
		}
		.btn.ghost:hover:not(:disabled) {
			border-color: #8a6aba;
		}
	}

	@media (prefers-reduced-motion: reduce) {
		.clock.low .clock-n,
		.stamp,
		.rank li.win {
			animation: none;
		}
	}
</style>
