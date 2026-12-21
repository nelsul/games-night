<script lang="ts">
	// The first-match walkthrough: four short steps that show the rules with the kites
	// themselves, once per phone and again from the ? button. Escape (and so Android's back)
	// skips it, like Pular.
	import { fade, fly } from 'svelte/transition';
	import { dialog } from '$lib/dialog';
	import { ms } from '$lib/feel.svelte';
	import Kite from './Kite.svelte';
	import { FLIGHT_LEN, WIND_POINTS, type Options, type Suit, type Tile } from './types';

	let { options, onclose }: { options: Options; onclose: () => void } = $props();

	const row = (names: [Suit | 'wind', number][]): Tile[] => names.map(([s, n], id) => ({ id, s, n }));
	const run = row([['coral', 4], ['coral', 5], ['coral', 6]]);
	const flock = row([['coral', 8], ['blue', 8], ['violet', 8]]);
	const lift = row([['gold', 9], ['gold', 10], ['gold', 11]]);
	const long = row([['blue', 1], ['blue', 2], ['blue', 3], ['wind', 0], ['blue', 5], ['blue', 6]]);

	const steps = $derived([
		{ id: 'sets', title: 'Solte todas as suas pipas', text: 'Ganha quem esvaziar a mão primeiro. As pipas sobem em linhas de 3 ou mais.' },
		{
			id: 'takeoff',
			title: options.takeoff ? 'Decole primeiro' : 'Solte ou puxe',
			text: options.takeoff
				? `Sua primeira jogada precisa somar ${options.takeoff} pontos ou mais, só com pipas da sua mão. Não deu? Puxe uma pipa e espere a próxima vez.`
				: 'Na sua vez, solte quantas pipas quiser. Não deu nenhuma? Puxe uma e espere a próxima vez.'
		},
		{ id: 'sky', title: 'O céu é de todo mundo', text: `${options.takeoff ? 'Depois de decolar, encaixe' : 'Encaixe'} pipas em qualquer linha e até desmonte as que já estão lá. No fim da jogada, todas precisam estar completas.` },
		options.flight
			? { id: 'flight', title: 'Rabiola longa voa', text: `Com ${FLIGHT_LEN} pipas ou mais, a rabiola vai embora do céu e ainda leva uma pipa sua de carona, qualquer uma.` }
			: { id: 'flight', title: 'Cata-vento', text: `Vale por qualquer pipa. Mas não fique com ele: no fim, são ${WIND_POINTS} pontos contra você.` }
	]);
	let i = $state(0);
	const step = $derived(steps[i]);
	const last = $derived(i === steps.length - 1);
</script>

<div class="veil pp-theme" role="dialog" aria-modal="true" aria-labelledby="pp-intro" use:dialog={onclose} transition:fade={{ duration: ms(150) }}>
	<div class="card pp-paper">
		{#key i}
			<div class="step" in:fly={{ x: 30, duration: ms(240) }}>
				<div class="scene" aria-hidden="true">
					{#if step.id === 'sets'}
						<span class="line">{#each run as t, k (t.id)}<span class="up" style="--i: {k}"><Kite tile={t} size={46} /></span>{/each}<em>rabiola: mesma cor, em sequência</em></span>
						<span class="line">{#each flock as t, k (t.id)}<span class="up" style="--i: {k + 4}"><Kite tile={t} size={46} /></span>{/each}<em>revoada: mesmo número, cores diferentes</em></span>
					{:else if step.id === 'takeoff'}
						<span class="line big">{#each lift as t, k (t.id)}<span class="up" style="--i: {k}"><Kite tile={t} size={62} /></span>{/each}<em class="sum">9 + 10 + 11 = <b>30 pontos</b></em></span>
					{:else if step.id === 'sky'}
						<span class="line">{#each [...run, { id: 9, s: 'coral', n: 7 } as Tile] as t, k (t.id)}<span class={k === 3 ? 'join' : ''}><Kite tile={t} size={46} /></span>{/each}</span>
						<span class="line">{#each [...flock, { id: 9, s: 'gold', n: 8 } as Tile] as t, k (t.id)}<span class={k === 3 ? 'join late' : ''}><Kite tile={t} size={46} /></span>{/each}</span>
					{:else}
						<span class="line"><span class="away">{#each long as t, k (t.id)}<span class="wave" style="--i: {k}"><Kite tile={t} face={t.s === 'wind' ? { s: 'blue', n: 4 } : undefined} size={42} /></span>{/each}</span></span>
					{/if}
				</div>
				<h2 id="pp-intro">{step.title}</h2>
				<p>{step.text}</p>
			</div>
		{/key}
		<div class="knots" aria-hidden="true">{#each steps as s, k (s.id)}<span class:on={k === i}></span>{/each}</div>
		<!-- One main button through every step, so the focus stays on it (Enter goes on)
		     instead of falling out of the dialog when the last step swaps it. -->
		<div class="row">
			{#if !last}<button class="ppx-btn" onclick={onclose}>Pular</button>{/if}
			<button class="ppx-btn ppx-gold" onclick={() => (last ? onclose() : i++)}>{last ? 'Entendi, vamos soltar pipa!' : 'Próximo'}</button>
		</div>
	</div>
</div>

<style>
	.veil {
		position: fixed;
		inset: 0;
		z-index: 70;
		display: grid;
		place-items: center;
		padding: 14px;
		background: rgb(20 10 36 / 0.66);
	}
	.veil:focus {
		outline: none;
	}
	.card {
		width: min(390px, 100%);
		max-height: calc(100dvh - 28px);
		box-sizing: border-box;
		padding: 14px 14px 16px;
		border-radius: 22px;
		display: flex;
		flex-direction: column;
		gap: 12px;
		box-shadow: 0 18px 44px rgb(20 10 36 / 0.6);
		overflow: hidden auto;
	}
	.step {
		min-height: 320px;
		text-align: center;
	}
	.scene {
		height: 186px;
		margin-bottom: 14px;
		border-radius: 14px;
		display: flex;
		flex-direction: column;
		justify-content: center;
		gap: 16px;
		background:
			radial-gradient(60% 46% at 18% 104%, #fff 40%, transparent 72%),
			radial-gradient(56% 40% at 66% 106%, #ffeccb 42%, transparent 74%),
			radial-gradient(40% 36% at 100% 98%, #fff3df 40%, transparent 74%),
			linear-gradient(#4f8cc4, #a9cbe0 62%, #ffe0a8);
		overflow: hidden;
	}
	.line {
		position: relative;
		display: flex;
		flex-wrap: wrap;
		justify-content: center;
		column-gap: 1px;
	}
	em {
		flex: 1 0 100%;
		margin-top: 3px;
		font: 700 13px / 1.2 Inter, sans-serif;
		color: #2b1a45;
	}
	.sum {
		margin-top: 8px;
		font: 400 21px / 1 var(--pp-display);
	}
	.sum b {
		font-weight: 900;
	}
	h2 {
		margin: 0 0 6px;
		font: 900 28px / 1 var(--pp-display);
	}
	p {
		margin: 0;
		font-size: 15.5px;
		line-height: 1.42;
	}
	.up {
		animation: up 0.55s cubic-bezier(0.2, 0.9, 0.3, 1.15) calc(var(--i) * 90ms + 120ms) both;
	}
	@keyframes up {
		from {
			transform: translateY(120px) rotate(-24deg);
			opacity: 0;
		}
	}
	.join {
		animation: join 2.8s cubic-bezier(0.3, 0.8, 0.3, 1.05) 0.4s infinite both;
	}
	.join.late {
		animation-delay: 1s;
	}
	@keyframes join {
		0% {
			transform: translate(70px, 110px) rotate(30deg);
			opacity: 0;
		}
		30%,
		88% {
			transform: none;
			opacity: 1;
		}
		100% {
			transform: none;
			opacity: 0;
		}
	}
	.away {
		display: flex;
		animation: away 3.4s cubic-bezier(0.6, 0, 0.7, 1) 0.3s infinite both;
	}
	.wave {
		animation: wave 0.5s ease-in-out calc(var(--i) * -90ms) infinite alternate;
	}
	@keyframes wave {
		to {
			transform: translateY(-7px);
		}
	}
	@keyframes away {
		0%,
		38% {
			transform: none;
			opacity: 1;
		}
		82% {
			transform: translate(190px, -150px) rotate(-18deg) scale(0.5);
			opacity: 1;
		}
		83%,
		86% {
			transform: none;
			opacity: 0;
		}
		100% {
			transform: none;
			opacity: 1;
		}
	}
	.knots {
		display: flex;
		justify-content: center;
		gap: 7px;
	}
	.knots span {
		width: 9px;
		height: 9px;
		rotate: 45deg;
		border-radius: 2px;
		background: var(--pp-line);
		transition:
			background-color 0.2s,
			scale 0.2s;
	}
	.knots span.on {
		background: var(--pp-coral-deep);
		scale: 1.35;
	}
	.row {
		display: flex;
		gap: 8px;
	}
	.row .ppx-btn {
		flex: 1;
	}
	.row .ppx-gold {
		flex: 2;
	}
	@media (max-height: 560px) {
		.scene {
			height: 150px;
		}
		.step {
			min-height: 276px;
		}
	}
	/* A phone lying down: the picture beside the words. */
	@media (max-height: 430px) and (min-width: 560px) {
		.card {
			width: min(680px, 100%);
		}
		.step {
			min-height: 0;
			display: grid;
			grid-template: 'scene title' 1fr 'scene words' 1.4fr / 1.1fr 1fr;
			column-gap: 18px;
			text-align: left;
		}
		.scene {
			grid-area: scene;
			height: 190px;
			margin: 0;
			text-align: center;
		}
		h2 {
			align-self: end;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.up,
		.join,
		.away,
		.wave {
			animation: none;
		}
	}
</style>
