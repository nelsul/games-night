<script lang="ts">
	// Admins only: put a game in maintenance, or take it out. In maintenance a game stays listed
	// and its page stays open, but nobody can create a room for it or start a match (the server
	// refuses: api/maintenance.go). Matches already being played finish as usual.
	import { onMount } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { api, ApiError, type AdminGame } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import { haptic, ms } from '$lib/feel.svelte';
	import { setMaintenance } from '$lib/maintenance.svelte';
	import { session } from '$lib/session.svelte';
	import Icon from '$lib/components/Icon.svelte';

	const NOTE_MAX = 200;

	let list = $state<AdminGame[] | null>(null);
	let error = $state('');
	let busy = $state('');
	// The game whose maintenance is being turned on (or whose note is being changed).
	let editing = $state<AdminGame | null>(null);
	let note = $state('');

	function took(fresh: AdminGame[]) {
		list = [...fresh].sort((a, b) => a.name.localeCompare(b.name));
		for (const g of fresh) setMaintenance(g.id, g.maintenance);
	}

	async function load() {
		error = '';
		try {
			took(await api.get<AdminGame[]>('/admin/games'));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			list = [];
		}
	}

	onMount(() => {
		if (session.me?.is_admin) load();
	});

	function toggle(g: AdminGame) {
		if (g.maintenance) end(g);
		else edit(g);
	}

	function edit(g: AdminGame) {
		error = '';
		note = g.maintenance?.note ?? '';
		editing = g;
	}

	async function start() {
		const g = editing;
		if (!g) return;
		busy = g.id;
		try {
			took(await api.put<AdminGame[]>(`/admin/games/${g.id}/maintenance`, { note: note.trim() }));
			editing = null;
			haptic('success');
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = '';
		}
	}

	async function end(g: AdminGame) {
		error = '';
		busy = g.id;
		try {
			took(await api.del<AdminGame[]>(`/admin/games/${g.id}/maintenance`));
			haptic('success');
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = '';
		}
	}

	const close = () => {
		if (!busy) editing = null;
	};

	const fmt = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: 'short', hour: '2-digit', minute: '2-digit' });
	const when = (iso: string) => fmt.format(new Date(iso));
	const matches = (n: number) => (n === 1 ? '1 partida rolando agora' : `${n} partidas rolando agora`);
</script>

<svelte:head><title>Jogos em manutenção · Games Night</title></svelte:head>

<main class="page wide admin">
	<header>
		<a href="/perfil" aria-label="Voltar"><Icon name="back" /></a>
	</header>

	<h1>Jogos em manutenção</h1>
	{#if !session.me?.is_admin}
		<p class="muted">Só admins podem ver esta página.</p>
	{:else}
		<p class="muted intro">
			Um jogo em manutenção continua na lista e com a página aberta, mas ninguém cria sala nem começa partida dele. Partidas que já estão rolando
			terminam normalmente.
		</p>

		{#if error && !editing}<p class="error" role="alert">{error}</p>{/if}

		{#if list === null}
			<p class="muted">Carregando…</p>
		{:else}
			<ul class="list">
				{#each list as g (g.id)}
					<li class="item" class:off={!!g.maintenance}>
						<div class="top">
							<span class="text">
								<strong>{g.name}</strong>
								{#if g.maintenance}
									<span class="state maint"><Icon name="wrench" size={14} />Em manutenção desde {when(g.maintenance.since)}</span>
									{#if g.set_by}<span class="muted small-text">por {g.set_by}</span>{/if}
								{:else}
									<span class="state ok">Disponível</span>
								{/if}
								{#if g.playing}<span class="muted small-text">{matches(g.playing)}</span>{/if}
							</span>
							<button
								class="switch"
								role="switch"
								aria-checked={!!g.maintenance}
								aria-label="{g.name} em manutenção"
								disabled={busy === g.id}
								onclick={() => toggle(g)}
							>
								<span class="track"><span class="knob"></span></span>
							</button>
						</div>
						{#if g.maintenance}
							<div class="note-row">
								<p class="note" class:muted={!g.maintenance.note}>{g.maintenance.note || 'Sem aviso para os jogadores.'}</p>
								<button class="btn btn-ghost small" onclick={() => edit(g)} disabled={busy === g.id}>
									<Icon name="edit" size={16} />Aviso
								</button>
							</div>
						{/if}
					</li>
				{/each}
			</ul>
		{/if}
	{/if}
</main>

{#if editing}
	<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && close()} transition:fade={{ duration: ms(150) }}>
		<div
			class="sheet-card"
			role="dialog"
			aria-modal="true"
			aria-labelledby="maint-title"
			aria-describedby="maint-text"
			use:dialog={close}
			in:fly={{ y: 40, duration: ms(220) }}
		>
			<h2 id="maint-title">{editing.maintenance ? `Aviso: ${editing.name}` : `Colocar ${editing.name} em manutenção?`}</h2>
			<p id="maint-text" class="muted">
				{#if editing.maintenance}
					Quem abrir o jogo vê este aviso junto com "Em manutenção".
				{:else}
					Ninguém vai poder criar sala nem começar partida dele até você tirar da manutenção.
					{#if editing.playing === 1}A partida que está rolando termina normalmente.{:else if editing.playing}As {editing.playing} partidas que
						estão rolando terminam normalmente.{/if}
				{/if}
			</p>
			<div class="field">
				<label for="maint-note">Aviso para os jogadores (opcional)</label>
				<textarea id="maint-note" class="input area" bind:value={note} maxlength={NOTE_MAX} rows="3" placeholder="Ex.: Corrigindo um bug no placar."></textarea>
				<span class="muted count">{note.trim().length}/{NOTE_MAX}</span>
			</div>
			{#if error}<p class="error" role="alert">{error}</p>{/if}
			<button class="btn btn-primary btn-block" onclick={start} disabled={busy === editing.id}>
				<Icon name="wrench" size={18} />{editing.maintenance ? 'Salvar aviso' : 'Colocar em manutenção'}
			</button>
			<button class="btn btn-ghost btn-block" onclick={close} disabled={busy === editing.id}>Cancelar</button>
		</div>
	</div>
{/if}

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
	h1 {
		margin: 4px 0 0;
		font-size: 28px;
	}
	p {
		margin: 0;
	}
	.intro {
		font-size: 14px;
		line-height: 1.5;
	}
	.list {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.item {
		background: var(--surface);
		border-radius: var(--radius);
		border-left: 3px solid var(--ok);
		padding: 10px 12px 10px 14px;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.item.off {
		border-left-color: var(--gold);
	}
	.top {
		display: flex;
		align-items: center;
		gap: 12px;
	}
	.text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.text strong {
		font-size: 16px;
	}
	.state {
		display: inline-flex;
		align-items: center;
		gap: 5px;
		font-size: 13px;
		font-weight: 600;
	}
	.state.ok {
		color: var(--ok);
	}
	.state.maint {
		color: var(--gold);
	}
	.small-text {
		font-size: 12px;
	}
	.switch {
		width: 60px;
		height: 44px;
		flex-shrink: 0;
		padding: 0;
		border: none;
		background: none;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	.switch:disabled {
		opacity: 0.5;
		cursor: wait;
	}
	.track {
		width: 52px;
		height: 32px;
		border-radius: 16px;
		background: #4d4d4d;
		position: relative;
		transition: background-color 0.15s;
	}
	.knob {
		position: absolute;
		top: 3px;
		left: 3px;
		width: 26px;
		height: 26px;
		border-radius: 50%;
		background: #fff;
		transition: transform 0.15s;
	}
	.switch[aria-checked='true'] .track {
		background: var(--gold);
	}
	.switch[aria-checked='true'] .knob {
		transform: translateX(20px);
	}
	.note-row {
		display: flex;
		align-items: center;
		gap: 10px;
		border-top: 1px solid var(--line);
		padding-top: 8px;
	}
	.note {
		flex: 1;
		min-width: 0;
		font-size: 14px;
		line-height: 1.4;
		overflow-wrap: anywhere;
	}
	.small {
		height: 44px;
		padding: 0 12px;
		font-size: 14px;
	}
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 80;
		background: rgba(0, 0, 0, 0.75);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.sheet-card {
		width: 100%;
		max-width: 560px;
		background: var(--surface);
		border-radius: 16px 16px 0 0;
		padding: 24px 16px calc(20px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	.sheet-card h2 {
		margin: 0;
		font-size: 20px;
	}
	.sheet-card p {
		font-size: 14px;
		line-height: 1.5;
	}
	.area {
		height: auto;
		min-height: 84px;
		padding: 12px 14px;
		resize: vertical;
		font: inherit;
		font-size: 16px;
		line-height: 1.4;
	}
	.count {
		align-self: flex-end;
		font-size: 12px;
	}
	/* On desktop the games sit side by side, and the sheet becomes a dialog in the middle of
	   the screen. */
	@media (min-width: 900px) {
		.intro {
			max-width: 640px;
		}
		.list {
			display: grid;
			grid-template-columns: repeat(auto-fill, minmax(340px, 1fr));
			align-items: start;
		}
		.sheet {
			align-items: center;
			padding: calc(24px + var(--safe-top)) 24px calc(24px + var(--safe-bottom));
		}
		.sheet-card {
			border-radius: 16px;
			padding-bottom: 24px;
		}
	}
</style>
