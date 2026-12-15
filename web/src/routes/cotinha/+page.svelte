<script lang="ts">
	import { onMount } from 'svelte';
	import { replaceState } from '$app/navigation';
	import { page } from '$app/state';
	import { api, ApiError } from '$lib/api';
	import { money, openCotinha, type CotinhaView } from '$lib/cotinha';
	import Avatar from '$lib/components/Avatar.svelte';
	import CotinhaMark from '$lib/components/CotinhaMark.svelte';
	import Icon from '$lib/components/Icon.svelte';

	// The Cotinha tab: the person's Cotinha at a glance (balance, payments to confirm, who owes
	// whom, open cotinhas). Every tap opens that page of the full Cotinha (over the app, or in a
	// new tab on the web).
	let view = $state<CotinhaView | null>(null);
	let error = $state('');
	// 404: this site isn't set up to reach Cotinha. Nothing a retry can change.
	let unavailable = $state(false);
	let loading = false;

	// A push from Cotinha opens /cotinha?abrir=/pagamento/<id>: that page of the full Cotinha, once.
	function pushedPage(): string | null {
		const p = page.url.searchParams.get('abrir');
		if (!p || !/^\/(?:[A-Za-z0-9_-][A-Za-z0-9/_-]{0,119})?$/.test(p)) return null;
		replaceState('/cotinha', page.state);
		return p;
	}

	async function load() {
		if (loading) return;
		loading = true;
		try {
			view = await api.get<CotinhaView>('/cotinha');
			error = '';
			const pushed = pushedPage();
			if (pushed) open(pushed);
		} catch (e) {
			error = (e as Error).message || 'Não deu para abrir o Cotinha agora.';
			unavailable = e instanceof ApiError && e.status === 404;
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		void load();
		// Back from the full Cotinha (or from the background): what changed there shows here.
		const again = () => {
			if (document.visibilityState === 'visible' && !unavailable) void load();
		};
		document.addEventListener('visibilitychange', again);
		window.addEventListener('focus', again);
		return () => {
			document.removeEventListener('visibilitychange', again);
			window.removeEventListener('focus', again);
		};
	});

	const net = $derived(view ? view.toReceiveCents - view.toPayCents : 0);

	function open(path = '/') {
		if (view) void openCotinha(view, path).then(load);
	}

	function people(n: number) {
		return n === 1 ? '1 pessoa' : `${n} pessoas`;
	}
</script>

<svelte:head><title>Cotinha · Games Night</title></svelte:head>

<main class="page cotinha">
	<header>
		<CotinhaMark size={48} />
		<div>
			<p class="word">cotinha<span>.</span></p>
			<p class="muted">As contas com os seus amigos</p>
		</div>
	</header>

	{#if error && !view}
		<div class="card problem" role={unavailable ? 'status' : 'alert'}>
			<p>{error}</p>
			{#if !unavailable}<button class="btn btn-ghost" onclick={load}>Tentar de novo</button>{/if}
		</div>
	{:else if !view}
		<div class="card balance skeleton" aria-busy="true" aria-label="Carregando o Cotinha"></div>
	{:else}
		<section class="card balance" aria-label="Saldo geral">
			<span class="label">Saldo geral</span>
			<strong class="big" class:neg={net < 0}>{net >= 0 ? '+ ' : '− '}{money(Math.abs(net))}</strong>
			<div class="split">
				<div><span class="muted">A receber</span><b class="pos">{money(view.toReceiveCents)}</b></div>
				<div><span class="muted">A pagar</span><b class="neg">{money(view.toPayCents)}</b></div>
			</div>
		</section>

		{#each view.toConfirm as p (p.id)}
			<button class="notice" onclick={() => open(`/pagamento/${p.id}`)}>
				<span class="coin" aria-hidden="true"><Icon name="check" size={18} /></span>
				<span class="text"><strong>{p.payer} pagou {money(p.amountCents)}</strong><span class="muted">Falta você confirmar</span></span>
				<span class="chip">Conferir</span>
			</button>
		{/each}
		{#if view.moreToConfirm}
			<button class="more" onclick={() => open('/')}>E mais {view.moreToConfirm} para conferir no Cotinha</button>
		{/if}

		<section aria-labelledby="com-quem">
			<h2 id="com-quem">Com quem</h2>
			{#if view.people.length === 0}
				<p class="muted empty">Tudo quitado por aqui.</p>
			{:else}
				<ul>
					{#each view.people as p (p.id)}
						<li>
							<button class="row" onclick={() => open(`/pagar/${p.id}`)}>
								<Avatar user={{ id: p.id, name: p.name, avatar_url: p.avatarUrl }} size={40} />
								<span class="text">
									<strong>{p.name}</strong>
									<span class="muted">{p.note || (p.handle ? '@' + p.handle : '')}</span>
								</span>
								<span class="amount">
									<span class="muted">{p.netCents >= 0 ? 'te deve' : 'você deve'}</span>
									<b class:pos={p.netCents >= 0} class:neg={p.netCents < 0}>{money(Math.abs(p.netCents))}</b>
								</span>
							</button>
						</li>
					{/each}
				</ul>
				{#if view.morePeople}
					<button class="more" onclick={() => open('/')}>E mais {people(view.morePeople)}</button>
				{/if}
			{/if}
		</section>

		<section aria-labelledby="em-aberto">
			<h2 id="em-aberto">Em aberto</h2>
			{#if view.open.length === 0}
				<p class="muted empty">Nenhuma cotinha em aberto.</p>
			{:else}
				<ul>
					{#each view.open as c (c.id)}
						<li>
							<button class="row" onclick={() => open(`/cotinha/${c.id}`)}>
								{#if c.photoUrl}
									<img class="thumb" src={c.photoUrl} alt="" />
								{:else}
									<span class="thumb" aria-hidden="true">R$</span>
								{/if}
								<span class="text">
									<strong>{c.title}</strong>
									<span class="muted">{c.mine ? `Você pagou ${money(c.totalCents)}` : `${c.creditor} pagou`} · {people(c.people)}</span>
								</span>
								<span class="amount">
									<span class="muted">{c.mine ? 'falta receber' : 'falta pagar'}</span>
									<b class:pos={c.mine} class:neg={!c.mine}>{money(c.outstandingCents)}</b>
								</span>
							</button>
						</li>
					{/each}
				</ul>
				{#if view.moreOpen}
					<button class="more" onclick={() => open('/cotinhas')}>E mais {view.moreOpen} em aberto</button>
				{/if}
			{/if}
		</section>

		<div class="actions">
			<button class="btn btn-block go" onclick={() => open('/')}><CotinhaMark size={24} />Abrir o Cotinha completo</button>
			<button class="btn btn-ghost btn-block" onclick={() => open('/nova')}><Icon name="plus" size={18} />Nova cotinha</button>
		</div>
	{/if}
</main>

<style>
	.cotinha {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	header {
		display: flex;
		align-items: center;
		gap: 12px;
		margin-top: 8px;
	}
	header p {
		margin: 0;
	}
	/* Cotinha's wordmark: lowercase, heavy, the lime dot. */
	.word {
		font-size: 30px;
		font-weight: 800;
		letter-spacing: -0.03em;
		line-height: 1;
		margin-bottom: 4px !important;
	}
	.word span {
		color: var(--cotinha);
	}
	.muted {
		color: var(--muted);
	}
	.card {
		background: var(--surface);
		border-radius: 10px;
		padding: 18px;
	}
	.balance {
		display: flex;
		flex-direction: column;
		gap: 6px;
		border-left: 4px solid var(--cotinha);
	}
	.skeleton {
		height: 150px;
		opacity: 0.6;
	}
	.label {
		font-family: var(--display);
		font-size: 18px;
		letter-spacing: 0.04em;
		color: var(--muted);
	}
	.big {
		font-family: var(--display);
		font-size: 52px;
		line-height: 1;
		color: var(--cotinha);
		font-weight: 400;
	}
	.big.neg {
		color: var(--cotinha-owe);
	}
	.split {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 12px;
		margin-top: 8px;
		padding-top: 12px;
		border-top: 1px solid var(--line);
	}
	.split div {
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 13px;
	}
	.split b {
		font-size: 18px;
	}
	.pos {
		color: var(--cotinha);
	}
	.neg {
		color: var(--cotinha-owe);
	}
	h2 {
		font-family: var(--display);
		font-weight: 400;
		font-size: 24px;
		letter-spacing: 0.02em;
		margin: 6px 0 8px;
	}
	ul {
		list-style: none;
		margin: 0;
		padding: 0;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	button.row,
	.notice {
		width: 100%;
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 12px;
		border: none;
		border-radius: 8px;
		background: var(--surface);
		color: var(--text);
		text-align: left;
		font: inherit;
		cursor: pointer;
	}
	.notice {
		background: rgba(198, 244, 50, 0.1);
		border: 1px solid rgba(198, 244, 50, 0.35);
	}
	.coin {
		width: 36px;
		height: 36px;
		border-radius: 50%;
		background: var(--cotinha);
		color: var(--cotinha-ink);
		display: flex;
		align-items: center;
		justify-content: center;
		flex-shrink: 0;
	}
	.chip {
		background: var(--cotinha);
		color: var(--cotinha-ink);
		font-weight: 800;
		font-size: 13px;
		padding: 6px 10px;
		border-radius: 999px;
	}
	.text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.text strong,
	.text .muted {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}
	.text .muted,
	.amount .muted {
		font-size: 13px;
	}
	.amount {
		display: flex;
		flex-direction: column;
		align-items: flex-end;
		gap: 2px;
		flex-shrink: 0;
	}
	.amount b {
		font-size: 16px;
	}
	.thumb {
		width: 40px;
		height: 40px;
		border-radius: 8px;
		object-fit: cover;
		flex-shrink: 0;
		background: var(--surface-2);
		color: var(--cotinha);
		font-weight: 800;
		font-size: 14px;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.empty {
		margin: 0;
	}
	.more {
		background: none;
		border: none;
		color: var(--cotinha);
		font: inherit;
		font-weight: 600;
		font-size: 14px;
		padding: 8px 0 0;
		text-align: left;
		cursor: pointer;
	}
	.actions {
		display: flex;
		flex-direction: column;
		gap: 10px;
		margin-top: 8px;
	}
	.go {
		background: var(--cotinha);
		color: var(--cotinha-ink);
	}
	.problem {
		display: flex;
		flex-direction: column;
		gap: 12px;
		align-items: flex-start;
	}
	.problem p {
		margin: 0;
	}
</style>
