<script lang="ts">
	// The reveal: the Scrum Master opens the sprint's commits one at a time, in a
	// shuffled order, and the whole table watches each one flip. Who pushed what never
	// shows; only how many backdoors made it in.
	import { untrack, type Snippet } from 'svelte';
	import { scale } from 'svelte/transition';
	import { backOut } from 'svelte/easing';
	import { MediaQuery } from 'svelte/reactivity';
	import { haptic, ms, sound } from '$lib/feel.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import type { MatchView } from './types';

	let {
		match,
		leaderName,
		busy,
		problem,
		onopen,
		oncontinue
	}: {
		match: MatchView;
		leaderName: string;
		busy: boolean;
		/** What went wrong with the last action, drawn by the match screen. */
		problem: Snippet;
		onopen: () => void;
		oncontinue: () => void;
	} = $props();

	const opened = $derived(match.commits.length);
	const total = $derived(match.commits_total);
	const done = $derived(opened === total && total > 0);
	const rollback = $derived(match.commits.filter(Boolean).length >= match.backdoors_needed);
	const leader = $derived(match.me.is_leader);

	// A short fake hash per card, so the cards look like real commits.
	function hash(i: number) {
		const seed = [...match.leader].reduce((n, c) => Math.imul(n, 31) + c.charCodeAt(0), 0);
		let h = Math.imul(seed + match.sprint * 31 + i + 7, 2654435761) >>> 0;
		h = Math.imul(h ^ (h >>> 15), 2246822507) >>> 0;
		return ((h ^ (h >>> 13)) >>> 0).toString(16).padStart(8, '0').slice(0, 7);
	}

	// Two columns once a single one would push the verdict and the button off the screen.
	const low = new MediaQuery('(max-height: 700px)');
	const twoColumns = $derived(total >= (low.current ? 4 : 6));

	// The show runs a little behind the data: the tally counts a commit once its card has turned
	// (TURN), the verdict lands after the last one, and until then the button stays off, so a
	// quick second tap can't open the next commit and spoil it for the whole table.
	const TURN = 560;
	const LOCK = 900;
	const LOCK_LAST = 1300;
	let turned = $state(untrack(() => opened));
	let settled = $state(untrack(() => opened));
	let stamped = $state(untrack(() => done));
	const locked = $derived(settled < opened);
	const backdoors = $derived(match.commits.slice(0, turned).filter(Boolean).length);

	// Sounds and haptics for every commit that opens, and the verdict at the end.
	let seen = untrack(() => opened); // joined mid-reveal: nothing "just" happened
	let timers: ReturnType<typeof setTimeout>[] = [];
	$effect(() => {
		const n = opened;
		untrack(() => {
			if (n === seen) return;
			timers.forEach(clearTimeout);
			timers = [];
			if (n > seen) {
				const bad = match.commits[n - 1];
				const last = n === total;
				const rb = rollback;
				sound(bad ? 'push' : 'select');
				haptic(bad ? 'warning' : 'tap');
				timers.push(setTimeout(() => (turned = n), ms(TURN)));
				timers.push(setTimeout(() => (settled = n), last ? LOCK_LAST : LOCK));
				if (last) {
					timers.push(setTimeout(() => (stamped = true), ms(TURN + 90)));
					timers.push(
						setTimeout(() => {
							sound(rb ? 'rollback' : 'deploy');
							haptic(rb ? 'warning' : 'success');
						}, ms(TURN + 240))
					);
				}
			} else {
				turned = settled = n;
				stamped = false;
			}
			seen = n;
		});
	});
	$effect(() => () => timers.forEach(clearTimeout));
</script>

<h1>Conferindo os commits</h1>
<p class="muted">
	{#if leader}
		Você é o Scrum Master: abra um por um, na frente de todo mundo.
	{:else}
		<strong class="hl">{leaderName}</strong> está abrindo um por um.
	{/if}
	{match.backdoors_needed === 1 ? 'Uma backdoor derruba a sprint.' : `Só ${match.backdoors_needed} backdoors derrubam esta sprint.`}
</p>

<div class="table">
	<ol class="commits" class:two={twoColumns} aria-label="Commits da sprint {match.sprint + 1}" style="--turn: {ms(TURN)}ms">
		{#each Array(total) as _, i (i)}
			{@const isOpen = i < opened}
			{@const bad = match.commits[i]}
			{@const next = i === opened && !locked}
			<li>
				<button
					class="commit"
					class:open={isOpen}
					class:next
					disabled={!leader || !next || busy}
					onclick={onopen}
					aria-label={isOpen ? `Commit ${i + 1}: ${bad ? 'backdoor' : 'limpo'}` : next && leader ? 'Abrir este commit' : `Commit ${i + 1}, fechado`}
				>
					<!-- One card with two faces: it turns over, and the back is only drawn once the
					     server has said what it is. -->
					<span class="card">
						<span class="side front">
							<span class="mono hash">{hash(i)}</span>
							<span class="mono cmd blur" aria-hidden="true">push ••••••••</span>
							<span class="lock" aria-hidden="true">
								<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><rect x="5" y="11" width="14" height="9" rx="2" /><path d="M8 11V8a4 4 0 0 1 8 0v3" /></svg>
							</span>
						</span>
						<span class="side back" class:bad>
							{#if isOpen}
								<span class="mono hash">{hash(i)}</span>
								<span class="mono cmd">{bad ? 'push --backdoor' : 'push'}</span>
								<span class="verdict">
									{#if bad}
										<svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" aria-hidden="true"><path d="M6 6l12 12M18 6L6 18" /></svg>
										Backdoor
									{:else}
										<Icon name="check" size={18} />Limpo
									{/if}
								</span>
							{/if}
						</span>
					</span>
				</button>
			</li>
		{/each}
	</ol>
	<!-- The verdict lands on top of the commits: always in sight, and nothing moves to fit it. -->
	{#if stamped}
		<div class="over">
			<div class="stamp" class:bad={rollback} role="status" in:scale={{ start: 2.2, duration: ms(420), easing: backOut }}>
				<span>{rollback ? 'Rollback' : 'Deploy em produção'}</span>
				<small>Sprint {match.sprint + 1}</small>
			</div>
		</div>
	{/if}
</div>

<p class="tally muted small" aria-live="polite">
	{turned} de {total} abertos · <strong class:hot={backdoors > 0}>{backdoors} {backdoors === 1 ? 'backdoor' : 'backdoors'}</strong>
</p>

<div class="bottom">
	{@render problem()}
	{#if leader}
		{#if done && stamped}
			<button class="btn bd-primary btn-block" disabled={busy || locked} onclick={oncontinue}>Fechar a sprint</button>
		{:else}
			<button class="btn bd-primary btn-block" disabled={busy || locked} onclick={onopen}>
				{opened === 0 ? 'Abrir o primeiro commit' : opened >= total - 1 ? 'Abrir o último commit' : 'Abrir o próximo commit'}
			</button>
		{/if}
	{:else}
		<p class="muted center">{stamped ? `Esperando ${leaderName} fechar a sprint…` : `Esperando ${leaderName} abrir o próximo…`}</p>
	{/if}
</div>

<style>
	/* The match screen's type and buttons (its styles are scoped, so repeated here). */
	h1 {
		margin: 8px 0 0;
		font-size: 32px;
		font-weight: 300;
		letter-spacing: -0.6px;
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	.muted {
		color: var(--bd-muted);
	}
	.hl {
		color: var(--bd-text);
	}
	.small {
		font-size: 13px;
	}
	.center {
		text-align: center;
	}
	/* Always in sight, whatever the list's height (as in Backdoor.svelte). */
	.bottom {
		position: sticky;
		bottom: 0;
		z-index: 3;
		margin: auto -16px 0;
		padding: 16px 16px max(10px, var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 10px;
		background: linear-gradient(transparent, var(--bd-bg) 14px);
	}
	.btn {
		border-radius: 999px;
		height: 54px;
	}
	.bd-primary {
		background: var(--bd-text);
		color: var(--bd-bg);
	}
	.commits {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.commits.two {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 8px;
	}
	.table {
		position: relative;
	}
	.commit {
		display: block;
		width: 100%;
		padding: 0;
		border: none;
		background: none;
		color: var(--bd-text);
		font: inherit;
		text-align: left;
		cursor: default;
		perspective: 600px;
	}
	.commit:disabled {
		opacity: 1;
	}
	.commit.next {
		animation: wiggle 1.8s ease-in-out infinite;
	}
	.commit.next:not(:disabled) {
		cursor: pointer;
	}
	.card {
		display: grid;
		transform-style: preserve-3d;
		-webkit-transform-style: preserve-3d;
		transition: transform var(--turn) cubic-bezier(0.3, 0.1, 0.25, 1.15);
	}
	.commit.open .card {
		transform: rotateY(180deg);
	}
	.side {
		grid-area: 1 / 1;
		min-width: 0;
		min-height: 60px;
		display: grid;
		grid-template-columns: auto 1fr auto;
		align-items: center;
		gap: 12px;
		padding: 8px 14px;
		border-radius: 12px;
		border: 1px solid var(--bd-line);
		background: var(--bd-surface);
		backface-visibility: hidden;
		-webkit-backface-visibility: hidden;
	}
	.next .front {
		border-color: var(--bd-blue);
	}
	.back {
		transform: rotateY(180deg);
		border-color: color-mix(in srgb, var(--bd-green) 60%, transparent);
		background: color-mix(in srgb, var(--bd-green) 12%, var(--bd-surface));
	}
	.back.bad {
		border-color: color-mix(in srgb, var(--bd-red) 70%, transparent);
		background: color-mix(in srgb, var(--bd-red) 16%, var(--bd-surface));
	}
	/* Half the width: the hash and the verdict say it all. */
	.two .side {
		grid-template-columns: 1fr auto;
		gap: 6px;
		padding: 6px 10px;
	}
	.two .cmd {
		display: none;
	}
	.two .hash {
		font-size: 12px;
	}
	.two .verdict {
		font-size: 13px;
	}
	.mono {
		font-family: var(--mono);
	}
	.hash {
		font-size: 13px;
		color: var(--bd-blue);
	}
	.cmd {
		font-size: 14px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.blur {
		filter: blur(4px);
		color: var(--bd-muted);
	}
	.lock {
		color: var(--bd-muted);
		display: flex;
	}
	.verdict {
		display: flex;
		align-items: center;
		gap: 4px;
		font-weight: 700;
		font-size: 14px;
		color: var(--bd-green);
	}
	.bad .verdict {
		color: var(--bd-red);
	}
	.bad .cmd {
		color: #ffa198;
	}
	.tally {
		margin: 0;
		text-align: center;
	}
	.hot {
		color: var(--bd-red);
	}
	.over {
		position: absolute;
		inset: 0;
		z-index: 2;
		display: grid;
		place-items: center;
		pointer-events: none;
	}
	.stamp {
		background: rgba(13, 17, 23, 0.9);
		display: flex;
		flex-direction: column;
		align-items: center;
		padding: 10px 22px;
		border: 3px solid var(--bd-green);
		border-radius: 10px;
		color: var(--bd-green);
		transform: rotate(-4deg);
		text-transform: uppercase;
		text-align: center;
		white-space: nowrap;
		font-weight: 800;
		font-size: 22px;
		letter-spacing: 1px;
		box-shadow: 0 0 32px color-mix(in srgb, var(--bd-green) 35%, transparent);
	}
	.stamp.bad {
		border-color: var(--bd-red);
		color: var(--bd-red);
		box-shadow: 0 0 32px color-mix(in srgb, var(--bd-red) 40%, transparent);
	}
	.stamp small {
		font-size: 12px;
		letter-spacing: 3px;
		opacity: 0.8;
	}
	@keyframes wiggle {
		0%,
		70%,
		100% {
			transform: none;
		}
		78% {
			transform: rotate(-1deg) scale(1.01);
		}
		86% {
			transform: rotate(1deg) scale(1.01);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.commit.next {
			animation: none;
		}
	}
	@media (max-height: 700px) {
		h1 {
			margin: 0;
			font-size: 24px;
		}
		p {
			font-size: 14px;
			line-height: 1.35;
		}
		.commits {
			gap: 6px;
		}
		.commits.two {
			gap: 6px;
		}
		.side {
			min-height: 44px;
		}
		.btn {
			height: 50px;
		}
		.stamp {
			padding: 6px 18px;
			font-size: 20px;
		}
	}
</style>
