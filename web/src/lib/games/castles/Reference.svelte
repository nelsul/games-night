<script lang="ts">
	// The quick reference: every character with its action and block, the actions anyone
	// may take, and the rules the host picked for this match.
	import { fade, fly } from 'svelte/transition';
	import { dialog } from '$lib/dialog';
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
		ongone,
		tipsOff,
		ontips
	}: {
		options: Options;
		copies: number;
		onclose: () => void;
		onintro: () => void;
		/** Once it has faded out and handed the focus back. */
		ongone?: () => void;
		tipsOff: boolean;
		ontips: () => void;
	} = $props();
</script>

<div
	class="veil ct-theme"
	role="dialog"
	aria-modal="true"
	aria-labelledby="ct-ref-title"
	use:dialog={onclose}
	transition:fade={{ duration: ms(150) }}
	onoutroend={() => ongone?.()}
>
	<button class="close-area" aria-label="Fechar" onclick={onclose}></button>
	<div class="sheet ct-vellum" in:fly={{ y: 60, duration: ms(240) }}>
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
		<h3>Qualquer jogador</h3>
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
			<button class="ctx-btn ctx-ghost" onclick={onintro}>Ver o tutorial</button>
			<button class="ctx-btn ctx-ghost" onclick={ontips}>{tipsOff ? 'Ligar dicas' : 'Desligar dicas'}</button>
		</div>
		<button class="ctx-btn ctx-gold" onclick={onclose}>Fechar</button>
	</div>
</div>

<style>
	.veil {
		position: fixed;
		inset: 0;
		z-index: 45;
		background: rgba(8, 7, 12, 0.72);
		display: flex;
		align-items: flex-end;
		justify-content: center;
	}
	.veil:focus {
		outline: none;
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
		border-top: 3px solid var(--sepia);
		border-radius: var(--r-lg) var(--r-lg) 0 0;
		padding: 18px 16px calc(16px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 10px;
		box-shadow: 0 -10px 30px rgba(0, 0, 0, 0.4);
	}
	h2,
	h3 {
		margin: 0;
		font-family: var(--display);
		color: var(--fg);
	}
	h2 {
		font-size: 24px;
	}
	h3 {
		font-size: 17px;
		font-variant: small-caps;
		letter-spacing: 0.06em;
		margin-top: 6px;
		padding-top: 8px;
		border-top: 1px solid rgba(43, 34, 25, 0.25);
	}
	.muted {
		margin: 0;
		color: var(--fg-soft);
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
		gap: 12px;
		align-items: center;
	}
	.roles span {
		display: flex;
		flex-direction: column;
	}
	.roles strong {
		font-family: var(--display);
		font-size: 17px;
	}
	.line {
		font-size: 13px;
	}
	.block {
		color: var(--fg-soft);
	}
	.head {
		display: flex;
		align-items: center;
		justify-content: space-between;
	}
	/* Close: a raised square, like the header buttons. */
	.x {
		width: 44px;
		height: 44px;
		display: flex;
		align-items: center;
		justify-content: center;
		border-radius: var(--r-md);
		border: 2px solid var(--line);
		background: var(--tile);
		color: var(--fg);
		box-shadow: 0 3px 0 var(--tile-edge);
		cursor: pointer;
	}
	.x:active {
		transform: translateY(2px);
		box-shadow: 0 1px 0 var(--tile-edge);
	}
	.acts li {
		display: flex;
		gap: 8px;
		align-items: flex-start;
	}
	.ai {
		flex: none;
		color: var(--accent-fg);
		padding-top: 1px;
	}
	.plain li {
		font-size: 14px;
		line-height: 1.4;
	}
	.row {
		display: flex;
		gap: 8px;
	}
	.row :global(.ctx-btn) {
		flex: 1;
		font-size: 14px;
	}
</style>
