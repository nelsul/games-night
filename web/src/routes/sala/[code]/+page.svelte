<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { untrack } from 'svelte';
	import QRCode from 'qrcode';
	import { api, ApiError, type ChatMessage, type InvitableFriend, type Room } from '$lib/api';
	import RoomChat from '$lib/components/RoomChat.svelte';
	import HowToSheet from '$lib/components/HowToSheet.svelte';
	import LeaveRoomSheet from '$lib/components/LeaveRoomSheet.svelte';
	import FeedbackButton from '$lib/components/FeedbackButton.svelte';
	import PlayerCard from '$lib/components/PlayerCard.svelte';
	import { flip } from 'svelte/animate';
	import { fade, fly, scale } from 'svelte/transition';
	import { haptic, ms, sound } from '$lib/feel.svelte';
	import { connectRoom, type RoomSocket } from '$lib/room-socket';
	import { session } from '$lib/session.svelte';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import { games, MOMENT_MAX } from '$lib/games';
	import { inviteURL } from '$lib/invite-links';
	import { liveMatch, type LiveMatch } from '$lib/live-match';
	import { shareSheet } from '$lib/native';
	import { backInRoom, enterRoom, leaveRoom, leftFromHere, showRoomNote } from '$lib/rooms.svelte';
	import { changed, dialog } from '$lib/dialog';
	import UnlockToast from '$lib/components/UnlockToast.svelte';
	import MaintenanceNotice from '$lib/components/MaintenanceNotice.svelte';

	const code = $derived((page.params.code ?? '').toUpperCase());

	let room = $state<Room | null>(null);
	let error = $state('');
	// Kept their other room when asked to switch (one room at a time); tries counts asking again.
	let declined = $state(false);
	let tries = $state(0);
	let connected = $state(true);
	let showQR = $state(false);
	let qr = $state('');
	let copied = $state(false);
	let showInvite = $state(false);
	let friends = $state<InvitableFriend[] | null>(null);
	let inviteError = $state('');
	let socket: RoomSocket | null = null;
	// In the app, the match on the lock screen while it runs.
	let live: LiveMatch | null = null;

	const me = $derived(session.me?.id ?? '');
	const isHost = $derived(room?.host_id === me);
	const missing = $derived(room ? Math.max(0, room.game.min_players - room.players.length) : 0);
	// The room's game: its screens come from lib/games/<id>/index.ts.
	const game = $derived(room ? games[room.game.id] : undefined);
	const match = $derived(room?.status === 'playing' || room?.status === 'finished' ? room.match : null);
	// A game-specific reason the host can't start yet (the server checks it too).
	const notReady = $derived(room && game?.whyNotStart ? game.whyNotStart(room) : null);
	// An admin put the game in maintenance: no match starts until it's back (the server
	// refuses too). Every room snapshot says it, so this follows along live.
	const maint = $derived(room?.status === 'lobby' ? room.game.maintenance : undefined);
	const onlineCount = $derived(room ? room.players.filter((p) => p.online).length : 0);
	const withBots = $derived(room ? room.players.some((p) => p.is_bot) : false);
	// The host's card for adding and removing bots.
	const botsCard = $derived(!!room && isHost && room.status === 'lobby' && room.game.bots);

	// Switching between the lobby and a match swaps the whole screen: start the new one
	// from the top (the lobby's start button sits at the bottom of a long page).
	let inMatch: boolean | null = null;
	// "Jogar de novo", and an invite's "Entrar na sala", sit where something of the lobby appears
	// ("Começar partida"): a second quick tap on them does nothing there.
	let settling = $state(false);
	let settleTimer: ReturnType<typeof setTimeout> | undefined;
	function settle() {
		settling = true;
		clearTimeout(settleTimer);
		settleTimer = setTimeout(() => (settling = false), 700);
	}
	const arrived = $derived(room?.code);
	$effect.pre(() => {
		if (arrived) settle();
	});
	$effect(() => {
		const now = !!match;
		if (inMatch !== null && now !== inMatch) window.scrollTo({ top: 0 });
		if (inMatch && !now) settle();
		// A match's own buttons ("Encerrar partida") come up where "Começar partida" was.
		if (inMatch === false && now) changed(600);
		inMatch = now;
	});

	$effect(() => {
		if (room) live?.room(room, me);
	});

	// The match started while "Sair da sala?" was open: it can't be left now.
	$effect(() => {
		if (match) leaving = null;
	});

	// Another host: the one there was is gone for now, or is back (api/host.go). Everyone is told,
	// since only the host can start or end a match.
	let hostWas = '';
	// The answer to joining may still name whoever stood in for me: only what comes live counts.
	let following = false;
	let hostNote = $state('');
	let hostTimer: ReturnType<typeof setTimeout> | undefined;
	$effect(() => {
		const now = room?.host_id ?? '';
		untrack(() => {
			if (now && hostWas && now !== hostWas) {
				const was = room?.players.find((p) => p.id === hostWas);
				const name = room?.players.find((p) => p.id === now)?.name ?? '';
				const gone = was && !was.online ? `${was.name} está sem conexão. ` : '';
				hostNote = now === me ? `${gone}Agora você é o host.` : gone || !was ? `${gone}Agora o host é ${name}.` : `${name} voltou e é o host de novo.`;
				clearTimeout(hostTimer);
				hostTimer = setTimeout(() => (hostNote = ''), 7000);
			}
			hostWas = following ? now : '';
		});
	});

	// A game may ask for a moment with nothing over it; never for longer than MOMENT_MAX.
	let moment = $state(false);
	let momentTimer: ReturnType<typeof setTimeout> | undefined;
	function onmoment(on: boolean) {
		clearTimeout(momentTimer);
		moment = on;
		if (on) momentTimer = setTimeout(() => (moment = false), MOMENT_MAX);
	}
	$effect(() => {
		if (!match) onmoment(false);
	});
	$effect(() => () => {
		clearTimeout(momentTimer);
		clearTimeout(hostTimer);
		clearTimeout(settleTimer);
	});

	// A chime when someone (or a bot) arrives in the lobby.
	let seenPlayers = -1;
	$effect(() => {
		const n = room?.players.length ?? 0;
		if (seenPlayers >= 0 && n > seenPlayers && room?.status === 'lobby') sound('join');
		seenPlayers = n;
	});

	let botsBusy = $state(false);
	let botsError = $state('');

	// An answer for the room shown before (the URL changed meanwhile) is dropped.
	function took(r: Room) {
		if (r.code === code) room = r;
	}

	async function addBots(count: number) {
		botsError = '';
		botsBusy = true;
		try {
			took(await api.post<Room>(`/rooms/${code}/bots`, { count }));
		} catch (err) {
			botsError = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			botsBusy = false;
		}
	}

	async function removeBots(id?: string) {
		botsError = '';
		botsBusy = true;
		try {
			took(await api.del<Room>(`/rooms/${code}/bots${id ? `?id=${id}` : ''}`));
		} catch (err) {
			botsError = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			botsBusy = false;
		}
	}

	let starting = $state(false);
	let startError = $state('');

	async function start() {
		startError = '';
		starting = true;
		try {
			took(await api.post<Room>(`/rooms/${code}/start`));
		} catch (err) {
			startError = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			starting = false;
		}
	}
	const full = $derived(room ? room.players.length >= room.game.max_players : false);
	// The QR opens the room itself (people scan it in person); what's shared is my invite
	// link, which shows a newcomer who invited them and takes them through sign-up.
	const link = $derived(`${location.origin}/sala/${code}`);
	let inviteToken = $state('');

	// Chat: history on join and after each reconnect, live messages over the socket.
	let messages = $state<ChatMessage[]>([]);
	let chatOpen = $state(false);
	let unread = $state(0);
	let toast = $state<ChatMessage | null>(null);
	let toastTimer: ReturnType<typeof setTimeout> | undefined;

	function addMessages(list: ChatMessage[]) {
		const seen = new Set(messages.map((m) => m.id));
		const fresh = list.filter((m) => !seen.has(m.id));
		if (!fresh.length) return;
		messages = [...messages, ...fresh].sort((a, b) => a.id - b.id).slice(-200);
		return fresh;
	}

	async function loadChat() {
		const c = code;
		const list = await api.get<ChatMessage[]>(`/rooms/${c}/messages`).catch(() => []);
		if (c === code) addMessages(list);
	}

	function onChat(m: ChatMessage) {
		if (!addMessages([m]) || m.user.id === me) return;
		sound('chat');
		if (chatOpen) return;
		haptic('tap');
		unread++;
		toast = m;
		clearTimeout(toastTimer);
		toastTimer = setTimeout(() => (toast = null), 3500);
	}

	// The player card: tap someone to see them and ask to be friends.
	let cardFor = $state<string | null>(null);
	const cardOnline = $derived(cardFor ? room?.players.find((p) => p.id === cardFor)?.online : undefined);

	function openChat() {
		chatOpen = true;
		unread = 0;
		toast = null;
	}

	// Joins the room and follows it. Another room (the URL changed in place: a link, notification
	// or widget that opened the app) starts over: the old socket closes, and the old lock-screen
	// view is let go as when leaving the page (it stays while that match runs).
	$effect(() => {
		const c = code;
		void tries;
		let done = false;
		let s: RoomSocket | null = null;
		const l = liveMatch();
		// Out of the room, not by this page's "Sair da sala": I left on another device, or switched
		// rooms there. Home, told once why.
		let out = false;
		const leftElsewhere = () => {
			if (done || out || leftFromHere(c)) return;
			out = true;
			showRoomNote(`Você saiu da sala ${c} em outro aparelho.`);
			void afterLeft(c, l);
		};
		// The server closed the socket because I left (it does so before telling anyone), or won't
		// let it reconnect: the room says whether I'm still in it. Still in after being closed for
		// leaving means I came back meanwhile: join and connect again.
		const stillIn = async (left: boolean) => {
			let r: Room | null = null;
			try {
				r = await api.get<Room>(`/rooms/${c}`);
			} catch (err) {
				// A 404: the room closed, so I'm out. Anything else (offline): the socket keeps trying.
				if (!(err instanceof ApiError && err.status === 404)) return;
			}
			if (done) return;
			if (!r?.players.some((p) => p.id === me)) leftElsewhere();
			else if (left) tries++;
		};
		untrack(() => {
			live = l;
			room = null;
			error = '';
			declined = false;
			leaving = null;
			connected = true;
			showQR = showInvite = copied = chatOpen = false;
			qr = inviteToken = inviteError = botsError = startError = leaveError = '';
			friends = null;
			messages = [];
			unread = 0;
			toast = cardFor = null;
			clearTimeout(toastTimer);
			// Someone in another room is asked first whether to leave it (RoomSwitchSheet).
			enterRoom((switching) => api.post<Room>(`/rooms/${c}/join`, { switch: switching }), { roomPath: (r) => `/sala/${r.code}` }).then(
				(joined) => {
					if (done) return;
					if (!joined) {
						declined = true;
						return;
					}
					backInRoom(c);
					following = false;
					room = joined;
					s = socket = connectRoom(c, {
						onRoom: (r) => {
							if (done) return;
							following = true;
							room = r;
							if (!r.players.some((p) => p.id === me)) leftElsewhere();
						},
						onChat: (m) => {
							if (!done) onChat(m);
						},
						onStatus: (on) => {
							if (done) return; // the old socket closing must not show "Reconectando…" here
							connected = on;
							if (on) loadChat();
						},
						onLost: (left) => {
							if (!done) void stillIn(left);
						}
					});
				},
				(err) => {
					if (!done) error = err instanceof ApiError ? err.message : 'Algo deu errado.';
				}
			);
		});
		return () => {
			done = true;
			s?.close();
			if (socket === s) socket = null;
			l.stop();
		};
	});

	async function openQR() {
		qr = await QRCode.toDataURL(link, { margin: 1, width: 560, color: { dark: '#141414', light: '#ffffff' } });
		showQR = true;
	}

	async function openInvite() {
		showInvite = true;
		inviteError = '';
		// Fetched now so the share sheet opens right on the tap (iOS refuses it after a wait).
		const c = code;
		if (!inviteToken) {
			api
				.post<{ token: string }>(`/rooms/${c}/link`)
				.then((l) => {
					if (c === code) inviteToken = l.token;
				})
				.catch(() => {});
		}
		const list = await api.get<InvitableFriend[]>(`/rooms/${c}/friends`).catch(() => []);
		if (c === code) friends = list;
	}

	async function inviteFriend(f: InvitableFriend) {
		inviteError = '';
		try {
			const r = await api.post<{ state: InvitableFriend['state'] }>(`/rooms/${code}/invites`, { user_id: f.id });
			f.state = r.state;
		} catch (err) {
			inviteError = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}

	async function shareLink() {
		const url = inviteToken ? inviteURL(inviteToken) : link;
		const data = { title: 'Games Night', text: `Bora jogar ${room?.game.name ?? ''} no Games Night? Sala ${code}`, url };
		// Cancelled or unavailable: fall back to copying.
		if ((await shareSheet(data)) === 'shared') return;
		try {
			await navigator.clipboard.writeText(url);
			copied = true;
			setTimeout(() => (copied = false), 2000);
		} catch {
			await openQR();
		}
	}

	let showRules = $state(false);
	let leaveError = $state('');
	// The "Sair da sala?" sheet, for the room (and its lock-screen view) it was opened in.
	let leaving = $state.raw<{ code: string; live: LiveMatch | null } | null>(null);

	// Out of the room: its lock-screen view ends, and home (unless another room opened meanwhile).
	async function afterLeft(c: string, l: LiveMatch | null) {
		l?.left();
		if (c !== code) return;
		socket?.close();
		socket = null;
		await goto('/', { replaceState: true });
	}

	// "Sair da sala" in the lobby's sheet went through. The room it was opened for is read before
	// the sheet closes: anything derived from `leaving` (the markup's {@const}) is null after.
	function leftFromSheet() {
		const out = leaving;
		leaving = null;
		if (out) return afterLeft(out.code, out.live);
	}

	// A game's own "Sair da sala" (its end screen) leaves at once; the lobby's asks first.
	async function leave() {
		leaveError = '';
		const c = code;
		const l = live;
		try {
			await leaveRoom(c);
		} catch (err) {
			// Stay in the room and say why (for example, mid-match).
			if (c === code) leaveError = err instanceof ApiError ? err.message : 'Não deu para sair da sala. Tente de novo.';
			setTimeout(() => (leaveError = ''), 5000);
			return;
		}
		await afterLeft(c, l);
	}
</script>

<!-- Matches with bots don't count for achievements (api/achievements.go). The host reads it in
     the bots card, everyone else under the room's status. -->
{#snippet noAchievements()}
	<p class="muted no-achievements"><Icon name="medal" size={14} />Partidas com bots não valem conquistas.</p>
{/snippet}

<svelte:head><title>Sala {code} · Games Night</title></svelte:head>

{#if room && match}
	{#if game}
		<game.Match {room} {match} {me} {isHost} onroom={took} onchat={openChat} onleave={leave} {unread} onplayer={(id) => (cardFor = id)} {onmoment} />
	{:else}
		<main class="page"><p class="muted center">Esse jogo não está disponível nesta versão do site. Atualize a página.</p></main>
	{/if}
{:else}
<main class="page lobby" class:settling>
	<header>
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
		{#if game}<game.Title size={26} />{:else}<span></span>{/if}
		{#if room}
			<span class="actions">
				<FeedbackButton game={{ id: room.game.id, name: room.game.name }} />
				<button class="icon-btn chat-btn" onclick={openChat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}>
					<Icon name="chat" size={22} />{#if unread}<span class="badge" aria-hidden="true">{unread}</span>{/if}
				</button>
			</span>
		{:else}
			<span class="icon-btn" aria-hidden="true"></span>
		{/if}
	</header>

	{#if error}
		<div class="problem">
			<p>{error}</p>
			<a class="btn btn-primary" href="/codigo">Tentar outro código</a>
		</div>
	{:else if declined}
		<div class="problem">
			<p>Você continua na sua sala. É uma sala por vez.</p>
			<button class="btn btn-primary" onclick={() => tries++}>Entrar na sala {code}</button>
			<a class="btn btn-ghost" href="/">Ir para o início</a>
		</div>
	{:else if !room}
		<p class="muted center">Entrando na sala…</p>
	{:else}
		<div class="top">
			<h1>Quem está na sala?</h1>
			<button class="code" onclick={openQR} aria-label="Mostrar o QR da sala {code}">
				<span>{code}</span>
				<Icon name="qr" size={20} />
			</button>
			<div class="under">
				<p class="online"><span class="pulse" aria-hidden="true"></span>{onlineCount} de {room.players.length} online agora</p>
				{#if game}<button class="rules" onclick={() => (showRules = true)}><Icon name="book" size={16} />Como jogar</button>{/if}
			</div>
			{#if !connected}<p class="reconnecting" role="status">Reconectando…</p>{/if}
		</div>

		<ul class="players">
			{#each room.players as p (p.id)}
				<li class:offline={!p.online} animate:flip={{ duration: ms(250) }} in:scale={{ start: 0.5, duration: ms(300) }}>
					<span class="tile">
						<button class="who" onclick={() => (cardFor = p.id)} aria-label="Ver {p.id === me ? 'seu perfil' : p.name}">
							<Avatar user={p} size={96} radius={6} online={p.online} />
						</button>
						{#if p.is_host}<span class="host">HOST</span>{/if}
						{#if p.is_bot}<span class="host bot">BOT</span>{/if}
						{#if p.is_bot && isHost && room.status === 'lobby'}
							<button class="remove" onclick={() => removeBots(p.id)} aria-label="Tirar {p.name} da sala"
								><Icon name="close" size={14} /></button
							>
						{/if}
					</span>
					<span class="name" class:me={p.id === me}>{p.id === me ? 'você' : p.name}</span>
					{#if !p.online}<span class="sr-only">(fora do app)</span>{/if}
				</li>
			{/each}
			{#if !full}
				<li>
					<button class="tile invite" onclick={openInvite} aria-label="Convidar">
						<Icon name="plus" size={40} />
					</button>
					<span class="name">Convidar</span>
				</li>
			{/if}
		</ul>

		<!-- On phones these follow the players; on desktop they make a column on the right. -->
		<div class="side">
			{#if botsCard}
				<section class="bots" aria-labelledby="bots-title">
					<div class="bots-text">
						<h2 id="bots-title">Bots</h2>
						{#if withBots}
							{@render noAchievements()}
						{:else}
							<p class="muted">Completam a mesa e jogam sozinhos, com uma estratégia simples.</p>
						{/if}
					</div>
					<!-- Always the same buttons in the same places, so a second click never lands on
					     one that moved under the pointer (Tirar bots right after Completar). -->
					<div class="bots-actions">
						<button class="btn btn-ghost" onclick={() => addBots(1)} disabled={botsBusy || full}>+ 1 bot</button>
						<button class="btn btn-ghost" onclick={() => removeBots()} disabled={botsBusy || !withBots}>Tirar bots</button>
						<button class="btn btn-primary" onclick={() => addBots(missing)} disabled={botsBusy || missing === 0}>
							{missing > 0 ? `Completar com ${missing} ${missing === 1 ? 'bot' : 'bots'}` : 'Completar com bots'}
						</button>
					</div>
					{#if botsError}<p class="error" role="alert">{botsError}</p>{/if}
				</section>
			{/if}

			{#if game?.LobbyOptions}
				<game.LobbyOptions {room} {isHost} onchange={took} />
			{/if}

			{#if (withBots && !botsCard) || maint}
				<div class="notes">
					{#if withBots && !botsCard}
						{@render noAchievements()}
					{/if}
					{#if maint}
						<MaintenanceNotice
							maintenance={maint}
							text="A partida só pode começar quando o jogo sair da manutenção. Tente de novo mais tarde."
						/>
					{/if}
				</div>
			{/if}

			<!-- Where things stand and what to do about it, always in reach: it sticks to the
			     bottom of the screen while the lobby's options scroll by. -->
			<div class="dock">
				<p class="muted center">
					{room.players.length} de {room.game.max_players} ·
					{#if maint}
						jogo em manutenção
					{:else if missing > 0}
						{missing === 1 ? 'falta 1 pessoa' : `faltam ${missing} pessoas`} para começar
					{:else if notReady}
						{notReady}
					{:else if room.status === 'playing'}
						carregando a partida…
					{:else if isHost}
						tudo pronto
					{:else}
						esperando o host começar
					{/if}
				</p>
				{#if startError && !maint}<p class="error center" role="alert">{startError}</p>{/if}
				<div class="dock-actions">
					<button class="btn btn-danger-ghost leave" onclick={() => (leaving = { code, live })} aria-label="Sair da sala">
						<Icon name="door" size={18} />{isHost ? 'Sair' : 'Sair da sala'}
					</button>
					{#if isHost}
						<button
							class="btn btn-primary start"
							disabled={missing > 0 || !!notReady || !!maint || !room.game.available || starting}
							onclick={start}
						>
							<Icon name="play" size={18} />{starting ? 'Começando…' : 'Começar partida'}
						</button>
					{/if}
				</div>
			</div>
		</div>
	{/if}
</main>
{/if}

{#if showInvite}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && (showInvite = false)} transition:fade={{ duration: ms(150) }}>
		<div
			class="sheet-card invite-card"
			role="dialog"
			aria-modal="true"
			aria-labelledby="invite-title"
			use:dialog={() => (showInvite = false)}
			in:fly={{ y: 40, duration: ms(220) }}
		>
			<h2 id="invite-title">Convidar amigos</h2>
			{#if friends === null}
				<p class="muted">Carregando…</p>
			{:else if friends.length === 0}
				<p class="muted">Você ainda não tem amigos aqui. <a href="/amigos">Busque a galera pelo @</a> ou mande o link da sala.</p>
			{:else}
				<ul class="friends">
					{#each friends as f (f.id)}
						<li>
							<Avatar user={f} size={40} />
							<span class="who"><strong>{f.name}</strong><span class="muted">@{f.handle}</span></span>
							{#if f.state === 'in_room'}
								<span class="tag">Na sala</span>
							{:else if f.state === 'invited'}
								<span class="tag"><Icon name="check" size={16} />Convidado</span>
							{:else}
								<button class="btn btn-primary small" onclick={() => inviteFriend(f)}>Convidar</button>
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
			{#if inviteError}<p class="error" role="alert">{inviteError}</p>{/if}
			<button class="btn btn-ghost btn-block" onclick={shareLink}>
				<Icon name="share" size={18} />{copied ? 'Link copiado' : 'Mandar o link'}
			</button>
			<p class="muted link-hint">Quem ainda não tem conta cria na hora, pelo link.</p>
			<button class="btn btn-primary btn-block" onclick={() => (showInvite = false)}>Pronto</button>
		</div>
	</div>
{/if}

{#if showRules && game && room && !match}
	<HowToSheet name={room.game.name} steps={game.info.howTo} onclose={() => (showRules = false)} />
{/if}

{#if showQR}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && (showQR = false)} transition:fade={{ duration: ms(150) }}>
		<div
			class="sheet-card"
			role="dialog"
			aria-modal="true"
			aria-label="QR da sala {code}"
			use:dialog={() => (showQR = false)}
			in:fly={{ y: 40, duration: ms(220) }}
		>
			<img src={qr} alt="QR code que abre a sala {code}" width="280" height="280" />
			<p class="sheet-code">{code}</p>
			<p class="muted">Aponte a câmera para entrar na sala.</p>
			<button class="btn btn-primary btn-block" onclick={() => (showQR = false)}>Fechar</button>
		</div>
	</div>
{/if}

{#if leaving && room}
	<LeaveRoomSheet
		code={leaving.code}
		game={room.game.name}
		status={room.status}
		{isHost}
		alone={!room.players.some((p) => p.id !== me && !p.is_bot)}
		onleft={leftFromSheet}
		onclose={() => (leaving = null)}
	/>
{/if}

{#if leaveError}
	<p class="leave-error" role="alert">{leaveError}</p>
{/if}

{#if hostNote}<p class="toast host-note" role="status">{hostNote}</p>{/if}
{#if toast && !chatOpen}
	<button class="toast" onclick={openChat}>
		<strong>{toast.user.name}:</strong> {toast.body}
	</button>
{/if}

{#if cardFor}
	<PlayerCard userId={cardFor} online={cardOnline} onclose={() => (cardFor = null)} />
{/if}

{#if chatOpen && room}
	<RoomChat {code} {me} {messages} game={{ id: room.game.id, name: room.game.name }} onclose={() => (chatOpen = false)} />
{/if}

<!-- Achievements the match just earned, once it's over. -->
<UnlockToast when={room?.status === 'finished'} hold={moment} after={2500} />

<style>
	.link-hint {
		margin: -4px 0 0;
		font-size: 13px;
		text-align: center;
	}
	.lobby {
		display: flex;
		flex-direction: column;
		gap: 20px;
		/* The dock at the bottom keeps clear of the home indicator itself. */
		padding-bottom: 0;
	}
	header {
		height: 44px;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	header a,
	.icon-btn {
		width: 44px;
		height: 44px;
		display: flex;
		align-items: center;
		justify-content: center;
		background: none;
		border: none;
		cursor: pointer;
	}
	header a {
		margin-left: -10px;
	}
	.actions {
		display: flex;
		margin-right: -10px;
	}
	.chat-btn {
		position: relative;
	}
	.badge {
		position: absolute;
		top: 4px;
		right: 2px;
		min-width: 18px;
		height: 18px;
		padding: 0 5px;
		border-radius: 9px;
		background: var(--brand);
		color: #fff;
		font-size: 11px;
		font-weight: 700;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.leave-error {
		position: fixed;
		/* Centered without a transform: the shake sets one of its own. */
		inset: calc(10px + var(--safe-top)) 0 auto;
		margin-inline: auto;
		z-index: 90;
		width: min(92vw, 520px);
		margin-block: 0;
		background: #3a1214;
		border: 1px solid var(--brand);
		color: #fff;
		border-radius: 14px;
		padding: 12px 14px;
		font-size: 14px;
		line-height: 1.35;
		animation: gn-shake 0.4s ease-in-out;
	}
	.toast {
		position: fixed;
		/* Centered without a transform: pressing a button sets one of its own. */
		inset: calc(10px + var(--safe-top)) 0 auto;
		margin-inline: auto;
		z-index: 60;
		width: min(92vw, 520px);
		text-align: left;
		background: rgba(40, 40, 40, 0.97);
		border: 1px solid var(--line-strong);
		border-radius: 14px;
		padding: 10px 14px;
		color: #fff;
		font-size: 14px;
		line-height: 1.35;
		box-shadow: 0 8px 24px rgba(0, 0, 0, 0.5);
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
		cursor: pointer;
	}
	/* Only read, never in the way of what is under it. */
	.host-note {
		margin-block: 0;
		white-space: normal;
		text-align: center;
		cursor: default;
		pointer-events: none;
	}
	.center {
		text-align: center;
	}
	.problem {
		display: flex;
		flex-direction: column;
		gap: 16px;
		align-items: center;
		text-align: center;
		margin-top: 60px;
	}
	.top {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 10px;
	}
	h1 {
		margin: 0;
		font-size: 26px;
		font-weight: 500;
	}
	.code {
		display: inline-flex;
		align-items: center;
		gap: 10px;
		height: 48px;
		padding: 0 16px;
		border-radius: var(--radius);
		border: 1px solid var(--line-strong);
		background: var(--surface);
		cursor: pointer;
	}
	.code span {
		font-family: var(--display);
		font-size: 30px;
		letter-spacing: 6px;
		padding-top: 4px;
	}
	.settling {
		pointer-events: none;
	}
	.under {
		display: flex;
		align-items: center;
		gap: 16px;
		margin: -6px 0;
	}
	.rules {
		min-height: 44px;
		padding: 0;
		display: flex;
		align-items: center;
		gap: 6px;
		border: none;
		background: none;
		color: var(--text-2);
		font-size: 13px;
		font-weight: 600;
		text-decoration: underline;
		text-underline-offset: 3px;
		cursor: pointer;
	}
	.online {
		margin: 0;
		display: flex;
		align-items: center;
		gap: 8px;
		font-size: 13px;
		color: var(--muted);
	}
	.pulse {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: #3fb950;
		animation: gn-glow 2s ease-in-out infinite;
	}
	.reconnecting {
		margin: 0;
		font-size: 13px;
		color: #e8a317;
	}
	.players {
		list-style: none;
		margin: 0;
		padding: 0 4px;
		display: grid;
		grid-template-columns: repeat(3, minmax(0, 1fr));
		gap: 18px 16px;
	}
	.players li {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 8px;
		min-width: 0;
	}
	.who {
		border: none;
		background: none;
		padding: 0;
		cursor: pointer;
		border-radius: 6px;
		display: flex;
	}
	.host.bot {
		background: #2f80ed;
		right: auto;
		left: -8px;
	}
	.remove {
		position: absolute;
		bottom: -8px;
		left: -8px; /* the online dot sits bottom-right */
		width: 30px;
		height: 30px;
		border-radius: 50%;
		border: 2px solid var(--bg);
		background: #fff;
		color: #141414;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	/* A 48px target around the small round button. */
	.remove::before {
		content: '';
		position: absolute;
		inset: -9px;
		border-radius: 50%;
	}
	.bots {
		background: var(--surface);
		border-radius: var(--radius);
		padding: 12px;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.bots h2 {
		margin: 0;
		font-size: 18px;
	}
	.bots p {
		margin: 2px 0 0;
		font-size: 13px;
		line-height: 1.4;
	}
	.bots-actions {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.bots-actions .btn {
		height: 44px;
		font-size: 14px;
		padding: 0 14px;
	}
	.offline .tile {
		opacity: 0.45;
	}
	.tile {
		position: relative;
		width: 96px;
		height: 96px;
		display: flex;
	}
	.host {
		position: absolute;
		top: -8px;
		right: -8px;
		font-size: 10px;
		font-weight: 700;
		background: var(--brand);
		padding: 3px 6px;
		border-radius: 3px;
	}
	.invite {
		border: 2px solid var(--line-strong);
		border-radius: 6px;
		background: none;
		align-items: center;
		justify-content: center;
		color: var(--muted);
		cursor: pointer;
	}
	.name {
		font-size: 14px;
		color: var(--muted);
		max-width: 100%;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.name.me {
		color: #fff;
		font-weight: 600;
	}
	.notes {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.notes p,
	.dock p {
		margin: 0;
		font-size: 13px;
	}
	.no-achievements {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.notes .no-achievements {
		justify-content: center;
		text-align: center;
	}
	/* Stuck to the bottom of the screen, across the page's side padding, so the lobby scrolls
	   under it. At the end of a short lobby it rests at the bottom of the page. */
	.dock {
		position: sticky;
		bottom: 0;
		z-index: 5;
		margin: auto -16px 0;
		padding: 12px 16px calc(12px + var(--safe-bottom));
		background: var(--bg);
		border-top: 1px solid var(--line);
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.dock-actions {
		display: flex;
		gap: 10px;
	}
	.dock-actions .btn {
		flex: 1;
	}
	.dock-actions .leave:not(:only-child) {
		flex: 0 0 auto;
		padding: 0 18px;
	}
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 50;
		background: rgba(0, 0, 0, 0.75);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.sheet-card {
		width: 100%;
		max-width: 560px;
		background: var(--surface);
		border-radius: 16px 16px 0 0;
		padding: 24px 16px calc(20px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
	}
	.sheet-card:focus {
		outline: none;
	}
	.sheet-card img {
		border-radius: 8px;
		background: #fff;
	}
	.invite-card {
		align-items: stretch;
		max-height: 85dvh;
	}
	.invite-card h2 {
		margin: 0;
		font-size: 20px;
	}
	.invite-card p {
		margin: 0;
		line-height: 1.45;
	}
	.friends {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
		overflow-y: auto;
		overscroll-behavior: contain;
	}
	.friends li {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 56px;
	}
	.who {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 13px;
	}
	.who strong {
		font-size: 15px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.tag {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 13px;
		color: var(--muted);
	}
	.small {
		height: 44px;
		padding: 0 12px;
		font-size: 14px;
	}
	.sheet-code {
		margin: 0;
		font-family: var(--display);
		font-size: 40px;
		letter-spacing: 8px;
	}
	.sheet-card .muted {
		margin: 0;
	}
	.side {
		display: contents;
	}
	@media (hover: hover) and (pointer: fine) {
		header a:hover,
		.icon-btn:hover {
			background: var(--surface);
			border-radius: 50%;
		}
		.code:hover,
		.invite:hover {
			border-color: #fff;
		}
	}
	@media (min-width: 900px) {
		/* Two columns: who is in the room on the left, what to do about it on the right. */
		.lobby {
			max-width: 1080px;
			display: grid;
			grid-template-columns: minmax(0, 1fr) 360px;
			grid-template-rows: auto auto 1fr;
			align-content: start;
			gap: 28px 56px;
			padding-bottom: 32px;
		}
		header,
		.problem,
		.lobby > .center {
			grid-column: 1 / -1;
		}
		.top,
		.players {
			grid-column: 1;
		}
		.top {
			margin-top: 12px;
			align-items: flex-start;
		}
		h1 {
			font-size: 32px;
		}
		.players {
			grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
			align-content: start;
			gap: 28px 16px;
		}
		.side {
			grid-column: 2;
			grid-row: 2 / span 2;
			align-self: start;
			position: sticky;
			top: 24px;
			display: flex;
			flex-direction: column;
			gap: 20px;
		}
		/* At the bottom of the column, and of the screen while the column runs past it. */
		.dock {
			margin: 0;
			padding: 12px 0 16px;
			border-top: none;
		}
		/* Bottom sheets become dialogs in the middle of the screen. */
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			max-width: 440px;
			border-radius: 16px;
			padding: 28px 24px 24px;
		}
	}
	/* The chat panel takes 400px on the right (RoomChat): too little room left for two columns,
	   so the lobby goes back to one, as on phones. */
	@media (min-width: 900px) and (max-width: 1299px) {
		:global(html.chat-panel) .lobby {
			display: flex;
		}
		:global(html.chat-panel) .side {
			display: contents;
		}
		:global(html.chat-panel) .top {
			align-items: center;
		}
		:global(html.chat-panel) .dock {
			margin: auto -24px 0;
			padding: 12px 24px 16px;
			border-top: 1px solid var(--line);
		}
	}
</style>
