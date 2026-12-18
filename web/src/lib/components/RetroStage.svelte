<script lang="ts">
	// The stage of a retrospective's reveal: one award at a time, full screen, on everyone's
	// phone at once. While the award is in suspense, faces spin in the frame under two
	// spotlights. When the host reveals it, the spin slows down over a drum roll until it lands
	// on the winner: a flash, the trophy, confetti and how the votes went. Only the host moves
	// it; the page refetches the retrospective on each poke of its socket and this follows.
	// Someone who opens the page on an award already revealed sees the winner without the spin.
	import { onDestroy, untrack } from 'svelte';
	import { api, ApiError, type PublicUser, type Retro, type RetroAward } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import { haptic, reducedMotion, sound } from '$lib/feel.svelte';
	import { nameList, votes } from '$lib/retro';
	import Avatar from './Avatar.svelte';
	import Confetti from './Confetti.svelte';
	import Icon from './Icon.svelte';

	let {
		retro,
		award,
		isHost,
		me,
		live = false,
		onrolled,
		onupdate,
		onstale,
		onhide
	}: {
		retro: Retro;
		/** The award on stage. */
		award: RetroAward;
		/** Only the host gets the controls. */
		isHost: boolean;
		/** My user id. */
		me: string;
		/**
		 * The award on stage was revealed while this page was open, and its spin hasn't been shown
		 * here yet: the stage opens on it (someone had put the stage aside) with the spin.
		 */
		live?: boolean;
		/** The spin for this award started here: it isn't owed any more. */
		onrolled?: (awardId: string) => void;
		/** The retrospective as the API answered a move. */
		onupdate: (r: Retro) => void;
		/** The reveal moved on elsewhere (a 409): fetch it again. */
		onstale: () => void;
		/** Someone who isn't the host puts the stage aside to look at the list. */
		onhide: () => void;
	} = $props();

	// How the spin slows down: the first face changes after FIRST ms and each one takes GROW
	// times longer than the one before, STEPS faces in all (about 3.2 s, the drum roll's length).
	const FIRST = 55;
	const GROW = 1.115;
	const STEPS = 19;
	const IDLE = 150; // the lazy spin of the suspense, ms per face

	type Phase = 'suspense' | 'rolling' | 'winner';
	let phase = $state<Phase>('suspense');
	/** The face in the frame while it spins. */
	let face = $state<PublicUser | null>(null);
	/** The winner just landed here, live (as opposed to a page opened on a revealed award). */
	let landed = $state(false);
	let flash = $state(false);
	let confetti = $state<Confetti>();

	// Plain values: the effect below runs when the award or its state changes, not on every
	// refetch that brings the same award in a new object.
	const awardId = $derived(award.id);
	const isRevealed = $derived(award.revealed);

	const winners = $derived(award.winners);
	const iWon = $derived(winners.some((u) => u.id === me));
	const top = $derived(award.results[0]?.votes ?? 0);
	const results = $derived(award.results.slice(0, 5));
	const more = $derived(award.results.length - results.length);
	const shown = $derived(retro.awards.filter((a) => a.revealed).length);
	const left = $derived(retro.awards.length - shown);
	const position = $derived(isRevealed ? shown : shown + 1);
	const hostName = $derived(retro.host.name.split(' ')[0]);

	// The frame's size follows the screen's height, so the whole stage fits a short phone.
	let slot = $state(140);
	function measure() {
		slot = Math.round(Math.min(176, Math.max(100, window.innerHeight * 0.2)));
	}
	measure();

	let timer: ReturnType<typeof setTimeout> | undefined;
	function stop() {
		clearTimeout(timer);
		timer = undefined;
	}

	/** Another face for the frame: never the one showing, nor `avoid`. */
	function another(avoid?: PublicUser | null): PublicUser | null {
		const pool = retro.members.filter((m) => m.id !== face?.id && m.id !== avoid?.id);
		const from = pool.length ? pool : retro.members;
		return from[Math.floor(Math.random() * from.length)] ?? null;
	}

	function idle() {
		stop();
		if (reducedMotion) {
			face = null;
			return;
		}
		const spin = () => {
			face = another();
			timer = setTimeout(spin, IDLE);
		};
		spin();
	}

	function land() {
		stop();
		const w = untrack(() => award.winners);
		face = w[0] ?? null;
		phase = 'winner';
		landed = true;
		if (w.length) {
			flash = true;
			setTimeout(() => (flash = false), 700);
			sound('fanfare');
			haptic('success');
			confetti?.burst(w.some((u) => u.id === me) ? 1.4 : 1);
		} else {
			sound('lose');
			haptic('thud');
		}
	}

	function roll() {
		stop();
		phase = 'rolling';
		onrolled?.(untrack(() => award.id));
		if (reducedMotion) return land();
		sound('drumroll');
		const target = untrack(() => award.winners[0]) ?? null;
		let delay = FIRST;
		let step = 0;
		const turn = () => {
			step++;
			if (step >= STEPS) return land();
			// The face right before the last is never the winner: the landing is always a change.
			face = another(step >= STEPS - 2 ? target : null);
			sound('tick');
			if (step > STEPS - 6) haptic('tap');
			delay *= GROW;
			timer = setTimeout(turn, delay);
		};
		turn();
	}

	// What was on stage the last time this ran (not reactive).
	let seen: { id: string; revealed: boolean } | null = null;
	$effect(() => {
		const id = awardId;
		const revealed = isRevealed;
		untrack(() => {
			const before = seen;
			if (before && before.id === id && before.revealed === revealed) return;
			seen = { id, revealed };
			flash = false;
			if (!revealed) {
				phase = 'suspense';
				landed = false;
				idle();
				if (before?.id !== id) {
					sound('reveal');
					haptic('select');
				}
			} else if ((before && before.id === id) || (!before && live)) {
				roll(); // revealed while I was looking, or while I had the stage aside
			} else {
				stop();
				landed = false;
				face = award.winners[0] ?? null;
				phase = 'winner';
			}
		});
	});

	// The page behind stays still while the stage is up.
	$effect(() => {
		const root = document.documentElement;
		const was = root.style.overflow;
		root.style.overflow = 'hidden';
		window.addEventListener('resize', measure);
		return () => {
			root.style.overflow = was;
			window.removeEventListener('resize', measure);
		};
	});

	onDestroy(stop);

	// ---- The host's controls ----

	let busy = $state(false);
	let error = $state('');

	async function move(action: 'show' | 'close') {
		if (busy) return;
		error = '';
		busy = true;
		try {
			onupdate(await api.post<Retro>(`/retrospectives/${retro.id}/reveal`, { action, award_id: award.id }));
		} catch (err) {
			// 409: the reveal already moved (a double tap, another phone): show where it is now.
			if (err instanceof ApiError && err.status === 409) onstale();
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}

	const lead = $derived.by(() => {
		if (phase !== 'winner') return 'E o prêmio vai para';
		if (!winners.length) return 'Ninguém votou neste prêmio';
		if (iWon) return winners.length > 1 ? 'Empate! Você levou junto com' : 'O prêmio é seu!';
		return winners.length > 1 ? 'Empate! O prêmio vai para' : 'O prêmio vai para';
	});
	const winnerName = $derived.by(() => {
		if (!iWon) return nameList(winners);
		const others = winners.filter((u) => u.id !== me);
		return others.length ? nameList(others) : 'Você';
	});
	const announce = $derived(
		phase !== 'winner'
			? ''
			: winners.length
				? `${award.title}: ${nameList(winners, me)}, com ${votes(top)} de ${award.votes}.`
				: `${award.title}: ninguém votou.`
	);
</script>

<div
	class="stage"
	class:suspense={phase === 'suspense'}
	class:rolling={phase === 'rolling'}
	class:winner={phase === 'winner'}
	class:empty={phase === 'winner' && !winners.length}
	class:landed
	role="dialog"
	aria-modal="true"
	aria-labelledby="stage-title"
	style="--slot: {slot}px"
	use:dialog={isHost ? undefined : onhide}
>
	<div class="lights" aria-hidden="true">
		<span class="beam left"></span>
		<span class="beam right"></span>
		<span class="floor"></span>
		{#each Array(14) as _, i (i)}
			<span class="spark" style="left: {(i * 37 + 11) % 100}%; top: {(i * 53 + 7) % 78}%; animation-delay: {(i * 0.37) % 3}s"></span>
		{/each}
	</div>

	<header class="bar">
		<span class="count"><Icon name="trophy" size={16} />Prêmio {position} de {retro.awards.length}</span>
		{#if !isHost}
			<button class="aside" onclick={onhide} aria-label="Ver a lista de prêmios"><Icon name="close" size={22} /></button>
		{/if}
	</header>

	<div class="body">
		{#key awardId}
			<h2 id="stage-title" class="title">{award.title}</h2>
		{/key}
		<p class="lead">
			{lead}{#if phase !== 'winner'}<span class="dots" aria-hidden="true"><i>.</i><i>.</i><i>.</i></span>{/if}
		</p>

		<div class="frame-wrap">
			{#if phase === 'winner' && winners.length}<span class="rays" aria-hidden="true"></span>{/if}
			{#if phase === 'winner' && winners.length > 1}
				<div class="tie">
					{#each winners.slice(0, 4) as u (u.id)}
						<span class="frame small"><Avatar user={u} size={Math.round(slot * 0.62)} radius={Math.round(slot * 0.31)} /></span>
					{/each}
					{#if winners.length > 4}<span class="extra">+{winners.length - 4}</span>{/if}
				</div>
			{:else}
				<div class="frame">
					{#if phase === 'winner' && !winners.length}
						<span class="nobody"><Icon name="trophy" size={Math.round(slot * 0.42)} /></span>
					{:else if face}
						{#key face.id}
							<span class="face"><Avatar user={face} size={slot} radius={Math.round(slot / 2)} /></span>
						{/key}
					{:else}
						<span class="unknown">?</span>
					{/if}
				</div>
			{/if}
			{#if phase === 'winner' && winners.length}
				<span class="cup" aria-hidden="true"><Icon name="trophy" size={Math.round(slot * 0.26)} /></span>
			{/if}
		</div>

		{#if phase === 'winner' && winners.length}
			<p class="name">{winnerName}</p>
			<p class="tally">{winners.length > 1 ? `${votes(top)} cada · ${award.votes} no total` : `${top} de ${votes(award.votes)}`}</p>
			{#if results.length > 1}
				<ol class="results" aria-label="Como foi a votação">
					{#each results as r, i (r.user.id)}
						<li class:top={r.votes === top} style="--i: {i}">
							<Avatar user={r.user} size={28} radius={14} />
							<span class="who">{r.user.id === me ? 'Você' : r.user.name}</span>
							<span class="track"><span class="fill" style="width: {(r.votes / top) * 100}%"></span></span>
							<span class="n">{r.votes}</span>
						</li>
					{/each}
				</ol>
				{#if more > 0}<p class="more">e mais {more} com voto</p>{/if}
			{/if}
		{:else if phase === 'winner'}
			<p class="name none">Fica para a próxima</p>
		{/if}
		<p class="sr-only" aria-live="assertive">{announce}</p>
	</div>

	<footer class="controls">
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#if isHost}
			{#if phase === 'suspense'}
				<button class="btn gold big" onclick={() => move('show')} disabled={busy}><Icon name="star" size={20} />Revelar</button>
				<button class="btn btn-ghost" onclick={() => move('close')} disabled={busy}>Escolher outro prêmio</button>
			{:else if phase === 'rolling'}
				<button class="btn gold big" disabled>Revelando…</button>
			{:else}
				<button class="btn btn-primary big" onclick={() => move('close')} disabled={busy}>
					{#if left > 0}Próximo prêmio<Icon name="next" size={20} />{:else}<Icon name="check" size={20} />Encerrar a premiação{/if}
				</button>
				<p class="wait">{left > 0 ? `${left === 1 ? 'Falta' : 'Faltam'} ${left}` : 'Foi o último prêmio'}</p>
			{/if}
		{:else if phase === 'winner'}
			<p class="wait">{left > 0 ? `${hostName} escolhe o próximo prêmio` : 'Foi o último prêmio'}</p>
			<button class="btn btn-ghost" onclick={onhide}>Ver a lista</button>
		{:else}
			<p class="wait"><span class="live" aria-hidden="true"></span>{phase === 'rolling' ? 'Revelando…' : `${hostName} vai revelar a qualquer momento`}</p>
		{/if}
	</footer>

	{#if flash}<span class="flash" aria-hidden="true"></span>{/if}
</div>

<Confetti bind:this={confetti} />

<style>
	.stage {
		--gold-1: #fff3c4;
		--gold-2: #e3b341;
		--gold-3: #a8791c;
		position: fixed;
		inset: 0;
		z-index: 60;
		display: flex;
		flex-direction: column;
		overflow: hidden auto;
		overscroll-behavior: contain;
		background:
			radial-gradient(90% 55% at 50% 42%, rgba(227, 179, 65, 0.16), transparent 70%),
			radial-gradient(120% 60% at 50% 110%, rgba(229, 56, 59, 0.16), transparent 70%), #0a0a0c;
		color: #fff;
		padding: calc(8px + var(--safe-top)) 16px calc(16px + var(--safe-bottom));
		animation: stage-in 0.45s ease-out;
	}
	.stage:focus {
		outline: none;
	}
	p {
		margin: 0;
	}

	/* ---- Lights ---- */
	.lights {
		position: absolute;
		inset: 0;
		overflow: hidden;
		pointer-events: none;
	}
	.beam {
		position: absolute;
		top: -12%;
		width: 70%;
		height: 125%;
		background: linear-gradient(to bottom, rgba(255, 240, 200, 0.26), rgba(255, 240, 200, 0.06) 60%, transparent 85%);
		clip-path: polygon(46% 0, 54% 0, 100% 100%, 0 100%);
		transform-origin: 50% 0;
		filter: blur(10px);
		mix-blend-mode: screen;
		transition: opacity 0.6s ease;
	}
	.beam.left {
		left: -22%;
		animation: sweep-left 5.5s ease-in-out infinite alternate;
	}
	.beam.right {
		right: -22%;
		animation: sweep-right 6.5s ease-in-out infinite alternate;
	}
	.rolling .beam.left {
		animation-duration: 0.9s;
	}
	.rolling .beam.right {
		animation-duration: 1.1s;
	}
	/* The winner is in: both lights come to rest on the frame. */
	.winner .beam.left {
		animation: none;
		transform: rotate(-24deg);
		transition:
			transform 0.5s cubic-bezier(0.2, 0.9, 0.2, 1),
			opacity 0.6s ease;
	}
	.winner .beam.right {
		animation: none;
		transform: rotate(24deg);
		transition:
			transform 0.5s cubic-bezier(0.2, 0.9, 0.2, 1),
			opacity 0.6s ease;
	}
	.empty .beam {
		opacity: 0.25;
	}
	.floor {
		position: absolute;
		left: 50%;
		bottom: -18%;
		width: 140%;
		height: 46%;
		transform: translateX(-50%);
		background: radial-gradient(closest-side, rgba(227, 179, 65, 0.2), transparent);
	}
	.spark {
		position: absolute;
		width: 3px;
		height: 3px;
		border-radius: 50%;
		background: var(--gold-1);
		box-shadow: 0 0 8px 1px rgba(255, 243, 196, 0.7);
		opacity: 0;
		animation: twinkle 3s ease-in-out infinite;
	}

	/* ---- Top ---- */
	.bar {
		position: relative;
		height: 44px;
		flex-shrink: 0;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.count {
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 12px;
		font-weight: 700;
		letter-spacing: 1.5px;
		text-transform: uppercase;
		color: var(--gold-2);
	}
	.aside {
		width: 44px;
		height: 44px;
		margin-right: -10px;
		border: none;
		background: none;
		color: var(--muted);
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}

	/* ---- Middle ---- */
	.body {
		position: relative;
		flex: 1;
		width: 100%;
		max-width: 520px;
		margin: 0 auto;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 10px;
		text-align: center;
		padding: 4px 0 12px;
	}
	.title {
		margin: 0;
		font-family: var(--display);
		font-weight: 400;
		font-size: clamp(34px, 9.5vw, 60px);
		letter-spacing: 1.5px;
		line-height: 0.98;
		overflow-wrap: anywhere;
		background: linear-gradient(180deg, var(--gold-1), var(--gold-2) 55%, var(--gold-3));
		-webkit-background-clip: text;
		background-clip: text;
		color: transparent;
		filter: drop-shadow(0 2px 14px rgba(227, 179, 65, 0.35));
		animation: title-in 0.7s cubic-bezier(0.2, 0.9, 0.2, 1) both;
	}
	.lead {
		font-size: 15px;
		letter-spacing: 0.5px;
		color: var(--text-2);
		min-height: 22px;
	}
	.winner .lead {
		animation: rise 0.4s ease-out both;
	}
	.dots i {
		font-style: normal;
		animation: dot 1.2s ease-in-out infinite;
	}
	.dots i:nth-child(2) {
		animation-delay: 0.2s;
	}
	.dots i:nth-child(3) {
		animation-delay: 0.4s;
	}

	.frame-wrap {
		position: relative;
		margin: 6px 0 2px;
		min-height: var(--slot);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.frame {
		position: relative;
		width: var(--slot);
		height: var(--slot);
		border-radius: 50%;
		overflow: hidden;
		background: #17171a;
		box-shadow:
			0 0 0 4px var(--gold-2),
			0 0 0 9px rgba(227, 179, 65, 0.18),
			0 0 46px rgba(227, 179, 65, 0.45);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.suspense .frame {
		animation: heartbeat 1.5s ease-in-out infinite;
	}
	.rolling .frame {
		animation: rattle 0.16s linear infinite;
	}
	.landed .frame,
	.landed .tie {
		animation: land 0.75s cubic-bezier(0.2, 1.4, 0.3, 1) both;
	}
	.face {
		display: flex;
		animation: face-in 0.11s ease-out;
	}
	/* Spinning: the faces are a blur until the spin slows down and lands. */
	.suspense .face,
	.rolling .face {
		filter: blur(1.5px) saturate(0.75) brightness(0.8);
	}
	.unknown {
		font-family: var(--display);
		font-size: calc(var(--slot) * 0.6);
		line-height: 1;
		color: var(--gold-2);
	}
	.nobody {
		display: flex;
		color: var(--line-strong);
	}
	.empty .frame {
		box-shadow:
			0 0 0 4px var(--line-strong),
			0 0 0 9px rgba(255, 255, 255, 0.04);
	}
	.tie {
		display: flex;
		align-items: center;
		justify-content: center;
		flex-wrap: wrap;
		gap: 14px;
	}
	.frame.small {
		width: calc(var(--slot) * 0.62);
		height: calc(var(--slot) * 0.62);
	}
	.extra {
		font-family: var(--display);
		font-size: 28px;
		color: var(--gold-2);
	}
	.rays {
		position: absolute;
		left: 50%;
		top: 50%;
		width: calc(var(--slot) * 3.4);
		height: calc(var(--slot) * 3.4);
		margin: calc(var(--slot) * -1.7) 0 0 calc(var(--slot) * -1.7);
		border-radius: 50%;
		background: repeating-conic-gradient(from 0deg, rgba(227, 179, 65, 0.3) 0 7deg, transparent 7deg 20deg);
		-webkit-mask-image: radial-gradient(circle, #000 18%, transparent 68%);
		mask-image: radial-gradient(circle, #000 18%, transparent 68%);
		animation:
			rays-in 0.9s ease-out both,
			spin 22s linear infinite;
		pointer-events: none;
	}
	.cup {
		position: absolute;
		left: 50%;
		top: 100%;
		width: calc(var(--slot) * 0.42);
		height: calc(var(--slot) * 0.42);
		margin: calc(var(--slot) * -0.3) 0 0 calc(var(--slot) * 0.22);
		border-radius: 50%;
		background: linear-gradient(160deg, var(--gold-1), var(--gold-2) 50%, var(--gold-3));
		color: #2a1c02;
		display: flex;
		align-items: center;
		justify-content: center;
		box-shadow: 0 4px 14px rgba(0, 0, 0, 0.5);
		animation: cup-in 0.7s cubic-bezier(0.3, 1.5, 0.4, 1) 0.35s both;
	}
	.name {
		font-family: var(--display);
		font-size: clamp(34px, 10vw, 56px);
		letter-spacing: 1px;
		line-height: 1;
		overflow-wrap: anywhere;
		margin-top: 8px;
		animation: rise 0.5s cubic-bezier(0.2, 0.9, 0.2, 1) 0.2s both;
	}
	.name.none {
		color: var(--muted);
		font-size: 28px;
	}
	.tally {
		font-size: 14px;
		font-weight: 600;
		color: var(--gold-2);
		animation: rise 0.5s ease-out 0.4s both;
	}
	.results {
		list-style: none;
		width: 100%;
		max-width: 360px;
		margin: 8px 0 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.results li {
		display: grid;
		grid-template-columns: 28px minmax(0, 0.9fr) minmax(0, 1.1fr) 22px;
		align-items: center;
		gap: 8px;
		font-size: 14px;
		text-align: left;
		animation: rise 0.45s ease-out both;
		animation-delay: calc(0.6s + var(--i) * 0.12s);
	}
	.who {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		color: var(--text-2);
	}
	.top .who {
		color: #fff;
		font-weight: 700;
	}
	.track {
		height: 8px;
		border-radius: 4px;
		background: rgba(255, 255, 255, 0.09);
		overflow: hidden;
	}
	.fill {
		display: block;
		height: 100%;
		border-radius: 4px;
		background: var(--line-strong);
		transform-origin: 0 50%;
		animation: grow 0.7s cubic-bezier(0.2, 0.9, 0.2, 1) both;
		animation-delay: calc(0.75s + var(--i) * 0.12s);
	}
	.top .fill {
		background: linear-gradient(90deg, var(--gold-3), var(--gold-2), var(--gold-1));
	}
	.n {
		font-weight: 700;
		font-variant-numeric: tabular-nums;
		text-align: right;
	}
	.more {
		font-size: 12px;
		color: var(--muted);
	}

	/* ---- Bottom ---- */
	.controls {
		position: relative;
		flex-shrink: 0;
		width: 100%;
		max-width: 520px;
		margin: 0 auto;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.controls .btn {
		width: 100%;
	}
	.big {
		height: 56px;
		font-size: 18px;
	}
	.gold {
		background: linear-gradient(180deg, var(--gold-1), var(--gold-2) 60%, #c9962a);
		color: #2a1c02;
		box-shadow: 0 0 26px rgba(227, 179, 65, 0.35);
	}
	.suspense .gold {
		animation: glow 1.8s ease-in-out infinite;
	}
	.wait {
		min-height: 24px;
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		font-size: 14px;
		color: var(--muted);
		text-align: center;
	}
	.live {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: var(--brand);
		animation: blink 1.2s ease-in-out infinite;
	}
	.flash {
		position: absolute;
		inset: 0;
		background: radial-gradient(circle at 50% 45%, #fff, rgba(255, 243, 196, 0.85) 30%, rgba(255, 243, 196, 0) 70%);
		pointer-events: none;
		animation: flash 0.7s ease-out both;
	}

	@keyframes stage-in {
		from {
			opacity: 0;
			transform: scale(1.04);
		}
	}
	@keyframes title-in {
		from {
			opacity: 0;
			letter-spacing: 14px;
			transform: translateY(-12px);
		}
	}
	@keyframes rise {
		from {
			opacity: 0;
			transform: translateY(16px);
		}
	}
	@keyframes sweep-left {
		from {
			transform: rotate(-34deg);
		}
		to {
			transform: rotate(6deg);
		}
	}
	@keyframes sweep-right {
		from {
			transform: rotate(34deg);
		}
		to {
			transform: rotate(-6deg);
		}
	}
	@keyframes twinkle {
		0%,
		100% {
			opacity: 0;
			transform: scale(0.4);
		}
		50% {
			opacity: 0.9;
			transform: scale(1);
		}
	}
	@keyframes dot {
		0%,
		100% {
			opacity: 0.2;
		}
		40% {
			opacity: 1;
		}
	}
	@keyframes heartbeat {
		0%,
		100% {
			transform: scale(1);
		}
		12% {
			transform: scale(1.05);
		}
		24% {
			transform: scale(1);
		}
		36% {
			transform: scale(1.035);
		}
		48% {
			transform: scale(1);
		}
	}
	@keyframes rattle {
		0%,
		100% {
			transform: translate(0, 0) rotate(0);
		}
		25% {
			transform: translate(-1.5px, 1px) rotate(-0.6deg);
		}
		75% {
			transform: translate(1.5px, -1px) rotate(0.6deg);
		}
	}
	@keyframes face-in {
		from {
			transform: translateY(-22%);
			opacity: 0.3;
		}
	}
	@keyframes land {
		0% {
			transform: scale(1.5);
		}
		55% {
			transform: scale(0.94);
		}
		100% {
			transform: scale(1);
		}
	}
	@keyframes rays-in {
		from {
			opacity: 0;
			scale: 0.4;
		}
	}
	@keyframes spin {
		to {
			rotate: 360deg;
		}
	}
	@keyframes cup-in {
		from {
			opacity: 0;
			transform: translateY(-90px) rotate(-40deg) scale(0.4);
		}
	}
	@keyframes grow {
		from {
			transform: scaleX(0);
		}
	}
	@keyframes glow {
		0%,
		100% {
			box-shadow: 0 0 18px rgba(227, 179, 65, 0.3);
		}
		50% {
			box-shadow: 0 0 34px rgba(227, 179, 65, 0.65);
		}
	}
	@keyframes blink {
		50% {
			opacity: 0.25;
		}
	}
	@keyframes flash {
		from {
			opacity: 0.95;
		}
		to {
			opacity: 0;
		}
	}

	/* A short phone (an iPhone SE in Safari): tighter, so the button stays on screen. */
	@media (max-height: 600px) {
		.body {
			gap: 6px;
			padding-bottom: 8px;
		}
		.results li:nth-child(n + 4),
		.more {
			display: none;
		}
		.big {
			height: 52px;
		}
	}
	@media (min-width: 900px) {
		.stage {
			padding: 24px 32px 32px;
		}
		/* Two spotlights, not two walls of light: on a wide screen they keep a beam's width and
		   hang close enough to the middle to meet on the frame. */
		.beam {
			width: 520px;
		}
		.beam.left {
			left: calc(50% - 460px);
		}
		.beam.right {
			right: calc(50% - 460px);
		}
		.controls {
			max-width: 420px;
		}
	}
	@media (hover: hover) and (pointer: fine) {
		.aside:hover {
			color: #fff;
		}
		.gold:not(:disabled):hover {
			filter: brightness(1.08);
		}
	}
</style>
