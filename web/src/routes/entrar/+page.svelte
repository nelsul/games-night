<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { onMount } from 'svelte';
	import { accounts, api, ApiError, type Me } from '$lib/api';
	import { session } from '$lib/session.svelte';
	import { arrive, claimInvite, forgetCode, nextPath, pendingCode, rememberCode, signedInAs } from '$lib/invite-links';
	import Logo from '$lib/components/Logo.svelte';
	import InviteNote from '$lib/components/InviteNote.svelte';

	let step = $state<'email' | 'code'>('email');
	let email = $state('');
	let code = $state('');
	let error = $state('');
	let info = $state('');
	let busy = $state(false);

	// Where to go afterwards: the page in ?next=, or the one kept on the phone (an invite
	// opened before the browser was closed).
	const next = $derived(nextPath(page.url.searchParams.get('next')));
	// Someone arriving through an invite is most likely new here.
	const invited = $derived(!!next && (next.startsWith('/convite/') || next.startsWith('/sala/')));

	// A code sent less than 10 minutes ago: back to the code screen, even after the browser
	// was closed to read the e-mail.
	onMount(() => {
		const sent = pendingCode();
		if (sent) {
			email = sent.email;
			step = 'code';
		}
	});

	// Each step has one field: with a keyboard it's ready for typing. On a phone it waits for a
	// tap, rather than the keyboard covering the page before it has been read.
	function ready(node: HTMLInputElement) {
		if (matchMedia('(pointer: fine)').matches) node.focus();
	}

	async function sendCode(e?: SubmitEvent) {
		e?.preventDefault();
		error = '';
		info = '';
		busy = true;
		try {
			await accounts.post('/auth/request-code', { email, app: 'gamesnight' });
			rememberCode(email);
			claimInvite(email);
			if (step === 'code') info = 'Mandamos um código novo.';
			step = 'code';
			code = '';
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}

	async function verify(e?: SubmitEvent) {
		e?.preventDefault();
		if (busy) return;
		error = '';
		info = '';
		busy = true;
		try {
			// The account service logs you in to every nelsul.com app; Games Night then
			// links (or creates) your local profile.
			await accounts.post('/auth/verify', { email, code });
			forgetCode();
			session.me = await api.post<Me>('/me/sync');
			session.loaded = true;
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			busy = false;
			return;
		}
		const me = session.me;
		signedInAs(me.email);
		const to = nextPath(page.url.searchParams.get('next'));
		if (me.onboarded) {
			arrive(to ?? '/');
			await goto(to ?? '/', { replaceState: true }).catch(() => goto('/', { replaceState: true }));
		} else {
			await goto(to ? `/bem-vindo?next=${encodeURIComponent(to)}` : '/bem-vindo', { replaceState: true });
		}
	}

	function otherEmail() {
		forgetCode();
		step = 'email';
		error = '';
		info = '';
	}

	function onCodeInput() {
		code = code.replace(/\D/g, '').slice(0, 6);
		if (code.length === 6) verify();
	}
</script>

<svelte:head><title>Entrar · Games Night</title></svelte:head>

<main class="page login">
	<header><Logo size={34} /></header>

	<div class="card">
		<InviteNote path={next} />
		{#if step === 'email'}
			{#if invited}
				<h1>Criar conta</h1>
				<p class="muted">Só precisa do seu e-mail: mandamos um código, sem senha. Já tem conta no Games Night ou no Cotinha? Use o mesmo e-mail.</p>
			{:else}
				<h1>Entrar</h1>
				<p class="muted">Mandamos um código para o seu e-mail. Sem senha.</p>
			{/if}
			<form onsubmit={sendCode}>
				<div class="field">
					<label for="email">E-mail</label>
					<input
						id="email"
						class="input"
						type="email"
						autocomplete="email"
						inputmode="email"
						required
						bind:value={email}
						use:ready
					/>
				</div>
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				<button class="btn btn-brand btn-block" disabled={busy}>{busy ? 'Enviando…' : 'Receber código'}</button>
			</form>
		{:else}
			<h1>Digite o código</h1>
			<p class="muted">Enviamos 6 números para <strong class="email">{email}</strong>. Pode fechar o navegador para ver o e-mail: quando voltar, é só digitar o código.</p>
			<form onsubmit={verify}>
				<div class="field">
					<label for="code">Código</label>
					<input
						id="code"
						class="input code"
						type="text"
						inputmode="numeric"
						autocomplete="one-time-code"
						maxlength="6"
						required
						bind:value={code}
						oninput={onCodeInput}
						use:ready
					/>
				</div>
				{#if error}<p class="error" role="alert">{error}</p>{/if}
				{#if info}<p class="info" role="status">{info}</p>{/if}
				<button class="btn btn-brand btn-block" disabled={busy || code.length !== 6}>{busy ? 'Entrando…' : 'Entrar'}</button>
				<div class="links">
					<button type="button" class="link" onclick={() => sendCode()} disabled={busy}>Mandar outro código</button>
					<button type="button" class="link" onclick={otherEmail}>Usar outro e-mail</button>
				</div>
			</form>
		{/if}
	</div>
</main>

<style>
	.login {
		display: flex;
		flex-direction: column;
		gap: 40px;
		padding-bottom: 40px;
	}
	header {
		height: 48px;
		display: flex;
		align-items: center;
	}
	.card {
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding-top: 20px;
	}
	h1 {
		margin: 0;
		font-size: 32px;
		font-weight: 700;
	}
	p {
		margin: 0 0 12px;
		line-height: 1.45;
	}
	.email {
		color: #fff;
		overflow-wrap: anywhere;
	}
	form {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
	.code {
		font-family: var(--mono);
		font-size: 26px;
		letter-spacing: 10px;
		text-align: center;
	}
	.btn-brand {
		background: var(--brand);
		color: #fff;
	}
	.links {
		display: flex;
		justify-content: space-between;
		gap: 12px;
	}
	.info {
		margin: 0;
		color: var(--ok);
	}
	.link {
		background: none;
		border: none;
		color: var(--muted);
		text-decoration: underline;
		min-height: 44px;
		cursor: pointer;
	}
</style>
