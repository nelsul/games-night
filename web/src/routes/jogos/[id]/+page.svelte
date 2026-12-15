<script lang="ts">
	import { untrack } from 'svelte';
	import { page } from '$app/state';
	import { ApiError, background, type Game } from '$lib/api';
	import { createRoom, games } from '$lib/games';
	import { canGoBack } from '$lib/back';
	import { gameRanking, myAchievements, type Achievements, type Ranking } from '$lib/history';
	import Icon from '$lib/components/Icon.svelte';
	import GameRanking from '$lib/components/GameRanking.svelte';
	import AchievementList from '$lib/components/AchievementList.svelte';
	import AchievementProgress from '$lib/components/AchievementProgress.svelte';
	import MaintenanceNotice from '$lib/components/MaintenanceNotice.svelte';
	import { MAINTENANCE_MSG, maintenance, refreshMaintenance } from '$lib/maintenance.svelte';

	const mod = $derived(games[page.params.id ?? '']);
	const game = $derived(mod?.info);
	// In maintenance: the page stays open, but there's no creating a room for it.
	const maint = $derived(game ? maintenance.games[game.id] : undefined);

	import ScreenshotViewer from '$lib/components/ScreenshotViewer.svelte';

	let tab = $state<'roles' | 'how' | 'shots' | 'ranking' | 'achievements'>('roles');
	const shots = $derived(mod?.screenshots ?? []);
	let viewing = $state<number | null>(null);
	let error = $state('');
	let creating = $state(false);

	// The ranking tab only shows for games that have had a ranked match (never cooperative ones).
	let ranking = $state<Ranking | null>(null);
	// This game's achievements, loaded when their tab first opens.
	let achievements = $state<Achievements | null>(null);
	let achievementsError = $state('');
	// Whether bots can sit at this game's table (the catalog, GET /api/games, as the lobby
	// knows it): only then does the Conquistas tab say matches with bots don't count.
	let bots = $state(false);

	// Another game opened in place: start over on the first tab.
	$effect(() => {
		const id = game?.id;
		if (!id) return;
		let done = false;
		untrack(() => {
			tab = 'roles';
			ranking = achievements = null;
			achievementsError = '';
			bots = false;
		});
		gameRanking(id, 'all').then(
			(r) => {
				if (!done) ranking = r;
			},
			() => {}
		);
		background<Game[]>('GET', '/games').then(({ data }) => {
			if (!done) bots = !!data?.some((g) => g.id === id && g.bots);
		});
		return () => {
			done = true;
		};
	});

	$effect(() => {
		const id = game?.id;
		if (tab !== 'achievements' || !id || untrack(() => achievements)) return;
		let done = false;
		achievementsError = '';
		myAchievements(id).then(
			(a) => {
				if (!done) achievements = a;
			},
			(err) => {
				if (!done) achievementsError = err instanceof ApiError ? err.message : 'Algo deu errado.';
			}
		);
		return () => {
			done = true;
		};
	});

	// Opened from another page of the site: × goes back there (Salas, a history card…). Opened
	// straight from a link: × goes to Início.
	function close(e: MouseEvent) {
		if (!canGoBack() || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return;
		e.preventDefault();
		history.back();
	}

	async function create() {
		if (!game) return;
		error = '';
		creating = true;
		try {
			// The room takes this page's place in history: back from the room (an edge swipe in the
			// middle of a match) goes where the person was before, not to this page's "Criar sala".
			if (!(await createRoom(game.id, { replaceState: true }))) creating = false;
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			creating = false;
			// Put in maintenance since the page loaded: the notice takes the button's place.
			if (err instanceof ApiError && err.message === MAINTENANCE_MSG) {
				refreshMaintenance().then(() => {
					if (maint) error = '';
				});
			}
		}
	}
</script>

<svelte:head><title>{game?.name ?? 'Jogo'} · Games Night</title></svelte:head>

{#if !game || !mod}
	<main class="page">
		<p>Esse jogo não existe.</p>
		<a class="btn btn-primary" href="/">Voltar ao início</a>
	</main>
{:else}
	<main class="detail">
		<div class="hero">
			<mod.KeyArt height={240} />
			<a href="/" class="close" aria-label="Fechar" onclick={close}><Icon name="close" size={18} /></a>
		</div>

		<div class="body">
			<span class="original">GAMES NIGHT ORIGINAL</span>
			<h1><mod.Title size={52} /><span class="sr-only">{game.name}</span></h1>
			<div class="meta">
				{#if maint}<span class="maint"><Icon name="wrench" size={14} />Em manutenção</span>{:else}<span class="new">Novo</span>{/if}<span>{game.players}</span><span>{game.minutes}</span><span class="lang">PT-BR</span>
			</div>
			{#if maint}
				<MaintenanceNotice maintenance={maint} />
			{:else}
				<button class="btn btn-primary btn-block" onclick={create} disabled={creating}>
					<Icon name="play" size={18} />{creating ? 'Criando…' : 'Criar sala'}
				</button>
			{/if}
			<a class="btn btn-dark btn-block" href="/codigo"><Icon name="qr" size={18} />Entrar com código</a>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<p class="synopsis">{game.synopsis}</p>
			<div class="creators">
				<span class="label">{game.creators.length === 1 ? 'Criador' : 'Criadores'}</span>
				<ul>
					{#each game.creators as login (login)}
						<li>
							<a href="https://github.com/{login}" target="_blank" rel="noopener noreferrer">
								<img src="https://github.com/{login}.png?size=64" alt="" width="28" height="28" loading="lazy" />
								@{login}
							</a>
						</li>
					{/each}
				</ul>
			</div>

			<div class="tabs" role="tablist">
				<button role="tab" aria-selected={tab === 'roles'} onclick={() => (tab = 'roles')}>{game.rolesLabel ?? 'Personagens'}</button>
				<button role="tab" aria-selected={tab === 'how'} onclick={() => (tab = 'how')}>Como jogar</button>
				{#if shots.length}
					<button role="tab" aria-selected={tab === 'shots'} onclick={() => (tab = 'shots')}>Imagens</button>
				{/if}
				{#if ranking?.ranked}
					<button role="tab" aria-selected={tab === 'ranking'} onclick={() => (tab = 'ranking')}>Ranking</button>
				{/if}
				<button role="tab" aria-selected={tab === 'achievements'} onclick={() => (tab = 'achievements')}>Conquistas</button>
			</div>

			{#if tab === 'roles'}
				<div role="tabpanel"><ul class="roles">
					{#each game.roles as role (role.name)}
						{@const Art = role.art}
						<li>
							<span class="role-art"><Art size={88} /></span>
							<span class="role-text">
								<strong>{role.name}</strong>
								<span class="team {role.tone}">{role.team}</span>
								<span class="muted">{role.text}</span>
							</span>
						</li>
					{/each}
				</ul></div>
			{:else if tab === 'ranking' && ranking}
				<div role="tabpanel"><GameRanking game={game.id} all={ranking} /></div>
			{:else if tab === 'achievements'}
				<div role="tabpanel" class="achievements">
					{#if achievementsError}
						<p class="error" role="alert">{achievementsError}</p>
					{:else if !achievements}
						<p class="muted">Carregando…</p>
					{:else if achievements.items.length === 0}
						<p class="muted">Este jogo ainda não tem conquistas.</p>
					{:else}
						<AchievementProgress unlocked={achievements.unlocked} total={achievements.total} label="Conquistas de {game.name}" />
						{#if bots}<p class="muted no-bots">Partidas com bots não valem conquistas.</p>{/if}
						<AchievementList items={achievements.items} />
					{/if}
				</div>
			{:else if tab === 'shots'}
				<div role="tabpanel" class="shots">
					{#each shots as shot, i (shot.src)}
						<button class="shot" onclick={() => (viewing = i)} aria-label="Ampliar: {shot.caption}">
							<img src={shot.src} alt={shot.caption} loading="lazy" decoding="async" width="150" height="325" />
							<span>{shot.caption}</span>
						</button>
					{/each}
				</div>
			{:else}
				<div role="tabpanel"><ol class="how">
					{#each game.howTo as step, i (i)}
						<li><span class="num">{i + 1}</span><span>{step}</span></li>
					{/each}
				</ol></div>
			{/if}
		</div>
	</main>
	{#if viewing !== null}
		<ScreenshotViewer {shots} bind:index={viewing} onclose={() => (viewing = null)} />
	{/if}
{/if}

<style>
	.detail {
		max-width: 560px;
		margin: 0 auto;
		padding-bottom: calc(32px + var(--safe-bottom));
	}
	.hero {
		position: relative;
	}
	/* The art fades into the page at the bottom, so the line over it stays readable. */
	.hero::after {
		content: '';
		position: absolute;
		left: 0;
		right: 0;
		bottom: 0;
		height: 72px;
		background: linear-gradient(rgba(20, 20, 20, 0), var(--bg));
		pointer-events: none;
	}
	.close {
		z-index: 1;
		position: absolute;
		top: calc(12px + var(--safe-top));
		right: 12px;
		width: 44px;
		height: 44px;
		border-radius: 50%;
		background: rgba(20, 20, 20, 0.75);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.body {
		padding: 0 16px;
		margin-top: -24px;
		position: relative;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.original {
		font-size: 12px;
		font-weight: 700;
		letter-spacing: 2px;
		color: var(--brand);
		text-shadow: 0 1px 3px rgba(0, 0, 0, 0.9);
	}
	h1 {
		margin: 0;
		font-weight: 400;
	}
	.meta {
		display: flex;
		flex-wrap: wrap;
		gap: 10px;
		font-size: 13px;
		color: var(--muted);
		align-items: center;
	}
	.new {
		color: var(--ok);
		font-weight: 700;
	}
	.maint {
		display: inline-flex;
		align-items: center;
		gap: 4px;
		color: var(--gold);
		font-weight: 700;
	}
	.lang {
		border: 1px solid #8c8c8c;
		padding: 0 5px;
		border-radius: 3px;
		font-size: 11px;
	}
	.btn-dark {
		background: var(--surface-2);
		color: #fff;
	}
	.synopsis {
		margin: 4px 0;
		font-size: 15px;
		line-height: 1.5;
		color: var(--text-2);
	}
	.creators {
		display: flex;
		align-items: center;
		flex-wrap: wrap;
		gap: 8px 12px;
		font-size: 14px;
	}
	.creators .label {
		color: var(--muted);
	}
	.creators ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
	}
	.creators a {
		display: flex;
		align-items: center;
		gap: 6px;
		padding: 3px 10px 3px 3px;
		min-height: 34px;
		border-radius: 999px;
		background: var(--surface-2);
		color: var(--text-2);
		font-weight: 600;
		text-decoration: none;
	}
	.creators img {
		border-radius: 50%;
		background: var(--surface);
	}
	.tabs {
		position: relative;
		display: flex;
		gap: 24px;
		/* The top line as a shadow, under the selected tab's bar: the strip scrolls, and a
		   scroller would clip the bar where it overlapped a border. */
		box-shadow: inset 0 1px 0 var(--line);
		margin: 4px -16px 0;
		padding: 0 16px;
		/* Five tabs don't fit a phone: the strip scrolls, the page doesn't. */
		overflow-x: auto;
		scrollbar-width: none;
	}
	.tabs::-webkit-scrollbar {
		display: none;
	}
	.tabs button {
		flex-shrink: 0;
		white-space: nowrap;
		background: none;
		border: none;
		border-top: 4px solid transparent;
		padding: 12px 0;
		font-weight: 600;
		font-size: 15px;
		color: var(--muted);
		cursor: pointer;
		min-height: 44px;
	}
	.tabs button[aria-selected='true'] {
		color: #fff;
		border-top-color: var(--brand);
		font-weight: 700;
	}
	.achievements {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	.no-bots {
		margin: 0;
		font-size: 13px;
	}
	.roles,
	.how {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.roles li {
		display: flex;
		gap: 14px;
		align-items: center;
	}
	.role-art {
		flex-shrink: 0;
		display: flex;
	}
	.role-text {
		display: flex;
		flex-direction: column;
		gap: 4px;
		font-size: 14px;
		line-height: 1.4;
	}
	.role-text strong {
		font-size: 16px;
	}
	.team {
		font-size: 12px;
		font-weight: 600;
	}
	.team.good {
		color: #3fb950;
	}
	.team.bad {
		color: #ff7b72;
	}
	.shots {
		position: relative;
		display: flex;
		gap: 12px;
		overflow-x: auto;
		margin: 0 -16px;
		padding: 0 16px 6px;
		/* Snapping lines cards up with the padding, not with the screen's edge. */
		scroll-padding-inline: 16px;
		scroll-snap-type: x mandatory;
		scrollbar-width: none;
	}
	.shots::-webkit-scrollbar {
		display: none;
	}
	.shot {
		flex-shrink: 0;
		width: 150px;
		border: none;
		background: none;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 6px;
		text-align: left;
		cursor: zoom-in;
		scroll-snap-align: start;
	}
	.shot img {
		width: 150px;
		height: auto;
		aspect-ratio: 525 / 1137;
		object-fit: cover;
		border-radius: 12px;
		border: 1px solid var(--line);
		background: var(--surface);
	}
	.shot span {
		font-size: 13px;
		color: var(--muted);
		line-height: 1.3;
	}
	.how li {
		display: flex;
		gap: 12px;
		line-height: 1.5;
		font-size: 15px;
		color: var(--text-2);
	}
	.num {
		flex-shrink: 0;
		width: 28px;
		height: 28px;
		border-radius: 50%;
		background: var(--surface-2);
		display: flex;
		align-items: center;
		justify-content: center;
		font-weight: 700;
		font-size: 14px;
	}
	@media (hover: hover) and (pointer: fine) {
		.close:hover {
			background: rgba(50, 50, 50, 0.9);
		}
		.btn-dark:hover {
			background: #3a3a3a;
		}
		.tabs button:hover {
			color: #fff;
		}
		.shot img {
			transition: transform 0.2s ease;
		}
		.shot:hover img {
			transform: translateY(-4px);
		}
	}
	@media (min-width: 900px) {
		/* The poster on the left stays put while the details scroll on the right. Narrower
		   screens give the details more of the room. */
		.detail {
			max-width: 1120px;
			padding: 40px 32px 64px;
			display: grid;
			grid-template-columns: minmax(0, 36%) minmax(0, 1fr);
			gap: 40px;
			align-items: start;
		}
		.hero {
			position: sticky;
			top: calc(var(--topbar) + 24px);
			aspect-ratio: 358 / 290;
			border-radius: 12px;
			overflow: hidden;
			box-shadow: 0 10px 30px rgba(0, 0, 0, 0.5);
		}
		.hero::after {
			display: none;
		}
		/* The key art fills the poster, whatever it is drawn with (an SVG, or pictures in a box
		   with a height of its own). */
		.hero > :global(:first-child) {
			height: 100% !important;
		}
		.close {
			top: 12px;
		}
		.body {
			margin: 0;
			padding: 0;
			gap: 14px;
		}
		.body > .btn {
			width: auto;
			align-self: flex-start;
			min-width: 280px;
		}
		.tabs {
			margin: 8px 0 0;
			padding: 0;
			gap: 20px;
		}
		.roles {
			display: grid;
			grid-template-columns: repeat(auto-fill, minmax(260px, 1fr));
			gap: 20px 24px;
		}
		.shots {
			flex-wrap: wrap;
			overflow: visible;
			margin: 0;
			padding: 0;
		}
		.shot {
			width: 160px;
		}
		.shot img {
			width: 160px;
		}
	}
	@media (min-width: 1100px) {
		.detail {
			grid-template-columns: minmax(0, 440px) minmax(0, 1fr);
			gap: 48px;
		}
	}
</style>
