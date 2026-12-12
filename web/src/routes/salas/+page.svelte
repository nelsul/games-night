<script lang="ts">
	// The room you're in (one at a time; several only for people who joined them before the
	// rule), entering another by code, and the way to Amigo oculto.
	import { onMount } from 'svelte';
	import { api, type RoomSummary } from '$lib/api';
	import Icon from '$lib/components/Icon.svelte';
	import RoomCard from '$lib/components/RoomCard.svelte';

	let rooms = $state<RoomSummary[] | null>(null);
	onMount(async () => {
		rooms = await api.get<RoomSummary[]>('/rooms').catch(() => []);
	});
</script>

<svelte:head><title>Salas · Games Night</title></svelte:head>

<main class="page rooms">
	<h1>{rooms && rooms.length > 1 ? 'Suas salas' : 'Sua sala'}</h1>
	{#if rooms === null}
		<p class="muted">Carregando…</p>
	{:else if rooms.length === 0}
		<p class="muted">Você não está em nenhuma sala. Crie uma no início ou entre com o código de um amigo.</p>
	{:else}
		{#if rooms.length > 1}
			<p class="muted">Agora é uma sala por vez. Saia das que você não vai usar.</p>
		{/if}
		{#each rooms as room (room.code)}
			<RoomCard {room} onleft={(code) => (rooms = (rooms ?? []).filter((r) => r.code !== code))} />
		{/each}
	{/if}
	<a class="btn btn-block {rooms?.length ? 'btn-ghost' : 'btn-primary'}" href="/codigo"><Icon name="plus" size={18} />Entrar com código</a>

	<a class="santa" href="/amigo-oculto">
		<span class="santa-icon" aria-hidden="true"><Icon name="gift" size={22} /></span>
		<span class="text">
			<strong>Amigo oculto</strong>
			<span class="muted">Seus grupos, o sorteio e as fotos da troca</span>
		</span>
		<Icon name="next" size={18} />
	</a>
</main>

<style>
	.rooms {
		display: flex;
		flex-direction: column;
		gap: 18px;
	}
	h1 {
		margin: 8px 0 0;
		font-size: 28px;
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
	.santa {
		display: flex;
		align-items: center;
		gap: 14px;
		padding: 12px;
		border-radius: var(--radius);
		background: var(--surface);
		text-decoration: none;
		min-height: 64px;
	}
	.santa .text {
		flex: 1;
		min-width: 0;
	}
	.santa-icon {
		width: 74px;
		height: 40px;
		flex-shrink: 0;
		border-radius: 4px;
		background: #1b0b0e;
		color: var(--brand);
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.text {
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 14px;
	}
</style>
