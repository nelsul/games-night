<script lang="ts">
	// A space as a small horizontal deed: its color, name, group and price, with what it
	// charges. Tapping it opens the full deed.
	import { inflated, money, type MatchView } from '../types';

	let { match, space, label = '', onopen }: { match: MatchView; space: number; label?: string; onopen?: () => void } = $props();

	const sp = $derived(match.board[space]);
	const color = $derived(
		sp.kind === 'prop' ? match.groups[sp.group].color : sp.kind === 'inst' ? '#39d0b8' : sp.kind === 'boat' ? '#8fd3e8' : '#f2c230'
	);
	const kind = $derived(sp.kind === 'prop' ? `Grupo ${match.groups[sp.group].name}` : sp.kind === 'inst' ? 'Instituto' : 'Transporte');
	const rentLine = $derived.by(() => {
		if (sp.kind === 'prop' && sp.rent) {
			const base = inflated(sp.rent[0], match.inflation);
			const now = sp.river ? (match.cheia ? base / 2 : base * 2) : base;
			const river = sp.river ? ` (${match.cheia ? 'cheia: metade' : 'vazante: dobro'})` : '';
			return `Aluguel agora ${money(now)}${river} · prédio ${money(inflated(sp.rent[4], match.inflation))}`;
		}
		if (sp.kind === 'inst') return `Aluguel ${money(inflated(4000, match.inflation))} por ponto dos dados · ${money(inflated(10_000, match.inflation))} com os dois`;
		if (sp.kind === 'boat') return `Aluguel de ${money(inflated(25_000, match.inflation))} a ${money(inflated(200_000, match.inflation))}, conforme quantos transportes o dono tem${sp.river ? (match.cheia ? '; na cheia, o dobro' : '; na vazante, metade') : ''}`;
		return '';
	});
</script>

<button class="mini" style="--c:{color}" onclick={onopen} type="button">
	<span class="band"></span>
	<span class="body">
		{#if label}<span class="label">{label}</span>{/if}
		<b>{sp.name}</b>
		<span class="kind">{kind}{sp.river && sp.kind === 'prop' ? ' · beira-rio' : ''}{sp.price ? ` · ${money(sp.price)}` : ''}</span>
		{#if rentLine}<span class="rent">{rentLine}</span>{/if}
	</span>
	<span class="more" aria-hidden="true">›</span>
</button>

<style>
	.mini {
		display: flex;
		align-items: stretch;
		width: 100%;
		background: #fbf7ee;
		color: #1b2420;
		border: none;
		border-radius: 14px;
		padding: 0;
		overflow: hidden;
		text-align: left;
		font: inherit;
		box-shadow: 0 4px 14px rgba(0, 0, 0, 0.35);
		cursor: pointer;
	}
	.band {
		width: 12px;
		flex: none;
		background: var(--c);
	}
	.body {
		flex: 1;
		min-width: 0;
		display: flex;
		flex-direction: column;
		gap: 1px;
		padding: 8px 10px;
	}
	.label {
		font-size: 11px;
		font-weight: 800;
		letter-spacing: 0.08em;
		text-transform: uppercase;
		color: #6a756f;
	}
	b {
		font-family: 'Bricolage Grotesque', var(--display);
		font-weight: 800;
		font-size: 21px;
		line-height: 1.1;
	}
	.kind {
		font-size: 13px;
		font-weight: 700;
		color: #3a4640;
	}
	.rent {
		font-size: 12px;
		color: #6a756f;
	}
	.more {
		display: flex;
		align-items: center;
		padding: 0 12px;
		font-size: 26px;
		color: #9aa59f;
	}
</style>
