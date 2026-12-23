<script lang="ts">
	// A retrospective, from its first award to its last winner. It has four phases, and the page
	// is a different screen in each: open (everyone adds awards and brings friends), voting
	// (the host closed it: one vote per award), reveal (the host puts one award at a time on
	// stage, live for everyone: RetroStage) and done (who won what). The API decides everything;
	// the page follows it through the retrospective's own socket, which only sends refetch pokes.
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount, untrack } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { api, ApiError, type Retro, type RetroAward, type RetroFriend, type RetroMember } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import { haptic, ms, sound } from '$lib/feel.svelte';
	import { inbox, refreshInbox } from '$lib/inbox.svelte';
	import { inviteURL } from '$lib/invite-links';
	import { shareSheet } from '$lib/native';
	import { awardIdeas, nameList, people, podium, winnerVotes } from '$lib/retro';
	import { session } from '$lib/session.svelte';
	import { liveSocket } from '$lib/socket';
	import Avatar from '$lib/components/Avatar.svelte';
	import Confetti from '$lib/components/Confetti.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import RetroStage from '$lib/components/RetroStage.svelte';
	import RetroVoteSheet from '$lib/components/RetroVoteSheet.svelte';

	const id = $derived(page.params.id ?? '');
	const base = $derived(`/retrospectives/${id}`);

	let retro = $state<Retro | null>(null);
	let loadError = $state('');

	const me = $derived(session.me?.id ?? '');
	const isMember = $derived(retro?.state === 'member');
	const isHost = $derived(!!retro?.is_host && isMember);
	const status = $derived(retro?.status ?? 'open');
	const full = $derived(retro ? retro.members.length >= retro.max_members : false);
	const hostName = $derived(retro?.host.name.split(' ')[0] ?? '');
	// Who sent the invite, when it's in the inbox (the retrospective itself only names the host).
	const invitedBy = $derived(retro?.invite_id ? inbox.retroInvites.find((i) => i.id === retro?.invite_id)?.from : undefined);

	const myVotes = $derived(retro?.awards.filter((a) => a.my_vote).length ?? 0);
	const votedAll = $derived(!!retro && retro.awards.length > 0 && myVotes === retro.awards.length);
	const stillVoting = $derived(retro?.members.filter((m) => !m.voted) ?? []);
	const pending = $derived(retro?.awards.filter((a) => !a.revealed) ?? []);
	// The awards shown, the latest first.
	const shown = $derived(
		(retro?.awards.filter((a) => a.revealed) ?? []).sort((x, y) => (y.revealed_at ?? '').localeCompare(x.revealed_at ?? ''))
	);
	const onStage = $derived(retro?.stage_award_id ? (retro.awards.find((a) => a.id === retro?.stage_award_id) ?? null) : null);
	const ranking = $derived(retro && status === 'done' ? podium(retro) : []);
	// First to third place, with everyone who shares one. Someone alone in first stands in the middle.
	const onPodium = $derived(ranking.filter((r) => r.place <= 3));
	const soloFirst = $derived(ranking.length > 1 && ranking[1].place > 1);
	const byId = $derived(new Map(retro?.members.map((m) => [m.id, m]) ?? []));

	// Set when leaving the page on purpose (left, declined, deleted): a reload racing the
	// navigation would flash "not found".
	let gone = false;

	// Loads (pokes, coming back to the tab) and actions can overlap. Only an answer to a newer
	// request replaces the retrospective, so an old one arriving late never takes the reveal back.
	let issued = 0;
	let applied = 0;

	let confetti = $state<Confetti>();

	function apply(r: Retro) {
		const before = retro;
		// An award revealed while this page was open: its spin is owed, even with the stage aside.
		const staged = r.awards.find((a) => a.id === r.stage_award_id);
		if (before && before.id === r.id && staged?.revealed && before.stage_award_id === staged.id) {
			if (before.awards.some((a) => a.id === staged.id && !a.revealed)) owed = staged.id;
		}
		retro = r;
		if (before && before.id === r.id && before.status !== r.status) phaseChanged(before.status, r.status);
	}

	/** The retrospective as an action answered it: newer than any load still on its way. */
	function took(r: Retro) {
		applied = ++issued;
		apply(r);
	}

	async function load() {
		if (gone) return;
		const want = id;
		const seq = ++issued;
		try {
			const r = await api.get<Retro>(`/retrospectives/${want}`);
			if (want !== id || gone || seq < applied) return;
			applied = seq;
			apply(r);
			loadError = '';
		} catch (err) {
			if (want !== id || gone || seq < applied) return;
			if (!retro || (err instanceof ApiError && err.status === 404)) {
				retro = null;
				loadError = err instanceof ApiError ? err.message : 'Não deu para abrir essa retrospectiva.';
			}
		}
	}

	/** A phase change seen live: a sound for it, and the page back at the top, where it's said. */
	function phaseChanged(from: Retro['status'], to: Retro['status']) {
		voting = null;
		confirm = null;
		showInvite = false;
		if (to === 'voting' && from === 'open') {
			sound('turn');
			haptic('success');
		} else if (to === 'reveal') {
			sound('deploy');
			haptic('success');
		} else if (to === 'done') {
			sound('win');
			haptic('success');
			confetti?.burst(1.2);
		}
		window.scrollTo({ top: 0, behavior: 'smooth' });
	}

	// Another retrospective (the URL changed in place): start over.
	$effect(() => {
		void id;
		untrack(() => {
			retro = null;
			loadError = '';
			title = '';
			addError = '';
			inviteToken = '';
			linkFailed = false;
			copied = false;
			showInvite = false;
			friends = null;
			voting = null;
			aside = '';
			owed = '';
			opened = new Set();
			load();
		});
	});

	// Invited, joined, closed…: the person's socket pokes the inbox. Coming back to the tab also
	// reloads, since phones drop sockets in the background.
	let seenVersion = inbox.version;
	$effect(() => {
		const v = inbox.version;
		if (v !== seenVersion) {
			seenVersion = v;
			untrack(load);
		}
	});

	// The retrospective's own socket, while I'm in it and the page is open: every change pokes
	// it (the reveal above all, so every phone follows the host at once). Connecting, the first
	// time or after a drop, reloads too, since pokes sent while it was down are lost.
	$effect(() => {
		if (!isMember) return;
		const path = `/api/retrospectives/${id}/ws`;
		const socket = untrack(() =>
			liveSocket(path, {
				onMessage: (msg) => {
					if (msg.type === 'retro') load();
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
			took(await api.post<Retro>(`${base}/join`));
			haptic('success');
			sound('join');
			refreshInbox();
		} catch (err) {
			answerError = message(err);
		} finally {
			answering = false;
		}
	}

	async function decline() {
		if (!retro?.invite_id) return;
		answerError = '';
		answering = true;
		try {
			await api.post(`/retrospective-invites/${retro.invite_id}/decline`);
			gone = true;
			await goto('/', { replaceState: true });
			refreshInbox();
		} catch (err) {
			answerError = message(err);
			answering = false;
		}
	}

	// ---- Awards (while it's open) ----

	let title = $state('');
	let adding = $state(false);
	let addError = $state('');
	let titleInput = $state<HTMLInputElement>();
	// Ideas not on the list yet, a handful at a time.
	const ideas = $derived.by(() => {
		const have = new Set(retro?.awards.map((a) => a.title.toLowerCase()) ?? []);
		return awardIdeas.filter((i) => !have.has(i.toLowerCase())).slice(0, 5);
	});
	const awardsFull = $derived(retro ? retro.awards.length >= retro.max_awards : false);

	async function addAward(text: string) {
		if (adding || !text.trim()) return;
		addError = '';
		adding = true;
		try {
			took(await api.post<Retro>(`${base}/awards`, { title: text }));
			if (text === title) title = '';
			haptic('select');
		} catch (err) {
			addError = message(err);
			if (err instanceof ApiError && err.status === 409) load();
		} finally {
			adding = false;
		}
	}

	// The next idea slides into the place of the one just added: a second quick tap isn't for it.
	let ideaAt = 0;
	async function addIdea(idea: string) {
		if (performance.now() - ideaAt < 400) return;
		await addAward(idea);
		ideaAt = performance.now();
	}

	function submitAward(e: SubmitEvent) {
		e.preventDefault();
		addAward(title).then(() => titleInput?.focus({ preventScroll: true }));
	}

	// ---- Voting ----

	/** The award the voting sheet is open on, or null. */
	let voting = $state<string | null>(null);

	function openVote(awardId?: string) {
		if (!retro) return;
		voting = awardId ?? retro.awards.find((a) => !a.my_vote)?.id ?? retro.awards[0]?.id ?? null;
	}

	// ---- The reveal ----

	// The stage as someone who isn't the host put it aside (the award and whether it was shown):
	// it comes back by itself as soon as the stage changes.
	let aside = $state('');
	/** The award revealed while this page was open whose spin the stage hasn't shown yet. */
	let owed = $state('');
	const stageKey = $derived(onStage ? `${onStage.id}:${onStage.revealed}` : '');
	const stageUp = $derived(!!onStage && isMember && (isHost || aside !== stageKey));

	let staging = $state('');
	let stageError = $state('');

	async function reveal(action: 'start' | 'stage' | 'close', award = '') {
		if (staging) return;
		stageError = '';
		staging = award || action;
		try {
			took(await api.post<Retro>(`${base}/reveal`, { action, award_id: award }));
		} catch (err) {
			stageError = message(err);
			if (err instanceof ApiError && err.status === 409) load();
			throw err;
		} finally {
			staging = '';
		}
	}

	// The results of a shown award, opened by tapping it.
	let opened = $state(new Set<string>());
	function toggle(a: RetroAward) {
		const next = new Set(opened);
		if (next.has(a.id)) next.delete(a.id);
		else next.add(a.id);
		opened = next;
	}

	// ---- Inviting friends ----

	let showInvite = $state(false);
	let friends = $state<RetroFriend[] | null>(null);
	let inviteError = $state('');
	// My invite link: anyone who opens it can join, creating an account on the way.
	let inviteToken = $state('');
	let linkFailed = $state(false);
	let copied = $state(false);

	// Fetched when the sheet opens, so the share sheet opens right on the tap (iOS refuses it
	// after a wait).
	function loadLink() {
		linkFailed = false;
		const forRetro = id;
		api
			.post<{ token: string }>(`${base}/link`)
			.then((l) => {
				if (forRetro === id) inviteToken = l.token;
			})
			.catch(() => {
				if (forRetro === id) linkFailed = true;
			});
	}

	async function openInvite() {
		showInvite = true;
		inviteError = '';
		friends = null;
		if (!inviteToken) loadLink();
		try {
			friends = await api.get<RetroFriend[]>(`${base}/friends`);
		} catch (err) {
			friends = [];
			inviteError = message(err);
		}
	}

	async function shareLink() {
		if (!retro || !inviteToken) return;
		const url = inviteURL(inviteToken);
		const shared = await shareSheet({ title: 'Retrospectiva', text: `Bora para a retrospectiva “${retro.name}”? Crie prêmios e vote.`, url });
		if (shared === 'shared' || shared === 'cancelled') return; // done, or closed the share sheet
		try {
			await navigator.clipboard.writeText(url);
			copied = true;
			setTimeout(() => (copied = false), 2000);
		} catch {
			inviteError = `Copie o link: ${url}`;
		}
	}

	async function invite(f: RetroFriend) {
		inviteError = '';
		try {
			const r = await api.post<{ state: RetroFriend['state'] }>(`${base}/invites`, { user_id: f.id });
			f.state = r.state;
		} catch (err) {
			inviteError = message(err);
		}
	}

	// ---- Renaming (the host) ----

	let renaming = $state(false);
	let newName = $state('');
	let renameBusy = $state(false);
	let renameError = $state('');

	function openRename() {
		newName = retro?.name ?? '';
		renameError = '';
		renaming = true;
	}

	async function rename(e: SubmitEvent) {
		e.preventDefault();
		renameError = '';
		renameBusy = true;
		try {
			took(await api.patch<Retro>(base, { name: newName }));
			renaming = false;
		} catch (err) {
			renameError = message(err);
		} finally {
			renameBusy = false;
		}
	}

	// ---- Confirmations ----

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

	function askClose() {
		if (!retro) return;
		ask({
			title: 'Fechar a sala e abrir a votação?',
			text: `A partir daqui ninguém entra e os prêmios não mudam: ${people(retro.members.length)} votam em ${retro.awards.length === 1 ? '1 prêmio' : `${retro.awards.length} prêmios`}. Se faltar alguém, dá para reabrir antes da revelação.`,
			action: 'Fechar e abrir a votação',
			busy: 'Fechando…',
			safe: true,
			run: async () => took(await api.post<Retro>(`${base}/close`))
		});
	}

	function askReopen() {
		ask({
			title: 'Reabrir a sala?',
			text: 'A votação para, e dá para chamar mais gente e mexer nos prêmios. Os votos já dados continuam valendo.',
			action: 'Reabrir',
			busy: 'Reabrindo…',
			safe: true,
			run: async () => took(await api.del<Retro>(`${base}/close`))
		});
	}

	function askStart() {
		const waiting = stillVoting.length
			? `Ainda não ${stillVoting.length === 1 ? 'votou' : 'votaram'} em tudo: ${nameList(stillVoting, me)}. `
			: 'Todo mundo já votou em tudo. ';
		ask({
			title: 'Começar a revelação?',
			text: `${waiting}A votação encerra agora e não dá para voltar atrás.`,
			action: 'Começar a revelação',
			busy: 'Começando…',
			safe: true,
			run: () => reveal('start')
		});
	}

	function askDeleteAward(a: RetroAward) {
		ask({
			title: `Apagar “${a.title}”?`,
			text: 'O prêmio sai da lista para todo mundo.',
			action: 'Apagar prêmio',
			busy: 'Apagando…',
			run: async () => took(await api.del<Retro>(`${base}/awards/${a.id}`))
		});
	}

	function askRemove(m: RetroMember) {
		ask({
			title: `Tirar ${m.name} da retrospectiva?`,
			text: 'Os prêmios que criou continuam. Dá para convidar de novo enquanto a sala estiver aberta.',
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
			title: 'Sair da retrospectiva?',
			text: 'Os prêmios que você criou continuam. Para voltar, alguém da sala precisa te convidar de novo.',
			action: 'Sair',
			busy: 'Saindo…',
			run: async () => {
				await api.post(`${base}/leave`);
				gone = true;
				await goto('/retrospectivas', { replaceState: true });
			}
		});
	}

	function askDelete() {
		if (!retro) return;
		ask({
			title: `Apagar ${retro.name}?`,
			text: 'Some para todo mundo, com os prêmios, os votos e os vencedores.',
			action: 'Apagar retrospectiva',
			busy: 'Apagando…',
			run: async () => {
				await api.del(base);
				gone = true;
				await goto('/retrospectivas', { replaceState: true });
			}
		});
	}

	const steps = [
		{ key: 'open', label: 'Prêmios' },
		{ key: 'voting', label: 'Votação' },
		{ key: 'reveal', label: 'Revelação' }
	] as const;
	const stepAt = $derived(status === 'open' ? 0 : status === 'voting' ? 1 : status === 'reveal' ? 2 : 3);
</script>

<svelte:head><title>{retro ? `${retro.name} · ` : ''}Retrospectiva · Games Night</title></svelte:head>

{#snippet winnerRow(a: RetroAward, i: number)}
	{@const isOpen = opened.has(a.id)}
	<li class="won" class:mine={a.winners.some((u) => u.id === me)} style="--i: {i}">
		<button class="won-row" onclick={() => toggle(a)} aria-expanded={isOpen} disabled={a.results.length < 2}>
			<span class="won-faces">
				{#if a.winners.length}
					{#each a.winners.slice(0, 2) as u (u.id)}<Avatar user={u} size={44} radius={22} />{/each}
				{:else}
					<span class="no-face"><Icon name="trophy" size={20} /></span>
				{/if}
			</span>
			<span class="won-text">
				<span class="won-title">{a.title}</span>
				<strong>{a.winners.length ? nameList(a.winners, me) : 'Ninguém votou'}</strong>
				{#if a.winners.length}
					<span class="muted small">{a.winners.length > 1 ? 'Empate · ' : ''}{winnerVotes(a)}</span>
				{/if}
			</span>
			{#if a.results.length > 1}<span class="chev" class:up={isOpen} aria-hidden="true"><Icon name="next" size={18} /></span>{/if}
		</button>
		{#if isOpen}
			<ol class="tally" aria-label="Votos de {a.title}">
				{#each a.results as r (r.user.id)}
					<li>
						<Avatar user={r.user} size={24} radius={12} />
						<span class="tally-name">{r.user.id === me ? 'Você' : r.user.name}</span>
						<span class="tally-bar"><span style="width: {(r.votes / (a.results[0]?.votes || 1)) * 100}%"></span></span>
						<span class="tally-n">{r.votes}</span>
					</li>
				{/each}
			</ol>
		{/if}
	</li>
{/snippet}

<main class="page retro" class:wide={isMember}>
	<header>
		<a href="/retrospectivas" aria-label="Voltar às retrospectivas"><Icon name="back" /></a>
		{#if isHost}
			<button class="btn btn-ghost small" onclick={openRename}><Icon name="edit" size={18} />Renomear</button>
		{/if}
	</header>

	{#if loadError}
		<div class="problem">
			<p>{loadError}</p>
			<a class="btn btn-primary" href="/retrospectivas">Ver suas retrospectivas</a>
		</div>
	{:else if !retro}
		<p class="muted">Carregando…</p>
	{:else}
		<div class="head">
			<p class="kicker"><Icon name="trophy" size={16} />Retrospectiva</p>
			<h1>{retro.name}</h1>
			<p class="sub">Host: {retro.host.name} · {people(retro.members.length)}</p>
			{#if isMember}
				<ol class="steps" aria-label="Etapas">
					{#each steps as s, i (s.key)}
						<li class:on={i === stepAt} class:past={i < stepAt} aria-current={i === stepAt ? 'step' : undefined}>
							<span class="step-n">{#if i < stepAt}<Icon name="check" size={12} />{:else}{i + 1}{/if}</span>{s.label}
						</li>
					{/each}
				</ol>
			{/if}
		</div>

		{#if retro.state === 'invited'}
			<!-- A pending invite: a look before joining, without the awards. -->
			<section class="card invited" aria-labelledby="invited-title">
				<h2 id="invited-title">
					{invitedBy ? `${invitedBy.name} te chamou para esta retrospectiva` : 'Você foi chamado para esta retrospectiva'}
				</h2>
				<p class="muted">
					Todo mundo cria prêmios ({awardIdeas[0].toLowerCase()}, {awardIdeas[3].toLowerCase()}…), vota em segredo e o host revela os
					vencedores.
				</p>
				<div class="faces">
					<ul aria-label="Quem participa">
						{#each retro.members.slice(0, 10) as m (m.id)}
							<li><Avatar user={m} size={36} /><span class="sr-only">{m.name}</span></li>
						{/each}
					</ul>
					<span class="muted">{people(retro.members.length)}{retro.award_count ? ` · ${retro.award_count === 1 ? '1 prêmio' : `${retro.award_count} prêmios`}` : ''}</span>
				</div>
				{#if status !== 'open'}
					<p class="warn">A sala já fechou para a votação. Peça para o host reabrir para você entrar.</p>
				{/if}
				{#if answerError}<p class="error" role="alert">{answerError}</p>{/if}
				<div class="two">
					<button class="btn btn-ghost" onclick={decline} disabled={answering}>Recusar</button>
					<button class="btn btn-primary" onclick={join} disabled={answering || status !== 'open'}>
						<Icon name="check" size={18} />Participar
					</button>
				</div>
			</section>
		{:else}
			<div class="cols">
				<div class="main">
					{#if status === 'open'}
						{#if isHost && retro.members.length < retro.min_members}
							<!-- What can be done now comes first: closing the room comes once it's possible. -->
							<section class="card action next" aria-labelledby="call-title">
								<div>
									<h2 id="call-title">Chame a galera</h2>
									<p class="muted">Com mais gente na sala, dá para votar. Vá criando os prêmios.</p>
								</div>
								<button class="btn btn-primary small" onclick={openInvite}><Icon name="userplus" size={18} />Convidar</button>
							</section>
						{:else if !isHost}
							<p class="card waiting">
								<span class="live" aria-hidden="true"></span>Crie os prêmios que quiser. Quando {hostName} fechar a sala, a votação começa.
							</p>
						{/if}

						<section class="awards" aria-labelledby="awards-title">
							<h2 id="awards-title" class="row-title">Prêmios <span class="muted">· {retro.awards.length}</span></h2>
							{#if !awardsFull}
								<form class="add" onsubmit={submitAward}>
									<label for="award-title" class="sr-only">Novo prêmio</label>
									<input
										id="award-title"
										class="input"
										maxlength="60"
										bind:value={title}
										bind:this={titleInput}
										placeholder="Quem mais…"
										autocomplete="off"
										enterkeyhint="done"
									/>
									<button class="btn btn-primary" disabled={adding || !title.trim()} aria-label="Criar prêmio"><Icon name="plus" size={20} /></button>
								</form>
								{#if ideas.length}
									<div class="ideas" role="group" aria-label="Ideias de prêmios">
										{#each ideas as idea (idea)}
											<button class="chip" onclick={() => addIdea(idea)} disabled={adding}><Icon name="plus" size={14} />{idea}</button>
										{/each}
									</div>
								{/if}
							{:else}
								<p class="hint">Essa retrospectiva já tem {retro.max_awards} prêmios.</p>
							{/if}
							{#if addError}<p class="error" role="alert">{addError}</p>{/if}
							{#if retro.awards.length}
								<ul class="award-list">
									{#each retro.awards as a (a.id)}
										<li class="award">
											<span class="cup" aria-hidden="true"><Icon name="trophy" size={18} /></span>
											<span class="award-text">
												<strong>{a.title}</strong>
												{#if a.created_by}<span class="muted small">por {a.created_by.id === me ? 'você' : a.created_by.name}</span>{/if}
											</span>
											{#if a.can_delete}
												<button class="icon-btn" onclick={() => askDeleteAward(a)} aria-label="Apagar o prêmio {a.title}">
													<Icon name="trash" size={20} />
												</button>
											{/if}
										</li>
									{/each}
								</ul>
							{:else}
								<p class="empty">Nenhum prêmio ainda. Escreva o primeiro ou toque numa ideia.</p>
							{/if}
						</section>

						<!-- After the awards: above them, it would push the form down when the first one is created. -->
						{#if isHost && retro.members.length >= retro.min_members}
							{#if retro.awards.length}
								<section class="card action" aria-labelledby="close-title">
									<h2 id="close-title"><Icon name="lock" size={20} />Fechar a sala</h2>
									<p class="muted">Quando todo mundo tiver entrado e criado os prêmios, feche a sala: aí começa a votação.</p>
									<button class="btn btn-primary btn-block" onclick={askClose}>Fechar e abrir a votação</button>
								</section>
							{:else}
								<p class="card waiting">Com pelo menos um prêmio, você fecha a sala e a votação começa.</p>
							{/if}
						{/if}
					{:else if status === 'voting'}
						<section class="card action vote-card" class:all={votedAll} aria-labelledby="vote-title">
							<h2 id="vote-title"><Icon name="star" size={20} />{votedAll ? 'Você votou em tudo' : 'A votação está aberta'}</h2>
							<p class="muted">
								{votedAll
									? `Dá para mudar seus votos até ${isHost ? 'você começar' : `${hostName} começar`} a revelação.`
									: 'Em cada prêmio, vote em uma pessoa da sala. Seu voto é secreto.'}
							</p>
							<div class="progress" role="progressbar" aria-valuemin="0" aria-valuemax={retro.awards.length} aria-valuenow={myVotes} aria-label="Seus votos">
								<span style="width: {(myVotes / Math.max(1, retro.awards.length)) * 100}%"></span>
							</div>
							<p class="progress-text">{myVotes} de {retro.awards.length} votados</p>
							{#if !votedAll}
								<button class="btn btn-primary btn-block" onclick={() => openVote()}>
									{myVotes ? 'Continuar votando' : 'Votar'}<Icon name="next" size={18} />
								</button>
							{/if}
						</section>

						{#if isHost}
							<section class="card" aria-labelledby="start-title">
								<h2 id="start-title"><Icon name="play" size={18} />Revelação</h2>
								<p class="muted">
									{stillVoting.length
										? `${stillVoting.length === 1 ? 'Falta' : 'Faltam'} ${people(stillVoting.length)} terminar de votar.`
										: 'Todo mundo já votou em tudo.'}
									Quando quiser, comece: você revela um prêmio por vez, na ordem que escolher.
								</p>
								<button class="btn btn-block {stillVoting.length ? 'btn-ghost' : 'btn-primary'}" onclick={askStart}>Começar a revelação</button>
							</section>
						{/if}

						<section class="awards" aria-labelledby="awards-title">
							<h2 id="awards-title" class="row-title">Seus votos</h2>
							<ul class="award-list">
								{#each retro.awards as a (a.id)}
									{@const pick = byId.get(a.my_vote)}
									<li>
										<button class="award pick" class:todo={!pick} onclick={() => openVote(a.id)}>
											<span class="award-text">
												<strong>{a.title}</strong>
												<span class="small" class:muted={!!pick}>{pick ? `Seu voto: ${pick.id === me ? 'você' : pick.name}` : 'Toque para votar'}</span>
											</span>
											{#if pick}<Avatar user={pick} size={36} radius={18} />{:else}<span class="todo-dot" aria-hidden="true"></span>{/if}
										</button>
									</li>
								{/each}
							</ul>
						</section>
					{:else if status === 'reveal'}
						<section class="card action live-card" aria-labelledby="live-title">
							<h2 id="live-title"><span class="live" aria-hidden="true"></span>Revelação ao vivo</h2>
							{#if onStage && !stageUp}
								<p class="muted">Tem um prêmio no palco: {onStage.title}.</p>
								<button class="btn btn-primary btn-block" onclick={() => (aside = '')}>Voltar ao palco</button>
							{:else if isHost}
								<p class="muted">Escolha o prêmio para levar ao palco. Todo mundo acompanha junto, cada um na sua tela.</p>
							{:else}
								<p class="muted">{hostName} está escolhendo o próximo prêmio. Fique por aqui: ele aparece na sua tela.</p>
							{/if}
							<p class="progress-text">{shown.length} de {retro.awards.length} revelados</p>
						</section>

						{#if pending.length}
							<section class="awards" aria-labelledby="pending-title">
								<h2 id="pending-title" class="row-title">{isHost ? 'Falta revelar' : 'Ainda em segredo'} <span class="muted">· {pending.length}</span></h2>
								{#if stageError}<p class="error" role="alert">{stageError}</p>{/if}
								<ul class="award-list">
									{#each pending as a (a.id)}
										<li>
											{#if isHost}
												<button class="award pick stage-btn" onclick={() => reveal('stage', a.id).catch(() => {})} disabled={!!staging}>
													<span class="cup" aria-hidden="true"><Icon name="trophy" size={18} /></span>
													<span class="award-text"><strong>{a.title}</strong></span>
													<span class="go">{staging === a.id ? 'Abrindo…' : 'Levar ao palco'}<Icon name="next" size={16} /></span>
												</button>
											{:else}
												<div class="award sealed">
													<span class="cup" aria-hidden="true"><Icon name="lock" size={16} /></span>
													<span class="award-text"><strong>{a.title}</strong></span>
												</div>
											{/if}
										</li>
									{/each}
								</ul>
							</section>
						{/if}

						{#if shown.length}
							<section class="awards" aria-labelledby="shown-title">
								<h2 id="shown-title" class="row-title">Já revelados</h2>
								<ul class="winners">
									{#each shown as a, i (a.id)}{@render winnerRow(a, i)}{/each}
								</ul>
							</section>
						{/if}
					{:else}
						<section class="finale" aria-labelledby="finale-title">
							<span class="finale-cup" aria-hidden="true"><Icon name="trophy" size={40} /></span>
							<h2 id="finale-title">Os premiados</h2>
							<p class="muted">{retro.awards.length === 1 ? '1 prêmio entregue' : `${retro.awards.length} prêmios entregues`} · {people(retro.members.length)}</p>
							{#if ranking.length}
								<ol class="podium" aria-label="Quem mais levou prêmios">
									{#each onPodium as r, i (r.user.id)}
										{@const top = r.place === 1}
										<li class:top style="--i: {i}; order: {soloFirst && i < 2 ? 1 - i : i}">
											<Avatar user={r.user} size={top ? 64 : 52} radius={top ? 32 : 26} />
											<strong>{r.user.id === me ? 'Você' : r.user.name.split(' ')[0]}</strong>
											<span class="muted small">{r.wins === 1 ? '1 prêmio' : `${r.wins} prêmios`}</span>
										</li>
									{/each}
								</ol>
							{/if}
						</section>

						<section class="awards" aria-labelledby="all-title">
							<h2 id="all-title" class="row-title">Quem levou o quê</h2>
							<ul class="winners">
								{#each retro.awards as a, i (a.id)}{@render winnerRow(a, i)}{/each}
							</ul>
						</section>
					{/if}
				</div>

				<div class="side">
					<section class="members" aria-labelledby="members-title">
						<div class="section-head">
							<h2 id="members-title" class="row-title">Quem participa <span class="muted">· {retro.members.length}</span></h2>
							{#if status === 'open'}
								<button class="btn btn-ghost small" onclick={openInvite} disabled={full}><Icon name="userplus" size={18} />Convidar</button>
							{/if}
						</div>
						{#if full && status === 'open'}<p class="hint">Essa retrospectiva já tem {retro.max_members} pessoas.</p>{/if}
						<ul>
							{#each retro.members as m (m.id)}
								<li class="member">
									<Avatar user={m} size={40} />
									<span class="who">
										<strong>{m.name}{m.id === me ? ' (você)' : ''}</strong>
										<span class="muted">@{m.handle}{#if m.is_host}<span class="tag">host</span>{/if}</span>
									</span>
									{#if status === 'voting'}
										{#if m.voted}
											<span class="voted"><Icon name="check" size={16} />Votou</span>
										{:else}
											<span class="voting">votando…</span>
										{/if}
									{/if}
									{#if isHost && status === 'open' && m.id !== me}
										<button class="icon-btn" onclick={() => askRemove(m)} aria-label="Tirar {m.name} da retrospectiva">
											<Icon name="trash" size={20} />
										</button>
									{/if}
								</li>
							{/each}
						</ul>
					</section>

					<div class="danger">
						{#if isHost && status === 'voting'}
							<button class="btn btn-ghost btn-block" onclick={askReopen}><Icon name="rotate" size={18} />Reabrir a sala</button>
						{/if}
						{#if isHost}
							<button class="btn btn-ghost btn-block red" onclick={askDelete}><Icon name="trash" size={18} />Apagar retrospectiva</button>
						{:else if status === 'open'}
							<button class="btn btn-ghost btn-block" onclick={askLeave}><Icon name="door" size={18} />Sair da retrospectiva</button>
						{/if}
					</div>
				</div>
			</div>
		{/if}
	{/if}
</main>

<Confetti bind:this={confetti} />

{#if retro && stageUp && onStage}
	<RetroStage
		{retro}
		award={onStage}
		{isHost}
		{me}
		live={owed === onStage.id}
		onrolled={(awardId) => {
			if (owed === awardId) owed = '';
		}}
		onupdate={took}
		onstale={load}
		onhide={() => (aside = stageKey)}
	/>
{/if}

{#if voting && retro && status === 'voting'}
	<RetroVoteSheet {retro} start={voting} {me} onupdate={took} onstale={load} onclose={() => (voting = null)} />
{/if}

{#if showInvite && retro}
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
				<button class="btn btn-ghost btn-block" onclick={loadLink}><Icon name="rotate" size={18} />Tentar criar o link de novo</button>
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

{#if renaming && retro}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && !renameBusy && (renaming = false)} transition:fade={{ duration: ms(150) }}>
		<div
			class="sheet-card"
			role="dialog"
			aria-modal="true"
			aria-labelledby="rename-title"
			use:dialog={() => (renaming = false)}
			in:fly={{ y: 40, duration: ms(220) }}
		>
			<h2 id="rename-title">Renomear retrospectiva</h2>
			<form class="rename" onsubmit={rename}>
				<div class="field">
					<label for="retro-name">Nome</label>
					<input id="retro-name" class="input" maxlength="60" bind:value={newName} autocomplete="off" />
				</div>
				{#if renameError}<p class="error" role="alert">{renameError}</p>{/if}
				<button class="btn btn-primary btn-block" disabled={renameBusy || !newName.trim()}>{renameBusy ? 'Salvando…' : 'Salvar'}</button>
				<button type="button" class="btn btn-ghost btn-block" onclick={() => (renaming = false)} disabled={renameBusy}>Cancelar</button>
			</form>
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
	.retro {
		display: flex;
		flex-direction: column;
		gap: 18px;
		padding-bottom: calc(32px + var(--safe-bottom));
	}
	/* On a phone the wide page is the usual column. */
	.retro.wide {
		max-width: 560px;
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
		font-size: 12px;
	}
	.btn.small {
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
		color: var(--gold);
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
	.sub {
		font-size: 15px;
		color: var(--text-2);
	}
	.steps {
		list-style: none;
		margin: 8px 0 0;
		padding: 0;
		display: flex;
		gap: 6px;
	}
	.steps li {
		flex: 1;
		min-width: 0;
		display: flex;
		align-items: center;
		gap: 6px;
		padding: 8px 8px;
		border-radius: var(--radius);
		background: var(--surface);
		border-bottom: 3px solid transparent;
		font-size: 13px;
		font-weight: 600;
		color: var(--muted);
		white-space: nowrap;
	}
	.steps li.on {
		color: #fff;
		border-bottom-color: var(--gold);
	}
	.steps li.past {
		color: var(--text-2);
	}
	.step-n {
		width: 20px;
		height: 20px;
		flex-shrink: 0;
		border-radius: 50%;
		background: var(--surface-2);
		font-size: 11px;
		font-weight: 700;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.on .step-n {
		background: var(--gold);
		color: #2a1c02;
	}
	.past .step-n {
		background: rgba(70, 211, 105, 0.2);
		color: var(--ok);
	}
	.cols,
	.main,
	.side {
		display: flex;
		flex-direction: column;
		gap: 18px;
		min-width: 0;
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
	.card h2 :global(svg) {
		color: var(--gold);
		flex-shrink: 0;
	}
	.action {
		border-left: 3px solid var(--gold);
		background: linear-gradient(100deg, rgba(227, 179, 65, 0.1), var(--surface) 70%);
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
		flex-direction: row;
		align-items: center;
		gap: 10px;
		color: var(--text-2);
	}
	.live {
		width: 9px;
		height: 9px;
		flex-shrink: 0;
		border-radius: 50%;
		background: var(--brand);
		animation: live 1.3s ease-in-out infinite;
	}
	@keyframes live {
		50% {
			opacity: 0.25;
		}
	}
	.invited {
		border-left: 3px solid var(--gold);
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

	/* ---- Awards ---- */
	.awards,
	.members {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.add {
		display: flex;
		gap: 8px;
	}
	.add .input {
		flex: 1;
		min-width: 0;
	}
	.add .btn {
		width: 52px;
		height: 52px;
		padding: 0;
		flex-shrink: 0;
	}
	.ideas {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.chip {
		min-height: 44px;
		padding: 0 14px 0 11px;
		border-radius: 22px;
		border: 1px dashed var(--line-strong);
		background: none;
		color: var(--text-2);
		font-size: 13px;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		cursor: pointer;
	}
	.chip :global(svg) {
		color: var(--gold);
	}
	.empty {
		padding: 22px 12px;
		border: 1px dashed var(--line);
		border-radius: var(--radius);
		text-align: center;
		color: var(--muted);
		font-size: 14px;
	}
	.award-list,
	.winners,
	.members ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.award {
		width: 100%;
		min-height: 56px;
		padding: 8px 6px 8px 12px;
		border: none;
		border-radius: var(--radius);
		background: var(--surface);
		color: inherit;
		font: inherit;
		text-align: left;
		display: flex;
		align-items: center;
		gap: 12px;
	}
	li.award {
		animation: arrive 0.3s ease-out;
	}
	@keyframes arrive {
		from {
			opacity: 0;
			transform: translateY(-6px);
		}
	}
	.cup {
		width: 34px;
		height: 34px;
		flex-shrink: 0;
		border-radius: 50%;
		background: rgba(227, 179, 65, 0.14);
		color: var(--gold);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.award-text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.award-text strong {
		font-size: 15px;
		overflow-wrap: anywhere;
	}
	.icon-btn {
		width: 44px;
		height: 44px;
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
	.pick {
		padding-right: 12px;
		cursor: pointer;
	}
	.pick.todo {
		box-shadow: inset 3px 0 0 var(--gold);
	}
	.pick.todo .small {
		color: var(--gold);
		font-weight: 600;
	}
	.todo-dot {
		width: 10px;
		height: 10px;
		margin: 0 13px;
		border-radius: 50%;
		background: var(--gold);
	}
	.sealed .cup {
		background: var(--surface-2);
		color: var(--muted);
	}
	.go {
		display: flex;
		align-items: center;
		gap: 2px;
		font-size: 13px;
		font-weight: 700;
		color: var(--gold);
		white-space: nowrap;
	}
	.progress {
		height: 6px;
		border-radius: 3px;
		background: var(--surface-2);
		overflow: hidden;
	}
	.progress span {
		display: block;
		height: 100%;
		background: var(--gold);
		transition: width 0.35s ease;
	}
	.all .progress span {
		background: var(--ok);
	}
	.progress-text {
		font-size: 13px;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
		color: var(--text-2);
	}

	/* ---- Winners ---- */
	.won {
		background: var(--surface);
		border-radius: var(--radius);
		border: 1px solid transparent;
		animation: arrive 0.4s ease-out both;
		animation-delay: calc(min(var(--i), 12) * 0.05s);
	}
	.won.mine {
		border-color: rgba(227, 179, 65, 0.55);
	}
	.won-row {
		width: 100%;
		min-height: 68px;
		padding: 10px 12px;
		border: none;
		background: none;
		color: inherit;
		font: inherit;
		text-align: left;
		display: flex;
		align-items: center;
		gap: 12px;
		cursor: pointer;
	}
	.won-row:disabled {
		cursor: default;
		opacity: 1;
	}
	.won-faces {
		display: flex;
		flex-shrink: 0;
	}
	.won-faces > :global(.av) {
		border-radius: 50%;
		box-shadow: 0 0 0 2px var(--gold);
	}
	.won-faces > :global(.av + .av) {
		margin-left: -14px;
	}
	.no-face {
		width: 44px;
		height: 44px;
		border-radius: 50%;
		background: var(--surface-2);
		color: var(--muted);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.won-text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 1px;
	}
	.won-title {
		font-size: 12px;
		font-weight: 700;
		letter-spacing: 0.5px;
		text-transform: uppercase;
		color: var(--gold);
		overflow-wrap: anywhere;
	}
	.won-text strong {
		font-size: 16px;
		overflow-wrap: anywhere;
	}
	.chev {
		display: flex;
		color: var(--muted);
		transform: rotate(90deg);
		transition: transform 0.2s ease;
	}
	.chev.up {
		transform: rotate(-90deg);
	}
	.tally {
		list-style: none;
		margin: 0;
		padding: 2px 12px 12px;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.tally li {
		display: grid;
		grid-template-columns: 24px minmax(0, 1fr) minmax(0, 1fr) 20px;
		align-items: center;
		gap: 8px;
		font-size: 13px;
	}
	.tally-name {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.tally-bar {
		height: 6px;
		border-radius: 3px;
		background: var(--surface-2);
		overflow: hidden;
	}
	.tally-bar span {
		display: block;
		height: 100%;
		background: var(--gold);
	}
	.tally-n {
		text-align: right;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	.finale {
		border-radius: 12px;
		padding: 22px 12px 18px;
		background:
			radial-gradient(90% 80% at 50% 0%, rgba(227, 179, 65, 0.22), transparent 70%),
			var(--surface);
		border: 1px solid rgba(227, 179, 65, 0.4);
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		text-align: center;
	}
	.finale-cup {
		width: 72px;
		height: 72px;
		border-radius: 50%;
		background: linear-gradient(160deg, #fff3c4, var(--gold) 50%, #a8791c);
		color: #2a1c02;
		display: flex;
		align-items: center;
		justify-content: center;
		box-shadow: 0 0 30px rgba(227, 179, 65, 0.4);
		animation: gn-pop 0.5s ease-out;
	}
	.finale h2 {
		font-family: var(--display);
		font-weight: 400;
		font-size: 36px;
		letter-spacing: 1px;
		line-height: 1;
		margin-top: 6px;
	}
	.podium {
		list-style: none;
		margin: 14px 0 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: flex-end;
		justify-content: center;
		gap: 14px 18px;
	}
	.podium li {
		min-width: 0;
		max-width: 110px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 3px;
		animation: arrive 0.5s ease-out both;
		animation-delay: calc(min(var(--i), 12) * 0.12s);
	}
	.podium strong {
		max-width: 100%;
		font-size: 14px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.podium :global(.av) {
		border-radius: 50%;
		box-shadow: 0 0 0 2px var(--line-strong);
	}
	.podium .top :global(.av) {
		box-shadow:
			0 0 0 3px var(--gold),
			0 0 22px rgba(227, 179, 65, 0.5);
	}

	/* ---- Members ---- */
	.section-head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
		flex-wrap: wrap;
	}
	.member {
		min-height: 60px;
		padding: 8px 6px 8px 12px;
		border-radius: var(--radius);
		background: var(--surface);
		display: flex;
		align-items: center;
		gap: 12px;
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
		background: var(--gold);
		color: #2a1c02;
		padding: 2px 5px;
		border-radius: 3px;
		vertical-align: 1px;
	}
	.voted,
	.voting {
		margin-right: 8px;
		display: flex;
		align-items: center;
		gap: 4px;
		font-size: 13px;
		white-space: nowrap;
	}
	.voted {
		color: var(--ok);
		font-weight: 600;
	}
	.voting {
		color: var(--muted);
	}
	.danger {
		display: flex;
		flex-direction: column;
		gap: 10px;
		margin-top: 6px;
	}
	.red {
		color: var(--danger);
		border-color: rgba(255, 107, 107, 0.5);
	}

	/* ---- Sheets ---- */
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
		overflow-wrap: anywhere;
	}
	.rename {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.friends {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	.friends li {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 56px;
	}
	.tag-state {
		display: flex;
		align-items: center;
		gap: 4px;
		font-size: 13px;
		color: var(--muted);
		white-space: nowrap;
	}
	.link-hint {
		font-size: 13px;
		text-align: center;
	}

	/* Desktop: the awards on the left, the people on the right; sheets become dialogs. */
	@media (min-width: 900px) {
		.retro.wide {
			max-width: 1200px;
		}
		h1 {
			font-size: 52px;
		}
		.steps {
			max-width: 520px;
		}
		.cols {
			display: grid;
			grid-template-columns: minmax(0, 1fr) 360px;
			gap: 32px;
			align-items: start;
		}
		.side {
			position: sticky;
			top: 88px;
		}
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			border-radius: 16px;
			padding-bottom: 24px;
		}
	}
	@media (hover: hover) and (pointer: fine) {
		.chip:not(:disabled):hover {
			border-color: var(--gold);
			color: #fff;
		}
		.icon-btn:hover {
			color: var(--danger);
		}
		.pick:not(:disabled):hover,
		.won-row:not(:disabled):hover {
			background: var(--surface-2);
		}
	}
</style>
