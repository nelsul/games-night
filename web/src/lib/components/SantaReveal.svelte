<script lang="ts">
	// The reveal (revelação) of a drawn Secret Santa, on the exchange day. Like a real amigo
	// oculto: one person at a time gives hints about whom they drew while the others guess, then
	// it's revealed, and the person revealed goes next, following the draw's circle from the
	// organizer. Only the organizer moves it; everyone follows on their own phone (the page
	// refetches the group on each poke of its socket). Each step forward is also a full-screen
	// moment, like a match's announcements. When it's done, everyone sees who drew whom.
	import { tick, untrack } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { api, ApiError, type PublicUser, type SantaPair, type SantaReveal, type SecretSanta } from '$lib/api';
	import { Announcer, type Announcement } from '$lib/announcer.svelte';
	import { dialog } from '$lib/dialog';
	import { haptic, ms, reducedMotion, sound } from '$lib/feel.svelte';
	import Announcements from './Announcements.svelte';
	import Avatar from './Avatar.svelte';
	import Icon from './Icon.svelte';

	let {
		groupId,
		reveal,
		isOrganizer,
		me,
		members,
		onupdate,
		onstale
	}: {
		groupId: string;
		reveal: SantaReveal;
		/** Only the organizer gets the controls. */
		isOrganizer: boolean;
		/** My user id. */
		me: string;
		/** The group's members, for the faces of the full-screen moments. */
		members: PublicUser[];
		/** The group as the API answered a step change. */
		onupdate: (g: SecretSanta) => void;
		/** The reveal moved on elsewhere (a 409): fetch the group again. */
		onstale: () => void;
	} = $props();

	const RED = '#e5383b';
	const GREEN = '#46d369';

	const step = $derived(reveal.step);
	const last = $derived(2 * reveal.total);
	const giver = $derived(reveal.current?.giver ?? null);
	const giftee = $derived(reveal.current?.giftee ?? null);
	// Whose turn or pair this is, counting from 1: steps 2k+1 and 2k+2 are both person k+1.
	const position = $derived(reveal.done ? reveal.total : Math.ceil(step / 2));
	const newestFirst = $derived([...reveal.revealed].reverse());

	const people = $derived.by(() => {
		const all: Record<string, PublicUser> = {};
		for (const u of members) all[u.id] = u;
		for (const p of reveal.revealed) {
			all[p.giver.id] = p.giver;
			all[p.giftee.id] = p.giftee;
		}
		if (giver) all[giver.id] = giver;
		if (giftee) all[giftee.id] = giftee;
		return all;
	});

	const name = (u: PublicUser) => (u.id === me ? 'Você' : u.name);

	function pairTitle(from: PublicUser, to: PublicUser): string {
		if (from.id === me) return `Você tirou ${to.name}!`;
		if (to.id === me) return `${from.name} tirou você!`;
		return `${from.name} tirou ${to.name}!`;
	}

	function turnText(u: PublicUser): string {
		return u.id === me ? 'Dê dicas de quem você tirou.' : `${u.name} dá dicas de quem tirou. A galera tenta adivinhar.`;
	}

	// ---- The full-screen moments ----

	// Each moment belongs to its step: one queued for a step the reveal already left (the
	// organizer went on, or back) is dropped; the one on screen still gets its time.
	const announcer = new Announcer(() => String(reveal.step));

	function pairMoment(from: PublicUser, to: PublicUser, text?: string): Announcement {
		// The art snippet below draws both faces with an arrow; the ids travel in `art`.
		return { kicker: 'Amigo oculto', title: pairTitle(from, to), text, tone: GREEN, art: `pair:${from.id}:${to.id}`, hold: 6000 };
	}

	/** Shows the step the reveal is now at. oneStep: it came from the step right before. */
	function announce(r: SantaReveal, oneStep: boolean) {
		const phase = String(r.step);
		if (r.done) {
			const end = r.revealed[r.revealed.length - 1];
			if (oneStep && end) {
				announcer.push({ ...pairMoment(end.giver, end.giftee, 'Foi o último. Agora todo mundo vê quem tirou quem.'), phase });
			} else {
				announcer.push({ kicker: 'Amigo oculto', title: 'Todos revelados!', text: 'Veja quem tirou quem.', tone: GREEN, phase });
			}
			sound('win');
			haptic('success');
			return;
		}
		const c = r.current;
		if (!c) return;
		if (c.giftee) {
			announcer.push({ ...pairMoment(c.giver, c.giftee), phase });
			sound('reveal');
			haptic('success');
		} else {
			const mine = c.giver.id === me;
			announcer.push({
				kicker: 'Amigo oculto',
				title: mine ? 'Sua vez!' : `Vez de ${c.giver.name}`,
				text: turnText(c.giver),
				tone: RED,
				faces: [c.giver.id],
				phase
			});
			sound('turn');
			haptic(mine ? 'warning' : 'select');
		}
	}

	// The step last seen here (not reactive). Each step forward gets its moment; going back
	// doesn't. Opening the page mid-reveal shows only the current step, not the ones before.
	let seen: number | null = null;
	$effect(() => {
		const r = reveal;
		untrack(() => {
			const before = seen;
			seen = r.step;
			if (before === null) {
				if (r.step > 0 && !r.done) announce(r, false);
			} else if (r.step > before) {
				announce(r, r.step === before + 1);
			}
		});
	});

	// ---- The organizer's controls ----

	let busy = $state(false);
	let error = $state('');
	let askAll = $state(false);
	let section = $state<HTMLElement>();
	let controls = $state<HTMLElement>();

	async function go(to: number): Promise<boolean> {
		if (busy) return false;
		error = '';
		busy = true;
		try {
			// from: the step this page shows. If the reveal moved elsewhere meanwhile (another
			// phone, a double tap), the API refuses instead of moving it the wrong way.
			onupdate(await api.post<SecretSanta>(`/secret-santas/${groupId}/reveal`, { from: step, to }));
			show();
			return true;
		} catch (err) {
			// 409: the reveal already moved (a double tap, another phone): show where it is now.
			if (err instanceof ApiError && err.status === 409) onstale();
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			return false;
		} finally {
			busy = false;
		}
	}

	/** After a step, the card and its buttons are on screen whole, under the full-screen moment. */
	async function show() {
		await tick();
		const box = section?.getBoundingClientRect();
		const end = controls?.getBoundingClientRect().bottom ?? 0;
		if (!box || (box.top >= 0 && end <= window.innerHeight)) return;
		section?.scrollIntoView({ block: 'start', behavior: reducedMotion ? 'auto' : 'smooth' });
	}

	async function revealAll() {
		if (await go(last)) askAll = false;
	}
</script>

{#snippet pairArt(a: Announcement)}
	{@const ids = (a.art ?? '').split(':')}
	<span class="art-pair">
		<Avatar user={people[ids[1]] ?? { id: ids[1] ?? '', name: '?', avatar_url: '' }} size={80} radius={8} />
		<span class="art-arrow"><Icon name="arrow" size={36} /></span>
		<Avatar user={people[ids[2]] ?? { id: ids[2] ?? '', name: '?', avatar_url: '' }} size={80} radius={8} />
	</span>
{/snippet}

{#snippet pairRow(p: SantaPair)}
	<li class="pair" class:mine={p.giver.id === me || p.giftee.id === me}>
		<span class="side">
			<Avatar user={p.giver} size={32} />
			<span class="name">{name(p.giver)}</span>
		</span>
		<span class="arrow" aria-hidden="true"><Icon name="arrow" size={18} /></span>
		<span class="sr-only">tirou</span>
		<span class="side">
			<Avatar user={p.giftee} size={32} />
			<span class="name">{name(p.giftee)}</span>
		</span>
	</li>
{/snippet}

<section class="reveal" class:done={reveal.done} aria-labelledby="reveal-title" bind:this={section}>
	<div class="top">
		<h2 id="reveal-title"><Icon name="gift" size={20} />{reveal.done ? 'Quem tirou quem' : 'Revelação'}</h2>
		{#if step > 0 && !reveal.done}
			<span class="progress"><span class="sr-only">Pessoa </span>{position} de {reveal.total}</span>
		{/if}
	</div>
	{#if step > 0 && !reveal.done}
		<div class="bar" aria-hidden="true"><span style="width: {(reveal.revealed.length / reveal.total) * 100}%"></span></div>
	{/if}

	<!-- What's happening now; screen readers hear each new step. -->
	<div class="stage" aria-live="polite" aria-atomic="true">
		{#key step}
			{#if step === 0}
				<p class="intro">
					Quando todo mundo estiver junto, quem organiza começa a revelação: cada um conta quem tirou, um de cada vez.
				</p>
			{:else if reveal.done}
				<p class="sr-only">Todos os pares foram revelados.</p>
			{:else if giver && giftee}
				<div class="now got">
					<div class="faces">
						<Avatar user={giver} size={64} radius={8} />
						<span class="big-arrow" aria-hidden="true"><Icon name="arrow" size={28} /></span>
						<Avatar user={giftee} size={64} radius={8} />
					</div>
					<strong class="title">{pairTitle(giver, giftee)}</strong>
				</div>
			{:else if giver}
				<div class="now turn" class:mine={giver.id === me}>
					<Avatar user={giver} size={72} radius={8} />
					<strong class="title">{giver.id === me ? 'Sua vez!' : `Vez de ${giver.name}`}</strong>
					<p>{turnText(giver)}</p>
				</div>
			{/if}
		{/key}
	</div>

	<!-- The organizer's controls right under the card, so the main button stays in the same
	     place while the list of pairs below grows. -->
	{#if isOrganizer && !reveal.done}
		<div class="controls" bind:this={controls}>
			{#if step === 0}
				<button class="btn btn-primary btn-block big" onclick={() => go(1)} disabled={busy}>
					<Icon name="play" size={20} />Começar a revelação
				</button>
			{:else if step % 2 === 1}
				<button class="btn btn-primary btn-block big" onclick={() => go(step + 1)} disabled={busy}>
					<Icon name="eye" size={20} />{step + 1 === last ? 'Revelar o último' : 'Revelar'}
				</button>
			{:else}
				<button
					class="btn btn-primary btn-block big"
					onclick={() => go(step + 1)}
					disabled={busy}
					aria-describedby={giftee ? 'reveal-next' : undefined}
				>
					Próximo<Icon name="next" size={20} />
				</button>
				{#if giftee}
					<p id="reveal-next" class="hint">A seguir: vez de {giftee.name}</p>
				{/if}
			{/if}
			<div class="small-row">
				{#if reveal.can_back}
					<button class="btn btn-ghost small" onclick={() => go(step - 1)} disabled={busy}><Icon name="back" size={18} />Voltar</button>
				{/if}
				<button class="btn btn-ghost small" onclick={() => (askAll = true)} disabled={busy}>Revelar todos</button>
			</div>
			{#if error && !askAll}<p class="error" role="alert">{error}</p>{/if}
		</div>
	{/if}

	{#if reveal.done}
		<ul class="pairs" aria-label="Quem tirou quem">
			{#each reveal.revealed as p (p.giver.id)}{@render pairRow(p)}{/each}
		</ul>
	{:else if reveal.revealed.length}
		<div class="so-far">
			<h3 id="so-far-title">Já revelados</h3>
			<ul class="pairs" aria-labelledby="so-far-title">
				{#each newestFirst as p (p.giver.id)}{@render pairRow(p)}{/each}
			</ul>
		</div>
	{/if}
</section>

<Announcements {announcer} {people} art={pairArt} />

{#if askAll && !reveal.done}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && !busy && (askAll = false)} transition:fade={{ duration: ms(150) }}>
		<div
			class="sheet-card"
			role="alertdialog"
			aria-modal="true"
			aria-labelledby="all-title"
			aria-describedby="all-text"
			use:dialog={() => {
				if (!busy) askAll = false;
			}}
			in:fly={{ y: 40, duration: ms(220) }}
		>
			<h2 id="all-title">Mostrar todos os pares de uma vez?</h2>
			<p id="all-text" class="muted">Todo mundo vê na hora quem tirou quem, sem a vez de cada um.</p>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<button class="btn btn-primary btn-block" onclick={revealAll} disabled={busy}>{busy ? 'Revelando…' : 'Revelar todos'}</button>
			<button class="btn btn-ghost btn-block" onclick={() => (askAll = false)} disabled={busy}>Cancelar</button>
		</div>
	</div>
{/if}

<style>
	.reveal {
		scroll-margin-top: calc(8px + var(--safe-top));
		background:
			radial-gradient(120% 80% at 100% 0%, rgba(229, 56, 59, 0.14), transparent 60%),
			radial-gradient(100% 70% at 0% 100%, rgba(70, 211, 105, 0.08), transparent 60%),
			var(--surface);
		border: 1px solid rgba(229, 56, 59, 0.45);
		border-radius: var(--radius);
		padding: 14px 12px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.reveal.done {
		border-color: rgba(70, 211, 105, 0.45);
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	.top {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 10px;
	}
	h2 {
		margin: 0;
		font-size: 18px;
		display: flex;
		align-items: center;
		gap: 8px;
	}
	h2 :global(svg) {
		color: var(--brand);
	}
	.done h2 :global(svg) {
		color: var(--ok);
	}
	.progress {
		font-size: 14px;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
		color: var(--text-2);
		white-space: nowrap;
	}
	.bar {
		height: 4px;
		border-radius: 2px;
		background: var(--surface-2);
		overflow: hidden;
	}
	.bar span {
		display: block;
		height: 100%;
		background: var(--ok);
		transition: width 0.3s ease;
	}
	.intro {
		color: var(--text-2);
	}
	.now {
		border-radius: var(--radius);
		padding: 18px 12px;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 10px;
		/* A turn and a pair take the same room (a turn's, with its text), so the button below
		   stays under the finger from one step to the next. */
		min-height: 216px;
		text-align: center;
		animation: gn-pop 0.35s ease-out;
	}
	.now p {
		color: var(--text-2);
		font-size: 15px;
		max-width: 320px;
	}
	.turn {
		background: #1b0b0e;
		border: 2px solid var(--brand);
	}
	.turn.mine {
		animation:
			gn-pop 0.35s ease-out,
			gn-pulse 1.6s ease-in-out 0.35s 3;
	}
	.got {
		background: #0b1b10;
		border: 2px solid var(--ok);
	}
	.title {
		font-family: var(--display);
		font-weight: 400;
		font-size: 36px;
		letter-spacing: 1px;
		line-height: 1;
		overflow-wrap: anywhere;
	}
	.faces {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.big-arrow,
	.arrow {
		display: flex;
		color: var(--ok);
		flex-shrink: 0;
	}
	.so-far {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	h3 {
		margin: 0;
		font-size: 13px;
		text-transform: uppercase;
		letter-spacing: 1px;
		color: var(--muted);
	}
	.pairs {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.pair {
		display: flex;
		align-items: center;
		gap: 8px;
		min-height: 48px;
		padding: 8px 10px;
		border-radius: var(--radius);
		background: var(--bg);
		border: 1px solid transparent;
	}
	.pair.mine {
		border-color: var(--line-strong);
	}
	.side {
		flex: 1;
		min-width: 0;
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.name {
		min-width: 0;
		font-size: 15px;
		font-weight: 600;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.controls {
		display: flex;
		flex-direction: column;
		gap: 10px;
		margin-top: 2px;
	}
	.big {
		height: 56px;
		font-size: 17px;
	}
	.hint {
		margin-top: -4px;
		font-size: 13px;
		color: var(--muted);
		text-align: center;
	}
	.small-row {
		display: flex;
		gap: 10px;
	}
	.small-row .btn {
		flex: 1;
	}
	.small {
		height: 48px;
		padding: 0 12px;
		font-size: 15px;
	}
	/* The full-screen moment's art: giver, arrow, giftee. */
	.art-pair {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.art-pair > :global(.av) {
		border-radius: 8px;
		box-shadow: 0 0 0 3px var(--tone);
	}
	.art-arrow {
		display: flex;
		color: var(--tone);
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
	/* On desktop the sheet becomes a dialog in the middle of the screen. */
	@media (min-width: 900px) {
		.reveal {
			scroll-margin-top: calc(16px + var(--topbar));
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
</style>
