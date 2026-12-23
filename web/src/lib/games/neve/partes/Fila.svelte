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

<div class="fila" class:many={list.length > 5} role="img" aria-label="Ordem da rodada {f.round}: {join(list.map((o) => o.name))}">
	<span class="round"><small>Rodada</small>{f.round}</span>
	{#each list as o (o.i)}
		<span class="one" class:past={o.i < f.at} class:now={o.i === f.at}><Retrato tipo={o.hero ? 'heroi' : 'inimigo'} id={o.hero ?? o.def} size={o.i === f.at ? 33 : list.length > 5 ? 22 : 26} ring={o.i === f.at ? '#ffe3a6' : o.hero ? (jogo.can(o.hero) ? '#c98f45' : '#6f93b8') : '#d0503f'} /></span>
	{/each}
</div>
{#if f.tired}<p class="tired">Curas pela metade</p>{/if}

<style>
	/* Between the two medallions, over the sky. */
	.fila {
		position: relative;
		z-index: 2;
		display: flex;
		align-items: center;
		align-self: center;
		gap: 9px;
		height: 44px;
		margin: calc(7px + var(--safe-top)) 60px 0;
		padding: 0 14px 0 6px;
		border: 2px solid #b98a42;
		border-radius: 22px;
		background: linear-gradient(rgba(62, 45, 37, 0.93), rgba(35, 25, 21, 0.93));
		box-shadow: inset 0 0 0 1.5px #1a100c, 0 3px 7px rgba(20, 12, 9, 0.45);
	}
	.many {
		gap: 7px;
		padding: 0 9px 0 2px;
	}
	.round {
		flex: none;
		min-width: 40px;
		text-align: center;
		font: 700 20px/0.85 var(--nv-serif);
		color: #f8d894;
	}
	.round small {
		display: block;
		font: 500 11.5px/1 var(--sans);
		color: #d3bd96;
	}
	.tired {
		position: relative;
		z-index: 2;
		align-self: center;
		margin: 3px 0 0;
		padding: 1px 10px 2px;
		border-radius: 4px;
		background: #942f25;
		color: #fff;
		font-size: 13.5px;
		font-weight: 700;
	}
	.one {
		transition: opacity 0.2s;
	}
	.past {
		opacity: 0.35;
	}
</style>
