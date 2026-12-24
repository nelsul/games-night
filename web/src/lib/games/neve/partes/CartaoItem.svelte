<script lang="ts">
	// What an item is and does, in full: its frame says how rare it is, and so do the words.
	import Item from '../art/Item.svelte';
	import { attrs, bonuses, item, kindName, rarityName, typeName, typeRule } from '../dados';
	import type { Thing } from '../types';
	import Desgaste from './Desgaste.svelte';

	/** `thing` is the very one, with its wear; without it, one of its kind, new. */
	let { id, thing, slim = false }: { id: string; thing?: Thing; slim?: boolean } = $props();
	const it = $derived(item(id));
	const extra = $derived(bonuses(it));
	/** What it is, in a line: type and hands, or how heavy. */
	const what = $derived(
		[
			it.type ? typeName[it.type] : it.weight ? `Traje ${{ leve: 'leve', media: 'médio', pesada: 'pesado' }[it.weight]}` : kindName[it.kind],
			it.kind === 'arma' ? (it.hands === 2 ? 'duas mãos' : 'uma mão') : '',
			rarityName[it.rarity],
			it.uses !== undefined ? attrs[it.uses] : ''
		]
			.filter(Boolean)
			.join(' · ')
	);
</script>

<div class="item" class:slim>
	<span class="frame {it.rarity}" aria-hidden="true"><Item id={id} size={slim ? 24 : 30} /></span>
	<div class="txt">
		<b>{it.name}</b>
		<small>{what}</small>
		{#if thing}<Desgaste {thing} words />{:else if it.dur}<small>Aguenta {it.dur} usos</small>{/if}
		{#if it.type && typeRule[it.type]}<small class="rule">{typeRule[it.type]}</small>{/if}
		{#each it.abilities ?? [] as a (a.name)}
			<p>
				<strong>{a.name}</strong>
				{a.power ? `${a.power} de dano${a.magic ? ' mágico' : ''}` : a.heal ? `cura ${a.heal}` : ''}{a.power || a.heal ? ', ' : ''}{a.slots} slot{a.slots > 1 ? 's' : ''}{a.all ? ', todos' : ''}{a.mod ? `, ${a.mod > 0 ? '+' : '−'}${Math.abs(a.mod)}%` : ''}{a.text ? `. ${a.text}` : ''}
			</p>
		{/each}
		{#if extra.length}<p>{extra.join(' · ')}</p>{/if}
		{#if it.text}<p>{it.text}</p>{/if}
		{#if it.where}<p class="where">{it.where === 'combate' ? 'Só em combate.' : 'Só fora de combate.'}</p>{/if}
	</div>
</div>

<style>
	.item {
		display: flex;
		gap: 12px;
		align-items: flex-start;
		min-width: 0;
	}
	.txt {
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 2px;
		text-align: left;
	}
	b {
		font: 700 20px/1.1 var(--nv-serif);
	}
	small.rule {
		font-weight: 700;
		color: var(--nv-ember);
	}
	small,
	.where {
		color: var(--nv-ink-2);
		font-size: 14.5px;
	}
	p {
		margin: 0;
		font-size: 16px;
		line-height: 1.35;
	}
	.frame {
		flex: none;
		width: 48px;
		height: 48px;
		display: grid;
		place-items: center;
		border-radius: 7px;
		border: 2px solid #a8813f;
		background: radial-gradient(circle at 50% 35%, #fffaf0, #e2d0a8);
		box-shadow: inset 0 0 0 1.5px rgba(43, 31, 26, 0.55), 0 2px 0 rgba(120, 88, 44, 0.5);
	}
	.slim .frame {
		width: 40px;
		height: 40px;
	}
	.frame.bom {
		border: 3px solid #6f8f6a;
	}
	.frame.raro {
		border: 3px solid #4d7fb0;
		background: radial-gradient(circle at 50% 35%, #fff, #bcd3e6);
	}
	.frame.reliquia {
		border: 3px solid #d9942a;
		background: radial-gradient(circle at 50% 35%, #fff6d8, #f0c566);
	}
	.frame.lendaria {
		border: 3px solid #8b3fb0;
		background: radial-gradient(circle at 50% 35%, #fff0c9, #e3b34f 55%, #b98ad0);
	}
</style>
