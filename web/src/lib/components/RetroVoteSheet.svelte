<script lang="ts">
	// Voting in a retrospective, one award at a time: the award on top, every member below, a
	// tap to vote. After a first vote in an award the sheet moves on by itself to the next one
	// still without a vote, so voting in all of them is one tap each. Tapping my choice again does
	// nothing (a double tap would lose the vote): a button of its own takes it back. Votes are
	// secret: nobody else sees them, before or after the reveal.
	import { untrack } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { api, ApiError, type Retro } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import { haptic, ms, sound } from '$lib/feel.svelte';
	import Avatar from './Avatar.svelte';
	import Icon from './Icon.svelte';

	let {
		retro,
		start,
		me,
		onupdate,
		onstale,
		onclose
	}: {
		retro: Retro;
		/** The award to open on. */
		start: string;
		/** My user id. */
		me: string;
		/** The retrospective as the API answered a vote. */
		onupdate: (r: Retro) => void;
		/** The voting isn't open any more (a 409): fetch it again. */
		onstale: () => void;
		onclose: () => void;
	} = $props();

	let at = $state(untrack(() => Math.max(0, retro.awards.findIndex((a) => a.id === start))));
	const total = $derived(retro.awards.length);
	const award = $derived(retro.awards[Math.min(at, total - 1)]);
	const voted = $derived(retro.awards.filter((a) => a.my_vote).length);
	const allDone = $derived(voted === total);

	let busy = $state(false);
	let error = $state('');
	let timer: ReturnType<typeof setTimeout> | undefined;

	function go(i: number) {
		clearTimeout(timer);
		error = '';
		at = Math.max(0, Math.min(total - 1, i));
	}

	/** The next award without a vote after this one, going around; -1 when there is none. */
	function nextOpen(from: number): number {
		for (let k = 1; k <= total; k++) {
			const i = (from + k) % total;
			if (!retro.awards[i].my_vote) return i;
		}
		return -1;
	}

	/** Votes for someone in the award shown; null takes my vote back. */
	async function vote(userId: string | null) {
		if (busy || !award || award.my_vote === (userId ?? '')) return;
		clearTimeout(timer);
		const here = at;
		const first = !award.my_vote;
		error = '';
		busy = true;
		try {
			onupdate(await api.put<Retro>(`/retrospectives/${retro.id}/awards/${award.id}/vote`, { user_id: userId }));
			if (!userId) return;
			haptic('select');
			sound('vote');
			// Only a first vote moves on: changing one stays, to look at it.
			if (!first) return;
			const next = nextOpen(here);
			if (next >= 0) {
				// Time to see the choice, and for a second tap to land here instead of on the next
				// award: it stays with reduced motion too.
				timer = setTimeout(() => {
					if (at === here) at = next;
				}, 520);
			} else {
				haptic('success');
			}
		} catch (err) {
			if (err instanceof ApiError && (err.status === 409 || err.status === 404)) onstale();
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}

	$effect(() => () => clearTimeout(timer));
</script>

<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && onclose()} transition:fade={{ duration: ms(150) }}>
	<div class="sheet-card" role="dialog" aria-modal="true" aria-labelledby="vote-title" use:dialog={onclose} in:fly={{ y: 40, duration: ms(220) }}>
		<div class="top">
			<span class="count">Prêmio {at + 1} de {total}</span>
			<button class="x" onclick={onclose} aria-label="Fechar a votação"><Icon name="close" size={22} /></button>
		</div>
		<div class="bar" aria-hidden="true">
			{#each retro.awards as a, i (a.id)}
				<span class:on={!!a.my_vote} class:here={i === at}></span>
			{/each}
		</div>

		{#if award}
			{#key award.id}
				<div class="award">
					<h2 id="vote-title">{award.title}</h2>
					<div class="how">
						<p class="muted">{award.my_vote ? 'Toque em outra pessoa para trocar.' : 'Quem leva? Toque para votar.'}</p>
						<button class="undo" class:none={!award.my_vote} onclick={() => vote(null)} disabled={busy || !award.my_vote}>Tirar meu voto</button>
					</div>
				</div>
				<ul class="people">
					{#each retro.members as m (m.id)}
						{@const chosen = award.my_vote === m.id}
						<li>
							<button class:chosen onclick={() => vote(m.id)} disabled={busy} aria-pressed={chosen}>
								<span class="pic">
									<Avatar user={m} size={56} radius={28} />
									{#if chosen}<span class="tick" aria-hidden="true"><Icon name="check" size={14} /></span>{/if}
								</span>
								<span class="nm">{m.id === me ? 'Você' : m.name}</span>
							</button>
						</li>
					{/each}
				</ul>
			{/key}
		{/if}

		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<p class="secret"><Icon name="lock" size={14} />Seu voto é secreto. Dá para mudar até a revelação começar.</p>

		<div class="nav">
			<button class="btn btn-ghost" onclick={() => go(at - 1)} disabled={at === 0} aria-label="Prêmio anterior"><Icon name="back" size={20} /></button>
			{#if allDone}
				<button class="btn btn-primary grow" onclick={onclose}><Icon name="check" size={18} />Pronto, votei em tudo</button>
			{:else}
				<span class="grow status" role="status">{voted} de {total} votados</span>
			{/if}
			<button class="btn btn-ghost" onclick={() => go(at + 1)} disabled={at >= total - 1} aria-label="Próximo prêmio"><Icon name="next" size={20} /></button>
		</div>
	</div>
</div>

<style>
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
		max-height: 94dvh;
		background: var(--surface);
		border-radius: 16px 16px 0 0;
		padding: 10px 16px calc(16px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.sheet-card:focus {
		outline: none;
	}
	p {
		margin: 0;
		line-height: 1.4;
	}
	.top {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	.count {
		font-size: 12px;
		font-weight: 700;
		letter-spacing: 1.5px;
		text-transform: uppercase;
		color: var(--gold);
	}
	.x {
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
	.bar {
		display: flex;
		gap: 3px;
	}
	.bar span {
		flex: 1;
		height: 4px;
		border-radius: 2px;
		background: var(--surface-2);
		transition: background-color 0.25s ease;
	}
	.bar span.on {
		background: var(--gold);
	}
	.bar span.here {
		box-shadow: 0 0 0 1px #fff;
	}
	.award {
		display: flex;
		flex-direction: column;
		gap: 4px;
		animation: slide 0.28s ease-out;
	}
	h2 {
		margin: 0;
		font-family: var(--display);
		font-weight: 400;
		font-size: 34px;
		letter-spacing: 1px;
		line-height: 1;
		overflow-wrap: anywhere;
	}
	.how {
		min-height: 44px;
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
	}
	.award p {
		font-size: 14px;
	}
	.undo {
		min-height: 44px;
		padding: 0;
		flex-shrink: 0;
		border: none;
		background: none;
		color: var(--text-2);
		font-size: 14px;
		font-weight: 600;
		text-decoration: underline;
		text-underline-offset: 3px;
		cursor: pointer;
	}
	/* Its place is kept, so nothing moves under the finger when the vote lands. */
	.undo.none {
		visibility: hidden;
	}
	.people {
		list-style: none;
		margin: 0;
		padding: 4px 0;
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(84px, 1fr));
		gap: 6px;
		overflow-y: auto;
		overscroll-behavior: contain;
		min-height: 96px;
		animation: slide 0.28s ease-out;
	}
	.people button {
		width: 100%;
		min-height: 96px;
		border: 2px solid transparent;
		border-radius: 12px;
		background: var(--bg);
		color: var(--text-2);
		padding: 10px 4px 8px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 6px;
		cursor: pointer;
	}
	.people button.chosen {
		border-color: var(--gold);
		background: rgba(227, 179, 65, 0.12);
		color: #fff;
		animation: pick 0.3s ease-out;
	}
	.pic {
		position: relative;
		display: flex;
	}
	.tick {
		position: absolute;
		right: -4px;
		bottom: -4px;
		width: 22px;
		height: 22px;
		border-radius: 50%;
		background: var(--gold);
		color: #2a1c02;
		border: 2px solid var(--surface);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.nm {
		max-width: 100%;
		font-size: 13px;
		font-weight: 600;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.secret {
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 12px;
		color: var(--muted);
	}
	.secret :global(svg) {
		flex-shrink: 0;
	}
	.nav {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.nav .btn-ghost {
		width: 48px;
		padding: 0;
		flex-shrink: 0;
	}
	.grow {
		flex: 1;
		min-width: 0;
	}
	.status {
		text-align: center;
		font-size: 14px;
		color: var(--muted);
		font-variant-numeric: tabular-nums;
	}
	@keyframes pick {
		0% {
			transform: scale(0.94);
		}
		60% {
			transform: scale(1.05);
		}
	}
	@keyframes slide {
		from {
			opacity: 0;
			transform: translateX(18px);
		}
	}
	/* On desktop the sheet becomes a dialog in the middle of the screen. */
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			border-radius: 16px;
			padding: 16px 20px 20px;
			max-height: 86dvh;
		}
		.people {
			grid-template-columns: repeat(auto-fill, minmax(96px, 1fr));
		}
	}
	@media (hover: hover) and (pointer: fine) {
		.people button:not(:disabled):not(.chosen):hover {
			border-color: var(--line-strong);
		}
		.x:hover {
			color: #fff;
		}
	}
</style>
