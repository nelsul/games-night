<script lang="ts">
	// The one setting of a journey: how fast the ice comes.
	import { api, ApiError, type Room } from '$lib/api';
	import { untrack } from 'svelte';
	import { levelName, levels } from './dados';

	let { room, isHost, onchange }: { room: Room; isHost: boolean; onchange: (r: Room) => void } = $props();
	const difficulty = $derived(((room.options ?? {}) as { difficulty?: string }).difficulty ?? 'jornada');
	const level = $derived(levels[difficulty] ?? levels.jornada);
	const about: Record<string, string> = {
		passeio: 'O gelo desce devagar. Para a primeira viagem.',
		jornada: 'O gelo tem pressa. Quem descansa quando precisa costuma chegar.',
		invernada: 'O gelo corre e os inimigos são mais duros. Para quem já chegou ao alto.'
	};
	let error = $state('');
	let busy = $state(false);
	// Whoever has never played on this device starts with the gentlest one, unless they say otherwise.
	$effect(() => {
		if (!isHost || (room.options as { difficulty?: string } | undefined)?.difficulty) return;
		let played = true;
		try {
			played = !!(localStorage.getItem('gn-neve-dicas') ?? localStorage.getItem('gn-neve-dicas-2'));
		} catch {
			// Private windows may refuse: nothing is known, and nothing is changed.
		}
		if (!played) untrack(() => save('passeio'));
	});

	async function save(value: string) {
		error = '';
		busy = true;
		try {
			onchange(await api.put<Room>(`/rooms/${room.code}/options`, { difficulty: value }));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}
</script>

<section class="opts" aria-labelledby="nv-opts-title">
	<h2 id="nv-opts-title">Dificuldade</h2>
	<div class="row" role="radiogroup" aria-label="Dificuldade">
		{#each ['passeio', 'jornada', 'invernada'] as d (d)}
			<button type="button" role="radio" aria-checked={difficulty === d} class:on={difficulty === d} disabled={!isHost || busy} onclick={() => save(d)}>{levelName[d]}{#if d === 'passeio'}<small>primeira vez</small>{/if}</button>
		{/each}
	</div>
	<p class="desc">{about[difficulty]} O gelo leva uns {level.days} dias para chegar a Trigal, e a comitiva sai com {level.candles} Velas.</p>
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
	small {
		display: block;
		font-size: 12px;
		font-weight: 500;
	}
	.row button.on {
		background: #f0d9a8;
		border-color: #f0d9a8;
		color: #3b3a45;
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
