<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount, tick } from 'svelte';
	import { api, ApiError, type Retro, type RetroSummary } from '$lib/api';
	import { retroStatusLine } from '$lib/retro';
	import Icon from '$lib/components/Icon.svelte';

	let retros = $state<RetroSummary[] | null>(null);
	let loadError = $state('');
	let creating = $state(false);
	let formEl = $state<HTMLElement>();

	let name = $state('');
	let busy = $state(false);
	let error = $state('');

	async function load() {
		loadError = '';
		try {
			retros = await api.get<RetroSummary[]>('/retrospectives');
		} catch {
			retros = [];
			loadError = 'Não deu para carregar suas retrospectivas.';
			return;
		}
		// Nothing here yet: go straight to the form.
		if (!retros.length) creating = true;
	}

	onMount(load);

	async function openForm() {
		creating = true;
		await tick();
		formEl?.scrollIntoView({ behavior: 'smooth', block: 'start' });
		formEl?.querySelector('input')?.focus({ preventScroll: true });
	}

	async function create(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		busy = true;
		try {
			const r = await api.post<Retro>('/retrospectives', { name });
			await goto(`/retrospectivas/${r.id}`);
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			busy = false;
		}
	}
</script>

<svelte:head><title>Retrospectivas · Games Night</title></svelte:head>

<main class="page retros">
	<header>
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
	</header>

	<div class="intro">
		<h1>Retrospectivas</h1>
		<p class="muted">Crie a sala, chame os amigos e inventem os prêmios. Todo mundo vota e o host revela quem levou cada um.</p>
	</div>

	{#if !creating}
		<button class="btn btn-primary btn-block" onclick={openForm}><Icon name="plus" size={18} />Criar retrospectiva</button>
	{/if}

	{#if creating}
		<section class="create" bind:this={formEl} aria-labelledby="create-title">
			<h2 id="create-title" class="row-title">Nova retrospectiva</h2>
			<form onsubmit={create}>
				<div class="field">
					<label for="retro-name">Nome</label>
					<input id="retro-name" class="input" maxlength="60" bind:value={name} placeholder="Retrospectiva 2026 da galera" autocomplete="off" />
				</div>
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<div class="two">
					{#if retros?.length}
						<button type="button" class="btn btn-ghost" onclick={() => (creating = false)} disabled={busy}>Cancelar</button>
					{/if}
					<button class="btn btn-primary" disabled={busy || !name.trim()}>{busy ? 'Criando…' : 'Criar'}</button>
				</div>
			</form>
		</section>
	{/if}

	{#if retros === null}
		<p class="muted">Carregando…</p>
	{:else if loadError}
		<div class="problem">
			<p class="error" role="alert">{loadError}</p>
			<button class="btn btn-ghost" onclick={load}>Tentar de novo</button>
		</div>
	{:else if retros.length}
		<section class="list" aria-labelledby="list-title">
			<h2 id="list-title" class="row-title">Suas retrospectivas</h2>
			<ul>
				{#each retros as r (r.id)}
					<li>
						<a href="/retrospectivas/{r.id}" class:past={r.status === 'done'}>
							<span class="badge" aria-hidden="true"><Icon name="trophy" size={24} /></span>
							<span class="text">
								<strong>{r.name}</strong>
								<span class="status" class:now={r.status === 'reveal' || (r.status === 'voting' && r.my_votes < r.awards)}>{retroStatusLine(r)}</span>
								{#if r.is_host}<span class="muted small">Você é o host</span>{/if}
							</span>
							<Icon name="next" size={18} />
						</a>
					</li>
				{/each}
			</ul>
		</section>
	{/if}
</main>

<style>
	.retros {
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
	.create,
	.list,
	.problem,
	form {
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.create {
		background: var(--surface);
		border-radius: var(--radius);
		padding: 14px 12px;
		scroll-margin-top: calc(12px + var(--safe-top));
	}
	.two {
		display: flex;
		gap: 10px;
	}
	.two .btn {
		flex: 1;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	li a {
		display: flex;
		align-items: center;
		gap: 14px;
		padding: 12px;
		border-radius: var(--radius);
		background: var(--surface);
		text-decoration: none;
		min-height: 72px;
		color: #fff;
	}
	li a > :global(svg) {
		flex-shrink: 0;
		color: var(--muted);
	}
	.badge {
		width: 52px;
		height: 52px;
		flex-shrink: 0;
		border-radius: 50%;
		background: rgba(227, 179, 65, 0.14);
		color: var(--gold);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.past .badge {
		background: var(--surface-2);
		color: var(--muted);
	}
	.text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 14px;
	}
	.text strong {
		font-size: 16px;
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.status {
		color: var(--text-2);
	}
	.status.now {
		color: var(--gold);
		font-weight: 700;
	}
	.small {
		font-size: 12px;
	}
	@media (hover: hover) and (pointer: fine) {
		li a:hover {
			background: var(--surface-2);
		}
	}
</style>
