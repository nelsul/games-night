<script lang="ts">
	// How it begins: the village, Vó Alda, and three people with a bell's clapper to carry.
	import { fade } from 'svelte/transition';
	import { ms, reducedMotion } from '$lib/feel.svelte';
	import Cena from '../art/Cena.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { heroName, join } from '../dados';
	import { useJogo } from '../jogo.svelte';

	const jogo = useJogo();
	const wait = (i: number) => ({ duration: ms(900), delay: reducedMotion ? 0 : 500 + i * 1900 });
	const names = $derived(join(jogo.v.heroes.map((h) => heroName(h.id))));
</script>

<div class="open" in:fade={{ duration: ms(500) }}>
	<div class="scene"><Cena id="trigal_de_baixo" /></div>
	<div class="text">
		<p in:fade|global={wait(0)}>A cada sessenta anos, o Sino da Alvorada precisa tocar antes da primeira neve.</p>
		<p in:fade|global={wait(1)}>Da última comitiva só resta a Vó Alda. O badalo ficou com ela, numa gaveta trancada.</p>
		<p in:fade|global={wait(2)}>Este outono ela abriu a gaveta para {names}.</p>
		<div class="who" in:fade|global={wait(2)}>{#each jogo.v.heroes as h (h.id)}<Retrato id={h.id} size={52} ring="var(--nv-bronze)" />{/each}</div>
		<small>Toque para pegar a estrada</small>
	</div>
</div>

<style>
	.open {
		position: absolute;
		inset: 0;
		z-index: 35;
		display: flex;
		flex-direction: column;
		overflow: hidden;
		background: var(--nv-paper);
	}
	.scene {
		flex: 1;
		min-height: 0;
		animation: near 10s ease-out forwards;
	}
	.text {
		position: relative;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 12px;
		margin-top: -60px;
		padding: 64px 26px calc(26px + var(--safe-bottom));
		background: linear-gradient(transparent, var(--nv-paper) 60px);
		text-align: center;
	}
	p {
		margin: 0;
		max-width: 460px;
		font: 600 22px/1.3 var(--nv-serif);
		text-wrap: balance;
	}
	.who {
		display: flex;
		gap: 12px;
	}
	small {
		font-size: 13px;
		color: var(--nv-ink-2);
	}
	@media (max-height: 620px) {
		p {
			font-size: 18px;
		}
	}
	@keyframes near {
		from {
			transform: scale(1.08);
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.scene {
			animation: none;
		}
	}
</style>
