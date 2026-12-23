<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount, tick, untrack } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { api, ApiError, type SantaFriend, type SecretSanta, type SecretSantaMember } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import { haptic, ms, sound } from '$lib/feel.svelte';
	import { inbox, refreshInbox } from '$lib/inbox.svelte';
	import { inviteURL } from '$lib/invite-links';
	import { shareSheet } from '$lib/native';
	import { countdown, longDay, money, people, santaTitle } from '$lib/secret-santa';
	import { session } from '$lib/session.svelte';
	import { liveSocket } from '$lib/socket';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import SantaPhotos from '$lib/components/SantaPhotos.svelte';
	import SantaReveal from '$lib/components/SantaReveal.svelte';
	import SecretSantaForm, { type SantaFormValues } from '$lib/components/SecretSantaForm.svelte';

	const id = $derived(page.params.id ?? '');
	const base = $derived(`/secret-santas/${id}`);

	let group = $state<SecretSanta | null>(null);
	let loadError = $state('');

	const me = $derived(session.me?.id ?? '');
	const isMember = $derived(group?.state === 'member');
	const isOrganizer = $derived(!!group?.is_organizer && isMember);
	const drawn = $derived(!!group?.drawn);
	const full = $derived(group ? group.members.length >= group.max_members : false);
	// Who sent the invite, when it's in the inbox (the group itself only names the organizer).
	const invitedBy = $derived(group?.invite_id ? inbox.santaInvites.find((i) => i.id === group?.invite_id)?.from : undefined);

	// Set when leaving the page on purpose (left, declined, deleted): a reload racing the
	// navigation would flash "not found".
	let gone = false;

	// Loads (pokes, coming back to the tab) and actions can overlap. Only an answer to a newer
	// request replaces the group, so an old one arriving late never takes the reveal a step back.
	let issued = 0;
	let applied = 0;

	/** The group as an action answered it: newer than any load still on its way. */
	function took(g: SecretSanta) {
		applied = ++issued;
		group = g;
	}

	async function load() {
		if (gone) return;
		const want = id;
		const seq = ++issued;
		try {
			const g = await api.get<SecretSanta>(`/secret-santas/${want}`);
			if (want !== id || gone || seq < applied) return;
			applied = seq;
			if (group && group.drawn !== g.drawn) revealed = false;
			group = g;
			loadError = '';
			// A fresh copy of my wish list, unless I'm in the middle of changing it.
			if (wish === wishSaved) wish = g.my_wishlist;
			wishSaved = g.my_wishlist;
		} catch (err) {
			if (want !== id || gone || seq < applied) return;
			if (!group || (err instanceof ApiError && err.status === 404)) {
				group = null;
				loadError = err instanceof ApiError ? err.message : 'Não deu para abrir esse amigo oculto.';
			}
		}
	}

	// Another group (the URL changed in place): start over.
	$effect(() => {
		void id;
		untrack(() => {
			group = null;
			loadError = '';
			wish = wishSaved = '';
			revealed = false;
			open = new Set();
			inviteToken = '';
			linkFailed = false;
			copied = false;
			showInvite = false;
			friends = null;
			load();
		});
	});

	// Someone joined, drew or undid the draw: the person's socket pokes the inbox. Coming back
	// to the tab also reloads, since phones drop sockets in the background.
	let seenVersion = inbox.version;
	$effect(() => {
		const v = inbox.version;
		if (v !== seenVersion) {
			seenVersion = v;
			untrack(load);
		}
	});

	// The group's own socket, while I'm in it and the page is open: every change pokes it (the
	// reveal above all, so every phone follows the organizer at once). Connecting, the first time
	// or after a drop, reloads too, since pokes sent while it was down are lost.
	$effect(() => {
		if (!isMember) return;
		const path = `/api/secret-santas/${id}/ws`;
		const socket = untrack(() =>
			liveSocket(path, {
				onMessage: (msg) => {
					if (msg.type === 'santa') load();
				},
				onStatus: (connected) => {
					if (connected) load();
				}
			})
		);
		return () => socket.close();
	});

	onMount(() => {
		const onVisible = () => {
			if (!document.hidden) load();
		};
		document.addEventListener('visibilitychange', onVisible);
		return () => document.removeEventListener('visibilitychange', onVisible);
	});

	function message(err: unknown): string {
		return err instanceof ApiError ? err.message : 'Algo deu errado.';
	}

	// ---- Invited: join or decline ----

	let answering = $state(false);
	let answerError = $state('');

	async function join() {
		answerError = '';
		answering = true;
		try {
			const g = await api.post<SecretSanta>(`${base}/join`);
			took(g);
			wish = wishSaved = g.my_wishlist;
			haptic('success');
			refreshInbox();
		} catch (err) {
			answerError = message(err);
		} finally {
			answering = false;
		}
	}

	async function decline() {
		if (!group?.invite_id) return;
		answerError = '';
		answering = true;
		try {
			await api.post(`/secret-santa-invites/${group.invite_id}/decline`);
			gone = true;
			await goto('/', { replaceState: true });
			refreshInbox();
		} catch (err) {
			answerError = message(err);
			answering = false;
		}
	}

	// ---- The giftee, covered until tapped ----

	let revealed = $state(false);
	let coverButton = $state<HTMLButtonElement>();
	let revealedBox = $state<HTMLDivElement>();

	// The tapped button leaves the page, so move focus to what took its place: screen
	// readers then read whom you drew (or land back on the cover).
	async function reveal() {
		revealed = true;
		sound('reveal');
		await tick();
		revealedBox?.focus();
	}

	async function cover() {
		revealed = false;
		await tick();
		coverButton?.focus();
	}

	// ---- Members ----

	let open = $state(new Set<string>());

	function toggle(m: SecretSantaMember) {
		const next = new Set(open);
		if (next.has(m.id)) next.delete(m.id);
		else next.add(m.id);
		open = next;
	}

	// ---- My wish list ----

	let wish = $state('');
	let wishSaved = $state('');
	let savingWish = $state(false);
	let wishError = $state('');
	let wishDone = $state(false);
	const wishLength = $derived(wish.trim().length);

	async function saveWish(e: SubmitEvent) {
		e.preventDefault();
		if (!group) return;
		wishError = '';
		wishDone = false;
		savingWish = true;
		try {
			const r = await api.put<{ wishlist: string }>(`${base}/wishlist`, { wishlist: wish });
			wish = wishSaved = r.wishlist;
			group.my_wishlist = r.wishlist;
			const mine = group.members.find((m) => m.id === me);
			if (mine) mine.wishlist = r.wishlist;
			wishDone = true;
			setTimeout(() => (wishDone = false), 2500);
		} catch (err) {
			wishError = message(err);
		} finally {
			savingWish = false;
		}
	}

	// ---- Inviting friends ----

	let showInvite = $state(false);
	let friends = $state<SantaFriend[] | null>(null);
	let inviteError = $state('');
	// My invite link: anyone who opens it can join, creating an account on the way.
	let inviteToken = $state('');
	let linkFailed = $state(false);
	let copied = $state(false);

	// Fetched when the sheet opens, so the share sheet opens right on the tap (iOS refuses
	// it after a wait).
	function loadLink() {
		linkFailed = false;
		const forGroup = id;
		api
			.post<{ token: string }>(`${base}/link`)
			.then((l) => {
				if (forGroup === id) inviteToken = l.token;
			})
			.catch(() => {
				if (forGroup === id) linkFailed = true;
			});
	}

	async function openInvite() {
		showInvite = true;
		inviteError = '';
		friends = null;
		if (!inviteToken) loadLink();
		try {
			friends = await api.get<SantaFriend[]>(`${base}/friends`);
		} catch (err) {
			friends = [];
			inviteError = message(err);
		}
	}

	async function shareLink() {
		if (!group || !inviteToken) return;
		const url = inviteURL(inviteToken);
		const data = { title: 'Amigo oculto', text: `Bora participar do ${santaTitle(group.name)}?`, url };
		const shared = await shareSheet(data);
		if (shared === 'shared' || shared === 'cancelled') return; // done, or closed the share sheet
		try {
			await navigator.clipboard.writeText(url);
			copied = true;
			setTimeout(() => (copied = false), 2000);
		} catch {
			inviteError = `Copie o link: ${url}`;
		}
	}

	async function invite(f: SantaFriend) {
		inviteError = '';
		try {
			const r = await api.post<{ state: SantaFriend['state'] }>(`${base}/invites`, { user_id: f.id });
			f.state = r.state;
		} catch (err) {
			inviteError = message(err);
		}
	}

	// ---- Editing (the organizer) ----

	let editing = $state(false);

	async function saveEdit(v: SantaFormValues) {
		if (!group) return;
		// Only what changed: an old exchange date sent as is could be refused as "not from today on".
		const patch: Partial<SantaFormValues> = {};
		if (v.name !== group.name) patch.name = v.name;
		if (v.exchange_on !== group.exchange_on) patch.exchange_on = v.exchange_on;
		if (v.budget !== group.budget) patch.budget = v.budget;
		if (v.note !== group.note) patch.note = v.note;
		if (Object.keys(patch).length) took(await api.patch<SecretSanta>(base, patch));
		editing = false;
	}

	// ---- Confirmations: draw, undo, remove, leave, delete ----

	interface Confirm {
		title: string;
		text: string;
		action: string;
		busy: string;
		run: () => Promise<void>;
		/** Not destructive: the white button instead of the red one. */
		safe?: boolean;
	}

	let confirm = $state<Confirm | null>(null);
	let confirmBusy = $state(false);
	let confirmError = $state('');

	function ask(c: Confirm) {
		confirmError = '';
		confirm = c;
	}

	async function runConfirm() {
		if (!confirm) return;
		confirmError = '';
		confirmBusy = true;
		try {
			await confirm.run();
			confirm = null;
		} catch (err) {
			confirmError = message(err);
		} finally {
			confirmBusy = false;
		}
	}

	function askDraw() {
		ask({
			title: 'Sortear agora?',
			text: 'Depois do sorteio ninguém entra nem sai. Cada pessoa vai ver só quem tirou, até a revelação no dia da troca.',
			action: 'Sortear',
			busy: 'Sorteando…',
			safe: true,
			run: async () => {
				took(await api.post<SecretSanta>(`${base}/draw`));
				revealed = false;
				haptic('success');
				sound('deploy');
			}
		});
	}

	function askUndo() {
		ask({
			title: 'Desfazer o sorteio?',
			text: 'Ninguém mais vê quem tirou, e o grupo abre de novo para entrar e sair. Depois é só sortear de novo.',
			action: 'Desfazer sorteio',
			busy: 'Desfazendo…',
			run: async () => {
				took(await api.del<SecretSanta>(`${base}/draw`));
				revealed = false;
			}
		});
	}

	function askRemove(m: SecretSantaMember) {
		ask({
			title: `Tirar ${m.name} do amigo oculto?`,
			text: 'Dá para convidar de novo antes do sorteio.',
			action: 'Tirar',
			busy: 'Tirando…',
			run: async () => {
				await api.del(`${base}/members/${m.id}`);
				await load();
			}
		});
	}

	function askLeave() {
		ask({
			title: 'Sair do amigo oculto?',
			text: 'Para voltar, alguém do grupo precisa te convidar de novo.',
			action: 'Sair',
			busy: 'Saindo…',
			run: async () => {
				await api.post(`${base}/leave`);
				gone = true;
				await goto('/amigo-oculto', { replaceState: true });
			}
		});
	}

	function askDelete() {
		if (!group) return;
		const album = group.drawn && group.photos !== 'off' ? ' As fotos continuam no app Albums, no seu álbum.' : '';
		ask({
			title: `Apagar ${group.name}?`,
			text: `Some para todo mundo, com as listas de desejos e o sorteio.${album}`,
			action: 'Apagar amigo oculto',
			busy: 'Apagando…',
			run: async () => {
				await api.del(base);
				gone = true;
				await goto('/amigo-oculto', { replaceState: true });
			}
		});
	}
</script>

<svelte:head><title>{group ? `${group.name} · ` : ''}Amigo oculto · Games Night</title></svelte:head>

<main class="page santa">
	<header>
		<a href="/amigo-oculto" aria-label="Voltar aos amigos ocultos"><Icon name="back" /></a>
		{#if isOrganizer}
			<button class="btn btn-ghost small" onclick={() => (editing = true)}><Icon name="edit" size={18} />Editar</button>
		{/if}
	</header>

	{#if loadError}
		<div class="problem">
			<p>{loadError}</p>
			<a class="btn btn-primary" href="/amigo-oculto">Ver seus amigos ocultos</a>
		</div>
	{:else if !group}
		<p class="muted">Carregando…</p>
	{:else}
		<div class="head">
			<p class="kicker"><Icon name="gift" size={16} />Amigo oculto</p>
			<h1>{group.name}</h1>
			<p class="when">
				Troca em {longDay(group.exchange_on, group.today)} · <strong>{countdown(group.days_left)}</strong>
			</p>
			{#if group.budget != null}<p class="budget">Valor sugerido <strong>{money(group.budget)}</strong></p>{/if}
			{#if group.note}<p class="note">{group.note}</p>{/if}
		</div>

		{#if group.state === 'invited'}
			<!-- A pending invite: a look before joining, without wish lists. -->
			<section class="card invited" aria-labelledby="invited-title">
				<h2 id="invited-title">
					{invitedBy ? `${invitedBy.name} te chamou para este amigo oculto` : 'Você foi chamado para este amigo oculto'}
				</h2>
				<p class="muted">Quem organiza: {group.organizer.name} (@{group.organizer.handle})</p>
				<div class="faces">
					<ul aria-label="Quem participa">
						{#each group.members.slice(0, 10) as m (m.id)}
							<li><Avatar user={m} size={36} /><span class="sr-only">{m.name}</span></li>
						{/each}
					</ul>
					<span class="muted">{people(group.members.length)}</span>
				</div>
				{#if drawn}
					<p class="warn">O sorteio já foi feito. Peça para quem organizou desfazer o sorteio para você entrar.</p>
				{/if}
				{#if answerError}<p class="error" role="alert">{answerError}</p>{/if}
				<div class="two">
					<button class="btn btn-ghost" onclick={decline} disabled={answering}>Recusar</button>
					<button class="btn btn-primary" onclick={join} disabled={answering || drawn}>
						<Icon name="check" size={18} />Participar
					</button>
				</div>
			</section>
		{:else}
			{#if group.reveal}
				<SantaReveal
					groupId={group.id}
					reveal={group.reveal}
					{isOrganizer}
					{me}
					members={group.members}
					onupdate={took}
					onstale={load}
				/>
			{/if}

			{#if drawn}
				<!-- Once every pair is revealed, "Quem tirou quem" already says it: no cover to keep. -->
				{#if !group.reveal?.done}
				<section class="giftee" aria-labelledby="giftee-title">
					<h2 id="giftee-title" class="row-title">Você tirou</h2>
					{#if !group.giftee}
						<p class="muted">Não achamos quem você tirou. Peça para quem organizou desfazer e sortear de novo.</p>
					{:else if !revealed}
						<button class="cover" bind:this={coverButton} onclick={reveal} aria-expanded="false">
							<Icon name="eye" size={28} />
							<span>Toque para ver quem você tirou</span>
							<span class="muted small">Cuidado com quem está olhando.</span>
						</button>
					{:else}
						<div class="revealed" bind:this={revealedBox} tabindex="-1" role="group" aria-labelledby="giftee-title giftee-name">
							<div class="who-big">
								<Avatar user={group.giftee} size={64} radius={6} />
								<span>
									<strong id="giftee-name">{group.giftee.name}</strong>
									<span class="muted">@{group.giftee.handle}</span>
								</span>
							</div>
							<h3>Lista de desejos</h3>
							{#if group.giftee.wishlist}
								<p class="wishlist">{group.giftee.wishlist}</p>
							{:else}
								<p class="muted">Ainda não escreveu a lista de desejos.</p>
							{/if}
							<button class="btn btn-ghost small" onclick={cover} aria-expanded="true">
								<Icon name="eyeoff" size={18} />Esconder
							</button>
						</div>
					{/if}
				</section>
				{/if}
			{:else if isOrganizer && group.members.length < 3}
				<!-- Too few people to draw: calling them comes first, and the draw takes this place later. -->
				<section class="card next" aria-labelledby="call-title">
					<div>
						<h2 id="call-title">Chame a galera</h2>
						<p class="muted">Com pelo menos 3 pessoas, dá para sortear.</p>
					</div>
					<button class="btn btn-primary small" onclick={openInvite}><Icon name="userplus" size={18} />Convidar</button>
				</section>
			{:else if isOrganizer}
				<section class="card" aria-labelledby="draw-title">
					<h2 id="draw-title">Sorteio</h2>
					<p class="muted">Quando todo mundo entrar, sorteie. Cada pessoa vai ver só quem tirou, até a revelação no dia da troca.</p>
					<button class="btn btn-primary btn-block" onclick={askDraw}><Icon name="gift" size={18} />Sortear</button>
				</section>
			{:else}
				<p class="card waiting">Esperando {group.organizer.name} fazer o sorteio.</p>
			{/if}

			{#if group.photos === 'open'}
				{#key group.id}
					<SantaPhotos groupId={group.id} albumName={group.name} />
				{/key}
			{/if}

			<section class="members" aria-labelledby="members-title">
				<div class="section-head">
					<h2 id="members-title" class="row-title">Quem participa <span class="muted">· {group.members.length}</span></h2>
					{#if !drawn}
						<button class="btn btn-ghost small" onclick={openInvite} disabled={full}><Icon name="userplus" size={18} />Convidar amigos</button>
					{/if}
				</div>
				{#if full && !drawn}<p class="hint">Esse amigo oculto já tem {group.max_members} pessoas.</p>{/if}
				<ul>
					{#each group.members as m (m.id)}
						{@const isOpen = open.has(m.id)}
						<li>
							<div class="member">
								{#if m.wishlist}
									<button class="row" onclick={() => toggle(m)} aria-expanded={isOpen}>
										<Avatar user={m} size={40} />
										<span class="who">
											<strong>{m.name}{m.id === me ? ' (você)' : ''}</strong>
											<span class="muted">@{m.handle}{#if m.is_organizer}<span class="tag">organiza</span>{/if}</span>
											<span class="has">{isOpen ? 'Lista de desejos' : 'tem lista de desejos'}</span>
										</span>
										<span class="chev" class:up={isOpen} aria-hidden="true"><Icon name="next" size={18} /></span>
									</button>
								{:else}
									<div class="row">
										<Avatar user={m} size={40} />
										<span class="who">
											<strong>{m.name}{m.id === me ? ' (você)' : ''}</strong>
											<span class="muted">@{m.handle}{#if m.is_organizer}<span class="tag">organiza</span>{/if}</span>
											<span class="none">sem lista ainda</span>
										</span>
									</div>
								{/if}
								{#if isOrganizer && !drawn && m.id !== me}
									<button class="icon-btn" onclick={() => askRemove(m)} aria-label="Tirar {m.name} do amigo oculto">
										<Icon name="trash" size={20} />
									</button>
								{/if}
							</div>
							{#if isOpen && m.wishlist}
								<p class="wishlist">{m.wishlist}</p>
							{/if}
						</li>
					{/each}
				</ul>
			</section>

			<section class="card" aria-labelledby="wish-title">
				<h2 id="wish-title">Sua lista de desejos</h2>
				<form onsubmit={saveWish}>
					<label for="wish" class="muted">Ideias de presente, tamanhos, o que você não quer… Todo mundo do grupo vê.</label>
					<textarea id="wish" class="input" rows="4" maxlength="500" bind:value={wish} placeholder="Livro, camiseta M, chocolate amargo…"
					></textarea>
					<div class="wish-foot">
						<span class="count muted" class:near={wishLength > 450}>{wishLength}/500</span>
						{#if wishDone}<span class="saved" role="status"><Icon name="check" size={16} />Salvo</span>{/if}
						<button class="btn btn-primary small" disabled={savingWish || wish === wishSaved}>{savingWish ? 'Salvando…' : 'Salvar'}</button>
					</div>
					{#if wishError}<p class="error" role="alert">{wishError}</p>{/if}
				</form>
			</section>

			{#if group.photos === 'soon'}
				<section class="card soon" aria-labelledby="soon-title">
					<h2 id="soon-title"><Icon name="camera" size={20} />Fotos da troca</h2>
					<p class="muted">
						No dia da troca, mande aqui as fotos e vídeos dos presentes. Eles vão para um álbum no Albums só de quem participa.
					</p>
				</section>
			{/if}

			<div class="danger">
				{#if isOrganizer && drawn && !group.exchange_open}
					<button class="btn btn-ghost btn-block" onclick={askUndo}><Icon name="rotate" size={18} />Desfazer sorteio</button>
				{/if}
				{#if isOrganizer}
					<button class="btn btn-ghost btn-block red" onclick={askDelete}><Icon name="trash" size={18} />Apagar amigo oculto</button>
				{:else if !drawn}
					<button class="btn btn-ghost btn-block" onclick={askLeave}><Icon name="door" size={18} />Sair do amigo oculto</button>
				{/if}
			</div>
		{/if}
	{/if}
</main>

{#if showInvite && group}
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
			{:else if friends.length === 0 && !inviteError}
				<p class="muted">Você ainda não tem amigos aqui. Mande o link abaixo ou <a href="/amigos">busque a galera pelo @</a>.</p>
			{:else}
				<ul class="friends">
					{#each friends as f (f.id)}
						<li>
							<Avatar user={f} size={40} />
							<span class="who"><strong>{f.name}</strong><span class="muted">@{f.handle}</span></span>
							{#if f.state === 'member'}
								<span class="tag-state">Participa</span>
							{:else if f.state === 'invited'}
								<span class="tag-state"><Icon name="check" size={16} />Convidado</span>
							{:else}
								<button class="btn btn-primary small" onclick={() => invite(f)} aria-label="Convidar {f.name}">Convidar</button>
							{/if}
						</li>
					{/each}
				</ul>
			{/if}
			{#if inviteError}<p class="error" role="alert">{inviteError}</p>{/if}
			{#if linkFailed}
				<button class="btn btn-ghost btn-block" onclick={loadLink}>
					<Icon name="rotate" size={18} />Tentar criar o link de novo
				</button>
			{:else}
				<button class="btn btn-ghost btn-block" onclick={shareLink} disabled={!inviteToken}>
					<Icon name="share" size={18} />{copied ? 'Link copiado' : inviteToken ? 'Mandar o link' : 'Preparando o link…'}
				</button>
			{/if}
			<p class="muted link-hint">Quem ainda não tem conta cria na hora, pelo link.</p>
			<button class="btn btn-primary btn-block" onclick={() => (showInvite = false)}>Pronto</button>
		</div>
	</div>
{/if}

{#if editing && group}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && (editing = false)} transition:fade={{ duration: ms(150) }}>
		<div
			class="sheet-card edit-card"
			role="dialog"
			aria-modal="true"
			aria-labelledby="edit-title"
			use:dialog={() => (editing = false)}
			in:fly={{ y: 40, duration: ms(220) }}
		>
			<h2 id="edit-title">Editar amigo oculto</h2>
			<SecretSantaForm
				initial={{ name: group.name, exchange_on: group.exchange_on, budget: group.budget, note: group.note }}
				today={group.today}
				submitLabel="Salvar"
				busyLabel="Salvando…"
				onsubmit={saveEdit}
				oncancel={() => (editing = false)}
			/>
		</div>
	</div>
{/if}

{#if confirm}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && !confirmBusy && (confirm = null)} transition:fade={{ duration: ms(150) }}>
		<div
			class="sheet-card"
			role="alertdialog"
			aria-modal="true"
			aria-labelledby="confirm-title"
			aria-describedby="confirm-text"
			use:dialog={() => {
				if (!confirmBusy) confirm = null;
			}}
			in:fly={{ y: 40, duration: ms(220) }}
		>
			<h2 id="confirm-title">{confirm.title}</h2>
			<p id="confirm-text" class="muted">{confirm.text}</p>
			{#if confirmError}<p class="error" role="alert">{confirmError}</p>{/if}
			<button class="btn btn-block {confirm.safe ? 'btn-primary' : 'btn-danger'}" onclick={runConfirm} disabled={confirmBusy}>
				{confirmBusy ? confirm.busy : confirm.action}
			</button>
			<button class="btn btn-ghost btn-block" onclick={() => (confirm = null)} disabled={confirmBusy}>Cancelar</button>
		</div>
	</div>
{/if}

<style>
	.santa {
		display: flex;
		flex-direction: column;
		gap: 18px;
		padding-bottom: calc(32px + var(--safe-bottom));
	}
	header {
		height: 44px;
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	header a {
		width: 44px;
		height: 44px;
		margin-left: -10px;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	h2 {
		margin: 0;
	}
	.small {
		height: 44px;
		padding: 0 12px;
		font-size: 14px;
		min-width: 44px;
	}
	.problem {
		display: flex;
		flex-direction: column;
		gap: 16px;
		align-items: center;
		text-align: center;
		margin-top: 60px;
	}
	.head {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.kicker {
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 12px;
		font-weight: 700;
		letter-spacing: 1px;
		text-transform: uppercase;
		color: var(--brand);
	}
	h1 {
		margin: 0;
		font-family: var(--display);
		font-weight: 400;
		font-size: 40px;
		letter-spacing: 1px;
		line-height: 1;
		overflow-wrap: anywhere;
	}
	.when,
	.budget {
		font-size: 15px;
		color: var(--text-2);
	}
	.note {
		margin-top: 4px;
		padding: 10px 12px;
		border-left: 3px solid var(--line-strong);
		background: var(--surface);
		border-radius: 0 var(--radius) var(--radius) 0;
		white-space: pre-line;
		overflow-wrap: anywhere;
		font-size: 15px;
	}
	.card {
		background: var(--surface);
		border-radius: var(--radius);
		padding: 14px 12px;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.card h2 {
		font-size: 18px;
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.next {
		flex-direction: row;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	.next p {
		margin-top: 2px;
		font-size: 14px;
	}
	.next .btn {
		flex-shrink: 0;
	}
	.hint {
		font-size: 13px;
		color: var(--muted);
		text-align: center;
	}
	.waiting {
		color: var(--text-2);
	}
	.invited {
		border-left: 3px solid var(--brand);
	}
	.invited h2 {
		font-size: 17px;
		line-height: 1.3;
	}
	.faces {
		display: flex;
		align-items: center;
		gap: 10px;
		flex-wrap: wrap;
	}
	.faces ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 4px;
	}
	.warn {
		color: #e8a317;
		font-size: 14px;
	}
	.two {
		display: flex;
		gap: 10px;
	}
	.two .btn {
		flex: 1;
	}
	.giftee {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.cover {
		min-height: 104px;
		border-radius: var(--radius);
		border: 2px dashed var(--brand);
		background:
			repeating-linear-gradient(45deg, rgba(229, 56, 59, 0.08) 0 12px, transparent 12px 24px),
			#1b0b0e;
		color: #fff;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 6px;
		padding: 12px 16px;
		font-size: 17px;
		font-weight: 700;
		cursor: pointer;
	}
	.cover .small {
		height: auto;
		padding: 0;
		font-size: 13px;
		font-weight: 400;
	}
	.revealed {
		border-radius: var(--radius);
		background: #1b0b0e;
		border: 2px solid var(--brand);
		padding: 14px 12px;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 10px;
		animation: gn-pop 0.35s ease-out;
	}
	.who-big {
		display: flex;
		align-items: center;
		gap: 12px;
		min-width: 0;
		max-width: 100%;
	}
	.who-big > span {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
	}
	.who-big strong {
		font-size: 22px;
		overflow-wrap: anywhere;
	}
	.revealed h3 {
		margin: 4px 0 0;
		font-size: 13px;
		text-transform: uppercase;
		letter-spacing: 1px;
		color: var(--muted);
	}
	.wishlist {
		white-space: pre-line;
		overflow-wrap: anywhere;
		font-size: 15px;
	}
	.members {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.section-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
		flex-wrap: wrap;
	}
	.members ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.members li {
		background: var(--surface);
		border-radius: var(--radius);
	}
	.member {
		display: flex;
		align-items: center;
	}
	.row {
		flex: 1;
		min-width: 0;
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 10px 12px;
		min-height: 64px;
		border: none;
		background: none;
		text-align: left;
		color: inherit;
		font: inherit;
		border-radius: var(--radius);
	}
	button.row {
		cursor: pointer;
	}
	button.row:not(:disabled):active {
		transform: none;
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
	.who .muted {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.tag {
		display: inline-block;
		margin-left: 6px;
		font-size: 10px;
		font-weight: 700;
		text-transform: uppercase;
		letter-spacing: 0.5px;
		background: var(--brand);
		color: #fff;
		padding: 2px 5px;
		border-radius: 3px;
		vertical-align: 1px;
	}
	.has {
		color: var(--ok);
		font-size: 12px;
	}
	.none {
		color: #8c8c8c;
		font-size: 12px;
	}
	.chev {
		display: flex;
		color: var(--muted);
		transform: rotate(90deg);
		transition: transform 0.15s ease;
	}
	.chev.up {
		transform: rotate(-90deg);
	}
	.members .wishlist {
		padding: 0 12px 12px 64px;
		color: var(--text-2);
	}
	.icon-btn {
		width: 44px;
		height: 44px;
		margin-right: 6px;
		flex-shrink: 0;
		border: none;
		background: none;
		color: var(--muted);
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		border-radius: var(--radius);
	}
	form {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	form label {
		font-size: 14px;
	}
	textarea.input {
		height: auto;
		min-height: 104px;
		padding: 12px 14px;
		resize: vertical;
		line-height: 1.4;
		font-family: inherit;
	}
	.wish-foot {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.count {
		font-size: 12px;
		font-variant-numeric: tabular-nums;
		margin-right: auto;
	}
	.count.near {
		color: #e8a317;
	}
	.saved {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 13px;
		color: var(--ok);
	}
	.soon h2 :global(svg) {
		color: var(--muted);
	}
	.danger {
		display: flex;
		flex-direction: column;
		gap: 8px;
		margin-top: 8px;
	}
	.red {
		color: var(--danger);
		border-color: rgba(255, 107, 107, 0.5);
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
		max-height: 92dvh;
		overflow-y: auto;
		overscroll-behavior: contain;
		background: var(--surface);
		border-radius: 16px 16px 0 0;
		padding: 24px 16px calc(20px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.sheet-card:focus {
		outline: none;
	}
	.sheet-card h2 {
		font-size: 20px;
	}
	.invite-card {
		overflow: hidden;
	}
	.link-hint {
		margin: -4px 0 0;
		font-size: 13px;
		text-align: center;
	}
	.friends {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
		overflow-y: auto;
		min-height: 0;
	}
	.friends li {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 56px;
	}
	.tag-state {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		font-size: 13px;
		color: var(--muted);
	}
	.btn-danger {
		background: var(--brand);
		color: #fff;
	}
	/* On desktop the sheet becomes a dialog in the middle of the screen. */
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			border-radius: 16px;
			padding-bottom: 24px;
		}
	}
</style>
