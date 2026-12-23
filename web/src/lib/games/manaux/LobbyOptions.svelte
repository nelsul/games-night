<script lang="ts">
	// The host picks how long the match is; everyone else sees the choice.
	import { api, ApiError, type Room } from '$lib/api';
	import { roundChoices, type Options } from './types';
	import { radios } from './hud/radios';

	let { room, isHost, onchange }: { room: Room; isHost: boolean; onchange: (r: Room) => void } = $props();

	const rounds = $derived(((room.options ?? {}) as Partial<Options>).rounds || 20);
	const minutes: Record<number, string> = { 12: '~45 min', 20: '~70 min', 30: '~100 min' };
	let error = $state('');
	let busy = $state(false);

	async function save(n: number) {
		error = '';
		busy = true;
		try {
			onchange(await api.put<Room>(`/rooms/${room.code}/options`, { rounds: n }));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}
</script>

<section class="opts" aria-labelledby="opts-title">
	<h2 id="opts-title">Duração da partida</h2>
	<p class="desc">Numa rodada cada pessoa joga uma vez. No fim da última, ganha quem tiver o maior patrimônio.</p>
	<div class="row" role="radiogroup" aria-label="Número de rodadas" use:radios>
		{#each roundChoices as n (n)}
			<button type="button" role="radio" aria-checked={rounds === n} class:on={rounds === n} disabled={!isHost || busy} onclick={() => save(n)}>
				<b>{n} rodadas</b><span>{minutes[n]}</span>
			</button>
		{/each}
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
	}
	.row {
		display: flex;
		gap: 8px;
	}
	button {
		flex: 1;
		min-height: 52px;
		padding: 8px 4px;
		border-radius: var(--radius);
		border: 1px solid var(--line-strong);
		background: transparent;
		color: var(--text);
		font: inherit;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 2px;
	}
	button span {
		font-size: 12px;
		opacity: 0.8;
	}
	button.on {
		background: #f2c230;
		border-color: #f2c230;
		color: #14201c;
	}
	button:disabled:not(.on) {
		opacity: 0.6;
	}
	.error {
		color: var(--danger);
		margin: 0;
		font-size: 14px;
	}
</style>
