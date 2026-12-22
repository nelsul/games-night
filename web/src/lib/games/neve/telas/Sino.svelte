<script lang="ts">
	// The top of the tower: the clapper is back in the bell, and one person rings it.
	import Cena from '../art/Cena.svelte';
	import Glifo from '../art/Glifo.svelte';
	import { heroName } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import PorOutro from '../partes/PorOutro.svelte';

	const jogo = useJogo();
	const ringer = $derived(jogo.hero(jogo.v.ringer));
	const mine = $derived(jogo.can(ringer?.id));
</script>

<div class="top">
	<div class="scene"><Cena id="fim/sino" /></div>
	<div class="text">
		<h2>O badalo voltou para casa</h2>
		<p>Lá embaixo, a serra inteira está quieta. {heroName(ringer?.id)} segura a corda.</p>
		<button class="nv-btn main" disabled={jogo.locked || !mine} onclick={() => jogo.act({ type: 'ring', hero: ringer?.id })}><Glifo nome="sineta" size={20} />{mine ? 'Tocar o Sino' : `${jogo.person(ringer?.owner ?? '')} vai tocar o Sino`}</button>
		<PorOutro hero={ringer} />
	</div>
</div>

<style>
	.top {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		width: 100%;
		max-width: 620px;
		margin: 0 auto;
	}
	.scene {
		flex: 1;
		min-height: 0;
	}
	.text {
		padding: 18px 20px calc(18px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 12px;
		text-align: center;
	}
	h2 {
		margin: 0;
		font: 600 30px/1.1 var(--nv-serif);
	}
	p {
		margin: 0;
		line-height: 1.45;
	}
</style>
