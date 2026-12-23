<script lang="ts">
	// "Sair da sala?": the confirmation before leaving a room, from the lobby, the home page or
	// Salas. The server may refuse (a match being played): the reason shows here. The host of a
	// match being played ends it first, from here.
	import { fade, fly } from 'svelte/transition';
	import { api, ApiError, type RoomStatus } from '$lib/api';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';
	import { leaveRoom } from '$lib/rooms.svelte';
	import Icon from './Icon.svelte';

	let {
		code,
		game,
		status = 'lobby',
		isHost = false,
		alone = false,
		onleft,
		onclose
	}: {
		code: string;
		game: string;
		status?: RoomStatus;
		isHost?: boolean;
		/** Nobody else (but bots) is in the room: it closes. */
		alone?: boolean;
		/** After the server let them out. */
		onleft: () => void | Promise<void>;
		onclose: () => void;
	} = $props();

	let busy = $state(false);
	let error = $state('');

	// The host of a match being played ends it on the way out.
	const ending = $derived(status === 'playing' && isHost);

	const note = $derived(
		ending
			? 'Você é o host, então a partida acaba para todo mundo quando você sai.'
			: status === 'playing'
				? 'Com a partida rolando, só dá para sair depois que o host encerrar, ou se ninguém jogar por 1 hora (aí ela acaba para todos).'
				: alone
					? 'Você é a última pessoa na sala, então ela fecha.'
					: isHost
						? 'Você é o host: quem entrou depois de você assume.'
						: 'Dá para voltar com o código enquanto a sala estiver aberta.'
	);

	function close() {
		if (!busy) onclose();
	}

	async function leave() {
		busy = true;
		error = '';
		try {
			if (ending) {
				// Already over (409) is fine: leaving is all that's left.
				await api.post(`/rooms/${code}/stop`).catch((err) => {
					if (!(err instanceof ApiError && err.status === 409)) throw err;
				});
			}
			await leaveRoom(code);
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Não deu para sair da sala. Tente de novo.';
			busy = false;
			return;
		}
		await onleft();
	}
</script>

<div class="sheet" role="presentation" onclick={(e) => e.target === e.currentTarget && close()} transition:fade={{ duration: ms(150) }}>
	<div
		class="sheet-card"
		role="dialog"
		aria-modal="true"
		aria-labelledby="leave-title"
		aria-describedby="leave-text"
		use:dialog={close}
		in:fly={{ y: 40, duration: ms(220) }}
	>
		<h2 id="leave-title">Sair da sala {code}?</h2>
		<p id="leave-text" class="muted"><strong>{game}</strong>. {note}</p>
		{#if error}<p class="error" role="alert">{error}</p>{/if}
		<button class="btn btn-danger btn-block" onclick={leave} disabled={busy}>
			<Icon name="door" size={18} />{busy ? 'Saindo…' : ending ? 'Encerrar a partida e sair' : 'Sair da sala'}
		</button>
		<button class="btn btn-ghost btn-block" onclick={close} disabled={busy}>Cancelar</button>
	</div>
</div>

<style>
	.sheet {
		position: fixed;
		inset: 0;
		z-index: 85;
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
	.sheet-card:focus {
		outline: none;
	}
	h2 {
		margin: 0;
		font-size: 20px;
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	strong {
		color: var(--text);
	}
	/* On desktop the sheet becomes a dialog in the middle of the screen. */
	@media (min-width: 900px) {
		.sheet {
			align-items: center;
			padding: 24px;
		}
		.sheet-card {
			max-width: 460px;
			border-radius: 16px;
			padding-bottom: 24px;
		}
	}
</style>
