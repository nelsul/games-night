<script lang="ts">
	// A room the person is in, on the home page and Salas: back into it, or out of it (with a
	// confirmation). One room at a time, so normally there is just one.
	import type { RoomSummary } from '$lib/api';
	import { games } from '$lib/games';
	import { roomStatusLabel } from '$lib/rooms.svelte';
	import Icon from './Icon.svelte';
	import LeaveRoomSheet from './LeaveRoomSheet.svelte';

	let { room, onleft }: { room: RoomSummary; onleft: (code: string) => void } = $props();
	const game = $derived(games[room.game.id]);
	const fill = $derived(Math.min(100, Math.round((room.players / room.game.max_players) * 100)));
	// Bots fill seats but don't keep a room open: it closes when the last person leaves.
	const bots = $derived(room.players - room.people);
	let leaving = $state(false);
</script>

<article class="card" aria-labelledby="room-{room.code}">
	<div class="thumb" aria-hidden="true">
		{#if game}<span class="title"><game.Title size={30} /></span>{:else}<span class="fallback">{room.game.name}</span>{/if}
		<span class="code">{room.code}</span>
	</div>
	<span class="bar" aria-hidden="true"><span style="width: {fill}%"></span></span>
	<div class="body">
		<h3 id="room-{room.code}">{room.game.name} · Sala {room.code}</h3>
		<p class="muted">
			{roomStatusLabel(room.status)} · {room.people}
			{room.people === 1 ? 'pessoa' : 'pessoas'}{bots ? ` e ${bots} ${bots === 1 ? 'bot' : 'bots'}` : ''}{room.is_host ? ' · você é host' : ''}
		</p>
		<div class="actions">
			<a class="btn btn-primary" href="/sala/{room.code}"><Icon name="play" size={18} />Voltar</a>
			<button class="btn btn-danger-ghost" onclick={() => (leaving = true)}><Icon name="door" size={18} />Sair da sala</button>
		</div>
	</div>
</article>

{#if leaving}
	<LeaveRoomSheet
		code={room.code}
		game={room.game.name}
		status={room.status}
		isHost={room.is_host}
		alone={room.people === 1}
		onleft={() => {
			leaving = false;
			onleft(room.code);
		}}
		onclose={() => (leaving = false)}
	/>
{/if}

<style>
	.card {
		border-radius: 12px;
		overflow: hidden;
		background: var(--surface);
		border-left: 3px solid var(--brand);
		display: flex;
		flex-direction: column;
	}
	.thumb {
		height: 96px;
		background: #1b0b0e;
		position: relative;
		display: flex;
		align-items: center;
		justify-content: center;
	}
	.title {
		display: flex;
		justify-content: center;
		max-width: 100%;
		padding: 0 12px;
		text-align: center;
		overflow: hidden;
	}
	.fallback {
		font-family: var(--display);
		font-size: 30px;
		letter-spacing: 1px;
	}
	.code {
		position: absolute;
		left: 10px;
		bottom: 8px;
		font-size: 12px;
		font-weight: 700;
		background: rgba(0, 0, 0, 0.6);
		padding: 2px 6px;
		border-radius: 3px;
		letter-spacing: 1px;
	}
	.bar {
		height: 3px;
		background: #4d4d4d;
	}
	.bar span {
		display: block;
		height: 3px;
		background: var(--brand);
	}
	.body {
		padding: 12px;
		display: flex;
		flex-direction: column;
		gap: 4px;
	}
	h3 {
		margin: 0;
		font-size: 16px;
	}
	p {
		margin: 0;
		font-size: 13px;
	}
	.actions {
		display: flex;
		gap: 8px;
		margin-top: 8px;
	}
	.actions .btn {
		flex: 1;
		height: 44px;
		padding: 0 12px;
		font-size: 15px;
	}
</style>
