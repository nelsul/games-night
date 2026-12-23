<script lang="ts">
	// An invite link, as the person who got it sees it: who invited them to what. Without an
	// account it leads to sign-up and then back here, where it joins right away. Only a
	// sign-up started on this phone from this invite, by the same e-mail, joins by itself (it's
	// kept on the phone, so closing the browser in the middle doesn't lose it); anyone else
	// signed in taps to join. While a match is on or the room is full, the page checks again
	// every few seconds. Someone already in another room is told so (one room at a time), with
	// RoomSwitchSheet's warning when that room's match is stale (leaving ends it for everyone):
	// their tap leaves it on the way in, and joining by itself never does without asking.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onDestroy, untrack } from 'svelte';
	import { api, ApiError, type InvitePreview } from '$lib/api';
	import { session } from '$lib/session.svelte';
	import { forgetNext, rememberInvite, rememberedNext, signedUpFrom } from '$lib/invite-links';
	import { codeList, enterRoom, staleWarning } from '$lib/rooms.svelte';
	import { games } from '$lib/games';
	import { longDay, money, people } from '$lib/secret-santa';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import Logo from '$lib/components/Logo.svelte';

	const token = $derived(page.params.token ?? '');
	// On desktop the invite is a card in the middle of the screen, with taller art.
	let width = $state(0);
	// On a short phone the art gives way to what the invite says. Read again only when the width
	// changes: Safari's bars change the height while the page scrolls.
	const artHeight = $derived(width >= 900 ? 280 : Math.round(Math.min(220, Math.max(130, window.innerHeight - 400))));
	const here = $derived(`/convite/${token}`);

	let preview = $state<InvitePreview | null>(null);
	let loadError = $state<ApiError | null>(null);
	let loading = $state(false);
	let busy = $state(false);
	let error = $state('');

	const signedIn = $derived(!!session.me?.onboarded);
	const mod = $derived(preview?.room ? games[preview.room.game.id] : undefined);
	const first = $derived(preview?.inviter.name.split(' ')[0] ?? '');
	const isRoom = $derived(preview?.kind === 'room');
	const isRetro = $derived(preview?.kind === 'retro');
	// The other room a signed-in visitor is in, which joining this one leaves (and the rest, for
	// someone in several from before the rule: joining leaves them all).
	const current = $derived(preview?.current);
	const held = $derived(current ? [current, ...(preview?.others ?? [])] : []);
	// Leaving a stale match ends it for everyone: said before the tap, as RoomSwitchSheet does.
	const warning = $derived(staleWarning(held));

	async function load(quiet = false) {
		const want = token;
		if (!quiet) {
			loadError = null;
			loading = true;
		}
		let p: InvitePreview;
		try {
			p = await api.get<InvitePreview>(`/links/${want}`);
		} catch (err) {
			if (!quiet && !destroyed && want === token) loadError = err instanceof ApiError ? err : new ApiError(0, 'Algo deu errado.');
			return;
		} finally {
			if (!quiet && want === token) loading = false;
		}
		if (destroyed || want !== token) return; // left the page, or another invite opened, meanwhile
		preview = p;
		const mine = signedUpFrom(here, session.me?.email);
		if (p.closed && p.waiting) {
			startWaiting();
		} else if (p.closed) {
			stopWaiting();
			if (mine) forgetNext();
		} else {
			stopWaiting();
			// Back from signing up from this invite, or already in: straight in.
			if (signedIn && (p.member || mine) && !busy) await accept(false);
		}
	}

	// Each invite, the first one and any other the URL changes to in place (a link that opened the app).
	$effect(() => {
		void token;
		untrack(() => {
			stopWaiting();
			preview = null;
			error = '';
			busy = false;
			load();
		});
	});

	// A match being played or a full room: look again until it opens.
	let timer: ReturnType<typeof setInterval> | undefined;
	let destroyed = false;
	function startWaiting() {
		if (destroyed) return;
		timer ??= setInterval(() => {
			if (document.visibilityState === 'visible' && !busy) load(true);
		}, 5000);
	}
	function stopWaiting() {
		clearInterval(timer);
		timer = undefined;
	}
	onDestroy(() => {
		destroyed = true;
		stopWaiting();
	});

	// switching: they agreed to leave their room (the button said so). Otherwise, if they turn out
	// to be in one, RoomSwitchSheet asks.
	async function accept(switching: boolean) {
		const want = token;
		error = '';
		busy = true;
		try {
			const r = await enterRoom((sw) => api.post<{ path: string }>(`/links/${want}/accept`, { switch: sw }), {
				switching,
				roomPath: (r) => r.path
			});
			if (want !== token) return; // another invite opened meanwhile
			if (!r) {
				busy = false; // kept their room
				return;
			}
			if (rememberedNext()?.split(/[?#]/)[0] === here) forgetNext();
			stopWaiting();
			await goto(r.path, { replaceState: true });
		} catch (err) {
			if (want !== token) return;
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			busy = false;
			// Someone took the last seat or the match started meanwhile: back to waiting.
			if (err instanceof ApiError && err.status === 409) load(true);
		}
	}

	async function signUp() {
		rememberInvite(here);
		await goto(`/entrar?next=${encodeURIComponent(here)}`);
	}
</script>

<svelte:head><title>Convite · Games Night</title></svelte:head>
<svelte:window bind:innerWidth={width} />

{#if loadError}
	<main class="page gone">
		<header><Logo size={30} /></header>
		{#if loadError.status === 404}
			<h1>Convite não encontrado</h1>
			<p class="muted">{loadError.message}</p>
			<a class="btn btn-primary btn-block" href="/">Ir para o Games Night</a>
		{:else}
			<h1>Não deu para abrir o convite</h1>
			<p class="muted">{loadError.message}</p>
			<button class="btn btn-primary btn-block" onclick={() => load()} disabled={loading}>{loading ? 'Abrindo…' : 'Tentar de novo'}</button>
		{/if}
	</main>
{:else if !preview}
	<main class="page"><p class="muted center">Abrindo o convite…</p></main>
{:else}
	<main class="invite" class:santa={!isRoom}>
		<div class="card">
			<div class="hero">
				{#if mod}
					<mod.KeyArt height={artHeight} />
				{:else}
					<div class="gift" class:gold={isRetro} style="--art: {artHeight}px" aria-hidden="true"><Icon name={isRetro ? 'trophy' : 'gift'} size={64} /></div>
				{/if}
				<span class="logo"><Logo size={24} /></span>
			</div>

			<div class="body">
				<p class="from">
					<Avatar user={preview.inviter} size={44} radius={22} />
					<span>
						<strong>{first}</strong> te chamou
						{isRoom ? 'para jogar' : isRetro ? 'para a retrospectiva' : 'para o amigo oculto'}
						<span class="handle">@{preview.inviter.handle}</span>
					</span>
				</p>

				{#if preview.room}
					<h1>
						{#if mod}<mod.Title size={48} /><span class="sr-only">{preview.room.game.name}</span>{:else}{preview.room.game.name}{/if}
					</h1>
					{#if mod}<p class="tagline">{mod.info.tagline}</p>{/if}
					<ul class="facts">
						<li><Icon name="door" size={18} />Sala <strong class="code">{preview.room.code}</strong></li>
						<li><Icon name="friends" size={18} />{people(preview.room.players)} na sala</li>
						{#if mod}<li><Icon name="play" size={18} />{mod.info.players} · {mod.info.minutes}</li>{/if}
					</ul>
				{:else if preview.santa}
					<h1 class="santa-name">{preview.santa.name}</h1>
					<ul class="facts">
						<li><Icon name="calendar" size={18} />Troca em {longDay(preview.santa.exchange_on)}</li>
						{#if preview.santa.budget}<li><Icon name="gift" size={18} />Valor sugerido: {money(preview.santa.budget)}</li>{/if}
						<li><Icon name="friends" size={18} />{people(preview.santa.members)} · organizado por {preview.santa.organizer}</li>
					</ul>
				{:else if preview.retro}
					<h1 class="santa-name">{preview.retro.name}</h1>
					<p class="tagline">Todo mundo cria prêmios, vota em segredo e o host revela quem levou cada um.</p>
					<ul class="facts">
						<li><Icon name="trophy" size={18} />{preview.retro.awards === 1 ? '1 prêmio' : `${preview.retro.awards} prêmios`} até agora</li>
						<li><Icon name="friends" size={18} />{people(preview.retro.members)} · host: {preview.retro.host}</li>
					</ul>
				{/if}

				{#if preview.closed && preview.waiting}
					<p class="closed" role="status">{preview.closed}</p>
					{#if signedIn}
						<p class="muted small waiting"><span class="spinner" aria-hidden="true"></span>Esta página confere sozinha a cada poucos segundos.</p>
						<a class="btn btn-ghost btn-block" href="/">Ir para o início</a>
					{:else}
						<button class="btn btn-primary btn-block" onclick={signUp}>Criar conta enquanto isso</button>
						<p class="muted small">
							Só seu e-mail, sem senha. Já tem conta no Games Night ou no Cotinha? Use o mesmo e-mail. Quem já está na partida
							volta direto.
						</p>
					{/if}
				{:else if preview.closed}
					<p class="closed" role="status">{preview.closed}</p>
					{#if !session.me}
						<!-- Someone already in, on a new phone or logged out: back in after logging in. -->
						<button class="btn btn-ghost btn-block" onclick={signUp}>
							{isRoom ? 'Já está nessa sala? Entre' : 'Já participa? Entre'}
						</button>
					{/if}
					<a class="btn btn-ghost btn-block" href="/">Ir para o início</a>
				{:else if signedIn && current && !current.can_leave}
					<p class="closed" role="status">
						A partida na sua sala, a {current.code} ({current.game.name}), está rolando. Volte para ela ou peça para o host
						encerrar antes de entrar nesta.
					</p>
					<a class="btn btn-primary btn-block" href="/sala/{current.code}"><Icon name="play" size={18} />Voltar para a sala {current.code}</a>
				{:else if signedIn}
					<!-- The way in is always on screen, with what it costs to take it. -->
					<div class="dock">
						{#if current && held.length > 1}
							<p class="muted small">
								Você está nas salas <strong>{codeList(held)}</strong>. Agora é uma sala por vez: entrando nesta, você sai de todas.
							</p>
						{:else if current}
							<p class="muted small">
								Você está na sala <strong class="code">{current.code}</strong> ({current.game.name}). É uma sala por vez: entrando nesta,
								você sai de lá.
							</p>
						{/if}
						{#if warning}<p class="warning" role="note">{warning}</p>{/if}
						{#if error}<p class="error" role="alert">{error}</p>{/if}
						<button class="btn btn-primary btn-block" onclick={() => accept(!!current)} disabled={busy}>
							{#if isRoom}<Icon name="play" size={18} />{busy
									? 'Entrando…'
									: !current
										? 'Entrar na sala'
										: held.length > 1
											? 'Sair de todas e entrar'
											: `Sair da ${current.code} e entrar`}
							{:else}<Icon name={isRetro ? 'trophy' : 'gift'} size={18} />{busy ? 'Entrando…' : 'Participar'}{/if}
						</button>
					</div>
					{#if current}<a class="btn btn-ghost btn-block" href="/sala/{current.code}">Voltar para a sala {current.code}</a>{/if}
				{:else}
					<div class="dock">
						<button class="btn btn-primary btn-block" onclick={signUp}>
							{isRoom ? 'Criar conta e entrar na sala' : 'Criar conta e participar'}
						</button>
					</div>
					<p class="muted small">
						É rapidinho: só seu e-mail, sem senha. Já tem conta no Games Night ou no Cotinha? Use o mesmo e-mail e você entra
						direto.
					</p>
				{/if}
			</div>
		</div>
	</main>
{/if}

<style>
	.gone {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.gone header {
		height: 48px;
		display: flex;
		align-items: center;
	}
	.gone h1 {
		margin: 24px 0 0;
		font-size: 28px;
	}
	.gone p {
		margin: 0 0 8px;
	}
	.center {
		text-align: center;
		margin-top: 40vh;
	}
	.invite {
		max-width: 560px;
		margin: 0 auto;
		min-height: 100dvh;
		padding-bottom: calc(32px + var(--safe-bottom));
	}
	.hero {
		position: relative;
	}
	.gift {
		height: var(--art);
		display: flex;
		align-items: center;
		justify-content: center;
		color: #fff;
		background:
			radial-gradient(circle at 50% 120%, rgba(229, 56, 59, 0.55), transparent 60%),
			linear-gradient(160deg, #1b3a2a, #3a1013 70%, var(--bg));
	}
	.gift.gold {
		color: var(--gold);
		background:
			radial-gradient(circle at 50% 120%, rgba(227, 179, 65, 0.5), transparent 60%),
			linear-gradient(160deg, #2a2110, #1a1408 70%, var(--bg));
	}
	.logo {
		position: absolute;
		top: calc(12px + var(--safe-top));
		left: 16px;
		padding: 6px 10px;
		border-radius: var(--radius);
		background: rgba(20, 20, 20, 0.7);
		display: flex;
	}
	.body {
		padding: 14px 16px 0;
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	.from {
		margin: 0;
		display: flex;
		align-items: center;
		gap: 12px;
		font-size: 16px;
		line-height: 1.35;
		color: var(--text-2);
	}
	.from strong {
		color: #fff;
	}
	.handle {
		display: block;
		font-size: 13px;
		color: var(--muted);
	}
	h1 {
		margin: 4px 0 0;
		font-weight: 400;
	}
	.santa-name {
		font-family: var(--display);
		font-size: 44px;
		line-height: 1;
		letter-spacing: 0.5px;
		overflow-wrap: anywhere;
	}
	.tagline {
		margin: -6px 0 0;
		color: var(--text-2);
		line-height: 1.4;
	}
	.facts {
		list-style: none;
		margin: 0 0 6px;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
		color: var(--text-2);
	}
	.facts li {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.facts :global(svg) {
		color: var(--muted);
		flex-shrink: 0;
	}
	.code {
		font-family: var(--mono);
		letter-spacing: 2px;
		color: #fff;
	}
	.closed {
		margin: 0;
		padding: 12px 14px;
		border-radius: var(--radius);
		background: var(--surface);
		border: 1px solid var(--line);
		color: var(--text-2);
	}
	.warning {
		margin: 0;
		padding: 10px 12px;
		border-radius: var(--radius);
		border: 1px solid #e8a317;
		background: var(--surface);
		color: var(--text);
		font-size: 14px;
		line-height: 1.45;
	}
	/* Stuck to the bottom of the screen while the invite is taller than it, like the lobby's. */
	.dock {
		position: sticky;
		bottom: 0;
		z-index: 1;
		margin: 0 -16px;
		padding: 10px 16px calc(10px + var(--safe-bottom));
		background: var(--bg);
		box-shadow: 0 -8px 8px var(--bg);
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.waiting {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.spinner {
		width: 16px;
		height: 16px;
		flex-shrink: 0;
		border-radius: 50%;
		border: 2px solid var(--line-strong);
		border-top-color: var(--text);
		animation: spin 0.8s linear infinite;
	}
	@keyframes spin {
		to {
			transform: rotate(360deg);
		}
	}
	.small {
		margin: 0;
		font-size: 14px;
		line-height: 1.45;
	}
	@media (min-width: 900px) {
		.invite {
			max-width: none;
			display: flex;
			align-items: center;
			justify-content: center;
			padding: calc(40px + var(--safe-top)) 24px 40px;
		}
		:global(.tabbar) ~ .invite {
			min-height: calc(100dvh - var(--topbar));
			padding-top: 40px;
		}
		.card {
			width: 100%;
			max-width: 480px;
			border-radius: 16px;
			overflow: hidden;
			background: var(--surface);
			box-shadow: 0 20px 60px rgba(0, 0, 0, 0.55);
			padding-bottom: 28px;
		}
		.logo {
			top: 12px;
		}
		.body {
			padding: 20px 28px 0;
		}
		.dock {
			position: static;
			margin: 0;
			padding: 0;
			background: none;
			box-shadow: none;
		}
		.closed,
		.warning {
			background: var(--surface-2);
		}
	}
</style>
