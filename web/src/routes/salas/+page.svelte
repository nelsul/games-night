<script lang="ts">
	// The room you're in (one at a time; several only for people who joined them before the
	// rule), entering another by code, and the ways to Amigo oculto and Retrospectivas.
	import { onMount } from 'svelte';
	import { api, type RoomSummary } from '$lib/api';
	import Icon from '$lib/components/Icon.svelte';
	import RoomCard from '$lib/components/RoomCard.svelte';
	import { openTab } from '$lib/tabs';

	let rooms = $state<RoomSummary[] | null>(null);
	onMount(async () => {
		rooms = await api.get<RoomSummary[]>('/rooms').catch(() => []);
	});
</script>

<svelte:head><title>Salas · Games Night</title></svelte:head>

<main class="page wide rooms">
	<h1>{rooms && rooms.length > 1 ? 'Suas salas' : 'Sua sala'}</h1>
	<!-- One column on a phone; on desktop the rooms on the left, the ways in on the right. -->
	<div class="held">
		{#if rooms === null}
			<p class="muted">Carregando…</p>
		{:else if rooms.length === 0}
			<p class="muted">Você não está em nenhuma sala. Escolha um jogo para criar uma, ou entre com o código de um amigo.</p>
			<a class="btn btn-primary btn-block" href="/" onclick={(e) => openTab(e, '/')}><Icon name="play" size={18} />Escolher um jogo</a>
		{:else}
			{#if rooms.length > 1}
				<p class="muted">Agora é uma sala por vez. Saia das que você não vai usar.</p>
			{/if}
			{#each rooms as room (room.code)}
				<RoomCard {room} onleft={(code) => (rooms = (rooms ?? []).filter((r) => r.code !== code))} />
			{/each}
		{/if}
	</div>
	<div class="ways">
		<a class="btn btn-block {rooms?.length ? 'btn-ghost' : 'btn-secondary'}" href="/codigo"><Icon name="plus" size={18} />Entrar com código</a>

		<a class="santa" href="/amigo-oculto">
			<span class="santa-icon" aria-hidden="true"><Icon name="gift" size={22} /></span>
			<span class="text">
				<strong>Amigo oculto</strong>
				<span class="muted">Seus grupos, o sorteio e as fotos da troca</span>
			</span>
			<Icon name="next" size={18} />
		</a>

		<a class="santa" href="/retrospectivas">
			<span class="santa-icon gold" aria-hidden="true"><Icon name="trophy" size={22} /></span>
			<span class="text">
				<strong>Retrospectivas</strong>
				<span class="muted">Prêmios entre amigos, votação e revelação</span>
			</span>
			<Icon name="next" size={18} />
		</a>
	</div>
</main>

<style>
	.rooms {
		display: flex;
		flex-direction: column;
		gap: 18px;
	}
	.held,
	.ways {
		display: contents;
	}
	@media (min-width: 900px) {
		.rooms {
			display: grid;
			grid-template-columns: minmax(0, 1fr) minmax(0, 360px);
			align-items: start;
			/* The page is at least as tall as the screen: rows stay at the top. */
			align-content: start;
			gap: 18px 48px;
		}
		.rooms h1 {
			grid-column: 1 / -1;
		}
		.held,
		.ways {
			display: flex;
			flex-direction: column;
			gap: 18px;
		}
		/* The button to pick a game, not a bar across the column. */
		.held > .btn {
			align-self: flex-start;
			width: auto;
			min-width: 240px;
		}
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
	.santa-icon.gold {
		background: #2a2110;
		color: var(--gold);
	}
	.text {
		display: flex;
		flex-direction: column;
		gap: 2px;
		font-size: 14px;
	}
</style>
