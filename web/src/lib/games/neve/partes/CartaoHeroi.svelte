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
	/** Whose turn it is now, and which place in the line the others have. */
	const turn = $derived(jogo.onTurn(hero.id));
	const place = $derived(jogo.v.queue.filter((id) => !jogo.hero(id)?.done).indexOf(hero.id));
	const doing = $derived(hero.roll ? 'rolando' : hero.busy ? hero.busy.name || 'ocupado' : '');
	const slept = $derived(hero.rested === 'inn' ? 'na cama' : hero.rested === 'vigil' ? 'em vigília' : hero.ambush ? 'de tocaia' : 'acampou');
	const label = $derived(
		[
			heroName(hero.id),
			jogo.person(hero.owner),
			turn ? 'é a vez' : '',
			hero.done ? slept : doing || (hero.steps === 1 ? '1 passo' : `${hero.steps} passos`),
			`${hero.hp} de ${hero.max} de vida`,
			`${hero.brasa} de ${hero.max_brasa} Brasas`,
			hero.done ? '' : hero.acted ? 'ação usada' : 'ação livre',
			...hero.status.map((s) => statusDef(s.id).name)
		]
			.filter(Boolean)
			.join(', ')
	);
</script>

<div class="wrap">
	<button class="card nv-wood" class:on class:turn class:done={hero.done} onclick={onpick} aria-pressed={on} aria-label={label}>
		<span class="head">
			<Retrato id={hero.id} size={38} ring={mine ? '#c98f45' : '#6f93b8'} twice={on} />
			<span class="name"><b>{heroName(hero.id)}</b>
				<small class="now">{#if hero.done}<Glifo nome="lua" size={12} />{slept}{:else if doing}{doing}{:else}<span class="feet">{#each Array(Math.max(hero.max_steps, hero.steps)) as _, i (i)}<i class:left={i < hero.steps}></i>{/each}<i class="act" class:left={!hero.acted}></i></span>{/if}</small>
				{#if !mine}<small class="of">{jogo.person(hero.owner)}</small>{/if}</span>
		</span>
		<Vida hp={hero.hp} max={hero.max} small />
		<span class="low"><Brasas n={hero.brasa} max={hero.max_brasa} sparks={hero.sparks} size={12} /></span>
		{#if hero.status.length}<span class="st"><Estados list={hero.status} size={12} max={3} /></span>{/if}
	</button>
	{#if turn}<span class="flag">é a vez</span>{:else if !hero.done && place > 0}<span class="flag wait">{place + 1}º</span>{/if}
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
		top: -9px;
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
		min-height: 82px;
		display: flex;
		flex-direction: column;
		justify-content: flex-end;
		gap: 5px;
		padding: 5px 8px 6px;
		text-align: left;
		border: 2px solid #8a6533;
		border-radius: 7px;
		box-shadow:
			inset 0 0 0 1.5px #1a100c,
			inset 0 1px 0 2px rgba(241, 208, 138, 0.22),
			0 4px 9px rgba(20, 12, 9, 0.5);
		transition: transform 0.18s;
	}
	/* Whoever is chosen takes a step ahead. */
	.card.on {
		transform: translateY(-6px);
		border-color: #f1d08a;
		box-shadow:
			inset 0 0 0 1.5px #1a100c,
			0 0 0 1.5px #a8501f,
			0 0 14px 2px rgba(255, 190, 96, 0.65),
			0 8px 14px rgba(20, 12, 9, 0.5);
	}
	.card.turn:not(.on) {
		border-color: #f1d08a;
	}
	/* Hanging from the card's foot: whose turn it is, and who comes after. */
	.flag {
		position: absolute;
		left: 8px;
		bottom: -7px;
		padding: 0 7px;
		border-radius: 3px;
		background: #f1d08a;
		box-shadow: 0 0 0 1.5px #20140f;
		color: #2b1f1a;
		font: 800 12.5px/15px var(--sans);
		pointer-events: none;
	}
	.flag.wait {
		background: #5a4335;
		color: #f6e9cd;
	}
	.card.done {
		filter: saturate(0.5) brightness(0.8);
	}
	.head {
		display: flex;
		align-items: center;
		gap: 8px;
		min-width: 0;
		margin: -12px -4px 0 -3px;
	}
	.name {
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding-top: 11px;
	}
	b {
		font: 700 clamp(15.5px, 4.35vw, 20px)/1 var(--nv-serif);
		white-space: nowrap;
		text-shadow: 0 1.5px 0 #140c09;
	}
	/* The steps left today, one stone each. */
	.feet {
		display: flex;
		gap: 3px;
		padding: 2px 1px;
	}
	.feet i {
		width: 8px;
		height: 8px;
		rotate: 45deg;
		border-radius: 1.5px;
		background: #20140f;
		box-shadow: 0 0 0 1px #8a6533;
	}
	.feet i.left {
		background: linear-gradient(135deg, #ffe3a6, #d9943c);
		box-shadow: 0 0 0 1px #20140f;
	}
	/* The turn's one action: round, among the square steps. */
	.feet .act {
		margin-left: 3px;
		border-radius: 50%;
	}
	.feet .act.left {
		background: radial-gradient(circle at 40% 35%, #ffd9b0, #d9622a);
	}
	small {
		display: flex;
		align-items: center;
		gap: 2px;
		font-size: 14px;
		line-height: 1.1;
		color: var(--nv-ink-2);
		white-space: nowrap;
		overflow: hidden;
	}
	/* "acampou" is the longest of them: on a narrow phone it goes without its moon. */
	@media (max-width: 399px) {
		.done small:not(.of) :global(svg) {
			display: none;
		}
	}
	@media (max-width: 359px) {
		.card {
			padding: 5px 5px 6px;
		}
		.head {
			gap: 6px;
		}
		.head > :global(:first-child) {
			width: 32px !important;
			height: 32px !important;
		}
		b {
			font-size: 16.5px;
		}
		.feet {
			gap: 1.5px;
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
