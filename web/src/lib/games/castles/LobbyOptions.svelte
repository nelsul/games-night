<script lang="ts">
	// The host sets the match's rules; everyone else sees them. Each change sends the
	// whole set, and the server keeps a normalized copy (api/games/castles/game.go).
	import { api, ApiError, type Room } from '$lib/api';
	import { coinChoices, defaultOptions, reactChoices, type Options } from './types';

	let { room, isHost, onchange }: { room: Room; isHost: boolean; onchange: (r: Room) => void } = $props();

	const opts = $derived({ ...defaultOptions, ...((room.options ?? {}) as Partial<Options>) } as Options);
	let error = $state('');
	let busy = $state(false);

	async function save(patch: Partial<Options>) {
		error = '';
		busy = true;
		try {
			onchange(await api.put<Room>(`/rooms/${room.code}/options`, { ...opts, ...patch }));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}

	const toggles: { key: 'siege_guess' | 'forced_siege' | 'tips'; name: string; text: string }[] = [
		{
			key: 'siege_guess',
			name: 'Cerco com palpite',
			text: 'Quem faz o Cerco nomeia um personagem. Só derruba o castelo se o alvo tiver esse personagem; se errar, perde as 7 moedas.'
		},
		{ key: 'forced_siege', name: 'Cerco obrigatório com 10 moedas', text: 'Quem junta 10 moedas ou mais só pode fazer o Cerco.' },
		{ key: 'tips', name: 'Dicas para iniciantes', text: 'Balões explicam cada momento da partida na primeira vez que ele acontece.' }
	];
	const reactLabel = (s: number) => (s === 0 ? 'Sem limite' : `${s} s`);
</script>

<section class="opts" aria-labelledby="ct-opts-title">
	<h2 id="ct-opts-title">Regras da partida</h2>

	{#each toggles as t (t.key)}
		<label class="toggle" class:on={opts[t.key]}>
			<input type="checkbox" checked={opts[t.key]} disabled={!isHost || busy} onchange={() => save({ [t.key]: !opts[t.key] })} />
			<span class="txt">
				<span class="name">{t.name}</span>
				<span class="desc">{t.text}</span>
			</span>
		</label>
	{/each}

	<div class="group">
		<span class="name" id="ct-coins">Moedas no começo</span>
		<div class="row" role="radiogroup" aria-labelledby="ct-coins">
			{#each coinChoices as n (n)}
				<button type="button" role="radio" aria-checked={opts.start_coins === n} class:on={opts.start_coins === n} disabled={!isHost || busy} onclick={() => save({ start_coins: n })}>{n}</button>
			{/each}
		</div>
	</div>

	<div class="group">
		<span class="name" id="ct-react">Tempo para duvidar e bloquear</span>
		<div class="row" role="radiogroup" aria-labelledby="ct-react">
			{#each reactChoices as s (s)}
				<button type="button" role="radio" aria-checked={opts.react_seconds === s} class:on={opts.react_seconds === s} disabled={!isHost || busy} onclick={() => save({ react_seconds: s })}>{reactLabel(s)}</button>
			{/each}
		</div>
		<span class="desc">A janela fecha antes se todo mundo passar.</span>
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
		gap: 14px;
	}
	h2 {
		margin: 0;
		font-size: 16px;
	}
	.toggle {
		display: flex;
		gap: 12px;
		align-items: flex-start;
		min-height: 44px;
		cursor: pointer;
	}
	.toggle input {
		width: 22px;
		height: 22px;
		margin: 2px 0 0;
		accent-color: #f0c96a;
		flex: none;
	}
	.txt {
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.name {
		font-weight: 600;
		font-size: 15px;
	}
	.desc {
		color: var(--muted);
		font-size: 13px;
	}
	.group {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.row {
		display: flex;
		gap: 8px;
	}
	button {
		flex: 1;
		min-height: 44px;
		border-radius: var(--radius);
		border: 1px solid var(--line-strong);
		background: transparent;
		color: var(--text);
		font: inherit;
		font-weight: 600;
		font-size: 14px;
		padding: 0 4px;
	}
	button.on {
		background: #f0c96a;
		border-color: #f0c96a;
		color: #2a1d10;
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
