<script lang="ts" module>
	import { reducedMotion } from '$lib/feel.svelte';

	// The last stake, so the next bet starts from it.
	let lastStake = 50_000;

	// The reels turn at least SPIN, stop GAP apart and rest a moment before the result shows.
	const SPIN = 750;
	const GAP = 450;
	const REST = 300;
	/** From the bet's result arriving to it showing here, at most: the rest of the screen
	 * waits that long to tell it. */
	export const REELS_MS = reducedMotion ? REST : SPIN + 2 * GAP + REST;
</script>

<script lang="ts">
	// The Tigrinho: before rolling, bet some money on three dice. The reels spin while
	// the server rolls, stop one by one on the real result, and the tiger cub reacts:
	// coins rain on a win, it sulks on a loss. Once per turn.
	import { onDestroy } from 'svelte';
	import { fly, scale } from 'svelte/transition';
	import { backOut } from 'svelte/easing';
	import { haptic, ms, sound } from '$lib/feel.svelte';
	import { coin, tiger, type Mood } from '../art/extras';
	import { money, type GameEvent, type MatchView } from '../types';
	import Foot from './Foot.svelte';
	import Sheet from './Sheet.svelte';
	import { radios } from './radios';

	let {
		match,
		me,
		busy = false,
		send,
		onclose
	}: {
		match: MatchView;
		me: string;
		busy?: boolean;
		send: (a: Record<string, unknown>) => Promise<boolean>;
		onclose: () => void;
	} = $props();

	const mine = $derived(match.players.find((p) => p.id === me));
	// While the reels spin the money stays as it was, or the chips would tell the result.
	let frozen = $state<number | null>(null);
	const cash = $derived(frozen ?? mine?.cash ?? 0);
	const myTurn = $derived(match.turn === me && match.phase === 'roll');
	const min = $derived(match.extras.min_bet);
	// At most 10% of what you have, and never more than your cash.
	let maxAtSpin = $state(0);
	const maxBet = $derived(frozen === null ? match.mine.max_bet || cash : maxAtSpin);
	const top = $derived(Math.max(min, Math.floor(Math.min(cash, maxBet) / 10_000) * 10_000));
	const chips = $derived([10_000, 50_000, 100_000, 250_000, 500_000].filter((v) => v <= top));

	let stake = $state(lastStake);
	const step10 = (d: number) => (stake = Math.min(top, Math.max(min, stake + d)));
	$effect(() => {
		if (stake > top) stake = top;
	});

	// ---- the spin ----
	type Step = 'pick' | 'spin' | 'result';
	let step = $state<Step>('pick');
	const spinning = $derived(step === 'spin');
	let faces = $state([3, 5, 1]);
	let stopped = $state([false, false, false]);
	let result = $state<GameEvent | null>(null);
	let timers: ReturnType<typeof setTimeout>[] = [];
	let shuffle: ReturnType<typeof setInterval> | undefined;
	let startedAt = 0;

	const myBets = () => match.events.filter((e) => e.type === 'tigrinho' && e.player === me);
	let seenSeq = myBets().at(-1)?.seq ?? 0;

	async function spin() {
		if (step === 'spin' || busy) return;
		lastStake = stake;
		maxAtSpin = maxBet;
		frozen = mine?.cash ?? 0;
		step = 'spin';
		result = null;
		stopped = [false, false, false];
		startedAt = performance.now();
		sound('push');
		haptic('select');
		shuffle = setInterval(() => {
			faces = faces.map((f, i) => (stopped[i] ? f : 1 + Math.floor(Math.random() * 6)));
		}, 70);
		if (!(await send({ type: 'bet', amount: stake }))) {
			clearInterval(shuffle);
			frozen = null;
			step = 'pick';
		}
	}

	// The result arrives with the match view: stop the reels on it, one by one.
	$effect(() => {
		const e = myBets().at(-1);
		if (!e || e.seq <= seenSeq || step !== 'spin') return;
		seenSeq = e.seq;
		result = e;
		const wait = reducedMotion ? 0 : Math.max(0, SPIN - (performance.now() - startedAt));
		const gap = reducedMotion ? 0 : GAP;
		[0, 1, 2].forEach((i) => {
			timers.push(
				setTimeout(() => {
					faces[i] = e.dice?.[i] ?? 1;
					stopped[i] = true;
					sound('tap');
				}, wait + i * gap)
			);
		});
		timers.push(
			setTimeout(
				() => {
					clearInterval(shuffle);
					frozen = null;
					step = 'result';
					const won = (e.amount ?? 0) > 0;
					sound(won ? 'win' : 'lose');
					haptic(won ? 'success' : 'warning');
				},
				wait + 2 * gap + REST
			)
		);
	});
	onDestroy(() => {
		timers.forEach(clearTimeout);
		clearInterval(shuffle);
	});

	const mood = $derived<Mood>(step === 'result' && result ? ((result.amount ?? 0) > 0 ? 'happy' : 'sad') : 'idle');
	const headline = $derived.by(() => {
		if (!result) return '';
		switch (result.text) {
			case 'jackpot':
				return 'TRÊS 6! O TIGRINHO PAGOU';
			case 'triple':
				return 'TRÊS IGUAIS!';
			case 'pair':
				return 'DOIS IGUAIS';
		}
		return 'NÃO FOI DESSA VEZ';
	});
	const coins = $derived(
		step === 'result' && result && (result.amount ?? 0) > 0
			? Array.from({ length: result.text === 'pair' ? 10 : 26 }, (_, k) => ({
					k,
					left: (k * 37) % 100,
					delay: (k * 53) % 900,
					dur: 900 + ((k * 71) % 700),
					size: 18 + ((k * 13) % 14)
				}))
			: []
	);
	const PIPS: Record<number, number[]> = { 1: [4], 2: [0, 8], 3: [0, 4, 8], 4: [0, 2, 6, 8], 5: [0, 2, 4, 6, 8], 6: [0, 2, 3, 5, 6, 8] };
</script>

<!-- Closing is held while the reels spin, so the result is never missed. -->
<Sheet title="Tigrinho" icon="dice" tone="#ff8a1f" onclose={() => !spinning && onclose()}>
	<p class="sr-only" aria-live="polite">
		{step === 'result' && result
			? `${headline}. Dados ${result.dice?.join(', ')}: ${(result.amount ?? 0) > 0 ? 'ganhou' : 'perdeu'} ${money(Math.abs(result.amount ?? 0))}.`
			: ''}
	</p>
	<div class="machine" class:win={step === 'result' && (result?.amount ?? 0) > 0} class:lose={step === 'result' && (result?.amount ?? 0) < 0}>
		<div class="bulbs" class:spin={spinning} aria-hidden="true">
			{#each Array(14) as _, k (k)}<i style="--k:{k}"></i>{/each}
		</div>
		<div class="mascot" class:bounce={step !== 'result'} class:sad={mood === 'sad'}>
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			{@html tiger(mood)}
		</div>
		<div class="reels" aria-live="polite" aria-label={step === 'result' && result ? `Dados: ${result.dice?.join(', ')}` : 'Dados'}>
			{#each faces as f, i (i)}
				<div class="reel" class:spinning={step === 'spin' && !stopped[i]} class:landed={stopped[i]}>
					<div class="face">
						{#each Array(9) as _, n (n)}<i class:on={PIPS[f]?.includes(n)}></i>{/each}
					</div>
				</div>
			{/each}
		</div>
		{#if step === 'result' && result}
			<div class="banner" in:scale={{ start: 0.5, duration: ms(420), easing: backOut }}>
				<span>{headline}</span>
				<b>{(result.amount ?? 0) > 0 ? '+' : '−'}{money(Math.abs(result.amount ?? 0))}</b>
			</div>
		{/if}
		<div class="rain" aria-hidden="true">
			{#each coins as c (c.k)}
				<!-- eslint-disable-next-line svelte/no-at-html-tags -->
				<span style="left:{c.left}%; width:{c.size}px; animation-delay:{c.delay}ms; animation-duration:{c.dur}ms">{@html coin}</span>
			{/each}
		</div>
	</div>

	{#if step === 'result'}
		<p class="note" in:fly={{ y: 8, duration: ms(220) }}>
			{(result?.amount ?? 0) > 0 ? 'O prêmio saiu do banco direto para a sua carteira.' : 'A aposta ficou com o banco.'} Agora jogue os dados; na sua próxima vez, dá para apostar de novo.
		</p>
		<Foot><button class="btn gold" onclick={onclose}>Voltar ao jogo</button></Foot>
	{:else if !myTurn && step !== 'spin'}
		<p class="note">O Tigrinho é só na sua vez, antes de jogar os dados.</p>
	{:else if mine?.bet && step !== 'spin'}
		<p class="note">Você já apostou nesta vez. Na sua próxima vez, dá para apostar de novo.</p>
	{:else}
		<div class="stake">
			<span class="k">Sua aposta</span>
			<span class="stepper">
				<button type="button" aria-label="Menos R$ 10 mil" disabled={spinning || stake <= min} onclick={() => step10(-10_000)}>−</button>
				{#key stake}<b in:scale={{ start: 1.3, duration: ms(200), easing: backOut }}>{money(stake)}</b>{/key}
				<button type="button" aria-label="Mais R$ 10 mil" disabled={spinning || stake + 10_000 > top} onclick={() => step10(10_000)}>+</button>
			</span>
		</div>
		<div class="chips" role="radiogroup" aria-label="Valor da aposta" use:radios>
			{#each chips as v (v)}
				<button type="button" role="radio" aria-checked={stake === v} class:on={stake === v} disabled={spinning} onclick={() => (stake = v)}>{money(v)}</button>
			{/each}
		</div>
		<input
			class="range"
			type="range"
			min={min}
			max={top}
			step="10000"
			bind:value={stake}
			disabled={spinning || cash < min}
			aria-label="Valor da aposta"
		/>
		<p class="cap">Aposta máxima agora: {money(top)} (10% do que você tem).</p>
		<Foot>
			<button class="btn gold big" disabled={busy || spinning || cash < min} onclick={spin}>
				{spinning ? 'Girando…' : `Girar ${money(stake)}`}
			</button>
		</Foot>
	{/if}

	<div class="table">
		{#each [{ d: [6, 6, 6], t: 'Três 6', p: 'ganha 10×' }, { d: [3, 3, 3], t: 'Três iguais', p: 'ganha 5×' }, { d: [4, 4, 1], t: 'Dois iguais', p: 'ganha 70%' }, { d: [1, 3, 5], t: 'Tudo diferente', p: 'perde a aposta', neg: true }] as row (row.t)}
			<div class:neg={row.neg}>
				<span class="dd" aria-hidden="true">
					{#each row.d as f, j (j)}<span class="md">{#each Array(9) as _, n (n)}<i class:on={PIPS[f]?.includes(n)}></i>{/each}</span>{/each}
				</span>
				<span>{row.t}</span><b>{row.p}</b>
			</div>
		{/each}
	</div>
	<p class="fine">Os dados do Tigrinho não andam com o seu peão. Quando ganha, a aposta volta junto com o prêmio; quando perde, ela fica com o banco. A chance de ganhar alguma coisa é de 44%, e a casa sempre ganha no fim: em média, cada aposta perde uns 10%.</p>
</Sheet>

<style>
	.machine {
		position: relative;
		overflow: hidden;
		border-radius: 22px;
		padding: 18px 14px 16px;
		background:
			radial-gradient(100% 70% at 50% 0%, #5a2a10, transparent 70%),
			linear-gradient(180deg, #2a1608, #160b04);
		border: 3px solid #ff8a1f;
		box-shadow:
			inset 0 0 30px rgba(255, 138, 31, 0.25),
			0 10px 30px rgba(0, 0, 0, 0.5);
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 10px;
	}
	.machine.win {
		animation: flashwin 0.6s ease 2;
	}
	.machine.lose {
		animation: shake 0.5s;
	}
	.bulbs {
		position: absolute;
		inset: 6px;
		pointer-events: none;
		display: flex;
		justify-content: space-between;
		align-items: flex-start;
	}
	.bulbs i {
		width: 8px;
		height: 8px;
		border-radius: 50%;
		background: #ffd36b;
		box-shadow: 0 0 8px #ffb02e;
		/* A few blinks when the sheet opens and nonstop only while the reels spin: lights
		   that never rest keep the phone redrawing the board behind the sheet. */
		animation: bulb 1s ease-in-out 4;
		animation-delay: calc(var(--k) * 70ms);
	}
	.bulbs.spin i {
		animation-iteration-count: infinite;
	}
	@media (max-height: 520px) {
		.mascot {
			display: none;
		}
	}
	.mascot {
		width: 110px;
		line-height: 0;
		filter: drop-shadow(0 6px 8px rgba(0, 0, 0, 0.5));
	}
	.mascot.bounce {
		animation: bounce 1.4s ease-in-out 3;
	}
	.mascot.sad {
		filter: grayscale(0.3) drop-shadow(0 6px 8px rgba(0, 0, 0, 0.5));
	}
	.mascot :global(svg) {
		width: 100%;
		height: auto;
	}
	.reels {
		display: flex;
		gap: 10px;
		padding: 10px;
		border-radius: 16px;
		background: #0b0603;
		box-shadow: inset 0 4px 12px rgba(0, 0, 0, 0.8);
	}
	.reel {
		width: 74px;
		height: 74px;
		border-radius: 14px;
		background: linear-gradient(180deg, #e9e2d3, #fbf7ee 30%, #fbf7ee 70%, #e9e2d3);
		display: flex;
		align-items: center;
		justify-content: center;
		overflow: hidden;
	}
	.reel.spinning .face {
		animation: roll 0.14s linear infinite;
		opacity: 0.85;
	}
	.reel.landed .face {
		animation: land 0.35s cubic-bezier(0.2, 1.4, 0.4, 1);
	}
	.face {
		width: 54px;
		height: 54px;
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		grid-template-rows: repeat(3, 1fr);
	}
	.face i {
		width: 11px;
		height: 11px;
		border-radius: 50%;
		place-self: center;
	}
	.face i.on {
		background: #1d1d1d;
	}
	.banner {
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 2px;
		background: #ff8a1f;
		color: #1c0d00;
		border-radius: 14px;
		padding: 8px 18px;
		box-shadow: 0 6px 18px rgba(0, 0, 0, 0.4);
		z-index: 1;
	}
	.lose .banner {
		background: #3a1616;
		color: #ffd2c7;
		border: 1px solid #e23d3d;
	}
	.banner span {
		font-size: 12px;
		font-weight: 800;
		letter-spacing: 0.1em;
	}
	.banner b {
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 30px;
		line-height: 1;
	}
	.rain {
		position: absolute;
		inset: 0;
		pointer-events: none;
	}
	.rain span {
		position: absolute;
		top: -40px;
		line-height: 0;
		animation-name: fall;
		animation-timing-function: cubic-bezier(0.4, 0, 0.8, 1);
		animation-fill-mode: both;
	}
	.rain :global(svg) {
		width: 100%;
		height: auto;
	}
	.stake {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 8px;
	}
	.stepper {
		display: inline-flex;
		align-items: center;
		gap: 8px;
	}
	.stepper button {
		width: 44px;
		height: 44px;
		border-radius: 12px;
		border: 1px solid #4a3a22;
		background: #1f1710;
		color: #ffd08a;
		font: inherit;
		font-size: 22px;
		font-weight: 800;
		line-height: 1;
	}
	.stepper button:disabled {
		opacity: 0.4;
	}
	.k {
		font-size: 12px;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: #b7c2bb;
	}
	.stake b {
		display: inline-block;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 26px;
		color: #ffb02e;
	}
	.chips {
		display: flex;
		flex-wrap: wrap;
		gap: 6px;
	}
	.chips button {
		min-height: 44px;
		padding: 0 12px;
		border-radius: 999px;
		border: 1px solid #4a3a2a;
		background: #1f1610;
		color: #f4efe6;
		font: inherit;
		font-weight: 700;
		font-size: 13px;
	}
	.chips button.on {
		background: #ff8a1f;
		border-color: #ff8a1f;
		color: #1c0d00;
	}
	.cap {
		margin: 0;
		font-size: 12px;
		color: #b7c2bb;
		text-align: center;
	}
	.range {
		width: 100%;
		margin: 0;
		accent-color: #ff8a1f;
		min-height: 32px;
	}
	.btn {
		min-height: 48px;
		border-radius: 14px;
		border: 1px solid #f2c230;
		background: linear-gradient(180deg, #f7d258, #e6b21f);
		color: #1c1600;
		font: inherit;
		font-weight: 800;
		font-size: 16px;
		transition: transform 0.12s;
	}
	.btn:active:not(:disabled) {
		transform: scale(0.97);
	}
	.btn:disabled {
		opacity: 0.45;
	}
	.btn.big {
		min-height: 56px;
		font-size: 19px;
		font-family: 'Bricolage Grotesque', var(--display);
		background: linear-gradient(180deg, #ffa648, #ff7a12);
		border-color: #ff8a1f;
	}
	.note {
		margin: 0;
		text-align: center;
		color: #e6e0d4;
		font-size: 14px;
	}
	.table {
		display: flex;
		flex-direction: column;
		gap: 4px;
		background: #16211d;
		border: 1px solid #26342f;
		border-radius: 14px;
		padding: 8px 10px;
	}
	.table div {
		display: grid;
		grid-template-columns: 64px 1fr auto;
		align-items: center;
		gap: 8px;
		font-size: 13px;
	}
	.table .dd {
		display: flex;
		gap: 3px;
	}
	.md {
		width: 18px;
		height: 18px;
		border-radius: 4px;
		background: #fbf7ee;
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		grid-template-rows: repeat(3, 1fr);
		padding: 2px;
		box-sizing: border-box;
	}
	.md i {
		width: 3px;
		height: 3px;
		border-radius: 50%;
		place-self: center;
	}
	.md i.on {
		background: #1d1d1d;
	}
	.table b {
		color: #6ee39a;
	}
	.table .neg b {
		color: #ff8a7a;
	}
	.fine {
		margin: 0;
		font-size: 12px;
		color: #8a968f;
		text-align: center;
	}
	@keyframes bulb {
		50% {
			opacity: 0.25;
		}
	}
	@keyframes bounce {
		50% {
			transform: translateY(-6px) rotate(-2deg);
		}
	}
	@keyframes roll {
		0% {
			transform: translateY(-30px);
		}
		100% {
			transform: translateY(30px);
		}
	}
	@keyframes land {
		0% {
			transform: translateY(-24px) scale(0.9);
		}
		100% {
			transform: none;
		}
	}
	@keyframes fall {
		0% {
			transform: translateY(0) rotate(0);
			opacity: 1;
		}
		100% {
			transform: translateY(380px) rotate(540deg);
			opacity: 0.6;
		}
	}
	@keyframes flashwin {
		50% {
			box-shadow:
				inset 0 0 60px rgba(255, 200, 60, 0.7),
				0 0 30px rgba(255, 176, 46, 0.7);
		}
	}
	@keyframes shake {
		20% {
			transform: translateX(-8px);
		}
		40% {
			transform: translateX(8px);
		}
		60% {
			transform: translateX(-5px);
		}
		80% {
			transform: translateX(4px);
		}
	}
	/* Short screens: the tiger sits beside smaller reels instead of on top of them. */
	@media (max-height: 640px) {
		.machine {
			flex-direction: row;
			flex-wrap: wrap;
			justify-content: center;
			padding: 14px 8px 12px;
			gap: 8px;
		}
		.mascot {
			width: 60px;
		}
		.reels {
			gap: 8px;
			padding: 8px;
		}
		.reel {
			width: 64px;
			height: 64px;
		}
		.face {
			width: 46px;
			height: 46px;
		}
		.face i {
			width: 9px;
			height: 9px;
		}
		.banner {
			flex-basis: 100%;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.bulbs i,
		.mascot.bounce,
		.reel.spinning .face,
		.reel.landed .face,
		.rain span,
		.machine.win,
		.machine.lose {
			animation: none;
		}
	}
</style>
