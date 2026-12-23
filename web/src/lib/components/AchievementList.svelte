<script lang="ts">
	// Achievements as a list: unlocked ones bright, in gold, with the day; locked ones dimmed,
	// with what it takes to unlock them.
	import { gameName, unlockedOn, type Achievement } from '$lib/history';
	import Icon from './Icon.svelte';

	let {
		items,
		showGame = false,
		compact = false
	}: {
		items: Achievement[];
		/** Names the game next to a game's achievement (lists that mix games). */
		showGame?: boolean;
		/** Name and day only, for summaries. */
		compact?: boolean;
	} = $props();
</script>

<ul class="list" class:compact>
	{#each items as a (a.key)}
		<li class:on={!!a.unlocked_at}>
			<span class="badge" aria-hidden="true"><Icon name={a.unlocked_at ? 'trophy' : 'medal'} size={compact ? 18 : 22} /></span>
			<span class="text">
				<strong>
					{a.name}{#if showGame && a.game}<span class="game">{' · '}{gameName(a.game)}</span>{/if}
				</strong>
				{#if !compact || !a.unlocked_at}<span class="desc">{a.description}</span>{/if}
				{#if a.unlocked_at}
					<span class="date">Desbloqueada em {unlockedOn(a.unlocked_at)}</span>
				{:else}
					<span class="sr-only">Bloqueada</span>
				{/if}
			</span>
		</li>
	{/each}
</ul>

<style>
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	li {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 64px;
		padding: 10px 12px;
		border-radius: var(--radius);
		/* --card: the rows' color, for lists sitting on a card themselves. */
		background: var(--card, var(--surface));
		border: 1px solid transparent;
	}
	li.on {
		background: linear-gradient(100deg, rgba(227, 179, 65, 0.12), var(--card, var(--surface)) 65%);
		border-color: rgba(227, 179, 65, 0.35);
	}
	/* Dimmed, but the description stays readable: it says how to unlock it. */
	li:not(.on) {
		opacity: 0.7;
	}
	.badge {
		width: 44px;
		height: 44px;
		flex-shrink: 0;
		border-radius: 50%;
		display: flex;
		align-items: center;
		justify-content: center;
		background: var(--surface-2);
		color: var(--muted);
		border: 1px dashed var(--line-strong);
	}
	.on .badge {
		border: none;
		background: rgba(227, 179, 65, 0.18);
		color: var(--gold);
		box-shadow: inset 0 0 0 1px rgba(227, 179, 65, 0.45);
	}
	.text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 13px;
		line-height: 1.35;
	}
	strong {
		font-size: 15px;
		color: var(--text-2);
	}
	.on strong {
		color: #fff;
	}
	.game {
		font-weight: 500;
		color: var(--muted);
	}
	.desc {
		color: var(--muted);
	}
	.date {
		font-size: 12px;
		font-weight: 600;
		color: var(--gold);
	}
	.compact {
		gap: 6px;
	}
	.compact li {
		min-height: 52px;
		padding: 6px 10px;
	}
	.compact .badge {
		width: 36px;
		height: 36px;
	}
	.compact strong {
		font-size: 14px;
	}
</style>
