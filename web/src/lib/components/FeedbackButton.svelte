<script lang="ts">
	// A button in a room (the lobby's header, and the chat's, which every match opens) that
	// opens the feedback form over the game, so nobody has to leave the match to report a bug.
	// The game being played goes along with it. It used to float on the screen's right edge,
	// where it covered the games' own buttons and cards.
	import { fade, fly } from 'svelte/transition';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';
	import FeedbackForm from './FeedbackForm.svelte';
	import Icon from './Icon.svelte';
	import type { FeedbackKind } from '$lib/api';

	let { game, label = false }: { game?: { id: string; name: string }; /** Says "Feedback" beside the icon. */ label?: boolean } =
		$props();

	let open = $state(false);
	let sent = $state<null | { anonymous: boolean }>(null);
	let kind = $state<FeedbackKind>('bug');

	function show() {
		sent = null;
		kind = 'bug';
		open = true;
	}
</script>

<button class="trigger" class:label onclick={show} aria-label="Mandar feedback ou reportar um bug" title="Feedback ou bug">
	<Icon name="bug" size={label ? 18 : 22} />{#if label}<span aria-hidden="true">Feedback</span>{/if}
</button>

{#if open}
	<div class="fb-sheet" role="presentation" transition:fade={{ duration: ms(150) }}>
		<button class="backdrop" onclick={() => (open = false)} aria-label="Fechar" tabindex="-1"></button>
		<div
			class="card"
			role="dialog"
			aria-modal="true"
			aria-labelledby="fb-title"
			use:dialog={() => (open = false)}
			in:fly={{ y: 60, duration: ms(260) }}
		>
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
	.trigger {
		min-width: 44px;
		height: 44px;
		padding: 0;
		border: none;
		border-radius: 22px;
		background: none;
		color: var(--muted);
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 6px;
		cursor: pointer;
		font-size: 14px;
		font-weight: 600;
	}
	.trigger.label {
		padding: 0 12px;
	}
	.trigger:active {
		background: var(--surface-2);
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
	.card:focus {
		outline: none;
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
		width: 44px;
		height: 44px;
		margin-right: -10px;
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
	@media (hover: hover) and (pointer: fine) {
		.trigger:hover {
			background: var(--surface-2);
			color: var(--text);
		}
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
