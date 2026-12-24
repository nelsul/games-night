<script lang="ts">
	// The roll, big in the middle of the screen. The slots settle one by one; if some failed
	// and the hero has Brasa, it stops there: tap the ones to light again, or let it be. What
	// the result would be worth changes with each tap. With only one to light, there is nothing
	// to choose: the button does it, and says what it gets.
	import { fade, fly } from 'svelte/transition';
	import { dialog } from '$lib/dialog';
	import { haptic, ms } from '$lib/feel.svelte';
	import Glifo from '../art/Glifo.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { sfx } from '../audio/sfx';
	import { attrs, heroName, inName } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import type { Hero } from '../types';
	import Brasas from './Brasas.svelte';
	import PorOutro from './PorOutro.svelte';
	import Slots from './Slots.svelte';

	/** In a fight it takes the place of the actions, below, and leaves the stage in sight. */
	let { docked = false }: { docked?: boolean } = $props();
	const jogo = useJogo();

	// The hero whose roll waits for an answer: in a fight everyone watches it; on the road,
	// only whoever is playing it.
	const waiting = $derived.by((): Hero | undefined => {
		if (jogo.held) return undefined;
		const v = jogo.v;
		if (v.phase === 'combate') return [jogo.hero(v.fight?.acting), ...v.heroes].find((h) => h?.roll && v.fight?.heroes.includes(h.id));
		if (v.phase === 'encontro') return jogo.hero(v.meeting?.hero)?.roll ? jogo.hero(v.meeting?.hero) : undefined;
		// After a fight the loot comes first: a roll left on the road waits its turn.
		return v.phase === 'estrada' ? jogo.controlled.find((h) => h.roll) : undefined;
	});
	const roll = $derived(waiting?.roll);
	const live = $derived(jogo.roll);
	/** "em Salteador": who it is for, before and after the answer. */
	const at = $derived.by(() => {
		if (live) return live.at ?? '';
		const foe = roll?.target ? jogo.v.fight?.foes.find((f) => f.id === roll.target) : undefined;
		return foe ? inName(foe.name) : roll?.ally && roll.ally !== waiting?.id ? `em ${heroName(roll.ally)}` : '';
	});
	const mine = $derived(jogo.can(waiting?.id));
	let picked = $state<number[]>([]);
	// A new roll starts with nothing chosen. News about somebody else doesn't touch it.
	const which = $derived(waiting && roll ? `${waiting.id}:${roll.label}:${roll.slots.map((s) => +s.ok).join('')}` : '');
	$effect(() => {
		void which;
		picked = [];
	});
	/** Waiting for an answer, it takes the keyboard, and only an answer closes it. */
	const hold = (node: HTMLElement) => dialog(node, () => {}).destroy;

	const hits = $derived(roll ? roll.slots.filter((s) => s.ok).length + picked.length : 0);
	const worth = $derived(roll?.by_hits[hits] ?? '');
	const failed = $derived(roll ? roll.slots.filter((s) => !s.ok).length : 0);

	/** The one to light, when there is nothing to choose: a single one failed, or there is a single Brasa. */
	const only = $derived(waiting?.brasa && (failed === 1 || waiting.brasa === 1) ? roll!.slots.findIndex((s) => !s.ok) : -1);
	const lit = $derived(roll ? roll.slots.filter((s) => s.ok).length : 0);
	/** Lighting the rest again would change nothing, or nothing of what it is for. */
	const enough = $derived(roll?.enough ?? (roll && roll.by_hits[lit] === roll.by_hits[roll.slots.length] ? 'Já deu tudo certo. Não precisa gastar Brasa.' : ''));

	function pick(i: number) {
		if (!waiting || jogo.locked) return;
		if (picked.includes(i)) picked = picked.filter((p) => p !== i);
		else if (picked.length < waiting.brasa) picked = [...picked, i];
		else {
			jogo.toast(`${heroName(waiting.id)} só tem ${waiting.brasa === 1 ? '1 Brasa' : `${waiting.brasa} Brasas`}.`);
			return;
		}
		sfx.tap();
		haptic('tap');
	}
	/** What costs something is said in red. */
	const hurts = (what: string) => /^(perde|perdem|sofre|leva \d)|\bperde \d|quebra/i.test(what);
	const nothing = (what: string) => /^(0 |nada)/i.test(what);
	const answer = (slots: number[]) => waiting && jogo.act({ type: 'reignite', hero: waiting.id, slots });
</script>

{#if live || (waiting && roll)}
	{@const id = live?.hero ?? waiting?.id ?? ''}
	<div class="veil" class:nv-wood={docked} class:docked class:live={!!live} in:fade={{ duration: ms(130) }}>
		<div class="card nv-wood" class:nv-plaque={!docked} class:perfect={live?.perfect && live.shown === live.slots.length} role={roll && mine && !live ? 'dialog' : 'status'} aria-modal={roll && mine && !live ? 'true' : undefined} aria-label="Rolagem de {heroName(id)}" {@attach roll && mine && !live ? hold : undefined} in:fly={{ y: 16, duration: ms(180) }}>
			<div class="who">
				<Retrato {id} size={docked ? 34 : 40} ring="var(--nv-bronze)" />
				<div>
					<b>{live?.label ?? roll?.label}{at ? ` ${at}` : ''}</b>
					<small>{heroName(id)}{roll && !live ? ` · ${attrs[roll.attr]}` : ''} · {live?.chance ?? roll?.chance}% por slot</small>
				</div>
				{#if waiting && !live}<Brasas n={waiting.brasa} max={waiting.max_brasa} size={16} />{/if}
			</div>
			{#if live}
				<Slots slots={live.slots} shown={live.shown} size={docked ? 44 : 54} />
				<p class="note" aria-hidden="true">
					{#if live.shown < live.slots.length}&nbsp;{:else if live.perfect}<strong>Perfeito</strong>{:else}{live.slots.filter((s) => s.ok).length} de {live.slots.length}{/if}
				</p>
			{:else if roll && waiting}
				<Slots slots={roll.slots} size={docked ? 44 : 54} {picked} onpick={mine ? pick : undefined} />
				<p class="note">
					{#if roll.need}<span class="need">Precisa de {roll.need}:</span>{/if}
					<strong class:bad={hurts(worth)} class:good={!hurts(worth) && !nothing(worth) && (!roll.need || hits >= roll.need)}>{hits === roll.slots.length && roll.kind === 'habilidade' ? 'Perfeito: ' : ''}{worth}</strong>
				</p>
				{#if mine}
					<p class="hint" class:why={enough}>{enough ? enough : waiting.brasa ? 'Cada slot reaceso gasta 1 Brasa e dá certo.' : 'Sem Brasa para reacender.'}</p>
					<div class="two" class:only={only >= 0}>
						<button class="nv-btn" class:main={!!enough} disabled={jogo.locked} onclick={() => answer([])}>Ficar assim</button>
						<button class="nv-btn" class:main={!enough} disabled={jogo.locked || (!picked.length && only < 0)} onclick={() => answer(only < 0 || picked.length ? picked : [only])}>
							<Glifo nome="brasa" size={18} />{#if only >= 0}<span>Reacender<small>1 Brasa: {roll.by_hits[lit + 1]}</small></span>{:else}{picked.length ? `Reacender (${picked.length})` : enough || !waiting.brasa ? 'Reacender' : failed === 1 ? 'Toque no slot que falhou' : 'Toque nos que falharam'}{/if}
						</button>
					</div>
				{:else}
					<p class="hint">{jogo.waited(waiting.owner)} decide se gasta Brasa.</p>
					<PorOutro hero={waiting} />
				{/if}
			{/if}
		</div>
	</div>
{/if}

<style>
	.veil {
		position: absolute;
		inset: 0;
		/* Over whatever sheet asked for it. */
		z-index: 32;
		display: grid;
		place-items: center;
		padding: 16px;
		background: rgba(26, 17, 13, 0.5);
	}
	.docked {
		inset: auto 0 0;
		/* A part of the panel: the menu and the sheets open over it. */
		z-index: 2;
		min-height: 100%;
		place-items: stretch;
		padding: 0;
		background: #2b1f1a url(/games/neve/ui/madeira.webp) 0 0 / 260px;
	}
	/* On a wide screen it is the panel's own content, and makes it as tall as it needs. */
	@media (min-width: 900px) and (min-height: 560px) {
		.docked {
			position: static;
			grid-column: 1 / -1;
			min-height: 0;
			background: none;
		}
	}
	.docked .card {
		max-width: 460px;
		justify-self: center;
		justify-content: center;
		gap: 6px;
		padding: 6px 14px calc(8px + var(--safe-bottom));
		border: 0;
		border-radius: 0;
		background: none;
		box-shadow: none;
	}
	/* Side by side, there: who, the slots, the answer. */
	@media (min-width: 900px) and (min-height: 560px) {
		.docked .card {
			max-width: none;
			justify-self: stretch;
			display: grid;
			grid-template: 'who slots two' auto 'hint note two' auto / 1fr auto 1fr;
			align-items: center;
			gap: 10px 26px;
			padding: 4px 6px;
		}
		.docked .who {
			grid-area: who;
		}
		.docked .card > :global(.slots) {
			grid-area: slots;
		}
		.docked .note {
			grid-area: note;
		}
		.docked .hint {
			grid-area: hint;
			text-align: left;
		}
		.docked .two {
			grid-area: two;
		}
	}
	.docked .card.perfect {
		filter: none;
	}
	.docked .note {
		min-height: 20px;
		line-height: 20px;
	}
	/* The panel is as tall as the actions were: the heroes' lives stay in sight above it. */
	@media (max-height: 620px) {
		.docked .card {
			gap: 4px;
			padding-top: 4px;
		}
		.docked .hint {
			font-size: 14px;
			line-height: 1.1;
		}
	}
	/* A long name keeps to its line: another one would cover the heroes' lives. */
	@media (max-height: 620px) {
		.docked .who b {
			font-size: 17px;
			white-space: nowrap;
			overflow: hidden;
			text-overflow: ellipsis;
		}
	}
	.docked .perfect .note strong {
		font-size: 23px;
		color: #ffd98c;
	}
	.card {
		width: 100%;
		max-width: 360px;
		display: flex;
		flex-direction: column;
		gap: 14px;
		padding: 16px;
		outline: none;
	}
	.card.perfect {
		filter: drop-shadow(0 0 16px rgba(255, 200, 100, 0.8));
	}
	.who {
		display: flex;
		align-items: center;
		gap: 10px;
	}
	.who div {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
	}
	.who b {
		font: 700 22px/1.05 var(--nv-serif);
	}
	.who small,
	.hint {
		color: var(--nv-ink-2);
		font-size: 15px;
	}
	p {
		margin: 0;
		text-align: center;
	}
	.note {
		min-height: 24px;
		font-size: 16px;
		font-variant-numeric: tabular-nums;
	}
	.note strong {
		font-size: 17px;
	}
	.need {
		color: var(--nv-ink-2);
		font-size: 14px;
		margin-right: 6px;
	}
	.bad {
		color: #ff9c8a;
	}
	.good {
		color: var(--nv-good);
	}
	.two {
		display: grid;
		grid-template-columns: 1fr 1.25fr;
		gap: 8px;
	}
	/* It says what it gets: that takes room. */
	.two.only {
		grid-template-columns: auto 1fr;
	}
</style>
