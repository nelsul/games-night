<script lang="ts">
	// Who acts, in order: past turns faded, the one on now framed and named.
	import Retrato from '../art/Retrato.svelte';
	import { heroName, join } from '../dados';
	import { useJogo } from '../jogo.svelte';

	const jogo = useJogo();
	const f = $derived(jogo.v.fight!);
	const list = $derived(
		f.order
			.map((o, i) => ({ ...o, i, name: o.hero ? heroName(o.hero) : jogo.foeName(o.foe), def: f.foes.find((e) => e.id === o.foe)?.def ?? '' }))
			.filter((o) => (o.hero ? (jogo.hero(o.hero)?.hp ?? 0) > 0 : f.foes.some((e) => e.id === o.foe && e.hp > 0 && !e.fled)))
	);
</script>

<div class="fila" role="img" aria-label="Ordem da rodada {f.round}: {join(list.map((o) => o.name))}">
	<span class="round">Rodada {f.round}{#if f.tired}<small>curas pela metade</small>{/if}</span>
	{#each list as o (o.i)}
		<span class="one" class:past={o.i < f.at} class:now={o.i === f.at}><Retrato tipo={o.hero ? 'heroi' : 'inimigo'} id={o.hero ?? o.def} size={o.i === f.at ? 32 : 26} ring={o.hero ? (jogo.can(o.hero) ? '#a8501f' : '#3b5a7a') : '#8a3d35'} /></span>
	{/each}
</div>

<style>
	.fila {
		display: flex;
		align-items: center;
		gap: 9px;
		height: 42px;
		padding: 0 14px;
		overflow: hidden;
	}
	@media (max-height: 620px) {
		.fila {
			height: 36px;
		}
	}
	.round {
		flex: none;
		margin-right: 4px;
		font-size: 12.5px;
		color: var(--nv-ink-2);
	}
	.round small {
		display: block;
		font-size: 11.5px;
		color: #8a3d35;
	}
	.one {
		transition: opacity 0.2s;
	}
	.past {
		opacity: 0.35;
	}
</style>
