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
		if (v.phase === 'combate') return jogo.hero(v.fight?.acting)?.roll ? jogo.hero(v.fight?.acting) : undefined;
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
	const answer = (slots: number[]) => waiting && jogo.act({ type: 'reignite', hero: waiting.id, slots });
</script>

{#if live || (waiting && roll)}
	{@const id = live?.hero ?? waiting?.id ?? ''}
	<div class="veil" class:docked class:live={!!live} in:fade={{ duration: ms(130) }}>
		<div class="card" class:perfect={live?.perfect && live.shown === live.slots.length} role={roll && mine && !live ? 'dialog' : 'status'} aria-modal={roll && mine && !live ? 'true' : undefined} aria-label="Rolagem de {heroName(id)}" {@attach roll && mine && !live ? hold : undefined} in:fly={{ y: 16, duration: ms(180) }}>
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
					<strong class:good={!roll.need || hits >= roll.need}>{hits === roll.slots.length && roll.kind === 'habilidade' ? 'Perfeito: ' : ''}{worth}</strong>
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
		background: rgba(244, 237, 224, 0.42);
	}
	.docked {
		inset: auto 0 0;
		/* A part of the panel: the menu and the sheets open over it. */
		z-index: 2;
		min-height: 100%;
		place-items: stretch;
		padding: 0;
		background: var(--nv-paper);
	}
	.docked .card {
		max-width: 460px;
		justify-self: center;
		justify-content: center;
		gap: 6px;
		padding: 6px 14px calc(8px + var(--safe-bottom));
		border: 0;
		border-radius: 0;
		box-shadow: none;
	}
	.docked .card.perfect {
		box-shadow: none;
	}
	.docked .note {
		min-height: 20px;
		line-height: 20px;
	}
	/* The panel is as tall as the actions were: the heroes' lives stay in sight above it. */
	@media (max-height: 620px) {
		.docked .hint:not(.why) {
			display: none;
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
		font-size: 21px;
		color: var(--nv-bronze-ink, #7a5a24);
	}
	.card {
		width: 100%;
		max-width: 360px;
		display: flex;
		flex-direction: column;
		gap: 14px;
		padding: 16px;
		border-radius: 18px;
		border: 1.5px solid var(--nv-ink);
		background: var(--nv-paper);
		box-shadow: 0 10px 34px rgba(40, 38, 48, 0.28);
		outline: none;
	}
	.card.perfect {
		border-color: var(--nv-bronze);
		box-shadow:
			0 0 0 4px rgba(176, 141, 87, 0.35),
			0 10px 34px rgba(40, 38, 48, 0.28);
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
		font: 600 20px/1.1 var(--nv-serif);
	}
	.who small,
	.hint {
		color: var(--nv-ink-2);
		font-size: 13px;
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
	.good {
		color: #35634d;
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
