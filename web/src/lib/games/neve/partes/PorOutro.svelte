<script lang="ts">
	// Someone's phone is off and the company is waiting for them: the host can play their hero.
	import { useJogo } from '../jogo.svelte';
	import type { Hero } from '../types';

	let { hero }: { hero?: Hero } = $props();
	const jogo = useJogo();
</script>

{#if hero && jogo.host && !jogo.can(hero.id)}
	<button class="nv-btn small" onclick={() => jogo.standIn(hero.id)}><span>Jogar por {jogo.person(hero.owner)}{#if jogo.away(hero.owner)}<small>sem conexão agora</small>{/if}</span></button>
{/if}
