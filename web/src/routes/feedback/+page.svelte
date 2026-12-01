<script lang="ts">
	// Send feedback, a bug report or a game idea, with your name or anonymously.
	// Only admins read them (/admin/feedbacks). Inside a room the same form opens from a
	// floating button (FeedbackButton).
	import { page } from '$app/state';
	import { scale, fly } from 'svelte/transition';
	import { backOut } from 'svelte/easing';
	import type { FeedbackKind } from '$lib/api';
	import { ms } from '$lib/feel.svelte';
	import FeedbackForm from '$lib/components/FeedbackForm.svelte';
	import Icon from '$lib/components/Icon.svelte';

	const asked = page.url.searchParams.get('tipo');
	let kind = $state<FeedbackKind>(['feedback', 'bug', 'idea'].includes(asked ?? '') ? (asked as FeedbackKind) : 'feedback');
	let sent = $state(false);
	let anonymous = $state(false);
	let round = $state(0);

	function again() {
		sent = false;
		round++;
	}
</script>

<svelte:head><title>Feedback · Games Night</title></svelte:head>

<main class="page fb">
	<header>
		<a href="/perfil" aria-label="Voltar"><Icon name="back" /></a>
	</header>

	{#if sent}
		<section class="thanks" aria-live="polite">
			<span class="badge" in:scale={{ start: 0.3, duration: ms(500), easing: backOut }}><Icon name="check" size={44} /></span>
			<h1 in:fly={{ y: 12, duration: ms(300), delay: ms(150) }}>Valeu!</h1>
			<p class="muted" in:fly={{ y: 12, duration: ms(300), delay: ms(250) }}>
				{anonymous ? 'Recebemos, sem o seu nome.' : 'Recebemos. Se precisar, a gente te chama.'}
			</p>
			<button class="btn btn-primary btn-block" onclick={again}>Enviar outro</button>
			<a class="btn btn-ghost btn-block" href="/">Voltar ao início</a>
		</section>
	{:else}
		<h1>Fale com a gente</h1>
		<p class="muted">Feedback, bugs e ideias de jogos novos. Quem lê é o time do Games Night.</p>

		{#key round}
			<FeedbackForm bind:kind onsent={(a) => ((anonymous = a), (sent = true))} />
		{/key}
	{/if}
</main>

<style>
	.fb {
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
		line-height: 1.45;
	}
	.thanks {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		text-align: center;
		margin-top: 12vh;
	}
	.badge {
		width: 88px;
		height: 88px;
		border-radius: 50%;
		background: #238636;
		display: flex;
		align-items: center;
		justify-content: center;
		box-shadow: 0 0 40px rgba(63, 185, 80, 0.45);
	}
	.thanks h1 {
		margin: 8px 0 0;
	}
	.thanks .btn-primary {
		margin-top: 16px;
	}
</style>
