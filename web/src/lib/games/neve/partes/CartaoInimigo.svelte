<script lang="ts">
	// A creature's card, over the field: what it is about to do, its name and its life. The
	// creature itself stands on the ground (Palco.svelte).
	import Glifo from '../art/Glifo.svelte';
	import { heroName, statusDef } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import type { Foe } from '../types';
	import Estados from './Estados.svelte';
	import Slots from './Slots.svelte';
	import Vida from './Vida.svelte';

	let { foe, aimed, open, out, alone, onpick }: { foe: Foe; aimed: boolean; open: boolean; out: boolean; /** The only one there: its words have the whole width. */ alone: boolean; onpick: () => void } = $props();
	const jogo = useJogo();
	const gone = $derived(foe.hp <= 0 || !!foe.fled);
	const acting = $derived(jogo.act_?.foe === foe.id ? jogo.act_ : null);
	const intent = $derived(foe.intent);
	const acted = $derived.by(() => {
		const f = jogo.v.fight;
		const turn = f?.order.findIndex((o) => o.foe === foe.id) ?? -1;
		return !gone && turn >= 0 && turn < (f?.at ?? 0);
	});
	const icon = { golpe: 'lutar', todos: 'todos', estado: 'magia', espera: 'esperar' } as const;
	const who = $derived(!intent ? '' : intent.kind === 'todos' ? 'em todos' : intent.target ? `em ${heroName(intent.target)}` : '');
</script>

<button class="foe" class:alone class:gone class:open class:aimed class:out onclick={onpick} disabled={gone} aria-label="{foe.name}, {foe.hp} de {foe.max} de vida{foe.status.map((s) => `, ${statusDef(s.id).name}`).join('')}{intent ? `. Vai usar ${intent.name} ${who}${intent.max ? `, até ${intent.max} de dano` : ''}` : ''}{aimed ? '. Escolhido; tocar de novo abre a ficha' : open ? '. Escolher como alvo' : '. Abrir a ficha'}">
	<span class="intent" class:hot={!!acting}>
		{#if acting}
			<b>{acting.text}</b>
			{#if acting.slots.length}<Slots slots={acting.slots} shown={acting.shown} size={13} />{/if}
		{:else if intent && !gone}
			<span class="what"><Glifo nome={icon[intent.kind]} size={13} /><b>{intent.name}</b></span>
			<small>{who}{intent.max ? ` até ${intent.max}` : ''}{!who && !intent.max ? (intent.text ?? '') : ''}</small>
		{:else if acted}<small>já agiu</small>{/if}
	</span>
	<span class="plate">
		<span class="name" class:long={foe.name.length > 14}><span>{foe.name}</span>{#if foe.aloft}<small>voa</small>{/if}</span>
		<Vida hp={foe.hp} max={foe.max} foe small />
		<span class="st"><Estados list={foe.status} size={13} /></span>
	</span>
</button>

<style>
	.foe {
		position: relative;
		flex: 1 1 0;
		min-width: 0;
		max-width: 190px;
		display: flex;
		flex-direction: column;
		align-items: center;
		gap: 3px;
		padding: 0;
		border: 0;
		background: none;
		border-radius: 12px;
		transition: opacity 0.4s;
	}
	.alone {
		flex: 0 1 auto;
		max-width: 100%;
		align-items: flex-end;
	}
	.alone .plate {
		width: 190px;
	}
	.gone {
		opacity: 0;
		pointer-events: none;
		/* The life is seen to end before the card goes. */
		transition-delay: 0.38s;
	}
	.intent {
		z-index: 1;
		/* As tall as any of the things it says: what is under it never moves. */
		min-height: 36px;
		max-width: 100%;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 1px;
		padding: 2px 7px;
		border: 1px solid transparent;
		border-radius: 9px;
		font-size: 12px;
		line-height: 1.15;
		text-align: center;
	}
	.intent:not(:empty) {
		background: rgba(244, 237, 224, 0.94);
		border-color: rgba(59, 58, 69, 0.4);
	}
	.intent.hot {
		border-color: #8a3d35;
		box-shadow: 0 0 0 1px #8a3d35;
	}
	.what {
		display: inline-flex;
		align-items: center;
		gap: 3px;
	}
	.intent small {
		max-width: 100%;
		font-size: 12px;
		color: #5a5966;
		white-space: nowrap;
		overflow: hidden;
		text-overflow: ellipsis;
		/* The feet of its letters aren't cut. */
		padding-bottom: 2px;
		margin-bottom: -2px;
	}
	.plate {
		position: relative;
		width: 100%;
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 4px 5px;
		border-radius: 9px;
		background: rgba(244, 237, 224, 0.92);
		border: 1.5px solid transparent;
	}
	.name {
		display: flex;
		align-items: baseline;
		justify-content: center;
		gap: 4px;
		font-size: 12px;
		font-weight: 600;
		line-height: 1.1;
		text-wrap: balance;
	}
	.name small {
		flex: none;
		font-weight: 500;
		color: #5a5966;
	}
	/* Under the card, so a new state never moves the field. */
	.st {
		position: absolute;
		top: calc(100% + 2px);
		inset-inline: 0;
		display: flex;
		justify-content: center;
	}
	.open .plate {
		border-color: rgba(168, 80, 31, 0.45);
		border-style: dashed;
	}
	.aimed .plate {
		border-color: #a8501f;
		border-style: solid;
		background: #fff3df;
	}
	.out .plate {
		background: rgba(228, 220, 203, 0.92);
	}
	/* Little room: what it means to do and who it is share one card. */
	@media (max-height: 620px) {
		.foe {
			gap: 0;
			border-radius: 10px;
			background: rgba(244, 237, 224, 0.93);
			box-shadow: 0 0 0 1px rgba(59, 58, 69, 0.3);
		}
		.alone {
			width: 268px;
			align-items: center;
		}
		.alone .plate {
			width: 100%;
		}
		.foe.aimed {
			background: #fff3df;
			box-shadow: 0 0 0 1.5px #a8501f;
		}
		.intent {
			min-height: 33px;
			padding: 2px 2px 0;
		}
		.foe .intent,
		.foe .plate {
			border-color: transparent;
			background: none;
			box-shadow: none;
		}
		.intent.hot b {
			color: #8a3d35;
		}
		.plate {
			padding-block: 0 3px;
		}
		/* A long name keeps to its line: another one would come out of the stage. */
		.name {
			width: 100%;
			line-height: 1.3;
			white-space: nowrap;
		}
		.name.long {
			font-size: 11px;
			line-height: 1.42;
			letter-spacing: -0.015em;
		}
		.name.long small {
			font-size: 10px;
			margin-left: -2px;
		}
		.name span {
			min-width: 0;
			overflow: hidden;
			text-overflow: ellipsis;
		}
	}
	@media (min-width: 900px) {
		.foe:not(.alone) {
			max-width: 240px;
		}
		.intent,
		.intent small,
		.name {
			font-size: 13.5px;
		}
	}
	@media (prefers-reduced-motion: reduce) {
		.foe,
		.foe :global(*) {
			animation: none !important;
			transition: none;
		}
	}
</style>
