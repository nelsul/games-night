<script lang="ts">
	// A game's ranking (the game page's "Ranking" tab): everyone, or me and my friends. Most wins
	// first, then the best win rate, then the most matches; bots never count. The podium (1st to
	// 3rd) stands out, and so does my own row.
	import { ApiError } from '$lib/api';
	import { gameRanking, winRate, type Ranking, type RankingRow, type RankingScope } from '$lib/history';
	import { session } from '$lib/session.svelte';
	import Avatar from './Avatar.svelte';
	import Icon from './Icon.svelte';

	let { game, all }: { game: string; all: Ranking } = $props();

	let scope = $state<RankingScope>('all');
	let friends = $state<Ranking | null>(null);
	let error = $state('');

	const me = $derived(session.me?.id ?? '');
	const shown = $derived(scope === 'all' ? all : friends);

	async function pick(s: RankingScope) {
		scope = s;
		error = '';
		if (s !== 'friends' || friends) return;
		try {
			friends = await gameRanking(game, 'friends');
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	}

	// The podium is for people who have won: nobody is first, gold medal and all, with no wins.
	const podium = (r: RankingRow) => (r.wins > 0 && r.position >= 1 && r.position <= 3 ? `p${r.position}` : '');
</script>

<div class="ranking">
	<div class="scopes" role="radiogroup" aria-label="Quem aparece no ranking">
		<button role="radio" aria-checked={scope === 'all'} onclick={() => pick('all')}>Todos</button>
		<button role="radio" aria-checked={scope === 'friends'} onclick={() => pick('friends')}>Amigos</button>
	</div>

	{#if error}
		<p class="error" role="alert">{error}</p>
	{:else if !shown}
		<p class="muted center">Carregando…</p>
	{:else if shown.rows.length === 0}
		<div class="empty">
			<Icon name="trophy" size={40} />
			<p class="muted">
				{scope === 'friends'
					? 'Você e seus amigos ainda não têm partidas valendo ranking aqui. Chame a galera para uma!'
					: 'Ninguém entrou no ranking ainda. Termine uma partida para estrear.'}
			</p>
		</div>
	{:else}
		<ol class="rows">
			{#each shown.rows as r, i (r.id)}
				{#if i > 0 && r.position > 20}<li class="gap" aria-hidden="true"><span></span><span></span><span></span></li>{/if}
				<li class={podium(r)} class:me={r.id === me}>
					<span class="pos">
						{#if r.wins === 0}
							<span class="num" aria-hidden="true">–</span><span class="sr-only">Sem vitórias ainda</span>
						{:else}
							{#if podium(r)}<span class="medal" aria-hidden="true"><Icon name="medal" size={14} /></span>{/if}
							<span class="num">{r.position}</span><span class="sr-only">º lugar</span>
						{/if}
					</span>
					<Avatar user={r} size={40} radius={6} />
					<span class="who">
						<strong><span class="name">{r.name}</span>{#if r.id === me}<span class="you">você</span>{/if}</strong>
						<span class="muted">
							{r.matches} {r.matches === 1 ? 'partida' : 'partidas'} · {winRate(r)}% de vitórias
						</span>
					</span>
					<span class="wins">
						<strong>{r.wins}</strong>
						<span>{r.wins === 1 ? 'vitória' : 'vitórias'}</span>
					</span>
				</li>
			{/each}
		</ol>
		<p class="muted note">Mais vitórias primeiro; no empate, o melhor aproveitamento. Bots não contam.</p>
	{/if}
</div>

<style>
	.ranking {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	.scopes {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 4px;
		padding: 4px;
		border-radius: 12px;
		background: var(--surface);
	}
	.scopes button {
		min-height: 44px;
		border: none;
		border-radius: 9px;
		background: none;
		color: var(--muted);
		font-size: 14px;
		cursor: pointer;
		transition:
			background-color 0.15s,
			color 0.15s;
	}
	.scopes button[aria-checked='true'] {
		background: var(--line-strong);
		color: #fff;
		font-weight: 600;
	}
	.center {
		text-align: center;
	}
	.empty {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 10px;
		padding: 18px 8px;
		text-align: center;
		color: var(--line-strong);
	}
	.empty p {
		margin: 0;
		line-height: 1.45;
		font-size: 14px;
	}
	.rows {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	.rows li {
		--tone: transparent;
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 60px;
		padding: 8px 12px 8px 8px;
		border-radius: var(--radius);
		background: var(--surface);
		border-left: 3px solid var(--tone);
	}
	.rows li.p1 {
		--tone: var(--gold);
		background: linear-gradient(100deg, rgba(227, 179, 65, 0.16), var(--surface) 60%);
	}
	.rows li.p2 {
		--tone: #c4ccd6;
		background: linear-gradient(100deg, rgba(196, 204, 214, 0.12), var(--surface) 60%);
	}
	.rows li.p3 {
		--tone: #cd8a4f;
		background: linear-gradient(100deg, rgba(205, 138, 79, 0.14), var(--surface) 60%);
	}
	.rows li.me {
		box-shadow: inset 0 0 0 1px var(--brand);
	}
	.rows li.me:not(.p1, .p2, .p3) {
		background: rgba(229, 56, 59, 0.12);
	}
	.pos {
		width: 34px;
		flex-shrink: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		color: var(--muted);
	}
	.p1 .pos,
	.p2 .pos,
	.p3 .pos {
		color: var(--tone);
	}
	.medal {
		display: flex;
		margin-bottom: -2px;
	}
	.num {
		font-family: var(--display);
		font-size: 26px;
		line-height: 1;
		padding-top: 2px;
	}
	.who {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 12px;
	}
	.who strong {
		display: flex;
		align-items: center;
		gap: 6px;
		font-size: 15px;
		min-width: 0;
	}
	.name {
		min-width: 0;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.you {
		flex-shrink: 0;
		font-size: 10px;
		font-weight: 700;
		letter-spacing: 0.5px;
		text-transform: uppercase;
		background: var(--brand);
		color: #fff;
		padding: 2px 5px;
		border-radius: 3px;
	}
	.wins {
		flex-shrink: 0;
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		font-size: 11px;
		color: var(--muted);
	}
	.wins strong {
		font-family: var(--display);
		font-weight: 400;
		font-size: 26px;
		line-height: 1;
		padding-top: 2px;
		color: #fff;
	}
	.gap {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 3px;
		padding: 2px 0;
	}
	.gap span {
		width: 4px;
		height: 4px;
		border-radius: 50%;
		background: var(--line-strong);
	}
	.note {
		margin: 0;
		font-size: 12px;
		line-height: 1.4;
	}
</style>
