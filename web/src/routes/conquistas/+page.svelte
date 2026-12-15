<script lang="ts">
	// Every achievement: the general ones ("Geral"), then each game's, unlocked or not.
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
		{#each groups as g (g.game)}
			<section class="group" aria-labelledby="group-{g.game || 'geral'}">
				<h2 id="group-{g.game || 'geral'}">
					<span>{g.name}</span>
					<span class="count">{g.unlocked} de {g.items.length}</span>
				</h2>
				<AchievementList items={g.items} />
			</section>
		{/each}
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
	.group {
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	h2 {
		margin: 6px 0 0;
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 12px;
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
</style>
