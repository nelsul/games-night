<script lang="ts">
	// A space's deed: its band, price and what it charges at each level, with the level it
	// is at now highlighted, plus who owns it and how the river and the rules change it.
	import { money, perPoint, type MatchView } from '../types';

	let { match, space, ownerName = '' }: { match: MatchView; space: number; ownerName?: string } = $props();

	const sp = $derived(match.board[space]);
	const group = $derived(sp.kind === 'prop' ? match.groups[sp.group] : null);
	const owner = $derived(match.owner[space]);
	const level = $derived(match.level[space]);
	const full = $derived(!!owner && sp.kind === 'prop' && match.board.every((b, i) => b.kind !== 'prop' || b.group !== sp.group || match.owner[i] === owner));
	const band = $derived(
		group?.color ?? (sp.kind === 'boat' ? '#8fd3e8' : sp.kind === 'inst' ? '#39d0b8' : sp.kind === 'card' ? '#7aa7ff' : '#f2c230')
	);
	const kindName: Record<string, string> = {
		boat: 'Transporte',
		inst: 'Instituto de tecnologia',
		card: 'Carta',
		tax: 'Imposto',
		start: 'Largada',
		jail: 'Djalma Batista',
		pot: 'Fundo do Igarapé',
		gojail: 'Ônibus errado',
		zf: 'Zona Franca'
	};
	const about: Record<string, string> = {
		start: 'Quem passa ou para aqui recebe R$ 200 mil (R$ 300 mil se estiver na metade de baixo do ranking).',
		jail: 'Só de passagem, nada acontece. Preso: pague R$ 50 mil, use o Habeas corpus ou tente uma dupla (até 3 vezes).',
		pot: 'Leve todo o Fundo do Igarapé: impostos, multas e cartas que mandam pagar.',
		gojail: 'Vá direto para a Djalma Batista, sem passar pelo Encontro das Águas.',
		zf: 'Até o fim da sua vez, construir custa metade. Sem nenhum grupo completo, receba R$ 100 mil de incentivo.',
		tax: 'Pague 10% de tudo o que você tem: dinheiro, espaços e construções.',
		card: 'Tire uma carta. Quem está na metade de baixo do ranking vê duas e escolhe uma.'
	};
</script>

<article class="deed">
	<div class="band" style="background:{band}">
		<span class="kind">{group ? `Grupo ${group.name}` : (kindName[sp.kind] ?? '')}</span>
		<b>{sp.name}</b>
	</div>
	<div class="body">
		{#if sp.kind === 'prop' && sp.rent}
			<div class="row head"><span>Preço</span><b>{money(sp.price ?? 0)}</b></div>
			{#each match.levels as name, l (l)}
				<div class="row" class:now={!!owner && l === level}>
					<span>{name}{l === 0 ? ' (grupo completo: dobro)' : ''}</span>
					<b>{money(sp.rent[l])}</b>
				</div>
			{/each}
			<div class="row small"><span>Construir cada nível</span><b>{money(group?.build ?? 0)}</b></div>
			{#if sp.river}<p class="note river">Beira-rio: metade do aluguel na cheia, o dobro na vazante. Agora: {match.cheia ? 'cheia' : 'vazante'}.</p>{/if}
		{:else if sp.kind === 'boat'}
			<div class="row head"><span>Preço</span><b>{money(sp.price ?? 0)}</b></div>
			{#each [1, 2, 3, 4] as n (n)}
				<div class="row"><span>Com {n} transporte{n > 1 ? 's' : ''}</span><b>{money(match.boat_rent[n])}</b></div>
			{/each}
			{#if sp.river}<p class="note river">Barco: o dobro na cheia, metade na vazante. Agora: {match.cheia ? 'cheia' : 'vazante'}.</p>{/if}
		{:else if sp.kind === 'inst'}
			<div class="row head"><span>Preço</span><b>{money(sp.price ?? 0)}</b></div>
			<div class="row"><span>Com 1 instituto</span><b>R$ 4 mil/ponto</b></div>
			<div class="row"><span>Com os 2</span><b>R$ 10 mil/ponto</b></div>
			<p class="note">Lei de Informática: o dono recebe R$ 50 mil sempre que alguém tira um Edital de P&D.</p>
		{:else}
			<p class="note">{about[sp.kind] ?? ''}</p>
			{#if sp.kind === 'tax'}<p class="note">Para você, agora: {money(match.tax)}.</p>{/if}
			{#if sp.kind === 'pot'}<p class="note">No fundo agora: {money(match.pot)}.</p>{/if}
		{/if}
		{#if sp.price}
			<p class="owner">
				{#if owner}
					Dono: <b>{ownerName}</b>{full ? ' · grupo completo' : ''}{match.mortgaged[space] ? ' · hipotecado' : ''}
					{#if !match.mortgaged[space] && match.rent[space] >= 0}
						· cobra agora <b>{sp.kind === 'inst' ? perPoint(match.rent[space]) : money(match.rent[space])}</b>
					{/if}
				{:else}
					Sem dono: quem cair aqui pode comprar.
				{/if}
			</p>
		{/if}
	</div>
</article>

<style>
	.deed {
		background: #f1ead9;
		color: #1b2420;
		border-radius: 14px;
		overflow: hidden;
	}
	.band {
		padding: 12px 14px;
		display: flex;
		flex-direction: column;
		gap: 2px;
		color: #0b1311;
	}
	.kind {
		font-size: 11px;
		font-weight: 800;
		letter-spacing: 0.1em;
		text-transform: uppercase;
		opacity: 0.8;
	}
	.band b {
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 24px;
		line-height: 1.05;
	}
	.body {
		padding: 10px 14px 12px;
		display: flex;
		flex-direction: column;
		gap: 2px;
	}
	.row {
		display: flex;
		justify-content: space-between;
		gap: 10px;
		font-size: 14px;
		padding: 4px 6px;
		border-radius: 6px;
	}
	.row b {
		font-variant-numeric: tabular-nums;
		text-align: right;
		white-space: nowrap;
	}
	.row.head {
		border-bottom: 1px solid #ddd5c6;
		border-radius: 0;
		margin-bottom: 2px;
	}
	.row.now {
		background: #f2c230;
	}
	.row.small {
		font-size: 13px;
		color: #4a5650;
	}
	.note {
		margin: 6px 0 0;
		font-size: 13px;
		line-height: 1.4;
		color: #3a4640;
	}
	.note.river {
		background: #dcecf2;
		color: #123a48;
		border-radius: 8px;
		padding: 6px 8px;
	}
	.owner {
		margin: 8px 0 0;
		font-size: 13px;
		color: #3a4640;
	}
</style>
