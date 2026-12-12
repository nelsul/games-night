<script lang="ts">
	// Reminds someone signing up where they're headed: who invited them and to what, for an
	// invite link, or the room, for a room address. Nothing for any other page.
	import { api, type InvitePreview } from '$lib/api';
	import { santaTitle } from '$lib/secret-santa';
	import Avatar from './Avatar.svelte';
	import Icon from './Icon.svelte';

	// compact: one short line, for a page that needs the room (the welcome page).
	let { path, compact = false }: { path: string | null; compact?: boolean } = $props();

	const token = $derived(path?.match(/^\/convite\/([a-z0-9]+)/)?.[1] ?? null);
	const roomCode = $derived(path?.match(/^\/sala\/([A-Za-z0-9]{4})(?:[?#/]|$)/)?.[1]?.toUpperCase() ?? null);
	let preview = $state<InvitePreview | null>(null);

	$effect(() => {
		const t = token;
		preview = null;
		if (!t) return;
		let stale = false;
		api
			.get<InvitePreview>(`/links/${t}`)
			.then((p) => {
				if (!stale) preview = p;
			})
			.catch(() => {});
		return () => {
			stale = true;
		};
	});

	const first = $derived(preview?.inviter.name.split(' ')[0] ?? '');
	const what = $derived(
		preview?.room
			? `para jogar ${preview.room.game.name} na sala ${preview.room.code}`
			: preview?.santa
				? `para o ${santaTitle(preview.santa.name)}`
				: ''
	);
</script>

{#if preview && (!preview.closed || preview.waiting)}
	<p class="note" class:compact>
		<Avatar user={preview.inviter} size={compact ? 28 : 36} radius={compact ? 14 : 18} />
		<span><strong>{first}</strong> te chamou {what}.{compact ? '' : ' Depois de entrar, você vai direto pra lá.'}</span>
	</p>
{:else if roomCode}
	<p class="note" class:compact>
		<span class="icon"><Icon name="door" size={18} /></span>
		<span>Depois de entrar, você vai direto pra sala <strong>{roomCode}</strong>.</span>
	</p>
{/if}

<style>
	.note {
		margin: 0;
		display: flex;
		align-items: center;
		gap: 12px;
		padding: 12px 14px;
		background: var(--surface);
		border: 1px solid var(--line);
		border-left: 3px solid var(--brand);
		border-radius: var(--radius);
		line-height: 1.4;
		font-size: 15px;
		color: var(--text-2);
	}
	.compact {
		padding: 8px 12px;
		gap: 10px;
		font-size: 14px;
	}
	.compact .icon {
		width: 28px;
		height: 28px;
	}
	.note strong {
		color: #fff;
	}
	.icon {
		width: 36px;
		height: 36px;
		flex-shrink: 0;
		border-radius: 50%;
		background: var(--surface-2);
		display: flex;
		align-items: center;
		justify-content: center;
	}
</style>
