<script lang="ts">
	// The Cofrinho CDB: put money away before rolling; it grows a little at the start of
	// each of your turns, but every deposit locks it for your next turns. Locked, it only
	// opens to pay a debt, with a fee. Coins drop into the piggy when you save.
	import { fly, scale } from 'svelte/transition';
	import { backOut } from 'svelte/easing';
	import { haptic, ms, sound } from '$lib/feel.svelte';
	import { coin, piggy } from '../art/extras';
	import { money, type MatchView } from '../types';
	import Money from './Money.svelte';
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
	const cash = $derived(mine?.cash ?? 0);
	const cofre = $derived(mine?.cofre ?? 0);
	const lock = $derived(mine?.cofre_lock ?? 0);
	const rate = $derived(match.extras.cofre_rate);
	const turns = $derived(match.extras.cofre_lock);
	const myTurn = $derived(match.turn === me);
	const canSave = $derived(myTurn && match.phase === 'roll');
	const canTake = $derived(myTurn && cofre > 0 && lock === 0 && (match.phase === 'roll' || match.phase === 'done' || match.phase === 'debt' || match.phase === 'buy'));
	// Locked, the cofrinho still opens to pay a debt, and the bank keeps a fee.
	const canBreak = $derived(myTurn && cofre > 0 && lock > 0 && match.phase === 'debt');
	const fee = $derived(Math.floor((cofre * match.extras.cofre_fee) / 100));
	const half = $derived(Math.floor(cofre / 2 / 1000) * 1000);
	const nextYield = $derived(Math.floor((cofre * rate) / 100));
	// Little cash left after saving: one rent away from a debt.
	const LOW = 50_000;
	const chips = $derived([50_000, 100_000, 200_000, 500_000].filter((v) => v <= cash));

	let amount = $state(100_000);
	$effect(() => {
		if (amount > cash) amount = Math.max(match.extras.min_deposit, Math.floor(cash / 10_000) * 10_000);
	});
	const grow = (v: number, n: number) => {
		let x = v;
		for (let k = 0; k < n; k++) x += Math.floor((x * rate) / 100);
		return x;
	};
	const after = $derived(grow(cofre + (canSave ? amount : 0), turns));

	let drops = $state(0);
	// Right after a deposit or a withdrawal another button comes to where the finger is: hold
	// it a moment, or a second tap would do more than was asked.
	let cooling = $state(false);
	function cool() {
		cooling = true;
		setTimeout(() => (cooling = false), 1200);
	}
	let saved = $state(0); // what was just put away: the sheet says so and offers the way back
	async function save() {
		const v = amount;
		if (await send({ type: 'deposit', amount: v })) {
			saved = v;
			cool();
			drops++;
			sound('push');
			haptic('success');
		}
	}
	async function take(v = 0) {
		if (await send({ type: 'withdraw', amount: v })) {
			sound('reveal');
			haptic('success');
			cool();
		}
	}
</script>

<Sheet title="Cofrinho CDB" icon="coin" tone="#ff8fb3" {onclose}>
	<div class="hero">
		<div class="pig" class:wiggle={drops > 0}>
			{#key drops}
				{#if drops > 0}
					<!-- eslint-disable-next-line svelte/no-at-html-tags -->
					<span class="drop">{@html coin}</span>
				{/if}
			{/key}
			<!-- eslint-disable-next-line svelte/no-at-html-tags -->
			{@html piggy}
		</div>
		<div class="bal">
			<span class="k">Guardado</span>
			<b><Money value={cofre} /></b>
			<span class="rate">
				{#if cofre > 0}+{money(nextYield)} no começo da sua próxima vez ({rate}%){:else}Rende {rate}% no começo de cada vez sua{/if}
			</span>
		</div>
	</div>

	<div class="lock" class:free={lock === 0} class:empty={cofre === 0}>
		{#if cofre > 0}
			<span class="dots" aria-hidden="true">
				{#each Array(turns) as _, k (k)}<i class:on={k < turns - lock}></i>{/each}
			</span>
		{/if}
		<span>
			{#if cofre === 0}
				Vazio. Cada depósito trava o cofrinho por {turns} vezes suas.
			{:else if lock === 0}
				<b>Liberado</b>: dá para resgatar na sua vez.
			{:else}
				<b>Travado</b>: libera {lock === 1 ? 'na sua próxima vez' : `daqui a ${lock} vezes suas`}. Antes disso, só abre para pagar uma dívida, com multa de {match.extras.cofre_fee}%.
			{/if}
		</span>
	</div>

	{#if canTake}
		<div class="take">
			{#if half >= match.extras.min_deposit && half < cofre}
				<button class="btn pink" disabled={busy} onclick={() => take(half)}>Resgatar metade<small>{money(half)}</small></button>
			{/if}
			<button class="btn pink" disabled={busy} onclick={() => take()}>Resgatar tudo<small>{money(cofre)}</small></button>
		</div>
	{:else if canBreak}
		<button class="btn danger" disabled={busy} onclick={() => take()}>
			Abrir para pagar a dívida<small>recebe {money(cofre - fee)} · multa {money(fee)}</small>
		</button>
	{/if}

	{#if saved}
		<p class="ok" role="status">Guardado: {money(saved)}. Rende {rate}% a cada vez sua.</p>
		<Foot>
			<div class="take">
				{#if canSave && cash >= match.extras.min_deposit}<button class="btn ghost" disabled={busy || cooling} onclick={() => (saved = 0)}>Guardar mais</button>{/if}
				<button class="btn pink" disabled={cooling} onclick={onclose}>Voltar ao jogo</button>
			</div>
		</Foot>
	{:else if canSave && cash < match.extras.min_deposit}
		<p class="note">Sem dinheiro para guardar: o mínimo é {money(match.extras.min_deposit)}.</p>
	{:else if canSave}
		<div class="save" in:fly={{ y: 8, duration: ms(200) }}>
			<div class="row-between">
				<span class="k">Guardar agora</span>
				{#key amount}<b class="amt" in:scale={{ start: 1.3, duration: ms(200), easing: backOut }}>{money(amount)}</b>{/key}
			</div>
			<div class="chips" role="radiogroup" aria-label="Quanto guardar" use:radios>
				{#each chips as v (v)}
					<button type="button" role="radio" aria-checked={amount === v} class:on={amount === v} onclick={() => (amount = v)}>{money(v)}</button>
				{/each}
			</div>
			<input
				class="range"
				type="range"
				min={match.extras.min_deposit}
				max={Math.max(match.extras.min_deposit, Math.floor(cash / 10_000) * 10_000)}
				step="10000"
				bind:value={amount}
				aria-label="Quanto guardar"
			/>
			<p class="proj">Quando liberar, o cofrinho terá <b>{money(after)}</b>.</p>
			{#if cofre > 0}
				<p class="warn">Guardar trava de novo tudo: os {money(cofre)} que já estão aí também ficam presos por {turns} vezes.</p>
			{/if}
		</div>
		<!-- One short warning at most goes with the button: more would cover the amounts. -->
		<Foot>
			{#if cash - amount < LOW}
				<p class="warn">Vai sobrar só {money(cash - amount)} na mão: um aluguel te deixa devendo.</p>
			{/if}
			<button class="btn" class:pink={!canTake} class:ghost={canTake} disabled={busy || cooling} onclick={save}>Guardar {money(amount)}</button>
		</Foot>
	{:else if myTurn && !canBreak}
		<p class="note">Depósitos só antes de jogar os dados.</p>
	{:else if !myTurn}
		<p class="note">O cofrinho se mexe só na sua vez.</p>
	{/if}

	<p class="fine">Como uma caixinha de banco: rende sem fazer nada, mas o risco é ficar sem dinheiro na mão quando cair num aluguel caro.</p>
</Sheet>

<style>
	.hero {
		display: flex;
		align-items: center;
		gap: 14px;
		background:
			radial-gradient(120% 90% at 20% 30%, rgba(255, 143, 179, 0.25), transparent 70%),
			#1a1418;
		border: 1px solid #5a3346;
		border-radius: 20px;
		padding: 12px;
	}
	.pig {
		position: relative;
		width: 120px;
		flex: none;
		line-height: 0;
	}
	.pig :global(svg) {
		width: 100%;
		height: auto;
	}
	.pig.wiggle {
		animation: wiggle 0.6s ease 0.45s;
	}
	.drop {
		position: absolute;
		left: 44px;
		top: -36px;
		width: 28px;
		animation: drop 0.6s cubic-bezier(0.5, 0, 0.9, 0.6) forwards;
		z-index: 1;
	}
	.bal {
		display: flex;
		flex-direction: column;
		gap: 2px;
		min-width: 0;
	}
	.k {
		font-size: 12px;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: #b7c2bb;
	}
	.bal b {
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: clamp(22px, 7.5vw, 30px);
		white-space: nowrap;
		color: #ffb3cc;
	}
	.rate {
		font-size: 13px;
		color: #e6e0d4;
	}
	.lock {
		display: flex;
		align-items: center;
		gap: 10px;
		background: #2a1f24;
		border: 1px solid #6a3a44;
		border-radius: 14px;
		padding: 10px 12px;
		font-size: 13px;
		line-height: 1.4;
		color: #ffd2d8;
	}
	.lock.free {
		background: #183126;
		border-color: #2f5a44;
		color: #dff2e6;
	}
	.lock.empty {
		background: #1a1418;
		border-color: #3a2a32;
		color: #e6e0d4;
	}
	.dots {
		display: flex;
		gap: 4px;
	}
	.dots i {
		width: 10px;
		height: 10px;
		border-radius: 50%;
		border: 2px solid currentColor;
	}
	.dots i.on {
		background: currentColor;
	}
	.save {
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.row-between {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
	}
	.amt {
		display: inline-block;
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 24px;
		color: #ffb3cc;
	}
	/* All in one line, so the slider under them stays clear of the button on a short phone. */
	.chips {
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: minmax(0, 110px);
		gap: 6px;
	}
	.chips button {
		min-height: 44px;
		padding: 0 4px;
		white-space: nowrap;
		border-radius: 999px;
		border: 1px solid #5a3346;
		background: #1f1418;
		color: #f4efe6;
		font: inherit;
		font-weight: 700;
		font-size: 13px;
	}
	.chips button.on {
		background: #ff8fb3;
		border-color: #ff8fb3;
		color: #2a0a16;
	}
	.range {
		width: 100%;
		margin: 0;
		accent-color: #ff8fb3;
		min-height: 32px;
	}
	.proj {
		margin: 0;
		font-size: 13px;
		color: #e6e0d4;
	}
	/* The site's own .btn lays its content in one line; here the amount goes under the
	   label, so two buttons side by side fit a small phone. */
	.btn {
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		height: auto;
		white-space: normal;
		line-height: 1.2;
		min-height: 50px;
		padding: 6px 10px;
		border-radius: 14px;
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
	.btn.pink {
		border: 1px solid #ff8fb3;
		background: linear-gradient(180deg, #ffb3cc, #ff7aa6);
		color: #2a0a16;
	}
	.btn.ghost {
		border: 1px solid #4a5a54;
		background: transparent;
		color: #f4efe6;
	}
	.btn.danger {
		border: 1px solid #ff8a7a;
		background: #3a1616;
		color: #ffd9d2;
	}
	.btn small {
		display: block;
		font-size: 12px;
		font-weight: 700;
		opacity: 0.8;
	}
	.take {
		display: grid;
		grid-auto-flow: column;
		grid-auto-columns: minmax(0, 1fr);
		gap: 8px;
	}
	.warn {
		margin: 0;
		font-size: 13px;
		line-height: 1.35;
		color: #ffcf8a;
	}
	.ok {
		margin: 0;
		text-align: center;
		font-size: 15px;
		font-weight: 700;
		color: #8fe3ac;
	}
	.note {
		margin: 0;
		text-align: center;
		color: #b7c2bb;
		font-size: 14px;
	}
	.fine {
		margin: 0;
		font-size: 12px;
		color: #8a968f;
		text-align: center;
	}
	@keyframes drop {
		0% {
			transform: translateY(0) rotate(0);
			opacity: 1;
		}
		85% {
			transform: translateY(58px) rotate(200deg);
			opacity: 1;
		}
		100% {
			transform: translateY(64px) rotate(220deg);
			opacity: 0;
		}
	}
	@keyframes wiggle {
		25% {
			transform: rotate(-6deg);
		}
		50% {
			transform: rotate(5deg);
		}
		75% {
			transform: rotate(-3deg);
		}
	}
	/* Short screens: a smaller pig, so the amounts and the button fit without scrolling. */
	@media (max-height: 640px) {
		.hero {
			padding: 8px 12px;
		}
		.pig {
			width: 80px;
		}
		.drop {
			left: 28px;
			width: 22px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.pig.wiggle,
		.drop {
			animation: none;
		}
	}
</style>
