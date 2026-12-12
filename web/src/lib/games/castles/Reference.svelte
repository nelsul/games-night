<script lang="ts">
	// The quick reference: every character with its action and block, the actions anyone
	// may take, and the rules the host picked for this match.
	import { fade, fly } from 'svelte/transition';
	import { ms } from '$lib/feel.svelte';
	import Icon from '$lib/components/Icon.svelte';
	import ActionIcon from './art/ActionIcon.svelte';
	import RoleCard from './art/RoleCard.svelte';
	import { kindInfo, roleInfo, roles, type Options } from './types';

	let {
		options,
		copies,
		onclose,
		onintro,
		tipsOff,
		ontips
	}: { options: Options; copies: number; onclose: () => void; onintro: () => void; tipsOff: boolean; ontips: () => void } = $props();
</script>

<div class="veil" role="dialog" aria-modal="true" aria-labelledby="ct-ref-title" transition:fade={{ duration: ms(150) }}>
	<button class="close-area" aria-label="Fechar" onclick={onclose}></button>
	<div class="sheet" in:fly={{ y: 60, duration: ms(240) }}>
		<div class="head">
			<h2 id="ct-ref-title">Personagens</h2>
			<button class="x" onclick={onclose} aria-label="Fechar"><Icon name="close" size={20} /></button>
		</div>
		<p class="muted">{copies} cartas de cada personagem no jogo.</p>
		<ul class="roles">
			{#each roles as r (r)}
				<li>
					<RoleCard role={r} size={70} />
					<span>
						<strong>{roleInfo[r].name}</strong>
						<span class="line">{roleInfo[r].action}</span>
						{#if roleInfo[r].block}<span class="line block">{roleInfo[r].block}</span>{/if}
					</span>
				</li>
			{/each}
		</ul>
		<h3>Qualquer lorde</h3>
		<ul class="plain acts">
			<li><span class="ai"><ActionIcon kind="income" size={18} /></span><span><strong>{kindInfo.income.name}:</strong> {kindInfo.income.text}</span></li>
			<li><span class="ai"><ActionIcon kind="aid" size={18} /></span><span><strong>{kindInfo.aid.name}:</strong> {kindInfo.aid.text}</span></li>
			<li>
				<span class="ai"><ActionIcon kind="siege" size={18} /></span>
				<span>
				<strong>{kindInfo.siege.name}:</strong>
				{options.siege_guess
					? 'paga 7 e nomeia um personagem do alvo. Se ele tiver, perde aquela carta; se não, as moedas se perdem.'
					: 'paga 7 e o alvo escolhe qual carta perde.'}
				{#if options.forced_siege}Obrigatório com 10 moedas.{/if}
				</span>
			</li>
		</ul>
		<h3>Regras desta partida</h3>
		<ul class="plain">
			<li>Começo: {options.start_coins} {options.start_coins === 1 ? 'moeda' : 'moedas'}.</li>
			<li>Tempo para reagir: {options.react_seconds ? `${options.react_seconds} segundos` : 'sem limite'}.</li>
		</ul>
		<div class="row">
			<button class="ghost" onclick={onintro}>Ver o tutorial</button>
			<button class="ghost" onclick={ontips}>{tipsOff ? 'Ligar dicas' : 'Desligar dicas'}</button>
		</div>
		<button class="go" onclick={onclose}>Fechar</button>
	</div>
</div>

<style>
	.veil {
		position: fixed;
		inset: 0;
		z-index: 45;
		background: rgba(10, 6, 2, 0.7);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.close-area {
		position: absolute;
		inset: 0;
		background: none;
		border: none;
	}
	.sheet {
		position: relative;
		width: min(560px, 100%);
		max-height: 88dvh;
		overflow-y: auto;
		background: #2a1f14;
		border-top: 2px solid #8a5a22;
		border-radius: 14px 14px 0 0;
		padding: 18px 16px calc(16px + var(--safe-bottom));
		color: #f4e6c4;
		display: flex;
		flex-direction: column;
		gap: 10px;
	}
	h2,
	h3 {
		margin: 0;
		color: #f0c96a;
	}
	h3 {
		font-size: 15px;
		margin-top: 4px;
	}
	.muted {
		margin: 0;
		color: #bba886;
		font-size: 13px;
	}
	ul {
		margin: 0;
		padding: 0;
		list-style: none;
		display: flex;
		flex-direction: column;
		gap: 8px;
	}
	.roles li {
		display: flex;
		gap: 10px;
		align-items: center;
	}
	.roles span {
		display: flex;
		flex-direction: column;
	}
	.line {
		font-size: 13px;
	}
	.block {
		color: #bba886;
	}
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
		margin: -6px -8px 0 0;
	}
	.x {
		width: 44px;
		height: 44px;
		display: flex;
		align-items: center;
		justify-content: center;
		border: none;
		background: none;
		color: #f4e6c4;
	}
	.acts li {
		display: flex;
		gap: 8px;
		align-items: flex-start;
	}
	.ai {
		flex: none;
		color: #f0c96a;
		padding-top: 1px;
	}
	.plain li {
		font-size: 14px;
		line-height: 1.35;
	}
	.row {
		display: flex;
		gap: 8px;
	}
	button {
		min-height: 44px;
		border-radius: 8px;
		font: inherit;
		font-weight: 700;
		cursor: pointer;
	}
	.ghost {
		flex: 1;
		background: none;
		border: 1px solid #5a4630;
		color: #f4e6c4;
	}
	.go {
		background: #f0c96a;
		border: none;
		color: #2a1d10;
	}
</style>
