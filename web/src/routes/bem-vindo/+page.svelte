<script lang="ts">
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import { accounts, api, ApiError, type Me } from '$lib/api';
	import { session } from '$lib/session.svelte';
	import Logo from '$lib/components/Logo.svelte';
	import PhotoPicker from '$lib/components/PhotoPicker.svelte';
	import HandleField from '$lib/components/HandleField.svelte';
	import InviteNote from '$lib/components/InviteNote.svelte';
	import { arrive, isInvite, nextPath } from '$lib/invite-links';

	let name = $state(session.me?.name ?? '');
	let handle = $state(session.me?.handle ?? '');
	let handleOk = $state(false);
	const handleReady = $derived(handleOk || (!!session.me?.handle && handle === session.me.handle));
	let error = $state('');
	let busy = $state(false);
	// Where to go afterwards: ?next=, or the page kept on the phone (an invite opened before
	// the browser was closed).
	const next = $derived(nextPath(page.url.searchParams.get('next')));
	// Someone headed for an invite or a room sees whose it is at the top, in the logo's place,
	// with a smaller photo, so the button still fits on a small phone.
	const invited = $derived(!!next && (isInvite(next) || next.startsWith('/sala/')));

	async function save(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		busy = true;
		try {
			await accounts.patch('/me', { name, handle });
			session.me = await api.post<Me>('/me/sync');
			const to = next ?? '/';
			arrive(to);
			await goto(to, { replaceState: true }).catch(() => goto('/', { replaceState: true }));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
			busy = false;
		}
	}
</script>

<svelte:head><title>Bem-vindo · Games Night</title></svelte:head>

<main class="page welcome">
	{#if invited}
		<InviteNote path={next} compact />
	{:else}
		<header><Logo size={30} /></header>
	{/if}
	<h1>Como a galera te chama?</h1>
	<PhotoPicker size={invited ? 88 : 112} />
	<form onsubmit={save}>
		<div class="field">
			<label for="name">Seu nome</label>
			<input id="name" class="input" maxlength="24" autocomplete="nickname" required bind:value={name} />
		</div>
		<HandleField bind:handle bind:ok={handleOk} current={session.me?.handle ?? ''} suggestFrom={name} />
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="btn btn-primary btn-block" disabled={busy || !name.trim() || !handleReady}>Continuar</button>
	</form>
</main>

<style>
	.welcome {
		display: flex;
		flex-direction: column;
		gap: 20px;
	}
	header {
		height: 48px;
		display: flex;
		align-items: center;
	}
	h1 {
		margin: 0;
		font-size: 28px;
		font-weight: 600;
		text-align: center;
	}
	form {
		display: flex;
		flex-direction: column;
		gap: 16px;
	}
</style>
