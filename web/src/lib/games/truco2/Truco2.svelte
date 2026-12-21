<script lang="ts">
	// A Truco 2 match. Everything shown comes from the server's view for this player; this
	// file never decides a rule. Each answer from the server says what the last action did
	// (its events), and the screen plays them in order before showing the new state: the
	// card goes to the table, the turn's winner lights up, the round's result shows.
	//
	// Look: Truco 2's own, brought up to date. From the original client (Truco-2/truco2-client)
	// it keeps the round wooden table with everyone around it and the vira in the middle, the
	// orange, the spade mark, the black bar on a phone and the sidebar and chat column on a wide
	// screen, the white buttons with an orange glow and the classic card faces. New here: a dark
	// room on every screen, a card back of its own, each player's cards shown as a fan of backs
	// (as many as they hold) instead of a number, names that always read upright, and my hand
	// docked at the bottom, under the thumb on a phone.
	import { onDestroy, untrack } from 'svelte';
	import { flip } from 'svelte/animate';
	import { fade, fly, scale } from 'svelte/transition';
	import { backOut } from 'svelte/easing';
	import { haptic, ms, reducedMotion, sound } from '$lib/feel.svelte';
	import { api, ApiError, type Room, type RoomPlayer } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Card from './Card.svelte';
	import Logo from './art/Logo.svelte';
	import { howTo } from './rules';
	import { cardName, ranks, type MatchView, type RoundResult } from './types';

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
	let shown = $state<MatchView>(untrack(() => $state.snapshot(match) as MatchView));
	let newest = untrack(() => match.seq);
	let line: MatchView[] = [];
	let playing = $state(false);
	let runId = 0;

	// What the events light up for a moment.
	let taker = $state('');
	let results = $state<RoundResult[] | null>(null);
	let note = $state('');
	let noteTimer: ReturnType<typeof setTimeout> | undefined;

	let error = $state('');
	let busy = $state(false);
	let sheet = $state<'' | 'help' | 'quit'>('');
	const open = (what: 'help' | 'quit') => {
		menu = false;
		sheet = what;
	};

	const pause = (n: number) => new Promise<void>((r) => setTimeout(r, reducedMotion ? n / 2 : n));

	function say(text: string) {
		note = text;
		clearTimeout(noteTimer);
		noteTimer = setTimeout(() => (note = ''), 3000);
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
		results = null;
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

	// The same pauses as the server allows for before a bot moves (ShowTime in game.go).
	async function play(next: MatchView, id: number) {
		for (const e of next.events) {
			const p = seat(e.player);
			switch (e.type) {
				case 'bet':
					shown.current = '';
					if (p) p.bet = e.bet ?? 0;
					if (e.auto) say(`O tempo de ${name(e.player).toLowerCase()} acabou: a mesa blefou ${e.bet}.`);
					sound('select');
					await pause(300);
					break;
				case 'play':
					shown.current = '';
					if (p) {
						p.play = e.card ?? null;
						p.cards = Math.max(0, p.cards - 1);
					}
					if (e.player === me) shown.hand = shown.hand.filter((c) => c !== e.card);
					if (e.auto) say(`O tempo de ${name(e.player).toLowerCase()} acabou: a mesa jogou por ${e.player === me ? 'você' : 'ele'}.`);
					sound('tap');
					haptic('tap');
					await pause(450);
					break;
				case 'turn':
					taker = e.player ?? '';
					say(e.player === me ? 'Você levou o turno!' : `${name(e.player)} levou o turno.`);
					sound(e.player === me ? 'win' : 'turn');
					if (e.player === me) haptic('success');
					await pause(1700);
					if (id !== runId) return;
					if (p) p.wins++;
					for (const s of shown.players) s.play = null;
					taker = '';
					break;
				case 'round':
					results = e.results ?? [];
					if (e.results?.find((r) => r.player === me)?.lost) {
						sound('lose');
						haptic('warning');
					}
					await pause(2600);
					if (id !== runId) return;
					results = null;
					break;
				case 'deal':
					sound('reveal');
					await pause(500);
					break;
				case 'over':
					sound(e.winners?.includes(me) ? 'fanfare' : 'lose');
					break;
			}
			if (id !== runId) return;
		}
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
	function at(i: number, n: number, r: number) {
		const a = (angle(i, n) * Math.PI) / 180;
		return `left: ${(50 + Math.cos(a) * r).toFixed(2)}%; top: ${(50 + Math.sin(a) * r).toFixed(2)}%`;
	}
	// A seat's cards face the middle of the table.
	const facing = (i: number, n: number) => angle(i, n) - 90;
	// Its name goes on the side away from the table: above for the far half, below for the near.
	const far = (i: number, n: number) => Math.sin((angle(i, n) * Math.PI) / 180) < -0.35;
	// A seat at the table's side: its tag slides toward the screen's edge, off the cards played.
	const side = (i: number, n: number) => {
		const c = Math.cos((angle(i, n) * Math.PI) / 180);
		return far(i, n) || Math.abs(c) < 0.8 ? '' : c < 0 ? 'left' : 'right';
	};

	// A phone or a wide screen: the original's two layouts, picked by the width at 800 px.
	let mobile = $state(typeof window !== 'undefined' && window.matchMedia('(max-width: 800px)').matches);
	let short = $state(typeof window !== 'undefined' && window.matchMedia('(max-height: 600px)').matches);
	$effect(() => {
		const w = window.matchMedia('(max-width: 800px)');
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
	let menu = $state(false);
	// Card sizes (1 is 75 by 100 px). What is on the table follows the table's own size, whatever
	// the screen, and a full table plays smaller cards so seven fit round the vira.
	let tableEl = $state<HTMLElement>();
	let tablePx = $state(280);
	$effect(() => {
		if (!tableEl) return;
		const watch = new ResizeObserver(() => (tablePx = tableEl?.offsetWidth || 280));
		watch.observe(tableEl);
		return () => watch.disconnect();
	});
	const crowd = $derived(seats.length >= 6);
	const handSize = $derived(mobile ? (short ? 0.6 : 0.8) : 1);
	const playedSize = $derived((tablePx * (crowd ? 0.145 : 0.17)) / 75);
	const viraSize = $derived((tablePx * (crowd ? 0.16 : 0.18)) / 75);
	const fanSize = $derived(Math.min(0.5, Math.max(0.24, (tablePx * 0.1) / 75)));
	// A fan turns with its seat, so it gets a square to turn in and never covers the name tag.
	const fanBox = $derived(Math.round(75 * fanSize * 2.9));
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
	const isManilha = (card: number | null) => card !== null && Math.floor(card / 4) === shown.manilha;
	const status = $derived(
		over ? 'Partida Encerrada' : shown.phase === 'bet' ? 'Aguardando Apostas de Blefe' : 'Aguardando Jogada'
	);
	// The table by place, for the end: the winners, then whoever lasted longest.
	const ranking = $derived(
		[...shown.players].sort((a, b) => Number(shown.winners.includes(b.id)) - Number(shown.winners.includes(a.id)) || b.out_round - a.out_round)
	);
	const iWon = $derived(shown.winners.includes(me));

	// ---- The timer ----

	// The server's clock, so a phone with the wrong time still counts down right.
	let skew = 0;
	$effect(() => {
		skew = Date.now() - Date.parse(match.now);
	});
	let tick = $state(Date.now());
	let calledAt = 0;
	const left = $derived(over ? 0 : Math.min(30, Math.max(0, Math.ceil((Date.parse(match.deadline) - (tick - skew)) / 1000))));
	const clock = setInterval(() => {
		tick = Date.now();
		callTime();
	}, 500);
	onDestroy(() => {
		clearInterval(clock);
		clearTimeout(noteTimer);
	});

	// When the time of whoever the table waits on runs out, someone has to tell the server,
	// which then bets or plays for them. Their own phone does it first; the others wait a
	// little longer each, in case that phone is gone.
	function callTime() {
		if (match.phase === 'over' || playing || !amPlayer) return;
		const late = tick - skew - Date.parse(match.deadline);
		const turnOf = match.players.findIndex((p) => p.id === me);
		const wait = match.current === me ? 0 : 1500 + turnOf * 700;
		if (late < wait || tick - calledAt < 2500) return;
		calledAt = tick;
		api.post<Room>(`/rooms/${room.code}/action`, { type: 'timeout' }).then(onroom, () => {});
	}

	// ---- Actions ----

	async function act(action: Record<string, unknown>) {
		if (busy) return;
		error = '';
		busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/action`, action));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}

	async function stop() {
		sheet = '';
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}
</script>

{#snippet items()}
	<li><button onclick={() => open('help')}><Icon name="book" size={22} /><span>Como jogar</span></button></li>
	<li>
		<button
			onclick={() => {
				menu = false;
				onchat();
			}}
		>
			<Icon name="chat" size={22} /><span>Chat{unread ? ` (${unread})` : ''}</span>
		</button>
	</li>
	<li class="divider" role="separator"></li>
	<li><button onclick={() => open('quit')}><Icon name="logout" size={22} /><span>Sair</span></button></li>
{/snippet}

<div class="t2" class:mobile class:desktop={!mobile} class:short class:crowd>
	{#if mobile}
		<div class="hdr">
			<div class="bar">
				<div class="brand">
					<span class="logoBox"><Logo size={26} /></span>
					<span class="brandText">Truco 2</span>
				</div>
				<button class="arrow" class:up={menu} onclick={() => (menu = !menu)} aria-label="Menu" aria-expanded={menu}>
					<svg width="24" height="24" viewBox="0 0 24 24" aria-hidden="true"><path d="M7 10l5 5 5-5" fill="none" stroke="#FE6B01" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" /></svg>
					{#if unread && !menu}<b class="unread">{unread}</b>{/if}
				</button>
			</div>
			{#if menu}<ul class="menu" transition:fade={{ duration: ms(120) }}>{@render items()}</ul>{/if}
		</div>
	{:else}
		<aside class="sidebar">
			<div class="sbHeader">
				<div class="titleRow">
					<span class="logoBox"><Logo size={26} /></span>
					<span class="sbTitle">Truco 2</span>
				</div>
				<p class="sbTitle sbSub">Hi {people[me]?.name ?? ''}</p>
			</div>
			<ul class="menu">{@render items()}</ul>
		</aside>
	{/if}

	<div class="match">
		<div class="room">
			<div class="heads">
				<h1>Sala Do Jogo</h1>
				<p class="status" role="status">{note || status}</p>
				{#if !over}
					<div class="chips">
						<span class="chip" class:hurry={left <= 5}>Timer <b>{left}</b></span>
						<span class="chip">Rodada <b>{shown.round}</b></span>
						<span class="chip">Turno <b>{Math.min(shown.turn, shown.turns)}/{shown.turns}</b></span>
						<span class="chip hot">Manilha <b>{ranks[shown.manilha]}</b></span>
					</div>
					<div class="time" aria-hidden="true"><i class:hurry={left <= 5} style="width: {(left / 30) * 100}%"></i></div>
				{/if}
			</div>

			{#if over}
				<section class="end" in:fly={{ y: 20, duration: ms(400) }}>
					<span in:scale={{ start: 0.4, duration: ms(500), easing: backOut }}><Logo size={84} /></span>
					<h2>
						{#if shown.winners.length > 1}
							Empate: {shown.winners.map((id) => name(id)).join(' e ')}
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
							<li class:first={shown.winners.includes(p.id)} in:fly={{ x: -16, duration: ms(260), delay: ms(150 + i * 80) }}>
								{#if people[p.id]}<Avatar user={people[p.id]} size={32} radius={16} />{/if}
								<span class="rname">{name(p.id)}</span>
								<span class="rnote">
									{#if shown.winners.includes(p.id)}
										{p.lives > 0 ? plural(p.lives, 'carta', 'cartas') : 'empatou'}
									{:else}
										saiu na rodada {p.out_round}
									{/if}
								</span>
							</li>
						{/each}
					</ol>
					{#if isHost}
						<button class="btn block" onclick={stop}>Jogar de novo</button>
					{:else}
						<p class="lead">Esperando o host começar outra partida.</p>
					{/if}
					<button class="btn ghost block" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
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
									style="{at(i, seats.length, 51)}; --tuck: {Math.round(75 * fanSize * 0.5)}px"
									onclick={() => onplayer?.(p.id)}
									aria-label="{name(p.id)}: {p.out ? 'fora da partida' : plural(p.cards, 'carta', 'cartas')}{p.bet !== null ? `, ${plural(p.bet, 'blefe', 'blefes')}` : ''}{p.wins ? `, ${plural(p.wins, 'vitória', 'vitórias')}` : ''}{shown.current === p.id ? ', é a vez' : ''}"
								>
									<!-- As many backs as the player holds, opened like a hand and facing the table. -->
									<span class="fan" style="width: {fanBox}px; height: {fanBox}px; transform: rotate({facing(i, seats.length)}deg)">
										{#each { length: p.cards } as _, k (k)}
											<span style={fan(k, p.cards)}><Card back scale={fanSize} /></span>
										{/each}
										{#if p.cards === 0}<span class="none"></span>{/if}
									</span>
									<span class="tag">
										<span class="who">
											{#if people[p.id]}<Avatar user={people[p.id]} size={mobile ? 16 : 22} radius={11} />{/if}
											<span class="nm">{name(p.id)}</span>
											{#if shown.current === p.id}<i class="dot" aria-hidden="true"></i>{/if}
										</span>
										{#if p.out}
											<span class="nums">fora</span>
										{:else if p.bet !== null}
											<span class="nums"><span>{plural(p.bet, 'blefe', 'blefes')}</span>{#if p.wins}<span>{plural(p.wins, 'vitória', 'vitórias')}</span>{/if}</span>
										{/if}
									</span>
								</button>
							{/if}
							{#if p.play !== null}
								<span
									class="played"
									class:took={taker === p.id}
									class:lost={taker && taker !== p.id}
									style="{at(i, seats.length, crowd ? 32 : 30)}; --turn: {facing(i, seats.length) * 0.08}deg"
									in:scale={{ start: 1.5, duration: ms(220) }}
								>
									<Card card={p.play} scale={playedSize} manilha={isManilha(p.play)} />
								</span>
							{/if}
						{/each}
						<span class="vira">
							<Card card={shown.vira} scale={viraSize} />
							<small>Vira</small>
						</span>

						{#if results}
							<div class="results" role="status" transition:fade={{ duration: ms(180) }}>
								<h3>Fim da rodada {shown.round}</h3>
								<ul>
									{#each results as r (r.player)}
										<li class:lost={r.lost}>
											<span class="rn">{name(r.player)}</span>
											<span>disse {r.bet}, fez {r.wins}</span>
											<b>{r.lost ? (r.lives === 0 ? 'fora' : 'perde 1 carta') : 'acertou'}</b>
										</li>
									{/each}
								</ul>
							</div>
						{/if}
					</div>
				</div>

				{#if amPlayer && mine}
					<section class="me" class:turn={myTurn} aria-label="Você">
						<p class="mine">
							{#if mine.out}
								Você está fora da partida.
							{:else}
								{#if people[me]}<Avatar user={people[me]} size={22} radius={11} />{/if}
								<b>{people[me]?.name ?? 'Você'}</b>
								{#if mine.bet !== null}<span>{plural(mine.bet, 'blefe', 'blefes')}</span>{/if}
								{#if mine.wins}<span>{plural(mine.wins, 'vitória', 'vitórias')}</span>{/if}
								{#if myTurn}<i class="dot" aria-hidden="true"></i>{/if}
							{/if}
						</p>
						<!-- Always there, so the table doesn't move when the bet buttons come and go. -->
						<div class="slot">
							{#if betting}
								<div class="bets" role="group" aria-label="Seu blefe: quantos turnos você vence?" in:fly={{ y: 10, duration: ms(200) }}>
									{#each shown.options as o (o)}
										<button class="btn" disabled={busy} onclick={() => act({ type: 'bet', bet: o })}>{o}</button>
									{/each}
								</div>
							{:else if canPlay}
								<p class="hint">Sua vez: escolha uma carta.</p>
							{:else if !mine.out && shown.current && shown.current !== me}
								<p class="hint dim">{shown.phase === 'bet' ? 'Blefe' : 'Vez'} de {name(shown.current)}.</p>
							{/if}
						</div>
						<ul class="hand" class:ready={canPlay}>
							{#each shown.hand as c (c)}
								<li animate:flip={{ duration: ms(200) }} out:fly={{ y: -40, duration: ms(200) }}>
									<button disabled={!canPlay} onclick={() => act({ type: 'play', card: c })} aria-label="Jogar {cardName(c)}{isManilha(c) ? ', manilha' : ''}">
										<Card card={c} scale={handSize} manilha={isManilha(c)} />
									</button>
								</li>
							{/each}
						</ul>
					</section>
				{/if}
			{/if}
			{#if error}<p class="error" role="alert">{error}</p>{/if}
		</div>

		{#if !mobile}
			<div class="chatContainer">
				<p class="chatTitle">Chat Do Jogo</p>
				<div class="chatFill"></div>
				<div class="inputContainer">
					<span class="field">{unread ? plural(unread, 'mensagem nova', 'mensagens novas') : 'Fale com a mesa'}</span>
					<button class="btn primary" onclick={onchat}>Abrir</button>
				</div>
			</div>
		{/if}
	</div>

	{#if sheet}
		<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && (sheet = '')} transition:fade={{ duration: ms(150) }}>
			<div class="sheet-card" role="dialog" aria-modal="true" aria-labelledby="t2-sheet-title" use:dialog={() => (sheet = '')} in:fly={{ y: 40, duration: ms(220) }}>
				{#if sheet === 'help'}
					<h2 id="t2-sheet-title">Como jogar</h2>
					<ol class="how">
						{#each howTo as step, i (i)}<li>{step}</li>{/each}
					</ol>
					<button class="btn block" onclick={() => (sheet = '')}>Entendi</button>
				{:else}
					<h2 id="t2-sheet-title">Sair da partida?</h2>
					{#if isHost}
						<p>Você é o host: encerrar a partida leva todo mundo de volta para o lobby, e ela não conta.</p>
						<button class="btn primary block" onclick={stop}>Encerrar a partida</button>
					{:else}
						<p>Só o host encerra a partida. Enquanto ela corre, a mesa joga por você quando o seu tempo acabar.</p>
					{/if}
					<button class="btn ghost block" onclick={() => (sheet = '')}>Voltar para a mesa</button>
				{/if}
			</div>
		</div>
	{/if}
</div>

<style>
	.t2 {
		--primary: #fe6b01;
		--glow: #db781c;
		--panel: #0f090c;
		--line: rgba(254, 107, 1, 0.35);
		font-family: 'Roboto', 'Helvetica', 'Arial', sans-serif;
		color: #fff;
		line-height: 1.4;
		/* The dark room: a warm light over the table, falling off to near black. */
		background: radial-gradient(120% 70% at 50% 42%, #2a1c14 0%, #17110f 45%, #0c0709 100%);
		min-height: 100dvh;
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
		width: 1.6rem;
		height: 1.6rem;
		padding: 0.35rem;
		border-radius: 10px;
		background-color: #dc8230;
	}

	/* ---- The menu: the phone's bar and the wide screen's sidebar ---- */
	.menu {
		list-style: none;
		margin: 0;
		padding: 8px 0;
	}
	.menu button {
		width: 100%;
		min-height: 48px;
		padding: 8px 16px;
		border: 0;
		background: none;
		display: flex;
		align-items: center;
		gap: 20px;
		font: inherit;
		font-size: 1rem;
		color: #a3a2a6;
		text-align: left;
	}
	.menu li:first-child button {
		color: var(--primary);
	}
	.menu .divider {
		height: 1px;
		margin: 8px 0;
		background: rgba(255, 255, 255, 0.12);
	}
	.hdr {
		position: sticky;
		top: 0;
		z-index: 20;
		background: #000;
		border-bottom: 1px solid var(--primary);
		padding-top: var(--safe-top);
	}
	.hdr .menu {
		position: absolute;
		left: 0;
		right: 0;
		background: #000;
		border-bottom: 1px solid var(--primary);
	}
	.bar {
		height: 3.5rem;
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding-inline: 1rem;
	}
	.brand {
		display: flex;
		align-items: center;
		gap: 0.75rem;
	}
	.brandText {
		font-size: 1.6rem;
		font-weight: bold;
		color: var(--primary);
	}
	.arrow {
		position: relative;
		width: 44px;
		height: 44px;
		border-radius: 50%;
		background: #000;
		border: 1px solid var(--primary);
		display: grid;
		place-items: center;
		padding: 0;
	}
	.arrow svg {
		transition: transform 0.2s ease;
	}
	.arrow.up svg {
		transform: rotate(180deg);
	}
	.unread {
		position: absolute;
		top: -4px;
		right: -4px;
		min-width: 18px;
		height: 18px;
		padding: 0 4px;
		box-sizing: border-box;
		border-radius: 9px;
		background: var(--primary);
		color: #fff;
		font-size: 11px;
		line-height: 18px;
	}
	.sidebar {
		min-width: 15rem;
		background-color: rgba(15, 9, 12, 0.56);
		border-right: 1px solid var(--line);
	}
	.sbHeader {
		display: flex;
		flex-direction: column;
		gap: 1rem;
		padding: 1rem;
	}
	.titleRow {
		display: flex;
		align-items: center;
		gap: 1rem;
	}
	.sbTitle {
		color: var(--primary);
		font-size: 24px;
		font-weight: 700;
	}
	.sbSub {
		font-size: 16px;
	}

	/* ---- The room: titles, the table, my side ---- */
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
		/* The table takes the height the rest leaves (--rest: the bar, the titles, the seats above
		   the table, my line, the bets and the hand), so the hand never falls off the screen. */
		--rest: 486px;
		--s: clamp(170px, calc(100dvh - var(--rest) - var(--safe-top) - var(--safe-bottom)), min(74vw, 440px));
		min-height: calc(100dvh - 3.5rem - var(--safe-top));
		padding: 12px 16px calc(12px + var(--safe-bottom));
		gap: 6px;
	}
	.mobile.short .room {
		--rest: 410px;
		padding-top: 8px;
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
		--s: clamp(240px, calc(100dvh - 500px), min(44vw, 600px));
		padding: 1.5rem 2rem;
		gap: 8px;
		height: 100dvh;
	}
	h1 {
		font-size: 1.7rem;
		font-weight: 800;
		line-height: 1.1;
		color: var(--primary);
	}
	.short h1 {
		font-size: 1.3rem;
	}
	.status {
		font-size: 1.05rem;
		font-weight: 700;
		min-height: 1.4em;
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		margin-top: 6px;
	}
	.chip {
		font-size: 0.8rem;
		padding: 3px 9px;
		border-radius: 999px;
		background: rgba(255, 255, 255, 0.08);
		border: 1px solid rgba(255, 255, 255, 0.12);
		color: #d6d2cf;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	.chip b {
		color: #fff;
	}
	.chip.hot {
		border-color: var(--primary);
		background: rgba(254, 107, 1, 0.14);
	}
	.chip.hot b {
		color: var(--primary);
	}
	.chip.hurry {
		border-color: #ff5a4a;
	}
	.chip.hurry b {
		color: #ff7a6c;
	}
	.time {
		height: 3px;
		margin-top: 8px;
		border-radius: 2px;
		background: rgba(255, 255, 255, 0.1);
		overflow: hidden;
	}
	.time i {
		display: block;
		height: 100%;
		border-radius: 2px;
		background: var(--primary);
		transition: width 0.5s linear;
	}
	.time i.hurry {
		background: #ff5a4a;
	}
	.stage {
		flex: 1;
		display: grid;
		place-items: center;
		padding: 70px 0 34px;
	}
	.short .stage {
		padding: 52px 0 24px;
	}
	.desktop .stage {
		padding: 78px 0 44px;
	}
	.table {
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
	.seat.out {
		opacity: 0.4;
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
	}
	.fan .none {
		width: 24px;
		height: 32px;
		border-radius: 4px;
		border: 1px dashed rgba(255, 255, 255, 0.35);
	}
	/* The tag hangs off the fan on the side away from the table: under it for the near seats,
	   over it for the far ones, and beside it for the side seats of a wide screen. */
	.tag {
		position: absolute;
		top: calc(100% - var(--tuck));
		left: 50%;
		transform: translateX(-50%);
		display: flex;
		flex-direction: column;
		align-items: center;
		padding: 3px 8px;
		border-radius: 10px;
		background: rgba(12, 7, 9, 0.82);
		border: 1px solid rgba(255, 255, 255, 0.12);
		font-size: 0.72rem;
		line-height: 1.25;
		white-space: nowrap;
	}
	.seat.far .tag {
		top: auto;
		bottom: calc(100% - var(--tuck));
	}
	/* At a full table on a phone the side seats sit level with the cards played: their tags
	   slide toward the screen's edge. */
	.mobile.crowd .seat.left .tag {
		transform: translateX(calc(-50% - 18px));
	}
	.mobile.crowd .seat.right .tag {
		transform: translateX(calc(-50% + 18px));
	}
	.mobile.crowd .tag {
		font-size: 0.66rem;
		padding: 2px 6px;
	}
	.mobile.crowd .nm {
		max-width: 58px;
	}
	.desktop .tag {
		font-size: 0.9rem;
		padding: 5px 12px;
	}
	.desktop .seat.left .tag,
	.desktop .seat.right .tag {
		top: 50%;
		transform: translateY(-50%);
	}
	.desktop .seat.left .tag {
		left: auto;
		right: calc(100% - var(--tuck));
	}
	.desktop .seat.right .tag {
		left: calc(100% - var(--tuck));
	}
	.who {
		display: flex;
		align-items: center;
		gap: 5px;
		font-weight: 700;
	}
	.nm {
		max-width: 76px;
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.desktop .nm {
		max-width: 130px;
	}
	.nums {
		color: #d6d2cf;
		display: flex;
		gap: 0.6em;
	}
	/* One under the other on a phone, so a tag near the screen's edge stays narrow. */
	.mobile .nums {
		flex-direction: column;
		align-items: center;
		gap: 0;
	}
	.seat.turn .tag {
		border-color: var(--primary);
		box-shadow: 0 0 10px var(--glow);
	}
	.dot {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: #ed6c02;
		display: inline-block;
		animation: t2-pulse 1.1s ease-in-out infinite;
	}
	@keyframes t2-pulse {
		50% {
			transform: scale(1.35);
		}
	}
	.played,
	.vira {
		position: absolute;
		line-height: 0;
	}
	.played {
		transform: translate(-50%, -50%) rotate(var(--turn, 0deg));
		z-index: 1;
		transition:
			transform 0.25s ease,
			opacity 0.25s ease,
			filter 0.25s ease;
	}
	.played.took {
		transform: translate(-50%, -50%) scale(1.2);
		z-index: 3;
		filter: drop-shadow(0 0 10px #fff);
	}
	.played.lost {
		opacity: 0.55;
	}
	.vira {
		left: 50%;
		top: 50%;
		transform: translate(-50%, -50%);
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 3px;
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

	/* ---- My side: who I am, the bets, my cards ---- */
	.me {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
	}
	.mine {
		display: flex;
		align-items: center;
		gap: 10px;
		font-size: 0.9rem;
		min-height: 22px;
	}
	.mine span {
		color: #d6d2cf;
	}
	.slot {
		min-height: 48px;
		display: grid;
		place-items: center;
	}
	.bets {
		display: flex;
		justify-content: center;
		gap: 8px;
	}
	.hint {
		font-size: 0.95rem;
		font-weight: 700;
		color: var(--primary);
	}
	.hint.dim {
		color: #a3a2a6;
		font-weight: 500;
	}
	.hand {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		justify-content: center;
		gap: 6px;
		min-height: 80px;
	}
	.short .hand {
		min-height: 60px;
	}
	.desktop .hand {
		gap: 10px;
		min-height: 100px;
	}
	.hand li {
		line-height: 0;
	}
	.hand button {
		padding: 0;
		border: 0;
		background: none;
		line-height: 0;
		border-radius: 6px;
		transition:
			transform 0.15s ease,
			filter 0.15s ease;
	}
	.hand button:disabled {
		filter: brightness(0.78);
	}
	.hand.ready button {
		transform: translateY(-6px);
	}
	.hand.ready button:active {
		transform: translateY(-14px);
	}
	.me.turn .hand.ready {
		filter: drop-shadow(0 0 12px rgba(254, 107, 1, 0.45));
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

	/* ---- The chat column of a wide screen ---- */
	.chatContainer {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 1rem;
		width: 17rem;
		box-sizing: border-box;
		padding-top: 1.5rem;
		border-left: 1px solid var(--line);
		background-color: rgba(15, 9, 12, 0.56);
		height: 100dvh;
	}
	.chatTitle {
		font-size: 1.5rem;
		font-weight: 600;
		color: var(--primary);
	}
	.chatFill {
		flex: 1;
	}
	.inputContainer {
		display: flex;
		align-items: center;
		gap: 0.75rem;
		padding: 1.25rem;
		width: 100%;
		box-sizing: border-box;
	}
	.field {
		flex: 1;
		min-height: 46px;
		border-radius: 10px;
		background: rgba(255, 255, 255, 0.07);
		display: flex;
		align-items: center;
		padding: 0 12px;
		font-size: 0.85rem;
		color: #a3a2a6;
		box-sizing: border-box;
	}

	/* ---- A round's result, the end, the sheets ---- */
	.results {
		position: absolute;
		left: 50%;
		top: 50%;
		transform: translate(-50%, -50%);
		z-index: 5;
		width: max(100%, 280px);
		max-width: 92vw;
		box-sizing: border-box;
		background: rgba(12, 7, 9, 0.96);
		border: 1px solid var(--primary);
		border-radius: 14px;
		padding: 12px 14px;
		box-shadow: 0 10px 30px rgba(0, 0, 0, 0.6);
	}
	.results h3 {
		margin-bottom: 6px;
		font-size: 1rem;
		font-weight: 700;
		color: var(--primary);
	}
	.results ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 4px;
		font-size: 0.85rem;
	}
	.results li {
		display: grid;
		grid-template-columns: 1fr auto auto;
		gap: 8px;
		align-items: baseline;
	}
	.rn {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		font-weight: 700;
	}
	.results b {
		color: #86dd8f;
	}
	.results li.lost b {
		color: #ff8a7a;
	}
	.error {
		text-align: center;
		color: #ff8a7a;
		font-weight: 700;
		font-size: 0.9rem;
	}
	.end {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 0.9rem;
		width: 100%;
		max-width: 420px;
		margin: 1.25rem auto 0;
	}
	.end h2 {
		font-size: 1.8rem;
		font-weight: 800;
		text-align: center;
	}
	.lead {
		text-align: center;
		color: #d6d2cf;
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
		background: rgba(254, 107, 1, 0.12);
	}
	.rname {
		flex: 1;
		font-weight: 700;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.rnote {
		font-size: 0.85rem;
		color: #d6d2cf;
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
		overflow-y: auto;
		box-sizing: border-box;
		background: #0c0709;
		border: 1px solid var(--primary);
		border-radius: 18px 18px 0 0;
		padding: 1.25rem 1.25rem calc(1.25rem + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 0.9rem;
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
		color: #d6d2cf;
	}
	.how {
		margin: 0;
		padding-left: 20px;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}

	@media (hover: hover) and (pointer: fine) {
		.hand.ready button:hover {
			transform: translateY(-14px);
		}
		.btn:hover:not(:disabled) {
			box-shadow:
				0 0 5px var(--glow),
				0 0 16px var(--glow);
		}
		.menu button:hover {
			color: #fff;
		}
		.seat:hover .tag {
			border-color: rgba(255, 255, 255, 0.4);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.dot {
			animation: none;
		}
	}
</style>
