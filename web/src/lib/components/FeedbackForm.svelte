<script lang="ts">
	// The feedback form: kind, text and who sends it (with your name or anonymously).
	// Used by the /feedback page and by the button inside rooms (FeedbackButton), which
	// also says which game the person was playing.
	import { api, ApiError, type FeedbackKind } from '$lib/api';
	import { session } from '$lib/session.svelte';
	import { haptic, sound } from '$lib/feel.svelte';
	import Avatar from '$lib/components/Avatar.svelte';
	import Icon from '$lib/components/Icon.svelte';

	let {
		kind = $bindable('feedback'),
		game,
		onsent
	}: {
		kind?: FeedbackKind;
		/** The game the person is in, sent along with the feedback. */
		game?: { id: string; name: string };
		onsent: (anonymous: boolean) => void;
	} = $props();

	const kinds: { id: FeedbackKind; name: string; icon: 'chat' | 'bug' | 'bulb'; hint: string; placeholder: string }[] = $derived([
		{
			id: 'feedback',
			name: 'Feedback',
			icon: 'chat',
			hint: game ? `O que achou do ${game.name}?` : 'O que achou do app?',
			placeholder: 'Conta o que você curtiu, o que te irritou ou o que faria diferente.'
		},
		{
			id: 'bug',
			name: 'Bug',
			icon: 'bug',
			hint: 'Algo quebrou?',
			placeholder: game
				? 'O que aconteceu e o que você esperava. Celular e navegador ajudam.'
				: 'O que aconteceu, onde (qual tela ou jogo) e o que você esperava. Celular e navegador ajudam.'
		},
		{
			id: 'idea',
			name: 'Ideia de jogo',
			icon: 'bulb',
			hint: 'Que jogo a gente faz?',
			placeholder: 'Como seria o jogo? Quantas pessoas, qual o objetivo, qual a graça?'
		}
	]);

	let body = $state('');
	let anonymous = $state(false);
	let busy = $state(false);
	let error = $state('');

	const current = $derived(kinds.find((k) => k.id === kind)!);
	const length = $derived(body.trim().length);

	async function send(e: SubmitEvent) {
		e.preventDefault();
		error = '';
		busy = true;
		try {
			// An idea for a new game isn't about the game being played.
			await api.post('/feedback', { kind, body, anonymous, game: game && kind !== 'idea' ? game.id : undefined });
			sound('deploy');
			haptic('success');
			onsent(anonymous);
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}
</script>

<form onsubmit={send}>
	<div class="kinds" role="radiogroup" aria-label="Tipo">
		{#each kinds as k (k.id)}
			<button type="button" role="radio" aria-checked={kind === k.id} class="kind {k.id}" onclick={() => (kind = k.id)}>
				<Icon name={k.icon} size={26} />
				<span>{k.name}</span>
			</button>
		{/each}
	</div>

	{#if game && kind !== 'idea'}
		<p class="context muted">Vai junto que você estava no <strong>{game.name}</strong>.</p>
	{/if}

	<div class="field">
		<label for="body">{current.hint}</label>
		<textarea id="body" class="input" rows="7" maxlength="2000" placeholder={current.placeholder} bind:value={body} required></textarea>
		<span class="count muted" class:near={length > 1800}>{length}/2000</span>
	</div>

	<div class="who" role="radiogroup" aria-label="Enviar como">
		<button type="button" role="radio" aria-checked={!anonymous} class="as" onclick={() => (anonymous = false)}>
			{#if session.me}<Avatar user={session.me} size={36} radius={18} />{/if}
			<span class="as-text">
				<strong>{session.me?.name}</strong>
				<span class="muted">@{session.me?.handle}</span>
			</span>
			<span class="tick" aria-hidden="true">{#if !anonymous}<Icon name="check" size={18} />{/if}</span>
		</button>
		<button type="button" role="radio" aria-checked={anonymous} class="as" onclick={() => (anonymous = true)}>
			<span class="mask"><Icon name="mask" size={22} /></span>
			<span class="as-text">
				<strong>Anônimo</strong>
				<span class="muted">Não guardamos quem enviou.</span>
			</span>
			<span class="tick" aria-hidden="true">{#if anonymous}<Icon name="check" size={18} />{/if}</span>
		</button>
	</div>

	{#if error}<p class="error" role="alert">{error}</p>{/if}
	<button class="btn btn-primary btn-block" disabled={busy || length < 3}>
		<Icon name="send" size={18} />{busy ? 'Enviando…' : anonymous ? 'Enviar anônimo' : 'Enviar'}
	</button>
</form>

<style>
	form {
		display: flex;
		flex-direction: column;
		gap: 16px;
		margin-top: 6px;
	}
	.kinds {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 8px;
	}
	.kind {
		--tone: #4493f8;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 6px;
		min-height: 84px;
		padding: 10px 4px;
		border-radius: var(--radius);
		border: 2px solid transparent;
		background: var(--surface);
		color: var(--muted);
		font: inherit;
		font-size: 13px;
		font-weight: 600;
		cursor: pointer;
		transition:
			border-color 0.15s,
			color 0.15s,
			transform 0.15s;
	}
	.kind.bug {
		--tone: #ff7b72;
	}
	.kind.idea {
		--tone: #e3b341;
	}
	.kind[aria-checked='true'] {
		border-color: var(--tone);
		color: #fff;
		background: color-mix(in srgb, var(--tone) 14%, var(--surface));
	}
	.kind[aria-checked='true'] :global(svg) {
		color: var(--tone);
		animation: hop 0.35s cubic-bezier(0.34, 1.56, 0.64, 1);
	}
	textarea {
		height: auto;
		min-height: 150px;
		padding: 12px 14px;
		resize: vertical;
		font: inherit;
		line-height: 1.45;
	}
	.count {
		align-self: flex-end;
		font-size: 12px;
	}
	.count.near {
		color: #e3b341;
	}
	.who {
		display: flex;
		flex-direction: column;
		background: var(--surface);
		border-radius: var(--radius);
		overflow: hidden;
	}
	.as {
		display: flex;
		align-items: center;
		gap: 12px;
		min-height: 60px;
		padding: 8px 12px;
		background: none;
		border: none;
		color: #fff;
		font: inherit;
		text-align: left;
		cursor: pointer;
	}
	.as + .as {
		border-top: 1px solid var(--line);
	}
	.as-text {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 1px;
		font-size: 13px;
	}
	.as-text strong {
		font-size: 15px;
	}
	.mask {
		width: 36px;
		height: 36px;
		border-radius: 50%;
		background: var(--surface-2);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.tick {
		width: 24px;
		height: 24px;
		border-radius: 50%;
		border: 2px solid var(--line-strong);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.as[aria-checked='true'] .tick {
		background: var(--brand);
		border-color: var(--brand);
	}
	.context {
		margin: 0;
		font-size: 13px;
	}
	.error {
		margin: 0;
	}
	@keyframes hop {
		50% {
			transform: translateY(-4px) scale(1.12);
		}
	}
</style>
