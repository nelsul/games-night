<script lang="ts">
	// A creature on the field: what it is about to do on top, then itself, its life and name.
	import Figura from '../art/Figura.svelte';
	import Glifo from '../art/Glifo.svelte';
	import { heroName, statusDef } from '../dados';
	import { foeKey, useJogo } from '../jogo.svelte';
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

<div class="foe {jogo.fx[foeKey(foe.id)] ?? ''}" class:gone class:open class:aimed class:out>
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
		<span class="fig"><Figura tipo="inimigo" id={foe.def} height="min(100cqh, 100cqw)" /></span>
		<span class="plate">
			<span class="name">{foe.name}{#if foe.aloft}{' '}<small>(voa)</small>{/if}</span>
			<Vida hp={foe.hp} max={foe.max} foe small />
			<span class="st"><Estados list={foe.status} size={13} /></span>
		</span>
	</button>
	{#each jogo.floats.filter((f) => f.key === foeKey(foe.id)) as f (f.id)}<span class="nv-float {f.tone}">{f.text}</span>{/each}
</div>

<style>
	.foe {
		position: relative;
		flex: 1 1 0;
		min-width: 0;
		max-width: 190px;
		height: 100%;
		display: flex;
		flex-direction: column;
		align-items: center;
		transition:
			opacity 0.4s,
			transform 0.4s;
	}
	.gone {
		opacity: 0;
		transform: translateY(14px);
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
		flex: 1;
		min-height: 0;
		width: 100%;
		display: flex;
		flex-direction: column;
		align-items: center;
		padding: 0;
		border: 0;
		background: none;
		border-radius: 14px;
	}
	.fig {
		flex: 1;
		min-height: 0;
		width: 100%;
		container-type: size;
		display: flex;
		align-items: flex-end;
		justify-content: center;
		filter: drop-shadow(0 3px 0 rgba(59, 58, 69, 0.18));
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
	.st {
		min-height: 17px;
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
	.out .fig {
		opacity: 0.55;
	}
	.golpe {
		animation: lunge 0.36s ease-in-out;
	}
	.dano .fig {
		animation: nv-shake 0.4s;
	}
	.perfeito .fig {
		animation: nv-shake 0.4s;
	}
	.perfeito::after {
		content: '';
		position: absolute;
		top: 50%;
		left: 50%;
		width: 90px;
		height: 90px;
		margin: -45px;
		border-radius: 50%;
		border: 3px solid var(--nv-bronze);
		animation: ring 0.5s ease-out forwards;
	}
	@keyframes lunge {
		50% {
			transform: translateY(14px);
		}
	}
	@keyframes ring {
		from {
			transform: scale(0.3);
		}
		to {
			transform: scale(1.5);
			opacity: 0;
		}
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
