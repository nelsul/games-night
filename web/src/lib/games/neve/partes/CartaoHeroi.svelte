<script lang="ts">
	// A hero of the company on the road's bottom bar: life, Brasas, steps, and what they are up to.
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { heroName, statusDef } from '../dados';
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
	const slept = $derived(hero.rested === 'inn' ? 'na cama' : hero.rested === 'vigil' ? 'em vigília' : 'acampou');
	const label = $derived(
		[
			heroName(hero.id),
			jogo.person(hero.owner),
			hero.done ? slept : doing || (hero.steps === 1 ? '1 passo' : `${hero.steps} passos`),
			`${hero.hp} de ${hero.max} de vida`,
			`${hero.brasa} de ${hero.max_brasa} Brasas`,
			...hero.status.map((s) => statusDef(s.id).name)
		].join(', ')
	);
</script>

<div class="wrap">
	<button class="card" class:on class:done={hero.done} onclick={onpick} aria-pressed={on} aria-label={label}>
		<span class="head">
			<Retrato id={hero.id} size={30} ring={mine ? '#a8501f' : '#3b5a7a'} />
			<span class="name"><b>{heroName(hero.id)}</b>
				<small>{#if hero.done}<Glifo nome="lua" size={12} />{slept}{:else if doing}{doing}{:else}<Glifo nome="passo" size={12} />{hero.steps} de {hero.max_steps}{/if}</small>
				{#if !mine}<small class="of">{jogo.person(hero.owner)}</small>{/if}</span>
		</span>
		<Vida hp={hero.hp} max={hero.max} small />
		<span class="low"><Brasas n={hero.brasa} max={hero.max_brasa} sparks={hero.sparks} size={12} /></span>
		{#if hero.status.length}<span class="st"><Estados list={hero.status} size={12} max={3} /></span>{/if}
	</button>
	{#each jogo.floats.filter((f) => f.key === heroKey(hero.id)) as f (f.id)}<span class="nv-float {f.tone}">{f.text}</span>{/each}
</div>

<style>
	.wrap {
		position: relative;
		min-width: 0;
	}
	/* On the card's edge: a new state never makes it taller. */
	.st {
		position: absolute;
		top: -7px;
		right: 4px;
	}
	.of {
		display: block;
		text-overflow: ellipsis;
	}
	.card {
		position: relative;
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
		font-size: 12px;
		color: var(--nv-ink-2);
		white-space: nowrap;
		overflow: hidden;
	}
	/* "acampou" is the longest of them: on a narrow phone it goes without its moon. */
	@media (max-width: 385px) {
		.done small:not(.of) :global(svg) {
			display: none;
		}
	}
	@media (max-width: 359px) {
		.card {
			padding: 6px 5px;
		}
		.head {
			gap: 4px;
		}
		.head > :global(:first-child) {
			width: 24px;
			height: 24px;
		}
		b {
			font-size: 14.5px;
		}
		small {
			font-size: 11.5px;
		}
	}
	.low {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 2px;
		min-height: 14px;
	}
</style>
