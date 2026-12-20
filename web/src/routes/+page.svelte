<script lang="ts">
	import { onMount, untrack } from 'svelte';
	import { api, ApiError, type RetroSummary, type RoomSummary, type SecretSantaSummary } from '$lib/api';
	import { createRoom, gameList } from '$lib/games';
	import { session } from '$lib/session.svelte';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import UpdateCard from '$lib/components/UpdateCard.svelte';
	import Logo from '$lib/components/Logo.svelte';
	import RoomCard from '$lib/components/RoomCard.svelte';
	import Contributors from '$lib/components/Contributors.svelte';
	import { inbox, refreshInbox } from '$lib/inbox.svelte';
	import { goto } from '$app/navigation';
	import { reducedMotion } from '$lib/feel.svelte';
	import { nextGroup, numericDay, people, statusLine } from '$lib/secret-santa';
	import { currentRetro, retroStatusLine } from '$lib/retro';
	import RecentMatches from '$lib/components/RecentMatches.svelte';
	import UnlockToast from '$lib/components/UnlockToast.svelte';
	import { MAINTENANCE_MSG, maintenance, refreshMaintenance } from '$lib/maintenance.svelte';
	import { openTab } from '$lib/tabs';

	// The billboard is a carousel of every game. It starts on a different game each day,
	// moves on by itself every few seconds, and stops moving once someone swipes it. It waits
	// while the mouse is over it or focus is in it: a slide moving away would take the focus
	// (and the button about to be clicked) with it.
	const start = Math.floor(Date.now() / 86_400_000) % Math.max(gameList.length, 1);
	let current = $state(start);
	let track = $state<HTMLElement>();
	let billboard = $state<HTMLElement>();
	let touched = false;
	let hovered = false;
	const AUTOPLAY_MS = 6000;
	const waiting = () => touched || hovered || document.hidden || !!billboard?.contains(document.activeElement);

	function go(i: number, smooth = true) {
		if (!track) return;
		const next = (i + gameList.length) % gameList.length;
		current = next;
		track.scrollTo({ left: next * track.clientWidth, behavior: smooth && !reducedMotion ? 'smooth' : 'auto' });
	}

	function onScroll() {
		if (!track) return;
		current = Math.round(track.scrollLeft / track.clientWidth);
	}

	// The dots are one stop for the keyboard (the current game's); the arrow keys move along.
	let dots = $state<HTMLButtonElement[]>([]);
	function onDotKey(e: KeyboardEvent) {
		const last = gameList.length - 1;
		const to =
			e.key === 'ArrowRight' ? (current + 1) % gameList.length
			: e.key === 'ArrowLeft' ? (current + last) % gameList.length
			: e.key === 'Home' ? 0
			: e.key === 'End' ? last
			: -1;
		if (to < 0) return;
		e.preventDefault();
		touched = true;
		go(to);
		dots[to]?.focus();
	}

	// A swipe (or a wheel) means someone is looking: stop the autoplay.
	$effect(() => {
		const el = track;
		if (!el) return;
		const stop = () => (touched = true);
		el.addEventListener('pointerdown', stop, { passive: true });
		el.addEventListener('wheel', stop, { passive: true });
		return () => {
			el.removeEventListener('pointerdown', stop);
			el.removeEventListener('wheel', stop);
		};
	});

	// Runs once the track exists; untrack keeps it from re-running (and jumping back to the
	// first slide) every time the current slide changes.
	$effect(() => {
		if (!track) return;
		untrack(() => go(start, false));
		if (gameList.length < 2) return;
		const t = setInterval(() => {
			if (!waiting()) go(untrack(() => current) + 1);
		}, AUTOPLAY_MS);
		return () => clearInterval(t);
	});

	// On a desktop screen the billboard puts the art beside the text, with a bigger title.
	let width = $state(0);
	const desktop = $derived(width >= 900);

	let rooms = $state<RoomSummary[]>([]);
	let error = $state('');
	let creating = $state('');

	// Secret Santa: the next exchange's status on its card.
	let santas = $state<SecretSantaSummary[]>([]);
	const upcoming = $derived(nextGroup(santas));
	// Retrospectives: the one going on, on its card.
	let retros = $state<RetroSummary[]>([]);
	const retroNow = $derived(currentRetro(retros));
	const loadSantas = async () => {
		api
			.get<RetroSummary[]>('/retrospectives')
			.then((r) => (retros = r))
			.catch(() => {});
		santas = await api.get<SecretSantaSummary[]>('/secret-santas').catch(() => santas);
	};

	onMount(async () => {
		loadSantas();
		rooms = await api.get<RoomSummary[]>('/rooms').catch(() => []);
	});

	// A draw or a new member pokes the inbox: the card's status may have changed.
	let seenVersion = inbox.version;
	$effect(() => {
		const v = inbox.version;
		if (v !== seenVersion) {
			seenVersion = v;
			untrack(loadSantas);
		}
	});

	async function decline(id: string) {
		await api.post(`/invites/${id}/decline`).catch(() => {});
		await refreshInbox();
	}

	async function declineRetro(id: string) {
		await api.post(`/retrospective-invites/${id}/decline`).catch(() => {});
		refreshInbox();
	}

	async function declineSanta(id: string) {
		await api.post(`/secret-santa-invites/${id}/decline`).catch(() => {});
		await refreshInbox();
	}

	async function create(id: string) {
		error = '';
		creating = id;
		try {
			if (!(await createRoom(id))) creating = '';
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			creating = '';
			// Put in maintenance since the page loaded: its slide says so now.
			if (err instanceof ApiError && err.message === MAINTENANCE_MSG) refreshMaintenance();
		}
	}
</script>

<svelte:head><title>Games Night</title></svelte:head>
<svelte:window bind:innerWidth={width} />

<main class="page wide home">
	<header>
		<Logo />
		{#if session.me}
			<a href="/perfil" aria-label="Seu perfil" onclick={(e) => openTab(e, '/perfil')}><Avatar user={session.me} size={32} /></a>
		{/if}
	</header>

	<UpdateCard />

	{#if inbox.invites.length || inbox.santaInvites.length || inbox.retroInvites.length}
		<section class="invites" aria-label="Convites">
			{#each inbox.invites as inv (inv.id)}
				<div class="invite">
					<Avatar user={inv.from} size={44} />
					<span class="invite-text">
						<strong>{inv.from.name} te chamou para {inv.game.name}</strong>
						<span class="muted">Sala {inv.code} · {inv.players} {inv.players === 1 ? 'pessoa' : 'pessoas'}</span>
					</span>
					<span class="invite-actions">
						<button class="btn btn-ghost small" onclick={() => decline(inv.id)} aria-label="Recusar convite de {inv.from.name}">
							<Icon name="close" size={18} />
						</button>
						<button class="btn btn-primary small" onclick={() => goto(`/sala/${inv.code}`)}>Entrar</button>
					</span>
				</div>
			{/each}
			{#each inbox.santaInvites as inv (inv.id)}
				<div class="invite">
					<Avatar user={inv.from} size={44} />
					<span class="invite-text">
						<strong>{inv.from.name} te chamou para o amigo oculto {inv.name}</strong>
						<span class="muted">Troca em {numericDay(inv.exchange_on)} · {people(inv.members)}</span>
					</span>
					<span class="invite-actions">
						<button
							class="btn btn-ghost small"
							onclick={() => declineSanta(inv.id)}
							aria-label="Recusar convite de {inv.from.name} para o amigo oculto {inv.name}"
						>
							<Icon name="close" size={18} />
						</button>
						<button class="btn btn-primary small" onclick={() => goto(`/amigo-oculto/${inv.secret_santa_id}`)}>Ver</button>
					</span>
				</div>
			{/each}
			{#each inbox.retroInvites as inv (inv.id)}
				<div class="invite">
					<Avatar user={inv.from} size={44} />
					<span class="invite-text">
						<strong>{inv.from.name} te chamou para a retrospectiva {inv.name}</strong>
						<span class="muted">Crie prêmios e vote · {people(inv.members)}</span>
					</span>
					<span class="invite-actions">
						<button
							class="btn btn-ghost small"
							onclick={() => declineRetro(inv.id)}
							aria-label="Recusar convite de {inv.from.name} para a retrospectiva {inv.name}"
						>
							<Icon name="close" size={18} />
						</button>
						<button class="btn btn-primary small" onclick={() => goto(`/retrospectivas/${inv.retro_id}`)}>Ver</button>
					</span>
				</div>
			{/each}
		</section>
	{/if}

	{#if rooms.length}
		<!-- One room at a time: the one you're in, to go back to or leave. Several only for people
		     who joined them before the rule. -->
		<section class="row" aria-labelledby="your-room">
			<h2 class="row-title" id="your-room">{rooms.length > 1 ? 'Suas salas' : 'Sua sala'}</h2>
			{#if rooms.length > 1}
				<p class="muted note">Agora é uma sala por vez. Saia das que você não vai usar.</p>
			{/if}
			<div class="room-list">
				{#each rooms as room (room.code)}
					<RoomCard {room} onleft={(code) => (rooms = rooms.filter((r) => r.code !== code))} />
				{/each}
			</div>
		</section>
	{/if}

	{#if gameList.length}
		<section
			class="billboard"
			aria-roledescription="carrossel"
			aria-label="Jogos em destaque"
			bind:this={billboard}
			onpointerenter={(e) => (hovered = e.pointerType === 'mouse')}
			onpointerleave={() => (hovered = false)}
		>
			<div class="stage">
				<div
					class="track"
					bind:this={track}
					onscroll={onScroll}
				>
					{#each gameList as g, i (g.info.id)}
						<div
							class="slide"
							id="slide-{g.info.id}"
							role={gameList.length > 1 ? 'tabpanel' : 'group'}
							aria-roledescription="slide"
							aria-label="{i + 1} de {gameList.length}: {g.info.name}"
							inert={i !== current}
						>
							<a href="/jogos/{g.info.id}" aria-label="Ver o {g.info.name}" class="art"><g.KeyArt /></a>
							<div class="info">
								<span class="bb-title"><g.Title size={desktop ? 72 : undefined} /></span>
								<span class="tags">{g.info.tags} · {g.info.players}</span>
								<p class="synopsis">{g.info.synopsis}</p>
								<div class="actions">
									{#if maintenance.games[g.info.id]}
										<!-- Listed, but nobody can open a table for it until an admin puts it back. -->
										<button class="btn btn-maint" disabled aria-describedby="maint-{g.info.id}">
											<Icon name="wrench" size={18} />Em manutenção
										</button>
										<span class="sr-only" id="maint-{g.info.id}">Não dá para criar sala deste jogo agora. Tente de novo mais tarde.</span>
									{:else}
										<button class="btn btn-primary" onclick={() => create(g.info.id)} disabled={!!creating}>
											<Icon name="play" size={18} />{creating === g.info.id ? 'Criando…' : 'Criar sala'}
										</button>
									{/if}
									<a class="btn btn-secondary" href="/codigo"><Icon name="plus" size={18} />Código</a>
								</div>
							</div>
						</div>
					{/each}
				</div>
				{#if gameList.length > 1}
					<button
						class="arrow prev"
						aria-label="Jogo anterior"
						onclick={() => {
							touched = true;
							go(current - 1);
						}}><Icon name="back" size={26} /></button
					>
					<button
						class="arrow next"
						aria-label="Próximo jogo"
						onclick={() => {
							touched = true;
							go(current + 1);
						}}><Icon name="next" size={26} /></button
					>
				{/if}
			</div>
			{#if gameList.length > 1}
				<div class="dots" role="tablist" aria-label="Escolher o jogo">
					{#each gameList as g, i (g.info.id)}
						<button
							bind:this={dots[i]}
							class="dot"
							class:on={i === current}
							role="tab"
							aria-label={g.info.name}
							aria-selected={i === current}
							aria-controls="slide-{g.info.id}"
							tabindex={i === current ? 0 : -1}
							onkeydown={onDotKey}
							onclick={() => {
								touched = true;
								go(i);
							}}
						></button>
					{/each}
				</div>
			{/if}
			{#if error}<p class="error" role="alert">{error}</p>{/if}
		</section>
	{/if}

	<a class="santa" href="/amigo-oculto">
		<span class="santa-icon" aria-hidden="true"><Icon name="gift" size={24} /></span>
		<span class="santa-text">
			<strong>Amigo oculto</strong>
			{#if upcoming}
				<span class="muted">{upcoming.name} · {statusLine(upcoming)}</span>
			{:else}
				<span class="muted">Sorteie com os amigos e guarde as fotos da troca</span>
			{/if}
		</span>
		<Icon name="next" size={18} />
	</a>

	<a class="santa retro" href={retroNow ? `/retrospectivas/${retroNow.id}` : '/retrospectivas'}>
		<span class="santa-icon" aria-hidden="true"><Icon name="trophy" size={24} /></span>
		<span class="santa-text">
			<strong>Retrospectivas</strong>
			{#if retroNow}
				<span class="muted">{retroNow.name} · {retroStatusLine(retroNow)}</span>
			{:else}
				<span class="muted">Criem prêmios, votem e revelem quem levou cada um</span>
			{/if}
		</span>
		<Icon name="next" size={18} />
	</a>

	<RecentMatches />

	<section class="row">
		<h2 class="row-title">Jogos</h2>
		<div class="scroller posters">
			{#each gameList as g (g.info.id)}
				<a class="poster" href="/jogos/{g.info.id}">
					<span class="poster-art"
						><g.KeyArt height={200} /><span class="poster-title"><g.Title size={30} /></span>{#if maintenance.games[g.info.id]}<span class="maint-badge"
								><Icon name="wrench" size={12} />Em manutenção</span
							>{/if}</span
					>
					<span class="poster-caption">{g.info.tagline}</span>
				</a>
			{/each}
			<div class="poster soon" aria-label="Próximo jogo em breve">
				<span class="poster-art">EM BREVE</span>
				<span class="poster-caption">Próximo jogo</span>
			</div>
		</div>
	</section>

	<Contributors />

	<a class="talk" href="/feedback">
		<span class="talk-icons" aria-hidden="true"><Icon name="bug" size={20} /><Icon name="bulb" size={20} /></span>
		<span><strong>Achou um bug ou tem uma ideia?</strong><span class="muted">Fale com a gente, até anônimo.</span></span>
		<Icon name="next" size={18} />
	</a>
</main>

<!-- Achievements unlocked while away (the app closed before a match's end, say). -->
<UnlockToast />

<style>
	.home {
		display: flex;
		flex-direction: column;
		gap: 22px;
	}
	header {
		height: 44px;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	header a {
		display: flex;
		min-width: 44px;
		min-height: 44px;
		align-items: center;
		justify-content: flex-end;
		text-decoration: none;
	}
	.invites {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.invite {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 10px 12px;
		border-radius: var(--radius);
		background: var(--surface);
		border-left: 3px solid var(--brand);
	}
	.invite-text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 13px;
	}
	.invite-text strong {
		font-size: 14px;
		line-height: 1.3;
	}
	.invite-actions {
		display: flex;
		gap: 6px;
	}
	.small {
		height: 44px;
		padding: 0 12px;
		font-size: 14px;
		min-width: 44px;
	}
	.billboard {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.track {
		position: relative;
		display: flex;
		overflow-x: auto;
		scroll-snap-type: x mandatory;
		scrollbar-width: none;
		border-radius: 12px;
		box-shadow: 0 10px 30px rgba(0, 0, 0, 0.5);
		overscroll-behavior-x: contain;
	}
	.track::-webkit-scrollbar {
		display: none;
	}
	.slide {
		flex: 0 0 100%;
		scroll-snap-align: start;
		scroll-snap-stop: always;
		background: #1b0b0e;
		/* Slides share the tallest one's height; the art grows to fill it, so a game
		   with a one-line title doesn't leave a blank band at the bottom. */
		display: flex;
		flex-direction: column;
	}
	.slide .art {
		flex: 1 0 auto;
		min-height: 290px; /* the key art's own height */
		position: relative;
	}
	/* The key art fills the slide, whatever it is drawn with (an SVG, or pictures in a box with
	   a height of its own). */
	.slide .art > :global(*) {
		position: absolute;
		inset: 0;
		height: 100% !important;
	}
	/* A tall hit area for each dot: as wide as 44px when the row has room, narrower on phones
	   with many games (swiping is the main way there). */
	.dots {
		display: flex;
		justify-content: center;
		margin: -8px 0 -12px;
	}
	.dot {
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
	.dot::before {
		content: '';
		width: 8px;
		height: 8px;
		border-radius: 999px;
		background: var(--line-strong);
		transition:
			width 0.25s ease,
			background-color 0.25s ease;
	}
	.dot.on::before {
		width: 20px;
		background: #fff;
	}
	.art {
		display: block;
	}
	.info {
		padding: 0 16px 16px;
		margin-top: -54px;
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 10px;
		text-align: center;
	}
	.bb-title {
		display: flex;
		justify-content: center;
		max-width: 100%;
	}
	.tags {
		font-size: 13px;
		color: #d6d6d6;
	}
	.actions {
		display: flex;
		gap: 10px;
		width: 100%;
	}
	.actions .btn {
		flex: 1;
		height: 44px;
	}
	.row {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.note {
		margin: 0;
		font-size: 13px;
		line-height: 1.4;
	}
	.scroller {
		position: relative;
		display: flex;
		gap: 8px;
		overflow-x: auto;
		margin: 0 -16px;
		padding: 0 16px 4px;
		/* Snapping lines cards up with the padding, not with the screen's edge. */
		scroll-padding-inline: 16px;
		scroll-snap-type: x mandatory;
		scrollbar-width: none;
	}
	.scroller::-webkit-scrollbar {
		display: none;
	}
	.poster {
		width: 150px;
		flex-shrink: 0;
		border-radius: var(--radius);
		overflow: hidden;
		background: var(--surface-2);
		color: #fff;
		text-decoration: none;
		display: flex;
		flex-direction: column;
		scroll-snap-align: start;
	}
	.poster-art {
		position: relative;
		height: 200px;
		overflow: hidden;
		background: #1b0b0e;
		display: flex;
		align-items: center;
		justify-content: center;
		font-family: var(--display);
		font-size: 26px;
		letter-spacing: 1px;
	}
	.poster-title {
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		padding: 28px 8px 10px;
		display: flex;
		justify-content: center;
		background: linear-gradient(transparent, rgba(0, 0, 0, 0.75));
	}
	.poster-art > :global(:first-child) {
		position: absolute;
		inset: 0;
		height: 100% !important;
	}
	.maint-badge {
		position: absolute;
		top: 8px;
		left: 8px;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 3px 7px;
		border-radius: 999px;
		background: rgba(20, 20, 20, 0.85);
		border: 1px solid rgba(227, 179, 65, 0.6);
		color: var(--gold);
		font-family: var(--sans);
		font-size: 11px;
		font-weight: 700;
		letter-spacing: 0;
	}
	.btn-maint:disabled {
		background: rgba(227, 179, 65, 0.12);
		border: 1px solid rgba(227, 179, 65, 0.5);
		color: var(--gold);
		opacity: 1;
		cursor: not-allowed;
	}
	.poster-caption {
		padding: 8px;
		font-size: 12px;
		color: #d6d6d6;
	}
	.santa {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 12px 14px;
		min-height: 64px;
		border-radius: 12px;
		background: linear-gradient(100deg, #2a0f12, var(--surface) 70%);
		border-left: 3px solid var(--brand);
		color: #fff;
		text-decoration: none;
	}
	.santa-icon {
		width: 44px;
		height: 44px;
		flex-shrink: 0;
		border-radius: 50%;
		background: rgba(229, 56, 59, 0.18);
		color: var(--brand);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.retro {
		background: linear-gradient(100deg, #2a2110, var(--surface) 70%);
		border-left-color: var(--gold);
	}
	.retro .santa-icon {
		background: rgba(227, 179, 65, 0.16);
		color: var(--gold);
	}
	.santa-text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 13px;
	}
	.santa-text strong {
		font-size: 15px;
	}
	.santa-text .muted {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.talk {
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 12px 14px;
		border-radius: 12px;
		background: var(--surface);
		color: #fff;
		text-decoration: none;
		margin-bottom: 8px;
	}
	.talk > span:nth-child(2) {
		flex: 1;
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 13px;
	}
	.talk strong {
		font-size: 15px;
	}
	.talk-icons {
		display: flex;
		gap: 2px;
		color: #e3b341;
	}
	.synopsis,
	.arrow {
		display: none;
	}
	.stage {
		position: relative;
	}
	.room-list {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.soon .poster-art {
		background: var(--surface);
		color: #8c8c8c;
		border: 2px dashed var(--line-strong);
		border-bottom: none;
		border-radius: var(--radius) var(--radius) 0 0;
	}

	@media (hover: hover) and (pointer: fine) {
		.poster:not(.soon) {
			transition:
				transform 0.2s ease,
				box-shadow 0.2s ease;
		}
		.poster:not(.soon):hover {
			transform: translateY(-4px);
			box-shadow: 0 10px 24px rgba(0, 0, 0, 0.5);
		}
		.talk:hover {
			background: var(--surface-2);
		}
	}

	@media (min-width: 900px) {
		.home {
			gap: 36px;
		}
		/* The top bar already has the logo and the profile. */
		.home > header {
			display: none;
		}
		.invites {
			display: grid;
			grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
		}
		/* The art on the left, the title, synopsis and buttons on the right. */
		.slide {
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
			min-height: 420px;
		}
		.slide .art {
			min-height: 0;
		}
		/* The same space on both sides of the text, which fills the column. */
		.info {
			margin: 0;
			padding: 40px clamp(28px, 4vw, 56px);
			align-items: stretch;
			justify-content: center;
			text-align: left;
			gap: 14px;
		}
		.bb-title {
			justify-content: flex-start;
		}
		.tags {
			font-size: 15px;
		}
		.synopsis {
			display: -webkit-box;
			-webkit-line-clamp: 5;
			line-clamp: 5;
			-webkit-box-orient: vertical;
			overflow: hidden;
			margin: 0;
			font-size: 16px;
			line-height: 1.5;
			color: var(--text-2);
		}
		.actions {
			margin-top: 6px;
		}
		.actions .btn {
			height: 48px;
			padding: 0 20px;
		}
		/* Always there on a touch screen; with a mouse they show when it's over the billboard. */
		.arrow {
			position: absolute;
			top: 50%;
			transform: translateY(-50%);
			width: 44px;
			height: 44px;
			border-radius: 50%;
			border: 1px solid rgba(255, 255, 255, 0.2);
			background: rgba(20, 20, 20, 0.7);
			color: #fff;
			display: flex;
			align-items: center;
			justify-content: center;
			cursor: pointer;
			transition:
				opacity 0.2s ease,
				background-color 0.15s ease;
		}
		.arrow.prev {
			left: 12px;
		}
		.arrow.next {
			right: 12px;
		}
		.arrow:active {
			transform: translateY(-50%) scale(0.94);
		}
		/* Rows wrap into a grid: a mouse can't swipe sideways. */
		.scroller {
			display: grid;
			grid-template-columns: repeat(auto-fill, minmax(180px, 1fr));
			gap: 16px;
			margin: 0;
			padding: 0;
			overflow: visible;
		}
		/* A room card in a column, not across the whole screen. */
		.room-list {
			display: grid;
			grid-template-columns: repeat(auto-fill, minmax(360px, 1fr));
			gap: 16px;
		}
		.poster {
			width: auto;
		}
		.poster-art {
			height: 240px;
		}
		.poster-caption {
			font-size: 13px;
			padding: 10px;
		}
	}
	@media (min-width: 900px) and (hover: hover) and (pointer: fine) {
		.arrow {
			opacity: 0;
		}
		.stage:hover .arrow,
		.arrow:focus-visible {
			opacity: 1;
		}
		.arrow:hover {
			background: rgba(50, 50, 50, 0.9);
		}
	}
	@media (min-width: 1200px) {
		.slide {
			grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
			min-height: 460px;
		}
	}
</style>
