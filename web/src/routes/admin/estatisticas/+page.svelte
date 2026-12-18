<script lang="ts">
	// Admins only: how much the site is being used. What's happening right now (people with the
	// site open, open rooms), then each count over the last 24 hours, 7 days and 30 days, and
	// the games ranked by matches. Everything is a count: nobody is named (api/stats.go).
	import { onMount } from 'svelte';
	import { api, ApiError, type AdminStats, type StatWindows } from '$lib/api';
	import { session } from '$lib/session.svelte';
	import Icon from '$lib/components/Icon.svelte';

	let stats = $state<AdminStats | null>(null);
	let error = $state('');
	let loading = $state(false);

	async function load() {
		if (loading) return;
		error = '';
		loading = true;
		try {
			stats = await api.get<AdminStats>('/admin/stats');
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		if (!session.me?.is_admin) return;
		load();
		// Back on this tab: the numbers of a while ago are stale.
		const onVisible = () => {
			if (!document.hidden) load();
		};
		document.addEventListener('visibilitychange', onVisible);
		return () => document.removeEventListener('visibilitychange', onVisible);
	});

	type Window = keyof StatWindows;
	const windows: { key: Window; label: string; long: string }[] = [
		{ key: 'day', label: '24 h', long: 'nas últimas 24 horas' },
		{ key: 'week', label: '7 dias', long: 'nos últimos 7 dias' },
		{ key: 'month', label: '30 dias', long: 'nos últimos 30 dias' },
		{ key: 'total', label: 'Total', long: 'desde o começo' }
	];

	const rows = $derived<{ label: string; hint?: string; values: StatWindows }[]>(
		stats
			? [
					{ label: 'Salas criadas', values: stats.rooms.created },
					{ label: 'Partidas iniciadas', values: stats.matches },
					{ label: 'Pessoas que usaram', hint: 'abriram o site com a conta', values: stats.people.active },
					{ label: 'Pessoas novas', hint: 'criaram a conta', values: { ...stats.people.new, total: stats.people.total } },
					{ label: 'Amigos ocultos criados', values: stats.secret_santas },
					{ label: 'Retrospectivas criadas', values: stats.retros }
				]
			: []
	);

	// The games' ranking follows the window picked here.
	let picked = $state<Window>('month');
	const pickedLong = $derived(windows.find((w) => w.key === picked)?.long ?? '');
	const ranking = $derived(
		[...(stats?.games ?? [])].sort((a, b) => b.matches[picked] - a.matches[picked] || a.name.localeCompare(b.name, 'pt-BR'))
	);
	const top = $derived(Math.max(1, ...ranking.map((g) => g.matches[picked])));
	const played = $derived(ranking.filter((g) => g.matches[picked] > 0).length);

	const fmt = new Intl.NumberFormat('pt-BR');
	const n = (v: number) => fmt.format(v);
	const clock = new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' });
	const matches = (v: number) => (v === 1 ? '1 partida' : `${n(v)} partidas`);
	/** Every window of a game, for the pointer's tooltip (on its name and its bar). */
	const detail = (m: StatWindows) => windows.map((w) => `${w.label}: ${n(m[w.key])}`).join(' · ');
</script>

<svelte:head><title>Estatísticas · Games Night</title></svelte:head>

<main class="page wide admin">
	<header>
		<a href="/perfil" aria-label="Voltar"><Icon name="back" /></a>
	</header>

	<div class="title">
		<h1>Estatísticas</h1>
		{#if session.me?.is_admin}
			<button class="btn btn-ghost small" onclick={load} disabled={loading}>
				<Icon name="rotate" size={18} />{loading ? 'Atualizando…' : 'Atualizar'}
			</button>
		{/if}
	</div>

	{#if !session.me?.is_admin}
		<p class="muted">Só admins podem ver esta página.</p>
	{:else}
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#if !stats}
			{#if !error}<p class="muted">Carregando…</p>{/if}
		{:else}
			<p class="muted stamp">Números das {clock.format(new Date(stats.at))}. Só contagens: ninguém é identificado. Bots não contam.</p>

			<div class="cols">
				<div class="col">
					<section aria-labelledby="now-title">
						<h2 id="now-title" class="row-title"><span class="live" aria-hidden="true"></span>Agora</h2>
						<dl class="tiles">
							<div class="tile">
								<dt>Pessoas online</dt>
								<dd>{n(stats.people.online)}</dd>
								<span class="sub">com o site aberto</span>
							</div>
							<div class="tile">
								<dt>Salas abertas</dt>
								<dd>{n(stats.rooms.open)}</dd>
								<span class="sub">{stats.rooms.playing === 1 ? '1 com partida rolando' : `${n(stats.rooms.playing)} com partida rolando`}</span>
							</div>
						</dl>
					</section>

					<section aria-labelledby="period-title">
						<h2 id="period-title" class="row-title">Por período</h2>
						<div class="table-wrap">
							<table>
								<thead>
									<tr>
										<th scope="col"><span class="sr-only">O quê</span></th>
										{#each windows as w (w.key)}<th scope="col" class="num">{w.label}</th>{/each}
									</tr>
								</thead>
								<tbody>
									{#each rows as r (r.label)}
										<tr>
											<th scope="row">{r.label}{#if r.hint}<span class="hint">{r.hint}</span>{/if}</th>
											{#each windows as w (w.key)}<td class="num" class:zero={!r.values[w.key]}>{n(r.values[w.key])}</td>{/each}
										</tr>
									{/each}
								</tbody>
							</table>
						</div>
					</section>
				</div>

				<section class="col" aria-labelledby="games-title">
					<h2 id="games-title" class="row-title">Jogos mais jogados</h2>
					<div class="picker" role="radiogroup" aria-label="Período">
						{#each windows as w (w.key)}
							<button role="radio" aria-checked={picked === w.key} onclick={() => (picked = w.key)}>{w.label}</button>
						{/each}
					</div>
					<p class="muted summary">
						{stats.matches[picked] ? `${matches(stats.matches[picked])} ${pickedLong}, em ${played === 1 ? '1 jogo' : `${played} jogos`}.` : `Nenhuma partida ${pickedLong}.`}
					</p>
					<ol class="ranking">
						{#each ranking as g, i (g.id)}
							{@const v = g.matches[picked]}
							<li class:none={!v}>
								<span class="pos" aria-hidden="true">{v ? i + 1 : ''}</span>
								<span class="name" title={detail(g.matches)}>
									<strong>{g.name}</strong>
									{#if g.playing}<span class="playing">{g.playing === 1 ? '1 rolando agora' : `${g.playing} rolando agora`}</span>{/if}
								</span>
								<span class="value">{n(v)}<span class="sr-only"> {v === 1 ? 'partida' : 'partidas'}</span></span>
								<span class="track" aria-hidden="true" title={detail(g.matches)}><span class="bar" style="width: {(v / top) * 100}%"></span></span>
							</li>
						{/each}
					</ol>
				</section>
			</div>
		{/if}
	{/if}
</main>

<style>
	.admin {
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	header {
		height: 44px;
		display: flex;
		align-items: center;
	}
	header a {
		width: 44px;
		height: 44px;
		display: flex;
		align-items: center;
		justify-content: center;
		margin-left: -10px;
	}
	.title {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 12px;
		margin-top: 4px;
	}
	h1 {
		margin: 0;
		font-size: 28px;
	}
	p {
		margin: 0;
	}
	.small {
		height: 44px;
		padding: 0 12px;
		font-size: 14px;
	}
	.stamp {
		font-size: 13px;
		line-height: 1.45;
	}
	.cols,
	.col,
	section {
		display: flex;
		flex-direction: column;
		gap: 12px;
		min-width: 0;
	}
	.cols,
	.col {
		gap: 22px;
	}
	.row-title {
		display: flex;
		align-items: center;
		gap: 8px;
	}
	.live {
		width: 9px;
		height: 9px;
		border-radius: 50%;
		background: var(--ok);
		animation: live 1.6s ease-in-out infinite;
	}
	@keyframes live {
		50% {
			opacity: 0.3;
		}
	}

	/* ---- Now ---- */
	.tiles {
		margin: 0;
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 10px;
	}
	.tile {
		background: var(--surface);
		border-radius: var(--radius);
		padding: 12px 14px 14px;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.tile dt {
		font-size: 13px;
		color: var(--muted);
	}
	.tile dd {
		margin: 0;
		font-family: var(--display);
		font-size: 52px;
		line-height: 1;
		letter-spacing: 1px;
		font-variant-numeric: tabular-nums;
	}
	.sub {
		font-size: 12px;
		color: var(--muted);
	}

	/* ---- By period ---- */
	.table-wrap {
		background: var(--surface);
		border-radius: var(--radius);
		padding: 4px 12px 6px;
	}
	table {
		width: 100%;
		border-collapse: collapse;
		table-layout: fixed;
	}
	thead th {
		font-size: 12px;
		font-weight: 600;
		color: var(--muted);
		padding: 10px 0 8px;
	}
	th:first-child {
		width: 40%;
	}
	tbody th {
		text-align: left;
		font-size: 14px;
		font-weight: 600;
		line-height: 1.25;
		padding: 11px 6px 11px 0;
	}
	.hint {
		display: block;
		font-size: 12px;
		font-weight: 400;
		color: var(--muted);
	}
	tbody tr {
		border-top: 1px solid var(--line);
	}
	.num {
		text-align: right;
		font-variant-numeric: tabular-nums;
		white-space: nowrap;
	}
	td.num {
		font-size: 16px;
		font-weight: 700;
	}
	td:last-child,
	thead th:last-child {
		color: var(--text-2);
	}
	td.zero {
		color: #7a7a7a;
		font-weight: 500;
	}

	/* ---- Games ---- */
	.picker {
		display: grid;
		grid-template-columns: repeat(4, minmax(0, 1fr));
		gap: 4px;
		padding: 4px;
		border-radius: var(--radius);
		background: var(--surface);
	}
	.picker button {
		height: 40px;
		border: none;
		border-radius: 4px;
		background: none;
		color: var(--muted);
		font-size: 14px;
		font-weight: 600;
		cursor: pointer;
	}
	.picker button[aria-checked='true'] {
		background: var(--surface-2);
		color: #fff;
	}
	.summary {
		font-size: 14px;
	}
	.ranking {
		list-style: none;
		margin: 0;
		padding: 4px 12px;
		background: var(--surface);
		border-radius: var(--radius);
	}
	/* A name and its number on one line, and its bar under them: one hue, since the length is
	   the only thing being compared. */
	.ranking li {
		display: grid;
		grid-template-columns: 22px minmax(0, 1fr) auto;
		grid-template-areas:
			'pos name value'
			'.   track track';
		align-items: baseline;
		column-gap: 6px;
		row-gap: 6px;
		padding: 11px 0 12px;
	}
	.ranking li + li {
		border-top: 1px solid var(--line);
	}
	.pos {
		grid-area: pos;
		font-size: 13px;
		font-weight: 700;
		color: var(--muted);
		font-variant-numeric: tabular-nums;
	}
	.name {
		grid-area: name;
		min-width: 0;
		display: flex;
		flex-wrap: wrap;
		align-items: baseline;
		column-gap: 8px;
	}
	.name strong {
		font-size: 15px;
		overflow-wrap: anywhere;
	}
	.playing {
		font-size: 12px;
		color: var(--ok);
		white-space: nowrap;
	}
	.value {
		grid-area: value;
		font-size: 16px;
		font-weight: 700;
		font-variant-numeric: tabular-nums;
	}
	.track {
		grid-area: track;
		height: 8px;
		background: rgba(255, 255, 255, 0.06);
		border-radius: 0 4px 4px 0;
		overflow: hidden;
	}
	.bar {
		display: block;
		height: 100%;
		min-width: 2px;
		background: var(--brand);
		border-radius: 0 4px 4px 0;
		transition: width 0.35s ease;
	}
	.none .name strong,
	.none .value {
		color: #7a7a7a;
		font-weight: 500;
	}
	/* Not played in this window: the name and a zero, no empty bar. */
	.none .track {
		display: none;
	}
	.ranking li.none {
		padding: 9px 0;
	}

	/* Desktop: now and the periods on the left, the games on the right. */
	@media (min-width: 900px) {
		.cols {
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
			gap: 40px;
			align-items: start;
		}
		.tile dd {
			font-size: 64px;
		}
	}
	@media (hover: hover) and (pointer: fine) {
		.picker button:not([aria-checked='true']):hover {
			color: #fff;
		}
		.ranking li:hover .track {
			background: rgba(255, 255, 255, 0.12);
		}
	}
</style>
