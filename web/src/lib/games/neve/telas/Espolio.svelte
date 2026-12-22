<script lang="ts">
	// What a fight left. Each piece can go straight on somebody, or into the bag; whatever is
	// left on the ground goes into the bag when the company moves on.
	import Glifo from '../art/Glifo.svelte';
	import Item from '../art/Item.svelte';
	import { heroName, item } from '../dados';
	import { useJogo } from '../jogo.svelte';
	import CartaoItem from '../partes/CartaoItem.svelte';
	import Vida from '../partes/Vida.svelte';
	import Retrato from '../art/Retrato.svelte';

	const jogo = useJogo();
	const v = $derived(jogo.v);
	const l = $derived(v.loot!);
	const taken = $derived(l.items.some((i) => i.by));
	const left = $derived(l.items.filter((i) => !i.by).length);
	const room = $derived(Math.max(0, v.bag_size - v.bag.length));
	const over = $derived(!l.one && left > room);
	// Each one dresses their own heroes; the host, anyone's.
	const dressed = $derived(v.heroes.filter((h) => jogo.host || h.owner === jogo.me));
	const wearable = (id: string) => ['arma', 'traje', 'acessorio'].includes(item(id).kind);
	let dress = $state(-1);
	let bag = $state(false);

	const take = async (index: number, hero?: string, option?: string) => {
		if (await jogo.act({ type: 'take', index, hero, option })) dress = -1;
	};
</script>

<div class="loot">
	<div class="scroll">
		<h2>{l.title}</h2>
		<p class="sum"><span><Glifo nome="ouro" size={18} />+{l.gold} de ouro</span><span>+{l.xp} de experiência para cada um</span></p>
		<div class="company">{#each v.heroes as h (h.id)}<span><Retrato id={h.id} size={30} /><Vida hp={h.hp} max={h.max} small label="Vida de {heroName(h.id)}" /></span>{/each}</div>
		{#each l.notes ?? [] as n, i (i)}<p class="note">{n}</p>{/each}
		{#if l.one && !taken}<p><b>Escolham um para levar.</b></p>{/if}
		{#if !l.items.length}<p class="nv-muted">Nada além do ouro desta vez.</p>{/if}
		{#each l.items as it, i (i)}
			<div class="nv-card" class:gone={!!it.by || (l.one && taken)}>
				<CartaoItem id={it.item} />
				{#if it.by}<p class="nv-muted">{it.by === 'alforje' ? 'No alforje.' : `Com ${heroName(it.by)}.`}</p>
				{:else if !(l.one && taken)}
					{#if dress === i}
						<div class="acts">
							{#each dressed as h (h.id)}
								{#if item(it.item).kind === 'acessorio'}
									{#each [0, 1] as n (n)}<button class="nv-btn small" disabled={jogo.locked} onclick={() => take(i, h.id, n ? '1' : undefined)}>{heroName(h.id)}<small>{h.trinkets[n] ? `troca ${item(h.trinkets[n]).name}` : 'lugar vazio'}</small></button>{/each}
								{:else}
									{@const old = item(it.item).kind === 'arma' ? h.weapon : h.outfit}
									<button class="nv-btn small" disabled={jogo.locked} onclick={() => take(i, h.id)}>{heroName(h.id)}<small>{old ? `troca ${item(old).name}` : 'lugar vazio'}</small></button>
								{/if}
							{/each}
						</div>
						<button class="nv-link" onclick={() => (dress = -1)}>Cancelar</button>
					{:else}
						<div class="two">
							{#if wearable(it.item) && dressed.length}<button class="nv-btn small" disabled={jogo.locked} onclick={() => (dress = i)}>Equipar em…</button>{/if}
							<button class="nv-btn small" disabled={jogo.locked || room < 1} onclick={() => take(i)}>{room < 1 ? 'Alforje cheio' : 'Guardar'}</button>
						</div>
					{/if}
				{/if}
			</div>
		{/each}
		{#if room < 3 || bag}
			<button class="nv-link" onclick={() => (bag = !bag)}>Alforje: {v.bag.length} de {v.bag_size}. {bag ? 'Fechar' : 'Largar algo'}</button>
			{#if bag}
				{#each v.bag as id, i (id + i)}
					{#if item(id).rarity !== 'reliquia' && item(id).kind !== 'carga'}
						<div class="nv-row"><Item id={id} size={24} /><span class="grow"><b>{item(id).name}</b></span><button class="nv-btn small" disabled={jogo.locked} onclick={() => jogo.act({ type: 'drop', item: id })}>Largar</button></div>
					{/if}
				{/each}
			{/if}
		{/if}
	</div>
	<footer>
		{#if over}<p class="nv-muted">Não cabe tudo: {left - room === 1 ? '1 item fica' : `${left - room} itens ficam`} para trás.</p>{/if}
		<button class="nv-btn main" disabled={jogo.locked || (l.one && !taken && l.items.length > 0)} onclick={() => jogo.act({ type: 'move_on' })}>{over ? 'Seguir viagem assim mesmo' : 'Seguir viagem'}</button>
	</footer>
</div>

<style>
	.loot {
		flex: 1;
		min-height: 0;
		display: flex;
		flex-direction: column;
		width: 100%;
		max-width: 560px;
		margin: 0 auto;
	}
	.scroll {
		flex: 1;
		min-height: 0;
		overflow-y: auto;
		padding: 8px 16px 16px;
		display: flex;
		flex-direction: column;
		gap: 12px;
	}
	h2 {
		margin: 0;
		font: 600 28px/1.1 var(--nv-serif);
	}
	p {
		margin: 0;
	}
	.sum {
		display: flex;
		flex-wrap: wrap;
		gap: 4px 16px;
		font-weight: 600;
	}
	.sum span {
		display: inline-flex;
		align-items: center;
		gap: 5px;
	}
	.company {
		display: grid;
		grid-template-columns: repeat(3, 1fr);
		gap: 10px;
	}
	.company span {
		display: flex;
		align-items: center;
		gap: 7px;
	}
	.company :global(.vida) {
		flex: 1;
	}
	.note {
		padding-left: 12px;
		border-left: 2px solid var(--nv-bronze);
		font-size: 14.5px;
		line-height: 1.4;
	}
	.gone {
		opacity: 0.6;
	}
	.two {
		display: flex;
		gap: 8px;
	}
	.two > * {
		flex: 1;
	}
	.acts {
		display: grid;
		grid-template-columns: repeat(auto-fit, minmax(110px, 1fr));
		gap: 8px;
	}
	footer {
		padding: 10px 16px calc(12px + var(--safe-bottom));
		display: flex;
		flex-direction: column;
		gap: 6px;
		text-align: center;
	}
</style>
