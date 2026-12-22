<script lang="ts">
	// A hero of the company on the road's bottom bar: life, Brasas, steps, and what they are up to.
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { heroName } from '../dados';
	import { heroKey, useJogo } from '../jogo.svelte';
	import type { Hero } from '../types';
	import Brasas from './Brasas.svelte';
	import Estados from './Estados.svelte';
	import Vida from './Vida.svelte';

	let { hero, onpick }: { hero: Hero; onpick: () => void } = $props();
	const jogo = useJogo();
	const mine = $derived(jogo.can(hero.id));
	const on = $derived(jogo.current?.id === hero.id && mine);
	const doing = $derived(hero.roll ? 'rolando' : hero.busy ? hero.busy.name || 'ocupado' : '');
</script>

<div class="wrap">
	<button class="card" class:on class:done={hero.done} onclick={onpick} aria-pressed={on} aria-label="{heroName(hero.id)}, {jogo.person(hero.owner)}{hero.done ? ', acampou' : `, ${hero.steps} passos`}">
		<span class="head">
			<Retrato id={hero.id} size={30} ring={mine ? '#a8501f' : '#3b5a7a'} />
			<span class="name"><b>{heroName(hero.id)}</b>
				<small>{#if hero.done}<Glifo nome="lua" size={12} />{hero.rested === 'inn' ? 'na cama' : 'acampou'}{:else if doing}{doing}{:else}<Glifo nome="passo" size={12} />{hero.steps} de {hero.max_steps}{/if}</small></span>
		</span>
		<Vida hp={hero.hp} max={hero.max} small />
		<span class="low"><Brasas n={hero.brasa} max={hero.max_brasa} sparks={hero.sparks} size={12} /><Estados list={hero.status} size={12} /></span>
	</button>
	{#each jogo.floats.filter((f) => f.key === heroKey(hero.id)) as f (f.id)}<span class="nv-float {f.tone}">{f.text}</span>{/each}
</div>

<style>
	.wrap {
		position: relative;
		min-width: 0;
	}
	.card {
		width: 100%;
		height: 100%;
		min-height: 74px;
		display: flex;
		flex-direction: column;
		gap: 4px;
		padding: 6px 7px;
		text-align: left;
		border: 1px solid var(--nv-line);
		border-radius: 12px;
		background: #fffaf0;
	}
	.card.on {
		border-color: var(--nv-ember);
		box-shadow: 0 0 0 1.5px var(--nv-ember);
	}
	.card.done {
		background: #e9e2d3;
	}
	.head {
		display: flex;
		align-items: center;
		gap: 7px;
		min-width: 0;
	}
	.name {
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	b {
		font: 600 16px/1.05 var(--nv-serif);
	}
	small {
		display: flex;
		align-items: center;
		gap: 2px;
		font-size: 11.5px;
		color: var(--nv-ink-2);
		white-space: nowrap;
		overflow: hidden;
	}
	.low {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 2px;
		min-height: 14px;
	}
</style>
