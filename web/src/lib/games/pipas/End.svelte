<script lang="ts">
	// The end: who won the sky, what everyone was left with, and what comes next. It covers
	// only the bottom of the screen, so the last sky stays in sight behind it.
	import { fly } from 'svelte/transition';
	import type { RoomPlayer } from '$lib/api';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import { ms } from '$lib/feel.svelte';
	import Kite from './Kite.svelte';
	import { kites, suits, type MatchView, type Tile } from './types';

	let {
		view,
		me,
		people,
		isHost,
		unread,
		onagain,
		onleave,
		onchat
	}: {
		view: MatchView;
		me: string;
		people: Record<string, RoomPlayer>;
		isHost: boolean;
		unread: number;
		onagain: () => void;
		onleave: () => void;
		onchat: () => void;
	} = $props();

	const name = (id: string) => (id === me ? 'Você' : (people[id]?.name ?? 'Alguém').split(' ')[0]);
	const who = (id: string) => people[id] ?? { id, name: '?', avatar_url: '' };
	const table = $derived(view.standings ?? []);
	const winners = $derived(table.filter((s) => s.place === 1));
	const calm = $derived(view.events.some((e) => e.type === 'calm'));
	const title = $derived.by(() => {
		if (winners.length > 1) return 'Empate no céu!';
		if (!view.winner && !winners.length) return 'Fim da partida';
		const id = view.winner ?? winners[0].player;
		return id === me ? 'Você ganhou o céu!' : `${name(id)} ganhou o céu!`;
	});
	const rank = (t: Tile) => (t.s === 'wind' ? 999 : suits.indexOf(t.s) * 20 + t.n);
	const hand = (id: string) => [...(view.players.find((p) => p.id === id)?.hand ?? [])].sort((a, b) => rank(a) - rank(b));
</script>

<section class="end pp-theme pp-paper" aria-labelledby="pp-end" in:fly={{ y: 300, duration: ms(520) }}>
	<div class="crest" aria-hidden="true">
		{#each suits as s, i (s)}<span style="--i: {i}"><Kite tile={{ id: 0, s, n: 0 }} blank size={34} /></span>{/each}
	</div>
	<h1 id="pp-end">{title}</h1>
	<p class="why">{calm ? 'O cesto acabou e ninguém tinha mais o que soltar: ganha a mão mais leve.' : 'Soltou a última pipa antes de todo mundo.'}</p>
	<ol>
		{#each table as s (s.player)}
			{@const left = hand(s.player)}
			<li class:won={s.place === 1}>
				<b class="place">{s.place}º</b>
				<Avatar user={who(s.player)} size={38} radius={19} />
				<span class="what">
					<span class="name">{name(s.player)}</span>
					{#if left.length}
						<span class="left" aria-label="Ficou com {kites(left.length)}">{#each left as t (t.id)}<Kite tile={t} size={20} />{/each}</span>
					{:else}<span class="none">mão vazia</span>{/if}
				</span>
				<b class="score" aria-label="{s.score} pontos">{s.score > 0 ? `+${s.score}` : s.score < 0 ? `−${-s.score}` : 0}</b>
			</li>
		{/each}
	</ol>
	<div class="row">
		{#if isHost}<button class="ppx-btn ppx-gold again" onclick={onagain}>Jogar de novo</button>{:else}<p class="hold">Esperando o host começar outra partida.</p>{/if}
		<button class="ppx-btn" onclick={onchat} aria-label={unread ? `Chat, ${unread} novas` : 'Chat'}><Icon name="chat" size={20} /></button>
		<button class="ppx-btn" onclick={onleave} aria-label="Sair da sala"><Icon name="door" size={20} /></button>
	</div>
</section>

<style>
	.end {
		position: fixed;
		z-index: 40;
		left: 0;
		right: 0;
		bottom: 0;
		width: min(520px, 100%);
		max-height: 78dvh;
		margin: 0 auto;
		box-sizing: border-box;
		padding: 0 16px calc(14px + var(--safe-bottom));
		border-radius: 24px 24px 0 0;
		display: flex;
		flex-direction: column;
		box-shadow: 0 -12px 44px rgb(20 10 36 / 0.6);
	}
	.crest {
		height: 18px;
		display: flex;
		justify-content: center;
		gap: 8px;
	}
	.crest span {
		margin-top: -22px;
		rotate: calc((var(--i) - 1.5) * 9deg);
		translate: 0 calc((var(--i) - 1.5) * (var(--i) - 1.5) * 4px);
		animation: wave 1.5s ease-in-out calc(var(--i) * -0.35s) infinite alternate;
	}
	@keyframes wave {
		to {
			transform: translateY(-7px);
		}
	}
	h1 {
		margin: 4px 0 2px;
		text-align: center;
		font: 900 34px / 1 var(--pp-display);
	}
	.why {
		margin: 0 0 8px;
		text-align: center;
		font-size: 14px;
		line-height: 1.35;
		color: var(--pp-ink-soft);
	}
	ol {
		flex: 1;
		min-height: 0;
		margin: 0 -6px;
		padding: 0 6px;
		overflow-y: auto;
		list-style: none;
	}
	li {
		display: flex;
		align-items: center;
		gap: 10px;
		padding: 7px 10px 7px 6px;
	}
	li + li {
		border-top: 1px solid var(--pp-line);
	}
	li.won {
		background: var(--pp-gold);
		border: 0;
		border-radius: 12px;
	}
	li.won + li {
		border-top: 0;
	}
	.place {
		width: 28px;
		text-align: center;
		font: 900 20px / 1 var(--pp-display);
	}
	.what {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.name {
		font-weight: 700;
		font-size: 15px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.left {
		display: flex;
		flex-wrap: wrap;
		gap: 1px 2px;
	}
	.none {
		font-size: 13px;
	}
	.score {
		font: 900 24px / 1 var(--pp-display);
	}
	.row {
		display: flex;
		align-items: center;
		gap: 8px;
		padding-top: 12px;
	}
	.again,
	.hold {
		flex: 1;
	}
	.hold {
		margin: 0;
		font-size: 14px;
		line-height: 1.3;
		color: var(--pp-ink-soft);
	}
	.row .ppx-btn:not(.again) {
		width: 50px;
		padding-inline: 0;
	}
	@media (min-width: 900px) {
		.end {
			bottom: 28px;
			border-radius: 24px;
			padding-bottom: 18px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.crest span {
			animation: none;
		}
	}
</style>
