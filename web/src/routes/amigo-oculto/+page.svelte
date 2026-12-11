<script lang="ts">
	import { goto } from '$app/navigation';
	import { onMount, tick } from 'svelte';
	import { api, type SecretSanta, type SecretSantaSummary } from '$lib/api';
	import { addDays, phoneToday, shortDay, shortMonth, statusLine } from '$lib/secret-santa';
	import Icon from '$lib/components/Icon.svelte';
	import SecretSantaForm, { type SantaFormValues } from '$lib/components/SecretSantaForm.svelte';

	let groups = $state<SecretSantaSummary[] | null>(null);
	let loadError = $state('');
	let creating = $state(false);
	let formEl = $state<HTMLElement>();

	// The server's today, read off any group (exchange day minus days left); the phone's
	// otherwise. Only the date picker's first day: the API checks the date itself.
	const today = $derived(groups?.length ? addDays(groups[0].exchange_on, -groups[0].days_left) : phoneToday());

	async function load() {
		loadError = '';
		try {
			groups = await api.get<SecretSantaSummary[]>('/secret-santas');
		} catch {
			groups = [];
			loadError = 'Não deu para carregar seus amigos ocultos.';
			return;
		}
		// Nothing here yet: go straight to the form.
		if (!groups.length) creating = true;
	}

	onMount(load);

	async function openForm() {
		creating = true;
		await tick();
		formEl?.scrollIntoView({ behavior: 'smooth', block: 'start' });
		formEl?.querySelector('input')?.focus({ preventScroll: true });
	}

	async function create(values: SantaFormValues) {
		const s = await api.post<SecretSanta>('/secret-santas', values);
		await goto(`/amigo-oculto/${s.id}`);
	}
</script>

<svelte:head><title>Amigo oculto · Games Night</title></svelte:head>

<main class="page santas">
	<header>
		<a href="/" aria-label="Voltar ao início"><Icon name="back" /></a>
	</header>

	<div class="intro">
		<h1>Amigo oculto</h1>
		<p class="muted">Crie o grupo, chame os amigos e sorteie. Cada um só vê quem tirou.</p>
	</div>

	{#if !creating}
		<button class="btn btn-primary btn-block" onclick={openForm}><Icon name="plus" size={18} />Criar amigo oculto</button>
	{/if}

	{#if creating}
		<section class="create" bind:this={formEl} aria-labelledby="create-title">
			<h2 id="create-title" class="row-title">Novo amigo oculto</h2>
			<SecretSantaForm
				{today}
				submitLabel="Criar"
				busyLabel="Criando…"
				onsubmit={create}
				oncancel={groups?.length ? () => (creating = false) : undefined}
			/>
		</section>
	{/if}

	{#if groups === null}
		<p class="muted">Carregando…</p>
	{:else if loadError}
		<div class="problem">
			<p class="error" role="alert">{loadError}</p>
			<button class="btn btn-ghost" onclick={load}>Tentar de novo</button>
		</div>
	{:else if groups.length}
		<section class="list" aria-labelledby="list-title">
			<h2 id="list-title" class="row-title">Seus grupos</h2>
			<ul>
				{#each groups as g (g.id)}
					<li>
						<a href="/amigo-oculto/{g.id}" class:past={g.days_left < 0}>
							<span class="day" aria-hidden="true">
								<span class="num">{g.exchange_on.slice(8, 10)}</span>
								<span class="mon">{shortMonth(g.exchange_on)}</span>
							</span>
							<span class="text">
								<strong>{g.name}</strong>
								<span class="sr-only">Troca em {shortDay(g.exchange_on)}.</span>
								<span class="status" class:today={g.days_left === 0 && g.drawn}>{statusLine(g)}</span>
								{#if g.is_organizer}<span class="muted small">Você organiza</span>{/if}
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
	.santas {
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
	.problem {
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
	.day {
		width: 52px;
		flex-shrink: 0;
		display: flex;
		flex-direction: column;
		align-items: center;
		background: #1b0b0e;
		border-top: 3px solid var(--brand);
		border-radius: 4px;
		padding: 4px 0 6px;
	}
	.past .day {
		border-top-color: var(--line-strong);
	}
	.num {
		font-family: var(--display);
		font-size: 28px;
		line-height: 1;
		padding-top: 2px;
	}
	.mon {
		font-size: 11px;
		font-weight: 700;
		text-transform: uppercase;
		letter-spacing: 1px;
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
	.status.today {
		color: #fff;
		font-weight: 700;
	}
	.small {
		font-size: 12px;
	}
</style>
