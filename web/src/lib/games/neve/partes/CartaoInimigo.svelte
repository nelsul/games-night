<script lang="ts">
	// A creature's label, over its head on the stage (Palco.svelte places it): what it is about to
	// do, to whom and for how much; its name and life; and what it carries, wearing out. Touching
	// it chooses the creature, as touching the creature does.
	import Glifo from '../art/Glifo.svelte';
	import Item from '../art/Item.svelte';
	import Retrato from '../art/Retrato.svelte';
	import { heroName, item, statusDef } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import type { Foe } from '../types';
	import Estados from './Estados.svelte';
	import Pecas from './Pecas.svelte';
	import Slots from './Slots.svelte';
	import Vida from './Vida.svelte';

	let { foe, aimed, open, out = '', brief = false, toll = null, onpick, onlook }: { foe: Foe; /** Many of them in little room: only what it means to do and its life. */ brief?: boolean; /** What the blow being chosen could take from it. */ toll?: { text: string; most: number; fells: boolean } | null; aimed: boolean; /** It can be chosen now. */ open: boolean; /** Why it can't be reached with what is being chosen. */ out?: string; onpick: () => void; /** The mouse is over it, or left. */ onlook?: (over: boolean) => void } = $props();
	const jogo = useJogo();
	/** "Espantalho Torto 2" is "Espantalho 2" where there is no room. */
	const short = $derived.by(() => {
		const [name, n] = [foe.name.replace(/ \d+$/, ''), / (\d+)$/.exec(foe.name)?.[1]];
		return `${name.replace(/^[OA] (Grande )?/, '').split(/,| |-d[eo]-/)[0]}${n ? ` ${n}` : ''}`;
	});
	const gone = $derived(foe.hp <= 0 || !!foe.fled);
	const acting = $derived(jogo.act_?.foe === foe.id ? jogo.act_ : null);
	const intent = $derived(foe.intent);
	/** Why it can't be reached, in a word. */
	const NEAR: Record<string, string> = { 'fileira de trás': 'atrás', voando: 'no ar', 'você está atrás': 'longe' };
	const icon = { golpe: 'lutar', todos: 'todos', estado: 'magia', espera: 'esperar' } as const;
	const things = $derived([foe.weapon, foe.shield, foe.outfit]);
	const belly = $derived(foe.belly ? item(foe.belly.item).name : '');
	const who = $derived(!intent ? '' : intent.kind === 'todos' ? 'em todos' : intent.target ? `em ${heroName(intent.target)}` : '');
	const said = $derived(
		[
			`${foe.name}, ${foe.hp} de ${foe.max} de vida, ${foe.row === 'tras' ? 'na fileira de trás' : 'na frente'}`,
			...foe.status.map((s) => statusDef(s.id).name),
			belly && !gone ? `engoliu ${belly}` : '',
			intent && !gone ? `${intent.next ? 'na próxima rodada ' : ''}vai usar ${intent.name} ${who}${intent.max ? `, até ${intent.max} de dano` : ''}${intent.far ? ', alcança as duas fileiras' : ''}` : '',
			out ? `fora de alcance: ${out}` : '',
			toll ? `este golpe pode tirar ${toll.text.slice(1)}${toll.fells ? ', e derrubar' : ''}` : '',
			aimed ? 'escolhido; tocar de novo abre a ficha' : open ? 'escolher como alvo' : 'abrir a ficha'
		]
			.filter(Boolean)
			.join('. ')
	);
</script>

<button class="foe" class:brief class:gone class:open class:aimed class:off={!!out} onclick={onpick} onpointerenter={(e) => e.pointerType === 'mouse' && onlook?.(true)} onpointerleave={() => onlook?.(false)} disabled={gone} aria-label={said}>
	{#if acting}
		<span class="intent hot"><b>{acting.text}</b>{#if acting.slots.length}<Slots slots={acting.slots} shown={acting.shown} size={12} />{/if}</span>
	{:else if intent && !gone}
		<span class="intent {intent.kind}" class:later={intent.next}>
			{#if intent.next}<i>depois</i>{/if}
			<Glifo nome={icon[intent.kind]} size={14} />
			{#if intent.max}<b class="n">{intent.max}</b>{:else}<b class="what">{intent.name}</b>{/if}
			{#if intent.kind === 'todos'}<small>todos</small>
			{:else if intent.target}<span class="to"><Retrato id={intent.target} size={17} ring="#8a6533" /></span>{/if}
			{#if intent.far && intent.kind !== 'todos' && !(brief && !intent.max)}<span class="far"><Glifo nome="mira" size={12} /></span>{/if}
		</span>
	{/if}
	<span class="plate">
		{#if !brief}<span class="name">{foe.name}</span>{/if}
		<span class="name short">{short}</span>
		<Vida hp={foe.hp} max={foe.max} foe small cut={toll?.most ?? 0} />
		{#if toll}<span class="toll">{toll.text}{#if toll.fells && !brief}<small>pode derrubar</small>{/if}</span>{/if}
		{#if belly && !gone}<span class="belly"><Item id={foe.belly!.item} size={13} />{brief ? '' : 'na barriga'}</span>{/if}
		{#if out}<span class="why">{brief ? (NEAR[out] ?? out) : out}</span>{/if}
		{#if (!brief && !out && things.some(Boolean)) || foe.status.length}<span class="row">{#if !brief && !out}<Pecas {things} size={17} />{/if}<Estados list={foe.status} size={brief ? 11 : 12} max={brief ? 2 : 3} /></span>{/if}
	</span>
</button>

<style>
	.foe {
		position: relative;
		/* As wide as whatever is widest, so nobody's label covers another's. */
		width: max-content;
		display: flex;
		flex-direction: column;
		align-items: center;
		padding: 0;
		border: 0;
		background: none;
	}
	/* A finger's room around it, however small it looks. */
	.foe::before {
		content: '';
		position: absolute;
		left: 50%;
		top: 50%;
		width: max(100%, 52px);
		height: max(100%, 48px);
		transform: translate(-50%, -50%);
	}
	.intent {
		position: relative;
		z-index: 1;
		max-width: 124px;
		display: inline-flex;
		align-items: center;
		justify-content: center;
		gap: 4px;
		min-height: 22px;
		margin-bottom: -3px;
		padding: 1px 7px;
		border: 1.5px solid #8a6533;
		border-radius: 11px;
		background: #f7efdd url(/games/neve/ui/pergaminho.webp) 0 0 / 300px;
		box-shadow: 0 2px 5px rgba(20, 12, 9, 0.45);
		color: #3b3a45;
		font-size: 13.5px;
		line-height: 1;
		white-space: nowrap;
	}
	.intent b {
		overflow: hidden;
		text-overflow: ellipsis;
	}
	.intent .n {
		font: 800 17px/1 var(--sans);
		color: #942f25;
	}
	.intent small {
		font-size: 12.5px;
		font-weight: 700;
	}
	.intent.espera {
		color: #5a5966;
	}
	/* For the next round: it has already acted in this one. */
	.later {
		min-height: 19px;
		border-style: dashed;
		background: rgba(226, 214, 190, 0.86);
		box-shadow: none;
		opacity: 0.82;
	}
	.later i {
		font-size: 11.5px;
		font-style: normal;
		font-weight: 600;
		color: #6a5d50;
	}
	.later .n {
		font-size: 14px;
		color: #6d4a42;
	}
	.hot {
		flex-direction: column;
		gap: 2px;
		border-color: #8a3d35;
		border-radius: 8px;
		box-shadow: 0 0 0 1.5px #c04a37, 0 0 12px 2px rgba(236, 100, 76, 0.6);
	}
	.to :global(.retrato) {
		box-shadow: 0 0 0 1.5px #8a6533;
	}
	.brief {
		--wide: 66px;
	}
	.brief .plate {
		padding: 3px;
	}
	.brief .plate::after {
		border-width: 4px;
		border-bottom: 0;
	}
	/* Its name, for a mouse that asks. */
	.brief:hover .short {
		display: block;
	}
	.toll {
		display: flex;
		align-items: baseline;
		justify-content: center;
		flex-wrap: wrap;
		gap: 1px 5px;
		white-space: nowrap;
		font: 800 15px/1 var(--sans);
		font-variant-numeric: tabular-nums;
		color: #ffd2b8;
	}
	.toll small {
		font: 700 11.5px/1 var(--sans);
		color: #ffe3a6;
	}
	.brief .toll {
		font-size: 13px;
	}
	.far {
		display: inline-flex;
		color: #3b5a7a;
	}
	.plate {
		position: relative;
		width: var(--wide, 92px);
		display: flex;
		flex-direction: column;
		gap: 2px;
		padding: 4px 5px 4px;
		border-radius: 6px;
		background: linear-gradient(rgba(62, 45, 37, 0.93), rgba(35, 25, 21, 0.93));
		border: 1.5px solid #8a6533;
		box-shadow: inset 0 0 0 1px #1a100c, 0 3px 6px rgba(20, 12, 9, 0.45);
		color: #f6e9cd;
	}
	/* It points at whom it is about. */
	.plate::after {
		content: '';
		position: absolute;
		left: 50%;
		top: 100%;
		border: 5px solid transparent;
		border-top-color: #8a6533;
		border-bottom: 0;
		transform: translateX(-50%);
	}
	.name {
		font-size: 13.5px;
		font-weight: 700;
		line-height: 1.05;
		text-align: center;
		text-shadow: 0 1.5px 0 #140c09;
		text-wrap: balance;
	}
	.short {
		display: none;
	}
	.row {
		display: flex;
		align-items: center;
		justify-content: center;
		flex-wrap: wrap;
		gap: 2px 5px;
	}
	.belly {
		display: inline-flex;
		align-items: center;
		gap: 3px;
		font-size: 11.5px;
		line-height: 1.1;
		color: #ffd9a0;
	}
	.why {
		font-size: 12px;
		font-weight: 600;
		line-height: 1.1;
		text-align: center;
		color: #ffc3a8;
	}
	.open .plate {
		border-color: #f0a35e;
	}
	.aimed .plate {
		border-color: #ffe3a6;
		background: linear-gradient(#a9582a, #6a3414);
		box-shadow: 0 0 0 1.5px #a8501f, 0 0 12px 2px rgba(255, 190, 96, 0.65);
	}
	.aimed .plate::after {
		border-top-color: #ffe3a6;
	}
	.off .plate {
		background: rgba(66, 58, 54, 0.9);
		border-color: #6d6157;
	}
	.off .name,
	.off .intent {
		opacity: 0.75;
	}
	@media (hover: hover) and (pointer: fine) {
		.open:hover .plate {
			border-color: #ffe3a6;
		}
	}
	@media (min-width: 900px) {
		.foe {
			--wide: 122px;
		}
		.intent {
			max-width: 160px;
		}
		.name {
			font-size: 15.5px;
		}
		.intent {
			font-size: 15px;
			min-height: 25px;
		}
		.intent .n {
			font-size: 19px;
		}
	}
	/* A low stage: a short name for each, and little else. */
	@media (max-height: 620px) {
		.foe {
			--wide: 84px;
		}
		.brief {
			--wide: 62px;
		}
		.name {
			display: none;
		}
		.name.short {
			display: block;
			overflow: hidden;
			text-overflow: ellipsis;
			white-space: nowrap;
			font-size: 12.5px;
			line-height: 1;
		}
		.plate,
		.brief .plate {
			padding: 2px 3px 3px;
		}
		.why {
			font-size: 11.5px;
		}
		.brief .what {
			display: none;
		}
		.toll small {
			display: none;
		}
		.intent {
			min-height: 19px;
			padding: 0 5px;
			font-size: 12px;
		}
		.intent .n {
			font-size: 15px;
		}
	}
</style>
