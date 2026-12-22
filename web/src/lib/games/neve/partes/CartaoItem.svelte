<script lang="ts">
	// What an item is and does, in full: its frame says how rare it is, and so do the words.
	import Glifo from '../art/Glifo.svelte';
	import { attrs, bonuses, glyphOf, item, kindName, rarityName } from '../dados';

	let { id, slim = false }: { id: string; slim?: boolean } = $props();
	const it = $derived(item(id));
	const extra = $derived(bonuses(it));
</script>

<div class="item" class:slim>
	<span class="frame {it.rarity}" aria-hidden="true"><Glifo nome={glyphOf(id)} size={slim ? 24 : 30} /></span>
	<div class="txt">
		<b>{it.name}</b>
		<small>{kindName[it.kind]} · {rarityName[it.rarity]}{it.uses !== undefined ? ` · ${attrs[it.uses]}` : ''}{it.far ? ' · alcança quem voa' : ''}</small>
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
		font: 600 18px/1.15 var(--nv-serif);
	}
	small,
	.where {
		color: var(--nv-ink-2);
		font-size: 12.5px;
	}
	p {
		margin: 0;
		font-size: 14px;
		line-height: 1.35;
	}
	.frame {
		flex: none;
		width: 48px;
		height: 48px;
		display: grid;
		place-items: center;
		border-radius: 10px;
		background: #fffaf0;
		border: 1px solid var(--nv-ink-2);
	}
	.slim .frame {
		width: 40px;
		height: 40px;
	}
	.frame.bom {
		border: 3px double var(--nv-ink);
	}
	.frame.raro {
		border: 4px double #4d6f8f;
		background: #edf2f4;
	}
	.frame.reliquia {
		border: 3px solid var(--nv-bronze);
		background: #f7ecd2;
	}
</style>
