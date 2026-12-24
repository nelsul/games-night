<script lang="ts">
	// The top of the tower: the clapper is back in the bell, and one person rings it.
	import Glifo from '../art/Glifo.svelte';
	import { heroName } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import PorOutro from '../partes/PorOutro.svelte';
	import Torre from '../partes/Torre.svelte';

	const jogo = useJogo();
	const ringer = $derived(jogo.hero(jogo.v.ringer));
	const mine = $derived(jogo.can(ringer?.id));
</script>

<div class="top" class:ringing={jogo.ringing}>
	<div class="scene"><Torre ringing={jogo.ringing} /></div>
	<div class="text nv-wood" inert={jogo.ringing}>
		<h2>O badalo voltou para casa</h2>
		<p>Ela está sentada no chão, de olhos fechados, como quem espera uma palavra. {heroName(ringer?.id)} segura a corda.</p>
		<button class="nv-btn main" disabled={jogo.locked || !mine} onclick={() => jogo.act({ type: 'ring', hero: ringer?.id })}><Glifo nome="sineta" size={20} />{mine ? 'Tocar o Sino' : `${jogo.person(ringer?.owner ?? '')} vai tocar o Sino`}</button>
		<PorOutro hero={ringer} />
	</div>
	{#if jogo.ringing}<p class="heard">O vale inteiro ouviu.</p>{/if}
</div>

<style>
	.heard {
		position: absolute;
		inset: auto 0 calc(64px + var(--safe-bottom));
		text-align: center;
		font: italic 600 26px/1.2 var(--nv-serif);
		animation: heard 1.4s 2.4s ease-out both;
	}
	@keyframes heard {
		from {
			opacity: 0;
		}
	}
	.top {
		position: relative;
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		width: 100%;
		max-width: 720px;
		margin: 0 auto;
	}
	@media (min-width: 900px) {
		:global(main.neve:has(.top .heard, .top .text)) {
			background: #1d120d url(/games/neve/ui/madeira.webp) 0 0 / 420px;
		}
		.top {
			border-inline: 3px solid #b98a42;
		}
	}
	.scene {
		flex: 1;
		min-height: 0;
	}
	/* While it rings there is nothing to read or press: only the Bell. */
	.ringing .text {
		opacity: 0;
	}
	.text {
		transition: opacity 0.6s;
		border-top: 3px solid #b98a42;
		padding: 18px 20px calc(18px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
		text-align: center;
	}
	h2 {
		margin: 0;
		font: 700 32px/1 var(--nv-serif);
		color: #f8d894;
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
</style>
