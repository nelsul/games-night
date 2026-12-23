<script lang="ts">
	// The home page's "Últimas partidas": my last matches as cards (the game, when, how it went
	// for me, who else played and achievements earned). A tap opens the game's page, with its
	// ranking and achievements. Hidden until there is a match to show.
	import { onMount } from 'svelte';
	import { games } from '$lib/games';
	import { matchResult, myMatches, relativeTime, type MatchEntry } from '$lib/history';
	import Avatar from './Avatar.svelte';
	import GameArt from './GameArt.svelte';
	import Icon from './Icon.svelte';

	const SHOWN = 5;
	const FACES = 4;

	let matches = $state<MatchEntry[]>([]);

	onMount(async () => {
		matches = await myMatches(SHOWN).catch(() => []);
	});

	function others(m: MatchEntry) {
		return m.players.filter((p) => p.id !== m.me.id);
	}
</script>

{#if matches.length}
	<section class="row" aria-labelledby="recent-title">
		<h2 class="row-title" id="recent-title">Últimas partidas</h2>
		<div class="scroller">
			{#each matches as m (m.id)}
				{@const game = games[m.game]}
				{@const result = matchResult(m)}
				{@const rest = others(m)}
				{@const when = relativeTime(m.ended_at)}
				<a class="card" href="/jogos/{m.game}">
					<span class="thumb" aria-hidden="true">
						<GameArt game={m.game} />
						<span class="when">{when}</span>
					</span>
					<span class="bar {result.tone}" aria-hidden="true"></span>
					<span class="body">
						<span class="sr-only">{game?.info.name ?? m.game}, {when}:</span>
						<strong class="result {result.tone}">
							{#if result.tone === 'win'}<Icon name="trophy" size={16} />{/if}{result.label}
						</strong>
						{#if result.detail}<span class="detail">{result.detail}</span>{/if}
						{#if rest.length}
							<span class="people">
								<span class="faces" aria-hidden="true">
									{#each rest.slice(0, FACES) as p (p.id)}
										<span class="face"><Avatar user={p} size={22} radius={11} /></span>
									{/each}
								</span>
								{#if rest.length > FACES}<span class="more" aria-hidden="true">+{rest.length - FACES}</span>{/if}
								<span class="sr-only">com {rest.map((p) => p.name).join(', ')}</span>
							</span>
						{/if}
						{#if m.unlocked > 0}
							<span class="unlocked">
								<Icon name="medal" size={14} />+{m.unlocked} {m.unlocked === 1 ? 'conquista' : 'conquistas'}
							</span>
						{/if}
					</span>
				</a>
			{/each}
		</div>
	</section>
{/if}

<style>
	.row {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.scroller {
		/* Positioned, so the cards' visually hidden text (absolutely positioned) is clipped by
		   the scroller like the cards are, instead of widening the whole page. */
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
	.card {
		position: relative;
		width: 172px;
		flex-shrink: 0;
		border-radius: var(--radius);
		overflow: hidden;
		background: var(--surface-2);
		text-decoration: none;
		color: #fff;
		display: flex;
		flex-direction: column;
		scroll-snap-align: start;
	}
	.thumb {
		height: 132px;
		background: #1b0b0e;
		position: relative;
	}
	.when {
		position: absolute;
		left: 8px;
		top: 8px;
		font-size: 11px;
		font-weight: 600;
		background: rgba(0, 0, 0, 0.72);
		padding: 2px 6px;
		border-radius: 3px;
	}
	.bar {
		height: 3px;
		background: var(--line-strong);
	}
	.bar.win {
		background: var(--gold);
	}
	.bar.coop {
		background: #4493f8;
	}
	.body {
		flex: 1;
		padding: 8px 10px 10px;
		display: flex;
		flex-direction: column;
		align-items: flex-start;
		gap: 6px;
		min-width: 0;
	}
	.result {
		display: flex;
		align-items: center;
		gap: 5px;
		font-size: 14px;
		line-height: 1.25;
	}
	.result.win {
		color: var(--gold);
	}
	.result.lose,
	.result.stopped,
	.result.done {
		color: var(--text-2);
	}
	.result.stopped {
		font-weight: 600;
	}
	.result.coop {
		color: #79b8ff;
	}
	.detail {
		font-size: 12px;
		line-height: 1.3;
		color: var(--muted);
		display: -webkit-box;
		-webkit-line-clamp: 2;
		line-clamp: 2;
		-webkit-box-orient: vertical;
		overflow: hidden;
	}
	.people {
		display: flex;
		align-items: center;
		gap: 6px;
	}
	.faces {
		display: flex;
	}
	.face {
		display: flex;
		border-radius: 50%;
		box-shadow: 0 0 0 2px var(--surface-2);
	}
	.face + .face {
		margin-left: -6px;
	}
	.more {
		font-size: 12px;
		font-weight: 600;
		color: var(--muted);
	}
	.unlocked {
		margin-top: auto;
		display: inline-flex;
		align-items: center;
		gap: 4px;
		padding: 2px 8px 2px 6px;
		border-radius: 999px;
		background: rgba(227, 179, 65, 0.16);
		color: var(--gold);
		font-size: 12px;
		font-weight: 700;
	}
</style>
