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

	let { foe, aimed, open, out, onpick }: { foe: Foe; aimed: boolean; open: boolean; out: boolean; onpick: () => void } = $props();
	const jogo = useJogo();
	const gone = $derived(foe.hp <= 0 || !!foe.fled);
	const acting = $derived(jogo.act_?.foe === foe.id ? jogo.act_ : null);
	const intent = $derived(foe.intent);
	const icon = { golpe: 'lutar', todos: 'todos', estado: 'magia', espera: 'esperar' } as const;
	const who = $derived(!intent ? '' : intent.kind === 'todos' ? 'em todos' : intent.target ? `em ${heroName(intent.target)}` : '');
</script>

<div class="foe" class:gone class:open class:aimed class:out>
	<div class="intent" class:hot={!!acting}>
		{#if acting}
			<b>{acting.text}</b>
			{#if acting.slots.length}<Slots slots={acting.slots} shown={acting.shown} size={13} />{/if}
		{:else if intent && !gone}
			<span class="what"><Glifo nome={icon[intent.kind]} size={13} /><b>{intent.name}</b></span>
			<small>{who}{intent.max ? ` até ${intent.max}` : ''}{!who && !intent.max ? (intent.text ?? '') : ''}</small>
		{/if}
	</div>
	<button class="body" onclick={onpick} disabled={gone} aria-label="{foe.name}, {foe.hp} de {foe.max} de vida{foe.status.map((s) => `, ${statusDef(s.id).name}`).join('')}{intent ? `. Vai usar ${intent.name} ${who}${intent.max ? `, até ${intent.max} de dano` : ''}` : ''}{aimed ? '. Escolhido; tocar de novo abre a ficha' : open ? '. Escolher como alvo' : '. Abrir a ficha'}">
		<span class="plate">
			<span class="name">{foe.name}{#if foe.aloft}{' '}<small>(voa)</small>{/if}</span>
			<Vida hp={foe.hp} max={foe.max} foe small />
			<span class="st"><Estados list={foe.status} size={13} /></span>
		</span>
	</button>
</div>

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
		transition: opacity 0.4s;
	}
	.gone {
		opacity: 0;
		pointer-events: none;
	}
	.intent {
		z-index: 1;
		min-height: 34px;
		max-width: 100%;
		display: flex;
		flex-direction: column;
		align-items: center;
		justify-content: center;
		gap: 1px;
		padding: 2px 7px;
		border-radius: 9px;
		font-size: 11.5px;
		line-height: 1.15;
		text-align: center;
	}
	.intent:not(:empty) {
		background: rgba(244, 237, 224, 0.92);
		border: 1px solid rgba(59, 58, 69, 0.4);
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
		font-size: 11.5px;
		color: #5a5966;
	}
	.body {
		position: relative;
		width: 100%;
		padding: 0;
		border: 0;
		background: none;
		border-radius: 14px;
	}
	.plate {
		width: 100%;
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 3px 5px;
		border-radius: 9px;
		background: rgba(244, 237, 224, 0.9);
		border: 1.5px solid transparent;
	}
	.name {
		font-size: 12px;
		font-weight: 600;
		line-height: 1.1;
		text-wrap: balance;
	}
	.name small {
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
		opacity: 0.6;
	}
	@media (min-width: 900px) {
		.foe {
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
