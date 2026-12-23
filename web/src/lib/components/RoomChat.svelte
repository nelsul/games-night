<script lang="ts">
	// The room chat: a sheet over the lobby or the match on phones; on desktop a panel on the
	// right, beside them (the page makes room for it), that leaves them usable. It also carries
	// the room's feedback button, which every match reaches through its chat button.
	import { tick } from 'svelte';
	import { fade, fly } from 'svelte/transition';
	import { api, ApiError, type ChatMessage } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';
	import Avatar from './Avatar.svelte';
	import FeedbackButton from './FeedbackButton.svelte';
	import Icon from './Icon.svelte';

	let {
		code,
		me,
		messages,
		game,
		onclose
	}: { code: string; me: string; messages: ChatMessage[]; game?: { id: string; name: string }; onclose: () => void } = $props();

	// Desktop: the side panel. Same breakpoint as the rest of the hub.
	const wideQuery = matchMedia('(min-width: 900px)');
	let wide = $state(wideQuery.matches);
	$effect(() => {
		const on = () => (wide = wideQuery.matches);
		wideQuery.addEventListener('change', on);
		return () => wideQuery.removeEventListener('change', on);
	});
	// The page makes room for the panel (html.chat-panel, below and in the room page).
	$effect(() => {
		if (!wide) return;
		document.documentElement.classList.add('chat-panel');
		return () => document.documentElement.classList.remove('chat-panel');
	});
	// With a mouse and keyboard, typing can start right away; on a phone that would pop the
	// keyboard up over the messages.
	const typeAtOnce = matchMedia('(hover: hover) and (pointer: fine)').matches;

	// Phones: the sheet fits the part of the screen the keyboard leaves (the visual viewport).
	// Fixed elements follow the layout viewport, which the keyboard doesn't shrink, so without
	// this the header goes off the top and the composer ends up under the keyboard.
	let view = $state<{ top: number; height: number } | null>(null);
	// The keyboard is up: it covers the home indicator, so nothing has to stay clear of that. It
	// is told by how tall the view has been, since in the app window.innerHeight shrinks with it.
	let typing = $state(false);
	$effect(() => {
		const vv = window.visualViewport;
		if (!vv || wide) {
			view = null;
			typing = false;
			return;
		}
		let last = vv.height;
		let tallest = vv.height;
		let width = vv.width;
		const on = () => {
			view = { top: vv.offsetTop, height: vv.height };
			// On its side the phone is another height altogether.
			if (vv.width !== width) tallest = 0;
			width = vv.width;
			tallest = Math.max(tallest, vv.height);
			typing = tallest - vv.height > 120;
			// Smaller (the keyboard came up): the newest message stays in sight.
			if (vv.height < last) tick().then(() => list?.scrollTo({ top: list.scrollHeight }));
			last = vv.height;
		};
		on();
		vv.addEventListener('resize', on);
		vv.addEventListener('scroll', on);
		return () => {
			vv.removeEventListener('resize', on);
			vv.removeEventListener('scroll', on);
		};
	});

	// The keyboard's bar is see-through, and Safari shows the page there, past the end of the
	// sheet: while it's up the page behind is hidden (still laid out, so nothing scrolls).
	const hidePage = (on: boolean) => document.documentElement.classList.toggle('chat-typing', on);
	$effect(() => {
		hidePage(typing);
		return () => hidePage(false);
	});

	// The keyboard scrolls the page behind the sheet: it goes back to where it was.
	$effect(() => {
		if (wide) return;
		const at = window.scrollY;
		return () => {
			const back = () => window.scrollTo({ top: at });
			requestAnimationFrame(back);
			// Once more when the keyboard is gone, if it was up.
			if (window.scrollY !== at) setTimeout(back, 350);
		};
	});

	let text = $state('');
	let error = $state('');
	let sending = $state(false);
	let list = $state<HTMLOListElement>();
	let input = $state<HTMLTextAreaElement>();
	let showEmoji = $state(false);

	// Quick picks for the table: laughs, suspicion, accusations, dev life.
	const emojis = [
		'😂', '🤣', '😅', '😎', '🤔', '🤨', '🧐', '😏', '😈', '👀', '🙄', '😬',
		'😱', '😭', '🥲', '😡', '🤯', '🫡', '🙏', '👍', '👎', '👏', '🔥', '💀',
		'🤡', '🕵️', '🐍', '🐀', '💻', '🐛', '🚀', '✅', '❌', '🔒', '🔓', '☕',
		'🍕', '🍻', '🎉', '❤️', '💔', '🤝'
	];

	function addEmoji(e: string) {
		const el = input;
		const start = el?.selectionStart ?? text.length;
		const end = el?.selectionEnd ?? text.length;
		if (text.length + e.length > 300) return;
		text = text.slice(0, start) + e + text.slice(end);
		tick().then(() => {
			el?.setSelectionRange(start + e.length, start + e.length);
		});
	}

	const time = (iso: string) => new Date(iso).toLocaleTimeString('pt-BR', { hour: '2-digit', minute: '2-digit' });

	// Stick to the newest message whenever one arrives.
	$effect(() => {
		void messages.length;
		tick().then(() => list?.scrollTo({ top: list.scrollHeight }));
	});

	async function send(e?: SubmitEvent) {
		e?.preventDefault();
		const body = text.trim();
		if (!body || sending) return;
		error = '';
		sending = true;
		try {
			await api.post(`/rooms/${code}/messages`, { body });
			text = ''; // the message itself arrives over the room socket
			input?.focus();
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Não deu para enviar.';
		} finally {
			sending = false;
		}
	}

	function onKey(e: KeyboardEvent) {
		if (e.key === 'Enter' && !e.shiftKey && !e.isComposing) {
			e.preventDefault();
			send();
		}
	}
</script>

<div
	class="backdrop"
	class:panel={wide}
	role="presentation"
	style:top={view ? `${view.top}px` : null}
	style:height={view ? `${view.height}px` : null}
	onclick={(e) => e.target === e.currentTarget && onclose()}
	transition:fade={{ duration: wide ? 0 : ms(150) }}
	onoutrostart={() => hidePage(false)}
>
	<div
		class="sheet"
		class:typing
		role="dialog"
		aria-modal={wide ? undefined : 'true'}
		aria-labelledby="chat-title"
		use:dialog={{ close: onclose, modal: !wide }}
		in:fly={{ y: 40, duration: wide ? 0 : ms(220) }}
	>
		<header>
			<h2 id="chat-title">Chat da sala</h2>
			<FeedbackButton {game} label />
			<button class="close" onclick={onclose} aria-label="Fechar o chat"><Icon name="close" size={20} /></button>
		</header>
		<ol bind:this={list} aria-live="polite">
			{#each messages as m, i (m.id)}
				{@const mine = m.user.id === me}
				{@const grouped = i > 0 && messages[i - 1].user.id === m.user.id}
				<li class:mine class:grouped>
					{#if !mine && !grouped}<Avatar user={m.user} size={28} />{:else if !mine}<span class="spacer"></span>{/if}
					<div class="bubble">
						{#if !mine && !grouped}<span class="who">{m.user.name}</span>{/if}
						<span class="body">{m.body}</span>
						<span class="time">{time(m.created_at)}</span>
					</div>
				</li>
			{:else}
				<li class="empty">Ninguém falou nada ainda. Puxe o assunto!</li>
			{/each}
		</ol>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		{#if showEmoji}
			<div class="emojis" role="group" aria-label="Emojis">
				{#each emojis as e (e)}
					<button type="button" onclick={() => addEmoji(e)} aria-label="Inserir {e}">{e}</button>
				{/each}
			</div>
		{/if}
		<form onsubmit={send}>
			<button
				type="button"
				class="emoji-btn"
				class:on={showEmoji}
				onclick={() => (showEmoji = !showEmoji)}
				aria-label={showEmoji ? 'Fechar emojis' : 'Emojis'}
				aria-expanded={showEmoji}><Icon name="smile" size={22} /></button
			>
			<label for="chat-input" class="sr-only">Mensagem</label>
			<textarea
				id="chat-input"
				bind:this={input}
				bind:value={text}
				onkeydown={onKey}
				rows="1"
				maxlength="300"
				placeholder="Mensagem"
				autocomplete="off"
				enterkeyhint="send"
				data-autofocus={typeAtOnce || undefined}
			></textarea>
			<!-- Pressing it doesn't take focus from the message: on phones the keyboard stays up, and
			     the composer with it. -->
			<button
				type="submit"
				class="send"
				disabled={!text.trim() || sending}
				aria-label="Enviar"
				onmousedown={(e) => e.preventDefault()}><Icon name="send" size={20} /></button
			>
		</form>
	</div>
</div>

<style>
	.backdrop {
		position: fixed;
		inset: 0;
		z-index: 70;
		background: rgba(0, 0, 0, 0.6);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.sheet {
		width: 100%;
		max-width: 560px;
		height: min(82dvh, 720px);
		/* With the keyboard up it takes all the room there is, but never under the status bar: the
		   way to close it is up there. */
		max-height: calc(100% - var(--safe-top));
		background: #181818;
		border-radius: 16px 16px 0 0;
		display: flex;
		flex-direction: column;
		padding-bottom: var(--safe-bottom);
		color: #fff;
	}
	/* The page, but not the chat nor a game's full-screen announcement (it shows over the chat). */
	:global(html.chat-typing),
	:global(html.chat-typing body) {
		background: #181818;
	}
	:global(html.chat-typing body > div > :not(.backdrop)) {
		visibility: hidden;
	}
	:global(html.chat-typing .announce) {
		visibility: visible;
	}
	.sheet.typing {
		padding-bottom: 0;
	}
	.sheet:focus {
		outline: none;
	}
	header {
		display: flex;
		align-items: center;
		gap: 4px;
		padding: 10px 8px 6px 16px;
		border-bottom: 1px solid var(--line);
	}
	h2 {
		margin: 0 auto 0 0;
		font-size: 17px;
	}
	.close {
		width: 44px;
		height: 44px;
		border: none;
		background: none;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	ol {
		flex: 1;
		overflow-y: auto;
		list-style: none;
		margin: 0;
		padding: 12px 12px 8px;
		display: flex;
		flex-direction: column;
		gap: 6px;
		overscroll-behavior: contain;
	}
	li {
		display: flex;
		align-items: flex-end;
		gap: 8px;
		max-width: 85%;
	}
	li.grouped {
		margin-top: -3px;
	}
	li.mine {
		align-self: flex-end;
	}
	.spacer {
		width: 28px;
		flex-shrink: 0;
	}
	.bubble {
		background: #2a2a2a;
		border-radius: 16px 16px 16px 4px;
		padding: 7px 10px 5px;
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
	}
	.mine .bubble {
		background: var(--brand);
		border-radius: 16px 16px 4px 16px;
	}
	.who {
		font-size: 12px;
		font-weight: 700;
		color: var(--muted);
	}
	.body {
		font-size: 15px;
		line-height: 1.35;
		white-space: pre-wrap;
		overflow-wrap: anywhere;
	}
	.time {
		align-self: flex-end;
		font-size: 11px;
		color: rgba(255, 255, 255, 0.6);
	}
	.empty {
		margin: auto;
		color: var(--muted);
		font-size: 14px;
		max-width: none;
	}
	.error {
		padding: 0 16px;
	}
	.emojis {
		display: grid;
		grid-template-columns: repeat(auto-fill, minmax(44px, 1fr));
		gap: 2px;
		padding: 8px 10px 0;
		max-height: 150px;
		overflow-y: auto;
		border-top: 1px solid var(--line);
		animation: gn-pop 0.2s ease-out;
	}
	.emojis button {
		height: 44px;
		border: none;
		background: none;
		font-size: 24px;
		border-radius: 10px;
		cursor: pointer;
	}
	@media (hover: hover) and (pointer: fine) {
		.emojis button:hover {
			background: #2a2a2a;
		}
	}
	.emoji-btn {
		width: 44px;
		height: 44px;
		flex-shrink: 0;
		border: none;
		background: none;
		color: var(--muted);
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
		border-radius: 50%;
	}
	.emoji-btn.on {
		color: #fff;
		background: #2a2a2a;
	}
	li {
		animation: chat-in 0.2s ease-out;
	}
	@keyframes chat-in {
		from {
			opacity: 0;
			transform: translateY(6px);
		}
	}
	form {
		display: flex;
		gap: 8px;
		align-items: flex-end;
		padding: 8px 12px 10px;
		border-top: 1px solid var(--line);
	}
	textarea {
		flex: 1;
		resize: none;
		min-height: 44px;
		max-height: 120px;
		field-sizing: content;
		border-radius: 22px;
		border: 1px solid var(--line-strong);
		background: #2a2a2a;
		color: #fff;
		padding: 11px 16px;
		font: inherit;
		font-size: 16px;
		line-height: 1.3;
	}
	textarea:focus {
		outline: none;
		border-color: #fff;
	}
	.send {
		width: 44px;
		height: 44px;
		flex-shrink: 0;
		border-radius: 50%;
		border: none;
		background: var(--brand);
		color: #fff;
		display: flex;
		align-items: center;
		justify-content: center;
		cursor: pointer;
	}
	.send:disabled {
		opacity: 0.4;
	}
	/* On desktop the chat is a panel on the right, full height, beside the game or the lobby:
	   no dimming, and clicks go through to the page, which moves over to make room for it. */
	.backdrop.panel {
		justify-content: flex-end;
		align-items: stretch;
		background: none;
		pointer-events: none;
	}
	.panel .sheet {
		box-shadow: none;
		pointer-events: auto;
		max-width: 400px;
		height: 100dvh;
		max-height: 100%;
		border-radius: 0;
		border-left: 1px solid var(--line);
		padding-bottom: 0;
	}
	@media (min-width: 900px) {
		:global(html.chat-panel body) {
			padding-right: 400px;
		}
	}
</style>
