<script lang="ts">
	// The rules at a glance, for whoever forgot one in the middle of a match, and the few
	// settings and host actions that don't deserve room on the match screen.
	import { fade, fly } from 'svelte/transition';
	import Icon from '$lib/components/Icon.svelte';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';
	import Kite from './Kite.svelte';
	import { FLIGHT_LEN, MAX_N, suitInfo, suits, WIND_POINTS, type Options, type Tile } from './types';

	let {
		options,
		tipsOn,
		canStop,
		onclose,
		onintro,
		ontips,
		onstop
	}: { options: Options; tipsOn: boolean; canStop: boolean; onclose: () => void; onintro: () => void; ontips: () => void; onstop: () => void } = $props();

	const run: Tile[] = [3, 4, 5].map((n) => ({ id: n, s: 'gold', n }));
	const flock: Tile[] = suits.slice(0, 3).map((s, id) => ({ id, s, n: 9 }));
</script>

<div class="veil pp-theme" transition:fade={{ duration: ms(150) }}>
	<button class="out" onclick={onclose} tabindex="-1" aria-label="Fechar"></button>
	<div class="sheet pp-paper" role="dialog" aria-modal="true" aria-labelledby="pp-ref" use:dialog={onclose} transition:fly={{ y: 60, duration: ms(240) }}>
		<header>
			<h2 id="pp-ref">Regras</h2>
			<button class="close" onclick={onclose} aria-label="Fechar"><Icon name="close" size={22} /></button>
		</header>
		<div class="body">
			<section class="sets">
				<div>
					<span class="row" aria-hidden="true">{#each run as t (t.id)}<Kite tile={t} size={40} />{/each}</span>
					<h3>Rabiola</h3>
					<p>3 ou mais da mesma cor, em sequência.</p>
				</div>
				<div>
					<span class="row" aria-hidden="true">{#each flock as t (t.id)}<Kite tile={t} size={40} />{/each}</span>
					<h3>Revoada</h3>
					<p>3 ou 4 do mesmo número, cada uma de uma cor.</p>
				</div>
			</section>

			<h3>Na sua vez</h3>
			<ul>
				<li><b>Solte</b> quantas pipas quiser, em linhas novas ou nas que já estão no céu.</li>
				<li>Ou <b>puxe</b> uma do cesto{options.varal ? ', ou uma das três do varal,' : ''} e a vez passa.</li>
				{#if options.takeoff}<li><b>Decolagem:</b> sua primeira jogada soma {options.takeoff} pontos ou mais, só com pipas da sua mão. Depois dela, você pode remontar o céu.</li>{/if}
				{#if options.flight}<li><b>Voo:</b> rabiola com {FLIGHT_LEN} pipas ou mais vai embora e leva uma pipa sua de carona, se você quiser.</li>{/if}
				<li><b>Cata-vento</b> vale por qualquer pipa.</li>
				{#if options.turn_seconds}<li>São {options.turn_seconds} segundos por vez. Se o tempo acabar com a jogada pronta, ela sobe sozinha; se não, você puxa uma pipa.</li>{/if}
			</ul>

			<h3>Fim da partida</h3>
			<p>Quem esvaziar a mão ganha. Se o cesto acabar e ninguém tiver jogada, ganha a mão com menos pontos. Cada pipa vale o número dela; o cata-vento, {WIND_POINTS}.</p>

			<h3>As pipas, de 1 a {MAX_N}</h3>
			<ul class="suits">
				{#each suits as s (s)}
					<li><Kite tile={{ id: 0, s, n: 0 }} blank size={38} /><span><b>{suitInfo[s].kite}</b>{suitInfo[s].color}</span></li>
				{/each}
			</ul>

			<div class="tools">
				<button class="ppx-btn" onclick={onintro}>Ver o tutorial</button>
				{#if options.tips}<button class="ppx-btn" onclick={ontips}>{tipsOn ? 'Desligar dicas' : 'Ligar dicas'}</button>{/if}
				{#if canStop}<button class="ppx-btn ppx-coral" onclick={onstop}>Encerrar partida</button>{/if}
			</div>
		</div>
	</div>
</div>

<style>
	.veil {
		position: fixed;
		inset: 0;
		z-index: 70;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		background: rgb(20 10 36 / 0.6);
	}
	.out {
		position: absolute;
		inset: 0;
		border: 0;
		background: none;
	}
	.sheet {
		position: relative;
		width: min(560px, 100%);
		max-height: 90dvh;
		box-sizing: border-box;
		display: flex;
		flex-direction: column;
		border-radius: 22px 22px 0 0;
		box-shadow: 0 -10px 40px rgb(20 10 36 / 0.5);
	}
	.sheet:focus {
		outline: none;
	}
	header {
		flex: none;
		display: flex;
		align-items: center;
		justify-content: space-between;
		padding: 10px 8px 4px 18px;
	}
	h2 {
		margin: 0;
		font: 900 30px / 1 var(--pp-display);
	}
	.close {
		display: grid;
		place-items: center;
		width: 48px;
		height: 48px;
		border: 0;
		background: none;
		color: inherit;
		cursor: pointer;
	}
	.body {
		overflow-y: auto;
		overscroll-behavior: contain;
		padding: 4px 18px calc(18px + var(--safe-bottom));
	}
	h3 {
		margin: 18px 0 4px;
		font: 900 22px / 1.1 var(--pp-display);
	}
	p,
	li {
		margin: 0;
		font-size: 15px;
		line-height: 1.42;
	}
	ul {
		margin: 0;
		padding-left: 18px;
		display: grid;
		gap: 5px;
	}
	.sets {
		display: grid;
		grid-template-columns: 1fr 1fr;
		gap: 10px;
	}
	.sets > div {
		padding: 10px 12px 12px;
		border-radius: 14px;
		background: var(--pp-paper-lo);
	}
	.sets h3 {
		margin-top: 6px;
	}
	.row {
		display: flex;
	}
	.suits {
		padding: 0;
		list-style: none;
		grid-template-columns: 1fr 1fr;
		gap: 8px 12px;
		margin-top: 6px;
	}
	.suits li {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.suits span:last-child {
		display: flex;
		flex-direction: column;
		font-size: 13.5px;
		line-height: 1.25;
		color: var(--pp-ink-soft);
	}
	.suits b {
		font-size: 15px;
		color: var(--pp-ink);
	}
	.tools {
		display: flex;
		flex-wrap: wrap;
		gap: 8px;
		margin-top: 20px;
	}
	.tools .ppx-btn {
		flex: 1 1 140px;
	}
	@media (min-width: 900px) {
		.veil {
			align-items: center;
		}
		.sheet {
			width: 640px;
			border-radius: 22px;
		}
		.suits {
			grid-template-columns: repeat(4, 1fr);
		}
	}
</style>
