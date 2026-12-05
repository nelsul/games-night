<script lang="ts">
	// With exactly four people the host can choose between the free-for-all arena and pairs.
	import { api, ApiError, type Room } from '$lib/api';

	let { room, isHost, onchange }: { room: Room; isHost: boolean; onchange: (r: Room) => void } = $props();

	const teams = $derived(!!((room.options ?? {}) as { teams?: boolean }).teams);
	const four = $derived(room.players.length === 4);
	let error = $state('');
	let busy = $state(false);

	async function save(patch: { teams?: boolean }) {
		error = '';
		busy = true;
		try {
			onchange(await api.put<Room>(`/rooms/${room.code}/options`, { teams, ...patch }));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}
</script>

<section class="opts" aria-labelledby="opts-title">
	<h2 id="opts-title">Modo de jogo</h2>
	<p class="hint">20 de vida, 2 cartas por turno, criaturas que atacam na hora e um deck de 15 cartas pronto. Partidas de uns 5 minutos.</p>
	<div class="row" role="radiogroup" aria-labelledby="opts-title">
		<button type="button" role="radio" aria-checked={!teams} class:on={!teams} disabled={!isHost || busy} onclick={() => save({ teams: false })}>Todos contra todos</button>
		<button type="button" role="radio" aria-checked={teams} class:on={teams} disabled={!isHost || busy} onclick={() => save({ teams: true })}>2 contra 2</button>
	</div>
	<p class="hint">
		{#if teams}
			Duplas sorteadas quando o jogo começa. Cada pessoa tem a sua mesa e as suas cartas, e a dupla vence quando as duas adversárias caem. Precisa de 4 pessoas{four ? '.' : ' (agora são ' + room.players.length + ').'}
		{:else}
			2 pessoas jogam um duelo; 3 ou 4 jogam todos contra todos.
		{/if}
	</p>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</section>

<style>
	.opts {
		display: grid;
		gap: 8px;
	}
	h2 {
		margin: 0;
		font-size: 16px;
	}
	.row {
		display: flex;
		gap: 8px;
		flex-wrap: wrap;
	}
	button {
		min-height: 44px;
		padding: 0 14px;
		border-radius: 999px;
		border: 2px solid var(--line, #ffffff33);
		background: transparent;
		color: inherit;
		font-weight: 700;
		cursor: pointer;
	}
	button.on {
		border-color: var(--accent, #3fe6ff);
		background: color-mix(in srgb, var(--accent, #3fe6ff) 18%, transparent);
	}
	.hint {
		margin: 0;
		font-size: 13px;
		opacity: 0.8;
	}
	.error {
		margin: 0;
		color: #ff7a8a;
	}
</style>
