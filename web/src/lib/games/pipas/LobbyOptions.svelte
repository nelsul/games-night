<script lang="ts">
	// The host sets the match's rules; everyone else sees them. Each change sends the whole
	// set, and the server keeps a normalized copy (api/games/pipas/engine.go).
	import { api, ApiError, type Room } from '$lib/api';
	import { clockChoices, defaultOptions, FLIGHT_LEN, startChoices, takeoffChoices, type Options } from './types';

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

	type Pick = { key: 'takeoff' | 'start_tiles' | 'turn_seconds'; name: string; text: string; choices: number[]; label: (n: number) => string };
	const picks: Pick[] = [
		{
			key: 'takeoff',
			name: 'Decolagem',
			text: 'Quantos pontos a primeira jogada de cada pessoa precisa somar.',
			choices: takeoffChoices,
			label: (n) => (n ? `${n} pontos` : 'Livre')
		},
		{ key: 'start_tiles', name: 'Pipas na mão', text: 'Com menos pipas, a partida é mais curta.', choices: startChoices, label: (n) => `${n} pipas` },
		{ key: 'turn_seconds', name: 'Tempo por vez', text: 'Na primeira rodada, o tempo é o dobro.', choices: clockChoices, label: (n) => (n ? `${n} s` : 'Sem limite') }
	];
	const toggles: { key: 'varal' | 'flight' | 'tips'; name: string; text: string }[] = [
		{ key: 'varal', name: 'Varal', text: 'Três pipas abertas para escolher, além do cesto.' },
		{ key: 'flight', name: 'Voo da rabiola', text: `Rabiola com ${FLIGHT_LEN} pipas ou mais vai embora do céu e leva uma pipa da mão de quem completou.` },
		{ key: 'tips', name: 'Dicas para iniciantes', text: 'Um tutorial no começo e balões que explicam cada momento na primeira vez.' }
	];
</script>

<section class="opts" aria-labelledby="pp-opts-title">
	<h2 id="pp-opts-title">Regras da partida</h2>

	{#each picks as p (p.key)}
		<div class="group">
			<span class="name" id="pp-{p.key}">{p.name}</span>
			<div class="row" role="radiogroup" aria-labelledby="pp-{p.key}">
				{#each p.choices as n (n)}
					<button type="button" role="radio" aria-checked={opts[p.key] === n} class:on={opts[p.key] === n} disabled={!isHost || busy} onclick={() => save({ [p.key]: n })}>{p.label(n)}</button>
				{/each}
			</div>
			<span class="desc">{p.text}</span>
		</div>
	{/each}

	{#each toggles as t (t.key)}
		<label class="toggle">
			<input type="checkbox" checked={opts[t.key]} disabled={!isHost || busy} onchange={() => save({ [t.key]: !opts[t.key] })} />
			<span class="txt">
				<span class="name">{t.name}</span>
				<span class="desc">{t.text}</span>
			</span>
		</label>
	{/each}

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
		gap: 16px;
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
		accent-color: #ffc94a;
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
		background: #ffc94a;
		border-color: #a8650a;
		color: #2b1a45;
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
