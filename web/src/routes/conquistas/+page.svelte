<script lang="ts">
	// Every achievement: the general ones ("Geral"), then each game's, unlocked or not. There are
	// well over a hundred, so each game's list opens from its name and count.
	import { onMount } from 'svelte';
	import { ApiError } from '$lib/api';
	import { groupAchievements, myAchievements, type Achievements } from '$lib/history';
	import Icon from '$lib/components/Icon.svelte';
	import AchievementList from '$lib/components/AchievementList.svelte';
	import AchievementProgress from '$lib/components/AchievementProgress.svelte';

	let data = $state<Achievements | null>(null);
	let error = $state('');
	const groups = $derived(data ? groupAchievements(data.items) : []);

	onMount(async () => {
		try {
			data = await myAchievements();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		}
	});
</script>

<svelte:head><title>Conquistas · Games Night</title></svelte:head>

<main class="page wide achievements">
	<header>
		<a href="/perfil" aria-label="Voltar ao perfil"><Icon name="back" /></a>
	</header>

	<div class="intro">
		<h1>Conquistas</h1>
		<p class="muted">
			Elas chegam ao fim das partidas. Algumas são de um jogo só; as gerais valem para qualquer um. Partidas com bots
			não valem conquistas.
		</p>
	</div>

	{#if error}
		<p class="error" role="alert">{error}</p>
	{:else if !data}
		<p class="muted">Carregando…</p>
	{:else}
		<AchievementProgress unlocked={data.unlocked} total={data.total} />
		<div class="groups">
			{#each groups as g (g.game)}
				<details class="group" open={!g.game}>
					<summary>
						<h2>{g.name}</h2>
						<span class="count" class:none={!g.unlocked}>{g.unlocked} de {g.items.length}</span>
						<span class="chev" aria-hidden="true"><Icon name="next" size={18} /></span>
					</summary>
					<AchievementList items={g.items} />
				</details>
			{/each}
		</div>
	{/if}
</main>

<style>
	.achievements {
		display: flex;
		flex-direction: column;
		gap: 18px;
	}
	header {
		height: 44px;
		display: flex;
		align-items: center;
	}
	header a {
		width: 44px;
		height: 44px;
		margin-left: -10px;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.intro {
		display: flex;
		flex-direction: column;
		gap: 6px;
	}
	h1 {
		margin: 0;
		font-family: var(--display);
		font-weight: 400;
		font-size: 40px;
		letter-spacing: 1px;
		line-height: 1;
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	.groups {
		display: flex;
		flex-direction: column;
	}
	.group {
		border-bottom: 1px solid var(--line);
	}
	.group[open] {
		padding-bottom: 16px;
	}
	summary {
		min-height: 56px;
		display: flex;
		align-items: center;
		gap: 12px;
		list-style: none;
		cursor: pointer;
	}
	summary::-webkit-details-marker {
		display: none;
	}
	.chev {
		display: flex;
		color: var(--muted);
		transform: rotate(90deg);
		transition: transform 0.2s ease;
	}
	[open] .chev {
		transform: rotate(-90deg);
	}
	h2 {
		flex: 1;
		min-width: 0;
		margin: 0;
		font-family: var(--display);
		font-weight: 400;
		font-size: 26px;
		letter-spacing: 1px;
		line-height: 1;
	}
	/* On desktop each group's achievements sit side by side instead of one long column. */
	@media (min-width: 900px) {
		.intro p {
			max-width: 640px;
		}
		.group :global(.list) {
			display: grid;
			grid-template-columns: repeat(auto-fill, minmax(320px, 1fr));
		}
	}
	.count {
		flex-shrink: 0;
		font-family: var(--sans);
		font-size: 13px;
		font-weight: 600;
		letter-spacing: 0;
		color: var(--gold);
	}
	.count.none {
		color: var(--muted);
	}
	@media (hover: hover) and (pointer: fine) {
		summary:hover .chev {
			color: #fff;
		}
	}
</style>
