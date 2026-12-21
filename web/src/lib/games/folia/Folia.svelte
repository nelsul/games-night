<script lang="ts">
	// A run of Folia. The streets themselves aren't drawn here: the Games Night app draws them
	// natively (mobile/ios/App/App/Games/folia), and this screen is what is around them. It
	// asks the app whether it has the stage, opens it with the run as the server keeps it,
	// and takes what the stage reports (a street taken, the end of the run) to the server.
	// In a browser, or in an app without the stage, it says where the game does run.
	import { onMount } from 'svelte';
	import { fade } from 'svelte/transition';
	import Title from './Title.svelte';
	import KeyArt from './KeyArt.svelte';
	import { feel, ms } from '$lib/feel.svelte';
	import { api, ApiError, type Room } from '$lib/api';
	import { appPlatform, checkUpdate, isApp, nativeGame, openUpdate, playNative, type Update } from '$lib/native';
	import Icon from '$lib/components/Icon.svelte';
	import { STAGE_VERSION, inStreet, points, streetNames, upgradeNames, type MatchView, type StageResult, type Totals, type UpgradeKind } from './types';

	let {
		room,
		match,
		onroom,
		onleave
	}: {
		room: Room;
		match: MatchView;
		onroom: (r: Room) => void;
		onleave: () => void;
	} = $props();

	// Where the stage is: 'ok' here; 'browser', 'android' and 'old' (an app from before the
	// game, or before this version of its stage) say why not.
	let where = $state<'checking' | 'ok' | 'browser' | 'android' | 'old'>('checking');
	let update = $state<Update | null>(null);
	let testflight = $state('');
	let playing = $state(false);
	let busy = $state(false);
	let error = $state('');
	let asking = $state(false);
	// The run's end, when the server couldn't be told: kept to try again.
	let unsent = $state<Totals | null>(null);

	const over = $derived(match.phase === 'over');
	const street = $derived(streetNames[Math.min(match.stage, streetNames.length) - 1]);
	const upgrades = $derived(
		(Object.entries(match.upgrades) as [UpgradeKind, number][]).filter(([kind, level]) => level > 0 && upgradeNames[kind])
	);
	const record = $derived(over && match.best !== null && match.score > match.best);

	onMount(async () => {
		if (!isApp()) {
			where = 'browser';
			try {
				const r = await fetch('/api/app/release', { cache: 'no-store' });
				const url = r.ok ? ((await r.json()) as { ios?: { url?: string } }).ios?.url : '';
				if (url && /^https:\/\//.test(url)) testflight = url;
			} catch {
				/* no link this time */
			}
			return;
		}
		if (appPlatform() === 'android') {
			where = 'android';
			return;
		}
		const version = await nativeGame('folia');
		if (version !== null && version >= STAGE_VERSION) {
			where = 'ok';
			return;
		}
		where = 'old';
		update = await checkUpdate();
	});

	// Reports go to the server one after the other, in the order the stage made them.
	let line: Promise<unknown> = Promise.resolve();
	function report(type: 'progress' | 'end', t: Totals): Promise<boolean> {
		const sent = line.then(async () => {
			try {
				onroom(await api.post<Room>(`/rooms/${room.code}/action`, { type, cleared: t.cleared, score: t.score, upgrades: t.upgrades }));
				return true;
			} catch (err) {
				// A street's report that got lost is covered by the next one, which carries the totals.
				if (type === 'end') {
					unsent = t;
					error = err instanceof ApiError ? err.message : 'Não deu para guardar o resultado. Confira a conexão.';
				}
				return false;
			}
		});
		line = sent;
		return sent;
	}

	async function play() {
		if (playing || busy) return;
		error = '';
		playing = true;
		const result = await playNative<StageResult>(
			'folia',
			{
				seed: match.seed,
				stage: match.stage,
				score: match.score,
				upgrades: match.upgrades,
				sound: feel.sound,
				haptics: feel.haptics,
				lean: feel.graphics === 'leve'
			},
			(e) => {
				if (e.type === 'cleared') report('progress', e as unknown as Totals);
			}
		);
		playing = false;
		if (!result) {
			error = 'Não deu para abrir a rua. Feche o app e abra de novo.';
			return;
		}
		busy = true;
		// Leaving in the middle of a street ends nothing: the totals are the last street's.
		await report(result.over ? 'end' : 'progress', result);
		busy = false;
	}

	async function retry() {
		if (!unsent || busy) return;
		const t = unsent;
		error = '';
		unsent = null;
		busy = true;
		await report('end', t);
		busy = false;
	}

	async function giveUp() {
		asking = false;
		busy = true;
		await report('end', { cleared: match.cleared, score: match.score, upgrades: match.upgrades });
		busy = false;
	}

	async function again() {
		error = '';
		busy = true;
		try {
			onroom(await api.post<Room>(`/rooms/${room.code}/stop`));
			onroom(await api.post<Room>(`/rooms/${room.code}/start`));
		} catch (err) {
			error = err instanceof ApiError ? err.message : 'Algo deu errado.';
		} finally {
			busy = false;
		}
	}
</script>

<div class="fo">
	<header>
		<Title size={46} />
	</header>
	<div class="poster"><KeyArt height={150} /></div>

	{#if over}
		<section class="card" in:fade={{ duration: ms(250) }}>
			<p class="eyebrow">{match.won ? 'Dez ruas de dez' : `Parou ${inStreet(match.stage)}`}</p>
			<h2>{match.won ? 'O carnaval é seu!' : match.cleared === 0 ? 'A folia parou na primeira rua' : `Você tomou ${match.cleared} ${match.cleared === 1 ? 'rua' : 'ruas'}`}</h2>
			<p class="score"><b>{points(match.score)}</b> pontos</p>
			{#if record}
				<p class="note gold">Seu novo recorde. O de antes era {points(match.best ?? 0)}.</p>
			{:else if match.best !== null}
				<p class="note">Seu recorde: {points(match.best)} pontos.</p>
			{/if}
			{@render dots()}
		</section>
		{#if where === 'ok'}
			<button class="main" disabled={busy} onclick={again}>Outra folia</button>
		{/if}
		<button class="ghost" onclick={onleave}><Icon name="door" size={18} />Sair da sala</button>
	{:else}
		<section class="card">
			<p class="eyebrow">Rua {match.stage} de {match.streets}</p>
			<h2>{street}</h2>
			{@render dots()}
			<p class="score small"><b>{points(match.score)}</b> pontos{#if match.best !== null}<span> · recorde {points(match.best)}</span>{/if}</p>
			{#if upgrades.length}
				<ul class="chips" aria-label="Reforços">
					{#each upgrades as [kind, level] (kind)}
						<li>{upgradeNames[kind]}{#if level > 1}<b> {level}</b>{/if}</li>
					{/each}
				</ul>
			{/if}
		</section>

		{#if where === 'ok'}
			<button class="main" disabled={playing || busy || !!unsent} onclick={play}>
				{playing ? 'Na rua…' : match.cleared === 0 && match.score === 0 ? 'Começar a folia' : `Continuar na rua ${match.stage}`}
			</button>
			<p class="note center">Arraste o dedo para os lados para mirar o canhão.</p>
		{:else if where === 'browser'}
			<section class="card warn" in:fade={{ duration: ms(200) }}>
				<h3>A Folia só roda no app</h3>
				<p>Ela é desenhada pelo próprio app do Games Night no iPhone, em 3D, com milhares de foliões na tela. Abra esta sala pelo app para jogar.</p>
				{#if testflight}
					<a class="main link" href={testflight} target="_blank" rel="noopener">Baixar o app pelo TestFlight</a>
				{/if}
			</section>
		{:else if where === 'android'}
			<section class="card warn" in:fade={{ duration: ms(200) }}>
				<h3>A Folia só roda no iPhone</h3>
				<p>Ela é desenhada pelo próprio app, e por enquanto só o app do iPhone sabe desenhar as ruas.</p>
			</section>
		{:else if where === 'old'}
			<section class="card warn" in:fade={{ duration: ms(200) }}>
				<h3>Atualize o app para jogar</h3>
				<p>A Folia chegou numa versão mais nova do app do Games Night do que a que está neste iPhone.</p>
				{#if update}
					<button class="main" onclick={() => update && openUpdate(update)}>Abrir o TestFlight</button>
				{/if}
			</section>
		{/if}

		{#if asking}
			<div class="ask" role="group" aria-label="Encerrar a folia">
				<p>Encerrar a folia aqui? Ela fica com {points(match.score)} pontos.</p>
				<div class="row">
					<button class="ghost" onclick={() => (asking = false)}>Voltar</button>
					<button class="danger" disabled={busy} onclick={giveUp}>Encerrar</button>
				</div>
			</div>
		{:else}
			<button class="quiet" disabled={playing || busy} onclick={() => (asking = true)}>Encerrar a folia</button>
		{/if}
	{/if}

	{#if error}
		<p class="error" role="alert">{error}</p>
		{#if unsent}<button class="ghost" disabled={busy} onclick={retry}>Tentar de novo</button>{/if}
	{/if}
</div>

{#snippet dots()}
	<ol class="dots" aria-label="{match.cleared} de {match.streets} ruas tomadas">
		{#each { length: match.streets } as _, i (i)}
			<li class:done={i < match.cleared} class:now={!over && i === match.cleared} class:big={(i + 1) % 5 === 0}></li>
		{/each}
	</ol>
{/snippet}

<style>
	.fo {
		--gold: #ffc81e;
		--grape: #9a48f0;
		display: flex;
		flex-direction: column;
		gap: 12px;
		padding: 12px 16px 24px;
		max-width: 520px;
		margin: 0 auto;
		width: 100%;
		box-sizing: border-box;
	}
	header {
		display: flex;
		justify-content: center;
		padding-top: 10px;
	}
	.poster {
		border-radius: var(--radius);
		overflow: hidden;
		border: 1px solid var(--line);
	}
	.card {
		background: var(--surface);
		border: 1px solid var(--line);
		border-radius: var(--radius);
		padding: 14px 16px;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.card.warn {
		border-color: var(--gold);
	}
	.eyebrow {
		margin: 0;
		font-size: 13px;
		font-weight: 700;
		letter-spacing: 0.06em;
		text-transform: uppercase;
		color: var(--gold);
	}
	h2 {
		margin: 0;
		font-size: 24px;
		line-height: 1.15;
	}
	h3 {
		margin: 0;
		font-size: 18px;
	}
	.card p {
		margin: 0;
		line-height: 1.4;
	}
	.score {
		font-size: 16px;
		color: var(--muted);
	}
	.score b {
		font-size: 34px;
		color: var(--text);
		font-variant-numeric: tabular-nums;
	}
	.score.small b {
		font-size: 22px;
	}
	.note {
		margin: 0;
		font-size: 14px;
		color: var(--muted);
	}
	.note.gold {
		color: var(--gold);
	}
	.note.center {
		text-align: center;
	}
	.dots {
		display: flex;
		gap: 6px;
		list-style: none;
		margin: 2px 0;
		padding: 0;
		align-items: center;
	}
	.dots li {
		flex: 1;
		height: 8px;
		border-radius: 4px;
		background: var(--line-strong);
	}
	.dots li.big {
		height: 12px;
	}
	.dots li.done {
		background: var(--gold);
	}
	.dots li.now {
		background: var(--grape);
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
		list-style: none;
		margin: 0;
		padding: 0;
	}
	.chips li {
		font-size: 13px;
		font-weight: 600;
		padding: 4px 10px;
		border-radius: 999px;
		border: 1px solid var(--line-strong);
	}
	.chips b {
		color: var(--gold);
	}
	button,
	.link {
		font: inherit;
		font-weight: 700;
		min-height: 48px;
		border-radius: var(--radius);
		display: flex;
		align-items: center;
		justify-content: center;
		gap: 8px;
		box-sizing: border-box;
		text-decoration: none;
	}
	.main {
		background: var(--gold);
		border: 1px solid var(--gold);
		color: #17122b;
		font-size: 18px;
		min-height: 56px;
		padding: 0 16px;
	}
	.ghost {
		background: transparent;
		border: 1px solid var(--line-strong);
		color: var(--text);
		padding: 0 16px;
	}
	.danger {
		background: transparent;
		border: 1px solid var(--danger);
		color: var(--danger);
		padding: 0 16px;
	}
	.quiet {
		background: none;
		border: 0;
		color: var(--muted);
		font-weight: 600;
		text-decoration: underline;
	}
	button:disabled {
		opacity: 0.6;
	}
	.ask {
		border: 1px solid var(--line-strong);
		border-radius: var(--radius);
		padding: 12px;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	.ask p {
		margin: 0;
	}
	.row {
		display: flex;
		gap: 8px;
	}
	.row button {
		flex: 1;
	}
	.error {
		color: var(--danger);
		margin: 0;
		font-size: 14px;
	}
	@media (max-height: 640px) {
		.poster {
			display: none;
		}
		.fo {
			gap: 10px;
			padding-top: 8px;
		}
	}
</style>
