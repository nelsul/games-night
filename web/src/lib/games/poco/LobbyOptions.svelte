<script lang="ts">
	// The one setting of a run: how mean the well is.
	import { api, ApiError, type Room } from '$lib/api';
	import type { Options } from './types';

	let { room, isHost, onchange }: { room: Room; isHost: boolean; onchange: (r: Room) => void } = $props();

	const hard = $derived(!!((room.options ?? {}) as Partial<Options>).hard);
	let error = $state('');
	let busy = $state(false);

	async function save(value: boolean) {
		error = '';
		busy = true;
		try {
			onchange(await api.put<Room>(`/rooms/${room.code}/options`, { hard: value }));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}
</script>

<section class="opts" aria-labelledby="po-opts-title">
	<h2 id="po-opts-title">Dificuldade</h2>
	<p class="desc">
		{hard
			? 'Os inimigos têm mais vida e batem 1 a mais. Para quem já venceu o Dragão.'
			: 'O poço como ele é. Jogando com calma, dá para chegar ao fundo em metade das descidas.'}
	</p>
	<div class="row" role="radiogroup" aria-label="Dificuldade">
		<button type="button" role="radio" aria-checked={!hard} class:on={!hard} disabled={!isHost || busy} onclick={() => save(false)}>Normal</button>
		<button type="button" role="radio" aria-checked={hard} class:on={hard} disabled={!isHost || busy} onclick={() => save(true)}>Difícil</button>
	</div>
	{#if error}<p class="error" role="alert">{error}</p>{/if}
</section>

<style>
	.opts {
		background: var(--surface);
		border: 1px solid var(--line);
		border-radius: var(--radius);
		padding: 16px;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	h2 {
		margin: 0;
		font-size: 16px;
	}
	.desc {
		margin: 0;
		color: var(--muted);
		font-size: 14px;
		line-height: 1.4;
	}
	.row {
		display: flex;
		gap: 8px;
	}
	.row button {
		flex: 1;
		min-height: 44px;
		border-radius: var(--radius);
		border: 1px solid var(--line-strong);
		background: transparent;
		color: var(--text);
		font: inherit;
		font-weight: 600;
	}
	.row button.on {
		background: #f2c14e;
		border-color: #f2c14e;
		color: #10201f;
	}
	.row button:disabled:not(.on) {
		opacity: 0.6;
	}
	.error {
		color: var(--danger);
		margin: 0;
		font-size: 14px;
	}
</style>
