<script lang="ts">
	// Somebody's phone is off, or they have been still for a while, and the company is waiting:
	// anybody here can play their heroes until they are back.
	import { useJogo } from '../jogo.svelte';
	import type { Hero } from '../types';

	let { hero }: { hero?: Hero } = $props();
	const jogo = useJogo();
</script>

{#if hero && jogo.canStandIn(hero)}
	<button class="nv-btn small" onclick={() => jogo.standIn(hero.id)}><span>Jogar por {jogo.person(hero.owner)}<small>{jogo.away(hero.owner) ? 'sem conexão agora' : 'parado há um tempo'}</small></span></button>
{/if}
