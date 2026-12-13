<script lang="ts">
	// A small tab on the right edge of a room (lobby or match): it opens the feedback form
	// over the game, so nobody has to leave the match to report a bug. The game being
	// played goes along with it. It sits below the games' own sheets (z-index 40), so it
	// never covers a choice the game is asking for.
	import { fade, fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import FeedbackForm from './FeedbackForm.svelte';
	import Icon from './Icon.svelte';
	import type { FeedbackKind } from '$lib/api';

	let { game }: { game?: { id: string; name: string } } = $props();

	let open = $state(false);
	let sent = $state<null | { anonymous: boolean }>(null);
	let kind = $state<FeedbackKind>('bug');

	function show() {
		sent = null;
		kind = 'bug';
		open = true;
	}

	function onkeydown(e: KeyboardEvent) {
		if (open && e.key === 'Escape') open = false;
	}
</script>

<svelte:window {onkeydown} />

<button class="tab" onclick={show} aria-label="Mandar feedback ou reportar um bug" title="Feedback ou bug">
	<Icon name="bug" size={18} />
</button>

{#if open}
	<div class="fb-sheet" role="dialog" aria-modal="true" aria-labelledby="fb-title" transition:fade={{ duration: ms(150) }}>
		<button class="backdrop" onclick={() => (open = false)} aria-label="Fechar"></button>
		<div class="card" in:fly={{ y: 60, duration: ms(260) }}>
			<header>
				<h2 id="fb-title">{sent ? 'Valeu!' : 'Fale com a gente'}</h2>
				<button class="close" onclick={() => (open = false)} aria-label="Fechar"><Icon name="close" size={20} /></button>
			</header>
			{#if sent}
				<p class="muted">{sent.anonymous ? 'Recebemos, sem o seu nome.' : 'Recebemos. Se precisar, a gente te chama.'}</p>
				<button class="btn btn-primary btn-block" onclick={() => (open = false)}>Voltar ao jogo</button>
			{:else}
				<FeedbackForm bind:kind {game} onsent={(anonymous) => (sent = { anonymous })} />
			{/if}
		</div>
	</div>
{/if}

<style>
	.tab {
		position: fixed;
		right: 0;
		top: 42%;
		z-index: 40;
		width: 30px;
		height: 44px;
		padding: 0 0 0 4px;
		border: 1px solid rgba(255, 255, 255, 0.18);
		border-right: none;
		border-radius: 12px 0 0 12px;
		background: rgba(20, 20, 20, 0.72);
		color: rgba(255, 255, 255, 0.8);
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		-webkit-backdrop-filter: blur(6px);
		backdrop-filter: blur(6px);
	}
	.tab:active {
		background: rgba(40, 40, 40, 0.9);
	}
	.fb-sheet {
		position: fixed;
		inset: 0;
		z-index: 150;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		background: rgba(0, 0, 0, 0.7);
		font-family: var(--sans);
		color: var(--text);
	}
	.backdrop {
		position: absolute;
		inset: 0;
		border: none;
		background: none;
		cursor: default;
	}
	.card {
		position: relative;
		width: 100%;
		max-width: 560px;
		max-height: calc(100dvh - 24px - var(--safe-top));
		overflow-y: auto;
		overscroll-behavior: contain;
		background: var(--bg);
		border-radius: 18px 18px 0 0;
		padding: 16px 16px calc(18px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 14px;
	}
	header {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	h2 {
		margin: 0;
		font-size: 22px;
	}
	.close {
		width: 40px;
		height: 40px;
		margin-right: -8px;
		border: none;
		background: none;
		color: var(--text);
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	p {
		margin: 0;
	}
	/* On desktop the sheet becomes a dialog in the middle of the screen. */
	@media (min-width: 900px) {
		.fb-sheet {
			align-items: center;
			padding: 24px;
		}
		.card {
			max-height: calc(100dvh - 48px);
			border-radius: 18px;
			padding: 20px 24px 24px;
			border: 1px solid var(--line);
		}
	}
</style>
